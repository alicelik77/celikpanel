# v0.1.0-beta.3

[English](RELEASE-NOTES-v0.1.0-beta.3.md)

> **Yayımlandı**, 20 Aralık 2026 (UTC): sürüm commit'i `425b5fbec`, GitHub ön sürümü 00:44:36Z, indirme portalı yaklaşık 00:51Z (dış denetim 27/27).

**İlk kurulum hangi posta sunucusunun kullanılacağını soruyor; bir site, ikinci bir web ya da posta sunucusunun klasörlerini artık görmüyor.**
Exim kurulu bir sunucuda ilk kurulum artık sunucunun hangi posta
sunucusunu kullanacağını sorar. Bir alan adı yönlendirme olarak
eklenebilir, daha büyük bir ileti boyutu posta teslimini artık durdurmaz,
bir hesabın kullanıcı adı değiştirilebilir ve Bileşenler yalnız bu sunucuya
kurulabilenleri listeler. Panelin veritabanı düzeni değişir (şema 82'den
83'e). CelikDBManager v0.1.0-beta.4'ü taşır. **Kurulu panelleri yalnız
sahibi, panelin kendi güncelleme ekranından günceller.**

## beta.2 gibi kurulur

- **Bu sürüm yeni kurulmuş bir sunucuya** kurulum komutuyla ya da beta.2
  çalıştıran bir sunucunun güncelleme ekranından sahibi tarafından kurulur.
- **alpha.169'dan önceki bir sürümle kurulmuş bir sunucu,** üzerinde web
  siteleri oluşturulmuşsa bu sürüme de güncellenmez; güncelleme, beta.2'de
  olduğu gibi hiçbir şey başlamadan reddedilir.

## Bu sürüm ne getiriyor

### İlk kurulumda posta sunucusu

- **Exim kurulu bir sunucuda,** ister sistemle gelmiş olsun ister
  `apt-get install exim4` ile kurulmuş (Debian 13 ve Ubuntu 26.04), ilk
  kurulum E-posta'yı artık çıkış yolu göstermeden kapalı bırakmaz. Bu
  sunucunun hangi posta sunucusunu kullanacağını sorar ve Postfix'i önerir.
- **"Exim'i kaldır…" önce panelin kendi onay penceresini açar.** Pencere,
  kaldırmanın sileceği her paketi paket yöneticisinin kendi listelediği gibi
  sayar: Exim'in kendi paketleri (`exim4` de aralarında), bsd-mailx
  (terminale `mail` komutunu verir ve bir posta sunucusu ister) ve yalnız
  bunlar için kurulmuş, başka hiçbir şeyin kullanmadığı paketler.
  `/etc/exim4` altına eklediğiniz dosyaların önce
  `/var/backups/celikpanel/kept` altında yalnız root'un okuyabildiği bir
  klasöre kopyalandığını ve Debian-exim sistem hesabının kaldığını da
  söyler.
- **Onayınız olmadan hiçbir şey kaldırılmaz; bir kaldırma hiçbir şey
  kurmaz.** Paket yöneticisi pencerenin listelemediği bir paketi de
  götürecekse ya da liste pencere gösterdikten sonra değiştiyse, kaldırma
  hiçbir şey değiştirmeden durur ve ne yapılacağını söyler.
- **Kurulu başka bir program bir posta sunucusu istiyorsa** (örneğin
  logwatch), Exim'i kaldırmak paket yöneticisinin onun yerine başka bir
  posta sunucusu kurmasına yol açar. CelikPanel o zaman hiçbir şey
  değiştirmeden reddeder; o programı ve neyin kurulacağını adıyla söyler,
  programı kaldıran komutu verir. Programa ihtiyacınız yoksa onu bir
  terminalde kaldırıp "Exim'i kaldır…" düğmesine yeniden basın; ya da Exim
  kalsın.
- **Exim'in kuyruğunda bekleyen posta silinmez.** Hiçbir zaman teslim
  edilmez; dosyaları siz silene kadar `/var/spool/exim4` içinde kalır ve
  pencere kaç iletinin beklediğini söyler.
- **Adımlar çalışırken gösterilir** ve sonuç açıkça söylenir: kaldırıldı;
  kaldırıldı ama sonraki bir adım tamamlanmadı (neye bakılacağıyla);
  hiçbir şey değiştirilmeden reddedildi; ya da sonuç bilinmiyor, o zaman
  sayfa denetlemeyi sürdürür ve hiçbir şeyi ikinci kez göndermez.
- **Exim gidince E-posta seçilir** ve kurulum onu Postfix ile kurar.
- **"Exim kalsın" Exim'i olduğu gibi bırakır.** Onu siz yönetirsiniz;
  CelikPanel bu sunucuda e-posta kurmaz. Exim'i bir terminalde kendiniz
  kaldırmanın komutu sorunun altındadır; Exim kaldırıldığında sayfa bunu
  kendiliğinden fark eder.

### İlk kurulum bir adımı doğrulayamadığında

- **İlk kurulum, CelikPanel postanın şifreleme ayarlarının sonucunu
  doğrulayamadığı için durursa** (web postası adımında görüldü), ekran artık
  doğru olanı söyler: sunucuda bir şeyi kontrol etmeniz ya da onarmanız
  gerekmez; "Düzeltilmiş planı incele"yi seçip kurulumu yeniden başlatın;
  tamamlanan işler korunur ve adım bir kez daha uygulanır. Önceden ekran,
  yöneticiye sunucuda olmayan bir nedeni bulup düzeltmesini söylüyordu. İç
  satır Teknik ayrıntılar altında kalır. Bileşenler ve bir posta profilinin
  son denemesi de aynısını söyler.

### Alan adı eklemek

- **Alan adı ekle, Web sitesi ve Yalnız DNS'nin yanında Yönlendirme de
  sunar.** Hedef adresi `http://` ya da `https://` ile başlayarak yazın ve
  301'i (önceden seçilidir) ya da 302'yi seçin: alan adı ziyaretçilerini ilk
  andan itibaren oraya gönderir, yolun geri kalanı ve sorgu korunur. Adres
  `http://` ya da `https://` ile başlamadıkça formun düğmesi kapalı kalır;
  sunucu adresi Site bölümündeki gibi denetler. Bir web sitesi gibi
  yönlendirme de bir web sunucusu ister; sertifika sorusu yerinde kalır.

### Posta

- **Daha büyük bir ileti boyutu posta teslimini artık durdurmaz.** En büyük
  ileti, Postfix'in yazabileceği en büyük posta kutusu dosyasından büyük
  olabiliyorsa Postfix posta kutularına teslim etmez. Önceden Postfix
  sayfasında daha büyük bir boyut kaydetmek, gelen postayı kuyrukta
  bekletiyordu. Artık bir boyut kaydedilince o dosya sınırı aynı adımda
  yükseltilir; ekran ve değişiklik geçmişi hangi sınırın hangi değerden
  hangi değere yükseltildiğini söyler. 0 (sınırsız) olan ya da zaten
  yeterince büyük bir sınır olduğu gibi kalır; hiçbir sınır düşürülmez.
- **Teslim bu yüzden durmuşsa Postfix sayfası bunu en üstte,** kuyruğun
  üzerinde, "Posta teslimini düzelt" düğmesiyle söyler; Şu anki sorunlar da
  bunu kritik olarak listeler. Düzeltme yalnız o dosya sınırını yükseltir;
  Postfix bekleyen postayı ardından yaklaşık bir dakika içinde kendisi
  teslim eder. İleti boyutunun sınırı yoksa dosya sınırı da kaldırılır;
  ekran ve değişiklik geçmişi bunu "sınır yok" diye söyler.
- **`/etc/postfix/main.cf` içinde Postfix'in tam sayı olarak kabul etmediği
  bir dosya sınırı** Postfix sayfasında adıyla gösterilir; sunucunun sahibi
  onu sunucuda düzeltir, nasıl yapılacağını sayfa söyler.
- **Posta kutusu kotasıyla Dovecot'un payının toplamından büyük bir ileti,
  gönderen daha bağlıyken reddedilir;** gönderen sunucu iletinin boyutunu
  bildiriyorsa hiçbir şey saklanmaz. Bu pay Dovecot'un kendi
  `quota_storage_grace` ayarıdır, varsayılanı 10 MB'tır. Önceden Debian 13
  ve Ubuntu 26.04'te böyle bir ileti kabul ediliyor ve posta kutusunun
  sınırını aşarak saklanıyordu. Kotayı aşan daha küçük bir ileti yine kabul
  edilir ve posta kutusu kotasının üstüne çıkar; ondan sonra gelen posta
  reddedilir.
- **Sistemle gelen, CelikPanel'in ne kurduğu ne çalıştırdığı bir Exim, Şu
  anki sorunlar'da artık durmuş bir hizmet olarak listelenmez.**
- **Exim elle kurulan bir Postfix ile değiştirildikten ya da ayarları
  yerinde bırakılarak kaldırıldıktan sonra** geride kalanlar artık kurulu ve
  durmuş bir Exim gibi okunmaz; Postfix'in satırı da yerinin dolu olduğunu
  artık söylemez.

### Kullanıcı adları

- **Bir hesabın kullanıcı adı değiştirilebilir.** Hesabım'daki yeni
  "Kullanıcı adı" kartı, mevcut parolanızı girdiğinizde kendi adınızı
  değiştirir; bu tarayıcıda oturumunuz açık kalır, hesabınızın diğer bütün
  oturumları kapanır. Kullanıcılar sayfasında yönetici, yönetici olmayan her
  hesabın adını, bayi de kendi müşterilerinin adlarını parola sorulmadan
  değiştirir; o hesabın bütün oturumları, "Olarak giriş yap" oturumları da
  dahil, kapanır.
- **Yalnız ad değişir.** Abonelikler, siteler, haklar ve değişiklik geçmişi
  hesapta kalır; değişiklik geçmişine eski ve yeni adı taşıyan bir satır
  eklenir. Yeni ad, yeni bir hesabın ad kuralına uyar; başka bir hesabın
  kullandığı ad reddedilir.
- **Sunucuda yönetici oluşturan komut artık başka bir hesabı yöneticiye
  çevirmez.** Verilen ad bir müşteriye ya da bayiye aitse komut reddeder ve
  hiçbir şeyi değiştirmez; önceden o hesabı verilen parolayla yönetici
  yapıyordu.
- **Bir abonelik devri isteği, alıcının adını müşterinin yazdığı gibi
  korur.** İsteği onaylayan pencere o yazıyı gösterir; alıcı hesabı
  onaylayan seçer.

### Bileşenler

- **Bileşenler yalnız bu sunucuya kurulabilenleri ya da kurulu olanları
  listeler.** Burada hiçbir zaman kurulamayacak bir satır (Apache, Exim,
  phpMyAdmin, phpPgAdmin ya da bu sistem için paketi olmayan bir program)
  artık gri bir etiketle gösterilmez. İlk kurulumun bileşen listesi de aynı
  kurala uyar. Bir çakışmanın ya da eksik bir gereksinimin kapattığı satır
  kalır ve neyin engel olduğunu söyler.
- **CelikPanel'in yönetmediği kurulu bir program satırını korur** (sistemle
  gelen bir Exim, kendiniz kurduğunuz bir Apache). Satır, CelikPanel'in onu
  yönetmediğini, o kuruluyken hangi programların kurulamayacağını ve
  satırdaki Kaldır düğmesinin onu kaldırdığını söyler. Başlat, Durdur,
  Yeniden başlat, Yönet ve Kaldır sunar; kaldırmak yine sizin işinizdir.
  Kurulu bir phpMyAdmin ya da phpPgAdmin önceki gibi satırını ve kaldırma
  seçeneğini korur.
- **Beklemeye aldığınız bir paket kurulu sayılır** (Debian ve Ubuntu).
  Önceden Bileşenler beklemedeki, çalışan bir programın üzerinde Kur
  düğmesini sunuyordu ve bir kaldırma onun kurulu olmadığını söylüyordu.

### Veritabanı aracı

- **CelikDBManager v0.1.0-beta.4:** içinde hiçbir şey olmayan bir veritabanı
  ya da şema, gruplarını 0 ile gösterir; tabloların satırında tablo
  tasarımcısını açan bir "Yeni tablo" düğmesi vardır. Güncellemeden sonra
  Aç yeni sürümü açar.

### Bir sitenin görebildikleri

- **Bir sitenin kendi kodu, ikinci bir web sunucusunun ya da ikinci bir posta
  sunucusunun klasörlerini artık görmez.** PHP'si, programları ve
  zamanlanmış işleri `/etc/apache2`, `/etc/httpd`, `/etc/exim4`,
  `/etc/exim`, `/etc/mail`, `/var/spool/exim4`, `/var/spool/exim` ve
  `/var/lib/exim4` klasörlerini listeleyemez ve okuyamaz. Bir sitenin
  kullanabileceği hiçbir şey orada değildir: site postayı bir posta
  kutusunun girişiyle SMTP üzerinden gönderir.

### Küçük düzeltmeler

- **Tarayıcı girişten önce panelin daha azını yükler:** girişin arkasındaki
  sayfalar girişten sonra getirilir. Bu yükleme başarısız olursa sayfa
  bunu yerinde, "Tekrar dene" ile söyler.
- **Şu anki sorunlar, elle değiştirilmiş bir site hizmetini doğru anlatır:**
  CelikPanel'in hizmeti olduğu gibi, bu sürümün gizli klasör listesi
  olmadan bıraktığını söyler. Önceden hizmetin diğer müşterilerin
  süreçlerini ve hesaplarını gizlemediğini söylüyordu; bu doğru değildi.
- **Tek bileşeni kalan bir hazır paket "1 bileşeni kur" der.**

## Güncelleme kendiliğinden ne yapar

- **Panelin veritabanı düzeni değişir** (şema 82'den 83'e): panelin siteler
  için yazdığı dosyaların listesi, Apache için bir site dosyasını da
  tutabilecek biçimde yeniden kurulur. Her satır olduğu gibi korunur.
- **Panel başladıktan yaklaşık üç dakika sonra, sunucu sakinken, her sitenin
  hizmetleri gizli klasörlerin yeni listesine getirilir.** Çalışan her site
  hizmeti (bir program, bir Python uygulaması, bir hizmet uygulaması, bir
  Node.js sitesi, bir sitenin kendi PHP hizmeti) yeniden yazılır ve birbiri
  ardından bir kez yeniden başlatılır: ölçüldüğü üzere bir program için
  yaklaşık 1 saniye, bir sitenin PHP hizmeti için 1 ila 5 saniye. Durmuş bir
  hizmet durmuş kalır ve listeyi bir sonraki başlangıcında alır. Zamanlanmış
  işler onu bir sonraki çalışmalarından itibaren alır.
- **Elle değiştirdiğiniz bir site hizmeti olduğu gibi bırakılır** ve Şu anki
  sorunlar'da adıyla gösterilir. Yeniden başlatıldıktan sonra yeniden
  çalışmayan bir hizmet de, çalışana kadar orada yönetici için adıyla
  gösterilir.
- **Bu tur sürerken, sunucunun hizmetlerine dokunan ve sizin başlattığınız
  bir değişiklik** (örneğin Bileşenler'de bir kurulum) meşgul diye
  reddedilir; tur bitince onu yeniden başlatın.
- **Dovecot'un kota ayarı, CelikPanel'in kendi değiştirilmemiş dosyası olduğu
  yerde yeniden yazılır;** böylece posta kutusu kotasıyla Dovecot'un payının
  toplamından büyük bir ileti reddedilir. Dovecot yeniden başlatılmaz,
  ayarlarını yeniden yükler. Bu panel başladığında olur, dolayısıyla
  güncellemede de. Sizin değiştirdiğiniz dosya korunur ve panel onu adıyla
  anar.
- **Taşınan CelikDBManager'ın yerini v0.1.0-beta.4 alır.** Kapalı araç kapalı,
  çalışan araç çalışır kalır.

## Güncelleme ne YAPMAZ

- **Hiçbir şeyi çalıştırmaz ya da kapatmaz; Exim dahil hiçbir programı
  kaldırmaz.**
- **Hiçbir posta sunucusunu değiştirmez.** Exim sorusu yalnız ilk kurulumda
  sorulur.
- **Hiçbir Postfix sınırını değiştirmez.** Bir sınır yalnız bir ileti boyutu
  kaydedildiğinde ya da "Posta teslimini düzelt" düğmesine basıldığında
  yükseltilir.
- **Hiçbir kullanıcı adını, lisansı ve hakkı değiştirmez.**

## Kodda var, bu sürümde sunulmuyor

- **CelikPanel artık bir sitenin dosyalarını Apache için yazabilir (düz ve
  PHP siteler) ve Exim'i bir hizmet olarak kurabilir, çalıştırabilir ve
  kaldırabilir.** Bu sürümde ikisi de Bileşenler'de sunulmaz; bu yüzden
  panelden hiçbir şey onları kurmaz. Nginx ve Postfix kullanan bir sunucu,
  bu notların söyledikleri dışında önceki gibi davranır.

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme önceki gibi panel olmadan çalışır.**
- **Hiçbir hak değişmez.** Başka bir hesabın kullanıcı adını değiştirmek,
  onun parolasını sıfırlamanın kuralına uyar: yönetici, yönetici olmayan
  hesaplar için; bayi, kendi müşterileri için.
- **Veritabanı aracının nasıl çalıştığı:** portu (1925), sunucudaki
  birimleri, korumalı alanı, kimin ne kadar süreyle açabildiği beta.2'deki
  gibidir.
- **Sunucunun sahibinin değiştirdiği bir yapılandırma dosyası korunur** ve
  panel bunu söyler.

## beta.2'ye dönüş

- **Tamamlanmış bir güncelleme geri alınmaz.** Panel bir dönüş yolu sunmaz;
  sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi hiçbir şeyi
  durdurmadan reddeder. beta.2, panelin veritabanını bu sürümün düzeninde
  (şema 83) açmaz. Bir sunucu beta.2'ye ancak güncellemeden önce alınmış,
  bütün sunucunun anlık görüntüsü ya da yedeği geri yüklenerek döner.

## Bilinen sınırlar

- **beta.1'in bilinen sınırları sürer;**
  [onun notlarında](RELEASE-NOTES-v0.1.0-beta.1.tr.md#bilinen-sınırlar)
  listelenir.
- **İlk kurulum, CelikPanel bir adımın sonucunu doğrulayamadığı için o
  adımda durursa** sunucuda onarılacak bir şey yoktur: "Düzeltilmiş planı
  incele"yi seçip kurulumu yeniden başlatın; tamamlanan işler korunur. Bu
  bir kez, web postası adımında görüldü. Nedenin kendisi sonraki bir
  sürümde düzeltilir.
- **Postfix'in alıcı kısıtlarını sahibinin yazmadığı bir sunucuda,** ilk
  kurulumdan sonraki yeni bir sunucuda olduğu gibi, Postfix sayfası engel
  listesi (DNSBL) ayarını kilitli gösterir ve kısıtların elle yazıldığını
  söyler; beta.2 de aynısını yapar. İleti boyutu ve hız sınırı orada yine
  kaydedilebilir. Engel listesi, sayfanın söylediği gibi
  `/etc/postfix/main.cf` içindeki `smtpd_recipient_restrictions` değeri
  düzenlenerek eklenir.
- **Apache'yi ya da Exim'i sunucuya kendiniz kurarsanız,** zaten çalışan
  bir site hizmeti onların klasörlerini bir sonraki başlangıcına kadar
  görür.
- **Site hizmetleri güncellemeden sonra hepsi birden değil, birbiri ardından
  yeniden başlatılır;** bu yüzden çok sayıda sitesi olan bir sunucuda tur,
  bu yeniden başlatmaların toplamı kadar sürer. Panel onu beklemeyi
  bırakırsa (yaklaşık yirmi dakika sonra) tur sunucuda yine sonuna kadar
  sürer; doğrulayamadığı şeyi daha sonraki bir denetim kendiliğinden
  tamamlar.
- **Beklemeye aldığınız bir DNS sunucusu paketi** (bind9 ya da pdns-server),
  panelin DNS sunucusu adımlarının hiçbir şey değişmeden reddetmesine yol
  açar ve ret, nedenin paketin beklemede olması olduğunu söylemez.
- **Kurulumu tamamlanmamış bir paket kurulu değilmiş gibi okunur.**
- **Boyutunu gönderen sunucunun önceden bildirmediği bir ileti** bu yolla
  reddedilmez: posta kutusunun sınırını aşarak yine saklanabilir.
- **Yalnız bir Postfix hizmeti için konan bir dosya sınırı**
  (`/etc/postfix/master.cf` içinde) okunmaz; panel `/etc/postfix/main.cf`
  dosyasını okur.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.

## Testlerle denetlendi

Her değişiklik Linux'ta kendi testlerini taşır: ilk kurulumun posta sorusu
ve Exim'in kaldırılması, bir paket kuracak bir kaldırma da dahil bütün
sonuçlarıyla; sonucu doğrulanamayan bir adımın cümlesi; alan adı eklenirken
yönlendirme, sunucunun reddettiği her adresle; posta kutusu dosya sınırları
ve düzeltmeleri; Dovecot ayarlarının iki biçiminde kota yanıtı; bir hesabın
yeniden adlandırılması ve retleri; Bileşenler'in neyi listelediğinin kuralı;
beklemedeki bir paket; yayımlanmış sürümlerin dondurulmuş gizli klasör
listeleri ve beta.1 ile beta.2'nin yazdığı birimlerin yeni listeye
getirilmesi; her satırı koruyan düzen adımı. Bir sitenin görebildiklerine
dair değişikliği iki bağımsız inceleme onayladı.

## Gerçek sistemlerde denenenler

19 Aralık 2026'da, Debian 13 ve Ubuntu 26.04 kurulu yeni sanal makinelerde
(2 GB bellek), gerçek bir tarayıcıda ve sahibin yolundan: kurulum komutu,
ekrandaki ilk kurulum ve panelin kendi güncelleme ekranından güncelleme.
Gerçeklerinin yerine laboratuvarın kendi lisansı, sertifika yetkilisi ve
posta karşılayıcısı kullanıldı.

Ubuntu 26.04'te eksiksiz bir beta.2 sunucusu (PowerDNS ile kendi DNS'i,
posta, veritabanı aracıyla PostgreSQL, PHP, düz ve Node.js siteleri olan iki
müşteri, bir posta kutusu ve bir zamanlanmış iş) bu sürüme güncellendi.
Panel başladıktan yaklaşık üç dakika sonra sitelerin hizmetleri yeni gizli
klasörleri kendiliğinden aldı: yeniden başlatılan tek PHP sitesi bir
saniyeden kısa süre 502 yanıtı verdi, öteki siteler hep yanıt verdi.
Sahibin durdurduğu bir site programı durmuş kaldı; elle değiştirilmiş bir
site hizmeti olduğu gibi bırakıldı ve Şu anki sorunlar'da adıyla gösterildi.
Veritabanı aracı beta.2'de yapılmış bir veritabanını açtı; "Yeni tablo" boş
bir veritabanında tablo oluşturdu. Daha büyük bir ileti boyutu posta kutusu
dosya sınırını da yükseltti ve 57 MB'lık bir ileti teslim edildi. Bir
müşteri kullanıcı adını değiştirdi; sitesi, postası, veritabanı ve
zamanlanmış işi yerinde kaldı. Beklemeye alınmış bir paket kurulu göründü.

Debian 13'te Exim ile gelen ve kuyruğunda bir ileti bekleyen bir sunucu
beta.2 ile kuruldu, ilk kurulumu bitirilmeden bırakıldı. Kurulum sayfasının
altındaki "Erişim ve kurtarma" bölümünde "Güncellemeleri denetle" ile
güncellendi. Kurulum ardından hangi posta sunucusunun kullanılacağını
sordu. Vazgeç hiçbir şeyi değiştirmedi; onaydan sonra Exim, pencerenin
listelediği paketlerin tam aynısıyla kaldırıldı, ayarları saklanan
klasöre kopyalandı ve bekleyen iletinin dosyaları yerinde kaldı. Kurulum
sonra Postfix ile başlatıldı: ilk başlatma web postası adımında bir kez,
bu sürümün değiştirdiği cümleyle durdu; ikinci başlatma kurulumu bitirdi.
Bir müşterinin PHP sitesi, imzalı posta ve veritabanı aracı çalıştı;
sitenin kendi PHP'si gizli klasörleri listeleyemedi.

Bu denemeden sonra üç düzeltme eklendi: alan adı eklenirken yönlendirme ve
olağan kurulumda Exim'in kaldırılması, her biri ayrıca iki sistemde gerçek
bir tarayıcıda denendi; sonucu doğrulanamayan bir adımın cümlesi testlerle
denetlendi. Bitmiş sürüm ardından iki sistemde bir kez daha beta.2'nin
üzerine güncelleme olarak kuruldu ve orada bir yönlendirme alan adı
eklendi.

Denenmeyenler: yeniden başlatma turu sürerken başlatılan bir değişiklik
(tur yaklaşık dört saniye sürdü); çok sayıda sitesi olan bir sunucu;
Exim'in kaldırılmasının Debian'da reddi (Ubuntu'da görüldü); kurulumun yeni
cümlesi bir tarayıcıda; bir bayinin ya da müşterinin eklediği yönlendirme;
internetten gelen ve internete giden posta; lisans hizmetinden bir lisans
ve genel bir yetkiliden bir sertifika; deneysel olan ve denemeye girmeyen
Arch Linux.
