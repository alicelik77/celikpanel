---
id: components
title: Componentes: instalar e oferecer programas
roles: [admin]
topics: [components]
keywords: [instalar, desinstalar, php, node.js, versões, conjunto, repositório, nginx, mariadb, postgresql]
---

**Componentes** lista os serviços do servidor, os ambientes de execução, como PHP e Node.js, e as ferramentas, como o CelikDBManager, a ferramenta de banco de dados do painel. Os programas vêm dos pacotes do próprio sistema operacional; o CelikDBManager vem com o próprio CelikPanel, e nada é baixado para ele.

## Uma só lista {#views}

Cada componente que o servidor oferece é listado na categoria dele, primeiro os instalados. A linha de um componente instalado mostra o estado dele, com **Iniciar**, **Parar**, **Reiniciar**, **Reparar e iniciar** e **Gerenciar**. Uma linha com **Não instalado** tem **Instalar** ou diz em uma frase por que ele não pode ser instalado aqui, por exemplo, **Em conflito com Nginx** ao lado do Apache. Os servidores de e-mail, como Postfix e Dovecot, são instalados com uma configuração de e-mail no início da categoria de e-mail: a linha deles informa **Instalar com uma configuração de e-mail**. Os programas DNS são escolhidos na página de DNS.

Na primeira visita, todas as categorias estão abertas. **Recolher tudo**, **Expandir tudo** ou o cabeçalho de uma categoria recolhe e expande as categorias; este navegador lembra o que você recolheu. A busca encontra qualquer componente. **Verificar novamente** lê o servidor outra vez, por exemplo, depois que você mesmo instalou algo.

Quando outra página informa que falta um componente, como Fail2ban, ClamAV, vsftpd, Python, Node.js ou WireGuard, o link **Instalar** dela abre aqui a janela de instalação desse componente. Nada começa até você confirmar.

## Como instalar e remover {#install}

**Instalar** mostra, antes de qualquer alteração, em **Requisitos**, o que o componente precisa: cada requisito está **Instalado**, é instalado antes dele na mesma operação ou está faltando, com o motivo e o lugar em que isso se resolve (os servidores de e-mail vêm com uma configuração de e-mail, por exemplo). As partes que faltam e podem ser instaladas aqui, como Nginx e PHP-FPM para o Roundcube, são instaladas primeiro, na mesma operação; se uma etapa falhar, o que foi instalado antes dela permanece. Para o Roundcube, escolhe-se aqui a versão instalada do PHP em que ele é executado. Depois da instalação, o painel dá um endereço ao webmail por si só: o nome de host do e-mail salvo no painel ou, se não houver, `webmail.` e um domínio que o painel sabe que é dele. A página do Roundcube informa o que ele aguarda (o DNS, o certificado ou algo que você precisa fazer, com o registro a adicionar) e mantém **Alterar endereço…** e **Remover endereço…**; quando ele aguarda você, também oferece **Deixar o webmail sem endereço**. Um endereço que você remove, ou um webmail que você deixa sem endereço, não recebe um novamente por si só. O phpMyAdmin e o phpPgAdmin não são mais instalados em novos servidores: a linha deles informa que o CelikDBManager os substitui. Onde um deles ainda está instalado, ele funciona e é gerenciado e removido aqui como antes. Os nomes dos pacotes não são listados; a janela pede que você confirme somente uma mudança de repositório, que ela indica pelo nome (por exemplo, PostgreSQL (PGDG)).

**Desinstalar** faz uma pergunta: o que precisa deste componente? A janela responde em três grupos:

- **Precisa ser passado para outro lugar ou removido primeiro**: sites, bancos de dados, caixas de correio, aplicativos, certificados, dispositivos da VPN, arquivos em quarentena, o firewall do painel ou outro componente que também está em uso. Cada item tem um link para o lugar em que você o passa para outro lugar ou o remove. A remoção é recusada até que a lista esteja vazia.
- **Será removido junto**: componentes pequenos que nada mais usa e que não funcionam sem ele, como o phpPgAdmin com o PostgreSQL. Eles vêm marcados; o servidor remove primeiro esses e depois o componente, em uma só operação, que continua mesmo que você feche a página. Se você os desmarcar, o componente não poderá ser removido.
- **O que para de funcionar**: por exemplo, o webmail quando o Roundcube é removido. O e-mail continua funcionando.

Os planos e as contas que ofereciam o componente ou a versão removida perdem esse item. Remover um servidor de banco de dados mantém os dados dele.

**Conjuntos prontos** instalam vários componentes em sequência, como **E-mail básico** ou **Nginx + PHP-FPM**. Um conjunto do qual nada está instalado mostra **Instalar**; um conjunto que já está aqui em parte indica, depois de **Adicionar**, o que acrescenta. **MariaDB + CelikDBManager** e **PostgreSQL + CelikDBManager** instalam o servidor de banco de dados e depois ativam o CelikDBManager, que escuta na porta 1925. Se uma etapa falhar, **Continuar** instala somente o que ainda falta; nada é removido.

## Versões {#versions}

PHP e Node.js mantêm várias versões lado a lado; cada site escolhe a sua. Em **Versões**, na linha, escolha uma versão para instalá-la ou **Remover versão** para remover uma. Se ferramentas como o phpMyAdmin usarem uma versão, o painel oferecerá passá-las antes para outra.

Para versões do PHP ou do PostgreSQL que o sistema não traz, o repositório do fornecedor pode ser adicionado só para esse componente com **Ativar com restrição e atualizações**. Desativá-lo mais tarde não remove nada.

## Como oferecer programas {#offering}

Instalar não dá nada a ninguém. Um cliente só pode usar uma versão ou um programa quando você o oferece e o plano dele o inclui:

- **Oferecidas aos clientes**, nas páginas do PHP e do Node.js: marque cada versão. Ocultar uma não altera nenhum site em execução.
- **Usuários**, aba **Oferecidos**: todas as permissões, programas e aplicações. Consulte [Planos e permissões](guide:plans-rights#offered).

Ainda não há uma caixa de ferramentas separada para desenvolvedores; eles usam as versões do PHP e do Node.js e o SSH quando o plano deles os inclui.

## Buscar dentro das mensagens {#mail-search}

Com **Buscar dentro das mensagens** ativado, o servidor de e-mail mantém um índice do texto de cada mensagem; assim, uma busca em uma caixa de correio grande responde imediatamente em qualquer programa de e-mail e no webmail. Um servidor novo o recebe com a configuração de e-mail. Em um servidor que já tinha e-mail, abra a página do servidor de e-mail em **Componentes** e clique em **Ativar** em **Buscar dentro das mensagens**. Uma atualização nunca ativa isso por si só.

A ativação ocorre em duas partes: primeiro o índice é criado, depois é ativado. O painel primeiro grava as configurações de busca do servidor de e-mail na forma desativada e depois instala o pacote do índice, se ele faltar. A instalação do pacote pode reiniciar o servidor de e-mail: os programas de e-mail são desconectados por um momento e se conectam novamente por si sós. Os e-mails que já estão nas caixas de correio são então indexados em segundo plano, uma caixa de correio por vez, com a prioridade mais baixa; a página mostra o andamento, por exemplo, **Em preparação: 12 / 40 caixas de correio**. Enquanto isso, as buscas funcionam como antes: elas leem as mensagens. Quando todas as caixas de correio estão prontas, o painel ativa as configurações, que são verificadas pelo servidor de e-mail e recarregadas; se o servidor de e-mail as recusar, elas permanecem desativadas, o e-mail funciona como antes e a página informa o motivo. **Parar** faz a preparação esperar, e **Continuar** segue de onde ela parou, também depois de uma reinicialização.

Depois de ativado:

- Os e-mails salvos por meio do servidor de e-mail (por exemplo, em Enviados) são indexados imediatamente. Os e-mails que o servidor de e-mail entrega são indexados na primeira busca, e todas as caixas de correio são verificadas novamente uma vez por dia e depois de cada cópia de outro servidor.
- Uma busca que precisa esperar mais de dois minutos pelo índice de uma caixa de correio (por exemplo, logo depois de uma cópia grande) falha no programa de e-mail enquanto a indexação continua; tentar novamente um pouco mais tarde funciona.
- São encontradas palavras inteiras e o início delas, além de outras formas de uma palavra (em inglês por padrão, também em turco quando o sistema tem os dados desse idioma: payment também encontra payments). Um trecho do meio de uma palavra, como parte de um número de pedido, não é encontrado.
- São indexados os primeiros 512 KB do texto de uma mensagem (mais ou menos o tamanho de um livro longo); o restante de uma mensagem maior não é, mas as outras mensagens da caixa de correio são. Os anexos não são lidos.
- Uma caixa de correio que não pôde ser indexada é contada na página e tentada novamente na próxima verificação diária.

Tamanhos e o disco:

- O índice costuma ocupar cerca de um quinto do tamanho do texto dos e-mails (medido: 125 MB de e-mails comuns, 28 MB de índice). E-mails feitos de palavras aleatórias, sem palavras repetidas, podem ocupar várias vezes o próprio tamanho (medido: 150 mensagens aleatórias de 2 MB, 336 MB de índice).
- O índice não conta no limite de tamanho de uma caixa de correio.
- A indexação para quando restam 2 GB no disco que guarda os e-mails. Se a busca estiver ativada e o disco chegar a esse ponto, o painel a desativará em até um minuto e manterá os arquivos do índice; o e-mail em si não é afetado (as mensagens chegam e são lidas como antes; as buscas leem as mensagens). Libere espaço nesse disco e depois clique em **Continuar**: o painel verifica novamente todas as caixas de correio e ativa a busca. Ela nunca volta a ser ativada por si só, e **Ativar** e **Continuar** são recusados enquanto o disco tiver 2 GB livres ou menos.

Desativação e recusas:

- **Desativar** pergunta antes. As buscas voltam então a ler as mensagens, os arquivos do índice de todas as caixas de correio são excluídos e nenhuma mensagem é alterada. O pacote permanece instalado.
- Quando o sistema não oferece um pacote para o índice (no Ubuntu, ele está na parte "universe" das fontes de pacotes) ou o oferece em uma versão diferente da do servidor de e-mail, a página informa isso, e nada é alterado; ative essa parte das fontes ou instale primeiro as atualizações pendentes do servidor e depois clique novamente em **Ativar**.

## Quando algo está errado {#problems}

Um serviço parado aparece na linha dele e em **Requer atenção**, em Início. **Reparar e iniciar** tenta repará-lo e iniciá-lo. Quando uma instalação ou alteração falha, a página informa o que foi tentado e como está agora.
