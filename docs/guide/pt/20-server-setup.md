---
id: server-setup
title: Configuração inicial do servidor
roles: [admin]
topics: [server-setup]
keywords: [assistente, configuração inicial, primeiro servidor, código de ingresso, segundo servidor, servidor de nomes, funções]
---

O assistente de configuração prepara um servidor novo para sites, e-mail e DNS. Ele mostra primeiro o plano e não altera nada até que você o inicie. Os dados existentes são mantidos.

## Com o assistente ou manualmente {#choice}

Na primeira entrada, o painel pergunta como preparar o servidor. **Configurar com o assistente** é o caminho habitual. Se você preferir configurá-lo por conta própria, poderá abrir o assistente mais tarde em **Configuração do servidor**.

## As etapas {#steps}

1. **Este servidor:** **O primeiro servidor** ou, no caso de um segundo, **Entrar em um servidor existente**. O primeiro servidor pede o seu domínio principal.
2. **Número de servidores:** **Um servidor** ou **Dois servidores**. Com dois, o segundo mantém uma cópia do DNS.
3. **O que ele fará:** marque **Sites**, **E-mail**, **DNS (lista de domínios)**. Cada opção mostra o que instala. Em um servidor com 4 GB de memória ou mais, **E-mail** também instala o ClamAV; assim, os e-mails são verificados quanto a vírus. Um firewall que mantém o acesso ao SSH e ao painel e a renovação dos certificados estão sempre incluídos.
4. **Nomes:** o endereço do painel e o endereço do servidor de e-mail.
5. **Onde fica a lista de DNS:** consulte [Opções de DNS](#dns).
6. **Resumo:** o que será configurado e o que não será alterado. Marque a confirmação e clique em **Iniciar a configuração inicial revisada**.

Outras etapas aparecem somente quando se aplicam, por exemplo, quando há registros existentes a assumir. O que impede o início é listado primeiro, com um botão para corrigir ou verificar novamente.

## Opções de DNS {#dns}

| Opção | O que acontece |
|---|---|
| **Nos meus próprios servidores** | Este servidor executa o BIND ou o PowerDNS. Com dois servidores, um é o servidor DNS principal, e o outro mantém uma cópia. |
| **Em um provedor de DNS externo** | Nenhum programa DNS é instalado. O painel mostra os registros a adicionar no seu provedor; ele não grava nada no provedor. |
| **Em outro CelikPanel** | A lista de domínios fica em outro painel, conectado com um código de conexão de uso único. |

## Durante a execução {#progress}

Cada etapa mostra **Aguardando**, **Em andamento**, **Concluído**, **Falhou** ou **Aguardando você**. O painel é reiniciado uma vez quando protege o próprio endereço. Você pode fechar a página; a configuração inicial continua.

**O que informar no seu registrador** lista os servidores de nomes e os registros IP deles (glue). Só você pode informá-los no seu registrador; o cartão passa a indicar que está tudo certo por si só assim que a internet os vê.

## Como adicionar um segundo servidor {#join}

1. No primeiro servidor, clique em **Criar um código de ingresso**. O código é mostrado uma única vez e expira.
2. No segundo servidor, escolha **Entrar em um servidor existente**, informe o endereço do primeiro servidor e o código e clique em **Entrar**.

## Quando termina {#done}

**O seu servidor está pronto** lista o que falta você fazer, cada item com um botão. Depois, adicione o seu primeiro site. **Ampliar a configuração inicial** adiciona funções mais tarde; nunca remove nada. Mais sobre DNS: [DNS e servidores associados](guide:dns-servers).

Quando a primeira configuração de um servidor novo instala o MariaDB ou o PostgreSQL, a última etapa ativa o CelikDBManager, para gerenciar os bancos de dados em um navegador: ele escuta na porta 1925 e pode ser desativado em **Componentes**. Se não for possível ativá-lo, o servidor de banco de dados é instalado mesmo assim, e a tela final informa que a ferramenta está desativada, o motivo e como ativá-la em **Componentes**. Uma atualização ou uma ampliação posterior nunca ativa a ferramenta por si só.
