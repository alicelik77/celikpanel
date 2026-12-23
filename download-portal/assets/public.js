// Small progressive additions; every page reads and works without them.
// - A page in another language than the reader's says at the top that it exists
//   in theirs. The line can be closed; that, and a language the reader picks,
//   is remembered in this browser only.
// - On a phone the menu folds behind a button (without this script it is open).
// - The install command gets a Copy button that copies exactly its text.
(function () {
  "use strict";
  var recall = function (key) { try { return window.localStorage.getItem(key); } catch (error) { return null; } };
  var remember = function (key, value) { try { window.localStorage.setItem(key, value); } catch (error) { /* a preference only */ } };
  var base = function (tag) { return String(tag || "").toLowerCase().split("-")[0]; };

  var choices = Array.prototype.slice.call(document.querySelectorAll("[data-set-lang]"));
  var pick = function () { remember("celikpanel-language", this.getAttribute("data-set-lang")); };
  choices.forEach(function (link) { link.addEventListener("click", pick); });

  (function () {
    if (recall("celikpanel-offer") === "closed") return;
    var here = base(document.documentElement.lang);
    var wanted = [recall("celikpanel-language")].concat(navigator.languages || [navigator.language]);
    for (var i = 0; i < wanted.length; i++) {
      var tag = base(wanted[i]);
      if (tag && tag === here) return;
      var link = tag && choices.filter(function (choice) { return base(choice.hreflang) === tag; })[0];
      if (!link) continue;
      var line = document.createElement("div"), offer = document.createElement("a"), close = document.createElement("button");
      line.className = "offer";
      line.lang = link.lang;
      line.dir = link.dir;
      offer.href = link.getAttribute("href") + window.location.hash;
      offer.textContent = link.getAttribute("data-offer");
      offer.setAttribute("data-set-lang", link.hreflang);
      offer.addEventListener("click", pick);
      close.type = "button";
      close.textContent = link.getAttribute("data-close");
      close.addEventListener("click", function () { remember("celikpanel-offer", "closed"); line.remove(); });
      line.append(offer, close);
      document.querySelector("header.doc").before(line);
      return;
    }
  })();

  document.querySelectorAll("[data-lang]").forEach(function (list) {
    document.addEventListener("click", function (event) { if (!list.contains(event.target)) list.open = false; });
    list.addEventListener("keydown", function (event) {
      if (event.key !== "Escape" || !list.open) return;
      list.open = false;
      list.querySelector("summary").focus();
    });
  });

  document.querySelectorAll("[data-menu]").forEach(function (button) {
    var menu = document.getElementById(button.getAttribute("aria-controls"));
    var set = function (open) {
      button.setAttribute("aria-expanded", String(open));
      menu.classList.toggle("open", open);
    };
    button.addEventListener("click", function () { set(button.getAttribute("aria-expanded") !== "true"); });
    menu.addEventListener("click", function (event) { if (event.target.closest("a")) set(false); });
    document.addEventListener("keydown", function (event) {
      if (event.key !== "Escape" || button.getAttribute("aria-expanded") !== "true") return;
      set(false);
      button.focus();
    });
  });

  document.querySelectorAll("[data-copy]").forEach(function (button) {
    var source = document.getElementById(button.getAttribute("data-copy"));
    if (!source || !navigator.clipboard) return;
    var original = button.textContent;
    var box = button.closest(".cmd");
    var status = box && box.querySelector("[data-copy-status]");
    var timer = 0;
    button.hidden = false;
    button.addEventListener("click", function () {
      var done = function (ok) {
        var said = button.getAttribute(ok ? "data-copied" : "data-failed");
        button.textContent = said;
        if (status) status.textContent = said;
        window.clearTimeout(timer);
        timer = window.setTimeout(function () { button.textContent = original; }, 2200);
      };
      navigator.clipboard.writeText(source.textContent || "").then(function () { done(true); }, function () { done(false); });
    });
  });
})();
