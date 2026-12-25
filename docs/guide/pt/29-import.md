---
id: import
title: Importação de uma conta do cPanel
roles: [admin]
topics: [import]
keywords: [importar, migrar, migração, cpanel, cpmove, arquivo compactado, mudança]
---

**Importar** traz uma conta do cPanel para o CelikPanel a partir do arquivo cpmove ou de backup dela. Ainda não é possível importar de outros painéis.

## Antes de começar {#before}

- Crie o cliente primeiro; a importação entra em uma das assinaturas dele.
- Como root, copie o arquivo compactado para este servidor, na pasta de importação indicada na página, legível somente pelo proprietário. O painel não o baixa para você.
- O domínio ainda não pode existir no CelikPanel; a importação para um domínio existente é recusada.

## As etapas {#steps}

1. **Origem:** informe o **Caminho do arquivo compactado no servidor** e clique em **Inspecionar arquivo**. A página lista o que ele contém.
2. **Prévia:** escolha a **Assinatura de destino**, o domínio a importar e o que trazer: arquivos do site, contas e encaminhamentos de e-mail, registros DNS, bancos de dados.
3. Clique em **Iniciar importação**.
4. **Resultado:** a importação foi concluída, foi concluída em parte ou o resultado dela não é conhecido.

"Em parte" lista o que não veio; traga essas partes manualmente. "Não conhecido" significa que a resposta se perdeu: olhe o domínio antes de começar novamente.

## O que não é trazido {#limits}

- As mensagens que já estão nas caixas de correio. As contas de e-mail mantêm as senhas; uma caixa de correio sem senha no arquivo compactado não é criada. Copie as mensagens antigas com [Como copiar e-mails de outro provedor](guide:mail#copy).
- Usuários de bancos de dados. Crie novos e coloque-os na configuração do site.

Depois da importação, verifique o site e mude o DNS ou os servidores de nomes do domínio para este servidor.
