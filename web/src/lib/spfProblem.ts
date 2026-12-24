import type { TranslationKey } from '../i18n/en';

// Why an SPF record is not completed by the panel, who acts and what to do.
// The SPF card and the mail health line on the same page say it with the
// same sentence.
export function spfProblemText(problem?: string): TranslationKey {
    switch (problem) {
        case 'several': return 'mailauth.spf.several';
        case 'redirect': return 'mailauth.spf.redirect';
        case 'lookups': return 'mailauth.spf.lookups';
        default: return 'mailauth.spf.unreadable';
    }
}
