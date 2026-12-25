// Screen player: reads one screen's settings and promos from the master, then shows them.
// To add a template: add a function to `templates` here, and add its id to backend/api/internal/server/server.go.
// A template gets the promos for one slide (a list) and returns the slide's HTML.
(function () {
  'use strict';

  const screenEl = document.getElementById('screen');
  const key = decodeURIComponent(location.pathname.split('/').filter(Boolean)[1] || '');
  const base = '/screen/' + encodeURIComponent(key);
  // A preview opened from the dashboard has ?preview in its address. It is passed on to the server, which then
  // does not count this page as a connected TV.
  const preview = new URLSearchParams(location.search).has('preview') ? '?preview=1' : '';

  // One screen is for one TV: the server lets the TV that holds a screen go on, and refuses another one. The browser keeps
  // one name, and each page has its own. Without storage every page looks like a new TV, and waits until the old one is let go.
  const name = () => Array.from(crypto.getRandomValues(new Uint8Array(8)), (n) => n.toString(16).padStart(2, '0')).join('');
  const device = () => {
    try {
      const kept = localStorage.getItem('tampilno.tv') || name();
      localStorage.setItem('tampilno.tv', kept);
      return kept;
    } catch (e) {
      return name();
    }
  };
  const who = preview || '?tv=' + device() + '.' + name();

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

  // The picture of a promo: an image, or a video (MP4 or WebM) that plays muted in a loop. A video loads when its slide
  // shows (see showItem). A video link lasts 5 minutes, so on a failure load() asks the server for a fresh link and the
  // video plays again. Playing again re-arms the retry. A second failure with no playing in between hides the video.
  // A promo with a YouTube link shows its video in place of the picture (see setupYouTube). The data attributes keep the
  // picture, so the picture comes back when the video cannot play.
  const youtubeSlot = (p) => '<div class="yt-slot" data-yt="' + esc(p.youtube_id) + '" data-pic="' + esc(p.picture || '') + '" data-video="' + (p.video ? 1 : 0) + '"></div>';
  const media = (p) => p.youtube_id ? youtubeSlot(p) : p.video
    ? '<video src="' + esc(p.picture) + '" muted loop playsinline preload="none" style="display:block;width:100%;height:100%;object-fit:cover" ' +
      'onplaying="delete this.dataset.retry" ' +
      'onerror="if(!this.dataset.retry){this.dataset.retry=1;this.load();this.play().catch(function(){})}else{this.style.display=\'none\'}"></video>'
    : '<img src="' + esc(p.picture) + '" alt="" onerror="this.style.display=\'none\'">';

  const picBlock = (p) => {
    // a picture that fails to load hides itself, so the colored background shows instead
    const inner = p.picture ? media(p) : '<span>No picture</span>';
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
  // A banner may have a picture, a video or a YouTube video behind its words. It stays on the screen, so its video plays
  // muted, again and again. The YouTube video lies over the picture; a video that cannot play leaves the picture.
  const bannerMedia = (p) => {
    const pic = !p.picture ? '' : p.video
      ? '<video src="' + esc(p.picture) + '" autoplay muted loop playsinline onerror="if(!this.dataset.retry){this.dataset.retry=1;this.load()}else{this.remove()}"></video>'
      : '<img src="' + esc(p.picture) + '" alt="" onerror="this.remove()">';
    const yt = !p.youtube_id ? '' : '<iframe src="https://www.youtube-nocookie.com/embed/' + esc(p.youtube_id) + '?autoplay=1&mute=1&loop=1&playlist=' + esc(p.youtube_id) +
      '&controls=0&rel=0&playsinline=1&disablekb=1&iv_load_policy=3" allow="autoplay; encrypted-media" tabindex="-1" title=""></iframe>';
    return pic + yt;
  };
  const bannerHTML = (p) => {
    const [l, t, w, h] = bannerBox(p);
    const media = bannerMedia(p);
    const words = (p.name ? '<div class="bn-label">' + esc(p.name) + '</div>' : '') + (p.caption ? '<div class="bn-caption">' + esc(p.caption) + '</div>' : '');
    return '<div class="bn-box' + (media ? ' has-media' : '') + '" style="left:' + l + '%;top:' + t + '%;width:' + w + '%;height:' + h + '%">' +
      (media ? '<div class="bn-media">' + media + '</div>' + (words ? '<div class="bn-words">' + words + '</div>' : '') : words) + '</div>';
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
    (p.picture ? media(p) : '') + '</div>';
  const ntNow = (p) => esc(money(p.price, p.currency));
  // the old price, struck through, only when it is higher than the price
  const ntWas = (p, cls) => (p.old_price > p.price ? '<s class="' + cls + '">' + esc(money(p.old_price, p.currency)) + '</s>' : '');
  // "-30%", or "" when the promo has no discount
  const ntOff = (p) => (p.discount_percent > 0 ? '-' + Math.round(p.discount_percent) + '%' : '');
  // a div with escaped text, or nothing when the text is empty
  const ntTxt = (cls, s) => (s ? '<div class="' + cls + '">' + esc(s) + '</div>' : '');
  // Helpers for the paper and print looks (prefix pg). Paste inside the player closure, after ntTxt.
  // One pane of a look with sections: one row(p, i) per promo, or the empty note. --n is the promo count; vars adds more CSS variables.
  // A pane with more than 6 promos gets the class pg-dense, so a look can leave out its small second lines.
  const pgPane = (cls, list, row, vars = '') => '<div class="' + cls + (list.length > 6 ? ' pg-dense' : '') + '" style="--n:' + Math.max(1, list.length) + ';' + vars + '">' +
    (list.length ? list.map(row).join('') : '<div class="pg-none">' + esc('No promos in this section.') + '</div>') + '</div>';
  // Columns and rows for n promos in a box of this shape (width / height). No promos gives one cell, for the empty note.
  const pgGrid = (n, shape) => {
    const m = Math.max(1, n);
    const c = Math.min(m, Math.max(1, Math.round(Math.sqrt(m * shape))));
    return [c, Math.ceil(m / c)];
  };
  // The shape (width / height) of a box that takes w by h of the screen, and whether the screen is landscape.
  const pgShape = (w, h) => (cfg.width * w) / (cfg.height * h);
  const pgWide = () => cfg.width >= cfg.height;

  // Helpers for the advertising looks (prefix ad). A TV ad is read from far away, so the price is a small currency and a
  // big number, and long names and long prices get smaller by themselves: --nk and --pk scale the look's own sizes.
  const adScale = (p) => {
    const n = String(p.name || '').length;
    const digits = money(p.price, p.currency).replace(/^\D+/, '').length;
    return '--nk:' + (n <= 12 ? 1 : n <= 24 ? 0.84 : n <= 40 ? 0.68 : n <= 55 ? 0.54 : 0.46) + ';--pk:' + Math.min(1, 6 / Math.max(1, digits)).toFixed(2) + ';--hue:' + hueOf(p.id);
  };
  const adWrap = (id, p, html) => '<div class="ad ad-' + id + '" style="' + adScale(p) + '">' + html + '</div>';
  const adPrice = (p) => {
    const m = money(p.price, p.currency);
    const at = m.search(/\d/);
    return '<div class="ad-price"><small>' + esc(m.slice(0, at).trim()) + '</small><b>' + esc(m.slice(at)) + '</b></div>';
  };
  // "25" and "%", so a look can size them apart; "" when the promo has no discount
  const adOff = (p, cls) => (p.discount_percent > 0 ? '<div class="ad-off ' + (cls || '') + '"><b>' + Math.round(p.discount_percent) + '</b><i>%<em>OFF</em></i></div>' : '');
  // A second copy of the picture, for looks that show it more than once. A video plays only in the first one.
  const adCopy = (p, cls) => '<div class="nt-pic ' + cls + '" style="--hue:' + hueOf(p.id) + '">' +
    (p.picture && !p.video && !p.youtube_id ? '<img src="' + esc(p.picture) + '" alt="" onerror="this.style.display=\'none\'">' : '') + '</div>';
  const adTitle = (p) => ntTxt('ad-title', p.promo_title);
  const adName = (p) => ntTxt('ad-name', p.name);
  const adWas = (p) => ntWas(p, 'ad-was');
  const adDates = (p) => ntTxt('ad-dates', dates(p));
  // End of the advertising helpers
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
    'menu-board': [[0.5, 1], [0.5, 1]],
    'notebook': [[0.5, 1], [0.5, 1]],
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
  'travel-poster': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return '<div class="tp" style="--hue:' + hueOf(p.id) + '"><div class="tp-rays"></div><div class="tp-wrap">' +
      ntTxt('tp-title nt-l2', p.promo_title) + '<div class="tp-frame">' + ntPic(p, 'tp-pic') + '</div>' + ntTxt('tp-name nt-l3', p.name) +
      '<div class="tp-band"><span class="tp-now">' + ntNow(p) + '</span>' + ntWas(p, 'tp-was') +
      (off ? '<span class="tp-off">Save ' + esc(off.slice(1)) + '</span>' : '') + ntTxt('tp-dates', dates(p)) + '</div></div></div>';
  },
  // Advertising looks (one promo each), in the style of modern Asian TV and city-screen ads. Each one plays like a spot:
  // the picture comes in, the name lands, the price hits, and the end frame stays readable. Styles: "Advertising looks" in app.css.
  'prime-time': ([p]) => adWrap('prime', p, ntPic(p, 'ad-pic') + '<div class="pt-shade"></div>' +
    '<div class="pt-bar">' + '<div class="pt-name">' + adTitle(p) + adName(p) + adDates(p) + '</div>' +
    '<div class="pt-buy">' + adOff(p) + adPrice(p) + adWas(p) + '</div></div>'),
  'seoul': ([p]) => adWrap('seoul', p, '<div class="se-blush"></div><div class="se-frame">' + ntPic(p, 'ad-pic') + '</div>' + adOff(p) +
    '<div class="se-text">' + adTitle(p) + adName(p) + '<div class="se-row">' + adPrice(p) + adWas(p) + '</div>' + adDates(p) + '</div>'),
  'tokyo': ([p]) => adWrap('tokyo', p, '<div class="tk2-pic">' + ntPic(p, 'ad-pic') + '</div>' +
    '<div class="tk2-off">' + (adOff(p) || '<b class="tk2-word">' + esc(p.promo_title || 'PROMO') + '</b>') + '</div>' +
    '<div class="tk2-name">' + adTitle(p) + adName(p) + adDates(p) + '</div><div class="tk2-buy">' + adPrice(p) + adWas(p) + '</div>'),
  'shibuya': ([p]) => adWrap('shibuya', p, '<div class="sb-slats">' + [0, 1, 2, 3, 4].map((k) => '<div class="sb-slat" style="--k:' + k + '"><div>' +
      (k ? adCopy(p, 'ad-pic') : ntPic(p, 'ad-pic')) + '</div></div>').join('') + '</div><div class="sb-shade"></div>' +
    '<div class="sb-text">' + adTitle(p) + adName(p) + '</div><div class="sb-buy">' + adPrice(p) + '<div>' + adOff(p) + adWas(p) + '</div></div>' + adDates(p)),
  'mega-sale': ([p]) => adWrap('mega', p, '<div class="ms-rays"></div><div class="ms-bits">' + '<i></i>'.repeat(14) + '</div>' +
    '<div class="ms-stage"><i></i><i></i></div><div class="ms-card">' + ntPic(p, 'ad-pic') + '</div>' +
    '<div class="ms-text">' + (adOff(p) || '<div class="ms-word">' + esc(p.promo_title || 'PROMO') + '</div>') + (p.discount_percent > 0 ? adTitle(p) : '') + adName(p) +
    '<div class="ms-buy">' + adPrice(p) + adWas(p) + '</div>' + adDates(p) + '</div>'),
  'gold-reserve': ([p]) => adWrap('gold', p, '<div class="gr-frame"></div><div class="gr-pic">' + ntPic(p, 'ad-pic') + '<i></i></div>' +
    '<div class="gr-text">' + adTitle(p) + adName(p) + '<hr>' + adPrice(p) + '<div class="gr-row">' + adWas(p) + adOff(p) + '</div>' + adDates(p) + '</div>'),
  'fresh-table': ([p]) => adWrap('fresh', p, '<div class="fr-ring"></div><div class="fr-plate">' + ntPic(p, 'ad-pic') + '</div>' +
    '<div class="fr-text">' + adTitle(p) + adName(p) + adDates(p) + '</div><div class="fr-seal"><div>' + adPrice(p) + adWas(p) + '</div></div>' + adOff(p)),
  'idol-stage': ([p]) => adWrap('idol', p, '<div class="id-holo"></div><div class="id-run">' + [0, 1, 2].map((k) => '<div class="id-line' + (k % 2 ? ' id-back' : '') + '"><span>' +
      esc((String(p.name || '').slice(0, 40) + ' ').repeat(4)) + '</span><span>' + esc((String(p.name || '').slice(0, 40) + ' ').repeat(4)) + '</span></div>').join('') + '</div>' +
    '<div class="id-card">' + ntPic(p, 'ad-pic') + '</div>' + adOff(p) +
    '<div class="id-text">' + adTitle(p) + adName(p) + '</div><div class="id-buy">' + adPrice(p) + adWas(p) + adDates(p) + '</div>'),
  'lookbook': ([p]) => adWrap('look', p, '<div class="lb-main">' + ntPic(p, 'ad-pic') + '</div><div class="lb-a">' + adCopy(p, 'ad-pic') + '</div><div class="lb-b">' + adCopy(p, 'ad-pic') + '</div>' +
    '<div class="lb-name">' + adTitle(p) + adName(p) + '</div><div class="lb-buy">' + adPrice(p) + adWas(p) + adOff(p) + adDates(p) + '</div>'),
  'nusantara': ([p]) => adWrap('nusa', p, '<div class="nu-kawung"></div><div class="nu-arch">' + ntPic(p, 'ad-pic') + '</div>' +
    '<div class="nu-text">' + adTitle(p) + adName(p) + '<div class="nu-buy">' + adPrice(p) + adWas(p) + '</div>' + adDates(p) + '</div>' + adOff(p)),
  'keynote': ([p]) => adWrap('key', p, '<div class="ky-light"></div><div class="ky-pic">' + ntPic(p, 'ad-pic') + '</div>' +
    '<div class="ky-text">' + adTitle(p) + adName(p) + '</div><div class="ky-buy">' + adPrice(p) + adWas(p) + adOff(p) + adDates(p) + '</div>'),
  'led-corner': ([p]) => adWrap('led', p, '<div class="lc-city"></div><div class="lc-box"><div class="lc-l">' + adCopy(p, 'ad-pic') + '<div>' + adTitle(p) + adName(p) + '</div></div>' +
    '<div class="lc-r">' + adCopy(p, 'ad-pic') + '<div>' + adPrice(p) + adWas(p) + adDates(p) + '</div></div></div>' +
    '<div class="lc-cap">' + adTitle(p) + adName(p) + '</div><div class="lc-pop">' + ntPic(p, 'ad-pic') + adOff(p) + '</div>' +
    '<div class="lc-buy">' + adPrice(p) + adWas(p) + adDates(p) + '</div>'), // the last two texts are for tall screens, where the faces are too narrow
  // End of the advertising looks
  // Modern looks (one promo each): clean type, rounded shapes and soft depth. They use the helpers above.
  'glass': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return '<div class="gl-glow"></div>' + ntPic(p, 'mo-pic gl-pic') +
      '<div class="gl-card">' + ntTxt('mo-clamp mo-l1 gl-title', p.promo_title) + ntTxt('mo-clamp mo-l2 gl-name', p.name) +
      '<div class="gl-price"><span class="gl-now">' + ntNow(p) + '</span>' + ntWas(p, 'gl-was') + (off ? '<span class="gl-off">' + esc(off) + '</span>' : '') + '</div>' +
      ntTxt('gl-dates', dates(p)) + '</div>';
  },
  'bento': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return '<div class="bt-grid">' + ntPic(p, 'mo-pic bt-pic') +
      '<div class="bt-tile bt-name">' + ntTxt('mo-clamp mo-l1 bt-title', p.promo_title) + ntTxt('mo-clamp mo-l3 bt-big', p.name) + '</div>' +
      '<div class="bt-tile bt-price"><span class="bt-now">' + ntNow(p) + '</span>' + ntWas(p, 'bt-was') + '</div>' +
      '<div class="bt-tile bt-off">' + esc(off || 'Deal') + '</div>' +
      '<div class="bt-tile bt-dates">' + esc(dates(p)) + '</div></div>';
  },
  'neo-brutal': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return '<div class="nbr-card">' + ntPic(p, 'mo-pic nbr-pic') + '<div class="nbr-text">' + ntTxt('mo-clamp mo-l2 nbr-name', p.name) +
      '<div class="nbr-price">' + ntNow(p) + '</div>' + ntWas(p, 'nbr-was') + (off ? '<div class="nbr-off">' + esc(off) + '</div>' : '') +
      ntTxt('nbr-dates', dates(p)) + '</div></div>';
  },
  'minimal': (list) => {
    const p = list[0];
    return ntPic(p, 'mo-pic mn-pic') + '<div class="mn-main">' + ntTxt('mo-clamp mo-l1 mn-title', p.promo_title) + ntTxt('mo-clamp mo-l3 mn-name', p.name) +
      '<div class="mn-row"><span class="mn-now">' + ntNow(p) + '</span>' + ntWas(p, 'mn-was') + '</div>' + ntTxt('mn-dates', dates(p)) + '</div>';
  },
  'gradient-photo': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return ntPic(p, 'mo-pic gp-pic') + (off ? '<div class="gp-chip">' + esc(off) + ' off</div>' : '') +
      '<div class="gp-text">' + ntTxt('mo-clamp mo-l1 gp-title', p.promo_title) + ntTxt('mo-clamp mo-l2 gp-name', p.name) +
      '<div class="gp-price"><span class="gp-now">' + ntNow(p) + '</span>' + ntWas(p, 'gp-was') + '</div>' + ntTxt('gp-dates', dates(p)) + '</div>';
  },
  'tilt': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return '<div class="tt-stage"><div class="tt-card">' + ntPic(p, 'mo-pic tt-pic') + '<div class="tt-body">' +
      ntTxt('mo-clamp mo-l2 tt-name', p.name) + '<div class="tt-row"><span class="tt-now">' + ntNow(p) + '</span>' +
      (off ? '<span class="tt-off">' + esc(off) + '</span>' : '') + '</div>' + ntWas(p, 'tt-was') + ntTxt('tt-dates', dates(p)) + '</div></div></div>';
  },
  'stripe-split': (list) => {
    const p = list[0];
    const off = ntOff(p);
    return ntPic(p, 'mo-pic sx-pic') + '<div class="sx-text">' + ntTxt('mo-clamp mo-l1 sx-title', p.promo_title) + ntTxt('mo-clamp mo-l2 sx-name', p.name) +
      '<div class="sx-price"><span class="sx-now">' + ntNow(p) + '</span>' + ntWas(p, 'sx-was') + (off ? '<span class="sx-off">' + esc(off) + '</span>' : '') + '</div>' +
      ntTxt('sx-dates', dates(p)) + '</div>';
  },
  };
  for (const id of ['split', ...Object.keys(LAYOUTS)]) templates[id] = (lists) => panesOf(lists, id);
  // Paper and print looks with sections. Paste right after the `for (const id of ['split', ...Object.keys(LAYOUTS)])` line, so these win.
  templates['menu-board'] = (lists) => '<div class="mb-menu">' + lists.map((list) => '<div class="mb-page"><div class="mb-head">Today\'s specials</div>' +
    pgPane('mb-rows', list, (p) => '<div class="mb-row"><div class="mb-top"><span class="mb-name">' + esc(p.name) + '</span><i class="mb-dots"></i>' +
      '<b class="mb-now">' + ntNow(p) + '</b></div><div class="mb-sub"><span class="mb-title">' + esc(p.promo_title) + '</span>' + ntWas(p, 'mb-was') +
      (ntOff(p) ? '<em class="mb-off">' + esc(ntOff(p)) + '</em>' : '') + '</div></div>') + '</div>').join('') + '</div>';

  templates['notebook'] = (lists) => '<div class="nb-book">' + lists.map((list) => '<div class="nb-page"><i class="nb-margin"></i><div class="nb-head">Today\'s picks</div>' +
    pgPane('nb-rows', list, (p, i) => '<div class="nb-row"><span class="nb-no">' + (i + 1) + '.</span><div class="nb-txt">' +
      ntTxt('nb-name nt-l2', p.name) + ntTxt('nb-title nt-l1', p.promo_title) + '</div><div class="nb-price"><span class="nb-was">' + ntWas(p, '') +
      (ntOff(p) ? '<i class="nb-off">' + esc(ntOff(p)) + '</i>' : '') + '</span><b class="nb-now">' + ntNow(p) + '</b></div></div>') + '</div>').join('') + '</div>';

  const getJSON = async (path) => {
    const r = await fetch(path, { cache: 'no-store' });
    if (!r.ok) {
      const err = new Error('HTTP ' + r.status);
      err.status = r.status;
      if (r.status === 409) err.reason = (await r.json().catch(() => ({}))).reason;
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
    const look = (cfg.accent ? '--accent:' + cfg.accent + ';--on-accent:' + readableOn(cfg.accent) + ';--accent-ink:' + (readableOn(cfg.accent) === '#ffffff' ? cfg.accent : '#111111') + ';' : '') +
      (cfg.footer_text ? '--foot-text:' + cfg.footer_text + ';' : '') +
      (cfg.background && plain ? 'background:' + cfg.background + ';color:' + readableOn(cfg.background) + ';' : '');
    // the group's QR code, when it has one: the look places it (see .qr in app.css), above the slides and banners
    const qr = cfg.qr ? '<div class="qr"><img src="' + esc(cfg.qr) + '" alt="QR code"></div>' : '';
    // the group's special event, when it has one: a frame around the screen and the event's colors (see .ev- in app.css)
    const frame = cfg.event ? '<div class="ev-frame"></div>' : '';
    return '<div class="stage ' + cfg.template + ' ' + orientation + (isMulti(cfg.template) ? ' multi' : '') + (footed ? ' has-foot' : '') + (cfg.qr ? ' has-qr' : '') + (cfg.event ? ' ev-' + esc(cfg.event) : '') +
      '" style="width:' + cfg.width + 'px;height:' + cfg.height + 'px;--slide-ms:' + cfg.slide_seconds * 1000 + 'ms;' + look + '">' +
      '<div class="track"></div><div class="banners">' + banners.map(bannerHTML).join('') + '</div>' + frame + qr +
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
    screenEl.querySelectorAll('.msg, .taken').forEach((m) => m.remove());
    screenEl.appendChild(el);
    stage = el;
    track = el.querySelector('.track');
    bar = el.querySelector('.progress i');
    items = Array.from(track.children);
    fit();
    el.classList.add('entering');
    void el.offsetWidth; // apply the start state first, so the fade runs
    el.classList.remove('entering');
    if (old) {
      // the old stage fades out silent: its videos pause now, and its players are removed when it goes
      old.querySelectorAll('.yt-slot').forEach((s) => pauseYT(s));
      setTimeout(() => {
        old.querySelectorAll('.yt-slot').forEach((s) => stopYT(s));
        old.remove();
      }, FADE_MS);
    }
  };

  // ---- YouTube videos ----
  // A promo with a YouTube link shows its video in place of the picture, for the whole video: the slide moves on when the
  // video ends. If the video cannot play, the picture comes back and the slide waits slide_seconds, like any other promo.
  // A video starts when its slide shows and pauses when the slide goes. Only the first video of a slide has sound, and only
  // when the group allows it. If the browser blocks the sound, the video plays muted.
  let ytLoad = null;
  const loadYouTube = () => {
    if (window.YT && window.YT.Player) return Promise.resolve();
    if (!ytLoad) {
      ytLoad = new Promise((ok, fail) => {
        window.onYouTubeIframeAPIReady = () => ok();
        const s = document.createElement('script');
        s.src = 'https://www.youtube.com/iframe_api';
        s.onerror = () => fail(new Error('youtube'));
        document.head.appendChild(s);
      });
    }
    return ytLoad;
  };

  // The player of one video. Its state is kept on the slot element (the .yt-slot div).
  const makePlayer = (s) => {
    if (!s.isConnected || s._done) return;
    const target = document.createElement('div');
    s.appendChild(target);
    s._ready = false;
    s._yt = new YT.Player(target, {
      videoId: s.dataset.yt,
      width: '100%',
      height: '100%',
      playerVars: { controls: 0, rel: 0, modestbranding: 1, playsinline: 1, origin: location.origin },
      events: {
        onReady: () => {
          s._ready = true;
          if (s._want) playYT(s);
        },
        onStateChange: (e) => onYT(s, e.data),
        onError: () => failYT(s),
      },
    });
  };

  const playYT = (s) => {
    const p = s._yt;
    p.seekTo(0, true);
    if (s._sound) p.unMute(); else p.mute();
    p.playVideo();
    // a browser may block sound until someone touches the page: if the video has not started, play it muted
    if (s._sound) {
      setTimeout(() => {
        if (s._want && !s._done && ![1, 3].includes(p.getPlayerState())) {
          p.mute();
          p.playVideo();
        }
      }, 3000);
    }
  };

  const startYT = (s) => {
    s._want = true;
    s._done = false;
    // the watchdog: a video that does not start within 15 seconds falls back to its picture
    clearTimeout(s._timer);
    s._timer = setTimeout(() => failYT(s), 15000);
    if (s._ready) playYT(s);
  };

  const pauseYT = (s) => {
    s._want = false;
    clearTimeout(s._timer);
    if (s._ready) s._yt.pauseVideo();
  };

  // Removes the player and its frame.
  const stopYT = (s) => {
    clearTimeout(s._timer);
    s._want = false;
    s._ready = false;
    if (s._yt) {
      try {
        s._yt.destroy();
      } catch (e) {
        // the frame is already gone
      }
      s._yt = null;
    }
  };

  // A playing video has a length, so the slide waits for its end. A live stream has no length and would never end, so it
  // falls back to the picture. A video that stalls is given its length plus 60 seconds, so no slide waits forever.
  const onYT = (s, state) => {
    if (!s._want || s._done) {
      if (state === 1 && s._yt) s._yt.pauseVideo(); // a hidden slide's video does not play
      return;
    }
    if (state === 1) {
      const d = s._yt.getDuration();
      if (!(d > 0)) return failYT(s);
      clearTimeout(s._timer);
      s._timer = setTimeout(() => failYT(s), (d + 60) * 1000);
    } else if (state === 0) {
      endYT(s);
    }
  };

  // The slide moves on when none of its videos is still to end or fail. A slide whose video failed waits slide_seconds.
  const finishSlide = (item) => {
    if (!item || items[index] !== item) return;
    if (Array.from(item.querySelectorAll('.yt-slot')).some((s) => !s._done)) return;
    clearTimeout(timer);
    timer = setTimeout(() => showItem((index + 1) % items.length), item._ytFailed ? cfg.slide_seconds * 1000 : 0);
  };

  const endYT = (s) => {
    if (s._done) return;
    s._done = true;
    s._want = false;
    clearTimeout(s._timer);
    finishSlide(s.closest('.item'));
  };

  // The video cannot play: the picture takes its place. The slide then waits slide_seconds.
  const failYT = (s) => {
    if (s._done || !s.isConnected) return;
    s._done = true;
    const item = s.closest('.item');
    stopYT(s);
    item._ytFailed = true;
    if (s.dataset.pic) s.outerHTML = media({ picture: s.dataset.pic, video: s.dataset.video === '1' });
    else s.remove();
    if (items[index] === item) item.querySelectorAll('video').forEach((v) => v.play().catch(() => {}));
    finishSlide(item);
  };

  // Starts the players of a new stage. The first video of a slide has sound when the group allows it; the others play muted.
  const setupYouTube = (el) => {
    const slots = Array.from(el.querySelectorAll('.yt-slot'));
    if (!slots.length) return;
    el.querySelectorAll('.item').forEach((item) =>
      item.querySelectorAll('.yt-slot').forEach((s, i) => {
        s._sound = !!cfg.youtube_sound && i === 0;
      }));
    // when the player code does not load within 10 seconds, every video falls back to its picture
    const loaded = Promise.race([loadYouTube(), new Promise((_, no) => setTimeout(() => no(new Error('timeout')), 10000))]);
    loaded.then(() => slots.forEach((s) => makePlayer(s)), () => {
      ytLoad = null;
      slots.forEach((s) => failYT(s));
    });
  };

  // ---- What this screen showed, for the client's report ----
  // Once a second, the promos of the slide on screen and the banners over it get the time that passed. A slide counts as
  // shown once each time it comes on. The numbers go to the server once a minute, in batches of 15 minutes at most. While
  // the server cannot be reached they wait here, up to 3 days, and are lost when the TV is turned off.
  // A preview, and a page in a hidden browser tab, count nothing.
  let slides = [];      // for each slide, the ids of its promos
  let bannerIDs = [];
  let isNew = false;    // the slide on screen was not counted yet
  let batches = [];     // [{at, shown: {id: [times, seconds]}}], oldest first
  let sending = null;   // the batch on its way to the server: nothing more goes into it
  let lastTick = performance.now(); // not the clock: a TV's clock may be wrong, and jump
  const tick = () => {
    const now = performance.now();
    const seconds = Math.min(5, (now - lastTick) / 1000); // after a sleep only a little is counted
    lastTick = now;
    if (!stage || document.hidden) return;
    let b = batches[batches.length - 1];
    if (!b || b === sending || now - b.at > 15 * 60000) {
      b = { at: now, shown: {} };
      batches = batches.slice(-288).concat(b);
    }
    const add = (id, times) => {
      const n = b.shown[id] || (b.shown[id] = [0, 0]);
      n[0] += times;
      n[1] += seconds;
    };
    (slides[index] || []).forEach((id) => add(id, isNew ? 1 : 0));
    bannerIDs.forEach((id) => add(id, 0));
    isNew = false;
  };
  const report = async () => {
    if (sending) return;
    try {
      while (batches.length) {
        sending = batches[0];
        const shown = {};
        Object.keys(sending.shown).forEach((id) => { shown[id] = [sending.shown[id][0], Math.round(sending.shown[id][1])]; });
        const late = new Promise((_, no) => setTimeout(() => no(new Error('timeout')), 30000)); // a request that hangs must not stop the next ones
        const r = await Promise.race([late, fetch(base + '/shown' + who, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ ago: Math.round((performance.now() - sending.at) / 1000), shown }),
        })]);
        if (r.status >= 500 || r.status === 429) break; // try again in a minute; any other refusal would be refused again
        const sent = sending;
        batches = batches.filter((b) => b !== sent);
      }
    } catch (e) {
      // no connection: the batch stays for the next try
    }
    sending = null;
  };

  const showItem = (n) => {
    index = n;
    isNew = true;
    track.style.setProperty('--i', n);
    items.forEach((el, k) => {
      el.classList.toggle('on', k === n);
      // a video plays only while its slide shows; the others pause, so no hidden video uses the screen's power or bandwidth
      el.querySelectorAll('video').forEach((v) => (k === n ? v.play().catch(() => {}) : v.pause()));
      el.querySelectorAll('.yt-slot').forEach((s) => (k === n ? startYT(s) : pauseYT(s)));
    });
    // restart the progress bar
    bar.style.animation = 'none';
    void bar.offsetWidth;
    bar.style.animation = '';
    clearTimeout(timer);
    // a slide with YouTube videos moves on when they end (see finishSlide); any other slide waits slide_seconds
    items[n]._ytFailed = false;
    if (!items[n].querySelector('.yt-slot')) timer = setTimeout(() => showItem((index + 1) % items.length), cfg.slide_seconds * 1000);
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
    const pages = slidesOf(promos.filter((p) => p.kind !== 'banner'));
    if (!pages.length && !banners.length) {
      clearTimeout(timer);
      say('No promos right now. This screen updates by itself.');
      return;
    }
    const shown = pages.length ? pages : [[]];
    // a promo that is in two sections of one slide is on screen once
    slides = shown.map((slide) => Array.from(new Set([].concat(...slide).map((p) => p.id))));
    bannerIDs = banners.map((p) => p.id);
    mountStage(stageHTML(banners), shown.map((slide) => '<div class="item">' + (slide.length ? templates[cfg.template](slide) : '') + '</div>').join(''));
    setupYouTube(stage);
    showItem(Math.min(index, items.length - 1));
  };

  // Reads the settings and the promos. When either changed, the screen shows the new version with a fade. Otherwise nothing moves.
  let change = null;
  let every = null;
  let events = null;
  let blocked = false;
  let counting = false;
  const refresh = async () => {
    if (blocked) return;
    try {
      const fresh = await getJSON(base + '/config' + who);
      const data = await getJSON(base + '/promos' + who);
      if (blocked) return;
      const sig = JSON.stringify([fresh, data.promos]);
      if (sig !== lastSig) {
        lastSig = sig;
        cfg = fresh;
        document.title = cfg.name;
        list = data.promos;
        render(list);
      }
      // a slide starts or stops at a set minute: read again just after it. Up to 2 seconds later, so screens do not all ask at once.
      clearTimeout(change);
      if (data.next_change_in > 0) change = setTimeout(refresh, data.next_change_in * 1000 + Math.random() * 2000);
    } catch (e) {
      if (blocked) return;
      if (e.status === 409) return block(e.reason);
      // try again soon: a slide may have to start or stop now
      clearTimeout(change);
      change = setTimeout(refresh, 30000);
      // keep the last good list on screen. Show the waiting message when nothing is on screen yet,
      // or at once when the client is turned off (403).
      if (!stage || e.status === 403) {
        lastSig = '';
        say('Waiting for promos. Trying again soon.');
      }
    }
  };

  // The page shown in place of the slides when another page has this screen: why, and how to get a screen for this TV too.
  // The price and the QR code (it opens the purchase form on a phone) come after it, so the page itself shows at once.
  const showTaken = (tab) => {
    const say2 = (id, en) => id + '<small>' + en + '</small>';
    const step = (id, en) => '<li><span>' + say2(id, en) + '</span></li>';
    say('');
    screenEl.innerHTML = '<div class="taken"><section class="tk-why"><img class="tk-logo" src="/site/logo-light.svg" alt="TAMPILNO"><div>' +
      (tab ? '<h1>Layar ini sudah terbuka di jendela lain</h1><p>' + say2('Satu layar hanya untuk satu TV atau jendela.', 'This screen is open in another window. One screen is for one TV or window.') + '</p>'
        : '<h1>Layar ini sedang dipakai di TV lain</h1><p>' + say2('Satu layar hanya untuk satu TV.', 'This screen is in use on another TV. One screen is for one TV.') + '</p>') +
      '</div><div class="tk-move">' + (tab ? '<button type="button" class="tk-here">' + say2('Tampilkan di jendela ini', 'Show it in this window') + '</button>'
        : '<p>' + say2('Pindah TV? Matikan TV yang lama dan tunggu 2 menit. Layar ini mulai sendiri.', 'Moving to this TV? Turn the old TV off and wait 2 minutes. This screen starts by itself.') + '</p>') +
      '</div></section><section class="tk-buy"><h2>' + say2('Mau tampil di TV ini juga? Tambah layar.', 'Want to show on this TV too? Add a screen.') + '</h2><p class="tk-price"></p>' +
      '<div class="tk-row"><div class="tk-scan" hidden><img class="tk-qr" alt="">' + say2('Pindai dengan HP', 'Scan with a phone') + '</div><ol>' +
      step('Beli kuota layar', 'Buy screen quota') +
      step('Buat layar baru', 'Make a new screen') +
      step('Buka tautan layar baru di TV ini', 'Open the link of the new screen on this TV') +
      '</ol></div><a class="tk-go" href="/billing?dialog=buy-quota">Beli kuota layar<small>Buy screen quota</small></a></section></div>';
    const $ = (c) => screenEl.querySelector('.tk-' + c);
    if (tab) $('here').onclick = () => location.reload();
    getJSON(base + '/more').then((m) => {
      if (!$('go')) return;
      $('go').href = m.url;
      if (m.qr) {
        $('qr').src = m.qr;
        $('scan').hidden = false;
      }
      // a client that is not billed only adds a screen
      if (!m.url.includes('/billing')) {
        screenEl.querySelector('.taken li').remove();
        $('go').innerHTML = say2('Tambah layar', 'Add a screen');
      }
      if (m.price > 0) $('price').innerHTML = '<b>' + esc(money(m.price, 'IDR')) + '</b> per layar per bulan<small>per screen per month</small>';
    }, () => {});
  };

  // Another page has this screen now. "tab": a newer page in this browser, so this one stays closed. Else another TV: this
  // one asks again every 20 seconds, and starts when the other is off.
  const block = (reason) => {
    if (blocked) return;
    blocked = true;
    clearTimeout(timer);
    clearTimeout(change);
    clearInterval(every);
    if (events) events.close();
    lastSig = '';
    showTaken(reason === 'tab');
    if (reason === 'tab') return;
    // it goes on in this page, not with a reload: a browser without storage would come back as yet another TV
    const ask = setInterval(() => getJSON(base + '/config' + who + '&open=1').then(() => {
      if (!blocked) return;
      clearInterval(ask);
      blocked = false;
      start();
    }, () => {}), 20000);
  };

  // The server writes "changed" after each save. The screen then reads again, shortly after the last save of a burst.
  // The timer in start() stays as a backup for when the connection drops.
  const listen = () => {
    let soon = null;
    const check = () => {
      clearTimeout(soon);
      soon = setTimeout(refresh, 300);
    };
    events = new EventSource(base + '/events' + who);
    events.addEventListener('changed', check);
    events.addEventListener('taken', (e) => block(e.data));
    events.addEventListener('open', check); // catches saves made while the connection was down
  };

  // A page that starts tells the other pages in this browser. They ask the server at once whether they still have the
  // screen, and do not wait for the next ping (up to 25 seconds). A browser without this waits for the ping.
  let tabs = null;
  if (!preview) {
    try {
      tabs = new BroadcastChannel('tampilno.' + key);
      tabs.onmessage = () => { if (cfg) refresh(); }; // before its own start is answered, a page has nothing to check yet
    } catch (e) { /* the ping does it */ }
  }

  const start = async () => {
    try {
      cfg = await getJSON(base + '/config' + who + '&open=1');
      if (tabs) tabs.postMessage(1);
    } catch (e) {
      if (e.status === 409) return block(e.reason);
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
    if (blocked) return;
    every = setInterval(refresh, cfg.refresh_seconds * 1000);
    listen();
    if (!preview) {
      if (counting) return;
      counting = true;
      lastTick = performance.now();
      setInterval(tick, 1000);
      setInterval(report, 60000);
    } else {
      // a preview is for looking, not for a TV: it says so, and stops after 10 minutes
      const mark = document.createElement('div');
      mark.className = 'preview-mark';
      mark.textContent = 'Pratinjau / Preview';
      document.body.appendChild(mark);
      setTimeout(() => {
        blocked = true;
        clearTimeout(timer);
        clearTimeout(change);
        clearInterval(every);
        events.close();
        mark.remove();
        say('Pratinjau selesai. Muat ulang halaman untuk melihat lagi. / The preview has ended. Reload the page to see it again.');
      }, 10 * 60000);
    }
  };

  window.addEventListener('resize', fit);
  start();
})();
