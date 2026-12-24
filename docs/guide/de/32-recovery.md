---
id: recovery
title: Grundlagen der Wiederherstellung für den Administrator
roles: [admin]
topics: []
keywords: [Wiederherstellung, unbekannt, hängt, antwortet nicht, erneut prüfen, journalctl, zurücksetzen, Hilfe]
---

Verwenden Sie zuerst die eigenen Seiten des Panels: Sie nennen den Grund, wer handelt, den nächsten Schritt und wie die Arbeit weitergeht. Öffnen Sie das Terminal nur, wenn eine Seite Sie dazu auffordert oder das Panel überhaupt nicht erreichbar ist.

## Wenn ein Ergebnis nicht bekannt ist {#unknown}

„Nicht bekannt“ ist nicht „fehlgeschlagen“: Die Antwort ging verloren, und das Panel sendet die Änderung nicht noch einmal.

1. Klicken Sie auf **Erneut prüfen**. Damit wird nur gelesen.
2. Es zeigt, ob die Änderung erfolgt ist, nicht erfolgt ist oder noch läuft.
3. Nur wenn sie nicht erfolgt ist, starten Sie sie erneut.

:::warning
Solange ein Ergebnis unbekannt ist, wiederholen Sie die Änderung nicht in einem anderen Tab, im Terminal oder mit einem Skript. Zwei Änderungen gleichzeitig können einen Zustand hinterlassen, den keine von beiden beabsichtigt hat.
:::

## Wenn das Panel nicht antwortet {#not-answering}

Ein Hinweis, dass das Panel nicht geantwortet hat, verschwindet meist von selbst, zum Beispiel wenn eine Aktualisierung es neu startet. Bleibt er, klicken Sie auf **Zugriff auf das Panel prüfen**. Gehostete Dienste laufen weiter (siehe [Den Server ohne CelikPanel betreiben](guide:without-panel)); `sudo systemctl status celikpanel-panel celikpanel-agent` zeigt, ob die eigenen Dienste des Panels laufen.

Nach einer nicht abgeschlossenen Aktualisierung zeigt **Status von Aktualisierung und Wiederherstellung**, was geschehen ist. Hält die automatische Wiederherstellung an, nennt diese Seite den genauen Befehl, der nur ihr Protokoll liest; führen Sie diesen aus. Siehe [Wenn eine Aktualisierung nicht abgeschlossen wird](guide:panel-settings#rollback).

## Bevor Sie etwas von Hand ändern {#by-hand}

- Lesen Sie zuerst **Technische Details**; der Code darin benennt das genaue Problem.
- Ändern Sie immer nur eine Sache und lassen Sie die Seite den Zustand dann erneut lesen.
- Notieren Sie, was Sie geändert haben, für alle, die Ihnen helfen.
- Geben Sie nie ein Passwort, einen privaten Schlüssel oder einen Lizenzschlüssel weiter.
