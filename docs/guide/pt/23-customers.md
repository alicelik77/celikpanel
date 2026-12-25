---
id: customers
title: Clientes e assinaturas
roles: [admin, reseller]
topics: [users]
keywords: [conta, cliente, revendedor, convite, suspender, bloquear, transferir, excluir, entrar como]
---

**Usuários** reúne as contas que você gerencia: revendedores e clientes, para o administrador; clientes, para um revendedor.

## Como criar uma conta {#create}

Clique em **Adicionar conta**, preencha **Nome de usuário**, **E-mail** e **Função** e uma **Senha** ou marque **Enviar um convite em vez de definir uma senha** (válido por 7 dias). **Permissões** começa em **Ilimitado**; escolha ali um plano ou permissões personalizadas (consulte [Planos e permissões](guide:plans-rights#plans)). Clique em **Criar**.

## Bloquear ou suspender {#suspend}

| Botão | O que para |
|---|---|
| **Bloquear a entrada** | Somente a entrada no painel. Os sites e o e-mail continuam funcionando. |
| **Suspender serviços** | Os sites mostram que estão suspensos; os e-mails são retidos para que os remetentes tentem novamente; a entrada nas caixas de correio, os bancos de dados, a VPN, as tarefas agendadas e o acesso a arquivos param. |

A suspensão pede um motivo, que o titular vê, e suspender um revendedor suspende os clientes dele. Nada é excluído; **Reativar serviços** restaura exatamente o que estava em execução. Uma data de término ou 7 dias acima do limite de disco também causam a suspensão; a causada pelo disco termina por si só abaixo do limite.

## Como transferir uma assinatura {#transfer}

**Transferir uma assinatura**: escolha o **Novo titular**, clique em **Revisar a transferência** e depois em **Transferir**. Mantenha **Alterar todas as senhas e chaves** marcado, para que o titular anterior não fique com nenhum acesso. As permissões e a cota de quem recebe são verificadas antes.

O administrador transfere entre quaisquer contas; um revendedor, entre os próprios clientes. O pedido que um cliente faz com **Solicitar uma transferência** chega em **Solicitações de transferência**.

## Exclusão {#delete}

**Excluir** só funciona quando a conta não contém nada ativo; caso contrário, o painel indica o que resta. A aba **Excluíveis** lista as assinaturas suspensas e o que elas ainda contêm. Exclua primeiro os domínios e os bancos de dados delas.

:::warning
Excluir um domínio não pode ser desfeito. Faça antes um backup ou, em vez disso, suspenda.
:::

**Entrar como** abre o painel como esse cliente, para vocês examinarem juntos um problema. O log de auditoria registra isso com os dois nomes.

**Alterar nome de usuário** dá ao cliente um novo nome para entrar. O nome antigo não permite mais entrar, e as sessões abertas do cliente terminam; informe a ele o novo nome de usuário.
