---
id: backups
title: Backups, cópias remotas e tarefas agendadas
roles: [admin, reseller, customer]
topics: [domain.backups#backups, domain.advanced#cron-logs]
keywords: [backup, restaurar, remoto, s3, sftp, backblaze, wasabi, gpg, frase secreta, cron, tarefa agendada, logs]
---

Os backups de um domínio ficam na seção **Backups** dele. **Tarefas agendadas** e **Logs** ficam na seção **Avançado**, e a verificação de malware fica em **Segurança** (consulte [Verificação de malware](guide:apps-wordpress#malware)).

## Como fazer um backup {#backups}

Em **Criar um novo backup**, escolha:

- **Backup dos arquivos**: somente os arquivos do site;
- **Backup do banco de dados**: um banco de dados vinculado ao domínio;
- **Backup completo**: os arquivos e todos os bancos de dados vinculados.

Depois, clique em **Criar backup**. **Backups existentes** os lista com **Restaurar**, **Baixar** e **Excluir**. Eles são guardados em uma área protegida deste servidor e não contam no seu limite de disco.

Os e-mails não estão nesses backups: cada caixa de correio tem as próprias cópias noturnas; consulte [Cópias noturnas do e-mail](guide:mail-backups#nightly).

**Backups automáticos** faz um backup por si só: escolha a **Frequência** (**Diário** ou **Semanal**), **O que incluir no backup** e **Cópias a manter** e depois clique em **Ativar**. As cópias mais antigas além desse número são removidas.

## Restauração {#restore}

Clique em **Restaurar** ao lado de um backup e confirme. Os arquivos e dados atuais são substituídos. Antes disso, o CelikPanel guarda um backup de proteção do estado atual, que aparece na lista; se o resultado não for o que você queria, restaure esse. Uma restauração que não caiba no seu limite de disco é recusada antes que algo seja substituído.

## Cópias remotas {#remote}

Um backup neste servidor não sobrevive à perda do servidor. Um destino remoto é um armazenamento em outro lugar, controlado por você: um armazenamento compatível com S3 (AWS, Backblaze B2, Wasabi, MinIO, Cloudflare R2) ou um servidor SFTP.

**Como adicionar um destino.** Clientes e revendedores fazem isso em **Minha conta**, **Destinos de backup remoto**, se o plano deles o incluir; o administrador, em **Configurações**, e ele pode oferecer um destino a todas as contas.

1. Clique em **Adicionar destino**, dê a ele um **Nome** e escolha o **Tipo**.
2. Informe o endereço e as credenciais do armazenamento.
3. Escolha uma **Frase secreta** de pelo menos 12 caracteres ou use **Gerar uma frase secreta forte**. Cada cópia é criptografada com ela antes de sair do servidor.
4. Marque que você a anotou e salve. O painel primeiro testa a conexão gravando, lendo e excluindo um arquivo pequeno. No caso do SFTP, confirme a impressão digital da chave do servidor somente se ela for igual à que está nesse servidor.

:::warning
Guarde a frase secreta em um lugar seguro, longe deste servidor. Sem ela, ninguém pode abrir esses backups, e o CelikPanel não pode devolvê-la se o servidor for perdido. Ela não pode ser alterada depois; para usar uma nova, adicione um novo destino.
:::

**Como usar.** Em **Backups**, a seção **Cópias remotas** mostra os destinos que este site pode usar:

- **Enviar também para…**, ao lado de um backup, envia esse backup. O backup local permanece.
- **Adicionar agendamento** envia um novo backup diária ou semanalmente e mantém o número de cópias diárias e semanais que você definir. Ele remove somente as próprias cópias mais antigas.
- **Mostrar os backups no destino** lista o que está armazenado lá; **Restaurar** traz um deles de volta para este site.

Remover um destino interrompe os envios para ele; o que está armazenado lá permanece.

## Como abrir uma cópia remota sem o painel {#gpg}

Uma cópia remota é um arquivo criptografado padrão (`.cpbak.gpg`), com uma descrição `.json` legível ao lado. Em qualquer computador com `gpg` e `tar`:

```
gpg --output site.cpbak --decrypt backup.cpbak.gpg
mkdir restore && tar -xzf site.cpbak -C restore
```

`gpg` pede a frase secreta. Os arquivos do site ficam então em `restore/payload/files.tar.gz`, e o dump de cada banco de dados, em `restore/payload/databases/`.

Uma cópia remota do e-mail é aberta [com outros comandos](guide:without-panel#mail-remote-copies).

## Tarefas agendadas e logs {#cron-logs}

**Tarefas agendadas** executa um comando em horários definidos, com a conta do próprio site. Use **Adicionar tarefa**, escreva o **Agendamento** nos cinco campos habituais (minuto, hora, dia do mês, mês, dia da semana) e o **Comando** e salve.

**Logs** mostra o **Log de acesso**, o **Log de erros** e o **Log de erros do PHP** do site, com um filtro e a opção de baixar.
