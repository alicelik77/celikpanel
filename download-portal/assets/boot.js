// Runs in <head>, before the page is drawn. No visitor is ever sent to another
// language: the switch and the line at the top (public.js) offer one. This file
// only takes an old address to its new one, together with the part of the page
// the address names (problems.html#CP-2026-1). The page follows the system's
// light or dark setting by itself (public.css). Every page works without it.
(function () {
  var root = document.documentElement;
  root.classList.add("js"); // the phone's menu folds only where the button can open it
  var hash = window.location.hash;
  var to = root.getAttribute("data-to"); // the small page of an old address
  // The parts of the old English home page, which stood where the Turkish one is.
  if (!to && root.lang === "tr" && root.getAttribute("data-page") === "home" && /^#(features|free|install)$/.test(hash)) to = "en/";
  if (to) window.location.replace(to + (to.indexOf("#") < 0 ? hash : ""));
})();
