// Written by scripts/translations.mjs; do not edit by hand.
import type { Locale } from '../languages.ts';

export const moreOffline: Partial<Record<Locale, Record<string, string>>> = {
    de: {
        'restartingTitle': 'Das Panel startet neu', // f5670d33
        'restartingText': 'Während einer Aktualisierung startet das Panel neu; das dauert meist weniger als eine Minute. Diese Seite kehrt von selbst zum Panel zurück; es ist nichts zu tun.', // b1889408
        'waitingTitle': 'Es wird auf das Panel gewartet', // b14f2b01
        'waitingText': 'Das Panel hat gerade nicht geantwortet. Diese Seite prüft weiter und kehrt von selbst zum Panel zurück, wenn es antwortet.', // 9447a5db
        'answeringTitle': 'Das Panel antwortet wieder', // 274abf66
        'answering': 'Öffnen Sie das Panel, um fortzufahren.', // aa829b8e
        'unavailableTitle': 'Das Panel ist nicht erreichbar', // 36d67e6e
        'help': 'Diese Wiederherstellungsseite ist in Ihrem Browser gespeichert. Sie kann den aktuellen Zustand des Servers nicht bestätigen. Eine verlorene Verbindung beweist nicht, dass Ihre Aktualisierung fehlgeschlagen oder Ihre Lizenz abgelaufen ist.', // f4240b08
        'next': 'Prüfen Sie Ihre Verbindung. Diese Seite prüft alle 15 Sekunden erneut und kehrt von selbst zum Panel zurück, wenn es antwortet.', // 068af8cb
        'check': 'Verbindung prüfen', // be5dff52
        'checking': 'Die Verbindung wird geprüft…', // de9fc337
        'noAnswer': 'Derzeit keine Antwort vom Panel. Diese Seite hat keinen weiteren Vorgang gestartet.', // fa5de8ba
        'open': 'Panel öffnen', // 075b9441
        'reference': 'Gespeicherte Vorgangs-ID', // 7b8c98b2
        'referenceHelp': 'Diese ID ist ein Hinweis aus dem Browser, kein bestätigtes Ergebnis und keine Erlaubnis, es erneut zu versuchen.', // 4eef329a
        'owner': 'Wenn die Verbindung nicht zurückkommt', // 3fb65145
        'ownerHelp': 'Der Serveradministrator kann die Wiederherstellung über eine vorhandene SSH-Verbindung ansehen. Diese Befehle lesen nur den Status; sie starten keine Aktualisierung neu. Wenn Sie als root angemeldet sind, lassen Sie sudo weg.', // 38c50812
        'noReference': 'In diesem Browser ist keine Vorgangs-ID gespeichert. Bitten Sie den Serveradministrator, das Journal der Wiederherstellung anzusehen.', // c0558d73
        'journal': 'Das Journal der Wiederherstellung lesen', // 66fc14b1
        'status': 'Den Status dieses Vorgangs lesen', // 725b2a1f
        'view': 'Oder sehen Sie sich diesen Vorgang in Ihrem Browser an. Führen Sie dies auf Ihrem eigenen Computer aus und ersetzen Sie USER durch Ihr SSH-Konto:', // 0f1410c2
        'viewHelp': 'Öffnen Sie dann auf diesem Computer http://127.0.0.1:2084/ und geben Sie den vorübergehenden Code ein, der im SSH-Terminal angezeigt wird. Die Ansicht liest nur den Status. Ein älteres Wiederherstellungswerkzeug lehnt diesen Befehl ab; verwenden Sie dann stattdessen den Statusbefehl oben.', // 3f279df4
    },
    es: {
        'restartingTitle': 'El panel se está reiniciando', // f5670d33
        'restartingText': 'Durante una actualización el panel se reinicia, y suele tardar menos de un minuto. Esta página vuelve al panel por sí sola; no hay que hacer nada.', // b1889408
        'waitingTitle': 'Esperando al panel', // b14f2b01
        'waitingText': 'El panel no respondió ahora mismo. Esta página lo está comprobando y vuelve al panel por sí sola cuando responda.', // 9447a5db
        'answeringTitle': 'El panel responde de nuevo', // 274abf66
        'answering': 'Abra el panel para continuar.', // aa829b8e
        'unavailableTitle': 'No hay conexión con el panel', // 36d67e6e
        'help': 'Esta página de recuperación está guardada en su navegador. No puede confirmar el estado actual del servidor. Que se pierda la conexión no demuestra que la actualización haya fallado ni que su licencia haya caducado.', // f4240b08
        'next': 'Compruebe su conexión. Esta página lo intenta de nuevo cada 15 segundos y vuelve al panel por sí sola cuando responda.', // 068af8cb
        'check': 'Comprobar la conexión', // be5dff52
        'checking': 'Comprobando la conexión…', // de9fc337
        'noAnswer': 'El panel no responde en este momento. Esta página no ha iniciado ninguna otra operación.', // fa5de8ba
        'open': 'Abrir el panel', // 075b9441
        'reference': 'Referencia de operación guardada', // 7b8c98b2
        'referenceHelp': 'Este ID es solo una pista guardada en el navegador, no un resultado verificado ni un permiso para reintentar.', // 4eef329a
        'owner': 'Si no vuelve la conexión', // 3fb65145
        'ownerHelp': 'El administrador del servidor puede examinar la recuperación a través de una conexión SSH existente. Estos comandos solo leen el estado; no reinician ninguna actualización. Si inició sesión como root, omita sudo.', // 38c50812
        'noReference': 'No hay ninguna referencia de operación guardada en este navegador. Pida al administrador del servidor que examine el diario de recuperación.', // c0558d73
        'journal': 'Leer el diario de recuperación', // 66fc14b1
        'status': 'Leer el estado de esta operación', // 725b2a1f
        'view': 'O vea esta operación en su navegador. Ejecute esto en su propio equipo, sustituyendo USER por su cuenta SSH:', // 0f1410c2
        'viewHelp': 'Después abra http://127.0.0.1:2084/ en ese equipo e introduzca el código temporal que aparece en el terminal SSH. Esa vista solo lee el estado. Una herramienta de recuperación más antigua rechaza este comando; en ese caso, use el comando de estado de arriba.', // 3f279df4
    },
};
