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
    fr: {
        'restartingTitle': 'Le panneau redémarre', // f5670d33
        'restartingText': 'Pendant une mise à jour, le panneau redémarre, ce qui prend généralement moins d’une minute. Cette page revient d’elle-même au panneau ; il n’y a rien à faire.', // b1889408
        'waitingTitle': 'Attente du panneau', // b14f2b01
        'waitingText': 'Le panneau n’a pas répondu à l’instant. Cette page vérifie et revient d’elle-même au panneau dès qu’il répond.', // 9447a5db
        'answeringTitle': 'Le panneau répond à nouveau', // 274abf66
        'answering': 'Ouvrez le panneau pour continuer.', // aa829b8e
        'unavailableTitle': 'La connexion au panneau n’est pas disponible', // 36d67e6e
        'help': 'Cette page de récupération est enregistrée dans votre navigateur. Elle ne peut pas confirmer l’état actuel du serveur. Une connexion perdue ne prouve pas que votre mise à jour a échoué ni que votre licence a expiré.', // f4240b08
        'next': 'Vérifiez votre connexion. Cette page vérifie à nouveau toutes les 15 secondes et revient d’elle-même au panneau dès qu’il répond.', // 068af8cb
        'check': 'Vérifier la connexion', // be5dff52
        'checking': 'Vérification de la connexion…', // de9fc337
        'noAnswer': 'Pas de réponse actuelle du panneau. Cette page n’a lancé aucune autre opération.', // fa5de8ba
        'open': 'Ouvrir le panneau', // 075b9441
        'reference': 'Référence de l’opération enregistrée', // 7b8c98b2
        'referenceHelp': 'Cet identifiant est un indice conservé par le navigateur, pas un résultat vérifié ni une autorisation de réessayer.', // 4eef329a
        'owner': 'Si la connexion ne revient pas', // 3fb65145
        'ownerHelp': 'L’administrateur du serveur peut examiner la récupération par une connexion SSH existante. Ces commandes ne font que lire l’état ; elles ne relancent pas de mise à jour. Si vous êtes connecté en tant que root, omettez sudo.', // 38c50812
        'noReference': 'Aucune référence d’opération n’est enregistrée dans ce navigateur. Demandez à l’administrateur du serveur d’examiner le journal de récupération.', // c0558d73
        'journal': 'Lire le journal de récupération', // 66fc14b1
        'status': 'Lire l’état de cette opération', // 725b2a1f
        'view': 'Ou affichez cette opération dans votre navigateur. Exécutez ceci sur votre propre ordinateur, en remplaçant USER par votre compte SSH :', // 0f1410c2
        'viewHelp': 'Ouvrez ensuite http://127.0.0.1:2084/ sur cet ordinateur et saisissez le code temporaire affiché dans le terminal SSH. Cette vue ne fait que lire l’état. Un ancien outil de récupération refuse cette commande ; utilisez alors la commande d’état ci-dessus.', // 3f279df4
    },
    pt: {
        'restartingTitle': 'O painel está reiniciando', // f5670d33
        'restartingText': 'Durante uma atualização, o painel reinicia, e isso normalmente leva menos de um minuto. Esta página volta ao painel por si só; não é preciso fazer nada.', // b1889408
        'waitingTitle': 'Aguardando o painel', // b14f2b01
        'waitingText': 'O painel não respondeu agora há pouco. Esta página está verificando e volta ao painel por si só quando ele responder.', // 9447a5db
        'answeringTitle': 'O painel está respondendo novamente', // 274abf66
        'answering': 'Abra o painel para continuar.', // aa829b8e
        'unavailableTitle': 'A conexão com o painel não está disponível', // 36d67e6e
        'help': 'Esta página de recuperação está salva no seu navegador. Ela não pode confirmar o estado atual do servidor. Uma conexão perdida não prova que sua atualização falhou nem que sua licença expirou.', // f4240b08
        'next': 'Verifique sua conexão. Esta página verifica novamente a cada 15 segundos e volta ao painel por si só quando ele responder.', // 068af8cb
        'check': 'Verificar conexão', // be5dff52
        'checking': 'Verificando a conexão…', // de9fc337
        'noAnswer': 'Nenhuma resposta atual do painel. Esta página não iniciou outra operação.', // fa5de8ba
        'open': 'Abrir o painel', // 075b9441
        'reference': 'Referência salva da operação', // 7b8c98b2
        'referenceHelp': 'Este identificador é um indício guardado no navegador, não um resultado verificado nem uma permissão para tentar novamente.', // 4eef329a
        'owner': 'Se a conexão não voltar', // 3fb65145
        'ownerHelp': 'O administrador do servidor pode examinar a recuperação por uma conexão SSH existente. Estes comandos apenas leem o estado; eles não reiniciam uma atualização. Se você entrou como root, omita o sudo.', // 38c50812
        'noReference': 'Nenhuma referência de operação está salva neste navegador. Peça ao administrador do servidor que examine o log de recuperação.', // c0558d73
        'journal': 'Ler o log de recuperação', // 66fc14b1
        'status': 'Ler o estado desta operação', // 725b2a1f
        'view': 'Ou veja esta operação no seu navegador. Execute isto no seu próprio computador, substituindo USER pela sua conta SSH:', // 0f1410c2
        'viewHelp': 'Depois, abra http://127.0.0.1:2084/ nesse computador e digite o código temporário mostrado no terminal SSH. Essa página apenas lê o estado. Uma ferramenta de recuperação mais antiga recusa este comando; nesse caso, use o comando de estado acima.', // 3f279df4
    },
    ru: {
        'restartingTitle': 'Панель перезапускается', // f5670d33
        'restartingText': 'Во время обновления панель перезапускается, обычно это занимает меньше минуты. Эта страница сама вернется к панели; делать ничего не нужно.', // b1889408
        'waitingTitle': 'Ожидание панели', // b14f2b01
        'waitingText': 'Панель только что не ответила. Эта страница проверяет ее и сама вернется к ней, когда она ответит.', // 9447a5db
        'answeringTitle': 'Панель снова отвечает', // 274abf66
        'answering': 'Чтобы продолжить, откройте панель.', // aa829b8e
        'unavailableTitle': 'Связи с панелью нет', // 36d67e6e
        'help': 'Эта страница восстановления сохранена в вашем браузере. Она не может подтвердить текущее состояние сервера. Потеря связи не доказывает, что обновление не удалось или что срок лицензии истек.', // f4240b08
        'next': 'Проверьте свое подключение. Эта страница проверяет снова каждые 15 секунд и сама вернется к панели, когда та ответит.', // 068af8cb
        'check': 'Проверить подключение', // be5dff52
        'checking': 'Проверка подключения…', // de9fc337
        'noAnswer': 'Сейчас панель не отвечает. Эта страница не запускала новых операций.', // fa5de8ba
        'open': 'Открыть панель', // 075b9441
        'reference': 'Сохраненный номер операции', // 7b8c98b2
        'referenceHelp': 'Этот идентификатор — подсказка из браузера, а не подтвержденный результат и не разрешение повторить попытку.', // 4eef329a
        'owner': 'Если связь не восстановится', // 3fb65145
        'ownerHelp': 'Администратор сервера может посмотреть ход восстановления через имеющееся подключение SSH. Эти команды только читают состояние и не запускают обновление снова. Если вы вошли как root, команду sudo не пишите.', // 38c50812
        'noReference': 'В этом браузере не сохранен номер операции. Попросите администратора сервера просмотреть журнал восстановления.', // c0558d73
        'journal': 'Прочитать журнал восстановления', // 66fc14b1
        'status': 'Прочитать состояние этой операции', // 725b2a1f
        'view': 'Или посмотрите эту операцию в браузере. Выполните это на своем компьютере, заменив USER своей учетной записью SSH:', // 0f1410c2
        'viewHelp': 'Затем откройте на этом компьютере http://127.0.0.1:2084/ и введите временный код, показанный в терминале SSH. Эта страница только читает состояние. Более старое средство восстановления эту команду не принимает; тогда используйте команду состояния выше.', // 3f279df4
    },
    zh: {
        'restartingTitle': '面板正在重启', // f5670d33
        'restartingText': '更新期间面板会重启，通常不到一分钟。此页面会自动返回面板；无需任何操作。', // b1889408
        'waitingTitle': '正在等待面板', // b14f2b01
        'waitingText': '面板刚才没有响应。此页面正在检查，并会在面板响应后自动返回面板。', // 9447a5db
        'answeringTitle': '面板已恢复响应', // 274abf66
        'answering': '请打开面板以继续。', // aa829b8e
        'unavailableTitle': '无法连接到面板', // 36d67e6e
        'help': '此恢复页面保存在您的浏览器中，无法确认服务器的当前状态。连接中断并不说明更新失败或许可证已过期。', // f4240b08
        'next': '请检查您的连接。此页面每15秒重新检查一次，并会在面板响应后自动返回面板。', // 068af8cb
        'check': '检查连接', // be5dff52
        'checking': '正在检查连接…', // de9fc337
        'noAnswer': '目前没有收到面板的响应。此页面没有开始其他操作。', // fa5de8ba
        'open': '打开面板', // 075b9441
        'reference': '已保存的操作编号', // 7b8c98b2
        'referenceHelp': '此编号只是浏览器中的提示，不是已确认的结果，也不代表可以重试。', // 4eef329a
        'owner': '如果连接没有恢复', // 3fb65145
        'ownerHelp': '服务器管理员可以通过现有的 SSH 连接查看恢复情况。这些命令只读取状态，不会重新开始更新。如果您以 root 身份登录，请省略 sudo。', // 38c50812
        'noReference': '此浏览器中没有保存操作编号。请联系服务器管理员查看恢复日志。', // c0558d73
        'journal': '读取恢复日志', // 66fc14b1
        'status': '读取此操作的状态', // 725b2a1f
        'view': '或在浏览器中查看此操作。请在您自己的电脑上运行此命令，并将 USER 替换为您的 SSH 账户：', // 0f1410c2
        'viewHelp': '然后在该电脑上打开 http://127.0.0.1:2084/ ，并输入 SSH 终端中显示的临时代码。此视图只读取状态。较旧的恢复工具会拒绝此命令；此时请改用上方的状态命令。', // 3f279df4
    },
};
