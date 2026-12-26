// The setup's own copy "setupMailChoice" (19 December 2026, D-055's
// amendment): the first setup asks which mail server this server uses when
// it came with Exim; Postfix is recommended, and choosing it removes Exim on
// the owner's confirmation, with what is deleted shown first. The setup
// wizard's own words for that question, its confirmation, its steps and how
// it ended. What the removal deletes is said with the Components removal
// sentences (services.removal.*), not a second set. It loads with the
// question's own lazy module (../setupMailChoice.ts, the way ../setupDNS.ts
// does), outside the global screen catalogue, so that the boot path and no
// part's budget grows.
//
// "setupMailChoice" kurulum metni: sunucu Exim ile geldiğinde ilk kurulumun
// hangi posta sunucusunun kullanılacağını sorması (D-055 değişikliği).

export const enSetupMailChoice = {
    'setup.mailChoice.title': 'This server came with Exim, a mail server. Which mail server should this server use?',
    'setup.mailChoice.postfix': 'Postfix (recommended)',
    'setup.mailChoice.postfixHelp': 'Exim is removed, and this setup sets up e-mail with Postfix.',
    'setup.mailChoice.remove': 'Remove Exim…',
    'setup.mailChoice.keep': 'Keep Exim',
    'setup.mailChoice.keepHelp': 'Exim stays exactly as it is and stays yours to manage. CelikPanel does not set up e-mail on this server. You can change this later in Components.',
    'setup.mailChoice.terminal': 'Remove it yourself in a terminal',
    'setup.mailChoice.pending': 'How the last removal of Exim ended is not known yet. This page keeps checking by itself; you do not need to reload it.',
    'setup.mailChoice.confirmTitle': 'Remove Exim?',
    'setup.mailChoice.confirmIntro': 'CelikPanel removes Exim only when you confirm it here. This is what the removal deletes:',
    'setup.mailChoice.stays': 'The system account Debian-exim, which Exim’s packages created, stays on the server.',
    'setup.mailChoice.after': 'After that, Email can be chosen, and this setup sets it up with Postfix.',
    'setup.mailChoice.refused': 'CelikPanel cannot remove Exim from here: something on this server still needs it, or the package manager would remove more than Exim. Nothing was changed. Remove it yourself in a terminal (the command is under the question); this page notices by itself when it is gone.',
    // What the package manager would INSTALL (19 Dec 2026): a removal never installs anything.
    'setup.mailChoice.refusedInstalls': 'Removing Exim would make the package manager install {packages}, because {needers}, installed on this server, needs a mail server. A removal never installs anything, so CelikPanel refuses it. Nothing was changed.',
    'setup.mailChoice.refusedInstallsNext': 'Who acts: you, the server’s owner. Next: if you do not need {needers}, remove it yourself in a terminal with this command (the package manager lists what it removes and asks first), then press “Remove Exim…” again. Or keep Exim: nothing changes.',
    'setup.mailChoice.refusedInstallsUnknown': 'Removing Exim would make the package manager install {packages} to replace it. A removal never installs anything, so CelikPanel refuses it. Nothing was changed. Who acts: you, the server’s owner. Next: find which installed package needs a mail server, remove it yourself in a terminal, then press “Remove Exim…” again. Or keep Exim: nothing changes.',
    'setup.mailChoice.refusedInstallsNow': 'The package manager would now install {packages}, and a removal never installs anything, so nothing was changed. The window opens again and says why and what you can do.',
    'setup.mailChoice.refusedOthers': 'Nothing was changed. Who acts: you, the server’s owner. Next: decide about those packages first. Either remove them yourself in a terminal and then press “Remove Exim…” again, or remove Exim yourself with the command under the question (the package manager then lists those packages too and asks before it removes them). This page notices by itself when Exim is gone.',
    'setup.mailChoice.confirm': 'Remove Exim',
    'setup.mailChoice.progress': 'Removing Exim',
    'setup.mailChoice.step.check': 'Checking that Exim can be removed',
    'setup.mailChoice.step.remove': 'Removing Exim’s packages and its settings folder',
    'setup.mailChoice.step.removeNote': 'This usually takes under a minute. You do not need to do anything.',
    'setup.mailChoice.step.firewall': 'Updating the firewall',
    'setup.mailChoice.step.refresh': 'Reading this server’s programs again',
    'setup.mailChoice.done': 'Exim was removed. This page now reads the server’s programs again; as soon as they show that nothing else holds the mail server’s place, Email is chosen, and this setup sets it up with Postfix.',
    'setup.mailChoice.doneAlso': '{packages} went with it, as you confirmed.',
    'setup.mailChoice.doneRemoved': 'Removed packages: {packages}.',
    'setup.mailChoice.doneKept': 'A copy of {n} file(s) you had in the removed packages’ settings is in {dir}, which only root can read.',
    'setup.mailChoice.keptTitle': 'Kept',
    'setup.mailChoice.refusedNow': 'Exim was not removed.',
    'setup.mailChoice.blockedNext': 'Nothing was changed. Who acts: you, the server’s owner. Next: do what the reason says, then press “Remove Exim…” again, or remove Exim yourself in a terminal. The setup goes on by itself once Exim is gone.',
    'setup.mailChoice.unknown': 'The connection to the panel was lost while Exim was being removed, and how it ended could not be read yet. Nothing was sent again. Who acts: nobody yet. This page keeps checking and offers the removal again only once that removal’s end is known.',
    // While the dialog reads (should-fix 3 of the review of 19 December 2026).
    'setup.mailChoice.busy': 'Another program is using the package manager right now (for example the panel’s update check or an install), so what removing Exim takes could not be checked yet. Nothing was changed, and you do not need to do anything: this window checks again by itself every few seconds.',
    'setup.mailChoice.held': 'Another change is running on this server (for example a change in Components), so its programs could not be read again just now. Nothing was changed. Who acts: nobody; once that change has ended, press “Retry”.',
    // The one package the removal takes along on this confirmation (the ruling of 19 December 2026).
    'setup.mailChoice.alsoBsdMailx': 'On this same confirmation the removal also takes bsd-mailx. It gives the terminal its mail command and needs a mail server on this server, so it goes with Exim (otherwise the package manager would keep it by installing another mail server). If you changed its settings file /etc/mail.rc, a copy is kept first in the same place. Once Postfix is set up, you can install it again with this command:',
    // Packages the purge also takes because nothing uses them any more (E1 fix round 2).
    'setup.mailChoice.alsoUnused': 'The list also holds {packages}. These were installed automatically, only for the packages removed here, and nothing else on this server uses them, so the package manager removes them too.',
    // How the removal ended (D-024; M2 and should-fix 2 of the review).
    'setup.mailChoice.after.firewall': 'Exim was removed. Then the firewall could not be updated, so it may still allow the ports Exim used. Who acts: you, the server’s owner. Next: open Components and review the firewall there before you go on. This page reads the server’s programs again by itself.',
    'setup.mailChoice.after.mailFilter': 'Exim was removed. Then the mail filters could not be connected again. Who acts: you, the server’s owner. Next: open Components and review mail flow there before you go on. This page reads the server’s programs again by itself.',
    'setup.mailChoice.after.refresh': 'The removal of Exim changed the server, but the panel could not read the server’s programs again, so whether Exim is completely gone is not known yet. Who acts: nobody yet. This page reads them again by itself; the question goes away once they show that Exim is gone.',
    'setup.mailChoice.after.partial': 'Exim was stopped, but its packages could not all be removed. Who acts: you, the server’s owner. Next: remove Exim yourself in a terminal with the command under the question. This page notices by itself when Exim is gone.',
    'setup.mailChoice.after.other': 'The removal of Exim changed the server, but a later step did not finish. Who acts: you, the server’s owner. Next: open Components and check Exim there. This page reads the server’s programs again by itself.',
    'setup.mailChoice.changed': 'Nothing was changed: what removing Exim takes changed after the window showed it (another package operation ran, or a package was installed or removed). Who acts: you. Next: read what the window says now; it opens again by itself. Confirm only if it still suits you.',
    'setup.mailChoice.simFailed': 'Nothing was changed: the package manager could not show what removing Exim takes. Who acts: you, the server’s owner. Next: press “Remove Exim…” again in a minute. If it keeps failing, run the package manager’s own check on the server (apt-get check) and fix what it reports.',
    'setup.mailChoice.notConfirmable': 'Nothing was changed: the removal was asked to take along a package that CelikPanel never removes with Exim. Who acts: you. Next: press “Remove Exim…” again; the window reads again what the removal takes.',
    'setup.mailChoice.unknownAnswer': 'The panel’s answer about the removal did not arrive, so whether Exim was removed is not known yet. Nothing was sent again. Who acts: nobody yet. This page keeps checking that removal and reads the server’s programs again; “Remove Exim…” stays closed until its end is known.',
    'setup.mailChoice.failedBeforeChange': 'Nothing was changed. Who acts: you, the server’s owner. Next: press “Remove Exim…” again in a minute; if it fails again, remove Exim yourself in a terminal with the command under the question.',
    // dpkg refused the removal after it began: the end's own way on (26 December 2026, lib/packageFinish.ts).
    'setup.mailChoice.finishPackages': 'Finish',
} as const;

export type SetupMailChoiceKey = keyof typeof enSetupMailChoice;
