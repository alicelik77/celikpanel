import { readRemote } from './remote';

// The language the signed-in person reads the panel in, kept on the server
// for the letters it writes to them: their own, GET and PUT
// /api/v1/me/language. It never changes the language of the screen.
//
// Kişinin paneli okuduğu dil; sunucu ona yazdığı mektuplar için saklar.
// Ekranın dilini hiçbir zaman değiştirmez.
export const ACCOUNT_LANGUAGE_URL = '/api/v1/me/language';

/**
 * Saves the language when the server has another one or none. Quiet: a panel
 * that cannot read or save it (an older one, an outage) keeps the letters as
 * they are, and the next sign-in tries again. False when the server did not
 * confirm it.
 */
export async function keepAccountLanguage(locale: string): Promise<boolean> {
    const read = await readRemote(ACCOUNT_LANGUAGE_URL, (raw) => {
        const language = (raw as { language?: unknown } | null)?.language;
        if (typeof language !== 'string') throw new Error('not a language');
        return language;
    }, undefined, { credentials: 'same-origin', cache: 'no-store' });
    if (read.state !== 'known') return false;
    if (read.value === locale) return true;
    try {
        const response = await fetch(ACCOUNT_LANGUAGE_URL, {
            method: 'PUT',
            credentials: 'same-origin',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ language: locale }),
        });
        return response.ok;
    } catch {
        return false;
    }
}
