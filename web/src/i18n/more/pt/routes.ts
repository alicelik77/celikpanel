// Written by scripts/translations.mjs; do not edit by hand.
export const routes: Record<string, Record<string, string>> = {
    apiTokens: {
        'apitok.title': 'Tokens de API', // fa884c0e
        'apitok.desc': 'Permita que seus próprios programas e scripts trabalhem com esta conta: listar e alterar domínios, registros DNS, caixas de correio, bancos de dados e backups. Um token nunca alcança senhas, a verificação em duas etapas, outros tokens nem as configurações do servidor.', // 4ec9de4c
        'apitok.checking': 'Lendo seus tokens de API…', // 43c7f883
        'apitok.readFailed': 'Não foi possível ler seus tokens de API, por isso nenhum é mostrado. Isso não significa que não existam. Nada foi alterado.', // 49570aa8
        'apitok.off.admin': 'A API remota está desativada neste servidor, por isso nenhum token funciona agora. Ative-a em Configurações, Painel.', // cfc25162
        'apitok.off.other': 'A API remota está desativada neste servidor, por isso nenhum token funciona agora. O administrador pode ativá-la.', // 8ef627bc
        'apitok.off.open': 'Abrir Configurações', // 3f940108
        'apitok.refused.plan': 'Seu plano não inclui a API remota, por isso você não pode criar um token e os existentes não funcionam. Peça {grantor} que inclua “API remota” no seu plano.', // 89560f67
        'apitok.refused.noSubscription': 'Esta conta ainda não tem assinatura, por isso não pode usar a API remota. Peça {grantor} que atribua um plano.', // a7151af7
        'apitok.refused.impersonation': 'Os tokens são criados pelo titular da conta com a própria entrada, não com “Entrar como”. Você ainda pode remover um token aqui.', // 9bd920e0
        'apitok.grantor.admin': 'ao administrador', // 3633d78a
        'apitok.grantor.provider': 'ao seu provedor ({name})', // be4fbbc5
        'apitok.name': 'Nome', // dcd1d522
        'apitok.namePlaceholder': 'Por exemplo: script de backup', // 730987f4
        'apitok.scope': 'O que ele pode fazer', // e4d4e49f
        'apitok.scope.read': 'Somente leitura', // 8ac76735
        'apitok.scope.manage': 'Ler e alterar', // 216c1101
        'apitok.expiry': 'Termina após', // 9826e25b
        'apitok.days': '{n} dias', // 901bac8a
        'apitok.password': 'Sua senha atual', // 4e2baa8d
        'apitok.code': 'Código de duas etapas', // 1f5531e2
        'apitok.reauthHint': 'Um token é uma chave duradoura da sua conta, por isso sua senha é pedida novamente (e o código de duas etapas, quando a verificação está ativada).', // 12c0b5a6
        'apitok.reauthNeeded': 'Digite sua senha atual para criar um token.', // 7ded400f
        'apitok.reauthNeededCode': 'Digite sua senha atual e o código de 6 dígitos do seu aplicativo de autenticação para criar um token.', // f1ae647a
        'apitok.reauthFailed': 'A senha ou o código de duas etapas não está correto, por isso nenhum token foi criado. Digite-os novamente.', // af494ea5
        'apitok.reauthLimited': 'Houve tentativas de senha demais, por isso nenhum token foi criado. Espere alguns minutos e tente novamente.', // 7e5cc1f5
        'apitok.create': 'Criar token', // 854dc3db
        'apitok.creating': 'Criando o token…', // 5efb70f1
        'apitok.nameRequired': 'Dê um nome ao token (até 64 caracteres) para saber depois onde ele é usado.', // 80c7048c
        'apitok.limit': 'Você tem {n} tokens em funcionamento, o máximo que uma conta pode ter. Primeiro, remova um que não usa mais.', // 0d26cca5
        'apitok.made.title': 'Copie seu novo token agora', // 013cadca
        'apitok.made.desc': 'Ele é mostrado somente esta vez, e o CelikPanel não o guarda. Guarde-o como uma senha. Envie-o como o cabeçalho Authorization: Bearer <token>.', // 614b240c
        'apitok.made.copy': 'Copiar', // e21f935f
        'apitok.made.copied': 'Copiado', // 8d525e5f
        'apitok.made.done': 'Já a salvei', // d8163198
        'apitok.unknown': 'A resposta não chegou, por isso não se sabe se um token foi criado. A lista foi lida novamente: se aparecer nela um token que você nunca viu, remova-o e crie um novo.', // 136e28bd
        'apitok.notRetained': 'Um token foi criado, mas a resposta se perdeu no caminho e ele não pode ser mostrado novamente. Remova o token mais recente da lista e crie um novo.', // fcb0eb55
        'apitok.empty': 'Ainda não há tokens de API.', // 6fb7242c
        'apitok.state.active': 'Em funcionamento', // a92f0449
        'apitok.state.expired': 'Expirado', // 424a2551
        'apitok.state.ended': 'Encerrado: sua senha, seu endereço de e-mail ou sua verificação em duas etapas mudou depois que ele foi criado, ou um administrador alterou a conta', // 8f48ecfa
        'apitok.created': 'Criado em {date}', // 76ea75f3
        'apitok.expires': 'termina em {date}', // c41d2792
        'apitok.lastUsed': 'usado pela última vez em {date} a partir de {ip}', // 08f0ad52
        'apitok.neverUsed': 'nunca usado', // dd57c281
        'apitok.remove': 'Remover', // c3812fc4
        'apitok.remove.title': 'Remover o token “{name}”?', // e7d7f6d8
        'apitok.remove.message': 'Os programas que o usam param de funcionar imediatamente. Um token removido não pode ser recuperado; você pode criar um novo.', // f5020c77
        'apitok.remove.progress': 'Removendo o token', // 10e5831a
        'apitok.remove.done': 'O token foi removido. Ele não funciona mais.', // 590d5db6
        'apitok.remove.failed': 'O token não foi removido. {reason}', // 47ec0926
        'apitok.remove.unknown': 'A resposta não chegou, por isso não se sabe se o token foi removido. A lista foi lida novamente; remova-o outra vez se ele ainda estiver nela.', // 327f963c
        'apitok.error.generic': 'O servidor não aceitou a solicitação, por isso nada foi alterado. Tente novamente; se isso se repetir, o administrador pode consultar o log do painel.', // 1d436298
        'apitok.error.disabled': 'Enquanto isso, a API remota foi desativada neste servidor, por isso nenhum token foi criado.', // f8b3dfa8
        'apitok.error.permission': 'Seu plano não inclui a API remota, por isso nenhum token foi criado.', // 30f52307
        'apitok.switch.title': 'API remota', // b624938a
        'apitok.switch.desc': 'Permite que as contas criem tokens de API em Minha conta para os próprios programas. Fica desativada até você ativá-la.', // f4ffbbc6
        'apitok.switch.checking': 'Lendo se a API remota está ativada…', // 8e5c2f47
        'apitok.switch.readFailed': 'Não foi possível ler se a API remota está ativada. Nada foi alterado.', // 814d9cc5
        'apitok.switch.on': 'Ativada: {n} tokens em funcionamento neste servidor.', // c6f5dd72
        'apitok.switch.off': 'Desativada: nenhum token de API funciona neste servidor.', // 80bc6921
        'apitok.switch.turnOn': 'Ativar', // 5a1f096a
        'apitok.switch.turnOff': 'Desativar', // 06f0e210
        'apitok.switch.onTitle': 'Ativar a API remota?', // f34c5b6a
        'apitok.switch.onMessage': 'As contas cujo plano inclui “API remota” (todo plano com todas as permissões a inclui) podem então criar tokens em Minha conta. Um token alcança somente domínios, registros DNS, caixas de correio, bancos de dados e backups da própria conta, nunca senhas, outras contas nem as configurações do servidor. Você pode desativá-la a qualquer momento.', // d6a164c5
        'apitok.switch.offTitle': 'Desativar a API remota?', // 2eb49cd3
        'apitok.switch.offMessage': 'Todos os tokens de API neste servidor param de funcionar imediatamente. Os tokens são mantidos e voltam a funcionar quando você a ativar novamente.', // 3c2e0b8c
        'apitok.switch.progressOn': 'Ativando a API remota', // 26069a03
        'apitok.switch.progressOff': 'Desativando a API remota', // bb897e5d
        'apitok.switch.doneOn': 'A API remota está ativada.', // 11222076
        'apitok.switch.doneOff': 'A API remota está desativada. Nenhum token funciona agora.', // e01ccac7
        'apitok.switch.failed': 'A configuração não foi alterada. {reason}', // f077a231
        'apitok.switch.unknown': 'A resposta não chegou, por isso não se sabe se a configuração mudou. Ela foi lida novamente; confira a linha acima.', // c2777f93
    },
    appsWords: {
        'appsw.db.notOffered': 'Esta assinatura não inclui bancos de dados, e esta aplicação precisa de um. Peça {grantor} que os inclua.', // 8f82e717
        'appsw.db.notOffered.you': 'Esta assinatura não inclui bancos de dados, e esta aplicação precisa de um. Você os inclui para este cliente na página Usuários.', // 65100fef
        'appsw.db.limit': 'O limite de bancos de dados desta assinatura foi atingido, e esta aplicação precisa de um banco de dados próprio. Exclua um banco de dados que não é mais usado ou peça um plano maior ao seu provedor.', // 0e5518a0
        'appsw.db.limit.administrator': 'O limite de bancos de dados desta assinatura foi atingido, e esta aplicação precisa de um banco de dados próprio. Exclua um banco de dados que não é mais usado ou dê à assinatura um plano maior.', // f63d87a8
        'appsw.disk.subscription': 'Esta assinatura não tem mais espaço em disco suficiente para esta aplicação. Libere espaço ou peça um plano maior ao seu provedor.', // b60f8b38
        'appsw.disk.subscription.administrator': 'Esta assinatura não tem mais espaço em disco suficiente para esta aplicação. Libere espaço ou dê à assinatura um plano maior.', // 40115c45
        'appsw.disk.server': 'O servidor não tem espaço para esta aplicação. O administrador do servidor pode liberar espaço.', // b188804e
        'appsw.disk.server.administrator': 'O servidor tem {free} MB livres onde ficam os sites, e esta aplicação precisa de cerca de {needed} MB. Libere espaço no servidor e depois instale.', // cf35a0fd
        'appsw.unmet': 'Este site não atende a um dos requisitos desta aplicação. Pergunte ao seu provedor qual.', // 1d68a621
        'appsw.unmet.administrator': 'Este site não atende a um dos requisitos desta aplicação, e o servidor não informou qual.', // 8cd51508
        'appsw.removedDatabaseKept': '{name} foi removido, mas não foi possível remover o banco de dados {database} dele. Remova-o em Bancos de dados.', // 345ee41a
        'appsw.removedDatabaseKept.unnamed': '{name} foi removido, mas não foi possível remover o banco de dados dele. Remova-o em Bancos de dados.', // 92016d92
    },
    dataTools: {
        'dbt.size': 'Tamanho', // 1af85190
        'dbt.tables': 'Tabelas', // e3fe2a3f
        'dbt.connections': 'Conexões abertas', // 93a2bb5e
        'dbt.reading': 'Lendo o tamanho e as tabelas…', // a94809ae
        'dbt.unread': 'Não foi possível ler o tamanho e as tabelas agora; o banco de dados em si não é afetado.', // 16082189
        'dbt.connection': 'Dados de conexão', // 51bfffbc
        'dbt.host': 'Servidor', // aef7de28
        'dbt.port': 'Porta', // 72e9a59f
        'dbt.database': 'Banco de dados', // fa7fe671
        'dbt.user': 'Nome de usuário', // b82e11da
        'dbt.password': 'Senha', // e7cf3ef4
        'dbt.passwordMade': 'Definida quando o banco de dados foi criado; defina uma nova com “Nova senha” em Usuários, abaixo.', // 49668b57
        'dbt.userMade': 'Criado com o banco de dados.', // f56e0d9a
        'dbt.otherUsers': 'Criado com o banco de dados; os outros usuários estão listados em Usuários, abaixo.', // 5fae5f56
        'dbt.export': 'Exportar', // 36648955
        'dbt.import': 'Importar', // 2cff9baa
        'dbt.copy': 'Copiar', // e21f935f
        'dbt.check': 'Verificar', // 9d60841e
        'dbt.repair': 'Reparar tabelas', // 1769133d
        'dbt.exportTitle': 'Exportando {name}', // ae0a23d4
        'dbt.exportReady': 'A exportação de {name} está sendo baixada ({size}).', // 115193b5
        'dbt.importHeading': 'Importar um dump para {name}', // 1a71f52a
        'dbt.importHint': 'Escolha um arquivo .sql ou .sql.gz (até 4 GiB). Antes, uma cópia de proteção do banco de dados é criada e listada em Backups; se o carregamento parar em um erro, o banco de dados volta a ser como era.', // 695d26c8
        'dbt.importEmpty': 'Esvaziar o banco de dados primeiro (recomendado para um dump completo)', // 671d4079
        'dbt.importEmptyHint': 'Desativado: o arquivo é carregado sobre o que já existe; as tabelas com os mesmos nomes são substituídas pelo arquivo.', // 157974a6
        'dbt.importFile': 'Arquivo de dump', // b33f0a95
        'dbt.importStart': 'Importar', // 2cff9baa
        'dbt.importConfirm': 'Carregar {file} em {name}? Antes, uma cópia de proteção é criada.', // 9fddfb6d
        'dbt.importConfirmEmpty': 'Esvaziar {name} e carregar {file} nele? Antes, uma cópia de proteção é criada, por isso isto pode ser desfeito na seção “Backups”.', // b357dfd0
        'dbt.importTitle': 'Importando para {name}', // b1b50c37
        'dbt.imported': '{file} foi carregado em {name}. A cópia de proteção {safety} é mantida em Backups.', // 237c1717
        'dbt.importBlockedClient': 'O cliente do MariaDB deste servidor é antigo demais para carregar um arquivo com segurança, por isso a importação está desativada aqui. O administrador atualiza os pacotes do MariaDB do servidor; depois disso, “Importar” funciona.', // 4429642a
        'dbt.importBlockedUser': 'Este banco de dados não tem nenhum usuário com senha guardada para carregar o arquivo. Adicione um usuário a ele na seção “Bancos de dados” do domínio; depois disso, “Importar” funciona.', // 5cad9de0
        'dbt.tooBig': 'O arquivo tem mais de 4 GiB; divida-o ou fale com o administrador.', // d1f6e081
        'dbt.uploadNote': '{done} de {total} enviados', // 8992b2fb
        'dbt.copyHeading': 'Copiar {name} para um novo banco de dados', // 355d4ed2
        'dbt.copyHint': 'Para testar alterações com segurança. A cópia é um novo banco de dados com usuário próprio e conta para o limite de bancos de dados do plano.', // eab8fb91
        'dbt.copyName': 'Nome da cópia', // da50c072
        'dbt.copyStart': 'Criar a cópia', // a631e0b7
        'dbt.copyTitle': 'Copiando {name}', // a26e7f39
        'dbt.copied': 'A cópia {copy} está pronta (usuário {user}).', // b287d48a
        'dbt.checkTitle': 'Verificando {name}', // 290d4263
        'dbt.repairTitle': 'Reparando {name}', // abd230b9
        'dbt.checkedOK': '{n} tabelas verificadas; nenhum problema encontrado.', // 78c9832a
        'dbt.checkedProblems': '{n} tabelas verificadas; {p} requerem atenção:', // a2b1e269
        'dbt.selfRepairing': '{n} tabelas usam um mecanismo que se repara sozinho (InnoDB); elas não têm etapa de reparo.', // aafc8829
        'dbt.pgCheckOK': 'Estatísticas atualizadas e espaço recuperado em {n} tabelas (VACUUM ANALYZE). O próprio PostgreSQL mantém as tabelas consistentes, por isso não há etapa de reparo.', // 4a97f1f6
        'dbt.close': 'Fechar', // 7d9eb7ac
        'opstep.dbExport.check': 'Verificando o banco de dados', // be13860b
        'opstep.dbExport.dump': 'Gravando o dump de {name}', // 66f42b17
        'opstep.dbExport.ready': 'Preparando o download', // 8c2ba9ce
        'opstep.dbImport.upload': 'Enviando o arquivo ao servidor', // f745a176
        'opstep.dbImport.check': 'Verificando o banco de dados e o plano', // ad308a1a
        'opstep.dbImport.safety': 'Criando a cópia de proteção', // 1b15184c
        'opstep.dbImport.load': 'Carregando o arquivo em {name}', // 9054df08
        'opstep.dbImport.finish': 'Concluindo', // 0052205c
        'opstep.dbCopy.check': 'Verificando o nome e o plano', // 8dedaf47
        'opstep.dbCopy.create': 'Criando {copy}', // 73370a88
        'opstep.dbCopy.copy': 'Copiando os dados', // c82a6251
        'opstep.dbCheck.check': 'Verificando o banco de dados', // be13860b
        'opstep.dbCheck.check_tables': 'Verificando cada tabela', // 273ceb13
        'opstep.dbCheck.repair_tables': 'Reparando as tabelas', // b4d50e47
        'vst.title': 'Visitantes', // 68f7d7fb
        'vst.hint': 'Contados a partir do log de acesso deste próprio site: visualizações de página de navegadores, com os robôs à parte. Os visitantes são endereços distintos por dia (somados ao longo de uma semana ou de um mês); nenhum endereço é guardado. As páginas são mostradas sem os parâmetros do endereço, e as origens, pelo nome do site.', // c878f8b1
        'vst.reading': 'Lendo as estatísticas de visitantes…', // 2d896dc2
        'vst.unread': 'Não foi possível ler as estatísticas de visitantes agora. O site em si não é afetado.', // 8bdce1a9
        'vst.readFailed': 'Não foi possível ler o log de acesso agora, por isso hoje e os dias mais recentes podem faltar; os dias guardados antes são mostrados.', // fd7c4ba5
        'vst.partial': 'O log de acesso é muito grande, por isso só a parte mais recente foi lida; os dias mais antigos podem estar incompletos.', // 4ed671e7
        'vst.today': 'Hoje', // 2b065c7c
        'vst.week': 'Últimos 7 dias', // 0603deca
        'vst.month': 'Últimos 30 dias', // f8f03fb4
        'vst.visitorsViews': 'visitantes · {views} visualizações de página', // 2ea874da
        'vst.day': 'Dia', // 8f2364e1
        'vst.visitors': 'Visitantes', // 68f7d7fb
        'vst.views': 'Visualizações de página', // fbd70afd
        'vst.hits': 'Solicitações', // ada27592
        'vst.sent': 'Enviado', // c16bc82b
        'vst.none': 'Nenhuma visita registrada nos últimos 7 dias.', // 068d5653
        'vst.topPages': 'Páginas mais vistas (7 dias)', // 28bcab54
        'vst.topReferrers': 'Principais sites de origem (7 dias)', // 48284c51
        'vst.noneYet': 'Nenhum ainda.', // bd3ce633
        'ipl.title': 'Endereços IP', // 5cd222d9
        'ipl.hint': 'Os endereços deste servidor. Todos os sites respondem em todos os endereços, por isso cada endereço é compartilhado por todos os sites. Um endereço dedicado a um só site ainda não é oferecido.', // 1df24849
        'ipl.reading': 'Lendo os endereços…', // f1f16a0f
        'ipl.unread': 'Não foi possível ler os endereços do servidor agora. Nada foi alterado.', // 16803269
        'ipl.public': 'público', // efa1f375
        'ipl.private': 'rede privada', // b9501d0b
        'ipl.shared': 'compartilhado por {n} sites', // ba962444
        'dbu.newPassword': 'Nova senha', // 3dd9df44
        'dbu.newPasswordFor': 'Nova senha para {user}', // db343aaa
        'dbu.newPasswordHint': 'A nova senha vale imediatamente, e as conexões abertas deste usuário são encerradas. Tudo o que se conecta com a senha antiga para de funcionar até receber a nova.', // 330c5f90
        'dbu.change': 'Alterar senha', // 3f9c991f
        'dbu.title': 'Alterando a senha de {user}', // b11c45c4
        'dbu.done': 'A senha de {user} foi alterada. Os sites e programas que se conectam como {user} precisam da nova senha na própria configuração (no WordPress, DB_PASSWORD em wp-config.php); até recebê-la, não conseguem alcançar o banco de dados.', // d400b0de
        'dbu.doneApp': 'A senha de {user} foi alterada, e o site {app} em {domain} a recebeu no arquivo de configuração, por isso continua funcionando. Qualquer outro programa que se conecta como {user} também precisa da nova senha.', // d6018e72
        'dbu.doneAppKept': 'A senha de {user} foi alterada, mas o arquivo de configuração do site {app} em {domain} não foi atualizado ({detail}). Coloque a nova senha nele agora; até lá, o site não consegue alcançar o banco de dados.', // b7729fc1
        'dbu.failed': 'A senha não foi alterada.', // 4bbd7368
        'dbu.unknown': 'A resposta não chegou, por isso não se sabe se a senha de {user} mudou. A lista foi lida novamente; se o site parou de funcionar, defina uma nova senha mais uma vez.', // cc922552
        'opstep.dbUserPassword.check': 'Verificando {user} e a nova senha', // ad17ac9e
        'opstep.dbUserPassword.password': 'Definindo a nova senha no servidor de banco de dados', // baedcd0f
        'dbu.users': 'Usuários', // 6b0cc904
        'dbu.noUsers': 'Nenhum usuário pode acessar este banco de dados.', // 368a1fe3
        'dbu.accessOwner': 'criado com o banco de dados', // e3412b7d
        'dbu.accessRead': 'somente leitura', // 1e5e3ce2
        'dbu.accessWrite': 'leitura e gravação', // f685a358
        'dbu.add': 'Adicionar usuário', // eec5c73a
        'dbu.addHeading': 'Um novo usuário para {database}', // af6f2a00
        'dbu.name': 'Nome', // dcd1d522
        'dbu.nameHint': 'Até 16 letras minúsculas, dígitos ou sublinhados. O nome do banco de dados é colocado na frente, por isso o nome completo é único neste servidor.', // afa2f9c0
        'dbu.access': 'Acesso', // ec5ba0ab
        'dbu.accessReadHint': 'Pode ler todas as tabelas, também as adicionadas depois; não pode alterar nada. Para relatórios, backups feitos por outro programa ou um segundo site que só mostra dados.', // 1474d235
        'dbu.accessWriteHint': 'Pode ler e alterar os dados e adicionar tabelas, como o usuário criado com o banco de dados. Não pode criar bancos de dados nem usuários.', // 820496cb
        'dbu.addStart': 'Adicionar o usuário', // 9130990e
        'dbu.addTitle': 'Adicionando {user}', // be3f289c
        'dbu.addedRead': '{user} foi adicionado e pode ler {database}. Ele se conecta com a senha que você definiu; não pode alterar nada.', // 461c2284
        'dbu.addedWrite': '{user} foi adicionado e pode ler e alterar {database}. Ele se conecta com a senha que você definiu.', // d6181091
        'dbu.addFailed': 'O usuário não foi adicionado.', // b44f9f15
        'dbu.addUnknown': 'A resposta não chegou, por isso não se sabe se {user} foi adicionado. A lista foi lida novamente: se {user} estiver nela, foi adicionado; se não, adicione-o novamente.', // bd52efee
        'dbu.remove': 'Remover usuário', // 84a18f0e
        'dbu.removeUser': 'Remover {user}', // fa93a819
        'dbu.removeConfirm': 'Remover {user}? Ele não poderá mais se conectar a {database}. O banco de dados, as tabelas e os dados ficam como estão; tudo o que se conecta como {user} para de funcionar.', // d6bc2212
        'dbu.removeTitle': 'Removendo {user}', // a83467de
        'dbu.removed': '{user} foi removido. {database} e os dados dele não foram alterados.', // fdf730de
        'dbu.removeFailed': 'O usuário não foi removido.', // 33d89126
        'dbu.removeUnknown': 'A resposta não chegou, por isso não se sabe se {user} foi removido. A lista foi lida novamente: se {user} ainda estiver nela, remova-o outra vez.', // 853aab9d
        'opstep.dbUserAdd.check': 'Verificando o nome, a senha e o plano', // 80746991
        'opstep.dbUserAdd.create': 'Criando {user} no servidor de banco de dados e concedendo o acesso', // aa5010a0
        'opstep.dbUserRemove.check': 'Verificando {user}', // a7bea27c
        'opstep.dbUserRemove.delete': 'Removendo {user} e o acesso dele do servidor de banco de dados', // fc23bd79
        'err.DATABASE_USER_EXISTS': 'Já existe um usuário de banco de dados com este nome neste servidor de banco de dados. Escolha outro nome; nada foi alterado.', // 05a5f461
        'err.DATABASE_NAME_TOO_LONG': 'O nome do banco de dados {name} excede o tamanho permitido em {over}. Escolha um nome mais curto ou com menos sublinhados (cada sublinhado conta como dois caracteres). Nada foi alterado.', // 28586961
        'err.DATABASE_USER_NAME_INVALID': 'O nome deve ter de 1 a 16 letras minúsculas, dígitos ou sublinhados, não pode ser “user” e deve ter no máximo 63 caracteres junto com o nome do banco de dados. Nada foi alterado.', // ca43c08f
        'err.DATABASE_USER_ENGINE_FAILED': 'O servidor de banco de dados não fez isso; nada mudou na lista. Tente novamente; se falhar outra vez, o administrador encontra o motivo no log do painel.', // b68b7193
        'err.DATABASE_USER_MADE_WITH_DATABASE': 'Este usuário foi criado com o banco de dados e só sai junto com ele: excluir o banco de dados o remove. Nada foi alterado.', // 3651e302
        'err.DATABASE_USER_USED_ELSEWHERE': 'Este usuário também tem acesso a outro banco de dados, por isso não é removido daqui. Nada foi alterado; primeiro, retire o acesso dele na seção “Bancos de dados” do domínio.', // f01b2f1f
        'err.DATABASE_ACCOUNT_REFUSED': 'O CelikPanel não alterou esta conta de banco de dados. Nada foi alterado. O administrador do servidor decide sobre ela.', // 92786038
        'err.DATABASE_ACCOUNT_REFUSED.privileged': 'O usuário do banco de dados {user} tem permissões de administrador no servidor de banco de dados, por isso o CelikPanel não o alterou. Nada foi alterado. O administrador do servidor decide sobre esta conta.', // 9b777f23
        'err.DATABASE_ACCOUNT_REFUSED.member': 'O usuário do banco de dados {user} é membro de outra função (role) do PostgreSQL, o que nenhum usuário criado pelo CelikPanel é, por isso o CelikPanel não o alterou. Nada foi alterado. O administrador do servidor decide sobre esta conta.', // e1da4aeb
        'err.DATABASE_ACCOUNT_REFUSED.absent': 'O usuário do banco de dados {user} não está no servidor de banco de dados. Nada foi alterado.', // 1ea2161a
        'err.DATABASE_ACCOUNT_REFUSED.unreadable': 'Não foi possível ler o que o usuário do banco de dados {user} possui no servidor de banco de dados, por isso o CelikPanel não o alterou. Nada foi alterado. O administrador do servidor verifica se o servidor de banco de dados responde; depois, a etapa pode ser repetida.', // 9a3206f3
        'err.DATABASE_ACCOUNT_REFUSED.system_database': 'O CelikPanel nunca altera o banco de dados de sistema do próprio servidor de banco de dados. Nada foi alterado.', // 92094fc7
        'err.DATABASE_ACCOUNT_REFUSED.unsupported_engine': 'Este servidor usa MySQL no lugar do MariaDB; o CelikPanel gerencia contas de banco de dados somente no MariaDB, por isso não alterou o usuário do banco de dados {user}. Nada foi alterado. O administrador do servidor faz a alteração no próprio servidor.', // 2e81d15f
        'err.DATABASE_ACCOUNT_REFUSED.owns_objects': 'O usuário do banco de dados {user} é proprietário de tabelas ou outros objetos neste banco de dados, por isso não foi removido. Nada foi alterado. O administrador do servidor primeiro os passa, no servidor, ao usuário do próprio banco de dados (o capítulo Bancos de dados do guia do usuário traz o comando) e depois remove o usuário aqui novamente.', // c991ff23
        'dbt.fromSite': 'Para o site neste servidor', // 75612451
        'dbt.fromComputer': 'Do seu computador', // ffce0d7d
        'dbt.tunnelIntro': 'O banco de dados aceita conexões somente deste servidor, por isso uma ferramenta de computador (pgAdmin, DBeaver, HeidiSQL) se conecta por um túnel SSH. Preencha a parte SSH da conexão e depois a parte do banco de dados:', // 51b6c136
        'dbt.sshHost': 'Host SSH', // 7e873f33
        'dbt.sshPort': 'Porta SSH', // 9ffa7382
        'dbt.sshUser': 'Usuário SSH', // cc0d7b28
        'dbt.sshUserValue': 'root ou a sua própria conta de administrador (sua chave SSH ou senha)', // 42595409
        'dbt.tunnelToolsMaria': 'DBeaver: a aba SSH da conexão. HeidiSQL: tipo de rede “MariaDB or MySQL (SSH tunnel)”. O usuário e a senha do banco de dados são os indicados acima.', // 8948fdb1
        'dbt.tunnelToolsPg': 'pgAdmin: a aba SSH Tunnel do servidor. DBeaver: a aba SSH da conexão. O usuário e a senha do banco de dados são os indicados acima.', // 0f96efd6
        'dbt.noRemoteUseTool': 'Ainda não é possível conectar-se do seu computador: o banco de dados aceita conexões somente deste servidor. Abra {tool} no painel (Ferramentas de banco de dados, abaixo) e entre com o usuário e a senha acima.', // 9cebf6e0
        'dbt.noRemoteAskTool': 'Ainda não é possível conectar-se do seu computador: o banco de dados aceita conexões somente deste servidor. No navegador, ele é gerenciado com o CelikDBManager, quando seu provedor o tiver ativado.', // b3ca8c34
        'dbt.noRemoteOpenTool': 'Ainda não é possível conectar-se do seu computador: o banco de dados aceita conexões somente deste servidor. No navegador, ele é gerenciado com o CelikDBManager: clique em “Abrir” neste banco de dados.', // 12ddb3bd
        'dbt.noRemote': 'Ainda não é possível conectar-se do seu computador: o banco de dados aceita conexões somente deste servidor.', // 8978d866
        'dbt.importChooseFirst': 'Escolha um arquivo primeiro.', // a4886486
        'dbu.fullName': 'Nome completo:', // 9264a6ad
    },
    dbLimitsWords: {
        'pnow.database_limits_unapplied.title': 'Os limites de banco de dados não chegaram a {value} usuários de banco de dados: {domain}', // b6c712d3
        'pnow.database_limits_unapplied.title_record': 'Não foi possível ler a lista de usuários de banco de dados a que os limites de banco de dados não chegaram', // 15eee6ed
        'pnow.database_limits_unapplied.agent': 'O agente do CelikPanel não respondeu, por isso nada foi enviado e estes usuários mantêm os limites que tinham. O administrador verifica o agente (sudo systemctl status celikpanel-agent) e clica em “Aplicar novamente”; a rodada de hora em hora também tenta novamente.', // e6f82764
        'pnow.database_limits_unapplied.prerequisite': 'O servidor de banco de dados deles não está em execução, por isso nada foi alterado e eles mantêm os limites que tinham. O proprietário do servidor o inicia no servidor (por exemplo, sudo systemctl start postgresql ou mariadb) e clica em “Aplicar novamente”; a rodada de hora em hora também tenta novamente.', // d29fe763
        'pnow.database_limits_unapplied.connection': 'O servidor de banco de dados deles está em execução, mas recusou a conexão, por isso nada foi alterado. O administrador verifica o servidor de banco de dados e clica em “Aplicar novamente”; a rodada de hora em hora também tenta novamente.', // 1fa11725
        'pnow.database_limits_unapplied.refused': 'O agente do CelikPanel não alterou estes usuários porque eles não são usuários comuns de banco de dados de sites; nada foi alterado. O administrador do servidor decide sobre estas contas; “Aplicar novamente” tenta mais uma vez.', // 47315203
        'pnow.database_limits_unapplied.failed': 'O servidor de banco de dados recusou um limite para estes usuários; um limite recusado não foi gravado. Elimine a causa e clique em “Aplicar novamente”; a rodada de hora em hora também tenta novamente.', // 22dabc3c
        'pnow.database_limits_unapplied.unknown': 'Não se sabe se estes usuários têm os limites do plano. Clique em “Aplicar novamente”: isso primeiro lê cada usuário e só grava outra vez um limite que não está como o plano define; esta linha permanece até que os valores sejam lidos de volta.', // 6b791af9
        'pnow.database_limits_unapplied.why': 'Motivo: {reason}. O detalhe está no log do painel.', // b1c8f35b
        'pnow.database_limits_unapplied.reason.agent_unreachable': 'o agente não respondeu', // f0762d4a
        'pnow.database_limits_unapplied.reason.server_not_running': 'o servidor de banco de dados não está em execução', // ca06ef96
        'pnow.database_limits_unapplied.reason.connection_refused': 'o servidor de banco de dados recusou a conexão (entrada recusada, conexões demais ou ainda iniciando)', // 810165f4
        'pnow.database_limits_unapplied.reason.refused_privileged': 'o usuário tem permissões de administrador no servidor de banco de dados', // d08360ab
        'pnow.database_limits_unapplied.reason.refused_member': 'o usuário é membro de outra função (role) do PostgreSQL', // 0e05007f
        'pnow.database_limits_unapplied.reason.refused_not_recorded': 'o usuário não é um dos usuários de banco de dados de sites do CelikPanel nesse servidor', // 70f3c73f
        'pnow.database_limits_unapplied.reason.refused_absent': 'o usuário não está no servidor de banco de dados', // 14eee73f
        'pnow.database_limits_unapplied.reason.engine_refused': 'o servidor de banco de dados recusou uma instrução', // 2e81ec4c
        'pnow.database_limits_unapplied.reason.result_unknown': 'a resposta se perdeu', // 9c5046c6
        'pnow.database_limits_unapplied.reason.not_known_yet': 'o painel reiniciou antes de chegar a estes usuários', // ca837b7a
        'pnow.database_limits_unapplied.reason.server_record_unreadable': 'não foi possível ler o registro do servidor de banco de dados', // 9b704f4b
        'pnow.database_limits_unapplied.reason.record_unreadable': 'não foi possível ler a lista destes usuários no painel; “Aplicar novamente” a reconstrói a partir de todos os usuários de banco de dados', // 7bd77b73
        'pnow.database_limits_unapplied.action': 'Aplicar novamente', // 7cb21272
        'pnow.database_limits_unapplied.step': 'Definindo os limites dos usuários de banco de dados', // a63dfcc3
        'pnow.database_limits_unapplied.done': 'Os usuários de banco de dados listados já têm os seus limites.', // 7a66bc13
        'pnow.database_limits_unapplied.still': '{n} usuários de banco de dados ainda não têm os seus limites; a linha informa o motivo.', // ec9affd6
        'pnow.database_limits_unapplied.notKnownYet': 'O painel não executa mais o “Aplicar novamente” que esta janela acompanhava (ele foi reiniciado), por isso ainda não se sabe se os usuários têm os seus limites. Clique em “Aplicar novamente”.', // 5e139f8b
        'plans.dbLimits.title': 'Salvando o plano', // 3a08b04e
        'plans.dbLimits.step': 'Aplicando os limites aos usuários de banco de dados…', // 2a1beddd
        'plans.dbLimits.confirmFirst': 'Nada foi salvo ainda: primeiro confirme o que a alteração faz.', // e519b9bb
        'plans.dbLimits.lost': 'A resposta se perdeu, por isso não se sabe se o plano foi salvo; a lista é lida novamente antes que algo seja enviado outra vez.', // 39289abf
        'plans.dbLimits.saved': 'O plano está salvo, e todos os usuários de banco de dados têm os seus limites de banco de dados.', // d92541d8
        'plans.dbLimits.notApplied': 'Salvo. Os limites de banco de dados do plano não chegaram a {n} usuários de banco de dados ({users}). “Problemas atuais” mostra quais são, informa o motivo e oferece “Aplicar novamente”.', // 81cdfeee
        'plans.dbLimits.notAppliedReseller': 'Salvo. Os limites de banco de dados do plano ainda não chegaram a {n} usuários de banco de dados ({users}). O administrador do servidor cuida disso; você não precisa fazer nada.', // 6816d7f1
        'plans.dbLimits.running': 'Salvo. {n} usuários de banco de dados ainda estão recebendo os limites de banco de dados do plano; “Problemas atuais” mostra aqueles a que eles não chegarem.', // fd264e26
        'plans.dbLimits.runningReseller': 'Salvo. {n} usuários de banco de dados ainda estão recebendo os limites de banco de dados do plano; o administrador do servidor cuida daqueles a que eles não chegarem; você não precisa fazer nada.', // 2c626fa4
    },
    dbManager: {
        'dbm.title': 'CelikDBManager', // c0948860
        'dbm.hint': 'Veja e altere as tabelas deste banco de dados no navegador. A ferramenta abre com o usuário do banco de dados; você não digita nenhuma senha.', // 5f8f2617
        'dbm.idle': 'O CelikDBManager fecha após 4 horas sem uso.', // 68fb388f
        'dbm.open': 'Abrir', // ed077f3d
        'dbm.openLabel': 'Abrir {name} no CelikDBManager', // f15849ef
        'dbm.opening': 'Abrindo o CelikDBManager…', // 761794c8
        'dbm.signingIn': 'Entrando como {user}…', // 9041474b
        'dbm.signingInNoName': 'Entrando…', // 8b9d3de8
        'dbm.blocked': 'Seu navegador não abriu a janela. Clique no botão para abrir o CelikDBManager.', // 0d1209e4
        'dbm.policy': 'Seu navegador impediu que a janela abrisse o CelikDBManager. Clique no botão para abri-lo.', // 10e9e59f
        'dbm.blockedButton': 'Abrir o CelikDBManager', // ed675061
        'dbm.reload': 'Seu navegador não permitiu que esta página abrisse o CelikDBManager. Recarregue a página e clique em “Abrir” novamente.', // 52cdb7a4
        'dbm.pageFailed': 'A nova janela não mostrou a página do painel, por isso o CelikDBManager não abriu. Clique em “Abrir” novamente.', // accec1fc
        'dbm.noAnswer': 'O painel não respondeu, por isso o CelikDBManager não abriu. Verifique a conexão e clique em “Abrir” novamente.', // 4f338b1c
        'dbm.badAnswer': 'A resposta do painel não indicou o endereço próprio do CelikDBManager, por isso nada foi aberto. Clique em “Abrir” novamente; se isso se repetir, avise o administrador.', // a808bfb7
        'dbm.tooMany': 'Houve cliques demais em “Abrir” em pouco tempo. Espere um minuto e clique em “Abrir” novamente.', // 5299a55d
        'dbm.hostInvalid': 'O CelikDBManager só abre quando o painel é aberto pelo próprio nome. Abra o painel pelo nome dele e clique em “Abrir” novamente.', // c77a967a
        'dbm.refused': 'O painel não abriu o CelikDBManager. Entre no painel novamente e clique em “Abrir” outra vez.', // b806c255
        'dbm.reading': 'Lendo o estado do CelikDBManager…', // d0b092e7
        'dbm.unread': 'Não foi possível ler o estado do CelikDBManager. Nada foi alterado.', // 0adf5d3b
        'dbm.checkAgain': 'Verificar novamente', // fb7099ad
        'dbm.waitOver': 'Ainda não está pronto. Clique em “Verificar novamente” para ler o estado mais uma vez.', // ae16ab1a
        'dbm.fix.setNewPassword': 'Definir nova senha', // 887a560b
        'dbm.fix.components': 'Abrir Componentes', // 6e8e28b3
        'dbm.fix.engine': 'Abrir a página do {engine}', // 9e349a90
        'dbm.offer.button': 'Ativar o CelikDBManager', // 0c80e0b9
        'dbm.offer.waiting': 'O painel está abrindo a porta do CelikDBManager. Você não precisa fazer nada; “Abrir” funciona assim que ela estiver pronta.', // d2ecf662
        'dbm.offer.ready': 'O CelikDBManager está ativado. Você já pode clicar em “Abrir”.', // fd120d0d
        'dbm.offer.readyElsewhere': 'O CelikDBManager está ativado. Você pode clicar em “Abrir” ao lado de cada banco de dados, nesta lista ou na seção “Bancos de dados” da assinatura.', // cf88713b
        'dbm.entry.version': 'Versão {version}', // a1874512
        'dbm.fw.letIn': 'Permitir a porta 1925', // a3ed0312
        'dbm.fw.letInFailed': 'O firewall do CelikPanel não permitiu a porta 1925. Nada mais foi alterado. A página Firewall informa o motivo.', // d425378f
        'dbm.fw.noAnswer': 'O painel não respondeu, por isso não se sabe se a porta 1925 foi permitida. O estado está sendo lido novamente agora.', // 9f941e9d
        'dbm.fw.firewallPage': 'Ir para a página Firewall', // 906efe31
        'dbm.op.title': 'Ativando o CelikDBManager', // 33cd1e14
        'dbm.op.failedTitle': 'Não foi possível ativar o CelikDBManager', // bc2ec47d
        'dbm.op.status': 'O painel está ativando o CelikDBManager neste servidor…', // f4872e89
        'dbm.op.recovering': 'Verificando se a solicitação para ativar o CelikDBManager chegou ao servidor…', // 9b2c5f2a
        'dbm.op.failedChecking': 'O CelikDBManager não foi ativado. Verificando o estado dele no servidor.', // 55d64bf4
        'dbm.op.failed': 'Não foi possível ativar o CelikDBManager no servidor.', // 5dc69ae5
        'dbm.op.hint': 'A ativação continua no servidor mesmo que você feche ou recarregue esta página. Quando você voltar, esta página a encontra e mostra o andamento; ela nunca é iniciada pela segunda vez. As outras alterações no painel esperam até que se saiba o resultado.', // bdaa611c
        'dbm.op.failedHint': 'O erro está registrado. O painel verifica o que mudou antes de permitir outra alteração. Ele não tenta ativar a ferramenta novamente por si só.', // 25cfc305
        'dbm.op.failedConnectionHint': 'O CelikDBManager não foi ativado, e não é possível verificar o estado dele agora. Verifique a conexão com o painel; o painel repete a verificação, não a ativação.', // 1daa2953
        'dbm.op.uncertainHint': 'O estado mais recente ainda não foi confirmado. O painel está verificando a mesma solicitação; não clique em “Ativar” novamente.', // 02677c4a
        'dbm.op.verifyingHint': 'O trabalho no servidor terminou. O painel está lendo o estado da ferramenta antes de permitir outra alteração.', // a0a5b1d8
        'dbm.op.reloadHelp': 'Ao recarregar, a página encontra a mesma operação; ela não ativa a ferramenta pela segunda vez.', // f44aa6d8
        'dbm.op.done': 'O CelikDBManager está ativado.', // 35288f44
        'dbm.op.dismiss': 'Fechar esta mensagem', // 7a8bead4
    },
    dbManagerPassword: {
        'dbmpw.offer': 'Digitar a senha atual', // 3e2b5dfb
        'dbmpw.second': 'Não a sabe? Defina uma nova senha. Os sites e programas que usam a senha antiga deixam de se conectar até que você lhes dê a nova.', // 9f6a2876
        'dbmpw.title': 'Digitar a senha atual', // 3e2b5dfb
        'dbmpw.intro': 'Digite a senha atual do usuário do banco de dados {user}. O painel a verifica com o banco de dados e só a guarda se o banco de dados a aceitar. Nada muda no servidor de banco de dados.', // 55d90c25
        'dbmpw.field': 'Senha atual', // 72ed2bd7
        'dbmpw.check': 'Verificar e guardar', // f52a1296
        'dbmpw.cancel': 'Cancelar', // 19766ed6
        'dbmpw.close': 'Fechar', // 7d9eb7ac
        'dbmpw.typeFirst': 'Digite a senha para verificá-la.', // fe7b41d4
        'dbmpw.stepCheck': 'Verificando a senha com o banco de dados', // 04aa9431
        'dbmpw.stepKeep': 'Guardando a senha no painel', // 6b68ee61
        'dbmpw.kept': 'O banco de dados aceitou a senha, e o painel a guarda. “Abrir” já funciona.', // 78a29f3a
        'dbmpw.unknown': 'O painel não respondeu, por isso não se sabe se a senha foi guardada. Feche esta janela; a linha do banco de dados mostra se “Abrir” já funciona.', // 7f17c537
        'dbmpw.refused': 'O painel não aceitou esta solicitação, por isso nada foi guardado. Feche esta janela; a linha do banco de dados informa o que fazer.', // 87f8fce0
    },
    dbRemote: {
        'dbr.title': 'Conexões externas', // a8f063eb
        'dbr.summary.off': 'desativadas', // b4dc66dd
        'dbr.summary.count': '{n} endereços', // 1dad35f3
        'dbr.summary.one': '1 endereço', // 7ea8eefb
        'dbr.intro': 'Conecte-se com pgAdmin, DBeaver ou HeidiSQL do seu próprio computador. Somente os endereços que você listar aqui podem se conectar, e somente com uma conexão criptografada.', // c03cc59b
        'dbr.reading': 'Lendo as conexões externas…', // 96837e44
        'dbr.unread': 'Não foi possível ler as conexões externas agora. Nada foi alterado.', // afa8e902
        'dbr.unread.noAnswer': 'O servidor não respondeu.', // e2f27d5c
        'dbr.unread.noAnswer.next': 'Ninguém precisa agir: o CelikPanel tenta novamente por si só a cada 30 segundos. Você também pode clicar em “Tentar novamente”.', // 3ef4ad65
        'dbr.unread.notFound': 'Este banco de dados não foi encontrado para a sua conta.', // a96c4026
        'dbr.unread.notFound.next': 'Você: recarregue a página. Se o banco de dados ainda estiver na lista e isto persistir, quem deve agir é o seu provedor: peça que ele verifique a qual assinatura o banco de dados pertence.', // 9c210f43
        'dbr.unread.notFound.next.admin': 'Você: recarregue a página. Se isto persistir, o registro do banco de dados está incompleto; o log do painel o identifica pelo número (sudo journalctl -u celikpanel-panel | grep "database-remote").', // 7a495bc0
        'dbr.unread.error': 'O servidor respondeu com um erro: {reason}', // 8d06f640
        'dbr.unread.error.next': 'O CelikPanel tenta novamente por si só a cada 30 segundos. Se isto persistir, quem deve agir é o seu provedor: peça que ele verifique.', // bc2ea58c
        'dbr.unread.error.next.admin': 'O CelikPanel tenta novamente por si só a cada 30 segundos. Se isto persistir, quem deve agir é você: o log do painel indica o número deste banco de dados e a etapa que falhou (sudo journalctl -u celikpanel-panel | grep "database remote view").', // 9a68edb1
        'dbr.unread.earlier': 'A lista abaixo é a última que foi lida; ela pode estar desatualizada.', // 242255f3
        'dbr.retry': 'Tentar novamente', // d8b8392e
        'dbr.off.admin': 'As conexões externas estão desativadas neste servidor. Você as ativa em Segurança › Aberto para fora; depois disso, cada cliente cujo plano inclui “Acesso remoto aos bancos de dados” pode listar os próprios endereços.', // 40759827
        'dbr.openSwitch': 'Abrir a configuração em Segurança', // 54dae854
        'dbr.off.other': 'As conexões externas estão desativadas neste servidor. Fale com seu provedor se precisar delas.', // b523e66b
        'dbr.notInPlan': 'Seu plano não inclui conexões externas. Peça {grantor} que adicione “Acesso remoto aos bancos de dados” ao seu plano.', // b1d85a21
        'dbr.remoteServer': 'Este banco de dados está em outro servidor; o CelikPanel abre somente os bancos de dados deste servidor.', // 9c5e6338
        'dbr.subscriptionInactive': 'Esta assinatura não está ativa, por isso nenhum endereço pode ser listado agora.', // 6970475c
        'dbr.problem.RESTART_NEEDED.admin': '{engine} precisa reiniciar uma vez para aceitar conexões externas. Reinicie-o em Componentes; os sites ficam sem banco de dados por alguns segundos.', // 009025a8
        'dbr.problem.RESTART_NEEDED.other': 'Aguardando que seu provedor reinicie {engine}. Você não precisa fazer nada; o endereço funciona depois disso.', // 3d0ce0c7
        'dbr.problem.OWNER_LISTEN.admin': 'O endereço de rede de {engine} foi definido manualmente no servidor ({detail}), por isso o CelikPanel não mexe nele e não lista nenhum endereço. Remova essa configuração para que o CelikPanel gerencie as conexões externas.', // a8aede9d
        'dbr.problem.OWNER_LISTEN.other': 'As conexões externas não estão disponíveis para este banco de dados no momento. Seu provedor pode configurá-las para você.', // d2b4e10c
        'dbr.problem.OWNER_HBA.admin': 'O PostgreSQL já aceita conexões de rede por uma linha própria: {detail}. Até que essa linha seja removida ou restringida, o CelikPanel não abre nada, para que nenhum cliente possa se conectar sem criptografia por ela.', // a10a5dc2
        'dbr.problem.OWNER_HBA.other': 'As conexões externas não estão disponíveis para este banco de dados no momento. Seu provedor pode configurá-las para você.', // d2b4e10c
        'dbr.problem.OWNER_FILE.admin': 'Um arquivo do CelikPanel foi alterado manualmente ({detail}); o CelikPanel o deixa como está. Restabeleça-o ou remova-o e clique em “Aplicar novamente”.', // 980ba904
        'dbr.problem.NFT_MISSING.admin': 'O firewall (nftables) não está instalado, por isso a porta do banco de dados não pode ser limitada aos endereços listados. Primeiro, instale o firewall em Componentes.', // 8a1f028d
        'dbr.problem.FIREWALL_UNCHANGED.admin': 'Não foi possível gravar o filtro de endereços da porta do banco de dados: {detail}.', // 5a6452a5
        'dbr.problem.TLS_MISSING.admin': 'Não foi possível ativar as conexões criptografadas: {detail}. Sem elas, ninguém pode se conectar de fora.', // 070aa43c
        'dbr.problem.ALTER_SYSTEM_OFF.admin': 'O PostgreSQL recusa ALTER SYSTEM neste servidor (allow_alter_system = off), por isso o CelikPanel não pode definir o endereço de rede dele.', // 8d5e7c3e
        'dbr.problem.NO_SLOWDOWN.admin': 'As conexões esperam até que as tentativas com senha errada sejam retardadas: {detail}.', // 0a267067
        'dbr.problem.NO_SLOWDOWN.other': 'Aguardando que seu provedor ative a proteção contra tentativas de adivinhar senhas. Você não precisa fazer nada; seus endereços são mantidos e funcionam depois disso.', // fe076903
        'dbr.problem.ENGINE_DOWN.admin': '{engine} não responde: {detail}. Inicie-o em Componentes; os endereços são aplicados quando ele estiver em execução.', // 9e675f94
        'dbr.problem.ENGINE_DOWN.other': '{engine} não responde no momento. O problema foi mostrado ao seu provedor.', // c654d054
        'dbr.problem.FAILED.admin': 'Uma etapa não foi concluída: {detail}.', // b0627e6b
        'dbr.problem.other': 'Algo no servidor requer a atenção do seu provedor. Seus endereços são mantidos.', // 01844671
        'dbr.components': 'Abrir Componentes', // 6e8e28b3
        'dbr.applyAgain': 'Aplicar novamente', // 7cb21272
        'dbr.applyAgainTitle': 'Aplicando novamente as conexões externas', // 491c8dc3
        'dbr.address': 'Endereço', // 56ef8f20
        'dbr.user': 'Usuário', // b512d97e
        'dbr.status.active': 'Permitido', // 1bb201d1
        'dbr.status.waiting': 'Sendo aplicado', // beda38e4
        'dbr.status.refused': 'Não aplicado', // 3de0546b
        'dbr.status.not_offered': 'Desativado neste servidor', // fe918dc3
        'dbr.status.not_in_plan': 'Não incluído no seu plano', // ef356d5a
        'dbr.status.no_access': 'O usuário não tem acesso a este banco de dados', // 43eb11b7
        'dbr.status.other': 'Não aplicado', // 3de0546b
        'dbr.remove': 'Remover {address}', // bc3c530e
        'dbr.removeConfirm': 'Parar as conexões com {database} a partir de {address}? Os programas conectados a partir dali perdem a conexão.', // 979ff356
        'dbr.removeTitle': 'Removendo {address}', // 6b96050a
        'dbr.removed': '{address} não pode mais se conectar a {database}.', // 701e1375
        'dbr.empty': 'Nenhum endereço está listado: ninguém pode se conectar de fora.', // 7f6f4f30
        'dbr.addHeading': 'Permitir um endereço', // 76deba0c
        'dbr.addressPlaceholder': '203.0.113.7', // fec52565
        'dbr.addressHint': 'O endereço IP público do seu computador ou escritório, ou uma faixa pequena, como 203.0.113.0/24. No máximo {n} endereços por usuário.', // f0437d9f
        'dbr.useMine': 'Usar meu endereço atual ({address})', // 59ae1951
        'dbr.add': 'Permitir', // e213c161
        'dbr.addTitle': 'Permitindo {address}', // a4059b46
        'dbr.added': '{address} já pode se conectar a {database}.', // 263c8375
        'dbr.addedWaiting': '{address} está na lista. Ele funciona assim que o servidor estiver pronto; o aviso acima informa o que ainda falta.', // cc197392
        'dbr.noUsers': 'Este banco de dados ainda não tem usuário; crie um primeiro.', // 651f0daa
        'dbr.addFailed': 'O endereço não foi adicionado.', // 042eadae
        'dbr.removeFailed': 'O endereço não foi removido.', // cc7d57b7
        'dbr.turnOnFailed': 'As conexões externas não foram ativadas.', // f64a09f0
        'dbr.settings': 'Configurações para o seu programa', // f9bb5828
        'dbr.host': 'Host', // 4a823118
        'dbr.port': 'Porta', // 72e9a59f
        'dbr.database': 'Banco de dados', // fa7fe671
        'dbr.userName': 'Usuário', // b512d97e
        'dbr.password': 'Senha', // e7cf3ef4
        'dbr.passwordValue': 'a senha deste usuário do banco de dados', // 9eddabb0
        'dbr.sslMode': 'Modo SSL', // ae0ab8a5
        'dbr.sslRequire': 'require', // c4d0cf24
        'dbr.tool.pgadmin': 'pgAdmin: Register → Server; Connection: host, porta, banco de dados, usuário; Parameters: SSL mode = require.', // 9808f8df
        'dbr.tool.dbeaver': 'DBeaver: Nova conexão; Main: host, porta, banco de dados, usuário; SSL: Use SSL, modo require (não são necessários arquivos de certificado).', // 4d4b051b
        'dbr.tool.heidisql': 'HeidiSQL: tipo de rede MariaDB or MySQL (TCP/IP); host, usuário, porta; Advanced: Use SSL marcado, campos de certificado vazios.', // aee37c3b
        'dbr.until': 'até {until}', // e34e9ffc
        'dbr.noEnd': 'sem data de término', // 4cde242d
        'dbr.duration.1d': 'Por 1 dia', // 1a0558fa
        'dbr.duration.7d': 'Por 7 dias', // 8098d29f
        'dbr.duration.permanent': 'Sem data de término', // 6c43e839
        'dbr.durationLabel': 'Duração', // 8ddab050
        'dbr.durationHint': 'Quando o tempo escolhido termina, o endereço é removido por si só; você pode prorrogá-lo antes disso.', // 5d00396c
        'dbr.extend': 'Alterar término…', // 1830d2c2
        'dbr.extendLabel': 'Novo término para {address}', // 58f9643d
        'dbr.extendTitle': 'Alterando por quanto tempo {address} é permitido', // a8a79704
        'dbr.extended': '{address} é permitido até {until}.', // 1cca161d
        'dbr.extendedPermanent': '{address} é permitido sem data de término.', // 86b99c13
        'dbr.extendFailed': 'O término não foi alterado.', // 74d4fae1
        'dbr.extendApply': 'Aplicar', // 31e392d1
        'dbr.extendDiscard': 'Descartar', // eb1a70e3
        'dbr.status.expired': 'Terminou; sendo removido', // 7ba613c3
        'dbr.closePending.admin': 'Este servidor ainda não terminou de iniciar, por isso {engine} ainda não recebeu a última alteração. Os endereços removidos já estão bloqueados no firewall; o acesso deles ao banco de dados é removido assim que o servidor estiver pronto. Se isto demorar, execute `systemctl is-system-running` e `systemctl list-jobs` no servidor para ver o que o impede de terminar.', // 78aec61e
        'dbr.closePending.other': 'Os endereços removidos já estão bloqueados. O restante termina por si só quando o servidor estiver pronto; você não precisa fazer nada.', // 04ae2943
        'dbr.problem.NAME_RESOLVE.admin': 'As conexões esperam: o MariaDB resolve o nome do host de cada cliente, por isso uma senha errada é registrada no log com um nome e o Fail2ban não consegue bloquear esse endereço. Deixe o CelikPanel desativar a resolução de nomes de host; isso passa a valer quando o MariaDB reiniciar.', // 255fd0ab
        'dbr.problem.NAME_RESOLVE.other': 'Aguardando que seu provedor conclua a proteção contra tentativas de adivinhar senhas. Você não precisa fazer nada; seus endereços são mantidos e funcionam depois disso.', // 15b3e4f7
        'dbr.problem.OWNER_NAME_RESOLVE.admin': 'As conexões esperam: {detail}. Remova essa configuração (ou ative você mesmo o skip-name-resolve) e reinicie o MariaDB.', // 4ad3d8d8
        'dbr.problem.OWNER_NAME_RESOLVE.other': 'Aguardando que seu provedor conclua a proteção contra tentativas de adivinhar senhas. Você não precisa fazer nada; seus endereços são mantidos.', // d473b635
        'dbr.problem.NAME_ACCOUNTS.admin': 'As conexões esperam: ainda não é possível desativar a resolução de nomes de host, porque estas contas do MariaDB indicam um host em vez de um endereço e deixariam de funcionar: {detail}. Mude-as para um endereço ou remova-as e clique em “Aplicar novamente”.', // 140c9cbb
        'dbr.problem.NAME_ACCOUNTS.other': 'Aguardando que seu provedor conclua a proteção contra tentativas de adivinhar senhas. Você não precisa fazer nada; seus endereços são mantidos.', // d473b635
        'dbr.nameLookupOff': 'Desativar a resolução de nomes de host', // 336bc837
        'dbr.nameLookupTitle': 'Desativando a resolução de nomes de host do MariaDB', // 5b043997
        'dbr.nameLookupConfirm': 'Desativar a resolução de nomes de host no MariaDB? O MariaDB passa então a reconhecer cada conexão pelo endereço. Os programas deste servidor que se conectam por “localhost” continuam funcionando; um programa que se conecta por 127.0.0.1 ou por um nome de host precisa de uma conta para esse endereço. Isso passa a valer quando você reiniciar o MariaDB em Componentes e é desfeito quando as conexões externas forem desativadas neste servidor.', // 6ba6045c
        'opstep.dbRemote.check': 'Verificando o endereço e o seu plano', // c95a4df4
        'opstep.dbRemote.save': 'Salvando o endereço', // 2f9abc8c
        'opstep.dbRemote.apply': 'Configurando o servidor de banco de dados', // 88f97f10
        'opstep.dbRemote.firewall': 'Atualizando o firewall', // e1490134
    },
    dbServer: {
        'dbsv.title': 'Aberto para fora', // 9b0691ad
        'dbsv.intro': 'O que pode se conectar a este servidor pela internet, além dos sites e do e-mail.', // e03d34a8
        'dbsv.switch': 'Os clientes podem se conectar aos bancos de dados deles de fora', // 3e95f530
        'dbsv.switchHelp': 'Um cliente cujo plano o permite lista o endereço do próprio computador; o banco de dados dele fica então acessível somente a partir desse endereço e somente por uma conexão criptografada. Ninguém pode se conectar antes que um endereço seja listado.', // bfbe749d
        'dbsv.listed': '{n} endereços estão listados agora.', // 1104e097
        'dbsv.listedOne': '1 endereço está listado agora.', // c6a37752
        'dbsv.reading': 'Lendo os serviços de banco de dados…', // ec8770f3
        'dbsv.unread': 'Não foi possível ler os serviços de banco de dados deste servidor agora. Nada foi alterado.', // 7e20da09
        'dbsv.retry': 'Tentar novamente', // d8b8392e
        'dbsv.engines': 'Estado por serviço', // 1ed7dc98
        'dbsv.noEngines': 'Ainda não há nenhum serviço de banco de dados instalado neste servidor.', // 9086d570
        'dbsv.ready': 'Pronto', // 5fa7aac5
        'dbsv.notReady': 'Não está pronto', // 330010f4
        'dbsv.unknown': 'Não se sabe no momento', // 2f19e7ba
        'dbsv.port': 'porta {port}', // 36b1e9c2
        'dbsv.encrypted': 'somente conexões criptografadas', // c4212084
        'dbsv.inForce': '{n} endereços listados funcionam aqui', // 68abe81d
        'dbsv.notReadyTitle': '{engine} não está pronto para aceitar conexões externas', // 68d4e133
        'dbsv.unknownTitle': 'Não foi possível ler o estado de {engine} agora', // e9ee1fcd
        'dbsv.unknownWhy': 'O servidor não respondeu à consulta sobre este serviço.', // ec3ec4c0
        'dbsv.unknownNext': 'Não é preciso fazer nada agora: esta página consulta novamente por si só em até meio minuto.', // 20c1e6ef
        'dbsv.note.f2bOn': 'O Fail2ban bloqueia endereços que insistem em adivinhar senhas.', // 5d1d4724
        'dbsv.note.pgF2bLater': 'O Fail2ban é configurado para o PostgreSQL com o primeiro endereço, como proteção adicional.', // 2e3352c5
        'dbsv.note.pgFail2ban': 'A proteção adicional com o Fail2ban não é usada para o PostgreSQL; as tentativas com senha errada são retardadas mesmo assim.', // fe4203f9
        'dbsv.note.pgFail2banMissing': 'Se o Fail2ban estiver instalado, os endereços que insistem em adivinhar senhas também são bloqueados.', // 685ac38a
        'dbsv.note.nameLookupOff': 'O MariaDB registra endereços no log (a resolução de nomes de host está desativada).', // 4c7353f1
        'dbsv.note.nameLookupPending': 'A resolução de nomes de host é desativada quando o MariaDB reiniciar.', // a6b4bc7a
        'dbsv.nameLookupAgreed': 'Você autorizou o CelikPanel a desativar a resolução de nomes de host do MariaDB enquanto as conexões externas estiverem ativadas.', // 18baab0c
        'dbsv.nameLookupWithdraw': 'Revogar autorização', // 164546a9
        'dbsv.nameLookupWithdrawTitle': 'Revogando a autorização para a resolução de nomes de host', // a6d4b4ff
        'dbsv.firewall.title': 'As regras do firewall do painel não estão no servidor', // 738c0eac
        'dbsv.firewall.why': 'A tabela delas foi removida no servidor, e o CelikPanel não a recolocou.', // 2008a848
        'dbsv.firewall.next': 'Ative o firewall novamente no início desta página. “Detalhes” informa por que ela não foi recolocada.', // a1cdb76c
        'dbsv.firewall.go': 'Ir para o firewall', // a147c5b6
        'dbsv.timer.title': 'Este servidor pode ficar com a inicialização incompleta após ser reiniciado', // 2a4be35d
        'dbsv.timer.why': 'O temporizador do filtro de endereços das portas de banco de dados ({file}) foi alterado no servidor fora do CelikPanel e mantém a ordem padrão do systemd: ele inicia depois da fase inicial do sistema, enquanto o serviço dele inicia antes da rede. Em servidores de nuvem, isso é um ciclo de ordenação: na próxima reinicialização, o systemd descarta uma tarefa de início, e o servidor pode ficar “iniciando” (a atualização do painel não pode ser executada nesse estado), ou as portas de banco de dados ficam sem o filtro de endereços nos primeiros 30 segundos.', // f78befef
        'dbsv.timer.next': 'No servidor, adicione estas três linhas em [Unit] nesse arquivo: DefaultDependencies=no, Conflicts=shutdown.target e Before=shutdown.target, para que ele desative as dependências padrão e não tenha nenhuma linha After= (incluindo os arquivos complementares dele); depois, execute sudo systemctl daemon-reload.', // 864a668b
        'dbsv.timer.then': 'O CelikPanel deixa o seu arquivo como está. Este aviso desaparece por si só em até um minuto após a alteração; a próxima reinicialização então termina normalmente.', // 6775f57f
        'dbsv.timer.uncorrected.title': 'Este servidor pode ficar com a inicialização incompleta após ser reiniciado', // 2a4be35d
        'dbsv.timer.uncorrected.why': 'O CelikPanel não conseguiu corrigir por si só o próprio arquivo do temporizador do filtro de endereços das portas de banco de dados ({file}): não foi possível gravar o texto corrigido, ou o texto anterior ainda está lá uma hora depois de o agente o encontrar. Esse temporizador inicia depois da fase inicial do sistema, enquanto o serviço dele inicia antes da rede; em servidores de nuvem, isso é um ciclo de ordenação que pode deixar o servidor “iniciando” após a próxima reinicialização (a atualização do painel não pode ser executada nesse estado).', // 9f07a2fb
        'dbsv.timer.uncorrected.next': 'No servidor, leia o motivo no log do agente (sudo journalctl -u celikpanel-agent | grep \'database remote access\'), por exemplo um disco cheio, e elimine essa causa. Ou adicione estas três linhas em [Unit] nesse arquivo: DefaultDependencies=no, Conflicts=shutdown.target e Before=shutdown.target; depois, execute sudo systemctl daemon-reload.', // 15d65f4d
        'dbsv.timer.uncorrected.then': 'O CelikPanel tenta novamente por si só a cada dez minutos. Este aviso desaparece em até um minuto depois que o arquivo estiver certo.', // 993fc447
        'dbsv.timer.unreadable.title': 'Não é possível ler o temporizador do filtro', // 173eb16d
        'dbsv.timer.unreadable.why': 'O agente não conseguiu ler o arquivo do temporizador do filtro de endereços das portas de banco de dados ou um dos arquivos complementares dele ({file}), por isso não se sabe se ele fecha um ciclo de ordenação na inicialização: em servidores de nuvem, o servidor poderia ficar “iniciando” após a próxima reinicialização (a atualização do painel não pode ser executada nesse estado).', // 7554c031
        'dbsv.timer.unreadable.next': 'No servidor, leia no log do agente qual é o arquivo e o motivo (sudo journalctl -u celikpanel-agent | grep \'database remote access\') e torne esse arquivo legível novamente.', // 4a8c12c3
        'dbsv.timer.unreadable.then': 'O agente o lê novamente por si só a cada minuto. Este aviso desaparece em até um minuto depois que o arquivo estiver legível.', // 7a311080
        'dbsv.onTitle': 'Ativar as conexões externas?', // 09801085
        'dbsv.onMessage': 'Nada é aberto ainda: um banco de dados só fica acessível depois que um endereço é listado para ele, e somente a partir desse endereço.', // 4a7bf708
        'dbsv.onKept': 'Cada banco de dados continua fechado até que o cliente dele liste um endereço.', // 256b2544
        'dbsv.offTitle': 'Desativar as conexões externas?', // a123338e
        'dbsv.offMessage': 'Os serviços de banco de dados deixam de escutar conexões externas na próxima vez que reiniciarem; até lá, as portas deles ficam fechadas.', // 3a47da2f
        'dbsv.offLost': 'Todos os endereços listados pelos clientes deixam de funcionar agora ({n} endereços).', // 21e0fb53
        'dbsv.offLostOne': 'O 1 endereço listado por um cliente deixa de funcionar agora.', // 0ebb93b6
        'dbsv.offLostNone': 'Os clientes não podem mais listar endereços.', // fa51e18a
        'dbsv.offLostPrograms': 'Os programas conectados a partir desses endereços perdem a conexão.', // 42e7bc4d
        'dbsv.offKept': 'Os endereços são mantidos; eles voltam a funcionar quando você ativar isto novamente.', // baef2c2e
        'dbsv.offKeptSites': 'Os sites e os programas deste servidor continuam acessando os bancos de dados deles.', // 784ecb32
        'dbsv.save': 'Salvar', // 1509f561
        'dbsv.progressOn': 'Ativando as conexões externas', // b4d472a1
        'dbsv.progressOff': 'Desativando as conexões externas', // 6f6de4e1
        'dbsv.saved': 'Salvo.', // fca046cc
        'dbsv.unchanged': 'Nada mudou: já estava assim.', // eaf8d2de
        'dbsv.unconfirmed': 'A configuração foi salva, mas o servidor ainda não confirmou a alteração. O CelikPanel tenta novamente em alguns minutos; esta página mostra o resultado por si só.', // 552df438
        'dbsv.starting': 'O painel ainda está iniciando, por isso nada foi alterado. Clique em “Salvar” novamente em alguns segundos.', // 8c8b9bc5
        'dbsv.act.components': 'Abrir Componentes', // 6e8e28b3
        'dbsv.act.apply': 'Aplicar novamente', // 7cb21272
        'dbsv.act.applyTitle': 'Aplicando novamente as conexões externas', // 491c8dc3
        'dbsv.nameLookup.off': 'Desativar a resolução de nomes de host', // 336bc837
        'dbsv.nameLookup.title': 'Desativando a resolução de nomes de host do MariaDB', // 5b043997
        'dbsv.nameLookup.confirm': 'Desativar a resolução de nomes de host no MariaDB? O MariaDB passa então a reconhecer cada conexão pelo endereço. Os programas deste servidor que se conectam por “localhost” continuam funcionando; um programa que se conecta por 127.0.0.1 ou por um nome de host precisa de uma conta para esse endereço. Isso passa a valer quando você reiniciar o MariaDB em Componentes e é desfeito quando as conexões externas forem desativadas neste servidor.', // 6ba6045c
        'opstep.dbRemoteServer.save': 'Salvando a configuração', // 0f8b6ab8
        'opstep.dbRemoteServer.apply': 'Configurando os serviços de banco de dados', // 5e931a79
        'opstep.dbRemoteServer.firewall': 'Atualizando o firewall', // e1490134
        'dbsv.problem.NFT_MISSING.why': 'O firewall (nftables) não está instalado, por isso a porta do banco de dados não pode ser limitada aos endereços listados.', // 2e16c3b0
        'dbsv.problem.NFT_MISSING.next': 'Instale o firewall em Componentes. Esta linha se atualiza por si só quando ele estiver instalado.', // 33a71853
        'dbsv.problem.ENGINE_DOWN.why': '{engine} não responde.', // c4ab5c0c
        'dbsv.problem.ENGINE_DOWN.next': 'Inicie {engine} em Componentes. Os endereços são aplicados assim que ele estiver em execução.', // 120565b2
        'dbsv.problem.OWNER_LISTEN.why': 'O endereço de rede de {engine} foi definido manualmente no servidor, por isso o CelikPanel não mexe nele e não lista nenhum endereço.', // f5b85050
        'dbsv.problem.OWNER_LISTEN.next': 'Remova essa opção da configuração de {engine}, reinicie {engine} e clique em “Aplicar novamente”. “Detalhes” indica qual é a opção.', // bd4ce51d
        'dbsv.problem.OWNER_HBA.why': 'O PostgreSQL já aceita conexões de rede por uma linha própria, por isso o CelikPanel não abre nada até que essa linha desapareça.', // 205b93cb
        'dbsv.problem.OWNER_HBA.next': 'Remova essa linha de pg_hba.conf ou restrinja-a a 127.0.0.1/32 e clique em “Aplicar novamente”. “Detalhes” mostra a linha.', // c24e94fa
        'dbsv.problem.OWNER_FILE.why': 'Um arquivo do CelikPanel foi alterado manualmente, por isso o CelikPanel o deixa como está.', // 5ffa2fcb
        'dbsv.problem.OWNER_FILE.next': 'Restabeleça o arquivo ou remova-o e clique em “Aplicar novamente”. “Detalhes” indica qual é o arquivo.', // 70f600eb
        'dbsv.problem.RESTART_NEEDED.why': '{engine} só adota a alteração quando reinicia.', // 316a0c6f
        'dbsv.problem.RESTART_NEEDED.next': 'Reinicie {engine} em Componentes. Os sites ficam sem banco de dados por alguns segundos.', // 49829a9b
        'dbsv.problem.TLS_MISSING.why': 'Não foi possível ativar as conexões criptografadas, e sem elas ninguém pode se conectar de fora.', // 428095bc
        'dbsv.problem.TLS_MISSING.next': 'Corrija a causa mostrada em “Detalhes” e clique em “Aplicar novamente”.', // fe9da281
        'dbsv.problem.ALTER_SYSTEM_OFF.why': 'O PostgreSQL recusa alterações de configuração do CelikPanel neste servidor (allow_alter_system está desativado), por isso não é possível definir o endereço de rede dele.', // d09189e9
        'dbsv.problem.ALTER_SYSTEM_OFF.next': 'Defina allow_alter_system = on em postgresql.conf e reinicie o PostgreSQL em Componentes.', // 46f2750d
        'dbsv.problem.PASSWORD_MD5.why': 'A senha de um usuário do banco de dados está guardada em um formato antigo que não pode ser usado pela rede.', // f94ba0b8
        'dbsv.problem.PASSWORD_MD5.next': 'Defina uma nova senha para esse usuário na página Bancos de dados e clique em “Aplicar novamente”.', // f2c4ac61
        'dbsv.problem.PRIVILEGED_USER.why': 'Um usuário do banco de dados tem permissões sobre todo o serviço, e um usuário assim nunca é aberto para fora.', // dad59c3b
        'dbsv.problem.PRIVILEGED_USER.next': 'Use um usuário comum desse banco de dados para as conexões externas.', // a2173a00
        'dbsv.problem.NO_ACCESS.why': 'Um usuário do banco de dados não tem acesso ao banco de dados para o qual o endereço dele foi listado.', // 482fbb14
        'dbsv.problem.NO_ACCESS.next': 'Dê ao usuário acesso a esse banco de dados na seção “Bancos de dados” do domínio e clique em “Aplicar novamente”.', // 9a5cc2c3
        'dbsv.problem.USER_MISSING.why': 'Um usuário do banco de dados não existe mais em {engine}.', // 63259caa
        'dbsv.problem.USER_MISSING.next': 'Remova esse endereço ou crie o usuário novamente e clique em “Aplicar novamente”.', // fa7cce17
        'dbsv.problem.ACCOUNT_CONFLICT.why': 'Uma conta com o mesmo nome e endereço já existe em {engine} e não foi criada pelo CelikPanel.', // 12e49641
        'dbsv.problem.ACCOUNT_CONFLICT.next': 'Remova ou renomeie essa conta em {engine} e clique em “Aplicar novamente”. “Detalhes” indica qual é.', // cd20c140
        'dbsv.problem.NO_SLOWDOWN.why': 'As tentativas com senha errada ainda não são retardadas nem bloqueadas em {engine}; sem isso, um banco de dados aberto para fora fica exposto a tentativas de adivinhar senhas.', // 6d471640
        'dbsv.problem.NO_SLOWDOWN.next': 'Conclua a configuração indicada em “Detalhes”. Esta linha se atualiza por si só quando isso estiver feito.', // 22ec1949
        'dbsv.problem.NO_SLOWDOWN.f2bMissing.why': 'A proteção que bloqueia endereços que insistem em senhas erradas (Fail2ban) não está instalada neste servidor.', // 5a16cbba
        'dbsv.problem.NO_SLOWDOWN.f2bMissing.next': 'Instale o Fail2ban em Componentes. Quando ele estiver instalado, esta linha passa a “Pronto” por si só.', // fefb20c0
        'dbsv.problem.NO_SLOWDOWN.f2bStopped.why': 'O Fail2ban está instalado, mas não está em execução, por isso os endereços que insistem em adivinhar senhas não são bloqueados.', // 965d8bec
        'dbsv.problem.NO_SLOWDOWN.f2bStopped.next': 'Inicie o Fail2ban em Componentes. Esta linha se atualiza por si só quando ele estiver em execução.', // 65d472b4
        'dbsv.problem.FAILED.why': 'Uma etapa não foi concluída.', // cdfb68d7
        'dbsv.problem.FAILED.next': 'Corrija a causa mostrada em “Detalhes” e clique em “Aplicar novamente”.', // fe9da281
        'dbsv.problem.RECORD_UNREADABLE.why': 'Não foi possível ler o registro interno do CelikPanel sobre estas conexões no servidor.', // 1e7cfd09
        'dbsv.problem.RECORD_UNREADABLE.next': 'Clique em “Aplicar novamente”; o CelikPanel grava o registro de novo.', // 315e0893
        'dbsv.problem.FIREWALL_UNCHANGED.why': 'Não foi possível gravar o filtro de endereços da porta do banco de dados.', // 19b80c7f
        'dbsv.problem.FIREWALL_UNCHANGED.next': 'Corrija a causa mostrada em “Detalhes” e clique em “Aplicar novamente”.', // fe9da281
        'dbsv.problem.NAME_RESOLVE.why': 'O MariaDB resolve o nome do host de cada cliente, por isso uma senha errada é registrada no log com um nome e o Fail2ban não consegue bloquear esse endereço.', // f9e946d7
        'dbsv.problem.NAME_RESOLVE.next': 'Deixe o CelikPanel desativar a resolução de nomes de host. Isso passa a valer quando o MariaDB reiniciar.', // febfb6ca
        'dbsv.problem.OWNER_NAME_RESOLVE.why': 'Uma das suas configurações do MariaDB ativa a resolução de nomes de host, e o CelikPanel não altera a sua configuração.', // 413c57a1
        'dbsv.problem.OWNER_NAME_RESOLVE.next': 'Remova essa configuração (ou ative você mesmo o skip-name-resolve) e reinicie o MariaDB em Componentes. “Detalhes” indica qual é o arquivo.', // e27a1137
        'dbsv.problem.NAME_ACCOUNTS.why': 'Algumas contas do MariaDB indicam um host em vez de um endereço e deixariam de funcionar com a resolução de nomes de host desativada.', // bffc3f7a
        'dbsv.problem.NAME_ACCOUNTS.next': 'Mude essas contas para um endereço ou remova-as e clique em “Aplicar novamente”. “Detalhes” lista quais são.', // d699147f
        'dbsv.problem.PG_FAIL2BAN.why': 'A proteção adicional com o Fail2ban não pode funcionar para o PostgreSQL aqui; as tentativas com senha errada são retardadas mesmo assim.', // f318f9b3
        'dbsv.problem.PG_FAIL2BAN.next': 'Nada é necessário. Para usá-la, corrija a causa mostrada em “Detalhes”.', // 488b61ce
        'dbsv.problem.other.why': '{engine} informa algo que o CelikPanel ainda não conhece.', // 8faf8747
        'dbsv.problem.other.next': 'Leia “Detalhes”. Esta linha se atualiza por si só quando isso for corrigido.', // be0524bd
        'dbacc.title': 'A conta com que o CelikPanel se conecta a este serviço', // 40afb4c1
        'dbacc.intro': 'O CelikPanel usa esta conta para adicionar e excluir bancos de dados. Se ela for removida, nenhum banco de dados pode ser adicionado pelo painel; os bancos de dados e sites existentes continuam funcionando.', // 50793a60
        'dbacc.recorded': 'mostrar a senha dela fica registrado no log de auditoria', // 4d0a9bfb
        'dbacc.port': 'porta {port}', // 36b1e9c2
        'dbacc.unread': 'Não foi possível ler a conta do CelikPanel neste serviço agora. Nada foi alterado.', // 1e356948
        'dbacc.retry': 'Tentar novamente', // d8b8392e
        'dbacc.show': 'Mostrar senha', // 6aeaa6a5
        'dbacc.rotate': 'Nova senha…', // 9eed568f
        'dbacc.remove': 'Remover conta…', // f6c7b21a
        'dbacc.busy': 'Espere até que a conta tenha sido lida novamente.', // d24ec8a1
        'dbacc.rotateTitle': 'Definir uma nova senha para a conta do CelikPanel?', // cb609850
        'dbacc.rotateMessage': 'O CelikPanel guarda a nova senha e a usa ele mesmo; a antiga deixa de funcionar imediatamente. Se você a usou em outro programa, altere-a lá também.', // b17743c2
        'dbacc.rotateMessageOther': 'Este registro passa então a usar a conta do próprio CelikPanel, cuja nova senha o CelikPanel guarda; a senha de {account} no servidor de banco de dados não é alterada.', // 73b643c0
        'dbacc.rotateConfirm': 'Definir nova senha', // 9230aef6
        'dbacc.rotateProgress': 'Definindo uma nova senha para a conta do CelikPanel', // 5524b18f
        'dbacc.rotated': 'A conta tem uma nova senha.', // 124f4969
        'dbacc.removeTitle': 'Remover a conta do CelikPanel de {engine}?', // 81e58f83
        'dbacc.removeLostAdd': 'Adicionar e excluir bancos de dados pelo painel', // 044da76b
        'dbacc.removeLostUsers': 'Adicionar e excluir usuários de banco de dados e alterar as senhas deles pelo painel', // 0a6636dd
        'dbacc.removeKeptData': 'Bancos de dados existentes e os dados deles', // 237ebfed
        'dbacc.removeKeptSites': 'Os sites continuam usando os bancos de dados deles', // 3471371e
        'dbacc.removeKeptOwn': 'Seu próprio acesso ao servidor', // 7393bb99
        'dbacc.removeConfirm': 'Remover a conta', // c14af7dc
        'dbacc.removeProgress': 'Removendo a conta do CelikPanel', // 92124a25
        'dbacc.removed': 'A conta do CelikPanel foi removida de {engine}.', // 8c41a4f9
        'dbacc.missingTitle': 'O CelikPanel não tem conta em {engine}', // 5c403c38
        'dbacc.missingWhy': 'Adicionar bancos de dados e usuários pelo painel falha até que ele tenha uma.', // f041ad6c
        'dbacc.missingNext': 'Clique em “Abrir a conta do CelikPanel”. O CelikPanel abre uma conta para si e não mexe na sua senha de root.', // 6ba5cfb3
        'dbacc.open': 'Abrir a conta do CelikPanel', // 5610c3cb
        'dbacc.opening': 'Abrindo a conta…', // ae1d0557
        'dbacc.opened': 'O CelikPanel agora tem uma conta própria em {engine}.', // 443f0eb1
        'dbacc.passwordTitle': 'Senha do CelikPanel para {engine}', // 86ac5e8e
        'dbacc.passwordRecorded': 'Mostrar esta senha fica registrado no log de auditoria, assim como alterá-la. Ela não é mantida nesta página depois que você fecha esta janela.', // b1e03254
        'dbacc.copy': 'Copiar', // e21f935f
        'dbacc.copied': 'Copiado', // 8d525e5f
        'dbgf.title': 'Permissões de banco de dados pelo nome exato', // 4517e26c
        'dbgf.intro': 'O MariaDB lê uma permissão sobre um banco de dados cujo nome contém “_” como um padrão, por isso uma conta também podia usar outros bancos de dados com nome parecido. O CelikPanel agora grava cada permissão pelo nome exato do banco de dados e regrava as que concedeu antes.', // 81d66348
        'dbgf.counts': '{narrowed} restringidas ao próprio banco de dados · {left} deixadas como estão · {waiting} aguardando', // 9cb04da7
        'dbgf.engine.local': 'O MariaDB deste servidor', // c4a734b5
        'dbgf.engine.registered': '{name} (servidor de banco de dados cadastrado)', // 6d24d81e
        'dbgf.unverifiable': 'As permissões concedidas neste servidor não podem ser confirmadas pelo CelikPanel (desde {time}): a conta com que ele se conecta não pode ler a tabela mysql.db, por isso uma permissão não é lida de volta depois de concedida. As permissões continuam sendo concedidas pelo nome exato do banco de dados. Um novo banco de dados cujo nome não caiba dessa forma é recusado antes que algo seja gravado; um usuário que recebe acesso a um banco de dados existente com um nome assim fica com a forma de padrão que as permissões dele sempre tiveram, e essa permissão é listada abaixo. Para que cada permissão seja verificada, dê a essa conta a permissão de ler mysql.db (GRANT SELECT ON mysql.db TO a conta); nada mais é necessário.', // 7f567e6a
        'dbgf.checked': 'Última verificação: {time}.', // 4e22d78f
        'dbgf.unread': 'Não foi possível ler o que foi feito.', // 2f64bb4a
        'dbgf.retry': 'Tentar novamente', // d8b8392e
        'dbgf.state.done': 'Toda permissão que o CelikPanel concedeu aqui indica o próprio banco de dados.', // 30afd659
        'dbgf.state.running': 'As permissões estão sendo regravadas com os nomes exatos dos bancos de dados.', // 1dc1c05d
        'dbgf.state.running.then': 'Cada permissão primeiro recebe a forma exata e só depois perde a antiga, por isso nenhum site perde o acesso.', // 36c12355
        'dbgf.state.starting': 'Aguardando alguns minutos após o início do painel.', // 5dac4482
        'dbgf.state.starting.why': 'O CelikPanel espera depois de iniciar, para que uma atualização possa concluir primeiro as verificações dela.', // f02ea8c5
        'dbgf.state.update_verifying': 'Aguardando a confirmação da atualização do painel.', // f37f059d
        'dbgf.state.update_verifying.why': 'A atualização do CelikPanel ainda está concluindo as verificações ou está sendo revertida.', // 29c2f25e
        'dbgf.state.update_unknown': 'Aguardando: não foi possível ler o registro da última atualização do painel.', // 58de4413
        'dbgf.state.update_unknown.why': 'O CelikPanel lê esse registro antes de alterar permissões de banco de dados e não conseguiu lê-lo agora.', // 560740ea
        'dbgf.state.update_unknown.next': 'Se isto persistir, abra Configurações › Atualizações e veja a última atualização.', // 4d8c3b35
        'dbgf.state.server_busy': 'Aguardando que o servidor fique livre.', // 3e292873
        'dbgf.state.server_busy.why': 'Outra alteração está em andamento neste servidor: uma operação do painel, uma atualização de pacotes ou o agente.', // ac66991e
        'dbgf.state.agent_version': 'Aguardando o término da atualização do painel.', // 6e2b36f7
        'dbgf.state.agent_version.why': 'O painel e o agente dele ainda não estão na mesma versão.', // e3245cd1
        'dbgf.state.records_unread': 'Desconhecido nesta rodada: o CelikPanel não conseguiu ler os próprios registros.', // 5c7ebe97
        'dbgf.state.records_unread.why': 'Qual usuário tem qual banco de dados é lido nos registros do CelikPanel antes que qualquer permissão seja alterada; não foi possível lê-los agora, por isso nada foi alterado.', // 818e679a
        'dbgf.state.records_unread.next': 'Se isto persistir, veja no log do CelikPanel por que não foi possível ler o banco de dados dele.', // d5c758da
        'dbgf.state.agent_unreachable': 'Aguardando o agente do CelikPanel.', // cc7e4329
        'dbgf.state.agent_unreachable.why': 'O agente não respondeu.', // 7cc1f273
        'dbgf.state.agent_unreachable.next': 'Se isto persistir, reinicie o agente no servidor: sudo systemctl restart celikpanel-agent (se você entrou como root, omita sudo).', // df61abb7
        'dbgf.state.convert_retry': 'Ainda não foi possível regravar algumas permissões.', // 0be5a6f7
        'dbgf.state.convert_retry.why': 'O servidor de banco de dados recusou uma etapa ou não respondeu a ela. Cada tentativa primeiro lê o servidor novamente, e a permissão exata é sempre gravada antes que a antiga seja retirada.', // 8b747f45
        'dbgf.state.convert_failed': 'Não foi possível regravar algumas permissões após três tentativas.', // 8032c320
        'dbgf.state.convert_failed.next': 'O motivo está no log do CelikPanel (busque “database rights”). Você também pode restringi-las manualmente com a instrução em “Detalhes”.', // 42dd44db
        'dbgf.state.credential_refused': 'O servidor de banco de dados recusou a conta que o CelikPanel usa para ele.', // 94a94b1e
        'dbgf.state.credential_refused.next': 'Defina uma nova senha para a conta do CelikPanel nesta página: “A conta com que o CelikPanel se conecta a este serviço” › Mais › Nova senha….', // ee4b65b0
        'dbgf.state.credential_refused.nextRegistered': 'Digite a senha atual da conta no registro deste servidor de banco de dados.', // f5750716
        'dbgf.state.credential_unreadable': 'Não foi possível abrir a conta que o CelikPanel usa para este servidor de banco de dados.', // 1bac14b5
        'dbgf.state.engine_unreachable': 'O servidor de banco de dados não respondeu.', // 2648b377
        'dbgf.state.engine_unreachable.next': 'Verifique se o MariaDB está em execução nesse servidor e se pode ser alcançado a partir deste.', // 7e961e6a
        'dbgf.state.no_grant_rights': 'A conta que o CelikPanel usa lá não pode ler ou alterar permissões.', // f8bfdc31
        'dbgf.state.no_grant_rights.next': 'Essa conta precisa poder ler e alterar as permissões de todas as contas: no MariaDB, isso é ALL PRIVILEGES ON *.* WITH GRANT OPTION, como tem a conta do próprio CelikPanel. Ou restrinja as permissões manualmente com as instruções abaixo.', // b358763d
        'dbgf.state.not_mariadb': 'Este servidor de banco de dados não é MariaDB ({version}), por isso as permissões dele são apenas listadas.', // 5cf18c59
        'dbgf.state.not_mariadb.next': 'Restrinja uma permissão manualmente com a instrução em “Detalhes” quando uma conta deva alcançar somente o próprio banco de dados.', // 7e87f735
        'dbgf.then.auto': 'Começa por si só; você não precisa fazer nada.', // 4c593f2d
        'dbgf.then.hourly': 'Verificado novamente a cada hora; continua por si só quando a causa desaparecer.', // 8458bbef
        'dbgf.then.retry': 'Uma nova tentativa é feita em até uma hora; uma permissão que falha três vezes espera um dia.', // d031e1b4
        'dbgf.then.day': 'Uma nova tentativa é feita um dia após a terceira falha.', // caa37018
        'dbgf.narrowed.title': 'Permissões restringidas que também alcançavam outros bancos de dados', // a1dee46f
        'dbgf.narrowed.row': '{account} também podia alcançar {reached} além de {database}; agora não pode mais.', // cf40679c
        'dbgf.narrowed.hint': 'Se uma aplicação precisar desse acesso, conceda a permissão de propósito.', // 6a17f9c3
        'dbgf.left.title': 'Permissões deixadas como estão', // 1c4b9187
        'dbgf.left.why': 'Cada uma destas permissões está escrita como um padrão, por isso a conta também pode usar bancos de dados cujos nomes apenas correspondem a ele.', // 2cb3675b
        'dbgf.left.reachesNow': 'Alcança agora: {list}.', // e09efee6
        'dbgf.left.reachesNone': 'Agora não alcança nenhum outro banco de dados.', // 5171c31b
        'dbgf.left.reason.not_provable': 'O CelikPanel não concedeu estas (contas criadas manualmente ou bancos de dados que o CelikPanel não registra mais), por isso as deixa como estão:', // 685360fb
        'dbgf.left.reason.owner_row': 'Estas incluem o direito de repassar permissões ou uma permissão que o CelikPanel nunca concede, por isso são do proprietário do servidor:', // 4c5eb3d4
        'dbgf.left.reason.not_mariadb': 'Estas estão em um servidor de banco de dados que não é MariaDB, onde as permissões não são regravadas automaticamente:', // ce638c8c
        'dbgf.left.todo': 'Quando uma conta deva alcançar somente o próprio banco de dados, use a instrução em “Detalhes”. Deixe como está uma permissão que alcança vários bancos de dados de propósito.', // 30681b6a
        'dbgf.details': 'Detalhes', // 45989de4
        'dbgf.state.record_failed': 'Não foi possível registrar o que foi encontrado neste servidor de banco de dados.', // 63098230
        'dbgf.state.record_failed.next': 'O motivo está no log do CelikPanel (busque “database rights”).', // c6e8ab41
        'dbgf.left.reason.database_missing': 'Estas indicam um banco de dados que o CelikPanel ainda registra, mas que não existe mais neste servidor (foi removido fora do CelikPanel), por isso nada é concedido para elas. Quem deve agir é você: exclua esse banco de dados em Bancos de dados (isso também retira estas permissões) ou crie o banco de dados novamente com o mesmo nome:', // ab5b60b6
        'dbgf.left.reason.name_too_long': 'Estas indicam um banco de dados cujo nome é longo demais para uma permissão pelo nome exato (cada sublinhado conta em dobro; o limite é 64), por isso ficam como estão:', // b242edc8
        'dbgf.left.reachesMore': '{list} e mais {more}', // 437eab12
        'dbgf.account.role': 'função {name}', // 569c0d7c
        'dbgf.account.anonymous': 'conta anônima {name}', // 6d1a854c
        'dbgf.statement.narrow': 'Esta instrução concede as mesmas permissões sobre esse único banco de dados pelo nome exato e depois retira o padrão.', // aa5589e5
        'dbgf.statement.remove': 'Esta instrução remove a permissão por completo: a conta perde este acesso. Execute-a somente se a conta não deve tê-lo.', // 8ff190b8
        'dbgf.blocked.title': 'Permissões que o CelikPanel ainda não conseguiu regravar', // aad75935
        'dbgf.blocked.hint': 'Uma nova tentativa é feita um dia após a terceira falha; você também pode restringi-las manualmente.', // 69188045
    },
    dbToolsDoor: {
        'dbtd.opening': 'Abrindo {name}…', // 596315e0
        'dbtd.oneAtATime': 'Uma ferramenta por vez em cada navegador: abrir o phpMyAdmin fecha uma janela aberta do phpPgAdmin, e vice-versa.', // 79ddb5d2
        'dbtd.where': 'As ferramentas abrem em uma janela própria, em {address}.', // 221e8420
        'dbtd.import': 'Arquivos grandes: use a função “Importar” do próprio painel para o banco de dados nesta página. As ferramentas só aceitam arquivos menores: a página Importar do phpMyAdmin indica o limite dele, e um arquivo maior é recusado com uma mensagem que informa isso.', // e7ab6bd0
        'dbtd.blocked': 'O navegador não permitiu que o painel abrisse uma nova janela. Abra {name} com este link em até um minuto:', // 48569c96
        'dbtd.blockedLink': 'Abrir {name}', // f687d181
        'dbtd.linkOld': 'Esse link tem mais de um minuto. Clique em “Abrir {name}” novamente.', // 5187a9bd
        'dbtd.noAnswer': 'O painel não respondeu, por isso {name} não abriu. Verifique a conexão e clique em “Abrir {name}” novamente.', // 4417b7a2
        'dbtd.refused': '{name} não abriu: {reason}', // f4f2de3d
        'dbtd.notInstalled': '{name} não está instalado neste servidor. O administrador do servidor o instala em Componentes; depois, clique em “Abrir {name}” novamente.', // dfdfca5e
        'dbtd.removing': '{name} está sendo removido deste servidor, por isso não abre. O administrador do servidor pode instalá-lo novamente em Componentes.', // ac35cdfc
        'dbtd.stateUnknown': 'O painel não conseguiu verificar se {name} está instalado, por isso ele não abriu. Clique em “Abrir {name}” novamente daqui a pouco.', // 7e359be4
        'dbtd.tooMany': 'Houve cliques demais em “Abrir” em pouco tempo. Espere um minuto e clique em “Abrir {name}” novamente.', // 6e13e7c2
        'dbtd.starting': 'O painel ainda está iniciando, por isso as ferramentas ainda não podem abrir. Clique em “Abrir” novamente daqui a pouco.', // 8ea8aeae
        'dbtd.port.panel': 'As ferramentas não podem abrir: elas precisam da porta 1924, que o próprio painel usa. Mude a porta do painel; depois disso, as ferramentas abrem.', // 913c2851
        'dbtd.port.panelAction': 'Abrir a configuração da porta do painel', // 925fe80d
        'dbtd.port.site': 'As ferramentas não podem abrir: o site Node.js {site} usa a porta 1924, de que elas precisam. Salve novamente as configurações do Node.js desse site (ele recebe uma porta livre, e o programa dele deve escutar nela) e clique em “Tentar novamente”.', // bd34c691
        'dbtd.port.siteAction': 'Abrir {site}', // 5d02fd63
        'dbtd.port.other': 'As ferramentas não podem abrir: outro programa neste servidor escuta na porta 1924. O proprietário do servidor o para ou muda a porta dele (o comando abaixo mostra qual é) e depois clica em “Tentar novamente”.', // 1970c322
        'dbtd.port.unchecked': 'As ferramentas não podem abrir: o painel não conseguiu verificar qual site usa a porta 1924, por isso não a assumiu. Clique em “Tentar novamente”: o painel verifica outra vez.', // ebef9691
        'dbtd.port.uncheckedNotAdmin': 'As ferramentas de banco de dados não podem abrir no momento: o painel não conseguiu verificar a porta 1924. Clique em “Abrir” novamente daqui a pouco; se continuar assim, o administrador do servidor clica em “Tentar novamente”.', // 2ad870af
        'dbtd.port.notAdmin': 'As ferramentas de banco de dados não podem abrir neste servidor no momento: a porta 1924 delas não está livre. O administrador do servidor corrige isso; depois, clique em “Abrir” novamente.', // 21f5fc7c
        'dbtd.port.retry': 'Tentar novamente', // d8b8392e
        'dbtd.port.retrying': 'Abrindo a porta 1924 no painel…', // 93ccbfba
        'dbtd.port.stillClosed': 'A porta 1924 ainda está ocupada, por isso as ferramentas ainda não podem abrir. A linha acima informa o que fazer.', // b4d44676
        'dbtd.fw.off': 'O firewall do CelikPanel está desativado. Se um firewall neste servidor ou no seu provedor bloquear a porta 1924, permita TCP 1924 nele.', // 526fef61
        'dbtd.fw.notApplied': 'O firewall do CelikPanel não permite a porta 1924. “Abrir a porta” a permite (a mesma atualização do firewall que uma instalação faz: ela restabelece as regras do próprio CelikPanel no firewall). O painel faz isso por si só apenas uma vez, alguns minutos depois de iniciar, e somente quando nada mais no firewall difere das regras dele.', // 8a89241a
        'dbtd.fw.failed': 'O firewall do CelikPanel não conseguiu permitir a porta 1924. Verifique a página Firewall e clique em “Abrir a porta”.', // 6e8b14e9
        'dbtd.fw.unknown': 'Não foi possível ler agora se o firewall do CelikPanel permite a porta 1924; o cartão lê isso novamente quando for aberto outra vez.', // 435a39e7
        'dbtd.fw.open': 'Abrir a porta', // a4dac639
        'dbtd.fw.opening': 'Permitindo a porta 1924 no firewall…', // 9e11b1ee
        'dbtd.fw.openFailed': 'O firewall não permitiu a porta 1924: {reason}', // 3389ce83
        'dbtd.check': 'Verificar a porta 1924 a partir deste navegador', // 281ff516
        'dbtd.checking': 'Verificando a porta 1924 a partir deste navegador…', // 301e2be0
        'dbtd.check.answers': 'A porta 1924 responde a partir deste navegador.', // 95636be5
        'dbtd.check.noAnswer': 'Este navegador não consegue alcançar a porta 1924, por isso uma ferramenta não abriria agora. A verificação não consegue distinguir duas causas: um firewall à frente do servidor (no provedor ou na sua própria rede) fecha a porta, e o proprietário do servidor permite TCP 1924 nele; ou este navegador ainda não aceitou o certificado do painel para esta porta: abra uma vez o endereço das ferramentas abaixo, aceite o certificado como você fez no painel e verifique novamente.', // b22d670b
        'dbtd.check.opening': 'As ferramentas de banco de dados ficam acessíveis alguns minutos depois de o painel iniciar: o firewall do CelikPanel permite então a porta delas por si só. Ninguém precisa fazer nada; clique em “Abrir” novamente em alguns minutos.', // e8735fff
        'dbtd.check.notLetIn': 'As ferramentas de banco de dados ainda não podem ser alcançadas: o firewall do servidor não permite a porta delas. O administrador do servidor a permite em “Problemas atuais”.', // 4b2b0252
        'dbtd.check.certLink': 'Abra {address} para aceitar o certificado', // e8884118
        'dbtd.off': 'As ferramentas de banco de dados só abrem quando o próprio painel é acessado por HTTPS, e este painel funciona sem ele. O proprietário do servidor define CELIKPANEL_TLS=1 em /etc/celikpanel/panel.env e reinicia o painel (sudo systemctl restart celikpanel-panel); depois disso, as ferramentas abrem.', // 5d6c9076
        'dbtd.check.notHttps': 'Este navegador não conseguiu verificar a porta 1924 porque o painel não está aberto por HTTPS, por isso não se sabe se ela responde.', // c4e58b7c
        'dbtd.check.blocked': 'Este navegador não permitiu que a página verificasse a porta 1924, por isso não se sabe se ela responde. Abra uma ferramenta: se ela não abrir, permita TCP 1924 no provedor.', // 7d3b981a
    },
    domainOps: {
        'dhealth.title': 'Saúde deste domínio', // 73f88be4
        'dhealth.checking': 'Lendo as últimas verificações…', // 892dc501
        'dhealth.unknown': 'Não foi possível ler as últimas verificações, por isso a saúde deste domínio não é mostrada. Isso não significa que esteja tudo bem. Nada foi alterado.', // dae2b303
        'dhealth.allGood': 'Tudo o que foi verificado está bem.', // dd8b1c79
        'dhealth.note': 'Das últimas verificações do painel; nada é consultado enquanto esta página abre.', // d5659ab7
        'dhealth.earlier': '(resposta anterior, sendo verificada novamente)', // 081bda08
        'dhealth.unknownCode': 'Esta verificação deu uma resposta que esta página não consegue ler, por isso não é mostrada como correta.', // 66eb5344
        'dhealth.site.up': 'O site responde', // 1771f0d1
        'dhealth.site.down': 'O site não respondeu na última verificação: {reason}.', // d2d72d28
        'dhealth.site.checks_off': 'As verificações do site estão desativadas, por isso não se sabe se ele responde.', // be51eed4
        'dhealth.site.not_checked': 'O site ainda não foi verificado. A primeira verificação é feita em até cinco minutos.', // 2be484cb
        'dhealth.site.stale': 'O site não foi verificado recentemente; as verificações do painel podem ter parado. Não se sabe se ele responde agora.', // 56ea012c
        'dhealth.site.unreadable': 'Não foi possível ler a última verificação do site.', // bba60174
        'dhealth.reason.timeout': 'sem resposta em 10 segundos', // 35c8fd40
        'dhealth.reason.refused': 'o servidor web recusou a conexão', // ea230495
        'dhealth.reason.tls': 'a conexão segura falhou', // e73bb3df
        'dhealth.reason.closed': 'a conexão foi fechada sem resposta', // b2fabd19
        'dhealth.reason.http_5xx': 'o site respondeu com um erro do servidor', // 4e78314e
        'dhealth.reason.error': 'a solicitação falhou', // 8b006e29
        'dhealth.certificate.valid': 'Certificado válido por mais {days} dias', // ce959240
        'dhealth.certificate.none': 'Sem certificado: os visitantes veem um aviso de segurança.', // e1471738
        'dhealth.certificate.expired': 'O certificado expirou: os visitantes veem um aviso de segurança.', // 0e9b98c4
        'dhealth.certificate.expiring': 'O certificado expira em {days} dias e ainda não foi renovado.', // a2b71397
        'dhealth.certificate.served_invalid': 'O site apresenta um certificado que não é válido para o nome dele.', // fc33f7e1
        'dhealth.certificate.unreadable': 'Não foi possível ler a data de término do certificado.', // 87edf2c1
        'dhealth.dns.here': 'O domínio aponta para cá', // ed215894
        'dhealth.dns.notHere': 'O domínio ainda não aponta para este servidor. O cartão acima informa o que alterar no seu registrador.', // 05edf29f
        'dhealth.dns.unknown': 'Ainda não se sabe para onde o domínio aponta. O cartão acima verifica isso.', // bfcb7f37
        'dhealth.mail.complete': 'Envio e autenticação de e-mail completos', // 5e195bfe
        'dhealth.mail.auth_missing': 'Falta autenticação de e-mail ({items}): os e-mails deste domínio podem cair no spam.', // 50cb6518
        'dhealth.mail.auth_spreading': 'A autenticação de e-mail ({items}) está publicada e ainda se propaga pelo DNS. Não é preciso fazer nada.', // 35ce23aa
        'dhealth.mail.port25_blocked': 'Este servidor não consegue enviar e-mails para fora: a porta de saída 25 está bloqueada.', // 59646aa6
        'dhealth.mail.listed': 'O endereço deste servidor está em uma lista de bloqueio de spam ({items}): outros servidores de e-mail podem recusar os e-mails dele.', // 11225d60
        'dhealth.mail.listed_policy': 'O endereço deste servidor está em uma lista de política ({items}) para endereços que não deveriam enviar e-mails diretamente. Não é uma denúncia de spam, mas alguns servidores de e-mail podem recusar os e-mails dele.', // 6469526b
        'dhealth.mail.ptr_missing': 'O endereço deste servidor não tem nome reverso, por isso outros servidores de e-mail podem recusar os e-mails dele.', // 5df126e6
        'dhealth.mail.ptr_refused': 'O nome reverso do endereço {items} deste servidor não está certo, por isso o Gmail recusa os e-mails enviados dele.', // 5c80b568
        'dhealth.mail.host_address_missing': 'O nome do servidor de e-mail não leva ao endereço {items} dele no DNS, por isso o Gmail recusa os e-mails enviados dele.', // fc4635df
        'dhealth.mail.host_address_spreading': 'O registro DNS do endereço {items} do servidor de e-mail está publicado e ainda se propaga. Não é preciso fazer nada.', // ba71644a
        'dhealth.mail.spf_ipv6': 'O registro SPF não permite todos os endereços deste servidor: os e-mails deste domínio podem cair no spam.', // 85b96a40
        'dhealth.mail.not_checked': 'O e-mail não foi verificado recentemente.', // 7f1abd56
        'dhealth.mail.unreadable': 'Não foi possível ler a última verificação do e-mail.', // c7e61447
        'dhealth.disk.within': 'Disco: {used} de {limit}', // 2da524bb
        'dhealth.disk.no_limit': 'Disco: {used}, sem limite', // 0bb24782
        'dhealth.disk.near': 'Disco {percent}% cheio ({used} de {limit}).', // 67be2b59
        'dhealth.disk.over': 'Disco cheio ({used} de {limit}): novos envios e backups manuais param.', // 22e1e766
        'dhealth.disk.not_measured': 'O uso do disco ainda não foi medido.', // d1cbd14e
        'dhealth.disk.unreadable': 'Não foi possível ler a medição do disco.', // e827ed96
        'dhealth.disk.makeRoom': 'Exclua o que você não precisa mais; {who} pode aumentar o espaço.', // dc1ca5b5
        'dhealth.disk.folder_missing_admin': 'Não é possível medir por completo o uso do disco: a pasta de {items} falta no servidor, por isso uma restrição por limite de disco não é retirada. Recoloque a pasta a partir de um backup ou exclua esse site no painel se ele não for mais usado; a próxima medição então decide.', // c56d1cf3
        'dhealth.disk.access_too_large_admin': 'A pasta temporária do acesso por linha de comando de {items} contém arquivos demais para contar, por isso os envios ficam restritos até que o proprietário do site exclua o que não é necessário ali; a próxima medição então decide.', // d1b53807
        'dhealth.disk.access_too_large': 'A pasta temporária do acesso por linha de comando de {items} contém arquivos demais para contar, por isso os envios ficam restritos até que você exclua o que não precisa ali; a próxima medição então decide.', // 9d316511
        'dhealth.disk.access_too_large_nolimit_admin': 'O uso do disco {used} foi contado só em parte: a pasta temporária do acesso por linha de comando de {items} contém arquivos demais para contar. Não há limite de disco, por isso nada é restringido.', // 83b55d1e
        'dhealth.disk.folder_missing': 'Não é possível medir por completo o uso do disco: a pasta de {items} falta no servidor, por isso uma restrição por limite de disco não é retirada; seu provedor corrige isso.', // 7613d68d
        'dhealth.backup.recent': 'Último backup há {days} dias', // daf7fc20
        'dhealth.backup.recentToday': 'Último backup hoje', // d8b6ebe4
        'dhealth.backup.recent_manual': 'Último backup há {days} dias (sem backup automático)', // e204a806
        'dhealth.backup.recent_manualToday': 'Último backup hoje (sem backup automático)', // 1feee163
        'dhealth.backup.schedule_failed': 'O último backup automático falhou.', // c6868de7
        'dhealth.backup.none': 'Nenhum backup foi feito.', // d32afb96
        'dhealth.backup.old': 'O último backup tem {days} dias.', // c0b0a13f
        'dhealth.backup.old_no_schedule': 'O último backup tem {days} dias, e nenhum backup automático está configurado.', // 80d47934
        'dhealth.backup.first_pending': 'O primeiro backup automático ainda não foi executado.', // 1a0bf9b0
        'dhealth.backup.unreadable': 'Não foi possível ler os registros de backup.', // bef190b6
        'dhealth.fix.hosting.ssl': 'Abrir SSL/TLS', // c2ec553f
        'dhealth.fix.advanced.logs': 'Abrir os logs', // f0ff8968
        'dhealth.fix.advanced.backups': 'Abrir Backups', // b0444890
        'dhealth.fix.mail': 'Abrir E-mail', // 1f2cf15b
        'dhealth.fix.files': 'Abrir Arquivos', // 6e60f9c4
        'dhealth.fix.page./monitoring': 'Abrir Monitoramento', // 19ef7c4d
        'dhealth.fix.page./users': 'Alterar o limite', // 84b8fc66
        'dhealth.contact.administrator': 'Fale com o administrador para corrigir isto.', // 457973f1
        'dhealth.contact.provider': 'Fale com seu provedor para corrigir isto.', // 2cc88307
        'dhealth.contact.owner': 'Peça ao titular da conta que corrija isto.', // 84a16e12
        'dhealth.who.administrator': 'ao administrador', // 3633d78a
        'dhealth.who.provider': 'o seu provedor', // 11aefcc5
        'dhealth.who.owner': 'o titular da conta', // 844e326e
        'activity.title': 'Atividade', // 38da1505
        'activity.subtitle': 'O que foi feito na sua conta, do mais recente ao mais antigo.', // b162cd6f
        'activity.subtitleReseller': 'O que foi feito na sua conta e nas contas dos seus clientes, do mais recente ao mais antigo.', // 79d2ccd2
        'activity.subtitleTeam': 'O que você fez, do mais recente ao mais antigo.', // 82ed6536
        'activity.checking': 'Lendo a atividade…', // 307d84a6
        'activity.unknown': 'Não foi possível ler a atividade, por isso ela não é mostrada. Isso não significa que nada foi feito. Nada foi alterado.', // c4e4be87
        'activity.empty': 'Nada foi registrado ainda.', // b59069c7
        'activity.incomplete': 'Algumas ações recentes ainda estão sendo salvas e podem faltar aqui por um momento.', // 3c28e84a
        'activity.older': 'Mostrar anteriores', // ade7cb14
        'activity.olderFailed': 'Não foi possível ler a atividade mais antiga. Tente novamente.', // d1af8725
        'activity.end': 'Este é o início do registro.', // 6df37e89
        'activity.col.time': 'Quando', // cf9c7aa2
        'activity.col.who': 'Quem', // c17b94b8
        'activity.col.what': 'Conteúdo', // f8cf83a7
        'activity.col.ip': 'De onde', // 21819769
        'activity.actor.you': 'Você', // 08b04193
        'activity.actor.administrator': 'O administrador', // 4dddc394
        'activity.actor.provider': 'Seu provedor', // 0250475d
        'activity.actor.team_member': '{name} (membro da equipe)', // 4c6b88b7
        'activity.actor.system': 'O painel', // 5326ad99
        'activity.actor.someone': 'Outra pessoa', // 3233cb04
        'activity.as': '{who}, como {name}', // b1377ae2
        'activity.generic': 'Uma ação no painel', // 63841eb9
        'activity.cardTitle': 'Atividade', // 38da1505
        'activity.cardText': 'Veja o que foi feito na sua conta, por você e por quem agiu em seu nome.', // e4000d48
        'activity.cardTextTeam': 'Veja o que você fez no painel.', // 8fa9dd67
        'activity.cardOpen': 'Abrir atividade', // c3925bf4
        'activity.recentTitle': 'Atividade recente', // 6cb44b56
        'activity.recentAll': 'Toda a atividade', // 29ebb2ef
    },
    mailBack: {
        'mback.open': 'Recuperar e-mails…', // fbd37336
        'mback.openHint': 'Mostra o que está em uma cópia, mas não está mais na caixa de correio, e recupera o que você escolher.', // a4a61422
        'mback.title': 'Recuperar e-mails', // 9501ab01
        'mback.back': 'Voltar aos backups de e-mail', // c781c35b
        'mback.intro': 'Só volta o que falta, para a pasta em que estava. Nada na caixa de correio é alterado, substituído ou excluído.', // 1e0d1c85
        'mback.mailbox': 'Caixa de correio', // 0a461c04
        'mback.all': 'Todas as caixas de correio deste domínio', // a3c338b2
        'mback.day': 'Cópia de', // 38220e7d
        'mback.dayMessages': '{date} ({n} mensagens)', // cbb8acdc
        'mback.dayHint': 'Escolha um dia em que a mensagem ainda estava lá. As cópias são feitas à noite.', // 20f78abb
        'mback.dayAllHint': 'De cada caixa de correio, é usada a última cópia feita até esse momento.', // f07c8a47
        'mback.logged': 'Você vê o remetente, o assunto e a data, não o texto. Cada consulta é registrada no log de atividades.', // 3fe33e5d
        'mback.look': 'Mostrar o que falta', // 441c2b21
        'mback.reading': 'Lendo as cópias…', // ab9fff63
        'mback.unread': 'Não foi possível ler as cópias. Nada foi alterado.', // 9da46a69
        'mback.none': 'Ainda não há cópia', // ff4f591d
        'mback.noneHint': 'As caixas de correio são copiadas por si sós todas as noites. “Fazer backup agora”, na página anterior, cria uma cópia imediatamente.', // 46b6a29c
        'mback.runningNow': 'E-mails estão sendo recuperados neste domínio agora', // 21df747c
        'mback.showProgress': 'Mostrar o andamento', // c2904af5
        'mback.following': 'Lendo o andamento…', // 68d6db97
        'mback.followUnread': 'Não foi possível ler o andamento. O trabalho no servidor continua.', // cf23cae6
        'mback.fetching': 'Obtendo a cópia', // 8f2a6df7
        'mback.comparing': 'Comparando a cópia com a caixa de correio', // f28ad5cd
        'mback.comparingOf': 'Mensagens verificadas: {done} de {total}', // e89b2351
        'mback.now': 'agora {address}', // e40780be
        'mback.stop': 'Parar', // cae7d57b
        'mback.stopFailed': 'Não foi parado.', // 9b5d2f75
        'mback.nothing': 'Nenhuma mensagem falta', // 147782ba
        'mback.nothingHint': 'Todas as mensagens desta cópia estão na caixa de correio agora. Se você não vir alguma, procure nas outras pastas, como Lixeira ou Spam, ou escolha outro dia.', // f7b12c42
        'mback.missing': 'Mensagens que faltam: {n}', // 1c18c53e
        'mback.copyOf': 'cópia de {date}', // c3ca403c
        'mback.partNothing': 'Nenhuma mensagem falta', // 147782ba
        'mback.more': 'Falta mais do que uma lista pode conter: {n} mensagens não estão nela. Recupere o que está listado e procure novamente para ver o restante.', // 153a8b50
        'mback.partUnlisted': 'Faltam, mas não estão nesta lista: {n}.', // 74327395
        'mback.everything': 'Selecionar tudo o que falta', // f9e41e86
        'mback.inbox': 'Caixa de entrada', // 94835ea2
        'mback.showFolder': 'Mostrar as mensagens de {folder}', // 35be4953
        'mback.chooseFolder': 'Selecionar todas as mensagens de {folder}', // a43296f1
        'mback.chooseMessage': 'Selecionar a mensagem “{subject}”', // 1bcdd39a
        'mback.noSubject': '(sem assunto)', // 14fee099
        'mback.noSender': '(sem remetente)', // 553ad1e7
        'mback.same': 'A mesma mensagem também está em “{folder}” da cópia. Selecionada nas duas, ela volta uma vez.', // e12d666a
        'mback.messagesReading': 'Lendo as mensagens…', // 8fa2fe26
        'mback.messagesUnread': 'Não foi possível ler as mensagens. Nada foi alterado.', // 6149a4b9
        'mback.page': '{from} a {to} de {total}', // fc04cb93
        'mback.newer': 'Mais recentes', // 718c4569
        'mback.older': 'Mais antigas', // 03281c88
        'mback.chosen': 'Selecionadas: {n}', // cf756e95
        'mback.chooseFirst': 'Marque o que deve voltar.', // de9ae8bf
        'mback.put': 'Recolocar', // 4a0ee41d
        'mback.putFailed': 'Nada foi recuperado.', // 4b512f7f
        'mback.again': 'Escolher outra cópia', // cd4f03b5
        'mback.putting': 'Recolocando {done} de {total}', // b61ac248
        'mback.puttingWait': 'Você pode sair desta página; o trabalho continua no servidor, e esta página o oferece novamente quando você voltar.', // 787f5d2f
        'mback.done': 'Concluído: {n} mensagens voltaram', // b545e750
        'mback.doneNone': 'Concluído: nada precisava voltar', // fb2ef3ff
        'mback.doneWhere': 'Elas estão nas pastas em que estavam, com as datas originais. Um programa de e-mail as mostra na próxima vez que ler a caixa de correio.', // 34f7aea8
        'mback.skipped': 'Não recuperadas pela segunda vez, porque já estavam na caixa de correio ou foram selecionadas em duas pastas: {n}.', // 3f3d986d
        'mback.ended': 'Recuperadas: {n} de {total}', // 20db258c
        'mback.endedThen': 'O que voltou permanece. Procure novamente: só é mostrado o que ainda falta, e nada volta duas vezes.', // db65339e
        'mback.notReady': 'As mensagens não podem ser mostradas', // 9ac12cee
        'mback.detail': 'Detalhe técnico', // d635f31f
        'mback.place': 'Onde estão as cópias', // 27a54993
        'mback.place.here': 'Este servidor', // 524e9b69
        'mback.placeHint': 'O que falta na caixa de correio é obtido primeiro do local remoto; isso pode demorar um pouco.', // 154226b2
        'mback.bringing': 'A cópia está sendo obtida do local remoto', // f1c3d62e
        'mback.bringingOf': 'Obtido: {done} de {total}', // 9ec7e0ce
        'mback.bringingBox': 'caixa de correio {n} de {all}', // ef9d5ef2
        'mback.why.mailbox_full_all': 'O que falta é mais do que a caixa de correio pode conter.', // a30f651f
        'mback.next.mailbox_full_all': 'Aumente o tamanho da caixa de correio na aba Contas ou limpe os e-mails que não são mais necessários.', // dbda917d
        'mback.why.look_gone': 'A lista não está mais guardada: ela é descartada quando ninguém a consulta por 20 minutos, quando você consulta o mesmo domínio novamente ou quando o serviço do próprio servidor reinicia.', // f672c6b1
        'mback.next.look_gone': 'Clique em “Escolher outra cópia” e procure novamente.', // 2fe34655
        'mback.why.no_copy': 'Não há cópia desta caixa de correio desse dia ou de antes.', // 2fbd4a88
        'mback.next.no_copy': 'Escolha um dia posterior.', // ef81a549
        'mback.why.copy_gone': 'Enquanto isso, a cópia foi excluída, porque as cópias mais antigas dão lugar às mais novas.', // 9023690e
        'mback.next.copy_gone': 'Escolha outro dia.', // 4bf8910f
        'mback.why.mailbox_full': 'As mensagens selecionadas precisam de {needed}, e a caixa de correio tem {room} livres abaixo do limite de tamanho. Uma pequena parte fica livre para que novos e-mails continuem chegando.', // 3b85855c
        'mback.next.mailbox_full': 'Selecione menos mensagens, libere espaço na caixa de correio ou aumente o tamanho dela em Contas.', // 66a972ca
        'mback.why.running': 'E-mails já estão sendo recuperados nesta caixa de correio.', // 5bebe3e3
        'mback.next.running': 'Espere até que isso termine e procure novamente.', // fd289e37
        'mback.why.server_busy': 'O servidor já está trabalhando em tantas caixas de correio quantas pode de uma vez.', // a6545c89
        'mback.next.server_busy': 'Tente novamente em alguns minutos. Em um domínio muito grande, escolha uma caixa de correio por vez.', // c9135dab
        'mback.why.too_often': 'As caixas de correio foram comparadas com as cópias muitas vezes no último quarto de hora. Cada consulta lê caixas de correio inteiras.', // f7c8f91c
        'mback.next.too_often': 'Espere quinze minutos e procure novamente.', // b966e475
        'mback.why.mailbox_changed': 'A caixa de correio foi excluída, ou excluída e criada novamente, depois da comparação. Os e-mails anteriores dela não são colocados em outra caixa de correio.', // 50ea98e8
        'mback.next.mailbox_changed': 'Procure novamente: são mostradas as cópias da caixa de correio como ela é agora.', // 83849997
        'mback.why.stopped': 'Foi parado por uma pessoa ou pela sua própria consulta mais recente ao mesmo domínio.', // 4941c525
        'mback.next.stopped': 'Não é preciso fazer nada. Para continuar, procure novamente.', // e99c29b8
        'mback.why.interrupted': 'Enquanto isso, o serviço do próprio servidor reiniciou. Não se sabe aqui quantas mensagens voltaram até então.', // 173aaf49
        'mback.next.interrupted': 'Procure novamente: só é mostrado o que ainda falta.', // b6285191
        'mback.why.put_failed': 'O servidor de e-mail não aceitou as mensagens.', // 31d2e5a6
        'mback.next.put_failed': 'Procure e tente mais uma vez. Se isso se repetir, o administrador consulta o detalhe técnico.', // f22b7d5f
        'mback.why.back_unsupported': 'A recuperação de e-mails precisa do Dovecot 2.4, que este servidor não tem. As cópias noturnas são feitas mesmo assim.', // 42200743
        'mback.next.back_unsupported': 'O administrador pode retirar uma mensagem das cópias manualmente; o guia explica como.', // 3b94353c
        'mback.why.store_unsupported': 'O programa que guarda os e-mails neste servidor não é um em que o CelikPanel possa recuperar e-mails.', // cd01a8d1
        'mback.next.store_unsupported': 'O administrador pode retirar uma mensagem das cópias manualmente; o guia explica como.', // 3b94353c
        'mback.why.disk_low': 'Sobrariam menos de 2 GB livres no disco que guarda os e-mails. Um disco cheio interromperia o e-mail.', // ad9a0f6d
        'mback.next.disk_low': 'O administrador libera espaço no disco; depois, é possível tentar novamente.', // 9719690d
        'mback.why.files_low': 'O disco que guarda os e-mails quase não tem mais números de arquivo (inodes), por isso praticamente nenhum arquivo novo cabe.', // ef5092c5
        'mback.next.files_low': 'O administrador exclui pastas com um número muito grande de arquivos pequenos que não são mais necessários; depois, é possível tentar novamente.', // ffc97426
        'mback.why.mailbox_busy': 'A caixa de correio mudou o tempo todo, por exemplo porque e-mails estão sendo copiados para ela.', // d2199680
        'mback.next.mailbox_busy': 'Tente novamente quando ela parar de mudar.', // ba18cfd3
        'mback.why.time_limit': 'Demorou mais do que o permitido e foi encerrado.', // cb4c914c
        'mback.next.time_limit': 'Procure novamente; para um domínio inteiro, escolha uma caixa de correio por vez.', // 5631b319
        'mback.why.other_mailbox': 'As cópias sob o número desta caixa de correio pertencem a outra caixa de correio, por isso não são mostradas.', // d782af6f
        'mback.next.other_mailbox': 'O administrador passa a pasta indicada no detalhe técnico para outro lugar.', // 209294e6
        'mback.why.folder_missing': 'A pasta da caixa de correio não está no disco.', // a7666929
        'mback.next.folder_missing': 'O administrador verifica o que aconteceu com a pasta.', // 7cd36050
        'mback.why.copy_failed': 'Não foi possível ler a cópia ou a caixa de correio.', // 2bda7f23
        'mback.next.copy_failed': 'Tente novamente. Se isso se repetir, o administrador consulta o detalhe técnico.', // 2f8997c8
        'err.MAIL_BACK_NO_MAILBOX': 'Este domínio não tem mais essa caixa de correio. Abra a página novamente.', // 96962da8
        'err.MAIL_BACK_TOO_MANY_MAILBOXES': 'Este domínio tem mais de {most} caixas de correio, o máximo que é comparado de uma vez. Escolha uma caixa de correio.', // 74256dee
        'err.MAIL_BACK_MAILBOX_CHANGED': 'A caixa de correio {address} foi excluída ou criada novamente depois da comparação, por isso nada foi recuperado. Procure novamente.', // 0cc3035a
    },
    mailConfig: {
        'mcfg.auto.title': 'Os programas de e-mail se configuram sozinhos', // 3a2f285b
        'mcfg.auto.on': 'O Thunderbird, o Outlook e a maioria dos aplicativos de e-mail para telefone se configuram sozinhos: a pessoa digita apenas o endereço e a senha. As configurações abaixo são a alternativa manual.', // 42817c2d
        'mcfg.auto.off': 'Os programas de e-mail ainda não se configuram sozinhos para este domínio; as pessoas inserem manualmente as configurações abaixo.', // fea8a82c
        'mcfg.auto.partial': 'Os programas de e-mail se configuram sozinhos só em parte. O que falta:', // 37780f1e
        'mcfg.auto.unknown': 'Não foi possível verificar agora se os programas de e-mail se configuram sozinhos.', // 72f3ecb6
        'mcfg.auto.notServed': 'O servidor web deste servidor ainda não responde a {names} para este domínio.', // 23890a04
        'mcfg.auto.notSecure': '{names} respondem somente por HTTP simples: o certificado do site não os inclui, por isso o Outlook não os usa. Quando os nomes apontarem para este servidor, solicite o certificado novamente na página SSL/TLS, e eles serão incluídos.', // 0a8d5418
        'mcfg.auto.secureUnknown': 'Não foi possível verificar agora se {names} respondem por HTTPS.', // 8da09283
        'mcfg.auto.recordsMissing': 'Os registros DNS {names} faltam na zona deste domínio.', // eb13cbe3
        'mcfg.auto.recordDifferent': '{name} já tem outro registro DNS. O CelikPanel não o substitui; para que os programas de e-mail possam usá-lo, mude-o no DNS para um registro {type} para {content}.', // 622773b9
        'mcfg.auto.recordsElsewhere': 'O DNS deste domínio é gerenciado em outro lugar. Adicione estes registros lá:', // 014a4ad9
        'mcfg.auto.fix': 'Configurar agora', // 1bce9df9
        'mcfg.auto.fixReadOnly': 'Seu provedor pode configurar isto.', // f0e63814
        'mcfg.auto.confirm': 'O CelikPanel grava novamente o arquivo do servidor web deste domínio com as respostas para os programas de e-mail e adiciona os registros DNS que faltam ({names}). Os registros existentes nunca são substituídos.', // d1c19681
        'mcfg.auto.progress': 'Configurando os programas de e-mail', // a6f90719
        'mcfg.auto.done': 'Os programas de e-mail agora podem se configurar sozinhos para este domínio.', // 4627aa94
        'mcfg.auto.doneDnsElsewhere': 'O servidor web já responde. Adicione os registros DNS na empresa que gerencia o DNS deste domínio.', // 217f6d0e
        'mcfg.auto.doneDifferent': 'O servidor web já responde. {names} têm outros registros, que foram mantidos; altere-os no DNS para concluir.', // cbc4e82b
        'mcfg.auto.siteKept': 'O arquivo do servidor web do site foi alterado pelo proprietário do servidor, por isso o CelikPanel o manteve e não adicionou as respostas. Nada foi alterado. O proprietário decide na página Arquivo de configuração do site.', // f755f774
        'mcfg.auto.failed': 'A configuração dos programas de e-mail não foi concluída: {reason}', // 3fb29f82
        'mcfg.auto.reason.subdomain': 'Os programas de e-mail só se configuram sozinhos para um domínio principal; para este subdomínio, as pessoas usam as configurações abaixo.', // b1a77156
        'mcfg.auto.reason.mail_not_here': 'O e-mail deste domínio não está neste servidor, por isso este servidor não responde aos programas de e-mail por ele.', // f96477be
        'mcfg.auto.reason.name_taken': '{names} é usado por um site ou endereço neste servidor, por isso o CelikPanel não responde aos programas de e-mail ali.', // f59e493a
        'mcfg.auto.reason.no_site': 'Este domínio não tem site neste servidor; as respostas para os programas de e-mail ficam no arquivo do servidor web dele. Adicione hospedagem ao domínio para ativá-las.', // 3e8fdc28
        'mcfg.auto.reason.mail_host_unknown': 'O nome de e-mail do servidor ainda não está definido. O administrador o define ao instalar o e-mail em Componentes.', // b28de76a
        'mcfg.auto.reason.mail_host_unknownCustomer': 'O nome de e-mail do servidor ainda não está definido. Fale com seu provedor.', // 5844600f
        'mcfg.auto.reason.suspended': 'A conta de hospedagem está suspensa, por isso o servidor web dela não responde a mais nada.', // 2596f864
        'mcfg.auto.reason.unknown': 'Não foi possível ler agora se os programas de e-mail podem se configurar sozinhos.', // 9b7f84ea
        'opstep.mailAutoconfig.check': 'Verificando se o e-mail do domínio está neste servidor', // 492dab5e
        'opstep.mailAutoconfig.site': 'Gravando o arquivo do servidor web com as respostas', // 0d2a0fa9
        'opstep.mailAutoconfig.dns': 'Adicionando os registros DNS que faltam', // e88e0164
        'mcfg.relay.title': 'Enviar por outro servidor (smarthost)', // 970c1f00
        'mcfg.relay.desc': 'Todas as mensagens que este servidor envia a outros servidores saem por um único servidor de retransmissão que você escolhe, com o nome de usuário e a senha dele e por uma conexão criptografada. O Postfix continua enviando assim com o painel parado. Isto vale para todo o servidor; uma retransmissão para um só domínio não é oferecida.', // d3c44822
        'mcfg.relay.reading': 'Lendo as configurações de retransmissão…', // a91f7088
        'mcfg.relay.readFailed': 'Não foi possível ler as configurações de retransmissão.', // 8936ebc9
        'mcfg.relay.state.off': 'Os e-mails vão diretamente para outros servidores.', // 96268638
        'mcfg.relay.state.on': 'Os e-mails para outros servidores saem por {relay}.', // a07ddffd
        'mcfg.relay.state.unknown': 'Não foi possível ler as configurações de e-mail do servidor agora; abaixo aparece o que está salvo.', // aa89d273
        'mcfg.relay.state.noPostfix': 'O Postfix não está instalado neste servidor, por isso não há nada para enviar por um servidor de retransmissão.', // 200c56d7
        'mcfg.relay.state.owner': 'O próprio proprietário do servidor definiu uma retransmissão no Postfix. O CelikPanel a mantém e não altera nada. {detail}', // 376915d3
        'mcfg.relay.state.edited': 'As configurações de retransmissão do CelikPanel foram alteradas no servidor. O CelikPanel as mantém e não altera nada. {detail}', // 474d5546
        'mcfg.relay.state.partial': 'Uma alteração anterior da retransmissão parou no meio. Salve novamente ou desative a retransmissão para concluí-la.', // 49438062
        'mcfg.relay.state.pending': 'A retransmissão está salva, mas o servidor ainda não a adotou. {detail}', // 9df48908
        'mcfg.relay.state.sasl': 'O Postfix ainda não consegue entrar em outro servidor: faltam os módulos de autenticação dele. O administrador executa `sudo apt install libsasl2-modules` (Debian, Ubuntu) ou `sudo pacman -S libsasl` (Arch) no servidor e depois salva novamente.', // 87675e55
        'mcfg.relay.state.lost': 'O servidor não respondeu ao último salvamento; não se sabe se ele adotou a alteração. Leia o estado novamente antes de salvar outra vez.', // e42a9e4e
        'mcfg.relay.enabled': 'Enviar os e-mails de saída por este servidor de retransmissão', // 22b290ff
        'mcfg.relay.host': 'Servidor de retransmissão', // a9a99973
        'mcfg.relay.port': 'Porta', // 72e9a59f
        'mcfg.relay.port587': '587 (STARTTLS)', // 0cb7fa1d
        'mcfg.relay.port465': '465 (TLS)', // bfb4eb31
        'mcfg.relay.port2525': '2525 (STARTTLS)', // 85848a4c
        'mcfg.relay.port25': '25 (STARTTLS)', // 9197f0c9
        'mcfg.relay.username': 'Nome de usuário', // b82e11da
        'mcfg.relay.password': 'Senha', // e7cf3ef4
        'mcfg.relay.passwordKept': 'Salva. Deixe em branco para mantê-la.', // 6849f318
        'mcfg.relay.passwordNew': 'Necessária para um novo servidor de retransmissão ou nome de usuário. É guardada criptografada e nunca mais é mostrada.', // 323d2832
        'mcfg.relay.limitsNote': 'Os limites dos e-mails enviados continuam contando: eles são verificados quando uma caixa de correio envia, antes que a mensagem saia pela retransmissão.', // d3a521dd
        'mcfg.relay.test': 'Testar a conexão', // a7d3d357
        'mcfg.relay.testing': 'Testando…', // 407b7a04
        'mcfg.relay.testHint': 'Testa os valores digitados acima: alcança o servidor de retransmissão, estabelece a criptografia, entra e sai. Nada é salvo e nenhuma mensagem é enviada.', // 91b68f04
        'mcfg.relay.testOk': 'Foi possível entrar em {relay} e sair novamente. Nenhuma mensagem foi enviada.', // 5ca50927
        'mcfg.relay.testVerified': 'O certificado do servidor de retransmissão é válido para o nome dele.', // d10bad55
        'mcfg.relay.testUnverified': 'Não foi possível comprovar o certificado do servidor de retransmissão para o nome dele. A conexão é criptografada mesmo assim, e é dessa forma que o Postfix a usará.', // 9e00cd2e
        'mcfg.relay.testUnsaved': 'Estes valores ainda não foram salvos: clique em “Salvar” para usá-los.', // 32386a70
        'mcfg.relay.fail.connect': 'Não foi possível alcançar {relay}. Verifique o nome do servidor e a porta, e se este servidor pode se conectar para fora por essa porta.', // cc19e433
        'mcfg.relay.fail.greeting': '{relay} foi alcançado, mas não respondeu como um servidor de e-mail. Verifique a porta.', // dfa9f772
        'mcfg.relay.fail.tls': 'Não foi possível estabelecer uma conexão criptografada com {relay}. Verifique a porta: 587 e 2525 usam STARTTLS, 465 usa TLS. O Postfix só envia a um servidor de retransmissão com criptografia.', // 58c40a52
        'mcfg.relay.fail.auth': '{relay} foi alcançado por uma conexão criptografada, mas a entrada falhou: o nome de usuário ou a senha não foi aceito.', // fa8b35e9
        'mcfg.relay.testDetail': 'Detalhe técnico: {detail}', // 7b0efc11
        'mcfg.relay.testUnknown': 'O teste não respondeu, por isso não se sabe se o servidor de retransmissão pode ser alcançado. Nada foi salvo.', // e6ae9bb8
        'mcfg.relay.missing': 'Digite o servidor de retransmissão e o nome de usuário.', // 209f80ee
        'mcfg.relay.save': 'Salvar', // 1509f561
        'mcfg.relay.confirmOn': 'Todas as mensagens para outros servidores sairão por {relay}. O CelikPanel grava as linhas de retransmissão do Postfix e um arquivo de autenticação que só o root pode ler; o Postfix os mantém com o painel parado.', // 4180f697
        'mcfg.relay.confirmOff': 'Os e-mails voltam a ir diretamente para outros servidores. O CelikPanel remove do servidor as linhas de retransmissão dele e o arquivo de autenticação e esquece a senha salva.', // d2793f4d
        'mcfg.relay.progress': 'Salvando a retransmissão', // ddb32926
        'mcfg.relay.done': 'Os e-mails agora saem por {relay}.', // a1316c16
        'mcfg.relay.doneOff': 'A retransmissão está desativada; os e-mails vão diretamente para outros servidores.', // 6dee0825
        'mcfg.relay.invalid': 'Verifique o endereço, a porta, o nome de usuário e a senha do servidor de retransmissão: {detail}', // 545a5532
        'mcfg.relay.passwordRequired': 'Digite a senha da retransmissão: nenhuma está salva para este servidor de retransmissão e nome de usuário.', // 93de3a3e
        'mcfg.relay.busy': 'Outra alteração do e-mail está em andamento no servidor. Nada foi alterado; tente novamente daqui a pouco.', // 7ae2836e
        'mcfg.relay.failed': 'A retransmissão não foi aplicada: {detail}', // ba10a5f3
        'opstep.mailRelay.check': 'Verificando as configurações de retransmissão', // f20994d0
        'opstep.mailRelay.save': 'Salvando as configurações', // b8ed56d2
        'opstep.mailRelay.apply': 'Gravando as configurações de retransmissão do Postfix e recarregando-o', // 63d7c73f
        'mcfg.opts.title': 'Outras configurações do servidor de e-mail', // ddb32f65
        'mcfg.opts.reading': 'Lendo as configurações do servidor de e-mail…', // 164df431
        'mcfg.opts.readFailed': 'Não foi possível ler as configurações do servidor de e-mail.', // 5b2cefc3
        'mcfg.opts.unknown': 'Não foi possível ler as configurações de e-mail do servidor agora; abaixo aparece o que está salvo.', // aa89d273
        'mcfg.sub.title': 'Subendereçamento (user+tag@)', // 258f0e8e
        'mcfg.sub.desc': 'Os e-mails para info+shop@example.com são entregues na caixa de entrada de info@example.com; assim, as pessoas podem dar a uma loja um endereço com etiqueta e depois ver ou filtrar quem o usou. Nada mais muda.', // 5c8fe394
        'mcfg.sub.enabled': 'Entregar endereços user+tag@ na caixa de correio do usuário', // f2ef2f1d
        'mcfg.sub.on': 'O subendereçamento está ativado: user+tag@ chega a user@.', // de8ad6ab
        'mcfg.sub.off': 'O subendereçamento está desativado: os e-mails para user+tag@ são recusados como endereço desconhecido.', // 496544ba
        'mcfg.sub.owner': 'O próprio proprietário do servidor definiu recipient_delimiter no Postfix. O CelikPanel o mantém e não altera nada. {detail}', // 4151bc47
        'mcfg.sub.ownerOn': 'O subendereçamento está ativado, definido fora do CelikPanel (Debian e Ubuntu o definem por padrão): user+tag@ chega a user@. O CelikPanel mantém essa linha. {detail}', // 71d6c33d
        'mcfg.sub.edited': 'A linha recipient_delimiter do CelikPanel foi alterada no servidor. O CelikPanel a mantém e não altera nada. {detail}', // b296e0da
        'mcfg.sub.dovecot': 'O Dovecot não separa o + dos endereços, por isso os e-mails que o Dovecot entrega a user+tag@ seriam devolvidos. O CelikPanel nunca altera a configuração do próprio Dovecot; o administrador define recipient_delimiter = + no Dovecot e depois ativa isto novamente. {detail}', // 0ebe25e8
        'mcfg.sub.partial': 'Uma alteração anterior parou no meio. Salve novamente para concluí-la.', // 50f0de27
        'mcfg.sub.save': 'Salvar', // 1509f561
        'mcfg.sub.confirmOn': 'O Postfix entrega user+tag@ a user@ em todos os domínios deste servidor (recipient_delimiter = +).', // 036d4397
        'mcfg.sub.confirmOff': 'Os e-mails para user+tag@ voltam a ser recusados como endereço desconhecido. O CelikPanel remove a linha recipient_delimiter dele.', // ec4f7749
        'mcfg.sub.progress': 'Salvando o subendereçamento', // a74bddf7
        'mcfg.sub.doneOn': 'O subendereçamento está ativado.', // 42bceafe
        'mcfg.sub.doneOff': 'O subendereçamento está desativado.', // b5e8ba54
        'mcfg.sender.title': 'Remetentes permitidos e bloqueados', // f9febf3d
        'mcfg.sender.desc': 'Os e-mails de um endereço ou domínio bloqueado (e dos subdomínios dele) são recusados por este servidor para todos os domínios. Uma entrada permitida é uma exceção a um bloqueio, por exemplo um endereço de um domínio bloqueado. As verificações antispam continuam valendo para os remetentes permitidos. Esta lista vale para todo o servidor; uma lista para um só domínio não é oferecida.', // 3fefcec6
        'mcfg.sender.value': 'Endereço ou domínio', // 73e51415
        'mcfg.sender.action': 'O que acontece', // 70fbb54b
        'mcfg.sender.block': 'Bloquear', // 211d0bb8
        'mcfg.sender.allow': 'Permitir (exceção)', // adb36997
        'mcfg.sender.add': 'Adicionar', // 9fd728c6
        'mcfg.sender.remove': 'Remover {value}', // 4bd5a2cd
        'mcfg.sender.empty': 'Nenhum remetente está permitido ou bloqueado.', // 247d6a38
        'mcfg.sender.blocked': 'Bloqueado', // 18f2a094
        'mcfg.sender.allowed': 'Permitido', // 1bb201d1
        'mcfg.sender.on': 'A lista está em vigor no servidor.', // 13f14edd
        'mcfg.sender.notApplied': 'A lista está salva, mas o servidor não a adotou: {detail}', // 39a7bd5d
        'mcfg.sender.edited': 'O mapa de remetentes do CelikPanel foi alterado no servidor. O CelikPanel o mantém e não altera nada. {detail}', // 73c78eb0
        'mcfg.sender.owner': 'As verificações de remetentes do Postfix estão escritas de uma forma que o CelikPanel não pode alterar com segurança. O CelikPanel as mantém e não altera nada. {detail}', // 6a07d069
        'mcfg.sender.confirmAdd': '{value} é adicionado à lista ({action}). A lista inteira é gravada no Postfix.', // a02d024e
        'mcfg.sender.confirmRemove': '{value} é removido da lista. Quando a lista fica vazia, o CelikPanel remove o mapa e a linha dele no Postfix.', // 82d4e7c1
        'mcfg.sender.progress': 'Salvando a lista de remetentes', // 6bc39672
        'mcfg.sender.done': 'A lista de remetentes está em vigor.', // 081e1f2c
        'mcfg.sender.invalid': 'Verifique a entrada: {detail}', // f883fbe6
        'mcfg.sender.exists': 'Esse remetente já está na lista. Nada foi alterado.', // 51ed8f04
        'mcfg.sender.full': 'A lista está cheia. Remova entradas primeiro.', // da27397d
        'mcfg.settings.lost': 'O servidor não respondeu; não se sabe se ele adotou a alteração. Leia o estado novamente antes de salvar outra vez.', // 8259213c
        'mcfg.settings.busy': 'Outra alteração do e-mail está em andamento no servidor. Nada foi alterado; tente novamente daqui a pouco.', // 7ae2836e
        'mcfg.settings.failed': 'O servidor não aceitou a alteração: {detail}', // dfb0e30f
        'opstep.mailSubaddressing.check': 'Verificando a configuração', // 4038f37f
        'opstep.mailSubaddressing.save': 'Salvando a configuração', // 0f8b6ab8
        'opstep.mailSubaddressing.apply': 'Gravando a configuração do Postfix e recarregando-o', // 9eb1f279
        'opstep.mailSender.check': 'Verificando a entrada', // 804042a1
        'opstep.mailSender.save': 'Salvando a lista', // 615a8ade
        'opstep.mailSender.apply': 'Gravando o mapa de remetentes do Postfix e recarregando-o', // 9099a430
        'msearch.title': 'Buscar dentro das mensagens', // 2ca229ff
        'msearch.desc': 'O servidor de e-mail mantém um índice do texto de todas as mensagens, para que uma busca em uma caixa de correio grande responda imediatamente em qualquer programa de e-mail e no webmail. O índice costuma ocupar no disco cerca de um quinto do tamanho do texto dos e-mails; e-mails feitos de palavras aleatórias podem ocupar várias vezes o próprio tamanho. Ele não conta para o limite de tamanho da caixa de correio, e os anexos não são lidos. Se o disco que guarda os e-mails ficar quase cheio (2 GB restantes), o CelikPanel desativa a busca e mantém os arquivos do índice.', // 6c6b4842
        'msearch.reading': 'Lendo as configurações de busca…', // 091b0082
        'msearch.readFailed': 'Não foi possível ler as configurações de busca.', // 6232c40f
        'msearch.turnOn': 'Ativar', // 5a1f096a
        'msearch.turnOff': 'Desativar', // 06f0e210
        'msearch.stop': 'Parar', // cae7d57b
        'msearch.continue': 'Continuar', // 31fbef16
        'msearch.confirmOn': 'O CelikPanel primeiro grava as configurações de busca do servidor de e-mail na forma desativada e depois instala o pacote do índice, se ele faltar. A instalação pode reiniciar o servidor de e-mail: os programas de e-mail são desconectados por um momento e se reconectam por si sós. Depois, os e-mails das caixas de correio são indexados em segundo plano, uma caixa de correio por vez, com a menor prioridade; enquanto isso, as buscas funcionam como antes, e a busca é ativada por si só quando todas as caixas de correio estiverem concluídas. O que muda nas buscas: palavras inteiras e os inícios delas são encontrados, e também outras formas de uma palavra (pagamento também encontra pagamentos); um trecho do meio de uma palavra, como parte do número de um pedido, não é mais encontrado.', // 9d7741ba
        'msearch.confirmOff': 'As buscas voltarão a ler as próprias mensagens, o que é lento em caixas de correio grandes, e um trecho do meio de uma palavra volta a ser encontrado. Os arquivos do índice de todas as caixas de correio são excluídos; nenhuma mensagem é tocada. O pacote continua instalado.', // c8aaee73
        'msearch.progressOn': 'Ativando a busca dentro das mensagens', // 9841c1f8
        'msearch.progressOff': 'Desativando a busca dentro das mensagens', // 3e5381fe
        'msearch.doneOn': 'As caixas de correio estão sendo preparadas em segundo plano. As buscas funcionam como antes até que esteja pronto, e a busca é ativada por si só; esta página mostra o andamento.', // 1c43acb1
        'msearch.doneOff': 'A busca dentro das mensagens está desativada. Os arquivos do índice estão sendo excluídos em segundo plano.', // e6c0e1e4
        'msearch.state.unknown': 'Não foi possível ler as configurações de busca do servidor agora. É mostrado o que o CelikPanel salvou; a página as lê novamente por si só. Não é preciso fazer nada.', // 1a24faa7
        'msearch.state.off': 'A busca dentro das mensagens está desativada: as buscas leem as próprias mensagens, o que é lento em caixas de correio grandes. Você, o administrador, pode clicar em “Ativar”: primeiro as caixas de correio são preparadas, depois a busca é ativada por si só.', // 017c0baf
        'msearch.state.on': 'A busca dentro das mensagens está ativada. Os e-mails entregues pelo servidor de e-mail são indexados na primeira busca; todas as caixas de correio são verificadas novamente uma vez por dia e após cada cópia de e-mails. Uma busca que precisa esperar mais de dois minutos pelo índice de uma caixa de correio (por exemplo, logo após uma cópia grande) falha no programa de e-mail enquanto a indexação continua: não é preciso fazer nada, tente novamente um pouco mais tarde.', // 9da322bc
        'msearch.state.preparing': 'Em preparação: {done} / {total} caixas de correio. As buscas funcionam como antes (leem as mensagens) até que esteja pronto; a busca é ativada por si só quando todas as caixas de correio estiverem concluídas. Não é preciso fazer nada.', // 7911a385
        'msearch.state.preparingNow': 'Em preparação: {done} / {total} caixas de correio; agora: {current}. As buscas funcionam como antes (leem as mensagens) até que esteja pronto; a busca é ativada por si só quando todas as caixas de correio estiverem concluídas. Não é preciso fazer nada.', // 8fdd264f
        'msearch.state.looking': 'A busca dentro das mensagens está ativada. Novos e-mails estão sendo indexados: {done} / {total} caixas de correio verificadas. Não é preciso fazer nada.', // 07859503
        'msearch.state.stopped': 'A preparação espera porque alguém clicou em “Parar”: {done} / {total} caixas de correio estão concluídas e assim permanecem. As buscas funcionam como antes. Você, o administrador, clica em “Continuar” para prosseguir dali.', // e02eb18f
        'msearch.state.stoppedOn': 'A busca dentro das mensagens está ativada; a indexação de novos e-mails espera porque alguém clicou em “Parar” ({done} / {total} caixas de correio verificadas). Os novos e-mails ainda são indexados na primeira busca. Você, o administrador, clica em “Continuar” para prosseguir.', // 248d3094
        'msearch.state.disk': 'O disco que guarda os e-mails está quase cheio ({free} GB livres; o índice precisa de pelo menos 2 GB livres), por isso a busca dentro das mensagens foi desativada e a indexação parou; os arquivos do índice são mantidos. O e-mail em si não é afetado: as mensagens chegam e são lidas como antes, e as buscas leem as mensagens. Você, o administrador, libera espaço nesse disco e depois clica em “Continuar”; a busca não é ativada por si só.', // a977277e
        'msearch.state.notManaged': 'A indexação espera porque as configurações de busca do servidor de e-mail não são mais as do próprio CelikPanel (foram alteradas ou removidas no servidor). O e-mail funciona como antes. Você, o administrador, clica em “Desativar” e depois em “Ativar”, para que o CelikPanel as grave novamente.', // a287307e
        'msearch.state.notSwitched': 'Todas as caixas de correio foram preparadas, mas não foi possível ativar a busca: {detail} As configurações continuam desativadas e o e-mail funciona como antes. O administrador do servidor lê o log do servidor de e-mail; depois, você clica em “Continuar” para tentar novamente.', // c06f3036
        'msearch.state.held': 'A indexação espera: {done} / {total} caixas de correio estão concluídas. {detail} O e-mail funciona como antes. Você, o administrador, clica em “Continuar” para prosseguir.', // c84420de
        'msearch.state.wishOn': 'No CelikPanel, a busca está ativada, mas as configurações do servidor de e-mail não a indicam como ativada. {detail} O e-mail funciona como antes. Você, o administrador, clica em “Desativar” e depois em “Ativar”, para que o CelikPanel as grave novamente.', // 5d4b6a5c
        'msearch.state.outside': 'O servidor de e-mail já busca em um índice por configurações que o CelikPanel não escreveu. {detail} O e-mail funciona. Se você quiser os limites do CelikPanel, clique em “Ativar”: o CelikPanel grava as configurações dele depois dessas e primeiro prepara as caixas de correio.', // 0b41eed6
        'msearch.state.removing': 'A busca dentro das mensagens está desativada. Os arquivos do índice estão sendo excluídos: {done} / {total} caixas de correio. Nenhuma mensagem é tocada. Não é preciso fazer nada.', // 48aedc8f
        'msearch.state.removeHeld': 'A exclusão dos arquivos do índice espera: {done} / {total} caixas de correio estão concluídas. Você, o administrador, clica em “Continuar” para prosseguir.', // 182e3c0a
        'msearch.state.failed': 'Não foi possível indexar {failed} caixas de correio nesta passagem: {detail} As outras caixas de correio não são afetadas. Até que a busca seja ativada, as buscas nessas caixas de correio leem as mensagens como antes; depois de ativada, uma busca em uma delas pode falhar para o próprio usuário enquanto o servidor de e-mail indexa essa caixa de correio; tentar novamente um pouco mais tarde funciona. A próxima verificação diária tenta indexá-las novamente; se o número não diminuir, o administrador do servidor lê o log do servidor de e-mail.', // 429bb074
        'msearch.state.askedAgain': 'O servidor não respondeu sobre a caixa de correio que está sendo indexada; ele é consultado novamente em um minuto. Não é preciso fazer nada.', // 013463f0
        'msearch.hold.unchanged': 'Nada mudou: o estado já havia mudado enquanto isso. A página mostra o estado atual.', // 6efefe7b
        'msearch.hold.stopUnknown': 'A passagem espera, mas o servidor não respondeu ao pedido de parada; o CelikPanel o envia novamente em até um minuto. Não é preciso fazer nada.', // ff2a3deb
        'msearch.code.noMailStore': 'Este servidor não guarda caixas de correio gerenciadas pelo CelikPanel, por isso não há nada para indexar. Você, o administrador, instala primeiro o servidor de e-mail em Componentes.', // c0c4337b
        'msearch.code.oldMailStore': 'O servidor de e-mail deste servidor ({store}) não pode manter este índice; o Dovecot 2.4 pode. As buscas leem as mensagens, o que é lento em caixas de correio grandes; o e-mail funciona. Não é preciso fazer nada; o índice passa a ser possível em um sistema com o Dovecot 2.4.', // 937aef10
        'msearch.code.noPackage': 'As fontes de pacotes deste sistema não oferecem um pacote para o índice de busca, por isso nada foi alterado e o e-mail funciona como antes. No Ubuntu, o pacote está na parte "universe" das fontes: o administrador do servidor ativa essa parte (sudo add-apt-repository universe); depois, você clica em “Ativar” novamente.', // 3b3dbae3
        'msearch.code.updateFirst': 'O pacote do índice de busca é oferecido em uma versão diferente da do servidor de e-mail, e instalá-lo também mudaria o servidor de e-mail, por isso nada foi alterado. Você, o administrador, primeiro instala as atualizações pendentes do servidor (Atualizações do sistema) e depois clica em “Ativar” novamente.', // d2eb2548
        'msearch.code.edited': 'O arquivo das configurações de busca foi alterado no servidor, por isso o CelikPanel o mantém e não altera nada. {detail}', // 57ca3bd9
        'msearch.code.busy': 'Outra alteração do e-mail está em andamento no servidor, por isso nada foi alterado. Você, o administrador, clica no botão novamente daqui a pouco.', // 56feda07
        'msearch.code.installFailed': 'Não foi possível instalar o pacote do índice de busca, por isso nada mais foi alterado e o e-mail funciona como antes. Você, o administrador, clica em “Ativar” para tentar novamente; se falhar outra vez, verifique o gerenciador de pacotes na página Atualizações do sistema. Detalhe: {detail}', // 88e974c5
        'msearch.code.refused': 'O servidor de e-mail recusou as configurações de busca, por isso o arquivo anterior foi recolocado e o e-mail funciona como antes. O administrador do servidor verifica a versão do servidor de e-mail (uma mais nova pode não conhecer uma configuração) e o log dele; depois, você clica no botão novamente. Detalhe: {detail}', // 7fdc83d4
        'msearch.code.reload': 'As configurações de busca foram gravadas e verificadas, mas o servidor de e-mail ainda não as adotou. O administrador do servidor o recarrega e lê o log dele; a página então mostra o resultado por si só. Detalhe: {detail}', // 9c72ca25
        'msearch.code.storeStopped': 'O pacote do índice de busca foi instalado, mas o servidor de e-mail não está em execução agora; os e-mails não são entregues nas caixas de correio até que ele esteja. O administrador do servidor o inicia e lê o log dele; depois, você clica em “Ativar” novamente. Detalhe: {detail}', // f863b3a2
        'msearch.code.storeCheckFailed': 'O pacote do índice de busca foi instalado, mas a verificação que o próprio servidor de e-mail faz das configurações dele agora falha, por isso ele pode não estar em execução; os e-mails não são entregues nas caixas de correio até que ele esteja. O administrador do servidor executa a verificação de configuração do servidor de e-mail (sudo doveconf -n), corrige o que ela indicar e inicia o servidor de e-mail (sudo systemctl start dovecot); depois, você clica em “Ativar” novamente. Detalhe: {detail}', // 9dbc1bef
        'msearch.code.diskLow': 'O disco que guarda os e-mails está quase cheio ({free} GB livres; o índice precisa de pelo menos 2 GB livres), por isso nada foi alterado. O e-mail em si não é afetado. Você, o administrador, libera espaço nesse disco e depois clica no botão novamente.', // bfac52df
        'msearch.code.notManaged': 'As configurações de busca do servidor de e-mail não são mais as do próprio CelikPanel, por isso nenhuma caixa de correio é indexada. O e-mail funciona como antes. Você, o administrador, clica em “Desativar” e depois em “Ativar”, para que o CelikPanel as grave novamente.', // b72b5978
        'msearch.code.lost': 'O servidor não respondeu; não se sabe se ele adotou a alteração. A página lê o estado novamente por si só; você, o administrador, o confere antes de clicar outra vez.', // c1fa40d8
        'msearch.code.unreadable': 'Não foi possível ler as configurações de busca do servidor, por isso nada foi alterado. Você, o administrador, tenta novamente daqui a pouco.', // 2ea04d4e
        'msearch.code.failed': 'O servidor não aceitou a alteração, por isso o e-mail funciona como antes. Você, o administrador, clica no botão novamente; se falhar outra vez, o administrador do servidor lê o log do servidor de e-mail. Detalhe: {detail}', // 44aa8729
        'opstep.mailSearchOn.check': 'Verificando o servidor de e-mail e o espaço livre em disco', // 9430e3cd
        'opstep.mailSearchOn.settings': 'Gravando as configurações de busca do servidor de e-mail na forma desativada', // 53830f49
        'opstep.mailSearchOn.package': 'Instalando o pacote do índice de busca, se ele faltar (o servidor de e-mail pode reiniciar por um momento)', // ff98f7ef
        'opstep.mailSearchOn.mailboxes': 'Começando a preparar as caixas de correio em segundo plano', // a77c4b0f
        'opstep.mailSearchOff.check': 'Verificando o servidor de e-mail', // ca0921c8
        'opstep.mailSearchOff.stop': 'Parando a caixa de correio que está sendo indexada', // 7334699a
        'opstep.mailSearchOff.settings': 'Gravando as configurações de busca do servidor de e-mail e recarregando-o', // a3d0c0bf
        'opstep.mailSearchOff.mailboxes': 'Começando a excluir os arquivos do índice em segundo plano', // 9df4e7fd
    },
    mailCopy: {
        'mcopy.open': 'Copiar e-mails de outro servidor…', // 083540df
        'mcopy.openHint': 'As caixas de correio não precisam ser criadas antes: a ferramenta de cópia cria as que não existem aqui.', // 37b58bee
        'mcopy.title': 'Copiar e-mails de outro servidor', // fac8cbdd
        'mcopy.intro': 'As mensagens das caixas de correio do seu provedor antigo são copiadas para as caixas de correio dos mesmos endereços aqui. Copie uma vez antes de apontar o DNS do domínio para este servidor e novamente alguns dias depois.', // e4f60baf
        'mcopy.step.server': 'O servidor antigo', // 3d01d03f
        'mcopy.step.mailboxes': 'As caixas de correio', // 138bb23b
        'mcopy.host': 'Nome do servidor de e-mail do provedor antigo', // 8126fd18
        'mcopy.hostHint': 'Como o provedor antigo o indica nas configurações de e-mail e no certificado dele, por exemplo imap.example.com. É usada a porta 993 (IMAP sobre TLS).', // 9cae1bd5
        'mcopy.next': 'Avançar', // 1ff57a29
        'mcopy.back': 'Voltar', // 76900f1b
        'mcopy.close': 'Fechar', // 7d9eb7ac
        'mcopy.address': 'Endereço', // 56ef8f20
        'mcopy.oldPassword': 'Senha no servidor antigo', // 7720022d
        'mcopy.otherUser': 'Outro nome de usuário', // 9c613cdb
        'mcopy.oldUser': 'Nome de usuário no servidor antigo', // 40e7cbc9
        'mcopy.addMailbox': 'Adicionar caixa de correio', // a63ff67d
        'mcopy.newLocal': 'Novo endereço', // b71b5df4
        'mcopy.remove': 'Remover esta linha', // 2f671c84
        'mcopy.paste': 'Colar linhas', // 25313c8c
        'mcopy.pasteHint': 'Uma caixa de correio por linha: o endereço, um espaço, a senha no servidor antigo. O texto colado não é guardado.', // 77f770db
        'mcopy.pasteApply': 'Preencher', // cd8a65c3
        'mcopy.pasteDone': '{n} linhas preenchidas.', // 0062b439
        'mcopy.pasteSkipped': '{n} linhas ficaram de fora: não são um endereço de {domain} com uma senha.', // 373e70b4
        'mcopy.newPassword': 'Nova senha para a caixa de correio aqui', // 173a2c35
        'mcopy.newPasswordWhy': 'A senha antiga não atende à regra de senhas deste servidor, por isso a nova caixa de correio recebe esta senha. A antiga é usada somente para ler o servidor antigo.', // aa1da364
        'mcopy.check': 'Verificar', // 9d60841e
        'mcopy.checking': 'Verificando…', // ec963ffc
        'mcopy.checkFirst': 'Verifique primeiro as caixas de correio: só são copiadas as que passam na verificação e cabem.', // ca8dacb1
        'mcopy.result.ok': 'Entrada bem-sucedida. No servidor antigo: {folders} pastas, {messages} mensagens, {size}.', // 95858d5b
        'mcopy.result.fits': 'Cabe nesta caixa de correio ({free} livres).', // 6fdb62a5
        'mcopy.result.fitsNew': 'Cabe na nova caixa de correio ({limit}).', // 8d2308b5
        'mcopy.result.fitsNewNoLimit': 'Cabe na nova caixa de correio (sem limite; o disco do servidor tem espaço para {free}).', // c6274279
        'mcopy.result.diskSmall': 'Não cabe no disco do servidor: {need} a copiar, o disco comporta {room} (um disco cheio interrompe o e-mail de todos os domínios, por isso 2 GB ficam sempre livres). O administrador do servidor libera espaço no disco, ou os e-mails são copiados para menos caixas de correio; depois, verifique novamente.', // bccc89b9
        'mcopy.diskSum': 'Juntas, as caixas de correio não cabem no disco do servidor: {need} a copiar no total, o disco comporta {room}. O administrador do servidor libera espaço no disco, ou copie menos caixas de correio (apague a senha antiga de algumas linhas).', // 7aa6b24a
        'mcopy.result.twice': 'Esta caixa de correio já contém e-mails. Os e-mails que chegaram a ela de outra forma (não copiados por esta ferramenta) não são reconhecidos e podem aparecer duas vezes.', // 464eb746
        'mcopy.result.again': 'Já copiada antes: copiá-la novamente também exclui aqui as mensagens excluídas no servidor antigo desde a última cópia. Você confirma isso antes de começar.', // 5a7fdda8
        'mcopy.result.tooSmall': 'Não cabe: {need} a copiar, {free} livres (um pouco de espaço fica livre para que novos e-mails continuem sendo aceitos). Aumente o tamanho desta caixa de correio e verifique novamente.', // 1e81b280
        'mcopy.result.tooSmallNew': 'Não cabe: {need} a copiar para uma caixa de correio de {limit}. Escolha um tamanho maior e verifique novamente.', // 14e7c00c
        'mcopy.size': 'Tamanho máximo aqui', // 498a4b67
        'mcopy.willCreate': 'Estas caixas de correio são criadas aqui primeiro, com o tamanho mostrado: {list}.', // 3ebb15ec
        'mcopy.promise.title': 'Antes de começar', // 74e492d5
        'mcopy.promise.old': 'Nada é excluído ou alterado no servidor antigo: ele é apenas lido. As mensagens de lá nem sequer são marcadas como lidas.', // 72de0c53
        'mcopy.promise.here': 'A primeira cópia de uma caixa de correio não exclui nada aqui. Os e-mails que já estão nela permanecem.', // ef7f44fa
        'mcopy.promise.again': 'Uma segunda cópia copia somente o que é novo no servidor antigo. Os e-mails que esta ferramenta já copiou não são copiados novamente.', // dd2479f4
        'mcopy.promise.update': 'Copiar uma caixa de correio novamente também a atualiza para corresponder à antiga: as mensagens excluídas no servidor antigo desde a última cópia também são excluídas aqui. Os e-mails que chegaram aqui diretamente e o que você fez aqui (ler, arquivar, excluir) ficam como estão.', // bc06a548
        'mcopy.promise.deleted': 'Uma mensagem que você exclui aqui entre duas cópias normalmente continua excluída. Ela pode voltar se uma pasta inteira tiver sido esvaziada aqui.', // f40cf483
        'mcopy.promise.password': 'As senhas são usadas somente para esta cópia e não são guardadas.', // 243e65c4
        'mcopy.confirm.title': 'Copiar novamente?', // c1f9c52d
        'mcopy.confirm.list': 'Estas caixas de correio já foram copiadas antes: {list}.', // 96537d20
        'mcopy.confirm.lost': 'As mensagens excluídas no servidor antigo desde a última cópia também são excluídas aqui.', // 6ebf7d97
        'mcopy.confirm.kept': 'Os e-mails que chegaram aqui diretamente e o que você fez aqui (ler, arquivar, excluir) ficam como estão. Nada é alterado no servidor antigo.', // 7750fac8
        'mcopy.confirm.warn': 'Até que a última cópia termine, não esvazie a caixa de correio antiga por ela já ter sido copiada: copiar novamente também excluiria essas mensagens aqui.', // 324ecd2d
        'mcopy.confirm.yes': 'Entendi, copiar novamente', // b8d52376
        'mcopy.confirm.no': 'Cancelar', // 19766ed6
        'mcopy.start': 'Iniciar a cópia', // bf4be7a1
        'mcopy.starting': 'Iniciando…', // bbe5fc3b
        'mcopy.creating': 'Criando {address}…', // 3969adfa
        'mcopy.createFailed': 'Não foi possível criar {address} aqui, por isso os e-mails dele não são copiados. {reason}', // 8472c8fe
        'mcopy.startFailed': 'Não foi possível iniciar a cópia. Nada foi alterado.', // db9016db
        'mcopy.started': 'A cópia começou. Você pode fechar esta janela ou o navegador: ela continua, e esta página mostra o andamento.', // 4218361c
        'mcopy.line.title': 'E-mails copiados de {host}', // b4510b97
        'mcopy.line.running': 'Copiando e-mails de {host}', // dba6db2d
        'mcopy.stop': 'Parar', // cae7d57b
        'mcopy.stopping': 'Parando…', // bbe85741
        'mcopy.stopNothing': 'Nada estava aguardando ou sendo copiado, por isso nada foi parado.', // 9a85cbe8
        'mcopy.again': 'Copiar novamente', // cff9eb84
        'mcopy.state.waiting': 'Aguardando a vez (duas caixas de correio são copiadas por vez).', // 76afd4ea
        'mcopy.state.copying': 'Copiando: pasta {folder} de {folders}, {messages} de {total} mensagens até agora.', // 3eac8e16
        'mcopy.state.copyingStart': 'Copiando: lendo o servidor antigo…', // a709adfe
        'mcopy.state.copyingRead': 'Copiando: pasta {folder} de {folders}, {messages} de {total} mensagens até agora, {read} lidos do servidor antigo.', // 8456cd67
        'mcopy.state.headers': 'Primeiro são lidos os cabeçalhos das mensagens: em uma caixa de correio grande, isso demora, e o contador de mensagens começa depois. Você não precisa fazer nada.', // 32c7efc2
        'mcopy.state.done': 'Copiado de {host} em {day}: todas as {n} mensagens que a caixa de correio antiga continha quando a cópia começou estão aqui, exceto as excluídas aqui depois de uma cópia anterior. Copie novamente mais tarde para trazer os e-mails que chegaram lá desde então.', // 4713a520
        'mcopy.state.doneNothing': 'Copiado de {host} em {day}: a caixa de correio antiga não contém mensagens.', // b197b879
        'mcopy.kind.verified_failure': 'Falhou', // 031a8f0f
        'mcopy.kind.prerequisite': 'Falta algo antes', // c5e73208
        'mcopy.kind.unknown': 'Resultado desconhecido', // bbedb0a3
        'mcopy.kind.stopped': 'Parado', // 1a4f630a
        'mcopy.who.you': 'Quem deve agir: você.', // 5a6b6bc5
        'mcopy.who.oldProvider': 'Quem deve agir: você, com seu provedor antigo.', // 40014f97
        'mcopy.who.admin': 'Quem deve agir: o administrador do servidor.', // 95996320
        'mcopy.code.HOST_INVALID': 'Isto não é um nome de servidor. Digite o nome do servidor de e-mail do provedor antigo, por exemplo imap.example.com.', // ba09d45b
        'mcopy.code.NAME_NOT_FOUND': 'O nome {host} não existe no DNS. Confira a grafia nas configurações de e-mail do seu provedor antigo e verifique novamente.', // c9c52066
        'mcopy.code.ADDRESS_NOT_ALLOWED': '{host} aponta para um endereço privado ou para este servidor, por isso não há conexão com ele. Use o nome público do servidor de e-mail do provedor antigo.', // 0d77e9ab
        'mcopy.code.PORT_CLOSED': 'Nada responde na porta 993 em {host}. Confira o nome; se estiver certo, pergunte ao provedor antigo se o IMAP sobre TLS (993) está aberto.', // cbb933ed
        'mcopy.code.CERTIFICATE_MISMATCH': 'O certificado em {host} é para outros nomes: {names}. Digite um desses nomes e verifique novamente.', // 8b7891ec
        'mcopy.code.CERTIFICATE_EXPIRED': 'O certificado de {host} expirou. O provedor antigo o renova; até lá, os e-mails não podem ser lidos com segurança.', // e135043e
        'mcopy.code.CERTIFICATE_NOT_TRUSTED': 'O certificado de {host} é autoassinado ou não é de um emissor confiável, por isso não foi possível verificar a conexão. Peça ao provedor antigo um nome de servidor com um certificado válido.', // de9689de
        'mcopy.code.TLS_FAILED': 'A porta 993 em {host} não usa TLS. Peça ao provedor antigo o nome do servidor de IMAP sobre TLS dele.', // c5e3b2d9
        'mcopy.code.NOT_IMAP': 'O servidor em {host} não respondeu como um servidor de e-mail (IMAP). Confira o nome.', // 4715488c
        'mcopy.code.SIGN_IN_REFUSED': 'O servidor antigo recusou este nome de usuário ou esta senha. Digite a senha novamente (ou o nome de usuário que o provedor antigo usa, em “Outro nome de usuário”) e verifique outra vez.', // 35b5402c
        'mcopy.code.SIGN_IN_UNAVAILABLE': 'O servidor antigo não conseguiu verificar a entrada agora. Verifique novamente em alguns minutos.', // b11906b1
        'mcopy.code.MAILBOX_TOO_SMALL': 'Esta caixa de correio está quase cheia, por isso a cópia parou abaixo do limite de tamanho: quando ela ficar cheia, novos e-mails para ela seriam recusados. Os e-mails copiados até agora permanecem. Aumente o tamanho dela e copie novamente.', // 16ad134e
        'mcopy.code.MAIL_STORE_UNSUPPORTED': 'O armazenamento de e-mails deste servidor não pode receber uma cópia de outro servidor. O administrador do servidor lê o motivo no log do agente.', // 409cbb95
        'mcopy.code.MAILBOX_UNKNOWN': 'A caixa de correio não está no armazenamento de e-mails deste servidor. O administrador do servidor verifica a lista de caixas de correio.', // 7f7a0125
        'mcopy.code.FOLDER_LAYOUT_UNSUPPORTED': 'Uma pasta no servidor antigo tem um nome que esta cópia não pode manter. Clique em “Copiar novamente” e depois em “Verificar”: a verificação indica a pasta.', // f8301d87
        'mcopy.code.FOLDER_LAYOUT_UNSUPPORTED.folder': 'A pasta “{folder}” no servidor antigo tem um nome que esta cópia não pode manter (um caractere de controle, ou um "." quando esse servidor separa as pastas com "/"). Renomeie-a no servidor antigo e verifique novamente.', // fa3eb0f7
        'mcopy.code.ALREADY_COPYING': 'Esta caixa de correio já está sendo copiada. Espere até que essa cópia termine.', // 88d15549
        'mcopy.code.INTERRUPTED': 'A cópia foi interrompida: este servidor ou o agente dele reiniciou ou ficou inacessível por algum tempo. Os e-mails copiados até agora permanecem. Copie novamente; os e-mails que esta ferramenta já copiou não são copiados outra vez.', // 68dcb449
        'mcopy.code.TIME_LIMIT': 'A cópia durou seis horas e foi encerrada. Os e-mails copiados até agora permanecem. Copie novamente; os e-mails que esta ferramenta já copiou não são copiados outra vez.', // f19f4e94
        'mcopy.code.OLD_SERVER_LOST': 'O servidor antigo fechou a conexão. Os e-mails copiados até agora permanecem. Copie novamente; os e-mails que esta ferramenta já copiou não são copiados outra vez.', // cfe7f309
        'mcopy.code.COMMAND_REFUSED': 'A cópia parou porque um comando teria alterado o servidor antigo; ele não foi enviado. Nada foi alterado lá. Inicie novamente; se isso se repetir, o administrador do servidor comunica o problema.', // 3c5539dc
        'mcopy.code.COPY_FAILED': 'A cópia terminou com um erro. Os e-mails copiados até agora permanecem. Copie novamente; os e-mails que esta ferramenta já copiou não são copiados outra vez. Se isso se repetir, o administrador do servidor lê o motivo no log do agente.', // 5c35d526
        'mcopy.code.STOPPED_BY_PERSON': 'Você a parou. Os e-mails copiados até agora permanecem. Copie novamente para copiar o restante.', // e864994d
        'mcopy.code.AGENT_UNREACHABLE': 'Não foi possível consultar o agente do servidor. Verifique novamente em um minuto.', // a8932619
        'mcopy.code.MAILBOX_SIZE_UNREADABLE': 'Não foi possível ler aqui o tamanho ou o limite de tamanho desta caixa de correio, por isso a cópia não começou ou parou (sem isso, a caixa de correio poderia encher). Os e-mails copiados até agora permanecem. O administrador do servidor verifica o servidor de e-mail; depois, copie novamente.', // 14a4d9d9
        'mcopy.code.DISK_NEARLY_FULL': 'O disco deste servidor não comporta esta cópia ou está quase cheio: a cópia sempre deixa 2 GB livres para que o e-mail continue funcionando em todos os domínios. Os e-mails copiados até agora permanecem. O administrador do servidor libera espaço no disco, ou copie menos caixas de correio; depois, copie novamente.', // a9d39491
        'mcopy.code.SERVER_BUSY': 'Este servidor está verificando muitas caixas de correio agora. Verifique novamente em um minuto.', // 1c2521ca
        'mcopy.code.OLD_CHANGED_DURING_COPY': 'Chegaram e-mails ao servidor antigo durante a cópia, e eles talvez ainda não estejam aqui: copie novamente mais tarde para copiá-los também.', // b0b922e6
        'mcopy.code.COPY_AGAIN_NOT_CONFIRMED': 'Esta caixa de correio já foi copiada antes, e a nova cópia (que também exclui aqui o que foi excluído no servidor antigo desde então) não foi confirmada, por isso não começou. Clique em “Copiar novamente”, verifique, inicie e confirme.', // 6a4f9990
        'mcopy.code.MAIL_COPY_SIGN_IN_LIMIT': 'O servidor antigo recusou entradas demais nos últimos minutos, por isso nada mais é enviado a ele por enquanto. Confira as senhas e tente novamente em {minutes} minutos.', // d32bdf07
        'mcopy.code.MAIL_COPY_CHECK_FIRST': 'Entradas demais foram enviadas ao servidor antigo sem verificação nos últimos minutos, por isso esta caixa de correio não começou. Clique em “Copiar novamente”, verifique-a e depois inicie.', // f01be8e3
        'mcopy.code.MAIL_COPY_ADDRESS_INVALID': 'Este não é um endereço válido deste domínio. Confira o nome antes do @.', // 784bf8fb
        'mcopy.code.MAIL_COPY_SIZE_INVALID': 'Este tamanho não pode ser usado. Digite um tamanho em GB que seu plano permita ou escolha “Sem limite”.', // b26b3607
        'mcopy.code.MAIL_COPY_SIGN_IN_INVALID': 'O nome de usuário ou a senha no servidor antigo está em branco, é longo demais ou contém um caractere que não pode ser enviado. Digite novamente e verifique outra vez.', // ce3e01ca
        'mcopy.code.MAIL_COPY_LINES_INVALID': 'A lista de caixas de correio não foi aceita: até 200 caixas de correio deste domínio, cada uma apenas uma vez. Feche esta janela, abra-a novamente e verifique outra vez.', // b8498b3d
        'mcopy.code.MAIL_COPY_REQUEST_INVALID': 'A solicitação não foi aceita. Recarregue a página e tente novamente.', // 7728be89
        'mcopy.code.other': 'A verificação falhou por um motivo que esta página não sabe descrever. Verifique novamente; se isso se repetir, o administrador do servidor lê o motivo no log do painel.', // 92f9ec53
        'mcopy.problem.other': 'O servidor recusou a solicitação. Recarregue a página e tente novamente.', // c92f7576
        'mcopy.readFailed': 'Não foi possível ler a última cópia. Isso não significa que não exista nenhuma.', // 284a6eb3
    },
    mailNights: {
        'mnight.sameDisk': 'Estes e-mails são guardados somente neste servidor. Uma mensagem excluída pode ser recuperada, mas, se o disco do servidor se perder, os e-mails e estas cópias se perdem juntos.', // 89fa1166
        'mnight.sameDiskServer': 'Nenhuma cópia remota está configurada para todo o servidor. A menos que um domínio envie os próprios e-mails para um local remoto, os e-mails dele e estas cópias estão somente neste servidor: se o disco do servidor se perder, eles se perdem juntos.', // 2a2b0dd9
        'mnight.intro': 'Cada caixa de correio é copiada uma vez por noite, por si só. As últimas {n} noites são guardadas; as mais antigas são excluídas por si sós. As cópias não contam para o plano.', // 27808530
        'mnight.next': 'Próxima noite: {date}.', // 054196ae
        'mnight.runningNow': 'As cópias desta noite estão sendo feitas agora.', // d8862a9d
        'mnight.reading': 'Lendo os backups de e-mail…', // abe7c918
        'mnight.unread': 'Não foi possível ler os backups de e-mail. Nada foi alterado; as cópias noturnas continuam por si sós.', // 98c8d43c
        'mnight.empty': 'Este domínio ainda não tem caixa de correio', // 411418ed
        'mnight.emptyHint': 'Uma caixa de correio criada em Contas é copiada a partir da próxima noite.', // 2efbfdf6
        'mnight.now': 'Fazer backup agora', // 02a2840b
        'mnight.nowHint': 'Copia todas as caixas de correio deste domínio mais uma vez, uma após a outra. Enquanto isso, os e-mails continuam chegando.', // 6b5856bb
        'mnight.queued': 'As caixas de correio aguardam a vez; esta página acompanha por si só.', // c513063e
        'mnight.queuedSome': 'Na fila: {n}. Deixadas de fora, porque este botão foi clicado para elas na última hora: {just}.', // 43bf5330
        'mnight.again': 'Este botão foi clicado para todas as caixas de correio na última hora. É possível clicar nele novamente depois de {date}.', // 323d01dc
        'mnight.nowFailed': 'As cópias não foram iniciadas.', // 7af82e60
        'mnight.working': 'Em cópia: {n} aguardando ou em andamento. Esta página acompanha por si só; você pode sair dela.', // b4d2cdac
        'mnight.copies': 'Cópias guardadas: {n}; a mais recente é de {newest}, a mais antiga, de {oldest}', // 6fd6c92e
        'mnight.copiesOne': 'Cópias guardadas: 1, de {newest}', // 24b8a4f6
        'mnight.noCopies': 'Ainda sem cópia', // e32f2e07
        'mnight.holds': 'Mensagens na mais recente: {messages}. As cópias ocupam por si mesmas {size}.', // a765c757
        'mnight.holdsUnknown': 'Mensagens na mais recente: {messages}. Ainda não se sabe quanto as cópias ocupam.', // cc110c78
        'mnight.sizeWhy': 'Uma mensagem que ainda está na caixa de correio não ocupa espaço duas vezes. O espaço de uma mensagem excluída só é liberado quando a última cópia que a contém desaparece.', // 313f01c5
        'mnight.leftOut': '{n} itens que não são mensagens desta caixa de correio (links ou arquivos de outro proprietário) não estão na cópia.', // 3c65cd43
        'mnight.webmailFailed': 'Não foi possível ler os contatos e as configurações do webmail para a cópia mais recente; as mensagens estão nela.', // 311f1276
        'mnight.state.copying': 'Sendo copiada', // d7dc6a2f
        'mnight.state.queued': 'Aguardando a vez', // b18f18b6
        'mnight.state.done': 'Copiado', // 8d525e5f
        'mnight.state.none': 'Ainda não copiada', // 930155d9
        'mnight.state.failed': 'A última cópia falhou', // 7ddf3cd1
        'mnight.state.prerequisite': 'Não pode ser copiada agora', // 268ddffa
        'mnight.state.unknown': 'Resultado desconhecido', // bbedb0a3
        'mnight.detail': 'Detalhe técnico', // d635f31f
        'mnight.retry.at': 'Uma nova tentativa é feita por si só em {date}; as cópias anteriores permanecem.', // 386b9985
        'mnight.retry.night': 'Uma nova tentativa é feita por si só na próxima noite; as cópias anteriores permanecem.', // 615e6e1d
        'mnight.paused.title': 'Nenhuma caixa de correio pode ser copiada no momento', // 91324924
        'mnight.paused.then': 'Uma nova tentativa é feita por si só em {date}. As cópias já guardadas permanecem; o e-mail não é afetado.', // 373b7650
        'mnight.paused.thenNow': 'Uma nova tentativa está sendo feita agora. As cópias já guardadas permanecem; o e-mail não é afetado.', // 2aa72ed2
        'mnight.why.disk_low': 'Há menos de 2 GB livres no disco que guarda os e-mails. Um disco cheio interromperia o e-mail, por isso nenhuma cópia é feita; as cópias mais antigas já foram excluídas, restando as três mais recentes de cada caixa de correio.', // 02fb9f73
        'mnight.next.disk_low': 'Libere espaço no disco. “Restos de exclusões”, em Manutenção, pode ser excluído imediatamente, assim como todas as cópias, exceto a mais recente, na página “Backups de e-mail”. Excluir e-mails por si só não libera espaço enquanto uma cópia ainda os contém.', // 1dc91333
        'mnight.why.files_low': 'O disco que guarda os e-mails quase não tem mais números de arquivo (inodes), por isso praticamente nenhum arquivo novo cabe. O e-mail pararia, por isso nenhuma cópia é feita; as cópias mais antigas já foram excluídas, restando as três mais recentes de cada caixa de correio.', // 6cc0bb21
        'mnight.next.files_low': 'Exclua pastas com um número muito grande de arquivos pequenos que não são mais necessários, ou todas as cópias, exceto a mais recente, na página “Backups de e-mail”.', // 5da2f403
        'mnight.why.other_mailbox': 'As cópias sob o número desta caixa de correio pertencem a outra caixa de correio, porque os dados do painel foram restabelecidos em um estado anterior. Nada é copiado, para que os e-mails de duas caixas de correio nunca se misturem.', // 2db9395b
        'mnight.next.other_mailbox': 'O administrador passa a pasta indicada no detalhe técnico para outro lugar; as cópias então começam por si sós.', // e0d14c64
        'mnight.why.no_hard_links': 'O sistema de arquivos que guarda os e-mails não consegue dar a um arquivo um segundo nome (hard link), de que as cópias precisam para não ocupar o espaço duas vezes.', // 362c5ef9
        'mnight.next.no_hard_links': 'Mantenha a pasta de e-mails em um sistema de arquivos com hard links, como ext4 ou XFS.', // 94a9493e
        'mnight.why.store_unsupported': 'O programa que guarda os e-mails neste servidor não é um do qual estas cópias possam ser feitas, ou não há servidor de e-mail instalado.', // a4afa5d4
        'mnight.next.store_unsupported': 'Instale o servidor de e-mail em Componentes ou faça as cópias com uma ferramenta sua.', // 06279c73
        'mnight.why.other_file_system': 'A pasta desta caixa de correio está em um disco diferente do dos outros e-mails, por isso as mensagens dela não podem ser copiadas sem ocupar o espaço duas vezes.', // 60b3d235
        'mnight.next.other_file_system': 'O administrador recoloca a pasta da caixa de correio no disco da pasta de e-mails.', // 44c85220
        'mnight.why.folder_missing': 'A pasta da caixa de correio não está no disco, embora ela tenha sido copiada antes. As cópias anteriores são mantidas como estão.', // d32dcdab
        'mnight.next.folder_missing': 'O administrador verifica o que aconteceu com a pasta.', // 7cd36050
        'mnight.why.unsafe_folder': 'A pasta da caixa de correio é um link ou não é uma pasta. Links nunca são seguidos.', // b2eb91b4
        'mnight.next.unsafe_folder': 'O administrador coloca uma pasta de verdade no lugar dela.', // a9901b6f
        'mnight.why.mailbox_busy': 'A caixa de correio mudou o tempo todo, por exemplo porque e-mails estão sendo copiados para ela.', // d2199680
        'mnight.next.mailbox_busy': 'Não é preciso fazer nada; ela é copiada quando parar de mudar.', // 4e3046b5
        'mnight.why.too_many_messages': 'A caixa de correio contém mais de 2 milhões de mensagens, o máximo que uma cópia comporta.', // 8cdd191b
        'mnight.next.too_many_messages': 'Passe mensagens antigas da caixa de correio para outro lugar ou exclua-as.', // 66f6bd4d
        'mnight.why.too_many_folders': 'A caixa de correio tem mais de 2.000 pastas, o máximo que uma cópia comporta.', // 9fe1e564
        'mnight.next.too_many_folders': 'Exclua as pastas da caixa de correio que não são mais necessárias.', // c53d226d
        'mnight.why.time_limit': 'A cópia demorou mais de 20 minutos e foi encerrada.', // 020b3253
        'mnight.next.time_limit': 'Se isso acontecer todas as noites, o administrador verifica o quanto o disco está ocupado.', // cc0db49d
        'mnight.why.busy': 'Outra caixa de correio estava sendo copiada nesse momento.', // cd53a1f3
        'mnight.next.busy': 'Não é preciso fazer nada.', // 9a25ed07
        'mnight.why.unanswered': 'Nenhuma resposta veio do serviço do próprio servidor, por isso não se sabe se a cópia foi feita.', // 6a5c62b7
        'mnight.next.unanswered': 'Não é preciso fazer nada; a próxima tentativa verifica o que existe.', // 1c83adec
        'mnight.why.copy_failed': 'Não foi possível fazer a cópia.', // 65f79259
        'mnight.next.copy_failed': 'Se falhar todas as noites, o administrador consulta o detalhe técnico.', // 251c94bb
        'mnight.why.invalid': 'O endereço da caixa de correio não é um para o qual o servidor de e-mail guarda e-mails.', // db7eacf4
        'mnight.next.invalid': 'O administrador consulta o detalhe técnico.', // 79dad04a
        'mnight.thin.button': 'Excluir todas as cópias, exceto a mais recente…', // 6a155a3e
        'mnight.thin.title': 'Excluir todas as cópias, exceto a mais recente?', // 37d0f877
        'mnight.thin.message': 'De cada caixa de correio, fica somente a cópia mais recente. Isto não pode ser desfeito. Os e-mails nas caixas de correio não são tocados, e as cópias voltam a ser feitas assim que houver espaço no disco.', // cfec0fe6
        'mnight.thin.lost': 'Cópias mais antigas: {n}, com todas as mensagens que só elas ainda contêm', // c99804c3
        'mnight.thin.size': 'Todas as cópias juntas ocupam por si mesmas {size} do disco', // 38fab7c8
        'mnight.thin.sizeAtLeast': 'Todas as cópias juntas ocupam por si mesmas pelo menos {size} do disco', // 063a59eb
        'mnight.thin.confirm': 'Excluir cópias mais antigas', // 2a207692
        'mnight.thin.progress': 'Excluindo as cópias mais antigas', // 5c05e8da
        'mnight.thin.step': 'Cópias excluídas: {n}', // c7ad8b7b
        'mnight.thin.done': 'Cópias mais antigas excluídas: {n}', // e78f700c
        'mnight.thin.unfinished': 'Cópias excluídas: {n}. Em {failed} caixas de correio, não foi possível excluir todas; clique no botão novamente. Se isso se repetir, o log do próprio servidor informa o motivo.', // 7aae8c90
        'mnight.thin.running': 'As cópias mais antigas estão sendo excluídas agora; {n} até o momento. Esta página acompanha por si só.', // 7f212f93
        'mnight.thin.failed': 'Nenhuma cópia foi excluída.', // 8940ab02
        'mnight.keep.title': 'Noites guardadas', // 5f87be1f
        'mnight.keep.label': 'Noites guardadas para cada caixa de correio', // 619158da
        'mnight.keep.hint': 'De {min} a {max}. Um número menor exclui as cópias mais antigas de uma caixa de correio na próxima vez que ela for copiada.', // 2d4d5971
        'mnight.keep.invalid': 'Digite um número de {min} a {max}.', // 73194fd4
        'mnight.keep.failed': 'O número não foi salvo.', // 648c4788
        'mnight.server.title': 'Este servidor', // 524e9b69
        'mnight.server.none': 'Ainda não há caixa de correio neste servidor. Uma nova caixa de correio é copiada a partir da próxima noite.', // a45b9ee4
        'mnight.server.copied': 'Caixas de correio com uma cópia: {copied} de {mailboxes}', // 4fb86f85
        'mnight.server.size': 'Cópias: {copies}; elas ocupam por si mesmas {size} no disco', // 7b464baf
        'mnight.server.sizeAtLeast': 'Cópias: {copies}; elas ocupam por si mesmas pelo menos {size} no disco', // 2164ad0a
        'mnight.server.last': 'A última noite terminou em {date}.', // 72beefff
        'mnight.server.never': 'Nenhuma noite foi concluída ainda.', // bbe294ae
        'mnight.server.progress': 'Esta noite: {done} de {mailboxes} concluídas', // 0adef70d
        'mnight.server.current': 'agora {address}', // e40780be
        'mnight.server.deleted': 'As cópias de caixas de correio e domínios excluídos são listadas em Manutenção, “Restos de exclusões”, e são excluídas junto com eles.', // 885b8aa3
        'mnight.problems.title': 'Sem uma nova cópia', // 5ef99e6d
        'mnight.problems.none': 'A última tentativa fez uma cópia de todas as caixas de correio previstas.', // b1d97928
        'mnight.problems.more': 'Só são mostradas as primeiras {n}.', // 07fa2df9
        'mnight.problems.newest': 'Cópia mais recente: {date}', // 53dafb11
        'mnight.problems.open': 'Abrir o domínio', // 840b4fd9
        'err.MAIL_NIGHT_NO_MAILBOX': 'Este domínio não tem caixa de correio para copiar. Primeiro, crie uma em Contas.', // e4426f7f
        'err.MAIL_NIGHT_JUST_COPIED': 'Este botão foi clicado para todas as caixas de correio deste domínio na última hora. A tabela informa como cada uma terminou, e a página, quando é possível clicar novamente.', // 30d7f1da
        'err.MAIL_NIGHT_DISK_HAS_ROOM': 'O disco tem espaço novamente, por isso nenhuma cópia foi excluída.', // 200b69c1
        'err.MAIL_NIGHT_NIGHTS_INVALID': 'O número não foi salvo: digite um de {min} a {max}.', // 402701b9
    },
    mailOutgoing: {
        'mout.title': 'Limites dos e-mails enviados', // 7952ec1c
        'mout.desc': 'Para quantos destinatários cada caixa de correio, domínio e conta de hospedagem pode enviar por hora. Assim, a senha roubada de uma única caixa de correio não consegue colocar este servidor em listas de bloqueio de spam para todos os clientes. Se o limitador parar, os e-mails continuam fluindo.', // 5d4b8c7a
        'mout.enabled': 'Limitar os e-mails enviados', // d9eaaadc
        'mout.mailbox': 'Por caixa de correio', // e3bcf7a3
        'mout.domain': 'Por domínio', // 9f5ae34c
        'mout.subscription': 'Por conta de hospedagem', // f2a2f73d
        'mout.perHour': 'destinatários por hora', // 8cde1763
        'mout.zeroHint': 'Uma mensagem para 40 pessoas conta como 40. 0 significa nenhum limite nesse nível.', // 8adb58a6
        'mout.newMailbox': 'Uma nova caixa de correio, nas primeiras horas', // c0b36ccf
        'mout.newHours': 'Primeiras horas', // a94d6b7f
        'mout.spike': 'Parar uma caixa de correio que de repente envia muito mais do que o habitual', // 8b65df12
        'mout.spikeFactor': 'Vezes a hora normal dela', // d2873350
        'mout.spikeMinimum': 'E pelo menos (destinatários em uma hora)', // ac90a500
        'mout.refusalPause': 'Ou esta quantidade de recusas por limite em uma hora (0 = nunca)', // c57d2e59
        'mout.spikeHint': 'Uma caixa de correio parada ainda recebe e-mails. Ela só volta a enviar depois que a senha for alterada. O titular dela, o provedor e você são avisados imediatamente.', // 4fb0414a
        'mout.save': 'Salvar', // 1509f561
        'mout.confirmOn': 'Os limites são gravados no limitador (postfwd) e testados no servidor; depois disso, o Postfix o consulta para cada mensagem enviada de uma caixa de correio (portas 587 e 465). Se o limitador parar, os e-mails continuam fluindo.', // 3c52c2fe
        'mout.confirmOff': 'O Postfix deixa de consultar o limitador, por isso os e-mails enviados não são mais limitados. O postfwd continua instalado com as regras dele; remova-o em Componentes se não o quiser mais.', // b0b0161e
        'mout.progressTitle': 'Salvando os limites de e-mails enviados', // 5dd91493
        'mout.done': 'Salvo e em vigor.', // 4148d5e6
        'mout.savedOff': 'Salvo. Os e-mails enviados não são limitados.', // 2cfe0c0c
        'mout.counters': 'Os contadores são mantidos quando as regras mudam; reiniciar o postfwd recomeça a hora do zero.', // 59ecb092
        'mout.ubuntu': 'No Ubuntu, o postfwd vem do repositório universe, que não tem compromisso de segurança da Canonical sem o Ubuntu Pro.', // c38ac117
        'mout.state.on': 'Em vigor. O servidor contou uma mensagem de teste e recusou a seguinte, portanto os limites funcionam.', // 930db24d
        'mout.state.off': 'Recomendado: ative os limites de e-mails enviados, para que a senha roubada de uma única caixa de correio não coloque este servidor em listas de bloqueio de spam. Até que você faça isso, os e-mails são enviados exatamente como antes.', // 4d01719f
        'mout.state.notInstalled': 'O limitador (postfwd) não está instalado, por isso nada é limitado ainda. Os e-mails fluem como antes.', // 14b419a3
        'mout.state.install': 'Instalar o limitador', // c5ad12f4
        'mout.state.applying': 'O limitador está instalado; o servidor está adotando os limites agora. Esta linha muda por si só quando terminar.', // d5d66cf2
        'mout.state.owner': '{path} foi alterado no servidor, por isso o CelikPanel o mantém e não grava os limites. Para usar os limites do CelikPanel, passe suas próprias regras para outro lugar, exclua o arquivo e salve novamente.', // 258605bd
        'mout.state.ownerWiring': 'O Postfix já tem verificações próprias de fim de mensagem para o envio, definidas no servidor. O CelikPanel as mantém e não adiciona o limite ali.', // d2e14d30
        'mout.state.failed': 'O servidor não aceitou os limites: {detail} Os e-mails continuam fluindo sem o limite. Corrija a causa e salve novamente; uma nova tentativa também é feita em até 30 minutos.', // 8f3351e7
        'mout.state.busy': 'Outra alteração do e-mail estava em andamento. Uma nova tentativa é feita em até cinco minutos; você não precisa fazer nada.', // 8ee3bd1d
        'mout.state.noSending': 'O envio de e-mails (portas 587 e 465) ainda não está configurado neste servidor. Configure primeiro o servidor de e-mail; os limites vêm em seguida.', // 83127991
        'mout.state.noPostfix': 'Nenhum servidor de e-mail (Postfix) está instalado, por isso não há e-mails enviados para limitar.', // 4eb7e297
        'mout.state.unknown': 'Não foi possível consultar o servidor agora. As configurações são mantidas e verificadas novamente em até cinco minutos.', // 7759e57c
        'mout.state.pending': 'Salvo. O servidor adota os limites em alguns minutos.', // c6e07daf
        'opstep.mailOutgoing.save': 'Salvando as configurações', // b8ed56d2
        'opstep.mailOutgoing.apply': 'Gravando as regras do limitador e testando-as no servidor', // 92bc5a5a
        'mout.paused.title': 'Parado por segurança', // 1a23ee45
        'mout.paused.reason.spike': 'enviou muito mais do que na hora normal dela', // 35d62a77
        'mout.paused.reason.refusals': 'o limite por hora dela recusou muitas mensagens', // fba045e7
        'mout.paused.reason.manual': 'parada manualmente', // 8bb5a8eb
        'mout.paused.next': 'Próximo passo: altere a senha da caixa de correio. O envio é reaberto em até um minuto.', // 756776ae
        'mout.paused.nextManual': 'Parada manualmente: uma alteração de senha não a reabre; quem a parou a reabre.', // 77f965e9
        'mout.paused.open': 'Abrir a caixa de correio', // 95f1aba8
        'mout.report.title': 'Quem enviou e-mails', // 15a853de
        'mout.report.days1': 'Últimas 24 horas', // 5c37cf8f
        'mout.report.days7': 'Últimos 7 dias', // 0603deca
        'mout.report.days30': 'Últimos 30 dias', // f8f03fb4
        'mout.report.mailbox': 'Caixa de correio', // 0a461c04
        'mout.report.recipients': 'Destinatários', // 1e8568a8
        'mout.report.messages': 'Mensagens', // 04d7b483
        'mout.report.limit': 'Recusadas pelo limite', // b0196973
        'mout.report.paused': 'Recusadas enquanto parada', // 11678847
        'mout.report.mismatch': 'Remetente errado', // a5f1e62b
        'mout.report.empty': 'Nenhum e-mail foi enviado de caixas de correio neste período.', // fd92ddb6
        'mout.report.mismatchHint': 'Remetente errado: o endereço de remetente da mensagem não era o da caixa de correio que entrou, por isso o Postfix a recusou. Esta verificação está ativada desde que o envio de e-mails foi configurado.', // 8c704532
        'mout.report.reading': 'Lendo quem enviou e-mails…', // 4d7c85ab
        'mout.report.failed': 'Não foi possível ler quem enviou e-mails.', // 13792d6a
        'mout.plans.title': 'Limites de e-mail dos planos de hospedagem', // 9da759d8
        'mout.plans.desc': 'Em branco significa o valor do servidor. O valor da caixa de correio é o máximo que um cliente pode escolher para uma caixa de correio (0 = qualquer um, também sem limite). A maior caixa de correio é o limite de tamanho que um cliente pode dar a uma caixa de correio.', // c8bf1297
        'mout.plans.plan': 'Plano', // fa8ed0bd
        'mout.plans.size': 'Maior caixa de correio (GB)', // 177f33db
        'mout.plans.none': 'Ainda não há planos de hospedagem.', // f06d8b63
        'mout.plans.saved': 'Plano {name} salvo.', // 915abe6d
        'mout.reading': 'Lendo os limites de e-mails enviados…', // 12b15d76
        'mout.failed': 'Não foi possível ler os limites de e-mails enviados.', // 96055a14
        'mout.dom.offAdmin': 'Os limites de envio estão desativados neste servidor.', // e757acc3
        'mout.dom.notEnforcedAdmin': 'Os limites de envio não estão em vigor neste servidor no momento. “Configurações do servidor de e-mail” informa o motivo e o que fazer.', // 96302a1f
        'mout.dom.pending': 'Os limites de envio estão sendo configurados neste servidor; eles passam a valer em alguns minutos.', // 72fd05f4
        'mout.dom.openSettings': 'Abrir Configurações do servidor de e-mail', // bb8e7424
        'mout.dom.mode.default': 'Padrão ({n} por hora)', // 6e4cebcb
        'mout.dom.mode.defaultNone': 'Padrão (sem limite)', // ead9afce
        'mout.dom.mode.custom': 'Personalizado', // 494ca78f
        'mout.dom.mode.unlimited': 'Sem limite', // f7fcff0d
        'mout.dom.ceiling': 'Este plano de hospedagem permite no máximo {n} por hora para uma caixa de correio.', // b681663b
        'mout.dom.paused': 'Envio parado por segurança ({reason}). O recebimento continua funcionando. Altere a senha para voltar a enviar.', // 4e178490
        'mout.dom.pausedManual.manager': 'O envio foi parado manualmente por um administrador ou revendedor. O recebimento continua funcionando. Uma alteração de senha não o reabre; quem o parou o reabre.', // fc4a250b
        'mout.dom.pausedManual.customer': 'O envio foi parado manualmente pelo seu provedor. O recebimento continua funcionando. Uma alteração de senha não o reabre; peça ao seu provedor que o reabra.', // a5fc17c0
        'mout.dom.changePassword': 'Alterar senha', // 3f9c991f
        'mout.dom.saved': 'Salvo e em vigor.', // 4148d5e6
        'mout.dom.savedPending': 'Salvo. O servidor o adota em alguns minutos.', // 9d00675c
        'mout.dom.invalid': 'O limite por hora deve ser um número inteiro de 1 a {max}.', // cc05fbc9
        'mout.row.limit': 'No máximo {n} destinatários por hora', // 2e845ba4
        'mout.row.none': 'Sem limite de envio', // d7628ec7
        'mout.row.new': 'Nova caixa de correio: no máximo {n} destinatários por hora até {time}', // e00ad774
        'mout.row.hour': '{n} nesta hora', // 09b359c3
        'mout.row.refused': '{n} recusadas nos últimos 7 dias', // e987b149
        'mout.near.domain': 'Este domínio enviou para {used} dos {limit} destinatários dele nesta hora.', // 72b81c21
        'mout.near.domainFull': 'Este domínio atingiu o limite de {limit} destinatários nesta hora; os e-mails dele são recusados até o fim da hora.', // f0735cdc
        'mout.near.account': 'A conta de hospedagem enviou para {used} dos {limit} destinatários dela nesta hora.', // 17c4e1c9
        'mout.near.accountFull': 'A conta de hospedagem atingiu o limite de {limit} destinatários nesta hora; os e-mails dela são recusados até o fim da hora.', // 376843c5
        'mout.near.domainRefused': 'Recusadas pelo limite por hora do domínio nos últimos 7 dias: {n}.', // 67d5db68
        'mout.near.accountRefused': 'Recusadas pelo limite por hora da conta de hospedagem nos últimos 7 dias: {n}.', // 19b830ca
        'mout.near.next': 'Espere até o fim da hora; se for necessário um limite maior, fale com seu provedor.', // 073e74c2
        'mout.near.nextAdmin': 'Espere até o fim da hora ou aumente o limite por hora do plano.', // 8730fe68
        'mout.near.openPlans': 'Abrir os limites de e-mail dos planos', // 56ee8552
        'mout.dlg.title': 'Limite de envio', // 68d8bcc1
        'mout.dlg.label': 'Limite por hora', // 03150596
        'mout.dlg.now': 'Agora: {line}.', // 434004c0
        'mout.dlg.gone': 'Esta caixa de correio não está mais na lista, por isso o limite dela não pode ser alterado aqui.', // 1b3eb90a
        'mdl.title': 'Uma mensagem chegou?', // e2ec42a0
        'mdl.desc': 'O que aconteceu com os e-mails deste domínio nos últimos 7 dias, lido do log do próprio servidor de e-mail. Digite um endereço (o seu ou o do outro lado) ou deixe em branco para ver as mensagens mais recentes.', // 57665b9d
        'mdl.placeholder': 'name@example.com', // 7b17fb0b
        'mdl.search': 'Consultar', // 504101bc
        'mdl.reading': 'Lendo o log de e-mail…', // 9ffc67e5
        'mdl.failed': 'Não foi possível ler o log de e-mail.', // 30ddf7b9
        'mdl.none': 'Nenhuma mensagem deste domínio ou para ele corresponde à busca nos últimos {days} dias.', // 87285cbd
        'mdl.toMailbox': 'para a caixa de correio', // 804384dd
        'mdl.status.sent': 'Entregue', // 90611565
        'mdl.status.deferred': 'Aguardando: o servidor de destino ainda não a aceitou; o servidor de e-mail tenta novamente por si só', // d09733f9
        'mdl.status.bounced': 'Não entregue: o servidor de destino a recusou; o remetente recebeu um aviso', // b8810fc9
        'mdl.status.expired': 'Não entregue: não foi possível alcançar o servidor de destino durante dias; o remetente recebeu um aviso', // 5dd12d93
        'mdl.status.refused': 'Recusada antes de ser aceita (o servidor do remetente recebeu o motivo)', // 95deb13c
        'mdl.status.dropped': 'Descartada: um filtro de e-mail a parou (é o que acontece com uma mensagem com vírus criada neste servidor); não foi entregue a ninguém e nenhum aviso foi enviado', // 45d773de
        'mdl.status.queued': 'Aceita, ainda sem resultado', // c32660d4
    },
    mailRemote: {
        'mrem.note.reading': 'Lendo se os e-mails também são guardados fora deste servidor…', // 0d440ed0
        'mrem.note.unread': 'Não foi possível ler se os e-mails também são guardados fora deste servidor. Nada foi alterado.', // 5aec16a0
        'mrem.note.add': 'Adicionar local remoto…', // 70bb1e33
        'mrem.note.open': 'Cópia remota…', // 40257e0d
        'mrem.note.current': 'Uma cópia dos e-mails também é guardada fora deste servidor, em {place}: {current} de {covered} caixas de correio estão atualizadas lá.', // 3cc0d0d8
        'mrem.note.none': 'As novas caixas de correio também são copiadas para fora deste servidor, para {place}.', // c2a316b5
        'mrem.note.waiting': 'Os e-mails estão sendo copiados para {place}. Atualizadas lá: {current} de {covered} caixas de correio. A primeira cópia envia tudo e pode demorar.', // d710932c
        'mrem.note.late': 'Em {late} de {covered} caixas de correio, nenhuma cópia chegou a {place} há dois dias ou mais. As cópias noturnas neste servidor são feitas como de costume.', // fb8c327a
        'mrem.note.problem': 'Algumas caixas de correio não podem ser copiadas para {place} agora. Atualizadas lá: {current} de {covered}.', // 31c98544
        'mrem.note.kept': 'Uma cópia dos e-mails também é guardada fora deste servidor, em {place}: {current} de {covered} caixas de correio estão atualizadas lá. Em algumas delas, as cópias antigas não estão sendo limpas; “Cópia remota” informa o motivo.', // 549258d0
        'mrem.note.earlier': 'Os e-mails não estão sendo copiados para fora deste servidor: eles iam para um local do titular anterior, que este domínio não pode mais usar. Escolha outro local em “Cópia remota”.', // 1ec0d258
        'mrem.earlier': 'um local do titular anterior', // 3d575e04
        'mrem.ask.title': 'Os e-mails também devem ir para “{place}”?', // 7ccb88b4
        'mrem.ask.why': 'Os backups do site já são enviados para lá, os e-mails não. Os e-mails somam {size} em {n} caixas de correio.', // 787e18bf
        'mrem.ask.whyUnknown': 'Os backups do site já são enviados para lá, os e-mails não. Os e-mails estão em {n} caixas de correio; não se sabe o tamanho deles agora.', // 10e2da27
        'mrem.ask.then': 'Nada é enviado até que você ative isto.', // 3f4e5ed3
        'mrem.ask.yes': 'Ver e ativar…', // 3d0cddbe
        'mrem.ask.no': 'Não, somente neste servidor', // 2129d42a
        'mrem.ask.noDone': 'Os e-mails ficam somente neste servidor. Você pode ativar a cópia remota a qualquer momento.', // c2b18fbf
        'mrem.title': 'Cópia remota dos e-mails', // 0dde115f
        'mrem.back': 'Voltar aos backups de e-mail', // c781c35b
        'mrem.intro': 'Uma vez por dia, depois da noite, a cópia mais recente de cada caixa de correio é criptografada e enviada para um local fora deste servidor. Só é enviado o que é novo.', // 6907da42
        'mrem.engine': 'Quem faz isso é o programa {program}. Ele é instalado dos pacotes do próprio sistema quando você ativa a cópia remota.', // 25ea758e
        'mrem.engineReady': 'Quem faz isso é o programa {program} {version}, instalado dos pacotes do próprio sistema.', // f8c97a87
        'mrem.reading': 'Lendo as cópias remotas…', // 68c47875
        'mrem.unread': 'Não foi possível ler as cópias remotas. Nada foi alterado; o envio continua por si só.', // 3442d35f
        'mrem.engine.installing': 'O programa que envia as cópias está sendo instalado', // c4b33182
        'mrem.engine.installingThen': 'As primeiras cópias são enviadas logo em seguida. Esta página acompanha por si só; você pode sair dela.', // a91058d7
        'mrem.engine.unsupported': 'Este sistema não pode enviar cópias de e-mails para um local remoto', // 60b0cba2
        'mrem.engine.missing': 'Nenhum e-mail está sendo enviado para o local remoto', // debdf826
        'mrem.engine.then': 'As cópias noturnas neste servidor e o e-mail em si não são afetados.', // 092d2e63
        'mrem.engine.again': 'Instalar novamente', // 64b00681
        'mrem.engine.againFailed': 'A instalação não foi iniciada.', // f2f08e7d
        'mrem.detail': 'Detalhe técnico', // d635f31f
        'mrem.where': 'Para onde vão os e-mails', // 51c9b096
        'mrem.every': 'O administrador envia os e-mails de todos os domínios para “{place}”, incluindo este. Guardadas lá: {daily} cópias diárias e {weekly} semanais.', // 6de76239
        'mrem.held': 'O administrador escolheu “{place}” para os e-mails deste domínio. Só o administrador pode mudar isso.', // 898f83a3
        'mrem.on': 'Enviar uma cópia dos e-mails deste domínio para um local remoto', // ba43c7e3
        'mrem.onToo': 'Enviar também uma cópia para um local escolhido aqui', // 1ce22968
        'mrem.onServer': 'Enviar uma cópia dos e-mails de todos os domínios para um local remoto', // 65a6308e
        'mrem.place': 'Local remoto', // 25ecfa63
        'mrem.keepHint': 'Uma cópia mais antiga só é excluída lá depois que uma mais nova chegou e as cópias foram consideradas íntegras.', // dd25e3cb
        'mrem.keepLarger': 'O administrador também envia estes e-mails para o mesmo local: de cada tipo, vale o número maior.', // 52a13bad
        'mrem.placeChanged': 'O que foi enviado para “{place}” permanece lá e está listado abaixo.', // be75010b
        'mrem.saveFailed': 'A cópia remota não foi alterada.', // 512f047a
        'mrem.noPlace': 'Ainda não é possível escolher um local remoto', // b587a37a
        'mrem.noPlace.admin': 'Adicione um armazenamento fora deste servidor em Configurações, Backups remotos: um armazenamento S3 ou um servidor SFTP. Depois, volte aqui.', // e464f8a0
        'mrem.noPlace.own': 'Adicione um local seu em Minha conta ou peça ao seu provedor que ofereça um. Depois, volte aqui.', // f341598d
        'mrem.pass.title': 'A frase secreta de “{place}”', // a2431b6f
        'mrem.pass.why': 'As cópias são criptografadas com esta frase secreta antes de serem enviadas. Sem ela, ninguém pode abri-las, nem mesmo nós.', // 584f9a96
        'mrem.pass.keep': 'Anote-a fora deste servidor. Se este servidor se perder, você precisa dela para abrir as cópias.', // f483b905
        'mrem.pass.other': 'Ela está com quem adicionou este local: o administrador do servidor ou seu provedor. Peça que a guarde fora deste servidor.', // 57bf31a5
        'mrem.pass.show': 'Mostrar a frase secreta…', // 83089305
        'mrem.pass.ask': 'Digite a senha da sua conta. O fato de a frase secreta ter sido mostrada é registrado no log de atividades.', // 1bed23b3
        'mrem.pass.password': 'Sua senha', // bbda702b
        'mrem.pass.code': 'Código do seu aplicativo de autenticação', // a7aa567d
        'mrem.pass.confirm': 'Mostrar', // 0df6f1ca
        'mrem.pass.failed': 'A frase secreta não foi mostrada.', // 408f9279
        'mrem.pass.copied': 'Copiado', // 8d525e5f
        'mrem.pass.copyFailed': 'Não foi possível copiar: selecione a frase secreta e copie-a manualmente.', // f243b27c
        'mrem.pass.close': 'Fechar', // 7d9eb7ac
        'mrem.boxes': 'Caixas de correio', // b23105d5
        'mrem.boxesServer': 'Caixas de correio que requerem atenção', // 4994985c
        'mrem.boxesNone': 'Nenhuma caixa de correio requer atenção.', // b54019a7
        'mrem.count': 'Atualizadas lá: {current} de {covered} caixas de correio', // a0df3452
        'mrem.countLate': '{late} sem uma nova cópia há dois dias ou mais', // 67e58da0
        'mrem.more': 'Só são mostradas as primeiras {n}.', // 07fa2df9
        'mrem.now': 'Agora: {address}, {work}', // 792b5b6c
        'mrem.copies': 'Cópias lá: {n}; a mais recente é de {newest}, a mais antiga, de {oldest}', // d07a6264
        'mrem.copiesOne': 'Cópias lá: 1, de {newest}', // 7487b67c
        'mrem.noCopies': 'Ainda não há cópia lá', // 1b6f0379
        'mrem.since': 'Nenhuma cópia nova desde {date}.', // ba3831d5
        'mrem.retry': 'Uma nova tentativa é feita por si só em {date}.', // b16af102
        'mrem.who.place': 'Quem gerencia o local “{place}”', // 85ddc288
        'mrem.who.mail': 'Quem gerencia o e-mail deste domínio', // d164a4d8
        'mrem.state.current': 'Atualizada lá', // 37835f2a
        'mrem.state.waiting': 'Aguardando a vez', // b18f18b6
        'mrem.state.kept': 'A cópia mais recente foi enviada', // 1fdd8bc6
        'mrem.kept': 'As cópias antigas de lá não estão sendo limpas.', // 3360e051
        'mrem.silent': 'O local não responde desde {date}.', // 7078c3ba
        'mrem.silentNext': 'Você não precisa fazer nada aqui: o trabalho continua por si só quando ele voltar a responder. Se continuar assim, quem gerencia o local verifica se ele está em execução e pode ser alcançado.', // 7c0fa78d
        'mrem.state.failed': 'Não enviada', // cd5f943d
        'mrem.state.prerequisite': 'Não pode ser enviada agora', // dc731b23
        'mrem.state.unknown': 'Resultado desconhecido', // bbedb0a3
        'mrem.work.create': 'o lugar dela está sendo preparado', // 5709e94e
        'mrem.work.send': 'em envio', // 382abe60
        'mrem.work.keep': 'as cópias antigas estão sendo limpas', // f2c8cfa7
        'mrem.work.check': 'as cópias estão sendo verificadas', // 20facf8c
        'mrem.work.other': 'em processamento', // 18920a33
        'mrem.workOf': '{done} de {total}', // e7a467ec
        'mrem.send': 'Enviar agora', // 58803287
        'mrem.sendHint': 'Envia a cópia noturna mais recente de cada caixa de correio que ainda não está lá. Para incluir os e-mails de hoje, clique primeiro em “Fazer backup agora” na página anterior.', // 4bbf51d9
        'mrem.sendDone': 'As caixas de correio aguardam a vez; esta página acompanha por si só.', // c513063e
        'mrem.sendFailed': 'Nada foi enviado.', // 1805798d
        'mrem.renew': 'Iniciar novo repositório…', // 572f3b85
        'mrem.renew.title': 'Iniciar um novo repositório para {address}?', // 5a7aff8b
        'mrem.renew.message': 'Um novo repositório é criado em “{place}”, e a caixa de correio inteira é enviada mais uma vez.', // 6f52d8cb
        'mrem.renew.kept': 'O repositório antigo e as cópias dele permanecem lá. Você pode excluí-los abaixo.', // 07a6b60c
        'mrem.renew.confirm': 'Iniciar novo repositório', // 19e77d65
        'mrem.renew.done': 'O novo repositório é criado na próxima vez da caixa de correio', // e1cfa7da
        'mrem.renew.failed': 'Nenhum repositório novo foi iniciado.', // 5ce0a713
        'mrem.over': 'Excluir lá e recomeçar…', // 4c728fac
        'mrem.over.title': 'Excluir o repositório de {address} em “{place}” e recomeçar?', // b04ae630
        'mrem.over.message': 'O arquivo de configurações de lá está vazio, por isso as cópias não podem ser abertas. A pasta da caixa de correio no local é excluída quando chega a vez dela; depois, a caixa de correio inteira é enviada mais uma vez para um novo repositório.', // d2bcc830
        'mrem.over.lost': 'Cópias lá: {n}. Depois disso, elas não podem ser recuperadas, mesmo que o arquivo de configurações seja encontrado', // 648d80b5
        'mrem.over.kept': 'As cópias de todas as outras caixas de correio no local', // 909bc1a6
        'mrem.over.confirm': 'Excluir e recomeçar', // 78b2102c
        'mrem.over.done': 'O repositório é excluído na próxima vez da caixa de correio e recomeçado; esta página acompanha por si só', // 1f4dcd51
        'mrem.own': 'Este servidor continua lá…', // 58b97e8b
        'mrem.own.hint': 'Algumas das cópias de lá não foram enviadas por este servidor. Se nenhum outro servidor as usa, elas podem passar a contar como deste servidor; então as antigas voltam a ser limpas e podem ser excluídas aqui.', // b4b391a5
        'mrem.own.title': 'Este servidor deve continuar com as cópias de lá?', // c4e851b9
        'mrem.own.message': 'A partir daí, todas as cópias de lá contam como deste servidor, para todas as caixas de correio desta página. Para não perder nenhuma delas, inicie um novo repositório.', // 0e21d047
        'mrem.own.first': 'Certifique-se de que nenhum outro servidor envia mais para lá: desative a cópia remota no outro ou inicie um novo repositório nele.', // 47bdef5f
        'mrem.own.lostDay': 'De várias cópias de um mesmo dia, todas menos a última, seja qual for o servidor que a enviou', // cf7ef6ba
        'mrem.own.lostOld': 'As cópias além dos dias e semanas definidos acima, depois do próximo envio', // 73f17ce1
        'mrem.own.confirm': 'Este servidor continua', // 053b94f7
        'mrem.own.done': 'As cópias de lá agora contam como deste servidor', // 23c16b1b
        'mrem.own.failed': 'Nada foi alterado.', // 54ca5460
        'mrem.left': 'Cópias que permanecem lá', // eb65f78a
        'mrem.leftHint': 'Nada mais é enviado para elas. Elas permanecem até que você as exclua.', // d2144c85
        'mrem.left.deleted': 'A caixa de correio foi excluída', // 476e77a3
        'mrem.left.retired': 'Um repositório mais novo tomou o lugar dele', // e8f3d174
        'mrem.left.off': 'O envio para lá está desativado', // 3456f5ad
        'mrem.left.removing': 'Sendo excluídas lá', // 616674bb
        'mrem.left.remove': 'Excluir lá…', // 29a94897
        'mrem.left.title': 'Excluir as cópias de {address} em “{place}”?', // 519d78c6
        'mrem.left.message': 'Isso não pode ser desfeito.', // b545dd16
        'mrem.left.lost': 'Cópias lá: {n}, com todas as mensagens que só estão nelas', // faf20db8
        'mrem.left.kept': 'A caixa de correio e as cópias noturnas neste servidor', // f34a38de
        'mrem.left.keptDeleted': 'O que ainda está neste servidor', // ef7dce71
        'mrem.left.confirm': 'Excluir as cópias', // cee6b6ca
        'mrem.left.done': 'As cópias são excluídas quando chega a vez delas; esta página acompanha por si só', // a720a843
        'mrem.left.failed': 'Nada foi excluído.', // eda0cd63
        'mrem.left.foreign': 'Algumas destas cópias não foram enviadas por este servidor. Elas não são excluídas daqui.', // cc020cfc
        'mrem.unlist': 'Tirar da lista…', // 0b4784ac
        'mrem.unlist.title': 'Tirar desta lista as cópias de {address} em “{place}”?', // 10c4f894
        'mrem.unlist.foreign': 'Algumas das cópias de lá não foram enviadas por este servidor. Só esta linha desaparece; nada é excluído no local.', // 7c052798
        'mrem.unlist.shared': 'Outro local remoto adicionado aqui leva ao mesmo armazenamento e usa as mesmas cópias. Só esta linha desaparece; nada é excluído lá.', // ecbec868
        'mrem.unlist.kept': 'Todas as {n} cópias de lá', // 2bf5244f
        'mrem.unlist.confirm': 'Tirar da lista', // 7b4c6a5c
        'mrem.unlist.done': 'A linha desaparece quando chega a vez dela; esta página acompanha por si só', // 997bb1a8
        'mrem.unlist.failed': 'Nada foi alterado.', // 54ca5460
        'mrem.along': 'Enviar também os e-mails para lá', // d08ff597
        'mrem.alongHint': 'As caixas de correio são copiadas uma vez por dia e guardadas por tantos dias e semanas quanto acima. Você pode alterar isso depois em “Backups de e-mail”.', // d8a8654a
        'mrem.why.engine_missing': 'O programa que envia as cópias não está mais neste servidor.', // 9fbe8c72
        'mrem.next.engine_missing': 'Clique em “Instalar novamente” em Servidor, Backups de e-mail, Cópia remota.', // bbf52eff
        'mrem.why.engine_unsupported': 'O programa necessário para isto é antigo demais nos pacotes deste sistema ou não está neles.', // 62c21323
        'mrem.next.engine_unsupported': 'Funciona no Debian 13, no Ubuntu 26.04 e em versões posteriores: quando o servidor estiver em um deles, ative isto aqui.', // be28d5c8
        'mrem.why.engine_no_package': 'As fontes de pacotes do próprio sistema não oferecem o programa. O CelikPanel não o obtém de nenhum outro lugar.', // 87f57bf6
        'mrem.next.engine_no_package': 'Ative as fontes de pacotes oficiais do sistema (no Ubuntu, a parte “universe”) e clique em “Instalar novamente”.', // d4ca60c5
        'mrem.why.engine_install_failed': 'Não foi possível instalar o programa.', // cbcbe1d5
        'mrem.next.engine_install_failed': 'O detalhe técnico informa o motivo. Corrija-o e clique em “Instalar novamente”.', // 73c3e2c3
        'mrem.why.engine_box': 'Não foi possível iniciar o programa no espaço isolado em que ele trabalha.', // 9532f16f
        'mrem.next.engine_box': 'O detalhe técnico na página do administrador informa o motivo.', // f6b99d4a
        'mrem.why.engine_memory': 'O programa precisou de mais memória do que pode usar; no máximo, metade da memória do servidor.', // ab0cc354
        'mrem.next.engine_memory': 'Dê mais memória ao servidor ou limpe da caixa de correio os e-mails que não são mais necessários.', // b71c4cf5
        'mrem.why.engine_failed': 'O programa terminou com um erro.', // f37db234
        'mrem.next.engine_failed': 'Se isso acontecer todos os dias, o detalhe técnico na página do administrador informa o motivo.', // ac39ba62
        'mrem.why.engine_busy': 'Outra cópia estava sendo processada nesse momento.', // 8b918faf
        'mrem.next.engine_busy': 'Continua por si só.', // 34f24268
        'mrem.why.remote_no_local_copy': 'Esta caixa de correio ainda não tem cópia noturna neste servidor.', // dea1beb9
        'mrem.next.remote_no_local_copy': 'Ela é enviada depois da próxima noite.', // 896c1339
        'mrem.why.remote_copy_changed': 'A cópia noturna deu lugar a uma mais nova enquanto estava sendo enviada.', // d6ab69bc
        'mrem.next.remote_copy_changed': 'A mais nova é enviada por si só.', // 0be95c27
        'mrem.why.remote_store_missing': 'A pasta com as cópias desta caixa de correio não está mais no local, embora cópias tenham sido enviadas para lá.', // 80cabad7
        'mrem.next.remote_store_missing': 'Se ela foi mudada de lugar, recoloque-a. Se não existe mais, inicie um novo repositório.', // d3a413a1
        'mrem.why.remote_store_other': 'Na pasta desta caixa de correio há um repositório diferente do que este servidor criou.', // c2466da8
        'mrem.next.remote_store_other': 'Se ele foi substituído, recoloque o anterior. Caso contrário, inicie um novo repositório.', // 3b7fdd28
        'mrem.why.remote_passphrase': 'A frase secreta do local não abre as cópias de lá: ela foi alterada lá, fora do CelikPanel.', // d12588a7
        'mrem.next.remote_passphrase': 'Dê novamente às cópias a frase secreta do local; o guia mostra o comando. Se a outra não for conhecida, inicie um novo repositório; as cópias antigas não poderão mais ser abertas.', // 94186fc5
        'mrem.why.remote_store_locked': 'Outro programa bloqueou as cópias, por exemplo alguém que as abriu manualmente.', // 63701b82
        'mrem.next.remote_store_locked': 'Se ninguém estiver trabalhando com elas, retire o bloqueio; o guia mostra o comando. O CelikPanel nunca remove um bloqueio que não criou.', // a5f9d3f2
        'mrem.why.remote_store_damaged': 'Uma parte das cópias no local não pode mais ser lida. Até que isso seja resolvido, nada é adicionado lá.', // 41925e05
        'mrem.next.remote_store_damaged': 'Inicie um novo repositório, para que haja novamente uma cópia íntegra. Pergunte ao provedor de armazenamento o que aconteceu.', // 6e8989fa
        'mrem.why.remote_other_mailbox': 'O repositório nesta pasta pertence a outra caixa de correio.', // a165cef9
        'mrem.next.remote_other_mailbox': 'Inicie um novo repositório; o outro não é tocado.', // be0fa7db
        'mrem.why.remote_not_newest': 'Uma cópia de lá tem uma data posterior à da última enviada; provavelmente o relógio deste servidor esteve adiantado em algum momento. Até que essa data passe, nenhuma cópia mais antiga é excluída. O envio continua.', // 7eefa308
        'mrem.next.remote_not_newest': 'Verifique o relógio do servidor. Se a data estiver distante, inicie um novo repositório; o antigo permanece.', // 823c347e
        'mrem.why.remote_foreign_copies': 'Algumas das cópias de lá não foram enviadas por este servidor: um clone dele também envia para lá, ou este servidor foi restabelecido em um estado anterior. Por isso, nenhuma cópia mais antiga é excluída. O envio continua.', // 8bd6c48c
        'mrem.next.remote_foreign_copies': 'Se nenhum outro servidor as usa, clique em “Este servidor continua lá…”. Se outro vai continuar enviando para lá, inicie um novo repositório aqui.', // b75884eb
        'mrem.why.remote_store_too_large': 'A lista que o repositório do local mantém das próprias cópias passou dos 2 GB que este servidor reserva para ela.', // dbda3302
        'mrem.next.remote_store_too_large': 'Inicie um novo repositório; o antigo e as cópias dele permanecem lá.', // ed9ec68d
        'mrem.why.engine_disk_low': 'Há muito pouco espaço livre no disco deste servidor. Os últimos gigabytes ficam livres para os e-mails e as cópias noturnas.', // c3432b83
        'mrem.next.engine_disk_low': 'Libere espaço no disco. O envio então continua por si só; a recuperação de e-mails é iniciada novamente por você.', // 651044d7
        'mrem.why.remote_copy_gone': 'A cópia escolhida não está mais no local.', // 99261655
        'mrem.next.remote_copy_gone': 'Escolha outro dia.', // 4bf8910f
        'mrem.why.remote_time_limit': 'Demorou mais do que uma vez pode durar. O que chegou lá permanece.', // b76eb065
        'mrem.next.remote_time_limit': 'Continua na próxima vez.', // 5976212b
        'mrem.why.remote_stopped': 'Foi parado.', // 10c1ef24
        'mrem.next.remote_stopped': 'Continua na próxima vez.', // 5976212b
        'mrem.why.remote_interrupted': 'O painel ou o serviço do próprio servidor reiniciou nesse meio-tempo.', // 40e85a3a
        'mrem.next.remote_interrupted': 'É feito novamente por si só.', // c8d8516a
        'mrem.why.remote_no_new_night': 'Este servidor não faz uma nova cópia noturna da caixa de correio há dois dias, por isso não há nada novo para enviar.', // 02cee7d0
        'mrem.next.remote_no_new_night': 'A página “Backups de e-mail” informa por que a cópia da noite não foi feita.', // 3801aeaf
        'mrem.why.remote_waiting': 'A caixa de correio aguarda a vez há dois dias; as caixas de correio são enviadas uma após a outra.', // 4cb4721b
        'mrem.next.remote_waiting': 'Continua por si só. Se permanecer assim, a conexão com o local é lenta demais para tantos e-mails.', // 284a9ea1
        'mrem.why.remote_unchecked': 'A conexão com o local caiu enquanto algo estava sendo enviado ou limpo lá, por isso não é certo que tudo tenha chegado.', // 5c50c7b3
        'mrem.next.remote_unchecked': 'As cópias de lá são verificadas por si sós, e o que falta é enviado novamente.', // c8d7aa7a
        'mrem.why.remote_store_empty': 'O arquivo de configurações do repositório desta caixa de correio no local está vazio; isso acontece quando falta energia no local enquanto ele grava. Sem esse arquivo, as cópias de lá não podem ser abertas, nem mesmo com a frase secreta certa.', // 53120603
        'mrem.next.remote_store_empty': 'Pergunte a quem gerencia o local se o arquivo “config” da pasta da caixa de correio pode ser recuperado de um backup de lá; o envio então continua por si só. Se não puder, clique no botão abaixo: a caixa de correio é enviada mais uma vez para um novo repositório.', // 8c0ab973
        'mrem.why.DESTINATION_NOT_AVAILABLE': 'Este domínio não pode mais usar o local.', // 7634b35e
        'mrem.next.DESTINATION_NOT_AVAILABLE': 'Escolha outro local acima ou peça a quem o gerencia que volte a oferecê-lo.', // a16088df
        'mrem.why.other': 'Não foi possível enviar a cópia.', // 152c50a1
        'mrem.next.other': 'Uma nova tentativa é feita por si só. Se continuar assim, o detalhe técnico na página do administrador informa o motivo.', // 67d400df
    },
    mailboxConnection: {
        'mconn.lead': 'O que um programa de e-mail (Outlook, Thunderbird, Apple Mail, um celular) precisa para adicionar esta caixa de correio.', // a9a6c5ba
        'mconn.incoming': 'Recebimento de e-mails', // e30976b4
        'mconn.incomingAlt': 'Recebimento de e-mails, alternativa', // 15802ede
        'mconn.outgoing': 'Envio de e-mails', // 14228dd8
        'mconn.password': 'A senha é a definida para esta caixa de correio; ela nunca é mostrada aqui. Para definir uma nova, use “Senha…” na linha da caixa de correio.', // ac48cb5a
        'mconn.passwordReadOnly': 'A senha é a definida para esta caixa de correio; ela nunca é mostrada aqui. Somente quem pode alterar o e-mail deste domínio pode definir uma nova.', // d595115d
        'mconn.copyAll': 'Copiar tudo', // 96e3f09a
        'mconn.copied': 'Copiado.', // d249818e
        'mconn.copiedAll': 'Tudo o que está acima foi copiado, sem a senha: cole em uma mensagem.', // 5a84f15a
        'mconn.copyFailed': 'O navegador não permitiu copiar. Selecione o texto e copie-o manualmente.', // 0e26edb0
        'mconn.smtpAuth': 'O envio de e-mails exige entrada com o mesmo nome de usuário e a mesma senha.', // c7881819
        'mconn.reach.notHere.title': 'Estas configurações ainda não chegam a esta caixa de correio', // 484ce589
        'mconn.reach.notHere.why': 'O e-mail (Postfix e Dovecot) não está instalado neste servidor, por isso nada aqui responde aos programas de e-mail.', // 064a13f9
        'mconn.reach.notHere.next.admin': 'Instale o e-mail em Componentes.', // 62922d1b
        'mconn.reach.notHere.next.other': 'Peça ao administrador do servidor que instale o e-mail.', // 622c4bfc
        'mconn.reach.notHere.then': 'Esta janela mostra configurações que funcionam, e elas podem ser copiadas.', // 14df7b79
        'mconn.reach.maybe.title': 'Estas configurações talvez não cheguem a esta caixa de correio', // 2f053214
        'mconn.reach.nameUnset.why': 'O nome de e-mail deste servidor ainda não está definido, por isso {name} é apenas o nome habitual, não um que este servidor tenha confirmado.', // cba1f0c5
        'mconn.reach.nameUnset.next.admin': 'Defina o nome de e-mail na página de configurações de e-mail.', // 7c50a11a
        'mconn.reach.nameUnset.next.other': 'Pergunte ao administrador do servidor qual nome de servidor usar.', // 46ac84a7
        'mconn.reach.nameUnset.then': 'Esta janela mostra o nome de e-mail do servidor.', // 87c7be8c
        'mconn.reach.unconfirmed.why': '{name} é apenas o nome habitual para este domínio; este servidor não o escolheu nem o verificou para e-mail.', // 8896efd5
        'mconn.reach.unconfirmed.next.admin': 'Informe o nome de e-mail do próprio servidor, mostrado na página de configurações de e-mail, como servidor de recebimento e de envio.', // 005f3418
        'mconn.reach.unconfirmed.next.other': 'Pergunte ao administrador do servidor qual nome de servidor usar.', // 46ac84a7
        'mconn.text.unconfirmed': 'Observação: o nome do servidor abaixo ainda não foi confirmado. Consulte quem passou estas configurações a você antes de usá-las.', // 6cc1adb3
        'mconn.text.title': 'Configurações de e-mail para {address}', // 4a0df2ac
        'mconn.text.password': 'Senha: a que você recebeu separadamente (não está nesta mensagem)', // e7edd1f8
        'mconn.text.smtpAuth': '  Entrada: obrigatória, com o mesmo nome de usuário e a mesma senha', // c39d307a
    },
    mailboxRecovery: {
        'mrec.title': 'Endereço de recuperação', // 522bf727
        'mrec.mailbox': 'Caixa de correio', // 0a461c04
        'mrec.what': 'Se a pessoa que usa esta caixa de correio esquecer a senha, um link de redefinição pode ser enviado a este endereço. Quem lê os e-mails deste endereço pode alterar a senha da caixa de correio; por isso, use um endereço que só a pessoa leia, em outro provedor ou em outra caixa de correio.', // 9b918b74
        'mrec.checking': 'Lendo o endereço de recuperação…', // af7744f8
        'mrec.readFailed': 'Não foi possível ler o endereço de recuperação, por isso nada é mostrado. Isso não significa que não exista um. Nada foi alterado.', // c93cd7e3
        'mrec.state.none': 'Esta caixa de correio não tem endereço de recuperação. Uma senha esquecida só pode ser alterada aqui, por você.', // 3b712953
        'mrec.state.pending': 'Aguardando confirmação: um link foi enviado a {address} {time}. O endereço só funciona depois que o link for aberto (em até 24 horas). Quem deve agir: a pessoa que lê {address}.', // 8d75f01c
        'mrec.state.confirmed': 'Ativo: {address}, confirmado {time}. A pessoa pode pedir um link de redefinição na página abaixo.', // 5bc5fcfd
        'mrec.state.void.transferred': 'Não está mais ativo: {address} foi definido antes de o domínio passar para outra assinatura ou outro titular. Defina-o novamente (ou outro endereço) para usar a recuperação.', // ac9025c2
        'mrec.state.void.local_domain_changed': 'Não está mais ativo: o domínio de {address} foi removido deste servidor e adicionado novamente, por isso o endereço agora pode pertencer a outra pessoa. Só o defina novamente se ainda for a pessoa certa.', // c32e20e2
        'mrec.address': 'Endereço de recuperação', // 522bf727
        'mrec.addressHint': 'Um endereço que a pessoa lê, não o desta própria caixa de correio.', // efce6a6b
        'mrec.send': 'Salvar e enviar confirmação', // c9076481
        'mrec.resend': 'Enviar confirmação novamente', // a01bb64a
        'mrec.sending': 'Enviando…', // b8ed5279
        'mrec.remove': 'Remover endereço de recuperação', // 4debbba3
        'mrec.removing': 'Removendo o endereço de recuperação', // 2525e676
        'mrec.removeConfirmTitle': 'Remover o endereço de recuperação de {address}?', // c9b99d50
        'mrec.removeConfirmBody': 'Links de redefinição não serão mais enviados para esta caixa de correio, e qualquer link já enviado deixa de funcionar. A caixa de correio e a senha dela não mudam.', // f42ddc4f
        'mrec.removed': 'O endereço de recuperação foi removido. Os links já enviados não funcionam mais.', // a0f8c9e9
        'mrec.nothingToRemove': 'Esta caixa de correio já não tinha endereço de recuperação, por isso nada foi alterado.', // 42af4eb5
        'mrec.sent': 'Salvo. Um link de confirmação para {address} foi entregue ao sistema de e-mail; o endereço funciona depois que o link for aberto.', // 6f59c902
        'mrec.unchanged': 'Este endereço já é o endereço de recuperação confirmado, por isso nada foi alterado e nenhuma mensagem foi enviada.', // 281061bf
        'mrec.requestPage': 'Página para uma senha de caixa de correio esquecida:', // d29e141e
        'mrec.copyPage': 'Copiar o endereço da página', // bec65b04
        'mrec.noMail.admin': 'Este servidor não consegue enviar e-mails pelo painel, por isso um endereço de recuperação não pode ser confirmado. Faça o serviço de e-mail do servidor responder neste servidor e depois volte aqui.', // a1c5d17d
        'mrec.noMail.other': 'Este servidor não consegue enviar e-mails pelo painel, por isso um endereço de recuperação não pode ser confirmado. Peça ao seu provedor que corrija o serviço de e-mail do servidor.', // ffa2b53c
        'mrec.close': 'Fechar', // 7d9eb7ac
        'mrec.failed': 'Não foi possível salvar o endereço de recuperação.', // f42a3cbd
        'mrec.removeFailed': 'Não foi possível remover o endereço de recuperação.', // 3e771ecf
        'mrec.page.requestTitle': 'Esqueceu a senha da sua caixa de correio?', // b07930d9
        'mrec.page.requestBody': 'Digite o endereço da caixa de correio. Se ela tiver um endereço de recuperação confirmado, um link de redefinição é enviado para ele. O link funciona por 30 minutos.', // 67ae26e4
        'mrec.page.mailbox': 'Endereço da caixa de correio', // 64e9a020
        'mrec.page.requestSend': 'Enviar link de redefinição', // 708c5d67
        'mrec.page.requestSending': 'Enviando…', // b8ed5279
        'mrec.page.requestDone': 'Se esta caixa de correio tiver um endereço de recuperação confirmado, um link de redefinição está a caminho dele. Verifique a caixa de entrada desse endereço (e a pasta de spam). Se nada chegar, a caixa de correio talvez não tenha endereço de recuperação: peça a quem gerencia seu e-mail que altere a senha.', // 8de8318d
        'mrec.page.confirmTitle': 'Confirmar o endereço de recuperação', // cfe56410
        'mrec.page.confirming': 'Confirmando o endereço…', // 329c424d
        'mrec.page.confirmDone': 'Confirmado. Se a senha de {mailbox} for esquecida, um link de redefinição agora pode ser enviado a este endereço. A caixa de correio foi avisada.', // b303171e
        'mrec.page.resetTitle': 'Escolha uma nova senha para a caixa de correio', // 726c0161
        'mrec.page.resetFor': 'Caixa de correio: {mailbox}', // e9552ef6
        'mrec.page.password': 'Nova senha', // 3dd9df44
        'mrec.page.repeat': 'Repita a nova senha', // f97c5983
        'mrec.page.mismatch': 'As duas senhas não são iguais.', // bb612d83
        'mrec.page.resetHint': 'Depois de salvar, os programas de e-mail conectados a esta caixa de correio são desconectados e pedem a nova senha. A caixa de correio é avisada da alteração.', // 7ddc7e3c
        'mrec.page.save': 'Salvar senha', // e86cf7b8
        'mrec.page.saving': 'Salvando…', // 23e39291
        'mrec.page.resetDone': 'A senha da caixa de correio foi alterada. Entre no seu e-mail com a nova senha.', // 29457929
        'mrec.page.sessionsNotEnded': 'Não foi possível desconectar os programas de e-mail que já estavam conectados; eles param quando se conectarem novamente.', // b2a05f52
        'mrec.page.sendingPaused': 'O envio desta caixa de correio continua parado pelo seu provedor. Peça a ele que o reabra.', // 10818a10
        'mrec.page.sendingResumed': 'O envio desta caixa de correio, parado por segurança, está aberto novamente.', // 0bca767f
        'mrec.page.sendingResumePending': 'O envio desta caixa de correio, parado por segurança, é reaberto em alguns minutos.', // 13d410cd
        'mrec.page.missing': 'Esta página precisa do link do seu e-mail. Abra o link exatamente como ele chegou; se estiver cortado, peça um novo.', // 46c6efd2
        'mrec.page.unknown': 'A resposta não chegou, por isso não se sabe se a alteração foi salva. Tente entrar no seu e-mail com a nova senha; se não funcionar, peça um novo link.', // 0f333f77
        'mrec.page.newLink': 'Pedir um novo link', // 7b60613c
        'err.mailbox_recovery_address_invalid': 'O endereço de recuperação não é um endereço de e-mail válido, por isso nada foi alterado. Digite um endereço completo, como name@example.com.', // 5949d6c7
        'err.mailbox_recovery_address_self': 'Uma caixa de correio não pode ser o próprio endereço de recuperação, por isso nada foi alterado. Use o endereço de outra caixa de correio que a pessoa leia.', // 5c0ddc42
        'err.mailbox_recovery_too_many': 'Mensagens de confirmação demais para esta caixa de correio ou da sua conta, por isso nada foi enviado. Espere uma hora e tente novamente.', // 84e47495
        'err.mailbox_recovery_link_invalid': 'Este link não é mais válido: foi usado, substituído por um mais novo, expirou, ou a caixa de correio mudou. Nada foi alterado. Peça um novo link.', // b01eb8db
        'err.mailbox_recovery_login_disabled': 'Não é possível entrar nesta caixa de correio no momento (ela está suspensa ou desativada), por isso a senha dela não foi alterada. Fale com seu provedor.', // 6399e8f0
        'err.mailbox_recovery_result_unknown': 'Não se sabe se a nova senha foi definida: o servidor não respondeu a tempo. Tente entrar com a nova senha; se não funcionar, peça um novo link.', // 4d2accbb
        'err.mailbox_recovery_busy': 'Outra alteração do e-mail está em andamento no servidor, por isso a senha não foi alterada e o link ainda funciona. Tente novamente em um minuto.', // fc068d05
        'err.mailbox_recovery_mail_not_sent': 'O endereço de recuperação foi salvo, mas o sistema de e-mail do servidor não aceitou a mensagem de confirmação, por isso ela não foi enviada. Clique em “Enviar confirmação novamente” em alguns minutos; se continuar falhando, o administrador verifica o serviço de e-mail.', // f0a0191f
    },
    monitoringAlerts: {
        'malert.title': 'Alertas', // f62e9267
        'malert.newCount': '{n} novos', // 7dc9378f
        'malert.none': 'Nenhum alerta nos últimos 30 dias. Um problema que dura mais de {n} minutos é listado aqui.', // 7a6e731e
        'malert.checking': 'Lendo os alertas…', // 3eeee24a
        'malert.readFailed': 'Não foi possível ler os alertas, por isso nenhum é mostrado. Isso não significa que não exista nenhum. Nada foi alterado.', // bf98ef54
        'malert.ongoing': 'em andamento desde {time}', // 1a55863f
        'malert.ended': '{start} – {end}', // e8a71ac1
        'malert.markSeen': 'Marcar tudo como visto', // 02096395
        'malert.seenUnknown': 'Não se sabe se foram marcados como vistos. A lista é lida novamente e mostra o que está no servidor.', // e821fd37
        'malert.mail.sent': 'Enviado por e-mail aos administradores confirmados.', // 45af711b
        'malert.mail.none': 'Mostrado somente aqui: os alertas por e-mail estão desativados.', // 65c05bf0
        'malert.mail.pending': 'Enviando por e-mail…', // 1a90e872
        'malert.mail.suppressed': 'Não enviado por e-mail: o mesmo problema foi enviado nas últimas seis horas, quatro e-mails de alerta foram enviados nesta hora, ou todos os administradores escolheram não receber e-mails (Minha conta → Notificações).', // 4d96045b
        'malert.mail.not_confirmed': 'Não enviado por e-mail: nenhum administrador confirmou um endereço de e-mail ainda (Configurações de alertas, abaixo).', // b14e1ae6
        'malert.mail.not_available': 'Não enviado por e-mail: este servidor não tem um sistema de e-mail ao qual o painel possa entregar mensagens.', // 6865924d
        'malert.mail.failed': 'Não enviado por e-mail: o sistema de e-mail o recusou ({detail}). Não há nova tentativa; a fila de e-mails mostra o motivo.', // b1793ac2
        'malert.panelDown': 'Os alertas vêm deste painel. Enquanto o painel ou o servidor está parado, nenhum é mostrado ou enviado; por isso, para seus sites importantes, use também um serviço externo que verifica a disponibilidade.', // 5e7a2041
        'malert.settings': 'Configurações de alertas', // 95d9bc24
        'malert.delay': 'Alertar quando um problema durar mais de', // aea076ab
        'malert.minutes': '{n} minutos', // 9a36ae74
        'malert.email': 'Enviar os alertas por e-mail aos administradores com endereço confirmado', // c84c0652
        'malert.emailTo': 'Os alertas são enviados por e-mail a {n} endereço(s) confirmado(s) de administradores, no máximo quatro e-mails por hora.', // 12ee3374
        'malert.emailNone': 'Nenhum administrador tem um endereço de e-mail confirmado, por isso os alertas são mostrados somente aqui. Confirme o seu; o próximo alerta é enviado por e-mail.', // 63bf09da
        'malert.emailNoAddress': 'Sua conta não tem endereço de e-mail. Adicione um em Minha conta e depois confirme-o aqui.', // 3c217d81
        'malert.emailUnconfirmed': 'Seu endereço ainda não está confirmado. Confirme-o em Minha conta com um clique; o próximo alerta é então enviado a ele por e-mail.', // 45fc0fcf
        'malert.openAccount': 'Abrir Minha conta', // f5c5fb2f
        'malert.mailUnavailable': 'Este servidor não tem um sistema de e-mail ao qual o painel possa entregar mensagens, por isso os alertas não podem ser enviados por e-mail; eles são mostrados aqui. Instalar os componentes de e-mail (Postfix) torna o envio possível.', // 531b3a3c
        'malert.siteChecks': 'Verificar todos os sites hospedados a cada 5 minutos a partir deste servidor', // 285461e6
        'malert.save': 'Salvar configurações', // 7f3a3b14
        'malert.saved': 'Salvo. A próxima verificação, em até um minuto, usa estas configurações.', // 6db1a841
        'malert.saveUnknown': 'Não se sabe se as configurações foram salvas. Elas são lidas novamente; confira-as antes de salvar outra vez.', // a803eb61
        'msvc.title': 'Serviços', // 604dce44
        'msvc.runningSince': 'em execução desde {time}', // 1ae02636
        'msvc.running': 'em execução', // c071cf5f
        'msvc.notRunning': 'não está em execução ({state})', // 0d026873
        'msvc.restarts': '{n} reinicializações na última hora', // 768d5d66
        'msvc.cpu': 'CPU {value}', // 760659eb
        'msvc.memory': 'memória {value}', // 9ab43e83
        'msvc.checking': 'A primeira leitura chega em até um minuto depois que o painel inicia; esta lista se atualiza por si só.', // 9091782e
        'msvc.unreadable': 'Não foi possível ler os serviços no servidor agora, por isso o estado deles não é mostrado. Isso não significa que pararam. O painel os lê novamente a cada minuto.', // b737b7fc
        'msvc.notScanned': 'Os componentes ainda não foram verificados. Abra Componentes uma vez; esta lista então se preenche por si só.', // 47d408b6
        'msvc.openComponents': 'Abrir Componentes', // 6e8e28b3
        'msite.title': 'Sites', // bec8768f
        'msite.hint': 'A página inicial de cada site é solicitada a cada 5 minutos a partir deste próprio servidor. Assim não é possível ver problemas fora do servidor (DNS, rede); um serviço externo que verifica a disponibilidade consegue.', // 353f0c6b
        'msite.up': 'responde ({status}, {ms} ms)', // 883ed5db
        'msite.down': 'não responde desde {time}: {reason}', // b316b970
        'msite.reason.timeout': 'sem resposta em 10 segundos', // 35c8fd40
        'msite.reason.refused': 'o servidor web recusou a conexão', // ea230495
        'msite.reason.tls': 'a conexão segura falhou', // e73bb3df
        'msite.reason.closed': 'a conexão foi fechada', // 19cd24be
        'msite.reason.http_5xx': 'respondeu com um erro do servidor', // 9905bef9
        'msite.reason.error': 'a solicitação falhou', // 8b006e29
        'msite.certDays': 'certificado: {days} dias restantes', // aab85f96
        'msite.certExpired': 'certificado expirado', // 736101c0
        'msite.certInvalid': 'certificado não válido para este nome', // 961554ee
        'msite.noCert': 'sem certificado (HTTP)', // 44442c6f
        'msite.off': 'As verificações de sites estão desativadas (Configurações de alertas).', // 781f264e
        'msite.waiting': 'A primeira verificação ocorre em até cinco minutos depois que o painel inicia; esta lista se atualiza por si só.', // 63e86233
        'msite.stale': 'última verificação {time}', // 4392d980
        'msite.readFailed': 'Não foi possível ler as verificações de sites. Nada foi alterado.', // 7ddfd31a
        'mmach.net': 'rede: entrada {rx}/s · saída {tx}/s', // cb70e574
        'mmach.diskIO': 'leitura {r}/s · gravação {w}/s', // 713dce00
        'mmach.busiest': 'Processos que mais consumiam em {time} ({value}):', // 303dcaac
        'mmach.snapshotHint': 'Registrado por si só quando a média de 30 segundos chegou a 90%; as marcas no gráfico mostram quando.', // 871043f9
    },
    notifications: {
        'notif.title': 'Notificações', // 78801183
        'notif.needsAction': 'Requer sua ação', // 9e59007e
        'notif.forInfo': 'Para sua informação', // ef1c63df
        'notif.readFailed': 'Não foi possível ler suas notificações, por isso nenhuma é mostrada. Isso não significa que não exista nenhuma. Nada foi alterado.', // 71b69c46
        'notif.open': 'Abrir a página para corrigir', // 81bec96c
        'notif.openInfo': 'Abrir', // ed077f3d
        'notif.seen': 'Marcar como vista', // 20383a22
        'notif.seenAll': 'Marcar tudo como visto', // 02096395
        'notif.alerts': '{n} alertas de monitoramento estão abertos neste servidor.', // e5c1c3cb
        'notif.alertsOne': '1 alerta de monitoramento está aberto neste servidor.', // cd537090
        'notif.alertsOpen': 'Abrir Monitoramento', // 19ef7c4d
        'notif.emailedNote': 'Elas também são enviadas por e-mail, conforme você escolheu em Minha conta → Notificações.', // 9a0cf733
        'notif.prefs.title': 'Notificações por e-mail', // 02e56890
        'notif.prefs.desc': 'Todo aviso é sempre mostrado no painel. Escolha quais também são enviados a você por e-mail.', // 13c273da
        'notif.prefs.all': 'Tudo', // 75304cf7
        'notif.prefs.allHint': 'Todos os avisos sobre sua conta e o que você gerencia.', // 6d67a60c
        'notif.prefs.action': 'Somente o que requer minha ação', // 8aec57ff
        'notif.prefs.actionHint': 'Somente avisos em que é você quem deve agir (por exemplo, um limite a aumentar ou uma data de término a prorrogar).', // 7a8b1472
        'notif.prefs.none': 'Nada', // 67e1bca0
        'notif.prefs.noneHint': 'Nenhum e-mail. Você vê os avisos somente aqui no painel.', // 00afe3eb
        'notif.prefs.extra': 'Enviar também para (opcional)', // 78d40c20
        'notif.prefs.extraHint': 'Mais um endereço que recebe o mesmo e-mail, por exemplo um suporte compartilhado. Deixe em branco se não houver.', // bd76ef08
        'notif.badEmail': 'Digite um endereço de e-mail completo ou deixe o campo em branco.', // d260c14b
        'notif.prefs.saved': 'Sua escolha sobre e-mails foi salva.', // c571da3a
        'notif.prefs.failed': 'Não foi possível salvar sua escolha sobre e-mails, por isso nada mudou.', // 38958a35
        'notif.prefs.checking': 'Lendo sua escolha sobre e-mails…', // 0101957b
        'notif.prefs.readFailed': 'Não foi possível ler sua escolha sobre e-mails. Nada foi alterado; tente novamente.', // 0f1206d2
        'notif.prefs.noOwnEmail': 'Sua conta não tem endereço de e-mail, por isso somente o endereço adicional (se houver) recebe e-mails. Adicione seu endereço na seção E-mail desta página.', // a075b11c
        'notif.prefs.noMail': 'Este servidor ainda não consegue enviar e-mails, por isso os avisos são mostrados somente no painel. Quem deve agir: o administrador configura o e-mail; depois disso, o envio começa por si só.', // 280aa1b1
        'notif.prefs.impersonating': 'Você está navegando como esta pessoa: a escolha sobre e-mails cabe a ela, por isso é mostrada, mas não pode ser salva aqui.', // 52b08a65
        'notif.admin.title': 'Configurações de notificações de todo o servidor', // 9ebf6ea8
        'notif.admin.desc': 'Para o servidor inteiro. Cada pessoa ainda escolhe os próprios e-mails acima.', // b31e3d5c
        'notif.admin.expiry': 'Avisar antes do término de uma assinatura', // 362a6c35
        'notif.admin.expiryHint': 'O cliente, o revendedor dele e você são avisados com esta quantidade de dias de antecedência da data de término e novamente no último dia. Na data de término, todos os serviços da assinatura são suspensos; nada é excluído.', // 14456d89
        'notif.admin.days': '{n} dias antes', // 8cd0d7bf
        'notif.admin.extraTitle': 'Endereço adicional por tipo de evento (opcional)', // 7f92c21a
        'notif.admin.extraHint': 'Uma cópia de cada evento vai para este endereço, seja qual for a escolha das pessoas. Deixe em branco se não houver.', // aa9966d9
        'notif.admin.group.monitoring': 'Alertas de monitoramento', // 1efd635f
        'notif.admin.group.account': 'Avisos de conta e de uso', // 39596b3e
        'notif.admin.group.security': 'Eventos de segurança', // 774b6e0e
        'notif.admin.saved': 'As configurações de notificações foram salvas.', // 23f6c464
        'notif.admin.failed': 'Não foi possível salvar as configurações de notificações, por isso nada mudou.', // 3e5aa49c
        'notif.admin.checking': 'Lendo as configurações de notificações…', // c1badce8
        'notif.admin.readFailed': 'Não foi possível ler as configurações de notificações. Nada foi alterado; tente novamente.', // 9350e867
    },
    panelSessions: {
        'psess.own.title': 'Sessões abertas', // 4754732d
        'psess.own.desc': 'Todos os navegadores em que esta conta está aberta. Se não reconhecer algum, encerre a sessão dele e altere sua senha: uma alteração de senha encerra todas as sessões.', // 936e82a8
        'psess.checking': 'Lendo as sessões…', // 0cbeb96a
        'psess.readFailed': 'Não foi possível ler as sessões, por isso nenhuma é mostrada. Isso não significa que não exista nenhuma. Nada foi alterado.', // 13147fac
        'psess.current': 'Este navegador', // 101f4d95
        'psess.unknownBrowser': 'Navegador desconhecido', // 7bcdf756
        'psess.lastUsed': 'Último uso {time}', // 31250977
        'psess.notUsedYet': 'Não usada desde esta atualização do painel', // 196e4bb5
        'psess.signedIn': 'Entrada {time}', // dbb5ff91
        'psess.from': 'de {address}', // 60a3a9ca
        'psess.openedBy': 'Aberta por {name} com “Entrar como”', // 5846ff37
        'psess.end': 'Encerrar', // f4db1e48
        'psess.endOthers': 'Encerrar todas as outras sessões', // 8500e562
        'psess.endConfirm.title': 'Encerrar esta sessão?', // 2a445dc0
        'psess.endConfirm.text': 'O navegador que a usa é desconectado na próxima ação e precisa entrar novamente. Nada mais muda.', // b55c1bd7
        'psess.endOthersConfirm.title': 'Encerrar todas as outras sessões?', // 7fa817ea
        'psess.endOthersConfirm.text': 'Todos os outros navegadores em que esta conta está aberta são desconectados. Este navegador continua conectado.', // c3abed1a
        'psess.ending': 'Encerrando a sessão', // 4175405a
        'psess.ended': 'A sessão foi encerrada.', // 266dcb76
        'psess.endedMany': '{n} sessões foram encerradas.', // e6fb1c9b
        'psess.failed': 'Não foi possível encerrar a sessão.', // 42e9a0a4
        'psess.idleNote': 'Uma sessão sem uso por {n} minutos é encerrada por si só.', // fcc51ef5
        'psess.impersonating': 'Você entrou como outra conta: as sessões dela são mostradas, mas só a própria conta pode encerrá-las.', // 964dbb79
        'psess.onlyThis': 'Somente este navegador está conectado.', // e8603b02
        'psess.all.title': 'Sessões ativas do painel (todas as contas)', // e7e5cc33
        'psess.all.desc': 'Quem está conectado a este painel agora. Encerrar uma sessão desconecta esse navegador; para impedir a entrada de alguém, altere também a senha ou suspenda a conta.', // 329f7314
        'psess.all.none': 'Nenhuma outra sessão está ativa.', // 215d3aee
        'psess.customers.title': 'Sessões dos seus clientes', // 7e4a55ab
        'psess.customers.desc': 'Onde seus clientes e os membros das equipes deles estão conectados agora. Encerrar uma sessão desconecta esse navegador; para impedir a entrada de alguém, altere também a senha ou suspenda a conta.', // a3af5404
        'psess.customers.none': 'Nenhum dos seus clientes está conectado agora.', // 103eb121
        'psess.role.admin': 'administrador', // 4194d170
        'psess.role.reseller': 'revendedor', // f5a46d56
        'psess.role.customer': 'cliente', // b6c45863
        'pacc.title': 'Acesso ao painel', // 161b1b54
        'pacc.desc': 'Por quanto tempo uma sessão sem uso continua aberta e de quais endereços os administradores podem entrar. A lista de endereços não afeta clientes e revendedores.', // 763e0f1b
        'pacc.checking': 'Lendo as configurações de acesso ao painel…', // d27faaf7
        'pacc.readFailed': 'Não foi possível ler as configurações de acesso ao painel. Nada foi alterado.', // c2c4e117
        'pacc.idle': 'Encerrar a sessão após este tempo sem uso', // 511e25c9
        'pacc.idleHint': 'Digitar, clicar e fazer alterações contam como uso; páginas que se atualizam por si sós, não.', // 95543c31
        'pacc.minutes': '{n} minutos', // 9a36ae74
        'pacc.hours': '{n} horas', // e2f49aad
        'pacc.list': 'Endereços dos administradores', // ebd0d844
        'pacc.listHint': 'Um endereço IP ou uma rede por linha (por exemplo, 203.0.113.7 ou 203.0.113.0/24). Em branco: os administradores podem entrar de qualquer lugar.', // c27c8eed
        'pacc.yourAddress': 'Seu endereço agora: {address}', // 21dd5837
        'pacc.addMine': 'Adicionar meu endereço', // 7d096d1d
        'pacc.mineMissing': 'Seu endereço não está na lista. Salvar bloquearia seu próprio acesso, por isso o painel recusa: adicione primeiro seu endereço.', // 0a3037f5
        'pacc.loopback': 'O próprio servidor (127.0.0.1, ::1) é sempre permitido, por isso um túnel SSH sempre funciona.', // c4a68c57
        'pacc.recovery.title': 'Se você bloquear seu próprio acesso', // 64638c22
        'pacc.recovery.text': 'No servidor, como root, execute o primeiro comando: os administradores então podem entrar de qualquer endereço até que você execute o segundo. Ou abra um túnel SSH até o servidor e entre em https://localhost com a porta do painel.', // bd8f26dd
        'pacc.recovery.open': 'O arquivo de recuperação existe no servidor, por isso a lista de endereços não é aplicada agora: os administradores podem entrar de qualquer lugar. Remova-o quando terminar:', // e927f143
        'pacc.save': 'Salvar', // 1509f561
        'pacc.saved': 'Acesso ao painel salvo.', // b63e2849
        'pacc.failed': 'O acesso ao painel não foi salvo.', // b1576456
        'pacc.impersonating': 'Você entrou como outra conta; volte à sua própria conta para alterar o acesso ao painel.', // 64510842
    },
    programVirusScan: {
        'progscan.title': 'Verificação de vírus dos arquivos enviados', // e0c56d36
        'progscan.switch': 'Este programa pode pedir a verificação de vírus dos arquivos enviados', // e6ef52f2
        'progscan.off': 'Desativado: o CelikPanel não deixa este programa chegar ao verificador de vírus deste servidor. Se ele consultar o endereço que o painel informa, o servidor recusa a conexão imediatamente. Nada mais muda para ele.', // 466df02b
        'progscan.on': 'Ativado: o próprio programa envia um arquivo ao verificador e decide o que fazer com a resposta. Esta opção, sozinha, não verifica os arquivos do site.', // 1d6699c4
        'progscan.account': 'A permissão vale para tudo o que é executado com a conta deste site: o programa, o PHP e as tarefas agendadas dele.', // e4ece23c
        'progscan.restart': 'Salvar reinicia o programa, se ele estiver em execução; ele fica sem responder por um momento.', // 61a012c2
        'progscan.address': 'Endereço do verificador', // 03077c88
        'progscan.socket': 'Soquete', // a06def07
        'progscan.variable': 'O programa encontra este endereço na variável {name}.', // 77e4fd22
        'progscan.ownVariable': 'A variável {name} foi definida manualmente para este programa. Esse valor permanece e é o que o programa usa; salvar aqui não o reinicia. Para usar o endereço acima, remova seu valor.', // 541edbc8
        'progscan.protocol': 'O endereço usa o protocolo do clamd: PING, VERSION e INSTREAM. Um arquivo pode ter até {mb} MB; um maior recebe a resposta “size limit exceeded”.', // 66c47699
        'progscan.answers': 'O verificador responde ({program}).', // dde73b39
        'progscan.checking': 'Lendo a verificação de vírus…', // 4b14cc32
        'progscan.unread': 'Não foi possível ler se este programa pode consultar o verificador de vírus. O programa funciona como antes.', // ac693ac9
        'progscan.serverUnread': 'Não foi possível ler a situação real no servidor; a escolha acima é a que está salva.', // 45063820
        'progscan.again': 'Ler novamente', // d8cb92fa
        'progscan.notApplied': 'A escolha salva ainda não vale no servidor.', // 25b00698
        'progscan.byOwner': 'O administrador do servidor autorizou manualmente a conta deste site, por isso o programa dele pode consultar o verificador mesmo com a opção desativada. Só o administrador pode desfazer isso.', // de6ff99d
        'progscan.byOwnerLine': 'Retire a linha da conta da lista no servidor:', // 607ee6b9
        'progscan.apply': 'Tentar novamente', // d8b8392e
        'progscan.none': 'Este servidor não tem verificador de vírus, por isso o programa recebe imediatamente a resposta “não disponível”. O programa em si funciona normalmente. Quando o administrador do servidor instalar o {program} em Componentes, isto passa a valer por si só; não é preciso salvar nada aqui novamente.', // 9ad95f4c
        'progscan.install': 'Instalar {program}', // 3c07122f
        'progscan.getsReady': 'O verificador está se preparando ({program}). Ele passa a responder por si só em algum tempo; você não precisa fazer nada. Até lá, o programa recebe a resposta “não disponível”.', // 008b6505
        'progscan.stopped': 'O verificador não está em execução ({program}), por isso o programa recebe imediatamente a resposta “não disponível”. O administrador do servidor o inicia na página dele, em Componentes; não é preciso salvar nada aqui novamente.', // 6c1cfbc9
        'progscan.openScanner': 'Abrir a página do {program}', // 029ed118
        'progscan.scannerUnknown': 'Não foi possível ler agora se o verificador responde.', // 63ecc65c
        'progscan.doorOff': 'O caminho do CelikPanel até o verificador foi desativado manualmente neste servidor, por isso o programa não tem acesso. O administrador do servidor o ativa novamente.', // b61d01e5
        'progscan.doorClosed': 'O verificador está em execução, mas o caminho até ele não responde. Ele é iniciado novamente por si só a cada poucos segundos; se esta linha permanecer, o administrador do servidor verifica o motivo.', // ac0916bd
        'progscan.asRoot': 'Execute no servidor:', // 2138f375
        'progscan.progress': 'Verificação de vírus dos arquivos enviados · {name}', // e0cc38e3
        'progscan.step.save': 'Salvando a escolha', // 34706d9f
        'progscan.step.server': 'Aplicando no servidor', // ecd754f3
        'progscan.step.restart': 'Reiniciando o programa, se estiver em execução', // d894aef2
        'progscan.done.on': 'O programa agora pode consultar o verificador de vírus.', // d56a48a8
        'progscan.done.off': 'O programa não tem mais acesso ao verificador de vírus.', // 11a5c8b1
        'progscan.done.restarted': 'Ele foi reiniciado.', // 1392b31f
        'progscan.lost': 'O servidor não respondeu. A página é lida novamente e mostra a escolha salva.', // 997f2c44
        'err.PROGRAM_VIRUS_SCAN': 'A escolha não foi salva. A página mostra o que está salvo agora.', // e32daf4d
        'err.PROGRAM_VIRUS_SCAN.invalid_request': 'A escolha não foi salva: a solicitação estava incompleta. Recarregue a página e salve novamente.', // 6063c8fb
        'err.PROGRAM_VIRUS_SCAN.not_allowed': 'A escolha não foi salva: só o administrador do servidor pode alterá-la.', // d1ad14f7
        'err.PROGRAM_VIRUS_SCAN.no_program': 'A escolha não foi salva: este site não tem mais um programa.', // cf0b2ae3
        'err.PROGRAM_VIRUS_SCAN.busy': 'A escolha não foi salva: outra operação deste programa ainda está em andamento. Ela termina por si só; depois disso, salve novamente.', // 8ce6f439
        'err.PROGRAM_VIRUS_SCAN.server_unknown': 'A escolha está salva, mas o servidor não respondeu, por isso não se sabe se ela já vale lá. A página mostra isso assim que o servidor responder. Se o programa estava em execução, reinicie-o com o botão dele, para que ele reconheça a alteração.', // 6b3ad065
        'err.PROGRAM_VIRUS_SCAN.server_refused': 'A escolha está salva, mas o servidor não conseguiu aplicá-la. A página tem o botão “Tentar novamente”; se falhar de novo, avise o administrador do servidor.', // 4bec7625
        'err.PROGRAM_VIRUS_SCAN.restart': 'A escolha está salva e vale no servidor, mas não foi possível reiniciar o programa, por isso ele ainda não reconhece a alteração. Reinicie-o com o botão dele.', // e9e6b5f2
    },
    saveWords: {
        'pendingOne': '1 alteração não salva. Nada muda até você clicar em “Salvar”.', // 8580bb2b
        'pending': '{n} alterações não salvas. Nada muda até você clicar em “Salvar”.', // 87b5907e
        'pendingSome': 'Alterações não salvas. Nada muda até você clicar em “Salvar”.', // 108687e4
        'save': 'Salvar', // 1509f561
        'saving': 'Salvando…', // 23e39291
        'savingNow': 'Suas alterações estão sendo salvas.', // 37ad52ca
        'discard': 'Descartar', // eb1a70e3
        'changed': 'Alterado', // 2a6141e4
        'changedFrom': 'Alterado: {from} → {to}', // a1f10ea6
        'on': 'ativado', // b8d31e85
        'off': 'desativadas', // b4dc66dd
        'moved': 'Isto foi alterado no servidor enquanto você editava; agora é {value}. “Salvar” grava sua escolha por cima.', // 6d33cc0f
        'takeServer': 'Usar o valor do servidor', // c4bf04dd
        'stale': '“Salvar” fica desativado até que as configurações sejam lidas novamente.', // b1e07744
        'unknown': 'A conexão caiu antes que a resposta chegasse, por isso não se sabe se isto foi salvo. Nada foi enviado uma segunda vez, e suas alterações ainda estão aqui. Confira as configurações atuais antes de salvar novamente.', // 97debf4c
        'leaveTitle': 'Sair sem salvar?', // 2190d03a
        'leaveLostOne': '1 alteração desta página que não foi salva', // be11e09b
        'leaveLost': '{n} alterações desta página que não foram salvas', // 776e6cad
        'leaveLostSome': 'As alterações desta página que não foram salvas', // 61cc39cb
        'leaveKept': 'Tudo no servidor fica como estava; nada é salvo.', // f1079493
        'leave': 'Sair sem salvar', // b732dc57
        'stay': 'Permanecer nesta página', // 3fcb2a5c
        'partTitle': 'Fechar sem salvar?', // e30d18d0
        'partLostOne': 'Esta parte tem 1 alteração não salva', // 22e2db6d
        'partLost': 'Esta parte tem {n} alterações não salvas', // 83d4b6b1
        'partLostSome': 'Esta parte tem alterações não salvas', // ea18b752
        'partClose': 'Fechar sem salvar', // bb5e6ee5
        'partStay': 'Manter aberta', // 0575b4ad
        'lostMark': 'Perde-se:', // 6ae8c5bd
        'keptMark': 'Permanece:', // 53098cd0
    },
    serverMaintenance: {
        'mclock.title': 'Hora do servidor', // c481efea
        'mclock.desc': 'A hora que este servidor marca, o fuso horário dele e se um serviço de hora o mantém certo. Certificados, e-mail e tarefas agendadas dependem disso.', // bb4ff2b9
        'mclock.checking': 'Lendo o relógio do servidor…', // 5e3a34f0
        'mclock.failed': 'Não foi possível ler o relógio do servidor, por isso nada é mostrado. Nada foi alterado.', // 9f6014d5
        'mclock.again': 'Ler novamente', // d8cb92fa
        'mclock.now': 'Hora do servidor: {time}', // ed117d57
        'mclock.zone': 'Fuso horário: {zone} (UTC{offset})', // 065dc8b8
        'mclock.zoneUnknown': 'Fuso horário: sem nome indicado pelo sistema (UTC{offset})', // d5e19bec
        'mclock.booted': 'Em execução desde {time}', // 867f6785
        'mclock.synced': 'O relógio é sincronizado por um serviço de hora.', // 212c2325
        'mclock.notSynced': 'Nenhum serviço de hora mantém este relógio certo, por isso ele pode se desviar. Certificados podem então falhar (“ainda não válido”) e e-mails podem ser recusados. Você, o administrador: ative a sincronização da hora em um terminal com `sudo timedatectl set-ntp true`; em alguns minutos, `timedatectl` mostra "System clock synchronized: yes".', // 17941319
        'mclock.syncUnknown': 'Não foi possível ler se um serviço de hora mantém este relógio certo. Verifique em um terminal com `timedatectl`.', // 666e5d36
        'mclock.zoneHint': 'O fuso horário é alterado em um terminal com `sudo timedatectl set-timezone <Region/City>`; nada do que é executado no servidor depende do painel para isso.', // 4eb9e05c
        'mproc.title': 'Processos que mais consomem', // b926f1d2
        'mproc.desc': 'Os {n} processos que mais usaram tempo de processador durante um segundo e os {n} que mais usam memória, lidos agora. São mostrados somente o nome do programa e o usuário dele, nunca a linha de comando.', // b4b84f51
        'mproc.checking': 'Medindo os processos durante um segundo…', // f6d30a5f
        'mproc.failed': 'Não foi possível ler os processos, por isso nenhum é mostrado. Nada foi alterado.', // 48d918d9
        'mproc.again': 'Medir novamente', // 31794226
        'mproc.byCPU': 'Por processador', // 10690385
        'mproc.byMemory': 'Por memória', // abd3427b
        'mproc.cpu': '{value}% de CPU', // b6939d7f
        'mproc.total': '{n} processos em execução neste servidor ({cpus} processadores).', // d1db1969
        'mproc.hidden': 'Este servidor oculta do painel os processos de outros usuários (a opção hidepid de /proc), por isso uma lista aqui mostraria somente os do próprio painel. Você, o administrador: veja-os em um terminal com `sudo top` ou `ps aux --sort=-%cpu | head -20`.', // 87a89c01
        'mproc.empty': 'Nenhum processo usou o processador nesse segundo.', // e58d84e7
        'mproc.colName': 'Programa', // 90920d93
        'mproc.colUser': 'Usuário', // b512d97e
        'mproc.colValue': 'Uso', // c36d819e
        'mproc.noKill': 'Para parar um processo, reinicie o serviço dele na página Componentes ou use `sudo kill <PID>` em um terminal.', // fc9c58ce
        'mreboot.title': 'Reiniciar o servidor', // 976274f6
        'mreboot.desc': 'Reinicia o sistema operacional, por exemplo depois de uma atualização do kernel. Todos os sites, as caixas de correio, os bancos de dados e este painel param por um ou dois minutos e voltam por si sós.', // f10aa479
        'mreboot.button': 'Reiniciar o servidor…', // eea4f05e
        'mreboot.confirmTitle': 'Reiniciar este servidor agora?', // 10b2b806
        'mreboot.confirmMessage': 'Todos os sites, os serviços de e-mail, os bancos de dados e este painel param por um ou dois minutos e depois voltam por si sós.\nO trabalho não salvo em outras sessões ou outras abas do navegador se perde.\nA reinicialização é recusada enquanto uma atualização, um backup ou outra alteração está em andamento.', // acb3c3f2
        'mreboot.confirm': 'Reiniciar agora', // 09af1002
        'mreboot.progress': 'Reiniciando o servidor', // f3ebc66e
        'mreboot.step.check': 'Verificando se nenhuma atualização, backup ou outra alteração está em andamento', // c658e338
        'mreboot.step.record': 'Registrando a reinicialização no log de atividades', // 912107fd
        'mreboot.step.schedule': 'Pedindo ao servidor que reinicie', // 5e516676
        'mreboot.step.down': 'Esperando o servidor parar', // 848388b3
        'mreboot.step.up': 'Esperando o servidor iniciar novamente', // 94416c06
        'mreboot.step.verify': 'Verificando se o servidor iniciou novamente', // f93f16fe
        'mreboot.downNote': 'O servidor está parando os serviços agora. Ninguém precisa agir.', // 549a21e1
        'mreboot.upNote': 'De volta em cerca de {seconds} s. Ninguém precisa agir; esta janela espera.', // 69467838
        'mreboot.upLate': 'Está demorando mais do que o habitual (uma verificação do disco ou uma inicialização lenta pode causar isso). Ninguém precisa agir ainda; esta janela continua esperando.', // 3ac6e957
        'mreboot.done': 'O servidor reiniciou, e o painel responde novamente (em execução desde {time}).', // d736b747
        'mreboot.doneUnverified': 'O painel responde novamente depois de parar, portanto o servidor reiniciou. Não foi possível ler a hora de início dele; entre novamente se isso for solicitado.', // 0dc6a903
        'mreboot.refused': 'O servidor não foi reiniciado.', // eeae7615
        'mreboot.notRestarted': 'O servidor não reiniciou: o painel continuou respondendo e a hora de início dele não mudou. Nada mais foi alterado. Tente novamente; se acontecer outra vez, reinicie em um terminal com `sudo systemctl reboot` e depois consulte `sudo journalctl -b -1 -n 50`.', // e07ee54d
        'mreboot.noReturn': 'O servidor não responde há {minutes} minutos, por isso não se sabe se ele iniciou novamente. Você, o proprietário: abra o console do seu provedor para este servidor e veja o que a tela mostra (uma verificação do disco, uma pergunta na inicialização ou um problema de rede pode retê-lo). Esta página volta a funcionar quando o servidor responder.', // fa8cc418
        'mreboot.lost': 'A resposta à solicitação de reinicialização se perdeu, por isso não se sabe se o servidor está reiniciando. Ninguém precisa agir ainda: espere dois minutos e recarregue esta página; o cartão de reinicializações e a hora do servidor informam quando ele iniciou pela última vez.', // 9432febc
        'mcert.title': 'Certificados neste servidor', // f13d1acc
        'mcert.desc': 'Todos os certificados que este servidor usa, o que os usa, quando expiram e se são renovados por si sós. Os certificados Let\'s Encrypt são renovados automaticamente.', // 50f9d967
        'mcert.checking': 'Lendo os certificados…', // aed723bf
        'mcert.failed': 'Não foi possível ler os certificados, por isso nenhum é mostrado. Isso não significa que não exista nenhum. Nada foi alterado.', // 7e183773
        'mcert.again': 'Ler novamente', // d8cb92fa
        'mcert.kind.panel': 'Este painel', // 07b0bb2d
        'mcert.kind.default_https': 'Servidor HTTPS padrão', // ad80209b
        'mcert.kind.mail_host': 'Servidor de e-mail', // 2199aa61
        'mcert.source.letsencrypt': 'Let\'s Encrypt', // 3fc77638
        'mcert.source.uploaded': 'Certificado enviado', // 63aea46e
        'mcert.source.self_signed': 'Autoassinado: os navegadores avisam', // ef1442ce
        'mcert.source.external': 'Configurado fora do CelikPanel', // 6083fdae
        'mcert.source.none': 'Sem certificado', // 66759cc0
        'mcert.source.unknown': 'Não se sabe', // 117adf01
        'mcert.default.reject': 'Nenhum certificado é mostrado: uma conexão a um endereço que não pertence a nenhum site é recusada.', // 1c8247d7
        'mcert.default.placeholder': 'Um certificado provisório, que não indica nenhum site, é mostrado aos endereços que não pertencem a nenhum site.', // bb62b35e
        'mcert.state.not_needed': 'Ainda não é necessário: nenhum site atende por HTTPS.', // 11d47358
        'mcert.state.pending': 'Ainda não configurado.', // a833973d
        'mcert.state.failed': 'A última tentativa de configurá-lo falhou. A página Servidor web mostra o motivo e permite tentar novamente.', // e45563ac
        'mcert.state.owner': 'Configuração do próprio proprietário; o CelikPanel a deixa como está.', // 3a25b680
        'mcert.state.unknown': 'Não foi possível ler agora. Leia novamente em um minuto.', // 4cededd7
        'mcert.mail.pending': 'Ainda não há certificado para {name}. Os programas de e-mail podem mostrar avisos até que ele seja emitido.', // cfd1710b
        'mcert.expires': 'Expira em {date} ({days} dias restantes)', // cc8216e9
        'mcert.expired': 'Expirou em {date}', // 5bdf3f58
        'mcert.renew.automatic': 'Renovado automaticamente.', // fe4a3225
        'mcert.renew.manual': 'Renovado manualmente: instale o novo certificado antes que este expire.', // caf1f87f
        'mcert.renew.off': 'A renovação automática está desativada para este site; a página SSL dele a ativa.', // 226b1b14
        'mcert.renew.late': 'Já deveria ter sido renovado. A página SSL do site mostra por que não foi e permite tentar novamente.', // 7524efc4
        'mcert.renew.soon': 'Expira em breve e não é renovado por si só.', // 015d06bc
        'mcert.usedBy': 'Usado por: {list}', // 41e8eacf
        'mcert.use.panel': 'este painel', // 525922da
        'mcert.use.default_https': 'endereços que não pertencem a nenhum site', // 25673a06
        'mcert.use.mail_host': 'e-mail (IMAP, POP3, SMTP)', // 65806202
        'mcert.use.website': 'o site', // e4c56ea9
        'mcert.use.mail': 'e-mail de mail.{name}', // 05c2e32b
        'mcert.noSites': 'Nenhum site tem certificado ainda.', // 79b3078c
        'mcert.openSite': 'Abrir a página SSL dele', // 0fc50a5e
        'mcert.req.title': 'Solicitações de certificado (CSR)', // f6ae1e36
        'mcert.req.desc': 'Para um certificado comprado de uma autoridade paga. O CelikPanel cria a chave privada neste servidor e a mantém nele; você envia a solicitação à autoridade. Os certificados Let\'s Encrypt não precisam disso.', // 5eadfdff
        'mcert.req.new': 'Criar uma solicitação de certificado…', // 75eac9bf
        'mcert.req.dialogTitle': 'Criar uma solicitação de certificado', // 505b402e
        'mcert.req.names': 'Nomes de host, um por linha', // 5bbd80fa
        'mcert.req.namesHint': 'O primeiro nome é o nome comum. Um curinga é escrito como *.example.com. No máximo 50.', // 1f416614
        'mcert.req.keyType': 'Tipo de chave', // 90bb1f8c
        'mcert.req.key.ecdsa-p256': 'ECDSA P-256 (recomendado)', // 86236990
        'mcert.req.key.rsa-2048': 'RSA 2048', // da2ad3c5
        'mcert.req.key.rsa-3072': 'RSA 3072', // b8808169
        'mcert.req.key.rsa-4096': 'RSA 4096 (leva alguns segundos)', // df6916f3
        'mcert.req.make': 'Criar a solicitação', // 12fb35a1
        'mcert.req.close': 'Fechar', // 7d9eb7ac
        'mcert.req.made': 'A solicitação está pronta. Copie-a ou baixe-a e envie-a à autoridade certificadora.', // ac7cb472
        'mcert.req.copy': 'Copiar', // e21f935f
        'mcert.req.copied': 'Copiado.', // d249818e
        'mcert.req.copyFailed': 'O navegador não permitiu copiar; selecione o texto e copie-o.', // d3dd0db9
        'mcert.req.download': 'Baixar .csr', // 019a3098
        'mcert.req.keyKept': 'A chave privada fica neste servidor, em um arquivo que só o root pode ler ({path}). Ela nunca é mostrada no painel.', // de0efe95
        'mcert.req.installLater': 'Quando a autoridade enviar o certificado, use “Instalar o certificado emitido”: o painel verifica se ele corresponde à chave desta solicitação e o instala no site, com a chave que nunca sai deste servidor.', // 58b75276
        'mcert.req.install': 'Instalar o certificado emitido…', // f4822e66
        'mcert.inst.title': 'Instalar o certificado emitido para {name}', // af3cd368
        'mcert.inst.intro': 'Cole o certificado que a autoridade enviou (PEM, começando com -----BEGIN CERTIFICATE-----). Se vieram certificados intermediários, cole-os abaixo dele. Nunca cole uma chave privada: a chave desta solicitação já está neste servidor.', // 12b65743
        'mcert.inst.cert': 'Certificado (e cadeia)', // 163fd64e
        'mcert.inst.file': 'Ou leia-o de um arquivo', // 1a3c64c5
        'mcert.inst.site': 'Site ao qual se destina', // 0e91140c
        'mcert.inst.sitesChecking': 'Lendo os sites…', // 623c7e86
        'mcert.inst.sitesFailed': 'Não foi possível ler os sites, por isso nenhum pode ser escolhido. Feche a janela e tente novamente.', // 1b144b43
        'mcert.inst.noSites': 'Ainda não há nenhum site. Adicione primeiro o site e depois instale o certificado.', // 1190ed8d
        'mcert.inst.panelMail': 'O certificado do próprio painel e o do servidor de e-mail são renovados automaticamente com o Let’s Encrypt, por isso um certificado comprado vai para o site dele; o e-mail desse domínio então também o usa.', // 1d23a05e
        'mcert.inst.next': 'Continuar', // 31fbef16
        'mcert.inst.confirmTitle': 'Instalar em {site}?', // 728fa697
        'mcert.inst.confirmMessage': 'Primeiro, o painel verifica se o certificado foi emitido para a chave desta solicitação, se é válido agora e se abrange todos os nomes da solicitação; se não, nada muda. Depois, substitui o certificado de {site}, recarrega o servidor web e atualiza o e-mail do domínio. A chave privada nunca sai deste servidor.', // 626081ad
        'mcert.inst.confirm': 'Instalar', // 569ca49f
        'mcert.inst.progress': 'Instalando o certificado em {site}', // 6ba6fcd2
        'mcert.inst.done': 'O certificado está instalado e em uso em {site}.', // b117f454
        'mcert.inst.failed': 'O certificado não foi instalado.', // 53500ca4
        'mcert.req.failed': 'Não foi possível criar a solicitação.', // b09de666
        'mcert.req.none': 'Nenhuma solicitação aguarda um certificado.', // ad30e7bc
        'mcert.req.created': 'Criada em {date} · {key}', // a45b1437
        'mcert.req.fingerprint': 'SHA-256 da chave pública: {value}', // fd21c0bf
        'mcert.req.show': 'Mostrar a solicitação', // 04bebfe3
        'mcert.req.hide': 'Ocultar a solicitação', // ca9b64f1
        'mcert.req.discard': 'Excluir…', // b163bbda
        'mcert.req.discardTitle': 'Excluir a solicitação de {name}?', // 11d7839a
        'mcert.req.discardMessage': 'A chave privada dela é excluída deste servidor, por isso um certificado emitido para esta solicitação não pode mais ser usado. Isto não pode ser desfeito.', // baf3d910
        'mcert.req.discardConfirm': 'Excluir', // eb1a70e3
        'mcert.req.discarding': 'Excluindo a solicitação', // 657743b6
        'mcert.req.discarded': 'A solicitação e a chave dela foram removidas.', // c1ebd366
        'mcert.req.lost': 'Não chegou resposta, por isso não se sabe se foi feito. Nada foi enviado novamente; a lista é lida outra vez e mostra o que está no servidor.', // 6a40437d
        'mcert.req.discardFailed': 'Não foi possível excluir a solicitação.', // 6c7fa83c
    },
    setupDNS: {
        'setup.blocker.mailEnrollmentBusy': 'A renovação do certificado de e-mail está em andamento. Espere que ela termine e depois revise novamente este plano de configuração.', // 00e8eee0
        'setup.blocker.mailEnrollment': 'Não foi possível verificar a renovação independente do certificado de e-mail. O administrador deve verificar o serviço de renovação, as configurações do temporizador e se as compilações do painel e do agente correspondem; depois, revise o plano novamente.', // 5d50c394
        'setup.infrastructure.peerMailOwnName': 'O nome de host do e-mail do servidor pareado deve ser um nome próprio dele. Não pode ser o nome do painel, de e-mail ou de servidor de nomes deste servidor, nem a própria zona. Corrija o nome e depois revise o plano novamente.', // 78e9b678
        'setup.infrastructure.peerMailOutsideZone': 'O nome de host do e-mail do servidor pareado deve terminar com a zona DNS que está sendo preparada. Corrija o nome ou deixe-o em branco e adicione o registro onde esse nome é gerenciado; depois, revise o plano novamente.', // c68d814f
        'setup.infrastructure.reviewTitle': 'Registros DNS dos endereços dos servidores', // c4facfec
        'setup.infrastructure.reviewHelp': 'Estes são registros de infraestrutura desta configuração. Os registros que já correspondem são mantidos; os acréscimos são mostrados abaixo. Os sites, as caixas de correio e os outros registros DNS existentes são preservados. Alterações do proprietário que entrem em conflito exigem uma nova revisão.', // 4d21edec
        'setup.infrastructure.recordName': 'Nome', // dcd1d522
        'setup.infrastructure.recordType': 'Tipo', // baaddf70
        'setup.infrastructure.recordValue': 'Valor', // 8e37953d
        'setup.infrastructure.recordAction': 'Ação', // 64cff131
        'setup.infrastructure.keep': 'Manter', // 183f00f4
        'setup.infrastructure.add': 'Adicionar', // 9fd728c6
        'setup.infrastructure.delegation': 'No seu registrador, delegue esta zona aos servidores de nomes revisados e defina os endereços de host (glue) deles quando necessário. A configuração não altera nada no registrador. O servidor DNS secundário precisa responder com a cópia transferida antes que este par DNS possa ser marcado como pronto.', // 63de9473
        'setup.infrastructure.accessRequired': 'O registro DNS público necessário ainda não foi verificado. Siga as instruções acima sobre o registro e o gerenciamento do DNS; as solicitações de certificado esperam por esta verificação.', // 07ec686f
        'setup.infrastructure.accessMismatch': 'O DNS público retornou um endereço que não corresponde a este servidor. Corrija os registros A/AAAA afetados onde são gerenciados e deixe que a configuração os verifique novamente.', // 26d09e05
        'setup.infrastructure.primaryRequired': 'O servidor DNS principal não está pronto para este servidor DNS secundário. Prepare o servidor DNS principal e as permissões de transferência dele; a configuração verificará novamente o mesmo requisito.', // e38062e7
        'setup.infrastructure.unknown': 'O resultado da publicação do DNS ainda não é conhecido. O CelikPanel está verificando exatamente a operação salva. Não adicione a zona em outro lugar nem inicie uma segunda publicação enquanto o resultado é verificado.', // 61f04da8
        'setup.infrastructure.invalid': 'Revise a zona DNS e os nomes de host dos servidores. A zona deve pertencer a você, conter os endereços de servidor solicitados e ser atendida por este servidor DNS principal local.', // 27a708a1
        'setup.infrastructure.conflict': 'Registros DNS existentes ou a propriedade da zona entram em conflito com este plano. Analise o conflito informado e preserve as configurações do proprietário antes de preparar um plano atualizado.', // d69ce5a9
        'setup.kind.infrastructure_dns': 'Preparar os registros DNS dos endereços do servidor: {target}', // 2da8569c
        'setup.kind.access_dns': 'Verificar o DNS público antes da emissão do certificado: {target}', // c4f8a8f6
        'setup.guide.accessDNSPeerPanel': 'Se você usar o assistente de configuração do servidor DNS principal, inclua nele o nome do host do painel deste servidor como o nome do host do painel do servidor DNS secundário.', // 7e21205d
        'setup.guide.accessDNSExternalChecks': 'Verifique as respostas públicas A/AAAA e a delegação no provedor ou no servidor DNS principal que gerencia este endereço. Preserve os registros existentes. Um registro AAAA é opcional; se existir, deve apontar para este servidor.', // 75315e83
        'setup.guide.accessDNSRecord': 'A emissão do certificado exige este registro A público: {domain} → {ip}.', // 068fe595
        'setup.guide.accessDNSMismatch': 'O endereço público observado não corresponde a este servidor. Corrija os registros A/AAAA afetados; um registro AAAA é opcional e, se existir, deve apontar para este servidor.', // 61cb16e3
        'setup.guide.accessDNSUnknown': 'O registro público ainda não foi verificado. Este resultado, por si só, não determina se o registro está ausente ou se um servidor DNS está inacessível.', // 5a873d36
        'setup.guide.accessDNSSecondary': 'No servidor DNS principal {primary} ({primaryIP}), prepare o registro necessário e permita que este servidor DNS secundário transfira a zona.', // a8b7cc39
        'setup.guide.peerRecordAsking': 'Este servidor pede este registro ao servidor DNS principal {primary} pela conexão DNS autorizada. O servidor DNS principal o adiciona à zona dele, e o registro chega ao DNS público por transferência de zona; esta página se atualiza por si só.', // 2ae25c2d
        'setup.guide.peerRecordApplied': 'O servidor DNS principal {primary} criou este registro em {zone} a pedido deste servidor. Você não precisa fazer mais nada: agora ele se propaga para o DNS público pela transferência de zona e pelos caches dos resolvedores, o que pode levar alguns minutos, e esta verificação é aprovada por si só quando o registro estiver visível.', // ec3f663f
        'setup.guide.peerRecordPresent': 'O servidor DNS principal {primary} já tem este registro em {zone}. Você não precisa fazer mais nada: esta verificação é aprovada por si só quando o DNS público responder com ele, o que pode levar alguns minutos enquanto os caches dos resolvedores expiram.', // 1c6f33e7
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_CONFLICT': 'O servidor DNS principal {primary} não criou este registro: outro registro já usa este nome lá, e o servidor DNS principal mantém os registros do proprietário. Verifique esse registro no servidor DNS principal (Domínios, “Nome do próprio servidor”) e corrija-o ou adicione este registro manualmente.', // a5860d81
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_OUTSIDE_ZONE': 'O servidor DNS principal {primary} não criou este registro: o nome não está dentro de uma zona que a configuração do servidor preparou lá. Adicione o registro onde este nome é gerenciado, no servidor DNS principal ou no seu provedor de DNS.', // d2022734
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_ADDRESS': 'O servidor DNS principal {primary} não criou este registro: o endereço não é o que as configurações de DNS do servidor DNS principal conhecem para este servidor. Verifique os endereços do par DNS nos dois servidores ou adicione o registro manualmente.', // 5f86babe
        'setup.guide.peerRecordRefused.REMOTE_DNS_HOST_RECORD_ZONE_REVIEW': 'O servidor DNS principal {primary} não criou este registro e não alterou nada: a zona dele para este nome não pode receber registros deste servidor agora (por exemplo, está assinada com DNSSEC, ou esse servidor não consegue confirmar que a zona é dele). No servidor DNS principal, verifique essa zona em Domínios ou adicione este registro manualmente.', // 1463556c
        'setup.guide.peerRecordRefused.other': 'O servidor DNS principal {primary} não criou este registro. Adicione-o manualmente no servidor DNS principal ou no seu provedor de DNS.', // ddf567fb
        'setup.guide.peerRecordUnsupported': 'O servidor DNS principal {primary} não aceita pedidos de registro deste servidor: ele executa uma versão mais antiga, ou a conexão DNS foi revogada lá. Adicione o registro manualmente no servidor DNS principal ou no seu provedor de DNS.', // 6e92180f
        'setup.guide.peerRecordUnknown': 'O pedido deste registro ao servidor DNS principal {primary} ainda não foi respondido; isso não é uma falha. Este servidor pede novamente por si só, no máximo a cada dois minutos. Se o servidor DNS principal continuar inacessível, adicione o registro manualmente.', // 9115f030
        'setup.guide.peerRecordNoChannel': 'Este servidor não tem uma conexão DNS autorizada com o servidor DNS principal {primary}, por isso o registro não é pedido automaticamente. Adicione-o manualmente.', // 98b50cb8
        'setup.guide.accessDNSPrepared': 'A configuração tem um plano de registros revisado para {zone}. Verifique se o registrador a delega a {primary} e {secondary}, com endereços de host (glue) correspondentes, e se os dois servidores DNS respondem pela zona.', // 56f9edd0
        'setup.guide.accessDNSProvider': 'Crie ou corrija este registro no provedor de DNS ou no servidor DNS principal que o gerencia. Você não precisa criar um site em Domínios.', // 3171fc72
        'setup.guide.accessDNSChecks': 'Nos dois servidores autoritativos, verifique o acesso DNS em TCP/UDP 53, a delegação, a correspondência dos registros A/AAAA e o conteúdo da zona transferida. Os registros existentes devem ser preservados; a ausência de um registro AAAA não exige adicionar IPv6.', // 4e209450
        'setup.guide.accessDNSResume': 'Este pré-requisito é verificado automaticamente. Depois que for atendido, a mesma configuração continua. Para alterar os nomes ou endereços revisados, use “Editar o plano” abaixo.', // 456a1769
        'setup.guide.infrastructureDNS': 'Preparando os registros de infraestrutura revisados em {zone}. Os registros existentes que correspondem são mantidos; isto não cria um site nem uma caixa de correio de cliente.', // 056a4ca2
        'setup.guide.infrastructureDNSWaiting': 'A publicação do DNS está aguardando o serviço DNS necessário ou a verificação pelo servidor pareado. Verifique o requisito informado antes de alterar registros existentes.', // fdf94828
        'setup.guide.infrastructureDNSPeer': 'Se o servidor DNS secundário {peer} ({peerIP}) ainda não foi configurado, inicie a configuração de DNS dele agora. Se já estiver configurado, verifique a relação de transferência e a conectividade DNS dele.', // ab019d65
        'setup.guide.primaryDNSWaiting': 'Este servidor DNS secundário está aguardando o servidor DNS principal {primary} ({primaryIP}). Inicie ou conclua a configuração de DNS do servidor DNS principal e permita que este servidor DNS secundário transfira as zonas dele. A configuração completa de hospedagem do servidor DNS principal não precisa terminar antes.', // 05bb3cfc
        'setup.mailChoice.loading': 'Carregando a pergunta sobre o servidor de e-mail…', // d3c57810
        'setup.mailChoice.loadFailed': 'Não foi possível carregar esta parte da página, a pergunta sobre o servidor de e-mail. Nada foi alterado. Clique em “Tentar novamente”; você também pode remover o Exim por conta própria em um terminal com o comando abaixo, e o restante da configuração funciona como de costume.', // ccd287c8
    },
    setupMailChoice: {
        'setup.mailChoice.title': 'Este servidor veio com o Exim, um servidor de e-mail. Qual servidor de e-mail este servidor deve usar?', // 32ed4d0f
        'setup.mailChoice.postfix': 'Postfix (recomendado)', // 8b95bf18
        'setup.mailChoice.postfixHelp': 'O Exim é removido, e esta configuração prepara o e-mail com o Postfix.', // 080d1739
        'setup.mailChoice.remove': 'Remover o Exim…', // 25011b39
        'setup.mailChoice.keep': 'Manter o Exim', // 21cf21a4
        'setup.mailChoice.keepHelp': 'O Exim fica exatamente como está, e o gerenciamento dele continua com você. O CelikPanel não configura o e-mail neste servidor. Você pode mudar isso depois em Componentes.', // 18f96d47
        'setup.mailChoice.terminal': 'Remova-o por conta própria em um terminal', // 4a7ac8c6
        'setup.mailChoice.pending': 'Ainda não se sabe como a última remoção do Exim terminou. Esta página continua verificando por si só; você não precisa recarregá-la.', // 66fbb940
        'setup.mailChoice.confirmTitle': 'Remover o Exim?', // 6b6f69b3
        'setup.mailChoice.confirmIntro': 'O CelikPanel só remove o Exim quando você confirma aqui. Isto é o que a remoção exclui:', // f204c12d
        'setup.mailChoice.stays': 'A conta de sistema Debian-exim, criada pelos pacotes do Exim, permanece no servidor.', // 5c77715f
        'setup.mailChoice.after': 'Depois disso, o e-mail pode ser escolhido, e esta configuração o prepara com o Postfix.', // 06915d0f
        'setup.mailChoice.refused': 'O CelikPanel não pode remover o Exim daqui: algo neste servidor ainda precisa dele, ou o gerenciador de pacotes removeria mais do que o Exim. Nada foi alterado. Remova-o por conta própria em um terminal (o comando está abaixo da pergunta); esta página percebe por si só quando ele não está mais lá.', // f3c58677
        'setup.mailChoice.refusedInstalls': 'Remover o Exim faria o gerenciador de pacotes instalar {packages}, porque {needers}, com instalação neste servidor, precisa de um servidor de e-mail. Uma remoção nunca instala nada, por isso o CelikPanel a recusa. Nada foi alterado.', // ed9c62f0
        'setup.mailChoice.refusedInstallsNext': 'Quem deve agir: você, o proprietário do servidor. Próximo passo: se você não precisa de {needers}, remova-o por conta própria em um terminal com este comando (o gerenciador de pacotes lista o que remove e pergunta antes) e depois clique em “Remover o Exim…” novamente. Ou mantenha o Exim: nada muda.', // 68f440b8
        'setup.mailChoice.refusedInstallsUnknown': 'Remover o Exim faria o gerenciador de pacotes instalar {packages} no lugar dele. Uma remoção nunca instala nada, por isso o CelikPanel a recusa. Nada foi alterado. Quem deve agir: você, o proprietário do servidor. Próximo passo: descubra qual pacote instalado precisa de um servidor de e-mail, remova-o por conta própria em um terminal e depois clique em “Remover o Exim…” novamente. Ou mantenha o Exim: nada muda.', // 3cefa530
        'setup.mailChoice.refusedInstallsNow': 'O gerenciador de pacotes agora instalaria {packages}, e uma remoção nunca instala nada, por isso nada foi alterado. A janela se abre novamente e informa o motivo e o que você pode fazer.', // 0939409d
        'setup.mailChoice.refusedOthers': 'Nada foi alterado. Quem deve agir: você, o proprietário do servidor. Próximo passo: decida primeiro sobre esses pacotes. Remova-os por conta própria em um terminal e depois clique em “Remover o Exim…” novamente, ou remova o Exim por conta própria com o comando abaixo da pergunta (o gerenciador de pacotes então também lista esses pacotes e pergunta antes de removê-los). Esta página percebe por si só quando o Exim não está mais lá.', // b1c79de3
        'setup.mailChoice.confirm': 'Remover o Exim', // e1a17cda
        'setup.mailChoice.progress': 'Removendo o Exim', // 6f978520
        'setup.mailChoice.step.check': 'Verificando se o Exim pode ser removido', // e32c91f6
        'setup.mailChoice.step.remove': 'Removendo os pacotes do Exim e a pasta de configurações dele', // 465453ec
        'setup.mailChoice.step.removeNote': 'Isto normalmente leva menos de um minuto. Você não precisa fazer nada.', // 1f1c5112
        'setup.mailChoice.step.firewall': 'Atualizando o firewall', // e1490134
        'setup.mailChoice.step.refresh': 'Lendo novamente os programas deste servidor', // 94550a57
        'setup.mailChoice.done': 'O Exim foi removido. Esta página agora lê novamente os programas do servidor; assim que eles mostrarem que nada mais ocupa o lugar do servidor de e-mail, o e-mail é escolhido, e esta configuração o prepara com o Postfix.', // 30c98855
        'setup.mailChoice.doneAlso': '{packages} também saiu com ele, como você confirmou.', // 520ae824
        'setup.mailChoice.doneRemoved': 'Pacotes removidos: {packages}.', // 369bf255
        'setup.mailChoice.doneKept': 'Uma cópia de {n} arquivo(s) que você tinha nas configurações dos pacotes removidos está em {dir}, que só o root pode ler.', // 0d590994
        'setup.mailChoice.keptTitle': 'Mantido', // c159e746
        'setup.mailChoice.refusedNow': 'O Exim não foi removido.', // d6d356f9
        'setup.mailChoice.blockedNext': 'Nada foi alterado. Quem deve agir: você, o proprietário do servidor. Próximo passo: faça o que o motivo indica e depois clique em “Remover o Exim…” novamente, ou remova o Exim por conta própria em um terminal. A configuração continua por si só quando o Exim não estiver mais lá.', // d560705e
        'setup.mailChoice.unknown': 'A conexão com o painel se perdeu enquanto o Exim era removido, e ainda não foi possível ler como isso terminou. Nada foi enviado novamente. Quem deve agir: ninguém por enquanto. Esta página continua verificando e só oferece a remoção novamente quando o fim dessa remoção for conhecido.', // c649f414
        'setup.mailChoice.busy': 'Outro programa está usando o gerenciador de pacotes agora (por exemplo, a verificação de atualizações do painel ou uma instalação), por isso ainda não foi possível verificar o que a remoção do Exim leva junto. Nada foi alterado, e você não precisa fazer nada: esta janela verifica novamente por si só a cada poucos segundos.', // 819648ff
        'setup.mailChoice.held': 'Outra alteração está em andamento neste servidor (por exemplo, uma alteração em Componentes), por isso não foi possível ler novamente os programas dele agora. Nada foi alterado. Quem deve agir: ninguém; quando essa alteração terminar, clique em “Tentar novamente”.', // ce8d18e1
        'setup.mailChoice.alsoBsdMailx': 'Com esta mesma confirmação, a remoção também leva o bsd-mailx. Ele dá ao terminal o comando mail e precisa de um servidor de e-mail neste servidor, por isso sai junto com o Exim (caso contrário, o gerenciador de pacotes o manteria instalando outro servidor de e-mail). Se você alterou o arquivo de configurações dele, /etc/mail.rc, uma cópia é guardada antes no mesmo lugar. Depois que o Postfix estiver configurado, você pode instalá-lo novamente com este comando:', // 81ea3974
        'setup.mailChoice.alsoUnused': 'A lista também contém {packages}. Eles foram instalados automaticamente, somente para os pacotes removidos aqui, e nada mais neste servidor os usa; por isso, o gerenciador de pacotes também os remove.', // b4888b3b
        'setup.mailChoice.after.firewall': 'O Exim foi removido. Depois, não foi possível atualizar o firewall, por isso ele talvez ainda permita as portas que o Exim usava. Quem deve agir: você, o proprietário do servidor. Próximo passo: abra Componentes e revise o firewall ali antes de continuar. Esta página lê novamente os programas do servidor por si só.', // 7652748c
        'setup.mailChoice.after.mailFilter': 'O Exim foi removido. Depois, não foi possível conectar novamente os filtros de e-mail. Quem deve agir: você, o proprietário do servidor. Próximo passo: abra Componentes e revise o fluxo de e-mails ali antes de continuar. Esta página lê novamente os programas do servidor por si só.', // 9b0f788b
        'setup.mailChoice.after.refresh': 'A remoção do Exim alterou o servidor, mas o painel não conseguiu ler novamente os programas do servidor, por isso ainda não se sabe se o Exim saiu por completo. Quem deve agir: ninguém por enquanto. Esta página os lê novamente por si só; a pergunta desaparece quando eles mostrarem que o Exim não está mais lá.', // 29411b9a
        'setup.mailChoice.after.partial': 'O Exim foi parado, mas não foi possível remover todos os pacotes dele. Quem deve agir: você, o proprietário do servidor. Próximo passo: remova o Exim por conta própria em um terminal com o comando abaixo da pergunta. Esta página percebe por si só quando o Exim não está mais lá.', // b0c3d6d9
        'setup.mailChoice.after.other': 'A remoção do Exim alterou o servidor, mas uma etapa posterior não terminou. Quem deve agir: você, o proprietário do servidor. Próximo passo: abra Componentes e verifique o Exim ali. Esta página lê novamente os programas do servidor por si só.', // 05fb3f64
        'setup.mailChoice.changed': 'Nada foi alterado: o que a remoção do Exim leva junto mudou depois que a janela o mostrou (outra operação de pacotes ocorreu, ou um pacote foi instalado ou removido). Quem deve agir: você. Próximo passo: leia o que a janela diz agora; ela se abre novamente por si só. Confirme somente se isso ainda for adequado para você.', // 0169d43e
        'setup.mailChoice.simFailed': 'Nada foi alterado: o gerenciador de pacotes não conseguiu mostrar o que a remoção do Exim leva junto. Quem deve agir: você, o proprietário do servidor. Próximo passo: clique em “Remover o Exim…” novamente em um minuto. Se continuar falhando, execute no servidor a verificação do próprio gerenciador de pacotes (apt-get check) e corrija o que ela informar.', // 088764db
        'setup.mailChoice.notConfirmable': 'Nada foi alterado: foi pedido que a remoção levasse junto um pacote que o CelikPanel nunca remove com o Exim. Quem deve agir: você. Próximo passo: clique em “Remover o Exim…” novamente; a janela lê outra vez o que a remoção leva junto.', // 09a9d49a
        'setup.mailChoice.unknownAnswer': 'A resposta do painel sobre a remoção não chegou, por isso ainda não se sabe se o Exim foi removido. Nada foi enviado novamente. Quem deve agir: ninguém por enquanto. Esta página continua verificando essa remoção e lê novamente os programas do servidor; “Remover o Exim…” fica desativado até que o fim dela seja conhecido.', // 49ec8e79
        'setup.mailChoice.failedBeforeChange': 'Nada foi alterado. Quem deve agir: você, o proprietário do servidor. Próximo passo: clique em “Remover o Exim…” novamente em um minuto; se falhar outra vez, remova o Exim por conta própria em um terminal com o comando abaixo da pergunta.', // 1795fa27
    },
    siteLimitsLane: {
        'slim.event.memory': 'Os programas usaram toda a memória deles ({time}); o kernel parou um programa {count} vezes no total.', // 51839f86
        'slim.event.tasks': 'Os programas atingiram o limite de processos ({time}); novos processos não puderam iniciar, {count} vezes no total.', // 24f135b3
        'slim.event.cpu': 'Os programas ficaram mais lentos ao atingir o limite de processador ({time}); nada foi parado.', // eb9dae36
        'slim.event.tasks_peak': 'Os programas atingiram o limite de processos (visto na leitura de {time}); o kernel deste servidor não conta quantas vezes, nem se um novo processo foi recusado.', // bf1dd033
        'slim.event.limitThen': 'O limite na ocasião: {limit}.', // 3ac99b23
        'slim.place.restarting': 'não está em execução: ele para, e o systemd continua a iniciá-lo novamente; o log dele informa o motivo (sudo journalctl -u {name})', // 2968cecd
        'slim.who.bound': 'o padrão do servidor, que também limita o revendedor (aumenta quando o revendedor recebe um limite próprio)', // e27d16e0
        'slim.who.boundReseller': 'o padrão do servidor; o administrador do servidor pode aumentá-lo para você', // 56c6e702
        'slim.kept.unverified': 'iniciado novamente; ainda não se sabe se está em execução onde estava antes', // e374d0f9
        'slim.kept.not_answering': 'está em execução onde estava, mas não responde mais onde escutava antes', // 06584e2e
        'slim.kept.look': '{unit}: {state}. Consulte primeiro: sudo systemctl status {name} e o log dele, sudo journalctl -u {name}. Depois, clique em “Tentar novamente”: o painel verifica outra vez e reinicia somente um programa que não esteja em execução onde estava antes.', // b8e87dde
        'slim.kept.runsNoPort': 'Recolocados onde estavam e em execução ali, mas sem escutar em nenhuma porta, como informou o retorno anterior: {list}. Se um programa deveria responder em uma porta, leia o log dele (sudo journalctl -u com o nome dele).', // 791a510a
        'slim.dbOnUser': 'Usuários de banco de dados cujo próprio padrão foi alterado no usuário em si (pelo proprietário do servidor ou pela sessão do próprio usuário; o CelikPanel não o impõe novamente): {list}.', // 93460247
        'slim.kept.notRunning': '{unit} não está em execução agora: foi recolocado onde estava, com o arquivo anterior, mas não voltou a iniciar ali. Leia o log dele (sudo journalctl -u {name}) e depois clique em “Tentar novamente” ou inicie-o na página dele. Nada mais foi alterado.', // 7482a9e0
        'slim.move.failedUnit': '{unit} não funcionou dentro dos limites: {reason}. O log dele informa o motivo: sudo journalctl -u {name}.', // ad538bf6
        'slim.move.back': 'Recolocados onde estavam, novamente em execução: {list}.', // 0a90c2bf
        'slim.move.backStopped': 'Recolocados como estavam, sem execução (já não estavam em execução antes da passagem): {list}.', // 12b58511
        'slim.move.backNot': '{unit}: recolocado com o arquivo anterior, mas {reason}. O cartão informa o que fazer.', // 6f9f5063
        'slim.reason.not_running': 'não estava em execução {seconds} segundos depois de reiniciado', // 3dac061d
        'slim.reason.restarting': 'continuou parando, e o systemd continuou a iniciá-lo novamente, durante {seconds} segundos depois de reiniciado', // 319fd89c
        'slim.reason.still_starting': 'ainda estava iniciando {seconds} segundos depois de reiniciado', // 7844fd62
        'slim.reason.not_in_slice': 'não estava em execução no lugar dele {seconds} segundos depois de reiniciado', // 563dc96c
        'slim.reason.not_listening': 'não voltou a responder na porta {ports} em {seconds} segundos', // 07e01aea
        'slim.reason.not_listening_many': 'não voltou a responder em todas as portas dele ({ports}) em {seconds} segundos', // 405fecde
        'slim.reason.no_port_many': 'não respondeu em nenhuma das portas dele ({ports}) em {seconds} segundos', // 7e4c1508
        'slim.reason.restart_failed': 'o sistema se recusou a reiniciá-lo', // 8547a5de
        'slim.reason.write_failed': 'não foi possível gravar o arquivo dele', // 0add3895
        'slim.reason.record_failed': 'não foi possível gravar o registro da passagem', // 45cfa205
        'slim.reason.unread': 'não foi possível ler onde ele está em execução', // f0588ae4
        'slim.reason.ports_unread': 'não foi possível ler em {seconds} segundos se ele responde em uma porta', // 6b780d9d
        'slim.reason.other': 'por um motivo que esta página não sabe descrever; o log do agente o indica (sudo journalctl -u celikpanel-agent)', // e99a336a
        'slim.why.another_move': 'Outra passagem para os limites de um site está em andamento; nada foi alterado. Tente novamente quando ela terminar.', // e3019446
        'slim.why.site_busy': 'O site está sendo alterado agora (por exemplo, excluído); nada foi transferido. Leia novamente a página dele em um minuto.', // 7c188c45
        'slim.why.kept_earlier': 'Não foi possível desfazer por completo uma passagem anterior, por isso nada novo foi transferido. O cartão desse site indica cada programa que restou e o próximo passo.', // 94bcb55e
        'slim.why.unsupported': 'Este servidor não consegue aplicar os limites de um site; nada foi transferido.', // 16d31713
        'slim.why.update_running': 'A atualização do painel está em andamento; nada foi transferido. Clique em “Tentar novamente” depois que a atualização terminar.', // 0a975f7d
        'slim.why.update_unreadable': 'Não se sabe se a atualização do painel está em andamento: não foi possível ler um dos registros dela. Nada foi transferido. O log do agente o indica (sudo journalctl -u celikpanel-agent). O registro ilegível de um pedido de atualização deixa de valer por si só, no máximo 31 minutos depois da última alteração; o da pasta da própria atualização, quando ela puder ser lida.', // f7b746e3
        'err.SERVICE_APP.site_limits_update_running': 'A atualização do painel está em andamento; nada foi transferido. Clique em “Tentar novamente” depois que a atualização terminar.', // 0a975f7d
        'slim.why.other': 'A passagem não foi executada; nada foi transferido. O log do agente informa o motivo (sudo journalctl -u celikpanel-agent).', // 7218718e
        'limits.preview.sitesStopped.one': 'Os programas de 1 site usam agora mais do que um limite reduzido. Ao salvar, um programa acima do limite de memória é parado imediatamente; no limite de processos, nenhum novo processo inicia, e os que estão em execução continuam:', // 29ea55e8
        'limits.preview.part.memory': 'memória em uso: {used}, novo limite {limit}', // 2e49bf83
        'limits.preview.part.tasks': '{used} processos, novo limite {limit}', // ded3d6ed
        'limits.preview.more': '+{n} mais', // 405502ba
        'rights.plan.narrowing.one': '1 conta segue este plano. O que for retirado continua funcionando onde é usado, mas não pode ser escolhido novamente. Salvar?', // 1dd0ef3d
        'rights.plan.narrowingReseller.one': '1 revendedor segue este plano, com os planos e clientes dele. O que for retirado continua funcionando onde é usado, mas não pode ser escolhido novamente. Salvar?', // 8cfdea9c
        'pnow.site_move_kept.body_tasks_none': 'As tarefas agendadas do site não estão em execução: o crontab delas foi esvaziado, e os temporizadores estão desativados. Elas voltam a ser executadas quando o administrador clicar em “Tentar novamente” no cartão do site. Nada se perdeu: o registro do CelikPanel guarda o crontab. Nenhum site é transferido até que isso seja resolvido.', // 386bd3ea
        'pnow.site_move_kept.body_tasks_timers': 'As tarefas agendadas do site são executadas como temporizadores dentro dos limites dele; o retorno delas ao cron não terminou. O administrador clica em “Tentar novamente” no cartão do site. Nada se perdeu: o registro do CelikPanel guarda o crontab. Nenhum site é transferido até que isso seja resolvido.', // 1f56c282
        'pnow.site_move_kept.body_tasks_cron': 'As tarefas agendadas do site são executadas pelo cron, como antes; restaram arquivos de temporizador do site, desativados. O administrador clica em “Tentar novamente” no cartão do site: eles são removidos quando o crontab contém as tarefas registradas do site (o cartão informa o que mais fazer). Nenhum site é transferido até que isso seja resolvido.', // 4cbfc7f6
        'pnow.site_move_kept.body_stopped': 'Fora de execução agora: {other}. Foi recolocado onde estava, com o arquivo anterior, mas não voltou a iniciar. O administrador do servidor lê o log do próprio programa (sudo journalctl -u com o nome dele) e depois clica em “Tentar novamente” no cartão do site ou o inicia na página dele. Nada mais foi alterado; nenhum site é transferido até que isso seja resolvido.', // bf190a02
        'pnow.site_limits_unapplied.title_one': 'Os novos limites de site ainda não chegaram a 1 site', // 8d3adf27
        'pnow.site_limits_unapplied.body_one': 'Depois de uma alteração de limites ({domain}), 1 site ainda está com os limites anteriores ({other}). O CelikPanel tenta novamente a cada hora; esta linha desaparece quando todos os sites tiverem os novos.', // fd719524
        'pnow.site_limits_unapplied.title_unchecked': 'Não se sabe se os novos limites de site chegaram a todos os sites', // b3d0b82f
        'pnow.site_limits_unapplied.body_unknown': 'Depois de uma alteração de limites ({domain}), não se sabe se os novos limites chegaram a {unknown} ({why}). O CelikPanel tenta novamente a cada hora; o log do agente informa o motivo (sudo journalctl -u celikpanel-agent).', // 78e35128
        'pnow.site_limits_unapplied.title_mixed': 'Os novos limites de site não chegaram a todos os sites', // 9c850fb2
        'pnow.site_limits_unapplied.body_mixed': 'Depois de uma alteração de limites ({domain}), os limites anteriores ainda valem para {lacking} ({other}); para {unknown}, não se sabe se os novos chegaram ({why}). O CelikPanel tenta novamente a cada hora; esta linha desaparece quando todos os sites tiverem os novos.', // 9406d1f4
        'slim.sites.one': '1 site', // ab62b342
        'slim.sites.many': '{n} sites', // 54a7deb8
        'slim.applyReason.unchecked': 'não foi possível ler o que os programas em execução deles usam', // 8505e4f7
        'slim.applyReason.kernel_differs': 'o kernel ainda mantém os valores anteriores', // 2a5ab6dd
        'slim.applyReason.write_failed': 'não foi possível gravar o arquivo de limites deles', // 1d4ff685
        'slim.applyReason.refused': 'o arquivo de limites deles foi recusado', // 0e211ead
        'slim.applyReason.out_of_range': 'os limites estão fora do intervalo permitido', // cfe48935
        'slim.applyReason.agent_unreachable': 'o agente do painel não respondeu', // 20837d3a
        'slim.applyReason.agent_refused': 'o agente do painel não aceitou a alteração', // 51a26dff
        'slim.applyReason.other': 'o log do agente informa o motivo: sudo journalctl -u celikpanel-agent', // 8e117a40
        'slim.auto.running': 'Os sites estão passando para os limites deles ({done} / {total}) — você não precisa fazer nada.', // 525506ec
        'slim.auto.notMoved': 'O painel não conseguiu passar este site para os limites dele por si só, por isso ele ainda funciona fora deles, e não há nova tentativa automática.', // d54d2d17
        'slim.auto.why.unknown': 'O painel não sabe como a passagem dele terminou (o painel ou o agente pode ter parado durante ela, ou o servidor não respondeu). Nada foi transferido uma segunda vez; clique em “Tentar novamente”.', // b7a6b9b9
        'slim.auto.why.kept': 'A última passagem dele não terminou; ela foi resolvida desde então, e o site ficou como está agora. Clique em “Tentar novamente”.', // ae2b29b2
        'slim.auto.why.stayed': 'Os programas dele estão dentro dos limites, mas as tarefas agendadas continuam no cron: uma linha mantém o crontab inteiro lá, e a página “Tarefas agendadas” do site a indica. Quando essa linha for alterada, clique em “Tentar novamente”.', // f4b4d26f
        'slim.auto.why.failed': 'A passagem parou, e o site foi restabelecido como estava; nada mais foi alterado. O log do agente informa o motivo (sudo journalctl -u celikpanel-agent); depois, clique em “Tentar novamente”.', // a17cd200
        'slim.auto.why.waited': 'O servidor ficou ocupado por horas (outra alteração, a atualização do painel ou outra passagem), por isso o site não foi transferido; nada foi alterado. Clique em “Tentar novamente”.', // 67963523
        'slim.auto.why.limits_unread': 'Não foi possível ler os limites deste site no painel, por isso nada foi alterado. Clique em “Tentar novamente”.', // fc6479c3
        'slim.auto.putBack': 'As tarefas agendadas dele voltaram ao cron de propósito, por isso o painel deixa este site como está até que você o transfira novamente aqui.', // f48cffe6
        'pnow.site_auto_move_failed.title': '{domain} não está dentro dos limites dele', // 847a9096
        'pnow.site_auto_move_failed.body': 'O painel não conseguiu passar este site para os limites dele por si só, e não há nova tentativa automática. O administrador clica em “Tentar novamente” quando o motivo abaixo estiver resolvido.', // ec07d1dd
        'pnow.site_auto_move_failed.action': 'Tentar novamente', // d8b8392e
        'slim.auto.outside': 'Este site funciona fora dos limites dele, e o painel não o passa para eles novamente por si só.', // 44d3cf77
        'slim.auto.why.outside_again': 'Estava dentro dos limites e funciona fora deles novamente; nada foi alterado. Clique em “Tentar novamente”.', // 9ee75eed
        'slim.auto.why.outside': 'Nenhuma passagem do painel está em andamento para ele; nada foi alterado. Clique em “Tentar novamente”.', // 0ce40582
        'slim.auto.why.notFinished': 'A passagem parou antes de o site ficar dentro dos limites, e não informou se ele foi restabelecido; o cartão mostra onde cada programa está em execução agora. O log do agente informa o motivo (sudo journalctl -u celikpanel-agent); depois, clique em “Tentar novamente”.', // 8f9a8c23
        'slim.auto.why.programsBack': 'As tarefas agendadas dele passaram para os limites, mas os programas não iniciaram ali e foram recolocados onde estavam. O log do agente informa o motivo (sudo journalctl -u celikpanel-agent); depois, clique em “Tentar novamente”.', // dbb07218
        'slim.auto.why.tasksRefused': 'As tarefas agendadas dele não foram transferidas e ainda são executadas pelo cron, sem alteração. O log do agente informa o motivo (sudo journalctl -u celikpanel-agent); depois, clique em “Tentar novamente”.', // e37b5fa5
        'slim.auto.why.record': 'Durante horas, não foi possível ler ou gravar o registro que o próprio painel mantém da passagem, por isso o site não foi transferido; nada foi alterado. O log do painel informa o motivo (sudo journalctl -u celikpanel-panel); depois, clique em “Tentar novamente”.', // a39c2d18
        'slim.auto.wait.update': 'Os sites estão aguardando a passagem para os limites deles ({done} / {total}): a atualização do painel está sendo instalada. Continua por si só; você não precisa fazer nada.', // e4a442a5
        'slim.auto.wait.wanted': 'Os sites estão aguardando a passagem para os limites deles ({done} / {total}): o painel os retém para a atualização que você pediu, por até 30 minutos a partir do pedido. Inicie a atualização novamente agora.', // 00ae3324
        'slim.auto.wait.host': 'Os sites estão aguardando a passagem para os limites deles ({done} / {total}): outra alteração está em andamento no servidor. Continua por si só; você não precisa fazer nada.', // 81eedd54
        'slim.auto.wait.move': 'Os sites estão aguardando a passagem para os limites deles ({done} / {total}): a passagem de outro site para os limites dele está em andamento. Continua por si só; você não precisa fazer nada.', // f05855fc
        'slim.auto.wait.site': 'Os sites estão aguardando a passagem para os limites deles ({done} / {total}): um site está sendo alterado agora. Continua por si só; você não precisa fazer nada.', // b6e72262
        'slim.auto.wait.record': 'Os sites estão aguardando a passagem para os limites deles ({done} / {total}): não foi possível ler ou gravar o registro que o próprio painel mantém da passagem. O painel tenta novamente por si só; se isso permanecer, o log dele informa o motivo (sudo journalctl -u celikpanel-panel).', // 4ce68ef3
        'pnow.site_auto_move_failed.body_outside': 'Este site funciona fora dos limites dele, e o painel não o passa para eles novamente por si só. O administrador clica em “Tentar novamente”.', // 42da66cf
        'pnow.site_auto_move_unread.title': 'Os sites ainda não estão dentro dos limites deles: o painel não consegue lê-los', // c2dd78ef
        'pnow.site_auto_move_unread.body': 'Há uma hora o painel não consegue ler os sites, porque o agente do CelikPanel não respondeu; os sites fora dos limites ainda não passam para eles. O administrador verifica o agente: sudo systemctl status celikpanel-agent, e o log dele: sudo journalctl -u celikpanel-agent. O painel lê novamente a cada 10 minutos e continua por si só assim que conseguir; esta linha então desaparece.', // b535066f
        'pnow.site_auto_move_unread.body_sites': 'Há uma hora o painel não consegue ler a própria lista de sites, por isso os sites fora dos limites ainda não passam para eles. O administrador lê o log do painel: sudo journalctl -u celikpanel-panel. O painel lê novamente a cada 10 minutos e continua por si só assim que conseguir; esta linha então desaparece.', // 9ebd2966
        'pnow.site_auto_move_unread.action': 'Abrir Monitoramento', // 19ef7c4d
        'slim.auto.wait.finishing': 'Os sites estão aguardando a passagem para os limites deles ({done} / {total}): a atualização do painel está instalada, mas a última etapa dela, reativar a renovação automática de certificados (Certbot), não terminou. O servidor repete essa etapa por si só, até três vezes; os sites passam para os limites por si sós quando ela estiver concluída. Se ela não terminar, o administrador lê o log de recuperação, que informa o que a parou e como continuar: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50.', // 65e315b6
        'slim.auto.wait.build': 'Os sites estão aguardando a passagem para os limites deles ({done} / {total}): o agente do CelikPanel executa uma compilação diferente da do painel. Isso é normal por um momento durante a atualização do painel e acaba por si só quando ela termina; os sites então passam para os limites por si sós. Se permanecer, o administrador lê o log de recuperação, que informa o que parou a atualização e como continuar: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50.', // 0e060c6a
        'slim.auto.why.finishing': 'O site esperou horas pela passagem, e a atualização do painel, que está instalada, ainda não concluiu a última etapa: reativar a renovação automática de certificados (Certbot). Nada foi transferido. O administrador lê o log de recuperação, que informa o que a parou e como continuar: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Quando essa etapa estiver concluída, clique em “Tentar novamente”.', // f8cb2ea4
        'slim.auto.why.build': 'O site esperou horas pela passagem, porque o agente do CelikPanel executa uma compilação diferente da do painel. Nada foi transferido. Normalmente isso acaba por si só quando a atualização do painel termina; como já dura tanto tempo, o administrador lê o log de recuperação, que informa o que parou a atualização e como continuar: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Depois, clique em “Tentar novamente”.', // 57a97c36
        'slim.why.update_finishing': 'A atualização do painel está instalada, mas a última etapa dela, reativar a renovação automática de certificados (Certbot), não terminou, por isso nada foi transferido. O servidor repete essa etapa por si só, até três vezes; se ela não terminar, o administrador lê o log de recuperação, que informa o que a parou e como continuar: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Clique em “Tentar novamente” quando ela estiver concluída.', // c620de57
        'slim.why.build': 'O agente do CelikPanel executa uma compilação diferente da do painel, por isso nada foi transferido. Isso é normal por um momento durante a atualização do painel e acaba por si só quando ela termina; depois, clique em “Tentar novamente”. Se permanecer, o administrador lê o log de recuperação: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50.', // 04ff06cb
        'pnow.site_auto_move_unread.title_record': 'Os sites ainda não estão dentro dos limites deles: o painel não consegue ler o próprio registro das passagens', // 79e204e2
        'pnow.site_auto_move_unread.body_record': 'Não é possível ler o registro que o próprio painel mantém das passagens dos sites para os limites deles (ou dos sites cujas tarefas voltaram ao cron de propósito); por isso, nenhum site passa para os limites por si só, e os sites fora dos limites não são indicados aqui um a um. Nada foi alterado. O administrador lê o log do painel: sudo journalctl -u celikpanel-panel. Quando o registro puder ser lido, esta linha desaparece, e os sites fora dos limites são mostrados aqui com “Tentar novamente”.', // d0b6a784
        'slim.tasksOnly': 'As tarefas agendadas do site passaram para os limites dele; os programas, não: {why}', // 7780b50f
        'slim.tasksOnly.another_move': 'outra passagem para os limites de um site está em andamento. Clique em “Tentar novamente” quando ela terminar.', // e451e3d7
        'slim.tasksOnly.site_busy': 'o site está sendo alterado agora (por exemplo, excluído). Leia novamente a página dele em um minuto.', // 66d47474
        'slim.tasksOnly.kept_earlier': 'não foi possível desfazer por completo uma passagem anterior. O cartão desse site indica cada programa que restou e o próximo passo.', // c3f5406b
        'slim.tasksOnly.unsupported': 'este servidor não consegue aplicar os limites de um site.', // d8958d9f
        'slim.tasksOnly.update_running': 'a atualização do painel está em andamento. Clique em “Tentar novamente” depois que a atualização terminar.', // b1e7af41
        'slim.tasksOnly.update_unreadable': 'não se sabe se a atualização do painel está em andamento, porque não foi possível ler um dos registros dela. O log do agente o indica (sudo journalctl -u celikpanel-agent). O registro ilegível de um pedido de atualização deixa de valer por si só, no máximo 31 minutos depois da última alteração; o da pasta da própria atualização, quando ela puder ser lida. Depois, clique em “Tentar novamente”.', // e0eaddf8
        'slim.tasksOnly.update_finishing': 'a atualização do painel está instalada, mas a última etapa dela, reativar a renovação automática de certificados (Certbot), não terminou. O servidor repete essa etapa por si só, até três vezes; se ela não terminar, o administrador lê o log de recuperação: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Clique em “Tentar novamente” quando ela estiver concluída.', // 00aa0172
        'slim.tasksOnly.build': 'o agente do CelikPanel executa uma compilação diferente da do painel. Isso é normal por um momento durante a atualização do painel e acaba por si só quando ela termina; se permanecer, o administrador lê o log de recuperação: sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50. Depois, clique em “Tentar novamente”.', // 7628be4d
        'slim.tasksOnly.other': 'o agente não executou essa parte. O log dele informa o motivo (sudo journalctl -u celikpanel-agent).', // 50ac3244
        'slim.tasks.recoveryKept': 'Uma passagem das tarefas agendadas do site foi interrompida ({time}). O registro dela é mantido, e as tarefas não estão em execução agora; clique em “Tentar novamente” acima para concluí-la.', // 6931c397
        'slim.tasks.recoveryKeptOther': 'Uma passagem das tarefas agendadas do site foi interrompida ({time}). O registro dela é mantido; acima está informado como as tarefas são executadas agora. Clique em “Tentar novamente” acima para concluí-la.', // df03cc0b
    },
    sshPassword: {
        'sshpw.title': 'Entrada por SSH com senha', // ef590b48
        'sshpw.desc': 'Se é possível entrar neste servidor por SSH com uma senha, conforme informa o próprio sshd. Chaves são muito mais difíceis de adivinhar ou roubar do que senhas.', // 39e69afb
        'sshpw.checking': 'Lendo as configurações do próprio sshd…', // af193a83
        'sshpw.failed': 'Não foi possível ler as configurações do sshd, por isso nada é mostrado. Nada foi alterado.', // 1966c9b0
        'sshpw.again': 'Verificar novamente', // fb7099ad
        'sshpw.on': 'A entrada com senha está ativada. Quem adivinhar ou roubar uma senha pode entrar por SSH.', // f01b062b
        'sshpw.off': 'A entrada com senha está desativada. Só é possível entrar por SSH com chaves.', // b9686a15
        'sshpw.partly': 'A entrada com senha está parcialmente ativada: {method} ainda pede uma senha.', // 15452748
        'sshpw.method.kbd': 'a entrada interativa pelo teclado (keyboard-interactive)', // 178406fa
        'sshpw.unknown': 'Não se sabe se é possível entrar com senhas: {detail}. Nada foi alterado.', // f831996c
        'sshpw.unsupported': 'Este servidor não tem um servidor OpenSSH que o CelikPanel possa ler, por isso não há nada para mostrar aqui.', // 9cce3ef2
        'sshpw.decidedBy': 'Definido por {file}, linha {line}.', // fc4ecbcb
        'sshpw.decidedDefault': 'Nenhum arquivo define isto, por isso vale o padrão interno do sshd.', // e8aa586d
        'sshpw.root.yes': 'O root também pode entrar com senha.', // 3ac4b70a
        'sshpw.root.key': 'O root só pode entrar com chave.', // 726f6551
        'sshpw.root.no': 'O root não pode entrar por SSH.', // 35acf0b4
        'sshpw.root.forced': 'O root só pode executar comandos fixos por SSH.', // 0546073a
        'sshpw.keys': 'Contas que ainda podem entrar com chave: {list}.', // 036413c4
        'sshpw.keysNone': 'Nenhuma conta de administrador pode entrar com chave ainda.', // e3aa5a75
        'sshpw.keyCount': '{name} ({n} chave)', // 49fc0b06
        'sshpw.keyCountMany': '{name} ({n} chaves)', // d33a405d
        'sshpw.dropIn.panel': 'A configuração do CelikPanel está em {path}.', // 5445b10d
        'sshpw.turnOff': 'Desativar a entrada com senha', // ed7d5108
        'sshpw.turnOn': 'Reativar a entrada com senha', // d5e40d9a
        'sshpw.blocked.include_order': 'A configuração do CelikPanel não seria a usada pelo sshd, porque {detail} é lido primeiro. Altere essa linha por conta própria ou passe a linha “Include /etc/ssh/sshd_config.d/*.conf” do sshd_config para cima das configurações dele; depois, verifique novamente.', // 5082c7aa
        'sshpw.blocked.include_orderNone': 'A configuração do CelikPanel não seria lida pelo sshd: o sshd_config não tem a linha “Include /etc/ssh/sshd_config.d/*.conf” antes das próprias configurações. Adicione-a no início por conta própria e depois verifique novamente.', // b1ecf220
        'sshpw.blocked.match_block': 'Um bloco Match em {detail} define a entrada com senha para algumas conexões. O CelikPanel não altera blocos Match; edite-o por conta própria e depois verifique novamente.', // fd37a943
        'sshpw.blocked.no_key_account': 'Desativar as senhas agora poderia bloquear o acesso de todos. Coloque sua chave pública em ~/.ssh/authorized_keys do root ou de um usuário com sudo, entre com ela uma vez e depois verifique novamente.', // ef077945
        'sshpw.blocked.pubkey_off': 'A entrada com chave está desativada neste servidor (PubkeyAuthentication no). Desativar também as senhas bloquearia o acesso de todos.', // 5f1f3c59
        'sshpw.blocked.drop_in_edited': '{detail} foi alterado por outra pessoa, não pelo CelikPanel. O CelikPanel o deixa como está; edite-o ou exclua-o por conta própria.', // 103b2b3d
        'sshpw.blocked.drop_in_dir_missing': 'A pasta {detail} não existe, por isso o CelikPanel não tem onde colocar a configuração dele.', // c65d4dfa
        'sshpw.blocked.config_unreadable': 'Não foi possível ler a configuração do SSH com segurança: {detail}. Nada foi alterado.', // 96014843
        'sshpw.blocked.other': 'A entrada com senha não pode ser desativada daqui agora. Nada foi alterado.', // e20a3ae9
        'sshpw.confirmTitle': 'Desativar a entrada por SSH com senha?', // cdfbcc30
        'sshpw.confirmMessage': 'Antes de confirmar:\n1. Mantenha aberta a sessão SSH que você tem agora. Não a feche.\n2. Abra um NOVO terminal e entre com sua chave como {accounts}.\n3. Só quando isso funcionar, confirme aqui.\n\nO CelikPanel adiciona um arquivo, {path}, verifica-o com o sshd e recarrega o SSH. As sessões abertas continuam abertas. Se alguma etapa falhar, o CelikPanel desfaz a alteração dele.', // dbee0e63
        'sshpw.confirm': 'Desativar a entrada com senha', // ed7d5108
        'sshpw.progress': 'Desativando a entrada por SSH com senha', // 8b81a94b
        'sshpw.onConfirmTitle': 'Reativar a entrada por SSH com senha?', // b11aca68
        'sshpw.onConfirmMessage': 'O CelikPanel remove o próprio arquivo {path}, verifica a configuração com o sshd e recarrega o SSH. Seus próprios arquivos não são alterados.', // b34369ab
        'sshpw.onConfirm': 'Reativar a entrada com senha', // d5e40d9a
        'sshpw.onProgress': 'Reativando a entrada por SSH com senha', // 491da9b2
        'sshpw.step.check': 'Verificando se nada mais está alterando o servidor', // 903e1a69
        'sshpw.step.apply': 'Alterando a configuração, verificando-a com o sshd e recarregando o SSH', // 7c235358
        'sshpw.step.verify': 'Lendo novamente as configurações do sshd', // c9a60584
        'sshpw.done.off': 'A entrada com senha está desativada. Agora o sshd aceita somente chaves; suas sessões abertas continuaram abertas.', // 978a096d
        'sshpw.done.offNextStart': 'A entrada com senha está desativada. O SSH não estava em execução, por isso usa a nova configuração quando a próxima conexão o iniciar.', // 509e11b2
        'sshpw.done.on': 'A entrada com senha está ativada novamente. O arquivo do CelikPanel foi removido.', // 54022083
        'sshpw.done.onStillOff': 'O arquivo do CelikPanel foi removido, mas as senhas continuam desativadas porque {file} as desativa. Esse arquivo é seu; altere-o se quiser usar senhas.', // 002effa0
        'sshpw.done.unchanged': 'Nada precisava ser alterado: {state}.', // f7b0f508
        'sshpw.rolledBack': 'Nenhuma alteração permaneceu: {reason}{detail}. O sshd funciona com as configurações que já tinha.', // ac79f6e5
        'sshpw.rollbackFailed': 'Uma etapa falhou, e desfazer a alteração também falhou: {reason}{detail}. Mantenha sua sessão SSH aberta e verifique o arquivo {path} no servidor.', // 92f00988
        'sshpw.refused': 'Nada foi alterado: {reason}{detail}', // 96fac4fa
        'sshpw.lost': 'A resposta se perdeu, por isso não se sabe se a entrada por SSH com senha mudou. Mantenha aberta sua sessão SSH atual e clique em “Verificar novamente”.', // 7756cd45
        'sshpw.reason.validate_failed': 'o sshd não aceitou a configuração', // 8789ae3f
        'sshpw.reason.not_effective': 'com a configuração aplicada, o sshd ainda permitia senhas, porque outro arquivo prevalece', // 5d70dabb
        'sshpw.reason.reload_failed': 'não foi possível recarregar o SSH', // 57f6c9d9
        'sshpw.reason.confirm_failed': 'não foi possível ler as configurações do sshd depois da alteração', // 7a0d378b
        'sshpw.reason.write_failed': 'não foi possível gravar o arquivo de configuração', // 88a8eb9c
        'sshpw.reason.remove_failed': 'não foi possível remover o arquivo de configuração', // e4e32c4d
        'sshpw.reason.changed': 'o arquivo mudou depois que esta página o mostrou; clique em “Verificar novamente”', // e0706c36
        'sshpw.reason.config_invalid': 'o sshd não aceita a configuração atual dele, por isso o CelikPanel não acrescentou nada a ela', // dbafc3d7
        'sshpw.reason.busy': 'outra alteração está em andamento no servidor; tente novamente quando ela terminar', // 9ff94c42
        'sshpw.reason.other': 'o servidor recusou a alteração', // 28deca90
        'sshpw.withoutPanel': 'Sem o CelikPanel, a entrada com senha volta quando você exclui o arquivo dele e recarrega o SSH:', // b7f27b43
    },
    webSettings: {
        'web.title': 'Servidor web', // 1643cf19
        'web.desc': 'Como o nginx atende este site. Cada alteração é verificada pelo nginx antes de ser usada; se ele a recusar, as configurações anteriores permanecem e o site continua funcionando.', // d0db5393
        'web.checking': 'Lendo no servidor as configurações do servidor web…', // 3dc67b18
        'web.unknown': 'Não foi possível ler agora as configurações do servidor web. Nada foi alterado. Tente novamente.', // 3a54ff9f
        'web.unavailable': 'Um site de redirecionamento envia todos os visitantes ao destino dele, por isso não tem configurações do servidor web.', // d4b3c6c2
        'web.default': 'Padrão', // 21b111cb
        'web.custom': 'Personalizado', // 494ca78f
        'web.saved': 'Salvo. O nginx verificou as novas configurações e agora as usa.', // b187e12f
        'web.saveFailed': 'As configurações do servidor web não foram salvas.', // 4bc8e932
        'web.progress': 'Salvando as configurações do servidor web de {name}', // c12e6878
        'web.step.check': 'Verificando os valores', // f5d7eec3
        'web.step.save': 'Registrando as configurações', // 2a3af213
        'web.step.web_server': 'Gravando os arquivos do nginx, verificando-os com o nginx e recarregando', // b343f649
        'web.step.web_server.note': 'Se o nginx recusar a alteração, os arquivos anteriores são recolocados.', // 22001cfe
        'web.index.title': 'Arquivos de índice', // ffa24e4a
        'web.index.desc': 'O arquivo que o nginx abre quando um visitante pede uma pasta.', // fb5d9b72
        'web.index.default': 'Padrão: {files}', // 61f8219c
        'web.index.placeholder': 'index.html index.php', // b57d9a5a
        'web.index.hint': 'Nomes de arquivo separados por espaços, na ordem em que são tentados. Sem pastas.', // 8afde5f6
        'web.cache.title': 'Cache do navegador para arquivos estáticos', // b52f3d22
        'web.cache.desc': 'Os visitantes guardam imagens, fontes, estilos e scripts por este tempo. As páginas nunca ficam em cache, por isso as alterações do site aparecem imediatamente.', // d513e154
        'web.cache.off': 'Desativado', // ca7981b4
        'web.cache.days': '{n} dias', // 901bac8a
        'web.cache.day': '1 dia', // fa665d95
        'web.mime.title': 'Tipos de arquivo adicionais (MIME)', // e143d5e2
        'web.mime.desc': 'Adicionados à lista do próprio nginx; os tipos que ele já conhece permanecem.', // 030e9bba
        'web.mime.type': 'Tipo, por exemplo application/x-example', // dc5c3c1a
        'web.mime.ext': 'Extensões, por exemplo exa exb', // 37358d91
        'web.mime.add': 'Adicionar um tipo de arquivo', // a5d8b68f
        'web.headers.title': 'Cabeçalhos de resposta', // 4857ffa1
        'web.headers.desc': 'Enviados com todas as respostas do site. O cabeçalho HSTS é definido em Segurança › Certificado (HTTPS).', // 5460060d
        'web.headers.name': 'Cabeçalho, por exemplo X-Frame-Options', // 28e2090e
        'web.headers.value': 'Valor, por exemplo SAMEORIGIN', // 11a038fa
        'web.headers.add': 'Adicionar um cabeçalho', // ca1b08e4
        'web.remove': 'Remover', // c3812fc4
        'web.access.title': 'Acesso por endereço', // e37b0ea5
        'web.access.desc': 'Os certificados continuam sendo renovados, seja qual for sua escolha aqui.', // ca4f47e3
        'web.access.everybody': 'Todos podem abrir o site', // c05a93a0
        'web.access.allow': 'Somente os endereços abaixo', // 0807cce5
        'web.access.deny': 'Todos, exceto os endereços abaixo', // cea230c6
        'web.access.list': 'Um endereço IP ou uma rede por linha, por exemplo 203.0.113.7 ou 198.51.100.0/24', // a60b443c
        'web.access.selfNote': 'Certifique-se de que seu próprio endereço está na lista; caso contrário, nem você poderá abrir o site.', // 5c6ddeb5
        'web.node.title': 'Arquivos estáticos da aplicação', // 43a66a25
        'web.node.public': 'Entregar a pasta public/ diretamente', // d50f891b
        'web.node.publicHint': 'O próprio nginx entrega os arquivos da pasta public/ da aplicação, o que é mais rápido; todos os outros endereços vão para a aplicação. O restante da pasta da aplicação nunca é entregue. Não tem efeito enquanto a pasta não existir.', // 726916ff
        'web.problem.index': 'Arquivos de índice são nomes de arquivo com letras, algarismos, pontos, hifens e sublinhados, separados por espaços.', // d46b3bd3
        'web.problem.mime': 'Cada tipo de arquivo precisa de um tipo como application/x-example e de pelo menos uma extensão.', // 7f652527
        'web.problem.header': 'Cada cabeçalho precisa de um nome (letras, algarismos e hifens) e de um valor em uma só linha, sem $.', // 0578ea44
        'web.problem.access': 'Digite pelo menos um endereço IP ou uma rede, um por linha.', // 96e65179
        'web.directives.title': 'Diretivas adicionais do nginx', // beb3e3da
        'web.directives.desc': 'Diretivas do nginx para este site, lidas onde o conteúdo dele é entregue. Elas são verificadas com o nginx antes de serem usadas; se ele as recusar, o texto anterior permanece.', // 36a8782d
        'web.directives.adminDesc': 'Como você é o administrador, a sintaxe do seu texto é verificada, também pelo nginx; a lista do que é proibido se aplica a revendedores e clientes.', // 4f68f330
        'web.directives.customerDesc': 'Não permitido: include, root e alias, todos os *_pass, ssl_*, caminhos de log e temporários, disable_symlinks, autoindex, xslt_stylesheet, PHP_VALUE e PHP_ADMIN_VALUE e tudo o que um campo desta página define. Os caminhos devem estar dentro da pasta deste site, e um arquivo que eles indiquem deve ser um arquivo de verdade ali, não um link.', // 6757816a
        'web.directives.notApplied': 'O servidor não usa estas diretivas agora: a linha {line} ({directive}) não é mais permitida para este site. Altere o texto e salve; até lá, o site funciona sem elas.', // 28ce2c3b
        'web.directives.placeholder': 'location = /old-page {\n    return 301 /new-page;\n}', // 2c8b98ea
        'web.directives.saved': 'Salvo. O nginx verificou as diretivas e agora as usa.', // ab56ffc8
        'web.directives.progress': 'Salvando as diretivas do nginx de {name}', // 02d88d99
        'web.directives.size': '{used} de {max} KB', // 2c577e48
        'web.directives.tooLarge': 'O texto é maior do que o permitido; reduza-o para salvar.', // f5a84eaf
        'web.directives.byAdmin': 'Este site tem diretivas adicionais do nginx definidas pelo administrador do servidor.', // 18fdc52c
        'web.directives.offerOn': 'Revendedores e clientes cujo plano inclui esta caixa podem usá-la.', // 6db5d7c4
        'web.directives.offerOff': 'Por enquanto, só você pode usar esta caixa. Você pode oferecê-la a revendedores e clientes; ainda assim, cada plano precisa incluí-la.', // ccbf3b60
        'web.directives.offer': 'Oferecer a revendedores e clientes', // 2ea95dc4
        'web.directives.unoffer': 'Parar de oferecer', // 23de2b31
        'web.directives.offerSaved': 'Salvo.', // fca046cc
        'web.errors.title': 'Páginas de erro', // bf5ff890
        'web.errors.desc': 'Sua própria página no lugar da página simples do nginx, para erros que o próprio nginx responde (um arquivo ausente, uma pasta proibida, a aplicação sem responder). O arquivo já deve estar na pasta do site. Uma aplicação PHP que responde ao próprio 404 continua fazendo isso.', // 1221dd10
        'web.errors.code': 'Erro', // 54a0e8c1
        'web.errors.path': 'Página, por exemplo /errors/404.html', // 047b4886
        'web.errors.add': 'Adicionar uma página de erro', // becc9b6c
        'web.problem.errorPage': 'Cada página de erro é um arquivo .html deste site, como /errors/404.html, uma vez por erro.', // ad69f5f9
        'err.WEB_ERROR_PAGE_MISSING': 'Uma página de erro ainda não está na pasta do site. Envie-a primeiro; nada foi alterado.', // 96ef6be1
        'web.pageCache.title': 'Cache de páginas', // 23b71e17
        'web.pageCache.desc': 'O nginx guarda páginas prontas e responde aos visitantes que retornam sem executar a aplicação, o que é muito mais rápido. Nunca ficam em cache: visitantes conectados, qualquer cookie de sessão ou de entrada, formulários (tudo o que não seja GET) e páginas que a aplicação marca como privadas.', // 6b0fc561
        'web.pageCache.on': 'Guardar em cache as páginas deste site', // c5e240a8
        'web.pageCache.minutes': 'Por quanto tempo uma página é guardada', // 6572d970
        'web.pageCache.keep': 'Guardar por {n} minutos', // 8ac90f56
        'web.pageCache.byAdmin': 'O administrador do servidor ativou o cache de páginas para este site (páginas guardadas por {n} minutos).', // 07d16c5d
        'web.pageCache.clear': 'Limpar cache', // d33461e6
        'web.pageCache.clearProgress': 'Limpando o cache de páginas de {name}', // c739f3b7
        'web.pageCache.clearStep': 'Esvaziando a pasta do cache no servidor', // d999a777
        'web.pageCache.cleared': 'Limpo. Agora os visitantes recebem páginas novas da aplicação.', // 6364ebec
        'err.WEB_PAGE_CACHE_OFF': 'Este site não tem cache de páginas, por isso não há nada para limpar.', // a04559ac
        'err.WEB_PAGE_CACHE_CLEAR': 'O cache não foi limpo por completo. É seguro limpar novamente.', // 694023ae
        'logs.keep.title': 'Por quanto tempo os logs são guardados', // 66175d61
        'logs.keep.by.subscription': 'Os logs rotacionados deste site são guardados por {n} dias (definido para esta assinatura).', // 40bcdc83
        'logs.keep.by.plan': 'Os logs rotacionados deste site são guardados por {n} dias (plano {plan}).', // ffbe04df
        'logs.keep.by.server': 'Os logs rotacionados deste site são guardados por {n} dias (padrão do servidor).', // 711167bf
        'logs.keep.by.system': 'O sistema guarda estes logs segundo a própria regra.', // 15f13b2c
        'logs.keep.bySystem': 'O sistema guarda estes logs segundo a própria regra.', // 15f13b2c
        'logs.keep.systemRule': 'O sistema rotaciona os logs do nginx {frequency} e guarda {rotate} deles; um limite menor aqui remove os mais antigos deste site.', // 41bacf52
        'logs.keep.systemUnknown': 'Não foi possível ler a regra de rotação do sistema para o nginx.', // 63fafee4
        'logs.keep.system': 'Como o sistema os guarda', // 42f519c9
        'logs.keep.days': '{n} dias', // 901bac8a
        'logs.keep.scope': 'Aplica-se a', // 6687458b
        'logs.keep.scope.subscription': 'Esta assinatura', // 11b5c0a2
        'logs.keep.scope.plan': 'Plano {plan}', // 01e2dfc7
        'logs.keep.scope.server': 'Todos os sites deste servidor', // 1a6e4dda
        'logs.keep.save': 'Salvar', // 1509f561
        'logs.keep.saved': 'Salvo. Os logs rotacionados mais antigos foram removidos.', // 50df7838
        'logs.keep.progress': 'Alterando por quanto tempo os logs são guardados', // fa617f6d
        'logs.keep.sweep': 'Removendo os logs rotacionados mais antigos do que o limite', // 25b56ba0
        'logs.keep.lost': 'A resposta se perdeu; a página lê o limite novamente. Só salve outra vez se ele não for mostrado.', // 8ff184dc
        'err.LOG_RETENTION_INVALID': 'Este limite não pode ser usado.', // 2fed52e8
        'err.LOG_RETENTION_SWEEP': 'Salvo, mas a remoção dos logs mais antigos não terminou; uma nova tentativa é feita em até seis horas.', // cda31677
        'copy.title': 'Copiar este site', // 7d1a9994
        'copy.desc': 'Copie os arquivos deste site e, se quiser, um dos bancos de dados dele para outro site que você gerencia. Este site é apenas lido; nada nele muda.', // c23b4e83
        'copy.notCopyable': 'Este site não entrega arquivos próprios (redirecionamento ou somente DNS), por isso não há nada para copiar.', // 6c7c87c1
        'copy.noTargets': 'Você não gerencia nenhum outro site para receber a cópia. Primeiro, adicione um domínio.', // 7305b480
        'copy.target': 'Copiar para', // c41837eb
        'copy.database': 'Banco de dados', // fa7fe671
        'copy.filesOnly': 'Somente arquivos', // 4bae1c38
        'copy.withDatabase': 'Arquivos e o banco de dados {name}', // c5065549
        'copy.databaseHint': 'O banco de dados é copiado para um novo banco de dados do destino. A senha dele é mostrada uma única vez, no final.', // 82cf8fad
        'copy.start': 'Copiar', // e21f935f
        'copy.confirmTitle': 'Copiar {from} para {to}?', // 98c088db
        'copy.confirmBody': 'Os arquivos deste site são copiados para {to}. Se {to} já tiver conteúdo próprio, você é consultado novamente antes que algo seja substituído.', // ca388b12
        'copy.overwriteTitle': 'Substituir o conteúdo de {to}?', // 6f52ac1f
        'copy.overwriteBody': '{to} já tem conteúdo. Primeiro é feito um backup completo dele (você pode restaurá-lo em Backups), e depois a pasta web dele é substituída pela cópia.', // 63726312
        'copy.overwrite': 'Fazer backup e substituir', // d1bee63c
        'copy.progress': 'Copiando {from} para {to}', // 68d87c2b
        'copy.step.check': 'Verificando os dois sites e os limites', // 4005b1a3
        'copy.step.backup': 'Fazendo primeiro o backup do destino', // f183f3aa
        'copy.step.database': 'Criando o banco de dados da cópia', // 3b7d8855
        'copy.step.files': 'Copiando os arquivos (e o banco de dados)', // eaeca7df
        'copy.done': 'Concluído. {to} agora tem uma cópia deste site.', // 088f6636
        'copy.doneBackup': 'Concluído. {to} agora tem uma cópia deste site. O conteúdo anterior está no backup {backup}.', // 63b86d23
        'copy.notEmpty': '{to} já tem conteúdo, por isso nada foi copiado ainda.', // 1ad8921e
        'copy.lost': 'A resposta se perdeu, por isso não se sabe se {to} recebeu a cópia. Abra {to} para verificar; só copie novamente se ela não estiver lá.', // ba8319bd
        'copy.dbTitle': 'O banco de dados da cópia (mostrado somente agora)', // 2f278be5
        'copy.dbNote': 'A configuração do próprio site copiado ainda indica o banco de dados deste site. Altere-a para estes valores, para que a cópia use o banco de dados dela.', // f976f9cf
        'copy.dbName': 'Banco de dados', // fa7fe671
        'copy.dbUser': 'Usuário', // b512d97e
        'copy.dbPassword': 'Senha', // e7cf3ef4
        'err.SITE_COPY_TARGET': 'Esse site não pode ser o destino de uma cópia.', // 7f730951
        'err.SITE_COPY_TARGET_NOT_EMPTY': 'O destino já tem conteúdo.', // 6e9653a9
        'err.SITE_COPY_FAILED': 'A cópia falhou.', // 1bb7ab6d
        'err.SITE_COPY_UNKNOWN': 'Não se sabe se a cópia terminou.', // 5fd29674
        'err.SITE_COPY_DATABASE': 'Não foi possível copiar o banco de dados.', // 41fd525b
        'git.title': 'Implantar com Git', // c2a3cae3
        'git.desc': 'A pasta web do site acompanha um branch de um repositório. Uma implantação é executada com a conta do próprio site na sandbox dos sites; os arquivos que o repositório não acompanha (envios) permanecem.', // 54a17a79
        'git.repo': 'Repositório', // 13d6ff07
        'git.repoHint': 'https://… para um repositório público ou um endereço SSH (git@host:owner/repo.git) com a chave de implantação deste site para um privado. Nunca coloque uma senha no endereço.', // 60969b9b
        'git.branch': 'Branch', // 52656e81
        'git.build': 'Instalar pacotes e executar o script de compilação após cada implantação (Node.js)', // 1f35730b
        'git.save': 'Salvar', // 1509f561
        'git.deploy': 'Implantar agora', // 67d8af17
        'git.deployTitle': 'Implantar {branch} em {site}?', // b42ef72b
        'git.deployBody': 'Os arquivos acompanhados da pasta web são substituídos pela versão mais recente do branch.', // cf9f1112
        'git.deployBodyBuild': 'Os arquivos acompanhados da pasta web são substituídos pela versão mais recente do branch; depois, os pacotes são instalados e o script de compilação é executado. Em seguida, reinicie a aplicação.', // ec42ca86
        'git.progress': 'Implantando {site}', // 7dee7d6e
        'git.step': 'Obtendo {branch} e colocando-o no lugar', // a9beb251
        'git.done': 'Implantado.', // 045d2288
        'git.failed': 'A implantação terminou com um erro; as últimas linhas dela são mostradas.', // 622289d6
        'git.missingAdmin': 'O Git não está instalado neste servidor, por isso nada foi implantado. Instale o Git em Componentes e depois implante novamente.', // 06d436df
        'git.missingOther': 'O Git não está instalado neste servidor, por isso nada foi implantado. Peça ao administrador do servidor que instale o Git e depois implante novamente.', // 2601f6a4
        'git.installGit': 'Instalar o Git', // c5caf945
        'git.lastOk': 'A última implantação deu certo.', // a3154b1a
        'git.lost': 'A resposta se perdeu; clicar em “Implantar agora” novamente mostra a mesma implantação, não inicia uma segunda.', // 9cd2d0ad
        'git.key.title': 'Chave de implantação', // 5d5d4dda
        'git.key.desc': 'Para um repositório SSH: adicione a chave pública ao repositório como chave de implantação somente leitura. A chave privada nunca sai do servidor.', // 4ecf3486
        'git.key.none': 'Este site ainda não tem uma chave de implantação.', // 4a2db743
        'git.key.make': 'Criar uma chave de implantação', // 1d62cb67
        'git.key.replace': 'Criar uma nova chave', // fbba45d6
        'git.key.makeTitle': 'Criar uma chave de implantação?', // d5c7a97a
        'git.key.makeBody': 'O servidor cria uma nova chave para este site. A parte pública é mostrada uma única vez; copie-a para as chaves de implantação do repositório.', // 077ca4f5
        'git.key.replaceTitle': 'Substituir a chave de implantação?', // 799ecf77
        'git.key.replaceBody': 'A chave atual deixa de funcionar em todos os lugares onde foi adicionada. Adicione a nova chave pública ao repositório antes da próxima implantação.', // 469ccce9
        'git.key.progress': 'Criando a chave de implantação de {site}', // eca5e23a
        'git.key.made': 'Criada. Copie agora a chave pública abaixo; ela não é mostrada novamente.', // e774f241
        'git.key.once': 'A chave pública, mostrada somente agora:', // 09cc46f2
        'err.GIT_DEPLOY_REFUSED': 'A implantação com Git recusou isto.', // 17a2948e
        'node.env.title': 'Variáveis de ambiente', // aac7246f
        'node.env.desc': 'Valores que a aplicação lê do ambiente dela. Salvar reinicia uma aplicação em execução para que ela os leia. Um valor secreto nunca é mostrado novamente depois de salvo.', // 977485a8
        'node.env.key': 'Nome, por exemplo DATABASE_URL', // fd7e1d3b
        'node.env.value': 'Valor', // 8e37953d
        'node.env.secret': 'Secreto', // 7e32a729
        'node.env.secretKept': 'Salvo (oculto). Deixe em branco para mantê-lo.', // be4d1c93
        'node.env.add': 'Adicionar uma variável', // dcb25ec5
        'node.env.saved': 'Salvo. A aplicação lê os novos valores.', // 3383e89f
        'node.env.savedStopped': 'Salvo. A aplicação os lê quando iniciar.', // 41d24dbc
        'node.env.progress': 'Salvando o ambiente de {name}', // 2d76ea87
        'node.env.step.check': 'Verificando os nomes e os valores', // 49561fbc
        'node.env.step.save': 'Gravando o arquivo de ambiente no servidor', // faa2538d
        'node.env.step.unit': 'Direcionando a aplicação para o arquivo', // df377f15
        'node.env.step.restart': 'Reiniciando a aplicação, se ela estiver em execução', // e92dc256
        'node.env.problem': 'Cada variável precisa de um nome com letras maiúsculas, algarismos e sublinhados e de um valor em uma só linha; um novo valor secreto precisa de pelo menos {min} caracteres.', // 0e1b4232
        'node.env.failed': 'O ambiente não foi salvo.', // b3baa7f6
        'node.scripts.title': 'Scripts do pacote', // 0b5347c8
        'node.scripts.desc': 'Execute um dos scripts do package.json com a conta do próprio site na sandbox dos sites. A saída é mostrada durante a execução.', // 85ebe3c7
        'node.scripts.none': 'O package.json não tem scripts.', // f3723955
        'node.scripts.run': 'Executar script', // ce2fe1d4
        'node.scripts.confirm': 'Executar “{script}” de {site}?', // 6e3e8c2a
        'node.scripts.confirmBody': 'O npm executa o script com a conta do site na sandbox dos sites. A aplicação não é reiniciada.', // 8ec77036
        'node.scripts.progress': 'Executando “{script}” em {site}', // 48d67591
        'node.scripts.step': 'npm run {script}', // 3b7f5b9a
        'node.scripts.done': 'O script terminou.', // c3bbb1b8
        'node.scripts.failed': 'O script terminou com um erro. As últimas linhas dele são mostradas acima.', // d80dd2f4
        'err.NODE_ENV_REFUSED': 'O ambiente não foi salvo.', // b3baa7f6
        'err.NODE_ENV_REFUSED.unit': 'Os valores estão salvos no servidor, mas não foi possível gravar o arquivo de serviço da aplicação, por isso ela não foi reiniciada e ainda não os lê; se estiver em execução, funciona com os valores com que iniciou. O administrador do servidor verifica esse arquivo; depois, salve os valores novamente.', // c4f003cd
        'err.NODE_ENV_REFUSED.restart': 'Os valores estão salvos, mas não foi possível reiniciar a aplicação, por isso não se sabe se ela funciona com eles, se ainda funciona com os anteriores ou se parou. Verifique-a com os controles da aplicação e inicie-a ou reinicie-a ali; se isso também falhar, fale com o administrador do servidor.', // 7ab683b1
        'err.NODE_ENV_REFUSED.reach_entry': 'Os valores estão salvos, mas o CelikPanel não conseguiu dar à aplicação a porta dela neste servidor, por isso ela não foi reiniciada e ainda funciona com os valores anteriores. O administrador do servidor vê o motivo em “Problemas atuais”; quando isso for corrigido ali, salve os valores novamente.', // 588ae34b
        'node.env.serverSaid': 'Resposta do servidor: {message}', // 7bf9a094
        'err.WEB_SETTING_INVALID': 'Este valor não pode ser usado.', // 4bde711e
        'err.WEB_DIRECTIVES_INVALID': 'Estas diretivas não podem ser usadas.', // fc851b44
        'err.WEB_DIRECTIVES_CLOSED': 'As diretivas adicionais do nginx não estão liberadas para este site.', // 55d03205
        'err.WEB_SETTINGS_FILE_KEPT': 'O proprietário do servidor alterou manualmente o arquivo de configurações deste site, por isso o CelikPanel o manteve e não alterou nada.', // 531e54f0
        'err.WEB_SETTINGS_NOT_READ': 'O arquivo do nginx deste site foi alterado pelo proprietário do servidor, por isso estas configurações não seriam lidas. Nada foi alterado.', // 7836df92
        'err.WEB_SETTINGS_NGINX_REFUSED': 'O nginx recusou esta alteração. As configurações anteriores permanecem, e o site funciona como antes.', // aba2c056
        'err.WEB_SETTINGS_NGINX_FAILING': 'A configuração do nginx do servidor já não passa na verificação dele, por isso nada foi gravado. O administrador precisa corrigi-la primeiro.', // abfdcd97
        'err.WEB_SETTINGS_UNAVAILABLE': 'Este site não tem configurações do servidor web.', // 8cdfe0ec
    },
    dnsEngine: {
        'dnsEngine.title': 'Servidor DNS autoritativo', // 8c8365f1
        'dnsEngine.subtitle': 'Escolha PowerDNS ou BIND. Só um usa a porta 53; o outro fica parado para reversão.', // 872b2811
        'dnsEngine.refresh': 'Atualizar estado', // 3ad232d5
        'dnsEngine.refreshing': 'Atualizando o estado do DNS…', // d0d214ca
        'dnsEngine.guard.title': 'Alteração do DNS em andamento: {engine}', // ded0deb5
        'dnsEngine.guard.submitting': 'Aplicando e verificando a alteração do DNS.', // bcfd828c
        'dnsEngine.guard.verifying': 'Verificando o resultado com o servidor; as novas tentativas são automáticas.', // ae2b05f0
        'dnsEngine.guard.navigationLocked': 'Mantenha esta página aberta. A navegação é liberada depois de um resultado final verificado.', // 6c4dedeb
        'dnsEngine.guard.awaitingPhase': 'Aguardando a aceitação do servidor', // 58a6b76e
        'dnsEngine.guard.awaitingUpdate': 'Ainda não informado', // 53173133
        'dnsEngine.guard.stalledStatus': 'Aguardando novo andamento do servidor', // 160a8301
        'dnsEngine.guard.deadlineStatus': 'Não foi possível verificar o resultado do DNS', // 6f8ff879
        'dnsEngine.guard.recoveryStatus': 'A recuperação do DNS requer atenção', // 27b68f20
        'dnsEngine.guard.reconcileDue': 'O CelikPanel não confirma esta alteração há {minutes} minutos: o servidor não registrou nenhuma nova etapa nesse tempo.', // 2a02f037
        'dnsEngine.guard.reconcileOffer': 'O CelikPanel continua lendo o estado a cada 15 segundos e não altera nada por si só. Como administrador deste servidor, você pode escolher “Verificar agora”: o CelikPanel então compara o registro salvo desta alteração com o que o serviço DNS fez e encerra o registro se a alteração tiver terminado. Isso é registrado no log em nome da sua conta e não inicia a alteração novamente.', // 9654d108
        'dnsEngine.guard.checkNow': 'Verificar agora', // 2937cffb
        'dnsEngine.guard.reconcileChecked': 'Verificado às {time}: a alteração ainda não terminou.', // d3667e48
        'dnsEngine.guard.reconcileUnread': 'Verificado às {time}, mas depois não foi possível ler o estado do DNS.', // 2e368b3b
        'dnsEngine.guard.deadlineDue': 'O CelikPanel deixou de verificar esta alteração por si só: ele atingiu o limite de segurança sem um resultado final.', // 78095235
        'dnsEngine.guard.deadlineOffer': 'Nada é alterado por si só. Como administrador deste servidor, você pode escolher “Verificar agora”: o CelikPanel então compara o registro salvo desta alteração com o que o serviço DNS fez e encerra o registro se a alteração tiver terminado. Isso é registrado no log em nome da sua conta e não inicia a alteração novamente.', // c387be9f
        'dnsEngine.guard.awaitingStalled': 'O servidor não publicou exatamente esta operação em dois minutos. As verificações somente leitura continuam a cada 15 segundos; não inicie a alteração novamente.', // 6442b81f
        'dnsEngine.guard.deadline': 'A verificação automática atingiu o limite de segurança sem um resultado final exato. A navegação continua bloqueada. Recarregue esta página para reiniciar a verificação somente leitura; não inicie a alteração novamente.', // 34ab7c92
        'dnsEngine.stateUnavailable': 'Não foi possível verificar o estado do DNS. As ações de instalação e troca estão desativadas.', // 547b2ad7
        'dnsEngine.stateInvalid': 'O servidor retornou um estado do DNS não suportado. As ações continuam desativadas.', // 276ebd2c
        'dnsEngine.state.unconfigured': 'Não configurado', // dd1841d2
        'dnsEngine.state.ready': 'Pronto', // 5fa7aac5
        'dnsEngine.state.unmanaged': 'DNS não gerenciado detectado', // a6a0107f
        'dnsEngine.stateHeld': 'Alterações retidas', // 6f9a3b9c
        'dnsEngine.state.conflict': 'Conflito de DNS', // 03621deb
        'dnsEngine.state.switching': 'Alteração em andamento', // 5c04a7b6
        'dnsEngine.state.degraded': 'Requer atenção', // c1ebc781
        'dnsEngine.zoneSummary': '{zones} zonas · {pending} pendentes · {dnssec} com DNSSEC', // 5df3b668
        'dnsEngine.pendingPublication.catchingUp': '{zone}: a alteração está em vigor neste servidor; aguardando que o servidor DNS secundário a acompanhe. Ninguém precisa fazer nada: o CelikPanel verifica novamente por si só às {time} e a conclui. Se isso persistir, verifique se o servidor DNS secundário está em execução e pode ser alcançado a partir deste servidor na porta TCP 53.', // 47447b32
        'dnsEngine.pendingPublication.automatic': '{zone}: a alteração está em vigor neste servidor e ainda está sendo verificada no servidor DNS secundário. Ninguém precisa fazer nada agora: o CelikPanel verifica novamente por si só às {time}.', // 1f79e437
        'dnsEngine.pendingPublication.automaticSoon': '{zone}: a alteração está em vigor neste servidor e ainda está sendo verificada no servidor DNS secundário. Ninguém precisa fazer nada agora: o CelikPanel verifica novamente por si só em breve.', // 00e56d2f
        'dnsEngine.pendingPublication.owner': '{zone}: a alteração está em vigor neste servidor, mas aguarda um administrador do servidor. A página desse domínio informa o que fazer; o CelikPanel não tenta novamente por si só.', // 2eb72d2b
        'dnsEngine.followUp.waits': 'A alteração do servidor DNS está concluída, mas a última etapa dela (abrir o DNS, porta 53, no firewall ou alinhar as zonas de um PowerDNS assumido e, depois, verificar os componentes) espera, porque outra alteração ou o gerenciador de pacotes ainda está em andamento neste servidor. Até lá, o DNS talvez não responda de fora como esperado. Ninguém precisa agir: o CelikPanel conclui esta etapa por si só quando o servidor estiver livre; “Atualizar estado” neste cartão tenta fazê-la imediatamente.', // d76d7e79
        'dnsEngine.followUp.pending': 'A alteração do servidor DNS está concluída, mas a última etapa dela (abrir o DNS, porta 53, no firewall ou alinhar as zonas de um PowerDNS assumido e, depois, verificar os componentes) não terminou, por isso o DNS talvez não responda de fora como esperado. Quem deve agir: o administrador do servidor. Próximo passo: clique em “Atualizar estado” neste cartão; essa etapa é executada novamente, e o cartão informa quando ela terminar. Se persistir, Componentes mostra o que está errado.', // 70195559
        'dnsEngine.followUp.refused': 'A nova alteração do servidor DNS não começou e nada foi alterado; inicie-a novamente quando esta terminar.', // 47f4e63e
        'dnsEngine.pendingPublication.held': 'As outras alterações do DNS estão salvas e são publicadas depois que esta for concluída.', // 9cf44d88
        'dnsEngine.pair.primaryWaiting': 'Principal ativo · aguardando que o secundário comprove o catálogo exato', // be02994c
        'dnsEngine.pair.primaryReady': 'Principal e secundário verificados', // b8fc03f6
        'dnsEngine.pair.secondaryReadOnly': 'Secundário de sentido fixo · publicação local desativada', // 8ed4cf05
        'dnsEngine.pair.secondaryReady': 'Secundário verificado · as zonas vêm do principal', // db462a15
        'dnsEngine.pair.secondaryWaiting': 'Secundário · aguardando o catálogo do principal', // 30588ae2
        'dnsEngine.pair.roleUnresolved': 'Não foi possível verificar a função no par', // a5f93713
        'dnsEngine.engine.pdns.description': 'PowerDNS gerenciado pelo painel, com o publicador de zonas SQLite e suporte à topologia de servidores pareados.', // 1828e249
        'dnsEngine.engine.bind.description': 'DNS autoritativo BIND gerenciado pelo painel. O servidor verifica a disponibilidade antes de qualquer alteração.', // 894b7915
        'dnsEngine.status.active': 'Ativo', // 92340695
        'dnsEngine.status.installed_standby': 'Instalado, em reserva', // 28e48c01
        'dnsEngine.status.available': 'Disponível', // e6744473
        'dnsEngine.status.unmanaged': 'Não gerenciado', // 4b8d64fa
        'dnsEngine.status.conflict': 'Conflito', // 014659ab
        'dnsEngine.reviewInstall': 'Revisar a instalação', // f7d90f63
        'dnsEngine.reviewSwitch': 'Revisar a troca', // fd67d8fb
        'dnsEngine.reviewAdopt': 'Revisar antes de assumir', // b719bffc
        'dnsEngine.reviewReconfigure': 'Revisar a configuração do secundário', // 07095456
        'dnsEngine.reviewReinstall': 'Reinstalar o servidor DNS ativo', // 5289fe78
        'dnsEngine.activeNow': 'Atendendo o DNS agora', // 2a774cb0
        'dnsEngine.resolveConflict': 'Resolva primeiro o conflito', // 1744c947
        'dnsEngine.reviewSafety': 'A revisão nunca altera o servidor. Ela pede ao servidor uma prévia exata; é necessária uma ação separada e confirmada para instalar, assumir, reconfigurar ou trocar.', // f0cdbb94
        'dnsEngine.topologyEditorTitle': 'Identidade e topologia do DNS', // bccf3d82
        'dnsEngine.topologyEditorBind': 'O BIND precisa voltar a um estado pronto e verificado antes que a identidade DNS individual dele possa ser editada.', // b6468808
        'dnsEngine.topologyEditorSwitching': 'As alterações da identidade DNS ficam bloqueadas enquanto o servidor troca de programa DNS.', // c6dcd494
        'dnsEngine.topologyEditorUnsafe': 'As alterações da identidade DNS ficam bloqueadas até que o estado do DNS não gerenciado, em conflito ou com falhas seja resolvido.', // 42fc4d35
        'dnsEngine.topologyEditorUnconfigured': 'É necessária uma identidade DNS salva antes que a primeira instalação do BIND ou do PowerDNS possa ser revisada.', // d3a5cb39
        'dnsEngine.manualRecoveryTitle': 'Não foi possível verificar quem gerencia o DNS', // 1334b4d1
        'dnsEngine.manualRecoveryDescription': 'O CelikPanel detectou DNS neste servidor, mas não conseguiu comprovar que a configuração ativa é gerenciada pelo painel. Analise e corrija o serviço DNS existente fora do CelikPanel e depois use “Atualizar estado”. A identidade DNS e todas as ações de instalar, assumir, reconfigurar ou trocar continuam bloqueadas até que isso seja verificado.', // 38cf072d
        'dnsEngine.heldTitle': 'Uma alteração interrompida está retendo este servidor', // ea735374
        'dnsEngine.identity.stageTitle': 'Prepare a identidade DNS antes da instalação', // 117df6d9
        'dnsEngine.identity.stageDescription': 'Primeiro, salve o par de servidores de nomes, a função deste servidor e a definição do servidor pareado. Esta etapa não instala, inicia nem publica um servidor DNS. A instalação do BIND ou do PowerDNS abaixo aplicará e verificará exatamente o plano salvo.', // ef6c5d09
        'dnsEngine.identity.takeoverStageTitle': 'Prepare a identidade DNS antes de assumir este servidor DNS', // 59282b98
        'dnsEngine.identity.takeoverStageDescription': 'Primeiro, salve o par de servidores de nomes, a função deste servidor e a definição do servidor pareado. Esta etapa não assume, inicia nem altera o servidor DNS que já está neste servidor. A ação de assumir, abaixo, aplicará e verificará exatamente o plano salvo.', // b899d7e9
        'dnsEngine.identity.legacyReconfigureTitle': 'Prepare o PowerDNS existente como secundário de sentido fixo', // 7905a9c8
        'dnsEngine.identity.legacyReconfigureDescription': 'Primeiro, salve a identidade exata do par. A operação revisada a seguir criará um instantâneo do banco de dados vazio e da configuração do PowerDNS existente, o reconfigurará diretamente como secundário, o reiniciará e comprovará o catálogo do principal. Nenhum programa DNS temporário é usado.', // 2a68e698
        'dnsEngine.identity.legacyPairedDirect': 'Configure este PowerDNS existente diretamente como o secundário somente leitura. O banco de dados e a configuração dele ficam protegidos por um instantâneo exato para reversão.', // 55f8185e
        'dnsEngine.identity.stageAction': 'Salvar o plano de identidade DNS', // 2a965bdc
        'dnsEngine.identity.stageSavedAction': 'Plano de identidade DNS salvo', // 88982ddf
        'dnsEngine.identity.stageSuccess': 'Plano de identidade DNS salvo. Agora você pode revisar a operação do servidor DNS abaixo.', // 889f972a
        'dnsEngine.identity.stageInvalid': 'O servidor não confirmou que a identidade DNS foi preparada. Nada foi presumido; atualize o estado antes de tentar novamente.', // e8a2b0ff
        'dnsEngine.identity.stageDraft': 'Este rascunho não está atendendo o DNS. Salve-o primeiro; depois, revise e inicie expressamente a instalação do servidor DNS abaixo.', // ef2d5f65
        'dnsEngine.identity.reviewLocked': 'Salve o plano exato de identidade DNS acima antes de revisar uma instalação ou reconfiguração do servidor DNS.', // 77ca421a
        'dnsEngine.identity.bindReady': 'O BIND gerenciado está pronto', // 2d55ed12
        'dnsEngine.identity.bindPairedUnsupported': 'Primeiro, estabeleça a identidade do par. Depois de pareados, cada servidor pode usar BIND ou PowerDNS de forma independente.', // f7661a54
        'dnsEngine.identity.pairedTitle': 'Identidade do par verificada', // d81cdbc1
        'dnsEngine.identity.pairedLocked': 'Esta identidade é compartilhada pelos dois servidores e permanece fixa enquanto o par está ativo. PowerDNS e BIND podem ser escolhidos de forma independente em cada servidor.', // b990dfa6
        'dnsEngine.reviewTitle': 'Revisar a alteração: {engine}', // 1c321baf
        'dnsEngine.reviewDescription': 'Esta é uma prévia somente leitura. Confira todos os efeitos e impedimentos antes de iniciar expressamente a operação.', // 0533f6e9
        'dnsEngine.reviewLoading': 'Verificando pacotes, zonas, topologia, DNSSEC e a porta 53…', // bb1e5aee
        'dnsEngine.previewFailed': 'Não foi possível carregar a prévia da alteração do DNS. Nada foi alterado.', // 363e0c20
        'dnsEngine.previewInvalid': 'Não foi possível verificar a prévia da alteração do DNS. Nada foi alterado.', // 0d9ab738
        'dnsEngine.preview.action': 'Operação', // 0f044feb
        'dnsEngine.preview.zones': 'Zonas', // a53aa373
        'dnsEngine.preview.pending': 'Zonas pendentes', // 640d4aa6
        'dnsEngine.preview.dnssec': 'Zonas com DNSSEC', // f819213c
        'dnsEngine.preview.topology': 'Topologia', // ce0355be
        'dnsEngine.preview.downtime': 'Interrupção prevista', // b2b85536
        'dnsEngine.action.install': 'Instalar e ativar', // 6479e23d
        'dnsEngine.action.switch': 'Trocar o servidor ativo', // 58bcbee6
        'dnsEngine.action.adopt': 'Assumir a instalação existente', // 8c506415
        'dnsEngine.action.reconfigure': 'Reconfigurar o PowerDNS existente como secundário', // f14aaa97
        'dnsEngine.action.reinstall_active': 'Reinstalar o servidor DNS ativo', // 5289fe78
        'dnsEngine.action.adopt_unmanaged': 'Assumir o servidor DNS existente', // 09138df3
        'dnsEngine.topology.unconfigured': 'Não configurado', // dd1841d2
        'dnsEngine.topology.standalone': 'Individual', // c697bed3
        'dnsEngine.topology.paired': 'Servidores pareados', // 11e6ff9e
        'dnsEngine.noDowntimeExpected': 'Nenhuma prevista', // b386cd7f
        'dnsEngine.downtimeSeconds': 'Até {seconds} segundos', // bd9fb5aa
        'dnsEngine.impactsTitle': 'O que o servidor fará', // eeea40b2
        'dnsEngine.impact.installTarget': 'Instalar o pacote DNS de destino e a configuração dele gerenciada pelo painel.', // 34b09898
        'dnsEngine.impact.validateTarget': 'Validar a configuração completa do destino antes que ele possa atender ao tráfego.', // d3e5868a
        'dnsEngine.impact.publishZones': 'Publicar as zonas atuais do painel no servidor DNS de destino.', // fb362e0b
        'dnsEngine.impact.stopSource': 'Parar o servidor DNS ativo no momento somente depois que o destino estiver pronto.', // c1f1919a
        'dnsEngine.impact.startTarget': 'Iniciar o servidor de destino na porta 53 TCP e UDP e verificá-lo.', // cdba0082
        'dnsEngine.impact.briefInterruption': 'As respostas do DNS podem ficar indisponíveis por pouco tempo durante a troca final.', // 29ed0754
        'dnsEngine.impact.keepStandby': 'Manter o pacote anterior instalado, mas parado, em reserva para reversão.', // f13473cd
        'dnsEngine.impact.adoptExisting': 'Verificar a instalação existente gerenciada pelo painel e registrá-la como a autoridade DNS ativa.', // 8138d5b6
        'dnsEngine.impact.replaceExisting': 'Substituir o banco de dados em uso do PowerDNS, verificado como vazio, e a configuração gerenciada, com um instantâneo exato para reversão.', // 9f7e94e9
        'dnsEngine.impact.restartTarget': 'Reiniciar o PowerDNS uma vez para que a nova configuração de secundário entre em vigor.', // 49129623
        'dnsEngine.impact.configureSecondary': 'Registrar somente o consumidor do catálogo do principal; este secundário não pode criar nem publicar zonas locais do painel.', // 5f072521
        'dnsEngine.impact.replaceForeignConfig': 'Substituir a configuração existente deste servidor DNS pela do CelikPanel, com um instantâneo que uma reversão restabelece exatamente.', // e9e851a9
        'dnsEngine.impact.reloadTarget': 'Recarregar o servidor em execução sem pará-lo, para que ele adote a nova configuração; ele continua respondendo o tempo todo.', // d1f964fe
        'dnsEngine.impact.keepUnknownZones': 'As zonas pelas quais este servidor responde hoje e que o CelikPanel não conhece continuam sendo respondidas, mas o CelikPanel não as gerenciará.', // 03b2470c
        'dnsEngine.impact.unknown': 'O servidor informou mais uma alteração gerenciada; atualize ou recarregue o painel para ver a descrição exata dela.', // d49e3035
        'dnsEngine.blockersTitle': 'A operação não pode começar', // 1863e4d0
        'dnsEngine.blocker.identityRequired': 'Salve a identidade e a topologia do DNS acima antes de instalar, assumir ou reconfigurar a autoridade DNS.', // 17826ffc
        'dnsEngine.blocker.pairedTopology': 'O programa de destino não suporta a topologia de DNS pareado deste servidor.', // 123e07cd
        'dnsEngine.blocker.dnssec': 'Uma ou mais zonas usam DNSSEC que o programa de destino não consegue gerenciar com segurança.', // 873181f8
        'dnsEngine.blocker.pendingZones': 'A publicação de zonas ainda está pendente. Espere que todas as zonas estejam atualizadas.', // d2d149ba
        'dnsEngine.blocker.operationRunning': 'Outra operação do servidor está em andamento.', // a2d15da4
        'dnsEngine.blocker.unmanaged': 'Um servidor DNS ou uma configuração não gerenciada precisa ser analisada primeiro.', // 133281f7
        'dnsEngine.blocker.mutationsHeld': 'Este servidor está retendo todas as alterações até que uma operação interrompida seja resolvida. O programa DNS em si pode estar em ordem — o painel não pode assumi-lo enquanto a retenção durar.', // 0c1360ff
        'dnsEngine.blocker.portConflict': 'Outro processo está usando a porta 53 TCP ou UDP.', // b894b3d4
        'dnsEngine.blocker.sourceDegraded': 'O servidor DNS ativo está com falhas; corrija-o antes de trocar.', // d2207176
        'dnsEngine.blocker.targetUnavailable': 'O servidor DNS de destino não está disponível neste sistema operacional.', // 39b5d511
        'dnsEngine.blocker.pdnsPrimarySwitchPaused': 'O PowerDNS como principal de um par DNS está suspenso enquanto o suporte nativo a catálogo e reversão é concluído. Deixe em execução qualquer servidor DNS atual; revise outro programa ou plano de topologia.', // eaede0a0
        'dnsEngine.blocker.bindSourcePdnsSwitchUnsupported': 'Trocar um servidor BIND em execução pelo PowerDNS não é suportado nesta versão: uma troca interrompida não teria um caminho de recuperação independente do agente. O BIND continua atendendo; nada foi alterado. Para usar o PowerDNS, instale-o em um servidor que ainda não tenha programa DNS ou espere uma versão que indique esta troca como suportada.', // 9b63c127
        'dnsEngine.blocker.pdnsUntestedSystem': 'O PowerDNS não foi testado no sistema deste servidor, por isso não é instalado aqui. O servidor DNS atual continua respondendo; nada foi alterado. Neste sistema, use o BIND para o DNS.', // fa37e913
        'dnsEngine.blocker.pdnsArchSetupOnly': 'No Arch Linux, o PowerDNS só é instalado em um servidor que ainda não tenha programa DNS, como servidor DNS principal ou secundário (como faz a configuração do servidor). Trocar um servidor DNS existente pelo PowerDNS, reinstalar ou reconfigurar o PowerDNS não é oferecido no Arch Linux nesta versão. O servidor DNS atual continua respondendo; nada foi alterado. Use o BIND, ou um servidor Debian 13, para esta alteração.', // 612b91b6
        'dnsEngine.blocker.agentIncompatible': 'O painel e o agente não oferecem a mesma capacidade de programa DNS. Conclua a atualização dos dois e depois atualize o estado.', // d5feb878
        'dnsEngine.blocker.alreadyActive': 'O servidor DNS selecionado já está ativo.', // 1e233a56
        'dnsEngine.blocker.staleRevision': 'O estado do DNS mudou depois que esta página foi carregada. Atualize o estado e revise novamente.', // 4332edae
        'dnsEngine.blocker.optionsUnadoptable': 'Este servidor grava uma configuração que o CelikPanel gerencia em uma forma que o CelikPanel não pode assumir. Ela está indicada abaixo, com o arquivo e a linha.', // dd1a9cd5
        'dnsEngine.blocker.viewsUnadoptable': 'A configuração de DNS deste servidor está dividida em views. O CelikPanel ainda não consegue gerenciar um servidor configurado assim. Ela está indicada abaixo, com o arquivo e a linha.', // d5f432e7
        'dnsEngine.blocker.configUnreadable': 'O CelikPanel não conseguiu ler toda a configuração de DNS deste servidor, por isso não consegue comprovar que pode gerenciá-lo. O trecho está indicado abaixo, com o arquivo e a linha.', // 40c789c7
        'dnsEngine.blocker.unknown': 'O servidor informou um impedimento desconhecido. Recarregue ou atualize o painel.', // 66298467
        'dnsEngine.downtimeAcknowledgement': 'Entendo que o DNS autoritativo pode ficar indisponível por pouco tempo durante esta alteração.', // 1693a3df
        'dnsEngine.adoption.title': 'Este servidor já tem um servidor DNS que o CelikPanel não instalou.', // 12608d3e
        'dnsEngine.adoption.body': 'Assumi-lo substitui a configuração dele pela do CelikPanel e o inicia. As zonas pelas quais ele responde hoje e que o CelikPanel não conhece continuam sendo respondidas, mas o CelikPanel não as gerenciará.', // 3119d600
        'dnsEngine.adoption.acknowledgement': 'Entendo que o CelikPanel substituirá a configuração deste servidor DNS e o iniciará, e que as zonas pelas quais ele responde hoje e que o CelikPanel não conhece continuarão sendo respondidas sem que o CelikPanel as gerencie.', // 8023c76c
        'dnsEngine.adoption.titleRunning': 'Este servidor está executando um servidor DNS que o CelikPanel não instalou.', // 51e77503
        'dnsEngine.adoption.bodyRunning': 'Assumi-lo substitui a configuração dele pela do CelikPanel e o recarrega sem pará-lo, por isso ele continua respondendo o tempo todo. As zonas pelas quais ele responde hoje e que o CelikPanel não conhece continuam sendo respondidas, mas permanecem nos arquivos do próprio servidor, e o CelikPanel não as gerenciará — e as configurações do CelikPanel, sem recursão e sem transferências de zona, passam a valer para o servidor inteiro.', // db95ad03
        'dnsEngine.adoption.acknowledgementRunning': 'Entendo que o CelikPanel substituirá a configuração deste servidor DNS e o recarregará, e que as zonas pelas quais ele responde hoje e que o CelikPanel não conhece continuarão sendo respondidas, mas não serão gerenciadas pelo CelikPanel.', // d0dc521d
        'dnsEngine.adoption.settingsTitle': 'Configurações que o CelikPanel assume', // bc80e6cd
        'dnsEngine.adoption.settingsIntro': 'Este servidor as define em {file}. O CelikPanel passa a gerenciá-las a partir de agora, e uma reversão recoloca o arquivo exatamente como está hoje.', // 6f3190ed
        'dnsEngine.adoption.settingsNow': 'Agora', // fe18013d
        'dnsEngine.adoption.settingsAfter': 'Depois', // 7b68fe55
        'dnsEngine.adoption.settingsUnchanged': 'Mesmo valor — nada muda', // 330c723d
        'dnsEngine.adoption.settingsLine': 'linha {line}', // 29e158ea
        'dnsEngine.adoption.refusalTitle': 'O CelikPanel não pode assumir este servidor como ele está', // 66bdefb5
        'dnsEngine.adoption.refusal.nested_scope': '{directive} está dentro de outro bloco em {file}, linha {line}. O CelikPanel só assume uma configuração escrita diretamente no bloco options. Passe-a para lá ou remova-a e depois revise esta alteração novamente.', // 3384cec6
        'dnsEngine.adoption.refusal.not_a_statement': '{directive} aparece em {file}, linha {line}, onde o CelikPanel não consegue lê-la como uma configuração separada. Escreva-a em uma linha própria no bloco options ou remova-a e depois revise esta alteração novamente.', // 1170f659
        'dnsEngine.adoption.refusal.unterminated': '{directive} em {file}, linha {line}, não tem o ponto e vírgula final dentro do bloco options, por isso o CelikPanel não consegue saber onde termina. Corrija-a ou remova-a e depois revise esta alteração novamente.', // a41e5922
        'dnsEngine.adoption.refusal.unknown': '{directive} em {file}, linha {line}, está escrita em uma forma que o CelikPanel não pode assumir. Simplifique-a ou remova-a e depois revise esta alteração novamente.', // e3f81a12
        'dnsEngine.adoption.viewsTitle': 'O CelikPanel ainda não pode gerenciar este servidor', // a9a87bb1
        'dnsEngine.adoption.views.declared': 'Este servidor responde a partir de views: {file} declara uma na linha {line}. O BIND permite que uma view se sobreponha às configurações que o CelikPanel gerencia, e, quando existe uma view, todas as zonas precisam estar dentro de uma; assim, o CelikPanel estaria assumindo configurações que não controla. O suporte a views está previsto. Até lá, assuma um servidor cujas zonas e configurações não estejam divididas em views, ou remova as views de {file} e revise esta alteração novamente.', // e0f7d332
        'dnsEngine.adoption.views.unreadable': 'O CelikPanel não conseguiu acompanhar a configuração que este servidor inclui em {file}, linha {line}, por isso não consegue saber se o servidor responde a partir de views — e uma view se sobreporia às configurações que o CelikPanel gerencia. Torne esse arquivo legível ou remova a linha que o inclui e depois revise esta alteração novamente.', // e9c933fc
        'dnsEngine.requestIDFailed': 'Não foi possível criar um identificador seguro para a operação. Nada foi alterado.', // 8d5dd3bf
        'dnsEngine.recoveryUnavailable': 'Esta aba não conseguiu salvar os dados de recuperação. Nada foi alterado.', // d5fcf204
        'dnsEngine.switchFailed': 'A alteração do DNS não começou. Atualize o estado antes de tentar novamente.', // bf3aad87
        'dnsEngine.switchAppliedNeedsRefresh': 'A alteração do DNS foi aplicada, mas o que vem depois dela está incompleto. Verifique ou atualize o estado do DNS antes de continuar.', // 0a28ed1b
        'dnsEngine.switchPartialUnverified': 'A operação foi parcial, e nenhuma alteração do DNS foi comprovada. Verifique o estado do DNS antes de continuar.', // fb8c25bd
        'dnsEngine.switchAmbiguous': 'A conexão terminou antes que o resultado fosse conhecido. Verifique o estado atual do DNS antes de continuar.', // 325f0e26
        'dnsEngine.switchCompleted': 'A alteração do DNS foi concluída e verificada.', // e1aec19a
        'dnsEngine.operation.title': 'Operação do DNS', // b4c7272d
        'dnsEngine.operation.status.running': 'O servidor está aplicando esta alteração.', // 4071b9b7
        'dnsEngine.operation.status.rolling_back': 'O servidor está restabelecendo o estado anterior verificado.', // 8b38998a
        'dnsEngine.operation.status.recovery_required': 'A operação no servidor terminou, mas o painel ainda precisa verificar ou restabelecer o estado do DNS.', // 7b2ce3ec
        'dnsEngine.operation.status.succeeded': 'A alteração foi concluída e verificada.', // 9bb6b6be
        'dnsEngine.operation.status.rolled_back': 'A alteração não foi efetivada; o estado anterior verificado foi restabelecido.', // 3aeea67f
        'dnsEngine.operation.status.failed': 'A alteração falhou e requer atenção.', // c281f8b5
        'dnsEngine.operation.autoTracking': 'Atualização automática', // 64f4adcb
        'dnsEngine.operation.target': 'Servidor de destino', // 41d270d7
        'dnsEngine.operation.phase': 'Fase atual', // 44c03cec
        'dnsEngine.operation.elapsed': 'Tempo decorrido', // 4bbe7283
        'dnsEngine.operation.updated': 'Última atualização', // b36e466c
        'dnsEngine.operation.id': 'ID da operação', // 05a6857f
        'dnsEngine.operation.lastError': 'Último erro:', // af73af02
        'dnsEngine.operation.phase.planned': 'Planejada', // fb6f7c93
        'dnsEngine.operation.phase.staging': 'Preparando', // cf1aa6cc
        'dnsEngine.operation.phase.staged': 'Preparada', // 37932e60
        'dnsEngine.operation.phase.activating': 'Instalando e ativando', // c16102c4
        'dnsEngine.operation.phase.verifying': 'Verificando o serviço DNS', // ef42f9fb
        'dnsEngine.operation.phase.rolling_back': 'Restabelecendo o estado anterior', // d977b444
        'dnsEngine.operation.phase.committed': 'Efetivada', // dd906185
        'dnsEngine.operation.phase.rolled_back': 'Revertida', // 71592236
        'dnsEngine.operation.phase.failed': 'Falhou', // 031a8f0f
        'dnsEngine.operation.elapsedSeconds': '{seconds} s', // ae1a4a1e
        'dnsEngine.operation.elapsedMinutes': '{minutes} min', // e1bded87
        'dnsEngine.operation.elapsedHours': '{hours} h {minutes} min', // f0fefa11
        'dnsEngine.operation.trackingReadFailed': 'O acompanhamento automático não conseguiu verificar o estado mais recente do DNS. A última operação verificada continua bloqueada, e o acompanhamento tentará novamente de forma automática.', // ee1efa72
        'dnsEngine.operation.trackingDelayed': 'Esta operação está demorando mais do que o esperado. O acompanhamento automático continua a cada 15 segundos; não inicie a alteração novamente.', // b62983ba
        'dnsEngine.trackingReconcileFailed': 'O painel não conseguiu conciliar esta operação com o servidor. A última fase registrada continua visível; não inicie a alteração novamente.', // 6680b3e2
        'dnsEngine.starting': 'Iniciando…', // bbe5fc3b
        'dnsEngine.confirm': 'Iniciar esta alteração do DNS', // 8127cf8a
    },
};
