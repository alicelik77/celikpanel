// SCREEN catalogue part "domainSubdomains" (24 December 2026): a domain that
// has subdomains is not deleted. The window in place of the delete question and
// the server's refusal (err.DOMAIN_HAS_SUBDOMAINS), a deletion an earlier
// release began that waits for a subdomain, and nothing created under a domain
// that is being deleted (err.PARENT_DOMAIN_UNAVAILABLE).
//
// Also what a row of the Domains list says of its place and of its lock.
//
// "domainSubdomains" ekran parçası: alt alan adı olan alan adı silinmez.

export const enDomainSubdomainsScreens = {
    'domains.subdomainOf': 'subdomain of {name}',
    'domains.ssl.active': 'SSL certificate active',
    'domains.ssl.none': 'No SSL certificate',
    'domains.ssl.activeUntil': 'SSL certificate active · last day {date}',
    'domains.ssl.activeRenews': 'SSL certificate active · last day {date}, renews by itself',
    'domains.ssl.expiredOn': 'SSL certificate expired · last day {date}',
    'domains.ssl.notUsed': 'There is an SSL certificate, but the site does not use it',
    'domains.ssl.ends': 'SSL ends in {n} days',
    'domains.ssl.endsOne': 'SSL ends in 1 day',
    'domains.ssl.endsToday': 'SSL ends in less than a day',
    'domains.ssl.expired': 'SSL has expired',
    'domains.ssl.notRenewed': '{text}, renewal failed',
    'domains.subdomains.title': '{name} cannot be deleted now',
    'domains.subdomains.show': 'Show in the list',
    'domains.subdomains.more': '{names} and {n} more',
    'err.DOMAIN_HAS_SUBDOMAINS.dns': 'The address of {names} is kept in this domain’s DNS; if {domain} is deleted, it stops working too. Delete {names} first.',
    'err.DOMAIN_HAS_SUBDOMAINS.dns_many': 'This domain has {count} subdomains: {names}. Their addresses are kept in this domain’s DNS; if {domain} is deleted, they stop working too. Delete them first.',
    'err.DOMAIN_HAS_SUBDOMAINS.linked': '{names} is a subdomain of this domain, and {domain} can be deleted only after it. Delete {names} first.',
    'err.DOMAIN_HAS_SUBDOMAINS.linked_many': 'This domain has {count} subdomains: {names}. {domain} can be deleted only after them. Delete them first.',
    'err.DOMAIN_HAS_SUBDOMAINS.hidden': 'Nothing was deleted: under {domain} there are subdomains of another account ({count}). They must be deleted first; ask the server administrator.',
    'err.PARENT_DOMAIN_UNAVAILABLE': 'Nothing was created: the domain above {domain} is being deleted or is not ready yet. Look at its state on the Domains page, then try again.',
    'domains.deletionReason.deletion_waits_for_subdomains': 'This deletion was started, but it cannot end while the domain has a subdomain: {names}. Delete the subdomain first; this deletion then goes on by itself. If the domain is still listed after a few minutes, use “Retry this deletion”.',
    'domains.deletionReason.deletion_waits_for_subdomains.hidden': 'This deletion was started, but it cannot end while the domain has a subdomain of another account. The server administrator deletes that first; this deletion then goes on by itself.',
} as const;

export type DomainSubdomainsScreenKey = keyof typeof enDomainSubdomainsScreens;
