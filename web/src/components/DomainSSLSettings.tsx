import { useState, useEffect, useMemo, useRef } from 'react';
import { Shield, CheckCircle, AlertTriangle, XCircle, Lock, Upload, Unlink, RefreshCw } from 'lucide-react';
import { showToast } from './Toast';
import { useI18n } from '../i18n';
import { formatDate, formatDateTime, formatTime } from '../lib/dateFormat';
import { Button, Checking, CouldNotCheck, ErrorBanner, Field, FormActions, FormSection, ResultUnknown, inputClass } from './ui';
import type { TranslationKey } from '../i18n/en';
import { apiErrorText, readApiError, type ApiError } from '../lib/apiError';
import { CertificateIssueNotice, isCertificateIssueFailure } from './CertificateIssueNotice';
import { CopyCommand } from './CopyCommand';
import { useAuth } from '../auth/AuthContext';
import { CertificateReachNotice } from './CertificateReachNotice';
import { certificateReachGate, decodeCertificateReach, type CertificateReachGate } from '../lib/certificateNames';
import { decodeListIn, invalidate, lastKnown, useRemote } from '../lib/remote';
import { useNavigate } from '../router';
import { CertificateCoverage, type CoverageActions } from './domain/CertificateCoverage';
import { coverageURL, decodeCoverage } from './domain/coverageLines';
import { formatHSTSRemainingSeconds } from '../lib/hstsRemaining';
import { sslTier, sslTierLabelFor } from '../lib/sslTier';
import { useLostAnswer } from '../lib/lostAnswer';
import { renewalGuidance, renewalLabelKey, withRenewalStatus, type SiteRenewalState } from '../lib/sslRenewal';
import { PasswordInput } from './PasswordInput';
import { confirmAction, followOperation } from '../lib/confirmAction';
import { flowSteps, followRequestProgress, resumeRequestProgress, sendWithSteps, sslIssueSteps } from '../lib/requestProgress';
import { answerWasLost } from '../lib/requestIdentity';
import { useDraft } from './kit/save/draft';
import { ChangedMark, SaveBar, ServerMovedNote, changedRowClass } from './kit/save/SaveBar';
import { useSaveWords } from './kit/save/words';

interface DomainSSLSettingsProps {
    domainId: number;
    domainName: string;
    mailAvailable: boolean | null;
    readOnly?: boolean;
    onCertificateChange?: (status: SSLRuntimeSummary) => void;
    /**
     * What the subscription's rights hold (alpha.117, D-042): a free
     * certificate, an uploaded one. A closed source is not offered; the
     * server refuses it anyway.
     */
    acmeOpen?: boolean;
    customOpen?: boolean;
}

export interface SSLRuntimeSummary {
    activated: boolean;
    usable: boolean;
}

interface SSLCertificate {
    id: number;
    type: string;
    provider_id?: string | null;
    issuer: string;
    subject: string;
    issued_at: string;
    expires_at: string;
    days_until_expiry: number;
    auto_renew: boolean;
    renewal_status: string;
    status: string;
    dns_names?: string[] | null;
    activated: boolean;
    usable: boolean;
    trust_status: 'trusted' | 'untrusted' | 'unknown' | 'invalid';
    trust_error?: string;
    activation_pending: boolean;
    dependents_pending: boolean;
    waiting_for_owner?: boolean;
    // certificate | certificate_validation (additive; D-031 step 1b).
    waiting_for_owner_reason?: string;
    // operating_system | panel (additive; D-040): who renews it.
    renewal_owner?: string;
    // automatic | reissue (additive): how a certificate of an earlier
    // release reaches the operating system's renewal.
    legacy_move?: string;
    renewal?: SiteRenewalState | null;
    renewal_read_error?: string;
}

interface SSLSettings {
    force_https: boolean;
    hsts_enabled: boolean;
    hsts_max_age: number;
    hsts_retire_after?: string | null;
    // Additive (2026-10-14): the time left on the server's clock when it answered.
    hsts_retire_remaining_seconds?: number | null;
}

// The certificate's settings as one block (alpha.132; owner, 8 Nov 2026:
// nothing is saved by clicking a setting). Three addresses keep them:
// renewal, the HTTPS settings (force HTTPS, HSTS and its duration together)
// and the mail certificate. `auto_renew` means something only for a
// certificate the panel requests; `secure_mail` is null while not known.
// Sertifikanın ayarları tek blok: üç adreste tutulur; Kaydet değişenleri sırayla gönderir.
interface CertificateSettings {
    auto_renew: boolean;
    force_https: boolean;
    hsts_enabled: boolean;
    hsts_max_age: number;
    secure_mail: boolean | null;
}

type SettingsPart = 'renewal' | 'https' | 'mail';

// How a Save of the block ended, part by part (D-024): what was saved, the
// part the server refused with its reason, the part whose answer was lost
// (not known), and what was not sent because an earlier part did not go
// through. Kaydet'in parça parça nasıl bittiği.
interface SettingsReport {
    saved: SettingsPart[];
    refused?: { part: SettingsPart; problem: ApiError };
    unknown?: SettingsPart;
    notSent: SettingsPart[];
}

// The mail certificate's steps; the server names the ones it runs ("site" only
// for a domain whose mail programs are told its own mail name).
const MAIL_CERT_STEPS = ['check!', 'mail_tls', 'tlsa', 'site'];

const PART_WORDS: Record<SettingsPart, TranslationKey> = {
    renewal: 'ssl.save.part.renewal',
    https: 'ssl.save.part.https',
    mail: 'ssl.save.part.mail',
};

interface SSLData {
    domain_id: number;
    domain_name: string;
    has_certificate: boolean;
    certificate?: SSLCertificate;
    settings: SSLSettings;
    managed_names?: string[] | null;
}

interface SSLProvider {
    id: string;
    name: string;
    note: string;
    needs_eab: boolean;
}

// The line under the certificate authority, in the reader's language (the
// lab's S5: the server's own note is English); an authority without a line
// here shows none.
const PROVIDER_NOTES: Record<string, TranslationKey> = {
    letsencrypt: 'ssl.providerNote.letsencrypt',
    zerossl: 'ssl.providerNote.zerossl',
    google: 'ssl.providerNote.google',
};

const HSTS_PRESETS = [
    { seconds: 300, label: 'ssl.hstsMaxAge.fiveMinutes' },
    { seconds: 86400, label: 'ssl.hstsMaxAge.oneDay' },
    { seconds: 604800, label: 'ssl.hstsMaxAge.oneWeek' },
    { seconds: 2592000, label: 'ssl.hstsMaxAge.oneMonth' },
    { seconds: 15552000, label: 'ssl.hstsMaxAge.sixMonths' },
    { seconds: 31536000, label: 'ssl.hstsMaxAge.oneYear' },
] as const satisfies ReadonlyArray<{ seconds: number; label: TranslationKey }>;

const INITIAL_HSTS_MAX_AGE = 300;

// What this screen reads. Each answer is the contract or it is unknown: a
// missing `has_certificate` is not "no certificate", a missing `secure_mail`
// is not "mail is not secured", and an unreadable authority list is not "only
// Let's Encrypt".
// Bu ekranın okudukları. Her yanıt ya sözleşmedir ya da bilinmeyendir: eksik
// `has_certificate` "sertifika yok" değildir.
export function decodeSSLData(raw: unknown): SSLData {
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) throw new Error('shape');
    const body = raw as Record<string, unknown>;
    const settings = body.settings as Record<string, unknown> | null | undefined;
    if (
        typeof body.has_certificate !== 'boolean' ||
        !settings || typeof settings !== 'object' ||
        typeof settings.force_https !== 'boolean' ||
        typeof settings.hsts_enabled !== 'boolean' ||
        typeof settings.hsts_max_age !== 'number'
    ) {
        throw new Error('field');
    }
    if (body.has_certificate && (!body.certificate || typeof body.certificate !== 'object')) throw new Error('certificate');
    if (body.certificate && typeof body.certificate === 'object') {
        return { ...body, certificate: withRenewalStatus(body.certificate) } as unknown as SSLData;
    }
    return raw as SSLData;
}

function decodeSecureMail(raw: unknown): boolean {
    if (!raw || typeof raw !== 'object' || typeof (raw as { secure_mail?: unknown }).secure_mail !== 'boolean') {
        throw new Error('shape');
    }
    return (raw as { secure_mail: boolean }).secure_mail;
}

const SSL_PROVIDERS_URL = '/api/v1/ssl/providers';
const decodeProviders = (raw: unknown) => decodeListIn<SSLProvider>(raw, 'providers');
const NO_PROVIDERS: SSLProvider[] = [];

export function DomainSSLSettings({
    domainId,
    domainName,
    mailAvailable,
    readOnly = false,
    onCertificateChange,
    acmeOpen = true,
    customOpen = true,
}: DomainSSLSettingsProps) {
    const { t, locale } = useI18n();
    const say = useSaveWords();
    // Who acts on the renewal box is the reader; the account's own address
    // is the request form's contact unless another is typed.
    const { role, user } = useAuth();
    const isAdministrator = role === 'admin';
    // Another domain is another address: its answer never appears under this
    // one, and an answer for the domain just left is dropped.
    // Başka alan adı başka adrestir: yanıtı bunun altında görünmez.
    const ssl = useRemote(`/api/v1/domains/${domainId}/ssl`, decodeSSLData);
    // What the certificate protects (alpha.134): read beside the certificate
    // and again after every change of it.
    // Sertifikanın neyi koruduğu: sertifikayla birlikte ve her değişiklikten sonra okunur.
    const coverage = useRemote(`${coverageURL(domainId)}`, decodeCoverage, { init: { cache: 'no-store' } });
    const navigate = useNavigate();
    const mailState = useRemote(mailAvailable === true ? `/api/v1/domains/${domainId}/ssl/mail` : null, decodeSecureMail);
    const providersRead = useRemote(SSL_PROVIDERS_URL, decodeProviders);
    const [clockMs, setClockMs] = useState(() => Date.now());
    const [issuing, setIssuing] = useState(false);
    const [email, setEmail] = useState('');
    const [autoRenew, setAutoRenew] = useState(true);
    // alpha.134: mail.<domain> is in a request by default when it points
    // here (the server decides with its own check); the person can leave it out.
    // Posta adı, bu sunucuyu gösteriyorsa istekte varsayılan olarak vardır; kişi çıkarabilir.
    const [excludeMail, setExcludeMail] = useState(false);
    const [chosenSource, setCertSource] = useState<'letsencrypt' | 'custom'>(acmeOpen ? 'letsencrypt' : 'custom');
    // A source the rights close is never shown; the open one stands in for it.
    const certSource: 'letsencrypt' | 'custom' = (chosenSource === 'letsencrypt' ? acmeOpen : customOpen) ? chosenSource : (acmeOpen ? 'letsencrypt' : 'custom');
    // The CA the cert is issued from (operator, 23 Jul: "a few kinds of SSL").
    // The list comes from the server registry — the UI never hardcodes a CA.
    // Sertifikanın alındığı CA (operatör, 23 Tem: "birkaç çeşit SSL"). Liste
    // sunucu kayıt defterinden gelir — UI asla bir CA'yı sabitlemez.
    const providers = providersRead.remote.state === 'known' ? providersRead.remote.value : NO_PROVIDERS;
    const [provider, setProvider] = useState('letsencrypt');
    const [eabKid, setEabKid] = useState('');
    const [eabHmac, setEabHmac] = useState('');
    const [certFile, setCertFile] = useState<File | null>(null);
    const [keyFile, setKeyFile] = useState<File | null>(null);
    const [chainFile, setChainFile] = useState<File | null>(null);
    const [uploading, setUploading] = useState(false);
    const [showReissue, setShowReissue] = useState(false);
    const [retrying, setRetrying] = useState(false);
    const [removing, setRemoving] = useState(false);
    const [settingsReport, setSettingsReport] = useState<SettingsReport | null>(null);
    const currentDomainIdRef = useRef(domainId);

    // Event handlers from the previous render can finish after navigation. Keep
    // the current identity synchronously available so they cannot update the
    // newly selected domain before its effect has run.
    currentDomainIdRef.current = domainId;

    // What the server last said about this domain's certificate, if anything,
    // and whether that is still the latest read.
    // Sunucunun bu alan adının sertifikası hakkında en son söylediği ve bunun
    // hâlâ son okuma olup olmadığı.
    const observed = lastKnown(ssl.remote);
    const data = observed?.value ?? null;
    const observedAt = observed?.observedAt ?? 0;
    // Does every name of the request point to this server? Read from the same
    // live DNS check as the Domain Overview, only while a free certificate can
    // be requested here (owner, 2 Nov 2026: a domain that is not on the server
    // cannot get a certificate). Only a known negative blocks; an unknown
    // answer allows the attempt with a warning.
    // Talepteki her ad bu sunucuyu gösteriyor mu? Yalnız bilinen olumsuz engeller.
    const reachWanted = !readOnly && acmeOpen && (!observed || !observed.value.has_certificate || showReissue);
    const reach = useRemote(
        reachWanted ? `/api/v1/domains/${domainId}/connection?names=certificate` : null,
        decodeCertificateReach,
        { init: { cache: 'no-store' } },
    );
    // Where mail.<domain> points, from the same read: a name that points here
    // is in the request unless left out; any other name is left out by the
    // server and never stops the request.
    // mail.<alan adı> nereyi gösteriyor: buradaysa istekte vardır; değilse sunucu onu dışarıda bırakır.
    const mailReach = reach.remote.state === 'known'
        ? reach.remote.value.certificate_names.find((check) => check.kind === 'mail') ?? null
        : null;
    // The server's own mail name has its own certificate: a site's certificate
    // never carries it, so the form says so instead of offering it.
    // Sunucunun kendi posta adının kendi sertifikası var; site sertifikasına girmez.
    const mailIsServerName = coverage.remote.state === 'known' && coverage.remote.value.server_mail_name !== '' &&
        normaliseDNSName(coverage.remote.value.server_mail_name) === `mail.${normaliseDNSName(domainName)}`;
    const mailCanBeIncluded = mailAvailable === true && !mailIsServerName && (mailReach === null || mailReach.state !== 'elsewhere');
    const mailIncluded = mailCanBeIncluded && !excludeMail;
    const gate: CertificateReachGate = !reachWanted
        ? { kind: 'open' }
        : certificateReachGate(
              reach.remote.state === 'known' ? reach.remote.value : null,
              reach.remote.state === 'unknown',
              domainName,
              mailIncluded && mailReach?.state === 'here',
          );
    const reachHolds = gate.kind === 'blocked' || gate.kind === 'checking';
    // Whether mail uses the certificate: `false` only where the server has no
    // mail or said so, `null` whenever it is not known.
    // Postanın sertifikayı kullanıp kullanmadığı: yalnız sunucu söylediğinde
    // `false`, bilinmediğinde `null`.
    const secureMail: boolean | null =
        mailAvailable === false ? false : mailState.remote.state === 'known' ? mailState.remote.value : null;
    // alpha.132: the settings block is a draft over what was last read. A
    // new answer of either read is a new base; nothing is sent until Save.
    // Ayarlar bloğu son okunanın üzerindeki taslaktır; Kaydet'e dek hiçbir şey gönderilmez.
    const settingsKnown = useMemo<CertificateSettings | null>(() => (data ? {
        auto_renew: data.has_certificate && data.certificate?.type === 'letsencrypt' ? data.certificate.auto_renew : false,
        force_https: data.settings.force_https,
        hsts_enabled: data.settings.hsts_enabled,
        hsts_max_age: data.settings.hsts_max_age,
        secure_mail: secureMail,
    } : null), [data, secureMail]);
    const draft = useDraft(settingsKnown);
    const resetSettings = draft.reset;
    // Nothing that changes the certificate or its settings is offered on an
    // earlier answer, or while the answer is being read again.
    // Sertifikayı ya da ayarlarını değiştiren hiçbir şey, önceki bir yanıt
    // üzerinde ya da yanıt yeniden okunurken sunulmaz.
    // Issuing and reissuing carry an identity the server keeps (D-029): a lost
    // answer has been asked for once more before this screen hears of it, and
    // the certificate authority was asked at most once. What is left unknown is
    // said in place, with the certificate read again and the controls off
    // until that read answers; the sentence says that it was asked again.
    // Çıkarma ve yeniden çıkarma, sunucunun sakladığı bir kimlik taşır (D-029):
    // kaybolan yanıt bu ekran haberdar olmadan önce bir kez daha sorulmuştur.
    // Bilinmeyen sonuç yerinde söylenir; sertifika yeniden okunur ve o okuma
    // yanıtlanana dek denetimler kapalıdır.
    // The certificate is what the change acts on, so its read decides when the
    // controls come back; the mail state is read beside it and has its own
    // "not known" on this screen.
    // Değişiklik sertifika üzerinde işlem yapar; denetimlerin ne zaman
    // döneceğine onun okuması karar verir.
    const issueAnswer = useLostAnswer(() => {
        void mailState.retry();
        void coverage.retry();
        return ssl.retry();
    });
    const dismissIssueAnswer = issueAnswer.dismiss;
    // A certificate request certbot ran and did not fulfil, with its kind.
    // certbot'un çalışıp yerine getirmediği sertifika isteği, türüyle.
    const [issueFailure, setIssueFailure] = useState<ApiError | null>(null);
    // A refused issue or upload that is not certbot's own result.
    const [actionRefusal, setActionRefusal] = useState<{ problem: ApiError; sentence: TranslationKey } | null>(null);
    const locked = ssl.remote.state !== 'known' || ssl.reading || issueAnswer.holding;

    // alpha.134 lab run 6: the form waited for an address while the one-press
    // request used the account's own. The account's address is filled in;
    // another can be typed over it.
    useEffect(() => {
        if (user?.email) setEmail((current) => current || user.email || '');
    }, [domainId, user?.email]);

    useEffect(() => {
        dismissIssueAnswer();
        setShowReissue(false);
        setExcludeMail(false);
        setCertSource('letsencrypt');
        setSettingsReport(null);
        // Another domain's settings are not this one's draft.
        resetSettings();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [domainId]);

    // The issue form starts from what the server said, each time it says it.
    // Verme formu, sunucunun her söyleyişinde onun söylediğinden başlar.
    useEffect(() => {
        if (ssl.remote.state !== 'known') return;
        const next = ssl.remote.value;
        onCertificateChange?.({
            activated: next.certificate?.activated === true,
            usable: next.certificate?.usable === true,
        });
        if (next.certificate?.type === 'letsencrypt') {
            setAutoRenew(next.certificate.auto_renew);
        } else if (!next.has_certificate) {
            setAutoRenew(true);
        }
        setExcludeMail(false);
        // Keyed on the answer itself: a new read, or another domain's.
    }, [observedAt, ssl.remote.state, domainId, mailAvailable]);

    useEffect(() => {
        const now = Date.now();
        setClockMs(now);
        const retireAfter = activeHSTSRetirement(hstsRetirementEnd(data?.settings, observedAt), now);
        if (!retireAfter) return;

        let timer: number | undefined;
        const tick = () => {
            const now = Date.now();
            setClockMs(now);
            const remainingMs = retireAfter.getTime() - now;
            if (remainingMs <= 0) return;
            timer = window.setTimeout(tick, remainingMs <= 60_000 ? 1_000 : 60_000);
        };
        tick();
        return () => {
            if (timer !== undefined) window.clearTimeout(timer);
        };
    }, [data?.settings.hsts_retire_after, data?.settings.hsts_retire_remaining_seconds, observedAt]);

    useEffect(() => {
        const certificate = data?.certificate;
        if (!certificate || certificate.type !== 'letsencrypt') return;
        const certificateProvider = resolveCertificateProvider(certificate, providers);
        if (!certificateProvider) return;
        setProvider(certificateProvider);
        setEabKid('');
        setEabHmac('');
    }, [data?.certificate?.id, data?.certificate?.issuer, data?.certificate?.provider_id, data?.certificate?.type, providers]);

    // Reads the certificate and the mail state again. It only reads. The
    // handles belong to the domain they were made for, so a change that
    // finishes after the person moved to another domain re-reads nothing there.
    // Sertifikayı ve posta durumunu yeniden okur; yalnız okur.
    const retrySSL = ssl.retry;
    const retryMailState = mailState.retry;
    const retryCoverage = coverage.retry;
    const loadSSLData = async () => {
        // The mail screen's settings say the same as this list: read again too.
        invalidate('mail');
        await Promise.all([retrySSL(), retryMailState(), retryCoverage()]);
    };

    // The answer to a change did not arrive: whether it was made is not known.
    // Nothing is sent again; the state is read so the person can look first.
    // Değişikliğin yanıtı gelmedi: yapılıp yapılmadığı bilinmiyor. Hiçbir şey
    // yeniden gönderilmez; kişi önce bakabilsin diye durum okunur.
    const resultUnknown = (targetDomainId: number) => {
        if (currentDomainIdRef.current === targetDomainId) showToast('error', t('common.resultUnknown'));
        return loadSSLData();
    };

    // A certificate request this tab sent and the page reloaded during: the
    // locked window reopens at the server's step and says how it ended (reads only).
    // Bu sekmenin gönderdiği ve sayfa yenilenirken süren istek yeniden izlenir.
    useEffect(() => {
        resumeRequestProgress({
            key: `ssl.${domainId}`,
            labels: (kept) => sslIssueSteps(t, domainName, kept.authority ?? provider),
            t,
            progressTitle: () => t('opstep.ssl.title', { name: domainName }),
            refusedSentence: 'ssl.issueFailed',
            ended: () => { void loadSSLData(); },
        });
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [domainId]);

    // allowNotPointed: the owner states the names are behind a proxy such as
    // Cloudflare. Only the "not pointed here" check is skipped, by the server
    // too; a failure is then the certificate authority's own answer.
    // oneClick (alpha.134): the coverage list's "Cover the mail name too" and
    // "Get it again with this name" - the same request again, from the same
    // authority with the same renewal choice and the account's own address,
    // with every name that points here (mail.<domain> included).
    // oneClick: listenin tek düğmeli "yeniden al" eylemleri; aynı istek, aynı kuruluş.
    const handleIssue = async (allowNotPointed = false, oneClick?: 'cover' | 'reissue') => {
        if (readOnly || locked || providersRead.remote.state !== 'known') return;
        if (!oneClick && reachHolds && !(allowNotPointed && gate.kind === 'blocked')) return;
        if (!oneClick && !email) return showToast('error', t('ssl.emailRequired'));
        const isReissue = data?.has_certificate === true;
        if (isReissue && mailAvailable !== false && secureMail === null) {
            showToast('warning', t('ssl.mailStateUnknownReplacement'));
            return;
        }
        const mailName = `mail.${normaliseDNSName(domainName)}`;
        const withMail = oneClick ? mailAvailable === true : mailIncluded;
        const confirmationKey: TranslationKey =
            oneClick === 'cover'
                ? 'certcover.confirm.cover'
                : oneClick === 'reissue'
                  ? 'certcover.confirm.reissue'
                  : isReissue && secureMail === true && !withMail
                    ? 'ssl.reissueConfirmMail'
                    : isReissue && withMail
                      ? 'ssl.reissueConfirmWithMail'
                      : withMail
                        ? 'ssl.issueConfirmWithMail'
                        : isReissue
                          ? 'ssl.reissueConfirm'
                          : 'ssl.issueConfirm';
        const authority = providers.find((candidate) => candidate.id === provider)?.name ?? provider;
        await confirmAction({ message: t(confirmationKey, { name: domainName, mailName, authority }),
            progressTitle: t('opstep.ssl.title', { name: domainName }),
            action: async (report) => {
                setIssuing(true);
                setIssueFailure(null);
                setActionRefusal(null);
                // The server's own steps, read while the request runs (alpha.127).
                const progress = followRequestProgress(report, sslIssueSteps(t, domainName, authority), t, `ssl.${domainId}`, { authority });
                try {
                    const res = await issueAnswer.send(`/api/v1/domains/${domainId}/ssl/letsencrypt`, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json', ...progress.headers },
                        body: JSON.stringify({
                            // One press asks with the account's own address (the server's rule for an empty one).
                            email: oneClick ? '' : email,
                            auto_renew: autoRenew,
                            ...(!oneClick && excludeMail ? { exclude_mail: true } : {}),
                            // "Cover the mail name too" asks for the name itself: the
                            // server refuses before any authority is asked when the
                            // name no longer points here, instead of getting the same
                            // certificate again without it.
                            ...(oneClick === 'cover' ? { include_mail: true } : {}),
                            provider,
                            eab_key_id: eabKid,
                            eab_hmac_key: eabHmac,
                            reissue: isReissue,
                            ...(allowNotPointed ? { allow_not_pointed: true } : {}),
                        }),
                    });
                    progress.settle(res);
                    // No result of its own: the notice is up and the certificate is
                    // being read again.
                    // Kendi sonucu yok: bildirim açıldı, sertifika yeniden okunuyor.
                    if (!res) return;
                    issueAnswer.settle();
                    if (!res.ok) {
                        const apiError = await readApiError(res);
                        if (
                            apiError.code === 'ssl_activation_pending' ||
                            apiError.code === 'ssl_dependents_pending'
                        ) {
                            showToast(
                                'warning',
                                t(
                                    apiError.code === 'ssl_activation_pending'
                                        ? 'err.ssl_activation_pending'
                                        : 'ssl.dependentsPending',
                                ),
                            );
                            setShowReissue(false);
                            await loadSSLData();
                            return;
                        }
                        // The server's own check said a name does not point here
                        // (the screen's read was older): read it again, and the
                        // refusal below says it in words.
                        if (apiError.code === 'CERTIFICATE_DOMAIN_NOT_POINTED') void reach.retry();
                        // The list reads it again too: the line then says where the
                        // name points and the next step.
                        if (apiError.code === 'CERTIFICATE_DOMAIN_NOT_POINTED') void coverage.retry();
                        // What certbot's run came to is a sentence with something
                        // to correct: it stays on the page.
                        // certbot çalışmasının sonucu düzeltilecek bir şey taşır:
                        // sayfada kalır.
                        if (isCertificateIssueFailure(apiError)) {
                            setIssueFailure(apiError);
                            return;
                        }
                        // Kept on the page beside the form too (owner feedback 2026-10-31).
                        const sentence: TranslationKey = isReissue ? 'ssl.reissueFailed' : 'ssl.issueFailed';
                        setActionRefusal({ problem: apiError, sentence }); // said once, in the banner
                        return;
                    }
                    // Issued and stored, but the site's configuration file is the
                    // owner's and does not use it yet (D-031 step 1b).
                    let issuedStatus = '';
                    let notRunAddress = '';
                    let mailNote = '';
                    let mailServed = false;
                    let previousKept = '';
                    try {
                        const issued = (await res.json()) as IssuedAnswer | null;
                        issuedStatus = String(issued?.status ?? '');
                        notRunAddress = validationNotRunAddress(issued);
                        mailNote = typeof issued?.mail_note === 'string' ? issued.mail_note : '';
                        mailServed = issued?.mail_served === true;
                        previousKept = previousKeptSentence(issued, t);
                    } catch {
                        issuedStatus = '';
                    }
                    if (issuedStatus === 'waiting_for_owner') showToast('warning', t('ssl.issuedWaitingForOwner'));
                    else if (oneClick === 'cover' && mailServed) showToast('success', t('certcover.done.covered', { mailName }));
                    else showToast('success', t(isReissue ? 'ssl.reissued' : 'ssl.issued'));
                    // What happened to the mail name that was not asked for, in words.
                    if (mailNote === 'mail_not_switched' || mailNote === 'site_file_kept') {
                        showToast('warning', t(`certcover.note.${mailNote}` as TranslationKey, { mailName }));
                    }
                    if (previousKept) showToast('warning', previousKept);
                    // The request went ahead without the probe (set11 cell A6).
                    if (notRunAddress) showToast('warning', t('ssl.validationNotRun', { address: notRunAddress }));
                    setShowReissue(false);
                    // The screen keeps what it showed, with its controls off, until
                    // the server has said what the certificate is now.
                    await loadSSLData();
                } catch {
                    // The answer arrived and could not be read as one.
                    // Yanıt geldi ama yanıt olarak okunamadı.
                    issueAnswer.lose(undefined, 'asked');
                } finally {
                    progress.settle(null);
                    setEabKid('');
                    setEabHmac('');
                    setIssuing(false);
                }
            },
        });
    };

    const handleUpload = async (e: React.FormEvent) => {
        e.preventDefault();
        if (readOnly || locked) return;
        if (!certFile || !keyFile) return showToast('error', t('ssl.certKeyRequired'));
        setActionRefusal(null);
        const isReplacement = data?.has_certificate === true;
        if (isReplacement && mailAvailable !== false && secureMail === null) {
            showToast('warning', t('ssl.mailStateUnknownReplacement'));
            return;
        }
        await confirmAction({ message: t(isReplacement ? 'ssl.replaceCertificateConfirm' : 'ssl.uploadConfirm', { name: domainName }),
            progressTitle: t('opstep.ssl.title', { name: domainName }),
            action: async (report) => {
                const targetDomainId = domainId;
                setUploading(true);
                try {
                    const fd = new FormData();
                    fd.append('certificate', certFile);
                    fd.append('private_key', keyFile);
                    if (chainFile) fd.append('chain', chainFile);
                    // The server's own steps (alpha.127).
                    const res = await sendWithSteps(report, flowSteps(t, 'sslUpload', ['validate!', 'install', 'reload', 'mail']), t, `sslUpload.${domainId}`,
                        (headers) => fetch(`/api/v1/domains/${domainId}/ssl/upload`, { method: 'POST', body: fd, headers }));
                    if (!res.ok) {
                        const apiError = await readApiError(res);
                        if (
                            apiError.code === 'ssl_activation_pending' ||
                            apiError.code === 'ssl_dependents_pending'
                        ) {
                            showToast(
                                'warning',
                                t(
                                    apiError.code === 'ssl_activation_pending'
                                        ? 'err.ssl_activation_pending'
                                        : 'ssl.dependentsPending',
                                ),
                            );
                            setCertFile(null);
                            setKeyFile(null);
                            setChainFile(null);
                            setShowReissue(false);
                            await loadSSLData();
                            return;
                        }
                        setActionRefusal({ problem: apiError, sentence: 'ssl.uploadFailed' }); // said once, in the banner
                        return;
                    }
                    showToast('success', t('ssl.uploaded'));
                    setCertFile(null);
                    setKeyFile(null);
                    setChainFile(null);
                    setShowReissue(false);
                    await loadSSLData();
                } catch {
                    await resultUnknown(targetDomainId);
                } finally {
                    setUploading(false);
                }
            },
        });
    };

    // Save: the changed parts go to their own addresses in a fixed order —
    // renewal, then the HTTPS settings, then the mail certificate, which runs
    // in the locked progress window with the server's steps. A part that is
    // refused, or whose answer is lost, stops the parts after it: they are not
    // sent and stay unsaved. The page then says, part by part, what was saved,
    // what was refused and why, what is not known and what was not sent
    // (D-024); the settings are read again, so what the server now holds is no
    // change any more and Save sends only what is left.
    // Kaydet: değişen parçalar sırayla kendi adreslerine gider; reddedilen ya
    // da yanıtı yiten parça sonrakileri durdurur. Sayfa parça parça ne olduğunu söyler.
    const saveSettings = () => void draft.save(async (changes, values) => {
        if (readOnly || locked) return 'refused';
        const targetDomainId = domainId;
        const parts: SettingsPart[] = [];
        if ('auto_renew' in changes) parts.push('renewal');
        if ('force_https' in changes || 'hsts_enabled' in changes || 'hsts_max_age' in changes) parts.push('https');
        if ('secure_mail' in changes && mailAvailable === true && values.secure_mail !== null) parts.push('mail');
        const report: SettingsReport = { saved: [], notSent: [] };
        setSettingsReport(null);

        // One part: its own address; undefined while the answer is not known.
        // Bir parça: kendi adresi; yanıt bilinmiyorsa undefined.
        const sendPart = async (part: SettingsPart): Promise<Response | null> => {
            if (part === 'renewal') {
                return fetch(`/api/v1/domains/${targetDomainId}/ssl/renewal`, {
                    method: 'PUT',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ auto_renew: values.auto_renew }),
                });
            }
            if (part === 'https') {
                return fetch(`/api/v1/domains/${targetDomainId}/ssl/settings`, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        force_https: values.force_https,
                        hsts_enabled: values.hsts_enabled,
                        hsts_max_age: values.hsts_max_age,
                    }),
                });
            }
            const sent: { answer: Response | null; lost: boolean } = { answer: null, lost: false };
            await followOperation({ progressTitle: t('opstep.mailCert.title', { name: domainName }), action: async (progress) => {
                try {
                    sent.answer = await sendWithSteps(progress, flowSteps(t, 'mailCert', MAIL_CERT_STEPS, { name: normaliseDNSName(domainName) }), t, `mailCert.${targetDomainId}`,
                        (headers) => fetch(`/api/v1/domains/${targetDomainId}/ssl/mail`, {
                            method: 'PUT',
                            headers: { 'Content-Type': 'application/json', ...headers },
                            body: JSON.stringify({ secure_mail: values.secure_mail }),
                        }));
                } catch {
                    sent.lost = true;
                }
            } });
            if (sent.lost) throw new Error('lost');
            return sent.answer;
        };

        for (const part of parts) {
            if (report.refused || report.unknown) {
                report.notSent.push(part);
                continue;
            }
            let res: Response | null;
            try {
                res = await sendPart(part);
            } catch {
                report.unknown = part;
                continue;
            }
            if (res === null) {
                // The progress window did not open: nothing of this part was sent.
                report.notSent.push(part);
                continue;
            }
            if (answerWasLost(res)) {
                report.unknown = part;
                continue;
            }
            if (!res.ok) {
                report.refused = { part, problem: await readApiError(res) };
                continue;
            }
            report.saved.push(part);
        }

        const whole = report.saved.length === parts.length;
        if (currentDomainIdRef.current === targetDomainId) {
            if (whole) showToast('success', t('ssl.settingsSaved'));
            else setSettingsReport(report);
        }
        await loadSSLData();
        return whole ? 'saved' : report.unknown ? 'unknown' : 'refused';
    });

    const handleRetryActivation = async () => {
        if (readOnly || locked) return;
        const targetDomainId = domainId;
        setRetrying(true);
        try {
            const res = await fetch(`/api/v1/domains/${domainId}/ssl/retry`, { method: 'POST' });
            if (!res.ok) {
                const apiError = await readApiError(res);
                showToast('error', apiErrorText(apiError, t, 'ssl.retryFailed'));
                return;
            }
            showToast('success', t('ssl.retrySucceeded'));
            await loadSSLData();
        } catch {
            await resultUnknown(targetDomainId);
        } finally {
            setRetrying(false);
        }
    };

    // "Use it for mail too" (alpha.134): mail starts serving the certificate
    // that already covers mail.<domain>, in the progress window with the
    // server's steps. What mail programs are told does not change.
    // "Postada da kullan": posta, adı zaten kapsayan sertifikayı sunmaya başlar.
    const handleUseForMail = async () => {
        if (readOnly || locked) return;
        const targetDomainId = domainId;
        const mailName = `mail.${normaliseDNSName(domainName)}`;
        await confirmAction({ message: t('certcover.confirm.useForMail', { mailName }),
            progressTitle: t('opstep.mailCert.title', { name: normaliseDNSName(domainName) }),
            action: async (report) => {
                try {
                    const res = await sendWithSteps(report, flowSteps(t, 'mailCert', MAIL_CERT_STEPS, { name: normaliseDNSName(domainName) }), t, `mailCert.${targetDomainId}`,
                        (headers) => fetch(`/api/v1/domains/${targetDomainId}/ssl/mail`, {
                            method: 'PUT',
                            headers: { 'Content-Type': 'application/json', ...headers },
                            body: JSON.stringify({ secure_mail: true }),
                        }));
                    if (answerWasLost(res)) {
                        await resultUnknown(targetDomainId);
                        return;
                    }
                    if (!res.ok) {
                        const apiError = await readApiError(res);
                        if (currentDomainIdRef.current === targetDomainId) setActionRefusal({ problem: apiError, sentence: 'ssl.settingsFailed' });
                        return;
                    }
                    if (currentDomainIdRef.current === targetDomainId) showToast('success', t('certcover.done.useForMail', { mailName }));
                    await loadSSLData();
                } catch {
                    await resultUnknown(targetDomainId);
                }
            },
        });
    };

    const handleDelete = async () => {
        if (readOnly || locked) return;
        if (data?.settings.hsts_enabled) {
            showToast('warning', t('ssl.removeBlockedByHsts'));
            return;
        }
        const retirementUntil = activeHSTSRetirement(hstsRetirementEnd(data?.settings, observedAt), Date.now());
        if (retirementUntil) {
            showToast(
                'warning',
                t('ssl.removeBlockedByHstsRetirement', {
                    date: formatHSTSRetirementDate(retirementUntil, locale),
                    remaining: formatHSTSRemaining(retirementUntil, Date.now(), locale),
                }),
            );
            return;
        }
        await confirmAction({ message: t('ssl.confirmRemove', { name: domainName }), confirmLabel: t('common.remove'), tone: 'danger',
            action: async (report) => {
                const targetDomainId = domainId;
                setRemoving(true);
                try {
                    const res = await sendWithSteps(report, flowSteps(t, 'sslRemove', ['detach', 'reload', 'mail']), t, `sslRemove.${domainId}`,
                        (headers) => fetch(`/api/v1/domains/${domainId}/ssl`, { method: 'DELETE', headers }));
                    if (!res.ok) {
                        const apiError = await readApiError(res);
                        showToast('error', apiErrorText(apiError, t, 'common.error'));
                        return;
                    }
                    showToast('success', t('ssl.removed'));
                    await loadSSLData();
                } catch {
                    await resultUnknown(targetDomainId);
                } finally {
                    setRemoving(false);
                }
            },
        });
    };

    if (ssl.remote.state === 'loading') return <Checking label={t('ssl.checking')} className="py-3" />;
    if (!data) {
        return <CouldNotCheck text={t('ssl.unknown')} onRetry={() => void loadSSLData()} busy={ssl.reading} />;
    }
    const stale = ssl.remote.state === 'unknown';
    // What the settings block shows: the server's values with the unsaved
    // changes over them, and the server's values themselves.
    // Ayarlar bloğunun gösterdiği: sunucunun değerleri ve üzerindeki kaydedilmemiş değişiklikler.
    const settings = draft.values ?? settingsKnown!;
    const savedSettings = draft.base ?? settingsKnown!;
    const hstsWords = (seconds: number) => {
        const preset = HSTS_PRESETS.find((candidate) => candidate.seconds === seconds);
        return preset ? t(preset.label) : t('ssl.hstsMaxAge.current', { seconds });
    };
    // HSTS needs HTTPS forced: turning it on forces HTTPS and starts with the
    // short trial duration; taking back one's own HSTS change takes back
    // what it brought along.
    // HSTS, HTTPS zorlamayı gerektirir; açmak HTTPS'i zorlar ve kısa deneme süresiyle başlar.
    const setHsts = (on: boolean) => {
        draft.set('hsts_enabled', on);
        if (on) {
            draft.set('force_https', true);
            if (!savedSettings.hsts_enabled) draft.set('hsts_max_age', INITIAL_HSTS_MAX_AGE);
        } else {
            draft.set('hsts_max_age', savedSettings.hsts_max_age);
            if (!savedSettings.hsts_enabled) draft.set('force_https', savedSettings.force_https);
        }
    };

    // The backend may retain historical certificate details after the active
    // assignment is removed. has_certificate is authoritative; stale details
    // must never make the heading or controls claim that SSL is still active.
    const cert = data.has_certificate ? data.certificate : undefined;
    const managedNamesFromServer = Array.isArray(data.managed_names) ? data.managed_names : null;
    const managedNames = uniqueDNSNames(managedNamesFromServer?.length ? managedNamesFromServer : [domainName]);
    const certificateDNSNames = Array.isArray(cert?.dns_names) ? uniqueDNSNames(cert.dns_names) : null;
    const mailName = `mail.${normaliseDNSName(domainName)}`;
    const mailCovered = certificateDNSNames !== null && certificateCoversName(certificateDNSNames, mailName);
    const certificateReady = cert?.usable === true;
    const mailStateUnknown = mailAvailable !== false && secureMail === null;
    const replacementBlockedByMailState = data.has_certificate && mailStateUnknown;
    const plannedCertificateNames = uniqueDNSNames([
        ...managedNames,
        ...(mailIncluded && mailReach?.state === 'here' ? [mailName] : []),
    ]);
    const nativeLabel = cert ? renewalLabelKey(cert) : null;
    const guide = cert ? renewalGuidance(cert) : null;
    const toneColor = { ok: 'text-success', info: 'text-fg-muted', warning: 'text-warning', danger: 'text-danger' };
    const renewalState = cert
        ? (nativeLabel && guide
            ? { label: nativeLabel as TranslationKey, color: toneColor[guide.tone] }
            : renewalStatusMeta(cert.renewal_status))
        : null;
    const hstsRetirementUntil = activeHSTSRetirement(hstsRetirementEnd(data.settings, observedAt), clockMs);
    const hstsRetirementDate = hstsRetirementUntil
        ? formatHSTSRetirementDate(hstsRetirementUntil, locale)
        : '';
    const hstsRetirementRemaining = hstsRetirementUntil
        ? formatHSTSRemaining(hstsRetirementUntil, clockMs, locale)
        : '';
    // The status order is shared with the overview card so one certificate can
    // never be shown in two different states on the same domain page.
    const status = sslTier(cert);
    const tier = {
        none: { icon: XCircle, color: 'text-fg-subtle' },
        pending: { icon: AlertTriangle, color: 'text-warning' },
        waitingForOwner: { icon: AlertTriangle, color: 'text-warning' },
        invalid: { icon: XCircle, color: 'text-danger' },
        untrusted: { icon: Shield, color: 'text-danger' },
        trustUnknown: { icon: AlertTriangle, color: 'text-warning' },
        expired: { icon: XCircle, color: 'text-danger' },
        inactive: { icon: AlertTriangle, color: 'text-warning' },
        incomplete: { icon: AlertTriangle, color: 'text-warning' },
        expiring: { icon: AlertTriangle, color: 'text-warning' },
        dependentsPending: { icon: AlertTriangle, color: 'text-warning' },
        valid: { icon: CheckCircle, color: 'text-success' },
    }[status];
    const TierIcon = tier.icon;
    // The list's actions are this screen's own. A request again goes in one
    // press only where it can (a free certificate from an authority that
    // needs no account keys); otherwise its form opens.
    // Listenin eylemleri bu ekranındır; tek basışla yalnız olabildiği yerde.
    const providerNeedsKeys = providers.find((candidate) => candidate.id === provider)?.needs_eab === true;
    const requestAgain = (kind: 'cover' | 'reissue') => () => {
        if (cert?.type === 'letsencrypt' && !providerNeedsKeys) {
            void handleIssue(false, kind);
            return;
        }
        setCertSource('letsencrypt');
        setShowReissue(true);
    };
    const sectionPath = (section: string) => `/domains/${encodeURIComponent(normaliseDNSName(domainName))}?section=${section}`;
    const coverageActions: CoverageActions = {
        ...(readOnly ? {} : {
            reissue: acmeOpen ? requestAgain('reissue') : undefined,
            coverMail: acmeOpen ? requestAgain('cover') : undefined,
            upload: customOpen ? () => { setCertSource('custom'); setShowReissue(true); } : undefined,
            useForMail: mailAvailable === true ? () => void handleUseForMail() : undefined,
        }),
        openDns: () => navigate(`${sectionPath('dns')}&part=records`),
        openMail: () => navigate(sectionPath('mail')),
        busy: locked || issuing || uploading || removing || draft.saving,
    };
    const coverageList = (
        <CertificateCoverage
            coverage={coverage.remote}
            onRetry={() => void coverage.retry()}
            rereading={coverage.reading}
            actions={coverageActions}
        />
    );

    return (
        <div>
            {/* An earlier answer is said to be one, with when it was read; a
                re-read after this screen's own change says that it is reading.
                In both cases every control below that changes something is off.
                Önceki yanıtın önceki olduğu ve ne zaman okunduğu söylenir; bu
                ekranın kendi değişikliğinden sonraki okuma da okuduğunu söyler.
                İki durumda da aşağıdaki değiştiren her denetim kapalıdır. */}
            {stale ? (
                <CouldNotCheck
                    className="mb-4"
                    text={t('common.staleNotice', {
                        time: formatTime(new Date(observedAt), locale),
                    })}
                    onRetry={() => void loadSSLData()}
                    busy={ssl.reading}
                />
            ) : ssl.reading ? (
                <Checking label={t('ssl.rereading')} className="mb-4" />
            ) : null}
            <ResultUnknown answer={issueAnswer} className="mb-4" />
            <CertificateIssueNotice failure={issueFailure} onClose={() => setIssueFailure(null)} className="mb-4" />
            <ErrorBanner className="mb-4" error={actionRefusal?.problem ?? null} sentence={actionRefusal?.sentence} />
            {/* The domain does not point here yet (or could not be checked):
                what is wrong and what to do, before anything else. */}
            {reachWanted && certSource === 'letsencrypt' && (!data.has_certificate || showReissue) && (
                <CertificateReachNotice
                    gate={gate}
                    variant="top"
                    domainName={domainName}
                    onRecheck={() => void reach.retry()}
                    rechecking={reach.reading}
                    onLeaveOutMail={() => setExcludeMail(true)}
                    onRequestAnyway={() => void handleIssue(true)}
                    requestAnywayDisabled={issuing || !email.trim() || locked}
                    className="mb-4"
                />
            )}
            {/* Certificate status */}
            <FormSection title="SSL/TLS">
                <div className="flex items-start gap-3">
                    <TierIcon className={`mt-0.5 h-6 w-6 shrink-0 ${tier.color}`} />
                    <div className="min-w-0 flex-1">
                    <p className="font-semibold text-fg">{t(sslTierLabelFor(status, cert))}</p>
                        {data.has_certificate && cert ? (
                            <>
                                <dl className="mt-2 grid grid-cols-1 gap-x-6 gap-y-1.5 text-sm sm:grid-cols-2">
                                    <Detail
                                        label={t('ssl.type')}
                                        value={t(cert.type === 'letsencrypt' ? 'ssl.type.acme' : 'ssl.type.custom')}
                                    />
                                    <Detail label={t('ssl.issuer')} value={cert.issuer} />
                                    <Detail
                                        label={t('ssl.trust')}
                                        value={
                                            <span className={cert.trust_status === 'trusted' ? 'text-success' : 'text-warning'}>
                                                {t(`ssl.trust.${cert.trust_status}` as TranslationKey)}
                                            </span>
                                        }
                                    />
                                    <Detail
                                        label={t('ssl.expires')}
                                        value={
                                            <span>
                                                {formatDate(new Date(cert.expires_at), locale)}{' '}
                                                <span className={cert.days_until_expiry < 30 ? 'text-warning' : 'text-fg-subtle'}>
                                                    ({cert.days_until_expiry < 0
                                                        ? t('ssl.daysAgo', { n: -cert.days_until_expiry })
                                                        : t('ssl.days', { n: cert.days_until_expiry })})
                                                </span>
                                            </span>
                                        }
                                    />
                                    {renewalState && (
                                        <Detail
                                            label={t('ssl.renewalStatus')}
                                            value={
                                                <span className={renewalState.color}>
                                                    {t(renewalState.label)}
                                                </span>
                                            }
                                        />
                                    )}
                                    {cert.renewal_owner && (
                                        <Detail
                                            label={t('ssl.renewedBy')}
                                            value={t(cert.renewal_owner === 'operating_system' ? 'ssl.renewedBy.os' : 'ssl.renewedBy.panel')}
                                        />
                                    )}
                                </dl>
                                {guide && guide.tone !== 'ok' && (
                                    // D-024: the reason, who acts and the next action first;
                                    // how it resumes last. Nothing here starts an operation.
                                    <div
                                        role="status"
                                        className={`mt-4 rounded-lg border px-3 py-3 text-sm text-fg ${guide.tone === 'danger'
                                            ? 'border-danger/40 bg-danger/5'
                                            : guide.tone === 'warning'
                                                ? 'border-warning-mark/50 bg-warning-mark/20'
                                                : 'border-border bg-surface-muted'}`}
                                        data-ssl-renewal-guidance={nativeLabel ?? 'panel'}
                                    >
                                        <p className="flex items-start gap-2">
                                            <AlertTriangle className={`mt-0.5 h-4 w-4 shrink-0 ${toneColor[guide.tone]}`} aria-hidden="true" />
                                            <span className="break-words">{t(guide.reasonKey as TranslationKey, guide.params)}</span>
                                        </p>
                                        {guide.actionKey && (
                                            // Who acts is the reader (alpha.134 lab run 6): the
                                            // administrator gets the action and, closed, the
                                            // commands and files; anyone else what they can do
                                            // on this page, or to contact the administrator.
                                            <>
                                                <p className="mt-2 text-fg-muted">
                                                    {t(isAdministrator || guide.pageAction || guide.selfKey ? 'ssl.renewalGuide.who.you' : 'ssl.renewalGuide.who')}
                                                </p>
                                                <p className="mt-1 break-words">
                                                    {t((isAdministrator || guide.pageAction ? guide.actionKey : guide.selfKey ?? 'ssl.issueFailure.next.ask') as TranslationKey, guide.params)}
                                                </p>
                                                {isAdministrator && (guide.commands.length > 0 || guide.file || guide.detail) && (
                                                    <details className="mt-2 text-xs text-fg-muted" data-ssl-renewal-details="">
                                                        <summary className="cursor-pointer">{t('common.technicalDetails')}</summary>
                                                        {guide.commands.map((command) => <CopyCommand key={command} command={command} />)}
                                                        {guide.file && <p className="mt-1 break-words">{t('ssl.renewalGuide.file', { file: guide.file })}</p>}
                                                        {guide.detail && <p className="mt-1 break-words">{t('ssl.issueFailure.said', { detail: guide.detail })}</p>}
                                                    </details>
                                                )}
                                            </>
                                        )}
                                        <p className="mt-2 text-xs text-fg-subtle">{t((guide.resumeKey ?? (cert.renewal_owner === 'panel' ? 'ssl.renewalGuide.panel.resume' : 'ssl.renewalGuide.resume')) as TranslationKey)}</p>
                                    </div>
                                )}
                                {cert.waiting_for_owner && !cert.activation_pending && (
                                    <p
                                        role="status"
                                        className="mt-4 flex items-start gap-2 rounded-lg border border-warning-mark/50 bg-warning-mark/20 px-3 py-3 text-sm text-fg"
                                        data-ssl-waiting-for-owner={cert.waiting_for_owner_reason || 'unspecified'}
                                    >
                                        <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-warning" aria-hidden="true" />
                                        {/* Who acts and where: the server administrator, on the
                                            domain's Configuration file page, which only an
                                            administrator can open. */}
                                        <span>{t(cert.waiting_for_owner_reason === 'certificate_validation'
                                            ? 'ssl.waitingForOwner.validation'
                                            : 'ssl.waitingForOwner')}</span>
                                    </p>
                                )}
                                {(cert.activation_pending || cert.dependents_pending) && (
                                    <div className="mt-4 flex flex-col gap-3 rounded-lg border border-warning-mark/50 bg-warning-mark/20 px-3 py-3 text-sm text-fg-muted sm:flex-row sm:items-center sm:justify-between">
                                        <span className="flex items-start gap-2">
                                            <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-warning" />
                                            <span>
                                                {t(cert.activation_pending ? 'ssl.activationPending' : 'ssl.dependentsPending')}
                                            </span>
                                        </span>
                                        {!readOnly && (
                                            <Button
                                                type="button"
                                                variant="secondary"
                                                icon={RefreshCw}
                                                onClick={handleRetryActivation}
                                                disabled={readOnly || locked || retrying}
                                                loading={retrying}
                                                className="shrink-0"
                                            >
                                                {t(retrying ? 'ssl.retrying' : 'ssl.retryActivation')}
                                            </Button>
                                        )}
                                    </div>
                                )}
                                {cert.trust_status !== 'trusted' && cert.trust_error && (
                                    <p className="mt-3 break-words rounded-lg border border-danger/30 bg-danger/5 px-3 py-2 text-xs text-fg-muted">
                                        {cert.trust_error}
                                    </p>
                                )}
                                {/* What is protected stands right under the certificate's
                                    facts, so a name it does not cover and its one fix are
                                    seen before the switches and buttons. */}
                                {coverageList}
                                {cert.type === 'letsencrypt' && (
                                    <div className="mt-4 border-t border-border pt-4">
                                        <ControlledToggle
                                            checked={settings.auto_renew}
                                            onChange={(v) => draft.set('auto_renew', v)}
                                            label={t('ssl.autoRenewOn')}
                                            hint={t(cert.renewal_owner === 'operating_system' ? 'ssl.autoRenewHint.os' : 'ssl.autoRenewHint')}
                                            disabled={readOnly || locked || draft.saving}
                                            changed={draft.isChanged('auto_renew')}
                                        />
                                        {draft.isMoved('auto_renew') && draft.base && (
                                            <ServerMovedNote value={say(draft.base.auto_renew ? 'on' : 'off')} onTake={() => draft.take('auto_renew')} />
                                        )}
                                    </div>
                                )}
                                <div className="mt-4 flex flex-wrap gap-2">
                                    {cert.type === 'letsencrypt' ? (
                                        <Button
                                            variant="secondary"
                                            icon={RefreshCw}
                                            onClick={() => {
                                                setCertSource('letsencrypt');
                                                setShowReissue((current) => !current);
                                            }}
                                            disabled={readOnly || locked || issuing}
                                        >
                                            {showReissue ? t('common.cancel') : t('ssl.reissue')}
                                        </Button>
                                    ) : (
                                        <Button
                                            variant="secondary"
                                            icon={Upload}
                                            onClick={() => {
                                                setCertSource('custom');
                                                setShowReissue((current) => !current);
                                            }}
                                            disabled={readOnly || locked || uploading}
                                        >
                                            {showReissue ? t('common.cancel') : t('ssl.replaceCustom')}
                                        </Button>
                                    )}
                                    <Button
                                        variant="danger"
                                        icon={Unlink}
                                        onClick={handleDelete}
                                        disabled={readOnly || locked || issuing || removing || data.settings.hsts_enabled || hstsRetirementUntil !== null}
                                    >
                                        {t('ssl.remove')}
                                    </Button>
                                </div>
                                {data.settings.hsts_enabled ? (
                                    <p className="mt-3 flex items-start gap-2 rounded-lg border border-warning-mark/50 bg-warning-mark/20 px-3 py-2 text-xs text-fg-muted">
                                        <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-warning" />
                                        <span>{t('ssl.removeBlockedByHsts')}</span>
                                    </p>
                                ) : hstsRetirementUntil ? (
                                    <p className="mt-3 flex items-start gap-2 rounded-lg border border-warning-mark/50 bg-warning-mark/20 px-3 py-2 text-xs text-fg-muted">
                                        <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-warning" />
                                        <span>
                                            {t('ssl.hstsRetirementActive', {
                                                date: hstsRetirementDate,
                                                remaining: hstsRetirementRemaining,
                                            })}
                                        </span>
                                    </p>
                                ) : null}
                            </>
                        ) : (
                            <>
                                <p className="mt-1 text-sm text-fg-muted">{t('ssl.noCert')}</p>
                                {coverageList}
                            </>
                        )}
                    </div>
                </div>
            </FormSection>

            {/* Issuance and replacement are always explicit. Opening the page
                never renews or replaces a certificate on its own. */}
            {!readOnly && (!data.has_certificate || showReissue) && (
                <FormSection
                    title={
                        data.has_certificate
                            ? t(certSource === 'custom' ? 'ssl.replaceCertificateTitle' : 'ssl.reissueTitle')
                            : t('domain.sub.ssl')
                    }
                >
                    <div className="mb-4 flex gap-1 border-b border-border">
                        {acmeOpen && <TabBtn active={certSource === 'letsencrypt'} onClick={() => setCertSource('letsencrypt')} icon={Shield} label={t('ssl.tab.letsencrypt')} />}
                        {customOpen && <TabBtn active={certSource === 'custom'} onClick={() => setCertSource('custom')} icon={Upload} label={t('ssl.tab.custom')} />}
                    </div>

                    {replacementBlockedByMailState && (
                        <p className="mb-4 flex items-start gap-2 rounded-lg border border-warning-mark/50 bg-warning-mark/20 px-3 py-2 text-xs text-fg-muted">
                            <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-warning" />
                            <span>{t('ssl.mailStateUnknownReplacement')}</span>
                        </p>
                    )}

                    {certSource === 'letsencrypt' ? (
                        <div className="space-y-3">
                            <p className="text-sm text-fg-muted">
                                {t(data.has_certificate ? 'ssl.reissueDesc' : 'ssl.letsencryptDesc')}
                            </p>
                            <PlannedCertificateNames
                                names={plannedCertificateNames}
                                inventoryComplete={managedNamesFromServer !== null}
                            />
                            {/* The authority is one the server named. Until
                                the list is known the request is not offered;
                                there is no assumed authority.
                                Yetkili, sunucunun adlandırdığı biridir. Liste
                                bilinene dek istek sunulmaz. */}
                            {providersRead.remote.state === 'loading' && <Checking label={t('ssl.checkingProviders')} />}
                            {providersRead.remote.state === 'unknown' && (
                                <CouldNotCheck
                                    text={t('ssl.providersUnknown')}
                                    onRetry={() => void providersRead.retry()}
                                    busy={providersRead.reading}
                                />
                            )}
                            {providers.length > 1 && (
                                <Field label={t('ssl.provider')} hint={PROVIDER_NOTES[provider] ? t(PROVIDER_NOTES[provider]) : undefined}>
                                    <select
                                        value={provider}
                                        onChange={(e) => {
                                            setProvider(e.target.value);
                                            setEabKid('');
                                            setEabHmac('');
                                        }}
                                        className={`${inputClass} field-md`}
                                    >
                                        {providers.map((p) => (
                                            <option key={p.id} value={p.id}>{p.name}</option>
                                        ))}
                                    </select>
                                </Field>
                            )}
                            {/* EAB fields appear only for a CA that requires them
                                (ZeroSSL, Google) — the panel refuses issuance
                                without them, so asking here is honest, not
                                optional decoration.
                                EAB alanları yalnız gerektiren CA'da görünür
                                (ZeroSSL, Google) — panel bunlarsız vermeyi
                                reddeder; burada sormak dürüsttür, isteğe bağlı
                                süs değil. */}
                            {providers.find((p) => p.id === provider)?.needs_eab && (
                                <>
                                    <Field label={t('ssl.eabKid')} hint={t('ssl.eabHint')}>
                                        <input value={eabKid} onChange={(e) => setEabKid(e.target.value)} className={`${inputClass} field-md`} autoComplete="off" />
                                    </Field>
                                    <Field label={t('ssl.eabHmac')}>
                                        <PasswordInput
                                            value={eabHmac}
                                            onChange={setEabHmac}
                                            autoComplete="new-password"
                                        />
                                    </Field>
                                </>
                            )}
                            <Field label={`${t('ssl.email')} *`} hint={t('ssl.emailHint')}>
                                <input
                                    type="email"
                                    value={email}
                                    onChange={(e) => setEmail(e.target.value)}
                                    placeholder="admin@example.com"
                                    aria-describedby={!email.trim() && !issuing ? 'ssl-issue-reason' : undefined}
                                    className={`${inputClass} field-lg`}
                                />
                                {/* Why Issue is off, next to the field it needs (lab run 6). */}
                                {!email.trim() && !issuing && <p id="ssl-issue-reason" className="mt-1 text-sm text-fg" data-blocked-reason="">{t('ssl.issue.needsEmail')}</p>}
                            </Field>
                            <label className="flex cursor-pointer items-center gap-2">
                                <input type="checkbox" checked={autoRenew} onChange={(e) => setAutoRenew(e.target.checked)} className="h-4 w-4 accent-primary" />
                                <span className="text-sm text-fg">{t('ssl.autoRenewOn')}</span>
                            </label>
                            {mailAvailable === true ? (
                                mailCanBeIncluded ? (
                                    <label className="flex cursor-pointer items-start gap-3 rounded-lg border border-border bg-surface-subtle px-3 py-3" data-ssl-mail-name="">
                                        <input
                                            type="checkbox"
                                            checked={mailIncluded}
                                            onChange={(e) => setExcludeMail(!e.target.checked)}
                                            className="mt-0.5 h-4 w-4 shrink-0 accent-primary"
                                        />
                                        <span>
                                            <span className="block text-sm font-medium text-fg">
                                                {t('certcover.form.mail', { name: mailName })}
                                            </span>
                                            <span className="mt-1 block text-xs text-fg-muted">
                                                {t(mailReach?.state === 'unknown' ? 'certcover.form.mailUnknown' : 'certcover.form.mailHint', { name: mailName })}
                                            </span>
                                        </span>
                                    </label>
                                ) : (
                                    <p className="flex items-start gap-2 rounded-lg border border-border bg-surface-subtle px-3 py-2 text-xs text-fg-muted" data-ssl-mail-name="left-out">
                                        <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-fg-subtle" />
                                        <span>
                                            {mailIsServerName
                                                ? t('certcover.form.mailIsServer', { name: mailName })
                                                : mailReach && mailReach.ips.length > 0
                                                  ? t('certcover.form.mailElsewhere', { name: mailName, ips: mailReach.ips.join(', ') })
                                                  : t('certcover.form.mailNoAddress', { name: mailName })}
                                        </span>
                                    </p>
                                )
                            ) : (
                                <p className="flex items-start gap-2 rounded-lg border border-border bg-surface-subtle px-3 py-2 text-xs text-fg-muted">
                                    <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-fg-subtle" />
                                    <span>{t(mailAvailable === false ? 'ssl.mailUnavailable' : 'ssl.mailCapabilityUnknown')}</span>
                                </p>
                            )}
                            <Button
                                variant="primary"
                                icon={Lock}
                                onClick={() => handleIssue()}
                                aria-describedby={
                                    !email.trim() && !issuing
                                        ? 'ssl-issue-reason'
                                        : gate.kind !== 'open' && !issuing
                                          ? 'ssl-reach-reason'
                                          : undefined
                                }
                                disabled={locked || providersRead.remote.state !== 'known' || issuing || !email || replacementBlockedByMailState || reachHolds}
                                loading={issuing}
                            >
                                {issuing
                                    ? t(data.has_certificate ? 'ssl.reissuing' : 'ssl.issuing')
                                    : t(data.has_certificate ? 'ssl.reissue' : 'ssl.issue')}
                            </Button>
                            {/* Why Get certificate is off because of the domain's DNS, beside it. */}
                            {!issuing && (
                                <CertificateReachNotice
                                    gate={gate}
                                    variant="inline"
                                    domainName={domainName}
                                    onRecheck={() => void reach.retry()}
                                    rechecking={reach.reading}
                                    onLeaveOutMail={() => setExcludeMail(true)}
                                    onRequestAnyway={() => void handleIssue(true)}
                                    requestAnywayDisabled={issuing || !email.trim() || locked}
                                />
                            )}
                        </div>
                    ) : (
                        <form onSubmit={handleUpload} className="space-y-3">
                            <p className="text-sm text-fg-muted">{t('ssl.customDesc')}</p>
                            <Field label={`${t('ssl.cert')} *`}>
                                <input type="file" accept=".pem,.crt,.cer" onChange={(e) => setCertFile(e.target.files?.[0] || null)} className={fileClass} />
                            </Field>
                            <Field label={`${t('ssl.key')} *`}>
                                <input type="file" accept=".pem,.key" onChange={(e) => setKeyFile(e.target.files?.[0] || null)} className={fileClass} />
                            </Field>
                            <Field label={t('ssl.chain')} hint={t('ssl.chainHint')}>
                                <input type="file" accept=".pem,.crt,.cer" onChange={(e) => setChainFile(e.target.files?.[0] || null)} className={fileClass} />
                            </Field>
                            <FormActions>
                                <Button
                                    type="submit"
                                    variant="primary"
                                    icon={Upload}
                                    disabled={locked || uploading || !certFile || !keyFile || replacementBlockedByMailState}
                                    loading={uploading}
                                >
                                    {uploading ? t('ssl.uploading') : t('ssl.upload')}
                                </Button>
                            </FormActions>
                        </form>
                    )}
                </FormSection>
            )}

            {/* HTTPS settings */}
            <FormSection title={t('ssl.httpsSettings')}>
                <ControlledToggle
                    checked={settings.force_https}
                    onChange={(v) => draft.set('force_https', v)}
                    label={t('ssl.forceHttps')}
                    hint={
                        !data.has_certificate
                            ? t('ssl.httpsCertificateRequired')
                            : !certificateReady && !settings.force_https
                              ? t('ssl.usableCertificateRequired')
                            : settings.hsts_enabled
                              ? t('ssl.forceHttpsRequiredByHsts')
                              : t('ssl.forceHttpsHint')
                    }
                    disabled={
                        readOnly ||
                        locked ||
                        draft.saving ||
                        (!certificateReady && !settings.force_https) ||
                        (settings.hsts_enabled && settings.force_https)
                    }
                    changed={draft.isChanged('force_https')}
                />
                {draft.isMoved('force_https') && (
                    <ServerMovedNote value={say(savedSettings.force_https ? 'on' : 'off')} onTake={() => draft.take('force_https')} />
                )}
                <ControlledToggle
                    checked={settings.hsts_enabled}
                    onChange={setHsts}
                    label={t('ssl.hsts')}
                    hint={
                        !data.has_certificate
                            ? t('ssl.httpsCertificateRequired')
                            : !certificateReady && !settings.hsts_enabled
                              ? t('ssl.usableCertificateRequired')
                              : hstsRetirementUntil && !settings.hsts_enabled
                                ? t('ssl.hstsRetirementActive', {
                                      date: hstsRetirementDate,
                                      remaining: hstsRetirementRemaining,
                                  })
                              : t('ssl.hstsHint')
                    }
                    disabled={readOnly || locked || draft.saving || (!certificateReady && !settings.hsts_enabled)}
                    changed={draft.isChanged('hsts_enabled')}
                />
                {draft.isMoved('hsts_enabled') && (
                    <ServerMovedNote value={say(savedSettings.hsts_enabled ? 'on' : 'off')} onTake={() => draft.take('hsts_enabled')} />
                )}
                {data.has_certificate && settings.hsts_enabled && (
                    <div className="ml-7 space-y-2">
                        <div className={`-ml-3 rounded-r pl-3 ${draft.isChanged('hsts_max_age') ? changedRowClass : ''}`}>
                            <Field label={t('ssl.hstsMaxAge')} hint={t('ssl.hstsMaxAgeHint')}>
                                <select
                                    value={settings.hsts_max_age}
                                    onChange={(event) => draft.set('hsts_max_age', Number(event.target.value))}
                                    className={`${inputClass} field-lg`}
                                    disabled={readOnly || locked || draft.saving}
                                >
                                    {!HSTS_PRESETS.some((preset) => preset.seconds === savedSettings.hsts_max_age) && (
                                        <option value={savedSettings.hsts_max_age}>
                                            {t('ssl.hstsMaxAge.current', { seconds: savedSettings.hsts_max_age })}
                                        </option>
                                    )}
                                    {HSTS_PRESETS.map((preset) => (
                                        <option key={preset.seconds} value={preset.seconds}>
                                            {t(preset.label)}
                                        </option>
                                    ))}
                                </select>
                            </Field>
                            {draft.isChanged('hsts_max_age') && (
                                <p className="mt-1 pb-1">
                                    <ChangedMark from={hstsWords(savedSettings.hsts_max_age)} to={hstsWords(settings.hsts_max_age)} />
                                </p>
                            )}
                            {draft.isMoved('hsts_max_age') && (
                                <ServerMovedNote value={hstsWords(savedSettings.hsts_max_age)} onTake={() => draft.take('hsts_max_age')} />
                            )}
                        </div>
                        <p className="flex items-start gap-2 rounded-lg border border-warning-mark/50 bg-warning-mark/20 px-3 py-2 text-xs text-fg-muted">
                            <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-warning" />
                            <span>{t('ssl.hstsHttpsOnly')}</span>
                        </p>
                    </div>
                )}
                {data.has_certificate && mailAvailable === true && (
                    <>
                        <ControlledToggle
                            checked={settings.secure_mail === true}
                            onChange={(v) => draft.set('secure_mail', v)}
                            label={t('ssl.secureMail')}
                            hint={
                                savedSettings.secure_mail === null
                                    ? t('ssl.mailStateUnknown')
                                    : !certificateReady
                                    ? t('ssl.usableCertificateRequired')
                                    : certificateDNSNames === null
                                    ? t('ssl.secureMailCoverageUnknown', { name: mailName })
                                    : mailCovered
                                      ? t('ssl.secureMailHint', { name: mailName })
                                      : t('ssl.secureMailNotCovered', { name: mailName })
                            }
                            disabled={
                                readOnly ||
                                locked ||
                                draft.saving ||
                                savedSettings.secure_mail === null ||
                                (settings.secure_mail !== true && (!certificateReady || !mailCovered))
                            }
                            changed={draft.isChanged('secure_mail')}
                        />
                        {draft.isMoved('secure_mail') && savedSettings.secure_mail !== null && (
                            <ServerMovedNote value={say(savedSettings.secure_mail ? 'on' : 'off')} onTake={() => draft.take('secure_mail')} />
                        )}
                    </>
                )}
                {data.has_certificate && mailAvailable !== true && (
                    <p className="flex items-start gap-2 rounded-lg border border-border bg-surface-subtle px-3 py-2 text-xs text-fg-muted">
                        <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-fg-subtle" />
                        <span>{t(mailAvailable === false ? 'ssl.mailUnavailable' : 'ssl.mailCapabilityUnknown')}</span>
                    </p>
                )}
                {settingsReport && <SettingsSaveReport report={settingsReport} />}
            </FormSection>
            <SaveBar
                count={draft.count}
                saving={draft.saving}
                blockedBy={
                    stale || locked
                        ? say('stale')
                        : settings.hsts_enabled && !settings.force_https
                            ? t('ssl.forceHttpsRequiredByHsts')
                            : undefined
                }
                unknown={draft.outcome === 'unknown' ? { held: draft.held, checking: ssl.reading, onCheck: () => void loadSSLData() } : undefined}
                onSave={saveSettings}
                onDiscard={() => {
                    setSettingsReport(null);
                    draft.reset();
                }}
            />
        </div>
    );
}

// How the last Save of the settings block ended, part by part (D-024): what
// was saved, what the server refused and why, what is not known, and what was
// not sent; then who acts and how it resumes.
// Ayarlar bloğunun son Kaydet'inin parça parça nasıl bittiği; sonra kim ne yapar.
function SettingsSaveReport({ report }: { report: SettingsReport }) {
    const { t } = useI18n();
    const names = (parts: SettingsPart[]) => parts.map((part) => t(PART_WORDS[part])).join(', ');
    return (
        <div role="alert" data-ssl-save-report="" className="space-y-1.5 rounded-lg border border-danger/30 bg-danger/5 px-3 py-3 text-sm text-fg">
            {report.saved.length > 0 && <p>{t('ssl.save.saved', { parts: names(report.saved) })}</p>}
            {report.refused && (
                <p className="text-danger">
                    {t('ssl.save.refused', { part: t(PART_WORDS[report.refused.part]), reason: apiErrorText(report.refused.problem, t, 'ssl.settingsFailed') })}
                </p>
            )}
            {report.unknown && <p className="text-warning">{t('ssl.save.unknown', { part: t(PART_WORDS[report.unknown]) })}</p>}
            {report.notSent.length > 0 && <p>{t('ssl.save.notSent', { parts: names(report.notSent) })}</p>}
            {/* A lost answer's next step is the save bar's own sentence. */}
            {!report.unknown && <p className="text-fg-muted">{t('ssl.save.next')}</p>}
        </div>
    );
}

const fileClass =
    'w-full rounded-lg border border-border bg-surface px-3 py-2 text-sm text-fg file:mr-3 file:rounded file:border-0 file:bg-surface-2 file:px-3 file:py-1 file:text-fg hover:file:bg-surface-3';

function Detail({ label, value }: { label: string; value: React.ReactNode }) {
    return (
        <div className="flex gap-2">
            <dt className="text-fg-subtle">{label}:</dt>
            <dd className="font-medium text-fg">{value}</dd>
        </div>
    );
}

function TabBtn({ active, onClick, icon: Icon, label }: { active: boolean; onClick: () => void; icon: typeof Shield; label: string }) {
    return (
        <button
            onClick={onClick}
            className={`-mb-px flex items-center gap-2 border-b-2 px-3 py-2 text-sm font-medium transition-colors ${
                active ? 'border-primary text-primary' : 'border-transparent text-fg-muted hover:text-fg'
            }`}
        >
            <Icon className="h-4 w-4" />
            {label}
        </button>
    );
}

// A switch of the settings block; a changed one is marked (alpha.132).
function ControlledToggle({
    checked,
    onChange,
    label,
    hint,
    disabled = false,
    changed = false,
}: {
    checked: boolean;
    onChange: (v: boolean) => void;
    label: string;
    hint?: string;
    disabled?: boolean;
    changed?: boolean;
}) {
    return (
        <label className={`-mx-3 flex items-start gap-3 rounded-r px-3 py-1.5 ${changed ? changedRowClass : ''} ${disabled ? 'cursor-not-allowed' : 'cursor-pointer'}`}>
            <input
                type="checkbox"
                checked={checked}
                disabled={disabled}
                onChange={(e) => onChange(e.target.checked)}
                className={`mt-0.5 h-4 w-4 accent-primary ${disabled ? 'opacity-60' : ''}`}
            />
            <span className={disabled ? 'opacity-60' : ''}>
                <span className="block text-sm text-fg">
                    {label}
                    {changed && <ChangedMark switched={checked} />}
                </span>
                {hint && <span className="block text-xs text-fg-subtle">{hint}</span>}
            </span>
        </label>
    );
}

function PlannedCertificateNames({
    names,
    inventoryComplete,
}: {
    names: string[];
    inventoryComplete: boolean;
}) {
    const { t } = useI18n();

    return (
        <div className="rounded-lg border border-border bg-surface-subtle px-3 py-3">
            <p className="text-sm font-semibold text-fg">{t('ssl.willCover')}</p>
            <p className="mt-0.5 text-xs text-fg-muted">{t('ssl.willCoverHint')}</p>
            {!inventoryComplete && <p className="mt-1 text-xs text-warning">{t('ssl.managedNamesUnknown')}</p>}
            <div className="mt-2 flex flex-wrap gap-1.5">
                {names.map((name) => (
                    <span
                        key={normaliseDNSName(name)}
                        className="rounded-md border border-border bg-surface px-2 py-1 font-mono text-xs text-fg-muted"
                    >
                        {name}
                    </span>
                ))}
            </div>
        </div>
    );
}

function renewalStatusMeta(status: string): { label: TranslationKey; color: string } | null {
    switch (status) {
        case 'current':
            return { label: 'ssl.renewal.current', color: 'text-success' };
        case 'renewed':
            return { label: 'ssl.renewal.renewed', color: 'text-success' };
        case 'expiring':
            return { label: 'ssl.renewal.expiring', color: 'text-warning' };
        case 'failed':
            return { label: 'ssl.renewal.failed', color: 'text-danger' };
        case 'activation_pending':
            return { label: 'ssl.renewal.activationPending', color: 'text-warning' };
        case 'dependents_pending':
            return { label: 'ssl.renewal.dependentsPending', color: 'text-warning' };
        case 'waiting_for_owner':
            return { label: 'ssl.renewal.waitingForOwner', color: 'text-warning' };
        default:
            // A certificate of an earlier release whose move to the
            // operating system's renewal failed (move_failed_<kind>).
            if (status.startsWith('move_failed_')) {
                return { label: 'ssl.renewal.moveFailed', color: 'text-warning' };
            }
            return null;
    }
}

function normaliseDNSName(name: string): string {
    return name.trim().toLowerCase().replace(/\.$/, '');
}

// The end of an HSTS retirement on THIS browser's clock (D-032 clock rule, as
// lib/accessObservation.ts and the Dashboard's scan age). The server states the
// time left on its own clock when it answered; the page adds it to the moment
// it received that answer, which is not earlier than the server's measurement,
// so the end is never earlier than the server allows and controls the server
// still refuses are not offered. The browser never compares its clock with the
// server's stamp. An older server without the field, or a value that is not a
// finite number, keeps the absolute hsts_retire_after rule.
// HSTS geri çekilmesinin bu tarayıcının saatindeki sonu: sunucunun kendi
// saatiyle söylediği kalan süre, yanıtın alındığı ana eklenir.
function hstsRetirementEnd(settings: { hsts_retire_after?: string | null; hsts_retire_remaining_seconds?: number | null } | undefined, observedAt: number): Date | null {
    if (!settings) return null;
    const remaining = settings.hsts_retire_remaining_seconds;
    if (typeof remaining === 'number' && Number.isFinite(remaining)) {
        return remaining > 0 ? new Date(observedAt + remaining * 1_000) : null;
    }
    if (!settings.hsts_retire_after) return null;
    const retireAfter = new Date(settings.hsts_retire_after);
    return Number.isFinite(retireAfter.getTime()) ? retireAfter : null;
}

function activeHSTSRetirement(end: Date | null, nowMs: number): Date | null {
    return end && end.getTime() > nowMs ? end : null;
}

function formatHSTSRetirementDate(retireAfter: Date, locale: string): string {
    return formatDateTime(retireAfter, locale, { dateStyle: 'medium', timeStyle: 'medium' });
}

function formatHSTSRemaining(retireAfter: Date, nowMs: number, locale: string): string {
    return formatHSTSRemainingSeconds((retireAfter.getTime() - nowMs) / 1_000, locale);
}

function uniqueDNSNames(names: string[]): string[] {
    const unique = new Map<string, string>();
    for (const name of names) {
        const normalised = normaliseDNSName(name);
        if (normalised && !unique.has(normalised)) unique.set(normalised, name.trim().replace(/\.$/, ''));
    }
    return [...unique.values()];
}

function resolveCertificateProvider(certificate: SSLCertificate, providers: SSLProvider[]): string | null {
    const explicitProvider = certificate.provider_id?.trim();
    if (explicitProvider) return explicitProvider;

    const issuer = certificate.issuer.trim().toLowerCase();
    if (!issuer) return null;
    const directMatch = providers.find((candidate) => {
        const id = candidate.id.trim().toLowerCase();
        const name = candidate.name.trim().toLowerCase();
        return (id && issuer.includes(id)) || (name && (issuer.includes(name) || name.includes(issuer)));
    });
    if (directMatch) return directMatch.id;

    const knownIssuers = [
        { id: 'letsencrypt', fragments: ["let's encrypt", 'isrg'] },
        { id: 'zerossl', fragments: ['zerossl'] },
        { id: 'google', fragments: ['google trust services', 'gts'] },
    ];
    const knownIssuer = knownIssuers.find((candidate) =>
        candidate.fragments.some((fragment) => issuer.includes(fragment)),
    );
    if (!knownIssuer) return null;
    return providers.find((candidate) => candidate.id.toLowerCase() === knownIssuer.id)?.id ?? knownIssuer.id;
}

export function certificateCoversName(dnsNames: string[], hostname: string): boolean {
    const normalisedHostname = normaliseDNSName(hostname);
    return dnsNames.some((dnsName) => {
        const pattern = normaliseDNSName(dnsName);
        if (pattern === normalisedHostname) return true;
        if (!pattern.startsWith('*.')) return false;

        const suffix = pattern.slice(2);
        if (!normalisedHostname.endsWith(`.${suffix}`)) return false;
        return normalisedHostname.split('.').length === suffix.split('.').length + 1;
    });
}

// A certificate request that went ahead although the validation probe could
// not be sent from this server: the site listens on an address that is not
// this server's (set11 cell A6, 2026-10-11). The address, or ''.
type IssuedAnswer = { status?: unknown; validation_probe?: unknown; validation_unknown_reason?: unknown; validation_address?: unknown; mail_note?: unknown; mail_served?: unknown; previous_certificate?: unknown };

// alpha.134: the certificate the site used before is removed with certbot once
// the new one is served. What was kept is in the answer for an administrator
// only (the server sends it to nobody else), said once as a warning.
// Önceki sertifikadan korunanı yalnız yönetici görür.
function previousKeptSentence(answer: IssuedAnswer | null | undefined, t: (key: TranslationKey, vars?: Record<string, string>) => string): string {
    const kept = answer?.previous_certificate;
    if (!kept || typeof kept !== 'object') return '';
    const { outcome, lineage, detail } = kept as Record<string, unknown>;
    const text = (value: unknown) => (typeof value === 'string' ? value : '');
    if (outcome === 'in_use' && text(detail)) return t('certcover.previousKept.in_use', { lineage: text(lineage), file: text(detail) });
    if (outcome === 'owner_changed' && text(lineage)) return t('certcover.previousKept.owner_changed', { lineage: text(lineage) });
    return t('certcover.previousKept.retry');
}

function validationNotRunAddress(answer: IssuedAnswer | null | undefined): string {
    if (!answer || answer.validation_probe !== 'not_run' || answer.validation_unknown_reason !== 'address_not_local') return '';
    return typeof answer.validation_address === 'string' ? answer.validation_address : '';
}
