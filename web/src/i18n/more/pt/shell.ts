// Written by scripts/translations.mjs; do not edit by hand.
export const shell: Record<string, string> = {
    'app.name': 'CelikPanel', // e5b380d6
    'recovery.checkingTitle': 'Verificando o acesso ao painel', // 511b6285
    'recovery.checkingHelp': 'Confirmando sua sessão e se o painel está pronto. Esta verificação não inicia nenhuma operação no servidor.', // f0cea365
    'recovery.authTitle': 'Não foi possível verificar sua sessão', // 6231b8af
    'recovery.authHelp': 'O CelikPanel não consegue confirmar sua sessão neste momento. Esta página verifica novamente de forma automática; você também pode verificar agora. O gerenciamento permanece fechado até que sua sessão e o acesso ao painel sejam confirmados.', // ad8ca77a
    'recovery.startingTitle': 'O painel está iniciando', // ed84b980
    'recovery.startingHelp': 'O servidor está preparando o acesso ao painel. Esta página verifica automaticamente se ele está pronto.', // 0b4bc029
    'recovery.availabilityTitle': 'Não foi possível verificar se o painel está pronto', // 7a05219b
    'recovery.availabilityHelp': 'Sua sessão foi confirmada, mas não se sabe se o painel está pronto. Esta página verifica novamente de forma automática e se abre assim que o servidor confirmar que está pronto e que o acesso é válido. Você também pode verificar agora ou recarregar a página.', // f63c735e
    'recovery.handoverTitle': 'O painel reinicia uma vez durante a configuração inicial', // edf2c156
    'recovery.handoverHelp': 'A configuração inicial protegeu o acesso ao painel em {host}, e o painel reinicia uma vez para começar a usar o novo certificado. A configuração continua no servidor. Esta página verifica automaticamente e se abre quando o painel estiver pronto; você não precisa fazer nada.', // be736734
    'recovery.handoverAddress': 'Você também pode continuar no endereço seguro do painel:', // 1a46377d
    'recovery.licenseTitle': 'Não foi possível verificar o status da licença', // c1495017
    'recovery.licenseHelp': 'O resultado da licença não está disponível. Isso não significa que sua licença esteja ausente ou expirada. Esta página verifica novamente de forma automática, e o gerenciamento se abre assim que o servidor confirmar o acesso. Você também pode verificar agora.', // 3dab56cf
    'recovery.licenseOfflineEndedTitle': 'Verificação da licença atrasada: gerenciamento pausado', // 7750c2e0
    'recovery.licenseOfflineEndedHelp': 'Este servidor não consegue contatar o serviço de licenças (celikpanel.net) há mais de 7 dias. Isso não significa que sua licença tenha sido removida ou expirado; os sites, o e-mail, o DNS e as tarefas agendadas continuam funcionando. O administrador do servidor deve garantir que este servidor consiga abrir https://celikpanel.net (HTTPS de saída na porta 443, DNS funcionando) e então verificar novamente. O gerenciamento se abre assim que uma verificação for bem-sucedida; esta página também verifica novamente de forma automática.', // 3582f38e
    'recovery.licenseClockBehindTitle': 'O relógio deste servidor está errado: gerenciamento pausado', // 62edea8a
    'recovery.licenseClockBehindHelp': 'O relógio deste servidor está antes da última verificação da licença ou foi atrasado. Os sites, o e-mail, o DNS e as tarefas agendadas continuam funcionando. O administrador do servidor deve ativar a sincronização de horário (por exemplo: timedatectl set-ntp true) ou corrigir o relógio e então verificar novamente.', // e5e79cfb
    'recovery.bundleTitle': 'Não foi possível carregar a interface do painel', // 00d8b46d
    'recovery.bundleHelp': 'Recarregue o CelikPanel para carregar a interface atual. O ID da sua operação é mantido. Esta tela de recuperação pode ler a mesma operação sem iniciá-la de novo.', // 2518884b
    'recovery.retry': 'Verificar o acesso ao painel', // 85f79c01
    'recovery.checking': 'Verificando…', // ec963ffc
    'recovery.operationTitle': 'Status da atualização e da recuperação', // 7a17ae68
    'recovery.noOperation': 'Nenhum ID de operação de atualização está salvo neste navegador. Sem o ID exato, esta página não consegue associar um resultado de atualização.', // 09841284
    'recovery.operationId': 'ID da operação', // 05a6857f
    'recovery.observationUnavailable': 'Não foi possível ler o estado mais recente; ele é lido novamente de forma automática. Se houver um estado abaixo, é o último confirmado, não uma prova de que o trabalho ainda está em andamento. Não inicie uma segunda atualização.', // 8a7b0054
    'recovery.observedAt': 'Última observação confirmada', // 12ae3fcf
    'recovery.previousFailure': 'Falha registrada anteriormente', // 99383f28
    'recovery.checkStatus': 'Verificar esta operação', // 6378818d
    'recovery.phase.accepted': 'Solicitação de atualização registrada', // ebe42e99
    'recovery.phase.running': 'Última etapa registrada: atualização em andamento', // 70e8a7c6
    'recovery.phase.recovering': 'Última etapa registrada: recuperação em andamento', // ac2a61c2
    'recovery.phase.recovered': 'Reversão confirmada', // e00ede9e
    'recovery.phase.succeeded': 'Atualização confirmada', // 0e286b01
    'recovery.phase.failed': 'A atualização falhou', // ee51964d
    'recovery.phase.recovery_required': 'A recuperação requer atenção', // cff0ef5f
    'recovery.next.accepted': 'O servidor registrou esta solicitação. Esta página verifica a mesma operação automaticamente; ela não envia a solicitação de novo.', // 18bd061e
    'recovery.next.running': 'O servidor informou por último que estava trabalhando nesta atualização. Aguarde o próximo resultado registrado; verificar esta página não reinicia a atualização.', // c9cd6286
    'recovery.wait.initializing': 'Última etapa registrada: aguardando a inicialização do sistema operacional', // 607b6d86
    'recovery.wait.starting': 'Última etapa registrada: aguardando o servidor terminar de iniciar', // 2e1ad8d3
    'recovery.wait.stopping': 'Última etapa registrada: aguardando o sistema operacional terminar de parar', // 545bc200
    'recovery.automatic.pausedTitle': 'Último estado registrado: recuperação automática pausada', // c1627ca8
    'recovery.automatic.pausedHelp': 'As três tentativas de recuperação automática foram usadas sem um resultado confirmado. A recuperação automática não fará outra tentativa. O proprietário do servidor precisa agir.', // 599e28e1
    'recovery.automatic.cause.panel_start_unverified': 'A atualização foi aplicada, mas o painel da nova versão não iniciou, e a conclusão da atualização foi repetida até o limite. O proprietário do servidor deve ler o log do painel no servidor com sudo journalctl -u celikpanel-panel -n 50. Tentar novamente repete a mesma inicialização até que essa causa seja corrigida. A partir deste ponto, não há retorno à versão anterior com suporte.', // 86148175
    'recovery.automatic.cause.update_finishing_scheduler': 'A nova versão está instalada e em execução, mas não foi possível confirmar, após as tentativas automáticas, a reativação da renovação automática de certificados (Certbot); por isso, a renovação pode ficar desativada até que isso termine. O log de recuperação informa o que a impediu, por exemplo, uma alteração feita em certbot.timer durante a atualização.', // d9fa91d1
    'recovery.automatic.cause.candidate_panel_startup_check_failed': 'O painel da nova versão não passou na verificação de inicialização antes de qualquer coisa ser ativada, e o retorno automático à versão anterior não terminou. O log de recuperação mostra o que o impediu; tentar novamente continua o mesmo retorno à versão anterior.', // 443aeeab
    'recovery.automatic.inspect': 'Neste servidor, abra um terminal e examine o log de recuperação (se você entrou como root, omita sudo):', // 988b7b24
    'recovery.automatic.resume': 'Resolva a causa informada e depois use o comando de nova tentativa, válido uma única vez, que esse log mostra para esta operação. Ele continua a recuperação existente. Esta página verifica o resultado; verificar ou recarregar não reinicia a recuperação.', // 2fd5616f
    'recovery.automatic.retryTitle': 'Último estado registrado: a recuperação automática tentará novamente', // 53f75932
    'recovery.automatic.retryHelp': 'A última tentativa de recuperação automática não terminou. O servidor tenta esta mesma operação novamente de forma automática, normalmente cerca de 30 segundos após o fim da tentativa anterior, até três tentativas no total. Nada é necessário agora: o proprietário do servidor só precisa agir se a recuperação automática for pausada. Esta página verifica o resultado; verificar ou recarregar não inicia nada.', // f7427c25
    'recovery.automatic.renewal': 'A renovação automática de certificados (Certbot) foi parada para esta atualização. O log de recuperação informa se ela voltou a ser como era antes da atualização ou se permanece parada até o fim desta operação.', // 658a432f
    'recovery.automatic.renewalOff': 'A renovação do Certbot já estava desativada antes desta atualização; a atualização não a parou.', // 9b879df4
    'recovery.automatic.pausingTitle': 'Último estado registrado: a recuperação automática está terminando a última tentativa', // 3dbeb4ec
    'recovery.automatic.pausingHelp': 'Não resta nenhuma tentativa automática. Em cerca de um minuto, o servidor registra a pausa com o próximo passo e o comando de nova tentativa; até lá, nada é necessário.', // 110a890b
    'recovery.reason.update_preflight_refused': 'Interrompida por uma verificação somente leitura antes de qualquer alteração', // 331ce60c
    'recovery.automatic.cause.recovery_runtime_preflight_failed': 'A atualização parou na verificação somente leitura, antes de a versão instalada ser alterada; essa parada não exige recuperação.', // 5ba27f4c
    'recovery.reason.recovery_runtime_preflight_failed': 'A atualização parou na verificação somente leitura, antes de a versão instalada ser alterada', // 88c38628
    'recovery.failure.recovery_runtime_preflight_failed.stopped': 'A atualização parou na verificação somente leitura, antes de a versão instalada ser alterada ou de qualquer serviço ser parado. O servidor continua executando a versão que tinha, e nada mais acontece com esta operação. O motivo é exibido com esta atualização na página de atualização do painel; o proprietário do servidor só precisa agir se o motivo indicar uma condição deste servidor. É seguro iniciar a atualização novamente.', // 6ab6de9f
    'recovery.wait.next': 'Nenhuma ação é necessária durante esta espera. O temporizador de recuperação do servidor verificará a mesma operação novamente quando o sistema operacional estiver pronto. A recuperação ainda não terminou; esta página verifica o resultado automaticamente.', // bb0138f1
    'recovery.next.recovering': 'O servidor informou por último uma recuperação automática. Aguarde um resultado de recuperação confirmado antes de iniciar outra operação.', // 6baef990
    'recovery.next.recovered': 'O servidor confirmou a restauração da versão anterior. Recarregue o CelikPanel para verificar o acesso ao painel.', // bdb911a3
    'recovery.next.succeeded': 'O servidor confirmou esta atualização. Recarregue o CelikPanel para carregar a interface instalada.', // 2e5c5ad3
    'recovery.next.failed': 'O proprietário do servidor precisa examinar o log da atualização usando este ID da operação. Guarde o ID e verifique o resultado da recuperação antes de tentar uma atualização novamente.', // f1519ed5
    'recovery.next.recovery_required': 'O proprietário do servidor precisa examinar o log de recuperação desta operação. Guarde o ID da operação; não inicie outra atualização até que a recuperação seja confirmada.', // 5513f9ff
    'recovery.reason.update_failed': 'A atualização falhou', // e58282fd
    'recovery.reason.recovery_failed': 'A recuperação falhou', // f8ec24c5
    'recovery.reason.recovery_incomplete': 'A recuperação não foi confirmada', // 0f7c4993
    'recovery.reason.candidate_panel_startup_check_failed': 'O painel da nova versão não passou na verificação de inicialização', // 53ab6616
    'recovery.reason.panel_start_unverified': 'O painel da nova versão não iniciou após a atualização', // 1348e9a7
    'recovery.reason.update_finishing_scheduler': 'A reativação da renovação automática de certificados não foi confirmada na primeira tentativa', // a4103e38
    'recovery.failure.candidate_panel_startup_check_failed.returning': 'O painel da nova versão não passou na verificação de inicialização antes de qualquer coisa ser ativada. O servidor está voltando automaticamente à versão anterior; não é preciso fazer nada no servidor. Esta página verifica a mesma operação em busca do resultado confirmado.', // 88c59f61
    'recovery.failure.candidate_panel_startup_check_failed.recovered': 'O painel da nova versão não passou na verificação de inicialização antes de qualquer coisa ser ativada; por isso, o servidor voltou automaticamente à versão anterior. A versão anterior continua em execução e não é preciso fazer nada no servidor. Ao relatar isso, inclua a linha do motivo exibida para esta atualização na página de atualização.', // 950d31e6
    'recovery.failure.panel_start_unverified.pending': 'A atualização foi aplicada, mas o painel da nova versão não iniciou. O proprietário do servidor deve ler o log do painel no servidor com sudo journalctl -u celikpanel-panel -n 50. A conclusão é tentada novamente de forma automática até o limite; depois disso, o log de recuperação mostra um comando de nova tentativa válido uma única vez. A partir deste ponto, não há retorno à versão anterior com suporte.', // d0dbcf78
    'recovery.failure.update_finishing_scheduler.pending': 'A nova versão está instalada e em execução. A última etapa, a reativação da renovação automática de certificados, não foi confirmada na primeira tentativa, e o servidor a está repetindo automaticamente. Não é preciso fazer nada.', // a1792bec
    'app.pageLoadFailed': 'Não foi possível carregar esta seção. O CelikPanel pode ter sido atualizado enquanto esta aba estava aberta.', // cf4edb27
    'app.reload': 'Recarregar o CelikPanel', // b33b5a60
    'recovery.waitingHelp': 'O painel ainda não respondeu. O CelikPanel se abre assim que ele responder; você não precisa fazer nada.', // 85407447
    'recovery.waitingProlonged': 'Isto já levou mais de meio minuto. Você também pode recarregar o CelikPanel; se o painel ainda não responder, o administrador do servidor verifica se o serviço do CelikPanel está em execução.', // f753a29b
    'recovery.loadingTitle': 'Abrindo o CelikPanel', // 74e25e99
    'recovery.loadingHelp': 'Sua sessão foi confirmada e o painel está pronto. A interface ainda está carregando e se abre automaticamente.', // 37f33f36
    'nav.dashboard': 'Início', // 67b69646
    'nav.domains': 'Domínios', // ced67718
    'nav.databases': 'Bancos de dados', // 61d2afe2
    'nav.services': 'Componentes', // a150ce22
    'nav.users': 'Usuários', // 6b0cc904
    'nav.audit': 'Log de auditoria', // e4d36f9a
    'nav.addons': 'Loja', // ee7da936
    'login.totpLabel': 'Código de autenticação', // 4369e05c
    'login.totpHint': 'Digite o código de 6 dígitos do seu aplicativo de autenticação.', // 535dec14
    'login.useRecovery': 'Usar um código de recuperação', // 883b556c
    'login.useAuthenticator': 'Usar o código do aplicativo de autenticação', // 1a4fb78e
    'login.recoveryLabel': 'Código de recuperação', // 5bda8302
    'login.recoveryHint': 'Digite um dos códigos de recuperação que você salvou. Ele funciona uma única vez.', // 3964ff52
    'login.invalidCode': 'Código inválido. Tente novamente.', // 497de255
    'login.verify': 'Verificar', // eea2745e
    'panelUpdate.title': 'Atualizações do CelikPanel', // bd653f01
    'panelUpdate.notice.sidebar': 'Atualização disponível · {version}', // 7ab9024c
    'panelUpdate.targetVersion': 'Versão de destino', // 2acb4eb2
    'panelUpdate.sessionExpired': 'A sessão terminou. Depois que você entrar novamente, a mesma operação continuará a ser acompanhada.', // 10be2ec8
    'panelUpdate.sessionExpiredBeforeStart': 'A sessão terminou antes de a atualização ser aceita. Entre novamente e busque atualizações.', // a57bcb49
    'panelUpdate.adminOnly': 'Esta operação está disponível apenas para a conta de administrador principal.', // 76178ae9
    'panelUpdate.timeout': 'O tempo de resposta se esgotou; a mesma solicitação continua sendo acompanhada.', // e6e2cd80
    'panelUpdate.busy': 'Outra operação do servidor está em andamento.', // a2d15da4
    'err.PANEL_UPDATE_UNAVAILABLE': 'A confiança nas atualizações assinadas não está disponível nesta instalação. Abra Servidor → Segurança e examine “Confiança nas atualizações assinadas”.', // bd5dbd07
    'err.PANEL_UPDATE_BUSY': 'Outra operação do servidor está em andamento. Aguarde o fim dela e verifique novamente.', // 80943435
    'err.PANEL_UPDATE_TARGET_CHANGED': 'O destino da atualização assinada mudou. Busque atualizações novamente antes de confirmar.', // ca17500b
    'panelUpdate.rateLimited': 'Foram enviadas solicitações demais. O acompanhamento será retomado em breve.', // d2054dea
    'panelUpdate.restarting': 'O painel ou o agente podem estar reiniciando; a mesma operação continua sendo acompanhada.', // 906ab236
    'panelUpdate.invalidResponse': 'Não foi possível confirmar a solicitação de atualização.', // 52fa5ac8
    'panelUpdate.notFoundYet': 'O registro da solicitação ainda não está visível; a mesma solicitação está sendo acompanhada automaticamente.', // 9a64868b
    'panelUpdate.notAccepted': 'Nenhuma solicitação gravada apareceu dentro do prazo seguro de verificação. A atualização não foi aceita; verifique novamente.', // 9679869f
    'panelUpdate.identityMismatchCleared': 'A atualização que este navegador acompanhava já terminou no servidor; por isso, o navegador deixou de acompanhá-la. Nada mais mudou. Busque atualizações novamente para ver a situação atual do painel.', // 8c65526f
    'panelUpdate.succeeded': 'A atualização foi concluída. O painel e o agente reiniciaram na nova versão.', // a9bb2d3e
    'panelUpdate.reloading': 'A atualização foi concluída. Recarregando esta página com {version}…', // 07b0d09a
    'panelUpdate.failed': 'Não foi possível concluir a atualização.', // 5ba6e342
    'panelUpdate.dismissFailure': 'Fechar notificação', // 345ebd39
    'panelUpdate.failureAcknowledgement': 'Ao fechar esta notificação, você pode consultar as atualizações novamente. Isso não inicia outra atualização.', // a1e509b7
    'panelUpdate.packageManagerBusy': 'O servidor estava executando uma operação de pacotes. O CelikPanel parou antes de alterar a versão instalada ou seus dados. Aguarde o fim dessa operação e tente novamente em Configurações → Atualizações do CelikPanel.', // e6cca3ca
    'panelUpdate.running': 'A atualização está sendo aplicada; o painel pode ficar indisponível por um breve período.', // 0fb57040
    'panelUpdate.queued': 'A atualização está na fila.', // 8efb946a
    'panelUpdate.connectionLost': 'A conexão foi interrompida; o painel pode estar reiniciando. A mesma operação será acompanhada.', // d1057939
    'panelUpdate.markerFailed': 'Não foi possível guardar a identificação da solicitação no navegador; a atualização não foi iniciada.', // 2be5a911
    'panelUpdate.sending': 'Enviando a solicitação de atualização…', // 63f80ebf
    'panelUpdate.accepted': 'A solicitação foi aceita; o acompanhamento seguro do status começou.', // 7d114a7e
    'panelUpdate.watch': 'Navegação livre; atualizações bloqueadas.', // e6c60200
    'panelUpdate.tracking.reading': 'Lendo no servidor o estado desta atualização…', // 0dda01cf
    'panelUpdate.tracking.verifyingTitle': 'Atualização instalada, em verificação', // 58236310
    'panelUpdate.tracking.verifying': 'A versão {version} está instalada e este painel já a executa. A atualização está sendo verificada e ainda não terminou; este aviso a acompanha automaticamente. Você não precisa fazer nada.', // d982f7c2
    'panelUpdate.tracking.unknown': 'Não foi possível ler o estado desta atualização agora; por isso, não se sabe se ela ainda está em andamento ou se terminou. Este aviso o lê novamente de forma automática; não inicie outra atualização.', // f3413410
    'panelUpdate.tracking.restarting': 'O painel está reiniciando como parte da atualização. Esta página se reconecta automaticamente; não é preciso clicar em nada.', // 405644e6
    'panelUpdate.tracking.restartOverdue': 'O painel está sem responder há mais tempo do que uma atualização normalmente precisa para reiniciá-lo. Isso não significa que a atualização tenha falhado: o servidor guarda o registro da atualização, e este aviso continua a lê-lo automaticamente. Se o painel ainda não responder, verifique no servidor se ele está em execução: sudo systemctl status celikpanel-panel.', // c60b1156
    'panelUpdate.lastRead': 'Última leitura', // 6c1b8968
    'panelUpdate.steps.label': 'Etapas da atualização', // bfadb7b8
    'panelUpdate.steps.title': 'Atualizando para {version}', // c42820b8
    'panelUpdate.steps.download': 'Baixar o pacote de atualização', // 0f536e0b
    'panelUpdate.steps.verify': 'Verificar a assinatura e as somas de verificação', // fae6524e
    'panelUpdate.steps.prepare': 'Verificar o servidor antes de instalar', // f52d8fbe
    'panelUpdate.steps.restart': 'Instalar a nova versão e reiniciar o painel', // 7843a9a2
    'panelUpdate.steps.confirm': 'Confirmar a nova versão', // b8a36d0a
    'panelUpdate.steps.prepareWaits': 'Se outra alteração do servidor ou o gerenciador de pacotes do servidor (por exemplo, atualizações automáticas) ainda estiver trabalhando, a atualização espera (até um minuto em cada verificação) e depois continua automaticamente ou para sem alterar nada. Não é preciso fazer nada.', // ed478b4e
    'panelUpdate.steps.restarting': 'O painel está reiniciando; esta etapa pode levar alguns minutos. Esta página se reconecta automaticamente.', // e9c50351
    'panelUpdate.steps.locked': 'As outras páginas permanecem bloqueadas durante a atualização.', // d18dbb66
    'panelUpdate.steps.updated': 'Atualizado para {version}', // da0fcccd
    'panelUpdate.steps.state.done': 'concluído', // a4c3ed04
    'panelUpdate.steps.state.running': 'em andamento', // 2b6b853c
    'panelUpdate.steps.state.pending': 'ainda não iniciado', // e87e60a7
    'panelUpdate.steps.state.retrying': 'repetindo automaticamente', // e16949ee
    'panelUpdate.steps.retrying': 'Repetindo automaticamente (tentativa {attempt} de {max})', // 585d3344
    'panelUpdate.steps.retryingPlain': 'Repetindo automaticamente', // d78d4d71
    'panelUpdate.steps.repeated': 'Uma etapa foi repetida automaticamente; não é preciso fazer nada.', // 7dac2c4e
    'panelUpdate.canonicalChecking': 'Verificando se há atualizações não concluídas...', // 5b0f042e
    'panelUpdate.interactionLocked': 'A navegação fica bloqueada temporariamente enquanto esta atualização é verificada. Ela é liberada automaticamente após dois minutos; se já se sabe que a atualização está em andamento, permanece bloqueada até o fim da atualização, no máximo seis minutos após o início. O acompanhamento continua.', // b472b151
    'panelUpdate.ambiguous': 'A resposta ao início é incerta. Esta solicitação não será repetida; seu status exato no servidor será acompanhado.', // b191cc8a
    'panelUpdate.outcome.rolledBackTitle': 'Atualização não concluída; versão anterior restaurada', // cd20f0e0
    'panelUpdate.outcome.rolledBack': 'A atualização para {target} não foi concluída. O servidor voltou automaticamente para {previous} e está executando essa versão agora. Os dados do painel vêm da cópia criada antes da atualização; por isso, as alterações feitas no painel depois do início da atualização não são mantidas.', // be9fcd53
    'panelUpdate.outcome.cause.candidate_panel_startup_check_failed': 'Causa: o painel da nova versão não passou na verificação de inicialização antes de qualquer coisa ser ativada.', // 3c7522fe
    'panelUpdate.outcome.cause.panel_start_unverified': 'Causa: o painel da nova versão não iniciou nem respondeu depois que a atualização foi aplicada.', // 63cdb128
    'panelUpdate.outcome.cause.update_finishing_scheduler': 'Causa: a reativação da renovação automática de certificados não foi confirmada após a instalação da nova versão.', // 94f268a2
    'panelUpdate.finishing.title': 'Finalizando a atualização', // d3b23957
    'panelUpdate.finishing.body': 'A versão {version} está instalada e em execução. A última etapa, a reativação da renovação automática de certificados, não foi confirmada na primeira tentativa. O servidor a está repetindo automaticamente. Não é preciso fazer nada; esta página se atualiza automaticamente.', // 172bcd46
    'panelUpdate.outcome.checkingTitle': 'Verificando o resultado da atualização', // fe122a4f
    'panelUpdate.details': 'Detalhes', // 45989de4
    'panelUpdate.outcome.cause.generic': 'Causa: a atualização falhou antes de ser concluída; o servidor não registrou uma causa mais específica.', // c9cef32d
    'panelUpdate.outcome.rolledBackNext': 'Não é preciso fazer nada no servidor, e a atualização pode ser iniciada novamente: ela executa a mesma atualização, portanto o resultado só muda se a causa estava neste servidor e foi corrigida.', // ff2d1e00
    'panelUpdate.outcome.rolledBackResume': 'Nada é retomado automaticamente: o servidor continua executando {previous}. Quando uma versão mais nova for publicada, “Buscar atualizações” a oferecerá.', // 943abc66
    'panelUpdate.outcome.followsRecovery': 'Este aviso acompanha o registro de recuperação do servidor para esta atualização e se atualiza automaticamente. Ele não inicia nada.', // 2f8f03f1
    'panelUpdate.outcome.unknownResult': 'O servidor ainda não informou um resultado de recuperação para esta atualização; por isso, não se sabe qual versão ele executa agora. Este aviso verifica novamente de forma automática; não inicie outra atualização até que um resultado apareça.', // 64c88e8d
    'panelUpdate.outcome.checking': 'Lendo o registro de recuperação do servidor para esta atualização…', // 6776948a
    'panelUpdate.outcome.serverMessage': 'O servidor informou: {message}', // ee1cca3b
    'panelUpdate.outcome.cause.recovery_runtime_preflight_failed': 'Causa: a atualização parou na verificação somente leitura, antes de a versão instalada ser alterada.', // dcd98da7
    'panelUpdate.outcome.stoppedTitle': 'Atualização interrompida antes de alterar a versão instalada', // fad92618
    'panelUpdate.outcome.stopped': 'A atualização para {target} parou na verificação somente leitura, antes de a versão instalada ser alterada ou de qualquer serviço ser parado. O servidor está executando {previous}, como antes.', // bf54fd47
    'panelUpdate.outcome.preflightStep.mode': 'Motivo: foi pedido à ferramenta de recuperação um tipo de verificação que ela não conhece; por isso, ela não verificou a instalação.', // 720c0a95
    'panelUpdate.outcome.preflightStep.owner': 'Motivo: a verificação somente leitura não estava sendo executada com as permissões de administrador (root) do servidor; por isso, não conseguiu ler a instalação.', // fb325118
    'panelUpdate.outcome.preflightStep.panel_database_check': 'Motivo: o banco de dados do painel não passou na verificação somente leitura.', // f05be063
    'panelUpdate.outcome.preflightStep.agent_ledger_check': 'Motivo: o registro de operações do agente não passou na verificação somente leitura; outra operação ainda pode estar em andamento.', // 01ae6b23
    'panelUpdate.outcome.preflightStep.owner_metadata_probe': 'Motivo: não foi possível confirmar o proprietário ou as permissões dos arquivos instalados do CelikPanel.', // 1cd98538
    'panelUpdate.outcome.preflightStep.runtime_selection': 'Motivo: não foi possível confirmar o ambiente de recuperação selecionado.', // 82446eca
    'panelUpdate.outcome.preflightStep.runtime_revalidation': 'Motivo: não foi possível confirmar novamente o ambiente de recuperação selecionado durante a verificação.', // f89e8b20
    'panelUpdate.outcome.preflightStep.release_boundary': 'Motivo: não foi possível confirmar o bloqueio de atualização ou que nenhuma outra atualização está pendente.', // 426e427e
    'panelUpdate.outcome.preflightStep.material_support': 'Motivo: o ambiente de recuperação selecionado não é compatível com os dados de recuperação desta atualização.', // d1ec5048
    'panelUpdate.outcome.preflightStep.database_support': 'Motivo: o ambiente de recuperação selecionado não é compatível com a migração do banco de dados desta atualização.', // 4b9d0b0b
    'panelUpdate.outcome.preflightStep.database_metadata': 'Motivo: os metadados do banco de dados do painel não são compatíveis com a migração desta atualização.', // 239061d2
    'panelUpdate.outcome.reasonLoading': 'Lendo o motivo…', // 752ef5f1
    'panelUpdate.outcome.preflightStep.generic': 'Motivo: uma verificação somente leitura não conseguiu confirmar a instalação atual.', // 82d77493
    'panelUpdate.outcome.stoppedNext': 'Não é preciso fazer nada no servidor, a menos que a mensagem do servidor abaixo indique uma condição deste servidor, como outra operação ainda em andamento ou o gerenciador de pacotes ocupado: nesse caso, espere que termine ou corrija o problema primeiro.', // dce7588e
    'panelUpdate.outcome.stoppedResume': 'Nada é retomado automaticamente. É seguro iniciar novamente a atualização para {target}.', // f3a3e4cc
    'panelUpdate.outcome.preflightNext.application_compatibility': 'Seus sites, seu e-mail e seu DNS continuam funcionando com {previous}. Não é preciso fazer nada no servidor; deixe os arquivos de e-mail e de DNS como estão. Se {target} for iniciada novamente, ela para do mesmo modo.', // 1b228da2
    'panelUpdate.outcome.preflightResume.application_compatibility': 'Isso é corrigido no CelikPanel, não no seu servidor: quando uma versão mais nova for publicada, o cartão de atualização a oferecerá e você a iniciará como de costume. Ao relatar isso, inclua a linha que aparece em “Detalhes”.', // 8d57377a
    'nav.settings': 'Configurações', // 74a883a0
    'nav.menu': 'Menu', // 99af6606
    'nav.collapse': 'Recolher o menu', // d6b66785
    'nav.expand': 'Expandir o menu', // cbe9ba79
    'common.sudoNote': 'Se você entrou como root, omita sudo.', // 558f545f
    'nav.monitoring': 'Monitoramento', // 1dc83f60
    'nav.serverSetup': 'Configuração do servidor', // 69cac9ff
    'nav.dnsPeers': 'DNS e servidores associados', // c4fc6cd6
    'nav.security': 'Segurança', // 8f6fb4eb
    'nav.maintenance': 'Manutenção', // 17ccfa5b
    'nav.mailBackups': 'Backups de e-mail', // 954df952
    'nav.account': 'Minha conta', // b53181a4
    'nav.help': 'Guia do usuário', // 86a2a9ba
    'nav.group.hosting': 'Hospedagem', // b4ec9bba
    'nav.group.server': 'Servidor', // aef7de28
    'login.subtitle': 'Entre no seu painel de controle', // f3f98056
    'login.username': 'Nome de usuário', // e3b89e9d
    'login.password': 'Senha', // e7cf3ef4
    'login.showPassword': 'Mostrar senha', // 6aeaa6a5
    'login.hidePassword': 'Ocultar senha', // a60a56c5
    'login.signIn': 'Entrar', // bfd402b2
    'login.forgot': 'Esqueceu a senha?', // 30c1d8d3
    'login.signingIn': 'Entrando…', // 8b9d3de8
    'login.invalid': 'Nome de usuário ou senha inválidos.', // 45b71fe9
    'login.failed': 'Não foi possível entrar. Tente novamente.', // d067d2d3
    'login.tooMany': 'Tentativas demais. Aguarde um momento e tente novamente.', // c21bdfaa
    'theme.label': 'Tema', // efb52e71
    'theme.light': 'Claro', // dbcd5e7b
    'theme.dark': 'Escuro', // 60acc53f
    'theme.system': 'Sistema', // 6725e7bb
    'theme.skin': 'Estilo', // 7e744141
    'theme.skin.celik': 'Celik', // ca23b986
    'theme.skin.sky': 'Céu', // b72804af
    'theme.skin.forest': 'Floresta', // eed88b3a
    'theme.skin.amber': 'Âmbar', // a5cccbce
    'lang.label': 'Idioma', // a4fe6526
    'user.logout': 'Sair', // 48f0d3d3
    'role.admin': 'Administrador', // e7d3e769
    'role.reseller': 'Revendedor', // 6171ba98
    'role.customer': 'Cliente', // bf376338
    'role.additional_user': 'Usuário', // b512d97e
    'dashboard.serverInfo': 'Informações do servidor', // 07879276
    'dashboard.hostname': 'Nome do host', // 2db53355
    'dashboard.ipv4': 'Endereço IPv4', // fa2e69b5
    'common.days': 'd', // 18ac3e73
    'common.hours': 'h', // aaa94026
    'common.minutes': 'm', // 62c66a7a
    'common.loading': 'Carregando…', // ba3bbbe1
    'common.error': 'Algo deu errado.', // 0c953ab3
    'common.goFix': 'Corrigir', // 8c6c8d92
    'common.andMore': '+{n} mais', // 405502ba
    'err.license_required': 'É necessária uma licença de servidor ativa para usar o painel. Os serviços existentes e as tarefas agendadas continuam funcionando. O administrador do seu servidor precisa ativar ou renovar a licença.', // 999f9754
    'err.AUTH_REQUIRED': 'Sua sessão expirou — entre novamente.', // 5b3ca855
    'err.ADMIN_ONLY': 'Esta ação exige um administrador.', // b5ee473a
    'err.ACCOUNT_SUSPENDED': 'Esta conta está suspensa.', // 904a64bb
    'err.INTERNAL': 'Ocorreu um erro interno no servidor. Tente novamente; se persistir, consulte os logs do painel.', // b1791654
    'err.AGENT_UNREACHABLE': 'Não é possível contatar o agente do CelikPanel neste servidor; por isso, esta solicitação não foi executada e nada foi alterado. O proprietário do servidor o verifica com sudo systemctl status celikpanel-agent e o reinicia com sudo systemctl restart celikpanel-agent (só o agente reinicia). Depois, tente novamente.', // e73c3c2c
    'err.PLATFORM_CAPABILITY_UNAVAILABLE': 'Esta operação não está disponível para a plataforma do servidor conectado.', // 0ece60bb
    'err.PLATFORM_IDENTITY_UNAVAILABLE': 'Não foi possível confirmar a plataforma do servidor conectado. Tente novamente; se persistir, verifique a conexão com o agente.', // 63ffb5c7
    'err.SERVICE_STATE_UNVERIFIED': 'Não foi possível confirmar o registro guardado dos componentes deste servidor; por isso, ele não é exibido e nada foi alterado. O CelikPanel verifica os componentes novamente de forma automática enquanto Início, a página Componentes ou a página de um componente estiver aberta; abra esta página de novo depois dessa verificação.', // eceabd50
    'err.HOST_MUTATION_BUSY': 'Outra alteração do servidor ou uma tarefa de pacotes do sistema operacional ainda está em andamento. Aguarde o fim dela e tente novamente.', // b947cb18
    'err.HOST_MUTATION_BUSY.package_manager_active': 'O gerenciador de pacotes deste servidor está ocupado — uma tarefa de pacotes ainda está em andamento neste servidor. Aguarde o fim dela e tente novamente.', // 9d5800a2
    'err.HOST_MUTATION_BUSY.agent_mutation_active': 'Outra alteração do CelikPanel ainda está em andamento neste servidor. Aguarde o fim dela e tente novamente.', // 041a3228
    'err.HOST_MUTATION_BUSY.panel_operation_active': 'Outra operação do CelikPanel ainda está em andamento. Aguarde o fim dela e tente novamente.', // e3e03b69
    'err.HOST_MUTATION_BUSY.host_lock_busy': 'Uma alteração que não terminou ainda retém este servidor, e esperar não resolve. Reiniciar o servidor libera a retenção; se ela voltar, é preciso investigar.', // 0989899e
    'err.HOST_MUTATION_UNAVAILABLE': 'O CelikPanel não conseguiu confirmar com segurança que o servidor está pronto para alterações. Recarregue a página e tente novamente.', // 4332d822
    'err.service_operation_busy': 'Outra operação de pacotes já está em andamento. Aguarde o fim dela.', // bdd3f3ad
    'err.service_operation_busy.agent_startup': 'O servidor está terminando o trabalho de inicialização após a atualização ou o reinício. Não é preciso fazer nada: isso termina por si só em um ou dois minutos. Depois, clique no mesmo botão novamente.', // afde54bb
    'err.service_operation_busy.agent_held': 'Nada foi iniciado: o agente do servidor retém todas as alterações, porque não conseguiu comprovar o que uma alteração inacabada deixou neste servidor. Os sites, o e-mail e o DNS continuam funcionando. Você, proprietário do servidor: execute no servidor sudo systemctl restart celikpanel-agent. Só o agente reinicia, e ele termina a verificação ao iniciar. Depois, clique no mesmo botão novamente.', // b9170217
    'err.service_operation_request_conflict': 'Este identificador de solicitação já pertence a outra operação de pacotes. Recarregue e tente novamente.', // a483966e
    'err.service_operation_runner_panicked': 'A operação de pacotes parou inesperadamente. O estado final do servidor precisa ser verificado antes de outra ação.', // b209c04d
    'err.operation_state_persist_failed': 'Não foi possível salvar o estado da operação de pacotes. Verifique o estado do servidor antes de outra ação.', // fbd5ddd8
    'err.operation_start_failed': 'Não foi possível iniciar a operação de pacotes.', // e456a849
    'err.service_install_failed': 'Não foi possível instalar e verificar o serviço.', // 4ff5459c
    'err.node_runtime_install_failed': 'Não foi possível instalar e verificar o ambiente de execução do Node.js.', // f8e88d16
    'err.vpn_users_not_applied': 'O WireGuard está instalado, mas o CelikPanel não conseguiu confirmar que a lista de usuários dele foi aplicada. Você, proprietário do servidor: corrija o que a linha abaixo indica, depois abra a página VPN e clique em “Sincronizar novamente com segurança”. Não é preciso instalar o WireGuard de novo.', // 534494a6
    'err.vpn_users_held': 'O WireGuard está instalado, mas não foi possível aplicar a lista de usuários dele, e o agente do servidor não conseguiu comprovar o que a tentativa deixou na VPN em execução. Até concluir a verificação, ele retém todas as alterações neste servidor. Quando o agente voltar a aceitar alterações, abra a página VPN e clique em “Sincronizar novamente com segurança”. Não é preciso instalar o WireGuard de novo.', // b0459a7e
    'err.mail_profile_install_failed': 'Não foi possível instalar e verificar o perfil de e-mail.', // 81b9c75a
    'common.buildHint': 'A revisão do git que este painel está executando. Ela vem do servidor em execução; portanto, muda sempre que uma nova compilação entra realmente em uso.', // e010199d
    'common.fullCommit': 'commit completo {commit}', // 07032aab
    'common.agentMismatch': 'agente divergente', // d861842d
    'common.agentMismatchHint': 'O serviço em segundo plano está executando uma compilação ({commit}) diferente da do painel. Execute a atualização novamente para que os dois lados coincidam — até lá, eles podem divergir sobre o que é permitido.', // 7a02c23a
    'common.retry': 'Tentar novamente', // 942087cc
    'common.staleNotice': 'Não foi possível ler isto novamente no servidor agora; o que aparece abaixo é o estado de {time}. Nada foi alterado. Os controles que removem ou alteram algo ficam desativados até uma nova leitura.', // 9766527f
    'common.resultUnknown': 'A conexão caiu antes de a resposta chegar; por isso, não se sabe se a alteração foi feita. Nada é enviado uma segunda vez. O que é exibido está sendo lido novamente; confira antes de repetir a ação.', // cd71a43b
    'common.resultUnknownRead': 'A conexão caiu antes de a resposta chegar; por isso, não se sabe se a alteração foi feita. Nada foi enviado uma segunda vez. O que é exibido aqui foi lido novamente às {time}: confira antes de repetir a ação.', // 12347f57
    'common.resultUnknownMade': 'A conexão caiu antes de a resposta chegar, e nada foi enviado uma segunda vez. A nova leitura das {time} mostra a alteração; portanto, ela foi salva. Nada precisa ser enviado de novo.', // 3473e121
    'common.resultUnknownNotMade': 'A conexão caiu antes de a resposta chegar, e nada foi enviado uma segunda vez. A nova leitura das {time} não mostra a alteração; por isso, não se sabe se ela foi salva. O que você digitou continua aqui. Se o servidor ainda estava trabalhando quando a conexão caiu, a alteração pode aparecer depois: verifique novamente antes de enviá-la uma segunda vez.', // c891ef8e
    'common.resultUnknownUnread': 'A conexão caiu antes de a resposta chegar; por isso, não se sabe se a alteração foi feita. Nada foi enviado uma segunda vez. Também não foi possível ler novamente o estado atual; por isso, os controles que alteram ou removem algo continuam desativados. Verifique novamente.', // 4a5ae3f2
    'common.checkAgain': 'Verificar novamente', // fb7099ad
    'common.technicalDetails': 'Detalhes técnicos', // 890ab358
    'common.cancel': 'Cancelar', // 19766ed6
    'common.continue': 'Continuar', // 31fbef16
    'common.delete': 'Excluir', // e2d0a549
    'operation.working': 'Trabalhando no servidor…', // 555d31de
    'rights.grantor.administrator': 'ao administrador', // 3633d78a
    'rights.grantor.provider': 'ao seu provedor ({name})', // be4fbbc5
    'common.close': 'Fechar', // 7d9eb7ac
    'common.back': 'Voltar', // 76900f1b
    'common.itemsTotalOne': '1 item', // d1ecad4a
    'common.itemsTotal': '{n} itens', // 9d073515
    'common.remove': 'Remover', // c3812fc4
    'common.home': 'Página inicial', // 3a786953
    'services.notChecked': 'Ainda não verificado', // 881d23f6
    'common.copy': 'Copiar', // e21f935f
    'nav.vpn': 'VPN', // 2762a067
    'dnssrv.continue': 'Continuar', // 31fbef16
    'services.install': 'Instalar', // 569ca49f
    'services.installed': '{name}: instalado.', // 1b88c332
    'services.operation.title': 'Instalando {name}', // cdcbe249
    'services.operation.removeTitle': 'Removendo {name}', // 84acd2f6
    'services.operation.removeFailedTitle': '{name}: remoção interrompida', // adce3808
    'services.operation.removeHint': 'Ninguém precisa agir. Removidos primeiro: {together}. A operação continua se você fechar esta página ou se o painel reiniciar.', // 832f06af
    'services.operation.phase.removing': 'Removendo {name}…', // 6adf7b35
    'services.operation.phase.removeSetting': 'Desativando as verificações agendadas…', // 5646a17f
    'services.operation.phase.installingStep': 'Instalando {name}…', // 9a6d1018
    'services.operation.installTogetherHint': 'Ninguém precisa agir. Instalados primeiro, nesta mesma operação: {together}. Ela continua se você fechar esta página ou se o painel reiniciar.', // 4dac5e59
    'services.operation.installTogetherKept': 'Instalados antes da etapa que falhou e mantidos: {names}. Clique em “Instalar” novamente depois de corrigir a causa; só o que ainda falta é instalado.', // 9eb28986
    'services.operation.activeCheckInProgress': 'O painel ainda está verificando se há uma operação de pacotes em andamento. Tente novamente em instantes.', // 5869b007
    'services.operation.actionLocked': 'Outra operação de pacotes ou verificação de segurança já está em andamento.', // 0df1303f
    'services.operation.starting': 'Iniciando a operação no servidor…', // c8c790f3
    'services.operation.running': 'A instalação está em andamento…', // ce9c4dee
    'services.operation.recoveringRequest': 'Verificando se a solicitação de instalação anterior chegou ao servidor…', // 53885bec
    'common.reloadPage': 'Recarregar a página', // 437d0d63
    'login.panelAddressHint': 'Endereço HTTPS configurado para este painel:', // b817f232
    'license.connectionRetry': 'A última verificação de acesso falhou. Uma nova tentativa é feita automaticamente; a página atual é mantida enquanto o último acesso confirmado continuar válido.', // 97b993b1
    'services.operation.reloadHelp': 'Recarregar reconecta à operação registrada. Isso não inicia outra instalação.', // b7a98f28
    'services.operation.reconnecting': 'Conexão interrompida. Reconectando sem desbloquear o painel…', // d8de1714
    'services.operation.reconnectingAuto': 'Esta página consulta o servidor de novo a cada poucos segundos, automaticamente; você não precisa clicar em nada.', // d3b01c97
    'services.operation.reconnectSlow': 'Esta página está há mais de um minuto sem receber uma resposta utilizável do painel; por isso, o resultado desta operação ainda não é conhecido. Isso não significa que ela tenha falhado: o servidor guarda o registro da operação, e esta página continua perguntando automaticamente. Não inicie a operação de novo. Se o painel ainda não responder, verifique no servidor se ele está em execução: sudo systemctl status celikpanel-panel. Se estiver parado, inicie-o com sudo systemctl start celikpanel-panel e depois recarregue esta página.', // af6b9a48
    'services.operation.refreshing': 'A operação no servidor terminou. Verificando o estado atual do serviço…', // 3f0cf1f1
    'services.operation.backgroundHint': 'A instalação continua no servidor mesmo que você feche ou recarregue esta página. Quando você voltar, esta página encontra a mesma instalação e mostra o andamento; ela nunca inicia uma segunda. As outras alterações no painel esperam até que o resultado seja conhecido.', // 3d24a42f
    'services.operation.id': 'Operação: {id}', // f9fbf513
    'services.operation.dismiss': 'Dispensar o erro de instalação', // 399c6e91
    'services.operation.startFailed': 'Não foi possível iniciar a instalação. O servidor não retornou uma operação ativa.', // 11a1d23f
    'services.operation.recoveryStorageUnavailable': 'A instalação não foi iniciada. Este navegador não permite que o painel guarde a pequena anotação de que precisa para acompanhar uma instalação quando a página é recarregada. Permita que este site armazene dados no seu navegador e tente novamente.', // 69394af3
    'services.operation.failedTitle': '{name}: a instalação falhou', // 8c734dae
    'services.operation.stoppedTitle': '{name}: instalação interrompida', // 31e77313
    'services.operation.failedChecking': 'A instalação falhou. Verificando o estado resultante do serviço.', // 61527721
    'services.operation.failedCheckingHint': 'O erro foi registrado. O CelikPanel está verificando o que mudou antes de permitir outra operação. A instalação não será reiniciada automaticamente.', // fddc1542
    'services.operation.failedConnectionHint': 'A instalação falhou, e não é possível verificar agora o estado resultante do serviço. Verifique a conexão do painel e do agente. O CelikPanel repetirá a verificação do estado, não a instalação.', // 325a2363
    'services.operation.stepLeftTitle': '{name}: instalado, falta uma etapa', // 99980f50
    'services.operation.stepLeftChecking': 'A instalação em si foi concluída, mas uma etapa posterior não. Verificando o estado resultante do serviço.', // 75fde470
    'services.operation.held': 'O agente do servidor retém todas as alterações neste servidor.', // 89e39461
    'services.operation.heldHint': 'Os sites, o e-mail e o DNS continuam funcionando. Você, proprietário do servidor: execute no servidor sudo systemctl restart celikpanel-agent. Só o agente reinicia; ele termina a verificação ao iniciar e depois volta a aceitar alterações. Esta janela consulta de novo automaticamente e se fecha; nada é instalado uma segunda vez. Se ela ainda estiver aqui um minuto depois, o agente informa o motivo: sudo journalctl -u celikpanel-agent -n 50.', // 263ed984
    'services.operation.uncertainHint': 'O estado mais recente do servidor não foi confirmado. O CelikPanel está verificando a mesma solicitação; não inicie uma segunda instalação. Se isso persistir, verifique a conexão com o servidor e use o ID da operação para examinar os logs.', // d4c93b10
    'services.operation.verifyingHint': 'A operação no servidor terminou. O CelikPanel está verificando o estado atual do serviço antes de permitir outra alteração. Aguardar esta verificação não executa a instalação de novo.', // b35ffc09
    'services.operation.failureNextStep': 'Siga as instruções de recuperação acima. Antes de iniciar outra alteração, examine o estado do componente e os detalhes informados. Fechar esta mensagem não repete a operação.', // ab8e3fe0
    'services.operation.phase.scanning': 'Verificando os serviços instalados…', // c1fd803a
    'services.operation.phase.syncing': 'Aplicando a configuração relacionada do serviço…', // bd7532e4
    'services.operation.phase.syncing_dns': 'Publicando a configuração DNS necessária…', // 4a7c76df
    'services.operation.phase.firewall_waiting': 'Aguardando: outra alteração ou o gerenciador de pacotes está ocupando este servidor; por isso, a atualização do firewall espera e não iniciou nada. Ninguém precisa agir: ela continua automaticamente assim que o servidor ficar livre.', // 13060a34
    'services.operation.phase.package_manager_waiting': 'Aguardando: uma tarefa de pacotes está em andamento neste servidor, por exemplo, a busca de atualizações do próprio sistema. Esta operação ainda não começou e não alterou nada. Ninguém precisa agir: ela começa automaticamente quando a tarefa terminar. Se isso levar mais de meio minuto, ela para e informa isso.', // ce7f090d
    'services.operation.failed': 'A instalação falhou no servidor.', // dee8a39f
    'services.operation.resultUnknown': 'O CelikPanel não conseguiu confirmar o resultado de uma etapa desta instalação; por isso, parou em vez de supor. Nada precisa ser verificado nem reparado no servidor por causa disso. O que você faz: inicie a mesma instalação novamente; o que já foi concluído é mantido, e esta etapa é aplicada mais uma vez. Se ela parar na mesma etapa pela segunda vez, repasse a linha em “Detalhes” ao administrador do servidor ou ao suporte.', // fa34bca0
    'services.operation.phase.queued': 'Na fila do servidor…', // a1bcfd2d
    'services.operation.phase.running': 'A instalação está em andamento…', // ce9c4dee
    'services.operation.phase.preparing': 'Preparando os pacotes…', // 4ca0d085
    'services.operation.phase.downloading': 'Baixando os pacotes…', // 47622a26
    'services.operation.phase.installing': 'Instalando os pacotes…', // 95de7a5b
    'services.operation.phase.configuring': 'Configurando o serviço…', // b10e30a9
    'services.operation.phase.starting': 'Iniciando o serviço…', // 7d86ad11
    'services.operation.phase.verifying': 'Verificando o serviço…', // 2d28b633
    'services.operation.phase.finalizing': 'Finalizando a instalação…', // 18893c16
    'users.cancel': 'Cancelar', // 19766ed6
    'imp.banner': 'Você está navegando como {name}.', // fd2d1100
    'imp.bannerBy': 'Visualizando como {name}. Você é {operator}; tudo o que você fizer aqui é registrado em seu nome.', // facafac1
    'imp.return': 'Voltar à minha conta', // d25cdda2
    'profile.changePassword': 'Alterar senha', // 3f9c991f
    'profile.changeEmail': 'Alterar e-mail', // ff2ec261
    'profile.current': 'Senha atual', // 72ed2bd7
    'profile.new': 'Nova senha', // 3dd9df44
    'profile.new2': 'Nova senha (novamente)', // 2b88114d
    'profile.mismatch': 'As novas senhas não coincidem.', // 8298ff58
    'profile.changed': 'Senha alterada.', // a768c77b
    'profile.wrongCurrent': 'A senha atual está incorreta.', // 7bd90cab
    'nav.import': 'Importar', // 2cff9baa
    'err.REQUEST_ID_REQUIRED': 'Esta página foi aberta antes de o CelikPanel ser atualizado; por isso, o servidor não aceitou a alteração e nada foi alterado. Recarregue a página e faça a alteração novamente.', // 7da7f7b9
    'err.REQUEST_ID_REUSED': 'Esta alteração foi enviada com um identificador que o servidor já usou para outra alteração; por isso, ela não foi realizada. Recarregue a página e faça a alteração novamente.', // 00a4acae
    'err.REQUEST_IN_PROGRESS': 'Esta alteração ainda está em andamento no servidor. Ela não foi iniciada uma segunda vez. Aguarde um pouco e recarregue a página para ver o resultado; não a envie de novo.', // 096f0bdd
    'err.REQUEST_OUTCOME_UNKNOWN': 'O CelikPanel reiniciou ou falhou durante esta alteração; por isso, não se sabe se ela foi concluída. Ela não será executada de novo automaticamente. Recarregue a página e verifique o estado atual; faça a alteração novamente somente se ela estiver faltando.', // 86d80130
    'err.REQUEST_COMPLETED_RESULT_NOT_RETAINED': 'Esta alteração já foi feita; ela não foi feita uma segunda vez. O resultado foi exibido uma única vez e não é guardado. Recarregue a página para ver o estado atual; se você ainda precisa do que foi exibido uma única vez (uma senha ou um arquivo de configuração), crie um novo.', // fc8cd3cc
    'err.REQUEST_COMPLETED_RESULT_NOT_RETAINED.failed': 'Esta alteração já terminou com um erro, e essa resposta não é guardada; não houve uma segunda tentativa. Recarregue a página e verifique o estado atual; faça a alteração novamente somente se ela estiver faltando.', // aafea473
    'common.lostAsked': 'Nenhuma resposta chegou para esta alteração, e pedir a mesma resposta ao servidor mais uma vez também não trouxe nenhuma; por isso, não se sabe se a alteração foi feita. Consultar de novo nunca faz a alteração uma segunda vez.', // c551ae4b
    'common.lostInterrupted': 'O CelikPanel reiniciou ou falhou durante esta alteração; por isso, não se sabe se ela foi concluída. Ela não será executada de novo automaticamente.', // 5e4b2211
    'common.lostRunning': 'Esta alteração ainda está em andamento no servidor; por isso, o resultado ainda não é conhecido. Ela não foi iniciada uma segunda vez.', // 5240880f
    'common.lostStateReading': 'O que é exibido aqui está sendo lido novamente. Os controles que alteram ou removem algo ficam desativados até o fim da leitura.', // 2a9dd0f3
    'common.lostStateRead': 'O que é exibido aqui foi lido novamente às {time}. Confira antes de fazer a alteração de novo; se ela ainda puder estar em andamento, verifique novamente daqui a pouco.', // d1a15ad2
    'common.lostStateUnread': 'Não foi possível ler novamente o estado atual; por isso, os controles que alteram ou removem algo continuam desativados. Verifique novamente.', // b4e5f661
    'common.lostStateMade': 'A resposta a esta alteração não chegou a esta página, mas a nova leitura das {time} mostra a alteração; portanto, ela foi feita. Nada precisa ser enviado de novo.', // 67475d28
    'common.lostStateNotMade': 'A nova leitura das {time} não mostra a alteração; por isso, não se sabe se ela foi feita. O que você digitou continua aqui. Se o servidor ainda estiver trabalhando nela, a alteração pode aparecer depois: verifique novamente antes de enviá-la uma segunda vez.', // 93bdbcf2
    'recovery.waitingProlongedLoading': 'O CelikPanel ainda está carregando; ele se abre automaticamente. Se esta página continuar assim, recarregue-a.', // 92af90c6
    'recovery.waitingLong': 'O painel está sem responder há algum tempo. O CelikPanel continua verificando automaticamente; você também pode verificar agora.', // 6ed33a30
    'recovery.checkNow': 'Verificar agora', // 2937cffb
    'recovery.failure.network': 'A conexão com o painel falhou antes de haver resposta (recusada, fechada ou inacessível). Se isso continuar, o administrador do servidor verifica se o serviço do CelikPanel está em execução.', // fd460c26
    'recovery.failure.status': 'O servidor respondeu com o erro HTTP {status}. Se isso continuar, o administrador do servidor verifica o serviço do CelikPanel e o log dele.', // 8f294f36
    'recovery.lastKnown': 'Último estado conhecido, antes desta espera: {cause}', // 5e831246
    'recovery.failure.invalid': 'O painel respondeu, mas esta página não conseguiu ler a resposta. Recarregar o CelikPanel carrega a interface compatível com o painel.', // 47407155
};
