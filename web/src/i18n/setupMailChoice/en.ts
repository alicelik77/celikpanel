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
    'setup.mailChoice.refusedOthers': 'Nothing was changed. Who acts: you, the server’s owner. Next: decide about those packages first. Either remove them yourself in a terminal and then press “Remove Exim…” again, or remove Exim yourself with the command under the question (the package manager then lists those packages too and asks before it removes them). This page notices by itself when Exim is gone.',
    'setup.mailChoice.confirm': 'Remove Exim',
    'setup.mailChoice.progress': 'Removing Exim',
    'setup.mailChoice.step.check': 'Checking that Exim can be removed',
    'setup.mailChoice.step.remove': 'Removing Exim’s packages and its settings folder',
    'setup.mailChoice.step.removeNote': 'This usually takes under a minute. You do not need to do anything.',
    'setup.mailChoice.step.firewall': 'Updating the firewall',
    'setup.mailChoice.step.refresh': 'Reading this server’s programs again',
    'setup.mailChoice.done': 'Exim was removed. Email is now chosen, and this setup sets it up with Postfix.',
    'setup.mailChoice.doneKept': 'A copy of {n} file(s) you had in Exim’s settings is in {dir}, which only root can read.',
    'setup.mailChoice.keptTitle': 'Kept',
    'setup.mailChoice.refusedNow': 'Exim was not removed.',
    'setup.mailChoice.blockedNext': 'Nothing was changed. Who acts: you, the server’s owner. Next: do what the reason says, then press “Remove Exim…” again, or remove Exim yourself in a terminal. The setup goes on by itself once Exim is gone.',
    'setup.mailChoice.failedNext': 'Who acts: you, the server’s owner. Next: the setup page shows whether Exim is still installed. If the question is still there, press “Remove Exim…” again or remove it yourself in a terminal; if it is gone, Email can be chosen.',
    'setup.mailChoice.unknown': 'The connection to the panel was lost while Exim was being removed, and how it ended could not be read yet. Nothing was sent again. Who acts: nobody yet. This page keeps checking and offers the removal again only once that removal’s end is known.',
} as const;

export type SetupMailChoiceKey = keyof typeof enSetupMailChoice;
