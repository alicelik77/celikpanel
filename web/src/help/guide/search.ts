import type { GuideBlock, GuideChapter, GuideIndex, GuideInline } from './types';

// The guide's search, shared by the panel and by web/scripts/build-guide.mjs,
// which writes the index with these same functions (Node strips the types).
// Keep this file free of runtime imports so both can load it.
//
// Words are folded so that every language is typed the same way on any
// keyboard: "Şifre", "sifre" and "ŞİFRE" all match, "definicao" is "definição"
// and "ещё" is "еще". Letters of every script count. A term matches the start
// of a word, so "dosya" finds "dosyaları". Chinese has no spaces between its
// words: a run of its characters stands on its own beside Latin words and
// digits, and is found anywhere inside a longer run.
// Kılavuz araması; panel ve build-guide.mjs aynı işlevleri kullanır. Sözcükler
// katlanır, terim sözcüğün başıyla eşleşir; Çincede metnin her yerinde aranır.

// Letters that are not a plain letter with a mark, which NFKD takes apart.
const FOLD: Record<string, string> = { ı: 'i', ß: 'ss', æ: 'ae', œ: 'oe', ø: 'o', ł: 'l', đ: 'd' };
const HAN = /\p{Script=Han}/u;

export function fold(text: string): string {
    return text
        .toLowerCase()
        .normalize('NFKD')
        .replace(/\p{M}+/gu, '')
        .replace(/[ıßæœøłđ]/g, (c) => FOLD[c] ?? c)
        .replace(/\p{Script=Han}+/gu, ' $& ')
        .replace(/[^\p{L}\p{N}]+/gu, ' ')
        .trim();
}

// Words that would match almost every section in either language.
const STOP = new Set([
    'the', 'and', 'for', 'you', 'your', 'with', 'that', 'this', 'are', 'not', 'from', 'can', 'has', 'have',
    'will', 'its', 'all', 'any', 'but', 'when', 'then', 'than', 'into', 'only', 'what', 'who', 'how', 'was',
    'bir', 'icin', 'gibi', 'olan', 'daha', 'her', 'cok', 'sonra', 'once', 'veya', 'yalniz', 'ancak', 'nasil',
]);

// Small words a person types between the words they look for ("mot de passe",
// "caixa de correio", "пароль для почты"). A search with other words in it does
// not ask for them, nor for a word the index leaves out. They stay in the index.
const SMALL = new Set([
    'los', 'las', 'una', 'para', 'con', 'por', 'der', 'die', 'das', 'und', 'mit', 'fur', 'les', 'des', 'une', 'pour',
    'dans', 'avec', 'uma', 'dos', 'как', 'для', 'что', 'это', 'или', 'при',
]);

const indexed = (word: string) => HAN.test(word) || (word.length >= 3 && !STOP.has(word));

/** The distinct folded words of a text worth indexing, in first-seen order. */
export function wordsOf(text: string): string[] {
    const seen = new Set<string>();
    for (const word of fold(text).split(' ')) {
        if (indexed(word)) seen.add(word);
    }
    return [...seen];
}


// The index carries only what finds a chapter quickly: titles, headings and
// keywords. The words of the chapters' text come from the chapters
// themselves, fetched when someone searches (GuidePage), so no text is kept
// twice. chapterBodies gives a fetched chapter's words per section.
// Dizin yalnız başlık, ara başlık ve anahtar sözcük taşır; metnin sözcükleri
// arama yapılınca bölümlerin kendisinden gelir.

function inlineText(value: GuideInline): string {
    if (typeof value === 'string') return value;
    return value.map((part) => {
        if (typeof part === 'string') return part;
        if (part[0] === 'c') return part[1];
        if (part[0] === 'b') return inlineText(part[1]);
        if (part[0] === 'g') return inlineText(part[3]);
        return inlineText(part[2]);
    }).join(' ');
}

function blockText(block: GuideBlock): string {
    switch (block[0]) {
        case 'h': return inlineText(block[3]);
        case 'p': return inlineText(block[1]);
        case 'ul': case 'ol': return block[1].map(inlineText).join(' ');
        case 't': return [...block[1], ...block[2].flat()].map(inlineText).join(' ');
        case 'pre': return block[1];
        default: return block[1].map(blockText).join(' ');
    }
}

/** A chapter's words per section: anchor ('' for the opening text) -> words. */
export function chapterBodies(chapter: GuideChapter): Record<string, string> {
    const texts: Record<string, string> = { '': '' };
    let anchor = '';
    for (const block of chapter.blocks) {
        if (block[0] === 'h') anchor = block[2];
        texts[anchor] = `${texts[anchor] ?? ''} ${blockText(block)}`;
    }
    return Object.fromEntries(Object.entries(texts).map(([key, text]) => [key, wordsOf(text).join(' ')]));
}

export interface GuideHit {
    chapter: number;
    anchor: string;
    heading: string;
    score: number;
}

/**
 * Sections whose heading, keywords or (when given) text hold a word that starts
 * with each term of the query, small words aside. bodies: chapter id -> chapterBodies of that chapter.
 */
export function searchGuide(index: GuideIndex, query: string, bodies: Record<string, Record<string, string>> = {}, limit = 20): GuideHit[] {
    const terms = [...new Set(fold(query).split(' ').filter((term) => term.length >= 2 || HAN.test(term)))];
    if (terms.length === 0) return [];
    const asked = terms.filter((term) => indexed(term) && !SMALL.has(term));
    const needed = new Set(asked.length > 0 ? asked : terms);
    const has = (words: string, term: string) => words.includes(HAN.test(term) ? term : ` ${term}`);
    const hits: GuideHit[] = [];
    index.search.forEach(([chapter, anchor, heading, words], order) => {
        const head = ` ${fold(heading)} ${words} `;
        const body = ` ${bodies[index.chapters[chapter]?.id ?? '']?.[anchor] ?? ''} `;
        let score = 0;
        for (const term of terms) {
            if (has(head, term)) score += 3;
            else if (has(body, term)) score += 1;
            else if (needed.has(term)) return;
        }
        // The chapter's own entry wins a tie with one of its sections, and
        // earlier entries come first among equals.
        hits.push({ chapter, anchor, heading, score: score + (anchor === '' ? 0.5 : 0) - order / 1e6 });
    });
    return hits.sort((a, b) => b.score - a.score).slice(0, limit);
}
