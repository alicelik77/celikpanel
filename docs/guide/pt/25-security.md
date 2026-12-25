---
id: security
title: Segurança: firewall, Fail2ban, emergências e malware
roles: [admin]
topics: [security]
keywords: [firewall, nftables, fail2ban, desbanir, auditoria, emergência, retirar, clamav, malware, quarentena, bloqueio, atualizações]
---

**Segurança** mostra o firewall, as atualizações de segurança do sistema, o Fail2ban e uma **Auditoria de segurança** somente leitura.

## Firewall {#firewall}

O firewall fecha todas as portas de entrada, exceto a do painel, a do SSH e as dos serviços em execução; instalar ou remover um serviço as altera. **Ativar** pergunta antes e é aplicado imediatamente. **Salvar para a próxima inicialização** mantém a política depois de uma reinicialização. **Desativar** devolve todas as portas ao padrão do sistema.

O SSH nunca é fechado. Se o SSH estiver instalado, mas não escutar, a ativação é recusada até que você o inicie. Sem SSH, você precisa confirmar que dependeria do console do seu provedor se perdesse o painel.

## Fail2ban e a auditoria {#fail2ban}

O Fail2ban bloqueia endereços que erram repetidamente ao entrar. **Gerenciar o Fail2ban** mostra **Jails** e **IPs banidos**, com **Desbanir**; a configuração dele pode ser lida aqui, mas ainda não editada.

A **Auditoria de segurança** verifica o firewall, a entrada por SSH, uma reinicialização pendente, as assinaturas das atualizações e o certificado do painel. Ela só lê; **Executar novamente** a repete.

## Emergência de segurança {#emergency}

PHP, Node.js, MariaDB e PostgreSQL são os programas de que os sites dos clientes dependem diretamente; por isso, só eles têm estas etapas. Quando um deles tem uma falha de segurança ainda sem correção, abra **Emergência de segurança** no fim da página dele (**Componentes**, depois **Gerenciar**) ou siga o link dele em **Emergência de segurança** nesta página. Enquanto uma emergência está aberta, a linha dele em **Componentes** informa **Emergência de segurança aberta**. São quatro etapas, da mais leve à mais forte:

1. Retirar por segurança (etapa 1): ninguém pode escolhê-lo para nada novo; os sites que o usam continuam funcionando. Isso pode ser desfeito.
2. **Parada de emergência (etapa 2)**: parado e bloqueado; os sites afetados mostram uma página de manutenção.
3. **Passar os sites para outra versão (etapa 3)**; os sites que não podem mudar são listados.
4. **Remoção de emergência (etapa 4)**: o pacote é removido. Os arquivos, os bancos de dados e as caixas de correio permanecem.

As etapas 2 a 4 listam quem é afetado e pedem um motivo, o nome digitado e a sua senha. Os clientes e os revendedores são avisados no painel e por e-mail. Depois que uma correção é instalada, **Reativar (correção instalada)** traz tudo de volta. Nenhuma etapa exclui dados de clientes.

Para os **Aplicativos de IA e automação** oferecidos na **Loja**, **Bloqueio de segurança** para imediatamente todas as instalações sem remover dados; depois de **Retirar o bloqueio**, cada titular inicia a sua novamente.

## Verificação de malware {#malware}

Instale o ClamAV em **Componentes**. A seção **Verificação de malware** de um domínio oferece **Verificar este site** e **Verificar todos os sites da assinatura**; ali, o administrador também pode marcar **Verificar todos os sites semanalmente (todas as assinaturas, com baixa prioridade)**.

Nada é excluído automaticamente. **Pôr em quarentena** separa um arquivo encontrado, **Recolocar** o devolve, e **Excluir definitivamente** só funciona a partir da quarentena. O cliente, o revendedor dele e os administradores são avisados. Com assinaturas de mais de 7 dias, "nada encontrado" não garante por completo que esteja tudo limpo.

## Verificação de vírus nos e-mails {#mail-viruses}

Onde o servidor de e-mail e o ClamAV estão instalados, cada mensagem é verificada sem que seja preciso ativar algo. A linha no topo da página do servidor de e-mail (**Componentes**, Postfix, **Gerenciar**) informa a situação atual e, quando necessário, o único passo a dar:

- **Instalar o ClamAV**: o servidor não tem antivírus. O ClamAV usa cerca de 1,1 GB de memória; ele não é recomendado em um servidor com menos de 4 GB.
- **Conectar**: o ClamAV está instalado, mas os e-mails não passam por ele, ou a verificação foi desativada manualmente no servidor.
- **Iniciar** ou **Reiniciar**: o ClamAV parou ou não responde.

O antivírus nunca impede o e-mail: quando ele para, falha ou é removido, os e-mails são entregues sem verificação, imediatamente ou depois de uma espera de no máximo quatro minutos. Enquanto o ClamAV renova as assinaturas de vírus, os e-mails esperam por ele, normalmente menos de um minuto. Quando você remove o ClamAV, o painel primeiro deixa de passar os e-mails por ele. Mensagens com mais de 25 MB e o conteúdo de arquivos compactados protegidos por senha não são verificados.

Em um servidor com menos de 8 GB de memória, o painel evita que o ClamAV use o dobro da memória enquanto as assinaturas são renovadas; um valor que você mesmo tenha escrito não é alterado.

## Atualizações do sistema {#os-updates}

**Atualizações de segurança** lista as atualizações pendentes e só lê. No Debian e no Ubuntu, **Atualizações automáticas ou manuais** mostra o único arquivo que será gravado; confirme com **Gravar o arquivo**. Isso nunca reinicia o servidor. No Arch, há um guia passo a passo.
