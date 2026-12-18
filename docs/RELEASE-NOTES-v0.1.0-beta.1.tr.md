# v0.1.0-beta.1

[English](RELEASE-NOTES-v0.1.0-beta.1.md)

> **Yayımlandı**, 18 Aralık 2026 (UTC): sürüm commit'i `82ea7e35c`, GitHub ön sürümü 04:21:58Z, indirme portalı yaklaşık 04:28Z (dış denetim 27/27).

**İlk beta: bir site artık başka bir siteyi görmez, yeni bir sunucu kendini kurar ve postasını imzalar, Ubuntu 26.04 desteklenir.**
Bir sitenin kendi kodu (PHP'si, programları ve zamanlanmış işleri) ve
CelikPanel'in bir sitenin hesabıyla çalıştırdığı her şey artık başka
müşterilerin hesaplarını, süreçlerini, posta kutusu listelerini ve
klasörlerini görmez. Yeni kurulmuş bir sunucunun ilk kurulumu tek başına
bir sunucu için çalışır, postasını imzalar ve site sertifikalarını sunucunun
posta adı olmadan ister. Node.js indirmeleri yalnız yayıncının imzası
doğrulandığında kurulur. Panelin veritabanı düzeni değişmez (şema 82'de
kalır). **Kurulu panelleri yalnız sahibi, panelin kendi güncelleme
ekranından günceller.**

## alpha.170 gibi kurulur

- **Bu sürüm yeni kurulmuş bir sunucuya** kurulum komutuyla ya da alpha.170
  çalıştıran bir sunucunun güncelleme ekranından sahibi tarafından kurulur.
- **alpha.169'dan önceki bir sürümle kurulmuş bir sunucu,** üzerinde web
  siteleri oluşturulmuşsa bu sürüme de güncellenmez; güncelleme, alpha.169 ve
  alpha.170'te olduğu gibi hiçbir şey başlamadan reddedilir.

## Bu sürüm ne getiriyor

### Ubuntu 26.04 LTS

- **Ubuntu 26.04 LTS desteklenen bir sistemdir.** Kurulum komutu onu kabul
  eder, sistemler sayfası onu listeler. PHP 8.5 ve PostgreSQL 18 dağıtımın
  kendi paketlerinden gelir.
- **Başka PHP ve PostgreSQL sürümleri ile Netdata izleme aracı orada da,
  öteki apt sistemlerinde olduğu gibi sunulur:** üreticilerinin
  depolarından, bilerek yapılan bir seçim olarak.
- **Tek bir Ubuntu 26.04 sunucusunun ilk kurulumunda PowerDNS, BIND'ın
  yanında, o sunucunun kendi DNS sunucusu olarak seçilebilir.** Kurulum
  Ubuntu'nun kendi PowerDNS 5.0 paketini kurar ve onu yalnız sunucunun
  kuracağı yapı Ubuntu'nun kendi arşivinin o dizideki yapısıysa sunar;
  başka bir kaynaktan gelen yapıda ekran ne bulduğunu söyler ve BIND
  sunulmaya devam eder. Bir çiftin ana DNS sunucusu olarak PowerDNS
  Ubuntu'da sunulmaz; kurulum bunu söyler.
- **PowerDNS orada ayrıca Ubuntu 24.04'ün sunduğu yerlerde sunulur:** henüz
  DNS sunucusu olmayan bir sunucu için Sunucu → DNS ve eş sunucular
  sayfasında, ilk kurulumda yedek DNS sunucusu olarak ve başka bir sunucuya
  kodla katılan bir sunucuda. Ubuntu 24.04'te ilk kurulumda sunucunun kendi
  DNS sunucusu BIND olarak kalır.
- **Üreticinin deposundan gelen ve daha yeni bir sistem kitaplığı
  isteyen bir PHP sürümü** (`libpcre2-8-0`) bunu, hiçbir şey kurulmadan önce
  kurulum onayında söyler: tek bir cümle, başka programların da kullandığı
  bu kitaplığın artık o depodan güncelleneceğini söyler.

### Tek bir sunucunun ilk kurulumu

- **Tek başına kurulan bir sunucu artık eşli bir sunucunun alanlarını
  göstermez.** DNS adımı, kurulum bırakılıp yeniden açıldıktan sonra da
  sürdürülebilir; her cümle bu sunucunun iki adından söz eder, hiçbir zaman
  yedek bir DNS sunucusundan söz etmez.
- **Bir sertifika alınamadığında kurulum gerçek nedeni söyler:** "adı bu
  sunucuya yönlendirin" yalnız sertifika makamının kendi cevabı adın hiç
  adresi ya da geçerli bir adresi olmadığını söylediğinde denir; başarısız
  bir CAA sorgusunun ve bir DNSSEC hatasının kendi cümleleri vardır.
- **Bir rolün yerini tutan kurulu bir program (postayı engelleyen Exim),
  roller ve bileşenler adımlarında** neyi engellediğiyle ve sunucunun
  sahibinin onu kaldırmak için çalıştıracağı komutla, o komutun başka neyi
  sildiğiyle birlikte adıyla anılır. Panel onu asla kaldırmaz; adım
  kaldırıldığını kendiliğinden görür.
- **Hazır sayfası web postası adresi adımını anar:** web postası kendi adresi
  olmadan kurulduysa, ayarlarına giden yolla birlikte.
- **Sunucunun denetimi bir sistem aracını ya da dosyasını reddettiği için
  plan yapılamadığında** kurulum bunu genel bir hata yerine nedeniyle söyler.
- **Yeni bir sunucu, kendi çizgisinin en yeni imzalı web postasını**
  (Roundcube) kurar ve Roundcube'un imza anahtarıyla doğrular; bu alınamaz ya
  da doğrulanamazsa sabitlenmiş sürüm, sağlama toplamı denetlendikten sonra
  kurulur.
- **İlk kurulumda ya da PHP'si olmayan bir sunucuda Bileşenler'den sürüm
  seçilmeden kurulan PHP, seçilen bir sürümün aldığı eklentileri getirir**
  (MySQL ve PostgreSQL sürücüleri de aralarında); böylece MySQL kullanan bir
  uygulama Bileşenler'de başka bir adım olmadan kurulur.
- **Küçük bir sunucuda Başlat'a ilk basış artık kaybolmaz.** Sunucu,
  kurulum başlamadan önce planı bir kez daha denetler; küçük bir makinede
  bu yirmi saniyeye yakın sürdü, sayfa yirminci saniyede beklemeyi bıraktı,
  hiçbir şey başlamadı ve sayfa bir şey yapmanız gerekmediğini söyledi.
  Sunucuya ulaşan bir başlatma artık sayfa ne yaparsa yapsın sonuna kadar
  çalışır ve tek bir başlatma olarak kalır. Sayfa daha uzun bekler,
  sunucunun başlatmayı aldığını ve hazırladığını söyler; sunucuda o
  başlatma için bir kurulum yoksa bunu söyler ve sürdüren düğmeyi adıyla
  anar.

### Yeni bir sunucuda posta imzası

- **Yeni bir sunucu giden postasını imzalar.** OpenDKIM paketinin kendi,
  değiştirilmemiş yapılandırma dosyası artık sunucunun sahibinin değiştirdiği
  bir dosya sayılmaz: CelikPanel kendi metnini yerine koyar, özgün dosyayı
  yanında `/etc/opendkim.conf.package-original` olarak saklar. Sahibin
  değiştirdiği bir dosya yine korunur.
- **Korunan bir dosya bu sunucunun Postfix'i için postayı imzalayamıyorsa,**
  Şu anki sorunlar artık dosyanın elle değiştirildiğini değil, giden postanın
  DKIM imzası olmadan çıktığını söyler.

### CelikPanel'den önce kurulmuş bir FTP sunucusu

- **Dosyaları hâlâ paketin kendi dosyaları olan bir FTP sunucusu (vsftpd)**
  artık "elle yapılandırılmış" diye gösterilmez. Bir sitenin dosya erişiminin
  ya da bir FTP girişinin sonraki kaydında CelikPanel kendi TLS üzerinden FTP
  yapılandırmasını yerine koyar, özgün dosyaları yanlarında
  `.package-original` olarak saklar.
- **CelikPanel böyle bir FTP sunucusunu devraldığında** (bir sitenin dosya
  erişimi kaydedildiğinde ya da bir FTP girişi eklendiğinde,
  değiştirildiğinde veya silindiğinde) **FTP'nin portlarını sunucunun
  güvenlik duvarında açar;** Bileşenler'den yapılan bir kurulum da böyle
  yapar. Bu başarısız olursa dosya erişimi kartı ya da FTP girişi ekranı
  bunu, kimin işlem yapacağı ve sonraki adımla söyler. Sahibin kendi
  yapılandırmasıyla çalışan bir FTP sunucusu hiçbir port açmaz.

### Site sertifikaları ve sunucunun posta adı

- **Bir sitenin sertifikası sunucunun kendi posta adı, panelin adı ve web
  postasının adı olmadan istenir;** bunların kendi sertifikaları vardır. Bu
  adı içeren bir istek eskiden başarısız oluyordu.
- **SSL sayfası sunucunun kendi posta adının sunucunun posta sertifikasıyla
  kapsandığını** o sertifikanın durumuyla birlikte söyler ve artık onu sitenin
  sertifikasına eklemeyi önermez.

### Güvenlik sayfasında SSH ayarı

- **Güvenlik sayfası parolaların SSH ile oturum açıp açamayacağını yeniden
  okuyabilir.** CelikPanel dosya erişimi için yazdığı SSH dosyasının sahibini
  root yapar; kendisinin daha önce yazdığı dosya Agent başlarken, içeriğine
  dokunulmadan ve SSH yeniden başlatılmadan root'a verilir.

### Node.js indirmeleri yayıncının imzasıyla denetlenir

- **Bir Node.js sürümü yalnız Node.js'in sağlama listesindeki imza,** panelin
  taşıdığı Node.js yayıncı anahtarlarından biriyle doğrulandığında ve arşiv bu
  listeyle eşleştiğinde kurulur. Aksi hâlde hiçbir şey kurulmaz ve başka bir
  şey denenmez.
- **En yeni üç uzun destekli çizgi sunulur** (bugün 26, 24 ve 22). 20
  çizgisi artık sunulmaz: en yeni sürümü, Node.js'in geri çektiği bir
  anahtarla imzalanmıştı.

### Bir sitenin başka bir siteden gördükleri

- **Bir sitenin kendi PHP'si, programları ve zamanlanmış işleri artık başka
  müşterilerin süreçlerini, hesaplarını ya da posta kutusu listelerini
  görmez;** sunucunun bağlama tablosunda başka sitelerin klasörlerini ya da
  adlarını da görmez.
- **Panelin kendisinin bir sitenin hesabıyla çalıştırdığı işler** (bir
  MariaDB içe aktarma, geri yükleme ya da taşıma, bir uygulama kurulumu,
  PHP'nin kendi denetimleri) artık o sitenin zamanlanmış işinden fazlasını
  görmez, o sitenin kendi bellek, süreç ve ağ sınırları içinde çalışır ve
  arkasında çalışan hiçbir şey bırakmaz. Bir veritabanı içe aktarma, geri
  yükleme ya da taşıma ile PHP'nin kendi denetimlerinin IP ağı yoktur
  (veritabanına yerel soketinden ulaşılır); PHP'si ya da programı kendi
  hizmetinde çalışan bir sitedeki bir uygulamanın kurulum adımı o hizmetin
  ağına ve kurallarına sahiptir, çünkü bir kurulum uygulamanın parçalarını
  indirmek zorunda kalabilir.
- **Bir site hesabının SSH ve SFTP giriş oturumları sitenin sınırları içinde
  çalışır** (bellek, süreç ve işlemci): sitenin programlarının yanında,
  onlara eklenmeyen ayrı bir pay olarak. Sunucunun sahibinin hesabın
  `user-<uid>.slice` birimine kendi yaptığı bir `systemctl set-property`
  ayarı CelikPanel'in sayılarının yerine geçer ve Agent'ın günlüğü, birimi
  geri okuduğunda bunu söyler.
- **İçe aktarılan bir veritabanı dosyası sunucuda hiçbir program
  başlatamaz.**
- **Bir sitenin programları, PHP'si ve zamanlanmış işleri ile panelin
  sitenin hesabıyla çalıştırdıkları, hangi yoldan isterlerse istesinler,
  yalnız internet ve yerel soket açabilir** ve io_uring kullanamaz: bunu
  isteyen bir programa izin verilmediği söylenir; Node.js onsuz çalışmayı
  sürdürür.
- **Bir sitenin zamanlanmış işi kapalı bir görünümde çalışır:** `/tmp` ve
  `/var/tmp` klasörleri kendisinindir ve bir çalışma bitince boşaltılır;
  sunucunun posta, web ve ad sunucusu ayarlarını ve günlüklerini görmez;
  systemd'nin uygulayabildiği yerde bir portu dinleyemez.
- **Postfix'in posta kutusu ve yönlendirme listelerini** yalnız root ve
  Postfix okuyabilir.
- **Çalışan bir site programı, bir hesap değişikliğinden sonra da kendi kısa
  hesap listesini okur.** Bir sitenin programı sunucunun hesap listelerinin
  kısa bir kopyasını okur: kendi hesabı ve sistemin hesapları; öteki
  müşterilerinkiler değil. Sunucuda herhangi bir hesabın eklenmesi ya da
  silinmesi (bir site, bir FTP ya da SFTP girişi, bir site için SSH'nin
  açılıp kapatılması) bu listeleri değiştiriyor, çalışan her site programı
  o andan bir sonraki başlatılışına dek tam listeleri okuyordu. CelikPanel
  artık çalışan her programın kısa kopyasını kendiliğinden yerine koyar:
  kendi hesap değişikliklerinin hemen ardından, listeleri başka biri
  değiştirdiğinde, Agent başlarken ve on dakikada bir. Bir kopya on
  dakikadan uzun süre yerine konamazsa Şu anki sorunlar programları adıyla
  yazar ve yöneticinin ne yapacağını söyler.

### Zamanlanmış işler

- **Bir işin komutundaki yüzde işareti sıradan bir karakterdir;** böylece
  `date +%F` yazıldığı gibi çalışır.
- **Site kendi iş birimlerine geçtikten sonra eklenen bir iş
  düzenlenebilir.**
- **İşlere ilişkin bir sınır sözle söylenir:** iki çalışma arasında kaç
  dakika olması gerektiği ya da bir sitenin kaç işi olabileceği.
- **Bir müşterinin ya da bayinin iş çıktısı artık işin betiğinin sunucudaki
  yolunu göstermez.**
- **Birimi başarısız olmuş bir iş kaldırıldığında geride başarısız bir birim
  kalmaz;** silinen bir sitenin işlerinden de kalmaz.

### Uygulama kataloğunun güncel sürümleri

- **Katalog güncel sürümleri kurar:** PrestaShop 9.2.1, Nextcloud 35.0.4,
  Drupal 11.5.0, Joomla 5.4.12 ve MediaWiki 1.43.14.

### Küçük ekran düzeltmeleri

- **SQLite sayfası Agent yeniden başlatıldıktan sonra artık reddetmez.**
- **Kendi adı anlaşılamayan bir sunucunun hazır sayfası** bir hata sayfası
  yerine düz bir ret ve sonraki adımı gösterir.
- **Bileşenler web postasının sürümünü gösterir;** iki PHP veritabanı
  aracının satırları yalnız birinin kurulu olduğu sunucuda görünür.
- **Dosya sisteminin disk sınırlarını uygulamadığını söyleyen satır,
  Şu anki sorunlar'da artık yalnız bir disk sınırı konmuşsa görünür.**
- **Site verilerini engelleyen bir tarayıcı** tema tercihi için artık
  beklenmedik bir hata göstermez.
- **Lisans dosyası olan bir sunucuda geride kalan saat, dosyanın
  imzalandığı tarihle karşılaştırılır;** ileti yöneticinin ne yapacağını
  söyler.
- **Son etkinlik, yöneticinin onayını bekleyen bir kurulumu bekliyor diye
  anar;** kurulamadı diye anmaz.
- **Yalnız DNS'i olan bir alan adı Şu anki sorunlar'da artık sınırlarına
  taşınamamış bir site diye anılmaz** ve taşınmaz. Orada erişim tablosunun
  dışında kalmış bir site diye de anılmaz: ayrı tutulacak bir hesabı ve
  programı yoktur.
- **Panel güncellemesinin hemen ardından Şu anki sorunlar, CelikPanel site
  programlarına yalnızca henüz bakmamışken onlarda bir korumanın eksik
  olduğunu söylemez.** Böyle bir satır artık CelikPanel'in onları henüz
  denetlemediğini söyler; bir sonraki denetimde, en geç yaklaşık bir saat
  içinde kendiliğinden kalkar.
- **Dosya erişimi hiç kaydedilmemiş bir sunucuda site silinebilir.** Bir
  site için SFTP ya da FTP kaydedilene kadar bir sitenin silinmesi
  temizlik adımında duruyordu; Yeniden dene de aynı yerde duruyordu. Bu
  durumda bekleyen bir silme, güncellemeden sonra Yeniden dene ile biter.

### PowerDNS'te imzalı bölgeler ve BIND'a geçiş

- **DNSSEC ile imzalanmış bir bölge değiştirilebilir ve silinebilir kalır.**
  Önceden imzalama bir hatayla cevap veriyor ve bölgeyi, silinmesi dahil,
  hiçbir değişikliği alamaz hâlde bırakıyordu. İmzalı bir bölge her
  değişiklikten sonra, değişiklik iletilmeden önce yeniden düzene sokulur
  (PowerDNS'in rectify işlemi).
- **PowerDNS'ten BIND'a geçiş artık PowerDNS'in veritabanının yanındaki yan
  dosyalar yüzünden reddedilmez:** CelikPanel'in PowerDNS ayarı bu
  veritabanını artık tek dosya olarak tutar. Böyle dosyalar gerçekten engel
  olduğunda (yarım kalmış bir yazmadan kalmışlarsa) ekran ne olduğunu,
  hiçbir şeyin değişmediğini ve sunucunun sahibinin ne yapacağını söyler.
- **PowerDNS altında silinen bir bölge artık BIND'a geçişi engellemez.**
  PowerDNS'in bitmiş bir silme için tuttuğu kayıt, geçişin geride
  bırakacağı bir şey sayılıyordu; bu yüzden tek bir bölge silindikten sonra
  geçiş kalıcı olarak reddediliyordu. PowerDNS gerçekten CelikPanel'in
  yayımlamadığı bir bölgeyi, kaydı ya da anahtarı sunuyorsa ret artık bunu
  ve sunucunun sahibinin ne yapacağını söyler.
- **Paket yöneticisi meşgulken biten bir DNS sunucusu değişikliği son
  adımını kendiliğinden tamamlar.** Bu adım güvenlik duvarında DNS'i açar
  ve bileşenleri denetler. Sunucu meşgul diye reddedildiğinde yeniden
  denenmiyordu: 53 numaralı port panel yeniden başlayana kadar dışarıya
  kapalı kalıyor, yeni bir değişiklik sunucu hatasıyla cevap veriyordu.
  CelikPanel artık sunucu boşalınca adımı yeniden çalıştırır; Yetkili DNS
  sunucusu kartı değişikliğin bittiğini ve son adımın neyi beklediğini
  söyler; bu sırada başlatılan yeni bir değişiklik bu gerekçeyle
  reddedilir.

### Bekleyen işlemler artık nedenini söyler ve kendiliğinden sürer

- **İşletim sistemi paket kurarken ya da güncellerken bekleyen bir alan adı
  ya da alt alan adı silme işlemi** bunu söyler, sunucu boşalınca
  kendiliğinden biter; bu arada Tekrar dene'ye basmak hiçbir şeyi yeniden
  göndermez. Cevabı kaybolan bir silme işlemi sonucunu kendiliğinden okur.
  Bir site silinirken Şu anki sorunlar onu sınırlarının dışında bir site
  diye anmaz.
- **Sitenin bellek sınırının durdurduğu bir MariaDB içe aktarması ya da geri
  yüklemesi bunu tek bir cümleyle söyler:** veritabanına ne olduğunu (hemen
  önce alınan güvenlik kopyasından geri getirildi), kimin işlem yapacağını
  (yönetici, sitenin sayfasında ya da paketinde; müşteri sağlayıcısına
  sorar) ve sonraki adımı.
- **Güncelleme ekranı beş dakikadan sonra paket sistemini neyin tuttuğunu
  söyler:** düzenli paket listesi yenilemesi (yalnız o yenilemeyi durduran
  komutla), otomatik bir yükseltme, PackageKit ya da bir paket komutu, ve ne
  kadar süredir.
- **Artık doğru olmayan bir disk bildirimi,** bir sınır kaldırıldıktan ya da
  yükseltildikten sonra bir sonraki okumada kaybolur; bildirim yerleşik bir
  aboneliği "Sınırsız" diye değil, sözle anar.

### Art arda güncellemeler

- **Geri dönülen bir güncellemenin veritabanı denetimi ve yeni sürümün
  başlangıç denetimi,** okudukları sırada değişen veritabanını yeniden okur;
  reddeden bir başlangıç denetimi hangi parçayı reddettiğini söyler.
- **Geri dönülen bir güncelleme artık güncelleme birimini başarısız
  bırakmaz.**
- **Ulaşılamayan bir sürüm sunucusu böyle anılır** (çözümlenmeyen bir ad,
  bağlantı yok, bir sertifika sorunu ya da bir sunucu hatası); imzalı
  güncellemenin güven sorunu diye anılmaz. TLS bağlantısını reddeden bir
  sürüm sunucusu ulaşılamaz diye değil, bir TLS hatası diye anılır.

### Günlük tek seferlik virüs tanımı güncelleyicisi

- **CelikPanel'in ClamAV'ının tanım güncelleyicisini çalıştırdığı yerde**
  dağıtımın tek seferlik güncelleyicisi kapatılır: hem günlük zamanlayıcısı
  hem her açılıştaki başlatılması. Böylece onun yanında artık başarısız
  olmaz ve açılışta güncelleyiciyi düşürmez. Açılışın başarısız bıraktığı
  güncelleyici bir kez yeniden başlatılır. Bu, ClamAV kurulurken ve Agent
  başlarken (açılıştan sonra, açılış bitince) olur ve Agent'ın günlüğü bunu
  söyler.

## alpha.170'ten güncellemede ne değişir

- **Sitelerin programları ve PHP'si bir kez yeniden başlatılır:**
  güncellemeden birkaç dakika sonra, yeni korumayı almak için; site
  başına kısa bir kesinti. `@reboot` işleri yeniden çalıştırılmaz. Sunucunun
  sahibinin elle değiştirdiği bir program olduğu gibi bırakılır ve Şu anki
  sorunlar'da anılır.
- **Zamanlanmış bir işin komutunda yüzde işareti artık sıradan bir
  karakterdir.** cron'daki gibi işin standart girdisini başlatmaz: buna
  dayanan bir iş bir kez düzenlenir.
- **Zamanlanmış işler bir sonraki çalışmalarından başlayarak kapalı
  görünümlerinde çalışır.** Çalışmalar arasında `/tmp` içinde dosya tutan bir
  iş onları sitenin klasöründe tutar; bir portu dinlemesi gereken bir program
  sitenin Programlar bölümüne aittir.
- **Bir MariaDB içe aktarması ya da geri yüklemesi artık sitenin kendi
  bellek sınırına sayılır:** istemcisi sitenin sınırları içinde çalışır
  (programı ya da işi olmayan statik bir site, Bilinen sınırlar'da anılan
  sabit sınırı korur). Çok büyük tek bir ifade içeren bir dosya, önceden
  çalıştığı yerde durabilir: sitenin sınırı yükseltilir ya da dosya bölünür.
  Bir PostgreSQL içe aktarması ya da geri yüklemesi Agent'ın kendi
  sürecinden gönderilir ve hiçbir site sınırına bağlı değildir.
- **Panelin bir sitenin hesabıyla bir veritabanı için çalıştırdıklarının
  (içe aktarma, geri yükleme ya da taşıma) ve PHP'nin kendi denetimlerinin
  hiçbir zaman IP ağı yoktur;** veritabanına yerel soketinden ulaşılır.
- **Var olan her site hesabının giriş oturumları güncellemeden sonra sitenin
  sınırlarını alır;** sahibin bir şey yapması gerekmez: CelikPanel her site
  hesabı için tek bir systemd dosyası yazar,
  `/etc/systemd/system/user-<uid>.slice.d/40-celikpanel-site-limits.conf`.
  Açık bir oturum çalışmayı sürdürür ve sayıları alır. Bir sitenin
  sınırlarını tutamayan bir sunucuda hiçbir şey yazılmaz.
- **Zamanlanmış bir iş artık 32 bitlik bir program çalıştıramaz.**
- **Bir sitenin programları, PHP'si ve zamanlanmış işleri io_uring
  kullanamaz.** Node.js bunu ister, izin verilmediğini öğrenir ve onsuz
  çalışmayı sürdürür; io_uring'i şart koşan bir program çalışmaz.
- **Node.js 20 çizgisi artık sunulmaz.** Kurulu bir Node.js 20 çalışmayı
  sürdürür ve panelden daha yeni bir yama almaz.
- **Node.js yalnız yayıncının imzası doğrulandığında kurulur.**
- **Yapılandırma dosyaları hâlâ paketin kendi dosyaları olan bir FTP
  sunucusu,** dosya erişiminin sonraki kaydında CelikPanel tarafından
  yapılandırılır ve bu kayıt FTP'nin portlarını sunucunun güvenlik duvarında
  da açar; özgün dosyalar yanlarında `.package-original` olarak saklanır.
- **Hâlâ paketin kendi dosyası olan bir OpenDKIM dosyası** Agent başlarken
  değiştirilir; özgünü `/etc/opendkim.conf.package-original` olarak saklanır
  ve yanında bırakılmış, CelikPanel'e ait bekleyen bir metin kaldırılır.
- **Tek seferlik virüs tanımı güncelleyicisi,** günlük zamanlayıcısı ve
  açılıştaki başlatılmasıyla, CelikPanel'in ClamAV'ının güncelleyicisini
  çalıştırdığı yerde kapatılır; başarısız olmuş güncelleyici yeniden
  başlatılır.
- **PowerDNS'i alpha.170'in kurduğu bir sunucu olduğu gibi çalışmayı
  sürdürür.** Bu sürümden itibaren CelikPanel'in kurduğu bir PowerDNS'in,
  CelikPanel'in ayar dosyasında bir satırı daha vardır,
  `gsqlite3-pragma-journal-mode=DELETE`. Güncelleme o dosyayı yeniden
  yazmaz: alpha.170'in dosyası kalır, panel bölgeleri, kayıtları ve
  DNSSEC'i onunla yönetmeyi sürdürür; Bileşenler → PowerDNS → Otomatik
  onarımı çalıştır, sunucu sahibi istediğinde yeni satırı yazar ve
  PowerDNS'i yeniden başlatır (BIND'a geçiş için Bilinen sınırlar'a
  bakın).
- **Üç klasör kendi başına bağlama noktasıdır:** `/run/celikpanel-sandbox`,
  `/run/celikpanel-ftp` ve dosya erişimi olan sunucularda
  `/var/www/celikpanel/access`. `/var/www` bağlantısını ayırmadan ya da
  `/var/www/celikpanel` klasörünü kaldırmadan önce,
  `docs/OWNER-INDEPENDENCE.md` dosyasının söylediği gibi
  `umount -R /var/www/celikpanel/access` çalıştırın.
- **Bir sunucu (alışılmadık bir kapsayıcı) bir komutun kendi bağlama
  tablosu olmasına izin vermiyorsa,** panel bir sitenin hesabıyla veritabanı
  içe aktarmalarını, yeni PHP sitelerini, PHP değişikliklerini ve uygulama
  kurulumlarını yapabilir olana kadar çalıştırmaz ve nedenini söyler.
  Çalışan siteler çalışmayı sürdürür.
- **Dosya erişimi için SSH dosyası ve Postfix'in posta kutusu listeleri**
  Agent başlarken yeni sahiplerine verilir; hiçbir şey yeniden başlatılmaz.

## Güncelleme ne YAPMAZ

- **Hiçbir sertifikayı yeniden düzenlemez.**
- **Hiçbir şey kaldırmaz:** ne bir PHP veritabanı aracını, ne bir siteyi, ne
  bir veritabanını, ne de sunucunun sahibinin bir dosyasını.
- **Hiçbir lisansı ve hiçbir yetkiyi değiştirmez.**

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme panelden bağımsız olarak eskisi gibi çalışır.**
- **Sunucunun sahibinin değiştirdiği bir yapılandırma dosyası korunur** ve
  panel bunu söyler.

## Bilinen sınırlar

- **Bir sitenin zamanlanmış işi, tahmin ettiği bir alan adının bu sunucuda
  bir sitesi olduğunu hâlâ doğrulayabilir;** siteleri listeleyemez ya da
  klasörlerini okuyamaz.
- **Sunucunun sahibinin elle değiştirdiği bir site programı ve veritabanı
  aracının kendi hizmeti,** çalıştıkları sürece bağlanan başka sitelerin
  klasörlerini bağlama tablolarında hâlâ görür.
- **PostgreSQL'de her veritabanı kullanıcısı, sunucudaki diğer veritabanı
  kullanıcılarının ve veritabanlarının adlarını okuyabilir;** verilerini
  okuyamaz.
- **Farklı sitelerin zamanlanmış işleri sunucunun `/dev/shm` klasörünü
  paylaşır.**
- **Bu sürümden önce sunucunun kendi posta adıyla alınmış bir site
  sertifikası, sitenin SSL sayfasında Sertifikayı yeniden al'a basılana kadar o adı
  taşır;** o zamana kadar yenilemesi o ad yüzünden başarısız olabilir ve SSL
  sayfası bunu söyler.
- **Zamanlanmış işi ya da programı olmayan statik bir site, MariaDB içe
  aktarmalarını sabit bir sınır içinde çalıştırır:** kendi sınırı değil,
  2304 MiB bellek ve 32 süreç; barındırması olmayan birkaç alan adı için aynı
  anda yapılan içe aktarmaların ortak bir sınırı yoktur.
- **Bir sitenin sınırlarını tutamayan bir sunucuda (alışılmadık bir
  kapsayıcı),** panelin bir sitenin hesabıyla çalıştırdığı işler o sınırlar
  ve ağ engeli olmadan çalışır; Şu anki sorunlar sunucunun site sınırlarını
  tutamadığını söyler.
- **Bir PostgreSQL içe aktarmasını ya da geri yüklemesini Agent'ın kendisi
  gönderir:** çok büyük tek bir ifade içeren bir dosya Agent'ın kendi
  belleğinde tutulur; yalnız sunucunun belleğiyle sınırlıdır.
- **Bir site kopyası, bir veritabanı kopyası, bir WordPress aracı ya da
  İçe aktar ile getirilen bir hesap sırasında sitenin bellek sınırı bir
  veritabanı yüklemesini durdurduğunda** cevap hâlâ düz bir cümle değil,
  kısa teknik bir satırdır.
- **Bir site hesabının SSH ve SFTP oturumları sitenin sınırlarını alır, ama
  sitenin programlarının ve işlerinin kapalı görünümünü ve sistem çağrısı
  kurallarını almaz.**
- **Bir site hesabının oturumları sınırının izin verdiği bütün süreçleri
  kullandığında** yeni bir SSH ya da SFTP girişi kabul edilir, sonra kesilir
  ve hiçbir ekran nedenini söylemez; sunucunun sahibi hesabın oturumlarını
  `loginctl terminate-user <hesap>` ile sonlandırır.
- **Sunucu bir MariaDB içe aktarmasının saniyeleri içinde panelin bir sitenin
  hesabıyla çalışan adımlarını reddetmeye başlarsa** veritabanı boş
  kalabilir; içe aktarmadan önce alınan güvenlik kopyası saklanır ve onu geri
  getirir.
- **Açılışta herhangi bir sitenin programından önce başlayan zamanlanmış bir
  iş,** o anda bağlanan bir dosya erişimi görünümünü bağlama tablosunda
  görebilir.
- **alpha.170'ten güncellenen bir sunucuda her sitenin dosya erişimini bir
  kez kaydedin:** o zamana kadar görünümü açılışta önceki biçimde bağlanır.
- **CelikPanel'in kum havuzu yardımcısı tam belirli bir anda durdurulursa**
  bazı site klasörleri sunucu yeniden başlayana kadar gizli kalabilir;
  Şu anki sorunlar onları anar.
- **Sunucunun sahibinin kendi `/etc/cron.allow` dosyasında hesabını andığı
  bir site sistemin cron'unda kalır;** işleri sitenin sınırları ve görünümü
  dışında çalışır.
- **Yöneticinin sistemin cron'una geri koyduğu, yüzde işareti içeren bir
  iş** (iş birimlerine geçişin geri alınması) orada yeniden cron'un
  biçiminde okunur.
- **Bir müşteri ek bir girişe sistemin bir grubuyla tam aynı adı verirse**
  (örneğin `ssl-cert`), siteler o grubun dosyalarını adıyla değil numarasıyla
  gösterir.
- **Sunucunun sahibi Postfix'in postasını OpenDKIM'e CelikPanel'inkinden
  başka bir yolla veriyorsa** (örneğin kendi soketiyle), Şu anki sorunlar
  posta imzalandığı hâlde imzasız çıktığını söyleyebilir.
- **Değiştirilmeden geri kopyalanan paketin kendi OpenDKIM ya da FTP
  dosyası** CelikPanel tarafından yeniden değiştirilir; paketin metnini
  korumak için onu en az bir yerinde değiştirin.
- **İlk kurulumda kaldırma komutu yalnız Exim için verilir.** Bir seçimi
  engelleyen başka bir kurulu program neyi engellediğiyle, komutsuz anılır.
- **Başka bir nedenle duran bir sertifika,** ilk kurulumda okunacak günlükle
  birlikte bilinmeyen diye söylenir.
- **İlk kurulum dışındaki posta kurulum penceresi,** sunucunun denetimi bir
  sistem aracını reddettiğinde hâlâ yalnız planın yapılamadığını söyler.
- **Bir disk bildiriminin e-postası** aboneliği hâlâ kayıtlı adıyla anar.
- **Bir sunucu hâlâ alpha.170 çalıştırırken** güncelleme ekranı ulaşılamayan
  bir sürüm sunucusunu bir güven sorunu diye söyler; bu sürüm o andan sonra
  gerçek nedeni söyler.
- **Kapalı panelin sayfası** geri alınmış bir saati, bir lisans dosyası için
  de, lisans denetiminin sözleriyle açıklar.
- **ClamAV kaldırıldıktan sonra,** sunucunun sahibinin paketini tuttuğu
  yerde CelikPanel'in kapattığı tek seferlik tanım güncelleyicisi kapalı
  kalır; Agent'ın günlüğü onu yeniden açan komutu söyler.
- **ClamAV'ın tanım güncelleyicisi başka bir nedenle yeniden başarısız
  olursa** Agent'ın günlüğü bunu bir kez söyler ve hiçbir ekran onu anmaz;
  güncelleyici Agent'ın bir sonraki başlangıcında yeniden başlatılır.
- **PowerDNS'i alpha.170'in kurduğu bir sunucuda, PowerDNS'in ayarları bu
  sürümünkiler olana dek PowerDNS'ten BIND'a geçiş reddedilir:** ekran bunu
  söyler ve Bileşenler → PowerDNS → Otomatik onarımı çalıştır işlemini
  gösterir; o işlem ayarları yazar ve PowerDNS'i yeniden başlatır. Ana ve
  yedek DNS çiftinin üyesi olan bir sunucuda bu onarım sunulmaz; ekran bu
  sürümde orada geçişin mümkün olmadığını söyler; başka her şey çalışmayı
  sürdürür.
- **Bir hesap değişikliği ile çalışan bir site programının kısa hesap
  listesinin yerine konması arasında** (birkaç siteyle onlarca milisaniye;
  küçük ve meşgul bir sunucuda birkaç yüz milisaniye; çok siteli bir
  sunucuda daha uzun), bir sitenin döngü içinde okuyan bir
  programı sunucudaki her hesabın adını ve ev klasörünü okuyabilir;
  dosyalarını asla. Böyle bir değişikliğe sitenin kendi panel kullanıcısı
  da yol açabilir; örneğin bir FTP girişi ekleyip silerek. Agent durmuşken,
  çalışan bir program bir hesap değişikliğinden sonra bir sonraki
  başlatılışına dek tam listeleri okur.
- **BIND'a geçiş PowerDNS'in veritabanının yanındaki yan dosyalar yüzünden
  reddedildiğinde** DNS sunucusu kartı nedeni İngilizce gösterir; reddin
  kendisi panelin dilinde gösterilir.
- **Sunucu → DNS ve eş sunucular sayfasında başka bir paket işinin
  engellediği bir DNS sunucusu değişikliği** (örneğin ilk kurulumdan hemen
  sonra), sunucunun meşgul olduğu değil, değişikliğin işlenmediği sözleriyle
  reddedilir; o iş bittikten sonra değişikliği yeniden başlatın.
- **DNS sunucusu BIND olan bir sunucu, Sunucu → DNS ve eş sunucular
  sayfasından PowerDNS'e geçirilemez;** bu her sistemde böyledir: ekran bunu
  söyler ve BIND hizmet vermeyi sürdürür. PowerDNS çalıştırması istenen bir
  sunucu onu ilk kurulumda seçer.
- **Herhangi bir bölge DNSSEC ile imzalıyken PowerDNS'ten BIND'a geçiş
  reddedilir;** panel bir bölgenin DNSSEC'ini kapatamaz. Ekran bir bölgenin
  DNSSEC kullandığını söyler, bölgenin adını vermez. PowerDNS cevap vermeyi
  sürdürür.
- **İşletim sistemi paket kurarken ya da güncellerken yapılan bir kayıt
  değişikliği,** kaydedildiğini ama yayımlanamadığını söyler ve yeniden
  denemeyi ister; CelikPanel onu sunucu boşalınca kendiliğinden yayımlar.
- **İlk kurulumda DNS adımının son bölümü paket yöneticisini beklerken**
  sayfa neyi beklediğini değil, adımın sonucunun doğrulandığını söyler;
  adım kendiliğinden biter.
- **Ubuntu 26.04'te üreticinin PHP deposu sonradan kapatılırsa
  `libpcre2-8-0` üreticinin sürümünde kalır** ve Ubuntu'nun kendi sürümü
  daha yeni olana kadar güncellenmez.
- **Kaldırıldığında hâlâ çalışan bir iş durdurulmaz;** sonra başarısız olursa
  sunucu, `systemctl reset-failed` çalıştırılana kadar birimini başarısız
  diye listeler.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.
- **Önceki sürümlerin notlarında anılan ve o zamandan beri düzeltilmeyen
  sınırlar,** o notların söylediği gibi kalır.

## Testlerle denetlendi

Her değişiklik Linux'ta kendi testlerini taşır: programların, PHP'nin,
işlerin ve adımların site görünümü; bağlama tablosu; adımların sınırları, ağı
ve geride kalanları; hiçbir program başlatmayan veritabanı istemcisi;
Node.js imzası ve anahtarları; OpenDKIM ve FTP paket dosyaları; sertifika
adları; tek bir sunucunun ilk kurulumu; bekleyen işlemler; güncelleme
denetimleri; tek seferlik virüs tanımı güncelleyicisi; oturumların
sınırları; içe aktarmanın bellek cümlesi; PowerDNS'in imzalı bölgeleri ve
iki biçimiyle ayar dosyası; PHP eklentileri, FTP portları ve kaldırılan
işlerin birimleri; bir hesap değişikliğinden sonra çalışan programların
hesap listeleri; ilk kurulumun her sistem için PowerDNS kuralı ve Ubuntu'nun
yapı kuralı; erişim tablosunun yapıldığı siteler; meşgul bir sunucudan sonra
DNS sunucusu değişikliğinin son adımı ve BIND'a geçişte silinmiş bir bölgenin
kaydı; dosya erişimi klasörü olmadan site silme; isteğinden uzun yaşayan
başlatma. Agent'ın ve Panel'in bütün test çalıştırmaları, sitenin testleri
ve web testleri sürümün ağacında çalıştı.

## Laboratuvarda denenenler

17 ve 18 Aralık 2026'da gerçek sistemlerde üç deneme: 2 GB bellekli sanal
makineler, Debian 13 ve Ubuntu 26.04.1; laboratuvarın kendi portalı, lisansı
ve sertifika yetkilisiyle. İlk ikisi bu sürümün daha erken yapılarıyla
yürütüldü ve bu notların düzeltildi dediği kusurları buldu; üçüncüsü o
düzeltmeleri bu sürümün koduyla denedi.

Üçüncü denemede yeni bir Ubuntu 26.04.1 sunucusu sahibin tek komutuyla
kuruldu (yaklaşık bir dakika) ve kendi DNS sunucusu PowerDNS 5.0.2 ve posta
ile tek sunucu olarak kuruldu: kurulum Başlat'a ilk basışta başladı ve yirmi
adımını elle hiçbir şey yapılmadan yedi dakikadan kısa sürede bitirdi; port
53 dışarıdan UDP ve TCP üzerinden yanıt verdi, posta imzalı çıktı ve hiçbir
birim başarısız değildi. Yanıtı kaybolan, yeniden basılan ve sayfası
yenilenen bir başlatma tek kurulum olarak kaldı; sunucuya hiç ulaşmayan bir
başlatma, devam ettiren düğme ekrandayken, İngilizce ve Türkçe olarak öyle
söylendi. Dosya erişiminin hiç kaydedilmediği o sunucuda barındırılan bir
alan adı on iki saniyede silindi. PowerDNS altında bir bölge silindi,
yeniden eklenip yeniden silindi; ardından BIND'a geçiş 33 saniyede
tamamlandı ve kalan her bölge yanıt verdi. Bir Debian 13 sunucusu alpha.170
ile kuruldu, BIND ve posta ile ayarlandı ve panelin kendi güncelleme ekranından bu
sürüme güncellendi: siteler yanıt verdi, posta imzalı çıktı, güncellemeden
sonraki dakikalarda Şu anki sorunlar yalnız doğru olanı gösterdi, yalnız
DNS'i tutulan bir alan adı orada hiç anılmadı ve ardından barındırılan bir
alan adı silindi. Debian 13'te, bir paket kurulumu sunucuyu tutarken Sunucu
→ DNS ve eş sunucular ekranından PowerDNS kuruldu: kart değişikliğin
tamamlandığını ve son adımının neyi beklediğini söyledi, ikinci bir
değişiklik bu gerekçeyle reddedildi ve port 53, sunucu boşaldıktan sonra bir
dakika içinde dışarıya kendiliğinden açıldı; panelin hizmeti bu sırada
yeniden başlatıldığında da.

İlk iki denemede: alpha.170'ten güncellenen ve yeniden başlatılan bir Debian
13 sunucusu; siteleri, imzalı postası, bir içe aktarma, FTP portları ve
virüs tanımlarıyla; iki sistemde de bir hesap değişikliğinden sonra çalışan
bir sitenin kendi hesap listeleri, tehlikeli adımlar ve sahibin
bağlamalarıyla; oturumların sınırları; üreticinin PHP deposunun penceresi;
iki sistemde de Sunucu → DNS ve eş sunucular ekranından kurulan PowerDNS,
her ad yanıt vermeyi sürdürürken imzalanan bölgeler ve değiştirilen
kayıtlar; alpha.170 altında PowerDNS sunan, güncellenen, Otomatik onarımı
çalıştır ile düzeltilen ve BIND'a geçirilen bir sunucu; BIND ve posta ile
kurulan yeni bir Ubuntu 26.04.1 sunucusu; ilk kurulumdan PowerDNS ile
ayrıca sertifikalı WordPress, imzalı bir bölge, bir yeniden başlatma ve iki
yapı arasında bir güncelleme; paket yöneticisi meşgulken başlatılan, bekleyip
sonra biten bir kurulum; Ubuntu'da PowerDNS'i ana sunucu olarak reddeden iki
sunuculu bir taslak; PowerDNS 4.9 ile kurulan yeni bir Debian 13 sunucusu.

Denenmeyenler: çift olarak iki sunucu; lisans hizmetinden alınan bir lisans
ve genel bir yetkiliden alınan bir sertifika (ikisinin de yerini
laboratuvarın kendisininki tuttu); bu sürümle Ubuntu 24.04, Ubuntu 22.04 ve
Debian 12; Arch Linux; CelikPanel'in site programlarını henüz denetlemediğini
söyleyen satır (üçüncü denemede bu durum oluşmadı); alpha.170 altında
bekleyen ve güncellemeden sonra Yeniden dene ile biten bir silme;
PowerDNS'in sunduğu ve CelikPanel'in yayımlamadığı bir bölge için verilen
ret; birkaç siteden fazlasını taşıyan bir sunucu.
