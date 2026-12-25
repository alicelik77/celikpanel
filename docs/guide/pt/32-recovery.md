---
id: recovery
title: Noções básicas de recuperação para o administrador
roles: [admin]
topics: []
keywords: [recuperação, desconhecido, travado, não responde, verificar novamente, journalctl, reversão, ajuda]
---

Use primeiro as telas do próprio painel: elas informam o motivo, quem deve agir, o próximo passo e como o trabalho continua. Vá ao terminal somente quando uma tela pedir isso ou quando não for possível acessar o painel de forma alguma.

## Quando um resultado não é conhecido {#unknown}

"Não conhecido" não é "falhou": a resposta se perdeu, e o painel não envia a alteração novamente.

1. Clique em **Verificar novamente**. Isso só lê.
2. A página mostra se a alteração foi feita, não foi feita ou ainda está em andamento.
3. Somente se ela não foi feita, inicie-a novamente.

:::warning
Enquanto um resultado não for conhecido, não repita a alteração em outra aba, no terminal ou com um script. Duas alterações ao mesmo tempo podem deixar um estado que nenhuma das duas pretendia.
:::

## Quando o painel não responde {#not-answering}

Um aviso de que o painel não respondeu normalmente desaparece por si só, por exemplo, enquanto uma atualização o reinicia. Se ele permanecer, clique em **Verificar o acesso ao painel**. Os serviços hospedados continuam funcionando (consulte [Gerenciar o servidor sem o CelikPanel](guide:without-panel)); `sudo systemctl status celikpanel-panel celikpanel-agent` mostra se os serviços do próprio painel estão em execução.

Depois de uma atualização que não foi concluída, **Status da atualização e da recuperação** mostra o que aconteceu. Se a recuperação automática fizer uma pausa, essa tela dará o comando exato, somente leitura, para o log dela; execute esse. Consulte [Se uma atualização não for concluída](guide:panel-settings#rollback).

## Antes de alterar algo manualmente {#by-hand}

- Leia primeiro **Detalhes técnicos**; o código ali indica o problema exato.
- Altere uma coisa por vez e depois deixe a página ler o estado novamente.
- Anote o que você alterou, para quem for ajudar você.
- Nunca entregue uma senha, uma chave privada ou uma chave de licença.
