// SCREEN catalogue part "mailAddresses" (23 December 2026): every address the
// server's mail leaves from (mail.addr.), the reverse DNS lines by family, the
// one button's refusals and the action log's word for an added DNS record. A
// part of its own, because "mailDatabases" is at its budget; no part's budget
// is raised.
//
// "mailAddresses" ekran parçası: sunucunun postasının çıktığı her adres.

export const enMailAddressesScreens = {
    'mail.health.ptrOf': 'Reverse DNS ({family})',
    'mail.addr.missing': 'The address {ip} has no reverse name. It must be {host}.',
    'mail.addr.wrong_name': 'The reverse name of {ip} is now {ptr}, and that name does not lead back to this address. It must be {host}.',
    'mail.addr.other_name': 'The reverse name of {ip} is now {ptr}. Mail is usually accepted this way, but it should be the mail server’s own name, {host}.',
    'mail.addr.unknown': 'The DNS records of {ip} could not be looked up just now. This does not mean they are missing; they are checked again later.',
    'mail.addr.not_public': 'This server reaches the internet from behind the private address {ip}, so the reverse name of its public address cannot be checked from here. Look at it at your hosting provider: it must be {host}.',
    'mail.addr.no_host_name': 'The mail server has no full name yet, so the reverse name of {ip} cannot be compared with it.',
    'mail.addr.refused': 'Until this is right, Gmail refuses mail sent from {ips}, and other large providers may refuse it too.',
    'mail.addr.provider': 'Only the company you rent the server from can change a reverse name. Set it in their control panel, under reverse DNS (PTR), or send them the block below.',
    'mail.addr.reverseTitle': 'To set at your hosting provider',
    'mail.addr.row.address': '{family} address',
    'mail.addr.row.reverse': 'Reverse name',
    'mail.addr.row.name': 'Name',
    'mail.addr.row.type': 'Type',
    'mail.addr.row.value': 'Value',
    'mail.addr.row.now': 'Now',
    'mail.addr.row.newValue': 'New value',
    'mail.addr.recordTitle': 'DNS record',
    'mail.addr.host.missing': 'In DNS, {name} does not lead to this server’s address {ip}: its {type} record is missing. Without it the reverse name does not count, and Gmail refuses mail sent from this address.',
    'mail.addr.host.addNext': 'The DNS zone {zone} is on this server, so the panel can add the record. Nothing else changes.',
    'mail.addr.host.zoneNext': 'Add this record in the DNS zone {zone}, which is on this server.',
    'mail.addr.host.elsewhereNext': 'The DNS of this name is not on this server. Add this record where you manage it.',
    'mail.addr.host.other': 'In DNS, {name} does not lead to this server’s address {ip}; it has this instead: {present}. Gmail refuses mail sent from {ip} like this.',
    'mail.addr.host.otherNext': 'The panel does not change a record that is already there. If it is wrong, replace it with the one below.',
    'mail.addr.host.pending': 'The {type} record of {name} is in place. The rest of the world may see it a little later, sometimes after a few hours. Nothing for you to do.',
    'mail.addr.add': 'Add the {type} record',
    'mail.addr.addTitle': 'Add the mail server’s address record',
    'mail.addr.addConfirm': 'This record is added to the DNS zone {zone}: {record}. No other record is changed.',
    'mail.addr.added': 'The record was added. The rest of the world may see it a little later; the check runs again by itself.',
    'mail.addr.already': 'The record is already there; nothing was changed. The rest of the world may see it a little later.',
    'mail.addr.spf': 'The SPF record of {name} does not list this server’s address {ip}. Mail sent from it may be taken for forged and land in spam.',
    'mail.addr.spfNext': 'If the SPF card below has an “Update in DNS” button, press it. Otherwise replace the record with the new value where the DNS of this domain is managed. A domain has only one SPF record; do not add a second one.',
    'mail.addr.spfTitle': 'SPF record',
    'mail.addr.contact': 'The DNS settings of this server’s address {ips} are not right, so Gmail may refuse mail sent from it. The server’s administrator can fix this; nothing in your account needs changing.',
    'mail.addr.addedByPanel': 'CelikPanel added the {type} record of {name} ({ip}) by itself.',
    'mail.addr.recordFirst': 'First the {type} record above: {name} must lead to {ip} before some hosting providers accept it as the reverse name. Set the reverse name after that.',
    'mail.addr.setup.title': 'To do for mail: the reverse name of this server’s addresses',
    'mail.addr.setup.unknown': 'The reverse name of this server’s addresses is not known yet',
    'mail.addr.setup.rest': 'The setup is finished and does not wait for this; mail works, but large providers may refuse it until then.',
    'mail.addr.setup.again': 'Check again',
    'err.MAIL_HOST_ADDRESS_CHANGED': 'Nothing was changed: the mail server’s name or IPv6 address is no longer the one shown. Look at the check again and press the button once more.',
    'err.MAIL_HOST_ADDRESS_ELSEWHERE': 'Nothing was changed: the DNS of the mail server’s name is not on this server. Add the record where you manage it.',
    'err.MAIL_HOST_ADDRESS_OTHER': 'Nothing was changed: the mail server’s name already has another address record. Open the DNS zone and decide which one stays.',
    'dashboard.audit.action.dns.record_add': 'added a DNS record',
} as const;

export type MailAddressesScreenKey = keyof typeof enMailAddressesScreens;
