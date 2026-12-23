// The website's sample TV: the visitor writes a promo and sees it on the real screen player (tv.html).
(function () {
  'use strict';
  const $ = (id) => document.getElementById(id);
  const tv = $('tv'), box = $('tvbox'), form = $('try');
  const samples = {
    kopi: ['Kopi Susu Gula Aren', 'Promo minggu ini', 22000, 28000],
    stroberi: ['Stroberi Segar 500 gram', 'Baru datang pagi ini', 35000, 45000],
    kue: ['Kue Kering Almond', 'Dipanggang hari ini', 48000, 60000],
    teh: ['Teh Herbal Hangat', 'Teman sore Anda', 18000, 24000],
  };
  // The TV plays these by itself until the visitor touches something.
  const show = [['kopi', 'prime-time'], ['stroberi', 'fresh-table'], ['kue', 'tokyo'], ['teh', 'seoul'], ['stroberi', 'mega-sale'], ['kopi', 'nusantara']];
  const dots = (n) => String(n).replace(/\B(?=(\d{3})+$)/g, '.');
  const num = (s) => Number(String(s).replace(/\D/g, '').slice(0, 9));
  let title = samples.kopi[1], lastPrice = 0, old = 0, tall = false, picture = '', own = '', ready = false, timer = null, step = 0;

  const look = () => form.querySelector('[name=look]:checked');
  // choose a style and say what it is like
  const wear = (name) => {
    const el = form.querySelector('[name=look][value="' + name + '"]');
    el.checked = true;
    const box = $('about'), dd = box.querySelectorAll('dd');
    box.querySelector('h3').textContent = el.parentNode.querySelector('span').textContent;
    box.querySelector('p').textContent = el.dataset.about;
    dd[0].textContent = el.dataset.feel; dd[1].textContent = el.dataset.best;
  };

  const send = () => {
    const price = num(form.price.value) || lastPrice;
    lastPrice = price; // an empty price box keeps the last price on the TV, so it never shows Rp 0
    box.classList.toggle('is-tall', tall);
    // the phone beside the TV shows the same promo
    $('hp-name').textContent = form.product.value.trim() || 'Nama produk Anda';
    $('hp-price').textContent = 'Rp ' + dots(price);
    for (const id of ['hp-photo', 'shot']) if ($(id).getAttribute('src') !== picture) $(id).src = picture;
    if (!ready) return;
    tv.contentWindow.postMessage({
      config: { template: look().value, width: tall ? 1080 : 1920, height: tall ? 1920 : 1080 },
      promos: [{
        id: 1001, kind: 'promo', section_id: 1, name: form.product.value.trim() || 'Nama produk Anda', promo_title: title, caption: '',
        price: price || null, old_price: old > price ? old : null, currency: 'IDR', promo_start: null, promo_end: null, show_time: false,
        discount_percent: price && old > price ? Math.round((1 - price / old) * 100) : null, picture: picture, youtube_id: '', video: false,
      }],
    }, location.origin);
  };
  const load = (key) => {
    const s = samples[key];
    picture = new URL('img/' + key + '.webp', location.href).pathname;
    form.product.value = s[0]; title = s[1]; form.price.value = dots(s[2]); old = s[3];
  };
  const stop = () => { clearInterval(timer); timer = null; $('pause').hidden = true; $('about').setAttribute('aria-live', 'polite'); };
  $('pause').addEventListener('click', stop);
  const play = () => { step = (step + 1) % show.length; load(show[step][0]); wear(show[step][1]); send(); };

  let wait = null;
  form.addEventListener('input', (e) => {
    stop();
    if (e.target.name === 'price') { e.target.value = num(e.target.value) ? dots(num(e.target.value)) : ''; old = 0; } // the sample's old price does not belong to a new price
    if (e.target.type === 'text') title = 'Promo hari ini';
    if (e.target.name === 'look') { tall = false; wear(e.target.value); }
    clearTimeout(wait);
    wait = setTimeout(send, e.target.type === 'text' ? 450 : 0);
  });
  form.addEventListener('focusin', stop);
  form.addEventListener('submit', (e) => { e.preventDefault(); send(); });
  $('file').addEventListener('change', (e) => {
    const f = e.target.files[0];
    if (!f || !/^image\//.test(f.type)) return;
    if (own) URL.revokeObjectURL(own);
    picture = own = URL.createObjectURL(f);
    title = 'Promo hari ini'; send();
  });
  // a look picked in the gallery goes to the TV at the top
  document.querySelectorAll('[data-look]').forEach((b) => b.addEventListener('click', () => {
    stop();
    wear(b.dataset.look); tall = b.dataset.shape === 'tall'; send();
    const calm = matchMedia('(prefers-reduced-motion: reduce)').matches;
    $('coba').scrollIntoView({ behavior: calm ? 'auto' : 'smooth', block: 'start' });
  }));

  const hello = () => { ready = true; send(); };
  window.addEventListener('message', (e) => { if (e.origin === location.origin && e.source === tv.contentWindow && e.data === 'tv-ready') hello(); });
  load('kopi'); wear('prime-time'); send();
  tv.src = 'tv.html'; // set here, so the page is ready to answer before the TV asks
  if (!matchMedia('(prefers-reduced-motion: reduce)').matches) {
    timer = setInterval(() => { if (!document.hidden) play(); }, 7000);
    $('pause').hidden = false;
  }

  // the sign-up bar at the bottom comes in once the button at the top is out of sight
  new IntersectionObserver(([e]) => {
    const on = !e.isIntersecting && e.boundingClientRect.top < 0;
    $('stick').classList.toggle('on', on); $('stick').inert = !on;
  }, { rootMargin: '-80px 0px 0px' }).observe($('herobtn'));

  // how many screens are free is a setting of the server
  fetch('/api/register/status').then((r) => r.json()).then((s) => {
    if (s.free_screens > 0) document.querySelectorAll('[data-free]').forEach((el) => { el.textContent = s.free_screens; });
  }).catch(() => {});
})();
