// CelikPanel: the database tools' activity report (slice C1, 1 December 2026).
// The panel's door on port 1924 adds this file to the tools' pages and serves
// it itself (cmd/panel/dbtool_activity.go). A tool's own requests never keep
// the panel sign-in alive; this reports the person's own clicks, keys, wheel
// and touches in this window, at most once a minute, as the panel's own pages
// do (web/src/lib/sessionActivity.ts). It sends nothing else, reads nothing of
// the page, never touches the page's elements or storage, and never throws
// into the page.
//
// Veritabanı araçlarının etkinlik bildirimi: yalnız kişinin kendi tıklama,
// tuş, tekerlek ve dokunuşları, dakikada en çok bir kez bildirilir.
(function () {
  'use strict';
  try {
    var url = '/.celikpanel/activity';
    var every = 60000;
    var events = ['pointerdown', 'keydown', 'wheel', 'touchstart'];
    var last = 0;
    var settled = function () {};
    var note = function (event) {
      try {
        // Only the person's own events: one a page's script makes is not trusted.
        if (!event || event.isTrusted !== true) return;
        var now = Date.now();
        if (now - last < every || typeof fetch !== 'function') return;
        last = now;
        var sent = fetch(url, { method: 'POST', credentials: 'same-origin', keepalive: true, cache: 'no-store' });
        if (sent && typeof sent.then === 'function') sent.then(settled, settled);
      } catch (ignored) {
        // A lost report is not retried: the next event sends another.
      }
    };
    for (var i = 0; i < events.length; i++) {
      window.addEventListener(events[i], note, { passive: true, capture: true });
    }
  } catch (ignored) {
    // Never into the tool's page.
  }
})();
