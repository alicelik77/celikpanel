---
id: dns
title: DNS do seu domínio
roles: [admin, reseller, customer]
topics: [domain.dns#records]
keywords: [dns, zona, registro, registro a, mx, txt, cname, servidor de nomes, registrador, dnssec, ds]
---

O DNS informa à internet onde estão o seu site e o seu e-mail. A parte **Registros DNS** da seção **Domínio e DNS** do domínio mostra a zona dele: a lista de registros que respondem pelo nome.

## Onde o seu DNS é publicado {#where}

A página informa qual dos três casos se aplica:

- **Publicado por este servidor.** Os registros aparecem na lista, e você pode alterá-los. As alterações são publicadas no serviço DNS do servidor e no segundo servidor dele, se houver um.
- **O DNS é gerenciado no seu provedor.** O domínio usa os servidores de nomes de outra empresa. A página lista os valores a adicionar lá. Essa lista é o que é necessário, não uma prova de que está publicado; o cartão **Conexão deste domínio**, em **Visão geral** e no topo de **Domínio e DNS**, verifica os registros públicos.
- **Gerenciado por uma conexão DNS autorizada do CelikPanel.** Outro servidor com CelikPanel mantém a zona e publica as suas alterações.

## Como adicionar e remover registros {#records}

1. Clique em **Adicionar registro**.
2. Escolha o **Tipo**: `A`, `AAAA`, `CNAME`, `MX`, `TXT`, `NS` ou `SRV`.
3. Digite o **Nome** (`@` para o próprio domínio, `www` para www.magaza.celikpanel.net), o **Valor** e o **TTL**. `MX` e `SRV` também têm uma **Prioridade**.
4. Clique em **Salvar registro**.

Para alterar um registro, exclua-o com o ícone de lixeira e adicione-o novamente. **Recarregar registros** lê a zona de novo.

Alguns registros não podem ser alterados aqui. Um registro marcado como gerenciado em **Servidor → DNS e servidores associados** pertence à configuração do próprio servidor. Se o seu plano não incluir a edição de DNS, os registros são mostrados, mas não podem ser alterados; o seu provedor pode adicioná-la.

:::warning
Um registro `A`, `MX` ou `NS` errado pode tirar do ar o seu site ou o seu e-mail pelo tempo do TTL. Anote o valor antigo antes de excluir um registro.
:::

## Como apontar o domínio para cá {#pointing}

O domínio só chega a este servidor depois que você o configura na empresa em que o comprou (o registrador). O cartão **Conexão deste domínio**, em **Visão geral** e no topo de **Domínio e DNS**, mostra os valores exatos: os servidores de nomes para o Caminho A ou os registros de endereço para o Caminho B. Consulte [A visão geral](guide:domains-websites#overview).

## O que o proprietário dos servidores DNS faz {#dns-owner}

O administrador do servidor cuida do programa DNS (BIND ou PowerDNS), escolhe os nomes dos servidores de nomes e conecta um segundo servidor, em **Servidor → DNS e servidores associados**. O segundo servidor copia a sua zona pela transferência de zona padrão; você não precisa fazer nada no CelikPanel.

| A página informa | Quem deve agir | O que fazer |
|---|---|---|
| A zona DNS não está ativa | Você ou o administrador | Clique em **Ativar zona DNS**. |
| Os registros não foram publicados | O administrador | Corrija o problema do servidor DNS indicado ao lado e depois clique em **Publicar DNS novamente**. |
| A configuração dos servidores de nomes compartilhados ainda não está pronta | O administrador | Conclua os servidores de nomes; até lá, use o Caminho B. |

Não é preciso recarregar nada: quando os registros estiverem publicados, a página os mostra.

## Assinatura da zona (DNSSEC) {#dnssec}

**Assinar a zona** adiciona assinaturas DNSSEC. A página mostra então os valores DS que você deve informar no seu registrador. Informe-os por último, somente depois que os dois servidores de nomes publicarem a zona assinada: um registro DS informado cedo demais ou com erro torna o domínio inacessível para os visitantes cujos resolvedores verificam o DNSSEC. Se a opção não aparecer, o seu plano não a inclui.
