// E-posta (alpha.132): the domain's mail, as the Mail tab was.
// E-posta: alan adının postası, eski Posta sekmesi gibi.
import { DomainMailManager } from '../../DomainMailManager';
import { replaceCurrentRouterURL, useLocation } from '../../../router';
import { MAIL_BACK_PARAM } from '../sections';
import { SectionParts, type DomainSectionProps } from '../SectionParts';

export function MailSection({ domain, parts, part, go, canView }: DomainSectionProps) {
    // Which job of "Bring mail back" is on the screen stands in the address, so
    // that a reload shows its result again. The server shows it only to who
    // started it and may still see the mailboxes.
    const { pathname, search, hash } = useLocation();
    const job = new URLSearchParams(search).get(MAIL_BACK_PARAM) ?? '';
    const keepJob = (next: string) => {
        const params = new URLSearchParams(search);
        if (next) params.set(MAIL_BACK_PARAM, next);
        else params.delete(MAIL_BACK_PARAM);
        const query = params.toString();
        replaceCurrentRouterURL(`${pathname}${query ? `?${query}` : ''}${hash}`);
    };
    return (
        <SectionParts section="mail" parts={parts} part={part} go={go} render={({ readOnly }) => (
            <DomainMailManager domainId={domain.id} domainName={domain.domain_name} readOnly={readOnly} showBackups={canView('backups')}
                backJob={/^[0-9a-f]{32}$/.test(job) ? job : ''} onBackJob={keepJob} />
        )} />
    );
}
