---
id: mail
title: Messagerie et webmail
roles: [admin, reseller, customer]
topics: [domain.mail#mailboxes]
keywords: [e-mail, boîte mail, quota, plein, transfert, transférer, webmail, roundcube, imap, smtp, outlook, thunderbird, absence, catch-all, virus, pièce jointe]
---

Les boîtes mail appartiennent à un domaine. Ouvrez le domaine, puis sa section **Messagerie**. La section est présente quand le serveur a un service de messagerie. Si votre forfait ne comprend pas la messagerie, elle est grisée et indique qui peut l’ajouter.

## Boîtes mail {#mailboxes}

Dans **Comptes**, cliquez sur **Créer une adresse** :

1. Saisissez le **Nom d’utilisateur**, la partie avant `@`.
2. Choisissez un **Mot de passe**.
3. Saisissez la taille de la boîte mail en Go sous **Taille maximale** ; elle est de 1 Go au départ. Avec **Aucune limite**, la boîte mail peut grandir jusqu’à remplir le disque du serveur.
4. Cliquez sur **Créer**.

Chaque ligne montre ce qui est **Utilisé** dans la boîte mail et sa **Taille maximale**. À côté, vous pouvez changer le mot de passe (8 caractères ou plus), **Changer la taille maximale**, définir une réponse automatique d’absence ou supprimer la boîte mail.

## Quand une boîte mail est pleine {#full}

- À **90 %**, la boîte mail reçoit un seul message d’avertissement, en anglais et en turc.
- À **100 %**, les nouveaux e-mails sont refusés, et les expéditeurs reçoivent un avis de non-distribution indiquant que la boîte est pleine. Rien de ce qui se trouve déjà dans la boîte mail n’est perdu.

Qui doit agir : le titulaire de la boîte mail supprime d’anciens e-mails, ou vous augmentez sa taille avec **Changer la taille maximale**. Les e-mails sont aussitôt acceptés à nouveau. C’est le serveur de messagerie lui-même qui s’en charge, même quand le panneau est arrêté.

Si la section Messagerie indique que l’extension de quota de Dovecot n’est pas activée, les tailles sont enregistrées mais pas encore appliquées ; l’administrateur l’active.

## Transfert {#forwarding}

Dans **Transfert**, cliquez sur **Ajouter un transfert**, saisissez l’**Adresse transférée**, saisissez une ou plusieurs adresses sous **Transférer vers** (une par ligne, ou séparées par des espaces, des virgules ou des points-virgules ; une liste collée convient), puis cliquez sur **Enregistrer**. Avant l’enregistrement, le formulaire indique en une phrase où iront les e-mails. Une adresse peut être transférée vers 20 adresses au plus. Pour ajouter ou retirer des adresses plus tard, cliquez sur **Changer…** sur sa ligne.

Quand l’adresse transférée est aussi une boîte mail, **Conserver aussi dans la boîte mail** est coché : les e-mails restent dans la boîte mail et vont aussi vers les autres adresses. Si vous le décochez, la boîte mail ne reçoit plus d’e-mails, et le formulaire l’indique avant l’enregistrement. Le menu **Plus** d’une boîte mail contient **Transférer…**, qui ouvre le même formulaire pour cette boîte, et la ligne de la boîte mail indique où ses e-mails sont transférés. Quand une boîte mail est supprimée, son transfert reste : ses e-mails continuent d’aller vers les autres adresses jusqu’à ce que vous supprimiez le transfert.

Dans **Paramètres**, l’**Adresse fourre-tout (catch-all)** distribue dans une seule boîte mail les e-mails envoyés à tout nom inconnu de votre domaine. Elle recueille aussi du spam.

## Réponse automatique d’absence {#autoreply}

Ouvrez **Réponse automatique d’absence** de la boîte mail, cochez **Réponse automatique activée**, écrivez l’**Objet** et le **Message**, éventuellement un **Premier jour** et un **Dernier jour**, puis cliquez sur **Enregistrer**. Le serveur de messagerie envoie la réponse lui-même, à chaque expéditeur au plus une fois pendant le nombre de jours que vous fixez, et jamais aux listes de diffusion.

## Webmail {#webmail}

Le cadre **Webmail** de la section Messagerie contient **Ouvrir le webmail**. Connectez-vous avec l’adresse e-mail complète et le mot de passe de la boîte mail ; aucun compte du panneau n’est nécessaire. S’il indique que le webmail n’est pas encore disponible sur ce serveur, l’administrateur installe Roundcube. Le panneau donne alors de lui-même une adresse au webmail, comme `mail.magaza.celikpanel.net` ; l’administrateur peut la changer.

## Paramètres pour les logiciels de messagerie {#mail-programs}

**Paramètres** affiche **Configuration du logiciel de messagerie** pour Thunderbird, Outlook, Apple Mail ou un téléphone. Pour `magaza.celikpanel.net`, les valeurs sont :

| | Serveur | Port | Sécurité |
|---|---|---|---|
| Entrant (IMAP) | `mail.magaza.celikpanel.net` | 993 | SSL/TLS |
| Entrant (POP3) | `mail.magaza.celikpanel.net` | 995 | SSL/TLS |
| Sortant (SMTP) | `mail.magaza.celikpanel.net` | 587 | STARTTLS |

Le **Nom d’utilisateur** est toujours l’adresse e-mail complète, comme `bilgi@magaza.celikpanel.net`, avec le mot de passe de la boîte mail. Le serveur sortant demande la même connexion.

## Des e-mails qui arrivent dans les spams {#authentication}

**Authentification** montre SPF, DKIM et DMARC : des enregistrements qui prouvent que vos e-mails sont authentiques. Quand le DNS est servi par ce serveur, ils sont publiés pour vous. Quand il est chez un autre fournisseur, copiez les enregistrements affichés et ajoutez-les là-bas.

**État de la délivrabilité**, dans le même onglet, vérifie chaque adresse depuis laquelle le serveur envoie des e-mails, l’IPv4 et l’IPv6 séparément. Le nom inverse de l’adresse doit être le nom du serveur de messagerie, et ce nom doit ramener à l’adresse ; sinon, Gmail refuse les e-mails envoyés depuis elle. La carte indique quelle adresse est incorrecte, ce qui s’y trouve maintenant et ce qui doit y être :

- **Nom inverse :** seul l’hébergeur peut le modifier. Copiez l’adresse et le nom depuis la carte et réglez-les dans l’espace de gestion de l’hébergeur. Certains hébergeurs n’acceptent le nom qu’une fois qu’il mène à l’adresse : d’abord l’enregistrement manquant, puis le nom inverse.
- **Enregistrement AAAA manquant :** dans la zone DNS préparée par la configuration du serveur, CelikPanel ajoute cet enregistrement une fois de lui-même et ne le remet pas si vous le supprimez. Quand la zone est sur ce serveur et que l’enregistrement manque encore, un administrateur clique sur **Ajouter l’enregistrement AAAA** ; quand le DNS est ailleurs, copiez l’enregistrement et ajoutez-le là où vous gérez le DNS. Un enregistrement déjà présent n’est pas modifié.

## E-mail contenant un virus {#viruses}

Quand le serveur a un antivirus, chaque message qui entre, qui sort ou qui circule entre les boîtes mail est analysé avec ses pièces jointes ; il n’y a rien à activer ni à désactiver. Un message contenant un virus n’est pas accepté :

- un message qui vous est envoyé est refusé à l’entrée et n’arrive pas dans votre boîte mail ;
- si vous envoyez un fichier infecté, votre logiciel de messagerie indique que le serveur a refusé le message ;
- votre site envoie lui aussi ses e-mails avec le mot de passe d’une boîte mail (port 587 ou 465) ; il est donc averti que le serveur a refusé le message ;
- un e-mail créé par le serveur lui-même, comme une réponse automatique, n’est pas distribué s’il contient un virus et apparaît comme **Écarté** dans la recherche de distribution.

Le contenu d’une archive protégée par mot de passe ne peut pas être analysé. N’ouvrez pas une pièce jointe que vous n’attendiez pas, même si elle vient d’une personne que vous connaissez.

## Copier des e-mails depuis un autre fournisseur {#copy}

Quand vos e-mails sont encore chez un autre fournisseur, ce serveur peut copier les messages de chaque boîte mail de là-bas dans la boîte mail de la même adresse ici. L’ancien serveur est seulement lu : rien n’y est supprimé, modifié ni même marqué comme lu. Il vous faut le mot de passe de chaque boîte mail chez l’ancien fournisseur.

1. Dans **Comptes**, cliquez sur **Copier des e-mails depuis un autre serveur…**.
2. Saisissez le **Nom du serveur de messagerie de l’ancien hébergeur**, tel que l’indiquent ses paramètres de messagerie, par exemple `imap.example.com`, puis cliquez sur **Suivant**. Le port 993 est utilisé.
3. Chaque boîte mail du domaine a une ligne. Saisissez le **Mot de passe sur l’ancien serveur**. **Ajouter une boîte mail** ajoute une adresse qui n’existe pas encore ici ; **Coller des lignes** en accepte plusieurs à la fois, une **adresse mot de passe** par ligne, et ne conserve pas le texte collé.
4. Cliquez sur **Vérifier**. Chaque ligne indique si l’ancien serveur a accepté la connexion, combien de dossiers et de messages il contient, et s’ils tiennent dans la boîte mail d’ici. Les e-mails arrivés dans une boîte mail d’ici par un autre moyen (non copiés par cet outil) ne sont pas reconnus et peuvent apparaître deux fois.
5. La fenêtre nomme d’abord les boîtes mail qu’elle crée ici, avec le même mot de passe. Lisez **Avant de commencer**, puis cliquez sur **Lancer la copie**.

Vous pouvez fermer la fenêtre ou le navigateur : la copie continue, deux boîtes mail à la fois, et la section Messagerie montre où elle en est. **Arrêter** y met fin ; ce qui a été copié reste. Les e-mails qui arrivent sur l’ancien serveur pendant une copie peuvent attendre la copie suivante.

La première copie d’une boîte mail ne supprime rien ici. Une nouvelle copie met la boîte mail en accord avec l’ancienne : les messages supprimés sur l’ancien serveur depuis la dernière copie sont supprimés ici aussi. Les e-mails arrivés directement ici, et ce que vous avez fait ici (lu, classé dans des dossiers, supprimé), restent tels quels : un message que vous avez supprimé ici reste supprimé. Comme une nouvelle copie supprime aussi, la fenêtre nomme les boîtes mail déjà copiées et vous demande de confirmer avec **J’ai compris, copier à nouveau** avant de commencer ; sans cette réponse, le serveur ne lance pas la copie de ces boîtes mail.

:::warning
Tant que la dernière copie n’est pas faite, ne videz pas l’ancienne boîte mail sous prétexte qu’elle est copiée : une nouvelle copie supprimerait ces messages ici aussi.
:::

Ensuite :

1. Faites passer le DNS du domaine (son enregistrement MX) sur ce serveur. Les nouveaux e-mails arrivent désormais ici.
2. Après quelques jours, cliquez sur **Copier à nouveau**. Seul ce qui est arrivé entre-temps sur l’ancien serveur est copié : les e-mails que cet outil a déjà copiés ne le sont pas une deuxième fois, et ce qui a été supprimé là-bas depuis est supprimé ici aussi. Confirmez quand la fenêtre le demande. Les mots de passe sont demandés à nouveau, car ils ne sont jamais conservés.
3. Gardez l’ancien compte encore deux semaines avant de le fermer.

Quand une ligne ne peut pas continuer, elle dit pourquoi et qui doit agir. Un mot de passe erroné ou un certificat pour d’autres noms sont à corriger par vous ; une boîte mail trop petite a besoin d’une taille plus grande ; une copie interrompue est relancée et continue là où elle en était.

## Copies nocturnes des e-mails {#copies}

Chaque boîte mail est copiée chaque nuit d’elle-même, et un message supprimé peut être récupéré : voir [Copies nocturnes des e-mails](guide:mail-backups#nightly).
