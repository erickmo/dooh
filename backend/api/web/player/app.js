// Screen player: reads one screen's settings and promos from the master, then shows them.
// To add a template: add a function to `templates` here, and add its id to backend/api/internal/server/server.go.
// A template gets the promos for one slide (a list) and returns the slide's HTML.
(function () {
  'use strict';

  const screenEl = document.getElementById('screen');
  const key = decodeURIComponent(location.pathname.split('/').filter(Boolean)[1] || '');
  const base = '/station/' + encodeURIComponent(key);

  let cfg = null;        // settings from the master
  let stage = null;      // the on-screen stage element
  let track = null;
  let bar = null;
  let items = [];
  let index = 0;
  let timer = null;
  let list = [];
  let lastSig = '';

  const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const hueOf = (id) => (parseInt(String(id).slice(0, 4), 16) % 360) || 0;

  const money = (v, cur) => {
    const opts = { maximumFractionDigits: 0 };
    if (cur) { opts.style = 'currency'; opts.currency = cur; }
    try { return new Intl.NumberFormat('id-ID', opts).format(v); } catch (e) { return String(v); }
  };
  const day = (iso) => new Date(iso + 'T00:00:00').toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' });
  const dates = (p) => {
    if (p.promo_start && p.promo_end) return day(p.promo_start) + ' – ' + day(p.promo_end);
    if (p.promo_end) return 'Until ' + day(p.promo_end);
    if (p.promo_start) return 'From ' + day(p.promo_start);
    return '';
  };

  const picBlock = (p) => {
    // a picture that fails to load hides itself, so the colored background shows instead
    const inner = p.picture ? '<img src="' + esc(p.picture) + '" alt="" onerror="this.style.display=\'none\'">' : '<span>No picture</span>';
    return '<div class="pic" style="--hue:' + hueOf(p.id) + '">' + inner + '</div>';
  };
  const infoBlock = (p) => {
    const was = p.old_price > p.price ? '<span class="was">' + esc(money(p.old_price, p.currency)) + '</span>' : '';
    return '<div class="info">' +
      '<div class="scheme">' + esc(p.promo_title) + '</div>' +
      '<div class="name">' + esc(p.name) + '</div>' +
      '<div class="price"><span class="now">' + esc(money(p.price, p.currency)) + '</span>' + was + '</div>' +
      '<div class="dates">' + esc(dates(p)) + '</div>' +
      '</div>';
  };

  const badgeOf = (p) => (p.discount_percent > 0 ? '<div class="badge">-' + Math.round(p.discount_percent) + '%</div>' : '');

  // Rows and columns for n cards in a box of this shape (width / height): the split closest to it, with no empty cells.
  const gridSplit = (n, shape = cfg.width / cfg.height) => {
    let best = [n, 1];
    let gap = Infinity;
    for (let cols = 1; cols <= n; cols++) {
      if (n % cols) continue;
      const d = Math.abs(Math.log((cols / (n / cols)) / shape));
      if (d < gap) { gap = d; best = [cols, n / cols]; }
    }
    return best;
  };

  // The big number on the Sale template: the discount, or SALE when the promo has none.
  const offOf = (p) => (p.discount_percent > 0
    ? '<span class="off-num">-' + Math.round(p.discount_percent) + '%</span><span class="off-word">OFF</span>'
    : '<span class="off-word">SALE</span>');

  // A grid of cards for a list of promos, sized for a box of this shape.
  const cards = (list, shape) => {
    const [cols, rows] = gridSplit(list.length, shape);
    return '<div class="page-grid" style="--cols:' + cols + ';--rows:' + rows + '">' +
      list.map((p) => '<div class="gcard">' + picBlock(p) + badgeOf(p) + infoBlock(p) + '</div>').join('') +
      '</div>';
  };
  // One half of the split template: its grid, or a note when the section has no promos.
  const pane = (list, shape) => '<div class="pane">' + (list.length ? cards(list, shape) : '<div class="none">No promos in this section.</div>') + '</div>';

  const templates = {
    classic: (list) => picBlock(list[0]) + infoBlock(list[0]),
    bold: (list) => picBlock(list[0]) + badgeOf(list[0]) + infoBlock(list[0]),
    hero: (list) => picBlock(list[0]) + infoBlock(list[0]),
    sale: (list) => '<div class="off">' + offOf(list[0]) + '</div>' + picBlock(list[0]) + infoBlock(list[0]),
    banner: (list) => picBlock(list[0]) + infoBlock(list[0]),
    grid: (list) => cards(list),
    // two grids, one per section (cfg.split). The slide gets [left list, right list]; each half is a box of half the screen
    split: ([left, right]) => {
      const shape = cfg.width >= cfg.height ? cfg.width / 2 / cfg.height : cfg.width / (cfg.height / 2);
      return '<div class="two-grids">' + pane(left, shape) + pane(right, shape) + '</div>';
    },
  };

  const getJSON = async (path) => {
    const r = await fetch(path, { cache: 'no-store' });
    if (!r.ok) {
      const err = new Error('HTTP ' + r.status);
      err.status = r.status;
      throw err;
    }
    return r.json();
  };

  const say = (text) => {
    screenEl.innerHTML = '<div class="msg">' + esc(text) + '</div>';
    stage = track = bar = null;
  };

  const fit = () => {
    if (!stage) return;
    const k = Math.min(innerWidth / cfg.width, innerHeight / cfg.height);
    stage.style.transform = 'translate(-50%, -50%) scale(' + k + ')';
  };

  // The stage's HTML for the current settings.
  const stageHTML = () => {
    const orientation = cfg.width >= cfg.height ? 'wide' : 'tall';
    // the footer shows the group's logo and news ticker, when it has either. The logo sits on the side the group picked.
    const news = cfg.news.join('   •   ');
    const footed = cfg.logo || news;
    const logo = cfg.logo ? '<img class="logo" src="' + esc(cfg.logo) + '" alt="" onerror="this.remove()">' : '';
    const ticker = news ? '<div class="ticker" style="--tick:' + Math.max(8, news.length * 0.2) + 's"><div class="tick-track">' +
      '<span>' + esc(news) + '</span><span aria-hidden="true">' + esc(news) + '</span></div></div>' : '';
    const foot = !footed ? '' : '<div class="foot">' + (cfg.logo_side === 'right' ? ticker + logo : logo + ticker) + '</div>';
    // the group's colors, each one only when the group set it: accent and footer text on every template; the screen
    // background only where the background shows (classic, grid, split). There the text turns white or dark to read on it.
    const readableOn = (hex) => {
      const n = parseInt(hex.slice(1), 16);
      return ((n >> 16) & 255) * 0.299 + ((n >> 8) & 255) * 0.587 + (n & 255) * 0.114 < 140 ? '#ffffff' : '#1d1d1f';
    };
    const plain = ['classic', 'grid', 'split'].includes(cfg.template);
    const look = (cfg.accent ? '--accent:' + cfg.accent + ';' : '') +
      (cfg.footer_text ? '--foot-text:' + cfg.footer_text + ';' : '') +
      (cfg.background && plain ? 'background:' + cfg.background + ';color:' + readableOn(cfg.background) + ';' : '');
    return '<div class="stage ' + cfg.template + ' ' + orientation + (footed ? ' has-foot' : '') +
      '" style="width:' + cfg.width + 'px;height:' + cfg.height + 'px;--slide-ms:' + cfg.slide_seconds * 1000 + 'ms;' + look + '">' +
      '<div class="track"></div><div class="progress"><i></i></div>' + foot + '</div>';
  };

  // A new stage fades in on top of the old one, so a change never jumps. The old stage is removed when the fade ends.
  const FADE_MS = 700;
  const mountStage = (html, slides) => {
    const old = stage;
    const wrap = document.createElement('div');
    wrap.innerHTML = html;
    const el = wrap.firstElementChild;
    el.querySelector('.track').innerHTML = slides;
    screenEl.querySelectorAll('.msg').forEach((m) => m.remove());
    screenEl.appendChild(el);
    stage = el;
    track = el.querySelector('.track');
    bar = el.querySelector('.progress i');
    items = Array.from(track.children);
    fit();
    el.classList.add('entering');
    void el.offsetWidth; // apply the start state first, so the fade runs
    el.classList.remove('entering');
    if (old) setTimeout(() => old.remove(), FADE_MS);
  };

  const showItem = (n) => {
    index = n;
    track.style.setProperty('--i', n);
    items.forEach((el, k) => el.classList.toggle('on', k === n));
    // restart the progress bar
    bar.style.animation = 'none';
    void bar.offsetWidth;
    bar.style.animation = '';
    clearTimeout(timer);
    timer = setTimeout(() => showItem((index + 1) % items.length), cfg.slide_seconds * 1000);
  };

  // The slides for a template. classic, bold, hero and the others: one promo per slide. grid: one page of
  // items_per_page promos per slide. split: one page from each grid per slide; a grid with fewer pages starts over.
  const slidesOf = (promos) => {
    const size = cfg.template === 'grid' || cfg.template === 'split' ? cfg.items_per_page : 1;
    const pages = (list) => {
      const out = [];
      for (let i = 0; i < list.length; i += size) out.push(list.slice(i, i + size));
      return out;
    };
    if (cfg.template !== 'split') return pages(promos);
    const left = pages(promos.filter((p) => p.section_id === cfg.split[0]));
    const right = pages(promos.filter((p) => p.section_id === cfg.split[1]));
    const pick = (list, i) => (list.length ? list[i % list.length] : []);
    return Array.from({ length: Math.max(left.length, right.length) }, (_, i) => [pick(left, i), pick(right, i)]);
  };

  const render = (promos) => {
    if (!promos.length) {
      clearTimeout(timer);
      say('No promos right now. This screen updates by itself.');
      return;
    }
    const slides = slidesOf(promos).map((slide) => '<div class="item">' + templates[cfg.template](slide) + '</div>').join('');
    mountStage(stageHTML(), slides);
    showItem(Math.min(index, items.length - 1));
  };

  // Reads the settings and the promos. When either changed, the screen shows the new version with a fade. Otherwise nothing moves.
  const refresh = async () => {
    try {
      const fresh = await getJSON(base + '/config');
      const data = await getJSON(base + '/promos');
      const sig = JSON.stringify([fresh, data.promos]);
      if (sig !== lastSig) {
        lastSig = sig;
        cfg = fresh;
        document.title = cfg.name;
        list = data.promos;
        render(list);
      }
    } catch (e) {
      // keep the last good list on screen. Show the waiting message when nothing is on screen yet,
      // or at once when the client is turned off (403).
      if (!stage || e.status === 403) {
        lastSig = '';
        say('Waiting for promos. Trying again soon.');
      }
    }
  };

  // The server writes "changed" after each save. The screen then reads again, shortly after the last save of a burst.
  // The timer in start() stays as a backup for when the connection drops.
  const listen = () => {
    let soon = null;
    const check = () => {
      clearTimeout(soon);
      soon = setTimeout(refresh, 300);
    };
    const events = new EventSource(base + '/events');
    events.addEventListener('changed', check);
    events.addEventListener('open', check); // catches saves made while the connection was down
  };

  const start = async () => {
    try {
      cfg = await getJSON(base + '/config');
    } catch (e) {
      // 403: the client is turned off. Wait here until it is on again.
      if (e.status === 403) say('Waiting for promos. Trying again soon.');
      else say(e.status === 404 ? 'This screen link is not valid. Ask the admin for a new link.' : 'Cannot reach the server. Trying again soon.');
      setTimeout(start, 30000);
      return;
    }
    if (!templates[cfg.template]) {
      say('This screen uses a template that is not installed.');
      return;
    }
    document.title = cfg.name;
    await refresh();
    setInterval(refresh, cfg.refresh_seconds * 1000);
    listen();
  };

  window.addEventListener('resize', fit);
  start();
})();
