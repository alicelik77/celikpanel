# v0.1.0-alpha.154

[English](RELEASE-NOTES-v0.1.0-alpha.154.md)

> **Yayımlandı**, 1 Aralık 2026 (UTC): sürüm commit'i `4e106d35c`, GitHub ön sürümü 21:10:58Z, indirme portalı yaklaşık 21:15Z (dış denetim 27/27).

**Bir güvenlik sürümü: panelin giriş çerezi artık tek başına çalışmaz.
Panele giden her istek, panelin her girişte kendi sayfasına verdiği giriş
anahtarını da taşımalıdır.** Yanında bir düzeltme gelir: CelikPanel'in
MariaDB'ye uzaktan erişiminin açık ve MariaDB'nin ana makine adı
çözümlemesinin kapalı olduğu bir sunucuda panel kendi MariaDB'sine yeniden
ulaşır. Başka bir şey eklenmedi. Panelin veritabanı düzeni değişmez.
**Kurulu panelleri yalnız sahibi, panelin kendi güncelleme ekranından
günceller.**

## alpha.153'ten güncelleme

1. Panelin kendi güncelleme ekranından, eskisi gibi güncelleyin.
2. **Panelin veritabanı düzeni değişmez** (şema 81 olarak kalır). Yeni panel
   açılmadan önce başarısız olan bir güncelleme kendiliğinden alpha.153'e
   döner. Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.153'e
   dönmek" bölümüne bakın.
3. **Panelle giriş çereziyle çalışan bir betik ya da program varsa,
   tarayıcılar ile panel arasında bir vekil sunucu ya da güvenlik programı
   duruyorsa ya da alpha.152 güncellemesinden önce açılmış bir panel sekmesi
   hâlâ açıksa aşağıdaki "Güncellemeden önce" bölümünü okuyun.** Olağan
   yolda kimsenin girişi kapanmaz; bir müşterinin hiçbir şeyi yeniden
   başlatılmaz, yeniden yüklenmez ya da kesintiye uğramaz.

## Bu sürüm ne getirir

- **Giriş anahtarı artık zorunludur.** Panel alpha.152'den beri her girişte
  kendi sayfasına, yanıtının `X-CelikPanel-Session-Proof` başlığında bir
  giriş anahtarı verir; sayfa da bu anahtarı her isteğiyle gönderir. Bu
  sürümden itibaren panel, panelin giriş çerezini o girişin anahtarı
  olmadan taşıyan her isteği, hiçbir şey yapılmadan ya da yazılmadan önce
  reddeder. Tek ayrık çıkıştır; o yalnız çıkış yapar.
- **Bunun kapattığı şey.** Tarayıcı panelin giriş çerezini panelin kendi ana
  makine adındaki her web sitesine ya da hizmete, portu ne olursa olsun
  gönderir. Bu sürüme kadar çerezi okuyan böyle bir web sitesi ya da hizmet,
  yalnız o çerezle her yerden panelde kişi yerine işlem yapabiliyordu. Bu
  sürümden itibaren çerez tek başına panelde hiçbir şey yapmaz: hiçbir şey
  okumaz, hiçbir şeyi değiştirmez, boşta kalan girişin kapanmasını
  engellemez ve hiçbir veritabanı aracını açmaz. Böyle bir web sitesinin ya
  da hizmetin tarayıcıya koyduğu bir çerez, kişinin sayfasının tuttuğu
  anahtara ait olmadığı için reddedilir; böylece kişi hiçbir zaman başka bir
  hesabın içinde çalışmaz.
- **Yanında bir düzeltme gelir.** alpha.130'dan beri, CelikPanel'in
  MariaDB'ye uzaktan erişiminin açık olduğu ve MariaDB'nin ana makine adı
  çözümlemesinin kapatıldığı bir sunucuda panel kendi MariaDB'sine
  ulaşamıyor ve MariaDB'nin yanıt vermediğini söylüyordu. Panel artık ona
  ulaşır; aşağıdaki "MariaDB düzeltmesi" bölümüne bakın.

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

- **alpha.153'ten ya da alpha.152'den güncelleme kimsenin girişini
  kapatmaz.** alpha.152 ya da daha yeni bir sürümün sayfasında yapılmış
  girişler anahtarlarını tutar; hiçbir şey istenmez. alpha.152
  güncellemesinden önce yapılmış ve hâlâ açık olan bir giriş (bir giriş en
  çok 24 saat sürer) bir kez giriş yapar; şu sözler görünür: "Panel
  güncellendi ve bu oturum güncellemeden önce açılmıştı. Devam etmek için
  yeniden giriş yapın; sunucuda hiçbir şey değişmedi."
- **alpha.152'den önceki bir sürümden doğrudan güncelleme.** Güncellenen
  panel ilk açıldığında var olan yönetici girişleri, güncelleme sayfası
  sonuna kendiliğinden ulaşsın diye, o panelin çalışmasının ilk bir saati
  boyunca anahtarsız kabul edilir; böyle bir giriş "Farklı giriş yap"
  başlatamaz. Diğer herkes (bayiler, müşteriler, ekip üyeleri, "Farklı giriş
  yap" oturumları) yukarıdaki sözlerle bir kez giriş yapar. Panel güncelleme
  sırasında ikinci kez başlatılırsa güncelleme sayfası sonucu göstermeden
  önce bir kez giriş isteyebilir. Güncelleme sayfasına bir saatten uzun süre
  sonra dönerseniz onu yeniden yükleyin. O saatten sonra ya da o saat içinde
  panel yeniden başlarsa yönetici de bir kez giriş yapar.
- **alpha.152 güncellemesinden önce açılmış ve hâlâ açık olan her panel
  sekmesini yeniden yükleyin.** O kadar eski bir sayfa giriş anahtarını
  saklayamaz: orada giriş yapmak, sayfa yeniden yüklenene kadar kendi
  sözlerini ("Girişiniz kabul edildi, ancak tarayıcınız oturumu saklamadı
  …") tekrarlar. Sunucu böyle bir sayfayı yeniden yükleyemez.
- **Panelle giriş çereziyle çalışan betikler ve programlar.** Parolayla
  giriş yapıp sonra panelin API'sini giriş çereziyle çağıran bir betik,
  girişi tamamlayan yanıttan `X-CelikPanel-Session-Proof` başlığını okumalı
  ve onu her istekle göndermelidir; aksi halde her istek reddedilir (401
  `SIGNIN_PROOF_MISSING`). API belirteci (`Authorization: Bearer …`)
  kullanan bir program için yapılacak yeni bir şey yoktur: API belirteçleri
  etkilenmez.
- **Panelin önünde `X-CelikPanel-Session-Proof` başlığını çıkaran bir şey**
  (sunucunun önünde ya da kişinin kendi ağında veya bilgisayarında bir
  vekil sunucu ya da güvenlik programı): panel onun üzerinden, lisans girişi
  ve panelin kendi güncellemesi dahil, kullanılamaz. Sayfa böyle bir girişi
  hemen kapatır; giriş sayfası da, bir giriş çalışana kadar her yüklemede,
  yolda bir şeyin panelin giriş anahtarını çıkardığını ve kimin ne
  yapacağını söyler. O şeyi kim yönetiyorsa başlığın iki yönde de (panelin
  yanıtlarında ve sayfanın isteklerinde) geçmesini sağlar; ya da panel onun
  üzerinden değil doğrudan açılır. Bu, sunucuda hiçbir şeyi değiştirmez.
  Panele bu yolla ulaşan biri varsa güncellemeden önce bunu denetleyin.

## Güncellemeden sonra ne beklenir

- **Güncelleme alpha.152 ya da daha yeni bir sürümün sayfasında yapılmış
  hiçbir girişi kapatmaz ve bir müşterinin hiçbir şeyini yeniden
  başlatmaz, yeniden yüklemez ya da kesintiye uğratmaz:** ne bir programı,
  ne bir zamanlanmış görevi, ne bir PHP havuzunu, ne web sunucusunu, ne bir
  veritabanı oturumunu. Sürerken panel kullanılamaz; barındırılan siteler,
  posta, DNS ve veritabanları çalışmaya devam eder. Güncelleme sayfası,
  eskisi gibi, sonuna kendiliğinden ulaşır. Panel, alpha.152'nin ilk
  açıldığı anı okur ve yeni bir şey yazmaz; o kayıt yalnız daha eski bir
  sürümden doğrudan güncellemede ya da kayıt yoksa yeni panelin ilk
  açılışında yazılır.
- **alpha.150'den beri her güncellemeden sonra olduğu gibi,** panel
  açılışından yaklaşık üç dakika sonra barındırılan sitelerin bu sunucunun
  kendi 465 ve 587 numaralı portlarına ulaşıp ulaşamayacağına yeniden karar
  verir; açılışından yaklaşık beş dakika sonra da hâlâ sınırlarının dışında
  olan sitelere bir kez daha bakar; sınırlarının içindeki bir siteye
  dokunulmaz.
- **Panelin bu sunucunun MariaDB'sine kendi bağlantısı,** panelin orada
  yaptığı ilk değişiklikten itibaren MariaDB'nin yerel soketinden geçer.
  MariaDB'de hiçbir şey değişmez, yeniden başlatılmaz ya da yeniden
  yüklenmez; bkz. "MariaDB düzeltmesi".
- **Bir kişinin giriş sayfasında görebileceği sözler.** Her durum bir kez
  giriş ister ve sunucuda hiçbir şey değişmez:
  - **anahtar yok** (site verileri silinmiş, panel başka bir adreste ya da
    portta açılmış ya da giriş önceki bir sürümün sayfasından yapılmış):
    "Bu tarayıcıda bu girişin anahtarı yok: site verileri silinmiş, panel
    başka bir adreste veya bağlantı noktasında açılmış ya da giriş panelin
    önceki bir sürümünün sayfasından yapılmış. Yeniden giriş yapın;
    sunucuda hiçbir şey değişmedi."
  - **çerez bu sayfanın girişine ait değil** (tarayıcıya başka bir şeyin
    koyduğu bir çerez): "Bu tarayıcının gönderdiği giriş çerezi bu sayfanın
    girişine ait değil; kullanılmadı ve hiçbir şey değişmedi. Yeniden giriş
    yapın. Bu tekrarlanırsa <ana makine adı> üzerindeki başka bir site ya da
    hizmet panelin çerezini değiştiriyor: sunucu yöneticisi o adda nelerin
    çalıştığını denetlemeli."
  - **anahtar yolda çıkarılmış:** "Bu tarayıcı ile panel arasındaki yolda
    bir şey panelin giriş anahtarını çıkardı; bu yüzden panel buradan
    kullanılamıyor: panel bu anahtarı her istekte ister. Bu tarayıcıdaki
    giriş kapatıldı; sunucuda hiçbir şey değişmedi." Sözler kimin ne
    yapacağını da söyler (bkz. "Güncellemeden önce"); her yüklemede kalır ve
    bir giriş çalışınca kendiliğinden kalkar.
  - **panelin anahtarını saklamasına izin vermeyen bir tarayıcı** (bazı
    gizli ya da sıkılaştırılmış kipler): "Bu tarayıcı panelin giriş
    anahtarını saklamasına izin vermiyor; bu yüzden bu sekme kapanınca,
    sayfa yeniden yüklenince ve her yeni sekmede yeniden giriş yapmanız
    gerekir."
  - **anahtar yolda çıkarılırken iki faktörlü doğrulama açılmışsa:** giriş
    sayfası değişikliğin uygulandığını da söyler: iki faktörlü doğrulama
    açıktır, az önce kurulan doğrulayıcı kaydı bir sonraki girişte kodu
    verir, yeni kurtarma kodları Hesabım, Kurtarma kodları, Yeni kodlar üret
    ile üretilir.
- **Veritabanı araçları.** Aç, aracın tek kullanımlık geçişini panelden,
  sayfanın her isteği gibi sayfanın anahtarıyla ister. Aracın 1924 numaralı
  porttaki penceresi, alpha.153'te olduğu gibi araçların kendi çereziyle
  kabul edilir; panelin çerezi tek başına orada hiçbir şey açmaz.
- **Yeni bir panel portu denemek.** Tarayıcı giriş anahtarını her port için
  ayrı tutar; bu yüzden yeni port bir kez giriş ister. Önce yeni portta
  "… portunu koru"ya basın: port korunana kadar eski porttaki sekme de
  kullanılırsa bir kez giriş ister.

## Bu sürüm neye karşı korumaz

- **Panelin kendi ana makine adındaki bir web sitesi ya da hizmet,** portu
  ne olursa olsun, panelin çerezini ve araçların çerezini hâlâ alır. Hâlâ
  şunları yapabilir:
  - kişinin girişini kapatmak: çıkış, panelin anahtarsız kabul ettiği tek
    istektir; kendi adına çok sayıda çerez yazarak panelin çerezini
    tarayıcıdan dışarı da itebilir;
  - tarayıcıya, kişinin bir sonraki isteğinin reddedilmesine yol açan bir
    çerez koymak; kişi girişe ait olmayan bir çerezin sözlerini okur ve bir
    kez giriş yapar;
  - panelin çereziyle araçların çerezini birlikte kullanarak kişinin açık
    olan bir veritabanı aracına, yalnız kişinin kendi ağ adresinden (aynı
    ortak bağlantı, aynı VPN çıkışı, aynı IPv6 ağı), o aracın girişi bitene
    kadar ulaşmak;
  - alpha.152'den önceki bir sürümden doğrudan güncellemeden sonraki bir
    saat boyunca, güncellenen panel ilk açıldığında var olan yönetici
    girişlerini yalnız çerezle kullanmak. O saat içinde böyle bir çerez o
    yöneticinin yapabildiği her şeyi yapabilir; bir API belirteci ya da
    başka bir yönetici hesabı gibi kalıcı kimlik bilgileri oluşturmak da
    buna dahildir. Panel veritabanında giriş anahtarının ilk başladığı anın
    kaydı kaybolmuş bir sunucuda da (örneğin o kayıt olmadan bir kopyadan
    geri yüklenmiş bir veritabanı) aynı bir saat geçerlidir.

  Bu ana makine adı yalnız panel için kullanılmalıdır.
- **Panelin kendi sayfalarında çalışan bir betik** giriş anahtarını
  okuyabilir ve kişi yerine işlem yapabilir; bu sürüm buna karşı korumaz.
- **alpha.153 notlarının "Bu sürüm neye karşı korumaz" bölümündeki diğer
  maddeler olduğu gibi kalır:** bir aracın kendi sayfalarındaki bir hata,
  araçların sunucudaki yerel sunucusu, aynı sitenin başka bir adresindeki
  bir sayfa ve getirme üst verisi (fetch metadata) başlıkları göndermeyen
  bir tarayıcı ([alpha.153 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.153.tr.md)).

## MariaDB düzeltmesi

- **Kişinin gördüğü.** CelikPanel'in MariaDB'ye uzaktan erişiminin açık
  olduğu ve yöneticinin MariaDB'nin ana makine adı çözümlemesini kapatmayı
  kabul ettiği bir sunucuda, MariaDB çözümleme kapalı olarak yeniden
  başladıktan sonra panelden bir MariaDB veritabanı oluşturmak başarısız
  oluyordu. MariaDB çalışıyor olduğu halde yönetici "MariaDB kayıtlı
  adresinde yanıt vermedi; bu yüzden hiçbir şey değişmedi. Bunu siz
  düzeltirsiniz: Bileşenler → MariaDB sayfasından başlatın …", bir müşteri
  de bunu yalnız sunucu yöneticisinin düzeltebileceğini okuyordu. Panelin
  MariaDB'deki diğer işleri (veritabanı kullanıcıları, parolalar, haklar,
  silme, bağlantı sınırları) da aynı biçimde başarısız oluyordu. Bu,
  CelikPanel'in MariaDB'nin ana makine adı çözümlemesini yöneticinin
  onayıyla kendi seçenek dosyasında ilk kez kapattığı sürüm olan
  alpha.130'dan beri olabiliyordu.
- **Neden.** Panelin kendi MariaDB hesabı `celikpanel_admin`, yerel
  bağlantılar (`localhost`) için bir hesaptır. Panel ona ağ üzerinden
  `localhost`'a bağlanıyordu; çözümleme kapalıyken MariaDB böyle bir
  bağlantıyı artık yerel saymaz ve reddeder; panel de bu reddi "yanıt
  vermedi" sanıyordu.
- **Ne değişir.** Panelin kendi hesabı artık bu sunucunun MariaDB'sine
  MariaDB'nin yerel soketinden bağlanır; orada çözümleme açık da olsa kapalı
  da olsa yerel olarak eşleşir. MariaDB'de hiçbir şey değişmez: hiçbir
  hesap, hiçbir hak, hiçbir seçenek dosyası yazılmaz; hiçbir şey yeniden
  başlatılmaz ya da yeniden yüklenmez. Bu durumdaki bir sunucu
  güncellemeden sonra, kimse bir şey yapmadan yeniden çalışır.
- **Ne kalır.** Bir yöneticinin kaydettiği bir MariaDB sunucu kaydına
  (başka bir makine, `127.0.0.1` gibi bir adres, başka bir port ya da
  yöneticinin kendi hesabı) yine tam kaydedildiği gibi ağ üzerinden
  ulaşılır; bu yüzden onun hesabına panelin bağlandığı adresten izin
  verilmiş olmalıdır.
- **Yeni sözler.** MariaDB yanıt verip hesaba panelin bağlandığı adresten
  izin vermediğinde panel artık "yanıt vermedi" yerine bunu söyler.
  Yönetici şunu okur: "MariaDB yanıt verdi ama CelikPanel’in bağlandığı
  hesaba, CelikPanel’in bağlandığı adresten izin vermiyor; bu yüzden hiçbir
  şey değişmedi. Bunu MariaDB üzerinde siz düzeltirsiniz: o hesaba bu
  sunucunun adresinden izin verin (motor bu makinedeyse ve ana makine adı
  çözümlemesi kapalıysa 127.0.0.1 ve ::1 adreslerinden de). Sonra yeniden
  deneyin." Bir müşteri bunu yalnız sunucu yöneticisinin düzeltebileceğini
  ve ondan ne isteyeceğini okur. Gerçekten yanıt vermeyen bir veritabanı
  sunucusu yine yanıt vermiyor olarak bildirilir.

## alpha.153'e dönmek

- **Başarısız olan bir güncelleme kendiliğinden alpha.153'e döner** ve bu
  sürümden geride hiçbir şey bırakmaz.
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel geri dönüş yolu sunmaz;
  sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi reddeder.
- **alpha.153'ü elle geri getirmeyin.** Yine de geri getirilirse giriş
  anahtarını yalnız bir istek onu taşıdığında denetler: bu sürümün
  sayfaları çalışmayı sürdürür ve panelin çerezi, bu sürüm yeniden
  çalışana kadar tek başına yeniden çalışır. Bu sürüm geri geldiğinde, arada
  alpha.152 ya da daha yeni bir sürümün sayfasında yapılmış girişler
  anahtarlarını korur ve hiçbir şey istenmez. alpha.153 MariaDB'ye de
  yeniden ağ üzerinden bağlanır: MariaDB'nin ana makine adı çözümlemesi
  kapalı bir sunucuda panelin MariaDB'deki her işlemi yeniden "yanıt
  vermedi" ile başarısız olur. Bu sürüm geride alpha.153'ün farklı
  okuyacağı hiçbir şey bırakmaz.

## Bilinen sınırlar

- **Saati, panelin giriş anahtarıyla ilk açıldığı anın gerisine alınmış bir
  sunucu,** yolda anahtarı sayfanın isteklerinden çıkaran bir şeyle
  birlikte: her girişten sonra giriş sayfası, yolda çıkarılan anahtarın
  sözleri yerine "Panel güncellendi ve bu oturum güncellemeden önce
  açılmıştı …" sözlerini, sunucunun saati o anı geçene kadar gösterir.
  Panel o şeyin üzerinden değil doğrudan açılınca çalışır.
- **Başlığı çıkarmak yerine değerini boşaltan bir şey:** giriş sayfası,
  yolda çıkarılan anahtarın sözlerini değil, bu girişe ait olmayan bir
  çerezin sözlerini gösterir; bu sözler ana makine adındaki başka bir web
  sitesini ya da hizmeti anar. Yapılacak şey aynıdır: başlığın değişmeden
  geçmesini sağlayın ya da paneli doğrudan açın.
- **Panelin anahtarını saklamasına izin vermeyen bir tarayıcı** her yeniden
  yüklemede, her yeni sekmede ve sekme kapanınca giriş ister.
- **alpha.152'den önceki bir sürümün hâlâ açık olan bir sayfası** yeniden
  yüklenene kadar her girişten sonra kendi sözlerini gösterir.
- **alpha.152'den önceki bir sürümden doğrudan güncellemeden sonra**
  güncelleme sayfası sonucu göstermeden önce bir kez giriş isteyebilir;
  sayfaya bir saatten uzun süre sonra dönerseniz onu yeniden yükleyin. Panel
  ilk açılışının anını kaydedemezse (kendi veritabanı yazmayı reddederse)
  güncellemeden önceki hiçbir giriş taşınmaz: herkes bir kez giriş yapar;
  panelin günlüğü bunu söyler.
- **Bir yöneticinin `127.0.0.1` ya da `::1` adresinde kaydettiği, hesabı
  yalnız `localhost` için var olan bir MariaDB sunucu kaydı,** MariaDB'nin
  ana makine adı çözümlemesi kapalıyken MariaDB tarafından reddedilir.
  Panel artık bu reddi adıyla söyler; yönetici o hesaba o adresten MariaDB
  üzerinde izin verir.
- **MariaDB sayfasındaki "Veritabanı hakları tam adla" kutusu,** MariaDB
  adresi reddettiğinde yeni sözleri değil, yine "Veritabanı sunucusu yanıt
  vermedi." ve "O sunucuda MariaDB’nin çalıştığını ve bu sunucudan
  ulaşılabildiğini denetleyin." sözlerini gösterir.
- alpha.153'ün açık listesi, bu sürümün kapatmadığı yerde açık kalır
  ([alpha.153 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.153.tr.md)).
  Panelin ana makine adındaki bir web sitesinin ya da hizmetin yalnız
  panelin çereziyle her yerden panelde kişi yerine işlem yapabildiğini
  söyleyen maddesi bu sürümle kapanır; alpha.152 notlarında konulmuş bir
  çerezin hâlâ kabul edildiği iki durum da (yukarıda anlatılan doğrudan
  güncellemeden sonraki saat dışında) kapanır.

## Laboratuvarda denenenler

Laboratuvar denetimi bitti: iki deneme sunucusunda, bir Debian 13 ve bir
Ubuntu 24.04 sunucusunda, 1 Aralık 2026'da yaklaşık 09:20 ile 10:35 UTC
arasında tek tur. İki sunucu da alpha.153 ile, bir yönetici, bir bayi ve bir
müşteri giriş yapmışken başladı ve panelin kendi güncelleme sayfasından
güncellendi. Ubuntu 24.04 sunucusunda CelikPanel'in MariaDB'ye uzaktan
erişimi açık, MariaDB'nin ana makine adı çözümlemesi kapalıydı. Tarayıcı
Chromium'du. Aşağıdaki sayılar ölçülenlerdir; laboratuvarın karşılaştıkları
"Bilinen sınırlar"dadır.

- **Güncelleme** paneli iki sunucuda da düğmeye basıldıktan 74 saniye sonra
  geri getirdi ve her iki sayfa da bittiğini kendiliğinden söyledi. Kimsenin
  girişi kapanmadı: bayinin ve müşterinin açık sekmeleri anahtarlarıyla
  devam etti. Dışarıdan bir okuyucu barındırılan siteleri baştan sona sordu:
  709 tur, kayıp yanıt yok. Web sunucusu, PHP, sitelerin programları,
  MariaDB ve PostgreSQL süreçlerini ve başlama zamanlarını korudu. Bu
  sürümün iki derlemesi arasındaki ikinci güncelleme iki sunucuda da
  başarıyla bitti ve açık her sekme aynı anahtarla devam etti.
- **Anahtar her istekle gider.** İki sunucuda, İngilizce ve Türkçe yeni bir
  girişten sonra sayfanın panele gönderdiği 617 isteğin 617'si anahtarı
  taşıdı.
- **Yalnız çerez hiçbir şeyi açmaz.** Bu tur için panelin kendi ana makine
  adında kurulan bir web sitesi, giriş yapmış yöneticinin çerezini okudu.
  Çerez başka bir makineden anahtarsız, `absent` ile ve yanlış bir değerle;
  okuma, değiştirme, "Farklı giriş yap", bir veritabanı aracının geçişi,
  lisans ve güncelleme sayfalarının istekleri için ve 1924 numaralı portta
  gönderildi: 31 isteğin 31'i reddedildi. Hiçbir şey yapılmadı, çerez
  yazılmadı, girişin son kullanımı ilerlemedi, denetim kaydı yazılmadı.
  Yalnız çerezle çıkış, bu notların söylediği gibi, girişi kapattı.
  Yöneticinin tarayıcısına konulan bir müşteri çerezi, girişe ait olmayan
  bir çerezin sözlerini gösterdi; müşterinin hesabında hiçbir şey yapılmadı
  ya da kaydedilmedi ve tek giriş yöneticiyi geri getirdi. API belirteciyle
  gelen bir istek anahtarsız çalıştı.
- **Yolda çıkarılan anahtar** (bu tur için kurulan, yalnız bu başlığı önce
  panelin yanıtlarından, sonra yalnız sayfanın isteklerinden çıkaran bir
  vekil sunucu): tek giriş hemen giriş sayfasında, nedeniyle birlikte bitti;
  İngilizce ve Türkçe, her yeniden yüklemede ve ikinci bir denemede de.
  Giriş sunucuda kapatıldı; döngü olmadı. Başlığın geçmesine izin verilince
  tek giriş çalıştı ve bildirim kendiliğinden kalktı. İki adımlı girişin
  ikinci adımı, "Farklı giriş yap" ve "Hesabıma dön" de aynı biçimde bitti.
  İki adımlı girişi vekil sunucu üzerinden açmak eklenen cümleyi gösterdi;
  sonrasında doğrulayıcının kodu doğrudan giriş yaptırdı ve yeni kurtarma
  kodları üretildi. Vekil sunucunun arkasında lisans sayfası ve güncelleme
  sayfası, nedeniyle birlikte giriş sayfasını gösterdi.
- **Deposuna yazamayan bir tarayıcı** (laboratuvarın başarısız kıldığı):
  giriş sayfası bunu bir kez söyledi; yeniden yükleme, yeni sekme ve
  güncelleme sayfası birer kez giriş istedi.
- **İlk açılışın kaydı yokken ilk bir saat** (bir sunucunun atılan bir
  kopyasında, kayıt silinip bu sürüm başlatılarak üretildi): o açılışta var
  olan yönetici girişi, bu notların söylediği gibi, yalnız çerezle
  yanıtlandı ama "Farklı giriş yap" başlatamadı; bir bayinin ve bir
  müşterinin girişi reddedildi; açılıştan sonra yapılan yeni bir yönetici
  girişi yalnız çerezle, sunucunun saati iki saat geri alındığında da
  reddedildi; panel o saat içinde yeniden başlatıldıktan sonra yöneticinin
  eski çerezi de tek başına reddedildi.
- **Veritabanı araçları** iki sunucuda da bir müşteri için panelden açıldı
  (ikisinde phpMyAdmin, Debian 13'te phpPgAdmin) ve her birinde bir sorgu
  çalıştı.
- **Ana makine adı çözümlemesi kapalı MariaDB** (Ubuntu 24.04): müşteri ve
  yönetici olarak bir veritabanı ve bir kullanıcı oluşturmak, parola
  değiştirmek, bir hak verip geri almak ve ikisini silmek çalıştı. MariaDB
  panelin 42 bağlantısını yerel hesabı olarak gördü; MariaDB yeniden
  başlatılmadı; hesapları, hakları ve seçenek dosyası değişmedi. Aynı liste
  çözümlemenin açık olduğu Debian 13'te de çalıştı. `127.0.0.1` adresinde,
  hesabı yalnız `localhost` için var olan bir kayıt, İngilizce ve Türkçe
  yeni sözlerle reddedildi.
- **Başarısız olması sağlanan bir güncelleme** (Debian 13, alpha.153'ten):
  sunucu kendiliğinden alpha.153'e döndü ve sayfa bunu söyledi; önceki her
  giriş çalışmayı sürdürdü ve "alpha.153'e dönmek" bölümünün söylediği gibi
  yalnız çerez yeniden kabul edildi.
- **Laboratuvarda denenmeyenler:** alpha.152'den önceki bir sürümden
  doğrudan güncelleme (iki sunucuda böyle bir durum yok; ilk bir saati
  yukarıda anlatıldığı gibi üretildi); alpha.152'den önceki bir sürümün açık
  bırakılmış bir sayfası; panelin başka bir portta açılması (iki deneme
  sunucusu birbirine bağlı, bağlı bir sunucu port denemesini reddeder);
  sayfanın deposunu okumanın da başarısız olduğu bir tarayıcı (alpha.152'nin
  bilinen sınırı: sayfa genel hata sayfasını gösterir); hiç yanıt vermeyen
  bir veritabanı sunucusu; Chromium dışındaki tarayıcılar.

## Kanıt

Şema değişikliği yok: `internal/db/migrations/` altında hiçbir dosya
değişmez; düzen 81 olarak kalır. Yeni ayar satırı yok: panel, alpha.152'nin
ilk açılışının yazdığı `panel_settings` içindeki `auth.signin_proof_since`
satırını okur; onu yalnız yoksa (daha eski bir sürümden doğrudan
güncelleme), bir kez, gerçek açılışta yazar; açılış denetimi onu hiçbir
zaman yazmaz. Retler alpha.152'nin kodlarıdır; her biri hiçbir şey yazmayan
bir 401'dir (`last_seen` yok, sonlandırılan oturum yok, `Set-Cookie` yok,
denetim satırı yok, günlük satırı yok): `absent` dışındaki her değer için
`SIGNIN_PROOF_MISMATCH`; başlık yoksa ya da `absent` ise, ilk açılıştan
önceki bir giriş için `SIGNIN_FROM_BEFORE_UPDATE`, aksi halde
`SIGNIN_PROOF_MISSING`. Başlığı olmayan bir istek artık `absent` sayılır.
Anahtarsız yalnız `POST /api/v1/auth/logout` kabul edilir; o yalnız çıkış
yapar ve kullanım sayılmaz. API belirteçleri ve bağlı sunucuların DNS için
birbirine gönderdiği istekler çerezden önce karara bağlanır ve değişmez.
Yeni tek bir ret kodu: MariaDB yanıt verip adresi reddettiğinde
`DATABASE_ENGINE_HOST_REFUSED` (409). Panelin bu sunucudaki kendi MariaDB
hesabı için istemci dosyası `host="localhost"` ve `protocol=socket` yazar;
diğer her kayıt tam adlandırdığı yere `protocol=tcp` ile bağlanmayı
sürdürür. Sayfanın ilk yükleme yolunun sıkıştırılmış tavanı 111'den 112
KiB'a çıktı; yol sıkıştırılmış 111.03 KiB ölçülür (ham 357.78 / 361 KiB;
ham tavan değişmedi).

Bölümlere göre testler:

- Zorunluluk ve tek ayrık: `TestSigninProofIsRequired`,
  `TestSigninProofRuleForBothSlices`,
  `TestSigninProofLogoutExemptionIsNotUse`,
  `TestSigninProofAnonymousStillAuthRequired`,
  `TestSigninProofInTheStartupRecoveryView`.
- Bir ret hiçbir şey yazmaz ve hiçbir yol yalnız çereze yanıt vermez:
  `TestSigninProofCookieAloneNeitherKeepsNorEndsASession`,
  `TestSigninProofNoRouteAnswersTheCookieAlone` (797 yol, yedi yöntem,
  başlıksız ve `absent` ile, bir yöneticinin çereziyle: yalnız herkese açık
  yollar ve çıkış bir işleyiciye ulaşır).
- Güncellemeden önceki girişler:
  `TestSigninProofTransition`,
  `TestSigninProofCarryBelongsToTheStartThatWroteTheRow`,
  `TestSigninProofCarryIsTheSessionsThatExistedAtTheStart`,
  `TestSigninProofLogInAsAndReturnNeedTheSessionsProof`,
  `TestSigninProofCarriedLogInAsIsRefusedWhenTheProofIsRequired`,
  `TestSigninProofSinceIsWrittenOnceAndAFailureCarriesNothing`.
- Anahtarın verildiği yerler: `TestSigninProofSessionAnswersAreThePanelsOwn`.
- Veritabanı araçlarının geçişi:
  `TestSigninProofDBToolsPassNeedsTheProofAndTheCookieAloneOpensNothing`.
- API belirteçleri: `TestSigninProofLeavesAPITokensAndRemoteDNSAlone`.
- Betikler: `deploy/e2e` altındaki deneme panel istemcisi
  (`test_sign_in_proof_is_kept_sent_and_never_recorded`).
- Sayfa: web `session-proof` (anahtarsız yanıtlanan bir giriş, sayfanın
  isteklerinden çıkarılan anahtar, tekrarlanan giriş döngüsü olmaması, bir
  giriş çalışana kadar her yüklemede korunan neden, iki faktörlü
  doğrulamanın açılması, engellenen saklama alanı, İngilizce ve Türkçe
  sözler).
- MariaDB: `TestMariaDBOwnAccountOnThisMachineConnectsThroughTheSocket`,
  `TestMariaDBOtherRecordsKeepTheirTCPConnection`,
  `TestMariaDBDriverCallsReachAServerWithNameLookupOff`,
  `TestMariaDBHostRefusalTravelsFromTheClient`,
  `TestClassifyDatabaseEngineRefusalTellsARefusedHostFromNoAnswer`,
  `TestDatabaseHostRefusedMessageSaysTheEngineAnswered`,
  `TestDatabaseEngineHostRefusalIsNotNoAnswer`,
  `TestDatabaseEngineHostRefusalReadersElsewhere`,
  `TestDatabaseClientMeaningTellsARefusedHostFromNoAnswer` (ajan); reddedilen
  adres sözlerinin İngilizce ve Türkçe web testleri.
