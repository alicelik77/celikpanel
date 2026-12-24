// SCREEN catalogue part "mailRecords" (24 December 2026): what the SPF, DKIM
// and DMARC cards say about a record that is there: its present and its new
// value, why one is not completed, who acts (mailauth.). A part of its own,
// because "mailDatabases" is at its budget; no part's budget is raised.
//
// "mailRecords" ekran parçası: var olan posta kayıtları için kartların sözleri.

export const enMailRecordsScreens = {
    'mailauth.status.incomplete': 'Something is missing',
    'mailauth.status.review': 'You need to look at it',
    'mailauth.value.now': 'Now',
    'mailauth.value.new': 'New value',
    'mailauth.value.needs': 'Needed for this server',
    'mailauth.update': 'Update in DNS',
    'mailauth.updated': 'Record updated in DNS; the other records at this name were not touched.',
    'mailauth.spf.incomplete': 'The record does not list this address of the server: {ips}. Mail that leaves from it may land in spam.',
    'mailauth.spf.incompleteHere': '“Update in DNS” adds only what is missing; everything else in the record, and the other TXT records at this name, stay as they are.',
    'mailauth.spf.incompleteElsewhere': 'Replace this record with the new value at your DNS provider; do not add a second SPF record.',
    'mailauth.spf.several': 'There is more than one SPF record at {name}; receivers then use none of them. CelikPanel cannot know which one is to stay, so it changes none. Keep only one in the DNS records and add to it what the others allow; if anything is then missing for this server, this card shows it.',
    'mailauth.spf.redirect': 'This record uses the SPF record of another domain (redirect=), and that one does not list this address of the server: {ips}. CelikPanel does not change such a record. Add what is needed, shown below, to the record it points to, or to this record in the DNS records.',
    'mailauth.spf.lookups': 'This record makes receivers ask more than 10 DNS questions. 10 is the limit, and receivers treat such a record as invalid. CelikPanel does not change it. In the DNS records, take the include: parts you no longer use out of the record, then look at this page again.',
    'mailauth.spf.unreadable': 'This SPF record, or another record it uses, has a writing error, and receivers may treat it as invalid. CelikPanel cannot know what was meant, so it does not change it. Correct the record yourself in the DNS records.',
    'mailauth.dmarc.several': 'There is more than one DMARC record at {name}; receivers then use none of them. CelikPanel changes none of them. Keep only one in the DNS records.',
    'mailauth.dmarc.unreadable': 'This DMARC record has a writing error. CelikPanel cannot know what was meant, so it does not change it. Correct the record yourself in the DNS records.',
    'mailauth.dmarc.keeps': 'Only the policy changes; everything else in the record, such as the report address, stays as it is.',
    'mailauth.refused.review': 'Nothing was changed: the record that is there cannot be completed safely. The card shows why and what to do.',
    'mailauth.refused.changed': 'Nothing was changed: the record is not the one shown any more. The card was read again; look at it and press once more.',
    'mailauth.refused.owners': 'Nothing was changed: another DKIM record is at this name and is kept. If you do not use it, delete it in the DNS records first.',
    'mailauth.ownerRecord': 'The zone already has a different DKIM record at {name}; CelikPanel kept it. Mail is signed with this server’s key, so receivers cannot verify it until the record matches. CelikPanel does not change that record: if you do not use it, delete it in the DNS records, then add the one here.',
} as const;

export type MailRecordsScreenKey = keyof typeof enMailRecordsScreens;
