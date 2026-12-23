import { useI18n } from '../i18n';
import { lastKnown, useRemote } from '../lib/remote';
import { MailSendingAddresses, type MailHostRecord, type SendingAddress } from './MailSendingAddresses';
import { Button } from './ui';

// The end of server setup on a server with a mail server (23 Dec 2026): the
// reverse name of each address mail leaves from is still to do when it is
// wrong or missing. The same block and words as the deliverability card; the
// setup is finished and does not wait for it.
//
// Kurulumun sonunda posta icin kalan is: adreslerin ters adi. Kurulum beklemez.

const URL = '/api/v1/setup/mail-addresses';

export interface SetupMailAddressesView {
    expected_ptr: string;
    addresses: SendingAddress[];
    host_records: MailHostRecord[];
    host_added: MailHostRecord | null;
}

export function decodeSetupMailAddresses(raw: unknown): SetupMailAddressesView {
    const view = raw as { expected_ptr?: unknown; addresses?: unknown; host_records?: unknown; host_added?: unknown } | null;
    if (!view || typeof view.expected_ptr !== 'string' || (view.addresses && !Array.isArray(view.addresses)) || (view.host_records && !Array.isArray(view.host_records))) throw new Error('setup mail addresses');
    return {
        expected_ptr: view.expected_ptr,
        addresses: (view.addresses ?? []) as SendingAddress[],
        host_records: (view.host_records ?? []) as MailHostRecord[],
        host_added: (view.host_added ?? null) as MailHostRecord | null,
    };
}

const TODO = ['missing', 'wrong_name', 'other_name', 'host_record', 'not_public'];

/** What the ready screen knows: the reading, whether it answers for the reverse names, and whether something is left to do. */
export function useSetupMailAddresses(wanted: boolean) {
    const { remote, reading, retry } = useRemote(wanted ? URL : null, decodeSetupMailAddresses, { init: { cache: 'no-store' } });
    const view = lastKnown(remote)?.value ?? null;
    const answers = !!view && view.addresses.length > 0;
    const todo = answers && (view.addresses.some((a) => TODO.includes(a.code)) || view.host_records.some((r) => r.state !== 'pending'));
    const unknown = answers && view.addresses.some((a) => a.code === 'unknown');
    return { view, reading, retry, answers, todo, unknown };
}

export function SetupMailAddresses({ state }: { state: ReturnType<typeof useSetupMailAddresses> }) {
    const { t } = useI18n();
    if (!state.view || (!state.todo && !state.unknown)) return null;
    return (
        <section aria-labelledby="setup-mail-addresses" className={`rounded-lg border p-4 text-sm leading-6 ${state.todo ? 'border-warning-mark/50' : 'border-border'}`} data-setup-mail-addresses={state.todo ? 'todo' : 'unknown'}>
            <h3 id="setup-mail-addresses" className="font-semibold">{t(state.todo ? 'mail.addr.setup.title' : 'mail.addr.setup.unknown')}</h3>
            {state.todo && <p className="mt-1 max-w-[75ch] text-fg-muted">{t('mail.addr.setup.rest')}</p>}
            <MailSendingAddresses
                healthURL={URL}
                expected={state.view.expected_ptr}
                addresses={state.view.addresses}
                hostRecords={state.view.host_records}
                spf={null}
                added={state.view.host_added}
                admin
            />
            <Button type="button" variant="secondary" className="mt-4" loading={state.reading} disabled={state.reading} onClick={() => void state.retry()}>{t('mail.addr.setup.again')}</Button>
        </section>
    );
}
