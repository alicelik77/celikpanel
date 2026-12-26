import { useEffect, useRef, useState } from 'react';
import { useI18n } from '../i18n';
import { packageFinishTranslation } from '../i18n/packageFinish';
import { finishPackages, readUnfinishedPackages, rereadPrograms, type FinishNext } from '../lib/packageFinish';
import { usePackageFinishSignal } from '../lib/packageFinishSignal';
import { CopyCommand } from './CopyCommand';
import { Button } from './ui';

export interface PackageRepairProps {
    command: string;
    next: FinishNext;
    onFinished?: () => void;
}

// The way on from a package installation that was cut off, beside the reason
// that names it: "Finish" first, the owner's own command as the second way.
// Whether the button stands here is the Agent's answer (a read): not on a
// server whose package manager has no such work built, and no longer once
// nothing is unfinished.
//
// Yarıda kesilen paket kurulumundan çıkış: önce "Tamamla", ikinci yol olarak
// komut. Düğmenin sunulup sunulmadığını Agent'ın yanıtı belirler.
export default function PackageFinish({ command, next, onFinished }: PackageRepairProps) {
    const { t, locale } = useI18n();
    const [offer, setOffer] = useState<'reading' | 'yes' | 'no' | 'none'>('reading');
    const [asking, setAsking] = useState(false);
    const alive = useRef(true);
    const offered = useRef(offer);
    const look = async () => {
        const { state } = await readUnfinishedPackages();
        if (!alive.current) return;
        const now = state === 'unsupported' ? 'no' : state === 'none' ? 'none' : 'yes';
        // Finished meanwhile without this button: the lists are older than that.
        if (now === 'none' && offered.current === 'yes') void rereadPrograms();
        offered.current = now;
        setOffer(now);
    };
    useEffect(() => {
        alive.current = true;
        void look();
        return () => { alive.current = false; };
    }, []);
    const press = async () => {
        setAsking(true);
        const finished = await finishPackages({ locale, t, next });
        if (finished) onFinished?.();
        if (!alive.current) return;
        setAsking(false);
        if (finished) setNone();
        else void look();
    };
    const setNone = () => { offered.current = 'none'; setOffer('none'); };
    // The same work, done from another place on this page.
    const { finished: done } = usePackageFinishSignal();
    const known = useRef(done);
    useEffect(() => {
        if (known.current === done) return;
        known.current = done;
        if (offered.current === 'yes') setNone();
    }, [done]);
    if (offer === 'none') {
        return (
            <p role="status" className="mt-2 text-sm font-medium text-success" data-package-finish="none">
                {packageFinishTranslation(locale, 'pkgfin.noneLeft')}
            </p>
        );
    }
    return (
        <div data-package-finish={offer}>
            {offer !== 'no' && (
                <div className="mt-2">
                    <Button type="button" variant="primary" loading={offer === 'reading' || asking} onClick={() => void press()} data-package-finish-button="">
                        {packageFinishTranslation(locale, 'pkgfin.finish')}
                    </Button>
                </div>
            )}
            <CopyCommand command={command} label={offer === 'no' ? undefined : packageFinishTranslation(locale, 'pkgfin.orCommand')} />
        </div>
    );
}
