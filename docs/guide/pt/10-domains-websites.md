---
id: domains-websites
title: Domínios e sites
roles: [admin, reseller, customer]
topics: [domains#domain-list, domain.overview#overview, domain.site#hosting, domain.programs#programs, domain.security#https]
keywords: [domínio, site, redirecionamento, encaminhamento, subdomínio, versão do php, certificado, https, ssl, lets encrypt, servidores de nomes, estático, node.js, vírus, clamd, envio]
---

Tudo o que você hospeda fica em um domínio: o site, o e-mail, os bancos de dados e o DNS dele. Este capítulo explica como adicionar um domínio, a página dele, as configurações do site e o certificado.

## A lista de domínios {#domain-list}

**Domínios**, no menu, lista os seus domínios com o tipo, o uso de disco, o tráfego e o status. Escolha um domínio, ou **Gerenciar**, para abrir a página dele. **Abrir site** abre o site; **Excluir** remove definitivamente o domínio com o site e os e-mails, depois que você digita o nome dele; a pergunta lista o que é excluído e o que fica. Os bancos de dados dele permanecem no servidor de banco de dados, mas saem do painel; se eles também devem ser excluídos, exclua-os antes. Faça primeiro um backup (consulte [Backups](guide:backups#backups)).

## Como adicionar um domínio {#adding}

1. Clique em **Adicionar domínio**.
2. Digite o **Nome do domínio** sem `www`, por exemplo, `magaza.celikpanel.net`. Um subdomínio é adicionado da mesma maneira: `blog.magaza.celikpanel.net`.
3. Em **Para que serve este domínio?**, escolha **Site**; **Encaminhamento**, se o domínio só leva os visitantes a outro endereço, e então informe a **URL de destino** e escolha o **Tipo de redirecionamento** (301 ou 302); ou **Somente DNS (sem site)**, se o site estiver hospedado em outro lugar. Um domínio de encaminhamento pode se tornar um site mais tarde em **Tipo de site**.
4. Deixe **Ativar SSL (Let’s Encrypt)** marcado se o domínio já aponta para este servidor.
5. Clique em **Criar domínio**.

Se você pediu um certificado, a janela espera por ele, no máximo cerca de um minuto. Deixe-a aberta; nada é enviado duas vezes. Se não for possível emitir o certificado, o site é criado mesmo assim e funciona sem HTTPS; solicite-o mais tarde como descrito em [Certificados e HTTPS](#https).

## A visão geral {#overview}

A página de um domínio tem uma linha de seções: **Visão geral**, **Site**, **Aplicações**, **Programas**, **Arquivos**, **E-mail**, **Bancos de dados**, **Domínio e DNS**, **Segurança**, **Backups** e **Avançado**. Você vê somente as seções que se aplicam ao domínio e a você. Uma seção com várias partes as lista em **Nesta página**. Uma seção que o seu plano não inclui continua no lugar, esmaecida e com um cadeado; ela informa quem pode adicioná-la.

A linha abaixo do nome do domínio mostra **Tipo**, **Versão do PHP**, **SSL**, **Uso de disco** e **Tráfego** deste mês.

**Conexão deste domínio**, em **Visão geral** e em **Domínio e DNS**, informa se o nome aponta para este servidor. Enquanto não apontar, nada hospedado aqui responde por ele. São oferecidos dois caminhos; informe os valores na empresa em que você comprou o domínio:

- **Caminho A** entrega o DNS aos servidores de nomes deste servidor. Os registros de e-mail e os certificados passam então a ser gerenciados para você.
- **Caminho B** mantém o DNS no seu provedor atual; você adiciona somente os registros de endereço mostrados.

Uma alteração no registrador pode levar de alguns minutos a várias horas para se propagar. O cartão verifica novamente por si só a cada meio minuto, durante 30 minutos; **Verificar novamente** verifica imediatamente. Não altere os registros de novo enquanto ele informar que a alteração está se propagando.

## Configurações do site {#hosting}

A seção **Site** reúne o que o site é e como os visitantes chegam a ele:

- **Tipo de site**: o **Tipo de projeto**: **PHP**, **Estático**, **Node.js**, **Proxy reverso** ou **Encaminhamento**. Escolha um e clique em **Aplicar**.
- **Configurações do PHP**, abaixo, e **Redirecionamentos**, se o seu plano os incluir.

As aplicações prontas, como o WordPress, ficam na seção **Aplicações**, logo depois de **Site** (consulte [Aplicações](guide:apps-wordpress#catalogue)). Um programa que você envia e os aplicativos de IA e automação ficam na seção **Programas** (consulte [Programas](#programs)).

A parte **Nomes** de **Domínio e DNS** reúne **Raiz do site (document root)**, **Redirecionar para www** e **Aliases do domínio**, nomes adicionais que mostram o mesmo site. A raiz do site é mostrada como os seus acessos por FTP, SFTP e SSH a veem, por exemplo, `/example.com/public_html`. Ela pertence ao site e não muda. **Pastas protegidas** fica em **Segurança**.

### Versão do PHP {#php}

Um site novo começa como site estático. Para usar PHP, vá a **Tipo de site** na seção **Site**, escolha **PHP**, selecione uma versão e clique em **Aplicar**. Para mudar a versão mais tarde, vá a **Configurações do PHP** na mesma seção, escolha-a em **Versão do PHP** e clique em **Aplicar**. Só aparecem as versões instaladas no servidor; se faltar o **PHP-FPM**, o administrador o instala em **Componentes**.

## Programas {#programs}

A seção **Programas** aparece quando o seu plano inclui programas ou aplicativos de IA, ou quando o site já executa um. Ela contém **Programas e aplicativos Python**, para um programa que você mesmo compilou ou um aplicativo web em Python, e **IA e automação** (consulte [Aplicativos de IA e automação](guide:ai-apps#ai-apps)). O programa ou o aplicativo passa então a responder pelo domínio por HTTPS; ao removê-lo, o site volta ao tipo que tinha. Um domínio executa um deles por vez, e um site Node.js, nenhum; por isso, ali a seção mostra somente o que o site já executa ou não aparece.

## Verificação de vírus nos arquivos enviados {#program-scan}

Um programa que recebe arquivos de visitantes pode consultar o verificador de vírus deste servidor sobre eles. Marque **Este programa pode pedir a verificação de vírus dos arquivos enviados** abaixo do programa e clique em **Salvar**; em um site Node.js, a opção fica abaixo das variáveis de ambiente. Ela fica desativada até que você a marque. Ao salvar, um programa em execução é reiniciado.

É o próprio programa que faz a consulta, e ele decide o que acontece com um arquivo com vírus. O painel informa a ele o endereço do verificador na variável `CLAMD_SOCKET`; se você mesmo definir essa variável, a sua permanece. O endereço usa o protocolo do clamd, para o qual há uma biblioteca pronta na maioria das linguagens: `PING`, `VERSION` e `INSTREAM`, com arquivos de até 25 MB. O seu programa também deve saber o que fazer quando a resposta for um erro, porque o servidor pode não ter um verificador ou ele pode estar iniciando.

- A permissão vale para tudo o que é executado com a conta do site: o programa, o PHP e as tarefas agendadas dele. Outros sites não podem usá-la.
- Ela permanece quando você instala o programa novamente e deixa de existir quando o site é excluído. Restaurar um backup do site não a altera; um site criado de novo começa com ela desativada.
- Sem a permissão, o servidor recusa a conexão do programa (“permission denied”), e o arquivo não é verificado. Faça o seu programa tratar isso, e toda resposta que termine em `ERROR`, como “não verificado”, nunca como “limpo”.
- Se o servidor não tiver um verificador de vírus, a página informa isso. O programa funciona normalmente; a verificação passa a valer por si só quando o administrador instalar o ClamAV.

## Certificados e HTTPS {#https}

Abra **Segurança**; a primeira parte é **Certificado (HTTPS)**:

1. Em **Certificado gratuito (ACME)**, confira o **Endereço de e-mail** e mantenha **Ativar renovação automática** marcado.
2. Clique em **Obter certificado**.

A autoridade certificadora precisa alcançar o domínio neste servidor; por isso, conclua antes **Conexão deste domínio**. Um certificado gratuito se renova por si só. **Certificado próprio** aceita um certificado que você comprou: cole o **Certificado (PEM)** e a **Chave privada (PEM)** e clique em **Enviar certificado**.

**Forçar HTTPS** leva todos os visitantes para `https://`. Ative **Ativar HSTS** somente quando o HTTPS estiver funcionando de forma definitiva.

Se **SSL** mostrar **Configurado — exige atenção**, o certificado existe, mas o servidor web ou o servidor de e-mail ainda não o usa. Abra **Segurança** e clique em **Tentar a ativação novamente**.
