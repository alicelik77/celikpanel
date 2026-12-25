---
id: files-access
title: Arquivos: gerenciador de arquivos, FTP, SFTP e SSH
roles: [admin, reseller, customer]
topics: [domain.files#file-manager, domain.files.access#ftp-sftp]
keywords: [ftp, sftp, ssh, filezilla, enviar, baixar, upload, download, public_html, chave, linha de comando, terminal]
---

Há três maneiras de acessar os arquivos do seu site: o gerenciador de arquivos do painel, um programa como o FileZilla por FTP ou SFTP e uma linha de comando por SSH. Cada uma vê somente a pasta do seu próprio site; o restante do servidor fica fechado.

## Onde encontrar {#where}

Abra **Domínios**, escolha o domínio e abra a seção **Arquivos** dele. Ela tem duas partes:

- **Gerenciador de arquivos** trabalha com os arquivos no navegador.
- **FTP, SFTP e SSH** ativa o acesso de fora e mostra como se conectar.

Os arquivos do seu site ficam na pasta `public_html`. Um membro da equipe (usuário) vê o gerenciador de arquivos se o cliente o abriu para ele, mas nunca **FTP, SFTP e SSH**.

## O gerenciador de arquivos {#file-manager}

O **Gerenciador de arquivos** lista as pastas e os arquivos do site. Com ele, você pode:

- abrir uma pasta e voltar com **Subir um nível**;
- **Enviar** arquivos do seu computador (um arquivo por vez, até 10 MB; os maiores, por SFTP);
- criar com **Nova pasta** ou **Novo arquivo**;
- **Editar** um arquivo de texto de até 1 MB, como um arquivo de configuração, e salvá-lo;
- **Baixar** ou **Excluir** um arquivo.

Imagens, arquivos compactados e outros arquivos binários podem ser enviados e baixados, mas não editados no painel. Para muitos arquivos de uma vez, FTP ou SFTP é mais rápido.

:::warning
Um arquivo excluído não volta. Antes de alterar ou excluir algo importante, baixe uma cópia ou faça um backup na seção **Backups** da página do domínio.
:::

## FTP e SFTP {#ftp-sftp}

No topo de **FTP, SFTP e SSH**, o bloco **Dados de conexão** mostra tudo o que um programa precisa, mesmo enquanto o acesso está fechado: se o acesso está aberto, o nome de usuário, se há uma senha definida (nunca a própria senha), o servidor e a porta SFTP, o servidor e a porta FTP e a pasta inicial. Cada valor tem o seu próprio botão **Copiar**. Quando o FTP não está instalado no servidor, a linha do FTP informa isso; nesse caso, use SFTP.

Para abrir o acesso, no formulário abaixo do bloco:

1. Ative **Acesso a arquivos (FTP e SFTP)**.
2. Em **Senha de**, seguido do seu nome de usuário, escolha uma senha de 8 a 128 caracteres ou adicione uma chave SSH (consulte [Chaves SSH](#keys)).
3. Clique em **Revisar a alteração**. O painel lista, em frases simples, o que vai mudar no servidor.
4. Clique em **Aplicar a alteração**. Depois, conecte-se com os dados mostrados no topo dessa parte.

A pasta própria do seu site tem o nome do seu domínio, por exemplo, `/magaza.celikpanel.net`: os arquivos que o servidor web mostra ficam em `public_html`, dentro dela, e os arquivos de um programa ficam em `app/bin`. O SFTP a abre por si só. O FTP, e o SFTP de um site com a linha de comando, abrem a pasta superior `/`, em que a pasta do seu site aparece na lista (com a linha de comando, a pasta inicial mostrada é `/`): abra-a ali ou salve-a no seu programa como a pasta remota padrão. A caixa **Conectar-se com o FileZilla**, abaixo, mostra os mesmos valores passo a passo. O FTP é sempre criptografado (FTP sobre TLS); FTP sem criptografia não é oferecido. O SFTP usa o mesmo nome de usuário e a mesma senha.

O CelikPanel não guarda a sua senha e não pode mostrá-la novamente. Se você a esquecer, defina uma nova no mesmo lugar.

:::note
Na primeira vez que você se conectar por FTP, o FileZilla poderá perguntar se deve confiar no certificado do servidor. Confie somente se a impressão digital SHA-256 for a mostrada em **FTP, SFTP e SSH**.
:::

## Chaves SSH {#keys}

Uma chave é mais segura que uma senha. Em **Chaves SSH**, cole uma chave pública, isto é, o conteúdo do seu arquivo `.pub`, por exemplo:

```
ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA… you@laptop
```

Nunca cole a chave privada, o arquivo sem `.pub`. Alguns servidores aceitam somente chaves para SFTP e SSH; **FTP, SFTP e SSH** informa quando é o caso, e o FTP continua usando a senha.

## A linha de comando (SSH) {#ssh}

**Linha de comando (SSH)** abre um terminal fechado na pasta do seu site, só com ferramentas básicas para arquivos. Ative-a somente se precisar, da mesma maneira que o acesso a arquivos: marque-a e depois use **Revisar a alteração** e **Aplicar a alteração**. Conecte-se com o mesmo nome de usuário e a sua senha ou chave:

```
ssh -p 22 user@magaza.celikpanel.net
```

Use o host, a porta e o nome de usuário mostrados em **FTP, SFTP e SSH**; eles podem ser diferentes deste exemplo. Se **Linha de comando (SSH)** não fizer parte do plano da sua assinatura, a página informa isso. O acesso a arquivos não é afetado, e o seu provedor pode adicioná-la.

## Quando ainda não é possível ativar o SSH {#ssh-tools}

A linha de comando usa as ferramentas do servidor. Se faltarem algumas, **FTP, SFTP e SSH** informa quais, e a opção de SSH fica oculta até que elas estejam lá. Enquanto isso, FTP e SFTP continuam funcionando.

- **Clientes:** o administrador do servidor precisa instalar as ferramentas. Fale com o seu provedor; a opção aparece ali quando elas estiverem instaladas.
- **O administrador** vê as ferramentas que faltam, com os nomes oficiais dos pacotes, e um botão **Instalar as ferramentas**. A opção aparece assim que elas são instaladas.

Uma conta que já tinha a linha de comando a mantém nesse meio-tempo, sem as ferramentas que faltam.

## Mensagens comuns {#messages}

| A página informa | O que fazer |
|---|---|
| O acesso a arquivos não faz parte do plano desta assinatura | Use o gerenciador de arquivos ou peça ao seu provedor que adicione o acesso a arquivos. |
| Esta assinatura não está ativa | Por enquanto, só é possível fechar o acesso. O seu provedor renova a assinatura. |
| Este servidor aceita somente chaves SSH | Adicione uma chave em **Chaves SSH**. O FTP continua usando a sua senha. |
| O FTP não está instalado neste servidor | Use SFTP; ele funciona com o mesmo nome de usuário e a mesma senha. |
| Este domínio não tem arquivos de site | Primeiro, dê um site ao domínio na seção **Site** dele. |

Qualquer outra mensagem se lê como explica [Entender um estado e obter ajuda](guide:reading-states#problem): ela informa quem deve agir e o que fazer a seguir.
