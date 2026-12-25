---
id: apps-wordpress
title: Aplicações, ferramentas do WordPress e verificação de malware
roles: [admin, reseller, customer]
topics: [domain.applications#catalogue, domain.security.malware#malware]
keywords: [wordpress, prestashop, nextcloud, drupal, joomla, mediawiki, instalar, plugin, atualização, cópia de teste, malware, vírus, clamav, quarentena]
---

**Aplicações**, a seção logo depois de **Site** na página de um domínio, instala uma aplicação pronta em um site PHP e tem ferramentas para o WordPress. Em um site de outro tipo, ela explica como transformá-lo em site PHP; quando a sua assinatura não inclui o instalador de aplicações, ela informa quem pode adicioná-lo. A verificação de malware fica na seção **Segurança**.

## Como instalar uma aplicação {#catalogue}

O catálogo pode ter WordPress, PrestaShop, Nextcloud, Drupal, Joomla e MediaWiki; o administrador decide quais são oferecidas. Cada uma é a versão oficial, verificada antes de ser descompactada.

Um site contém uma só aplicação, e somente um site vazio recebe uma; assim, nada seu é sobrescrito. Um site que contém só a página de boas-vindas do próprio CelikPanel conta como vazio, mesmo que tenha sido criado para arquivos estáticos e passado para PHP depois. Abaixo de cada aplicação, a página informa se este site está pronto ou o que falta:

- **Exige PHP …**: altere a versão do PHP do site em **Configurações do PHP**, na seção **Site**.
- Faltam extensões do PHP: o administrador instala os pacotes indicados.
- A pasta pública do site já contém arquivos: mova-os ou exclua-os, ou use um novo subdomínio, como `blog.magaza.celikpanel.net`.
- Não foi possível ler a pasta pública do site: o administrador do servidor verifica a pasta do site.
- Não disponível para este site: peça ao seu provedor que a ofereça.

Clique em **Instalar** e confirme. O painel cria o banco de dados e executa a configuração da própria aplicação.

Quando o site contém uma aplicação, o catálogo não é mais mostrado: a seção mostra a aplicação instalada, com as ações dela. Para instalar outra, remova-a antes, se a seção oferecer **Remover**, ou use outro domínio ou subdomínio.

## A senha do administrador, mostrada uma única vez {#password-once}

Quando a configuração termina, a página mostra **Administrador** e **Senha** da aplicação. Guarde a senha nesse momento e depois clique em **Já a salvei**: o CelikPanel não a mantém depois disso. **Abrir a administração** abre a página de entrada da aplicação. Se a página foi fechada antes que você visse a senha, **Mostrar a senha (uma vez)** a mostra mais uma vez.

O WordPress é diferente: ele abre a própria página de configuração, em que você escolhe o nome do site e o seu administrador.

## Quando a configuração não termina {#setup-failed}

- **Tentar a configuração novamente**: os arquivos estão no lugar, mas a configuração da aplicação parou. Ela continua de onde parou.
- Não se sabe o resultado (uma resposta se perdeu): clique em **Remover** para limpar e depois instale novamente.
- A instalação falhou: nada ficou no site; leia o motivo e tente novamente.

## Como remover uma aplicação {#removing}

**Remover** pede que você digite o domínio. Os arquivos da aplicação são removidos, e o site mostra a página provisória dele. O banco de dados permanece, a menos que você marque **Excluir também o banco de dados**; o mesmo vale para a pasta de dados do Nextcloud.

## Ferramentas do WordPress {#wordpress}

**Ferramentas do WordPress** aparece quando o WordPress está no site. Ali são mostrados a versão do WordPress, os plugins e os temas, com as atualizações do wordpress.org.

- **Atualizar para …** atualiza o WordPress; **Atualizar os plugins selecionados** atualiza os plugins marcados.
- Antes de cada atualização, é feito um backup. Se a atualização falhar, o site volta a ser como era.
- Se não se souber o resultado, abra o site. Se ele não funcionar, restaure na seção **Backups** o backup indicado na mensagem.
- Temas: atualize-os no painel do próprio WordPress, depois de um backup. O CelikPanel não os instala, porque o wordpress.org não publica uma soma de verificação para temas.
- **Instalar automaticamente as versões de segurança e manutenção do WordPress** verifica uma vez por dia. As versões principais continuam sendo escolha sua.

**Copiar para outro site (cópia de teste)** copia os arquivos e o banco de dados para um site PHP vazio da mesma assinatura e altera o endereço dentro deles. Escolha o **Site de destino** e clique em **Copiar**. A cópia conta nos seus limites; copiar de volta para o site no ar não é oferecido.

## Verificação de malware {#malware}

Na seção **Segurança**, **Verificação de malware** examina os arquivos do site com o ClamAV. Clique em **Verificar este site** ou **Verificar todos os sites da assinatura**. O servidor executa uma verificação por vez, com baixa prioridade; a página mostra o andamento.

Nada é excluído automaticamente. Com cada arquivo infectado, você pode usar **Pôr em quarentena**, trazê-lo de volta com **Recolocar** ou removê-lo com **Excluir definitivamente**. Depois de uma detecção, altere as senhas do site e atualize o software dele.

Se o ClamAV não estiver instalado ou ainda não tiver assinaturas, a verificação não pode ser executada; com assinaturas antigas, ela é executada, mas o resultado avisa que ameaças mais novas podem passar despercebidas. Nos dois casos, o administrador age em **Componentes**, e você inicia a verificação novamente.
