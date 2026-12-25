---
id: server-backups
title: Backups no servidor e em um destino remoto
roles: [admin]
topics: []
keywords: [backup, restaurar, remoto, s3, sftp, frase secreta, gpg, agendamento, retenção, destino]
---

Os backups são feitos por site. Uma cópia no próprio disco do servidor não sobrevive à perda do servidor; por isso, envie cópias também para outro lugar.

## No servidor {#local}

Cada domínio tem uma seção **Backups** na página dele: arquivos, bancos de dados ou ambos, manualmente ou com um agendamento. Uma restauração faz primeiro um backup de proteção. Não há no painel um backup do servidor inteiro; cubra todos os sites com um agendamento para todos os sites em um destino remoto e use os instantâneos do seu provedor para o próprio sistema.

## Destinos remotos {#destination}

Em **Configurações**, aba **Backups remotos**, clique em **Adicionar destino**: **Armazenamento compatível com S3** por HTTPS ou um **Servidor SFTP**, depois que você confirmar a impressão digital dele. Escolha uma frase secreta ou **Gerar uma frase secreta forte**. **Testar e salvar** grava, lê e exclui um arquivo de teste antes de salvar. **Oferecer às contas** permite que revendedores e clientes o usem.

:::warning
Anote a frase secreta e guarde-a longe deste servidor. Sem ela, ninguém pode abrir os backups; ela não pode ser alterada e nunca é mostrada novamente.
:::

## Agendamentos e restauração {#schedules}

**Agendamentos para todos os sites** enviam todos os sites diária ou semanalmente e mantêm o número de cópias que você definir. Em **Backups** de um site, **Adicionar agendamento** e **Enviar também para…** valem somente para esse site, e **Backups no destino** lista as cópias dele com **Restaurar**. Uma restauração vai para o mesmo site, depois de um backup de proteção.

Um agendamento remove somente as próprias cópias mais antigas. **Remover do CelikPanel** não exclui nada no destino. Um envio que falhou é tentado novamente até três vezes; um resultado que não é conhecido é lido novamente, nunca enviado duas vezes.

## Sem o CelikPanel {#without-panel}

Uma cópia remota é um arquivo OpenPGP padrão. Qualquer computador a abre com `gpg`, a sua frase secreta e `tar`:

```
gpg --output site.cpbak --decrypt example.cpbak.gpg
mkdir restore && tar -xzf site.cpbak -C restore
```

Dentro estão os arquivos do site e um dump por banco de dados.
