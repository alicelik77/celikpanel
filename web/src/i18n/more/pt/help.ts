// Written by scripts/translations.mjs; do not edit by hand.
export const help: Record<string, string> = {
    'bind.what': 'O BIND é o servidor DNS mais antigo e mais usado da internet. Neste painel, ele é a alternativa ao PowerDNS: responde às consultas DNS dos domínios que você hospeda e, como os dois fazem o mesmo trabalho na mesma porta, apenas um deles é executado em cada servidor. Escolha o BIND se você o conhece bem ou precisa de um dos recursos específicos dele.', // 5a242918
    'bind.tips.0': 'Sempre que possível, gerencie os registros na página DNS — é editando arquivos de zona manualmente que acontece a maioria dos acidentes com DNS.', // e4e8a3c0
    'bind.tips.1': 'Se você editar um arquivo de configuração ou de zona da lista, reinicie em seguida e consulte imediatamente o log abaixo para confirmar que todas as zonas foram carregadas sem erros.', // 2efe91ba
    'bind.tips.2': 'Um único erro de digitação em um arquivo de zona pode deixar o domínio inteiro fora do ar; por isso, altere uma coisa de cada vez.', // a5033984
    'bind.tips.3': 'O BIND e o PowerDNS não podem atender na porta 53 ao mesmo tempo. O painel mantém somente um ativo; o outro pode continuar instalado e parado, em reserva para uma reversão segura.', // 863c3786
    'bind.symptom.0': 'Ele não inicia (ou um domínio desapareceu) depois da edição de uma configuração.', // abe2c7b5
    'bind.fix.0': 'O log abaixo indica exatamente o arquivo e a linha em que ele travou. Desfaça sua última alteração no editor e reinicie. Se a mensagem for incompreensível, não tente adivinhar — este é um bom momento para chamar um especialista.', // 7e8408e6
    'bind.symptom.1': 'Um domínio hospedado não resolve.', // 562dade6
    'bind.fix.1': 'Verifique se o serviço está em execução, confira os registros na página DNS e veja se o registrador aponta os servidores de nomes do domínio para este servidor. Lembre-se de que as alterações podem levar até o TTL do registro para se propagar.', // 944e7f54
    'bind.symptom.2': 'Ele não inicia, e o log diz que a porta 53 está em uso.', // 22cfdbd7
    'bind.fix.2': 'O PowerDNS (ou outro servidor DNS) ainda está em execução. Só cabe um servidor DNS por servidor — pare ou desinstale o outro.', // 06db2013
    'clamav.what': 'O ClamAV é um verificador antivírus. Ele procura vírus e outros programas maliciosos em arquivos — na maioria das vezes, em anexos de e-mail e em arquivos que os usuários enviam a este servidor. Ele mantém as definições de vírus atualizadas por conta própria; você precisa dele principalmente se este servidor lida com e-mails ou aceita o envio de arquivos.', // 4e2b31ff
    'clamav.tips.0': 'Tenha paciência na inicialização: a primeira vez (e cada reinicialização) pode levar alguns minutos, enquanto ele carrega as definições de vírus na memória. Isso é normal.', // c02114c7
    'clamav.tips.1': 'O ClamAV consome muita memória — muitas vezes precisa de mais de 1 GB de RAM mesmo sem fazer nada. Em um servidor pequeno, só o mantenha se realmente o usar.', // 9b7a82b7
    'clamav.tips.2': 'Procure mensagens de atualização da base de vírus no log abaixo para confirmar que as definições continuam atualizadas; o atualizador é executado junto com o verificador.', // 93d85148
    'clamav.tips.3': 'Se este servidor não lida com e-mails nem com envios de usuários, desinstalar o ClamAV é uma forma segura de liberar muita memória.', // dd06a86f
    'clamav.symptom.0': 'Ele parece travado em “iniciando” há muito tempo.', // 560d5ed0
    'clamav.fix.0': 'Espere vários minutos — carregar a base de vírus é realmente demorado. Só reinicie se o log abaixo mostrar um erro de fato.', // 62009885
    'clamav.symptom.1': 'O servidor ficou lento ou sem memória depois da instalação.', // 12b46110
    'clamav.fix.1': 'O ClamAV precisa de muita RAM. Em servidores com menos de cerca de 2 GB disponíveis, desinstale-o ou amplie o servidor.', // 51206231
    'clamav.symptom.2': 'O log avisa que a base de vírus está desatualizada.', // 6b267bfc
    'clamav.fix.2': 'Reinicie o serviço para que o atualizador seja executado novamente. Se o aviso continuar voltando, o servidor talvez não esteja alcançando os servidores de atualização — vale a pena pedir a um especialista que verifique a conexão de saída.', // 57861bb0
    'domain-connection.what': 'Um domínio só funciona quando a internet sabe quem responde por esse nome. Esta seção mostra, ao vivo, qual é essa resposta neste momento e informa exatamente o que digitar no seu registrador para que ela fique correta. É uma configuração feita uma única vez na empresa em que você comprou o domínio.', // 4c4d1bb4
    'domain-connection.tips.0': 'Há dois caminhos válidos: entregar o gerenciamento do DNS a este servidor (Caminho A) ou deixar o DNS onde está e apenas apontar o endereço para cá (Caminho B).', // 97cebb4a
    'domain-connection.tips.1': 'Com o DNS local, os registros de e-mail podem ser mantidos pelo painel. Com um provedor de DNS externo, copie para lá os registros recomendados de e-mail e de autenticação e verifique-os.', // 8ea6b3ef
    'domain-connection.tips.2': 'Se você só precisa publicar um site, o Caminho B é suficiente e tem menos etapas.', // 1235cc92
    'domain-connection.tips.3': 'Não espere um resultado imediato: as alterações de DNS levam de 15 minutos a 24 horas para se propagar. O botão “Verificar novamente” mostra a situação real, em vez de supor.', // 0a14eda5
    'domain-connection.tips.4': 'Todos os valores desta página podem ser copiados — você nunca precisa digitá-los de novo no formulário do seu registrador.', // 168e8e3b
    'domain-connection.symptom.0': 'Aparece “Aponta para outro lugar”.', // bf119c81
    'domain-connection.fix.0': 'O domínio aponta atualmente para outro servidor. No seu registrador, substitua o registro A antigo pelo endereço deste servidor ou mude para o Caminho A. Se você não se lembra do endereço antigo, a linha “Resolve agora para”, acima, o informa.', // 62db5be4
    'domain-connection.symptom.1': 'Aparece “Ainda não resolve”.', // 2c4c1eb6
    'domain-connection.fix.1': 'O domínio talvez tenha sido registrado há pouco, ou os servidores de nomes dele acabaram de ser alterados; a propagação leva algumas horas. Se um dia depois ainda aparecer isso, confira no seu registrador se os servidores de nomes foram realmente salvos.', // 9ba67c30
    'domain-connection.symptom.2': 'Aparece que os servidores de nomes apontam para cá, mas o endereço não corresponde.', // 53892e68
    'domain-connection.fix.2': 'O DNS é gerenciado aqui, mas o registro A do domínio mostra um endereço diferente. Na aba DNS, atualize o registro A para o endereço deste servidor — ou, se você acabou de alterá-lo, espere que se propague.', // 8b1deb8d
    'domain-connection.symptom.3': 'Não é possível emitir um certificado.', // 1e8345c9
    'domain-connection.fix.3': 'Antes de emitir qualquer coisa, o próprio Let\'s Encrypt verifica se o domínio resolve para este servidor. A etapa do certificado precisa esperar até que esta seção mostre “Conectado” — essa é uma regra do emissor do certificado, não uma limitação do painel.', // 52479089
    'dns-server-settings.what': 'Esta página define o par de servidores de nomes compartilhado por todos os domínios hospedados e se esta máquina funciona sozinha ou pareada com outra máquina de DNS. Em um par, os dois painéis usam os mesmos dois nomes; cada máquina é responsável pelas zonas criadas no próprio painel e mantém cópias sempre atualizadas das zonas criadas na outra.', // d494ff19
    'dns-server-settings.tips.0': 'No modo pareado, um nome deve resolver para esta máquina e o outro, para a máquina pareada. Se os dois nomes mostrarem o mesmo IP, não há redundância.', // cb5b3ade
    'dns-server-settings.tips.1': 'Use o mesmo par de servidores de nomes nos dois painéis. Quando o DNS público identifica esta máquina e a pareada, o assistente prepara essa associação, e a ação final salva os nomes e a topologia juntos.', // 5e1348bc
    'dns-server-settings.tips.2': 'Configure as duas associações no domínio principal ao qual os nomes pertencem: A/AAAA na zona autoritativa dele e servidores de nomes filhos (glue) no registrador dele. Um domínio de cliente hospedado apenas escolhe este par em “alterar servidores de nomes”; ele não cria servidores de nomes filhos próprios.', // 8817035d
    'dns-server-settings.tips.3': 'Salve o “Modo pareado” nas duas máquinas. Assim, as zonas criadas em um servidor podem ser copiadas para o outro, e vice-versa.', // 1d4ac2a7
    'dns-server-settings.tips.4': 'Os painéis não compartilham contas nem chaves de API. O PowerDNS normalmente usa UDP 53 para NOTIFY e TCP 53 para a transferência de zona (AXFR), por isso os dois protocolos precisam estar abertos nos dois sentidos.', // c10298f2
    'dns-server-settings.symptom.0': 'Os nomes estão marcados como deduzidos do nome do host do painel.', // 4ae4c228
    'dns-server-settings.fix.0': 'Se eles são o par compartilhado que você quer, não é preciso alterá-los. Revise a associação dos servidores e continue; uma única ação final salva os nomes e o modo de operação.', // 9cc250fa
    'dns-server-settings.symptom.1': 'Os dois nomes apontam para a mesma máquina.', // 6b60f9ba
    'dns-server-settings.fix.1': 'Isso não é um par DNS. Aponte o registro A/AAAA de um nome para este servidor e o do outro nome para o servidor pareado; depois, verifique novamente quando o DNS público estiver atualizado.', // 93b5ac53
    'dns-server-settings.symptom.2': 'Aparece que TCP/53 não pode ser alcançado.', // 54942ae7
    'dns-server-settings.fix.2': 'O PowerDNS talvez não esteja em execução no servidor pareado, ou um firewall do servidor ou do provedor pode estar bloqueando a porta TCP 53. Permita TCP 53 nos dois sentidos; UDP 53 também precisa estar aberto para as consultas DNS públicas normais.', // 190ddadd
    'dns-server-settings.symptom.3': 'Uma zona não aparece no servidor pareado.', // b42def69
    'dns-server-settings.fix.3': 'Confirme que os dois painéis salvaram os mesmos nomes, o “Modo pareado”, o IP correto do servidor associado e o nome correto dele. Depois, altere a zona local uma vez e verifique novamente a porta TCP 53.', // 2cd1f028
    'dovecot.what': 'O Dovecot é o serviço que permite que aplicativos de e-mail — Outlook, Thunderbird, celulares — abram as caixas de correio guardadas neste servidor. Ele cuida das entradas por IMAP e POP3, entrega as mensagens ao aplicativo e mantém as pastas sincronizadas. Você precisa dele sempre que alguém lê e-mails hospedados aqui, também pelo webmail.', // ff0c668d
    'dovecot.tips.0': 'Se os usuários de repente não conseguirem entrar, reiniciar com os botões acima resolve a maioria dos problemas passageiros — reiniciar nunca exclui e-mails.', // 400e3fb7
    'dovecot.tips.1': 'Confira a lista de portas abertas: 143/993 (IMAP) e 110/995 (POP3) devem aparecer para que os aplicativos de e-mail possam se conectar.', // dabed6c7
    'dovecot.tips.2': 'As entradas que falharam aparecem no log abaixo — filtre pelo endereço de e-mail para ver se é uma senha errada ou outra coisa.', // 09db0ac8
    'dovecot.tips.3': 'Alterar a senha de uma caixa de correio no painel não exige reiniciar; o Dovecot usa a nova senha na próxima entrada.', // 9b0baa9d
    'dovecot.tips.4': 'O webmail (Roundcube) também lê os e-mails pelo Dovecot — se o webmail falhar, verifique primeiro aqui.', // ab8e44b2
    'dovecot.symptom.0': 'Um aplicativo de e-mail diz que a entrada falhou, mas a senha está certa.', // 88a13476
    'dovecot.fix.0': 'Filtre o log abaixo pelo endereço de e-mail. Se ele mostrar uma falha de autenticação, defina a senha da caixa de correio novamente no painel e tente outra vez. Confira também se o aplicativo usa o endereço de e-mail completo como nome de usuário.', // 048d09ab
    'dovecot.symptom.1': 'Os aplicativos de e-mail não conseguem se conectar ou o tempo limite se esgota.', // 2e0d305b
    'dovecot.fix.1': 'Confirme que o Dovecot está em execução e que as portas 993 e 995 aparecem na lista de portas abertas. Se ele estiver em execução, mas as portas não aparecerem, reinicie-o; se isso não ajudar, as primeiras linhas de erro no log informam o motivo.', // 98feb0e2
    'dovecot.symptom.2': 'Os aplicativos de e-mail mostram avisos de certificado.', // 853d9e0a
    'dovecot.fix.2': 'O aplicativo provavelmente está se conectando com um nome que não corresponde ao certificado do servidor. Use nele o nome de host do e-mail (por exemplo, mail.yourdomain.com) e confirme que um certificado foi emitido para esse nome no painel.', // b144cdb2
    'fail2ban.what': 'O Fail2ban acompanha os logs deste servidor e bloqueia temporariamente qualquer endereço da internet que falhe repetidamente ao entrar — por exemplo, robôs que tentam adivinhar senhas de SSH ou de e-mail. Ele trabalha discretamente em segundo plano e protege todos os serviços do servidor. Raramente é preciso mexer nele; o trabalho dele é simplesmente continuar em execução.', // ccf17aea
    'fail2ban.tips.0': 'Dê uma olhada no log abaixo de vez em quando — cada linha “Ban” é um ataque que foi impedido. Ver muitas delas é um bom sinal, não um mau.', // cb42ed47
    'fail2ban.tips.1': 'Os bloqueios são temporários de propósito. Se alguém bloquear o próprio acesso ao digitar a senha errada, esperar um pouco normalmente resolve.', // d4c7c7ea
    'fail2ban.tips.2': 'Se você editar um dos arquivos de configuração dele na lista, reinicie o serviço em seguida para que a alteração tenha efeito.', // 0c2bc382
    'fail2ban.tips.3': 'Mantenha-o sempre em execução. Pará-lo não muda nada visível, mas deixa o servidor exposto a tentativas incessantes de adivinhar senhas.', // 75fc861d
    'fail2ban.symptom.0': 'Você ou um cliente foi bloqueado depois de algumas senhas erradas.', // dcf70e9c
    'fail2ban.fix.0': 'Espere — os banimentos expiram por si sós, normalmente em minutos ou horas. Conectar-se por outra rede (como a de dados móveis) também funciona. Se for urgente, um especialista pode remover o banimento manualmente.', // 07480e6d
    'fail2ban.symptom.1': 'O serviço aparece com falha depois de uma alteração de configuração.', // 2e1027e6
    'fail2ban.fix.1': 'Abra o log abaixo — ele indica exatamente a configuração que não foi aceita. Desfaça sua última edição no editor de configuração e reinicie.', // 3c2188eb
    'fail2ban.symptom.2': 'O mesmo endereço aparece banido repetidas vezes no log.', // 828cd380
    'fail2ban.fix.2': 'Isso é normal: os robôs voltam, e o Fail2ban os bloqueia novamente a cada vez. Você não precisa fazer nada.', // 45c693ac
    'mariadb.what': 'O MariaDB é um servidor de banco de dados compatível com o MySQL — ele guarda os dados da maioria das aplicações web populares, incluindo o WordPress e a maior parte dos programas de loja virtual. Quase todo site baseado em PHP precisa dele. Se você hospeda esse tipo de site, o MariaDB deve estar instalado e em execução.', // 37dbcdeb
    'mariadb.tips.0': 'Prefira “Reiniciar” a “Parar” — enquanto o MariaDB está parado, todos os sites que usam banco de dados mostram erros.', // e3c56823
    'mariadb.tips.1': 'Crie bancos de dados e usuários nas páginas de bancos de dados do painel; o painel os conecta aos seus sites, para que os dados de acesso permaneçam consistentes.', // 5dfa2587
    'mariadb.tips.2': 'O MariaDB escuta na porta 3306, normalmente só para o próprio servidor. Mantenha-a fechada para a internet, a menos que um aplicativo remoto realmente precise dela.', // 9138a887
    'mariadb.tips.3': 'Se um site recém-instalado não consegue acessar o banco de dados, compare o nome do banco de dados, o usuário e a senha com os que o painel criou.', // 6641795c
    'mariadb.tips.4': 'Acompanhe o log depois de reiniciar — às vezes o MariaDB leva um momento verificando os arquivos de dados antes de aceitar conexões.', // b2aa181f
    'mariadb.symptom.0': 'Os sites mostram “Error establishing a database connection” (erro ao conectar ao banco de dados).', // 592f680d
    'mariadb.fix.0': 'Primeiro, verifique nesta página se o MariaDB está em execução; se ele parou, clique em “Iniciar” e acompanhe o log. Se estiver em execução, os dados de acesso do site ao banco de dados provavelmente estão errados — compare-os com os da página de bancos de dados.', // c541dc79
    'mariadb.symptom.1': 'O MariaDB para por conta própria a cada poucos dias.', // 06e36ca3
    'mariadb.fix.1': 'A causa mais comum é o servidor ficar sem memória; as linhas do log logo antes da parada normalmente dizem isso. Reiniciar o traz de volta, mas, se continuar acontecendo, o servidor muito provavelmente precisa de mais memória — vale a pena consultar um especialista ou ampliar o servidor.', // 03656877
    'mariadb.symptom.2': 'Ele não inicia, e o log menciona tabelas corrompidas ou com falha (corrupted, crashed).', // 5e7b6632
    'mariadb.fix.2': 'Não insista em forçar a inicialização. Isso normalmente pode ser reparado, mas é um trabalho delicado: restaure um backup recente, se tiver um; caso contrário, o mais seguro é que um especialista faça o reparo.', // 5b2553eb
    'mariadb.symptom.3': 'Tudo o que usa o banco de dados ficou lento.', // 031eaef5
    'mariadb.fix.3': 'Primeiro, reinicie o MariaDB — isso normalmente ajuda por algum tempo. Se a lentidão continuar voltando, uma aplicação pode estar executando consultas pesadas ou o servidor pode precisar de mais memória; encontrar a causa é trabalho para um especialista.', // 0e4da382
    'memcached.what': 'O Memcached é um cache em memória simples e muito rápido — faz o mesmo trabalho que o Redis, acelerando os sites ao manter na RAM os dados mais usados, só que com menos recursos e ainda menos complicação. Algumas aplicações pedem especificamente o Memcached em vez do Redis. Normalmente você precisa de apenas um dos dois, a menos que aplicações diferentes exijam ambos.', // a186629b
    'memcached.tips.0': 'Instale o cache que a documentação da sua aplicação pedir; manter Redis e Memcached em execução “por precaução” só desperdiça memória.', // 4ea1fdf5
    'memcached.tips.1': 'Reinicie à vontade — tudo no Memcached é temporário por natureza, e as aplicações reconstroem o cache por conta própria.', // 6b4899af
    'memcached.tips.2': 'Os sites deste servidor não podem alcançá-lo: ele não pede senha, por isso todo site poderia ler e alterar os dados de todos os sites. O proprietário do servidor pode abri-lo a um site com uma entrada para a conta desse site no arquivo do proprietário (/etc/celikpanel-reach/allow.nft); todo site autorizado pode ler e alterar o que os outros guardam lá, por isso só autorize sites de um único cliente em quem você confia. Os programas que você executa neste servidor fora dos sites o alcançam como antes, em 127.0.0.1, porta 11211. Confira na lista de portas abertas se essa porta NÃO está aberta para a internet.', // 9750ee97
    'memcached.tips.3': 'Ele reserva uma quantidade fixa de memória ao iniciar; você pode aumentá-la ou diminuí-la no arquivo de configuração e depois reiniciar.', // 13d2bf6a
    'memcached.symptom.0': 'Uma aplicação diz que não consegue acessar o Memcached.', // 068bd898
    'memcached.fix.0': 'Um site deste servidor não pode alcançá-lo: ele não pede senha, por isso todo site poderia ler e alterar os dados de todos os sites; um cache dentro do próprio site (em arquivo ou no banco de dados) funciona no lugar dele. Se o site precisar usá-lo, o proprietário do servidor pode abri-lo somente a esse site no arquivo do proprietário (/etc/celikpanel-reach/allow.nft); todo site autorizado pode ler e alterar o que os outros guardam lá. No caso de um programa que você executa fora dos sites, verifique se o Memcached está em execução e reinicie-o se necessário; o programa deve apontar para 127.0.0.1, porta 11211. Alguns programas também precisam ter instalado o próprio adicional para Memcached (como uma extensão PHP).', // 62f724bd
    'memcached.symptom.1': 'Os dados em cache parecem desaparecer rápido demais.', // fdb88303
    'memcached.fix.1': 'A memória reservada para ele provavelmente é pequena demais, por isso as entradas antigas são descartadas cedo. Aumente a configuração de memória no arquivo de configuração e reinicie.', // 86720ba4
    'memcached.symptom.2': 'A porta 11211 aparece aberta para a internet.', // 19d84f6a
    'memcached.fix.2': 'Corrija isso sem demora — servidores Memcached acessíveis publicamente são usados em ataques. Ele deve escutar somente em 127.0.0.1; ajuste a configuração e reinicie, ou consulte um especialista se não tiver certeza.', // 2c7379a5
    'netdata.what': 'O Netdata desenha gráficos ao vivo de tudo o que este servidor faz — CPU, memória, disco, rede e mais, atualizados a cada segundo — e guarda o histórico recente. Ele tem uma página web própria, aberta a partir deste painel. É a ferramenta para responder a perguntas como “por que o servidor estava lento às três horas?”', // 1d6ac454
    'netdata.tips.0': 'Abra a página de gráficos por aqui e apenas observe por um minuto — você logo aprende como é o “normal” deste servidor, e assim os dias estranhos ficam evidentes.', // fd1f06b9
    'netdata.tips.1': 'Ele só observa; nunca altera nada. Instalá-lo, pará-lo ou desinstalá-lo é sempre seguro.', // 8bdd9e7d
    'netdata.tips.2': 'O próprio monitoramento consome um pouco de CPU e RAM. Em um servidor muito pequeno, não há problema em manter o Netdata parado e iniciá-lo somente para investigar um problema.', // d0e0c9ff
    'netdata.tips.3': 'A página de gráficos dele não deve ficar aberta para toda a internet — confira a lista de portas abertas e mantenha o acesso limitado.', // c2a633ec
    'netdata.symptom.0': 'A página de gráficos não abre.', // 098bee9e
    'netdata.fix.0': 'Verifique se o serviço está em execução e reinicie-o; depois, tente o link da página novamente. O log abaixo informa se algo falhou na inicialização.', // 4fc05567
    'netdata.symptom.1': 'O servidor parece mais lento desde a instalação do Netdata.', // ae032763
    'netdata.fix.1': 'O monitoramento tem um custo pequeno, mas real. Em servidores com poucos recursos, pare o Netdata quando não o estiver usando ou desinstale-o.', // b8febd36
    'netdata.symptom.2': 'Os gráficos têm lacunas.', // a6f38144
    'netdata.fix.2': 'Lacunas significam que o Netdata estava parado ou que o servidor estava tão sobrecarregado que não conseguiu registrar. Consulte o log abaixo por volta da hora da lacuna — muitas vezes, a própria lacuna é um indício de que outra coisa estava com dificuldades.', // 66aafd00
    'nginx.what': 'O Nginx é o servidor web que responde às solicitações dos navegadores dos visitantes. Neste servidor, ele entrega todos os sites que você hospeda aqui, e as páginas do próprio painel também passam por ele. Ele precisa estar em execução sempre que você quiser que seus sites possam ser acessados.', // e3d0d755
    'nginx.tips.0': 'Reiniciar leva só um momento, e os visitantes raramente percebem; por isso, não hesite em usar o botão “Reiniciar” depois de editar um arquivo de configuração.', // 6b8436f8
    'nginx.tips.1': 'Se um site deixar de carregar logo depois que você editou um arquivo de configuração, essa edição é a primeira suspeita — abra o arquivo novamente na lista de configurações e desfaça a alteração.', // 0961c6e7
    'nginx.tips.2': 'Confira a lista de portas abertas: o nginx deve estar escutando nas portas 80 e 443. Se elas não aparecerem, o servidor não está aceitando tráfego web.', // 11e9ae3d
    'nginx.tips.3': 'Digite um nome de domínio no filtro do visualizador de logs para ver somente o tráfego e os erros desse site.', // 36e85a62
    'nginx.tips.4': 'Não desinstale o nginx enquanto houver sites no ar — todos os sites deste servidor ficam fora do ar até que ele volte.', // 0ad55d69
    'nginx.symptom.0': 'Nenhum site carrega; os navegadores dizem que a conexão foi recusada.', // f0ec4350
    'nginx.fix.0': 'Verifique no início desta página se o nginx está em execução. Se ele parou, clique em “Iniciar” e acompanhe o log abaixo — o motivo de ele não iniciar normalmente aparece por extenso em uma linha de erro vermelha.', // b7fb023e
    'nginx.symptom.1': 'O Nginx se recusa a iniciar depois de uma alteração de configuração.', // 5679a57a
    'nginx.fix.1': 'O log normalmente indica exatamente o arquivo e a linha com o erro. Abra esse arquivo na lista de configurações, corrija ou desfaça a edição e depois inicie o nginx novamente.', // 8d387c3b
    'nginx.symptom.2': 'Um site mostra o conteúdo de outro site ou uma página padrão.', // cd5fb037
    'nginx.fix.2': 'Normalmente é uma confusão de domínios. Verifique o domínio na página do próprio site e confirme na página de registros DNS que os registros apontam para este servidor. Se persistir, a configuração do site talvez precise da análise de um especialista.', // c0acc32b
    'nginx.symptom.3': 'Os sites carregam, mas mostram um erro “502 Bad Gateway”.', // 72c41fff
    'nginx.fix.3': 'O Nginx em si está bem — é a aplicação por trás dele (PHP ou Node) que não responde. Vá à página desse serviço e reinicie-o lá.', // d0556d4d
    'node.what': 'O Node.js executa aplicativos JavaScript no servidor — aplicativos web modernos e APIs criados com ferramentas como Next.js ou Express precisam dele. Cada site pode usar a própria versão do Node, e os aplicativos são executados por trás do nginx, que repassa a eles o tráfego dos visitantes. Você só precisa do Node se hospedar esse tipo de aplicativo; sites apenas em PHP ou estáticos não o usam.', // 48f6d203
    'node.tips.0': 'Os aplicativos Node nunca ficam expostos diretamente à internet — o nginx fica na frente deles. Se um site Node estiver fora do ar, verifique tanto esta página quanto o nginx.', // a7a2fb99
    'node.tips.1': 'O aplicativo de cada site é executado como um processo próprio, por isso reiniciar um não afeta os outros.', // 6d29441b
    'node.tips.2': 'Escolha a versão do Node de cada site na página do próprio site; muitas vezes os aplicativos exigem uma versão principal específica, por isso consulte a documentação do aplicativo.', // ec9a2369
    'node.tips.3': 'Depois de implantar código novo em um site Node, reinicie o aplicativo desse site — o código novo só passa a valer depois de reiniciar.', // 4fde0bcd
    'node.tips.4': 'Acompanhe o log com o nome do site no filtro; quando falham, os aplicativos Node gravam o erro ali.', // 5c0b6652
    'node.symptom.0': 'O site mostra “502 Bad Gateway”.', // 501ebefe
    'node.fix.0': 'O Nginx não consegue alcançar o aplicativo — ele provavelmente falhou. Reinicie o aplicativo e leia o log dele; as últimas linhas antes da falha normalmente indicam o erro exato.', // 9b7fd21d
    'node.symptom.1': 'O aplicativo reinicia sem parar ou para logo depois de iniciar.', // 7ff53cb3
    'node.fix.1': 'Normalmente há um erro de inicialização — uma configuração ausente ou a versão errada do Node. A mensagem exata está no log; corrigir isso pode exigir o desenvolvedor do aplicativo.', // f9df5d1c
    'node.symptom.2': 'O aplicativo está em execução, mas as alterações que você implantou não aparecem.', // 5930ee9a
    'node.fix.2': 'Reinicie o aplicativo do site — o Node mantém o código antigo na memória até ser reiniciado. Seu navegador também pode estar usando páginas em cache, por isso experimente recarregar a página ignorando o cache.', // ea227417
    'node.symptom.3': 'O site funciona por algum tempo, fica mais lento e acaba parando.', // c122b1ae
    'node.fix.3': 'Esse padrão normalmente significa que o aplicativo consome memória aos poucos (um vazamento de memória). Reiniciar resolve por enquanto, mas a correção definitiva precisa vir do desenvolvedor do aplicativo.', // a9a7ac5c
    'pdns.what': 'O PowerDNS é o servidor DNS que responde à pergunta “em que endereço está este domínio?” para os domínios hospedados aqui. Quando você adiciona ou edita registros na página DNS, é o PowerDNS que entrega essas respostas ao restante da internet. Se ele ficar parado por muito tempo, seus domínios hospedados aos poucos deixam de resolver.', // 9f082aac
    'pdns.tips.0': 'Gerencie os registros sempre na página DNS, e não nos arquivos de configuração — o painel mantém o PowerDNS e o banco de dados dele sincronizados para você.', // ccb5a9e9
    'pdns.tips.1': 'As alterações de DNS levam tempo para se propagar pela internet (até o TTL de cada registro). Uma alteração que ainda não está visível normalmente não está com defeito — só é cedo.', // 333c98b8
    'pdns.tips.2': 'Confira na lista de portas abertas a porta 53 em TCP e em UDP; o DNS precisa das duas.', // f1112893
    'pdns.tips.3': 'O PowerDNS e o BIND fazem o mesmo trabalho na mesma porta, por isso apenas um deles pode estar instalado e em execução por vez.', // 26d5e140
    'pdns.tips.4': 'Mantenha-o em execução o tempo todo. Interrupções curtas ficam encobertas pelo cache de outros servidores, mas as longas deixam seus domínios fora do ar.', // 70db9fc2
    'pdns.symptom.0': 'Um domínio hospedado não resolve de lugar nenhum.', // b910486f
    'pdns.fix.0': 'Primeiro, confirme que o serviço está em execução (reinicie-o se necessário). Depois, confira se os registros do domínio existem na página DNS e se o registrador do domínio realmente aponta os servidores de nomes para este servidor.', // 2e18bf01
    'pdns.symptom.1': 'Um registro que você alterou ainda mostra o valor antigo quando consultado de fora.', // 066c74e4
    'pdns.fix.1': 'Normalmente é o cache — espere o TTL do registro. Se nunca for atualizado, procure erros no log abaixo e reinicie o serviço.', // f5d9044d
    'pdns.symptom.2': 'Ele não inicia, e o log diz que o endereço ou a porta já está em uso.', // 3b57f48b
    'pdns.fix.2': 'Outro servidor DNS (normalmente o BIND) está ocupando a porta 53. Só um servidor DNS pode ser executado aqui — pare ou desinstale o outro.', // b2242b00
    'php-fpm.what': 'O PHP-FPM executa o código PHP por trás dos seus sites — o WordPress, a maioria dos programas de loja virtual e de fórum e muitas aplicações sob medida dependem dele. Neste servidor, várias versões do PHP podem ser instaladas lado a lado, e cada site escolhe a versão de que precisa. Se nenhum dos seus sites usa PHP, você pode deixá-lo sem instalar.', // 6514116a
    'php-fpm.tips.0': 'Cada versão do PHP é executada separadamente, por isso reiniciar uma versão só afeta os sites que a usam.', // d13e7e3b
    'php-fpm.tips.1': 'Quando uma aplicação precisar de um PHP mais novo ou mais antigo, instale essa versão aqui e mude o site para ela na página do próprio site — todos os outros sites mantêm a versão atual.', // ee42aed7
    'php-fpm.tips.2': 'Depois de alterar uma configuração do PHP (como o tamanho de envio ou o limite de memória) em um arquivo de configuração, reinicie essa versão do PHP para que a alteração tenha efeito.', // 3a801193
    'php-fpm.tips.3': 'Digite o nome de um site no filtro do log para ver somente os erros de PHP desse site.', // 31c3eef3
    'php-fpm.tips.4': 'Antes de remover uma versão do PHP, confirme que nenhum site ainda está configurado para usá-la — verifique primeiro as configurações dos sites.', // 0ccae725
    'php-fpm.symptom.0': 'Um site PHP mostra “502 Bad Gateway” ou uma página totalmente em branco.', // d3d3e7df
    'php-fpm.fix.0': 'A versão do PHP que esse site usa provavelmente parou. Encontre essa versão nesta página, clique em “Iniciar” ou “Reiniciar” e leia o motivo no log abaixo.', // ed01dc1c
    'php-fpm.symptom.1': 'Os envios de arquivos falham ou arquivos grandes são recusados.', // b1c0cb13
    'php-fpm.fix.1': 'Normalmente é o limite de tamanho de envio do PHP. Abra na lista o arquivo de configuração dessa versão, aumente upload_max_filesize e post_max_size e depois reinicie essa versão.', // 10858a00
    'php-fpm.symptom.2': 'Um site deixou de funcionar logo depois da mudança de versão do PHP.', // 6eee19c1
    'php-fpm.fix.2': 'A aplicação provavelmente não suporta a nova versão. Volte o site para a versão antiga na página dele e consulte na documentação da aplicação quais versões ela suporta.', // f9b28883
    'php-fpm.symptom.3': 'As páginas estão muito lentas, embora o servidor não pareça ocupado.', // 78c25851
    'php-fpm.fix.3': 'Primeiro, reinicie essa versão do PHP. Se continuar lento, o log muitas vezes mostra um aviso “max_children” — aumentar esse limite no arquivo de configuração ajuda, mas, se não tiver certeza, consulte um especialista antes de alterá-lo.', // 0a78eb79
    'phpmyadmin.what': 'O phpMyAdmin é uma página web para trabalhar dentro dos seus bancos de dados MariaDB: ver tabelas, editar linhas, executar consultas e importar ou exportar backups, tudo pelo navegador. Ele não é um serviço em segundo plano — o servidor web e o PHP o entregam —, por isso não há nada para iniciar ou parar aqui. É a maneira cômoda de fazer trabalhos ocasionais no banco de dados sem linha de comando.', // 3b934c5d
    'phpmyadmin.tips.0': 'Entre com um nome de usuário e uma senha de banco de dados (os das páginas de bancos de dados do painel) — não com a sua entrada no painel.', // 2eba57cb
    'phpmyadmin.tips.1': 'A aba “Exportar” é a forma mais fácil de baixar uma cópia de um banco de dados antes de alterações arriscadas. Faça disso um hábito.', // 471a53bc
    'phpmyadmin.tips.2': 'Trate “Drop” e “Delete” com respeito: um banco de dados não tem lixeira. O que foi excluído se perdeu, a menos que você tenha um backup.', // 12a46e1d
    'phpmyadmin.tips.3': 'Se a página não carrega, o problema normalmente está no servidor web ou no PHP, não no próprio phpMyAdmin — verifique esses serviços no painel.', // 4d2618b9
    'phpmyadmin.symptom.0': 'A página mostra um erro ou não carrega.', // 2376f19d
    'phpmyadmin.fix.0': 'O phpMyAdmin não tem um serviço próprio para reiniciar. Verifique no painel se os serviços do servidor web e do PHP estão em execução e reinicie-os; os logs deles mostram a causa real.', // 7656358f
    'phpmyadmin.symptom.1': '“Access denied” (acesso negado) ao entrar.', // a5c7e9a6
    'phpmyadmin.fix.1': 'Confirme que você está usando os dados de acesso do banco de dados, não os do painel. Você pode redefinir a senha do usuário do banco de dados nas páginas de bancos de dados do painel.', // 9fc24e3f
    'phpmyadmin.symptom.2': 'A importação de um arquivo de backup grande falha no meio.', // f08d5195
    'phpmyadmin.fix.2': 'O arquivo é maior do que o limite de envio do PHP. Aumente os limites de tamanho de envio (upload e post) na configuração do PHP, na lista de arquivos de configuração (e depois reinicie o PHP), ou divida a importação em arquivos menores.', // fb257b1a
    'phppgadmin.what': 'O phpPgAdmin é uma página web para trabalhar dentro dos seus bancos de dados PostgreSQL — ver tabelas, executar SQL, importar e exportar dados, tudo pelo navegador. Assim como o phpMyAdmin (o equivalente dele para o MariaDB), não é um serviço em segundo plano: o servidor web e o PHP o entregam, por isso não há nada para iniciar ou parar aqui. É prático para trabalhos ocasionais no PostgreSQL sem linha de comando.', // eb312923
    'phppgadmin.tips.0': 'Entre com um nome de usuário e uma senha do PostgreSQL criados nas páginas de bancos de dados do painel, não com a sua entrada no painel.', // 8a6dcf09
    'phppgadmin.tips.1': 'Exporte uma cópia do banco de dados antes de grandes alterações — um minuto exportando pode evitar um dia muito ruim.', // f698872e
    'phppgadmin.tips.2': 'Excluir tabelas ou linhas é definitivo; bancos de dados não têm como desfazer. Na dúvida, exporte primeiro.', // 68febd76
    'phppgadmin.tips.3': 'Se a página não abrir, verifique no painel os serviços do servidor web, do PHP e do PostgreSQL — quase sempre a causa é um desses três.', // d6b1ff82
    'phppgadmin.symptom.0': 'A página mostra um erro ou não abre.', // 3aadccca
    'phppgadmin.fix.0': 'Não há um serviço do phpPgAdmin para reiniciar. Verifique no painel os serviços do servidor web e do PHP, reinicie-os e leia nos logs deles o erro real.', // 5e0f35ed
    'phppgadmin.symptom.1': 'A entrada é recusada.', // 573c7a1b
    'phppgadmin.fix.1': 'Use os dados de acesso do PostgreSQL das páginas de bancos de dados do painel e confirme que o próprio serviço do PostgreSQL está em execução. As senhas também são redefinidas nessas páginas.', // 55675ada
    'phppgadmin.symptom.2': 'Ela carrega, mas diz que não consegue se conectar ao servidor de banco de dados.', // fbe84f12
    'phppgadmin.fix.2': 'O PostgreSQL provavelmente está parado — encontre-o na lista de serviços do painel, consulte o log dele e inicie-o.', // 956fe432
    'postfix.what': 'O Postfix é o carteiro deste servidor: ele envia e recebe os e-mails dos domínios hospedados aqui. Sempre que um site ou uma caixa de correio deste servidor envia ou recebe uma mensagem, é o Postfix que cuida da entrega. Você precisa dele em execução enquanto algum dos seus domínios usar e-mail.', // b81efdda
    'postfix.tips.0': 'Os botões acima para iniciar, parar e reiniciar podem ser usados com segurança — reiniciar leva segundos, e as mensagens que aguardam na fila não se perdem.', // 8985bdd7
    'postfix.tips.1': 'Depois de editar qualquer arquivo de configuração da lista abaixo, reinicie o Postfix para que a alteração tenha efeito.', // 1e4c4e6f
    'postfix.tips.2': 'Dê uma olhada na lista de portas abertas de vez em quando: a porta 25 deve aparecer; caso contrário, outros servidores não conseguem entregar e-mails a você.', // 2d3c62dc
    'postfix.tips.3': 'O log abaixo registra cada tentativa de entrega — filtre por um endereço de destinatário ou por um domínio para acompanhar o percurso de uma única mensagem.', // e03ce021
    'postfix.tips.4': 'Antes de direcionar o e-mail de um novo domínio para este servidor, adicione os registros MX e SPF dele na página de registros DNS.', // f2f677ee
    'postfix.symptom.0': 'Os e-mails enviados são recusados ou caem na pasta de spam.', // f8b3c4d6
    'postfix.fix.0': 'Verifique os registros SPF, DKIM e DMARC do domínio na página de registros DNS — a falta de registros é a causa mais comum. O log abaixo mostra a mensagem exata de recusa do servidor de destino.', // 80fdaf6c
    'postfix.symptom.1': 'Nenhum e-mail chega.', // 10dfdcc0
    'postfix.fix.1': 'Confirme que o Postfix está em execução e que a porta 25 aparece na lista de portas abertas. Verifique também, na página de registros DNS, se o registro MX do domínio aponta para este servidor. Alguns provedores de hospedagem bloqueiam a porta 25 — nesse caso, você precisa pedir ao seu provedor que a abra.', // 3d44b893
    'postfix.symptom.2': 'O Postfix não inicia depois de uma alteração de configuração.', // 91a561e0
    'postfix.fix.2': 'Abra o log abaixo — a primeira linha de erro normalmente indica o arquivo e a linha com o erro. Desfaça sua última edição no editor de configuração e reinicie. Se a mensagem não for clara, voltar à versão anterior é mais seguro do que tentar adivinhar.', // f0b1ecaf
    'postgresql.what': 'O PostgreSQL é um servidor de banco de dados — ele guarda os dados de que suas aplicações dependem, como contas de usuário, pedidos e conteúdo. Algumas aplicações exigem especificamente o PostgreSQL em vez do MariaDB/MySQL. Você só precisa dele se uma aplicação deste servidor o pedir; por isso, consulte os requisitos dela antes de instalar.', // 75ed6021
    'postgresql.tips.0': 'Um banco de dados contém dados em uso — prefira “Reiniciar” a “Parar” e evite pará-lo enquanto os sites que o usam atendem visitantes.', // 4d660395
    'postgresql.tips.1': 'Crie bancos de dados e usuários nas páginas de bancos de dados do painel, em vez de editar arquivos de configuração manualmente; o painel mantém os sites e os dados de acesso sincronizados.', // 06ceb1e7
    'postgresql.tips.2': 'Na lista de portas abertas, o PostgreSQL normalmente escuta na porta 5432 e, em geral, só para o próprio servidor. Não a abra para a internet, a menos que realmente precise de acesso remoto.', // 856888e5
    'postgresql.tips.3': 'Se você alterar uma opção em um arquivo de configuração, reinicie o PostgreSQL para que ela tenha efeito — e anote o que alterou.', // 849d997e
    'postgresql.tips.4': 'Confirme que você tem um backup recente antes de grandes alterações, como atualizar uma aplicação ou mudar de versão.', // 04106768
    'postgresql.symptom.0': 'As aplicações dizem que não conseguem se conectar ao banco de dados.', // 819be0e2
    'postgresql.fix.0': 'Verifique no início desta página se o PostgreSQL está em execução; se ele parou, clique em “Iniciar” e acompanhe o log. Se estiver em execução, os dados de conexão da aplicação (nome do banco de dados, usuário, senha) podem estar errados — compare-os com os da página de bancos de dados.', // 74f66490
    'postgresql.symptom.1': 'O PostgreSQL não inicia depois de uma alteração de configuração.', // b62a4ae2
    'postgresql.fix.1': 'O log indica a configuração que ele não aceitou. Abra novamente o arquivo de configuração, desfaça a alteração e inicie-o outra vez.', // f5655398
    'postgresql.symptom.2': 'Ele parou por conta própria, e o log menciona problemas de memória ou de disco.', // eaf9f870
    'postgresql.fix.2': 'O servidor pode ter ficado sem memória ou sem espaço em disco. Verifique primeiro o espaço livre em disco; se continuar acontecendo, o servidor provavelmente precisa de mais memória — vale a pena ouvir a opinião de um especialista.', // b514abb2
    'redis.what': 'O Redis é um armazenamento de dados extremamente rápido que fica na memória. Sites e aplicações o usam principalmente como cache: em vez de pedir ao banco de dados a mesma informação repetidas vezes, eles a obtêm do Redis em uma fração do tempo. Instale-o quando uma aplicação que você hospeda o suportar ou exigir — o WordPress com um plugin de Redis é um exemplo típico, depois que o proprietário do servidor autorizar esse site.', // 840df44d
    'redis.tips.0': 'Reiniciar o Redis é seguro: um cache se reconstrói automaticamente, e o único custo são páginas um pouco mais lentas por pouco tempo.', // 70ad0f5f
    'redis.tips.1': 'Os sites deste servidor não podem alcançá-lo: ele não pede senha, por isso todo site poderia ler e alterar os dados de todos os sites. O proprietário do servidor pode abri-lo a um site com uma entrada para a conta desse site no arquivo do proprietário (/etc/celikpanel-reach/allow.nft); todo site autorizado pode ler e alterar o que os outros guardam lá, por isso só autorize sites de um único cliente em quem você confia. Os programas que você executa neste servidor fora dos sites o alcançam como antes, em 127.0.0.1, porta 6379.', // 6e9e3a21
    'redis.tips.2': 'Dê uma olhada na lista de portas abertas: o Redis NÃO deve poder ser alcançado pela internet. Se a porta 6379 aparecer aberta ao público, trate isso como urgente.', // 4431147f
    'redis.tips.3': 'Se a memória do servidor continuar enchendo, defina um limite de memória (a configuração “maxmemory”) no arquivo de configuração e depois reinicie.', // 66d44727
    'redis.symptom.0': 'Um site informa que não consegue se conectar ao Redis.', // 4874e2d6
    'redis.fix.0': 'Isso é esperado: os sites deste servidor não podem alcançar o Redis, porque ele não pede senha e todo site poderia ler e alterar os dados de todos os sites. Um cache dentro do próprio site (em arquivo ou no banco de dados) funciona no lugar dele. Se o site precisar usar o Redis, o proprietário do servidor pode abri-lo somente a esse site no arquivo do proprietário (/etc/celikpanel-reach/allow.nft); todo site autorizado pode ler e alterar o que os outros guardam lá. Os programas que você executa neste servidor fora dos sites ainda o alcançam em 127.0.0.1, porta 6379: no caso deles, verifique se o serviço está em execução e reinicie-o se necessário.', // 656f5e2d
    'redis.symptom.1': 'O uso de memória do servidor não para de subir.', // ac604d6a
    'redis.fix.1': 'O Redis cresce livremente até que se determine o contrário. Abra o arquivo de configuração na lista, defina um limite razoável em “maxmemory” e reinicie.', // 1e14219b
    'redis.symptom.2': 'O log mostra um aviso sobre “memory overcommit”.', // 6da3ddf1
    'redis.fix.2': 'Esse aviso é comum em servidores novos e inofensivo para uso como cache. Ele pode ser silenciado com uma configuração do sistema — um pequeno trabalho para um especialista, mas nada está com defeito.', // b6b2b7d5
    'roundcube.what': 'O Roundcube é o aplicativo de webmail em /webmail/ — uma caixa de entrada no navegador, sem nada para configurar do lado do usuário. Ele lê as caixas de correio pelo Dovecot e envia pelo Postfix, por isso os dois precisam estar em execução, assim como o servidor web e o PHP. Ofereça-o para que as pessoas possam ver os e-mails em qualquer dispositivo sem configurar um aplicativo de e-mail.', // ddf575e6
    'roundcube.tips.0': 'O Roundcube não é um serviço próprio em segundo plano, por isso não há botões para iniciá-lo ou pará-lo — ele é executado dentro do servidor web e do PHP.', // dbf41db8
    'roundcube.tips.1': 'Se /webmail/ apresentar problemas, reinicie o servidor web e o PHP nas páginas deles, em vez de procurar um processo do Roundcube.', // ec008e75
    'roundcube.tips.2': 'Uma entrada de teste em /webmail/ é a verificação mais rápida de toda a configuração de e-mail — ela testa o Dovecot e o servidor web de uma só vez.', // a74d457b
    'roundcube.tips.3': 'As configurações dele ficam nos arquivos de configuração listados abaixo; os dados de conexão ao banco de dados que estão ali raramente precisam ser alterados.', // 8d14550a
    'roundcube.tips.4': 'Entregue /webmail/ sempre por HTTPS — os usuários digitam as senhas de e-mail nessa página.', // 53b4dda6
    'roundcube.symptom.0': '/webmail/ mostra uma página em branco ou um erro.', // a03adc74
    'roundcube.fix.0': 'Reinicie o servidor web e o PHP nas páginas deles e depois consulte o log do servidor web. Uma página em branco é quase sempre um problema do lado do PHP, não do próprio Roundcube.', // 8a79d2a2
    'roundcube.symptom.1': 'A entrada no webmail falha, mas a mesma senha funciona em um aplicativo de e-mail.', // e52a385a
    'roundcube.fix.1': 'O Roundcube entra pelo Dovecot deste mesmo servidor. Verifique se o Dovecot está em execução — o log dele mostra a tentativa que falhou e o motivo.', // 2cb149ef
    'roundcube.symptom.2': 'É possível ler e-mails no webmail, mas não enviar.', // 1c91d6b9
    'roundcube.fix.2': 'O envio passa pelo Postfix. Verifique se o Postfix está em execução e leia o log dele logo depois de uma tentativa de envio — o motivo da recusa aparece ali.', // 2ceaec4c
    'roundcube.symptom.3': '/webmail/ responde “não encontrado” (404).', // a7e473f3
    'roundcube.fix.3': 'O servidor web ainda não foi ligado ao caminho do webmail. Reinstalar o Roundcube pelo painel recria essa ligação; se o problema persistir, é um caso para um especialista.', // b58fb4c1
    'rspamd.what': 'O Rspamd é o filtro de spam que trabalha lado a lado com o Postfix. Ele dá uma pontuação a cada mensagem recebida: o lixo evidente é recusado logo na entrada, e os e-mails duvidosos são marcados para que caiam na pasta de spam. Com ele em execução, suas caixas de correio continuam utilizáveis — sem um filtro de spam, elas se enchem de lixo rapidamente.', // a389c252
    'rspamd.tips.0': 'O Rspamd e o SpamAssassin fazem o mesmo trabalho — instale e execute apenas um deles por vez.', // 22697483
    'rspamd.tips.1': 'Nos primeiros dias, acompanhe o log abaixo: cada linha mostra a pontuação que uma mensagem recebeu e os motivos dela.', // 2bdd0482
    'rspamd.tips.2': 'Se um remetente legítimo continuar sendo bloqueado, adicione-o à lista de permitidos nos arquivos de configuração abaixo e depois reinicie.', // b0c3fbd5
    'rspamd.tips.3': 'Se o Rspamd apresentar problemas, prefira reiniciar ou corrigir a configuração a desinstalar — operar o e-mail sem filtro de spam logo se torna desagradável.', // d9c0dd51
    'rspamd.tips.4': 'O Rspamd só examina os e-mails recebidos; ele não atrasa nem altera o que você envia.', // 8b42503d
    'rspamd.symptom.0': 'E-mails legítimos são recusados ou vão para a pasta de spam.', // 3bfecf41
    'rspamd.fix.0': 'Filtre o log pelo endereço do remetente para ver a pontuação e os motivos. Se o motivo for a falta de registros SPF/DKIM, peça ao remetente que os corrija do lado dele; caso contrário, adicione o remetente à lista de permitidos no editor de configuração e reinicie.', // 7587cd85
    'rspamd.symptom.1': 'O spam ainda passa.', // c7a84335
    'rspamd.fix.1': 'Um filtro novo sempre deixa passar algum spam — ele melhora à medida que aprende. Confirme que o Rspamd está realmente em execução: se os e-mails chegam, mas o log não mostra atividade, reinicie o Rspamd e o Postfix para que se reconectem.', // 4931e5a6
    'rspamd.symptom.2': 'O fluxo de e-mails ficou lento ou parou depois que o Rspamd falhou.', // 404dc8f0
    'rspamd.fix.2': 'O Postfix espera a decisão do filtro, por isso um filtro travado atrasa tudo. Reinicie o Rspamd com o botão acima; se ele não iniciar, o primeiro erro no log explica o motivo. Como último recurso, um especialista pode desligar temporariamente o filtro na configuração do Postfix.', // 45b6b0c8
    'postfwd.what': 'O postfwd é um filtro de regras para o Postfix. O CelikPanel o usa para os limites de e-mails enviados: ele conta para quantos destinatários cada caixa de correio, domínio e conta de hospedagem envia por hora e retém as caixas de correio paradas por segurança. O Postfix só o consulta nas portas de envio (587 e 465); se o postfwd parar, os e-mails continuam fluindo sem limites.', // d6d54ed4
    'postfwd.tips.0': 'Os limites em si são definidos em “Limites dos e-mails enviados”, nas configurações do servidor de e-mail.', // 30ffb99b
    'postfwd.tips.1': 'Os contadores são mantidos quando as regras mudam; reiniciar o postfwd recomeça a hora do zero.', // 59ecb092
    'postfwd.tips.2': 'Se você alterar o arquivo de regras manualmente, o CelikPanel o mantém e deixa de gravar os limites; o painel informa isso.', // 6a5962f0
    'postfwd.symptom.0': 'O painel diz que os limites não estão em vigor.', // d929c355
    'postfwd.fix.0': 'A frase de estado nas configurações do servidor de e-mail indica a causa e o próximo passo. Se o postfwd não estiver em execução, reinicie-o aqui; o log abaixo mostra o primeiro erro.', // a0550698
    'postfwd.symptom.1': 'Uma caixa de correio não consegue enviar.', // 59cb3697
    'postfwd.fix.1': 'Se ela foi parada por segurança, altere a senha dela; o envio é reaberto em até um minuto. Se ela atingiu o limite por hora, o programa de e-mail envia novamente quando a hora terminar.', // d37881a7
    'git.what': 'O Git é um cliente de controle de versão. O CelikPanel o usa para a implantação de sites com Git: ele obtém o código de um repositório HTTPS ou SSH e o coloca na pasta do site. Não tem um serviço próprio; é executado somente durante uma implantação, dentro da sandbox do site.', // 492113a7
    'git.tips.0': 'As configurações de implantação ficam na aba “Git” do site; a chave de implantação de um repositório SSH é criada ali.', // 108083a9
    'git.tips.1': 'Se você o remover, os sites continuam funcionando; só não é possível fazer novas implantações com Git.', // e311146d
    'git.symptom.0': 'Uma implantação diz que o git não está instalado.', // 42cb7127
    'git.fix.0': 'Instale o Git aqui e depois inicie a implantação novamente.', // a27612cd
    'spamassassin.what': 'O SpamAssassin é um filtro de spam consagrado que pode ocupar o mesmo lugar que o Rspamd: ele pontua os e-mails que chegam pelo Postfix e mantém o lixo fora das caixas de correio. Escolha-o se preferir o conjunto de regras dele ou já o conhecer bem; caso contrário, o Rspamd, mais moderno, é a escolha habitual. Só um filtro de spam deve estar ativo por vez.', // 4dd2b55a
    'spamassassin.tips.0': 'Execute o SpamAssassin ou o Rspamd, nunca os dois — escolha um e pare ou desinstale o outro.', // b775f49c
    'spamassassin.tips.1': 'Ele aprende com a experiência; dê a ele alguns dias de e-mails reais antes de avaliar a precisão.', // 7d35ca4a
    'spamassassin.tips.2': 'A pontuação de cada mensagem aparece no log abaixo — filtre pelo remetente para ver por que algo foi marcado.', // 724855ec
    'spamassassin.tips.3': 'As listas de permitidos e de bloqueados ficam nos arquivos de configuração abaixo; reinicie depois de editar para que as novas regras se apliquem.', // 8740242e
    'spamassassin.tips.4': 'As regras dele são renovadas todos os dias: o painel ativa a renovação diária do pacote quando conecta o SpamAssassin ao servidor de e-mail pela primeira vez (o pacote do Ubuntu 22.04 não tem essa renovação).', // c4f628cf
    'spamassassin.tips.5': 'Ele usa bem mais memória do que o Rspamd — vale lembrar disso em um servidor pequeno.', // 7e2b29cb
    'spamassassin.symptom.0': 'E-mails legítimos estão sendo marcados como spam.', // 16153250
    'spamassassin.fix.0': 'Encontre a mensagem no log para ver quais regras foram acionadas. Adicione o remetente à lista de permitidos no editor de configuração e reinicie. Se isso acontece com muitos remetentes, afrouxar um pouco o limite de pontuação ajuda.', // f66128c8
    'spamassassin.symptom.1': 'Os e-mails recebidos estão atrasados.', // 9e6072d7
    'spamassassin.fix.1': 'A pontuação pode demorar um pouco em servidores ocupados ou pequenos. Se os atrasos chegarem a minutos, procure no log avisos de tempo esgotado e reinicie o serviço; se continuar acontecendo, considere mudar para o Rspamd, que é mais leve.', // 12f0e6bd
    'spamassassin.symptom.2': 'O serviço não inicia.', // 833f5ba2
    'spamassassin.fix.2': 'As primeiras linhas de erro no log normalmente apontam uma regra ou um arquivo de configuração com defeito — desfaça sua última edição e reinicie. Se você não editou nada, o servidor pode estar com pouca memória; mudar para o Rspamd, que é mais leve, é a solução mais prática.', // 28d13f60
    'valkey.what': 'O Valkey é um servidor de cache: ele mantém os dados mais usados na memória, o que é muito mais rápido do que lê-los do disco. Aplicações como WordPress ou Laravel ficam visivelmente mais rápidas ao guardar aqui sessões e resultados de consultas, depois que o proprietário do servidor autorizar esse site. É a versão do Redis mantida pela comunidade e faz o mesmo trabalho; por isso, o painel dá aos dois um único lugar — só um deles pode estar instalado por vez.', // 77e416b7
    'valkey.tips.0': 'Os sites deste servidor não podem alcançá-lo: ele não pede senha, por isso todo site poderia ler e alterar os dados de todos os sites. O proprietário do servidor pode abri-lo a um site com uma entrada para a conta desse site no arquivo do proprietário (/etc/celikpanel-reach/allow.nft); todo site autorizado pode ler e alterar o que os outros guardam lá, por isso só autorize sites de um único cliente em quem você confia. Os programas que você executa neste servidor fora dos sites o alcançam como antes, em 127.0.0.1:6379.', // fd450b0f
    'valkey.tips.1': 'Se o Redis já estiver instalado, a linha do Valkey informará que há conflito com ele. Mudar significa remover primeiro o Redis: é uma troca, não um acréscimo.', // 917646d7
    'valkey.tips.2': 'Ele só pode ser alcançado a partir deste servidor, por isso é correto que nenhuma porta dele apareça na lista de portas abertas. Expor à internet um cache sem autenticação é o caminho mais curto para que ele seja encontrado e esvaziado.', // e258faa9
    'valkey.tips.3': 'Os dados em cache não são permanentes: reiniciar pode esvaziá-lo. Isso não é perda de dados — a aplicação reconstrói aquilo de que precisa.', // 1a031750
    'valkey.tips.4': 'Quando algo parecer errado, o log desta página é o primeiro lugar a consultar; as últimas linhas normalmente indicam o problema.', // a51208b7
    'valkey.symptom.0': 'Eu o instalei, mas o site não ficou mais rápido.', // 401301f0
    'valkey.fix.0': 'Isso é esperado: os sites deste servidor não podem alcançá-lo, por isso ele não consegue acelerá-los; um cache dentro do próprio site (em arquivo ou no banco de dados) consegue.', // 09ed66e7
    'valkey.symptom.1': 'O serviço não funciona ou para logo depois de iniciar.', // 68498373
    'valkey.fix.1': 'Normalmente outro programa já ocupa a porta 6379 — na maioria das vezes, o Redis. Verifique na página Componentes se o Redis está instalado; se o log abaixo diz “address already in use”, esse é o motivo.', // 26df9c02
    'valkey.symptom.2': 'A aplicação informa que não consegue se conectar.', // b0d9f8bc
    'valkey.fix.2': 'Um site deste servidor não pode alcançá-lo: ele não pede senha, por isso todo site poderia ler e alterar os dados de todos os sites. Se um site precisar usá-lo, o proprietário do servidor pode abri-lo somente a esse site no arquivo do proprietário (/etc/celikpanel-reach/allow.nft); todo site autorizado pode ler e alterar o que os outros guardam lá. No caso de um programa que você executa fora dos sites, confirme que o serviço está em execução e reinicie-o; o endereço deve ser 127.0.0.1:6379, e, se o programa apontar para outra máquina, ele não tem acesso a ela.', // aecb572c
    'valkey.symptom.3': 'O uso de memória não para de subir.', // 5e6fa186
    'valkey.fix.3': 'Um cache cresce até receber um limite. Defina um valor máximo de memória no arquivo de configuração e reinicie o serviço; se não tiver certeza, consulte um especialista.', // 29c9e0be
    'vsftpd.what': 'O vsftpd é um servidor FTP: ele permite enviar e baixar arquivos daqui com um programa de FTP como o FileZilla. É a forma clássica de dar aos donos dos sites acesso aos arquivos deles. Lembre-se de que o FTP simples envia as senhas sem criptografia; por isso, só o mantenha em execução se seus usuários realmente precisarem de FTP — hoje muita gente prefere o SFTP.', // 8db73f33
    'vsftpd.tips.0': 'Confira na lista de portas abertas a porta 21 para confirmar que o FTP pode ser alcançado.', // 4e8217fa
    'vsftpd.tips.1': 'O FTP também precisa de um intervalo de portas “passivas” adicionais para as transferências de arquivos — se elas não estiverem abertas no firewall do seu provedor, a entrada funciona, mas as transferências travam.', // 32300cac
    'vsftpd.tips.2': 'Depois de editar um arquivo de configuração da lista, reinicie o serviço para aplicar a alteração.', // be8a5f32
    'vsftpd.tips.3': 'Se ninguém usa FTP de fato, pare-o ou desinstale-o — cada serviço de que você não precisa é uma porta a menos para vigiar.', // 68be3fe6
    'vsftpd.symptom.0': 'Os clientes entram normalmente, mas a lista de arquivos nunca aparece ou as transferências travam.', // aa35f52c
    'vsftpd.fix.0': 'Este é o problema clássico do modo passivo: o intervalo de portas passivas da configuração também precisa estar aberto no firewall do servidor ou no painel do seu provedor. Se portas e firewalls não são a sua área, vale a pena deixar isso com um especialista.', // 2fd91f7c
    'vsftpd.symptom.1': 'A entrada é recusada mesmo com a senha correta.', // 42e5aaa0
    'vsftpd.fix.1': 'Consulte o log abaixo logo depois de uma tentativa que falhou — ele normalmente informa o motivo; muitas vezes, a pasta inicial desse usuário não existe ou está mal configurada.', // 4a960131
    'vsftpd.symptom.2': 'O programa de FTP avisa que a conexão não é segura.', // 49eefaff
    'vsftpd.fix.2': 'Ele tem razão: o FTP simples não é criptografado. Recomende aos usuários que mudem para o SFTP ou peça a um especialista que ative o FTPS (FTP criptografado) na configuração.', // f1dee874
    'wireguard.what': 'O WireGuard é um servidor VPN rápido e moderno. Ele permite que você e seus dispositivos se conectem a este servidor de qualquer lugar por um túnel criptografado, como se você estivesse ao lado dele. O painel o configurou durante a instalação, e você gerencia quem pode se conectar na página VPN.', // 7d93db4d
    'wireguard.tips.0': 'Crie na página VPN um dispositivo separado para cada pessoa ou aparelho — assim, você pode remover um depois sem afetar os outros.', // f7d7ccac
    'wireguard.tips.1': 'Em celulares, a configuração mais rápida é ler o código QR com o aplicativo oficial do WireGuard; em computadores, baixe o arquivo de configuração e importe-o.', // 52945e47
    'wireguard.tips.2': 'Se um dispositivo deixar de se conectar, a solução mais rápida muitas vezes é excluí-lo na página VPN e criar um novo — leva segundos e gera chaves totalmente novas.', // b41d490b
    'wireguard.tips.3': 'O WireGuard usa UDP; por isso, procure a porta UDP dele na lista de portas abertas ao verificar se pode ser alcançado.', // 57a61fbc
    'wireguard.tips.4': 'Um log silencioso é normal aqui — o WireGuard não grava quase nada, mesmo quando tudo funciona perfeitamente.', // 6b3d569f
    'wireguard.symptom.0': 'Um cliente diz que está conectado, mas nenhum tráfego passa.', // 0d0b2941
    'wireguard.fix.0': 'O WireGuard pode mostrar “conectado” mesmo quando o outro lado não responde. Reinicie o serviço com o botão acima e verifique se a porta UDP mostrada na lista de portas abertas não está bloqueada pelo firewall do seu provedor de hospedagem.', // 0ebdd39d
    'wireguard.symptom.1': 'Um dispositivo que funcionava de repente não consegue se conectar.', // bb8f5a14
    'wireguard.fix.1': 'Exclua esse dispositivo na página VPN e crie um novo; depois, carregue nele o novo arquivo de configuração ou o código QR.', // 6bb240d9
    'wireguard.symptom.2': 'Ninguém consegue se conectar.', // 7198740e
    'wireguard.fix.2': 'Reinicie o serviço e procure erros no log abaixo. Se ainda falhar, a porta UDP pode estar bloqueada fora do servidor — normalmente é uma configuração do firewall do provedor de hospedagem, e o suporte dele (ou um especialista) pode confirmar.', // adc6e3bc
    'generic.runtime.what': 'Este é um ambiente de execução: o programa que executa aplicações escritas em uma determinada linguagem — PHP, Node.js, Python e outras —, instalado em uma versão específica. Os sites e as aplicações deste servidor dependem dele para executar o código. Várias versões podem conviver lado a lado, para que cada aplicação permaneça na versão para a qual foi feita.', // b09c0b15
    'generic.runtime.tips.0': 'Antes de desinstalar uma versão, confirme que nenhum site ou aplicação ainda a usa — uma aplicação cujo ambiente de execução desaparece simplesmente deixa de funcionar.', // f12a6333
    'generic.runtime.tips.1': 'Vai mudar de versão? Instale a nova versão ao lado, passe as aplicações uma a uma e só remova a versão antiga quando estiver confirmado que tudo funciona.', // 132828ab
    'generic.runtime.tips.2': 'Se o ambiente de execução tiver um serviço em segundo plano (como o FPM do PHP), reinicie-o depois de alterações de configuração para que elas se apliquem.', // 22cb4fbe
    'generic.runtime.tips.3': 'Quando uma aplicação apresentar problemas logo depois de uma troca de versão, voltar à anterior é uma ótima medida enquanto você investiga.', // 0eaff124
    'generic.runtime.symptom.0': 'Os sites deixaram de funcionar logo depois de uma atualização ou troca de versão.', // b3f2759d
    'generic.runtime.fix.0': 'Volte esses sites para a versão anterior — isso restabelece o serviço imediatamente. Depois, verifique quais versões a aplicação suporta oficialmente antes de tentar novamente.', // 22284702
    'generic.runtime.symptom.1': 'Uma aplicação reclama que falta um módulo ou uma extensão.', // 500a7b6b
    'generic.runtime.fix.1': 'As extensões pertencem a uma versão específica, por isso precisam ser instaladas para a versão exata que a aplicação usa. Se o painel não oferece essa extensão, é um trabalho para um especialista.', // ba3b5885
    'generic.runtime.symptom.2': 'Algo deixou de funcionar depois que uma versão foi removida.', // cb4585b0
    'generic.runtime.fix.2': 'Reinstale essa versão pelo painel — as aplicações que apontam para ela voltarão a funcionar. Depois, passe-as devidamente para outra versão antes de removê-la de novo.', // 8427e13d
    'generic.service.what': 'Este é um serviço em segundo plano: um programa que inicia com o servidor e continua em execução por conta própria (gerenciado pelo sistema como uma unidade, por meio do systemd). O painel não tem uma página dedicada a ele, mas aqui você ainda pode fazer o essencial — iniciá-lo, pará-lo, reiniciá-lo, ler o log e abrir os arquivos de configuração.', // 8db5b6ff
    'generic.service.tips.0': 'O log abaixo é seu melhor amigo: quase todos os problemas de um serviço estão escritos ali, normalmente nas últimas linhas.', // fb89e8fa
    'generic.service.tips.1': 'Reiniciar é um primeiro socorro seguro para a maioria dos serviços — mas pense um instante no que pode depender deste antes de pará-lo por muito tempo.', // b6b490ce
    'generic.service.tips.2': 'Não pare um serviço só porque não reconhece o nome dele. Muitos serviços de nome pouco chamativo mantêm o servidor funcionando discretamente — pesquise primeiro o que ele é.', // ac634b84
    'generic.service.tips.3': 'Se for um serviço de rede, a lista de portas abertas mostra se ele está realmente escutando onde você espera.', // aaf8cae7
    'generic.service.tips.4': 'Depois de editar um dos arquivos de configuração dele, reinicie o serviço — a maioria dos programas só lê as configurações ao iniciar.', // 78be4aeb
    'generic.service.symptom.0': 'O serviço aparece com falha.', // 664afbc8
    'generic.service.fix.0': 'Leia as últimas linhas do log abaixo — o motivo está quase sempre escrito ali. Corrija isso (muitas vezes desfazendo uma alteração recente de configuração) e reinicie. Se a mensagem não fizer sentido para você, copie-a e consulte um especialista; é exatamente o que ele vai querer ver.', // 0055ad11
    'generic.service.symptom.1': 'Ele para e inicia repetidamente.', // ac88c9b8
    'generic.service.fix.1': 'É um ciclo de falhas, e o log mostrará o mesmo erro repetido. Uma edição recente de configuração é a suspeita habitual — desfaça-a e reinicie.', // a898e538
    'generic.service.symptom.2': 'Ele aparece em execução, mas o que ele deveria fazer não acontece.', // f32e41f7
    'generic.service.fix.2': 'Reinicie-o e acompanhe o log enquanto tenta novamente. No caso de serviços de rede, confirme também que a porta dele aparece na lista de portas abertas.', // c5b87e2e
    'generic.tool.what': 'Esta é uma ferramenta auxiliar: um programa executado somente quando algo o chama, sem processo próprio em segundo plano. Isso significa que não há nada para iniciar ou parar nem um estado ao vivo — e isso é normal, não um problema. O painel pode instalá-la, atualizá-la ou removê-la, e outros programas deste servidor podem depender dela discretamente.', // dc1c1a2c
    'generic.tool.tips.0': 'Não procure aqui uma luz verde de “em execução” — ferramentas como esta não têm esse estado, e está tudo certo.', // 31d993d3
    'generic.tool.tips.1': 'Pense duas vezes antes de desinstalar: componentes de backup, de e-mail ou web podem chamar esta ferramenta sem que você perceba. Na dúvida, deixe-a — uma ferramenta parada não custa quase nada.', // 3519f198
    'generic.tool.tips.2': 'Ela não grava um log próprio. Se um serviço que a usa apresentar problemas, leia o log desse serviço.', // 507748cb
    'generic.tool.symptom.0': 'Não há botão para iniciá-la nem estado dela.', // 9575f3a5
    'generic.tool.fix.0': 'Isso é esperado. Não é um serviço em segundo plano — ela só é executada quando chamada, por isso não há nada para iniciar ou monitorar.', // 0859b54e
    'generic.tool.symptom.1': 'Outro serviço reclama que esta ferramenta não existe.', // 09dc6504
    'generic.tool.fix.1': 'Reinstale a ferramenta pelo painel e depois reinicie o serviço que reclamou.', // 0e315d83
    'generic.tool.symptom.2': 'Você suspeita que ela está desatualizada.', // e1214360
    'generic.tool.fix.2': 'Reinstale-a pelo painel — isso obtém a versão atual empacotada para este sistema.', // d81980e5
};
