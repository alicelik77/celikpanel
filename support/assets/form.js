/* The report form. Without this script the browser posts the form itself and the program answers with a
   page; with it:
   - when the person begins to fill in the form, a one-time ticket is fetched and a worker does a short
     computation for it (work.js). A ticket that has gone stale is renewed while sending, without a word.
   - pictures are listed with a button to take each out, and made smaller in this browser before they are
     sent, so that the whole form fits into the one request the web server in front lets through.
   - the answer is shown on this page. After a failure everything stays in the form.
   Nothing is kept in the browser. The texts come from the form's data attributes. */
(function () {
  'use strict';
  var form = document.getElementById('report');
  if (!form || !window.fetch || !window.FormData || !window.Promise || !HTMLCanvasElement.prototype.toBlob) return;
  var T = form.dataset, said = document.getElementById('said'), button = form.querySelector('button[type="submit"]');
  var input = document.getElementById('f-pictures'), chosen = document.getElementById('chosen');
  var opened = Date.now(), busy = false, files = [], MOST = 3;
  var field = function (name) { return form.elements.namedItem(name); };

  function show(kind, title, lines) {
    said.className = 'said ' + kind;
    said.textContent = '';
    var strong = said.appendChild(document.createElement('strong'));
    strong.textContent = title;
    lines.forEach(function (line) { said.appendChild(document.createElement('p')).textContent = line; });
    said.hidden = false;
  }
  function failed(answer) {
    show('bad', answer.outcome === 'unknown' ? T.unknown : T.failed, [answer.text || T.server, T.kept]);
    var bad = answer.field === 'pictures' ? input : answer.field && field(answer.field);
    if (bad && bad.setAttribute) bad.setAttribute('aria-invalid', 'true');
    said.focus();
  }

  /* ---------------------------------------------------------------- the pictures */
  function list() {
    chosen.textContent = '';
    files.forEach(function (file, i) {
      var li = chosen.appendChild(document.createElement('li'));
      li.appendChild(document.createElement('span')).textContent = file.name;
      var out = li.appendChild(document.createElement('button'));
      out.type = 'button';
      out.className = 'link';
      out.textContent = T.remove;
      out.setAttribute('aria-label', T.remove + ': ' + file.name);
      out.addEventListener('click', function () { files.splice(i, 1); list(); input.focus(); });
    });
    chosen.hidden = !files.length;
  }
  input.classList.add('listed');     /* its own "no file chosen" would be wrong beside the list */
  input.addEventListener('change', function () {
    var more = Array.prototype.slice.call(input.files), wrong = '';
    more.forEach(function (file) {
      if (file.type !== 'image/png' && file.type !== 'image/jpeg') wrong = T.type;
      else if (files.length >= MOST) wrong = T.many;
      else files.push(file);
    });
    input.value = '';     /* the list holds them now; the same file can be chosen again */
    input.removeAttribute('aria-invalid');
    list();
    if (wrong) { show('bad', wrong, []); said.focus(); } else if (!busy) said.hidden = true;
  });

  function toBlob(canvas, quality) {
    return new Promise(function (resolve, reject) {
      canvas.toBlob(function (b) { if (b) resolve(b); else reject(new Error('picture')); }, 'image/jpeg', quality);
    });
  }
  /* The picture as a JPEG of at most room bytes: first at most 2000 pixels on its longer side, then smaller
     steps until it fits. The browser turns a photo the right way up by itself. */
  function shrink(file, room) {
    return createImageBitmap(file).then(function (img) {
      var tries = [];
      [2000, 1600, 1280, 1000, 800].forEach(function (side) { [0.85, 0.7, 0.55].forEach(function (q) { tries.push([side, q]); }); });
      var canvas = document.createElement('canvas'), drawn = 0;
      function next(i) {
        if (i === tries.length) return Promise.reject(new Error('large'));
        if (drawn !== tries[i][0]) {
          drawn = tries[i][0];
          var by = Math.min(1, drawn / Math.max(img.width, img.height));
          canvas.width = Math.max(1, Math.round(img.width * by));
          canvas.height = Math.max(1, Math.round(img.height * by));
          var c = canvas.getContext('2d');
          c.fillStyle = '#fff';
          c.fillRect(0, 0, canvas.width, canvas.height);
          c.imageSmoothingQuality = 'high';
          c.drawImage(img, 0, 0, canvas.width, canvas.height);
        }
        return toBlob(canvas, tries[i][1]).then(function (b) { return b.size <= room ? b : next(i + 1); });
      }
      return next(0);
    });
  }
  /* All pictures within the room of one request. The smallest are looked at first: what they leave over goes to
     the others. A picture that fits its share is sent as it is. */
  var ready = null, readyFor = '';
  function pictures() {
    var mark = files.map(function (f) { return f.name + '/' + f.size + '/' + f.lastModified; }).join('|');
    if (ready && readyFor === mark) return ready;     /* sent again: the same bytes, so the same report */
    readyFor = mark;
    var room = Number(T.room), out = [];
    var order = files.map(function (f, i) { return i; }).sort(function (a, b) { return files[a].size - files[b].size; });
    var work = Promise.resolve();
    order.forEach(function (at, n) {
      work = work.then(function () {
        var share = Math.floor(room / (order.length - n));
        return files[at].size <= share ? files[at] : shrink(files[at], share);
      }).then(function (blob) { out[at] = blob; room -= blob.size; });
    });
    ready = work.then(function () { return out; });
    ready.catch(function () { ready = null; });
    return ready;
  }

  /* ---------------------------------------------------------------- the ticket */
  var proof = null;
  function compute(t) {
    return new Promise(function (resolve, reject) {
      var worker = new Worker(T.work);
      var end = function (work) { clearTimeout(timer); worker.terminate(); if (work) resolve({ ticket: t.ticket, work: work }); else reject(new Error('work')); };
      var timer = setTimeout(end, 60000);
      worker.onmessage = function (e) { end(e.data); };
      worker.onerror = function () { end(); };
      worker.postMessage({ nonce: t.nonce, parts: t.parts, bits: t.bits });
    });
  }
  function prepare() {
    if (proof) return proof;
    if (!window.Worker) return Promise.resolve(null);
    proof = fetch(T.ticket, { method: 'POST', credentials: 'same-origin', cache: 'no-store', redirect: 'error' })
      .then(function (res) { if (!res.ok) throw new Error('no ticket'); return res.json(); })
      .then(compute)
      .catch(function () { proof = null; return null; });
    return proof;
  }
  /* The ticket, but never a long wait for it: a slow computer sends without, and the report waits to be looked at. */
  function ticketNow() {
    return new Promise(function (resolve) {
      setTimeout(function () { resolve(null); }, 15000);
      prepare().then(resolve);
    });
  }
  form.addEventListener('focusin', prepare);
  form.addEventListener('input', function (e) {
    prepare();
    if (e.target.removeAttribute) e.target.removeAttribute('aria-invalid');
  });

  /* ---------------------------------------------------------------- sending */
  function send() {
    return Promise.all([ticketNow(), pictures()]).then(function (both) {
      field('ticket').value = both[0] ? both[0].ticket : '';
      field('work').value = both[0] ? both[0].work : '';
      var body = new FormData(form);
      body.delete('picture');
      both[1].forEach(function (blob) { body.append('picture', blob, 'picture'); });     /* the file's name stays here */
      show('', T.sending, []);
      var ctl = window.AbortController ? new AbortController() : null;
      var timer = setTimeout(function () { if (ctl) ctl.abort(); }, 120000);
      return fetch(form.action, { method: 'POST', body: body, headers: { Accept: 'application/json' }, credentials: 'same-origin',
        cache: 'no-store', redirect: 'error', signal: ctl ? ctl.signal : undefined })
        .then(function (res) {
          return res.json().catch(function () {     /* the web server in front answered, not the program */
            if (res.status === 413) return { outcome: 'refused', field: 'pictures', text: T.large };
            return { outcome: 'refused', text: T.server };
          });
        }, function () { return { outcome: 'unknown', text: T.network }; })
        .then(function (answer) { clearTimeout(timer); return answer; });
    }, function (err) {
      return { outcome: 'refused', field: 'pictures', text: err && err.message === 'large' ? T.large : T.type };
    });
  }
  form.addEventListener('submit', function (e) {
    e.preventDefault();
    if (busy) return;
    if (!field('what').value.trim()) { failed({ outcome: 'refused', field: 'what', text: T.missing }); return; }
    field('t').value = String(Date.now() - opened);
    busy = true;
    button.disabled = true;
    form.setAttribute('aria-busy', 'true');
    show('', files.length ? T.shrinking : T.sending, []);
    send().then(function (answer) {
      if (answer.reason !== 'ticket') return answer;
      proof = null;     /* gone stale: a new one, once */
      return send();
    }).then(function (answer) {
      busy = false;
      button.disabled = false;
      form.removeAttribute('aria-busy');
      if (answer.ok && answer.outcome === 'received') sent(answer);
      else failed(answer);
    });
  });
  function sent(answer) {
    var link = document.getElementById('sent-link');
    document.getElementById('sent-number').textContent = answer.number;
    link.href = answer.link;
    link.textContent = link.href;     /* the whole address */
    form.reset();
    files = [];
    proof = null;
    list();
    document.getElementById('ask').hidden = true;
    document.getElementById('sent').hidden = false;
    window.scrollTo(0, 0);
    document.getElementById('sent-title').focus();
  }

  /* ---------------------------------------------------------------- the copy button of the answer */
  window.copyLink();
})();
