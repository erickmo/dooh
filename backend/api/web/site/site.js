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
  const show = [['kopi', 'seoul'], ['kue', 'lookbook'], ['stroberi', 'keynote'], ['teh', 'seoul']];
  const quiet = ['seoul', 'lookbook', 'keynote', 'gold-reserve']; // calm looks: a sample shows its price only, no discount
  const dots = (n) => String(n).replace(/\B(?=(\d{3})+$)/g, '.');
  const num = (s) => Number(String(s).replace(/\D/g, '').slice(0, 9));
  let title = samples.kopi[1], lastPrice = 0, old = 0, tall = false, picture = '', own = '', last = '', timer = null, step = 0;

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

  // the main TV, the small one by the look's description, and on a wide window the two beside it: every one is the real player
  const room = document.querySelector('.room'), sides = matchMedia('(min-width: 821px)').matches ? [...room.querySelectorAll('.side iframe')] : [];
  const screens = [{ el: tv, ready: false }, { el: $('mini'), ready: false }, ...sides.map((el) => ({ el: el, w: +el.dataset.w, h: +el.dataset.h, ready: false }))];

  const send = (only) => { // only: one screen that has just started
    const price = num(form.price.value) || lastPrice, was = quiet.includes(look().value) ? 0 : old;
    lastPrice = price; // an empty price box keeps the last price on the TV, so it never shows Rp 0
    box.classList.toggle('is-tall', tall); $('mini').parentNode.classList.toggle('is-tall', tall);
    // the phone beside the TV shows the same promo
    $('hp-name').textContent = form.product.value.trim() || 'Nama produk Anda';
    $('hp-price').textContent = 'Rp ' + dots(price);
    for (const id of ['hp-photo', 'shot']) if ($(id).getAttribute('src') !== picture) $(id).src = picture;
    const promos = [{
        id: 1001, kind: 'promo', section_id: 1, name: form.product.value.trim() || 'Nama produk Anda', promo_title: title, caption: '',
        price: price || null, old_price: was > price ? was : null, currency: 'IDR', promo_start: null, promo_end: null, show_time: false,
        discount_percent: price && was > price ? Math.round((1 - price / was) * 100) : null, picture: picture, youtube_id: '', video: false,
    }];
    for (const s of only ? [only] : screens) if (s.ready) s.el.contentWindow.postMessage({
      config: { template: look().value, width: s.w || (tall ? 1080 : 1920), height: s.h || (tall ? 1920 : 1080) }, promos: promos,
    }, location.origin);
    // play the "sent" light again, but only for a real change
    const now = JSON.stringify([promos, look().value]);
    if (last && now !== last) { room.classList.remove('sent'); void room.offsetWidth; room.classList.add('sent'); }
    last = now;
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
    $('scene').scrollIntoView({ behavior: calm ? 'auto' : 'smooth', block: 'start' });
  }));

  window.addEventListener('message', (e) => {
    const s = screens.find((x) => x.el.contentWindow === e.source);
    if (s && e.origin === location.origin && e.data === 'tv-ready') { s.ready = true; send(s); }
  });
  load('kopi'); wear('seoul'); send();
  for (const s of screens) s.el.src = 'tv.html'; // set here, so the page is ready to answer before the TV asks
  if (!matchMedia('(prefers-reduced-motion: reduce)').matches) {
    timer = setInterval(() => { if (!document.hidden) play(); }, 7000);
    $('pause').hidden = false;
    // the room turns a little towards the mouse
    if (matchMedia('(hover: hover)').matches) document.querySelector('.hero').addEventListener('pointermove', (e) => {
      room.style.setProperty('--mx', (e.clientX / innerWidth * 2 - 1).toFixed(2)); room.style.setProperty('--my', (e.clientY / innerHeight * 2 - 1).toFixed(2));
    });
  }

  // the sign-up bar at the bottom comes in once the button at the top is out of sight
  new IntersectionObserver((all) => {
    const e = all[all.length - 1]; // the newest, when several come at once
    const on = !e.isIntersecting && e.boundingClientRect.top < 0;
    $('stick').classList.toggle('on', on); $('stick').inert = !on;
  }, { rootMargin: '-80px 0px 0px' }).observe($('herobtn'));

  // The offer of a free screen: a few seconds after the page opens, never while the visitor types, and once a week at most. The console turns it on or off.
  const offer = () => {
    const pop = $('pop'), week = 7 * 86400000;
    const keep = (at) => { try { if (at) localStorage.setItem('pop', at); return Number(localStorage.getItem('pop')); } catch (e) { return 0; } }; // storage may be blocked
    if (!pop.showModal || Date.now() - keep() < week) return;
    const open = () => {
      if (document.hidden || document.activeElement.matches('input')) { setTimeout(open, 3000); return; }
      keep(Date.now());
      pop.showModal();
    };
    setTimeout(open, 6000);
    pop.addEventListener('click', (e) => { if (e.target === pop || e.target.closest('[data-close]')) pop.close(); }); // the dark area around it is the dialog itself
  };

  // how many screens are free, and the lowest price of a paid screen, are settings of the server
  fetch('/api/register/status').then((r) => r.json()).then((s) => {
    if (s.free_screens > 0) document.querySelectorAll('[data-free]').forEach((el) => { el.textContent = s.free_screens; });
    if (s.popup && s.open && s.free_screens > 0) offer();
    if (s.price_from) {
      $('mulai-harga').textContent = s.price_from.price_per_month.toLocaleString('id-ID');
      // the first paid screen comes right after the free ones
      if (s.price_first && s.price_first.price_per_month > s.price_from.price_per_month) {
        $('kedua-harga').textContent = s.price_first.price_per_month.toLocaleString('id-ID');
        $('kedua-nomor').textContent = s.free_screens + 1;
        $('mulai-kedua').hidden = false;
      }
      if (s.price_from.from_screens > 1) $('mulai-jumlah').textContent = ` untuk ${s.price_from.from_screens} layar berbayar atau lebih`;
      $('mulai').hidden = false;
    }
  }).catch(() => {});
})();
