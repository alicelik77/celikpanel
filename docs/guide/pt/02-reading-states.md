---
id: reading-states
title: Entender um estado e obter ajuda
roles: [admin, reseller, customer]
topics: [states]
keywords: [erro, problema, aguardando, tentar novamente, verificar novamente, desconhecido, travado, falhou, suporte]
---

Todas as telas do CelikPanel informam as mesmas quatro coisas quando algo requer atenção: o motivo, quem deve agir, o próximo passo e como o trabalho continua depois. Este capítulo mostra como lê-las, para que você saiba se deve esperar, agir ou pedir ajuda a alguém.

## Verificando, não foi possível verificar, conhecido {#three-states}

Tudo o que uma tela lê do servidor é mostrado de uma entre três maneiras, e elas nunca se parecem.

| Você vê | O que significa | O que fazer |
|---|---|---|
| Um pequeno indicador girando e uma frase que termina em "…" | O painel está consultando o servidor agora. Nada deu errado. | Espere um momento. |
| Um aviso amarelo com **Tentar novamente** | O painel não conseguiu ler a resposta. Isso não significa que algo falte ou esteja com defeito, e nada foi alterado. | Clique em **Tentar novamente**. Se continuar acontecendo, consulte [Quando o próprio painel não responde](#panel-not-answering). |
| A própria resposta | O servidor respondeu. Só agora a tela diz "nenhum", "desativado", "vazio" ou mostra um número. | Leia e aja, se quiser. |

## O que um problema informa {#problem}

Uma mensagem que impede você de continuar fica acima daquilo que ela bloqueia. Leia-a nesta ordem:

1. **O que está errado**, em uma frase simples, com o nome do domínio, da caixa de correio ou do componente.
2. **Quem deve agir.** Pode ser você, o administrador do servidor, o seu provedor, um provedor de DNS ou registrador ou o proprietário de outro servidor.
3. **O próximo passo**, tão concreto quanto o painel consegue dizer. Quando o próprio painel pode executá-lo, há um botão ao lado da frase.
4. **Como continua**: o painel verifica novamente por si só, você clica em um botão como **Verificar novamente** ou nada mais é necessário.

Ao lado de um botão em que não se pode clicar está escrito o motivo. O código interno de um problema fica em **Detalhes técnicos**; você só precisa dele quando pede ajuda a alguém.

## Falhou, aguardando ou não se sabe {#failed-waiting-unknown}

O painel separa três situações, porque cada uma pede de você algo diferente.

- **Falhou.** O servidor tentou e não deu certo. A mensagem informa o que foi tentado e o que vale agora, normalmente o estado anterior. Corrija a causa indicada na mensagem e tente novamente.
- **Algo é necessário antes.** Nada foi tentado, porque algo precisa estar pronto antes: um plano que inclua o recurso, um componente no servidor, um registro DNS no seu registrador. A mensagem indica o que é e quem o fornece.
- **Não se sabe o resultado.** A alteração foi enviada, mas a resposta não chegou, por exemplo, porque a conexão caiu. O painel não a envia uma segunda vez. Ele lê novamente o estado atual e então informa se a alteração foi feita. Para isso, use **Verificar novamente**; o botão apenas lê.

:::warning
Quando não se sabe um resultado, não repita a alteração em outra aba ou navegador. Espere que **Verificar novamente** mostre primeiro o que aconteceu.
:::

## Como o trabalho continua {#resume}

Trabalhos demorados, como instalar um componente, fazer um backup ou emitir um certificado, são executados no servidor, não no seu navegador. Se você fechar a página ou perder a conexão, o trabalho continua. Quando você voltar, a página mostra em que ponto ele está. Uma página que está esperando mostra movimento ou informa que você não precisa fazer nada; nunca é preciso recarregar a página para ver um resultado.

## Como pedir ajuda {#asking}

Se você não conseguir resolver um problema, escreva a quem a mensagem indica: o seu provedor, no caso de uma conta de cliente ou de usuário; o administrador do servidor, para tudo o que estiver no servidor. Envie:

- a página e o domínio, a caixa de correio ou o componente em questão;
- a frase da mensagem e o código em **Detalhes técnicos**;
- a hora em que aconteceu.

Nunca envie uma senha nem uma chave privada. O CelikPanel nunca as mostra de volta a você, e ninguém precisa delas para ajudar.

## Quando o próprio painel não responde {#panel-not-answering}

Se não for possível acessar o painel ou se ele informar que está iniciando, seus sites, e-mail, DNS, bancos de dados e tarefas agendadas continuam funcionando. São serviços comuns do servidor e não dependem do painel. Os certificados de sites novos são renovados pelo próprio servidor. Três tipos ainda precisam do CelikPanel para a renovação: o certificado do próprio painel, o certificado do servidor de e-mail e os certificados mais antigos de sites que não foram emitidos novamente. Eles não expiram de imediato, por isso uma interrupção curta não causa danos. Tente novamente em alguns minutos. Se o painel continuar inacessível, avise o administrador do servidor.
