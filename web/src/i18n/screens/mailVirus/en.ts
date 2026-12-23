// SCREEN catalogue part "mailVirus" (23 December 2026): mail scanned for
// viruses. The notice at the top of the Postfix page (mailvirus.), the
// Problems now line and its source (pnow.mail_virus_scan.), what removing the
// antivirus stops (rmrule.stop.mail_virus_scan), a removal refused because mail
// could not be taken off it, and the server setup's two lines
// (mailvirus.setup.).
//
// "mailVirus" ekran parçası: postaların virüse karşı taranması (Postfix
// sayfasının üstündeki bildirim, Şu anki sorunlar satırı, antivirüs
// kaldırılınca duran şey ve kurulumun iki satırı).

export const enMailVirusScreens = {
    'mailvirus.checking': 'Reading whether mail is scanned for viruses…',
    'mailvirus.unread': 'Whether mail is scanned for viruses could not be read. Mail works as before. This page asks again by itself.',
    'mailvirus.unread.said': 'The server said: {detail}',
    'mailvirus.retry': 'Ask again',
    'mailvirus.scanning': 'Every message coming in, going out and between mailboxes here is scanned for viruses, attachments included ({program}). A message with a virus is refused; one made on this server itself is dropped and shown in the delivery lookup.',
    'mailvirus.limit.all': 'The mail server takes messages up to {limit} MB and all of them are scanned. The inside of a password-protected archive cannot be scanned.',
    'mailvirus.limit.over': 'Messages over {scan} MB pass unscanned; the mail server takes messages up to {limit} MB. The inside of a password-protected archive cannot be scanned.',
    'mailvirus.limit.unknown': 'Messages over {scan} MB pass unscanned. The inside of a password-protected archive cannot be scanned.',
    'mailvirus.updater_off': '{program} does not renew its virus signatures: its updater ({updater}) is switched off on this server. Unless something else renews them, new viruses are not recognised. To switch it on, run on the server: sudo systemctl enable --now {updater}',
    'mailvirus.none': 'Mail is not scanned for viruses: this server has no antivirus. Mail works normally. ClamAV uses about 1.1 GB of memory; this server has {total} GB.',
    'mailvirus.none.memoryUnknown': 'Mail is not scanned for viruses: this server has no antivirus. Mail works normally. ClamAV uses about 1.1 GB of memory.',
    'mailvirus.none.low': 'We do not recommend it on a server with less than 4 GB: if memory runs out, other services can be affected.',
    'mailvirus.none.install': 'Install ClamAV',
    'mailvirus.bridge_missing': '{program} is installed, but the small package that connects it to mail ({packages}) is missing; mail is not scanned. Mail works normally. While {program} runs, CelikPanel installs it by itself once after it starts; if this line stays, press Connect.',
    'mailvirus.not_connected': '{program} is installed, but mail does not pass through it; mail is not scanned. Mail works normally. Connect puts it back.',
    'mailvirus.switched_off': 'Mail is not scanned for viruses: scanning was switched off by hand on this server. Mail works normally.',
    'mailvirus.connect': 'Connect',
    'mailvirus.owner': 'The server owner arranges Postfix’s mail filters (/etc/postfix/main.cf or master.cf) and CelikPanel leaves them alone, so it does not know whether they scan mail for viruses.',
    'mailvirus.signatures': 'Virus signatures are downloading. Scanning starts by itself when they are complete; you do not need to do anything. Until then mail passes unscanned.',
    'mailvirus.starting': '{program} is starting. Scanning begins by itself in a moment; you do not need to do anything. Until then mail passes unscanned.',
    'mailvirus.stopped': 'Mail is not being scanned right now: {program} is not running. Mail is still delivered, possibly with a short delay. Scanning resumes by itself once it is started.',
    'mailvirus.stopped.memory': 'Mail is not being scanned right now: the server ran out of memory and {program} was stopped. Mail is still delivered. Free some memory or add more, then start it; scanning resumes by itself.',
    'mailvirus.stopped.repeated': 'Mail is not being scanned right now: {program} stopped several times in a row and is no longer restarted. Mail is still delivered. Its log on its own page says why; start it when that is fixed.',
    'mailvirus.stopped.silent': 'Mail is not being scanned right now: {program} runs but does not answer. Mail is still delivered, possibly with a short delay. Restarting it usually fixes this.',
    'mailvirus.start': 'Start',
    'mailvirus.restart': 'Restart',
    'mailvirus.start.failed': 'The antivirus could not be started.',
    'mailvirus.start.done': '{program} is running. Scanning resumes by itself.',
    'mailvirus.log': 'Open {program}’s page',
    'mailvirus.setup.lowMemory': 'Not ticked for you: this server has less than 4 GB of memory and ClamAV uses about 1.1 GB. Without it, mail is not scanned for viruses; you can install it later in Components.',
    'mailvirus.setup.leftOut': 'Mail is ready, but ClamAV could not be installed or connected to it, so mail is not scanned for viruses. The mail server’s page says what is missing and offers it again.',
    'pnow.mail_virus_scan.title': 'Mail is not being scanned for viruses',
    'pnow.mail_virus_scan.body_bridge_missing': 'ClamAV is installed, but the small package that connects it to mail is missing. Mail is delivered as usual. The administrator presses Connect on the mail server’s page.',
    'pnow.mail_virus_scan.body_not_connected': 'ClamAV is installed, but mail does not pass through it. Mail is delivered as usual. The administrator presses Connect on the mail server’s page.',
    'pnow.mail_virus_scan.body_switched_off': 'Scanning was switched off by hand on this server. Mail is delivered as usual. The administrator can switch it on again with Connect on the mail server’s page.',
    'pnow.mail_virus_scan.body_silent': 'ClamAV runs but does not answer. Mail is delivered, possibly with a short delay. The administrator restarts it on the mail server’s page.',
    'pnow.mail_virus_scan.body_no_antivirus': 'This server has mail but no antivirus. Mail is delivered as usual. The administrator can install ClamAV from the mail server’s page.',
    'pnow.mail_virus_scan.action': 'Open the mail server’s page',
    'pnow.source.mail_virus': 'mail virus scanning',
    'rmrule.stop.mail_virus_scan': 'Mail will no longer be scanned for viruses; mail keeps working.',
    'err.REMOVAL_MAIL_STILL_CONNECTED': 'Nothing was removed: mail could not be taken off this antivirus first, and mail is delivered as before. The reason is below; try the removal again when it is fixed.',
    'err.REMOVAL_OWNER_MAIL_FILTER': 'Nothing was removed or changed: a mail filter line the server owner wrote in Postfix uses this antivirus. Take the entry below out of that line, reload Postfix (sudo systemctl reload postfix), then remove it again.',
} as const;

export type MailVirusScreenKey = keyof typeof enMailVirusScreens;
