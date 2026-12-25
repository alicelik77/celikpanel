---
id: without-panel
title: Gerenciar o servidor sem o CelikPanel
roles: [admin]
topics: []
keywords: [independência, nativo, systemd, nginx, postfix, bind, powerdns, clamav, vírus, clamd, cron, certbot, licença, fora, backup de e-mail, doveadm import, restic, unlock]
---

O CelikPanel opera o servidor para você; ele não é dono dos seus serviços. Eles são os serviços comuns do sistema operacional, com os arquivos de configuração habituais, e você pode cuidar deles com as ferramentas padrão.

## O que continua funcionando {#keeps-running}

Quando o painel está parado, inacessível ou aguardando a licença, continuam funcionando:

- os sites (nginx, PHP-FPM) e as aplicações Node.js;
- o e-mail (Postfix, Dovecot) e o webmail;
- o DNS (BIND ou PowerDNS), inclusive a cópia para um servidor DNS secundário;
- os bancos de dados (MariaDB, PostgreSQL);
- as tarefas agendadas, que são crontabs comuns do usuário de sistema de cada site;
- a renovação dos certificados dos sites, pelo temporizador do certbot do próprio sistema.

## O que ainda precisa do painel {#needs-panel}

- a renovação dos certificados do próprio painel e do servidor de e-mail, e dos certificados de sites de versões mais antigas até que sejam emitidos novamente;
- a restauração da política do firewall na inicialização;
- os backups agendados dos sites, as cópias noturnas dos e-mails e o envio de ambos para um local remoto.

Ainda não há suporte para remover o CelikPanel de um servidor. Não exclua os arquivos dele manualmente.

## Alterações que você mesmo faz {#own-changes}

O CelikPanel percebe as suas próprias edições e não as sobrescreve silenciosamente:

- O arquivo de configuração de um site mostra **Editado fora do CelikPanel** na página **Arquivo de configuração** dele: escolha **Usar o do CelikPanel**, **Manter o meu** ou **Mesclar manualmente**.
- O arquivo de um componente que mudou depois que a página o leu não é sobrescrito; recarregue-o e decida.
- O DNS alterado no servidor é mantido (consulte [DNS e servidores associados](guide:dns-servers#outside)).
- As configurações de busca do servidor de e-mail, `/etc/dovecot/conf.d/95-celikpanel-search.conf`, são mantidas depois que você as edita; **Buscar dentro das mensagens** informa isso e não altera nada. Tire o arquivo desse lugar para que o painel o grave novamente.

A verificação de vírus nos e-mails também continua sem o painel: os serviços `celikpanel-virus-scan@smtp` e `celikpanel-virus-scan@local` consultam o ClamAV sobre cada mensagem. Para desativá-la de vez, execute o comando abaixo; os e-mails continuam sendo entregues, sem verificação. O painel a mantém desativada, também quando é iniciado novamente ou atualizado, e informa isso na página do servidor de e-mail; **Conectar**, nessa página, a ativa novamente.

```
sudo systemctl disable --now celikpanel-virus-scan@smtp celikpanel-virus-scan@local
```

Enquanto os e-mails são verificados, somente o root e o grupo `clamav` têm acesso ao ClamAV. O programa de um site recebe o acesso dele na própria página: marque **Este programa pode pedir a verificação de vírus dos arquivos enviados** (consulte [Verificação de vírus nos arquivos enviados](guide:domains-websites#program-scan)). Não adicione a conta de um site ao grupo `clamav`: quem está nele pode parar o antivírus ou fazê-lo ler outros arquivos.

Esse acesso é um serviço próprio, `celikpanel-virus-door`, e funciona sem o painel. Ele só deixa passar a verificação de um arquivo enviado, e só para as contas listadas em `/etc/celikpanel-virus-door/list/accounts`, um nome por linha; uma alteração ali vale imediatamente. Somente o root pode ler essa lista, e o próprio sistema recusa todas as outras contas. Um programa executado fora do painel recebe o mesmo acesso: adicione o nome da conta dele em uma linha própria e faça o programa consultar `/run/celikpanel-virus-door/scan.sock`. O painel altera somente as linhas que terminam com o nome dele e remove o serviço quando o último nome sai da lista. Para ver como ele está, desativá-lo de vez e ativá-lo novamente:

```
sudo systemctl status celikpanel-virus-door.path celikpanel-virus-door.service
sudo systemctl disable --now celikpanel-virus-door.path celikpanel-virus-door.service
sudo systemctl enable --now celikpanel-virus-door.path
```

O painel o mantém desativado quando foi você que o desativou e informa isso na página do programa.

A busca dentro das mensagens é o índice do próprio servidor de e-mail e funciona sem o painel. Enquanto ela está ativada, para indexar uma caixa de correio ou excluir o índice dela manualmente:

```
sudo doveadm index -u info@example.com '*'
sudo doveadm -o mail_plugins/fts=yes -o mail_plugins/fts_flatcurve=yes fts flatcurve remove -u info@example.com '*'
```

Para desativá-la manualmente, defina os dois plugins como `no`, no arquivo do painel `/etc/dovecot/conf.d/95-celikpanel-search.conf` (o painel então mantém o arquivo editado por você e informa isso) ou em `/etc/dovecot/local.conf`, verifique as configurações e recarregue:

```
mail_plugins {
  fts = no
  fts_flatcurve = no
}
```

```
sudo doveconf -n > /dev/null && sudo systemctl reload dovecot
```

Antes de remover o pacote do índice (`dovecot-flatcurve`), tire do lugar tanto o `95-celikpanel-search.conf` do painel quanto o `/etc/dovecot/conf.d/90-fts-flatcurve.conf` do próprio pacote, que ativa o índice por si só. O arquivo 90 permanece no disco mesmo depois da remoção completa do pacote, porque está registrado em outro pacote do servidor de e-mail (dovecot-ldap); se ele permanecer, o servidor de e-mail indicará um módulo que não existe mais e não será iniciado. Depois, verifique e recarregue:

```
sudo mv /etc/dovecot/conf.d/95-celikpanel-search.conf /etc/dovecot/conf.d/90-fts-flatcurve.conf /root/
sudo apt-get remove dovecot-flatcurve
sudo doveconf -n > /dev/null && sudo systemctl reload dovecot
```

O próprio painel é executado como dois serviços; reiniciá-los não para os serviços hospedados:

```
sudo systemctl status celikpanel-panel celikpanel-agent
```

## As cópias noturnas do e-mail {#mail-copies}

As cópias são pastas comuns ao lado dos e-mails e podem ser lidas sem o painel: `/var/mail/vhosts/.celikpanel-mail-nights/d<domain>/m<mailbox>/<copy>/`. Em cada cópia, `mail` é a caixa de correio como o servidor de e-mail a guarda, `account.json` indica o endereço e as configurações dela, `night.json` informa quando a cópia foi feita, e `webmail` contém os contatos e as configurações do webmail. Somente o root pode abri-las. Para encontrar as cópias de uma caixa de correio:

```
sudo -i
cd /var/mail/vhosts
sudo grep -rl --include=account.json '"info@example.com"' .celikpanel-mail-nights
```

Um número maior no nome de uma cópia indica uma cópia mais nova. Para trazer as mensagens dela de volta à caixa de correio, em pastas dentro de **Restored**, trabalhe em uma segunda cópia, porque o servidor de e-mail grava no que lê; ela precisa de tanto espaço livre quanto as mensagens ocupam:

```
sudo cp -a .celikpanel-mail-nights/d12/m34/000021-20261222T023011Z-night/mail back
sudo chown -R vmail:vmail back
sudo doveadm import -u info@example.com maildir:/var/mail/vhosts/back Restored all
sudo rm -r back
```

`all` traz de volta todas as mensagens; `mailbox Sent` no lugar dele traz de volta uma só pasta. Sem o painel, nenhuma cópia nova é feita e nenhuma é excluída. Uma pasta `.celikpanel-mail-back` ao lado das cópias só fica ali quando uma recuperação de e-mails no painel foi interrompida; ela contém segundos nomes de mensagens e pode ser excluída.

Quando os dados do painel voltaram a um estado anterior, uma nova caixa de correio pode receber um número que outra caixa de correio tinha. O painel então não copia nada para ela e indica a pasta das cópias da outra caixa de correio. Mova essa pasta para outro lugar, e as cópias da nova caixa de correio começam por si sós:

```
sudo mv /var/mail/vhosts/.celikpanel-mail-nights/d12/m34 /var/mail/vhosts/.celikpanel-mail-nights/kept-m34
```

## As cópias remotas do e-mail {#mail-remote-copies}

As cópias em um [local remoto](guide:mail-backups#mail-remote) são repositórios comuns do programa `restic`, um para cada caixa de correio. Elas podem ser abertas em qualquer computador com `restic` 0.14 ou posterior (`sudo apt install restic`), o acesso ao local e a frase secreta dele. Este servidor não é necessário.

O repositório de uma caixa de correio é a pasta `SERVER/mail-NUMBER/DOMAIN-dNUMBER/box-NAME-mNUMBER`, dentro da pasta que você informou para o local. Procure-a na página web do provedor ou com `sftp`; um nome que termina em `-2` é o segundo repositório da mesma caixa de correio. Em um servidor SFTP:

```
P='sftp:backup@storage.example.com:/backups/panel.example.com/mail-0a1b2c3d/example.com-d12/box-info-m34'
```

Quando o servidor usa outra porta, escreva `sftp://backup@storage.example.com:2222//backups/…` no lugar, com duas barras antes da pasta. Em um armazenamento compatível com S3, com o endereço, o bucket e a pasta do local:

```
read -r -p 'Access key ID: ' AWS_ACCESS_KEY_ID
read -r -s -p 'Secret: ' AWS_SECRET_ACCESS_KEY
export AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY
P='s3:https://s3.example.com/BUCKET/panel.example.com/mail-0a1b2c3d/example.com-d12/box-info-m34'
```

Depois, liste as cópias e traga de volta a mais nova. `restic` pede a frase secreta:

```
restic -r "$P" snapshots
restic -r "$P" restore latest --target mail-back
```

Para uma cópia mais antiga, use o ID dela na lista no lugar de `latest`. Em `mail-back`, você encontra o mesmo que há em uma cópia noturna: `mail` é a caixa de correio como o servidor de e-mail a guarda, um arquivo para cada mensagem, que também abre como texto simples. Para colocar as mensagens em uma caixa de correio de um servidor, em pastas dentro de **Restored**:

```
sudo mv mail-back/mail /var/mail/vhosts/back
sudo chown -R vmail:vmail /var/mail/vhosts/back
sudo doveadm import -u info@example.com maildir:/var/mail/vhosts/back Restored all
sudo rm -r /var/mail/vhosts/back
```

Quando o `restic` foi interrompido, o bloqueio dele pode permanecer, e o painel informa que outro programa bloqueou as cópias. O painel remove somente os próprios bloqueios. Quando ninguém estiver trabalhando com as cópias, remova o outro. O `restic` remove um bloqueio cuja execução terminou no mesmo computador e qualquer bloqueio com mais de meia hora:

```
restic -r "$P" unlock
```

Quando alguém deu outra frase secreta às cópias, o painel não consegue abri-las. Quem a conhece dá a elas novamente a frase secreta do local; `restic` pede a atual e depois, duas vezes, a nova:

```
restic -r "$P" key passwd
```
