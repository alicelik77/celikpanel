// Site (alpha.132): what the site is and how requests reach it — the old
// Hosting type, PHP and Redirects, one below the other. The insides are
// unchanged; the section's own redesign (D4, D5) comes in a later release.
// Programs and AI & automation have their own section since alpha.138
// (ProgramsSection.tsx), Applications its own since 13 Dec 2026
// (AppsSection.tsx).
// Site: sitenin ne olduğu ve isteklerin ona nasıl ulaştığı; eski barındırma
// tipi, PHP ve yönlendirmeler alt alta.
import { lazy } from 'react';
import { HostingTypePanel } from '../../HostingTypePanel';
import { DomainPHPSettings } from '../../DomainPHPSettings';
import { SectionParts, type DomainSectionProps } from '../SectionParts';

// Fetched when the section opens, as when it was a tab.
// Bölüm açılınca getirilir.
const DomainSiteRedirects = lazy(() => import('../../DomainSiteFeatures').then((module) => ({ default: module.DomainSiteRedirects })));

export function SiteSection({ domain, parts, part, role, isTeamMember, go, onPhpVersionChange }: DomainSectionProps) {
    const id = domain.id;
    const name = domain.domain_name;
    return (
        <SectionParts section="site" parts={parts} part={part} go={go} render={({ id: partId, readOnly }) => {
            switch (partId) {
                case 'type':
                    return <HostingTypePanel domainId={id} domainName={name} />;
                case 'php':
                    return (
                        <DomainPHPSettings
                            domainId={id}
                            domainName={name}
                            currentVersion={domain.php_version ?? ''}
                            onVersionChange={onPhpVersionChange}
                            readOnly={readOnly}
                            isAdditionalUser={isTeamMember}
                            isAdmin={role === 'admin'}
                        />
                    );
                case 'redirects':
                    return <DomainSiteRedirects domainId={id} domainName={name} readOnly={readOnly} isAdmin={role === 'admin'} />;
                default:
                    return null;
            }
        }} />
    );
}
