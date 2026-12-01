// CelikPanel: the database tools' activity report (slice C1, 1 December 2026).
// The panel's door on port 1924 adds this file to the tools' pages and serves
// it itself (cmd/panel/dbtool_activity.go). A tool's own requests never keep
// the panel sign-in alive; this reports the person's own clicks, keys, wheel
// and touches in this window, at most once a minute, as the panel's own pages
// do (web/src/lib/sessionActivity.ts). A definite refusal (401, 403 or 409:
// the window's sign-in has ended, is not this browser's, or the tool is being
// removed) stops the reports for good in this page. A report that fails
// otherwise (no network, any other answer than 204) does not start the
// minute: the next event may report again after ten seconds. It sends
// nothing else, reads nothing of the page, never touches the page's elements
// or storage, and never throws into the page.
//
// Veritabanı araçlarının etkinlik bildirimi: yalnız kişinin kendi tıklama,
// tuş, tekerlek ve dokunuşları, dakikada en çok bir kez bildirilir; kesin bir
// retten (401, 403, 409) sonra bu sayfada bir daha bildirilmez, başka bir
// başarısız bildirimden on saniye sonra yeniden denenebilir.
(function () {
  'use strict';
  try {
    var url = '/.celikpanel/activity';
    var every = 60000;
    var retry = 10000;
    var events = ['pointerdown', 'keydown', 'wheel', 'touchstart'];
    var last = 0;
    var wait = 0;
    var stopped = false;
    var failed = function () {
      wait = retry;
    };
    var answered = function (answer) {
      var status = answer ? answer.status : 0;
      if (status === 401 || status === 403 || status === 409) stopped = true;
      else if (status !== 204) wait = retry;
    };
    var note = function (event) {
      try {
        if (stopped) return;
        // Only the person's own events: one a page's script makes is not trusted.
        if (!event || event.isTrusted !== true) return;
        var now = Date.now();
        if (now - last < wait || typeof fetch !== 'function') return;
        last = now;
        wait = every;
        var sent = fetch(url, { method: 'POST', credentials: 'same-origin', keepalive: true, cache: 'no-store' });
        if (sent && typeof sent.then === 'function') sent.then(answered, failed);
        else failed();
      } catch (ignored) {
        // A report that could not be sent: the next event may try again
        // after ten seconds.
        wait = retry;
      }
    };
    for (var i = 0; i < events.length; i++) {
      window.addEventListener(events[i], note, { passive: true, capture: true });
    }
  } catch (ignored) {
    // Never into the tool's page.
  }
})();
