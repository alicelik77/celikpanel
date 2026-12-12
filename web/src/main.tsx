// First: wraps window.fetch at module load, before any read of the page, so
// every /api/ request carries the sign-in proof (auth/sessionProof.ts).
import './auth/sessionProof'
import { prepareRecoveryShell } from './lib/recoveryShell'
import ReactDOM from 'react-dom/client'
import App from './App.tsx'
import { RootErrorBoundary } from './components/RootErrorBoundary'
import { ToastContainer } from './components/Toast'
import { ConfirmHost } from './components/ConfirmHost'
import { UPDATE_RELOAD_EVENT, UpdateReloadNotice } from './components/UpdateReloadNotice'
import { reloadWhenPanelAnswers } from './lib/panelAnswer'
import { ThemeProvider } from './theme/ThemeProvider'
import { I18nProvider } from './i18n'
import './index.css'

// A tab kept open during a deployment can still reference an old hashed
// route chunk. Refresh once to fetch the new HTML; if that same refresh also
// fails, let the route error boundary show a visible recovery action instead
// of entering a reload loop.
if (import.meta.env.PROD) void prepareRecoveryShell()

const CHUNK_RELOAD_KEY = 'celikpanel.chunk-reload-at'
const CHUNK_RELOAD_WINDOW_MS = 30_000

window.addEventListener('vite:preloadError', (event) => {
  try {
    const lastReload = Number(window.sessionStorage.getItem(CHUNK_RELOAD_KEY) ?? '0')
    const now = Date.now()
    if (!Number.isFinite(lastReload) || now - lastReload > CHUNK_RELOAD_WINDOW_MS) {
      window.sessionStorage.setItem(CHUNK_RELOAD_KEY, String(now))
      event.preventDefault()
      // A mounted interface says why before it reloads (UpdateReloadNotice
      // cancels this event and reloads after its line has been shown). With
      // nothing drawn yet there is nothing typed to lose: reload as soon as
      // the panel answers. A part can fail because the panel is restarting for
      // an update; reloading then would only meet the recovery page (alpha.166).
      if (window.dispatchEvent(new Event(UPDATE_RELOAD_EVENT, { cancelable: true }))) reloadWhenPanelAnswers()
    }
  } catch {
    // Storage can be unavailable in hardened browser modes. In that case the
    // rejected lazy import continues to the route error boundary.
  }
})

ReactDOM.createRoot(document.getElementById('root')!).render(
  <RootErrorBoundary>
    <ThemeProvider>
      <I18nProvider>
        <ConfirmHost />
        <ToastContainer />
        <UpdateReloadNotice />
        <App />
      </I18nProvider>
    </ThemeProvider>
  </RootErrorBoundary>
)
