import type { ReactNode } from 'react';
import { useI18n } from '../i18n';
import type { TranslationKey } from '../i18n/en';
import { apiErrorText, readApiError } from '../lib/apiError';
import { confirmAction } from '../lib/confirmAction';
import { refreshRemote } from '../lib/remote';
import { flowSteps, sendWithSteps } from '../lib/requestProgress';
import { Link } from '../router';
import { ConnectionDetails, type ConnectionRow } from './ConnectionDetails';
import { spfProblemText } from '../lib/spfProblem';
import { Button } from './ui';

// What is wrong with the addresses this server's mail leaves from (23 Dec
// 2026), under the deliverability card's lines: which address, what is there,
// what it must be and who changes it. The reverse name is the hosting
// provider's; the missing AAAA record of the mail server's name is one press
// when its zone is here. A record that is there is never changed.
//
// Postanın çıktığı adreslerde yanlış olan: hangi adres, şimdi ne var, ne
// olmalı, kim değiştirir.

export interface SendingAddress {
    family: string;
    ip: string;
    code: string;
    ptr?: string;
    expected?: string;
}

export interface MailHostRecord {
    state: string;
    name: string;
    type: string;
    content: string;
    zone?: string;
    editor_path?: string;
    present?: string[];
    can_add?: boolean;
}

// The domain's SPF record does not let every address of this server send.
export interface SPFMissesIPv6 {
    name: string;
    /** The addresses it lacks. */
    ip: string;
    current: string;
    /** The completed record; empty when the owner has to look at it (problem). */
    suggested: string;
    problem?: string;
    /** The terms this server needs in the record. */
    needs?: string;
}

interface Props {
    /** The reading this block belongs to; read again after the button. */
    healthURL: string;
    /** The name every reverse name must be. */
    expected: string;
    addresses: SendingAddress[];
    hostRecords: MailHostRecord[];
    spf: SPFMissesIPv6 | null;
    /** The AAAA record CelikPanel added by itself, while it is in the zone. */
    added?: MailHostRecord | null;
    admin: boolean;
}

const REFUSED = ['missing', 'wrong_name'];
const SAID = [...REFUSED, 'other_name', 'unknown', 'not_public', 'no_host_name'];

function Problem({ id, quiet, children }: { id: string; quiet?: boolean; children: ReactNode }) {
    return (
        <div data-mail-address-problem={id} className={`mt-3 space-y-2 rounded-lg px-3 py-3 text-sm text-fg ${quiet ? 'border border-border' : 'bg-warning-mark/20'}`}>
            {children}
        </div>
    );
}

export function MailSendingAddresses({ healthURL, expected, addresses, hostRecords, spf, added, admin }: Props) {
    const { t } = useI18n();
    const family = (name: string) => (name === 'ipv6' ? 'IPv6' : 'IPv4');

    const said = addresses.filter((a) => SAID.includes(a.code));
    const refused = said.filter((a) => REFUSED.includes(a.code));
    const toSet = said.filter((a) => REFUSED.includes(a.code) || a.code === 'other_name');
    const notes = said.filter((a) => !toSet.includes(a));
    const sentence = (a: SendingAddress) => t(`mail.addr.${a.code}` as TranslationKey, { ip: a.ip, ptr: a.ptr ?? '', host: a.expected || expected });

    const add = async (record: MailHostRecord) => {
        await confirmAction({
            title: t('mail.addr.addTitle'),
            message: t('mail.addr.addConfirm', { record: `${record.name} ${record.type} ${record.content}`, zone: record.zone ?? '' }),
            confirmLabel: t('mail.addr.add', { type: record.type }),
            progressTitle: t('opstep.dns.saveTitle', { name: record.zone ?? record.name }),
            action: async (report) => {
                try {
                    const res = await sendWithSteps(report, flowSteps(t, 'dns', ['check!', 'save', 'publish']), t, 'dns',
                        (headers) => fetch('/api/v1/dns/mail-host-address', {
                            method: 'POST',
                            headers: { ...headers, 'Content-Type': 'application/json' },
                            body: JSON.stringify({ name: record.name, content: record.content }),
                        }));
                    if (!res.ok) {
                        const error = await readApiError(res);
                        const reason = apiErrorText(error, t);
                        return error.code?.startsWith('MAIL_HOST_ADDRESS_') ? { state: 'blocked', reason } : { state: 'failed', reason };
                    }
                    const answer = await res.json() as { already?: boolean; publication?: string };
                    if (answer.already) return { state: 'done', message: t('mail.addr.already') };
                    if (answer.publication === 'publishing') return { state: 'done', message: t('dns.savedPublishing') };
                    return { state: 'done', message: t('mail.addr.added') };
                } catch {
                    return { state: 'unknown', reason: t('common.resultUnknown') };
                } finally {
                    refreshRemote(healthURL);
                }
            },
        });
    };

    // Only the server's administrator can change these: everyone else gets one
    // sentence with who acts.
    if (!admin) {
        const faulty = [...new Set([...refused.map((a) => a.ip), ...hostRecords.filter((r) => r.state !== 'pending').map((r) => r.content)])];
        return (
            <>
                {faulty.length > 0 && <Problem id="contact"><p className="max-w-[75ch]">{t('mail.addr.contact', { ips: faulty.join(', ') })}</p></Problem>}
                {spf && <SPFProblem spf={spf} />}
            </>
        );
    }

    const rows: ConnectionRow[] = toSet.map((a) => ({
        id: a.family,
        label: t('mail.addr.row.address', { family: family(a.family) }),
        values: [{ text: a.ip, copyName: t('mail.addr.row.address', { family: family(a.family) }) }],
    }));
    rows.push({ id: 'name', label: t('mail.addr.row.reverse'), values: [{ text: expected, copyName: t('mail.addr.row.reverse') }] });

    // Some providers take a reverse name only once it leads to the address, so
    // a record that is missing or not seen yet comes first.
    const recordOf = (a: SendingAddress) => hostRecords.find((r) => r.type === (a.family === 'ipv6' ? 'AAAA' : 'A'));

    return (
        <>
            {added && <p className="mt-3 max-w-[75ch] text-sm text-fg-muted [overflow-wrap:anywhere]" data-mail-host-added="">{t('mail.addr.addedByPanel', { name: added.name, type: added.type, ip: added.content })}</p>}
            {hostRecords.map((record) => <HostRecordProblem key={record.type} record={record} onAdd={() => void add(record)} />)}
            {toSet.length > 0 && (
                <Problem id="reverse" quiet={refused.length === 0}>
                    {toSet.map((a) => <p key={a.ip} className="max-w-[75ch] [overflow-wrap:anywhere]">{sentence(a)}</p>)}
                    {refused.length > 0 && <p className="max-w-[75ch] font-medium [overflow-wrap:anywhere]">{t('mail.addr.refused', { ips: refused.map((a) => a.ip).join(', ') })}</p>}
                    {toSet.map(recordOf).map((record) => record && (
                        <p key={record.type} className="max-w-[75ch] [overflow-wrap:anywhere]" data-mail-record-first={record.type}>{t('mail.addr.recordFirst', { name: record.name, type: record.type, ip: record.content })}</p>
                    ))}
                    <p className="max-w-[75ch] text-fg-muted">{t('mail.addr.provider')}</p>
                    <ConnectionDetails title={t('mail.addr.reverseTitle')} rows={rows} data-mail-reverse="" />
                </Problem>
            )}
            {spf && <SPFProblem spf={spf} />}
            {notes.length > 0 && (
                <Problem id="notes" quiet>
                    {notes.map((a) => <p key={a.ip} className="max-w-[75ch] text-fg-muted [overflow-wrap:anywhere]">{sentence(a)}</p>)}
                </Problem>
            )}
        </>
    );
}

function HostRecordProblem({ record, onAdd }: { record: MailHostRecord; onAdd: () => void }) {
    const { t } = useI18n();
    const vars = { name: record.name, type: record.type, ip: record.content, zone: record.zone ?? '', present: (record.present ?? []).join(', ') };
    if (record.state === 'pending') {
        return <Problem id="host-pending" quiet><p role="status" className="max-w-[75ch] [overflow-wrap:anywhere]">{t('mail.addr.host.pending', vars)}</p></Problem>;
    }
    const other = record.state === 'other';
    const next = other ? 'mail.addr.host.otherNext' : record.can_add ? 'mail.addr.host.addNext' : record.zone ? 'mail.addr.host.zoneNext' : 'mail.addr.host.elsewhereNext';
    return (
        <Problem id={`host-${record.state}`}>
            <p className="max-w-[75ch] [overflow-wrap:anywhere]">{t(other ? 'mail.addr.host.other' : 'mail.addr.host.missing', vars)}</p>
            <p className="max-w-[75ch] text-fg-muted [overflow-wrap:anywhere]">{t(next, vars)}</p>
            <ConnectionDetails
                title={t('mail.addr.recordTitle')}
                data-mail-host-record={record.type}
                rows={[
                    { id: 'name', label: t('mail.addr.row.name'), values: [{ text: record.name, copyName: t('mail.addr.row.name') }] },
                    { id: 'type', label: t('mail.addr.row.type'), words: record.type },
                    { id: 'value', label: t('mail.addr.row.value'), values: [{ text: record.content, copyName: t('mail.addr.row.value') }] },
                ]}
            />
            {record.can_add && <Button type="button" variant="primary" onClick={onAdd}>{t('mail.addr.add', { type: record.type })}</Button>}
            {!record.can_add && record.zone && record.editor_path && (
                <p><Link to={record.editor_path} className="text-primary hover:underline">{t('hostDNS.openZone', { zone: record.zone })}</Link></p>
            )}
        </Problem>
    );
}

function SPFProblem({ spf }: { spf: SPFMissesIPv6 }) {
    const { t } = useI18n();
    return (
        <Problem id="spf">
            {spf.problem ? <p className="max-w-[75ch] [overflow-wrap:anywhere]">{t(spfProblemText(spf.problem), { name: spf.name, ips: spf.ip })}</p> : <>
                <p className="max-w-[75ch] [overflow-wrap:anywhere]">{t('mail.addr.spf', { ip: spf.ip, name: spf.name })}</p>
                <p className="max-w-[75ch] text-fg-muted">{t('mail.addr.spfNext')}</p>
            </>}
            <ConnectionDetails
                title={t('mail.addr.spfTitle')}
                data-mail-spf-ipv6=""
                rows={[
                    { id: 'name', label: t('mail.addr.row.name'), values: [{ text: spf.name, copyName: t('mail.addr.row.name') }] },
                    { id: 'type', label: t('mail.addr.row.type'), words: 'TXT' },
                    { id: 'now', label: t('mail.addr.row.now'), words: <code className="whitespace-pre-line font-mono text-xs [overflow-wrap:anywhere]">{spf.current}</code> },
                    ...(spf.suggested ? [{ id: 'value', label: t('mail.addr.row.newValue'), values: [{ text: spf.suggested, copyName: t('mail.addr.row.newValue') }] }] : []),
                    ...(!spf.suggested && spf.needs ? [{ id: 'needs', label: t('mailauth.value.needs'), values: [{ text: spf.needs, copyName: t('mailauth.value.needs') }] }] : []),
                ]}
            />
        </Problem>
    );
}
