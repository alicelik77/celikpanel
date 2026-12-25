---
id: limits
title: Limites e suspensão
roles: [reseller, customer]
topics: []
keywords: [limite, cota, tráfego, largura de banda, disco, cheio, suspenso, plano, mudança de plano, 80%, 100%]
---

O seu plano define quanto você pode usar: domínios, caixas de correio, bancos de dados, espaço em disco e tráfego mensal. Este capítulo explica o que acontece quando um limite é atingido, quem deve agir e como tudo volta a abrir. Nada é excluído por causa de um limite.

## Onde ver o seu uso {#my-plan}

**Meu plano**, em **Início** e em **Minha conta**, mostra cada limite como usado e permitido, o disco dividido em arquivos dos sites, e-mails e bancos de dados, e o **Tráfego deste mês**. Com 80% e com 100%, você, o seu provedor e o administrador recebem um aviso em **Avisos de tráfego e de disco**.

## Tráfego {#traffic}

O tráfego é o que os seus sites enviam aos visitantes em um mês do calendário. Ele é contado a cada 5 minutos; por isso, um site pode ultrapassar o limite pelo que envia nesse intervalo.

Quando o tráfego do mês se esgota:

- somente os sites mostram "limite de tráfego atingido";
- o e-mail, os bancos de dados e o acesso a arquivos continuam funcionando;
- os sites voltam a abrir por si sós no dia 1º do próximo mês ou alguns minutos depois que o seu provedor aumentar o limite.

Se o seu provedor for um revendedor, os seus sites também podem fechar quando o tráfego compartilhado do revendedor se esgotar; o aviso informa isso.

## Espaço em disco {#disk}

O uso de disco conta os arquivos dos sites, os e-mails e os bancos de dados e é medido de tempos em tempos, em intervalos de algumas horas. Os backups não são contados.

Quando o disco está cheio:

- nada novo pode ser criado: nenhum domínio, caixa de correio, banco de dados, aplicação, backup manual nem restauração;
- os envios param: o gerenciador de arquivos os recusa, FTP e SFTP passam a permitir somente leitura (baixar continua funcionando), e os sites PHP não aceitam arquivos enviados;
- os sites continuam funcionando, e os e-mails são entregues enquanto cada caixa de correio tiver espaço.

Quem deve agir: você exclui arquivos, e-mails ou bancos de dados de que não precisa mais ou pede um plano maior. Tudo volta a abrir por si só depois da próxima medição abaixo do limite, em algumas horas.

Se o uso continuar acima do limite, um aviso é enviado depois de 5 dias, e, depois de 7 dias, a assinatura é suspensa.

## Quando a sua assinatura está suspensa {#suspended}

Uma assinatura suspensa mostra uma única tela depois que você entra: **Sua assinatura está suspensa**. Seus sites, e-mail, bancos de dados e outros serviços estão desativados. Nada foi excluído.

A tela informa:

- **Motivo:** o motivo escrito pelo seu provedor, ou que o disco ficou acima do limite por 7 dias, ou que a data de término da assinatura passou;
- **Quem pode mudar isso:** o seu revendedor ou o administrador do servidor;
- **O que fazer:** entre em contato e peça que a reative;
- **Como continua:** depois que ela for reativada, entre novamente ou recarregue a página.

Uma suspensão por espaço em disco termina por si só quando uma medição fica abaixo do limite. O seu provedor aumenta o limite ou reativa a assinatura para dar a você mais 7 dias para liberar espaço.

## Resumo {#summary}

| Atingido | O que para | Volta a abrir |
|---|---|---|
| Tráfego 100% | Somente os sites | No dia 1º ou alguns minutos depois que o limite for aumentado |
| Disco 100% | Itens novos e envios | Por si só, algumas horas depois de ficar abaixo do limite |
| Disco acima do limite por 7 dias | Todos os serviços (suspensão) | Quando o uso ficar abaixo do limite ou o seu provedor reativar a assinatura |
| Caixa de correio cheia | Novos e-mails para essa caixa de correio | Assim que houver espaço ([detalhes](guide:mail#full)) |
