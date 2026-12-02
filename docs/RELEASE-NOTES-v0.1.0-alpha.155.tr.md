# v0.1.0-alpha.155

[English](RELEASE-NOTES-v0.1.0-alpha.155.md)

> **Yayımlandı**, 2 Aralık 2026 (UTC): sürüm commit'i `1eddcbeeb`, GitHub ön sürümü 16:29:34Z, indirme portalı yaklaşık 16:33Z (dış denetim 27/27).

**Bir güvenlik sürümü: açık bir veritabanı aracı penceresi artık panel
girişini panelin boşta kalma ayarından uzun süre açık tutmaz.** Yalnız
kişinin aracın penceresindeki kendi tıklamaları, tuşları, kaydırmaları ve
dokunuşları ile kişinin açtığı bir araç sayfası kullanım sayılır. Kapanan
bir araç penceresi tek nedeni söyler; aracın sayfaları ve Veritabanları
sayfası olanı, kişinin bulunduğu yerde söyler. Yanında, kimsenin gördüğü
hiçbir şeyi değiştirmeyen bir hazırlık adımı gelir: panel, PHP'si kendine
ait bir PHP hizmetinde çalışan bir siteyi okuyabilir. Başka bir şey
eklenmedi. Panelin veritabanı düzeni değişmez. **Kurulu panelleri yalnız
sahibi, panelin kendi güncelleme ekranından günceller.**

## alpha.154'ten güncelleme

1. Panelin kendi güncelleme ekranından, eskisi gibi güncelleyin.
2. **Panelin veritabanı düzeni değişmez** (şema 81 olarak kalır). Yeni panel
   açılmadan önce başarısız olan bir güncelleme kendiliğinden alpha.154'e
   döner. Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.154'e
   dönmek" bölümüne bakın.
3. **Güncellemeden önce yapılacak bir şey yok.** Kimsenin girişi kapanmaz;
   bir müşterinin hiçbir şeyi yeniden başlatılmaz, yeniden yüklenmez ya da
   kesintiye uğramaz. Güncelleme sırasında açık olan bir veritabanı aracı
   penceresi her güncellemede olduğu gibi kapanır; Aç'a bir kez basmak işi
   sürdürür.

## Bu sürüm ne getirir

- **Boşta kalma ayarı açık bir araç penceresine karşı da işler.**
  alpha.153'ten beri bir veritabanı aracının gönderdiği her form ya da sorgu
  panel girişinin kullanımı sayılıyordu; phpMyAdmin ise bu tür istekleri
  gösterdiği her sayfa için ve kendiliğinden yenilenecek biçimde ayarlanmış
  sayfalar için kendisi gönderir: açık bir phpMyAdmin penceresi panel
  girişini boşta kalma ayarından uzun süre açık tutuyordu. Artık bir aracın
  kendiliğinden gönderdiği hiçbir şey sayılmaz. Sayılan, kişinin aracın
  penceresindeki kendi tıklaması, tuşu, kaydırması ya da dokunuşudur
  (dakikada en çok bir kez bildirilir) ve kişinin açtığı bir araç
  sayfasıdır. Açık bırakılan bir araç penceresi panelin boşta kalma
  ayarıyla kapanır.
- **Kapanan bir araç penceresi tek nedeni söyler.** Şimdiye kadar sayfası
  aynı anda üç olası neden sayıyordu; çoğu zaman hiçbiri gerçekleşen neden
  değildi. Artık hangisi olduğunu söyler: panelden çıkış yaptınız; "Farklı
  giriş yap"; "Hesabıma dön"; boşta kalma ayarının süresi boyunca hiçbir şey
  yapılmadı; panel yeniden başlatıldı; panelin tuttuğundan fazla araç
  penceresi açıldı; bu tarayıcıda öbür araç açıldı; pencere başka bir girişe
  ait; aracın kaldırılması başlatıldı ya da araç artık kurulu değil;
  pencerenin isteği panelin giriş çerezi olmadan geldi; ya da neden
  bilinmiyor. Neden yalnız, pencerenin açıldığı ağ adresindeki tarayıcıya
  söylenir.
- **Kaldırılan bir araç,** kaldırılması başladığı andan itibaren
  (Bileşenler, başka bir bileşenle birlikte kaldırma ya da güvenlik acil
  durumu) pencerelerini panelin kendi sayfasıyla kapatır. Bir kaldırma
  sırasında açık bir pencere web sunucusunun yalın "Not Found" sayfasıyla
  karşılaşabiliyordu.
- **Araçların aldığından büyük bir dosya,** web sunucusunun düz "413 Request
  Entity Too Large" sayfası yerine panelin kendi sayfasını alır; bu sayfa
  hiçbir şeyin içe aktarılmadığını ya da değişmediğini söyler ve panelin
  kendi İçe aktar düğmesini gösterir.
- **Bir açılıştan sonraki ilk dakikalar.** Bir müşterinin ya da bayinin
  Veritabanları sayfası artık, sunucunun önündeki bir güvenlik duvarını ya
  da sertifikayı anmak yerine, araçlara birkaç dakika içinde, CelikPanel'in
  güvenlik duvarı portlarını kendiliğinden içeri aldığında ulaşılacağını
  söyler. O adım portu içeri almamaya karar verdiyse ya da başarısız
  olduysa, sunucunun yöneticisinin portu Şu anki sorunlar'dan içeri
  aldığını söyler.
- **Bir tarayıcıda aynı anda tek araç,** iki araç da kuruluysa Aç
  düğmelerinin yanında söylenir; öbür araç açıldığı için kapanan bir
  pencere de bunu söyler.
- **PHP'si kendine ait bir hizmette çalışan siteler için bir hazırlık
  adımı.** Panel ve sunucudaki yardımcısı, PHP'si kendine ait bir PHP
  hizmetinde çalışan bir siteyi okuyabilir, gösterebilir ve sunmayı
  sürdürebilir; bu yalnız, böyle bir hizmeti kurmuş daha yeni bir sürümden
  bu sürüme geri alınmış bir sunucuda önem taşır. Bu sürüm böyle bir hizmet
  kurmaz; böyle bir sitesi olmayan bir sunucuda kimsenin gördüğü hiçbir şey
  değişmez.

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

- **Güncellemeden önce yapılacak bir şey yok.** Sunucunun hiçbir ayarı,
  portu ya da dosyası değişmez.
- **Hangi sürümlerden.** alpha.154'teki bir sunucu eskisi gibi güncellenir.
  Daha eski bir sürümdeki bir sunucu da doğrudan güncellenir; böyle bir
  güncellemenin girişlere ne yaptığı
  [alpha.154 sürüm notlarının](RELEASE-NOTES-v0.1.0-alpha.154.tr.md)
  "Güncellemeden önce" bölümünde anlatılır.
- **Bu sürüm alpha.153'ün "Bilinen sınırlar"ından hangilerini karşılar.**
  Açık bir phpMyAdmin penceresi artık panel girişini boşta kalma ayarından
  uzun süre açık tutmaz. Kapanan aracın sayfası üç neden yerine tek nedeni
  söyler. Araçların aldığından büyük bir dosya, web sunucusunun düz "413"
  sayfası yerine panelin kendi sayfasıyla yanıtlanır (sınırın kendisi
  kalır). Bir açılıştan sonraki ilk dakikalarda bir müşterinin ya da bayinin
  Veritabanları sayfası gerçek nedeni söyler. "Bir tarayıcıda aynı anda tek
  araç" kalır ve artık Aç düğmelerinin yanında söylenir.

## Güncellemeden sonra ne beklenir

- **Güncelleme hiçbir girişi kapatmaz ve bir müşterinin hiçbir şeyini
  yeniden başlatmaz, yeniden yüklemez ya da kesintiye uğratmaz:** hiçbir
  programı, zamanlanmış görevi, PHP havuzunu, web sunucusunu, veritabanı
  oturumunu. Güncelleme sürerken panel kullanılamaz; barındırılan siteler,
  posta, DNS ve veritabanları çalışmayı sürdürür. Güncelleme sayfası,
  eskisi gibi, sonuna kendiliğinden ulaşır.
- **Güncellemeden önce açık olan bir araç penceresi,** alpha.153'ten beri
  her güncellemede olduğu gibi panelin yeniden başlamasıyla kapanır.
  Bir sonraki tıklamada şunu gösterir: "Panel yeniden başlatıldı (bir
  güncelleme, sunucunun sahibi ya da sunucunun kendisi); bütün araç
  pencereleri kapandı. Aracı panelden yeniden açın; araç veritabanı
  girişini yeniden ister." Aç'a bir kez basmak işi sürdürür; araç
  veritabanının kullanıcı adını ve parolasını ister.
- **alpha.150'den beri her güncellemeden sonra olduğu gibi,** açılışından
  yaklaşık üç dakika sonra panel, barındırılan sitelerin bu sunucunun kendi
  465 ve 587 numaralı portlarına ulaşıp ulaşamayacağına yeniden karar verir;
  açılışından yaklaşık beş dakika sonra da hâlâ sınırlarının dışında olan
  sitelere bir kez daha bakar; sınırlarının içindeki bir siteye dokunulmaz.
  Panelin açılıştan sonraki 1924 numaralı port adımı
  [alpha.153 sürüm notlarında](RELEASE-NOTES-v0.1.0-alpha.153.tr.md)
  anlatıldığı gibi çalışır.
- **Bir aracın penceresinde panel girişinin kullanımı sayılan:** kişinin
  orada kendi tıklaması, tuşu, fare tekerleğiyle kaydırması ya da dokunuşu,
  panelin kendi sayfalarında olduğu gibi dakikada en çok bir kez; ve kişinin
  açtığı bir araç sayfası (basılan bir bağlantı ya da düğme, yazılan bir
  adres). **Sayılmayan:** aracın sayfasının kendiliğinden gönderdiği her
  şey, örneğin otomatik yenilemesi açık phpMyAdmin işlem listesi ya da onun
  arka plan istekleri; ve hiçbir şeye dokunmadan okumak. Boşta kalma
  ayarından uzun süre yalnız okuyan bir kişinin girişi, panelin kendi
  sayfalarında olduğu gibi kapanır.
- **Kapanan bir araç penceresinin her neden için söyledikleri** (Türkçe;
  sayfa aynı sözleri İngilizce de söyler):
  - çıkış: "Panelden çıkış yaptınız; bu araç penceresi de kapandı. Panele
    giriş yapın, sonra aracı Veritabanları bölümünden yeniden açın."
  - "Farklı giriş yap": "Bu pencere kendi girişinize aitti; “Farklı giriş
    yap” kullandığınızda o giriş bir kenara alındı ve pencere kapatıldı.
    Aracı şu an çalıştığınız hesaptan açın ya da önce kendi hesabınıza
    dönün."
  - "Hesabıma dön": "Bu pencere “Hesabıma dön” ile ayrıldığınız hesabın
    içinde açılmıştı; kapatıldı. Aracı kendi hesabınızdan yeniden açın:
    Veritabanları, Aç."
  - boşta kalma ayarı: "Bu araç penceresinde {n} dakika (panelin boşta kalma
    süresi) hiçbir şey yapılmadı; kapatıldı. Aracı panelden yeniden açın:
    Veritabanları, Aç." Bu sözler çoğu zaman görülmez: "Bilinen
    sınırlar"a bakın.
  - panelin yeniden başlaması: yukarıdaki sözler.
  - panelin tuttuğundan fazla pencere: "Bu girişte panelin tuttuğundan (beş)
    fazla araç penceresi açıldı; en uzun süredir kullanılmayan bu pencere
    kapatıldı. Aracı panelden yeniden açın."
  - öbür aracın açılması: "Bu tarayıcıda öteki veritabanı aracı açıldığı
    için bu pencere kapatıldı; bir tarayıcıda aynı anda tek araç açık olur.
    Bu aracı panelden yeniden açın: Veritabanları, Aç."
  - başka bir girişin penceresi: "Bu pencerenin araca girişi bu
    tarayıcınınkine değil, panele yapılmış başka bir girişe ait;
    kullanılmadı. Aracı panelden yeniden açın: Veritabanları, Aç."
  - aracın kaldırılması: "Bu aracın kaldırılması bu sunucuda başlatıldı;
    penceresi kapatıldı. Araç Veritabanları bölümünden hâlâ açılıyorsa oradan
    yeniden açın; açılmıyorsa sunucu yöneticisi onu Bileşenler'de yeniden
    kurabilir." Kaldırma sürerken Aç'a basmak aracın kaldırılmakta olduğunu
    söyler.
  - artık kurulu olmayan araç: "Bu araç artık bu sunucuda kurulu değil;
    penceresi kapatıldı. Gerekirse sunucu yöneticisi onu Bileşenler'de
    yeniden kurar."
  - pencerenin isteğinde panelin çerezi yok: "Bu pencerenin isteği panelin
    giriş çerezi olmadan geldi; bu araç penceresi kapatıldı. Panele
    girişiniz sürüyorsa aracı Veritabanları bölümünden yeniden açın;
    sürmüyorsa önce panele giriş yapın."
  - panel girişinin başka biçimde bitmesi (parola ya da iki adımlı giriş
    değişikliği, girişin 24 saatlik sonu): "Panele girişiniz sona erdi; araç
    da kapandı. Panele giriş yapın, sonra aracı Veritabanları bölümünden
    yeniden açın."
  - panelin bilmediği bir neden: "Bu pencerenin araca girişi panelce
    bilinmiyor; kullanılmadı. Aracı panelden yeniden açın: Veritabanları,
    Aç."
- **Başka bir ağ adresinden** açık bir araç penceresine yalnız, tarayıcının
  sunucuya artık araç açıldığındakinden başka bir ağ adresinden ulaştığı
  söylenir; böyle bir istek hiçbir şeyi kapatmaz ve hiçbir şeyi
  değiştirmez.
- **Getirme üst verisi (fetch metadata) göndermeyen bir tarayıcının**
  (eski ya da alışılmadık bir tarayıcı) girişi, içinde bir araçta
  çalışılırken bile boşta kalma ayarından sonra kapanır: araçların portunda
  gönderdiği hiçbir şey kullanım sayılmaz.
- **Bir tarayıcıda aynı anda tek araç.** İki araç da kuruluysa
  Veritabanları sayfası şunu söyler: "Bir tarayıcıda aynı anda tek araç açık
  olur: phpMyAdmin’i açmak açık bir phpPgAdmin penceresini kapatır, tersi de
  öyle."
- **Bir açılıştan sonraki ilk dakikalar.** CelikPanel'in 1924 numaralı port
  için güvenlik duvarı adımı hâlâ sürerken ve port tarayıcıdan yanıt
  vermezken bir müşteri ya da bayi şunu okur: "Veritabanı araçlarına panel
  başladıktan birkaç dakika sonra ulaşılır: CelikPanel’in güvenlik duvarı o
  zaman portlarını kendiliğinden içeri alır. Kimsenin bir şey yapması
  gerekmiyor; birkaç dakika sonra Aç’a yeniden basın." O adım portu içeri
  almamaya karar verdiyse ya da başarısız olduysa (CelikPanel'in güvenlik
  duvarında başka değişiklikler var, port bir kez içeri alınıp sonra
  kapatıldı, panel açılışı kaydedemedi ya da güvenlik duvarı güncellemesi
  başarısız oldu): "Veritabanı araçlarına henüz ulaşılamıyor: sunucunun
  güvenlik duvarı portlarını içeri almıyor. Sunucunun yöneticisi portu Şu
  anki sorunlar’dan içeri alır." Yöneticinin CelikPanel'in güvenlik duvarı
  hakkındaki kendi satırı değişmez. 1924 numaralı portun zaten içeri
  alındığı bir sunucuda bu satırların hiçbiri görünmez.
- **Araçların aldığından büyük bir dosya:** "Bu sayfanın gönderdiği veri bu
  sunucunun veritabanı araçlarının aldığından büyük; hiçbir şey içe
  aktarılmadı ya da değişmedi. Daha büyük bir dosyayı panelin kendi İçe
  aktar düğmesiyle aktarın: Veritabanları, veritabanı, İçe aktar. Büyük
  dosyaları parça parça alır." Sınır araçların kendi web sunucusununkidir:
  sunucunun sahibi daha büyüğünü ayarlamadıysa 1 MB; panel kendi sınırını
  eklemez. Tarayıcının tamamlanmadan durdurduğu bir yükleme, hiçbir şeyin
  içe aktarılmadığını söyleyen kendine ait bir sayfa alır.
- **PHP'si kendine ait bir hizmette çalışan siteler.** Hiçbir sitenin
  PHP'sinin kendine ait bir hizmette çalışmadığı bir sunucuda kimsenin
  gördüğü hiçbir şey değişmez.

## Bu sürüm neye karşı korumaz

- **Bir aracın kendi sayfasındaki bir betik** (bir araçtaki bir hata)
  etkinliği kendisi bildirebilir ve böylece o pencere açık kaldıkça kendi
  kişisinin panel girişini ve araç penceresini açık tutabilir. O kişi
  olarak araç içinde zaten işlem yapabilir. Panelde işlem yapamaz.
- **Panelin kendi ana makine adındaki bir web sitesi ya da hizmet** bir
  tarayıcıya bir araç için etkinlik bildirtemez. Panelin çerezi ile
  araçların çerezi birlikte elindeyse, kişinin kendi ağ adresinden, bir
  sunucudan etkinlik bildirebilir ve böylece kişinin oradaki açık aracına
  ulaşırken bu girişleri açık tutabilir. Başka herhangi bir adresten ona
  yalnız adresin aracın açıldığı adres olmadığı söylenir ve hiçbir şey
  değişmez.
- **Etkinlik betiği almayan bir araç sayfası** daha az sayılır, asla daha
  çok değil: kişinin o penceredeki tıklamaları ve tuşları girişi açık
  tutmaz; yalnız kişinin orada açtığı bir araç sayfası tutar. Bu, sayfanın
  başlık bölümü ilk 256 KiB içinde bitmediğinde, panel başlık bölümünün
  nerede bittiğinden emin olmadığında (alışılmadık biçimlendirme), yanıt
  bir indirme olduğunda, sıkıştırılmış olduğunda ya da bir web sayfası
  olmadığında ve sunucuda aynı anda 32 araç sayfası ya da aynı ağ adresinden
  4 tanesi okunurken olur. O 4 yer, panele o adresten ulaşan herkes
  arasında paylaşılır (IPv6 için aynı /64 ağı). Yanıtlarını okumayan bir
  istemci, ona gönderim başarısız olana kadar yerlerini tutar; bu yüzden her
  biri kendi araç girişine sahip birkaç böyle adres bir süre bütün yerleri
  alabilir; sayfalar o zaman betik olmadan gelir.
- **alpha.154 notlarının "Bu sürüm neye karşı korumaz" bölümündeki maddeler
  olduğu gibi kalır:** panelin kendi ana makine adındaki bir web sitesi ya da
  hizmet kişinin girişini kapatabilir, tarayıcıya bir sonraki isteğin
  reddedilmesine yol açan bir çerez koyabilir, kişinin açık bir veritabanı
  aracına kişinin kendi ağ adresinden ulaşabilir ve alpha.152'den önceki
  bir sürümden doğrudan güncellemeden sonraki bir saat boyunca çerezi tek
  başına kullanabilir; panelin kendi sayfalarında çalışan bir betik kişi
  yerine işlem yapabilir; ve alpha.153'ün maddeleri: bir aracın kendi
  sayfalarındaki bir hata, araçların sunucudaki yerel sunucusu, aynı sitenin
  başka bir adresindeki bir sayfa ve getirme üst verisi başlıkları
  göndermeyen bir tarayıcı
  ([alpha.154 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.154.tr.md)).

  Bu ana makine adı yalnız panel için kullanılmalıdır.

## alpha.154'e dönmek

- **Başarısız olan bir güncelleme kendiliğinden alpha.154'e döner** ve bu
  sürümden geride hiçbir şey bırakmaz.
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel geri dönüş yolu sunmaz;
  sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi reddeder.
- **alpha.154'ü elle geri getirmeyin.** Yine de geri getirilirse araçları,
  bir aracın gönderdiği her form ya da sorguyu yeniden kullanım sayar; açık
  bir phpMyAdmin penceresi panel girişini yeniden boşta kalma ayarından uzun
  süre açık tutabilir ve kapanan bir araç penceresi yeniden üç neden sayar.
  Bu sürümün araç pencereleri yeniden açılmalıdır; açık bırakılmış bir araç
  sayfasındaki etkinlik betiği orada hiçbir şey yapmaz. Bu sürümün
  sakladığı hiçbir şeyin geri alınması gerekmez; bu sürüm PHP'si kendine
  ait bir hizmette çalışan hiçbir site kurmaz.

## Bilinen sınırlar

- **Bir aracın penceresinde hiçbir şeye dokunmadan boşta kalma ayarından
  uzun süre yalnız okuyan** birinin girişi, panelin kendi sayfalarında
  olduğu gibi kapanır.
- **Getirme üst verisi göndermeyen bir tarayıcının** girişi, içinde bir
  araçta çalışılırken bile boşta kalma ayarından sonra kapanır.
- **Etkinlik betiği almayan bir araç sayfası** ("Bu sürüm neye karşı
  korumaz" bölümüne bakın), içinde çalışılırken bile boşta kalma ayarıyla
  kapanır.
- **Kapanan bir pencerenin nedeni** 24 saat tutulur (bir sunucuda en çok
  2000) ve yalnız pencerenin açıldığı ağ adresinde söylenir; daha sonra ya
  da başka bir adresten kapanan bir pencere, girişinin bilinmediğini
  söyler.
- **Araçlar, kendi web sunucularının sınırına kadar dosya alır:** sunucunun
  sahibi daha büyüğünü ayarlamadıysa 1 MB; Veritabanları sayfası 1 MB der.
  Daha büyük dosyalar panelin kendi İçe aktar düğmesinden geçer.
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
  portu ikinci kez içeri almaz. Panelin adımı çalıştıktan sonra
  (laboratuvarda açılıştan sekiz buçuk dakika sonra) sayfa, sunucunun
  yöneticisinin portu Şu anki sorunlar'dan içeri aldığını söyler.
- **Boşta kalma nedeniyle kapanışın sözleri çoğu zaman görülmez.** Kapanışla
  karşılaşan ilk isteğe bu söylenir ve pencerenin girişi onunla birlikte
  kaldırılır. Bu istek çoğunlukla aracın sayfasının kendiliğinden gönderdiği
  bir istek ya da kişinin kendi basışının bildirimidir; ardından gelen
  tıklama araçların panelden açıldığını söyleyen genel sayfayı okur. Aracı
  Veritabanları bölümünden yeniden açmak işi sürdürür.
- **PHP'si kendine ait bir PHP hizmetinde çalışan bir site** yalnız, böyle
  bir hizmeti kurmuş daha yeni bir CelikPanel sürümünü çalıştırmış ve sonra
  bu sürüme geri alınmış bir sunucuda bulunur. Bu sürümde böyle bir site
  sunulmayı sürdürür ve gösterilir, ama PHP'si değiştirilemez: PHP
  havuzundaki, PHP ayarlarındaki ya da PHP sürümündeki her değişiklik ve
  sitenin silinmesi, hiçbir şey yazılmadan önce, nedeniyle reddedilir.
  Sunucunun yöneticisi hizmetin adını, iki dosyasını ve onu durdurup
  kaldıran komutları okur. Çıkış yolu: hizmeti kuran sürümü yeniden kurmak
  ya da o hizmeti sunucuda durdurup kaldırmak; hizmet gidince sitenin PHP
  sürümünü PHP ayarları sayfasında yeniden seçmek siteye bu sürümün kendi
  PHP havuzunu verir ve site herhangi bir site gibi silinebilir. O zamana
  kadar böyle bir sitenin PHP'sindeki bir değişiklik hangi panel ekranından
  gelirse gelsin reddedilir. Hizmet gittikten sonra iki şey olması gerektiği
  gibi değildir: sitenin havuz sayfası yalnız havuz yapılandırmasının
  kullanılamadığını söyler, nedenini söylemez; PHP ayarları sayfası da
  sitenin zaten sahip olduğu sürümün yeniden seçilmesine izin vermez; bu
  yüzden tek PHP sürümü olan bir sunucuda önce Bileşenler'den başka bir
  sürüm kurulur, sonra o seçilir.
- **Bir PHP sürümündeki güvenlik acil durumu** o sürümün sitelere ait PHP
  hizmetlerini de durdurur ama kilitlemez: acil durum sürerken sunucu
  yeniden başlarsa yeniden çalışırlar; acil durumun sonucu bunu söyler.
- **Daha yeni bir sürümün bir sitenin PHP'sini taşıma işi yarım kaldıysa**
  olduğu gibi korunur: bu sürüm onu ne bitirir ne de geri alır; o iş
  bitene kadar başka hiçbir site sınırlarının içine taşınmaz. Sitenin kartı
  ve Şu anki sorunlar bunu söyler.
- alpha.154'ün açık listesi, bu sürümün kapatmadığı yerde açık kalır
  ([alpha.154 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.154.tr.md)).
  alpha.153'ün, açık bir phpMyAdmin penceresinin panel girişini boşta kalma
  ayarından uzun süre açık tuttuğunu ve kapanan aracın sayfasının üç neden
  saydığını söyleyen bilinen sınırları bu sürümle kapanır; araçların
  aldığından büyük bir dosya için web sunucusunun düz "413" sayfası da
  kapanır.

## Laboratuvarda denenenler

Laboratuvar denetimi bitti: iki deneme sunucusunda, bir Debian 13 ve bir
Ubuntu 24.04 sunucusunda, 2 Aralık 2026'da yaklaşık 02:10 ile 04:10 UTC
arasında tek tur. İki sunucu da alpha.154 ile, bir yönetici, bir bayi ve bir
müşteri giriş yapmışken başladı ve panelin kendi güncelleme sayfasından
güncellendi. Tarayıcı Chromium'du. Aşağıdaki sayılar ölçülenlerdir;
laboratuvarın karşılaştıkları "Bilinen sınırlar"dadır.

- **Güncelleme** paneli iki sunucuda da düğmeye basıldıktan 76 saniye sonra
  geri getirdi ve her iki sayfa da bittiğini kendiliğinden söyledi. Kimsenin
  girişi kapanmadı: bayinin ve müşterinin açık sekmeleri devam etti.
  Dışarıdan bir okuyucu her sunucunun bir sitesini birkaç saniyede bir sordu
  ve hiçbir yanıt kaybetmedi. Web sunucusu, PHP, sitelerin programları,
  MariaDB ve PostgreSQL süreçlerini ve başlama zamanlarını korudu. Bu
  sürümün iki derlemesi arasındaki ikinci güncelleme iki sunucuda da
  kendiliğinden bitti ve kimsenin girişini kapatmadı; açık araç pencereleri
  panelin yeniden başlamasının sözlerini gösterdi ve Aç'a bir kez basmak işi
  sürdürdü.
- **Araçların sayfaları bozulmaz.** Bir müşteri iki sunucuda phpMyAdmin'i,
  Debian 13'te phpPgAdmin'i açtı ve her birinde bir sorgu çalıştırdı. Her
  araç sayfası ve phpPgAdmin'in her çerçevesi, panelin tek betik satırını
  bir kez, sayfanın başlık bölümünün sonunda taşıdı ve betik yüklendi;
  tarayıcının konsolu engellenen içerik ya da betik hatası göstermedi.
  Adında Türkçe büyük harfler olan bir veritabanı ve bir tablo, yeniden
  yüklemede ve yeni sekmede de bütün olarak açıldı; aynı sayfanın sunucunun
  kendisinden alınan haliyle karşılaştırıldığında yalnız o tek satır ve
  phpMyAdmin'in oturuma özgü kendi değerleri farklıydı.
- **15 dakikalık boşta kalma ayarı:** otomatik yenilemede bırakılan ve
  dokunulmayan bir phpMyAdmin işlem listesi, iki denemede de son gerçek
  hareketten 14–15 dakika sonra kapandı. phpMyAdmin'de yalnız tıklayıp
  kaydıran bir okuyucu, yalnız sorgu kutusuna yazan biri ve phpPgAdmin'in
  çerçevelerinde tıklayan biri denemenin 20 dakikası boyunca girişli kaldı.
- **Kapanan bir pencerenin söyledikleri:** çıkış, "Farklı giriş yap",
  "Hesabıma dön", boşta kalma nedeniyle kapanış, panelin yeniden başlaması,
  öbür aracın açılması, aracın kaldırılması ve panelin çerezi olmadan gelen
  bir istek, bu notlarda alıntılanan sözleri Türkçe ve İngilizce verdi.
  Başka bir ağ adresinden pencereye yalnız adresin açıldığı adres olmadığı
  söylendi ve kişinin penceresi çalışmayı sürdürdü.
- **Kaldırılan bir araç:** müşterinin kaldırma başladıktan beş saniye
  sonraki tıklaması panelin kendi sayfasını gösterdi, hiçbir zaman web
  sunucusunun "Not Found" sayfasını değil; Aç, aracın kaldırılmakta olduğunu
  söyledi; araç yeniden kurulunca açıldı.
- **Dosyalar:** phpMyAdmin'e gönderilen 1,5 MB'lık bir dosya panelin kendi
  sayfasını aldı ve hiçbir şey içe aktarılmadı; 0,5 MB'lık bir dosya içe
  aktarıldı. Sunucu sahibi araçların web sunucusunu 8 MB alacak biçimde
  ayarladığında 1,5 MB'lık dosya içe aktarıldı.
- **Bir açılıştan sonraki ilk dakikalar:** bir sunucunun kopyasında portun
  açılış kaydı kaldırıldığında bir müşterinin Veritabanları sayfası,
  araçlara panel başladıktan birkaç dakika sonra ulaşılacağını söyledi;
  panel portu açılışından sekiz buçuk dakika sonra kendiliğinden içeri aldı
  ve araç açıldı. Port sunucu sahibi tarafından yeniden kapatıldığında
  sayfa, adımdan sonra, yöneticinin portu Şu anki sorunlar'dan içeri
  aldığını söyledi ve oradaki tek basış portu açtı.
- **Başka yerden bildirilen etkinlik:** bu tur için panelin kendi ana makine
  adında kurulan bir web sitesindeki betik reddedildi ve hiçbir şeyi
  değiştirmedi; başka bir ağ adresinden gelen iki çereze yalnız adres
  söylendi; kişinin kendi adresinden gelen bildirim, bu notların söylediği
  gibi, sayıldı. Aynı anda gönderilen on bir bildirim: dokuzu sayıldı, ikisi
  reddedildi (o dakikada biri zaten sayılmıştı), bir dakika sonra biri
  yeniden sayıldı. Başka yerden gelen on reddedilmiş bildirim kişinin kendi
  hakkını tüketmedi.
- **PHP'si kendine ait bir hizmette çalışıyormuş gibi görünecek biçimde elle
  hazırlanan bir site** (bir sunucunun atılan bir kopyasında): sayfaları
  okundu; bir ayar kaydı, bir PHP sürümü seçimi ve silinmesi nedeniyle
  reddedildi; yönetici hizmetin adını, dosyalarını ve komutları, bir müşteri
  yalın cümleyi okudu. Hizmet o komutlarla kaldırıldığında sürüm seçimi
  siteye bu sürümün PHP havuzunu verdi ve site yeniden PHP sundu; böyle
  ikinci bir site silindi. Böyle bir sitenin bulunmadığı sunucuların
  kendisinde PHP ekranları tam olarak alpha.154'teki gibi yanıt verdi; bir
  PHP ayarı değiştirilip geri alındı.
- **Başarısız olması sağlanan bir güncelleme** (Debian 13, alpha.154'ten):
  sunucu kendiliğinden alpha.154'e döndü ve sayfa bunu söyledi.
- **Laboratuvarda denenmeyenler:** PHP'si gerçekten kendine ait bir hizmette
  çalışan bir site (böyle bir hizmeti kuran bir sürüm yok); başlamadan önce
  reddedilen bir kaldırma; Veritabanları sayfasının "kaldırılıyor"
  cümlesinin Türkçesi; otomatik yenilemesi boşta kalma nedeniyle kapanışla
  karşılaştığında phpMyAdmin'in kendi sayfasının ne gösterdiği; Chromium
  dışındaki tarayıcılar.

## Kanıt

Şema değişikliği yok: `internal/db/migrations/` altında hiçbir dosya
değişmez; düzen 81 olarak kalır. Yeni ayar satırı yok. Yazılan tek şey,
yukarıdaki iki kullanım türü için girişin son kullanımıdır
(`sessions.last_seen_at`); nedenlerin kaydı, kaldırma işareti ve sınırlar
panelin belleğinde durur. PHP'si kendine ait bir hizmette çalışan bir
siteye ait hiçbir şey yazılmaz: birim, yapılandırma, soket, kayıt ya da web
sunucusu yapılandırması yok. Panel ile yardımcısı arasına eklenen alanlar
eklemelidir; boş bir değer, daha önceki her istekte olduğu gibi ortak PHP
biçimidir. Sayfanın ilk yükleme yolu değişmez: 361 KiB tavanının 357.78
KiB'ı, sıkıştırılmış hâliyle 112 KiB tavanının yaklaşık 111.0 KiB'ı.
Kapının etkinlik betiği (`/.celikpanel/activity.js`) yalnız 1924 numaralı
portta sunulur ve panelin kendi sayfası onu hiçbir zaman yüklemez. Yeni bir
ekran parçası, `sitePHPOwn`: bütçesi 5 KiB (sıkıştırılmış 1.75 KiB); İngilizce
hâli 2.75 KiB (sıkıştırılmış 0.82 KiB), Türkçe hâli 3.05 KiB (sıkıştırılmış
0.92 KiB) ölçülür.

Parçalara göre testler:

- Kullanım sayılan: `TestDBToolsUseIsOnlyThePersonsNavigation`,
  `TestDBToolsActivityReportIsTheOnlyOtherUse`,
  `TestDBToolsToolPollingDoesNotKeepThePanelAwake`,
  `TestDBToolsActivityScriptIsTheDoorsConstantFile`,
  `TestDBToolsActivityPathsAreNotThePanels`,
  `TestDBToolsActivityTagIsAConstant`,
  `TestDBToolsPoliciesLetTheSameOriginScriptRun`,
  `TestDBToolsRefusedReportsSpendNobodysLimit`; etkinlik betiğinin web
  testleri (yalnız kişinin kendi olayından sonra, dakikada en çok bir kez
  bildirim; 401 ya da 403'ten sonra tam bir dakika; 409'dan sonra hiç).
- Betiğin yeri: `TestDBToolsDoorAddsItsTagOnlyToToolDocuments`,
  `TestDBToolsAsksOnlyDocumentsUnencoded`,
  `TestDBToolsHeadEndFollowsTheTokenizer`,
  `TestDBToolsTagLandsOnTheDocumentsOwnBytes`,
  `TestDBToolsHeadScanNeverPanicsAndKeepsTheBytes`,
  `TestDBToolsHeadScanIsLinear`, `TestDBToolsRewriteHoldsABoundedPart`,
  `TestDBToolsRewritesInFlightAreLimited`,
  `TestDBToolsRewritesShareIsPerClientAddress`,
  `TestDBToolsDownloadGetsNoTag`,
  `TestDBToolsFirstPartIsNoLargerThanTheDeclaredLength`.
- Tek neden: `TestDBToolsClosedWindowSaysTheOneCause`,
  `TestDBToolsEndedRecordIsTheHoldersOnlyAndBounded`,
  `TestDBToolsEveryEndNamesItsCause`,
  `TestDBToolsWindowWithoutThePanelCookieSaysSo`,
  `TestDBToolsAnotherAddressIsToldOnlyTheAddress`.
- Kaldırılan bir araç: `TestDBToolsRemovalClosesTheToolAtOnce`,
  `TestDBToolsEveryRemovalPathMarksTheTool`,
  `TestDBToolsRefusedRemovalClosesNoWindow`,
  `TestDBToolsRemovalMarkOutlivesACancelledRequest`,
  `TestDBToolsRefusedRemovalCallLeavesTrueWords`.
- Dosyalar ve yüklemeler: `TestDBToolsToolsTooLargeBecomesTheDoorsPage`,
  `TestDBToolsDoorStreamsBodiesWithoutALimit`,
  `TestDBToolsStoppedUploadIsNotTheToolsFault`.
- İlk dakikalar ve aynı anda tek araç:
  `TestDBToolsStatusSaysOpeningForEveryRole`,
  `TestDBToolsFirewallStepSaysWhileItRuns`; Veritabanları sayfasının araç
  kutusunun web testleri.
- PHP'si kendine ait bir hizmette çalışan siteler:
  `TestSitePHPPlaceOfReadsTheFormFromTheRecordedSocketOnly`,
  `TestVhostOfAPerSitePHPSiteNamesItsOwnSocketOnly`,
  `TestPerSitePoolConfigIsReadForThePoolPageAndOnlyForItsOwnSocket`,
  `TestPoolPageReadOfAPerSiteSiteNamesOnlyThatSitesPool`,
  `TestAPerSitePHPSiteIsReadFromItsOwnService`,
  `TestAnOversizedPerSiteConfigurationIsRefusedFromItsSize`,
  `TestInspectSitePoolOfAPerSiteSiteReadsItsOwnConfiguration`,
  `TestSitePHPSettingsOfAPerSiteSiteAreReadFromItsOwnConfiguration`,
  `TestTheOwnPHPServiceReadCannotBeSteeredToAnotherSite`,
  `TestAPerSitePHPSiteIsNeverWrittenInTheSharedForm`,
  `TestEveryPoolWriteOfAPerSiteSiteIsRefusedAndWritesNothing`,
  `TestASiteWhoseOwnPHPServiceIsThereIsRefusedWithTheOwnersWay`,
  `TestAVersionChoiceGivesASiteWhoseOwnPHPServiceIsGoneThisReleasesPool`,
  `TestGivingAGoneSiteThisReleasesPoolIsUndoneWhenTheVhostIsRefused`,
  `TestDeletingAPerSitePHPSiteIsRefusedBeforeAnythingChanges`,
  `TestASiteWhoseOwnPHPServiceIsGoneIsDeletedAsAnySite`,
  `TestSecurityEmergencyStopReachesTheVersionsPerSitePHPServices`,
  `TestTheEmergencyLockNamesSitesOwnPHPServicesAsStoppedNotLocked`,
  `TestRestartNeedsCountsASiteOwnPHPServiceAsPHP`,
  `TestALaterReleasesPHPMoveRecordIsKeptAsItIs`,
  `TestALaterReleasesPHPMoveReachesTheCardAndProblemsWithItsReason`,
  `TestSiteAutoMarksKeepALaterReleasesPHPPart`,
  `TestAPerSitePHPSiteCountsAsAUserOfItsVersion`,
  `TestNothingInThisReleaseWritesThePerSitePHPForm`; sitenin kartı, Şu
  anki sorunlar ve güvenlik acil durumunun sözlerinin web testleri.
