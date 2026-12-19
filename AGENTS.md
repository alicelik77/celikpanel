# Project instructions

## Owner-controlled infrastructure independent of the panel - 2026-09-12

CelikPanel acts as the server owner's operator, not the owner of the services.
The owner must be able to configure and operate infrastructure without CelikPanel.
Panel outage, license loss, or removal of the panel and its management agent must
not stop or remove hosted workloads, DNS, mail, databases, scheduled jobs or
certificate renewal. Use native service configuration, standard protocols and
independent service lifecycles. Optional panel automation is separate from service
operation. Detect owner configuration changes rather than silently overwrite them.

Do not require a remote CelikPanel or its HTTPS API merely to configure standard
primary/secondary DNS transfer. Distinguish replication from optional authorized
remote record-management automation. Audit and resolve existing dependencies
before claiming safe panel removal or independent operation is implemented.

This product requirement does not authorize assistant-side live configuration,
panel removal, or bypassing user-only installed-panel updates. See D-022 in
docs/DECISIONS.md.

## Installed panel updates — user instruction, 2026-09-10

Never update an installed CelikPanel instance on the user's behalf. This applies
to Boston, Frankfurt, and all other installed panels. The user must initiate
the update themselves from CelikPanel's own update interface.

Do not start updates through SSH, scripts, systemd units, APIs, browser
automation, or any other indirect path. Publishing a release and installing it
on an existing server are separate actions. A request to continue, prepare, or
publish a release does not authorize updating installed panels.

You may prepare code, test it, and publish releases when authorized. After the
user updates a panel, you may verify the result read-only. Any older deployment
permission in runbooks or session notes does not override this instruction.

Kurulu CelikPanel örneklerini kullanıcı adına kesinlikle güncelleme. Boston,
Frankfurt ve diğer kurulu panellerde güncellemeyi kullanıcı, panelin kendi
güncelleme arayüzünden bizzat başlatır. SSH, script, systemd, API veya tarayıcı
otomasyonu ile güncelleme başlatma. “Devam” ya da sürüm yayımlama izni, kurulu
panelleri güncelleme izni değildir. Kullanıcının yaptığı güncellemeyi salt-okur
kontrollerle doğrulayabilirsin. Eski dağıtım talimatları bu kuralı geçersiz kılamaz.

## Approved server setup direction

Before changing activation routing, first-run setup, purpose profiles, or DNS
prerequisites, read docs/SERVER-SETUP-PLAN.md and D-021 in docs/DECISIONS.md.
The user approved that direction on 2026-09-10. It supersedes D-009's blanket
local-DNS requirement as a product decision; the explicit modes and backend
safeguards must be implemented before changing current enforcement. The plan is
not a statement of shipped capability. Preserve existing installations and the
user-only panel update rule above.

## Remote DNS source implementation authorization

On 2026-09-11 the user explicitly approved the separately requested remote DNS
connector implementation and local tests: see docs/REMOTE-DNS-AUTHORIZATION.md.
Earlier automatic-review permission rejections are resolved by this user reply.
Continue that scoped work without asking for the same permission again. The
installed-panel update restriction above remains binding.

## Actionable guidance for every operation — user requirement, 2026-09-13

Every program, service, runtime and integration must show actionable progress,
waiting, failure and recovery guidance. Put the current reason, who must act,
the concrete next action and how work resumes before long step lists. Distinguish
verified failure, unmet prerequisite and unknown result; preserve known failures
while reconciling the exact operation. Include supported license, credential,
permission and external-provider states. Never expose secrets or start duplicate
mutations from polling. Read D-024 and docs/OPERATION-GUIDANCE.md before adding or
changing lifecycle flows. This is a product-wide requirement, not a claim that
all adapters are implemented or audited. Owner independence and user-only panel
updates remain unchanged.

Her program, hizmet, çalışma ortamı ve entegrasyon; ilerleme, bekleme, hata ve
kurtarmada uygulanabilir yönlendirme göstermelidir. Mevcut neden, kimin işlem
yapacağı, somut sonraki eylem ve nasıl devam edileceği uzun listelerden önce gelir.
Doğrulanmış hata, eksik önkoşul ve bilinmeyen sonuç ayrılır; tam işlem sonucu
uzlaştırılırken bilinen hatalar korunur. Desteklenen lisans, kimlik bilgisi, yetki
ve dış sağlayıcı durumları kapsanır. Gizli bilgi gösterilmez; durum sorgusu ikinci
bir değişiklik işlemi başlatamaz. Yaşam döngüsü akışlarını değiştirmeden önce
D-024 ve docs/OPERATION-GUIDANCE.tr.md okunur. Bu ürün geneli gereksinimidir;
bütün adaptörlerin uygulandığı veya incelendiği iddiası değildir. Sunucu sahibinin
bağımsızlığı ve paneli yalnız kullanıcının güncellemesi kuralları değişmez.

## User-operated recovery first — 2026-09-13

For problems on installed servers, use the same recovery path available to an
ordinary server owner. Prefer the user operating CelikPanel's own interface.
If the interface cannot resolve the issue, give the user short, understandable
terminal commands after establishing what they do and why they are appropriate.
Only when that route would be long or complex may assistant-side direct recovery
be considered as the last resort; explain the reason and concrete scope first.
Do not silently repair live state through SSH, scripts, APIs or database edits.
Read-only code investigation and preparation remain allowed. This recovery
preference does not authorize assistant-side installed-panel updates: the user
must still initiate every panel update from the panel's own update interface.

Kurulu sunuculardaki sorunlarda önce kullanıcının panelden uygulayabileceği yolu
seç. Panel yeterli değilse kullanıcıya kısa ve anlaşılır terminal komutları ver;
komutun etkisini ve neden uygun olduğunu önce doğrula. Bu yol uzun veya karmaşık
olacaksa doğrudan müdahaleyi son seçenek olarak değerlendir; gerekçeyi ve somut
kapsamı önce açıkla. Canlı durumu kullanıcıdan gizli biçimde SSH, script, API veya
veritabanı düzenlemesiyle düzeltme. Kodun salt-okur incelenmesi ve hazırlık
serbesttir. Panel güncellemesini her durumda kullanıcı panelin kendi güncelleme
arayüzünden başlatır; bu kurtarma tercihi o kuralı değiştirmez.

## Constitutional resilience audit — user direction, 2026-09-14

Before changing lifecycle, persisted evidence, access gates, recovery or native
service ownership, read the constitution in ROADMAP.md, D-025 and
docs/RESILIENCE-CONTRACT.md. Name the affected invariant/P0 item, schema or
version transition, recovery behavior and evidence in the PR. Keep unresolved
acceptance items open; component tests alone do not establish complete native
update/automatic-rollback resilience. Incident corrections must record their
scope and remaining gaps rather than claim the foundation finished.

The owner asked for structural correction rather than continuing isolated
patches. This direction does not authorize live configuration, panel removal,
license-policy changes or assistant-initiated installed-panel updates. Preserve
the owner-operated recovery and installed-update rules above.

Yaşam döngüsü, kalıcı kanıt, erişim kapıları, kurtarma veya yerel hizmet sahipliği
değiştirilmeden önce ROADMAP.tr.md anayasası, D-025 ve
docs/RESILIENCE-CONTRACT.tr.md okunur. PR'da etkilenen ilke/P0 işi, şema veya
sürüm geçişi, kurtarma davranışı ve kanıt belirtilir. Açık kabul işleri açık kalır;
bileşen testleri tam gerçek sistem güncelleme/otomatik geri alma dayanıklılığını
kanıtlamaz. Olay düzeltmesi kapsamını ve kalan açığı kaydeder; temeli bitmiş saymaz.
Bu yön canlı yapılandırma, panel kaldırma, lisans politikası değişikliği veya
asistanın kurulu paneli güncellemesi izni değildir. Yukarıdaki kullanıcı kurtarma
ve kurulu panel güncelleme kuralları korunur.

## Paid yearly licences — owner approval, 14 November 2026

The owner approved the paid yearly licence direction in D-047 (docs/DECISIONS.md) for
design and for implementation in small releases. Before touching licence states, the
licence gate, the licence file format or `portal-membership/`, read D-047 and
docs/LICENCE-SUBSCRIPTION-DESIGN.md. A lapsed, unverifiable or unpaid licence never
stops hosted workloads. Changed by the owner on 23 November 2026 ("lisans yoksa panel
çalışmaz. sunucu çalışır bizi ilgilendirmez"; the earlier "and never blocks security
actions" was his approval of 14 November): without a licence the panel's own screens,
security screens included, are closed until a licence is entered again, and the server's
owner does such work on the server itself; entering or renewing a licence and installing
the panel's own updates stay possible. The owner chose Stripe as the first payment method
on 23 November 2026 (D-047's amendment of that date). This does not authorize contacting
the live licence service, changing the live portal, or updating installed panels from the
assistant's side.

Sahip, ücretli yıllık lisans yönünü D-047'de (docs/DECISIONS.tr.md) tasarım ve küçük
sürümlerle uygulama için onayladı. Lisans durumlarına, lisans kapısına, lisans dosyası
biçimine ya da `portal-membership/` dizinine dokunmadan önce D-047 ve
docs/LICENCE-SUBSCRIPTION-DESIGN.md okunur. Süresi biten, doğrulanamayan ya da ödenmeyen
lisans barındırılan hizmetleri asla durdurmaz. Sahip 23 Kasım 2026'da değiştirdi ("lisans
yoksa panel çalışmaz. sunucu çalışır bizi ilgilendirmez"; önceki "ve güvenlik işlemlerini
asla engellemez" ifadesi onun 14 Kasım onayıydı): lisans yokken panelin kendi ekranları,
güvenlik ekranları dahil, yeniden lisans girilene kadar kapalıdır; bu işleri sunucunun
sahibi sunucunun kendisinde yapar. Lisans girmek ya da yenilemek ve panelin kendi
güncellemelerini kurmak açık kalır. Sahip 23 Kasım 2026'da ilk ödeme yöntemi olarak
Stripe'ı seçti (D-047'nin o tarihli değişikliği). Bu onay canlı lisans hizmetine
bağlanmaya, canlı portalı değiştirmeye ya da kurulu panelleri asistan tarafından
güncellemeye izin vermez.

## CelikDBManager in place of the PHP database tools — owner decision, 5 December 2026

The owner decided on 5 December 2026 ("iki PHP veritabanı aracının yerine CelikDBManager'ı
koy"; "betanın içine koy") that the first beta carries CelikDBManager in place of
phpMyAdmin and phpPgAdmin. D-050 (docs/DECISIONS.md) records it and
docs/DBMANAGER-JOIN-DESIGN.md holds the design. Read both before touching the database
tools' door, the pass that opens a tool, the tool's units and sandbox, its delivery inside
the release archive, or the PHP tools' offer and removal. The design is not a statement of
shipped capability; its slices ship one at a time, each as a security lane with two
independent reviews and a check on real systems. Changed by the owner on 13 December 2026
("az bir düzeltme tamamlayıp uzun denemeler çok vakit kaybettiriyor. bence betaya kadarki
her işi tamamlayıp deneme yapalım"): the slices that remain are no longer released one at
a time, each after its own long check on real systems. Each still gets its two independent
reviews, and a short check in a real browser on one system when it is built; all work up
to the first beta is then checked together, once, on Debian and Ubuntu, and none of it is
published before that check passes. On a server that has the PHP tools
nothing is removed silently: removal is offered on the screen and is the server owner's
action. CelikDBManager is a separate project with its own repository: its files are
read-only from here, and what the join needs from it is the list in the design. This
decision does not authorize live configuration, changes to the other project, or
assistant-side updates of installed panels.

Sahip 5 Aralık 2026'da ("iki PHP veritabanı aracının yerine CelikDBManager'ı koy";
"betanın içine koy") ilk betanın phpMyAdmin ve phpPgAdmin yerine CelikDBManager'ı
taşımasına karar verdi. Karar D-050'dedir (docs/DECISIONS.tr.md), tasarım
docs/DBMANAGER-JOIN-DESIGN.md dosyasındadır. Veritabanı araçlarının kapısına, aracı açan
geçiş iznine, aracın birimlerine ve kum havuzuna, sürüm arşivi içindeki teslimine ya da
PHP araçlarının sunulmasına ve kaldırılmasına dokunmadan önce ikisi de okunur. Tasarım,
yayımlanmış bir yetenek beyanı değildir; dilimleri birer birer, her biri iki bağımsız
inceleme ve gerçek sistem denemesiyle bir güvenlik işi olarak çıkar. Sahip 13 Aralık
2026'da değiştirdi ("az bir düzeltme tamamlayıp uzun denemeler çok vakit kaybettiriyor.
bence betaya kadarki her işi tamamlayıp deneme yapalım"): kalan dilimler artık birer birer,
her biri kendi uzun gerçek sistem denemesinden sonra yayımlanmaz. Her biri yine iki
bağımsız inceleme alır ve yapıldığında tek sistemde, gerçek tarayıcıda kısa bir denemeden
geçer; ilk betaya kadarki bütün işler sonra birlikte, bir kez, Debian ve Ubuntu'da denenir
ve bu deneme geçmeden hiçbiri yayımlanmaz. PHP araçları kurulu
bir sunucuda hiçbir şey sessizce kaldırılmaz: kaldırma ekranda önerilir ve sunucu
sahibinin işlemidir. CelikDBManager kendi deposu olan ayrı bir projedir: dosyaları buradan
salt-okurdur; birleşimin ondan beklediği, tasarımdaki listedir. Bu karar canlı
yapılandırmaya, öteki projeyi değiştirmeye ya da kurulu panelleri asistan tarafından
güncellemeye izin vermez.

## Every listed component is installable; Exim and Apache — owner decision, 19 December 2026

The owner decided on 19 December 2026 ("hepsini kurabilmeliyim. çakışan bir durumda kuramam
sadece"; "exim ve apache yi kurulabilir yap") that a program listed in Components can be installed
from the panel, and that only a real conflict closes a row. D-055 (docs/DECISIONS.md) records it.
Read it before touching the component catalogue's install closure, the mail server or web server
seams, or the Exim and Apache rows. Never add a row for a program the panel cannot install and
manage; never open Exim or Apache as a package-only install: each stays closed in the code until its
whole work is in `main` and checked on real systems. A slice that touches authentication, relaying,
TLS, isolation between customers or anything reachable from the internet is a security lane with
two independent reviews and a check on a real system. This decision does not authorize live
configuration or assistant-side updates of installed panels.

Sahip 19 Aralık 2026'da ("hepsini kurabilmeliyim. çakışan bir durumda kuramam sadece"; "exim ve
apache yi kurulabilir yap") Bileşenler'de listelenen her programın panelden kurulabileceğine ve bir
satırı yalnız gerçek bir çakışmanın kapatacağına karar verdi. Karar D-055'tedir
(docs/DECISIONS.tr.md). Bileşen kataloğunun kurulum kapatmasına, posta sunucusu ya da web sunucusu
ayrımına, Exim ve Apache satırlarına dokunmadan önce okunur. Panelin kurup yönetemediği bir program
için satır eklenmez; Exim ve Apache yalnızca paket kuran bir düğme olarak açılmaz: her biri, bütün
işi `main`'e girip gerçek sistemlerde denenene kadar kodda kapalı kalır. Kimlik doğrulamaya, posta
aktarmaya, TLS'e, müşteriler arası yalıtıma ya da internetten erişilebilen bir şeye dokunan dilim,
iki bağımsız inceleme ve gerçek sistem denemesiyle bir güvenlik işidir. Bu karar canlı
yapılandırmaya ya da kurulu panellerin asistan tarafından güncellenmesine izin vermez.

The owner amended D-055 on 19 December 2026 (see its amendment): on a server that came with Exim,
the first setup asks which mail server to use, Postfix recommended; choosing it removes Exim only as
the owner's confirmed action on the screen, after what is deleted is shown.
Apache under CelikPanel never reads `.htaccess`; the panel reads a site's `.htaccess`, checks every
line and applies the harmless ones itself (D-055's amendment of 19 December 2026); that work must be
in `main` and checked before Apache's row opens.
Changed by the owner on 19 December 2026 ("evet apache'yi önce siteler için aç"): Apache's row opens
first for websites (static and PHP sites, site settings, the panel's reading of `.htaccess`,
certificates) once that part and the reviews' list of what must be closed first are in `main` and
checked on real systems; applications behind the web server and webmail follow on Apache servers
later and are refused there with a stated reason until then. Exim stays closed until its whole work
is in `main` and checked.

Sahip 19 Aralık 2026'da D-055'i değiştirdi (değişikliğine bakın): Exim ile gelen bir sunucuda ilk
kurulum hangi posta sunucusunun kullanılacağını sorar, önerilen Postfix'tir; seçilirse Exim yalnız
neyin silineceği gösterildikten sonra sahibin ekrandaki onayıyla kaldırılır.
CelikPanel'in yönettiği Apache `.htaccess` okumaz; bir sitenin `.htaccess` dosyasını panel okur, her
satırı denetler ve zararsız olanları kendisi uygular (D-055'in 19 Aralık 2026 değişikliği); bu iş,
Apache'nin satırı açılmadan önce `main`'de olmalı ve denenmiş olmalıdır.
Sahip 19 Aralık 2026'da değiştirdi ("evet apache'yi önce siteler için aç"): Apache'nin satırı önce web
siteleri için açılır (düz ve PHP siteler, site ayarları, panelin `.htaccess` okuması, sertifikalar);
bu kısım ve incelemelerin önce kapanması gerekenler listesi `main`'e girip gerçek sistemlerde
denendiğinde. Web sunucusunun arkasındaki uygulamalar ve web postası Apache sunucularında sonra gelir;
o zamana kadar orada nedeni belirtilerek reddedilir. Exim, bütün işi `main`'e girip denenene kadar
kapalı kalır.

## Every service is replaceable — owner direction, 19 December 2026

The owner directed on 19 December 2026 ("Sistemdeki her servisin alternatifi olabilir. hiçbirşey
vazgeçilmez değildir. ... Bunu unutma."; "bizim felsefemiz özgürlük") that no program the panel manages is indispensable. D-056
(docs/DECISIONS.md) records it. Read it before adding or changing a feature that configures a
service. A feature says what the panel wants; one place per role turns that into the installed
program's native configuration; new code never writes one program's files or runs its commands from
the feature's own code. What exists is not rewritten at once: a role gets its one place when it is
touched or when a second program is wanted. This direction is not a statement of shipped capability
and does not authorize live configuration or assistant-side updates of installed panels.

Sahip 19 Aralık 2026'da ("Sistemdeki her servisin alternatifi olabilir. hiçbirşey vazgeçilmez
değildir. ... Bunu unutma."; "bizim felsefemiz özgürlük") panelin yönettiği hiçbir programın vazgeçilmez olmadığını bildirdi.
Karar D-056'dadır (docs/DECISIONS.tr.md). Bir hizmeti yapılandıran özellik eklenmeden ya da
değiştirilmeden önce okunur. Özellik panelin ne istediğini söyler; her görev için tek bir yer bunu
kurulu programın kendi yapılandırmasına çevirir; yeni kod, özelliğin kendi kodundan tek bir programın
dosyalarını yazmaz, komutlarını çalıştırmaz. Var olan kod bir anda yeniden yazılmaz: bir görev tek
yerine, ona dokunulduğunda ya da ikinci bir program istendiğinde kavuşur. Bu yön yayımlanmış bir
yetenek beyanı değildir; canlı yapılandırmaya ya da kurulu panellerin asistan tarafından
güncellenmesine izin vermez.
