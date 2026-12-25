---
id: panel-settings
title: Endereço do painel, licença, atualizações e manutenção
roles: [admin]
topics: [settings, maintenance]
keywords: [configurações, porta, https, licença, atualização, atualizar, reversão, reiniciar, reinicialização, sqlite]
---

**Configurações** tem as abas **Endereço do painel e HTTPS**, **Licença**, **Atualizações do CelikPanel** e **Backups remotos** (consulte [Backups](guide:backups)). **Manutenção** reúne os reinícios e os bancos de dados SQLite do sistema.

## Endereço e porta {#address}

**Certificado do painel** oferece **Alterar endereço**, **Obter certificado** e **Verificar novamente**. **Porta do painel** altera a porta com **Alterar porta**: o painel responde nas duas portas, você confirma a partir do novo endereço e, sem confirmação, ele volta à porta antiga depois de 10 minutos.

## Licença {#license}

Informe a **Chave de licença** e clique em **Ativar licença**. Sem uma licença válida, o painel mostra uma tela de licença em vez das páginas dele; os sites, o e-mail, os bancos de dados e as tarefas agendadas continuam funcionando. Se o servidor não conseguir acessar celikpanel.net, o gerenciamento permanece aberto por 7 dias.

## Como atualizar o painel {#update}

Somente você, o proprietário, atualiza o painel, em **Atualizações do CelikPanel**, com a sessão aberta como administrador principal.

1. Clique em **Buscar atualizações**. A verificação automática só consulta; nada é instalado por si só.
2. Leia **Antes de atualizar**: o painel é reiniciado uma vez; os sites, o e-mail, o DNS e os bancos de dados continuam funcionando.
3. Inicie a atualização. A página mostra cada etapa (download, assinatura, verificação somente leitura, instalação, confirmação) e se reconecta por si só.

## Se uma atualização não for concluída {#rollback}

| O que você vê | O que fazer |
|---|---|
| **Atualização interrompida antes de alterar a versão instalada** | Nada foi alterado. Corrija o que a mensagem indica; tentar novamente é seguro. |
| **Atualização não concluída; versão anterior restaurada** | O servidor está de volta à versão anterior. Aguarde uma versão corrigida. |
| O resultado ainda não é conhecido | A página continua lendo o registro do servidor. Não inicie nada enquanto isso. |

Uma reversão restaura a versão anterior do painel e o banco de dados do painel como ele estava logo antes da atualização. O que foi feito no painel depois da atualização se perde; verifique novamente. Os sites, o e-mail, os bancos de dados e o DNS não fazem parte dela.

## Manutenção {#maintenance}

**Reinícios de serviços e reinicialização do servidor** mostra quais serviços ainda executam código já substituído, com **Reiniciar…** para cada um, e se é preciso reiniciar o servidor. Nada é reiniciado por si só; é você quem reinicia o servidor.

**Bancos de dados SQLite do sistema** oferece **Verificar integridade**, **Otimizar** e **Baixar instantâneo**. Um instantâneo contém dados de contas: guarde-o como uma senha.
