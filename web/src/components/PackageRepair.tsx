import { Suspense, lazy } from 'react';
import type { PackageRepairProps } from './PackageFinish';
import { CopyCommand } from './CopyCommand';

// "Finish" and the command (./PackageFinish.tsx) as their own chunk: until it
// has arrived, and when it cannot, the command alone stands here as before.
// "Tamamla" kendi paketiyle gelir; gelene dek ya da gelemezse komut tek başına durur.
const PackageFinish = lazy<(props: PackageRepairProps) => JSX.Element>(() => import('./PackageFinish').catch(() => ({ default: CopyCommand })));

/**
 * The command under a reason. One that repairs a package installation that was
 * cut off has "Finish" before it; every other command stays a command.
 */
export function PackageRepair(props: PackageRepairProps) {
    const command = <CopyCommand command={props.command} />;
    return /--configure|--reinstall/.test(props.command) ? <Suspense fallback={command}><PackageFinish {...props} /></Suspense> : command;
}
