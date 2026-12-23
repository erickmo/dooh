// The sample TV of the website. It runs the real screen player (/player/app.js), but the settings and promos come
// from the page around it (site.js), not from the server. Nothing the visitor types leaves the browser.
(function () {
  'use strict';
  let data = { config: {}, promos: [] };
  let changed = null;
  let ready;
  const first = new Promise((ok) => { ready = ok; });
  window.fetch = async (path) => {
    await first;
    const body = String(path).includes('/config') ? Object.assign({
      name: 'Contoh layar', template: 'prime-time', width: 1920, height: 1080, slide_seconds: 8, refresh_seconds: 86400, items_per_page: 4,
      logo: '', news: [], accent: '', background: '', footer_text: '', logo_side: 'left', split: [1, 2, 3], qr: '', event: '', youtube_sound: false,
    }, data.config) : { promos: data.promos };
    return new Response(JSON.stringify(body), { headers: { 'Content-Type': 'application/json' } });
  };
  window.EventSource = class { addEventListener(name, fn) { if (name === 'changed') { changed = fn; fn(); } } };
  window.addEventListener('message', (e) => {
    if (e.origin !== location.origin || !e.data || !e.data.config) return;
    data = e.data;
    ready();
    if (changed) changed();
  });
  if (parent !== window) parent.postMessage('tv-ready', location.origin);
})();
