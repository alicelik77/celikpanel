# Üyelik ve yıllık sunucu lisansı

*Güncel politika uyumu: 30 Ekim 2026 (yedi günlük çevrimdışı süre, D-039) · [English](MEMBERSHIP_LICENSING.md) · D-025*

Bu belge yıllık lisans süresini, erişim doğrulama aralığını (D-039'dan beri
çevrimdışı yedi gün; sahip 2026-10-29'da onayladı) ve geçmiş davranışı ayırır.
Mevcut kodu ve gereken kurtarma çalışmalarını kaydeder; kurulu bir panelin
güncellenmesine izin vermez.

Onaylanan ürün modeli: tek CelikPanel ürünü, mevcut dört yetki rolü ve panel
yöneticilerinden bağımsız bir celikpanel.net üye hesabı. Başlangıçta doğrulanmış
bir üye ücretsiz sunucu lisansları oluşturabilir. Her lisans, doğrulanmış tek bir
genel sunucu IP adresine bağlanır ve oluşturulduğu tarihten itibaren bir takvim
yılı geçerlidir. Önceden etkinleştirilmiş lisansların verilmiş bitiş tarihleri
korunur; eski, etkinleştirilmemiş lisanslara mevcut veriyi koruyan geçiş sırasında
oluşturulma tarihinden bir takvim yılı sonrası atanır. Etkinleştirmeyi yeniden
denemek özgün süreyi korur. Sunucu taşıma işlemi süreyi korur ve üyenin parolasını
gerektirir. Henüz ödeme veya otomatik faturalama yoktur.

Merkezi hizmet, mevcut portal sunucusunda PHP 8.3/PDO SQLite kullanır.
Veritabanı, oturumlar ve Ed25519 lisans imzalama sırrı hem httpdocs dışında hem de
atomik web sitesi sürümlerinden ayrı tutulur. Her portal sarmalayıcısı, değişmez
bir özel uygulama sürümünü kaynak manifestosunun özetiyle sabitler; böylece web
sitesini geri almak önceki uygulama sürümünü de seçer. Desteklenen portal yayım
aracından önce deploy/stage-membership.py ile hazırlık yapılır; özel durum
verileri portal arşivine hiçbir zaman eklenmez. Sürüm imzalama ve lisans imzalama
anahtarları ayrıdır. İstemciler imzalı yetki belgeleri alır; veritabanına erişmez.
E-posta, yapılandırılmış ve kimlik doğrulaması kullanan SMTP taşımasıyla gönderilir.
Doğrulama ve parola sıfırlama belirteçleri kısa ömürlü ve tek kullanımlıktır;
özetleri saklanır ve erişim URL'lerine hiçbir zaman yazılmaz.

Üye arayüzü: kayıt, e-posta doğrulama, oturum açma, parola sıfırlama, lisans
listesi, lisans oluşturma, anahtar kopyalama, yenileme ve sunucu bağını kaldırma.
Portalın mevcut lacivert/beyaz tipografisi korunur; Türkçe ve İngilizce sunulur.
Lisans anahtarları, sahibinin parolası doğrulandıktan sonra yeniden gösterilebilir.
Saklanan özetler etkinleştirmeyi doğrular; kimlik doğrulamalı secretbox şifrelemesi
anahtarın yeniden gösterilmesini sağlar. Saklama anahtarı, özel lisans imzalama
sırrından ayrı bir kullanım alanı için türetilir. İmzalama sırrı değiştirilirken
eski sır kullanımdan kaldırılmadan önce mevcut anahtarlar yeniden şifrelenmelidir.
Yalnız özeti saklanmış eski anahtarlar yeniden oluşturulamaz: geçerli bir
etkinleştirme sırasında verilen anahtar saklanır veya sahibi mevcut anahtarını
değiştirmeden açıkça kaydedebilir. Panel kimlik bilgileri müşterinin sunucusunda
kalır ve oluşturulmaları hâlâ terminalden yapılır.

Lisans doğrulaması, panel kimlik doğrulamasından ayrıdır. Kurucu, lisansı ekrana
yazdırmadan ve komut satırı argümanlarına koymadan ister. Kuruluma devam edilmeden
önce etkinleştirme kaydedilir; kesintiye uğrayan kurulum aynı kimliği ve yetki
belgesini yeniden kullanır. Panel yöneticileri Ayarlar'dan etkinleştirme ve
yenileme yapabilir. Güncel HTTP erişim kontrolü, aşağıda tam olarak listelenen
kurtarma istisnalarıyla birlikte dört rolün tamamında normal panel yönetimine
uygulanır. Yalnız yeni kaynak oluşturmaya ilişkin eski açıklamalar ve geniş bakım
istisnaları geçmiş davranışı anlatır; güncel API sözleşmesi değildir. Merkezi
hizmet kesildiğinde mevcut imzalı kayıt korunur; kesinti bu kaydın fiilî erişim
son tarihini uzatamaz (son başarılı kontrolden en çok yedi gün sonra, hiçbir zaman
yıllık bitişten sonra değil).

Sunucu taşıma, anahtar değiştirme ve lisans kaldırma eski bağı merkezi olarak
geçersiz kılar; panel bunu bir sonraki kontrolünde, kullanımdayken yaklaşık saatte
bir öğrenir. Önbellekteki imzalı kayıtlar yalnız aşağıda açıklanan fiilî erişim son
tarihine kadar kullanılabilir. Yıllık süre hâlâ geçerliyken bu son tarih aşılmışsa
doğrulama hizmetine erişilememesi `offline_ended` (ya da aşağıdaki `clock_behind`)
nedeniyle `verification_unavailable` durumunu oluşturur. Erişim uç noktası bu
nedenle birlikte `can_use_panel=false` yanıtı verir; tarayıcı kurtarma ekranında
nedeni, kimin ne yapacağını gösterir ve etkinleştirme sayfasına yönlenmez. Bu HTTP
erişim kontrolü mevcut iş yüklerini durdurmaz.

Yayımdan önce: etkinleştirme, taşıma ve yenileme işlemlerinin atomikliğini;
kimlik doğrulama, CSRF ve belirteçlerin kötüye kullanımını; imzalı yetki belgesini
ve sunucu bağını; kaynak oluşturma uç noktalarının kapsamını; kesintiye uğramış
kurulumu ve rollerin ayrılığını doğrulayan testler gerekir. Ayrıca masaüstü ve
mobilde Türkçe/İngilizce için sınırları belirli bir tarayıcı incelemesi ve bir
düzeltme turu yapılır. Üretimde e-posta teslimi ve PHP web işleyicisinin
çalışabilirliği açıkça doğrulanmalıdır; CLI PHP'nin bulunması web işleyicisinin
çalıştığını tek başına kanıtlamaz.

## Güncel uygulanan erişim politikası

Kaynaklar: [lisans yöneticisi](../internal/licensing/license.go),
[panel erişim kontrolü ve istisnaları](../cmd/panel/license.go) ve
[tarayıcı erişim kontrolü](../web/src/components/LicenseOnboarding.tsx).
Yıllık lisans süresi ile bu erişim doğrulama aralığı ayrıdır:

| Karar | Güncel uygulama |
|---|---|
| Fiilî yetkilendirme son tarihi | Yıllık bitiş tarihi, imzalı `offline_until` ve `issued_at + 7 gün` değerlerinin en erken olanı. Hizmet `offline_until = min(şimdi + 7 gün, bitiş)` imzalar. D-039 öncesi hizmetin kaydı (`offline_until = issued_at + 60 sn`) tam o bir dakikayı korur. |
| Olağan yenilemenin yapılabileceği zaman | İmzalı `refresh_after` (hizmet: `şimdi + 1 saat`) ile `issued_at + 1 saat` değerlerinin erken olanından, sunucuya özgü belirlenimci sapmayla beşte bire kadar önce (48–60 dakika). Yalnız kimliği doğrulanmış kullanım tetikler; boştaki kurulumu sorgulayan sunucu zamanlayıcısı yoktur. Eşzamanlı istekler tek yenilemeyi paylaşır. |
| Zamanı gelen yenilemede isteğin beklemesi | Yönetimi artık açmayan kayıt ortak yenilemeyi bekler. Hâlâ geçerli kayıt en çok 3 saniye bekler, sonra istek o kayıtla devam eder ve yenileme arka planda biter; erişilebilen hizmetin reddi bu yüzden onu saptayan isteğe uygulanır. |
| Başarısız yenilemeyi yeniden deneme | Kayıt geçerliyken 1, 2, 4, 8, 16, sonra 30 dakika (her biri sunucuya göre beşte bire kadar kısalır) ve hiçbir zaman kaydın geçersizleşeceği andan sonra değil. Geçersizleştikten sonra kullanımda 30 saniyede bir. Yöneticinin "Tekrar kontrol et" isteği beklemeyi atlar; imza veya bağ doğrulamasını atlamaz. |
| Açık ret | Yenilemede `invalid_license`, `invalid_activation`, `license_in_use` veya `license_expired` hemen kalıcı kaydedilir (`rejected`) ve çevrimdışı süre içinde de dışında da yönetimi hemen kapatır. |
| Saat güvenliği | `issued_at` hizmetin saatidir. Sunucu saati `issued_at`'tan 5 dakikadan fazla önceyse, kayıtla saklanan en yüksek saat okumasının (`seen_at`, yerel, imzasız) 5 dakikadan fazla altındaysa ya da panel çalışırken geri alındıysa (duvar saati ile monoton zaman karşılaştırılır) bir kontrol başarılı olana kadar `clock_behind` nedeniyle `verification_unavailable` olur; erişilebilen hizmete hemen sorulur. Bu saatten 5 dakikadan fazla sonra tarihli yeni yanıt `clock_behind` kontrol sonucuyla reddedilir. |
| HTTP yenileme süresi sınırı | Lisans istemcisinin zaman aşımı 15 saniyedir; ortak arka plan yenilemesi 20 saniyeyle sınırlıdır. |
| Eksik, süresi dolmuş, reddedilmiş veya doğrulanamayan yetki belgesi | Normal yönetim reddedilir. Erişim uç noktası durum, gözlem ve `verification_unavailable` için neden ile `can_use_panel=false` yanıtı verir. Lisans sayfası (`/api/v1/panel/license`, yöneticiler) ayrıca `check` (son başarısız deneme: `unreachable`, `rate_limited`, `invalid_answer`, `clock_behind`), `offline_for_seconds` ve `verified_seconds_ago` bildirir. |
| Tarayıcı davranışı | Başarısız bir erişim isteğinde yalnız aynı kullanıcı için hâlâ geçerli olan karar, son tarihi uzatılmadan korunur. Bilinmeyen erişim durumunda bağlantıyı kurtarma görünümü gösterilir; sunucunun reddi veya `license_required` yanıtı yönetimi kilitler. |

Kimlik doğrulaması gerektiren güncel istisnalar bilinçli olarak dardır. Rol,
sahiplik ve yöntem kontrollerinin tamamı uygulanmaya devam eder:

- Oturum kimliği ve erişim durumu okumaları; çıkış yapma, parola değiştirme ve
  başka kullanıcı adına açılan oturumu sonlandırma kullanılabilir.
- Lisans okumaları, etkinleştirme ve yenileme yöneticiler için kullanılabilir.
- Yöneticiler panel sürümünü, güncelleme denetimini ve durumunu, ayrıca sunucunun
  değişiklik işlemine hazır olup olmadığını okuyabilir; imzalı güncellemenin
  başlatma ve vazgeçme uç noktalarını kullanabilir. Sürüme güven, işlem kimliği
  ve değişiklik işlemine kabul kontrolleri uygulanmaya devam eder. Kurulu paneldeki
  her güncellemeyi kullanıcı panel arayüzünden başlatmalıdır; API'nin bu yeteneği
  sunması, asistanın güncellemeyi kurmasına izin vermez.

Bu istisnalar, yetki belgesi yönetime izin veremediğinde yedekleme, silme, hizmet
yapılandırması veya diğer bakım işlemlerine **genel panel erişimi sağlamaz**.
Mevcut yerel iş yükleri ve bağımsız zamanlamaları bu HTTP lisans kontrolüyle
durdurulmaz. Yönetim programları kaldırıldıktan sonra tam çalışabilirlik ise
ayrı ve henüz tamamlanmamış bir
[sunucu sahibinin bağımsızlığı gereksinimidir](OWNER-INDEPENDENCE.tr.md).

Fiilî son tarihten sonra doğrulama hizmetine erişilememesi, yöneticide
`verification_unavailable` durumunu oluşturur; bu, yıllık lisans süresinin
dolduğunun kanıtı değildir. Bu kurulumun yenileme isteğinin açıkça reddedilmesi,
yerel imzalı kaydını geçersiz kılabilir. Yeni anahtarın yanlış yazılması, mevcut
geçerli bağı iptal etmemelidir. Yedi günlük süre çevrimdışı payın tamamıdır;
hiçbir şey onu uzatmaz.

Saatin geri alınması, açıkça: süre hizmetin `issued_at` değerine bağlıdır ve
imzalı `offline_until` ile sınırlıdır; saati ileri almak işe yaramaz, `issued_at`
öncesindeki saat reddedilir. Süre içinde saatin geri alınması panel çalışırken
saptanır; yeniden başlatmada ise `seen_at` sıklığına kadar saptanır (her başarılı
kontrolde ve her başarısız denemede yazılır; kesintide kullanımdayken en az 30
dakikada bir). Sunucunun sahibi kendi sunucusunda root'tur: eski lisans dosyasını
geri koyup saati de geri almak ya da programı değiştirmek yerel bir kontrolün
durdurabileceği şey değildir; bu D-039 öncesindeki sınırın aynısıdır, yalnız süre
bir dakika yerine yedi gündür.

## Operatör lisansı (CelikPanel'in kendi sunucuları, v0.1.0-alpha.170)

Kaynaklar: [operatör lisansı biçimi](../internal/licensing/operatorlicense/operatorlicense.go),
[panel tarafı](../internal/licensing/operator.go), [imzalama aracı](../cmd/operator-licence/main.go);
karar: D-047'nin 15 Aralık 2026 değişikliği.

| Karar | Güncel uygulama |
|---|---|
| Nedir | `/etc/celikpanel/operator-license.json`; ikinci bir Ed25519 anahtarıyla (hizmetinki değil) çevrimdışı imzalanır, tek bir sunucu kimliği içindir, bitiş tarihi veriliş tarihinden en çok 366 gün sonradır. Zarf `{"payload","signature"}`, ikisi de tek biçimli (kanonik) base64; bilinmeyen alanlar ve sondaki fazla veri reddedilir, imza çözülmüş yükü kapsar ve iddialara ancak imzadan sonra güvenilir. İddialar `format` (`celikpanel-operator-license-v1`), `product`, `license_id`, `server_id`, `holder`, `issued_at`, `expires_at`, başka hiçbir şey. İmza `celikpanel-operator-license-v1\n` ve ardından gelen yükü kapsar. |
| Dosya | Bağlantı izlenmeden açılır; root'a ait, grup ya da başkaları tarafından yazılamayan, en çok 8 KiB'lık sıradan bir dosya olmalıdır. Root yerleştirir (`root:celikpanel`, kip `0640`); panel yalnız okur. Yalnız Linux okur. |
| Anahtar | `PublicKeyHex` yanında `OperatorPublicKeyHex`. Boş, bozuk, tümü sıfır, küçük dereceli ya da hizmetin anahtarına eşitse hiçbir operatör lisansı doğrulanmaz. `make dist` bu durumda sürüm derlemeyi reddeder; sürüm denetimi imzalama aracını taşıyan bir sürüm ağacını reddeder. |
| Geçerli | `active`, `can_provision`, `kind=operator`; yöneticinin lisans sayfasında sahibi ve bitiş tarihi; etkin son tarih bitiş tarihidir. Bunun için hizmete hiç bağlanılmaz: yenileme yok, ortak uçuş yok, yeniden deneme yok; "Tekrar kontrol et" cevabını dosyadan verir; etkinleştirme tek bir cümleyle reddedilir; `license.json` ne karar için okunur ne de yazılır. |
| Saat | `issued_at` değerinden 5 dakikadan fazla önceki bir saat ya da panel çalışırken geri alınan saat, `clock_behind` nedeniyle `verification_unavailable` verir. Dosya için `seen_at` tutulmaz. |
| Bitti | Sunucudaki sıradan lisans paneli açmıyorsa `kind=operator` ile `expired`; lisans anahtarı girilebilir. Bitişten otuz gün önce lisans sayfası ve ana sayfa yeni bir dosya ister. |
| Kabul edilmedi | Hiçbir şeyi açmaz ve hiçbir şeyi değiştirmez: sıradan lisans dosya yokmuş gibi değerlendirilir. Yöneticiler kapalı bir nedenle (`malformed`, `unknown_format`, `bad_signature`, `other_server`, `no_key`, `not_regular`, `not_root_owned`, `writable`, `too_large`, `unreadable`) tek bir cümle görür; erişim yanıtı ve diğer roller bundan hiçbir şey görmez. |
| Kaldırıldı | Bir sonraki istek sıradan lisansı önceki gibi değerlendirir. |

Müşterilerin lisansları değişmez: diğer her sunucu yukarıdaki sıradan lisans
yolunda kalır. İmzalama aracı (`cmd/operator-licence`) anahtar sahibinin kendi
bilgisayarında çalışır ve bir CelikPanel sunucusunda çalışmayı reddeder.
`--dir` verilmezse anahtar dosyası programın bulunduğu klasördeyse o klasörü,
yoksa kullanıcının ev klasöründeki `celikpanel-operator-licence` klasörünü
kullanır. Ağ
kodu yoktur; Windows'ta kullandığı terminal kitaplığı (`golang.org/x/term`,
`golang.org/x/sys/windows` üzerinden) Go'nun standart ağ paketini yalnız tek
bir tür için bağlar ve bir test yalnız o tek içe aktaranı kabul eder.

## Gereken kurtarma davranışı — henüz tamamen uygulanmadı

[D-025 ve dayanıklılık sözleşmesi](RESILIENCE-CONTRACT.tr.md), türleri açıkça
ayrılmış erişim nedenleri ile kapsamları ayrı belirlenmiş, kimlik doğrulamalı
durum okuma ve kurtarma yetenekleri gerektirir. Başarısız bir gözlem farklı bir
teşhise dönüştürülmemelidir: doğrulama hizmetinin erişilemez olması, sahibin yeni
bir lisans anahtarına ihtiyacı olduğu anlamına gelmemeli; başarısız oturum sorgusu,
kimlik doğrulanmadığını kesinleştiren bir yanıt olarak ele alınmamalıdır.

Güncel mantıksal erişim yanıtı ve ortak `license_required` reddi, bu ayrımı ön yüz
ile arka uç arasında korumaz. Normal Agent'tan ve aday sürümün başlamasından
bağımsız, kimlik doğrulamalı bir kurtarma/durum arayüzü de tamamlanmayı bekler.
Uygulaması; kimliği, sunucu ve işlem kapsamını, hassas veri sınırlarını, güncel
lisans son tarihlerini ve paneli yalnız kullanıcının güncellemesi kuralını
korumalıdır. Bu gereksinim, yetki belgelerinin süresini uzatmaya, lisanslamayı
atlamaya veya sınırsız ayrıcalıklı işlemler sunmaya izin vermez.

## Geçmiş etkinlik politikası (Alpha 59) — güncel politikayla değiştirildi

Aşağıdaki zamanlama ve işlem kabul açıklaması Alpha59 davranışını kaydeder.
Eski kurulumları ve imzalı kayıtları açıklamak için korunur; mevcut kod için
yukarıdaki güncel politika esas alınır. Günlük yenileme, hata sonrası 15 dakika
bekleme, yedi günlük önbellek erişimi ve geniş bakım erişimi artık güncel istemci
sözleşmesi değildir.

Alpha59'da başlangıçta veya saatlik lisans sorgusu yoktu. Yönetici, bayi, müşteri
ve ek kullanıcı oturumlarından gelen yetkili API istekleri ortak bir etkinlik
izleme yolunu kullanıyordu. İmzalı günlük yenileme son tarihinden sonraki ilk
istek, eşzamanlı istekleri tek yenilemede birleştiren ve süresi sınırlı bir
yenileme başlatıyordu. Hata sonrası bekleme 15 dakikaydı; boşta yeniden deneme
zamanlayıcısı yoktu. Kaynak oluşturma işlemleri yerel imzalı kaydı kullanıyor;
oturum açma ve bakım erişimi açık kalıyordu. Bu paragraf geçmiş davranışın
kaydıdır; bugün bu istisnaların bulunduğu vaadi değildir.

## Program olarak üye hizmeti (PostgreSQL)

`cmd/membership`, hesap sayfalarını ve panel API'sini `/account/` adresinde sunar (D-047'nin 22
Aralık 2026 değişikliği). Kendi makinesinin web sunucusunun arkasında, yalnız yerel adreste
ya da `-listen=unix:/YOL` ile bir soket dosyasında dinler.

- **Başlatma:** `membership serve -private=DIR -behind-web-server -create-tables`. `HOST` ve `PORT`
  ortamdan gelir. `membership public-key -private=DIR`, `DIR` içindeki anahtarın açık yarısını yazar
  ve kurulu panellerin tanıdığı anahtar değilse hatayla biter.
- **`DIR`** yalnız programın kendi hesabına açıktır ve bütün web klasörlerinin dışındadır. İçinde
  `signing.key` (base64, izin 0600; bağlantı ya da daha geniş izin reddedilir) ve giriş yapmış
  üyelerin oturum dosyaları bulunur. Program anahtar üretmez ve yazmaz. `DIR` klasörünü içeren yedek, anahtarı da içerir.
- **Ortam:** `SITE_ORIGIN`; `PGDATABASE`, `PGUSER`, `PGPASSWORD` ve gerekirse `PGHOST`, `PGPORT`;
  `SMTP_HOST`, `SMTP_USERNAME`, `SMTP_PASSWORD` ve gerekirse `SMTP_PORT` (465), `MAIL_SENDER` (giriş
  yapan posta kutusu). Başka makinedeki veritabanı `PGSSLMODE=verify-full` ister. Posta yalnız
  doğrulanmış TLS üzerinden ve giriş yapmış bir posta kutusuyla çıkar.
- **Tablolar** yalnız `-create-tables` ile, yalnız tamamen boş bir veritabanında, ya hepsi ya hiçbiri
  olarak yapılır. Başka bir şey tutan veritabanı reddedilir ve ona dokunulmaz; tabloları zaten tutan
  veritabanı olduğu gibi kullanılır.
- **Okuduğuna göre karar veren değişiklikler** (kayıt, etkinleştirme, tek sunucu kuralı, çıkarma,
  değiştirme, kaldırma) önce veritabanının tek kilidini alır; asla doğru olmaması gerekeni tabloların
  kendi kısıtları reddeder.
- **Ziyaretçinin adresi** `X-Forwarded-For` başlığının son değeridir ve yalnız makinenin kendi web
  sunucusundan kabul edilir; başlığı web sunucusu kendisi yazmalıdır
  (`proxy_set_header X-Forwarded-For $remote_addr`). Kullanılabilir değer yoksa yanıt 503'tür. Aynı
  makinede porta erişebilen başka bir program istediği adresi bildirebilir: güvenmediğiniz
  programları yanında çalıştırmayın.
- **Posta bir giden kutusunda bekler.** İstek yalnız üyeye bir posta gönderileceğini kaydeder; program
  gönderir, posta sunucusu yoksa 1, 5, 15, 60 ve 180 dakika sonra yeniden dener. Doğrulama postasından
  ve bilgilendirmeden bir gün, parola sıfırlamadan yarım saat sonra vazgeçilir. Bağlantı posta
  gönderilirken üretilir; hiçbiri okunabilir biçimde saklanmaz. Yanıt, hesabı olmayan bir adres için de
  aynıdır ve posta sunucusuna bağlı değildir; posta doğurabilen formlar en az saniyenin onda biri kadar
  sonra yanıt verir, böylece süre de ikisini ayırt ettirmez.
- **Bir posta kutusuna kaç posta gideceği**, posta gerçekten gönderildiğinde ve her tür için ayrı sayılır:
  saatte üç doğrulama (`ad+herhangi@`, `ad@` sayılır) ve tek hesap için, bağlantının geçerli olduğu yarım
  saatte üç sıfırlama. Böylece durmadan istek yapan biri, üyeyi çalışan bir bağlantıdan yoksun
  bırakamaz. Sınır aşılınca posta gitmez, yanıt aynı kalır.
- **Kayıt korunur**, çünkü kimsenin doğrulamadığı bir adrese posta gönderir. Bunu yapabilen iki form
  (hesap oluştur, doğrulama postasını yeniden gönder) sayfanın betiğinden kısa, sessiz bir hesap ister;
  betik kapalıysa bunu söyler ve kullanılamaz. Bir bilet bir kez, tek form ve tek oturum için, yarım
  saat boyunca ve en erken üç saniye sonra geçerlidir; insanın görmediği bir alan boş kalmalıdır. Bütün
  ziyaretçilere birlikte saatte 20, günde 60 böyle posta gider; aşılırsa yalnız kayıt bekler. Parola
  sıfırlama yalnız doğrulanmış adreslere gider ve bu sayıya girmez. Adresi doğrulanmayan hesap üç gün
  sonra silinir.
- **Parola** 8–128 karakterdir, en az bir harf ve bir rakam içerir. Tek hesap için bir adresten 15
  dakikada on deneme, bütün adreslerden birlikte 15 dakikada yirmi yanlış deneme yapılabilir; ikinci
  sınıra dışarıdan biri ulaşabilir, bu yüzden kendiliğinden biter ve postayla belirlenen yeni parola onu,
  belirlendiği adres için birinci sınırı da hemen kaldırır; hep yeni ağlardan denemeyi sürdüren biri ona yeniden ulaşabilir. Giriş yapmışken parola
  soran bütün formlar 15 dakikada on denemeyi paylaşır.
- **Adrese göre istek sınırları:** bir IPv6 adresi /64 ağıyla sayılır. Panellerin bir adresten dakikada 60
  isteği vardır ve aynı /64 içindeki sunucular bunu paylaşır; hakkı bitmiş bulan panel sonra yeniden sorar.
  Sayfaların formları /64 başına (15 dakikada 30) ve /48 başına (120) sayılır. Birlikte davranan çok sayıda
  IPv4 adresi girişi yine de yavaşlatabilir, çünkü aynı anda yalnız iki parola denetlenir; durduklarında düzelir.
- **Oturumlar.** Yalnız giriş yapmış üyenin, en çok 12 saatlik bir oturum dosyası vardır. Ziyaretçinin
  form değeri, dili ve bildirimi imzalı bir çerezdedir; onun için hiçbir şey saklanmaz. Tek oturumun
  istekleri sırayla yanıtlanır; sekizden fazlası beklerse ya da bekleme beş saniyeyi geçerse yanıt 503'tür.
- **Üye**, hesap sayfasında parolasını değiştirir (şimdiki parola sorulur) ya da her yerden çıkış yapar.
  Diğer bütün oturumlar ve kullanılmamış sıfırlama bağlantıları biter; değişiklikten sonra bilgilendirme
  postası gider.
- **Veritabanı yanıt vermezse**, başka sürümdeyse ya da henüz lisans tutmuyorsa yanıt 503'tür ve
  paneller kayıtlarını korur. Bizim anahtarımızla yapılmış, bu veritabanının tanımadığı bir lisansa
  ait belirtecin yanıtı da budur. `-database-is-authority`, bilerek yapılan bir geri yüklemeden sonra
  bu son kuralı kaldırır.
- **Lisansın kendi sunucusu öteki adres ailesinden bağlanırsa** (IPv4'e bağlıyken IPv6'dan ya da tersi) ve
  bunu sunucu kimliği ile belirteci kanıtlarsa, yenileme isteği `license_in_use` değil 503 yanıtı alır:
  panel kaydını korur ve yeniden sorar. Bağ değişmez; kalıcı olarak değişen sunucu için lisansın
  sunucudan çıkarılması gerekir. Aynı ailenin başka bir adresi önceki gibi reddedilir.

### Destek formuyla birlikte

Bir sitenin tek programı ve tek portu vardır. `membership site`, `membership serve` yerine aynı
argümanlarla çalışır ve o portun arkasında iki bölüm yürütür: `/account/` adresinde üye hizmeti,
`/support/` ve `/tr/destek/` adreslerinde destek formu (`support/`). Başka her adresin yanıtı 404'tür.

- **Her bölüm ayrı bir süreçtir.** Biri sona ererse öteki sürer; biten bölüm 1, 2, 5, 15 ve sonra her 30
  saniyede bir yeniden başlatılır, bu arada sayfaları 503 yanıtı verir. Üye hizmeti hiç başlayamazsa program
  sona erer; böylece panel başlatmanın başarısız olduğunu gösterir.
- **Form, üye hizmetinden çekirdek eliyle ayrılır** (Landlock, sürüm 6, Linux 6.12): kendi klasörünü,
  `/etc`, `/usr/share` ve ad çözme dosyalarını açabilir, başka hiçbir şeyi açamaz: imzalama anahtarını,
  oturumları, web sitesini ya da öteki süreçlerin `/proc` altında gösterdiklerini. Posta sunucusunun portu
  dışında hiçbir TCP portuna ulaşamaz, dışarıdaki hiçbir sürece sinyal gönderemez. Landlock her şeye bakmaz;
  kalanını sistem çağrıları üzerindeki bir süzgeç (seccomp) reddeder: MPTCP'yi, Unix soketlerini ve aynı
  sunuculara (PostgreSQL dahil) giden, panelin kendi sınırlarının açık bıraktığı öteki yolları; yeni bir
  dinlemeyi; imzalama anahtarı dahil herhangi bir dosyanın iznini, sahibini ya da özniteliklerini değiştirmeyi;
  başka bir sürecin sınırlarını ya da önceliğini belirlemeyi. Açık kalanlar: ad çözme için UDP; adı bilinen bir
  dosyanın var olduğunu, boyutunu ve sahibini görmek; böyle bir dosyanın zamanlarını değiştirmek. Anahtarın
  klasörünün kapalı ve süzgecin yerinde olduğunu her başlangıçta denetler. **Bu mümkün değilse form kapalı kalır**, üye hizmeti çalışır; nedeni günlükte
  yazar.
- **Parolalar paylaşılmaz.** Forma yalnız kendi ayarları bildirilir. Aynı posta sunucusuna kendi posta
  kutusuyla girer; kutusu yoksa posta göndermez ve üye hizmetininkini asla kullanmaz.
- **Üyenin oturumu forma ulaşmaz.** İki bölüm aynı adrestedir, bu yüzden tarayıcı oturum çerezini ikisine de
  gönderir; program onu forma gidenden çıkarır, form da böyle bir çerez veremez. Formun sayfaları yine de hesap
  sayfalarıyla aynı kaynaktadır (origin).
- **Bellek:** 300 MB'de forma daha fazlası verilmez ve yalnız o sona erer; üye hizmeti 180 MB'nin üstünde
  belleği geri verir. Ağır resim ve giriş denemesi yağmuru aynı anda sürerken bütün bölümler birlikte 407 MB'ye
  ulaştı; 512 MB'de panelin sınırı bütün programı sona erdirir.
- **Bölümlerin soketleri** geçici klasördeki iki klasördedir; program çalıştığı sürece bir kilitle (`flock`)
  tutulur: sistemin günlük temizliği (`systemd-tmpfiles`) böyle bir klasöre dokunmaz.
- **Ek ortam değişkenleri:** `SUPPORT_SMTP_USER`, `SUPPORT_SMTP_PASSWORD`, `SUPPORT_TO`, `DESK_PASSWORD` ve gerekirse
  `DESK_LANGUAGE`, `KEEP_CLOSED_DAYS`, `KEEP_SUSPICIOUS_DAYS`, `DATA_LIMIT_MB`, `REQUEST_LIMIT_KB`
  ([support/README.md](../support/README.md)). Mesajlar, özel klasörün içindeki `support` klasöründedir.
- **Web sunucusu** bu üç adresi programa göndermeli ve başlıklarına dokunmamalıdır. Panelin kendi düzeninde
  yanıtı 60 saniye bekler; aynı anda sekiz gönderenle form 10 saniyeden az sürdü.

## IP bağı ve korunan imzalı kayıtların uyumluluğu

PHP hizmeti kaynak IP'yi yalnız web sunucusunun REMOTE_ADDR değerinden alır;
istemci JSON'undan veya yönlendirme başlıklarından almaz. Önündeki vekil sunucu,
gerçek bağlantı IP'sini güvenilir biçimde sağlamalıdır. IPv4 eşlemeli IPv6
adresleri normalleştirilir. Özel ve ayrılmış kaynak adresler reddedilir.
Geliştirme için açıkça tanımlanmış yerel döngü e-posta test düzeneği, yerel
bağlantı adresini sabit bir genel test IP'sine eşler; bu özellik üretimin HTTPS
adresinde etkin değildir.

Sabit genel IP, fiziksel donanımı değil lisansın sunucu atamasını tanımlar.
Paylaşımlı NAT sunucuları ayırt etmeye uygun değildir; özel, sabit bir çıkış IP'si
kullanılmalıdır. Çift yığınlı bağlantıda çıkış adresinin değişmesi de diğer IP
değişiklikleri gibi bağın değiştirilmesini gerektirir. Kurulu istemcilerle
uyumluluk için imzalı kayıtlar v1 biçiminde ve yerelde makineye bağlı kalır.
Aynı bağlı IP'de anahtarla yeniden kurulum yapmak, anahtarı ve bitiş tarihini
koruyarak makine bağını değiştirir ve önceki yenileme kimlik bilgisini geçersiz
kılar. İmzalı v1 biçimi, yıllık bitiş tarihiyle sınırlı olmak üzere oluşturulmadan
sonra yedi güne kadar çevrimdışı son tarih taşıyabilir; D-039'dan beri hizmet tam
bunu imzalar ve güncel paneller uygular. v0.1.0-alpha.64'ten (#134) D-039'u taşıyan
sürüme kadarki paneller yedi günlük kayda yine kendi bir dakikalık sınırlarını
uygular; alpha.64 öncesi paneller imzalı süreyi zaten uyguluyordu. Eski kayıt biçimleri, güncel
istemciye daha uzun bir yetkilendirme aralığı sağlamaz.
Eski makineye bağlı lisanslar, özgün makine ve anahtar/yenileme kimlik bilgisi
kanıtlandıktan sonra gözlemlenen IP'ye bağlanır; önceden yeniden kurulmuş eski bir
sunucuda sahibi önce eski bağı kaldırmalıdır.

Sunucuyu/IP'yi değiştirmek üye parolasını gerektirir; bağı temizler ve kimlik
bilgisinin nesil numarasını artırır, ancak anahtarı ve süreyi korur. Anahtar
değiştirme ayrı bir işlemdir; IP'yi ve süreyi korur. Bu işlemlerin hiçbiri mevcut
iş yüklerini durdurmaz.
