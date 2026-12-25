---
id: plans-rights
title: Planos, permissões e o que é oferecido
roles: [admin, reseller]
topics: [store]
keywords: [plano, permissões, direitos, cota, limite, ilimitado, disco, tráfego, oferecer, loja]
---

O que uma conta pode usar depende de quatro camadas: o que está instalado, o que o administrador oferece, o que o revendedor tem e o que a conta tem. É o servidor que faz valer isso; as telas ocultam o que uma conta não pode usar.

## Permissões {#rights}

- **Quantidades:** clientes (de um revendedor), domínios, bancos de dados, caixas de correio, disco e tráfego mensal. `0` significa **Ilimitado**.
- **Tarefas permitidas:** por exemplo, **Editar registros DNS**, **Linha de comando (SSH)**, **VPN**.
- **Software:** versões do PHP e do Node.js, servidores de banco de dados, webmail, aplicações.

Retirar uma permissão mantém o que já está em execução; não é possível criar nada novo desse tipo.

## Oferecidos {#offered}

Em **Usuários**, a aba **Oferecidos** do administrador marca cada permissão e cada programa instalado como **Oferecida** ou **Oculto**. Aplicações como o WordPress ficam em **Aplicações (instalador de aplicações)**. Os planos integrados **Ilimitado** acompanham isso imediatamente.

## Planos {#plans}

**Planos de clientes** e, para o administrador, **Planos de revendedor**: clique em **Adicionar plano**, dê um **Nome do plano**, defina as partes dele e clique em **Salvar**. Uma edição que retira algo mostra antes as contas que seguem o plano. **Ilimitado** e **Revendedor ilimitado** são integrados e não podem ser editados.

O painel vem com seis **planos prontos**, que você pode usar, editar, renomear ou excluir: **Inicial**, **Padrão** e **Pro** para clientes, **Revendedor Inicial**, **Revendedor Padrão** e **Revendedor Pro** para revendedores. Enquanto a lista mostra **Pronto** em um plano, ele dá tudo o que é oferecido, também o que você instalar mais tarde, exceto SSH, VPN, sites de proxy reverso, aplicações Python, os programas próprios da conta e os aplicativos de IA e automação. O seu primeiro **Salvar** o transforma em um plano comum, com as opções marcadas que você vê. Um plano excluído não volta.

**Permissões**, na linha de uma conta, oferece **Ilimitado**, **Um plano** ou **Personalizado**. Alterar um item de uma conta que segue um plano a torna **Personalizado**, depois de uma confirmação. **Data de término** suspende a assinatura nesse dia.

## Como revendedor {#reseller}

- Você só pode restringir. Os itens fora das suas permissões aparecem esmaecidos; o administrador pode adicioná-los.
- **Ilimitado** para o seu cliente significa tudo o que há nas suas próprias permissões.
- A sua **Cota** limita o que todos os seus clientes usam de fato em conjunto, seja o que for que os seus planos distribuam. **Meu plano** mostra **Sua cota de revendedor**, com um aviso com 80% e com 100%.

## Uso real {#usage}

**Meu plano** mostra cada medidor. O disco conta os arquivos dos sites, os e-mails e os bancos de dados; o tráfego é contado por mês, com alguns minutos de atraso.

| No limite | O que acontece |
|---|---|
| Uma quantidade | Novos itens desse tipo são recusados. |
| Tráfego | Somente os sites param, até o dia 1º ou até que o limite seja aumentado. O e-mail e os arquivos continuam funcionando. |
| Disco | Nada novo é criado e os envios param. Depois de 7 dias, a assinatura é suspensa; ela volta por si só quando fica abaixo do limite. |

Os avisos com 80% e com 100% chegam ao cliente, ao revendedor dele e ao administrador.

## Loja {#store}

**Loja** concede permissões de produtos a uma assinatura com **Conceder acesso** e **Remover acesso**; ela não instala nada. Em **Gerenciamento do catálogo**, o administrador oferece os **Aplicativos de IA e automação** depois de ler os riscos deles.
