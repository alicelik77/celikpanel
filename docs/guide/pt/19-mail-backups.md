---
id: mail-backups
title: Backups de e-mail
roles: [admin, reseller, customer]
topics: [mail-backups#nightly]
keywords: [cópia noturna, mensagem excluída, recuperar, restaurar e-mails, restic, cópia remota do e-mail]
---

Os backups de uma caixa de correio são separados dos backups do site: cópias noturnas neste servidor e, depois que você a ativar, uma cópia em um local fora dele. As duas ficam na seção **E-mail** do domínio, em **Backups de e-mail**.

## Cópias noturnas do e-mail {#nightly}

Cada caixa de correio é copiada uma vez por noite por si só, a partir das 02:30 aproximadamente (horário do servidor), uma depois da outra. Não há nada para ativar. As últimas 14 noites são mantidas; o administrador pode escolher de 3 a 60 em **Backups de e-mail**, no menu Servidor. Os e-mails continuam chegando enquanto uma cópia é feita.

:::warning
As cópias ficam no mesmo servidor e no mesmo disco que os e-mails. Uma mensagem excluída pode ser recuperada; se o disco for perdido, os e-mails e essas cópias se perdem juntos. Para se proteger disso, [envie também uma cópia para outro local](#mail-remote).
:::

Uma cópia contém todas as mensagens de todas as pastas, os filtros, as configurações da caixa de correio aqui (a senha como hash, o tamanho, o encaminhamento, a resposta automática de ausência) e, quando o webmail está instalado, os contatos e as configurações dele. As cópias não contam no plano. Uma mensagem que ainda está na caixa de correio não ocupa espaço duas vezes; o espaço de uma mensagem excluída só é liberado quando a última cópia que a contém deixa de existir.

Na seção **E-mail** do domínio, **Backups de e-mail** mostra, para cada caixa de correio, quantas cópias existem, a mais nova e a mais antiga e quanto espaço ocupam. **Fazer backup agora** cria imediatamente mais uma cópia de cada caixa de correio do domínio. As três mais novas criadas assim são mantidas além das cópias noturnas. Uma caixa de correio copiada assim pode ser copiada novamente pelo botão depois de uma hora.

Quando não foi possível copiar uma caixa de correio, a linha dela informa o motivo, quem deve agir e quando haverá uma nova tentativa; as cópias anteriores permanecem. Com menos de 2 GB livres no disco, ou quando quase não há mais números de arquivo no disco, nenhuma cópia é feita, porque o e-mail pararia: as cópias mais antigas são excluídas primeiro, e as três mais novas de cada caixa de correio permanecem. O disco é verificado a cada hora. Se isso não bastar, o administrador encontra o botão **Excluir todas as cópias, exceto a mais recente…** em **Backups de e-mail** enquanto o disco estiver quase cheio. Só excluir e-mails não libera espaço enquanto uma cópia ainda os contiver.

Quando uma caixa de correio ou um domínio é excluído, as cópias noturnas são mantidas por 30 dias, como os e-mails, em **Manutenção**, **Restos de exclusões**.

## Uma cópia remota do e-mail {#mail-remote}

Em **Backups de e-mail**, clique em **Adicionar local remoto…**, marque **Enviar uma cópia dos e-mails deste domínio para um local remoto**, escolha o local e quantas cópias manter e salve. Os locais são os mesmos dos [backups do site](guide:backups#remote). O administrador pode ativar isso para todos os domínios em **Backups de e-mail**, no menu Servidor.

Uma vez por dia, depois da noite, a cópia noturna mais nova de cada caixa de correio é enviada, uma caixa de correio depois da outra. Na primeira vez, tudo é enviado; depois, somente o que é novo. **Enviar agora** faz isso imediatamente.

:::warning
As cópias são criptografadas com a frase secreta do local antes de saírem deste servidor. Sem ela, ninguém pode abri-las, e nós também não. Clique em **Mostrar a frase secreta…** antes da primeira cópia e anote-a fora deste servidor.
:::

- **O que faz o trabalho.** O programa `restic`, dos pacotes do próprio sistema. Ele é instalado quando a cópia remota é ativada pela primeira vez e precisa do Debian 13, do Ubuntu 26.04 ou de versões posteriores. Se ele for removido, somente a cópia remota para, até que o administrador clique em **Instalar novamente**.
- **O que é mantido.** As cópias diárias e semanais que você definir. Uma cópia mais antiga só é excluída depois que uma mais nova chegou e se confirmou que as cópias estão íntegras. Uma vez por semana, uma parte das cópias é lida de volta como verificação. Quando o administrador também envia estes e-mails para o mesmo local, vale o maior número de cada tipo.
- **Um agendamento que já existia antes** não começa a enviar e-mails por si só: **Backups de e-mail** pergunta uma vez, informando o tamanho.
- **Quando algo está errado.** A linha da caixa de correio informa o motivo e o próximo passo. Quando a conexão cai durante um envio, as cópias de lá são verificadas antes que a caixa de correio volte a contar como atualizada. Uma caixa de correio sem uma nova cópia lá há dois dias também aparece em **Problemas atuais**.
- **Um repositório que desapareceu ou está danificado.** O CelikPanel nunca inicia um novo por si só: recoloque-o ou clique em **Iniciar novo repositório…**. Quando somente o arquivo de configurações dele está vazio, o que acontece se o local fica sem energia durante a gravação, o botão é **Excluir lá e recomeçar…**: esse repositório é excluído depois da sua confirmação, e a caixa de correio é enviada mais uma vez.
- **Um servidor clonado.** Uma cópia deste servidor envia para o mesmo repositório que este. O CelikPanel vê lá cópias que este servidor não enviou, não exclui nenhuma cópia mais antiga e informa isso, enquanto o envio continua. O administrador clica então em **Este servidor continua lá…**, quando o outro não envia mais, ou em **Iniciar novo repositório…**, quando os dois continuam. A mesma linha pode aparecer depois que o servidor volta a um estado anterior.
- **Cópias que ficam lá.** Quando uma caixa de correio é excluída ou os e-mails dela vão para outro local, as cópias permanecem até que você clique em **Excluir lá…**. Quando outro local cadastrado leva ao mesmo armazenamento, ou outro servidor enviou algumas delas, o botão é **Tirar da lista…**: somente a linha sai, nada é excluído lá.

## Como recuperar e-mails {#bring-back}

Na seção **E-mail** do domínio, em **Backups de e-mail**, clique em **Recuperar e-mails…**.

1. Escolha a caixa de correio, ou todas as caixas de correio do domínio, e uma cópia de um dia em que a mensagem ainda estava lá. Quando também há uma cópia remota, escolha em **Onde estão as cópias** se ela vem deste servidor ou do local remoto.
2. Clique em **Mostrar o que falta**. A página compara a cópia com a caixa de correio e lista, pasta por pasta, as mensagens que estão na cópia e não estão mais na caixa de correio, com remetente, assunto e data. O texto de uma mensagem não é mostrado, e cada consulta fica registrada no log de atividades.
3. Marque mensagens, pastas inteiras ou tudo e clique em **Recolocar**.

Uma mensagem volta para a pasta em que estava, com a data e as marcações dela; uma pasta que foi excluída é criada novamente. Nada do que está na caixa de correio é alterado, substituído ou excluído, e uma mensagem que já está lá não é trazida uma segunda vez; assim, clicar duas vezes não duplica nada. De um local remoto, só é buscado o que falta na caixa de correio, e somente enquanto cerca de 3 GB do disco continuarem livres. Uma mensagem conta como presente quando está em qualquer pasta da caixa de correio, também na **Lixeira**: procure primeiro ali quando a lista não a mostrar.

Você pode sair da página enquanto os e-mails voltam ou parar a recuperação; o que já voltou permanece. As mensagens precisam caber no limite de tamanho da caixa de correio, com uma pequena parte livre para novos e-mails, e 2 GB do disco continuam livres. Um programa de e-mail as mostra na próxima vez que ler a caixa de correio.

Quem pode gerenciar o e-mail do domínio e os backups dele pode recuperar e-mails; um membro da equipe precisa das duas permissões de gerenciar. O servidor precisa do Dovecot 2.4 (Debian 13, Ubuntu 26.04 ou posterior). Em um sistema mais antigo, as cópias noturnas também são feitas, e o administrador retira mensagens de uma cópia com [comandos](guide:without-panel#mail-copies).

Como o administrador do servidor retira uma mensagem de uma cópia sem o painel está em [Gerenciar o servidor sem o CelikPanel](guide:without-panel#mail-copies).
