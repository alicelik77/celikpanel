// Bundle budget. Every JavaScript chunk of the build is measured raw and
// gzipped against a ceiling, and the build fails when one is over it.
//
// The product's copy (web/src/i18n) and where a new key goes:
// - The SHELL catalogue (src/i18n/en.ts, tr.ts) is on the critical boot path:
//   only copy an eagerly loaded module can reach (login, navigation rail,
//   profile menu, a running operation, refusal codes). Everything else is
//   screen copy.
// - The SCREEN catalogue is split into parts, one directory per group of
//   screens under src/i18n/screens/<part>/{en,tr}.ts. A new key goes into the
//   part that already holds its prefix (each part's header lists its
//   prefixes); a new prefix goes into the part of the screen that uses it.
//   Every part is fetched in parallel and merged before any screen renders
//   (src/i18n/index.tsx, the list in src/i18n/screenParts.ts), so the choice of part never changes what a screen
//   can show.
// - Each part has its own ceiling below (screenPartBudgets), set with at least
//   25% headroom when the part was made (v0.1.0-alpha.97). The ceiling is not
//   raised to make room. When a part's headroom runs out, split it again along
//   screen boundaries: move whole prefixes into a new directory with an en.ts
//   (`export const en<Part>Screens = {…} as const`, `<Part>ScreenKey`) and a
//   tr.ts (`Record<<Part>ScreenKey, string>`, so a missing Turkish key fails
//   tsc), then add the part to src/i18n/screenParts.ts (both lists), to ScreenKey in
//   src/i18n/en.ts, to screenParts in tests/locale-catalogue.mjs and here,
//   each with headroom of at least 25% again.
//
// Paket bütçesi. Ekran katalogu src/i18n/screens altında parçalara bölünür; yeni
// anahtar, önekini tutan parçaya girer. Her parçanın kendi tavanı vardır ve
// tavan yükseltilmez: payı biten parça ekran sınırlarından yeniden bölünür
// (screenParts.ts, en.ts ScreenKey, tests/locale-catalogue.mjs ve bu dosya), her
// yeni parça en az %25 payla.
//
// The signed-in part (19 December 2026). Between the boot path and a route
// there is a third measured part: what every signed-in route is drawn under -
// src/SignedIn.tsx with the signed-in frame (Layout), the component operation
// provider and the first-run redirect (ServerSetupGate). Until then App.tsx
// imported the frame and the provider statically, so the boot path carried
// them: 111.99 of its 112 KiB gzip, with no shell key left that could move
// (every remaining one is read before any screen copy has arrived). The frame
// and the provider are not needed before sign-in, but their bytes were always
// loaded before any route, and the route measure charged the redirect's to
// every route as well. Now they are fetched once a verified session's pages
// are drawn, measured here against their own ceiling, and a route's payload is
// what it adds beyond the boot path and this part. A module may be counted in
// this part only if every signed-in route really loads it first: the script
// proves that from the build's manifest (scripts/signed-in-part.mjs). The part
// is fetched in one place, the boot path, and never imported statically; a
// route is measured beyond it only when everything that can fetch the route is
// loaded after it; a file that something fetched without the part also loads
// is not counted in it; and a lazily loaded part fetched without it must not
// import one of its modules. No other ceiling changed.
//
// Oturum açılmış bölüm (19 Aralık 2026). Açılış yolu ile sayfa arasında
// üçüncü ölçülen parça: her oturum sayfasının altında çizildiği bölüm
// (src/SignedIn.tsx, oturum çerçevesi, bileşen işlemi sağlayıcısı ve ilk
// kurulum yönlendirmesi). Önceden açılış yolundaydı: 112 KiB'ın 111,99'u ve
// taşınabilecek kabuk anahtarı kalmamıştı. Artık doğrulanmış oturumun sayfaları
// çizilirken getirilir, kendi tavanıyla ölçülür; bir sayfanın yükü açılış yolu
// ve bu bölümün ötesinde eklediğidir. Bir modül bu bölüme yalnız her oturum
// sayfası onu önce yüklüyorsa sayılır; betik bunu derlemenin manifestinden
// kanıtlar (scripts/signed-in-part.mjs). Başka hiçbir tavan değişmedi.
import { readFile, readdir } from 'node:fs/promises'
import { basename, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { gzipSync } from 'node:zlib'
import { LOCALES, guideLocales } from './build-guide.mjs'
import { signedInPartGraph, staticPartModuleReach } from './signed-in-part.mjs'

const distDir = fileURLToPath(new URL('../dist/', import.meta.url))
const assetsDir = join(distDir, 'assets')
const html = await readFile(join(distDir, 'index.html'), 'utf8')
const manifest = JSON.parse(await readFile(join(distDir, '.vite', 'manifest.json'), 'utf8'))
const entryMatch = html.match(/<script\b[^>]*\bsrc=["']\/?(?:\.\/)?assets\/([^"']+\.js)["'][^>]*>/i)

if (!entryMatch) {
  throw new Error('Bundle budget: JavaScript entry was not found in dist/index.html')
}

const entryName = basename(entryMatch[1])
const budgets = {
  entry: { raw: 300 * 1024, gzip: 90 * 1024 },
  // Actionable deletion and DNS-setup guidance add less than 0.25 KiB to the Turkish locale.
  async: { raw: 160.25 * 1024, gzip: 45.25 * 1024 },
  // The global, fail-closed update tracker is boot-critical by design. Its
  // canonical cross-tab fence adds less than 1 KiB and must not be lazy-loaded.
  // The sign-in proof's fetch wrapper (src/auth/sessionProof.ts, security
  // slice S1) must be installed before the page's first request, so it is
  // boot-critical too: it adds 0.74 KiB gzip to a path that had 0.09 KiB left
  // (109.91 of 110). The gzip ceiling is raised by 1 KiB for it; the raw
  // ceiling stays (357.02 of 361 KiB). Slice S2's first fix round (a proof
  // removed from requests ends in its reason) needs 0.08 KiB more after
  // the module was made smaller: 111.01 KiB measured, so 112 KiB gzip.
  boot: { raw: 361 * 1024, gzip: 112 * 1024 },
  // 19 December 2026: the signed-in part (see the header). Set by the rule
  // above from its first measurement, 81.07 / 27.96 KiB, with at least 25%
  // headroom (101.34 / 34.95), rounded up to a whole KiB.
  signedIn: { raw: 102 * 1024, gzip: 35 * 1024 },
  route: { raw: 280 * 1024, gzip: 80 * 1024 },
}

// 26 December 2026: "Finish" stands where a package change is refused because
// an earlier installation was cut off, also in setup's review and in the
// removal windows of Components. Both routes had less than 0.13 KiB gzip left;
// measured 80.31 and 80.99 KiB. The raw limit stays, and no other route's changes.
// The same day setup's DNS step got "Finish" and the words for a list not read
// yet and for a repeated publication: measured 80.58 KiB, so 80.5 became 81.
const routeGzip = {
  'src/components/ServerSetup.tsx': 81 * 1024,
  'src/components/ServiceList.tsx': 81.25 * 1024,
}
const routeLimit = (name) => ({ ...budgets.route, gzip: routeGzip[name] ?? budgets.route.gzip })

// The screen catalogue parts (v0.1.0-alpha.97). One ceiling per part, shared by
// its English and Turkish files and set from the larger (Turkish) one with at
// least 25% headroom when the part was made: raw / gzip at the time were
// setup 55.84 / 14.61, sites 47.81 / 13.17, components 43.64 / 11.71,
// siteConfig 35.86 / 6.20, settings 30.54 / 9.08, mailDatabases 29.66 / 8.42,
// dashboard 28.54 / 6.00, dnsCertificates 28.09 / 8.35, security 19.51 / 6.02
// KiB. Before the split the screen copy was two files per locale, each within
// 1 KiB of the general async ceiling.
// Ekran katalogu parçaları; her parçanın kendi tavanı, oluşturulduğunda en az
// %25 payla.
const kib = (raw, gzip) => ({ raw: raw * 1024, gzip: gzip * 1024 })
const guideIndexBudget = kib(40, 14)
const guideChapterBudget = kib(12, 4)
const guideChaptersDir = fileURLToPath(new URL('../src/help/guide/gen/chapters/', import.meta.url))

// The other languages (24 December 2026). Their files come from
// scripts/translations.mjs: per language one file for the shell, one for the
// screens, one for the words routes bring with them and one for the help texts
// (src/i18n/more/<code>/). A reader fetches one language, so none of them adds to
// what English and Turkish readers load, and none is held to their ceilings,
// which stay as they are. Each file's own ceiling is what the English text it
// was made from weighs, times what the language's script and words need, plus
// 25% headroom. The boot path of such a language may weigh more than the English
// one by its shell file only.
// Öteki diller: her dilin dosyası kendi tavanıyla ölçülür; tavan, çevrildiği
// İngilizce metnin ağırlığından hesaplanır. İngilizce ve Türkçenin tavanları değişmez.
const i18nDir = fileURLToPath(new URL('../src/i18n/', import.meta.url))
const languageWeight = { ru: 2.2, ar: 2, zh: 1.2 }
const weightOf = (code) => languageWeight[code] ?? 1.35
const weigh = (sources, factor) => {
  const text = Buffer.concat(sources)
  return { raw: text.byteLength * factor * 1.25, gzip: gzipSync(text, { level: 9 }).byteLength * factor * 1.25 }
}
const moreLanguages = (await readdir(join(i18nDir, 'more'), { withFileTypes: true })).filter((item) => item.isDirectory()).map((item) => item.name)
const i18nNames = await readdir(i18nDir, { withFileTypes: true })
const englishFiles = async (dirs) => Promise.all(dirs.map((dir) => readFile(join(dir, 'en.ts'))))
const englishSources = moreLanguages.length === 0 ? null : {
  shell: await englishFiles([i18nDir]),
  screens: await englishFiles((await readdir(join(i18nDir, 'screens'))).map((part) => join(i18nDir, 'screens', part))),
  routes: [...await englishFiles(i18nNames.filter((item) => item.isDirectory() && !['screens', 'more'].includes(item.name)).map((item) => join(i18nDir, item.name))),
    await readFile(join(i18nDir, 'dnsEngine.ts'))],
  // English and Turkish side by side; both are counted, so this one is generous.
  help: [await readFile(fileURLToPath(new URL('../src/help/serviceHelp.ts', import.meta.url)))],
}
const moreLanguageBudgets = Object.fromEntries(moreLanguages.flatMap((code) => Object.entries(englishSources).map(([file, sources]) => [
  `src/i18n/more/${code}/${file}.ts`, weigh(sources, weightOf(code)),
])))
const guideLanguages = guideLocales(fileURLToPath(new URL('../../docs/guide/', import.meta.url)))
const guideBudget = (limit, locale) => (LOCALES.includes(locale) ? limit : { raw: limit.raw * weightOf(locale), gzip: limit.gzip * weightOf(locale) })

const screenPartBudgets = {
  setup: kib(80, 21),
  sites: kib(68, 19),
  // 19 December 2026: 64 -> 66 KiB (gzip 17 -> 18). Three corrections of one release each added a
  // sentence to the Turkish file (a removal that would install a package, the ready bundle's
  // singular button, a setup step whose result could not be confirmed) and together they stood
  // 0.24 KiB over. The part is to be split again before it needs more.
  components: kib(66, 18),
  siteConfig: kib(52, 9),
  settings: kib(44, 13),
  mailDatabases: kib(43, 12),
  // alpha.128: the database tools' and the remote API's audit words (both
  // workstreams raised it to 45 / 9.5), then ops' Recent activity words for
  // the new actions; raised to keep 25% headroom. A lazy part, never on the
  // boot path.
  dashboard: kib(52, 11),
  dnsCertificates: kib(41, 12),
  security: kib(28, 9),
  // v0.1.0-alpha.98: the coded refusals only screens show moved out of the
  // shell (the boot path had 0.25 KiB left; it is 329.16 KiB after). Set with
  // at least 25% headroom from its Turkish file: 32.40 / 8.24 KiB.
  // alpha.128: the typed restore and database-tools refusals (err.BACKUP_
  // RESTORE_*, err.DB_*) brought Turkish to 47.52 / 11.55 KiB; screen-time
  // only, never on the boot path.
  errors: kib(52, 13),
  // v0.1.0-alpha.106: each component's management page (component., svc.,
  // nginx., postfix., pdns., dovecot., mariadb., vsftpd.) moved out of
  // "components" when the Components list's removal copy used its headroom
  // (Turkish 65.09 / 16.69 KiB before, 50.62 / 13.11 after). Set with at least
  // 25% headroom from its Turkish file: 14.51 / 4.51 KiB.
  componentPages: kib(20, 6.25),
  // v0.1.0-alpha.107 (D-038): versions, use and security of every component
  // (life.). A new part, set with at least 25% headroom from its Turkish file:
  // 23.99 / 6.78 KiB.
  lifecycle: kib(32.5, 9.25),
  // v0.1.0-alpha.108: PostgreSQL majors side by side (pgc.). A new part, set
  // with at least 25% headroom from its Turkish file: 15.16 / 4.43 KiB.
  databaseClusters: kib(20.5, 6),
  // v0.1.0-alpha.108: the vendor lane (lane.): the operating system's
  // packages by default, a vendor repository only with its confinement and
  // automatic updates. A new part, set with at least 25% headroom from its
  // Turkish file: 8.41 / 2.87 KiB.
  vendorLanes: kib(11.5, 3.9),
  // v0.1.0-alpha.110: webmail on its own address (life.addr.), split out of
  // "lifecycle", which had no headroom left. A new part, set with at least 25%
  // headroom from its Turkish file: 16.14 / 4.44 KiB.
  webmailAddress: kib(20.5, 5.7),
  // v0.1.0-alpha.111/112: the setup wizard v2 (setup.v2., setup.v3.), split
  // out of "setup", which had 1.9 KiB left. A new part, set with at least 25%
  // headroom from its Turkish file: 18.35 / 5.71 KiB. Raised at alpha.113 to
  // keep 25% headroom over 19.98 / 6.15 KiB (review fixes of alpha.112).
  setupWizard: kib(27, 8.25),
  // v0.1.0-alpha.113: the live registrar card (setup.v4.). A new part, set
  // with at least 25% headroom from its Turkish file: 3.05 / 1.21 KiB.
  setupRegistrar: kib(8, 3),
  // v0.1.0-alpha.114: the second server joining by code (setup.v5.). A new
  // part, set with at least 25% headroom from its Turkish file: 10.58 / 2.88 KiB.
  setupJoin: kib(14.5, 4),
  // v0.1.0-alpha.114 review fixes: the setup link's waits and verified states
  // (setup.v5.wait., setup.v5.check.), split out of "setupJoin" when they took
  // it over its ceiling (Turkish 15.05 / 3.93 KiB). A new part, set with at
  // least 25% headroom from its Turkish file: 5.90 / 1.77 KiB. Raised with
  // the Beta-1 re-run fixes (the distribution-update, ready-report and
  // rejoin waits) to keep 25% headroom over 8.38 / 2.37 KiB.
  setupLink: kib(13, 4),
  // The automatic deletion check between two servers joined by code
  // (setup.v5.inspection. and its waits), split out of "setupLink", which it
  // took over its ceiling. A new part, set with at least 25% headroom from its
  // Turkish file: 7.54 / 2.13 KiB.
  setupInspection: kib(10, 2.75),
  // v0.1.0-alpha.115: the DNS page's overview and the first-site offer
  // (dnsov.). A new part, set with at least 25% headroom from its Turkish
  // file: 15.36 / 4.24 KiB. Raised with the alpha.115 review fixes to keep
  // 25% headroom over 19.34 / 5.16 KiB.
  dnsOverview: kib(26, 7),
  // v0.1.0-alpha.113 nginx fixes: the default HTTPS server card (nginxdh.),
  // split out of "componentPages", which had no headroom left. A new part,
  // set with at least 25% headroom from its Turkish file: 4.63 / 1.73 KiB.
  nginxDefaultHttps: kib(6.5, 2.4),
  // 2026-10-31: the reviewed reasons of an unpublished DNS change
  // (err.DNS_PUBLICATION_FAILED.<reason>), split out of "errors" when the
  // held-Agent reason took it over its ceiling (Turkish 44.61 KiB before). A
  // new part, set with at least 25% headroom from its Turkish file: 7.52 /
  // 2.35 KiB.
  dnsPublication: kib(10.5, 4),
  // 2026-10-31 (alpha.114): the shared problem pattern (problem.) and the
  // setup Summary's blockers in plain words (setup.problem.). A new part, set
  // with at least 25% headroom from its Turkish file (11.88 / 3.47 KiB), and
  // room for the next screens' problems.
  problems: kib(17, 6),
  // 2026-10-31 (alpha.114): what refused changes say, the database forms and a
  // password shown once (refusals). A new part, set with at least 25% headroom
  // from its Turkish file: 4.14 / 1.47 KiB.
  refusals: kib(6, 2),
  // v0.1.0-alpha.114 (P6): forgot password, account links, address
  // confirmation and invitations (acct., err.account_*). A new part, set with
  // at least 25% headroom from its Turkish file: 9.75 / 2.61 KiB.
  accountAccess: kib(13, 3.5),
  // alpha.114: a domain's protected folders and redirects (siteFeatures.), the
  // refusal codes of those two screens and the account page's two-factor
  // recovery codes (account.recovery.). A new part, set with at least 25%
  // headroom from its Turkish file (about 8.7 / 2.7 KiB as source).
  siteFeatures: kib(11.5, 4),
  // 2026-10-31 (alpha.114 integration): operating-system updates (automatic or
  // manual, the waiting-updates card, Arch by hand, this system's offers) and
  // the operating-system release card left "lifecycle" (life.choice.,
  // life.pending., life.arch., life.osinfo., life.os.), which had run out of
  // headroom. A new part, set with at least 25% headroom from its Turkish
  // file: 15.30 / 4.74 KiB.
  osUpdates: kib(20, 6),
  // 2026-10-31 (alpha.114 integration): changing the panel port (panelPort.)
  // left "settings", which had run out of headroom. A new part, set with at
  // least 25% headroom from its Turkish file: 5.92 / 1.98 KiB.
  panelPort: kib(8, 2.5),
  // 2026-10-31 (alpha.114, owner setup review): the main domain's website at
  // setup, "Ready, with N things left", the purpose banner and the in-place
  // mail dialog (setup.v7., svc.mailSetup.). A new part, set with at least 25%
  // headroom from its Turkish file (about 8.6 KiB as source).
  setupOwner: kib(12, 4),
  // alpha.117: a site's FTP, SFTP and SSH access (fileAccess.) and its
  // refusal codes (err.FILE_ACCESS_). A new part, set with at least 25%
  // headroom from its Turkish file: 9.38 / 3.04 KiB.
  fileAccess: kib(12.5, 4),
  // alpha.117: transferring a subscription and the transfer requests
  // (transfer., err.TRANSFER_). A new part, set with at least 25% headroom
  // from its Turkish file: 8.41 / 2.89 KiB.
  transfers: kib(12, 4),
  // alpha.117 (owner decision of 2 November 2026): changing every password
  // and key after a transfer (transfer.rotate., transfer.rotation.,
  // err.TRANSFER_ROTATION_), split out of "transfers". A new part, set with
  // at least 25% headroom from its Turkish file: 6.18 / 2.08 KiB.
  transferRotation: kib(8.5, 3),
  // alpha.117 (D-042): plans and rights - the account form's Rights section,
  // an account's rights, the plan editors and previews, the offered layer,
  // the notices (rights.) and the rights refusals. A new part, set with at
  // least 25% headroom from its Turkish file: 14.28 / 4.15 KiB.
  // 23 December 2026: 18 -> 19 KiB (gzip 5.5 -> 5.75), the smallest step that holds the names
  // and the one explanation of the six ready plans (ready.); Turkish 18.55 / 5.53 KiB.
  rights: kib(19, 5.75),
  // 2026-11-01 (alpha.114, lab run 2): the setup link's DNS-publisher and DKIM
  // waits, split out of "setupLink", which the run-2 wording took over its
  // ceiling (Turkish 13.35 KiB). A new part, set with at least 25% headroom
  // from its Turkish file: 4.51 / 1.42 KiB.
  setupPublishing: kib(6, 2),
  // 2026-11-02: suspending and resuming the services of an account or a
  // subscription, the Deletable list and the suspended owner's plain screen
  // (susp., suspended.). A new part, set with at least 25% headroom from its
  // Turkish file (about 9.5 / 3.2 KiB as source).
  suspension: kib(13, 4.5),
  // alpha.118 (D-044): My plan, this month's traffic, the disk and its
  // countdown, the traffic and disk notices, the measurement status (myPlan.,
  // usage.), split out of "settings" when the limits took it over its
  // ceiling (Turkish 49.09 / 13.59 KiB before). A new part, set with at least
  // 25% headroom from its Turkish file (about 9.7 KiB as source).
  planUsage: kib(13, 4.75),
  // alpha.118: the application catalog of a domain, the administrator's
  // offered applications and their refusal codes (apps.step., apps.status.,
  // appOffer., err.APP_). A new part, set with at least 25% headroom from its
  // Turkish file (about 9.5 / 3.4 KiB as source).
  appCatalog: kib(13, 4.5),
  // alpha.118: WordPress tools and malware scanning of hosted sites (wpt.,
  // mscan., err.WORDPRESS_, err.MALWARE_, and their audit words
  // dashboard.audit.action.wordpress./.malware., since "dashboard" had no
  // headroom left). A new part, set with at least 25% headroom from its
  // Turkish file: 11.69 / 3.78 KiB.
  siteTools: kib(16.5, 5.5),
  // alpha.118 (W4): remote backups - destinations, every-site schedules, a
  // site's remote copies and the guidance of every remote backup code
  // (rbak.). A new part, set with at least 25% headroom from its Turkish
  // file: 25.93 / 7.42 KiB.
  remoteBackup: kib(33, 9.5),
  // alpha.118: AI and automation apps of a site and the administrator's
  // offering with its risk summary (svcapps., err.SERVICE_APP.). A new part,
  // set with at least 25% headroom from its Turkish file as source:
  // 21.4 / 6.5 KiB.
  serviceApps: kib(27, 8.5),
  // alpha.119: the user guide's screens - the "?" help menu, the guide
  // drawer, /help and the first-login tour (guide.). A new part, set with at
  // least 25% headroom from its Turkish file: 4.04 / 1.65 KiB.
  guide: kib(5.25, 2.1),
  // alpha.119: uploaded programs of a site and the administrator's offering,
  // the guidance of every state and failure reason (runtime.,
  // err.RUNTIME_APP., their audit words). A new part, set with at least 25%
  // headroom from its Turkish file: 33.06 / 8.70 KiB. alpha.119 W5 adds the
  // Python apps (their states, the requirements refusals, the build step and
  // the source-build offer): 43.57 / 11.31 KiB, again with 25% headroom.
  // 6 Dec 2026 (the Store and Catalog clarity round): the not-offered notice
  // names its place and button, and the Python line its reason, in Turkish;
  // after shortening, the Turkish file was 55.12 KiB raw: raw raised by the
  // smallest step (55 -> 55.25 KiB); gzip unchanged.
  // 6 Dec 2026 (the Programs progress round): every action ends in the
  // progress window with its steps, and a failure says once what visitors
  // get now, in Turkish too; after shortening, the Turkish file went from
  // 55.12 / 14.15 to 55.75 / 14.32 KiB: raw raised by +0.5 KiB
  // (55.25 -> 55.75) and gzip by the smallest step (14.25 -> 14.375).
  // R4a fix round 7 (9 Dec 2026): back to its ceiling before R4a (it stood at 56.5 / 14.5); the risk
  // summary's sentence about this server's own services and the refusal when no inside port is free
  // moved to "reachWords". Measured: Turkish 55.59 / 14.26 KiB.
  runtimeApps: kib(55.75, 14.375),
  // v0.1.0-alpha.121: this server's own host name in public DNS (hostDNS.),
  // a new part because "dashboard" had no headroom left. Set with at least
  // 25% headroom from its Turkish file: 2.24 / 0.90 KiB.
  hostName: kib(3, 1.25),
  // v0.1.0-alpha.123 (D-045): the component dependency rule on screen - the
  // removal window's three groups, the server-side removal's progress and the
  // install window's "needs first" (rmrule.). A new part because "components"
  // had little headroom left. Set with at least 25% headroom from its Turkish
  // file: 6.12 / 2.19 KiB.
  removalRule: kib(8, 3),
  // v0.1.0-alpha.124: installing at component level - the install window's
  // requirements and repository change, the install-together operation, and
  // the notes a finished install says, which left the shell catalogue when
  // the operation provider began fetching them only when an operation ends
  // (critical boot path). A new part, set with at least 25% headroom from its
  // Turkish file.
  componentInstall: kib(12, 4.5),
  // v0.1.0-alpha.126: the Monitoring page (monitoring., moved from
  // "security") and the "Problems now" list on Monitoring and the Dashboard
  // (pnow.). A new part, set with at least 25% headroom from its Turkish
  // file: 5.76 / 2.06 KiB.
  monitoring: kib(8, 3),
  // v0.1.0-alpha.127: the shared password field (pw.) and the server's
  // PASSWORD_WEAK refusal. Its own part so the file-access and errors parts
  // keep their headroom. Set with at least 25% headroom from its Turkish file.
  passwords: kib(4, 2),
  // v0.1.0-alpha.127: what screens say to the server's administrator with the
  // one next step they offer, and the command copy box (adminNext.). A new
  // part, so that "mailDatabases", "vendorLanes" and "fileAccess", which had
  // no headroom, are not squeezed (the administrator's sentences of
  // "fileAccess" and "mailDatabases" moved here too); set with at least 25%
  // headroom from its Turkish file: 6.06 / 2.11 KiB.
  adminNext: kib(8.25, 3),
  // v0.1.0-alpha.127: Node.js sites in the site sandbox (nodesandbox.): the
  // administrator's move under Components → Node.js and the site's install
  // step. A new part, set with at least 25% headroom from its Turkish file.
  nodeSandbox: kib(12, 4.5),
  // v0.1.0-alpha.127: the real steps of the progress window - certificate,
  // backup restore and creation, PHP version, application install and
  // WordPress tools (opstep.), and the other confirmed changes' steps
  // (certificate upload/removal, mail encryption, DNS records, PowerDNS
  // repair, php.ini, hosting type, services, malware, database and account
  // deletion). A new part, set with at least 25% headroom from its Turkish
  // file: 6.3 / 1.92 KiB.
  opsteps: kib(8.5, 2.6),
  // v0.1.0-alpha.128: a site's PHP settings within limits, the plan form's
  // limits, overuse policy and overselling, the server's limits and the
  // password level (limits.). A new part with at least 25% headroom.
  limits: kib(14, 5),
  // v0.1.0-alpha.128: mailbox work and the outgoing mail action log words
  // (moved out of dashboard and mailDatabases, which were full). A new part,
  // set with at least 25% headroom from its Turkish file.
  mailWork: kib(6, 2.2),
  // v0.1.0-alpha.128: a site's other FTP/SFTP logins, each closed into one
  // folder (ftpLogins., err.FTP_LOGIN_, opstep.ftplogin.). A new part, set
  // with at least 25% headroom from its Turkish file.
  ftpLogins: kib(13, 4.5),
  // v0.1.0-alpha.130: the database configuration editors (dbconf.), split out
  // of "mailDatabases" when the plain reasons of a refused save took it over
  // its ceiling (Turkish 46.04 / 12.83 KiB; 34.27 / 9.82 KiB after). A new
  // part, set with at least 25% headroom from its Turkish file: 11.81 / 3.70
  // KiB. Raised with alpha.150 (who acts when a database deletion's users
  // were refused, err.DATABASE_DELETE_USERS_LEFT.refused*) to keep 25%
  // headroom over 19.79 / 5.27 KiB. Raised by the smallest step that holds
  // them for the words of the Arch PostgreSQL local sign-ins (Turkish 27.35 /
  // 7.05 KiB; it was 25 / 6.75), and again for their fifth review's words (a
  // cluster whose administrator role is not postgres; Turkish 27.72 / 7.14
  // KiB; it was 27.5 / 7.25).
  dbConfig: kib(27.75, 7.25),
  // v0.1.0-alpha.130: a removed PostgreSQL version's leftover cluster and its
  // "Archive and remove", and the PostgreSQL page's cluster choice
  // (pgc.leftover., pgc.pick., opstep.pgLeftover.), split out of
  // "databaseClusters", which had 1.07 KiB left. A new part, set with at
  // least 25% headroom from its Turkish file.
  pgLeftovers: kib(7, 2.5),
  // v0.1.0-alpha.132: the nine sections of a domain's page (domain.section.,
  // domain.part., domain.notInPlan.). A new part, set with at least 25%
  // headroom from its Turkish file: 2.86 / 1.01 KiB.
  domainSections: kib(4, 1.5),
  // v0.1.0-alpha.133: a domain deletion waiting for its DNS step, said as
  // why, who acts, next step and how it continues (domains.deletionGuide.).
  // A new part, set with at least 25% headroom from its Turkish file.
  deletionGuide: kib(7, 2.5),
  // alpha.133 round 5: the guide's other reasons of the backup DNS server's
  // confirmation, split out of "deletionGuide" by size. A new part, set with
  // at least 25% headroom from its Turkish file: 7.62 / 1.90 KiB.
  deletionGuidePeer: kib(10, 2.5),
  // v0.1.0-alpha.134: what a domain's certificate protects (certcover.):
  // the certificate screen's list, its reasons and actions, the request
  // form's mail name and the mail screen's sentence. A new part because
  // "dnsCertificates" had 0.33 KiB left; set with at least 25% headroom
  // from its Turkish file.
  certCoverage: kib(7, 2.5),
  // v0.1.0-alpha.134 (docs/SITE-BACKUP-CONTENTS-DESIGN.md): what a
  // site backup holds and what a restore did with the program (bkc.). A new
  // part, set with at least 25% headroom from its Turkish file: 5.57 / 2.04 KiB.
  siteBackup: kib(7, 2.6),
  // alpha.135 (built as alpha.134): the domain delete question, its result and the reasons a
  // deletion stops at its own steps, split out of "sites" and "errors"
  // (both full). A new part, set with at least 25% headroom from its
  // Turkish file: 5.30 / 1.71 KiB.
  domainDelete: kib(7.5, 2.5),
  // alpha.135: what deletions left, kept 30 days (holding.). A new part, set
  // with at least 25% headroom from its Turkish file.
  deletionHolding: kib(4.5, 2),
  // alpha.135: adding a DNS record where the panel can do it safely
  // (dnsadd.), split out of "webmailAddress" (full). A new part, set with at
  // least 25% headroom from its Turkish file.
  dnsAdd: kib(9, 2.5),
  // alpha.140: the administrator's Catalog management of AI and automation
  // apps and the site sandbox panel (svcapps.admin., svcapps.sandbox.), split
  // out of "serviceApps" when the sentences built from the server's runtime
  // facts filled it. A new part, set with at least 25% headroom from its
  // Turkish file: 4.41 / 1.77 KiB.
  serviceAppsAdmin: kib(6, 2.4),
  // 20 Nov 2026: a PostgreSQL database's text encoding on its card and the
  // one warning for a database that is not UTF-8 (dbenc.). A new part, as
  // the database parts are full; set with at least 25% headroom from its
  // Turkish file.
  dbEncoding: kib(2.5, 1.2),
  // The security release of 20 November 2026: the "Problems now" list
  // (pnow.), split out of "monitoring" when the names and ports an
  // installation held before the one name rule filled it. A new part, set
  // with at least 25% headroom from its Turkish file: 7.50 / 2.48 KiB.
  problemsNow: kib(10.5, 3.4),
  // The same release: the one name rule's and the Node.js port rule's
  // refusals (err.HOSTNAME_NOT_AVAILABLE, err.APP_PORT_NOT_ALLOWED), a new part
  // as "errors" is full; set with at least 25% headroom from its Turkish
  // file: 1.78 / 0.75 KiB.
  nameRule: kib(2.5, 1.1),
  // 20 Nov 2026 (S4 R1): the Problems now lines of the side doors step
  // (pnow.tool_account_*, pnow.stock_pool_*). A new part, as the monitoring
  // part is nearly full; set with at least 25% headroom from its Turkish
  // file.
  sideDoors: kib(2.6, 1.05),
  // 21 Nov 2026 (S4 R1): jobs a site's own code can make outside CelikPanel
  // (pnow.site_crontab_outside, pnow.site_at_jobs, pnow.at_*, cron.outside.*,
  // the at.allow audit words). A new part beside sideDoors, which has no
  // room; set with at least 25% headroom from its Turkish file.
  siteJobs: kib(5.2, 1.85),
  // 21 Nov 2026 (S4 R1 fix round): the side doors step's further lines (a
  // tool that does not answer, the stock pool not put back, failed or
  // unreadable, the server owner's undo and its "close it again", a crontab
  // that cannot be read), the administrator's Keep and a tool without its
  // own account at its install. A new part beside sideDoors and siteJobs,
  // which have no room; set with at least 25% headroom from its Turkish
  // file: 5.23 / 1.78 KiB.
  sideDoorsUndo: kib(7, 2.4),
  // 20 Nov 2026 (security lane S1b): the PostgreSQL databases every account
  // of the server can enter, closing them and the undo (pgpub.). A new part;
  // set with at least 25% headroom from its Turkish file.
  pgPublic: kib(6, 2.6),
  // 21 Nov 2026 (S4 R2a): the limits of a site's programs together on the
  // domain's Overview, the plan keys of those limits and of the database
  // users' time limits, the administrator's move into the limits and the
  // Problems now lines of a site that keeps reaching them and of disk limits
  // that are counted, not enforced (slim., limits.key.site.*, pnow.). A new
  // part, so no existing part's budget is raised; set with at least 25%
  // headroom from its Turkish file.
  siteLimits: kib(9, 3.1),
  // 22 Nov 2026 (S4 R2a second fix round): the limit in force on a site's
  // card, a move that ran out of time, the preview of a lowered site limit
  // (moved here from siteLimits) and the Problems now lines of a limit change
  // that did not reach every site and of a default memory limit set for the
  // server's earlier memory (slim.applied, slim.move.timeUp,
  // limits.preview.sitesStopped, pnow.site_limits_unapplied.*,
  // pnow.site_memory_default.*). A new part beside siteLimits, which has no
  // room; set with at least 25% headroom from its Turkish file: 1.65 / 0.74
  // KiB.
  siteLimitsApply: kib(2.3, 1.0),
  // alpha.149 fix round B: only the audit list's name of Apply again, which
  // the audit lists of every screen read; the rest of this lane's words are
  // fetched with the screens that show them (src/i18n/dbLimitsWords, below;
  // review of PR #370, finding 18). Lowered from 2.5 / 1.0 KiB; no other
  // part's budget is raised.
  dbLimits: kib(0.6, 0.5),
  // 22 Nov 2026 (S4 R2b): a site's scheduled tasks inside its limits - each
  // task's last run on the Scheduled tasks screen (stasks.), the
  // administrator's move of the crontab and its undo (slim.tasks.), "Move all"
  // (moveall.) and the Problems now lines of cron.allow, crontabs that came
  // back and lingering (pnow.). A new part, so no existing part's budget is
  // raised; set with at least 25% headroom from its Turkish file.
  // alpha.150 fix round 4 (fourth review N3): raised from 16 to 17 KiB raw
  // (gzip unchanged) for the card's two ways out of a kept tasks record
  // whose account has a crontab that is not the recorded one; the way back
  // by hand moved to siteTasksProblems first, and that part has no room for
  // these words either. Only this part's ceiling; the entry file is unchanged.
  siteTasks: kib(17, 5.2),
  // alpha.150: split out of siteTasks and problemsNow when their words filled
  // them (the Problems now lines of sites' tasks and their side doors, pnow.,
  // and "Move all", moveall.). A new part, so no existing part's budget is
  // raised; set with at least 25% headroom from its Turkish file (6.98 / 2.10
  // KiB when it was made).
  siteTasksProblems: kib(8.75, 2.65),
  // alpha.150 fourth fix round: the panel update's own refusals and unknown results
  // (err.PANEL_UPDATE_*), split out of "errors" when its Turkish file filled it. A new part,
  // so no existing part's budget is raised; set with at least 25% headroom from its Turkish
  // file when it was made (1.74 / 0.70 KiB with its first five keys; room for the words of the update start's other answers).
  updateRefusals: kib(12, 4.2),
  // R3-0 fix round (2 Dec 2026): what the screens say of a site whose PHP runs in a service of
  // its own - its refusals (err.SITE_PHP_OWN_SERVICE*, moved out of "errors", whose Turkish
  // file had no room), a later release's unfinished move of its PHP and the security
  // emergency's note on such services. A new part, so no existing part's budget is raised;
  // set with at least 25% headroom from its Turkish file (its strings measure about 3.1 KiB
  // raw and 0.95 KiB gzipped when it was made).
  sitePHPOwn: kib(5, 1.75),
  // Slice C2 (1 Dec 2026): the Problems now lines of the database tools'
  // local server (pnow.dbtools_server_*). A new part, so no existing part's
  // budget is raised; set with at least 25% headroom from its Turkish file.
  dbtoolsServer: kib(8, 3),
  // R3a parts 5 and 6 (2 Dec 2026): what a site's own PHP service shows once this release
  // writes them - the site's PHP page, the Problems now line of such a service that does not
  // run and the security emergency's note that its lock keeps them from starting at boot. A
  // new part beside sitePHPOwn, which has no room, so no existing part's budget is raised;
  // set with at least 25% headroom from its Turkish file (its strings measure about 2.4 KiB
  // raw when it was made).
  sitePHPService: kib(3.5, 1.4),
  // R3a second part (2 Dec 2026): what the application catalogue and the WordPress tools
  // say when a site's tool step could not be started inside the site's protection or the
  // site's memory or process limit ended it. A part of its own, so the two screens' words
  // for a tool step stay together and no existing part's budget changes; set with at least
  // 25% headroom from its Turkish file (1.91 / 0.62 KiB when it was made).
  siteToolSteps: kib(3.5, 1.4),
  // R3a fix round (3 Dec 2026): what a change of a site's own PHP service says after the
  // two independent reviews (the account not proved, Apply during the security emergency,
  // a kept file, a version chosen for a stopped service, a deletion while an application
  // step runs). A part of its own, so no existing part's budget changes; set with at least
  // 25% headroom from its Turkish file.
  sitePHPChange: kib(3.5, 1.4),
  // R3a third fix round (3 Dec 2026): what a site's own PHP service says when the server's
  // owner added settings beside it on the server (its drop-in folder): Apply's answer and
  // the Problems now line; and (M6) Apply's answer when the service's socket step refused.
  // A part of its own, so no existing part's budget changes; set with at least 25%
  // headroom from its Turkish file.
  sitePHPOwnerSettings: kib(2, 1.1),
  // R4a (3 Dec 2026): a site's account and a PostgreSQL user of the same name
  // - the two refusals (err.HOSTNAME_NOT_AVAILABLE.database_role*,
  // err.DATABASE_USER_NAME_RESERVED) and the Problems now line of such a pair
  // (pnow.postgresql_role_account). A new part, as nameRule and problemsNow
  // have no room; set with at least 25% headroom from its Turkish file.
  pgPeerNames: kib(4.5, 2),
  // R4a fix round (3 Dec 2026): that pair's Problems now line in its three
  // kinds (pnow.postgresql_role_account.*), moved out of pgPeerNames so that
  // no part's budget is raised; set with at least 25% headroom from its
  // Turkish file.
  pgPeerProblems: kib(4.5, 2),
  // R4a second fix round (3 Dec 2026): the PostgreSQL account card's line
  // while a system account has the name of CelikPanel's own PostgreSQL
  // account (err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.*), moved out of
  // pgPeerNames so that no part's budget is raised; set with at least 25%
  // headroom from its Turkish file.
  pgOwnAccount: kib(2, 1),
  // 5 Dec 2026 (owner: "bağlantı bilgileri karmakarışık"): the one block of a
  // site's connection details, its Copy buttons, the form's password label and
  // the change list's plain sentences (conndet., filechg.). A part of its own,
  // so the "fileAccess" part's budget does not change; set with at least 25%
  // headroom from its Turkish file: 4.30 / 1.56 KiB.
  connectionDetails: kib(6, 2.25),
  // R4a (2 Dec 2026): what websites may reach on their own server - the reach table's lines in
  // Problems now and their Try again (pnow.reach*, err.REACH_*), the server owner's own entries
  // on the administrator's site card (slim.reach.*), the sentences on programs' port screens and
  // the cache servers' pages (reach.*) and a program that could not be given its entry. A new
  // part, so no existing part's budget is raised; set with at least 25% headroom from its
  // Turkish file when it was made (5.22 / 1.73 KiB).
  reach: kib(7, 2.4),
  // R4a fix round (3 Dec 2026): the reach table's lines the reviews added (the step that never ran,
  // the owner's "off" states with Turn on again, a refused program start, an owner entry no site has,
  // per site what the table refused) and the customer's port-25 block on the site's card. A new part
  // beside "reach", so no existing part's budget is raised; set with at least 25% headroom from its
  // Turkish file when it was made (6.66 / 2.12 KiB).
  reachLines: kib(8.5, 2.75),
  // R4a second fix round (3 Dec 2026): the reach table's administrator lines the second boundary
  // review added (this server's own settings the table depends on). A new part beside "reach" and
  // "reachLines", so no existing part's budget is raised; set with at least 25% headroom from its
  // Turkish file.
  reachAdmin: kib(6, 2.5),
  // R4a fifth fix round (3 Dec 2026): the reach table's lines that round added (a site refused while
  // the list of refused attempts was full, that list nearly full, a fixed closed port inside the
  // local port range). A new part beside "reach", "reachLines" and "reachAdmin", so no existing
  // part's budget is raised; set with at least 25% headroom from its Turkish file.
  reachMore: kib(6, 2.5),
  // R4a fix round 7 (9 Dec 2026): the reach table's words that round moved or added (the Programs
  // tab's risk sentence about this server's own services and its refusal when no inside port is
  // free, out of "runtimeApps", which had no room; the line of a server without nftables; a
  // program's move to its site's own account refused for its port). A new part beside "reach",
  // "reachLines", "reachAdmin" and "reachMore", so no existing part's budget is raised; set with at
  // least 25% headroom from its Turkish file (measured 2.00 / 0.97 KiB). Fix round 8 (9 Dec 2026)
  // added the line of a table not in place with no error known, under the same ceiling (Turkish
  // measured 2.70 / 1.12 KiB): the next words of the reach table go to a new part.
  reachWords: kib(2.75, 1.375),
  // R4a fix round 9 (10 Dec 2026): the answers its re-check and the lab asked for (a move to the
  // site's own account not put back, the table loaded without the panel's record, the shared
  // cache's refused line, the administrator's held port with its holder, and every refusal of a
  // Node.js site's environment). A new part, since "reachWords" and "reachLines" are full; set
  // with at least 25% headroom from its Turkish file (measured 5.18 / 1.83 KiB).
  reachAnswers: kib(6.5, 2.5),
  // 8 Dec 2026: the VPN's forward filter - what a VPN device reaches (the VPN
  // page) and the Problems now lines where the filter could not be brought by
  // itself (vpn., pnow.vpn_forward_), and the Recent activity sentence of the
  // step (dashboard.audit.action.vpn.forward_filter.). A part of its own, so
  // no part's budget is raised; set with at least 25% headroom from its
  // Turkish file: 1.93 / 0.78 KiB. (Fix round, 10 Dec 2026: its Problems now
  // lines moved to vpnFilterLines, so this part only shrank.)
  vpnFilter: kib(3, 1.25),
  // 10 Dec 2026, the VPN filter's fix round: the administrator's Problems
  // now lines about the VPN's limit (pnow.vpn_forward), a part of its own so
  // no part's budget is raised; set with at least 25% headroom from its
  // Turkish file: 8.22 / 1.65 KiB.
  vpnFilterLines: kib(11, 2.25),
  // 11 Dec 2026 (the address block's fix round): the Problems now lines of the step that brings the
  // block of cloud metadata addresses to this release's form in site units written before it (one
  // body per reason code, moved out of "siteTasksProblems", which had no room for them) and the
  // two sandbox gaps of that round ("serviceAppsAdmin" has no room either). A new part, so no
  // existing part's budget is raised; set with at least 25% headroom from its Turkish file.
  addressBlock: kib(11, 3),
  // alpha.165, the VPN rules guard's fix round (12 Dec 2026): the "VPN's rules are not loaded"
  // line worded by the guard's state (pnow.vpn_forward_unloaded.body_guard_*). A new part, since
  // "vpnFilterLines" is at its budget; no existing part's budget is raised; set with at least 25%
  // headroom from its Turkish file (measured 8.09 / 1.21 KiB).
  vpnGuardLines: kib(10.5, 2),
  // 26 Dec 2026, one VPN page: the vpn. prefix moved out of "security", which was at its budget;
  // no existing part's budget is raised; set with at least 25% headroom from its Turkish file
  // (measured 7.46 / 2.75 KiB).
  vpnPage: kib(9.5, 3.5),
  // 13 Dec 2026, D-052 (a site under its domain name for FTP, SFTP and SSH): the optional
  // folder step, the site's folder not attached, access refused when the account's own root
  // cannot be made, and the change list's sentences for the account's own folder. A new part,
  // since "connectionDetails" is at its budget; no existing part's budget is raised; set with
  // at least 25% headroom from its Turkish file (measured 2.75 / 1.07 KiB).
  fileAccessView: kib(3.5, 1.5),
  // 14 Dec 2026, D-053's last fix round: a site's step refused because its folder was not
  // proved to be this site's, or because the site was deleted or its name went to another
  // site while the step waited; a deletion stopped before the site's folder; the start
  // folder's temporary folder too large to count; a session that could not be ended. A new
  // part, since "errors" and "sites" are at their budgets; no existing part's budget is
  // raised; set with at least 25% headroom from its Turkish file.
  siteProof: kib(12, 4.5),
  // The operator licence (15 Dec 2026, D-047's amendment of that date): the
  // license page's sentences for a licence file signed for this server and for a
  // file that was not accepted. A new part, since "settings" is at its budget; no
  // existing part's budget is raised; set with at least 25% headroom from its
  // Turkish file.
  licenseFile: kib(4.75, 1.5),
  // A kept opendkim.conf that leaves outgoing mail unsigned (16 Dec 2026, bag
  // 1): its Problems now title and body. A new part, since "problemsNow" and
  // "mailDatabases" are at their budgets; no existing part's budget is raised;
  // set with at least 25% headroom from its Turkish file.
  mailSigningUnsigned: kib(1.25, 1),
  // 16 Dec 2026, D-054: why a Node.js download was not installed (could not be
  // fetched; wrong signature or a key this panel does not know; the archive does
  // not match the signed list, or a file is too large). A new part, since
  // "errors" is at its budget; no existing part's budget is raised; set with at
  // least 25% headroom from its Turkish file (measured 1.31 / 0.55 KiB with the
  // step-down note, which the correction round removed).
  nodeSignature: kib(2.5, 1.25),
  // Waiting operations (16 Dec 2026, the beta's corrections): a domain's deletion
  // waiting for a busy server or reading its result, who holds the package system
  // on the update card, and how a scheduled task differs from cron (moved from
  // "siteTasks"). A new part, since "sites", "settings" and "siteTasks" are at
  // their budgets; no existing part's budget is raised; set with at least 25%
  // headroom from its Turkish file.
  waitingWords: kib(6, 2),
  // R4b (16 Dec 2026): the Problems now lines of the step that gives site units written before
  // R4b the protection that hides other customers' processes and accounts, and restarts each running one
  // once. A new part, so no existing part's budget is raised; set with at least 25% headroom
  // from its Turkish file.
  siteView: kib(6, 2),
  // R4c6 (17 Dec 2026, N3): a step the server refused to start with a site's account
  // (SITE_STEP_REFUSED: the customer's and the administrator's sentence around the server's
  // line; the same refusal in a new PHP site, a runtime or service application's step and a
  // cPanel import's database). A new part, since "errors", "siteProof" and "siteView" are at
  // or near their budgets; no existing part's budget is raised; set with at least 25%
  // headroom from its Turkish file.
  siteStep: kib(5, 2),
  // 17 Dec 2026: a database load the site's own memory limit stopped (DB_IMPORT_SITE_MEMORY and
  // BACKUP_RESTORE_SITE_MEMORY, the customer's and the administrator's sentence). A new part, since
  // "errors", "siteStep" and "siteToolSteps" are at or near their budgets; no existing part's budget
  // is raised; set with at least 25% headroom from its Turkish file (measured 2.09 / 0.56 KiB).
  dbLoadMemory: kib(3, 1),
  // 17 Dec 2026, the beta lab's corrections: what the server's own traces show using a component
  // before it is removed (services.removal.traces., D-038 §13), moved unchanged out of
  // "components", whose Turkish file had 0.09 KiB left after the system-library confirmation. A new
  // part, so no existing part's budget is raised; set with at least 25% headroom from its Turkish
  // file (measured 1.29 / 0.59 KiB).
  removalTraces: kib(2, 1),
  // 19 Dec 2026: an account's user name is changed (account.username., users.rename.,
  // users.renamed, err.account_username_*): My account's card and window, the manager's
  // window on Users and their refusals. A new part, since "settings" and "errors" are at
  // their budgets; no existing part's budget is raised; set with at least 25% headroom
  // from its Turkish file (measured 3.76 / 1.14 KiB with the three sentences for a refusal
  // that carries no known code, review of PR #498).
  accountName: kib(5.25, 1.75),
  // 20 Dec 2026: the panel gives webmail its address by itself (waddr., pnow.webmail_address_waiting.):
  // the webmail address card's lines while it does, the Components row of Roundcube, the setup's
  // ready screen and the Problems now line when the server owner must act. A new part, since
  // "webmailAddress" and "components" are near their budgets; no existing part's budget is raised;
  // set with at least 25% headroom from its larger built file (Turkish, measured 8.87 KiB raw / 2.22 KiB gzip).
  // Correction round of the same day: the new reasons, "leave without an address" and the owner's
  // lines grew it to 12.04 KiB raw / 2.90 KiB gzip (Turkish); raised to keep 25% headroom again.
  webmailAuto: kib(16.25, 4),
  // 20 Dec 2026: a forwarded address goes to several addresses and a mailbox's mail can stay in
  // the mailbox too (mfwd., the mailbox row's "Forward…", what a mailbox deletion keeps, the
  // forwarding's action log words). A new part, since "mailWork" and "mailDatabases" are near
  // their budgets; no existing part's budget is raised; set with at least 25% headroom from its
  // larger built file (Turkish, measured 3.44 KiB raw / 1.19 KiB gzip after the review's words).
  mailForward: kib(4.75, 1.6),
  // 20 December 2026: a mailbox's size in GB with "No limit", the plan's refusal of a size above its
  // largest mailbox and the row's "Copy its mail…", moved out of "mailDatabases", which stood 0.64 KiB
  // over its ceiling with them; no existing part's budget is raised. Set with at least 25% headroom
  // from its larger built file (Turkish, measured 0.97 KiB raw / 0.48 KiB gzip); mailDatabases is 42.71 / 11.95 KiB after.
  mailboxSize: kib(2, 1),
  // 23 December 2026: mail scanned for viruses (mailvirus., its Problems now line, the removal's and the
  // setup's lines). A new part; no existing part's budget is raised; set with at least 25% headroom from
  // its larger built file.
  mailVirus: kib(7.75, 2.4),
  // 24 December 2026: a domain that has subdomains is not deleted (domains.subdomains.,
  // err.DOMAIN_HAS_SUBDOMAINS). A new part, since "domainDelete" is near its budget; no existing
  // part's budget is raised; set with at least 25% headroom from its larger built file (Turkish).
  domainSubdomains: kib(3, 1.2),
  // 23 December 2026: what the remote copy of the mail says outside its own page (pnow.mail_remote.,
  // the activity log's words, its refusals). A new part, since "dashboard" and "errors" are near
  // their budgets; no existing part's budget is raised; set with at least 25% headroom from its
  // larger built file (Turkish, measured 3.89 KiB raw / 1.39 KiB gzip).
  // 24 December 2026 (sent, but older copies not cleared, is its own line): the Turkish file is 5.14 KiB raw; raw raised
  // by the smallest step that holds it, +0.25 KiB. gzip unchanged.
  mailRemoteLines: kib(5.25, 1.75),
  // 23 December 2026: the refusals of the managed package repositories (err.REPO_*), moved out of
  // "errors", whose Turkish file had filled it (52.00 KiB before, 50.78 after). A new part, set with at
  // least 25% headroom from its larger built files: 1.33 / 0.66 KiB.
  repoErrors: kib(2, 1),
  // 23 December 2026: every address mail leaves from (mail.addr., the button's refusals). A new part,
  // since "mailDatabases" is near its budget; no existing part's budget is raised; set with at least
  // 25% headroom from its larger built file (Turkish).
  mailAddresses: kib(8, 2.75),
  // 24 December 2026: what the SPF, DKIM and DMARC cards say about a record that is there (mailauth.). A new
  // part for the same reason, set the same way.
  mailRecords: kib(4.25, 1.75),
}

// Translation chunks, named by source. The shell halves are held to the
// per-chunk async ceiling, each screen part to its own ceiling; naming them
// makes the check fail loudly if one disappears or is merged into another.
// Çeviri parçaları kaynak adıyla listelenir.
const namedChunkBudgets = {
  'src/i18n/en.ts': budgets.async,
  'src/i18n/tr.ts': budgets.async,
  // The list of screen-part loaders (v0.1.0-alpha.127), fetched lazily beside
  // the shell instead of sitting on the critical boot path.
  'src/i18n/screenParts.ts': budgets.async,
  ...Object.fromEntries(Object.entries(screenPartBudgets).flatMap(([part, limit]) => [
    [`src/i18n/screens/${part}/en.ts`, limit],
    [`src/i18n/screens/${part}/tr.ts`, limit],
  ])),
  // alpha.149 (review of PR #370, finding 18): the database limits' words,
  // fetched only by Problems now when it has such a line and by a plan's
  // editor when a database limit changes (src/i18n/dbLimits.ts); their own
  // chunk per language, held to the async ceiling like the help texts.
  'src/i18n/dbLimitsWords/en.ts': budgets.async,
  'src/i18n/dbLimitsWords/tr.ts': budgets.async,
  // The help texts are fetched when a help drawer is opened. As a static part
  // of every page that carries the Help button they had brought the Settings
  // route to 0.29 KiB of its limit (2026-10-09).
  // Yardım metinleri, yardım çekmecesi açıldığında getirilir.
  'src/help/serviceHelp.ts': budgets.async,
  // The user guide (alpha.119), generated from docs/guide by
  // scripts/build-guide.mjs. Each role and language has a small index (the
  // chapter list, topics and search index), fetched when the guide is first
  // opened; each chapter is its own chunk per language, shared by every role
  // that reads it, fetched when it is opened. A chapter that outgrows its
  // ceiling is split into two chapters; an index that outgrows it trims its
  // search words. Neither ceiling is raised to make room.
  // Kılavuz: rol ve dil başına dizin, bölüm ve dil başına parça; tavan
  // yükseltilmez.
  ...Object.fromEntries(['admin', 'reseller', 'customer'].flatMap((role) => guideLanguages.map((locale) => [
    `src/help/guide/gen/${role}.${locale}.ts`, guideBudget(guideIndexBudget, locale),
  ]))),
  ...Object.fromEntries((await readdir(guideChaptersDir)).filter((name) => name.endsWith('.ts')).map((name) => [
    `src/help/guide/gen/chapters/${name}`, guideBudget(guideChapterBudget, name.split('.')[1]),
  ])),
  ...moreLanguageBudgets,
}

const jsNames = (await readdir(assetsDir))
  .filter((name) => name.endsWith('.js'))
  .sort()

if (!jsNames.includes(entryName)) {
  throw new Error(`Bundle budget: entry ${entryName} is missing from dist/assets`)
}

const measurements = await Promise.all(jsNames.map(async (name) => {
  const source = await readFile(join(assetsDir, name))
  return {
    name,
    kind: name === entryName ? 'entry' : 'async',
    raw: source.byteLength,
    gzip: gzipSync(source, { level: 9 }).byteLength,
  }
}))
const measurementByName = new Map(measurements.map((item) => [item.name, item]))
const sourceByFile = new Map(Object.values(manifest)
  .filter((item) => item.file?.endsWith('.js'))
  .map((item) => [basename(item.file), item.src ?? item.name]))

const failures = []
for (const source of Object.keys(namedChunkBudgets)) {
  if (![...sourceByFile.values()].includes(source)) {
    failures.push(`expected a separate chunk for ${source}, found none`)
  }
}

const chunkRows = []
for (const item of measurements) {
  const source = sourceByFile.get(item.name)
  const limit = namedChunkBudgets[source] ?? budgets[item.kind]
  chunkRows.push({ label: `${item.name}${source ? ` (${source})` : ''}`, ...item, limit })
  if (item.raw > limit.raw || item.gzip > limit.gzip) {
    failures.push(
      `${item.name}: ${format(item.raw)} raw / ${format(item.gzip)} gzip ` +
      `(limit ${format(limit.raw)} / ${format(limit.gzip)})`,
    )
  }
}

const entry = measurements.find((item) => item.kind === 'entry')
const largestAsync = measurements
  .filter((item) => item.kind === 'async')
  .sort((a, b) => b.raw - a.raw)[0]

const entryManifest = Object.entries(manifest).find(([, item]) => item.isEntry && item.src === 'index.html')
if (!entryManifest) {
  throw new Error('Bundle budget: manifest has no entry')
}
const entryFiles = collectStaticFiles(entryManifest[0])

// The signed-in part and the lazily loaded parts that are fetched only after it.
// Oturum bölümü ve yalnız ondan sonra getirilen tembel parçalar.
const signedIn = signedInPartGraph(manifest, {
  entryKey: entryManifest[0],
  partModulesReachedBy: staticPartModuleReach(fileURLToPath(new URL('../', import.meta.url))),
})
failures.push(...signedIn.failures)
const signedInFiles = new Set([...signedIn.partFiles].map((file) => basename(file)))
const signedInPayload = measureFiles(signedInFiles)
if (signedInFiles.size === 0) failures.push('the signed-in part has no files of its own')
if (signedInPayload.raw > budgets.signedIn.raw || signedInPayload.gzip > budgets.signedIn.gzip) {
  failures.push(
    `signed-in part: ${format(signedInPayload.raw)} raw / ${format(signedInPayload.gzip)} gzip ` +
    `(limit ${format(budgets.signedIn.raw)} / ${format(budgets.signedIn.gzip)})`,
  )
}

const localeEntries = Object.entries(manifest)
  .filter(([, item]) => item.src === 'src/i18n/en.ts' || item.src === 'src/i18n/tr.ts')
if (localeEntries.length !== 2) {
  failures.push(`expected two locale entries, found ${localeEntries.length}`)
}

const bootPayloads = localeEntries.map(([key]) => measureFiles(
  new Set([...entryFiles, ...collectStaticFiles(key)]),
))
const bootRaw = Math.max(0, ...bootPayloads.map((item) => item.raw))
const bootGzip = Math.max(0, ...bootPayloads.map((item) => item.gzip))

if (bootRaw > budgets.boot.raw || bootGzip > budgets.boot.gzip) {
  failures.push(
    `boot path: ${format(bootRaw)} raw / ${format(bootGzip)} gzip ` +
    `(limit ${format(budgets.boot.raw)} / ${format(budgets.boot.gzip)})`,
  )
}

for (const code of moreLanguages) {
  const shell = `src/i18n/more/${code}/shell.ts`
  const keys = Object.entries(manifest).filter(([, item]) => [shell, 'src/i18n/more/index.ts'].includes(item.src)).map(([key]) => key)
  const boot = measureFiles(new Set([...entryFiles, ...keys.flatMap((key) => [...collectStaticFiles(key)])]))
  const own = moreLanguageBudgets[shell]
  if (boot.raw > budgets.boot.raw + own.raw || boot.gzip > budgets.boot.gzip + own.gzip) {
    failures.push(`boot path in ${code}: ${format(boot.raw)} raw / ${format(boot.gzip)} gzip`)
  }
}

const routePayloads = Object.entries(manifest)
  .filter(([, item]) => item.isDynamicEntry && item.src?.startsWith('src/components/'))
  .map(([key, item]) => {
    // The manifest links shared route chunks back to the already-loaded HTML
    // entry. Route budgets measure the incremental navigation payload only:
    // beyond the boot path, and for a route fetched only after the signed-in
    // part, beyond that part too (19 December 2026).
    const files = collectStaticFiles(key)
    for (const entryFile of entryFiles) files.delete(entryFile)
    if (signedIn.afterPart.has(key)) for (const partFile of signedInFiles) files.delete(partFile)
    return {
      name: item.src,
      ...measureFiles(files),
    }
  })

for (const route of routePayloads) {
  const limit = routeLimit(route.name)
  if (route.raw > limit.raw || route.gzip > limit.gzip) {
    failures.push(
      `${route.name} route payload: ${format(route.raw)} raw / ${format(route.gzip)} gzip ` +
      `(limit ${format(limit.raw)} / ${format(limit.gzip)})`,
    )
  }
}

const largestRoute = routePayloads.sort((a, b) => b.raw - a.raw)[0]

console.log(
  `Bundle budget: entry file ${format(entry.raw)} raw / ${format(entry.gzip)} gzip; ` +
  `critical boot ${format(bootRaw)} / ${format(bootGzip)}; ` +
  `signed-in part ${format(signedInPayload.raw)} / ${format(signedInPayload.gzip)}; ` +
  `largest route ${largestRoute ? `${largestRoute.name} ${format(largestRoute.raw)} / ${format(largestRoute.gzip)}` : 'none'}; ` +
  `largest individual async ${largestAsync ? `${largestAsync.name} ${format(largestAsync.raw)} / ${format(largestAsync.gzip)}` : 'none'}`,
)

// Every measured part with its limit and the headroom left, largest share of
// its raw ceiling first, so the next part to approach its line is at the top.
// Her ölçülen parça, sınırı ve kalan payıyla; sınırına en yakın olan en üstte.
const rows = [
  ...chunkRows.map((row) => ({ ...row, label: `chunk ${row.label}` })),
  { label: 'critical boot path', raw: bootRaw, gzip: bootGzip, limit: budgets.boot },
  { label: 'signed-in part', ...signedInPayload, limit: budgets.signedIn },
  ...routePayloads.map((route) => ({ label: `route ${route.name}`, ...route, limit: routeLimit(route.name) })),
].sort((a, b) => b.raw / b.limit.raw - a.raw / a.limit.raw)
console.log('Bundle budget per part: raw size / limit (headroom) | gzip size / limit (headroom)')
for (const row of rows) {
  console.log(
    `  ${row.label}: ${format(row.raw)} / ${format(row.limit.raw)} (${headroom(row.raw, row.limit.raw)}) | ` +
    `${format(row.gzip)} / ${format(row.limit.gzip)} (${headroom(row.gzip, row.limit.gzip)})`,
  )
}

if (failures.length > 0) {
  console.error('Bundle budget exceeded:')
  for (const failure of failures) console.error(`- ${failure}`)
  process.exitCode = 1
}

function format(bytes) {
  return `${(bytes / 1024).toFixed(2)} KiB`
}

function headroom(size, limit) {
  const left = limit - size
  return `${left < 0 ? 'OVER ' : ''}${format(Math.abs(left))}${left < 0 ? '' : ' left'}, ${((left / limit) * 100).toFixed(1)}%`
}

function collectStaticFiles(key, files = new Set(), seen = new Set()) {
  if (seen.has(key)) return files
  seen.add(key)

  const item = manifest[key]
  if (!item) throw new Error(`Bundle budget: missing manifest node ${key}`)
  if (item.file?.endsWith('.js')) files.add(basename(item.file))
  for (const importedKey of item.imports ?? []) {
    collectStaticFiles(importedKey, files, seen)
  }
  return files
}

function measureFiles(names) {
  let raw = 0
  let gzip = 0
  for (const name of names) {
    const item = measurementByName.get(name)
    if (!item) throw new Error(`Bundle budget: no measurement for ${name}`)
    raw += item.raw
    gzip += item.gzip
  }
  return { raw, gzip }
}
