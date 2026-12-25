---
id: databases
title: Bancos de dados
roles: [admin, reseller, customer]
topics: [domain.databases#domain-databases, databases#databases-page]
keywords: [banco de dados, mysql, mariadb, postgresql, usuário, senha, phpmyadmin, phppgadmin, privilégios]
---

Um site como o WordPress guarda o conteúdo dele em um banco de dados. O CelikPanel cria bancos de dados MariaDB (MySQL) e PostgreSQL no servidor, cada um com um usuário. Um servidor MySQL local em execução no lugar do MariaDB não é gerenciado: o CelikPanel não altera as contas de banco de dados dele; o administrador do servidor faz isso no próprio servidor.

## Na seção Bancos de dados do domínio {#domain-databases}

O caminho mais rápido é pelo próprio domínio. Abra o domínio, depois a seção **Bancos de dados** dele, e clique em **Criar banco de dados**:

1. Digite um **Nome do banco de dados**. O painel coloca o domínio na frente: para `magaza.celikpanel.net` e `shop`, o nome completo é `magaza_celikpanel_net_shop`.
2. Escolha o **Servidor de banco de dados**.
3. Escolha uma **Senha**.
4. Clique em **Criar banco de dados**.

É criado, com acesso total, um usuário com o mesmo nome e `_user` no final, aqui `magaza_celikpanel_net_shop_user`. A sua aplicação se conecta a `localhost` com esse nome, esse usuário e a senha.

## A página Bancos de dados {#databases-page}

**Bancos de dados**, no menu, lista todos os bancos de dados que você pode ver: um administrador vê todos os do servidor, com o **Proprietário** de cada um; um revendedor, os dos clientes dele; um cliente, os próprios, agrupados por domínio. As senhas e o conteúdo de um banco de dados nunca são mostrados aqui.

- **Abrir** abre o banco de dados no CelikDBManager, em uma nova janela, já conectado como o usuário do banco de dados. Quando a ferramenta não consegue abri-lo (ela está desativada, a senha do usuário não está guardada no painel ou o navegador bloqueou a janela), “Abrir” leva você ao domínio do banco de dados, na seção **Bancos de dados** dele, que informa o motivo e o que fazer.
- O nome do banco de dados leva ao domínio dele, na seção **Bancos de dados**, com os dados de conexão e os usuários.
- **Mais › Nova senha…** dá uma nova senha a um dos usuários do banco de dados. Os programas que usam a senha antiga deixam de se conectar até receberem a nova; uma aplicação instalada pelo CelikPanel a recebe automaticamente.
- **Mais › Excluir…** exclui o banco de dados e todos os dados dele depois que você digita o nome. Os usuários dele não são excluídos; excluir o banco de dados na seção **Bancos de dados** do domínio também remove o usuário criado com ele.
- **Adicionar banco de dados** pergunta **Para qual domínio?** e abre a seção **Bancos de dados** desse domínio com o formulário.

O que pertence ao servidor não fica nesta página. Um administrador ativa ou desativa as conexões externas em **Segurança**, em **Aberto para fora**, e encontra a conta com que o CelikPanel se conecta ao MariaDB ou ao PostgreSQL na página desse serviço em **Componentes**.

## phpMyAdmin e phpPgAdmin, onde ainda estão instalados {#web-tools}

O phpMyAdmin e o phpPgAdmin não são mais instalados em novos servidores: o CelikDBManager, que vem com o CelikPanel, os substitui. Em um servidor em que um deles ainda está instalado, ele funciona como antes: **Ferramentas web de banco de dados**, na seção **Bancos de dados** do domínio, tem **Abrir phpMyAdmin** (MariaDB) ou **Abrir phpPgAdmin** (PostgreSQL). A ferramenta abre em uma janela própria, no endereço do painel, em uma porta própria (1924): o botão cria um passe de uso único, válido por um minuto e somente neste navegador, com a sessão aberta no painel. Enquanto a ferramenta está aberta, a sua sessão no painel, a licença, uma suspensão e a sua função são verificadas novamente a cada solicitação; quando a sua sessão no painel termina, a ferramenta também se fecha. Usar uma ferramenta conta como usar o painel: um clique, uma tecla ou uma rolagem na janela da ferramenta mantém a sua sessão no painel, no máximo uma vez por minuto. Uma página da ferramenta que se atualiza ou verifica por si só não conta; por isso, uma janela da ferramenta deixada aberta termina conforme o tempo de inatividade definido no painel. Um navegador antigo ou incomum que não envia os cabeçalhos que dizem de onde vem uma solicitação (fetch metadata) é desconectado depois do tempo de inatividade mesmo enquanto você trabalha em uma ferramenta. A janela da ferramenta só funciona a partir do endereço de rede em que foi aberta. Entre com o usuário do banco de dados e a senha dele. O phpMyAdmin mostra somente os bancos de dados desse usuário; o phpPgAdmin lista pelo nome todos os bancos de dados do servidor e abre somente aqueles a que o usuário pode se conectar.

Se o navegador bloquear a nova janela, um link válido por um minuto aparece abaixo do botão. Importe arquivos grandes com o próprio **Importar** do banco de dados no painel: as ferramentas aceitam somente arquivos menores, e a página de importação do phpMyAdmin indica o limite dela. A caixa verifica por si só se a porta 1924 responde a este navegador. Se não responder, ou um firewall na frente do servidor a fecha (o proprietário do servidor permite ali a porta TCP 1924), ou este navegador ainda não aceitou o certificado do painel para essa porta (abra uma vez o endereço indicado na caixa e aceite-o).

A página **Bancos de dados** do administrador indica qual deles ainda está instalado, com o caminho até o item dele em **Componentes**, onde ele é removido quando ninguém mais o usa. Se a caixa informar que a porta 1924 não está livre (o próprio painel, um site Node.js ou outro programa a usa), ela explica ali, e em **Problemas atuais**, o que fazer.

## Senhas {#passwords}

O CelikPanel guarda criptografadas as senhas dos bancos de dados e nunca as mostra novamente. Se você perdeu uma, dê uma nova senha ao usuário e coloque-a no arquivo de configuração da sua aplicação. Quando o número de bancos de dados do seu plano se esgota ou o disco está cheio, novos bancos de dados são recusados; consulte [Limites e suspensão](guide:limits#disk).

:::warning
Excluir um banco de dados exclui todos os dados dele. Faça antes um backup na seção **Backups** do domínio.
:::

## Um usuário que possui tabelas {#user-owns-objects}

No PostgreSQL, a remoção de um usuário que você adicionou a um banco de dados pode ser recusada: o usuário possui tabelas ou outros objetos nesse banco de dados; por isso, ele não foi removido e nada foi alterado. Isso acontece em bancos de dados que pertencem à conta de banco de dados do próprio CelikPanel, que nunca assume o que um usuário criou.

O administrador do servidor primeiro passa esses objetos para o usuário do próprio banco de dados, o que foi criado com ele (para `example_com_shop`, `example_com_shop_user`), com um comando no servidor, e depois remove o usuário novamente pelo painel. Para o usuário `example_com_shop_reader`:

```
sudo -u postgres psql -d example_com_shop -c 'REASSIGN OWNED BY "example_com_shop_reader" TO "example_com_shop_user";'
```

Um cliente ou um revendedor pede isso ao administrador do servidor.
