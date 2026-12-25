---
id: apps-wordpress
title: Applications, outils WordPress et recherche de logiciels malveillants
roles: [admin, reseller, customer]
topics: [domain.applications#catalogue, domain.security.malware#malware]
keywords: [wordpress, prestashop, nextcloud, drupal, joomla, mediawiki, installer, extension, mise à jour, site de test, logiciel malveillant, virus, clamav, quarantaine]
---

**Applications**, la section juste après **Site** sur la page d’un domaine, installe une application prête à l’emploi sur un site PHP et contient des outils pour WordPress. Sur un site d’un autre type, elle indique comment en faire un site PHP ; quand votre abonnement ne comprend pas le programme d’installation d’applications, elle indique qui peut l’ajouter. La recherche de logiciels malveillants se trouve dans la section **Sécurité**.

## Installer une application {#catalogue}

Le catalogue peut contenir WordPress, PrestaShop, Nextcloud, Drupal, Joomla et MediaWiki ; l’administrateur décide lesquelles sont proposées. Chacune est la version officielle, vérifiée avant d’être décompressée.

Un site contient une seule application, et seul un site vide en reçoit une ; rien de ce qui vous appartient n’est donc écrasé. Un site qui ne contient que la page d’accueil de CelikPanel compte comme vide, même s’il a été créé pour des fichiers statiques puis passé à PHP. Sous chaque application, la page indique si ce site est prêt ou ce qui manque :

- **Nécessite PHP …** : changez la version de PHP du site dans **Paramètres PHP**, dans la section **Site**.
- Extensions PHP manquantes : l’administrateur installe les paquets indiqués.
- Le dossier public du site contient déjà des fichiers : déplacez-les ou supprimez-les, ou utilisez un nouveau sous-domaine comme `blog.magaza.celikpanel.net`.
- Le dossier public du site n’a pas pu être lu : l’administrateur du serveur vérifie le dossier du site.
- Non disponible pour ce site : demandez à votre hébergeur de la proposer.

Cliquez sur **Installer** et confirmez. Le panneau crée la base de données et exécute la configuration propre à l’application.

Une fois que le site contient une application, le catalogue n’est plus affiché : la section montre l’application installée avec ses actions. Pour en installer une autre, retirez d’abord celle-ci là où la section propose **Retirer**, ou utilisez un autre domaine ou sous-domaine.

## Le mot de passe d’administrateur, affiché une fois {#password-once}

À la fin de la configuration, la page affiche **Administrateur** et **Mot de passe** pour l’application. Enregistrez le mot de passe maintenant, puis cliquez sur **Je l’ai enregistré** : CelikPanel ne le conserve pas ensuite. **Ouvrir l’administration** ouvre la page de connexion de l’application. Si la page a été fermée avant que vous ayez vu le mot de passe, **Afficher le mot de passe (une fois)** l’affiche une fois de plus.

WordPress est différent : il ouvre sa propre page de configuration, où vous choisissez le nom du site et votre administrateur.

## Quand la configuration ne se termine pas {#setup-failed}

- **Relancer la configuration** : les fichiers sont en place, mais la configuration de l’application s’est arrêtée. Elle reprend là où elle s’est arrêtée.
- Le résultat n’est pas connu (une réponse a été perdue) : cliquez sur **Retirer** pour nettoyer, puis installez à nouveau.
- L’installation a échoué : rien n’est resté sur le site ; lisez la raison et réessayez.

## Retirer une application {#removing}

**Retirer** vous demande de saisir le domaine. Les fichiers de l’application sont supprimés, et le site affiche sa page provisoire. Sa base de données reste, sauf si vous cochez **Supprimer aussi sa base de données** ; il en va de même du dossier de données de Nextcloud.

## Outils WordPress {#wordpress}

**Outils WordPress** apparaît quand WordPress est sur le site. Ces outils montrent la version de WordPress, les extensions et les thèmes, avec les mises à jour de wordpress.org.

- **Mettre à jour vers …** met WordPress à jour ; **Mettre à jour les extensions sélectionnées** met à jour les extensions cochées.
- Une sauvegarde est faite avant chaque mise à jour. Si la mise à jour échoue, le site est remis dans l’état où il était.
- Si le résultat n’est pas connu, ouvrez le site. S’il ne fonctionne pas, restaurez la sauvegarde que nomme le message, dans la section **Sauvegardes**.
- Thèmes : mettez-les à jour depuis le Tableau de bord de WordPress lui-même, après une sauvegarde. CelikPanel ne les installe pas, car wordpress.org ne publie pas de somme de contrôle pour les thèmes.
- **Installer automatiquement les versions de sécurité et de maintenance de WordPress** vérifie une fois par jour. Le passage à une version majeure reste votre choix.

**Copier vers un autre site (site de test)** copie les fichiers et la base de données vers un site PHP vide du même abonnement et y change l’adresse. Choisissez le **Site cible** et cliquez sur **Copier**. La copie compte dans vos limites ; la copie en retour vers le site en ligne n’est pas proposée.

## Recherche de logiciels malveillants {#malware}

Dans la section **Sécurité**, **Recherche de logiciels malveillants** contrôle les fichiers du site avec ClamAV. Cliquez sur **Analyser ce site** ou sur **Analyser tous les sites de l’abonnement**. Une seule analyse à la fois s’exécute sur le serveur, en basse priorité ; la page montre sa progression.

Rien n’est supprimé automatiquement. Chaque fichier infecté peut être isolé avec **Mettre en quarantaine**, rétabli avec **Remettre en place** ou effacé avec **Supprimer définitivement**. Après une découverte, changez les mots de passe du site et mettez ses logiciels à jour.

Si ClamAV n’est pas installé ou n’a pas encore de signatures, l’analyse ne peut pas s’exécuter ; avec d’anciennes signatures, elle s’exécute, mais le résultat avertit que des menaces plus récentes peuvent passer inaperçues. Dans les deux cas, l’administrateur agit dans **Composants**, puis vous relancez l’analyse.
