// CelikPanel: the database tools' activity report (slice C1, 1 December 2026).
// The panel's door on port 1924 adds this file to the tools' pages and serves
// it itself (cmd/panel/dbtool_activity.go). A tool's own requests never keep
// the panel sign-in alive; this reports the person's own clicks, keys, wheel
// and touches in this window, at most once a minute, as the panel's own pages
// do (web/src/lib/sessionActivity.ts). Only a 409 (the tool is being removed
// or is not installed: the door has ended every window of it) stops the
// reports for good in this page. After a 401 or a 403 the next real event may
// report again only after the full minute, the same wait as after a 204: some
// of those answers leave the tools session alive and usable again once their
// cause clears (a licence missing, the account or subscription suspended, a
// team member's scope, the panel's address list, another client address, two
// panel cookies), so a page whose session came back counts again by itself,
// and a page whose session is gone sends at most one refused report a minute.
// A report that fails otherwise (no network, any other answer than 204, 401,
// 403 or 409) does not start the minute: the next event may report again
// after ten seconds. It sends nothing else, reads nothing of the page, never
// touches the page's elements or storage, and never throws into the page.
//
// Veritabanı araçlarının etkinlik bildirimi: yalnız kişinin kendi tıklama,
// tuş, tekerlek ve dokunuşları, dakikada en çok bir kez bildirilir. Yalnız
// 409'dan (araç kaldırılıyor ya da kurulu değil) sonra bu sayfada bir daha
// bildirilmez; 401 ya da 403'ten sonra, 204'teki gibi, tam bir dakika sonra
// yeniden bildirilebilir; başka bir başarısız bildirimden on saniye sonra
// yeniden denenebilir.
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
      // 204, 401, 403: the minute set when the report went out stays.
      if (status === 409) stopped = true;
      else if (status !== 204 && status !== 401 && status !== 403) wait = retry;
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
