import { PanelAddressHint } from './PanelAddressHint';
import { BrandMark } from './BrandMark';
import { lazy, Suspense, useState, useEffect, useSyncExternalStore } from 'react';
import { Eye, EyeOff } from 'lucide-react';
import { api, type CurrentUser, type DemoAccount, type SigninPause, type SigninPausedError } from '../lib/api';
import { useI18n } from '../i18n';
import { useAccessGuidance } from '../lib/accessGuidance';
import { signinRefusal, subscribeSigninRefusal } from '../auth/signinRefusal';
import { sessionProofNotDelivered, takeSessionProofStorageNotice } from '../auth/sessionProof';
import { ThemeSwitcher } from './ThemeSwitcher';
import { SkinSwitcher } from './SkinSwitcher';
import { LanguageSwitcher } from './LanguageSwitcher';

// "Forgot password?" is fetched when it is opened; its copy is screen copy
// (accountAccess), so the boot path carries only the link's label.
// "Parolamı unuttum" açıldığında getirilir; açılış yolunda yalnız etiketi var.
const ForgotPassword = lazy(() => import('./ForgotPassword').then((module) => ({ default: module.ForgotPassword })));

// Why the panel did not check a sign-in and when to try again, fetched when it happens.
const SigninPaused = lazy(() => import('./SigninPaused').then((module) => ({ default: module.SigninPaused })));

// The demo accounts (a server started with --demo only) in their own chunk,
// fetched only when there is one to show (alpha.134: off the boot path).
const LoginDemoAccounts = lazy(() => import('./LoginDemoAccounts').then((module) => ({ default: module.LoginDemoAccounts })));

// The front door. Theme- and language-aware, it uses the shared i18n and
// theme systems so it looks like the rest of the panel from the first
// screen the user ever sees.
//
// Ön kapı. Tema- ve dil-farkında; paylaşılan i18n ve tema sistemlerini
// kullanır; böylece kullanıcının gördüğü ilk ekrandan itibaren panelin geri
// kalanı gibi görünür.
//
// sessionEnded: the server confirmed that the session of a page in use is over.
// The form says so before asking for the password again; the address is kept, so
// signing in opens the same page, without what had been typed on it.
// sessionEnded: sunucu, kullanılan sayfanın oturumunun bittiğini doğruladı. Form
// parolayı yeniden istemeden önce bunu söyler; adres korunur, yazılanlar korunmaz.
//
// The reason the Panel gave (auth/signinRefusal.ts: duplicated sign-in cookies, a
// sign-in from before the update, a sign-in the browser did not keep) takes the
// same notice's place, with what to do.
export function Login({ onSuccess, sessionEnded = false }: { onSuccess: (user: CurrentUser) => void; sessionEnded?: boolean }) {
    const { t, screensReady } = useI18n();
    const guidance = useAccessGuidance();
    // While the sign-in proof does not get through between this browser and the panel, that is the reason, on every
    // render of every load (auth/sessionProof.ts): no sign-in can work from here until something in front of the
    // panel lets it through.
    const given = useSyncExternalStore(subscribeSigninRefusal, signinRefusal);
    const refusal = sessionProofNotDelivered() ?? given;
    // Said once per page load: this browser does not let the page keep its sign-in proof (auth/sessionProof.ts).
    const [proofInMemory] = useState(takeSessionProofStorageNotice);
    const [username, setUsername] = useState('');
    const [password, setPassword] = useState('');
    const [showPassword, setShowPassword] = useState(false);
    const [error, setError] = useState('');
    const [pause, setPause] = useState<SigninPause | null>(null);
    const [submitting, setSubmitting] = useState(false);
    const [pendingToken, setPendingToken] = useState('');
    const [totpCode, setTotpCode] = useState('');
    // alpha.114: a single-use recovery code in place of the authenticator code.
    const [useRecovery, setUseRecovery] = useState(false);
    const [recoveryCode, setRecoveryCode] = useState('');
    const [demo, setDemo] = useState<DemoAccount[]>([]);
    const [forgot, setForgot] = useState(false);

    // Demo accounts only come back when the server runs with --demo, so this
    // panel simply never appears in production.
    // Demo hesapları yalnızca sunucu --demo ile çalışırken döner; bu yüzden
    // bu panel üretimde asla görünmez.
    useEffect(() => {
        api.demoAccounts().then(setDemo).catch(() => {});
    }, []);

    const fillDemo = (acc: DemoAccount) => {
        setUsername(acc.username);
        setPassword(acc.password);
        setError('');
        setPause(null);
    };

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        setError('');
        setPause(null);
        setSubmitting(true);
        try {
            const res = await api.login(username, password);
            if ('totp_required' in res) {
                setPendingToken(res.pending_token);
                setSubmitting(false);
                return;
            }
            onSuccess(res);
        } catch (err) {
            const code = (err as Error).message;
            setPause((err as Partial<SigninPausedError>).pause ?? null);
            setError(
                code === 'invalid_credentials'
                    ? t('login.invalid')
                    : code === 'too_many'
                      ? t('login.tooMany')
                      : t('login.failed'),
            );
            setSubmitting(false);
        }
    };

    const handleTotp = async (e: React.FormEvent) => {
        e.preventDefault();
        setError('');
        setPause(null);
        setSubmitting(true);
        try {
            const user = await api.loginTOTP(pendingToken, useRecovery ? recoveryCode.trim() : totpCode.trim(), useRecovery);
            onSuccess(user);
        } catch (err) {
            const code = (err as Error).message;
            setPause((err as Partial<SigninPausedError>).pause ?? null);
            setError(code === 'invalid_code' ? t('login.invalidCode') : code === 'too_many' ? t('login.tooMany') : t('login.failed'));
            setSubmitting(false);
        }
    };

    const openForgot = () => {
        setError('');
        setPause(null);
        setPendingToken('');
        setForgot(true);
    };

    const errorLine = error && (
        <p className="rounded-lg border border-danger/30 bg-danger/10 px-3 py-2 text-sm text-danger">
            {error}
        </p>
    );
    const problem = pause && screensReady ? (
        <Suspense fallback={errorLine}>
            <SigninPaused pause={pause} onReset={openForgot} onBack={pendingToken ? () => {
                setError('');
                setPause(null);
                setPendingToken('');
            } : undefined} />
        </Suspense>
    ) : errorLine;

    return (
        <div className={`relative flex min-h-screen items-center justify-center bg-bg px-4 text-fg ${pause ? 'py-16' : ''}`}>
            <div className="absolute right-4 top-4 flex items-center gap-2">
                <LanguageSwitcher />
                <SkinSwitcher />
                        <ThemeSwitcher />
            </div>

            <div className="w-full max-w-sm">
                <div className="mb-8 flex flex-col items-center text-center">
                    <div className="mb-4 flex h-14 w-14 items-center justify-center rounded-2xl bg-primary text-primary-fg shadow-lg">
                        <BrandMark className="h-7 w-7" />
                    </div>
                    <h1 className="text-2xl font-bold tracking-tight">{t('app.name')}</h1>
                    <p className="mt-1 text-sm text-fg-muted">{t('login.subtitle')}</p>
                </div>

                {(sessionEnded || refusal) && guidance && screensReady && <guidance.SessionEndedNotice reason={refusal} />}
                {proofInMemory && guidance && screensReady && <guidance.SigninProofStorageNotice />}
                <PanelAddressHint />
                {pendingToken ? (
                    <form
                        onSubmit={handleTotp}
                        className="space-y-4 rounded-2xl border border-border bg-surface p-6"
                    >
                        <div>
                            {useRecovery ? (
                                <>
                                    <label htmlFor="recovery" className="mb-1.5 block text-sm font-medium text-fg-muted">
                                        {t('login.recoveryLabel')}
                                    </label>
                                    <input
                                        id="recovery"
                                        type="text"
                                        autoFocus
                                        autoComplete="off"
                                        spellCheck={false}
                                        value={recoveryCode}
                                        onChange={(e) => setRecoveryCode(e.target.value.toUpperCase().replace(/[^A-Z0-9-]/g, '').slice(0, 19))}
                                        placeholder="XXXX-XXXX-XXXX-XXXX"
                                        className="field-lg rounded-lg border border-border bg-surface-2 px-3 py-2 text-center font-mono text-lg tracking-widest outline-none focus:border-primary"
                                        required
                                    />
                                    <p className="mt-1.5 text-xs text-fg-subtle">{t('login.recoveryHint')}</p>
                                </>
                            ) : (
                                <>
                                    <label htmlFor="totp" className="mb-1.5 block text-sm font-medium text-fg-muted">
                                        {t('login.totpLabel')}
                                    </label>
                                    <input
                                        id="totp"
                                        type="text"
                                        autoFocus
                                        inputMode="numeric"
                                        autoComplete="one-time-code"
                                        value={totpCode}
                                        onChange={(e) => setTotpCode(e.target.value.replace(/\D/g, '').slice(0, 6))}
                                        placeholder="000000"
                                        className="field-sm rounded-lg border border-border bg-surface-2 px-3 py-2 text-center font-mono text-lg tracking-[0.4em] outline-none focus:border-primary"
                                        required
                                    />
                                    <p className="mt-1.5 text-xs text-fg-subtle">{t('login.totpHint')}</p>
                                </>
                            )}
                            <button
                                type="button"
                                onClick={() => {
                                    setUseRecovery((current) => !current);
                                    setError('');
                                    setPause(null);
                                }}
                                className="mt-2 text-xs text-primary hover:underline"
                            >
                                {useRecovery ? t('login.useAuthenticator') : t('login.useRecovery')}
                            </button>
                        </div>

                        {problem}

                        <button
                            type="submit"
                            disabled={submitting || (useRecovery ? recoveryCode.replace(/-/g, '').length < 16 : totpCode.length < 6)}
                            className="w-full rounded-lg bg-primary px-3 py-2.5 font-medium text-primary-fg transition-colors hover:bg-primary-hover disabled:cursor-not-allowed disabled:opacity-60"
                        >
                            {submitting ? t('login.signingIn') : t('login.verify')}
                        </button>
                    </form>
                ) : forgot ? (
                    <Suspense fallback={null}>
                        <ForgotPassword onBack={() => setForgot(false)} />
                    </Suspense>
                ) : (
                <form
                    onSubmit={handleSubmit}
                    className="space-y-4 rounded-2xl border border-border bg-surface p-6"
                >
                    <div>
                        <label htmlFor="username" className="mb-1.5 block text-sm font-medium text-fg-muted">
                            {t('login.username')}
                        </label>
                        <input
                            id="username"
                            type="text"
                            autoFocus
                            autoComplete="username"
                            value={username}
                            onChange={(e) => setUsername(e.target.value)}
                            className="field-lg rounded-lg border border-border bg-surface-2 px-3 py-2 outline-none focus:border-primary"
                            required
                        />
                    </div>

                    <div>
                        <label htmlFor="password" className="mb-1.5 block text-sm font-medium text-fg-muted">
                            {t('login.password')}
                        </label>
                        <div className="relative">
                            <input
                                id="password"
                                type={showPassword ? 'text' : 'password'}
                                autoComplete="current-password"
                                value={password}
                                onChange={(e) => setPassword(e.target.value)}
                                className="field-lg rounded-lg border border-border bg-surface-2 px-3 py-2 pr-10 outline-none focus:border-primary"
                                required
                            />
                            {/* tabIndex -1: the eye must not steal Tab order
                                between password and submit.
                                tabIndex -1: göz, parola ile gönder arasındaki
                                Tab sırasını çalmamalı. */}
                            <button
                                type="button"
                                tabIndex={-1}
                                onClick={() => setShowPassword((v) => !v)}
                                aria-label={t(showPassword ? 'login.hidePassword' : 'login.showPassword')}
                                title={t(showPassword ? 'login.hidePassword' : 'login.showPassword')}
                                className="absolute inset-y-0 right-0 flex w-10 items-center justify-center text-fg-subtle transition-colors hover:text-fg"
                            >
                                {showPassword ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
                            </button>
                        </div>
                    </div>

                    {problem}

                    <button
                        type="submit"
                        disabled={submitting}
                        className="w-full rounded-lg bg-primary px-3 py-2.5 font-medium text-primary-fg transition-colors hover:bg-primary-hover disabled:cursor-not-allowed disabled:opacity-60"
                    >
                        {submitting ? t('login.signingIn') : t('login.signIn')}
                    </button>
                    <button
                        type="button"
                        onClick={openForgot}
                        className="block w-full text-center text-sm font-medium text-primary hover:underline"
                        data-forgot-open=""
                    >
                        {t('login.forgot')}
                    </button>
                </form>
                )}

                {demo.length > 0 && screensReady && (
                    <Suspense fallback={null}><LoginDemoAccounts accounts={demo} t={t} onPick={fillDemo} /></Suspense>
                )}
            </div>
        </div>
    );
}
