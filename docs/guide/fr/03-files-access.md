---
id: files-access
title: Fichiers : gestionnaire de fichiers, FTP, SFTP et SSH
roles: [admin, reseller, customer]
topics: [domain.files#file-manager, domain.files.access#ftp-sftp]
keywords: [ftp, sftp, ssh, filezilla, téléverser, télécharger, public_html, clé, ligne de commande, terminal]
---

Il y a trois façons d’accéder aux fichiers de votre site : le gestionnaire de fichiers du panneau, un programme comme FileZilla par FTP ou SFTP, et une ligne de commande par SSH. Chacune ne voit que le dossier de votre propre site ; le reste du serveur reste fermé.

## Où les trouver {#where}

Ouvrez **Domaines**, choisissez le domaine et ouvrez sa section **Fichiers**. Elle a deux parties :

- **Gestionnaire de fichiers** travaille sur les fichiers dans le navigateur.
- **FTP, SFTP et SSH** active l’accès depuis l’extérieur et montre comment se connecter.

Les fichiers de votre site web se trouvent dans le dossier `public_html`. Un membre de l’équipe (utilisateur) voit le gestionnaire de fichiers si le client le lui a ouvert, mais jamais **FTP, SFTP et SSH**.

## Le gestionnaire de fichiers {#file-manager}

Le **Gestionnaire de fichiers** affiche les dossiers et les fichiers du site. Il vous permet de :

- ouvrir un dossier, et revenir en arrière avec **Remonter** ;
- **Téléverser** des fichiers depuis votre ordinateur (un fichier à la fois, jusqu’à 10 Mo ; les plus gros par SFTP) ;
- créer un **Nouveau dossier** ou un **Nouveau fichier** ;
- **Modifier** un fichier texte de 1 Mo au plus, comme un fichier de configuration, et l’enregistrer ;
- **Télécharger** ou **Supprimer** un fichier.

Les images, les archives et les autres fichiers binaires peuvent être téléversés et téléchargés, mais pas modifiés dans le panneau. Pour beaucoup de fichiers à la fois, le FTP ou le SFTP est plus rapide.

:::warning
Un fichier supprimé est perdu. Avant de modifier ou de supprimer quelque chose d’important, téléchargez-en une copie, ou faites une sauvegarde dans la section **Sauvegardes** de la page du domaine.
:::

## FTP et SFTP {#ftp-sftp}

En haut de **FTP, SFTP et SSH**, le bloc **Informations de connexion** montre tout ce dont un programme a besoin, même quand l’accès est encore fermé : si l’accès est ouvert, le nom d’utilisateur, si un mot de passe est défini (jamais le mot de passe lui-même), le serveur et le port SFTP, le serveur et le port FTP, et le dossier de départ. Chaque valeur a son propre bouton **Copier**. Si le FTP n’est pas installé sur le serveur, la ligne FTP l’indique ; utilisez alors le SFTP.

Pour ouvrir l’accès, dans le formulaire sous ce bloc :

1. Activez **Accès aux fichiers (FTP et SFTP)**.
2. Sous **Mot de passe de** votre nom d’utilisateur, choisissez un mot de passe de 8 à 128 caractères, ou ajoutez une clé SSH (voir [Clés SSH](#keys)).
3. Cliquez sur **Vérifier la modification**. Le panneau indique en phrases simples ce qui changera sur le serveur.
4. Cliquez sur **Appliquer la modification**. Connectez-vous ensuite avec les informations en haut de cette partie.

Le dossier de votre site porte le nom de votre domaine, par exemple `/magaza.celikpanel.net` : les fichiers que montre le serveur web y sont dans `public_html`, et les fichiers d’un programme dans `app/bin`. Le SFTP l’ouvre de lui-même. Le FTP, ainsi que le SFTP pour un site avec la ligne de commande, ouvrent le dossier supérieur `/`, où figure le dossier de votre site (avec la ligne de commande, le dossier de départ affiché est `/`) : ouvrez-le là, ou enregistrez-le comme dossier distant par défaut dans votre programme. Le cadre **Se connecter avec FileZilla**, plus bas, montre les mêmes valeurs étape par étape. Le FTP est toujours chiffré (FTP sur TLS) ; le FTP non chiffré n’est pas proposé. Le SFTP utilise le même nom d’utilisateur et le même mot de passe.

CelikPanel ne conserve pas votre mot de passe et ne peut pas l’afficher à nouveau. Si vous l’oubliez, définissez-en un nouveau au même endroit.

:::note
Lors de votre première connexion par FTP, FileZilla peut demander s’il faut faire confiance au certificat du serveur. Acceptez-le seulement si l’empreinte SHA-256 est celle affichée dans **FTP, SFTP et SSH**.
:::

## Clés SSH {#keys}

Une clé est plus sûre qu’un mot de passe. Sous **Clés SSH**, collez une clé publique, c’est-à-dire le contenu de votre fichier `.pub`, par exemple :

```
ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA… you@laptop
```

Ne collez jamais la clé privée, le fichier sans `.pub`. Certains serveurs n’acceptent que les clés pour le SFTP et le SSH ; **FTP, SFTP et SSH** vous l’indique dans ce cas, et le FTP utilise alors toujours le mot de passe.

## La ligne de commande (SSH) {#ssh}

**Ligne de commande (SSH)** ouvre un terminal limité au dossier de votre site, avec seulement des outils de base pour les fichiers. Ne l’activez que si vous en avez besoin, de la même façon que l’accès aux fichiers : cochez la case, puis **Vérifier la modification** et **Appliquer la modification**. Connectez-vous avec le même nom d’utilisateur et votre mot de passe ou votre clé :

```
ssh -p 22 user@magaza.celikpanel.net
```

Utilisez l’hôte, le port et le nom d’utilisateur affichés dans **FTP, SFTP et SSH** ; ils peuvent différer de cet exemple. Si **Ligne de commande (SSH)** n’est pas comprise dans le forfait de votre abonnement, la page l’indique. L’accès aux fichiers n’est pas concerné, et votre hébergeur peut l’ajouter.

## Quand SSH ne peut pas encore être activé {#ssh-tools}

La ligne de commande prend ses outils sur le serveur. S’il en manque, **FTP, SFTP et SSH** indique lesquels, et l’option SSH reste masquée jusqu’à ce qu’ils soient là. Le FTP et le SFTP continuent de fonctionner entre-temps.

- **Clients :** l’administrateur du serveur doit installer les outils. Demandez à votre hébergeur ; l’option apparaît ici une fois les outils installés.
- **L’administrateur** voit les outils manquants avec leurs noms de paquets officiels et un bouton **Installer les outils**. L’option apparaît dès qu’ils sont installés.

Un compte qui avait déjà la ligne de commande la garde entre-temps, sans les outils manquants.

## Messages fréquents {#messages}

| La page indique | Que faire |
|---|---|
| L’accès aux fichiers n’est pas compris dans le forfait de cet abonnement | Utilisez le gestionnaire de fichiers, ou demandez à votre hébergeur d’ajouter l’accès aux fichiers. |
| Cet abonnement n’est pas actif | L’accès peut seulement être fermé pour l’instant. Votre hébergeur renouvelle l’abonnement. |
| Ce serveur n’accepte que les clés SSH | Ajoutez une clé sous **Clés SSH**. Le FTP utilise toujours votre mot de passe. |
| Le FTP n’est pas installé sur ce serveur | Utilisez le SFTP ; il fonctionne avec le même nom d’utilisateur et le même mot de passe. |
| Ce domaine n’a pas de fichiers de site web | Donnez d’abord un site web au domaine dans sa section **Site**. |

Lisez tout autre message comme l’explique [Comprendre un état et obtenir de l’aide](guide:reading-states#problem) : il dit qui doit agir et ce qu’il faut faire ensuite.
