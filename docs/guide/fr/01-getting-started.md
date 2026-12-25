---
id: getting-started
title: Premiers pas
roles: [admin, reseller, customer]
topics: [dashboard, account#your-account, help#help]
keywords: [connexion, se connecter, menu, premiers pas, langue, thème, mot de passe, deux facteurs]
---

CelikPanel gère vos sites web, votre messagerie, vos domaines et vos bases de données sur un serveur. Ce chapitre montre où se trouvent les choses à l’écran, ce que votre rôle vous permet de faire et par où commencer.

## Se connecter {#signing-in}

Ouvrez l’adresse du panneau dans votre navigateur. La personne qui vous a ouvert un compte vous envoie cette adresse, votre **Nom d’utilisateur** et soit un mot de passe, soit un lien pour en définir un.

- Si vous avez activé la connexion à deux facteurs, le panneau demande, après votre mot de passe, le code à six chiffres de votre application d’authentification.
- Si vous avez oublié votre mot de passe, choisissez **Mot de passe oublié ?** sur la page de connexion. Un lien de réinitialisation est envoyé à l’adresse e-mail de votre compte.
- Chaque connexion donne à ce navigateur une clé de connexion que la page du panneau garde et envoie avec chaque requête ; sans elle, le panneau n’accepte pas la connexion. Un rechargement et un nouvel onglet la gardent, sauf si le navigateur ne permet pas au panneau de la garder (certains modes privés ou renforcés) : la page de connexion l’indique alors, et un rechargement, un nouvel onglet ou un onglet fermé demandent une nouvelle connexion. Un autre navigateur, le panneau à une autre adresse ou sur un autre port, ou des données de site effacées demandent aussi une nouvelle connexion.
- Si la page de connexion indique que quelque chose entre votre navigateur et le panneau a retiré la clé de connexion du panneau, le panneau ne peut pas être utilisé par ce chemin : la personne qui gère ce qui se trouve entre votre navigateur et le panneau (un proxy ou un programme de sécurité devant le serveur, ou sur votre propre réseau ou ordinateur) laisse passer l’en-tête `X-CelikPanel-Session-Proof` dans les deux sens, ou bien le panneau est ouvert directement, sans passer par là. Rien n’a été modifié sur le serveur.

:::note
CelikPanel ne demande jamais votre mot de passe par e-mail ni par téléphone. Ne le saisissez que sur la page de connexion de votre panneau.
:::

## L’écran {#the-screen}

- **Le menu**, à gauche, contient tout ce que vous gérez, regroupé sous **Hébergement** et, pour l’administrateur, sous **Serveur**. **Réduire le menu** n’en laisse que les icônes. Sur un téléphone, ouvrez-le avec le bouton **Menu** en haut à gauche.
- **La page**, au milieu, montre une chose à la fois : une liste, un domaine, un composant.
- **En haut à droite** se trouvent le bouton d’aide (**?**), la langue, l’apparence du panneau et votre propre menu, qui porte votre nom.

## Qui peut faire quoi {#roles}

Chaque compte a un seul rôle. Le menu ne montre que ce que votre rôle peut utiliser, et le serveur vérifie à nouveau chaque modification, quoi que montre l’écran.

| Rôle | Gère |
|---|---|
| Administrateur | Tout le serveur : composants, sécurité, mises à jour, tous les comptes. |
| Revendeur | Ses propres clients, les forfaits qu’il vend et ses propres sites. |
| Client | Ses propres domaines, sites, e-mails, bases de données et sauvegardes, dans la limite de son forfait. |
| Utilisateur | Un membre de l’équipe ajouté par un client. Ne voit que les domaines et les parties que le client lui a ouverts. |

Ce que comprend votre forfait, par exemple l’utilisation de SSH ou le nombre de boîtes mail que vous pouvez créer, est fixé par la personne qui vous fournit votre compte.

## Vos premières étapes {#first-steps}

- **Administrateur :** terminez **Configuration du serveur**, vérifiez **Composants**, puis ajoutez le premier domaine. L’écran de configuration du serveur indique ce qui manque encore et pourquoi.
- **Revendeur :** ouvrez **Utilisateurs** pour créer un forfait et votre premier client.
- **Client :** ouvrez **Domaines**, choisissez votre domaine et regardez ses sections : **Site** pour le site web, **Messagerie** pour les boîtes mail, **Fichiers** pour les fichiers du site.
- **Utilisateur :** ouvrez **Domaines**. Vous voyez les domaines que votre équipe vous a ouverts.

## Votre compte {#your-account}

Votre propre menu, en haut à droite, ouvre **Mon compte**. Vous y changez votre nom d’utilisateur, votre mot de passe et votre adresse e-mail, et vous y activez la connexion à deux facteurs. Après un changement de nom d’utilisateur, vous vous connectez avec le nouveau ; ce navigateur reste connecté et vos autres connexions prennent fin. Un membre de l’équipe change son mot de passe depuis le même menu, avec **Changer le mot de passe**. **Se déconnecter** se trouve en bas du menu.

## Obtenir de l’aide {#help}

- Le **?** en haut à droite ouvre le guide à la partie qui explique la page où vous êtes.
- **Guide d’utilisation**, dans le même menu, montre tous les chapitres destinés à votre rôle, avec une recherche.
- **Suivre la visite guidée** montre à nouveau les principales parties de l’écran, en quelques étapes.

Quand un écran vous arrête, il dit pourquoi, qui doit agir et ce qu’il faut faire ensuite. [Comprendre un état et obtenir de l’aide](guide:reading-states) explique comment lire ces messages.
