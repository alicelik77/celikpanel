import { enPackageFinish, type PackageFinishKey } from './packageFinish/en';
import { trPackageFinish } from './packageFinish/tr';
import { routeWord } from './routeWords.ts';

// The copy of finishing a package installation that was cut off (26 December
// 2026, like ./dbManager.ts): loaded with the button that uses it.
// Yarıda kesilen paket kurulumunu tamamlamanın metni: düğmesiyle birlikte gelir.
export function packageFinishTranslation(locale: string | undefined, key: PackageFinishKey, values?: Record<string, string | number>): string {
    return routeWord('packageFinish', locale ?? 'en', key, values, enPackageFinish, trPackageFinish) ?? key;
}

export type { PackageFinishKey };
