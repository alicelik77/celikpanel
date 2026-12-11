# v0.1.0-alpha.163

[English](RELEASE-NOTES-v0.1.0-alpha.163.md)

> **Yayımlandı**, 11 Aralık 2026 (UTC): sürüm commit'i `d53ecde7d`, GitHub ön sürümü 10:47:57Z, indirme portalı yaklaşık 10:51Z (dış denetim 27/27).

**Üç düzeltme getiren bir güvenlik sürümü.** Panelin VPN'i üzerinden bağlanan
bir cihaz artık yalnız internete ulaşır. Bir bayinin ya da müşterinin uzak
yedek hedefi artık başka bir makinenin herkese açık adresi olmalıdır. Site
programları artık Ubuntu 22.04, Ubuntu 24.04 ve Debian 12'de de bulut
sağlayıcısının meta veri adreslerinden uzak tutulur. Her düzeltme
güncellemeden birkaç dakika sonra kendiliğinden yerine konur; hiçbir şeye
basmak gerekmez ve bunun için hiçbir şey yeniden başlatılmaz. Bir VPN
cihazının ya da bir yedek hedefinin daha önce yaptığı bazı şeyler bundan
sonra reddedilir: önce "Güncellemeden önce" bölümünü okuyun. Panelin
veritabanı düzeni değişmez (şema 82 kalır). **Kurulu panelleri yalnız
sahibi, panelin kendi güncelleme ekranından günceller.**

## alpha.162'den güncelleme

1. **Önce aşağıdaki "Güncellemeden önce" bölümünü okuyun.** Bu
   güncellemeden sonra neyin reddedildiğini ve kimin işlem yapacağını
   adlandırır.
2. Her zamanki gibi panelin kendi güncelleme ekranından güncelleyin.
3. **Panelin veritabanı düzeni değişmez** (şema 82 kalır). Yeni panel
   açılmadan başarısız olan bir güncelleme kendiliğinden alpha.162'ye döner.
   Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.162'ye dönmek"
   bölümüne bakın.
4. Kimsenin oturumu kapanmaz. Ne güncelleme ne de onun yerine koyduğu
   düzeltmeler hiçbir siteyi, web sunucusunu, PHP hizmetini, veritabanını ya
   da programı yeniden başlatır; VPN bağlı kalır.

## Bu sürüm ne getirir

### VPN internete ulaştırır, daha fazlasına değil

VPN'in ilk sürümünden beri panelin VPN'i üzerinden bağlanan bir cihaz,
bağlantı üzerinden sunucunun özel ağına, bulut sağlayıcısının iç
hizmetlerine ve başka hesapların VPN cihazlarına ulaşabiliyordu. Artık bir
cihazın trafiği yalnız başka makinelerin herkese açık adreslerine iletilir.
Bir cihaz bağlantı üzerinden artık şunlara ulaşamaz:

- sunucunun özel ağı ve sağlayıcının iç adresleri, bulut meta veri hizmeti
  dahil;
- başka VPN cihazları;
- 25 numaralı porttaki bir posta sunucusu (posta bir cihazdan posta
  sağlayıcısının gönderim portları üzerinden çıkar);
- IPv6 üzerinden herhangi bir yer (bağlantı yalnız IPv4 taşır).

Sunucunun kendisinin herkese açık adresinde ve bağlantının adresinde
sunduğu şeylere, her yerden olduğu gibi, güvenlik duvarının izin verdiği
ölçüde ulaşılmaya devam edilir. Sunucudaki bir web sitesinin ya da
programın kodu artık bir VPN cihazına bağlantı açamaz; sunucunun yönetici
hesabı (root) hâlâ açabilir, böylece sahip bir cihazı sunucudan
deneyebilir.

CelikPanel'in VPN'i kurduğu bir sunucuda süzgeç, yeni panel açıldıktan
yaklaşık üç dakika sonra kendiliğinden yerine konur. VPN açık kalır ve
bağlı cihazlar bağlı kalır: kurallar çalışan VPN'e tek adımda eklenir ve
aynı kurallar VPN'in kendi yapılandırmasına yazılır; böylece VPN'in her
açılışında, panel olmadan da geri gelir. Güncellemeden sonra kurulan yeni
bir VPN ilk açılışından itibaren bunlara sahiptir.

Müşterinin VPN sayfası, süzgeç yerindeyken şunu söyler: "VPN,
cihazlarınızın trafiğini internete taşır. Cihazlarınız bu bağlantı
üzerinden bu sunucunun özel ağına, bulut sağlayıcısının meta veri
hizmetine ve başka hesapların VPN cihazlarına ulaşamaz. Bu sunucunun kendi
web sitelerine ve postasına ulaşılmaya devam edilir."

**Son söz sunucu sahibinindir.** Sahibin değiştirdiği bir VPN yapılandırması
ya da çalışan kural takımı olduğu gibi bırakılır: Şu anki sorunlar onu
yönetici için, yapılandırmaya eklenecek satırın tam haliyle adlandırır.
Sahibin çıkardığı bir süzgeç satırı asla geri konmaz; Şu anki sorunlar bunu
ve cihazların yeniden nelere ulaşabildiğini söyler. Çalışan kurallar
temizlenmişse (örneğin güvenlik duvarı hizmeti yeniden başlatıldığında),
Şu anki sorunlar VPN'i yeniden başlatmanın onları yeniden yüklediğini
söyler.

### Bayilerin ve müşterilerin uzak yedek hedefleri

Uzak yedekler geldiğinden beri (alpha.118) bir bayi ya da kendi uzak yedek
hedeflerini tutmasına izin verilen bir müşteri, herhangi bir adreste bir
hedef kaydedebiliyordu ve panel oraya bağlanıyordu. Artık bir bayiye ya da
müşteriye ait bir hedefe yalnız başka bir makinenin herkese açık adresinde
ulaşılır. Bu sunucunun kendi adresleri, özel, paylaşılan, bağlantı yerel
ve ayrılmış ağlar, bulut meta veri adresleri ve bunlardan birini gösteren
bir ad reddedilir. Adres hiçbir şey gönderilmeden önce ve bağlantının
kendisinde yeniden denetlenir.

- **Hedef eklenirken ya da değiştirilirken** ret hemen, okuyanın dilinde
  gelir: hiçbir şey kaydedilmedi ve hiçbir şey gönderilmedi. Hedefin sahibi
  depolamanın herkese açık adresini girer ve yeniden kaydeder.
- **Daha önce kaydedilmiş ve böyle bir adresi gösteren bir hedef**
  listede kalır ve değiştirilmez. Bir sonraki çalışması (zamanlanmış bir
  çalışma, elle gönderim, geri yükleme ya da kopyalarının listelenmesi)
  hiçbir bağlantıdan önce reddedilir. Sitenin Yedekler sekmesi reddi o
  işlemde gösterir; hedefin sahibi kendi hedefler ekranında "Son denetim
  başarısız" okur. Reddedilen zamanlanmış bir çalışma hiçbir şey göndermez
  ve onun için yapılan yerel kopyayı siler; sitenin kendi yerel yedekleri ve
  zamanlaması olduğu gibi kalır. Reddedilen bir geri yükleme hiçbir şey
  indirmez ve siteyi olduğu gibi bırakır.
- **Yöneticinin hedefleri**, sunucu genelinde ya da hesaplara sunulan,
  eskisi gibi çalışır: özel ağdaki bir yedek deposu yöneticinin seçimi
  olarak kalır. Özel ağdaki bir depolama için yönetici onu hesaplara
  sunulan bir hedef olarak ekleyebilir.
- Bir reddin sunucudaki teknik ayrıntısı yalnız yöneticiye gösterilir;
  diğer herkes nedeni ve ne yapılacağını okur.

Aynı kural artık vekil türü bir sitenin hedefini de değerlendirir; bu
yüzden onun reddi belgeleme ve diğer ayrılmış aralıkları da adlandırır.

### Site programları ve bulut meta veri adresleri

alpha.119'dan beri Ubuntu 22.04, Ubuntu 24.04 ve Debian 12'de bir sitenin
programlarının hizmet dosyaları, onları bulut sağlayıcısının meta veri
adreslerinden uzak tutan satırı taşımıyordu. alpha.162'nin site erişim
kurallarının yürürlükte olduğu yerde bu adresler bu arada bir sitenin
koduna zaten reddediliyordu. Artık site programları, Python uygulamaları,
hizmet uygulamaları, Node.js siteleri, bir sitenin kendi PHP hizmeti,
zamanlanmış görevler ve araç adımları bu sistemlerde de satırı taşır. Var
olan siteler bunu yeni panel açıldıktan yaklaşık üç dakika sonra
kendiliğinden alır: CelikPanel'in değiştirilmemiş her site birimine bir
satır eklenir ve systemd dosyalarını yeniden okur. Hiçbir şey durdurulmaz
ya da yeniden başlatılmaz; zaten çalışan bir program o andan itibaren
satıra tabidir.

- **Kendi ad sunucusu bu adreslerin içinde olan bir sunucu** (bazı bulut
  sağlayıcıları bağlantı yerel bir çözücü verir): satır bir sitenin
  programlarının her ad sorgusunu durdururdu, bu yüzden orada yazılmaz.
  systemd'nin BPF çerçevesiyle geldiği sistemlerde satır orada da
  alpha.119'dan beri yazılıyordu ve o programların ad sorgularını
  durduruyordu; güncelleme onu taşıyan birimlerden çıkarır. Yönetici,
  sunucunun koruma eksiklerinin yanında çözücünün adresini veren bir not
  görür: hiçbir şeyi kapatmaz ve hiçbir şey istemez. Site erişim
  kurallarının yürürlükte olduğu yerde, bu kurallar web sitelerini ad
  sorguları dışındaki her portta meta veri hizmetinden yine uzak tutar.
  Satırı isteyen sunucu sahibi sunucunun ad sorgularını yerel bir çözücüye
  yönlendirir; CelikPanel satırı bir sonraki denetiminde yazar.
- **Bir konteynerin içinde çalışan sunucu:** bir not konteyner yöneticisini
  adlandırır ve satırın ve port kurallarının orada etkisiz olabileceğini ve
  doğrulanamayacağını söyler. O da hiçbir şeyi kapatmaz.
- Sunucu sahibinin değiştirdiği bir birim yazılmaz. Şu anki sorunlar onu,
  kimin işlem yapacağıyla adlandırır; çalışan bir işlemi bekleyen bir
  birim satırı bir sonraki saatlik denetimde alır.

### Veritabanı aracının ilk bölümü

Bu sürüm, iki PHP veritabanı aracının yerini alacak veritabanı aracının
ilk, görünmeyen bölümünü de taşır. Hiçbir şey sunulmaz, hiçbir şey
açılmaz ve hiçbir sunucuda hiçbir şey değişmez: yayımlanan hiçbir derleme
aracın programını taşımaz.

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

**Bu güncellemeden sonra bir VPN cihazının ve bir yedek hedefinin daha
önce yaptığı bazı şeyler reddedilir.** Hiçbir şey silinmez ve barındırılan
siteler ziyaretçilerine hizmet vermeye devam eder.

| Güncellemeden sonra reddedilen | Kim işlem yapar | Ne yapılır |
|---|---|---|
| Bağlantı üzerinden sunucunun özel ağındaki bir adrese ya da sağlayıcının bir iç hizmetine ulaşan bir VPN cihazı | sunucu sahibi | Bu sunucunun sunduğu hizmetlere, güvenlik duvarının izin verdiği ölçüde, herkese açık adresinden ya da bağlantının `10.8.0.1` adresinden ulaşılmaya devam edilir. Yalnız sağlayıcının özel ağında olan bir hizmete panelin VPN'i üzerinden ulaşılmaz. |
| Başka bir VPN cihazına ulaşan bir VPN cihazı | cihazların sahibi | Panelin VPN'i artık cihazları birbirine bağlamaz. |
| Bağlantı üzerinden 25 numaralı porttaki bir posta sunucusuna posta gönderen bir VPN cihazı | cihazın sahibi | Postayı oturum açarak posta sağlayıcısının gönderim portundan (465 ya da 587) gönderin. |
| Sunucuda bir VPN cihazına bağlanan bir web sitesinin ya da programın kodu | sitenin sahibi | VPN artık bunu sunmaz. |
| Bir bayinin ya da müşterinin, bu sunucunun kendi adresinde, özel ya da ayrılmış bir adreste veya oraya gösteren bir adda bulunan uzak yedek hedefi | hedefin sahibi | Hedefe depolamanın herkese açık adresini girin ve deneyin. Özel ağdaki bir depolama için yönetici onu hesaplara sunulan bir hedef olarak ekler. |

Sahibin değiştirdiği bir VPN yapılandırmasına güncelleme dokunmaz: Şu anki
sorunlar onu eklenecek satırla adlandırır.

## Güncellemeden sonra ne beklenir

- **Kimsenin oturumu kapanmaz.** Güncelleme, her güncellemede olduğu gibi,
  paneli ve sunucudaki yardımcısını yeniden başlatır.
- **Ne güncelleme ne de aşağıdaki adımlar hiçbir siteyi, web sunucusunu,
  PHP hizmetini, veritabanını, posta, FTP ya da SSH hizmetini veya
  programı yeniden başlatır.**
- **Yeni panel açıldıktan yaklaşık üç dakika sonra**, sunucu sakinken, iki
  adım kendiliğinden çalışır. Güncelleme ya da sunucudaki başka bir
  değişiklik hâlâ sürüyorsa her biri bekler ve beşer dakika arayla on iki
  kereye kadar yeniden dener.
  - **VPN'in süzgeci** (yalnız CelikPanel'in VPN'i kurduğu yerde): kurallar
    çalışan VPN'e tek bir nftables işlemiyle eklenir. VPN arayüzü
    kapatılmaz ve adres çevirme kuralına dokunulmaz; sonra yapılandırma
    süzgeç satırını alır. Bir cihazın artık ulaşamayacağı adreslere olan
    bağlantıları durur; internete olan bağlantıları sürer.
  - **Site birimlerinin satırı:** CelikPanel'in değiştirilmemiş her site
    birimine bir satır eklenir (ya da sunucunun ad sunucusu reddedilen
    adreslerin içindeyse çıkarılır), sonra systemd dosyalarını yeniden
    okur (`daemon-reload`). Hiçbir şey durdurulmaz, başlatılmaz ya da
    yeniden başlatılmaz. Bir sitenin zamanlanmış görevleri, hiçbir
    zamanlayıcı yeniden başlatılmadan ve hiçbir görev başlatılmadan, bir
    kez yeniden oluşturulur; systemd, görevi olan her site için
    dosyalarını bir kez daha okur.
- **Uzak yedekler:** güncellemede hiçbir şey çalışmaz. Bir bayinin ya da
  müşterinin içeriyi gösteren hedefi bir sonraki çalışmasında reddedilir.
- **Sunumların yeniden yapılması gerekmez.** Risk özetinin özeti bu sürümde
  değişmez (`internal/siteruntime/siteruntime.go:255` ve
  `internal/serviceapps/catalog.go:289` risk kodlarını özetler ve hiçbir
  kod değişmez); bu yüzden alpha.162'de yapılan sunumlar açık kalır.
- **Barındırılan bir sitenin ziyaretçisi ne fark eder:** güncelleme
  sırasında da sonrasında da hiçbir şey.

## Bu sürüm neyi değiştirmez

- **Barındırılan iş yükleri, DNS, posta, veritabanları, zamanlanmış işler
  ve sertifika yenileme eskisi gibi panel olmadan çalışır.**
- **VPN'in süzgeci**, VPN'in kendi yapılandırmasında,
  `/etc/wireguard/wg0.conf` dosyasında tek bir yerel `PreUp` satırıdır
  (`cmd/agent/vpn_forward_filter.go:200`); `wg-quick` onu arayüz
  oluşmadan önce yükler; `PostDown` satırı tablonun tamamını siler
  (`cmd/agent/vpn_forward_filter.go:87`). Panel ya da yardımcısı
  durdurulduğunda veya kaldırıldığında VPN kurallarını korur ve her
  açılışta yükler. Süzgeci çıkarmak için sunucu sahibi o satırı siler ve
  VPN'i yeniden başlatır (`sudo systemctl restart wg-quick@wg0`);
  CelikPanel çıkarılmış bir satırı geri koymaz.
- **Site birimlerinin satırı** her birim dosyasının sıradan bir satırıdır
  (`internal/sitesandbox/directives.go:67`) ve onu systemd'nin kendisi
  uygular; panel ya da yardımcısı olmadan da yürürlükte kalır.
- **alpha.162'nin site erişim kuralları** ve web siteleri için posta
  kuralları eskisi gibidir.
- **Hiçbir yetki değişmez.**
- **alpha.162 notlarında "Bu sürüm neyi değiştirmez" altındaki maddeler
  olduğu gibi kalır.**

## alpha.162'ye dönmek

- **Başarısız olan bir güncelleme**, yeni panel açılmadan,
  **kendiliğinden alpha.162'ye döner**. Yukarıdaki iki adım o zamana kadar
  çalışmamıştır: yeni panel açıldıktan yaklaşık üç dakika sonra çalışırlar.
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel geri dönme yolu
  sunmaz ve sürümün `rollback.sh` dosyası tamamlanmış bir güncellemeyi
  reddeder.
- **alpha.162, bu sürümün değişikliklerini yaptığı bir sunucuda yeniden
  çalışırsa:**
  - **VPN** süzgecini korur. alpha.162 yapılandırmayı ve çalışan kuralları
    hâlâ kendisininki olarak tanır (yalnız yeni biçimin koruduğu
    işaretlere bakar; alpha.162'nin `cmd/agent/vpn_rpc.go:473` ve `:480`
    satırları), cihazları eşitlerken yapılandırmayı ve süzgeç satırını
    korur ve kurallar VPN'in her açılışında geri gelir. Onları çıkarmak
    için sahip süzgeç satırını siler ve VPN'i yeniden başlatır.
  - **Satırı taşıyan bir site birimini** alpha.162 kendisininki olarak
    okur ve eskisi gibi başlatır; satır yürürlükte kalır.
  - **Bir sitenin zamanlanmış görevleri:** alpha.162 bu sürümün onlara
    ilişkin kaydını değişmiş olarak okur ve onları, systemd'nin BPF
    çerçevesi olmadığı yerde satır olmadan, bir kez daha oluşturur.
  - **Uzak yedek hedefleri:** alpha.162 adresi artık denetlemez.
    Reddedilmiş bir hedef yeniden çalışana kadar son denetimini başarısız
    gösterir.
  - **Veritabanı aracı:** hiçbir sunucuda onun bir dosyası yoktur:
    yayımlanan hiçbir derleme programını taşımaz ve program olmadan bu
    sürümün her çağrısı hiçbir şey yazmaz
    (`cmd/agent/dbmanager_units.go:423`, `:433`, `:799`).

## Bilinen sınırlar

- **Ubuntu 22.04 ve Debian 12 laboratuvarımızda ölçülmedi.** Çalışan bir
  programın, systemd dosyalarını yeniden okuduktan sonra yeni satıra tabi
  olduğu Ubuntu 24.04 ve Debian 13'te görüldü.
- **Ubuntu 24.04'te satırı yitiren çalışan program.** Satır, onu taşıyan
  bir birimden çıkarıldığında (sunucunun ad sunucusu, satır yazıldıktan
  sonra reddedilen adreslerin içine taşınmışsa), laboratuvarımızda çalışan
  bir Node.js sitesi ve bir sitenin kendi PHP hizmeti satıra tabi kalmayı
  sürdürdü ve ad sorgusu yapamadı; site programları ve zamanlanmış
  görevler hemen serbest kaldı, Debian 13'te ise her tür serbest kaldı.
  Node.js sitesi, Yeniden başlat düğmesiyle serbest kaldı; sitenin PHP
  hizmetinin yeniden başlatılması denenmedi. CelikPanel bunun için hiçbir
  şeyi yeniden başlatmaz.
- **Üst veri satırını hiçbir sistemde taşımayanlar:** ortak PHP hizmeti,
  CelikPanel'in bir sitenin hesabıyla çalıştırdığı komutlar, SSH ve SFTP
  oturumları ve henüz sınırlarının içine taşınmamış sitelerin zamanlanmış
  görevleri. Bunlar için bu adresleri, yürürlükte oldukları yerde, site
  erişim kuralları reddeder.
- **Cgroup soket süzgeci olmayan bir çekirdek** algılanmaz; satır o zaman
  yazılır ama etkisi olmaz.
- **VPN'in sınırları:** sunucunun herkese açık adresinde ve bağlantının
  adresinde sunduklarına sunucunun güvenlik duvarının izin verdiği ölçüde
  ulaşılır; sağlayıcı sunucuyu dışarıdan süzüyorsa bu, internetin
  ulaşabildiğinden fazla olabilir. Bilinenlerin dışındaki herkese açık bir
  adreste duran bir sağlayıcı iç hizmeti reddedilmez. Sunucunun
  varsayılan yolu sonradan başka bir ağ kartına geçerse, VPN yeniden
  kurulana kadar cihazların trafiği düşürülür. Sahibin yalnız çalışan
  kurallara eklediği, yapılandırmaya eklemediği bir süzgeç VPN'in bir
  sonraki yeniden başlatılmasında kaybolur.
- **Uzak yedek hedefleri:** bu sunucuya ulaşan ama hiçbir ağ kartında
  olmayan bir adres, herkese açık adres alanını kullanan bir sağlayıcı
  özel ağı ve bir ağın kendi adres çevirme öneki sunucudan bilinemez ve
  reddedilmez. Bir bayinin ya da müşterinin S3 hedefine doğrudan
  bağlanılır: internete yalnız bir vekil sunucu üzerinden ulaşan bir
  sunucuda ulaşılamaz olarak başarısız olur.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.
- **alpha.162'nin bilinen sınırları olduğu gibi kalır**
  ([alpha.162 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.162.tr.md)).

## Laboratuvarda denenenler

10 Aralık 2026'da veritabanı aracının bölümü, yayımlanan hiçbir derlemenin
taşımadığı, yalnız laboratuvar için yapılmış bir araç programıyla bir
Debian 13 sunucusunda ve bir Ubuntu 24.04 sunucusunda denendi. Ciddi bir
hata bulunmadı; siteler, veritabanları, PHP ve posta güncelleme boyunca ve
önceki sürüme iki kendiliğinden dönüş boyunca süreçlerini korudu.

11 Aralık 2026'da son derleme, ikisi de Güncellemeler ekranından
alpha.162'den güncellenen bir Debian 13 sunucusunda ve bir Ubuntu 24.04
sunucusunda denendi. Güncelleme yaklaşık bir dakikada kendiliğinden bitti,
kimsenin oturumu kapanmadı, web siteleri baştan sona yanıt verdi ve hiçbir
hizmet ya da site programı yeniden başlatılmadı. Başarısız bir güncelleme
kendiliğinden önceki sürüme döndü ve iki adımdan hiçbiri çalışmamıştı. VPN
cihazları internete ve sunucunun kendi sitelerine ulaştı; sunucunun özel
ağı, başka bir hesabın cihazı, meta veri adresi ve 25 numaralı port
reddedildi. Sahibin değiştirdiği bir VPN yapılandırmasına dokunulmadı ve
Şu anki sorunlar eklenecek satırı gösterdi. Bir müşterinin özel bir adrese
giden yedek hedefi Türkçe ve İngilizce anlaşılır bir gerekçeyle reddedildi;
zamanlanmış çalışması hiçbir şey göndermedi ve yerel yedeklere dokunmadı;
yöneticinin özel ağdaki hedefi çalışmayı sürdürdü. Ubuntu'da site
programları, Node.js siteleri, bir sitenin PHP hizmeti ve zamanlanmış
görevler meta veri satırını yeni panel açıldıktan yaklaşık üç dakika
sonra, yeniden başlatılmadan aldı; Debian 13'te satır zaten vardı. Sahibin
değiştirdiği bir birim yazılmadı ve Şu anki sorunlar onu adlandırdı; sahip
satırı ekledikten sonra bu uyarı bir sonraki saatlik denetimde
kendiliğinden kalktı.

Laboratuvar sunucunun ad sunucusunu reddedilen adreslerin içine koyduğunda
satır çıkarıldı ve bir not çözücüyü adlandırdı. Debian 13'te her birim
sonrasında ad sorgusu yapabildi; Ubuntu 24.04'te çalışan bir Node.js sitesi
ve bir sitenin PHP hizmeti yeniden başlatılana kadar yapamadı ("Bilinen
sınırlar" bölümüne bakın).

Python uygulamaları, hizmet uygulamaları ve araç adımları laboratuvar
sunucularında yoktu; onlar için satırı aşağıdaki testler tutar. Site erişim
kurallarının yürürlükte olduğu bir sunucuda bir sitenin kodu meta veri
adresleri için önce o kuralların reddini görür; birimlerin kendi satırının
etkisi sunucunun bağlantı yerel IPv6 adresinde görüldü.

## Kanıt

Şema değişikliği yok: şema 82 kalır (geçiş yok, yeni tablo yok, yeni ayar
satırı yok). VPN adımının yanıtı var olan bir ayar satırında tutulur;
yardımcı, VPN süzgecine ilişkin kaydını ve veritabanı aracının kaydını
kendi özel durum klasöründe dosya olarak tutar. Sürüm sırası 162 → 163.
Risk özetinin özeti değişmez.

Ekranların ilk yüklemesi 361 / 112 KiB sınırının 358,30 KiB'ı (sıkıştırılmış
111,25 KiB). Var olan hiçbir sınır yükseltilmedi; üç yeni ekran bölümünün
kendi sınırı var: VPN süzgecininki 3 / 1,25 KiB, onun satırlarınınki
11 / 2,25 KiB ve meta veri satırınınki 11 / 3 KiB.

Bölümlere göre testler:

- VPN'in süzgeci: `TestVPNForwardFilterRenderedLineIsPinned`,
  `TestVPNFilterRulesTouchOnlyTheVPNInterface`,
  `TestVPNForwardFilterStepOnAnEarlierFormServer`,
  `TestVPNForwardFilterStepLeavesAnOwnerChangedServerAlone`,
  `TestVPNForwardFilterStepFailureTakesNothingDown`,
  `TestVPNForwardFilterLiveStepLaunchesOnlyReadsAndOneTransaction`,
  `TestVPNForwardFilterLoadsForReal`, `TestVPNForwardFilterOutputSparesRootOnly`,
  `TestVPNForwardFilterCutsAFlowOpenedBeforeTheAdd`,
  `TestVPNPeerSyncKeepsTheFilterLine`, `TestVPNForwardFilterProblemLines`,
  `TestVPNStatusPageStateIsTrueNow`; ekranlar: `web/tests/vpn-forward-filter.test.mjs`.
- Uzak yedek hedefleri: `TestAddressRule`, `TestInternalIPv4PrefixesAreTheRule`,
  `TestS3GuardRefusesInsideAtTheDial`, `TestSFTPGuardRefusesInsideAtTheDial`,
  `TestGuardRefusalIsTheSameForOpenAndClosedPorts`,
  `TestRemoteDestinationAddressRuleByRoleOnTestAndSave`,
  `TestRemoteDestinationSavedEarlierIsRefusedAtItsNextRun`,
  `TestRemoteDestinationRefusedRestoreLeavesTheSite`,
  `TestRemoteBackupTechnicalDetailIsTheAdministrators`,
  `TestProxyTargetRuleSharedRanges`; ekranlar: `web/tests/remote-backup-address.test.mjs`.
- Üst veri satırı: `TestTheAddressBlockLineIsPinned`,
  `TestAResolverInsideTheRefusedAddressesHoldsTheBlockBack`,
  `TestNoKindRendersOrExpectsTheBlockWhereTheResolverIsInside`,
  `TestTheTwoNotesCloseNothing`, `TestTheNotesChangeNoDigestAndNoAcceptance`,
  `TestTheAddressBlockStepAddsTheLineInPlaceAndRestartsNothing`,
  `TestTheLineLeavesWhereAResolverIsInsideTheRefusedAddresses`,
  `TestTheOwnersOwnLineCountsAndAnythingElseIsNamed`,
  `TestTimersOfAnEarlierRenderGetTheAddressBlockOnceAtTheNextStart`,
  `TestTheAddressBlockStepsLinesSayWhoActs`; ekranlar:
  `web/tests/address-block-problems.test.mjs`.
- Veritabanı aracının bölümü: `TestDBManagerRenderTables`,
  `TestDBManagerNotCarriedRefusesBeforeAnything`,
  `TestDBManagerStopVerdictTable`, `TestDBManagerStateAndPrepareAgreeOnOpen`,
  ve dönüşteki durdurma: `deploy/test-rollback-dbmanager-stop.sh`.
