# v0.1.0-alpha.157

[English](RELEASE-NOTES-v0.1.0-alpha.157.md)

> **Yayımlandı**, 4 Aralık 2026 (UTC): sürüm commit'i `0c491324d`, GitHub ön sürümü 12:02:09Z, indirme portalı yaklaşık 12:06Z (dış denetim 27/27).

**Bir güvenlik sürümü: her yeni PHP sitesi PHP'sini, sitenin sınırları
içinde, kendine ait bir hizmette çalıştırır.** Şimdiye kadar her PHP
sitesinin PHP'si, PHP sürümünün ortak hizmetinde, sitenin bellek, işlemci
ve süreç sınırlarının ve sitenin öbür programlarının çalıştığı korumanın
dışında çalışıyordu. Bu güncellemeden sonra oluşturulan bir PHP sitesi
PHP'sini kendine ait bir hizmette, sitenin kendi hesabıyla, o sınırların
ve o korumanın içinde çalıştırır; panelin kurucuları ve WordPress araçları
da böyle bir site için aynı sınırların içinde çalışır. Güncellemeden önce
var olan PHP siteleri ortak hizmette tam eskisi gibi çalışmayı sürdürür.
Bununla birlikte bir sitenin programları ve zamanlanmış görevleri dışarıdaki
bir posta hizmeti üzerinden 465 ve 587 numaralı portlarla posta
gönderebilir; 25 numaralı port onlara her yerde kapalı kalır. Başka hiçbir
şey eklenmez. Panelin veritabanı düzeni değişmez. **Kurulu panelleri yalnız
sahibi, panelin kendi güncelleme ekranından günceller.**

## alpha.156'dan güncelleme

1. Her zamanki gibi panelin kendi güncelleme ekranından güncelleyin.
2. **Panelin veritabanı düzeni değişmez** (şema 81'de kalır). Yeni panel
   açılmadan başarısız olan bir güncelleme kendiliğinden alpha.156'ya
   döner. Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.156'ya
   dönmek" bölümüne bakın.
3. **Güncellemeden önce bir şey yapmak gerekmez.** Kimsenin oturumu
   kapanmaz. Güncelleme var olan hiçbir sitenin PHP'sini yeniden başlatmaz,
   yeniden yüklemez ya da taşımaz ("Güncellemeden sonra ne beklenir"
   bölümüne bakın).

## Bu sürüm ne getirir

- **Yeni bir PHP sitesinin PHP'si kendine ait bir hizmette çalışır.** PHP
  türüyle eklenen bir alan adı, bir içe aktarmanın oluşturduğu bir site ve
  barındırma türü PHP'ye çevrilen bir site bunu alır (önceden ortak
  hizmette PHP'si olan bir site onu orada tutar); bunun için hiçbir şey
  seçilmez ya da basılmaz. Hizmet sitenin kendi hesabıyla, sitenin bellek,
  işlemci ve süreç sınırları içinde (sitenin programları ve zamanlanmış
  görevleriyle aynı sınırlar) ve sitenin koruması içinde çalışır. PHP'si
  başka hiçbir sitenin dosyalarını görmez, başka bir sitenin PHP ayarlarını
  okuyamaz, başka bir sitenin PHP'sine ya da sürümün ortak PHP hizmetine
  bağlanamaz, bir portta dinleyemez ve 25 numaralı porttan posta
  gönderemez. Web sunucusu sitenin PHP'sine yalnız sunucuda yalnız root'un
  değiştirdiği bir yerde, orada olanın o hizmetin kendisine ait olduğu
  denetlendikten sonra ulaşır; böylece bir sitenin kodu başka bir sitenin
  PHP'sini onun yerine koyamaz.
- **Sitenin PHP sayfası ne der.** Böyle bir site için: "Bu sitenin PHP’si,
  sitenin sınırları içinde kendine ait bir PHP hizmetinde çalışır. Burada
  yapılan değişiklik yalnız bu siteye ulaşır." Yönetici ayrıca hizmetin
  adını (`celikphp-<numara>`) ve onu ve günlüğünü gösteren komutları okur;
  müşteri hiçbir zaman bir hizmet adı görmez. Hizmet çalışmadığında sayfa
  bunu sürümün Uygula düğmesinin yanında söyler: "Bu sitenin kendi PHP
  hizmeti çalışmıyor; bu yüzden PHP sayfaları hata veriyor. PHP sürümünün
  yanındaki Uygula’ya basın: CelikPanel hizmeti yeniden başlatır ve yanıt
  verdiğini denetler." Yeniden başlatmalar kartı şunu söyler: "Yeniden
  başlatmak yalnız bu sitenin PHP’sini yaklaşık bir saniye keser; başka
  hiçbir siteye dokunulmaz."
- **Böyle bir sitenin her değişikliği yalnız o siteye ulaşır:** PHP
  ayarları, havuz sayfası, paketinin sınırları, dolan bir disk, yapılandırma
  sayfası ve PHP sürümü. Kendi hizmeti kesintisiz yeniden yüklenir, ve
  yalnız ayarları değiştiğinde; sürüm değişikliği onu bir kez yeniden
  başlatır. Ortak PHP hizmetine ve öbür sitelere dokunulmaz.
- **Kurucular ve WordPress araçları aynı sınırların içinde çalışır.** Böyle
  bir site için uygulama kataloğunun kurucusu, ondan sonraki adımlar ve
  kaldırılması, WordPress araçları da (durum, çekirdek ve eklenti
  güncellemeleri, bakım kipi, yeni bir siteye kopya) sitenin hesabıyla,
  sitenin sınırları ve koruması içinde çalışır. Sitenin belleğine ulaşan
  bir adım şunu söyler: "{app} için bu adım, site paketinin verdiği belleğin
  sonuna geldiği için durduruldu. Başka hiçbir şey durdurulmadı. Site daha
  az bellek kullanırken aynı işlemi yeniden başlatın ya da daha çok bellekli
  bir paket isteyin; kaldığı yerden devam eder." Süreç sınırının ve sunucunun
  sitenin koruması içinde başlatamadığı bir adımın kendi sözleri vardır;
  yönetici ayrıca sunucunun günlüğünün nedeni nerede söylediğini okur.
- **Komut satırında e-posta adresi ya da veritabanı kullanıcısı yok.** Her
  site için bir kurucunun veritabanı kullanıcısı ve yöneticinin e-posta
  adresi parolalarla birlikte standart girişten gider; sunucunun öbür
  hesaplarının okuyabildiği bir komut satırında değil. E-posta adresindeki
  bir `$` yazıldığı gibi taşınır.
- **Bir döküm sunucunun bir dosyasını okuyamaz.** Her site için bir dökümü
  yükleyen MariaDB istemcisi (geri yükleme, kopya, içe aktarma) yerel dosya
  yükleme kapalı başlar; böylece dökümdeki bir `LOAD DATA LOCAL INFILE`
  satırı ona sitenin hesabına ait bir dosyayı okutamaz.
- **Güncellemeden önce var olan PHP siteleri taşınmaz.** PHP'leri,
  kurucuları ve WordPress araçlarıyla birlikte eskisi gibi sürümün ortak
  hizmetinde kalır.
- **Dışarıdaki bir hizmet üzerinden posta.** Bir sitenin programları,
  zamanlanmış görevleri, Node.js ve Python uygulamaları ve yeni bir PHP
  sitesinin PHP'si artık başka bir sunucunun 465 ve 587 numaralı portlarına
  ulaşabilir; böylece dışarıdaki bir posta hizmeti üzerinden, orada kendi
  hesaplarıyla oturum açarak posta gönderebilirler. Şimdiye kadar bu iki
  port onlara her adreste kapalıydı. Kapalı kalanlar: 25 numaralı port, bu
  sunucununki dahil her adreste; ve bu sunucunun kendi 465 ve 587 numaralı
  portları (arabirimlerinde tanımlı adreslerde), yalnız bir posta kutusunun
  adını ve parolasını kabul eden, değiştirilmemiş CelikPanel posta gönderme
  hizmeti oldukları sürece hariç. Görevler kartı, programların ve
  uygulamaların kartları ve Node.js kartı postanın nereye gidebileceğini
  söyler; engeli tutamayan bir sunucuda posta portlarından hiç söz etmezler.

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

- **Güncellemeden önce bir şey yapmak gerekmez.**
- **Hangi sürümlerden.** alpha.156'daki bir sunucu her zamanki gibi
  güncellenir. Daha önceki bir sürümdeki sunucu da doğrudan güncellenir;
  böyle bir güncellemenin oturumlarla ne yaptığı
  [alpha.154 sürüm notlarının](RELEASE-NOTES-v0.1.0-alpha.154.tr.md)
  "Güncellemeden önce" bölümünde anlatılır.
- **Önceki notlardan neyi karşılar.**
  [alpha.150 sürüm notlarının](RELEASE-NOTES-v0.1.0-alpha.150.tr.md)
  "Bir sitenin PHP'si sınırlarının dışında çalışır" bilinen sınırı,
  güncellemeden sonra oluşturulan her PHP sitesi için karşılanır;
  güncellemeden önce var olan PHP sitelerinde kalır ("Bilinen sınırlar"
  bölümüne bakın). alpha.156 notlarının PHP'si kendine ait bir hizmette
  çalışan siteyle ilgili bilinen sınırları (böyle bir sitenin yalnız daha
  yeni bir sürümden geri dönüldükten sonra var olduğu, PHP'sinin
  değiştirilemediği ve güvenlik acil durumunun onu sunucunun yeniden
  başlamasında durdurulmuş tutmadığı) artık geçerli değildir: bu sürüm
  böyle siteleri kurar ve yönetir, acil durumu da onları yeniden başlamada
  durdurulmuş tutar. alpha.119 notlarının yalnız 25, 465 ve 587 numaralı
  posta portlarının engellendiği bilinen sınırı artık şöyledir: her adreste
  25 numaralı port, bu sunucunun kendi adreslerinde 465 ve 587 numaralı
  portlar.
- **Yeni bir sitenin PHP hizmeti için kendi ayarlarınız ve bağlantılarınız.**
  Güncellemeden önce böyle bir hizmet yoktur. Sonra yapılan her biri için
  sunucunun sahibi kendi systemd ayarlarını (ek dosyalar, örneğin
  `/etc/systemd/system/celikphp-<numara>.service.d/*.conf`) ve kendi
  bağlantılarını (`sudo systemctl add-wants <hedef>
  celikphp-<numara>.service` ya da `add-requires`) ekleyebilir. CelikPanel
  neyi korur:
  - **Ek dosyalarınızı** site var oldukça hiçbir zaman okumaz, yazmaz ya da
    kaldırmaz. Sitenin sınırları ve koruması onlar yerindeyken
    doğrulanamazsa hizmet başlatılır ve yeniden durdurulmaz; Uygula'nın
    yanıtı ve sunucunun sahibi için bir Şu anki sorunlar uyarısı sınırların
    doğrulanamadığını, neyin başarısız olduğunu ("Başarısız olan: …") ve bu
    ayarların bulunduğunu, neden onlar olabileceğini söyler. Sınırlar
    doğrulanınca uyarı kalkar.
  - **Bağlantılarınız** kalır. Güvenlik acil durumunun sitenin PHP sürümünü
    kilitlemesi ve bu kilidin bitmesi, Uygula ve sitenin PHP sürümünün
    değiştirilmesi onları korur: CelikPanel hizmetin başlamasını
    engellemeden önce onları yalnız root'un okuduğu bir kayda
    (`/var/lib/celikpanel-agent-private/sandbox/celikphp-<numara>.owner-links.json`)
    yazar ve hizmet yeniden başlayabildiğinde geri koyar. Adında systemd'nin
    kaçış dizileri olan bir klasördeki bir bağlantıyla da böyle yapar
    (örneğin `srv-my\x2ddata.mount.wants`, `/srv/my-data` için bağlama
    biriminin klasörü). Geri konamayan bir
    bağlantı, yanıtta ve panel yardımcısının günlüğünde onu yeniden yapan
    komutla birlikte adıyla söylenir. **Tek istisna:** sitenin hizmetine
    başka bir PHP sürümünün kendi klasöründeki bir bağlantı (`sudo systemctl
    add-wants php<öbür sürüm>-fpm.service celikphp-<numara>.service`),
    CelikPanel'in yarıda kalan bir sürüm değişikliğinden sonra kendisinin
    bıraktığı bağlantıdan ayırt edilemez; bu yüzden Uygula, bir sürüm
    değişikliği ve acil durumun kilidi onu kaldırır.
  - **Hizmetin değiştirdiğiniz bir birim ya da ayar dosyası** korunur:
    hizmet sizin dosyanızdan çalışır, Uygula bunu söyler ve Şu anki sorunlar
    "{domain} sitesinin PHP’si sunucuda değiştirilmiş bir dosyadan
    çalışıyor" uyarısını, CelikPanel'in kendi metnine giden yolla gösterir.
    Siteyi silmek değiştirdiğiniz dosyaları ve ek dosyalarınızı bir kenara
    taşır (`.celikpanel-aside-<zaman>`).
- **Başka bir hizmet üzerinden posta.** Başka bir hizmet üzerinden 465 ya
  da 587 numaralı porttan posta gönderen bir uygulama güncellemeden sonra
  çalışır; bir programdan, zamanlanmış bir görevden ya da yeni bir PHP
  sitesinden aynı biçimde. Yeni bir PHP sitesinde postayı 25 numaralı
  porttan doğrudan alıcıların posta sunucularına gönderen bir uygulama
  çalışmaz: 465 ya da 587 üzerinden bir hizmetle ya da bu sunucunun posta
  hizmetiyle gönderir. Güncellemeden önce var olan PHP siteleri bugün
  gönderdikleri gibi gönderir.
- **Bir sitenin kodundan bu sunucunun kendi 465 ve 587 numaralı portları
  üzerinden posta** yalnız bu portlar değiştirilmemiş CelikPanel posta
  gönderme hizmeti olduğunda çalışır: CelikPanel onları o zaman, panelin
  her açılışından yaklaşık üç dakika sonra, sitelere kendiliğinden açar ve
  kod bu sunucunun kendi ana makine adına bağlanarak bir posta kutusunun
  adı ve parolasıyla oturum açar. Orada sunucunun sahibine ait bir program
  dinliyorsa görevler kartı şunu söyler: "465 ya da 587 numaralı port
  sunucu sahibinin kendi posta hizmeti (ya da orada başka bir program
  dinliyor); CelikPanel orada sitelerin görev ve programlarına bir şey
  açmadı, onlar o programa ancak programın yayımlanışı izin verirse ulaşır.
  Dışarıdaki bir posta hizmetiyle gönderebilirler ya da sunucu sahibi bu
  portları CelikPanel’in posta hizmetine geri verir." CelikPanel'in
  postası kurulu değilse, bu sunucuda posta kurmanın onu onlara bir posta
  kutusunun parolasıyla açacağını söyler. PHP'nin kendi `mail()` işlevi
  yeni bir PHP sitesinden göndermez: sunucunun `sendmail` programı,
  CelikPanel'in posta ayarlarının yerinde olduğu yerde, alpha.125'ten beri
  her site için olduğu gibi site hesaplarına kapalıdır ve sitenin koruması
  içinde zaten bir iletiyi teslim edemez; böyle bir site oturum açarak
  SMTP ile gönderir.

## Güncellemeden sonra ne beklenir

- **Kimsenin oturumu kapanmaz ve var olan hiçbir sitenin PHP'si yeniden
  başlatılmaz, yeniden yüklenmez ya da taşınmaz.** Güncelleme ve ilk açılış
  yalnız şunlara dokunur:
  - panelin yardımcısı açılışında sitelerin koruması için kendi yardımcı
    programlarını (`/usr/lib/celikpanel-sandbox/` içinde), sunucuda
    bulundukları yerde, bu sürüme getirir; sunucunun sahibinin oraya
    koyduğu bir kopya korunur; çalışan programlar çalışmayı sürdürür;
  - panelin açılışından yaklaşık üç dakika sonra posta engelinin dosyası ve
    bekçisi bu sürümün biçiminde yazılır, systemd birim dosyalarını iki kez
    yeniden okur (`systemctl daemon-reload`, sonra bekçinin zamanlayıcısı
    etkinleştirilirken bir kez daha) ve engelin tablosu bir kez
    yüklenir (`nft -f`; tablonun kurallarını tek adımda değiştirir ve
    kapsadığı programların listesini korur). Hiçbir program, zamanlanmış
    görev ya da site yeniden başlatılmaz ve önceden izin verilen hiçbir
    bağlantı reddedilmez.
- **Barındırılan bir sitenin ziyaretçisi neyi fark eder: hiçbir şeyi.**
  Güncelleme ya da ondan sonraki ilk açılış hiçbir web sunucusunu, PHP
  hizmetini, programı, veritabanını ya da zamanlanmış görevi yeniden
  başlatmaz ya da yeniden yüklemez.
- **Güncellemeden sonra oluşturulan bir PHP sitesi yeni biçimdedir.**
  Hizmeti kurulamazsa site oluşturulmaz ve yanıt nedenini ve kimin işlem
  yapacağını söyler, örneğin: "{domain} sitesi oluşturulmadı: sitenin
  kendi PHP hizmeti başlamadı ya da yanıt vermedi. Geride hiçbir şey kalmadı
  ve başka hiçbir siteye dokunulmadı. Yeniden deneyin. Yine olmazsa sunucu
  yöneticisi nedeni ayrıntılarda okur, giderir, sonra siteyi yeniden
  oluşturur." Eksik bir PHP-FPM programının, hizmete ait olup sunucuda
  zaten bulunan ve CelikPanel'in yazmadığı bir dosyanın, sunucunun
  kendisindeki bir nedenin ("Sunucu yöneticisi bu nedeni gidermeden yeniden
  denemek işe yaramaz") ve doğrulanamayan bir kaldırmanın (alan adı
  silinmek üzere listede kalır) kendi sözleri vardır. Bir sitenin
  sınırlarını tutamayan bir sunucu yeni sitelere ortak hizmeti vermeyi
  sürdürür ve panel yardımcısının günlüğü nedenini söyler.
- **İki biçim nasıl ayırt edilir.** Yeni biçimdeki bir site PHP sayfasında
  PHP'sinin kendine ait bir PHP hizmetinde çalıştığını söyler; yönetici
  hizmetin adını orada okur. Sunucuda böyle bir sitenin
  `/etc/systemd/system/celikphp-<numara>.service` ve
  `/etc/celikpanel-php/<numara>.conf` dosyaları vardır (`systemctl
  list-unit-files 'celikphp-*'` onları listeler). Ortak hizmetteki bir
  sitede ikisi de yoktur ve PHP sayfası bunu söylemez.
- **Şu anki sorunlar yeni biçimdeki bir site için neyi gösterebilir;** en
  çok dakikada bir okunur, her satır sitenin kendi sayfasını açar:
  - "{domain} sitesinin PHP’si çalışmıyor": hizmeti durdu, başarısız oldu
    ya da güvenlik acil durumu dışında başlaması engellendi. Yönetici
    sitenin PHP ayarlarını açar ve PHP sürümünün yanındaki Uygula'ya basar;
    CelikPanel hizmeti yeniden başlatır, sunucuyla birlikte yeniden
    başlamasını sağlar ve yanıt verdiğini denetler. Sitenin "hata veriyor"
    satırı o zaman bu nedeni söyler ve uyarı postası hizmet için `sudo
    systemctl status` ve `sudo journalctl -u` komutlarını verir.
  - "{domain} sitesinin PHP’si çalışıyor ama web sunucusu ona ulaşamıyor":
    web sunucusunun sitenin PHP'si için kullandığı yer yok ya da o hizmetin
    kendisine ait değil. Ona hiçbir şey bağlanmaz ve hiçbir şey
    değiştirilmez; sitenin PHP sayfaları hata verir ve başka hiçbir sitenin
    PHP'sine ulaşılmaz. Yönetici sürümün yanındaki Uygula'ya basar; bu o
    hizmeti bir kez yeniden başlatır ve yerini yeniden denetler.
  - "{domain} sitesinin PHP’si sunucuda değiştirilmiş bir dosyadan
    çalışıyor" (bir uyarı): yönetici değişikliği korur ya da CelikPanel'in
    metni sunucuda yerine konur ("Bilinen sınırlar" bölümüne bakın), sonra
    Uygula'ya basar.
  - Ek dosyalarla aynı uyarı ("Güncellemeden önce" bölümüne bakın): işlemi
    sunucunun sahibi, sunucuda yapar.
- **Uygula başarının yanında neyi yanıtlayabilir:** değiştirilmiş bir
  dosyanın korunduğunu; hizmetin çalıştığını ama ulaşılamadığını ve bir kez
  yeniden başlatıldığını; sınırların ayarlarınızla doğrulanamadığını ve
  neyin başarısız olduğunu; ve: "Bu sitenin PHP’si başlatılmadı: sunucu,
  sitenin PHP’sinin istekleri aldığı yerde CelikPanel’in koymadığı bir şey
  buldu ve web sunucusunu ona bağlamayı reddetti. Sunucu yöneticisi bunu
  sunucuda gidermeden Uygula’ya yeniden basmak işe yaramaz (ayrıntılar ne
  bulunduğunu söyler); sonra sitenin PHP sürümünü yeniden uygulayın."
- **Bir PHP sürümündeki güvenlik acil durumu** o sürümdeki yeni biçimli
  sitelerin hizmetlerini durdurur ve sunucu yeniden başladığında
  başlamalarını engeller; kilitlenmezler, bu yüzden sunucunun sahibi
  birini yine elle başlatabilir. Acil durumun sonucu bunu söyler. Acil
  durum sürdükçe o sürümün yanındaki Uygula şunu söyler: "Bu sitenin
  PHP’si, PHP sürümünde bir güvenlik sorunu olduğu için durduruldu ve
  başlaması engellendi; bu yüzden CelikPanel onu yeniden başlatmadı ve
  hiçbir şey değiştirilmedi. Burada site için başka bir PHP sürümü seçin,
  sonra Uygula’ya basın: sitenin PHP’si o sürümde yeniden başlar." Bunu
  tek basış yapar: acil durumun tutmadığı bir sürümde hizmet, acil
  durumdan önce sunucuyla birlikte başladığı yerde yine sunucuyla
  birlikte başlar ve ondan önce çalıştığı yerde başlatılır; acil durumdan
  önce durmuş olan durmuş kalır. Acil durumun tuttuğu bir sürümü seçmek
  reddedilir: "{name} bu sunucuda güvenlik için geri çekildi. Başka birini
  seçin. Hiçbir şey değişmedi." O sürümde yeni bir PHP sitesi aynı sözlerle
  reddedilir. Bu, acil durumun sürümü tuttuğu anın kendisinde de geçerlidir:
  o sürümün yanındaki Uygula, onun seçilmesi ve onda yeni bir site ya önce
  biter ve acil durum o sitenin hizmetini de durdurur, ya da hiçbir şey
  değiştirilmeden reddedilir (yeni bir site şu sözlerle: "{domain} sitesi
  oluşturulmadı: bu sunucu, sunucunun kendisindeki bir nedenle sitenin
  kendi PHP hizmetini kurmayı reddetti. Geride hiçbir şey kalmadı ve başka
  hiçbir siteye dokunulmadı."). Acil durumun bitmesi ondan önce çalışanları
  bağlantılarınızla birlikte yeniden başlatır; bir sürüm değişikliğinin tam
  o anda o sürüme taşıdığı bir sitenin hizmeti de buna dahildir. Sonucu
  başlattıklarını ve bunlardan ayrı olarak, acil durumdan önce çalışmadığı
  için durmuş bıraktıklarını adlandırır; acil durumun kaydında olmadığı için
  başlatmadığı, bir siteye ait hizmeti ayrıca durdurulmuş bırakılmış olarak
  ve devam yoluyla söyler: "Sitenin PHP sürümünün yanındaki Uygula onu
  başlatır." ("Bilinen sınırlar" bölümüne bakın).
- **Sunucuda sahibi tarafından kapatılmış bir PHP sürümü** (ortak PHP-FPM
  hizmeti maskelenmiş, panelin hiçbir güvenlik acil durumu onu tutmazken)
  güvenlik için geri çekilmiş diye anılmaz. PHP'si kendine ait bir hizmette
  çalışan bir site için onun yanındaki Uygula ve onun seçilmesi
  reddedilir: "Seçilen PHP sürümü bu sunucuda kapalı; bu yüzden hiçbir şey
  değiştirilmedi ve site kendi PHP sürümünde kalıyor. Başka bir sürüm
  seçin ya da sunucu yöneticisinden onu yeniden açmasını isteyin
  (ayrıntılar sunucunun ne bildirdiğini söyler)." Yöneticinin ayrıntıları
  sunucunun bildirdiğini taşır. Böyle bir sürümde yeni bir PHP sitesi
  oluşturulmaz: "bu sunucu, sunucunun kendisindeki bir nedenle sitenin
  kendi PHP hizmetini kurmayı reddetti".
- **Sürümün ortak PHP hizmeti durduğunda ya da yeniden başladığında**
  (sunucunun sahibi, bir paket yükseltmesi), o sürümdeki yeni biçimli
  siteler onunla birlikte durur ya da yeniden başlar ve onun başlaması
  onları yeniden başlatır. Açılan ya da kapanan bir eklenti ya da
  sunucunun PHP ayarlarının değişmesi onları, en çok sekizi birden,
  kesintisiz yeniden yükler. CelikPanel'in yapmadığı, on dakikada ondan
  fazla yeniden başlatma bir sitenin hizmetini durdurur; o zaman bu bir Şu
  anki sorunlar satırıdır ("Bilinen sınırlar" bölümüne bakın).

## Bu sürüm neye karşı korumaz

- **Güncellemeden önce var olan PHP siteleri** PHP'lerini eskisi gibi
  sürümün ortak hizmetinde, sınırlarının ve korumalarının dışında tutar. Bu
  sürüm onları taşımaz.
- **Yeni bir PHP sitesinin PHP'sinin hâlâ ulaşabildikleri:** bu sunucunun
  geri döngü adreslerindeki hizmetler ve gizlenmemiş soketleri
  (veritabanları, kuruluysa Redis ya da Memcached, öbür sitelerin
  programlarının geri döngü portları) ve dış adresler. `/etc/passwd` ve
  `/etc/nginx` ile `/var/log/nginx` içindeki klasörlerin adları ona okunur
  kalır; öbür hesapların süreçleri ondan gizlidir. Bu sürüm bir sitenin
  sunucunun içinde ulaşabildiklerinden başka hiçbir şeyi sınırlamaz.
- **Sunucunun sahibinin bir sitenin hesabına elle eklediği bir grup** o
  sitenin PHP hizmetine ve kurucu ve WordPress adımlarına geçer: systemd
  onlara hesabın gruplarını verir ve bunları bırakmanın bir yolunu sunmaz.
  CelikPanel'in bir site hesabına verdiği tek grup hiçbir dosya açmaz.
- **Bir sitenin kendi programları yalnız kendi kurucu adımını yanlış
  etiketleyebilir:** sitenin sayaçlarını paylaşırlar ve kendi çıkış
  durumlarını seçerler; böylece o adımın sitenin bellek ya da süreç sınırı
  ya da kendi programı yüzünden bittiği okunmasını sağlayabilirler;
  "başlatılamadı" yine sunucunun kendi satırını ister ve başka hiçbir
  sitenin adımına dokunulmaz.
- **Node.js ve Python uygulamaları** sistemin ileti yolu üzerinden
  sunucunun hizmetlerinin ayarlarını, aralarında bir kurucu adımının komut
  satırını da hâlâ okuyabilir; bu komut satırlarında hiçbir gizli bilgi
  yoktur. Yeni bir PHP sitesinin PHP'si ve adımları okuyamaz.
- **Dışarıdaki bir hizmet üzerinden posta,** bir sitenin kodunun dışarıdaki
  her sunucunun 465 ve 587 numaralı portlarına ulaşabilmesi ve orada,
  internetteki her makinenin yapabildiği gibi, parola deneyebilmesi
  demektir; bu, hizmet sağlayıcının işidir.
- **Bu sunucunun adresinden 465 ya da 587 üzerinden oturum açmadan posta
  kabul eden bir sunucu** (bu makinedeki, köprüsü üzerinden ulaşılan bir
  posta kapsayıcısı, yerel ağdaki bir aktarıcı, adrese göre yetki veren bir
  sağlayıcı) artık bir site tarafından posta göndermek için kullanılabilir.
  Sahibi ona oturum açma zorunluluğu koyar.
- **Bir kapsayıcının burada yayımladığı bir port** (465 ya da 587), bir
  site tarafından köprü adresinden ya da sunucunun açık adresinden ulaşılır;
  onu kapsayıcının kendi oturum açma zorunluluğu korur.
- **Sunucunun arabirimlerinden birinde olmayan bir açık adres** (birçok
  bulutta olduğu gibi sağlayıcının bire bir eşlediği bir adres) ya da kendi
  trafiğini ayrı bir yönlendirme tablosundan geçiren bir sunucu: orada bir
  site bu sunucunun kendi 465 ve 587 numaralı portlarına her internet
  istemcisi gibi, ama kaynak olarak bu sunucunun kendi adresiyle ulaşır.
  Burada o adrese güvenen bir posta hizmeti ya da güvenlik duvarı bu
  portlarda sitelere de güvenir. Sunucunun kendi açık adresini güvenilir
  olarak yazmayın. 25 numaralı port orada kapalı kalır.
- **Sunucunun sahibinin kurduğu bir yönlendirme** (başka bir porta
  yönlendirilen 25 numaralı port ya da yerel bir dinleyiciye yönlendirilen
  dış trafik) vardığı yerde değerlendirilir. 25, 465 ve 587 dışındaki
  portlar (örneğin 2525) ve bir sağlayıcının HTTP arabirimi üzerinden
  gönderilen posta hiçbir zaman kapsanmadı.
- **alpha.156 notlarının "Bu sürüm neye karşı korumaz" bölümündeki maddeler
  olduğu gibi kalır:** veritabanı araçlarının programlarına kendi
  soketlerinden ulaşmak; root ve web sunucusunun hesabı araçların
  anahtarını okuyabilir; nginx durmuşken araçların yerel adresinde başka
  bir hesap; anahtarı isteyen biçim geri alınırken gönderilen istekler;
  CelikPanel'in ret metniyle yanıt veren, sahibe ait bir araç dosyası; ve
  orada sayılan önceki notların maddeleri
  ([alpha.156 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.156.tr.md)).

  Bu ana makine adı yalnız panel için kullanılmalıdır.

## alpha.156'ya dönmek

- **Başarısız olan bir güncelleme kendiliğinden alpha.156'ya döner.** O
  zaman yeni biçimde hiçbir PHP sitesi oluşturulmamıştır ve posta engeli
  alpha.156'nınki olarak kalır.
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel geri dönüş yolu
  sunmaz; sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi
  reddeder.
- **alpha.156'yı elle geri getirmeyin.** Geri getirilirse:
  - **Yeni PHP siteleri hizmet vermeyi sürdürür.** Hizmetleri, alpha.156'nın
    ne yazdığı ne de kaldırdığı kendi dosyalarından başlamayı, yeniden
    başlamayı ve sunucunun yeniden başlamasından sonra geri gelmeyi
    sürdürür.
  - **alpha.156 böyle bir siteyi gösterir ve PHP'sinin her değişikliğini ve
    silinmesini reddeder,** hizmeti kaldıran komutlarla birlikte. PHP
    ayarları sayfası hiçbir havuz göstermez, havuz sayfası bir sunucu
    hatasıyla yanıt verir,
    bir paketin düşürülen bir sınır önizlemesi onu adıyla söylemez ve bir
    uygulamanın yükleme boyutu sıfır okunur; sitenin hiçbir şeyi
    değiştirilmez. Bu sürümü yeniden kurmak bu ekranları geri getirir. Elle
    bir işlem gerekmez.
  - **alpha.156'nın bir güvenlik acil durumu böyle sitelerin kullandığı bir
    PHP sürümünü tutarken sunucuyu** önce şu adım olmadan **yeniden
    başlatmayın:** alpha.156'nın kilidi bu sitelerin hizmetlerini durdurur
    ama başlamalarını engellemez; bu yüzden bir yeniden başlama onları
    kilitli sürümde başlatır ve alpha.156 bununla ilgili hiçbir şey
    göstermez. Böyle bir kilit sürdükçe sunucunun yöneticisi o sürümdeki
    her site için `sudo systemctl disable --now celikphp-<numara>`
    çalıştırır (`grep -l "php-fpm<sürüm> "
    /etc/systemd/system/celikphp-*.service` onları listeler); acil durum
    bittikten sonra `sudo systemctl enable --now celikphp-<numara>` her
    birini yeniden başlatır.
  - **Bu sürümün acil durumu bir PHP sürümünü tutarken geri dönmek:**
    alpha.156'nın kilit açması bu sitelerin hizmetlerini yeniden başlatır
    ama sunucuyla birlikte başlamalarını sağlamaz; bu yüzden bir sonraki
    yeniden başlamadan sonra durmuş kalırlar: `sudo systemctl enable --now
    celikphp-<numara>`. Elle eklediğiniz ve bu sürümün kilidinde kaydettiği
    bağlantıları alpha.156 geri koymaz: `sudo systemctl add-wants <hedef>
    celikphp-<numara>.service` (ya da `add-requires`), ya da yeniden ileri
    gelindikten sonra sitenin PHP sürümünün yanındaki Uygula.
  - **Böyle bir sitenin kurucuları ve WordPress araçları,** alpha.156'da
    her site için olduğu gibi yeniden sitenin sınırlarının dışında çalışır.
  - **Posta:** sitelerin programları, zamanlanmış görevleri ve bu PHP
    hizmetleri, alpha.156'nın açılışından sonraki ilk adımı kendi posta
    engelini yazdığında başka sunucuların 465 ve 587 numaralı portlarında
    yeniden reddedilir; o zamana kadar bu sürümün tablosu yüklü kalır.
    Kimsenin bir şey yapması gerekmez. Bundan sonra engelin tablosu
    kaldırılırsa (örneğin `nft flush ruleset` ile) alpha.156'nın bekçisi
    onu yeniden yükler, ama çalışan yeni biçimli bir PHP hizmetini o
    hizmetin bir sonraki başlamasına kadar yeniden içine almaz; `sudo
    systemctl restart celikphp-<numara>` bunu hemen yapar.
  - **Geride kalanlar zararsızdır:** bağlantılarınızın kaydı, korunan bir
    dosyanın yanındaki bir `.celikpanel-pending` dosyası,
    `/etc/celikpanel-php` ve kurucu adımlarının betik klasörü.
- **CelikPanel kaldırılırsa** yeni biçimli bir sitenin hizmeti ve ayar
  dosyası kalır ve site PHP sunmayı sürdürür.

## Bilinen sınırlar

- **Güncellemeden önce var olan PHP siteleri** bu sürümle kendilerine ait
  bir hizmete **taşınmaz**: PHP'leri sürümün ortak hizmetinde, sitenin
  sınırlarının ve korumasının dışında kalır, kurucuları ve WordPress
  araçları eskisi gibi çalışır.
- **Sitenin kartı** sitenin PHP hizmetini listelemez; rakamları onu içerir,
  çünkü sitenin sınırları içinde çalışır.
- **Yarıda kalan bir sürüm değişikliği** (panelin yardımcısının ortasında
  çökmesi) sayfanın gösterdiği sürümü çalışandan farklı bırakabilir ve
  bunu hiçbir şey göstermez. Yol: sayfanın gösterdiği sürümü yeniden seçin;
  hâlâ öbür sürümde çalışan bir PHP onu bir sonraki yeniden başlamasında
  alır (`sudo systemctl restart celikphp-<numara>`).
- **On dakikada on başlama.** Sürümün ortak PHP hizmetinin her yeniden
  başlaması o sürümdeki yeni biçimli siteler için bir başlama sayılır.
  CelikPanel kendi yeniden başlatmalarından önce sayacı sıfırlar; onun
  yapmadığı yeniden başlatmalar (sunucunun sahibininkiler, bir paket
  yükseltmesininkiler ve yalnız bir PHP-FPM hizmeti olan bir sistemde bir
  paket adımından sonra o tek hizmetin yeniden başlatılması) sıfırlanmaz.
  On dakikada ondan fazlasından sonra sitenin hizmeti durmuş kalır, Şu anki
  sorunlar bunu gösterir ve Uygula onu yeniden başlatır.
- **Başka bir PHP sürümünün kendi klasörüne eklediğiniz bir bağlantı**
  Uygula, bir sürüm değişikliği ve acil durumun kilidi tarafından kaldırılır
  ("Güncellemeden önce" bölümüne bakın).
- **Acil durum bittiğinde durdurulmuş bırakılan, bir siteye ait PHP
  hizmeti.** Acil durum bir sürümü tutarken, bir sürüm değişikliğinin o
  sürüme henüz taşıdığı bir sitenin hizmetini panel kaydedemediyse
  (panelin veritabanı kaydı reddetti ya da uzun bir sürüm değişikliği hâlâ
  sürerken panelin sunucuya çağrısı zaman aşımına uğradı), acil durumun
  adımı yeniden denenir ama o hizmeti kaydetmek için artık bulamaz. Acil
  durumun bitmesi onu o zaman durdurulmuş bırakır ve bunu söyler ("left
  stopped"); sitenin PHP sürümünün yanındaki Uygula onu başlatır.
- **Yeni başlamasını, sitenin PHP'sinin istekleri aldığı yerde bulduğu bir
  şey yüzünden sunucunun reddettiği bir sürüm değişikliği,** Uygula'nın o
  durum için sözleriyle değil, başarısız bir sürüm değişikliği olarak
  yanıtlanır (önceki sürüm geri konur).
- **Sunucu, bir siteye ait PHP hizmetini o yerde bulduğu bir şey yüzünden
  başlatmayı reddettikten sonra Uygula** (laboratuvarda sitenin hesabına
  ait bir program oraya yazmayı sürdürürken görüldü), PHP-FPM'in
  CelikPanel'in havuz metnini kabul etmediğini söyleyebilir; oysa neden
  havuz metni değildir; panelin yardımcısının günlüğü klasörü adlandırır.
  Neden ortadan kalktıktan sonra Uygula'ya iki kez basmak gerekebilir: ilk
  basış o yeri temizler, ikincisi hizmeti başlatır.
- **Bir kurucu adımının süreç sınırı** sitenin sayaçlarından okunur:
  sitenin PHP hizmeti süreç sınırına ulaşmışken başarısız olan bir adım
  süreç sınırı yüzünden durdurulmuş olarak bildirilir.
- **Bir WordPress aracı üzerinde çalışırken bir alan adını silmek** önce o
  işi durdurur. Bir uygulama kurulurken ya da kaldırılırken silme
  reddedilir: "Hiçbir şey silinmedi: {domain} üzerinde şu anda bir
  uygulama kuruluyor ya da kaldırılıyor. Bu iş bitene kadar bekleyin
  (sitenin Uygulamalar sekmesi gösterir), sonra alan adını yeniden silin."
- **25 numaralı port ve PHP'nin `mail()` işlevi** yeni bir PHP sitesinden
  göndermez ("Güncellemeden önce" bölümüne bakın).
- **`LOAD DATA LOCAL INFILE` satırı olan bir MariaDB dökümü** geri
  yüklenirken, kopyalanırken ya da içe aktarılırken o satırda başarısız
  olur.
- **Şu anki sorunlar satırları** en çok bir dakikalık bir okumadan gelir;
  sitenin PHP sayfası durmuş bir hizmeti hemen yeniden okur.
- **Daha yeni bir sürümün yarıda bıraktığı bir site PHP taşıması**
  olduğu gibi korunur: bu sürüm onu ne bitirir ne geri alır ve bitene
  kadar başka hiçbir site onun sınırlarına taşınmaz. Sitenin kartı ve Şu
  anki sorunlar bunu söyler.
- **Bir siteye ait PHP hizmeti güvenlik acil durumu sırasında elle
  etkinleştirildiyse ya da biri başlayamıyorsa acil durumu bitirmek.**
  Yeniden açma o zaman ilk adımında durur ve o PHP sürümünün bütün siteleri
  bakım sayfasında kalır. Sözler hizmeti adlandırır ve önce kaldırılmış bir
  paketin yeniden kurulmasını ekler; oysa buradaki neden bu değildir. Devam
  et yeniden açmayı bitirir; acil durum sırasında elle etkinleştirilen bir
  hizmet, systemd'nin başlattığı gibi çalışır halde bırakılır. Bir siteye
  ait hizmet başlayamadığında sonuç onu yine de "started as before"
  arasında sayabilir ve o sitenin PHP sayfaları, neden ortadan kalktıktan
  sonra sitenin PHP sürümünün yanındaki Uygula onu başlatana kadar hatayla
  yanıt verir.
- **Elle durdurulmuş ama etkin bırakılmış, yeni bir PHP sitesine ait
  hizmet,** sürümün ortak PHP hizmeti her başladığında ya da yeniden
  başladığında, örneğin paketinin yeniden kurulması ya da yükseltilmesi
  onu yeniden başlattığında, yeniden başlar: etkin bir hizmet o ortak
  hizmetle birlikte başlar (`WantedBy=`). Durmuş kalması için: `sudo
  systemctl disable --now celikphp-<numara>`. Sitenin PHP sürümünün
  yanındaki Uygula onu yeniden etkinleştirir ve başlatır.
- **Yeni bir PHP sitesinin kendi dosyaları için "CelikPanel’in metnini
  al".** Sunucunun sahibi sitenin PHP ayar dosyasını
  (`/etc/celikpanel-php/<numara>.conf`) ya da birimini değiştirdiyse "{domain}
  sitesinin PHP’si sunucuda değiştirilmiş bir dosyadan çalışıyor" uyarısı
  sitenin yapılandırma dosyalarını açar, ama orada "CelikPanel’in metnini
  al" reddedilir ve değiştirilmiş bir birim hiç gösterilmez. Yol, sunucuda:
  CelikPanel kendi metnini değiştirilen dosyanın yanında
  `<dosya>.celikpanel-pending` olarak saklar; sunucunun sahibi onu
  değiştirilen dosyanın üzerine kopyalar (örneğin `sudo cp
  /etc/celikpanel-php/<numara>.conf.celikpanel-pending
  /etc/celikpanel-php/<numara>.conf`) ya da değiştirilen dosyayı kaldırır,
  sonra sitenin PHP sürümünün yanındaki Uygula'ya basar. Uyarı bir sonraki
  okumada gider; çalışan bir hizmet değiştirilmiş ayarları bir sonraki
  başlamasına kadar koruyabilir (`sudo systemctl restart
  celikphp-<numara>`).
- **Panelin yardımcısının yeniden başlamasıyla yarıda kalan bir uygulama
  kurulumu.** Katalogdan bir uygulama yeni bir PHP sitesine kurulurken
  panelin yardımcısı yeniden başlarsa düğmeye basış yalnız "internal server
  error" yanıtını alır ve sitenin Uygulamalar sekmesi Kurulumu tekrar
  dene'yi sunar. Tekrar deneme o zaman veritabanı doldurulmamış olsa da
  uygulamayı kurulmuş olarak bildirebilir (laboratuvarda PrestaShop ile
  görüldü; mağaza sonra hatayla yanıt verdi). Yol: sitenin Uygulamalar
  sekmesinde uygulamayı veritabanıyla birlikte kaldırın, sonra yeniden
  kurun.
- **Sunucuda hâlâ duran sitelerden daha eski bir yedekten geri yüklenen
  panel veritabanı.** Yeni bir site o zaman böyle bir sitenin numarasını
  alabilir. O site kendi hizmeti olan bir PHP sitesiyse yeni sitenin
  oluşturulması reddedilir ve o hizmete, ayarlarına ve unit dosyasına
  dokunulmaz. Reddedilen oluşturmanın temizliği yine de sunucunun o
  numara altında eski site için tuttuklarını, sınır dosyasını ve
  zamanlanmış görevlerinin zamanlayıcılarını kaldırır ve onun çalışmakta
  olan bir uygulama adımını durdurur; "başka hiçbir siteye dokunulmadı"
  sözü o durumda doğru değildir. Panelin veritabanı sunucudaki her siteyi
  bilene kadar yeni site oluşturmayın.
- **Veritabanı araçları,** alpha.156 notlarındaki gibi: panelin adımı bir
  açılıştan sonra çalışana kadar araçların yerel web sunucusu sunucudaki
  her hesabı yanıtlar; nginx durmuşken başka bir hesap araçların yerel
  portunu alabilir; başarısız bir açılıştan sonra nginx yeniden
  açılamayabilir (öbür program durdurulduktan sonra `sudo rm
  /run/celikpanel-webmail.sock`, sonra `sudo systemctl start nginx`);
  değişiklikten sonraki ilk form panelin "henüz kabul etme" sayfasını bir
  kez alabilir; bir yeniden yüklemenin hemen ardından Tekrar dene bir kez
  daha sorabilir; PHP'nin yüklenen dosyalar için kendi sınırı geçerlidir;
  hiç olmadığı yere yazılan bir araç dosyası 1 MB alır ve panelin bir
  sonraki açılışına kadar 60 saniye bekler; sahibe ait bir araç dosyası
  yalnız paneli yanıtlar hale getirilmez ve Şu anki sorunlar'ın onun için
  gösterdiği satırlar orada anlatıldığı gibidir.
- **Araç pencereleri,** alpha.156 notlarındaki gibi: yalnız okuyan biri boşta
  kalma ayarından sonra oturumdan çıkarılır; getirme üst verisi göndermeyen
  bir tarayıcı ve etkinlik betiği almayan bir araç sayfası, biri çalışırken
  boşta kalma ayarıyla biter; kapanan bir pencerenin nedeni 24 saat
  saklanır ve yalnız pencerenin açıldığı adreste söylenir; bir tarayıcıda
  bir seferde bir araç; bir açılıştan sonraki ilk dakikalar ve sunucunun
  sahibinin yeniden kapattığı 1924 numaralı port; boşta kalma sonu
  sözleri çoğu zaman görülmez.
- alpha.156'nın açık listesi, bu sürümün kapatmadığı yerde açık kalır
  ([alpha.156 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.156.tr.md)).
  PHP'si kendine ait bir hizmette çalışan bir sitenin okunabildiği ama
  değiştirilemediği ve acil durumun böyle bir sitenin hizmetini bir yeniden
  başlamada durdurulmuş tutmadığı sınırlarını bu sürüm kapatır.

## Laboratuvarda denenenler

Laboratuvar denetimi bitti: iki deneme sunucusunda, bir Debian 13 ve bir
Ubuntu 24.04 sunucusunda, 4 Aralık 2026'da yaklaşık 05:10 ile 06:55 UTC
arasında ve yaklaşık 07:10 ile 09:05 UTC arasında iki tur. İlk tur iki
sunucuyu alpha.156'dan bu sürümün bir derlemesine güncelledi; ikinci tur
onları o derlemeden bu sürümün daha sonraki bir derlemesine güncelledi. Her
sunucuda bir yönetici, bir bayi ve bir müşteri giriş yapmıştı; her
güncelleme panelin kendi güncelleme sayfasından yapıldı. Aşağıdaki sayılar
ölçülenlerdir.

- **Güncelleme** paneli düğmeye basıldıktan 70 ile 75 saniye sonra geri
  getirdi ve her sayfa bittiğini kendiliğinden, giriş formu göstermeden
  söyledi. Kimsenin girişi kapanmadı: bayinin ve müşterinin açık sekmeleri
  sonraki sayfalarıyla devam etti. nginx, PHP-FPM, MariaDB, PostgreSQL ve
  sitelerin programları ana süreçlerini ve başlama zamanlarını korudu ve
  günlüklerine hiçbir satır yazmadı; var olan sitelerin PHP sayfaları
  önceki değerlerin aynısını gösterdi; hiçbir siteye ait PHP hizmeti ve
  onun dosyalarından hiçbiri ortaya çıkmadı. Dışarıdan bir okuyucu her
  sunucunun barındırılan bir sitesini yaklaşık saniyede bir sordu ve
  güncelleme boyunca her site için 403 yanıtın hepsini aldı. Daha sonraki
  sunucu yeniden başlatmaları boyunca yalnız her sunucu kapalıyken
  yanıtları kaçırdı ve Debian sunucusundan, açılırken nginx sürümün ortak
  PHP hizmeti hazır olmadan yanıt verdiği için, bir hata yanıtı aldı.
- **Posta engeli** her sunucuda panelin açılışından üç dakika bir saniye
  sonra, bu sürümün biçiminde bir kez yazıldı; systemd o sırada birim
  dosyalarını iki kez okudu ("Güncellemeden sonra ne beklenir" bölümüne
  bakın). Ardından var olan sitelerin PHP'si güncellemeden önce ulaştığı
  posta portlarının tam aynısına ulaştı.
- **Her sunucuda bir müşterinin açtığı yeni bir PHP sitesi** kendine ait,
  sitenin hesabıyla ve sitenin sınırları içinde çalışan bir PHP hizmeti
  aldı ve sayfası nginx üzerinden yanıt verdi. O hizmetin kesintisiz
  yeniden yüklenmesi ve müşterinin sitenin PHP sınırlarını kaydetmesi
  (yükleme boyutu 2 MB'tan 3 MB'a) ana sürecini korudu ve sayfası hemen
  yanıt verdi; sürümün ortak PHP hizmetine ve nginx'in ana sürecine
  dokunulmadı. İki sunucu yeniden başlatıldıktan sonra yeniler dahil her
  sitenin hizmeti kendiliğinden başladı ve barındırılan her site dışarıdan
  yanıt verdi. Yeni bir site açıldıktan sonraki ilk panel açılışında o
  sitenin web sunucusu dosyası bir kez daha, nginx'in bir kez kesintisiz
  yeniden yüklenmesiyle yazıldı; bu sırada hiçbir yanıt kaybolmadı.
- **Katalogdan WordPress** müşteri tarafından her sunucudaki yeni siteye
  kuruldu (WordPress 7.1.5, 37 ile 39 saniyede) ve tarayıcıda ayarlandı;
  Ortam Kütüphanesi'ne yüklenen bir resim saklandı ve sonra nginx
  tarafından sunuldu. Kurucunun adımı sitenin hesabıyla, sitenin sınırları
  ve koruması içinde çalıştı. Bir WordPress oturumu sitenin PHP
  ayarlarının kaydedilmesi boyunca açık kaldı. Sitenin PHP'si web
  sunucusunun grubuyla çalışan bir program yapamadı: denenen her yol
  set-group-ID bitini düşürdü ya da onu yalnız grubun çalıştırma izni
  olmayan bir dosyada bıraktı; böyle bir dosya kimseye grubu vermez ve
  hesap onu sonradan değiştiremedi; yaptığı bir set-user-ID programı
  sitenin kendi hesabıyla çalıştı ve hiçbir şey kazanmadı; sistemin bir
  dosyasına sabit bağlantı reddedildi.
- **Sınır ve ayakta kalma.** Bir kurucu adımının ve bir WordPress aracı
  adımının içinden 25 numaralı port geri döngü adresinde ve iki sunucunun
  adreslerinde reddedildi, veritabanı araçlarının yerel web sunucusu adımı
  geri çevirdi, başka hesapların ev klasörleri ve sitelerin PHP ayarlarının
  klasörü okunamadı ve aynı anda çalışan iki kurucu adımı birbirinin
  dosyalarını görmedi. Bir sitenin PHP'sinden başlatılıp 2816 MB'ı aşan
  bir süreç, sitenin bellek sınırında (o planda 3 GiB) çekirdek tarafından
  sonlandırıldı; sitenin PHP hizmeti aynı ana süreçle ayakta kaldı ve
  sayfaları hemen yanıt verdi. PHP 8.4 paketinin yeniden kurulması sürümün
  ortak hizmetini ve onunla birlikte sitelere ait hizmetleri yeniden
  başlattı; ardından her site yanıt verdi.
- **Güvenlik acil durumu** iki sunucuda: kilit önce sitelere ait
  hizmetleri, en son ortak PHP hizmetini, ilki durduktan 2,5 saniye
  (Debian) ve 1,8 saniye (Ubuntu) sonra durdurdu ve sürümün sitelerini
  bakım sayfasına aldı (Debian sunucusunda 10, Ubuntu sunucusunda 7, daha
  sonraki bir denetimde 33). Kilit altındayken sunucunun yeniden
  başlatılması boyunca hepsi durmuş kaldı ve siteler bakım sayfasında
  kaldı. Kilitli sürümün yanındaki Uygula, müşteri ve yönetici tarafından,
  "Güncellemeden sonra ne beklenir" bölümünde aktarılan sözlerle
  reddedildi ve hiçbir şey başlatmadı. Acil durumu bitirmek Ubuntu
  sunucusunda 7 saniye, 31 site hizmetiyle 36 saniye sürdü: önce ortak
  hizmet başladı, sonra kilitten önce çalışan her site hizmeti; kilitten
  önce durmuş olan durmuş kaldı, çalışırken elle devre dışı bırakılan biri
  çalışmayı sürdürdü ve devre dışı kaldı, sahibin elle eklediği
  bağlantılar klasörleriyle geri geldi (biri adında systemd'nin kaçış
  karakterleriyle) ve hiçbir site bakım sayfasında bırakılmadı. Daha
  sonraki derlemede sonuç başlattığı hizmetleri ve ayrıca "unlocked,
  stopped as before the lock: …" satırını adlandırdı. Geri konamayan bir
  bağlantı, onu yeniden yapan komutla adlandırıldı ve engel kalkınca
  Uygula onu geri koydu. İkinci bir PHP sürümü kuruluyken: tek bir Uygula
  bir siteyi kilitli sürümden ona, sahibin bağlantılarıyla taşıdı; kilit
  başlarken basılan bir Uygula önce bitti ve kilit sonra o hizmeti de
  durdurdu; bir sürüm değişikliği ve hedef sürümün kilidi aynı anda, iki
  sırada da, kilitli sürümde çalışan hiçbir hizmet bırakmadı. Panelin
  yardımcısı öldürülerek yarıda kesilen bir acil durum bitişi, yardımcı
  geri geldikten yaklaşık bir dakika sonra kendiliğinden aynı sonuçla
  bitti.
- **Bir güncellemenin bozuk bir derlemesi** (laboratuvarda başarısız
  olacak biçimde yapıldı, Ubuntu sunucusunda, alpha.156'dan) sunucuyu
  düğmeye basıldıktan 79 saniye sonra kendiliğinden alpha.156'ya döndürdü.
  Bu sürümden hiçbir şey kalmadı: siteye ait PHP hizmeti yok, onun
  dosyalarından hiçbiri yok ve posta engeli alpha.156'nınki. Güncelleme
  sayfası güncellemenin denendiğini ve geri alındığını söyledi.
- **Elle geri dönmek:** kurucu, alpha.156'nın imzalı değerleri verildiğinde
  de alpha.156'yı bu sürümün üzerine koymayı reddetti. Laboratuvarda
  alpha.156'nın programları yerine konunca yeni site WordPress'i ve
  yüklenen resmi sunmayı sürdürdü, alpha.156 PHP'sinin değiştirilmesini
  kendi sözleriyle reddetti ve hiçbir şeyi değiştirmedi, havuz sayfası
  sunucu hatasıyla yanıt verdi ve sitenin hizmeti yeniden başladı ve
  sunucunun yeniden başlatılmasından sonra kendiliğinden geri geldi.
- **Sahibin eli:** sunucunun sahibinin değiştirdiği, bir siteye ait
  hizmetin ayar dosyası ve birimi Uygula tarafından korundu: hizmet
  onlardan çalıştı, Uygula bunu söyledi ve Şu anki sorunlar uyarıyı
  gösterdi (geri dönüş yolu için "Bilinen sınırlar" bölümüne bakın).
  Sahibin `add-wants` bağlantıları Uygula ve bir sürüm değişikliği boyunca
  kaldı. CelikPanel'in başka bir sürümün klasöründe kalan kendi bağlantısı
  kaldırıldı; sahibin oradaki bir dosyası, o sürümün başlamasının sitenin
  hizmetini de başlatabileceğini söyleyen bir satırla bırakıldı. Sahibin
  ek dosyalarından boş bir klasör ve korumayı koruyan biri hiçbir şeyi
  değiştirmedi ve `systemctl set-property` ile konan bir bellek sınırı
  kabul edildi; korumayı zayıflatan biri korundu, hizmet çalışmayı
  sürdürdü, Uygula ve sunucunun sahibi için Şu anki sorunlar'daki bir
  satır neyin başarısız olduğunu söyledi ve dosyaları adlandırdı; sahip
  onları kaldırınca satır kendiliğinden gitti. Sitenin soketi elle
  kaldırılınca sayfası hatayla yanıt verdi; Uygula hizmeti bir kez yeniden
  başlattı ve sayfa yanıt verdi; ikinci bir basış hiçbir şeyi yeniden
  başlatmadı. Panel ve yardımcısı kaldırılıp sunucu yeniden başlatılınca
  her sitenin hizmeti, PHP-FPM, nginx, MariaDB ve posta engeli açıldı ve
  WordPress ve yüklenen resmi dahil her site yanıt verdi.
- **Bir sitenin değişiklikleri:** çalışan bir sitenin sürüm değişikliği
  hizmetini yeni sürümde, sahibin bağlantılarıyla bir kez yeniden
  başlattı; durmuş bir sitenin sürüm değişikliği onu başlatmadan geçirdi
  ve yanıt bunu söyledi. Bir PHP uzantısını kapatmak ve sunucunun PHP
  ayarlarını değiştirmek önce sürümün ortak hizmetini, sonra o sürümün
  çalışan site hizmetlerini kesintisiz yeniden yükledi, ana süreçleri
  korundu; durmuş olan durmuş kaldı. Bir sitenin PHP ayarlarını kaydetmek
  yalnız o sitenin hizmetini yeniden yükledi. Bir siteyi PHP'den statiğe
  ve geri çevirmek hizmetini ve dosyalarını kaldırdı ve yeniden yaptı. Bir
  siteyi silmek hizmetini, ayarlarını, bağlantılarını, soket klasörünü ve
  hesabını kaldırdı (25 saniyede); hesabının bir programı soket klasörüne
  yazmayı sürdürürken bir siteyi silmek de bitti (23 saniyede).
- **Araçlar:** Joomla 5.4.10 ve Drupal 11.4.11 aynı anda iki yeni siteye
  kuruldu (47 ve 53 saniyede), adımları sitenin hesabıyla, sınırları
  içinde çalıştı; yeni sitelere WordPress 7.1.5 21 ile 39 saniye sürdü.
  Veritabanı parolaları hiçbir komut satırında, hiçbir ortamda ve hiçbir
  günlük satırında görünmedi. İçinde `$` olan bir e-posta adresi, yeni ve
  var olan bir sitede yazıldığı gibi saklandı. Bir uygulamayı
  veritabanıyla kaldırmak 4 ile 5 saniye sürdü. WordPress'in çekirdek
  güncellemesi önce bir yedek aldı ve siteyi yaklaşık 20 saniye bakım
  sayfasında tuttu (180 yanıttan 65'i); bir eklenti güncellemesi 180
  yanıttan 8'i boyunca. Bir WordPress sitesinin yeni bir siteye kopyası
  43 saniye sürdü. Sitenin belleğine ulaşan bir adım bunun sözleriyle
  bitti; sitenin süreç sınırının ya da sunucunun başlatmadığı bir adım,
  başlatılamayan bir adımın sözlerini aldı; sitenin PHP'si sunmayı
  sürdürdü.
- **Yirmi yeni site,** 218 saniyede birbiri ardına açıldı ve bir dakika
  boşta kaldıktan sonra okunduğunda 4,3 GB'lık bir sunucuda kullanılan
  belleği 294 MB artırdı; sitelerin PHP hizmetleri 276 MB daha fazla,
  boşta duran her yeni hizmet için yaklaşık 14 MB kullandı ve en büyük
  site hizmeti 56 MB kullandı. 31 site hizmetiyle sürümün ortak hizmetini
  durdurmak 2,18 saniye sürdü ve 31'inin hepsini durdurdu; başlatmak
  0,43 saniye sürdü ve 7,79 saniye sonra 31'inin hepsi çalışıyordu. Aynı
  anda basılan sekiz Uygula'nın hepsi başarılı oldu; sunucuda birbiri
  ardına, her biri yaklaşık iki saniyede, sonuncusu 15,9 saniye sonra
  bitti.
- **İkinci güncelleme,** iki sunucuda bu sürümün iki derlemesi arasında,
  paneli düğmeye basıldıktan 62 ile 63 saniye sonra geri getirdi, her sayfa
  bittiğini kendiliğinden söyledi ve yöneticilerin ve müşterinin
  sekmelerinde giriş açık kaldı (bir saatten uzun süredir kullanılmayan üç
  sekme panelin 60 dakikalık boşta kalma ayarıyla kapandı). Hiçbir siteye
  ait PHP hizmeti yeniden başlatılmadı (Debian sunucusunda 31, Ubuntu
  sunucusunda 3: aynı ana süreçler, başlama zamanları ve dosyalar),
  siteler için hiçbir şey yazılmadı ve nginx ana süreci korunarak bir kez
  kesintisiz yeniden yüklendi.
- **Üçüncü, kısa bir deneme** aynı gün, yaklaşık 09:35 ile 10:10 UTC
  arasında, iki sunucuyu bu sürümün son derlemesine güncelledi: panel
  düğmeye basıldıktan 67 ile 83 saniye sonra geri geldi, kimsenin oturumu
  kapanmadı ve hiçbir siteye ait PHP hizmeti yeniden başlatılmadı. Yeni bir
  sitenin alacağı numaraya, laboratuvarda, başka bir hesaba ait bir unit
  konduğunda yeni sitenin oluşturulması reddedildi ve o unit iki sunucuda
  da baytı baytına yerinde kaldı; o unit'in hizmeti çalışıyorken aynı ana
  süreçle çalışmayı sürdürdü ve sitesi yanıt verdi. Bir sitenin silinmesi
  ve türünün PHP'den başka bir türe çevrilip geri çevrilmesi sitenin kendi
  hizmetini yine kaldırdı ve yeniden kurdu; hemen ardından oluşturulan
  yeni bir PHP sitesi iki sunucuda da çalıştı.
- **Laboratuvarda denenmeyenler:** `LOAD DATA LOCAL INFILE` satırı olan
  bir döküm; kataloğun zaman aşımı; Nextcloud (sunucularda onun gerektirdiği
  disk alanı ya da PHP uzantıları yoktu); elle geri getirilmiş alpha.156'da
  yeni bir PHP sitesini silmek ve bu sürümün acil durumu bir sürümü
  tutarken geri dönmek; on dakikada ondan fazla başlama.

Laboratuvarın karşılaştıkları "Bilinen sınırlar"dadır.

## Kanıt

Şema değişikliği yok: `internal/db/migrations/` altında hiçbir dosya
değişmez; düzen 81'de kalır. Yeni ayar satırı yok. Sunucuda, güncellemeden
sonra oluşturulan her PHP sitesi için: birimi
`/etc/systemd/system/celikphp-<numara>.service` (0644), ayarları
`/etc/celikpanel-php/<numara>.conf` (root ve sitenin grubu, 0640)
`/etc/celikpanel-php` içinde (root, 0711) ve, sunucunun sahibi bağlantı
eklediyse, onların yalnız root'un okuduğu kaydı; böyle ilk site için
yardımcı kopyası `/usr/lib/celikpanel-sandbox/sandbox-site-helper` ve
`/etc/systemd/system/celikpanel-sitebind@.service`. Güncelleme bunların
hiçbirini yazmaz. Sayfanın ilk yükleme yolu: 361 KiB tavanının 357.82
KiB'i, sıkıştırılmış olarak 112 KiB tavanının 111.04 KiB'i. Her biri kendi
bütçesiyle yeni ekran parçaları, hiçbiri yükseltilmedi: sitenin kendi PHP
hizmeti (İngilizce 3.17 KiB, Türkçe 3.35 KiB, 3.5 KiB'den), değişiklikleri
(3.5 KiB'den 3.04 ve 3.38 KiB), sahibin ayarları (2 KiB'den 1.72 ve 1.71
KiB) ve kurucu ile WordPress adımları (3.5 KiB'den 1.81 ve 1.91 KiB).

Bölüme göre testler:

- Hizmet ve dosyaları: `TestThePerSitePHPUnitTextIsPinned`,
  `TestThePerSitePHPConfigurationTextIsPinned`,
  `TestASitesOwnPHPServiceIsTiedToItsVersionByPartOfAlone`,
  `TestTheConfigurationFolderIsPassableUnderTheAgentsUmask`,
  `TestASitesOwnPHPConfigurationIsCreatedRootAndTheSitesGroup`,
  `TestThePHPKindHidesThePHPSocketsAndTheSystemBus`,
  `TestTheSitesHelperNamesAreNoEarlierReleases`.
- Oluşturma, tür değişiklikleri ve silme:
  `TestANewPHPSiteGetsItsOwnPHPServiceBeforeItsVhostNamesIt`,
  `TestARefusedHostRefusesTheNewPHPSiteBeforeAnythingIsMade`,
  `TestAHostThatCannotHoldASitesLimitsKeepsTheSharedForm`,
  `TestAFailedPHPServiceLeavesNoHalfMadeSite`,
  `TestANewSiteRefusedByTheServerIsNotTryAgain`,
  `TestImportersAndRestoresGiveASiteNoOtherPHPForm`,
  `TestASiteChangedToPHPGetsItsOwnPHPServiceThroughTheSameWriter`,
  `TestASiteThatHadASharedPoolKeepsItWhenItBecomesAPHPSiteAgain`,
  `TestAChangeAwayFromPHPIsUndoneWhenItsOwnServiceCannotBeRemoved`,
  `TestADeletionRemovesTheSitesOwnPHPServiceBeforeItsAccount`.
- Web sunucusunun kullandığı yer:
  `TestALinkPutInTheAccountsFolderBeforeTheStepIsNeverReachedThroughThePublishedPath`,
  `TestThePHPSocketStepLocksTheFolderAndPublishesTheMastersOwnSocket`,
  `TestThePHPSocketStepRefusesEverythingElseAndPublishesNothing`,
  `TestUnpublishRemovesThePublishedNameWhateverItIsAndFollowsNothing`,
  `TestTheReadersCheckThePublishedPathAndRefuseAFolderThatIsNotRoots`,
  `TestOnlyALinkOrANonFolderInAFoldersPlaceIsARefusal`,
  `TestTheSocketStepsExitStatusPerClass`.
- Değişiklikler, Uygula ve sürüm değişiklikleri:
  `TestEveryChangeOfASiteWithItsOwnPHPReloadsOnlyThatService`,
  `TestAVersionSwitchOfASitesOwnPHPServiceIsPutBackOnFailure`,
  `TestAGoneServiceIsRefusedForEveryChangeButTheVersionChoice`,
  `TestApplyEnablesThenStarts`, `TestApplyKeepsTheOwnersFileAndSaysSo`,
  `TestAFailedApplyTakesBackOnlyWhatItDid`,
  `TestApplyRemovesOnlyItsOwnStaleVersionLink`,
  `TestAVersionSwitchKeepsTheOwnersLinks`,
  `TestApplyRestartsARunningServiceWhoseSocketFailsTheCheck`,
  `TestAChangeOfASitesOwnPHPServiceProvesTheAccountFromTheSitesIdentity`,
  `TestAChangeNamingAnotherSitesNumberIsRefusedByThatSitesUnitFile`,
  `TestASitesOwnPHPServiceHasItsOwnStartLimitAndTheOtherKindsKeepTheirs`,
  `TestTheProductsOwnRestartsClearTheStartCountFirst`,
  `TestADropInIsWhatSystemdLoadsNotAnEmptyFolder`,
  `TestWhatTheProofCouldNotConfirmGoesWithTheDropIns`,
  `TestWhatFailedReachesTheLineTheAlertAndApply`.
- Sunucunun kendi olayları ve güvenlik acil durumu:
  `TestEveryServerPHPChangeReachesTheSitesOwnServices`,
  `TestAServerPHPChangeReloads200ServicesEightAtOnce`,
  `TestTheEmergencyKeepsSitesOwnPHPServicesStoppedAcrossAReboot`,
  `TestTheEmergencyDisablesTheSitesOwnServicesBeforeItMasksTheSharedOne`,
  `TestTheEmergencysMoveRunsASitesOwnServiceOnlyAsItRanBefore`,
  `TestALockedVersionsSwitchStartsTheSitesOwnServiceInOnePress`,
  `TestASwitchToAVersionTheLockHoldsIsRefused`,
  `TestALockTakenDuringASwitchFindsTheMovedUnit`,
  `TestASwitchTheAgentRefusesForTheLockIsAWithdrawnVersion`,
  `TestAPutBackThatCannotDisableSaysTheServiceMayStartAtBoot`,
  `TestAnEarlierReleasesLockOfASitesOwnPHPServiceIsUndone`,
  `TestApplyBesideALockedVersionIsRefused`,
  `TestANewSiteAtALockedVersionIsRefused`,
  `TestAnApplyThatBeganFirstHoldsTheLocksMutex`,
  `TestASwitchThatWaitedBehindTheLockStillProves`,
  `TestTheLocksAnswerCarriesWhatItChanged`,
  `TestAServiceASwitchMovedOntoTheLockedVersionIsPutBack`,
  `TestTheMergeKeepsWhatTheRecordHeld`,
  `TestAnUnlockNamesWhatItLeftStopped`,
  `TestAVersionItsOwnerMaskedIsNotWithdrawnForSecurity`,
  `TestWhatCountsAsThePanelsLockOfAVersion`; sahibin
  bağlantıları: `TestALockAndItsEndKeepTheOwnersLinks`,
  `TestAnOwnersLinkThatCannotBePutBackIsNamed`,
  `TestTheOnePressMoveKeepsTheOwnersLinks`,
  `TestAnOwnersLinkToAnEscapedMountUnitComesBack`.
- Ekranlar ve Şu anki sorunlar:
  `TestThePHPPageNamesTheSitesOwnServiceToTheAdministratorOnly`,
  `TestTheStateReadIsOneShowAndChecksEachRunningSocket`,
  `TestASitesOwnPHPServiceThatDoesNotRunIsAProblemsLine`,
  `TestASocketFolderThatIsNotAsTheServiceMadeItIsAProblemsLine`,
  `TestASiteDownBecauseItsOwnPHPStoppedSaysSo`; PHP sayfasının, Şu anki
  sorunlar satırlarının ve adımların İngilizce ve Türkçe sözlerinin web
  testleri.
- Kurucular ve WordPress araçları: `TestCatalogStepRunsAsTheSitesToolStep`,
  `TestCatalogStepOfAnEarlierFormSiteKeepsItsRunner`,
  `TestWordPressCommandRunsAsTheSitesToolStep`,
  `TestWordPressCommandOfAnEarlierFormSiteKeepsItsRunner`,
  `TestToolStepHasThePHPServicesSandboxOnEverySystemd`,
  `TestToolStepOutcomes`,
  `TestThePanelSendsItsRecordOfTheSitesFormWithEveryToolRequest`,
  `TestSiteToolStepFoldersAreCheckedBeforeTheirFilesAreUsed`,
  `TestCatalogSetupStepsCarryTheEmailAndTheDatabaseUserOnStandardInput`,
  `TestADeletionStopsTheSitesToolStepAndNoneStartsUntilItEnds`,
  `TestADeletionWaitsForTheSitesApplicationStep`,
  `TestTheLoadClientStartsWithLocalInfileOff`.
- Güncelleme ve ilk açılış: `TestTheAgentsStartBringsTheHelperCopiesUpToDate`,
  `TestUpdatedServerGetsTheNewMailRuleWithoutARestart`.
- Posta kuralı: `TestEgressRulesPinned`, `TestEgressMailDecisionTable`,
  `TestEgressGuardRecognisesTheNewAndTheEarlierTable`,
  `TestEgressRulesNameNoOutsideAddress`,
  `TestTheGuardIsTheNextReleasesByteForByte`,
  `TestTasksMailSentenceFollowsTheHostsMailBlock`,
  `TestNodeSandboxPageSaysTheMailBlockFileState`; kartların posta
  cümlelerinin web testleri.
