import { Routes, Route, Navigate, useNavigate, useParams, useLocation } from './router';
import { Component, Suspense, useEffect, useState, type ErrorInfo, type ReactNode } from 'react';
import { useAuth } from './auth/AuthContext';
import { navItems, canAccessPath, componentsAddress, settingsRedirect, type NavAccessContext } from './nav';
import { Layout } from './components/Layout';
import { ComponentOperationProvider, useOperationNoteOpener } from './components/ComponentOperation';
import { ServerSetupGate } from './components/ServerSetupGate';
import { useI18n } from './i18n';
import { keepAccountLanguage } from './lib/accountLanguage';
import { lazyNamed, PageLoading } from './lazyNamed';

// The signed-in part (19 December 2026): what every signed-in page is drawn
// under - the component operation provider (an install or removal that is
// followed, with its locked window and steps), the first-run redirect
// (ServerSetupGate), the signed-in frame (Layout: the navigation rail and the
// profile menu) and the routes. Until then App.tsx imported the provider and
// the frame statically, so the browser fetched them before the sign-in screen
// could be drawn, on a boot path at its ceiling (111.99 of 112 KiB gzip).
// App.tsx fetches this module when a verified session's pages are drawn, at
// the moment it fetched the first-run redirect before (and the redirect with
// it, in parallel); until it is here the start-up indicator is shown, and no
// page can be used. Every route below is fetched from this module, so it is
// always loaded first (web/scripts/check-bundle-budget.mjs proves it from the
// build's manifest). Its copy stays in the shell catalogue: the frame and the
// operation's window are drawn outside the screen-copy gate.
//
// Oturum açılmış bölüm: bileşen işlemi sağlayıcısı, ilk kurulum yönlendirmesi,
// oturum çerçevesi ve sayfalar. Doğrulanmış oturumun sayfaları çizilirken,
// ilk kurulum yönlendirmesinin önceden getirildiği anda getirilir; gelene dek
// açılış göstergesi görünür ve hiçbir sayfa kullanılamaz. Metni kabuktadır.

// alpha.117 (D-043): a customer's security notice; screen copy, so it loads
// beside the screens and shows only once their copy is here.
const SecurityNoticeBanner = lazyNamed(() => import('./components/SecurityNoticeBanner'), 'SecurityNoticeBanner');
const ServerSetup = lazyNamed(() => import('./components/ServerSetup'), 'ServerSetup');
const Dashboard = lazyNamed(() => import('./components/Dashboard'), 'Dashboard');
const Domains = lazyNamed(() => import('./components/Domains'), 'Domains');
const DomainDetailByName = lazyNamed(() => import('./components/DomainDetail'), 'DomainDetailByName');
const InfrastructureZonePage = lazyNamed(() => import('./components/InfrastructureZone'), 'InfrastructureZonePage');
const DatabasesPage = lazyNamed(() => import('./components/databases/DatabasesPage'), 'DatabasesPage');
const ServiceList = lazyNamed(() => import('./components/ServiceList'), 'ServiceList');
const MonitoringPage = lazyNamed(() => import('./components/MonitoringPage'), 'MonitoringPage');
const ConfigEditor = lazyNamed(() => import('./components/ConfigEditor'), 'ConfigEditor');
const Settings = lazyNamed(() => import('./components/Settings'), 'Settings');
const AccountPage = lazyNamed(() => import('./components/AccountPage'), 'AccountPage');
const SecurityPage = lazyNamed(() => import('./components/SecurityPage'), 'SecurityPage');
const MaintenancePage = lazyNamed(() => import('./components/MaintenancePage'), 'MaintenancePage');
const MailBackupsPage = lazyNamed(() => import('./components/MailBackupsPage'), 'MailBackupsPage');
const DNSPeersPage = lazyNamed(() => import('./components/DNSPeersPage'), 'DNSPeersPage');
const ServerSetupPage = lazyNamed(() => import('./components/ServerSetupPage'), 'ServerSetupPage');
const UsersPage = lazyNamed(() => import('./components/UsersPage'), 'UsersPage');
const ImportPage = lazyNamed(() => import('./components/ImportPage'), 'ImportPage');
const AuditLogPage = lazyNamed(() => import('./components/AuditLogPage'), 'AuditLogPage');
const AddonsPage = lazyNamed(() => import('./components/AddonsPage'), 'AddonsPage');
const VPNPage = lazyNamed(() => import('./components/VPNPage'), 'VPNPage');
// The user guide (alpha.119); its chapters are fetched by role and language.
const GuidePage = lazyNamed(() => import('./help/guide/GuidePage'), 'GuidePage');

// The page of one domain, addressed by its name. Looking the name up, and
// saying what came of it, belongs to the page's own bundle (DomainDetailByName):
// the person stays on this address whether the list could not be read or has
// no such name. Before 9 Oct 2026 both were a silent return to the list.
//
// Bir alan adının, adıyla adreslenen sayfası. Adın aranması ve sonucunun
// söylenmesi sayfanın kendi paketine aittir: liste okunamasa da, öyle bir ad
// olmasa da kişi bu adreste kalır. 9 Eki 2026'dan önce ikisi de listeye sessiz
// bir dönüştü.
function DomainDetailPage() {
  const { domainName } = useParams();
  const navigate = useNavigate();
  return (
    <PageWithLayout>
      <DomainDetailByName domainName={domainName ?? ''} onBack={() => navigate('/domains')} />
    </PageWithLayout>
  );
}

// The infrastructure DNS zone's page, addressed by the zone's name (2026-10-16).
// Altyapi DNS bolgesinin sayfasi, bolge adiyla adreslenir.
function InfrastructureZoneRoute() {
  const { zone } = useParams();
  return (
    <PageWithLayout>
      <InfrastructureZonePage zone={zone ?? ''} />
    </PageWithLayout>
  );
}

// One component's management page (/components/:serviceId) and the pages it
// chooses between are their own chunk since alpha.134: the boot path carried
// the chooser and a lazy loader for each of them.
// Bileşen yönetim sayfası ve seçtiği sayfalar alpha.134'ten beri ayrı parça.
const ServiceManagementPage = lazyNamed(() => import('./components/ServiceManagementRoute'), 'ServiceManagementPage');

// Services Page with config editor
function ServicesPage() {
  const [selectedConfigPath, setSelectedConfigPath] = useState<string | null>(null);
  const navigate = useNavigate();

  if (selectedConfigPath) {
    return <ConfigEditor path={selectedConfigPath} onBack={() => setSelectedConfigPath(null)} />;
  }

  return (
    <ServiceList
      onSelectConfig={setSelectedConfigPath}
      onManageService={(serviceId: string, versions: string[]) => {
        // WireGuard's real management — peers, client configs, QR codes —
        // lives on the VPN page; a generic detail page next to it would be a
        // second, poorer door to the same room (operator, 25 Jul).
        // WireGuard'ın gerçek yönetimi — istemciler, yapılandırmalar, QR —
        // VPN sayfasındadır; yanına genel bir detay sayfası koymak aynı odaya
        // ikinci ve daha kötü bir kapı olurdu (operatör, 25 Tem).
        if (serviceId === 'wireguard') {
          navigate('/vpn');
          return;
        }
        // Navigate with state to avoid refetch if possible
        navigate(`/components/${serviceId}`, { state: { versions } });
      }}
    />
  );
}

// Main Layout with navigation. The active nav id and navigation targets
// both come from the shared nav registry, and access is guarded by role.
// Aktif nav kimliği ve navigasyon hedefleri paylaşılan nav kaydından gelir
// ve erişim role göre korunur.
function MainLayout({ children, currentPath }: { children: React.ReactNode; currentPath: string }) {
  const navigate = useNavigate();
  const { role, user } = useAuth();
  const navAccess: NavAccessContext = {
    accountType: typeof user?.account_type === 'string' ? user.account_type : undefined,
    teamMembers: user?.features?.team_members === true,
    vpn: user?.features?.vpn === true,
    databases: user?.features?.databases !== false,
  };

  // Longest matching path wins so "/domains/x" resolves to the domains item.
  // En uzun eşleşen yol kazanır; böylece "/domains/x" domains öğesine çözülür.
  const activeId =
    [...navItems]
      .sort((a, b) => b.path.length - a.path.length)
      .find((item) => (item.path === '/' ? currentPath === '/' : currentPath.startsWith(item.path)))?.id ?? 'dashboard';

  const handlePageChange = (id: string) => {
    const target = navItems.find((item) => item.id === id);
    if (target) navigate(target.path);
  };

  // A role that cannot see this section is bounced home. The API would
  // reject the calls anyway; this keeps the UI honest.
  // Bu bölümü göremeyen bir rol eve geri gönderilir. API zaten çağrıları
  // reddederdi; bu, arayüzü dürüst tutar.
  if (!canAccessPath(role, currentPath, navAccess)) {
    return <Navigate to="/" replace />;
  }

  return (
    <Layout currentPage={activeId} onPageChange={handlePageChange}>
      {children}
    </Layout>
  );
}

// Page wrapper component that provides layout
function PageWithLayout({ children }: { children: ReactNode }) {
  const location = useLocation();
  const currentPath = location.pathname;
  return (
    <MainLayout currentPath={currentPath}>
      <RouteLoadBoundary key={currentPath}>
        <Suspense fallback={<PageLoading />}>
          <ScreenCopyGate>{children}</ScreenCopyGate>
        </Suspense>
      </RouteLoadBoundary>
    </MainLayout>
  );
}

// A page waits for its own copy the same way it waits for its own bundle.
// The shell's strings ship with the boot payload; every screen's strings are
// fetched beside the screen (register R-060), so a route must not paint until
// they are here — a key rendering as its own name is worse than a spinner that
// lasts as long as the bundle fetch beside it. The shell around this gate —
// the rail, the identity, the profile menu — is already drawn.
//
// Bir sayfa, kendi paketini beklediği gibi kendi metnini de bekler. Kabuğun
// metni açılış yüküyle gelir; her ekranın metni o ekranın yanında getirilir
// (defter R-060). Anahtarın kendi adıyla çizilmesi, yanındaki paket kadar süren
// bir bekleme göstergesinden kötüdür.
function ScreenCopyGate({ children }: { children: ReactNode }) {
  const { screensReady, screensFailed, t } = useI18n();
  if (screensFailed) return <PageLoadFailed message={t('app.pageLoadFailed')} reloadLabel={t('app.reload')} />;
  if (!screensReady) return <PageLoading />;
  return <><SecurityNoticeBanner />{children}</>;
}

function PageLoadFailed({ message, reloadLabel }: { message: string; reloadLabel: string }) {
  return (
    <div className="mx-auto flex min-h-64 max-w-lg flex-col items-center justify-center gap-4 rounded-xl border border-border bg-surface p-8 text-center">
      <p className="text-sm text-fg-muted">{message}</p>
      <button
        type="button"
        className="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-primary-fg hover:bg-primary-hover"
        onClick={() => window.location.reload()}
      >
        {reloadLabel}
      </button>
    </div>
  );
}

interface RouteLoadErrorBoundaryProps {
  children: ReactNode;
  message: string;
  reloadLabel: string;
}

interface RouteLoadErrorBoundaryState {
  failed: boolean;
}

class RouteLoadErrorBoundary extends Component<RouteLoadErrorBoundaryProps, RouteLoadErrorBoundaryState> {
  state: RouteLoadErrorBoundaryState = { failed: false };

  static getDerivedStateFromError(): RouteLoadErrorBoundaryState {
    return { failed: true };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('Page bundle failed to load', error, info);
  }

  render() {
    if (!this.state.failed) return this.props.children;

    return <PageLoadFailed message={this.props.message} reloadLabel={this.props.reloadLabel} />;
  }
}

function RouteLoadBoundary({ children }: { children: ReactNode }) {
  const { t } = useI18n();
  return (
    <RouteLoadErrorBoundary
      message={t('app.pageLoadFailed')}
      reloadLabel={t('app.reload')}
    >
      {children}
    </RouteLoadErrorBoundary>
  );
}

// /services and /services/<id> until alpha.120: a bookmark, an outside link or
// a guidance link from an earlier release arrives at /components with its
// path, query and hash; the old address is replaced, not kept in history.
// Eski /services adresleri yolu, sorgusu ve çapasıyla /components'e gider.
function MovedToComponents() {
  const { pathname, search, hash } = useLocation();
  return <Navigate to={componentsAddress(pathname, search, hash)} replace />;
}

// /settings, and every old address of a section that has its own page now
// (D-037). The address is replaced, so Back does not return to the old one.
// /settings ve artık kendi sayfası olan her bölümün eski adresi. Adres
// değiştirilir; Geri, eski adrese dönmez.
function SettingsRoute() {
  const location = useLocation();
  const { role } = useAuth();
  const target = settingsRedirect(location.search, role);
  if (target) return <Navigate to={target} replace />;
  return <PageWithLayout><Settings /></PageWithLayout>;
}

function AppRoutes() {
  // alpha.127: an install note's link (a PHP tool's own page) opens in place.
  useOperationNoteOpener(useNavigate());
  return (
    <Routes>
        <Route path="/setup" element={<ServerSetup />} />
        {/* Dashboard */}
        <Route path="/" element={<PageWithLayout><Dashboard /></PageWithLayout>} />

        {/* Domains */}
        <Route path="/domains" element={<PageWithLayout><Domains /></PageWithLayout>} />
        <Route path="/domains/:domainName" element={<DomainDetailPage />} />  {/* Layout handled inside DomainDetailPage */}
        <Route path="/domains/infrastructure/:zone" element={<InfrastructureZoneRoute />} />

        {/* Databases */}
        <Route path="/databases" element={<PageWithLayout><DatabasesPage /></PageWithLayout>} />

        {/* Components (alpha.120: the address follows the page's name; the
            old /services addresses lead here with their path and query). */}
        <Route path="/components" element={<PageWithLayout><ServicesPage /></PageWithLayout>} />
        <Route path="/components/:serviceId" element={<PageWithLayout><ServiceManagementPage /></PageWithLayout>} />
        <Route path="/services" element={<MovedToComponents />} />
        <Route path="/services/:serviceId" element={<MovedToComponents />} />
        <Route path="/server-setup" element={<PageWithLayout><ServerSetupPage /></PageWithLayout>} />
        <Route path="/dns-infrastructure" element={<PageWithLayout><DNSPeersPage /></PageWithLayout>} />
        <Route path="/monitoring" element={<PageWithLayout><MonitoringPage /></PageWithLayout>} />
        <Route path="/security" element={<PageWithLayout><SecurityPage /></PageWithLayout>} />
        <Route path="/maintenance" element={<PageWithLayout><MaintenancePage /></PageWithLayout>} />
        <Route path="/mail-backups" element={<PageWithLayout><MailBackupsPage /></PageWithLayout>} />

        {/* Users (admin + reseller) */}
        <Route path="/users" element={<PageWithLayout><UsersPage /></PageWithLayout>} />

        {/* Import (admin) */}
        <Route path="/import" element={<PageWithLayout><ImportPage /></PageWithLayout>} />
        <Route path="/audit" element={<PageWithLayout><AuditLogPage /></PageWithLayout>} />
        <Route path="/addons" element={<PageWithLayout><AddonsPage /></PageWithLayout>} />
        <Route path="/vpn" element={<PageWithLayout><VPNPage /></PageWithLayout>} />

        {/* Settings, and the signed-in person's own account (personal menu) */}
        <Route path="/settings" element={<SettingsRoute />} />
        <Route path="/account" element={<PageWithLayout><AccountPage /></PageWithLayout>} />
        <Route path="/help" element={<PageWithLayout><GuidePage /></PageWithLayout>} />
        <Route path="/help/:chapter" element={<PageWithLayout><GuidePage /></PageWithLayout>} />

        {/* Fallback */}
        <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}

// What App.tsx draws for a verified session, under the licence gate.
// Doğrulanmış oturum için App.tsx'in lisans kapısı altında çizdiği bölüm.
// The language the person reads the panel in follows them to the letters the
// server writes. Someone signed in as them ("Log in as") changes nothing.
// Kişinin dili, sunucunun ona yazdığı mektuplara da geçer.
function useKeptAccountLanguage() {
  const { user } = useAuth();
  const { locale } = useI18n();
  const own = user.impersonating !== true;
  useEffect(() => {
    if (own) void keepAccountLanguage(locale);
  }, [own, locale]);
}

export function SignedInPart() {
  useKeptAccountLanguage();
  return (
    <ComponentOperationProvider>
      <ServerSetupGate><AppRoutes /></ServerSetupGate>
    </ComponentOperationProvider>
  );
}
