/* The button that copies the private link; without this script it is not shown. */
window.copyLink = function () {
  'use strict';
  var copy = document.getElementById('copy'), link = document.getElementById('sent-link');
  if (!copy || !link || !navigator.clipboard) return;
  copy.hidden = false;
  copy.addEventListener('click', function () {
    var say = function (text) { document.getElementById('copy-said').textContent = text; };
    navigator.clipboard.writeText(link.href).then(function () { say(copy.dataset.copied); }, function () { say(copy.dataset.failed); });
  });
};
