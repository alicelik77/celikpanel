// The signed-in person changed something the whole page shows about them (their
// user name, 19 December 2026). The page that made the change announces it; the
// sign-in gate (App.tsx) reads who is signed in again, so the header and every
// page show the new value without a reload. Only a read follows, never a repeat
// of the change.
//
// Oturum açan kişi, sayfanın her yerinde görünen bir bilgisini (kullanıcı adını)
// değiştirdi. Değişikliği yapan sayfa bunu duyurur; giriş kapısı kimliği yeniden
// okur, sayfa yenilenmeden yeni değer görünür.

export const OWN_IDENTITY_CHANGED_EVENT = 'celikpanel:own-identity-changed';

export function announceOwnIdentityChanged(): void {
    if (typeof window === 'undefined' || typeof window.dispatchEvent !== 'function') return;
    window.dispatchEvent(new Event(OWN_IDENTITY_CHANGED_EVENT));
}
