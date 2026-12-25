---
id: vpn
title: VPN: acesso seguro ao servidor
roles: [admin, reseller, customer]
topics: [vpn]
keywords: [vpn, wireguard, dispositivo, notebook, celular, túnel, qr]
---

**VPN** dá a um notebook ou celular uma conexão segura por meio da VPN WireGuard integrada ao servidor.

## Ativação (administrador) {#server}

1. Instale o WireGuard com **Instalar o WireGuard** ou em **Componentes**.
2. Clique em **Iniciar o servidor VPN**.
3. O servidor precisa aceitar a porta UDP 51820. Se o seu provedor de hospedagem tiver um firewall próprio, abra essa porta também nele.

A aba **Política do servidor** mostra as configurações fixas; elas não podem ser editadas.

## Como adicionar um dispositivo {#devices}

Cada dispositivo pertence a uma assinatura cujo plano inclui VPN.

1. Em **Dispositivos**, clique em **Adicionar dispositivo**, escolha a assinatura e digite um nome, como `work-laptop`.
2. Clique em **Criar configuração**.
3. Leia o código QR no aplicativo WireGuard ou clique em **Baixar .conf** e importe o arquivo.
4. Clique em **Já salvei — fechar**.

:::warning
A configuração é mostrada uma única vez, e a chave privada dela não é guardada. Se ela se perder, remova o dispositivo e adicione-o novamente.
:::

Remover um dispositivo corta o acesso dele imediatamente.

## Se algo não corresponder {#sync}

A lista de dispositivos mostra separadamente o estado desejado e o estado aplicado; assim, uma alteração que falhou continua visível. **Sincronizar novamente com segurança**, disponível para o administrador, aplica outra vez o estado desejado ao WireGuard. Se a VPN não fizer parte do seu plano, a página informa isso; o seu provedor pode adicioná-la.
