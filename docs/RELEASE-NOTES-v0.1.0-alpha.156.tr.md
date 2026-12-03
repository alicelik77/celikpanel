# v0.1.0-alpha.156

[English](RELEASE-NOTES-v0.1.0-alpha.156.md)

> **Yayımlandı**, 3 Aralık 2026 (UTC): sürüm commit'i `f8cd228ce`, GitHub ön sürümü 00:26:43Z, indirme portalı yaklaşık 00:30Z (dış denetim 27/27).

**Bir güvenlik sürümü: veritabanı araçlarının kendi yerel web sunucusu
yalnız paneli yanıtlar.** Şimdiye kadar barındırılan bir sitenin programı,
bir PHP sitesi, zamanlanmış bir görev ya da sunucudaki başka herhangi bir
hesap araçların yerel web sunucusuna doğrudan sorabiliyor ve önünde panel
girişi, lisans, askı ya da sınır olmadan phpMyAdmin'in ve phpPgAdmin'in
giriş sayfalarına ulaşabiliyordu. Artık böyle her istek, araçların hiçbir
programı çalışmadan geri çevrilir. Araçlar panelden eskisi gibi açılır.
Başka bir şey eklenmedi. Panelin veritabanı düzeni değişmez. **Kurulu
panelleri yalnız sahibi, panelin kendi güncelleme ekranından günceller.**

## alpha.155'ten güncelleme

1. Panelin kendi güncelleme ekranından, eskisi gibi güncelleyin.
2. **Panelin veritabanı düzeni değişmez** (şema 81 olarak kalır). Yeni panel
   açılmadan önce başarısız olan bir güncelleme kendiliğinden alpha.155'e
   döner. Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.155'e
   dönmek" bölümüne bakın.
3. **Güncellemeden önce yapılacak bir şey yok.** Kimsenin girişi kapanmaz.
   Güncellemenin kendisi araçların web sunucusunda hiçbir şeyi değiştirmez;
   değişiklik, panel açıldıktan birkaç dakika sonra (bkz. "Güncellemeden
   sonra ne beklenir"), sunucunun web sunucusunun bir kez kesintisiz yeniden
   yüklenmesiyle yapılır. Güncelleme sırasında açık olan bir veritabanı aracı
   penceresi her güncellemede olduğu gibi kapanır; Aç'a bir kez basmak işi
   sürdürür.

## Bu sürüm ne getirir

- **Sunucudaki diğer hesaplar araçların yerel web sunucusundan geri
  çevrilir.** Veritabanı araçları sunucuda, yalnız sunucunun kendisinde
  dinleyen kendilerine ait bir web sunucusuyla sunulur (`127.0.0.1:8306`).
  Bu sunucu artık yalnız, yalnız panelin bildiği bir anahtarı taşıyan
  istekleri yanıtlar. Ona soran barındırılan bir sitenin programı, bir PHP
  sitesi, zamanlanmış bir görev ya da sunucudaki başka herhangi bir hesap,
  araçların hiçbir sabit dosyasına, PHP denetimine ya da programına
  ulaşmadan kısa bir ret alır.
- **Araçlar panelden eskisi gibi açılır:** Veritabanları, Aç; bir kişinin
  bir araca girişinde ya da araçta çalışmasında hiçbir şey değişmez. Panel
  anahtarı yalnız sunucunun kendi web sunucusuna gönderir, tarayıcıya asla;
  o web sunucusu da anahtarı araçların programlarına iletmez.
- **Araçlarda daha büyük dosyalar ve daha uzun işler.** Sunucunun sahibinin
  sunucunun web sunucusu için böyle bir değer ayarlamadığı yerde araçların
  web sunucusu artık 8 MB'a kadar dosya alır (şimdiye kadar 1 MB) ve
  araçların işi için 300 saniyeye kadar bekler (şimdiye kadar 60). PHP'nin
  yüklenen dosyalar için kendi sınırı, PHP sürümünün kendi ayarlarında
  belirlenir ve çoğu zaman 2 MB'tır; o sınır geçerli kalır ve phpMyAdmin'in
  İçe aktar sayfası onu yazar. Sunucunun sahibinin kendi değerini ayarladığı
  yerde o değer geçerli kalır. Bu iki değer panelin bir açılıştan sonraki
  adımıyla gelir (bkz. "Güncellemeden sonra ne beklenir"); hiç dosya
  yokken yazılan bir araç dosyası onları panelin bir sonraki açılışında
  alır (bkz. "Bilinen sınırlar").
- **Veritabanları kutusu artık bir sayı söylemez.** "Araçlar 1 MB’a kadar
  dosya alır" diyordu; sunucunun sahibi daha büyük bir sınır ayarladıysa bu
  doğru değildi. Artık şunu söyler: "Büyük dosyalar: bu sayfada veritabanının
  panelin kendi İçe aktar düğmesini kullanın. Araçlar yalnız daha küçük
  dosyaları alır: phpMyAdmin’in İçe aktar sayfası sınırını yazar, daha büyük
  bir dosya bunu söyleyen bir iletiyle geri çevrilir."
- **Araçların adresinde sunucunun kendi web sunucusu olmayan bir program.**
  Araçların yerel adresinde sunucunun kendi web sunucusundan (nginx) başka
  bir program dinliyorsa (bu yalnız nginx durmuşken olabilir) panel ona
  hiçbir şey göndermez (ne istek, ne giriş, ne çerez) ve aracın penceresi
  şunu gösterir: "Araçların yerel adresi 127.0.0.1:8306'da bu sunucunun
  kendi web sunucusu (nginx) olmayan bir program dinliyor; panel ona hiçbir
  şey göndermedi: ne istek, ne giriş, ne çerez. Sunucu yöneticisi 8306
  numaralı portta neyin dinlediğine bakar (sudo ss -ltnp 'sport = :8306'),
  onu durdurur ve nginx'in çalıştığından emin olur (sudo systemctl start
  nginx); sonra bu sayfayı yenileyin."

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

- **Güncellemeden önce yapılacak bir şey yok.**
- **Hangi sürümlerden.** alpha.155'teki bir sunucu eskisi gibi güncellenir.
  Daha eski bir sürümdeki bir sunucu da doğrudan güncellenir; böyle bir
  güncellemenin girişlere ne yaptığı
  [alpha.154 sürüm notlarının](RELEASE-NOTES-v0.1.0-alpha.154.tr.md)
  "Güncellemeden önce" bölümünde anlatılır.
- **Bu sürüm önceki notlardan neleri karşılar.** alpha.153 notlarının,
  alpha.154 ve alpha.155 notlarının da taşıdığı, araçların yerel web
  sunucusunun sunucudaki her hesabı yanıtladığı maddesi, aşağıda anlatılan
  değişiklik sunucuda çalıştıktan sonra karşılanır. alpha.155 notlarının,
  sunucunun sahibi daha fazlasını ayarlamadıysa araçların 1 MB'a kadar dosya
  aldığı ve Veritabanları sayfasının 1 MB dediği bilinen sınırının yerini
  yukarıdaki 8 MB ve kutunun yeni sözleri alır.
- **Araçların web sunucusu dosyasını kendiniz değiştirdiyseniz**
  (`/etc/nginx/conf.d/celikpanel-dbtools.conf`): CelikPanel'in kendi
  biçimlerinden tam olarak biri olmayan bir dosya, içinde ne olursa olsun
  sizindir. CelikPanel onu yazmaz, onun için anahtar üretmez, anahtarını ona
  asla koymaz; araçları kendi denetimi de ona yalnız anahtarsız sorar.
  Sunucuda araçların yerel web sunucusuna kimin ulaştığı o zaman dosyanızın
  belirlediği gibidir. Dosyanız panele izin verdiği sürece araçlar panelden
  açılmaya devam eder: anahtarsız ya da dosyanız hâlâ CelikPanel'in
  anahtarını CelikPanel'in kendi biçimi gibi istiyorsa o anahtarla (dosya
  sizinken CelikPanel yeni bir anahtar üretmez). Şu anki sorunlar sunucunun
  sahibi için bir uyarı gösterir, "Veritabanı araçlarının yerel sunucu
  dosyası CelikPanel dışında değiştirildi", ve iki yolu söyler: dosyayı
  silmek, sonra her aracın PHP sürümünü Yönet penceresinde yeniden seçmek
  (CelikPanel o zaman yalnız paneli yanıtlayan kendi biçimini yazar) ve
  Tekrar dene'ye basmak; ya da dosyayı olduğu gibi bırakmak. Dosyanız
  anahtarsız bir isteği geri çeviriyorsa o denetimi de geri çevirir; Şu
  anki sorunlar'ın o zaman ne gösterdiği "Bilinen sınırlar"dadır.

## Güncellemeden sonra ne beklenir

- **Kimsenin girişi kapanmaz;** güncellemenin kendisi araçların web
  sunucusunda hiçbir şeyi değiştirmez: güncelleme onun hiçbir dosyasını
  yazmaz, hiçbir şeyi yeniden yüklemez.
- **Değişiklik ne zaman yapılır.** Her sunucuda bir kez, panelin bir
  açılıştan sonraki kendi adımıyla: panel açıldıktan yaklaşık üç dakika
  sonra, sunucu sakinken, bir güncelleme sırasında asla; sunucu meşgulken
  yaklaşık bir saat boyunca her beş dakikada bir yeniden dener, olmazsa
  panelin bir sonraki açılışında. Şu anki sorunlar araçların yerel sunucusu
  için bir satır gösterdiğinde yönetici adımı o satırın Tekrar dene
  düğmesiyle hemen çalıştırabilir. Adım çalışana kadar araçların yerel web
  sunucusu alpha.155'teki gibi yanıt verir.
- **Ne yapar.** Önce anahtar dosyasını, sonra araçların dosyasını anahtarı
  isteyen biçimde yazar, nginx yapılandırmasını denetler (`nginx -t`) ve
  nginx'i her yazmada bir kez kesintisiz yeniden yükler; sonra daha önce
  yanıt veren her araç anahtarla yanıt vermelidir, yoksa önceki dosya geri
  konur. Zaten o biçimde olan ve nginx'in yüklediği bir dosya yeniden
  yazılmaz; sonraki açılışlarda hiçbir şey yeniden yüklenmez. İki aracın da
  kurulu olmadığı bir sunucu yalnız anahtar dosyasını alır; orada hiçbir
  şey yeniden yüklenmez. Sonradan kurulan bir araç hemen anahtarı isteyen
  biçimde yazılır. O anda araçların dosyası yoksa (o sırada hiç aracı
  olmayan bir sunucu ya da silinmiş bir dosya), bir aracı kurmanın ya da
  bir aracın PHP sürümünü Yönet penceresinde seçmenin yazdığı biçimde daha
  büyük dosya ve daha uzun bekleme değerleri henüz yoktur: panelin adımı
  onları panelin bir sonraki açılışında, nginx'in bir kez daha kesintisiz
  yeniden yüklenmesiyle ekler.
- **Barındırılan bir sitenin ziyaretçisi neyi fark eder: olağan kullanımda
  hiçbir şeyi.** Kesintisiz yeniden yükleme nginx'in kendi işidir: nginx
  yeni yapılandırmayla yeni çalışan süreçler başlatır, eskilerinin
  sundukları istekleri bitirip ondan sonra kapanmalarına izin verir; hiçbir
  bağlantı reddedilmez, hiçbir istek yarıda kesilmez. Tarayıcıların açık
  tuttuğu boştaki bağlantılar kapanır, tarayıcı kendiliğinden yenisini
  açar. WebSocket gibi uzun süreli bir bağlantı bitene kadar eski bir
  çalışan süreçte kalır; yalnız sunucunun sahibi nginx'in
  `worker_shutdown_timeout` değerini ayarladıysa o sürenin sonunda kapanır.
  Hiçbir program, PHP havuzu, veritabanı ya da zamanlanmış görev yeniden
  başlatılmaz; PHP-FPM'e dokunulmaz. Bir aracı kurmak, kaldırmak ya da
  başka bir PHP sürümüne taşımak eskisi gibi nginx'i bir kez yeniden
  yükler.
- **Değişiklik anında** açık bir araç penceresinde gönderilen bir form (bir
  sorgu, bir içe aktarma, bir giriş) bir kez panelin kendi sayfasını
  alabilir: "Bu sunucudaki araçların kendi web sunucusu ile panel, yalnız
  panelin girmesine izin veren anahtar üzerinde henüz anlaşmıyor; araç
  açılamadı ve ona hiçbir şey gönderilmedi. CelikPanel o sunucuyu son birkaç
  dakikada değiştirdiyse bu sayfayı yenileyin; böyle kalırsa sunucu
  yöneticisi paneldeki Şu anki sorunlar'ı açar, ne yapılacağını orada
  söyler." Sayfayı yenilemek ya da formu yeniden göndermek işi sürdürür.
  Kişinin açtığı bir sayfayı panel anahtarla yeniden gönderir; sayfa olağan
  biçimde görünür.
- **İki dosya.** Anahtar: `/etc/celikpanel/dbtools-upstream.key`, kip 0640,
  sahibi root, grubu `celikpanel` (root ve panel okur; hiçbir site hesabı
  okumaz). Araçların web sunucusu dosyası:
  `/etc/nginx/conf.d/celikpanel-dbtools.conf`, kip 0600, sahibi root; daha
  önce her hesabın okuyabildiği yerde de. Anahtarı istemeyen bir biçim
  anahtarı isteyen biçime her dönüştüğünde yeni bir anahtar üretilir.
- **Şu anki sorunlar'ın bunun için gösterebileceği satırlar,** her biri
  Tekrar dene düğmesiyle:
  - "Veritabanı araçlarının yerel sunucu dosyası CelikPanel dışında
    değiştirildi": sunucunun sahibi yukarıda anlatılan iki yoldan birini
    seçer.
  - "Veritabanı araçlarının anahtar dosyası kullanılamıyor": anahtar dosyası
    CelikPanel'in yazdığı gibi değil (başka bir kip, sahip ya da grup, boş,
    anahtar değil); CelikPanel onunla hiçbir şey yazmaz; satır bunun araçlar
    için şu an ne anlama geldiğini söyler. Sunucunun sahibi o dosyayı siler
    ve Tekrar dene'ye basar; CelikPanel yeni bir anahtar üretir.
  - "CelikPanel veritabanı araçlarının anahtar dosyasını yazamadı": disk
    dolu ya da `/etc/celikpanel` salt okunur; satır sistemin sözlerini
    verir. Sunucunun sahibi yer açar ya da o klasörü yazılabilir yapar, sonra
    Tekrar dene'ye basar.
  - "nginx yapılandırmasını reddediyor; veritabanı araçlarının sunucusu
    değiştirilmedi": araçların dosyası dışındaki bir dosya nginx'i
    tutuyor; nginx'in ilk satırı aktarılır. Sunucunun sahibi o dosyayı
    düzeltir, sonra Tekrar dene'ye basar.
  - "Veritabanı araçlarının yerel sunucusu henüz yalnız paneli
    yanıtlamıyor": değişiklik tamamlanmadı (satırı ne bulunduğunu söyler),
    anahtar dosyası eksik, dosya anahtar dosyasındakinden başka bir anahtar
    istiyor ya da dosyayı başka hesaplar okuyabiliyor. Yönetici Tekrar
    dene'ye basar: CelikPanel dosyayı değişmesi gerekiyorsa yeniden yazar,
    nginx onu henüz yüklemediyse nginx'i bir kez yeniden yükler; satır
    kalırsa sunucu yöneticisi nginx'i `sudo nginx -t` ile denetler.
  Panelin etkinlik kaydı, araçların yerel sunucusunun ne zaman yalnız
  paneli yanıtlayacak biçime getirildiğini ya da neden getirilemediğini
  söyler.

## Bu sürüm neye karşı korumaz

- **Araçların programlarına kendi soketlerinden ulaşmak.** Araçların PHP
  süreçleri istekleri web sunucusunun hesabına ait soketlerden alır. O
  hesapla çalışan bir program onlarla, web sunucusunu ve anahtar denetimini
  atlayarak doğrudan konuşabilir. Panelin adımı, dağıtımın o hesaba ait
  kendi PHP havuzunu hiçbir şey kullanmıyorsa kapatır; bir şey kullandığı
  için açık kaldığı yerde orada çalışan PHP bunu yapabilir.
- **root ve web sunucusunun hesabı** anahtarı okuyabilir: root dosyasını
  okur; web sunucusunun hesabına ait bir program da sistemin izin verdiği
  yerde onu bir web sunucusu sürecinin belleğinden okuyabilir, o süreçlerin
  tuttuğu sertifika anahtarlarını okuyabildiği gibi. Hiçbir site hesabı iki
  dosyadan birini okuyamaz; anahtar hiçbir günlükte, Şu anki sorunlar
  satırında, yanıtta ya da sayfada görünmez.
- **nginx durmuşken** başka bir hesap onun yerine araçların yerel adresinde
  dinleyebilir. Panelden ya da yardımcısından hiçbir şey almaz: panel her
  yeni bağlantıdan hemen önce orada dinleyenin sunucunun kendi web sunucusu
  olduğunu denetler, değilse hiçbir şey göndermez. Geriye o denetimle
  bağlantı arasındaki an kalır; o anda nginx'in durması ve öbür programın
  adresi alması gerekir.
- **Anahtarı isteyen biçim geri alındığında** (panelin adımı önceki dosyayı
  geri koyduğunda ya da sunucunun sahibi dosyayı değiştirdiğinde), önceki
  dosyanın ilk yanıtı gelmeden gönderilmiş panel istekleri, çoğunlukla bir
  tane, anahtarı yine araçların programlarına taşır. Adımın kendi geri
  koymasından sonra o anahtar hemen değiştirilmiştir ve hiçbir şey açmaz;
  sahibin değiştirmesinden sonra o, anahtar dosyasının anahtarıdır ve bir
  sonraki değişiklik yenisini üretene kadar artık hiçbir şeyi korumaz.
- **CelikPanel'in ret metniyle yanıt veren, sahibe ait bir araç dosyasına**
  panel anahtarı gönderir. CelikPanel böyle bir dosyanın onunla ne
  yaptığını denetlemez.
- **alpha.155 notlarının "Bu sürüm neye karşı korumaz" bölümündeki maddeler
  olduğu gibi kalır:** bir aracın kendi sayfasındaki bir betik o pencere
  açık kaldıkça kendi kişisinin panel girişini açık tutabilir; panelin
  kendi ana makine adındaki bir web sitesi ya da hizmet, iki çerez birlikte
  elindeyse kişinin kendi ağ adresinden aynısını yapabilir; etkinlik betiği
  almayan bir araç sayfası daha az sayılır; alpha.154 notlarının maddeleri
  (panelin kendi ana makine adındaki bir web sitesi ya da hizmet kişinin
  girişini kapatabilir, bir sonraki isteğin reddedilmesine yol açabilir,
  kişinin açık bir veritabanı aracına kişinin kendi ağ adresinden
  ulaşabilir ve alpha.152'den önceki bir sürümden doğrudan güncellemeden
  sonraki bir saat boyunca çerezi tek başına kullanabilir; panelin kendi
  sayfalarında çalışan bir betik kişi yerine işlem yapabilir) ve alpha.153
  notlarının maddeleri (bir aracın kendi sayfalarındaki bir hata, aynı
  sitenin başka bir adresindeki bir sayfa, getirme üst verisi başlıkları
  göndermeyen bir tarayıcı)
  ([alpha.155 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.155.tr.md)).
  alpha.153'ün araçların yerel web sunucusuyla ilgili maddesi, yukarıda
  söylenenler dışında, bu sürümle karşılanır.

  Bu ana makine adı yalnız panel için kullanılmalıdır.

## alpha.155'e dönmek

- **Başarısız olan bir güncelleme kendiliğinden alpha.155'e döner;** bu,
  bu sürümün değişikliği çalışmadan önce olur ve ondan geride hiçbir şey
  kalmaz.
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel geri dönüş yolu sunmaz;
  sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi reddeder.
- **alpha.155'i elle geri getirmeyin.** Bu sürümün değişikliği sunucuda
  çalışmadan önce hiçbir şey farklı değildir. Çalıştıktan sonra alpha.155
  anahtarı bilmez: araçları ona kısa bir retle yanıt verir ve açılmaz;
  araçların dosyasını CelikPanel dışında değiştirilmiş sayar ve bir aracı
  kurmayı, kaldırmayı ya da taşımayı şu sözlerle reddeder:
  "/etc/nginx/conf.d/celikpanel-dbtools.conf was changed outside CelikPanel,
  so CelikPanel does not overwrite it; move your changes to another file in
  /etc/nginx/conf.d (or delete this one to let CelikPanel write it again),
  then try again". Kendi denetimi araçların yanıt vermediğini söyler ve her
  açılışında araçları denerken her araç için nginx'i bir kez kesintisiz
  yeniden yükler. **Tek işlem:** `/etc/nginx/conf.d/celikpanel-dbtools.conf`
  dosyasını silin, sonra her aracın PHP sürümünü Yönet penceresinde yeniden
  seçin; alpha.155 o zaman kendi biçimini yazar ve araçlar açılır. Geride
  kalan anahtar dosyası zararsızdır; bu sürüm yeniden kurulursa bir sonraki
  açılışında yeni bir anahtar üretir.
- **CelikPanel kaldırılırsa** geride kalan araç dosyası CelikPanel'den
  hiçbir şeye ihtiyaç duymaz: nginx açılır ve araçların yerel adresi her
  isteği retle yanıtlar.

## Bilinen sınırlar

- **Panelin adımı bir açılıştan sonra çalışana kadar** araçların yerel web
  sunucusu, alpha.155'teki gibi sunucudaki her hesabı yanıtlar ve sunucunun
  sahibi daha fazlasını ayarlamadıysa 1 MB'a kadar dosya alır. Sunucu bir
  açılıştan sonra yaklaşık bir saat meşgul kalırsa adım bir sonraki açılışı
  ya da, Şu anki sorunlar araçların yerel sunucusu için bir satır
  gösterdiğinde, o satırın Tekrar dene düğmesini bekler.
- **nginx durmuşken başka bir hesap araçların yerel portunu alabilir;** nginx
  o zaman o program durdurulana kadar açılamaz, web postası olan bir
  sunucuda belki o zaman da açılamaz (bir sonraki maddeye bakın). Panelin,
  sunucunun kendi web sunucusu olmayan bir program için gösterdiği sayfa ve
  Bileşenler'deki araç denetimi portu söyler.
- **Başarısız bir açılıştan sonra nginx yeniden açılmayabilir.**
  Laboratuvarda bir kez, web postası olan bir sunucuda görüldü: nginx'in
  bir açılışı, araçların adresi 127.0.0.1:8306'da başka bir program
  dinlediği için başarısız oldu ve geride `/run/celikpanel-webmail.sock`
  dosyasını bıraktı; bu, web postasının yerel sunucusunun soketidir ve onu
  yalnız `/etc/nginx/conf.d/celikpanel-webmail.conf` adlandırır. Sonraki her
  açılış onu adlandıran bir satırla ("bind() to
  unix:/run/celikpanel-webmail.sock failed (98: Address already in use)")
  başarısız oldu ve sunucunun siteleri yanıtsız kaldı. Öbür program
  durdurulduktan sonra, nginx çalışmıyorken çözüm:
  `sudo rm /run/celikpanel-webmail.sock`, sonra `sudo systemctl start nginx`.
  Bu, bu sürümle gelen bir şey değildir. Panelin, sunucunun kendi web
  sunucusu olmayan bir program için gösterdiği sayfayı da ilgilendirir: o
  sayfanın "nginx'in çalıştığından emin olur" adımı önce bunu
  gerektirebilir.
- **Değişiklikten sonraki ilk form** bir kez panelin "henüz anlaşmıyor"
  sayfasını alabilir; sayfayı yenilemek onu yeniden gönderir.
- **nginx'i yeniden yükledikten hemen sonra Tekrar dene** bir kez,
  araçların yerel sunucusunun "still answers a request without the key
  after nginx was reloaded once" (nginx bir kez yeniden yüklendikten sonra
  hâlâ anahtarsız bir isteği yanıtlıyor) olduğunu söyleyip nginx'in hangi
  yapılandırmayı çalıştırdığına bakılmasını isteyebilir: kesintisiz yeniden
  yüklemeden hemen sonra yalnız bir kez sorar. Laboratuvarda bir kez
  görüldü; bir saniye sonraki bir istek zaten geri çevriliyordu. Çözüm:
  Tekrar dene'ye bir kez daha basmak; laboratuvarda bu doğru durumu
  gösterdi, hiçbir şeyi yeniden yüklemedi ve başka bir şey gerekmedi.
- **PHP'nin yüklenen dosyalar için kendi sınırı** değişmez: ondan büyük ve
  8 MB'tan küçük bir dosyayı phpMyAdmin kendi sözleriyle geri çevirir; 8
  MB'tan büyük bir dosya panelin kendi İçe aktar düğmesini gösteren panelin
  kendi sayfasını alır.
- **Hiç dosya yokken yazılan bir araç dosyası** (o sırada hiç aracı olmayan
  bir sunucuya kurulan bir araç ya da dosya silindikten sonra PHP sürümü
  seçilen bir araç) anahtarı hemen ister, ama panelin adımı panelin bir
  sonraki açılışında çalışana kadar, sunucunun sahibi daha fazlasını
  ayarlamadıysa yalnız 1 MB'a kadar dosya alır ve yalnız 60 saniye bekler.
  Bu arada bir araçta gönderilen 1 MB'tan büyük bir dosya, phpMyAdmin'in
  İçe aktar sayfası daha büyük bir sınır yazsa da panelin kendi İçe aktar
  düğmesini gösteren panelin kendi sayfasını alır; bir araçta bir dakikadan
  uzun süren bir iş web sunucusunun kendi zaman aşımı sayfasıyla biter. Bu
  arada büyük dosyaları panelin kendi İçe aktar düğmesi alır. Sunucunun
  sahibi paneli sunucuda yeniden başlatarak adımı öne alabilir
  (`sudo systemctl restart celikpanel-panel`): yaklaşık üç dakika sonra,
  sunucu sakinken adım iki değeri nginx'in bir kez kesintisiz yeniden
  yüklenmesiyle ekler; açık bir araç penceresi o zaman Aç'a bir kez
  basılmasını ister.
- **Sahibe ait bir araç dosyası** yalnız paneli yanıtlar hale getirilmez;
  Şu anki sorunlar uyarısı dosya kalkana ya da yeniden CelikPanel'in kendi
  biçiminde olana kadar kalır.
- **Hâlâ CelikPanel'in anahtarını isteyen kendi araç dosyanız** (örneğin
  bir yorum satırı eklenmiş CelikPanel biçimi): araçlar panelden açılır,
  ama panelin her açılışından sonra Şu anki sorunlar "phpMyAdmin yanıt
  vermiyor" ve "phpPgAdmin yanıt vermiyor" satırlarını gösterir ve nginx
  her araç için bir kez kesintisiz yeniden yüklenir (laboratuvarda hiçbir
  ziyaretçi yanıt kaybetmedi). Nedeni: CelikPanel'in kendi denetimi,
  "Araçların web sunucusu dosyasını kendiniz değiştirdiyseniz" maddesinde
  söylendiği gibi araçlara anahtarsız sorar ve dosyanız onu geri çevirir.
  İki satır dosya durdukça kalır: saatlik denetim aynı biçimde sorar,
  uyarıdaki Tekrar dene ise araçlara sormaz. Dosya yeniden CelikPanel'in
  kendi biçimi olduğunda giderler: bir aracın PHP sürümünü seçmenin
  ardından gelen denetim o zaman iki aracı da yanıt verir bulur. Yollar: o
  maddedeki iki yoldan ilki (dosyayı silmek, her aracın PHP sürümünü
  yeniden seçmek) ya da dosyanızı tutup bu iki satırın onun için doğru
  olmadığını bilmek; satırlar panelin her açılışında geri gelir.
- **CelikPanel'inkinden başka bir anahtar isteyen kendi araç dosyanız:**
  araçlar açılmaz ve araç penceresinin sayfası yöneticiyi Şu anki
  sorunlar'a gönderir. Orada CelikPanel'in bir sonraki denetimine kadar
  bununla ilgili hiçbir şey görünmez. Araçların yerel sunucusu için bir
  satırdaki Tekrar dene'den sonra yalnız uyarı gelir; uyarı dosyanın
  CelikPanel dışında değiştirildiğini söyler, araçların açılmadığını
  söylemez. Saatlik denetimden ya da panelin bir açılışından sonra onunla
  birlikte "phpMyAdmin yanıt vermiyor" ve "phpPgAdmin yanıt vermiyor"
  satırları da gelir ve burada doğrudurlar (açılışta nginx yine her araç
  için bir kez yeniden yüklenir). Nedeni: panel yalnız anahtar dosyasındaki
  anahtarı gönderir, CelikPanel de sahibe ait bir dosyanın ne istediğine
  bakmaz. Çözüm bir önceki maddedeki gibidir.
- **Bir aracın penceresinde hiçbir şeye dokunmadan boşta kalma ayarından
  uzun süre yalnız okuyan** birinin girişi, panelin kendi sayfalarında
  olduğu gibi kapanır.
- **Getirme üst verisi göndermeyen bir tarayıcının** girişi, içinde bir
  araçta çalışılırken bile boşta kalma ayarından sonra kapanır.
- **Etkinlik betiği almayan bir araç sayfası,** içinde çalışılırken bile
  boşta kalma ayarıyla kapanır.
- **Kapanan bir pencerenin nedeni** 24 saat tutulur (bir sunucuda en çok
  2000) ve yalnız pencerenin açıldığı ağ adresinde söylenir; daha sonra ya
  da başka bir adresten kapanan bir pencere, girişinin bilinmediğini
  söyler.
- **Bir tarayıcıda aynı anda tek araç:** öbür aracı açmak ilk aracın
  penceresini kapatır.
- **Bir açılıştan sonraki ilk dakikalar:** panelin 1924 numaralı port adımı
  ilk olarak açılıştan yaklaşık üç dakika sonra çalışır ve sunucu meşgulken
  yaklaşık bir saat boyunca her beş dakikada bir yeniden dener. Sunucu o
  kadar uzun meşgul kalırsa adım panelin bir sonraki açılışını bekler ve bir
  müşterinin ya da bayinin Veritabanları sayfası, denetiminin birbirinden
  ayıramadığı iki nedeni yeniden sayar: sunucunun önündeki bir güvenlik
  duvarı ya da sertifika.
- **Sunucu sahibinin 1924 numaralı portu yeniden kapattığı yerde** bir
  müşterinin ya da bayinin Veritabanları sayfası, panel açıldıktan sonraki
  ilk dakikalarda araçlara kendiliğinden ulaşılacağını söyler; oysa panel o
  portu ikinci kez içeri almaz. Panelin adımı çalıştıktan sonra sayfa,
  sunucunun yöneticisinin portu Şu anki sorunlar'dan içeri aldığını söyler.
- **Boşta kalma nedeniyle kapanışın sözleri çoğu zaman görülmez.** Kapanışla
  karşılaşan ilk isteğe bu söylenir ve pencerenin girişi onunla birlikte
  kaldırılır; ardından gelen tıklama araçların panelden açıldığını söyleyen
  genel sayfayı okur. Aracı Veritabanları bölümünden yeniden açmak işi
  sürdürür.
- **PHP'si kendine ait bir PHP hizmetinde çalışan bir site** yalnız, böyle
  bir hizmeti kurmuş daha yeni bir CelikPanel sürümünü çalıştırmış ve sonra
  bu sürüme geri alınmış bir sunucuda bulunur. Bu sürümde böyle bir site
  sunulmayı sürdürür ve gösterilir, ama PHP'si
  [alpha.155 sürüm notlarında](RELEASE-NOTES-v0.1.0-alpha.155.tr.md)
  anlatıldığı gibi değiştirilemez; çıkış yolu ve hizmet gittikten sonraki
  iki eksik aynıdır.
- **Bir PHP sürümündeki güvenlik acil durumu** o sürümün sitelere ait PHP
  hizmetlerini de durdurur ama kilitlemez: acil durum sürerken sunucu
  yeniden başlarsa yeniden çalışırlar; acil durumun sonucu bunu söyler.
- **Daha yeni bir sürümün bir sitenin PHP'sini taşıma işi yarım kaldıysa**
  olduğu gibi korunur: bu sürüm onu ne bitirir ne de geri alır; o iş
  bitene kadar başka hiçbir site sınırlarının içine taşınmaz. Sitenin kartı
  ve Şu anki sorunlar bunu söyler.
- alpha.155'in açık listesi, bu sürümün kapatmadığı yerde açık kalır
  ([alpha.155 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.155.tr.md)).
  Araçların 1 MB'a kadar dosya aldığı ve Veritabanları sayfasının 1 MB
  dediği sınırının yerini yukarıda anlatılanlar alır.

## Laboratuvarda denenenler

Laboratuvar denetimi bitti: iki deneme sunucusunda, bir Debian 13 ve bir
Ubuntu 24.04 sunucusunda, 2 Aralık 2026'da yaklaşık 18:15 ile 19:50 UTC
arasında ve yaklaşık 21:05 ile 22:30 UTC arasında iki tur. İlk tur iki
sunucuyu alpha.155'ten bu sürüme güncelledi; ikinci tur onları ilk turun bu
sürümden derlemesinden bu sürümün daha sonraki bir derlemesine, sonra bir
kez daha aynı programın iki derlemesi arasında güncelledi. Her sunucuda bir
yönetici, bir bayi ve bir müşteri giriş yapmıştı; her güncelleme panelin
kendi güncelleme sayfasından yapıldı. Aşağıdaki sayılar ölçülenlerdir;
laboratuvarın karşılaştıkları "Bilinen sınırlar"dadır.

- **Güncelleme** üç güncellemenin hepsinde, iki sunucuda da paneli düğmeye
  basıldıktan 68 ile 84 saniye sonra geri getirdi ve her sayfa bittiğini
  kendiliğinden söyledi. Hiçbir güncelleme kimsenin girişini kapatmadı:
  bayinin ve müşterinin açık sekmeleri devam etti (bir saattir
  kullanılmayan iki sekme daha sonra panelin 60 dakikalık boşta kalma
  ayarıyla, olması gerektiği gibi kapandı). Web sunucusu, PHP, sitelerin
  programları, MariaDB ve PostgreSQL ana süreçlerini ve başlama zamanlarını
  korudu.
- **Güncellemeden sonraki değişiklik** iki sunucuda da panelin açılışından
  üç dakika bir saniye sonra, nginx'in bir kez kesintisiz yeniden
  yüklenmesiyle yapıldı: ana süreci kaldı, çalışan süreçleri bir kez
  yenilendi. Dışarıdan bir okuyucu her sunucunun barındırılan bir sitesini
  yaklaşık dört saniyede bir sordu ve güncelleme, değişiklik ve ardından
  araçlarla yapılan işler boyunca her site için 721 yanıtın hepsini aldı.
  Şu anki sorunlar araçlar için hiçbir satır göstermedi. Anahtar dosyası
  0640, sahibi root, grubu `celikpanel` idi; araçların dosyası 0600, sahibi
  root oldu (önceden 0644'tü).
- **Diğer her hesap geri çevrilir.** Bir sitenin kendi hesabıyla, bir PHP
  sitesinden, bir sitenin zamanlanmış görevinden ve bir sitenin kendi
  sınırları içinde çalışan bir programdan araçların yerel web sunucusuna
  gönderilen her istek, anahtarsız ya da uydurma bir anahtarla, ister
  phpMyAdmin'e, ister phpPgAdmin'e, bir aracın sabit dosyasına ya da
  CelikPanel'in PHP denetimine olsun, kısa reddi aldı. Bir sitenin hesabı
  ne anahtar dosyasını ne de araçların dosyasını okuyabildi; nginx de ona
  yapılandırmasını göstermeyi reddetti. Anahtar sunucunun hiçbir
  günlüğünde, hiçbir sürecin argümanlarında ya da ortamında ve tarayıcının
  araçlardan aldığı 240 yanıtın hiçbirinde yoktu; bir aracın kendi PHP'si
  onu görmedi.
- **Değişiklikten sonra araçlar.** Bir müşteri Veritabanları'ndan iki
  sunucuda phpMyAdmin'i, Debian 13'te phpPgAdmin'i araca ikinci kez giriş
  yapmadan açtı ve her birinde bir sorgu çalıştırdı. Anahtar değiştiğinde
  açık olan bir pencere sonraki sayfasını olağan biçimde gösterdi.
- **Dosyalar ve uzun işler:** 1,5 MB'lık bir dosya phpMyAdmin'de içe
  aktarıldı (6546 sorgu); bir sorgu için 125 saniye bekleyen bir içe
  aktarma zaman aşımı olmadan bitti; iki dakika süren bir dışa aktarma
  indirildi. 5 MB'lık bir dosya phpMyAdmin'in PHP sınırı hakkındaki kendi
  sözlerini aldı; 20 MB'lık bir dosya panelin kendi sayfasını İngilizce ve
  Türkçe aldı ve hiçbir şey içe aktarılmadı. Sunucunun sahibi bütün web
  sunucusu için `client_max_body_size 100m` ayarladığında araçların dosyası
  kendi 8 MB satırını bıraktı ve 20 MB'lık bir dosya phpMyAdmin'e ulaştı;
  phpMyAdmin kendi sözleriyle yanıt verdi.
- **Araçlarda sonraki değişiklikler:** Ubuntu sunucusunun tek aracı
  kaldırılıp yeniden kurulduğunda dosya hemen yeni bir anahtarı isteyen
  biçimde yazıldı; CelikPanel'in araçların sunucusu için adımı yeniden
  çalışıp daha büyük dosya değerlerini ekleyene kadar 1,5 MB'lık bir dosya
  panelin kendi sayfasını aldı (bkz. "Bilinen sınırlar"), sonra içe
  aktarıldı. Bir aracın PHP sürümünü yeniden seçmek hiçbir şey yazmadı ve
  hiçbir şeyi yeniden yüklemedi. Her sunucu yeniden başlatıldıktan sonra
  hiçbir şey yazılmadı ya da yeniden yüklenmedi ve araçlar açıldı.
- **Değişikliğin zaten çalıştığı bir sunucuyu güncellemek** (iki sunucuda
  ikişer kez) araçların düzeninden hiçbir şey yazmadı ve hiçbir şeyi
  yeniden yüklemedi; ne güncelleme sırasında ne de panelin ondan sonraki
  adımında: dosyalar zamanlarını korudu, anahtar aynı kaldı, nginx'in
  süreçleri kaldı. Dışarıdaki okuyucu bu güncellemelerin ilki boyunca her
  site için 113 yanıtın hepsini aldı. Şu anki sorunlar araçlar için hiçbir
  satır göstermedi.
- **Sunucunun sahibinin değiştirdiği araç dosyası** (Debian 13):
  - bir yorum satırı eklendiğinde Şu anki sorunlar yukarıda alıntılanan
    uyarıyı gösterdi, hiçbir şey yazılmadı ya da yeniden yüklenmedi, bir
    sitenin hesabı yine geri çevrildi ve araçlar panelden açıldı;
  - anahtar denetimi dosyadan çıkarıldığında bir sitenin hesabı, dosyanın
    belirlediği gibi, phpMyAdmin'in sayfasına ulaştı ve araçlar panelden
    anahtarsız açıldı;
  - dosyada başka bir anahtar olduğunda araçlar açılmadı, pencere panelin
    "henüz anlaşmıyor" sayfasını gösterdi ve araca hiçbir şey gönderilmedi
    (bkz. "Bilinen sınırlar").

  Dosyayı silmek, her aracın PHP sürümünü yeniden seçmek ve Tekrar dene'ye
  basmak yaklaşık bir dakikada yeni bir anahtarla CelikPanel'in kendi
  biçimini verdi; uyarı panelin açık ana sayfasından, sayfa yenilenmeden
  kalktı. CelikPanel'in kendi biçiminde, başka hiçbir şey değişmeden
  anahtarın bir karakteri değiştirildiğinde "henüz anlaşmıyor" sayfası
  geldi; Tekrar dene CelikPanel'in biçimini geri koydu.
- **Anahtar dosyası:** başkalarının okuyabileceği hale getirildiğinde (kip
  0644) "Veritabanı araçlarının anahtar dosyası kullanılamıyor" satırı
  geldi ve hiçbir şey yazılmadı; silinip Tekrar dene'ye basıldığında yeni
  bir anahtar ve bir kesintisiz yeniden yükleme geldi, araçlar panel
  yeniden başlatılmadan açıldı. `/etc/celikpanel` salt okunurken satır
  "CelikPanel veritabanı araçlarının anahtar dosyasını yazamadı" idi ve
  hiçbir şey yeniden yüklenmedi; klasör yeniden yazılabilir yapılıp Tekrar
  dene'ye basıldığında değişiklik yapıldı.
- **Başka bir dosya yüzünden yapılandırmasını reddeden nginx** (sahibe ait
  bir dosyada bozuk bir satır): Tekrar dene nginx'in ilk satırıyla birlikte
  "nginx yapılandırmasını reddediyor; veritabanı araçlarının sunucusu
  değiştirilmedi" satırını verdi ve hiçbir şey yazılmadı ya da yeniden
  yüklenmedi; o dosya kaldırılınca Tekrar dene araçların yerel sunucusunu
  yalnız paneli yanıtlar buldu ve satır gitti.
- **nginx durmuşken araçların adresinde başka bir program:** aracın
  penceresi yukarıda alıntılanan panel sayfasını İngilizce ve Türkçe
  gösterdi ve program hiçbir şey almadı (günlüğü boş kaldı). nginx o
  program dinlerken açılamadı; program durdurulduktan sonra da başarısız
  açılışın geride bıraktığı bir dosya silinene kadar açılamadı (bkz.
  "Bilinen sınırlar"); nginx çalışmadığı sürece sunucunun siteleri yanıt
  vermedi.
- **Araç dosyasında sahibin yorum satırı varken panelin yeniden
  başlatılması:** açılıştan yaklaşık üç buçuk dakika sonra nginx iki kez
  kesintisiz yeniden yüklendi, ana süreci kaldı, dışarıdaki okuyucu hiçbir
  yanıt kaybetmedi ve araçlar açıldı; Şu anki sorunlar o zaman o dosya için
  doğru olmayan iki satır gösterdi (bkz. "Bilinen sınırlar").
- **nginx'in henüz yüklemediği güncel CelikPanel dosyası:** Tekrar dene
  nginx'i bir kez yeniden yükledi, ardından bir sitenin hesabı yine geri
  çevrildi; ilk yanıtın ne dediği "Bilinen sınırlar"dadır.
- **Başarısız olması sağlanan bir güncelleme** (Ubuntu 24.04,
  alpha.155'ten): sunucu kendiliğinden alpha.155'e döndü, bu sürümün
  değişikliğinden hiçbir şey kalmadı (anahtar dosyası yok, araçların
  dosyasına dokunulmamış) ve güncelleme sayfası bunu söyledi.
- **Laboratuvarda denenmeyenler:** alpha.155'i elle geri getirmek (bu notlar
  bunun için bir yol vermez); sahibe ait bir araç dosyası dururken saatlik
  denetim (satırları beklenmedi); Şu anki sorunlar'da "Veritabanı
  araçlarının yerel sunucusu henüz yalnız paneli yanıtlamıyor" satırı
  (durumu yalnız birkaç saniye sürdü); bir aracı başka bir PHP sürümüne
  taşımak (her sunucuda tek bir PHP-FPM sürümü vardı); Bileşenler'deki
  araç denetiminin sözleri (hiçbir durumda gösterilmedi).

## Kanıt

Şema değişikliği yok: `internal/db/migrations/` altında hiçbir dosya
değişmez; düzen 81 olarak kalır. Yeni ayar satırı yok. Sunucuda anahtar
dosyası yenidir ve araçların web sunucusu dosyası yeni biçimini alır;
ikisini de güncelleme yazmaz. Sayfanın ilk yükleme yolu değişmedi:
361 KiB tavanının 357.78 KiB'ı, sıkıştırılmış olarak 112 KiB tavanının
111.03 KiB'ı. Yeni bir ekran parçası, `dbtoolsServer` (yukarıdaki Şu anki
sorunlar satırları), bütçesi 8 KiB (sıkıştırılmış 3 KiB); İngilizcede
4.66 KiB (sıkıştırılmış 1.31 KiB), Türkçede 5.20 KiB (sıkıştırılmış
1.51 KiB) ölçülür.

Bölüme göre testler:

- Anahtar ve araçların dosyasının yeni biçimi:
  `TestDBToolsKeyedFormShape`, `TestDBToolsKeyedFileIsRootOnlyOverAnEarlierFile`,
  `TestWriteForceModeOverAnExistingFile`, `TestDBToolsFirstInstallIsKeyed`,
  `TestDBToolsNextFormKeepsTheFilesForm`,
  `TestDBToolsLimitsOnlyWhereTheOwnerSetNone`,
  `TestDBToolsLimitsTrustOnlyWhatIsOnDisk`; yardımcının araçları kendi
  denetimi: `TestDBToolsProbeSendsTheServedKey`,
  `TestDBToolsProbeSendsNoKeyToAnOwnersFile`,
  `TestDBToolsProbeFollowsNoRedirect`,
  `TestDBToolsServerRefusesKeylessAsksThroughTheCheckedDial`.
- Bir açılıştan sonraki adım ve Tekrar dene:
  `TestDBToolsServerStepKeysCelikPanelsForm`,
  `TestDBToolsServerStepCurrentMeansLoaded`,
  `TestDBToolsServerStepKeyLivesOnlyWithItsKeyedForm`,
  `TestDBToolsServerStepOwnersFileHasOneState`,
  `TestDBToolsServerStepRefusalsPutBack`,
  `TestDBToolsServerStepRealWriterWritesOnce`,
  `TestDBToolsServerReadChangesNothing`, `TestDBToolsOwnerKeyedStateIsGone`,
  `TestDBToolsServerProblemLines`, `TestDBToolsServerStateMerges`; Şu anki
  sorunlar satırlarının İngilizce ve Türkçe web testleri.
- Panelin tarafı: `TestDBToolsDoorSendsNoKeyToAServerThatDoesNotAsk`,
  `TestDBToolsDoorLearnsTheKeyAndAReplacedOne`,
  `TestDBToolsDoorStopsTheKeyWithoutTheMark`,
  `TestDBToolsDoorReadsTheKeyFileAgainAfterAReKeying`,
  `TestDBToolsDoorNeverSendsTheKeyForTheMarkAlone`,
  `TestDBToolsDoorRefusalIsItsOwnPage`,
  `TestDBToolsDoorNeverForwardsABrowsersKeyHeader`,
  `TestDBToolsDoorStripsTheMarkOutward`.
- Yalnız sunucunun kendi web sunucusu: `TestListenersWhereALoopbackConnectionLands`,
  `TestDBToolsDoorForwardsOnlyToTheServersOwnNginx`,
  `TestDBToolsDoorChecksTheListenerBeforeEveryNewConnection`,
  `TestDBToolsDoorListenerCheckKeepsNoAnswer`,
  `TestDBToolsDoorKeepsConnectionsForParallelRequests`.
- Her olay sırası: `TestDBToolsOrderTheEarlierReleaseAfterTheStep`,
  `TestDBToolsOrderTheLeftoverFileNeedsNothingOfCelikPanels`,
  `TestDBToolsOrderToolsChangedAfterTheStep`.
