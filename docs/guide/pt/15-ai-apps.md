---
id: ai-apps
title: Aplicativos de IA e automação
roles: [admin, reseller, customer]
topics: [domain.programs.ai#ai-apps]
keywords: [ia, n8n, automação, fluxo de trabalho, open webui, retirado, bloqueio de segurança]
---

**IA e automação**, na seção **Programas** de um domínio, executa em um domínio um aplicativo como o n8n (automação de fluxos de trabalho). O aplicativo é executado com a conta do próprio site em uma sandbox fechada, escuta somente dentro do servidor e abre no endereço do domínio por HTTPS.

## Antes de instalar {#ai-apps}

A página informa o que ainda falta e quem o fornece:

- **Um site e um certificado.** Os aplicativos só abrem por HTTPS. Se o domínio ainda não tiver um certificado, obtenha um primeiro na seção **Segurança**.
- **Um subdomínio separado**, como `n8n.ajans.celikpanel.net`, é a melhor opção: o domínio mostra o aplicativo em vez do site dele. Os arquivos do site permanecem e o site volta quando o aplicativo é removido.
- **A oferta.** Nada pode ser instalado até que o administrador ofereça o aplicativo, e o seu plano precisa incluí-lo. Caso contrário, a linha informa com quem falar.
- **O servidor.** O n8n precisa do Node.js 24, que o administrador instala em Componentes → Node.js; a linha informa quando ele falta.

## Instalação {#installing}

1. Clique em **Instalar** ao lado do aplicativo.
2. Informe o **E-mail do administrador do aplicativo** e a **Senha do administrador do aplicativo** (12 a 128 caracteres). É com eles que você entra no aplicativo; assim, ninguém mais pode se apossar dele antes. O CelikPanel não guarda a senha.
3. Marque que você leu o que o aplicativo pode fazer e quais riscos permanecem e confirme.

A instalação é executada no servidor e pode levar vários minutos. Você pode fechar a página; ao voltar, ela mostra cada etapa. Se uma etapa falhar, a mensagem informa o motivo e quem deve agir; o log da instalação mostra os detalhes.

## Uso do aplicativo {#running}

**Abrir o aplicativo** o abre em uma nova aba. A linha mostra se ele está **Em execução**, **Parado** ou **Em execução, mas ainda sem resposta** e quanta memória usa. Você pode usar **Iniciar**, **Parar** e **Reiniciar** e ler o **Log** dele. **Alterar chaves** define uma nova senha de administrador ou substitui as chaves de provedores do aplicativo, quando ele as tem.

Os limites de memória, de processador e de processos são definidos pelo administrador para cada instalação. Quando uma versão do painel traz uma versão mais nova do aplicativo, **Atualizar para …** a instala ao lado da que está em execução e só muda para ela quando está pronta.

## Bloqueio de segurança {#hold}

O administrador pode pôr um aplicativo em bloqueio de segurança, por exemplo, quando um problema de segurança é publicado. Todas as instalações desse aplicativo param e não podem ser iniciadas, nem é possível fazer novas, até que o bloqueio seja retirado. Os seus dados permanecem. Retirar o bloqueio não inicia nada: inicie você mesmo o aplicativo novamente.

## Por que o n8n não está disponível por meio de um revendedor {#n8n-resellers}

A licença do n8n restringe oferecê-lo a outras pessoas como serviço hospedado. Por isso, ele está fechado para revendedores e os clientes deles, e somente os clientes do próprio administrador podem usá-lo. A linha informa isso; não há nada que você precise fazer.

## O Open WebUI foi retirado {#withdrawn}

O Open WebUI foi retirado do catálogo em 20 de novembro de 2026: ele exigia disco e memória demais para ser instalado e não pode ser executado em todos os sistemas compatíveis. Ele não pode mais ser oferecido, instalado nem atualizado. Uma instalação já existente continua em execução, informa isso no domínio dela e pode ser parada, iniciada ou removida ali.

## Como remover o aplicativo {#removing}

**Remover o aplicativo** remove o serviço e os arquivos do programa; o domínio volta a mostrar o site dele. Os dados do aplicativo (fluxos de trabalho, conversas, o banco de dados dele) permanecem na pasta dele, a menos que você marque **Excluir também os dados do aplicativo** e digite o domínio.

O aplicativo não depende do painel. É um serviço comum do sistema no servidor; a página indica o nome dele, e o proprietário do servidor pode pará-lo com `sudo systemctl stop` seguido desse nome.
