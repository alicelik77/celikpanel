---
id: recovery
title: Les bases de la récupération pour l’administrateur
roles: [admin]
topics: []
keywords: [récupération, inconnu, bloqué, ne répond pas, vérifier à nouveau, journalctl, retour en arrière, aide]
---

Utilisez d’abord les écrans du panneau : ils donnent le motif, qui doit agir, l’étape suivante et la façon dont le travail reprend. N’allez dans le terminal que si un écran vous le demande, ou si le panneau est totalement injoignable.

## Quand un résultat n’est pas connu {#unknown}

« Non déterminé » ne veut pas dire « échec » : la réponse a été perdue, et le panneau n’envoie pas la modification à nouveau.

1. Cliquez sur **Vérifier à nouveau**. Ce bouton ne fait que lire.
2. Il montre si la modification a été faite, n’a pas été faite ou est encore en cours.
3. Seulement si elle n’a pas été faite, relancez-la.

:::warning
Tant qu’un résultat est inconnu, ne répétez pas la modification depuis un autre onglet, le terminal ou un script. Deux modifications en même temps peuvent laisser un état que ni l’une ni l’autre ne voulait.
:::

## Quand le panneau ne répond pas {#not-answering}

Un avis indiquant que le panneau n’a pas répondu disparaît en général de lui-même, par exemple pendant qu’une mise à jour le redémarre. S’il reste, cliquez sur **Vérifier l’accès au panneau**. Les services hébergés continuent de fonctionner (voir [Gérer le serveur sans CelikPanel](guide:without-panel)) ; `sudo systemctl status celikpanel-panel celikpanel-agent` montre si les services propres au panneau sont en cours d’exécution.

Après une mise à jour qui ne s’est pas terminée, **État de la mise à jour et de la récupération** montre ce qui s’est passé. Si la récupération automatique se met en pause, cet écran donne la commande exacte, en lecture seule, pour son journal ; exécutez celle-là. Voir [Si une mise à jour ne se termine pas](guide:panel-settings#rollback).

## Avant de modifier quelque chose à la main {#by-hand}

- Lisez d’abord **Détails techniques** ; le code qui y figure nomme le problème exact.
- Changez une seule chose à la fois, puis laissez la page relire l’état.
- Notez ce que vous avez modifié, pour la personne qui vous aidera.
- Ne communiquez jamais un mot de passe, une clé privée ou une clé de licence.
