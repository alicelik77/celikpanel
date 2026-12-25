---
id: mail
title: E-mail e webmail
roles: [admin, reseller, customer]
topics: [domain.mail#mailboxes]
keywords: [e-mail, caixa de correio, cota, cheia, encaminhar, encaminhamento, webmail, roundcube, imap, smtp, outlook, thunderbird, ausência, catch-all, vírus, anexo]
---

As caixas de correio pertencem a um domínio. Abra o domínio e depois a seção **E-mail** dele. A seção aparece quando o servidor tem um serviço de e-mail. Se o seu plano não incluir e-mail, ela aparece esmaecida e informa quem pode adicioná-lo.

## Caixas de correio {#mailboxes}

Em **Contas**, clique em **Criar endereço**:

1. Digite o **Nome de usuário**, a parte antes de `@`.
2. Escolha uma **Senha**.
3. Digite o tamanho da caixa de correio em GB em **Tamanho máximo**; o valor inicial é 1 GB. Com **Sem limite**, a caixa de correio pode crescer até encher o disco do servidor.
4. Clique em **Criar**.

Cada linha mostra quanto da caixa de correio está **Em uso** e o **Tamanho máximo** dela. Ao lado, você pode alterar a senha (8 caracteres ou mais), **Alterar o tamanho máximo**, definir uma resposta automática de ausência ou excluir a caixa de correio.

## Quando uma caixa de correio enche {#full}

- Com **90%** de uso, a caixa de correio recebe uma mensagem de aviso, em inglês e em turco.
- Com **100%**, os novos e-mails são recusados, e os remetentes recebem uma devolução "mailbox full". Nada do que já está na caixa de correio se perde.

Quem deve agir: o titular da caixa de correio exclui e-mails antigos, ou você aumenta o tamanho dela com **Alterar o tamanho máximo**. Os e-mails voltam a ser aceitos imediatamente. Isso é feito pelo próprio servidor de e-mail, mesmo com o painel parado.

Se a seção E-mail informar que o plugin quota do Dovecot não está ativado, os tamanhos são registrados, mas ainda não são impostos; o administrador o ativa.

## Encaminhamento {#forwarding}

Em **Encaminhamento**, clique em **Adicionar encaminhamento**, digite o **Endereço encaminhado**, digite um ou mais endereços em **Encaminhar para** (um por linha ou separados por espaços, vírgulas ou pontos e vírgulas; você também pode colar uma lista) e clique em **Salvar**. Antes de salvar, o formulário informa em uma frase para onde os e-mails irão. Um endereço pode ser encaminhado para no máximo 20 endereços. Para adicionar ou remover endereços mais tarde, clique em **Alterar…** na linha dele.

Quando o endereço encaminhado também é uma caixa de correio, **Manter também na caixa de correio** está marcado: os e-mails ficam na caixa de correio e também vão para os outros endereços. Se você desmarcar a opção, a caixa de correio deixa de receber e-mails, e o formulário informa isso antes de você salvar. O menu **Mais** de uma caixa de correio tem **Encaminhar…**, que abre o mesmo formulário para ela, e a linha da caixa de correio informa para onde os e-mails dela são encaminhados. Quando uma caixa de correio é excluída, o encaminhamento dela permanece: os e-mails continuam indo para os outros endereços até que você exclua o encaminhamento.

Em **Configurações**, o **Endereço coringa (catch-all)** entrega em uma única caixa de correio os e-mails enviados a qualquer nome desconhecido no seu domínio. Ele também acumula spam.

## Resposta automática de ausência {#autoreply}

Abra a **Resposta automática de ausência** da caixa de correio, marque **Resposta automática ativada**, escreva o **Assunto** e a **Mensagem**, informe, se quiser, um **Primeiro dia** e um **Último dia** e clique em **Salvar**. O próprio servidor de e-mail envia a resposta, a cada remetente no máximo uma vez no número de dias que você definir, e nunca a listas de discussão.

## Webmail {#webmail}

A caixa **Webmail**, na seção E-mail, tem **Abrir webmail**. Entre com o endereço de e-mail completo e a senha da caixa de correio; não é preciso ter uma conta no painel. Se ela informar que o webmail ainda não está disponível neste servidor, o administrador instala o Roundcube. O painel dá então um endereço ao webmail por si só, como `mail.magaza.celikpanel.net`; o administrador pode alterá-lo.

## Configurações para programas de e-mail {#mail-programs}

**Configurações** mostra **Configuração do programa de e-mail** para o Thunderbird, o Outlook, o Apple Mail ou um celular. Para `magaza.celikpanel.net`, os valores são:

| | Servidor | Porta | Segurança |
|---|---|---|---|
| Entrada (IMAP) | `mail.magaza.celikpanel.net` | 993 | SSL/TLS |
| Entrada (POP3) | `mail.magaza.celikpanel.net` | 995 | SSL/TLS |
| Saída (SMTP) | `mail.magaza.celikpanel.net` | 587 | STARTTLS |

O **Nome de usuário** é sempre o endereço de e-mail completo, como `bilgi@magaza.celikpanel.net`, com a senha da caixa de correio. O servidor de saída exige os mesmos dados de acesso.

## E-mails que caem no spam {#authentication}

**Autenticação** mostra SPF, DKIM e DMARC: registros que provam que os seus e-mails são autênticos. Quando o DNS é publicado por este servidor, eles são publicados para você. Quando está em outro provedor, copie os registros mostrados e adicione-os lá.

**Estado da entregabilidade**, na mesma aba, verifica cada endereço a partir do qual o servidor envia e-mails, IPv4 e IPv6 separadamente. O nome reverso do endereço precisa ser o nome do servidor de e-mail, e esse nome precisa levar de volta ao endereço; caso contrário, o Gmail recusa os e-mails enviados a partir dele. O cartão informa qual endereço está errado, o que há lá agora e o que deve haver:

- **Nome reverso:** somente o provedor de hospedagem pode alterá-lo. Copie do cartão o endereço e o nome e defina-os no painel de controle do provedor. Alguns provedores só aceitam o nome quando ele leva ao endereço: primeiro o registro que falta, depois o nome reverso.
- **Registro AAAA ausente:** na zona DNS preparada pela configuração do servidor, o CelikPanel adiciona esse registro uma vez por si só e não o recoloca se você o remover. Quando a zona está neste servidor e o registro continua faltando, um administrador clica em **Adicionar o registro AAAA**; quando o DNS está em outro lugar, copie o registro e adicione-o onde você gerencia o DNS. Um registro que já está lá não é alterado.

## E-mails com vírus {#viruses}

Quando o servidor tem um antivírus, todas as mensagens que chegam, que saem e entre caixas de correio são verificadas com os anexos; não há nada para ativar ou desativar. Uma mensagem com vírus não é aceita:

- uma enviada a você é recusada já na chegada e não entra na sua caixa de correio;
- se você enviar um arquivo infectado, o seu programa de e-mail informa que o servidor recusou a mensagem;
- o seu site também envia e-mails com a senha de uma caixa de correio (porta 587 ou 465), por isso recebe a informação de que o servidor recusou a mensagem;
- os e-mails criados pelo próprio servidor, como uma resposta automática, não são entregues quando contêm um vírus e aparecem como **Descartada** na consulta de entrega.

O conteúdo de um arquivo compactado protegido por senha não pode ser verificado. Não abra um anexo que você não esperava, mesmo que venha de alguém conhecido.

## Como copiar e-mails de outro provedor {#copy}

Enquanto os seus e-mails ainda estão em outro provedor, este servidor pode copiar as mensagens de cada caixa de correio de lá para a caixa de correio do mesmo endereço aqui. O servidor antigo é apenas lido: nada lá é excluído, alterado nem mesmo marcado como lido. Você precisa da senha de cada caixa de correio no provedor antigo.

1. Em **Contas**, clique em **Copiar e-mails de outro servidor…**.
2. Digite o **Nome do servidor de e-mail do provedor antigo** como aparece nas configurações de e-mail dele, por exemplo, `imap.example.com`, e clique em **Avançar**. A porta usada é a 993.
3. Cada caixa de correio do domínio tem uma linha. Digite a **Senha no servidor antigo**. **Adicionar caixa de correio** acrescenta um endereço que ainda não existe aqui; **Colar linhas** recebe muitos de uma vez, um **endereço senha** por linha, e não guarda o texto colado.
4. Clique em **Verificar**. Cada linha informa se o servidor antigo aceitou a entrada, quantas pastas e mensagens ele tem e se elas cabem na caixa de correio daqui. E-mails que chegaram a uma caixa de correio daqui de outra maneira (não copiados por esta ferramenta) não são reconhecidos e podem aparecer duas vezes.
5. A janela indica as caixas de correio que ela cria aqui primeiro, com a mesma senha. Leia **Antes de começar** e depois clique em **Iniciar a cópia**.

Você pode fechar a janela ou o navegador: a cópia continua, duas caixas de correio por vez, e a seção E-mail mostra o andamento. **Parar** a encerra; o que foi copiado permanece. E-mails que chegam ao servidor antigo durante uma cópia podem ficar para a próxima.

A primeira cópia de uma caixa de correio não exclui nada aqui. Copiar novamente atualiza a caixa de correio para que corresponda à antiga: as mensagens excluídas no servidor antigo desde a última cópia também são excluídas aqui. Os e-mails que chegaram diretamente aqui e o que você fez aqui (ler, organizar em pastas, excluir) ficam como estão: uma mensagem que você excluiu aqui continua excluída. Como copiar novamente também exclui, a janela indica as caixas de correio já copiadas antes e pede que você confirme com **Entendi, copiar novamente** antes de começar; sem essa resposta, o servidor não inicia a cópia dessas caixas de correio.

:::warning
Até que a última cópia termine, não esvazie a caixa de correio antiga por ela já ter sido copiada: copiar novamente excluiria essas mensagens aqui também.
:::

Depois:

1. Mude o DNS do domínio (o registro MX dele) para este servidor. Os novos e-mails passam a chegar aqui.
2. Depois de alguns dias, clique em **Copiar novamente**. Só é copiado o que chegou ao servidor antigo nesse meio-tempo: os e-mails que esta ferramenta já copiou não são copiados de novo, e o que foi excluído lá desde então também é excluído aqui. Confirme quando a janela perguntar. As senhas são pedidas novamente porque nunca são guardadas.
3. Mantenha a conta antiga por mais duas semanas antes de encerrá-la.

Quando uma linha não consegue continuar, ela informa o motivo e quem deve agir. Uma senha errada ou um certificado de outros nomes cabe a você corrigir; uma caixa de correio pequena demais precisa de um tamanho maior; uma cópia interrompida é iniciada novamente e continua de onde estava.

## Cópias noturnas do e-mail {#copies}

Cada caixa de correio é copiada todas as noites por si só, e uma mensagem excluída pode ser recuperada: consulte [Cópias noturnas do e-mail](guide:mail-backups#nightly).
