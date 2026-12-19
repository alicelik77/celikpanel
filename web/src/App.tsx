import { BrowserRouter, useLocation } from './router';
import {
  Component,
  lazy,
  Suspense,
  useCallback,
  useState,
  useEffect,
  useLayoutEffect,
  useRef,
  type ReactNode,
} from 'react';
import { Login } from './components/Login';
import { LicenseOnboarding } from './components/LicenseOnboarding';
import { usePanelSession } from './auth/usePanelSession';
import { refusalOf, setSigninRefusal } from './auth/signinRefusal';
import { useUpdateRestartStarting } from './lib/useUpdateRestartStarting';
import { RecoveryAccess } from './components/RecoveryAccess';
import { AccessHold } from './components/AccessHold';
import { AuthProvider } from './auth/AuthContext';
import type { CurrentUser } from './lib/api';
import { useI18n } from './i18n';
import { CouldNotCheck } from './components/ui';
import { lazyNamed, PageLoading } from './lazyNamed';
import { sendIdentified } from './lib/requestIdentity';
import { OWN_IDENTITY_CHANGED_EVENT } from './lib/ownIdentity';
import {
  publishSystemUpdateAuthentication,
  shouldApplyUnauthorizedResponse,
} from './lib/systemUpdateAuthSignal';

const SystemUpdateOperationProvider = lazyNamed(() => import('./components/SystemUpdateOperation'), 'SystemUpdateOperationProvider');
const AccountLinkPage = lazyNamed(() => import('./components/AccountLinkPage'), 'AccountLinkPage');
// The plain screen of an account whose services are suspended. Its copy is screen
// copy, so it is fetched with the screen and not with the boot payload.
// Hizmetleri askıya alınmış hesabın düz ekranı; metni ekran metnidir.
const SuspendedScreen = lazyNamed(() => import('./components/SuspendedScreen'), 'SuspendedScreen');

// The signed-in part (src/SignedIn.tsx, 19 December 2026): the component
// operation provider, the first-run redirect, the signed-in frame and the
// routes. It is fetched when a verified session's pages are drawn - the moment
// the first-run redirect was fetched before, and with it in parallel - and the
// start-up indicator stays until it is here, so nothing of the signed-in pages
// can be used before it. A load that failed (the entry point has already
// reloaded once, src/main.tsx) says so in this place with Retry; the update
// tracker above it keeps running. A lazy component keeps its failed load, so
// Retry makes a new one. Anything else the signed-in pages throw goes on to the
// recovery page, as before.
// Oturum açılmış bölüm; doğrulanmış oturumun sayfaları çizilirken getirilir,
// gelene dek açılış göstergesi kalır. Yüklenemezse bu yerde Tekrar dene ile
// söylenir; güncelleme izleyicisi çalışmayı sürdürür.
class SignedInLoadError extends Error {}
// The import stands alone so that the build's preload wrapper ends before the
// check below: chained onto import() directly, the check ran inside the wrapper,
// and a load the entry point answers with its one reload became a module with
// nothing in it instead of this error (found in the real browser check).
// İçe aktarma tek başına durur; denetim, derlemenin ön yükleme sarmalayıcısından
// sonra çalışır.
const importSignedIn = () => import('./SignedIn');
const loadSignedIn = () => lazy(() => importSignedIn().then(
  (module) => {
    if (!module?.SignedInPart) throw new SignedInLoadError('the signed-in part did not load');
    return { default: module.SignedInPart };
  },
  () => { throw new SignedInLoadError('the signed-in part did not load'); },
));
let signedInPart = loadSignedIn();

class SignedInBoundary extends Component<{ failed: (retry: () => void) => ReactNode; children: ReactNode }, { caught: boolean; error: unknown }> {
  state = { caught: false, error: null as unknown };
  static getDerivedStateFromError(error: unknown) { return { caught: true, error }; }
  render() {
    if (!this.state.caught) return this.props.children;
    if (!(this.state.error instanceof SignedInLoadError)) throw this.state.error;
    return this.props.failed(() => this.setState({ caught: false, error: null }));
  }
}

function SignedInSlot() {
  const { t } = useI18n();
  const [SignedInPart, setSignedInPart] = useState(() => signedInPart);
  return (
    <SignedInBoundary failed={(retry) => (
      <div className="mx-auto flex min-h-64 max-w-lg items-center justify-center p-8" data-signed-in-load-failed="">
        <CouldNotCheck text={t('app.pageLoadFailed')} onRetry={() => { signedInPart = loadSignedIn(); setSignedInPart(() => signedInPart); retry(); }} />
      </div>
    )}>
      <Suspense fallback={<PageLoading />}>
        <SignedInPart />
      </Suspense>
    </SignedInBoundary>
  );
}

// AuthGate is the front door: it resolves the current session before any
// page renders, shows the login screen when there is none, and drops back
// to login if a session expires mid-use (any API 401).
//
// AuthGate ön kapıdır: herhangi bir sayfa render edilmeden önce mevcut
// oturumu çözer, oturum yoksa giriş ekranını gösterir ve kullanım
// sırasında oturum düşerse (herhangi bir API 401) girişe geri döner.
//
// A page that is already mounted is replaced only by a KNOWN negative: a
// confirmed 401, or a sign-out. A session or readiness answer that is merely
// unknown (PANEL_STARTING, AUTH_STATUS_UNAVAILABLE, a failed read) keeps the
// pages mounted and unreachable behind AccessHold until the server answers. The
// full recovery page is for a load on which the application cannot start at all.
//
// Açık bir sayfayı yalnızca BİLİNEN olumsuz sonuç değiştirir: doğrulanmış 401 ya
// da çıkış. Yalnızca bilinmeyen oturum ya da hazır olma yanıtı sayfaları bağlı ve
// erişilmez tutar; tam kurtarma sayfası uygulamanın hiç başlayamadığı yükleme içindir.
function AuthGate() {
  const { user, state, checking, unanswered, afterAnswer, failure, generation: authGenerationRef, retry, rereadIdentity, transitionAuthentication, markUnavailable, signinUnconfirmed } = usePanelSession();
  // When the last suspension answer made the gate read who the person is again.
  const suspensionRead = useRef(0);
  const [observationRecovery, setObservationRecovery] = useState(false);
  const endSession = useCallback(() => transitionAuthentication(null), [transitionAuthentication]);
  // While the followed update restarts the Panel, "still starting" is that
  // restart, not a reason to hold the pages (lib/useUpdateRestartStarting.ts).
  // Güncellemenin kendi yeniden başlaması sürerken "hâlâ başlıyor" sayfaları tutmaz.
  const updateRestartStarting = useUpdateRestartStarting(state === 'ready', markUnavailable);
  // The identity whose pages are mounted, whether the owner signed out, and
  // whether the session ended under a mounted page. Derived while rendering so
  // that the pages and their hold never disagree for a frame.
  const mounted = useRef<CurrentUser | null>(null);
  const signingOut = useRef(false);
  const sessionEnded = useRef(false);
  if (state === 'ready' && user) {
    mounted.current = user;
    sessionEnded.current = false;
  } else if (state === 'unauthenticated') {
    if (mounted.current) sessionEnded.current = !signingOut.current;
    mounted.current = null;
    signingOut.current = false;
  } else if (user && mounted.current && user.username !== mounted.current.username) {
    mounted.current = null;
  }
  const signOut = useCallback(() => {
    signingOut.current = true;
    transitionAuthentication(null);
  }, [transitionAuthentication]);
  useLayoutEffect(() => {
    // Pause the optional tracker while the independent status surface owns access.
    // This preserves the exact saved operation; it does not end the session.
    publishSystemUpdateAuthentication(state === 'ready' && !observationRecovery && user?.effective_role === 'admin');
  }, [state, user, observationRecovery]);
  useEffect(() => () => publishSystemUpdateAuthentication(false), []);
  // The person changed their own user name (My account): who is signed in is
  // read again, so the header and every page show the new name without a
  // reload. A read, never a repeat of the change.
  // Kişi kendi kullanıcı adını değiştirdi: kimlik yeniden okunur, sayfa yenilenmez.
  useEffect(() => {
    window.addEventListener(OWN_IDENTITY_CHANGED_EVENT, rereadIdentity);
    return () => window.removeEventListener(OWN_IDENTITY_CHANGED_EVENT, rereadIdentity);
  }, [rereadIdentity]);

  // Watch every API response; a 401 means the session is gone, so return
  // to the login screen instead of showing broken pages.
  // Her API yanıtını izle; bir 401 oturumun gittiği anlamına gelir, bozuk
  // sayfalar göstermek yerine giriş ekranına dön.
  useEffect(() => {
    const originalFetch = window.fetch;
    window.fetch = async (...args) => {
      const requestGeneration = authGenerationRef.current;
      // One identity per user action on every state-changing call (D-029).
      // Durum değiştiren her çağrıda kullanıcı eylemi başına tek kimlik.
      const res = await sendIdentified(originalFetch, args[0], args[1]);
      const url = typeof args[0] === 'string' ? args[0] : (args[0] as Request).url;
      if (res.status === 401
        && url.includes('/api/')
        && !url.includes('/auth/login')
        && shouldApplyUnauthorizedResponse(requestGeneration, authGenerationRef.current)) {
        // The sign-in page shows the reason the 401 names, or that the browser did
        // not keep a sign-in it had just been given (auth/signinRefusal.ts),
        // unless something else has happened since.
        const notKept = signinUnconfirmed(requestGeneration);
        transitionAuthentication(null);
        const ended = authGenerationRef.current;
        void refusalOf(res).then(reason => {
          const shown = reason ?? (notKept ? 'notKept' : null);
          if (shown && authGenerationRef.current === ended) setSigninRefusal(shown);
        });
      }
      if ((res.status === 403 || res.status === 503) && url.includes('/api/')
        && shouldApplyUnauthorizedResponse(requestGeneration, authGenerationRef.current)) {
        void res.clone().json().then(problem => {
          if (!shouldApplyUnauthorizedResponse(requestGeneration, authGenerationRef.current)) return;
          // The access route is what that event makes the gate read. Its own
          // refusal is the gate's answer already and must not ask for another read.
          if (['license_required', 'LICENSE_VERIFICATION_UNAVAILABLE', 'LICENSE_STATUS_UNAVAILABLE'].includes(problem.code)
            && !url.includes('/api/v1/license/access')) {
            window.dispatchEvent(new Event('celikpanel:license-locked'));
          }
          // Every call of a suspended account is refused with this code. The gate reads
          // who the person is again (a read, never a repeat of the refused call), and the
          // answer draws the suspended screen. At most once in five seconds.
          // Askıdaki hesabın her çağrısı bu kodla reddedilir; kapı kimliği yeniden okur.
          if (problem.code === 'SUBSCRIPTION_SUSPENDED' && !url.includes('/api/v1/auth/')
            && !mounted.current?.suspended && Date.now() - suspensionRead.current > 5000) {
            suspensionRead.current = Date.now();
            void retry();
          }
          if (problem.code === 'AUTH_STATUS_UNAVAILABLE') markUnavailable(true);
          if ((problem.code === 'panel_starting' || problem.code === 'PANEL_STARTING') && !updateRestartStarting()) markUnavailable();
        }).catch(() => {});
      }
      return res;
    };
    return () => { window.fetch = originalFetch; };
  }, [transitionAuthentication, markUnavailable, authGenerationRef, updateRestartStarting, retry, signinUnconfirmed]);

  // The router keeps the address while the sign-in form is shown, so signing in
  // again opens the same route. What was typed on that page is not kept.
  if (state === 'unauthenticated') return <Login onSuccess={transitionAuthentication} sessionEnded={sessionEnded.current} />;
  const known = state === 'auth_unavailable' ? null : user;
  // Never depends on two state updates landing in one render: without a verified
  // identity in hand, the pages that are mounted stay the ones that are shown.
  const shown = state === 'ready' && user ? user : mounted.current;
  // First read still in flight: nothing has failed yet, so nothing is reported as
  // failed, and RecoveryAccess draws only the page background before the quiet time.
  const cause = state === 'checking' ? 'checking' : state === 'auth_unavailable' || !user ? 'auth' : state === 'starting' ? 'starting' : 'availability';
  // A read that has not answered, also after its own time limit, is still the wait (ninth native record, cell 2),
  // also when an earlier read had answered (then the earlier failure is only "last known"): only an answer is drawn
  // as a failure, and then with what was read.
  if (!shown) return <RecoveryAccess user={known} cause={unanswered ? 'checking' : cause} checking={checking} failure={failure}
    afterAnswer={afterAnswer} onRetry={() => void retry()} onUnauthorized={endSession} />;

  return (
    <AccessHold active={state !== 'ready'} cause={cause === 'checking' ? 'availability' : cause} checking={checking}
      user={known} onRetry={() => void retry()} onUnauthorized={endSession}>
    {shown.suspended ? (
      <Suspense fallback={<PageLoading />}>
        <SuspendedScreen username={shown.username} suspended={shown.suspended} onSignedOut={signOut} />
      </Suspense>
    ) : (
    // Drawn afresh only for another account ("Log in as" starts and ends with a full reload), never for the same
    // account's new user name: that is shown in place and nothing typed is lost. An older answer: the name.
    // Sayfalar yalnız başka bir hesap için baştan çizilir; aynı hesabın yeni adı yerinde gösterilir.
    <AuthProvider key={shown.account_id ?? shown.username} user={shown} onLogout={signOut}>
        <LicenseOnboarding onRecoveryChange={setObservationRecovery} suspended={state !== 'ready'}>
        <SignedInSlot />
        </LicenseOnboarding>
    </AuthProvider>
    )}
    </AccessHold>
  );
}

// loading: the interface is still being fetched. That is a wait, not a failure,
// so nothing is drawn before the quiet time, and after it the page says what is
// awaited (a read, or with session and readiness confirmed, the interface)
// until a read or the fetch has actually failed (seventh native record, cell 5).
function StandaloneRecovery({ loading = false }: { loading?: boolean }) {
  const { user, state, checking, unanswered, afterAnswer, failure, retry, transitionAuthentication } = usePanelSession();
  const endSession = useCallback(() => transitionAuthentication(null), [transitionAuthentication]);
  if (state === 'unauthenticated') return <Login onSuccess={transitionAuthentication} />;
  const cause = unanswered || state === 'checking' ? 'checking' : state === 'auth_unavailable' ? 'auth' : !user ? 'auth'
    : !loading ? 'bundle' : state === 'starting' ? 'starting' : state === 'availability_unavailable' ? 'availability' : 'loading';
  return <RecoveryAccess user={state === 'auth_unavailable' ? null : user} cause={cause} checking={checking} failure={failure}
    afterAnswer={afterAnswer} onRetry={() => void retry()} onUnauthorized={endSession} />;
}

// A reset, invitation or confirmation link (v0.1.0-alpha.114) opens its page
// without a session: it is drawn instead of the session gate, so no session is
// read and no sign-in form is shown over it.
// Hesap bağlantısı sayfası oturum gerektirmez; oturum kapısının yerine çizilir.
function AccountLinkSwitch({ children }: { children: ReactNode }) {
  const location = useLocation();
  if (location.pathname.startsWith('/account-link/')) {
    return <Suspense fallback={<PageLoading />}><AccountLinkPage /></Suspense>;
  }
  return <>{children}</>;
}

class RecoveryBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
  state = { failed: false };
  static getDerivedStateFromError() { return { failed: true }; }
  render() { return this.state.failed ? <StandaloneRecovery /> : this.props.children; }
}

function App() {
  return (
    <RecoveryBoundary>
      <Suspense fallback={<StandaloneRecovery loading />}>
        <SystemUpdateOperationProvider>
          <BrowserRouter>
            <AccountLinkSwitch><AuthGate /></AccountLinkSwitch>
          </BrowserRouter>
        </SystemUpdateOperationProvider>
      </Suspense>
    </RecoveryBoundary>
  );
}

export default App;
