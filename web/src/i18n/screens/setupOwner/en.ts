// SCREEN catalogue part "setupOwner" (alpha.114, owner review 2026-10-31):
// the main domain's website question and outcome, "Ready, with N things left
// for you", the banner of a wizard opened for a purpose, the fixed DNS
// software line of an extension, and the mail dialog on Components that adds
// mail in place (mail-only setup extension). Key prefixes: setup.v7.,
// setup.kind.main_site, svc.mailSetup.
// One part of the screen copy; ../../index.tsx fetches every part in
// parallel and no screen renders before all of them have arrived.
//
// EKRAN katalogu parçası "setupOwner": ana alan adının web sitesi, kalan
// işler, amaç bandı, sabit DNS yazılımı satırı ve yerinde posta penceresi.

export const enSetupOwnerScreens = {
    // ---- the main domain's website (first server only) ----
    'setup.v7.site.title': 'Will {domain}’s website be on this server?',
    'setup.v7.site.here': 'Yes, host it here',
    'setup.v7.site.here.tag': 'Recommended',
    'setup.v7.site.here.help': 'Setup ends with {domain} and www.{domain} opening from this server, secured with a free Let’s Encrypt certificate.',
    'setup.v7.site.elsewhere': 'No, its website is elsewhere',
    'setup.v7.site.elsewhere.help': '{domain} will only keep its DNS records here; its website is elsewhere. You can add the website later with “Host a website”.',
    'setup.v7.review.siteHere': '{domain} and www.{domain}: setup creates the website on this server, with a free certificate, as its last step. It opens once the domain points to your nameservers.',
    'setup.v7.review.siteElsewhere': '{domain} and www.{domain} will not open from this server: only their DNS records are kept here, and you imported no address for them. If the website runs elsewhere, import its address in Existing records, or the site stops opening once the nameserver change spreads.',
    'setup.kind.main_site': 'Create the website {target} and its certificate',
    // The mail dialog on Components lists every step kind a plan can hold; these two were only in the setup page's own copy.
    'setup.kind.infrastructure_dns': 'Prepare server address DNS records: {target}',
    'setup.kind.access_dns': 'Verify public DNS before certificate issuance: {target}',
    // Slice S4: a new server's database tool, turned on after its database engine.
    'setup.kind.database_tool': 'Turn on the database tool to manage databases in a browser (it listens on port 1925; you can turn it off in Components)',

    // ---- ready, with what is left ----
    'setup.v7.ready.tasksOne': '{server} is ready, with 1 thing left for you',
    'setup.v7.ready.tasksMany': '{server} is ready, with {count} things left for you',
    'setup.v7.ready.tasksHelp': 'Setup is finished and the services run. These are yours to do; each says what to do and where.',
    'setup.v7.site.done': '{domain} and www.{domain} are a website on this server, secured with a certificate.',
    'setup.v7.site.certPending': 'The website {domain} is created, but its certificate could not be issued yet: {reason} Once {domain} opens from this server, request the certificate on the domain’s SSL/TLS page.',
    'setup.v7.site.certWaitingOwner': 'The certificate of {domain} is issued, but the site’s configuration file is yours and does not use it yet. The SSL/TLS page says what to change.',
    'setup.v7.site.failed': 'The website {domain} could not be created: {reason} Add it with “Host a website” once that is fixed.',
    'setup.v7.site.dnsOnly': '{domain} already exists here without a website, so setup left it as it was. Open the domain to add hosting.',
    'setup.v7.site.reasonUnknown': 'no reason was given.',
    'setup.v7.task.registrar': 'Point {domain} to your nameservers at the company where you registered it: {servers}. Until then, {domain} and its names do not open from these servers.',
    'setup.v7.task.webmailAddress': 'Webmail is installed but has no address of its own yet, so mailboxes cannot open it in a browser. Give it one in the webmail settings, which suggest a name; mail apps work meanwhile.',
    'setup.v7.action.ssl': 'Open SSL/TLS',
    'setup.v7.action.domain': 'Open the domain',
    'setup.v7.action.dns': 'Open the DNS page',
    'setup.v7.action.components': 'Open Components',
    'setup.v7.dbtool.on': 'The database tool was turned on to manage your databases in a browser. It listens on port 1925; you can turn it off in Components.',
    'setup.v7.dbtool.onNotReady': 'The database tool was turned on, but it cannot be reached yet. Components shows why and what to do; you can also turn it off there.',
    'setup.v7.dbtool.off': 'The database tool is off; the database engine is installed. {reason}',
    'setup.v7.dbtool.turnOn': 'Turn it on in Components.',
    'setup.v7.dbtool.unknown': 'The database engine is installed. Whether the database tool was turned on is not known; Components shows its state and turns it on.',

    // ---- the wizard opened for a purpose ----
    'setup.v7.purpose.mail': 'You are here to add mail to this server; only the mail steps change.',
    'setup.v7.purpose.dkim': 'You are here to make your mail’s signing key (DKIM); only the mail steps change.',
    'setup.v7.purpose.back': 'Back to where you came from',

    // ---- the DNS software of a server that already runs one ----
    'setup.v7.engine.fixed': 'DNS software: {engine}, already running; it is not changed here.',

    // ---- Components: adding mail in place (mail-only setup extension) ----
    'svc.mailSetup.title': 'Install {name}',
    'svc.mailSetup.titleDKIM': 'Make the mail signing key (DKIM)',
    'svc.mailSetup.intro': 'Mail is added to this server’s finished setup, here in this window. Nothing else in the setup is asked or changed.',
    'svc.mailSetup.hostname': 'Mail host name',
    'svc.mailSetup.hostnameHelp': 'The name mail programs connect to, such as {proposal}. Setup points it to this server.',
    'svc.mailSetup.hostnameJoined': '{first} is the first server’s mail name and stays with {domain}. This server’s mail uses its own name, such as {proposal}.',
    'svc.mailSetup.hostnameTaken': '{name} is already used by the first server or your nameservers. Use another name, such as {proposal}.',
    'svc.mailSetup.hostnameInvalid': 'Enter a full name, such as {proposal}.',
    'svc.mailSetup.hostnameFixed': 'Mail host name: {name}',
    'svc.mailSetup.review': 'Show the steps',
    'svc.mailSetup.reading': 'Reading what setup will do. Nothing is changed yet.',
    'svc.mailSetup.stepsTitle': 'What happens, in order',
    'svc.mailSetup.blocked': 'These steps cannot start yet:',
    'svc.mailSetup.confirm': 'I have read the steps. Start them now.',
    'svc.mailSetup.start': 'Start',
    'svc.mailSetup.running': 'Mail is being installed. You can close this window; the work goes on and this page shows it again.',
    'svc.mailSetup.done': 'Mail is installed and secured with {host}.',
    'svc.mailSetup.doneDKIM': 'The mail steps finished. The DNS page shows the signing key and its record.',
    'svc.mailSetup.failed': 'Installing mail stopped.',
    'svc.mailSetup.failedNext': 'Nothing more is started. Open server setup to see the cause and change the plan, or stop and keep the server as it was before this window.',
    'svc.mailSetup.stop': 'Stop and keep the server as it was',
    'svc.mailSetup.openSetup': 'Open server setup',
    'svc.mailSetup.readFailed': 'The steps could not be read, so nothing was changed. Try again.',
    'svc.mailSetup.busy': 'Another setup run is in progress on this server. Wait until it finishes, then try again.',
    'svc.mailSetup.unknown': 'The server’s answer did not arrive. This window reads the state again; nothing is started twice.',
    'svc.mailSetup.close': 'Close',
    "svc.mailSetup.checkAgain": "Check again",
    'setup.v8.names.mailHelpOwn': 'Mail needs a name of its own, made from this server’s panel name (for example mail.boston.{domain} for the panel boston.{domain}).',
    // Bag 1: why a certificate was not issued (lib/serverSetupGuidance setupCertificateCause).
    "setup.guide.certificateRequesting": "Requesting the certificate for {domain}. Nobody needs to act; this takes up to a few minutes.",
    "setup.guide.certificate.unresolved": "The certificate authority found that {domain} does not exist in public DNS or has no address there. You, the owner: make {domain} point to this server ({ip}) where the domain’s DNS is kept, wait until it resolves, then choose Review a revised plan.",
    "setup.guide.certificate.elsewhere": "{domain} points to {seen}, not to this server ({ip}), so the certificate authority checked another server. You, the owner: change the record of {domain} to {ip} where the domain’s DNS is kept, wait until it resolves, then choose Review a revised plan.",
    // Correction round, B1: setup’s own check saw the name point here shortly before, so the owner checks every nameserver instead.
    "setup.guide.certificate.unresolvedProven": "The certificate authority found no address for {domain}, although setup’s own check shortly before saw {domain} point to this server ({ip}). The authority asks the domain’s nameservers itself, and one of them may not give this record yet. You, the owner, or whoever keeps the domain’s DNS: make sure every nameserver of the domain answers for {domain} with {ip}, wait a few minutes, then choose Review a revised plan.",
    "setup.guide.certificate.elsewhereProven": "The certificate authority reached {seen} for {domain}, although setup’s own check shortly before saw {domain} point only to this server ({ip}). The authority asks the domain’s nameservers itself, and one of them may still give another address. You, the owner, or whoever keeps the domain’s DNS: make sure every nameserver of the domain answers for {domain} with {ip} only, wait a few minutes, then choose Review a revised plan.",
    "setup.guide.certificate.dns.caa_lookup": "The certificate authority could not look up the CAA records for {domain}: the domain’s nameservers gave it no usable answer. This is not a record that forbids the certificate. You, the owner, or whoever keeps the domain’s DNS: make sure every nameserver of the domain answers CAA queries (an empty answer is fine), then choose Review a revised plan.",
    "setup.guide.certificate.dns.dnssec": "The certificate authority could not validate the DNSSEC signatures for {domain}, so it does not trust the domain’s DNS answers. You, the owner, or whoever keeps the domain’s DNS: make sure the DS record at your registrar matches the zone’s current signing key, or remove that DS record if the zone is not signed, then choose Review a revised plan.",
    "setup.guide.certificate.port80": "The certificate authority reached this server ({ip}) for {domain} but could not complete its check on port 80. You, the owner: make sure nothing between the internet and this server blocks port 80, such as your server provider’s firewall, then choose Review a revised plan.",
    "setup.guide.certificate.challenge": "The certificate authority reached an address for {domain} but could not complete its check on port 80 there: the name points to another server, or port 80 is blocked on the way. You, the owner: check both, then choose Review a revised plan.",
    "setup.guide.certificate.unreachable": "This server could not reach the certificate authority, so nothing about {domain} was checked. You, the administrator: check that this server can open HTTPS connections to the internet and resolve names, then choose Review a revised plan.",
    "setup.guide.certificate.refused.rate_limited": "The certificate authority refuses {domain} for now: too many certificates or failed attempts for it recently (its rate limit). You, the owner: wait, the limit clears by itself within an hour to a week, then choose Review a revised plan.",
    "setup.guide.certificate.refused.caa": "The certificate authority refused {domain}: a CAA record of the domain does not allow it. You, the owner: where the domain’s DNS is kept, remove that CAA record or allow letsencrypt.org in it, then choose Review a revised plan.",
    "setup.guide.certificate.refused.rejected_name": "The certificate authority does not issue certificates for {domain}. You, the owner: give it a name under a public domain in a revised plan.",
    "setup.guide.certificate.refused.contact": "The certificate authority refused the contact e-mail address, which is your administrator account’s address. You, the owner: change it to a working address, then choose Review a revised plan.",
    "setup.guide.certificate.refused.other": "The certificate authority refused the certificate for {domain} for a reason setup does not recognise. You, the administrator: read the end of /var/log/letsencrypt/letsencrypt.log on this server, then choose Review a revised plan.",
    "setup.guide.certificate.unknown": "Setup could not tell why the certificate for {domain} was not issued; nothing is known to be wrong with the name. You, the administrator: read the end of /var/log/letsencrypt/letsencrypt.log on this server for the authority’s answer, then choose Review a revised plan.",
} as const;

export type SetupOwnerScreenKey = keyof typeof enSetupOwnerScreens;
