# İşlemlerde uygulanabilir yönlendirme

*13 Eylül 2026 tarihinde kaydedilen ürün gereksinimi · [English](OPERATION-GUIDANCE.md)*

**Durum: ürünün tamamında zorunlu; uygulama ve inceleme henüz tamamlanmadı.**
Mevcut kaynak değişikliği, kabul edilen plandaki DNS rolünü kullanan kurulum
ilerlemesini, mevcut panel lisans durumlarını ve genel hizmet işlem hatalarını
kapsar. Her işlemin doğrulandığını veya üçüncü taraf ürün lisansı adaptörlerinin
uygulandığını göstermez.

> **Tarihler üzerine düzeltme notu (9 Ekim 2026'da kaydedildi).** Aşağıdaki kayıtlar ve bazı
> kod yorumları 2026-10-10, 2026-10-11 ve 2026-10-12 etiketlerini (ayrıca "10 Ekim 2026"
> gibi yazımları) taşır. Bunlar takvim tarihi değildir. Metin 2026-10-08 ve 2026-10-09
> günlerinde (yerel saat, UTC+3) işlendi; etiket saatten okunmadı, her iş turunda bir
> artırıldı. Kayıtlar birbirine bu etiketlerle atıf yaptığı için ("2026-10-10 kaydı")
> etiketler olduğu gibi kalır. Her birini bir turun adı olarak okuyun:
>
> - 2026-10-10: ayar yazılarının ilk gerçek sistem ölçümü ve sonrasındaki iş (posta
>   yenilemesi, hizmet eylemleri, istek kimliği). 2026-10-09, 00:45-05:57 arasında
>   işlendi: `6746142ae`, `15818740a`, `874d12e43`, `faa5ef085`.
> - 2026-10-11: ikinci gerçek sistem ölçümü ve düzeltmeleri. 2026-10-09, 08:05-09:12
>   arasında işlendi: `76bef04b8`, `c523bbfd2`, `cfa329676`.
> - 2026-10-12: son gerçek sistem turu. 2026-10-09, 09:12-13:06 arasında işlendi:
>   `cfa329676`, `47a28dad0`, `dd1710256`, `557b554eb`.
> - 2026-10-09 etiketi daha önce aynı biçimde kullanıldı: bu etiketli bölümler ("Dördüncü
>   parti" hariç) 2026-10-08'de işlendi (`020a98ca1`, `51c969c61`, `545b26337`, `c4cf7fd9d`).
>
> `set1-20261010`, `set2-20261011` ve `set3-20261012` kanıt dizinlerinin adları aynı
> etiketleri taşır. Gerçekte 2026-10-08 21:18-22:15 UTC, 2026-10-09 03:29-04:49 UTC ve
> 2026-10-09 07:00-08:46 UTC aralıklarında çalıştılar. Sağlama toplamı listeleri mühürlü
> olduğu için adları değişmez.
>
> Bu nottan sonra yazılan kayıtlar saat tarihini kullanır. 10, 11 veya 12 Ekim 2026
> tarihli olup burada listelenmeyen bir bölüm gerçektir. Bu belgede tur etiketi taşıyan
> veya anan bölümler: "İkinci parti", "Dördüncü parti", "İlk gerçek sistem ölçümünden
> sonra ayar yazıları", "Hizmet eylemleri ve posta sertifikası yenilemesi", "Bir değişiklik
> bir kez gönderilir ve bir kez yanıtlanır", "İkinci gerçek sistem ölçümünden sonra",
> "Son gerçek sistem turundan sonra".

## Gereksinim

CelikPanel'in yönettiği her program, hizmet, çalışma ortamı ve entegrasyon,
yürüttüğü işlemi, eksik önkoşulu veya hatayı ve kullanıcının sonraki eylemini
açıklamalıdır. Bu kural sihirbazda ve yönetim sayfalarında; kurulum, yapılandırma,
güncelleme, doğrulama, kurtarma ve desteklenen diğer yaşam döngüsü işlemleri için
geçerlidir. Kullanıcının yapabileceği veya yapması gereken bir iş varken yalnız
dönen simge, genel hata veya uzun işlem listesinin altına saklanmış mesaj yetmez.

Ana mesaj şunları belirtmelidir:

1. Ne yapıldığı veya ilerlemeyi neyin engellediği; biliniyorsa ilgili bileşen,
   sunucu veya entegrasyonun adı.
2. Kimin, nerede işlem yapacağı: bu sunucunun yöneticisi, diğer sunucunun sahibi,
   DNS sağlayıcısı, yazılım üreticisi veya kimlik bilgisi/lisans yöneticisi.
3. Varsa incelenmiş ad ve adresleri veya doğrulanmış gözlemleri kullanan somut
   sonraki eylem.
4. Sonrasında ne olacağı: otomatik kontrol, açık doğrulama, mevcut kurtarma eylemi
   veya hata giderildikten sonra yeni plan incelemesi. Yalnız işlem gerçekten
   destekliyorsa otomatik devam sözü verilir.

Bu mesaj ve eylem ayrıntılı adım listesinden önce gösterilir. Teknik ayrıntılar
erişilebilir kalır; kullanıcı iç hata kodlarını yorumlamak zorunda bırakılmaz.
Türkçe ve İngilizce mesajlar, mobil düzen ve klavye erişimi zorunludur.

### Engelleyen sorunlar ve kapalı düğmeler (2026-10-31)

Sahip kurulum Özeti'ne bakıp sorunun ne olduğunu ve ne yapacağını anlayamadı:
gereksinimler uzun listelerin altındaydı, Başlat düğmesi yalnız soluktu. Bir
ekranın ana eylemini durduran sorun ortak `components/BlockingProblems.tsx`
biçimini kullanır: engellediği yerin en üstünde durur; her sorun ne yanlış
olduğunu tek sade cümleyle (iç terim olmadan), ne yapılacağını tek somut eylemle
söyler ve panel yapabiliyorsa düzeltmeyi düğme olarak sunar (adıma git, görevi
çıkar, yeniden kontrol et, sayfayı aç); kod "Teknik ayrıntılar" altında kalır.
Kapalı ana düğme nedenini yanında taşır (`BlockedReason`, `aria-describedby`) ve
sorunu gösterme yolu sunar. Hata ve uyarı bildirimleri kapatılana dek kalır.
Kurulum Özeti engelleri `lib/setupProblems.ts` içinde eşlenir; yeni bir engel
kendi satırını ve iki katalog anahtarını (`setup.problem.<ad>.what/.todo`) ekler.
Diğer ekranlar bu biçime taşınıyor; denetim listesi tamamlanmadı.

### Kimin yapacağını okuyanın rolü belirler (2026-11-06)

Boston'da sahip "bunları sunucu yöneticisi kurmalı; sağlayıcınıza yazın" ve
"Web postası bu sunucuda henüz kullanılamıyor" yazılarını gördü. Panel kimin
yapacağını oturum açan hesabın rolünden belirler. Yönetici nedeni ve onu
düzelten tek eylemi görür: resmi paketleri yerinde kurmak (panelin kendi
penceresinde onaylanır, adım adım gösterilir, ekran durumunu yeniden okur) ya
da bileşenin Bileşenler sayfasındaki kendi kurulum penceresini açmak
(`AdminInstallLink`, `/components?component=<id>&install=`; hazır kurulum için
`/components?bundle=<id>`); orada onaylanmadan hiçbir şey başlamaz. Eksik
bileşen nedeniyle verilen kodlu ret bu eylemi yalnız yöneticiye taşır
(`adminInstallAction`). Diğer herkese neyin eksik olduğu ve sağlayıcısının,
yani sunucu yöneticisinin yapacağı söylenir; yönetici eylemi verilmez.
Yönetici müşteri hesabıyla giriş yaptığında müşteri cümlesi bunu da söyler.
Kapsanan: Erişim sekmesi (komut satırı araçları, FTP, OpenSSH), web postası
kartı (neden: kurulu değil, adresi yok, yanıt vermiyor), zamanlanmış görevler
(cron), veritabanı web araçları, program ve yapay zekâ uygulaması çalışma
ortamları, ClamAV imzaları ve eksik web sunucusu, PHP, MariaDB ve nftables
retleri; bekletilen, sunulmayan, plana dahil olmayan ya da azaltılmış yalıtımdaki
yüklenen programlar ve yapay zekâ uygulamaları (Katalog yönetimi ya da
Kullanıcılar); PHP-FPM'i duran PHP aracı (PHP-FPM sayfası); kurulum
sihirbazında eksik güvenlik duvarı motoru (kendi kurulum penceresi); yeniden
başarısız olan DKIM imzalama (posta kurulumunun Onar'ı). CelikPanel'in kendi
kurulum yolu olmayan yerlerde (işletim sisteminin otomatik güncellemeleri,
logrotate) yönetici komutu bütün hâlde ve Kopyala düğmesiyle alır
(`CopyCommand`); komut cümlenin içinde verilmez. Yöneticinin cümleleri `adminNext`
ekran katalogu parçasındadır. Bekletme retleri de Katalog yönetimi bağlantısını
taşır. Kurulumdan sonraki PHP aracı notu aracın sayfasını açar (kök, router'ın
navigate'ini işlem sağlayıcısına verir); sitenin PHP komut satırı eksik olan
WordPress araçları PHP-FPM'e bağlanır; bayinin trafik havuzu bildirimi
yöneticiye bayinin haklarını açar; bir müşterinin Erişim sekmesinde aboneliği
yöneten yönetici ya da bayi o hesabın haklarını ya da sürdürme penceresini açar
(`/users?rights=` ya da `?resume=`), hesabın kendisi sağlayıcı cümlesini okur.
Denetim tam değildir.

## Doğruluk ve işlem kimliği

Gözlenmiş hata, eksik önkoşul ve bilinmeyen sonuç birbirinden ayrılır.
Doğrulama hizmetine ulaşılamaması lisansın geçersiz olduğunu kanıtlamaz.
DNS çiftinin doğrulanmamış olması diğer sunucuda hizmetin kurulmadığını kanıtlamaz.
Varsa son doğrulanmış gözlem ve zamanı gösterilir; teşhis, ilerleme yüzdesi veya
tamamlanma süresi uydurulmaz.

Yürütme yönlendirmesi kabul edilen işlemin değişmez planını ve tam alt işlem
kimliklerini kullanır. Sonradan düzenlenen taslak veya başka bir işlem, kabul
edilen işin açıklamasını değiştiremez. Durum sorgusu ve sayfa yenileme salt
okumadır; bileşen kuramaz, değişiklik işlemini tekrarlayamaz veya ikinci iş başlatamaz.

Bilinen hata, sonucu veya kurtarması doğrulanırken görünür kalır. Doğrulama ayrıca
açıklanır. Hata yalnız aynı işleme ait daha yeni kanıtla kaldırılır veya güncellenir;
yeni sorgu başladı diye veya dönen simge göründü diye kaybolmaz. Yanıt kaybı ve
belirsiz sonuçta, tekrar başlatma ya da yeniden deneme sunulmadan önce ilk işlemin
sonucu uzlaştırılmalıdır.

## Lisans, kimlik bilgileri ve dış bağımlılıklar

Kural yalnız CelikPanel'i değil, diğer üreticilerin programlarını da kapsar.
Bir adaptör bir bağımlılığı destekliyorsa anlamlı durumlarını ayırmalıdır:
eksik, reddedilmiş, süresi dolmuş veya iptal edilmiş lisans; doğrulama hizmetine
ulaşılamaması; eksik veya reddedilmiş kimlik bilgileri; yetersiz yetki;
bağlantı hatası; desteklenmeyen veya bilinmeyen sonuç. Desteklenen her durumun
sabit makine kodu, özel çevrilmiş açıklaması ve sonraki eylemi olmalıdır.
Sınıflandırılamayan sonuç için genel hata dürüst bir geri dönüş olabilir;
bu entegrasyonların tamamının uygulandığına kanıt değildir.

Gizli bilgiler uygun korumalı akışta istenir. Lisans anahtarı, parola, erişim
belirteci, özel anahtar veya kimlik bilgisi içeren URL; ilerleme mesajlarına,
loglara, denetim ayrıntılarına veya tanılara yazılmaz. Üretici yanıtları çevrilip
gizli bilgilerden arındırılır; ham yanıt gizli bilgi içerebilir. Lisans edinme veya
yenileme eylemi kendiliğinden satın alma yapamaz veya kimlik bilgilerini paylaşamaz.

Lisans ve kimlik bilgisi kontrolleri ilgisiz barındırılan işleri sessizce
durduramaz veya kaldıramaz. CelikPanel lisansı kaybolduğunda panel kullanımı
kısıtlanır, mevcut hizmetler çalışmayı sürdürür. Üçüncü taraf üreticinin davranışı
doğru anlatılmalıdır; CelikPanel üreticinin bağımsız lisans uygulamasını kontrol
ettiğini iddia edemez.

## DNS örnekleri ve kurulum sırası

- İkincil sunucuyla çalışacak birincil, beklenen ikincil rolünü, nameserver adını ve
  IP adresini incelenmiş plandan göstermelidir. Eş henüz hazırlanmadıysa bu
  sunucunun bütün kurulumunun bitmesi beklenmeden diğer sunucunun hazırlanması
  istenir. İlk DNS doğrulaması bile diğer sunucuya bağlı olabilir.
- İkincil, birincil sunucuyu ve gereken aktarım ilişkisini belirtmelidir.
  Birincile ulaşılamıyorsa eksik önkoşul açıklanır. Alt işlem zaten başarısız olduysa
  birincili başlatmanın her hatayı otomatik düzelteceği söylenmez; gerçek kurtarma
  durumu gösterilir.
- İki sunucu da hazırsa ilgili genel DNS kayıtları, adresler, DNS erişimi ve
  aktarım izinleri kontrol ettirilir. Tamamlanmış kurulum tekrar tekrar önerilmez.
- Harici DNS, gereken kayıtları ve sağlayıcı tarafındaki işi gösterir. Standart
  yerel DNS aktarımı başka bir CelikPanel veya HTTPS API'sini gerektiremez.
  İsteğe bağlı uzaktan kayıt yönetimi yetkisi ayrı bir adımdır; yönlendirmesi de
  ayrı olmalıdır.

## Kabul ve kalan kapsam

Her desteklenen akış için normal ilerleme, kullanıcı eylemi bekleme, hata,
belirsiz kanıt, kurtarma ve tamamlanma doğrulanır. Ters sunucu kurulum sırası,
yenileme/yeniden bağlanma, yanlış/eksik kimlik bilgileri, ilgili lisans durumları,
ulaşılamayan sağlayıcılar ve tam işlem kimliğinin korunması kapsanır.
Adaptöre özgü durumlar doğrulanmadan o adaptörün bunları desteklediği söylenemez.

Mevcut kurulum değişikliği, doğrulanmış kabul edilen plandan salt-okur bağlam,
DNS rolüne göre yönlendirme, panel lisansı yönlendirmesi ve genel hizmet hatası
gösterimi ekler. Ayrıntılı üretici lisansı entegrasyonu ve bütün yaşam döngüsü
sayfalarının eksiksiz incelenmesi gelecekteki iştir. Bu belge gereksinimi kalıcı
kılar; tamamlanmış uygulama iddiası değildir.

[D-024](DECISIONS.tr.md), [D-021 ve kurulum planı](SERVER-SETUP-PLAN.tr.md) ve
[D-022 sunucu sahibinin yönetebildiği altyapı](OWNER-INDEPENDENCE.tr.md) birlikte
geçerlidir. Bu yönlendirme gereksinimi asistana canlı sistemi değiştirme veya
panel güncelleme yetkisi vermez. Kurulu panel güncellemelerini kullanıcı,
[AGENTS.md](../AGENTS.md) gereği CelikPanel içinden kendisi başlatmaya devam eder.

### Zamanlanmış görevler ve yerel cron durumları (1 Ekim 2026)

Kaynak durumudur; bileşen testleri var, gerçek sistem denemesi bekliyor. Bu not
upd1 gerçek sistem denemesinden doğdu: yeni kurulmuş bir Debian 13 `web_mail`
sunucusunda zamanlanmış görev oluşturmak `500 INTERNAL` döndürdü. Agent cron'un
kurulu olmadığını doğru bildirmişti; Panel bu yanıtı gizledi.

- **Cron yok (doğrulanmış).** Her cron RPC'si önce `crontab` komutunu denetler.
  Komut yoksa Agent sabit metnini döndürür, Panel de `409 CRON_NOT_INSTALLED`
  yanıtını verir. `read` gerekçesi liste içindir ("gösterilemiyor; cron kurulana
  kadar hiçbir görev çalışmaz"). `write` gerekçesi oluşturma, değiştirme ve silme
  içindir ("hiçbir şey kaydedilmedi").
  - Kim yapar: sunucu sahibi.
  - Sonraki adım: Bileşenler sayfasından "Scheduled tasks (cron)" bileşenini
    kurun ya da `sudo apt-get install cron` (Debian/Ubuntu) veya
    `sudo pacman -S cronie` ve `sudo systemctl enable --now cronie` (Arch)
    komutlarını çalıştırın.
  - Devam: görevi yeniden oluşturun ya da değiştirin. Hiçbir şey kendiliğinden
    yeniden denenmez.
  - Agent satırı yalnız Panel günlüğüne yazılır. Zamanlanmış görevler ekranı bu
    açıklamayı "görev yok" boş durumunun yerine ekranda tutar.
  - Önceden eksik cron "görev yok" olarak listeleniyor, değişiklik ise "cron job
    not found" bildiriyordu. İkisi de gerçek nedeni gizliyordu.
- **Diğer cron hataları** (kiracı kanıtı, crontab yazımı) sınıflandırılmamış
  `INTERNAL` yanıtı olarak kalır. Bu bir teşhis değil, dürüst bir geri dönüştür.
- **Kurulum.** Site barındıran profiller `cron` için bir `service` adımı planlar.
  Bu adım diğer bileşenlerle aynı kurulum ve doğrulama yolunu, işlem kaydını ve
  hata kodlarını kullanır.
  - Herhangi bir cron uygulaması zaten varsa Agent hiçbir şeyi değiştirmez ve
    `preserved_existing` döndürür. Adım, birimin çalışması istenmeden korunmuş
    olarak başarılı olur.
  - Kurulu bir katalog birimi varsa inceleme bileşeni adımsız, korunan olarak
    gösterir.
  - Son kurulum hazırlık denetimi cron'u yeniden doğrulamaz. Eski bir sürümde
    kabul edilmiş planda cron adımı yoktur ve bu plan bekletilmez.
- **Kaldırma.** Genel kaldırma işlemi hem Panel'de hem Agent'ta, hiçbir değişiklik
  yapılmadan `409 NATIVE_CRON_REMOVAL_REFUSED` ile reddedilir.

Alan adı işleyicilerinin aynı incelemesi, iki sabit Agent "meşgul" yanıtını
`INTERNAL` yerine mevcut `409 HOST_MUTATION_BUSY` yanıtına bağladı
(`agent_mutation_active`: diğer CelikPanel değişikliğinin bitmesini bekleyin,
sonra yeniden deneyin):

- posta yapılandırması kilitliyken posta kutusu parolası değişikliği;
- başka bir site sertifikası işlemi sürerken Let's Encrypt sertifikası alma.

İncelemenin bulduğu diğer gizlenen Agent durumları sonraki iş olarak listelidir.
Bu not onları kapsamaz.

### Kurulumda bileşen kurulum hataları (upd1 bulgusu P2, 2026-09-30)

Bileşen testli kaynak durumu; gerçek sistemde yeniden koşu bekliyor (upd2). upd1,
temiz bir Arch `web_mail` kurulumunu `05-mail_profile` adımında yalnız
`service_install_failed` ("Servis kurulamadı ve doğrulanamadı.") ile durdurdu.
Tek bir geçici Arch konuğunda salt-okur yeniden üretim, nedeni yalnız Panel
günlüğünde buldu: `failed in profile/webmail/dovecot/configuring: … dovecot:
dovecot is not installed`. Dovecot kuruluydu (`dovecot 2.4.4-1`); Arch paketi tek
bir `/etc/dovecot/dovecot.conf` getirir ve Agent'ın gerektirdiği `conf.d` yoktur.

- **Baştan reddedilen eksik önkoşul.** Otomatik Dovecot kurulumu `pacman`
  ailesinde belirli bir katalog gerekçesiyle kapatıldı. Kurulum incelemesi Arch'ta
  e-posta içeren her plan için değişiklikten önce `server_setup_service_unsupported:dovecot`
  engelini döndürür. Sihirbaz `setup.blocker.mailUnsupported` metnini gösterir:
  sunucu yöneticisi Web barındırma'yı seçer ya da e-postayı işletim sisteminin
  araçlarıyla kurar. Arch'ta web barındırma değişmedi; var olan Dovecot gözlenmeye
  devam eder, kaldırma etkilenmez.
- **Adlandırılan doğrulanmış hata.** Kurulum hatası artık bileşeni, adımı
  (`preflight`, `package_install`, `configure`, `unit_start`, `verify`) ve makinenin
  tek satırını taşır: paket işleminde paket yöneticisinin `error:`/`E:` satırı,
  aksi hâlde nedenin ilk satırı; 180 karakterle sınırlı, URL kimlik bilgisi/yol/sorgu,
  hash biçimli ve `anahtar=değer` gizli bilgiler çıkarılmış. Başarısız satırın
  mevcut `result_json` alanında `failure` altında saklanır (şema geçişi yok) ve
  servis işlemi ile kurulum hatasında isteğe bağlı `component`/`step`/`detail`
  olarak döner.
- **Sihirbaz.** Bileşen ve adım, "Sunucunun bildirdiği: …", sunucu yöneticisinin
  yapacağı iş, ardından tamamlanan adımlar korunarak "Düzeltilmiş planı incele" ve
  e-posta için Web barındırma seçeneği gösterilir. Yerleşim değişmedi.
- **Agent metni.** `conf.d` olmayan Dovecot artık yanlış "kurulu değil" yerine bu
  yerleşimi bildirir ve `dovecot.conf` dosyasına dokunmaz.

Yapılmayan: Arch'ta e-posta desteğinin kendisi. Paketli ana dosya include'dan
sonra posta, PAM ve TLS ayarlarını yaptığı için `conf.d` oluşturmak yetmez; bu,
sahibin yapılandırmasını devralma kararı (D-022) ve Arch'ta posta TLS, gönderim ve
Roundcube PHP uzantılarının gerçek sistem denetimi gerektirir.

### Güncelleme sırasında aday panelin başlangıç hataları (2026-09-30)

Kaynak durumu bileşen ve sözleşme testleriyle; gerçek sistem denemesi bekliyor.
İki tipli güncelleme nedeni root CLI (`recovery status`), sahip SSH görünümü ve
kurtarma ekranında EN ve TR kendi yönlendirmesini taşır.

- **`candidate_panel_startup_check_failed`** (doğrulanmış hata, `active` aşaması).
  Yeni sürümün paneli, hiçbir şey devreye alınmadan önce salt-okur başlangıç
  denetiminden geçemedi. Sunucu otomatik olarak önceki sürüme döndürülür ve önceki
  sürüm çalışmaya devam eder.
  - Kim: sunucuda kimsenin işlem yapması gerekmez.
  - Sonraki eylem: panelin güncelleme sayfasında bu güncelleme için gösterilen
    neden satırını bildirin.
  - Devam: kurtarma sürerken aynı işlem yeniden denetlenir; doğrulanmış geri
    almadan sonra sürdürülecek bir şey yoktur.
- **`panel_start_unverified`** (doğrulanmış hata, `completion` aşaması). Güncelleme
  uygulandı, ancak yeni sürümün paneli sınırlı bekleme içinde çalışır kalıp kendi
  adresinde yanıt vermedi.
  - Kim: sunucu sahibi.
  - Sonraki eylem: sunucuda `sudo journalctl -u celikpanel-panel -n 50` okuyun.
  - Devam: tamamlama sınırına kadar otomatik yeniden denenir; sonra kurtarma
    günlüğü (`sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50`)
    aynı işlem için tek seferlik yeniden deneme komutunu gösterir. Bu noktadan
    önceki sürüme desteklenen bir dönüş yoktur.

Neden yalnız son kayıtlı hata güncellemenin kendi hatası olduğunda gösterilir;
sonraki kurtarma hatası, bekleme veya duraklatılmış kurtarma kendi metnini korur.
Bilinmeyen nedenler ve eski tarayıcı/CLI genel `update_failed` metnini gösterir.
Panel adresindeki çevrim dışı sayfa artık sahip SSH görünümü komutunu da gösterir
(`recovery view --request-id …`, `127.0.0.1:2084` yönlendirmesiyle). Panel
dururken canlı durum gösteremez.

Açık kalanlar: denetimden geçip açılan ve sonra çöken panel ileri tamamlanır;
`completion.pending` sonrasında geri alma yoktur; panel dururken panel adresinde
canlı tarayıcı durumu yoktur.

### Geri alınan bir güncellemeden sonra (P0.2, 2026-10-01)

Kaynak durumu, bileşen ve sözleşme testleriyle; gerçek sistem denemesi bekliyor.
Kusurlu bir adayın `active` aşamasında başarısız olduğu ve sunucunun kendiliğinden
eski sürüme döndüğü upd2 Debian 13 denemesinden (bulgular O1-O4).

- **Başarısız güncellemeden sonraki bildirim.** Birincil metin artık işçinin ham
  özetinden değil, aynı isteğin kurtarma gözleminden gelir
  (`GET /api/v1/recovery/status`; hiçbir şey başlatmayan ya da yeniden denemeyen
  bir okuma).
  - Geri alma doğrulandı (`recovered`): hedef sürüme güncelleme tamamlanmadı;
    sunucu otomatik olarak önceki sürüme döndürüldü ve şu an onu çalıştırıyor.
    Ardından neden: tipli kod (`candidate_panel_startup_check_failed`,
    `panel_start_unverified`) ya da "tamamlanmadan başarısız oldu; daha belirli
    neden kaydedilmedi". Kim: sunucuda kimse. Sonraki eylem: düzeltilmiş sürüm
    yayımlanana kadar aynı sürümü yeniden başlatmayın; sunucunun iletisi bu
    sunucudaki bir sorunu belirtiyorsa önce onu giderin. Devam: hiçbir şey
    kendiliğinden sürmez; daha yeni sürüm "Güncellemeleri denetle" ile görünür.
  - Kurtarma sürüyor, bekliyor, duraklatıldı ya da işlem gerekiyor: kurtarma
    ekranının o durumdaki metinleri; bildirim aynı kaydı okumayı sürdürür.
  - Henüz kayıt yok: önce "okunuyor", sonra "hangi sürümün çalıştığı
    bilinmiyor"; incelenmiş değişiklik öncesi metinler (paket yöneticisi meşgul,
    kabul edilmedi) önde kalır.
  - Sunucunun ham özeti yalnız ikincil "Sunucunun bildirdiği: …" satırıdır;
    hiçbir zaman tek ya da birincil metin değildir.
- **Burada daha önce başarısız olmuş sürüm.** `GET /api/v1/panel/update/check`,
  sunulan hedef commit için yerel kurtarma gözlemlerinden okunan isteğe bağlı
  `previous_attempt` alanını (`request_id`, `phase`, `failure_code`,
  `finished_at`) taşır. Yalnız o commit'e yapılan son kayıtlı deneme `failed` ya
  da `recovered` ile bittiyse vardır. Güncelleme kartı, Başlat düğmesinden önce
  bu sürümün ne zaman denendiğini ve sunucunun önceki sürüme döndürüldüğünü (ya
  da güncellemenin tamamlanmadığını), neden giderilmediyse yeniden başlatmanın
  aynı güncellemeyi tekrarlayacağını ve tipliyse kaydedilen nedeni söyler.
  Başlat aynı onayla kullanılabilir kalır.
- **Root CLI.** Her durum sade sahip yönlendirmesiyle başlar (ne oldu, sunucu ne
  çalıştırıyor, kim, sonraki eylem). "Üretici … kaydetmiş", "Nihai kanıt: none",
  "Önceki hata: update_failed" ve "Kaydedilen neden" satırları kalktı; iç
  belirteçler tek son satırdadır: "Kayıtlı durum (destek için): phase=…
  reason=… proof=…". `--json` bayt bayt aynıdır; yalnız ek dosyası tipli bir neden bildiren duraklatılmış kurtarma son bir anahtar kazanır (aşağıya bakın).
- **Geri alma günlüğü.** "Ürün kaynak commit'i: unknown" yerine, geri yüklenen
  Agent'ın yapı kaydı (manifestle doğrulanmış snapshot'taki
  `bin/agent-native-contract.json`) kurulu Agent baytlarına tam bağlıysa geri
  yüklenen sürümün kaynak commit'i yazılır; değilse commit'in snapshot'ta kayıtlı
  olmadığı söylenir. Snapshot adı (`…-from-unknown-to-…`) ve `commit` dosyası
  değişmedi: `rollback.sh` ikisini de kanonik olarak doğrular.
- **Tipli ilk nedenle duraklatılmış kurtarma.** Otomatik kurtarma deneme
  sınırında duraklatıldığında ve güncellemenin ilk neden ek dosyası tipli bir
  neden bildirdiğinde, duraklatma yönlendirmesi (kurtarma günlüğü ve aynı işlem
  için tek seferlik yeniden deneme komutu) kalır ve öncesine neyin yanlış
  olduğu ile nereye bakılacağı eklenir. `panel_start_unverified` için: yeni
  sürümün paneli açılmadı; `sudo journalctl -u celikpanel-panel -n 50` okunur;
  neden giderilene kadar yeniden deneme aynı başlatmayı tekrarlar; önceki sürüme
  desteklenen dönüş yoktur. `candidate_panel_startup_check_failed` için: önceki
  sürüme otomatik dönüş tamamlanmadı; kurtarma günlüğü neyin durdurduğunu
  gösterir. Root CLI ve kurtarma ekranı, EN ve TR. Ek dosya yalnız okunur;
  kurtarma durumu yalnız duraklatmada bulunan isteğe bağlı `first_failure_code`
  alanını kazanır.
- **Başlatma koruması günlüğü.** Bir sürüm işaretçisi Panel ve Agent'ı tutarken
  başlatma yetkisi yoksa (örneğin yeniden açılıştan sonra) günlük "held: a
  CelikPanel update or recovery is in progress; the unit starts when it
  finishes" der. Yanlış türdeki yol yine "unsafe directory" yazar. Çıkış kodu
  aynıdır.

Yapılmayan: teklifin kendisi değişmedi (taban, tasarım gereği adayın sırasında
kalır); panel dururken panel adresinde canlı durum yoktur.

### Barındırma köküne geçiş (upd2 bulgusu P3, 2026-10-01)

Bileşen testleriyle kaynak durumu; yerel yeniden koşu bekliyor. Taze bir Arch
`web` sunucusunda yeni statik site 404 döndürdü ve cron görevi hiç çalışmadı.
Tek kullanımlık konukta yeniden üretim nedeni kanıtladı: Arch'ta `/var/www` yok
(`pacman -Qo /var/www`: hiçbir paket sahip değil); Agent'ın ilk site oluşturması
onu birimin `UMask=0027` ve `Group=celikpanel` ayarıyla `MkdirAll` üzerinden
`0750 root:celikpanel` olarak yaptı (doğum zamanı site ev diziniyle aynı). Ne
nginx (`http`) ne de site kullanıcısı oradan geçebildi.

- **Ürünün oluşturduğu üst dizinler.** Agent, hiçbir site değişikliğinden önce
  `/var/www/celikpanel` dahil üstündeki her eksik dizini tam olarak
  `0755 root:root` oluşturur (`mkdir`'den sonra açıkça ayarlanır) ve yalnız
  root'un okuduğu `/var/lib/celikpanel-agent-private/hosting-root-v1.json`
  makbuzuna yazar (şema `celikpanel/hosting-root-directories/v1`).
- **Sahip dizinleri asla değiştirilmez.** Barındırma kökünün üstünde var olan ve
  web sunucusu hesabının ya da site kullanıcılarının giremediği bir dizin,
  siteyi hiçbir değişiklikten önce reddeder: Agent kodu
  `hosting_root_not_traversable`, Panel `409 HOSTING_ROOT_NOT_TRAVERSABLE`
  (`vars`: dizin, kip, sahip, komut).
  - Kim işlem yapar: sunucu sahibi.
  - Sonraki eylem: geçişe izin vermek, örneğin `sudo chmod 755 /var/www`
    (engelleyen dizin adıyla gösterilir).
  - Devam: siteyi yeniden oluşturmak; hiçbir şey kendiliğinden yeniden denenmez.
- **Kurulum incelemesi.** Site barındıran profiller aynı salt-okur kanıtı
  incelemede çalıştırır. Engelleyen dizin
  `server_setup_hosting_root_not_traversable:<kip>:<sahip>:<grup>:<dizin>`
  engelidir ve aynı sahip eylemini gösterir; sahip sonra planı yeniden inceler.
  Eksik dizin engel değildir. İnceleme hatası günlüğe yazılır, doğrulanmış engel
  olarak gösterilmez.
- **Mevcut sunucular.** Eski sürümler hiçbir şey kaydetmedi; onların oluşturduğu
  `/var/www 0750` sahibin tercihinden ayırt edilemez ve komutla reddedilir.
  Makbuz asla onarım yetkisi vermez: ürünün `0755` oluşturduğu bir dizin sonradan
  engelliyorsa sonradan değiştirilmiştir.
- **Node çalışma ortamları.** Aynı umask `…/runtimes/node` dizinini `0750`, her
  sürüm dizinini (hazırlık dizininden) `0700` yapıyordu; kendi site
  kullanıcısıyla çalışan site uygulamaları oraya ulaşamazdı. İkisi de artık
  açıkça `0755` yapılır.

Yapılmayan: POSIX ACL okunmaz (geçiş için ACL'ye dayanan dizin engelleyici
bildirilir); barındırma kökünün üstündeki sembolik bağ izlenir ama hedefinin üst
dizinleri kanıtlanmaz. Yerel Arch yeniden koşusu sitenin işaretle 200
döndürdüğünü, cron damgasının ilerlediğini ve belge kökünün `namei -l` çıktısını
hâlâ göstermelidir.

### Güncelleme ön denetiminde duruş, otomatik yeniden denemeler ve duraklatılan yenileme (upd3 F1-F3, O6, 2026-10-01)

Bileşen ve sözleşme testleriyle kaynak durumu; gerçek sistem denemesi bekliyor.
upd3 denemesinden (F1, F2, F3 bulguları ve O6 gözlemi).

- **Güncelleme kurulu sürümü değiştirmeden durdu (F1).** Seçili kurtarma çalışma
  ortamının salt-okur ön denetimi (`verify-compatibility`, kurtarma verisi ve
  veritabanı desteği, veritabanı üst verisi) artık başarısız adımı ve denetleyicinin
  ilk tanı satırını `recovery_runtime_preflight_failed` koduyla ve
  `state=unchanged` olarak bildirir; isteğin hata ek kaydına bu kodu yazar. İstek
  sonlanmıştır.
  - Kök CLI, kurtarma ekranı ve güncelleme bildirimi: güncelleme, kurulu sürüm
    değiştirilmeden ve hiçbir hizmet durdurulmadan salt-okur denetimde durdu;
    sunucu önceki sürümünü eskisi gibi çalıştırıyor; neden (bildirimde çevrilmiş
    adım, ikincil sunucu satırında denetleyicinin satırı; CLI işçi günlüğünü
    gösterir: `sudo journalctl -u celikpanel-self-update-<istek>.service --no-pager -n 20`).
  - Kim yapar: neden bu sunucudaki bir durumu (hâlâ süren başka bir işlem, meşgul
    paket yöneticisi) belirtmiyorsa kimse; belirtiyorsa önce bitmesi beklenir ya
    da sorun giderilir. Paket yöneticisi reddi mevcut `package_manager_busy`
    metnini korur.
  - Sürdürme: hiçbir şey kendiliğinden sürmez; güncellemeyi yeniden başlatmak
    güvenlidir. Bildirim bu istek için sorgulamayı bırakır.
  - Böyle bir deneme için "Bu sürüm daha önce başarısız oldu" bildirimi bunun
    yerine kurulu hiçbir şeyi değiştirmeden durduğunu ve yeniden başlatmanın
    güvenli olduğunu söyler.
- **Otomatik denemeler arasında (F3).** Bir otomatik kurtarma denemesi başarısız
  olup zamanlayıcı bir deneme daha yapacaksa hata kaydı isteğe bağlı
  `automatic_recovery=retry_scheduled` ipucunu taşır. CLI, kurtarma ekranı ve
  bildirim sunucunun aynı işlemi kendiliğinden yeniden deneyeceğini (normalde
  önceki denemenin bitişinden yaklaşık 30 saniye sonra, en çok üç deneme), şimdi
  bir şey gerekmediğini ve sahibin yalnız kurtarma durursa işlem yapacağını
  söyler. Güncellemenin ilk tipli nedeni (`panel_start_unverified`: panel günlüğü
  komutu) planlanan yeniden deneme ve sonraki deneme boyunca görünür kalır.
  "Sunucu sahibinin işlem yapması gerekiyor" yalnız duraklamada veya son deneme
  başarısız olduktan sonra görünür.
- **Duraklamada sertifika yenileme (F2).** Duraklama metni otomatik sertifika
  yenilemenin (Certbot) güncelleme için durdurulduğunu ve kurtarma günlüğünün onun
  önceki hâline döndürülüp döndürülmediğini ya da işlem bitene kadar durdurulmuş
  kalacağını söylediğini ekler (hangisinin ne zaman geçerli olduğu aynı tarihli
  dayanıklılık sözleşmesi kaydındadır).
- **Doğrulanmış geri almadan sonra sunucu satırı (O6).** İkincil "Sunucunun
  bildirdiği" satırı güncelleyicinin işaretini, `code=`/`state=` belirteçlerini ve
  `reason=`/`detail=` etiketlerini içermez; okunur bir şey kalmazsa gösterilmez.
  Türkçe bildirimin birincil metni yalnız Türkçedir.

Yapılmayan: ön denetim duruşu bildirimi yalnız kurulu Panel bu değişikliği
içeriyorsa görünür (kart kurulu sürümden gelir; kök CLI, ön denetimin adayınkine
yükselttiği seçili kurtarma kitinden gelir). EXIT tuzağından önceki diğer
güncelleyici hataları hâlâ yalnız kendi durma satırını bırakır.

- **Devamda başlatma sınırı (aynı tarih).** systemd Panel ya da Agent başlatmasını başlatma sınırı yüzünden reddederse kurtarma günlüğü satırı birimi ve `sudo systemctl reset-failed <birim>` komutunu, ardından yeniden denemeyi adlandırır (kod `unit_start_limit_hit`). Her denetimli başlatma artık önce yalnız o birimin sınırını temizlediği için bu seyrek olmalıdır. Kim yapar: sunucu sahibi. Sürdürme: aynı yeniden deneme.

### Reddedilen güncelleme denetimi, biten son deneme, zaten kapalı yenileme (upd4 F4-F6, O7-O9, 2026-10-01)

Bileşen ve sözleşme testleriyle kaynak durumu; gerçek sistem denemesi bekliyor.
upd4 denemesinden (F4, F5, F6 bulguları ve O7, O8, O9 gözlemleri).

- **Salt-okur bir denetim güncellemeyi hiçbir şey değişmeden reddetti (F4).**
  Güncelleyicinin koordinatörler dondurulmadan önceki kendi denetimleri (panel
  işlem kuyruğu, Agent işlemleri, BIND ve posta/DNS uyumluluğu, ilk geçiş durumu)
  artık `state=unchanged` ile tipli `update_preflight_refused` olarak biter; adımı,
  bir neden sınıfını ve denetleyicinin satırını taşır ve isteğin hata kaydını
  yazar. Yayımlanmış bir quiesce önce geri alınır; bu geri alma başarısız olursa
  sonuç kurtarma gerektiren `update_failed` olarak kalır.
  - Eşzamanlı panel yazımı: canlı panel veritabanı ya da `-wal`/`-shm` dosyası
    denetim okurken değişti (meşgul kuyruk değil, panel kaydı veya checkpoint).
    Denetim 2 sn sonra bir kez daha okunur; ancak yine değişirse güncelleme durur.
    Meşgul işlem kuyruğu ya da başka bir ret asla yeniden okunmaz.
  - Kök CLI, kurtarma ekranı ve güncelleme bildirimi: güncelleme kurulu sürümü
    değiştirmeden ve hiçbir hizmeti durdurmadan durdu ve sunucu önceki sürümünü
    çalıştırıyor. Bildirim nedeni adlandırır (eşzamanlı yazım: "denetim panel
    veritabanını okurken panel veri kaydediyordu ... Sunucuda bir sorun yok";
    sırada ya da çalışan işlem: "güncellemeyi yeniden başlatmadan önce bitmesini
    bekleyin"; diğer adımlar denetimi adlandırır); CLI nedeni taşıyan güncelleme
    günlüğü satırını gösterir.
  - Kim yapar: neden başka bir işlemi adlandırmıyorsa kimse; adlandırıyorsa
    bitmesini bekleyin.
  - Sürdürme: hiçbir şey kendiliğinden sürmez; güncellemeyi yeniden başlatmak
    güvenlidir. Bildirim sorgulamayı bırakır.
  - Panel böyle bir özeti uzun olduğu ya da yol içerdiği için artık düşürmez:
    kapalı belirteçlerden (kod, durum, adım, neden sınıfı) kurulan sınırlı bir
    biçim gösterir. Tam satır Agent günlüğünde kalır ("System update worker
    failed: …").
- **Başarısız panel veritabanı anlık görüntüsü nedenini korur (F5).** Anlık görüntü
  aracının ilk tanı satırı (günlük zaman damgası olmadan, yazdırılabilir, en çok
  240 bayt) artık hata satırında (`detail=`), dolayısıyla Agent günlüğünde ve
  güncelleme durum kaydındadır. Otomatik geri alma değişmedi. Burada yeniden okuma
  yoktur.
- **Son deneme bitiyor (F6).** Üçüncü otomatik deneme ya da sahibin yeniden
  denemesi başarısız olunca kayıt, sonraki zamanlayıcı çalışması duraklamayı
  kaydedene kadar `automatic_recovery=pause_pending` taşır. Her okuyucu
  güncellemenin ilk tipli nedenini korur, kurtarmanın son denemesini bitirdiğini
  ve sonraki adımı ile tek seferlik yeniden deneme komutunu içeren duraklamanın
  yaklaşık bir dakika içinde kaydedileceğini, o zamana kadar bir şey gerekmediğini
  söyler. "Sunucu sahibinin işlem yapması gerekiyor" yalnız kaydedilen duraklamada
  görünür.
- **Kurtarma sürerken sunucu satırı (O7).** Bildirim ham güncelleyici satırını
  asla göstermez: iç belirteçler her durumda çıkarılır ve gözden geçirilmiş çevrili
  bir özet aynısını söylüyorsa (paket yöneticisi meşgul, çevrili neden sınıfı)
  satır gösterilmez. Türkçede "Sunucunun İngilizce günlük satırı" olarak etiketlenir.
- **Duraklamada yenileme (O8).** Güncelleyici, Certbot zamanlayıcısının
  güncellemeden önce açık (bir zamanlayıcı etkin ya da çalışıyor) mı kapalı mı
  olduğunu kaydeder. Kapalıysa duraklama, yenilemenin zaten kapalı olduğunu ve
  güncellemenin onu durdurmadığını söyler (CLI ayrıca: açık olması gerekip
  gerekmediğini kontrol edin); aksi hâlde ya da kayıt yoksa mevcut cümle kalır.
- **Önceki hatadan sonra doğrulanan güncelleme (O9).** Başarılı bir yeniden
  denemeden sonra kurtarma ekranı ve bildirim hata başlığı ya da "Kurtarma başarısız
  oldu" etiketi göstermez; SSH sahip görünümü önceki denemelerin tamamlanmadığını
  ve sonraki bir denemenin güncellemeyi tamamladığını söyler.

Yapılmayan: reddedilen denetimin adım ve neden sınıfı metinleri sunucu ekran
katalogundadır (açılış katalogunda yer yok); o gelene kadar bildirim genel nedeni
gösterir. Bu duruşun bildirimi bu değişikliği içeren kurulu bir Panel gerektirir.
upd4 anlık görüntü hatasının tetikleyicisi hâlâ bilinmiyor; sonraki gerçek sistem
denemesi onu kaydeder.

### Aday incelemesi: bilinmeyen güncelleme durumu, geri alınan quiesce, erken sahip yeniden denemesi (2026-10-01)

Bileşen ve sözleşme testleriyle kaynak durumu; gerçek sistem denemesi bekliyor.
Dayanıklılık sözleşmesindeki aynı tarihli "Aday incelemesi düzeltmeleri" girişine
bakın.

- **Bilinmeyen güncelleme durumu.** Bir güncellemenin kayıtlı durumu yoksa (durum
  kaydetmeyen kurulu bir sürüm başlattı ve işçi kimliği bulunamadı ya da işçisinin
  dışında çalıştı), root CLI yine sonucun bilinmediğini ve yeniden sorgulamayı
  söyler; artık bilinmiyor olarak kalırsa nereye bakılacağını da ekler: kurtarma
  günlüğü `sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50`
  otomatik kurtarmanın çalışıp çalışmadığını ya da durduğunu ve duraklamada tek
  seferlik yeniden deneme komutunu gösterir. Güncelleyicinin ve çalıştırıcının
  günlük satırları da aynısını söyler. v0.1.0-alpha.80'in başlattığı bir
  güncelleme artık normalde durumunu kendisi kaydeder.
- **Geri alınan yarım güncelleme (quiesce).** Kurtarma, panel dondurulmuşken yarım
  kalmış bir güncelleme bulursa panel ve Agent'ı güncellemeden önceki durumlarına
  döndürür ve güncelleme biter: durum "güncelleme başarısız oldu" olur ve günlük,
  kurulu sürüm veya verileri değişmeden durduğunu söyler. Kim işlem yapar: kimse.
  Devam: güncellemeyi panelden yeniden başlatın; hiçbir şey kendiliğinden yeniden
  denenmez. "Zamanlayıcı yeniden dener" ya da bekleyen duraklama metni gelmez.
- **Otomatik deneme hakkı kalmışken sahip yeniden denemesi.** Sahip, üç otomatik
  deneme kullanılmadan yeniden dener ve deneme başarısız olursa günlük kaç otomatik
  deneme kaldığını ve zamanlayıcının sonrakini başlatacağını söyler; henüz sahip
  işlemi gerekmez ve yenileme değiştirilmez. Duraklama ve yeniden deneme komutu
  ancak otomatik denemeler bitince gelir.
- **Başlangıç denetiminin okuyamadığı panel ortamı.** Güncelleme hata satırı genel
  kodu korur ve denetimin panel ortamını okuyamadığını (birim ortamında, ek
  dosyalarında ya da `panel.env` içinde tırnak, ters eğik çizgi, bilinmeyen anahtar
  ya da desteklenmeyen karakter) ve yeni panelin denetlenmediğini söyler;
  güncelleme yine önceki sürüme döndürülür. Kim işlem yapar: girdi onunsa sunucu
  sahibi; sonra güncellemeyi yeniden başlatır.
- **Eksik curl.** `/usr/bin/curl` bulunmayan ana makinede güncelleme herhangi bir
  değişiklikten önce "required update tool is missing: /usr/bin/curl; install it
  explicitly before retrying" ile durur.
- **Kurtarma çalışma ortamı ön denetiminde duruş.** Günlük satırı artık kurulu
  sürüm ve verilerinin değiştirilmediğini söyler (EN ve TR).

Yapılmayan: web güncelleme ekranları metinlerini korur ("kurulu olan hiçbir şey"
ve "kurulu dosyalar" değişmeden durdu anlamındaki metinler); alpha.80'in başlattığı
başarılı bir güncelleme, yeni Agent o isteği ilk kez denetleyene kadar
"uygulanıyor" gösterir. 2026-10-01'de düzeltildi (`706c1c91`): iki web metni de
artık kurulu sürümün ve verilerinin değiştirilmediğini söyler.

### Kurulumda ve güncellemeden önce meşgul paket yöneticisi (upd8 F1/F2, 2026-10-01)

Bileşen ve sözleşme testleriyle kaynak durumu; Ubuntu'da gerçek sistem denemesi
bekliyor. Aynı tarihli dayanıklılık sözleşmesi girdisine bakın.

- **Boştaki PackageKit hizmeti artık engellemez.** Ubuntu'da apt, her paket
  işleminden sonra PackageKit'i başlatır ve o yaklaşık beş dakika boşta kalır.
  Kurulum adımları, güncelleme başlatma, hizmetler sayfasının hazırlık bilgisi ve
  güncelleme/geri alma denetimleri bu boştaki hizmet için artık "paket yöneticisi
  meşgul" demez. Gerçekten bir paket işi çalışırken yine der: apt, dpkg ve
  listedeki diğer araçlar ya da alt süreci veya apt/dpkg kilidi olan PackageKit.
- **Gerçek bir paket işi çalışırken sahibin gördüğü.** Bu nedenle reddedilen bir
  kurulum adımı, posta profili ya da güvenlik duvarı adımı artık, nedeni yalnız
  panel günlüğünde kalan `mail_profile_install_failed` /
  `server_setup_firewall_failed` yerine `HOST_MUTATION_BUSY` kodunu ve var olan
  "Bu sunucunun paket yöneticisi meşgul — CelikPanel dışında bir şey paket kuruyor
  ya da güncelliyor. Bir dakika sonra yeniden deneyin." cümlesini gösterir.
  - Kim işlem yapar: paket işi dışında kimse; iş sunucu sahibinin ise ve bitmiyorsa
    sunucu sahibi.
  - Devam: kurulum kendiliğinden sürmez; iş bittikten sonra yeni bir kurulum planı
    inceleyip başlatın (tamamlanan adımlar korunur). Güncelleme
    `package_manager_busy` metnini korur: yeniden başlatın.

Yapılmayan: kurulum sihirbazında `HOST_MUTATION_BUSY` için başlık yok; genel
"Gerekli bir kontrol tamamlanmadı" metnini ve yukarıdaki cümleyi "Ayrıntılar"
altında gösterir (web eşlemesi gerekir). 2026-10-01'de düzeltildi (`fb04289b`).
Engelleyen iş adlandırılmaz. Reddedilen kurulum adımı kendiliğinden bekleyip
yeniden denemez.

2026-10-01'de düzeltildi (upd9 F1-F3; bileşen testleri, Ubuntu'da gerçek sistem
denemesi yeniden bekliyor). Ubuntu 24.04'te yukarıdaki boştaki hizmet yine de
engelliyordu: kural yanlış PackageKit arka uç dosya adını arıyordu; artık
Ubuntu'nunkini tanır.

- **Gerçek paket etkinliği nedeniyle reddedilen kurulum adımı.** Panel'in
  ("Ayrıntılar" altında gösterilen) cümlesi artık "This server's package manager
  is busy — a package task is still running on this server. Wait for it to
  finish, then try again." İş CelikPanel'in kendi önceki adımı olabilir ve süresi
  bilinmez; bu yüzden cümle artık "CelikPanel dışında" ya da "bir dakika" demez.
  Sihirbaz başlığı değişmedi.
- **Gerçek paket etkinliği nedeniyle reddedilen güncelleme başlatma.** Sahip genel
  ve çevrilmemiş "the update service did not accept this request"
  (`PANEL_UPDATE_START_REFUSED`) yerine `HOST_MUTATION_BUSY`, `package_manager_active`
  nedeni ve kendi dilinde paket yöneticisi cümlesini alır. Kim işlem yapar: paket
  işi dışında kimse. Devam: güncelleme kartı sunucuyu hazır gösterene dek bekleyin,
  sonra güncellemeyi yeniden başlatın; hiçbir şey kurulmadı ya da kaydedilmedi.
  Nedeni göndermeyen eski Agent genel metni korur.
- Yapılmayan: tarayıcının `HOST_MUTATION_BUSY` / `package_manager_active` katalog
  cümlesi (EN ve TR) hâlâ "CelikPanel dışında" ve "bir dakika" der; `web/`
  içinde aynı yeniden yazım gerekir.

### Güncelleme sunucuyu tutarken posta başlangıç işi (upd11 F2, 2026-10-02)

Bileşen testleriyle kaynak durumu; gerçek sistem denemesi bekliyor. Aynı tarihli
dayanıklılık sözleşmesi girdisine bakın. Yalnız günlük (her Panel günlük satırı
gibi İngilizce); hiçbir ekran değişmedi.

- **Mevcut neden.** Bir güncelleme ya da geri alma içinde başlayan Panel, posta
  sertifikası (SNI) kümesini yayımlayamaz ve Postfix posta filtrelerini
  besteleyemez, çünkü güncelleme sunucuyu hâlâ tutar. `certificate startup
  reconcile: certificate dependents: … still running; …` ve `milter wiring at
  startup: … still running` başlangıç satırları artık "the Panel retries this by
  itself every 30 seconds for up to 10 minutes once no other server change is
  running; nothing needs to be done now" ile biter. Posta bu arada mevcut
  yapılandırmasıyla çalışmayı sürdürür.
- **Kim işlem yapar.** Güncelleme biterken kimse.
- **Nasıl devam eder.** Kendiliğinden: tek satır `startup mail work, attempt N of
  20: mail certificate publication completed (…)` / `mail filter wiring
  completed (…)`. Doğrulanmış bir hata o satırda bir kez adlandırılır ("failed: …;
  it is not retried now and runs again at the next Panel start (sudo systemctl
  restart celikpanel-panel)") ve yinelenmez.
- **Vazgeçerse.** Sunucu 10 dakika boyunca serbest kalmazsa satır, işin hâlâ
  yapılmadığını, bu denemelerin hiçbir şeyi değiştirmediğini ve postanın
  çalışmayı sürdürdüğünü söyler; diğer iş bittikten sonra sunucu yöneticisi
  `sudo systemctl restart celikpanel-panel` çalıştırır; SSL sayfası "posta TLS
  eşitlemesi tamamlanmadı" diyen bir alan adı orada "Etkinleştirmeyi yeniden
  dene"yi de kullanabilir.

Yapılmayan: hiçbir ekran ertelemeyi göstermez; Panel başlangıcında kendi posta
adımı reddedilen bir sertifika yenilemesi hâlâ alan adının "Etkinleştirmeyi
yeniden dene" işlemini ya da bir sonraki Panel başlangıcını bekler.

### Kurulum sırasında planlı sertifika devri: bilinmeyen sonuç ekranları yerine yönlendirme (2026-10-08)

Birim, sözleşme ve bağlanmış bileşen testleriyle kaynak durumu; gerçek sistem
denemesi yapılmadı. Ekranlar 8 Ekim 2026'da gerçek bir tarayıcıda, yerel bir
taklit sunucuya karşı incelendi ve düzeltildi (sonraki kaydın sonundaki
"Tarayıcı incelemesi" bölümüne bakın). v0.1.0-alpha.81 çalıştıran kurulu bir
Ubuntu sunucusunda, `https://<sunucu-IP>:2083` adresinden oturum açmış bir sahip
tarafından bulundu. Etkilenen sözleşme maddeleri: dayanıklılık ilkeleri 2 ve 6
(P0.2 kapsamı); hiçbir kabul maddesi kapanmadı.

**Sahibin gördüğü.**

1. İlk deneme: "Bileşeni hazırla: Nginx" adımı genel başlıkla durdu: "Kurulum
   durdu, çünkü başka bir sunucu değişikliği veya paket işlemi hâlâ sürüyor…".
   Neyin meşgul olduğu söylenmedi. Dakikalar sonraki ikinci deneme çalıştı.
2. İkinci denemede "certbot kuruluyor" başlıklı bir katman "Bağlantı kesildi.
   Panel kilidi açılmadan yeniden bağlanılıyor…" ve "Sunucunun son durumu
   doğrulanamadı…" dedi; ardından tam sayfa "Panelin hazır olma durumu kontrol
   edilemedi" ekranı, ilgisiz bir "Güncelleme ve kurtarma durumu: Güncelleme
   doğrulandı" bölümünün üstünde göründü. Sayfa sonra kendiliğinden düzeldi ve
   "Sunucunuz hazır" gösterdi. Sunucuda hiçbir sorun yoktu.

**Sunucuda olan (koddan okundu, o sunucuda gözlenmedi).** "Panel erişimini
güvenceye al" adımı sertifikayı alır; Agent ardından paneli, sertifikayı sunması
için bir kez yeniden başlatır (`systemctl restart celikpanel-panel`); bu, adımın
kendi Agent işleri arasındaki bir boşlukta ya da adımın hemen ardından olur.
Panel çalışırken sertifika değiştirmez. Yeniden başlatmadan sonra alan adıyla
gelen bağlantı yeni sertifikayı alır; IP adresiyle gelen bağlantı başlangıçtaki
kendinden imzalı sertifikayı almayı sürdürür, bu yüzden IP adresinde açık sayfa
kendiliğinden yeniden bağlanır. Katman başta bir bağlantı kaybı değildi:
tarayıcı biten certbot adımını üstlenmişti ve ardından gelen katalog taraması,
kurulum sürdüğü sürece `server_setup_busy` ile reddedildi; katman bunu "bağlantı
kesildi" diye bildirdi. Tam sayfa, yeniden başlatmadan (`PANEL_STARTING`) geldi;
güncelleme bölümü tarayıcıda kayıtlı bir güncelleme kimliğini okur ve her
yöneticiye gösterilir.

**Ürünün artık söylediği.** Anahtarlar `web/src/i18n` altındadır; `{host}`
incelenen panel alan adıdır.

- *Adımdan önce ve adım sırasında, tarayıcı o alan adında değilken* (inceleme
  sayfasında ve ilerleme sayfasında adım listesinin üstünde tek blok, sakin
  yönlendirme yüzeyi, uyarı biçimi yok; tarayıcı incelemesine kadar inceleme
  sayfasında adım listesinin altında, 1440×900 ekranda görünür alanın dışında
  duruyordu):
  - `setup.handover.title` — TR "Bu kurulum sırasında panel bir kez yeniden
    başlar" · EN "The Panel restarts once during this setup"
  - `setup.handover.notice` — TR "“Panel erişimini güvenceye al: {host}” adımında
    panel sertifikasını alır ve onu kullanmaya başlamak için bir kez yeniden
    başlar. Bu sayfanın bağlantısı o sırada kısa süreliğine kesilir. Bu planlı
    bir durumdur: kurulum sunucuda devam eder ve bu sayfa kendiliğinden yeniden
    bağlanır. Sizin bir şey yapmanız gerekmez." · EN "At the step “Secure panel
    access: {host}”, the Panel gets its certificate and restarts once to start
    using it. This page then loses its connection for a short time. That is
    planned: setup continues on the server and this page reconnects by itself.
    You do not need to do anything."
  - `setup.handover.address` — TR "O adım bittikten sonra panel güvenli
    adresinden de açılabilir:" · EN "Once that step has finished, the Panel can
    also be opened at its secure address:"; aynı cümlenin devamında, oradaki
    sihirbaza giden bağlantı olarak `https://{host}:<port>`. Bu bir bilgidir,
    yapılacak bir iş değildir: bildirim az önce kimsenin bir şey yapması
    gerekmediğini söylemiştir (8 Ekim 2026 düzeltmesi; önceki metin "O adımdan
    sonra paneli güvenli adresinden açın:" / "After that step, open the Panel at
    its secure address:" idi).
  - `setup.handover.addressHelp` — TR "Orada yeniden giriş yapılır ve kurulum
    aynı ilerlemeyi gösterir. Tarayıcı o adreste sertifika uyarısı verirse adım
    henüz bitmemiştir; bu sayfa kurulumu kendiliğinden izlemeyi sürdürür." · EN
    "You sign in again there, and setup shows the same progress. If the browser
    warns about the certificate at that address, the step has not finished yet,
    and this page keeps following setup by itself." (8 Ekim 2026 düzeltmesi;
    önceki metin "…; bu sayfaya dönüp bekleyin." / "…; return to this page and
    wait." ile bitiyordu.)
  - `setup.handover.stepNote`, bildirim gösterilirken inceleme listesinde ve
    ilerleme listesinde o adımın satırında — TR "Panel burada bir kez yeniden
    başlar." · EN "The Panel restarts once here."
- *Bağlantı koptuğunda ve okunan son durum sertifika adımını en öne koyuyorsa*
  (çalışıyor; önceki bütün adımlar bitmiş ve sırada; ya da bitmiş ve sonraki
  hiçbir adım bitmemiş). "Kuruluma yeniden bağlanılıyor / Sonuç henüz
  doğrulanmadı…" metninin yerini alır:
  - `setup.handover.dropTitle` — TR "Panel bu adımda yeniden başlar" · EN "The
    Panel restarts at this step"
  - `setup.handover.drop` — TR "Kurulum {host} için panel erişimini güvenceye
    alırken bu sayfanın bağlantısı kesildi. Bu beklenen bir durumdur: panel,
    yeni sertifikasını kullanmaya başlamak için bu adımda bir kez yeniden
    başlar. Kurulum sunucuda devam eder ve bu sayfa kendiliğinden yeniden
    bağlanır. Kurulumu yeniden başlatmayın." · EN "This page lost its connection
    while setup was securing panel access for {host}. That is expected: the
    Panel restarts once at this step to start using its new certificate. Setup
    continues on the server and this page reconnects by itself. Do not start
    setup again."
  - `setup.handover.dropAddress` (yalnız başka adreste) — TR "Bu sayfa birkaç
    dakika içinde yeniden bağlanmazsa panelin güvenli adresinden devam edin:" ·
    EN "If this page has not reconnected after a few minutes, continue at the
    Panel’s secure address:"; aynı bağlantı ve yardım satırıyla. "Bu işleme
    yeniden bağlan" ikincil eylem olarak kalır; yalnızca okur.
  - Kim işlem yapar: kimse. Nasıl devam eder: kendiliğinden. Başka bir adımdaki
    kopma bilinmeyen sonuç metnini korur.
- *Panel başlarken tam sayfa*, yalnız bu tarayıcı planında bu adım bulunan bir
  kurulum başlatmışsa ve panelin kendisi o alan adı için yönetilen bir sertifika
  bildiriyorsa (`GET /api/v1/panel/access-address`):
  - `recovery.handoverTitle` — TR "Panel kurulum sırasında bir kez yeniden
    başlar" · EN "The Panel restarts once during setup"
  - `recovery.handoverHelp` — TR "Kurulum {host} için panel erişimini güvenceye
    aldı; panel yeni sertifikasını kullanmaya başlamak için bir kez yeniden
    başlar. Kurulum sunucuda devam eder. Bu sayfa kendiliğinden kontrol eder ve
    panel hazır olduğunda açılır; sizin bir şey yapmanız gerekmez." · EN "Setup
    secured panel access for {host}, and the Panel restarts once to start using
    its new certificate. Setup continues on the server. This page checks by
    itself and opens when the Panel is ready; you do not need to do anything."
  - `recovery.handoverAddress` (yalnız başka adreste) — TR "Dilerseniz panelin
    güvenli adresinden de devam edebilirsiniz:" · EN "You can also continue at
    the Panel’s secure address:"; bağlantıyla birlikte.
  - Güncelleme ve kurtarma durumu sayfada kalır, kendi başlığı altında kapalı
    durur; neden buymuş gibi gösterilmez. O sunucu bildirimi yoksa sayfa mevcut
    metnini korur.
- *Katman.* Biten bir kurulum adımı artık kurulumun geri kalanı boyunca katmanı
  "certbot kuruluyor / Bağlantı kesildi" ile tutmaz. Ardından gelen tarama
  `server_setup_busy` ile reddedildiğinde sayfa, işlemin son aşamasında kendisinin
  sakladığı taramayı okur (`GET /api/v1/managed-services`; sunucu yeniden
  yoklanmaz). Katman yalnızca bu kayıtlı tarama işlemin başladığı saniyeden eski
  değilse ve bileşeni kurulu gösteriyorsa bırakılır; taşıdığı katalog açık
  sayfalara yayımlanır ve olağan "kuruldu" iletisi gösterilir. Kayıtlı işlem tek
  bir yerde, doğrulayan bir snapshot'tan sonra silinir (8 Ekim 2026 düzeltmesi:
  ilk sürüm katmanı hiçbir snapshot olmadan, yalnızca redde dayanarak
  bırakıyordu). Kayıtlı tarama okunamaz ya da adımı doğrulamazsa katman mevcut
  metniyle kalır ve bir tarama kabul edilene dek yeniden denenir. Reddedilen ya
  da başarısız olan diğer her tarama yanıtı eskisi gibi ele alınır. Yeni katman
  metni yok.
- *Sunucu meşgul olduğu için reddedilen kurulum adımı.* Başarısız adım artık
  tipli nedeni (`error.reason`) taşır ve metin ondan seçilir; eski kayıtlar için
  Panel cümlesi yedek olarak kalır. Agent artık "kirayı başka bir Agent işi
  tutuyor" durumunu adlandırır (`agent_mutation_active`) — panelin başlangıçtan
  sonraki kısa işleri, bir sertifika etkinleştirmesi ya da bir yenileme böyle
  işler olarak çalışır — böylece sahip genel metin yerine
  `setup.blocker.changeBusy` metnini okur. 8 Ekim 2026 tarayıcı incelemesinden
  beri neden, ilerleme görünümünün tek başlığıdır; gövdesi hemen altında, sakin
  yönlendirme yüzeyinde durur (tutulan sunucuda: dikkat tonu); "Düzeltilmiş
  planı incele" eylemi o bloğun içindedir ve "Teknik ayrıntılar" altında kapalı
  durur. Genel başlık, iki genel paragraf ve hata rengi bu durumda gösterilmez.
  Başlık · gövde, önce TR sonra EN:
  - `setup.blocker.packageBusyTitle` "Kurulum durdu: bu sunucuda başka bir paket
    işlemi sürüyor" · `setup.blocker.packageBusy` "Diğer işlem otomatik bir
    güncelleme olabilir. Bu bir arıza değil. Bitmesini bekleyin, ardından
    Düzeltilmiş planı incele’yi seçip kurulumu yeniden başlatın. Tamamlanan
    adımlar korunur." — "Setup stopped: another package task is running on this
    server" · "The other task may be an automatic update. Nothing is wrong. Wait
    for it to finish, then choose Review a revised plan and start setup again.
    Steps that already finished are kept."
  - `setup.blocker.changeBusyTitle` "Kurulum durdu: bu sunucuda başka bir
    CelikPanel değişikliği sürüyor" · `setup.blocker.changeBusy` "O değişikliğin
    tamamlanmasını bekleyin, ardından Düzeltilmiş planı incele’yi seçip kurulumu
    yeniden başlatın. Tamamlanan adımlar korunur." — "Setup stopped: another
    CelikPanel change is still running on this server" · "Wait for that change
    to finish, then choose Review a revised plan and start setup again. Steps
    that already finished are kept."
  - `setup.blocker.hostHeldTitle` "Kurulum durdu: tamamlanmamış bir değişiklik
    bu sunucuyu hâlâ tutuyor" · `setup.blocker.hostHeld` "Bu durum beklemekle
    geçmez. Sunucu yöneticisi sunucuyu yeniden başlatır, ardından Düzeltilmiş
    planı incele’yi seçip kurulumu yeniden başlatır; tamamlanan adımlar korunur.
    Yeniden başlatmadan sonra yine olursa incelenmesi gerekir." — "Setup
    stopped: an unfinished change is still holding this server" · "Waiting will
    not clear it. The server administrator restarts the server, then chooses
    Review a revised plan and starts setup again; steps that already finished
    are kept. If the hold returns after the restart, it needs investigating."
  - Tipli neden yoksa: `setup.blocker.hostBusyTitle` "Kurulum durdu: bu sunucu
    başka bir değişiklikle meşgul" · `setup.blocker.hostBusy` "Başka bir sunucu
    değişikliği veya paket işlemi hâlâ sürüyor. Tamamlanmasını bekleyin,
    ardından Düzeltilmiş planı incele’yi seçip kurulumu yeniden başlatın.
    Tamamlanan adımlar korunur." — "Setup stopped: this server is busy with
    another change" · "Another server change or package task is still running.
    Wait for it to finish, then choose Review a revised plan and start setup
    again. Steps that already finished are kept."
- *İlerleme görünümünde her durum için tek başlık* (8 Ekim 2026). Bölüm başlığı
  ile yönlendirme bloğunun başlığı neredeyse aynı şeyi iki kez söylüyordu
  ("Kurulum için işlem gerekiyor" altında "Devam etmek için işlem gerekiyor").
  Duran, bekleyen ya da sonucu doğrulanan kurulum artık bir kez, yönlendirme
  başlığıyla adlandırılır (`setup.guide.failedTitle`, `setup.guide.waitTitle`,
  `setup.guide.confirmTitle`, `setup.licenseWaiting`,
  `setup.guide.buildChangedTitle`); altındaki blok ilgili adımla başlar. Süren
  kurulum "Sunucunuz hazırlanıyor" altında "Bu adımda ne yapılacak?" başlığını
  korur. Duran kurulumda "Düzeltilmiş planı incele" eylemi, bildirilen hatanın
  ardından ve adım listesinin altında değil üstünde durur. Hata rengi yalnızca
  duran kurulumda kullanılır; karşılanmamış bir önkoşul ve henüz doğrulanan bir
  sonuç olağan metin renkleriyle çizilir.

**Kayıt biçimi.** `error.reason`, kurulum yürütme kaydında ve API'de isteğe bağlı
bir alandır; eski kayıtlar ve yeni kaydı okuyan eski bir Panel etkilenmez. Alt
işlem satırı hâlâ yalnız kod ve cümle saklar; nedeni Panel'de cümleden geri
okunur. Tarayıcının kurulum başlangıç işaretine isteğe bağlı bir `handover`
alanı eklenir. Geçiş (migration) yok.

**Ele alınmayan.**

- 2026-10-08'de neyin meşgul olduğu saptanmadı; o sunucunun Agent günlüğü
  gerekir. Agent'ın sahibini belirleyemediği bir kilit ya da bir güncellemenin
  sürüm kapısı hâlâ genel başlığı verir.
- Reddedilen adım kurulumu hâlâ durdurur; kendiliğinden bekleyip devam etmez.
- Engelleyen iş yalnız türüyle adlandırılır ("başka bir CelikPanel değişikliği"),
  ne yaptığıyla değil.
- Bir kurulum adımı kurulurken sekme yeniden odak alırsa katman sihirbazı hâlâ
  örtebilir.
- Başlangıçtaki kendinden imzalı sertifika yoksa, süresi dolmuşsa ya da IP adresi
  içermiyorsa IP adresindeki sayfa yeniden başlatmadan sonra yeniden bağlanamaz;
  bildirim o durumda güvenli adres bağlantısına dayanır. Denenmedi.
- Tam sayfada, aynı kurulumda sonraki bir adım bitmeden gerçekleşen ikinci bir
  panel yeniden başlatması da bu yeniden başlatma olarak açıklanır.
- Gerçek sunucuda doğrulanmadı: yeniden başlatmanın adım listesine göre
  zamanlaması ve tam sayfanın on saniyelik yeniden denetimi. Metinlerin yerinde
  görünümü tarayıcıda yalnızca taklit sunucuya karşı görüldü (aşağıdaki
  "Tarayıcı incelemesi").

### Erişim ve hazır olma kontrolleri sayfayı korur: açıklanan bekletme, kontrol durumu, sona eren oturum (2026-10-08)

Kaynak durumu, bileşen testleriyle; gerçek sistem koşusu yok. Ekranlar 8 Ekim
2026'da gerçek bir tarayıcıda, yerel bir taklit sunucuya karşı incelendi ve
düzeltildi (aşağıdaki "Tarayıcı incelemesi"). v0.1.0-alpha.81 çalışan kurulu
bir sunucunun sahibi tarafından bulundu.
Etkilenen sözleşme maddeleri: dayanıklılık ilkeleri 2, 3 ve 6 (P0.2 kapsamı);
hiçbir kabul işi kapanmaz. Mekanizma ve değişikliğin tamamı
[dayanıklılık sözleşmesinde](RESILIENCE-CONTRACT.tr.md#açık-sayfayı-yalnızca-bilinen-olumsuz-erişim-sonucu-değiştirir-p02-2026-10-08).

**Sahibin gördüğü.** Bir sayfadan bir süre ayrıldıktan sonra: tam ekran "Lisans
durumu kontrol edilemedi" ve "Panel erişimini kontrol et"; altında, günler önce
bitmiş bir güncelleme için "Güncelleme ve kurtarma durumu: Güncelleme
doğrulandı". Dönünce panel yeniden açıldı; açık pencere, yazılanlar ve seçili
sekme yoktu. Lisans baştan sona geçerliydi.

**Ürün şimdi ne diyor.** Anahtarlar `web/src/i18n/screens` içindedir; yalnızca
açık bir sayfanın üzerinde ya da ardından gösterilir.

- *Sekme gizliyken süresi dolan karar ya da 1,5 sn içinde yanıtlanan okuma:*
  hiçbir şey gösterilmez. Okuma yanıtlanana kadar sayfa kullanılamaz.
- *Okuma 1,5 sn sonra yanıtlanmadı* (sayfanın üzerinde katman, hiçbir şey
  başarısız olmadı): başlık `recovery.checkingTitle`, TR "Panel erişimi kontrol
  ediliyor" · EN "Checking panel access"; `accessHold.waitingHelp`, TR "Panel
  henüz yanıt vermedi. Yanıt verir vermez bu sayfa kaldığı yerden devam eder." ·
  EN "The Panel has not answered yet. This page continues where it was as soon as
  it does."
- *Okuma erişimi doğrulamadan yanıtlandı* (önce neden):
  - Lisans sonucu okunamadı: `accessHold.licenseTitle`, TR "Panel erişimi az önce
    doğrulanamadı" · EN "Panel access could not be confirmed just now";
    `accessHold.licenseHelp`, TR "CelikPanel az önce bu sunucunun lisans sonucunu
    okuyamadı. Bu, lisansınızın eksik veya süresinin dolmuş olduğu anlamına
    gelmez." · EN "CelikPanel could not read the license result for this server a
    moment ago. This does not mean your license is missing or expired."
  - Hazır olma durumu okunamadı: `accessHold.availabilityTitle`, TR "Panel az
    önce yanıt vermedi" · EN "The Panel did not answer just now";
    `accessHold.availabilityHelp`, TR "CelikPanel panelin hazır olduğunu
    doğrulayamadı. Panel yeniden başlıyor olabilir." · EN "CelikPanel could not
    confirm that the Panel is ready. It may be restarting."
  - Oturum okunamadı: `accessHold.authTitle`, TR "Oturumunuz az önce
    doğrulanamadı" · EN "Your session could not be confirmed just now";
    `accessHold.authHelp`, TR "CelikPanel az önce oturumunuzu okuyamadı. Bu,
    oturumunuzun kapatıldığı anlamına gelmez." · EN "CelikPanel could not read
    your session a moment ago. This does not mean you were signed out."
  - Panel başlatıldığını bildiriyor: mevcut `recovery.startingTitle`, TR "Panel
    başlatılıyor" · EN "The panel is starting"; `recovery.startingHelp` ile,
    artık TR "Sunucu panel erişimini hazırlıyor. Bu sayfa hazır olma durumunu
    otomatik kontrol eder." · EN "The server is preparing panel access. This page
    checks readiness automatically." ("Güncellemenizin kaydedilmiş son sonucunu
    aşağıda inceleyebilirsiniz." / "You can inspect the last recorded result of
    your update below." cümlesi çıkarıldı; çünkü blok artık her zaman orada
    değil).
  - Kurulumun planlı sertifika yeniden başlatması sırasında mevcut
    `recovery.handoverTitle`, `recovery.handoverHelp` ve
    `recovery.handoverAddress` sihirbazın üzerinde kullanılır.
- *Kim işlem yapar ve iş nasıl sürer* (nedenin altında, planlı yeniden başlatma
  dışında): `accessHold.resume`, TR "Şimdilik bir şey yapmanız gerekmiyor.
  CelikPanel kendiliğinden yeniden kontrol eder. Erişim doğrulandığında bu sayfa,
  yazdıklarınızla birlikte kaldığı yerden devam eder. O zamana kadar bu sayfada
  değişiklik yapılamaz." · EN "You do not need to do anything yet. CelikPanel
  checks again by itself. When access is confirmed, this page continues where it
  was, with what you typed. Until then nothing on this page can be changed."
  (8 Ekim 2026'dan beri aralık söylenmez: metin "birkaç saniyede bir" diyordu;
  oysa lisans okuması 5 sn'de, oturum ve hazır olma okuması 10 sn'de bir
  yinelenir.) Eylem: mevcut `recovery.retry`, TR "Panel
  erişimini kontrol et" · EN "Check panel access" (sahibin istediği okuma
  sürerken `recovery.checking`, "Kontrol ediliyor…" / "Checking…"). Yalnızca
  okur; hiçbir şey başlatmaz.
- *30 sn sonra hâlâ bilinmiyor:* `accessHold.prolonged`, TR "Bu durum yarım
  dakikadan uzun sürdü. Beklemeyi sürdürebilirsiniz, otomatik kontrol devam eder;
  dilerseniz CelikPanel’i yeniden yükleyebilirsiniz. Yeniden yüklemek, bu sayfada
  yazıp kaydetmediğiniz her şeyi siler." · EN "This has taken longer than half a
  minute. You can keep waiting, and the automatic check continues, or you can
  reload CelikPanel. Reloading discards anything you typed on this page and did
  not save."; kontrolün yanında mevcut `app.reload`, TR "CelikPanel’i yeniden
  yükle" · EN "Reload CelikPanel".
- *Güncelleme ve kurtarma durumu* (`recovery.operationTitle`), katmanda ve erişim
  ile hazır olma sayfalarında yalnızca süren, başarısız olan, başarısızlıktan
  sonra geri alınan ya da okunamayan kayıtlı işlem için görünür. Doğrulanmış
  güncelleme ve kayıtlı işlemi olmayan tarayıcı orada hiçbir şey göstermez.
- *İlk yükleme ve girişten sonra:* oturum ve hazır olma okumaları sürerken sayfa
  `recovery.checkingTitle` ile `recovery.checkingHelp` gösterir (TR "Oturumunuz
  ve panelin hazır olma durumu doğrulanıyor. Bu kontrol sunucuda bir işlem
  başlatmaz." · EN "Confirming your session and panel readiness. This check does
  not start a server operation."; **2026-10-10'dan beri yanıt vermemiş ilk okuma
  bunun yerine sessiz zemini, sonra `recovery.waitingHelp` cümlesini gösterir;
  bu cümle yalnız sayfa doğrulanmış oturum olmadan yeniden okurken görünür,
  aşağıdaki o tarihli girdilere bakın**). `recovery.availabilityTitle` ("Panelin hazır
  olma durumu kontrol edilemedi" / "Panel readiness could not be checked") için
  başarısız olmuş bir okuma gerekir. Bu sayfalar kendiliğinden yeniden okur
  (oturum ve hazır olma 10 sn'de, lisans sonucu 5 sn'de bir) ve artık sahibinden
  yalnızca yeniden kontrol etmesini istemek yerine bunu söyler (8 Ekim 2026):
  - `recovery.authHelp` — TR "CelikPanel şu anda oturumunuzu doğrulayamıyor. Bu
    sayfa kendiliğinden yeniden kontrol eder; dilerseniz şimdi de kontrol
    edebilirsiniz. Oturumunuz ve panel erişimi doğrulanana kadar yönetim kapalı
    kalır." · EN "CelikPanel cannot confirm your session right now. This page
    checks again by itself; you can also check now. Management stays closed
    until your session and panel access are verified."
  - `recovery.availabilityHelp` — TR "Oturumunuz doğrulandı ancak panelin hazır
    olup olmadığı bilinmiyor. Bu sayfa kendiliğinden yeniden kontrol eder ve
    sunucu hazır olduğunu ve erişimi doğruladığında açılır. Dilerseniz şimdi
    kontrol edebilir veya sayfayı yenileyebilirsiniz." · EN "Your session was
    verified, but panel readiness is unknown. This page checks again by itself
    and opens once the server confirms readiness and access. You can also check
    now or reload the page."
  - `recovery.licenseHelp` — TR "Lisans sonucu alınamıyor. Bu, lisansınızın
    eksik veya süresi dolmuş olduğunu göstermez. Bu sayfa kendiliğinden yeniden
    kontrol eder; sunucu erişimi doğruladığında yönetim açılır. Dilerseniz şimdi
    de kontrol edebilirsiniz." · EN "The license result is unavailable. This
    does not establish that your license is missing or expired. This page checks
    again by itself, and management opens once the server confirms access. You
    can also check now."
- *Kullanılan sayfanın altında oturum sona erdi* (doğrulanmış 401), giriş
  formunun üstünde: `accessHold.sessionEnded`, TR "Oturumunuz sona erdi.
  Bulunduğunuz sayfaya dönmek için giriş yapın. Orada yazıp kaydetmediğiniz
  bilgiler korunmadı." · EN "Your session ended. Sign in to return to the page
  you were on. Anything you had typed there and not saved was not kept." Kim
  işlem yapar: sahip. Devam: girişten sonra aynı adres. Çıkış yapıldığında neden
  gösterilmez.
- *Güncellemeden sonra arayüzün bir parçası yüklenemedi*, sayfa yeniden
  yüklenmeden önce 7 sn boyunca, her şeyin üstünde duran ortak pencere olarak
  (8 Ekim 2026 düzeltmesi: 4 sn boyunca üstte tek satırdı; telefonda açık bir
  pencerenin başlığını örtüyor ve kaydedilmemiş girdinin kaybolacağını
  söylemiyordu): `accessHold.updateReloadTitle`, TR "Bu sayfa birazdan yeniden
  yüklenecek" · EN "This page is about to reload"; `accessHold.updateReload`, TR
  "CelikPanel’in bir bölümü yüklenemedi; büyük olasılıkla bu sekme açıkken
  CelikPanel güncellendi. Güncel sürümü yüklemek için bu sayfa birazdan yeniden
  yüklenir. Bu sayfada yazıp kaydetmediğiniz her şey kaybolur." · EN "A part of
  CelikPanel could not be loaded, most likely because CelikPanel was updated
  while this tab was open. This page reloads in a moment to load the current
  version. Anything you typed on this page and did not save is lost." Eylem:
  hemen yeniden yüklemek için mevcut `app.reload`. Altındaki sayfa artık
  kullanılamaz. Neden, bilinen olarak değil olası olarak belirtilir.

**Bilinen olumsuz sonuçlar değişmedi:** eksik, süresi dolmuş ya da geçersiz
olduğu bildirilen lisans yine etkinleştirme sayfasını (yönetici) ya da yöneticiye
başvurma iletisini (diğer roller) gösterir.

**Ele alınmayan.**

- Metin parçası gelmemişse katman yalnızca "Panel erişimi kontrol ediliyor"
  başlığını, kabuğun yardım satırını ve kontrolü gösterir; sona eren oturumun
  nedeni ve yeniden yükleme satırı o durumda gösterilmez.
- Yüklenemeyen parçadan sonraki yeniden yükleme reddedilemez: duyurulur ve
  yalnızca öne alınabilir.
- Katmanın altında kendi isteği reddedilen sayfa bunu kendisi ele alır; sayfa
  sayfa incelenmedi.
- Gönderilmemiş girdi gerçek bir yeniden girişte korunmaz.
- Gerçek sunucuda doğrulanmadı. Tek bir tarayıcıda, taklit sunucuya karşı
  görüldü: metinlerin yerinde görünümü, 1,5 sn ve 30 sn adımları, odağın dönüşü
  ve gizli sekmenin zamanlayıcıları (aşağıya bakın).
- Katman ortalanır; bu yüzden kendi kutusu, altında açık duran bir pencerenin
  ortasını hâlâ örter. Çevresi loş ve okunur kalır.

**Tarayıcı incelemesi (8 Ekim 2026).** Bu tarihin iki değişikliği de gerçek,
kurulu bir Chrome'da, Panel API'sinin yerel adresteki bir taklidine karşı
incelendi (`web/tools/browser-inspect`): kurulu sunucu, lisans hizmeti, gerçek
sertifika ve gerçek yeniden başlatma yok. `8a65d4ca` üzerindeki ilk geçiş, hiçbir
bileşen testinin göstermediği sekiz kusur buldu; bunlar aynı değişiklikte
düzeltildi ve geçiş düzeltilmiş kaynakta yinelendi.

- *Bulunan ve düzeltilen.* Planlı yeniden başlatma bildirimi "Sizin bir şey
  yapmanız gerekmez" deyip ardından sahibine başka bir adresi açmasını
  söylüyordu; inceleme sayfasında görünür alanın altındaydı. Güvenli adres
  sözcüğün içinden, telefonda `https://` içinden bölünüyordu; artık tek
  parçadır ve noktadan ya da porttan önce bölünür. Sunucu meşgul olduğu için
  reddedilen adım nedenini üçüncü sırada, neredeyse aynı iki başlığın ve iki
  genel paragrafın altında, hata renginde gösteriyor, eylemi adım listesinin
  altında kalıyordu. Bekletme katmanının başlığı bir denetim gibi odak halkası
  çiziyordu. "Kontrol ediliyor" katmanında iki çizgi arasında boş bir şerit
  vardı. Açık bir pencerenin üstündeki katman ikinci bir karartma ekliyor,
  korunduğunu söylediği sayfa okunamıyordu; katman ya da yeniden yükleme
  penceresi çizilirken artık tek karartma odur; bileşen işlemi katmanının ve
  güncelleme kilidinin üstünde çizilir ve klavye odağını ikisine karşı da
  tutar. Etkinleştirme sayfası, lisans kararının yanında "Güncelleme ve kurtarma
  durumu — Bu tarayıcıda kayıtlı güncelleme işlem kimliği yok…" gösteriyordu;
  diğer kapılar gibi artık o bölümü yalnızca bitmemiş bir işlem için çizer.
- *Ayrıca düzeltilen, bugünkü sunucuyla ulaşılamayan.* Erişim yolunun kendi
  verdiği kodlu ret artık kapıdan o yolu yeniden okumasını istemez; erişim
  bilinmezken reddedilen bir istek, 5 sn'lik yeniden kontrolden daha sık okuma
  başlatamaz. Erişim yolunda yapay bir 503 ile tarayıcı o yolu 28,7 sn'de
  10.581 kez okumuştu; sunucu o yolu 200 ve tipli bir gövdeyle yanıtlar.
- *Kapsanan.* Masaüstü 1440×900 ve telefon 390×844, Türkçe ve İngilizce, açık
  ve koyu: bildirimle inceleme ve ilerleme, yeniden başlatma ve devamı; başka
  bir adımda kopan bağlantı; her tipli neden için ve nedensiz meşgul sunucu;
  başarısız kurulum, başarısız güvenlik duvarı adımı, karşılanmamış DNS
  önkoşulu, lisans beklemesi, süren kurulum ve doğrulanan sonuç; yazılmış girdisi
  olan bir pencerenin üstünde bekletme (sessiz dönüş, başarısız okuma, fare ve
  klavye, 30 sn sonra yeniden yükleme önerisi, yavaş okuma, kopan bağlantı,
  reddedilen istek), bileşen işlemi katmanının üstünde ve güncelleme kilidiyle
  birlikte bekletme; yeniden yükleme penceresi; adresi gösteren dört yerin
  hepsinde uzun bir alan adı; bilinen olumsuz kapı; yavaş ve başarısız
  okumalarla ilk yükleme; sona eren oturum.
- *Kapsanmayan.* Gerçek sunucu, sertifika ya da yeniden başlatma; Safari,
  Firefox, ekran okuyucu, dokunmatik cihaz; taklit temalar; yönetici dışındaki
  roller; katmanın altında Alan Adları dışındaki sayfalar. Bekletme başladığında
  güncelleme kilidi bırakılır (izleyici eskisi gibi duraklar); bu yüzden katman
  kilitle birlikte yalnızca kilit ayrılırken görüldü. Koyu temada tek
  karartmanın altındaki sayfa loştur: başlıklar ve denetimler okunur, küçük
  soluk metin ancak dikkatle.

### Okunamayan ya da sayfa yüklendikten sonra değişen geçerli ayarlar (2026-10-08)

Bileşen testleriyle kaynak durumu; gerçek sistem denemesi yok. Aynı tarihli
dayanıklılık sözleşmesi girdisine bakın. Üç ekran: sunucu posta politikası
(Postfix sayfası), bir alan adının otomatik yedekleri ve bir alan adının
zamanlanmış görevleri. Bundan önce başarısız bir okuma varsayılanları ya da
"Zamanlanmış görev yok" yazısını gösteriyor, tek bir Kaydet ya da eklenen tek bir
görev sahibin gerçekte sahip olduğunun yerine geçiyordu.

Bu ekranlardaki kural: sunucunun geçerli durumu bilinene kadar hiçbir şey ayar,
"kapalı" durumu ya da boş liste olarak gösterilmez ve hiçbir kayıt
varsayılanlardan kurulmaz. Aşağıdaki her ret herhangi bir değişiklikten önce
gelir.

- **Okunuyor (bekleme; kimse işlem yapmaz).** Formun ya da listenin yerinde:
  - EN: "Reading the current settings from the server…"
  - TR: "Geçerli ayarlar sunucudan okunuyor…"
- **Okunamadı (bilinmeyen sonuç).** Form yok, liste yok, Kaydet yok. Bildirim
  ekranı adlandırır, hiçbir şeyin değiştirilmediğini söyler ve yeniden okuyan,
  hiçbir şeyi değiştirmeyen **Retry** / **Tekrar dene** eylemini sunar.
  - Posta politikası, EN: "The current mail policy could not be read from the
    server, so no settings are shown and nothing can be saved here. Nothing was
    changed. Try again; if it keeps failing, check on the server that Postfix is
    running (sudo systemctl status postfix)."
  - Posta politikası, TR: "Geçerli posta politikası sunucudan okunamadı; bu
    yüzden ayarlar gösterilmiyor ve buradan kayıt yapılamıyor. Hiçbir şey
    değiştirilmedi. Tekrar deneyin; sorun sürerse sunucuda Postfix’in çalıştığını
    denetleyin (sudo systemctl status postfix)."
  - Otomatik yedekler, EN: "The automatic backup settings for this domain could
    not be loaded, so they are not shown and cannot be changed here. Nothing was
    changed; an existing schedule stays as it is. Try again."
  - Otomatik yedekler, TR: "Bu domain'in otomatik yedek ayarları yüklenemedi; bu
    yüzden gösterilmiyor ve buradan değiştirilemiyor. Hiçbir şey değiştirilmedi;
    var olan bir zamanlama olduğu gibi duruyor. Tekrar deneyin."
  - Zamanlanmış görevler, EN: "The scheduled tasks of this domain could not be
    read from the server, so the list is not shown and tasks cannot be added or
    changed here. Nothing was changed; the tasks already on the server are
    untouched. Try again."
  - Zamanlanmış görevler, TR: "Bu domain'in zamanlanmış görevleri sunucudan
    okunamadı; bu yüzden liste gösterilmiyor ve buradan görev eklenemiyor ya da
    değiştirilemiyor. Hiçbir şey değiştirilmedi; sunucudaki görevlere dokunulmadı.
    Tekrar deneyin."
  - Cron eksikse bu bildirim değil, kendi doğrulanmış yanıtı gösterilir
    (`CRON_NOT_INSTALLED`, 2026-10-01 girdisi).
- **Sayfa yüklendikten sonra sunucuda değişti (doğrulanmış ret,
  `409 SETTINGS_CHANGED`; sürümsüz bir kayıt, `409 SETTINGS_VERSION_REQUIRED`,
  aynı biçimde gösterilir).** Bildirim formun üstünde ekranda kalır, yazılan
  görünür kalır, Kaydet devre dışıdır ve tek eylem yeniden yükler: **Reload
  current settings** / **Geçerli ayarları yeniden yükle** (zamanlanmış görevlerde
  **Reload the list** / **Listeyi yeniden yükle**). Kim işlem yapar: ekranın
  başındaki kişi. Hiçbir şey kendiliğinden yeniden denenmez.
  - Posta politikası, EN: "The mail policy changed on the server after this page
    loaded, so nothing was saved. What you entered is still shown below. Reload
    the current settings, then make your change again."
  - Posta politikası, TR: "Posta politikası bu sayfa yüklendikten sonra sunucuda
    değişti; bu yüzden hiçbir şey kaydedilmedi. Girdikleriniz aşağıda duruyor.
    Geçerli ayarları yeniden yükleyin, sonra değişikliğinizi tekrar yapın."
  - Otomatik yedekler, EN: "The automatic backup settings changed on the server
    after this page loaded, so nothing was saved. What you chose is still shown
    below. Reload the current settings, then make your change again."
  - Otomatik yedekler, TR: "Otomatik yedek ayarları bu sayfa yüklendikten sonra
    sunucuda değişti; bu yüzden hiçbir şey kaydedilmedi. Seçtikleriniz aşağıda
    duruyor. Geçerli ayarları yeniden yükleyin, sonra değişikliğinizi tekrar
    yapın."
  - Zamanlanmış görevler, EN: "The scheduled tasks changed on the server after
    this list loaded, so nothing was changed. Reload the list, then try again; a
    task you were typing stays in the form."
  - Zamanlanmış görevler, TR: "Zamanlanmış görevler bu liste yüklendikten sonra
    sunucuda değişti; bu yüzden hiçbir şey değiştirilmedi. Listeyi yeniden
    yükleyin, sonra tekrar deneyin; yazmakta olduğunuz görev formda kalır."
- **Panel'in yeniden yazmayacağı DNSBL (eksik önkoşul; yüklemede gösterilir).**
  DNSBL denetimlerinin yerini gerekçe ve sahibin eylemi alır; ileti boyutu ve hız
  sınırı düzenlenebilir kalır. Kim işlem yapar: sunucu sahibi, `main.cf` içinde.
  - Başka bir ayara başvuruyor, EN: "DNSBL cannot be changed from this page: the
    recipient restrictions in Postfix refer to another setting ($name), so
    CelikPanel cannot tell which checks they contain and will not rewrite them."
    TR: "DNSBL bu sayfadan değiştirilemiyor: Postfix’teki alıcı kısıtları başka
    bir ayara ($ad) başvuruyor; CelikPanel hangi denetimleri içerdiklerini
    bilemediği için onları yeniden yazmaz."
  - Kesin olarak okunamıyor, EN: "DNSBL cannot be changed from this page:
    CelikPanel could not read the recipient restrictions in Postfix with
    certainty (an unclosed brace, or reject_rbl_client without a zone) and will
    not rewrite them." TR: "DNSBL bu sayfadan değiştirilemiyor: CelikPanel,
    Postfix’teki alıcı kısıtlarını kesin olarak okuyamadı (kapanmamış bir süslü
    ayraç ya da bölgesi olmayan bir reject_rbl_client) ve onları yeniden yazmaz."
  - İki permit girdisi olmadan elle yazılmış, EN: "DNSBL cannot be changed from
    this page: the recipient restrictions in Postfix were written by hand
    without both permit_mynetworks and permit_sasl_authenticated, so a DNSBL
    check placed by CelikPanel could reject this server’s own users." TR: "DNSBL
    bu sayfadan değiştirilemiyor: Postfix’teki alıcı kısıtları elle yazılmış ve
    permit_mynetworks ile permit_sasl_authenticated girdilerinin ikisini birden
    içermiyor; CelikPanel’in koyacağı bir DNSBL denetimi bu sunucunun kendi
    kullanıcılarını reddedebilir."
  - Son bir eylemle bitiyor, EN: "DNSBL cannot be changed from this page: the
    recipient restrictions in Postfix end with permit, reject or defer, so a
    DNSBL check added after them would never run, and where it belongs is your
    decision." TR: "DNSBL bu sayfadan değiştirilemiyor: Postfix’teki alıcı
    kısıtları permit, reject ya da defer ile bitiyor; arkasına eklenen bir DNSBL
    denetimi hiç çalışmaz ve nereye konacağı sizin kararınızdır."
  - Bu ekranın sözü olmayan bir gerekçe, EN: "DNSBL cannot be changed from this
    page: CelikPanel will not rewrite the recipient restrictions it found in
    Postfix." TR: "DNSBL bu sayfadan değiştirilemiyor: CelikPanel, Postfix’te
    bulduğu alıcı kısıtlarını yeniden yazmaz."
  - Eylem, EN: "To change it, edit the reject_rbl_client entries of
    smtpd_recipient_restrictions in /etc/postfix/main.cf, run sudo systemctl
    reload postfix, then reload this page. Message size and the rate limit can
    still be saved here."
  - Eylem, TR: "Değiştirmek için /etc/postfix/main.cf içindeki
    smtpd_recipient_restrictions değerinin reject_rbl_client girdilerini
    düzenleyin, sudo systemctl reload postfix komutunu çalıştırın, sonra bu
    sayfayı yenileyin. İleti boyutu ve hız sınırı buradan kaydedilebilir."
- **Diğer retler (doğrulanmış; hata iletisi olarak gösterilir, form kalır).**
  - Yinelenen görev (`409 CRON_JOB_DUPLICATE`), EN: "A task with the same
    schedule and command already exists, so nothing was added. Change the
    existing task instead, or enable it if it is disabled." TR: "Aynı zamanlama
    ve komutla bir görev zaten var; bu yüzden hiçbir şey eklenmedi. Var olan
    görevi değiştirin ya da devre dışıysa etkinleştirin."
  - Düz alan adı olmayan bir bölge (`400 MAIL_POLICY_INVALID`, `dnsbl_zone`),
    EN: "Nothing was saved: a DNSBL zone must be a plain host name such as
    zen.spamhaus.org, with zones separated by commas. Correct the zones and save
    again." TR: "Hiçbir şey kaydedilmedi: DNSBL bölgesi zen.spamhaus.org gibi düz
    bir alan adı olmalı ve bölgeler virgülle ayrılmalıdır. Bölgeleri düzeltip
    yeniden kaydedin."
  - Kayıt anında durum okunamadı (`502 CURRENT_SETTINGS_UNREADABLE`), EN:
    "CelikPanel could not read what is currently set on the server, so nothing
    was changed. Reload the page and try again." TR: "CelikPanel sunucuda şu an
    neyin ayarlı olduğunu okuyamadı; bu yüzden hiçbir şey değiştirilmedi. Sayfayı
    yenileyip tekrar deneyin."

API yanıtları, API'yi doğrudan okuyanlar için aynı durumların İngilizce cümlesini
taşır; Agent'ın ve `postconf`'un kendi satırları günlüklerde kalır.

Yapılmayan: kaydedilen bir politikadan sonra başarısız olan Postfix yeniden
yüklemesi ve başarısız bir `postconf` yazısı sınıflandırılmadı (ikincisi
`INTERNAL` yedeğidir); bilinmeyen bildirimi okumanın neden başarısız olduğunu
söylemez; API'den gelen DNSBL reddinin (`MAIL_POLICY_RESTRICTIONS_UNMANAGED`)
yalnız İngilizce cümlesi vardır, çünkü ekran bu retle karşılaşmak yerine denetimi
geri çeker; diğer ekranlar hâlâ eski kalıbı izler ve burada incelenmedi.

### Bilinmeden olumsuz durum yok: kontrol ediliyor, kontrol edilemedi, biliniyor (2026-10-09)

Bileşen testleriyle ve yerel bir sahte sunucuya karşı tarayıcı incelemesiyle
(bu girdinin sonuna bakın) kaynak durumu; gerçek sistem denemesi ve kurulu
sunucu yok. 2026-10-08'de kurulu bir sunucuda bir sahip bildirdi. Yukarıdaki
"Doğruluk ve işlem kimliği" kuralını (bilinmeyen sonuç, eksik önkoşul değildir)
sunucuyu okuyan her ekrana uygular. Okumaların nasıl gösterildiğini değiştirir;
yaşam döngüsü, erişim kapısı, saklanan kayıt ya da API değişmez ve hiçbir kabul
işi kapanmaz.

**Sahibin gördüğü.** DNS'i olan bir sunucuda "Alan adı ekle" açıldığında,
sunucunun yeteneklerinin okunması süren saniyeler boyunca "Alan adı eklemeden
önce panel tarafından yönetilen etkin bir DNS sunucusu gerekir… [DNS motoru seç]"
yazısı ve kapalı bir form göründü. Altındaki Alan Adları sayfası da aynı
saniyelerde "Alan adı ekle" düğmesini kapattı. Eksik bir şey yoktu; yanıt henüz
gelmemişti.

**Neden.** Sunucuyu okumanın ortak bir yolu yoktu. 68 dosya onu ham `fetch` ile
bileşen durumuna okuyor, çoğu "okuma başarısız oldu" ya da "okuma henüz yanıt
vermedi" durumunu ekranın sonra olgu diye gösterdiği bir değere (`null`, boş
liste, `false`) çeviriyordu. Aynı adres, `GET /api/v1/hosting/capabilities`,
sekiz yerde ve "henüz yanıt yok" için sekiz ayrı anlamla okunuyordu.

**Bundan sonra her ekran için kural: bilinmeden olumsuz arayüz yok.** Bir ekranın
sunucudan okuduğu şey her zaman üç durumdan birindedir ve bunlar birbirine
benzemez:

1. **Kontrol ediliyor** (henüz bilinmiyor; kimsenin bir şey yapması gerekmez).
   Olağan metin renginde, yanıt geldiğinde ekranın geri kalanını yerinden
   oynatmayan bir yerde, sakin tek satır. "Eksik", "hazır değil", "yok", "kapalı"
   ve boş liste yok.
2. **Kontrol edilemedi** (bilinmeyen sonuç; ekranın başındaki kişi işlem yapar).
   Ekranın kendi cümlesi neyin okunamadığını, bunun o şeyin eksik olduğu anlamına
   gelmediğini ve hiçbir şeyin değiştirilmediğini söyler; **Tekrar dene** /
   **Retry** yeniden okur ve hiçbir şeyi değiştirmez. Önceki bir yanıt varsa,
   bunun önceki yanıt olduğunu ve ne zaman okunduğunu söyleyen bir bildirimin
   altında ekranda kalır.
3. **Biliniyor.** Ancak o zaman "eksik", "hazır değil", "boş" ya da "kapalı", o
   durumun zaten sahip olduğu yönlendirmeyle.

Bir şey gönderen ya da kaldıran denetim, yalnız üzerinde işlem yaptığı şey
bilinirken etkindir. Hiçbir form varsayılanlardan kurulmaz ya da kaydedilmez.
Okuma hiçbir zaman değişiklik olarak yinelenmez: Tekrar dene, "Tekrar kontrol et"
ve yenileme yalnız okur.

**Metinler.** Aksi belirtilmedikçe anahtarlar `web/src/i18n/screens` içindedir.

- *Başarısız bir yenilemeden sonra önceki yanıt hâlâ gösteriliyor* (kabuk,
  `common.staleNotice`; `{time}` okunduğu saat ve dakikadır):
  - TR: "Bu, az önce sunucudan yeniden okunamadı; aşağıda gösterilen, saat {time}
    itibarıyla olan hâlidir. Hiçbir şey değiştirilmedi. Bir şeyi kaldıran ya da
    değiştiren denetimler, yeniden okunana dek kapalıdır."
  - EN: "This could not be read again from the server just now, so what is shown
    below is as it was at {time}. Nothing was changed. Controls that remove or
    change something are off until it has been read again."
- *Alan adı ekle penceresi ve bir alan adının DNS kayıtları sekmesi* — kontrol
  ediliyor (`dns.checkingServer`): TR "Bu sunucunun DNS durumu kontrol ediliyor…"
  · EN "Checking this server’s DNS…". Pencerede form gösterilir ve
  doldurulabilir, "Alan adı oluştur" kapalıdır ve hiçbir engel çizilmez.
- *Alan adı ekle penceresi* — kontrol edilemedi (`domains.add.dnsUnknown`),
  Tekrar dene ile ve "DNS motoru seç" olmadan:
  - TR: "CelikPanel bu sunucunun DNS durumunu kontrol edemedi; bu yüzden şimdilik
    alan adı eklenemiyor. Bu, DNS’in eksik olduğu anlamına gelmez. Hiçbir şey
    değiştirilmedi ve yazdıklarınız duruyor. Tekrar deneyin."
  - EN: "CelikPanel could not check DNS on this server, so a domain cannot be
    added yet. This does not mean DNS is missing. Nothing was changed and what
    you typed is kept. Try again."
- *Alan adı ekle penceresi ve Alan Adları sayfası* — bilinen olumsuz: değişmedi.
  Etkin motor yok: `err.DNS_SERVER_REQUIRED.action` ile `domains.add.needsDns`;
  kimliği olmayan motor: eylemiyle `err.DNS_SETTINGS_REQUIRED`. DNS hazırlığı
  kontrol edilirken ya da edilemediğinde Alan Adları sayfası DNS hakkında hiçbir
  şey söylemez ve "Alan adı ekle" kullanılabilir kalır; açtığı pencere yukarıdaki
  kontrol satırını ya da bildirimi gösterir.
- *Alan Adları sayfası, liste* — kontrol ediliyor (`domains.checking`): TR "Alan
  adı listesi okunuyor…" · EN "Reading the domain list…". Okunamadı
  (`domains.unknown`):
  - TR: "Alan adı listesi sunucudan okunamadı; bu yüzden gösterilmiyor. Bu, alan
    adı olmadığı anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - EN: "The domain list could not be read from the server, so it is not shown.
    This does not mean there are no domains. Nothing was changed. Try again."
  - "Henüz alan adı yok" / "No domains yet" (`domains.empty`) yalnız sunucunun
    satırsız yanıtladığı liste için.
- *Alan Adları sayfası, beklemede listelenen ve kayıtlı silmesi okunamayan satır*
  (`domains.pendingUnknown`; bundan önce satır sessizce bildirimsiz kalıyordu):
  - TR: "{name} beklemede görünüyor, ancak CelikPanel onun için bekleyen bir silme
    olup olmadığını okuyamadı. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - EN: "{name} is listed as pending, but CelikPanel could not read whether a
    deletion is waiting for it. Nothing was changed. Try again."
- *Alan Adları sayfası, abonelik kullanımı* (`quota.unknown`): TR "Abonelik
  kullanımı sunucudan okunamadı; bu yüzden gösterilmiyor. Hiçbir şey
  değiştirilmedi. Tekrar deneyin." · EN "Subscription usage could not be read
  from the server, so it is not shown. Nothing was changed. Try again."
- *Veritabanları sayfası, motorlar* — kontrol ediliyor
  (`databases.checkingServers`): TR "Bu sunucudaki veritabanı motorları
  okunuyor…" · EN "Reading the database engines on this server…". Okunamadı
  (`databases.serversUnknown`):
  - TR: "Bu sunucudaki veritabanı motorları okunamadı; bu yüzden hiçbir şey
    listelenmiyor. Bu, kurulu motor olmadığı anlamına gelmez. Hiçbir şey
    değiştirilmedi. Tekrar deneyin."
  - EN: "The database engines on this server could not be read, so nothing is
    listed. This does not mean no engine is installed. Nothing was changed. Try
    again."
  - "Kurulu veritabanı motoru yok" ve "Servisler sayfasına git" yalnız bilinen
    boş yanıt için.
- *Veritabanları sayfası, bir motorun veritabanları ve kullanıcıları* — kontrol
  ediliyor (`databases.checkingDatabases`, `databases.checkingUsers`): TR "Bu
  motordaki veritabanları okunuyor…", "Bu motordaki veritabanı kullanıcıları
  okunuyor…" · EN "Reading the databases on this engine…", "Reading the database
  users on this engine…". Okunamadı (`databases.databasesUnknown`,
  `databases.usersUnknown`):
  - TR: "Bu motordaki veritabanları okunamadı; bu yüzden liste gösterilmiyor. Bu,
    veritabanı olmadığı anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar
    deneyin." / "Bu motordaki veritabanı kullanıcıları okunamadı; bu yüzden liste
    gösterilmiyor. Bu, kullanıcı olmadığı anlamına gelmez. Hiçbir şey
    değiştirilmedi. Tekrar deneyin."
  - EN: "The databases on this engine could not be read, so the list is not
    shown. This does not mean there are none. Nothing was changed. Try again." /
    "The database users on this engine could not be read, so the list is not
    shown. This does not mean there are none. Nothing was changed. Try again."
  - Her sekmenin yanındaki sayı, liste bilindiğinde sayıdır; okunurken "…",
    okunamadığında "–". "Veritabanı oluştur" iki listenin de bilinmesini ister,
    çünkü penceresi var olan kullanıcıları sunar.
- *Bir alan adının Veritabanları sekmesi* — kontrol ediliyor (`db.checking`): TR
  "Bu alan adının veritabanları okunuyor…" · EN "Reading this domain’s
  databases…". Okunamadı (`db.unknown`):
  - TR: "Bu alan adının veritabanları sunucudan okunamadı; bu yüzden liste
    gösterilmiyor. Bu, veritabanı olmadığı anlamına gelmez. Hiçbir şey
    değiştirilmedi. Tekrar deneyin."
  - EN: "The databases of this domain could not be read from the server, so the
    list is not shown. This does not mean there are none. Nothing was changed.
    Try again."
  - Motorlar — kontrol ediliyor (`db.checkingEngines`): TR "Kurulu veritabanı
    motorları kontrol ediliyor…" · EN "Checking which database engines are
    installed…". Kontrol edilemedi (`db.enginesUnknown`): TR "CelikPanel bu
    sunucuda hangi veritabanı motorlarının kurulu olduğunu kontrol edemedi; bu
    yüzden şimdilik burada veritabanı oluşturulamıyor. Hiçbir şey değiştirilmedi.
    Tekrar deneyin." · EN "CelikPanel could not check which database engines are
    installed on this server, so a database cannot be created here yet. Nothing
    was changed. Try again." Varsayılan motor yoktur: oluşturma formu yalnız
    sunucunun adını verdiği bir motor için vardır.
- *Bir alan adının bağlantı kartı* — kontrol ediliyor (`conn.checking`): TR "Bu
  alan adının nereyi gösterdiği kontrol ediliyor…" · EN "Checking where this
  domain points…". Kartın kendi okuması başarısız (`conn.readFailed`; bundan önce
  kart kayboluyordu):
  - TR: "Bu alan adının bağlantısı kontrol edilemedi: CelikPanel bu sunucudan
    yanıt alamadı. Bu, alan adının bağlı olmadığı anlamına gelmez. Tekrar
    deneyin."
  - EN: "The connection of this domain could not be checked: CelikPanel did not
    get an answer from this server. This does not mean the domain is not
    connected. Try again."
  - Okuma başarılı ve sunucu genel çözümleyicilere soramadığını söylüyor
    (`status: unknown`): durum satırı, olağan metin renginde, var olan
    `conn.status.unknown` ("Genel DNS kontrol edilemedi" / "Public DNS could not
    be checked"); iki "şu an" kutusu "henüz yok" yerine `conn.notChecked` der, TR
    "kontrol edilemedi" · EN "could not be checked"; "Bu alan adı henüz bu
    sunucuyu göstermiyor…" yerine de `conn.unknownHelp`: TR "Bu sunucu az önce
    genel DNS çözümleyicilerine ulaşamadı; bu yüzden CelikPanel bu alan adının
    nereyi gösterdiğini bilmiyor. Bu, alan adının bağlı olmadığı anlamına gelmez.
    Biraz sonra tekrar kontrol edin. Alan adı henüz bağlı değilse, alan adını
    aldığınız firmada girilecek değerler aşağıdadır." · EN "This server could not
    reach the public DNS resolvers just now, so CelikPanel does not know where
    this domain points. This does not mean it is not connected. Check again in a
    moment. If the domain is not connected yet, the values to enter at the
    company you bought it from are below."
  - Aynı yanıtta ad sunucusu adları da doğrulanamadıysa, bozuk denmez ve onlara
    devir sunulmaz: `conn.routeAUnknown`, TR "Bu sunucunun ad sunucusu adlarının
    yanıt verip vermediği de kontrol edilemedi; bu yüzden DNS’i onlara devretmek
    şu anda sunulmuyor. Tekrar kontrol edin." · EN "Whether this server’s
    nameserver names answer could not be checked either, so handing DNS to them
    is not offered right now. Check again."
  - Sertifika satırı: `conn.sslUnknown`, TR "Sertifika alınıp alınamayacağı, genel
    DNS kontrol edilene dek bilinmiyor." · EN "Whether a certificate can be
    issued is not known until public DNS can be checked." Üç durumda da eylem:
    var olan "Tekrar kontrol et" / "Check again"; okur.
- *Bir alan adının PHP ayarları, kurulu sürümler* — kontrol ediliyor
  (`php.checkingVersions`): TR "Kurulu PHP sürümleri kontrol ediliyor…" · EN
  "Checking which PHP versions are installed…". Kontrol edilemedi
  (`php.versionsUnknown`): TR "Kurulu PHP sürümleri kontrol edilemedi; bu yüzden
  yalnız geçerli sürüm listeleniyor ve sürüm şimdilik buradan değiştirilemiyor.
  Hiçbir şey değiştirilmedi. Tekrar deneyin." · EN "The installed PHP versions
  could not be checked, so only the current version is listed and the version
  cannot be changed here yet. Nothing was changed. Try again."
- *Bir alan adının barındırma türü* — "PHP-FPM kurulu değil" yalnız bilinen yanıt
  için; kontrol edilemedi (`hosting.phpUnknown`): TR "CelikPanel bu sunucuda
  PHP-FPM’in kurulu olup olmadığını kontrol edemedi; bu yüzden PHP türü
  kullanılabilir ya da kullanılamaz diye işaretlenmedi. Hiçbir şey
  değiştirilmedi. PHP-FPM kurulu değilse PHP türünü uygulamak reddedilir. Tekrar
  deneyin." · EN "CelikPanel could not check whether PHP-FPM is installed on this
  server, so the PHP type is not marked either way. Nothing was changed. If
  PHP-FPM is not installed, applying the PHP type is refused. Try again."
- *Bir alan adının sekmeleri*: Posta ve Veritabanları yalnız sunucuda o hizmetin
  olmadığı bilindiğinde kaldırılır; bu kontrol edilirken ya da edilemediğinde
  kalırlar ve her birinin altındaki bölüm kendi durumunu söyler.
- 2026-10-08'in üç ayar ekranı (posta politikası, otomatik yedekler, zamanlanmış
  görevler) metinlerini korur; artık aynı katmanın üzerinde dururlar.

**Aynı ekranlarda düzeltilen iki kusur.**

- *Veritabanları sayfası.* "Hesabı kaldır"dan (ya da CelikPanel'in bir motordaki
  kendi hesabında yapılan herhangi bir değişiklikten) sonra şerit, sayfanın ilk
  yüklendiği satırı göstermeyi sürdürüyordu: kaldırılan hesap hâlâ "var"
  görünüyor, "Yeni parola" da onu yeniden oluşturuyordu. Şerit artık her zaman
  sunucunun son yanıtını gösterir; bu yanıt yeniden okunurken ya da okunamadığında
  denetimleri kapalıdır.
- *Bağlantı kartı.* `status: unknown` yanıtı `null` listeler taşır; bunları okumak
  alan adının bütün sayfasını düşürüyordu. Artık liste olarak okunurlar ve
  `unknown` artık "henüz burayı göstermiyor" diye okunmaz (yukarıda).

**Geri gelmesi nasıl engelleniyor.**

- `web/src/lib/remote.ts` okumanın tek yoludur: `useRemote(url, decode)`
  `loading | known(value, observedAt) | unknown(reason, previous?)` verir, aynı
  adresi okuyan ekrandaki her şey arasında tek isteği paylaşır ve hiçbir zaman
  varsayılan üretmez. `web/src/lib/hostingCapabilities.ts` yeteneklerin tek
  okuyucusudur. `Checking`, `CouldNotCheck`, `RemoteGate` ve `KnownEmpty`
  `web/src/components/ui.tsx` içindedir.
- *Mandal* (`web/tests/remote-state-ratchet.test.mjs`) dosya başına eski kalıpları
  sayar: değere çevrilen başarısız okuma (`x.ok ? … : null`), yutulan hata (bir
  okumanın çevresinde boş `catch {}`, `.catch(() => {})`), yok sayılan hata
  (else'siz `if (res.ok) {…}`, `if (!res.ok) return;`), `src/lib` dışında ham
  okuma `fetch(` ve kanıtlayan yanıt olmadan kullanılan `<EmptyState>`. Sayılar
  `web/tests/remote-state-ratchet.json` içindedir; yalnız azalabilirler, listede
  olmayan dosyada hiçbiri bulunamaz ve toplamlar testte sabitlenmiştir. Bu
  girdiden önce: 68 dosyada 46 / 68 / 16 / 126 / 32. Sonra: 62 dosyada
  37 / 58 / 14 / 109 / 29.
- *Bağlanan test* (`web/tests/remote-state-mounted.test.mjs`) taşınan her ekranı,
  her okuması alıkonmuş hâlde çizer — hâlâ yolda, kopmuş, reddedilmiş, sözleşme
  dışı — ve olumsuz metinlerden hiçbirinin çizilmemesini, gönderen ya da kaldıran
  hiçbir denetimin etkin olmamasını ister.

**Bir ekran nasıl taşınır.** `useRemote(url, decode)` ile okuyun; çözücü,
sözleşme olmayan yanıtta varsayılan doldurmak yerine hata fırlatır.
`<RemoteGate remote checking failed onRetry>` (çocukları yalnız sunucunun
gönderdiği değeri alır) ya da `remote.state` üzerinde açık bir ayrımla çizin.
Kontrol satırına, yanıt geldiğinde yüksekliği değişmeyen bir yer verin. "Boş"u
`<KnownEmpty of={…}>` ile çizin; bir gereksinimi, yalnız bilinen yanıt için
"engelli" diyebilen `gateOn` ile hesaplayın. Durum `known` değilken her kaydı ve
silmeyi kapatın. Ekranın kendi değişikliğinden sonra `retry()` çağırın. Kontrol
ve kontrol-edilemedi cümlelerini iki dilde ekleyin; ikincisi neyin okunamadığını,
bunun eksik olduğu anlamına gelmediğini ve hiçbir şeyin değiştirilmediğini
söyler. Sonra `web/` içinde `node tests/remote-state-ratchet.mjs --tighten`
çalıştırın ve ekranı bağlanan testin tablosuna ekleyin.

**Yapılmayan.**

- 62 dosya hâlâ eski yolla okuyor; izin listesi onlardır. Bir ekran taşınana dek
  bilinmeyen bir durum için olumsuz durum gösterebilir. (Aşağıdaki ikinci
  partiden sonra 53.)
- Aynı adreslerin başka okuyucularına dokunulmadı: gezinti rayı ve tek bir alan
  adının sayfası alan adı listesini kendi başlarına okur. (İkisi de aşağıdaki
  ikinci partide ortak okumaya taşındı.)
- Alan Adları sayfası, DNS hazırlığı kontrol edilemediğinde kendisi bir şey
  göstermez; bildirim ve Tekrar dene penceredir.
- Kontrol-edilemedi bildirimi okumanın neden başarısız olduğunu söylemez.
- Gerçek bir sunucuda doğrulanmadı; sahte sunucuya karşı tek bir Chrome.

**Tarayıcı incelemesi (2026-10-09).** Gerçek, kurulu bir Chrome'da, yerel sahte
sunucuya karşı (`web/tools/browser-inspect`, `adddomain`, `domainslist`,
`databases`, `connection` senaryoları): masaüstü 1440×900 ve telefon 390×844,
Türkçe ve İngilizce, açık ve koyu. Kapsanan: yetenekler yavaşken (okuma sırasında
dört kare), başarısızken ve sonra Tekrar dene ile, bilinen olumsuzken (motor yok,
kimlik yok ve pencerenin kendi engeli) ve bilinen olumluyken Alan Adları sayfası
ile Alan adı ekle penceresi, ayrıca yanıtı zaten olan bir sayfanın üstünde açılan
pencere; yavaş, başarısız sonra Tekrar dene ve bilinen boş alan adı listesi;
motorlar ve bir motorun listeleri yavaş, başarısız, boş ve doluyken Veritabanları
sayfası, bir silmeden sonra yeniden okunamayan liste ve kaldırıldıktan sonra panel
hesabı; yavaş, başarısız, her listesi `null` olan `status: unknown`, bilinen
olumsuz ve bilinen olumlu bağlantı kartı; yavaş, başarısız, boş ve dolu alan adı
veritabanı listesi.

- *Sekiz yapılandırmanın hepsinde ölçülen.* Yetenekler yoldayken alınan dört
  karenin her birinde pencere formu, kontrol satırını ve kapalı bir "Alan adı
  oluştur" düğmesini gösterdi; ad yazılabiliyor, iki amaç da seçilebiliyordu;
  hiçbir karede engel görünmedi. Yanıt geldiğinde pencerede hiçbir şey yer ya da
  boyut değiştirmedi. Sayfa ile pencere birlikte tek istek yaptı; yanıtı olan bir
  sayfanın üstünde açılan pencere hiç istek yapmadı ve "Alan adı oluştur" etkin
  hâlde başladı. Yazılan, Tekrar dene boyunca korundu. Bir liste yeniden
  okunamadıktan sonra iki silme denetimi de kapalıydı.
- *Bakarak bulunan ve düzeltilen.* Bağlantı kartı kontrol ederken tek satırlık
  bir şeritti ve sonra Genel Bakış'ın geri kalanını 186 px (telefonda 83 px)
  aşağı itiyordu; artık her durumda tek bir en az yüksekliği korur ve hiçbir
  yapılandırmada altındaki hiçbir şey yerinden oynamadı. "kontrol edilemedi"
  harfi değerlerin yazı yüzüyle duruyordu; sözdür ve metin yazı yüzüyle dizilir.
  Bir alan adının Veritabanları sekmesindeki "Create Database", koyu temanın açık
  birincil rengi üstünde beyazdı; artık ortak birincil düğmedir.
- *Görülen ve burada değiştirilmeyen.* Telefonda Alan Adları ve Veritabanları
  tabloları yana kayar; bu yüzden silme denetimi, tablo kaydırılana dek ekran
  dışındadır. Alan adı listesinin başarısız bir okuması, gezinti rayının kendi
  isteğini açık bırakır (ray taşınmadı). Kapalı birincil düğme koyu temada etkin
  olana yakındır.
- *Kapsanmayan.* Herhangi bir gerçek sunucu; Safari, Firefox, ekran okuyucu,
  dokunmatik aygıt; taklit görünümler; yönetici dışındaki roller. DNS kayıtları
  sekmesi, PHP ayarları ve barındırma türü tarayıcı çalıştırmasında yoktu; üç
  durumlarını yalnız bağlanan test kapsar.

#### İkinci parti: Ayarlar, hesaplar, bir alan adının dosyaları, sertifikası ve sayfası, içe aktarım, izleme, bileşenler (2026-10-09)

Bileşen testleri ve yerel sahte sunucuya karşı tarayıcı incelemesiyle kaynak
durumu; gerçek sistem çalıştırması ve kurulu sunucu yok. Aynı kural, incelemenin
sıradaki ekranlarına uygulandı. Okumaların ve kaybolan yanıtların arayüzde nasıl
gösterildiğini değiştirir; API, saklanan kayıt, erişim kapısı ya da yaşam
döngüsü değişmez ve hiçbir kabul işi kapanmaz. İçindeki üç şey sunucu tarafını
gerektirir; aşağıda "Sunucu tarafını gerektiren" başlığında listelenmiştir.

**Bu ekranlar önceden ne gösteriyordu.**

- *Ayarlar, iki faktörlü giriş.* Başarısız durum okuması, kurulum formuyla
  birlikte "kapalı" diye çiziliyordu. (Sunucu ikinci bir kurulumu reddeder; yani
  bu tehlikeli değil, yanıltıcıydı.)
- *Ayarlar, Panelin sunduğu sertifika.* Başarısız okuma durum satırını kaldırıp
  yalnız "Sertifika al"ı bırakıyordu. Panelin okuyabildiği bir sertifika
  bulamadığı yanıt "güvenilir bir sertifika ()" diye çiziliyordu. Yanıt alamayan
  sorgu sonsuza dek "Sertifika alınıyor…" diyor, sunucunun on dakika sonra
  kaydını tutmadığı istek ise başarısız sayılıyordu. Sertifika alındıktan sonra,
  Ayarlar'ı hangi bölümde olursa olsun açık tutan her sekme altı saniye sonra
  yeni adrese taşınıyordu; tek bildirim bir bildirim balonuydu.
- *Hesaplar.* Başarısız okumada bildirim olmadan "Henüz hesap yok" ve boş plan
  listesi. Yanıtı kaybolan değişiklik, ele alınmamış bir hata bırakıyor ve
  ekranda hiçbir şey göstermiyordu.
- *Bir alan adının dosyaları.* Başarısız okumada "Bu klasör boş"; yeni klasör
  okunurken az önce çıkılan klasörün satırları yeni yolun altında kalıyordu.
- *Bir alan adının sertifikası.* Başarılı bir isteğin ardından gelen okuma
  başarısız olursa ekran, işaretsiz biçimde "Sertifika yok"u ve istek formunu
  göstermeyi sürdürüyordu. Bağlantısı kopan istek başarısız sayılıyordu.
- *İçe aktarım.* Bağlantısı kopan uygulama hiçbir şey göstermiyor ve "İçe
  aktarmayı başlat"ı yeniden sunuyordu.
- *Pano.* Lisans yalnızca doğrulanamadığında lisans bildirimi "aktif lisans
  gerekiyor" diyordu. Başarısız okuma "0 alan adı, 0 veritabanı, 0 kullanıcı, 0
  posta hesabı" oluyor, hiçbir şey kurulu değilken barındırma bölümünün tamamı
  sayfadan çıkıyordu. Gezinme rozeti başarısız okumada yok oluyordu.
- *İzleme.* Başarısız sorgu grafikleri "Henüz örnek yok" ile değiştiriyordu.
- *Adresiyle açılan alan adı ya da bileşen.* Başarısız arama ya da sunucunun
  listelemediği ad, tek söz etmeden listeye dönüyordu.
- *Bir bileşenin sayfası.* Okunamayan kayıt, tarama sunularak "Bu sunucuya henüz
  bakılmadı" diye çiziliyordu. Sayfa yalnızca bir işlemin sürüp sürmediğini
  sorarken Kur düğmesi "Kuruluyor…" diyordu. Başlat ve durdur, sayfanın ikinci
  kayıt kopyası yüklenene dek bileşenin kimliğini gönderiyordu (BIND'in kimliği
  `bind`, birimi `named`). Servisi olmayan bir araç "Durdu" görünüyordu.
  Bölümleri "ayar dosyası bulunamadı" diyor ve henüz kimsenin adlandırmadığı bir
  birimin günlüğünü okuyordu.
- *Bileşenler listesinin kurulum penceresi.* Bileşenin ek bir depoya ihtiyacı
  olup olmadığını söyleyen okuma başarısız olduğunda depo bölümü gizleniyor ve
  Kur etkin kalıyordu; sürüm "dağıtım varsayılanı" diye okunuyordu.

**Üç durumun ötesinde şimdi ne yapıyorlar.**

- *Sertifika isteği.* İsteğin sonucu şunlardan biridir: hâlâ soruluyor;
  **doğrulanamadı** (sorgular dokuz saniyedir yanıt almıyor; tam istek akılda
  tutulur, sayfa beş saniyede bir sormayı sürdürür, "Tekrar kontrol et" hemen
  sorar, ikinci bir istek sunulmaz ve güvenli adres bağlantı olarak verilir);
  **başarısız** (yalnız sunucu isteği başarısız bildirdiğinde; sunucunun nedeni
  gösterilir ve kartta kalır); **kaydedilmedi** (sunucu, gönderilmesinden on
  dakika sonra hâlâ böyle bir isteği olmadığını söylüyor: hiçbir şey
  başlatılmadı ve istek yeniden yapılabilir); **alındı**.
- *Güvenli adrese taşınma.* Yalnız isteği gönderen sayfa kendini taşır; yalnız
  Panel HTTPS bölümü açıkken ve sekme görünürken; ve ancak nerede, neden yeniden
  açılacağını on saniye boyunca **Burada kal** seçeneğiyle söyledikten sonra.
  Başka bir bölümü açmak kalmak sayılır. İsteği yalnızca tarayıcının deposunda
  bulan sekme onu izler ve asla taşınmaz. Her durumda kart sonrasında güvenli
  adresi bağlantı olarak verir.
- *Yanıtı gelmeyen değişiklik* (hesaplar, planlar, dosyalar, bir alan adının
  sertifikası ve ayarları, iki faktörlü giriş, başlat ve durdur, bir bileşenin
  deposu): ekran değişikliğin yapılıp yapılmadığının bilinmediğini söyler,
  hiçbir şeyi ikinci kez göndermez ve kişi yinelemeden önce bakabilsin diye
  durumu yeniden okur. Sunucunun reddi, sunucunun kendi nedeniyle gösterilir.
- *İçe aktarım.* Bağlantısını kaybeden (ya da Panelin yanıtı yerine bir geçidin
  yanıtını alan: 408, 429, 502, 503, 504) uygulama sayfada bir bildirim bırakır.
  İsteği oluşturan seçimler dondurulur ve "İçe aktarmayı başlat" kalkar.
  "{domain} alan adını kontrol et" yalnız alan adı listesini okur. Alan adı
  oradaysa içe aktarım onu oluşturmuştur; sayfa ona bağlantı verir ve içe
  aktarımı yeniden başlatmaz. Orada değilse sayfa bunu söyler, kontrolü yeniden
  sunar ve ancak o zaman "İçe aktarımı yeniden başlat"ı sunar.
- *Bir bileşenin sayfası.* Başlat, durdur ve yeniden başlat yalnız bir birim
  adlandıran kayıt için vardır ve o birimi gönderir. Birim adlandırmayan kayıtta
  böyle bir denetim yoktur; araç ya da birimi olmayan çalışma ortamı "Kurulu"
  diye okunur.
- *Bir alan adının sekmeleri.* Hangi sekmelerin var olduğu, sunucunun verdiği
  son yanıtı izler. Yeteneklerin sonraki başarısız bir okuması, sunucunun elediği
  sekmeyi geri getirmez, var olanı da almaz; kişi yalnız artık var olmayan
  sekmeden alınır.
- *Sayılar.* Panodaki dört sayı, hesap ve plan listelerinin üstündeki toplamlar
  ve gezinme rozeti yalnız bir yanıt için sayıdır: okunurken "…", okunamadığında
  "–" (gezinmede rozet yok).
- *Sertifika kartındaki sıra.* Önce sertifikanın durumu ya da isteğin sonucu
  gelir; sonra üç hazırlık adımı; sonra da sonuçlanmamış istek, gönderildiği
  formun yanında. Kişinin baktığı yerden uzakta beliren bildirim görünür alana
  kaydırılır (içe aktarım sayfasında da).

**Metinler.** Anahtarlar `web/src/i18n` altındadır (`common.*` kabuk
kataloğunda, kalanı `screens` ve `screens/server` içinde).

- *Bu ekranların herhangi birinde, yanıtı gelmeyen değişiklik (kabuk)*
  - `common.resultUnknown`
    - EN: "The connection dropped before the answer arrived, so it is not known
      whether the change was made. Nothing is sent a second time. What is shown
      is being read again; check it before repeating the action."
    - TR: "Yanıt gelmeden bağlantı koptu; bu yüzden değişikliğin yapılıp
      yapılmadığı bilinmiyor. Hiçbir şey ikinci kez gönderilmez. Gösterilen
      yeniden okunuyor; işlemi yinelemeden önce ona bakın."
- *Ayarlar, iki faktörlü giriş: kontrol ediliyor, kontrol edilemedi, yanıtı
  kaybolan değişiklik*
  - `settings.2fa.checking`
    - EN: "Checking whether two-factor authentication is on for this account…"
    - TR: "Bu hesapta iki faktörlü doğrulamanın açık olup olmadığı kontrol
      ediliyor…"
  - `settings.2fa.unknown`
    - EN: "CelikPanel could not check whether two-factor authentication is on
      for this account, so neither turning it on nor turning it off is offered.
      This does not mean it is off. Nothing was changed. Try again."
    - TR: "CelikPanel bu hesapta iki faktörlü doğrulamanın açık olup olmadığını
      kontrol edemedi; bu yüzden açma da kapatma da sunulmuyor. Bu, kapalı
      olduğu anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `settings.2fa.resultUnknown`
    - EN: "The connection dropped before the answer arrived, so it is not known
      whether the change was made. CelikPanel is reading the current state
      again; nothing is sent a second time."
    - TR: "Yanıt gelmeden bağlantı koptu; bu yüzden değişikliğin yapılıp
      yapılmadığı bilinmiyor. CelikPanel güncel durumu yeniden okuyor; hiçbir
      şey ikinci kez gönderilmez."
- *Ayarlar, Panelin sunduğu sertifika: okunuyor, okunamadı, Panel okuyabildiği
  bir sertifika bulamadı*
  - `panelCert.checking`
    - EN: "Reading the certificate the Panel serves…"
    - TR: "Panelin sunduğu sertifika okunuyor…"
  - `panelCert.unknown`
    - EN: "The certificate the Panel serves could not be read from the server,
      so its state is not shown and a new one cannot be requested yet. This does
      not mean the certificate is missing or invalid. Nothing was changed. Try
      again."
    - TR: "Panelin sunduğu sertifika sunucudan okunamadı; bu yüzden durumu
      gösterilmiyor ve şimdilik yenisi istenemiyor. Bu, sertifikanın eksik ya da
      geçersiz olduğu anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar
      deneyin."
  - `panelCert.notReadable`
    - EN: "The Panel answered, but it found no certificate it could read in its
      certificate folder, so it cannot say which one it serves. Nothing was
      changed."
    - TR: "Panel yanıt verdi, ancak sertifika klasöründe okuyabildiği bir
      sertifika bulamadı; bu yüzden hangisini sunduğunu söyleyemiyor. Hiçbir şey
      değiştirilmedi."
- *Aynı kart, sonucu doğrulanamayan istek ("Tekrar kontrol et" ve güvenli adres
  bağlantısıyla)*
  - `panelCert.unconfirmed`
    - EN: "CelikPanel could not confirm the result of the certificate request
      for {domain}: this page is not getting an answer about it. The request may
      still be running, may have finished or may have failed. Nothing else was
      started, and a second request is not offered until this one is known. If
      the Panel has restarted with the new certificate, it now answers at
      {address}."
    - TR: "CelikPanel, {domain} için sertifika isteğinin sonucunu doğrulayamadı:
      bu sayfa onunla ilgili yanıt alamıyor. İstek hâlâ sürüyor, tamamlanmış ya
      da başarısız olmuş olabilir. Başka hiçbir şey başlatılmadı; bu isteğin
      sonucu bilinene dek ikinci bir istek sunulmaz. Panel yeni sertifikayla
      yeniden başladıysa artık {address} adresinde yanıt verir."
  - `panelCert.checkAgain`
    - EN: "Check again"
    - TR: "Tekrar kontrol et"
  - `panelCert.openSecure`
    - EN: "Open the secure address"
    - TR: "Güvenli adresi aç"
- *Aynı kart, sunucunun başarısız bildirdiği istek (nedenli ve nedensiz);
  sunucunun hiç kaydetmediği istek*
  - `panelCert.failedDetail`
    - EN: "The certificate for {domain} was not issued. The server reported:
      {reason} The Panel keeps serving its current certificate. Correct the
      cause, then request the certificate again."
    - TR: "{domain} için sertifika alınamadı. Sunucunun bildirdiği: {reason}
      Panel mevcut sertifikasını sunmayı sürdürüyor. Nedeni giderin, sonra
      sertifikayı yeniden isteyin."
  - `panelCert.failedPlain`
    - EN: "The certificate for {domain} was not issued, and the server gave no
      reason. The Panel keeps serving its current certificate. Check the three
      steps above, then request the certificate again."
    - TR: "{domain} için sertifika alınamadı ve sunucu bir neden bildirmedi.
      Panel mevcut sertifikasını sunmayı sürdürüyor. Yukarıdaki üç adımı kontrol
      edin, sonra sertifikayı yeniden isteyin."
  - `panelCert.notRecorded`
    - EN: "The server has no record of the certificate request for {domain}, so
      it was not started and nothing was changed. The certificate state above
      was read again; you can request the certificate again."
    - TR: "Sunucuda {domain} için sertifika isteğinin kaydı yok; yani istek
      başlatılmadı ve hiçbir şey değiştirilmedi. Yukarıdaki sertifika durumu
      yeniden okundu; sertifikayı yeniden isteyebilirsiniz."
- *Aynı kart, sertifika alındıktan sonra: isteği gönderen sayfa, taşınmadan önce
  ({seconds} geri sayar)*
  - `panelCert.reopen.title`
    - EN: "Certificate issued for {domain}"
    - TR: "{domain} için sertifika alındı"
  - `panelCert.reopen.body`
    - EN: "The Panel is restarting to serve the new certificate. The certificate
      is valid for {domain} only, so this page will reopen at the Panel’s secure
      address, {address}, in {seconds} s. Because that is a different address,
      you may be asked to sign in again there."
    - TR: "Panel yeni sertifikayı sunmak için yeniden başlıyor. Sertifika yalnız
      {domain} için geçerli olduğundan bu sayfa {seconds} sn içinde Panelin
      güvenli adresinde, {address} adresinde yeniden açılacak. Bu farklı bir
      adres olduğu için orada yeniden oturum açmanız istenebilir."
  - `panelCert.reopen.reload`
    - EN: "The Panel is restarting to serve the new certificate. This page will
      reload in {seconds} s so that the browser uses it."
    - TR: "Panel yeni sertifikayı sunmak için yeniden başlıyor. Tarayıcının onu
      kullanması için bu sayfa {seconds} sn içinde yeniden yüklenecek."
  - `panelCert.reopen.stay`
    - EN: "Stay here"
    - TR: "Burada kal"
- *Aynı kart, "Burada kal"dan sonra, başka bir bölümde ya da başka bir sekmede*
  - `panelCert.reopen.stayed`
    - EN: "The Panel restarted to serve the new certificate, which is valid for
      {domain} only. This page was left where it is; the browser may warn about
      the certificate at this address. The Panel’s secure address is {address}."
    - TR: "Panel yeni sertifikayı sunmak için yeniden başladı; sertifika yalnız
      {domain} için geçerlidir. Bu sayfa olduğu yerde bırakıldı; tarayıcı bu
      adreste sertifika uyarısı gösterebilir. Panelin güvenli adresi: {address}"
- *Hesaplar: liste ve planlar*
  - `users.checking`
    - EN: "Reading the accounts…"
    - TR: "Hesaplar okunuyor…"
  - `users.unknown`
    - EN: "The accounts could not be read from the server, so the list is not
      shown. This does not mean there are no accounts. Nothing was changed. Try
      again."
    - TR: "Hesaplar sunucudan okunamadı; bu yüzden liste gösterilmiyor. Bu,
      hesap olmadığı anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar
      deneyin."
  - `users.plansUnknown`
    - EN: "The plans could not be read from the server, so an account cannot be
      created here yet. This does not mean there are no plans. Nothing was
      changed. Try again."
    - TR: "Planlar sunucudan okunamadı; bu yüzden şimdilik burada hesap
      oluşturulamıyor. Bu, plan olmadığı anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `plans.checking`
    - EN: "Reading the plans…"
    - TR: "Planlar okunuyor…"
  - `plans.unknown`
    - EN: "The plans could not be read from the server, so the list is not
      shown. This does not mean there are no plans. Nothing was changed. Try
      again."
    - TR: "Planlar sunucudan okunamadı; bu yüzden liste gösterilmiyor. Bu, plan
      olmadığı anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *Adresiyle açılan alan adı sayfası*
  - `domain.checking`
    - EN: "Reading this domain…"
    - TR: "Bu alan adı okunuyor…"
  - `domain.unknown`
    - EN: "This domain could not be read from the server, so its page is not
      shown. This does not mean the domain is gone. Nothing was changed. Try
      again."
    - TR: "Bu alan adı sunucudan okunamadı; bu yüzden sayfası gösterilmiyor. Bu,
      alan adının kaldırıldığı anlamına gelmez. Hiçbir şey değiştirilmedi.
      Tekrar deneyin."
  - `domain.absent`
    - EN: "This domain is not on this server"
    - TR: "Bu alan adı bu sunucuda değil"
  - `domain.absentHint`
    - EN: "The server answered, and its list has no such domain. It may have
      been removed, or the address may be mistyped. Nothing was changed."
    - TR: "Sunucu yanıt verdi ve listesinde böyle bir alan adı yok. Kaldırılmış
      ya da adres yanlış yazılmış olabilir. Hiçbir şey değiştirilmedi."
  - `domain.noAccess`
    - EN: "This account has no access to this domain"
    - TR: "Bu hesabın bu alan adına erişimi yok"
  - `domain.noAccessHint`
    - EN: "The domain is on this server, but no part of it is shared with this
      account. The account owner can grant access under Team members."
    - TR: "Alan adı bu sunucuda, ancak hiçbir bölümü bu hesapla paylaşılmamış.
      Hesap sahibi, Ekip üyeleri altından erişim verebilir."
- *Bir alan adının dosyaları*
  - `files.checking`
    - EN: "Reading this folder…"
    - TR: "Bu klasör okunuyor…"
  - `files.unknown`
    - EN: "This folder could not be read from the server, so its contents are
      not shown. This does not mean the folder is empty. Nothing was changed.
      Try again."
    - TR: "Bu klasör sunucudan okunamadı; bu yüzden içeriği gösterilmiyor. Bu,
      klasörün boş olduğu anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar
      deneyin."
  - `files.contentUnknown`
    - EN: "The contents of this file could not be read from the server, so it
      was not opened for editing. Nothing was changed. Try again."
    - TR: "Bu dosyanın içeriği sunucudan okunamadı; bu yüzden düzenlemek için
      açılmadı. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `files.uploadUnreadable`
    - EN: "The browser could not read {name} from this device, so nothing was
      uploaded. Choose the file again."
    - TR: "Tarayıcı {name} dosyasını bu cihazdan okuyamadı; bu yüzden hiçbir şey
      yüklenmedi. Dosyayı yeniden seçin."
- *Bir alan adının sertifikası*
  - `ssl.checking`
    - EN: "Reading this domain’s certificate…"
    - TR: "Bu alan adının sertifikası okunuyor…"
  - `ssl.unknown`
    - EN: "The certificate of this domain could not be read from the server, so
      its state is not shown and a certificate cannot be requested or removed
      here yet. This does not mean the domain has no certificate. Nothing was
      changed. Try again."
    - TR: "Bu alan adının sertifikası sunucudan okunamadı; bu yüzden durumu
      gösterilmiyor ve şimdilik buradan sertifika istenemiyor ya da
      kaldırılamıyor. Bu, alan adının sertifikası olmadığı anlamına gelmez.
      Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `ssl.rereading`
    - EN: "Reading the certificate again. What is shown below is the earlier
      answer; the controls are off until the server has answered…"
    - TR: "Sertifika yeniden okunuyor. Aşağıda gösterilen önceki yanıttır;
      sunucu yanıt verene dek denetimler kapalı…"
  - `ssl.checkingProviders`
    - EN: "Reading the certificate authorities this server offers…"
    - TR: "Bu sunucunun sunduğu sertifika yetkilileri okunuyor…"
  - `ssl.providersUnknown`
    - EN: "The certificate authorities this server offers could not be read, so
      a certificate cannot be requested here yet. Nothing was changed. Try
      again."
    - TR: "Bu sunucunun sunduğu sertifika yetkilileri okunamadı; bu yüzden
      şimdilik buradan sertifika istenemiyor. Hiçbir şey değiştirilmedi. Tekrar
      deneyin."
- *İçe aktarım: abonelikler ve arşiv*
  - `import.checkingSubs`
    - EN: "Reading the subscriptions…"
    - TR: "Abonelikler okunuyor…"
  - `import.subsUnknown`
    - EN: "The subscriptions could not be read from the server, so a target
      cannot be chosen and the import cannot be started yet. This does not mean
      there are no subscriptions. Nothing was changed. Try again."
    - TR: "Abonelikler sunucudan okunamadı; bu yüzden şimdilik hedef seçilemiyor
      ve içe aktarım başlatılamıyor. Bu, abonelik olmadığı anlamına gelmez.
      Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `import.noSubs`
    - EN: "There is no subscription to import into yet. Create an account with a
      plan under Accounts first."
    - TR: "İçe aktarılacak bir abonelik henüz yok. Önce Hesaplar altında planlı
      bir hesap oluşturun."
  - `import.inspectUnanswered`
    - EN: "The server did not answer, so the archive was not inspected.
      Inspecting only reads the archive; nothing was changed. Try again."
    - TR: "Sunucu yanıt vermedi; bu yüzden arşiv incelenmedi. İnceleme arşivi
      yalnız okur; hiçbir şey değiştirilmedi. Tekrar deneyin."
- *İçe aktarım: yanıtı kaybolan uygulama*
  - `import.unknown.title`
    - EN: "The result of this import is not known"
    - TR: "Bu içe aktarımın sonucu bilinmiyor"
  - `import.unknown.body`
    - EN: "The connection dropped before the server answered. The import may
      have run completely, in part, or not at all. Nothing is sent again by
      itself, and starting it again is not offered until you have checked. Check
      whether {domain} is on this server now; checking only reads."
    - TR: "Sunucu yanıt vermeden bağlantı koptu. İçe aktarım tamamen, kısmen
      çalışmış ya da hiç çalışmamış olabilir. Hiçbir şey kendiliğinden yeniden
      gönderilmez; siz kontrol edene dek yeniden başlatma sunulmaz. {domain}
      alan adının şu an bu sunucuda olup olmadığını kontrol edin; kontrol yalnız
      okur."
  - `import.unknown.check`
    - EN: "Check {domain}"
    - TR: "{domain} alan adını kontrol et"
  - `import.unknown.checkAgain`
    - EN: "Check {domain} again"
    - TR: "{domain} alan adını yeniden kontrol et"
  - `import.unknown.unreadable`
    - EN: "The domain list could not be read, so it is still not known whether
      the import ran. Nothing was changed. Check again."
    - TR: "Alan adı listesi okunamadı; bu yüzden içe aktarımın çalışıp
      çalışmadığı hâlâ bilinmiyor. Hiçbir şey değiştirilmedi. Yeniden kontrol
      edin."
  - `import.unknown.present`
    - EN: "{domain} is on this server now, so the import created it. Which of
      its files, mail, DNS records and databases were imported is not known
      here, and the import is not started again from this page. Open the domain
      and look at each of them."
    - TR: "{domain} şu an bu sunucuda; yani içe aktarım onu oluşturdu.
      Dosyalarından, postasından, DNS kayıtlarından ve veritabanlarından
      hangilerinin aktarıldığı burada bilinmiyor ve içe aktarım bu sayfadan
      yeniden başlatılmaz. Alan adını açıp her birine bakın."
  - `import.unknown.open`
    - EN: "Open {domain}"
    - TR: "{domain} alan adını aç"
  - `import.unknown.absent`
    - EN: "{domain} is not on this server at this moment, so the import has not
      created it. If the server is still working on the archive it can appear
      later: check again in a moment. If it is still absent, you can start the
      import again."
    - TR: "{domain} şu an bu sunucuda değil; yani içe aktarım onu oluşturmadı.
      Sunucu hâlâ arşiv üzerinde çalışıyorsa sonradan görünebilir: biraz sonra
      yeniden kontrol edin. Hâlâ yoksa içe aktarımı yeniden başlatabilirsiniz."
  - `import.runAgain`
    - EN: "Start import again"
    - TR: "İçe aktarımı yeniden başlat"
- *Pano: lisans doğrulanamadığında lisans bildirimi; okunamayan sayı*
  - `license.noticeUnverified`
    - EN: "CelikPanel could not verify the license just now. This does not mean
      your license is missing or expired, and nothing was changed. Existing
      sites, mail, databases and scheduled tasks keep running. You can check
      again under License."
    - TR: "CelikPanel lisansı şu an doğrulayamadı. Bu, lisansınızın eksik ya da
      süresinin dolmuş olduğu anlamına gelmez ve hiçbir şey değiştirilmedi.
      Mevcut siteler, e-posta, veritabanları ve zamanlanmış görevler çalışmaya
      devam eder. Lisans bölümünden yeniden kontrol edebilirsiniz."
  - `license.noticeOpen`
    - EN: "Open License"
    - TR: "Lisans bölümünü aç"
  - `dashboard.countUnread`
    - EN: "could not be read"
    - TR: "okunamadı"
- *İzleme*
  - `monitoring.checking`
    - EN: "Reading the recorded measurements…"
    - TR: "Kaydedilen ölçümler okunuyor…"
  - `monitoring.unknown`
    - EN: "The recorded measurements could not be read from the server, so no
      charts are shown. This does not mean nothing was recorded. Nothing was
      changed. Try again."
    - TR: "Kaydedilen ölçümler sunucudan okunamadı; bu yüzden grafik
      gösterilmiyor. Bu, hiçbir şey kaydedilmediği anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
- *Bir bileşenin sayfası: kaydı*
  - `svc.checkingRecord`
    - EN: "Reading what is known about {name} on this server…"
    - TR: "Bu sunucuda {name} hakkında bilinen okunuyor…"
  - `svc.recordUnread`
    - EN: "Could not be read"
    - TR: "Okunamadı"
  - `svc.recordUnknown`
    - EN: "CelikPanel could not read what is known about {name} on this server,
      so its state is not shown and nothing is offered for it. This does not
      mean {name} is missing, stopped or unchecked. Nothing was changed. Try
      again."
    - TR: "CelikPanel bu sunucuda {name} hakkında bilineni okuyamadı; bu yüzden
      durumu gösterilmiyor ve onun için hiçbir işlem sunulmuyor. Bu, {name}
      bileşeninin eksik, durmuş ya da bakılmamış olduğu anlamına gelmez. Hiçbir
      şey değiştirilmedi. Tekrar deneyin."
  - `svc.recordStale`
    - EN: "The state of {name} could not be read again just now, so what is
      shown is the earlier answer. Nothing was changed. Start, stop and restart
      are off until it has been read again."
    - TR: "{name} durumu az önce yeniden okunamadı; bu yüzden gösterilen önceki
      yanıttır. Hiçbir şey değiştirilmedi. Başlat, durdur ve yeniden başlat,
      yeniden okunana dek kapalıdır."
  - `svc.installChecking`
    - EN: "Checking for a running operation…"
    - TR: "Süren bir işlem var mı, kontrol ediliyor…"
  - `component.checking`
    - EN: "Reading this component’s record…"
    - TR: "Bu bileşenin kaydı okunuyor…"
  - `component.unknown`
    - EN: "This component’s record could not be read from the server, so its
      unit, versions, ports, configuration files and log are not shown. This
      does not mean it has none. Nothing was changed. Try again."
    - TR: "Bu bileşenin kaydı sunucudan okunamadı; bu yüzden birimi, sürümleri,
      portları, ayar dosyaları ve günlüğü gösterilmiyor. Bu, bunların olmadığı
      anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `component.absent`
    - EN: "This server’s catalogue has no component “{id}”"
    - TR: "Bu sunucunun kataloğunda “{id}” bileşeni yok"
  - `component.absentHint`
    - EN: "The server answered, and its list has no such component. The address
      may be mistyped, or the component is not offered on this server. Nothing
      was changed."
    - TR: "Sunucu yanıt verdi ve listesinde böyle bir bileşen yok. Adres yanlış
      yazılmış olabilir ya da bileşen bu sunucuda sunulmuyor. Hiçbir şey
      değiştirilmedi."
- *Bir bileşenin sayfası: günlüğü*
  - `component.logsChecking`
    - EN: "Reading the log of {unit}…"
    - TR: "{unit} günlüğü okunuyor…"
  - `component.logsUnknown`
    - EN: "The log of {unit} could not be read from the server, so no lines are
      shown. This does not mean the log is empty. Nothing was changed. Try
      again."
    - TR: "{unit} günlüğü sunucudan okunamadı; bu yüzden hiçbir satır
      gösterilmiyor. Bu, günlüğün boş olduğu anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `component.logsNoMatch`
    - EN: "No line in the log contains “{filter}”."
    - TR: "Günlükte “{filter}” içeren satır yok."
- *Bileşenler listesinin kurulum penceresi*
  - `services.repo.checking`
    - EN: "Checking whether this component needs an additional package
      repository…"
    - TR: "Bu bileşenin ek bir paket deposuna ihtiyacı var mı, kontrol
      ediliyor…"
  - `services.repo.unknown`
    - EN: "CelikPanel could not check whether {name} needs an additional package
      repository on this server, so installing is not offered yet. This does not
      mean a repository is missing. Nothing was changed. Try again."
    - TR: "CelikPanel, {name} bileşeninin bu sunucuda ek bir paket deposuna
      ihtiyacı olup olmadığını kontrol edemedi; bu yüzden şimdilik kurulum
      sunulmuyor. Bu, deponun eksik olduğu anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `services.repo.stale`
    - EN: "The package repository of {name} could not be read again just now, so
      what is shown below is the earlier answer. Nothing was changed. Installing
      and changing the repository are off until it has been read again."
    - TR: "{name} bileşeninin paket deposu az önce yeniden okunamadı; bu yüzden
      aşağıda gösterilen önceki yanıttır. Hiçbir şey değiştirilmedi. Kurulum ve
      depo değişikliği, yeniden okunana dek kapalıdır."
  - `services.versionUnknown`
    - EN: "could not be checked"
    - TR: "kontrol edilemedi"
- *Yardım çekmecesi*
  - `help.loading`
    - EN: "Fetching the help text…"
    - TR: "Yardım metni getiriliyor…"
  - `help.unknown`
    - EN: "The help text could not be fetched from the panel. Nothing was
      changed. Try again."
    - TR: "Yardım metni panelden getirilemedi. Hiçbir şey değiştirilmedi. Tekrar
      deneyin."
- *Kurulum rehberi, düğmeyi adlandıran cümle (düğmede "Edit plan" / "Planı
  düzenle" yazar)*
  - `setup.guide.accessDNSResume`
    - EN: "This prerequisite is checked automatically. After it passes, the same
      setup continues. To change the reviewed names or addresses, use Edit plan
      below."
    - TR: "Bu gereksinim otomatik kontrol edilir. Doğrulanınca aynı kurulum
      devam eder. İncelenen adları veya adresleri değiştirmek için aşağıdaki
      Planı düzenle düğmesini kullanın."

**Aynı ekranlarda düzeltilenler.**

- Kurulum rehberindeki cümle düğmeyi "Edit setup plan" / "Kurulum planını
  düzenle" diye adlandırıyordu; düğmede "Edit plan" / "Planı düzenle" yazar.
  Cümle artık düğmeyi yazıldığı gibi adlandırır.
- Koyu temada erişim bekletmesinin ve yeniden yükleme bildiriminin karartması
  yarı güçte çizilir. Sayfa zaten laciverttir; açık temanın gerektirdiği güçte
  bu katmanların altındaki küçük soluk metin yaklaşık 1,5:1'e iniyordu.
- Telefonda bir bileşenin başlat, durdur ve yeniden başlat denetimleri sağ
  kenardan taşıyordu; artık alt satıra geçer.
- Hiçbir satırla eşleşmeyen günlük süzgeci "Günlük kaydı yok" diyordu; artık
  hiçbir satırın süzgeci içermediğini söyler.

**Geri gelmesi nasıl engelleniyor.**

- *Mandal.* Bu partiden sonra: 53 dosyada 27 / 43 / 12 / 83 / 25 (ilkinden
  sonra: 62 dosyada 37 / 58 / 14 / 109 / 29). Sonraki kaydın veritabanı ve
  posta yapılandırma ekranlarıyla aynı ağaçta: 47 dosyada 20 / 36 / 10 / 71 /
  23; testin sabitlediği budur. Listeden kalıcı olarak çıkanlar:
  `Settings`, `UsersPage`, `DomainFileManager`, `DomainSSLSettings`,
  `DomainDetail`, `ImportPage`, `LicenseNotice`, `MonitoringPage`,
  `ComponentDetail` ve yeni `ServiceRecordLookup`. Azalan ama hâlâ listede
  olanlar: `App` (tek bir yanıt gözlemcisi), `ServiceList` (kurulum penceresi
  taşındı; listenin kendisi taşınmadı), `Dashboard` (üç sayı okuması taşındı),
  `Layout` (alan adı rozeti taşındı), `ServiceShell` (hiçbir sayı değişmedi:
  okuması, kontrolü ve kurulumu üç güvenlik sözleşmesiyle satır satır
  sabitlenmiştir; bu yüzden yeni bir okuyucu yerine o yapının içinde bir
  "okunamadı" durumu kazandı).
- *Adres başına tek okuyucu.* `lib/managedServices.ts` (kayıtlı bileşen
  kayıtları, işlem izleyicinin güvenli taraf çözücüsüyle),
  `lib/subscriptions.ts`, `lib/accounts.ts`; alan adı listesini Alan Adları
  sayfası, bir alan adının sayfası, ada göre araması, pano ve gezinme rayı tek
  adres ve tek çözücüyle okur, böylece tek isteği paylaşırlar. Kayıtlı bileşen
  kayıtlarının, sonraki kaydın PostgreSQL ve MariaDB sayfaları dahil her
  okuyucu için tek çözücüsü vardır (`useComponentConfigFiles`, içinden tek olgu
  alınmış `useManagedServices`tir): liste olmayan bir yapılandırma dosyası
  listesini de reddeder. Sayfanın kendi okumasından sonraki 30 saniye içinde
  açılan bölüm o yanıtı kullanır ve istek göndermez; barındırma yetenekleri
  zaten böyleydi. Böylece bir bileşen sayfası, başlığının kendi isteğinin
  yanında paylaşılan tek istek yapar. `Remote` bir
  reddin HTTP durumunu taşır; böylece "böyle bir kayıt yok", "yanıt yok"tan
  ayrılabilir; `countText` bir sayıyı yazar; `CouldNotCheck`, Tekrar dene'nin
  yanında ikinci bir bakma yolu alır.
- *Bağlanan test* yukarıdaki her ekranı kazandı: tablonun 12 yeni satırı (her
  okuma dört biçimde esirgenir, sonra olumsuz yanıtlanır), ekranların kendi
  değişikliklerinin çevresinde ne yaptığına dair 14 test: isteği gönderen
  sayfadan ve başka bir sekmeden görülen sertifika isteği; yanıtsız sorgu;
  Hesaplar'da kaybolan yanıt; klasör değişimi; yeniden okuması yanıtlanan ve
  yanıtlanmayan sertifika isteği; alan adı varken ve yokken içe aktarımın
  kaybolan uygulaması; lisans bildirimi; başarısız izleme sorgusu; adıyla açılan
  alan adı; bir bileşenin kaydı, birimi ve Kur etiketi; ve bu dosyanın
  bağlayamadığı dört ekranın kaynağını okuyan bir test.
- *Yer.* Yardım metinleri (iki dil için yaklaşık 100 KiB), Yardım düğmesini
  taşıyan her sayfanın sabit bir parçasıydı ve Ayarlar sayfasını sınırına 0,29
  KiB kalacak kadar yaklaştırmıştı. Artık bir yardım çekmecesi açıldığında
  getirilir; çekmece getirdiğini ya da getiremediğini Tekrar dene ile söyler.
  Paket denetimi o parçayı adıyla arar; geri birleştirilirse derleme düşer.
  Hiçbir sınır yükseltilmedi: Ayarlar 272,90 → 180,67 KiB (gzip 79,71 → 48,35),
  bir alan adının sayfası 236,45 → 139,31 KiB.

**Sunucu tarafını gerektiren; burada değiştirilmedi.**

- `GET /api/v1/panel/certificate`, hem sertifika dosyası olmadığında hem de
  dosya okunamadığında ya da çözümlenemediğinde `https_enabled: false,
  self_signed: false` yanıtlar. Arayüz artık Panelin okuyabildiği bir sertifika
  bulamadığını söyler; ikisinden hangisi olduğunu söyleyemez.
- İçe aktarımın uygulamasının istek kimliği ve işlem kaydı yoktur ve isteğin
  kendi bağlamında çalışır. Kaybolan yanıttan sonra sonucu yalnız alan adı
  listesinden çıkarsanabilir. Tarayıcı çalıştırmasında sayfanın tek gönderimi
  sahte sunucuya altı ya da yedi bağlantıyla ulaştı (tarayıcı, altında kapanan
  bağlantıdaki isteği yineler); bu sahte sunucuya karşı zararsızdır ve tam da
  yinelenmezlik anahtarının var olma nedenidir. 2026-10-10'dan beri uygulama bir
  istek kimliği taşır (D-029; aşağıdaki o tarihli kayıt).
- Yanıtı kaybolan değişikliğin (hesaplar, planlar, dosyalar) de kimliği yoktur;
  ekran yalnız durumu yeniden okuyabilir.

**Yapılmayan.**

- 47 dosya hâlâ eski yolla okuyor (sonraki kaydın veritabanı ve posta
  yapılandırma ekranlarından önce 53). Bu partinin ekranlarından: kurulum penceresi
  dışındaki bileşenler listesi, sayıları dışındaki pano (sistem rakamları,
  güvenlik duvarı, denetim kaydı, bileşen özeti), gezinme rayının sürüm ve
  bileşen okumaları ve `ServiceShell`'in okuyucusu.
- Panodaki "Dikkat gerekenler" listesi alan adı listesine bağlıdır ve o
  geldiğinde belirir; liste bilerek yavaşlatıldığında altındaki her şey 118 px
  (telefonda 158 px) aşağı kaydı. Kullanımda, pano açıldığında ray listeyi
  zaten okumuştur.
- Panoda okunamayan bir sayının kendi Tekrar dene düğmesi yoktur; kartın açtığı
  sayfada vardır.
- Lisans bildirimi kendi okuması başarısız olduğunda hiçbir şey söylemez.
- Bu ekranlar için yönetici dışındaki roller denenmedi.

**Bu partinin tarayıcı incelemesi (2026-10-09).** Gerçek, kurulu bir Chrome'da,
yerel sahte sunucuya karşı (`web/tools/browser-inspect`, `twofactor`,
`panelcert`, `accounts`, `files`, `domainssl`, `importer`, `dashboard`,
`monitoring`, `lookup`, `component`, `installdialog`, `scrim` senaryoları):
masaüstü 1440×900 ve telefon 390×844, Türkçe ve İngilizce, açık ve koyu; sekiz
yapılandırmanın her birinde 69 durum.

- *Sekiz yapılandırmanın hepsinde ölçülen.* Hiçbir durum, sunucu söylemeden
  olumsuz bir cümle çizmedi; hiçbir kontrol durumu bildirim çizmedi; hiçbir
  başarısız okuma hâlâ kontrol ettiğini söylemedi. Sertifika alındıktan sonra
  isteği gönderen sayfa, kendi bölümündeki on saniyenin ardından bir kez,
  `https://panel.example.com:<port>/` adresine taşındı; "Burada kal"dan sonra,
  başka bir bölümden ve başka bir sekmede hiçbir şey taşınmadı. Bir isteğin
  sonucu doğrulanamazken "Sertifika al" kapalıydı. İçe aktarım sayfası
  uygulamayı bir kez gönderdi; kontrol yalnız `GET /api/v1/domains` istedi; "İçe
  aktarımı yeniden başlat" ancak alan adının olmadığı görüldükten sonra
  sunuldu. Pano sayıları önce "…", sonra sayı; başarısız okumalarda "–" okundu;
  gezinme rozeti önce yoktu, sonra "2" oldu. Bir dakika sonraki başarısız
  sorgudan sonra her izleme grafiği bildirimin altında hâlâ çiziliydi. Okuması
  yavaşken açılan klasör, az önce çıkılan klasörün hiçbir satırını göstermedi.
  Adresiyle açılan dört sayfa adresinde kaldı. Kaydı okunamayan bileşen
  "Okunamadı" ve yalnız Yardım'ı; birimi olmayan bileşen "Kurulu" ve yalnız
  Yardım'ı gösterdi. Kurulum penceresinde Kur; depo kontrol edilirken, kontrol
  edilemediğinde ve etkin olmayan zorunlu depo için kapalıydı. Yardım metni bir
  kez, çekmece açıldığında istendi. Bir alan adının sekmeleri, başarısız bir
  yetenek okumasından önce ve sonra aynıydı. Her kontrol durumu ile onu izleyen
  bilinen durum arasında, pano dışında (aşağıda), ölçülen hiçbir şey yer ya da
  boyut değiştirmedi.
- *Bakarak bulunan ve düzeltilen.* Telefonda sertifika kartı üç hazırlık
  adımıyla başlıyordu; bu yüzden durum ve "doğrulanamadı" görünür alanın
  altındaydı; artık önce durum gelir ve beliren bildirim görünür alana
  kaydırılır. Sertifikanın durum satırı telefonda yanıt gelince 34 px, iki
  faktör kartı 12 px büyüyordu; ikisi de genişliklerine göre bir en az
  yüksekliği korur. "Tekrar kontrol et" ile güvenli adres bağlantısı üst üste
  iki ayrı bloktu; artık aynı satırı paylaşır. Bir istekten sonra alan adının
  sertifikası yeniden okunurken "Sertifika yok", yalnızca okuduğunu söyleyen bir
  satırla başarı bildiriminin altında duruyordu; satır artık gösterilenin önceki
  yanıt olduğunu söyler. Servisi olmayan bir araç, sayfasının başında "Durdu"
  okunuyordu. Telefonda başlat, durdur ve yeniden başlat denetimleri sağ
  kenardan taşıyordu. İçe aktarım bildirimi uzun bir sütunun sonunda, telefonda
  görünür alanın dışında beliriyordu.
- *Görülen ve burada değiştirilmeyen.* Panonun dikkat listesi (yukarıda,
  "Yapılmayan"). Telefonda hesap ve dosya tabloları yana kayar; satır
  denetimleri tablo kaydırılana dek ekran dışındadır. Kapalı birincil düğme koyu
  temada etkin olana yakındır (kurulum penceresi). Başarı bildirimi birkaç
  saniyeliğine tema ve hesap denetimlerinin üstünü örter.
- *Kapsanmayan.* Herhangi bir gerçek sunucu, sertifika ya da yeniden başlatma:
  güvenli adrese taşınma kaydedildi ve durduruldu, hiç izlenmedi. Safari,
  Firefox, ekran okuyucu, dokunmatik aygıt; taklit görünümler; yönetici
  dışındaki roller. Hesap ya da plan oluşturan formlar gönderilmedi. Kurulum
  rehberi cümlesi katalogda değiştirildi, ekranda görülmedi.

#### Üçüncü parti: hizmet sayfaları, panodaki ilgi listesi, DNS ayarları ve DNS motorunun takılan değişikliği (2026-10-09)

Bileşen testleri ve yerel bir sahte sunucuya karşı tarayıcı incelemesiyle kaynak
durumu; gerçek sistemde çalıştırılmadı, kurulu sunucuya dokunulmadı. Aynı kural,
planlanandan küçük bir kümeye uygulandı: bu parti, değiştirdiği şey doğrulanabilsin
diye daraltıldı ve izin listesinin kalanına dokunulmadı ("Yapılmayanlar"a bakın).
Arayüzde okumaların nasıl gösterildiğini ve DNS motoru kartının bir isteğini kimin
gönderdiğini değiştirir; API, kayıtlı kayıt, erişim kapısı ya da yaşam döngüsü
değişmez ve hiçbir kabul işi kapanmaz.

**Bu ekranlar önceden ne gösteriyordu.**

- *Fail2ban.* Başarısız ya da henüz yanıtlanmamış okuma boş listeydi: ikisi de
  olan bir sunucuda "Aktif hapishane yok" ve "Banlı IP yok", iki sekmenin yanında 0;
  ayarlar sekmesinde ise hiçbir şey.
- *Nginx.* Üç okuma sürerken ve başarısız olduktan sonra her değer "—", hız
  sınırları "Tanımlı hız-limit bölgesi yok" idi.
- *PHP.* Aynı iki durumda "Eklenti bulunamadı"; anahtar, sunucu yanıt vermeden
  ekranda değişiyor, sunucu reddederse geri alınıyordu. php.ini düzenleyicisi
  başarısız okumayı tarayıcı uyarısıyla bildiriyor, sonra hiçbir şey çizmiyordu.
- *Dovecot.* İki değer de tek söz etmeden "—" idi.
- *PowerDNS.* Sayfa bileşen kayıtlarını kendi başına okuyordu; okuma başarısız
  olunca dosya listesini göstermiyor ve bir şey söylemiyordu.
- *DNS ayarları.* Başarısız ilk okuma, yeniden okuma yolu olmayan kırmızı bir
  banttı.
- *Pano.* `GET /api/v1/firewall` ne yanıt verirse güvenlik duvarının durumu
  olarak saklanıyordu. `enabled` taşımayan bir yanıt — Agent'ın 200 ile
  gönderdiği kendi hatası — "Güvenlik duvarı kapalı — tüm portlar açık" satırını
  "Aç" düğmesiyle çiziyordu. "İlgi istiyor" bölümü en yavaş okuma yanıt verince
  beliriyor ve sayfayı 118 px (telefonda 158 px) aşağı itiyordu.

**Metinler.** Aksi belirtilmedikçe anahtarlar `web/src/i18n/screens/server`
içindedir.

- *Fail2ban, hapishaneler* — kontrol ediliyor (`f2b.jails.checking`): EN "Reading
  Fail2ban’s jails…" · TR "Fail2ban’in hapishaneleri okunuyor…". Okunamadı
  (`f2b.jails.unknown`):
  - EN: "Fail2ban’s jails could not be read from the server, so they are not
    listed. This does not mean there are none. Nothing was changed. Try again."
  - TR: "Fail2ban’in hapishaneleri sunucudan okunamadı; bu yüzden listelenmiyor. Bu,
    hapishane olmadığı anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *Fail2ban, yasaklı adresler* — kontrol ediliyor (`f2b.banned.checking`): EN
  "Reading the addresses Fail2ban has banned…" · TR "Fail2ban’in yasakladığı
  adresler okunuyor…". Okunamadı (`f2b.banned.unknown`):
  - EN: "The addresses Fail2ban has banned could not be read from the server, so
    they are not listed. This does not mean none is banned. Nothing was changed.
    Try again."
  - TR: "Fail2ban’in yasakladığı adresler sunucudan okunamadı; bu yüzden
    listelenmiyor. Bu, yasaklı adres olmadığı anlamına gelmez. Hiçbir şey
    değiştirilmedi. Tekrar deneyin."
  - "Yasağı kaldır" yalnız sunucunun listelediği satır için vardır. Ardından,
    yanıt ne olursa olsun iki liste yeniden okunur; bu okuma başarısız olursa
    önceki liste ortak bildirimin (`common.staleNotice`) altında kalır ve "Yasağı
    kaldır" kapalıdır.
- *Fail2ban, ayarlar* — kontrol ediliyor (`f2b.config.checking`): EN "Reading
  Fail2ban’s settings…" · TR "Fail2ban’in ayarları okunuyor…". Okunamadı
  (`f2b.config.unknown`): EN "Fail2ban’s settings could not be read from the
  server, so they are not shown. Nothing was changed. Try again." · TR
  "Fail2ban’in ayarları sunucudan okunamadı; bu yüzden gösterilmiyor. Hiçbir şey
  değiştirilmedi. Tekrar deneyin."
- Her Fail2ban sekmesinin yanındaki sayı, liste bilinince sayıdır; okunurken "…",
  okunamayınca "–".
- *Nginx* — kontrol ediliyor (`nginx.global.checking`, `nginx.ssl.checking`,
  `nginx.rate.checking`): EN "Reading Nginx’s global settings…", "Reading Nginx’s
  TLS settings…", "Reading Nginx’s rate-limit zones…" · TR "Nginx’in genel
  ayarları okunuyor…", "Nginx’in TLS ayarları okunuyor…", "Nginx’in hız sınırı
  bölgeleri okunuyor…". Okunamadı (`nginx.global.unknown`, `nginx.ssl.unknown`,
  `nginx.rate.unknown`):
  - EN: "Nginx’s global settings could not be read from the server, so they are
    not shown. This does not mean they are not set. Nothing was changed. Try
    again." / "Nginx’s TLS settings could not be read from the server, so they
    are not shown. This does not mean they are not set. Nothing was changed. Try
    again." / "Nginx’s rate-limit zones could not be read from the server, so
    they are not listed. This does not mean none is defined. Nothing was
    changed. Try again."
  - TR: "Nginx’in genel ayarları sunucudan okunamadı; bu yüzden gösterilmiyor.
    Bu, ayarlanmadıkları anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar
    deneyin." / "Nginx’in TLS ayarları sunucudan okunamadı; bu yüzden
    gösterilmiyor. Bu, ayarlanmadıkları anlamına gelmez. Hiçbir şey
    değiştirilmedi. Tekrar deneyin." / "Nginx’in hız sınırı bölgeleri sunucudan
    okunamadı; bu yüzden listelenmiyor. Bu, tanımlı bölge olmadığı anlamına
    gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - "—" yalnız bilinen bir yanıtın boş bıraktığı değer için çizilir. Hız sınırı
    tablosunun ilk sütununda çevrilmemiş "Name" başlığı vardı; artık
    `nginx.rl.name` (EN "Name" · TR "Ad").
- *PHP, bir sürümün eklentileri* — kontrol ediliyor (`php.extensions.checking`):
  EN "Reading the extensions of PHP {version}…" · TR "PHP {version} eklentileri
  okunuyor…". Okunamadı (`php.extensions.unknown`):
  - EN: "The extensions of PHP {version} could not be read from the server, so
    they are not listed and cannot be switched here yet. This does not mean there
    are none. Nothing was changed. Try again."
  - TR: "PHP {version} eklentileri sunucudan okunamadı; bu yüzden listelenmiyor
    ve şimdilik buradan açılıp kapatılamıyor. Bu, eklenti olmadığı anlamına
    gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - Anahtar yalnız sunucunun listelediği eklenti için vardır. Birine basmak
    değişikliği bir kez gönderir; ardından liste yeniden okunur ve anahtar, kabul
    edilse de reddedilse de sunucunun söylediğini gösterir. Bu sırada ve liste
    önceki yanıtken anahtarlar kapalıdır.
- *PHP, bir sürümün php.ini dosyası* — kontrol ediliyor (`php.ini.checking`): EN
  "Reading php.ini of PHP {version}…" · TR "PHP {version} için php.ini
  okunuyor…". Okunamadı (`php.ini.unknown`): EN "php.ini of PHP {version} could
  not be read from the server, so its settings are not shown and cannot be
  changed here yet. Nothing was changed. Try again." · TR "PHP {version} için
  php.ini sunucudan okunamadı; bu yüzden ayarları gösterilmiyor ve şimdilik
  buradan değiştirilemiyor. Hiçbir şey değiştirilmedi. Tekrar deneyin." Form
  yalnız bir yanıttan kurulur; başka bir sürüm için okunan hiçbir şey formda
  kalmaz.
- *Dovecot, çalışma süresi ve bağlantılar*: okunurken "…", okunamayınca "–" ve
  kartların altında (`dovecot.statsUnknown`):
  - EN: "Dovecot’s uptime and connection count could not be read from the server,
    so they are not shown. This does not mean Dovecot is stopped or has no
    connections. Nothing was changed. Try again."
  - TR: "Dovecot’un çalışma süresi ve bağlantı sayısı sunucudan okunamadı; bu
    yüzden gösterilmiyor. Bu, Dovecot’un durduğu ya da bağlantı olmadığı anlamına
    gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *PowerDNS, yapılandırma dosyaları*: PostgreSQL ve MariaDB sayfalarıyla aynı
  paylaşılan okuma ve aynı iki cümle (`dbconf.files.checking`,
  `dbconf.files.unknown`, "PowerDNS" ile).
- *DNS ayarları (Ayarlar → DNS)* — kontrol ediliyor (`dnssrv.checking`): EN
  "Reading this server’s DNS settings…" · TR "Bu sunucunun DNS ayarları
  okunuyor…". Okunamadı (`dnssrv.unknown`), Tekrar dene ile; sunucunun açıkladığı
  ret altında gösterilir:
  - EN: "The DNS settings of this server could not be read, so they are not shown
    and cannot be changed here yet. This does not mean DNS is not set up. Nothing
    was changed. Try again."
  - TR: "Bu sunucunun DNS ayarları okunamadı; bu yüzden gösterilmiyor ve şimdilik
    buradan değiştirilemiyor. Bu, DNS’in kurulmadığı anlamına gelmez. Hiçbir şey
    değiştirilmedi. Tekrar deneyin."
- *Pano, "İlgi istiyor"* (anahtarlar `web/src/i18n/screens` içinde). Bölüm ilk
  çizimden beri sayfadadır. Kalem yalnız sunucunun verdiği yanıttan listelenir.
  Liste dört okumadan kurulur (süresi dolan sertifikalar, alan adı listesi,
  güvenlik duvarı, bileşen kayıtları):
  - biri sürerken (`dashboard.attentionChecking`): EN "Checking what needs
    attention on this server…" · TR "Bu sunucuda ilgi isteyen bir şey olup
    olmadığı kontrol ediliyor…";
  - biri okunamadığında (`dashboard.attentionUnread`), yalnız başarısız olanları
    okuyan Tekrar dene ile: EN "Part of this server’s state could not be read, so
    this list may be incomplete. This does not mean something is wrong. Nothing
    was changed. Try again." · TR "Bu sunucunun durumunun bir bölümü okunamadı;
    bu yüzden bu liste eksik olabilir. Bu, bir şeyin yanlış olduğu anlamına
    gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin.";
  - dördü de yanıt verdiğinde ve listede bir şey yokken
    (`dashboard.attentionNone`): EN "Nothing CelikPanel read needs action:
    certificates, the firewall and the installed components." · TR "CelikPanel’in
    okuduklarında işlem gerektiren bir şey yok: sertifikalar, güvenlik duvarı ve
    kurulu bileşenler.";
  - aynı durumda, bileşen kayıtları güncel değilken
    (`dashboard.attentionNoneUnchecked`): EN "No certificate or firewall setting
    needs action. The installed components were not checked recently." · TR
    "İşlem gerektiren bir sertifika ya da güvenlik duvarı ayarı yok. Kurulu
    bileşenlere yakın zamanda bakılmadı." Ne yapılacağı, listenin üstündeki
    "Sistem servisleri" kartındadır; kart o durumda bileşen durumunun eski
    olduğunu söyler ve Bileşenler sayfasını gösterir.
  - Bu, daha önce kaldırılan "her şey yolunda" satırı değildir: neyin okunduğunu
    adlandırır ve yakın zamanda kimsenin bakmadığı bileşenler adına konuşmaz.
  - "Kontrol ediliyor" satırı yalnız listede hiçbir şey yokken çizilir. Bir kalem
    listelenmişken başka bir okuma hâlâ sürüyorsa bu, sayının yanında söylenir
    (etiketi kontrol cümlesi olan küçük bir dönen işaret); böylece listede
    belirip sonra kaybolan bir satır olmaz.
  - "Güvenlik duvarı kapalı" ve "Aç" yalnız `enabled: false` taşıyan yanıt için
    vardır. Boolean `enabled` taşımayan ya da Agent'ın `error` alanını taşıyan
    yanıt "okunamadı"dır.

**DNS motoru kartı: yoklama yalnız okur (karar).** Bir DNS motoru değişikliği
izlenirken kart `GET /api/v1/dns/engine` adresini 3 saniyede bir okur (değişiklik
iki dakikadır yeni bir şey kaydetmediyse 15 saniyede bir). Bu kayda kadar aynı
zamanlayıcı, tam işlemin `updated_at` değeri iki dakikalık olduğunda, en çok üç
kez ve bir dakika arayla `POST /api/v1/dns/engine/reconcile` de gönderiyordu. Bu
istek hâlâ gereklidir — çalışanı kaybolmuş, kabul edilmiş bir değişikliğin kayıtlı
kaydını kapatan odur — ama okuma değildir: sunucu değişiklik kilidini alır,
kayıtlı kaydı yeniden yazabilir ve `reconciled_operation` kaydını oturumdaki
yönetici adına denetim günlüğüne yazar. Zamanlayıcı onu, belki kimsenin bakmadığı
bir sekmede, ekran "Salt okunur kontroller 15 saniyede bir sürer" derken
gönderiyordu.

İki yol değerlendirildi: tek bir otomatik denemeyi korumak ve onu burada
"Yoklama ve sayfa yenileme okumadır" kuralının (yukarıda) istisnası olarak
kaydetmek, ya da isteği ekrandaki kişiye vermek. İkincisi seçildi: istek denetim
günlüğünde bir kişiye yazıldığı için o kişinin eylemi olmalıdır; yoklama kuralına
bir istisnayı bu belgenin sonraki her okuyucusu hatırlamak zorunda kalırdı; ve
hiçbir şey kaybedilmez: kilit zaten sahibine sayfada kalmasını söylüyordu,
değişikliğin kendisi de iki yolda da yeniden başlatılmaz.

- Zamanlayıcı isteği sıfır kez gönderir. İstek yalnız bir düğmeden çıkabilir:
  karttaki `Durumu yenile` (önceki gibi, bir değişiklik izlenirken kapalıdır) ve
  "Şimdi kontrol et"; bu, değişiklik takılıyken kilitte, yoklama güvenlik
  sınırında durduktan sonra ise karttadır.
- "Şimdi kontrol et" kilitte yalnız tam işlem (aynı istek ve hedef) iki dakikadır
  yeni bir şey kaydetmediğinde sunulur; aynı anda tek istek; yanıtı yalnız aynı
  istek ve hedefe, yoklamanın kullandığı aynı "değişiklik bitti" denetimiyle
  uygulanır.
- *Güvenlik sınırından sonra.* Yoklama, kesin bir sonuç olmadan 31 dakika ya da
  180 okumadan sonra durur ve kilit bırakılır (ikisi de önceki gibi). Bu kayda
  kadar zamanlayıcı o ana dek kendi isteklerini göndermiş olurdu; hiçbiri
  gönderilmediğinde ve değişiklik çözülmemişken `Durumu yenile` kapalıyken,
  arayüzde kayıtlı kaydı kapatabilecek hiçbir şey kalmazdı. Bu yüzden kart, tam
  bir işlem için o durumda aynı "Şimdi kontrol et"i, işlemin ilerlemesinin
  altındaki bir bildirimde sunmayı sürdürür. Bildirim, orada doğru olmayan
  "Otomatik takip 15 saniyede bir devam ediyor" cümlesinin yerini alır. Sayfayı
  yenilemek durumu bir kez okur ve bu bildirime döner.
- Metinler (`web/src/i18n/dnsEngine.ts`). İlk cümle (`dnsEngine.guard.reconcileDue`):
  EN "CelikPanel has not confirmed this change for {minutes} minutes: the server
  has recorded no new step in that time." · TR "CelikPanel bu değişikliği
  {minutes} dakikadır doğrulayamadı: sunucu bu sürede yeni bir adım kaydetmedi."
  Ardından (`dnsEngine.guard.reconcileOffer`):
  - EN: "CelikPanel keeps reading the state every 15 seconds and changes nothing
    by itself. As this server’s administrator you can choose Check now:
    CelikPanel then compares its saved record of this change with what the DNS
    service did, and closes the record if the change has ended. That is logged
    under your account and does not start the change again."
  - TR: "CelikPanel durumu 15 saniyede bir okumayı sürdürüyor ve kendiliğinden
    hiçbir şeyi değiştirmiyor. Bu sunucunun yöneticisi olarak Şimdi kontrol et’i
    seçebilirsiniz: CelikPanel o zaman bu değişikliğin kayıtlı kaydını DNS
    hizmetinin gerçekten yaptığıyla karşılaştırır ve değişiklik bittiyse kaydı
    kapatır. Bu işlem hesabınız adına denetim günlüğüne yazılır ve değişikliği
    yeniden başlatmaz."
  - Düğme (`dnsEngine.guard.checkNow`): EN "Check now" · TR "Şimdi kontrol et".
  - Değişikliği bitirmeyen bir kontrolden sonra ilk cümlenin yerini şunlardan biri
    alır: (`dnsEngine.guard.reconcileChecked`) EN "Checked at {time}: the change
    has not finished yet." · TR "Saat {time} itibarıyla kontrol edildi: değişiklik
    henüz bitmedi."; sunucu reddettiyse sunucunun kendi reddi; ya da
    (`dnsEngine.guard.reconcileUnread`) EN "Checked at {time}, but the DNS state
    could not be read afterwards." · TR "Saat {time} itibarıyla kontrol edildi,
    ancak ardından DNS durumu okunamadı."
  - Güvenlik sınırından sonra, kartta: ilk cümle
    (`dnsEngine.guard.deadlineDue`) EN "CelikPanel has stopped checking this
    change by itself: it reached its safety limit without a final result." · TR
    "CelikPanel bu değişikliği kendiliğinden kontrol etmeyi bıraktı: kesin bir
    sonuç olmadan güvenlik sınırına ulaştı." Ardından
    (`dnsEngine.guard.deadlineOffer`), aynı düğmeyle:
    - EN: "Nothing is changed by itself. As this server’s administrator you can
      choose Check now: CelikPanel then compares its saved record of this change
      with what the DNS service did, and closes the record if the change has
      ended. That is logged under your account and does not start the change
      again."
    - TR: "Kendiliğinden hiçbir şey değiştirilmez. Bu sunucunun yöneticisi olarak
      Şimdi kontrol et’i seçebilirsiniz: CelikPanel o zaman bu değişikliğin
      kayıtlı kaydını DNS hizmetinin gerçekten yaptığıyla karşılaştırır ve
      değişiklik bittiyse kaydı kapatır. Bu işlem hesabınız adına denetim
      günlüğüne yazılır ve değişikliği yeniden başlatmaz."
    - Oradaki bir kontrolden sonra ilk cümlenin yerini kilitteki gibi şunlardan
      biri alır: `reconcileChecked`, sunucunun reddi ya da `reconcileUnread`.
  - `dnsEngine.guard.stalled` ("İki dakikadır yeni kalıcı sunucu aşaması
    kaydedilmedi…") kaldırıldı; tam işlemin bilinmediği durum
    (`dnsEngine.guard.awaitingStalled`) değişmedi ve kilitte de güvenlik
    sınırından sonra da bir şey sunmaz.

**Ortak parçalarda dört düzeltme.**

- *Biten bir bileşen işlemi, gösterileni yeniler.* Kayıtlı bileşen kayıtlarını
  paylaşılan okumayla gösteren ekranlar bir yanıtı yarım dakika tutar; bu yüzden
  kurulumdan hemen sonra açılan PostgreSQL ya da MariaDB sayfası 30 saniyeye kadar
  önceki taramayı listeleyebiliyordu. İzleyici artık o okumaya, işlem başına bir
  kez, bitişi taze taramayla doğruladığı noktada (başarı ya da hata) yeniden
  okumasını söyler; bunu hiçbir zaman bir yoklamadan yapmaz. Böyle bir ekran açık
  değilse istek gönderilmez (`web/src/lib/remote.ts` içinde `refreshRemote`).
- *Panodaki ilgi listesi yerini korur* (yukarıda): kalem yokken ya da bir kalem
  varken altındaki hiçbir şey yer değiştirmez; sonraki her kalem kendi satırını
  ekler. Kutu, tek bir yanıtın içine koyabileceği en uzun şeyin yüksekliğini
  ayırır: geniş ekranda bir satır, `lg` genişliğinin altında üç satır; orada
  sakin satır üç, tek kalem iki satıra sarar. İçindeki, kutuda ortalanır. İki
  sakin satır bu yüzden aynı uzunluktadır.
- *Kapalı düğme artık bir eylem çağrısına benzemez.* Çukur bir dolgusu vardı; koyu
  temada bu, açık renkli etkin düğmenin yanında açık etiketli lacivert bir bloktu.
  Kullanılamayan denetimin her iki temada da dolgusu yoktur ve çerçevesi kendi
  etiketinin renginde kesik çizgilidir; çalışan düğme çukur dolguyu ve dönen
  işaretini korur.
- *Yapılandırma düzenleyicisinin kartı yüksekliğini korur.* Dosya okunurken tek
  satır, sonra düzenleyicinin tamamıydı; ham dosyaları, genel bakışı ve günlüğü
  aşağı itiyordu. Kart her durumda pencerenin kalanını alır; altındaki her şey
  önce de sonra da görünür alanın altında başlar. Ham dosya düzenleyicisi metin
  alanının yüksekliğini ayırır; MariaDB sayfasında dosya seçicinin yeri dosyalar
  okunurken ayrılır.

Ayrıca: izlenen bir işlemin kilidi telefonun penceresinden uzun olabilir (üç
ayrıntı, bir ileti ve bir eylem). Hiçbir yere kaymıyor, üstten ve alttan
kesiliyordu; artık pencerenin içinde kayar.

**Geri gelmesi nasıl önleniyor.** `web/tests/remote-state-mounted-batch3.test.mjs`
bu ekranların her birini, her okuması dört biçimde alıkonmuş hâlde bağlar ve
olumsuz metin çizilmemesini, değiştiren hiçbir denetimin açık olmamasını ve Tekrar
dene'nin yalnız okuma göndermesini şart koşar; paylaşılan okumanın tek yenilemesini
de tutar. Aynı dosya panoyu, ilgi listesinin dört okumasının her biri aynı dört
biçimde alıkonmuş hâlde ve güvenlik duvarı Agent'ın hatasını 200 ile yanıtlarken
bağlar: "Güvenlik duvarı kapalı" yok, "Aç" yok, sakin satır yok, okuma dışında
istek yok ve Tekrar dene yalnız okunamayanı okur; listelenmiş bir kalem varken
süren başka bir okumanın "kontrol ediliyor" satırı çizmediğini ve güvenlik
duvarı çözücüsünün "kapalı"yı yalnız Agent'ın gönderdiği bir boolean olarak kabul
ettiğini tutar. Gerçek DNS motoru kartını da, dört dakikadır hiçbir şey
kaydetmemiş bir değişikliğin üzerinde bağlar: yoklama okuma dışında istek
göndermez (kartın bu kayıttan önceki hâli burada, aralarında uzlaştırma isteğiyle
başarısız olur), iki kez basılan "Şimdi kontrol et" tek istek gönderir, ret
kilitte söylenir ve güvenlik sınırından sonra kilit bırakılır, döngü artık okumaz
ve karttaki bildirim o tek isteği gönderir. `component-operation-setup-scan-runtime`, "doğrulanmış bitişte bir
kez, doğrulanmamış bitişte hiç" kuralını tutar. `external-operation-lock-contract`
otomatik uzlaştırma isteğinin sınırlarını sabitliyordu; artık yoklama döngüsünde
böyle bir istek ve `fetch` bulunmadığını, isteğin tam iki çağrı yeri olduğunu
(`Durumu yenile` ve sahibin kontrolü), sahibin kontrolüne yalnız iki düğmeden
ulaşıldığını (kilit ve güvenlik sınırından sonra kart), tam bir işlem için
güvenlik sınırında sunulmaya devam ettiğini ve tek uçuşlu, tam işleme bağlı ve
değişiklik isteğine ulaşamaz olduğunu sabitler. `dashboard-truth-contract`, sakin
satırın koşullarını ve hiçbir yanıtın çözülmeden güvenlik duvarı durumu olarak
saklanmadığını tutar. `button-disabled-contrast-contract`, kapalı etiketi bir
düğmenin durduğu her yüzeyde, her palette ölçer (önceden: tek yüzeyde); etkin
birincil dolguyu da aynı yüzeylere karşı ölçer: ürünün açık ve koyu temalarında
en az 3:1 (ölçülen en düşük 7,8:1), taklit görünümlerde bugünkü 2,87:1'den düşük
değil; orada farkı kesik çizgili çerçeve taşır. Mandal: bu partiden önce 47
dosyada 20 / 36 / 10 / 71 / 23, sonra 40 dosyada 8 / 28 / 10 / 57 / 19.

**Yapılmayanlar.**

- 40 dosya hâlâ eski biçimde okuyor. Bu partide ulaşılmadı ve
  dokunulmadı: bileşenler listesi ve işlem izleyicinin kendi okumaları
  (`ServiceList`, `ComponentOperation`), `ServiceShell`, panonun kalanı (sistem
  değerleri, denetim izi, bileşen özetinin kendi okuması, hazırlık yoklaması),
  listedeki her alan adı bölümü (`HostingTypePanel`, `DomainDNSManager`, yedekler,
  uygulamalar, günlükler, PHP, genel, sertifika özeti, posta kimlik doğrulaması),
  iki veritabanı penceresi, sunucu kurulum sihirbazı, mağaza ve eklenti sayfaları,
  VPN, denetim günlüğü, ekip sayfası, güvenlik denetimi kartı ve panel veritabanı
  sayfası.
- Bilerek bırakılanlar ve onları sabitleyen sözleşme: `Layout`
  (`layout-server-identity-contract` içindeki tek sınırlı
  `fetch('/api/v1/panel/version'` ve yalnız-yönetici sıfırlaması;
  `component-inventory-contract` içindeki
  `api.getServices().then(publishComponentCensus)`), `SystemUpdateOperation`
  (`system-update-outcome` ve `panel-update-ui-contract` içindeki tam durum ve
  kurtarma okumaları; bilerek güvenli tarafta kalır), `PanelUpdateCard`
  (`panel-update-card-mounted`), `DNSEngineCard`'ın kendi durum okuması
  (`dns-engine-ui-contract`), panonun hazırlık okuması
  (`dashboard-firewall-confirmation-contract`). Erişim kapıları
  (`usePanelSession`, `LicenseOnboarding`, `RecoveryAccess`, `App`) bilinmeyeni
  olumsuzdan zaten ayırır; yalnız ham okumaları sayılır ve bunlar taşınmadı.
- Pano listede kalır (1 / 3 / 0 / 4): denetim izi, sistem değerleri, hazırlık
  yoklaması ve bileşen kayıtlarını kendi okuması paylaşılan katmanda değildir.
  Bileşenler sayfasının güvenlik duvarı paneli (`ServiceList`) hâlâ
  `GET /api/v1/firewall` adresini kendi okur.
- DNS motoru kartının `dnsEngine.guard.deadline` cümlesi, güvenlik sınırında,
  kilidin bırakıldığı anda kilide yazılır; bu yüzden onu kimse görmez. Bu kayıttan
  önce de böyleydi ve değişmedi. Sahibin orada artık gördüğü, yalnız tam bir
  işlem için, karttaki "Şimdi kontrol et" bildirimidir (yukarıda).
- DNS motoru kartının bağlanan testi, kartın ilk yoklamasını (durum okunduktan
  yarım saniye sonra; eski zamanlayıcı isteğini orada gönderiyordu) ve sahibin
  kontrolünü kapsar; sonraki, daha yavaş yoklamalar kaynak sözleşmesiyle tutulur
  ve tarayıcı çalıştırmasında sayıldı.
- php.ini düzenleyicisi hâlâ yalnız İngilizcedir ve kaydı hâlâ tarayıcı
  pencereleriyle onaylayıp bildirir; yalnız okuması değiştirildi.
- İlgi listesi şu durumlarda hâlâ yer değiştirir: ikinci bir kalem geldiğinde
  (sonraki her kalem kendi satırını ekler), bir okuma başarısız olduğunda
  (bildirim bir satırdan uzundur) ve 390 px'ten dar bir ekranda sakin satır
  dördüncü bir satıra ihtiyaç duyarsa.
- Kontrol edilemedi bildirimi okumanın neden başarısız olduğunu hâlâ söylemez.
- Gerçek sunucuda doğrulanmadı; sahte sunucuya karşı tek bir Chrome.

**Bu grubun tarayıcı incelemesi (2026-10-09).** Kurulu, gerçek bir Chrome'da,
yerel sahte sunucuya karşı (`web/tools/browser-inspect`, `servicepages`,
`attention`, `dnssettings`, `dnsreconcile`, `editorheight` senaryoları; önceki
grupların her senaryosu aynı derlemede yeniden çalıştırıldı): masaüstü 1440×900
ve telefon 390×844, Türkçe ve İngilizce, açık ve koyu.

- *Sekiz yapılandırmanın hepsinde ölçüldü.* Bu ekranların hiçbir "kontrol
  ediliyor" ya da "kontrol edilemedi" durumunda ekranda olumsuz bir cümle yoktu.
  Panodaki ilgi listesinin altında, "kontrol ediliyor" durumu ile yerleşmiş
  sayfa arasında hiçbir şey yer değiştirmedi (0 px): bileşenler güncelken
  listelenecek bir şey yokken, güncel değilken listelenecek bir şey yokken, bir
  kalem varken ve bir kalem listelenmişken başka bir okuma sürerken. DNS
  değişikliği takılıyken, sayfaya kimse dokunmadan geçen 34 saniyede (iki yavaş
  yoklama) hiçbir uzlaştırma isteği gelmedi; her "Şimdi kontrol et" tam bir istek
  gönderdi. Güvenlik sınırından sonra kilit çizilmedi, 20 saniyede hiçbir türden
  istek gelmedi, kart takibin sürdüğünü söylemedi ve karttaki her "Şimdi kontrol
  et" tam bir istek gönderdi. Yapılandırma düzenleyicisinin kartının altındaki
  ham dosyalar, dosya okunurken de sonra da görünür alanın altında başladı.
  Dovecot değerlerinin altındakiler, yanıt geldiğinde yer değiştirmedi. Fail2ban,
  Nginx ve PHP sayfalarında sekme içeriğinin altında bir şey durmaz; bu yüzden
  yeri ölçülebilecek bir şey yoktu.
- *Bakarak ya da ölçerek bulundu ve düzeltildi.*
  - Telefonda ilgi listesi geldiğinde sayfayı aşağı itiyordu: listelenecek bir
    şey yokken 24 px, bir kalem varken 12 px; çünkü bir satır ayrılmıştı, oysa
    sakin satır orada üç, bir kalem iki satır tutar. Kutu artık `lg`
    genişliğinin altında üç satır ayırır; güncel olmayan bileşenler için olan ve
    yaklaşık iki kat uzun olan sakin satır da ötekinin uzunluğuna kısaltıldı.
  - Panoda, DNS ayarlarında ve php.ini sekmesinde "kontrol edilemedi" bildirimi
    bölümün kendi kutusunun içindeydi, kutu içinde kutu; üçünde de tek başına
    duruyor.
  - DNS değişikliğinin kilidi, bileşen izleyicinin "bağlantı kesildi" simgesini
    ve "Sayfayı yenile"yi çiziyordu. Bu, sahte sunucudandı: izleyicinin etkin
    bileşen işlemi okumasını yalın bir `null` ile yanıtlıyordu; oysa Panel her
    zaman `{"operation": null}` yanıtlar (`cmd/panel/service_operations.go`).
    Sahte sunucu artık zarfı yanıtlıyor; kilit dikkat işaretini gösteriyor ve
    yenileme düğmesi çizmiyor.
  - Bir kontrolden sonra kilit "…değişiklik henüz bitmedi. Durumu 15 saniyede bir
    okumayı sürdürüyor…" diyordu; ikinci cümle artık CelikPanel'i adlandırıyor.
  - Güvenlik sınırından sonra kart, durduğunu söyleyen bildirimin yanında
    "Otomatik güncelleniyor" gösteriyordu; rozet orada çizilmiyor.
  - DNS değişikliğinin kilidi telefon penceresinden uzun olabiliyor ve üstten,
    alttan kesiliyordu; artık pencerenin içinde kayıyor.
  - Yeni Türkçe cümleler, sayfanın "hapishane" dediği yerde "hapis" diyordu.
  - Senaryoların iki değeri ölçüm değildi: Fail2ban, Nginx ve PHP sayfalarındaki
    "0 px" sayfanın kendi yeriydi, Dovecot ölçümü de İngilizcede hiçbir öğe
    bulamıyordu. Senaryolar artık yalnız bulunan bir öğe için değer kaydeder,
    bulunamazsa başarısız olur.
- *Görüldü ve değiştirilmedi.* Telefonda Fail2ban tabloları yana kayar; "Yasağı
  kaldır" tablo kaydırılana dek ekran dışındadır (Alan Adları ve Veritabanları
  tablolarındaki gibi). Kilidin iletisi uzundur ve tamamı dikkat renginde
  yazılır; bu, kaplamanın mevcut biçimidir. Panodaki "Son etkinlik", boş bir iz
  için "–" gösterir (taşınmadı). Bir yasak kaldırıldıktan sonra liste yeniden
  okunamazsa, bildirim balonu "IP yasağı kaldırıldı" derken önceki listenin
  üstündeki ortak bildirim "Hiçbir şey değiştirilmedi" der: o cümle, Veritabanları
  sayfasında bir silmeden sonra olduğu gibi, okumadan söz eder.
- *Kapsanmadı.* Gerçek sunucu; Safari, Firefox, ekran okuyucu, dokunmatik cihaz;
  taklit görünümler; yönetici dışındaki roller. PowerDNS sayfasının dosya
  listesinin okunurken ya da okunamadığındaki hâli ve php.ini düzenleyicisinin
  kaydı yalnız bağlanan testle kapsanır. Bu kaydın "önce" değerleri (118 px,
  telefonda 158 px) yeniden ölçülmedi.

#### Dördüncü parti: bir alan adının panelleri, yanıtı gelmeyen değişiklik, telefonda satır eylemleri (2026-10-09)

Bileşen testleri ve yerel bir sahte sunucuya karşı tarayıcı incelemesiyle kaynak
durumu; gerçek sistem çalıştırması ve kurulu sunucu yok. Aynı kural, bir alan
adının sayfasındaki panellere uygulandı. Okumaların ve yiten yanıtların
arayüzde nasıl gösterildiğini değiştirir; API, saklanan kayıt, erişim kapısı ya
da yaşam döngüsü değişmez ve hiçbir kabul işi kapanmaz. Sunucu gerektirenler
aşağıda "Sunucu gerektirir" başlığındadır.

**Bu paneller önce ne gösteriyordu.**

- *DNS kayıtları.* Durumu okunamayan bölge, "DNS bölgesi durumu denetlenemedi"
  başlıklı bir boş durumdu. Kayıtların başarısız okuması bir bildirim balonu ve
  kırmızı bir satır çıkarıyor, altında "Henüz kayıt yok" ve "Toplam 0 öğe"
  kalıyordu. DNSSEC kartı okuması yanıtlanana dek yoktu, sonra kayıtları aşağı
  itiyordu; `secured` taşımayan yanıt "imzasız" diye okunuyor ve "Bölgeyi
  imzala" sunuluyordu.
- *Barındırma tipi.* Başarısız okuma, sonu gelmeyen bir dönen simge bırakıyordu.
  Node.js sürümleri, okuması başarısız olunca boş listeydi. Canlı uygulama
  paneli kayıtlı tip için değil formda seçilen tip için çiziliyordu; yalnız
  seçilmiş bir tip, var olmayan bir uygulamayı yokluyordu (beş saniyede bir
  409). İki okuması yutuluyordu: yanıt yokken "Durdu" ve "Henüz günlük satırı
  yok", Başlat da sunuluyordu.
- *PHP.* Kırmızıyla "PHP ayarları yüklenemedi"; yeniden okuma yolu yoktu. Havuz
  formu eksik her değeri bir varsayılanla (`dynamic`, 5, 2, 1, 3, `www-data`)
  dolduruyor ve kaydediyordu.
- *Genel ayarlar.* Kırmızıyla "Ayarlar yüklenemedi"; Tekrar dene yoktu.
- *Uygulamalar.* Başarısız okuma için "Kullanılabilir uygulama yok".
- *Genel bakıştaki sertifika kartı.* "Durum alınamadı … Ayrıntılar için SSL/TLS
  bölümünü açın"; Tekrar dene yoktu, bunun "sertifika yok" demek olmadığı da
  söylenmiyordu.
- *Posta kimlik doğrulaması.* Başarısız okumadan sonra sonu gelmeyen dönen
  simge. Ekranın bilmediği bir kayıt durumu "Eksik" diye çiziliyordu.
- *Loglar.* Otomatik yenileme açıkken reddedilen her yoklama, beş saniyede bir
  hata balonu çıkarıyor; her yoklama satırların yerine sayfa boyu bir dönen
  simge koyuyordu. Başarısız ilk okuma için "Günlük satırı yok".
- *Yedekler.* Başarısız okuma ya da gövdesi boş yanıt için "Henüz yedek yok".
  Veritabanları okunamadığında "Bağlı veritabanı yok" ve "Web sitesi dosyaları
  + 0 veritabanı".
- *Zamanlanmış görevler.* Listeyi taşımayan yanıt "Zamanlanmış görev yok"tu.
- *Bu panellerdeki her değişiklik.* Bağlantı koptuğunda genel bir hata balonu;
  denetim de hemen yeniden açılıyordu.

**Üç durumun ötesinde şimdi ne yapıyorlar.**

- *Yanıtı gelmeyen değişiklik* (`web/src/lib/lostAnswer.ts`,
  `web/src/components/ui.tsx` içinde `ResultUnknown`). Panelin bu ekranlardaki
  değişiklikleri, sunucunun sakladığı bir kimlik taşımaz; ikinci istek ikinci
  değişikliktir. Yanıt gelmediğinde (bağlantı biter, bir geçit Panelin JSON'u
  olmayan bir sayfayla 408, 502, 503 ya da 504 yanıtlar, ya da kabul edilmiş
  yanıt okunamaz) ekran:
  1. hiçbir şeyi ikinci kez göndermez;
  2. değişikliğin etkilediği şeyi yeniden okur, yalnızca okur;
  3. değiştiren ya da kaldıran her denetimi **o okuma yanıtlanana dek kapalı**
     tutar (`holding`);
  4. değişikliğin istendiği yerde, görünür alana kaydırılmış, dikkat renginde
     tek bir bildirim gösterir (başarısız olduğu bilinen bir şey yoktur). Okuma
     yoldayken bunu söyler; okuma yanıtlanınca durumun saat kaçta yeniden
     okunduğunu söyler ve **kişi kapatana** ya da sonraki bir değişiklik
     yanıtlanana **dek durur**. "Tekrar kontrol et" yalnız okur. Okuma da
     başarısız olursa bildirim bunu söyler ve denetimler kapalı kalır.
  Panelin kendi gönderdiği ret, durum kodu ne olursa olsun, sunucunun
  gerekçesidir ve eskisi gibi gösterilir. Bu bir tekrar güvenliği değildir:
  değişikliğin yapılıp yapılmadığına, yeniden okunan duruma bakan kişi karar
  verir. O durum sonucu gösteremiyorsa (uygulama kurulumu), bildirim nereye
  bakılacağını söyler.
- *Durum yeniden okunduktan sonra formun yaptığı* (2026-10-10;
  `web/src/lib/lostAnswer.ts` içinde `Question`). Yanıtı yiten form, yeniden
  okunan duruma tek bir soru sorar ve yalnızca bakar: değişikliği gösteriyor mu?
  - Gösteriyor: değişikliği gönderen form kapatılır ya da boşaltılır; böylece
    aynı kayıt tek tıkla ikinci kez kaydedilemez. Bildirim değişikliğin
    kaydedildiğini söyler; dikkat yüzeyinde değil, onay işaretli sade yüzeyde
    durur, yalnız "Kapat" sunar ve kişi kapatana dek kalır.
  - Göstermiyor: yazılan yerinde kalır (daha yeni yanıtın formu yeniden kurduğu
    yerde gönderilen değerler onun üzerine geri konur), değiştiren denetimler
    geri gelir ve bildirim, durumun değişikliği göstermediğini, bu yüzden
    kaydedildiğinin bilinmediğini ve bağlantı koptuğunda hâlâ çalışan bir
    sunucunun işi sonradan bitirebileceğini söyler. "Tekrar kontrol et" okur ve
    soruyu yeniden sorar; değişikliği gösteren sonraki okuma formu kapatır.
  - Söyleyemiyor (listeye bu kayıt olduğu açık olmayan bir satır eklenmiş ya da
    ayarlar ne gönderilenler ne öncekiler): yukarıdaki dört adımın bildirimi
    gösterilir ve kişi bakar.
  - Durum yeniden okunamadı: yukarıdaki gibi denetimler kapalı kalır.
  Soru soran formlar: eklenen DNS kaydı (listede yeni olan, türü ve sahip adı
  gönderilenle aynı, değeri sunucunun yeniden yazdıkları dışında gönderilen
  değer olan satır: tam sahip adı, tırnaklar, sondaki nokta, büyük-küçük harf);
  eklenen takma ad (önceden olmadığı listede takma ad); genel ayarların
  yönlendirme anahtarı; barındırma tipinin Uygula'sı (tip ve kendi alanları
  gönderildiği gibi: kaydedildi; öncekiyle aynı ayarlar: görünmüyor); PHP
  sürümü; PHP havuzu. Yazılan bir formu olmadığı ya da durum sonucunu
  gösteremediği için soru sormayan değişiklikler: kayıt silme, bölge yayımlama,
  imzalama, başlat, durdur ve yeniden başlat, uygulama kurma, posta kaydı
  yayımlama, DKIM anahtarı, günlük temizleme ve yedek oluşturma, geri yükleme
  ya da silme. Bunlarda kişi, eskisi gibi, yeniden okunan duruma bakar.
- *Alan adının altındaki sertifika satırı* (2026-10-10, `DomainDetail`).
  Başlığın altındaki şerit sertifikayı kendisi okur; genel bakış kartının ve
  SSL/TLS sekmesinin adresinden ve çözücüsüyle, böylece üçü tek isteği paylaşır.
  Kontrol ediliyor, kontrol edilemedi (sözün yanında yalnız okuyan "Tekrar dene"
  ile) ya da sunucunun söylediği olur. Başarısız bir yenilemeden sonra önceki
  yanıt kalır. Bundan önce kartın ya da sekmenin bildirmesini bekliyor,
  başarısız okumadan sonra ve ikisini de takmayan her sekmede sonsuza dek
  "durum kontrol ediliyor" diyordu.
  SSL/TLS sekmesi için bir sonucu, 2026-10-10 tarayıcı çalıştırmasında ölçüldü:
  şerit her sekmede ekrandadır; bu yüzden alan adının sayfası açıkken yanıt hiç
  bırakılmaz ve sekme artık hiçten başlamaz. Sayfanın ilk okuması yoldayken
  açılırsa kontrol satırını gösterir ve o okumayı paylaşır. Sonra açılırsa
  sayfanın zaten tuttuğu yanıtı önceki yanıt olarak gösterir, yeniden okuduğunu
  söyler, denetimlerini kapalı tutar ve bir okuma daha gönderir; bu değişiklikten
  önce yalnız kontrol satırını gösteriyor ve tek okumayı o gönderiyordu.
  Sunucunun söylemediği hiçbir olumsuz gösterilmez ve o okumadan sonra sertifika
  isteği yine çalışır. Birkaç saniyelik bir yanıtın sekme açıldığında yeniden
  okunup okunmayacağına burada karar verilmedi.
- *Yinelenen okuma* (`web/src/lib/remote.ts` içinde `useRefreshEvery`; loglar
  kendi zamanlayıcısını korur). Bir tik yalnız okur; son okuma yoldayken okumaz.
  Başarısız okuma hiçbir şey yükseltmez: önceki yanıt, ne zaman okunduğunu
  söyleyen tek bir bildirimin altında kalır, bir şeyi değiştiren denetimler
  kapalıdır ve sonraki tik yeniden sorar; iyi bir yanıt bildirimi kaldırır.
- *DNS.* "Bölge yok" diyen tek yanıt, sunucunun bu alan adının bölgesi için
  verdiği 404'tür; diğer her ret "kontrol edilemedi"dir. Kayıtlar yalnız
  sunucunun var dediği bölge için okunur. DNSSEC kartı kontrol ederken yerinde
  ve olağan yanıtının kaplayacağı yerle durur; alttaki kayıtlar oynamaz.
- *Barındırma tipi.* Form sunucunun gönderdiğini gösterir; yazılan, üzerine
  yazıldığı yanıtın yanında tutulur ve Uygula'dan sonra form yine kayıtlı
  ayarları gösterir. Canlı uygulama paneli kayıtlı tipi izler.
- *PHP.* Havuz formu sunucunun değerlerini tutar, varsayılan tutmaz; daha yeni
  yanıt formu yeniden kurar.
- *Adres başına tek çözücü.* Bir alan adının veritabanları, Veritabanları ve
  Yedekler sekmeleri için `web/src/lib/domainDatabases.ts` içinde çözülür;
  sertifika kartı SSL/TLS sekmesinin çözücüsünü kullanır.
- *Telefonda satır eylemleri.* Veri tablosu telefondan geniş olabilir ve
  çerçevesinde yana kayar; satırın yapabildiği şey ekran dışında kalan kısım
  olamaz. Satır eylemlerini tutan hücre ve üstündeki başlık hücresi
  `row-actions` sınıfını taşır (`web/src/index.css`): `sm` genişliğinin (640 px)
  altında, diğer sütunlar altından kayarken tablonun son kenarında, opak ve ön
  kenarında ince bir çizgiyle durur. Geniş ekranlar değişmez. DNS kayıtlarına,
  Alan Adları listesine, Veritabanları sayfasına (iki tablo) ve Fail2ban'ın
  banlı adreslerine uygulandı. DNS kayıtlarında değer sütununun ayrıca bir en az
  genişliği vardır: yokken telefon uzun bir değeri satır başına tek karaktere
  sıkıştırıyor, tek satır iki ekran boyu oluyordu. O hücredeki adı olan eylem
  sözlerini tek satırda tutar (2026-10-10; "Yasağı kaldır" 390 px'te ikiye
  bölünüyordu).

**Metinler.** Anahtarlar `web/src/i18n` altındadır (`common.*` kabuk
kataloğunda, kalanı `screens` içinde).

- *Yanıtı gelmeyen değişiklik, durum yeniden okunduktan sonra*
  - `common.resultUnknownRead`
    - EN: "The connection dropped before the answer arrived, so it is not known
      whether the change was made. Nothing was sent a second time. What is shown
      here was read again at {time}: check it before repeating the action."
    - TR: "Yanıt gelmeden bağlantı koptu; bu yüzden değişikliğin yapılıp
      yapılmadığı bilinmiyor. Hiçbir şey ikinci kez gönderilmedi. Burada
      gösterilen, saat {time} itibarıyla yeniden okundu: işlemi yinelemeden
      önce ona bakın."
  - O okuma yoldayken: `common.resultUnknown` (ikinci parti).
- *Aynısı, form sorduğunda ve yeniden okunan durum değişikliği gösterdiğinde*
  (2026-10-10)
  - `common.resultUnknownMade`
    - EN: "The connection dropped before the answer arrived, and nothing was
      sent a second time. What was read again at {time} shows the change, so it
      was saved. Nothing needs to be sent again."
    - TR: "Yanıt gelmeden bağlantı koptu ve hiçbir şey ikinci kez gönderilmedi.
      Saat {time} itibarıyla yeniden okunan durum değişikliği gösteriyor; yani
      kaydedildi. Hiçbir şeyin yeniden gönderilmesi gerekmiyor."
- *Aynısı, değişikliği göstermediğinde* (2026-10-10)
  - `common.resultUnknownNotMade`
    - EN: "The connection dropped before the answer arrived, and nothing was
      sent a second time. What was read again at {time} does not show the
      change, so it is not known to have been saved. What you entered is still
      here. If the server was still working when the connection dropped, the
      change can appear later: check again before sending it a second time."
    - TR: "Yanıt gelmeden bağlantı koptu ve hiçbir şey ikinci kez gönderilmedi.
      Saat {time} itibarıyla yeniden okunan durum değişikliği göstermiyor; bu
      yüzden kaydedildiği bilinmiyor. Girdikleriniz hâlâ burada. Bağlantı
      koptuğunda sunucu hâlâ çalışıyorduysa değişiklik sonradan görünebilir:
      ikinci kez göndermeden önce tekrar kontrol edin."
- *Aynısı, durum da yeniden okunamadığında*
  - `common.resultUnknownUnread`
    - EN: "The connection dropped before the answer arrived, so it is not known
      whether the change was made. Nothing was sent a second time. The current
      state could not be read again either, so controls that change or remove
      something stay off. Check again."
    - TR: "Yanıt gelmeden bağlantı koptu; bu yüzden değişikliğin yapılıp
      yapılmadığı bilinmiyor. Hiçbir şey ikinci kez gönderilmedi. Güncel durum
      da yeniden okunamadı; bu yüzden bir şeyi değiştiren ya da kaldıran
      denetimler kapalı kalıyor. Tekrar kontrol edin."
  - `common.checkAgain`: EN "Check again" · TR "Tekrar kontrol et". Bildirimi
    kapatmak: `common.close`, EN "Close" · TR "Kapat".
- *DNS: bölge okunamadı*
  - `dns.zoneUnknown`
    - EN: "The DNS zone of {name} could not be read from the server, so its
      records are not shown as current. This does not mean the zone is missing.
      Nothing was changed. Try again."
    - TR: "{name} alan adının DNS bölgesi sunucudan okunamadı; bu yüzden
      kayıtları güncel diye gösterilmiyor. Bu, bölgenin olmadığı anlamına
      gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *DNS: kayıtlar*
  - `dns.records.checking`: EN "Reading this domain’s DNS records…" · TR "Bu alan
    adının DNS kayıtları okunuyor…"
  - `dns.records.unknown`
    - EN: "The DNS records of this domain could not be read from the server, so
      the list is not shown. This does not mean there are none. Nothing was
      changed. Try again."
    - TR: "Bu alan adının DNS kayıtları sunucudan okunamadı; bu yüzden liste
      gösterilmiyor. Bu, kayıt olmadığı anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
- *DNS: bölgenin imzalı olup olmadığı*
  - `dnssec.checking`: EN "Checking whether this zone is signed…" · TR "Bu
    bölgenin imzalı olup olmadığı kontrol ediliyor…"
  - `dnssec.unknown`
    - EN: "CelikPanel could not check whether this zone is signed, so signing is
      not offered. This does not mean it is unsigned. Nothing was changed. Try
      again."
    - TR: "CelikPanel bu bölgenin imzalı olup olmadığını kontrol edemedi; bu
      yüzden imzalama sunulmuyor. Bu, imzasız olduğu anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
- *Barındırma tipi*
  - `hosting.checking`: EN "Reading this domain’s hosting settings…" · TR "Bu
    alan adının barındırma ayarları okunuyor…"
  - `hosting.unknown`
    - EN: "The hosting settings of this domain could not be read from the
      server, so they are not shown and cannot be changed here yet. Nothing was
      changed. Try again."
    - TR: "Bu alan adının barındırma ayarları sunucudan okunamadı; bu yüzden
      gösterilmiyor ve şimdilik buradan değiştirilemiyor. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `hosting.nodeChecking`: EN "Checking which Node.js versions are installed…"
    · TR "Kurulu Node.js sürümleri kontrol ediliyor…"
  - `hosting.nodeUnknown`
    - EN: "The installed Node.js versions could not be checked, so only the
      saved version is listed. Nothing was changed. Try again."
    - TR: "Kurulu Node.js sürümleri kontrol edilemedi; bu yüzden yalnız kayıtlı
      sürüm listeleniyor. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *Barındırma tipi: canlı uygulama*
  - `hosting.app.checking`: EN "Reading the application’s state…" · TR
    "Uygulamanın durumu okunuyor…"
  - `hosting.app.logsChecking`: EN "Reading the application’s logs…" · TR
    "Uygulamanın günlükleri okunuyor…"
  - `hosting.app.unknown`
    - EN: "The state and the logs of this application could not be read from
      the server. This does not mean it has stopped. Nothing was changed; start,
      stop and restart are off until the state can be read. CelikPanel keeps
      trying."
    - TR: "Bu uygulamanın durumu ve günlükleri sunucudan okunamadı. Bu,
      uygulamanın durduğu anlamına gelmez. Hiçbir şey değiştirilmedi; başlat,
      durdur ve yeniden başlat, durum okunana dek kapalıdır. CelikPanel denemeyi
      sürdürüyor."
  - `hosting.app.stale` (önceki yanıt hâlâ gösteriliyor)
    - EN: "The application could not be read again just now, so what is shown is
      as it was at {time}. This does not mean it has stopped. Nothing was
      changed; start, stop and restart are off until the state can be read.
      CelikPanel keeps trying."
    - TR: "Uygulama az önce yeniden okunamadı; gösterilen, saat {time}
      itibarıyla olan hâlidir. Bu, uygulamanın durduğu anlamına gelmez. Hiçbir
      şey değiştirilmedi; başlat, durdur ve yeniden başlat, durum okunana dek
      kapalıdır. CelikPanel denemeyi sürdürüyor."
- *PHP*
  - `php.checking`: EN "Reading this domain’s PHP settings…" · TR "Bu alan
    adının PHP ayarları okunuyor…"
  - `php.unknown`
    - EN: "The PHP settings of this domain could not be read from the server, so
      they are not shown and cannot be changed here yet. Nothing was changed.
      Try again."
    - TR: "Bu alan adının PHP ayarları sunucudan okunamadı; bu yüzden
      gösterilmiyor ve şimdilik buradan değiştirilemiyor. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
- *Genel ayarlar*
  - `general.checking`: EN "Reading this domain’s settings…" · TR "Bu alan
    adının ayarları okunuyor…"
  - `general.unknown`
    - EN: "The settings of this domain could not be read from the server, so
      they are not shown and cannot be changed here yet. This does not mean it
      has no aliases. Nothing was changed. Try again."
    - TR: "Bu alan adının ayarları sunucudan okunamadı; bu yüzden gösterilmiyor
      ve şimdilik buradan değiştirilemiyor. Bu, takma adı olmadığı anlamına
      gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *Uygulamalar*
  - `apps.checking`: EN "Reading the applications that can be installed…" · TR
    "Kurulabilecek uygulamalar okunuyor…"
  - `apps.unknown`
    - EN: "The list of applications could not be read from the server, so
      nothing is offered. This does not mean no application is available.
      Nothing was changed. Try again."
    - TR: "Uygulama listesi sunucudan okunamadı; bu yüzden hiçbir şey
      sunulmuyor. Bu, kullanılabilir uygulama olmadığı anlamına gelmez. Hiçbir
      şey değiştirilmedi. Tekrar deneyin."
  - `apps.resultUnknownWhere` (sonucu bilinmeyen bildiriminin altında)
    - EN: "This page cannot show whether the application was installed. Look at
      this domain’s Files and Databases before installing again."
    - TR: "Bu sayfa uygulamanın kurulup kurulmadığını gösteremez. Yeniden
      kurmadan önce bu alan adının Dosyalar ve Veritabanları bölümlerine bakın."
- *Genel bakıştaki sertifika kartı*
  - `domain.overview.ssl.unavailableHint` (yeniden yazıldı; kartta artık Tekrar
    dene de var)
    - EN: "The certificate state could not be read from the server. This does
      not mean there is no certificate. Nothing was changed. Try again."
    - TR: "Sertifika durumu sunucudan okunamadı. Bu, sertifika olmadığı anlamına
      gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `domain.overview.ssl.stale`: EN "This could not be read again just now; it
    is shown as it was at {time}." · TR "Bu, az önce yeniden okunamadı; saat
    {time} itibarıyla olan hâliyle gösteriliyor."
- *Alan adının altındaki sertifika satırı* (2026-10-10)
  - `domain.info.sslUnknown`: EN "Could not be checked" · TR "Kontrol edilemedi",
    yanında `common.retry` ile. Okunurken: `domain.overview.ssl.checking`, EN
    "Checking status" · TR "Durum kontrol ediliyor".
- *Posta kimlik doğrulaması*
  - `mailauth.checking`: EN "Checking this domain’s SPF, DKIM and DMARC records…"
    · TR "Bu alan adının SPF, DKIM ve DMARC kayıtları kontrol ediliyor…"
  - `mailauth.unknown`
    - EN: "The SPF, DKIM and DMARC records of this domain could not be checked,
      so their state is not shown and nothing can be published here yet. This
      does not mean they are missing. Nothing was changed. Try again."
    - TR: "Bu alan adının SPF, DKIM ve DMARC kayıtları kontrol edilemedi; bu
      yüzden durumları gösterilmiyor ve şimdilik buradan hiçbir şey
      yayımlanamıyor. Bu, kayıtların eksik olduğu anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
- *Loglar*
  - `logs.checking`: EN "Reading the log…" · TR "Günlük okunuyor…"
  - `logs.unknown`
    - EN: "This log could not be read from the server, so no lines are shown.
      This does not mean the log is empty. Nothing was changed. Try again."
    - TR: "Bu günlük sunucudan okunamadı; bu yüzden satır gösterilmiyor. Bu,
      günlüğün boş olduğu anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar
      deneyin."
  - Satırlar ekrandayken başarısız olan yoklama: `common.staleNotice` (birinci
    parti).
- *Yedekler*
  - `backup.checking`: EN "Reading this domain’s backups…" · TR "Bu alan adının
    yedekleri okunuyor…"
  - `backup.unknown`
    - EN: "The backups of this domain could not be read from the server, so the
      list is not shown. This does not mean there are none. Nothing was changed.
      Try again."
    - TR: "Bu alan adının yedekleri sunucudan okunamadı; bu yüzden liste
      gösterilmiyor. Bu, yedek olmadığı anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `backup.databasesUnknown`
    - EN: "The databases linked to this domain could not be read, so a database
      or full backup cannot be made here yet. This does not mean there are none.
      Nothing was changed; a files backup is still available. Try again."
    - TR: "Bu alan adına bağlı veritabanları okunamadı; bu yüzden şimdilik
      buradan veritabanı yedeği ya da tam yedek alınamıyor. Bu, veritabanı
      olmadığı anlamına gelmez. Hiçbir şey değiştirilmedi; dosya yedeği yine
      alınabilir. Tekrar deneyin."
  - `backup.databasesNotRead` (seçicide): EN "Databases not read" · TR
    "Veritabanları okunamadı"
- Artık hiçbir şey göstermediği için kaldırıldı: `dns.zoneStatusUnavailable`,
  `dns.recordsLoadFailed`, `php.loadFailed`, `general.loadFailed`,
  `backup.databaseLoadError`, `backup.retry`.

**Geri gelmesi nasıl önleniyor.**

- *Mandal.* Bu partiden önce 40 dosyada 8 / 28 / 10 / 57 / 19; sonra 31 dosyada
  8 / 25 / 6 / 42 / 12; yeni tavanlar olarak sabitlendi (2026-10-10'da, ayar
  yazımı düzeltmelerini de taşıyan ağaçta yeniden üretildi: aynı dosyalar ve
  toplamlar). Listeden çıkanlar:
  `DomainDNSManager`, `HostingTypePanel`, `DomainPHPSettings`,
  `DomainGeneralSettings`, `DomainAppsPanel`, `DomainSSLOverviewCard`,
  `MailAuthPanel`, `DomainBackupManager`, `DomainCronManager`.
  `DomainLogsViewer` tek bir ham okumayla, başka hiçbir şeyle listede kalır:
  `TestDomainLogsViewerExposesHonestTimeFilterControlsAndMetadata`
  (`cmd/panel/domain_logs_frontend_test.go`) o dosyada
  `parseDomainLogsResponse(await res.json())` satırını sabitler; okuması aynı üç
  durumu orada kurar.
- *Bağlanan test* (`web/tests/remote-state-mounted-batch4.test.mjs`, 113 durum):
  dört yolla esirgenen on dört okuma; bilinen olumsuzlar; yanıtı iki yolla
  yitirilen (bağlantı biter; bir geçit yanıtlar) on beş değişiklik: tek istek,
  yalnız okuyan yeniden okuma, o yanıtlanana dek kapalı denetimler ve yerinde
  kalan bildirim; Panelin bilinmeyen sonuç olmayan reddi; başarısız yoklamalar
  (tek bildirim, balon yok, yalnız okuma); okuma yoldayken sormayan yoklama;
  sunucunun değerlerini tutan formlar; sayfada çizilmeden tutulan tek yer;
  `row-actions` kuralı ve onu taşıyan tablolar. 2026-10-10'dan beri dosyada 129
  durum var: on beş değişikliğin her biri için yeniden okumadan sonra bildirimin
  söylediği; soru soran altı form, her biri değişikliği gösteren ve göstermeyen
  bir durumla, sunucunun geç bitirdiği kaydı bulan sonraki kontrol, hiçbir şeye
  karar vermeyen yeni satır, sunucunun bir kaydı yeniden yazması ve yeniden
  okunamayan liste; bir crontab'ın okunamamasının altı yolu (aşağıdaki
  2026-10-10 kaydı); ve adı olan satır eylemi için tek satır. Alan adının
  altındaki şeridin durumu `web/tests/remote-state-mounted.test.mjs`
  içindedir: kontrol ediliyor, okumanın başarısız olduğu her yol için genel
  bakışta ve DNS sekmesinde kontrol edilemedi, sertifika için tek istek, yalnız
  okuyan Tekrar dene ve sunucunun "sertifika yok" yanıtı.
- *Sabitlemeler gevşetilmedi, kodla birlikte taşındı*
  (`web/tests/additional-user-domain-ui-contract.test.mjs`): ekip üyesinin PHP
  sürümleri hâlâ bu alan adının kendi yanıtındaki kiracı-güvenli
  `available_versions`'tır ve yalnız o yanıt bilinirken vardır (önce: her
  yüklemeden önce temizlenen durum); PHP paneli yalnız ortak katman üzerinden
  gönderir ve okur; salt-okunur ya da dışarıda yönetilen bölgeye kayıtlarının
  okuması sunulur, onları değiştiren hiçbir şey sunulmaz ve üç DNS değişikliği
  de bu kontrolle başlar; bir alan adının veritabanlarının çözücüsü
  `lib/domainDatabases.ts` içinde sabitlenir, bileşende ikincisi reddedilir.
  İlk bağlanan testin sahte verisi DNSSEC okumasını `{ enabled: false }` ile
  yanıtlıyordu; işleyicinin yazdığı bu değildir, artık `{ secured, ds }`
  yanıtlar.

**Sunucu gerektirir (burada yapılmadı; Go değişmedi).**

- Bu değişikliklerin hiçbirinin 2026-10-09'da istek kimliği yoktu.
  2026-10-10'dan beri elle alınan yedek ve geri yükleme bir kimlik taşır
  (D-029; aşağıdaki o tarihli kayıt). Ötekilerde, sunucu bir kimlik saklayana
  dek, yiten yanıt sonucu yukarıdaki gibi kişiye bırakır:
  `POST /api/v1/domains/{id}/dns/records`,
  `DELETE /api/v1/domains/{id}/dns/records?id=`,
  `POST /api/v1/domains/{id}/dns/zone`, `POST /api/v1/domains/{id}/dnssec` (DNS
  sekmesi); `PUT /api/v1/domains/{id}/hosting`,
  `POST /api/v1/domains/{id}/app/{start|stop|restart}` (Barındırma tipi);
  `POST /api/v1/domains/{id}/php`, `POST /api/v1/domains/{id}/php/pool` (PHP);
  `POST /api/v1/domains/{id}/general`, `POST /api/v1/domains/{id}/aliases`,
  `DELETE /api/v1/domains/{id}/aliases/{alias}` (Genel);
  `POST /api/v1/domains/{id}/apps/install` (Uygulamalar; uygulamanın kurulu olup
  olmadığını gösteren bir okuması da yoktur);
  `POST /api/v1/domains/{id}/mail/auth/apply`,
  `POST /api/v1/domains/{id}/mail/auth/dkim` (Posta kimlik doğrulaması);
  `DELETE /api/v1/domains/{id}/logs/{type}` (Loglar);
  `POST /api/v1/domains/{id}/backups`,
  `POST /api/v1/domains/{id}/backups/restore`,
  `DELETE /api/v1/domains/{id}/backups?name=` (Yedekler). İkinci partiden, hâlâ
  yalnız balon ve yeniden okumayla: `POST`/`PUT`/`DELETE /api/v1/users…`,
  `POST /api/v1/users/{id}/impersonate`, `/api/v1/plans…` (Hesaplar) ve bir alan
  adının Dosyalar değişiklikleri. Henüz taşınmadı ve burada bakılmadı: eklentiler,
  VPN eşleri ve ekip üyeleri (VPN cihazı ekleme 2026-10-10'dan beri bir kimlik
  taşır).
- Tarayıcı bir değişikliği kendiliğinden yeniden gönderebilir. Tarayıcı
  çalıştırmasında, sahte sunucu daha önce bir istek taşımış bağlantıyı yalnızca
  sıfırladığında Chrome `POST`'u sayfa istemeden yeniden gönderdi: tek tık, üç
  varış. Sayfadaki hiçbir şey bunu önleyemez; ikinci varışı zararsız kılan
  yalnız sunucudaki istek kimliğidir.
- Hiç yanıtlanmayan ve hiç başarısız olmayan değişiklik (bağlantı açık kalır)
  denetimini meşgul bırakır; sayfanın bunun için bir süre sınırı yoktur.

**Yapılmadı.**

- 31 dosya hâlâ eski yolla okuyor. Bu partinin kapsamında olup taşınmayanlar:
  `ServiceList` (1 / 1 / 0 / 6 / 1), `ServiceShell` (0 / 2 / 2 / 2 / 2),
  `Layout` (1 / 2 / 0 / 1 / 0), `Dashboard` (1 / 3 / 0 / 4 / 0), `AddonsPage`
  (0 / 0 / 0 / 2 / 3), `StoreCatalogAdmin` (0 / 0 / 0 / 1 / 2), `AuditLogPage`
  (0 / 1 / 0 / 1 / 1), `VPNPage` (0 / 0 / 0 / 0 / 1), `TeamMembersPage`
  (0 / 0 / 0 / 0 / 1), `SystemSQLiteManager` (0 / 2 / 0 / 1 / 1),
  `SecurityAuditCard` (0 / 0 / 0 / 1 / 0), `AddDatabaseModalV2`
  (0 / 0 / 0 / 1 / 0), `DatabaseAccountStrip` (0 / 1 / 0 / 1 / 0). Hiçbiri bu
  partide açılmadı. İkisinin okuyucuları mevcut sözleşme testlerince kaynak
  metni olarak tutulur; taşıma bunları kodla birlikte taşımak zorundadır:
  `Layout`, `layout-server-identity-contract` ile (dosyada tam bir
  `fetch('/api/v1/panel/version'`, sürüm damgasında hiç); `ServiceShell`,
  `component-inventory-contract`, `service-unobserved-state-contract` ve
  `service-shell-install-confirmation-contract` ile.
- İkinci partinin hesap, plan ve dosya değişiklikleri kopan bağlantıya hâlâ
  kendiliğinden kaybolan bir balonla yanıt verir; yerinde kalan bildirime
  taşınmadılar.
- Zamanlanmış görevler liste ve sürüm için kendi durumunu korur; yalnız boş
  listenin kanıtı ve 2026-10-10'dan beri bir crontab'ın neden okunamadığı
  (aşağıdaki o tarihli kayıt) eklendi. Yazmalarına dokunulmadı.
- Geniş ekranda imzalı bölgenin DNS kartı, kontrol ederken kendisine ayrılan
  yerden uzundur (ayrılan yer imzasız kartınkidir); imzalı bölgede kayıtlar bir
  kez yer değiştirir.
- Telefonda satırın üzerine gelme tonu sabit eylem hücresinin altına uzanmaz.
- Kontrol edilemedi bildirimi okumanın neden başarısız olduğunu hâlâ söylemez;
  sunucunun bir nedeni doğruladığı yerler dışında: zamanlanmış görevler ve posta
  kuyruğu (aşağıdaki 2026-10-10 kaydı).
- Yeniden okunan duruma soru sormayan değişiklikler (yukarıda sayıldı) sonucu
  hâlâ kişiye bırakır. O tarihte bu panellerdeki hiçbir değişikliğin istek
  kimliği yoktu; yedek ve geri yüklemenin 2026-10-10'dan beri vardır.
- Gerçek sunucuda doğrulanmadı; sahte sunucuya karşı tek bir Chrome.

**Bu partinin tarayıcı incelemesi (2026-10-09).** Kurulu, gerçek bir Chrome'da,
yerel sahte sunucuya karşı (`web/tools/browser-inspect`; `domaindns`,
`domainhosting`, `domainphp`, `domaingeneral`, `domainapps`, `domainmailauth`,
`domainlogs`, `domainbackups`, `sslcard`, `rowactions` senaryoları; önceki
partilerin bütün senaryoları aynı derlemede yeniden çalıştırıldı): masaüstü
1440×900 ve telefon 390×844, Türkçe ve İngilizce, açık ve koyu. Sekiz
yapılandırmanın her birinde 357 durum, 81'i bu partinin; hiçbir senaryo hata
bildirmedi. Bu partinin bir senaryosu, kaydetmesi gereken durumda kontrol
satırı, bildirim ya da sonucu bilinmeyen bildirimi yoksa, ölçmesi gereken yer
bulunamazsa ya da sayması gereken yoklama çalışmadıysa başarısız olur.

- *Sekiz yapılandırmanın hepsinde ölçüldü.* Bu panellerin hiçbir kontrol ya da
  kontrol edilemedi durumunda ekranda olumsuz cümle yoktu; başarısız hiçbir
  okuma balon çıkarmadı. Yanıtı yitirilen altı değişikliğin her biri (eklenen
  DNS kaydı, bir geçidin yanıtladığı barındırma uygulaması, kaldırılan takma
  ad, kurulan uygulama, yayımlanan posta kaydı, oluşturulan yedek) sayfadan bir
  kez gönderildi ve sahte sunucuya bir kez vardı; bildirimi belirdiğinde
  pencerenin içindeydi, değiştiren denetimler durum yeniden okunana dek
  kapalıydı, "Tekrar kontrol et" yalnız okuma gönderdi ve bildirim yalnız
  "Kapat" ile gitti. Yiten yanıtlardan sonra yeniden okunan durum, sahte
  sunucunun yaptığını gösterdi: yeni kayıt bir kez, takma ad yok, sahte
  sunucunun almadığı yedek için de aynı iki satır. Uygulamanın yoklamaları on
  iki saniye başarısız olurken (dört istek) ve günlüğün otomatik yenilemesi
  reddedilirken (iki istek) tek bildirim vardı, balon yoktu, önceki durum ve
  satırlar kaldı, başlat, durdur, yeniden başlat ve temizle kapalıydı, her
  istek bir okumaydı. İmza durumu geldiğinde kayıt tablosu oynamadı (0 px).
  Sertifika kartının yüksekliği kontrol ile "sertifika yok" arasında değişmedi
  (0 px); kontrol edilemedi cümlesi ve Tekrar dene ile geniş ekranda aynı
  yükseklikte, telefonda 38 px (İngilizce) ya da 80 px (Türkçe) daha uzundur.
  Her satır eylemi, tablo başına kaydırılmışken ekran genişliğinin içinde ve en
  üstteydi: DNS kayıtlarının altısı, bir Alan Adları satırının üçü,
  Veritabanları sayfasının ikisi ve Fail2ban'ın iki "Yasağı kaldır"ı (390 px'te
  yana kayan tablolarda); takma ad ve yedek satırlarının eylemleri de (bunlar
  yana kaymaz). Hiçbir sayfa yana kaymadı.
- *Bakarak ya da ölçerek bulundu ve düzeltildi.*
  - Telefonda uzun değerli bir DNS satırı 1.982 px yüksekliğindeydi: değer
    sütunu satır başına tek karaktere sıkışmıştı. Artık en az genişliği var.
  - Telefonda DNSSEC kartı, sabit bir yükseklik ayrılmışken yanıtı gelince 86 px
    büyüyordu; artık olağan yanıtının yerini tutuyor (0 px).
  - Telefonda sertifika kartı kontrol ile "sertifika yok" arasında 19 px
    büyüyordu; ikinci satırı orada iki satırlık yer tutuyor.
  - Canlı uygulama paneli ekranın altında fotoğraflanıyordu; alan adı
    sekmelerinin ilk ekranı doldurduğu telefonda çoğu durum da öyle. Senaryolar
    artık durumun konusunu önce pencereye getiriyor.
  - Senaryolar Türkçe durdurma düğmesini ("Durdur") olumsuz "Durdu" sayıyordu;
    olumsuzlar tam sözcük olarak eşleştiriliyor.
  - Yalnızca sıfırlanan bağlantıda sahte sunucu tek tıkı üç kez aldı
    (yukarıda); bağlantıyı artık yanıt olmayan baytlarla bitiriyor.
- *2026-10-09'da görüldü, 2026-10-10'da düzeltildi.* Yiten yanıttan sonra
  değişikliği gönderen form yazılanla birlikte açık kalıyordu; liste okunduktan
  sonra aynı kayıt yeniden kaydedilebiliyordu: form artık yeniden okunan duruma
  soruyor (yukarıda). Telefonda "Yasağı kaldır" sabit hücresinde iki satıra
  bölünüyordu: artık tek satır, 107×34 px. Bunun bir bedeli var; iki tarihin
  ekran görüntüleri karşılaştırılarak görüldü, senaryo yakalamadı: Türkçede
  sabit hücre öncekinden yaklaşık 41 px daha geniş ve 390 px'te tam uzunluktaki
  bir IPv6 adresinin sonu (yaklaşık son beş karakteri) artık o hücrenin altında
  kalıyor; oysa önce adresin tamamı sığıyordu. Kesildiğini gösteren bir işaret
  yok; yanındaki hapishane sütunu gibi, tablo yana kaydırılarak görülür.
  İngilizce değişmedi ("Unban" hiç bölünmüyordu). Adresin iki satıra mı
  bölüneceğine, yoksa eylemin telefonda mı kısalacağına burada karar verilmedi.
  Alan adının altındaki şerit,
  sertifika okuması başarılı olmadığı sürece, başarısız olduktan sonra da "SSL:
  durum kontrol ediliyor" diyordu: artık üç durum.
- *Görüldü ve değiştirilmedi.* Posta kimlik doğrulaması yiten yanıttan sonra
  yeniden okunurken önceki "Eksik" bildirimin altında ekranda kalır. Devre dışı
  kart koyu temada soluktur. Node.js sürümü ile port notu arasında, kontrol
  satırı için tutulan bir boş satır vardır. Telefonda alan adının altındaki
  şerit üç satıra bölünür ve satır sonunda bir ayraç bırakır. Telefonda posta
  kuyruğunun tablosu bir adresi sözcüğün içinde böler (ikinci parti). Üç not
  (`DomainDNSManager` ekip üyesi için, `DomainDatabaseManager`, `DomainDetail`)
  temanın tanımlamadığı bir `info` rengini kullanır; bu yüzden yüzeysiz çizilir.
- *2026-10-10'da yeniden çalıştırıldı;* ayar yazımı düzeltmelerini de taşıyan
  ağaçta, `lostforms` ve `sslfact` senaryoları eklenerek ve `cron`, `mailqueue`,
  `dbconfig`, `domaindns`, `domainhosting` ve `rowactions` genişletilerek: sekiz
  yapılandırmanın her birinde 396 durum, 39'u yeni (17'si `lostforms`, 8'i
  `sslfact`, 7'si `mailqueue`, 4'ü `cron`, 2'si `dbconfig`, 1'i `domainssl`);
  önceki 357 durumdan eksik yok. Tam çalıştırma, sekizinde de aynı olan tek bir
  hata bildirdi: `domainssl`, sertifika isteğinden sonra beklemeyi bıraktı.
  Neden sahte sunucu değil, bu değişiklikti: şerit sertifikayı okuduğu için
  SSL/TLS sekmesi sayfanın zaten tuttuğu bir yanıtın üzerine açılır (yukarıda)
  ve senaryo "Sertifika al" düğmesine sekmenin denetimleri kapalıyken bastı;
  hiçbir şey gönderilmedi ve durumlarından üçü artık doğru olmayan adlarla
  kaydedildi. Senaryo düzeltildi (artık sekmeyi iki yolla da açar, yalnız
  etkin düğmeye basar ve istek tam bir kez varmazsa başarısız olur) ve
  sekizinde de yeniden çalıştırıldı: hata yok; önceki altı durumu önceki
  olgularını taşıyor. `mailqueue`, bilinmeyen yeniden yükleme sonucunun
  düzeltilmesinden sonra (aşağıdaki 2026-10-10 kaydı) sekizinde de yeniden
  çalıştırıldı: hata yok. İki derlemenin içerik özetleri yok sayılarak parça
  parça karşılaştırılması, tam çalıştırmanın derlemesi ile son derleme arasında
  değişen tek kodun Postfix sayfası olduğunu gösterdi. Önceki 357 durumdan
  yedisi 2026-10-09'dakinden başka olgular taşıyor: bir adreste yazan yerel
  port; posta kuyruğunun cümlesi ve yeniden yükleme satırının üstündeki etiket
  (ikisi de ayar yazımı düzeltmelerinden); ve burada bilerek değiştirilen dört
  durum (formu kapanmış kaydedilen DNS kaydı, iki kez; kaydedildiği gösterilen
  Uygula; kartınkinin yanında şeridin Tekrar dene'si). Sekizinde de ölçüldü: yiten yanıttan sonra bildirim, yeniden okumanın
  gerektirdiği durumdaydı (form kapalı ve kayıt bir kez listelenmişken `made`,
  yazılan değer hâlâ formda ve kaydetme denetimi geri gelmişken `not-made`, soru
  sormayan değişiklikler için `read`); yiten her değişiklik sayfadan bir kez
  gönderildi ve bir kez vardı; "Tekrar kontrol et" yalnız okuma gönderdi ve
  sahte sunucunun sonradan eklediği kaydı buldu; kaydedildiği gösterilen
  değişiklik yalnız "Kapat" sundu ve dikkat yüzeyinde değildi. Şerit önce
  kontrol ettiğini, sonra sunucunun söylediğini söyledi; başarısız okumadan
  sonra genel bakışta ve DNS sekmesinde, Tekrar dene ekran genişliğinin içinde
  olmak üzere "kontrol edilemedi" dedi ve Tekrar dene yalnız okuma gönderdi.
  Hiçbir satır eyleminin etiketi birden fazla satırda değildi. Yeni bir senaryo,
  bildirim adı verilenden başka bir durumdaysa, okuması gereken alan
  bulunamazsa ya da hiçbir şey ölçülmediyse başarısız olur.
- *Kapsanmadı.* Gerçek sunucu; Safari, Firefox, ekran okuyucu, dokunmatik cihaz;
  taklit görünümler; yönetici dışındaki roller (ekip üyesinin bu panelleri
  görüşü yalnız bağlanan testle ve sözleşme testleriyle kapsanır). İmzalı
  bölge, dışarıda yönetilen bölge, zamanlanmış görevlerin `jobs` taşımayan
  listesi, geri yükleme ve DKIM anahtarı tarayıcı çalıştırmasında yoktu;
  bağlanan testle kapsanırlar.

### Veritabanı ve posta yapılandırma ekranları: dosya düzenleyici olmadan önce okunur, kayıt hizmetin onunla ne yaptığını söyler (2026-10-09)

Bileşen testleri, bir geliştirme konuğunda gerçekten çalıştırılan iki doğrulama
programı ve yerel bir sahte sunucuya karşı tarayıcı incelemesi (bu kaydın
sonunda) bulunan kaynak durumu; kurulu sunucu yok. Aynı tarihli dayanıklılık
sözleşmesi kaydına bakın. Yukarıdaki kaydın kuralını ("bilinmeden olumsuz durum
yok") PostgreSQL ve MariaDB sayfalarına, bir alan adının posta sekmelerine ve
Postfix sayfasına uygular ve bir yapılandırma kaydının söylemesi gerekeni ekler:
her kaydın sonucu şunlardan biridir: kaydedildi (çalışan hizmete ne olduğuyla
birlikte), herhangi bir değişiklikten önce reddedildi, bir değişiklikten sonra
başarısız oldu ve önceki dosya geri kondu, ya da bilinmiyor.

**Aşağıdaki her durumda kim işlem yapar.** Ekrandaki kişi; bir metin "sunucuda"
diyorsa sunucu sahibi, metindeki komutla. Hiçbir şey kendiliğinden yeniden
denenmez. Tekrar dene, "Dosyayı yeniden yükle" ve "Geçerli adresi yeniden yükle"
yalnız okur.

**Metinler.** Anahtarlar `web/src/i18n/screens/server` (veritabanı, kuyruk) ve
`web/src/i18n/screens` (posta) içindedir; `{file}` dosyanın kendi adıdır
(`postgresql.conf`), `{service}` hizmetin adıdır (`PostgreSQL`, `MariaDB`).

- *Bir yapılandırma dosyası: okunuyor, okunamadı (bilinmeyen sonuç; düzenleyici yok, Kaydet yok).*
  - `dbconf.files.checking` (bileşenin hangi dosyaları olduğu):
    - EN: "Reading which configuration files {service} has on this server…"
    - TR: "{service} hizmetinin bu sunucudaki yapılandırma dosyaları okunuyor…"
  - `dbconf.files.unknown` (aynı okuma başarısız):
    - EN: "The configuration files of {service} could not be read from the
      server, so none is shown. This does not mean a file is missing. Nothing
      was changed. Try again."
    - TR: "{service} hizmetinin yapılandırma dosyaları sunucudan okunamadı; bu
      yüzden hiçbiri gösterilmiyor. Bu, bir dosyanın eksik olduğu anlamına
      gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `dbconf.checking` (dosyanın kendisi):
    - EN: "Reading {file} from the server…"
    - TR: "{file} sunucudan okunuyor…"
  - `dbconf.unknown` (dosya okunamadı):
    - EN: "{file} could not be read from the server, so its settings are not
      shown and nothing can be saved here. This does not mean the file is empty
      or missing. Nothing was changed. Try again."
    - TR: "{file} sunucudan okunamadı; bu yüzden ayarları gösterilmiyor ve
      buradan kayıt yapılamıyor. Bu, dosyanın boş ya da eksik olduğu anlamına
      gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
- *Bir yapılandırma dosyası: biliniyor. Düzenleyicinin kendisi hakkında söyledikleri.*
  - `dbconf.note`:
    - EN: "Only the lines you change are rewritten. Comments, includes and
      everything this screen does not show stay in the file exactly as they
      are."
    - TR: "Yalnız değiştirdiğiniz satırlar yeniden yazılır. Yorumlar, include
      satırları ve bu ekranın göstermediği her şey dosyada olduğu gibi kalır."
  - `dbconf.noSettings`:
    - EN: "CelikPanel found no setting it can show in {file}. The whole file can
      be read and edited under “Advanced: raw files”."
    - TR: "CelikPanel, {file} içinde gösterebileceği bir ayar bulamadı. Dosyanın
      tamamı “Gelişmiş: ham dosyalar” altında okunabilir ve düzenlenebilir."
  - `dbconf.hba.none`:
    - EN: "This file holds no access rule. PostgreSQL then refuses every
      connection."
    - TR: "Bu dosyada hiç erişim kuralı yok. PostgreSQL bu durumda her
      bağlantıyı reddeder."
  - `dbconf.hba.order`:
    - EN: "PostgreSQL uses the first rule that matches a connection, so the
      order matters. New rules are added at the end; to place a rule elsewhere,
      edit the file under “Advanced: raw files”."
    - TR: "PostgreSQL bir bağlantıyla eşleşen ilk kuralı kullanır; bu yüzden
      sıra önemlidir. Yeni kurallar sona eklenir; bir kuralı başka bir yere
      koymak için dosyayı “Gelişmiş: ham dosyalar” altında düzenleyin."
  - `dbconf.hba.asWritten`:
    - EN: "Shown as written in the file. This screen does not change or remove
      it; edit it under “Advanced: raw files”."
    - TR: "Dosyada yazıldığı gibi gösteriliyor. Bu ekran onu değiştirmez ya da
      kaldırmaz; “Gelişmiş: ham dosyalar” altında düzenleyin."
  - `dbconf.hba.incomplete`:
    - EN: "Fill in every field of the changed or new rule before saving."
    - TR: "Kaydetmeden önce değişen ya da yeni kuralın her alanını doldurun."
- *Dosya okunduktan sonra değiştiği için reddedilen kayıt (doğrulanmış ret, `409 SETTINGS_CHANGED` ya da `SETTINGS_VERSION_REQUIRED`; yazılan durur, Kaydet kapalıdır, tek eylem yeniden yükler).*
  - `dbconf.stale`:
    - EN: "{file} changed on the server after this page read it, so nothing was
      saved. What you changed is still shown below. Reload the file, then make
      your change again."
    - TR: "{file}, bu sayfa onu okuduktan sonra sunucuda değişti; bu yüzden
      hiçbir şey kaydedilmedi. Değiştirdikleriniz aşağıda duruyor. Dosyayı
      yeniden yükleyin, sonra değişikliğinizi tekrar yapın."
  - `dbconf.reload` (eylem):
    - EN: "Reload the file"
    - TR: "Dosyayı yeniden yükle"
- *Herhangi bir şey yazılmadan reddedilen kayıt (`422 CONFIG_INVALID`; doğrulanmış ret, ekrandaki kişi düzeltir ve yeniden kaydeder). Hizmetin söylediği satır, adlandırdığı alanın ya da kuralın yanında, "{service} yanıtı:" ya da "Kabul edilmedi:" sözünden sonra gösterilir.*
  - `dbconf.refused.daemon` (gerekçe `daemon`):
    - EN: "Nothing is changed: {service} read the new file and does not accept
      it. Correct what it names and save again."
    - TR: "Hiçbir şey değişmedi: {service} yeni dosyayı okudu ve kabul etmiyor.
      Adını verdiği yeri düzeltip yeniden kaydedin."
  - `dbconf.refused.syntax` (gerekçe `syntax`):
    - EN: "Nothing was saved: a rule you changed or added is not one {service}
      accepts. Correct the rule marked below and save again."
    - TR: "Hiçbir şey kaydedilmedi: değiştirdiğiniz ya da eklediğiniz bir kural
      {service} tarafından kabul edilen bir kural değil. Aşağıda işaretlenen
      kuralı düzeltip yeniden kaydedin."
  - `dbconf.refused.lockout` (gerekçe `lockout`):
    - EN: "Nothing was saved: this change would take away the local
      administrator access to PostgreSQL, the rule that lets the server’s own
      postgres account connect over the local socket. CelikPanel and your own
      console both use it. Keep a “local all postgres peer” rule above any rule
      that would refuse it, then save again."
    - TR: "Hiçbir şey kaydedilmedi: bu değişiklik PostgreSQL’e yerel yönetici
      erişimini, yani sunucunun kendi postgres hesabının yerel soket üzerinden
      bağlanmasını sağlayan kuralı kaldırırdı. Onu hem CelikPanel hem de sizin
      konsolunuz kullanır. Onu reddedecek her kuralın üstünde bir “local all
      postgres peer” kuralı bırakın, sonra yeniden kaydedin."
  - `dbconf.refused.empty` (gerekçe `empty`):
    - EN: "Nothing was saved: the new content is empty, and CelikPanel does not
      replace a configuration file with nothing. Reload the file, then make the
      change again."
    - TR: "Hiçbir şey kaydedilmedi: yeni içerik boş ve CelikPanel bir
      yapılandırma dosyasını boş içerikle değiştirmez. Dosyayı yeniden yükleyin,
      sonra değişikliği tekrar yapın."
  - `dbconf.refused.shape` (gerekçe `shape`):
    - EN: "Nothing was saved: the new content is not a configuration file
      CelikPanel writes (it is larger than 1 MB or holds a NUL byte)."
    - TR: "Hiçbir şey kaydedilmedi: yeni içerik CelikPanel’in yazdığı bir
      yapılandırma dosyası değil (1 MB’tan büyük ya da NUL baytı içeriyor)."
  - `dbconf.refused.no_validator` (gerekçe `no_validator`; sunucuda eksik bir önkoşul):
    - EN: "Nothing was saved: the program that checks this file before it
      replaces the current one ({name}) could not be run on this server, and
      CelikPanel does not install a database configuration it could not check.
      The file can still be edited on the server itself."
    - TR: "Hiçbir şey kaydedilmedi: bu dosyayı geçerli dosyanın yerine konmadan
      önce denetleyen program ({name}) bu sunucuda çalıştırılamadı ve CelikPanel
      denetleyemediği bir veritabanı yapılandırmasını kurmaz. Dosya sunucunun
      kendisinde yine düzenlenebilir."
  - `dbconf.refused.other` (bu ekranın sözü olmayan bir gerekçe):
    - EN: "Nothing is changed: the new file was refused. Correct it and save
      again."
    - TR: "Hiçbir şey değişmedi: yeni dosya reddedildi. Düzeltip yeniden
      kaydedin."
  - `dbconf.says`:
    - EN: "{service} says:"
    - TR: "{service} yanıtı:"
  - `dbconf.notAccepted`:
    - EN: "Not accepted:"
    - TR: "Kabul edilmedi:"
  - `dbconf.atLine`:
    - EN: "Line {line}:"
    - TR: "{line}. satır:"
- *Dosya kurulduktan sonra yeniden yükleme başarısız oldu (`502 CONFIG_RELOAD_FAILED`; doğrulanmış hata, hizmetin satırıyla birlikte hata yüzeyinde çizilir).*
  - `dbconf.reloadFailed.restored` (gerekçe `restored`: şu an hiçbir şey değişmiş değil):
    - EN: "The change was not kept: {service} could not reload with the new
      file, so CelikPanel put the previous file back and {service} is running
      with it. Correct the setting and save again."
    - TR: "Değişiklik tutulmadı: {service} yeni dosyayla yeniden yüklenemedi; bu
      yüzden CelikPanel önceki dosyayı geri koydu ve {service} onunla çalışıyor.
      Ayarı düzeltip yeniden kaydedin."
  - `dbconf.reloadFailed.notRestored` (gerekçe `not_restored`: sunucu sahibi, sunucuda işlem yapar):
    - EN: "{service} could not reload with the new file, and CelikPanel could
      not put the previous file back with certainty. What the server holds now
      is shown below. Check the file on the server, reload {service} there, then
      reload this page. The other version is kept on the server as:"
    - TR: "{service} yeni dosyayla yeniden yüklenemedi ve CelikPanel önceki
      dosyayı kesin olarak geri koyamadı. Sunucunun şu an tuttuğu dosya aşağıda
      gösteriliyor. Dosyayı sunucuda denetleyin, {service} hizmetini orada
      yeniden yükleyin, sonra bu sayfayı yenileyin. Diğer sürüm sunucuda şu adla
      duruyor:"
- *Bir kaydın yanıtı hiç gelmedi (bilinmeyen sonuç; her şeyden önce dosya yeniden okunur).*
  - `dbconf.saveUnknown`:
    - EN: "The answer to this save did not arrive, so CelikPanel does not know
      whether the file was changed. Reload the file to see what the server holds
      before saving again."
    - TR: "Bu kaydın yanıtı gelmedi; bu yüzden CelikPanel dosyanın değişip
      değişmediğini bilmiyor. Yeniden kaydetmeden önce sunucunun ne tuttuğunu
      görmek için dosyayı yeniden yükleyin."
- *Kaydedildi. Çalışan hizmete ne olduğu söylenir, asla varsayılmaz.*
  - `dbconf.saved.reloaded` (PostgreSQL):
    - EN: "Saved. {service} read the file again."
    - TR: "Kaydedildi. {service} dosyayı yeniden okudu."
  - `dbconf.saved.waitsForRestart` (PostgreSQL: bekleyen ayarlar):
    - EN: "These settings take effect only after {service} restarts: {names}.
      Restart it from the top of this page when it suits you."
    - TR: "Şu ayarlar ancak {service} yeniden başlatıldıktan sonra geçerli olur:
      {names}. Size uygun olduğunda bu sayfanın üstünden yeniden başlatın."
  - `dbconf.saved.notChecked` (sunucuya sorulamadı):
    - EN: "CelikPanel could not ask {service} whether it accepts every line of
      the file. The reload itself reported no error."
    - TR: "CelikPanel, {service} hizmetine dosyanın her satırını kabul edip
      etmediğini soramadı. Yeniden yüklemenin kendisi hata bildirmedi."
  - `dbconf.saved.restartRequired` (MariaDB):
    - EN: "Saved. {service} checked the file and accepts it. {service} reads
      this file only when it starts, so the change takes effect after its next
      restart. Restart it from the top of this page when it suits you."
    - TR: "Kaydedildi. {service} dosyayı denetledi ve kabul ediyor. {service} bu
      dosyayı yalnız başlarken okur; bu yüzden değişiklik bir sonraki yeniden
      başlatmadan sonra geçerli olur. Size uygun olduğunda bu sayfanın üstünden
      yeniden başlatın."
  - `dbconf.saved.notRunning` (hizmet durmuş):
    - EN: "Saved. {service} is not running, so it will read the file when it
      starts."
    - TR: "Kaydedildi. {service} çalışmıyor; dosyayı başladığında okuyacak."
  - `dbconf.saved.unchanged`:
    - EN: "Nothing to save: the file on the server already holds exactly this."
    - TR: "Kaydedilecek bir şey yok: sunucudaki dosya zaten tam olarak bunu
      tutuyor."
  - `dbconf.saved.backup`:
    - EN: "The previous file is kept on the server as"
    - TR: "Önceki dosya sunucuda şu adla duruyor:"
- *Bir alan adının postası: okunuyor, okunamadı.*
  - `mail.accounts.checking`:
    - EN: "Reading the email accounts of this domain…"
    - TR: "Bu alan adının e-posta hesapları okunuyor…"
  - `mail.accounts.unknown`:
    - EN: "The email accounts of this domain could not be read from the server,
      so the list is not shown. This does not mean there are none. Nothing was
      changed. Try again."
    - TR: "Bu alan adının e-posta hesapları sunucudan okunamadı; bu yüzden liste
      gösterilmiyor. Bu, e-posta hesabı olmadığı anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `mail.forwarders.checking`:
    - EN: "Reading the forwarders of this domain…"
    - TR: "Bu alan adının yönlendiricileri okunuyor…"
  - `mail.forwarders.unknown`:
    - EN: "The forwarders of this domain could not be read from the server, so
      the list is not shown. This does not mean there are none. Nothing was
      changed. Try again."
    - TR: "Bu alan adının yönlendiricileri sunucudan okunamadı; bu yüzden liste
      gösterilmiyor. Bu, yönlendirici olmadığı anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `mail.quota.unknown`:
    - EN: "How much each email account uses could not be read from the server,
      so the usage column says so. The accounts themselves are listed. Try
      again."
    - TR: "Her e-posta hesabının ne kadar yer kullandığı sunucudan okunamadı;
      kullanım sütunu bunu belirtiyor. E-posta hesaplarının kendisi
      listeleniyor. Tekrar deneyin."
  - `mail.setup.checking`:
    - EN: "Reading the connection settings…"
    - TR: "Bağlantı ayarları okunuyor…"
  - `mail.setup.unknown`:
    - EN: "The connection settings of this domain could not be read from the
      server, so they are not shown. Nothing was changed. Try again."
    - TR: "Bu alan adının bağlantı ayarları sunucudan okunamadı; bu yüzden
      gösterilmiyor. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `mail.webmail.unknown`:
    - EN: "CelikPanel could not check whether webmail is available on this
      server. This does not mean it is not. Nothing was changed. Try again."
    - TR: "CelikPanel bu sunucuda web postanın kullanılabilir olup olmadığını
      kontrol edemedi. Bu, kullanılamadığı anlamına gelmez. Hiçbir şey
      değiştirilmedi. Tekrar deneyin."
  - `mail.healthChecking`:
    - EN: "Checking deliverability…"
    - TR: "Teslim edilebilirlik kontrol ediliyor…"
  - `mail.healthUnknown`:
    - EN: "The deliverability checks of this domain could not be read from the
      server, so no result is shown. This does not mean a check failed. Nothing
      was changed. Try again."
    - TR: "Bu alan adının teslim edilebilirlik denetimleri sunucudan okunamadı;
      bu yüzden sonuç gösterilmiyor. Bu, bir denetimin başarısız olduğu anlamına
      gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `mail.rbl.unknown`:
    - EN: "The blocklist check did not complete, so no result is shown. This
      does not mean the address is listed, and it does not mean it is clean. Try
      again."
    - TR: "Kara liste kontrolü tamamlanmadı; bu yüzden sonuç gösterilmiyor. Bu,
      adresin listede olduğu anlamına da temiz olduğu anlamına da gelmez. Tekrar
      deneyin."
- *Catch-all adresi: değiştirilebilmeden önce gösterilir.*
  - `mail.catchAll.checking`:
    - EN: "Reading the catch-all address of this domain…"
    - TR: "Bu alan adının catch-all adresi okunuyor…"
  - `mail.catchAll.unknown`:
    - EN: "The catch-all address of this domain could not be read from the
      server, so it is not shown and cannot be changed here. This does not mean
      none is set. Nothing was changed. Try again."
    - TR: "Bu alan adının catch-all adresi sunucudan okunamadı; bu yüzden
      gösterilmiyor ve buradan değiştirilemiyor. Bu, bir adres ayarlı olmadığı
      anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin."
  - `mail.catchAll.none` (biliniyor: ayarlı değil):
    - EN: "No catch-all address is set for this domain."
    - TR: "Bu alan adı için catch-all adresi ayarlı değil."
  - `mail.catchAll.stale` (`409 SETTINGS_CHANGED`):
    - EN: "The catch-all address changed on the server after this page read it,
      so nothing was saved. What you typed is still in the field. Reload the
      current address, then make your change again."
    - TR: "Catch-all adresi, bu sayfa onu okuduktan sonra sunucuda değişti; bu
      yüzden hiçbir şey kaydedilmedi. Yazdığınız adres alanda duruyor. Geçerli
      adresi yeniden yükleyin, sonra değişikliğinizi tekrar yapın."
  - `mail.catchAll.reload` (eylem):
    - EN: "Reload the current address"
    - TR: "Geçerli adresi yeniden yükle"
  - `mail.catchAll.notSaved`:
    - EN: "The catch-all address was not saved. Nothing was changed. Try again."
    - TR: "Catch-all adresi kaydedilmedi. Hiçbir şey değiştirilmedi. Tekrar
      deneyin."
- *Posta kuyruğu.*
  - `postfix.queue.checking`:
    - EN: "Reading the mail queue…"
    - TR: "Mail kuyruğu okunuyor…"
  - `postfix.queue.unknown`:
    - EN: "The mail queue could not be read from Postfix, so it is not shown.
      This does not mean the queue is empty. Nothing was changed. Try again; if
      it keeps failing, check on the server that Postfix is running (sudo
      systemctl status postfix)."
    - TR: "Mail kuyruğu Postfix’ten okunamadı; bu yüzden gösterilmiyor. Bu,
      kuyruğun boş olduğu anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar
      deneyin; sorun sürerse sunucuda Postfix’in çalıştığını denetleyin (sudo
      systemctl status postfix)."
  - `postfix.actionFailed`:
    - EN: "The queue action was not confirmed by the server. The queue is read
      again below."
    - TR: "Kuyruk işlemi sunucu tarafından doğrulanmadı. Kuyruk aşağıda yeniden
      okunuyor."
- *Her ekrandan kodla okunan iki ret* (kabuk, `err.<CODE>`):
  - `err.MAIL_POLICY_NOT_RELOADED` (`502`, `mutation_applied: true`; kaydedilen değerlerin üstünde, "Yeniden yükleme yanıtı:" sözü ve satırıyla çizilir):
    - EN: "The mail policy was saved to /etc/postfix/main.cf, but Postfix could
      not be reloaded, so Postfix is still running with the previous settings.
      Nothing was rolled back. On the server, run sudo postfix check to see what
      Postfix objects to, correct it, then run sudo systemctl reload postfix.
      The values shown below are the saved ones."
    - TR: "Posta politikası /etc/postfix/main.cf dosyasına kaydedildi ancak
      Postfix yeniden yüklenemedi; bu yüzden Postfix hâlâ önceki ayarlarla
      çalışıyor. Hiçbir şey geri alınmadı. Sunucuda sudo postfix check komutuyla
      Postfix’in neye itiraz ettiğini görün, düzeltin, sonra sudo systemctl
      reload postfix komutunu çalıştırın. Aşağıda gösterilen değerler kaydedilen
      değerlerdir."
  - `err.CRON_JOB_AMBIGUOUS` (`409`):
    - EN: "This task stands twice in the crontab, so CelikPanel cannot tell
      which line to change and changed nothing. Remove one of the two lines on
      the server (sudo crontab -u <site user> -e), then reload this list."
    - TR: "Bu görev crontab’da iki kez duruyor; bu yüzden CelikPanel hangi
      satırı değiştireceğini bilemedi ve hiçbir şeyi değiştirmedi. Sunucuda iki
      satırdan birini kaldırın (sudo crontab -u <site kullanıcısı> -e), sonra bu
      listeyi yeniden yükleyin."

API yanıtları aynı durumlar için İngilizce bir cümle taşır (Panel:
`config_rpc_error.go`, `mail_policy_handlers.go`, `email_handlers.go`,
`domain_cron_errors.go`); hizmetin söylediği satır onun yanında `vars.detail`
içinde, sınırlı olarak, doğrulama kopyasının adı dosyanınkiyle değiştirilmiş ve
parola atamasına benzeyen her şey silinmiş hâlde taşınır.

**Ekrandaki kişi için ne değişti.**

- *PostgreSQL ve MariaDB sayfaları.* Bileşenin dosya listesi okunurken: sakin
  tek satır. Okunamadığında: bildirim ve Tekrar dene; "… bulunamadı." yalnız
  okunmuş ve öyle bir dosyayı adlandırmayan bir tarama için. Düzenleyici yalnız
  okunmuş bir dosya için vardır; her ayarı etkin ya da yorum satırı olarak
  gösterir, değişeni işaretler ve Kaydet yalnız bilinen, değişmiş, eskimemiş bir
  dosya için açıktır. `pg_hba.conf` dosyasının tablonun tutamadığı kuralları
  (seçenekler, tırnaklı adlar, ağ maskesi, include'lar) yazıldığı gibi
  gösterilir.
- *Bir alan adının postası.* "Hesaplar" ve "Yönlendirme" yanındaki sayı, liste
  bilinince sayıdır, okunurken "…", okunamayınca "–". "Adres oluştur" listeyi
  gerektirir. Okunamayan kullanım, sütununda bunu söyler ve posta kutuları
  listelenmeye devam eder. Web posta kartı "bu sunucuda kullanılamıyor" sözünü
  yalnız sunucunun verdiği bir yanıt için söyler. alpha.135'ten beri bu kart
  yalnız sorun ve çözümüyle görünür (kurulu değil, adresi yok, yanıt
  vermiyor); web postası çalışırken her posta kutusu satırında kendi "Web
  posta" düğmesi vardır, sorun varken satırlarda "Web posta" sunulmaz.
  Gönderim sınırları yalnız sunucuda uygulanırken her satırda tek satır olarak
  görünür (docs/OUTGOING-MAIL-LIMITS.md, "On screen").
- *Catch-all.* Önce geçerli adres okunur ve gösterilir; o zamana dek alan ve iki
  düğme kapalıdır. Bir adres ayarlıyken "Kapat" her zaman sunulur.
- *Posta kuyruğu.* Sayılar ve "Mail kuyruğu boş" yalnız okunmuş bir kuyruk için
  vardır. Boşaltma ve silme o zamana dek kapalıdır ve yanıtları okunur: sunucunun
  doğrulamadığı bir işlem yapıldı diye duyurulmaz.
- *Zamanlanmış görevler.* Devre dışı bir görev etkinleştirilebilir,
  değiştirilebilir ve silinebilir (sunucu önceden üçünü de reddediyordu). Hiçbir
  metin değişmedi.

**Yapılmayan.** Okunamadı bildirimi okumanın neden başarısız olduğunu söylemez.
Posta yöneticisinin sekmeleri telefonda kaymak yerine alt satıra geçer.
Telefonda posta kutusu ve kuyruk tabloları yana kayar. Panel'in zamanlanmış bir
görevin üstüne yazdığı açıklama, görev silindikten sonra kalır. Taşınmayan: izin
listesinin diğer 47 dosyası (bu partinin iki parçası tek ağaçta durmadan önce
56); posta kimlik doğrulama paneli bunlardan biridir.

**Bu partinin ilk parçasıyla tek ağaçta (aynı tarih).** İki parça yan yana
yazıldı ve her biri kayıtlı bileşen kayıtlarını kendi yoluyla okuyordu. Artık
tek çözücü ve tek istek var (yukarıda "Adres başına tek okuyucu"); bu,
PostgreSQL ve MariaDB sayfalarında üç şeyi değiştirir.

1. *Çözücünün reddettiği tarama "okunamadı"dır.* Bu kaydın daha gevşek
   okuyucusu, hizmet listesi taşıyan her yanıtı tarama sayıyordu; bu yüzden hiç
   taranmamış bir sunucu ya da katalog alanlarını taşımayan bir yanıt
   "postgresql.conf bulunamadı" diye okunuyordu. İkisi de artık Tekrar dene ile
   `dbconf.files.unknown`dır; "bulunamadı", öyle bir dosyayı adlandırmayan
   eksiksiz bir tarama ister.
2. *Tek okuma bir kez duyurulur.* Düzenleyicinin altındaki genel bakış ve
   günlük, dosya listesiyle aynı okumadan çizilir. Yanıtla birlikte gelirler; o
   okuma sürerken ya da başarısız olduğunda bunu dosya kartı, tek Tekrar dene
   ile söyler. Bu düzeltilmeden önce başarısız bir okuma iki bildirim ve iki
   Tekrar dene gösteriyor, geç açılan bölümün yaptığı ikinci istek başarısız
   olup ilk yanıtın az önce gösterdiği düzenleyiciyi geri alabiliyordu.
3. *Adresiyle açılan sayfa kayıtlarla başlar.* Bir bileşen sayfasının üstündeki
   arama (ilk parça) kayıtları sayfa çizilmeden önce okur; bu yüzden orada
   yavaş ya da başarısız bir okuma, aramanın "okunuyor" ya da "okunamadı"
   durumudur. Dosya kartının kendi iki durumu, sayfa Bileşenler listesinden
   açıldığında görülür. Tarayıcı senaryosu `dbconfig` sayfaya bu yoldan ulaşır.

Bir bileşen sayfasının başlık düğmeleri artık Türkçede 390 px'lik ekranın dışına
taşmaz: ilk parçanın kabuğu onları ikinci satıra indirir.

**Tarayıcı incelemesi (2026-10-09).** Gerçek, kurulu bir Chrome'da yerel sahte
sunucuya karşı (`web/tools/browser-inspect`, `dbconfig`, `mailscreens`,
`mailqueue`, `cron` senaryoları): masaüstü 1440×900 ve telefon 390×844, Türkçe ve
İngilizce, açık ve koyu; sekiz yapılandırmanın her birinde 45 durum.

- *Sekizinde de ölçülen.* Bir okumanın yolda olduğu ya da başarısız olduğu her
  durumda olumsuz cümlelerin hiçbiri ekranda değildi ("bulunamadı.", "hiç erişim
  kuralı yok", "Henüz e-posta hesabı yok", "bu sunucuda kullanılamıyor", "Mail
  kuyruğu boş", "catch-all adresi ayarlı değil" ve İngilizce biçimleri) ve
  bilinmeyen bir yapılandırma dosyası için hiçbir düzenleyici alanı ve Kaydet
  yoktu. Başarısız her okuma, Tekrar dene ile birlikte tam olarak kendi
  bildirimini gösterdi. Hiçbir durumda yatay sayfa taşması yoktu. Reddedilen bir
  kayıttan sonra yazılan değer alanında duruyordu ve hizmetin satırı onun
  yanındaydı (`aria-describedby` ile `aria-invalid`). 409'dan sonra alanlar ve
  Kaydet kapalıydı ve tek eylem yeniden yüklemeydi. Devre dışı zamanlanmış görev
  tek bir PUT ve tek bir yeniden okumayla etkin oldu.
- *Bakılarak bulunan ve düzeltilen.* Posta yöneticisinin dört sekmesi telefon
  ekranının dışına taşıyordu; "Ayarlar" sekmesine (catch-all oradadır)
  ulaşılamıyordu ve bir alanı görünür kılmak bütün sayfayı yana kaydırıyordu:
  artık alt satıra geçiyorlar. Telefonda bir erişim kuralının kaldırma denetimi
  her kuralın altında kendi satırında duruyordu ve kayıt satırı üç satır
  tutuyordu: kuralın numarası ve kaldırma denetimi aynı satırı paylaşıyor, durum
  satırı iki kısa eylemin üstünde duruyor. Erişim kurallarının satır başına
  yinelenen sütun adları geniş ekranda tekrar ediyordu: orada sütunları ilk satır
  adlandırıyor. Hizmetin bir alanın yanındaki satırı aynı ret için ikinci bir
  uyarıydı: tek duyuru formun üstündeki bildirimdir. İki simge denetimi (kota
  düzenle, kopyala) 22 px idi: artık 26 px.
- *Görülen ve burada değiştirilmeyen.* Bileşen sayfasının geri bağlantısı (başka
  bir ekranın dosyası; başlık düğmeleri bu partinin ilk parçasından beri alt
  satıra geçer). Kapalı birincil düğme koyu
  temada etkin olana yakındır (ortak düğme). Düzenleyici kartı, dosya gelince
  tek satırdan bütün düzenleyiciye büyür; altında duranlar yer değiştirir.
- *Kapsanmayan.* Herhangi bir gerçek sunucu; Safari, Firefox, ekran okuyucu,
  dokunmatik aygıt; taklit görünümler; yönetici dışındaki roller; ham dosya
  düzenleyicisinin ret durumları (yalnız bağlanan test).

### İlk gerçek sistem ölçümünden sonra ayar yazıları: yeniden yükleme doğrulanır, doğrulanmamış neden adlandırılmaz, başarısız yeniden yükleme sunucunun ne tuttuğunu söyler (2026-10-10)

Bileşen testleriyle kaynak durumu; gerçek hizmetlerde yeniden koşu bekliyor ve
kurulu bir sunucuda hiçbir şey gözlenmedi. Neyin ölçüldüğü ve neyin değiştiği
için aynı tarihli dayanıklılık sözleşmesi kaydına bakın. Bu kayıt cümleleri
tutar.

**Metinlerin izlediği kural.** Bir cümle, bir nedeni yalnız sunucu onu
doğruladığında söyler. Doğrulanmış hata, eksik önkoşul ve bilinmeyen sonuç üç
ayrı yanıttır: "Postfix'in kendi denetimi yapılandırmasını reddediyor"
(doğrulanmış), "bu sunucunun /etc/cron.allow dosyası kullanıcıyı içermiyor"
(yalnız sahibin değiştirebileceği bir önkoşul), "CelikPanel, Postfix'in
kaydedilen değerleri alıp almadığını belirleyemedi" (bilinmeyen). Sunucunun
kendi programı bir satır yazdıysa o satır cümleyle birlikte, sınırlı ve parola
atamaları silinmiş olarak gösterilir; kendisi asla bir cümle değildir.

**Kim işlem yapar.** Ekrandaki kişi; bir metin "sunucuda" ya da "sunucu sahibi"
diyorsa metindeki komutla sunucu sahibi. Hiçbir şey kendiliğinden yeniden
denenmez. Hiçbir metin, ne olursa olsun başarı bildiren bir komut istemez:
Postfix kurtarma komutu `sudo postfix reload` komutudur; Ubuntu'da bir
sarmalayıcı birimi yeniden yükleyen `sudo systemctl reload postfix` değil.

**İş nasıl sürer.** Sahibin düzeltmesinden sonra: sayfa yenilenir (posta
politikası, yapılandırma dosyası) ya da yeniden denenir (posta kuyruğu,
zamanlanmış görevler). Yazılmış bir politika yazılı kalır ve formun gösterdiği
odur; tutulmayan bir yapılandırma değişikliği formda durur ve sunucudaki dosya
önceki dosyadır. Posta politikasında sahip, hiçbir değeri değiştirmeden Kaydet'e
de basabilir: kabul edilen her kayıt doğrulanmış yeniden yüklemeyle biter; o
kayıt Postfix'e dosyayı aldırır ya da neden almadığını yeniden söyler (aşağıda).

**Platform sınırı.** `/etc/cron.allow` dosyası bir site kullanıcısını içermeyen
bir sunucuda CelikPanel o kullanıcının zamanlanmış görevlerini ne okuyabilir ne
değiştirebilir (Debian ve Ubuntu'nun `crontab -u <kullanıcı>` komutu kullanıcıyı
root için bile reddeder). CelikPanel bunu söyler, hiçbir şeyi değiştirmez ve
`cron.allow` dosyasını düzenlemez: sıkılaştırılmış bir sunucuda bir site
kullanıcısının cron kullanıp kullanamayacağı sahibin kararıdır.

**Metinler.** API cümleleri `error` alanıdır, yalnız İngilizce. Ekran cümleleri
katalog girdileridir: `err.*` `web/src/i18n` içinde; `mailpolicy.*`, `postfix.*`
ve `dbconf.*` `web/src/i18n/screens/server` içinde; `cron.*`
`web/src/i18n/screens` içinde. `{service}` hizmetin adı, `{unit}` ve `<unit>`
Agent'ın adlandırdığı systemd birimi, `{detail}` sunucunun kendi satırıdır.

**Mail policy save (`PUT /api/v1/mail/policy`).**

- `502 MAIL_POLICY_NOT_RELOADED`, reason `check`
  API: "The mail policy was saved to /etc/postfix/main.cf, but Postfix was not
  reloaded: Postfix's own check refuses its configuration as it is now. A
  running Postfix keeps the settings it had before, so the saved values are not
  in effect. What Postfix said is shown with this message; it can be about a
  line this page did not write. Nothing was rolled back. The server owner
  corrects that line, runs sudo postfix check until it prints no error, then
  runs sudo postfix reload. Reload this page afterwards; the saved values are
  the ones shown."
- `err.MAIL_POLICY_NOT_RELOADED.check`
  EN: "Saved to /etc/postfix/main.cf, but Postfix was not reloaded: its own
  check refuses the configuration. A running Postfix keeps the settings it had
  before, so the saved values are not in effect. The line it names is below and
  may be one this page did not write. Nothing was rolled back. On the server,
  correct that line, run sudo postfix check until it prints no error, then run
  sudo postfix reload. The values shown below are the saved ones."
  TR: "/etc/postfix/main.cf dosyasına kaydedildi ancak Postfix yeniden
  yüklenmedi: Postfix’in kendi denetimi yapılandırmayı reddediyor. Çalışan bir
  Postfix önceki ayarlarını korur; bu yüzden kaydedilen değerler yürürlükte
  değil. Adını verdiği satır aşağıda; bu sayfanın yazmadığı bir satır olabilir.
  Hiçbir şey geri alınmadı. Sunucuda o satırı düzeltin, hata yazmayana kadar
  sudo postfix check komutunu çalıştırın, sonra sudo postfix reload komutunu
  çalıştırın. Aşağıda gösterilen değerler kaydedilen değerlerdir."
- `502 MAIL_POLICY_NOT_RELOADED`, reason `reload`
  API: "The mail policy was saved to /etc/postfix/main.cf and Postfix's own
  check accepts the file, but the reload failed, so Postfix has not taken the
  saved values. What the reload said is shown with this message. Nothing was
  rolled back. The server owner runs sudo postfix reload on the server and reads
  what it prints. Reload this page afterwards; the saved values are the ones
  shown."
- `err.MAIL_POLICY_NOT_RELOADED.reload`
  EN: "Saved to /etc/postfix/main.cf, and Postfix’s own check accepts the file,
  but the reload failed, so Postfix has not taken the saved values. Nothing was
  rolled back. On the server, run sudo postfix reload and read what it prints.
  The values shown below are the saved ones."
  TR: "/etc/postfix/main.cf dosyasına kaydedildi ve Postfix’in kendi denetimi
  dosyayı kabul ediyor, ancak yeniden yükleme başarısız oldu; bu yüzden Postfix
  kaydedilen değerleri almadı. Hiçbir şey geri alınmadı. Sunucuda sudo postfix
  reload komutunu çalıştırın ve yazdığını okuyun. Aşağıda gösterilen değerler
  kaydedilen değerlerdir."
- `502 MAIL_POLICY_NOT_RELOADED`, reason `verify`
  API: "The mail policy was saved to /etc/postfix/main.cf, but Postfix was no
  longer running after the reload, so it has not taken the saved values and is
  not handling mail. Nothing was rolled back. The server owner runs sudo postfix
  check, then starts Postfix (sudo systemctl start postfix) and confirms it with
  sudo postfix status. Reload this page afterwards; the saved values are the
  ones shown."
- `err.MAIL_POLICY_NOT_RELOADED.verify`
  EN: "Saved to /etc/postfix/main.cf, but Postfix was no longer running after
  the reload, so it is not handling mail. Nothing was rolled back. On the
  server, run sudo postfix check, start Postfix (sudo systemctl start postfix)
  and confirm with sudo postfix status. The values shown below are the saved
  ones."
  TR: "/etc/postfix/main.cf dosyasına kaydedildi ancak yeniden yüklemeden sonra
  Postfix artık çalışmıyordu; bu yüzden posta işlemiyor. Hiçbir şey geri
  alınmadı. Sunucuda sudo postfix check komutunu çalıştırın, Postfix’i başlatın
  (sudo systemctl start postfix) ve sudo postfix status ile doğrulayın. Aşağıda
  gösterilen değerler kaydedilen değerlerdir."
- `502 MAIL_POLICY_RELOAD_UNKNOWN`
  API: "The mail policy was saved to /etc/postfix/main.cf, but CelikPanel could
  not establish whether Postfix took the saved values: a command that checks or
  reloads Postfix could not be run, or did not answer in time. This is not a
  verified failure, and Postfix may already be running with them. Nothing was
  rolled back. The server owner runs sudo postfix status and then sudo postfix
  reload on the server. Reload this page afterwards; the saved values are the
  ones shown."
- `err.MAIL_POLICY_RELOAD_UNKNOWN`
  EN: "Saved to /etc/postfix/main.cf, but CelikPanel could not establish whether
  Postfix took the saved values: a command that checks or reloads Postfix could
  not be run or did not answer in time. This is not a verified failure; Postfix
  may already be running with them. Nothing was rolled back. On the server, run
  sudo postfix status, then sudo postfix reload. The values shown below are the
  saved ones."
  TR: "/etc/postfix/main.cf dosyasına kaydedildi ancak CelikPanel, Postfix’in
  kaydedilen değerleri alıp almadığını belirleyemedi: Postfix’i denetleyen ya da
  yeniden yükleyen bir komut çalıştırılamadı ya da zamanında yanıt vermedi. Bu
  doğrulanmış bir hata değildir; Postfix bu değerlerle çalışıyor olabilir.
  Hiçbir şey geri alınmadı. Sunucuda önce sudo postfix status, sonra sudo
  postfix reload komutunu çalıştırın. Aşağıda gösterilen değerler kaydedilen
  değerlerdir."
- Ekranda iki tür yanıt birbirine benzemez (2026-10-10). Postfix'in almadığı
  doğrulanan yeniden yükleme (`MAIL_POLICY_NOT_RELOADED`) değişiklik sonrası bir
  hatadır ve hata yüzeyinde durur. Belirlenemeyen sonuç
  (`MAIL_POLICY_RELOAD_UNKNOWN`) hata değildir; kendi cümlesi de bunu söyler ve
  mürekkep rengi metinle dikkat yüzeyinde durur. Bu kaydın ilk biçiminde ikisi
  de aynı hata bandıyla çiziliyordu; "bu doğrulanmış bir hata değildir" kırmızı
  yazılıyordu. Bunu bir test değil, 2026-10-10 tarayıcı kaydına bakmak buldu;
  bağlanan test ve `mailqueue` senaryosu artık her birinin yüzeyini denetler.
- `mailpolicy.postfixSaid`
  EN: "Postfix said:"
  TR: "Postfix’in yanıtı:"
- `mailpolicy.observed`
  EN: "What CelikPanel observed:"
  TR: "CelikPanel’in gözlediği:"
- `mailpolicy.saved.notRunning`
  EN: "Saved to /etc/postfix/main.cf. Postfix is not running on this server, so
  there was nothing to reload; it reads these values when it starts."
  TR: "/etc/postfix/main.cf dosyasına kaydedildi. Postfix bu sunucuda
  çalışmıyor; bu yüzden yeniden yüklenecek bir şey yoktu. Bu değerleri
  başladığında okur."
- `mailpolicy.saved.unchanged`
  EN: "Nothing to save: the server already holds exactly these values."
  TR: "Kaydedilecek bir şey yok: sunucu zaten tam bu değerleri tutuyor."
- Değişiklik içermeyen kayıt (2026-10-10, bu kaydın ilk biçiminden sonra). O
  güne dek böyle bir kayıt `200` / `unchanged` yanıtlıyor ve Postfix'e hiçbir
  şey sormuyordu; bu yüzden "yeniden yüklenmedi" yanıtından sonra main.cf'i
  düzeltip Kaydet'e basan sahibe, Postfix önceki değerlerle çalışmayı
  sürdürürken "kaydedilecek bir şey yok" deniyordu. Postfix'e çalışan ana
  sürecin hangi değerleri tuttuğu sorulamaz ve Agent önceki sonucun kaydını
  tutmaz; bu yüzden kabul edilen her kayıt, hiçbir şey yazmayan dahil, artık
  aynı doğrulanmış yeniden yüklemeyle biter (Postfix'in kendi denetimi,
  `postfix status`, `postfix reload`, `postfix status`). Hiçbir şey yazılmaz,
  onu hiçbir yoklama başlatmaz ve durmuş Postfix yine durmuş bırakılır.
  Yanıtlar:
  - `200`, `applied: unchanged_reloaded`: hiçbir şey yazılmadı; çalışan Postfix
    yeniden yüklendi ve hâlâ çalışıyor.
  - `200`, `applied: unchanged`: hiçbir şey yazılmadı ve Postfix durmuş; yeniden
    yüklenecek bir şey yoktu.
  - `502 MAIL_POLICY_NOT_RELOADED` (gerekçe `check`, `reload` ya da `verify`) ya
    da `502 MAIL_POLICY_RELOAD_UNKNOWN`, yukarıdaki cümlelerle ve gövdede
    politikayla: Postfix dosyayı yine almadı. Bu yanıt `mutation_applied` ya da
    `partial_success` taşımaz, çünkü bu istek main.cf'te hiçbir şeyi
    değiştirmedi; denetim günlüğüne de "yazıldı" satırı eklenmez.
- `mailpolicy.saved.unchangedReloaded`
  EN: "Nothing to save: the server already holds exactly these values. Postfix
  was reloaded with them and is running."
  TR: "Kaydedilecek bir şey yok: sunucu zaten tam bu değerleri tutuyor. Postfix
  bu değerlerle yeniden yüklendi ve çalışıyor."
- `mailpolicy.unreadable`
  EN: "The current mail policy could not be read from the server, so the
  settings are not shown and nothing can be saved here. Nothing was changed. Try
  again."
  TR: "Geçerli posta politikası sunucudan okunamadı; bu yüzden ayarlar
  gösterilmiyor ve buradan kayıt yapılamıyor. Hiçbir şey değiştirilmedi. Tekrar
  deneyin."
- Posta teslimini durduran mesaj boyutu (19 Ara 2026; aynı gün düzeltme turu
  1). Sıfır olmayan bir `virtual_mailbox_limit` ya da `mailbox_size_limit`,
  `message_size_limit`'ten küçükse (ya da mesaj boyutu 0, yani sınırsızsa)
  Postfix'in virtual ve local teslim ajanları başlamaz ve `postfix check` bunu
  görmez. CelikPanel bu ikisini hiç ayarlamıyordu ve Postfix'in varsayılanı
  51200000 bayttır; bu yüzden 49 MB ya da daha büyük bir kayıt "uygulandı"
  yanıtlarken barındırılan posta kutularına gelen her mesaj kuyrukta bekliyordu
  (Debian 13 ve Ubuntu 26.04'te ölçüldü). İkisi main.cf'teki yazılışıyla
  (`postconf -h`) ve Postfix'in kullandığı değerle (`postconf -xh`, ifadeler
  açılmış) okunur. Boyut yazan kayıt, teslimi durduracak olan her birini aynı
  `postconf -e` içinde o boyuta yükseltir; 0 ya da zaten yeterince büyük değer
  sahibinindir ve kalır, hiçbiri düşürülmez, yalnız `$message_size_limit` olan
  değer boyutu, yalnız öteki sınırın adı olan değer o sınırı kendiliğinden
  izler. Çok küçük açılan başka bir ifadenin yerine sayı yazılır ve yanıt bunu
  adlandırır. Her yükseltme başarı satırında ve denetim kaydında söylenir.
  Postfix'in sayı olarak kabul etmediği değerin (50M gibi bir birim, bir sözcük,
  hiçbir şeyi adlandırmayan ifade) üstüne asla yazılmaz ve hiçbir kaydı
  reddettirmez; okuma onu sunucu sahibi için `mailbox_file_limit_invalid` olarak
  bildirir. Sunucu bu durumdaysa okuma `delivery_blocked: mailbox_file_limit` ve
  `blocked_by` (adlar) döndürür; Postfix sayfası aşağıdaki uyarıyı en üstte,
  kuyruğun üstünde tek düğmeyle gösterir ve Şu anki sorunlar onu o sayfayı açan
  kendi satırı olarak gösterir. Düğme, sunucunun tuttuğu değerlerin
  `repair_delivery` ile kaydını kendi istek kimliği ve kendi adımıyla, ilerleme
  penceresinde gönderir. Bekleyen posta Postfix'in etkin kuyruğunda kalır; ana
  süreç duran ajanı 60 sn'de bir yeniden dener, bu yüzden onarımdan sonra
  Postfix onu yaklaşık bir dakika içinde kendisi teslim eder (3 sn ile 55 sn
  arası ölçüldü); kuyruğu boşaltmak ya da yeniden başlatmak gerekmez. Başarısız
  kayıt main.cf'i olduğu gibi bırakır (tek `postconf -e`); yeniden yüklemesi
  başarısız olan kayıt yukarıdaki gibi yanıtlanır. Yalnız main.cf okunur:
  master.cf'te virtual ya da local hizmetindeki bir `-o` geçersiz kılması
  görülmez (ölçüldü: o ajan için o karar verir).
- `postfix.blocked.title`
  EN: "Postfix cannot deliver mail to the mailboxes on this server with these
  settings: the largest message allowed is bigger than the largest mailbox file
  Postfix may write. Mail that arrives waits in the queue until this is fixed."
  TR: "Postfix bu ayarlarla bu sunucudaki posta kutularına posta teslim edemez:
  izin verilen en büyük mesaj, Postfix’in yazabileceği en büyük posta kutusu
  dosyasından büyük. Gelen posta, bu düzeltilene kadar kuyrukta bekler."
- `postfix.blocked.action`
  EN: "You, the server administrator, can fix it here: “Fix mail delivery”
  raises that file limit to the largest message size and changes nothing else.
  Postfix then delivers the waiting mail by itself within about a minute."
  TR: "Sunucu yöneticisi olarak bunu buradan düzeltebilirsiniz: “Posta teslimini
  düzelt” düğmesi bu dosya sınırını en büyük mesaj boyutuna yükseltir ve başka
  hiçbir şeyi değiştirmez. Postfix bekleyen postayı ardından yaklaşık bir dakika
  içinde kendisi teslim eder."
- `postfix.blocked.detail`
  EN: "In /etc/postfix/main.cf, message_size_limit is above: {names}."
  TR: "/etc/postfix/main.cf içinde message_size_limit şunlardan büyük: {names}."
- `postfix.blocked.fix`
  EN: "Fix mail delivery"
  TR: "Posta teslimini düzelt"
- `postfix.blocked.progress`
  EN: "Fixing mail delivery"
  TR: "Posta teslimi düzeltiliyor"
- `postfix.blocked.done`
  EN: "Mail delivery is fixed: Postfix’s limit on one mailbox file now matches
  the largest message, and Postfix was reloaded. It delivers the waiting mail by
  itself within about a minute; the queue below shows it leave."
  TR: "Posta teslimi düzeltildi: Postfix’in tek posta kutusu dosyası sınırı
  artık en büyük mesaja eşit ve Postfix yeniden yüklendi. Bekleyen postayı
  yaklaşık bir dakika içinde kendisi teslim eder; aşağıdaki kuyrukta çıktığını
  görürsünüz."
- `postfix.blocked.still`
  EN: "The limit was saved, but a mailbox file limit in Postfix is still below
  the largest message, so mail cannot be delivered; it may have been changed on
  the server meanwhile. On the server, check the value this notice names in
  /etc/postfix/main.cf."
  TR: "Sınır kaydedildi, ancak Postfix’teki bir posta kutusu dosyası sınırı hâlâ
  en büyük mesajdan küçük; bu yüzden posta teslim edilemiyor. Değer bu arada
  sunucuda değiştirilmiş olabilir. Sunucuda /etc/postfix/main.cf içinde bu
  uyarının adlandırdığı değere bakın."
- `postfix.blocked.invalidTitle`
  EN: "Postfix cannot deliver mail to the mailboxes on this server: a limit on
  one mailbox file in /etc/postfix/main.cf is not a whole number, so Postfix
  refuses it. Mail that arrives waits in the queue until it is corrected."
  TR: "Postfix bu sunucudaki posta kutularına posta teslim edemez:
  /etc/postfix/main.cf içindeki bir tek posta kutusu dosyası sınırı tam sayı
  değil, bu yüzden Postfix onu kabul etmiyor. Gelen posta, bu düzeltilene kadar
  kuyrukta bekler."
- `postfix.blocked.invalidAction`
  EN: "The server owner corrects {names} in /etc/postfix/main.cf on the server
  to a whole number of bytes (0 for no limit; units such as 50M are not
  accepted), then runs sudo postfix reload. Postfix then delivers the waiting
  mail by itself within about a minute; reload this page to check."
  TR: "Sunucu sahibi, sunucuda /etc/postfix/main.cf içindeki {names} değerini
  bayt cinsinden bir tam sayıya düzeltir (sınırsız için 0; 50M gibi birimler
  kabul edilmez), ardından sudo postfix reload komutunu çalıştırır. Postfix
  bekleyen postayı sonra yaklaşık bir dakika içinde kendisi teslim eder;
  denetlemek için bu sayfayı yeniden yükleyin."
- `postfix.raised.virtual_mailbox_limit`
  EN: "The largest mailbox file Postfix allows was raised with it, from {from}
  to {to}."
  TR: "Postfix’in izin verdiği en büyük posta kutusu dosyası da bununla birlikte
  {from} değerinden {to} değerine yükseltildi."
- `postfix.raised.mailbox_size_limit`
  EN: "The largest mailbox file Postfix allows for local accounts was raised
  with it, from {from} to {to}."
  TR: "Postfix’in yerel hesaplar için izin verdiği en büyük posta kutusu dosyası
  da bununla birlikte {from} değerinden {to} değerine yükseltildi."
- `pnow.mail_delivery_blocked.title`
  EN: "Postfix cannot deliver mail to the mailboxes on this server"
  TR: "Postfix bu sunucudaki posta kutularına posta teslim edemiyor"
- `pnow.mail_delivery_blocked.body`
  EN: "The largest message allowed is bigger than the largest mailbox file
  Postfix may write ({other}). Mail that arrives waits in the queue until this
  is fixed. The administrator fixes it on the Postfix page with Fix mail
  delivery; this line clears within five minutes of the fix."
  TR: "İzin verilen en büyük mesaj, Postfix’in yazabileceği en büyük posta
  kutusu dosyasından büyük ({other}). Gelen posta, bu düzeltilene kadar kuyrukta
  bekler. Yönetici bunu Postfix sayfasında “Posta teslimini düzelt” düğmesiyle
  düzeltir; bu satır düzeltmeden sonra beş dakika içinde kalkar."
- `pnow.mail_delivery_blocked.body_invalid`
  EN: "A limit on one mailbox file in /etc/postfix/main.cf is not a whole
  number, so Postfix refuses it ({other}). Mail that arrives waits in the queue
  until the server owner corrects it on the server; the Postfix page says how.
  This line clears within five minutes of the correction."
  TR: "/etc/postfix/main.cf içindeki bir tek posta kutusu dosyası sınırı tam
  sayı değil, bu yüzden Postfix onu kabul etmiyor ({other}). Gelen posta, sunucu
  sahibi bunu sunucuda düzeltene kadar kuyrukta bekler; nasıl yapılacağını
  Postfix sayfası söyler. Bu satır düzeltmeden sonra beş dakika içinde kalkar."
- `pnow.mail_delivery_blocked.action`
  EN: "Open the Postfix page"
  TR: "Postfix sayfasını aç"
- `pnow.source.mail_policy`
  EN: "mail delivery settings"
  TR: "posta teslim ayarları"
- `life.audit.key.mailbox_file_limit_raised`
  EN: "the largest mailbox file Postfix allows, raised with it (bytes)"
  TR: "Postfix’in izin verdiği en büyük posta kutusu dosyası, bununla
  yükseltildi (bayt)"
- `life.audit.key.local_mailbox_file_limit_raised`
  EN: "the largest mailbox file Postfix allows for local accounts, raised with
  it (bytes)"
  TR: "Postfix’in yerel hesaplar için izin verdiği en büyük posta kutusu
  dosyası, bununla yükseltildi (bayt)"
- `opstep.mailPolicy.repair`
  EN: "Raising Postfix’s mailbox file limit and reloading Postfix"
  TR: "Postfix’in posta kutusu dosyası sınırı yükseltiliyor ve Postfix yeniden
  yükleniyor"

**Configuration save (`POST /api/v1/config`), `502 CONFIG_RELOAD_FAILED`.**

- reason `restored` (sentence unchanged)
  API: "The change was not kept: the service could not reload with the new file,
  so CelikPanel put the previous file back and the service is running with it.
  What the service said is below. Correct the setting and save again."
- reason `restored_unit_reload_failed`
  API: "The change was not kept, and the previous file is back in place. The
  service's systemd unit could not reload, with the new file and again with the
  previous one, so CelikPanel asked the server directly: it read the previous
  file again and is running with the settings it had before your change. What
  the unit's reload said is below. It failed with the previous file too, so the
  cause is not only this change. The server owner runs sudo systemctl reload
  <unit> on the server, corrects what it reports, and then saves the change here
  again."
- `dbconf.reloadFailed.restored_unit_reload_failed`
  EN: "The change was not kept, and the previous file is back in place. The
  systemd unit of {service} could not reload, with the new file and again with
  the previous one, so CelikPanel asked {service} directly: it read the previous
  file again and is running with the settings it had before your change. The
  reload failed with the previous file too, so the cause is not only this
  change. On the server, run sudo systemctl reload {unit} to see why, correct
  it, then save the change here again."
  TR: "Değişiklik tutulmadı ve önceki dosya yerine kondu. {service} hizmetinin
  systemd birimi yeni dosyayla da önceki dosyayla da yeniden yüklenemedi; bu
  yüzden CelikPanel doğrudan {service} hizmetine sordu: önceki dosyayı yeniden
  okudu ve değişikliğinizden önceki ayarlarla çalışıyor. Yeniden yükleme önceki
  dosyayla da başarısız olduğu için neden yalnız bu değişiklik değildir.
  Nedenini görmek için sunucuda sudo systemctl reload {unit} komutunu
  çalıştırın, düzeltin, sonra değişikliği buradan yeniden kaydedin."
- reason `restored_running_unknown`
  API: "The change was not kept, and the previous file is back in place. The
  service's systemd unit could not reload, with the new file and again with the
  previous one, and CelikPanel could not establish which settings the service is
  running with now: a reload that fails part-way may already have made it read
  the new file. What the unit's reload said is below. The server owner runs sudo
  systemctl reload <unit> on the server, corrects what it reports, and reloads
  this page."
- `dbconf.reloadFailed.restored_running_unknown`
  EN: "The change was not kept, and the previous file is back in place. The
  systemd unit of {service} could not reload, with the new file and again with
  the previous one, and CelikPanel could not establish which settings {service}
  is running with now: a reload that fails part-way may already have made it
  read the new file. On the server, run sudo systemctl reload {unit}, correct
  what it reports, then reload this page."
  TR: "Değişiklik tutulmadı ve önceki dosya yerine kondu. {service} hizmetinin
  systemd birimi yeni dosyayla da önceki dosyayla da yeniden yüklenemedi ve
  CelikPanel, {service} hizmetinin şu an hangi ayarlarla çalıştığını
  belirleyemedi: yarıda başarısız olan bir yeniden yükleme ona yeni dosyayı
  okutmuş olabilir. Sunucuda sudo systemctl reload {unit} komutunu çalıştırın,
  bildirdiğini düzeltin, sonra bu sayfayı yenileyin."
- reason `not_restored`
  API: "The service could not reload with the new file, and CelikPanel could not
  put the previous file back with certainty. The server owner checks the file on
  the server; the copy named below holds the previous file. Then reload the
  service (sudo systemctl reload <unit>) and reload this page."

**Scheduled tasks, `502 CURRENT_SETTINGS_UNREADABLE` / `scheduled_tasks`.**

- no `detail` token (no verified cause)
  API: "CelikPanel could not read this site user's scheduled tasks from the
  server, so the list is not shown and nothing was changed. This does not mean
  the user has no tasks. CelikPanel has not established why; what the server's
  crontab program said is shown with this message when it said anything. Reload
  the page to read the tasks again. If it keeps failing, the server owner runs
  sudo crontab -u <site user> -l on the server, which prints the same reason."
- `detail: cron_allow`
  API: "CelikPanel cannot read or change this site user's scheduled tasks: this
  server restricts crontab with /etc/cron.allow, and the user is not listed in
  it. Nothing was changed, and the tasks already on the server are untouched.
  While the server restricts crontab this way, CelikPanel cannot manage this
  user's tasks. The server owner adds the site user's name on its own line in
  /etc/cron.allow, then reloads this page."
- `cron.unknown.cron_allow`
  EN: "CelikPanel cannot read or change this domain’s scheduled tasks: this
  server restricts crontab with /etc/cron.allow, and the site’s system user is
  not listed in it. Nothing was changed; the tasks already on the server are
  untouched. While the server restricts crontab this way, CelikPanel cannot
  manage this user’s tasks. The server owner adds the user’s name on its own
  line in /etc/cron.allow, then this list can be read again."
  TR: "CelikPanel bu domain’in zamanlanmış görevlerini okuyamıyor ve
  değiştiremiyor: bu sunucu crontab kullanımını /etc/cron.allow ile kısıtlıyor
  ve sitenin sistem kullanıcısı o dosyada yok. Hiçbir şey değiştirilmedi;
  sunucudaki görevlere dokunulmadı. Sunucu crontab’ı bu şekilde kısıtladığı
  sürece CelikPanel bu kullanıcının görevlerini yönetemez. Sunucu sahibi
  kullanıcının adını /etc/cron.allow dosyasına ayrı bir satır olarak ekler;
  sonra bu liste yeniden okunabilir."
- `detail: cron_deny`
  API: "CelikPanel cannot read or change this site user's scheduled tasks:
  /etc/cron.deny on this server lists the user, so crontab refuses it. Nothing
  was changed, and the tasks already on the server are untouched. While the user
  is listed there, CelikPanel cannot manage this user's tasks. The server owner
  removes the site user's line from /etc/cron.deny, then reloads this page."
- `cron.unknown.cron_deny`
  EN: "CelikPanel cannot read or change this domain’s scheduled tasks:
  /etc/cron.deny on this server lists the site’s system user, so crontab refuses
  it. Nothing was changed; the tasks already on the server are untouched. The
  server owner removes the user’s line from /etc/cron.deny, then this list can
  be read again."
  TR: "CelikPanel bu domain’in zamanlanmış görevlerini okuyamıyor ve
  değiştiremiyor: bu sunucudaki /etc/cron.deny dosyası sitenin sistem
  kullanıcısını içeriyor; bu yüzden crontab onu reddediyor. Hiçbir şey
  değiştirilmedi; sunucudaki görevlere dokunulmadı. Sunucu sahibi kullanıcının
  satırını /etc/cron.deny dosyasından çıkarır; sonra bu liste yeniden
  okunabilir."
- `cron.unknown.said`
  EN: "The server’s crontab program said: {detail}"
  TR: "Sunucunun crontab programının yanıtı: {detail}"
- Ekranda (2026-10-10, `DomainCronManager`; yanıtın `detail` belirtecini
  `web/src/lib/apiError.ts` okur). Sunucunun doğruladığı neden (`cron_allow`,
  `cron_deny`) sunucu sahibinin kuralıdır, bir hata değildir: cümlesi yansız
  yüzeyde, sade bilgi işaretiyle, tek başına durur; nazikçe duyurulur, dikkat
  rengi taşımaz ve crontab'ın yazdığı satır altında yinelenmez. Diğer her yanıt,
  yansız `cron.unknown` cümlesini taşıyan kontrol edilemedi bildirimidir;
  crontab bir satır yazdıysa ardından `cron.unknown.said` gelir, satırın kendisi
  mono yazılır. Ekranın sözü olmayan bir belirteç ve bu yanıt olmayan bir ret
  yansız cümleyi alır. Her durumda liste gösterilmez, görev eklenemez ya da
  değiştirilemez ve "Tekrar dene" yeniden okur, yalnızca okur: sahip
  `cron.allow` ya da `cron.deny` dosyasını değiştirdikten sonra liste böyle
  geri gelir.
- `502 CURRENT_SETTINGS_UNREADABLE` for the other resources
  API: "CelikPanel could not read what is currently set on this server, so
  nothing is shown as a setting and nothing was changed. CelikPanel has not
  established why the read failed; when the server's own program printed a
  reason, it is shown with this message. Reload the page to read it again."

**Mail queue, `502 MAIL_QUEUE_UNREADABLE`.**

- no `reason` (no verified cause)
  API: "The mail queue could not be read, so it is not shown. This does not mean
  the queue is empty. Nothing was changed. CelikPanel has not established why;
  what Postfix's queue program said is shown with this message when it said
  anything. Try again. If it keeps failing, the server owner runs sudo postqueue
  -j on the server, which prints the same reason."
- `postfix.queue.unreadable`
  EN: "The mail queue could not be read, so it is not shown. This does not mean
  the queue is empty. Nothing was changed. Try again; if it keeps failing, run
  sudo postqueue -j on the server to see the reason."
  TR: "Mail kuyruğu okunamadı; bu yüzden gösterilmiyor. Bu, kuyruğun boş olduğu
  anlamına gelmez. Hiçbir şey değiştirilmedi. Tekrar deneyin; sorun sürerse
  nedeni görmek için sunucuda sudo postqueue -j komutunu çalıştırın."
- reason `postfix_config`
  API: "The mail queue could not be read because Postfix refuses its own
  configuration: a setting in /etc/postfix/main.cf or master.cf has an error,
  and Postfix's programs stop on it. What Postfix said about it is shown with
  this message. Nothing was changed, and this does not mean the queue is empty.
  The server owner corrects that setting, runs sudo postfix check until it
  prints no error, then reloads this page."
- `postfix.queue.unreadable.postfix_config`
  EN: "The mail queue could not be read because Postfix refuses its own
  configuration: a setting in /etc/postfix/main.cf or master.cf has an error,
  and Postfix’s programs stop on it. This does not mean the queue is empty.
  Nothing was changed. On the server, correct the setting Postfix names, run
  sudo postfix check until it prints no error, then try again."
  TR: "Mail kuyruğu okunamadı, çünkü Postfix kendi yapılandırmasını reddediyor:
  /etc/postfix/main.cf ya da master.cf içindeki bir ayar hatalı ve Postfix’in
  programları onda duruyor. Bu, kuyruğun boş olduğu anlamına gelmez. Hiçbir şey
  değiştirilmedi. Sunucuda Postfix’in adını verdiği ayarı düzeltin, hata
  yazmayana kadar sudo postfix check komutunu çalıştırın, sonra tekrar deneyin."
- `postfix.queue.said`
  EN: "Postfix said: {detail}"
  TR: "Postfix’in yanıtı: {detail}"

**2026-10-10'dan beri gösterilen ve gösterilmeyen.** Zamanlanmış görevler
ekranı doğrulanmış nedeni ve crontab'ın satırını gösterir (yukarıda); bu kaydın
ilk biçiminde yanıt ve katalog girdileri vardı, ekran hâlâ tek yansız cümlesini
gösteriyordu. Yazan ve Postfix'i yeniden yükleyen başarılı bir posta politikası
kaydı `mailpolicy.saved` metnini korur. Sahibe Postfix'in çalıştığını
denetlemesini söyleyen `postfix.queue.unknown` ve `mailpolicy.unknown`
girdilerini artık hiçbir ekran kullanmıyor. Gösterilmeyen: crontab okunamadığı
için reddedilen bir zamanlanmış görev yazımı hâlâ `CURRENT_SETTINGS_UNREADABLE`
genel cümlesini bir balonla yanıtlar. 2026-10-10'un iki değişikliği de gerçek
bir hizmette ölçülmedi; o tarihli tarayıcı çalıştırmasında (dördüncü parti,
yukarıda) posta politikası yanıtları, iki yapılandırma yeniden yükleme yanıtı ve
dört crontab yanıtı sahte sunucuya karşı fotoğraflandı. Orada görüldü ve
2026-10-10 birleştirmesiyle değiştirildi: çalışan ayarları bilinmeyen
yapılandırma yeniden yükleme yanıtı (`restored_running_unknown`) hata
yüzeyindeydi; o bir bilinmeyendir, doğrulanmış hata değildir ve artık dikkat
yüzeyinde durur (sunucunun önceki ayarlarını doğruladığı
`restored_unit_reload_failed` hata yüzeyinde kalır). İki yanıtın altındaki
satır, onu birimin günlüğü ya da yeniden yükleme komutu yazdığı halde hizmetin
söylediği diye ("PostgreSQL yanıtı:") sunuluyordu; artık `dbconf.reloadSaid`
ile sunulur (EN: "Reported when {unit} was reloaded:" TR:
"{unit} yeniden yüklenirken bildirilen:"). Orada görüldü ve
değiştirilmedi: aşama adı vermeyen (eski bir Agent'ın) yeniden yüklenmedi
yanıtının cümlesi, bu kaydın başındaki kuralın tersine, hâlâ `sudo systemctl
reload postfix` komutunu adlandırır.

**Henüz gösterilmeyen.** Zamanlanmış görevler ekranı hâlâ tek yansız cümlesini
gösterir (`cron.unknown`); yukarıdaki `cron.unknown.*` girdileri katalogdadır ve
yanıt nedeni ve satırı taşır, ancak ekran onları henüz kullanmaz. Postfix'i
yeniden yükleyen başarılı bir posta politikası kaydı `mailpolicy.saved` metnini
korur. Sahibe Postfix'in çalıştığını denetlemesini söyleyen
`postfix.queue.unknown` ve `mailpolicy.unknown` girdilerini artık hiçbir ekran
kullanmıyor.

### Hizmet eylemleri ve posta sertifikası yenilemesi: yanıt hizmetin gösterdiğidir, bilinmeyen sonuç bilinmeyen diye söylenir (2026-10-10)

Bileşen testleriyle kaynak durumu; gerçek hizmetlerde ölçüm bekliyor ve kurulu
bir sunucuda hiçbir şey gözlenmedi. Yollar ve neyin değiştiği için aynı tarihli
dayanıklılık sözleşmesi kaydına bakın. Bu kayıt cümleleri tutar.

**Metinlerin izlediği kural.** Hizmetler sayfasındaki Başlat, Durdur, Yeniden
başlat ve Yeniden yükle, hizmet yöneticisinin çıkış durumuyla değil, gözlenenle
yanıtlanır: Ubuntu'da `postfix`, Debian ve Ubuntu'da `postgresql` için o durum,
hizmeti çalıştıran birimi yalnız gruplayan bir birime aittir. Üç yanıt vardır.
Yapıldı: hizmet istenen durumda görüldü. Doğrulanmış hata: istenen durumda
olmadığı görüldü ve aşama nerede olduğunu söyler (`check`: kendi denetimi
yapılandırmasını reddediyor ve hiçbir şey gönderilmedi; `reload`, `start`,
`stop`; `verify`: gönderildi ve sonrasında o durumda değil; `command`: hizmet
yöneticisi reddetti). Bilinmeyen: eylem gönderildi ve sonucu belirlenemedi.
Bilinmeyen asla yapıldı diye de hata diye de gösterilmez.

**Kim işlem yapar.** Sunucu sahibi, sunucuda, yanıtın taşıdığı tek komutla
(`vars.command`). Postfix için bu her zaman Postfix'in kendi komutlarından
biridir (`sudo postfix check`, `sudo postfix reload`, `sudo postfix status`);
bunlar her platformda hizmetin kendisi adına yanıt verir. Başka bir hizmet için
komut, onu çalıştıran birimin `sudo systemctl status <unit>` komutudur.

**İş nasıl sürer.** Hiçbir şey kendiliğinden yinelenmez. Doğrulanmış bir
hatadan sonra sahip, hizmetin adını verdiği şeyi düzeltir ve eylemi sayfada
yineler. Bilinmeyen bir sonuçtan sonra sahip önce hizmetin durumuna bakar ve
eylemi yalnız hâlâ gerekiyorsa yineler. Reddedilen bir yapılandırma Başlat,
Yeniden başlat ve Yeniden yükle eylemlerini bir şey gönderilmeden durdurur;
Durdur her zaman gönderilir.

**Metinler, Hizmetler sayfası (`POST /api/v1/service/action`).** API cümleleri
`error` alanıdır, yalnız İngilizce. Aşağıdaki katalog girdileri 2026-10-10
birleştirmesinden beri `web/src/i18n` içindedir (`err.*` olanlar kabuk
kataloğunda, iki `services.action.*` girdisi `screens/server` içinde) ve
ekranların gösterdiği metinlerdir; `web/tests/service-action-outcome.test.mjs`
onları bu kayıtla karşılaştırır. `{unit}` eylemin uygulandığı
birim, `{command}` komut, `{detail}` hizmetin kendi satırı, `{owner_unit}`
hizmeti çalıştıran birim başka bir birimse o birimdir. Bilinmeyen dışındaki her
API cümlesi şununla biter: "The server owner runs the command shown to read the
service's own answer, corrects what it names, and then repeats this action
here; nothing repeats it automatically."

- `502 SERVICE_ACTION_FAILED`, reason `check`
  API: "Nothing was changed: the service's own check refuses its configuration,
  so the action was not carried out."
- `err.SERVICE_ACTION_FAILED.check`
  EN: "Nothing was changed: {unit} refuses its own configuration, so the action
  was not carried out. On the server, run {command} to see what it objects to,
  correct it, then repeat the action here."
  TR: "Hiçbir şey değiştirilmedi: {unit} kendi yapılandırmasını reddediyor; bu
  yüzden işlem yapılmadı. Sunucuda {command} komutunu çalıştırıp neye itiraz
  ettiğini görün, düzeltin, sonra işlemi burada yineleyin."
- `502 SERVICE_ACTION_FAILED`, reason `reload`
  API: "The service was not reloaded and keeps running with the settings it
  had."
- `err.SERVICE_ACTION_FAILED.reload`
  EN: "{unit} was not reloaded and keeps running with the settings it had. On
  the server, run {command} to see why, correct it, then repeat the action
  here."
  TR: "{unit} yeniden yüklenmedi ve önceki ayarlarıyla çalışmayı sürdürüyor.
  Sunucuda {command} komutunu çalıştırıp nedenini görün, düzeltin, sonra işlemi
  burada yineleyin."
- `502 SERVICE_ACTION_FAILED`, reason `start`
  API: "The service did not start, or did not stay running."
- `err.SERVICE_ACTION_FAILED.start`
  EN: "{unit} did not start, or did not stay running. On the server, run
  {command} to see why, correct it, then repeat the action here."
  TR: "{unit} başlamadı ya da çalışır durumda kalmadı. Sunucuda {command}
  komutunu çalıştırıp nedenini görün, düzeltin, sonra işlemi burada yineleyin."
- `502 SERVICE_ACTION_FAILED`, reason `stop`
  API: "The service did not stop: its daemon is still running."
- `err.SERVICE_ACTION_FAILED.stop`
  EN: "{unit} did not stop: it is still running. On the server, run {command}
  to see its state, then repeat the action here."
  TR: "{unit} durmadı: hâlâ çalışıyor. Sunucuda {command} komutuyla durumunu
  görün, sonra işlemi burada yineleyin."
- `502 SERVICE_ACTION_FAILED`, reason `verify`
  API: "The action was sent, but afterwards the service's daemon is not in the
  state that was asked for."
- `err.SERVICE_ACTION_FAILED.verify`
  EN: "The action was sent, but {unit} is not in the state that was asked for.
  On the server, run {command} to see its state, correct the cause, then repeat
  the action here."
  TR: "İşlem gönderildi ancak {unit} istenen durumda değil. Sunucuda {command}
  komutuyla durumunu görün, nedeni düzeltin, sonra işlemi burada yineleyin."
- `502 SERVICE_ACTION_FAILED`, reason `command`
  API: "The server's service manager did not carry out the action."
- `err.SERVICE_ACTION_FAILED.command`
  EN: "The server's service manager did not carry out the action on {unit}. On
  the server, run {command} to see why, correct it, then repeat the action
  here."
  TR: "Sunucunun hizmet yöneticisi {unit} üzerindeki işlemi yapmadı. Sunucuda
  {command} komutunu çalıştırıp nedenini görün, düzeltin, sonra işlemi burada
  yineleyin."
- `502 SERVICE_ACTION_FAILED`, reason yok (bu Panelin bilmediği bir aşama)
  API: "The action did not take effect."
- `err.SERVICE_ACTION_FAILED`
  EN: "The action on {unit} did not take effect. On the server, run {command}
  to see why, correct it, then repeat the action here."
  TR: "{unit} üzerindeki işlem etkili olmadı. Sunucuda {command} komutunu
  çalıştırıp nedenini görün, düzeltin, sonra işlemi burada yineleyin."
- `502 SERVICE_ACTION_UNKNOWN`
  API: "The action was sent, but what came of it could not be verified, so it
  is not reported as done. This is not a verified failure: the service may
  already be in the state that was asked for. The server owner runs the command
  shown to see the service's state, and repeats this action here only if it is
  still needed; nothing repeats it automatically."
- `err.SERVICE_ACTION_UNKNOWN`
  EN: "The action was sent, but what came of it could not be verified, so it is
  not shown as done. This is not a verified failure: {unit} may already be in
  the state you asked for. On the server, run {command} to see its state, and
  repeat the action here only if it is still needed."
  TR: "İşlem gönderildi ancak sonucu doğrulanamadı; bu yüzden yapıldı diye
  gösterilmiyor. Bu doğrulanmış bir hata değildir: {unit} istediğiniz duruma
  zaten gelmiş olabilir. Sunucuda {command} komutuyla durumunu görün; işlemi
  yalnız hâlâ gerekiyorsa burada yineleyin."
- `services.action.said` (`vars.detail` varsa iki yanıtın da altında
  gösterilir)
  EN: "The service said: {detail}"
  TR: "Hizmetin yanıtı: {detail}"
- `services.action.ownerUnit` (`vars.owner_unit` varsa)
  EN: "The service itself runs as {owner_unit}; {unit} only groups it."
  TR: "Hizmetin kendisi {owner_unit} olarak çalışır; {unit} yalnız onu
  gruplar."

**Metinler, posta sertifikası yenilemesi.** Ekran yok: bağımsız yenileme
yardımcısı cümleyi kendi günlüğüne yazar (`journalctl -u
celikpanel-mail-renewal.service`), Agent kendi kaydına yazar. Yalnız İngilizce.
`<service>` Postfix ya da Dovecot'tur. Yalnız bu iki neden için, genel "mail
certificate activation paused" cümlesinin yerini alırlar.

- Hizmetin dinleyicileri yeniden yüklemesinden sonra hâlâ başka bir sertifika
  sunuyor (doğrulanmış):
  "mail certificate activation is not complete: <service> was asked to reload,
  but its listeners on this server still present another certificate than the
  selected one; the server owner runs `postfix reload` as root, reads what it
  prints and the service's log, and the renewal then retries the same
  operation, by itself up to its recorded limit and after that with the
  continuation command it prints; the renewed certificate stays selected, and
  Postfix/Dovecot settings and certificate evidence are preserved"
  (Dovecot için komut `doveadm reload`).
- Hizmetin hiçbir dinleyicisi TLS ile yanıt vermedi (bilinmeyen):
  "mail certificate activation is not confirmed: no TLS listener of <service>
  answered on this server, so which certificate it presents is unknown and
  nothing is reported as activated; the server owner checks that <service> is
  running and listening (`postfix status`, which answers for the daemon where
  `systemctl is-active postfix` may answer for a wrapper unit), starts it if it
  is stopped, and the renewal then retries the same operation, by itself up to
  its recorded limit and after that with the continuation command it prints;
  the renewed certificate stays selected, and Postfix/Dovecot settings and
  certificate evidence are preserved" (Dovecot için denetim `systemctl status
  dovecot`).

**Bağımsız yenilemeye zaten kayıtlı bir sunucu.** Yenileme yardımcısı
kaydolduğu yardımcıdır ve bu cümleleri yazmaz; Ubuntu'da, Postfix yeniden
yüklenmediği hâlde bir yenilemeyi etkinleştirildi diye kaydedebilir. Yardımcı
daha yenisine taşınabilene kadar (tasarlandı, uygulanmadı; dayanıklılık
sözleşmesi) sahip bir yenilemeden sonra sunucuda şunu karşılaştırır:

    openssl s_client -connect localhost:465 </dev/null 2>/dev/null | openssl x509 -noout -fingerprint -sha256
    openssl x509 -noout -fingerprint -sha256 -in /etc/ssl/celikpanel/_mail/host/current/fullchain.pem

İlk satır Postfix'in sunduğu sertifika, ikincisi kurulu olandır. Farklıysa
`sudo postfix reload` Postfix'in onu almasını sağlar; alamıyorsa Postfix'in
neye itiraz ettiğini yazar. İki satır da yalnız okur.

**Ekranda (2026-10-10).** Her bileşenin sayfası (`ServiceShell`;
`ComponentDetail` genel sayfası dahil) ve bileşen listesi (`ServiceList`)
yanıtı, kapatılana ya da başka bir işlem yapılana dek içeriğin üstünde, sayfada
tutar: komutu ayrı gösterilen cümle, `services.action.said` altında hizmetin
satırı, hizmeti başka bir birim çalıştırıyorsa `services.action.ownerUnit` ve
Kapat. Doğrulanmış hata hata yüzeyinde, bilinmeyen sonuç dikkat yüzeyinde
durur. İşlem durumu değiştirmiş olabileceği için durum altında yeniden okunur.
Önceden ikisi de beş saniyede kaybolan balonlardı. Hiç yanıt almayan işlem de
artık kırmızı bir balon değildir.

**Henüz gösterilmeyen.** Paneldeki posta sertifikası durumu açık bir
yenilemenin nedenini göstermez; neden yardımcının günlüğünde ve Agent'ın
kaydındadır.

### Bir değişiklik bir kez gönderilir ve bir kez yanıtlanır: istek kimliği retleri (2026-10-10)

Bileşen testleriyle kaynak durumu; kurulu sunucu ve gerçek sistem denemesi yok.
Bkz. D-029 ve aynı tarihli dayanıklılık sözleşmesi kaydı. Durum değiştiren sekiz
rota artık bir isteği, kaç kez gelirse gelsin, bir kez çalıştırır; bunlar, yanıt
değişikliğin kendi sonucu olmadığında ekranın gösterdiği cümlelerdir.

**Aşağıdaki her durumda kim işlem yapar.** Ekrandaki kişi. Hiçbir şey
kendiliğinden yeniden gönderilmez ya da çalıştırılmaz; hiçbir şeyi iki kez
değiştirmeyen tek istisna: kaybolan bir yanıttan sonra sayfa aynı yanıtı aynı
kimlikle bir kez daha ister ve sunucu onu ilk çalışmadan yanıtlar.

**İş nasıl sürer.** Sayfayı yeniden yüklemek yalnızca okur. Yeniden yüklemeden
sonra yeniden yapılan değişiklik, yeni kimlikli yeni bir istektir.

**Metinler.** Anahtarlar kabuk kataloğundadır (`web/src/i18n/en.ts`,
`web/src/i18n/tr.ts`), çünkü her ekran bunları alabilir. Sunucunun her kod için
kendi İngilizce mesajı, API'yi doğrudan okuyanlar için aynı cümledir.

- *Sayfa Panel'den eski (herhangi bir değişiklikten önce reddedilir; `428`).*
  - `err.REQUEST_ID_REQUIRED`:
    - EN: "This page was opened before CelikPanel was updated, so the server
      did not accept the change and nothing was changed. Reload the page, then
      make the change again."
    - TR: "Bu sayfa CelikPanel güncellenmeden önce açılmış; bu yüzden sunucu
      değişikliği kabul etmedi ve hiçbir şey değiştirilmedi. Sayfayı yeniden
      yükleyin, sonra değişikliği yeniden yapın."
  - Sunucunun mesajı, sayfa olmayan bir istemci için şunu ekler: "(A client
    that is not the CelikPanel page sends the header X-CelikPanel-Request-Id:
    32 lowercase hexadecimal characters, a new value for each action.)"
- *Kimlik başka bir şey için zaten kullanılmış (herhangi bir değişiklikten önce
  reddedilir; `409`).*
  - `err.REQUEST_ID_REUSED`:
    - EN: "This change was sent with an identifier the server already used for
      a different change, so it was not carried out. Reload the page, then make
      the change again."
    - TR: "Bu değişiklik, sunucunun başka bir değişiklik için zaten kullandığı
      bir kimlikle gönderildi; bu yüzden uygulanmadı. Sayfayı yeniden yükleyin,
      sonra değişikliği yeniden yapın."
- *İlk geliş hâlâ sürüyor (bekleme; `409`).*
  - `err.REQUEST_IN_PROGRESS`:
    - EN: "This change is still running on the server. It was not started a
      second time. Wait a little, then reload the page to see the result; do
      not send it again."
    - TR: "Bu değişiklik sunucuda hâlâ sürüyor. İkinci kez başlatılmadı. Biraz
      bekleyin, sonra sonucu görmek için sayfayı yeniden yükleyin; değişikliği
      yeniden göndermeyin."
- *Değişiklik sürerken Panel durdu (bilinmeyen sonuç; `409`).*
  - `err.REQUEST_OUTCOME_UNKNOWN`:
    - EN: "CelikPanel restarted or failed while this change was running, so it
      is not known whether the change was completed. It will not be run again
      by itself. Reload the page and check the current state; make the change
      again only if it is missing."
    - TR: "CelikPanel bu değişiklik sürerken yeniden başladı ya da hata verdi;
      bu yüzden değişikliğin tamamlanıp tamamlanmadığı bilinmiyor.
      Kendiliğinden yeniden çalıştırılmayacak. Sayfayı yeniden yükleyip mevcut
      durumu kontrol edin; değişikliği yalnızca eksikse yeniden yapın."
- *Değişiklik yapıldı; tek seferlik sonucu saklanmıyor (bilinen sonuç; `409`).*
  - `err.REQUEST_COMPLETED_RESULT_NOT_RETAINED`:
    - EN: "This change was already made; it was not made a second time. Its
      result was shown only once and is not kept. Reload the page to see the
      current state; if you still need what was shown once (a password or a
      configuration file), create a new one."
    - TR: "Bu değişiklik zaten yapıldı; ikinci kez yapılmadı. Sonucu yalnızca
      bir kez gösterildi ve saklanmıyor. Mevcut durumu görmek için sayfayı
      yeniden yükleyin; bir kez gösterilene (parola ya da yapılandırma dosyası)
      hâlâ ihtiyacınız varsa yenisini oluşturun."
  - `err.REQUEST_COMPLETED_RESULT_NOT_RETAINED.failed` (ilk deneme hatayla bitti
    ve o yanıt saklanmıyor; ayrıntısı kalmamış doğrulanmış bir hata):
    - EN: "This change already ended with an error, and that answer is not
      kept; it was not tried a second time. Reload the page and check the
      current state; make the change again only if it is missing."
    - TR: "Bu değişiklik daha önce hatayla sonuçlandı ve o yanıt saklanmıyor;
      ikinci kez denenmedi. Sayfayı yeniden yükleyip mevcut durumu kontrol
      edin; değişikliği yalnızca eksikse yeniden yapın."
  - Bir veritabanı sunucusunun kendi hesabında ekran, bu ikisinden ilkini olduğu
    gibi, başarı olarak ele alır: o yanıt parola taşımaz (parola "Parolayı
    göster" ile okunur); yani eksik bir şey yoktur.
- *Aynı alan adının başka bir geri yüklemesi sürüyor (herhangi bir değişiklikten
  önce reddedilir; `409`).*
  - `err.BACKUP_RESTORE_IN_PROGRESS`:
    - EN: "Another restore of this domain is still running, so this one was not
      started and changed nothing. Wait for it to finish and check the site;
      restore again only if it is still needed."
    - TR: "Bu alan adının başka bir geri yüklemesi hâlâ sürüyor; bu yüzden bu
      geri yükleme başlatılmadı ve hiçbir şeyi değiştirmedi. Bitmesini bekleyip
      siteyi kontrol edin; yalnızca hâlâ gerekiyorsa yeniden geri yükleyin."
- *cPanel içe aktarımı: sonuç, ikinci sormadan sonra da bilinmiyor (bilinmeyen
  sonuç). Değişen metin; anahtar `web/src/i18n/screens` içinde.*
  - `import.unknown.body`:
    - EN: "This page did not get the result of the import: the answer from the
      server did not arrive, and asking once more for it did not bring the
      result either. The import may have run completely, in part or not at
      all, or may still be running. Asking again never starts it a second
      time, and starting it again is not offered until you have checked.
      Check whether {domain} is on this server now; checking only reads."
    - TR: "Bu sayfa içe aktarımın sonucunu alamadı: sunucunun yanıtı ulaşmadı ve
      yanıt bir kez daha istendiğinde de sonuç gelmedi. İçe aktarım tamamen,
      kısmen çalışmış ya da hiç çalışmamış olabilir; hâlâ sürüyor da olabilir.
      Yeniden sormak onu ikinci kez başlatmaz; siz kontrol edene dek yeniden
      başlatma da sunulmaz. {domain} alan adının şu an bu sunucuda olup
      olmadığını kontrol edin; kontrol yalnız okur."
  - Yalnızca kontrol alan adını bulamadığında sunulan "İçe aktarımı yeniden
    başlat", artık aynı isteği aynı kimlikle gönderir: sunucu onu, varsa ilk
    çalışmadan yanıtlar; yalnızca hiç ulaşmadıysa çalıştırır.

**Sonucu bilinmeyen değişiklik için tek davranış (dördüncü partiyle
birleştirildi, 2026-10-10).** İstek kimliği ile dördüncü partinin yiten yanıt
ele alışı (yukarıdaki 2026-10-09 kaydı) yan yana yazılmıştı. Birlikte
şöyledirler.

- *Yiten yanıtın ne olduğu* tek yerde tanımlıdır
  (`web/src/lib/requestIdentity.ts` içindeki `answerWasLost`): hiç yanıt yok,
  ya da durum kodu 408, 429, 502, 503 ya da 504 olan ve JSON olmayan bir yanıt;
  bu, Panel'in yerine konuşan bir geçittir. Panel'in kendi reddi, durum kodu
  bunlardan biri olsa da JSON'dur (ulaşılamayan Agent, cümlesi olan bir
  502'dir); o yanıtın kendisidir ve gösterilir. Birleştirmeden önce yakalayıcı
  onu da yeniden soruyordu; yanıtı hiç saklanmayan iki rotada ekran o zaman
  Panel'in cümlesi yerine "daha önce hatayla sonuçlandı ve o yanıt saklanmıyor"
  cümlesini gösteriyordu.
- *Sekiz rotada* yakalayıcı 1,5 saniye sonra aynı kimlikle bir kez daha sorar.
  O yanıtlanırsa ekran değişikliğin kendi sonucunu gösterir, başka bir şey
  göstermez.
- *O da yanıtlanmazsa*, ya da Panel `REQUEST_OUTCOME_UNKNOWN` ya da
  `REQUEST_IN_PROGRESS` yanıtlarsa sonuç bilinmiyordur ve sekiz ekranın hepsi,
  dördüncü partinin kimliksiz bir değişiklik için yaptığını yapar: dikkat
  yüzeyinde yerinde duran bir bildirim, değişikliğin etkilediği şeyin yeniden
  okunması (yalnız okuma) ve o okuma yanıtlanana dek değiştiren ya da kaldıran
  her denetimin kapalı kalması. Bunun hiçbiri balon değildir ve hiçbiri hata
  olarak çizilmez.
- *Bildirim hangisinin olduğunu söyler.* Kimliksiz bir değişiklikte hâlâ hiçbir
  şeyin ikinci kez gönderilmediğini söyler (`common.resultUnknown*`,
  değişmedi). Sekizden biri için bunu asla söylemez. İki cümlesi vardır: ne
  olduğu, sonra yeniden okunan durumun ne gösterdiği. O durum değişikliği
  gösterdiğinde tek cümle kalır ve onu gönderen form kapatılır.
- *O okumayla yapıldığı görülen, ama sonucu kimseye gösterilmemiş değişiklik*
  (bir VPN cihazı; yeni kullanıcılı bir veritabanı) yalnız "yapıldı" diye
  değil, aşağıdaki yalnız-durum yanıtının cümlesiyle söylenir.

**O bildirimin metinleri.** Kabuk kataloğu.

- *Ne oldu.*
  - `common.lostAsked`:
    - EN: "No answer arrived for this change, and asking the server once more
      for the same answer brought none either, so it is not known whether the
      change was made. Asking again never makes the change a second time."
    - TR: "Bu değişikliğin yanıtı ulaşmadı; sunucudan aynı yanıt bir kez daha
      istendiğinde de gelmedi. Bu yüzden değişikliğin yapılıp yapılmadığı
      bilinmiyor. Yeniden sormak değişikliği asla ikinci kez yapmaz."
  - `common.lostInterrupted`:
    - EN: "CelikPanel restarted or failed while this change was running, so it
      is not known whether the change was completed. It will not be run again
      by itself."
    - TR: "CelikPanel bu değişiklik sürerken yeniden başladı ya da hata verdi;
      bu yüzden değişikliğin tamamlanıp tamamlanmadığı bilinmiyor.
      Kendiliğinden yeniden çalıştırılmayacak."
  - `common.lostRunning`:
    - EN: "This change is still running on the server, so its result is not
      known yet. It was not started a second time."
    - TR: "Bu değişiklik sunucuda hâlâ sürüyor; bu yüzden sonucu henüz
      bilinmiyor. İkinci kez başlatılmadı."

- *Yeniden okunan durum ne gösteriyor.*
  - `common.lostStateReading`:
    - EN: "What is shown here is being read again. Controls that change or
      remove something stay off until it has been read."
    - TR: "Burada gösterilen yeniden okunuyor. Bir şeyi değiştiren ya da
      kaldıran denetimler, okuma bitene dek kapalı kalır."
  - `common.lostStateRead`:
    - EN: "What is shown here was read again at {time}. Check it before making
      the change again; if the change may still be running, check again in a
      little while."
    - TR: "Burada gösterilen, saat {time} itibarıyla yeniden okundu.
      Değişikliği yeniden yapmadan önce ona bakın; değişiklik hâlâ sürüyor
      olabilirse biraz sonra tekrar kontrol edin."
  - `common.lostStateUnread`:
    - EN: "The current state could not be read again, so controls that change
      or remove something stay off. Check again."
    - TR: "Güncel durum yeniden okunamadı; bu yüzden bir şeyi değiştiren ya da
      kaldıran denetimler kapalı kalıyor. Tekrar kontrol edin."
  - `common.lostStateNotMade`:
    - EN: "What was read again at {time} does not show the change, so it is not
      known to have been made. What you entered is still here. If the server is
      still working on it, the change can appear later: check again before
      sending it a second time."
    - TR: "Saat {time} itibarıyla yeniden okunan durum değişikliği göstermiyor;
      bu yüzden yapıldığı bilinmiyor. Girdikleriniz hâlâ burada. Sunucu hâlâ
      üzerinde çalışıyorsa değişiklik sonradan görünebilir: ikinci kez
      göndermeden önce tekrar kontrol edin."
  - `common.lostStateMade`:
    - EN: "The answer to this change did not reach this page, but what was read
      again at {time} shows the change, so it was made. Nothing needs to be
      sent again."
    - TR: "Bu değişikliğin yanıtı bu sayfaya ulaşmadı; ancak saat {time}
      itibarıyla yeniden okunan durum değişikliği gösteriyor, yani yapıldı.
      Hiçbir şeyin yeniden gönderilmesi gerekmiyor."

**Yapılmış, ama tek seferlik sonucu saklanmayan değişiklik (gerekçesiz `409
REQUEST_COMPLETED_RESULT_NOT_RETAINED`).** Kişi kapatana dek dikkat yüzeyinde,
yerinde söylenir; yapılan şey orada olsun diye liste yeniden okunur.

- *VPN cihazı.*
  - `vpn.configNotShown`:
    - EN: "The device {name} was added; it was not added a second time. Its
      configuration did not reach this page, and a configuration is shown only
      once and is not stored, so it cannot be shown again. If {name} is in the
      list below, remove it; then add the device again to get a new
      configuration."
    - TR: "{name} cihazı eklendi; ikinci kez eklenmedi. Yapılandırması bu
      sayfaya ulaşmadı; yapılandırma yalnızca bir kez gösterilir ve saklanmaz,
      bu yüzden yeniden gösterilemez. {name} aşağıdaki listedeyse onu kaldırın;
      sonra yeni bir yapılandırma almak için cihazı yeniden ekleyin."

- *Veritabanı sunucusunda, yeni kullanıcılı veritabanı.*
  - `databases.passwordNotShown`:
    - EN: "The database {name} was created; it was not created a second time.
      The answer that carried the password of its user {user} did not reach
      this page and is not kept, so the password cannot be shown again. It is
      the password you entered in the form. If you no longer have it, set a new
      password for {user} on the database server itself; this page has no
      control for that yet."
    - TR: "{name} veritabanı oluşturuldu; ikinci kez oluşturulmadı. {user}
      kullanıcısının parolasını taşıyan yanıt bu sayfaya ulaşmadı ve
      saklanmıyor; bu yüzden parola yeniden gösterilemez. Parola, formda
      girdiğiniz paroladır. Artık elinizde değilse {user} için veritabanı
      sunucusunun kendisinde yeni bir parola belirleyin; bu sayfada bunun için
      henüz bir denetim yok."
  - Panel'de bir veritabanı kullanıcısının parolasını belirleyen bir denetim
    yoktur; cümle bunu söyler. D-029 "üretilen veritabanı parolası yeniden
    belirlenir" sonucunu sayar; bunun denetimi yapılmadı.

- *Panel'in bir veritabanı motorundaki kendi hesabı:* yukarıdaki gibi, olduğu
  başarı.
- *`failed` gerekçesiyle:* yukarıdaki gibi
  `err.REQUEST_COMPLETED_RESULT_NOT_RETAINED.failed`.

**İçe aktarım sayfası** alan adı kontrolüyle birlikte kendi bildirimini korur.
Gövdesi hangisinin olduğunu söyler: ikinci soru da yanıtsız kaldığında
`import.unknown.body` (yukarıda), ayrıca

- `import.unknown.bodyRunning`:
  - EN: "The import is still running on the server, so this page does not have
    its result yet. It was not started a second time. Asking again never starts
    it a second time, and starting it again is not offered until you have
    checked. Wait a little, then check whether {domain} is on this server now;
    checking only reads."
  - TR: "İçe aktarım sunucuda hâlâ sürüyor; bu yüzden bu sayfa sonucunu henüz
    alamadı. İkinci kez başlatılmadı. Yeniden sormak onu ikinci kez başlatmaz;
    siz kontrol edene dek yeniden başlatma da sunulmaz. Biraz bekleyin, sonra
    {domain} alan adının şu an bu sunucuda olup olmadığını kontrol edin;
    kontrol yalnız okur."
- `import.unknown.bodyInterrupted`:
  - EN: "CelikPanel restarted or failed while the import was running, so it is
    not known whether it ran completely, in part or not at all. It will not be
    run again by itself, and starting it again is not offered until you have
    checked. Check whether {domain} is on this server now; checking only
    reads."
  - TR: "CelikPanel içe aktarım sürerken yeniden başladı ya da hata verdi; bu
    yüzden içe aktarımın tamamen mi, kısmen mi çalıştığı, yoksa hiç çalışmadığı
    bilinmiyor. Kendiliğinden yeniden çalıştırılmayacak; siz kontrol edene dek
    yeniden başlatma da sunulmaz. {domain} alan adının şu an bu sunucuda olup
    olmadığını kontrol edin; kontrol yalnız okur."

`REQUEST_OUTCOME_UNKNOWN` yanıtından sonraki başlatma yeni bir istektir; öteki
iki durumda aynı istek yeniden sorulur.

**Sekizinin her biri nerede çizilir.** Yedek ve geri yükleme: alan adının
Yedekler paneli (`DomainBackupManager`). Sertifika: SSL/TLS sekmesi
(`DomainSSLSettings`); sertifika yeniden okunur ve o sırada sekmenin
denetimleri kapalıdır. Alan adının veritabanı: listeye veritabanını adlandırıp
adlandırmadığını soran `DomainDatabaseManager`. Sunucudaki veritabanı: açıkken
pencere (`AddDatabaseModalV2`), sonrasında Veritabanları sayfası; iki listeye
de sorar. Motor hesabı: şeridi (`DatabaseAccountStrip`). VPN cihazı: cihazlara
onu adlandırıp adlandırmadıklarını soran Cihazlar sekmesi (`VPNPage`). İçe
aktarım: `ImportPage`.

**Güncellemeden önce açılmış sayfa (`428`).** Eski kodu çalıştırır: başlık
göndermez ve kod için girdisi yoktur; bu yüzden sunucunun yeniden yüklemeyle
biten İngilizce cümlesini gösterir. `err.REQUEST_ID_REQUIRED` girdisi, güncel
sayfanın bu kodu alırsa göstereceği metindir. Yanıt bir rettir, bilinmeyen
sonuç değildir; hiçbir şey değiştirilmemiştir. Sayfayı yeniden yükleyen bir
düğme yoktur; bunu cümle ister.

**Sınırlar.** Sunucudaki veritabanı penceresi ve alan adının veritabanı formu,
bu bildirimler dışında, eskisi gibi yalnız İngilizcedir. Kendi sözü olmayan bir
ret, kodunun girdisi varsa katalogdan, yoksa sunucunun cümlesiyle gösterilir.
Korumanın sözleşmesini tutan yerel bir sahte sunucuya karşı gerçek bir
Chrome'da incelendi (dayanıklılık sözleşmesi, bu tarihli kayıt); gerçek bir
Panel'de değil.

### İkinci gerçek sistem ölçümünden sonra: başarısız yeniden yükleme yalnızca doğrulananı söyler, içe aktarım neyi aktardığını söyler, sertifika hatası türünü söyler (2026-10-11)

Bileşen testleriyle kaynak durumu; gerçek hizmetlerde yeniden koşu bekliyor ve
kurulu bir sunucuda hiçbir şey gözlenmedi. Neyin ölçüldüğü ve neyin değiştiği
için aynı tarihli dayanıklılık sözleşmesi kaydına bakın. Bu kayıt cümleleri
tutar.

**Metinlerin izlediği kural.** Bir cümle, bir hizmetin hangi ayarlarla
çalıştığını yalnızca hizmete sorulduğunda söyler. Birimin başarısız diye
bildirdiği bir yeniden yükleme bu konuda tek başına hiçbir şey söylemez: komut
başarısız olmadan önce hizmete sinyal göndermiş olabilir. Çalışmayan bir hizmet
başarısız bir yeniden yükleme değil, eksik bir önkoşuldur. Her adımı bitmiş bir
içe aktarım ya tamdır ya da doğrulanmış kısmi bir sonuçtur; asla "beklemede"
değildir. Sertifika çıkarmayan bir istek, hatanın türünü yalnızca certbot'un
kendi çıktısı onu söylediğinde adlandırır.

**Yerini alan.** 2026-10-10 kaydında yazılı `err.SERVICE_ACTION_FAILED.reload`
cümlesi ve API'nin `reload` gerekçesinin cümlesi ("... önceki ayarlarıyla
çalışmayı sürdürüyor") artık gösterilmez. Aşağıdakiler gösterilir.

**Başarısız bir yeniden yükleme (`POST /api/v1/service/action`).**

- `502 SERVICE_ACTION_FAILED`, reason `reload`
  API: "The service reported that the reload failed. CelikPanel cannot read
  from this service which settings it is running with now, so it says neither
  that it kept the settings it had nor that it took the files on disk. The
  server owner runs the command shown to read the service's own answer,
  corrects what it names, and then repeats this action here; nothing repeats it
  automatically."
- `err.SERVICE_ACTION_FAILED.reload`
  EN: "{unit} reported that the reload failed. CelikPanel cannot read from
  {unit} which settings it is running with now, so this page says neither that
  it kept the settings it had nor that it took the files on disk. On the
  server, run {command} to see why, correct it, then repeat the action here."
  TR: "{unit} yeniden yüklemenin başarısız olduğunu bildirdi. CelikPanel,
  {unit} hizmetinin şu an hangi ayarlarla çalıştığını ondan okuyamıyor; bu
  yüzden bu sayfa ne önceki ayarlarını koruduğunu ne de diskteki dosyaları
  aldığını söylüyor. Sunucuda {command} komutunu çalıştırıp nedenini görün,
  düzeltin, sonra işlemi burada yineleyin."
- `502 SERVICE_ACTION_FAILED`, reason `reload_reread` (PostgreSQL)
  API: "The unit reported the reload as failed, but PostgreSQL itself re-read
  its configuration files after it: the settings in the files on disk are in
  effect now, except those that need a restart. A step of the unit's own reload
  command failed after the server had been signalled. The server owner runs the
  command shown to see which step, and corrects it so that the next reload is
  reported as it went; the reload does not need to be repeated for these
  settings."
- `err.SERVICE_ACTION_FAILED.reload_reread`
  EN: "The reload of {unit} was reported as failed, but PostgreSQL itself
  re-read its configuration files after it: the settings in the files on disk
  are in effect now, except those that need a restart. A step of the unit’s own
  reload command failed after the server had been signalled. On the server, run
  {command} to see which step, and correct it so that the next reload is
  reported as it went. The reload does not need to be repeated for these
  settings."
  TR: "{unit} için yeniden yükleme başarısız diye bildirildi, ancak PostgreSQL
  yapılandırma dosyalarını bundan sonra kendisi yeniden okudu: diskteki
  dosyalardaki ayarlar, yeniden başlatma gerektirenler dışında, şu an
  yürürlükte. Birimin kendi yeniden yükleme komutunun bir adımı, sunucuya
  sinyal gönderildikten sonra başarısız oldu. Sunucuda {command} komutunu
  çalıştırıp hangi adım olduğunu görün ve sonraki yeniden yüklemenin olduğu
  gibi bildirilmesi için düzeltin. Bu ayarlar için yeniden yüklemeyi
  yinelemeniz gerekmez."
- `502 SERVICE_ACTION_FAILED`, reason `reload_not_reread` (PostgreSQL)
  API: "The reload failed and PostgreSQL did not re-read its configuration
  files: it is running with the settings it had before. The server owner runs
  the command shown to read the service's own answer, corrects what it names,
  and then repeats this action here; nothing repeats it automatically."
- `err.SERVICE_ACTION_FAILED.reload_not_reread`
  EN: "The reload of {unit} failed and PostgreSQL did not re-read its
  configuration files: it is running with the settings it had before. On the
  server, run {command} to see why, correct it, then repeat the action here."
  TR: "{unit} için yeniden yükleme başarısız oldu ve PostgreSQL yapılandırma
  dosyalarını yeniden okumadı: önceki ayarlarıyla çalışıyor. Sunucuda {command}
  komutunu çalıştırıp nedenini görün, düzeltin, sonra işlemi burada yineleyin."
- `409 SERVICE_ACTION_FAILED`, reason `not_running`
  API: "The service is not running, so there was nothing to reload and nothing
  was changed. If it should run, the server owner starts it with Start on this
  page; it reads its configuration files when it starts."
- `err.SERVICE_ACTION_FAILED.not_running`
  EN: "{unit} is not running, so there was nothing to reload and nothing was
  changed. If it should run, use Start here; it reads its configuration files
  when it starts. To see its state on the server, run {command}."
  TR: "{unit} çalışmıyor; bu yüzden yeniden yüklenecek bir şey yoktu ve hiçbir
  şey değiştirilmedi. Çalışması gerekiyorsa burada Başlat’ı kullanın; başlarken
  yapılandırma dosyalarını okur. Sunucudaki durumunu görmek için {command}
  komutunu çalıştırın."

**cPanel içe aktarımı (`POST /api/v1/import/cpanel/inspect`, `.../apply`).**

- `200`, `status: partial`, `code: IMPORT_PARTIAL`, field `message`
  API: "The import ended with a part of the archive not imported, and it does
  not continue by itself. Imported: {imported}. Not imported: {not imported}.
  The domain {domain} was created and is kept; it is left marked as not
  finished. The reason of each part that was not imported is in its step below.
  The server owner either adds the missing parts by hand on the domain's own
  pages, or removes {domain} on the Domains page, corrects what the step names
  and imports the archive again; an import into a domain that already exists is
  refused, so nothing is imported twice."
- `502 IMPORT_SITE_NOT_CREATED`
  API: "The import did not start: the site for this domain could not be created
  on this server, so no file, mailbox, DNS record or database of the archive
  was imported. Whether a part of the new site itself was left behind is not
  known from this answer: open Domains to see whether the domain is listed. The
  server owner reads the step that failed on the server with sudo journalctl -u
  celikpanel-agent, corrects it, and starts the import again; nothing starts it
  again automatically."
- step `mail:<address>`, field `detail`
  API: "not imported: the archive holds no password for this mailbox"
- `import.mailPasswords.all`
  EN: "Each of these mailboxes has a password in the archive, and the import
  keeps it. The password itself is never shown."
  TR: "Bu posta kutularının her birinin arşivde bir parolası var ve içe aktarım
  onu korur. Parolanın kendisi hiçbir zaman gösterilmez."
- `import.mailPasswords.some`
  EN: "{kept} of {total} mailboxes have a password in the archive, and the
  import keeps it. The password itself is never shown. The archive holds no
  password for {missing}, so the import does not create them: create them on
  the domain’s mail page afterwards, with a new password."
  TR: "{total} posta kutusundan {kept} tanesinin arşivde parolası var ve içe
  aktarım onu korur. Parolanın kendisi hiçbir zaman gösterilmez. Arşivde
  şunların parolası yok, bu yüzden içe aktarım onları oluşturmaz: {missing}.
  Bunları sonradan alan adının posta sayfasında yeni bir parolayla oluşturun."
- `import.inspectUnreadable`
  EN: "The server’s answer about the archive could not be read, so there is no
  preview. Inspecting only reads the archive; nothing was changed. Try again."
  TR: "Sunucunun arşivle ilgili yanıtı okunamadı; bu yüzden önizleme yok.
  İnceleme arşivi yalnız okur; hiçbir şey değiştirilmedi. Tekrar deneyin."
- `import.result.complete`
  EN: "Every part you chose was imported, and {domain} is in service."
  TR: "Seçtiğiniz her parça içe aktarıldı ve {domain} hizmette."
- `import.partial.title`
  EN: "{domain} was imported in part"
  TR: "{domain} kısmen içe aktarıldı"
- `import.partial.body`
  EN: "The import has ended and does not continue by itself. The parts listed
  as not imported are missing; the others are on this server. {domain} was
  created and is kept, marked as not finished."
  TR: "İçe aktarım bitti ve kendiliğinden sürmez. İçe aktarılmadı diye
  listelenen parçalar eksik; diğerleri bu sunucuda. {domain} oluşturuldu ve
  korunuyor; tamamlanmadı olarak işaretli."
- `import.partial.unfinished`
  EN: "Every part was imported, but {domain} could not be marked as finished.
  The import has ended and does not continue by itself."
  TR: "Her parça içe aktarıldı, ancak {domain} tamamlandı olarak
  işaretlenemedi. İçe aktarım bitti ve kendiliğinden sürmez."
- `import.partial.imported`
  EN: "Imported"
  TR: "İçe aktarıldı"
- `import.partial.notImported`
  EN: "Not imported"
  TR: "İçe aktarılmadı"
- `import.partial.next`
  EN: "To finish, either add the missing parts by hand on the pages of
  {domain}, or remove {domain} on the Domains page, correct what each step
  below names, and import the archive again. An import into a domain that
  already exists is refused, so nothing is imported twice."
  TR: "Tamamlamak için ya eksik parçaları {domain} alan adının sayfalarında
  elle ekleyin ya da {domain} alan adını Alan Adları sayfasında kaldırın,
  aşağıdaki her adımın adını verdiği şeyi düzeltin ve arşivi yeniden içe
  aktarın. Zaten var olan bir alan adına içe aktarım reddedilir; bu yüzden
  hiçbir şey iki kez içe aktarılmaz."
- `import.partial.domains`
  EN: "Open Domains"
  TR: "Alan adlarını aç"
- `import.stepsTitle`
  EN: "Each step"
  TR: "Adım adım"
- `import.step.done`
  EN: "Imported"
  TR: "İçe aktarıldı"
- `import.step.notDone`
  EN: "Not imported"
  TR: "İçe aktarılmadı"
- `import.part.domain`
  EN: "Domain and site"
  TR: "Alan adı ve site"
- `import.part.files`
  EN: "Website files"
  TR: "Site dosyaları"
- `import.part.mail`
  EN: "Mail accounts"
  TR: "Posta hesapları"
- `import.part.mailbox`
  EN: "Mailbox {name}"
  TR: "{name} posta kutusu"
- `import.part.forwarders`
  EN: "Forwarders"
  TR: "Yönlendirmeler"
- `import.part.forwarder`
  EN: "Forwarder {name}"
  TR: "{name} yönlendirmesi"
- `import.part.dns`
  EN: "DNS records"
  TR: "DNS kayıtları"
- `import.part.databases`
  EN: "Databases"
  TR: "Veritabanları"
- `import.part.database`
  EN: "Database {name}"
  TR: "{name} veritabanı"
- `import.part.finalize`
  EN: "Marking the domain as finished"
  TR: "Alan adını tamamlandı olarak işaretleme"
- `import.detail.noPassword`
  EN: "Not imported: the archive holds no password for this mailbox. Create it
  on the domain’s mail page with a new password."
  TR: "İçe aktarılmadı: arşivde bu posta kutusunun parolası yok. Onu alan
  adının posta sayfasında yeni bir parolayla oluşturun."
- `import.siteNotCreated`
  EN: "The import did not start: the site for this domain could not be created
  on this server, so no file, mailbox, DNS record or database of the archive
  was imported. Whether a part of the new site itself was left behind is not
  known here: open Domains to see whether the domain is listed. On the server,
  sudo journalctl -u celikpanel-agent shows the step that failed; correct it,
  then start the import again. Nothing starts it again automatically."
  TR: "İçe aktarım başlamadı: bu alan adının sitesi bu sunucuda oluşturulamadı;
  bu yüzden arşivden hiçbir dosya, posta kutusu, DNS kaydı ya da veritabanı içe
  aktarılmadı. Yeni sitenin kendisinden bir parçanın geride kalıp kalmadığı
  burada bilinmiyor: alan adının listede olup olmadığını görmek için Alan
  Adları sayfasını açın. Sunucuda sudo journalctl -u celikpanel-agent komutu
  başarısız olan adımı gösterir; onu düzeltin, sonra içe aktarımı yeniden
  başlatın. Hiçbir şey onu kendiliğinden yeniden başlatmaz."

**certbot'un yerine getirmediği sertifika isteği (`POST /api/v1/domains/{id}/ssl/letsencrypt`).**

- `502 CERTIFICATE_ISSUE_FAILED`, reason `authority_unreachable`
  API: "No certificate was issued: this server could not reach the certificate
  authority, so nothing was asked of it. The server administrator checks that
  this server can open HTTPS connections to the internet (name resolution,
  outbound port 443, the system clock), then requests the certificate here
  again."
- `502 CERTIFICATE_ISSUE_FAILED`, reason `validation`
  API: "No certificate was issued: the certificate authority could not confirm
  that one of the site's names points to this server. Point each name of the
  site to this server in the domain's DNS records and wait until public DNS
  shows it; if they already point here, the server administrator checks that
  port 80 is open from the internet. Then request the certificate here again."
- `502 CERTIFICATE_ISSUE_FAILED`, reason `rate_limited`
  API: "No certificate was issued: the certificate authority refused for now
  because one of its request limits was reached. A request before the limit
  resets is refused the same way and counts against it; request the
  certificate here again later."
- `502 CERTIFICATE_ISSUE_FAILED`, reason `account_unknown`
  API: "No certificate was issued: certbot's account at this certificate
  authority cannot be used (the authority no longer knows it, or certbot holds
  more than one for it and cannot choose). The server administrator puts
  certbot's account for this authority right on the server, then requests the
  certificate here again."
- `502 CERTIFICATE_ISSUE_FAILED`, reason `timeout`
  API: "No certificate was issued: the request to the certificate authority did
  not finish in time and was stopped; why is not known. Request the
  certificate here again later; if it stops the same way, the server
  administrator reads certbot's record on the server."
- `502 CERTIFICATE_ISSUE_FAILED`, reason `tool`
  API: "No certificate was issued, and the reason could not be established from
  certbot's answer. Request the certificate here again later; if it fails the
  same way, the server administrator reads certbot's record on the server."
- `409 CERTIFICATE_ISSUE_FAILED`, reason `issued_check`, check `untrusted`
  API: "The certificate authority issued a certificate, but this server does not
  trust the authority's certificate chain, so CelikPanel did not install it
  and removed it again. The server administrator updates this server's trusted
  certificate authorities (the ca-certificates package), then requests the
  certificate here again."
- `409 CERTIFICATE_ISSUE_FAILED`, reason `issued_check`, check `names`
  API: "The certificate authority issued a certificate that does not carry
  exactly the names that were asked for, so CelikPanel did not install it and
  removed it again. Request the certificate here again; if it happens again,
  the server administrator reads the Panel's log (sudo journalctl -u
  celikpanel-panel), which names the difference."
- `409 CERTIFICATE_ISSUE_FAILED`, reason `issued_check`, check `unusable`
  API: "The certificate authority issued a certificate, but it did not pass
  CelikPanel's check before use, so CelikPanel did not install it and removed
  it again. Request the certificate here again; if it happens again, the
  server administrator reads the Panel's log (sudo journalctl -u celikpanel-panel),
  which names the check."
- ardından, sitenin önceden sertifikası varsa
  API: "The certificate this site already had is still in place and keeps
  serving."
- ya da yoksa
  API: "The site has no certificate from this request and is served as before."
- ve her zaman en sonda
  API: "Nothing asks again automatically."
- `vars`: `domain`, `kept` (`previous` ya da `none`), `check` (`issued_check`
  nedeninde); yalnız yöneticiye `detail` (certbot'un ya da denetimin kendi
  satırı) ve `record` (`/var/log/letsencrypt/letsencrypt.log`, certbot'un
  kaydını tuttuğu dosya). Sayfa tek yol gösterme kutusunu çizer (alpha.134
  laboratuvarı): başlık `kept`'e göre, neden, okuyanın rolüne göre kim yapar
  (yöneticinin sayfasında yönetici yapar; müşteri ya da bayiye kendi
  yapabileceği ya da yöneticiye başvurması söylenir) ve sonraki adım; iki
  yönetici satırı kapalı teknik ayrıntıdır. Başarılı bir istekten sonra
  `previous_certificate` (yalnız yönetici) sitenin önceki sertifikasından
  neyin korunduğunu söyler (`certcover.previousKept.*`).
- `ssl.issueFailure.said`
  EN: "certbot reported: {detail}"
  TR: "certbot’un bildirdiği: {detail}"
- `ssl.issueFailure.checkSaid`
  EN: "The check reported: {detail}"
  TR: "Denetimin bildirdiği: {detail}"
- `ssl.issueFailure.record`
  EN: "certbot keeps its record of each run in {record} on this server."
  TR: "certbot her çalışmasının kaydını bu sunucuda {record} dosyasında tutar."
- `ssl.issueFailure.title.previous`
  EN: "No new certificate for {domain}; the current certificate stays in use."
  TR: "{domain} için yeni sertifika alınamadı; şimdiki sertifika kullanılmaya
  devam ediyor."
- `ssl.issueFailure.title.none`
  EN: "No certificate for {domain}; the site is served as before."
  TR: "{domain} için sertifika alınamadı; site eskisi gibi sunuluyor."
- `ssl.issueFailure.validation`
  EN: "The certificate authority could not confirm that one of the site's names
  points to this server."
  TR: "Sertifika kuruluşu, sitenin adlarından birinin bu sunucuyu gösterdiğini
  doğrulayamadı."
- `ssl.issueFailure.rate_limited`
  EN: "The certificate authority refused for now: one of its request limits was
  reached."
  TR: "Sertifika kuruluşu şimdilik reddetti: istek sınırlarından birine
  ulaşıldı."
- `ssl.issueFailure.authority_unreachable`
  EN: "This server could not reach the certificate authority, so nothing was
  asked of it."
  TR: "Bu sunucu sertifika kuruluşuna ulaşamadı; bu yüzden kuruluştan bir şey
  istenmedi."
- `ssl.issueFailure.account_unknown`
  EN: "certbot's account at this certificate authority cannot be used: the
  authority no longer knows it, or certbot holds more than one for it and
  cannot choose."
  TR: "certbot’un bu sertifika kuruluşundaki hesabı kullanılamıyor: kuruluş onu
  artık tanımıyor ya da certbot’ta bu kuruluş için birden çok hesap var ve
  hangisinin kullanılacağı seçilemiyor."
- `ssl.issueFailure.timeout`
  EN: "The request to the certificate authority did not finish in time and was
  stopped; why is not known."
  TR: "Sertifika kuruluşuna yapılan istek zamanında bitmedi ve durduruldu;
  nedeni bilinmiyor."
- `ssl.issueFailure.tool`
  EN: "The certificate was not issued, and the reason could not be established."
  TR: "Sertifika verilmedi ve nedeni belirlenemedi."
- `ssl.issueFailure.server_clock`
  EN: "The authority issued a certificate, but this server's clock does not
  accept it: it is valid from {valid_from} and this server's time was
  {server_time}. It was not installed."
  TR: "Kuruluş sertifikayı verdi, ancak bu sunucunun saati onu kabul etmiyor:
  sertifika {valid_from} itibarıyla geçerli, sunucunun saati ise {server_time}
  idi. Sertifika kurulmadı."
- `ssl.issueFailure.untrusted`
  EN: "The authority issued a certificate, but this server does not trust the
  authority's certificate chain, so it was not installed."
  TR: "Kuruluş sertifikayı verdi, ancak bu sunucu kuruluşun sertifika zincirine
  güvenmiyor; bu yüzden sertifika kurulmadı."
- `ssl.issueFailure.names`
  EN: "The issued certificate does not carry exactly the names that were asked
  for, so it was not installed."
  TR: "Verilen sertifika tam olarak istenen adları taşımıyor; bu yüzden
  kurulmadı."
- `ssl.issueFailure.unusable`
  EN: "The issued certificate did not pass CelikPanel's check before use, so it
  was not installed."
  TR: "Verilen sertifika, kullanılmadan önce CelikPanel’in denetiminden
  geçemedi; bu yüzden kurulmadı."
- `ssl.issueFailure.next.validation`
  EN: "Point each name of the site to this server in the domain's DNS records
  and wait until public DNS shows it. If they already point here, the server
  administrator checks that port 80 is open from the internet."
  TR: "Sitenin her adını alan adının DNS kayıtlarında bu sunucuya yönlendirin ve
  genel DNS bunu gösterene dek bekleyin. Adlar zaten buraya yönleniyorsa
  sunucu yöneticisi 80 numaralı portun internete açık olduğunu denetler."
- `ssl.issueFailure.next.rate_limited`
  EN: "Wait before asking again: a request before the limit resets is refused
  the same way and counts against it."
  TR: "Yeniden istemeden önce bekleyin: sınır sıfırlanmadan yapılan istek aynı
  biçimde reddedilir ve sınıra sayılır."
- `ssl.issueFailure.next.authority_unreachable`
  EN: "Check that this server can open HTTPS connections to the internet: name
  resolution, outbound port 443 and the system clock."
  TR: "Bu sunucunun internete HTTPS bağlantısı açabildiğini denetleyin: ad
  çözümleme, giden 443 numaralı port ve sistem saati."
- `ssl.issueFailure.next.account_unknown`
  EN: "Put certbot's account for this authority right on the server: it must
  hold exactly one account that the authority knows (technical details
  below)."
  TR: "Sunucuda certbot’un bu kuruluştaki hesabını düzeltin: kuruluşun tanıdığı
  tek bir hesap olmalı (aşağıdaki teknik ayrıntılar)."
- `ssl.issueFailure.next.record`
  EN: "Read certbot's record on the server (technical details below) and correct
  what it names."
  TR: "Sunucuda certbot’un kaydını okuyun (aşağıdaki teknik ayrıntılar) ve adını
  verdiği şeyi düzeltin."
- `ssl.issueFailure.next.server_clock`
  EN: "Correct this server's clock and turn its time synchronisation on."
  TR: "Bu sunucunun saatini düzeltin ve zaman eşitlemesini açın."
- `ssl.issueFailure.next.untrusted`
  EN: "Update this server's trusted certificate authorities (the ca-certificates
  package)."
  TR: "Bu sunucunun güvendiği sertifika kuruluşlarının listesini
  (ca-certificates paketi) güncelleyin."
- `ssl.issueFailure.next.panelLog`
  EN: "Request it again. If it fails the same way, the Panel's log names what
  did not pass (technical details below)."
  TR: "Yeniden isteyin. Aynı biçimde başarısız olursa panelin günlüğü neyin
  geçmediğini söyler (aşağıdaki teknik ayrıntılar)."
- `ssl.issueFailure.next.ask`
  EN: "Contact this server's administrator; nothing on this page can fix it."
  TR: "Bu sunucunun yöneticisine başvurun; bu sayfadaki hiçbir şey bunu
  düzeltemez."
- `ssl.issueFailure.next.later`
  EN: "Request it again later. If it fails the same way, contact this server's
  administrator."
  TR: "Bir süre sonra yeniden isteyin. Aynı biçimde başarısız olursa bu
  sunucunun yöneticisine başvurun."
- `ssl.issueFailure.then`
  EN: "Nothing asks again by itself. When it is fixed, request the certificate
  again on this page."
  TR: "Hiçbir şey kendiliğinden yeniden istenmez. Sorun giderilince sertifikayı
  bu sayfadan yeniden isteyin."
- `certcover.previousKept.in_use`
  EN: "The previous certificate (certbot's {lineage}) is kept because {file} on
  this server still names it, so certbot keeps renewing it. CelikPanel removes
  it at a later check once nothing names it."
  TR: "Önceki sertifika (certbot’taki {lineage}) korundu, çünkü bu sunucudaki
  {file} dosyası hâlâ onu kullanıyor; certbot onu yenilemeye devam ediyor. Onu
  kullanan kalmayınca CelikPanel sonraki bir denetimde kaldırır."
- `certcover.previousKept.owner_changed`
  EN: "The previous certificate (certbot's {lineage}) is kept because its
  renewal settings were changed outside CelikPanel. If nothing uses it, remove
  it on the server: sudo certbot delete --cert-name {lineage}"
  TR: "Önceki sertifika (certbot’taki {lineage}) korundu, çünkü yenileme
  ayarları CelikPanel dışında değiştirildi. Onu kullanan bir şey yoksa
  sunucuda kaldırın: sudo certbot delete --cert-name {lineage}"
- `certcover.previousKept.retry`
  EN: "The previous certificate could not be removed now. Nothing needs to be
  done: CelikPanel tries again at its next check, within 12 hours, and writes
  the reason to its log."
  TR: "Önceki sertifika şu an kaldırılamadı. Bir şey yapmanız gerekmiyor:
  CelikPanel 12 saat içindeki sonraki denetiminde yeniden dener ve nedenini
  günlüğüne yazar."

**Her biri nerede çizilir.** Hizmet işlemi cümleleri: bir bileşenin sayfasının
ve bileşenler listesinin bildirimi (`ServiceActionNotice`). O ekranlar Başlat,
Durdur ve Yeniden başlat gönderir; Yeniden yükle Panel'e API üzerinden ulaşır,
bu yüzden dört yeniden yükleme cümlesi orada yalnızca bir API istemcisinin
kullanıcısına, tarayıcı kaydında ise taklit bir yanıtla gösterilir. İçe
aktarım: önizlemede posta hesaplarının altındaki satır, sonuç (`ImportPage`) ve
Panel'in bir reddi; ret artık bir bildirimle kaybolmak yerine sayfada kalır
(`ErrorBanner`). Bir adımın kendi satırı (`detail`), parolası olmayan posta
kutusununki dışında, sunucunun İngilizce metnidir. Sertifika: SSL/TLS
sekmesinde, kapatılana ya da sertifika yeniden istenene dek kalan bir bildirim
(`CertificateIssueNotice`); certbot'un satırı yalnızca yöneticiye gösterilir.

**Sınırlar.** Veritabanı ve veritabanı kullanıcısı pencereleri, sunucu parolayı
kendisi ürettiğinde onu hâlâ İngilizce bir bildirimde gösterir; çağıran
yazdıysa hiçbir şey gösterilmez, çünkü sunucu onu artık geri göndermez. Yerel
döngü taklidine karşı gerçek bir Chrome'da incelendi; gerçek bir Panel'de
değil.

### Son gerçek sistem turundan sonra: reddedilen site neyin kaldırıldığını söyler, durmuş hizmet yeniden yüklenmez, içe aktarım neyi dışarıda bıraktığını adlandırır, Durdur geride ne bıraktığını söyler, güncelleme kartı daha önce ne olduğunu söyler (2026-10-12)

Bileşen testleriyle kaynak durumu; Arch üzerindeki gerçek sistem denetimi
bekliyor ve kurulu bir sunucuda hiçbir şey gözlenmedi. Neyin ölçüldüğü ve neyin
değiştiği için aynı tarihli dayanıklılık sözleşmesi kaydına bakın. Bu kayıt
cümleleri tutar.

**Metinlerin izlediği kural.** Bir yanıt, bir şeyin kaldırıldığını yalnızca
kaldırma doğrulandığında söyler; doğrulanmadığında nereye bakılacağını söyler.
Hiçbiri sunucuda hiçbir şeyin kalmadığını söylemez. Çalışmayan bir hizmet,
hangi hizmet olursa olsun, yeniden yüklenmemiştir. Sahibin beklemeyeceği bir
yerel durum bırakan başarı bunu söyler ve o durumu hizmet yöneticisinin
kaydettiği gibi bırakır. Arşivin içe aktarılmayan bir girdisi adıyla listelenir
ve eksik kalan seçilmiş bir parçayla karıştırılmaz. Bu sunucuda daha önce
başarısız olmuş bir sürüm, yeniden başlatılmadan önce öyle adlandırılır ve yine
de başlatılabilir.

**Yerini alan.** 2026-10-01 kaydında yazılı
`panelUpdate.previousAttempt.recovered` cümlesi ("... ve sunucu önceki sürüme
döndürüldü. Neden giderilmediyse yeniden başlatmak aynı güncellemeyi
tekrarlar.") artık gösterilmez; geri döndürülmüş bir sürümün başlığı da artık
`panelUpdate.previousAttempt.title` değildir. Aşağıdakiler gösterilir. Web
sunucusunun reddettiği bir site eskiden `500 INTERNAL` "internal server error"
yanıtı alıyordu.

**Web sunucusunun reddettiği site (`POST /api/v1/domains/create`, `POST /api/v1/import/cpanel/apply`).**

`vars`: `domain`, `command` (`sudo nginx -t`). `details`: nginx'in kendi
satırı, tek satır, yalnızca yönetici için; sunucudaki yolları adlandırabilir.

- `502 SITE_WEB_SERVER_REFUSED`, reason `removed`
  API: "The site {domain} was not created: the web server (nginx) refused the
  configuration CelikPanel generated for it, so the site was never put into
  service. What had been created for it was removed again and the removal was
  confirmed: its web server configuration, its system account, its files and,
  for a PHP site, its PHP pool. nginx was reloaded with the configuration it
  had before. The server owner runs sudo nginx -t on the server. If it reports
  an error now, a file of the server's own nginx configuration is refused and
  is corrected first. If it passes, what nginx refused was in the configuration
  CelikPanel generated for this server; the line nginx printed names it and is
  shown to administrators. Then create the site again; nothing retries by
  itself."
- `domains.add.webServerRefused.removed`
  EN: "{domain} was not created: the web server (nginx) refused the
  configuration CelikPanel generated for it. What had been created for the site
  was removed again, and the removal was confirmed: its web server
  configuration, system account, files and, for a PHP site, PHP pool. nginx was
  reloaded with the configuration it had before. On the server, run {command}.
  If it reports an error, a file of the server’s own nginx configuration is
  refused; correct that first. If it passes, the refusal came from the
  configuration CelikPanel generated, and the line nginx printed names it
  (administrators see it below). Then create the site again; nothing retries by
  itself."
  TR: "{domain} oluşturulmadı: web sunucusu (nginx), CelikPanel’in bu site için
  ürettiği yapılandırmayı reddetti. Site için oluşturulanlar yeniden kaldırıldı
  ve bu kaldırma doğrulandı: web sunucusu yapılandırması, sistem hesabı,
  dosyaları ve PHP sitesiyse PHP havuzu. nginx, önceki yapılandırmasıyla
  yeniden yüklendi. Sunucuda {command} komutunu çalıştırın. Bir hata
  bildiriyorsa sunucunun kendi nginx yapılandırmasındaki bir dosya
  reddediliyordur; önce onu düzeltin. Geçiyorsa ret CelikPanel’in ürettiği
  yapılandırmadan gelmiştir ve nginx’in yazdığı satır onu adlandırır
  (yöneticiler aşağıda görür). Ardından siteyi yeniden oluşturun; hiçbir şey
  kendiliğinden yeniden denemez."
- `502 SITE_WEB_SERVER_REFUSED`, reason `cleanup_unconfirmed`
  API: "The site {domain} was not created: the web server (nginx) refused the
  configuration CelikPanel generated for it, so the site was never put into
  service. nginx was reloaded with the configuration it had before. Removing
  what had been created for the site was not confirmed, so parts of it may
  remain on the server: open Domains and, if {domain} is listed there, delete
  it, which removes its parts. The server owner runs sudo nginx -t on the
  server. If it reports an error now, a file of the server's own nginx
  configuration is refused and is corrected first. If it passes, what nginx
  refused was in the configuration CelikPanel generated for this server; the
  line nginx printed names it and is shown to administrators. Then create the
  site again; nothing retries by itself."
- `domains.add.webServerRefused.unconfirmed`
  EN: "{domain} was not created: the web server (nginx) refused the
  configuration CelikPanel generated for it. nginx was reloaded with the
  configuration it had before. Removing what had been created for the site was
  not confirmed, so parts of it may remain on the server: open Domains and, if
  {domain} is listed there, delete it, which removes its parts. On the server,
  run {command}. If it reports an error, a file of the server’s own nginx
  configuration is refused; correct that first. If it passes, the refusal came
  from the configuration CelikPanel generated, and the line nginx printed names
  it (administrators see it below). Then create the site again; nothing retries
  by itself."
  TR: "{domain} oluşturulmadı: web sunucusu (nginx), CelikPanel’in bu site için
  ürettiği yapılandırmayı reddetti. nginx, önceki yapılandırmasıyla yeniden
  yüklendi. Site için oluşturulanların kaldırıldığı doğrulanamadı; bu yüzden
  bir bölümü sunucuda kalmış olabilir: Alan Adları sayfasını açın ve {domain}
  orada listeleniyorsa silin; silme, parçalarını da kaldırır. Sunucuda
  {command} komutunu çalıştırın. Bir hata bildiriyorsa sunucunun kendi nginx
  yapılandırmasındaki bir dosya reddediliyordur; önce onu düzeltin. Geçiyorsa
  ret CelikPanel’in ürettiği yapılandırmadan gelmiştir ve nginx’in yazdığı
  satır onu adlandırır (yöneticiler aşağıda görür). Ardından siteyi yeniden
  oluşturun; hiçbir şey kendiliğinden yeniden denemez."
- `502 SITE_WEB_SERVER_REFUSED`, reason `import_removed`
  API: "The import did not start, and no file, mailbox, DNS record or database
  of the archive was imported. The site {domain} is the import's first step and
  it was not created: the web server (nginx) refused the configuration
  CelikPanel generated for it, so the site was never put into service. What had
  been created for it was removed again and the removal was confirmed: its web
  server configuration, its system account, its files and, for a PHP site, its
  PHP pool. nginx was reloaded with the configuration it had before. The server
  owner runs sudo nginx -t on the server. If it reports an error now, a file of
  the server's own nginx configuration is refused and is corrected first. If it
  passes, what nginx refused was in the configuration CelikPanel generated for
  this server; the line nginx printed names it and is shown to administrators.
  Then start the import again; nothing starts it again automatically."
- `import.webServerRefused.removed`
  EN: "The import did not start, and no file, mailbox, DNS record or database
  of the archive was imported. Its first step is the site {domain}, which was
  not created: the web server (nginx) refused the configuration CelikPanel
  generated for it. What had been created for the site was removed again, and
  the removal was confirmed: its web server configuration, system account,
  files and, for a PHP site, PHP pool. nginx was reloaded with the
  configuration it had before. On the server, run {command}. If it reports an
  error, a file of the server’s own nginx configuration is refused; correct
  that first. If it passes, the refusal came from the configuration CelikPanel
  generated, and the line nginx printed names it (administrators see it below).
  Then start the import again; nothing starts it again automatically."
  TR: "İçe aktarma başlamadı ve arşivden hiçbir dosya, posta kutusu, DNS kaydı
  ya da veritabanı içe aktarılmadı. İlk adımı {domain} sitesidir ve bu site
  oluşturulmadı: web sunucusu (nginx), CelikPanel’in bu site için ürettiği
  yapılandırmayı reddetti. Site için oluşturulanlar yeniden kaldırıldı ve bu
  kaldırma doğrulandı: web sunucusu yapılandırması, sistem hesabı, dosyaları ve
  PHP sitesiyse PHP havuzu. nginx, önceki yapılandırmasıyla yeniden yüklendi.
  Sunucuda {command} komutunu çalıştırın. Bir hata bildiriyorsa sunucunun kendi
  nginx yapılandırmasındaki bir dosya reddediliyordur; önce onu düzeltin.
  Geçiyorsa ret CelikPanel’in ürettiği yapılandırmadan gelmiştir ve nginx’in
  yazdığı satır onu adlandırır (yöneticiler aşağıda görür). Ardından içe
  aktarmayı yeniden başlatın; hiçbir şey onu kendiliğinden yeniden başlatmaz."
- `502 SITE_WEB_SERVER_REFUSED`, reason `import_cleanup_unconfirmed`
  API: "The import did not start, and no file, mailbox, DNS record or database
  of the archive was imported. The site {domain} is the import's first step and
  it was not created: the web server (nginx) refused the configuration
  CelikPanel generated for it, so the site was never put into service. nginx
  was reloaded with the configuration it had before. Removing what had been
  created for the site was not confirmed, so parts of it may remain on the
  server: open Domains and, if {domain} is listed there, delete it, which
  removes its parts. The server owner runs sudo nginx -t on the server. If it
  reports an error now, a file of the server's own nginx configuration is
  refused and is corrected first. If it passes, what nginx refused was in the
  configuration CelikPanel generated for this server; the line nginx printed
  names it and is shown to administrators. Then start the import again; nothing
  starts it again automatically."
- `import.webServerRefused.unconfirmed`
  EN: "The import did not start, and no file, mailbox, DNS record or database
  of the archive was imported. Its first step is the site {domain}, which was
  not created: the web server (nginx) refused the configuration CelikPanel
  generated for it. nginx was reloaded with the configuration it had before.
  Removing what had been created for the site was not confirmed, so parts of it
  may remain on the server: open Domains and, if {domain} is listed there,
  delete it, which removes its parts. On the server, run {command}. If it
  reports an error, a file of the server’s own nginx configuration is refused;
  correct that first. If it passes, the refusal came from the configuration
  CelikPanel generated, and the line nginx printed names it (administrators see
  it below). Then start the import again; nothing starts it again
  automatically."
  TR: "İçe aktarma başlamadı ve arşivden hiçbir dosya, posta kutusu, DNS kaydı
  ya da veritabanı içe aktarılmadı. İlk adımı {domain} sitesidir ve bu site
  oluşturulmadı: web sunucusu (nginx), CelikPanel’in bu site için ürettiği
  yapılandırmayı reddetti. nginx, önceki yapılandırmasıyla yeniden yüklendi.
  Site için oluşturulanların kaldırıldığı doğrulanamadı; bu yüzden bir bölümü
  sunucuda kalmış olabilir: Alan Adları sayfasını açın ve {domain} orada
  listeleniyorsa silin; silme, parçalarını da kaldırır. Sunucuda {command}
  komutunu çalıştırın. Bir hata bildiriyorsa sunucunun kendi nginx
  yapılandırmasındaki bir dosya reddediliyordur; önce onu düzeltin. Geçiyorsa
  ret CelikPanel’in ürettiği yapılandırmadan gelmiştir ve nginx’in yazdığı
  satır onu adlandırır (yöneticiler aşağıda görür). Ardından içe aktarmayı
  yeniden başlatın; hiçbir şey onu kendiliğinden yeniden başlatmaz."

**Sunucunun çalıştırmadığı bir PHP sürümü (`POST /api/v1/domains/create`).**

`vars`: `version`, `installed`. Hiçbir şey oluşturulmadan reddedilir. Hiçbir
ekran yeni bir siteyle birlikte PHP sürümü göndermez; bu cümle yalnızca bir API
istemcisine ulaşır ve katalogda karşılığı yoktur.

- `409 PHP_VERSION_NOT_INSTALLED`
  API: "Nothing was created: PHP {version} is not installed on this server.
  Installed: {installed}. Choose one of these versions and create the site
  again; another version can be used only after it is installed on this server
  (Components)."

**Çalışmayan bir hizmetin yeniden yüklenmesi (`POST /api/v1/service/action`).**

Yeni cümle yok: 2026-10-11 kaydında yazılı `409 SERVICE_ACTION_FAILED`, gerekçe
`not_running` ve `err.SERVICE_ACTION_FAILED.not_running` artık yalnızca Postfix
ve Dovecot için değil, yeniden yükleme istendiğinde `inactive` ya da `failed`
olan her birim için yanıttır (nginx, MariaDB, PHP-FPM, PostgreSQL ve
sarmalayıcısı). `vars.detail` okunan şeydir; örneğin "nginx.service is inactive
(dead); nothing was reloaded".

**Başarılı olan ve birimi `failed` işaretli bırakan Durdur (`POST /api/v1/service/action`).**

Yanıt her zamanki başarıdır ve bir `note` taşır: `code`, `reason`, `error` ve
`vars` (`unit`, `failed_unit`, `result`, `command`; hizmetin kendi denetimi şu
an bir satır yazıyorsa `detail`). `command`, `sudo systemctl reset-failed
<failed_unit>` komutudur; CelikPanel onu çalıştırmaz.

- `200`, `note.code` `SERVICE_ACTION_NOTE`, `note.reason` `unit_marked_failed`
  API: "The service was stopped and is not running. systemd now shows its unit
  as failed, which it was not before the stop. That mark is systemd's own
  record of how the unit's stop went (with the result exit-code: a command of
  the unit exited with an error), and CelikPanel leaves it as it is. Start can
  be used from this state. To clear the mark without starting the service, the
  server owner runs the command shown."
- `services.action.note.unit_marked_failed`
  EN: "{unit} was stopped and is not running. systemd now shows {failed_unit}
  as failed (result: {result}), which it was not before the stop. That mark is
  systemd’s own record of how the unit’s stop went (with the result exit-code,
  a command of the unit exited with an error), and CelikPanel leaves it as it
  is. Start can be used from this state. To clear the mark without starting,
  run {command} on the server."
  TR: "{unit} durduruldu ve çalışmıyor. systemd şimdi {failed_unit} birimini
  failed (sonuç: {result}) olarak gösteriyor; durdurmadan önce öyle değildi. Bu
  işaret, systemd’nin birimin durdurulmasının nasıl geçtiğine dair kendi
  kaydıdır (sonuç exit-code ise birimin bir komutu hatayla çıkmıştır) ve
  CelikPanel onu olduğu gibi bırakır. Bu durumdan Başlat kullanılabilir.
  İşareti başlatmadan temizlemek için sunucuda {command} komutunu çalıştırın."
- `200`, `note.code` `SERVICE_ACTION_NOTE`, `note.reason` `unit_marked_failed_config`
  API: "The service was stopped and is not running. systemd now shows its unit
  as failed, which it was not before the stop. That mark is systemd's own
  record of how the unit's stop went (with the result exit-code: a command of
  the unit exited with an error), and CelikPanel leaves it as it is. The
  service's own check refuses its configuration at present, and the unit's stop
  command reads the same file; the service will not start until that is
  corrected. Start can be used from this state. To clear the mark without
  starting the service, the server owner runs the command shown."
- `services.action.note.unit_marked_failed_config`
  EN: "{unit} was stopped and is not running. systemd now shows {failed_unit}
  as failed (result: {result}), which it was not before the stop. That mark is
  systemd’s own record of how the unit’s stop went, and CelikPanel leaves it as
  it is. {unit} refuses its own configuration at present (its line is below),
  and the unit’s stop command reads the same file; it will not start until that
  is corrected. To clear the mark without starting, run {command} on the
  server."
  TR: "{unit} durduruldu ve çalışmıyor. systemd şimdi {failed_unit} birimini
  failed (sonuç: {result}) olarak gösteriyor; durdurmadan önce öyle değildi. Bu
  işaret, systemd’nin birimin durdurulmasının nasıl geçtiğine dair kendi
  kaydıdır ve CelikPanel onu olduğu gibi bırakır. {unit} şu an kendi
  yapılandırmasını reddediyor (satırı aşağıda) ve birimin durdurma komutu da
  aynı dosyayı okur; bu düzeltilene dek başlamaz. İşareti başlatmadan
  temizlemek için sunucuda {command} komutunu çalıştırın."

**Arşiv girdilerini dışarıda bırakan cPanel içe aktarımı (`POST /api/v1/import/cpanel/apply`).**

Arşivin mutlak yolla adlandırdığı bir girdi kendi adımıdır, `member:<ad>`; en
çok 20 tanesi listelenir, listelenmeyen n tanesi için tek bir `members:<n>`
adımı gelir. Başka eksik yoksa alan adı bitmiş diye işaretlenir. Dosya adımının
kendi satırı, arşivin ne kadarının site klasörünün dışında olduğunu da
sunucunun İngilizcesiyle söyler: "2 files, 59 bytes. 5 other entries of the
archive are outside the site folder (homedir/public_html) and are not copied by
this step: homedir/mail (2), homedir/etc (1), mysql (1), homedir (1). The
databases, mailboxes, forwarders and DNS records are read from their own
entries by their own steps; mailbox contents and the other folders of the home
directory are not imported". Tümüyle reddedilen bir dosya adımı girdiyi
adlandırır: "unsupported cpmove site entry type:
cpmove-user/homedir/public_html/uploads is a symbolic link".

- step `member:<name>`, `detail`
  API: "not imported: the archive names this entry with an absolute path, and
  an import writes only below the site's own folder; nothing was written for
  it"
- `import.detail.absoluteMember`
  EN: "Not imported: the archive names this entry with an absolute path, and an
  import writes only inside the site’s own folder. Nothing was written for it."
  TR: "İçe aktarılmadı: arşiv bu girdiyi mutlak bir yolla adlandırıyor; içe
  aktarma yalnızca sitenin kendi klasörünün içine yazar. Bu girdi için hiçbir
  şey yazılmadı."
- `200`, `status: partial`, `domain_status: active`, `message`
  API: "The import ended and every part that was chosen was imported; {domain}
  is in service. Imported: {imported}. Not imported: {not imported}. These
  entries of the archive were refused by their names, and nothing was written
  for them; the reason of each is in its step below. If one of them is a file
  the site needs, add it with the file manager of {domain}. Importing the
  archive again refuses the same entries; nothing continues by itself."
- `import.partial.entriesBody`
  EN: "The import has ended. Everything you chose was imported, and {domain} is
  in service. The archive entries listed as not imported were refused by their
  names; nothing was written for them."
  TR: "İçe aktarma sona erdi. Seçtiğiniz her şey içe aktarıldı ve {domain}
  yayında. İçe aktarılmadı diye listelenen arşiv girdileri adları yüzünden
  reddedildi; onlar için hiçbir şey yazılmadı."
- `import.partial.entriesNext`
  EN: "Nothing more is needed for {domain}. If one of these entries is a file
  the site needs, add it with the site’s file manager. Importing the archive
  again refuses the same entries."
  TR: "{domain} için başka bir şey gerekmiyor. Bu girdilerden biri sitenin
  ihtiyaç duyduğu bir dosyaysa onu sitenin dosya yöneticisiyle ekleyin. Arşivi
  yeniden içe aktarmak aynı girdileri yine reddeder."
- `import.part.member`
  EN: "Archive entry {name}"
  TR: "Arşiv girdisi {name}"
- `import.part.moreMembers`
  EN: "{name} more archive entries"
  TR: "{name} arşiv girdisi daha"

**Sunulan sürüm burada daha önce denendiğinde güncelleme kartı (`GET /api/v1/panel/update/check`, `previous_attempt`).**

Başlat düğmesinin üstünde, şu sırayla gösterilir: başlık, ne olduğu ve
sunucunun şu an neyi çalıştırdığı, kaydedilen neden
(`panelUpdate.previousAttempt.cause`, değişmedi) ya da neden kaydedilmediği, ve
yeniden başlatmanın ne yaptığı. Geri dönüşü kaydedilmemiş başarısız bir deneme
2026-10-01 tarihli başlığını ve cümlesini korur; artık neden kaydedilmediğinde
bunu da söyler. Bu bildirim Başlat düğmesini hiçbir zaman kapatmaz ve sürüm
hiçbir zaman gizlenmez.

- `panelUpdate.previousAttempt.rolledBackTitle`
  EN: "This version was already tried on this server and rolled back"
  TR: "Bu sürüm bu sunucuda daha önce denendi ve geri alındı"
- `panelUpdate.previousAttempt.recovered`
  EN: "{version} was started here on {time}. The update did not complete, and
  the server was returned to {current}, which it runs now."
  TR: "{version} burada {time} tarihinde başlatıldı. Güncelleme tamamlanmadı ve
  sunucu {current} sürümüne döndürüldü; şu an onu çalıştırıyor."
- `panelUpdate.previousAttempt.noCause`
  EN: "The server recorded no more specific cause for that attempt."
  TR: "Sunucu o deneme için daha belirli bir neden kaydetmedi."
- `panelUpdate.previousAttempt.again`
  EN: "Starting it again runs the same update. If the cause was on this server
  and has been corrected, the result can differ; otherwise expect the same one.
  A corrected version, when it is published, is offered here as a newer
  version. The button below still starts {version}."
  TR: "Yeniden başlatmak aynı güncellemeyi çalıştırır. Neden bu sunucudaysa ve
  giderildiyse sonuç değişebilir; değilse aynı sonucu bekleyin. Düzeltilmiş bir
  sürüm yayımlandığında burada daha yeni bir sürüm olarak sunulur. Aşağıdaki
  düğme {version} sürümünü yine başlatır."

**Her birinin çizildiği yer.** Reddedilen site: Alan Adı Ekle penceresi ve içe
aktarma sayfası (`ErrorBanner`); orada kalır. nginx'in satırı cümlenin altında,
program çıktısının yazı tipiyle çizilir. Durdur notu: bir bileşenin
sayfasındaki ve bileşen listesindeki bildirim (`ServiceActionNotice`);
`role="status"` ile dikkat yüzeyinde, asla hata yüzeyinde değil. Hizmetin
satırı ve komut, diğer sonuçlardaki gibi ayrı gösterilir. İçe aktarım: sonucun
iki listesi ve adımları (`ImportPage`). Güncelleme kartı: `PanelUpdateCard`.

**Sınırlar.** Alan Adı Ekle penceresi statik bir site oluşturur ve hiçbir zaman
PHP sürümü göndermez; bu yüzden tarayıcıda reddedilen bir siteye içe aktarımla
ya da tarayıcı kaydındaki taklit bir yanıtla ulaşılır. Barındırma türü ya da
sertifika değişikliği sırasındaki aynı ret hâlâ önceki hatasını yanıtlar. Dosya
adımının site klasörü dışındaki girdilere dair satırı sunucunun İngilizcesidir.
Gerçek bir Chrome'da, yerel taklit sunucuya karşı incelendi; gerçek bir
Panel'de değil.

### set4 gerçek sistem ölçümünden sonra: Durdur, hizmet durduğunda yanıtlanır ve birimi hakkında ne okunduğunu söyler, güncelleme kartı gösterdiği zamanın ne olduğunu söyler, içe aktarım aktarmadığını aktarılmış diye listelemez (2026-10-09)

Bileşen testleri, yerel taklit sunucuya karşı gerçek bir Chrome ve ilk işin tek
kullanımlık konuklarda (Ubuntu 24.04 ve Debian 13; kanıt
`deploy/e2e/release-recovery/evidence/set4b-20261009/`) gerçek sistem ölçümüyle
kaynak durumu. Kurulu bir sunucuda hiçbir şey gözlenmedi. 2026-10-09 bu kaydın
takvim tarihidir; üstündeki başlıklarda yer alan 2026-10-10 ile 2026-10-12
arasındaki tarihler tur etiketleridir. Neyin ölçüldüğü ve neyin değiştiği için
aynı tarihli dayanıklılık sözleşmesi kaydına bakın. Bu kayıt cümleleri tutar.

**Metinlerin izlediği kural.** Durdur, hizmetin kendi sürecinin gittiği
görüldüğünde durduruldu diye yanıtlanır; daha önce değil. Yanıtın birim
hakkında söylediği, birim durulduktan sonra systemd’nin gösterdiğidir; bu
okunamadıysa yanıt okunamadığını söyler, bir işaret olduğunu da olmadığını da
ileri sürmez. Ekrandaki bir zaman, ne ise o adla anılır. İçe aktarılmayan bir
parça, ister başarısız olsun, ister seçilmemiş olsun, ister sahibin
sağlayıcısına bırakılmış olsun, ister arşivde ona ait hiçbir şey bulunmasın,
içe aktarılmış diye listelenmez.

**Yerini alan.** 2026-10-12 kaydında yazılı
`panelUpdate.previousAttempt.recovered` cümlesi ("{version} burada {time}
tarihinde başlatıldı. ...") artık gösterilmez: `{time}` denemenin bittiği andır
ve aşağıdaki cümle bunu söyler. Bir içe aktarımın `imported` listesi, adımı
hiçbir şey aktarmamış bir parçayı artık adlandırmaz. Ubuntu 24.04 üzerinde,
Postfix’in reddettiği bir main.cf ile Postfix’in durdurulması eskiden
2026-10-12 tarihli `note` olmadan yanıtlanıyordu; artık onu taşır.

**Biriminin kendi durdurulması okunamayan Durdur (`POST
/api/v1/service/action`).**

2026-10-12 tarihli notların (`unit_marked_failed`, `unit_marked_failed_config`)
sözleri değişmedi. Artık birim durulduktan sonra alınan bir okumadan
verilirler: systemd birimi iki durum arasında (`deactivating`) gösterdiği
sürece Agent onu yeniden okur; bir durdurmanın bütün birimleri için toplam en
çok 30 okuma, 500 ms arayla (yaklaşık 15 saniye); bu sırada `systemctl show`
dışında hiçbir şey göndermez. Bu bekleme birim hâlâ iki durum arasındayken
biterse ya da birim durdurmadan önce okunduğu halde sonra okunamazsa, başarı
kendi notunu taşır: `code` `SERVICE_ACTION_NOTE`, `reason` `unit_not_settled`
ya da `unit_state_not_read`, `vars`: `unit`, `pending_unit`, `command`
(`systemctl status <pending_unit>`; yalnızca birimi gösterir, CelikPanel onu
çalıştırmaz) ve `unit_not_settled` için `state` (okunan son durum, örneğin
`deactivating`). İki not da birimin failed olarak işaretlendiğini söylemez;
işaretlenmediğini de söylemez.

- `200`, `note.code` `SERVICE_ACTION_NOTE`, `note.reason` `unit_not_settled`
  API: "The service was stopped and is not running. systemd had not finished
  stopping its unit when CelikPanel stopped waiting for it: the unit was still
  between two states, so how its stop ended was not read, and it may end marked
  as failed. The server owner runs the command shown to see the unit as systemd
  shows it now. CelikPanel sends nothing more to the unit and does not look
  again by itself."
- `services.action.note.unit_not_settled`
  EN: "{unit} was stopped and is not running. systemd had not finished stopping
  {pending_unit} when CelikPanel stopped waiting for it (its state was still
  {state}), so how that stop ended was not read; the unit may end marked as
  failed. To see it as systemd shows it now, run {command} on the server.
  Nothing more is sent to the unit, and nothing looks again by itself."
  TR: "{unit} durduruldu ve çalışmıyor. CelikPanel beklemeyi bıraktığında
  systemd {pending_unit} birimini durdurmayı bitirmemişti (durumu hâlâ {state}
  idi); bu yüzden durdurmanın nasıl bittiği okunmadı ve birim failed olarak
  işaretlenmiş olabilir. systemd’nin şu an ne gösterdiğini görmek için sunucuda
  {command} komutunu çalıştırın. Birime başka bir şey gönderilmez ve hiçbir şey
  kendiliğinden yeniden bakmaz."
- `200`, `note.code` `SERVICE_ACTION_NOTE`, `note.reason` `unit_state_not_read`
  API: "The service was stopped and is not running. The state of its unit could
  not be read from systemd after the stop, so whether the unit ended marked as
  failed is not known. The server owner runs the command shown to see the unit
  as systemd shows it now. CelikPanel sends nothing more to the unit and does
  not look again by itself."
- `services.action.note.unit_state_not_read`
  EN: "{unit} was stopped and is not running. The state of {pending_unit} could
  not be read from systemd after the stop, so it is not known whether the unit
  ended marked as failed. To see it as systemd shows it now, run {command} on
  the server. Nothing more is sent to the unit, and nothing looks again by
  itself."
  TR: "{unit} durduruldu ve çalışmıyor. Durdurmadan sonra {pending_unit}
  biriminin durumu systemd’den okunamadı; bu yüzden birimin failed olarak
  işaretlenip işaretlenmediği bilinmiyor. systemd’nin şu an ne gösterdiğini
  görmek için sunucuda {command} komutunu çalıştırın. Birime başka bir şey
  gönderilmez ve hiçbir şey kendiliğinden yeniden bakmaz."

**Geri döndürülmüş bir deneme için güncelleme kartının cümlesi (`GET
/api/v1/panel/update/check`, `previous_attempt`).**

`{time}`, yanıtın taşıdığı tek zaman olan `previous_attempt.finished_at`
değeridir: denemenin bitişinin kaydedildiği an. Sunucu bir deneme için
başlangıç zamanı kaydetmez; cümle de bir başlangıç zamanı söylemez. Başlık,
neden satırı ve yeniden başlatmaya dair cümle 2026-10-12 tarihindekilerdir.

- `panelUpdate.previousAttempt.recovered`
  EN: "{version} was started here, and that attempt ended on {time}. The update
  did not complete, and the server was returned to {current}, which it runs
  now."
  TR: "{version} burada başlatıldı ve o deneme {time} tarihinde sona erdi.
  Güncelleme tamamlanmadı ve sunucu {current} sürümüne döndürüldü; şu an onu
  çalıştırıyor."

**cPanel içe aktarımı: içe aktarılmayan ve başarısız da olmayan parça (`POST
/api/v1/import/cpanel/apply`).**

Hatasız biten ve hiçbir şey içe aktarmayan adım `ok: true` kalır ve `state`
taşır: `left_to_owner` (DNS’i sahibinin dış sağlayıcısında olan bir sunucunun
DNS’i: kayıtlar orada kalır), `not_chosen` (arşivin DNS kayıtları seçilmedi;
panelin alan adı için kendi kayıtları yine de oluşturuldu ya da yayımlandı),
`none_in_archive` (parça seçildi ve arşivde bu alan adı için ona ait hiçbir şey
yok: yönlendirme yok, posta kutusu yok, bölge yok, site klasöründe dosya yok),
`none_imported` (parça seçildi, arşivde ona ait bir şeyler var ve hiçbiri
aktarılmadı; her biri kendi adımındadır). Yanıtta `imported` ve `not_imported`
yanında üçüncü bir liste vardır: `left_out`; bir parça üçünden yalnızca
birindedir. Böyle bir adım içe aktarımı hiçbir zaman `partial` yapmaz. Her
adımın `detail` satırı değişmedi ve sunucunun İngilizcesidir ("external DNS
ownership preserved; verify provider records before publishing the site", "0
forwarders", "panel DNS template created; archive DNS import was not
selected"). Dış DNS kipindeki bir sunucuda DNS istemeyen bir içe aktarım
eskiden `imported: [domain, files, dns, ...]` yanıtını veriyordu; artık
`imported: [domain, files, ...]`, `left_out: [dns]` yanıtını verir (posta
seçildiyse ve arşivde yönlendirme yoksa `forwarders` da `left_out`
listesindedir).

Sayfada adım, adımlar listesindeki yerini kendi satırıyla korur; işareti ne içe
aktarılmış bir adımın ne de başarısız bir adımın işareti olan yansız bir
işarettir; ekran okuyucuya adımın adından sonra aşağıdaki sözler verilir.
Parça, kısmi bir sonucun özetindeki iki listenin hiçbirinde yer almaz.

- `import.step.nothing`
  EN: "Nothing imported, nothing failed"
  TR: "İçe aktarılan yok, hata da yok"

**Her birinin çizildiği yer.** İki not: bir bileşenin sayfasındaki ve
bileşenler listesindeki bildirim (`ServiceActionNotice`); `role="status"` ile
dikkat yüzeyinde, hiçbir zaman hata yüzeyinde değil; komut ayrı gösterilir.
Güncelleme kartı: `PanelUpdateCard`. İçe aktarım: sonucun listeleri ve adımları
(`ImportPage`).

**Sınırlar.** Hiçbir ölçüm bir birimi beklemenin tamamı boyunca iki durum
arasında tutmadı, hiçbiri de bir birimi okunamaz kılmadı: iki yeni not gerçek
bir sunucuyla değil, bileşen testleriyle ve yerel taklit sunucuya karşı gerçek
bir Chrome ile kapsanır. Sayfada dışarıda bırakılan parçaların bir listesi
yoktur; onlar adımların arasındadır. Bir adımın satırı sunucunun
İngilizcesidir. Geri döndürülmeden başarısız olan ya da hiçbir şeyi
değiştirmeden duran bir denemenin cümleleri
(`panelUpdate.previousAttempt.failed`, `.stopped`) aynı zamanı "{time}
tarihinde denendi" diye taşır ve değişmedi. Düzeltilmiş kaynakla bir konukta
ölçülenler: Ubuntu 24.04 ve Debian 13 üzerinde Postfix’in durdurulmasının notu
(her birinde dört Durdur’un dördü) ve her birinde bir içe aktarımın listeleri
(`left_out: [dns]`); `not_chosen`, `none_in_archive` ve `none_imported`
durumları, iki yeni not ve bütün ekranlar ölçülmedi.

### postconf'tan okunan değer tek bir satırdır: Postfix'in kendi uyarısı asla değer sayılmaz, okunamayan bir ayar da değişikliği başlamadan durdurur (2026-10-09)

Bileşen testleri ve gerçek postconf'un özel bir yapılandırma dizinine karşı tek
bir gerçek sistem okumasıyla (Debian 13 geliştirme konuğunda Postfix 3.10.13;
kanıt `deploy/e2e/release-recovery/evidence/set4c-20261009/`) kaynak durumu.
Bunun için hiçbir sunucuda ya da konukta posta TLS değişikliği, sertifika ya da
geri alma çalıştırılmadı. Kurulu bir sunucuda hiçbir şey gözlenmedi. Neyin
okunduğu ve neyin değiştiği için aynı tarihli ve aynı başlıklı dayanıklılık
sözleşmesi kaydına bakın. Bu kayıt tek cümleyi tutar.

**Metnin izlediği kural.** Agent'ın değerini tek bir değer olarak okuyamadığı
ayar bilinmeyendir. Tahmin edilmez, geri yazılmaz, karşılaştırılmaz. Yanıt
ayarın ve gönderilen okumanın adını verir, sunucu sahibinin sunucuda neyi
çalıştıracağını ve hiçbir şeyin kendiliğinden yeniden denemediğini söyler.
postconf'un yazdığını yinelemez.

**Okunamayan bir Postfix ayarı (Agent'ın nedeni, sunucunun İngilizcesiyle).**

Üç yanıtın nedenidir; her biri neyi değiştirdiğini ya da değiştirmediğini
ekler: anlık görüntüsünde duran posta TLS değişikliği ("mail TLS snapshot:
nothing was changed: ..."), bir posta TLS değişikliğinden sonraki ya da bir
posta sertifikası yayımından önceki geri okuma ("read back postconf {setting}:
the configuration was not verified: ..."; sertifika yolunda sahip yine o yolun
kendi cümlesini görür: "mail certificate publication paused: ...") ve posta
kurulumunun alias veritabanı onarımı. Bunlar Panel'e, başarısız olan işlem için
Agent'ın nedeni olarak döner; bu nedeni hangi ekranın, ne kadarını gösterdiği
incelenmedi. `{command}`, `postconf -h {setting}` ya da `postconf -x -h
{setting}` komutudur.

- `postconfUnreadError`
  API: "the value of the Postfix setting {setting} is not known: `{command}`
  did not print exactly one value line besides its own messages. The server
  owner runs `postconf -n` and `postfix check` on the server; they name the
  line of /etc/postfix/main.cf that Postfix objects to. After it is corrected
  the same operation can be started again; nothing retries by itself"

**Sınırlar.** postconf'un olağan bir uyarısıyla (başka bir metinden sonra yorum
taşıyan satır, kullanılmayan parametre, eksik master.cf) bu neden hiç görünmez:
değer okunur ve işlem sürer; değişiklik de budur. Neden yalnızca, yanıt
postconf'un kendi iletileri dışında tek bir değer satırı olmadığında görünür;
hiçbir ölçüm bunu üretmedi, bileşen testleriyle kapsanır. Yol her zaman
`/etc/postfix/main.cf` olarak verilir; Postfix'i başka bir dizini okuyan
sunucuya doğru komutlar ve alışılmış yol söylenir. Türkçe cümle yoktur: bir
ekranın değil, Agent'ın nedenidir. Hiçbir ekran değiştirilmedi.

### Alpha.82 güncellemesinden sonra kurulu sunucularda sahibin gözlemleri (2026-10-10)

Gözlemlerdir, değişiklik değildir. Sahip, kurulu iki sunucuyu (biri Ubuntu
24.04, biri Debian 13) 10 Ekim 2026'da panelin kendi güncelleme ekranından
v0.1.0-alpha.82'ye güncelledikten sonra aşağıdaki dört şeyi kendi
ekranlarından bildirdi. Hiçbir asistan o sunuculara bakmadı; hiçbiri
v0.1.0-alpha.82'de düzeltilmedi ve bu girdi için hiçbir metin ya da ekran
değiştirilmedi. Her biri ilgili olduğu kuralla birlikte verilir: D-024 (mevcut
neden, kimin işlem yapacağı, sonraki eylem ve işin nasıl süreceği uzun
listelerden önce gelir; doğrulanmış hata, eksik önkoşul ve bilinmeyen sonuç
ayrı tutulur) ve bilinen-durum kuralı (ekran doğrulananı söyler; bilinmeyen
durum bağlı bir sayfanın yerini almaz ve sessiz süre geçmeden çizilmez).
Sonraki sürüm için yol haritasında ve aynı tarihli dayanıklılık sözleşmesi
girdisinde listelenmiştir.

1. **Panel yeniden başlarken lisans sayfası (sahip bildirdi, Ubuntu
   sunucusu).** Güncelleme v0.1.0-alpha.81 arayüzünden başlatıldı. Panel'in
   yeniden başlaması sırasında tarayıcı, "Update and recovery status" kutusuyla
   birlikte tam ekran "License status could not be checked" sayfasını gösterdi
   ve sonra kendiliğinden toparlandı. Aynı biçimde başlatılan Debian
   sunucusunda görünmedi (zamanlama meselesi). Bilinen-durum kuralını
   ilgilendirir: alpha.81 arayüzü bilinmeyen erişim durumunda sayfanın yerini
   alır. Yedinci gerçek sistem kaydı bu ekranı laboratuvarda alpha.81
   arayüzüyle yaklaşık 78 sn boyunca yeniden üretti, alpha.82 arayüzüyle
   görmedi; orada bir bekletme katmanı sayfayı bağlı tuttu. Bu sürümde
   değiştirilmedi.
2. **Güncelleme bildirimi ile kart (sahip bildirdi, Debian sunucusu).** Ayarlar,
   güncellemeler sayfasında, güncellemeden sonra kart v0.1.0-alpha.82'yi kurulu
   gösterirken köşedeki bir bildirim başlangıçtan yaklaşık iki dakika sonra
   (T+02:03) hâlâ "The update is being applied; the panel may be unavailable
   briefly" diyor ve güncellemelerin kilitli olduğunu söylüyordu. İkisi birbirini
   tutmuyordu. D-024'ü ve bilinen-durum kuralını ilgilendirir: uç bir sonuç ile
   sürüyor bildirimi çelişiyor; yani ekran sahibe güncellemenin bitip bitmediğini
   söylemiyor. Bu sürümde değiştirilmedi.
3. **İlk yükleme ekranı (sahip bildirdi; yedinci kayıtta ölçüldü).** `/setup`
   sayfasının soğuk tam yüklemesi, sayfa çizilmeden önce kısa bir an
   "Checking..." ve "Reload CelikPanel" ile tam sayfa "Checking panel access"
   ekranı gösterir. Bilinen-durum kuralını ilgilendirir: sessiz süre geçene ya
   da bir okuma erişimi doğrulamadan yanıtlayana kadar hiçbir şey çizilmemelidir.
   Yedinci kaydın 5. hücresi bunu yayımlanmış kodda, gerçek bir Panel'e karşı
   gerçek bir Chrome'da `/setup`, `/` ve `/settings?section=updates` için
   ölçtü: `RecoveryAccess` kapısı 18 yüklemenin her birinde, hiçbir oturum
   okuması yanıtlanmadan, hızlı bağlantıda yaklaşık 80–100 ms, 2 Mbit/sn ve
   300 ms'ye kısılmış bağlantıda yaklaşık 1,7 sn boyunca bunu boyadı.
   `RecoveryAccess` henüz dönüştürülmemiş bir kapıdır. Ölçülmeyenler: Ubuntu,
   başlıklı tarayıcı, telefon görünümü, Türkçe, HTTP önbelleği açık yükleme.
   Bu sürümde değiştirilmedi.
4. **Kurulum sayfasındaki durdu/sürüyor çelişkisi (sahip bildirdi, Debian
   sunucusu).** Kurulum sihirbazı sayfası en üstte "This operation stopped ... A
   required check needs attention" derken son adım "Verify the prepared
   server - In progress" diyor; neden, kapalı "Checks and how to continue" ve
   "Technical details" bölümlerinin altındadır. D-024'ü ilgilendirir: neden ve
   kimin işlem yapacağı adım listesinden önce gelir ve durmuş bir işlem aynı
   zamanda sürüyor gösterilmez. v0.1.0-alpha.81'de de aynıydı. Bu sürümde
   değiştirilmedi.

### Kurulum sayfasının son denetimi ve güncelleme bildirimi bilineni söyler (2026-10-10)

Bileşen testleri ve yerel geri döngü taklidine karşı gerçek bir Chrome ile
kaynak durumu (`web/tools/browser-inspect`, `finalcheck` ve `updatephase`
senaryoları). Bu girdi için kurulu bir sunucuda hiçbir şey gözlenmedi. Bileşen
testli ve taklit tarayıcılı; gerçek bir sistemde ölçülmedi. Sahibin yukarıdaki
girdisinin ikinci ve dördüncü gözlemini yanıtlar; birinci ve üçüncüsü başka bir
değişikliktir. Kurulum akışı, yönlendirmesi ve önkoşulları (D-021,
[sunucu kurulum planı](SERVER-SETUP-PLAN.tr.md)) değişmedi: yalnız sayfanın
söylediği ve okuduğu tipli durum değişti.

**Sahibin kurulum sayfasının gösterdiği, koddan okunduğu hâliyle.** Son denetimi
beklerken planı "Planı düzenle" ile yeniden açılan bir çalışma
(`POST /api/v1/setup/revise`, `cmd/panel/server_setup_revise.go`),
`server_setup_plan_revised` koduyla `failed` olarak kaydedilir; `verification`
aşaması ve son denetimleri korunur. Sayfa kendine ait bir işaret tutmadığında en
son çalışmayı okur ve bu kaydı hata olarak gösterdi: hata başlığı, genel "Gerekli bir
kontrol tamamlanmadı" cümlesi (kodun cümlesi yoktu) ve "Devam
ediyor" diyen son adım (adım listesi, aşama `verification` olup çalışma
beklemedikçe son adımı sürüyor sayıyordu). Çalışmanın beklediği denetim posta
kimliği denetimiydi (`server_setup_readiness.go`); genel yardımı "Checks and how
to continue" altında kapalıydı. Sahibin sunucusunda kimliğin hangi koşulunun
karşılanmadığı okunmadı; sahip ters DNS'i bildiriyor.

**Metinlerin izlediği kural.** Neden, kimin işlem yapacağı ve sonraki eylem adım
listesinin üstünde ve açık durur. Planı yeniden açıldığı için durmuş bir
çalışma ne hatadır ne de sürüyordur. Son denetim sahibi mi (tipli neden), başka
bir gereksinimi mi beklediğini, yoksa okunamadığını söyler. Başarısız adım
"Başarısız", durmuş bir çalışmanın hiç ulaşmadığı adım "Başlamadı" der.
Güncelleme bildirimi ve güncelleme kartı, izlenen güncellemenin son okumasının
ortaya koyduğunu söyler: uygulanıyor, kuruldu ve doğrulanıyor ya da bilinmiyor.

**Posta kimliği denetiminin tipli nedeni (`GET /api/v1/setup`,
`GET /api/v1/setup/operation`).** `action_required` durumundaki `mail_identity`
denetimi ek olarak `reason` ve `vars` taşır: denetimin okuduğu sırayla
karşılanmayan ilk koşul ve andığı değerler. `server_address_not_public`,
`mail_name_differs`, `reverse_dns_mismatch`, `forward_dns_mismatch` ve, bu
değişikliğin ikinci okumasından sonra, plandaki posta sunucusu adı tam bir
sunucu adı olmadığında `mail_name_not_canonical` (ad düz bir DNS adıysa
`name`). Hazır denetim ikisini de taşımaz, Agent'ın yanıtlayamadığı denetim de
taşımaz; onlardan önce yazılmış kayıt genel cümlesini korur. Durum ve kod,
aşağıdaki yanıtsız sorgu dışında değişmedi.

**Yanıt alamayan ters DNS sorgusu eksik değil, bilinmeyendir (bu değişikliğin
ikinci okuması, 2026-10-10).** Önceden iki genel çözümleyici de yanıt
vermediğinde Agent hatayı düşürüyordu (`cmd/agent/mail_health_rpc.go`,
`mail_health_dns.go`): PTR boş kalıyor, Panel `reverse_dns_mismatch`
bildiriyor ve sayfa PTR olmadığını söylüyordu. Agent'ın sağlık yanıtı artık ek
olarak `reverse_dns_lookup` (`looked_up` ya da `failed`) ve başarısız olduğunda
`reverse_dns_lookup_error` (`timeout`, `no_resolver`, `refused` ya da `other`;
çözümleyicinin kendi metni aktarılmaz) taşır. Çözümleyicinin "böyle bir ad yok"
yanıtı (NXDOMAIN), hem PTR hem sunucu adının adresi için bir yanıttır; böylece
doğrulanmış yokluk doğrulanmış yokluk olarak kalır. Sorgu başarısız olduğunda ve
önceki koşullar (kurallı ad, genel adres, posta adı) sağlandığında denetim
`unknown`, kodu `mail_identity_unavailable`, nedeni `reverse_dns_unknown`
(`ip`, `error`) olur; sayfa aşağıdaki cümleyi söyler ve son adım "Sizi
bekliyor" değil "Kontrol edilemedi" der. Bu değişiklikten önceki bir Agent
sorgu alanı göndermez; onun boş PTR'si hâlâ `reverse_dns_mismatch` olarak
bildirilir; bu nedenin cümlesi artık bir sonuç iddia etmez ("doğrulanamadı").
Eşleşen bir PTR'den sonra ileri sorgunun başarısız olması da aynı biçimde, ters
DNS sorgulanamadı diye bildirilir; iki sorgu birbirinden ayrılmaz. Algılanamayan
adres algılanamadı diye yazılır (`addressMissing`).

- `setup.check.mailIdentity.reverseDNS`
  TR: "Bu sunucunun {ip} adresinin ters DNS (PTR) adı {ptr}; posta sunucuları
  {hostname} bekler. Bunu CelikPanel’de değil, sunucu sağlayıcınızda
  ayarlarsınız. Sağlayıcınızın kontrol panelinden ayarlayın ya da destek
  ekibinden {ip} için {hostname} PTR kaydını ayarlamasını isteyin."
- `setup.check.mailIdentity.reverseDNSMissing` TR: "{ip} için bir ters DNS
  (PTR) adı doğrulanamadı; posta sunucuları {hostname} bekler. ..." (önceden:
  "... ters DNS (PTR) adı bulunamadı; ...").
- `setup.check.mailIdentity.reverseDNSUnknown` (yeni) TR: "{ip} adresinin ters
  DNS kaydı şu an sorgulanamadı; bu, kaydın ayarlı olup olmadığını göstermez.
  Gereksinimleri tekrar kontrol edin."
- `setup.check.mailIdentity.forwardDNS` TR: "... {hostname} adının DNS
  kayıtlarını yönettiğiniz yerde A kaydını {ip} olarak ayarlayın, sonra
  gereksinimleri tekrar kontrol edin."
- `setup.check.mailIdentity.mailName` / `.mailNameUnread` TR: "... Planı
  inceleyin, posta sunucusu adını orada düzeltin ve kurulumu yeniden
  başlatın." ("Postfix myhostname" yapılandırma anahtarı artık anılmaz).
- `setup.check.mailIdentity.address` / `.addressMissing` TR: "... Sunucu
  sağlayıcınızdan bu sunucuya ulaşan genel bir IPv4 adresi isteyin, sonra
  gereksinimleri tekrar kontrol edin."
- `setup.check.mailIdentity.notCanonical` (yeni) TR: "Plandaki posta sunucusu
  adı {name}, tam bir sunucu adı değil (mail.example.com gibi). Planı
  inceleyin, adı düzeltin ve kurulumu yeniden başlatın." (`.notCanonicalUnread`
  adsız).
- `setup.check.notRead`
  TR: "{check}: şu an kontrol edilemedi; bu yüzden karşılanıp karşılanmadığı
  bilinmiyor. Bu, gereksinimin karşılanmadığı anlamına gelmez." (önceden: "...
  denetlenemedi; ... Bu, bir şeyin eksik ya da durmuş olduğu anlamına gelmez.")

**Planı yeniden açıldığı için durmuş çalışma.**

- `setup.guide.revisedTitle` TR: "Kurulum durdu: planı yeniden açıldı"
- `setup.guide.revised` TR: "Bu kurulum çalışması, planı düzenlemek için
  yeniden açıldığından durdu. Bu bir hata değildir: hiçbir şey geri alınmadı ve
  kurulmuş bileşenler olduğu gibi kalır. Hiçbir şey kendiliğinden devam etmez."
- `setup.guide.revisedChecks` TR: "Durduğunda son kontrol hâlâ şunu
  bekliyordu:" ve ardından açık denetim başına bir satır.
- `setup.guide.revisedNext` TR: "Sonraki adım: planı inceleyip yeniden
  başlatın. Son kontrol o zaman yeniden çalışır." Yanındaki düğme mevcut
  "Düzeltilmiş planı incele" düğmesidir. "Teknik ayrıntılar" yalnız sunucunun
  satırını tutar.

**Bekleyen son denetim.** `setup.guide.verificationWaiting` TR: "Bütün kurulum
adımları bitti. Kurulum, son kontrolünde şunu bekliyor:", açık denetimler,
genel yardımları (artık kapalı değil), sonra `setup.guide.verificationResume`
TR: "Kurulum kendiliğinden yeniden kontrol eder ve bütün kontroller geçince
tamamlanır. Hemen kontrol etmek için Gereksinimleri tekrar kontrol et
düğmesini kullanın." Çalışma beklerken yürütücü denetimleri 20 saniyede bir
yeniden okur.

**Adımın durum sözcüğü.** "Sizi bekliyor", "Gereksinimler bekleniyor"
(değişmedi), "Kontrol edilemedi", "Başarısız", "Durduruldu", "Başlamadı".
Birkaç denetim açıkken, birinin sahibin işlem yapmasını isteyen tipli nedeni
varsa (`action_required`) "Sizi bekliyor" kullanılır; açık her denetim yine
adımların üstünde listelenir. İkinci okumadan beri son denetimin yeni Türkçe
metinleri, düğmesi "Gereksinimleri tekrar kontrol et" gibi "kontrol" der
(önceden "denetim/denetle/Denetlenemedi"; `setup.check.name.other` TR
"Gerekli bir kontrol", kart satırlarında "Güncelleme kontrolü").

**Güncelleme bildirimi ve kart (`GET /api/v1/panel/update/status`).** Agent'ın
kaydı, yeni Panel başladıktan sonra güncelleyici çıkıp son kanıtı geçene kadar
`running` kalır (`cmd/agent/system_update_worker_linux.go`). Bildirim her
`running` okumasında ve hiçbir okuma yapılmadan önce yer tutucu olarak
`panelUpdate.running` diyordu (`SystemUpdateOperation.tsx`); kart ise yanıt
veren Panel'in çalıştırdığı sürümü okuyordu (`/api/v1/panel/version`): bu
aralıkta ikisi çelişiyordu. Durum yanıtı artık, kayıt `running` iken yanıt veren
Panel'in sürümü ve commit'i güncellemenin hedefiyle aynıysa (arşiv özeti ve
sıra numarası karşılaştırılmaz), ek olarak `phase: "verifying"` taşır.

- `panelUpdate.tracking.verifyingTitle` TR: "Güncelleme kuruldu, doğrulanıyor"
- `panelUpdate.tracking.verifying` TR: "{version} kuruldu ve bu panel onu
  çalıştırıyor. Güncelleme doğrulanıyor ve henüz bitmedi; bu bildirim onu
  kendiliğinden izler. Bir şey yapmanız gerekmiyor." (son cümle ikinci okumada
  eklendi; `panelUpdate.card.verifying` sonuna da; `panelUpdate.card.unknown`
  sonuna "İkinci bir güncelleme başlatmayın.")
- `panelUpdate.tracking.unknown` TR: "Bu güncellemenin durumu şu an okunamadı;
  bu yüzden hâlâ sürüp sürmediği ya da bitip bitmediği bilinmiyor. Bu bildirim
  kendiliğinden yeniden okur; başka bir güncelleme başlatmayın." Başarısız
  okumanın nedeni (bağlantı, yeniden başlatma) altındaki satırdır.
- `panelUpdate.tracking.reading` TR: "Bu güncellemenin durumu sunucudan
  okunuyor…" (ilk okumadan önce; orada "uygulanıyor" yerine geçer).
- Kart: geçerli sürümün yanında "kuruldu, doğrulanıyor" ve bir durum satırı
  (`panelUpdate.card.verifying`, `.applying`, `.reading`, `.unknown`). Bitmiş
  kayıt ne bildirim ne satır bırakır (değişmedi: sayfa bir kez yeniden yüklenir).
- `panelUpdate.lastRead` TR: "Son okuma". Güncelleme penceresindeki saat,
  "UTC" etiketli tarayıcı yerel saatiydi; artık arayüz dilinde, dilimiyle
  yazılmış yerel saattir (örneğin "18:53:39 GMT+3").

**Sınırlar.** Bileşen testleri (`web/tests/setup-final-check-mounted.test.mjs`,
`web/tests/update-tracking-mounted.test.mjs`,
`cmd/panel/known_state_gates_test.go`) ve geri döngü taklidine karşı gerçek bir
Chrome; masaüstü ve telefon, İngilizce ve Türkçe. Ölçülmedi: ters DNS'i yanlış
olan gerçek bir sunucu (tipli neden gerçek bir Agent'tan okunmadı), sahibin kendi
kaydı, gerçek bir güncellemenin doğrulama aralığı, telefonda köşe bildiriminin
kartın satırını örtmesi (taklitte örttü; değiştirilmedi). Bildirimi sekmenin
yüklediği arayüz çizer: önceki sürümü çalıştıran bir sekmeden başlatılan
güncelleme `phase` alanını yok sayar ve eski cümleyi korur; yeni metin bu
değişiklikten sonra yüklenen bir sayfadan başlatılan güncellemeden itibaren
geçerlidir. Burada ilk kaydedilen ters DNS açığı ikinci okumayla kodda
kapandı (yanıt alamayan sorgu, sınıfıyla birlikte bilinmeyen olarak bildirilir):
bileşen testli (`cmd/agent/mail_health_dns_test.go`,
`cmd/panel/known_state_gates_test.go`, bağlanmış test) ve taklit tarayıcılı;
gerçek bir sistemde ölçülmedi ve çözümleyicileri yanıt vermeyen gerçek bir
Agent'tan okunmadı.

### İlk sayfa yüklemesinde yanıtlanmamış erişim sayfası yok; bekletme katmanı okuduğu nedeni söyler (2026-10-10)

Bileşen testleri ve geri döngü taklidine karşı bir tarayıcı koşusuyla kaynak
durumu; konuk yok, kurulu sunucu yok. Bileşen testli ve taklit tarayıcılı;
gerçek bir sistemde ölçülmedi. Yedinci gerçek sistem kaydının
(`deploy/e2e/release-recovery/evidence/set7-20261010/`) iki bulgusunu karşılar:
hücre 5 (yukarıdaki girdideki sahibin üçüncü gözlemi) ve hücre 1'in gözlemi
(yalnız sözcükleri; sayfayı değiştiren alpha.81 arayüzü değişmedi). Mekanizma ve
sözleşme maddeleri aynı tarih ve başlıklı
[dayanıklılık sözleşmesi](RESILIENCE-CONTRACT.tr.md) girdisindedir.

**Ekranda ne değişir.**

- *Soğuk tam sayfa yüklemesi, oturum, hazır olma ya da ilk lisans okuması
  yanıt vermemişken:* ilk 1,5 sn yalnızca boş sayfa zemini (bekletme
  katmanıyla aynı sessiz süre): başlık, cümle, düğme ya da kendine ait bir
  gösterge yok. Bu sürede yanıt veren okuma geride bir şey bırakmaz; erişimi
  doğrulamadan yanıt veren okuma (oturum yok, Panel başlıyor, okuma başarısız)
  zemini hemen, her zamanki sayfasıyla değiştirir.
- *Aynı okumalar 1,5 sn sonra hâlâ yanıtsız* (hiçbir şey başarısız olmadı):
  `recovery.checkingTitle`, TR "Panel erişimi kontrol ediliyor" · EN "Checking
  panel access"; yeni `recovery.waitingHelp`, TR "Panel henüz yanıt vermedi.
  Yanıt verir vermez CelikPanel açılır; bir şey yapmanız gerekmiyor." · EN "The
  Panel has not answered yet. CelikPanel opens as soon as it does; you do not
  need to do anything."; kontrol düğmesi (bir okuma sürerken meşgul,
  `recovery.checking`). "CelikPanel’i yeniden yükle" artık hemen sunulmaz;
  yarım dakika sonra (bu girdi önce sessiz sürenin bitiminden, beklemeyi
  gösteren sayfa tarafından saydı; **2026-10-10'da değiştirildi, aşağıdaki
  "Dokuzuncu gerçek sistem kaydından sonra" bölümüne bakın: yarım dakika sayfanın
  ilk beklemesi için sayfa yüklemesinden sayılır ve cümle yeniden yazıldı**)
  yeni `recovery.waitingProlonged`, ilk sözleriyle TR "Bu, yarım dakikadan uzun sürdü. CelikPanel
  kendiliğinden kontrol etmeyi sürdürür; dilerseniz yeniden de
  yükleyebilirsiniz." · EN "This has taken longer than half a minute.
  CelikPanel keeps checking by itself; you can also reload it." ile
  `app.reload`. Önceden sayfa ilk karesinden itibaren `recovery.checkingHelp`
  ("Oturumunuz ve panelin hazır olma durumu doğrulanıyor…"), "Kontrol
  ediliyor…" ve "CelikPanel’i yeniden yükle" gösteriyordu.
- *Oturum ve hazır olma doğrulanmış, arayüzün kendisi 1,5 sn sonra hâlâ
  yükleniyor:* yeni `recovery.loadingTitle`, TR "CelikPanel açılıyor" · EN
  "Opening CelikPanel"; `recovery.loadingHelp`, TR "Oturumunuz doğrulandı ve
  Panel hazır. Arayüz hâlâ yükleniyor ve kendiliğinden açılır." · EN "Your
  session is confirmed and the Panel is ready. The interface is still loading
  and opens by itself." Kontrol düğmesi yok (okunacak bir şey yok); yeniden
  yükleme yarım dakika sonra, ikinci okumadan beri kendi cümlesiyle:
  `recovery.waitingProlongedLoading`, TR "CelikPanel hâlâ yükleniyor;
  kendiliğinden açılır. Bu sayfa böyle kalırsa yeniden yükleyin." · EN
  "CelikPanel is still loading; it opens by itself. If this page stays like
  this, reload it." (önceden yükleme beklemesi, CelikPanel'in kontrol etmeyi
  sürdürdüğünü söyleyen `recovery.waitingProlonged` cümlesini kullanıyordu).
  Önceden bu durum "Panel erişimi kontrol ediliyor" diyordu.
- *Açıklanmış bir bekleme*, aynı yüklemenin bir sonraki kapısı devraldığında
  (kurtarma sayfasının altında arayüzün gelmesi, oturum okumasından sonra
  lisans okuması) yeniden gizlenmez.
- *Açık bir sayfanın üzerindeki bekletme katmanı, okumanın gösterdiği nedeni
  söyler.* Lisans metni (`accessHold.licenseTitle`/`licenseHelp`, değişmedi)
  yalnızca Panel yanıt verdiğinde ve okunamayan şey lisans sonucu olduğunda ya
  da bir istek lisans kararı olmadığı için reddedildiğinde kullanılır
  (gövdesi çözümlenemeyen bir başarı durumu da aynı sayılır, Panel'in yanıtı
  olarak: `LicenseOnboarding.tsx` nedeni çözümlemeden önce ayarlar).
  Panel'den yanıt yok: `accessHold.availabilityTitle`, TR "Panel az önce yanıt
  vermedi" · EN "The Panel did not answer just now" (değişmedi). Panel
  başladığını söylüyor: `recovery.startingTitle` (değişmedi). Bu tarayıcıdan son
  30 dakika içinde başlatılan bir güncelleme bitişini kaydetmemişken yanıt yok
  (yeni; ikinci okumada düzeltilen sözcüklerle): `accessHold.updateTitle`, TR
  "Panel yanıt vermiyor; bir güncelleme onu yeniden başlatıyor olabilir" · EN
  "The Panel is not answering; an update may be restarting it";
  `accessHold.updateHelp`, TR "Bu tarayıcıdan bir güncelleme başlatıldı ve
  bitişi burada henüz görülmedi. Güncelleme uygulanırken Panel yeniden başlar;
  bu yüzden kısa bir süre yanıt vermeyebilir. Lisansın geçerli olup olmadığı
  Panel yanıt verene kadar bilinmiyor; bu konuda hiçbir karar verilmedi." · EN
  "... Whether the license is valid is not known until the Panel answers;
  nothing about it has been decided." (ilk biçim "güncelleme sırasında" ve "Bu
  bir lisans sorunu değildir" diyordu; okumanın ortaya koymadığı bir nedeni ve
  bir lisans hükmünü iddia ediyordu). Devam satırı ve kontrol eylemi değişmedi.
  Tarayıcının kendi güncelleme kaydı yalnızca bu sözcükleri seçer; hiçbir
  zaman sunucu sonucu olarak gösterilmez. Güncellemeyi yalnız güncellemenin
  başlangıcından sonraki 30 dakika içinde anar (kaydın `created_at` alanı;
  `savedUpdateUnfinished`, `UPDATE_CAUSE_WINDOW_MS`); daha eski, başlangıç
  zamanı olmayan ya da başlangıcı gelecekte görünen kayıt genel "Panel az önce
  yanıt vermedi" cümlesini bırakır. İkinci okumadan önce kaydın yaş sınırı
  yoktu; bitişi hiç görmeyen bir tarayıcı güncellemeyi sonraki her kesinti için
  anabilirdi. Kaydın anahtarı (`celikpanel.system-update-operation.v1`) bir kez,
  `lib/recoveryObservation.ts` içinde tanımlanır ve güncelleme izleyicisi onu
  içe aktarır.
- *Hiçbir şeyin yerini almayan tam sayfa* (bir şey bağlanmadan ilk lisans
  okuması başarısız) aynı kararı kullanır: yanıt yoksa "Panelin hazır olma
  durumu kontrol edilemedi", başlayan Panel için "Panel başlatılıyor", "Lisans
  durumu kontrol edilemedi" yalnızca okunamayan bir lisans sonucu için.

**Ne değişmedi.** Bilinen olumsuzlar (oturum yok: giriş; bilinen lisans
kararı: etkinleştirme; Panel başlıyor; yüklenemeyen arayüz) ekranı eskisi gibi,
hemen değiştirir. Arayüz yüklenirken ya da yüklenemedikten sonra ulaşılan,
kapalı ya da başlayan Panel için kurtarma sayfası okuması yanıt verir vermez
gösterilir. Erişim kararları, geçerlilikleri, okumalar ve aralıkları
değişmedi; istek eklenmedi.

**Kanıt.** Bileşen testleri: `web/tests/recovery-access-runtime.test.mjs`
(soğuk yükleme, bekleme durumu, bilinen olumsuzlar, kapılar arası devir,
gerçek oturum okumalarıyla kurtarma yolu), `web/tests/access-hold-runtime.test.mjs`
(ilk lisans okuması; bitmemiş güncelleme kaydı olan ve olmayan dokuz okuma
sonucu için bekletme nedeni, 30 dakikadan eski ve başlangıç zamanı olmayan kayıt
dahil; pencerenin sınırları). İkinci okumanın ekranlarına aynı taklit
tarayıcıda bakıldı (`finalcheck`, `updatephase`, `waitcopy` senaryoları,
masaüstü, İngilizce ve Türkçe). Geri döngü taklidine karşı tarayıcı koşusu
(`web/tools/browser-inspect`, `coldload` ve `coldslow` senaryoları, 2 Mbit/sn
ve 300 ms'ye kısılmış Chrome, okumalar 300 ms yavaşlatılmış): yayımlanmış kod
"Panel erişimi kontrol ediliyor" kapısını `/setup`, `/` ve
`/settings?section=updates` üzerinde yaklaşık 1,4 sn çizdi (o koşunun konsol
çıktısı depoda tutulmaz; yedinci kayıt aynı kısıtlamada gerçek bir Panel'de
yaklaşık 1,7 sn ölçtü); bu değişiklikle üç
yüklemenin hiçbiri uygulamadan önce bir cümle çizmedi (zemin, açılış
göstergesi, zemin, sonra sayfa); oturum okuması 2,5 sn tutulduğunda açıklanmış
bekleme sessiz süreden sonra göründü ve sayfa kendiliğinden açıldı.
**Ölçülmedi:** konuktaki gerçek bir Panel (set7 yöntemi), kurulu bir sunucu,
HTTP önbelleği açıkken yükleme, gerçek bir güncelleme sırasında bekletme
katmanı. Dil yükleyicisinin metinsiz açılış göstergesi değişmedi.

**Dokuzuncu gerçek sistem kaydından sonra (2026-10-10).** Dokuzuncu gerçek
sistem kaydı (`deploy/e2e/release-recovery/evidence/set9-20261010/`, hücre 2;
konukta gerçek bir Panel'e karşı gerçek Chrome, arayüz `7c3a05809`'dan
derlendi) bu girdiyi ilk kez gerçek bir sistemde ölçtü. Soğuk yükleme geçer:
önce zemin, sessiz süreden sonra yukarıdaki açıklanmış bekleme; üç yolda,
İngilizce ve Türkçe (oturum okuması 2,5 sn tutuldu). Her oturum okuması 35 sn
tutulduğunda bu girdinin kaldırmadığı daha eski bir yol bulundu: oturum
okumasının kendi 15 sn sınırı (`web/src/auth/usePanelSession.ts`, 15000 ms
sonra `AbortController`) oturumu "okunamadı" yaptı; sayfa 15,18 sn'de "Oturumunuz
kontrol edilemedi" dedi, "Panel erişimini kontrol et" ve "CelikPanel’i yeniden
yükle" ile; 25,2 sn'deki kendiliğinden yeniden okuma `recovery.checkingHelp`
("Oturumunuz ve panelin hazır olma durumu doğrulanıyor…") cümlesini yeniden
yükleme ile gösterdi; `recovery.waitingProlonged` hiç görünmedi. Kaynakta
düzeltildi:

- *Yanıt vermemiş erişim okuması için tek sıra,* uygulama üzerinden ve kurtarma
  yolu üzerinden açılan sayfada: 1,5 sn'ye kadar zemin; meşgul denetimle
  açıklanmış bekleme; 15 sn'de hâlâ bilinmeyen, asla hata değil: yeni
  `recovery.waitingLong`, TR "Panel bir süredir yanıt vermiyor. CelikPanel
  kendiliğinden kontrol etmeyi sürdürür; dilerseniz şimdi de kontrol
  edebilirsiniz." · EN "The Panel has not answered for a while. CelikPanel keeps
  checking by itself; you can also check now.", etkin yeni `recovery.checkNow`
  ile, TR "Şimdi kontrol et" · EN "Check now" (bir okuma daha; kendiliğinden
  yeniden okuma sürerken basılırsa o okuma bitene kadar "Kontrol ediliyor…"
  gösterir ve ikinci bir okuma başlatmaz; kendiliğinden yeniden okumanın kendisi
  meşgul çizilmez); 30 sn'de `recovery.waitingProlonged` ve "Şimdi kontrol et"in
  yanında "CelikPanel’i yeniden yükle". `recovery.waitingProlonged` artık TR
  "Bu, yarım dakikadan uzun sürdü. Dilerseniz CelikPanel’i yeniden de
  yükleyebilirsiniz; Panel yine yanıt vermezse sunucu yöneticisi CelikPanel
  hizmetinin çalıştığını denetler." · EN "This has taken longer than half a
  minute. You can also reload CelikPanel; if the Panel still does not answer,
  the server administrator checks that the CelikPanel service is running." der
  (ikinci tur; üstündeki cümle CelikPanel'in kontrol etmeyi sürdürdüğünü zaten
  söyler).
- *15 sn ve 30 sn sayfa yüklemesinden sayılır* (gezinme başlangıcı), sayfanın
  ilk beklemesi için; sonraki bir bekleme için oturum açıldıktan sonraki ilk
  okumadan. Yeniden okumalar ve aynı yüklemenin sonraki kapısı onları asla
  yeniden başlatmaz (`web/src/lib/quietRead.ts` içinde `useAccessWaitStage`).
  Bu, yukarıdaki "sessiz sürenin bitiminden, beklemeyi gösteren sayfa
  tarafından sayılır" ifadesinin yerini alır; arayüz yükleme beklemesi o
  sayımı korur.
- *Hatayla yanıt veren okuma,* ne zaman olursa olsun, hemen bilinen olumsuz
  sonuçtur ve sayfa okunanı adlandırır: yeni `recovery.failure.network`, TR
  "Panel’e bağlantı, yanıt gelmeden kurulamadı (reddedildi, kapandı ya da
  ulaşılamadı). Bu sürerse sunucu yöneticisi CelikPanel hizmetinin çalıştığını
  denetler." · EN "The connection to the Panel failed before it answered
  (refused, closed or unreachable). If this continues, the server administrator
  checks that the CelikPanel service is running."; `recovery.failure.status`, TR
  "Sunucu HTTP {status} hatasıyla yanıt verdi. Bu sürerse sunucu yöneticisi
  CelikPanel hizmetini ve günlüğünü denetler." · EN "The server answered with
  HTTP error {status}. If this continues, the server administrator checks the
  CelikPanel service and its log." (ikisi de ikinci tur: bağlantı cümlesi artık
  yalnız iki neden saymıyor, kod sunucunundur ve Panel'in önündeki bir vekil
  sunucu olabilir); `recovery.failure.invalid`,
  TR "Panel yanıt verdi, ancak bu sayfa yanıtı okuyamadı. CelikPanel’i yeniden
  yüklemek, Panel’e uyan arayüzü yükler." · EN "The Panel answered, but this
  page could not read the answer. Reloading CelikPanel loads the interface that
  matches the Panel." Hangisi: isteğin kendisinin başarısız olması (`fetch`ten
  gelen `TypeError`: reddedildi, kapandı, ulaşılamadı ya da tarayıcının reddettiği
  bir sertifika) `network`; HTTP hata kodu `status` (`api.me`
  `ApiResponseError` fırlatır; `usePanelSession.ts:14-18`, `:55-58`); geri kalan
  her şey, beklenen JSON olmayan bir gövde dahil, `invalid`. `network`, yanıttan
  önce başarısız olan her isteği kapsar (cümle artık "reddedildi, kapandı ya da
  ulaşılamadı" der; reddedilen bir sertifika da böyle bir nedendir). "Oturumunuz
  kontrol edilemedi" ve "Panelin hazır olma durumu kontrol edilemedi" yalnız
  böyle yanıtlanmış bir hata için kalır (ikinci turdan beri önceki bir yanıttan
  sonra da, sonraki madde); `recovery.checkingHelp` yalnız o
  sayfa doğrulanmış oturum olmadan yeniden okurken (`RecoveryAccess.tsx:188`,
  `waiting`) ve bekletme katmanının sözleri henüz yüklenmemişken yedek olarak
  (`AccessHold.tsx:147`) kalır.
- *Önceki bir yanıttan sonra sınırına ulaşan okuma (D-025 ilke 2; ikinci tur,
  2026-10-10; ilk turun açık maddesi).* Şimdiye dek herhangi bir okuma yanıt
  verdikten sonra kendi 15 sn sınırına ulaşan sonraki okuma, önceki okumanın
  nedeniyle bilinen olumsuz sonuç ("Oturumunuz kontrol edilemedi" ya da "Panelin
  hazır olma durumu kontrol edilemedi") olarak çiziliyordu. Artık sınıra
  ulaşmak her zaman bilinmeyendir: `usePanelSession`, son okumanın sınırına
  ulaştığını kaydeder (`limitHit`; yalnız okumanın kendi zamanlayıcısı onu
  kuşağı güncelken kestiğinde konur, her yanıtla ve oturum açmayla temizlenir),
  önceki bir okuma yanıt vermiş olsun olmasın `unanswered` onun için doğrudur
  ve iki üst bileşen önceki gibi `checking` geçirir. Aynı bekleme sırası, o
  okumanın başladığı andan sayılarak uygulanır (`web/src/lib/quietRead.ts`
  içinde `beginAccessWaitAt`): "Şimdi kontrol et" hemen (okuma 15 sn önce
  başladı), yarım dakika cümlesi ve yeniden yükleme 15 sn sonra; yeniden
  okumalar hiçbir şeyi yeniden başlatmaz; bir yanıt gösteren sayfanın üzerinde
  boş sessiz süre olmaz (`afterAnswer`). Önceki yanıtlanmış bir hata yalnız
  beklemenin altında bilinen son durum olarak adlandırılır: yeni
  `recovery.lastKnown`, TR "Bu beklemeden önce bilinen son durum: {cause}" · EN
  "Last known, before this wait: {cause}", hatanın kendi cümlesiyle; asla
  güncel karar olarak değil. Önceki olumlu bir yanıt ("başlıyor") hiçbir şey
  adlandırmaz. Sonraki yanıt beklemeyi bitirir ve hemen çizilir. Bağlı
  sayfaların üzerindeki bekletme katmanı değişmedi.
- *Değişmeyen:* bağlı sayfaların üzerindeki bekletme katmanı, okumalar,
  sınırları ve aralıkları; istek eklenmedi.

Kanıt: `web/tests/recovery-access-runtime.test.mjs` (15 sn ve 30 sn
aşamaları, hiçbir şeyi yeniden başlatmayan ve ikinci okuma başlatmayan yeniden
okuma, nedeniyle yanıtlanmış hatalar, soğuk yükleme ve bilinen olumsuz sonuçlar
önceki gibi); taklit tarayıcı (`coldslow35`, `/settings?section=updates`, her
oturum okuması 35 sn tutuldu, kısıtlamasız, İngilizce ve Türkçe, ekran
görüntülerine bakıldı): 1,6 sn'de "Kontrol ediliyor…" ile açıklanmış bekleme;
15,2 sn ve 25,2 sn'de "Şimdi kontrol et" ile "bir süredir yanıt vermiyor";
31,0 sn'de aynısı, yarım dakika cümlesi ve "CelikPanel’i yeniden yükle" ile.
İkinci tur: aynı dosyada yanıttan sonra sınırına ulaşan okumanın testi (Panel
başlıyor; oturum okuması 503 ile yanıt verdi) ve taklit tarayıcı (`a83session`,
sonraki okumalar tutulmuş `/`, masaüstü ve telefon, İngilizce ve Türkçe, ekran
görüntülerine bakıldı): yaklaşık 4 sn'de yanıt ("Panel başlıyor" / "Oturumunuz
kontrol edilemedi" ile "Sunucu HTTP 503 hatasıyla yanıt verdi…"); 26,5 sn'de,
10 sn'deki yeniden okuma sınırına ulaştıktan sonra "Panel erişimi kontrol
ediliyor", "bir süredir yanıt vermiyor", etkin "Şimdi kontrol et" ve hata için
"Bu beklemeden önce bilinen son durum: Sunucu HTTP 503 hatasıyla yanıt
verdi…"; 41 sn'de yarım dakika cümlesi ve yeniden yükleme. **15 sn/30 sn yolu,
yanıttan önce ve sonra, bileşen testli ve taklit tarayıcılı; gerçek bir
sistemde ölçülmedi.**

*Kurtarma hizmet çalışanı (service worker): neden on birinci kayıtta
daraltıldı (set11, hücre E, 2026-10-11); mekanizma çıkarımdır.* Neden, ürün
değil, laboratuvar tarayıcısının uzun bir Windows yolundaki diskte duran Chrome
profiline daraltıldı. Oturum açılmış bağlamda çalışanın kaydı şu hatayla
başarısız oldu: "Failed to execute 'open' on 'CacheStorage': Unexpected
internal error" (`installing → redundant`); başka bir konukta, kısa bir yoldaki
profil onu kaydetti ve Panel durdurulduğunda ürünün çevrimdışı sayfasını
("The panel connection is unavailable") gösterdi. Bu, kontrollü bir
karşılaştırma değildir: farklı bir konuk ve tarayıcı süreciydi. Yol uzunluğunun
(Windows'un 260 karakter sınırı) mekanizma olduğu hatadan, yol hesabından ve
kısa yol sonucundan çıkarılmıştır; yolu adlandıran bir Chrome satırından
okunmadı ve kayıt karakter sayısı vermez. 2026-10-11 tarihli kayıttan beri canlı
tarayıcı araçları kısa profiller oluşturur ve 120 karakterden uzun bir yolu
reddeder (`web/tools/browser-inspect/profile-dir.mjs`). Ölçülmedi: tarayıcının
sabitleme olmadan güvendiği bir sertifika; öteki konukta uzun yol. Aşağıdaki,
yazıldığı gibi korunan önceki gözlemdir.

*Gözlem (2026-10-10), burada değiştirilmedi.*
Panel durdurulduğunda dokuzuncu kayıt (hücre 4c) Chrome'un kendi hata sayfasını
gördü; çünkü `navigator.serviceWorker.getRegistration('/')` bir kayıt bulmadı;
yedinci kayıt da onun denetlediği bir sayfa görmedi. Arayüz
`/recovery-worker.js`'i `/` kapsamıyla yalnız güvenli bağlamda kaydeder
(`web/src/lib/recoveryShell.ts`; üretimde açılışta ve bir güncelleme
başlatılmadan önce çağrılır); Panel dosyayı web kökünden sunar
(`cmd/panel/frontend.go`, yoksa 404) ve bu kapsam için
`Service-Worker-Allowed` başlığı gerekmez. Olası nedenler, hiçbiri
kanıtlanmadı: (1) Chrome, betiği sertifika hatası olan bir bağlantı üzerinden
alınan hizmet çalışanını kaydetmeyi reddeder; laboratuvarın kendinden imzalı
sertifikası yalnız SPKI sabitlemesiyle kabul edilir ve bu hâlâ bir hata
sayılabilir; (2) kayıt ya da çalışanın kurulumu başarısız oldu ve neden atıldı
(`recoveryShell.ts` her reddi sessizce yakalar); (3) düzenek kaydı her
yüklemede yeni bir tarayıcı bağlamında, o yüklemede başlayan kayıt bitmeden
okur. Kesinleştirmek için: laboratuvar tarayıcısında tam bir yüklemeden sonra
kaydı açıkça çağırıp reddin adını ve iletisini, kayıtları
installing/waiting/active durumlarıyla ve `/recovery-worker.js`'in durum kodunu
ve türünü kaydetmek; sabitleme olmadan güvenilen bir sertifikayla (güven
deposunda bir laboratuvar yetkilisi) yinelemek.
Dokuzuncu kaydın girişinde bir olgu daha var; kayıt onu üç nedenden hiçbirine
bağlamıyor (ne açıklıyor ne dışlıyor): hücre 4a'nın oturumsuz üç yüklemesini
(yeni bir tarayıcı bağlamı) bir hizmet çalışanı *denetliyordu*
(`negative/loads.jsonl`, `where.sw_controlled: true`; `/` ve
`/settings?section=updates` için belge ve `recoveryObservation-*.js` çalışandan
geldi, `sw: true`), oturum açılmış bağlamların hiçbir sayfası ise
denetlenmiyordu. Çalışanın neden birinde kaydolup ötekinde kaydolmadığı
belirlenmedi ve hücre 4c böyle bir bağlamda tekrarlanmadı: kayıtlı çalışanla
durmuş Panel davranışı on birinci kayda (yukarıda) dek **ölçülmedi** olarak
kaldı.

### Sahibin değiştirdiği site yapılandırma dosyası korunur ve adlandırılır; seçimi sahip yapar (2026-10-10)

Bileşen testleri ve loopback sahte sunucuya karşı gerçek Chrome ile kaynak
durumu; konukta koşu yok, kurulu sunucu yok (D-031; D-022; D-024). Sekizinci
gerçek sistem kaydı (`deploy/e2e/release-recovery/evidence/set8-20261010/`)
yayımlanmış alpha.82'yi Debian 13, Ubuntu 24.04 ve Arch'ta ölçtü: sahibin bir
sitenin nginx sanal konağında yaptığı değişiklik, Panel'in sonraki başlangıcında,
yeniden başlatılmasında ya da Genel kaydında sessizce eziliyordu; sahibin
kaldırdığı sanal konak yeniden yazılıyordu; kilitli bir dosya (`chattr +i`) tüm
başlangıç toplu işini bozuyor ve etkin bağlantısını kaybediyordu; kaydetme
günlüğe satır yazmıyordu; her başlangıç değişmemiş dosyaları yeniden yazıp
nginx'i yeniden yüklüyordu.

**Sahibin şimdi gördüğü.** Her üretimden önce (başlangıç, ayarlar, sertifika,
barındırma türü, PHP sürümü, oluşturma, içe aktarma) Agent dosyayı
sınıflandırır. Yalnız CelikPanel'in kendi değişmemiş metni değiştirilir;
sahibin değiştirdiği, yenisiyle değiştirdiği, kaldırdığı ya da kilitlediği dosya
olduğu gibi korunur ve onu değiştirmek isteyen işlem başarı bildirmek yerine
bunu söyler. Alan adı sayfası durumu ve farkı gösterir, seçimi sahip yapar.
Kim yapar: sunucu sahibi (yönetici); hiçbir şey kendiliğinden sürmez.

**Nerede.** Alan adı sayfası → Barındırma → Yapılandırma dosyası (yalnız
yöneticiler; `GET /api/v1/domains/{id}/site-config`). Alan adının sekmelerinin
üstündeki satır (`siteConfig.notice.*`, "Yapılandırma dosyasını aç" ile) ve Alan
Adları listesindeki rozet oraya götürür. Rozet durumu adlandırır: "Yapılandırma
dosyası: seçiminiz gerekiyor" (`siteConfig.list.badge.kept`; sahip düzenlemiş,
yabancı, kökeni bilinmiyor), "Yapılandırma dosyası eksik" (`.missing`),
"Yapılandırma dosyası okunamıyor" (`.unreadable`); sahibin korumayı seçtiği
dosyada, üzerinde bekleyen bir sertifika yoksa rozet çizilmez. Sekmelerin
üstündeki satır "benimkini koru"yu dikkate alır: seçimle korunan dosyada düz bir
satırdır, "Bu sitenin nginx yapılandırma dosyası seçtiğiniz gibi korunuyor;
CelikPanel’in metni yanında bekletiliyor." (`siteConfig.notice.keptByChoice`),
aynı bağlantıyla; dosyada bekleyen bir sertifika bunun önüne geçer ("Bu site için
yeni bir sertifika hazır, ancak sitenin nginx yapılandırma dosyası hâlâ öncekini
kullanıyor." / "Bu sitenin nginx yapılandırma dosyasına ne olacağını seçene dek
sitenin sertifikası alınamaz ya da yenilenemez."). İkisi de Panel'in kaydettiği
son durumdan okunur (yöneticiye defterden okuma; Agent çağrısı yok), o andaki
dosyadan değil.

**Durumlar ve cümleleri** (anahtarlar `web/src/i18n/screens/server` içinde, TR):

- Kontrol ediliyor: `siteConfig.checking` "Bu sitenin yapılandırma dosyası
  okunuyor…". Kontrol edilemedi: `siteConfig.unknownRead` "Bu sitenin
  yapılandırma dosyasının durumu şu an okunamadı. Bu, dosyada bir sorun olduğu
  anlamına gelmez ve hiçbir şey değiştirilmedi. Tekrar deneyin." (Tekrar dene
  yalnız okur.)
- Bilinmiyor (durumu bildirmeyen bir Agent): `siteConfig.unknownState.title`
  "Bu dosyanın durumu bilinmiyor" — "Bu sunucudaki CelikPanel yardımcı hizmeti
  panelden eski olduğu için bu dosyanın değiştirilip değiştirilmediğini
  söyleyemiyor. Hiçbir şey değiştirilmedi. Güncelleme bu sunucuda bitince sayfayı
  yeniden yükleyin; dosyanın durumu görünür."
- CelikPanel'in metni: `siteConfig.managed.title` "CelikPanel’in metni,
  değişmemiş" — "Bu dosya CelikPanel’in en son yazdığının ta kendisi; bu yüzden
  siz bu sitenin ayarlarını değiştirdikçe CelikPanel onu günceller." Önceki
  sürümden devralınan, yazıldığı biçime göre (`adopted_from` ` (creation)` ile
  bitiyor mu; sonekin kendisi gösterilmez): "Bu dosya, {release} sürümünün site
  oluşturulduğundaki hâliyle yazdığı metnin ta kendisi; bu yüzden CelikPanel onu
  devraldı." / "Bu dosya, {release} sürümünün panel başlatıldıktan ya da bir ayar
  kaydedildikten sonraki hâliyle yazdığı metnin ta kendisi; bu yüzden CelikPanel
  onu devraldı."
- Düzenlenmiş / değiştirilmiş: `siteConfig.ownerEdited.title` "Yapılandırma
  CelikPanel dışında düzenlendi", `siteConfig.foreign.title` "Yapılandırma
  CelikPanel dışında değiştirildi" (durum adları `owner_edited` ve `foreign`
  olarak kalır) — `siteConfig.kept.body` "Bu dosya CelikPanel’in en
  son yazdığı metin değil; bu yüzden CelikPanel onu olduğu gibi korudu. Bu sitede
  CelikPanel’de yaptığınız değişiklikler (ayarlar, sertifikalar, barındırma
  türü, PHP sürümü), aşağıda bir seçim yapana dek ona uygulanmaz. nginx siteyi bu
  dosyayla sunmayı sürdürür."
- Kökeni bilinmiyor: `siteConfig.unknownOrigin.title` "Yapılandırma CelikPanel’inki
  olarak tanınmadı" — "Bu dosya CelikPanel’in bu sürümünden önce de oradaydı ve
  önceki bir CelikPanel sürümünün bu site için yazdığı her metinden farklı; bu
  yüzden sizin değişikliklerinizi taşıyor olabilir. CelikPanel onu olduğu gibi
  korudu. Bu sitede CelikPanel’de yaptığınız değişiklikler, aşağıda bir seçim
  yapana dek ona uygulanmaz. nginx siteyi bu dosyayla sunmayı sürdürür."
- Eksik: `siteConfig.missing.title` "Yapılandırma dosyası eksik" — "Bu sitenin
  nginx yapılandırma dosyası yerinde değil. CelikPanel onu yeniden oluşturmadı,
  çünkü kaldırılması sizin seçiminiz olabilir; o olmadan nginx bir sonraki
  yeniden başlatmada ya da yeniden yüklemede bu siteyi yükleyemez.
  Bu sitede CelikPanel’de yaptığınız değişiklikler, dosya yeniden yerinde olana
  dek uygulanmaz." Eylem: "Yeniden oluştur" — "CelikPanel bu site için kendi
  metnini yazar ve nginx’i yeniden yükler."
- Okunamıyor: `siteConfig.unreadable.title` "Yapılandırma dosyası okunamıyor
  ya da değiştirilemiyor", nedeniyle (`symlink`, `not_regular`, `permission`,
  `too_large`, `read_failed`) ve o nedenin sonraki adımı: bağlantıda "Sunucu
  yöneticisi bağlantıyı sıradan bir dosyayla değiştirir ya da başka yere
  taşır, sonra Yeniden kontrol et’i seçer."; izinde "Sunucu yöneticisi dosyayı
  root için okunur yapar, sonra Yeniden kontrol et’i seçer."; diğerlerinde
  "Sunucu yöneticisi sunucunun bildirdiği sorunu giderir, sonra Yeniden
  kontrol et’i seçer." ve Agent bir satır gönderdiyse "Sunucunun bildirdiği:
  {detail}"; ardından "Bu arada bu sitede CelikPanel’de yaptığınız
  değişiklikler ona uygulanmaz." ve "Yeniden kontrol et" düğmesi (`recheck`: bu
  sayfanın yanıtını yeniden okur, hiçbir şeyi değiştirmez).
- Değiştirilemiyor (onuncu gerçek sistem kaydı düzeltmesi, 2026-10-11; bileşen
  testli; ölçülmedi): CelikPanel'in okuduğu (kendi değişmemiş metni) ama
  sunucunun değiştirilmesini reddettiği dosya (set10 g senaryosu `chattr +i`
  dosyanın Debian 13, Ubuntu 24.04 ve Arch'ta EPERM ile reddedildiğini, sayfanın
  ise nedensiz ve eylemsiz `managed_unchanged` yanıtladığını ölçtü). Sayfa,
  Alan Adları satırı ve alan adının üstündeki not artık aynı şeyi söyler:
  `unwritable`. `siteConfig.unwritable.title` "CelikPanel bu dosyayı
  değiştiremiyor" — "Bu site için son değişiklik yazılmadı: bu sunucu dosyanın
  değiştirilmesini reddetti ({error}). CelikPanel dosyayı ve bağlantısını olduğu
  gibi korudu; nginx siteyi bu dosyayla sunmayı sürdürüyor." ({error} sistem
  hatasıdır, örneğin EPERM); ardından onu neyin reddettiği, şimdi salt okunur
  ölçülmüş olarak: "Dosya bu sunucuda yazmaya karşı korumalı (değiştirilemez
  özniteliği açık)." / yalnızca eklenebilir / "Dosyayı tutan dizin bu sunucuda
  yazmaya karşı korumalı." / "Dosyayı tutan dosya sistemi salt okunur
  bağlanmış." / "Dosyada şu an bir yazma koruması bulunmuyor."; ardından kimin
  karar verdiği ve sonraki adım: "Karar sunucu yöneticisinindir: CelikPanel’in
  dosyayı güncelleyebilmesi için korumayı kaldırın, örneğin sudo chattr -i
  <yol> ile; ya da olduğu gibi bırakın. CelikPanel onu değiştirmez." (yalnızca
  eklenebilirde `chattr -a`, korunan dizinde dizin; salt okunur dosya
  sisteminde "o dosya sistemini yeniden yazılabilir yapın"; koruma
  bulunmadığında "CelikPanel metnini panelin bir sonraki başlangıcında ya da bu
  site için kaydedilen bir sonraki değişiklikte yazar; başka bir şey gerekmez.
  Dosya o zamana kadar yeniden korunursa bu sayfa bunu söyler."; hiçbir şey
  ölçülemediyse okunacak panel günlüğü satırı); sonra "O zamana kadar bu sitede
  CelikPanel’de yaptığınız değişiklikler dosyaya uygulanmaz. Gerekeni yaptıktan
  sonra Yeniden kontrol et’i seçin."; "Yeniden kontrol et" düğmesi; ve farkla
  birlikte "CelikPanel’in yazmak istediği: dosyanız (−) ve CelikPanel’in metni
  (+)". Alan Adları satırının rozeti `siteConfig.list.badge.unwritable`
  "Yapılandırma dosyası değiştirilemiyor"; not `siteConfig.notice.unwritable`
  "Bu sitenin nginx yapılandırma dosyası bu sunucuda değiştirilemiyor.
  CelikPanel onu olduğu gibi korudu."
- "Yeniden kontrol et"ten sonra (2026-10-11; bileşen testli ve sahte tarayıcıda
  bakıldı; gerçek sistemde ölçülmedi). Alan adı ekranının okuması denetimin
  kendisidir ve bulduğunu deftere yazar; böylece Alan Adları satırı sayfayla
  aynı şeyi söyler. Koruma sürüyorsa (ya da ölçülemiyorsa) `unwritable` kalır;
  yalnız denetimin zamanı saklanır. Aynı baytlarda koruma ölçülmezse dosya
  yeniden CelikPanel'in kendi metnidir (`managed_unchanged`, defter nedeni
  `protection_removed`) ve son değişikliği beklerken sayfa şunu söyler:
  `siteConfig.held.title` "Dosya yeniden değiştirilebilir" — "Bu dosyada
  artık yazma koruması bulunmuyor ve dosya hâlâ CelikPanel’in kendi önceki
  metni. Bu site için yapılan son değişiklik henüz dosyada değil." —
  "CelikPanel metnini panelin bir sonraki başlangıcında ya da bu site için
  kaydedilen bir sonraki değişiklikte yazar; başka bir şey gerekmez.";
  "CelikPanel’in metnini şimdi yaz" düğmesi ("Yalnız bu sitenin dosyası
  yazılır, ardından nginx yeniden yüklenir. nginx metni kabul etmezse dosya
  şimdiki hâline geri konur.") ve "CelikPanel’in yazacağı: şimdiki dosya (−)
  ve CelikPanel’in metni (+)". Sonuç: "CelikPanel’in metni yerinde ve nginx
  yeniden yüklendi." Satır rozet taşımaz. Baytlar bu arada değiştiyse dosya
  şimdiki hâliyle adlandırılır (sahibin düzenlediği, yabancı, …) ve hiçbir şey
  yazılmaz.
- CelikPanel dışında düzenlenmiş ve değiştirilemeyen dosya (2026-10-11; bileşen
  testli ve sahte tarayıcıda bakıldı; gerçek sistemde ölçülmedi): sahibin
  dosyasında sunucunun reddettiği bir "al". Aynı baytlar için iki olgu
  geçerliyken sayfanın, Alan Adları satırının ve rozetinin ne söyleyeceğini
  tek bir sıra belirler: okunamıyor > değiştirilemiyor > eksik > sahibin
  düzenlediği / yabancı / kökeni bilinmeyen > CelikPanel'in değişmemiş metni;
  üçü de `unwritable` der. Sayfa iki olguyu da adlandırır:
  `siteConfig.editedUnwritable.title` "CelikPanel dışında düzenlendi ve bu
  sunucu dosyanın değiştirilmesini reddediyor" — "Bu dosya CelikPanel’in en
  son yazdığı metin değil; bu yüzden CelikPanel onu olduğu gibi korudu. nginx
  siteyi bu dosyayla sunmayı sürdürüyor." — "CelikPanel’in metnini alma
  isteği reddedildi: bu sunucu dosyanın değiştirilmesine izin vermiyor
  ({error})."; şimdi ölçülen koruma; "Karar sunucu yöneticisinindir:
  CelikPanel’in metnini almak için önce korumayı kaldırın, örneğin sudo
  chattr -i <yol> ile, sonra Yeniden kontrol et’i seçin; ya da Benimkini koru
  ile dosyanızı koruyun."; devam satırı; Yeniden kontrol et; üç seçim; ve fark.
  "CelikPanel’in metnini al" sunulmayı sürdürür ve bir koruma ölçüldüğü sürece
  hiçbir şey yazılmadan (tarihli kopya yapılmadan) `409
  SITE_CONFIG_UNWRITABLE` ile yanıtlanır. Yeniden kontrol et koruma ölçmediğinde
  sayfa üç seçimiyle yeniden sahibin düzenlediği dosyanın sayfasıdır.

**Üç seçim** (her biri D-029 istek kimliğiyle bir POST; her biri sayfanın
gösterdiği özetlere bağlıdır):

- "CelikPanel’in metnini al" — "Dosyanız önce yanına tarihli bir kopya olarak
  bırakılır, sonra yerine CelikPanel’in metni yazılır ve nginx yeniden yüklenir.
  nginx onu reddederse dosyanız geri konur. Tarihli kopya yerinde kalır." Yerinde bir kez sorulur: "Dosyanız
  {path}.celikpanel-backup-<tarih ve saat> olarak saklanacak, sonra yerine
  CelikPanel’in metni yazılacak ve nginx yeniden yüklenecek." [Dosyayı değiştir]
  [Vazgeç]. Sonuç: "CelikPanel’in metni yerinde ve nginx yeniden yüklendi.
  Dosyanız {backup} olarak saklandı."
- "Benimkini koru" — "Dosyanız bayt bayt olduğu gibi kalır. CelikPanel
  seçiminizi kaydeder ve yalnız dosya değişirse yeniden sorar." Sonra: "Bu
  dosyayı {date} tarihinde korumayı seçtiniz. CelikPanel onu değiştirmez; bu
  sitede CelikPanel’de yaptığınız değişiklikler ona uygulanmaz. CelikPanel’in
  metnini dilediğiniz zaman alabilirsiniz." Dosyanın baytlarına, ilk satırına
  bile dokunulmaz: başlığı yeniden yazmak sahibin metnini CelikPanel'in
  değişmemiş metni gibi gösterir ve sonraki üretim onu değiştirirdi.
- "Elle birleştir" — "Dosyayı sunucuda kendiniz düzenlersiniz; burada hiçbir
  şey yapılmaz." Açılınca: "CelikPanel’in metni {pending} içinde. Sunucuda {path}
  dosyasını düzenleyip gerekenleri alın. Dosyayı CelikPanel’e geri bırakmak için
  {pending} dosyasını {path} üzerine kopyalayın. Sonra nginx’i kendiniz kontrol
  edip yeniden yükleyin ve bu sayfayı yeniden yükleyin."

**Sahibin eklemeleri için desteklenen yer:** `siteConfig.include` "Bu site için
kendi nginx yönergelerinizi {dir} içinde bir .conf dosyasına yazın. CelikPanel
oraya hiç yazmaz ve bu sitede yaptığı her değişiklikte onları korur." Dizin
`/etc/nginx/celikpanel-sites.d/<alan adı>/` (sanal konak yazılırken 0755 ile
oluşturulur; içindeki hiçbir şey yazılmaz, değiştirilmez ya da silinmez).
Onuncu gerçek sistem kaydı onu üç platformda da `root:celikpanel 0750`
oluşturulmuş ölçtü (Agent'ın `UMask=0027` ayarı); 2026-10-11'den beri kip,
dizin ve CelikPanel'in oluşturduğu üst dizin için oluşturmadan sonra açıkça
0755 yapılır (bileşen testli; ölçülmedi). Sahip root, grup Agent'ınki
(`celikpanel`); grup kimin okuyacağını belirlemez, çünkü nginx'in ana süreci
yapılandırmasını root olarak okur. Zaten var olan dizin sahibinin kipini
korur. Yeni ya da yeniden oluşturulan sanal konak `root:celikpanel 0644`
yazılır (onuncu kayıtta ölçüldü, e hücresi); korunan ya da alınan dosya
sahibinin kipini, sahibini ve grubunu korur (ölçüldü, j ve take hücreleri). Sanal
konak server bağlamında `include <dizin>/*.conf;` satırını, posta adlarının
yalnız doğrulama bloğu ile yalnızca HTTPS'e yönlendiren düz HTTP bloğu dışındaki
her blokta taşır. Yönlendirme sitesinin hedef adrese yönlendiren blokları da
taşır. Satır sitenin `location` bloklarından sonra durur; sahibin dosyası
onlardan birini yinelerse (örneğin `location /`) nginx'in kendi kuralıyla
`nginx -t` bunu reddeder (CelikPanel ile ölçülmedi) ve dosya yazan her üretim de
onunla birlikte reddedilir.

**CelikPanel'in kendi ekleme noktası (adım 1b, 2026-10-10).** CelikPanel
metninin her server bloğu, posta adlarının yalnız doğrulama bloğu ve düz HTTP
yönlendirme bloğu dahil, ayrıca `include
/etc/nginx/celikpanel-managed.d/<alan adı>/*.conf;` satırını taşır. O dizin
CelikPanel'indir (sanal konakla birlikte 0755 oluşturulur); ACME HTTP-01 konumu
(`location ^~ /.well-known/acme-challenge/`, root'a ait doğrulama köküyle)
oraya aynı üretim başlığıyla `acme-http-01.conf` olarak yazılır, artık sanal
konağa yazılmaz. Yaşam döngüsü: sanal konak o işlemden sonra dizini okuyorsa
(CelikPanel'in metni yazıldı ya da değişmedi, ya da ekleme satırını taşıyan
korunmuş dosya) sanal konakla aynı işlemde yazılır; bir sertifika işlemi ya da
Yapılandırma dosyası sayfası ölçtüğünde her korunmuş dosya için de (aşağıda)
yazılır; nginx yapılandırmayı reddedince ya da yeniden yükleyemeyince
sanal konakla birlikte geri konur; site silinirken kaldırılır (doğrulama dosyası
hâlâ CelikPanel'in değişmemiş metniyse o, sonra dizin boş kaldıysa dizin; dizinde
başka ne varsa kalır). Dosya, konumun eskiden olduğu gibi site durdukça kalır;
certbot'un doğrulama kökündeki kendi belirteçleri her doğrulamada eskisi gibi
gelip gider. Değiştirilmiş bir doğrulama dosyası korunur, üzerine yazılmaz
(D-022).

*Hazırlık okunmaz, ölçülür (ikinci tur, 2026-10-10).* Korunmuş bir dosyanın
doğrulamaya izin verip vermediğine artık metninde ekleme satırı bulunarak karar
verilmez. Doğrulama konumu (`location ^~ /.well-known/acme-challenge/ { root
<doğrulama kökü>; try_files $uri =404; }`) istek anında
`<doğrulama kökü>/.well-known/acme-challenge/` içinde ne varsa onu sunar; oraya
konan yeni bir dosya yeniden yükleme gerektirmez. Yoklama
(`internal/services/managed_vhost_probe.go`, `probeValidation`): Agent oraya
rastgele adlı (`celikpanel-probe-<32 onaltılık>`) ve rastgele içerikli bir
dosyayı (doğrulama kökünde; sitenin dosyasına ya da `celikpanel-managed.d`
dizinine değil) dışlayıcı biçimde yazar (var olan ad ya da bağ reddedilir),
80 numaralı bağlantı noktasındaki nginx'e, sitenin dosyasının o ad için
dinlediği adreste (joker adres için 127.0.0.1; aşağıda "sorulan adres"),
`/.well-known/acme-challenge/<ad>` yolunu her doğrulama adını Host olarak
vererek sorar (önce sitenin adları, sonra `mail.<alan adı>` gibi yalnız
doğrulama adları), bir yönlendirmeyi yalnız aynı ada (80 ya da 443) izler (o
hedefin sertifikası denetlenmez; kanıt içeriktir) ve dosyayı kaldırır. Hazır:
her ad tam o içerikle 200 yanıtı verdi. Sunulmayan bir site adı
`include_missing`, sunulmayan bir yalnız doğrulama adı `names_missing`dir (site
adı önce gelir); ilk böyle ad ve nginx'in HTTP kodu onunla birlikte gelir. 80
numaralı bağlantı noktasında hiç yanıt olmaması (bağlantı reddedildi, istek
başına 5 sn sınır), doğrulama dizininin eksik ya da dizin olmaması veya yoklama
dosyasının oluşturulamaması (kip 0644, `O_EXCL`), sınırlı bir ayrıntıyla
`unknown` olur, asla "hazır değil" değil; sorma, yanıt vermeyen ilk adda durur,
bu yüzden daha önceki bir ad sunulmamış olsa bile sonuç `unknown`dır. Hazır bir
yoklama, bu sunucudaki nginx'in yolu her ad altında, korunan dosyanın o ad için
dinlediği adreslerde (joker adres için geri döngüde) sunduğunu gösterir; adın bu sunucuya çözüldüğünü ya da 80 numaralı bağlantı noktasının
sertifika otoritesine açık olduğunu göstermez. CelikPanel'in değiştirilmiş ya da
yazılamayan doğrulama dosyası, yoklamadan önce `challenge_kept` /
`challenge_failed` olarak kalır. Yoklama istendiğinde CelikPanel önce korunmuş
dosya için kendi doğrulama dosyasını, yoksa ya da başka girdileri taşıyorsa,
yayımlar: bir `nginx -t` ve bir yeniden yükleme; ret onu geri koyar (ekleme
dizinindeki yeni bir `.conf` dosyası yalnız yeniden yüklemede okunur; yoklama
dosyasının kendisi gerektirmez). Yoklama yalnız istendiğinde çalışır
(`ApplyVhostRequest.ProbeValidation`): hiçbir şey istenmeden önce sertifika
alımı, yenileme ve takma ad sertifikası yolu tarafından, ve dosyanın kayıtlı
nedeni `certificate_validation` iken Yapılandırma dosyası sayfasının okuması
tarafından; açılış, kaydedilen bir ayar ya da başka bir üretim hazırlık
değerlendirmez. Sayfa şunu söyler: "CelikPanel bu sitenin kendi parçalarını (sertifika
doğrulaması) {dir} içine yazar. Bu dosyanın onu içeren satırlarını koruyun."
(`siteConfig.managedDir`). Sahibin eklemeleri yine `celikpanel-sites.d` içine
gider. Başlıksız dosyanın dondurulmuş alpha.81/82 metinleriyle karşılaştırılması
değişmedi (o metinler konumu satır içinde taşır).

**Üretmek isteyen işlemlerin retleri** (kabuk kataloğu, `err.<KOD>`, TR):

- `SITE_CONFIG_OWNER_EDITED` (409, reason = durum): "Bu sitenin nginx
  yapılandırma dosyası CelikPanel’in değişmemiş metni değil; bu yüzden
  CelikPanel onu korudu ve bu değişikliği ona uygulamadı. Başka hiçbir şey
  değiştirilmedi. Alan adının Yapılandırma dosyası sayfasında dosyanızı koruyun,
  CelikPanel’in metnini alın (dosyanız tarihli bir kopya olarak saklanır) ya da
  ikisini elle birleştirin."
- `SITE_CONFIG_MISSING` (409): "Bu sitenin nginx yapılandırma dosyası eksik; bu
  yüzden bu değişiklik uygulanmadı ve dosya yeniden oluşturulmadı. Bilerek
  kaldırıldıysa bir şey yapmanız gerekmez; değilse alan adının Yapılandırma
  dosyası sayfasında Yeniden oluştur’u seçin."
- `SITE_CONFIG_UNWRITABLE` (409): "CelikPanel bu sitenin nginx yapılandırma
  dosyasını okuyamadı ya da değiştiremedi (örneğin bir bağlantı ya da
  değişikliğe kilitli); bu yüzden dosyayı olduğu gibi korudu ve bu değişikliği
  uygulamadı. Sunucu sahibi dosyayı sunucuda kontrol eder; nedeni alan adının
  Yapılandırma dosyası sayfasında."
- `SITE_CONFIG_EXISTS` (409, site oluşturma ve içe aktarma): "Bu ad için
  sunucuda CelikPanel’in yazmadığı bir yapılandırma dosyası zaten var; bu yüzden
  CelikPanel onu korudu ve siteyi oluşturmadı. Geride hiçbir şey kalmadı. O dosya
  artık kullanılmıyorsa sunucuda taşıyın ya da adını değiştirin, sonra siteyi
  yeniden oluşturun."
- `SITE_CONFIG_CHANGED` (409): "Yapılandırma dosyası ya da CelikPanel’in metni,
  sayfa onları gösterdikten sonra değişti; bu yüzden hiçbir şey yapılmadı. Sayfa
  dosyayı yeniden okur; ona bakıp yeniden seçin."
- `SITE_CONFIG_NOT_APPLICABLE` (409; sahip düzenlemiş, yabancı ya da kökeni
  bilinmiyor olmayan dosyada koru, ya da var olan ve korunmuş dosyada yeniden
  oluştur): "Bu seçim dosyanın şimdiki hâline uymuyor; bu yüzden hiçbir şey
  yapılmadı. Sayfa dosyayı yeniden okur; hâlâ istiyorsanız yeniden seçin."
- `SITE_CONFIG_NOT_READ` (502; Agent yanıt vermedi, hata ile yanıtladı ya da
  üretim girdisi hazırlanamadı): "CelikPanel bu sitenin yapılandırma dosyasının
  durumunu şu an okuyamadı. Bu, dosyada bir sorun olduğu anlamına gelmez ve hiçbir
  şey değiştirilmedi. Tekrar deneyin."
- `SITE_CONFIG_NGINX_REFUSED` (502, `reason` `nginx_refused` ya da
  `reload_failed`, her biri kendi değeriyle; `details[0]` yöneticiler için
  nginx'in kendi ilk satırı): "nginx, CelikPanel’in metnini kabul etmedi
  (yapılandırmayı reddetti ya da yeniden yükleyemedi); bu yüzden dosyanız geri
  kondu ve nginx onunla çalışmayı sürdürüyor. nginx bütün siteleri birlikte
  kontrol eder; neden başka bir dosya olabilir. nginx’in bildirdiğini düzeltin,
  sonra yeniden seçin." (set12'den beri bu cümle yalnız nginx geri konan
  dosyayla yeniden yüklendiğinde geçerlidir; nginx yeniden yüklenmediğinde ya
  da çalışmıyorken yanıt `service` taşır ve aşağıdaki on ikinci kayıt
  düzeltmelerinin cümleleri kullanılır.) İki durumda da dosya geri konur; "al"ın yazmadan önce
  yaptığı tarihli kopya dosyanın yanında kalır.
- `SITE_CONFIG_OWNER_EDITED`, `reason` `certificate_validation` (409; sertifika
  alımı; `detail` `include_missing`, `names_missing`, `challenge_kept` ya da
  `challenge_failed`; `vars.include` eklenecek satır, `vars.name` ve
  `vars.status` yoklamanın sunulmayan ilk adı ve nginx'in onun için HTTP
  kodu): "Bu sitenin nginx yapılandırma dosyası CelikPanel dışında değiştirildi
  ve CelikPanel’in sertifika doğrulamasını dosyayı değiştirmeden yayımlamasına
  izin vermiyor; bu yüzden sertifika istenmedi ve hiçbir şey değiştirilmedi.
  Seçimi sunucu yöneticisi alan adının Yapılandırma dosyası sayfasında yapar:
  CelikPanel’in metnini alır ya da o sayfanın gösterdiğini dosyaya ekleyip
  nginx’i yeniden yükler; sonra sertifikayı yeniden isteyin."
  (`err.SITE_CONFIG_OWNER_EDITED.certificate_validation`; işi yapan ikinci
  turda adlandırıldı, çünkü bir barındırma müşterisi bunu SSL sekmesinde
  okuyabilir).
- `CERTIFICATE_VALIDATION_UNKNOWN` (503, `detail` `unknown`; sertifika alımı ve
  takma ad sertifikası yolu; yoklama yanıt almadı): "Bu sunucudaki nginx yanıt
  vermediği için CelikPanel, bu sitenin nginx yapılandırma dosyasının sertifika
  doğrulamasına izin verip vermediğini kontrol edemedi; bu yüzden sertifika
  istenmedi ve hiçbir şey değiştirilmedi. Sunucu yöneticisi nginx’in
  çalıştığını denetler; sonra sertifikayı yeniden isteyin." Defter nedeni
  yazılmaz; bu durumdaki bir yenileme hiçbir şey kaydetmez ve bir sonraki
  zamanlanmış çalışmada yeniden sorulur. 2026-10-11'den beri yanıt vermeyen
  adres `vars.address`'tir. Bu sunucunun olmayan bir adresi dinleyen site bu
  yanıtı almaz: istek sürer (aşağıda "sorulan adres").

**Güncellemeden sonraki ilk durum.** alpha.81 ve alpha.82'nin yazdığı
dosyalarda başlık yoktur. İlk başlangıçta her biri, bu sürümlerin dondurulmuş
şablonlarının aynı veriyle ürettiği metinle, yazdıkları iki biçimde (oluşturma
metni: `server_name` yalnız alan adı; başlangıç/kaydetme metni: `www.` ve takma
adlarla) bayt bayt karşılaştırılır. Eşit dosya devralınır: bu sürümün metni
olarak yeniden üretilir ve başlığı alır (onuncu gerçek sistem kaydında ölçüldü:
yeni açıklama bloğu, ekleme satırı, PHP sitelerinde açılmış snippet). Sahibin
eklemeleri onda olamazdı, çünkü dosya CelikPanel'in kendi metniyle bayt bayt
eşitti. `adopted_from` metni eşleşen en yeni sürümü adlandırır (iki sürümün
metni de eşitse alpha.82; bu da ölçüldü). Başka her dosya "kökeni bilinmiyor"
olur ve asla yazılmaz. Alan Adları listesi şunu söyler: `siteConfig.list.firstState`
"Site yapılandırma dosyaları: {adopted} tanesi CelikPanel’inki olarak tanınıp
devralındı; {left} tanesi bilinen her CelikPanel metninden farklı olduğu için
olduğu gibi bırakıldı. Dosyasını görmek için bir alan adını açın. Olduğu gibi
bırakılan bir dosyayı yeniden CelikPanel’in yönetmesini istemiyorsanız bir şey
yapmanız gerekmez." Başlangıçtaki
günlük satırı yazılan, değişmeyen, korunan (sahip düzenlemiş / yenisiyle
değiştirilmiş / kökeni bilinmiyor), okunamayan ya da değiştirilemeyen, eksik
(yeniden yazılmayan), başarısız ve devralınan dosyaları ayrı sayar. Siteye ait
sonuçları bildirmeyen bir Agent'a karşı satır şudur: `restored N hosted vhosts;
the Agent did not report what it found in each file, so their state is
unknown`. Agent'ın yanıtladığı bir sitenin her üretimi siteyi ve yapılanı
adlandıran bir satır yazar (`site configuration <alan adı> (<tetikleyici>): …`);
Agent'ın hiç yanıtlamadığı üretim yalnız hatayı yazar. Devralmayı 044. göçün SQL'i
değil (o satır yazmaz, dosyaya dokunmaz), başlıksız dosyayı gören ilk üretim,
normalde ilk başlangıç yapar.

Alan Adları listesi satırı saklanmaz, sahibin kararlarından hesaplanır: kökeni
bilinmeyen en az bir dosyanın şimdiki baytları için "benimkini koru" kararı
yokken çizilir ("al" dosyayı CelikPanel'in metni yapar, sayımdan çıkar) ve olduğu
gibi bırakılan her dosyanın kararı olunca kalkar. Hiçbir dosya olduğu gibi
bırakılmadıysa sahibi bekleyen bir şey yoktur ve satır çizilmez; başlangıç
satırı devralınan dosyaları yine sayar ve her alan adının sayfası bunu söyler.

**Şema ve sürüm (D-025).** Şema 43'ten 44'e (göç 044, `managed_site_files`,
var olan hiçbir tablo değişmez); site dosyası biçimi v2 (ilk satır olarak
`# celikpanel-render v2 sha256=<64 onaltılık>`). Derleme eşleşmesi
(`ExpectedBuildCommit`), başka sürümden bir Agent'ın Panel'in üretimlerini
yanıtlamasını normalde engeller (başlangıç toplu işi reddedilir). Bir Agent
siteye ait sonuç olmadan yanıtlarsa (bileşen testleri bu değişiklikten önceki bir
Agent'ı benzetir) Panel dosyayı "bilinmiyor" (`unknown`,
`agent_does_not_report`) diye kaydeder ve gösterir, asla "değişmedi" diye değil;
`Agent.InspectSiteFile` olmayan bir Agent sayfada aynı durumu verir. Önceki sürüm
Paneli (alpha.82, şema 43) defterinde 44. girdi olan veritabanını reddeder; bu
yüzden alpha.81 ya da alpha.82'ye dönüş, her göçte olduğu gibi güncelleme öncesi
anlık görüntünün geri yüklenmesidir; aşağı göç yoktur.

**Sınırlar.** Eski bir sürüme dönüş (otomatik geri alma dahil) bu korumayı
kaldırır. alpha.81 ve alpha.82 başlangıcı her siteyi `Agent.ApplyVhosts`'a
gönderir; o, her sanal konağı karşılaştırmadan veritabanından yazar (iki
sürümün kaynağında okundu; onuncu yerel kaydın dönüş hücresi alpha.81
başlangıcının her sanal konağı yeniden yazdığını ölçtü, on birinci kaydın
başlangıç denetimi hücresi bunu yeniden ölçtü: dört dosyanın hepsinde yeni
inode, sahibin değişikliği ezilmiş). Başlangıç denetimi hücresinin adayı
denetimini başlamadan önce geçemez; bu yolda hiçbir dosyaya hiç başlık
yazılmaz. Otomatik dönüş yalnız adayın başlangıcı ya da başlangıç denetimi
başarısız olduğunda çalışır, başarılı bir aday başlangıcından sonra hiçbir
zaman; bu yüzden eski sürümün başlıklı bir dosyaya ne yaptığı yalnız elle
yapılan bir sürüm düşürmede ortaya çıkar ve bu kapsam dışıdır (adayın
başlangıcının, sanal konak uzlaştırması başlıkları yazdıktan sonra başarısız
olup olamayacağı ölçülmedi; eski başlangıç o dosyaları da her sanal konak gibi
yeniden yazar). Sahibin değişikliği ezilir, başlık satırı ve sahibin include satırı o metinde yoktur;
böylece `/etc/nginx/celikpanel-sites.d/<alan adı>/` içindeki dosyalar diskte
kalır ama güncelleme yeniden uygulanana dek nginx onları okumaz; tarihli
kopyalar, bekleyen dosyalar ve include dizinleri yerinde kalır. Bu sürüm yeniden
çalıştığında eski sürümün metnini bayt bayt tanır ve devralır; eski sürüm
çalışırken ve onun sonraki başlangıcından önce yapılan değişiklik korunur ve
gösterilir. Sürüm notları bunu söyler.

**Korunan dosyada sertifikalar (adım 1b, 2026-10-10; aynı gün ikinci tur).**
Alım ve yenileme doğrulamayı CelikPanel'in kendi ekleme dizini üzerinden
yayımlar; bu yüzden nginx'in onu sunmasına izin veren korunmuş bir dosyaya
dokunulmaz. İzin verip vermediği, hiçbir şey istenmeden önce yukarıdaki
yoklamayla ölçülür:

- *Alım, yoklama her adla sunuldu:* daha önce kaydedilmiş bir
  `certificate_validation` nedeni hemen biter (defter nedeni temizlenir, bir
  yenilemenin `waiting_for_owner` durumu bırakılır); sertifika istenir,
  CelikPanel'in sertifika deposuna kurulur ve defterde etkinleştirilir; sitenin
  TLS bloğu, dosyanın yanında bekletilen CelikPanel metnine girer; dosya
  gösterdiği sertifikayı göstermeyi sürdürür ve sahip bir şey yapana dek o
  sunulur (hiç sertifikası olmayan site TLS'siz kalır ve sayfada "kullanılan
  sertifika" satırı olmaz). Posta TLS'i, sertifika postayı koruyorsa, yeni
  sertifikayı hemen izler (kaynaktan okundu); yalnız web sitesi bekler. Yanıt
  `200 {"status":"waiting_for_owner","expires_at":…,"pending_reason":"certificate"}`;
  sertifikanın yenileme durumu `waiting_for_owner`, defter nedeni
  `certificate`. SSL sekmesi alımı başarı değil uyarı olarak gösterir: "Sertifika
  alındı, ancak bu sitenin nginx yapılandırma dosyası CelikPanel dışında
  değiştirildi ve hâlâ öncekini kullanıyor. Seçimi sunucu yöneticisi alan
  adının Yapılandırma dosyası sayfasında (Barındırma sekmesi) yapar." ve bekleme
  sürdükçe sertifika kartının durumunu, yenileme satırını
  (`ssl.renewal.waitingForOwner`, "Sitenin yapılandırma dosyası için bir seçim
  bekleniyor") ve bir paragrafı, her birini nedenine göre (SSL yanıtının
  eklemeli `waiting_for_owner_reason` alanı) gösterir: `certificate` için durum
  `ssl.status.waitingForOwner.certificate` "Yeni sertifika hazır; sitenin
  dosyası hâlâ eskisini gösteriyor" ve `ssl.waitingForOwner` "Bu sitenin nginx
  yapılandırma dosyası CelikPanel dışında değiştirildi ve bu sertifikayı henüz
  kullanmıyor; site şu an kullandığı sertifikayla sürer. Seçimi sunucu
  yöneticisi alan adının Yapılandırma dosyası sayfasında (Barındırma sekmesi)
  yapar."; `certificate_validation` için
  `ssl.status.waitingForOwner.certificate_validation` "Sertifika isteğini
  sitenin dosyası durdurdu" ve `ssl.waitingForOwner.validation` "Bu sitenin
  nginx yapılandırma dosyası CelikPanel dışında değiştirildi ve sertifika
  doğrulamasına izin vermiyor; bu yüzden son istek ya da yenileme durduruldu.
  Seçimi sunucu yöneticisi alan adının Yapılandırma dosyası sayfasında
  (Barındırma sekmesi) yapar; sonra sertifikayı yeniden isteyin."; alanı
  taşımayan bir yanıt `ssl.status.waitingForOwner` "Sitenin yapılandırma
  dosyası için bir seçim gerekiyor" ile kalır. Sekme bir barındırma müşterisi
  için de çizilebilir; Yapılandırma dosyası sayfası yalnız yöneticiler için
  kalır, bu yüzden bu cümlelerin her biri işi yapanı sunucu yöneticisi olarak
  adlandırır (pano yalnız yöneticiler içindir ve "seçiminiz" der). Sayfa: "Yeni
  sertifika hazır, henüz kullanılmıyor" — "CelikPanel bu site için yeni bir
  sertifika aldı, ancak yapılandırma dosyanız hâlâ öncekini gösteriyor ve siz
  bir şey yapana dek nginx o sertifikayı sunmayı sürdürür. Ya aşağıda
  CelikPanel’in metnini alın (CelikPanel dosyayı değiştirir ve nginx’i yeniden
  yükler) ya da dosyanızdaki iki sertifika satırını burada gösterilenlerle
  değiştirin; sonra nginx’i kendiniz kontrol edip yeniden yükleyin ve
  Benimkini koru’yu seçin.", iki satır (`ssl_certificate …;`,
  `ssl_certificate_key …;`) ve (önceki sertifikanın) "Kullanılan sertifikanın
  süresi {date} tarihinde doluyor ({days} gün kaldı)." `certificate` nedeni ve
  sertifikanın `waiting_for_owner` durumu birlikte biter: dosya yeniden
  CelikPanel'in metni olunca ya da bir üretim, bir başlangıç veya "benimkini
  koru" korunan dosyada `ssl_certificate <yeni yol>;` bulunca
  (`observeSiteFileCertificate`).
- *Alım, yoklama sunulmadı* (bir site adı: `include_missing`; `mail.<alan adı>`
  gibi yalnız doğrulama adı: `names_missing`; ya da CelikPanel'in doğrulama
  dosyası değiştirilmiş): hiçbir şey istenmeden reddedilir
  (`SITE_CONFIG_OWNER_EDITED`, `certificate_validation`, `vars.name` ve
  `vars.status` ile, yukarıda); defter nedeni `certificate_validation`. Sayfa:
  "Bu dosyayla sertifika doğrulanamıyor" — bir site adı için "Bu sunucudaki
  nginx, CelikPanel’in sertifika doğrulamasını bu sitenin adıyla sunmadı; bu
  yüzden CelikPanel dosyanızı değiştirmeden sertifikayı alamaz ya da
  yenileyemez. Ya aşağıda CelikPanel’in metnini alın (CelikPanel dosyayı
  değiştirir ve nginx’i yeniden yükler) ya da burada gösterilen satırı
  dosyanızın 80 numaralı bağlantı noktasını dinleyen server bloğuna ekleyin;
  sonra nginx’i kendiniz kontrol edip yeniden yükleyin ve Benimkini koru’yu
  seçin." satırla birlikte; yalnız doğrulama adı için "Sertifika mail.{domain}
  gibi yalnız doğrulama için kullanılan bir adı da kapsıyor ve bu sunucudaki
  nginx, CelikPanel’in doğrulama dosyasını o adla sunmadı. Ya aşağıda
  CelikPanel’in metnini alın (CelikPanel dosyayı değiştirir ve nginx’i yeniden
  yükler) ya da o adın server bloğunu farktan dosyanıza kopyalayın; sonra
  nginx’i kendiniz kontrol edip yeniden yükleyin ve Benimkini koru’yu seçin.";
  ardından nginx'in yanıtı, `siteConfig.certificate.validation.probe` "Bu
  sunucudaki nginx’in yanıtı: {name} için HTTP {status}.", ve
  `siteConfig.certificate.schedule` "Bu sitenin süresinin dolmasına 30 günden
  az kalmış bir sertifikası varsa yenileme kontrolü yaklaşık 12 saatte bir
  yeniden bakar. SSL sekmesinden yapılan bir istek yeniden denenmez; gerekeni
  yaptıktan sonra yeniden isteyin." (artık ilk isteğin yeniden denendiğini ima
  eden cümle değil). `challenge_kept` artık işi yapanı adlandırır: "… Sunucu
  sahibi o değişikliği geri alır ya da dosyayı kaldırır, sonra bu sayfayı
  yeniden yükler." Eksik ya da okunamayan dosya "korunmuş" değildir: alım o
  zaman o dosyanın kendi koduyla `409` verir (`SITE_CONFIG_MISSING`,
  `SITE_CONFIG_UNWRITABLE`); önceki sürüm tipsiz bir cümle veriyordu.
  *Bilinmiyor* (80 numaralı bağlantı noktasında yanıt yok): `503
  CERTIFICATE_VALIDATION_UNKNOWN` (yukarıda), defter nedeni yok; sayfa bunu
  ölçtüğünde "Bu dosyayla sertifikanın doğrulanıp doğrulanamayacağı
  bilinmiyor" — "Bu sunucudaki nginx yanıt vermediği için dosyanızın
  doğrulamaya izin verip vermediği şu an kontrol edilemedi. Bu, dosyada bir
  sorun olduğu anlamına gelmez ve hiçbir şey değiştirilmedi. Sunucu sahibi
  nginx’in çalıştığını denetler, sonra bu sayfayı yeniden yükler." der.
- *`certificate_validation` nedeni hazırlık yeniden sağlanınca biter* (açıktı).
  CelikPanel'in metni yerine geçince, yoklaması sunulan bir sonraki alım ya da
  yenilemede (yukarıda) ve Yapılandırma dosyası sayfasının okumasında biter:
  defter `certificate_validation` dedikçe o okuma yoklamayı ister; her ad
  sunulunca neden temizlenir, bir yenilemenin `waiting_for_owner` durumu
  bırakılır (pano kaydı gider; sertifika 30 gün içindeyse sonraki zamanlanmış
  yenileme yeniden vadesi gelir) ve yanıt `resolved_reason:
  "certificate_validation"` taşır. Sayfa o zaman bir kez "nginx artık bu
  sitenin sertifika doğrulamasını sunuyor" — "Sertifikayı SSL sekmesinden
  yeniden isteyin; süresinin dolmasına 30 günden az kalmış mevcut bir
  sertifikayı yenileme kontrolü de yeniden dener." gösterir ve alan adları
  listesini yeniden okur; böylece sekmelerin üstündeki satır ("Bu site için son
  sertifika isteğini ya da yenilemeyi sitenin nginx yapılandırma dosyası
  durdurdu. Dosyaya ne olacağını seçin; sonra sertifikayı yeniden isteyin.") ve
  Alan adları rozeti nedenle birlikte gider. O neden olmadan yapılan okuma
  yoklama istemez. Eksik ya da okunamayan dosya hâlâ neden yazmaz; bu yüzden
  dosyayı geri koymak bir yenilemenin bekleme durumunu ancak bir sonraki
  tamamlanan yenilemede bitirir (açık).
- *Yenileme:* aynı yollar. Dosyanın durdurduğu bir yenileme (yoklama
  sunulmadı, eksik, okunamaz) hiçbir şey istenmeden `failed` değil
  `waiting_for_owner` olarak kaydedilir; yoklaması yanıt almayan bir yenileme
  hiçbir şey kaydetmez (ne bekliyor ne başarısız). Durdurulmuş bir yenilemeyi
  dosyayı yeniden ölçen zamanlamadan (12 saatte bir ve Panel başlarken;
  otomatik yenilemeli Let’s Encrypt sertifikaları, süresi 30 gün içinde
  dolacaklar) başka hiçbir şey yeniden denemez. Hazır korunmuş dosyada ilerleyen
  bir yenileme yenilenmiş sertifikayı kurar ve alımdaki gibi bekler; o
  sertifika süresinin dolmasına yakın değildir, bu yüzden başka yenileme
  gerekmez ve beklemeyi yalnız sahibin eylemi bitirir. Panonun ilgi listesi
  (yalnız yöneticiler) bekleyen her sertifikayı, gün sayısı ne olursa olsun,
  listenin başında, kullanılan sertifikaya göre sıralı taşır: önce süresi
  dolmuş olan, sonra en az günü kalan (`sortDashboardCertificates`): "{domain}:
  bir sertifika, sitenin yapılandırma dosyası için seçiminizi bekliyor;
  kullanılan sertifikanın {days} günü kaldı" ya da süresi dolmuş olan için yeni
  `dashboard.certWaitingOwnerExpired` "{domain}: bir sertifika, sitenin
  yapılandırma dosyası için seçiminizi bekliyor; kullanılan sertifikanın süresi
  {days} gün önce doldu" (asla eksi gün sayısı değil; `expiring_certs`
  `waiting_for_owner`, `served_days_left`, `domain_id` taşır; en çok altı kayıt).
- *Takma ad sertifikası yolu* (`cmd/panel/alias_certificates.go`,
  `issueAliasCertificateSnapshot`; açıktı) aynı iki yolu izler: aynı hazırlığı
  yoklamayla çağırır; yoklaması sunulan korunmuş dosyada sertifikayı dosyaya
  dokunmadan ve "geri koyma" üretimi olmadan ister; etkinleştirme üretimi sonra
  dosyayı korunmuş bulur, sertifikayı sahibi bekliyor olarak kaydeder
  (`activateAliasCertificateVhost`, alımdaki gibi), posta TLS'ini adımda tutar
  ve takma ad yanıtı `status: "waiting_for_owner"`, `pending_reason:
  "certificate"` taşır; Genel sekmesi o zaman "Takma ad eklendi" ve yukarıdaki
  alım uyarısını gösterir. Sunulmadıysa takma ad değişikliği alımın tipli `409`
  yanıtını verir; bilinmiyorsa `503 CERTIFICATE_VALIDATION_UNKNOWN`. Böyle bir
  sertifikanın yenilemesi yukarıdaki yenilemedir.
- *Sertifika kademesi* (`web/src/lib/sslTier.ts`; açıktı): süresi dolmuş,
  geçersiz ya da güvenilmeyen kullanılan sertifika bekleme durumunun önüne
  geçer ve öyle gösterilir; bekleme durumu, denetlenemeyen bir güvenin
  (doğrulanmış bir hata değil) önüne geçer.

Adım 1b'den önce korunmuş bir dosyada (alpha.81/82 düzenlemesi, kökeni
bilinmiyor) ekleme satırı yoktur: sahip CelikPanel'in metnini alana ya da
dosyanın doğrulamayı sunmasını sağlayana dek sertifikası bekler. PHP-FPM havuzu
ve uygulama birimi aşağıdaki ikinci adımla kapsanır (2026-10-11; bileşen
testli, gerçek sistemde ölçülmedi). Dar ekranda Alan adları
listesi rozetleri kesmek yerine alan adının altına sarar (`Domains.tsx`); koşum
düzeneği her durum için `pageOverflowX` kaydeder ve bu koşunun telefon
genişliğinde yapılıp yapılmadığı burada kayıtlı değildir. Farkın iki başlığı
sayfanın dilinde çizilir ("(bu sunucuda)", "CelikPanel’in metni"). İkinci tur
kanıtı: Go bileşen testleri (sahte nginx ve bir gerçek geri döngü HTTP
isteğiyle `internal/services/managed_vhost_probe_test.go`,
`cmd/panel/site_config_probe_test.go`, `cmd/agent/vhost_probe_test.go`), web
testleri (`ssl-tier-order`, `site-config-mounted`) ve taklit tarayıcı
(`a83ssl`, `a83dash`, `a83siteconfig`; masaüstü ve telefon, İngilizce ve
Türkçe; ekran görüntülerine bakıldı). Bileşen testli ve taklit tarayıcılı;
gerçek sistemde ölçülmedi (yoklama hiç gerçek bir nginx'e sormadı); ölçüm
hücreleri denetimin §9'udur.

*Sorulan adres (set11 hücre A6, 2026-10-11; bileşen testli; gerçek bir
sistemde ölçülmedi).* On birinci yerel kayıt, bu paragrafın açık madde (1)
olarak adlandırdığı boşluğu ölçtü: 80 numaralı bağlantı noktası bloğu yalnız
`10.0.2.15:80`'i dinleyen bir siteye, başka blokların joker adreste dinlediği
bir sunucuda 127.0.0.1'den soruldu, varsayılan sunucu 404 verdi ve istek
`include_missing` olarak reddedildi. Yoklama artık korunan dosyanın dinlediği
adreslere sorar (`internal/services/managed_vhost_listen.go`): yalnız korunan
dosyayı okuyan (bir `include` izlenmez) küçük ve temkinli bir okuyucu,
`server_name`'i adı tam olarak taşıyan server bloklarının 80 numaralı bağlantı
noktası `listen` yönergelerini alır (`listen 80`, `listen *:80`,
`listen <adres>:80`, `listen [<IPv6>]:80`, nginx'in varsayılan bağlantı
noktasıyla `listen <adres>`; `default_server` ve öteki parametreler yok
sayılır; `listen`'i olmayan blok `*:80`'dir; yorumlar atılır; başka bir
bağlantı noktasındaki `listen` ya da `unix:` soketi 80 değildir; yalnız bloğun
kendi yönergeleri okunur, içteki `location`'ınkiler okunmaz ve bir upstream'in
`server <adres>;` satırı server bloğu sayılmaz). Ad, `server_name`'i adı tam
olarak taşıyan bloklardan alınır (büyük/küçük harf gözetmez; düzenli ifade ya
da joker adlar eşleşmez). IPv4 joker adresi (`80`, `*:80`, `0.0.0.0:80`) önceki
gibi 127.0.0.1'de sorulur; IPv6 joker adresi (`[::]:80`) `::1`'de sorulur, ama
yalnız adın hiçbir `listen`'i IPv4 joker adresi değilse; bu sunucunun bir
adresi olan (arayüz adreslerinden birine eşit, `net.InterfaceAddrs`, geri
döngü dahil; `127.0.0.2` değildir) açık bir adres o adreste, ad Host olarak
verilerek sorulur. `listen`'deki bir ana makine adı (`localhost:80`) arayüz
adresi değildir ve bu sunucunun olmayan sayılır. Dosyanın hiçbir 80 bloğunun
taşımadığı bir ad önceki gibi 127.0.0.1'de sorulur (80 bloğu olmayan dosya
yine `include_missing`/`names_missing`'dir); korunan dosya okunamıyorsa ya da
1 MiB'den büyükse her ad öyle sorulur. Hazır: her ad yoklamayı her adresinde
sundu (Yapılandırma dosyası sayfasında `validation_address` o zaman sorulan
adresleri virgülle ayırarak sıralar). Yanıt veren adres reddin
`vars.address`'i olarak (Yapılandırma dosyası sayfasında `validation_address`)
taşınır. Bir adın `listen`'leri arasındaki bu sunucunun olmayan tek bir açık
adrese buradan sorulamaz; aynı ad yerel bir adreste de dinliyor olsa bile bu
bir ret değil, bilinmeyendir: yoklama için hiçbir şey yazılmaz ve sertifika
alımı, takma ad sertifikası yolu ve yenileme hazır bir yoklamadaki gibi sürer —
asıl sınama yetkilinin kendi denemesidir. Başarısız bir doğrulamanın nerede
yanıtlandığı: SSL sekmesindeki alım, Agent certbot'un kendi çıktısını reddedilen
bir doğrulama olarak okuduğunda `502 CERTIFICATE_ISSUE_FAILED` ve `reason`
`validation` ile yanıtlar (`cmd/agent/certbot_failure.go`; certbot'un öbür
çıktısı `tool`, süresini aşan bir certbot çalışması `timeout`dır; sınıflamayan
bir Agent eski `500`'ü bırakır); takma ad ekleme/silme yeniden alma yolu bu
türlü yanıtı değil, düz bir `409` "the alias certificate could not be reissued: …"
(İngilizce cümle) verir; yenileme hatasını sertifikanın yenileme durumuna türlü neden olmadan
kaydeder. Başarılı yanıt `validation_probe` `not_run`,
`validation_unknown_reason` `address_not_local`, `validation_address` ve
`validation_note` taşır (SSL sekmesi alımı, takma ad ekleme ve silme yeniden
alması); SSL sekmesi ve takma ad değişikliği bunu uyarı bildirimi olarak
gösterir (`ssl.validationNotRun`, ekranlar paketinde), Yapılandırma dosyası
sayfası da "Bu dosyayla sertifikanın doğrulanıp
doğrulanamayacağı bilinmiyor" altında söyler
(`siteConfig.certificate.validation.unknownAddress`): "CelikPanel, nginx’in bu sitenin
sertifika doğrulamasını sunup sunmadığını kontrol edemedi: site {address}
adresini dinliyor ve bu sunucu o adrese kendi içinden ulaşamıyor. Bu bir sorun
olduğu anlamına gelmez ve hiçbir şey değiştirilmedi. Sertifika isteği yine de
gönderilir; yetkili {address} adresine ulaşamazsa yanıtı bunu söyler, sonra
sunucu yöneticisi yanıtın adını verdiği şeyi düzeltir ve sertifikayı yeniden
ister." Bildirim (`ssl.validationNotRun`) "İstek yine de gönderildi; sertifika
yetkilisi {address} adresine ulaşamazsa yanıt bunu söyler." cümlesini korur ve
"Hiçbir şey kendiliğinden yeniden denemez; sunucu yöneticisi yanıtın adını
verdiği şeyi düzeltip sertifikayı yeniden ister." ekler. Hiçbir `certificate_validation` nedenini bitirmez (hiçbir
şey ölçülmedi). Site dosyası defterinde bunun için sütun yoktur (şema
değişikliği yapılmadı; defter alanı yok, yalnız günlük): Panel'in günlük satırı
`validation_probe=not_run validation_unknown_reason=address_not_local
validation_address=…` kaydeder ve bu yolla sürmüş bir yenilemenin tek kaydı
odur. Bilinen ifade eksiği, yukarıdaki metinlerde düzeltildi: Yapılandırma dosyası
sayfası bir okumadır, ondan istek gönderilmez, bu yüzden artık "İstek yine de
gönderildi" demez; iki metin de yetkili sonra başarısız olursa kimin işlem
yapacağını (sunucu yöneticisi, yanıtın sözlerine göre) ve hiçbir şeyin
kendiliğinden yeniden denemediğini söyler. Kalan ve değiştirilmeyen sınırlar:
takma ad sertifikasının yeniden alınması yetkili hatasında düz bir `409`
verir (türlü neden yok) ve bir yenileme türlü neden kaydetmez.
`503 CERTIFICATE_VALIDATION_UNKNOWN` yoklamanın yerel bir nedenle
yapılamadığı durumlarda kalır (nginx'in sorulan adreste 80'de yanıt vermemesi,
doğrulama dizininin eksik olması ya da dizin olmaması, yoklama dosyasının
oluşturulamaması, dosya açık bir adres adlandırırken bu sunucunun adreslerinin
listelenememesi).

*İkinci turdan sonra açık kalanlar (yalnız (1) yanıtlandı, yukarıdaki "sorulan
adres" ile).* (1) Yukarıda yanıtlandı. (2) Yapılandırma dosyası
sayfasının okumasında CelikPanel kendi doğrulama dosyasını yayımlarken başarısız
olan bir `nginx -t` ya da yeniden yükleme, neden ilgisiz bir dosya olsa bile
`challenge_failed` olarak bildirilir; bilinmiyor olarak çizilmez. (3) Eksik ya
da okunamayan dosya defter nedeni yazmaz; bu yüzden durdurduğu yenileme bekleme
durumunu ancak bir sonraki tamamlanan yenilemede bitirir (yukarıda). (4) SSL
sekmesinin süre ayrıntısı günü olduğu gibi yazıyordu; süresi dolmuş bir sertifika
"(-3 gün)" okunuyordu (`DomainSSLSettings.tsx` ve `DomainSSLOverviewCard.tsx`,
`ssl.days`); yalnız pano düzeltilmişti. **11 Ekim 2026'da `ead69cdcc`
işlemesinde giderildi** (işlemenin web ve Go test kümeleri geçti, ama bu ifadeyi
sabitleyen bir test yok; gerçek sistemde ölçülmedi, tarayıcı koşusu yok): süresi dolmuş sertifika artık "süresi {n}
gün önce doldu" okunur (`ssl.daysAgo`; genel bakış kartında
`domain.overview.ssl.certificateExpired`), hiçbir zaman eksi sayı değil. (5) Bu sayfaları gerçek bir barındırma
müşterisi oturumunda çizen bir tarayıcı koşusu kayıtlı değildir; müşterinin
erişebildiği cümleler yalnız katalogdan okunur. (6) Hiçbir şey gerçek bir nginx
ya da gerçek bir sertifika otoritesine karşı ölçülmedi.

**Entegratörler için: API (sürüm notlarına dek başvuru).** Tüm rotalar yönetici
içindir (aksi hâlde `403 {"error":"administrator access is required"}`);
barındırılan sitesi olmayan alan adı `404`. Üç POST rotası D-029'un istek
kimliğiyle korunur: `X-CelikPanel-Request-Id` başlığı (32 küçük harfli onaltılık
karakter, her eylem için yeni) zorunludur (yoksa `428 REQUEST_ID_REQUIRED`,
biçimi bozuksa `400`); aynı kimlik ve aynı gövde saklı yanıttan yanıtlanır
(`X-CelikPanel-Request-Replayed: 1`), farklı gövdede `409 REQUEST_ID_REUSED`,
çalışırken `409 REQUEST_IN_PROGRESS`, Panel yeniden başlamışsa `409
REQUEST_OUTCOME_UNKNOWN`. Hatalar `{"error": <İngilizce cümle>, "code": …,
"reason"?: …, "detail"?: <tek makine belirteci>, "vars"?: {…}, "details"?: […]}`
biçimindedir; ekranlar `code`'a göre çevirir.

- `GET /api/v1/domains/{id}/site-config` (Agent'ı okur; hiçbir şey yazmaz,
  yalnız defterin nedeni `certificate_validation` iken yoklama ister: doğrulama
  kökünde yeniden kaldırılan bir yoklama dosyası, yoksa ya da eskiyse
  CelikPanel'in doğrulama dosyası (bir `nginx -t` ve bir yeniden yükleme)
  yayımlanır ve ölçülen `ready` o nedeni temizler; böyle her okuma yoklamayı
  yineler) → 200
  ```json
  {"domain_id":12,"domain":"example.test","kind":"nginx_vhost",
   "path":"/etc/nginx/sites-available/example.test.conf",
   "state":"owner_edited","reason":"","detail":"","adopted_from":"",
   "include_dir":"/etc/nginx/celikpanel-sites.d/example.test",
   "enabled":"link","file_sha256":"<64 hex>","render_sha256":"<64 hex>",
   "pending_path":"…/example.test.conf.celikpanel-pending",
   "diff":"--- …\n+++ …\n@@ … @@\n…","diff_truncated":false,
   "actions":["keep","take","merge"],
   "decision":{"kind":"keep_mine","decided_at":"2026-10-10T12:00:00Z","current":true},
   "ledger":{"written_release":"…","written_at":"…","observed_at":"…","backup_path":"…"}}
  ```
  `state`: `absent`, `managed_unchanged`, `owner_edited`, `foreign`,
  `unreadable`, `unwritable`, `unknown_origin` ya da `unknown` (`reason`
  `agent_does_not_report`; `path` ve özet yok). `reason` (unreadable):
  `symlink`, `not_regular`, `permission`, `too_large`, `read_failed`; `detail`
  sınırlı tek satırdır. `unwritable` (2026-10-11; bileşen testli, ölçülmedi):
  defterin son gözlemi, şu an diskte olan dosyanın (aynı özet) reddedilmiş
  değiştirilmesidir (defterde `unreadable` + `write_refused`) ve Agent dosyayı
  CelikPanel'in değişmemiş metni olarak okur; `reason` `write_refused`. Her
  yanıta eklemeli: `system_error` (değiştirmenin şimdi aldığı sistem hatası
  adı, `EPERM`, `EROFS`, …) ve `protection` (`immutable`, `append_only`,
  `directory_immutable`, `read_only_filesystem`, `none`; ölçülemediğinde yok);
  ikisini Agent salt okunur ölçer (öznitelik ve bağlama bayrakları; hiçbir şey
  yazılmaz). `enabled`: `link`, `absent` ya da `other` (sites-enabled
  girdisi). `actions` (hep dizi): owner_edited, foreign ve unknown_origin için
  `["keep","take","merge"]`; absent için `["recreate"]`; unreadable ve
  unwritable için `["recheck"]` (sayfa bu yanıtı yeniden okur; rotası yok;
  dosyaya yazılmaz, reddedilmiş bir değiştirmenin defter satırı okumanın
  bulduğunu kaydeder); `file_state` taşıyan `unwritable` için
  `["keep","take","merge","recheck"]` (2026-10-11: `take`'i reddedilen sahibin
  dosyası; `file_state` `owner_edited`, `foreign` ya da `unknown_origin`dir ve
  okunamıyor > değiştirilemiyor > eksik > sahibin düzenlediği/yabancı/kökeni
  bilinmeyen > managed_unchanged sırasıyla seçilir, alan adları listesinde de
  aynı sıra); CelikPanel'in metni beklerken `reason` `protection_removed`
  taşıyan `managed_unchanged` için `["apply"]` (2026-10-11); diğerlerinde `[]`. `merge`'in rotası yoktur: sunucuda yapılır. `diff`,
  diskteki dosya ile CelikPanel'in metninin (başlık satırı hariç) birleşik
  farkıdır; taraf başına en çok 4000 satır ve 64 KiB; `diff_truncated` kesildiğini
  söyler; authorization, password, passwd, secret, token, api key, private key ya
  da cookie sözcüklerinden birini (büyük/küçük harf fark etmez) anan satır
  yönergesini korur ve `[hidden by CelikPanel: this value may be a credential]`
  gösterir (`auth_basic_user_file`, `ssl_certificate_key`, `ssl_password_file`
  yolları kalır); böyle bir sözcüklü yorum satırı bütünüyle değiştirilir. Bu
  sözcükleri kullanmayan bir kimlik bilgisi gizlenmez; alan yalnız yöneticiler
  içindir. `decision.current`, yalnız dosya kararın verildiği özetle aynı
  kaldıkça doğrudur. Adım 1b şunları ekler, her biri yalnız biliniyorsa:
  `managed_dir`, `managed_include` (sanal konağın ihtiyaç duyduğu tam satır),
  `challenge_file` (GET'te `absent`, `unchanged`, `differs`, `kept`; yazan bir
  işlemin yanıtında `written` ve `failed` da görünür), `validation` (yalnız
  korunan dosyalarda ve yalnız onu ölçen bir okumada: `ready`,
  `include_missing`, `names_missing`, `challenge_kept`, `challenge_failed`,
  `unknown`; `validation_name` ve `validation_status` ile, yoklamanın sunulmayan
  ilk adı ve nginx'in HTTP kodu), `resolved_reason` (ikinci tur: bu okumanın
  yoklaması dosyayı hazır bulup o nedeni bitirdiyse `certificate_validation`),
  `pending_reason` (defterin sertifika nedeni: `certificate`,
  `certificate_validation`) ve `certificate` (yalnız `pending_reason` varsa:
  `{cert_path, key_path, expires_at, served_expires_at, served_days_left,
  referenced}`; `cert_path` ve `key_path` CelikPanel'in deposundaki etkin
  sertifikadır, `expires_at` onun bitişi, `served_*` korunan dosyanın büyük
  olasılıkla hâlâ sunduğu sertifikadır — `certificate` için öncekisi,
  `certificate_validation` için etkin olan — ve olmayabilir; süresi dolunca
  `served_days_left` eksidir; `referenced` korunan dosyanın etkin sertifikayı
  adlandırdığını söyler). `take` ve `recreate` yanıtları `managed_dir`,
  `managed_include` ve `challenge_file` taşır. Hata: `502 SITE_CONFIG_NOT_READ`.
- `POST …/keep` gövde `{"file_sha256":"<GET'ten 64 hex>"}` (zorunlu; gelen
  `render_sha256` yok sayılır) → 200, karardan sonraki GET ile aynı nesne.
  `400` (özet eksik ya da bozuk), `409 SITE_CONFIG_NOT_APPLICABLE`, `409
  SITE_CONFIG_CHANGED` (dosyanın özeti farklı), `502 SITE_CONFIG_NOT_READ`.
  Dosyaya hiçbir şey yazılmaz.
- `POST …/take` gövde `{"file_sha256":"…","render_sha256":"…"}` (ikisi de
  zorunlu, ikisi de GET'ten: sahibe gösterilen dosya ve CelikPanel'in metni) → 200
  ```json
  {"domain_id":12,"domain":"example.test","kind":"nginx_vhost","path":"…",
   "state":"managed_unchanged","include_dir":"…","enabled":"link",
   "file_sha256":"<yeni dosya>","render_sha256":"…","actions":[],
   "outcome":"taken","backup_path":"….celikpanel-backup-20261010T120000Z",
   "decision":{…},"ledger":{…}}
  ```
  `outcome` `taken`, dosya zaten CelikPanel'in metniyse `unchanged`;
  kopya gerekmediyse `backup_path` boştur. Hatalar: `400`, `409
  SITE_CONFIG_CHANGED`, `409 SITE_CONFIG_MISSING` (dosya yok), `409
  SITE_CONFIG_UNWRITABLE` (`reason` `symlink`, `not_regular`, `permission`,
  `too_large`, `read_failed`, `write_refused`), `502 SITE_CONFIG_NGINX_REFUSED`
  (`reason` `nginx_refused` ya da `reload_failed`), `502 SITE_CONFIG_NOT_READ`.
- `POST …/recreate` gövde `{}` (ya da yok) → 200, `take` gibi, `outcome`
  `recreated`; var olan ve CelikPanel'in kendi metni olan dosyada yazar ya da
  `unchanged` bildirir. Hatalar: `409 SITE_CONFIG_NOT_APPLICABLE` (dosya var ve
  korunmuş), `409 SITE_CONFIG_UNWRITABLE`, `502 SITE_CONFIG_NGINX_REFUSED`,
  `502 SITE_CONFIG_NOT_READ`.
- Agent'ın şu an koruma ölçtüğü dosyada `take` (2026-10-11): hiçbir şey
  yazılmadan `409 SITE_CONFIG_UNWRITABLE`, `reason` `write_refused`; tarihli
  kopya yapılmaz; ret kaydedilir. Agent korumayı kopyayı yapmadan önce yeniden
  ölçer (sanal konak, PHP-FPM havuzu ve uygulama birimi için aynı) ve kopyadan
  sonra reddedilen bir değiştirme (ölçüm ile yeniden adlandırma arasında konan
  bir koruma) kopyayı kaldırır; böylece reddedilen bir alma sahibin dosyasının
  yanında tarihli kopya bırakmaz (set11 hücre B4 ead69cdcc'de bir tane
  bulmuştu; bileşen testli, `internal/services/site_file_take_refused_test.go`;
  gerçek sistemde ölçülmedi). Bu testin kapsadığı: sanal konak ve PHP-FPM havuzu;
  her biri, korumanın kopyadan önce ölçüldüğü ve ölçümden sonra konduğu
  biçimiyle; uygulama birimi havuzla aynı kod yolunu (`ApplyManagedSiteFile`)
  kullanır, ama kendi testi yoktur. Ölçülemeyen bir koruma kopyadan önce
  reddetmez (yazma karar verir) ve kaldırılamayan bir kopya sonuçta adıyla
  kalır. Ret bir noktada ayrışır: havuz ve birim yine de CelikPanel'in metnini
  dosyanın yanına koyar (bekleyen dosya), sanal konağın reddedilen alması ise
  hiçbir şey yazmaz; test dizini önce ve sonra karşılaştırır.
- `POST …/apply` (2026-10-11; bileşen testli; gerçek sistemde ölçülmedi) gövde
  `{"file_sha256":"…","render_sha256":"…"}` (ikisi de zorunlu, ikisi de
  GET'ten), D-029 istek kimliğiyle → 200, `take` gibi, `outcome` `written` (ya
  da `unchanged`), `backup_path` ve `decision` yok. Bu tek site için bir ayar
  değişikliğinin üretimidir: dosya CelikPanel'in kendi önceki metnidir, içinde
  sahibe ait bir şey yoktur, bu yüzden tarihli kopya tutulmaz; nginx metni
  reddederse önceki baytlar aynen geri konur. Hatalar: `400`, `409
  SITE_CONFIG_CHANGED` (özetler farklı ya da dosya okumadan sonra düzenlendi:
  korunur, asla yazılmaz), `409 SITE_CONFIG_NOT_APPLICABLE` (`apply` şu an
  sunulmuyor), `409 SITE_CONFIG_UNWRITABLE` (yeniden korunmuş), `502
  SITE_CONFIG_NGINX_REFUSED`, `502 SITE_CONFIG_NOT_READ`.
- Alan adları listesi (`GET /api/v1/domains`) yalnız yönetici için
  `site_config: {"state":…,"adopted_from"?:…,"kept_by_choice"?:true,"pending_reason"?:…}` taşır;
  Panel'in kaydettiği son gözlemden gelir (`missing` saklanan bir durumdur; yukarıdaki
  GET onu hiç döndürmez, `absent` döndürür; `write_refused` nedenli saklanan
  `unreadable`, sayfadaki gibi `unwritable` yanıtlanır).
- Sertifika alımı, `POST /api/v1/domains/{id}/ssl/letsencrypt` (adım 1b).
  CelikPanel'in dosyayı koruduğu site için eklenen yanıtlar: `200
  {"status":"waiting_for_owner","expires_at":"…","pending_reason":"certificate"}`
  (alındı ve saklandı, henüz sunulmuyor; olağan başarı
  `{"status":"success","expires_at":"…"}`), ve hiçbir şey istenmeden önce `409
  {"code":"SITE_CONFIG_OWNER_EDITED","reason":"certificate_validation",
  "detail":"include_missing"|"names_missing"|"challenge_kept"|"challenge_failed",
  "vars":{"include":"include /etc/nginx/celikpanel-managed.d/<alan adı>/*.conf;",
  "name":"www.<alan adı>","status":"301"}}` (her değişken yalnız biliniyorsa;
  `name` ve `status` yoklamadan, ikinci tur), ve yoklama yanıt almadıysa `503
  {"code":"CERTIFICATE_VALIDATION_UNKNOWN","detail":"unknown"}`. Eksik ya da
  okunamayan dosya, önceki sürümün tipsiz `409`'u yerine `409
  SITE_CONFIG_MISSING` / `SITE_CONFIG_UNWRITABLE` verir (`reason` yukarıdaki
  gibi). Doğrulamanın yayımlanıp yayımlanamayacağını söylemeyen bir Agent'a
  `include_missing` olarak yanıt verilir. Takma ad rotaları (`POST
  /api/v1/domains/{id}/aliases`, `confirm_certificate_reissue` ile `DELETE
  …/aliases/{alias}`) aynı retleri verir; hazır korunmuş dosyadaki yeniden
  alım `"success"` yerine `"status":"waiting_for_owner",
  "pending_reason":"certificate"` ile yanıtlar.
- `GET /api/v1/domains/{id}/ssl`: her sertifika nesnesi `waiting_for_owner`
  (bool) ve `renewal_status` taşır; değerler `` (yok), `expiring`, `current`,
  `renewed`, `failed`, `activation_pending`, `dependents_pending`,
  `waiting_for_owner`. Sonuncusu adım 1b ile yenidir: korunan dosya sertifikayı
  henüz kullanmıyor ya da yenilemesini durdurdu; yukarıda anlatıldığı gibi biter
  ve oradaki alım, yenileme ve defter yollarıyla konur; onu değiştiren tek
  okuma, yoklaması `certificate_validation`'ı bitiren site-config okumasıdır.
  `waiting_for_owner_reason` (ikinci tur, eklemeli, yalnız `waiting_for_owner`
  ile): `certificate` (korunan dosyanın henüz kullanmadığı yeni sertifika) ya da
  `certificate_validation` (dosyanın durdurduğu istek ya da yenileme; defter
  nedeni yazmayan eksik ya da okunamayan dosyanın durdurduğu yenileme için de).
- `GET /api/v1/dashboard`: `expiring_certs[]` kayıtları `waiting_for_owner:
  true`, `domain_id` ve `served_days_left` (kullanılan sertifikanın kalan günü;
  o zaman `days_left` etkin sertifikanınkidir) taşıyabilir; bu kayıtlar gün
  sayısı ne olursa olsun, diğerlerinden önce, `served_days_left`'e göre sıralı
  listelenir (süresi dolmuş kullanılan sertifika, eksi, önce); diğerleri
  `days_left`'e göre.
- Dosyayı üreten diğer işlemler `409` verir: `SITE_CONFIG_OWNER_EDITED` (`reason`
  = durum), `SITE_CONFIG_MISSING` ya da `SITE_CONFIG_UNWRITABLE` (`reason` yukarıdaki
  gibi); site oluşturma ve içe aktarma `409 SITE_CONFIG_EXISTS` verir.

#### PHP-FPM havuzu ve uygulama birimi (D-031 ikinci adım, 2026-10-11)

Bileşen testli kaynak durumu ve geri döngü sahtesine karşı gerçek bir Chrome
(browser-inspect batch10 `siteconfigfiles`, EN/TR, masaüstü ve telefon);
konukta koşu yok, kurulu sunucu yok. Burada hiçbir şey gerçek sistemde
ölçülmedi.

**Sahibin gördüğü.** Bir PHP sitesinin PHP-FPM havuz dosyası ve bir Node
sitesinin uygulama birimi dosyası artık vhost'un kuralına uyar. Yapılandırma
dosyası sayfası CelikPanel'in site için yazdığı her dosyayı listeler —
`siteConfig.files.title` "Bu sitenin yapılandırma dosyaları", dosya başına bir
satır ("nginx yapılandırması", "PHP-FPM havuzu (bu sitenin PHP süreç
ayarları)", "Uygulama birimi (sitenin uygulamasını başlatan dosya)";
açıklamalar 2026-10-11'den beri), durumu ("CelikPanel’in metni, değişmemiş",
"CelikPanel dışında düzenlendi", "CelikPanel dışında değiştirildi",
"CelikPanel’in metni olarak tanınmadı", "Yok", "Okunamıyor ya da
değiştirilemiyor", "Değiştirilemiyor", "Yeniden değiştirilebilir", "Durumu
bilinmiyor: sunucu yanıt vermedi. Hiçbir şey değişmedi; Yeniden kontrol et'i
seçin.") ve yolu — sonra her dosya için aynı
durumları, farkı ve aynı seçimleri (benimkini koru, CelikPanel’in metnini al,
elle birleştir; yeniden oluştur; yeniden kontrol et; CelikPanel’in metnini şimdi
yaz) taşıyan bir bölüm. Havuzun ve birimin cümleleri kendi dosyalarını ve
hizmetlerini adlandırır (`siteConfig.php_pool.*`, `siteConfig.app_unit.*`):
örneğin "Bu dosya CelikPanel’in en son yazdığı metin değil; bu yüzden
CelikPanel onu eklediğiniz her satırla birlikte olduğu gibi korudu. Aşağıda
seçim yapana kadar bu sitenin PHP ayarlarını kaydetmek ya da PHP sürümünü
değiştirmek reddedilir; PHP-FPM siteyi sizin dosyanızla çalıştırmaya devam
eder." Kim yapar: sunucu sahibi (yönetici); hiçbir şey kendiliğinden sürmez.

**Sahibin kendi ayarlarının yeri.**
- Havuz: PHP-FPM'in bir havuzun kendi ayarları için ayrı bir yeri yoktur; bu
  yüzden ayarlar dosyanın içinde desteklenir (`siteConfig.php_pool.owner`
  "PHP-FPM’in kendi havuz ayarlarınız için ayrı bir yeri yok; bu yüzden onlar
  bu dosyada durur. CelikPanel sizin satırlarınızı taşıyan havuz dosyasını
  korur ve yeniden yazmadan önce sorar; fark, hangi satırların sizin olduğunu
  tam olarak gösterir."). Böyle bir dosyada havuz kaydetme ya da PHP sürümü
  değişikliği reddedilir; sahip sayfada seçer.
- Birim: birimin systemd drop-in dizini (`siteConfig.app_unit.include` "Bu
  uygulama için kendi ayarlarınızı {dir} içinde bir .conf dosyasına yazın
  (systemd drop-in: systemd’nin okuduğu küçük ek ayar dosyası), sonra sudo
  systemctl daemon-reload komutunu çalıştırın (systemd dosyalarını yeniden
  okur). CelikPanel o dizine hiç yazmaz, onu silmez ve bu birimde yaptığı her
  değişiklikte ayarlarınızı korur."). Birimin kendi yorumu da aynısını söyler.

**Retler** (her biri dosyayı `reason` içinde adlandırır; `detail`,
`OWNER_EDITED` ve `EXISTS` için dosyanın durumudur, `UNWRITABLE` için Agent'ın
nedeni (örneğin `write_refused`), `502` için de neden (hizmetin kendi denetimi
metni reddettiyse `config_refused`, yeniden yüklemesi reddettiyse
`reload_failed`); `MISSING` hiçbirini taşımaz):
- `409 SITE_CONFIG_OWNER_EDITED` `reason: php_pool` — havuz kaydetmede
  (`POST /api/v1/domains/{id}/php/pool`) ya da PHP sürümü değişikliğinde
  (`POST …/php`): `err.SITE_CONFIG_OWNER_EDITED.php_pool` "Bu sitenin PHP-FPM
  havuz dosyası CelikPanel’in değişmemiş metni değil; bu yüzden CelikPanel onu
  satırlarınızla birlikte korudu ve bu değişikliği uygulamadı. Başka hiçbir şey
  değiştirilmedi. Alan adının Yapılandırma dosyası sayfasında dosyanızı
  koruyun, CelikPanel’in metnini alın (dosyanız tarihli bir kopya olarak
  saklanır) ya da ikisini elle birleştirin." Hiçbir şey değişmedi: havuz,
  vhost ve sitenin PHP sürümü olduğu gibi kalır.
- `409 SITE_CONFIG_OWNER_EDITED` `reason: app_unit` — birimi düzenlenmiş bir
  Node sitesinde ya da Node sitesine geçişte barındırma değişikliğinde
  (`PUT …/hosting`);
  uygulama sahibin birimiyle çalışmaya devam eder, veritabanı önceki ayarları
  tutar ve hiçbir telafi koşmaz (hiçbir şey değişmedi).
- `409 SITE_CONFIG_MISSING` (`php_pool`, `app_unit`): dosya yok; kaydetme ya da
  değişiklik onu yeniden oluşturmaz; sayfadaki "Yeniden oluştur" yazar.
- `409 SITE_CONFIG_UNWRITABLE` (`php_pool`, `app_unit`): bağlantı, sıradan
  olmayan dosya, okunamayan ya da kilitli; sayfa korumayı adlandırır. Agent'ın
  şimdi korumalı ölçtüğü bir havuz ya da birimde sayfanın “al”ı, vhost'taki
  gibi, hiçbir şey yazılmadan (tarihli kopya yok) aynı biçimde yanıtlanır.
- `409 SITE_CONFIG_EXISTS` `reason: php_pool`: hedef sürümde site için zaten
  bir havuz dosyası olan PHP sürümü değişikliği; hiçbir şey değişmedi.
- `502 SITE_CONFIG_SERVICE_REFUSED` (`php_pool`, `app_unit`): `php-fpm -t`,
  PHP-FPM'in yeniden yüklenmesi ya da `systemctl daemon-reload` CelikPanel'in
  metnini reddetti; CelikPanel önceki dosyayı kip ve sahibiyle geri koydu ve
  hizmeti yeniden yükledi (set12'den beri yalnız hizmetin kendi denetimi geri
  konan yapılandırmayı kabul ederse ve hizmet önceden çalışıyorsa; aşağıdaki
  on ikinci kayıt düzeltmelerine bakın). Yanıt `restore` taşır (2026-10-11 düzeltmesi;
  bileşen testli ve sahte tarayıcıda denendi; gerçek sistemde ölçülmedi):
  `confirmed` yalnız Agent geri koymayı (yeniden okunarak) bildirdiğinde ve
  ardından gelen yeniden yükleme tuttuğunda ya da hizmet bilerek yeniden
  yüklenmediğinde (hangisi olduğunu `service` söyler; aşağıdaki on ikinci kayıt
  düzeltmeleri); Agent “rollback incomplete” dediğinde ya da hiç
  geri koyma bilgisi vermediğinde (eski bir Agent) `unconfirmed`. Doğrulanmamışsa
  cümle `err.SITE_CONFIG_SERVICE_REFUSED.<tür>.unconfirmed` olur ("… CelikPanel
  önceki dosyayı geri koymayı denedi; yerinde olup olmadığı doğrulanmadı —
  sunucu yöneticisi dosyayı sunucuda kontrol eder. …") ve yönetici Agent'ın
  kendi satırını `details` içinde de görür; doğrulanmışsa cümle önceki dosyanın
  geri konduğunu söyler. vhost'un `502 SITE_CONFIG_NGINX_REFUSED` yanıtı için
  de aynısı geçerlidir (`err.SITE_CONFIG_NGINX_REFUSED.unconfirmed`). Panel
  günlüğü hizmetin iletisini ve geri koymayı adlandırır (`sudo journalctl -u
  celikpanel-panel | grep "site configuration"`).

**İş nasıl sürer.** Benimkini koru: sahibin dosyası kalır; dosya korundukça
onun üzerindeki kaydetme ve sürüm değişiklikleri reddedilir (alan adının
üstündeki satır bunu söyler). CelikPanel’in metnini al: sahibin dosyası
`<dosya>.celikpanel-backup-<UTC>` olarak saklanır, CelikPanel'in metni yazılır,
PHP-FPM yeniden yüklenir (havuz) ya da systemd yeniden yüklenir ve çalışan
uygulama yeniden başlatılır (birim); sonraki kaydetme ya da değişiklik o zaman
çalışır. Elle birleştir: CelikPanel'in metni `<dosya>.celikpanel-pending`
içindedir; onu dosyanın üzerine kopyalamak dosyayı geri verir. Havuzun
bekleyen metni reddedilen kaydetmenin değerlerini de tutar; almak onları
uygular.

**Önceki sürümlerin dosyaları.** v0.1.0-alpha.81 ya da alpha.82'nin site için
yazdığına bayt bayt eşit başlıksız havuz ya da birim (havuz: sürümün
oluşturma kimliği ve dosyanın taşıdığı değerler; birim: aynı istek)
CelikPanel'indir: "Bu, {release} sürümünün bu sitenin havuzu için yazdığı
metnin ta kendisi; bu yüzden CelikPanel onu kendi metni sayar. Bir sonraki
kaydedilen PHP ayarı onu CelikPanel’in başlığıyla yeniden yazar." Başka her
dosya "CelikPanel’in metni olarak tanınmadı" olur ve korunur. Havuz ve birim
Panelin açılışında üretilmez; benimsenen dosya bir sonraki yazmaya kadar eski
baytlarını korur. İki sürüm farklıdır: alpha.81'in havuzu
`/var/run/php/php<s>-fpm-<havuz>.sock` soketini `www-data` sahibiyle dinler,
alpha.82'ninki bu sunucunun soketini web sunucusu hesabı sahibiyle;
alpha.81'in birimi `User=` satırını istendiği gibi yazar, alpha.82'ninki
sunucuda var olan web sunucusu hesabını. Site oluşturma havuz ya da birim defter
satırı yazmaz (satır sayfanın ilk okumasında ya da ilk kaydetme, sürüm veya
birim değişikliğinde başlar); bu yüzden kimsenin okumadığı bir havuz Alan
Adları listesinde henüz yoktur.

**Alan Adları satırı ve bildirim.** Satırın rozeti ve alan adının üstündeki
satır sitenin dosyalarının en kötü durumunu gösterir (okunamıyor >
değiştirilemiyor > yok > düzenlendi / değiştirildi / tanınmadı > bilinmiyor >
değişmemiş; eşitlikte vhost önce). Agent'ın okumadığı dosya (`unknown`, neden
`not_read` ya da `agent_does_not_report`) CelikPanel'in değişmemiş metni
olduğu bilinmediği için onun üstünde sıralanır (2026-10-11 düzeltmesi;
bileşen testli ve sahte tarayıcıda denendi; gerçek sistemde ölçülmedi):
satırın rozeti `siteConfig.list.badge.unknown` "Bir yapılandırma dosyası
okunamadı; durumu bilinmiyor" der, `kind` dosyayı adlandırır; sayfa onu
"Durumu bilinmiyor: sunucu yanıt vermedi. Hiçbir şey değişmedi; Yeniden
kontrol et'i seçin." diye listeler (alan adının üstünde bunun için bildirim
yoktur). Karar veren havuz ya da birimse `kind` onu adlandırır; korunan, eksik,
okunamayan ya da değiştirilemeyen dosyada bildirim bunu söyler
(`siteConfig.notice.php_pool.*`, `siteConfig.notice.app_unit.*`; örneğin "Bu
sitenin PHP-FPM havuz dosyası CelikPanel dışında değiştirildi. CelikPanel onu
korudu ve seçiminizi bekliyor."). 2026-10-11'den beri okunamayan ve
değiştirilemeyen dosya bildirimleri "Sunucu yöneticisi dosyayı kontrol eder;
nedeni alan adının Yapılandırma dosyası sayfasında." ile, eksik dosyanınkiler
"Yeniden oluşturmak için alan adının Yapılandırma dosyası sayfasını açın." ile
biter. Sayfanın okuması havuz ve birim için gözlediğini kaydeder (yalnız
veritabanı); sayfa açıldıktan sonra satır sayfayla aynı şeyi söyler.

**Tümleştiriciler için.** `GET /api/v1/domains/{id}/site-config` her üst
düzey alanı vhost'unki olarak korur (tek dosya okuyan istemci değişmez) ve
`files[]` ekler — vhost, sonra PHP sitesinin havuzu, sonra Node sitesinin
birimi; her biri aynı biçimde, `kind` ve kendi `actions` ile — ve
`overall_state`, `overall_kind`. Agent'ın şu an yanıt vermediği dosya
`{"kind": …, "state": "unknown", "reason": "not_read", "actions": ["recheck"]}`
olur; diğerleri yine gösterilir. Bir tür için okumaya sahip olmayan bir Agent
`state: "unknown"`, `reason: "agent_does_not_report"` yanıtlar. `overall_state`,
dosyaların gösterilen durumlarının en yükseğidir (okunamıyor > değiştirilemiyor
> yok > korunan > unknown > managed_unchanged; eşitlikte ilk dosya;
2026-10-11: `unknown`, `managed_unchanged`in üstündedir), `overall_kind`
kararı veren dosyadır. `POST …/site-config/{keep,take,recreate,apply}`
aynı özetlerle `"kind": "php_pool" | "app_unit"` alır (yoksa vhost); başka bir
tür `400` (“kind is nginx_vhost, php_pool or app_unit”), sitede olmayan bir
tür `409 SITE_CONFIG_NOT_APPLICABLE` verir. `apply` ve “koruma kaldırıldı”
denetimi vhost'taki gibi dosya başına çalışır (`protection_removed` her türün
defter nedenidir). Alan Adları listesinin `site_config` alanı `kind` kazanır
(vhost için yoktur); yalnız defter satırlarından kurulur, satırı olmayan dosya
içinde yoktur. Sürüm eşleşmesi: havuzun iki Agent çağrısı Panel'in derlemesine
bağlıdır ve eski havuz çağrılarına geri dönüş yoktur (`Agent.MigratePHPPool`
artık Panel'in çağrı politikasında değil); birimin iki çağrısı
(`Agent.InspectAppUnit`, `Agent.ApplyAppUnit`) da aynı biçimde derleme
kapısından geçer (2026-10-11; bileşen testli,
`cmd/agent/build_gate_contract_test.go`; gerçek sistemde ölçülmedi): başka
derlemeden bir Agent “panel/agent build mismatch” yanıtlar ve hiçbir şey
yazmaz.

**On ikinci yerel kayıttan düzeltmeler (set12, 2026-10-11).** Bulgular on
ikinci kayıtta ölçüldü (Debian 13, Ubuntu 24.04, Arch;
`deploy/e2e/release-recovery/evidence/set12-20261011/`); yeni kod bileşen
testli ve gerçek bir Chrome'da geri döngü sahtesine karşı denendi; gerçek
sistemde ölçülmedi.
- *Okunmayan havuz Alan Adları satırına ulaşır* (U hücresi). Ölçülen: Agent'ın
  havuz kilidinin tuttuğu 60 sn'lik okumadan sonra sayfa havuzu `unknown` /
  `not_read` yanıtladı, satır ise `managed_unchanged` kaldı; çünkü satır defter
  satırlarından kurulur ve başarısız okuma hiç satır yazmadı. Artık başarısız
  okuma, havuzun ya da birimin en yeni defter satırına bir gözlem yazar (durum
  `unknown`, `not_read` nedeni ve hata sınıfı `timeout`, `agent_unreachable`,
  `agent_error` ya da `render_input_unavailable`; ya da `agent_does_not_report`
  (yöntemi olmayan bir Agent; sınıf yok); zaman); hiçbir özet, yol ya da karar
  değişmez. Satır "Bir yapılandırma dosyası okunamadı; durumu bilinmiyor"
  rozetini `kind` ile taşır; `site_config` alanına `reason` ve `read_error`,
  sayfadaki dosyaya `read_error` eklenir. Yanıt veren bir sonraki okuma onu
  değiştirir. Yalnız türün en yeni satırı ve yalnız `managed_unchanged`
  (`protection_removed` olmayan) ya da `unknown` kayıtlıysa değişir: başka
  durumdaki satır (sahibince düzenlenmiş, bütünüyle değiştirilmiş, kaynağı
  bilinmeyen, değiştirilemez, eksik, okunamaz) o olguyu korur,
  `protection_removed` satırı nedenini korur. Kaydı sitenin dosyalarını okuyan
  vhost sayfası yazar (kendi 5 sn'lik bağlamıyla; zaman aşımına uğrayan okuma
  isteğin bağlamını tükettiği için); tek dosyalık seçimler (koru, al, yeniden
  oluştur, uygula) kayıt yazmadan `SITE_CONFIG_NOT_READ` yanıtlar. Defter satırı
  henüz olmayan dosya hâlâ listede yoktur.
- *Hizmetin kendi denetiminin reddettiği geri koymadan sonra yeniden yükleme
  yok* (RP1 hücresi). Üçünde de ölçülen: havuz dizinindeki sahibe ait başka
  bir dosya yüzünden `php-fpm -t` havuzdaki "al" işlemini reddetti, sahibin
  havuzu geri kondu ve CelikPanel ardından PHP-FPM'i bu reddedilmiş
  yapılandırmayla yeniden yükledi; yanıt "PHP-FPM onunla çalışmaya devam
  ediyor" derken PHP-FPM `failed` (başlatma sınırı) oldu. Artık geri konan
  dosya yeniden okunur; işlemden önce çalışmayan hizmet ne denetlenir ne
  yeniden yüklenir (`service: not_running`; birim yine de zararsız
  `daemon-reload` alır, bu yüzden cümlesi systemd'in birimi yeniden okuduğunu
  söyler); aksi hâlde hizmetin kendi
  denetimi geri konan yapılandırmada çalışır (`php-fpm -t`; vhost için
  `nginx -t`; birim için `daemon-reload` ardından `systemd-analyze verify`,
  15 sn sınırı). Reddedilirse hizmet yeniden yüklenmez ve önceden yüklediği
  yapılandırmayla çalışır (`restore: confirmed`, `service: not_reloaded`,
  `service_reason: config_refused_elsewhere`; denetimin satırı yönetici için
  `details` ve `vars.line` içinde). Geçerse yeniden yüklenir (birimin
  uygulaması: `try-restart`), `service: reloaded`. Başarısız yeniden yükleme
  önceki gibi `restore: unconfirmed` kalır (`service: reload_failed`); geri
  konan dosya yeniden okunamıyorsa da öyle (`service` yok).
  `systemd-analyze` yoksa birimin uygulaması yeniden başlatılmaz
  (`service_reason: check_unavailable`; yalnız birim üretir). Bu 502
  yanıtlarının her biri `service_active` taşır (`true`: `active`,
  `reloading`, `activating`, `refreshing`; `false`: `inactive`, `failed`,
  `deactivating`; `unknown`: başka bir yanıt ya da yanıt yok: işlemden sonra
  `systemctl is-active`, 5 sn sınırı). Cümleler
  (`siteConfig.service.<tür>.<hizmet>[.<service_reason>]`, ekran kataloğu;
  `restore` `confirmed` ve `service` `not_reloaded` ya da `not_running` iken
  seçilir; `{line}` içeren cümle yalnız yanıt `vars.line` taşıyorsa kullanılır,
  bunu yalnız yöneticinin yanıtı taşır, aksi hâlde satırsız olan; ekran
  kataloğu yüklü değilken sunucunun kendi cümlesi geçerlidir, aynı sözcükler,
  satır parantez içinde). `php_pool` ve `nginx_vhost` üç, `app_unit` dört
  cümle üretir; kodun ürettiği bileşimlerin tamamı bu ondur:
  - `php_pool.not_reloaded.config_refused_elsewhere`: "Önceki dosya geri kondu.
    PHP-FPM yeniden yüklenmedi, çünkü yapılandırması başka bir dosya yüzünden
    reddediliyor — PHP-FPM daha önce yüklediği yapılandırmayla çalışmaya devam
    ediyor. Denetimin adını verdiği sorunu giderin ({line}), sonra PHP-FPM’i
    kendiniz yeniden yükleyin."
  - `php_pool.not_reloaded`: "Önceki dosya geri kondu. PHP-FPM yeniden
    yüklenmedi, çünkü yapılandırması başka bir dosya yüzünden reddediliyor —
    PHP-FPM daha önce yüklediği yapılandırmayla çalışmaya devam ediyor. Sunucu
    yöneticisi PHP-FPM denetiminin adını verdiği sorunu giderir, sonra
    PHP-FPM’i yeniden yükler."
  - `php_pool.not_running`: "Önceki dosya geri kondu. PHP-FPM bu değişiklikten
    önce çalışmıyordu; bu yüzden CelikPanel onu ne yeniden yükledi ne de
    başlattı. PHP-FPM’i kendiniz başlatın, sonra yeniden seçin."
  - `nginx_vhost.not_reloaded.config_refused_elsewhere`: "Önceki dosya geri
    kondu. nginx yeniden yüklenmedi, çünkü yapılandırması başka bir dosya
    yüzünden reddediliyor — nginx daha önce yüklediği yapılandırmayla çalışmaya
    devam ediyor. Denetimin adını verdiği sorunu giderin ({line}), sonra
    nginx’i kendiniz yeniden yükleyin."
  - `nginx_vhost.not_reloaded`: "Önceki dosya geri kondu. nginx yeniden
    yüklenmedi, çünkü yapılandırması başka bir dosya yüzünden reddediliyor —
    nginx daha önce yüklediği yapılandırmayla çalışmaya devam ediyor. Sunucu
    yöneticisi nginx -t’nin adını verdiği sorunu giderir, sonra nginx’i yeniden
    yükler."
  - `nginx_vhost.not_running`: "Önceki dosya geri kondu. nginx bu değişiklikten
    önce çalışmıyordu; bu yüzden CelikPanel onu ne yeniden yükledi ne de
    başlattı. nginx’i kendiniz başlatın, sonra yeniden seçin."
  - `app_unit.not_reloaded.config_refused_elsewhere`: "Önceki birim dosyası geri
    kondu ve systemd onu yeniden okudu. Uygulama yeniden başlatılmadı, çünkü
    systemd-analyze verify birimi reddediyor — uygulama başlatıldığı haliyle
    çalışmaya devam ediyor. Denetimin adını verdiği sorunu giderin ({line}),
    sonra uygulamayı kendiniz yeniden başlatın."
  - `app_unit.not_reloaded.check_unavailable`: "Önceki birim dosyası geri kondu
    ve systemd onu yeniden okudu. Uygulama yeniden başlatılmadı, çünkü
    birimin denetimi bu sunucuda çalıştırılamadı (systemd-analyze yok ya da
    bitmedi) — uygulama başlatıldığı haliyle çalışmaya devam ediyor. Birimi
    denetledikten sonra uygulamayı kendiniz yeniden başlatın."
  - `app_unit.not_reloaded`: "Önceki birim dosyası geri kondu ve systemd onu
    yeniden okudu. Uygulama yeniden başlatılmadı, çünkü birimin denetimi geçmedi
    — uygulama başlatıldığı haliyle çalışmaya devam ediyor. Sunucu yöneticisi
    denetimin adını verdiği sorunu giderir, sonra uygulamayı yeniden başlatır."
  - `app_unit.not_running`: "Önceki birim dosyası geri kondu ve systemd onu
    yeniden okudu. Uygulama bu değişiklikten önce çalışmıyordu; bu yüzden
    CelikPanel onu başlatmadı. Çalışması gerektiğinde kendiniz başlatın."

  Kim yapar: sunucu yöneticisi. `service: reloaded` için yeni cümle yok: önceki
  doğrulanmış cümle o zaman doğrudur. Kayıttaki RP2 durumu (sahip PHP-FPM'i
  durdurdu) artık `unconfirmed` yerine `restore: confirmed`, `service:
  not_running` yanıtlanır. PHP sürümü değiştirme yalnız kısmen değişmedi: ilk
  adımı hedef sürümün havuzunu başka her yazımla aynı yazımla yazar, dolayısıyla
  bu kuralı alır; ikinci adımı (kaynak sürümün havuzunu silmek) ve oradaki
  hatadan sonraki temizlik eskisi gibi denetimsiz yeniden yükler. Site
  oluşturmanın `WEB_SERVER_REFUSED_CONFIG` yanıtı yalnız nginx önceki
  yapılandırmayla yeniden yüklendiğinde verilir. Bu bloktaki üç açık
  alpha.83 adayında kapatıldı (bileşen testli; gerçek sistemde ölçülmedi):
  1. *Çalışma nasıl sürer.* Yukarıdaki her `not_reloaded` cümlesi artık şununla
     biter: "Ardından CelikPanel’in metnini hâlâ istiyorsanız yeniden seçin."
     (İngilizce: "After that, choose again if you still want CelikPanel’s
     text.")
  2. *Şu anda çalışmayan hizmet.* Yanıt `service: not_reloaded` ve
     `service_active: false` taşıyorsa cümle artık hizmetin çalışmaya devam
     ettiğini söylemez. Web sırayla şunları seçer:
     `<tür>.not_reloaded.check_unavailable.stopped` (yalnız
     `check_unavailable` için), `<tür>.not_reloaded.stopped` (`{line}` adlandırır;
     yöneticinin yanıtı) ve `<tür>.not_reloaded.stopped.plain`; `true`,
     `unknown` ve olmayan değer yukarıdaki cümleleri korur.
     `php_pool.not_reloaded.stopped`: "Önceki dosya geri kondu. PHP-FPM şu anda
     çalışmıyor, bu yüzden yeniden yüklenmedi; yapılandırması başka bir dosya
     yüzünden reddediliyor. Denetimin adını verdiği sorunu giderin ({line}),
     sonra PHP-FPM’i kendiniz başlatın. Ardından CelikPanel’in metnini hâlâ
     istiyorsanız yeniden seçin." `nginx_vhost.not_reloaded.stopped` aynısını
     nginx için söyler. `app_unit.not_reloaded.stopped`: "Önceki birim dosyası
     geri kondu ve systemd onu yeniden okudu. Uygulama şu anda çalışmıyor, bu
     yüzden yeniden başlatılmadı; systemd-analyze verify birimi reddediyor.
     Denetimin adını verdiği sorunu giderin ({line}), sonra uygulamayı kendiniz
     başlatın. Ardından CelikPanel’in metnini hâlâ istiyorsanız yeniden
     seçin." `app_unit.not_reloaded.check_unavailable.stopped`: "… Uygulama şu
     anda çalışmıyor ve CelikPanel onu başlatmadı, çünkü birimin denetimi bu
     sunucuda çalıştırılamadı. Birimi denetleyin, sonra uygulamayı kendiniz
     başlatın. Ardından …". `.stopped.plain` cümleleri (satırsız) "Sunucu
     yöneticisi denetimin adını verdiği sorunu giderir, sonra … başlatır" der.
     Ekran kataloğu yüklü değilken sunucunun kendi cümlesi geçerlidir ve hâlâ
     hizmetin çalışmaya devam ettiğini söyler (açık).
  3. *Çalıştırılamayan denetim ret değildir.* Agent'ın `systemd-analyze verify`
     çağrısı (`cmd/agent/app_rpc.go`, `appUnitVerifyOutcome`) araç yoksa,
     başlatılamazsa, öldürülürse, 15 sn içinde bitmezse ya da sessizce sıfırdan
     farklı çıkarsa `check_unavailable` yanıtlar; yalnız çıktısı olan sıfırdan
     farklı çıkış `config_refused_elsewhere` olur. Birim o zaman yeniden
     başlatılmaz ve `check_unavailable` cümlesi (yukarıda değişti) denetimin
     çalıştırılamadığını, yöneticinin birimi denetleyip uygulamayı elle yeniden
     başlatacağını söyler.
- *Uygulama biriminin PATH'i* (gözlem, Debian 13 a koşusu). Ölçülen: birimin
  `Environment=PATH=` satırı Panel'in Node dizinini zaten adlandırdığı hâlde,
  çıplak bir `node …` başlatma komutu birimin `ExecStart=/bin/sh -lc '…'`
  satırı altında 127 ile çıktı (`/bin/sh: 1: node: not found`). Neden çıkarımdır,
  ölçüm değil: o Debian'ın giriş kabuğunun `/etc/profile` okuyup `PATH`'i yeniden
  kurması (`sh -l` onu okur; kaydın hiçbir dosyası profili göstermez). Birim
  artık `Environment=PATH=<Node dizini>:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin`
  yazar (Node dizini `/opt/celikpanel/runtimes/node/<sürüm>/bin`; birimin Node
  sürümü yoksa yazılmaz; artık Agent'ın kendi PATH'i değil) ve komutu
  `/bin/sh -c` ile başlatır: başlatma komutu bir kabuk komut satırı olduğu için
  kabuk kalır, hiçbir CelikPanel özelliği giriş kabuğu gerektirmez. alpha.82 ve
  alpha.81'in yazdığı birimler yazıldıkları gibi karşılaştırılmaya devam eder
  (`-lc`, Agent'ın PATH'i); benimsenen birim bir sonraki yazımda yeni metni
  alır. Ölçülmedi: yeni birim gerçek bir sistemde çalışmadı; çıplak `node`'un
  artık başladığı beklenen bir şeydir, gösterilmiş değil; giriş profilinin
  `PATH`'e eklediği dizinlere güvenen bir uygulama onları artık almaz.
- *Bir seçimin yanıtı görünür alandadır.* Kaydın gerçek Chrome'u iki geri
  koyma bandının da dosya listesinin üstünde, tıklamadan sonra görünür alanın
  dışında çizildiğini gösterdi. Yanıt (bir ret ya da biten seçim) artık
  belirdiğinde kendini görünür alana kaydırır (`block: 'nearest'`) ve
  `role="status"` taşır (browser-inspect batch10 görüntüleri `100p8`, `100p9`;
  masaüstü EN, telefon TR).

**On üçüncü yerel kayıttan düzeltmeler (set13, 2026-10-11).** On üçüncü
kaydın bir gözlemi (`deploy/e2e/release-recovery/evidence/set13-20261011/`,
Observations) ve bir simetri; bileşen testli; gerçek bir sistemde ölçülmedi.
- *Sayfanın okuması vhost'ta gördüğünü kaydeder.* Ölçüldü: reddedilen bir
  alma işleminden sonra vhost'un defter satırı `foreign` / `nginx_refused`
  idi; sahip CelikPanel'in metnini elle geri koyunca sayfa `managed_unchanged`
  yanıtladı, Alan adları satırı ise bir sonraki yazıma kadar "Yapılandırma
  dosyası: seçiminiz gerekiyor" demeye devam etti (yeniden okuma yolu yalnız
  yazımı reddedilmiş satırı değiştiriyordu). Artık Yapılandırma dosyası
  sayfasının okuması (`GET …/site-config`, "yeniden denetle"si olarak), satır
  başka bir şey söylüyorsa bulduğunu vhost satırına yazar
  (`services.RecordSiteFileObservation`): durumu (`managed_unchanged`,
  `owner_edited`, `foreign` ya da `unknown_origin`), nedenini, dosyanın özetini
  ve zamanı; CelikPanel'in yazdığının özetini, bekleyen metni, yedeği ya da
  sahibin kararını asla. `managed_unchanged` okuması satırın reddedilmiş
  değişiklik nedenini (`nginx_refused`, `config_refused`, …) bitirir (yalnız
  aynı baytlarda "uygula"yı sunan `protection_removed` kalır). Korunan bir okuma, dosya nedenin
  kaydedildiği dosya olduğu sürece satırın nedenini (ret o baytlar hakkındadır)
  ve korunan satırın sertifika nedenini tutar; başka baytlarda ret kalkmıştır.
  Bir karar yalnız dosyanın özeti kararın verildiği özet olduğu sürece "güncel"
  kalır; bunu okumanın yazdığı özet belirler. Reddedilen bir değiştirme yine
  yeniden denetimce karara bağlanır; yok, okunamıyor, bilinmiyor ve yazılamıyor
  okumaları bu okumayla yazılmaz. Havuz ve birim satırları okumalarını zaten
  izliyordu (D-031 ikinci adım); orada kalan boşluk, aynı baytlarda hâlâ ret
  nedeni taşıyan `managed_unchanged` satır, kapandı. Testlerin kapsadığı satır
  geçişleri: reddedilen alma (`foreign` / `nginx_refused`) → sahip metni geri
  koyar → `managed_unchanged`, neden yok, liste satırında rozet yok → sahip
  yine düzenler → `owner_edited`; kararın özeti üstünde korunan okuma → karar
  güncel, başka özette → güncel değil; sonraki bir okumayla korunan
  `protection_removed`; havuzun `foreign` / `config_refused` →
  `managed_unchanged`.
- *Başarılı yazımda `service`.* Dosyanın hizmetini yeniden yükleyen
  (Agent'ın `Reloaded`'ı) bir alma, uygulama ya da yeniden oluşturmanın 200
  yanıtı artık `service: "reloaded"` ve `service_active` taşır (Agent
  ölçtüyse `systemctl is-active` değeri, değilse `"true"`: başarılı bir
  yeniden yükleme çalışan bir hizmettir); sözcükler 502 yanıtlarınınkiyle
  aynıdır, üç tür için de. Yeniden yüklemeyen yazım (sonuç `unchanged`) ikisini
  de taşımaz. Eklemeli; yeni cümle yok: biten seçimin bandı değişmedi.
  Önceden ölçülen: başarılı bir almanın 200'ü `service` alanı taşımıyordu ve
  yeniden yükleme yalnız günlükte görülüyordu.

### Alpha.83 güncellemesinden sonra kurulu sunucularda sahibin gözlemleri (2026-10-12)

Gözlemler, değişiklik değil. Sahip kurulu iki sunucuyu 11 Ekim 2026'da panelin
kendi güncelleme ekranından v0.1.0-alpha.83'e güncelledikten sonra 12 Ekim
2026'da iki ekran görüntüsü bildirdi (İngilizce arayüz, sunucu başına bir
tane). Bu girdi için laboratuvarda hiçbir şey ölçülmedi, hiçbir metin ya da
ekran değiştirilmedi ve kabul kanıtı değildir. D-024'e (mevcut neden, kimin
işlem yapacağı, somut sonraki eylem ve nasıl devam edileceği uzun listelerden
önce gelir; durmuş bir işlem aynı zamanda sürüyor gösterilmez) ve bilinen-durum
kuralına karşı konur.

1. **Kurulum sayfasının durmuş çalıştırma yönlendirmesi, tasarlandığı gibi
   görüldü (ikinci sunucu).** Kurulum planı güncellemeden önce yeniden
   açılmıştı ve son denetim hiç bitmemişti. Sayfa, adım listesinin üstünde
   "Setup stopped: its plan was reopened" başlığını ve bir kutu gösteriyor: bu
   bir hata değil, hiçbir şey geri alınmadı ve kendiliğinden hiçbir şey
   sürmeyecek; hangi denetim bekliyordu (posta ana makine adını ve ona uyan
   genel DNS ile ters DNS (PTR) kayıtlarını doğrula); sonraki eylem (planı
   gözden geçirip yeniden başlat; son denetim sonra yeniden koşar). Altında
   kapalı teknik ayrıntılar ve "Review a revised plan" düğmesi var. Son adım
   "Verify the prepared server" "Stopped" diyor, diğer her adım "Completed";
   hiçbiri "In progress" demiyor. Bu, yukarıdaki alpha.82 girdisinin dördüncü
   gözleminin (durdu ve sürüyor bir arada) kurulu bir sunucuda çözülmüş
   görülmesidir: neden, bekleyen denetim, kimin işlem yapacağı ve sonraki eylem
   adımlardan önce duruyor. Sahibin ekran görüntüsüne dayanır.
2. **Yalnız sahibin karşılayabileceği karşılanmamış önkoşul.** Bekleyen denetim,
   sunucu adresinin ters (PTR) kaydının posta ana makine adını söylemesini
   ister. 12 Ekim 2026'da dışarıdan okunduğunda kayıt başka bir ana makine adını
   söylüyor; bu yüzden sahip onu barındırma sağlayıcısında, CelikPanel dışında
   değiştirene kadar denetim geçmeyecek. Sayfadaki "Next" (planı gözden geçirip
   yeniden başlat) o kaydı değiştirmez; bu girdi sayfanın bunu sahibine söyleyip
   söylemediğini de söylemez, çünkü bu bildirilmedi ve okunmadı. Sahibin
   karşılanmamış önkoşuludur, Panel'in doğrulanmış bir hatası değildir.
3. **Eski durumlu bir Pano (ilk sunucu).** "System services" kartı "Unknown" ve
   "Component status is outdated. Open Components to rescan." diyor; "Needs
   attention" kutusu hiçbir sertifika ya da güvenlik duvarı ayarının işlem
   gerektirmediğini ve kurulu bileşenlerin yakın zamanda denetlenmediğini
   söylüyor. Nedeni ve sonraki eylemi söylüyor, bilinmeyen durumu sağlıklı gibi
   çizmiyor. Hata bildirilmeden bildirildi; yeniden taramadan sonra durumun
   düzelip düzelmediği bildirilmedi.
4. **Kenar çubuğundaki derleme kimliği sözcüğün ortasından satır kırıyor (iki
   sunucu).** Sunucu bilgisi `CelikPanel · v0.1.0-alpha.83 · build
   0447558e956d` yazıyor ve 12 karakterlik kimlik üçüncü karakterden sonra
   bölünüyor ("build 044", sonraki satırda "7558e956d"); başka bir numara gibi
   okunabilir. Görünüşle ilgili; sonraki sürüm için açık. Bildirilmeyenler:
   yeniden başlatma sırasında tam ekran lisans sayfası, güncelleme bildirimi ile
   kart, kurulum adresine doğrudan yüklemede anlık lisans sayfası.

### Alpha.84 güncellemesinden sonra kurulu sunucularda sahibin gözlemleri (2026-10-13)

Gözlemler, değişiklik değil. Sahip kurulu iki sunucuyu 13 Ekim 2026'da panelin
kendi güncelleme ekranından v0.1.0-alpha.84'e güncelledikten sonra aynı gün iki
ekran görüntüsü bildirdi (İngilizce arayüz, sunucu başına bir tane). Sahibin
mesajı kurulum sayfası görüntüsünü ilk sunucununki olarak adlandırdı; görüntünün
kendi kenar çubuğu ikinci sunucuyu adlandırıyor, bu yüzden gösterdiklerine göre
kaydedildi. Bu girdi için laboratuvarda hiçbir şey ölçülmedi, hiçbir metin ya da
ekran değiştirilmedi ve kabul kanıtı değildir. D-024'e (mevcut neden, kimin
işlem yapacağı, somut sonraki eylem ve nasıl devam edileceği uzun listelerden
önce gelir) ve bilinen-durum kuralına karşı konur.

1. **Pano kartı bileşenleri kendiliğinden kontrol ediyor (ilk sunucu).**
   "System services" kartı "5 / 5 running / installed" diyor; "Unknown" ve
   "Open Components to rescan" yok ve sahibin hiçbir şeye basması gerekmedi.
   alpha.83 güncellemesinden sonra, yukarıdaki girdinin 3. gözlemi aynı kartın
   "Unknown" ve "Open Components to rescan" dediğini göstermişti ve sahip elle
   yeniden taramıştı. Bu, D-032'nin tasarımının kurulu bir sunucuda görülmesidir
   ve sahibin ekran görüntüsünde o gözlemi çözer. "Needs attention" kutusu
   CelikPanel'in okuduğu hiçbir şeyin işlem gerektirmediğini söylüyor:
   sertifikalar, güvenlik duvarı ve kurulu bileşenler. Bildirilmeyenler: bir
   tarama tutulurken ya da Agent'a ulaşılamazken kartın nasıl göründüğü; bu
   sunucu için ne bir hata ne de bir lisans sayfası bildirildi.
2. **Kurulum sayfası alpha.83'ten beri değişmedi (ikinci sunucu).** Hâlâ aynı
   kutu ve adım listesiyle "Setup stopped: its plan was reopened" gösteriyor:
   son adım "Verify the prepared server" "Stopped" diyor, diğer her adım
   "Completed"; hiçbiri "In progress" demiyor. Beklenen durum, bu sürümün
   kusuru değil.
3. **Yalnız sahibin karşılayabileceği karşılanmamış önkoşul, hâlâ bekliyor.**
   Bekleyen son denetim, sunucu adresinin ters (PTR) kaydının posta ana makine
   adını söylemesini ister. 13 Ekim 2026'da genel bir çözümleyiciyle okunduğunda
   kayıt hâlâ sahibin alan adına ait başka bir ana makine adını söylüyor; yani
   sahibin barındırma sağlayıcısında, CelikPanel dışında yapacağı işlem hâlâ
   bekliyor. Sayfadaki "Next" (planı gözden geçirip yeniden başlat) o kaydı
   değiştirmez; bu girdi sayfanın bunu sahibine söyleyip söylemediğini de
   söylemez. Sahibin karşılanmamış önkoşuludur, Panel'in doğrulanmış bir hatası
   değildir.
4. **Kenar çubuğundaki derleme kimliği hâlâ sözcüğün ortasından satır kırıyor
   (iki sunucu).** Sunucu bilgisi `CelikPanel · v0.1.0-alpha.84 · build
   f0157e6c8f16` yazıyor ve 12 karakterlik kimlik üçüncü karakterden sonra
   bölünüyor ("build f01", sonraki satırda "57e6c8f16"); başka bir numara gibi
   okunabilir. Görünüşle ilgili; sonraki sürüm için açık, değişmedi.
   Bildirilmeyenler: güncellemenin panel içindeki doğrulama sonucu, Agent'ın
   sürümü, güncelleme sırasında tam ekran lisans sayfası.

### Ters DNS yayılırken ve bütün kontroller geçtikten sonra kurulumun son kontrolü (2026-10-14)

**Sahibin gözlemi.** Sahip 13 ve 14 Ekim 2026'da ikinci sunucuda (Frankfurt,
v0.1.0-alpha.84) kurulumun son adımı "Verify the prepared server" ile uğraştı.
Son kontrol, sunucu adresinin ters DNS (PTR) adını bekliyordu. Sahip bu adı VPS
sağlayıcısında çoktan değiştirmişti. Sağlayıcı değişikliği hâlâ yayıyordu ve
genel çözümleyici 1.1.1.1 önbellekteki eski adla yanıt veriyordu. Bu sırada:

1. Adım "Waiting for you" diyordu. Kutu gözlenen ve beklenen adı söylüyor,
   adın sağlayıcıda ayarlanacağını ve kurulumun kendiliğinden yeniden kontrol
   edeceğini belirtiyordu. Ama sağlayıcıda yapılan değişikliğin genel DNS'e
   ulaşmasının zaman aldığını, hangi çözümleyiciye sorulduğunu ya da
   CelikPanel'de başka bir şey gerekmediğini söyleyen bir şey yoktu. Sahip ne
   yapacağını sormaya devam etti.
2. "Check requirements again" düğmesinden sonra bütün kontroller geçti. Adım
   bu kez "Waiting for requirements" dedi. Altında hareketsiz bir kutu vardı:
   "These checks passed. Waiting for the server to confirm setup completion."
   Hiçbir hareket yoktu, düğmeler hâlâ etkindi ve yapılacak bir şey olmadığını
   söyleyen bir şey yoktu. Bekleyen çalışma ancak 20 saniyelik bir sonraki
   geçişinde tamamlandı. Sahibin sözleri, özünde şöyle:
   - bu insanların kafasını karıştırır;
   - ne yapacaklarını bilmezler ve sabırsızlıkla bir şeylere basarlar;
   - beklemeleri gerekiyorsa bekletilmeli ya da açıkça beklemeleri söylenmeli;
   - işlem yapıyor görünmüyorken kimse iki dakika beklemez.

Bu, D-024'ün kuralıdır: mevcut neden, kimin işlem yapacağı, sonraki eylem ve
işin nasıl devam edeceği söylenir. Bekleme pasif ya da sahibin işi değilken
sahibin işiymiş gibi gösterilmez. Şema, defter ya da sürüm geçişi yok; işlem
JSON'u değişmedi.

**Ne değişti.**

- **A. Çalışma sahibin geçen kontrolüyle tamamlanır.** Bekleyen kurulum
  çalışanının 20 saniyelik uykusu, panel başına bir uyandırma sinyaliyle (tek
  yerlik tamponlu kanal) de biter.
  - Sinyali yalnız sahibin açık kontrolü gönderir:
    `GET /api/v1/setup?check=1&manual=1`. O da yalnız bütün kontroller geçtiyse
    ve son çalışma son doğrulamasında bekliyorsa.
  - İstek işleyici kurulumu tamamlamaz ve değişiklik başlatmaz. Çalışan kendi
    tek geçişinde yeniden kontrol eder ve tamamlar.
  - Sayfa sorguları `manual=1` göndermez. Gözetimsiz 20 saniyelik aralık
    değişmedi.
- **B. Tamamlanma etkin ve sınırlı gösterilir.** Geçen bir kontrolden sonra
  başlık ve son adım "Kurulum tamamlanıyor" der.
  - Adımda ve şu cümlenin yanında dönen bir simge vardır: "Bütün kontroller
    geçti. Panel kurulumu şimdi tamamlıyor; sizin bir şey yapmanız gerekmiyor.
    İş bitince bu sayfa kendiliğinden güncellenir."
  - Sayfa işlemi 3 yerine 1,5 saniyede bir okur.
  - Bu durum, çalışma son kontrolden çıkınca biter. Çalışmanın kendisi yeni ve
    farklı bir karşılanmamış sonuç kaydederse de biter; o sonuç gösterilir.
  - 60 saniye içinde doğrulama gelmezse sayfa sonucun bilinmediğini söyler (bu
    bir hata değildir) ve sayfanın yeniden yüklenmesini ister. Durum sürerse
    kurulum çalışmasının durmuş olabileceğini ve
    `sudo systemctl restart celikpanel-panel` komutunun aynı kurulumu, biten
    adımları tekrarlamadan son kontrolünden sürdüreceğini belirtir.
    "Gereksinimleri tekrar kontrol et" ve "Bu sayfayı yeniden yükle" sunulur.
  - Pasif "These checks passed…" metni kaldırıldı.
- **Tamamlanırken "Planı düzenle" sunulmaz.** Bu adımda çalışmayı durduran tek
  denetimdir. Düğme ve yardım satırı, 60 saniyelik bildirimle ya da çalışma
  yeniden beklemeye geçince geri gelir; davranışı değişmedi.
- **C. Ters DNS beklemesi kendi adıyla söylenir.** Yalnız ters DNS
  uyuşmazlığını bekleyen son kontrol "Waiting for you" yerine "Ters DNS
  bekleniyor" der. Yanında açık bir plan düzeltmesi varsa yine "Sizi bekliyor"
  der. Yönlendirmeye şu cümle eklendi: "Sunucu sağlayıcınızda yapılan bir
  değişikliğin genel DNS’e ulaşması birkaç dakikadan birkaç saate kadar
  sürebilir; çünkü DNS çözümleyicileri eski adı, kayıtlı kopyalarının süresi
  dolana kadar kullanır. Değişikliği yaptıysanız CelikPanel’de başka bir şey
  yapmanız gerekmez."
- **D. Eski yanıtlı ilk çözümleyici artık karar vermez.** Agent'ın posta
  kimliği sorgusunda, beklenen ad olmayan bir PTR yanıtı (ya da PTR olmaması)
  sonraki çözümleyiciye de sorulur.
  - Beklenen adı ve eşleşen ileri A/AAAA kaydını veren herhangi bir
    çözümleyici kimliği kanıtlar.
  - Aksi halde ilk gözlem eskisi gibi bildirilir. Ancak ana makineyi adlandıran
    ama ileri kaydı henüz eşleşmeyen bir PTR yanıtı öne alınır.
  - Eşleşen bir ilk yanıttan sonra başka sorgu yapılmaz.

**Kanıt.** Commit'ler: `a94f83cb0`, `febbe09e3`, `c714238d6`, `e358ebe3c`.

- Yeni Go testleri:
  - eski yanıtlı çözümleyici durumları
    (`TestMailDNSIdentityAsksNextResolverWhenFirstAnswerIsStale`, altı durum);
  - açık kontrolün, bekleyen çalışmayı 20 saniyelik aralıktan çok önce
    tamamlatması. Düz bir kontrol okuması ve bir işlem okuması hiçbir şeyi
    uyandırmaz, tamamlamaz ve değişiklik başlatmaz. Parametre adı değiştirilmiş
    olumsuz kontrol 5,6 saniyede başarısız oldu.
- Yeni web testleri (`web/tests/setup-finishing-mounted.test.mjs`, İngilizce ve
  Türkçe). "Planı düzenle" kontrolleri, o değişiklik olmayan ekrana karşı
  başarısız olur:
  - dönen simgeler, "Gereksinimleri tekrar kontrol et" ve "Planı düzenle"
    olmadan tamamlanma, 1,5 saniyelik okumalar, tıklamasız ve yalnız GET
    istekleriyle bitiş;
  - 60 saniyelik geri dönüş;
  - yeni karşılanmamış sonucun tamamlanmayı bitirmesi.
- Güncellenen son kontrol testleri ters DNS etiketini ve metnini kapsar.
- Sayılar:
  - `npm test` 1348/1348; `npx tsc --noEmit` temiz;
  - `go test ./cmd/panel/...` 1538 test ve 1662 alt test geçti, 6 atlandı;
  - `go test ./cmd/agent/...` 1798 test ve 2822 alt test geçti, 29 atlandı,
    0 başarısız.

Go çalıştırmaları WSL konuğu `CelikPanel-S2-Debian` içinde yapıldı. Bu konuk
kendisi de çalışan bir CelikPanel sunucusudur: BIND etkin, bir `celikpanel`
grubu ve canlı bir Agent durum kökü var. Bu haliyle Agent paketi, bu dalda da
`e3c8f735a` üzerinde de aynı 19 testte başarısız olur. Yukarıdaki Agent sayısı,
testlere temiz bir sunucu gösteren özel bir bağlama ad alanında ölçüldü:
`/var/lib/celikpanel-agent-private` ve `/run/celikpanel` üzerine boş dizinler
ve `celikpanel` satırı olmayan bir `/etc/group`. Konuğun kendisi değiştirilmedi.

**Açık kalanlar.**

- Yanıt veren çözümleyici sayfada adlandırılmıyor, çünkü Agent bunu
  bildirmiyor.
- D değişikliği yalnız Agent güncellendikten sonra etkili olur. O zamana kadar
  eski yanıtlı ilk çözümleyici yine uyuşmazlık gibi okunabilir; ama yukarıdaki
  metin artık bu beklemeyi açıklıyor.
- Geçen bir kontrolden sonra çalışanın kendi yeniden kontrolü öncekiyle tıpatıp
  aynı karşılanmamış sonucu bulursa, sayfa bunu henüz yeniden kontrol
  yapılmamış olmaktan ayıramaz. Bu durumda hemen değil, 60 saniyelik "bilinmiyor"
  bildirimiyle biter.
- Hiçbir kurulu sunucu değiştirilmedi. Buradaki hiçbir şey kurulu bir sunucuda
  kabul kanıtı değildir.

### Hareketsiz görünen bekleme ekranları: sahibin kuralı ve bekleme durumlarının denetimi (2026-10-14)

**Sahibin gözlemi.** Yukarıdaki kayıttaki bildirimden sonra sahip 14 Ekim 2026'da
her ekran için bir kural koydu. Özünde:

- kullanıcıyı bekleten bir ekran ya görünür biçimde bekler (hareketle; araya
  girebilecek denetimler devre dışıdır) ya da yapılacak bir şey olmadığını ve
  kendiliğinden güncelleneceğini açıkça söyler; ve işi çabuk bitirir;
- etkin düğmelerin yanında duran hareketsiz bir bekleme cümlesi kusurdur:
  hareketsiz görünen bir ekranın önünde kimse iki dakika beklemez;
- sahibin payına düşen iş bitmişken ekran hiçbir zaman "Sizi bekliyor" demez;
  örneğin sağlayıcıda yapılan bir değişiklik yayılırken.

Bu, D-024'ün (mevcut neden, kimin işlem yapacağı, sonraki eylem ve işin nasıl
devam edeceği) beklemeye uygulanmasıdır; ilgili yerde D-032 de geçerlidir (panel
kendisi bakar; okuyabileceği bir durumu öğrenmek için sahibe düğmeye bastırmaz).
Şema, defter ya da sürüm geçişi yok; aşağıda bir eklemeli yanıt alanı ve üç
eklemeli profil alanı var.

**Denetim.** Web arayüzü, bir sayfanın sunucuyu, bir arka plan işlemini, bir
yoklamayı, bir sağlayıcıyı, lisansı ya da dış bir denetimi beklediği her durum
için kaynaktan okundu: 37 durum. Kapsam: kurulum (son kontrol dışındaki
aşamalar), Bileşenler ve bileşen sayfaları, Pano, lisans ve erişim katmanları,
panel güncelleme akışı, alan adı sertifikaları ve HSTS, DNS, içe aktarma, PHP,
yedekler ve kenar çubuğundaki yapı damgası. Sonuç: 18 durum kurala zaten
uyuyordu, 16'sı uymuyordu ve burada değiştirildi, 3'ü uymuyor ve açık kaldı
(aşağıda). Her satır koddan, dosya ve satır numarasıyla okundu; hiçbiri kurulu
bir sunucuda ölçülmedi.

**Ne değişti.**

- **Kurulum: kesilen okumadan sonra yeniden bağlanma ve planlı sertifika
  yeniden başlatması.** Cümlenin yanında dönen bir simge. Cümle artık sayfanın
  birkaç saniyede bir sunucuya kendiliğinden yeniden sorduğunu ve yapılacak bir
  şey olmadığını söylüyor; önceden sahibe "Bu işleme yeniden bağlan" düğmesine basmasını
  söylüyordu. 60 saniye sonra simge durur; sayfa sonucun bilinmediğini (hata
  olmadığını), sormaya devam ettiğini ve paneli sunucuda nasıl denetleyeceğini
  söyler (`sudo systemctl status celikpanel-panel`, sonra
  `sudo systemctl start celikpanel-panel`); "Bu sayfayı yeniden yükle" sunulur.
- **Kurulum: "Gereksinimleri tekrar kontrol et" ve "Bu bağlantıyla kuruluma devam et".**
  İstek sürerken dönen simge.
- **Bileşenler güvenlik duvarı bandı (alpha.84 notlarındaki O4 ve O5).** Kodlu
  yanıt sayfanın dilinde söylenir (Türkçe sayfada sunucunun İngilizce cümlesi
  yerine `err.AGENT_UNREACHABLE`); bant, sayfanın aldığı her taramada güvenlik
  duvarını yeniden okur.
- **Pano "İlgi istiyor" bölümü (O6).** Okumalarından biri `AGENT_UNREACHABLE` ile
  reddedildiyse bildirim, "bu bir şeyin yanlış olduğu anlamına gelmez" yerine
  Agent'ı ve sahibin komutlarını (`err.AGENT_UNREACHABLE`) adlandırır.
- **Pano Posta paketleri kartı.** Sayfanın kendi kontrolünü izler: kontrol
  ediliyor (dönen simgeyle), bir değişiklik bekletiyor, kontrol edilemedi ya da
  yakın zamanda kontrol edilmedi. "Yeniden taramak için Bileşenleri aç" ve
  "…posta durumuna güvenmeden önce yeniden tarayın" kaldırıldı.
- **Posta profili metni.** Adlar ve açıklamalar profil kimliğine göre
  katalogdan gelir. Panel engel ve uyarı cümlelerini artık türlü gönderir
  (`blocked_code` ile `blocked_vars` ve `warning_code`; eski metnin yanında, o
  metin eski sayfalar için kalır); sayfa kodu kendi dilinde söyler. Üç sunucu
  cümlesi artık "run a fresh scan" ya da "run another scan" demez; durumu bir
  sonraki bileşen kontrolünün doğrulayacağını söyler. Son denemenin hatası,
  "Son deneme şunu bildirdi:" girişinin ardından sunucunun kendi sözleriyle
  kalır.
- **Sunucu değişikliği beklemeleri** (Bileşenler bandı, Pano güvenlik duvarı
  penceresi). Şu cümle eklenir: "Bu sayfa birkaç saniyede bir yeniden denetler
  ve bu beklemeyi kendiliğinden kaldırır; sayfayı yeniden yüklemeniz gerekmez."
  Doğrulanamayan durum artık sayfanın yeniden yüklenmesini istemez. Bir bileşen
  sayfasının kurulum penceresi hazır olma durumunu bir kez okuyordu; artık
  pencere açıkken 5 saniyede bir okur (yalnız GET).
- **Uzun bir isteği devre dışı ve hareketsiz bir etiketin arkasında yürüten
  düğmeler** (alan adı sertifikası alma, etkinleştirmeyi yeniden deneme ve
  yükleme, panel sertifikası, bölge yayımlama, PHP sürümü, içe aktarma
  incelemesi ve çalıştırma, depo etkinleştirme, sürüm kaldırma). İstek
  süresince düğmenin dönen simgesi.
- **HSTS geri çekilmesi (saat kuralı).** Alan adı SSL yanıtına
  `settings.hsts_retire_remaining_seconds` eklendi: yanıt yazılırken sunucunun
  saatiyle kalan süre; `hsts_retire_after` korunur. Sayfa sonu, yanıtı aldığı
  andan tarihler ve kendi saatini sunucunun damgasıyla karşılaştırmaz. Alanı
  göndermeyen eski panelde eski kural sürer.
- **Kenar çubuğu yapı kimliği.** "build" ve 12 karakterlik kimlik tek bir birim
  olarak kalır; satır artık kimliğin içinde kırılmaz. Tam kimlik başlıkta ve
  ekran okuyucu metnindedir.
- **Laboratuvar araçları.** Sahte sunucu lisans erişim denetimini panel gibi
  `valid_for_seconds` ile yanıtlar ve bir `clockSkew` denetimi vardır. 9. ve
  11. setlerin soğuk yükleme araçları zamanlı tıklamayı sayfanın son anına göre
  planlar.

**Kanıt.** Commit'ler `2e273cc55` ile `1c5454c53` arası (on üç commit; bu işin
parçası olmayan `a87ce0b97` hariç).

- Web, her değişiklik için bağlanan testler: kurulumda yeniden bağlanma, sınırlı
  bildirimi ve kontrol düğmeleri; Bileşenler güvenlik duvarı bandının Türkçesi
  ve yeniden okunması; Agent'lı Pano ilgi bildirimi; posta kartının durumları ve
  türlü metni; sunucu saati geride, ileride ve eski panelle HSTS; sertifika,
  bölge, PHP ve içe aktarma simgeleri; kurulum penceresinin yeniden okuması;
  Bileşenler hazırlık bandı. Her biri, değişiklikten önceki ekrana karşı
  başarısız oldu. Depo ve sürüm kaldırma düğmelerinin yalnız kaynak denetimi
  var; yapı damgası kaynaktan çizilir ve eski sınıfla başarısız olur.
- Web, kod listesi: bir test `mailProfileTextCodes` listesini panelin
  kaynağından okur ve her kod için aynı değerleri kullanan, tarama sözü
  geçmeyen İngilizce ve Türkçe birer cümle ister.
- Go: `TestStampHSTSRetireRemaining`,
  `TestDomainSSLAnswerCarriesHSTSRetireRemaining`,
  `TestMailProfileTextCodesAreListed` (kod türündeki her sabit listededir),
  `TestMailProfileViewTypesItsSentences`.
- Sayılar: `npm test` 1375/1375; `npx tsc --noEmit` temiz; beş katalog çiftinin
  hepsinde İngilizce ve Türkçe anahtar kümeleri eşit;
  `go test ./cmd/panel/...` 1542 test ve 1665 alt test geçti, 6 atlandı,
  0 başarısız (WSL konuğu `CelikPanel-S2-Debian`). Agent paketi ne değiştirildi
  ne çalıştırıldı.
- Sahte sunucu yerel bir portta elle ölçüldü: etkin lisans için 59,2 saniye
  kaldı; `clockSkew` −420 ile damga 420 saniye kaydı, kalan süre 59,1 saniye
  kaldı; eksik lisans 0 yanıtladı.

**Açık kalanlar.**

- **Satır 16, bağlantı kesildikten sonra bileşen işlemi kilidi:** hareketsiz bir
  WifiOff simgesi, sınırsız olarak 3 saniyede bir yeniden deneme; yeniden
  yükleme sunuluyor. Sınır ve metni için sahibin kararı gerekir.
- **Satır 25, panel güncelleme kartının hazır olma durumu:** sunucunun boş olup
  olmadığını öğrenmek için sahip "Tekrar dene"ye basar. Sahibin kararı
  gerekir; kendiliğinden okumalar kartın denetim durumunu her seferinde yeniden
  çizerdi.
- **Satır 35, bir alan adının "DNS değişikliği yayılıyor" durumu:** doğru
  olarak sahibin işi sayılmıyor, ama kendiliğinden yeniden okunmuyor. Dış DNS
  sorgularının sıklığı için sahibin kararı gerekir.
- **Şablonlu metin.** `component_not_installable` platform ayrıntısını taşımaz
  (o yalnız eski metinde var); hizmet yerine bir rolü adlandıran gereksinim,
  rolün belirteciyle gösterilir. Posta profilleri dışındaki sunucu cümleleri hâlâ
  "rescan" diyor (`managed_service_handlers.go` içindeki önbellek durumu reddi,
  `store_backend.go` içindeki teklif durumları).
- **Laboratuvar araçları.** Soğuk yükleme araçları değiştirildi ama
  çalıştırılmadı; bir konukta çalıştırılmaları gerekir.
- Buradaki hiçbir şey kurulu bir sunucuda ya da yerel bir kayıtta ölçülmedi ve
  kabul kanıtı değildir. Hiçbir kurulu sunucu değiştirilmedi.

**Satır 16, 25 ve 35: karar verildi ve yapıldı (2026-10-14).** Sahip yukarıda
açık kalan üç satır için karar verdi; üçü de kaynakta, bağlanan testlerle
yapıldı ve kurulu bir sunucuda ölçülmedi.

- **Satır 16** (`8e68b3ce2`). Bağlantı kesildiğinde bileşen işlemi kilidi
  "Yeniden bağlanılıyor…" yanında dönen bir simge gösterir ve sayfanın birkaç
  saniyede bir sunucuya kendiliğinden yeniden sorduğunu, hiçbir düğmeye
  basılması gerekmediğini söyler. Kullanılabilir yanıt gelmeden 60 saniye
  geçince simge durur ve kilit, sonucun henüz bilinmediğini, bunun başarısızlık
  anlamına gelmediğini, sunucunun işlemin kaydını tuttuğunu ve panelin sunucuda
  nasıl denetleneceğini söyler (`sudo systemctl status celikpanel-panel`, sonra
  `sudo systemctl start celikpanel-panel`); "Sayfayı yenile" kalır. Okumalar 3
  saniyede bir sürer ve genel kilit kalır. Kaydedilmiş bir hata kendi metnini
  korur.
- **Satır 25** (`3abbe3f76`). Panel güncelleme kartı sunucunun meşgul olduğunu
  söylerken hazır olma durumunu 5 saniyede bir yeniden okur: yalnız GET, aynı
  anda tek okuma, yalnız sekme görünürken ve denetim görünümünü çizmeden.
  Meşgul metni, bir okuma hazır diyene kadar kalır; doğrulayamayan bir okuma
  gösterileni değiştirmez. Meşgul metninin altında
  `services.mutationReadiness.autoResume` durur ve "Tekrar dene" kalır.
  Okumalar sekme gizlenince ve kart meşgul durumundan çıkınca durur. Hiçbiri
  güncelleme başlatmaz ya da kabul ettirmez.
- **Satır 35** (`0ad26074d`). Bir alan adının DNS değişikliği yayılırken ve
  sekme görünürken bağlantı kartı, "Tekrar kontrol et"in gönderdiği GET ile
  30 saniyede bir, en çok 60 kez (görünür bir sayfanın 30 dakikası) yeniden
  kontrol eder. Sağlayıcıdaki bir değişikliğin yayılmasının birkaç dakikadan
  birkaç saate kadar sürebileceğini, sayfanın kendiliğinden kontrol ettiğini ve
  bir şey yapılması gerekmediğini, son kontrolün zamanını da söyler (yanıtın
  `checked_at` damgası, yoksa sayfanın yanıtı aldığı an; tarayıcı saatiyle asla
  karşılaştırılmaz). Sonra durur ve son kontrolde değişikliğin hâlâ yayıldığını,
  bunun bir hata olmadığını, "Tekrar kontrol et"in kullanılabileceğini ya da
  daha sonra yeniden bakılabileceğini söyler.
- Sayılar: `npm test` 1386/1386 (on bir yeni test: her biri değişiklikten
  önceki ekrana karşı başarısız olan dokuz bağlanan test ve iki metin
  denetimi); `npx tsc --noEmit` temiz. Go değiştirilmedi
  ve çalıştırılmadı.

### Alpha.85 yayımından sonra kurulu sunucular: sahibin bildirdikleri (2026-10-15)

Sahip iki kurulu sunucuyu da panelin kendi güncelleme ekranından
v0.1.0-alpha.85'e güncelledi ve ekranların gösterdiğini bildirdi. 15 Ekim 2026
09:58Z'de yazıldı. Bu girdi için sürümü hazırlayan kişi kurulu hiçbir sunucuda
bir şey ölçmedi, hiçbir metin ya da ekran değiştirilmedi ve kabul kanıtı
değildir. D-024'e (mevcut neden, kimin işlem yapacağı, somut sonraki eylem ve
nasıl devam edileceği uzun listelerden önce gelir; bilinmeyen sonuç başarısızlık
değildir), D-033'e (sahibi bekleten bir ekran beklediğini gösterir ya da bir şey
yapması gerekmediğini söyler) ve bilinen-durum kuralına karşı konur.

Kaynak: sahibin 15 Ekim 2026 tarihli altı ekran görüntüsü ve mesajı, yaklaşık
07:00Z'de alındı. Sahip iki güncellemeyi de panelin kendi güncelleme ekranından
başlattı ve sunucularda başka hiçbir şeye dokunmadı; sürümü hazırlayan kişi
onları güncellemedi, onlara bağlanmadı ve ölçmedi. 15 Ekim 2026 09:58Z'de
yazıldı. Aşağıdaki her şey sahibin gözlemi ve dışarıdan bir okumadır; kabul
kanıtı değildir ve hiçbir P0 işini kapatmaz.

(a) **İki sunucu da v0.1.0-alpha.85 çalıştırıyor.** Ayarlar → CelikPanel
    güncellemeleri sayfası Frankfurt'ta (72.62.38.15, Debian 13, çekirdek
    6.12.107+deb13-amd64, çalışma süresi 36 g 12 sa) ve Boston'da (2.25.80.4,
    Ubuntu 24.04.4, çekirdek 6.8.0-139-generic, çalışma süresi 37 g 14 sa)
    "Current version v0.1.0-alpha.85" ve "Current commit
    36c33c4531ee6c1306d324db7a666403176f3bf7" gösteriyor. Kenar çubuğu ikisinde
    de "CelikPanel · v0.1.0-alpha.85 · build 36c33c4531ee" yazısını tek satırda
    gösteriyor: alpha.84'te görülen sözcüğün ortasından satır kırılması gitti.
    Bu düzeltmenin kurulu bir sunucuda ilk gözlemidir; set16 onu yalnız bir
    laboratuvarda okumuştu.

(b) **Frankfurt, güncellemesi sırasında: beklenen bir yeniden başlatma için
    sorun gibi görünen bir bildirim.** Hedef ayrıntılarından önce (Target
    version v0.1.0-alpha.85, Sequence 85, Package size 66146417 bytes, SHA-256
    `cb6424b7…`) güncelleme sayfası uyarı renginde bir bildirim gösterdi: "The
    state of the update to v0.1.0-alpha.85 could not be read just now, so it is
    not known whether it has finished. The update notice reads it again by
    itself. Do not start another update." Aynı anda bir toast da vardı:
    "CelikPanel updates — The state of this update could not be read just now,
    so whether it is still running or has finished is not known. This notice
    reads it again by itself; do not start another update. The connection was
    interrupted; the panel may be restarting. The same operation will be
    tracked. Navigate; updates locked. v0.1.0-alpha.85 · T+02:59 · ID
    f142f0a883f393df25bda7927dfb2c70". Sonra sayfa güncellemenin bittiğini
    bildirdi ve sürüm değişti. Sahibin sözleri özetle: ortada bir sorun yokken
    bu bir sorun mesajı gibi görünüyor, çünkü panel güncellemenin parçası olarak
    yeniden başlıyor; işlem söylediği şeyi yaparken daha az ürküten bir mesaj
    doğrudur, sorun dili yalnız gerçek bir soruna aittir. Sahibin gözlemi olarak
    kaydedildi. Metin bilinmeyen bir sonuç konusunda dürüsttür (D-024:
    bilinmeyen sonuç başarısızlık değildir); sahibin itiraz ettiği,
    güncellemenin kendi beklenen yeniden başlatma penceresi içinde nasıl
    sunulduğu ve iki yüzeyin aynı şeyi söylemesidir.

(c) **Sonraki sürüm için açık (D-033, D-024): beklenen yeniden başlatma
    sırasında sakin ilerleme.** Güncellemenin kendi beklenen yeniden başlatma
    penceresinde sayfa, T+ sayacıyla sakin bir ilerleme göstermelidir ("panel
    güncellemenin parçası olarak yeniden başlıyor; bu sayfa kendiliğinden
    yeniden bağlanır"). Uyarı yüzeyi ve "bilinmiyor" ifadesi yalnız beklenen
    pencere geçtikten sonra ya da doğrulanmış bir başarısızlıkta görünmelidir.
    Aynı şeyi söyleyen bir bildirim şeridi artı bir toast değil, tek bir
    bildirim. Nereye bakılacağı (her biri yazıldığı sırada bu dalda var olduğu
    doğrulanarak): `web/src/components/SystemUpdateOperation.tsx`
    (`panelUpdate.connectionLost` ile başarısız olan okumaların ~550 ve ~599.
    satırlarda, durum okumalarının ~1135–1144 arasında `true` yaptığı ve
    ~1920'de kullanılan `disconnected` bayrağı; ~1550–1596 arasındaki `phase:
    'unknown'` görünümü; 55. satırdaki `NOT_FOUND_GRACE_MS` (120000 ms) yalnız
    tam bir 404 için tanınan süredir, kopan bağlantı için değil);
    `web/src/lib/systemUpdateWatchdog.ts` 6. satırdaki bekçi sabiti
    `SYSTEM_UPDATE_BLOCKING_DEADLINE_MS` (2 dakika); ve
    `web/src/components/PanelUpdateCard.tsx` (~382. satır
    `panelUpdate.card.unknown`'u seçer, metni
    `web/src/i18n/screens/server/en.ts` 1130. satırda; toast metni
    `panelUpdate.tracking.unknown` ile eşleşir, `web/src/i18n/en.ts` 160.
    satır). Bu kayıt için izlenmeyenler: toast'u hangi bileşenin çıkardığı ve
    yeniden başlatmanın toplamda ne kadar sürdüğü (toast alındığında T+02:59
    gösteriyordu).

(d) **Boston'un Panosu güncellemeden sonra.** Sistem hizmetleri "5 / 5 running /
    installed", hiçbir şeye basılmadan. Mail stacks "Partially installed —
    Webmail: Some components are already present. Installing this profile
    completes the full plan without removing the services already in place." (bu
    sürümün türlenmiş uyarı metni, `partly_present`). Needs attention: "Nothing
    CelikPanel read needs action: certificates, the firewall and the installed
    components." Güncellemeden önce (alpha.84, aynı sabah) Boston'un Needs
    attention bölümü "Part of this server's state could not be read, so this
    list may be incomplete…" yazısını Try again / Retry düğmesiyle göstermişti;
    güncellemeden sonra okuma başarılı oldu. Önceki başarısız okumanın nedeni
    bilinmiyor (bildirilmedi, ölçülmedi).

(e) **Frankfurt'un Panosu güncellemeden hemen sonra.** Sistem hizmetleri
    "Checking components…" ve dönen bir gösterge; Mail stacks rozeti "Checking…"
    ve "Checking components…"; Needs attention "No certificate or firewall
    setting needs action. The installed components are being checked…". Bunlar
    bu sürümün denetleme durumlarıdır ve kurulu bir sunucuda ilk kez görüldü.
    Denetimden sonraki sonuç yakalanmadı.

(f) **Frankfurt'un kurulum son adımı, güncellemeden önce (alpha.84).** Hâlâ
    "Waiting for you" yazıyordu; 72.62.38.15'in PTR'si server1.celikhost.com
    olarak okunuyordu, oysa sürümü hazırlayan kişinin bakış noktasından her
    genel çözümleyici ve sağlayıcının iki ad sunucusu
    mail.frankfurt.celikhost.com yanıtını veriyordu (06:44Z'de 44 sorgunun
    44'ü). Güncellemeden sonraki durum henüz bildirilmedi.

(g) **Bildirilmeyenler:** güncelleme sırasında tam ekran lisans sayfası;
    Agent'ın sürümü; `postconf -n >/dev/null` çıktısı. Her biri
    "kaydedilmedi"dir; "çalıştı" da değildir, "başarısız" da.

(h) **"Recent activity" hâlâ ham denetim kimliklerini gösteriyor** (iki Panoda
    da: `server.setup.child:nginx`, `server_setup_mail_enrollment_requested`):
    set16'nın O3'ü, kurulu sunucularda doğrulandı. Açık, bu sürümle değişmedi.

Bu girdinin söylemedikleri: güncelleme ekranının okuyamadığı durum hakkında
yanlış olduğunu söylemez (metin dürüsttür ve güncelleme tamamlandı); lisans
sayfasının, Agent'ın sürümünün ya da `postconf -n >/dev/null` çıktısının ne
gösterdiğini söylemez; ve Frankfurt'un kurulum son adımının güncellemeden sonra
nasıl okunduğunu söylemez. Sürümün değiştirdiği iki ekranın ("Finishing setup"
ve güncelleme kartının meşgul durumu) ilk gerçek sistem ölçümü hâlâ yapılmadı;
sahibin (b) gözlemi bu sürümün değiştirdiği meşgul durumunun değil, yeniden
başlatma sırasında güncelleme ekranının bilinmeyen durumunun gözlemidir.

### Güncellemenin kendi yeniden başlaması sakin ilerleme olarak, iki bildirim yerine bir bildirim (2026-10-15)

**Sahibin gözlemi.** İkinci kurulu sunucunun v0.1.0-alpha.84'ten
v0.1.0-alpha.85'e gerçek güncellemesinde (2026-10-15), panel güncellemenin kendi
planının söylediği gibi yeniden başlarken güncelleme sayfası uyarı işaretli
"v0.1.0-alpha.85 güncellemesinin durumu şu an okunamadı; bu yüzden bitip
bitmediği bilinmiyor…" gösterdi ve aynı anda köşe bildirimi aynı şeyi "T+02:59"
ile söyledi. Güncelleme sonra olağan biçimde tamamlandı. Sahibin sözleri
özetle: hiçbir sorun yokken bu bir sorun gibi görünüyor; işlem söylediğini
yaparken daha az ürkütücü bir ileti doğrudur, sorun metni yalnız gerçek bir
soruna aittir. Bu D-033'tür (beklenen bekleme ilerleme olarak gösterilir;
"bilinmiyor" metni bir sınırdan sonra ya da doğrulanmış hatada gelir) ve D-024
(doğrulanmış hata, eksik önkoşul ve bilinmeyen sonuç ayrı kalır). Şema, kayıt
defteri ya da sürüm geçişi yok; Go değişmedi.

**Koddaki neden.** Bağlantıyı yitiren her durum okuması izlenen güncellemenin
aşamasını hemen bilinmiyor yapıyordu (`SystemUpdateOperation.tsx` içinde kayıt
olmadan çağrılan `systemUpdateOperationPhase(outcome.operation)`; işlev
`lib/systemUpdateTracking.ts` içindedir); güncellemenin planladığı yeniden
başlama hesaba katılmıyordu. Panel'in durum yanıtı yalnız kuyrukta, çalışıyor
(yeni Panel yanıt verince "verifying"), başarılı ve başarısız bilir; Panel'i ve
Agent'ı yeniden başlatan güncelleyici kayıt çalışıyorken çalışır. İki dakikalık
gezinti kilidinden (`SYSTEM_UPDATE_BLOCKING_DEADLINE_MS`) sonra köşe bildirimi
her sayfada çizilir; bu yüzden güncelleme sayfasında kart ve köşe bildirimi
aynı şeyi söyledi.

**Ne değişti.**

- Sunucu bu isteğin etkin olduğunu son söyledikten sonra (başlatma kabul
  edildi ya da bir okuma kuyrukta veya çalışıyor dedi) bağlantıyı yitiren (ya da
  5xx alan) bir okuma "yeniden başlıyor" aşamasıdır: dönen simge, "Panel,
  güncellemenin bir parçası olarak yeniden başlıyor. Bu sayfa kendiliğinden
  yeniden bağlanır; hiçbir şeye basmanız gerekmiyor.", T+ sayacı ve değişmeyen
  güncelleme kilidi. Bu sürerken sayfa en geç 3 saniyede bir okur; böylece
  hemen yeniden bağlanır.
- Uyarı işareti ve "bilinmiyor" metni yalnız pencere aşılınca görünür:
  güncellemenin başlangıcından 6 dakika, ilk kopan okumadan en az 2 dakika.
  Bilinmiyor satırının altında bildirim, panelin bir güncellemenin normalde
  gerektirdiğinden uzun süredir yanıt vermediğini, bunun başarısızlık anlamına
  gelmediğini, sunucunun kaydı tuttuğunu ve bildirimin okumayı sürdürdüğünü,
  sahibin neyi denetleyeceğini (`sudo systemctl status celikpanel-panel`)
  söyler. Doğrulanmış bir hata sonlanmış bir sonuçtur ve kendi metnini korur.
  "İkinci bir güncelleme başlatmayın" kalır.
- Tek bildirim: güncelleme kartı ekrandayken T+ sayacını ve kimliği taşır ve
  izlenen güncelleme için köşe bildirimi çizilmez; başka sayfalarda tek bildirim
  köşe bildirimidir. Bilinen bir sonuç köşe bildirimini korur. Kartın
  bilinmiyor satırı artık "Bu sayfa onu kendiliğinden yeniden okur" der.

**Sınır ve kaynağı.** set16
(`deploy/e2e/release-recovery/evidence/set16-20261014/*/upd84-good-a/driver/steps/12-owner-start`
ve `13-track`): alpha.84 → alpha.85 iyi güncelleme Debian 13'te 51 sn
(başlangıç 22:55:07Z, `update_verified` 22:55:58Z), Ubuntu 24.04'te 48 sn sürdü;
Panel API'si en çok 32 sn ve 25 sn yanıtsız kaldı; laboratuvar arşivi yerel bir
kaynaktan verdi. Sahibin gerçek güncellemesi T+02:59'da hâlâ yanıt vermiyordu.
Pencere bunların en uzununun yaklaşık iki katıdır (2 × 3 dk); ilk kopan
okumadan itibaren 2 dakika, yavaş bir güncellemede geç başlayan bir yeniden
başlama için, ölçülen en uzun kesintinin yaklaşık dört katıdır.

**Kanıt.** Web: `tests/update-restart-notice-mounted.test.mjs` (13 test: okuma
sınıflandırması ve pencere, iki dilde metin, yeniden başlamada ve pencere
sonrasında bağlanan kart, tek bildirim kuralı ve sağlayıcının bağlantıları için
kaynak denetimi); her biri önceki kart, sağlayıcı ya da kitaplığa karşı
başarısız olur; o commit'te `npm test` 1404/1404; `npx tsc --noEmit` temiz.
Sağlayıcının kendisi bir testte bağlanmadı (IndexedDB, Web Locks ve kimlik
sinyali gerektirir); gerçek Chrome'da laboratuvar sahte sunucusuna karşı
çalıştırıldı (browser-inspect grup 13, `u86restart`): 1280×800 ve 390×844,
İngilizce ve Türkçe, açık ve koyu, 24 durum. Yeniden başlamada: dönen simge,
uyarı işareti yok, güncelleme sayfasında köşe bildirimi yok, Alan adları
sayfasında köşe bildirimi sakin; pencere sonrasında (sayfanın `Date.now` değeri
test tarafında 7 dakika ileri alındı): uyarı işareti ve bilinmiyor metni; yatay
taşma yok.

**Ölçülmeyen.** Bu koda hiçbir yerel çalıştırma ve hiçbir kurulu sunucu
ulaşmadı; pencere iki laboratuvar güncellemesine ve bir sahip gözlemine dayanır.
Yeniden başlaması başlangıcından itibaren 6 dakikayı aşan gerçek bir güncelleme,
hâlâ olağanken bilinmiyor metnini gösterir.

**Bu adayda ayrıca (2026-10-15).** Alpha.85 notlarının açık kalemlerinden on beş
ve adayın kendi yerel kayıtlarından iki (16. ve 17. kalem) küçük düzeltme; her birinin testleri önceki kaynağa karşı başarısız olur. Şema,
defter ya da sürüm geçişi yok; hiçbir şey yerel çalıştırmada ya da kurulu bir
sunucuda ölçülmedi; hiçbir P0 işi kapanmaz ya da ilerlemez.

1. **Sayfanın dil özniteliği** (set16 O1). i18n sağlayıcısı
   `document.documentElement.lang` değerini sayfanın çizildiği dile ayarlar:
   açılış ekranında hedef dil, dil değişince ancak yeni katalog geldiğinde
   (`d2c0add01`; `tests/document-language.test.mjs`).
2. **Bileşen adları arayüz dilinde** (set16 O2). Her katalog kimliğinin
   (`internal/core` ManagedServices) İngilizce ve Türkçe görünen adı vardır
   (`services.component.name.<id>`; ürün adları aynı kalır, "Firewall engine"
   "Güvenlik duvarı motoru" olur, certbot ve cron adları çevrilir); kimlikler
   değişmez, sayfanın bilmediği kimlik sunucunun adını korur. Bileşenler
   sayfasında, iletişim kutularında, bileşen sayfasında, kurulumun bileşen
   adımında ve Panel'in duran hizmet satırında kullanılır; cron ve güvenlik
   duvarı motoru yönlendirmesi satırı sayfanın gösterdiği adla anar
   (`151969774`; `tests/component-names.test.mjs` kimlikleri Go kataloğundan
   okur).
3. **Son etkinlik cümle olarak** (set16 O3; iki kurulu sunucuda da görüldü,
   yukarıdaki (h)). `cmd/panel/audit_actions.go` Panel'in yazdığı 179 eylem
   adını listeler; bir Go testi adları her `INSERT INTO audit_logs` kaynağından
   türetir (go/ast; parametreleri çağrı yeri başına, kapanışları, yerel
   değişkenleri, birleştirmeyi, `fmt.Sprintf`'i ve hizmet işlemi yazıcısını
   izler) ve eksik ya da bayat adda başarısız olur; ulaşılamayan bir biçim
   gerekçesiyle muaf tutulur. `web/src/lib/auditAction.ts` her adı İngilizce ve
   Türkçe, hedefi `{target}` olarak söyler; bilinmeyen eylem kimlik olarak
   değil, sözcükleriyle gösterilir (`8a5f299fa`; `tests/audit-actions.test.mjs`
   Go listesini okur).
4. **Hiçbir sunucu cümlesi yeniden tarama istemez** (D-032; alpha.85
   "Şablonlu metin"). Doğrulanamayan kayıtlı bileşen kaydının reti
   (`SERVICE_STATE_UNVERIFIED`, zaten türlü) CelikPanel'in bileşenleri
   kendiliğinden yeniden denetlediğini söyler; Panel ve Bileşenler sayfası bu
   koda artık koşullu kontrolleriyle yanıt verir (okuma; bir kez; bildirim yok;
   başarısız kontrol "denetlenemedi" durumunu korur). Mağaza'nın üç
   `component_state_*` cümlesi (`blocker_reason` ile türlü, sunucu
   yerelleştirir) kontrolün bir yönetici Panel, Bileşenler sayfası ya da bir
   bileşenin sayfası açıkken çalıştığını ve sonra Mağaza'nın yeniden açılmasını söyler
   (`cd2275e47`; üçüncü sayfa `21f07e7a8` ile eklendi).
5. **`component_not_installable` içinde platform** (alpha.85 "Şablonlu
   metin"). `blocked_vars.platform` doğrulanmış paket ekosistemini adlandırır
   ("Debian/Ubuntu (apt)", "Arch Linux (pacman)", "Fedora/RHEL (dnf)");
   doğrulanmamış platform ya da eski Panel kısa cümleyi korur (`80d763949`).
6. **Ters DNS cümlesinin arkasındaki çözümleyici** (alpha.85 "Yanıt veren
   çözümleyici adlandırılmaz"; yukarıdaki (f)). Agent'ın posta sağlık
   yanıtında iki ek alan vardır: `reverse_dns_resolver` ve
   `reverse_dns_resolvers_disagree`; Panel bunları `resolver` ve
   `resolvers=disagree` olarak geçirir; kurulumun son kontrolü çözümleyiciyi
   adlandırır ve uyuşmadıklarında bunu söyler (dört yeni İngilizce/Türkçe
   cümle). Eski Agent ikisini de göndermez ve önceki cümle kalır; alan bir
   sunucuya ancak Agent güncellemesiyle ulaşır (`e2c630faa`).
7. **Yeniden gösterilen sekme hemen okur** (D-033 kural 6). Güncelleme
   kartının sessiz hazırlık okuması ve yayılan alan adının yeniden kontrolü,
   sekme gösterildiğinde `lib/visibleReads.ts` gibi hemen bir kez okur; süren
   okuma o okumadır; yalnız GET (`1abe1717d`).

`1abe1717d` için sayılar: `npm test` 1435/1435; `npx tsc --noEmit` temiz;
`go test ./cmd/panel/... ./internal/transport/...` 1585 test ve 1688 alt
test geçti, 6 atlandı, 0 başarısız; `go test ./cmd/agent/...` 1799 test ve 2829
alt test geçti, 29 atlandı, 0 başarısız (WSL konuğu `CelikPanel-S2-Debian`;
Agent, 2026-10-14 denetim kaydındaki temiz bağlama ad alanında).
8. **Bileşen açıklamaları arayüz dilinde.** Her katalog kimliğinin İngilizce ve
   Türkçe tek satırlık açıklaması vardır (`services.component.description.<id>`;
   "Intrusion Prevention" yerine "Saldırı önleme"); Bileşenler satırlarında,
   kurma ve kaldırma pencerelerinde ve aramada `componentName`in yanında
   `componentDescription` söyler; bilinmeyen bileşen sunucunun metnini korur
   (`ef7690fc0`; `tests/component-names.test.mjs` açıklamaları Go
   kataloğundan okur).
9. **Son etkinlikte sistem aktörü.** Ayrılmış aktör `system` (Panel, oturum
   açmış kullanıcısı olmayan eylem için yazar) Panoda ve denetim günlüğünde
   "Sistem" / "System" olarak söylenir; başka her ad olduğu gibi gösterilir.
   `ValidateUsername` bu adı ayırmaz; bu yüzden tam olarak `system` adlı bir
   kullanıcı da çevrilirdi; sunucu ayrı bir işaret göndermez (`4372fc86e`).
10. **Düğme göstermeyen `err.SERVICE_STATE_REFRESH_FAILED`** (D-032). Sayfanın
    ne sonucu ne durumu varsaydığını ve CelikPanel'in, Panel ya da Bileşenler
    sayfası açıkken bileşenleri kendiliğinden yeniden denetlediğini söyler;
    `SERVICE_STATE_UNVERIFIED` gibi (`d2b58e7e9`). Sayfanın kendi
    `services.stateUnverifiedHint` uyarısı hâlâ "Yeniden tara'yı çalıştırın"
    der; burada değiştirilmedi (12. kalem değiştirir).
11. **Posta profili gereksiniminde rol** (`component_requires`). `required`,
    bileşen adlarının yanında rol belirteci taşıyabilir (`web-server`,
    `smtp-server`, `imap-server`, `spam-filter`, `dns-server`, `kv-store`:
    katalogdaki `ConflictGroup` değerleri). Sayfa her rolü görünen adıyla
    söyler (`services.mailProfiles.role.<token>`, EN/TR); tanımadığı rol
    belirteç olarak değil sözcük olarak söylenir (`0a81043cf`; test rolleri Go
    kataloğundan okur).

12. **Düğme göstermeyen `services.stateUnverifiedHint`** (D-032). Sonucu
    bilinmeyen işlemin şeridi artık "Yeniden tara'yı çalıştırın" demez. İşlemin
    tamamlanmış olabileceğini, bileşen değişikliklerinin şimdilik kilitli
    kaldığını, CelikPanel'in bu sayfa her açıldığında son denetim birkaç
    dakikadan eskiyse bileşenleri kendiliğinden yeniden denetlediğini ve
    kilidin bu denetim yeni durumu gösterince kalktığını söyler. Yükleme akışı
    tam bunu yapar (koşullu tarama, `AUTO_SCAN_MAX_AGE_SECONDS`); zamanlayıcı
    yoktur, cümle de zamanlayıcı vaat etmez. EN/TR; test sözcükleri ve
    dayandığı sabiti sabitler.
13. **`system` kullanıcı adı olarak ayrıldı.** `auth.ValidateUsername`,
    `system` adını her harf biçiminde reddeder (`ErrReservedUsername`); böylece
    Panonun "Sistem" dediği denetim aktörünü kimse alamaz. Her oluşturma yolu
    ondan geçer (hesap oluşturma, ekip üyesi oluşturma ve yeniden adlandırma,
    yönetici CLI'si ve istemi). İki HTTP yolu `400 USERNAME_RESERVED` döner
    (kodlu; EN/TR cümle `err.USERNAME_RESERVED`); CLI her zamanki geçersiz ad
    iletisini yazar. Hiçbir geçiş ya da tohum `system` adlı kullanıcı
    oluşturmaz; var olan satıra dokunulmaz, bu adı zaten taşıyan ekip üyesi ad
    değişmediği sürece düzenlenebilir. Yapılmadı: denetim günlüğü aktör türü
    saklamaz; bu yüzden önceden var olan bir `system` satırı yine "Sistem"
    çizilirdi (bu Panelden doğamaz).
14. **Bileşenin kendi sayfası, doğrulanamayan kayıtta kendisi kontrol eder**
    (D-032, D-033). `/components/<id>` sayfasında `503 SERVICE_STATE_UNVERIFIED`
    yanıtı, Pano ya da Bileşenler sayfası kontrolünü çalıştırana dek Tekrar
    dene'nin başarısız kaldığı genel "Bu bileşenin kaydı okunamadı" idi. Sayfa
    artık bu kodu onlar gibi yanıtlar: tek koşullu
    `POST /api/v1/managed-services/scan?max_age_seconds=300` (bir okuma);
    sayfadaki her şey (yeniden yüklenen sayfanın arama adımı, bölümler, başlık)
    onu paylaşır, bildirim çıkmaz, ardından kayıt yeniden okunur. Sürerken sayfa
    bunu sakin bir satırla söyler ("CelikPanel bileşenleri şimdi kontrol
    ediyor ... sizin bir şey yapmanız gerekmiyor"); Tekrar dene yoktur.
    Başarısız kontrol mevcut "kontrol edilemedi" durumunu korur ve kendiliğinden
    yeniden sorulmaz. Süren bir değişiklik yüzünden tutulan kontrol (409
    `server_setup_busy` / `service_operation_busy`) bunu söyler ve Pano gibi
    kendiliğinden sürer: tutulan durum ekrandayken sayfa
    `GET /api/v1/host-mutation-readiness` okur (yalnız okuma; 5 saniyede bir,
    yalnız sekme görünürken, tek tek; sayfada kaç okuyan olursa olsun tek
    yoklama) ve bu okuma meşgulden hazıra geçince kaydı bir kez daha ister (tek
    izleme kontrolü, döngü yok). Yoklamanın hiç meşgul görmediği bir değişiklik
    ya da sürekli meşgul kalan sunucu tutulan durumu yerinde bırakır; Tekrar dene
    durur ve hemen sorar. Başarılı kontrolden sonra yine dönen ret ikinci kez
    kontrol edilmez. Başka her ret değişmez (olumsuz kontrol).
    `component.checkHeld` artık Tekrar dene'ye basmayı söylemez: "Değişiklik
    bitince sayfa kendiliğinden yeniden denetler; Tekrar dene hemen sorar."
    `err.SERVICE_STATE_UNVERIFIED` ve `err.SERVICE_STATE_REFRESH_FAILED` üçüncü
    yeri de söyler: "Panel, Bileşenler sayfası ya da bir bileşenin sayfası
    açıkken" (`cmd/panel/managed_service_handlers.go` içindeki Go ret metni
    `a6bdf410b`'den beri aynısını söyler; web metni koddan söyler).
    `lib/managedServices.ts` (`useStoredRecordCheck`, `runStoredRecordCheck`),
    `ServiceRecordLookup`, `ComponentPanels`, `ServiceShell`; EN/TR
    `component.checkingStored`, `component.checkHeld`. Testler:
    `tests/remote-state-mounted.test.mjs` içinde on altı bağlanmış durum (iki
    sayfa, sayfa başına sekiz: kontrol, kontrol ediliyor, başarısız, tutulan,
    tutulanın kendiliğinden sürmesi, hiç ya da hep meşgulken izlenmemesi,
    yalnız sekme görünürken okuma, döngü yok) ve olumsuz kontrol; izleme ya da
    görünürlük kuralı kaldırılınca süren durumlar başarısız olur.
15. **Mağazanın durum süzgeci**, bileşen durumu bilinmeyen ürünleri kendi
    girdisi altında listeler: "Durum henüz bilinmiyor" / "State not known yet";
    artık "Bu sunucuda desteklenmiyor" altında değildir (rozetleri bunu zaten
    söylemiyordu, `1f564fdb0`); varsayılan görünüm onları yine gösterir.
    `tests/store-state-not-known-mounted.test.mjs` süzgeci iki dilde bağlar ve
    önceki gruplamaya karşı başarısız olur.

8-15. kalemlerden sonraki sayılar: `npm test` 1463/1463; `npx tsc --noEmit`
temiz; `npm run build` paket bütçesiyle geçer; aşağıdaki Go sayıları 8-13.
kalemlerdendir ve yeniden koşulmadı (14 ve 15. kalemler yalnız web); `go test -v ./cmd/panel/... ./internal/transport/... ./internal/auth/...`:
1602 üst düzey test ve 1655 birinci düzey alt test geçti, 6 atlandı, 0
başarısız (WSL konuğu `CelikPanel-S2-Debian`). Agent yeniden koşulmadı.

16. **Güncellemenin kendi yeniden başlamasında lisans kapısı** (set17 D1;
    `deploy/e2e/release-recovery/evidence/set17-20261015/README.md` içinde
    "Defect D1", ekran görüntüsü
    `debian13/upd86-good-a/browser/page/state-05-viewport.png`; o kayıt
    yazıldığı gibi kalır). Aday a koşusunda kapı, güncellemenin sakin yeniden
    başlamasının üstüne T+55,9 s'de "The Panel is not answering; an update may
    be restarting it" ve "The latest result could not be read..." penceresini
    çizdi; yeniden bağlanınca güncellemenin gezinme kilidi geri gelmedi.
    Neden: kesinti son iyi erişim okumasının geçerlilik süresini
    (`valid_for_seconds`; kapı, onu gösteren kayıtların üç koşusunda son iyi
    erişim okumasından 41,8 ile 60,3 sn sonra göründü) aşınca kapının kararı
    bilinmeze düşüyordu (`LicenseOnboarding.tsx`, son an zamanlayıcısı ve
    başarısız okuma dalı); kapı tutma katmanını çiziyor ve gözlem kurtarmasını
    bildiriyordu; App bunu `publishSystemUpdateAuthentication(false)` yapar,
    sağlayıcı izlemeyi duraklatır, kilit artık istenmez ve gezinme kirası
    devreye girmiş ama artık istenmeyen kilidi kalıcı olarak bırakır
    (`useSystemUpdateNavigationLease.ts`, tasarım gereği). Kira değişmedi;
    duraklamaya artık kapı yol açmıyor. Sağlayıcı, sunucu güncellemenin etkin
    olduğunu söyledikten sonra izlenen güncellemeyi ilk kayıp okumasıyla
    yayımlar (`lib/systemUpdateRestartSignal.ts`). Bu güncelleme Paneli
    yeniden başlatırken yanıt alamayan (ya da "henüz başlıyor" alan) okuma,
    kapının son olumlu kararını güncellemenin kendi yeniden başlama penceresi
    bitene kadar korur (sakin bildirimin sınırı: başlangıçtan 6 dakika,
    izlemenin ya da kapının ilk kayıp okumasından en az 2 dakika); kararın
    kendi sonu artı 6 dakikayı hiç aşmaz. Kapı o sırada bir şey çizmez (tutma
    yok, bağlantı şeridi yok), sekme görünürken erişimi 5 saniyede bir okur,
    güncelleme izlemesi Panele yeniden ulaşınca bir kez hemen okur. Panelin
    her yanıtı eskisi gibi uygulanır (bilinen olumsuz karar sayfayı yine
    değiştirir); pencereden sonra mevcut pencere görünür. Yalnız tarayıcının
    saati: sorulan an artı `valid_for_seconds` ve güncellemenin kendi anları
    (D-032). Yeni metin yok. Testler: `tests/license-onboarding-runtime.test.mjs`
    içinde denetimli saatle beş bağlanmış test (laboratuvar değerleri: 45 s
    geçerlilik, pencere içinde 70 s kesinti, yeniden bağlanma; pencerenin iki
    sınırı; yeniden başlama sırasında Panel yanıtı; izlenen güncelleme yok;
    kapı, App ile sağlayıcının bağladığı gibi gerçek gezinme kirasına bağlı:
    kesinti boyunca ve yeniden bağlanınca tutulur, kendi 2 dakikalık sınırıyla
    biter); dördü önceki kapıya karşı başarısız olur, güncellemesiz denetim
    ikisinde de geçer; `tests/update-restart-notice-mounted.test.mjs` içinde
    üç durum daha (pencere işlevi, sinyal, sağlayıcının bağlantısı). Tarayıcı
    incelemesi 15. grup (`d1restart`: erişim 45 s geçerliyken Panel 90 s
    kapalı, sonra yeni sürümle geri), EN/TR, açık/koyu, 1280 ve 390:
    kesintinin 60. ve 88. saniyesinde yalnız güncellemenin kilitli sakin
    penceresi; kapı penceresi, tutulan sayfa, uyarı işareti, yatay taşma yok;
    yeniden bağlanınca kilit sürerken "Update installed, being verified";
    ardından yeni sürüm. Yerel çalıştırmada ya da kurulu sunucuda hiçbir şey
    ölçülmedi.

    **Yeni Panel başlarken oturum kapısı** (aynı kusur sınıfı; yukarıda açık
    diye kaydedilmişti, bu adayda düzeltildi; set17 ve set17b'de görülmedi;
    set17'nin diğer pencere örneklemesi kısmiydi, bkz. README'si). Yeni Panel
    başlarken yönetim istekleri,
    güncelleme izlemesinin kendi durum okuması da dahil, `503 PANEL_STARTING`
    yanıtı alır. Neden: `App.tsx` içindeki istek yakalayıcı (AuthGate) herhangi
    bir isteğe gelen ilk böyle yanıtta oturumu kullanılamaz sayıyordu
    (`markUnavailable()`); ardından `AccessHold` sayfaları "Panel başlatılıyor"
    ile tutuyor, App `publishSystemUpdateAuthentication(false)` yayımlıyor,
    sağlayıcı izlemeyi duraklatıyor ve gezinme kirası devreye girmiş kilidi
    kalıcı olarak bırakıyordu (`useSystemUpdateNavigationLease.ts`, değişmedi).
    Artık izlenen güncelleme Paneli yeniden başlatırken böyle bir yanıt oturumu
    işaretlemez (`lib/useUpdateRestartStarting.ts`). Sınır, güncellemenin kendi
    yeniden başlama penceresidir (başlangıçtan 6 dakika; izlemenin ilk kayıp
    okumasından ya da bu sayfanın ilk `PANEL_STARTING` yanıtından en az 2
    dakika; o ilk yanıt hiç ileri alınmaz, tekrarlanan yanıtlar sınırı
    uzatamaz: `systemUpdateSessionGraceEnd`). Pencere içinde bir şey çizilmez,
    izleme sürer, kilit yalnız kendi 2 dakikalık sınırıyla biter; Panelin hazır
    olma durumu (`/api/v1/panel/availability`) sekme görünürken 5 saniyede bir,
    sekme yeniden görünür olunca ve izleme Panele yeniden ulaşınca hemen
    okunur; hazır yanıtı beklemeyi bitirir, 401 oturumu yine sonlandırır.
    Pencere hazır yanıtı olmadan biterse oturum eskisi gibi işaretlenir
    (okuması, tutma katmanı ve açıklaması). Bağlantı hatalarını yakalayıcı hiç
    ele almaz; bu tutmaya giden bir yol değildi. Yalnız okuma; hiçbir şey
    yinelenmez ya da başlatılmaz. Yalnız tarayıcının saati (D-032). Yeni metin
    yok. Testler: `tests/access-hold-runtime.test.mjs` içinde gerçek oturum,
    tutma katmanı, kira ve sinyalle, denetimli saatli üç bağlanmış test
    (erişim okumasında, güncelleme durum okumasında ve bir sayfa okumasında
    `PANEL_STARTING`: tutma yok, duraklama yok, kilit korunur ve sonra kendi
    sınırıyla bırakılır, hazır olma 5 saniyede bir okunur ve hazır yanıtından
    sonra okunmaz; tekrarlanan yanıtlarla pencerenin sınırı, ardından eskisi
    gibi tutma; izlenen güncelleme olmadan denetim: tutma, duraklama, kilit
    bırakılır); ilk ikisi önceki `App.tsx`'e karşı başarısız olur, denetim
    ikisinde de geçer; `tests/update-restart-notice-mounted.test.mjs` içinde
    sınır için bir test. Tarayıcı incelemesi 15. grup (`d1starting`: Panel 25 s
    kapalı, sonra 20 s `PANEL_STARTING`, sonra yeni sürümle geri), EN/TR,
    açık/koyu, 1280 ve 390: başlamanın 10. ve 18. saniyesinde yalnız
    güncellemenin kilitli sakin yeniden başlama penceresi (iki aralıkta 4 ve 2
    istek `PANEL_STARTING` ile reddedildi); oturum tutması, "Panel
    başlatılıyor", kapı penceresi, bağlantı şeridi, uyarı işareti, yatay taşma
    yok; ardından kilit sürerken "Update installed, being verified"; ardından
    yeni sürüm. Hâlâ açık: 2 dakikalık kilit bitip pencere bitmediğinde,
    sahibin açtığı sayfalar pencere bitene kadar henüz başlayan Panelin kendi
    retlerini gösterebilir (güncellemenin bildirimi kalır);
    `AUTH_STATUS_UNAVAILABLE` yanıtı oturumu yine hemen işaretler. Yerel
    çalıştırmada ya da kurulu sunucuda ölçülmedi.

17. **Güncellemenin kendi yeniden başlamasında gezinme kilidi.**

    *24 Aralık 2026'da değişti; bugün geçerli olan budur.* Gerçek bir güncellemede
    sahip, panel hâlâ yeniden başlarken kilit penceresinin T+2:36'da gitmiş
    olduğunu gördü. Aşağıdaki kural kilidi yalnız ilk iki dakika içinde görülen
    kayıp bir okumada uzatıyor, yanıtlanan ilk okumada bitiriyordu. Bu yüzden
    kilit; yeniden başlaması iki dakikadan sonra başlayan, ilk kayıp okuması bundan
    geç gelen (okumalar en çok 15 saniye, gizli sekmede bir dakika ya da daha çok
    arayladır) ya da paneli iki yeniden başlama arasında bir kez yanıt veren
    güncellemenin ortasında gidiyordu. Artık kilit, güncellemenin sürdüğü bilindiği
    sürece kalır: sunucunun bunu ilk söylemesinden (başlatma kabul edildi ya da
    okuma sırada ya da çalışıyor dedi) sonucuna kadar, başarıda ardından gelen
    yeniden yüklemeye kadar ve en çok başlangıçtan altı dakika. Aradaki kayıp ya da
    okunamayan bir okuma kilidi bitirmez. Sunucunun hiç yanıt vermediği
    güncellemede iki dakika geçerlidir; "bulunamadı" yanıtı, iki dakikadan sonra
    okunan hata ve giriş ekranı kilidi bırakır. Ortasında yeniden yüklenen sayfa,
    bu tarayıcı güncellemenin sürdüğünü okumuşsa kilitli başlar. Bırakılan kilit
    geri gelmez. Kilit satırı: "İki dakika sonra kendiliğinden açılır;
    güncellemenin sürdüğü biliniyorsa güncelleme bitince, en geç başlangıçtan altı
    dakika sonra açılır." Testler: `tests/update-window-stays-mounted.test.mjs`
    (gerçek sağlayıcı: gizli sekme, iki dakikadan sonra yeniden başlama, hiç yanıt
    yok, ortada yeniden yükleme) ve
    `tests/system-update-navigation-lease-mounted.test.mjs`. Kurulu sunucuda
    ölçülmedi.

    15 Ekim 2026 tarihli kayıt, o günkü hâliyle (set17b F1;
    `deploy/e2e/release-recovery/evidence/set17b-20261015/README.md` içinde
    "F1", ekran görüntüsü
    `debian13/upd86-good-a/browser/page/state-06-viewport.png`; o kayıt
    yazıldığı gibi kalır). İki aday koşusunda güncellemenin gezinme kilidi (tam
    sayfa penceresi) iki dakikalık kirasıyla (`SYSTEM_UPDATE_BLOCKING_DEADLINE_MS`)
    T+120,3 s ve T+120,5 s'de bitti; Panel 82 s ve 73 s daha kapalıydı
    (yeniden bağlantı T+202,8 s ve T+193,6 s). Sürümü hazırlayanın kararı
    (2026-10-15), D-033 ve sahibin 2026-10-13 tarihli kalıcı talimatı altında;
    sahibin kararı değil (set17b kaydı soruyu sürümü hazırlayana bırakır):
    güncellemenin yeniden başlama sinyali etkinken kilit yeniden başlamayı
    kapsar. Artık güncelleme izlemesi, iki dakikalık kira bitmeden izlenen
    güncellemenin okumasını kaybettiyse (ve sunucu güncellemenin etkin
    olduğunu söylemişse), hâlâ tutulan kilit, izleme Panele yeniden ulaşıp
    güncellemenin kaydını okuyana ya da güncellemenin yeniden başlama penceresi
    (başlangıçtan 6 dakika, ilk kayıp okumadan en az 2 dakika) bitene kadar
    sürer; hangisi önce gelirse (`lib/systemUpdateWatchdog.ts` içinde
    `systemUpdateNavigationDeadline`, `lib/systemUpdateRestartSignal.ts` içinde
    `systemUpdateNavigationRestart`; sağlayıcı yayımladığı yeniden başlama
    sinyalini kendi tam isteği için `useSystemUpdateNavigationLease` kancasına
    verir). Sınırlar: başlangıçtan 6 dakikayı hiç aşmaz; iki dakikalık kiranın
    bittiği anda ya da sonra kaybedilen okuma hiçbir şeyi uzatmaz; bırakılan
    kilit hiç yeniden açılmaz; artık istenmeyen kilit yine kalıcı olarak
    bırakılır; son an güncelleme başına bir kez sabitlenen tekdüze bir
    dayanakla ölçülür, duvar saatinin geri alınması kilidi uzatamaz. Yeniden
    başlama yoksa iki dakikalık kira değişmez. Buradaki yeniden bağlantı,
    güncellemenin kaydının yanıtlanan ilk okumasıdır (doğrulanıyor, çalışıyor,
    bir sonuç ya da bulunamadı); kilit sonucun kendisini beklemez. Tek metin
    değişti, iki dakika vaat eden kilit satırı (`panelUpdate.interactionLocked`):
    "Bu güncelleme denetlenirken gezinme geçici olarak kilitlidir. İki dakika
    sonra kendiliğinden açılır; panel o sırada hâlâ yeniden başlıyorsa yeniden
    yanıt verdiğinde, en geç başlangıçtan altı dakika sonra açılır. İşlem arka
    planda izlenmeye devam eder." / "Navigation is temporarily locked while this
    update is checked. It unlocks by itself after two minutes; if the panel is
    still restarting then, once it answers again, at the latest six minutes
    after the start. Tracking continues." Testler:
    `tests/system-update-navigation-lease-mounted.test.mjs` içinde sağlayıcının
    bağladığı gibi bağlanmış (gerçek yeniden başlama sinyali, seçicisi ve kira)
    denetimli saatli yedi test: T+25 s'de başlayan kesintide kilit T+121 s ve
    T+193 s'de tutulur, yeniden bağlantıda kalıcı olarak bırakılır ve ikinci
    bir kesinti onu açmaz; yeniden bağlantı olmadan T+360 s'de ve kısılmış
    sekmede uyanınca bırakılır; yeniden başlama yoksa iki dakikalık kira
    değişmez (sinyal yok, okumalar yanıtlanıyor, başka istek, başka başlangıç,
    kiradan sonra başlayan yeniden başlama, geciken zamanlayıcıdan sonra kayıp
    okuma); pencere içinde artık istenmeyince kalıcı olarak bırakılır; yeniden
    bağlantıda duvar saati 150 s geri alınır; denetim (yeniden başlama
    verilmez, yani önceki kira) kesintinin ortasında T+120 s'de biter; son an
    işlevinin sınırları. Üçü önceki kiraya karşı başarısız olur; değişmeyen
    kira, denetim ve saat testi ikisinde de geçer.
    `tests/update-restart-notice-mounted.test.mjs` içinde sağlayıcının
    bağlantısı ve kilit satırı için bir test;
    `tests/panel-update-ui-contract.test.mjs` içinde satırın sınırları;
    `tests/license-onboarding-runtime.test.mjs` düzeneğindeki kira artık
    sağlayıcının bağladığı gibi bağlanır (sonuç değişmedi). Tarayıcı incelemesi
    15. grup (`d1restart`; güncellemenin kaydı artık 40 s eski, böylece
    yaklaşık T+45 s ile T+135 s arasındaki 90 saniyelik kesinti iki dakikalık
    kirayı aşar; kilidin durumu kaydedilir), EN/TR, açık/koyu, 1280 ve 390:
    kesintinin 60. (T+01:43) ve 88. saniyesinde (T+02:11) kilit satırıyla
    güncellemenin sakin yeniden başlama penceresi ve etkisizleştirilmiş
    uygulama; kapı penceresi, tutulan sayfa, uyarı işareti, bağlantı şeridi,
    yatay taşma yok; yeniden bağlantıdan sonra (T+02:16) pencere yok, uygulama
    etkisiz değil, kart "doğrulanıyor"; ardından yeni sürüm; sekizinde de.
    Yerel çalıştırmada ya da kurulu sunucuda ölçülmedi. Hâlâ açık: 16. kalemin,
    kilit bitip pencere bitmeden sahibin açtığı sayfalarla ilgili notu artık
    yalnız iki dakikalık kiradan sonra başlayan bir yeniden başlama ya da
    yeniden bağlantı ile güncellemenin sonucu arasındaki süre için geçerlidir.

17. kalemden sonraki sayılar: `npm test` 1483/1483; `npx tsc --noEmit` temiz;
`npm run build` paket bütçesiyle geçer. Yalnız web; Go yeniden koşulmadı.

### Alpha.86 yayımından sonra kurulu sunucular: sahibin henüz bildirmedikleri (2026-10-15)

*Sonra: sahibin 16 Ekim 2026 tarihli bildirimi bu dosyanın sonundaki "Alpha.88 ve alpha.89 yayımından sonra kurulu sunucular" girdisindedir; bu girdi geçmiş olarak kalır.*

Henüz gözlem yok ve değişiklik yok. v0.1.0-alpha.86 15 Ekim 2026'da yayımlandı
ve bu girdi yazıldığında hiçbir kurulu sunucu güncellenmemişti; bunu yalnız
sahip, panelin kendi güncelleme ekranından başlatır. Bu girdi için kurulu
hiçbir sunucuda bir şey ölçülmedi, hiçbir metin ya da ekran değiştirilmedi ve
kabul kanıtı değildir. D-024'e (mevcut neden, kimin işlem yapacağı, somut
sonraki eylem ve nasıl devam edileceği uzun listelerden önce gelir), D-033'e
(sahibi bekleten bir ekran beklediğini gösterir ya da bir şey yapması
gerekmediğini söyler) ve bilinen-durum kuralına karşı konur.

1. **Sahipten güncellemeden sonra bildirmesi istenenler; o zamana kadar başka
   hiçbir şey kaydedilmez.** Beş şey: (a) her sunucunun panel içindeki
   güncelleme sonucu ve güncelleme sayfasının yeniden başlama sırasında
   gösterdiği (sakin bildirim, kapı iletişim kutusunun olmaması, kilit); (b)
   güncelleme sırasında tam ekran lisans sayfasının görünüp görünmediği; (c)
   Agent'ın sürümü; (d) Frankfurt'un güncellemeden sonraki kurulum son adımı;
   (e) `postconf -n >/dev/null` çıktısı. Sahip bildirene kadar her biri
   "kaydedilmedi"dir; "çalıştı" da değildir, "başarısız" da.
2. **Bu sürümün yeniden başlama bildirimi, onu kuran güncellemede görülmez.**
   alpha.85'ten alpha.86'ya güncelleme alpha.85'in güncelleme ekranında çalışır;
   sahibin bildirdiği uyarıyı ve köşe bildirimini gösteren ekran odur. Sakin
   bildirim, tek bildirim ve yeniden başlama boyunca kilit, kurulu bir
   sunucuda ancak bundan sonraki güncellemede görülür (sürüm notları, "Bu
   sürümün sınırları"). Bu yüzden alpha.86'ya güncellemede sahibin gördüğü
   onlar hakkında bir şey söylemez ve söylüyormuş gibi kaydedilmemelidir.
3. **Gerçek sistemde ölçülen, bir laboratuvar ölçümüdür.** Sakin yeniden başlama,
   test lisanslı yapılarla geçici konuklarda iki gerçek sistem kaydında (set17
   ve set17b) ölçüldü; F1 kilit uzatması ve oturum kapısının `PANEL_STARTING`
   yolu gerçek sistemde ölçülmedi. Buradakilerin hiçbiri kurulu sunucu
   gözlemi değildir.

### Tam eş olarak ikinci sunucu, birinci bölüm: sahibin artık panelden yapabildikleri ve açık kalan üç karar (2026-10-16)

Sahip, kurulu ikinci sunucunun (Boston, DNS ikincili) web sitelerini ve postayı
birinci sunucunun (Frankfurt, DNS birincili) tam eşi olarak barındırmasını
istiyor. Main `e3c8f735a` üzerindeki kaynağın salt-okur incelemesi, panelin
sahibi oraya götüremediği sekiz yer buldu. Beşi sahip kararı gerektirmiyor ve
`feat/alpha87-second-server` dalında kaynakta düzeltildi; üçü sahibin kararını
bekliyor ve aşağıda açık bırakıldı. Yazılış: 2026-10-16. Buradaki hiçbir şey
kurulu bir sunucuda ölçülmedi; aşağıdaki beş kalem bu kayıt ilk yazıldığında
doğal bir kayıtta da ölçülmemişti (set18 ve set18b bunu sonradan laboratuvarda
yaptı; aşağıya bakın). Hiçbir kurulu panel güncellenmedi ya da ona
bağlanılmadı, hiçbir P0 işi kapanmadı ya da ilerlemedi.
D-021 (kurulu olanı hiç kaldırmayan, amaca göre kurulum), D-024 (şimdiki neden,
kimin işlem yapacağı, sonraki eylem ve işin nasıl süreceği; bilinmeyen sonuç
hata değildir), D-032 (panel okuyabildiği durumu kendisi okur) ve D-033 (ekran
ne yaptığını ve neyi beklediğini söyler) karşısında yazıldı. D-022 değişmedi:
aşağıdaki her adım, kurulum yolunun zaten kullandığı yerel hizmet
yapılandırmasını kullanır.

**Sahibin artık yapabildikleri**

1. **Tamamlanmış kurulumu genişletmek.** Önce: kurulum hazır olunca kurulum
   sayfası ve Ayarlar → Sunucu kurulumu yalnızca "Sunucunuz hazır" diyordu;
   posta eklemek Bileşenler sayfası demekti (madde 2). Şimdi hazır ekranı ve
   Ayarlar "Bu sunucunun kurulumunu genişletin" seçeneğini sunuyor ve önce ne
   yaptığını ve ne yapmadığını söylüyor: yalnızca ekleneni kurar ve yapılandırır;
   kurulu hiçbir şeyi kaldırmaz, durdurmaz ya da değiştirmez; siteler çalışmaya
   devam eder; incelemeden önce hiçbir şey başlamaz. Sihirbaz tamamlanmış
   değerlerle yeniden açılır; kurulu bileşenler korunur ("Mevcut kurulum
   korunur"); genişletmenin incelemesi neyin değiştiğini söyler (her ayarın
   önceki ve sonraki hâli, kurulacaklar ve katlanmış olarak korunanlar);
   çalıştırma, tek seferlik kuralı ve "kurulum sürüyor" retleriyle mevcut
   çalıştırıcıdır. "Genişletmeden vazgeç" kurulumu tamamlandığı hâline döndürür.
   Genişletme sahibi hiçbir zaman kuruluma yönlendirmez; Pano bunun bir
   genişletme olduğunu ve sunucunun çalışmaya devam ettiğini söyler. Kod:
   `cmd/panel/server_setup_extend.go` (`POST /api/v1/setup/extend`, `begin` ve
   `cancel` eylemleri; tipli retler `server_setup_busy`,
   `server_setup_extend_not_ready`, `server_setup_extend_not_active`,
   `setup_conflict`), `cmd/panel/server_setup.go` (durum yanıtı ekleme alanları
   `extension` ve `extension_base`'i taşır; genişletme `required` değildir; hazır
   kurulumun üzerine kaydedilen taslak tamamlanmış taslağı taban olarak tutar;
   tamamlanma tabanı siler), `cmd/panel/server_setup_revise.go` (genişletme
   çalışmasının planı yeniden açılınca tamamlanma kaydı korunur);
   `web/src/components/ServerSetup.tsx`, `ServerSetupChoice.tsx`,
   `ServerSetupGate.tsx`, `web/src/lib/serverSetup.ts`. Testler:
   `cmd/panel/server_setup_extend_test.go` (altı test, her biri bir denetim ya
   da bir retle; genişletme işareti ve yeniden açma kuralı birer kez bozularak
   testlerin düştüğü görüldü); `web/tests/server-setup-runtime.test.mjs`,
   denetimli altı bağlanmış ya da çözücü testi (sihirbazda genişletme kapatılıp
   yönlendirme kuralı kaldırılınca dördü düşer).

2. **Bileşenler sayfasından posta, kurulumun adımlarından geçer.** Önce:
   `POST /api/v1/service/profile/install` profili kurup kendinden imzalı yedek
   sertifikayla bitiyordu: posta sunucusu adının genel DNS denetimi, güvenilir
   posta sertifikası, yenileme kaydı, ters DNS ve 25 numaralı bağlantı noktası
   denetimi yoktu. Şimdi kurulumu bitmiş (ya da çalışan bir işlem olmadan
   genişletilen) bir sunucuda Bileşenler penceresi profili bir kurulum
   genişletmesine ekler ve kurulumu erişim adımında açar; inceleme ve
   çalıştırma kurulumun kendisidir, bu yüzden adımlar ve yönlendirme aynıdır
   (genel DNS beklemesi, güvenilir sertifika ve yenilenmesi, son denetimde
   sağlayıcıdaki ters DNS beklemesi, yayılma cümlesi ve adı verilen
   çözümleyiciyle, ve dürüst bir "okunamadı"). Pencerede hiçbir şey başlamaz;
   bir ret (örneğin süren bir kurulum) pencereyi nedeniyle açık tutar; kaybolan
   bir yanıt kurulum yeniden okunarak çözülür. Kayıtlı posta sunucusu adı yoksa
   pencere onu sorar. Kurulumu bitmemiş bir sunucuda pencere eskisi gibi
   doğrudan kurar ve artık bunun geçici, kendinden imzalı bir sertifikayla
   bittiğini, tam denetimlerin kurulumun işi olduğunu söyler. Kod:
   `server_setup_extend.go` içinde `serverSetupDraftWithMailProfile`;
   `web/src/components/ServiceList.tsx` içinde `addProfileThroughSetup` ve
   `MailProfileInstallDialog`. Testler:
   `TestServerSetupExtendAddsAMailProfileWithItsHostName`,
   `TestServerSetupDraftWithMailProfile`;
   `web/tests/remote-state-mounted-batch3.test.mjs`, iki bağlanmış test (kurulum
   yolu ve denetimi, reddedilen genişletme).

3. **Kayıtlı posta sunucusu adı düzeltilebilir.** Önce: bir ad kaydedilince
   pencere yalnızca onu söylüyordu. Şimdi "Değiştir" alanı kayıtlı adla açar;
   hiçbir şey onaylanmadan önce alanın altındaki not değişikliğin ne yaptığını
   söyler: posta sertifikası yeni ad için alınır, Postfix kendini yeni adla
   tanıtır ve sunucu adresinin ters DNS (PTR) kaydı, sağlayıcıda ayarlanarak, o
   adı göstermelidir. Ad kurulumdaki gibi doğrulanır. Hazırlanmış bir sunucuda
   düzeltme kurulum genişletmesinden geçer (inceleme eski ve yeni adı gösterir);
   doğrudan yolda ad ancak işlem kabul edildikten sonra kaydedilir, bu yüzden
   sunucuyu bir kurulumun ya da başka bir işlemin tutması nedeniyle gelen ret
   kayıtlı adı değiştirmez (önceden ad önce kaydediliyordu). Kod:
   `cmd/panel/mail_profiles.go` içinde `handleMailProfileInstall`;
   `MailProfileInstallDialog`. Testler:
   `TestMailHostnameCorrectionIsSavedOnlyWhenAdmitted` (önceki sırada düşer);
   üçüncü gruptaki bir bağlanmış test.

4. **İkincil DNS sunucusunda "DNS'i yapılandır" çıkmazı yok.** Önce: DNS motoru
   bir çiftin ikincili olan (yerel kipte) sunucuda posta kutusu sahibi "DNS'i
   yapılandır"a gönderiyordu; ikincil orada kayıt oluşturamaz. Şimdi kutu, bu
   sunucunun birincilin bölgelerinin kopyalarını tuttuğunu ve kayıt
   oluşturamadığını söyler, kayıtlı DNS ayarlarından birincil DNS sunucusunun
   adını ve adresini verir, kaydın orada ya da DNS sağlayıcısında yapıldığını
   söyler, kaydın tamını gösterir (posta sunucusu adı, A, bu sunucunun
   incelenmiş adresi) ve bu sunucunun barındırma kayıtlarının nasıl
   yönetileceğini seçmek için "Bu sunucunun kurulumunu genişletin"i (kurulum
   bitmemişse "Sunucu kurulumunu açın"ı) sunar; DNS ayarları düğmesi yoktur.
   Kod: `cmd/panel/mail_dns_identity.go` içinde `mailProfileDNSGuidanceFor` ve
   Bileşenler yanıtının ekleme alanı `mail_dns_guidance`; `MailProfileCards`.
   Testler: iki Go testi (denetimleriyle ikincil: hazır kimlik, harici kip, tek
   başına sunucu); denetimli bir bağlanmış test.

5. **"Gereksinimleri yeniden denetle" tipli nedeni söyler.** Önce: sahibin
   denetiminden sonra düğmenin altındaki kutu her açık denetim için genel cümleyi
   söylerken üstteki yönlendirme tipli cümleyi söylüyordu (ters DNS beklemesinde
   adres, bulunan ad, çözümleyici). Şimdi ikisi aynı cümleyi kullanır
   (`web/src/lib/serverSetupGuidance.ts` içinde `setupCheckLine`); okunamayan bir
   denetim okunamadı diye söylenir. Test: `web/tests/server-setup-runtime.test.mjs`,
   bir yeni ve bir güncellenmiş test (ikisi de önceki kutuyla düşer).

**Sürüm hazırlayıcının verdiği kararlar (onaylanacak)**

Bunların hiçbiri sahibin kararı değildir. Sürüm hazırlayıcı bunları D-021 ve
D-033 altında ve sahibin 2026-10-13 tarihli genel talimatıyla (sürüm numaraları
ve commit'ler için sahibe sorulmasına gerek yok) verdi; sahibin onaylaması ya da
değiştirmesi için listelendi.

- Genişletme, PUT üzerinde bir bayrak değil, yeni bir uç noktadır:
  `POST /api/v1/setup/extend`. Başlatma ve vazgeçme, durum satırını ve bir
  ayarı mevcut tek seferlik kuralla tek işlemde değiştirir. Mevcut PUT, plan ve
  başlatma hazır kurulumu zaten kabul ediyordu; PUT artık tabanı da tutar.
- Genişletme `completed_at`'i korur ve `required` değildir: sahibi kuruluma
  geri göndermez; Pano ona bağlantı verir.
- "Genişletmeden vazgeç" vardır ve tamamlanmış taslağı geri yükler; yarıda
  kalan bir genişletmenin kurduğu şey kurulu kalır ve Bileşenler'den yönetilir.
- Genişletme amaç adımında açılır; Bileşenler'den başlayan erişim adımında.
- Hazırlanmış sunucuda Bileşenler penceresi postayı artık doğrudan kurmaz;
  kuruluma yönlendirir ("aynı işlem katmanı ve yönlendirme", kurulumun kendi
  ilerleme ekranı olarak okundu). Kurulumu bitmemiş sunucu doğrudan kurulumu,
  kendinden imzalı sertifika cümlesiyle tutar.
- Bileşen seçimi olmayan bir taslağa profil eklemek onu eşleşen bileşen
  seçimine çevirir; yalnız DNS amacı "Özel kurulum" olur.
- İkincilde kaydın değeri önce kurulumun incelenmiş adresi, sonra sunucunun
  algılanan adresidir.
- Kayıtlar, onları yazan modelin adını taşır.
- set18b'den sonra eklendi: Web barındırmaya "Seçimi özelleştir" ile posta
  eklemek amaç etiketini "Özel kurulum" yapar (set18b O5; etiket doğrudur ve
  Başlat'tan önce söylenir); sürüm hazırlayıcı etiketi olduğu gibi bıraktı.

**Açık kalan üç karar (sahibin)**

- Birincilin kendi kurulumu ikinci sunucunun posta sunucusu adını taşısın mı;
  böylece o kaydı birincil kendisi yayımlasın mı.
- Panelde birincildeki altyapı bölgesi için bir düzenleyici olsun mu (bugün en
  küçük kayıtlarını kurulumda bir kez hazırlıyor).
- İkinci sunucunun kayıtları uzak DNS bağlantısıyla birincile kendiliğinden mi
  gitsin, yoksa sahibin elle attığı bir adım olarak mı kalsın.

Bunlara karar verilene kadar Boston'da posta sunucusu adının kaydını sahip
Frankfurt'ta (ya da DNS sağlayıcısında) yapar; genişletmenin genel DNS adımı
yönlendirmesiyle onu bekler.

*16 Ekim 2026 eki:* sahip üçüne de aynı gün karar verdi; aşağıdaki ikinci
bölümde kaynaktadırlar.

**Sayılar.** `npm test` 1494'te 1494; `npx tsc --noEmit` temiz; `npm run build`
paket bütçesiyle geçiyor. WSL konuğunda `go test ./cmd/panel`: 1557 üst düzey
test geçti, 6 atlandı, 1675 alt test geçti (`60ea75c1c`'de; bu kayıt ilk yazıldığında
ondan sonra Go değişmemişti, `6b363ac46` sonradan değiştirdi, aşağıya bakın);
gofmt ve vet temiz. Agent'a dokunulmadı ve çalıştırılmadı. Döngü
adresindeki sahte API ile tarayıcı incelemesi (masaüstü EN açık, telefon TR
koyu): hazır ekranı, genişletme incelemesi, ikincil kutusu ve ad değişikliğiyle
pencere; yeni adın iki kez söylendiğini buldu, `32f0a3766`'da düzeltildi. Doğal
olarak ya da kurulu bir sunucuda ölçülmedi.

**set18'in tarayıcıda bulduğu ve düzeltilenler (2026-10-16).** Doğal kayıt
`deploy/e2e/release-recovery/evidence/set18-20261015/README.md` (laboratuvar
DNS'i ve laboratuvar ACME'si, Debian 13, aday `5d54aba1e`) temiz bir kurulumu ve
Core Mail ekleyen bir genişletmeyi hazır duruma kadar izledi. Bulgularından üçü
kaynakta düzeltildi; düzeltmelerin hiçbiri doğal olarak ya da kurulu bir
sunucuda ölçülmedi.

- **D1 (laboratuvarda doğrulanmış hata, iki yol, iki tarayıcı): genişletme
  tamamlanmış çalışmayla açılıyordu.** Neden: istek kimliği olmadan
  `GET /api/v1/setup/operation` son çalışmayı yanıtlar; taslaktaki bir
  genişletme sırasında bu, tamamlanmış kurulumun kendi başarılı çalışmasıdır.
  Sayfa kurulumu yeniden okuyup `status: draft` görünce "Sonuç doğrulanıyor" ve
  "Tamamlanma doğrulanamadı… sunucu hazır olarak işaretlenmedi" gösteriyor, 3 saniyede
  bir okuyordu; erişim adımı, inceleme, Başlat ve "Genişletmeden vazgeç"
  ulaşılamazdı. Artık sunucu doğruyu söylüyor: çalışma başarılıysa ve kurulum
  taslaktaki bir genişletmeyse işlem yanıtı ek alan `superseded: true` taşır
  (`cmd/panel/server_setup_operations.go` içinde `serverSetupRunSuperseded`,
  alan `serverSetupOperationResponse` üzerinde); eski sayfa bunu yok sayar ve
  çalışmanın kendisi yine yanıtlanır. Sayfa yerini almış çalışmayı güncel işlem
  saymaz (`web/src/components/ServerSetup.tsx` içinde `readExecution`):
  genişletmenin sihirbazı amaç adımında (Bileşenler'den gelince erişim
  adımında) "Genişletmeden vazgeç" ile görünür; o bitmiş çalışmadan kalan başlatma
  işareti silinir. Çözücü alanı yalnız başarılı çalışmada tutar; böylece süren
  bir çalışmayı ya da bir hatayı asla gizleyemez. Genişletme başlayınca durum
  çalışıyor olur; genişletmenin kendi çalışması hiç işaretlenmez ve sayfa onun
  adımlarını gösterir. Çalışması başarılı olup durumu hazır olmayan ilk kurulum
  yine "Tamamlanma doğrulanamadı" der; düzenlemeye açılmış genişletme yine
  yeniden açılan çalışmasını gösterir. Testler:
  `TestServerSetupOperationMarksTheCompletedRunSupersededByAnExtension` (hazır
  olmayan ilk kurulum, hazır, iki okuma yolundan taslaktaki genişletme,
  bırakılmış, yeniden, çalışıyor; alan kapatılınca kalıyor);
  `web/tests/server-setup-runtime.test.mjs`: alanla iki yolda ve eski işaretle
  sihirbaz ve "Genişletmeden vazgeç", alansız D1 ekranı (denetim); başlatınca yeni
  çalışma; "Genişletmeden vazgeç" hazır ekranına döner; çözücü. Sayfa alanı yok
  sayınca iki takılı D1 testi de kalıyor.
- **O1 (ifade): "İncelenen kurulumu başlat"tan sonra yaklaşık üç saniye
  yönlendirme "Bu adım için daha belirli bir gereksinim henüz doğrulanmadı…
  yalnızca beklemek eksik bir gereksinimi gidermeyebilir." diyordu.** Neden:
  başlatma yanıtı, bütün adımları bekleyen `queued` evresindeki kabul edilmiş
  çalışmadır ve yönlendirmede bunun cümlesi yoktu; genel cümleye düşüyordu.
  Artık yönlendirme kutusu çalışmanın kendi ilk adımını adlandırır ve "Kurulum
  burada gösterilen adımla başladı. Panel bu adımı birazdan başlatır ve bu sayfa
  kendiliğinden güncellenir; bir şey yapmanız gerekmiyor." der (EN "Setup has
  started with the step shown here. The panel begins it in a moment and this
  page updates by itself; you do not need to do anything.";
  `setup.guide.queued`, `web/src/lib/serverSetupGuidance.ts` içinde
  `setupExecutionGuidance`, sihirbazda `guidanceStepItem`). Takılı test
  (bu cümle olmadan kalıyor).
- **O3: posta yenileme kaydı çalışırken "Kayıtlı işleme devam et" yaklaşık 4
  saniye etkin kaldı; araç dört örnekte bastı ve Panel'e üç POST ulaştı** (tek
  istek kimliği, ikinci kayıt yok). Neden: sayfa yalnız kendi isteği ve ardındaki okuma sürerken tek
  uçuşluydu; sonraki okuma adımı hâlâ devam ettirilebilir gösterince düğme geri
  geliyordu. Artık basış, bir okuma o işlemin ilerlediğini gösterene (başka
  çalışma, başka durum kodu ya da adım artık çalışmıyor) kadar hatırlanır:
  düğme dönen işaretiyle kapalı kalır ve "Aynı işlem denetleniyor" der (EN
  "Checking the same operation"; `setup.mailEnrollment.sent`). Hiçbir okumanın
  doğrulamadığı basış 15 saniye sonra yeniden sunulur; sunucu aynı isteğin
  tekrarını ikinci işlem başlatmadan yanıtlar. Takılı test (basış
  hatırlanmayınca kalıyor).

Bu düzeltmelerden sonra sayılar: `npm test` 1499'da 1499 (22 sn); `npx tsc
--noEmit` temiz (17 sn); `npm run build` paket bütçesiyle geçiyor (20 sn); WSL
konuğunda `go test -run Setup ./cmd/panel`: 181 üst düzey test geçti (29 sn),
`go vet` ve gofmt temiz. set18'den açık kalanlar: genişletme incelemesinin
blokları ve erişim adımının ikincil DNS kutusu doğal bir sunucuda çizilmiş
görülmedi; O2 (SNI'sız sertifika) ve O4 (devir adresindeki laboratuvar bağlantı
noktası) değerlendirilmedi.

### Tam eş olarak ikinci sunucu, ikinci bölüm: sahibin üç kararı kaynakta (2026-10-16)

Sahip 16 Ekim 2026'da yukarıdaki birinci bölümün açık bıraktığı üç soruya
"önerin gibi olacak" diyerek karar verdi:

1. **İkinci sunucu birincinin tam web ve posta eşi olabilir.**
2. **Altyapı bölgesi birincilde Alan adları listesinde olağan bir girdi olarak
   görünür** (örneğin panellerin kendi bölgesi `celikhost.com`): mevcut DNS
   kayıt düzenleyicisiyle, "Altyapı bölgesi · yalnız DNS" işaretiyle ve o ad
   için site eklenene kadar barındırma eylemi olmadan. Kurulumun oluşturduğu
   kayıtları kurulum yönetmeye devam eder; sahibin kendi kayıtları korunur
   (fark edilir, sessizce üzerine yazılmaz).
3. **İkinci sunucunun ad kayıtları birincile kendiliğinden gider**, mevcut
   yetkili uzak DNS bağlantısı üzerinden; elle giriş de mümkün kalır: ikincil
   posta sunucusu adını ya da panel adını eklediğinde altyapı bölgesindeki
   A/AAAA kaydını birincilden ister; birincil kaydı kendi bölgesine uygular ve
   kayıt standart bölge aktarımıyla ikincile ulaşır (kopyalama bu kanala asla
   bağlı değildir); kanal yoksa ya da ret varsa ikincilin yönlendirmesi elle
   girilecek tam kaydı gösterir (birinci bölüm). Birincilin planı da eşin
   posta sunucusu adı için bir alan kazanır; kayıt iki taraftan da
   hazırlanabilir.

Kaynakta `feat/alpha91-second-server-part2` dalında düzeltildi (main
`d93517081`'den). D-022 geçerlidir: kopyalama yerel birincil/ikincil
aktarımdır ve uzak bir CelikPanel gerektirmez; kayıt isteği ayrı, isteğe
bağlı, yetkili kayıt yönetimi otomasyonudur. D-024 ve D-033: her yeni durum
nedeni, kimin işlem yapacağını ve işin nasıl süreceğini söyler; sahibin
yapacağı bir şey olmayan durum bunu söyler. **Sahibin 16 Ekim 2026 talimatıyla
(hızlı, uzun laboratuvar koşusu yok) gerçek sistem kaydı yapılmadı**: kanıt
bileşen, bağlı (mounted) ve Go testleri ile bir taklit tarayıcı grubudur.
Kurulu bir sunucuda hiçbir şey ölçülmedi; kurulu panel güncellenmedi ya da
çağrılmadı; hiçbir P0 işi kapanmadı ya da ilerlemedi.

**Şema ve sürüm geçişi.** Yok. Göç yok: şema 44'te kalır. Altyapı bölgesi
kurulumun zaten yazdığı sahiplik kaydıyla tanınır (`panel_settings` içinde
`server_setup_infrastructure_zone:<bölge>`, bölgenin `pdns_domains`
kimliğiyle eşleşen); kiracı `domains` satırı ve `kind` sütunu eklenmedi. Yeni
`panel_settings` anahtarları: `remote_dns_host_record:<bölge>:<ad>:<tür>`
(birincilde, bir isteğin oluşturduğu kayıt; sonraki istek onu sahibin
değişikliğinden ayırabilsin diye) ve `server_setup_peer_host_record:<istek
kimliği>` (ikincilde, bir genel DNS adımı için isteğin sonucu; kimlik bilgisi
yok). Ek JSON alanları: kurulum taslağında
`infrastructure_dns.peer_mail_hostname` (eski planda yoktur, kimliği
değişmez), altyapı bölgesi kayıtlarında `managed_by`, kurulum işleminin
bağlamında `peer_host_record`, Bileşenler posta DNS yönlendirmesinde
`peer_record_channel`. Uzak DNS taşıması artık bir retin tipli `code`
değerini korur (ek). Eski bir birincil yeni isteği düz bir retle yanıtlar;
ikincil "desteklenmiyor" kaydeder ve elle girilecek kaydı gösterir.

**Boşluk 4: birincilin planında eşin posta sunucusu adı.** Altyapı DNS
seçiminde `peer_panel_domain`'in yanında `peer_mail_hostname` vardır; diğer
adlar gibi kanonikleştirilir ve incelenen eş adresine A kaydı olarak
hazırlanır, böylece plan incelemesinde diğer kayıtlar gibi görünür. Plan
engeli olarak tipli retler:
`server_setup_infrastructure_dns_peer_mail_own_name` (bu sunucunun panel,
posta ya da ad sunucusu adı veya bölgenin kendisi) ve
`server_setup_infrastructure_dns_peer_mail_outside_zone`. Kod:
`cmd/panel/server_setup.go`, `server_setup_infrastructure_dns.go`
(`serverSetupInfrastructureDNSDesired`), `server_setup_operations.go`;
`web/src/components/ServerSetup.tsx`, `web/src/lib/serverSetup.ts`. Testler:
`cmd/panel/server_setup_peer_mail_test.go` (üç);
`web/tests/server-setup-runtime.test.mjs` (alan ve denetimi, taslak çözücü).

**Boşluk 5: Alan adlarında altyapı bölgesi ve düzenleyicisi.** Yalnız yönetici
(`/api/v1/dns/` öneki): `GET /api/v1/dns/infrastructure-zones` kurulumun
oluşturduğu bölgeleri listeler (bölge, kayıt sayısı, eşin kayıtları ve o ad
için site eklendiyse sitenin kimliği); `GET …/{bölge}/zone` ve
`GET|POST|PUT|DELETE …/{bölge}/records` alan adı kayıt işleyicilerini
kullanır. Altyapı bölgesinde her kayıt kimin elinde olduğunu söyler
(`managed_by`: kurulumun hazırladığı adres kayıtları için `setup` — güncel
taslak, genişletmenin başladığı tamamlanmış taslak ve son çalışmanın planı;
diğer sunucunun istediği kayıt için `peer`). Bir kurulum kaydını değiştirmek
ya da silmek `INFRASTRUCTURE_DNS_RECORD_MANAGED_BY_SETUP` ile reddedilir
(eylem Ayarlar → Sunucu kurulumu: kurulumu genişletmek değişikliği önce
incelemeye sunar); bu hem bu yolda hem bir sitenin DNS yolunda geçerlidir;
sahibin kayıtları önceki gibi düzenlenir; bir kurulum adresini değiştiren
sahip onu korur (artık kurulumun değildir; kurulumun sonraki incelemesi farkı
bildirir). Bölgenin kendi adı için site eklemek Alan adı ekle yolundan geçer
ve mevcut bölgeyi dokunmadan benimser; o siteyi kaldırmak bölgeyi korur
(`removeDomainDNSForDeletion`). Web: yöneticinin Alan adları listesi bölgeyi
"Altyapı bölgesi · yalnız DNS", "Yalnız DNS kayıtları" ile, seçim, ziyaret
ve silme olmadan ve tek eylemle ("DNS kayıtlarını yönet") bir satır olarak
gösterir; artık bir sitenin kullandığı bölge o sitedir ve "Altyapı bölgesi"
rozeti taşır; okunamayan bölge listesi Tekrar dene ile tek satırdır ve alan
adlarını hiç gizlemez. Bölgenin sayfası (`/domains/infrastructure/:zone`)
önce bölgenin ne olduğunu, hangi kayıtları kurulumun koruduğunu ve nerede
değiştirildiğini, kalanların sahibin olduğunu ve eşin kayıtlarının ne olduğunu
söyler; sonra bölgenin kendi uçlarında mevcut düzenleyici gelir, DNSSEC ve
yeniden yayımlama olmadan. Kod: `cmd/panel/infrastructure_dns_zone.go`,
`domain_dns_handlers.go`, `domain_delete_saga.go`, `main.go`;
`web/src/components/Domains.tsx`, `InfrastructureZone.tsx`,
`DomainDNSManager.tsx`, `web/src/lib/infrastructureZones.ts`,
`web/src/App.tsx`. Testler: `cmd/panel/infrastructure_dns_zone_test.go`
(beş); `web/tests/remote-state-mounted.test.mjs` (beş, her biri denetimli).

**Boşluk 6: uzak DNS bağlantısı üzerinden ad kayıtları.** Birincil,
bağlantının mevcut makine kimlik bilgisiyle
`POST /api/v1/dns/remote/receiver/host-record` kabul eder: bir altyapı
bölgesinin kesinlikle içinde (kendisi değil) tek bir ad; DNS çiftinin
doğrulanmış eş adresiyle A ya da isteğin geldiği adresle AAAA. Asla üzerine
yazmaz: addaki başka bir kayıt, üstünde bir takma ad ya da yetki devri, devre
dışı bir kayıt ya da bu kanal yazdıktan sonra sahibin değiştirdiği bir kayıt
reddedilir (`REMOTE_DNS_HOST_RECORD_CONFLICT`); kanalın kendi değişmemiş kaydı
güncellenir; eşit bir kayıt "zaten var" yanıtını alır. Diğer tipli retler:
`REMOTE_DNS_HOST_RECORD_INVALID`, `…_OUTSIDE_ZONE`, `…_ADDRESS`, `…_PENDING`
(kaydedildi, yayımlanması doğrulanmadı; aynı istek yeniden gönderilebilir).
Her DNS yayımıyla aynı kilitler altında çalışır, bölgeyi her değişiklikte
olduğu gibi yayımlar ve denetlenir (`dns.remote.host_record.*`). İkincil
isteği DNS ikincilindeki kurulumun genel DNS adımından (`access_dns`)
gönderir; bu aynı zamanda Bileşenler posta akışının ve genişletmenin yoludur:
kesin bir yanıttan sonra adım kimliği başına bir kez, bilinmeyen sonuç iki
dakika sonra yeniden, en çok beş kez; sayfanın okunması hiçbir şey göndermez
(`server.setup.peer_host_record.*` olarak denetlenir). Denetimin kendisi
genel kalır; adım, birincil kaydı yayımlayıp kayıt görünür olunca kendiliğinden
geçer. Bağlantı kaydedilmiş varsayılan bağlantıdır; o kaydedilmeden önce de
incelenen birincil uç noktasına giden tek hazır bağlantı. Kurulum sayfası ne
olduğunu söyler: isteniyor; uygulandı ya da zaten var ("sizin yapmanız
gereken bir şey yok", elle yönerge yok); nedeniyle reddedildi; birincil bu
istekleri kabul etmiyor; henüz yanıt yok (yeniden sorulur); bağlantı yok
(elle ekleyin). Bir ikincildeki Bileşenler posta kutusu kurulumun kaydı
birincilden isteyip istemeyeceğini ya da kaydın elle mi ekleneceğini söyler.
Kod: `cmd/panel/remote_dns_host_record.go`, `server_setup_access_dns.go`,
`server_setup_execution_context.go`, `setup_dns_remote.go`,
`setup_dns_remote_transport.go`, `remote_dns_auth.go`, `mail_dns_identity.go`,
`audit_actions.go`; `web/src/lib/serverSetupGuidance.ts`,
`serverSetupOperation.ts`, `web/src/components/ServiceList.tsx`,
`ServerSetup.tsx`. Testler: `cmd/panel/remote_dns_host_record_test.go` (on;
aralarında hiç bağlantı yokken bölgenin çalışması), genişletilmiş
`TestMailProfileDNSGuidanceOnASecondaryNamesThePrimaryAndTheRecord`;
`web/tests/server-setup-guidance.test.mjs` (iki),
`server-setup-runtime.test.mjs` (bağlam çözücü),
`remote-state-mounted-batch3.test.mjs` (bir).

**Uygulayıcının verdiği kararlar (onaylanmak üzere).**

- Şema değişikliği yok: altyapı bölgesi bir kiracı `domains` satırı değildir
  (alan adı bir aboneliğe aittir ve silinince bölgesi de silinir); kurulumun
  sahiplik kaydından listelenir ve kendi yönetici yoluyla düzenlenir. Alan
  adlarındaki satırı ve sayfası sahibin "olağan girdi"sidir.
- Altyapı bölgesinin kendi adından kaldırılan site bölgeyi korur.
- "Kurulum yönetiyor", kurulumun tam değeriyle hazırladığı A/AAAA kayıtları
  demektir; SOA ve tepe NS her bölgede olduğu gibi "DNS ayarlarınca
  yönetilir" kalır. Sahibin değiştirdiği kayıt artık kurulumun değildir.
- Eşin kayıtlarını sahip değiştirebilir ya da silebilir; kanal o zaman
  üzerine yazmayı ya da yeniden oluşturmayı reddeder.
- Birincil A kaydını yalnız DNS çiftinin eş adresiyle, AAAA'yı yalnız isteğin
  kendi kaynak adresiyle kabul eder; ikincil yalnız A kaydını gönderir.
- İstek ayrı bir adım ya da düğmeden değil kurulumun genel DNS adımından
  gönderilir; mevcut planlar adımlarını korur.
- Bilinmeyen sonuç iki dakika sonra, en çok beş kez yeniden sorulur; aynı adım
  için ret yeniden gönderilmez (düzeltilmiş plan yeni bir adımdır).
- Birincil kaydı uyguladıktan sonra kurulum sayfası genel "kayıt yönergesini
  izleyin" satırını artık çizmez.

**Sayılar.** `npm test` 1534'te 1534 (birinci bölümde 1494'tü; yeni testler yukarıda listelendi); `npx tsc --noEmit` temiz; `npm run build` paket bütçesiyle geçiyor. WSL konuğunda `5a749b5c6`'de `go test ./cmd/panel`: 1581 üst düzey test geçti, 6 atlandı, 1687 alt test geçti; gofmt ve vet temiz. On sekiz yeni Go testi (boşluk 4 için üç, boşluk 5 için beş, boşluk 6 için on) ve bir genişletilmiş test; on bir yeni web testi. Ters denetimler: kurulum kaydı reddi, kanalın asla üzerine yazmama kuralı, ikincilin adım başına bir kez kuralı ve eşin posta kaydı Go'da, Alan adları satırı, düzenleyicinin kurulum işareti, yönlendirme sonucu ve Bileşenler kanal bayrağı web'de birer kez kapatıldı; her seferinde ilgili test başarısız oldu. Ajana dokunulmadı ve ajan çalıştırılmadı.

**Taklit tarayıcı, 18. grup.** `web/tools/browser-inspect/scenarios-batch18.mjs`,
sekiz yapılandırma (masaüstü 1440 ve telefon 390, EN ve TR, açık ve koyu),
her birinde dokuz durum: bölgeyle Alan adları, bölge listesi okunamazken Alan
adları, bölgenin sayfası, plan alanı, kayıt uygulanmış, reddedilmiş ve
bağlantısız kurulum sayfası, bağlantılı ve bağlantısız Bileşenler kutusu. Her
durumun taraması Türkçede İngilizce, ham anahtar ya da yatay taşma bulmadı.
İnceleme iki arayüz kusuru buldu; aynı dalda düzeltildi ve bir kez yeniden
çekildi: bölge listesi hata cümlesi bölgenin sayfasında da "aşağıdaki alan
adları"ndan söz ediyordu; birincil kaydı uyguladıktan sonra kurulum sayfası
"sizin yapmanız gereken bir şey yok" altında genel "kayıt yönergesini izleyin"
satırını hâlâ çiziyordu (ikinci düzeltme kaynak ve yönlendirme testleriyle
denetlendi; yeniden çekilen kurulum durumları ondan önce alındı). Bağlantılı
ve bağlantısız Bileşenler kutusu betiğin taklidinde çizilmedi (tarama yanıtı
sunulmadı); o durum bağlı teste dayanır. Telefonda kayıt tablosu, her alan
adında olduğu gibi yana kayar.

### Alpha.87 yayımından sonra kurulu sunucular: sahibin henüz bildirmedikleri (2026-10-16)

*Sonra: sahibin 16 Ekim 2026 tarihli bildirimi bu dosyanın sonundaki "Alpha.88 ve alpha.89 yayımından sonra kurulu sunucular" girdisindedir; bu girdi geçmiş olarak kalır.*

Henüz gözlem yok ve değişiklik yok. v0.1.0-alpha.87, v0.1.0-alpha.86'dan
yaklaşık 5,5 saat sonra 16 Ekim 2026'da yayımlandı ve bu girdi yazıldığında
hiçbir kurulu sunucunun ikisinden birine güncellendiği bildirilmemişti; bunu
yalnız sahip, panelin kendi güncelleme ekranından başlatır. Bu girdi için kurulu
hiçbir sunucuda bir şey ölçülmedi, hiçbir metin ya da ekran değiştirilmedi ve
kabul kanıtı değildir. D-024'e (mevcut neden, kimin işlem yapacağı, somut
sonraki eylem ve nasıl devam edileceği uzun listelerden önce gelir), D-033'e
(sahibi bekleten bir ekran beklediğini gösterir ya da bir şey yapması
gerekmediğini söyler) ve bilinen-durum kuralına karşı konur. Yukarıdaki alpha.86
yayımı girdisine eklenir; onun (a)'dan (e)'ye maddeleri hâlâ bildirilmedi.

1. **Sahipten güncellemeden sonra bildirmesi istenenler; o zamana kadar başka
   hiçbir şey kaydedilmez.** Altı şey: (a) her sunucunun panel içindeki
   güncelleme sonucu, hangi sürümden güncellenmiş olursa olsun; (b) güncelleme
   sayfasının yeniden başlama sırasında gösterdiği; (c) güncelleme sırasında
   tam ekran lisans sayfasının görünüp görünmediği; (d) Agent'ın sürümü; (e)
   Frankfurt'un güncellemeden sonraki kurulum son adımı ve `postconf -n
   >/dev/null` çıktısı; (f) Boston'un hazır ekranında "Bu sunucunun kurulumunu
   genişletin" seçeneğinin görünüp görünmediği. Sahip bildirene kadar her biri
   "kaydedilmedi"dir; "çalıştı" da değildir, "başarısız" da.
2. **Sahibin göreceği güncelleme sayfası, güncellemenin nereden başladığına
   bağlıdır.** Güncelleyicinin sıra tabanı alpha.85'ten ya da alpha.86'dan
   doğrudan alpha.87'ye güncellemeye izin verir (politikanın `previous_commit`
   değeri bir derleme sözleşmesi sabitlemesidir, kurulum önkoşulu değildir;
   `cmd/agent/system_update_contract.go` dosyasının okunmasından ve `cmd/`
   altında `previous_commit` denetiminin bulunmamasından çıkarılmıştır, ölçülmüş
   bir güncellemeden değil). alpha.85'ten güncelleme alpha.85'in güncelleme
   ekranında çalışır; sahibin bildirdiği uyarıyı ve köşe bildirimini gösteren
   ekran odur. alpha.86'dan güncelleme alpha.86'nın ekranında çalışır: sakin
   yeniden başlama bildirimi, tek bildirim ve yeniden başlama boyunca kilit
   orada kurulu bir sunucuda ilk kez görülmelidir. Bu yüzden alpha.85'ten
   güncellemede sahibin gördüğü onlar hakkında bir şey söylemez ve söylüyormuş
   gibi kaydedilmemelidir.
3. **Gerçek sistemde ölçülen, bir laboratuvar ölçümüdür.** Sakin yeniden başlama
   (set17 ve set17b) ve tamamlanmış bir kurulumun genişletilmesi (set18 ve
   set18b), test lisanslı yapılarla ve bir laboratuvar DNS'i ile ACME'siyle
   geçici konuklarda ölçüldü; F1 kilit uzatması ve oturum kapısının
   `PANEL_STARTING` yolu gerçek sistemde ölçülmedi, ikincil DNS kutularına
   ulaşılmadı. Buradakilerin hiçbiri kurulu sunucu gözlemi değildir.

### Güncelleme her adım için bir çubukla, yeniden başlaması planlı bir adım olarak (2026-10-16)

**Sahibin gözlemi.** Sahip 16 Ekim 2026'da ikinci kurulu sunucuyu (Frankfurt)
v0.1.0-alpha.85'ten v0.1.0-alpha.87'ye güncelledi. Bu güncelleme alpha.85'in
kendi güncelleme ekranında çalıştı (yukarıdaki girdinin 2. maddesi); o ekran
bağlantının kesildiğini ve panelin yeniden başlıyor olabileceğini söyleyen eski
uyarıyı ve yanında köşe bildirimini hâlâ gösteriyordu. Sahibin sözleri, özüyle:
güncelleme sürerken her işlem için bir ilerleme çubuğu gösterilsin; her biri
bittikçe bir sonrakinin çubuğu altında belirsin; güncelleme gerçekten bitip
panel yeniden başladığında güncel durum gösterilsin; "bağlantı kesildi,
güncelleniyor olabilir" gibi ürkütücü hiçbir şey gösterilmesin; daha kullanıcı
dostu bir yol olmalı. Aynı gün sahiple üzerinde anlaşılan tasarım bu girdinin
şartnamesidir. D-024 (mevcut neden, kimin işlem yapacağı, sonraki eylem), D-033
(bekleme beklediğini gösterir ve biter) ve D-032 (tarayıcı iki saati asla
karşılaştırmaz) uygulanır; yeni karar kaydedilmedi.

**Tasarım.** (1) Sunucu adımları güncelleme kabul edildiğinde bildirir ve her
durum yanıtında her adımın durumunu, anlarını ve geçen saniyelerini (sunucu
saati) verir; eklemeli JSON. (2) Sayfa her adım için bir çubuk çizer: biten
adımlar onay işaretiyle, geçerli adım çubukla (ölçülmüşse dolu oranıyla, değilse
kayan bir parçayla), sonraki adımlar altta sessizce; tek metin geçerli adımın
etiketidir; güncelleme sayfası açıkken köşe bildirimi yoktur; güncelleme düğmesi
bununla ilgili bir cümle olmadan kapalı kalır. (3) Yeniden başlama planlı bir
adımdır: güncelleme etkinken sayfa Panel'e ulaşamazsa yeniden başlama çubuğu
beklenen süreye göre zamanla ilerler ve tek cümle gösterilir: "Panel yeniden
başlıyor; bu adım birkaç dakika sürebilir. Bu sayfa kendiliğinden yeniden
bağlanır."; okumalar 3 sn'de bir; `PANEL_STARTING` yeniden başlama sayılır;
beklenen süre en çok (son ölçülen × 1,5, 90 sn), kesin sınır 6 dakikalık
penceredir. (4) Yeniden bağlanınca doğrulama adımı biter ve sayfa yeni derleme
kimliğiyle "{version} sürümüne güncellendi" der, sonra eskisi gibi yeniden
yüklenir. (5) Tek uyarı dürüst olandır: 6 dakikalık pencere aşılınca ya da
doğrulanmış hatada alpha.86 metinleri görünür, asla önce değil. (6) Yeniden
başlama boyunca gezinme kilidi (set17b F1), lisans ve oturum kapılarının
toleransı (set17 D1), tek bildirim, D-032 ve D-033 korunur.

**Koddan okunan gerçek aşamalar ve adımlar.** Agent'ın kaydı yalnız queued,
running, succeeded ve failed bilir (`cmd/agent/system_update_worker_linux.go`,
`RunWorker`); işçi incelenmiş kurucuyu (`/usr/libexec/celikpanel/get.sh`,
kaynağı `download-portal/get.sh`) tek bir alt süreç olarak çalıştırır, sonra
tabanı, kurulu derlemeyi ve son durumu denetler. O alt sürecin içinde:

| Adım (kimlik) | Gerçekte olan | Neyden okunur |
| --- | --- | --- |
| Güncelleme paketini indirme (`download`) | get.sh imzalı manifestin imzasını doğrular, sonra `curl` arşivi `/var/backups/celikpanel/releases` altında yeni bir `.download.XXXXXXXX` dizinine yazar | arşivin boyutu imzalı boyuta göre (bayt ilerlemesi) ve o boyuta ulaştığında değişiklik zamanı; aday yoksa ya da birden çoksa belirsiz |
| İmzayı ve sağlama toplamlarını denetleme (`verify`) | get.sh arşivin boyutunu ve SHA-256'sını imzalı manifestle karşılaştırır, listeler ve açar, her dosyayı `SHA256SUMS` ve köken bilgisiyle denetler, sonra sürüm tabanını yayımlar ("ancak arşivin tamamı ve kökeni doğrulandıktan sonra, güncelleyici sistem hizmetlerini değiştirmeden önce") | bu isteğin sırasını ve sürümünü adlandıran, istek oluşturulduktan sonra yazılmış taban: değişiklik zamanı adımı bitirir |
| Kurmadan önce sunucuyu denetleme (`prepare`) | doğrulanmış arşivdeki `update.sh` Panel hâlâ yanıt verirken sunucuyu denetler (boşta olma kanıtları, BIND ve posta uyumu) | taban ile Panel'in durması arası; daha ayrıntılısı okunamaz |
| Yeni sürümü kurma ve paneli yeniden başlatma (`restart`) | `update.sh` Panel'i ve Agent'ı dondurup durdurur, anlık görüntü alır, yeni sürümü kurar, taşır ve başlatır | Panel yanıt veremez: sayfada kayıp okumalar; sunucuda yeni Panel'in hedef derleme olması ve yönetiminin açıldığı an |
| Yeni sürümü doğrulama (`confirm`) | işçi tabanı, kurulu derlemeyi ve sürümün son durumunu denetler, sonra succeeded yazar | kaydın `phase: verifying` değeri, sonra `succeeded` |

Dosyaları kurmak ve yeniden başlatmak tek adımdır, çünkü güncelleyici hiçbir şey
kurmadan önce Panel'i durdurur: dışarıdan ikisi ayırt edilemez. Sahibin listesi
onları ayrı saymıştı; sayfanın ayırt edemeyeceği iki adım çizilmek yerine bu
burada söylenir. Aynı sürümün yeniden denenmesi tabanı yeniden yazmaz (sıra
değişmediğinde get.sh erken döner); o zaman doğrulama sınırı bildirilmez ve
yeniden başlamadan önceki adımlar Panel'e ulaşılamadığında ya da yeni derleme
yanıt verdiğinde tamamlanmış gösterilir.

**Ne değişti.**

- Agent (`cmd/agent/system_update_progress_linux.go`, yeni;
  `system_update_rpc.go`; `system_update_store_linux.go`): `Progress` tabanı ve
  indirme dizinini yalnız `Lstat` ile okur, sahibi ve kipi denetler; istekten
  eski arşivi, bağlantıyı, başkalarına açık dizini, birden çok adayı ve imzalı
  boyuttan büyüğünü saymaz; durum RPC'si `downloaded_bytes`, `downloaded_at` ve
  `verified_at` ekler (`internal/transport/system_update_contracts.go`,
  eklemeli). Salt-okurdur; kabul, kurtarma ya da kaydın durumu için asla girdi
  değildir.
- Panel (`cmd/panel/system_update_plan.go`, yeni;
  `system_update_handlers.go`; `server_lifecycle.go`): `buildPanelUpdatePlan`
  bir adımı yalnız kanıtla bitmiş sayar (`downloaded_at`, `verified_at`, bu
  Panel'in hedef derleme olması, `succeeded`) ve bir hatayı yalnız kanıtın
  gösterdiği adıma koyar (yeni derlemede doğrulama). Başlatma ve durum
  yanıtları `plan` taşır (`id`, `state`, `started_at`, `finished_at`,
  `elapsed_seconds`, `progress` içeren `steps`; `expected_restart_seconds`;
  `restart_bound_seconds`). Açılış kapısı yönetimin açıldığı anı tutar
  (`OpenedAt`). Yeni Panel güncellemesinin yeniden başlamasını bir kez,
  `verified_at`'ten o ana kadar ölçer ve `panel_settings` içinde
  `panel_update_last_restart` anahtarında tutar (`{"request_id", "seconds"}`);
  bu süre güncelleyicinin Panel'i durdurmadan önceki denetimlerini de içerir,
  yani en az sayfanın gördüğü kesinti kadardır.
- Sayfa (`web/src/lib/systemUpdateSteps.ts` ve
  `web/src/components/SystemUpdateSteps.tsx`, yeni; `SystemUpdateOperation.tsx`;
  `PanelUpdateCard.tsx`; `lib/systemUpdateTracking.ts`; `index.css`): sağlayıcı
  izlenen isteğin planını başlatma yanıtından ve yanıt alınan her okumadan
  alır, kayıp okumalar boyunca tutar; neyin çizileceğine `systemUpdateStepsView`
  karar verir; iletişim kutusu, kart ve küçük köşe bildirimi onu çizer. Yeniden
  başlama çubuğu beklenen sürede %90'a kadar doğrusal ilerler, sonra %99'a
  yaklaşır; kendiliğinden asla bitmez. Pencere aşılınca yeniden başlama adımı
  yalnız etiketini korur (17. grup, gecikme metninin yanında %98'de durmuş bir
  çubuk buldu). Yeniden başlama sırasında açılan ve henüz hiçbir şey okumamış
  bir sayfa artık yeniden başlamayı güncellemenin başlangıcından sayılan pencere
  içinde çizer (alpha.86 hemen "bilinmiyor" diyordu); kapıların toleransı ve
  kilit hâlâ sunucunun güncellemenin etkin olduğunu kendisinin söylemesini
  bekler. Güncelleme sayfasında başarı için de tek bildirim karttır; hata köşe
  bildirimini ve kendi metnini korur.

**Yeni metinler.** EN / TR, birebir:

| Anahtar | İngilizce | Türkçe |
| --- | --- | --- |
| `panelUpdate.steps.label` | Update steps | Güncelleme adımları |
| `panelUpdate.steps.title` | Updating to {version} | {version} sürümüne güncelleniyor |
| `panelUpdate.steps.download` | Download the update package | Güncelleme paketini indirme |
| `panelUpdate.steps.verify` | Check the signature and checksums | İmzayı ve sağlama toplamlarını denetleme |
| `panelUpdate.steps.prepare` | Check the server before installing | Kurmadan önce sunucuyu denetleme |
| `panelUpdate.steps.restart` | Install the new version and restart the panel | Yeni sürümü kurma ve paneli yeniden başlatma |
| `panelUpdate.steps.confirm` | Verify the new version | Yeni sürümü doğrulama |
| `panelUpdate.steps.restarting` | The panel is restarting; this step can take a few minutes. This page reconnects by itself. | Panel yeniden başlıyor; bu adım birkaç dakika sürebilir. Bu sayfa kendiliğinden yeniden bağlanır. |
| `panelUpdate.steps.updated` | Updated to {version} | {version} sürümüne güncellendi |
| `panelUpdate.steps.state.done` | done | tamamlandı |
| `panelUpdate.steps.state.running` | in progress | sürüyor |
| `panelUpdate.steps.state.pending` | not started yet | henüz başlamadı |

Üç durum sözcüğü yalnız ekran okuyucular içindir. Var olan hiçbir metin
değişmedi; "bağlantı kesildi…" ve "şu an okunamadı" metinlerine pencere içinde
kayıp bir okumayla artık ulaşılmaz, gecikme metinleri aynıdır.

**Dayanıklılık sözleşmesi.** Etkilenen: güncellemenin ilerlemesinin ve
kanıtının gösterimi (D-024, D-033); yaşam döngüsü değil. Veritabanı şema
geçişi yok; bir eklemeli `panel_settings` anahtarı; Agent RPC'sinde (gob) ve
Panel'in başlatma ve durum yanıtlarında eski sayfaların yok saydığı eklemeli
alanlar. Defter, işaret, işlem ya da kurtarma davranışı değişmedi; durum
okuması hiçbir şey başlatmaz (tek yazımı güncelleme başına bir kez yapılan
ölçüm kaydıdır). Hiçbir P0 işi kapanmadı ya da ilerlemedi.

**Ne zaman görülür.** Bir güncelleme, kendinden önce kurulu sürümün ekranında
çalışır ve plan değiştirilen Panel ile Agent'tan gelir. Bu yüzden alpha.87'den
alpha.88'e güncelleme hâlâ alpha.87'nin ekranını (alpha.86'nın sakin yeniden
başlaması ve tek bildirimi) gösterir; adımlar ilk kez alpha.88'den sonraki bir
sürüme güncellemede görülür. alpha.88'e ilk güncellemenin yeni Panel'i yeniden
başlamasını zaten ölçebilir (Agent'ı tabanı okur); böylece o sonraki güncelleme
ölçülmüş bir süre kullanır.

**Kanıt.** Go: `cmd/agent/system_update_progress_linux_test.go` (bu isteğin ve
başkalarının tabanı, yarım ve tam indirme, bir denetim örneğiyle altı belirsiz
durum, alanları taşıyan ve dışarıda bırakan RPC, okumanın dayandığı get.sh
satırlarını sabitleyen bir sözleşme testi); `cmd/panel/system_update_plan_test.go`
(her tür kanıttan plan, beklenen süre, ölçümü bir kez tutan durum yanıtı,
kanıtı olmadan ölçüm yapılmaması, başlatma yanıtının planı, bulunamayan kayıtta
plan olmaması). Web: `tests/update-steps-mounted.test.mjs` (23: çözümleme,
başlatma yanıtı, zamana dayalı çubuk, plan çizimi ve indirme ilerlemesi, kayıp
okumalar ve `PANEL_STARTING` ile yeniden başlama, gecikme yolu, yeniden
bağlanmadan "güncellendi"ye, tekrarlanmayan bildirim, EN ve TR'de bağlı liste,
küçük bildirim ve kart, adımsız bir denetim kartı); her yeni test, modüllerin ve
alanların bulunmadığı önceki kaynağa karşı başarısız olur. alpha.86'nın iki
doğrulaması kuralla birlikte değişti (pencere içinde ilk kayıp okuma; bağlam ve
köşe bildirimi bağlantısı). Tarayıcı denetimi 17. grup
(`web/tools/browser-inspect/scenarios-batch17.mjs`), dizüstü 1280 ve telefon
390, EN ve TR, açık ve koyu, her birinde 9 durum: bir kez incelendi, bir kusur
düzeltildi (durmuş çubuk), bir kez yeniden çekildi; yeniden çekimde pencereden
önceki 64 durumun hiçbirinde ürkütücü cümle yok, sonraki 8 durumun hepsinde
gecikme metni var, yatay taşma yok, kilit yeniden başlama ve doğrulama boyunca
açık.
`b63da83e0` noktasında sayılar: `npm test` 1522/1522; `npx tsc --noEmit`
temiz; `npm run build` paket bütçesiyle geçer (giriş dosyası 242,40 KiB ham,
74,24 KiB gzip); `go test ./cmd/panel/... ./internal/transport/...` 1602 test
ve 1695 alt test geçti, 6 atlandı, 0 başarısız (`cmd/panel` 1563 ve 1675);
`go test ./cmd/agent/...` 1805 test ve 2838 alt test geçti, 29 atlandı, 0
başarısız; 14 Ekim 2026 denetim girdisindeki temiz bağlama ad alanında. Go
çalıştırmaları WSL konuğu `CelikPanel-S2-Debian` içindeydi.

**Ölçülmedi.** Sahip 16 Ekim 2026'da bu sürümün gerçek sistem kaydı olmadan
yayımlanacağını bildirdi. Buradaki hiçbir şey bir QEMU konuğunda ya da kurulu
bir sunucuda ölçülmedi: Agent'ın get.sh indirme dizinini ve tabanın zamanını
okuması gerçek bir güncellemede hiç gözlenmedi; `curl -o`'nun arşivi geldikçe
son yolunda yazdığı curl'den bilinir, burada ölçülmedi; 90 saniyelik varsayılan
set16'ya dayanır (Panel en çok 32 sn yanıtsız) ve ölçülen süre güncelleyicinin
Panel'i durdurmadan önceki denetimlerini içerir; `prepare` adımı yalnız birkaç
saniye sürebilir; aynı sürümün yeniden denenmesi doğrulama sınırı bildirmez.
Sağlayıcının kendisi hâlâ bir testte bağlanmadı (IndexedDB, Web Locks, kimlik
doğrulama sinyali); bağlantısı kaynaktan ve sahte tarayıcıda denetlendi.

### Alpha.88 ve alpha.89 yayımından sonra kurulu sunucular: sahibin gözlemledikleri (2026-10-16)

*Sonra: sahibin alpha.90 ve alpha.92 güncellemelerine ilişkin bildirimi bu dosyanın sonundaki "Alpha.90, alpha.91 ve alpha.92 yayımından sonra kurulu sunucular" girdisindedir; bu girdi geçmiş olarak kalır.*

Sahip 16 Ekim 2026'da yaklaşık 09:30Z'de iki ekran görüntüsü bildirdi. Bunlar
kurulu sunucuların gözlemidir, kabul kanıtı değildir ve bu girdi için hiçbir metin
ya da ekran değiştirilmedi. D-024'e (mevcut neden, kimin işlem yapacağı, somut
sonraki eylem ve nasıl devam edileceği), D-033'e (sahibi bekleten bir ekran
beklediğini gösterir; iyi bir durum uyarı gibi çizilmez) ve bilinen-durum
kuralına karşı konur. Bu girdi, bildirilen maddeler için yukarıdaki alpha.86 ve
alpha.87 girdilerine yanıt verir; onların bildirilmeyen maddeleri bildirilmemiş
kalır.

1. **Ne oldu.** Sahip iki güncellemeyi de panelin kendi güncelleme ekranından
   başlattı. İki sunucu da önceki sürümünden **doğrudan v0.1.0-alpha.89'a**
   geçti: Frankfurt alpha.87'den, Boston çalıştırdığı sürümden (bildirilmedi;
   alpha.85 ya da sonrası). Güncelleyicinin sıra tabanı buna izin verir. Hiçbir
   sunucu alpha.88'i çalıştırmadı; yani alpha.88 yayımlandı ama hiç kurulmadı.
2. **Ekran görüntülerinin gösterdiği.** İki sunucuda da Ayarlar, CelikPanel
   güncellemeleri "Geçerli sürüm v0.1.0-alpha.89" ve "Geçerli commit
   ac36fccf4e4238a8bc4624356a478ba8dab20b34" der; kenar çubuğu "CelikPanel ·
   v0.1.0-alpha.89 · build ac36fccf4e42" der; ve "v0.1.0-alpha.89 sürümüne
   güncellendi — build ac36fccf4e42" kartı beş tamamlanmış adım sayar: güncelleme
   paketini indir; imzayı ve sağlama toplamlarını denetle; kurmadan önce sunucuyu
   denetle; yeni sürümü kur ve paneli yeniden başlat; yeni sürümü doğrula. Yani
   alpha.89 arayüzü, yeniden yüklemeden sonra tamamlanan güncellemenin
   sunucudaki adım planını çizer.
3. **Görülmeyen.** Her güncelleme önceki sürümün sayfasında çalıştığı için
   yeniden başlama sırasındaki canlı adım görünümü (her adım için bir çubuk,
   yeniden başlama tek sakin cümleli planlı bir adım) **görülmedi**. İlk kez bir
   sonraki güncellemede, alpha.89'dan görülür. Sahibin bu güncellemelerde
   gördüğü onun hakkında bir şey söylemez ve söylüyormuş gibi kaydedilmemelidir.
4. **Görülenlerde bulunan kusur (D-033, sonraki sürüm için).** Frankfurt'un
   sayfası "Bu kanalda yeni güncelleme yok." metnini bir uyarı üçgeni
   simgesiyle gösterir. Bu, iyi bir durumun uyarı simgesiyle çizilmesidir; bir
   onay gibi okunmalı, örneğin "En son sürümdesiniz", nötr ya da başarı
   simgesiyle. Sonraki sürüm için madde olarak kaydedildi; burada hiçbir şey
   değiştirilmedi.
5. **Bildirilmedi, bu yüzden kaydedilmedi.** Lisans sayfası, Agent'ın sürümü,
   Frankfurt'un kurulum son adımı, Boston'un "Bu sunucunun kurulumunu
   genişletin" seçeneği ve `postconf -n` çıktısı. Her biri "kaydedilmedi"dir;
   "çalıştı" da değildir, "başarısız" da.

### Frankfurt'un 2026-10-16 güncellemesi: yenileme zamanlayıcısının telafi çalışması ve kurtarma ekranı (2026-10-16)

Sahip, 2026-10-16'da yaklaşık 15:00Z'de Frankfurt'u (Debian 13) alpha.89'dan
alpha.90'a güncelledi (işlem `13193201ba7a3d832bb64cc6d972f8a5`). Boston
(Ubuntu) aynı güncellemeden sorunsuz geçti. Bu kayıt ne olduğunu, nedenini,
v0.1.0-alpha.92 için neyin değiştiğini ve neyin açık kaldığını yazar. D-022
(Certbot yenilemesi sahibin iş yüküdür), D-024 (şimdiki neden, kimin işlem
yapacağı, sonraki eylem, işin nasıl süreceği), D-025 (yerel hizmet sahipliği ve
kurtarma kanıtı) ve D-033 (kendiliğinden yürütülen bir şey için ürkütücü bir
görünüm yok) ile karşılaştırılır.

1. **Sahibin gördüğü.** Güncelleme son adımında "reviewed updater failed: exit
   status 1: Certbot renewal scheduler state could not be restored" satırıyla
   durdu. Sayfa kırmızı bir çarpı, "Son kaydedilen adım: kurtarma sürüyor" ve
   ham satırı gösterdi. On altı saniye sonra sunucunun otomatik kurtarması
   güncellemeyi ileri doğru tamamladı ve sayfa eski bildirim biçiminde
   "Güncelleme doğrulandı" dedi: adım görünümü yok, "Bildirimi kapat" düğmesi,
   hata onayı cümlesi ve yeniden yükleme eylemi olmayan "CelikPanel'i yeniden
   yükle" metni. alpha.90 kurulu ve çalışıyor. Ctrl+Shift+R'den sonra güncelleme
   kartı yalnız "En son sürümü kullanıyorsunuz." gösterdi: Boston'da görülen
   "v0.1.0-alpha.90 sürümüne güncellendi" kartı yoktu, çünkü o güncelleme
   kurtarma kaydı üzerinden tamamlanmıştı.
2. **Neden (kaynağın salt-okur incelemesi).** Debian'ın ve Ubuntu'nun
   `certbot.timer` birimi `OnCalendar=00,12:00`, `RandomizedDelaySec=43200` ve
   `Persistent=true` taşır. Güncelleme işlem boyunca zamanlayıcıyı durdurur ve
   sonunda yeniden açar. Arada bir çalışma zamanı kaçırıldıysa (zamanlayıcının
   damga dosyasına göre), zamanlayıcı açılır açılmaz `certbot.service`
   başlar. Zamanlayıcıyı geri yükleme (`deploy/panel-tls-snapshot.sh`) sonra
   her birimi yeniden okuyup `certbot.service`'in tam olarak `inactive`
   olmasını istiyordu; `activating` okudu ve güncelleme başarısız oldu. Saate
   göre aşağı yukarı dört beş güncellemeden biri buna denk gelir. Yerel kayıtlar
   buna hiç denk gelmedi: taze konuklar zamanlayıcıyı hiç tetiklememişti ve
   sözleşme testindeki systemctl yerine geçen işlev, zamanlayıcı açılınca
   hizmetinin başlamasını hiç taklit etmiyordu. İlgili gizli kusurlar:
   duraklatma çalışan bir yenilemeyi durduruyordu (`systemctl stop
   certbot.service`); `failed` durumdaki bir `certbot.service` her duraklatma ve
   geri yüklemeyi başarısız kılıyordu (`reset-failed` yok, doğru olarak; bu
   yüzden her kurtarma denemesi de başarısız olur ve tam güncellenmiş bir sunucu
   "kurtarma gerekiyor" durumunda kalırdı); `certbot.service` `failed` iken
   başlayan bir güncelleme TLS kaydında duruyordu.
3. **alpha.92'nin güncelleyicide değiştirdiği.** Yenileme hizmetleri güncelleme
   tarafından asla durdurulmaz, başlatılmaz ya da sıfırlanmaz. Duraklatma
   zamanlayıcıları durdurur, sonra çalışan bir yenilemenin bitmesini salt-okur
   olarak ve hizmet başına en çok 180 saniye bekler; başarısız son çalışma
   sahibin sonucu olarak kabul edilir. Geri yükleme zamanlayıcılara yükleme,
   etkinleştirme ve etkinlik durumlarını geri verir ve tanımlarını denetler;
   hizmetler yalnız etkinleştirme durumlarını geri alır ve yükleme ile
   etkinleştirmeden denetlenir. Zamanlayıcının başlattığı bir yenileme
   (çalışıyor, bitti ya da başarısız oldu) sahibin yenilemesidir, güncelleme
   hatası değildir; güncellemenin günlüğü, hizmetin zamanlayıcı açılmadan önceki
   ve sonraki çalışma kimliğinden hangisinin olduğunu yazar. TLS kaydı başarısız
   bir yenileme hizmetini kabul eder ve "çalışmıyor" olarak kaydeder. Anlık
   görüntü biçimi değişmedi.
4. **Sayfanın şimdi söylediği (alpha.92'den itibaren).** İleri yöndeki
   zamanlayıcı adımının kendi hata kodu var: `update_finishing_scheduler`.
   Kurtarma işleme sahipken sayfa izlemeyi sürdürür: başlık **"Güncelleme
   tamamlanıyor"**, metin "{version} kuruldu ve çalışıyor. Son adım olan
   otomatik sertifika yenilemeyi yeniden açma ilk denemede doğrulanmadı. Sunucu
   bu adımı kendiliğinden yineliyor. Yapmanız gereken bir şey yok; bu sayfa
   kendiliğinden güncellenir.", beş adım ve sonuncusunda **"Kendiliğinden
   yineleniyor (deneme 1/3)"**, kırmızı işaret yok, kapatma düğmesi yok;
   sunucunun satırı kapalı bir "Ayrıntılar" bölümünün içinde. Kurtarma
   güncellemeyi doğruladığında sayfa ve güncelleme kartı **"{version} sürümüne
   güncellendi"** der; yapı satırı, tamamlanmış beş adım, tek bir sakin satır
   "Bir adım kendiliğinden yinelendi; yapmanız gereken bir şey yok." ve bir
   yeniden yükleme düğmesi görünür. Kırmızı yalnız `recovery_required`,
   deneme sınırında duraklamış bir kurtarma ya da iki dakikayı geçip hâlâ
   okunamayan bir sonuç için kalır; doğrulanmış önceki sürüme dönüş uyarı
   rengiyle, salt-okur ön denetimde durma nötr çizilir. Güncelleme planı eski
   sayfaların yok saydığı ek bir adım durumu kazanır: `retrying`. Kurtarma
   aracının durum metni (`cmd/recovery`) aynısını EN ve TR söyler. Karttaki,
   penceredeki ve kenar çubuğundaki yapı satırı artık göründüğü gibi kopyalanır
   ("build 1743ac69edb0"); tam commit başlıkta ve ekran okuyucular için kalır.
5. **Kim işlem yapar, iş nasıl sürer.** Sunucu adımı yinelerken sahipten bir
   şey istenmez. Sahip yalnız duraklamada (bütün otomatik denemeler bittiğinde)
   işlem yapar; kurtarma günlüğü komutu sayfada gösterilir.
6. **Testler.** Yerel birimlere benzeyen bir systemctl yerine geçen işlevle
   (`deploy/test-fixture-certbot-renewal.sh`) sözleşme testleri: zamanlayıcı
   açılınca yenilemesinin başlaması (activating, active, bitti, başarısız),
   güncellemeden önce başarısız olmuş yenileme, kayıt ve duraklatma sırasında
   çalışan yenileme (beklenir, asla durdurulmaz; sınır aşılınca reddedilir),
   sahibin zamanlayıcı değişikliğinin hâlâ reddedilmesi; kurtarma
   çalıştırıcısının gerçek yardımcılarla geri yüklemesi. Negatif kontroller:
   önceki yardımcı Frankfurt'un satırını yeniden üretir ("scheduler is not in a
   stable state for certbot.service (rc=3): activating"); hizmeti durduran bir
   duraklatma ve başarısız hizmeti reddeden bir kayıt ayrı ayrı başarısız olur.
   Go: her kurtarma kaydı için planın `retrying` durumu, tipli kodun kabuk
   yayımlayıcısından okuyucuya geçişi, sahip metni. Web: gerçek güncelleme
   sağlayıcısı bağlanarak (kurtarma sürüyor, sonra başarılı, sonra duraklamış
   kontrol) ve önceki bileşene karşı negatif kontrolle; kartın tekrar satırı ve
   temiz kopyalanan yapı satırı.
7. **Yerel kayıt set19.** [set19](../deploy/e2e/release-recovery/evidence/set19-20261016/README.md): Debian 13'te dört laboratuvar (QEMU/KVM, test lisanslı yapılar, dışa giden 443 reddedildi, laboratuvarın Certbot birimlerindeki değişiklikleri kaydedildi); gerçek başsız Chrome'da sahibin alpha.90'dan bu daldan yapılmış bir adaya güncellemesi. `certbot.timer` güncelleme onu yeniden açtığında telafi edecek biçimde hazırlanınca (c koşusu) `certbot.service` güncellemenin son adımında 17:07:37Z'de başladı ve güncelleme iki saniye sonra `previous_failure=none` ile `update_verified` bitti (hata yok, kurtarma yok). `certbot.service` güncellemeden önce başarısızken ve zamanlayıcı açılışında yine başarısız olunca (failed hücresi) güncelleme aynı biçimde bitti ve hizmet başarısız kaldı. alpha.90'ın sayfası adımları ve "v0.1.0-alpha.92 sürümüne güncellendi" metnini hiçbir uyarı ve kırmızı olmadan çizdi; yeniden yüklemeden sonra adayın kartı yapı satırını tam olarak `build 16cbfc877bd4` olarak kopyaladı. Koşular arasında iki düzenek bulgusu düzeltildi (laboratuvar hazırlığı güncelleme öncesi durum okunmadan önce yapılmalı; birkaç dakika önce açılmış bir konukta zamanlayıcının rastgele gecikmesi telafiyi saatlerce ileri itiyor, bu yüzden laboratuvar onu kayıtlı bir drop-in ile kaldırdı). Sakin "Güncelleme tamamlanıyor" görünümü orada çizilmedi, çünkü düzeltilmiş güncelleyiciyle adım başarısız olmadı; bağlı web testlerine dayanır.
8. **Açık kalanlar.** Sakin görünümü güncelleme sırasında çalışan sürümün
   sayfası çizer; bu yüzden ilk kez bir sunucu alpha.92'**den** güncellenirken
   görülür. alpha.90 ya da alpha.91'den alpha.92'ye güncellemeyi eski sayfa
   çizer (düzeltilmiş güncelleyiciyle bu adımın hatasına ulaşmaması beklenir).
   Frankfurt güncellemesinin kaydı kapatılmış bir tarayıcı onun için
   "güncellendi" kartı tutmaz. P0.1-P0.5 **kısmi** kalır; burada hiçbir P0 işi
   kapanmaz ya da ilerlemez.

### Alpha.90, alpha.91 ve alpha.92 yayımından sonra kurulu sunucular: sahibin gözlemledikleri (2026-10-16)

Sahip 16 Ekim 2026'da iki güncellemenin ekran görüntülerini bildirdi: iki
sunucuda alpha.89'dan alpha.90'a ve iki sunucuda alpha.90'dan alpha.92'ye
(yaklaşık 19:10Z). Bunlar kurulu sunucuların gözlemidir, kabul kanıtı değildir
ve bu girdi için hiçbir metin ya da ekran değiştirilmedi. D-024'e (mevcut neden,
kimin işlem yapacağı, somut sonraki eylem ve nasıl devam edileceği), D-033'e
(sahibi bekleten bir ekran beklediğini gösterir; iyi bir durum uyarı gibi
çizilmez) ve bilinen-durum kuralına karşı konur. Bu girdi, bildirilen maddeler
için yukarıdaki alpha.88 ve alpha.89 girdisine yanıt verir; onun bildirilmeyen
maddeleri, aşağıda anılmadıkça bildirilmemiş kalır.

1. **Ne oldu.** Sahip her güncellemeyi panelin kendi güncelleme ekranından
   başlattı. İki sunucu da önce alpha.89'dan alpha.90'a, sonra alpha.90'dan
   alpha.92'ye geçti. Hiçbir sunucu alpha.91'i çalıştırmadı: etiketlendi ama
   indirme portalına bilerek konmadı, çünkü aşağıdaki Frankfurt güncellemesi
   paylaştığı güncelleyici kusurunu gösterdi.
2. **Alpha.89'dan alpha.90'a, Boston.** Temiz bir güncelleme: "v0.1.0-alpha.90
   sürümüne güncellendi" kartı, build `1743ac69edb0`, beş adım tamam;
   "Güncellemeyi kontrol et"ten sonra yeşil "En son sürümü kullanıyorsunuz." Bu,
   bu sürümün yaptığı D-033 düzeltmesidir, bir sunucuda görüldü. Sahibin kartı
   kopyalaması yapı satırını "build 1743ac69edb01743ac69edb0e5723…" olarak
   yapıştırdı: kısa ve tam kimlik birbirine yapışık (alpha.92'de düzeltildi; bir
   sunucuda yeniden denetlenmedi).
3. **Alpha.89'dan alpha.90'a, Frankfurt.** T+01:23'te sayfa kırmızı çarpı,
   "Son kaydedilen adım: kurtarma sürüyor" ve sunucunun ham İngilizce satırı
   "reviewed updater failed: exit status 1: Certbot renewal scheduler state
   could not be restored" gösterdi; T+01:39'da aynı işlem için "Güncelleme
   doğrulandı". 16 saniye boyunca sayfa "başarısız" derken sunucu güncellemeyi
   kendisi bitiriyordu ve bildirildiği kadarıyla sayfadaki hiçbir şey sahibe işlem gerekmediğini
   söylemedi.
   alpha.92'nin değiştirdiği budur: güncelleme sahibin yenileme çalışmasına hiç
   dokunmaz, kurtarma işlemi sahiplenirken sayfa sakin bir "Güncelleme
   tamamlanıyor" görünümü tutar ve kurtarmayla gelen başarıyı "güncellendi"
   olarak çizer. Bu görünümü çalışan sürümün sayfası çizer; bu yüzden ilk kez bir
   sunucu alpha.92'**den** güncellenirken görülür. İki gözlem burada açık ve
   açıklanmamış kalır: tarayıcı, sahip Ctrl+Shift+R'ye basana kadar alpha.89
   arayüzünü korudu (kenar çubuğu alpha.89, "Geçerli sürüm" alpha.90 yazıyordu;
   eski uyarı üçgenli satır da oradaydı) ve yeniden yüklemeden sonra sayfa "En
   son sürümü kullanıyorsunuz." dedi ama güncelleme kurtarma kaydı üzerinden
   bittiği için "güncellendi" kartı göstermedi. Sunucudan farklı bir sürüm
   gösteren ve bunun hakkında tek cümle söylemeyen bir sayfa, D-024 uyarınca
   sonraki bir sürüm için maddedir; burada bunun için hiçbir şey değiştirilmedi.
4. **Alpha.90'dan alpha.92'ye, iki sunucu.** Ayarlar, CelikPanel güncellemeleri
   "Geçerli sürüm v0.1.0-alpha.92" ve "Geçerli commit
   961f2cb2fcaeb48c08fc58828d15fe0b231e1e1a" der; kenar çubuğu "CelikPanel ·
   v0.1.0-alpha.92 · build 961f2cb2fcae" der; ve "v0.1.0-alpha.92 sürümüne
   güncellendi — build 961f2cb2fcae" kartı beş tamamlanmış adım sayar.
   Frankfurt'ta da: bu kez hata yok, kurtarma yok. Her sunucuda bir güncellemedir;
   Frankfurt'un güncellemesi sırasında bir telafi yenilemesinin başlayıp
   başlamadığı bildirilmedi, bu yüzden yenileme düzeltmesinin kabulü değildir.
5. **Görülmeyen.** İki güncelleme sırasındaki canlı adım görünümü (alpha.89'un
   ve alpha.90'ın sayfasının çizdiği) bir ekran görüntüsüyle bildirilmedi; sahibin
   gördüğü onun hakkında bir şey söylemez ve söylüyormuş gibi kaydedilmemelidir.
6. **Bildirilmedi, bu yüzden kaydedilmedi.** Frankfurt'un Alan adları'ndaki
   "Altyapı bölgesi" satırı, Boston'un eş sunucu kaydıyla posta genişletmesi
   (alpha.91'in işi, alpha.92 ile teslim), lisans sayfası, Agent'ın sürümü ve
   `postconf -n` çıktısı. Her biri "kaydedilmedi"dir; "çalıştı" da değildir,
   "başarısız" da.

### alpha.92'deki kurulu sunucular: altı küçük düzeltme (2026-10-16)

Sahip 2026-10-16'da v0.1.0-alpha.92 çalıştıran iki kurulu sunucunun ekran
görüntülerini gönderdi ve her düzeltmeye aynı gün karar verdi. Bunlar kurulu
sunuculardaki gözlemlerdir, kabul kanıtı değildir. Her biri D-024 (mevcut neden,
kimin işlem yapacağı, sonraki eylem), D-032 (panel okuyabildiğini kendisi okur)
ve D-033 (iyi bir durum uyarı gibi çizilmez) ile karşılaştırıldı. Düzeltmeler
v0.1.0-alpha.93 için kaynaktadır; kurulu bir sunucuda hiçbir şey değiştirilmedi.

1. **Posta doğrulanmışken Temel Posta Onar istiyordu (Frankfurt).** Bileşenler
   sayfasındaki Temel Posta kartı sarı renkte "Bileşenler çalışıyor. TLS, kimlik
   doğrulamalı gönderim ve posta profilinin tamamını doğrulayıp uzlaştırmak için
   Onar işlemini çalıştırın." diyordu; oysa kurulum Webmail ile Spam
   Korumalı Posta'yı kurup uzlaştırmıştı ve Pano postayı Hazır gösteriyordu. İki
   büyük profil de Postfix ile Dovecot'u içerir ve aynı posta yığını, posta TLS
   ve kimlikli gönderim uzlaştırmasını yapar. **Düzeltme:** tamamlanmış bir
   profil, onun bütün bileşenlerini içeren başka bir profil aynı taramada
   doğrulanmışsa doğrulanmış sayılır. Başka hiçbir kural gevşemez: yalnız
   bileşen durumu yine kanıt değildir, bu taramada hazır olmayan büyük profil
   sayılmaz ve kendi son denemesi süren ya da başarısız olan profil kendi
   durumunu ve uyarısını korur. Sayfanın profil çözücüsü, kendi denemesi "yok"
   olan doğrulanmış profili kabul eder. **Kim işlem yapar:** kimse; kart
   güncellemeden sonra kendiliğinden sakinleşir.
2. **"Web postayı onar" uyarı gibi çiziliyordu (iki sunucu).** Kurulu
   Roundcube'un yanındaki düğme her sunucuda sarı kenarlı ve sarı zeminliydi.
   **Düzeltme:** Yönet gibi, olağan bir ikincil eylem olarak çizilir; yalnız
   Webmail profili bir webmail sorunu bildirdiğinde (`webmail_unverified`,
   `roundcube_not_ready`) sarıdır. Satırdaki onarım simgesine de bakıldı: yalnız
   durmuş bir hizmette görünür, orada sarı doğrudur; değiştirilmedi.
3. **Panoda teknik dil (Frankfurt).** Posta paketleri kartı "En az bir posta
   profilinin taze bileşen taraması ve tamamlanmış uzlaştırması var." diyordu.
   **Düzeltme:** "Posta bu sunucuda kurulu ve doğrulanmış." / "Mail is installed
   and verified on this server." Anlam değişmedi.
4. **Hiç posta bileşeni yokken "Kısmen kurulu" (Boston).** Yalnız Nginx
   kuruluydu ve Posta paketleri kartı "Webmail: Bazı bileşenler zaten kurulu…"
   ile "Kısmen kurulu" diyordu. **Düzeltme:** bir posta profili yalnız posta
   bileşenleriyle (Postfix, Dovecot, Rspamd, Roundcube) kurulu sayılır. Yalnız
   web sunucusu parçaları varken "kurulu değil"dir: Pano kartı nötr tonda
   "Kurulu değil" / "Not installed" der; Bileşenler'deki Webmail kartı "Bazı
   bileşenler zaten kurulu…" notunu soluk tonda ve Kur eylemiyle tutar. Tek bir
   posta bileşeni profili yine "Devam et" ile kısmen kurulu yapar.
5. **Son etkinlikte ham profil kimlikleri (iki sunucu).** "admin prepared
   protected-mail during setup", "admin prepared webmail during setup".
   **Düzeltme:** kurulumun hazırladığı posta profili adıyla söylenir: "kurulum
   sırasında Spam Korumalı Posta profilini hazırladı" / "prepared Spam-Protected
   Mail during setup". Bileşenler kendi cümlesini korur.
6. **"1 items total" (Alan adları).** **Düzeltme:** sayılar çoğul kuralına
   uyar: "1 item" / "{n} items"; Türkçede sayıdan sonra çoğul eki gelmez: "1
   öğe" / "{n} öğe". Bileşenler, Veritabanları, DNS kayıtları, posta hesapları,
   ekip üyeleri, kullanıcılar ve planlardaki aynı satır da buna uyar.

**Testler.** Go: dört karşı denetimle (makbuz yok, doğrulanmamış makbuz, Temel
Posta'nın süren ya da başarısız kendi denemesi) üst küme kanıtı, taramada hazır
olmayan büyük profil ve tek yönlü ilişki; denetim olarak Roundcube ve Postfix ile
yalnız web bileşenleri ve her profil bileşeninin posta bileşeni ya da ortak web
parçası olduğunu tutan koruma. Web: süren ve başarısız denetimleriyle çözücü;
tek başına ve bağlanmış Bileşenler sayfasında bağlanan Web postayı onar düğmesi
(nötr, sonra her webmail kodu için sarı); Pano sözcükleri ve durumları; denetim
olarak bir bileşen ve bilinmeyen bir kimlikle kurulum denetim cümleleri; her
çağrı yerinde çoğul anahtarları. **Açık:** düzeltmeler sahip alpha.93'e panelin
kendi güncelleme ekranından geçtikten sonra görülür; kurulu bir sunucuda hiçbir
şey ölçülmedi; P0.1-P0.5 **kısmi** kalır.

### Alpha.93 yayımından sonra kurulu sunucular: henüz gözlem yok (2026-10-16)

v0.1.0-alpha.93 16 Ekim 2026'da yayımlandı (sürüm 22:04:09Z'de, ardından indirme
portalı). Bu yazılırken Boston ve Frankfurt hâlâ alpha.92'deydi ve sahip
ikisini de güncellememişti; o güncellemeyi yalnız sahip, panelin kendi güncelleme
ekranından başlatır. Bu yüzden kaydedilecek sahip gözlemi **yoktur**: yukarıdaki
"alpha.92'deki kurulu sunucular: altı küçük düzeltme" girdisindeki altı düzeltme
yayımlanan sürümdedir ama bir kurulu sunucuda görülmedi; bu girdi için hiçbir
metin ya da ekran değiştirilmedi. Sakin "Güncelleme tamamlanıyor" görünümü
(D-024, D-033) de ilk kez alpha.92'den yapılacak ilk güncellemede görülebilir.
Sahip bildirene kadar hiçbir şey "çalıştı" ya da "başarısız" değildir.
P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya da ilerletmez.

### Hazır paketler: bir bileşen grubunu birer birer kurmak (D-034, 17 Ekim 2026)

Hazır paket (D-034), katalogdaki bileşenlerin üzerinde bir kısayoldur ve bir
Bileşenler kategorisinin başında tek satır olarak gösterilir. v0.1.0-alpha.94
adayı için kaynakta; kurulu bir sunucuda hiçbir şey çalıştırılmadı.

**Sahibin gördüğü ve kimin işlem yaptığı.**

- **Sunuldu.** Şerit paketleri adıyla söyler; birini seçmek neyi kuracağını,
  hangi parçaların zaten kurulu olup korunacağını ve rolü zaten dolu olduğu için
  hangilerinin gerekmediğini söyler (Apache altında bir eklenti Nginx'e gerek
  duymaz). Sahip işlem yapar: Kur….
- **Bir posta paketi** mevcut posta kurulum penceresini açar (sunucu adı, DNS
  bildirimleri, hazırlanmış sunucuda kurulum yolu). Bu pencerenin ve posta profili
  işleminin söylediği her şey değişmeden geçerlidir. DNS kimliği hazır olmadan
  önce e-posta şeridi tek satır söyler (ikincil bir DNS sunucusunda kaydın nerede
  oluşturulduğu) ve posta kurulumu sunmaz; kurulu bir posta paketi onun yanında
  görünür kalır.
- **Bir veritabanı ya da web paketi** bir kez sorar; nelerin kurulacağını, nelerin
  zaten kurulu olduğunu ve nelerin gerekmediğini sıralar, nasıl çalıştığını
  söyler. Sonra panel işlem yapar: Panel'in sırasıyla, eksik her bileşen için tek
  bir olağan bileşen kurulumu. İşlem ekranı adımı adıyla söyler ("PHP-FPM (2/3,
  phpMyAdmin web aracı)") ve şerit hareket eden bir çubukla "2/3 · PHP-FPM
  kuruluyor" der (D-033). Çalışırken kimsenin bir şey yapması gerekmez.
- **Birer birer, yalnız kendi işlemi.** Sonraki kurulum, ancak önceki işlem, yani
  bu adımın kendi bileşen kurulumu bittikten ve işlem izleyici bileşenleri yeniden
  okuduktan sonra gönderilir; sunucuda tek etkin işlem bulunur. Bir yoklama asla
  kurulum göndermez. Her adımdan önce sayfa değişiklik kapısını yeniden okur
  (doğrulanmamış bir sayfa durumu, değişikliğe hazır olmayan bir ana makine).
- **Durduğunda** şerit ne kadar ilerlediğini ve nedenini söyler ve Devam et sunar;
  bu yalnız hâlâ eksik olanı kurar:
  - başarısız bir bileşen: kendi yönlendirmesi (D-024), satırından yapılan bir
    kurulumdaki gibi, işlem ekranında gösterilir; kurulu hiçbir şey kaldırılmaz;
  - bu adımın yerine başka bir işlem (başka yerde başlatılmış) çalıştı: "Bu
    sunucuda başka bir işlem sürüyor; o bitince devam edin.";
  - değişiklikler duraklatıldı (neden sayfanın en üstündedir): yeniden izin
    verildiğinde devam edin;
  - kurulum başlatılmadı: bildirim nedenini söyler.
- **Nasıl sürer.** Devam et sayfada yaşar. Yeniden yüklemeden sonra hiçbir şey
  kendiliğinden sürmez: paket yeniden sunulur ve Kur yalnız eksik parçaları kurar
  (bir veritabanı ya da web paketi asla "kısmi" değildir).
- **Kurulu.** Yeşil bir onayla "… kurulu ve doğrulandı", ya da gri renkle
  "kurulu, doğrulanmadı". Bir posta paketinde eylem Onar'dır (doğrulandığında bir
  metin bağlantısı, doğrulanmadığında bir düğme): posta penceresini açar; pencere,
  Onar'ın eksik olanı tamamladığını ve kurulumu doğruladığını, kurulu hiçbir
  şeyin kaldırılmadığını söyler; bir posta kurulumunun salt okunur doğrulaması
  yoktur. Bir veritabanı ya da web paketinde Doğrula bileşenleri yeniden okur,
  hiçbir şeyi değiştirmez ve değişiklikler tutulurken de kullanılabilir kalır;
  durmuş bir bileşen satırında kendi kırmızı "Durdu" ifadesini gösterir.
- **Nedenler yeniden söylenir.** Bir posta paketinin son başarısız denemesi
  (Panel'in hatasıyla), süren bir deneme ya da Panel'in uyarısı (webmail henüz
  doğrulanmadı, doğrulamak için Onar, zaten var olan parçalar, hazır olmayan bir
  webmail çalışma ortamı; sonuncusu Kehribar Mürekkep ile) şeritte altında
  söylenir; başarısız ya da süren bir posta denemesi ayrıca Pano'nun Hazır
  paketler kartının bir satırıdır.
- **Engelli.** Neden gri renkle, düğme olmadan: çakışan bir bileşen, paketin
  dışında kalan bir önkoşul ya da bu platformda sunulmayan bir bileşen (bir
  eklenti tek başına engellenir, ana paketi asla).
- **Bilinmiyor.** Taze bir bileşen denetimi yokken şerit hiçbir şey iddia etmez:
  bileşenler denetlendikten sonra paketlerin gösterileceğini söyler ve Bileşenler
  sayfası bunu kendiliğinden denetler (D-032). Pano kartı "henüz denetlenmedi"
  (denetimle birlikte), "denetleniyor", "bir değişiklik tarafından tutuluyor",
  "denetlenemedi" ya da "son 5 dakikada denetlenmedi" der; her biri kendi
  sözleriyle.

**Testler.** Go: kayıt; boş bir sunucuda, Boston benzeri ve Frankfurt benzeri
taramalarda her paketin durumları; kanıtsız bir posta paketi için Onar; durmuş
bir bileşen; parçaları mevcut bir bileşen paketi sunulur, asla kısmi değildir;
bir eklenti için web sunucusu rolünü dolduran Apache; pacman'de sunulmayan bir
eklenti; DNS reddinin yanındaki kurulu bir posta paketi; yük, doldurma
noktalarında. Posta profili görünümü testleri değişmeden geçer; engelleme ve
hazırlık denetimleri ortak yardımcılara taşındı ve eski kartların ön yüz kaynak
sözleşmesi şerit için yeniden yazıldı (istemcinin DNS kapısı korunarak). Web:
çözücünün yola göre kapalı durumları ve eylemleri, şeridin iki sunucudaki
seçimleri, yeniden söylenen nedenler ve bağlanmış testler: üç durum, posta için
Onar ve salt okunur bir Doğrula, Apache ayrımı, kurulu görünüm ve bir yedek işlem
izleyici üzerinden sıra (birer birer, taze tarama olmadan adım yok, bir hata,
adımın olmayan bir işlem, kapalı bir kapı, yeniden yüklemeden sonra devam yok).
**Açık:** kurulu bir sunucuda hiçbir şey ölçülmedi; sıra gerçek bir Agent'a karşı
çalışmadı; P0.1-P0.5 **kısmi** kalır.

### Alpha.94 yayımından sonra kurulu sunucular: henüz gözlem yok (2026-10-17)

v0.1.0-alpha.94 17 Ekim 2026'da yayımlandı (sürüm 00:30:13Z'de, ardından indirme
portalı yaklaşık 00:48Z'de). Bu yazılırken Boston ve Frankfurt hâlâ alpha.92'deydi;
sahip ikisini de güncellememişti ve alpha.93'e güncellediğini de bildirmemişti.
O güncellemeyi yalnız sahip, panelin kendi güncelleme ekranından başlatır. Bu
yüzden kaydedilecek sahip gözlemi **yoktur**: yukarıdaki hazır paketler
yayımlanan sürümdedir ama bir kurulu sunucuda görülmedi; bu girdi için hiçbir
metin ya da ekran değiştirilmedi. İncelemede bulunan üç küçük iş sonraki bir
sürüme açık kalır: bir paketin kurulum adımları arasındaki kapı, durumun
doğrulanamadığını bildiren bir işareti bir çizim boyunca kaçırabilir (sunucu yine
taze okunur ve reddetmesi gerekeni reddeder); Doğrula bir kurulum sürerken
basılabilir ve "meşgul" reddi alır; şerit, henüz hiçbir şey gönderilmeden kısa
süre "kuruluyor" der. Sahip bildirene kadar hiçbir şey "çalıştı" ya da
"başarısız" değildir. P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya
da ilerletmez.

### Alpha.94'teki kurulu sunucular: her sunucuda aynı paket listesi (D-034 değişikliği, 2026-10-17)

Sahip, alpha.94 güncellemesinden sonra Boston ve Frankfurt'ta Bileşenler ve
Pano'ya baktı ve "ok. sorunları tekrar değerlendir ve düzelt" dedi. Aşağıdaki
gözlemler, sürümü hazırlayanın anladığı kadarıyla sahibin sözlerinden ve
ekranlarından gelir; burada dosya olarak saklanmaz ve kurulu bir sunucuda hiçbir
şey çalıştırılmadı. v0.1.0-alpha.95 adayı için kaynakta. Bu girdi, yukarıdaki
"henüz gözlem yok" girdisinin yerini alır.

**Sahibin bildirdikleri.**

- **İki sunucu, iki liste.** Boston'da MariaDB paketi kurulabilir olduğu halde
  gösterilmiyordu ve Pano onu yine de sayıyordu ("5 paket daha kurulabilir"); görünen
  phpPgAdmin eklentisini ise saymıyordu. Temel Posta Boston'da bir çipti,
  Frankfurt'ta yoktu. Nedeni alpha.94'ün "kurulu satır ve en çok bir öneri daha"
  kuralıydı; kardeş paketleri gizliyordu. Kural, sahibin değil sürümü hazırlayanın
  hatasıydı ve geri çekildi.
- **Satır eylemleri ve sütunlar.** Durdur, onay kutusu gibi okunan boş bir kareydi;
  yeniden başlat, durdur ve sil tek bir aile gibi görünmüyordu; masaüstü sürüm
  sütunu çizgiler gösteriyordu; bir önkoşul rozetinde "PHP-FPM" tire yerinden
  bölünüyordu; "Webmail'i onar", sorun bildirmeyen bir Roundcube satırında duruyordu.
- **Boston'da Roundcube kalıntıları**; satırda onları temizleyecek bir şey yoktu.
- **Sayılar.** Kenar çubuğu sayıları dolu hapladı; Pano Frankfurt'ta "Alan adları 0"
  diyordu, oysa Alan adları sayfası altyapı DNS bölgesini listeliyor.

**Bu aday neyi değiştirir ve kim işlem yapar.**

- **Şerit.** Her Bileşenler kategorisi, her sunucuda aynı paketleri aynı sırayla
  gösterir; yalnız her çipin durumu değişir (sözle ve biçimle, asla yalnız renkle):
  - onay işareti ve ad: kurulu ve doğrulandı (yapılacak bir şey yok);
  - "Temel Posta · içinde": doğrulanmış bir posta paketi onu içerir ve içerilen
    paketin kendisi de kurulu ve doğrulanmıştır, kendi başarısız ya da süren bir
    denemesi yoktur (yapılacak bir şey yok; aksi halde nedeniyle "doğrulanmadı"
    der);
  - gri nokta ve "doğrulanmadı": sahip çipi açar ve Onar (posta) ya da Doğrula
    (bileşenler) seçer;
  - çerçeveli "Ad · Kur" ya da eklentilerde "· Ekle": sahip işlem yapar;
  - "n/m bileşen kurulu · Devam et": bir posta denemesi kısmen yapıldı; sahip devam
    eder. "Kur" diyen bir posta çipi (kurulu bir Webmail'in yanında Spam Korumalı
    Posta; Panel onu yalnız parçalar paylaşıldığı için kısmi sayar) posta penceresini
    "devam et" değil, kurulum biçiminde açar;
  - kısa bir nedenle soluk metin ("phpMyAdmin · MariaDB gerekli"), sessiz bir
    düğmede: basınca (klavye ya da dokunmayla) tam neden çiplerin altındaki bir
    satırda görünür (ipucu kalır ama tek yol değildir); sahip önce nedenin adını
    verdiğini kurar; o çipte başka bir şey yapılamaz;
  - çiplerin altında, nedeniyle yalnız başarısız ya da süren denemeler ve
    doğrulanmamış ya da kısmen kurulu çiplerdeki tipli uyarılar (asla "bazı parçalar
    zaten var" notu);
  - eski bir tarama tek soluk satırdır ve Bileşenler sayfası kendiliğinden denetler
    (D-032).
- **Pano kartı** tek bir özet satırdır ("7 kurulu ve doğrulandı · 1 kurulabilir"),
  sonra yalnız sorun satırları, sonra "Bileşenler'de aç". Çiplerin çizildiği gibi
  sayar: eklentiler dahil kaydın her girdisi; "kurulabilir" kurulabilir ya da kısmi
  demektir, engelli sayılmaz; "içinde" kurulu ve doğrulanmış sayılır, ama kendi son
  denemesi başarısız olan ya da süren bir paket asla kurulu ve doğrulanmış sayılmaz
  ve doğrulanmamış olup ayrıca böyle bir denemesi olan paket, nedenle tek satırdır.
  Hiç denetlenmedi, denetleniyor, tutuluyor, denetlenemedi ve yakın zamanda değil
  cümleleri değişmedi. Hiçbir şey kurmaz ve bir yoklama asla değişiklik başlatmaz.
- **Bir veritabanı ya da web paketini kurmak.** Sıranın anlamı değişmedi (birer
  birer olağan bileşen kurulumu, her biri ancak öncekinin, yani bu adımın kendisinin
  taze taramayla bitmesinden sonra; ilk hata, başka bir işlem ya da kapalı bir kapı
  durdurur; Devam et yalnız eksik olanı kurar; yeniden yüklemeden sonra hiçbir şey
  kendiliğinden sürmez). Yeni ifade: sayfa değişiklik kapısını okurken ve kurulum
  isteği henüz kabul edilmemişken çip "X kurulmadan önce sunucu denetleniyor…" der;
  istek kabul edildikten sonra hareket eden bir göstergeyle "2/3 · X kuruluyor" der.
  Çalışırken kimsenin bir şey yapması gerekmez ve diğer çipler devre dışıdır.
  Adımlar arasındaki kapı, doğrulanmamış durum bayrağını değiştiği anda ayarlanan
  bir referans üzerinden (hazırlık okumasından önce ve sonra) okur; adımlar arasında
  değişen bir bayrak kaçırılmaz.
- **Bir bileşen paketinin Doğrula'sı** yalnız okur. Bir bileşen işlemi sürerken
  (izleyici kilitli, bir paket sırası etkin ya da ana makine `panel_operation_active`
  veya `agent_mutation_active` bildiriyor) nedeni gösterilerek tutulur ("Bu
  sunucuda bir bileşen işlemi sürüyor; o bitince doğrulayın."). Sahip işlemin bitmesini
  bekler ve Doğrula'ya yeniden basar. Değişiklikler başka nedenlerle tutulurken
  kullanılabilir kalır, çünkü hiçbir şeyi değiştirmez: `host_lock_busy` ve
  `package_manager_active` durumunda da, çünkü yeniden tarama ucu yalnız çalışan bir
  sunucu kurulumunda, etkin bir hizmet işleminde ya da etkin bir Agent
  değişikliğinde reddeder.
- **Bir posta paketinin Onar'ı** kurulu çipin penceresindedir (eksik olanı tamamlar
  ve kurulumu doğrular; kurulu hiçbir şey kaldırılmaz). Şeritte Onar bağlantısı
  yoktur. Roundcube'un "Webmail'i onar" düğmesi, bileşen satırında yalnız sunucu bir
  webmail sorunu bildirdiğinde durur.
- **Roundcube kalıntıları.** Roundcube satırında soluk bir not ("Önceki bir
  Roundcube kurulumu tamamlanmadı; dosyaları bu sunucuda kalmış olabilir." ya da
  "… kaldırması tamamlanmadı; …") ve nötr ikincil bir "Kalıntıları temizle…"
  düğmesi yalnız Panel'in kendi kaydı yarım kalmış bir Roundcube kurulumu ya da
  kaldırması gösterdiğinde durur (Panel denetim kaydındaki en yeni Roundcube kurulum
  ya da kaldırma girdisi başarısız bir kurulum ya da kısmi ya da başarısız bir
  kaldırmadır; ek yük alanı `webmail_cleanup` ile gönderilir) ya da webmail
  profilinin son denemesi başarısız olmuştur. Sonraki temiz bir kurulum ya da
  kaldırma sunumu bitirir; kayıt yoksa satır bir şey söylemez (Boston'da böyle bir
  kayıt yoktur, bu yüzden satırında kalıntı sunumu görünmez). Roundcube'un kendi
  bileşen sayfasında aynı onayı Bileşenler sayfasında açan
  (`/components?cleanup=roundcube`) bir "Kalıntıları temizle…" bağlantısı her zaman
  vardır. Panel dosyaların diskte gerçekten kalıp kalmadığını hâlâ göremez; kendi
  kaydına dayanır. Sahip karar verir; onay penceresi Agent'ın tam olarak neyi sildiğini sıralar:
  `/var/lib/celikpanel-webmail` (Roundcube dosyaları, kendi ayarları ve adres defteri
  veritabanı), `/var/lib/.celikpanel-webmail.stage`,
  `/var/lib/.celikpanel-webmail.retired*`,
  `/var/lib/..celikpanel-webmail.stage.retired*` (yarım kalan kurulum ya da
  kaldırmadan kalan kopyalar), `/etc/nginx/conf.d/celikpanel-webmail.conf` (sonra
  Nginx yeniden yüklenir) ve `/run/celikpanel-webmail.sock`; ayrıca posta kutularına
  ve Maildir verisine, diğer sitelere, Nginx'e, PHP-FPM'e ve paketlere dokunulmadığını
  söyler. Tehlike biçimi yalnız pencerenin onay düğmesinde kalır. Bir web testi,
  sıralanan yolları Agent'ın sabitleriyle eşit tutar.
- **Sürümler.** Bir sürüm yalnız tarama onu bildiği yerde (PHP-FPM, Node.js)
  açıklamanın altında küçük tek aralıklı metin olarak gösterilir. Çizgilerden oluşan
  masaüstü sütunu gitti. Bu bir çözüm değil, bir sınırdır: aşağıdaki açık işe bakın.
- **Satır eylemleri ve sayılar.** Durdur, daire içinde bir dur işaretidir; yeniden
  başlat, durdur, başlat, onar ve sil tek bir çerçeveli simge düğmesini paylaşır
  (dinlenirken nötr, ton yalnız üzerine gelince ya da odakta); önkoşul rozetleri ve
  çipler bileşen adlarını bölmez; kenar çubuğu sayıları sade soluk sayılardır
  (kimsenin almadığı bir sayı çizgidir, asla 0 değil); Pano'nun Alan adları sayısı,
  Alan adları sayfasının listelediği bağımsız altyapı DNS bölgelerini ekler: Pano
  kutusu ve kenar çubuğundaki Alan adları rozeti tek bir yardımcıyı kullanır
  (`domainsCount`): alan adları artı Alan adları sayfasının listelediği yalnız DNS
  altyapı bölgeleri (siteye dönüşen bir bölge, o site olarak bir kez sayılır);
  böylece kutu, rozet ve sayfa uyuşur. Sayı yalnız iki okuma da yanıtlandığında
  görünür; biri okunurken kutu yükleme işaretini gösterir; biri okunamadığında
  bilinmeyendir, asla "alan adları + 0" değil (önceki sayı yalnız iki okumanın da
  sayısı varsa korunur); bölge okuması olmayan yönetici olmayanlar yalnız alan
  adlarını sayar. Pano'nun "dikkat gerektiren bir şey yok" cümlesi artık "Dikkat
  gerektiren bir şey yok. CelikPanel sertifikaları, güvenlik duvarını ve kurulu
  bileşenleri denetledi." şeklindedir; yine yalnız her okuma yanıtlandığında ve
  bileşen taraması tazeyken görünür.

**Testler.** Web: paket sözleri Panel'in kod listesine karşı, çözücü ve şeridin
seçimleri; Boston biçimli ve Frankfurt biçimli bir yük üzerinde bağlanmış testler
(aynı çipler; Boston'da görünen MariaDB; Frankfurt'ta dahil Temel Posta; nedeniyle
engelli bir eklenti; kurulabilir çiplere eşit Pano sayısı; şeritte Onar bağlantısı
yok; kurulu çipin Onar ya da Doğrula'lı penceresi); üç inceleme maddesi; kalıntılar
penceresi, yol listesi ve kayıt kuralı (kayıt, kayıtsız, doğrudan bağlantı); satır
eylemi, sürüm kuralı, kenar çubuğu sayısı ve Pano
kartı sözleşmeleri. Go: bir eklenti her zaman listelenir; ana paketi kurulmadan
önce engellidir ve ihtiyaç duyduğu ana bileşeni (MariaDB ya da PostgreSQL) söyler;
ve posta profili ön yüz sözleşmesi. **Açık:** kurulu bir sunucuda hiçbir şey
ölçülmedi; paket sırası gerçek bir Agent'a karşı çalışmadı; her bileşen için kurulu
paket sürümleri okunmuyor (yeni bir Agent okuması gerekir); Roundcube kalıntılarının
diskte gerçekten olup olmadığı görülemez (Panel kendi kaydına dayanır); P0.1-P0.5
**kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya da ilerletmez.

**Adayın bağımsız incelemesi (17 Ekim 2026).** Bağımsız bir inceleme on sorun
buldu; hepsi düzeltildi ve yukarıdaki girdi düzeltilmiş
davranışı anlatır. Ne değişti: (1) Roundcube kalıntıları satırda yalnız Panel'in
kendi kaydıyla (ya da başarısız bir webmail denemesiyle) sunulur, Roundcube'un kendi
sayfasında ise her zaman; (2) kurulu paket penceresi "… kurar" yerine paketi
betimler ("Sitelerin veritabanları için PostgreSQL."); (3) çiplerin altındaki
satırlar yalnız başarısız ya da süren denemeler ve doğrulanmamış ya da kısmen kurulu
çiplerdeki tipli uyarılardır; (4) "içinde" yalnız, kendisi de kurulu ve doğrulanmış
olan ve başarısız ya da süren denemesi bulunmayan içerilen paket için; (5) kutu,
kenar çubuğu rozeti ve sayfa için tek Alan adları sayısı; (6) doğrulanmamış ve
denemesi olan her paket için tek Pano satırı; (7) engelli çip, tam nedenini
çiplerin altında gösteren sessiz bir düğmedir; (8) Doğrula, `host_lock_busy` ve
`package_manager_active` durumunda kullanılabilir kalır; (9) EN ifadesi "2/3 ·
installing PHP-FPM", Türkçe ilerleme "n/m bileşen kurulu"; (10) "Kur" diyen bir
posta çipi posta penceresini kurulum biçiminde açar. Son aday ağacındaki kanıt:
web `npm test` 1599 geçti, 0 başarısız, `npm run build` başarılı; Go
`./cmd/panel/` ve `./internal/...` 7124 geçti, 0 başarısız, 44 atlandı,
`go vet ./cmd/panel/` ve gofmt temiz; yeni Go testi webmail_cleanup_record_test.
Tarayıcı 20. grubu inceleme düzeltmelerinden önce iki kez incelendi; incelemeden
sonra Boston senaryosu kalıntı onayını `/components?cleanup=roundcube` ile açar ve
**inceleme düzeltmelerinden sonra yeniden çalıştırılmadı.** Şema değişikliği yok
(44), Agent değişikliği yok, gerçek sistem kaydı yok, P0 kısmi kalır.

### Alpha.95 yayımından sonra kurulu sunucular: alpha.95'ten henüz gözlem yok (2026-10-17)

v0.1.0-alpha.95 17 Ekim 2026'da yayımlandı (sürüm 11:01:22Z'de, ardından indirme
portalı yaklaşık 11:09Z'de). Sahip o gün Boston ve Frankfurt'u panelin kendi
güncelleme ekranından alpha.94'e güncelledi ve Pano ile Bileşenler ekran
görüntülerini gönderdi; alpha.95, o ekranların gösterdiklerinin düzeltmesidir
(yukarıdaki girdiye bakın). Boston'daki bir Bileşenler ekran görüntüsü,
başlıkları tekrarlanan birleştirilmiş tam sayfa bir yakalamaydı, sayfa kusuru
değildi. Boston ve Frankfurt, sahip güncelleyene kadar alpha.94'tedir ve o
güncellemeyi yalnız sahip başlatır. Bu yüzden kurulu bir sunucuda alpha.95'e dair
kaydedilecek gözlem **yoktur** ve bu girdi için hiçbir metin ya da ekran
değiştirilmedi. Küçük işler sonraki bir sürüme açık kalır: Doğrula, ana
makinenin paket yöneticisi ya da ana makine kilidi meşgulken hâlâ "meşgul"
yanıtı alabilir; başarısız bir Webmail denemesi, sonradan temiz bir kaldırmadan
sonra da Roundcube temizleme önerisini satırda tutar; Roundcube sayfasındaki
temizleme bağlantısı yeniden yüklemede onayı yeniden açar; telefonda pencere
düğmeleri 34 piksel yüksekliğindedir; tarayıcı ekran denetimi son inceleme
düzeltmelerinden sonra yeniden çalıştırılmadı; ve her bileşen için kurulu paket
sürümleri hâlâ okunmuyor. Sahip bildirene kadar hiçbir şey "çalıştı" ya da
"başarısız" değildir. P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya
da ilerletmez.

### Güncelleme keşfi ve güncelleme ekranı (D-035, 17 Ekim 2026)

Sahip, alpha.95'e güncellerken panelin güncellemeleri düzenli aralıklarla
denetlemesini, güncelleme var diye uyarmasını ve güncellemede yardımcı olmasını
istedi (sahibin sözleri D-035'tedir). v0.1.0-alpha.96 adayı için kaynakta; kurulu
bir sunucuda hiçbir şey ölçülmedi; güncelleyicinin değiştirme yolu değişmediği
için gerçek sistem kaydı yok.

**Kim işlem yapar.** Panel kendiliğinden bakar; bir sürümün var olduğunu öğrenmek
için kimsenin bir şeye basması gerekmez. Sahip yalnız güncellemeyi başlatmak için
işlem yapar, panelin kendi güncelleme ekranından (Ayarlar → CelikPanel
güncellemeleri). Hiçbir şey kendiliğinden kurulmaz ve bulunan bir güncelleme
bilgidir, asla alarm değildir.

**Panelin kendiliğinden yaptığı.**

- celikpanel.net'teki imzalı sürümün salt-okur denetimi; panel işlemi yapar,
  panel başladıktan yaklaşık 2 dakika sonra ve ardından her 12 saatte bir
  (başlangıçta 30 saniye, sonra 30 dakikalık rastgele sapmayla). "Güncellemeleri
  denetle" düğmesiyle aynı denetimdir. Bir denetim 40 saniyeyle sınırlıdır.
  Sunucuda hiçbir şeyi değiştirmez ve güncelleme kaydı yazmaz. (Hazır olma
  okuması hazır olma denetiminkidir: panelin kendi değişiklik kilidini yalnız kısa
  bir süreç içi denetim için alır ve Agent'a sormadan önce bırakır. Bir sonucu
  yazmak kilidi yalnız o denetim ve yazmanın kendisi için tutar.)
- Başarısız bir denetimden sonra bir sonraki deneme 1 saat, sonra 3 saat sonradır;
  sonra yine 12 saatlik dönem gelir; başarılı bir denetim bunu sıfırlar. Yeniden
  deneme fırtınası yoktur.
- Güvenle yapılamadığında atlanır ve 1 saat sonra yeniden denenir: panel son bir
  saat içinde bir güncelleme başlatmayı kabul ettiyse; Agent süren başka bir
  değişiklik ya da doğrulayamadığı bir durum bildiriyorsa; sunucu kurulumu
  sunucuyu değiştiriyorsa (bir DNS kaydı bekleyen kurulum onu durdurmaz); ya da
  Agent yanıt vermiyorsa. Atlanma karşılanmamış bir koşuldur, başarısızlık
  değildir. Meşgul bir paket yöneticisi denetimi atlatmaz, çünkü sürümü okumak
  paketlere dokunmaz. Atlanma yalnız bellekte tutulur: bilinen sonucun yerini
  asla almaz ve kart onu o sonucun yanında söyler.
- Panel kapanırken asla çalışmaz; yarıda kalan bir denetim hiçbir şey tutmaz.
  Yeniden açılan zamanlama son tamamlanan denetimden 12 saat sonra sürer.
- Sahip bunu Ayarlar → CelikPanel güncellemeleri içindeki "Güncellemeleri
  otomatik denetle" ile kapatabilir (varsayılan açık): "Panel 12 saatte bir
  celikpanel.net'e daha yeni imzalı bir sürüm olup olmadığını sorar. Hiçbir şey
  kendiliğinden kurulmaz." Kapalı olması, zamanlamanın hiçbir ağ okuması
  yapmaması demektir; "Güncellemeleri denetle" düğmesi yine çalışır. Ayar
  kaydedilemezse: "Ayar kaydedilemedi ve değişmedi. Yeniden deneyin."
- Sonuç saklanır, ama bir güncelleme kabul edilmiş ya da sürüyorken asla: yazmadan
  hemen önce panel, hiçbir güncellemenin kabul edilmediğini ve sunucunun süren bir
  değişiklik bildirmediğini yeniden okur; aksi hâlde sonucu bellekte tutar,
  gösterir ve bir sonraki boşta geçişte yazar. (Güncelleyicinin salt-okur denetimi
  sırasında yazmak o denetimi durdururdu.) Başarısız bir denetim ondan önce bulunan
  sürümü korur; böylece geçici bir kesinti hâlâ bekleyen bir güncellemeyi gizlemez.
  Güncellemeden sonra, panelin zaten olduğu (ya da ondan eski olan) saklı bir
  sürüm temizlenir ve bildirim kaybolur.

**Sahip her durumda ne görür.** Bunların hiçbirini yöneticiler dışında kimse
görmez ya da okumaz. Güncelleme kartı, bir düğmeye basılmadan ve sürüm sunucusuna
çağrı yapılmadan, kayıtlı sonucu bilerek açılır. (alpha.103 adayından beri,
bilinen sonuç on dakikadan eskiyse ve otomatik denetim açıksa açılışta yeniden
denetler; aşağıda "Alpha.100'deki kurulu sunucular: Frankfurt'ta eski teklif,
Boston'da boş kart" bölümüne bakın.) Tek bir durum satırı vardır:

| Durum | Durum satırı ne der |
|---|---|
| Hiç denetlenmedi | "Bu panel henüz güncelleme denetimi yapmadı." |
| Güncel | "En son sürümü kullanıyorsunuz (2 saat önce otomatik olarak denetlendi)." (elle denetimden sonra: "En son sürümü kullanıyorsunuz (2 saat önce denetlendi).") |
| Güncelleme var | "v0.1.0-alpha.96 sürümü var (2 saat önce bulundu)." |
| Önceki deneme durdu | "Güncellemeden önce"nin üstünde tek bir bildirim; hiçbir şey değişmediği için nötr: "Bu sürüme yapılan önceki güncelleme kurulu sürümü değiştirmeden durdu", ardından "{version} bu sunucuda {time} tarihinde denendi ve kurulu sürümü ve verilerini değiştirmeden durdu; bu sunucu {current} sürümünü eskisi gibi çalıştırıyor. Yeniden başlatmak güvenlidir; o deneme için kaydedilen neden bu sunucudaki bir durumu belirtiyorsa önce onu giderin." Geri alınan ya da başarısız olan bir deneme kendi dikkat işaretini ve sözlerini korur. |
| Otomatik denetim başarısız | "Son otomatik denetim: 2 saat önce — sürüm sunucusundan (celikpanel.net) doğrulanmış bir yanıt alınamadı." ardından "Sonraki denetim 15:30 saatinde kendiliğinden yapılır; isterseniz şimdi de denetleyebilirsiniz." |
| Sonuç bilinmiyor (zaman aşımı) | "Son otomatik denetim: 2 saat önce — denetim zamanında bitmedi, bu yüzden sonucu bilinmiyor." ardından aynı sonraki denetim satırı |
| Atlandı | Yerinde kalan bilinen sonucun altında söylenir: "Son otomatik denetim 2 saat önce atlandı: sunucuda başka bir değişiklik sürüyordu." Aynı yerdeki diğer nedenler: "bir güncelleme sürüyordu"; "sunucu kurulumu sunucuyu değiştiriyordu"; "sunucunun değişiklik durumu okunamadı"; "panelin Agent'ı yanıt vermedi". |
| Kapalı | "Otomatik denetim kapalı. Şimdi bakmak için "Güncellemeleri denetle"ye basın." |
| Okunuyor | "Son güncelleme denetimi okunuyor…"; kayıtlı sonuç okunamazsa: "Son güncelleme denetiminin sonucu okunamadı. Hiçbir şey değiştirilmedi; şimdi denetleyebilirsiniz." |

Başarısız bir denetimin aynı cümlede verebileceği diğer nedenler: "bu panel ve
Agent'ı kuruldukları hâliyle imzalı güncellemeleri kullanamıyor"; "Agent, panelden
farklı bir çalışan sürüm bildirdi"; "yanıt, bu sunucu için geçerli bir imzalı sürüm
değildi"; "panelin Agent'ı yanıt vermedi" (yalnız elle denetimde: yanıtsız bir
otomatik denetim bunun yerine atlanır).

Güncelleme varken kart "Güncellemeden önce"yi gösterir: "Panel ve Agent'ı bir kez,
yaklaşık N saniyeliğine yeniden başlar." (N son ölçülen yeniden başlatmadan gelir,
en az 90); "Barındırılan web siteleri, posta, DNS ve veritabanları güncelleme
sırasında çalışmaya devam eder."; "Bu bir alfa sürümüdür: güncellemeden önce
önemli verilerin güncel bir yedeği önerilir." (sade soluk metin, sarı kutu
değil); "Hiçbir şey kendiliğinden başlamaz: güncelleme yalnız aşağıdaki düğmeye
bastığınızda başlar."; "Her adımı bu sayfada izleyebilirsiniz; sayfa yeniden
başlatmadan sonra kendiliğinden yeniden bağlanır." Ardından hazır olma sonucu
("Sunucu güncellemeye hazır." onay işaretiyle; meşgul bir sunucu dikkat kutusunu
ve nedenini korur) ve tek dolu düğme, "v0.1.0-alpha.96 sürümüne güncelle".
"Güncellemeleri denetle" çerçevelidir. Sürüm, commit, platform, sıra, paket
boyutu ve SHA-256 daralmış bir "Teknik ayrıntılar" içindedir. Düğmenin kendi
denetimi sürerken kart hareketle "celikpanel.net’e daha yeni imzalı bir sürüm
olup olmadığı soruluyor…" der.

Kartın dışında, bir sürüm varken (ve yalnız o zaman): kenar çubuğunda sürüm
satırının altında küçük bir bağlantı, "Güncelleme var · v0.1.0-alpha.96"; Pano'nun
en üstünde tek sessiz bir satır, "Yeni bir CelikPanel sürümü var: v0.1.0-alpha.96",
"İncele ve güncelle" ve "Sonra hatırlat" ile (satırı o sürüm için bu tarayıcıda 24
saat gizler; kenar çubuğu bağlantısı kalır); ve Ayarlar'da "CelikPanel
güncellemeleri"nin yanında küçük bir nokta ve "Güncelleme var · v0.1.0-alpha.96".
Pano satırı "İlgi istiyor"un parçası değildir, çünkü güncelleme bir sorun değildir.
**Başarısız, bilinmeyen ya da atlanan bir otomatik denetim güncelleme kartının
dışında hiçbir şey göstermez.** Tarayıcı, kayıtlı sonucu her ekranda bir kez, kendi
kopyası 5 dakikadan eskiyse okur; sonra her 30 dakikada bir ve sekme o kadar süre
sonra gösterildiğinde yeniden okur, yalnız görünürken (yalnız okuma).

**Başarısız bir denetim nasıl sürer.** Yapılacak bir şey yoktur. Panel ve
barındırılan hizmetler eskisi gibi çalışır. Bir sonraki deneme 1 saat, sonra 3
saat sonradır, sonra 12 saatlik dönemde; durum satırı sonraki denetimin saatini
verir. Sahip istediği zaman "Güncellemeleri denetle"ye basabilir. Daha önce
bulunan bir sürüm, başarısız bir denetim boyunca sunulmaya devam eder.

**Ayrı tutulan üç durum** (D-024):

- *Doğrulanmış başarısızlık.* Panel sordu ve doğrulanmış bir yanıt alamadı
  ("sürüm sunucusundan doğrulanmış bir yanıt alınamadı"; "yanıt, bu sunucu için
  geçerli bir imzalı sürüm değildi"; "Agent, panelden farklı bir çalışan sürüm
  bildirdi"). Kim işlem yapar: kimse ya da sahip şimdi denetleyebilir.
- *Bilinmiyor.* Denetim zamanında bitmedi (40 saniyelik sınır): sonuç bilinmiyor;
  bu bir başarısızlık değildir ve "güncelleme yok" da demek değildir.
- *Atlandı.* Bir koşul karşılanmadı (bir güncelleme, kurulum ya da başka bir
  değişiklik sürüyor; Agent yanıt vermedi). Denetim yapılmadı, bu yüzden ondan
  hiçbir şey bilinmez; 1 saat sonra yeniden denenir ve başarısızlık sayılmaz.

**Başlatma değişmedi.** Panel keşfi yeniden çalıştırır ve herhangi bir başlatmadan
önce tam olarak aynı hedefi ister. Bir güncelleme asla kendiliğinden, bir
zamanlamayla, yoklamayla ya da bildirimle başlamaz; onu yalnız bir yönetici,
panelin kendi güncelleme ekranından başlatır. Kurulu panelleri yalnız sahipleri
günceller.

**API (yalnız yöneticiler).** `GET /api/v1/panel/update/discovery`, Agent'ı ya da
ağı çağırmadan kayıtlı sonucu ve anahtarı döndürür; aynı yola `PUT` anahtarı
kaydeder. Mevcut `/update/status` tek bir güncelleme isteğinin durumunu istek
kimliğiyle yanıtlar ve biçimini korudu; bu yüzden yeni okumanın kendi yolu var.

**Açık.** Kurulu bir sunucuda hiçbir şey ölçülmedi. Zamanlanmış denetim gerçek bir
Agent'a ya da gerçek sürüm sunucusuna karşı çalışmadı (Go testleri Agent'ı taklit
eder; tarayıcı turu loopback üzerinde bir taklit kullanır). P0.1-P0.5 **kısmi**
kalır; bu girdi hiçbir şeyi kapatmaz ya da ilerletmez.

### Frankfurt'un alpha.95 güncellemesi salt-okur denetimde durdu (17 Ekim 2026)

**Sahibin gözlemi.** Frankfurt'un v0.1.0-alpha.95'e güncellemesi, panelin kendi
güncelleme ekranından başlatıldı ve salt-okur denetiminde durdu. Bu, sürümü
hazırlayan kişinin anladığı kadarıyla sahibin bildirimi ve ekranıdır; Frankfurt'ta
hiçbir şey çalıştırılmadı ve ondan hiçbir şey burada dosya olarak saklı değildir.
Boston: alpha.95 güncellemesine dair burada hiçbir şey kayıtlı değildir.

**Şimdi bilinenler.**

- Frankfurt alpha.94'te kaldı. Salt-okur denetimdeki bir duruş, kurulu sürüm
  değiştirilmeden ve hiçbir hizmet durdurulmadan önce olur; bu yüzden kurulu hiçbir
  şey değişmedi.
- Durma penceresi yalnız genel nedeni gösterdi: "Neden: salt-okur bir denetim
  mevcut kurulumu doğrulayamadı."
- Somut neden **bilinmiyor**. O pencerenin Ayrıntılar metni sahipten bekleniyor.
  Burada hiçbir neden tahmin edilmez.

**alpha.96 adayının bunda değiştirdiği (kaynakta).** Kurtarma aracının salt-okur
denetiminin iki adımının sözü yoktu ve genel nedene düşüyordu; artık ne
anlama geldiklerini söylüyorlar. `mode`: "Neden: kurtarma aracından bilmediği türde
bir denetim istendi, bu yüzden kurulumu denetlemedi." `owner`: "Neden: salt-okur
denetim sunucunun yönetici (root) yetkileriyle çalışmıyordu, bu yüzden kurulumu
okuyamadı." Sayfanın sözünün olmadığı başka her adım için, sunucunun kendi ilk tanı
satırı artık yalnız daralmış Ayrıntılar'ın içinde değil, genel nedenin altında da
gösterilir ("Sunucunun İngilizce günlük satırı: …", temizlenmiş). Bu metinler,
Frankfurt'u bu adımlardan birinin durdurduğunu söylemez. Birinin mi, başka bir
şeyin mi olduğuna bu girdi değil, sahibin Ayrıntılar metni karar verir.

**Sonraki eylem.** Sahip durma penceresinin Ayrıntılar metnini gönderir. Geldiğinde
bu girdi doğrulanmış nedenle ve neden sunucudaysa sahibin panelden ya da kısa bir
terminal komutuyla atacağı sonraki adımla tamamlanır. O zamana kadar hiçbir şey
tahmin edilmez; güncellemeyi yeniden ne zaman başlatacağına sahip karar verir.
P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya da ilerletmez.

### Alpha.96 yayımından sonra kurulu sunucular: Frankfurt'un alpha.95 durması hâlâ açıklanmadı (2026-10-17)

v0.1.0-alpha.96 17 Ekim 2026'da yayımlandı (sürüm 18:03:34Z'de, ardından indirme
portalı yaklaşık 18:10Z'de). Sahip o gün Boston ve Frankfurt'un alpha.95'e
güncellemesini panelin kendi güncelleme ekranından başlattı. Frankfurt'un
güncellemesi hiçbir şeyi değiştirmeden salt-okur denetimde durdu (salt-okur bir
denetim mevcut kurulumu doğrulayamadı); sunucu alpha.94'te kaldı. Boston'un
sonucu bildirilmemişti. **Kim işlem yapar:** sahip, durma penceresinin Ayrıntılar
metnini göndererek; **sonraki eylem** o metindir ve o gelene kadar hiçbir şey
tahmin edilmez. Güncellemeyi yeniden başlatmak sahibin kararıdır ve panelin kendi
güncelleme ekranından yapılır. alpha.96, sahibin düzenli güncelleme denetimi,
güncelleme bildirimi ve güncellemede yardım isteğinin karşılığıdır (yukarıdaki
girdilere bakın); ama hâlâ alpha.95'te olan bir panele kendini duyuramaz, çünkü
zamanlanmış denetim yalnız alpha.96'dan itibaren vardır: o panellerde sahip
güncelleme ekranına kendisi bakar. Kurulu bir sunucuda alpha.96'ya dair kaydedilecek
gözlem **yoktur** ve bu girdi için hiçbir metin ya da ekran değiştirilmedi. Açık:
Frankfurt'un durmasının nedeni; Türkçe ekran katalogları neredeyse dolu; sunucu
meşgulken bellekte tutulan elle denetim sonucu yeniden başlatmada kaybolur; kurulu
bir sunucuda ya da gerçek sürüm sunucusuna karşı hiçbir şey ölçülmedi; tarayıcı
21. grubu son inceleme düzeltmelerinden sonra yeniden çalıştırılmadı; her bileşen
için kurulu paket sürümleri hâlâ okunmuyor. Sahip bildirene kadar hiçbir şey
"çalıştı" ya da "başarısız" değildir. P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir
şeyi kapatmaz ya da ilerletmez.

### Bileşenlerde ve bileşen sayfalarında kurulu paket sürümleri (D-036, 2026-10-21)

v0.1.0-alpha.97 adayı için kaynakta; kurulu bir sunucuda hiçbir şey ölçülmedi.

**Sahip ne görür.** Bileşenler'de kurulu bir bileşenin satırı, paket veritabanının
bildirdiği sürümü kısa biçimiyle, mono yazı tipinde söyler (`1.26.3-3+deb13u1` için
`1.26.3`); ipucunda tam sürüm ve "sistemin paket veritabanından" vardır. Masaüstünde
sürümler kendi sütunlarında durur; bu sütun yalnız sayfadaki kurulu bileşenlerden en
az birinin sürümü biliniyorsa çizilir; telefonda ve hiçbir sürüm bilinmiyorsa sürüm
açıklamanın altındadır. PHP-FPM ve Node.js kurulu kopyalarının sürümlerini korur.
Her bileşen sayfasında, adının ve durumunun altında, "Kurulu sürüm:
1:11.8.3-0+deb13u1" ve "Sistemin paket veritabanından okundu." vardır.

**Durumlar ve sözleri.**

- Bilinen: satırda kısa biçim, sayfada tam biçim, kaynak satırı.
- Birden çok sürüm: bileşenin paketleri farklı sürümler bildiriyor (örneğin
  SpamAssassin ve milter'i). Satır "birden çok sürüm" der; sayfa "Paketlerinin sürümleri
  farklı:" der ve her paketi sürümüyle adlandırır. Tek bir sürüm
  seçilmez.
- Korunan: son denetimde sunucunun paket yöneticisi meşguldü, bu yüzden sürüm
  yeniden okunmadı; önceki okuma gösterilir ve öyle söylenir: "Sistemin paket
  veritabanından {time} tarihinde okundu. Son denetimde paket yöneticisi meşguldü,
  bu yüzden bu önceki okuma gösteriliyor; sonraki denetim yeniden okur." Kim işlem
  yapar: kimse; sonraki bileşen denetimi (Bileşenler'i açmak, Yeniden tara ya da bir
  bileşen sayfasının koşullu denetimi) yeniden okur.
- Bilinmeyen: hiçbir şey söylenmez. Çizgi yok, "varsayılan" yok, tahmin yok. Bu,
  kurulu olmayan bir bileşeni, bu ailede paketi olmayan bir bileşeni, başarısız
  olan ya da zaman aşımına uğrayan (10 saniye) bir okumayı, bir paket veritabanının
  yazmayacağı bir sürüm metnini, alpha.97'den önceki bir Panel'in kaydını ve henüz
  okumaya sahip olmayan bir Agent'ı kapsar (bir güncelleme sırasında Panel ve Agent
  bir an için farklı yapılarda olabilir).

**Asla yapmadığı.** Okuma yalnız paket veritabanının sorgusudur; kurmaz, yükseltmez,
kilitlemez, listeleri yenilemez ve ağa ulaşmaz, ve paket yöneticisini bir paket
işlemi tutarken çalışmaz (denetimin kendisi yalnız süreç ve kilit tablolarını okur).
Zamanlayıcı eklemez: mevcut bileşen taramalarına biner. Burada gösterilen bir sürüm
yüzünden hiçbir şey güncelleme önermez.

**Metinler nerede.** `web/src/i18n/screens/components/` içinde `services.version*`
ve `component.packageVersion*` (EN ve TR). Ekran kataloğu alpha.97'den beri
parçalara bölünmüştür: `web/src/i18n/screens/` altında her ekran grubu için bir dizin
(setup, sites, siteConfig, dnsCertificates, components, mailDatabases, security,
dashboard, settings); yukarıdaki, `web/src/i18n/screens/server` ya da
`screens/en.ts` adını veren eski girdiler bölünmeden önceki dosyaları anar, aynı
anahtarlar artık önekini tutan parçadadır. Yeni bir anahtarın nereye gideceği ve bir
parçanın yeniden nasıl bölüneceği `web/scripts/check-bundle-budget.mjs` başlığındadır.

P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya da ilerletmez.

### Frankfurt'taki alpha.95 duruşu neden gerekçesiz göründü (2026-10-21)

**Durmanın nedeni, doğrulandı.** Sahip 2026-10-21'de verilen salt-okur komutları
Frankfurt'ta çalıştırdı. Durdurulan isteğin saklanan satırı (kaydı
`/var/lib/celikpanel-release-state/self-update/` altında, istek
`717f77125027d4ad6b284f2d1f1bd3b0`)
`!! CELIKPANEL_UPDATE_FAILURE code=package_manager_busy state=unchanged reason=the host package manager is active detail=`
şeklindedir, 2026-10-17T12:25:23Z'de: o anda Debian'ın otomatik paket güncellemeleri
çalışıyordu. Güncelleme herhangi bir şey değiştirilmeden salt-okur denetiminde
durdu; sunucu, 2026-10-17'de kaydedildiği gibi alpha.94'te kaldı. Bununla ilgili
onarılacak bir şey yok. **Kim işlem yapar:** sahip, uygun olduğunda: paket yöneticisi
boşta olduğunda güncellemeyi panelin kendi güncelleme ekranından yeniden başlatır.
Hiçbir şey kendiliğinden başlamaz.

**Pencere neden yalnız "salt-okur bir denetim mevcut kurulumu doğrulayamadı" dedi.**
alpha.94'ten alpha.96'ya kaynağın salt-okur bir kod incelemesi dört ayrı sebep buldu;
hepsi nedenin sayfaya nasıl ulaştığındaydı, hiçbiri güncellemenin kendisinde değil:

1. Kurtarma aracının denetimi meşgul paket yöneticisini bir kurtarma çalışma zamanı
   ön denetim durması olarak bildirdi ve `update.sh` bu kodu isteğin yanına kaydeder
   (kurtarma kaydının nedeni), yazdığı özet satırı ise `package_manager_busy`
   der. Sayfa kaydın kodunu bir ön denetim durması olarak aldı ve özette bir adım
   aradı; `package_manager_busy` satırında adım yoktur, bu yüzden genel neden çizildi
   (`web/src/lib/systemUpdateOutcome.ts`, `web/src/lib/systemUpdateFailure.ts`).
2. 240 bayttan uzun ya da bir yol taşıyan her güncelleme özeti Panel tarafından
   kapalı belirteçlerinden yeniden kuruldu ve tanı atıldı
   (`cmd/panel/system_update_handlers.go`); bu yüzden uzun ya da yol taşıyan satırlı
   bir durma için pencerenin Ayrıntılar'ında ve alpha.96'nın "Sunucunun İngilizce
   günlük satırı" satırında gösterilecek bir şey yoktu. (Frankfurt'un meşgul satırı
   kısa ve sade olduğundan kesilmedi; bu başka durmaları etkiler.)
3. Kurtarma aracı bir `step=` satırı yazmadan önce olan bir durma, örneğin
   başlatıcısının üst veri denetimi başarısız olduğunda, `compatibility` adımıyla
   bildirilir (`update.sh`, `fail_recovery_runtime_preflight compatibility`); sayfanın
   bunun için sözü yoktu.
4. alpha.94'ün penceresi, sunucu ekran kataloğu henüz yüklenmemişse, sözü olan bir
   adım için bile genel nedeni gösterdi (reddedilen denetimin beş adımı ve iki neden
   sınıfı ekran kataloğundadır).

**alpha.97 adayı neyi değiştirir (kaynakta).**

- Meşgul bir paket yöneticisi, kendi sözleri olan sakin bir durmadır; durdurma
  penceresinde ("Neden: sunucunun paket yöneticisi meşguldü, örneğin otomatik
  güvenlik güncellemeleri çalışıyordu. Hiçbir şey değiştirilmedi." ve "Paket
  yöneticisi işini bitirince {target} güncellemesini yeniden başlatın; Ayarlar'daki
  güncelleme kartı paket yöneticisinin ne zaman boşaldığını söyler. Hiçbir işlem
  kendiliğinden başlamaz."), kayıt bir ön denetim durması adlandırsa da
  (Frankfurt'un biçimi) hiçbir neden adlandırmasa da, ve güncelleme kartının o önceki
  deneme için bildiriminde ("… Sunucunun paket yöneticisi meşguldü, örneğin otomatik
  güvenlik güncellemeleri çalışıyordu. Hiçbir şey değiştirilmedi; sunucu eskisi gibi
  {current} sürümünü çalıştırıyor. Paket yöneticisi işini bitirince güncellemeyi
  yeniden başlatın."). Kart bunu bilmek için o denemenin kendi saklanan özetini bir
  kez okur (bir GET); mevcut sessiz hazır olma yeniden okuması sonra "Paket
  yöneticisi işini bitirdi. Güncelleme yeniden başlatılabilir." ya da "Paket
  yöneticisi hâlâ meşgul. Bu kart kendiliğinden yeniden denetler ve güncellemenin ne
  zaman başlatılabileceğini söyler; hiçbir işlem kendiliğinden başlamaz." der.
- Bir ön denetim durması sınırlı, temizlenmiş bir tanı satırı tutar: kurtarma
  aracının adımından sonraki ilk satırı ya da denetleyicinin satırını ayrıntı olarak;
  yalnız ilk satır, yazdırılabilir ASCII, en çok 240 karakter, ürünün kendi
  yollarının dışındaki URL'ler ve yollar değiştirilmiş, atama değerleri ve uzun
  belirteç benzeri diziler gizlenmiş.
- `compatibility` adımının sözleri var: "Neden: sunucunun kurtarma aracı başlatılamadı
  ya da kurulumu doğrulanamadı. Sunucu yöneticisi aşağıdaki sunucu iletisine bakarak bunu
  denetlemeli; düzeltildikten sonra güncellemeyi yeniden başlatmak güvenlidir." Sunucunun
  ilk satırı bunun altında gösterilir.
- Ekran kataloğu hâlâ yüklenirken bir adımın neden satırı genel neden yerine "Neden
  okunuyor…" der; genel neden yalnız ekran metni hiç yüklenemediğinde kalır.

Bunlar sayfanın ne söylediğine ilişkin değişikliklerdir. Güncelleyicinin değiştirme
yolu değişmedi. Sürümü hazırlayan kişi Frankfurt'ta ya da Boston'da hiçbir şey
çalıştırmadı; sahibin komutları salt-okurdu. Boston'un alpha.95 güncellemesinin
sonucu bildirilmedi. P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya da
ilerletmez.

### Bağımsız incelemesinden sonra alpha.97: bu iki girdide ne değişti (2026-10-21)

v0.1.0-alpha.97 adayı için kaynakta; kurulu bir sunucuda hiçbir şey ölçülmedi.

- **Kurulu durumlar.** Bir Debian ya da Ubuntu paketi dpkg kurulu dediği her durumda
  (mevcut durum "i", hata bayrağı yok), tutulmuş ya da kaldırma için işaretlenmiş
  olsa da kurulu sayılır; yeniden kurulması gereken bir paketin sürümü gösterilmez.
- **Korunup duran bir okuma.** Paket yöneticisi bir günden uzun süredir her
  denetimde meşgulse bileşen sayfası şunu ekler: "Paket yöneticisi bir günden uzun
  süredir her denetimde meşgul. Sunucuda bir kurulum ya da güncelleme çalışmıyorsa
  sunucu yöneticisi takılı kalmış bir paket işlemi olup olmadığına bakmalı." Kim
  işlem yapar: yalnız hiçbir şey çalışmıyorsa sunucu yöneticisi. Öldürülmüş bir
  pacman'in bıraktığı kilit dosyası, pacman süreci yoksa artık meşgul sayılmaz.
- **Durma nedeni sonsuza dek beklemez.** Sözcükleri yüklü kopyada olan neden hemen
  gösterilir (kurtarma aracının on bir adımı ve genel neden açılış kopyasındadır).
  Sözcükleri ekran kopyasının ayarlar parçasında olan neden (meşgul paket yöneticisi,
  `compatibility` adımı, reddedilen denetimin adımları) o parça yüklenirken "Neden
  okunuyor…" der; 10 saniye sonra ya da ekran kopyası yüklenemediyse açılış
  kopyasının kendi cümlesini gösterir (meşgul paket yöneticisi için açılış
  katalogunun meşgul cümlesi, diğerlerinde genel neden).
- **Sunucunun satırı.** `:`, `,`, `;`, `>`, `|`, ters tırnak ya da `@` sonrasındaki
  bir yol yol sayılır; `/` ile bölünmüş base64 benzeri bir değer tek belirteç olarak
  gizlenir ve `/` ile başlayan bir dizi yalnız ürünün kendi dizinlerindeyse
  (`/usr/libexec/celikpanel`, `/var/lib/celikpanel*`, `/etc/celikpanel*`,
  `/run/celikpanel*`, `/opt/celikpanel*` ve ürünün günlük, yedek ve ikili dosya
  yerleri) korunur; `mode=` sonrasındaki dosya kipi okunur kalır (`mode=0775`).
- **Türkçe sözler.** `compatibility` nedeni artık "Sunucu yöneticisi aşağıdaki sunucu
  iletisine bakarak bunu denetlemeli" der; sürümleri farklı paketler "Paketlerinin
  sürümleri farklı:" diye okunur.

P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ve ilerletmez.

### Alpha.97 yayımından sonra kurulu sunucular: Frankfurt'un alpha.95 durması açıklandı (2026-10-21)

v0.1.0-alpha.97 21 Ekim 2026'da yayımlandı (sürüm 20:24:20Z'de, ardından indirme
portalı yaklaşık 20:36Z'de). Sahip o gün Boston'un v0.1.0-alpha.96'da olduğunu
gösteren bir Ayarlar ekran görüntüsü gönderdi ve Frankfurt'un alpha.95 durması
için iki salt-okur komutu çalıştırdı. Saklanan satır (`!!
CELIKPANEL_UPDATE_FAILURE code=package_manager_busy state=unchanged reason=the
host package manager is active detail=`, 2026-10-17T12:25:23Z), Debian'ın
otomatik paket güncellemelerinin çalıştığını ve sunucuda hiçbir şeyin
değişmediğini gösterir; alpha.97 durdurma penceresinin ve güncelleme kartının
bunu söylemesini sağlar (yukarıdaki girdilere bakın). **Kim işlem yapar:**
sahip; güncellemeyi ne zaman yeniden başlatacağına, paket yöneticisi boşaldıktan
sonra panelin kendi güncelleme ekranından kendisi karar verir; sunucudan başka
bir şey gerekmez. Frankfurt'un bundan sonraki güncellemesi bildirilmedi ve
hiçbir şey çıkarılmaz. **Açık:** alpha.97'nin okuduğu sürümler henüz bir kurulu
sunucuda görülmedi; kritik açılış yolunda 1,8 KiB bütçe kaldı; genel portal hâlâ
eski `celikbros/...` GitHub adreslerine bağlanıyor, bunlar yönlendirilir (hesap
artık `alicelik77`); Ayarlar menü düzeni önerisi sahibin kararını bekliyor. Bu
girdi için hiçbir metin ya da ekran değiştirilmedi. P0.1-P0.5 **kısmi** kalır;
bu girdi hiçbir şeyi kapatmaz ya da ilerletmez.

### Şimdi her şey nerede: menü düzeni (D-037, 2026-10-22)

v0.1.0-alpha.98 adayı için kaynakta; kurulu bir sunucuda hiçbir şey ölçülmedi.
Yalnız her ekranın yeri taşındı: taşınan ekranların okumaları, değişiklikleri,
rolleri ve sözleri eskisi gibidir. Tablodaki herhangi bir şey için birine
"Ayarlar"ı göstermeden önce bu girdiyi okuyun.

**Taşınan her şey nerede.**

| Eskiden | Şimdi | Adres |
| --- | --- | --- |
| Ayarlar → DNS altyapısı | Sunucu → DNS ve eş sunucular | `/dns-infrastructure` |
| Ayarlar → Sunucu güvenliği (dışa açık hizmet denetimi) | Sunucu → Güvenlik | `/security` |
| Bileşenler'deki güvenlik duvarı satırından açılan kutu | Sunucu → Güvenlik (ayarlarıyla tam kutu); Bileşenler sakin satırını ve bir bağlantıyı korur | `/security#firewall` |
| Ayarlar → Sistem veritabanları | Sunucu → Bakım | `/maintenance` |
| Ayarlar → Hesap güvenliği (iki faktörlü doğrulama) | Hesabım, sağ üstteki menünün ilk öğesi | `/account` |
| Menüdeki "Parolayı değiştir" | Hesabım'da bir Parola kartı (aynı pencere) | `/account` |
| Ayarlar → Panel HTTPS | Ayarlar → Panel adresi ve HTTPS | `/settings` |

Ayarlar dört şey tutar: Panel adresi ve HTTPS, Lisans, CelikPanel güncellemeleri ve
Sunucu kurulumu. İçe aktar Sunucu altında, Mağaza ve VPN Barındırma altında kalır.

**Kim ne görür.** Yönetici kenar çubuğunda Sunucu, Güvenlik, Bakım, DNS ve eş sunucular ve
Ayarlar'ı, sağ üstteki menüde Hesabım'ı görür. Bayi ve müşteri artık Ayarlar'ı görmez
(yalnız kendi hesaplarını tutacaktı); Hesabım'ları vardır. Ek kullanıcının (ekip
üyesi) eskisi gibi ne Ayarlar'ı ne Hesabım'ı vardır ve "Parolayı değiştir"i
menüde korur. Bir rolün eskiden açamadığı bir sayfayı hâlâ açamaz; sunucu onu eskisi
gibi reddeder.

**Eski bağlantılar, yer imleri ve metinler.** Her eski `/settings?section=` adresi
(`account`, `security`, `dns`, `system-databases`) ek geçmiş girdisi olmadan yeni
sayfasıyla değiştirilir; böylece Geri düğmesi bir yönlendirmeye dönmez. Bayi ya da
müşteri için `/settings` Hesabım'a gider. Panel'in kendi bağlantıları, başlangıç
rehberi, kurulumun sonraki adımı ("DNS ve eş sunucuları aç") ve sunucunun
yönlendirme eylemi bağlantıları (DNS motoru iş akışı, DNSSEC, yalnız-DNS çocukları,
içe aktarma, uzak DNS yetkisi, DNS kurulumu ve Panel sertifikasının eksik iletişim
e-postası) yeni yeri doğrudan adlandırır. "Ayarlar > DNS altyapısı" ya da "Ayarlar >
Sunucu güvenliği" diyen bir yönlendirme metni artık "Sunucu → DNS ve eş sunucular" ya
da "Sunucu → Güvenlik" der. Eski bir Panel'in bağlantıları da çalışır, çünkü tarayıcı
onları yönlendirir. Kurulum gerekirken dört yeni adres Ayarlar gibi erişilebilir kalır
ve çevrimdışı kurtarma kabuğu onları bilir.

**Güvenlik sayfası (D-024).** "Bu sunucu güvende mi?" sorusunu şu sırayla yanıtlar:
güvenlik duvarı (ayarlarıyla), Fail2ban ve salt-okur dışa açık hizmet denetimi.
Fail2ban'ın durumu yalnız saklanan bileşen kaydından okunur; sayfa makineyi yoklamaz
ve Fail2ban'ın yönetimi kendi bileşen sayfasında kalır. Sözler:

- Okunuyor: "Bileşen kaydı okunuyor…" Kimsenin işlem yapması gerekmez.
- Okunamadı: "Fail2ban'ın kurulu olup olmadığı okunamadı." ve "Tekrar dene".
  Yönetici Tekrar dene'ye basar; hiçbir şey değiştirilmedi.
- Çalışıyor: "Çalışıyor."
- Kurulu, çalışma durumu henüz okunmadı: "Kurulu. Çalışıp çalışmadığı henüz
  okunmadı; bileşen sayfası okur." Yönetici "Fail2ban'ı yönet"i açar.
- Kurulu ama çalışmıyor: "Kurulu ama çalışmıyor: tekrarlanan başarısız girişler şu
  an engellenmiyor. Bileşen sayfasından başlatın." Yönetici onu orada başlatır.
- Kurulu değil: "Kurulu değil: tekrarlanan başarısız girişler engellenmiyor.
  Bileşenler'den kurabilirsiniz." ve "Bileşenler'i aç".
- Henüz denetlenmedi: "Bu sunucuda henüz bakılmadı. Denetimi Bileşenler sayfası
  yapar." Kimsenin almadığı bir kayıt asla "kurulu değil" diye çizilmez.

Sunucu meşgulken (başka bir değişiklik, bir güncelleme, bir paket işlemi) sayfa
Bileşenler'deki aynı beklemeyi gösterir: "Sunucu değişiklikleri geçici olarak
kullanılamıyor.", sonra neden, sonra "Bu sayfa birkaç saniyede bir yeniden denetler
ve bu beklemeyi kendiliğinden kaldırır; sayfayı yeniden yüklemeniz gerekmez." Sayfa
açıkken hazırlığı her 5 saniyede okur; bu yalnız bir okumadır ve bir yoklama asla bir
değişiklik başlatmaz. Kapalı, okunamayan, motoru olmayan ya da dikkat gerektiren bir
güvenlik duvarı kutusunu Bileşenler'de de göstermeye devam eder, çünkü önemli olduğu
anda sahip oradadır.

**Metinler nerede.** `web/src/i18n/` içinde `nav.dnsPeers`, `nav.security`,
`nav.maintenance` ve `nav.account`; sayfa alt başlıkları ve Fail2ban sözleri
`web/src/i18n/screens/security/` ve `screens/settings/` altında `securityPage.*`,
`dnsPeers.*` ve `account.*`. Parola penceresinin sözleri kabuk kataloğunda kalır
(`profile.*`). Yalnız ekranların gösterdiği kodlu retler inceleme turundan beri
`web/src/i18n/screens/errors/` ekran parçasındadır; sözleri henüz gelmemiş bir ret
sunucunun cümlesini ya da genel hatayı gösterir, asla anahtarını.

**İnceleme turu (22 Ekim 2026).** Panel sertifikasının eksik iletişim e-postası: ret
artık "Yönetici hesabının geçerli bir e-posta adresi yok; sertifika yetkilisi bunu
iletişim adresi olarak ister. Bunu değiştirecek bir ekran henüz yok: yönetici
sunucuda oluşturulurken verilen adrestir." der. Hiçbir ekran onu değiştiremediği için
eylem taşımaz. **Kim işlem yapar:** sunucu sahibi; panel içinde henüz bir çözüm yok
(D-037'de açık iş). Güvenlik sayfasındaki Fail2ban satırı Panel ve Bileşenler ile
paylaşılan tek çalışma kuralına uyar ("active (exited)" çalışmıyordur) ve Fail2ban
kaydı olmayan bileşen listesi "Kurulu değil" der.

P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya da ilerletmez.

### Kurulu sunucular: Boston'un alpha.97 sürümleri görüldü (2026-10-22)

Sahip 22 Ekim 2026'da Boston'un v0.1.0-alpha.97'deki Bileşenler sayfasının bir
ekran görüntüsünü gönderdi. Gerçek sürümleri gösterir: PowerDNS 4.8.3, Nginx 1.24.0,
PostgreSQL 16.15, certbot 2.9.0, Fail2ban 1.0.2, nftables 1.0.9, cron 3.0pl1 ve
Node.js 24.21.0. D-036'nın sürümlerinin bir kurulu sunucuda ilk kez görülmesidir.
**Kim işlem yapar:** bunun için kimse; bir gözlemdir. **Açık:** Frankfurt'un
alpha.97 durumu bildirilmedi; tek bir ekran görüntüsü, gerçek bir sunucuda korunan
bir okumanın ya da meşgul bir paket yöneticisinin denetimi değildir. Bu girdi için hiçbir metin ya da ekran değiştirilmedi. P0.1-P0.5
**kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya da ilerletmez.

### Alpha.98 yayımından sonra kurulu sunucular (2026-10-22)

v0.1.0-alpha.98 22 Ekim 2026'da yayımlandı (sürüm 01:01:25Z'de, ardından indirme
portalı yaklaşık 01:11Z'de). Bu sürümden başlayarak sürüm commit'i, etiket ve
itmeler sahibin kendi GitHub kimliğiyle (Mehmet Ömer Efe Çelik) yapılır; bu,
yayım adımlarını kimin imzaladığını değiştirir, bir sunucunun neyi gösterdiğini
değil. **Kim işlem yapar:** sahip; her sunucuyu ne zaman güncelleyeceğine panelin
kendi güncelleme ekranından kendisi karar verir; başka bir şey gerekmez.
alpha.98'den henüz hiçbir şey bir kurulu sunucuda değil ve Frankfurt'un alpha.95
durmasından sonraki güncellemesi bildirilmedi; hiçbir şey çıkarılmaz. **Açık:**
yeni düzen hiçbir kurulu sunucuda görülmedi; hiçbir ekran, panel sertifikasının
iletişim adresi olarak istediği yönetici e-postasını değiştirmiyor; açık
oturumlar yapılmadı. Bu girdi için hiçbir metin ya da ekran değiştirilmedi.
P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya da ilerletmez.

### Alpha.98'de kurulu sunucular: ikisi de güncellendi (2026-10-22)

Sahip 22 Ekim 2026'da iki kurulu sunucunun da v0.1.0-alpha.98'de olduğunu
bildirdi: Boston'un ve Frankfurt'un Panel sayfaları yeni menüyü gösteriyor.
Frankfurt'un alpha.94'ten güncellemesi tamamlandı; alpha.95 güncellemesi, paket
yöneticisi meşgul olduğu için (Debian'ın kendiliğinden paket güncellemeleri;
alpha.97 ile kaydedildi) salt-okur denetimde durmuştu ve o zaman sunucuda hiçbir
şey değişmemişti. **Kim işlem yapar:** bunun için kimse; bir gözlemdir. alpha.98
yayımının iki açık maddesini yanıtlar: yeni düzen artık iki kurulu sunucuda da
görüldü ve Frankfurt'un alpha.95 durmasından sonraki güncellemesi bildirildi.
**Açık:** görülen Panel sayfasının menüsüdür, taşınan her sayfa değil; Frankfurt'un
Bileşenler'deki paket sürümleri bildirilmedi, bu yüzden D-036 maddesi Frankfurt
için açık kalır. Sürümü hazırlayan kişi iki sunucuda da hiçbir şey ölçmedi. Bu
girdi için hiçbir metin ya da ekran değiştirilmedi. P0.1-P0.5 **kısmi** kalır; bu
girdi hiçbir şeyi kapatmaz ya da ilerletmez.

### Kişinin kendi e-postasını değiştirmesi (D-037 değişikliği, 2026-10-22)

v0.1.0-alpha.99 adayı için kaynakta; kurulu bir sunucuda hiçbir şey ölçülmedi.
Birine panel sertifikasının iletişim adresi olarak kullandığı adresi nasıl
değiştireceğini söylemeden önce bunu okuyun.

**Nerede.** Hesabım (kişisel menü, sağ üst) → "E-posta adresim" kartı
(`/account#email`), Parola ile İki adımlı giriş arasında. Hesabım sayfası olmayan
ek kullanıcı (ekip üyesi), kişisel menüde "Parolayı değiştir"in yanındaki "E-postayı
değiştir" öğesini kullanır. Oturumu olan her rol kendi adresini orada değiştirir;
burada kimse başka bir hesabın adresini değiştirmez.

**Kart.** Panelden okunan güncel adresi gösterir. Okurken bunu söyler; okuma
başarısızsa adresin okunamadığını söyler ve "Tekrar dene" sunar (yalnız okuma;
hiçbir şey değiştirilmedi). "E-postayı değiştir" düğmesi bir pencere açar: yeni adres ve
mevcut parola. Enter kaydeder; Escape pencereyi kapatır.

**Kaydederken (D-033).** Düğme döner bir gösterge gösterir, alanlar ve düğmeler
kilitlenir ve bir satır değişikliğin kaydedildiğini ve başka bir şey gerekmediğini
söyler. **Kim işlem yapar:** kimse; beklenir. Bekleme sınırlıdır: 20 saniyeden sonra
pencere şunu söyler:

- "Yeni adresinizin kaydedilip kaydedilmediği henüz bilinmiyor. Bu bir hata değil.
  Bu sayfadaki adres yeniden okundu; hâlâ eskisiyse yeniden deneyin." / "It is not
  known yet whether your new address was saved. This is not a failure. The address
  shown on this page was read again; if it is still the old one, try again."

Bu bilinmeyen bir sonuçtur, hata değildir. **Sonraki eylem:** karttaki adrese
bakın; yeni adresse başka bir şey gerekmez; eski adresse yeniden deneyin (yeni bir
tıklama yeni bir istektir). Her tıklama tek bir istek kimliği taşır (D-029):
kaybolan bir yanıt (bağlantı koptu ya da bir ağ geçidi yanıt verdi) aynı kimlikle
bir kez daha istenir ve Panel onu ilk gelişten yanıtlar; bu yüzden bir tıklama
adresi asla iki kez değiştirmez. Panel'in kendisinin gönderdiği bir ret kaybolan
yanıt değildir ve olduğu gibi gösterilir.

**Retler.** Hiçbir ret bir şey değiştirmez. Ekran her birini şu sırayla gösterir: ne
oldu, hiçbir şeyin değiştirilmediği, ne yapılacağı.

| Kod | Ekranın söylediği (Türkçe / İngilizce) | Kim işlem yapar ve sonraki eylem | Nasıl sürer |
| --- | --- | --- | --- |
| `account_email_invalid` (400) | "Bu, panelin kullanabileceği bir e-posta adresi değil; hiçbir şey değiştirilmedi. name@example.com gibi tek bir adres girin; İngilizce dışı harfler içeren bir alan adı ASCII biçimiyle (xn--…) yazılır." / "This is not an email address the panel can use, so nothing was changed. Enter one address such as name@example.com; a domain with letters outside English goes in its ASCII form (xn--…)." | Kişi: tam bir alan adıyla, görünen adı olmayan, yalnız yazdırılabilir ASCII karakterli tek bir düz adres. | Aynı pencerede düzeltip yeniden kaydedin. |
| `account_email_unchanged` (409) | "Bu zaten e-posta adresiniz; hiçbir şey değiştirilmedi." / "This is already your email address, so nothing was changed." | Kimse; adres zaten doğru. | Pencereyi kapatın. |
| `account_email_taken` (409) | "Bu e-posta adresini başka bir hesap kullanıyor; hiçbir şey değiştirilmedi. Başka bir adres girin." / "Another account already uses this email address, so nothing was changed. Enter a different address." | Kişi: başka bir adres (yalnız büyük-küçük harfi farklı olan adres aynı adrestir). | Başka bir adres girip yeniden kaydedin. |
| `account_email_wrong_password` (403) | "Mevcut parolanız doğru değil; hiçbir şey değiştirilmedi. Giriş yaptığınız parolayı girin." / "Your current password is not correct, so nothing was changed. Enter the password you sign in with." | Kişi: giriş yaptığı parola. Yanlış denemeler sayılır. | Girip yeniden kaydedin. |
| `account_email_too_many_attempts` (429) | "Çok fazla deneme yapıldı; hiçbir şey değiştirilmedi. Birkaç dakika bekleyip yeniden deneyin." / "Too many attempts, so nothing was changed. Wait a few minutes, then try again." | Kişi: bekler. Sınır, parola değiştirmenin sınırlayıcısıdır. | Birkaç dakika sonra yeniden deneyin. |
| `account_email_changed_elsewhere` (409) | "Bu kaydedilirken hesabınız başka bir yerde değiştirildi; hiçbir şey değiştirilmedi. Sayfayı yenileyip yeniden deneyin." / "Your account was changed somewhere else while this was being saved, so nothing was changed. Reload the page and try again." | Kişi: hesabı şimdiki hâliyle görmek için yeniler (adresi ya da parolası arada değişti). | Yeniledikten sonra yeniden deneyin. |
| `account_email_request_invalid` (400) | "İstek okunamadı; hiçbir şey değiştirilmedi. Sayfayı yenileyip yeniden deneyin." / "The request could not be read, so nothing was changed. Reload the page and try again." | Kişi: yeniler (eski bir sayfa ya da başka bir istemci Panel'in okuyamadığı bir şey gönderdi). | Yeniledikten sonra yeniden deneyin. |

D-029'un istek kimliği retleri kendi sözlerini korur: kimliği olmayan bir istek
(`REQUEST_ID_REQUIRED`, örneğin güncellemeden önce açılmış bir sayfadan) yenilemeyi
ister; `REQUEST_OUTCOME_UNKNOWN` o kimliğin sonucunun bilinmediğini söyler ve
yenilemeden sonra yeniden okunan karttaki adres onu yanıtlar. Panel lisans
nedeniyle kilitliyken değişiklik, diğer rotalar gibi lisansın kendi
yönlendirmesiyle reddedilir; parola değiştirme erişilebilir kalır.

**Başarı.** "E-posta adresiniz değiştirildi." / "Your email address was changed."
Kart yeni adresi gösterir. Açık oturumlar sürer (giriş kullanıcı adıyla yapılır).
Denetim günlüğü hesabın kendi adresini değiştirdiğini, adres olmadan kaydeder.

**Panel sertifikası ve sunucu kurulumu.** Yöneticinin kullanılabilir bir adresi
yoksa panel sertifikası isteği ve kurulum planının iletişim gereksinimi şunu söyler:

- "Yönetici hesabının geçerli bir e-posta adresi yok; sertifika yetkilisi bunu
  iletişim adresi olarak ister. Hiçbir şey istenmedi. E-posta adresinizi Hesabım'da
  (sağ üst menü) ayarlayın, sonra yeniden deneyin." / "The administrator account
  has no valid email address, which the certificate authority needs as a contact.
  Nothing was requested. Set your email on My account (top-right menu), then try
  again."

yanında `/account#email`'e giden, Hesabım'ı açan bir düğmeyle. **Kim işlem yapar:**
yönetici. **Sonraki eylem:** adresi Hesabım'da ayarlamak. **Nasıl sürer:**
sertifikayı yeniden isteyin; hiçbir şey kendiliğinden yeniden denenmez ve bir
e-posta değişikliği hiçbir sertifika istemez ya da yenilemez. Sertifika isteği
adresi istek yapıldığında okur. Değişiklikten önce incelenmiş bir sunucu kurulum
planı başlatıldığında reddedilir ("gereksinimler değişti, güncel planı inceleyin");
onu yeniden inceleyin, yeni adres içindedir. Zaten çalışan bir kurulum başladığı
planın adresini korur.

**Alan adına sertifika yetkilisi karar verir.** Panel adresin biçimini denetler
(ve `admin@localhost`'u, alan adı olmayan bir ana makine adını ve ASCII dışı
adresleri, hem sertifika isteğinde hem kurulum planında yukarıdaki kodlu retle
reddeder). Sertifika yetkilisi, `.test`, `.local`, `.internal` ya da `example.com`
gibi herkese açık olmayan bir alan adındaki adresi yine reddedebilir. **Kim işlem
yapar:** yönetici. **Sonraki eylem:** herkese açık internette posta alan bir alan
adında bir adres ayarlamak, sonra sertifikayı yeniden istemek. İngilizce dışı
harfler içeren bir alan adı ASCII biçimiyle (`xn--…`) yazılır.

**Bu sürümün sınırları.** E-posta değiştirmedeki ve parola değiştirmedeki yanlış
parolalar tek bir sınırı paylaşır (hesap ve istemci adresi başına 5 dakikada 10);
sonrasında ikisi de beklemeyi söyler. Yalnız büyük-küçük harfle ayrılan adreslere
aynı anda yapılan iki değişiklik birlikte geçebilir, çünkü şema adresleri tam
karşılaştırır; bu sürümde harf gözetmeyen bir dizin eklenmez. Sonucu bilinmeyen bir
gönderiden sonra pencerenin aynı adres için sonraki Kaydet'i aynı istek kimliğini
taşır; böylece ilk gönderinin yaptığı bir değişiklik yeniden yapılmaz, yanıtlanır.
Panel'in `REQUEST_OUTCOME_UNKNOWN` yanıtı o kimlik için kesindir (değişiklik sürerken
yeniden başladı; kimlik bir daha çalıştırılmaz): pencere sonucun bilinmediğini
söyler, kart adresi yeniden okur ve sonraki Kaydet yeni kimlikli yeni bir eylemdir.

P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya da ilerletmez.

### Alpha.99 yayımından sonra kurulu sunucular (2026-10-22)

v0.1.0-alpha.99 22 Ekim 2026'da yayımlandı (sürüm 13:07:25Z'de, ardından indirme
portalı yaklaşık 13:16Z'de). **Kim işlem yapar:** sahip; her sunucuyu ne zaman
güncelleyeceğine panelin kendi güncelleme ekranından kendisi karar verir; başka
bir şey gerekmez. alpha.99'dan henüz hiçbir şey bir kurulu sunucuda değil;
hiçbir şey çıkarılmaz. **Açık:** e-posta değiştirme hiçbir kurulu sunucuda
görülmedi. Aynı gün sahip, Bileşenler sayfası için önerilen bir yeniden tasarıma
baktı ve neden daha iyi olacağını sordu. İnceleme, mevcut sayfanın kurulu görünümü
zaten hatırladığını ve kataloğu katladığını gösterdi; bu yüzden kapsamlı yeniden
tasarım geri çekildi. Sahip, nelerin etkileneceğini adıyla söyleyen önerilen
kaldırma penceresini daha iyi buldu; bu, alpha.99'un değil, sonraki sürümün
adayıdır. Bu girdi için hiçbir metin ya da ekran değiştirilmedi. P0.1-P0.5
**kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya da ilerletmez.

### Bir bileşeni kaldırmak, Bileşenler'in ilk ziyareti ve Sunucu kurulumunun yeni yeri (D-037 değişikliği, 22 Ekim 2026)

v0.1.0-alpha.100 adayı için kaynakta; hiçbir şey kurulu bir sunucuda ölçülmedi.
Bir bileşeni kaldırmanın ne yaptığını birine anlatmadan önce bunu okuyun.

**Kaldırma penceresi.** Bileşenler → bir satırdaki kaldır (çöp kutusu) düğmesi "X
kaldırılsın mı?" penceresini açar. Pencere kaldırmanın bu sunucuda neyi
etkileyeceğini bir kez okur.

- *Okurken:* "X kaldırılınca bu sunucuda neyin etkileneceği okunuyor…" ve dönen
  simge. **Kim hareket eder:** kimse. Kaldır kullanılabilir kalır; okuma hiçbir
  şeyi değiştirmez.
- *Gösterdikleri:* önce "Bu sunucuda etkilenecekler" (Panel'in onun üzerinde
  barındırdıkları adıyla, en çok beşi ve ardından "+N tane daha"; certbot için
  onunla yenilenen ve yenilenmesi duracak sertifikalar — sahip kendi
  sertifikasını sunmuyorsa panelinki, sunucu kurulumunun verildiğini kaydettiği
  posta sunucusu sertifikaları, otomatik yenilenen site sertifikaları —; güvenlik
  duvarı motoru için panel güvenlik duvarının durumu (açık ve N açık port, kapalı
  ya da bilinmiyor) ve CelikPanel panel güvenlik duvarını artık uygulayamaz, değiştiremez ve geri yükleyemez; yüklenmiş kurallar sunucu yeniden başlayana dek kalabilir; WireGuard için artık bağlanamayacak VPN
  eşleri; vsftpd için Panel'in kaydettiği FTP hesapları; Redis,
  Valkey ve Memcached için CelikPanel'in onları hangi sitelerin kullandığını
  kaydetmediği; sunucu kurulumunun certbot'u ve güvenlik duvarı motorunu
  gerektirdiği; ona ihtiyaç duyan kurulu bileşenler; eksik bıraktığı hazır
  paketler; güvenlik duvarından istediği portlar; yalnız bunların hiçbiri yoksa "CelikPanel bu sunucuda X bileşenine bağlı başka hiçbir şey kaydetmiyor"), ardından "Silinenler"
  (kaldırma yolunun bu bileşen için yaptığı, paketler ve apt ile pacman'da paket
  yöneticisi komutu; bir veritabanı motoru için veritabanı dosyalarının paketin
  kaldırma betiğince silinebileceğini ve önce yedek alınmasını söyleyen bir uyarı
  satırı) ve "Yerinde kalanlar".
- *Barındırılanlar kaldırmayı engellediğinde:* "Bunlar varken CelikPanel X
  bileşenini kaldırmaz: önce taşıyın ya da silin." **Kim hareket eder:** yönetici.
  **Sonraki eylem:** adı geçen siteleri, veritabanlarını ya da e-posta adreslerini
  taşıyın veya silin (Alan Adları, Veritabanları, bir alan adının E-posta sekmesi).
  **Nasıl sürer:** pencereyi yeniden açın; Kaldır daha önce basılırsa Panel'in
  reddi (`SERVICE_HAS_DEPENDENTS`) yine onları adlandırır ve hiçbir şey
  değişmez.
- *Okuma başarısız olduğunda ya da 10 saniyeyi aştığında:* "X kaldırılınca bu
  sunucuda neyin etkileneceği okunamadı. Hiçbir şey değiştirilmedi. Yine de
  kaldırabilirsiniz, ama önce kontrol edin: Alan Adları ve Veritabanları sayfaları
  bu sunucuda neyin çalıştığını gösterir." ve Tekrar dene. Bu bilinmeyen bir
  sonuçtur; hata ya da ret değildir. **Kim hareket eder:** listeyi isterse yönetici:
  Tekrar dene (yalnız okur). Altında eski genel uyarı gösterilir. Panel'in kendi
  retleri Kaldır'a yine yanıt verir.
- *Silinen ve kalan olarak söyledikleri (koddan):* paketli bir bileşenin birimleri,
  varsa, durdurulur ve devre dışı bırakılır (birimi olmayan bir araçta — certbot,
  güvenlik duvarı motoru, phpMyAdmin, phpPgAdmin — durdurulacak bir şey yoktur);
  ardından apt (`apt-get purge -y --auto-remove`) paketlerini yapılandırma
  dosyalarıyla ve artık hiçbir şeyin ihtiyaç duymadığı, otomatik kurulmuş her
  paketle — yalnız onun için kurulanlar değil, sistemin tamamında — kaldırır;
  pacman (`pacman -Rns --noconfirm`) ise yapılandırma dosyaları ve başka hiçbir
  şeyin ihtiyaç duymadığı bağımlılıklarıyla kaldırır; apt'ta PHP-FPM ve PostgreSQL
  kurulu her sürümü de götürür; bir spam süzgeci Postfix'in süzgeç zincirinden
  çıkarılır; phpMyAdmin ve phpPgAdmin veritabanı araçlarının sunucusundan
  çıkarılır; Roundcube'un kaldırılması uygulama ağacını (ayarları ve adres defteri
  veritabanıyla) ve `/webmail/` kaydını siler, Nginx ve PHP-FPM paketleri kalır.
  Bu paket yöneticisinde bileşen için katalog paketi yoksa (pacman'da Redis,
  SpamAssassin, phpPgAdmin) pencere Kaldır'ın reddedileceğini ("bu sistemde henüz
  otomatik olarak kaldırılamaz") ve hiçbir şeyin değişmeyeceğini söyler; **kim
  hareket eder:** bileşen gitmek zorundaysa sunucu sahibi, işletim sisteminin
  paket yöneticisiyle. CelikPanel kendisi başka hiçbir şey silmez; bir paketin
  kendi kaldırma betiği o paketin oluşturduğu verileri silebilir. Tablonun
  tamamı D-037 değişikliğindedir.
- DNS motorları kendi akışlarını korur (Sunucu → DNS ve eş sunucular); yerel cron
  asla kaldırılmaz; Roundcube kalıntı temizliği kendi listesini korur.

**İlk ziyaret.** Bileşenler ilk seferde ve hatırlanan seçim olmadığında ya da
okunamadığında Kurulu görünümü açar. Hatırlanan "Katalog" yine kataloğu açar.
Kurulu olmayan Roundcube satırı, Panel kalıntı temizliğini önerdikçe Kurulu
görünümde kalır.

**Sunucu kurulumunun yeni yeri.** Sunucu → Sunucu kurulumu (`/server-setup`),
Bileşenler'in hemen altında: kurulumun durumu, sunucunun kullanım amacı, "Bu
sunucunun kurulumunu genişletin" ve kurulum sihirbazının bağlantısı. Pano'daki
"Sunucunun kullanım amacı" kartı oraya bağlanır. Ayarlar → Sunucu kurulumu'na
(`/settings?section=setup`) giden eski bir bağlantı ya da yer imi yeni sayfaya
ulaşır; Panel'in sunucu kurulumunun yönettiği bir DNS kaydı için verdiği
yönlendirme de oraya gösterir. Ayarlar'da Panel adresi ve HTTPS, Lisans ve
CelikPanel güncellemeleri kalır. Önceki gibi yalnız yöneticiler.

P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya da ilerletmez.

### Alpha.100 yayımından sonra kurulu sunucular (2026-10-22)

v0.1.0-alpha.100 22 Ekim 2026'da yayımlandı (sürüm 19:03:06Z'de, ardından indirme
portalı yaklaşık 19:16Z'de). **Kim işlem yapar:** sahip; her sunucuyu ne zaman
güncelleyeceğine panelin kendi güncelleme ekranından kendisi karar verir; başka
bir şey gerekmez. alpha.99 ya da alpha.100'den henüz hiçbir şey bir kurulu
sunucuda değil; hiçbir şey çıkarılmaz. **Açık:** yeni kaldırma penceresi, Kurulu
görünümün önce açılması ve Sunucu kurulumunun yeni yeri hiçbir kurulu sunucuda
görülmedi. Aynı gün sahip Eylül çekme isteklerinin kapatılmasını onayladı:
53'ünün tamamı (#151–#203) #204 numaralı çekme isteği (alpha.81) aracılığıyla
zaten `main`'deydi ve bu kanıtla kapatıldı; açık çekme isteği kalmadı. Bu girdi
için hiçbir metin ya da ekran değiştirilmedi. P0.1-P0.5 **kısmi** kalır; bu girdi
hiçbir şeyi kapatmaz ya da ilerletmez.

### Alpha.100'deki kurulu sunucular: sahibin baktıkları ve araçlarıyla birlikte hizmet olan hazır paketler (D-034 değişikliği, 2026-10-22)

22 Ekim 2026'da sahip iki kurulu sunucuya da v0.1.0-alpha.100'de baktı. Sürümü
hazırlayan kişi iki sunucuda da hiçbir şey ölçmedi.

- **Boston.** Kenar çubuğunda Sunucu altındaki Sunucu kurulumuna, Pano'da onu açan
  kullanım amacı düğmesine, PostgreSQL'in kaldırma penceresine ve Hesabım'daki
  E-posta adresim kartına bakıldı. **Kim işlem yapar:** kimse; bunlar gözlemdir ve
  v0.1.0-alpha.101 adayı onları değiştirmez.
- **Frankfurt: kurulu paketlerin pencereleri ve tek bileşenli paketler.** Kurulu bir
  pakete basınca açılan pencere her parçanın yanında "Zaten kurulu" diyor ve
  Doğrula sunuyordu. Veritabanı kategorisinde kendi satırlarının yanında, her biri
  tek bileşenli "PostgreSQL" ve "MariaDB" paketleri, ayrı eklentiler olarak da
  phpPgAdmin ve phpMyAdmin vardı; sahip bu paketleri gereksiz buldu ve paketin bir
  hizmet ile ona eşlik eden araçlar olduğuna karar verdi (D-034 değişikliği).
  **v0.1.0-alpha.101 adayı için kaynakta:** veritabanı paketleri "PostgreSQL +
  phpPgAdmin" ve "MariaDB + phpMyAdmin"dir (her biri aracının üzerinde çalıştığı
  Nginx ve PHP-FPM ile), eklentiler kaldırıldı ve pencere her parçanın kendi
  durumunu ve sürümünü söyler.
- **Frankfurt: phpMyAdmin'in sürümü.** Satır, dar sütunun kırptığı biçimde
  "5.2.2-really…" okunuyordu. Debian'daki bir "really" sürümü gerçekte dağıtılan
  sürümü "really"den sonra yazar; kısa biçim artık onu gösterir
  (`5.2.2-really5.2.1-1` için 5.2.1) ve tam sürüm ipucunda ve bileşen sayfasında
  kalır (D-036 notu). Sunucuda yanlış olan bir şey yoktu; yalnız kısa biçim
  yanlıştı.

**Kurulu bir paketin penceresinin söyledikleri (alpha.101 adayı).** Bileşenler →
kurulu bir hazır paket çipi:

- *Kurulu ve doğrulandı:* her parça satırının durumu ve sürümüyle ("Çalışıyor ·
  1.26.3", "Kurulu · 5.2.1"), ipucunda tam sürüm, ve Kapat. **Kim işlem yapar:**
  kimse. Bir posta paketi ayrıca, posta profili kurulumunu yeniden çalıştıran
  Onar'ı sunar; eksik olanı tamamlar ve hiçbir şeyi kaldırmaz.
- *Kurulu, doğrulanmadı (bir parça çalışmıyor):* çalışmayan parça bunu satırının
  kırmızısıyla söyler ("Durdu") ve pencere şunu der: "Yukarıdaki parçalardan biri
  çalışmıyor. Onu aşağıdaki satırından başlatın; sayfanın üstündeki Yeniden tara
  bileşenleri yeniden okur. Bu pencere sunucuda hiçbir şeyi değiştirmez." **Kim
  işlem yapar:** yönetici. **Sonraki eylem:** o bileşeni satırından başlatmak (ya
  da neden durduğuna kendi sayfasında bakmak). **Nasıl sürer:** panel başlatmadan
  sonra bileşenleri okur, Yeniden tara ile hemen okur; paket o zaman kurulu ve
  doğrulanmış olur. Artık Doğrula düğmesi yoktur.
- *Bu sistem bir parçayı sunmadığı için engelli:* çip hangi parça olduğunu söyler
  (Arch'ta "phpPgAdmin bu sistemde kullanılamıyor"). **Kim işlem yapar:** bu paket
  bu sistemde kurulamaz; sunulan bileşenler kendi satırlarından yine kurulabilir.
  Hiçbir şey yarım kurulmaz.
- *Bir paketin kurulumu:* değişmedi — pencere korunanları, gerekmeyenleri (web'e
  Apache hizmet ederken Nginx) ve kurulacakları sıralar, sonra bileşenleri birer
  birer kurar ve ilk hatada nedeni ve Devam et ile durur.

Kurulu paneller yalnız sahiplerince, panelin kendi güncelleme ekranından
güncellenir. P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya da
ilerletmez.

### Alpha.101 yayımından sonra kurulu sunucular (2026-10-22)

v0.1.0-alpha.101 22 Ekim 2026'da yayımlandı (sürüm 23:13:34Z'de, ardından indirme
portalı yaklaşık 23:22Z'de). **Kim işlem yapar:** sahip; her sunucuyu ne zaman
güncelleyeceğine panelin kendi güncelleme ekranından kendisi karar verir; başka
bir şey gerekmez. Sahip hem Boston'a hem Frankfurt'a alpha.100'de bakmıştı;
alpha.101 henüz hiçbir kurulu sunucuda değil; hiçbir şey çıkarılmaz. **Açık:**
yeniden adlandırılan veritabanı paketleri, kurulu paketin penceresi ve Frankfurt'un
phpMyAdmin satırındaki düzeltilmiş sürüm hiçbir kurulu sunucuda görülmedi; sahibin
alpha.101 gözlemi güncelledikten sonra gelir. Kurulum planının iletişim e-postası
gereksinimi her sunucu planı için geçerli; bu bir karara bırakıldı. Bu girdi için
hiçbir metin ya da ekran değiştirilmedi. P0.1-P0.5 **kısmi** kalır; bu girdi
hiçbir şeyi kapatmaz ya da ilerletmez.

### Kurulumda yöneticinin e-postası (D-021 değişikliği, 2026-10-23)

v0.1.0-alpha.102 adayının kaynağında (yayımlanmadı). Sahip iletişim e-postasının
her sunucu planında zorunlu kalmasına karar verdi: ilk kurulum her zaman panelin
HTTPS sertifikasını ister ve sertifika yetkilisi yöneticinin adresini iletişim
adresi olarak ister. Kurucu artık bu adresi kurulum planı ve sertifika isteğiyle
aynı kurala göre denetler; böylece yazım hatası yönetici oluşturulurken yakalanır.

- **Kurucunun isteminde yazarken.** **Ne oldu:** adres sertifika yetkilisinin
  kabul edeceği bir adres değil (örneğin `ali`, `ali@`, `ali@localhost`). **Kim
  işlem yapar:** kurulumu yapan kişi. **Sonraki eylem:** aynı isteme
  siz@ornek.com gibi gerçek bir adres yazmak. **Nasıl devam eder:** kurucu yeniden
  sorar ve sürer; hiçbir şey geri alınmaz, yazılan değer yazdırılmaz.
- **Kimlik bilgisi dosyası (`CELIKPANEL_ADMIN_CREDENTIALS_FILE`).** **Ne oldu:**
  kurucu hiçbir şey kurmadan durur ve dosyaya dokunulmadığını söyler. **Kim işlem
  yapar:** kurulumu yapan kişi. **Sonraki eylem:** dosyayı düzeltmek (panelin
  kabul ettiği bir kullanıcı adı, siz@ornek.com gibi gerçek bir e-posta adresi, en
  az 8 karakterlik, büyük harf, küçük harf ve - _ . ! gibi bir özel karakter
  içeren bir parola). **Nasıl devam eder:** aynı kurulum komutunu yeniden
  çalıştırmak.
- **Eski geçersiz adresi olan mevcut bir kurulum.** Güncellemede hiçbir şey
  değişmez; Sunucu kurulumu ekranının iletişim engeli ve "Hesabım’ı aç" düğmesi
  düzeltme yolu olarak kalır.

Yaklaşan kabul, yayımlanmış bir iddia değil: Beta 1'de sahip temiz ilk kurulum
denemesi için iki sunucuyu da silip yeniden kuracak; bu denetim gerçek bir
kurulumda ilk kez orada görülecek. Kurulu panelleri yalnız sahipleri, panelin
kendi güncelleme ekranından günceller. P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir
şeyi kapatmaz ya da ilerletmez.

### Alpha.102 yayımından sonra kurulu sunucular (2026-10-23)

v0.1.0-alpha.102 23 Ekim 2026'da yayımlandı (sürüm 09:50:14Z'de, ardından indirme
portalı yaklaşık 10:02Z'de). **Kim işlem yapar:** sahip; her sunucuyu ne zaman
güncelleyeceğine panelin kendi güncelleme ekranından kendisi karar verir; başka
bir şey gerekmez. Sahip Boston'ı ve Frankfurt'u en son alpha.100'de gözlemledi;
alpha.101 ve alpha.102 portalda ve ikisinden birini çalıştırdığı bilinen bir kurulu
sunucu henüz yok; hiçbir şey çıkarılmaz. **Açık:** kurucunun e-posta denetimi
hiçbir kurulu sunucuda ve hiçbir gerçek ilk kurulumda görülmedi; sahibin
alpha.102 gözlemi güncelledikten sonra gelir, Beta 1'de iki sunucunun temiz
yeniden kurulması yaklaşan kabul adımıdır, yayımlanmış bir iddia değil. Kurulum
planının iletişim e-postası gereksinimi karara bağlandı (zorunlu kalır ve
kurulumda denetlenir). Bu girdi için hiçbir metin ya da ekran değiştirilmedi.
P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya da ilerletmez.

### Alpha.100'deki kurulu sunucular: Frankfurt'ta eski teklif, Boston'da boş kart (D-035 değişikliği, 2026-10-23)

Sahibin 23 Ekim 2026'da, iki sunucu da alpha.100'deyken gördükleri ve
v0.1.0-alpha.103 adayında kaynakta değişenler (yayımlanmadı; kurulu bir sunucuda
hiçbir şey ölçülmedi).

- **Frankfurt: alpha.102 yayımdayken güncelleme ekranı alpha.101'i sundu.** Kenar
  çubuğu "Update available · v0.1.0-alpha.101" diyordu; açılan ekran, "Check for
  updates"e basılana kadar 12 saatlik zamanlamanın sonucu olan alpha.101'i sundu.
  Sahip ardından Frankfurt'u kendisi alpha.102'ye güncelledi; güncelleme başarılı
  oldu. **Artık:** Ayarlar → CelikPanel güncellemeleri açılınca, bilinen sonuç on
  dakikadan eskiyse ve otomatik denetim açıksa yeniden denetlenir. **Kim işlem
  yapar:** kimse. **Ne görünür:** "celikpanel.net'te en yeni sürüm
  denetleniyor…", "Bu denetimden önce bilinen: v0.1.0-alpha.101 sürümü var (13 saat
  önce bulundu).", "Güncelleme düğmesi bu yanıtı bekler, en çok bir dakika kadar.
  Hiçbir işlem kendiliğinden başlamaz."; ardından en yeni sürüm; kenar çubuğu ve
  Ayarlar öğesi onu izler. **Denetleyemezse:** teklif yaşıyla kalır; başarısız bir
  denetim mevcut satırını korur ("Son otomatik denetim: az önce — sürüm sunucusundan
  (celikpanel.net) doğrulanmış bir yanıt alınamadı."); karşılanmayan bir koşul bunu
  söyler ("Açılışta yeniden denetlenmedi, çünkü bu sunucuda bir saatten kısa süre
  önce bir güncelleme başlatıldı." ya da "Açılışta yeniden denetlenmedi: sunucuda
  başka bir değişiklik sürüyordu."), yanıtsız kalan denetim "Açılışta yapılan
  denetim zamanında yanıt vermedi; bu yüzden sonucu bilinmiyor." der, yanıtı okunamayan denetim (panel bir hatayla ya da okunamayan bir yanıtla döndü) "Açılışta yapılan denetim okunamadı: panel bir hatayla ya da okunamayan bir yanıtla döndü." der; her birinin
  ardından "Gösterilen, son denetimin sonucudur (13 saat önce); şimdi de
  denetleyebilirsiniz." gelir. **Otomatik denetim kapalıyken:** hiçbir şey sorulmaz;
  teklif "Son denetim: 13 saat önce." der ve sonraki satır "Güncellemeleri
  denetle"yi gösterir. Başlat, bir şey kurulmadan önce tam hedefi yine yeniden
  denetler.
- **Boston: alpha.102 güncellemesi hiçbir şeyi değiştirmeden durdu ve kart boştu.**
  Bildirim, güncellemenin sunucunun paket yöneticisi meşgul olduğu için kurulu
  sürümü değiştirmeden durduğunu ve Ayarlar'daki kartın paket yöneticisinin ne
  zaman boşaldığını söyleyeceğini yazıyordu (T+01:58). Bildirim açıkken kart
  yalnız "Kurulu: v0.1.0-alpha.100 · build 3eeff2456179", "Teknik ayrıntılar" ve
  anahtarı gösterdi; kenar çubuğu ve Ayarlar öğesi "Güncelleme var ·
  v0.1.0-alpha.102" diyordu. Bu, canlı görülen ikinci paket yöneticisi duruşudur
  (ilki alpha.95'te Frankfurt; Ubuntu ve Debian'ın otomatik güncellemeleri).
  **Neden:** kart, güncelleme kilidi tutulurken durum satırını, teklifi, önceki
  denemeyi ve hazırlık okumasını gizliyordu; başarısız bir sonucun bildirimi de
  kapatılana kadar bu kilidi tutar. **Artık, o bildirim açıkken:** kart teklifi,
  "Bu sürüme yapılan önceki güncelleme kurulu sürümü değiştirmeden durdu" başlığını
  "Sunucunun paket yöneticisi meşguldü …" ile, kendi okumasından paket
  yöneticisinin durumunu ("Paket yöneticisi hâlâ meşgul. Bu kart kendiliğinden
  yeniden denetler …", ardından "Paket yöneticisi işini bitirdi. Güncelleme yeniden
  başlatılabilir.") ve en üstte şunu gösterir: "Önce durdurulan güncellemeyle
  ilgili bildirimi kapatın ("Bildirimi kapat"); ardından bu düğme v0.1.0-alpha.102
  güncellemesini başlatır. Hiçbir işlem kendiliğinden başlamaz." **Kim işlem
  yapar:** sahip; bildirimi kapatır ve paket yöneticisi işini bitirince güncelleme
  düğmesine basar. **İş nasıl sürer:** hiçbir şey kendiliğinden başlamaz; kartın
  sessiz yeniden okuması yalnız okur. Bildirim kapanınca, bilinen sonuç on
  dakikadan eskiyse kart en yeni sürümü denetler (başlatmadan sonraki bir saat
  içinde Panel bunu atlanmış olarak yanıtlar ve "Güncellemeleri denetle" hemen
  okur).

Değişmeyenler: hiçbir şey kendiliğinden kurulmaz; Agent, güncelleyici ve şema (44).
P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya da ilerletmez.

### Alpha.103 yayımından sonra kurulu sunucular (2026-10-23)

v0.1.0-alpha.103 23 Ekim 2026'da yayımlandı (sürüm 14:08:46Z'de, ardından indirme
portalı yaklaşık 14:17Z'de). **Kim işlem yapar:** sahip; her sunucuyu ne zaman
güncelleyeceğine panelin kendi güncelleme ekranından kendisi karar verir; başka
bir şey gerekmez. Sahibin ekran görüntülerine göre: Frankfurt'u sahip alpha.100'den
alpha.102'ye başarıyla güncelledi; Boston'ın alpha.102 güncellemesi paket yöneticisi
meşgul olduğu için hiçbir şey değişmeden durdu ve Boston bilindiği kadarıyla hâlâ
alpha.100'de. alpha.103'ü çalıştırdığı bilinen bir kurulu sunucu yok; hiçbir şey
çıkarılmaz. **Açık:** açılış denetimi ve durdurulan güncelleme için dolu kart
hiçbir kurulu sunucuda ve gerçek bir sürüm sunucusuna karşı görülmedi; sahibin
alpha.103 gözlemi güncelledikten sonra gelir (paket yöneticisi boşalınca Boston'ın
yeniden denemesi dahil), Beta 1'de iki sunucunun temiz yeniden kurulması yaklaşan
kabul adımıdır, yayımlanmış bir iddia değil. alpha.103 sürüm notlarındaki
bilinen eksikler açık kalır. Bu girdi için hiçbir metin ya da ekran değiştirilmedi.
P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ya da ilerletmez.

### alpha.103'teki Frankfurt: PHP-FPM 8.4'ü kaldırmak phpMyAdmin'i götürdü ve web postasını durdurdu; alpha.104'te kaldırmalar ve PHP araçları (D-037 değişikliği, 23 Ekim 2026)

23 Ekim 2026'da ne oldu (Frankfurt, Debian 13, alpha.103), sahip ne yaptı ve
v0.1.0-alpha.104 adayında kaynakta ne değişti (yayımlanmadı; kurulu bir sunucuda
hiçbir şey ölçülmedi).

**Ne oldu.** PHP-FPM 8.6, 8.5 ve 8.4 kuruluydu (8.4 Debian 13'ün kendi PHP'si);
phpMyAdmin, phpPgAdmin ve Roundcube kuruluydu, Web postası paketi tamdı. Sahip sürüm
listesinden PHP-FPM 8.4'ü kaldırdı. Pencere yalnızca sitelerin denetleneceğini
söylüyordu. İki dakika sonra phpMyAdmin "Kurulu değil" idi, web postası "doğrulanmadı —
Roundcube kurulu, ama Unix soketi çalışma ortamı hazır değil" diyor ve "Web postasını
onar" sunuyordu. Arada başka hiçbir şey yapılmamıştı. Sunucunun apt geçmişi (sahip
salt-okur komutlarla okudu) nedeni gösteriyor: Agent PHP 8.4 paketlerinde
`apt-get purge -y --auto-remove` çalıştırdı ve apt ayrıca phpmyadmin'i
(4:5.2.2-really+dfsg-1+deb13u1), dağıtımın php-fpm, php-mysql, php-mbstring,
php-pgsql ve php-xml paketlerini, php8.4-readline'ı, dbconfig-common'ı,
dbconfig-mysql'i ve yaklaşık 35 kütüphaneyi de sildi. phpPgAdmin kurulu kaldı. Üç
araç da `php8.4-fpm.sock` üzerinden sunuluyordu (8.5 ve 8.6 kurulurken nginx
yapılandırmaları yeniden yazılmamıştı); bu yüzden web postası ve phpPgAdmin yanıt
vermez oldu, phpPgAdmin yine de "Kurulu" görünüyordu.

**alpha.103'te (sahibin yaptığı; sahip işletir, panelden).** **Kim harekete geçer:**
sahip. 1. Bileşenler → PHP-FPM → sürümler'den PHP-FPM 8.4'ü yeniden kurun. Bu 8.4
soketini geri getirir; bir PHP sürümü kurmak araçların yapılandırmasını yeniden
yazmaz, bu yüzden web postası ve phpPgAdmin değişmeden yeniden yanıt verir.
**Doğrulandı:** bundan sonra Bileşenler ekranı Web postası ✓ ve "doğrulanmadı"
olmadan Roundcube gösterdi (sahibin 23 Ekim 2026 ekran görüntüsü, 19:56 Yeniden
tara). phpPgAdmin'in kendi sağlığı o anda ayrıca doğrulanmadı. 2. alpha.103'te **"Web
postasını onar"a basmayın**: Roundcube'u en yeni PHP soketine (8.6) taşır. 3.
**alpha.103'te phpMyAdmin'i yeniden kurmayın**: kurulumu veritabanı araçlarının
yapılandırmasını yeniden yazar ve phpMyAdmin ile phpPgAdmin'i en yeni PHP soketine
(8.6) taşır. alpha.104'ü bekleyin.

**alpha.104'ten sonra (sahip işletir).** **Kim harekete geçer:** sahip.
1. Paneli kendiniz, panelin kendi güncelleme ekranından alpha.104'e güncelleyin.
   **Görmeniz gereken:** panel güncellenince hiçbir şey taşınmaz; her araç
   yapılandırmasının adını verdiği PHP sürümünde kalır (Frankfurt'ta 8.4).
2. Bileşenler'i açın ve önce **Yeniden tara**'ya basın. **Görmeniz gereken:**
   Roundcube ve phpPgAdmin "Kurulu"; PHP-FPM → sürümler'de 8.4'ün yanında
   "Kullanan: phpPgAdmin, Roundcube" (ve varsa siteler). **Bir araç "Hazır değil"
   diyorsa** (PHP sürümü çalışmıyor ya da artık kurulu değil), o aracın **Yönet → PHP
   sürümü** bölümünü açın, kurulu bir sürüm seçin ve "PHP x.y kullan"a basın; "artık
   PHP x.y üzerinde çalışıyor ve orada yanıt verdi" yazısını bekleyin. Bunu 3.
   adımdan önce yapın.
3. phpMyAdmin'i yeniden kurun (satırından ya da "MariaDB + phpMyAdmin" paketinden).
   **Görmeniz gereken:** phpMyAdmin "Kurulu" ve çalışıyor. PHP 8.4'e geri döner,
   çünkü araçların yapılandırmasındaki eski satırı hâlâ 8.4'ü adlandırır ve panel
   PHP 8.4 eklentilerinin kurulu olmasını sağlar. **Not:** apt, phpMyAdmin'in
   bağımlılıklarıyla birlikte üretici deposundan daha yeni php-* meta paketlerini
   alabilir; bunların varsayılan PHP'si başka bir sürüm olabilir. Siz Yönet
   penceresinde başka bir seçim yapana dek phpMyAdmin 8.4'te çalışır. **Yanıt
   vermiyorsa:** phpMyAdmin'in Yönet → PHP sürümü bölümünü açın; kart hangi sürümde
   çalıştığını ve o PHP'nin çalışıp çalışmadığını söyler; çalışan bir sürüm seçin.
   **Başka bir aracın PHP'si ilgi istiyorsa** (örneğin phpPgAdmin'in sürümü
   kaldırıldıysa), phpMyAdmin yine kurulur ve bir uyarı o aracı ve çaresini söyler
   (aracın Yönet penceresinde kurulu bir PHP sürümü seçin).
4. İsteğe bağlı: araçları her aracın Yönet → PHP sürümü bölümünden başka bir sürüme
   taşıyın. PHP-FPM 8.4'ü daha sonra kaldırmak, hiçbir şey değişmeden, o anda
   sunucuda denetimin bulduğu her şey yüzünden reddedilir — hâlâ 8.4'te olan siteler
   ve araçlar ile paket yöneticisinin ayrıca kaldıracağı paketler — ve pencere
   bunları ve önce ne yapılacağını adıyla söyler.

**alpha.104'te ne değişir.** Her kaldırma önce, hiçbir şeyi değiştirmeden paket
yöneticisine neyi kaldıracağını sorar; kaldırmanın adını söylemediği bir şeyi
kaldıracaksa (başka bir bileşen, bu sürümün dağıtımdaki kendi paketi, ona bağlı
paketler) kaldırma adlarıyla reddedilir ve hiçbir şey durdurulmaz ya da kaldırılmaz.
Kaldırma pencereleri bunu düğmeden önce gösterir:

- **Neyi kaldırır:** "Paket yöneticisi bu kaldırmayı denetledi: tam olarak şu N
  paketi kaldırır." ve liste.
- **Neden reddedilir:** "Paket yöneticisi bu kaldırmanın adını söylemediği paketleri
  de kaldıracaktı; bu yüzden CelikPanel kaldırmayı reddeder ve hiçbir şey değişmez:",
  sonra örneğin "phpmyadmin, phpMyAdmin bileşenine ait: önce phpMyAdmin bileşenini
  kaldırın ya da PHP-FPM 8.4 bileşenini tutun.", "php-fpm — dağıtımın kendi paketi —
  buna bağlı: PHP-FPM 8.4, bu sistemin varsayılanı. Onu tutun ya da bunun yerine
  bileşenin tamamını kaldırın.", "php-mysql, PHP-FPM 8.4 bileşenine bağlı.
  Gerekmiyorlarsa sunucu yöneticisi önce onları paket yöneticisiyle kaldırır;
  gerekiyorsa PHP-FPM 8.4 bileşenini tutun." O zaman Kaldır sunulmaz.
- **Bir PHP sürümündeki araçlar:** "phpPgAdmin, Roundcube, PHP 8.4 üzerinde çalışıyor
  ve çalışmaz hâle gelir. Önce onları başka bir PHP sürümüne taşıyın ya da bu sürümü
  tutun." Yalnız araçlar engelliyorsa pencere "PHP [8.6] sürümüne taşı, sonra kaldır"
  seçeneğini sunar: her araç taşınır ve denenir, sonra sürüm kaldırılır; sürerken:
  "Araçlar tek tek PHP 8.6 sürümüne taşınıyor: … Bu birkaç dakika sürebilir; bu arada
  bir şey yapmanız gerekmiyor." Bir taşıma başarısız olursa hiçbir şey kaldırılmaz ve
  pencere örneğin şunu söyler: "phpPgAdmin artık PHP 8.6 üzerinde çalışıyor ve orada
  yanıt verdi. Roundcube, PHP 8.6 üzerinde çalışmadı ve yeniden PHP 8.4 üzerinde
  çalışıyor. Neden: … PHP 8.4 kaldırılmadı."
- **Bir PHP sürümündeki siteler:** "PHP 8.4 üzerinde çalışan siteler (2): a.example,
  b.example. Önce her sitenin ayarlarından onları başka bir sürüme taşıyın." ve
  "Alan Adları'nı aç".
- **Denetim çalışamadığında:** "Başka bir paket işlemi sürüyor; bu yüzden paket
  yöneticisine şimdi sorulamadı. Yine de Kaldır'a basabilirsiniz: o anda yeniden
  denetlenir ve adını söylemediği bir şeyi kaldıracaksa reddedilir." (ya da "Paket
  yöneticisinin yanıtı okunamadı. …"). Başarısız bir okuma kaldırmayı asla tutmaz.
- **PHP-FPM sürüm listesi** her sürümü kimin kullandığını söyler ("Kullanan: 3 site,
  Roundcube" / "Hiçbir site ya da araç kullanmıyor").
- **PHP'si eksik bir PHP aracı** "Hazır değil" der ve "PHP 8.4 çalışmıyor; bu yüzden
  yanıt veremiyor. PHP-FPM 8.4 sürümünü başlatın ya da Yönet'te başka bir PHP sürümü
  seçin." ya da "Artık kurulu olmayan PHP 8.4 üzerinde çalışıyor; bu yüzden yanıt
  veremiyor. Yönet'te kurulu bir PHP sürümü seçin." yazar.
- **Bir aracın Yönet → PHP sürümü bölümü** "phpPgAdmin, PHP 8.4 üzerinde çalışıyor."
  der, yalnız diğer kurulu sürümleri sunar ve taşırken: "phpPgAdmin, PHP 8.6
  sürümüne taşınıyor: ihtiyaç duyduğu PHP eklentileri eksikse kuruluyor, web
  sunucusu denetlenip yeniden yükleniyor, sonra phpPgAdmin aracının yanıt verdiği
  deneniyor. Bu birkaç dakika sürebilir; bu arada bir şey yapmanız gerekmiyor.";
  sonra "phpPgAdmin artık PHP 8.6 üzerinde çalışıyor ve orada yanıt verdi." ya da
  "phpPgAdmin, PHP 8.6 üzerinde çalışmadı; bu yüzden yeniden PHP 8.4 sürümüne
  alındı. Neden: …". Kaybolan bir yanıt taşınıp taşınmadığının bilinmediğini söyler
  ve kart güncel sürümü yeniden okur.
- **Ret kodları:** REMOVAL_WOULD_REMOVE_OTHERS, REMOVAL_TOOLS_BOUND,
  REMOVAL_SIMULATION_FAILED ("sunucu yöneticisi sunucuda paket yöneticisinin kendi
  tutarlılık denetimini çalıştırır"), REMOVAL_PLAN_CHANGED (denetim ile kaldırma
  arasında başka bir paket işlemi çalıştı; hiçbir şey kaldırılmadı ve durdurulan
  hizmetler önceki durumlarına geri kondu; pencereyi yeniden açın), REMOVAL_CHECK_UNAVAILABLE,
  REMOVAL_UNKNOWN_AFTER_MOVES, PHP_TOOL_MOVE_FAILED, PHP_TOOL_PROBE_FAILED,
  PHP_TOOL_EXTENSIONS_FAILED, PHP_TOOL_CONFIG_REJECTED, PHP_TOOL_CONFIG_OWNER_EDITED,
  PHP_VERSION_NOT_RUNNING, PHP_TOOL_NOT_INSTALLED, PHP_TOOL_UNSUPPORTED.
- **Bağımsız incelemeden sonraki düzeltmeler (aynı aday).**
  - **Paket yöneticisi kaldırmayı kabul etmeden hiçbir araç taşınmaz.** "Onları
    …'e taşı, sonra kaldır" önce aynı sürüm için paket yöneticisine kaldırmanın
    neyi alacağını sorar; yanıt gelmedikçe ve başka bir şey almıyorsa hiçbir şeyi
    taşımaz. Aksi hâlde: "Hiçbir araç taşınmadı, hiçbir şey kaldırılmadı: bu sürümü
    kaldırmanın neyi alacağı şu an paket yöneticisine sorulamadı (başka bir paket
    işlemi çalışıyor olabilir). Biraz bekleyip yeniden deneyin."
    (REMOVAL_CHECK_UNAVAILABLE) ya da ayrıca alacağı paketler
    (REMOVAL_WOULD_REMOVE_OTHERS). Pencere taşımayı yalnız kendi denetimi yanıt
    aldığında sunar.
  - **Araçlar taşındı, sonra kaldırma reddedildi ya da yanıtı kayboldu.** Pencere
    ikisini de söyler: "… artık PHP 8.6 üzerinde çalışıyor ve orada yanıt verdi.",
    ret ve "PHP 8.4 kaldırılmadı."; kaldırmanın yanıtı kaybolduysa: "PHP 8.4
    sürümünün kaldırılıp kaldırılmadığı bilinmiyor: yanıt gelmedi. Liste sürümleri
    yeniden okur; yeniden denemeden önce ona bakın." (REMOVAL_UNKNOWN_AFTER_MOVES).
    Sürümler, denetim ve bileşenler yeniden okunur. Kaldırma isteği bir istek
    kimliği taşır (D-029): kaybolan yanıt bir kez yeniden sorulur, asla iki kez
    çalışmaz.
  - **Kurulu sürümler okunamadı.** "Kurulu PHP sürümleri şu an okunamadı;
    araçların nereye taşınabileceği bilinmiyor. Hiçbir şey değiştirilmedi." ve
    Yeniden dene; "Başka PHP sürümü kurulu değil" yalnız sürümler okunduğunda
    söylenir.
  - **Aracın PHP eklenti paketleri sürümü için eksik.** Satır "Hazır değil" der:
    "PHP 8.4 için bu aracın ihtiyaç duyduğu PHP eklenti paketleri eksik; bu yüzden
    çalışmayabilir. Yönet’i açıp PHP 8.4 sürümünü yeniden seçin: taşıma onları
    kurar ve aracı dener."; kart aynı sürümü yeniden sunar. Okunan kurulu
    paketlerdir, PHP'nin onları yüklediği değil; taşımanın kanıtı yüklenen
    eklentileri aracın kendi PHP-FPM'i üzerinden denetler.
  - **Taşımanın neden başarısız olduğu okurun dilinde.** Örneğin "PHP 8.6 için
    pgsql PHP eklentileri eksik", "sayfası HTTP 502 durum koduyla yanıt verdi",
    "web sunucusu (nginx) yeni yapılandırmayı reddetti"; ekranın bilmediği bir
    neden alıntılanır: "sunucunun söylediği: …". Önceki yapılandırma tam geri
    konamadığında cümle hangi adımın başarısız olduğunu söyler: "the previous
    configuration could not be put back (…)", "… was put back, but nginx rejected
    it (…)" ya da "… but nginx did not reload (…)" (sunucunun kendi sözü).
  - **Başka bir aracın PHP sorunu uyarıdır.** Başka bir aracın PHP'si ilgi
    isterken phpMyAdmin ya da phpPgAdmin kurmak onu kurar ve o aracı ve çaresini
    söyleyen bir uyarı gösterir.
  - **Sahibin düzenlemesinin üzerine yazılmaz (D-022).** CelikPanel dışında
    (CelikPanel'in yazdığı biçimin ötesinde) değiştirilmiş bir veritabanı araçları
    ya da web postası yapılandırması yeniden üretilmez: yanıt dosyayı adlandırır ve
    sunucu yöneticisinin PHP sürümünü o dosyada ayarlayacağını ya da CelikPanel'in
    kendisininkini yazması için dosyayı kaldıracağını söyler
    (PHP_TOOL_CONFIG_OWNER_EDITED). Veritabanı araçları yapılandırması atomik
    yazılır; nginx reddederse önceki, kipi ve sahibiyle geri konur.
  - **Bir kaldırmanın ya da kurulumun neyi alabileceği.** Bir bileşen kaldırma,
    başka PHP sürümlerinin eklenti paketlerine (siteler kullanıyor olabilir) ve
    zaten kullanılmayan paketlere dokunmaz. Bir kurulum (bileşen, aracın PHP
    eklentileri) önce benzetilir; herhangi bir paketi kaldıracaksa onları
    adlandırarak reddedilir.

Değişmeyenler: siteler PHP sürümlerini hâlâ kendi ayarlarından seçer; hiçbir şey bir
aracı kendiliğinden taşımaz; güncelleyici ve şema (44). Açık: kurulu bir sunucuda
hiçbir şey ölçülmedi; Frankfurt'ta phpPgAdmin'in sağlığı ayrıca doğrulanmadı;
üretici deposunun daha yeni php-* meta paketleri, dağıtım paketlerinin hangi PHP'ye
bağlı olduğunu değiştirebilir. P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi
kapatmaz ya da ilerletmez.

### Pakette sürüm seçmek; seçtiğinizden fazlasını getiren kurulumlar; kurulumdan sonra hazır olmayan bir araç (D-034 değişikliği, 24 Ekim 2026)

v0.1.0-alpha.105 adayı için kaynakta (yayımlanmadı; kurulu bir sunucuda hiçbir şey
ölçülmedi). **Aşağıdaki her durumda işlem yapan:** yönetici, Bileşenler'den.
Sunucuda bir şey yapmak gerekmez.

- **Pencere seçmediğiniz paketleri listeler.** "Bu, seçmediğiniz paketleri de
  kurar:" onları bir gerekçeyle adlandırır; örneğin başka bir PHP sürümü (seçtiğiniz
  PHP'nin yanına kurulur ve sistemle güncellenir) ya da Apache (başka bir web
  sunucusu; CelikPanel Nginx üzerinden sunar, Apache de kurulur ve 80 numaralı
  bağlantı noktasını kullanmaya çalışabilir). Kur bekler. **Sonraki eylem:** "Okudum;
  bu paketleri de kur." kutusunu işaretleyip Kur'a basın ya da Değiştir'e basıp
  önerilen sürümü (veya başka birini) seçin; liste kalkar. **Nasıl sürer:** kurulum
  Kur'a bastığınızda başlar; ondan önce hiçbir şey değişmez.
- **Seçilen bir PHP sürümü reddedilir.** Örneğin "phpPgAdmin burada PHP 8.6
  üzerinde çalışamaz: php8.6-pgsql bu sunucunun depolarında yok. PHP-FPM için başka
  bir PHP sürümü seçin." Hiçbir şey değişmedi. **Sonraki eylem:** Değiştir'e basıp
  başka bir sürüm seçin. "… PHP 8.5 genellikle çalışır, ama dağıtım bunu sınamaz.
  Devam edebilirsiniz." gibi bir uyarı sizi durdurmaz.
- **"Denetlenemedi".** Okuma başarısız oldu ya da paket yöneticisi meşguldü. Kur
  tutulmaz: sunucu kurmadan hemen önce yeniden denetler ve onaylamadığınız bir paket
  gelecekse hiçbir şey kurmadan reddeder. **Sonraki eylem:** kurun ya da listeyi
  önce görmek için biraz bekleyip pencereyi yeniden açın.
- **Kurulum sunucuda reddedildi.** Yanıt onaylanmamış paketleri adlandırır; hiçbir
  şey kurulmadı. **Sonraki eylem:** pencereyi yeniden açın, listeyi okuyup onaylayın
  ya da başka bir sürüm seçin.
- **Bir araç kurulumdan sonra "Hazır değil" okunur.** phpMyAdmin, phpPgAdmin ya da
  Roundcube kuruldu ama eklentileri olan kurulu hiçbir PHP sürümünde yanıt vermedi;
  satır nedeni söyler (örneğin PHP'de hangi eklentinin eksik olduğu). Araç kurulu
  kalır. **Sonraki eylem:** aracın Yönet penceresini açın ve bir PHP sürümü seçin.
  **Nasıl sürer:** o taşımanın kanıtı geçince "Hazır değil" kalkar.

Değişmeyenler: siteler PHP'lerini kendi ayarlarında seçer; kurulu panelleri yalnız
sahipleri, panelin kendi güncelleme ekranından günceller. Açık: kurulu bir sunucuda
hiçbir şey ölçülmedi. P0.1-P0.5 **kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ve
ilerletmez.

### Bir bileşeni ya da sürümü kaldırmak: hangi sürüm ve neden şimdi gidemez (D-037 değişikliği, 24 Ekim 2026)

v0.1.0-alpha.106 adayı için kaynakta (yayımlanmadı; kurulu bir sunucuda hiçbir şey
ölçülmedi). **Kim yapar:** yönetici, Bileşenler'den. Bir çalışma ortamının birden çok
sürümü varsa kaldır düğmesi önce hangi sürüm olduğunu sorar; her birini kimin
kullandığı yazar ve "Tüm sürümler" ayrıdır; orada hiçbir şey değişmez. Kaldırma
penceresi önce şimdi gidip gidemeyeceğini söyler ("PHP-FPM şu an kaldırılamaz"), her
nedeni bir kez söyler ve **Ne yapabilirsiniz** der: önce adı geçen bileşeni kaldırın
(bağlantı onun kaldırmasını açar), siteleri her sitenin ayarlarından başka bir PHP
sürümüne taşıyın (Alan adları) ya da pencereyi kapatıp tutun; hiçbir şey değişmez.
**Nasıl devam eder:** adı geçen bileşenler ya da siteler gidince kaldır düğmesine
yeniden basın; Panel yeniden okur ve Kaldır'ı sunar. Paket listesi ve paket
yöneticisinin açıklaması Ayrıntılar altındadır.

### Her bileşenin sürümleri, güncellemeleri ve yeniden başlatmaları (D-038, 24 Ekim 2026)

v0.1.0-alpha.107 adayı için kaynakta (yayımlanmadı; kurulu bir sunucuda hiçbir şey
ölçülmedi). **Kim yapar:** yönetici; buradaki hiçbir şey kendiliğinden başlamaz.

- **Güvenlik → Güvenlik güncellemeleri.** İşletim sisteminin otomatik
  güncellemelerinin açık olup olmadığını, en son ne zaman çalıştıklarını ve neyin
  beklediğini söyler. **Bugün Frankfurt'ta:** Sury deposundan gelen PHP'yi otomatik
  güncellemeler, yönetici önce PHP-FPM sayfasında Sury'yi sınırlayıp (**Sınırla…**,
  aşağıda; sınırlanmamış bir depo asla eklenmez, çünkü o zaman otomatik güncellemeler
  Debian'ın paketlerini onun derlemeleriyle değiştirir) sonra **Otomatik
  güncellemelere ekle…** düğmesine basıp gösterilen tek dosyayı (`/etc/apt/apt.conf.d/52celikpanel-vendor-origins`)
  onaylayana kadar kurmaz; başka hiçbir şey değişmez ve hiçbir servis yeniden
  başlamaz. Geri almak için o dosyayı silin. Kapalı olması, yöneticinin çalıştıracağı
  komutla bir uyarıdır; CelikPanel onu asla kapatmaz.
- **Depo kartı** (PHP-FPM ve PostgreSQL sayfaları) üretici deposunun kendi bileşeniyle
  sınırlı olup olmadığını, onu kimin ne zaman açtığını, anahtarının bitiş tarihini ve
  apt'nin ne bildirdiğini söyler. **Sınırlamak yöneticinin seçimidir:** **Sınırla…**
  tam kural dosyasını ve SHA-256'sını, depoyu izlemeye devam eden paketleri ve
  `apt upgrade`'in neyi farklı yapacağını gösterir; onaylayınca (**Bu kuralı yaz**)
  yalnız o metin yazılır. **Frankfurt:** Sury'den kurulan paketler (PHP 8.5, 8.6 ve
  onların `php-common`'ı) Sury'nin güncellemelerini almaya devam eder; değişen,
  sonraki bir `apt upgrade`'in artık Debian'ın kendi paketlerini (örneğin Debian'ın
  PHP 8.4'ünü) Sury'nin derlemeleriyle değiştirmemesidir — pencere hangileri olduğunu
  tam olarak listeler. Geri almak için dosyayı silin; kart sonra dosyanın sunucuda
  silindiğini söyler ("CelikPanel onu kendiliğinden yeniden yazmaz") ve onu asla
  kendiliğinden yeniden yazmaz; kural yeniden istenirse **Yeniden sınırla…**. Sahibin
  kendi kuralı korunur ve adlandırılır. Daha önce kurulmuş, varsayılanı izleyen bir paket (üreticiden `php-fpm`,
  `postgresql`) sahibin isteğe bağlı komutuyla adlandırılır; hiçbir şey kaldırılmaz.
- **PostgreSQL ya da MariaDB'yi kaldırmak veriyi korur.** Bu sürümden önce bir
  kaldırma motorun paketlerini purge ediyordu: **bu sürüme güncellenmemiş bir
  sunucuda PostgreSQL ya da MariaDB'yi kaldırmayın.** Bu sürümden itibaren kaldırma
  verinin nerede kaldığını söyler ve sonraki bir kurulum veriyi bulduğunu ve onu
  kullandığını söyler.
- **Web postası güncellemeleri** (Roundcube sayfası): "1.6.x sürümüne güncelle…"
  önce sorar, yapılandırmayı, eklentileri ve veritabanını korur, şimdiki web postasını
  arşivler ve web postası yanıt vermezse onu geri koyar. Hiçbir servis yeniden
  başlamaz.
- **Node.js:** çekmece kurulu her hattın daha yeni yamasını söyler; onu kurun, sonra
  her siteyi **… sürümüne taşı…** ile taşıyın: uygulama yeni sürümle yeniden başlar ve
  yanıt vermelidir, vermezse geri konur.
- **Bakım → Yeniden başlatmalar ve yeniden açılış:** hangi servislerin hâlâ
  değiştirilmiş kodla çalıştığı ve bir yeniden açılışın bekleyip beklemediği. Her
  yeniden başlatma önce neyi keseceğini söyler.
- **Sunucu kurulumu → İşletim sistemi:** bu sürümün desteklenen listedeki yeri. Sahip
  işletim sistemini yükselttikten sonra kart, **Gözden geçirildi olarak işaretle**'ye
  basılana kadar neyin değiştiğini ve her biri için ne yapılacağını söyler.
  CelikPanel asla bir işletim sistemi yükseltmesi başlatmaz.
- **Desteği bitmiş sürümler** göründükleri yerde işaretlenir; bir site için böyle
  birini seçmek onay ister ve onay ayrıntılarıyla denetim günlüğüne yazılır.

**Nasıl devam eder:** her kart **Yeniden denetle** ile yeniden okur; gelmeyen bir yanıt
bilinmiyor olarak söylenir ve hiçbir şey iki kez gönderilmez. Kurulu panelleri yalnız
sahipleri, panelin kendi güncelleme ekranından günceller. P0.1-P0.5 **kısmi** kalır;
bu girdi hiçbir şeyi kapatmaz ve ilerletmez.

### Sahibin bulguları, iki yol ve yan yana PostgreSQL (D-038, 25 Ekim 2026)

v0.1.0-alpha.108 adayı için kaynakta (yayımlanmadı; kurulu bir sunucuda hiçbir şey
ölçülmedi). **Kim işlem yapar:** yönetici; burada hiçbir şey kendiliğinden başlamaz
ve sunucuda zaten olan hiçbir şey güncellemeden sonra kapatılmaz ya da yeniden
yazılmaz.

- **Varsayılan yol.** İşletim sisteminden gelen bir bileşen bunu sayfasında söyler.
  Yalnız bir üretici deposunun getirdiği sürümler, nereden geldikleri ve onları kimin
  yamaladığıyla kilitli olarak listelenir. **Sonraki eylem, yalnız bir site birine
  ihtiyaç duyuyorsa:** **Sury PHP kullan…** (PHP-FPM sayfası) ya da **PGDG kullan…**
  (PostgreSQL sayfası). Pencere depoyu sabitlenmiş anahtarıyla, sınırlama kuralını ve
  kaynağın otomatik güncellemelerdeki yerini, her biri kendi dosyası ve SHA-256'sıyla
  gösterir; tek bir onay üçünü de yazar. İşletim sisteminin otomatik güncellemeleri
  kapalıysa pencere komutu söyler (`sudo dpkg-reconfigure -plow unattended-upgrades`)
  ve onlar açılana dek hiçbir şey açmaz.
- **Frankfurt (Sury açık, PHP 8.4'ten 8.6'ya Sury'den).** PHP-FPM → depo kartını açın.
  Neyin eksik olduğunu adlandırır (sınırlama ve/veya kaynağın otomatik
  güncellemelerdeki yeri). **Tamamla…**'ya basın, gösterilen dosyaları okuyun ve
  onaylayın. Hiçbir şey kurulmaz, kaldırılmaz ya da yeniden başlatılmaz; Sury'nin
  paketleri Sury'nin güncellemelerini almayı sürdürür, artık işletim sisteminin
  otomatik güncellemeleri üzerinden de. Aynı düğme Güvenlik → Güvenlik güncellemeleri
  içinde Sury'nin yanındadır.
- **Boston (Sury sahip tarafından 25 Ekim 2026'da açık ve sınırlanmış).** Kart, eksikse
  yalnız kaynağın otomatik güncellemelerdeki yerini adlandırır; **Tamamla…** onu
  ekler. Anahtar satırı anahtarın 2021'i değil güncel bitiş tarihini (2028 başı)
  okur.
- **Boston, phpPgAdmin.** phpPgAdmin → Yönet'i açın ve **Yeniden denetle**'ye basın.
  CelikPanel'in denetim dosyasının izinlerini onarır ("kendisi olarak yanıt
  vermedi"nin nedeni) ve aracı kanıtlar; hiçbir şey taşınmaz. Hâlâ başarısızsa kart
  gerçek nedeni ve sonraki eylemi söyler.
- **Sürüm listesinden bir PHP sürümü kurmak** (örneğin PHP-FPM 8.6) artık, bir şey
  değişmeden önce kurulumun neyi getirdiğini gösterir ve Sury'nin paylaşılan
  `php-common`'ının onayını ister. Paket yöneticisinin yanıtı bu arada değişirse
  kurulum hiçbir şey kurulmadan reddedilir: yeniden Kur'a basın.
- **PostgreSQL 16 → 17 (ya da 17 → 18), veriyi yerinde dönüştürmeden.** PostgreSQL →
  Kümeler → **PostgreSQL NN kur…** (port önce gösterilir; işletim sisteminin
  getirmediği bir ana sürüm için PGDG gerekebilir) → **Bir veritabanını taşı…** →
  tablo başına satır sayılarını okuyun → **Kopyaya geçir…** (panelin kaydı ve sitenin
  saklı sunucusu ve portu değişir; kendi uygulamanızın portunu kendiniz değiştirin)
  → her şey çalışınca **Kaynağı kaldır…** → eski ana sürümü Bileşenler'den kaldırın
  (hâlâ bir veritabanı tuttuğu sürece reddedilir; verisi kalır). alpha.158'den beri
  **Bir veritabanını taşı…** artık sunulmuyor: aşağıdaki "Bir PostgreSQL veritabanının
  başka bir kümeye kopyalanması kapatıldı" bölümüne bakın. **Portu değiştir…**
  önce kimin bağlı olduğunu ve kesintiyi gösterir ve yenisi yanıt vermezse eski portu
  geri koyar.
- **Bir üretici deposunu kapatmak** hiçbir şeyi kaldırmaz; ondan gelenler, kaldırılana
  ya da depo yeniden kullanılana dek "artık güncellenmiyor" diye işaretlenir.
- **Müşterilere sunulan** (PHP-FPM ve Node.js sayfaları): bir sürüm hattını müşterilerin
  seçimlerinden gizleyin; üzerindeki siteler onu korur.

**Nasıl devam eder:** her kart kendi eyleminde yeniden okur; gelmeyen bir yanıt
bilinmiyor olarak söylenir ve geri okunur, asla iki kez gönderilmez. Bir kurtarma
komutu `sudo` ile başlar; root olarak oturum açtıysanız `sudo` yazmayın. Kurulu
panelleri yalnız sahipleri, panelin kendi güncelleme ekranından günceller. P0.1–P0.5
**kısmi** kalır; bu girdi hiçbir şeyi kapatmaz ve ilerletmez.

### Frankfurt'un web postası güncellemesi ve kurulum onayları (26 Ekim 2026)

v0.1.0-alpha.109 adayının kaynağında (yayımlanmadı; kurulu bir sunucuda hiçbir şey
ölçülmedi). **Kim yapar:** panel kendi güncelleme ekranından güncellendikten sonra
yönetici.

- **Frankfurt: Roundcube'un 1.6.20 güncellemesi başarısız oldu ve geri kondu.** Web
  postası eskisi gibi 1.6.15 çalıştırıyor; onarılacak bir şey yok. Neden, eski bir
  sürümün yazdığı ve CelikPanel'in PHP denetimi için konumu olmayan web postası
  yapılandırmasıydı (kanıt HTTP 404 okudu). **Sonraki adım:** paneli güncelledikten
  sonra Bileşenler → Roundcube'u açın ve **1.6.20 sürümüne güncelle…** düğmesine
  yeniden basın. Panel önce bu yapılandırmaya denetim konumunu ekler (yalnız
  CelikPanel'in kendi biçimindeyse), sonra günceller ve kanıtlar. Sayfadan
  çıkabilirsiniz; döndüğünüzde satır sonucu söyler.
- **Bir güncellemenin sonucu "bilinmiyor" ise** (sunucu ajanının yanıtı gelmedi):
  bir dakika sonra sayfayı yenileyin; gösterilen sürüm kurulu olandır. Yeni sürüm
  değilse Güncelle'ye yeniden basın. Hiçbir şey kendiliğinden yeniden denenmez.
- **Web postası panelin adresinde düz kutularla açılır.** Şimdilik tasarım gereği:
  yönetici oturumunuzu koruyan panel güvenlik kuralı `/webmail/` üzerinde kalır ve
  Roundcube'un arayüzünün orada başlamasını engeller. Sunucuda yapılacak bir şey yok.
  Web postası gelecek bir sürümde kendi adresine kavuşur; o zamana dek **Web
  postasını aç** gösterilmez ve posta kutusu kullanıcıları bir posta uygulaması
  kullanır (IMAP/SMTP; alan adının posta ekranı ayarları gösterir).
- **Güncelleme yapılandırma CelikPanel dışında değiştirildiği için durursa:** bir
  kopyasını alın (`sudo cp /etc/nginx/conf.d/celikpanel-webmail.conf /root/`), dosyayı
  kaldırın (`sudo rm /etc/nginx/conf.d/celikpanel-webmail.conf`) ve Güncelle'ye yeniden
  basın; CelikPanel önce kendi dosyasını yazar, nginx ile denetleyip yeniden yükler,
  sonra günceller. Kendi satırlarınızı ardından `/etc/nginx/conf.d` içinde başka bir
  dosyaya koyun.
- **Kurulum onayları.** Pencere, bir üretici deposunun değiştireceği paketleri ve ek
  olarak kurulacak paketleri her satırda bir paketle, gerekçesiyle sayar. Kutuyu
  yalnız istediğiniz buysa işaretleyin; değilse İptal'e basıp dağıtımın kendi
  sürümünü seçin.

**İş nasıl devam eder:** güncelleme sunucuda sürer; ekran yalnız okur, kaybolan bir
yanıt aranır, asla iki kez gönderilmez. Kurulu panelleri yalnız sahipleri, panelin
kendi güncelleme ekranından günceller. P0.1–P0.5 **kısmi** kalır; bu girdi hiçbir
şeyi kapatmaz ve ilerletmez.

### Web postası kendi adresinde (26 Ekim 2026)

v0.1.0-alpha.110 adayının kaynağında (yayımlanmadı; kurulu bir sunucuda hiçbir şey
ölçülmedi). **Kim yapar:** panel kendi güncelleme ekranından güncellendikten sonra
yönetici. **Neden:** web postası panelin adresinde çalışmamalı; orada Roundcube'daki
bir açık oturum açmış yönetici gibi davranabilir. Artık kendi adında açılır; onu
sunucunun kendi web sunucusu sunar.

- **Frankfurt (örnek `mail.celikhost.com`).** 1. Adı sunucuya yönlendirin:
  `celikhost.com`'un yönetildiği yerde `mail.celikhost.com. A 72.62.38.15` DNS
  kaydını ekleyin; bu bölge bu panelde ise kart, onayladıktan sonra kaydı sizin için
  ekler. 2. Bileşenler → Web postası (Roundcube) → Yönet → **Web postası adresi**'ni
  açın, `mail.celikhost.com` yazın (posta sunucusu adıysa önerilir) ve **Denetle**'ye
  basın. 3. Denetim adın bu sunucuyu gösterdiğini söyleyince **mail.celikhost.com
  adında web postasını kur…**'a basıp onaylayın. Sayfadan ayrılabilirsiniz; döndüğünüzde
  kart sonucu söyler. 4. `https://mail.celikhost.com/` adresini açın; posta kutusu
  kullanıcıları orada e-posta adresi ve parolasıyla girer.
- **"Henüz adres kaydı yok."** Kartın gösterdiği kaydı ekleyin, sonra yeniden
  Denetle'ye basın; yeni bir kaydın genel DNS'te görünmesi birkaç dakika sürebilir.
  **"Başka bir sunucuyu gösteriyor."** Kaydı bu sunucunun adresine düzeltin ya da başka
  bir ad seçin; her ad için web postası tek sunucuda yanıt verir. **"Bilinmiyor."**
  Genel DNS'e sorulamadı; bir dakika sonra yeniden Denetle'ye basın; hiçbir şey
  değişmedi.
- **"80 ve 443 portları kapalı."** Sunucu → Güvenlik → Güvenlik duvarı'nda izin verin
  (CelikPanel portları kendiliğinden asla açmaz), sonra yeniden Denetle'ye basın. 80
  portu sertifika denetimi ve yenilemeleri için gereklidir.
- **"Sertifika alınamadı."** Web sunucusu dosyası eski haline döndü; başka hiçbir şey
  değişmedi. Adın bu sunucuyu gösterdiğini ve 80 portuna internetten ulaşılabildiğini
  denetleyin, sonra yeniden Kur'a basın.
- **"Bu adı zaten başka bir web sunucusu yapılandırması yanıtlıyor."** Kart dosyanın
  adını verir. Başka bir ad seçin ya da o sunucu bloğunu kendiniz kaldırın, sonra
  yeniden deneyin. Elle değiştirdiğiniz bir web postası adresi dosyası olduğu gibi
  kalır; CelikPanel'in yeniden yönetmesi için: `sudo cp
  /etc/nginx/conf.d/celikpanel-webmail-origin-<ad>.conf /root/`, dosyayı `sudo rm`
  ile kaldırın, `sudo nginx -t`, `sudo systemctl reload nginx`, sonra yeniden Kur.
- **Adresi kaldırmak ya da değiştirmek.** Adresi kaldır (onaylı) o adda web postasını
  durdurur; kutuyu işaretlemedikçe sertifikası kalır; posta kutuları ve iletiler
  etkilenmez. Ad değişince önce yenisi kurulur, eskisi yenisi çalışınca kaldırılır.
- **Panel olmadan.** Web postası adresinde, panel dururken de yanıt verir; sertifikayı
  certbot zamanlayıcısı yeniler (`systemctl status certbot.timer`).

**Nasıl devam eder:** işlem sunucuda koşar; ekran yalnız okur; kaybolan bir yanıt
aranır, asla iki kez gönderilmez. İşlem sırasında panel yeniden başlarsa sonuç
sunucunun durumundan salt okunarak uzlaştırılır. Kurulu panelleri yalnız sahipleri,
panelin kendi güncelleme ekranından günceller. P0.1–P0.5 **kısmi** kalır; bu girdi
hiçbir şeyi kapatmaz ve ilerletmez.

### Web sitesi sertifikalarını işletim sistemi yeniler (D-040, 30 Ekim 2026)

`fix/site-cert-native-renewal` dalında kaynakta (yayımlanmadı; kurulu sunucuda
ölçülmedi). **Kim yapar:** çoğunlukla kimse: web sitesi sertifikasını certbot'un kendi
zamanlayıcısı yeniler ve nginx'i yeniden yükler; CelikPanel durduğunda ya da
kaldırıldığında da. Sertifika kartındaki **Yenileyen** satırı kimin yenilediğini
söyler; sunucu yöneticisi gerektiğinde kart önce nedeni, sonra kimin yapacağını,
somut sonraki adımı ve CelikPanel'in durumu sayfa açıldığında ve 12 saatte bir yeniden
okuduğunu söyler. Pano alan adını gün sayısından bağımsız listeler.

- **certbot'un son yenilemesi başarısız:** adların bu sunucuyu gösterdiğini ve 80
  numaralı bağlantı noktasına ulaşılabildiğini sağlayın, sonra `sudo certbot renew
  --cert-name <lineage>` ya da bir sonraki zamanlanmış çalışmayı bekleyin.
- **Yenileme gecikti:** `sudo systemctl status certbot.timer`, sonra `sudo certbot
  renew --cert-name <lineage>`.
- **Yenilemeyi çalıştıran bir şey yok:** `sudo systemctl enable --now certbot.timer`.
- **Yenilendi, web sitesi sunuyor, posta sunmuyor:** `sudo postfix check`, `sudo
  doveconf -n`, sonra `sudo postmap -F hash:/etc/postfix/celikpanel_sni` ve `sudo
  systemctl reload postfix dovecot`.
- **Yenilendi, ancak eski sertifika sunuluyor:** `sudo nginx -t` nedeni gösterir;
  düzeltin, sonra `sudo systemctl reload nginx`.
- **Kanca yok ya da değiştirildi / otomatik yenileme kapalı / ayarlar dışarıda
  değiştirildi / sertifika yok ya da süresi doldu / durum bilinmiyor:** kart her biri
  için somut adımı söyler (yeniden alma, anahtarı açma, olduğu gibi bırakma).
- **Önceki sürümün sertifikası:** taşınana kadar yalnız CelikPanel çalışırken
  yenilenir; bir sonraki yenilemesinde Panel onu kendiliğinden işletim sisteminin
  yenilemesine taşır (aşağıda "Önceki sürümün sertifikası işletim sisteminin
  yenilemesine taşınır"); Sertifikayı yeniden al bunu hemen yapar.

**Nasıl devam edilir:** durumu okumak hiçbir şeyi değiştirmez ve yenileme başlatmaz;
yeniden deneme certbot'un bir sonraki zamanlanmış çalışmasıdır. Kurulu paneller yalnız
sahiplerince panelin kendi güncelleme ekranından güncellenir. P0.1–P0.5 **kısmi** kalır.

### Sunucu meşgul olduğu için reddedilen kurulum adımı kendiliğinden bekler (30 Ekim 2026)

`release/alpha113` dalında kaynakta (yayımlanmadı; kurulu sunucuda ölçülmedi). Arch
ap-e çalışmasında görüldü: kurulum sürerken e-posta yenileme işçisi makine kilidini
bir an tutulmuş buldu, vazgeçti ve kurulum sahibin **Onaylı başlangıcı yeniden ilet**
seçimini bekledi. Kilidi neyin tuttuğu o kanıtla belirlenemiyor; Bileşenler kurulum
önizlemesi yalnız Agent'ın süreç içi paket kilidini alır.

- **Kim yapar:** meşgul durum en çok 30 dakika sürdükçe kimse. Ekranda "kimsenin bir
  şey yapması gerekmiyor" yazar, düğme gösterilmez.
- **E-posta yenileme devri:** Agent devirden hemen önce işçinin alacağı iki kilidi
  denetler, meşgulse işçi başlatmadan `busy` yanıtlar; işçi kısa süre tutulan kilidi
  15 saniyeye kadar bekler. Panel aynı isteği (aynı kimlik, tek denetim kaydı) her
  20 saniyede yeniden iletir. Kayıp yanıt, tipsiz hata, başka isteğin `busy` yanıtı
  ya da sonucu belirsiz değişiklik "bilinmiyor" kalır ve yeniden gönderilmez.
- **30 dakikadan sonra:** `server_setup_mail_enrollment_host_busy`: sunucu meşgul
  kaldı (biliniyorsa nedeniyle), hiçbir şey değişmedi; sahip öteki değişikliği bitirir
  ya da durdurur ve **Onaylı başlangıcı yeniden ilet**'i seçer.
- **Güvenlik duvarı ve posta sertifikası adımları:** Agent defterinde kaydı olmayan
  kendi isteklerinin saf meşgul reddi aynı biçimde bekler.
- **Değişmeyenler:** DNS adımları, panel sertifikası, posta DNS imzası (zaten
  bekliyor), bileşen kurulumları (29 Ekim'den beri bekliyor), kabul edilen devirden
  sonra reddedilen işçi (mevcut `not_recorded` yolu).

**Nasıl devam edilir:** kendiliğinden, aynı kimlikle; durum okuma hiçbir şey göndermez.
Kurulu paneller yalnız sahiplerince güncellenir. P0 işleri **kısmi** kalır.

#### Kilidi kim tuttu; salt okunur denetim artık kilit almıyor (30 Ekim 2026, devam)

ap-e kanıtı kilidi tutanı adlandıramıyor: arşivde işçi biriminin günlüğü yok, sürücü
devir aralığında (01:13:17–01:16:44 UTC) hiç istek göndermedi, kurulum önizlemesi
01:13:17'de, kurulum henüz certbot adımındayken bitti; Fail2ban kurulumu ve MariaDB
yazımı Agent'a ulaşmadan reddedildi. Koddan çıkanlar:

- **Bir okuma gerçek bir değişikliği meşgul gösteriyordu.** Hazırlık okumaları, sürüm
  araçları ve devir öncesi denetimin kullandığı danışma denetimi özel kilidi bir an
  alıyordu; bloklamayan kilit alma girişimi o ana denk gelen gerçek bir değişiklik
  reddediliyordu. Denetim artık çekirdeğin kilit tablosunu (`/proc/locks`) okur ve
  kilit almaz; tablo okunamazsa eski kısa kilide döner.
- **Ret, tutanı adlandırır.** Agent'ın `busy` yanıtı `holder` taşır (kilit, süreç
  numarası, kısa adı ve systemd birimi; argüman ya da ortam yok); Agent ve Panel
  günlükleri yazar, adım `busy_holder` olarak saklar ve Teknik ayrıntılardaki bekleme
  metni tutanı söyler. İşçi de kendi günlüğüne ilk meşgul denemede ve beklemeyi
  bıraktığında aynı satırı yazar. Bir sonraki gerçek çalışma soruyu yanıtlar.

Yapısal aday: `celikpanel-release-recovery.timer` her 30 saniyede boş işlem dizinini
sınıflandırırken sürüm kilidini saniyenin altında tutar; işçinin 15 saniyelik beklemesi
bunu aşar. Burada değiştirilmedi. P0 işleri **kısmi** kalır.

### Site oluştururken SSL (30 Ekim 2026)

`release/alpha113` dalında kaynakta (yayımlanmadı; kurulu sunucuda ölçülmedi).
**Alan adı ekle**'deki "SSL etkinleştir (Let's Encrypt)" (yalnız-DNS alan adlarında
sunulmaz) artık hiçbir şey istenmemişken siteyi SSL'li kaydetmez.

- **Ne olur:** önce site oluşturulur (`POST /api/v1/domains`), `ssl_enabled` kapalıdır;
  site oluşturmak sertifika çıkarmaz. Yanıt yeni alan adını adlandırınca aynı pencere,
  SSL/TLS sayfasındaki **Sertifika iste** düğmesinin rotasına **tek** istek gönderir:
  `POST /api/v1/domains/<id>/ssl/letsencrypt`; `auto_renew: true`,
  `include_mail: false`, `provider: "letsencrypt"`, `reissue: false` ve **iletişim
  adresi olmadan** (`web/src/lib/siteCertificateRequest.ts`). Aynı sunucu kodu yanıtlar
  (`handleIssueLetsEncrypt`): sertifika sitenin kendi adlarını kapsar (alan adı, kayıtlı
  alan adında `www.`, takma adlar); işletim sisteminin certbot'u yeniler (D-040);
  `ssl_enabled` yalnız **etkin** bir sertifikayla açılır. Alan adı listesi SSL'i yalnız
  etkin sertifika varken gösterir; sertifikasız SSL diyen eski satır kapalı görünür.
- **İletişim adresi:** istek adres vermez; sunucu oturum açan hesabın kendi adresini
  kullanır. Hesapta geçerli adres yoksa hiçbir şey istenmez: `409
  ssl_contact_email_required`, Hesabım'da e-postanızı girip sertifikayı yeniden isteyin
  der, eylem `/account#email`. **Kim yapar:** siteyi ekleyen kişi; site oluşmuş kalır.
- **Sürerken:** "<ad> için sertifika Let's Encrypt'ten isteniyor…", bir dakikaya kadar;
  bir şey yapmanız gerekmediği, sertifikanın yalnız bir kez istendiği, beklerseniz
  yeniden gönderilmediği yazar. İstek bir istek kimliği taşır (D-029): kayıp yanıt aynı
  kimlikle bir kez daha sorulur, iki kez çalıştırılmaz. Yoklama ya da yeniden deneme
  yoktur.
- **Verildi ve etkin:** pencere "<ad> için sertifika verildi ve etkin. Kendiliğinden
  yenilenir." ile kapanır.
- **Başarısız** (`502 CERTIFICATE_ISSUE_FAILED`, neden `validation`,
  `authority_unreachable`, `rate_limited`, `timeout` ya da `tool`): o türün cümlesi,
  yöneticiye certbot'un kendi satırı, sonra sitenin bu istekten sertifika almadığı ve
  eskisi gibi sunulduğu, hiçbir şeyin kendiliğinden yeniden istemediği. **Sonraki
  adım:** nedeni giderin (çoğunlukla ad henüz bu sunucuyu göstermiyor ya da 80. kapıya
  ulaşılamıyor), sonra SSL/TLS'te **Sertifika iste**; **SSL/TLS'i aç** oraya götürür.
- **Verildi, henüz sunulmuyor:** sitenin yapılandırma dosyası sahibindir
  (`waiting_for_owner`; SSL/TLS sahibin seçeneklerini söyler); web sunucusu kullanmaya
  başlayamadı (`ssl_activation_pending`) ya da posta TLS'i izlemedi
  (`ssl_dependents_pending`): SSL/TLS'te **Etkinleştirmeyi yeniden dene**. Hiçbir şey
  kendiliğinden yeniden denenmez.
- **Bilinmiyor:** kendi yanıtı gelmedi ya da oluşturma yanıtı alan adını adlandırmadı:
  sertifikanın verilip verilmediği bilinmiyor, istek ikinci kez gönderilmedi; SSL/TLS'i
  açın ve yalnız hiçbir sertifika görünmüyorsa orada isteyin.
- **DNS kurulumu bitmedi** (oluştururken `409 DNS_PUBLICATION_PENDING`): sertifika
  istenmez; ad bu sunucuyu gösterince SSL/TLS'ten isteyin.
- **Öteki retler** SSL sayfasınınkilerdir: farklı yapılı Panel ve Agent (`503`),
  sürmekte olan başka bir sertifika işlemi (meşgul; hiçbir şey değişmedi, bitince yeniden
  isteyin), doğrulamayı durduran, sahibin tuttuğu yapılandırma dosyası (durumuyla
  adlandırılır).

**Nasıl devam edilir:** yalnız bir kişinin SSL/TLS'teki bir sonraki isteğiyle; pencere
ikinci istek göndermez. Kanıt: yalnız bileşen testleri
(`cmd/panel/ssl_site_create_certificate_test.go`,
`web/tests/add-domain-certificate-runtime.test.mjs`). Kurulu paneller yalnız
sahiplerince güncellenir.

### Önceki sürümün sertifikası işletim sisteminin yenilemesine taşınır (D-040 eki, 30 Ekim 2026)

`fix/cert-mail-known-gaps` dalında kaynakta (yayımlanmadı; yalnız bileşen testleri).
D-040'tan önce verilen web sitesi sertifikası CelikPanel'in kendi certbot deposundadır
ve yalnız çalışan Panel yeniler. Bir sonraki yenilemesinde (Panel'in 12 saatlik işi,
bitimine 30 gün kala) Panel artık onu, standart depoda işletim sisteminin certbot'unun
yenilediği bir sertifikayla değiştirir (`cmd/panel/site_cert_legacy_move.go`): aynı
adlar (eski sertifika kapsıyorsa posta adı da), otomatik yenileme ve posta güvenliği
olduğu gibi.

- **Kim yapar:** kimse. Kart bir şey yapmanın gerekmediğini, yenisi etkinleşene kadar
  mevcut sertifikanın kullanıldığını ve Sertifikayı yeniden al'ın aynı işi hemen
  yaptığını söyler. Eski sertifika, yenisi kaydedilip nginx'in denenmiş yapılandırması
  onu adlandırana kadar sunulur. Yenisini almayan web sunucusu eskisini sunmaya devam
  eder ve **Etkinleştirmeyi yeniden dene** kaydedilir (`activation_pending`); izlemeyen
  posta `dependents_pending` kaydeder; sahibin tuttuğu yapılandırma dosyası sahibini
  bekler; hepsi her yenilemedeki gibi.
- **Taşıma başarısız** (`renewal_status` `move_failed_<tür>`: `validation`,
  `authority_unreachable`, `rate_limited`, `timeout`, `tool`, `other`): Yenileme satırı
  "Henüz işletim sisteminin yenilemesine taşınmadı" der; neden türü adlandırır ve mevcut
  sertifikanın değişmediğini, kullanıldığını, yalnız CelikPanel çalışırken
  yenilendiğini söyler. **Kim yapar:** sunucu yöneticisi. **Sonraki adım:** her adın bu
  sunucuyu gösterdiğini, 80. kapıya ulaşılabildiğini ve sunucunun sertifika
  sağlayıcısına ulaşabildiğini denetleyin (`/var/log/letsencrypt/letsencrypt.log`;
  Panel günlüğü nedeni yazar), sonra **Sertifikayı yeniden al** ya da bekleyin.
- **Nasıl devam edilir:** Panel çalıştıkça taşıma 12 saatte bir yeniden denenir;
  bitimine 14 gün kala Panel eski sertifikayı bunun yerine eski yolla yeniler (site
  sertifikasız kalmaz) ve kart taşıma hatasını korur. Verilip kaydedilmemiş yerel
  sertifika soyu (arada Panel durduysa) açılıştaki soy uzlaştırmasıyla silinir; taşınan
  sertifika bir daha taşınmaz.
- **Kendiliğinden taşınmayan:** EAB kimlik bilgisi isteyen sağlayıcının sertifikası
  (ZeroSSL, Google Trust Services). CelikPanel bu bilgileri saklamaz; kart "bir kez
  yeniden alın" (bilgilerle) demeye devam eder; o zamana kadar çalışan Panel yeniler.

Kurulu paneller yalnız sahiplerince güncellenir. P0.5 **kısmi** kalır.

### Her sitenin postası kendiliğinden DKIM ile imzalanır (30 Ekim 2026)

Bu sunucudan posta gönderebilen bir alan adı (ürünün kendi kuralı: burada posta
kutusu, yönlendirmesi ya da her şeyi-yakala adresi var ya da posta hizmetini bu
sunucuya CelikPanel kurdu) DKIM anahtarını, OpenDKIM imzalama tablosundaki yerini ve
DNS bölgesi bu sunucudaysa `celik._domainkey` kaydını, sahibi "DKIM anahtarı üret" ya
da "DNS'e ekle"ye basmadan alır. Bu, posta kuruluyken alan adı oluşturulduğunda, alan
adına ilk posta kutusu açıldığında ve Hizmetler'den posta profili kurulduğunda (artık
OpenDKIM'i de kurar) her alan adı için olur. Var olan anahtar (sahibinin ya da
CelikPanel'in) asla değiştirilmez; o adda zaten farklı bir DKIM kaydı varsa korunur ve
kart onu bildirir. İş arka planda yürür; oluşturmayı asla engellemez, düşürmez.

Posta kimlik doğrulaması kartı bitmemiş işi gösterir
(`GET /api/v1/domains/{id}/mail/auth` → `automatic`; okuma işi başlatmaz):

- **Kuruluyor** (`pending`) ya da **sunucudaki başka bir değişikliği bekliyor**
  (`waiting`, `host_busy`): kimse bir şey yapmaz; kendiliğinden sürer (meşgul sunucu
  yaklaşık on dakika yeniden denenir, sonra bir sonraki Panel açılışında).
- **Anahtar oluşturulamadı** (`failed`, `key_failed`), **imzalama kurulamadı**
  (`signing_failed`, Agent'ın ilk satırıyla), **kayıt yayımlanamadı**
  (`dns_publish_failed`; kayıt bölgede saklı): doğrulanmış hatalar. **Kim:** sunucu
  sahibi; **sonraki eylem:** karttaki neden (`/var/lib/celikpanel-dkim/keys` anahtar
  deposu, Hizmetler sayfasında OpenDKIM, DNS bölümünde DNS işlemi), sonra **Yeniden
  dene** (`POST /api/v1/domains/{id}/mail/auth/automatic`, 202 yanıtı; iş beklerken
  yeniden basılırsa hiçbir şey kuyruğa girmez).
- **DNS hazır değil** (`blocked`, `dns_not_ready`): karşılanmamış önkoşul; posta zaten
  imzalanıyor. DNS bölümünden DNS motorunu denetleyin, sonra **Yeniden dene**. Başka
  bir yayımın arkasında bekletilen yayım durma değildir: kayıt saklıdır ve DNS yayım
  uzlaştırıcısı onu yayımlar.
- **Yanıt kayboldu** (`unknown`): bitip bitmediği bilinmiyor; **Yeniden dene** denetler
  ve tamamlar (anahtar korunur, hiçbir şey iki kez yapılmaz).
- **Dış DNS:** posta imzalanıyor; kart bunu söyler ve sağlayıcıya eklenecek kaydı
  gösterir. **İmzalama tablosunda olmayan anahtar** (eski ya da elle konmuş) **Yeniden
  dene** ile bildirilir.

Alan adı silinince CelikPanel'in ürettiği anahtar (yanında köken kaydı durur,
`celik.celikpanel`) ve imzalama tablosu satırları kaldırılır, OpenDKIM yenilenir;
CelikPanel'in üretmediği anahtar ya da tablo satırı (elle konmuş ya da bu sürümden
önce üretilmiş anahtar) korunur ve silme yanıtı, gerekmiyorsa silinecek dosyayla
birlikte onu bildirir. Kayıt bölgeyle, alt alan adındaysa ana bölgeden alt alan adıyla
birlikte gider.

Artık var olmayan bir dosyayı indirmek, sunucunun yanıtını yeni sekmede açmak yerine
dosya yöneticisinin yönlendirmesini gösterir ve klasörü yeniden okur.

Şema değişmedi (46): iş, alan adı başına sürümlü bir `panel_settings` kaydıdır
(`dkim_automatic_v1:<id>`) ve tek bir imzalama yenileme isteği
(`dkim_signing_refresh_v1`). Kurulu paneller yalnız sahiplerince güncellenir.

## Sahibin elinde işletim sistemi güncellemeleri (alpha.114)

Güvenlik → Güvenlik güncellemeleri, Gösterge Paneli ve Sunucu kurulumu → İşletim sistemi.

- **Otomatik ya da elle (Debian, Ubuntu).** Sahibin seçimi apt'nin kendi dosyasıdır:
  `/etc/apt/apt.conf.d/20auto-upgrades` (`Update-Package-Lists "1"`,
  `Unattended-Upgrade "1"` ya da `"0"`) ve apt'nin kendi zamanlayıcıları; panel
  durdurulsa ya da kaldırılsa da çalışır. Gösterilen durum `apt-config dump` ve
  zamanlayıcıların söylediğidir, panelin son yazdığı değil. **Otomatik**,
  unattended-upgrades'in almaya ayarlı olduğunu kurar (varsayılanda güvenlik
  güncellemeleri; kaynaklar apt'den okunur ve gösterilir); sunucuyu yeniden başlatmaz,
  yeni ana sürüme geçmez. **Elle** kendiliğinden hiçbir şey kurmaz ama listeleri taze
  tutar; bekleyen sayısı güncel kalır.
- **Metin kimin.** Dosya, panelin yazacağı metnin aynısıysa panelin; dağıtımın iki
  standart satırının aynısıysa dağıtımın; başka her durumda (bağlantı dahil) sahibindir.
  Değişiklik dosyanın şimdiki ve sonraki halini gösterir, gösterilen özeti geri yollar
  ve sahibin metnini ancak sahip okuduğunu işaretleyince değiştirir
  (`confirm_owner_edit`). Gösterildikten sonra değişen dosyanın üzerine yazılmaz
  (`CURRENT_CHANGED`, kart yeniden okur). Kurulumun yazdığı eski
  `20celikpanel-auto-upgrades` yalnız kurulumun yazdığının aynısıysa kaldırılır;
  düzenlenmişse kalır ve kart onun öncelikli olduğunu söyler.
- **Doğrulanmış hata, eksik önkoşul, bilinmeyen sonuç.** Retler "Hiçbir şey değişmedi"
  der, kimin işlem yapacağını ve komutu verir (`UNATTENDED_NOT_INSTALLED`: paketi kur;
  `OWNER_EDITED`: seçimi yeniden aç ve onayla; `NOT_REGULAR`: elle değiştir). Yazılan ama
  apt'nin kullanmadığı seçim (başka dosya öncelikli, maskeli ya da kapalı apt
  zamanlayıcısı) yöneticinin komutuyla uyarıdır; kapalı zamanlayıcı otomatiği seçince
  açılır, maskeli olanın maskesi hiçbir zaman kaldırılmaz. Kaybolan yanıt bilinmeyendir:
  kart bunu söyler, hiçbir şeyi yeniden göndermez ve sistemi okur.
- **Arch.** Anahtar yok. Kart adımları sıralar (archlinux.org/news'i oku, `sudo pacman
  -Syu`, başarısız birimler, `nginx -t`, PHP-FPM ve posta, çekirdek değiştiyse yeniden
  başlat) ve tam yükseltmenin php ile PostgreSQL'i yeni ana sürüme taşıyabileceğini
  uyarır.
- **Gösterge Paneli.** Kısa kart (bekleyen, güvenlik, okunma zamanı, bağlantı). Panelin
  son okumasından sunulur; arka planda aynı anda en çok bir kez ve on dakikadan sık
  olmamak üzere yenilenir; yeniden sormak ne paket işlemi ne değişiklik başlatır ve
  bilinmeyen hiçbir zaman "bekleyen yok" diye gösterilmez.
- **Yeni ana sürüm güncelleme değildir** (16'dan sonra PostgreSQL 17, 8.4'ten sonra PHP
  8.5): sahibin geçtiği ayrı bir programdır.

Şema değişmedi (46). Kurulu paneller yalnız sahiplerince güncellenir.

## Bileşenler: tek başına PostgreSQL, veritabanı olmadan kalan araç, güvenlik acil durumu araçları (alpha.118)

alpha.118 adayının kaynağında (sahibin Boston ekranları, Ubuntu 24.04, alpha.117;
kurulu sunucuda ölçülmedi). **Kim yapar:** yönetici, Bileşenler sayfasından. Hiçbir
şey kendiliğinden başlamaz; her eylem olağan penceresini açar.

- **PostgreSQL kurulu değil ve yalnız paket sunuluyor.** Kurulu görünüm (alpha.100'den
  beri ilk görünüm) kurulu olmayanı gizler; alpha.101'den beri veritabanı paketi
  PostgreSQL ile phpPgAdmin'dir. **Sonraki adım:** Veritabanları'nın hazır paketlerinin
  altında "Ya da birini tek başına kurun" PostgreSQL'i (eksikse MariaDB ya da Nginx'i)
  adlandırır; PostgreSQL'in kendi kurulum penceresini sürümleriyle açar (seçilirse PGDG).
  Katalog görünümü aynı satırı gösterir.
- **phpPgAdmin (ya da phpMyAdmin) kurulu, veritabanı kurulu değil.** Aracın satırı
  çalışamadığını söyler ve **PostgreSQL kur** ya da **phpPgAdmin aracını kaldır** sunar;
  ikisi de olağan penceresini açar, onaylamadan hiçbir şey değişmez. Aracı kaldırmak
  yalnız paketini ve web girişini kaldırır; hiçbir veritabanına ve veriye dokunulmaz.
- **PostgreSQL ya da MariaDB kaldırılırken** kendi web yönetim aracı aynı onayda,
  işaretli olarak sunulur. Aracı tutmak için işareti kaldırın. Araç yalnız motorun
  kaldırılması tam başarılı olduktan sonra kaldırılır; aracın kaldırılması başarısız
  olursa satırı ne yapılacağını söyler.
- MariaDB ve PostgreSQL altındaki (ve PHP-FPM ile Node.js sürüm çekmecelerindeki)
  **güvenlik acil durumu araçları** sakin, kapalı bir araçtır: "Bir sorun yok. Bunları
  yalnız … bileşeninde bir güvenlik açığı varsa ve henüz düzeltmesi yoksa kullanın."
  Bölüm yalnız o bileşen için açık bir acil durum varken, adıyla birlikte kırmızı olur.
  Tıklama bölümü açar ya da kapatır; artık bileşenin sayfasını açmaz.

Şema değişmedi. Kurulu paneller yalnız sahiplerince güncellenir.

## Bileşenler: çekirdek sunucuların kendi satırı, güvenlik acil durumu bileşenin sayfasında, Python sürümü (alpha.120)

alpha.120 adayı için kaynakta (sahibin Boston ekranları, Ubuntu 24.04, alpha.119; kurulu
sunucuda ölçülmedi). **Kim yapar:** yönetici. Hiçbir şey kendiliğinden başlamaz.

- **Çekirdek sunucu kurulu değil.** Nginx, PHP-FPM, MariaDB ve PostgreSQL (müşteri
  sitelerinin doğrudan üzerinde çalıştığı programlar) kurulu görünümde kendi satırlarını
  korur: **Kurulu değil** ve **Kur**. Kur, bileşenin olağan kurulum penceresini sürümleriyle
  açar (PostgreSQL: dağıtımınki, PGDG yalnız seçilirse). Paketlerin altındaki "Ya da birini
  tek başına kurun" satırı kalktı. Kurulu başka bir sunucunun dışladığı (Apache yanında
  Nginx) ya da bu sistemin sunmadığı çekirdek sunucunun orada satırı olmaz; posta ve DNS
  motorları posta kurulumunda ve DNS altyapısında seçilir; isteğe bağlı çalışma ortamları
  ve araçlar Katalog görünümünde kalır.
- **Güvenlik acil durumu** (D-043, değişmedi) artık Bileşenler listesinde ve sürüm
  çekmecelerinde değil. Bileşenin kendi sayfasının (PHP, Node.js, MariaDB, PostgreSQL)
  altına yakın kapalı bir bölümdür; Güvenlik → **Güvenlik acil durumu** ne işe yaradığını
  söyler ve her birine bağlanır. **Acil durum açıkken** bileşenin satırında bölümü açan
  kırmızı **Güvenlik acil durumu açık** rozeti görünür. 4. adımda kaldırılan bileşen,
  acil durumu açık kaldıkça bölümünü korur; böylece yeniden etkinleştirilebilir.
- **Python** dağıtımın sürümünü diğer bileşenler gibi paket veritabanından okuyup gösterir;
  **Sürümler** bulunan tek Python'u sayar (çekmecesi onu listeler).
- **Adres.** Sayfa `/components` (ve `/components/<kimlik>`); eski `/services`
  bağlantıları yolu, sorgusu ve çapasıyla oraya gider. API yolları değişmedi.

Şema değişmedi. Kurulu paneller yalnız sahiplerince güncellenir.

## SSH komut satırının araçları komut satırından önce gelir (alpha.118)

Alan adı → Erişim. Sahip: SSH'nin çalışması için kurulması gereken bir şey varsa panel,
SSH açılmadan önce onun kurulu olmasını sağlar.

- **Neden.** Komut satırı, sunucunun kendi programlarını kopyalayan bir hapistir (bash,
  ls, nano, vi, zip, unzip, rsync, scp ve `fileaccess.JailCommands`'ın geri kalanı).
  Sunucuda olmayan program hapiste de olamaz; alpha.117'ye dek kayıt yalnız uyarıyordu
  (`jail_programs_missing`) ve müşteriler zip ile unzip'i olmayan bir komut satırı aldı
  (Boston, Ubuntu 24.04).
- **Yeni kurulum.** install.sh'in küçük ön gereksinimleri minimal imajda olmayabilecek
  paketleri kurar: Debian/Ubuntu `less zip unzip nano vim-tiny rsync`; Arch `less zip
  unzip nano ex-vi-compat rsync diffutils` (Arch'ta `vi`, vim'i çalıştıran bir betiktir;
  hapis vim'i de kopyalar). Komut→paket eşlemesi `fileaccess.JailCommandPackages`'tadır
  ve paketlerin kendisinden okunmuştur.
- **Kurulu sunucular, salt-okur.** Erişim görünümü eksik araçları ve resmi paketlerini
  (`jail_missing`, `jail_packages`, `jail_unknown`) hapsi kuran aramayla aynı yoldan
  bildirir. Okumak hiçbir şey başlatmaz.
- **Kapı.** Bir araç eksik oldukça "Komut satırı (SSH)" yerine onları adlandıran bir
  bildirim çıkar. FTP ve SFTP açılabilir kalır. Panel SSH'yi açan değişikliği reddeder
  (`FILE_ACCESS_SSH_TOOLS_MISSING`, 409, araçlar `details`'te), Agent da reddeder
  (`FILE_ACCESS_REFUSED` / `jail_tools_missing`). SSH'si zaten olan hesap onu korur; aynı
  bildirimi görür ve kayıtları çalışır.
- **Kim yapar.** Yöneticinin bildiriminde "Araçları kur" vardır:
  `POST /api/v1/service/file-access-tools`, gösterilen paketlerle. Yalnız yöneticidir,
  aynı anda bir tanedir (panelin servis değişikliği kilidi), kendi kalıcı Agent işinde
  (`file_access_tools`, niteleyici sıralı paketler) paket kilidiyle çalışır ve
  `service.install:<paketler>` olarak denetim izine yazılır. Agent listeyi yeniden
  çıkarır, yalnız aynıysa kurar (değilse `FILE_ACCESS_TOOLS_CHANGED`); paketi bilinmeyen
  araç `FILE_ACCESS_TOOLS_UNSUPPORTED`; paket yöneticisinin reddi kendi sözleriyle
  `FILE_ACCESS_TOOLS_FAILED`'dir. Müşteri ve bayi, bunları sunucu yöneticisinin
  kuracağını ve kurulunca seçeneğin görüneceğini okur.
- **Bilinmeyen sonuç.** Kaybolan yanıt hiçbir şeyi yeniden göndermez; sayfa sunucuyu
  yeniden okur. Tekrarlanan istek eksik bulmaz, hiçbir şey kurmaz.
- **Sahibin bağımsızlığı.** Paketler sıradan dağıtım paketleridir; CelikPanel
  kaldırılınca kalır.

Hâlâ zorunlu ve zaten kapılı olan: OpenSSH sunucusu (`sshd_missing`). Komut satırı için
başka zorunlu bir şey yok. Şema değişmedi; göç yok.

### Bileşen kaldırmak: tek bağımlılık kuralı (D-045, alpha.123)

Her kaldırma tek soru sorar: "kaldırılan şeye ne ihtiyaç duyuyor?" Yanıtı bileşen
bağımlılık haritası (`internal/core/component_rules.go`) ve Panel'in kendi kayıtları
(`cmd/panel/component_removal_plan.go`) verir. Kaldırma penceresi, kaldırma isteği,
birlikte kaldırma işlemi ve güvenlik acil durumu aynı planı okur.

- **Doğrulanmış ret (önkoşul).** Müşteri verisi ya da nesneleri, panelin kendi
  ihtiyaçları ve kendisi kullanılan bileşenler: `SERVICE_HAS_DEPENDENTS` (bileşenin
  tamamı) ya da `RUNTIME_IN_USE` (tek sürüm), 409, her ad `details` içinde, plan `plan`
  içinde ve her öğenin bağlantısıyla. Yapacak olan: yönetici. Sonraki adım: her öğeyi
  bağlantısından taşımak ya da kaldırmak (site → PHP ya da Node.js sürümünü değiştirmek
  için kendi sayfası; veritabanı → Veritabanları; posta kutusu → alan adının Posta
  sekmesi; sertifika → SSL sekmesi; VPN eşi → VPN; karantina → sitenin Kötücül yazılım
  taraması; panel güvenlik duvarı → Güvenlik), sonra pencereyi yeniden açmak. "Zorla"
  yoktur.
- **Birlikte kaldırma.** Başka hiçbir şeyin kullanmadığı yaprak bileşenler (phpMyAdmin,
  phpPgAdmin, Roundcube, Rspamd, SpamAssassin) ve ayarlar (ClamAV'ın tarama takvimi)
  işaretli listelenir. İşaret kaldırılırsa kaldırma reddedilir (`REMOVAL_NEEDS_TOGETHER`,
  hiçbir şey kaldırılmaz). İşaretliyse Panel 202 ve kalıcı bir işlemle yanıtlar
  (`service_remove_together`, tek Agent kirası, niteleyici = sıralı üyeler): önce
  ayarlar, sonra her bağımlı, sonra hedef; her adım taze taramayla denetlenir. Sayfayı
  kapatmak işlemi durdurmaz. Sayfa o anki adımı, sonuç kaldırılanları söyler. Genel işlem
  kilidi bu işlemi tanır: işlem sürerken açılan sayfa (yenileme ya da panel yeniden
  başladıktan sonra) ona yeniden bağlanır; adımını, kimsenin bir şey yapması gerekmediğini
  ve kendiliğinden sürdüğünü söyler; kurulum sözleri ya da kopan bağlantı göstermez.
- **Bilinmeyen sonuç.** Kaybolan yanıt hiçbir şeyi yeniden başlatmaz: işlem kimliğiyle
  okunur. Panel yeniden başlarsa aynı çalışma sürer; gitmiş olan atlanır ve önce plan
  yeniden denetlenir; arada ortaya çıkan bir kullanım kalanını reddeder
  (`removal_blocked`, o ana dek kaldırılanlarla).
- **Bilinmeyen durum.** Okunamayan panel güvenlik duvarı durumu nftables'ın kaldırılmasını
  reddeder (`panel_firewall_unknown`); bir Node.js sürümündeki birimler okunamazsa bu bir
  nottur ve kaldırma çalışırken Agent yeniden bakar (`RUNTIME_UNITS_BOUND`, birimler
  adıyla; Panel hizmet uygulamalarını adlandırır).
- **Neler durur.** Hiçbir şeyin ihtiyaç duymadığı kaldırma, neyin durduğunu ve neyin
  çalışmaya devam ettiğini söyleyen düz bir onaydır (web postası, istenmeyen posta süzgeci,
  engelleme koruması, kötücül yazılım taramaları, SFTP sürerken N hesap için FTP, panelin
  kaydetmediği kullanım).
- **Sunumlar.** Planlar, bayi daraltmaları ve özel kümeler kaldırılan bileşenin ya da
  sürümün kayıtlarını kaybeder (`rights_set_items`); kaldırmayla birlikte denetim
  kaydına geçer. Bir Node.js hattı, o hattın başka bir sürümü kuruluyken sunulmaya devam
  eder.
- **Güvenlik acil durumu (D-043).** Kural onu engellemez; kaldırma adımı aynı bağımlıları
  gösterir. Bir Node.js sürümünde hâlâ çalışan hizmet uygulaması adımı önkoşul olarak
  durdurur (Agent'ın duvarı).
- **Kurulum.** Gereksinimleri karşılanmamış bileşen "önce başka bileşenler gerekiyor"
  penceresini açar; eksik her parça için **Önce … kurulsun**; bir görev için onu
  görebilen bileşenler listelenir.

Şema değişmedi; geçiş yok. Laboratuvar denetimi bekliyor (D-025).

### Bileşen kurmak: gerekenler, birlikte kurulum (D-045, alpha.124)

Kurulum penceresi aynanın sorusunu sorar: "bu bileşene ne gerekir?" Aynı harita
yanıtlar (`cmd/panel/component_install_together.go`, `GET
/api/v1/service/install-plan`), bileşen düzeyinde; paket adı yoktur.

- **Kurulu / birlikte / eksik.** Her gereksinim durumunu söyler: kurulu (sürümüyle),
  önce dağıtımın sürümüyle birlikte kurulacak ya da eksik ve bu pencereden kurulamaz.
- **Karşılanmamış önkoşul.** Burada kurulamayan bir gereksinim Kur'u kapatır; pencere
  her şeyden önce hangisi, neden ve sonraki adımı söyler: posta motorları posta
  kurulumuyla gelir (Bileşenler'deki E-posta kartı), bu sistemde sunulmayan bileşen,
  aynı görevi üstlenen başka bileşen (önce o kaldırılır) ya da kendi satırından kurulan
  çalışma ortamı. Yapacak olan: yönetici. Hiçbir şey değişmedi.
- **Bilinmeyen.** Okunamayan plan Yeniden dene ile söylenir; yanıt gelene dek Kur kapalı
  kalır. Durumu hiç gözlenmemiş gereksinim "henüz bilinmiyor" der; sonraki adım tarama.
- **Birlikte kurulum.** Onay, önce eksik gereksinimleri, sonra bileşeni tek kalıcı işlem
  olarak kurar (`service_install_together`, 202, tek Agent kirası, niteleyici = sıralı
  üyeler). Planınkinden farklı liste reddedilir (`INSTALL_PLAN_CHANGED`, 409, yeni
  planla); kurulamayan eksik gereksinim reddeder (`INSTALL_REQUIREMENT_UNAVAILABLE`).
  Sayfayı kapatmak onu durdurmaz; genel işlem kilidi onu izler, şu an kurulan bileşeni,
  kimsenin bir şey yapması gerekmediğini ve kendiliğinden sürdüğünü söyler, yeniden
  yüklemeden ya da panel yeniden başladıktan sonra ona bağlanır. Tarayıcı işareti asla
  işlem başlatmaz.
- **Hata.** Başarısız adım ondan önce kurulanları korur; sunucunun mesajı onları adlandırır
  ("Installed before this step and kept: …") ve adımın kendi yönlendirmesi gelir. Sonraki adım:
  nedeni okuyun, giderin, yeniden Kur'a basın; plan artık yalnız eksik kalanları listeler.
- **Sürdürme.** Panel yeniden başladıktan sonra aynı işlem sürer: plan taze taramayla
  yeniden okunur, kurulu olan atlanır, kimsenin onaylamadığı gereksinim işlemi durdurur
  (`install_plan_changed`) ve başka bir şey kurulmaz.
- **PHP araçları.** phpMyAdmin, phpPgAdmin ve Roundcube pencerede seçilen kurulu PHP-FPM
  sürümüyle çalışır (kuruluysa dağıtımınki, değilse en yenisi); kanıtlama seçilen sürümü
  asla değiştirmez. Roundcube seçilen sürüme taşınamazsa önceki sürümüyle kurulu kalır
  ve biten kurulum bunu, sonraki adım olarak Yönet penceresiyle söyler.
- **Depo değişikliği.** Paket düzeyinde kalan tek onay, bir deponun sürümünün dağıtımınkinin
  yerini almasıdır (örneğin Debian 12'de PostgreSQL (PGDG) deposundan libpq5): depo
  açıkça adlandırılır, asla "üretici" denmez.
- **PHP sürümü kaldırma.** Sitelerin kullandığı sürüm reddedilir (`RUNTIME_IN_USE`) ve ret
  üzerindeki PHP araçlarını da, taşınacakları kendi sayfalarına bağlantıyla adlandırır.

Şema değişmedi; geçiş yok. Laboratuvar denetimi bekliyor (D-025).

## Süren bir değişikliğin gerçek adımları (alpha.127, 2026-11-06)

Sahibin 6 Kasım 2026 kesin emri: iş sürerken sayfa kilitlenir ve bitene dek ne
yapıldığını adım adım söyler. alpha.126 alan adı silmeye gerçek adımlarını verdi;
diğer onaylı değişiklikler tek "Sunucuda çalışılıyor…" adımı gösteriyordu.
alpha.127, istek kimliğiyle (D-029) çalışan değişikliğin adımları için tek ortak
depo ekler: `cmd/panel/operation_steps.go`.

- İşleyici planını ve başladığı adımı söyler (`reportOperationPlan`,
  `reportOperationStep`). Adımlar kısa, sabit kodlardır; sözcükleri ekranındır
  (`web/src/lib/requestProgress.ts`, `opsteps` metin parçası).
- `GET /api/v1/operation-progress/{istek kimliği}` yalnız değişikliği gönderen
  kişiye yanıt verir: `running` (plan, adım, başladığı an), `done` (yanıtın durum
  kodu ve koruma sakladıysa yanıtın kendisi), `unknown` (çalıştıran süreç artık
  yok). Yalnız belleği ve saklanan satırı okur; hiçbir şeyi başlatmaz, yinelemez
  ya da yeniden yazmaz. Tek seferlik gizli bilgi asla döndürülmez.
- Değişikliğin kendi yanıtı bittiği adımı taşır (`X-CelikPanel-Operation-Step`).
  Hiçbir şey değişmeden önceki bir denetimdeki ret, eksik önkoşul olarak; diğer
  ret, o adımdaki hata olarak gösterilir; kaybolan yanıtta adım "bilinmiyor"dur.
- Kimlik, değişiklik sürerken sekmenin oturumunda tutulur; sayfa yenilenirse
  kilitli pencere sunucunun adımında yeniden açılır ve nasıl bittiğini söyler.
- Adımlar yalnız bellektedir, kanıt olarak saklanmaz: yeniden başlatmada istekle
  birlikte gider; satır sonucu bilinmiyor diye söyler.

Akışlar: sertifika isteği, yedekten geri yükleme, yedek oluşturma (artık kilitli
pencerede), PHP sürümü değiştirme, uygulama kurulumu ve WordPress araçları (kendi
kalıcı durumlarıyla). Kimlikle gönderilen PHP sürümü değişikliği artık korumalıdır
(başlıksız istek eskisi gibi çalışır). İlk giriş turu, soru ya da ilerleme penceresi
açıkken bekler ve onun altında durur.

Aynı sürüm diğer onaylı değişiklikleri de sunucunun bildirdiği adımlara geçirir
(`cmd/panel/operation_step_routes.go`, isteğe bağlı korumalı rotalar): sertifika
yükleme ve kaldırma, posta şifrelemesi (artık kilitli pencerede), DNS kaydı ekleme
ve silme (ekleme artık kilitli pencerede), PowerDNS onarımı, php.ini, barındırma
türü, hizmet başlat/durdur/yeniden başlat, kötü amaçlı yazılım karantina/geri
koyma/silme, veritabanı ve veritabanı kullanıcısı silme, CelikPanel'in veritabanı
hesabı ve hesap silme (ekip üyesi silme sunucuda adımını bildirir; sayfası
açılış yolunu büyütmemek için tek genel adımı korur). Kısa değişiklikler iki üç gerçek adımını
korur; ekran tek başına adım çizmez. Bunlarda sayfa yenilenince pencere henüz
yeniden açılmaz (değişiklik sunucuda sürer, sayfa sonucunu gösterir); alan adı
silme kendi adım deposunu ve deletion_already_running kuralını korur.

### Kara liste denetimi: listede, listede değil ya da denetlenemedi (alpha.133, 12 Kasım 2026)

Sahibe posta sunucusunun adresinin bir spam kara listesinde olduğu söylendi.
Değildi: Spamhaus, herkese açık bir DNS sunucusu üzerinden gelen soruları
reddeder (`127.255.255.254` yanıtı) ve her adres yanıtı "listede" diye
okunuyordu. Bir ret adres hakkında kanıt değildir; denetimin artık her
listenin belgelediği kodlara göre okunan üç sonucu vardır:

| Sonuç | Gösterim | Kim yapar | Sonraki adım |
|---|---|---|---|
| Listede (belgelenmiş listeleme kodu) | listenin adı, kırmızı | yönetici (müşteri için sağlayıcı) | adresi listenin kendi sitesinde sorgulayın, çıkarılma isteyin, yeniden denetleyin |
| Politika listesi (Spamhaus PBL) | "politika listesi", spam şikâyeti değil | barındırma sağlayıcısı ya da listenin çıkarma sayfası | sağlayıcıdan aralığı listeden çıkarmasını isteyin, yeniden denetleyin |
| Listede değil (NXDOMAIN) | temiz | kimse | — |
| Denetlenemedi: herkese açık DNS sunucusu reddetti, çok fazla soru, belgelenmemiş yanıt, zamanında yanıt yok ya da reddi listelemeden ayıramayan eski bir yönetim hizmeti | kartı ve alan adını hiç boyamayan, adres hakkında bir şey söylemediğini belirten gri satır | DNS sunucusu için yönetici (sağlayıcının ya da sunucudaki bir DNS sunucusu), aksi hâlde kimse | daha sonra yeniden denetleyin; eski hizmet durumunda panel güncellemesinden sonra |

Müşteri ve bayi, sunucu ayrıntısı olmadan kısa cümleyi görür. "Denetlenemedi"
kendiliğinden "listede" ya da "temiz" olmaz; onu yalnız yeni bir denetim
değiştirir.

### Yedek DNS sunucusunu bekleyen silme: hangi nedenler yeniden denetlenir (alpha.133, 13 Kasım 2026)

Lab'da yaklaşık 45 saniye ulaşılamayan bir yedek DNS sunucusu bir silme
denetimini "bir kişi yapmalı" durumuna çevirdi; yedek geri geldikten sonra da
silme, biri Sil'e yeniden basana kadar bekledi ve ekran tek bir teknik cümle
gösterdi. Bir silmenin DNS doğrulamasının her nedeni için kural:

- **CelikPanel kendi denetimlerini yalnız iki durumda durdurur:** başka bir
  denetim sonucu kanıtlanabilir biçimde değiştiremez (CelikPanel'in
  düzeltemediği bir denetim kaydı, `dns_peer_journal_unresolved`) ya da bu
  sunucunun DNS'i elle değiştiriliyor olabilir (bu sunucuda ya da çiftin
  kimliğinde bulunan sahip değişikliği). CelikPanel sahibin değişikliğinin
  üzerinden asla kendiliğinden iş yapmaz; yöneticilere tek bildirim gider ve
  değişiklik bitince alan adının satırındaki Diğer → Sil… aynı silmeyi sürdürür.
- **Diğer her neden yeniden denetlenir**; aynı yavaş aralıkla (15 saniye, ikiye
  katlanarak 5 dakikada bire kadar) ve neden ortadan kalkınca silme hiçbir şeye
  basmadan kendiliğinden biter. Nedeni ne olursa olsun üst üste altı bekleme
  sonucundan sonra yöneticilere tek bildirim gider ("takıldı"); denetimler
  sürer. Denetim, Diğer → Sil…'in çalıştırdığı denetimin aynısıdır; durum
  okumak asla bir denetim başlatmaz.
- **Yanıt vermeyen bir yedek kimseyi gerektirmez.** Kapalı, yeniden başlıyor,
  ulaşılamıyor ya da zamanında yanıt yok; bağlantı nasıl koparsa kopsun bir
  beklemedir.
- **Kimin yapacağı nedenin kendisinindir.** "Sizin bir şey yapmanız
  gerekmiyor" yalnız sonraki kendiliğinden denetimin silmeyi bitirebileceği
  yerde söylenir.

| Neden | Sahibin okuduğu | Kim yapar | Yeniden denetlenir |
|---|---|---|---|
| yedek henüz yetişmedi (`dns_peer_catching_up`) | yedek buna henüz yetişmedi | kimse (takılınca: yedeğin açık ve ulaşılabilir olduğu denetlenir) | evet |
| yedek yanıt vermedi (`dns_peer_proof_timeout:peer_exchange`) | yedek yanıt vermedi; yanıt verince biter | kimse (takılınca: aynı) | evet |
| bu sunucunun denetimi zamanında bitmedi (`dns_peer_proof_timeout`, `:local_check`) | denetim zamanında bitmedi | kimse (takılınca: sunucu meşgul mü; değilse Agent satırları gönderilir) | evet |
| bu sunucunun son denetimi tamamlanmadı (`dns_peer_journal_unknown`) | son denetim tamamlanmadı | kimse (takılınca: Agent satırları gönderilir) | evet |
| yedek yanıt verdi ama doğrulamadı (`dns_peer_inspection_unknown`; başarısız anahtar değişimi ya da bağlantı noktasında başka hizmet dahil) | yedek doğrulamadan yanıt verdi | yönetici ya da yedeği yöneten | evet |
| denetim erişimi kurulmamış (`dns_peer_enrollment_required`) | yedek henüz denetlenemiyor | yönetici: bu sunucuda Sunucu kurulumu | evet |
| denetim erişimi değişmiş ya da bu sunucunun kendi anahtarı kullanılamıyor (`dns_peer_enrollment_changed`) | denetim erişimi değişmiş ya da güvenilir değil | yönetici | evet |
| yedek başka bir sunucu anahtarı sundu (`dns_peer_enrollment_changed:host_key`) | yedek farklı bir kimlikle yanıt verdi | yönetici: erişimi yeniden kurmadan önce gerçek bir yeniden kurulum ya da anahtar değişikliği doğrulanır; değilse güvenlik sorunu | evet |
| yedeğin durumu kaldırmayı göstermedi (`dns_peer_native_unknown`; ayrıca `dns_peer_owner_edit_unknown:transfer_observed` / `:zone_answered`, yedek bölgeyi hâlâ sunuyor) | yedeğin yanıtı kaldırmayı göstermedi | yönetici ya da yedeği yöneten | evet |
| yedek kendi aktarımını reddetti (`dns_peer_catalog_transfer_refused`) | yedek denetiminin listeyi okumasına izin vermedi | yönetici ya da yedeği yöneten | evet |
| bu sunucu denetimini çalıştıramadı (`dns_peer_proof_internal`) | bu sunucu denetimini çalıştıramadı | yönetici: Agent satırlarını desteğe gönderir | evet |
| denetim sırasında bu sunucunun DNS'i değişti (`dns_peer_owner_edit_unknown`, yalın ya da `operation_attempt`, `engine_state`, `active_engine`, `native_binding`, `deletion_receipt`, `producer_catalog`, `catalog_probe`, `authority`) | doğrulanırken DNS değişti | yönetici: değişikliği tamamlar, ardından Diğer → Sil… | **hayır** (tek bildirim) |
| CelikPanel'in düzeltemediği denetim kaydı (`dns_peer_journal_unresolved`) | denetim kaydı CelikPanel'in düzeltemeyeceği bir durumda | yönetici: iki komut çıktısını desteğe gönderir | **hayır** (tek bildirim) |

Müşteri ve ekip üyelerine sunucunun yöneticisine başvurmaları söylenir;
hiçbir komut görmezler. Teknik ayrıntı ve komutlar yöneticinin kapalı
Ayrıntılar bölümündedir. Diğer silme nedenleri (yedek DNS sunucusunun
doğrulamasıyla ilgili olmayanlar) şimdilik tek cümlelerini korur. Açık:
yeniden denetlenen bir neden, sahip bekleme sırasında bu sunucunun DNS'ini
değiştirirse Agent'ın her değişikliği bekletmesine yine yol açabilir
(RESILIENCE-CONTRACT, "Dal a133/proofwait").

### Ana DNS sunucusunun ad kaydı isteğine yanıtı (alpha.139, 19 Kasım 2026)

alpha.135 lab'ında bir yedek DNS sunucusu ana DNS sunucusundan bir ad kaydı
istedi ve iki yanlış yanıt aldı: var olmayan bir kayıt için "bu ad zaten
kullanılıyor" (altyapı bölgesinin altındaki bir müşteri bölgesi bütün bölgeyi
reddettirdi) ve ana sunucunun günlüğünde hiçbir iz bırakmayan "bilinmiyor"
(bir alan adı silmesi DNS kilitlerini yaklaşık 29 saniye tuttu; isteyen
sunucunun sınırı 10 saniye). Ana sunucunun şimdiki yanıtları:

| Yanıt | Anlamı | Kim yapar | Nasıl sürer |
|---|---|---|---|
| oluşturuldu / güncellendi / zaten var | kayıt bölgede ve yayımlandı | kimse | genel DNS aktarım ve önbelleklerden sonra gösterir |
| `REMOTE_DNS_HOST_RECORD_CONFLICT` (409) | tam o adda çakışma: başka içerikli bir kayıt, araya giren CNAME/DNAME/yetki devri, kapalı bir kayıt ya da bu kanalın kaydı elle değiştirilmiş veya silinmiş | ana sunucunun yöneticisi | o kaydı Alan adları'nda düzeltir ya da kaydı elle ekler |
| `REMOTE_DNS_HOST_RECORD_OUTSIDE_ZONE` (409) | adı oradaki bir altyapı bölgesi yanıtlamıyor; orada barındırılan başka bir bölge (altyapı bölgesinin altındaki bir müşteri bölgesi) o adı yanıtladığında da | yönetici | kaydı o adın yönetildiği yerde ekler |
| `REMOTE_DNS_HOST_RECORD_ZONE_REVIEW` (409, yeni) | bölgenin kendisi şu anda bu bağlantıdan kayıt alamıyor: yerel birincil bölge değil, DNSSEC ile imzalı, sahipliği doğrulanmamış, dış ya da uzak DNS, sınırının üstünde; hiçbir şey yazılmadı | ana sunucunun yöneticisi | bölgeyi orada gözden geçirir ya da kaydı elle ekler |
| meşgul (503, `Retry-After`, kodsuz, yeni) | kilitleri başka bir DNS değişikliği tutuyor; ana sunucu en çok 3 saniye bekledi ve hiçbir şey uygulamadı | kimse | isteyen sunucu aynı isteği yeniden gönderir (kurulum: iki dakika sonra, en çok beş kez) |
| `REMOTE_DNS_HOST_RECORD_PENDING` (409) | kaydedildi, yayımı doğrulanmadı | kimse | aynı istek yayımdan sonra "zaten var" yanıtını alır |

Altyapı bölgesinin altında başka bir yerdeki müşteri bölgesi ya da üstündeki
bir bölge artık ad kaydını reddettirmez; kurulum incelemesinin kendi bölge
geneli kuralı bu sürümde değişmedi. Hiçbir şey uygulamayan her yanıt günlüğe
bir satır ve denetim kaydına bir satır bırakır (`dns.remote.host_record.refused`,
kodu ayrıntılarda); isteyen sunucu kilitler boşalmadan beklemeyi bıraktığında
da (önceden hiçbirini bırakmadan 401 dönüyordu). Yayımın kendisi isteyen
sunucunun 10 saniyesine sığsın diye kesilmez: daha uzun sürerse isteyen sunucu
"bilinmiyor" okur ve yeniden sorar; yineleme ilk yayım sürerken "meşgul",
sonra "zaten var" olur, asla ikinci bir yazma olmaz. Uzak DNS yayım alıcısı
aynı kilitleri aynı sınırla bekler ve 503 `REMOTE_DNS_BUSY` döner; gönderen
her sürüm kayıtlı yayımını saklar ve yeniden gönderir. Meşgul ad kaydı
yanıtının bilerek kodu yoktur: alpha.137 bir ikincil, kodlu her yanıtı kalıcı
ret, kodsuz bir 503'ü ise yeniden sorduğu "bilinmiyor" olarak kaydeder. Yeni
ZONE_REVIEW kodunu genel reddi olarak okur ("bu kaydı oluşturmadı; elle
ekleyin"). Şema: yok. Kod: `cmd/panel/remote_dns_host_record.go`,
`setup_dns_remote_receiver.go`, `server_setup_infrastructure_dns.go`;
`web/src/lib/serverSetupGuidance.ts`, `web/src/i18n/setupDNS/*.ts`. Testler:
`cmd/panel/remote_dns_host_record_receiver_test.go`,
`web/tests/server-setup-guidance.test.mjs`. Açık: gerçek bir çiftte lab
denemesi henüz yok; daha eski (alpha.137) bir ana sunucu bölge geneli bir
neden için hâlâ CONFLICT döner ve kurulum incelemesi, altında müşteri bölgeleri
olan bir ana alan adını hâlâ reddeder. Bu ret artık kendi nedeniyle söylenir:
plan incelemesinde (`server_setup_infrastructure_dns_zone_overlap`: burada
barındırılan başka bir bölge ana alan adının bölgesinin içinde ya da
çevresinde; bir kayıt çakışması değil; yönetici o bölgeyi Alan adları'nda
gözden geçirir, sonra planı yeniden okur) ve katılmada
(`server_setup_peer_zone_overlap`: katılan sunucunun adlarıyla ilgili değil;
bölge artık çakışmadığında kurulum kendiliğinden sürer).

### Yedek DNS sunucusunda web postası adres kaydı için "Ekle…" (alpha.139, 19 Kasım 2026)

Çiftin yedek DNS sunucusunda, web postası için denetlenen ad ana alan adının
içindeyse ve ana sunucuya DNS bağlantısı hazırsa, "Kopyala"nın yanındaki
"Ekle…" ana DNS sunucusundan A kaydını (ve bu sunucunun genel bir IPv6 adresi
varsa AAAA kaydını; isteğe bağlı) eklemesini ister. Başka her yerde yalnız
"Kopyala" sunulur. İstek gönderilmeden önce gösterilir, adımlarıyla kilitli
ilerleme penceresinde çalışır ve şunlardan biriyle biter:

| Son | Kim yapar | Sonraki adım |
|---|---|---|
| eklendi / zaten var / yeniden sorunca doğrulandı | kimse | sayfa genel DNS'i 20 saniyede bir, en çok 5 dakika okur |
| meşgul (ana sunucu hiçbir şey uygulamadı) | sahip, istediğinde | "Yeniden sor…" (yeni istek; asla iki kez eklemez) |
| 10 saniye içinde yanıt yok | kimse | 25 saniye sonra kendiliğinden bir kez yeniden sorulur; sonra "bilinmiyor", "Yeniden sor…" ya da Denetle |
| reddedildi: orada başka kayıt ya da elle değişiklik, ya da (eski ana sunucu) bölgenin kendisi | sahip, ana sunucuda | onun DNS düzenleyicisinde karar verir ya da Kopyala |
| reddedildi: oradaki bölgenin gözden geçirilmesi gerekiyor (ZONE_REVIEW) | ana sunucunun yöneticisi | o bölgeyi denetler, sonra yeniden Ekle ya da Kopyala |
| reddedildi: ad ana sunucunun tuttuğu bir bölgede değil ya da oradaki başka bir bölge adı tutuyor | sahip | kaydı adın DNS'inin yönetildiği yere ekler (Kopyala) |

Denetim kaydı: bu sunucuda `webmail.address.dns_record.*` (meşgul yeni), ana
sunucuda `dns.remote.host_record.*`. Kod:
`cmd/panel/webmail_address_dns_record.go`, `web/src/lib/webmailAddressRecords.ts`,
`web/src/components/WebmailAddressCard.tsx` (artık yalnız Roundcube sayfasında
yüklenir). Testler: `cmd/panel/webmail_address_dns_record_test.go`,
`webmail_address_dns_record_tls_test.go` (üretim alıcısına karşı gerçek TLS
üzerinden), `web/tests/webmail-dns-add-alpha135.test.mjs`. Açık: gerçek bir
çiftte lab denemesi henüz yok; kartın görünmesi için yedek sunucuda Roundcube
kurulu olmalıdır.

### alpha.143 laboratuvarının düzeltmeleri (alpha.144, 22 Kasım 2026)

Bileşen testleri ve bir laboratuvar denemesi (22 Kasım 2026; neyi
kanıtladığı ve neyi denetlemediği için alpha.144 sürüm notlarının
"Laboratuvarda denetlenenler" bölümüne bakın).

- **Sayfadan çıkıldı diye değişiklik kaybolmaz.** Yöneticinin başka hesapların
  girebildiği bir PostgreSQL veritabanını kapatması ya da geri alması (ve
  "Yeniden oku"), posta kutusu oluşturma ve otomatik yanıtı kaydetme, sayfanın
  istek kimliğiyle (D-029), tarayıcının iptal edemediği bir bağlamda, kendi
  süre sınırına kadar çalışır. Sayfayı yeniden açan sonucu okur; aynı istek
  yeniden gelirse kaydından yanıtlanır, asla iki kez çalışmaz. Yeni bir basış
  yeni istektir: değişikliği yapılmış bulur.
- **Başarısız kapatma ne olduğunu söyler.** Penceresi "Yapılmadı — hiçbir şey
  değiştirilmedi" adımıyla biter; doğrulanmamış sonuç "Sonuç henüz
  doğrulanmadı — yeniden gönderilmez" adımıyla. Neden satırı önce nedenin
  türünü söyler (kilit zamanında verilmedi, süre aşıldı, bağlantı koptu, yetki
  eksik, adı geçen şey yok, sunucu reddetti), sonra veritabanı sunucusunun
  iletisini tırnak içinde verir.
- **Panelde satırı olmadan sunucuda bulunan posta kutusu** asla iç hata
  değildir. Yöneticiye **Bu alan adına al** sunulur; yalnız kutunun klasöründe
  ileti yokken (hiçbir `cur/` ya da `new/` klasöründe dosya yokken) izin
  verilir: sunucunun bu adres için tuttuğu satırları okur, oradaki boyut
  sınırıyla satırı yazar ve parolayı alma penceresinde yazılanla değiştirir;
  önceki hiçbir parola çalışmaz. Sonra her posta kutusu gibi tutulur ya da
  silinir. Başkasına yöneticiye sorması söylenir; cümle yalnız istenen adresi,
  kişinin kendi alan adında adlandırır. Sunucu kutuyu artık tutmuyorsa, iki
  satırından yalnız birini tutuyorsa (sunucu sahibi kalan satırı siler) ya da
  CelikPanel'in yazmadığı bir biçimde tutuyorsa (sunucu sahibine bırakılır) ya
  da içinde posta varsa (sunucu sahibi sunucuda karar verir) alma reddedilir.
- **Takma ad DNS'te yanıt verir.** Aynı hesabın bu sunucuda tutulan bir
  bölgesinin içindeki takma ad oraya sitenin adreslerini alır (yayımlanmadıysa
  panelin saatlik turu yayımlar ve satırda "yayımlanmayı bekliyor" yazar; adda
  CelikPanel'in eklemediği bir adres kaydı varsa hiçbir şey eklenmez). Kayıtlar takma adla birlikte, yalnız CelikPanel'in eklediği
  kadarıyla kalkar.
- **Retler sayfanın dilinde:** takma adın sertifikası yeniden alınamadı,
  sertifika takma adı kapsamıyor, geçersiz ad, takma ad artık yok, HSTS
  kaldırmayı engelliyor, etkin sertifika yok.
- **Önceki biçimdeki web postası adresi** Şimdiki sorunlar'da bir satırdır
  (sahibin dosyası korundu, CelikPanel'in metni yanında; ya da nginx denetimi
  başarısız oldu, adını verdiği dosyayla). Dosya yeni biçime geçince
  kendiliğinden kalkar; Agent her açılışta yeniden dener.
- **Tek veritabanı** Şimdiki sorunlar'da ve uyarı e-postasında tekil söylenir.

### alpha.144 laboratuvarının düzeltmeleri (alpha.145, 23 Kasım 2026)

- **Güvenlik: web postasının yerel sunucusu yalnız CelikPanel'in kendi
  denetimlerini yanıtlar.** `/run/celikpanel-webmail.sock` soketi 0666'dır
  (nginx öyle açar); bu yüzden sunucudaki her hesap ona bağlanabilir (ağ
  değil). alpha.144'e dek Roundcube ağacının bütün dosyalarını, bağlı eklenti
  ve tema klasörleriyle (nokta dosyaları, `.bak` gibi kopyalar, ayar dosyaları)
  veriyor ve oradaki her `.php` dosyasını çalıştırıyordu. Artık yalnız
  `/webmail/` (Roundcube'un giriş noktası, çalışan tek PHP), `/webmail/skins/`
  altındaki stil dosyaları ve CelikPanel'in PHP denetimi yanıt verir; gerisi
  bulunamaz. Panel'in hazırlık denetimi ve Agent'ın kanıtı (PHP denetimi,
  sayfa ve stil dosyası) yalnız bunları sorar. CelikPanel'in önceki metni
  güncellemeden sonra Agent'ın ilk açılışında yeniden yazılır (yapılandırma
  denetimi, tek yeniden yükleme; hata olursa dosya geri konur ve açılış
  sürer); sahibin dosyası korunur, CelikPanel'in metni yanına
  `celikpanel-webmail.conf.celikpanel-pending` olarak konur ve Şu anki
  sorunlar'da adres satırının adressiz biçimi çıkar (kim yapar: sunucu
  sahibi). PHP denetimi soran kişiye yalnız hangi PHP sürümünün çalıştığını
  ve web postasının hangi uzantılarının eksik olduğunu söyler.
- **Web postası gönderir.** İlk sürümden beri Roundcube yapılandırması postayı
  bu sunucunun 587'deki gönderim hizmetine şifresiz veriyordu
  (`smtp_host 'localhost:587'`); hizmet ise girişi yalnız şifreli bağlantıda
  kabul ediyor, bu yüzden her ileti "kimlik doğrulanamadı" ile kalıyordu.
  Yapılandırma artık `tls://127.0.0.1:587` ve kutunun kendi girişini
  kullanır; yalnız 127.0.0.1 için sertifikanın adı ve zinciri denetlenmez
  (bağlantı sunucudan çıkmaz; hizmet posta adının sertifikasını ya da o yokken
  kendi imzalı bir sertifikayı gösterebilir). Başka her ad tam denetimi korur.
- **Kurulu sunucularda** dosya CelikPanel'in kendi metniyse (adres satırlarıyla
  ya da onlarsız) güncellemeden sonra Agent'ın ilk açılışında düzeltilir; kipi
  ve sahibi korunur; yeni dosya yerine konmadan önce son sahibini ve kipini
  alır. Sahibin değiştirdiği dosya korunur; web postası onunla gönderemiyorsa
  CelikPanel'in şimdiki metni (dosyanın kendi `des_key` değeriyle, yalnız root
  okuyabilir) yanına `config.inc.php.celikpanel-pending` olarak konur ve Şu
  anki sorunlar'da tek satır çıkar (`webmail_cannot_send`, kim yapar: sunucu
  sahibi); satır bu metni, metin konamadıysa dosyanın kendisini ve yazılacak
  iki satırı söyler. "Gönderemiyor" şu demektir: yerel döngü adı
  (`localhost`, `127.0.0.1`, `[::1]`) `tls://` ya da `ssl://` olmadan 587'de
  ya da kapısız; ya da `tls://`/`ssl://` ile ama dosyada hiç
  `smtp_conn_options` ataması yokken. Bu durum kalkınca satır kendiliğinden
  kalkar; sahibin kendi gönderim ayarı (başka bir ad, kendi
  `smtp_conn_options` ayarı, CelikPanel'in okuyamadığı bir değer, eski
  `smtp_server` anahtarı) adlandırılmaz. Bilinen açık: `/* … */` yorum
  bloğunun içindeki bir atama etkin sayılır. Bekleyen metin dosyası
  CelikPanel'indir; gerekmeyince adıyla silinir.
- **Yeniden yazılamayan önceki CelikPanel metni** (salt okunur dosya sistemi,
  değiştirilemez işareti, dolu disk) aynı satırdır ama kendi sözleriyle: neden
  Agent günlüğündedir; sunucu sahibi nedeni giderir ve Agent'ı yeniden
  başlatır, Agent dosyayı kendisi yeniden yazar. Dosya elle düzenlenmemeli:
  yoksa sahibin dosyası sayılır ve CelikPanel onu bir daha yazmaz.
- Son bileşen denetimi gönderemediğini okuduğu sürece Webmail profili "kurulu
  ve doğrulanmış" görünmez; Onar düğmesi yine sunulur ama dosyayı düzeltemez
  (profil Şu anki sorunlar'a bakmayı söyler).
- **alpha.144'e geri dönülürse** web postası göndermeyi sürdürür, ama
  alpha.144 yeni metni tanımaz: yapılandırmayı sahibin değiştirdiği dosya sayar
  ve sunucu yeniden güncellenene dek web postasının kendi adres satırlarını
  açıp kapatamaz.
- **Bekleyen takma ad DNS kaydı**, bölgenin bekletilen değişikliği
  yayımlanınca ya da bölgenin kendi bekleyen yayını (yedeğin yetişmesi)
  tamamlanınca — o zaman saatlik turun kendi adımıyla, bölgenin yeniden
  yayımlanmasıyla — beklemeyi bırakır, bir sonraki saatlik turu beklemez;
  beklerken bölgenin uyarısı değişikliği yeniden yapmayı istemez, takma ad
  kayıtlarının kendiliğinden yayımlanacağını söyler.
- **PostgreSQL kapatma ya da geri alma** penceresi sonucu söyleyen bir
  başlıkla biter (kapatıldı, kapatılamadı, bilinmiyor); sürmekte olan
  "… kapatılıyor" başlığıyla bitmez.

Kod: `cmd/agent/webmail_sending.go`, `webmail_rpc.go`,
`cmd/panel/webmail_address_problem.go`, `mail_profiles.go`, `alias_dns.go`,
`dns_pending_publication.go`. Testler: `cmd/agent/webmail_sending_test.go`,
`cmd/panel/a145_webmail_send_test.go`, `web/tests/a145-webmail-send-lab.test.mjs`.

### Uzun bir değişiklik sonsuza dek "sürüyor" kalmaz (alpha.145 laboratuvarı, D1, 23 Kasım 2026)

alpha.145 laboratuvarında bir web postası güncellemesi panelde "sürüyor"
olarak kaldı ve panelin web işlemi yeniden başlatılana dek her bileşen ve
kurulum değişikliği "başka bir işlem sürüyor" diye reddedildi. Panel, Agent
kirasının tek bir yenilemesi yanıtsız kalınca güncellemenin işçisini
durdurmuştu; Agent adımı yine de bitirdi, adım sürerken Panel'in Finish
isteğini reddetti ve Panel 15 saniye sonra işlemin sonunu kaydetmeden
vazgeçti. Bileşen kurulumu, birlikte kurma, birlikte kaldırma, posta
profilleri, Node.js çalışma ortamları, kurulum adımları ve web postası
adresleri de aynı yoldan geçiyordu.

- **Satırı çalışan panel kapatır.** Finish reddedilir ya da yanıtı kaybolursa
  aynı goroutine Agent'ın işini hiçbir şey değiştirmeden iş bitene dek okur
  (sınır işin kendi son tarihi), sonra bu tek satır için başlangıç
  kurtarmasının uzlaştırmasını çalıştırır: başarılı iş başarılı, başarısız
  iş nedeniyle kaydedilir; yarıda kalan iş yeniden başlatmadaki gibi ele
  alınır. Web postası güncellemesi ya da adresi yalnız yeniden okunur.
  Kurulum, kaldırma ya da posta profili ilk çalışma bittikten sonra baştan
  bir kez daha çalıştırılır ve adımlarının yinelenmesinin zararsız olmasına
  dayanır; bir o kadar daha sürebilir. Süreç kilidi baştan sona tutulur, bu
  yüzden iki adım çakışmaz; çalışan panel bir satırı en çok bir kez yeniden
  çalıştırır (her yeniden başlatma, önceden olduğu gibi, bir kez daha izin
  verir).
- **Bu sırada ekranın söyledikleri.** İşlem "panel bu değişikliğin sonunu
  sunucu ajanına kaydedemedi; sunucunun ne yaptığını okuyor", sonra
  "değişiklik sunucuda bitti; panel sonucu kaydediyor" olarak görünür; her
  biri türüne göre ardından ne olacağını söyler. Kim yapar: kimse;
  kendiliğinden biter. Bu sırada reddedilen değişiklik de aynısını söyler
  (`service_operation_busy`, neden `settling`).
- **Kapatılamazsa** — Agent iki dakika boyunca hiçbir okumayı yanıtlamaz,
  Agent'ın işe dair kaydı yoktur (sonucu bilinmiyor), işin son tarihi geçer,
  yeniden çalıştırma sunucu meşgul olduğu için iki dakika boyunca reddedilir
  ya da panelin veritabanı yazmayı reddeder — işlem bunu söyler, süreç
  kilidi bırakılır (yarıda kalan iş hâlâ etkinken Agent başka her kirayı
  reddeder; iş bittikten sonra güvenlik duvarı, DNS ve posta TLS
  değişiklikleri, kurulum bir sonraki açılışta yeniden çalıştırılmadan önce
  yeniden kabul edilir), reddedilen değişiklik sunucu sahibinin adımlarını adlandırır
  (neden `unsettled`) ve Şu anki sorunlar'da tek satır çıkar
  (`service_operation_unsettled`, kim yapar: sunucu sahibi): önce Agent'ı
  denetleyin (`sudo systemctl status celikpanel-agent`, durmuşsa başlatın),
  sonra `sudo systemctl restart celikpanel-panel`; bu yalnız panelin web
  işlemini yeniden başlatır ve açılıştaki kurtarma yapılanı kaydeder (web
  postası güncellemesi ya da adresi yalnız okunur; kurulum, kaldırma ya da
  posta profili baştan bir kez daha çalıştırılır). Kilit tutulduğu sürece
  (en çok Agent'ın iki dakikalık sessizlik sınırı ya da iş bitene dek) DNS,
  güvenlik duvarı ve posta TLS değişiklikleri onu bekler.
- **Tek bir geç yenileme, kaybolmuş bir Agent değildir.** İşçi Agent'ın kesin
  yanıtıyla (kira kaybedildi ya da başkasının, iş bitti) ya da Agent'ın
  yanıtladığı son yenilemeden, gönderildiği andan sayılarak 45 saniye sonra
  durdurulur. Bir yenileme kalan sürenin tamamı kadar bekleyebilir (zamanında
  gelen geç bir yanıt adımı korur), yanıtsız kalan yaklaşık bir saniye sonra
  yeniden istenir ve ilki kiranın istendiği andan sayılarak planlanır; bu
  yüzden durma en geç Agent'ın 60 saniyelik kirası bitebilmeden 15 saniye önce
  gelir ve panelin günlüğünde ne zaman ve neden durduğunu söyleyen bir satır
  çıkar ("worker stopped: no lease renewal answered for …"). v0.1.0-beta.11'e
  kadar 20 saniyelik kirada 15 saniyeydi; yavaş bir sunucu paket kurarken buna
  yetişemedi. Kural her
  tek başına değişikliği de yönetir (güvenlik duvarı, DNS, posta TLS,
  sertifikalar, VPN, web postası). Agent'ın kira kuralları değişmedi.
- **Çalışan paket yöneticisi kendi saatimizle asla durdurulmaz.** Biten kira,
  iptal edilen işlem, dolan süre ya da vazgeçen çağıran, paketleri ya da
  listelerini değiştiren bir komuta (apt, dpkg, pacman, dnf) ulaşmaz. Komut
  kendisi biter, o işlemin başka komutu başlamaz, işlem kaydedilmiş nedeniyle
  sona erer; panel bu sonucu bulup oradan sürdürür. Salt-okur çağrılar
  (benzetim, sorgu) sınırlarını korur. Önceki işlem yarıda kaldığı için
  reddedilen kurulum ya da kaldırma bunu kurulum sayfasında, Bileşenler
  penceresinde ve DNS sunucusu değişikliğinde, **Tamamla** düğmesiyle ve ikinci
  yol olarak sunucunun sahibinin çalıştıracağı tek komutla söyler. Üç durum vardır; her birinin cümlesi ve
  komutu ayrıdır: "dpkg was interrupted" `sudo dpkg --configure -a` ile
  tamamlanır; dosyaları açılırken yarıda kesilen paket (dpkg'nin `reinstreq`
  işareti) o komutta hata verir ve `sudo apt-get install --reinstall
  <paketler>` ile onarılır; komut dpkg'nin işaretlediği bütün paketleri
  adlandırır; başkalarının gerektirdiği paketleri açmadan yarıda kesilen iş (apt:
  "Unmet dependencies. Try 'apt --fix-broken install'") paket adı taşımayan ve
  yarım açılanları da yeniden kuran `sudo apt-get install --fix-broken` ile
  onarılır. dpkg'nin işi de yarıdaysa komut önce onu tamamlar, sonra ötekini
  yapar. Üçüncü durumda apt benzetimi bile reddeder; bu yüzden kurulumdan ya da
  kaldırmadan önceki soru ve ilk kurulumun özeti de bunu söyler ve **Tamamla**'yı
  sunar. Panel
  bu metni asla çalıştırmaz ve göndermez. Agent'ın kendi servisini durdurmak, çalıştırdığını yine
  sona erdirir. Hangi durum olduğu, bir paket işi başarısız olduktan sonra bir
  kez okunan dpkg'nin kendi listesinden gelir; çıktı hiçbirini adlandırmasa da.
  Paket yöneticisinin kendi nedeni o zaman yanında durur.
- **İlk kurulumun DNS adımı**, paketleri yarımken başarısız olmaz, bekler. Önce
  bu nedeni söyler ve **Tamamla**'yı sunar; neyin yarım olduğu her bakışta Agent'a
  sorulur (yalnız okur), böylece yarım kalan yoksa düğme gider ve adım
  kendiliğinden sürer. Tam kurulu paket isteyen her denetim reddetmeyi sürdürür.
- **Elektrik kesintisinden sonraki başlangıç**, Agent kesilen değişikliğe henüz
  karar vermemişken üç saniyede bir, en çok yedi dakika yeniden sorar. O zamana
  kadar yeni değişiklikler bu nedenle reddedilir ve bekleyiş gösterilir; kim
  yapar: hiç kimse. Süre dolunca sonuç "bilinmiyor" kalır ve Şu anki sorunlar
  yöneticinin ne yapacağını söyler. Yeniden sormak, başlangıçtan sonra başlamış
  bir değişikliği asla iptal etmez.
- **Bir paket yarım olduğu için karar veremeyen başlangıç** (27 Aralık 2026),
  reddedilen değişiklikte bunu söyler; Bileşenler'de ve Kurulum'da **Tamamla** ve
  komut bu nedenin altında durur. Kim yapar: yönetici Tamamla'ya basar ya da gösterilen komutu
  çalıştırır. Kabul edilen tek değişiklik Tamamla'dır; o da yalnız Agent yarım
  paket adlandırırken. Panel işin bittiğini 3 ile 20 saniye arasında bir okuyarak,
  en çok bir gün, kendisi fark eder; kesilen değişikliği sonuçlandırır ve
  değişiklikleri açar; yeniden başlatma gerekmez. Bekletilen bir kurulum başlatma
  nedenini söyler ve özeti korur.
- İlk kurulumun **geri alınan DNS adımı** da, paketleri yarımken **Tamamla**'yı
  sunar.
- **Yeni panel başladıktan sonraki güncelleme denetimleri** kısa bir paket komutunu
  toplam en çok 60 saniye bekler; günlük bunu ve bir şey yapılması gerekmediğini
  söyler. Duruş, denetimin kendi nedenini adlandırır. Otomatik kurtarma tamamlar.
- **Tamamla** (26 Aralık 2026, yalnız yönetici, dpkg kullanan sistemler).
  Basılınca önce Agent'a neyin yarım kaldığı sorulur (`GET
  /api/v1/service/packages/finish`, yalnız okur). Panelin kendi penceresi
  paketleri adlandırır; onları sunucunun paket yöneticisinin tamamlayacağını,
  içlerinden bir programın yeniden başlayabileceğini, hâlâ gerektirdikleri
  paketlerin de kurulacağını, hiçbir şeyin kaldırılmayacağını, kurulu başka hiçbir
  paketin güncellenmeyeceğini ve var olan ayar dosyalarının korunacağını söyler. Tek onay tek kayıtlı işlem başlatır
  (`package_finish`); istek yalnız kimliğini taşır, komut ya da paket adı
  taşımaz. Agent yeniden okur, `dpkg --configure -a` çalıştırır; hâlâ yarım
  kalan varsa tek bir `apt-get install --fix-broken` ile dpkg'nin `reinstreq`
  diye işaretlediklerini yeniden kurar ve yarım kalanların gerektirip sunucuda
  olmayanları kurar. İkisinden sonra dpkg'nin hâlâ `reinstreq` diye işaretlediği
  paket adıyla yeniden kurulur; ancak bir benzetim hiçbir şeyin kaldırılmayacağını
  ve başka hiçbir paketin değişmeyeceğini gösterirse. Paket kaynakları onu
  sunmuyorsa yanıt bunu söyler. Sonunda dpkg'ye sorar. Sonuçlar ayrı kalır: tamamlandı,
  eklenenlerin adlarıyla (ya da yarım kalan yoktu); hâlâ yarım, adlarıyla ve
  paket yöneticisinin kendi satırıyla; bir paket kaldırılacağı ya da kurulu
  başka bir paket değişeceği için durdu, adlarıyla; başka bir paket işi sürüyor,
  adıyla; başlamadı, nedeniyle; bilinmiyor. Kim yapar: yönetici Tamamla'ya
  yeniden basar (yalnız geriye kalanı yapar) ya da adı geçen nedeni sunucuda
  giderir; sonra yarıda kalan işi kendi düğmesiyle yeniden başlatır. İlk
  kurulumu hiç bitmemiş program, yeniden kurulana kadar kapalı kalır. Agent bunu
  yapabildiğini söylemezse (başka bir paket yöneticisi) düğme gösterilmez, komut
  tek başına durur.
- Başlangıçta, sunucunun meşgul diye (iki dakika) reddetmeyi sürdürdüğü bir
  yeniden çalıştırma satırı bitirir, çünkü başka adım yoktur: "sunucu meşgul
  kaldığı için yeniden çalıştırılamadı; ilk çalışmasının ne yaptığı
  bilinmiyor" (web postası güncellemesi ya da adresi için: "sonucu
  okunamadı"); kim yapar: yönetici bileşeni kendi sayfasında denetler,
  gerekirse değişikliği yeniden başlatır; başka değişiklikler yeniden kabul
  edilir.
- Bir kurulum adımı kabul edilen nokta güncellemelerini satırında tutar; bu
  yüzden yeniden çalıştırma, incelemenin kabul ettiği gibi istenir.
- Yarıda kalan web postası güncellemesinin ya da adresinin sonuç cümleleri
  ve kesintiden sonra biten işlemlerin denetim satırları artık "panel yeniden
  başladıktan sonra" demez: işlemin yarıda kaldığını söyler.
- **D-025.** Dayanıklılık sözleşmesinin 2. ve 4. ilkeleri; neyin değiştiği,
  sınır, varsayım, (olmayan) şema geçişi ve açık kalanlar orada kayıtlıdır
  (fix/d1-stuck-operation dalı).

Kod: `cmd/panel/service_operation_settle.go`, `service_operations.go`
(`reconcileInterruptedServiceOperationLocked`, başlangıç kurtarmasıyla
ortak), `service_mutation_agent.go`. Testler:
`cmd/panel/d1_stuck_operation_test.go`, `web/tests/d1-stuck-operation.test.mjs`.

### Bir PostgreSQL veritabanının başka bir kümeye kopyalanması kapatıldı (aday alpha.158, 5 Aralık 2026)

- **`PG_COPY_CLOSED`** (panel, 409) ve **`COPY_CLOSED`** (Agent):
  doğrulanmış bir ret; hiçbir şey okunmadan ya da değiştirilmeden verilir.
  Neden: CelikPanel bir PostgreSQL veritabanını başka bir kümeye
  kopyalamaz: kopya, veritabanını PostgreSQL yöneticisinin yetkileriyle
  okuyup yüklerdi. Hiçbir şey değiştirilmedi. Kim yapar: sunucunun
  yöneticisi, sunucuda. Sonraki adım: diğer kümede veritabanının
  kullanıcısını (roller bir kümeye aittir) ve veritabanını oluşturmak,
  dökümünü oraya postgres olarak değil, o kullanıcı olarak oturum açıp
  yüklemek. CelikPanel veritabanını bulunduğu kümede yönetmeye devam eder;
  elle oluşturulan sunucuda yönetilir. Hiçbir şey kendiliğinden sürmez ve
  hiçbir şey yeniden gönderilmez. PostgreSQL sayfası kopyayı sunmaz; oradaki
  tek satır aynısını "Hiçbir şey değiştirilmedi." olmadan söyler.
- **Geçişten önce kaynağın değişmediği kanıtlanamıyor** (`PG_SOURCE_CHANGED`,
  `PG_SOURCE_UNKNOWN`): hiçbir şey geçirilmedi; CelikPanel'in kaydı hâlâ
  kaynağı kullanır. Kim yapar: yönetici. Sonraki adım: kopyayı kaldırmak;
  sonra sunucunun yöneticisi veritabanını yukarıdaki gibi sunucuda
  taşıyabilir.
- **Kaynak kaldırılmadan önce değişmediği kanıtlanamıyor**
  (`PG_DROP_SOURCE_CHANGED`, `PG_DROP_SOURCE_UNKNOWN`): hiçbir şey
  kaldırılmadı. Kopya zaten kullanımda olabilir (geçişten sonra
  CelikPanel'in kaydı onu kullanır) ve o andan beri yazılanları içerebilir;
  bu yüzden kaldırılacak olan kopya değildir. Kim yapar: sunucunun
  yöneticisi, sunucuda. Sonraki adım: kaynağı kopyayla karşılaştırmak,
  yalnız kaynakta olanları kopyaya aktarmak ve kaynakta gereken bir şey
  kalmayınca veritabanını orada kaldırmak; kümesi, **Kaynağı kaldır…** bunu
  kaydedene kadar çalışmaya devam eder; ardından **Kaynağı kaldır…** bunu
  kaydeder. Bunun için Agent kopyanın var olduğunu ve kaynağın gittiğini
  tam olarak denetler; yazma sayaçları olmayan bir kanıt Agent'a boş bir
  beklenti olarak gönderilir ve bu, hâlâ var olan bir kaynağı asla
  kaldırmaz. Panelin ret kodları Agent'ınkilerdir (`PG_DROP_` + kodu: kopya
  gittiyse `COPY_MISSING`, bir küme çalışmıyorsa `CLUSTER_DOWN`).
- İkisinde de yapılamayan bir okuma önce "Yeniden deneyin" der. Saklanan
  yazma sayaçlarının üçü de sıfır olan bir kanıt hiçbir şey kanıtlamaz
  (PostgreSQL temiz olmayan bir duruştan sonra istatistiklerini atar) ve
  bilinmiyor diye reddedilir. Denetimler yazma sayaçlarını ve katalogdaki
  tablo listesini karşılaştırır; satırlar yeniden sayılmaz. Bir `TRUNCATE`
  işlemini, PostgreSQL'in iki yazma arasında temiz olmayan bir duruşunu,
  büyük nesneleri, yerinde yeniden yazılan bir tabloyu, yalnız yapı
  değişikliklerini ve dizi değerlerini görmezler: kaynak kaldırılmadan önce
  ona hiçbir şeyin yazmadığından emin olun.

Kod: `cmd/panel/postgresql_clusters_handlers.go` (`handlePGCopy`),
`cmd/agent/pg_move.go` (`CopyPostgreSQLDatabaseV1`, `pgSourceUnchanged`).
Testler: `cmd/panel/postgresql_clusters_handlers_test.go`,
`cmd/agent/pg_move_closed_test.go`, `web/tests/pg-clusters-alpha108.test.mjs`.

### Yeni bir sunucunun web postası imzalı en yeni yayındır (16 Aralık 2026)

- **Yeni kurulum neyi alır.** Web postasını (Roundcube) kurmak, CelikPanel'in
  sabitlediği hattın (bugün 1.6) en yeni kararlı yayınını alır; yayın,
  güncelleme önerisiyle aynı kuralla seçilir ve yalnız imzası Roundcube'un
  imza anahtarıyla doğrulanırsa, bir güncellemedeki denetimin aynısıyla,
  kabul edilir. Asla taslak, ön sürüm ya da başka bir hat almaz; sabitlenmiş
  yayından (1.6.22) eskisini de asla almaz. Ağa ulaşılabiliyorsa kurulumdan
  hemen sonraki güncelleme denetiminin önereceği bir şey yoktur.
- **Yeni yayın kullanılamadığında.** Roundcube'un yayın listesi, yeni arşiv ya
  da imzası alınamazsa veya imza doğrulanmazsa onun yerine sabitlenmiş yayın
  kurulur ve yalnız sabitlenmiş sağlama değeriyle kabul edilir; ağdan başka
  hiçbir şey kullanılmaz. Neden Ajan'ın günlüğündedir (`journalctl -u
  celikpanel-agent`, `roundcube install:` ile başlayan satırlar; reddedilen
  bir imza `REFUSED Roundcube <sürüm>: …` diye yazılır). Kim yapar: kurulumun
  kendisi için kimse; kurulum bitti. Sonraki adım: Roundcube sayfası daha
  sonra daha yeni bir yayın olduğunu söylediğinde oradan güncelleyin; saati ve
  ağı doğru olan bir sunucuda tekrarlanan bir `REFUSED` satırını CelikPanel'e
  bildirmeye değer.
- Kurulu bir web postası bundan etkilenmez; önceden olduğu gibi yalnız
  yönetici **… sürümüne güncelle** düğmesini onayladığında güncellenir.

Kod: `cmd/agent/roundcube_install_source.go`
(`fetchRoundcubeInstallArchive`), `cmd/agent/webmail_rpc.go`
(`installRoundcubeWith`, `roundcubeVersion`). Testler:
`cmd/agent/roundcube_install_source_linux_test.go`,
`web/tests/mail-profile-ui-contract.test.mjs`.

### Bir Node.js indirmesi yalnız yayımcısının imzası doğrulanınca kurulur (D-054, 16 Aralık 2026)

- **Her Node.js kurulumunun denetlediği.** Çalışma ortamı çekmecesinden bir
  Node.js hattı kurmak, kurulu bir hattın daha yeni yamasını kurmak ya da kurulum
  sihirbazının seçtiği sürümü kurmak aynı yoldan geçer: CelikPanel sürümün
  `SHASUMS256.txt` dosyasını ve imzası `SHASUMS256.txt.sig` dosyasını nodejs.org'dan
  alır, listeyi yalnız imza bu panele yerleşik bir Node.js yayımcı anahtarıyla
  doğrulanınca kullanır ve arşivi bu imzalı listeyle denetler. İmzasız listeye geri
  dönüş yoktur. Her ret ne olduğunu, hiçbir şeyin değiştirilmediğini ve ne
  yapılacağını söyler; üçü birbirinden ayrılır: *alınamadı* (ağ sorunu: sunucunun
  nodejs.org'a ulaştığını denetleyin, sonra yeniden deneyin); *imza yanlış ya da bu
  panelin tanımadığı bir anahtarla atılmış* (Node.js'i başka bir kaynaktan kurmayın;
  Node.js yeni bir yayımcı eklediyse yeni anahtarı bir CelikPanel güncellemesi
  getirir); *arşiv imzalı listeyle uyuşmuyor, listede yok ya da indirilen bir dosya
  Node.js'in yayımladığı her dosyadan büyük* (daha sonra yeniden deneyin; asla başka
  bir kaynaktan değil). Kim yapar: yönetici, Bileşenler'den.
- **Bir sürüm reddedilince.** Hiçbir şey kurulmaz: yerine başka bir sürüm denenmez
  ve önceden kurulu olan olduğu gibi kalır. İmzası yüzünden reddedilen bir sürüm bir
  gün boyunca yeniden indirilmez ve çekmece onu yeni diye göstermez; panel
  güncellemesi bunu sıfırlar. Nasıl sürer: Node.js sonraki sürümü yayımlayınca ya da
  yeni bir yayımcının anahtarını getiren bir panel güncellemesinden sonra çekmece
  daha yeni yamayı yeniden önerir.
- **Hangi hatlar sunulur.** En yeni üç LTS hattı (16 Aralık 2026'da 26, 24 ve 22).
  20 hattı artık sunulmaz: destek süresi 30 Nisan 2026'da bitti ve en yeni sürümü
  yalnız Node.js'in 9 Aralık 2026'da ele geçirilmiş sayarak iptal ettiği, bu panelin
  güvenmediği bir anahtarla imzalı. Zaten kurulu bir Node.js 20 eskisi gibi
  gösterilir ve çalışmayı sürdürür; ona daha yeni bir yama önerilmez. Kim yapar:
  yönetici, uygun bir zamanda sitelerini sunulan bir hatta taşır.

Kod: `cmd/agent/node_release_signature.go` (`verifyNodeReleaseSums`,
`nodeVerifiedSum`), `cmd/agent/node_release_keys.go`, `cmd/agent/runtime_rpc.go`
(`installNodeVerified`, `parseNodeLTS`), `cmd/agent/node_patches.go`,
`cmd/panel/service_operations.go` (`runNodeInstall`). Testler:
`cmd/agent/node_release_signature_test.go`, `cmd/agent/node_patches_test.go`,
`cmd/panel/node_release_signature_test.go`, `web/tests/node-signature.test.mjs`.

### Tamamlanmış bir DNS sunucusu değişikliğinin son adımı beklerken (17 Aralık 2026)

Bir DNS sunucusu değişikliği (Sunucu -> DNS) önce tamamlanır, sonra son adımını
çalıştırır: güvenlik duvarında DNS'in (53. bağlantı noktası) açılması ya da
devralınan bir PowerDNS'te bölgelerin düzene sokulması; ardından bileşen
denetimi. Yetkili DNS sunucusu kartı iki durumdan hangisinin geçerli olduğunu,
yalnız o adımın bir çalışması tam o değişiklik için hâlâ bekler durumda
bittikten sonra söyler (tamamlanmanın hemen ardından adım çalışırken asla):

- **Adım sunucuyu bekliyor.** Neden: başka bir değişiklik ya da paket
  yöneticisi çalışıyordu ve kendiliğinden bir deneme hâlâ sırada. Kim yapar:
  kimse; CelikPanel adımı kendiliğinden yeniden çalıştırır (yaklaşık 15 sn, iki katına
  çıkarak 5 dakikaya kadar, en çok 24 deneme, hiçbir zaman başka bir
  değişikliğin yanında değil) ve karttaki Durumu yenile onu hemen dener. Nasıl
  sürer: adım biter ve uyarı kendiliğinden kalkar; uyarı görünürken kart
  durumu kendisi yeniden okur (yalnız okuma).
- **Adım bitmedi.** Neden: başka bir nedenle başarısız oldu ya da her
  kendiliğinden deneme sunucuyu meşgul buldu. Kim yapar: sunucunun yöneticisi.
  Sonraki adım: karttaki Durumu yenile adımı yeniden çalıştırır. Nasıl sürer:
  adım bitince uyarı kalkar.

Yeni bir DNS sunucusu değişikliği önce bekleyen adımı çalıştırır. Adım hâlâ
bekliyorsa yeni değişiklik 409 `DNS_ENGINE_FOLLOW_UP_PENDING` ile reddedilir
(`host_busy` nedeni yalnız kendiliğinden bir deneme sıradayken): hiçbir şey
başlatılmadı; adım bitince yeni değişiklik yeniden başlatılır. PowerDNS'ten
BIND'e bir değişiklik, PowerDNS CelikPanel'in yayımlamadığı bir bölge, kayıt
ya da anahtar sunduğu için reddedilirse `DNS_ENGINE_CHANGE_NOT_COMMITTED`,
neden `pdns_authority_outside_manifest` döner: hiçbir şey değiştirilmedi,
PowerDNS yanıt vermeye devam eder; yönetici o bölgeyi CelikPanel'e ekler ya da
PowerDNS'ten kaldırır, sonra aynı değişikliği yeniden başlatır.

Kod: `cmd/panel/dns_engine_follow_up.go`, `cmd/panel/dns_engine_post_commit.go`
(`reconcileDNSEnginePostCommitLocked`), `web/src/components/DNSEngineCard.tsx`.
Testler: `cmd/panel/dns_engine_follow_up_test.go`,
`web/tests/dns-engine-follow-up.test.mjs`.

## Bir hesabın kullanıcı adını değiştirmek (19 Aralık 2026)

Kaynakta; kurulu bir sunucuda ölçülmedi. Bir hesabın giriş yaptığı adın nasıl
değiştirileceğini anlatmadan önce bunu okuyun.

**Nerede.**
- Kişinin kendi adı: Hesabım → "Kullanıcı adı" kartı (`/account#username`),
  Parola'nın üstünde. "Kullanıcı adını değiştir" panelin kendi penceresini açar:
  mevcut ad, yeni ad ve mevcut parola.
- Yönetilen bir hesap: Kullanıcılar → satırdaki "Kullanıcı adını değiştir".
  Yönetici, yönetici hesapları dışındaki her hesabı; bayi yalnız kendi
  müşterilerini değiştirir. Yöneticinin parolası, parola sıfırlamada olduğu gibi
  sorulmaz.

**Kural.** Hesap açılırkenki kuralın aynısı (`internal/auth/validate.go`): 3 ile
32 karakter, İngilizce harfler, rakamlar, nokta, tire ya da alt çizgi; bir harf
ya da rakamla başlar; "system" panele ayrılmıştır. Adlar girişteki gibi tam
karşılaştırılır: büyük/küçük harf fark eder, yalnız harf büyüklüğünü değiştirmek
de bir değişikliktir. Kaydet yalnız yeni ad mevcut addan farklıyken (kendi
değişiklikte parola da girilmişken) açıktır; Vazgeç hiçbir şeyi değiştirmez.

**Değişiklikten sonra.**
- Yeni ad hemen görünür: kart ve üst bilgi kimliği sayfa yenilenmeden yeniden okur.
- Sonraki giriş yeni adla yapılır; eski ad kimseyi içeri almaz ve başka bir
  hesaba verilebilir.
- Kendi değişiklik: değişikliği yapan tarayıcının oturumu sürer; hesabın diğer
  bütün oturumları kapanır. Yöneticinin değişikliği: adı değişen hesabın bütün
  oturumları kapanır, açtığı "Olarak giriş yap" oturumu da. İki adımlı kodunu
  bekleyen girişler baştan başlar; hesabın açık CelikDBManager pencereleri kapanır.
- Hesabın etkinliğine eski ve yeni adla bir `user.rename` kaydı düşer ("bir
  kullanıcı adını … olarak değiştirdi"). Önceki kayıtlar yazıldıkları adı korur.

**Kaydederken (D-033).** Alanlar ve düğmeler kilitlenir, değişikliğin
kaydedildiği ve başka bir şey gerekmediği yazılır. Kim işlem yapar: kimse;
beklenir. 20 saniye sonra ya da yanıt kaybolduğunda pencere sonucun henüz
bilinmediğini söyler (hata değildir) ve ad yeniden okunur. Sonraki adım: ada
bakın; hâlâ eskisiyse yeniden deneyin. Kendi değişiklikte her basış bir istek
kimliği taşır (D-029): kaybolan yanıt aynı kimlikle bir kez yeniden sorulur, ad
iki kez değişmez.

**Retler.** Hiçbir ret bir şeyi değiştirmez.

| Kod | Ekranın söylediği (Türkçe) | Kim işlem yapar, sonraki adım |
| --- | --- | --- |
| `account_username_invalid` (400) | "Bu kullanıcı adı kullanılamaz; hiçbir şey değiştirilmedi. Kullanıcı adı 3 ile 32 karakter arasıdır: …" | Kişi: kurala uyan bir ad; yeniden kaydeder. |
| `account_username_reserved` (400) | "Bu kullanıcı adı panelin kendisine ayrılmıştır; hiçbir şey değiştirilmedi. Başka bir ad girin." | Kişi: başka bir ad. |
| `account_username_unchanged` (409) | "Bu zaten hesabın kullanıcı adı; hiçbir şey değiştirilmedi." | Kimse; pencere kapatılır. |
| `account_username_taken` (409) | "Bu kullanıcı adını başka bir hesap kullanıyor; hiçbir şey değiştirilmedi. Başka bir ad girin." | Kişi: başka bir ad. Aynı ad için yarışan iki değişiklikten biri kazanır, öteki bunu alır. |
| `account_username_wrong_password` (403) | "Mevcut parolanız doğru değil; hiçbir şey değiştirilmedi. Giriş yaptığınız parolayı girin." | Kişi (yalnız kendi değişiklik): parola; yanlış denemeler parola değişikliğininkilerle birlikte sayılır. |
| `account_username_too_many_attempts` (429) | "Çok fazla deneme yapıldı; hiçbir şey değiştirilmedi. Birkaç dakika bekleyip yeniden deneyin." | Kişi: birkaç dakika bekler. |
| `account_username_changed_elsewhere` (409) | "Bu kaydedilirken hesap başka bir yerde değiştirildi; hiçbir şey değiştirilmedi. Sayfayı yenileyip yeniden deneyin." | Kişi: sayfayı yeniler, yeniden dener. |
| `account_username_request_invalid` (400) | "İstek okunamadı; hiçbir şey değiştirilmedi. Sayfayı yenileyip yeniden deneyin." | Kişi: sayfayı yeniler, yeniden dener. |

Hesabı yönetemeyen biri Kullanıcılar'ın olağan retlerini alır (müşteri ya da
ekip üyesi için 403, kendisinin olmayan hesap için 404). Böyle bir yanıt ya da
yukarıdaki kodlardan birini taşımayan başka bir yanıt hiçbir zaman sunucunun
kendi sözüyle gösterilmez: pencere panelin cümlesini söyler, sunucunun satırı
varsa Ayrıntılar altındadır.
- 404: "Bu hesap şu an değiştirebileceğiniz bir hesap değil ya da artık yok; hiçbir şey değiştirilmedi. Hesapları şimdiki hâliyle görmek için sayfayı yenileyin."
- 403: "Hesabınız bu kullanıcı adını değiştiremez; hiçbir şey değiştirilmedi. Bunu bir yönetici ya da hesabın bağlı olduğu bayi değiştirebilir."
- Diğerleri: "Kullanıcı adı kaydedilemedi; hiçbir şey değiştirilmedi. Yeniden deneyin; sürerse sunucunun yöneticisi nedeni Ayrıntılar altında okuyabilir."

**"Farklı giriş yap".** "Farklı giriş yap" oturumunda hesap, girilen hesaptır:
Hesabım o hesabın adını değiştirir ve operatörün değil o hesabın parolasını
sorar; Kullanıcılar o hesabın yetkileriyle çalışır. Etkinlik kaydı operatörü ve
adına işlem yapılan hesabı yazar.

**Eski adı koruyanlar.** Sunucuda hiçbir şey panel
hesabının adını taşımaz: site, FTP, SSH ve veritabanı hesapları alan adından
adlandırılır; hiçbir parola ya da yol bu adı içermez. Bir abonelik devri isteği,
alacak hesabın adını müşterinin yazdığı gibi korur; o hesabın adı sonradan
değişse de: müşteri bu metni kendi listesinde okur, değiştirmek ona hesabın yeni
giriş adını söylerdi. Onaylayanın penceresi onu "Müşterinin yazdığı ad: …"
olarak gösterir ve ondan hiçbir şey seçilmez: devri alacak hesabı onaylayan
listeden seçer ve kastedilen hesap olduğunu kontrol eder (yeniden adlandırmalardan
sonra bir adı şu an taşıyan hesap, müşterinin kastettiği hesap olmayabilir).
Geçmiş kayıtlar yazıldıkları adı korur: etkinlik kayıtları, saklanmış
bildirimler, devir istekleri ve bir devrin önceki sahip kaydı, gönderilmiş
e-postalar. Doğrulama uygulaması etiket olarak eski adı göstermeye devam eder;
kod çalışır.

**Boşalan ad ve komut satırı.** `celikpanel create-admin`, adı şu an bir müşteri
ya da bayi hesabının taşıdığı bir adla çalıştırılırsa hiçbir şeyi değiştirmez ve
"Bu kullanıcı adını bir müşteri hesabı kullanıyor; hiçbir şey değiştirilmedi.
Komuta başka bir ad verin ya da önce o hesabın adını panelde değiştirin."
cümlesiyle (aynı satırda İngilizcesiyle) durur; bir hesabı yalnız o hesap zaten
yöneticiyse günceller. Adla hesap kurtarma bağlantısını adın şimdiki sahibinin
kendi doğrulanmış adresine gönderir; boşalan bir ad onu başka birine
gönderemez.

Kod: `cmd/panel/account_username_handler.go`, `cmd/panel/admin_cli.go`, `web/src/components/ChangeUsernameModal.tsx`,
`web/src/components/AccountPage.tsx`, `web/src/components/UsersPage.tsx`,
`web/src/lib/ownIdentity.ts`. Testler: `cmd/panel/account_username_handler_test.go`,
`cmd/panel/admin_credentials_test.go`, `web/tests/username-change-mounted.test.mjs`,
`web/tests/access-hold-runtime.test.mjs`.

### CelikPanel'in sonucunu doğrulayamadığı adım (bulgu D4-1, 19 Aralık 2026)

Debian 13'te bir ilk kurulumda posta profilinin sertifika alt adımı bir kez
"durable mail_tls_sync terminal state is uncertain: agent service mutation
response identity does not match the requested durable operation" ile durdu:
Agent, adımın bitiş isteğine başka bir isteğin işiyle cevap verdi; Panel kendi
sonucunu doğrulayamadı ve tahmin yürütmek yerine durdu. İkinci başlatma başarılı
oldu. Ekran "sunucu yöneticisi yukarıdaki nedeni bu sunucuda kontrol edip
giderir" demişti; oysa onarılacak bir şey yoktu.

Bu durum doğrulanmış bir hata değil, bilinmeyen bir sonuçtur. Hata kodunu
(`mail_profile_install_failed`) korur, adımı `result_unknown` olur; neden satırı
yalnız teknik ayrıntıdır. Neden: CelikPanel bu adımın sonucunu doğrulayamadı.
Kim yapar: sahip. Sonraki adım: Düzeltilmiş planı incele'yi seçip kurulumu
yeniden başlatmak (Bileşenler'de aynı kurulumu yeniden başlatmak). Nasıl
sürer: kurulum tamamlananları korur ve adımı yeni kimliklerle bir kez daha
uygular; bunun için sunucuda kontrol edilecek ya da onarılacak bir şey yoktur.
Aynı adımda ikinci kez durursa Teknik ayrıntılar altındaki satır sunucu
yöneticisi ya da destek içindir. İlk kurulum kartı, Bileşenler işlem penceresi
("kurulum durdu" başlığıyla) ve posta profilinin son deneme satırı bunu söyler.

Bu yönlendirmeyi yalnız o neden alır: `mail_tls_sync` bitişinin başka kimlikte
bir işle cevaplanması. Kaybolan bitiş cevabı, başarısız ya da uyuşmayan durum
okuması, hâlâ süren iş, öteki türler (DNS, güvenlik duvarı), yetki gerektiren
kurtarma, meşgul sunucu ve doğrulanmış hata eski yönlendirmelerini korur. Hiçbir
sonuç, kalıcı kural ya da Agent davranışı değişmedi; bu cevabı bilinmeyen sonuca
çeviren Panel kuralı sonraki bir sürümde ayrıca düzeltilir.

Kod: `cmd/panel/service_failure_guidance.go` (`serviceFailureResultUnconfirmed`),
`cmd/panel/mail_profiles.go` (`latest_attempt_unconfirmed`),
`web/src/lib/serverSetupGuidance.ts`, `web/src/components/ServerSetup.tsx`,
`web/src/components/ComponentOperation.tsx`, `web/src/components/OperationOverlay.tsx`,
`web/src/lib/componentOperationGuidance.ts`, `web/src/lib/mailProfileText.ts`.
Testler: `cmd/panel/service_failure_result_unknown_test.go`,
`web/tests/server-setup-install-failure.test.mjs`,
`web/tests/component-operation-guidance-runtime.test.mjs`,
`web/tests/mail-profile-text.test.mjs`.

## Web postası adresini kendisi alır (20 Aralık 2026)

Sahip (20 Aralık 2026): panel web postasına (Roundcube) istenmeden kendine ait
bir adres verir ve sahip bunu değiştirebilir. Bu, ilk kurulumun web postası
adımının sonunda, Bileşenler'den yapılan bir kurulumdan sonra (posta profili
dahil) ve web postası olup adresi olmayan bir sunucuda güncellemeden sonra
kendiliğinden olur.

- **Ad** yalnız panelin kendi kayıtlarından gelir: panelin ayarlarında
  kaydedilmiş posta ana makine adı, yoksa `webmail.` + panelin ana makine
  adının üst alanı; bu da yalnız o üst alan panelin sahipliğini kaydettiği bir
  alan adıysa (kurulumun ana alan adı ya da panelin ana makine adının içinde
  bulunduğu bir altyapı bölgesi). İki parçalı bir ana makine adı ya da `com.tr`,
  `co.uk` gibi bir üst alan asla kullanılmaz: panel bir genel sonek listesi
  taşımaz. Panelin kendi adlarından biri (sertifika adları, kurulumun panel alan
  adı ve sistemin ana makine adı) asla. **Denetle**'nin önerisi de aynı kuralla
  gelir. Ad yoksa hiçbir şey verilmez: kart nedenini söyler (**Bunun için siz
  işlem yapmalısınız**) ve formu bir ad ister; Şu anki sorunlar'da tek bir
  uyarı satırı olur.
- **İş kişinin kendi işidir**: **Denetle** ile aynı salt-okur denetim, panelin
  bölgeye hizmet verdiği yerde bölgenin kendi kayıt düzenleyicisiyle eklenen
  kayıt ve onaylı **Kur** ile aynı kalıcı işlem (sertifika, web sunucusu
  dosyası, Roundcube satırları, kanıt). İkinci bir yol yoktur; sahibin elle
  değiştirdiği web sunucusu dosyası önceki gibi korunur. Panel kendiliğinden
  yalnız kendi altyapısının ya da yöneticinin sahip olduğu bir alan adının
  bölgesine kayıt yazar; ilk kurulum sunucuyu değiştirirken asla yazmaz ve
  eklediği her kayıt için bir denetim kaydı tutar. Bir müşterinin ya da bayinin
  bölgesi sahibe bırakılır (**Bunun için siz işlem yapmalısınız**, kayıtlar ve
  **Kopyala** ile).
- **Bir şey başlatmadan önce** çalışan adresi, sahibin seçimini ve en yeni
  işlemi, kişinin isteğinin aldığı aynı kilit altında yeniden okur; bunlardan
  biri değiştiyse ya da okunamıyorsa kilidi bırakır, hiçbir şey başlatmaz ve
  kaydetmez. Başarısız bir okuma asla "adres yok" ya da "kaldırılmadı" sayılmaz.
- **Bekleme hata değildir.** Kart önce nedeni, kimin işlem yapacağını ve
  sonraki adımı söyler: DNS yayılırken, bu sunucudaki bir bölge meşgulken,
  başka bir değişiklik sürerken, önceki deneme yarıda kesildiğinde ya da sonuç
  henüz bilinmezken kimse (panel kendisi yeniden bakar ve ne zaman bakacağını
  söyler); genel DNS'e sorulamadığı ilk gün kimse, sonra sunucu sahibi
  (sunucunun internet bağlantısını ve çözümleyicilerini denetler), Şu anki
  sorunlar satırıyla; bu sunucunun kendi genel IPv4 adresi okunamadığında, DNS
  sağlayıcısına ya da bir müşterinin bölgesine kayıt eklenmesi gerektiğinde
  (kayıtlar **Kopyala** ile), ad başka yeri gösterdiğinde, 80 ya da 443
  kapalıyken, panelin eklediği kayıt iki saat sonra da genel değilken, bölgede
  ad için başka bir kayıt varken, art arda ikinci sertifika reddinden sonra ya
  da panelin kendi kaydı okunamadığında sunucu sahibi. Yalnız sahibin payı Şu
  anki sorunlar satırıdır; uyarısı "kendiliğinden biter" sözünü yalnız panelin
  yeniden denediği durumda söyler. Durumu okunamayan güvenlik duvarı kartta
  söylenir. Roundcube'un Bileşenler satırı adresin neyi beklediğini ya da web
  postasının adresi olmadığını karta giden yolla söyler ve adres yoldayken
  kendiliğinden yeniden okur; kurulumun hazır ekranı da öyle.
- **Tek ses.** Otomatik durum çalışırken, beklerken ya da dururken kart,
  panelin kendi işleminin elle sonuç satırını ayrıca çizmez (işlem `automatic`
  olduğunu söyler).
- **Sınırlar.** Sertifika yetkilisine yalnız panelin kendi bakışı adın bu
  sunucuya ulaştığını gördükten sonra sorulur; UTC gününde en çok üç istek
  (yalnız yetkiliye ulaşan denemeler sayılır ve sayı ad değişince de korunur),
  bir retten sonra bir sonraki 30 dakika, sonra iki saat, sonra ertesi gün;
  günde en çok üç bilinmeyen sonuç. Bakışlar bir dakikadan otuza yavaşlar, bir
  günden sonra saatte birdir. Bölge düzenleyicisinin geçici reddi (meşgul,
  kilitli, çok fazla istek, sunucu hatası) en çok altı kez yeniden denenir ve
  yarım eklenmiş bir küme yinelenmeden tamamlanır. Kendiliğinden geçmeyen bir
  ret (korunan web sunucusu dosyası, kullanımda olan ad, Nginx olmayan web
  sunucusu) sahip işlem yapana ya da web postası yeniden kurulana kadar
  otomatik yolu durdurur. İç kodlar gösterilmez: kart onları sözcüklerle söyler.
- **Okumak hiçbir şey başlatmaz.** Kart, satır, hazır ekranı ve Şu anki sorunlar
  yalnız okur; işi paneldeki tek çalışan başlatır (D-024). Posta ana makine
  adının kaydedilmesi çalışanı uyandırır.
- **Sahibin seçimi kazanır.** Kaldırdığı adres kaydedilir ve panel onu yeniden
  başlatmalar ve güncellemeler boyunca asla yeniden vermez; kart bunu söyler ve
  **Web postasına adres ver** düğmesini sunar. Kendi koyduğu adres asla
  değiştirilmez. Panelin onu beklediği yerde kart, panelin kendi onay
  penceresinin ardında **Web postasını adressiz bırak** düğmesini de sunar; bu
  bir kaldırma gibi kaydedilir ve denetlenir, sunucuda hiçbir şey değişmez.
  Panelin bir bölgeye eklediği kayıtlar kaldırma ya da adressiz bırakmadan
  sonra orada kalır (D-022: sahibin bölgesi onundur); panel eklediği kayıtların
  genel olmasını beklerken adressiz bırakma penceresi bölgeyi adıyla söyler.
- **Kurtarma.** Çalışanın durumu `panel_settings` içinde bir kayıttır
  (`webmail_address_auto`, sürüm 1), yanında sahibin seçimi
  (`webmail_address_owner_choice`, sürüm 1); şema değişmez. Tam olarak bilinen
  bir sürüm olmayan seçim kaydı kaldırılmış sayılır ve kart okunamadığını
  söyler; okunamayan çalışan kaydı otomatik yolu **Bunun için siz işlem
  yapmalısınız** ile durdurur. Çalışan bir etkinleştirmeyi başlatmadan önce
  istek kimliğini kaydeder; yeniden başlatmadan sonra kayıttan sürer; yeniden
  başlatmanın kestiği bir etkinleştirme önce var olan kurtarmayla salt-okur
  sonuçlandırılır, sonra sonu okunur (kendi nedeniyle: **yarıda kesildi**).
  Kaybolmuş bir işlem satırı, sınırlı bir beklemeyle bilinmeyen sonuçtur.
  Panelin kendi etkinleştirmesi sahibin kaldırmasını asla bitirmez.
- **Lisans ve web sunucusu.** Lisansın panelin işlemlerini kapattığı yerde hiçbir
  şey verilmez (kişinin isteğiyle aynı kapı). Web sunucusu Nginx olmayan bir
  sunucuda sunucu nedenini söyleyerek reddeder ve hiçbir şey verilmez.
