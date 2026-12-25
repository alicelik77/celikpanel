---
id: getting-started
title: Primeiros passos
roles: [admin, reseller, customer]
topics: [dashboard, account#your-account, help#help]
keywords: [entrar, login, menu, primeiros passos, idioma, tema, senha, duas etapas]
---

O CelikPanel mantém seus sites, seu e-mail, seus domínios e seus bancos de dados em um servidor. Este capítulo mostra onde as coisas ficam na tela, o que a sua função permite fazer e por onde começar.

## Como entrar {#signing-in}

Abra o endereço do painel no seu navegador. Quem criou a sua conta envia a você esse endereço, o seu **Nome de usuário** e uma senha ou um link para definir uma.

- Se você ativou a verificação em duas etapas, o painel pede, depois da senha, o código de seis dígitos do seu aplicativo de autenticação.
- Se você esqueceu a senha, escolha **Esqueceu a senha?** na página de entrada. Um link de redefinição é enviado ao endereço de e-mail da sua conta.
- Cada entrada dá a este navegador uma chave de sessão, que a página do painel guarda e envia com cada solicitação; sem ela, o painel não aceita a sua sessão. A chave continua valendo ao recarregar a página e em uma nova aba, a menos que o navegador não deixe o painel guardá-la (alguns modos privados ou de proteção reforçada): nesse caso, a página de entrada informa isso, e recarregar a página, abrir uma nova aba ou fechar a aba exige entrar mais uma vez. Outro navegador, o painel em outro endereço ou porta ou a limpeza dos dados do site também exigem entrar mais uma vez.
- Se a página de entrada informar que algo entre o seu navegador e o painel removeu a chave de sessão do painel, não é possível usar o painel por esse caminho: quem administra o que está entre o seu navegador e o painel (um proxy ou um programa de segurança na frente do servidor, ou na sua própria rede ou computador) deixa passar o cabeçalho `X-CelikPanel-Session-Proof` nos dois sentidos, ou o painel é aberto diretamente, sem passar por ali. Nada foi alterado no servidor.

:::note
O CelikPanel nunca pede a sua senha por e-mail nem por telefone. Digite-a somente na página de entrada do seu próprio painel.
:::

## A tela {#the-screen}

- **O menu**, à esquerda, reúne tudo o que você gerencia, agrupado em **Hospedagem** e, para o administrador, **Servidor**. Com **Recolher o menu**, ele fica reduzido aos ícones. No celular, abra-o com o botão **Menu**, no canto superior esquerdo.
- **A página**, no centro, mostra uma coisa por vez: uma lista, um domínio, um componente.
- **O canto superior direito** tem o botão de ajuda (**?**), o idioma, a aparência do painel e o seu próprio menu, com o seu nome.

## Quem pode fazer o quê {#roles}

Cada conta tem uma função. O menu mostra só o que a sua função pode usar, e o servidor verifica novamente cada alteração, seja o que for que a tela mostre.

| Função | O que gerencia |
|---|---|
| Administrador | O servidor inteiro: componentes, segurança, atualizações, todas as contas. |
| Revendedor | Seus próprios clientes, os planos que vende e seus próprios sites. |
| Cliente | Seus próprios domínios, sites, e-mail, bancos de dados e backups, dentro do plano. |
| Usuário | Um membro da equipe adicionado por um cliente. Vê somente os domínios e as partes que o cliente abriu para ele. |

O que o seu plano inclui, por exemplo, se você pode usar SSH ou quantas caixas de correio pode criar, é definido por quem fornece a sua conta.

## Seus primeiros passos {#first-steps}

- **Administrador:** conclua a **Configuração do servidor**, confira **Componentes** e depois adicione o primeiro domínio. A tela da configuração do servidor informa o que ainda falta e por quê.
- **Revendedor:** abra **Usuários** para criar um plano e o seu primeiro cliente.
- **Cliente:** abra **Domínios**, escolha o seu domínio e veja as seções dele: **Site** para o site, **E-mail** para as caixas de correio, **Arquivos** para os arquivos do site.
- **Usuário:** abra **Domínios**. Você vê os domínios que a sua equipe abriu para você.

## Sua conta {#your-account}

O seu próprio menu, no canto superior direito, abre **Minha conta**. Ali você altera o nome de usuário, a senha e o endereço de e-mail e ativa a verificação em duas etapas. Depois de alterar o nome de usuário, é com o novo que você entra; este navegador continua conectado, e as suas outras sessões terminam. Um membro da equipe altera a senha no mesmo menu, com **Alterar senha**. **Sair** fica no fim do menu.

## Como obter ajuda {#help}

- O **?**, no canto superior direito, abre o guia na parte que explica a página em que você está.
- **Guia do usuário**, no mesmo menu, mostra todos os capítulos da sua função, com busca.
- **Fazer o tour** mostra novamente as partes principais da tela, em poucas etapas.

Quando uma tela impede você de continuar, ela informa o motivo, quem deve agir e o que fazer a seguir. [Entender um estado e obter ajuda](guide:reading-states) explica como ler essas mensagens.
