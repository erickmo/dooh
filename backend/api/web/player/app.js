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
  const day = (iso) => new Date(iso.slice(0, 10) + 'T00:00:00').toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' });
  // the day, then the time ("2026-12-20T10:00") when the promo's show_time is on. The time zone is never shown.
  const when = (iso, withTime) => day(iso) + (withTime && iso.length > 10 ? ', ' + iso.slice(11, 16) : '');
  const dates = (p) => {
    const t = !!p.show_time;
    if (p.promo_start && p.promo_end) return when(p.promo_start, t) + ' – ' + when(p.promo_end, t);
    if (p.promo_end) return 'Until ' + when(p.promo_end, t);
    if (p.promo_start) return 'From ' + when(p.promo_start, t);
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

  // A banner's box on the screen, in percent: [left, top, width, height]. Its size is the whole screen, a half or a third;
  // a half or a third sits on the side it is placed. Center: a band in the middle, or a box in the middle for a half.
  const bannerBox = (p) => {
    if (p.banner_format === 'full') return [0, 0, 100, 100];
    const t = p.banner_format === 'half' ? 50 : 100 / 3;
    if (p.banner_position === 'bottom') return [0, 100 - t, 100, t];
    if (p.banner_position === 'left') return [0, 0, t, 100];
    if (p.banner_position === 'right') return [100 - t, 0, t, 100];
    if (p.banner_position === 'center') return t === 50 ? [25, 25, 50, 50] : [0, 50 - t / 2, 100, t];
    return [0, 0, 100, t];
  };
  const bannerHTML = (p) => {
    const [l, t, w, h] = bannerBox(p);
    return '<div class="bn-box" style="left:' + l + '%;top:' + t + '%;width:' + w + '%;height:' + h + '%">' +
      '<div class="bn-label">' + esc(p.name) + '</div>' +
      (p.caption ? '<div class="bn-caption">' + esc(p.caption) + '</div>' : '') + '</div>';
  };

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

  // Helpers for the ten new one-promo templates (prefix nt). Paste inside the player closure, after offOf.
  // A picture panel: the image, or a striped panel in the promo's hue when there is no picture or it fails to load.
  const ntPic = (p, cls) => '<div class="nt-pic ' + cls + '" style="--hue:' + hueOf(p.id) + '">' +
    (p.picture ? '<img src="' + esc(p.picture) + '" alt="" onerror="this.style.display=\'none\'">' : '') + '</div>';
  const ntNow = (p) => esc(money(p.price, p.currency));
  // the old price, struck through, only when it is higher than the price
  const ntWas = (p, cls) => (p.old_price > p.price ? '<s class="' + cls + '">' + esc(money(p.old_price, p.currency)) + '</s>' : '');
  // "-30%", or "" when the promo has no discount
  const ntOff = (p) => (p.discount_percent > 0 ? '-' + Math.round(p.discount_percent) + '%' : '');
  // a div with escaped text, or nothing when the text is empty
  const ntTxt = (cls, s) => (s ? '<div class="' + cls + '">' + esc(s) + '</div>' : '');

  // A grid of cards for a list of promos, sized for a box of this shape.
  const cards = (list, shape) => {
    const [cols, rows] = gridSplit(list.length, shape);
    return '<div class="page-grid" style="--cols:' + cols + ';--rows:' + rows + '">' +
      list.map((p) => '<div class="gcard">' + picBlock(p) + badgeOf(p) + infoBlock(p) + '</div>').join('') +
      '</div>';
  };
  // One grid of a look with sections: its cards, or a note when the section has no promos.
  const pane = (list, shape) => '<div class="pane">' + (list.length ? cards(list, shape) : '<div class="none">No promos in this section.</div>') + '</div>';

  // Each grid's share of the screen (width, height), in grid order, for the looks with sections. The CSS sets the same layout.
  const LAYOUTS = {
    'two-side': [[0.5, 1], [0.5, 1]],
    'two-side-left': [[0.6, 1], [0.4, 1]],
    'two-side-right': [[0.4, 1], [0.6, 1]],
    'two-stack': [[1, 0.5], [1, 0.5]],
    'two-stack-top': [[1, 0.6], [1, 0.4]],
    'two-stack-bottom': [[1, 0.4], [1, 0.6]],
    'three-columns': [[1 / 3, 1], [1 / 3, 1], [1 / 3, 1]],
    'three-rows': [[1, 1 / 3], [1, 1 / 3], [1, 1 / 3]],
    'three-big-left': [[0.6, 1], [0.4, 0.5], [0.4, 0.5]],
    'three-big-right': [[0.6, 1], [0.4, 0.5], [0.4, 0.5]],
    'three-big-top': [[1, 0.6], [0.5, 0.4], [0.5, 0.4]],
    'three-big-bottom': [[0.5, 0.4], [0.5, 0.4], [1, 0.6]],
  };
  const isMulti = (id) => id === 'split' || id in LAYOUTS;
  // Two grids cuts the screen in half along its longer side; the other looks have fixed shares.
  const boxesOf = (id) => (id === 'split' ? (cfg.width >= cfg.height ? [[0.5, 1], [0.5, 1]] : [[1, 0.5], [1, 0.5]]) : LAYOUTS[id]);
  // The grids of a look with sections, one per section, in the order cfg.split gives them.
  const panesOf = (lists, id) => '<div class="panes">' + lists.map((list, k) => {
    const [w, h] = boxesOf(id)[k];
    return pane(list, (cfg.width * w) / (cfg.height * h));
  }).join('') + '</div>';

  const templates = {
    classic: (list) => picBlock(list[0]) + infoBlock(list[0]),
    bold: (list) => picBlock(list[0]) + badgeOf(list[0]) + infoBlock(list[0]),
    hero: (list) => picBlock(list[0]) + infoBlock(list[0]),
    sale: (list) => '<div class="off">' + offOf(list[0]) + '</div>' + picBlock(list[0]) + infoBlock(list[0]),
    banner: (list) => picBlock(list[0]) + infoBlock(list[0]),
    grid: (list) => cards(list),
  'spotlight': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return '<div class="sp-valance"></div><div class="sp-beam"></div><div class="sp-show">' +
      '<div class="sp-star">' + ntPic(p, 'sp-pic') + (off ? '<div class="sp-seal">' + esc(off) + '</div>' : '') + '</div>' +
      '<div class="sp-text">' + ntTxt('sp-title nt-l1', p.promo_title) + ntTxt('sp-name nt-l2', p.name) +
      '<div class="sp-price"><span class="sp-now">' + ntNow(p) + '</span>' + ntWas(p, 'sp-was') + '</div>' +
      ntTxt('sp-dates', dates(p)) + '</div></div>';
  },
  'cover': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return ntPic(p, 'cv-pic') + '<div class="cv-mast">' + esc(p.promo_title || p.name) + '</div>' +
      '<div class="cv-sticker"><b>' + esc(off || 'SALE') + '</b>' + (off ? '<i>OFF</i>' : '') + '</div>' +
      '<div class="cv-lines">' + ntTxt('cv-name nt-l3', p.name) +
      '<div class="cv-price"><span class="cv-now">' + ntNow(p) + '</span>' + ntWas(p, 'cv-was') + '</div>' +
      '<div class="cv-foot"><span class="cv-code"></span>' + ntTxt('cv-dates', dates(p)) + '</div></div>';
  },
  'ticket': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return '<div class="tk-ticket"><div class="tk-body">' + ntPic(p, 'tk-pic') +
      '<div class="tk-text">' + ntTxt('tk-title nt-l2', p.promo_title) + ntTxt('tk-name nt-l3', p.name) + ntTxt('tk-dates', dates(p)) + '</div></div>' +
      '<div class="tk-stub">' + (off ? '<div class="tk-off">' + esc(off) + '</div>' : '<div class="tk-word">COUPON</div>') +
      '<div class="tk-now">' + ntNow(p) + '</div>' + ntWas(p, 'tk-was') +
      '<div class="tk-no">No. ' + esc(String(p.id).slice(0, 8).toUpperCase()) + '</div></div></div>';
  },
  'hang-tag': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return ntPic(p, 'ht-pic') + '<div class="ht-nail"></div>' +
      '<div class="ht-swing"><div class="ht-string"></div><div class="ht-tag"><div class="ht-in">' +
      (off ? '<div class="ht-off">' + esc(off) + '</div>' : '<div class="ht-cap">PRICE</div>') +
      '<div class="ht-now">' + ntNow(p) + '</div>' + ntWas(p, 'ht-was') + '</div></div></div>' +
      '<div class="ht-text">' + ntTxt('ht-title nt-l2', p.promo_title) + ntTxt('ht-name nt-l3', p.name) + ntTxt('ht-dates', dates(p)) + '</div>';
  },
  'pinboard': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return '<div class="pb-wrap"><div class="pb-pile" style="--hue:' + hueOf(p.id) + '"><div class="pb-back"></div>' +
      '<div class="pb-print">' + ntPic(p, 'pb-pic') + '<div class="pb-cap nt-l1">' + esc(p.promo_title) + '</div>' +
      '<i class="pb-tape"></i><i class="pb-tape pb-tape2"></i></div></div>' +
      '<div class="pb-side"><div class="pb-name nt-l3"><span>' + esc(p.name) + '</span></div>' +
      '<div class="pb-note"><i class="pb-pin"></i>' + (off ? '<div class="pb-off">' + esc(off) + '</div>' : '') +
      '<div class="pb-now">' + ntNow(p) + '</div>' + ntWas(p, 'pb-was') + '</div>' + ntTxt('pb-dates', dates(p)) + '</div></div>';
  },
  'ribbon': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return ntPic(p, 'rb-pic') + '<div class="rb-sash">' + esc(off ? off + ' OFF' : 'SALE') + '</div>' +
      '<div class="rb-sparks"><i></i><i></i><i></i><i></i><i></i></div>' +
      '<div class="rb-main">' + ntTxt('rb-title nt-l1', p.promo_title) +
      '<div class="rb-band"><div class="rb-name nt-l2">' + esc(p.name) + '</div></div>' +
      '<div class="rb-price"><span class="rb-now">' + ntNow(p) + '</span>' + ntWas(p, 'rb-was') + '</div>' +
      ntTxt('rb-dates', dates(p)) + '</div>';
  },
  'coin-flip': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return '<div class="cf-coin"><div class="cf-face">' + ntPic(p, 'cf-pic') + '</div>' +
      '<div class="cf-face cf-back"><b>' + esc(off || 'SALE') + '</b>' + (off ? '<i>OFF</i>' : '') + '</div></div>' +
      '<div class="cf-text">' + ntTxt('cf-title nt-l1', p.promo_title) + ntTxt('cf-name nt-l3', p.name) +
      '<div class="cf-price"><span class="cf-now">' + ntNow(p) + '</span>' + ntWas(p, 'cf-was') + '</div>' +
      ntTxt('cf-dates', dates(p)) + '</div>';
  },
  'neon': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return '<div class="ne-arch">' + ntPic(p, 'ne-pic') + '</div>' +
      '<div class="ne-text">' + ntTxt('ne-title nt-l1', p.promo_title) + ntTxt('ne-name nt-l3', p.name) + ntTxt('ne-dates', dates(p)) +
      '<div class="ne-tube"><span class="ne-now">' + ntNow(p) + '</span>' + ntWas(p, 'ne-was') +
      (off ? '<span class="ne-off">' + esc(off) + '</span>' : '') + '</div></div>';
  },
  'doorway': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return ntPic(p, 'dw-pic') + '<div class="dw-scene">' + ntTxt('dw-title nt-l1', p.promo_title) + ntTxt('dw-name nt-l2', p.name) +
      '<div class="dw-price"><span class="dw-now">' + ntNow(p) + '</span>' + ntWas(p, 'dw-was') +
      (off ? '<span class="dw-off">' + esc(off) + '</span>' : '') + '</div>' + ntTxt('dw-mat', dates(p)) + '</div>' +
      '<div class="dw-door dw-l"><i></i></div><div class="dw-door dw-r"><i></i></div><div class="dw-frame"></div>';
  },
  'caution-tape': (list) => {
    const p = list[0];
    const off = ntOff(p);
    const word = String(p.promo_title || p.name || '').slice(0, 60);
    const run = ('<span>' + esc(word) + '</span>').repeat(4);
    const tape = (k) => '<div class="ct-tape ct-t' + k + '"><div class="ct-run" style="--ct-dur:' + Math.max(8, word.length * 0.6) + 's">' + run + run + '</div></div>';
    return ntPic(p, 'ct-pic') + tape(1) + tape(2) + '<div class="ct-main">' + ntTxt('ct-name nt-l3', p.name) +
      '<div class="ct-price"><span class="ct-now">' + ntNow(p) + '</span>' + ntWas(p, 'ct-was') +
      (off ? '<span class="ct-off">' + esc(off) + '</span>' : '') + '</div>' + ntTxt('ct-dates', dates(p)) + '</div>';
  },
  };
  for (const id of ['split', ...Object.keys(LAYOUTS)]) templates[id] = (lists) => panesOf(lists, id);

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

  // The stage's HTML for the current settings. The banners sit over the slides and do not move with them.
  const stageHTML = (banners) => {
    const orientation = cfg.width >= cfg.height ? 'wide' : 'tall';
    // the footer shows the group's logo and news ticker, when it has either. The logo sits on the side the group picked.
    const news = cfg.news.join('   •   ');
    const footed = cfg.logo || news;
    const logo = cfg.logo ? '<img class="logo" src="' + esc(cfg.logo) + '" alt="" onerror="this.remove()">' : '';
    const ticker = news ? '<div class="ticker" style="--tick:' + Math.max(8, news.length * 0.2) + 's"><div class="tick-track">' +
      '<span>' + esc(news) + '</span><span aria-hidden="true">' + esc(news) + '</span></div></div>' : '';
    const foot = !footed ? '' : '<div class="foot">' + (cfg.logo_side === 'right' ? ticker + logo : logo + ticker) + '</div>';
    // the group's colors, each one only when the group set it: accent and footer text on every template; the screen
    // background only where the background shows (classic, grid, and the looks with sections). There the text turns white or dark to read on it.
    const readableOn = (hex) => {
      const n = parseInt(hex.slice(1), 16);
      return ((n >> 16) & 255) * 0.299 + ((n >> 8) & 255) * 0.587 + (n & 255) * 0.114 < 140 ? '#ffffff' : '#1d1d1f';
    };
    const plain = cfg.template === 'classic' || cfg.template === 'grid' || isMulti(cfg.template);
    const look = (cfg.accent ? '--accent:' + cfg.accent + ';' : '') +
      (cfg.footer_text ? '--foot-text:' + cfg.footer_text + ';' : '') +
      (cfg.background && plain ? 'background:' + cfg.background + ';color:' + readableOn(cfg.background) + ';' : '');
    // the group's QR code, when it has one: the look places it (see .qr in app.css), above the slides and banners
    const qr = cfg.qr ? '<div class="qr"><img src="' + esc(cfg.qr) + '" alt="QR code"></div>' : '';
    return '<div class="stage ' + cfg.template + ' ' + orientation + (isMulti(cfg.template) ? ' multi' : '') + (footed ? ' has-foot' : '') + (cfg.qr ? ' has-qr' : '') +
      '" style="width:' + cfg.width + 'px;height:' + cfg.height + 'px;--slide-ms:' + cfg.slide_seconds * 1000 + 'ms;' + look + '">' +
      '<div class="track"></div><div class="banners">' + banners.map(bannerHTML).join('') + '</div>' + qr +
      '<div class="progress"><i></i></div>' + foot + '</div>';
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
  // items_per_page promos per slide. A look with sections: one page from each grid per slide; a grid with fewer pages starts over.
  const slidesOf = (promos) => {
    const sectioned = isMulti(cfg.template);
    const size = cfg.template === 'grid' || sectioned ? cfg.items_per_page : 1;
    const pages = (list) => {
      const out = [];
      for (let i = 0; i < list.length; i += size) out.push(list.slice(i, i + size));
      return out;
    };
    if (!sectioned) return pages(promos);
    const grids = boxesOf(cfg.template).map((_, k) => pages(promos.filter((p) => p.section_id === cfg.split[k])));
    const pick = (list, i) => (list.length ? list[i % list.length] : []);
    const count = Math.max(0, ...grids.map((g) => g.length));
    return Array.from({ length: count }, (_, i) => grids.map((g) => pick(g, i)));
  };

  // Product promos make the slides; banners are drawn over them. With banners only, one empty slide shows the background.
  const render = (promos) => {
    const banners = promos.filter((p) => p.kind === 'banner');
    const slides = slidesOf(promos.filter((p) => p.kind !== 'banner'));
    if (!slides.length && !banners.length) {
      clearTimeout(timer);
      say('No promos right now. This screen updates by itself.');
      return;
    }
    const shown = slides.length ? slides : [[]];
    mountStage(stageHTML(banners), shown.map((slide) => '<div class="item">' + (slide.length ? templates[cfg.template](slide) : '') + '</div>').join(''));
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
