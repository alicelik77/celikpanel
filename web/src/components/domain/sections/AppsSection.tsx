// Applications (owner, 13 Dec 2026): ready-made applications and the
// WordPress tools, in a section of their own right after Site, there for
// every website whatever its type or plan. The welcome page a new PHP site
// shows sends its owner to "the Applications section"; it is always found.
// What it holds follows the site's type and the reader's rights, and each
// state is said once, with the reason, who acts and the next step (D-024):
//   - the application installer closed for this subscription (a customer or a
//     reseller; the administrator is never refused it): who opens it. On a PHP
//     site with the WordPress tools open, the tools and one line instead;
//   - not a PHP site: applications are installed on a PHP site, so the next
//     step is the site type, or first Programs when the domain holds a
//     program or an AI app (the server keeps the type while one is there:
//     cmd/panel/hosting_transition.go);
//   - a PHP site: the catalogue and the WordPress tools (each draws itself
//     only where it has something to show).
// Nothing here changes anything; the server refuses the same cases anyway.
//
// Uygulamalar: hazır uygulamalar ve WordPress araçları, Site'nin hemen
// ardından kendi bölümünde; her web sitesinde vardır. İçeriği sitenin türüne
// ve okurun haklarına göre değişir; her durum bir kez, nedeni, kimin yapacağı
// ve sonraki adımıyla söylenir. Burada hiçbir şey değişmez.
import { lazy } from 'react';
import { ArrowRight } from 'lucide-react';
import { useI18n } from '../../../i18n';
import { Guidance } from '../../kit/rows/Guidance';
import { whoWord } from '../../kit/words';
import { Button } from '../../ui';
import { SectionParts, type DomainSectionProps } from '../SectionParts';

// Each is fetched when the section opens.
// Her biri bölüm açılınca getirilir.
const DomainAppsPanel = lazy(() => import('../../DomainAppsPanel').then((module) => ({ default: module.DomainAppsPanel })));
const WordPressToolsPanel = lazy(() => import('../../WordPressToolsPanel').then((module) => ({ default: module.WordPressToolsPanel })));

// The site types whose domain runs a program or an AI app as the site.
const PROGRAM_SITES: readonly string[] = ['runtime_app', 'service_app'];

export function AppsSection({ domain, parts, part, role, open, go }: DomainSectionProps) {
    const { t } = useI18n();
    const type = domain.project_type || 'php';
    const admin = role === 'admin';
    // The installer needs the plan's right and the Store's access; the
    // administrator needs neither (cmd/panel/entitlements.go).
    const installs = admin || open('app_installer');
    const tools = admin || open('wordpress_tools');
    const reseller = role === 'reseller';
    const closedTitle = t(reseller ? 'apps.closed.title.reseller' : 'apps.closed.title.customer');
    const closedNext = t(reseller ? 'apps.closed.next.reseller' : 'apps.closed.next.customer');
    const holdsProgram = PROGRAM_SITES.includes(type) || domain.holds_program === true || domain.holds_app === true;

    return (
        <SectionParts section="apps" parts={parts} part={part} go={go} render={() => {
            if (!installs && (!tools || type !== 'php')) {
                return (
                    <Guidance tone="blocked" titleAs="h2" live="off" data-apps-closed={reseller ? 'reseller' : 'customer'}
                        title={closedTitle}
                        who={reseller ? whoWord(t, 'administrator') : t('apps.closed.who.customer')}
                        next={closedNext}
                        then={t('apps.closed.then')} />
                );
            }
            if (type !== 'php') {
                return (
                    <Guidance tone="blocked" titleAs="h2" live="off" data-apps-needs-php={holdsProgram ? 'program' : 'type'}
                        title={t(holdsProgram ? 'apps.needsPHP.titleProgram' : 'apps.needsPHP.title')}
                        who={whoWord(t, 'you')}
                        next={t(holdsProgram ? 'apps.needsPHP.nextProgram' : 'apps.needsPHP.next')}
                        then={t('apps.needsPHP.then')}
                        action={(
                            <Button type="button" icon={ArrowRight}
                                onClick={() => go(holdsProgram ? { section: 'programs' } : { section: 'site', part: 'type' })}>
                                {t(holdsProgram ? 'apps.needsPHP.openPrograms' : 'apps.needsPHP.openType')}
                            </Button>
                        )} />
                );
            }
            return (
                <>
                    {installs
                        ? <DomainAppsPanel domainId={domain.id} domainName={domain.domain_name} />
                        : <p className="max-w-[75ch] text-sm text-fg-muted" data-apps-closed-line="">{closedTitle} {closedNext}</p>}
                    {tools && <WordPressToolsPanel domainId={domain.id} />}
                </>
            );
        }} />
    );
}
