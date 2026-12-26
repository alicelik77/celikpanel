import { Suspense, lazy } from 'react';
import type { ApiError } from '../lib/apiError';
import type { FinishWords } from '../lib/packageFinish';
import type { PackageRepairProps } from './PackageFinish';
import { CopyCommand } from './CopyCommand';
import { ErrorBanner } from './ui';

// "Finish" and the command (./PackageFinish.tsx) as their own chunk: until it
// has arrived, and when it cannot, the command alone stands here as before.
// "Tamamla" kendi paketiyle gelir; gelene dek ya da gelemezse komut tek başına durur.
const PackageFinish = lazy<(props: PackageRepairProps) => JSX.Element>(() => import('./PackageFinish').catch(() => ({ default: CopyCommand })));

const CUT_OFF = /--configure|--reinstall|--fix-broken/;

/**
 * The command under a reason. One that repairs a package installation that was
 * cut off has "Finish" before it; every other command stays a command.
 */
export function PackageRepair(props: PackageRepairProps) {
    const command = <CopyCommand command={props.command} />;
    return CUT_OFF.test(props.command) ? <Suspense fallback={command}><PackageFinish {...props} /></Suspense> : command;
}

/**
 * A refusal that can carry such a command, or a question that could not be answered because of it
 * (packageRepairNote): the reason, then "Finish" and the command. onFinished reads the question again.
 */
export function RepairableError({ error, className, onFinished }: { error: ApiError | null; className?: string; onFinished?: () => void }) {
    const command = error?.vars?.command;
    if (!error || !command) return <ErrorBanner error={error} className={className} />;
    return (
        <div className={className}>
            <ErrorBanner error={{ ...error, vars: { ...error.vars, command: '' } }} />
            <PackageRepair command={command} next="same" onFinished={onFinished} />
        </div>
    );
}

/** The same button for a message or a window's end, where only a button fits. */
export function repairFix(error: ApiError, words: Omit<FinishWords, 'next'>): { label: string; run: () => void } | undefined {
    if (!CUT_OFF.test(error.vars?.command ?? '')) return undefined;
    return { label: words.t('services.operation.finishPackages'), run: () => { void import('../lib/packageFinish').then((flow) => flow.finishPackages({ ...words, next: 'same' })); } };
}
