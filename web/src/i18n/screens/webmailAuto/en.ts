// SCREEN catalogue part "webmailAuto" (20 December 2026): the panel gives
// webmail its address by itself. The webmail address card's lines while the
// panel gives it one (waddr.), the Components row's line for Roundcube
// (waddr.row.), the setup's ready screen (waddr.ready.) and the Problems now
// line when the server owner must act (pnow.webmail_address_waiting.). A part
// of its own, because "webmailAddress" and "components" are near their
// budgets; no part's budget is raised.
//
// "webmailAuto" ekran parçası: panel web postasına adresini kendisi verir
// (adres kartının satırları, Bileşenler satırı, kurulumun hazır ekranı ve
// sunucu sahibinin işlem yapması gerektiğinde Şu anki sorunlar satırı).

export const enWebmailAutoScreens = {
    'waddr.pending': 'The panel gives webmail an address by itself within a few minutes. Nothing is needed from you.',
    'waddr.working': 'The panel is giving webmail the address {host} now: it gets the certificate, sets up the web server and tests that webmail answers there. Nothing is needed from you.',
    'waddr.reason.dns_spreading': 'The panel added {host} to the zone {zone} on this server and waits until public DNS shows it. This usually takes minutes, sometimes a few hours.',
    'waddr.reason.dns_unknown': 'Public DNS could not be asked about {host} just now, so the panel waits and asks again.',
    'waddr.reason.record_needed': 'The panel will give webmail the address {host}, but {host} has no DNS record yet.',
    'waddr.reason.record_needed_peer': 'The panel will give webmail the address {host}, but the main DNS server {peer} has no record for it yet.',
    'waddr.reason.points_elsewhere': 'The panel will give webmail the address {host}, but public DNS sends {host} to another server.',
    'waddr.reason.firewall_closed': 'The panel will give webmail the address {host}, but the firewall keeps port 80 or 443 closed, so the certificate cannot be issued.',
    'waddr.reason.zone_not_seen': 'The panel added {host} to the zone {zone} on this server more than two hours ago, but public DNS still does not show it.',
    'waddr.reason.zone_has_record': 'The zone {zone} on this server already holds another record for {host}, so the panel adds nothing beside it.',
    'waddr.reason.certificate_refused': 'The certificate for {host} could not be issued yet.',
    'waddr.reason.limit_today': 'The certificate for {host} was asked for three times today without success, so the panel waits until tomorrow.',
    'waddr.reason.result_unknown': 'It is not known yet whether the last try gave webmail the address {host}. The panel reads the server again and goes on.',
    'waddr.reason.busy': 'Another change is running on the server; the panel gives webmail the address {host} when it ends.',
    'waddr.reason.record_refused': 'The zone {zone} refused the record for {host}, so the panel stopped giving webmail this address.',
    'waddr.reason.refused': 'The server did not give webmail the address {host}, for a reason that does not pass by itself, so the panel stopped.',
    'waddr.reason.web_server': 'The panel will give webmail the address {host}, but the web server (nginx) is not running.',
    'waddr.reason.apache': 'Webmail runs behind nginx, and this server’s web server is Apache, so the panel gives webmail no address here. Mail apps work as before.',
    'waddr.reason.no_name': 'The panel found no name it can give webmail: the mail server has no host name of its own, and the panel’s own name has no domain to put webmail under.',
    'waddr.reason.other': 'The panel is giving webmail the address {host} and waits for the server.',
    'waddr.who.nobody': 'Nothing is needed from you. The panel looks again by itself and finishes.',
    'waddr.who.owner': 'This needs you, the server owner.',
    'waddr.next.record_needed': 'Add these records where the domain’s DNS is managed. The panel sees them by itself and finishes.',
    'waddr.next.record_needed_peer': 'Add these records at the main DNS server, or choose Check this address and ask the main DNS server from there. The panel finishes by itself once DNS shows them.',
    'waddr.next.points_elsewhere': 'Point {host} to this server where the domain’s DNS is managed, or choose another address below. The panel finishes by itself once DNS shows this server.',
    'waddr.next.firewall_closed': 'Open ports 80 and 443 on the Firewall page. The panel finishes by itself once they are open.',
    'waddr.next.zone_not_seen': 'Check at the domain’s registrar that its name servers are this server’s. The panel keeps looking and finishes by itself.',
    'waddr.next.zone_has_record': 'Decide in the zone’s records what {host} should point to, or choose another address below.',
    'waddr.next.certificate_refused': 'Check that {host} reaches this server from the internet on port 80. The panel asks again by itself, at most three times a day.',
    'waddr.next.limit_today': 'Check that {host} reaches this server from the internet on port 80. The panel asks again tomorrow by itself.',
    'waddr.next.record_refused': 'Correct the zone’s records, then choose Check this address. The panel does not try this again by itself.',
    'waddr.next.refused': 'Correct the cause the server gave, then choose Check this address. The panel does not try this again by itself.',
    'waddr.next.web_server': 'Start nginx on the Components page. The panel tries again by itself within half an hour.',
    'waddr.next.no_name': 'Type the address webmail should have below and choose Check.',
    'waddr.nextAt': 'Next look: {time}.',
    'waddr.detail': 'The server said: {detail}',
    'waddr.removed': 'You removed webmail’s address{host}. The panel does not give it one again by itself; mail apps work meanwhile.',
    'waddr.removedHost': ' ({host})',
    'waddr.give': 'Give webmail an address',
    'waddr.choose': 'Choose another address',
    'waddr.checkThis': 'Check this address',
    'waddr.firewall': 'Open the Firewall page',
    'waddr.row.working': 'Webmail is getting its address {host}.',
    'waddr.row.waiting': 'Webmail’s address {host} is on its way: the panel waits for DNS or the certificate.',
    'waddr.row.owner': 'Webmail’s address {host} needs you before it can be given.',
    'waddr.row.pending': 'Webmail gets its address shortly.',
    'waddr.row.none': 'Webmail has no address.',
    'waddr.row.link': 'Webmail address',
    'waddr.ready.working': 'The panel is giving webmail its address{host} by itself. Its settings say what it waits for; mail apps work meanwhile.',
    'pnow.webmail_address_waiting.title': 'Webmail’s address {domain} waits for you',
    'pnow.webmail_address_waiting.title_none': 'Webmail has no address',
    'pnow.webmail_address_waiting.body': 'The panel is giving webmail this address and cannot finish without the server owner. The webmail address settings say what is missing.',
    'pnow.webmail_address_waiting.body_no_name': 'The panel found no name it can give webmail. The server owner types an address in the webmail address settings; mail apps work meanwhile.',
    'pnow.webmail_address_waiting.body_record_needed': 'The name has no DNS record yet. The server owner adds the records the webmail address settings show where the domain’s DNS is managed; the panel finishes by itself.',
    'pnow.webmail_address_waiting.body_record_needed_peer': 'The main DNS server has no record for the name yet. The server owner adds it there, or asks the main DNS server from the webmail address settings; the panel finishes by itself.',
    'pnow.webmail_address_waiting.body_points_elsewhere': 'Public DNS sends the name to another server. The server owner points it to this server, or chooses another address; the panel finishes by itself.',
    'pnow.webmail_address_waiting.body_firewall_closed': 'The firewall keeps port 80 or 443 closed, so the certificate cannot be issued. The server owner opens them on the Firewall page; the panel finishes by itself.',
    'pnow.webmail_address_waiting.body_zone_not_seen': 'The panel added the name to a zone on this server, but public DNS does not show it after two hours. The server owner checks the domain’s name servers at its registrar.',
    'pnow.webmail_address_waiting.body_zone_has_record': 'A zone on this server already holds another record for the name. The server owner decides what it points to, or chooses another address.',
    'pnow.webmail_address_waiting.body_certificate_refused': 'The certificate could not be issued twice in a row. The server owner checks that the name reaches this server on port 80; the panel asks again by itself, at most three times a day.',
    'pnow.webmail_address_waiting.body_limit_today': 'The certificate was asked for three times today without success. The server owner checks that the name reaches this server on port 80; the panel asks again tomorrow.',
    'pnow.webmail_address_waiting.body_record_refused': 'The zone refused the record ({other}). The server owner corrects the zone’s records, then checks the address again in the webmail address settings.',
    'pnow.webmail_address_waiting.body_refused': 'The server refused ({other}). The server owner corrects the cause, then checks the address again in the webmail address settings.',
    'pnow.webmail_address_waiting.body_web_server': 'The web server (nginx) is not running, so webmail cannot be given its address. The server owner starts it; the panel tries again by itself.',
    'pnow.webmail_address_waiting.action': 'Open the webmail address settings',
} as const;

export type WebmailAutoScreenKey = keyof typeof enWebmailAutoScreens;
