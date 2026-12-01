# v0.1.0-alpha.153

[English](RELEASE-NOTES-v0.1.0-alpha.153.md)

> **Yayımlandı**, 1 Aralık 2026 (UTC): sürüm commit'i `24ecc8b9b`, GitHub ön sürümü 07:14:53Z, indirme portalı yaklaşık 07:18Z (dış denetim 27/27).

**Bir güvenlik sürümü: veritabanı araçları, phpMyAdmin ve phpPgAdmin,
panelden kendi pencerelerinde, panelin ana makine adının 1924 numaralı
portunda açılır ve artık panelin kendi adresi altında sunulmaz.** Yanında
bir düzeltme gelir: panelin açılışı artık Postfix'in kendi hizmet
süreçlerini 465 ve 587 numaralı portlarda başka bir program sanmaz. Başka
bir şey eklenmedi. Panelin veritabanı düzeni değişmez. **Kurulu panelleri yalnız
sahibi, panelin kendi güncelleme ekranından günceller.**

## alpha.152'den güncelleme

1. Panelin kendi güncelleme ekranından, eskisi gibi güncelleyin.
2. **Panelin veritabanı düzeni değişmez** (şema 81 olarak kalır). Yeni panel
   açılmadan önce başarısız olan bir güncelleme kendiliğinden alpha.152'ye
   döner. Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.152'ye
   dönmek" bölümüne bakın.
3. **Araçların açılması için TCP 1924 numaralı portun sunucuya ulaşması
   gerekir;** aşağıdaki "Güncellemeden önce" bölümünü okuyun. Kimsenin
   girişi kapanmaz; bir müşterinin hiçbir şeyi yeniden başlatılmaz, yeniden
   yüklenmez ya da kesintiye uğramaz.

## Bu sürüm ne getirir

- **Veritabanı araçları bir alan adının Veritabanları bölümünden açılır.**
  **Veritabanı web araçları** kutusundaki **phpMyAdmin aç** (MariaDB) ve
  **phpPgAdmin aç** (PostgreSQL) aracı kendi penceresinde,
  `https://<panelin ana makine adı>:1924/` adresinde açar. Yöneticiler,
  bayiler ve müşteriler onları açar; ekip üyeleri ve API belirteçleri
  açamaz.
- **Önceki hiçbir sürümde araçlar panelden açıldığında çalışmıyordu.**
  alpha.1'den alpha.152'ye kadar panel onları kendi adresi altında ve kendi
  sayfa kurallarıyla sunuyordu; bu kurallar phpMyAdmin'in ihtiyaç duyduğu
  betikleri ve phpPgAdmin'in kurulu olduğu çerçeveleri engeller.
- **Araçlar artık panelin kendi adresi altında sunulmaz.** Bu sürümden önce
  bir aracın sayfalarındaki bir hata panelin adresi altında, giriş yapmış
  kişi olarak çalışabiliyordu; panelin ana makine adındaki bir web sitesi ya da
  hizmet de bir kişinin bir araçtaki girişini okuyabiliyor ya da kişinin
  tarayıcısına kendi girişini koyabiliyordu. Artık araçların kendi adresi
  var (panelin ana makine adı, 1924 numaralı port) ve giriş çerezleri
  panelde kalır; bkz. "Araçlar nasıl korunur".
- **Panelin açılışı artık sitelerin bu sunucunun kendi posta gönderimine
  giden yolunu yanlışlıkla kapatmaz.** alpha.150'den beri barındırılan
  sitelerin görevleri ve programları, 465 ve 587 numaralı portlar
  CelikPanel'in kendi Postfix hizmetleri olduğu sürece bu sunucunun o
  portlarından posta gönderebilir; panel buna her açılışında karar verir.
  Postfix'in orada bir bağlantıya hizmet verdiği âna denk gelen bir açılış
  (bir güncellemenin yaptığı açılış da) Postfix'in kendi hizmet sürecini
  başka bir program sanıyor ve iki portu sitelere kapatıyordu; sitelerin
  görevleri ve programları bir sonraki panel açılışına kadar bu sunucu
  üzerinden posta gönderemiyordu. Artık bir süreç, Postfix'in ana süreci
  ya da ana sürecin aynı sokette başlattığı bir hizmet süreci ise
  Postfix'in kendi süreci sayılır. Orada dinleyen başka her program iki
  portu, eskisi gibi, sitelere kapatır. Bu durumda kalmış bir sunucu,
  güncellenen panel açıldıktan yaklaşık üç dakika sonra kendiliğinden
  düzelir.

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

- **TCP 1924 numaralı port sunucuya ulaşmalıdır.** Araçlar panelin ana
  makine adının 1924 numaralı portunda, panelin kendi sertifikasıyla yanıt
  verir.
- **CelikPanel'in kendi güvenlik duvarı 1924 numaralı portu kendiliğinden,
  bir kez içeri alır.** Güncellenen panel açıldıktan en az üç dakika sonra,
  sunucu sakinken (az önce başlamış bir güncelleme ya da panelin süren
  başka bir değişikliği yokken), şu koşulların hepsi tutuyorsa panel TCP
  1924'ü CelikPanel'in güvenlik duvarından içeri alır: CelikPanel'in
  güvenlik duvarı açık; phpMyAdmin ya da phpPgAdmin kurulu; panel HTTPS ile
  sunuluyor; 1924 numaralı portu başka hiçbir şey tutmuyor (aşağıya bakın);
  1924 henüz içeri alınmamış; ve güvenlik duvarında bunun dışında tam olarak
  CelikPanel'in kendi kuralları var. Bu, bir kurulumun yaptığı güvenlik
  duvarı güncellemesinin aynısıdır ve yalnız o tek portu değiştirir. Her
  sunucuda bir kez olur: panel bunu kaydeder ve 1924 daha sonra, belki
  bilerek, kapatılırsa panel onu kendiliğinden yeniden açmaz. Sunucu
  yaklaşık bir saat meşgul kalırsa panel bir sonraki açılışında yeniden
  dener. Bir aracın sonradan kurulduğu sunucuda 1924'ü kurulum içeri alır.
- **Panelin portu kendiliğinden açmadığı durumlar.** CelikPanel'in güvenlik
  duvarı kapalıysa hiçbir şeye dokunulmaz; Veritabanları sayfası neyin
  içeri alınacağını söyler. Güvenlik duvarında CelikPanel'in kendi
  kurallarından başka değişiklikler varsa ya da 1924 bir kez açılıp o
  zamandan beri kapatılmışsa Şu anki sorunlar "CelikPanel’in güvenlik
  duvarı 1924 numaralı portu henüz içeri almıyor" satırını **Portu aç**
  düğmesiyle gösterir. Bu düğme güvenlik duvarını 1924 dahil CelikPanel'in
  kendi kurallarına getirir: CelikPanel'in güvenlik duvarında panelin
  dışında yapılmış başka değişiklikler onunla değişir; bunlar önemliyse
  portu kapalı bırakın. Panel açmayı kaydedemediyse satır bunu söyler ve
  panel portu kendiliğinden açmaz.
- **Sunucunun önündeki bir güvenlik duvarı** (sağlayıcıda ya da kendi
  ağınızda) CelikPanel'in değildir: TCP 1924'ü orada sunucunun sahibi
  içeri alır.
- **Veritabanları sayfası portu tarayıcıdan denetler.** Bir aracın kurulu
  olduğu yerde Veritabanı web araçları kutusu, 1924 numaralı portun bu
  tarayıcıdan yanıt verip vermediğini bir kez, kendiliğinden denetler ve
  sonucu Aç düğmesinin yanında söyler. Yanıt yoksa kutu birbirinden
  ayıramadığı iki nedeni sayar: sunucunun önündeki bir güvenlik duvarı ya
  da panelin 1924 numaralı porttaki sertifikasını henüz kabul etmemiş bir
  tarayıcı (bir kez açılıp kabul edilecek adresi verir). Yönetici orada
  CelikPanel'in kendi güvenlik duvarının 1924'ü içeri alıp almadığını da
  okur.
- **1924 numaralı port sunucuda zaten kullanılıyorsa sahibin hiçbir şeyi
  taşınmaz ya da durdurulmaz.** Araçlar kapalı kalır, CelikPanel'in güvenlik
  duvarı 1924'ü onlar için içeri almaz; Şu anki sorunlar ve Veritabanları
  sayfası portu kimin tuttuğunu ve ne yapılacağını söyler:
  - **1924'ü panelin kendisi dinliyorsa:** panel portunu değiştirin
    (Ayarlar, Panel, Panel portu); panel yeni portunda yeniden başladıktan
    sonra araçlar açılır;
  - **bir Node.js sitesinin portu 1924 ise** (bir site bu portu ancak
    alpha.142'den önce almışsa tutabilir): site portunu korur, programı
    çalışmayı sürdürür; web sunucusu yapılandırması, sertifika yenilemesi,
    askıya alınması, SSL, takma ad ve posta sertifikası değişiklikleri ve
    sınırları eskisi gibi çalışır. Araçları açmak için o sitenin Node.js
    ayarlarını yeniden kaydedin: site 3001 ile 3999 arasından boş bir port
    alır ve programı bundan sonra o portu dinlemelidir; sonra **Tekrar
    dene**'ye basın. O sitenin Node.js ayarlarını başka bir nedenle
    kaydetmek de ona yeni bir port verir;
  - **1924'ü başka bir program dinliyorsa:** sunucunun sahibi onu durdurur
    ya da taşır (hangisi olduğunu `sudo ss -ltnp 'sport = :1924'` gösterir),
    sonra **Tekrar dene**'ye basar; panel portu o zaman kendi süreci içinde
    alır ve sunucuda hiçbir şeyi değiştirmez.

  Bir site ya da başka bir program portu tutarken CelikPanel'in güvenlik
  duvarı 1924'ü hâlâ içeri alıyorsa satır bunu söyler ve **1924’ü kapat**
  düğmesini sunar; panel onu kendiliğinden kapatmaz.
- **HTTPS olmadan sunulan bir panel** araçları açmaz; kutu bunu ve sunucu
  sahibinin HTTPS'i nasıl açacağını söyler.

## Güncellemeden sonra ne beklenir

- **Güncelleme hiçbir girişi sonlandırmaz ve bir müşterinin hiçbir şeyini
  yeniden başlatmaz, yeniden yüklemez ya da kesintiye uğratmaz:** ne bir
  programı, ne bir zamanlanmış görevi, ne bir PHP havuzunu, ne web
  sunucusunu, ne bir veritabanı oturumunu. Sürerken panel kullanılamaz;
  barındırılan siteler, posta, DNS ve veritabanları çalışmaya devam eder.
  Güncelleme sayfası, eskisi gibi, sonuna kendiliğinden ulaşır. Yeni panel
  ilk açılışında 1924 numaralı portu kendi süreci içinde açar; en az üç
  dakika sonra, yukarıda anlatıldığı gibi, 1924'ü CelikPanel'in güvenlik
  duvarından bir kez içeri alabilir (CelikPanel'in kendi kurallarının tek
  bir güncellemesi; hiçbir şeyi yeniden başlatmaz) ve bunu tek bir ayara
  kaydeder.
- **Güncellemeden sonraki ilk dakikalarda araçlar sunucunun dışından
  açılmaz;** panel 1924 numaralı portu CelikPanel'in güvenlik duvarından
  içeri alana kadar (laboratuvarda güncellenen panel açıldıktan sekiz dakika
  sonra). O dakikalarda Aç boş bir pencere verir. Yöneticinin kutusu
  CelikPanel'in güvenlik duvarının portu henüz içeri almadığını söyler;
  müşterinin ya da bayinin kutusu ise 1924 numaralı portun yanıt vermediğini
  söyler ve neden olarak sunucunun önündeki bir güvenlik duvarını ya da
  sertifikayı gösterir; o dakikalarda neden bu değildir.
- **Güncellenen panel açıldıktan yaklaşık üç dakika sonra** panel,
  alpha.150'den beri her açılışta olduğu gibi, barındırılan sitelerin bu
  sunucunun kendi 465 ve 587 numaralı portlarına ulaşıp ulaşamayacağına
  yeniden karar verir. Önceki bir açılışın onları yanlışlıkla kapattığı
  yerde portlar yeniden açılır: yalnız CelikPanel'in sitelerin giden
  postası için kendi kuralı değişir; hiçbir şey yeniden başlatılmaz.
- **Güncellenen panel açıldıktan yaklaşık beş dakika sonra** panel,
  alpha.150'den beri her güncellemeden sonra olduğu gibi, hâlâ sınırlarının
  dışında olan sitelere bir kez daha bakar; sınırlarının içindeki bir siteye
  dokunulmaz (bkz. alpha.151 sürüm notları).
- **Araç, eskisi gibi, veritabanının kendi kullanıcısını ve parolasını
  ister.** phpMyAdmin yalnız o kullanıcının kullanabildiği veritabanlarını
  gösterir. phpPgAdmin sunucudaki her veritabanını adı, sahibi ve boyutuyla
  listeler; PostgreSQL bunları her veritabanı kullanıcısına böyle gösterir.
  alpha.141'den beri oluşturulan bir veritabanı yalnız kendi
  kullanıcılarından bağlantı kabul eder (bkz. alpha.141 sürüm notları).
- **Aynı panel girişinde Aç'a yeniden basmak** aracı hâlâ girişli bulur: o
  panel girişi sürdükçe araç yeniden sormaz. Başka bir tarayıcıda ya da
  panele yeni bir girişten sonra araç yeniden sorar.
- **Bir aracın penceresini ne kapatır.** Araç, açıldığı panel girişiyle
  birlikte kapanır: panelden çıkış; hesabın girişlerini sonlandıran bir
  parola değişikliği; "Farklı giriş yap" (yöneticinin açık araçları) ve
  "Hesabıma dön" ("Farklı giriş yap" içinde açılmış araçlar); panelin boşta
  kalma ayarı (sonraki maddeye bakın). Araç kaldırıldığında, panel yeniden
  başladığında (sonraki bir güncellemede de), tarayıcı sunucuya başka bir ağ
  adresinden ulaştığında ve açılışından 24 saat sonra da kapanır; hesap
  askıdayken ya da lisans etkin değilken istekleri reddedilir. Pencerenin
  bir sonraki tıklaması, aracın girişinin sona erdiğini ve nereden yeniden
  açılacağını söyleyen kısa bir sayfa gösterir; örneğin bir parola
  değişikliğinden sonra: "Panele girişiniz sona erdi; araç da kapandı.
  Panele giriş yapın, sonra aracı Veritabanları bölümünden yeniden açın."
  Sayfanın istediği yerde giriş yaptıktan sonra Aç'a bir kez basmak yeter.
- **Boşta kalma ayarı için neyin kullanım sayıldığı.** Bir araçta çalışmak
  panel girişinizin kullanımı sayılır: form ya da sorgu göndermek, aracın
  bir sayfasını kendiniz açmak ve phpMyAdmin'in gösterdiği her sayfa için
  kendisinin gönderdiği istekler. Kendiliğinden yenilenecek biçimde
  ayarlanmış bir phpMyAdmin sayfası (örneğin otomatik yenilemesi açık süreç
  listesi) bu istekleri göndermeyi sürdürür; bu yüzden o sayfa açık kaldıkça
  boşta kalma ayarı o panel girişini kapatmaz. Bilgisayarın başından
  ayrılırken aracın penceresini kapatın; bir aracın penceresi en geç
  açılışından 24 saat sonra kapanır.
- **1 MB'tan büyük dosyalar** Veritabanları sayfasında veritabanının
  panelin kendi **İçe aktar** düğmesiyle alınır; araçlar 1 MB'a kadar dosya
  alır ve kutu bunu söyler.
- **Yeni pencereyi engelleyen bir tarayıcı** düğmenin altında bir dakika
  geçerli bir bağlantı alır.
- **Araçların güncellemeden önceki bir adresi** (bir yer imi ya da hâlâ
  açık duran önceki bir sürümün sayfası) panelin Veritabanları sayfasını,
  Aç düğmeleriyle açar.

## Araçlar nasıl korunur

Araçlar yalnız giriş yapılmış bir panel sayfasından açılır: **Aç** panelden
tek kullanımlık bir geçiş ister; geçiş bir kez, bir dakika boyunca, yalnız
aynı panel girişiyle aynı tarayıcıda, o araç ve o ana makine adı için
çalışır. Bir aracın her isteği o panel girişine karşı yeniden denetlenir
(hesap, askı, lisans, rol, "Farklı giriş yap" ve yöneticilerin adres
listesi) ve aracın açıldığı ağ adresinden gelmelidir. Araçların kendi giriş
çerezleri tarayıcıya hiç ulaşmaz: panel onları o panel girişi ve o araç
için saklar; tarayıcının çerezleri de bir araca hiç ulaşmaz. Başka web
sitelerinden gönderilen istekler reddedilir, aracın penceresi panelin
penceresine ulaşamaz, panel girişi olmayan bir ziyaretçi yalnız araçların
nereden açıldığını söyleyen kısa bir sayfa görür.

## Bu sürüm neye karşı korumaz

- **Panelin kendi ana makine adındaki bir web sitesi ya da hizmet,**
  portu ne olursa olsun, panelin giriş çerezini ve araçların çerezini
  alır: tarayıcı çerezleri porta göre değil, ana makine adına göre
  gönderir. İki çerezle, kişinin açık bir aracına yalnız kişinin kendi ağ
  adresinden (aynı ortak bağlantı, aynı VPN çıkışı, aynı IPv6 ağı)
  ulaşabilir; başka bir yerden araçların çerezi reddedilir. Yalnız panelin
  çereziyle, alpha.152'de olduğu gibi, her yerden panelde kişi yerine
  işlem yapabilir ve böylece kişinin araç girişini de açabilir. Bu ana
  makine adı yalnız panel için kullanılmalıdır.
- **Bir aracın kendi sayfalarındaki bir hata,** iki araçtan birinde açık
  olan veritabanı girişlerinin yapabildiği her şeyi yapabilir (iki araç
  tek bir adresi paylaşır), kişinin panel girişini kapatabilir ve kendi
  penceresinde benzer görünümlü bir sayfa gösterebilir. Panelde işlem
  yapamaz.
- **Araçların sunucudaki yerel sunucusu,** alpha.152'de olduğu gibi,
  sunucunun her hesabına, barındırılan bir sitenin programı dahil, yanıt
  verir: böyle bir program araçların giriş sayfalarına ve paketlerin kendi
  dosyalarına ulaşır ve yalnız elinde zaten olan veritabanı bilgileriyle
  giriş yapar. Bir kişinin açık araç girişini kullanamaz.
- **Aynı sitenin başka bir adresindeki bir sayfa** (aynı alan adının
  altındaki başka bir ana makine adı, bu adın başka bir portu) kişiyi
  hâlâ açık bir aracın bir adresine, bir bağlantı ya da açtığı bir pencere
  olarak gönderebilir. Yanıtı okuyamaz; böyle bir isteğin neyi
  değiştirebileceği araçların kendi korumalarına bağlıdır.
- **Getirme üst verisi (fetch metadata) başlıkları göndermeyen bir
  tarayıcı** (eski ya da alışılmadık bir tarayıcı) araçları yine
  kullanabilir; onun için aynı sitenin başka bir adresinden gelen
  istekler kendi isteklerinden ayrılmaz ve panel girişinin kullanımı
  yalnız form ya da sorgu göndermek sayılır.

## alpha.152'ye dönmek

- **Başarısız olan bir güncelleme kendiliğinden alpha.152'ye döner** ve bu
  sürümden geride hiçbir şey bırakmaz: araçların portu yalnız yeni panel
  gerçekten açıldığında açılır ve güvenlik duvarı adımı da yalnız o zaman,
  en az üç dakika sonra çalışır.
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel geri dönüş yolu sunmaz;
  sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi reddeder.
- **alpha.152'yi elle geri getirmeyin.** Yine de geri getirilirse araçları
  yeniden panelin kendi adresi altında sunar (orada, önceden olduğu gibi,
  çalışmazlar) ve 1924'ü yeniden bir port olarak kabul eder. 1924, o
  sürümün bir sonraki güvenlik duvarı güncellemesi (bir kurulum, bir
  kaldırma, Güvenlik duvarı sayfasında bir değişiklik) onu çıkarana kadar
  CelikPanel'in güvenlik duvarında içeri alınmış kalabilir; bu arada orada
  hiçbir şey dinlemez. Bu sürümün yazdığı ayarı yok sayar; bu sürüm geri
  geldiğinde ayarı yeniden okur, bu yüzden 1924'ü ikinci kez kendiliğinden
  açmaz. Bu sürümün bir araç penceresi çalışmaz olur; panelin kendi
  sayfası çalışır. alpha.152, sitelerin 465 ve 587 numaralı portlara giden
  yoluna kendi açılışında, kendi kuralıyla yeniden karar verir ve onu,
  eskisi gibi, yanlışlıkla kapatabilir.

## Bilinen sınırlar

- **Açık bir phpMyAdmin penceresi panel girişini boşta kalma ayarından uzun
  süre açık tutabilir.** phpMyAdmin gösterdiği her sayfa için ve
  kendiliğinden yenilenecek biçimde ayarlanmış sayfalar için kendi
  isteklerini gönderir; panel bunları kullanım sayar. Böyle bir pencere açık
  kalıp istek göndermeyi sürdürdükçe boşta kalma ayarı o panel girişini
  kapatmaz; pencerenin kendisi açılışından 24 saat sonra kapanır.
- **Panelin 1924 numaralı porttaki sertifikasını kabul etmemiş bir
  tarayıcı** aracın penceresinde kendi sertifika uyarısını gösterir ve
  kutunun denetimi portun yanıt vermediğini söyler. Kutunun verdiği
  araç adresini bir kez açın, sertifikayı panelde yaptığınız gibi kabul
  edin, sonra Aç'a yeniden basın.
- **Panelin bilmediği bir program** 1924 numaralı portu kullanıyor ama
  panelin açıldığı anda (ya da Tekrar dene anında) çalışmıyorsa görülemez:
  panel o zaman portu araçlar için alır ve o program panel çalıştıkça o
  portu dinleyemez. Böyle bir program başka bir port kullanmalıdır.
- **1 MB'tan büyük dosyalar** phpMyAdmin'den içe aktarılamaz; panelin kendi
  İçe aktar düğmesini kullanın. phpMyAdmin'in kendi sayfası daha büyük bir
  sınır yazar; oraya gönderilen 1 MB'tan büyük bir dosya web sunucusunun düz
  "413 Request Entity Too Large" sayfasıyla yanıtlanır.
- **Bir tarayıcıda aynı anda tek araç.** Öbür aracı açmak ilk aracın
  penceresini kapatır; o pencere bir sonraki tıklamasında bunu söyler.
- **Panelden çıkıştan, "Farklı giriş yap"tan ya da "Hesabıma dön"den sonra**
  kapanan aracın sayfası gerçekleşen nedeni değil üç olası nedeni sayar
  (giriş boşta kaldı, panel yeniden başladı ya da pencere başka bir girişe
  ait). Yapmanızı söylediği şey doğrudur: aracı Veritabanları bölümünden
  yeniden açın.
- **phpPgAdmin'in sayfası tarayıcıda kendine ait küçük bir çerez tutar:**
  ağacının hangi dallarının açık olduğu. İçinde giriş bilgisi yoktur.
  Tarayıcı onu, o ana makine adının her çerezi gibi panele ve panelin ana
  makine adındaki web sitelerine gönderir; hiçbir araca ulaşmaz.
- **Bir aracın penceresi yalnız açıldığı ağ adresinden çalışır:** ağ
  değişince (başka bir Wi-Fi, bir mobil bağlantı, bir VPN) Aç'a yeniden
  basın.
- **Araçların girişleri panelin belleğinde durur.** Panelin yeniden
  başlaması, sonraki bir güncelleme dahil, açık her araç penceresini
  kapatır ve araç bir sonraki Aç'ta veritabanı girişini yeniden sorar.
  Panel hesap başına en çok on, toplamda 1000 araç girişi saklar; bunun
  ötesinde en uzun süredir kullanılmayan bırakılır ve onun aracı girişi
  yeniden sorar.
- **phpPgAdmin sunucudaki her veritabanını** ona giriş yapan her
  veritabanı kullanıcısına adı, sahibi ve boyutuyla listeler; PostgreSQL de
  böyle yapar. Yalnız o kullanıcının bağlanabildiği veritabanlarını açar.
- **Postfix'in kendisinin durduğu ya da yeniden başladığı âna denk gelen
  bir panel açılışı** 465 ve 587 numaralı portlarda CelikPanel'in kendi
  Postfix'ini bulamaz ve onları bir sonraki panel açılışına kadar sitelere
  kapalı tutar; panel, sitelerin bu sunucu üzerinden posta gönderemediğini
  ve nedenini ekranlarında söyler.
- alpha.152'nin açık listesi, bu sürümün kapatmadığı yerde açık kalır
  ([alpha.152 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.152.tr.md)).
  Veritabanı araçlarının panelin kendi adresi altında sunulduğunu söyleyen
  maddesi bu sürümle kapanır.

## Laboratuvarda denenenler

Laboratuvar denetimi bitti: iki deneme sunucusunda, bir Debian 13 ve bir
Ubuntu 24.04 sunucusunda, iki tur. 30 Kasım 2026'daki ilk tur iki kusurda
durdu: Debian 13'te phpMyAdmin'e kimse giriş yapamıyordu (araçların çerez
deposu, phpMyAdmin 5.2.2'nin `__Secure-` önekiyle adlandırdığı çerezleri
atıyordu) ve panelin bir açılışı 465 ve 587 numaralı portları sitelere
kapatmıştı. İkisi de düzeltildi; 1 Aralık 2026'da yaklaşık 01:35 ile 03:41
UTC arasındaki ikinci tur düzeltilmiş sürümü denedi. İki sunucu da alpha.152
ile, bir yönetici, bir bayi ve bir müşteri giriş yapmışken başladı ve
panelin kendi güncelleme sayfasından güncellendi. Tarayıcı Chromium'du.
Aşağıdaki sayılar ikinci turda ölçülenlerdir; laboratuvarın karşılaştıkları
"Bilinen sınırlar"dadır.

- **Güncelleme** paneli Debian 13'te düğmeye basıldıktan 69 saniye, Ubuntu
  24.04'te 87 saniye sonra geri getirdi ve her iki sayfa da bittiğini
  kendiliğinden söyledi. Kimsenin girişi kapanmadı. Dışarıdan bir okuyucu
  her sunucunun bir sitesini birkaç saniyede bir sordu: 105 tur, kayıp yanıt
  yok. Web sunucusu, PHP, sitelerin programları, MariaDB ve PostgreSQL
  süreçlerini ve başlama zamanlarını korudu. Bu sürümün iki derlemesi
  arasındaki ikinci güncelleme de kendiliğinden bitti ve kimsenin girişini
  kapatmadı.
- **İlk turun durduğu üç giriş:** bir müşteri Debian 13'te ve Ubuntu
  24.04'te phpMyAdmin'e, Debian 13'te phpPgAdmin'e giriş yaptı ve her
  birinde sorgu çalıştırdı.
- **Kapıdan geçen araçlar:** bir müşteri, bir bayi ve yönetici Debian 13'te
  iki araçta da gezindi, seçti, değiştirdi, oluşturup sildi, dışa ve (1
  MB'ın altında) içe aktardı; Ubuntu 24.04'te bir müşteri ve yönetici
  phpMyAdmin'de, Türkçe olarak da. Tarayıcının konsolu engellenen içerik
  göstermedi.
- **Araçların çerezleri panelde kaldı:** kapının yaklaşık 1.400 yanıtının
  hiçbiri bir aracın çerezini taşımadı. Tarayıcıda panelin çerezi, kapının
  çerezi ve phpPgAdmin'in kendi sayfasının yazdığı tek çerez vardı ("Bilinen
  sınırlar"a bakın).
- **Güvenlik duvarı adımı:** 1924 numaralı port ilk dakikalarda içeri
  alınmadı; iki sunucuda da panel açıldıktan sekiz dakika sonra
  kendiliğinden, bir kez içeri alındı. CelikPanel'in güvenlik duvarı
  öncekinden yalnız bu portla ayrılıyordu ve ikinci güncellemeden sonra
  aynıydı. Port elle yeniden kapatılıp panel yeniden başlatıldığında kapalı
  kaldı; Şu anki sorunlar satırı **Portu aç** düğmesiyle göründü ve tek
  basış portu açtı. 1924'te başka bir program varken panel bunu söyledi,
  komutu yazdı ve **1924'ü kapat** düğmesini sundu. Port tarayıcının önünde
  kapalıyken kutu portun yanıt vermediğini söyledi ve bir kez açılacak
  adresi verdi.
- **Bir aracın penceresini kapatanlar:** panelden çıkış, parola değişikliği,
  "Farklı giriş yap" ve "Hesabıma dön", panelin yeniden başlaması ve aracın
  kaldırılması aracı bir sonraki tıklamasında kapattı. Aynı girişte Aç'a
  yeniden basmak aracı hâlâ girişli buldu; başka bir tarayıcıya giriş
  soruldu.
- **Boşta kalma ayarı:** birkaç dakikada bir sorgu çalıştıran bir bayi
  girişli kaldı. Bir müşterinin phpMyAdmin'in sıradan bağlantılarına her
  tıklaması kullanım sayıldı; phpMyAdmin'in süreç listesini otomatik
  yenilemede bırakan bir yönetici de boşta kalma ayarını geçtikten sonra
  girişli kaldı; "Bilinen sınırlar"a bakın.
- **Kapıda reddedilenler:** ikinci kez, bir dakikadan sonra ya da başka bir
  tarayıcıda kullanılan bir geçiş; başka bir ağ adresinden gelen iki çerez;
  başka bir hesabın çerezleri; başka bir web sitesinden gelen istekler; bir
  arka plan betiği; panelin ana makine adındaki bir web sitesinin araç için
  koyduğu bir çerez (araca hiç ulaşmadı). Panelin ana makine adındaki bir
  web sitesi, "Bu sürüm neye karşı korumaz" bölümünün söylediği gibi,
  panelin ve kapının çerezlerini aldı ve yalnız panelin çereziyle, başka bir
  makineden, kişinin araç girişini açtı.
- **465 ve 587 numaralı portlar:** alpha.152'de kusur ilk denemede üretildi
  ve bir sitenin her dakika çalışan görevinin beş gönderimi kayboldu. Bu
  sürümde panel dört kez başlatıldı; ikisinde Postfix'in bir hizmet süreci
  portta hizmet veriyordu ve panel her seferinde portların Postfix'in
  kendisine ait olduğuna karar verdi: 76 gönderim, 76'sı ulaştı. Postfix'e
  ait olmayan ve Postfix'in dinleme soketi verilen bir program bulundu; o
  gidip panel yeniden başlayana kadar portlar sitelere kapatıldı.
- **Başarısız olması sağlanan bir güncelleme** (Debian 13, alpha.152'den):
  sunucu kendiliğinden alpha.152'ye döndü ve sayfa bunu söyledi; 1924
  numaralı portu dinleyen bir şey yoktu, güvenlik duvarı değişmemişti ve bu
  sürümün hiçbir ayarı yazılmamıştı.
- **Laboratuvarda denenmeyenler:** 1924 numaralı portu zaten kullanan
  barındırılan bir Node.js sitesi (bu iki sunucuda yok); panelin kendi
  portunun 1924 yapılması; HTTPS olmadan sunulan bir panel; 1924 numaralı
  porttaki sertifikayı kabul etmemiş bir tarayıcı; Ubuntu 24.04'te araçlarda
  bir bayi; Ubuntu 24.04'te araç çerezi koyma; bir aracın başka bir sayfadan
  çerçeve içine alınması (yalnız başlıklar); güncellemeden sonra web posta
  ve kullanıcı kılavuzu pencereleri; Chromium dışındaki tarayıcılar.

## Kanıt

Şema değişikliği yok: `internal/db/migrations/` altında hiçbir dosya
değişmez; düzen 81 olarak kalır. Tek bir ayar satırı, `panel_settings`
içinde `dbtools.firewall_opened`, gerçek açılışın güvenlik duvarı adımı
1924'ü kendiliğinden içeri aldığında ya da onu ilk kez içeri alınmış
bulduğunda bir kez yazılır (açılış denetimi onu hiçbir zaman yazmaz); daha
eski bir sürüm onu yok sayar. Bunun dışında yalnız önceden var olanlar
yazılır: bir araç isteği yukarıda anlatıldığı gibi kullanım sayıldığında
oturumun son kullanımı, Şu anki sorunlar satırları ve uyarı postaları. Tek
kullanımlık geçişler, araçların oturumları ve araçların çerezleri panelin
belleğinde durur. Yeni Şu anki sorunlar türleri: `dbtools_port_panel`,
`dbtools_port_site`, `dbtools_port_other`, `dbtools_port_unchecked` (1924
üzerinde bir Node.js sitesi olup olmadığı denetimi okunamadı, bu yüzden port
alınmadı; Tekrar dene) ve `dbtools_firewall`. Sayfanın ilk yükleme yolunun
tavanları değişmedi; yol sıkıştırılmış 110.83 KiB ölçülür (ham 357.51 /
361 KiB; sıkıştırılmış tavan 111 KiB); araçların kutusunu ve sözlerini
taşıyan Veritabanları sayfasının parçası sıkıştırılmış 49.75 KiB ölçülür
(ham 147.40 KiB; tavanlar 80 ve 280 KiB).

Bölümlere göre testler:

- Kapı ve yolları: `TestDBToolsDoorOpensAToolForEachRole`,
  `TestDBToolsDoorAnswersOnlyItsOwnPaths`,
  `TestDBToolsDoorTakesOnlyCleanPaths`,
  `TestDBToolsDoorTakesSameSiteOnlyAsTopLevelNavigation`,
  `TestDBToolsDoorSaysWhenTheToolDoesNotAnswer`,
  `TestDBToolsPanelOriginRedirectReadsNoCookie`,
  `TestDBToolsPingAnswersOnlyThePanel`,
  `TestDBToolsPanelPagesNameTheDoorAndCutWindows`,
  `TestDBToolsStatusSaysWhyAndWhoActs`.
- Geçiş ve her istekteki denetimler:
  `TestDBToolsPassIsSpentBoundAndShortLived`,
  `TestDBToolsPassIsRefusedWhereTheToolsAreNot`,
  `TestDBToolsPassSaysWhenThePanelHasNoHTTPS`,
  `TestDBToolsSessionIsReadmittedOnEveryRequest`,
  `TestDBToolsSessionEndsWithLogInAs`,
  `TestDBToolsToolPollingDoesNotKeepThePanelAwake`.
- Araçların çerezleri: `TestDBToolsCookiesStayInThePanel`,
  `TestDBToolsCookieJarEndsWithThePanelSession`,
  `TestDBToolsCookieJarIsBounded`,
  `TestDBToolsCookieJarKeepsOtherAccountsAndHonoursMaxAge`,
  `TestDBToolsJarKeepsPrefixedToolCookies`,
  `TestDBToolsJarKeepsEachPrefix`, `TestDBToolsJarNameRule`.
- 465 ve 587 numaralı portlar (ajan):
  `TestSubmissionPostfixChildIsPostfixsOwn`,
  `TestSubmissionForeignHoldersStayTheOwners`,
  `TestSubmissionHolderGoneBetweenReads`,
  `TestSubmissionSocketWithoutHolderIsUnknown`,
  `TestSubmissionHolderPins`, `TestProcStatCommPPID`.
- Port ve açılış: `TestDBToolsListenerNeverStopsThePanel`,
  `TestDBToolsDoorNeverTakesASitesPort`,
  `TestDBToolsDoorNeverBindsOnAnUnreadSiteCheck`,
  `TestDBToolsDoorStaysStoppedWhileThePanelStops`,
  `TestDBToolsDoorStartsOnlyAfterTheStartupGate`,
  `TestDBToolsPortIsReserved`, `TestDBToolsPortKeepsASiteThatHoldsIt`,
  `TestNodeVhostKeepsASiteOnTheToolsPort` (ajan),
  `TestNodePortRefusalKeepsASiteOnTheToolsPort`.
- Güvenlik duvarı: `TestDBToolsFirewallStepWaitsAndSyncsOnce`,
  `TestDBToolsFirewallStepOpensOnlyItsPortOnce`,
  `TestDBToolsFirewallRowIsIgnoredByOtherReaders`,
  `TestDBToolsFirewallPortFollowsTheTools`,
  `TestDBToolsFirewallLetsThePortInOnlyWhileTheDoorCanUseIt`,
  `TestDBToolsFirewallLineGoesWhenThePortIsLetIn`.
- Önceden olduğu gibi kalanlar: var olan her giriş, giriş çerezi, giriş
  anahtarı, yol, API belirteci, lisans, ekip üyesi ve kurtarma testi
  panelin kendi portunda değişmeden çalışır.
- Sayfa: araçların kutusunun web testleri (tıklamada açılan ve panelden
  ayrılan pencere, engellendiğinde bağlantı, port denetimi ve sözleri,
  güvenlik duvarı satırı, araçların eski yolunun hiçbir adresinin
  kalmaması, kutunun ve sözlerinin ilk yükleme yolunun dışında olması, iki
  dil).
