# v0.1.0-alpha.169

[English](RELEASE-NOTES-v0.1.0-alpha.169.md)

> **Yayımlandı**, 15 Aralık 2026 (UTC): sürüm commit'i `406e82f0d`, GitHub ön sürümü 09:48:48Z, indirme portalı yaklaşık 09:52Z (dış denetim 27/27).

**Yeni kurulmuş sunucular için bir sürüm: veritabanı aracı açılabilir ve
kullanılabilir, Uygulamalar kendi bölümüdür ve bir sitenin klasörü alan
adıyla adlandırılır.** Sunucunun yöneticisi her sürümün içinde gelen
veritabanı aracını açabilir; her veritabanında artık bir Aç düğmesi vardır.
MariaDB ya da PostgreSQL kuran yeni bir sunucunun ilk kurulumu aracı açar.
Bir sitenin sunucudaki klasörü `/var/www/celikpanel/sites/<alan-adı>` olur
ve dosya erişimi siteyi alan adıyla gösterir. Panelin veritabanı düzeni
değişmez (şema 82 kalır). **Kurulu panelleri yalnız sahibi, panelin kendi
güncelleme ekranından günceller.**

## Yeni kurulmuş bir sunucuya kurulur

- **Bu sürüm, kurulum komutuyla yeni kurulmuş bir sunucuya kurulur.**
- **Daha önceki bir sürümle kurulmuş bir sunucu bu sürüme güncellenmez;**
  üzerinde web siteleri oluşturulmuşsa, siteler sonradan silinmiş olsa bile.
  Güncelleme hiçbir şey başlamadan reddedilir; kurulu sürüm, hizmetleri ve
  web siteleri önceden olduğu gibi çalışmayı sürdürür. Böyle bir sunucu
  yeniden kurulur. Böyle bir sunucuda başlatılan kurulum komutu da hiçbir
  şeyi değiştirmez: CelikPanel'in zaten kurulu olduğunu söyler. Önceki
  sürümün kendi güncelleme ekranı güncellemenin durduğunu gösterir, ama
  nedenini söylemez; neden sunucunun günlüğündedir.
- Bu sürümdeki hiçbir şey daha önceki bir sürümün klasörünü, yolunu ya da
  ayarını dönüştürmez ya da taşımaz.

## Bu sürüm ne getirir

### Veritabanı aracı: önce açın, sonra Aç

- **Sunucunun yöneticisi aracı açar:** Bileşenler'de ("Veritabanı aracı"
  girdisi, sürümü ve Açık ya da Kapalı durumu ile) ya da bir aboneliğin
  Veritabanları bölümünden. İşi bir ilerleme penceresi izler. Kapatmadan önce
  sorulur ve açık bir araç penceresinin çalışmayı bıraktığı söylenir: son
  sayfasını gösterir, bir sonraki isteği yanıt almaz.
- **Her veritabanında bir Aç düğmesi vardır.** Aracı yeni bir tarayıcı
  sekmesinde, o veritabanının kullanıcısıyla oturum açılmış olarak açar. Bir
  veritabanı açılamadığında tek bir cümle nedenini ve kimin işlem yapacağını
  söyler; okuyan kişi düzeltebiliyorsa düzeltme hemen yanındadır.
- **Bir isteğe aracın yanıtı geri gelmediğinde**, istek araca ulaştıysa
  aracın penceresi isteğin yapılıp yapılmadığının bilinmediğini ve yeniden
  göndermeden önce veritabanında sonuca bakılmasını söyler. İstek araca kesin
  olarak ulaşmadıysa hiçbir şeyin yapılmadığını ve birazdan yeniden
  denenmesini söyler.
- **Parolasını panelin saklamadığı bir veritabanı kullanıcısı** için "Şu anki
  parolayı gir" vardır: panel, parolanın doğru olup olmadığını veritabanına
  sorar ve yalnız veritabanı kabul ederse saklar. Veritabanı sunucusunda
  hiçbir şey değişmez. Yanlış parola bunu söyler; çok fazla deneme bir süre
  reddedilir. "Yeni parola ver" hemen yanında durur.
- **1925 numaralı port** CelikPanel'in güvenlik duvarında yalnız bir kişi
  aracı açtığında ya da yöneticinin notundaki "1925 portuna izin ver"
  düğmesine bastığında açılır. Panel bu izni kendiliğinden yalnız aracın
  kapısı kapalıyken ve CelikPanel'in kendi kurallarından tek fark 1925 iken
  kaldırır; sunucu sahibinin CelikPanel'in güvenlik duvarında yaptığı başka
  değişikliklerin üzerine kendi kurallarını asla uygulamaz.
- **MariaDB ya da PostgreSQL kuran yeni bir sunucunun ilk kurulumu** aracı son
  adım olarak açar ve bunu hazır ekranında söyler. Açma başarısız olursa
  kurulum yine tamamlanır ve hazır ekranı aracın nasıl açılacağını söyler.
- **İki PHP veritabanı aracı artık kurulmaya sunulmaz.** Bileşenler'de "Yerini
  veritabanı aracı aldı" yazar. Birinin zaten kurulu olduğu yerde önceden
  olduğu gibi çalışır; sunucunun Veritabanları sayfası bunu not eder ve
  Bileşenler'deki girdisine, kaldırmanın bulunduğu yere bağlantı verir.
  Yöneticinin düğmeye basması olmadan hiçbir şey onu kaldırmaz.
- **Müşteriler, bayiler ve ekip üyeleri:** veritabanı aracının düğmelerinde
  ve notlarında bir müşteri ya da bayi hiçbir komut, dosya yolu, güvenlik
  duvarı notu ya da yöneticinin düğmelerini görmez. Bir ekip üyesi araçla
  ilgili hiçbir şey görmez.

### Uygulamalar kendi bölümüdür

- **Uygulamalar, web sitesi olan her alan adında Site'nin hemen ardından
  gelir.** PHP sitesinde uygulama kataloğunu ve WordPress araçlarını gösterir.
  Başka türde bir sitede uygulamaların PHP sitesine kurulduğunu söyler ve
  sitenin türüne giden bir düğme verir.
- **Zaten bir uygulama barındıran site** o uygulamayı işlemleriyle gösterir
  ve başka bir uygulama kurmak için ne yapılacağını söyler.
- **Statik dosyalar için oluşturulup sonra PHP'ye çevrilen bir site**,
  herkese açık klasöründe yalnız CelikPanel'in kendi karşılama sayfası
  bulunduğu sürece WordPress ya da bir katalog uygulaması alabilir.
- **Yükleyicinin retleri ekrana düz sözcüklerle gelir:** klasörde sitenin
  kendi dosyaları var, klasör okunamadı, indirme başarısız oldu, site bir PHP
  sitesi değil, MariaDB sunucusu yok.
- **Mağazadaki WordPress kartı** seçilen aboneliğin buna sahip olup
  olmadığını söyler.

### Sitenin sayfası

- **PHP ayarları:** PHP sürümü ve beş sınır görünür kalır; öteki ayarlar
  başta kapalı olan tek bir "Gelişmiş" satırının altındadır.
- **Yönlendirmeler ve korumalı klasörler:** önce liste gelir; formu tek bir
  düğme açar. Bir yönlendirmenin türü numarasıyla birlikte sözcüklerle
  söylenir.
- **Bir alan adını silmek:** alan adının DNS'ten kaldırıldığı doğrulandığında
  pencere geri kalanını sunucunun kendiliğinden bitireceğini söyler. O geri
  kalanı bitirme denemesi başarısız olduğunda bu, başarısızlık olarak, bir
  sonraki denemeyle ve başarısız olmayı sürdürürse kimin işlem yapacağıyla
  söylenir.

### Bir sitenin klasörü ve dosya erişimi

- **Bir sitenin klasörü `/var/www/celikpanel/sites/<alan-adı>` olur.** Hiçbir
  ekran bir site ya da abonelik numarasını klasör olarak göstermez. Sunucu
  yolunu yalnız sunucunun yöneticisi okur.
- **Dosya erişimi (SFTP, FTP ve komut satırı)** siteyi alan adıyla
  gösterir: her hesap kendine ait bir kökün içine kapatılır ve orada sitenin
  klasörü `/<alan-adı>` olur. Komut satırı olmayan bir hesabın SFTP'si
  `/<alan-adı>` klasörünü açar. FTP ile komut satırı olan bir hesabın SFTP'si
  `/` klasörünü açar; orada sitenin klasörü `/<alan-adı>` olur, hesabın komut
  satırı varsa komut satırının ihtiyaç duyduğu klasörlerin yanında. Bağlantı
  bilgileri hangisi olduğunu söyler.
- **Bir sitedeki her adım önce klasörün o sitenin kendi klasörü olduğunu
  doğrular.** CelikPanel siteyi oluştururken sitenin klasörüne kendi işaretini
  koyar. Klasörü eksik, işaretsiz ya da başka bir site için işaretli bulan
  adım hiçbir şey yapmaz ve bunu söyler; beklemiş bir adım (yedek, geri
  yükleme, kurulum) işlemden hemen önce siteyi yeniden okur. Silinip başka bir
  müşteri tarafından yeniden eklenen bir alan adı, önceki sitenin adımlarını
  asla almaz.
- **Bir siteyi silmek:** alan adının postası çıkarıldıktan sonra web
  sitesinin bölümü her şeyden önce sitenin girişini kapatır, hesabında hâlâ
  çalışanı sonlandırır ve klasörü ancak hesaptan sonra kaldırır. Site için
  hâlâ bir iş sürerken (geri yükleme, güncelleme, tarama) silme reddedilir ve
  hiçbir şey değişmez. Klasöründe CelikPanel'in işareti bulunmayan bir site silinmez;
  yönetici nedenini ve ne yapılacağını okur.
- **Site oluşturmak**, sitelerin klasörünü tutan dosya sistemi CelikPanel'in
  işaretini tutamadığında düz sözcüklerle reddedilir.
- **Bir hesabın kendi dosya erişimi kökünde tuttuğu** (komut satırının geçici
  klasörü) aboneliğinin disk kullanımına sayılır.

### Bir sitenin diğer girişleri

- **Bir sitenin diğer FTP ve SFTP girişlerinin klasörleri, sitenin
  programlarından, zamanlanmış görevlerinden, uygulamalarından ve PHP
  hizmetinden gizlenir.** Bir sitenin programı artık girişlerinden birine
  verilen klasöre ulaşamaz.
- **Sitenin klasörünün yerine yenisini koyan bir adımdan sonra** (geri
  yükleme, bir uygulamanın kurulması ya da kaldırılması, site kopyalama, içe
  aktarma) sitenin diğer girişlerinin her biri kendiliğinden yeni klasöre
  bağlanır: adımın hemen ardından ya da yarım dakika içinde. Açık oturumları
  biter ve o zamana kadar girişler listesindeki satırı yeniden bağlandığını
  söyler.

## Bir güncelleme neyi YAPMAZ

Bunlar bu sürümden sonraki bir sürüme yapılan güncelleme için geçerlidir:

- **Veritabanı aracını açmaz.** Araç yöneticinin bıraktığı gibi kalır.
- **1925 numaralı porta izin vermez.**
- **Hiçbir şeyi kaldırmaz:** ne bir PHP veritabanı aracını, ne bir siteyi, ne
  bir veritabanını, ne de sunucu sahibinin bir dosyasını.

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış görevler ve
  sertifika yenileme önceden olduğu gibi panelden bağımsız çalışır.**
- **Hiçbir yetki değişmez.** Bir müşterinin ve bir bayinin yetkileri aynıdır.

## Bilinen sınırlar

- **Açık bırakılmış bir araç sayfasına** araç kapatıldığında haber verilmez;
  bir sonraki isteği portu kapalı bulur.
- **Panel, sunucu sahibinin veritabanı aracı için kendi ayarlarını** aracın
  üç biriminde ve diliminde `/etc/systemd/system`, `/run/systemd/system` ve
  bunların `.control` klasörlerinde (`systemctl set-property` oraya yazar),
  bir veritabanı açılırken de o veritabanının örneği için systemd'nin
  okuduğu her dosyada okur. Başka bir yere konan bir ayar yalnız o zaman
  okunur.
- **Disk kullanımı, sitenin klasörleri aralıklarla okunarak ölçülür;** bir
  dosya sistemi kotası değildir.
- **Bir disk rakamı bir değişikliği bir sonraki ölçümde izler,** hemen değil:
  eklenen ya da kaldırılan dosyalar rakama ve yüklemelere tanınan paya bir
  sonraki okumadan sonra yansır.
- **Sayılamayacak kadar çok öğe içeren bir klasör** disk rakamında yer almaz.
  Aboneliğin disk sınırı varsa, o klasör boşaltılana kadar yüklemeler kısıtlı
  kalır.
- **Bir abonelik devrinin adım listesindeki nedenler** her arayüz dilinde İngilizce gösterilir.
- **Yarıda kesilen bir kurulum** ya da sürerken sitenin önceki klasörü
  değişen bir kurulum, hazırlık klasörünü site silinene kadar sitelerin
  klasöründe bırakır. Biten bir kurulum kendi klasörünü kaldırır.
- **Uygulamalar bölümünden kurulan WordPress'in bu sürümde Kaldır düğmesi
  yoktur.** Dosyaları dosya yöneticisinde, veritabanı Veritabanları
  sayfasında silinebilir; sitenin Uygulamalar bölümü bundan sonra da
  WordPress'i gösterir ve o siteye başka bir uygulama kurmaz. Alan adını
  silmek, siteyi ve onunla WordPress'i, silme penceresinde seçilirse
  veritabanlarını da kaldırır. Katalogdaki bir uygulamanın Uygulamalar
  bölümünde kendi Kaldır düğmesi vardır.
- **Girişlerin klasörü `/run/celikpanel-ftp` yokken başlamış bir zamanlanmış
  görev** (klasör, yeniden başlatmadan sonra bir sitenin programı ya da bir
  giriş başlayınca yeniden oluşturulur), o çalışma sürerken açılan bir
  girişi gizlemez; bir sonraki çalışması gizler.
- **Girişlerin klasörü `/run/celikpanel-ftp` bir dosya ya da bağlantıyla
  değiştirildiğinde**, yönetici onu kaldırana kadar hiçbir sitenin kum
  havuzundaki programı başlamaz. Sunucunun günlüğü ne yapılacağını söyler;
  panelin ekranları programı başlamıyor olarak gösterir, buna ait bir cümle
  olmadan.
- **Birkaç sayfa** (bazı posta ayarları, zamanlanmış görevler, uygulama
  kaldırma) sunucunun yardımcısı başarısız olduğunda hâlâ genel bir hatayla
  yanıt verir ve kimin işlem yapacağını söylemez.
- **Bir silmenin son adımları sunucuyu başka bir değişiklikle meşgul
  bulduğunda** (örneğin sistemin kendi otomatik güncellemesi), silme
  penceresi sonucun bilinmediğini söyleyebilir ve silme o zaman bekler. Web
  sitesi ve dosyaları zaten kaldırılmıştır; o değişiklik bittikten sonra alan
  adındaki “Bu silme işlemini tekrar dene” silmeyi bitirir.
- **Durmuş ve düzeltilmiş bir planla sürdürülen tek sunuculu bir ilk
  kurulum**, DNS adımında var olmayan bir eşleşen sunucuyu sorar. “Eşleşen
  sunucu için gösterilen adı kullan” devam etmesini sağlar ve kurulum
  ardından her zamanki gibi biter.
- **SFTP için yalnız SSH anahtarı kabul eden bir sunucuda** bir sitenin
  dosya erişimi sayfası, “Dosya erişimi (FTP ve SFTP)” satırının altında
  “SFTP aynı kullanıcı adı ve parolayı kullanır, komut satırı açmaz.”
  cümlesini, bağlantı bilgilerindeki “SFTP için bu sunucu yalnız SSH anahtarı
  kabul eder.” cümlesinin yanında gösterebilir. Geçerli olan ikincisidir.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.

## Laboratuvarda denenenler

Bu sürümün derlemesiyle gerçek sistemlerde, 14 ve 15 Aralık 2026'da iki
deneme yapıldı: yeni kurulmuş ve birbirine bağlanmış iki deneme sunucusu,
İngilizce Debian 13 ve Türkçe Ubuntu 24.04, ve tek sunucu olarak kurulan
yeni kurulmuş üçüncü bir Debian 13 sunucusu. Sunucular sahibin tek
komutuyla kuruldu; MariaDB ya da PostgreSQL kuran yeni bir sunucunun ilk
kurulumu veritabanı aracını açtı, bu kurulum bir kez durup düzeltilmiş bir
planla sürdürüldüğünde de. Araç Bileşenler'den ve Veritabanları'ndan açılıp
kapatıldı; yönetici, bir bayi ve müşteriler onu MariaDB ve PostgreSQL için
yeni sekmede açtı, her biri yalnız kendi veritabanlarını görüp açtı, bir ekip
üyesi ise araçla ilgili hiçbir şey görmedi; araca hiç ulaşmayan bir isteğin
yapılmadığı, yanıtı kaybolan bir isteğin ise sonucunun bilinmediği söylendi
ve istek yeniden gönderilmedi. Web siteleri
`/var/www/celikpanel/sites/<alan-adı>` klasöründe durur; hiçbir ekran ve
hiçbir SFTP, FTP ya da SSH oturumu bir numara göstermedi; her dosya erişimi hesabı kendi klasörünün içinde kaldı;
bir sitenin zamanlanmış görevleri sitenin diğer girişlerinin klasörlerine
ulaşamadı; bir silme, yavaş adımlarından önce yeni oturum açmayı kapattı;
bir sitenin diğer girişleri geri yüklenen, kurulan ya da kopyalanan
dosyaları saniyeler içinde gösterdi; bir yedek geri yüklendi; bir abonelik
müşteriler arasında taşındı; WordPress ve bir katalog uygulaması kuruldu ve
geride hazırlık klasörü bırakmadı. Bu sürümün iki derlemesi arasındaki bir
güncelleme iki sunucuda da her site baştan sona yanıt verirken tamamlandı ve
bozuk bir güncelleme kendiliğinden öncekine döndü. alpha.168'den bir
güncelleme reddedildi ve hiçbir şeyi değiştirmedi.

Denenmeyenler: uzak bir yedek hedefi; Firefox ve bir tarayıcının kayıtlı
parolası; aracın veritabanı sunucusunun kendi yönetici hesabıyla
kullanılması; Türkçede bayi ve ekip üyesi; Debian 13'te ikinci bir PHP
sürümü; dosya yöneticisinde ad değiştirme ve arşivler; dosyalar silindikten
sonra disk rakamının düşmesi; düzeltmelerinden sonra, seyrek karşılaşılan
iki ileti (geçici klasörü çok büyük olan bir hesabın dosya erişimini kapatmak
ve sunucunun yönetim hizmeti dururken bir aboneliğin devri); Arch Linux.
