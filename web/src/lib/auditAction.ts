import type { TranslationKey } from '../i18n/en';
import { componentName } from './componentName';

// What an audit action says in Recent activity, after the user's name. The
// Panel writes an action as its name, then optionally ':' and a target, then
// optionally details after a space or ' — ' (cmd/panel auditActionNames lists
// every name; tests/audit-actions.test.mjs requires a sentence for each). The
// Dashboard showed the raw action for every name but two (set16 observation
// O3: server.setup.child:nginx, server_setup_mail_enrollment_requested on both
// installed servers). The details stay out of the sentence. An action this
// page has no words for (a newer Panel) is said as its words, never as its
// raw id: dots, underscores, colons and dashes become spaces.
//
// Bir denetim eyleminin Son etkinlik'teki cümlesi. Panel eylemi ad, isteğe
// bağlı ':' ve hedef, isteğe bağlı ayrıntı olarak yazar. Ayrıntı cümleye
// girmez. Sayfanın bilmediği bir eylem ham kimlik olarak değil, sözcükleri
// olarak gösterilir.

type Translate = (key: TranslationKey, vars?: Record<string, string | number>) => string;

const profileNames: Record<string, TranslationKey> = {
    'core-mail': 'dashboard.audit.profile.coreMail',
    webmail: 'dashboard.audit.profile.webmail',
    'protected-mail': 'dashboard.audit.profile.protectedMail',
};

// The names whose target is a catalogue component (or a service unit named
// like one), said by its display name.
const componentTarget = /^(?:service\.(?:install|uninstall|start|stop|restart|reload)|server\.setup\.child)(?:\.|$)/;

export interface AuditActionParts {
    name: string;
    target: string;
}

export function auditActionParts(action: string): AuditActionParts {
    const event = action.split(' — ', 1)[0].trim();
    const match = /^([^:\s]+)(?::(\S*))?/.exec(event);
    if (!match) return { name: '', target: '' };
    // The target is the first ':' segment: domain.delete.pending:<domain>:<stage>,
    // service.uninstall:<component>:<package>.
    return { name: match[1], target: (match[2] ?? '').split(':', 1)[0] };
}

function targetText(name: string, target: string, t: Translate): string {
    if (!target) return '';
    if (name.startsWith('mail.profile.install')) {
        const key = profileNames[target];
        return key ? t(key) : target;
    }
    if (name === 'user.create') return target.split('/', 1)[0];
    if (componentTarget.test(name)) return componentName(target, t);
    return target;
}

// The name becomes words; its target is kept as written, after them, so a
// domain or an address stays readable ("example.com", not "example com").
// Ad sözcüklere çevrilir; hedef yazıldığı gibi arkasında kalır.
export function humaniseAuditAction(action: string): string {
    const { name, target } = auditActionParts(action);
    const words = name.replace(/[._:\-/]+/g, ' ').trim();
    if (words) return target ? `${words} ${target}` : words;
    const event = action.split(' — ', 1)[0].trim();
    return event.split(/\s/, 1)[0].replace(/[._:\-/]+/g, ' ').trim() || action.trim();
}

// Setup prepares a mail profile as one of its steps and writes the profile's
// id as the target (server.setup.child:protected-mail). The owner saw
// "prepared protected-mail during setup" on alpha.92 (2026-10-16); a profile
// is said by its name, and in Turkish as a profile, not as a component.
// Kurulum bir posta profilini adımlarından biri olarak hazırlar ve hedefe
// profilin kimliğini yazar; profil adıyla, Türkçede bileşen değil profil
// olarak söylenir.
const setupChildProfileSentence: Record<string, TranslationKey> = {
    'server.setup.child': 'dashboard.audit.setupChildProfile',
    'server.setup.child.failed': 'dashboard.audit.setupChildProfileFailed',
};

export function auditActionText(action: string, t: Translate): string {
    const { name, target } = auditActionParts(action);
    if (!/^[a-z0-9_]+(?:[.-][a-z0-9_]+)*$/.test(name)) return humaniseAuditAction(action);
    const profileSentence = setupChildProfileSentence[name];
    if (profileSentence && profileNames[target]) return t(profileSentence, { target: t(profileNames[target]) });
    const key = `dashboard.audit.action.${name}` as TranslationKey;
    const said = t(key, { target: targetText(name, target, t) });
    // No words for this name, or words that need a target the action lacks.
    if (said === key || (!target && t(key).includes('{target}'))) return humaniseAuditAction(action);
    return said;
}

// What a row is about, from the resource the Panel recorded: the kind in
// words, and its number only when the Panel recorded one ("Domain #2", and
// "Service" alone for a service without an id, never "service #"). A kind
// this page has no words for (a newer Panel) is said as its words.
// Satirin neyle ilgili oldugu: tur sozcukle, numara yalniz kayitliysa.
export function auditResourceText(type: string | undefined, id: number | undefined, t: Translate): string {
    const kind = (type ?? '').trim();
    if (!kind) return '';
    const key = `audit.resource.${kind}` as TranslationKey;
    const said = t(key);
    const label = said === key ? kind.replace(/[._:\-/]+/g, ' ').trim() : said;
    return id !== undefined && id > 0 ? `${label} #${id}` : label;
}

function labelled(key: string, value: unknown, label: (key: string) => string, words: (key: string, value: unknown) => string | null): string {
    const say = (item: unknown): string => {
        const said = words(key, item);
        if (said !== null) return said;
        if (item === true || item === null || item === undefined) return '';
        if (Array.isArray(item)) return item.map(say).filter(Boolean).join(', ');
        if (typeof item !== 'object') return String(item);
        return Object.entries(item as Record<string, unknown>)
            .filter(([, inner]) => inner !== null && inner !== undefined && inner !== '' && inner !== false && !(Array.isArray(inner) && inner.length === 0))
            .map(([name, inner]) => labelled(name, inner, label, words)).join(', ');
    };
    const text = say(value);
    return text ? `${label(key)}: ${text}` : label(key);
}

// Who did it. The Panel writes the reserved name "system" for an action that
// has no signed-in user (cmd/panel/audit.go); that one name is said in the
// interface language, every other name is shown exactly as the user typed it.
//
// Eylemi kimin yaptığı. Panel, oturum açmış kullanıcısı olmayan eylem için
// "system" adını yazar; yalnızca bu ad arayüz dilinde söylenir, kullanıcı
// adları olduğu gibi gösterilir.
// The details of an audit row (alpha.107, D-038 §16), said as short
// "label: value" parts in the order they were written; empty and false values
// are left out, true says the label alone.
// Bir denetim satırının ayrıntıları, kısa "etiket: değer" parçaları olarak.
//
// A value that holds more values (a plan's rights, its limits) is said part by
// part, "label: value, label: value"; `words` says the values the page has its
// own words for (lib/auditDetails.ts).
export function auditDetailParts(details: unknown, label: (key: string) => string, words: (key: string, value: unknown) => string | null = () => null): string[] {
    if (!details || typeof details !== 'object' || Array.isArray(details)) return [];
    const parts: string[] = [];
    for (const [key, value] of Object.entries(details as Record<string, unknown>)) {
        if (value === null || value === undefined || value === '' || value === false) continue;
        if (Array.isArray(value) && value.length === 0) continue;
        if (key === 'from' || key === 'to' || key === 'operation' || key === 'code' || key === 'confirmed_sha256' || key === 'name' || key === 'pin_path' || key === 'owner_files' || key === 'by' || key === 'path' || key === 'from_type' || key === 'to_type' || key === 'reason' || key === 'effective' || key === 'installed_packages' || key === 'component') continue;
        parts.push(labelled(key, value, label, words));
    }
    const record = details as Record<string, unknown>;
    if (typeof record.from === 'string' || typeof record.to === 'string') {
        parts.unshift(`${record.from || '—'} → ${record.to || '—'}`);
    }
    if (typeof record.component === 'string' && record.component) parts.unshift(record.component);
    return parts;
}

export function auditActorName(username: string, t: Translate): string {
    return username === 'system' ? t('dashboard.audit.actor.system') : username;
}
