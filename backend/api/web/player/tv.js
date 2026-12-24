// The /tv page: a TV types the six-digit code from the dashboard and is sent to its screen.
// Written in old-style JavaScript on purpose, so the browsers of older TVs can run it.
(function () {
  'use strict';
  var form = document.getElementById('form');
  var input = document.getElementById('code');
  var button = document.getElementById('go');
  var note = document.getElementById('note');
  var boxes = document.getElementById('boxes');
  var cells = boxes.getElementsByTagName('b');
  var busy = false;

  var TEXT = {
    short: 'Ketik 6 angka kode. / Type the 6 digits of the code.',
    wrong: 'Kode salah, atau waktunya sudah habis. Minta kode baru di dasbor. / Wrong code, or it has run out. Get a new code on the dashboard.',
    many: 'Terlalu banyak percobaan. Coba lagi dalam satu jam. / Too many tries. Try again in an hour.',
    down: 'Tidak bisa terhubung. Periksa internet TV, lalu coba lagi. / Cannot connect. Check the internet of the TV and try again.',
    wait: 'Sebentar… / One moment…'
  };

  function digits() {
    return input.value.replace(/[^0-9]/g, '');
  }

  // each language on its own line; bad turns the boxes and the words to the error color
  function say(text, bad) {
    note.textContent = text.replace(' / ', '\n');
    form.className = bad ? 'bad' : '';
  }

  // the six drawn boxes show what is in the real, see-through field
  function draw() {
    var code = digits();
    for (var i = 0; i < cells.length; i++) {
      cells[i].textContent = code.charAt(i);
      cells[i].className = i < code.length ? 'full' : i === code.length ? 'next' : '';
    }
  }

  function focused() {
    boxes.className = document.activeElement === input ? 'code on' : 'code';
  }

  function done(text) {
    busy = false;
    button.disabled = false;
    say(text, true);
    draw();
    input.focus();
    input.select();
  }

  function send() {
    var code = digits();
    if (busy) return;
    if (code.length !== 6) {
      say(TEXT.short, true);
      return;
    }
    busy = true;
    button.disabled = true;
    say(TEXT.wait);
    var xhr = new XMLHttpRequest();
    xhr.open('POST', '/api/tv-code');
    xhr.timeout = 15000; // a server that never answers ends as "cannot connect", not as a page stuck on "One moment"
    xhr.setRequestHeader('Content-Type', 'application/json');
    xhr.onreadystatechange = function () {
      if (xhr.readyState !== 4) return;
      if (xhr.status === 200) {
        var path = '';
        try {
          path = JSON.parse(xhr.responseText).path || '';
        } catch (e) {
          path = '';
        }
        // only a screen address on this site is followed
        if (/^\/screen\/[0-9a-f]+\/$/.test(path)) {
          window.location.replace(path);
          return;
        }
        done(TEXT.down);
      } else if (xhr.status === 404 || xhr.status === 422) {
        // the box is emptied, so pressing OK again cannot send the same wrong code and use up a try
        input.value = '';
        done(TEXT.wrong);
      } else if (xhr.status === 429) {
        done(TEXT.many);
      } else {
        done(TEXT.down);
      }
    };
    xhr.send(JSON.stringify({ code: code }));
  }

  form.addEventListener('submit', function (e) {
    e.preventDefault();
    send();
  });
  // the code is sent as soon as the sixth digit is in, so a remote needs no extra press
  input.addEventListener('input', function () {
    if (digits().length > 6) input.value = digits().slice(0, 6);
    draw();
    if (form.className && digits().length) say(''); // typing again clears the last error
    if (digits().length === 6) send();
  });
  input.addEventListener('focus', focused);
  input.addEventListener('blur', focused);
  draw();
  focused();
})();
