/* The private link's key stands behind "#", which a browser never sends to a server. On the page that asks for
   the link this script takes it from the address and posts it, once. */
(function () {
  'use strict';
  window.copyLink();
  var form = document.getElementById('lookup');
  if (!form) return;
  function open() {
    var key = location.hash.slice(1);
    if (!/^[A-Za-z0-9_-]{27}$/.test(key)) return;
    form.elements.namedItem('key').value = key;
    form.action = location.pathname + '#' + key;     /* the address stays the private link */
    form.submit();
  }
  if (form.hasAttribute('data-open')) open();
  window.addEventListener('hashchange', open);
})();
