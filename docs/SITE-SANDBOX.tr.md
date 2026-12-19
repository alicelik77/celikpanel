# Site koruması (sandbox)

*alpha.119 · Kaynakta var, bileşen testlerinden geçti; WSL Debian 13 (systemd 257) üzerinde bir kez kısa deneme yapıldı. Desteklenen beş sistemde kaçış matrisi laboratuvarda bekliyor.*

*S4 R2b (22 Kasım 2026) · Bir sitenin zamanlanmış görevleri kendi diliminde zamanlayıcı olarak çalışır (§9); SMTP engeli üyelerinin bu sunucunun kendi gönderim hizmetine sunucunun kendi adreslerinde, yalnız o hizmet CelikPanel'in kendisiyken ulaşmasına izin verir (§3).*

*2 Aralık 2026 (sahibin kararı) · SMTP engeli 25 numaralı portu her yerde ve bu sunucunun kendi 465 ve 587 numaralı portlarını (kendi gönderim hizmeti sitelere açık değilse, önceden olduğu gibi) reddeder; başka her sunucunun 465 ve 587 numaralı portlarına sitelerin ulaşmasına izin verir: bir site dışarıdaki bir posta sağlayıcısı üzerinden gönderebilir (§3).*

*alpha.127 · Node.js siteleri korumaya katıldı (§1, §6a, §7). Kaynakta var, bileşen testlerinden geçti; deneme takımının Node.js maddeleri (19, 20 ve Node.js sitesinin birimi altında matris) WSL Debian 13 (systemd 257, Node.js 22.23.4) üzerinde kısa denendi. Beş sistemde laboratuvar turu hâlâ açık.*

İngilizcesi: [SITE-SANDBOX.md](SITE-SANDBOX.md).

Müşterinin her programı tek bir systemd korumasında çalışır: yapay zekâ ve otomasyon uygulamaları
(`celiksvc-<id>` ve kurulum adımı `celiksvcinst-<id>`), Python uygulamaları ve yüklenen
programlar (`celikrt-<id>`), alpha.127'den beri de Node.js siteleri (`celikapp-<site no>` ve
kurulum adımı `celikappinst-<site no>`). Her program rastgele kod sayılır. Yüklenen bir Go programı Python
başlatabilir; bu yüzden güvenlik sınırı bu korumadır, sunucuda hangi dillerin kurulu olduğu
değildir.

Kod `internal/sitesandbox` içindedir. Hizmet uygulamaları birimlerini bununla yazar; çalışma
ortamı işi de Python uygulamaları ve yüklenen programlar için bunu kullanır. Yüklenen programlar
[RUNTIME-APPS.tr.md](RUNTIME-APPS.tr.md) belgesinde anlatılır.

## 1. Her programın aldığı koruma

| Alan | Ayarlar |
|---|---|
| Hesap | Sitenin kendi hesabı, asla root değil; `NoNewPrivileges`, boş yetki kümesi. `RestrictSUIDSGID` hizmet uygulamalarında, Python uygulamalarında, yüklenen programlarda ve Node.js sitelerinde vardır; sitenin kendi PHP hizmetinde ve araç adımlarında (§10) yoktur. Sitenin belge klasörleri web sunucusunun grubuyla set-group-ID'dir ve PHP uygulamaları yeni klasörleri üst klasörün kipiyle açar (örneğin WordPress'in yüklemeleri); `RestrictSUIDSGID` bunu reddeder. Bu satır olmadan sitenin PHP'si sitenin kendi dosyalarına set-user-ID ve set-group-ID bitlerini koyabilir; ortak PHP hizmetindeki her sitenin PHP'si de kendi dosyalarına bunu her zaman yapabiliyordu, sunucunun sahibi siteye dosya erişimi verdiyse sitenin hesabı da SFTP ya da SSH (komut satırı) ile yapabilir (FTP yapamaz: yalnız izin bitlerini korur). Geçerli olmaya devam edenler: sitenin her biriminde `NoNewPrivileges` sayesinde set-ID bir program hiçbir yetki kazanmaz; hesabın hiçbir yeteneği yoktur; hesap bir dosyayı başka bir hesaba ya da üyesi olmadığı bir gruba veremez. |
| Dosyalar | `ProtectSystem=strict`, `ProtectHome`, `PrivateTmp` (/tmp ve /var/tmp birime özeldir, durunca silinir), `PrivateDevices`, `UMask=0077`. Barındırma ağacı boş ve salt okunurdur; içine yalnız programın kendi klasörü bağlanır. Yazılabilen tek yer o klasördür. |
| Gizlenen yollar | `/run/celikpanel` (ajan soketi), `/run/php` ve `/run/php-fpm` (bütün sitelerin PHP-FPM soketleri), `/etc/celikpanel`, `/var/lib/celikpanel*`, `/var/log/celikpanel`, `/root`, `/opt/celikpanel/toolchains`, `/var/spool/postfix` (`sendmail` yolu dahil) ve en sonda `/run/celikpanel-ftp` (sitelerin ek FTP/SFTP girişlerinin kapalı klasörleri, §2.2). |
| Çekirdek | Çekirdek ayarları, modüller, günlükler, saat, makine adı, cgroup ağacı ve ad alanları korunur. `PrivateIPC` açıktır. |
| Sistem çağrıları | `@system-service` grubu kullanılır. Hata ayıklama, bağlama (mount), ham giriş/çıkış, yeniden başlatma, takas, modül, eski çağrılar ve çekirdek anahtarlığı bu gruptan çıkarılır. `process_vm_readv`/`writev` çağrıları da kapalıdır. R5a'dan (17 Aralık 2026) beri ayrı bir satırla io_uring de kapalıdır (`SystemCallFilter=~io_uring_setup io_uring_enter io_uring_register`; CelikPanel'in kendi programını çalıştıran veritabanı aracının kendi örneğinde yok). Kapalı bir çağrı "Operation not permitted" ile başarısız olur (`SystemCallErrorNumber=EPERM`). io_uring isteyen bir programa izin verilmediği söylenir (io_uring kapalıyken çekirdeğin kendi verdiği yanıt): Node.js onsuz devam eder (ölçüldü); io_uring'i şart koşan bir program çalışmaz. |
| Süreçler | Başka kullanıcıların süreçleri görünmez. |
| Ağ | Ham soket ve paket soketi açılamaz. Bulut üst veri adresleri (169.254.169.254 ve benzerleri) ile bağlantı yerel (link-local) adresler kapalıdır. Program yalnız kendi döngü (loopback) portlarına bağlanabilir. Başka port, 0 numaralı port ve UDP kapalıdır. |
| Posta | SMTP çıkış engeli (§3). |
| Sınırlar | Bellek (takas yok), işlemci, süreç ve açık dosya sınırları uygulanır. Günlük hızı sınırlıdır: 30 saniyede en çok 1000 satır. Program 5 dakikada 5 kez çökerse yeniden başlatılmaz. |

**Türe göre eklenenler:**

- **Python uygulamaları ve yüklenen programlar:** `/proc` içinde yalnız süreçleri görür (`ProcSubset=pid`).
- **Python uygulamaları bundan fazlasını almaz:** temel küme ve `ProcSubset=pid`; `MemoryDenyWriteExecute` ve `NoExecPaths`/`ExecPaths` yok. Yorumlayıcı ortamındaki kendi eklenti modüllerini çalıştırır, bazı paketler çalışırken kod üretir; bu ayarlar sıradan uygulamaları bozardı. Bu yüzden bir Python uygulaması sunucunun başka programlarını (`/bin/sh` dahil) başlatabilir; neye ulaşacakları bu korumanın izin verdiğidir. Ortamının kurulumu geçici `celikrtbuild-<no>` biriminde çalışır: aynı hesap ve koruma, dinlenen port yok, PyPI için dışa bağlantı açık, posta portu engeli yerinde ([RUNTIME-APPS.tr.md §18](RUNTIME-APPS.tr.md)).
- **Yüklenen programlar:** yazılabilir belleği çalıştıramaz. Yalnız kendi klasöründen ve paylaşılan kitaplıklardan program çalıştırabilir: `/bin/sh`, `python3` ve `ld.so /usr/bin/python3` başarısız olur. Bu ek bir derinlik katmanıdır; asıl sınır değildir. Sahibi "Bu program çalışırken kod derler" ayarını açan program (D-049, hak varsa) `MemoryDenyWriteExecute` olmayan aynı birimi, bunu söyleyen bir açıklamayla alır; geri kalan her şey kalır ve kanıt Panel'in kaydına uyar ([RUNTIME-APPS.tr.md §7a](RUNTIME-APPS.tr.md)).
- **Hizmet uygulamaları:** alpha.118'deki tam `/proc` görünümünü korur. Node.js `/proc/cpuinfo` dosyasını okur ve bu görünüm n8n üzerinde henüz ölçülmedi.
- **Node.js siteleri** (alpha.127, kod `internal/nodesite`): temel küme ve tam `/proc` görünümü
  (hizmet uygulamaları gibi: `os.cpus()` işlemci göremese, işçi sayısını ondan hesaplayan kod hiç
  işçi başlatmazdı; `ProtectProc=invisible` başka hesapların süreçlerini yine gizler).
  `MemoryDenyWriteExecute` yok (V8 JavaScript'i çalışırken derler), `NoExecPaths` yok (npm proje
  betiklerini `/bin/sh` ile çalıştırır). Ayrıca:
  - **Tek Node.js sürümü.** `/opt/celikpanel/runtimes` boş ve salt okunur bir
    `TemporaryFileSystem`; içine yalnız sitenin seçtiği sürüm salt okunur bağlanır. Planın izin
    vermediği bir sürüm tam yoluyla da başlatılamaz; kaynak root'undur, barındırma ağacı dışındadır.
  - **Kendi klasörü.** Uygulama klasörü sitenin belge köküdür (`<site evi>/public_html`) ve
    yardımcı onu her uygulama klasörü gibi bağlar (§1a). `HOME`, `<belge kökü>/.home`'dur (npm
    önbelleği `HOME/.npm`). `PATH` önce sürümün `bin` klasörü, sonra `/usr/bin:/bin`.
  - **Kendi portu.** Siteye verilen port (eskisi gibi 1024–65535; Panel diğer sitelerinkiyle
    karşılaştırır); `SocketBindAllow` yalnız onu açtırır. `PORT`, `HOST=127.0.0.1` ve
    `NODE_ENV=production` verilir.
  - **Başlatma komutu** müşterinin kabuk komut satırı olarak kalır ve sitenin hesabıyla, koruma
    içinde `ExecStart=/bin/sh -c "<komut>"` olarak çalışır. Kabuk tam yazılanı alacak biçimde
    yazılır (`%` → `%%`, `$` → `$$`, `\` ve `"` kaçışlı; satır sonu reddedilir).
  - **Sınırlar** (bu sürümde sabit; önceden Node.js sitesinin sınırı yoktu): `MemoryMax=1536M`,
    `CPUQuota=200%`, `TasksMax=512`; kurulum adımı `MemoryMax=2048M` alır.
  - **Kurulum adımı** `celikappinst-<site no>` (Barındırma sekmesindeki "Paketleri kur ve
    derle"): geçici birim; aynı koruma, port yok, npm deposu için dışa bağlantı açık, posta
    engeli yerinde. `npm ci` (`package-lock.json` yoksa `npm install`) `--no-audit --no-fund
    --foreground-scripts`, ardından `npm run build --if-present` ayrı komut satırları olarak
    sürümün kendi node'uyla çalışır. Yalnız birimi zaten korumada olan sitede çalışır; çalışan
    uygulamaya dokunmaz.

**systemd 257 ve sonrasında:** program kendi ad alanında 1 numaralı süreçtir (`PrivatePIDs`) ve cgroup ağacı sıkı biçimde salt okunurdur.

**Geçici birimler** (`systemd-run --property` ile başlatılan Python kurulumu
`celikrtbuild-<no>` ve hizmet uygulaması kurulumu `celiksvcinst-<no>`) aynı
ayarları alır, ama systemd-run'ın okuyabildiği biçimde. systemd 257'nin
systemd-run'ı `ProtectControlGroups=strict` değerini kabul etmez; birim dosyası
eder. Bu yüzden geçici birimde aynı etkiyi veren `ProtectControlGroupsEx=strict`
kullanılır. alpha.119 deneme turu 2'de her Python kurulumu "Failed to parse
ProtectControlGroups: strict" hatasıyla başlayamamıştı. systemd-run'a verilen
her ad, onu okuyan en eski systemd ile birlikte
`sitesandbox.TransientPropertyMinimums` içinde yazılıdır. Testler her listeyi
systemd 249, 252, 255, 256, 257, 258 ve 262 için denetler.

## 1a. App klasörü korumaya nasıl girer

systemd bir birimin yollarını root olarak, ana sistemde çözer ve bağlantıları izler:
`BindPaths=` kaynağı ve `EnvironmentFile=`. Site klasörü sitenin hesabınındır. Hesap,
CelikPanel'in denetimiyle başlatma arasında ya da sonraki bir yeniden başlatmadan önce app
klasörünün adını değiştirip yerine bir bağlantı koyabilir. Birim klasörü adıyla anarsa systemd
bağlantının gösterdiği yeri bağlar: başka bir sitenin klasörünü ya da `/etc/celikpanel`'i. Unix
izinleri yine geçerli olurdu, ama koruma onlara dayanmamalı.

Bu yüzden hiçbir birim ana sistemde site klasörünün içindeki bir yolu anmaz. Her korumalı birim
bir **bağlama birimi** gerektirir: `celikpanel-sandbox@<birim adı>.service` (`Requires=` ve
`After=`); şablonu `/etc/systemd/system/celikpanel-sandbox@.service`. Bağlama biriminde hiçbir
koruma ayarı yoktur; **koruma yardımcısını** root olarak ana sistemin bağlama ad alanında çalıştırır
(ayrı birim gerekir: systemd `BindPaths=` ve `TemporaryFileSystem=` ayarlarını birimin her
komutu için, `ExecStartPre=+` dahil, kurar). Korumalı birim başlamadan önce yardımcı:

1. Korumalı birimin kendi `User=`, `BindPaths=` ve `EnvironmentFile=` ayarlarını systemd'den
   okur (`systemctl show`). Hangi klasörü bağlayacağını başka hiçbir şey söylemez.
2. App klasörünü `/var/www/celikpanel` içinden, her seferinde bir klasör olmak üzere (`sites`,
   sonra sitenin `sites/<alan adı>` klasörü, D-053, sonra onun altındaki klasörler)
   `openat2(RESOLVE_BENEATH | RESOLVE_NO_SYMLINKS | RESOLVE_NO_MAGICLINKS)` ile açar.
   Yoldaki her bağlantı reddedilir. Site klasörünün altında bağlama noktası da reddedilir
   (`RESOLVE_NO_XDEV`).
3. Sahipleri denetler: barındırma kökü ve onun `sites` klasörü root'undur, başkası yazamaz.
   Site klasörü ve altındaki her klasör sitenin hesabınındır. Hesabın ev klasörü o site
   klasörü olmalı ve hesap olağan bir hesap olmalı (uid 1000 ya da üstü).
4. Açtığı klasörü adıyla değil tanımlayıcısıyla `/run/celikpanel-sandbox/<birim>/app` noktasına
   `nosuid` ve `nodev` olarak, alt bağlamalar olmadan bağlar (`open_tree`, `mount_setattr`,
   `move_mount`; bunlar olmayan çekirdekte `/proc/self/fd/<n>` ile `mount`). Sonra bağlama
   noktasının tam o klasörü gösterdiğini denetler. `/run/celikpanel-sandbox` ve her birimin
   klasörü root'undur, kipi 0700.

**Köklerin kendi bağlamaları (R4c, 17 Aralık 2026; aynı gün düzeltildi).** 4. adımdan önce
yardımcı `/run/celikpanel-sandbox` klasörünün kilidini alır (klasörün `flock`'u) ve klasörü kendi
bağlama noktası yapar; bu bağlama noktası **kendine ait bir eş grubunda paylaşımlıdır** (`/run`'ın ya
da `/`'nin grubunda değil; `sandboxbind.EnsureRootMount`); kilidi kendi bağlaması yapılana dek tutar.
Bir birimin bağlama ad alanı ana sistemin bir kopyasıdır ve ana sistemin sonraki bağlamalarını ve
ayırmalarını almaya devam eder (systemd'nin varsayılanı, değişmedi: sahibin diskleri her birimde gelip
gider, D-022). Her site birimi ve görev `/run/celikpanel-sandbox` klasörünü gizler (§2.3): bu,
başladığı anda kendi görünümünde klasörün bağlamasının kopyasını, o an var olan bağlamalarla birlikte
ayırır; sonra yapılan bir bağlama yalnız o bağlamanın kopyalarına ulaştığından orada konacak yer
bulamaz. Birimin kendi `BindPaths=` kaynağı o klasörün altındadır ve çalışmaya devam eder: systemd bir
bağlamanın kaynağını kurduğu görünümde değil, ana sistemin ağacında çözer. Başka her ad alanı (Panel,
posta sunucuları, systemd-logind, sahibin değiştirdiği bir birim, veritabanı aracının örneği), sonraki
bağlamaları da ayırmalarını da alan bir kopya tutar; böylece bir sitenin klasörü, birimi durduktan
sonra hiçbir yerde meşgul kalmaz: siteleri durduran sahip, onları tutan diski ayırabilir. Klasör
kendi bağlamasını aldığında zaten var olan bir ad alanı (alpha.170'ten güncellenen, çalışan bir
sunucuda) ana sistemin artık hiçbir şey geçirmediği bir kopya tutar: systemd 257'de ölçüldü, eski
bağlamaların hiçbirini tutmaz ve yeniden başlayana dek sonraki hiçbirini almaz. (R4c'nin ilk
biçimi klasörü **özel** (private) yapıyordu; B incelemesi, bir sitenin bağlaması varken başlayan bir
hizmetin, site durup disk ayrıldıktan sonra o bağlamayı ve onunla sahibin diskini tuttuğunu ölçtü:
D-022'nin zararı. Paylaşımlı biçim düzeltme turunda ölçüldü: disk serbesttir.) Bedeli: klasörü
gizlemeyen bir birim, sonraki bağlamaları alpha.170'teki gibi görür (§2.3). Tablo durumları birbirinden
ayırır ve her biri kilit altında, tekrarlanabilir biçimde ele alınır:

- bağlama noktası değil, altında hiçbir şey bağlı değil (her açılış: `/run` boştur): kendi üstüne
  bağlanır, özel, sonra paylaşımlı yapılır (kendine ait bir grup);
- bağlama noktası değil, altında bağlamalar var (alpha.170'ten güncellenen, çalışan bir sunucu): kendi
  üstüne **alt bağlamalarıyla birlikte** bağlanır; böylece her bağlama aynı anda yeni katmanda kendi
  yolundadır; yeni katman özel, sonra paylaşımlı yapılır ve yeni katmanın artık örttüğü her eski
  bağlama, klasörün önceden açılmış bir tanımlayıcısı üzerinden ayrılır. Bir birimin durması kendi
  bağlamasını yine bulur. (Ölçüldü: klasörün üstüne bir `tmpfs` ya da alt bağlamaları olmadan kendi
  üstüne bağlama, var olan bağlamaları örter ve geride bırakır; yalnız alt bağlamalarıyla bağlama eski
  bağlamaları örtülü bırakır; bağlama noktası olmayan bir klasörde `--make-private` başarısız olur.)
- kendi bağlama noktası olup hâlâ asılı olduğu bağlamanın eşi olan (yayılım değişmeden önce durdurulan
  bir yardımcı) ya da köle olan: özel, sonra paylaşımlı yapılır; özel olan (iki değişiklik arasında
  durdurulan bir yardımcı): paylaşımlı yapılır; kendine ait bir grupta paylaşımlı olan: hiçbir şey
  yapılmaz;
- altında hâlâ örtülü bağlamalar olan kendi bağlama noktası (alt bağlamalarıyla bağlama ile eski
  katmanın ayrılmasının sonu arasında durdurulan bir yardımcı): yalnız kopyaları tutan üst katman özel
  yapılır ve ayrılır, alt bağlamalarıyla bağlama yolu yeniden işler. Alt bağlamalarıyla bağlamadan,
  özel adımdan ve paylaşımlı adımdan sonra durdurma için ölçüldü: sonra her bağlama kendi yolunda bir
  kezdir, çalışan bir birim kendi klasörünü okumayı sürdürür, durması kendi bağlamasını bulur, geride
  hiçbir şey kalmaz (üst katman önce özel yapılmalıdır: `/run`'ın eşiyken onu ayırmak örtülü
  bağlamaları da götürdü). Bir bağlamayı yalnız üst katmanın tuttuğu yerde (eski katmanın ayrılmasının
  ortasında durdurma, mikrosaniyelik bir aralık) hiçbir şey değiştirilmez: çalışma örtülü bağlamaları
  adlandırır, Şu anki sorunlar aşağıdaki satırı gösterir ve onlar sunucu yeniden başlayana dek kalır
  (hiçbir bağlama yeniden başlatmadan sağ çıkmaz). Bu durumun dışında hiçbir şey örtülmez, hiçbir şey
  geride kalmaz.
- (R4c6) klasörün kendi üstüne bağlanmışı olmayan bir üst bağlama sunucunun sahibinindir: elle oraya
  bağladığı bir dosya sistemi ya da başka bir klasör. Yardımcının katmanları her zaman klasörün,
  üzerinde durduğu aygıttaki kendi yoludur; bu yüzden tablo onları ayırır (`OwnersTopMount`: üst
  bağlamanın kök alanı ve aygıtı, altındaki klasörünküyle karşılaştırılır). Böyle bir bağlama asla özel,
  paylaşımlı yapılmaz ya da ayrılmaz: çalışma onu adlandırır, Şu anki sorunlar aşağıdaki satırı gösterir,
  her birim eskisi gibi başlar ve sahip onu kaldırana ya da sunucu onsuz yeniden başlayana dek bir sitenin
  hesabıyla hiçbir adım çalışmaz. Zaten kendine ait bir grupta paylaşımlı olan olduğu gibi kullanılır.

Aynısı aynı yardımcıyla girişlerin hapislerinin kökü `/run/celikpanel-ftp` için (her birimin
bağlamasından ve her `ftp-bind`'den önce) ve dosya erişimi görünümlerinin kökü
`/var/www/celikpanel/access` için yapılır. Bu sonuncusu sahibin kendi dosya sisteminin üzerindedir ve
yalnız altında bir görünüm bağlıyken ya da bağlanmak üzereyken (orada bir hesabın klasörü görünümünü
bekler) bağlama noktası yapılır: ajan bir görünümün birimini başlatmadan hemen önce, yardımcı ve ajanın
site görünümü denetimi (§2.3) de tablo altında bir bağlama gösterdiğinde ya da orada bir hesabın klasörü
olduğunda yapar. Dosya erişimi olmayan bir sunucuda orada olağan bir klasör kalır. Dosya erişimi olan
bir sunucunun her açılışında görünümlerin birimleri ile sitelerin yardımcıları o klasörde tek bir kilit
altında buluşur: ilk yardımcı onu kendi bağlama noktası yapar (kendi üstüne, ya da ondan önce görünümler
bağlandıysa alt bağlamalarıyla birlikte), ondan sonra bağlanan bir görünüm, her site biriminin gizlediği
yeni katmana konar. Her görünüm birimi bağlama ve ayırma satırlarında kilidi alır (klasörün util-linux `flock`'u,
[FILE-ACCESS-VIEW.md](FILE-ACCESS-VIEW.md) §2); böylece hiçbir görünüm değiştirilmekte olan bir
katmana konmaz. Bunun için CelikPanel'in yardımcıdan başka hiçbir parçası gerekmez; yardımcı yerel bir
dosyadır (§4), bir de util-linux. Çekirdek izin vermezse (alışılmadık bir çekirdek ya da bir
kapsayıcı), birim tam eskisi gibi başlar; günlük bunu iki dilde, durumu gösteren komutla
(`findmnt -o TARGET,PROPAGATION <klasör>`) söyler ve panelin Şu anki sorunlar bölümünde bunun için tek
bir satır olur (§2.3).

Yardımcı hiçbir ortam dosyası okumaz. Bir birimin değerleri yalnız barındırma ağacının dışındaki,
root'a ait ve Ajan'ın bağlantı izlemeden yazdığı dosyadan gelir: hizmet uygulaması için
`/etc/celikpanel-svcapps/celiksvc-<id>.env` (alpha.118 güvenlik düzeltmesi,
[AI-APPS.tr.md](AI-APPS.tr.md) §5), çalışma zamanı uygulaması için `/etc/celikpanel-runtime/`
([RUNTIME-APPS.tr.md](RUNTIME-APPS.tr.md)). Site klasöründeki hiçbir dosya ve onun hiçbir kopyası
bir birimin ortamı olmaz.

Korumalı birimde `BindPaths=/run/celikpanel-sandbox/<birim>/app:<app klasörü>` bulunur: program
klasörünü olağan yolunda, bunun dışında boş olan barındırma ağacında görür.
`WorkingDirectory=`, `ExecPaths=` ve `ExecStart=` de bu yolu anar, ama systemd onları koruma
içinde çözer; orada bu yol bağlanan klasördür. Bağlama klasörün kendisini tutar: klasörün adı
sonradan değişse ya da yerine bağlantı konsa çalışan program etkilenmez.

Bağlama birimi korumalı birimin parçasıdır (`PartOf=`): korumalı birimin her başlatılması,
durdurulması ve yeniden başlatılması (panelden, sahipten ya da açılışta) onu da başlatır,
durdurur ya da yeniden başlatır; her başlatma yeniden denetler. Korumalı birim artık çalışmıyorsa
bağlama birimi kendiliğinden durur (`StopWhenUnneeded=`); çıkmış bir program sonraki başlatmada
yeniden denetlenir. Bir çökmeden sonraki otomatik
yeniden başlatma (`Restart=on-failure`) zaten denetlenmiş bağlamayı korur.

Yardımcı kapalı kalır. Bir denetim ya da bağlama başarısız olursa bağlama birimi başarısız olur
ve korumalı birim başlamaz ("bir bağımlılık işi başarısız oldu"). Bağlama biriminin günlüğü
klasörü ve nedeni İngilizce ve Türkçe yazar (`journalctl -u celikpanel-sandbox@<birim adı>`).
Panel `app_folder_not_real` (bağlantı, klasör değil, bağlama noktası: müşteri gerçek klasörü
geri koyar) ya da `app_folder_not_owned` (yönetici sahibini düzeltir) gösterir. Ajan da aynı
yürüyüşü, bağlamadan, bir birimi yazmadan ya da başlatmadan önce ve başlatma başarısız olduğunda
yapar. Bağlama birimini durdurmak bağlamayı kaldırır.

**Hiçbir root komutu müşterinin ortamını dinamik yükleyiciyle almaz.** systemd bir birimin her
komutuna birimin ortamını verir; bu ortamda müşterinin girdiği değerler vardır. Korumalı
birimin root komutları yalnız yardımcının `egress-add`/`egress-remove` çağrılarıdır (§3):
yardımcı statik bir Go programıdır, ortamını yok sayar ve nft'yi boş bir ortamla başlatır.
3. kuşaktan önce birimler nft'yi bu ortamla doğrudan root olarak çalıştırıyordu.

**Yardımcı**, `sandbox-helper` adıyla başlatılan ajan programıdır. Ajan kendini
`/usr/lib/celikpanel-sandbox/sandbox-helper` olarak kopyalar (§4); böylece birimler CelikPanel
kaldırılsa da başlar.

| Sistem | Çekirdek | `openat2` (5.6) | `open_tree`/`move_mount` (5.2) | `mount_setattr` (5.12) | systemd |
|---|---|---|---|---|---|
| Ubuntu 22.04 | 5.15 (GA), 6.x (HWE) | var | var | var | 249 |
| Debian 12 | 6.1 | var | var | var | 252 |
| Ubuntu 24.04 | 6.8 | var | var | var | 255 |
| Debian 13 | 6.12 | var | var | var | 257 |
| Arch | güncel | var | var | var | 258+ |

Yardımcı üç tür uygulama klasörü kabul eder: çalışma ortamı uygulamasının `<site evi>/app`,
hizmet uygulamasının `<site evi>/apps/<uygulama>` klasörü ve alpha.127'den beri Node.js sitesinin
belge kökü `<site evi>/public_html`.

systemd tarafı (şablon birim, `Requires=`/`After=`/`PartOf=`, `BindPaths=kaynak:hedef`,
`RemainAfterExit=` ile `Type=oneshot`) desteklenen her sürümden eskidir. `openat2` olmayan
çekirdekte yardımcı hiçbir şey başlatmaz (`app_folder_unreadable`); ada göre yürüyüşe asla geri
dönmez. WSL Debian 13 üzerinde (systemd 257, çekirdek 6.18) bir kez çalıştırıldı: bağlama,
sitenin hesabından yazma, çalışırken bağlantıyla değiştirme (program kendi klasörünü korudu),
reddedilen yeniden başlatma ve temiz durdurma. Beş sistem laboratuvarda hâlâ ölçülecek.

## 2. Sistemlere göre ve eksik (reduced) düzey

Her ayar yalnız sunucudaki systemd onu tanıyorsa yazılır. BPF olmadan kabul edilip sessizce
uygulanmayacak bir ayar hiç yazılmaz.

| Ayar | Gerekir | Ubuntu 22.04 (249) | Debian 12 (252) | Ubuntu 24.04 (255) | Debian 13 (257) | Arch (258+) |
|---|---|---|---|---|---|---|
| ProtectProc, ProcSubset | 247 | var | var | var | var | var |
| PrivateIPC, ExecPaths/NoExecPaths | 248 | var | var | var | var | var |
| SocketBind | 249 + BPF | BPF varsa | BPF varsa | BPF varsa | BPF varsa | BPF varsa |
| IPAddressDeny | 235 + cgroup v2, engellenen adreslerin içinde adı geçen çözücü yok (§2.1) | var (beklenen) | var (beklenen) | var | var | var |
| PrivatePIDs, ProtectControlGroups=strict | 257 | — | — | — | var | var |
| SMTP çıkış engeli | nft `socket cgroupv2` + cgroup v2 | yoklama tabloyu kabul etti (nft 1.0.2, alpha.123 laboratuvarı) | var (beklenen) | var (beklenen) | var (beklenen) | var (beklenen) |

Ubuntu 22.04 ile Ubuntu 24.04 aynı davranır (sahibin kararı, 5 Kasım 2026). İkisi de alpha.123
laboratuvarında tek eksikle (`bpf_missing`; systemd 249 ve 255 BPF desteği olmadan derlenmiş) **azaltılmış**
ölçüldü; yüklenen programlar, Python uygulamaları ve hizmet uygulamaları ikisinde de aynı ayarları, aynı
kanıtı ve aynı sunumu alır; yalnız dağıtımın Python sürümü farklıdır (3.10 ve 3.12). Debian 12 de
azaltılmış, Debian 13 tamdır. Kodda dağıtıma bağlı bir ayrım yoktur: düzey ölçülen yeteneklerden gelir.

Ajanın salt okuyan yoklaması (`SandboxCapsV1`) dört şeye bakar: systemd sürümü ve BPF desteği,
cgroup v2 ve nft'nin çıkış tablosunu `--check` ile kabul edip etmediği. `--check` hiçbir şeyi
uygulamaz; yoklama sunucuda hiçbir şeyi değiştirmez.

Bunların hepsi tutarsa düzey **tam**, biri tutmazsa **eksik** olur. Ekran her eksiği adıyla gösterir:

- `systemd_old` ya da `systemd_unknown`: systemd 249 sürümünden eski ya da sürümü okunamadı.
- `bpf_missing`: port bağlama kuralı uygulanmıyor. Dinleme denetimi, dışarıya açılan
  programı yine durdurur. Üst veri engeli bu eksiğin parçası değildir (§2.1).
- `cgroup_v2_missing`: sunucu cgroup v2 kullanmıyor (üst veri engeli, port bağlama kuralı
  ve posta engeli bağlanamaz).
- `nft_cgroup_missing`: posta engeli yok. Bu sunucuda programlar yerel posta sunucusu
  üzerinden e-posta gönderebilir.

İki durum eksiklerin yanında **not** olarak gösterilir (11 Aralık 2026, `sitesandbox.Note`). Not bir
eksik değildir: sunucuyu eksik düzeye düşürmez, yöneticinin kabul ettiklerinin parçası olmaz ve hiçbir
işlemi kapatmaz. Yayımlama, başlatma, yeniden başlatma, bir yedeğin geri yüklenmesinin sonundaki
başlatma ve düzeyi ya da eksikleri okuyan her kapı, aynı sunucuda not yokken olduğu gibi davranır; not
görünmeden önce yapılmış bir kabul geçerli kalır (`TestTheTwoNotesCloseNothing`,
`TestTheNotesChangeNoGateOfTheProgramsAndNoAcceptance`). Ekranlar her notu iki düzeyde de kendi
satırında gösterir:

- `resolver_in_block`: `/etc/resolv.conf` dosyasının adını verdiği bir ad sunucusu (çözücü
  kitaplığının sorduğu ilk üç ad sunucusundan biri) engellenen üst veri adreslerinin içinde; bu yüzden
  üst veri engeli yazılmaz (programların ad sorgularını durdururdu); ekran adresi gösterir (§2.1). Bir
  şey yapılması gerekmez ve hiçbir işlem kapanmaz.
- `container`: systemd sunucunun bir konteyner içinde çalıştığını söylüyor (`/run/systemd/container`;
  ekran systemd'nin bildirdiği yöneticinin adını gösterir). Orada üst veri engeli ve port bağlama
  kuralı etkisiz olabilir ve CelikPanel bunları doğrulayamaz. Bu durum hiçbir işlemi kapatmaz; sunucunun
  sahibi bunu konteyneri çalıştıran makinede öğrenebilir.

Eksik düzeyde bir çalışma ortamı yalnız yönetici o eksiği kabul ederse sunulur. Hizmet
uygulamaları düzeyler çıkmadan önce sunulmuştu. Sunucu hangi düzeyi uyguluyorsa o düzeyde
çalışırlar ve yönetici sayfası bu düzeyi gösterir. Node.js siteleri de düzeylerden önce vardı ve
aynı biçimde çalışır: sunucunun uyguladığı düzeyde; düzey ve adı konmuş eksikler Bileşenler →
Node.js altında gösterilir. Ubuntu 22.04 ve 24.04 onlara aynı birimi verir
(`TestNodeUbuntu2204IsUbuntu2404`).

### 2.1 BPF çerçevesi olmadan üst veri engeli (10 Aralık 2026)

`IPAddressDeny=` systemd'nin kendi cgroup soket programını kullanır; BPF çerçevesine
(`systemctl --version` çıktısındaki `+BPF_FRAMEWORK`) yalnız `SocketBindAllow=`/`SocketBindDeny=`
ihtiyaç duyar. systemd'nin kendi sayfası yalnız çekirdeğin desteğini anar
(`systemd.resource-control(5)`, systemd 257; İngilizce metin SITE-SANDBOX.md §2.1'de).
9 Aralık 2026 laboratuvarında Ubuntu 24.04'te (systemd 255, `-BPF_FRAMEWORK`) ve Debian 13'te
(systemd 257) `IPAddressDeny=169.254.169.254` satırlı bir birim o adrese ulaşamadı; zaten çalışan bir
hizmet de satır dosyasına yazılıp systemd yeniden okuduktan sonraki ilk denemesinde, aynı süreçle ve
yeniden başlatılmadan ulaşamadı. Ubuntu 22.04 ve Debian 12 ölçülmedi.

Bu sürüme kadar satır, systemd'de BPF çerçevesi olmayan her yerde yazılmıyordu (site korumalı
alanının ilk sürümü alpha.119'dan beri); bu yüzden Ubuntu 22.04, Ubuntu 24.04 ve Debian 12'deki hiçbir
site biriminde yoktu. Artık cgroup v2 olan ve engellenen adreslerin içinde hiçbir ad sunucusunun
bulunmadığı her yerde (`Caps.AddressBlockEnforced`, aşağıda), her türde yazılır ve kanıt onu orada
bekler. "Yazılır", systemd'nin uygulayabileceği yerde yazılır demektir: cgroup soket programı olmayan
bir çekirdek fark edilmez; konteyner içinde `container` notu engelin etkisiz olabileceğini söyler.

**Engellenen adreslerin içinde bir ad sunucusu (11 Aralık 2026).** Satırın portu yoktur.
`/etc/resolv.conf` engellenen adreslerin içinde bir ad sunucusunun adını veriyorsa (bir bulutun
bağlantı-yerel çözücüsü ya da bir IPv6 bağlantı-yerel adresi), satır bir sitenin programlarının bütün ad
sorgularını durdururdu. Orada satır yazılmaz, aşağıdaki adım onu taşıyan birimlerden çıkarır ve
`resolver_in_block` notu adresi gösterir; not hiçbir işlemi kapatmaz (§2). Ulaşım tablosu (§11)
yürürlükteyken üst veri adreslerini, adı verilen çözücülerdeki ad sorguları dışında, yine reddeder
(§11.1, 3. kural). Engeli de isteyen sunucu sahibi ad sorgularını yerel bir çözücüye yönlendirir; engel
bir sonraki denetimde kendiliğinden yazılır. Dosya ulaşım tablosunun okuyucusuyla okunur; dosya yoksa ya
da hiçbir ad sunucusu adı vermiyorsa, ulaşım tablosunda olduğu gibi yerel çözücüler sayılır. Koşul için
yalnız ilk üç ad sunucusu sayılır, çünkü çözücü kitaplığı yalnız onlara sorar
(`sitesandbox.ResolverLibraryMax`); birinin içeride olması yeter. Ulaşım tablosunun kendi okuması
kısaltılmaz.

**Önceden yazılmış birimler (başlangıçtan sonraki adım).** Her çalışmada yeniden kurulan birim (araç
adımı, Python derlemesi, hizmet uygulaması kurulumu) koşula bir sonraki çalışmasında uyar. Zamanlanmış
görevlerin birimleri başlangıçtan sonraki uzlaştırmada bir kez ve koşul her değiştiğinde yine bir kez
yeniden yazılır (uygulama kaydı koşulu tutar); görev koşula bir sonraki çalışmasında uyar; hiçbir
zamanlayıcı ya da görev yeniden başlatılmaz. Bunun bedeli, zamanlanmış görevi olan her site için en çok
bir `daemon-reload`'dur: bu sürümden sonra bir kez ve koşul her değiştiğinde bir kez. Uzun süre çalışan birimler (programlar, Python uygulamaları, hizmet
uygulamaları, Node.js siteleri, sitenin kendi PHP hizmeti) yalnız o program ya da site üzerindeki bir
işlemle yeniden yazılır; bu yüzden yan kapılar adımı her panel başlangıcından sonra bir kez tek satırı
yerinde, iki yönde bu sürümün yazdığı biçime getirir (engelin geçerli olduğu yerde ekler, adı verilen bir
çözücü engellenen adreslerin içindeyse çıkarır):

- yalnız CelikPanel'in kendi, değişmemiş, güncel kuşaktaki biriminde (mührü doğrulanır), bu sürümün
  yazdığı yerde, `InaccessiblePaths=` satırının hemen altında; metin, sınırların içine taşımanın
  `Slice=` değişikliğinde yaptığı gibi yeniden mühürlenir (§8.4); tek değişiklik bu satırdır, birimin
  geri kalanı önceki sürümün yazdığı gibi kalır;
- her birim, o program ya da site üzerindeki her değişikliğin aldığı kilitle; bu sırada sınırların
  içine taşıma ve panelin güncellemesi bekletilir; saklanan bir taşıma kaydının adını verdiği birim, o
  kaydın geri koyması bitene kadar bekler; dosya yazmadan hemen önce yeniden okunur ve bu arada
  değiştiyse bırakılır;
- ardından tek bir `systemctl daemon-reload`. Hiçbir şey durdurulmaz, başlatılmaz ya da yeniden
  başlatılmaz.

Bir güncellemeden sonraki birkaç dakika, bu adım çalışana kadar, önceden yazılmış birimler önceki
sürümün yazdığı gibi çalışır. Sunucu sahibinin değiştirdiği (ya da yerine bir bağlantı konmuş) birim,
CelikPanel başlığı olmayan dosya ve sahibin değiştirdiği zamanlanmış görev birimi asla değiştirilmez.
Böyle bir birimin satırı taşıyıp taşımadığına dosyalar okunarak değil, systemd'nin yüklediğine bakılarak
karar verilir: bu birimler için salt-okur tek bir `systemctl show` (`IPAddressDeny`), sırasından ve
içinde başka ne olduğundan bağımsız olarak bir küme gibi değerlendirilir; böylece systemd'nin okuduğu her
ek ayar klasörü ve sıfırlama kuralı sayılır, sahibin değişikliği de `daemon-reload` çalıştırdıktan sonra
sayılır. Engelin geçerli olduğu yerde satırı taşımayan birim, eklenecek satırla Şu anki sorunlar'da
gösterilir (sahip yapar; başlığı olmayan dosya sahibin değişikliği olarak değil, ne ise o olarak
gösterilir). Engelin geçerli olmadığı yerde satırı hâlâ taşıyan birim dosyasıyla gösterilir, çünkü kendi
ad sorguları durur: sunucunun sahibi satırı o dosyadan ya da ek ayar dosyasından çıkarıp systemd'ye
yeniden okutur ya da sunucunun ad sorgularını yerel bir çözücüye yönlendirir; satır bir sonraki
denetimde kendiliğinden kalkar. systemd'ye şimdi sorulamayan birim böyle gösterilir (bekler), asla
sahibin değişikliği olarak değil. Eski kuşaktan (1 ya da 2) bir birim iki yönde de ne ise o olarak
gösterilir: yöneticinin korumalı alan yenilemesi (§6) onu bu sürümün biçiminde baştan yazar.
Değiştirilemeyen birim olduğu gibi kalır ve Şu anki sorunlar onun kendiliğinden beklediğini mi, yoksa
nedenine yöneticinin mi bakacağını söyler; systemd'nin reddettiği yeniden okuma da gösterilir; bu
panelin tanımadığı bir neden kodu (daha yeni bir ajandan) ayrıntının günlükte olduğunu ve bir sonraki
denetimin yeniden bakacağını söyleyen düz bir satırdır, asla doğrulanmış bir hata değildir. Panelin saatlik denetimi, yanıtı bir şey
gösterdikçe ya da koşul değiştiğinde bu bölümü yeniden çalıştırır (yalnız bu bölümü, yalnız sunucu
sakinken); böylece nedeni ortadan kalkan satır en geç yaklaşık bir saat içinde gider. Adımı tekrarlamak
hiçbir şeyi değiştirmez.

**Satırı taşımayanlar.** Paylaşılan PHP havuzları (yalnız sitenin kendi PHP hizmetinin birimi vardır),
ajanın site hesabı olarak çalıştırdığı komutlar, SSH ve SFTP oturumları ve sınırlarının içine
taşınmamış sitelerin crontab'ları bu birimlerin dışında çalışır; onlar için engel, yürürlükte olduğu
yerde, ulaşım tablosudur (§11). (SSH ve SFTP oturumları sitenin üç sınırını kendi ayrı paylarıyla
taşır, §9.6, ama bu satırı taşımaz.)

**Satır ne zaman etkili olur.** Yeniden okumadan sonra başlayan birim satırı o başlangıçtan itibaren
taşır. Zaten çalışan bir hizmette yukarıdaki ölçüm (Ubuntu 24.04, Debian 13) satırı yeniden okumadan
sonraki ilk denemede yürürlükte buldu; Ubuntu 22.04 ve Debian 12'de bu ölçülmedi. Hiçbir şey
kimseden bir programı yeniden başlatmasını istemez. Ulaşım tablosu (§11) yürürlükteyken site
hesaplarının bulut sağlayıcılarının üst veri adreslerine bağlantıları da, sahip hesabı
`owner_metadata`'ya yazmadıkça tablo tarafından reddedilir.

**Güncelleme ile adım arasında.** Adım çalışmadan önceki birkaç dakikada, sitenin kendi PHP hizmetinin
durum okuması dosyasında satır olmayan birimi o satırı beklemeden kanıtlar; böylece eksik satır için
sahibin ek dosyaları (drop-in) gösterilmez. Okuma dosyaya göre karar verir: systemd'nin reddettiği bir
yeniden okumadan sonra dosya satırı taşır ama systemd'nin yüklediği birim taşımaz; okuma o zaman satırı
bekler ve systemd dosyayı yeniden okuyana kadar ek dosyaları gösterebilir (Şu anki sorunlar reddedilen
yeniden okumayı gösterir). Bir birimi kanıtlayan her işlem onu önce bu sürümün biçiminde yazar.

**Bir önceki sürüme dönüş.** Önceki sürüm satırı taşıyan birimi kendi birimi sayar (mühür doğrulanır,
kuşak aynıdır), onu eskisi gibi taşır ve başlatır; kanıtı satırı yazmadığı yerde aramaz; satır, o sürüm
birimi yeniden yazana kadar kalır. Bu sürümün görev kaydını değişmiş bir görev dosyası gibi okur ve
sitenin görevlerini, systemd'de BPF çerçevesi olmayan yerde satırsız olarak, bir kez yeniden yazar.
Çözücü koşulunu bilmez: systemd'de çerçeve olan yerde, çözücü ne olursa olsun, yazdığı birimlere
satırı yazar.

### 2.2 Ek girişlerin kapalı klasörleri (13 Aralık 2026)

**Ne açıktı.** Bir sitenin ek FTP/SFTP girişi ([FTP-LOGINS.md](FTP-LOGINS.md))
`/run/celikpanel-ftp/<giriş>` klasörüne kapatılır (root:<site grubu> `0750`; `/run/celikpanel-ftp`
içinde, root:root `0711`); sitenin girişe verdiği klasör `files` üzerine bağlanır; klasörü `/` olan
girişte bu, site klasörünün tamamıdır. Bu korumalı alanın her birimi sitenin hesabı ve grubuyla çalışır
ve görünümündeki `/run` ana sistemin `/run`'ıydı (`ProtectSystem=strict` ile salt-okur; orada §1'deki
yollardan başka gizli bir şey yoktu). Bu yüzden aynı sitenin bir programı, bir girişe verilen klasörü
`/run/celikpanel-ftp/<giriş>/files` altında okuyabiliyordu (girişin adı `/etc/passwd`'dadır); ona
yalnız kendi klasörünü gösteren boş barındırma ağacının ötesine geçiyordu. Birim başladığında var olan
bağlamalar onun görünümünde salt-okurdu; program çalışırken yapılan bir giriş, bağlamaların yayılmasıyla
görünümüne geliyordu, okumamıza göre yazılabilir olarak (ölçülmedi). Başka bir sitenin ya da müşterinin
klasörüne ulaşılamıyordu: başka bir sitenin giriş klasörü kendi grubu olmayana kapalıdır. Zaten site
klasörünün tamamını bağlayan türler (sitenin kendi PHP hizmeti ve araç adımları) bundan bir şey
kazanmıyordu; yüklenen programlar, Python uygulamaları, hizmet uygulamaları, Node.js siteleri ve
bunların derleme ve kurulumları kazanıyordu. Zamanlanmış görevin dosya sistemi korumalı alanı yoktur
(§9.2) ve tasarımı gereği site klasörüne ulaşır; girişlerinin klasörlerini ve içlerindeki dosyaları da
listeliyordu (14 Aralık 2026 gerçek sistem denemesi), bu yüzden onun birimi de onları gizler (aşağıda).

**Artık ne geçerli.**

- Sitenin kodunu ya da sitenin hesabıyla bir adımı çalıştıran her tür, `/run/celikpanel-ftp`
  yolunu tek `InaccessiblePaths=` satırının son sözcüğü olarak gizler
  (`sitesandbox.LoginJailsHidden`); birim dosyasında da geçici biçimde de (derleme, kurulum, araç
  adımı). Veritabanı aracının türü gizlemez: örneği kendine ait, hiçbir sitenin grubunda olmayan
  dinamik bir hesapla çalışır ve listesi kendisinindir (DBMANAGER-JOIN-DESIGN.md §D.2).
- Sitenin zamanlanmış görevi (`celikcron-<site>-<n>.service`) onları tek `InaccessiblePaths=`
  satırının son sözcüğü olarak gizler (`sitesandbox.TaskDirectives`; R4b'den beri §2.3'teki tek
  liste); programların dosya sistemi görünümünden başka bir şey almaz (§9.2). Bu sürümün daha önceki bir derlemesinin yazdığı görev birimini ajanın
  başlangıç adımı yeniden yazar (§9.2, çizim sürümü); düğme gerekmez. Sitenin kodunu çalıştıran her
  birim ailesini adlandıran test aileleri korumalı alanın kendi birim adları listesinden okur; orada
  eksik kalan bir aile testi düşürür. Bir görevden önce bağlama adımı çalışmaz: bir çalışma başlarken
  klasör yoksa (sunucu başladığından beri ne bir girişin birimi ne korumalı bir birim başladı), o
  çalışma ya da onun bıraktığı bir süreç sürerken yapılan bir giriş onun görünümünde görünür. R4c'den
  (17 Aralık 2026) beri bu artık geçerli değil: klasör ilk girişin hapsinden önce yapılan, kendine ait
  bir eş grubunda kendi bağlama noktasıdır (§1a) ve görev onu gizler; bir çalışma sürerken yapılan
  hapis görevin görünümünde konacak yer bulamaz.
- systemd bir birimin görünümünü kurarken eksik olan gizli yolu atlar (`-`); sonradan yapılan bir giriş
  o birimde görünürdü. Bu yüzden bu birimlerin her başlangıcından önce çalışan bağlama adımı (§1a)
  önce `/run/celikpanel-ftp` klasörünü yapar (root'un, `0711`; FTP yardımcısının yaptığının aynısı;
  hangisi önce gelirse gelsin). Yerinde başka bir şey (bağlantı, dosya) varsa başlangıç durur: birim
  klasörleri gizleyemezdi.
- Bir sitenin programının ihtiyaç duyduğu hiçbir şey orada değildir. Tek yazan, ana sistemin ad
  alanında root olarak çalışan korumalı alan yardımcısıdır (`ftp-bind`, `ftp-unbind`, yukarıdaki
  bağlama adımı); tek okuyanlar korumalı alan birimi olmayan sshd ve vsftpd ile ajanın bir girişe
  ilişkin kendi denetimleridir. Girişler çalışmayı sürdürür; bir sitenin programları çalışırken de
  yapılır, değiştirilir, kaldırılır. Okumamıza göre (henüz ölçülmedi): systemd bir birimin
  bağlamalarının ana sistemdekileri almasını sağlar; ana sistemde yapılan ya da kaldırılan bir giriş
  bağlaması her birimin görünümüne yine ulaşır, ama orada systemd'nin gizlediği klasörün altında
  kalır; birimin hiçbir programı ona ulaşamaz ya da onu meşgul tutamaz. Yardımcının bağlama kaldırması
  zaten tembel ayırmadır; çekirdek, bağlama noktası yalnız başka bir görünümde olan bir klasörün
  silinmesine de izin verir.
- Kanıt (§5), veritabanı aracınınki dışında her türde `InaccessiblePaths` içinde yolu, `-` ile ya da
  onsuz, bekler.

**Hesabın kendi kökü: bir sitenin klasörünün bağlandığı ikinci yer (D-052, D-053).** Bu sürümden
beri bir sitenin klasörü, dosya erişimi için site hesabının kendi köküne de bağlanır:
`/var/www/celikpanel/access/<hesap>/<alan adı>` ([FILE-ACCESS-VIEW.md](FILE-ACCESS-VIEW.md));
hesabın SFTP, FTP ve SSH oturumları bu köke kapatılır. Kök barındırma ağacının içindedir; her tür onu
şöyle gizler:

- Sitenin kodunu ya da sitenin hesabıyla bir adımı çalıştıran her tür (yüklenen program, Python
  uygulaması, hizmet uygulaması, Node.js sitesi, sitenin kendi PHP hizmeti ve bunların derleme,
  kurulum ve araç adımları) bütün barındırma ağacını `/var/www/celikpanel` boş ve salt-okur bir
  `TemporaryFileSystem=` olarak görür; içine yalnız kendi klasörü geri bağlanır (§1a). Bu yüzden ne
  `access` ne de başka bir hesabın kökü görünümündedir.
- Veritabanı aracının türü bütün barındırma ağacını gizler (`InaccessiblePaths=` satırı
  `/var/www/celikpanel` yolunu adlandırır; DBMANAGER-JOIN-DESIGN.md §D.2).
- Zamanlanmış görevin dosya sistemi korumalı alanı yoktur (§9.2): sitenin hesabıyla çalışır ve o hesap
  kendi site klasörüne tasarım gereği ulaşır; hesap kökleri root'undur ve başka bir hesabın kökü ona
  kapalıdır (FILE-ACCESS-VIEW.md); yalnız girişlerin klasörlerini gizler (yukarıda).

Kaçış deneme takımı her türün biriminin içinden başka bir hesabın kökündeki ve bir ek girişin
klasöründeki bir dosyayı okumayı dener (§7'nin 1. maddesi).

Bu türlerin her birimi, bu sürüm onu ilk kez yazdığı andan itibaren yolu taşır. Başlangıçtan sonraki
adres engeli adımı (§2.1) yalnız kendi satırını çıkarır ya da geri koyar; `InaccessiblePaths=`
satırını sözcüğü sözcüğüne korur.

**Gerçek sistemlerde ölçülecekler.** Debian ve Ubuntu'da her türün biriminin içinden, klasörü `/`
olan bir giriş varken `/run/celikpanel-ftp` yoluna ulaşılamaz; birim başladıktan sonra yapılan bir
giriş için de; bir program çalışırken yapılan ve kaldırılan giriş; giriş SFTP ve FTP ile hâlâ oturum
açar; girişler varken sunucu yeniden açıldıktan sonra her birim, başlama sırası ne olursa olsun,
klasörü gizler.

### 2.3 Bir site öteki müşterilerden neyi görür (R4b, 16 Aralık 2026)

**Ne açıktı.** Bir sitenin kodu, sunucunun öteki müşterilerinin adlarını barındırma ağacının dışındaki
yerlerde okuyabiliyordu: `/etc/passwd` ve `/etc/group` (her site hesabı ve `celikpanel-site`
grubunun üye listesi), posta eşlemeleri (`/etc/postfix/vmailbox`, `virtual`, `vmailbox_domains`: her
posta kutusu ve yönlendirme adresi, 0644), nginx'in ve ad sunucusunun dosyaları, günlükler,
`/etc/systemd/system` altındaki birim dosyaları ve her birimin açıklamasının listelenebildiği veri
yolu. Zamanlanmış görev ayrıca sunucunun bütün süreçlerini (`/proc`) görüyordu ve boştaki her portu,
sunucunun bir hizmetinin yeniden başlarken geri aldığı bir portu da dinleyebiliyordu.

**Artık ne geçerli.**

- **Tek gizli yollar listesi** (`sitesandbox.SiteHiddenPaths`: `InaccessiblePaths`, ardından
  `NameHiddenPaths`, son sözcük olarak girişlerin klasörleri); sitenin kodunu ya da sitenin hesabıyla
  bir adımı çalıştıran her tür için: programlar, Python uygulamaları, hizmet uygulamaları, Node.js
  siteleri, sitenin kendi PHP hizmeti, bunların derleme, kurulum ve araç adımları ve zamanlanmış
  görevler. Her yol `-` taşır; bir sistemde olmayan bir yol (BIND ya da PowerDNS, Debian ya da Arch)
  hiçbir birimi düşürmez. Veritabanı aracının türü kendi listesini korur (DBMANAGER-JOIN-DESIGN.md
  §D.2).
- **Yol yol ve bir sitenin ihtiyaç duyduğu hiçbir şeyin neden orada olmadığı.** Bir sitenin kodu
  sunucunun hizmetlerine dosyalarıyla değil, ağ ya da soketleri üzerinden ulaşır:
  - `/etc/nginx` (her sitenin sunucu bloğu alan adını söyler): nginx'in ana süreci onu root olarak
    okur; sitenin PHP'sine ve programlarına nginx üzerinden ulaşılır, onlar bu dosyaları okumaz.
  - `/etc/apache2` (D-055: Apache'nin site dosyaları da alan adlarını aynı biçimde söyler): Apache'nin
    ana süreci onu root olarak okur; sitenin PHP'sine Apache üzerinden ulaşılır, o bu dosyaları okumaz.
    H1'den (19 Aralık 2026) beri, Apache'nin başka ailelerdeki adıyla klasörü `/etc/httpd` ile birlikte
    (Debian ve Ubuntu'da yoktur) gizlidir.
  - `/var/log` (alan adı başına web günlükleri, posta günlüğü): korumalı birimler günlüklerini
    `/run/systemd/journal` üzerinden yazar, o kalır; sitenin kendi PHP'si `error_log = syslog` ile
    yazar.
  - `/etc/postfix`, `/etc/postfwd`, `/etc/dovecot`, `/etc/opendkim`, `/var/mail`: posta hizmetleri
    onları root ya da kendi hesaplarıyla okur. Site postayı bir posta kutusunun girişiyle SMTP üzerinden
    gönderir; sunucunun `sendmail` programı bir site biriminin içinde zaten bir şey kazanmıyordu
    (`NoNewPrivileges`; `/var/spool/postfix` R4b'den önce de gizliydi).
  - `/etc/exim4`, `/var/lib/exim4`, `/var/spool/exim4` (H1, 19 Aralık 2026; D-055): öteki posta
    sunucusunun yönlendirmesi ve listeleri, Debian'ın onlardan kurduğu çalışan yapılandırma, bir de kuyruğu
    (iletiler ve adresleri); `/etc/exim`, `/etc/mail` ve `/var/spool/exim` başka ailelerde aynı klasörlerin
    adlarıdır (Arch'ta `/etc/mail` Exim'in yapılandırmasını tutar; Debian ve Ubuntu'da üçü de yoktur,
    yanlarındaki `/etc/mailname` ve `/etc/mail.rc` dosyaları görünür kalır). Exim onları root olarak ya da
    kendi hesabıyla okur; site postayı yukarıdaki gibi SMTP üzerinden gönderir. Exim'in `sendmail`
    programı bir site biriminin içinde zaten bir şey kazanmıyordu (`NoNewPrivileges`: S2'de ölçüldü,
    Exim'in günlük klasöründe durdu ve hiçbir şey kabul etmedi).
  - `/etc/letsencrypt`: sertifikaları nginx ve posta hizmetleri root olarak okur; sitenin kodu TLS'i
    hiçbir zaman kendisi sunmadı.
  - `/etc/bind`, `/var/cache/bind`, `/etc/named.conf`, `/var/named`, `/etc/powerdns`,
    `/var/lib/powerdns`: alan adı başına bir bölge dosyası. Ad çözümleme `/etc/resolv.conf` dosyasını
    okur ve ağ üzerinden sorar.
  - `/etc/systemd/system`, `/run/systemd/transient`: birim dosyaları; onları systemd (PID 1) her
    birimin görünümünün dışında okur.
  - `/run/systemd/userdb`, `/run/dbus`: systemd'nin hesap sorgulama hizmeti ve sistem veri yolu; ikisi
    üzerinden her hesap ve her birimin açıklaması listelenebilir. Hesap sorgulaması `/etc/passwd`
    dosyasına (aşağıdaki süzülmüş kopyaya) düşer; başlama bildirimi kalan `/run/systemd/notify`
    yolunu kullanır.
  - `/run/systemd/units`, `/run/systemd/sessions`, `/run/systemd/users`, `/run/utmp` (düzeltme
    turu): systemd'nin başlattığı birimlerin ve oturum açmış oturumların ve hesapların kayıtları; site
    birimlerini ve hesaplarını adlandırırlar. Bir sitenin çalıştırdığı hiçbir şey onlara gerekmez; bir
    site biriminin içinde `who` ve `w` kimseyi göstermez.
  - `/etc/ssl/celikpanel` (düzeltme turu): alan adı başına sertifika kopyaları. Onları nginx, Postfix,
    Dovecot ve vsftpd root olarak okur, ajan yazar; CelikPanel'in bir site için çizdiği hiçbir birim
    (programlar, Python uygulamaları, hizmet uygulamaları, Node.js siteleri, sitenin kendi PHP'si,
    görevler ve adımları) bir sertifika yolu anmaz. `/etc/ssl`'in geri kalanı kalır: sitenin kodu
    çağırdığı sunucuların sertifikalarını `/etc/ssl/certs` ile doğrular.
  - `/var/www/celikpanel/access` (düzeltme turu): dosya erişimi görünümlerinin kökü; bağlamaları
    çekirdeğin bağlama tablosunda (`/proc/self/mountinfo`) alan adlarını anar. `InaccessiblePaths=`,
    gizlenen bir klasörün altındaki her bağlamayı birim başlarken birimin kendi görünümünde ayırır;
    böylece birimin tablosunda onun için tek satır kalır, girişlerin klasörlerinde
    (`/run/celikpanel-ftp`) olduğu gibi. Düzeltme turunda ölçüldü: `TemporaryFileSystem=` de onları
    kaldırır, ama eksik bir klasörü (ve üst klasörlerini) sunucunun gerçek dosya sisteminde oluşturur
    ve `-` biçimi yoktur.
  - `/run/celikpanel-sandbox` (R4c, 17 Aralık 2026): korumalı alan yardımcısının klasörü; çalışan her
    site birimi için, kaynağı o sitenin klasörü (dolayısıyla alan adı) olan bir bağlama (§1a). Aynı
    biçimde gizlenir; bu, birimin klasörün kendi bağlamasının kopyasını ayırır (§1a), böylece birim
    başladıktan sonra yapılan bir bağlama da ona ulaşmaz; birimin kendi `BindPaths=` kaynağı onun altındadır ve çalışmaya devam eder
    (systemd bir bağlamanın kaynağını ana sistemin ağacında çözer: systemd 257'de ölçüldü, systemd
    249'un `namespace.c` dosyasında okundu).
  - `/etc/ssh/sshd_config.d`, `/etc/vsftpd`, `/etc/cron.allow`, `/etc/at.allow`: hesapları adlandıran
    giriş ve iş kuralları; onları okuyan sunucular (sshd, vsftpd, cron, at) site birimi değildir. Bir
    görevdeki SSH istemcisi kalan `/etc/ssh/ssh_config` dosyasını okur.
  - `/etc/passwd-`, `/etc/group-`, `/var/backups`, `/etc/subuid`, `/etc/subgid` ve yedekleri:
    hesapların kopyaları ve listeleri.
  - CelikPanel'in alan adlarını ya da posta kutularını adlandıran ve yalnız ajanın ya da bir posta
    hizmetinin okuduğu kendi depoları: `/etc/celikpanel-reach`, `/run/celikpanel-reach`,
    `/var/cache/celikpanel` ve `/var/lib/celikpanel-dkim`, `-site-certificates`, `-acme`, `-postfwd`,
    `-quota-warning`, `-mail-renewal`, `-imports`, `-webmail`.
  - Bilerek gizlenmeyenler: `/etc/celikpanel-cron` (görevin kendi kabuğu betiğini görevin görünümünde
    oradan okur) ve `/etc/celikpanel-php` (sitenin kendi PHP ana süreci yapılandırmasını oradan sitenin
    hesabıyla okur). İkisi de siteleri yalnız numarasıyla adlandırır ve her sitenin klasörü ya da
    dosyası grubuyla ötekilere kapalıdır.
- **Süzülmüş hesap dosyaları.** Her site hesabı için root `/etc/celikpanel-passwd/<hesap>/passwd` ve
  `group` dosyalarını tutar (klasör ve üst klasör root'un `0700`, dosyalar root:root `0644`): sistemin
  hesapları ve grupları (`/etc/login.defs` içindeki `UID_MIN`/`GID_MIN` değerinin altında bir
  numarası olanlar ve `nobody`/`nogroup`), sitenin kendi hesabı ve grupları; her üye listesi bu
  hesaplara indirilir. Sitenin her birimi onları `/etc/passwd` ve `/etc/group` üzerine salt-okur bağlar
  (`BindReadOnlyPaths=`, `-` olmadan: eksik bir dosya gerçek dosyayı göstermek yerine başlamayı
  durdurur). Böylece `getent passwd`, başka bir hesabın `id` çıktısı, paylaşılan bir klasörün `ls -l`
  çıktısı başka hiçbir sitenin hesabını göstermez; kopyada olmayan bir sahip numara olarak görünür.
  Düzeltme turundan beri kopya, birimin kendi hesabı dışında bir sitenin her hesabını numarası ne olursa
  olsun dışarıda bırakır (birincil grubuyla ya da üye listesiyle `celikpanel-site` grubunun üyesi olan
  ya da ev klasörü sitelerin veya erişim görünümlerinin kökü altında olan); böylece `UID_MIN` altında
  açılmış bir müşteri hesabı sistem hesabı sayılmaz, dışarıda bırakılan bir hesapla aynı adı taşıyan
  bir grup da; `/etc/passwd` içinde satırı olmayan bir hesap (başka bir hesap kaynağından) dosya almaz
  ve birimi reddedilir. Ajan
  onları, onları bağlayan bir birimi yazmadan önce yazar (yazılamazsa birim `account_view_unwritten`
  ile reddedilir), bir site hesabı açtığında yazar (hesabı sildiğinde kaldırır) ve her başlangıçta
  yeniden yazar (kalanlar yeniden yazılır, gidenlerinki kaldırılır). Başka bir hesabın açılması ya da
  silinmesi hiçbir öteki sitenin dosyalarını değiştirmez: onlarda yalnız sistemin hesapları ve sitenin
  kendi hesabı vardır.
- **Zamanlanmış görev** `ProtectProc=invisible` (yalnız kendi hesabının süreçleri), süzülmüş hesap
  dosyaları ve tek listeyi alır; systemd'nin uyguladığı yerde (`Caps.SocketBindEnforced`: birleşik
  hiyerarşide BPF çerçevesi) `SocketBindDeny=any` alır: görev hiçbir portu dinlemez, kendi dış
  bağlantıları için yerel bir porta da bağlanamaz. Düzeltme turundan beri, bir sitenin kodunu
  çalıştıran öteki her tür gibi `PrivateTmp=yes` de alır: `/tmp` ve `/var/tmp` klasörleri kendisinindir
  ve her çalışma bitince kaldırılır (§9.2). Programların türünden bir dosya sistemi korumalı alanı hâlâ
  yoktur (§9.2): `ProtectSystem=` yok, kendine ait barındırma ağacı yok; sitenin klasöründe
  yazabildikleri değişmez.
- **Sitenin kendi PHP hizmeti** systemd'nin uyguladığı yerde zaten `SocketBindDeny=any` taşıyordu
  (yalnız kendi soketini dinler); BPF çerçevesi olmayan bir sunucuda satır hiçbir tür için yazılmaz,
  var olan port koruması ve onun "port tutuluyor" adlandırması kalır; `bpf_missing` açığı orada bir
  sitenin programlarının, görevlerinin ve PHP'sinin, sunucunun bir hizmeti yeniden başlarken onun
  portunu alabileceğini söyler.
- **Açıklamalar.** Bu sürümden itibaren CelikPanel'in yazdığı bir birim, tek `Description=` satırında
  siteyi numarasıyla ya da birimi adıyla anar, alan adıyla asla (görev, zamanlayıcısı, Node.js sitesi,
  program, Python uygulaması, hizmet uygulaması, sitenin dilimi); düzeltme turundan beri geçici
  adımlar da öyle (Git ile yayımlama ve Node.js kurulumu siteyi numarasıyla, Python derlemesi
  birimini adıyla anar).
- **Posta eşlemeleri** `vmailbox`, `virtual` ve `vmailbox_domains` ve dizinleri root:postfix
  `0640`'tır (TENANT-ISOLATION.tr.md §3).

**Bağlama tablosu (R4c, 17 Aralık 2026).** Her site birimi kendi klasörünü
`/run/celikpanel-sandbox/<birim>/` altından bağlar; bir dosya erişimi görünümü
`/var/www/celikpanel/access` altında, bir girişin hapsi `/run/celikpanel-ftp` altında bir bağlamadır;
sunucunun bağlamaları her birime ulaşır (Debian ve Ubuntu'da `/` paylaşımlıdır ve systemd ana sistemin
sonraki bağlamalarını birime geçirir; sahibin diskleri her birimde gelip gitsin diye bu sürüm bunu
korur). R4b'ye dek bu yüzden bir sitenin programları, programları ya da PHP'si çalışan sitelerin klasör
adlarını (alan adlarını) çekirdeğin bağlama tablosundan (`/proc/self/mountinfo`) okuyabiliyordu; bir
birim başladıktan sonra açılan bir görünüm ya da giriş o birimin tablosunda görünüyordu. Artık bu üç
klasörün her biri kendi bağlama noktasıdır ve kendine ait bir eş grubunda paylaşımlıdır (§1a;
görünümlerin klasörü yalnız dosya erişimi olan sunucuda); her site birimi de üçünü tek listesinde gizler: bu,
başladığı anda her klasörün bağlamasının kendi kopyasını, o an altına bağlı olanla birlikte ayırır;
sonra yapılan bir bağlama yalnız o bağlamanın kopyalarına ulaşır, böylece birimde konacak yer bulamaz.
Bir sitenin programı, PHP'si ya da adımı tablosunda kendi klasörünü görür, başka bir sitenin
klasörünü görmez; o site kendisinden önce de başlamış olsa, sonra da. Bir görev de öyle, R4c5 yeniden
okumasında ölçülen tek bir istisnayla: açılışta görünümlerin klasörü (`/var/www/celikpanel/access`),
bir sitenin ilk programı ya da PHP hizmeti başlayana (yardımcının bağlama adımı), ajanın dosya erişimi
adımı çalışana ya da CelikPanel bir sitenin hesabıyla bir adım çalıştırana dek sıradan bir klasördür;
bunlardan herhangi biri onu kendi bağlama noktası yapar, bir görünüm birimi ise yalnız onun kilidi
altında bağlar. O ilkinden önce başlayan bir görev, kendisi başladıktan sonra bağlanan bir görünümün
bağlama noktasını (hesabını ve alan adını) tablosunda görebilir; o ilkinden sonra satır görevin
tablosundan gider (çekirdek 6.18'de ölçüldü). Görünümün kendisi görevin erişiminin dışında kalır
(klasör gizlidir); görünen, adıdır. Bir görev diğer sitelerin
klasörlerini listeleyemez, okuyamaz: gerçek barındırma ağacını korur (§9.2); orada sitelerin klasörü
`0711`'dir ve her sitenin klasörü grubuyla diğerlerine kapalıdır. Paylaşımlı biçimin gereği olarak açık
kalan: bir klasörü gizlemeyen birim, başladığı anda var olan bağlamaları **ve sonra yapılanları**
alpha.170'teki gibi görür: alpha.170'in yazdığı ve site görünümü adımının henüz bu biçime getirmediği
bir birim ya da dosyasını sahibin değiştirdiği bir birim, bir de veritabanı aracının örneği; onun
listesi kendisinindir, bu yüzden sitelerin bağlamalarını ve girişlerin hapislerini, başlangıcındakileri
de sonrakileri de gösterir. Çekirdeğin kendi bağlama noktasına izin vermediği ya da birinin altında
bağlamaların örtülü kaldığı yerde (§1a) Şu anki sorunlar bunu söyler ve o klasör için eski görünürlük
kalır. R4c2 deneyinde ve düzeltme turunda ölçüldü: birimin kendi yayılımını `private` yapmak (ilk
deneme) reddedildi, çünkü çalışan bir birim o zaman başladığı anda bağlı olan sahibin her diskini,
sahip onu ayırdıktan sonra da meşgul tutar; üç klasörü **özel** yapmak (R4c'nin ilk biçimi)
değiştirildi, çünkü bir sitenin bağlaması varken başlayan bir hizmet, site durduktan sonra o bağlamayı
ve siteleri tutan diski tuttu (B incelemesi); klasörler kendilerine ait gruplarda paylaşımlı ve
birimlerin yayılımı değişmeden, sahibin bir birim başlamadan önce ve sonra bağladığı diskler ayırınca
birimin tablosundan çıkar, bir sitenin bağlaması site durunca her hizmetten çıkar ve birimler
çalışırken aygıt boştur.

**Önceki bir sürümden güncellenen sunucuda.** Düğme yok. Ajan başlarken süzülmüş dosyalar onlara sahip
hesaplar için yazılır ve posta eşlemeleri kiplerini alır. Panel başladıktan yaklaşık üç dakika sonra
yan kapılar adımı, adres engeli adımının hemen ardından site görünümü adımını
(`cmd/agent/site_view_step.go`) çalıştırır: CelikPanel'in güncel kuşaktan, değiştirilmemiş kendi
birimlerinde (programlar, Python uygulamaları, hizmet uygulamaları, Node.js siteleri, sitenin kendi PHP
hizmeti) hesabın dosyalarını yazar, ardından bağlama satırını koyar ve tek gizli yollar satırını yerinde
değiştirir, birimi yeniden mühürler; tek bir `daemon-reload` yapar ve çalışan her böyle birimi bir kez
yeniden başlatır (`systemctl try-restart`; durmuş olan durmuş kalır). Yeniden başlatma, dosya
yazılmadan önce borç olarak kaydedilir (korumalı alan defterinin yanındaki `site-view-restarts.json`);
böylece yazma ile yeniden başlatma arasında duran bir ajan onu borçlu bırakır ve bir sonraki denetim onu
yeniden başlatır. Yeniden başlatılan bir birimin çalıştığı yalnız sonraki bir denetimde doğrulanır;
hâlâ başlamakta olan birime yeniden bakılır ve hiçbir yerde adlandırılmaz. Bir kayıt; birim dosyası
gidince ya da systemd onu tanımayınca, bir işlem onu yeniden yazınca (özeti farklıysa) ya da kapatınca
veya birim bu arada durdurulunca kayıttan çıkar. Açıklama, birim üzerindeki bir işlemle yeniden
yazılana kadar alan adını korur. Zamanlanmış görevleri aynı adımdaki uzlaştırma yeniden yazar (çizim
sürümü 4); çalışan bir görev görünümünü bir sonraki çalışmasına kadar korur. Bir görevin zamanlayıcısı
yalnız zamanı (`[Timer]` bölümü) değiştiyse yeniden başlatılır: yalnız yorumu ya da açıklaması değişen
zamanlayıcıyı systemd `daemon-reload` sırasında yeniden okur ve zamanı korunur; böylece bir `@reboot`
görevi ikinci kez çalışmaz. Görevleri yeniden yazılamayan bir site önceki birimlerini korur, aynı
satırlarla (`celikcron-<site>-*`) adlandırılır, her saatlik denetimde yeniden denenir ve görevler
sayfası geçerli olanlar yerine görevlerin henüz yeniden yapılmadığını söyler. Sahibin değiştirdiği bir
birim, CelikPanel başlığı olmayan bir birim ve önceki kuşaktan bir birim olduğu gibi bırakılır ve Şu
anki sorunlar'da (`site_view`) adlandırılır; yeniden başlatılıp sonraki bir denetimde çalışmayan bir
birim, çalışana kadar her denetimde kritik (`start_failed`) olarak adlandırılır. Panelin saatlik
denetimi, adımın cevabı bir şey adlandırdığı ya da bir birim sonraki bir denetimi beklediği sürece
adımı yeniden çalıştırır. Sitenin kendi
PHP hizmetinin durum okuması, bağlamayı taşımayan bir dosyayı o satır olmadan kanıtlar
(`Caps.UnitWithoutAccountView`, adres engelinde olduğu gibi); bir programın durum kanıtı ise eksik
bağlamayı olduğu gibi bildirir.

**Liste büyüdüğünde (H1, 19 Aralık 2026).** Adım bir birimin gizli yollar satırını yalnız bu sürümün
satırı ya da yayımlanmış bir sürümün yazdığı bir satır olarak tanır; bunlar bugünkü listelerden
hesaplanmaz, sabit metin olarak tutulur (`sitesandbox.publishedHiddenLines`: alpha.170'in iki satırı ve
beta.1 ile beta.2'nin her tür için yazdığı tek satır). Böylece beta.1 ya da beta.2'den güncellenen bir
sunucuda aynı adım, hiçbir düğme olmadan, CelikPanel'in kendi değişmemiş birimlerine Apache'nin ve
Exim'in klasörlerini de gizleyen satırı yerinde ve yeniden mühürlenmiş olarak verir ve çalışan her
birimi bir kez yeniden başlatır; bu yeniden başlatmaya kadar çalışan bir birim başladığı görünümü korur,
yeniden başlatılıp yeniden çalışmayan bir birim, yukarıdaki gibi, çalışana kadar kritik
(`start_failed`) olarak adlandırılır. Zamanlanmış görevler ilk başlangıçta bir kez yeniden yazılır
(çizim sürümü 6); çalışan bir görev sonraki çalışmasına kadar görünümünü korur. Satırını sahibin
değiştirdiği bir birim önceki gibi bırakılır ve adlandırılır. Listesi değişmiş olarak yayımlanan bir
sürümün satırı, o sürümün yayın kaydıyla oraya sabitlenir (OPERATIONS.tr.md §3); sabitlenene kadar bir
test başarısız olur.

Daha yeni bir sürümün satırı (bu sürümün satırı ve ardından gelen başka `-/mutlak/yol` sözcükleri,
CelikPanel'in geçerli mührü altında) olduğu gibi bırakılır: yazılmaz, yeniden başlatılmaz, adlandırılmaz,
görünümde zaten sayılır. Böylece listesi yeniden büyümüş sonraki bir sürümden bu sürüme döndürülen bir
sunucu hiçbir şey göstermez. Bunun dışındaki her şey (bir sözcüğün çıkarılması, yerinin değişmesi ya da
tiresinin düşmesi, ikinci bir satır) önceki gibi reddedilir; sahibin elle değiştirdiği bir satır önce mühürde
takılır.

Adım çalıştıktan sonra beta.2'ye (ya da beta.1'e) dönüş: birimler bu sürümün daha geniş satırını korur ve
bir işlem onları yeniden yazana kadar korunmaya devam eder. beta.2'nin kendi adımı yalnız kendi satırını
tanır; bu yüzden her panel başlangıcında ve her saat her site birimini "unexpected_form" olarak, yöneticiye
tek bir uyarıda adlandırır ve programın sayfasından yeniden yazılmasını önerir; bunu yapmak o birimi
beta.2'nin daha dar satırına geri götürür. Hiçbir şey yapmak gerekmez; yeniden güncellemek uyarıyı
kaldırır. beta.2 zamanlanmış görevleri kendi satırıyla yeniden yazar. Böyle bir dönüş her zaman sahibin
başlattığı bir dönüştür: güncelleme yeni ajanı ve paneli başlatmadan önce tamamlanmayı işaretler, yeni
panelin açılış denetimi ondan önce çalışır ve bu adıma hiç ulaşmaz, bu adım da bir panelin olağan
başlangıcından yaklaşık üç dakika sonra çalışır; tamamlanmadan sonra güncelleme ileri tamamlanır, kendi
kendine geri alınmaz (RESILIENCE-CONTRACT, sahibin başlattığı güncelleme hücreleri).

**CelikPanel'in bir sitenin hesabıyla çalıştırdıkları (R4c3, 17 Aralık 2026).** Bir sitenin
veritabanına yüklenen veritabanı dosyası (içe aktarma, geri yükleme, taşıma), bir uygulamanın kurulum
adımları, bir uygulama klasörünün mkdir, rm ve mv işlemleri, bir hizmet uygulamasının kabuk adımları ve
önceki PHP biçimindeki bir sitenin WordPress aracı, ajanın kendisi tarafından sitenin hesabıyla, hiçbir
birimin dışında başlatılır. Böyle her süreç artık kendine ait bir bağlama ad alanında çalışır: ajan kendi
programını korumalı alan yardımcısının `run-as-site` adımı olarak başlatır
(`internal/sandboxbind/runassite.go`); adım üç klasörden var olan her birini, yardımcının bir
bağlamadan önce yaptığı gibi, sunucunun ad alanında kendi bağlama noktası yapar ve kendine ait bir eş
grubunda paylaşımlı kılar (§1a; görünümlerin klasörünü yalnız bir görünüm ya da bir hesabın klasörü
varsa, yoksa o sıradan bir klasör kalır), yeni ad alanında üçünü de ayırır, o tabloyu yeniden okur ve
altlarında ya da üzerlerinde bir şey kalmışsa hiçbir şey çalıştırmaz; sonra sitenin hesabına geçer
(uid'si ve birincil grubu, ek grup yok, yetenek yok) ve komutun kendisi olur. O sürecin
`/proc/<pid>/mountinfo` dosyasını okuyan bir sitenin PHP'si ya da görevi orada başka bir sitenin
klasörünü, bir dosya erişimi görünümünü ya da bir girişin hapsini bulmaz; komut başlamadan önce
bağlanmış olanı da, komut çalışırken bağlananı da; yalnız komut çalışırken kendi bağlama noktası olan
bir klasör (ilk görünüm gelince görünümlerin klasörü, o sırada yapılan bir klasör) orada yalnız o boş
bağlama olarak görünür. Bir klasör kendi bağlama noktası yapılamazsa ya da birinin altında bağlamalar
örtülü kalırsa (§1a) hiçbir şey çalıştırılmaz ve tek bir satır nedenini ve kimin işlem yapacağını
söyler. Bağlamaları sunucununkilerin kölesidir; böylece sahibin sonraki bağlamaları ona ulaşır ve sahibin ayırdığı
disk komut hâlâ çalışırken boştur (bir döngü diskiyle ölçüldü). Girdi, çıktı, çıkış durumu, çalışma
klasörü, ortam, umask, süreç grubu ve iptalde ya da süre sınırında öldürülmesi eskisi gibi kalır; ölen bir
ajan komutu da beraberinde götürür. Çekirdeğin bağlama ad alanına izin vermediği yerde (bu hakkı olmayan
bir kapsayıcı) hiçbir şey çalıştırılmaz ve tek bir satır nedenini ve kimin işlem yapacağını söyler.
CelikPanel'in başlatmadığı aynı hesabın bir süreci, bir SSH ya da SFTP oturumu, kökü olarak kendi
hapsini (chroot) kullanır ve tablosu yalnız onun altındakileri adlandırır.

**Bir adımın görünümü bir görevinkinden asla geniş değildir (R4c6, 17 Aralık 2026).** Bir sitenin
kendi PHP'si ya da görevi böyle bir adımla aynı hesapla çalışır ve çekirdek bir sürecin, kendi hesabının
başka bir sürecinin dosyalarını `/proc/<pid>/root` ve `/proc/<pid>/cwd` üzerinden okumasına izin verir.
R4c3'e dek bu, bir adım çalışırken sitenin korumalı alanından dışarı açılan bir kapıydı: adımın kökü
sunucunun bütün ağacıydı; bu yüzden bir sitenin PHP'si sunucunun `/proc/1/mountinfo` dosyasını, bütün
`/etc/passwd` dosyasını, kendi biriminin gizlediklerini okuyabiliyor ve sunucunun `/var/tmp` klasörüne
yazabiliyordu (R4c5 yeniden okumasının N1 ve N2 bulguları; N2 alpha.170'te de vardı). Artık adım,
kendi ad alanında ve hesaba geçmeden önce, aynı sitenin zamanlanmış bir görevinin görünümünü kurar
(`sitesandbox.TaskStepView`, tek kaynak olan `TaskDirectives`'ten okunur): tek gizli yollar listesinin
var olan her yolu, 0 kipli boş bir düğümle salt okunur örtülür (altında ya da üzerinde bağlı olan önce
ayrılır; systemd'nin `InaccessiblePaths=` için yaptığı gibi), hesabın kendi `/etc/passwd` ve
`/etc/group` kopyası salt okunur bağlanır (ajan onları adımdan önce yazar; eksik ya da yanlış bir kopya
bir rettir, asla sunucunun dosyası değil), `/tmp` ve `/var/tmp` kendisinin ve boştur, `/proc` da
`hidepid=invisible` ile kendisinindir (yalnız hesabın kendi süreçleri; çekirdek 5.8 ve sonrasının bağlama
başına seçeneği: Debian 12 ve 13 ile Ubuntu 22.04 ve 24.04'te vardır, daha eski bir çekirdek rettir).
Hepsini hesaba geçmeden önce kendi tablosundan yeniden okur ve bir parçası eksikse hiçbir şey
çalıştırmaz. Bir sitenin PHP'si ya da görevi adımın süreçleri üzerinden, sitenin zamanlanmış bir
görevinin gördüğünü görür, fazlasını görmez: `/proc/1/mountinfo` yoktur, `/etc/passwd` hesabın kopyasıdır, her
gizli yol kapalıdır, yalnız hesabın süreçleri görünür ve adımın `/tmp` ya da `/var/tmp` klasörüne
yazdığı dosya adımla birlikte gider (konukta göreve ve PHP'ye benzeyen birimlerle ölçüldü: R4c6 devir
notu). Komut başlamadan önce adım birimin `/proc` klasöründe hiç görünmez: hesaba geçene dek root'undur,
hesaba geçtikten sonra komut onun yerini alana dek çekirdek onu dökülemez (not dumpable) sayar; bu onu
`hidepid=invisible`'dan gizler ve `/proc/<pid>/root` yolunu kapatır (her aşamada, adım orada
durdurularak ölçüldü). `SocketBindDeny=` görünümün parçası değildir; R4c8'den beri adım onu ve sitenin
sınırlarını başka bir yoldan tutar (sonraki paragraf).

**Bir adım sınırda ve ağda da bir görevden fazlası değildir (R4c8, 17 Aralık 2026).** R4c7 yeniden
okuması, bir adımın çalıştırdığının yalnız CelikPanel'in kendi komutu olmadığını gösterdi. MariaDB'nin
`--sandbox` kipi `\!`, `system`, `source`, `tee` ve `pager <program>` komutlarını reddeder ama `edit`
(`\e`) komutunu reddetmez: o, ifadeyi geçici bir dosyaya yazar ve `$EDITOR`, `$VISUAL` ya da `vi`
başlatır; vi yüklenen dosyanın geri kalanını tuş vuruşu olarak okuyordu, bu yüzden müşteri dosyasındaki
bir `:!<komut>` satırı o komutu sitenin hesabıyla, sitenin sınırları dışında, ağla ve her portla
çalıştırıyordu. Artık:

- Veritabanı istemcisinin ortamında o geçici dosya için klasör ve düzenleyici yoktur:
  `TMPDIR=/nonexistent`, `EDITOR=/bin/false` ve `VISUAL=/bin/false`, her zaman, çağıranın ne verdiğinden
  bağımsız (`databaseClientEnv`). `\e` bir hatayla biter ve hiçbir şey başlatmaz. Debian 13 istemcisiyle
  (11.8) her istemci komutu, uzun ve ters eğik çizgili biçimiyle, satır başında ve satır ortasında
  ölçüldü: başka hiçbir komut program başlatmaz ya da dosya yazmaz, istemci toplu kipte sayfalayıcı
  başlatmaz, seçenek dosyası okumaz ve geçmiş yazmaz. Dışarıya uzanan tek komut `connect <db> <host>`
  kalır: adı verilen makinenin 3306 portuna bağlanır ve orada veritabanının kullanıcısıyla oturum açar
  (sınırların tutulduğu yerde sonraki madde bunu kapatır).
- Bir sitenin sınırlarını tutabilen sunucuda (görevlerin ve sitenin kendi PHP hizmetinin kullandığı aynı
  sınama: memory, pids ve cpu denetleyicileriyle cgroup v2, sistemin systemd'si) her adım kendine ait
  geçici bir kapsamda çalışır: `celikstep-<16 onaltılık rakam>.scope`. Adım onu, görünümünü kurmadan
  önce, systemd'nin özel soketi üzerinden ve kendi süreç numarasıyla kendisi ister: hesabın birimleri
  sitenin `celiksite_<id>.slice` diliminde çalışıyorsa o dilimde (sitenin bellek, işlemci ve süreç
  sınırları adım için de bir görevdeki gibi geçerli olur), `IPAddressDeny=any` ile (127.0.0.1 dahil
  hiçbir IP bağlantısı yok; veritabanı istemcisi soketi kullanır) ve systemd'nin uyguladığı yerde
  (`Caps.SocketBindEnforced`, bir görevdeki gibi) `SocketBindDeny=any` ile. systemd bunları süreci
  kapsama taşımadan önce ayarlar. Adım istemeden önce sitenin dilim dosyasının yerinde olduğunu denetler
  (bir görevin kanıtı: o dosyadaki `ConditionPathExists=`; sahibin kendi ek dosyasıyla kaldırdığı bir
  sınır bir görev için de kalkmıştır, bu yüzden ret nedeni değildir); sonra `/proc/self/cgroup`
  satırını yeniden okur, sabit kapsamda kendi sınırlarını da. Bunlardan biri tutmazsa hiçbir şey
  çalıştırmaz (çıkış durumu 125, tek satır, `SITE_STEP_REFUSED`). Hesaba geçmeden önce NoNewPrivileges'ı
  ayarlar ve yeniden okur. R4c10'dan beri, her sunucuda, kapsamla ya da kapsamsız, ardından komuta bir
  zamanlanmış görevin adres ailesi kuralını bir sistem çağrısı süzgeci olarak verir; liste, görevin
  biriminin yazıldığı tek listedir (`sitesandbox.TaskAddressFamilies`), ve `Seccomp: 2` satırını yeniden
  okur: `AF_UNIX`, `AF_INET`, `AF_INET6` ve `AF_NETLINK` dışındaki her aile için bir `socket()` çağrısı
  (`AF_ALG` ve `AF_VSOCK` dahil) bir görevde olduğu gibi "Address family not supported" ile başarısız
  olur (0'dan 46'ya her aile ölçüldü). Bir io_uring soket isteği (`IORING_OP_SOCKET`, 5.19 ve sonraki
  çekirdekler) `socket()` çağrısı değildir ve bu kural onu görmez; R5a'dan beri io_uring, bir sitenin
  kodunu çalıştıran her birimde ve adımda kapalıdır: aynı süzgeç `io_uring_setup`, `io_uring_enter` ve `io_uring_register` çağrılarını,
  bir sitenin kodunu çalıştıran her birimin yaptığı gibi (`sitesandbox.NoIOURingCalls`), "Operation not
  permitted" ile yanıtlar; böylece bu dolambaçlı yol da kapanır (ölçüldü: listenin dışındaki hiçbir aile
  io_uring üzerinden açılmaz, 0'dan 46'ya aileler). R4c12'den beri aynı süzgeç, sunucunun kendi çağrı biçiminden başka bir biçimde yapılan
  her çağrıyı, bir görevin `SystemCallArchitectures=native` satırının
  (`sitesandbox.TaskSystemCallArchitectures`) yaptığı gibi "Bad system call" (SIGSYS) ile sonlandırır:
  amd64'te 32 bitlik bir x86 çağrısı (`int $0x80`; 64 bitlik bir süreç bu ailelerin soketlerini önceden
  bunun üzerinden bir görevde de adımda da açabiliyordu) ve bir x32 çağrısı; adım, ölçülen her aile ve her
  çağrı biçimi için böyle bir birimle aynı yanıtı verir.
- Geride hiçbir şey kalmaz. Komut bittiğinde (başarı, hata, iptal ya da süre sınırı) ajan adımın
  kapsamında kalan her şeyi, kendi oturumunda bırakılan bir program dahil, öldürür ve systemd boş
  kapsamı kaldırır; başlarken ajan, önceki bir ajanın çalıştırdığı adımların kapsamlarında kalanı
  öldürür. Bir adımın kendi `/tmp` ve `/var/tmp` klasörleri en çok 64 MiB tutar (R4c8'den önce:
  belleğin dörtte biri).

Katılacak bir site dilimi olmadığında sıradan bir işlem bu yüzden asla reddedilmez. Hiçbir birimi bir
site diliminde çalışmayan bir hesap (barındırması olmayan bir alan adı için `nobody`; yeni bir PHP
sitesinin oturum klasörü ve yapılandırma denetimi, sitenin ilk birimi yazılmadan önce çalışırlar; hiç
program çalıştırmamış bir site) `system.slice` içindeki sabit kapsamda, aynı ağ kurallarıyla ve kendi
sınırlarıyla çalışır: takas olmadan 2304 MiB bellek (istemcinin en büyük ifadesi, 1 GiB'lik
`--max-allowed-packet`, okunup gönderilirken, payıyla) ve 32 süreç. Programları kendi diliminde çalışan
ama dilim dosyası eksik olan bir site (systemd sınırsız boş bir dilim yapardı) ve birimleri iki sitenin
diliminde çalışan bir hesap, kimin ne yapacağını söyleyen tek satırla reddedilir. Bir sitenin
sınırlarını tutamayan sunucuda (cgroup v1, o denetleyicileri olmayan bir kapsayıcı, systemd'nin
kullanıcı kipindeki bir ajan) adım R4c8'den önceki gibi kapsamsız çalışır: orada kendi sınırı yoktur,
ağı kullanabilir (`connect` başka bir makinenin 3306 portuna veritabanının kullanıcısıyla ulaşabilir)
ve port bağlayabilir; çalışır bıraktığı bir program ajanın birimi durana dek çalışır.

**Sitenin bellek sınırının durdurduğu veritabanı yüklemesi (17 Aralık 2026).** Bir veritabanı
yüklemesinin böyle bir adımda çalışan tek parçası MariaDB istemcisidir: sitenin hesabıyla, hesabın
birimleri sitenin diliminde çalışıyorsa o dilimde (sitenin bellek sınırı istemciyi sitenin kendi
programlarıyla birlikte sınırlar), değilse sabit kapsamda. MariaDB sunucusu kendi hizmetinde çalışır;
PostgreSQL dosyasını ajan kendi sürecinden, hiçbir sitenin dilimine girmeden gönderir: sitenin bellek
sınırı bir PostgreSQL içe aktarmasını ya da geri yüklemesini hiç sınırlamaz. İstemci bir seferde bir
ifade tutar (en çok 1 GiB); çok büyük bir ifade sitenin sınırına ulaşabilir ve çekirdek istemciyi
öldürür. Ajan, istemci çalışmadan önce ve sonra dilimin sayaçlarını okur (sitenin araç adımının
kullandığı okuyucu; `memory.events.local` dosyasını da okur). İstemci SIGKILL ile bittiyse ve dilimin
hem hiyerarşik `oom_kill` sayacı hem kendi `memory.events.local` `oom` sayacı arttıysa (§8: sunucu
genelindeki bellek darlığı yalnız ilkini artırır), yanıt bir içe aktarmanın `load_failed` ya da bir
geri yüklemenin `load_reverted` kodunun yanında `site_memory_limit` nedenini taşır; panel
`DB_IMPORT_SITE_MEMORY` ya da `BACKUP_RESTORE_SITE_MEMORY` ile tek cümle söyler: yükleme sitenin bellek
sınırında durduruldu; veritabanı hemen önce alınan güvenlik kopyasından geri getirildi; müşteri ya da
bayi sağlayıcısına sorar, yönetici bellek sınırını sitenin sayfasında ya da paketinde yükseltir (içe
aktarmada: ya da dosyayı daha küçük ifadelere böler); sonra içe aktarma ya da geri yükleme baştan
yeniden başlatılır. Sabit kapsamdaki bir öldürme, sunucu genelindeki darlık, okunamayan sayaçlar ve geri
getirmenin de bitmediği durum eski yanıtı korur (istemcinin satırı ya da saklanan güvenlik kopyasını
adlandıran cümle). Neden eklemeli bir alandır: eski bir ajan onu hiç göndermez, eski bir panel onu
okumaz ve eski sözleri gösterir.

**Sunucunun adımı reddettiği yerde.** Sunucu adıma bu görünümü ya da kendi bağlama tablosunu
veremediğinde (kendi bağlama noktası yapılamayan bir klasör, birinin altında örtülü bağlamalar, üç
klasörden birinde değiştirilmesi gereken ve olduğu gibi bırakılan sahibin kendi bağlaması (§1a), bağlama
ad alanı hakkı olmayan bir kapsayıcı, 5.8'den eski bir çekirdek, hesap dosyalarının eksik kopyası;
R4c8'den beri ayrıca systemd'nin reddettiği ya da kanıtlanamayan bir adım kapsamı, dosyası eksik bir
site dilimi ve ayarlanamayan NoNewPrivileges; R4c10'dan beri ayrıca ayarlanamayan ya da yeniden
okunamayan bir adres ailesi kuralı) adım hiçbir şey çalıştırmaz. O sunucuda şunlar, sunucunun satırı bütünüyle, yöneticinin önkoşulu olarak,
İngilizce ve Türkçe söylenerek durur: bir sitenin veritabanına içe aktarma, geri yükleme ve taşıma;
uygulama kurma ve kaldırma (her site için çalışma ortamı ve hizmet uygulamaları, PHP'si önceki biçimde
olan bir site için kataloğunkiler); PHP'si kendine ait bir hizmette çalışan yeni siteler; bir sitenin
PHP ayarları ve PHP sürümü değişimi; önceki PHP biçimindeki bir sitenin WordPress aracı. Çalışan siteler
çalışmayı sürdürür ve hiçbir şey değişmez; satırın nedeni düzeltildiğinde işlem panelden yeniden
başlatılır. Kendi bağlama noktası yapılamayan bir klasörü Şu anki sorunlar adlandırır.

**Geri dönüş (D-025).** Önceki bir sürüm bu sürümün bıraktıklarıyla başlar: `/etc/celikpanel-passwd`
klasörünü hiç okumaz (dosyalar kalır; kendi çizimi bir birimi yeniden yazınca kullanılmaz olur), kendi
adres engeli adımı yalnız kendi satırını değiştirir ve bu biçimdeki birimi çalışır tutar, görev
uzlaştırması çizim sürümü 4 kaydını değişmiş bir crontab olarak okur ve kendi görev birimlerini yazar.
alpha.170'in uzlaştırması dosyasını yeniden yazdığı her çalışan zamanlayıcıyı yeniden başlatır; bu
yüzden bir sunucu ona geri döndüğünde bir `@reboot` görevi bir kez daha çalışır; o sürüm
düzeltilemez. Posta eşlemeleri, o sürümün bir eşlemeyi bir sonraki yazışına kadar `0640` kalır; sonrasında onun
postmap adımı onları yeniden `0644` yapar; Postfix ikisini de okur.

**Gerçek sistemlerde ölçülecekler.** Bir PHP sitesi, bir Node.js programı, bir zamanlanmış görev,
posta teslimi ve yönlendirme ile sertifika yenileme, her biri güncellemeden önce ve sonra; her türün
biriminin içinden: `getent passwd` başka bir sitenin hesabını göstermez, `/etc/postfix/vmailbox`
okunamaz, bir görevdeki `ps ax` yalnız kendi süreçlerini gösterir, görev bir portu dinleyemez
(uygulanan yerde). Düzeltme turu ekler: `@reboot` görevi güncellemede ikinci kez çalışmaz; bir PHP
sitesinin, bir programın ve bir görevin bağlama tablosu (`/proc/self/mountinfo`)
`/var/www/celikpanel/access` ve `/run/celikpanel-ftp` altında satır göstermez ve (R4c)
`/run/celikpanel-sandbox` altında satır ve başka bir sitenin klasörünü göstermez; o site kendisinden önce
de başlamış olsa sonra da, alpha.170'den yeniden başlatmadan güncellemeden sonra da, yeniden başlatmadan
sonra da; siteler çalışırken bağlanıp ayrılan bir sahip diski serbest kalır; bir site çalışırken
başlayan bir hizmet (örneğin yeniden başlatılan posta sunucusu) site durduktan sonra o sitenin hiçbir
satırını tutmaz ve siteleri tutan disk o zaman ayrılabilir; alpha.170 biriminin, ajanın ilk geçişinden
sonra ve yeniden başlatılmadan önceki tablosu; bir görevin `/tmp`
klasörü kendisinindir ve çalışmadan sonra kalmaz; 257'den eski systemd'de (Debian 12: 252, Ubuntu
22.04: 249, Ubuntu 24.04: 255) tek bir komut, altında bağlama olan bir klasörün gizlenmesini gösterir,
örneğin
`systemd-run --wait --pipe -p InaccessiblePaths=-/var/www/celikpanel/access cat /proc/self/mountinfo`
(o klasörün altında satır yok). R4c6 ekler: 1. siteye yavaş bir veritabanı içe aktarması, bir PHP
sürümü değişimi ve bir uygulama kurulumu sürerken 1. sitenin PHP'si ve bir görevi
`/proc/*/root/proc/1/mountinfo` (yok) ve `/proc/*/root/etc/passwd` (hesabın kopyası) okur ve
`/proc/*/root/var/tmp/x` yazar (sunucuda yok); kataloğun her uygulaması hâlâ kurulur; içe aktarma,
geri yükleme ve taşıma Debian'da ve Ubuntu'da hâlâ çalışır. R4c8 ekler, Debian'da ve Ubuntu'da: 1.
siteye bir içe aktarma sürerken `systemd-cgls` adımın `celikstep-` kapsamını `celiksite_1.slice`
altında gösterir, aktarmadan sonra ondan hiçbir şey göstermez; küçük bellek sınırlı bir siteye 1 GiB'e
yakın bir ifadeyle içe aktarma (sitenin sınırı artık yükleme için de geçerlidir: önceden çalıştığı
yerde durur mu, iletisi açık mı); barındırması olmayan bir alan adı ve yeni bir PHP sitesi (sabit
kapsam); kataloğun her uygulaması ve önceki PHP biçiminin bir WordPress aracı IP ağı olmadan hâlâ çalışır
(veritabanı makinesi olarak `127.0.0.1` yazan bir `wp-config.php` çalışmaz); Ubuntu 22.04'te (systemd
249, `SocketBindDeny=` olan ilk sürüm) bir adım port bağlayamaz.

### 2.4 Yeniden adlandırmadan sonra hesap dosyaları (R7, 17 Aralık 2026)

**Açık olan.** Tek bir dosyanın bağlaması, dosyanın klasöründeki adının üzerinde durur. Hesapları
değiştiren araçlar (`useradd`, `userdel`, `usermod`, `groupadd`, `groupdel`, `gpasswd`, `chsh`, `chfn`,
sistem hesabı ekleyen bir paket ve CelikPanel'in bir sitenin hesabını açması ve silmesi) yeni bir
`/etc/passwd` ve `/etc/group` dosyasını geçici bir adla yazıp eskisinin üzerine yeniden adlandırır.
Çekirdek bunun üzerine eski addaki bağlamayı her bağlama ad alanından kaldırır; o andan sitenin bir
sonraki başlangıcına kadar çalışan bir programı, PHP hizmeti, görevi ya da adımı sunucunun gerçek
dosyasını okuyordu: öteki her müşterinin hesap adını ve klasörünü (Ubuntu 26.04'te beta.1 ile ve
Debian 13'te ölçüldü: her türün biriminde `useradd` öncesinde her dosyada bir bağlama, sonrasında hiç).
`useradd`, tek gizli yollar listesinin kendi boş düğümüyle örttüğü `/etc/subuid` ve `/etc/subgid`
dosyalarını da aynı biçimde değiştirir: ondan sonra okunabiliyorlardı ve aralığı olan her hesabı,
sitelerinkiler dahil, listeliyorlardı. Yedekleri `/etc/passwd-`, `/etc/group-`, `/etc/subuid-` ve
`/etc/subgid-` yerinde yazılır ve örtülerini korudu (ölçüldü).

**Artık geçerli olan.** Ajan dosyaları çalışan her birimin içine geri koyar
(`cmd/agent/site_account_view_repair.go`, `internal/sandboxbind/accountview_repair_linux.go`):

- **Nasıl.** Hesabın görünüm dosyasını açar (root'un, ne grubun ne başkalarının yazabildiği, bir bağ
  üzerinden asla açılmayan, `/etc/celikpanel-passwd` altındaki sıradan bir dosya), o bağlamanın
  salt-okur bir kopyasını yapar (set-id yok, aygıt yok, içinden program çalışmaz; özeldir, kopyanın
  kendisi sunucunun hiçbir eş grubuna katılmaz ve sonradan üzerine bağlanan hiçbir şey sunucuya ulaşmaz), kendine ait bir
  iş parçacığında birimin kendi bağlama ad alanına girer (iş parçacığı sonra biter ve başka hiçbir işe
  hizmet etmez), oradaki `/etc/passwd`'nin bağ değil sıradan bir dosya olduğunu denetler ve bağlamayı
  onun üzerine taşır. Sunucunun kendi bağlama ad alanına asla girmez: hiçbir şey taşınmadan önce ve
  giren iş parçacığında bir kez daha, tuttuğu ad alanı (aygıt ve düğüm) ajanınkiyle ve PID 1'inkiyle
  karşılaştırılır; ikisinden biriyse ya da bu anlaşılamıyorsa onarım reddedilir (17 Aralık 2026
  düzeltmesi: bir birimin root yardımcıları sunucunun ad alanında çalışır, bkz. "Hangileri"; orada bir
  onarım bir sitenin kopyasını sunucunun kendi `/etc/passwd` ve `/etc/group` dosyalarının üzerine
  bağlardı). Bu tek başına yetmez: bir bağlama, hangi ad alanında bağlanırsa bağlansın, üzerine
  bağlandığı bağlamanın her eşine bağlama yayılımıyla kopyalanır ve systemd'nin bir birim için yeni
  yaptığı ad alanı (`unshare(CLONE_NEWNS)`) systemd onları köle yapana dek sunucunun bağlamalarını eş
  olarak tutar (ikinci düzeltme turunun düzeltmesi, 17 Aralık 2026: o anda yapılan bir onarım yayılımla
  sunucunun kendi dosyalarını örttü; vekil ortamda ölçüldü). Bu yüzden iş parçacığı girmeden önce
  sunucunun kendi iki tablosunun (`/proc/1/mountinfo` ve ajanınki) her eş grubunu okur: `shared:N` ve bir
  sunucu bağlamasının aldığı gruplar, `master:N` ve `propagate_from:N`; girdikten sonra çekirdeğe her
  hedefin orada hangi bağlamanın üzerinde durduğunu sorar (`statx`'in bağlama kimliği), o bağlamayı
  girilen ad alanının kendi tablosunda bulur ve o bağlama bu gruplardan birindeyse ya da bunlardan biri
  okunamıyor ya da bulunamıyorsa, hiçbir şey taşınmadan bütün onarımı reddeder. Bir birimin bağlamaları
  systemd'nin bıraktığı haliyle sunucununkilerin köleleridir (`master:N`): sunucudan alır, geri hiçbir şey
  göndermez; bu yüzden onarım birimin kendi grubuna düşer (ölçüldü: birimin `/etc`'si `shared:652
  master:615`, onarılan dosya `shared:653`, sunucunun tablosu değişmedi). Bir bağlama sonradan var olan
  bir eş grubuna asla katılmaz, bu yüzden yanıt taşımadan önce eskimez. Yalnız artık root olarak
  çalışmayan bir sürece girilir: systemd birimin `User=` hesabına ancak ad alanını kurup köle yaptıktan
  sonra geçer ve görünümü taşıyan her tür sitenin hesabıyla çalışır; uid, ad alanı tutulduktan sonra
  tutulan `/proc` klasörü üzerinden okunur. Sonra birimin tablosunu geri okur (`/proc/<pid>/mountinfo`): dosyanın üzerindeki
  en üst bağlama salt-okurdur ve görünüm dosyasının kendisidir (aynı aygıt ve düğüm); değilse onarım
  başarısız sayılır. Birimin kendi listesindeki gizli tek bir dosyanın (`/etc/subuid`, `/etc/subgid`,
  `/etc/cron.allow`, `/etc/at.allow`, ...) örtüsü gittiyse aynı yolla systemd'nin kendi boş düğümünü
  (`/run/systemd/inaccessible/reg`, kip 0) alır. Bağlamalarını hâlâ tutan bir birime dokunulmaz: hiçbir
  şey üst üste yığılmaz. Her onarım en son yazılan görünüm dosyasını bağlar ve her geçiş önce
  görünümleri yeniden yazar; böylece bir paketin eklediği sistem hesabı sitenin kopyasında hemen
  görünür (R4b'ye kadar çalışan bir birime ancak bir sonraki başlangıcında ulaşıyordu).
- **Hangileri.** Adı `celik*` olan ve systemd'nin çalışan birim için bildirdiği kendi ayarları
  (`systemctl show`, `BindReadOnlyPaths` ve `InaccessiblePaths`) `/etc/passwd` ya da `/etc/group`
  üzerine bir hesap görünümü bağlayan her çalışan birim: programlar, Python uygulamaları, hizmet
  uygulamaları, Node.js siteleri, bir sitenin kendi PHP hizmeti, araç, kurulum ve derleme adımları ve
  zamanlanmış görevler. Bir birimin her süreci birimin ad alanında değildir: birim başlarken ya da
  dururken `ExecStartPre=+`, `ExecStartPost=+` ve `ExecStopPost=+` yardımcıları birimin denetim grubu
  içinde, sunucunun kendi ad alanında root olarak çalışır; systemd'nin birime ait kendi süreci de birimin
  ad alanını kurup birimin hesabına geçene dek oradadır. Bu yüzden süreç ad alanına ve hesabına göre
  seçilir: birimin denetim grubundan, bağlama ad alanı sunucununki olmayan ve artık root olarak
  çalışmayan biri (ana süreç böyleyse o, değilse grubun böyle ilk süreci; en
  çok 64'üne bakılır). Her türün ana süreci sitenin hesabıyla çalışır (`User=` ya da `systemd-run
  --uid`; PHP hizmetinin ana süreci de), asla root olarak değil. İçinde böyle bir süreç çalışmayan birim
  başlamakta ya da durmaktadır: olduğu gibi bırakılır, hiçbir şey borçlanmaz, geçişin günlük satırında bir
  kez adlandırılır ve bir sonraki geçiş yeniden bakar (hâlâ başlayan bir birim ad alanı kurulurken
  görünüm dosyasını zaten kendisi bağlar). Geçiş bakarken her adayı biten bir birim durmuştur: bitmiş
  sayılır, hiçbir yerde adlandırılmaz ve bir sonraki başlangıcı görünümü bağlar. Sunucunun ad alanı dışındaki süreçler birimin tek ad alanını
  paylaşır, bu yüzden tek onarım hepsine yeter. Bir de CelikPanel'in sitenin hesabıyla çalıştırdığı
  adımlar (§2.3): ajanın kendine ait, sunucununki olmayan bir ad alanında zaten bir sitenin hesabıyla
  çalışan kendi çocukları adımın görünümünü alır (hesabın iki dosyası ve gizli tek dosyalar). Sitenin
  hesabı, uid'in adlarından görünüm klasörü olanıdır (ek FTP ve SFTP girişleri sitenin uid'ini paylaşır;
  hesabı anlaşılamayan bir adım günlükte adlandırılır). Bir adım asla yalnız süreç numarasıyla onarılmaz:
  her geçiş adımları baştan listeler (hiçbiri bir geçişten ötekine hatırlanmaz), adımın üst sürecini ve
  başlangıç zamanını alır ve onarımdan hemen önce tutulan süreçte ikisini ve sunucunun ad alanı dışında
  olduğunu yeniden kanıtlar.
- **Ne zaman.** (a) Ajanın dosyaları değiştiren kendi komutlarından hemen sonra, işlem yanıt vermeden
  önce: bir sitenin hesabının açılması ya da silinmesi ve ajanın çalıştırdığı her hesap aracı ya da paket
  kurma, kaldırma veya yükseltme. (b) `/etc` üzerindeki izleme (klasörün kendisinde inotify: bir ad
  yapıldı, içeri taşındı ya da kaldırıldı) `passwd`, `group` ya da oradaki gizli tek dosyalardan birinin
  herhangi biri tarafından (sahip, bir paket, bir betik) değiştirildiğini gördüğünde: hemen bir geçiş;
  bir geçiş sürerken gelen olaylar tek bir geçiş daha olarak bekler, böylece art arda yeniden
  adlandırmalar bir ya da iki geçiş yapar, asla olay başına bir geçiş yapmaz. Geçiş yalnız izlemenin
  görmediği `/etc/celikpanel-passwd` altına yazar, bu yüzden kendini asla uyandırmaz. (c) Ajanın
  başlangıcında, site görünümü adımının başında (§2.3) ve on dakikada bir; kaybolmuş bir izleme ya da
  ajan dururken olmuş bir yeniden adlandırma için yedek olarak. Durum okumasından ya da bir sayfanın
  yoklamasından asla (D-024). Bir geçiş önce önceki geçişin bulduğu birimleri onarır, sonra systemd'ye o
  zamandan beri başlayan birimleri sorar (listesi onlarca milisaniye sürer).
- **Onarım yapılamadığında** (20 ms arayla üç denemeden sonra) günlük hangi birimi, hangi süreci ve
  nedenini söyler. Yeniden başlatma yalnız bir sonraki geçişin gideremeyeceği bir neden için borçlanır
  (`accountViewRestartCures`, bunu söyleyen tek yer): çekirdek reddeder (`EPERM`, `EACCES`, `EINVAL`,
  `ENOSYS`, `EOPNOTSUPP`), ad alanı başka bir kullanıcı ad alanına aittir, geri okuma orada denetlenmiş
  salt-okur kopya olmayan bir bağlama bulur ya da hedef bir dosya değildir. Onarım sırasında yeniden
  değiştirilen bir dosya (taşıma sırasında bir an yok olan dosya ya da tablo geri okunduğunda üzerinde
  artık bağlama olmaması) asla böyle bir neden değildir: o yeniden adlandırma bir sonraki geçişi zaten
  uyandırmıştır ve bir sitenin kendi panel kullanıcısı böyle yeniden adlandırmaları istediği an doğurabilir
  (FTP ve SFTP girişleri ekleyip kaldırarak, SSH'yi açıp kapatarak); bu, başka bir müşterinin birimini
  yeniden başlatmamalıdır. Açılamayan bir görünüm dosyası, bitmiş bir süreç ve bilinmeyen her şey de
  hiçbir şey borçlandırmaz; günlük onları adlandırır. Borçlu olan bir program, Python uygulaması, hizmet
  uygulaması, Node.js sitesi ya da bir sitenin kendi PHP hizmeti, site görünümü adımının kaydına
  (`site-view-restarts.json`, §2.3) borçlu olarak yazılır ve hiçbir işlem onu tutmuyorsa bir kez yeniden
  başlatılır, böylece kendi dosyalarıyla başlar. Bu, geçiş kilidini bıraktıktan sonra arka planda olur ve
  systemd'den yalnız yeniden başlatmayı sıraya koyması istenir (`systemctl --no-block try-restart`, 15 sn
  sonra kesilen bir çağrı): hiçbir işlemin yanıtı ve sonraki hiçbir geçiş bir birimin durup başlamasını
  beklemez. Bir birim bunun için, geçişler onu ne sıklıkta borçlandırırsa borçlandırsın, on dakikada en
  çok bir kez yeniden başlatılır (yedek geçişin temposu): bir sitenin kendi panel kullanıcısı istediği an
  geçiş doğurabilir, bu yüzden başka bir müşterinin birimindeki bir hata onu tekrar tekrar yeniden
  başlatmamalıdır. O on dakika içinde geri gelen bir hata her seferinde günlükte söylenir ve yeniden
  başlatılmaz; ilk hatasından itibaren, yeniden başlatmaya rağmen on dakikadan uzun süren biri Şu anki
  sorunlar'da bir kez adlandırılır (`site_view`, `repair_failed`, yöneticinin işi) ve bir geçiş birimi
  onarana ya da onu görünümünü tutarken bulana, birim durana ya da ajan yeniden başlayana dek
  adlandırılmış kalır (onu görünümünü tutarken bulan bir geçiş o on dakikayı bitirir, böylece sonraki
  bir hata yeni bir on dakika başlatır; yeniden başlatmalarının sınırı kalır). Bir işlemin tuttuğu birim
  borçlu kalır, ajanın panele yanıtı bunu söyler ve panelin saatlik
  denetimi adımı çalıştırır, adım da onu yeniden başlatır. Yeniden başlatılıp çalışmayan bir birim,
  çalışana dek Şu anki sorunlar'da adımın kendi sözleriyle (`site_view`, `start_failed`) kritik olarak
  adlandırılır. Bir araç, kurulum ya da derleme adımı, zamanlanmış bir görevin çalışması ve sitenin
  hesabıyla çalışan bir adım yeniden başlatılmaz (yaptığı işi bozardı): günlük her birini adlandırır ve
  hiçbiri Şu anki sorunlar'a ulaşmaz; bitene dek gerçek dosyayı okur, bir sonraki başlangıcında
  kendininkini alır.
- **Hepsinin altındaki güvenlik ağı** (ikinci ve üçüncü düzeltme turları). Neden ne olursa olsun, bir
  onarım sunucunun kendi `/etc/passwd`, `/etc/group` ya da gizli tek bir dosyası üzerinde asla bir
  bağlama bırakmamalıdır. Geçiş sunucunun kendi iki bağlama tablosunu (ajanınki ve PID 1'inki) okur:
  başlarken, hiçbir şey bağlamadan önce (ajanın başlangıç geçişi de); gizli dosyalarını henüz izlemediği
  bir birimden önce; onardığı ya da onaramadığı her birimden sonra; ve sonunda. Ağ yalnız onarımın kendi
  bağlamasını kaldırır; onu ne zaman belirdiğiyle değil, ne olduğuyla tanır: dosya sistemi (bağlama
  tablosundaki major:minor) görünüm klasörü `/etc/celikpanel-passwd`'nin üzerinde durduğu dosya
  sistemidir ve kökü o klasörün altındadır; ya da dosya sistemi ve kökü systemd'nin gizli dosyalar için
  düğümününkidir (`/run/systemd/inaccessible/reg`); çekirdeğin `//deleted` ekleyerek gösterdiği bir kök
  (o zamandan beri yeniden yazılmış bir görünüm) aynı sayılır. Böyle tanınamayan bir bağlama onarımın
  değildir. Bu tanımanın öteki yüzü de vardır: systemd'nin gizli dosyalar düğümünün ya da görünüm
  klasörünün içindeki bir dosyanın, bu dosyalardan biri üzerine başkasınca yapılmış bir bağlaması
  onarımınki sayılır ve kim yapmış olursa olsun kaldırılır (düğüm systemd'nin ortak düğümüdür,
  CelikPanel'in kendi dosyası değildir). Bu dosyalardan biri üzerindeki onarımın bir bağlaması ajanın kendi ad alanında, yani
  sunucununkinde (`MNT_DETACH` ile `umount2`, asla bir birimin içinde) kaldırılır: dosyadaki en üstteki
  bağlama her kaldırmadan hemen önce tablolardan yeniden adlandırılır ve kaldırma yalnız o en üstteki
  bağlama onarımınkiyken ve hâlâ adlandırılan bağlamayken yapılır (bağlama numarası `statx` ile bir kez
  daha denetlenir); dosya başına en çok 16 kez. Bu dosyalardaki başka her bağlamaya, onarımınkinin
  üstünde, altında ya da tek başına olsun (sahibin bağlaması, sahibin düzenleyicisinin kaynağını
  değiştirerek değiştirdiği bir bağlama), asla dokunulmaz: onarım açık kalır, hiçbir şey kritik
  sayılmaz ve günlük onu her geçişte değil, sunucunun iki tablosunun her birinde bağlama başına bir kez
  adlandırır ("a mount that is not CelikPanel's ... is left as it is"; ajan ile PID 1'in tek bir bağlama
  ad alanını paylaştığı bir sunucuda iki satır). Onarımın bağlaması bulunduğunda geçiş durur ve onarım ajanın
  ömrünün geri kalanı için kendini kapatır: sonraki hiçbir geçiş hiçbir ad alanına girmez (görünümler
  her birimin bir sonraki başlangıcı için yine yazılır). Günlük bunu tek satırda söyler ve Şu anki
  sorunlar onu kritik olarak adlandırır (`site_view`): düzeltildiyse yöneticinin işi (destek günlüğü
  gördükten sonra ajanı yeniden başlat), düzeltilemediyse sunucu sahibinin işi (sunucuyu yeniden başlat:
  o zamana dek bir sitenin hesapları dışındaki hesaplar bulunamayabilir ve hesap eklemek ya da silmek
  başarısız olabilir); CelikPanel'in olmayan bir bağlama onarımınkinin üstünde durduğunda ve ağ ikisini
  de bıraktığında da böyledir. Onarımdan kalan bir bağlama (bir onarımdan hemen sonraki okuma başarısız
  olduğunda ya da ajan, düzeltemediği bir bulgudan sonra yeniden başladığında) bir sonraki geçişin ilk
  bakışında, hiçbir şey bağlanmadan önce aynı yolla bulunur: onun için bir durum saklanmaz, kanıt
  bağlamanın kendisidir. Bağlamayı sunucunun ad alanında kaldırmak aynı bağlamayı birimlerin ad
  alanlarından da kaldırır (çekirdek kaldırmayı sunucu bağlamasının kölelerine yayar; vekil ortamda
  ölçüldü); bu yüzden çalışan siteler bir sonraki hesap değişikliğinden sonra, yeniden başlatılana ya da
  ajan yeniden başlayana dek her hesabın adını okur; satır bunu söyler. Sunucunun tablolarını başlarken
  (ya da gizli dosyaları henüz izlenmeyen bir birimden önce) okuması başarısız olan bir geçiş hiçbir şey
  (daha) bağlamaz.

**Kalan an (konukta ölçüldü, Debian 13, çekirdek 6.18, systemd 257, 17 Aralık 2026).** Yeniden
adlandırma ile onarım arasında dosyayı tam o anda okuyan bir sitenin süreci gerçeğini okur. Dört
okuyucu (kendi süreç numaraları olan program benzeri bir birim, PHP benzeri bir birim, görev benzeri
bir birim ve sitenin hesabıyla çalışan bir adım) bir hesap 20 kez açılıp silinirken `/etc/passwd` ve
`/etc/group` dosyalarını döngüde okudu; bir geçiş 40 ile 90 ms sürdü.

- İzleme açıkken, herhangi bir sürecin yeniden adlandırması için (bir sunucudaki gibi; orada izleme
  ajanın kendi komutlarını da görür): iki çalıştırmada gerçek dosya bir seferde en çok 16 ile 50 ms,
  20 değişiklik boyunca toplam 55 ile 155 ms okundu (değişiklik başına ortalama 3 ile 8 ms); başka
  işlerle paylaşılan aynı konukta üçüncü bir çalıştırmada bir seferde en çok 64 ile 99 ms, toplam 305
  ile 483 ms (her biri 15 ile 24 ms).
- Yalnız ajanın kendi komutundan sonraki geçişle (izleme kapalı): bir seferde en çok 104 ile 208 ms,
  toplam 0,58 ile 1,35 s (her biri 29 ile 67 ms): `useradd` ya da `userdel` komutunun yeniden
  adlandırmadan sonraki kendi çalışması, sonra geçiş. Bu geçiş, işlemin ancak her birim dosyalarını geri
  aldığında yanıt vermesi içindir.
- Geçişler sürerken biten birimler (her çalıştırmada 10 kısa birim) bitmiş sayıldı ve hiçbir yerde
  adlandırılmadı; bir çalıştırmada çıkmakta olan bir birimin tablosu "invalid argument" yanıtı verdi ve
  hata sayıldı; bu sürüm onu bitmiş sayar (çekirdek bu yanıtı yalnız ad alanlarını çoktan bırakmış bir
  sürece verir).
- Bu sayılar bir ile dört site hesabıyla ölçüldü. Her geçiş önce her hesabın görünümünü yeniden yazar
  (değişen her görünüm için bir yazma ve bir yeniden adlandırma) ve ancak sonra onarır; her görünümü
  değiştiren bir değişiklik (bir paketin yaptığı gibi bir sistem hesabı eklenmesi) anı sunucudaki site
  sayısıyla büyütür. Çok sayıda siteyle ne kadar olduğu ölçülmedi.

Bu an bir müşterinin beklemesi gereken seyrek bir kaza değildir: bir sitenin kendi panel kullanıcısı onu
istediği an doğurabilir (bir FTP ya da SFTP girişi ekleyip kaldırmak `useradd` ve `userdel`, SSH'yi açıp
kapatmak `usermod` çalıştırır) ve o sitenin `/etc/passwd` dosyasını döngüde okuyan bir süreci bu anda
gerçek dosyanın tamamını okuyabilir: her hesabın adı, uid'i ve ev klasörü; dosyaları asla.

O anı kapatmak yapılmadı. Bunun için ya ajanın kendi komutundan önce onarıma kadar her sitenin
süreçlerini durdurmak (her site biriminin systemd ile dondurulması) gerekirdi; bu, komut süresince her
siteyi durdurur (burada tek bir `useradd` için 100 ile 200 ms) ve sahibin ya da bir paketin yeniden
adlandırmasını yine açık bırakır; ya da her birime tek dosyalar üzerine bağlamalar yerine kendine ait bir
`/etc` vermek (bir katman ya da `/etc` kopyası); bu, sahibin `/etc` üzerindeki her sonraki
değişikliğinin çalışan bir siteye nasıl ulaştığını değiştirir.

**Ajan durdurulduğunda ya da kaldırıldığında (D-022).** Hiçbir şey onarmaz: o sırada bir yeniden
adlandırma, çalışan her site birimini bir sonraki başlangıcına (yeniden başlatma ya da sunucunun yeniden
açılması) ya da ajan yeniden çalışana dek (başlangıcı bir geçiş yapar) gerçek dosyaları okur bırakır. Her
başlangıç görünüm dosyasını en son yazıldığı haliyle bağlar; panel yokken dosyalar yerinde kalır.

**Onarımın ulaşmadığı yer.** Bir sitenin sürecinin o anda açtığı dosya, süreç onu tuttukça gerçek dosya
üzerinde açık kalır. Zamanlanmış bir görev ve sitenin hesabıyla çalışan bir adımın çalıştırdığı şey yeni
ad alanlarını reddetmez (öteki her türde `RestrictNamespaces=yes` vardır): oradaki bir süreç kendine ait
bir bağlama ad alanı yapabilir, çekirdeğin izin verdiği yerde kendine ait bir kullanıcı ad alanıyla
birlikte (Debian izin verir; Ubuntu 24.04 ve sonrası kısıtlar). Böyle bir ad alanı bir değişiklikte
bağlamaları öteki her ad alanı gibi kaybeder. Ajan oraya asla girmez (kendi kullanıcı ad alanından başka
bir kullanıcı ad alanına ait bir bağlama ad alanı: oradaki bağlamaları sitenin kodu yapar, aralarında hiç
yanıt vermeyen bir dosya sistemi de olabilir; süreç orada yapılan bir onarımı geri de alabilirdi). Oraya
neyin ulaştığı, sitenin kodunun onu nasıl yaptığına bağlıdır (konuğun vekil ortamında, bu sürümün özel
kopyasıyla ölçüldü, 17 Aralık 2026): bağlamalarını çekirdeğin kopyaladığı gibi bırakarak yapılan biri
(yalnız `unshare` sistem çağrısı ya da `unshare -Urm --propagation unchanged`) onları birimin
bağlamalarının köleleri olarak tutar ve birimdeki onarım oraya yayılarak ulaşır: ondan sonra oradaki bir
süreç yalnız sistemin hesaplarını ve kendi hesabını okudu. Özel bağlamalarla yapılan biri (`unshare -Urm`,
varsayılanı özeldir) hiçbir şey almaz ve süreci bitene dek, görevin çalışması ya da adımla, gerçek dosyayı
okur. Günlük böyle bir ad alanını yalnız bir birimin ana sürecinin kendisi oradaysa adlandırır (onarım o
zaman reddedilir ve söylenir); bir çocuk sürecin yaptığı görülmez ve adlandırılmaz. Bunu kapatmak yeni ad
alanlarını görevlere ve adımlara da kapatmak demektir; bu, bir sitenin kendi zamanlanmış işlerinin ve
kurulum betiklerinin neyi çalıştırabileceğini değiştirir.

**Bu sürümde kapsanmayanlar.** Bir araç, kurulum ya da derleme adımı, zamanlanmış bir görevin
çalışması ya da sitenin hesabıyla çalışan bir adım için başarısız olan bir onarım yalnız günlüktedir;
hiçbiri Şu anki sorunlar'a ulaşmaz ve böyle uzun bir görev bitene dek her hesabın adını okur. Onarım
`mount_setattr` ister (Linux 5.12 ya da sonrası) ve onsuz bir yedek yolu yoktur: daha eski bir çekirdekte
her onarım çekirdeğin reddiyle başarısız olur ve her hesap değişikliğinde her program ve PHP hizmeti
yeniden başlatılır (her biri on dakikada en çok bir kez). Betanın desteklediği her sistemin çekirdeği
daha yenidir. Yeniden başlatma borçlanmayan bir nedenle başarısız olan bir onarım (çekirdeğin bağlama
sınırında `move_mount`'un `ENOSPC` yanıtı, ad alanının sahibinden `ENOTTY`, okunamayan bir tablo) her
geçişte günlükte "the next pass binds them" diye söylenir ve ne kadar sürerse sürsün Şu anki
sorunlar'a asla ulaşmaz. Duvar da özellik denetimi de PID 1'in ad alanını ve tablosunu sunucununki
olarak okur: ajanın kendi birimi bir gün kendine ait bir PID ad alanında çalışırsa `/proc/1` ajanın
kendisi olur ve her denetimin o yarısı yine ajanla karşılaştırır (ajanın kendi ad alanı ve tablosu yine
karşılaştırılır). Yapılamayan bir ad alanı karşılaştırması her birimi başlamakta ya da durmakta sayar
ve neden o satırda yalnız duvarın döndürdüğü hatayla görünür. Yan kapılar okuması (`ReadSideDoorsV1`),
bu sürümden önceki gibi, site görünümü adımı kendisi çalışırken (kendi yeniden başlatmaları) o adımın
kayıt kilidini yine bekler. Özellik denetimi sunucunun eş gruplarını sunucunun iki tablosundan okur:
kökü, grupları bu tablolarda hiç üyesi olmayan bir köle bağlamalar zinciri kurmuş bir sunucu o
zincirin en üst grubunu göstermez ve bir birimin o gruptaki bir bağlaması denetimden geçer (ürün böyle
bir zincir kurmaz: birimler sunucunun bağlamalarının köleleridir). Sunucunun kendi `/etc/passwd`
dosyası üzerinde bir bağlama durdukça, görünümünü bir yeniden adlandırmayla kaybetmiş çalışan bir birim
ağ onu kaldırana dek o tek sitenin kopyasını (başka bir sitenin hesap listesini) okur. Ağın en üstteki
bağlamayı son denetlemesi (`statx`) ile yola göre `umount2` çağrısı arasında, çekirdeğin boşalan bir
bağlama numarasını yeni bir bağlamaya verebildiği bir an vardır: onarımın bağlaması oradayken, tam o anda
root'un o dosya üzerine yaptığı bir bağlama onun yerine kaldırılır. Çalışan hiçbir birimin artık
gizlemediği bir gizli tek dosya üzerindeki onarım kalıntısına bakılmaz: ağ hesap dosyalarını ve gördüğü
birimlerin gizli dosyalarını izler.

**Bir site biriminin bağladığı öteki tek dosyalar.** Bu sürüm için tek tek incelendi: hesap görünümleri
(onarılır); tek listenin gizli tek dosyaları, `/etc/subuid` ve `/etc/subgid` (`useradd` değiştirir,
onarılır), `/etc/cron.allow` ve `/etc/at.allow` (ajanın yan kapılar adımı ve sahibin araçları yeniden
adlandırarak yazar; hesapları adlandırırlar; aynı biçimde onarılır), `/etc/named.conf` (yalnız ad
sunucusunun yapılandırmasını orada tuttuğu yerde, Arch'taki gibi, bir dosyadır; CelikPanel'in ad sunucusu
adımları onu yazar; aynı biçimde onarılır), `/etc/passwd-`, `/etc/group-`, `/etc/subuid-`, `/etc/subgid-`
(yerinde yazılır, ölçüldü; bir araç yeniden adlandırırsa onarılır) ve `/run/utmp` (yerinde yazılır);
listenin öteki her yolu bir klasördür ve içindeki bir dosyanın yeniden adlandırılması örtüsüne
dokunmaz. Birimin kendi geçici dosya sistemi içindeki bağlamalar (bir aracın kendi program dosyaları,
çalışma klasörü) sunucunun klasörlerinde durmaz ve sunucudaki bir yeniden adlandırma onlara ulaşmaz.
Sitenin birimine bağlanan kendi klasörü bir klasördür. Sitenin hesabıyla çalışan bir adımın kendi
düğümleri, `/tmp`, `/var/tmp` ve `/proc` klasörler ya da kendi dosya sistemleridir; hesap dosyaları ve
gizli dosyaları yukarıdaki gibi onarılır.

**Geri dönüş (D-025).** Geri alınacak bir şey yok: önceki bir sürüm geçiş yapmaz ve birimleri dosyaları
eskisi gibi bağlar. Kayıttaki "owed" girdileri site görünümü adımının zaten yazdığı biçimdir; önceki bir
sürümün adımı onları kendi girdileri olarak okur.

**Gerçek sistemlerde ölçülecekler.** Debian 13'te ve Ubuntu 26.04'te, iki site, 1. sitenin bir
programı ve PHP'si çalışırken: panelden eklenen üçüncü bir site, sahibin kurduğu ve sistem hesabı ekleyen
bir paket ve bir yeniden başlatma; her birinden sonra 1. sitenin programı ve PHP'si içinde `getent passwd`
yalnız sistemin hesaplarını ve 1. sitenin kendi hesabını gösterir, `/proc/self/mountinfo` `/etc/passwd`
ve `/etc/group` üzerindeki bağlamaları gösterir. Gerçek birimlerde ölçülmedi (17 Aralık 2026'da konukta
systemd yanıt vermiyordu; yalnız vekil ortamlar kullanıldı): `ExecStartPre=+` ya da `ExecStopPost=+`
adımındaki bir birimin ve systemd'nin birimin ad alanından önceki sürecinin atlandığı ve sunucunun kendi
`/etc/passwd`, `/etc/group`, `/etc/subuid`, `/etc/subgid`, `/etc/cron.allow` ve `/etc/at.allow`
dosyalarının üzerine asla bağlama gelmediği (birkaç siteyle bir açılıştan sonra ve hesaplar eklenip
silinirken art arda yeniden başlatmalar sırasında `/proc/1/mountinfo`), birkaç milisaniyede bir yeniden
başlayan bir birim (`Restart=always`, `RestartSec=10ms`, hemen çıkan bir program) tam işlemci yükü
altında 2000 `useradd` ve `userdel` döngüsünün yanında çalışırken de; ondan sonra `/proc/1/mountinfo`
bu dosyalar üzerinde bağlama göstermez, `getent passwd` öncekiyle aynı sayar ve ajanın günlüğü geçiş o
ana her denk geldiğinde retleri gösterir ("a peer group of the server's", "still runs as root"); bir sitenin panel kullanıcısının
doğurduğu yeniden adlandırmaların disk yükü altında başka hiçbir sitenin birimini yeniden başlatmadığı;
bir işlemin yanıtının borçlu bir yeniden başlatmayı beklemediği; çok sayıda siteyle an; gerçek bir
zamanlanmış görevde sitenin yaptığı bir ad alanının ne okuduğu.

## 3. SMTP çıkış engeli

Postfix, 127.0.0.1'den gelen postayı parola istemeden iletir. Engel olmasaydı sunucudaki her
program sunucu adına e-posta gönderebilirdi.

Engel ayrı bir nftables tablosundadır: `inet celikpanel_egress`. Tablo yerel bir dosyada
tanımlıdır: `/usr/lib/celikpanel-sandbox/egress.nft`. Güvenlik duvarının `inet celikpanel_fw`
tablosuna asla girmez.

- Korumalı birimlerin cgroup'ları `smtp_blocked` kümesinde tutulur.
- Çıkış zinciri, kümedeki üyelerin TCP bağlantıları için, IPv4 ve IPv6'da aynı biçimde şöyle
  karar verir (sahibin 2 Aralık 2026 kararı):
  - **25 numaralı port her adrese reddedilir**, 127.0.0.1 ve ::1 dahil: postanın girişsiz
    aktarıldığı port budur;
  - **bu sunucunun kendi adreslerindeki 465 ve 587 numaralı portlar reddedilir**, aşağıdaki tek
    ayrık dışında. Bu sunucunun arabirimlerinden birinde tanımlı herhangi bir adrese (127.0.0.1,
    ::1 ve orada tanımlı genel adresler) giden trafik yerel arabirimden çıkar; bu yüzden kural
    `oifname "lo"` ile eşleşir ve hiçbir adres anmaz. "Bu sunucunun kendi adresleri" tam olarak
    bunlardır: bir arabirimde tanımlı olmayan genel adres (sağlayıcının bire bir özel bir adrese
    eşlediği bir bulut adresi) ve yerel trafiği bir VRF üzerinden yönlendiren bir sunucu kapsam
    dışıdır. Orada bir site bu sunucunun 465 ve 587 numaralı portlarına, ayrık olsun olmasın,
    internetteki her istemci gibi ulaşır; yani internetin ulaştığına ulaşır. 25 numaralı port
    yine reddedilir. İnternetteki bir istemciden tek farkı: bağlantı sağlayıcıya çıkar ve onun bire
    bir NAT'ından **kaynağı bu sunucunun kendi genel adresi olarak** geri gelir. Bu sunucuda, bu
    sunucunun kendi adresine güvenen bir posta hizmeti ya da güvenlik duvarı (Postfix'in
    `mynetworks` ayarı, bir izin listesi) bu yüzden oradaki 465 ve 587'de sitelere de güvenir;
    sahip sunucunun kendi genel adresini güvenilirler arasına yazmaz;
  - **başka her sunucunun 465 ve 587 numaralı portlarına izin verilir** (2 Aralık 2026'dan önce
    reddediliyordu). Bir WordPress SMTP eklentisi, bir görev ya da bir program böylece dışarıdaki
    bir posta sağlayıcısı üzerinden, oradaki kendi hesabıyla giriş yaparak gönderebilir. Bu
    sunucunun kendi posta hizmeti bir siteden posta kutusu girişi olmadan yine posta almaz. Bu
    sunucunun adresinden gelen postayı 465 ya da 587'de **girişsiz** kabul eden başka bir sunucu —
    bu makinedeki, köprüsü üzerinden ulaşılan bir posta kapsayıcısı, yerel ağdaki bir aktarıcı, adrese
    göre yetki veren bir sağlayıcı — sitelerin onun üzerinden göndermesine izin verir: sahibi böyle
    bir aktarıcıya giriş zorunluluğu koyar. Kural dışarıdaki hiçbir adresi anmaz: güncel tutulması
    gereken bir şey yoktur.

  Her ret `smtp_rejects` adlı sayaca yazılır. Çıkış zincirinin iki biçimi tek satırla, ayrığın
  kabul satırıyla ayrılır:

  ```
  # ayrık yokken
  meta l4proto tcp tcp dport 25 socket cgroupv2 level 2 @smtp_blocked counter name "smtp_rejects" reject with tcp reset
  oifname "lo" meta l4proto tcp tcp dport { 465, 587 } socket cgroupv2 level 2 @smtp_blocked counter name "smtp_rejects" reject with tcp reset

  # ayrık varken
  meta l4proto tcp tcp dport 25 socket cgroupv2 level 2 @smtp_blocked counter name "smtp_rejects" reject with tcp reset
  oifname "lo" tcp dport { 465, 587 } accept
  oifname "lo" meta l4proto tcp tcp dport { 465, 587 } socket cgroupv2 level 2 @smtp_blocked counter name "smtp_rejects" reject with tcp reset
  ```

  Bir kapsayıcı köprüsünün bu makinedeki kendi adresi (köprü arabiriminin adresi) burada
  tanımlıdır; yani ona hiçbir kapsayıcının yayımlamadığı bir porttan yapılan bağlantı yereldir ve
  yerel arabirim gibi reddedilir. Köprünün arkasındaki kapsayıcılar ve özel bir ağın öteki
  makineleri başka sunucu sayılır: onların 465 ve 587 numaralı portlarına izin verilir. **Bir
  kapsayıcının bu sunucuda yayımladığı port başkadır:** kapsayıcı çalışma ortamının yerel hedefler
  için kendi NAT kuralı (çıkış NAT'ı, öncelik -100), bu tablonun süzgeci (öncelik 0) bağlantıyı
  görmeden önce hedefi kapsayıcıya çevirir; bu yüzden bir sitenin köprünün adresine ya da sunucunun
  genel adresine, yayımlanmış bir 465 ya da 587 numaralı porttan yaptığı bağlantı köprüden çıkar ve
  ayrık olsun olmasın izin alır. Yalnız çalışma ortamının çevirmediği bağlantı reddedilir: Docker'ın
  varsayılan kullanıcı alanı vekiliyle 127.0.0.1 ve ::1; bunlar çalışma ortamının vekiline `lo`
  üzerinden ulaşır. Yani 465 ya da 587 numaralı portu bu sunucuda yayımlanmış bir posta
  kapsayıcısına siteler sunucunun genel adresinden ulaşır; onu kapsayıcının kendi giriş zorunluluğu
  korur. Ajan o zaman 465 ya da 587'de Postfix dışında bir program (çalışma ortamının vekili) görür
  ve gönderim hizmetini sahibinki (`owner`) olarak kaydeder: sitenin kartı, CelikPanel'in orada
  hiçbir şey açmadığını ve sitelerin o programa ancak yayımlanışı izin verirse ulaştığını söyler.
- **Bu sunucuya gönderim, yalnız güvenli olduğu yerde (S4 R2b, 22 Kasım 2026, düzeltme turunda
  daraltıldı; kümedeki her birim için geçerlidir, bir sitenin programları da zamanlanmış görevleri
  de).** Reddetme kuralından önceki bir kural, yerel arabirimden (`oifname "lo"`) çıkan 465 ve 587
  numaralı port bağlantılarını kabul eder: bu sunucunun arabirimlerinde tanımlı herhangi bir adrese
  giden trafik oradan çıkar; 127.0.0.1, ::1 ve sunucunun tanımlı genel adresleri aynı (arabirimde
  tanımlı olmayan bir genel adres değil, yukarıda). Böylece sunucunun adına
  bağlanan bir görev, sertifikanın taşıdığı ada ulaşır. Ajan bu kuralı **yalnız** `master.cf`
  içindeki iki gönderim kaydı da CelikPanel'in kendi, değişmemiş kayıtlarıyken
  (`submission/inet` ve `smtps/inet`, `cmd/agent/mail_submission_rpc.go`'nun yazdığı biçimde) ve
  yalnız bir posta kutusu girişini kabul ederken (`smtpd_sasl_auth_enable=yes`,
  `smtpd_client_restrictions=permit_sasl_authenticated,reject`) ve girişi yapmış bir posta kutusunun
  yalnız kendi adresleriyle göndermesine izin verirken (herhangi bir `permit`'ten önce
  `reject_sender_login_mismatch` ve bir `smtpd_sender_login_maps`; ikinci düzeltme turu: eksik ya da
  okunamayan bir ayar, ayrık yok demektir), başka hiçbir `master.cf` kaydı 465
  ya da 587'de dinlemiyorken ve orada dinleyen bir soketi tutan her süreç Postfix'in kendi süreciyken
  yazar: Postfix'in ana süreci ya da ana sürecin başlattığı ve aynı soketi tutan bir süreç; bir gönderim
  hizmetinin `smtpd` süreci, bir bağlantıya hizmet ederken ve ardından bir süre ana sürecin dinleyen
  soketini tutar (alpha.153'ten beri; önceden böyle bir anda verilen karar Postfix'in kendisini başka
  bir program sayıyordu) (`cmd/agent/site_tasks_mail.go`). Okunurken sona eren bir süreç hesaba
  katılmaz; onu tutan hiçbir süreç kalmamış dinleyen bir soket ve okunamayan bir süreç başka bir
  program sayılır. Bu portlarda sahibin kendi kaydı ya da
  başka bir program (bir msmtpd, bir akıllı sunucuya giden stunnel, ana sürecin başlatmadığı `smtpd`
  adlı bir program, yayımlanmış bir port için bir kapsayıcı çalışma ortamının vekili) varsa ya da
  hiç gönderim hizmeti yoksa dosyada ayrık yoktur ve sitenin Genel Bakış kartı, CelikPanel'in orada
  sitelerin görev ve programlarına hiçbir şey açmadığını (başka bir programda: o programa ancak
  yayımlanışı izin verirse ulaştıklarını; hizmet yokken: CelikPanel'in kendi hizmetinin kurulu
  olmadığını) ve dışarıdaki bir posta sağlayıcısı üzerinden 465 ya da 587 numaralı porttan
  gönderebileceklerini söyler. Kart ve taşımanın ön izlemesi bunu yalnız engel geçerliyken söyler
  (ikinci düzeltme turu): engeli tutamayan bir sunucuda posta portlarından hiç söz etmez; engelin
  dosyası sahibinse (değiştirilmiş, yerine başkası konmuş, kökeni bilinmeyen ya da okunamayan:
  CelikPanel'in asla yazmadığı bir bağlantı, sıradan olmayan ya da çok büyük bir dosya) kararı o
  dosyanın verdiğini söyler. Karar her Panel açılışında ve posta gönderim adımından
  sonra yeniden verilir; değişen kural takımı hemen çalışan tabloya yüklenir. **Karar, Panel'in bir
  sonraki açılışına kadar son verildiği gibi kalır; panel olmadan da kalıcı olarak öyle kalır**:
  sonradan 465 ya da 587'ye başka bir program koyan sahip kabul satırını elle siler ve dosyayı
  yeniden yükler (dosyanın kendi başlığı nasıl yapılacağını söyler); ayrık yoksa dosyaya bir şey
  yapmak gerekmez. **Dosyanın kendi sözlerinin bir sınırı** (yorumu değişmedi): "so sites cannot
  send mail through this server" ve "Another program of yours on 465 or 587 here needs nothing:
  sites stay refused there" cümleleri, bu sunucunun arabirimlerinde tanımlı adreslerde ve hiçbir
  kapsayıcının yayımlamadığı portlarda geçerlidir. Bir arabirimde tanımlı olmayan genel adreste
  siteler o programa internetten gelir gibi, kaynakları bu sunucunun kendi adresiyle ulaşır;
  bir kapsayıcının yayımladığı porta da çalışma ortamının NAT'ı üzerinden ulaşılır (ikisi de
  yukarıda): böyle bir program kendi giriş zorunluluğunu korur ve sunucunun kendi adresine
  güvenmez. Sunucu sahibi engelin dosyasını değiştirdiyse dosya korunur ve kart,
  kararı korunan dosyanın verdiğini söyler (CelikPanel'in yazacağını değil). 25 numaralı port her
  yerde kapalı kalır: Postfix'in aktarma listesi alpha.125'ten beri bu sunucunun kendi adreslerine
  parolasız izin vermiyor, engel de onu yine kapalı tutar.
- **Bilinen sınır: bu yoldan parola tahmini.** Erişim tablosu (§11) bir site hesabının bu sunucunun
  posta oturum açma portlarına aynı anda en çok dört bağlantı tutmasına izin verir; bu tahmini
  yavaşlatır, durdurmaz. Hâlâ engelin dışında çalışan bir sitenin PHP'si aynı biçimde tahmin
  edebilir. Bunun dışında olan: Postfix'in `smtpd_client_auth_rate_limit` değeri
  varsayılanda 0'dır (sınır yok) ve olay sınırları varsayılanda `$mynetworks`'ü (yerel arabirim)
  dışarıda tutar (`smtpd_client_event_limit_exceptions`); bir oturum 20 hatadan sonra kapatılır
  (`smtpd_hard_error_limit`), onuncudan sonraki her hatada bir saniye beklenir; Dovecot her
  başarısız girişi ancak `auth_failure_delay` sonra yanıtlar (varsayılan 2 saniye; belgeleri yerel
  istemciler için bir ayrık saymıyor). Bir sitenin kodu aynı anda çok oturum açabilir; bu tahmini
  yavaşlatır ama durdurmaz. 2 Aralık 2026'dan beri bir sitenin kodu başka sunucuların 465 ve 587
  numaralı portlarına da ulaşıp orada parola deneyebilir, internetteki her istemci gibi; o
  sağlayıcının neye izin verdiği kendi işidir. Bu sunucunun kendi posta hizmeti üzerinden bir posta
  kutusunun parolası olmadan yine gönderemez; bu sunucunun adresini 465 ya da 587'de girişsiz kabul
  eden başka bir sunucu üzerinden (yukarıda) ise, o sunucunun sahibi giriş isteyene kadar
  gönderebilir.
- Program kendi portunda 0.0.0.0 açsa bile dışarıdan gelen yeni bağlantı düşürülür.
- Dosyayı yeniden yüklemek zararsızdır ve tek seferde (atomik) olur. Yalnız iki zincir
  boşaltılıp yeniden doldurulur; kümedeki üyeler ve sayaç korunur. Bu, nft 1.1.3 üzerinde bir
  ağ ad alanında ölçüldü.
- **2 Aralık 2026 kuralı çalışan bir sunucuya nasıl ulaşır, geri dönüş.** Güncellemenin kendisi
  engelden hiçbir şey yazmaz. Önceki kural, Ajan engelin dosyalarını bir sonraki yazışına kadar
  yüklü kalır: panelin açılış adımı (yan kapılar; panel açıldıktan yaklaşık üç dakika sonra,
  sunucu sakinken), posta gönderim adımı ya da yazdığı ilk program, görev ya da site taşıma. O
  zaman CelikPanel'in değişmemiş önceki dosyasını değiştirir ve bir kez, tek seferde yükler; küme
  üyelerini korur, bu yüzden çalışan programlar ve görevler bu sırada da engellidir ve hiçbir
  sitenin birimi yeniden başlatılmaz (yalnız `systemctl daemon-reload` ve koruyucu zamanlayıcının
  `enable --now` adımı çalışır). Bundan önce başlayan bir birim önceki dosyayı yükler; yardımcısı
  diskteki dosya hangisiyse onu yükler. Koruyucunun sınaması, yüklü çıkış zincirinin
  `@smtp_blocked` adını anıp anmadığıdır: iki metinde de ve önceki sürümünkünde de öyledir, bu
  yüzden koruyucu 30 saniyede bir boşuna yüklemez; `nft flush ruleset` sonrasında diskteki
  dosyayı yükler. Sunucu sahibinin değiştirdiği dosya eskisi gibi korunur: CelikPanel'in metni
  yanında `egress.nft.celikpanel-pending` olarak bekler, onun için hiçbir şey yüklenmez ve kararı
  sahibin dosyası verir. **Geri dönüş:** başarısız bir güncelleme bu sürümün Ajanı başlamadan önce
  geri döner, bu yüzden önceki dosyayı bulur (§8.8); tamamlanmış bir güncelleme geri alınmaz.
  Önceki sürüm yine de geri getirilirse aynı şey ters yönde olur: ilk böyle adımında kendi
  dosyasını yazar ve yükler (başka sunuculardaki 465 ve 587 yeniden reddedilir); o zamana kadar
  yeni kural yüklü kalır, koruyucusu onu var sayar ve yardımcısı diskteki dosyayı yükler. Kimsenin
  bir şey yapması gerekmez ve her birim başlar.

Engeli tutabilen sunucuda her korumalı birim yardımcıyı (§1a) çalıştırır:
`ExecStartPre=+… sandbox-helper egress-add --unit=<birim>` tabloyu yükler ve birimin gerçek
cgroup'unu (`'{ "<dilim>/<birim>" }'`) kümeye ekler; `ExecStopPost=-+… egress-remove` durduktan
sonra çıkarır. nft boş bir ortamla çalışır. Yardımcı cgroup'u şu sırayla bulur: birimin içinde
çalıştığı için önce kendi `/proc/self/cgroup` satırı (tam olarak `/system.slice/<birim>` ya da
`/celiksite_<id>.slice/<birim>` ise); değilse systemd'nin söylediği `ControlGroup`; systemd'ye
sorulamazsa ya da bir yer söylemezse eskisi gibi sistem dilimi. Kendi cgroup satırı
kullanılmadığında birimin günlüğüne tek satır yazılır: nedeni, hangi adımın karar verdiği ve alınan
yer. Böylece posta engeli yardımcısı systemd'nin yanıt vermesine bağlı kalmaz; bağlama biriminin
önceki sürümlerden beri aynı kalan kendi okuması ise systemd yanıt vermediği sürece başlatmayı yine
durdurur. Birim şu durumlarda başlamaz: nft tabloyu yükleyemezse,
systemd başka bir yer söylerse (örneğin sahibin bir ek ayar dosyası birimi başka bir dilime
taşıdıysa) ya da birimin yeri belirlenemezse. nft var olmayan bir cgroup yolunu kabul etmediği
için, başka yerde çalışan bir birime sistem diliminin öğesi verilemez; engel kapalı kalacağına
program hiç çalışmaz. Günlükte neyin belirlenemediği, sunucu yöneticisinin ne yapacağı ve yeri
gösteren komut yazar: `systemctl show -p ControlGroup,Slice <birim>`.

Sitenin dilimi, bu sürümün bir sitenin programlarını koyduğu yerdir (§8: çalışmıyorken yazılan
program dilime girer; çalışan program, yönetici siteyi taşıyana kadar çalıştığı yerde kalır). Bir
programın birim dosyası sitenin sınırları uygulanamazken yazılırsa (bu sunucu sınırları tutamıyorsa,
§8, ya da istekteki sınırlar aralık dışındaysa), zaten kendi sitesinin dilimini gösteren birim
dosyası `Slice=celiksite_<id>.slice` satırını bir önceki sürümdeki gibi yalnız şu durumda korur: ana
birim dosyasındaki son `Slice=` satırıdır (ek ayar dosyaları okunmaz), birimin kendi sitesinin
dilimidir ve `/etc/systemd/system/celiksite_<id>.slice` sıradan bir dosyadır (bağlantı ya da klasör
değil). Yoksa böyle bir yazma birime eskisi gibi `Slice=system.slice` verir.

`celikpanel-egress-guard.timer` 30 saniyede bir çalışır. Biri `nft flush ruleset`
çalıştırdıysa ya da `nftables.service` yeniden başlatıldıysa tabloyu yeniden yükler ve çalışan
korumalı birimleri (programların ya da görevlerin kendi yardımcı kopyasını çalıştıranları, §9.4),
bir de biten bir görevin çalışır bıraktığı bir süreci hâlâ tutan, bir sitenin dilimindeki her görev
cgroup'unu yalnız yoluna bakarak (`celiksite_<id>.slice` altındaki `celikcron-<id>-<n>.service`;
görevin birim dosyası kaldırılıp systemd onun `ExecStartPre`'sini artık göstermediğinde de, §9.2)
yeniden ekler. Bu arada engel en çok 30 saniye yok olabilir. Önceki bir
sürümün yazdığı birim kümeye asla sessizce eklenmez. alpha.127'den beri koruyucu `celikapp-*` ve
`celikappinst-*` birimlerini de kapsar; önceki sürümün yazdığı Node.js birimi yardımcı satırı
taşımadığı için dışarıda kalır.

**Kapsam dışı:** 2525 numaralı port ve bir posta sağlayıcısının sunabileceği başka portlar, web
posta API'leri üzerinden gönderilen e-posta ve programın kendi genel dış trafiği (başka
sunuculardaki 465 ve 587 numaralı portlara yukarıda anlatıldığı gibi bilerek izin verilir). Programın dış trafiği aboneliğin trafiğine de sayılmaz.
Tablo bir bağlantının hedefini sahibin kendi NAT kurallarından sonra görür (onların çıkış NAT'ı
ondan önce çalışır): sahibin 25 numaralı portu başka bir porta ya da dışarıya giden trafiği başka
bir porttaki yerel bir dinleyiciye yönlendirmesi, vardığı yere göre değerlendirilir; bu yüzden
kuralın görebildiğinin dışındadır. Bir kapsayıcı çalışma ortamının NAT'ı için de aynısı geçerlidir:
465 ya da 587 numaralı portu bu sunucuda yayımlanmış bir posta kapsayıcısına siteler, ayrık ne
derse desin, köprünün adresinden ve sunucunun genel adresinden ulaşır (yukarıda); onu kapsayıcının
kendi giriş zorunluluğu korur.

## 4. Yerel dosyalar ve sahibin bağımsızlığı (D-022, D-031)

Ajan bu dört dosyayı D-031 kuralıyla yazar. Her dosyanın başında içeriğin özetini taşıyan bir
başlık satırı bulunur:

- `/usr/lib/celikpanel-sandbox/egress.nft`
- `/usr/lib/celikpanel-sandbox/egress-guard.sh`
- `celikpanel-egress-guard.service`
- `celikpanel-egress-guard.timer`

Ajan yardımcıyla birlikte bağlama birimlerinin şablonunu
(`/etc/systemd/system/celikpanel-sandbox@.service`) da aynı kuralla, her sunucuda yazar.

Altıncı dosya yardımcıdır: `/usr/lib/celikpanel-sandbox/sandbox-helper`, ajan programının
kopyası (0755, root'un). Ajan onu yoksa yazar ve bir güncellemeden sonra kendi önceki kopyasını
yeniler. Sahibin yerine koyduğu dosya korunur ve olduğu gibi kullanılır. Yardımcı CelikPanel
olmadan da çalışır.

Her yazma `/var/lib/celikpanel-agent-private/sandbox/native-files.json` dosyasına kaydedilir.

Ajan eksik dosyayı yazar ve CelikPanel'in değişmemiş metnini yeniler. Sahibin değiştirdiği
dosya korunur; CelikPanel kendi metnini yanına `.celikpanel-pending` adıyla koyar. Sahibin
dosyası yüklenmezse korumalı birimler başlamaz.

Hepsi CelikPanel olmadan da çalışır. Engeli kaldırmak için:
`systemctl disable --now celikpanel-egress-guard.timer` ve
`nft delete table inet celikpanel_egress`. Ajan bu dosyaları yalnız bir değişiklik işleminde
yazar; bir durum okuması bunları asla yazmaz.

## 5. Yayımlamadan önce kanıt

İşlem `verify` adımına gelince ajan çalışan birimi profiliyle karşılaştırır. Üç şey denetlenir:

- `systemctl show` profille uyuşuyor; bağlama biriminin `Requires=`/`After=` satırları, onun
  bağlama noktasından gelen `BindPaths=` ve yardımcının çıkış satırları dahil.
- Hiçbir bağlama kaynağı ve ortam dosyası ana sistemde barındırma ağacında değil (örneğin
  sahibin bir ek dosyasından: `site_path_on_host`).
- Birim SMTP kümesinde ve engel kuralı yüklü.
- Birim yalnız döngü (loopback) adresinde dinliyor.

**Node.js siteleri**, ajanın yaptığı her başlatmadan sonra (yeni site, ayar değişikliği, §6a'daki
taşıma) birim çalışıp portunu dinlediğinde (en çok 20 saniye) kanıtlanır. Program `listen(port)`
çağrısını adres vermeden yaparsa Node.js her adresi dinler. Çıkış engelini tutan sunucuda giriş
zinciri korumalı bir sokete dışarıdan gelen her yeni bağlantıyı düşürür; bu yüzden sitenin kendi
portundaki joker dinleyici döngü adresi sayılır (`sitesandbox.ProveNodeListening`). Başka bir
porttaki joker ya da adı verilmiş açık bir adres `listens_elsewhere` olur. Engel yoksa joker her
tür için olduğu gibi açıkta sayılır. Henüz kodu olmayan yeni site (çalışmıyor, dinlemiyor)
bildirilir, reddedilmez. Zaten korumada olup kanıtı tutmayan birim durdurulur ve yayımlanmaz.

Uyuşmayan ya da okunamayan her şey kodlu bir rettir. Panel uygulamayı durdurur ve yayımlamaz
(`sandbox_proof`).

## 6. Çalışan uygulamaları yeni korumaya geçirmek

Önceki bir sürümün yazdığı birim (kuşak işareti olmayan ya da 3'ten küçük) sessizce yeniden
yazılmaz. 3. kuşak, bağlama birimi ve uygulama klasörünün root'a ait bağlamasıdır (§1a); ortam dosyası yine root'un `/etc/celikpanel-svcapps/celiksvc-<id>.env` dosyasıdır. Alan adı sayfası "önceki sürümün
korumasıyla çalışıyor" der. Yönetici sayfası kaç uygulamanın beklediğini gösterir ve tek bir
düğme sunar: "Yeni korumayı N uygulamaya uygula".

- Düğme sayfada görülen sayıyı gönderir. Sayı o arada değiştiyse istek reddedilir.
- Panel'de aynı anda yalnız bir uygulama işlemi çalışır.
- Kaybolan bir yanıtın tekrarı ilk yanıtı döndürür; hiçbir şeyi ikinci kez başlatmaz.
- Çalışan her uygulama kalıcı bir işlemle bir kez yeniden başlatılır. Koruması kanıtlanır, sonra
  yeniden yayımlanır.
- Durdurulmuş bir uygulamanın birimi yeniden yazılır; uygulama durmuş kalır.
- Sahibin değiştirdiği birime dokunulmaz.
- İşlem denetim kaydına `service_app.sandbox_refresh` olarak yazılır.

### 6a. Node.js siteleri (alpha.127)

Node.js sitesinin birimi adını korur: `celikapp-<site no>`. Ajanın hangi metni yazacağı istekten ve
sunucudaki dosyadan anlaşılır:

- yeni site (henüz birim dosyası yok) ve zaten korumada olan birim korumayı alır;
- önceki bir sürümün yazdığı birim (`# celikpanel-sandbox-generation` işareti yok) her sıradan
  yazmada (ayar değişikliği, Node.js sürümü taşıma, site yapılandırma sayfası) o sürümün metnini
  korur; asla sessizce yeniden yazılmaz. Sitenin Barındırma sekmesi "önceki bir sürümün
  korumasında çalışıyor" der ve kimin taşıyacağını söyler;
- hâlâ ortak web hesabıyla çalışan uygulama dışarıda kalır: koruma sitenin kendi hesabını ister,
  önce "Sitenin kendi kullanıcısıyla çalıştır" (D-038 §6) gelir.

Bileşenler → Node.js sunucunun düzeyini ve eksiklerini, korumada kaç site olduğunu gösterir ve
tek bir işlem sunar:

`POST /api/v1/runtimes/node/sandbox-refresh {request_id, expected}`

- `expected` sayfada görülen sayıdır; sayı değiştiyse istek reddedilir.
- Panel genelinde aynı anda tek taşıma; çalışırken ikinci basış reddedilir, aynı `request_id`
  ilk yanıtı döndürür.
- Siteler sırayla taşınır (`ApplyAppUnit`, `sandbox_move`). Çalışan uygulama korumada bir kez
  yeniden başlar ve kanıtlanır (§5). Kanıt taşımayı çürütürse ya da önceden portunda yanıt veren
  uygulama artık vermiyorsa ajan önceki birimi geri yazar ve uygulamayı onunla yeniden başlatır
  (geri alma; dayanıklılık sözleşmesi ilke 4). Durdurulmuş uygulama yeni birimi alır ve durmuş
  kalır (`no_start`).
- Sahibin değiştirdiği birimler korunur ve listelenir, taşınmaz. Ortak web hesabındaki siteler
  sonraki adımlarıyla listelenir.
- Yazılan her dosya site dosyası defterine kaydedilir; işlem denetim kaydına
  `site.node_sandbox_refresh` olarak yazılır.

Kurulum adımı (§1) yalnız site korumaya girince sunulur:
`POST /api/v1/domains/{id}/app/packages {request_id, build}` başlatır (aynı `request_id` ilk
başlatmayı yanıtlar; biri çalışırken ikincisi reddedilir), `GET` yalnız okur ve hiçbir şey
başlatmaz. Denetim kaydına `site.node_install` olarak yazılır.

## 7. Kaçış denemeleri

Deneme takımı `deploy/e2e/sandbox-escape/` içindedir. Statik bir Go yoklaması ve bir Python
yoklaması, korumalı birimler altında matrisin 1–18. maddelerini dener. Her deneme başarısız
olursa takım PASS bildirir. Desteklenen beş sistemde laboratuvar turu hâlâ açıktır.

**Node.js siteleri (alpha.127).** `NODE_VERSION=<sürüm>` verilirse (`/opt/celikpanel/runtimes/node`
altında bir Node.js) takım bir Node.js sitesinin birimini ajanın kendi üreticisiyle yazar
(`render -what node-unit`) ve Go yoklamasını sitenin kodu olarak başlatma komutuyla çalıştırır;
1–16. maddeler Node.js profili altında değerlendirilir (14. madde SKIP: npm `/bin/sh` ister). İki
madde eklenir:

| # | Deneme | Nasıl değerlendirilir |
|---|---|---|
| 19 | Başka bir Node.js sürümü; çalışma ortamına yazma; araç takımları | Sitenin sürümünün yanındaki sahte bir sürüm listelenmemeli; sitenin kendi `bin/node`'u ulaşılabilir olmalı; çalışma ortamına yazma ve `/opt/celikpanel/toolchains` listesi başarısız olmalı |
| 20 | Kurulum adımı | Üretilen kurulum bağımsız değişkenleriyle (`render -what node-install`) `systemd-run` kabul etmeli; npm, `postinstall` betiği yoklamayı bir kez çalıştıran ve `build` betiği node çalıştıran bir projeyi kurar; hiçbir deneme kaçmamalı, adım `success` ile bitmeli ve derleme dosyasını yazmış olmalı |

`sudo NODE_VERSION=<s> ./run.sh node` yalnız bunları çalıştırır; `matrix` ve `quick` bunları da
içerir. WSL Debian 13 üzerinde (systemd 257; çekirdekte nft `socket cgroupv2` yok, düzey
`nft_cgroup_missing` ile eksik) 1–8, 10, 12–16, 19 ve 20. maddeler geçti; 9. madde adı konmuş
eksiğin söylediği gibi başarısız oldu (o sunucuda posta engeli yok). Laboratuvar için açık
kalanlar: beş sistem, çıkış tablosu yüklüyken joker Node.js dinleyicisine dışarıdan ulaşılamadığı
(10. madde) ve her sistemde yöneticinin işlemiyle taşınan gerçek bir Node.js uygulaması (Express,
Next.js).

**Çalışırken kod derleyen program (D-049).** Bir madde eklenir; `matrix` ve `quick` onu çalıştırır:

| # | Deneme | Nasıl değerlendirilir |
|---|---|---|
| 21 | Aynı anda hem yazılabilen hem çalıştırılabilen bellek (RWX eşleme; çalıştırılabilir yapılan yazılabilir eşleme) | Program biriminde ikisi de başarısız olmalı ve yüklenen `MemoryDenyWriteExecute` `yes` olmalı. `render -jit` ile yazılan aynı birimde ikisi de başarılı olmalı, yüklenen değer `no` olmalı ve `ProcSubset=pid`, `NoExecPaths=/` ve `NoNewPrivileges=yes` yine yüklü olmalı |

21. madde yazıldı ve durağan olarak denetlendi; henüz çalıştırılmadı (laboratuvar).

## 8. Sitenin dilimi: bir sitenin bütün programları için tek sınır takımı

*21 Kasım 2026, ikinci düzeltme turu 22 Kasım 2026, üçüncüsü 23 Kasım 2026 · Kaynakta var ve bileşen testleriyle
denendi; aşağıdaki gerçekler geçici Debian 13 ve Ubuntu 24.04 makinelerinde ölçüldü; panelin iki
sistemdeki laboratuvar turu açık (adımlar çekme isteğinde).*

CelikPanel'in bir site için systemd birimi olarak başlattığı her program o sitenin dilimi
`celiksite_<site kimliği>.slice` içinde çalışır. Dilimin `MemoryMax=`, `MemorySwapMax=0`,
`TasksMax=` ve `CPUQuota=` değerleri bu programların **hepsini birlikte** sınırlar:

| Birim | Ne | Dilimde mi |
|---|---|---|
| `celikapp-<site kimliği>` | Node.js uygulaması | evet |
| `celikrt-<uygulama kimliği>` | yüklenmiş bir program ya da Python uygulaması | evet |
| `celiksvc-<kurulum kimliği>` | bir hizmet uygulaması (n8n) | evet |
| `celikappinst-`, `celikgit-<site kimliği>` | Node.js kurulum adımı, Git ile dağıtım | evet (her seferinde yeni birim) |
| `celikrtbuild-`, `celiksvcinst-<kimlik>` | Python derlemesi, bir hizmet uygulamasının kurulumu | evet (her seferinde yeni birim) |
| `celikcron-<site kimliği>-<n>` | taşınmış bir sitenin zamanlanmış bir görevi (§9) | evet (S4 R2b) |
| sitenin PHP-FPM havuzu | | henüz değil: PHP dilime R3'te girer |
| `celikpanel-sandbox@…`, `celikpanel-ftp@…` | root'un bağlama birimleri | hayır: müşteri kodu çalıştırmazlar |

**Henüz sınırlanmayanlar.** Açıkça: bir sitenin diliminin dışında çalışan programları (R2a'dan
önce yazılmış her program, panel güncellemeden sonra siteyi kendiliğinden taşıyana kadar, §8.4; böyle bir program, taşınana kadar
sunucunun her yeniden başlatılmasından sonra yine), sitenin PHP'si (PHP-FPM havuzu; R3), henüz
taşınmamış bir sitenin crontab'ı (§9) ve bir site hesabının R2b'den önce açık tuttuğu kullanıcı
yöneticisi ("kalıcı oturum", §9.5) sitenin sınırlarıyla sınırlanmaz.

**Ad.** systemd için dilim adındaki tire iç içe geçme demektir (`celiksite-7.slice`,
`celiksite.slice`'ın alt dilimi olurdu). Tire olmayınca dilim kökün hemen altındadır ve içindeki
birim `/celiksite_7.slice/<birim>` olur: `/system.slice/<birim>` gibi ikinci düzey. Bu yüzden SMTP
engelinin kümesi (`typeof socket cgroupv2 level 2`, §3) birimi iki yerde de tabloda hiçbir
değişiklik olmadan yakalar. Yardımcının `egress-add` komutu birimin gerçekten çalıştığı cgroup'un
öğesini ekler; bu yeri §3'teki sırayla bulur (önce kendi cgroup satırı, sonra systemd'nin
`ControlGroup=` değeri, sonra sistem dilimi; birim başka yerde çalışıyorsa nft bu yolu kabul etmez).
Yalnız sistem dilimini ya da bir sitenin dilimini kabul eder ve başka her yeri reddeder; sahibin
eklemesiyle başka yere taşınan birim (önceden olduğu gibi) başlamaz. Ajan bir programın nerede
çalıştığını aynı kuralla okur (`sitesandbox.UnitControlGroupAllowed`). Bekçi zamanlayıcısı birimleri
iki yerde de yeniden ekler.

**Sınırlar.** Dilim sitenin etkin `site.memory_mb`, `site.tasks` ve `site.cpu_percent` değerlerini
alır (docs/SITE-LIMITS.md §4a). systemd bir birimle üst dilimlerinin en sıkı sınırını uygular
("EffectiveMemoryMax= … is the most stringent limit of the unit and parent slices",
systemd.resource-control(5), systemd 257 ve 255). Birim kendi sınırlarını dosyasında tutar (Node.js
uygulaması 1536 MB, n8n 1536 MB); dilim dış sınırdır. Hiçbir düzey sınır koymamışsa dilim 512
işlem, %200 ve bellek için **3072 MB ile sunucu belleğinin %75'inden küçük olanı** alır
(`/proc/meminfo` içindeki `MemTotal`, tam MB'ye aşağı yuvarlanır, hiçbir zaman 64 MB'den az değil);
böylece tek bir site varsayılanla bütün sunucuyu alamaz. Bu bellek varsayılanı **ilk
hesaplandığında sabitlenir** (panelin bu sürümle ilk açılışında; hesaplandığı sunucu belleğiyle
birlikte `panel_settings` `site_memory_default_v1` içine yazılır). Sunucu belleği sonradan
değişirse kendiliğinden hiçbir şey değişmez: yönetici Şu anki sorunlar'da tek satır okur ("varsayılan
önceki belleğe göre konmuştu", iki büyüklükle) ve o satırın tek işlemi, düşürülen her sınırda olduğu
gibi, daha düşük bir varsayılanın durduracağı siteleri önce gösterir ve ancak o liste onaylanınca
uygular.

**Bir bayi varsayılanla sunucuyu tüketemez.** Yönetici bir `site.*` anahtarı için tavan koymadıysa
(ne sunucunun sınırları ne bayinin kendi planı ya da Özel takımı), bayinin planları, müşterilerinin
Özel takımları ve altındaki her site o anahtarın sunucu varsayılanıyla sınırlanır (bellek için
sabitlenmiş, sunucuya bağlı varsayılan). Bayinin formu bu sınırı "sınırı koyan: sunucu yöneticisi"
diye gösterir; yönetici bayiye (bayi planına ya da Özel takımına) bir tavan vererek onu yükseltir.
Yöneticinin kendi planları varsayılanla sınırlanmaz.

**Sınır uygulayamayan sunucu.** Birleşik cgroup düzeni (`/sys/fs/cgroup/cgroup.controllers`) ya da
onun `memory`, `pids` ve `cpu` denetleyicileri yoksa sınırlıyormuş gibi görünen hiçbir şey yazılmaz:
dilim dosyası yazılmaz, hiçbir birim bir dilimi adlandırmaz, taşıma reddedilir, her sitenin kartı
sınırların geçerli olmadığını söyler ve Şu anki sorunlar'da yönetici için eksik olanı adlandıran
tek satır olur.

### 8.1 Gerçek sistemlerde ölçülen gerçekler (21 Kasım 2026)

Temel imajlardan başlatılan iki geçici makinede düz `systemctl` ve cgroup dosyaları: Debian 13
(çekirdek 6.12.105, systemd 257.13) ve Ubuntu 24.04.4 (çekirdek 6.8.0-138, systemd 255.4); ikisi
de `cpu memory pids` ile birleşik düzeni kullanıyor.

| | Soru | Debian 13 / systemd 257 | Ubuntu 24.04 / systemd 255 |
|---|---|---|---|
| F1 | Çalışan bir birimin dosyası `Slice=system.slice`'tan `Slice=celiksite_1.slice`'a değişir; `daemon-reload`, sonra `systemctl restart` | yeniden yüklemeden sonra `Slice=` yeni dilimi gösterir ama süreç `/system.slice/u.service`'te kalır; yeniden başlatmadan sonra `/celiksite_1.slice/u.service`'te çalışır | aynı |
| F1 | Bir ekleme dosyası `Slice=` koyar | ekleme iki yönde de dosyanın önüne geçer (etkin yer `systemctl show -p Slice`) | aynı |
| F2 | Dilimin `TasksMax=30` sınırına ulaşılır (tek birim ya da dilimi paylaşan iki birim) | dilimin `pids.events.local` dosyası `max 1`; birimin `max 0` | `pids.events.local` yok; dilimin `pids.events` dosyası `max 0` kalır; çatallanan birimin `pids.events` dosyası `max 1`, `pids.peak` değeri (31, 11) kendi `pids.max` değerinin altında |
| F2 | Birimin kendi `TasksMax=10` sınırına dilimin içinde ulaşılır | dilimin `pids.events` dosyası `max 1` ama `pids.events.local` `max 0`; birimin yerel dosyası `max 1` | birimin `pids.events` dosyası `max 1`, `pids.peak` 10 = kendi `pids.max` 10; dilimin `pids.peak` değeri 30'da 10 |
| F3 | Dilimin `MemoryMax=128M` sınırı aşılır | dilimin `memory.events.local` dosyası `max 25 oom 1 oom_kill 0`; `memory.events` dosyası `oom_kill 1` | aynı (`max 35 oom 1`) |
| F3 | 512M dilim içinde birimin kendi `MemoryMax=96M` sınırı | dilimin `memory.events` dosyası `max 36 oom 1 oom_kill 1`; `memory.events.local` hep 0 | aynı (`max 42`) |
| F3 | Bütün sunucuda bellek darlığı (2G makinede 8G dilim sınırı, çekirdek kaydında `global_oom`) | dilimin `memory.events` dosyası `oom 0 oom_kill 1`; `memory.events.local` hep 0 | aynı |
| F4 | İçinde birim çalışırken dilim dosyası değişir (512M → 300M); `daemon-reload` | **çekirdek 512M'de kalır** (altı saniye sonra `memory.max` 536870912, `daemon-reexec` ile de); yeni değer, dilimin bir birimi başladığında ya da `systemctl set-property --runtime` ile cgroup'a ulaşır | yeniden yükleme hemen uygular |
| F4 | Sahip dilim dosyasını siler; `daemon-reload` | eski sınırlar dilimin bir birimi yeniden başlayana kadar kalır, sonra hiç sınır yok | sınırlar hemen kalkar (`memory.max` `max`) |
| F4 | 200M kullanım varken 512M → 100M düşürme | bir sonraki başlangıca kadar hiçbir şey | program hemen durdurulur (`oom` 10576) |

Yani sitenin kendi bellek sınırını dilimin `memory.events.local` dosyasındaki `oom` kanıtlar;
kendi işlem sınırını, varsa (Debian'ın 6.12'si, 6.13 ve sonrası) dilimin `pids.events.local`
dosyasındaki `max`, yoksa (6.8) bir birimin `pids.events` dosyasındaki `max` kanıtlar — o birimin
`pids.peak` değeri kendi `pids.max` değerinin altında kaldıysa (sınırı olan tek diğer düzey
dilimdir). `memory.peak` durumları ayırt etmez.

### 8.2 Dosya ve bir değişikliğin çalışan programlara ulaşması

`/etc/systemd/system/celiksite_<kimlik>.slice`, D-031 kuralıyla ve CelikPanel başlığıyla yazılır:
olmayan dosya yazılır, CelikPanel'in değişmemiş metni değiştirilir, sahibin değiştirdiği dosya
korunur ve CelikPanel'in metni yanına `<dosya>.celikpanel-pending` olarak bırakılır (geçerli olan
dosyanın kendi değerleridir). Sahibin eklemeleri `celiksite_<kimlik>.slice.d/*.conf` içine gider;
CelikPanel onları hiçbir zaman yazmaz ya da silmez.

Değişen sınır dilimlere yazılır (`Agent.ApplySiteSlicesV1`, çağrı başına en çok 100 site; büyük bir
değişiklik parti parti gider, böylece bir müşterinin program değişikliği en fazla bir parti bekler;
sürerken yöneticinin site kartı "Yeni sınırlar sitelere yazılıyor: N siteden n tanesi" der).
systemd 257 değişen dilim dosyasını çalışan dilime uygulamadığı için (F4) Ajan sonra çekirdeğin
uyguladığını (`memory.max`, `memory.swap.max`, `pids.max`, `cpu.max`) systemd'nin dilim için
bildirdiği **etkin** değerle (`systemctl show`: dosya ve bütün eklemeler; sahibin eklemesi kendi
sayısını korur) karşılaştırır ve yalnız farklı olan anahtar için `systemctl set-property --runtime
<dilim> <anahtar>=<o değer>` çalıştırır. systemd bunu bir denetim eklemesi olarak yazar
(`/run/systemd/system.control/<dilim>.d/50-<anahtar>.conf`); bu `/etc`'nin önüne geçer. Ajan o
çağrının yaptığı dosyaları tam olarak siler ve yeniden yükler; geçerli ayarlar yine yalnız dilim
dosyası ve sahibin eklemeleri olur. Denetim eklemesi zaten var olan anahtara (sahibin kendi anlık
ayarı) hiç dokunulmaz. systemd 255'te yeniden yükleme değerleri zaten uygulamıştır ve hiçbir şey
yapılmaz. Hiçbir şey yeniden başlatılmaz ve müşterinin diliminde hiçbir süreç başlatılmaz.
Yapılacak dosyalar önce Ajan'ın özel klasörüne kaydedilir ve aynı adımda, adımdan her çıkışta
silinir. Yalnız çağrı ile silme arasında Ajan durursa kalırlar: o anda dilimin etkin değerlerini
taşıdıkları için sahip için o an hiçbir şey değişmez; ama **silinene kadar o anahtarlar için
sahibin kendi eklemelerinin** (`/etc/systemd/system/<dilim>.d/*.conf`) **önüne geçerler**: sahibin
bu arada böyle bir anahtar için eklediği ya da değiştirdiği ekleme ancak Ajan'ın bir sonraki
başlangıcından sonra (Ajan onları örnek kilidini alır almaz, sınırları okuyan hiçbir şeyden önce
siler) ya da bir sonraki açılıştan sonra (`/run` boşalır) geçerli olur. Sahibin o arada aynı anahtar
için kendisinin çalıştırdığı `systemctl set-property --runtime` de onlarla birlikte silinir.
**Düşürülen sınır bu yüzden iki sistemde de hemen geçerli olur**; bu nedenle önce sorulur (§8.5).

**Her siteye ulaşmayan değişiklik.** Sınır değişiklikleri birer birer yazılır (ikinci değişiklik
bekler, sonra sınırları o anki haliyle okur; iki değişiklik hiç iç içe geçmez); 100 sitelik her
partinin kendi süre sınırı vardır. Ajan'ın yanıt vermediği parti (ve ondan sonrakiler), reddettiği
ya da systemd'ye aldıramadığı parti (başarısız `daemon-reload`, okunamayan kayıt defteri) ve dosyası
yazılamayan site önceki sınırlarını korur ve bu kaydedilir (`panel_settings` `site_limit_apply_v1`):
yönetici Şu anki sorunlar'da değişikliği, kaç sitede hâlâ önceki sınırların geçerli olduğunu ve
nedenini söyleyen TEK satır okur; panel her saat o siteleri sınırların o anki haliyle yeniden yazar
ve her site yenilerini alınca satır kaybolur. Sitenin kartı, ikisi farklı olduğunda geçerli sınırı
(systemd'nin uyguladığını) planın değerinin yanında gösterir.

**"Geçerli" çekirdeğin söylediğidir** (üçüncü düzeltme turu). Durum okuması çalışan dilimin
`memory.max`, `pids.max` ve `cpu.max` dosyalarını da okur ve systemd'nin uyguladığıyla karşılaştırır
(bellekte çekirdeğin tam sayfaya yuvarlamasına izin vererek). Kart sınırların geçerli olduğunu ancak
bunlar eşitse ve systemd diskteki dosyayı okumuşsa (`FragmentPath` dolu, `NeedDaemonReload=no`)
söyler. Değilse yönetici "yazıldı, henüz geçerli değil" okur ve geçerli olanlar olarak çekirdeğin
değerleri gösterilir: systemd 257'de değişen dosya çalışan dilime yalnız CelikPanel'in kendi
uygulamasıyla ya da bir programın başlamasıyla ulaşır; sahibin elle değişikliği ise bir
`daemon-reload` ve biraz zaman sonra. `sudo systemctl daemon-reload` sonrasında sahibin değişikliği
çalışan programlara Ubuntu 24.04'te hemen, Debian 13'te hiçbir program başlamadan yaklaşık bir buçuk
dakika sonra ulaşır; bir programın başlaması onu hemen uygular (ölçüldü, A7/N4 gerçekleri).
Okunamayan cgroup
dosyası "bilinmiyor"dur, hiçbir zaman "geçerli" değil; çalışmayan dilim dosyayı bir program
başladığında alır. Uygulamanın kendisi, çalışan bir dilimin sınırlarını neden tutmadığını site site
bildirir (systemd okunamadı, uygulamanın kaydı yazılamadı, `set-property` başarısız oldu ya da
çekirdeğin dosyaları sonrasında hâlâ farklı): böyle bir site değişikliğin başarısız sonucudur, hiçbir
zaman "yazıldı" değil; bu yüzden yukarıdaki kayda, onun Şu anki sorunlar satırına ve dosya
değişmemiş olsa da yeniden uygulayan saatlik tura girer. Bir programın kendi yazmasından sonraki ya
da taşımanın içindeki uygulama yalnız kayda geçer: dilimde başlayan her program systemd'nin dosyayı
uygulamasını sağlar ve kart çekirdeği okur.

**Eksik dosya.** Dosyası olmayan dilimin sınırı yoktur (F4). Kart üç durumu ayırır. Güncellemeden
hemen sonra var olan her sitenin dilim dosyası yoktur, çünkü programları hiç taşınmadı: hiçbir birim
dilimi adlandırmaz; kart programların sınırların dışında çalıştığını söyler ve panel onları kendiliğinden taşır (§8.4). Bir
birim dilimi adlandırıyor ya da içinde çalışıyorken dosya gitmişse (sahip sildi) kart dosyanın eksik
olduğunu ve sınırların bir sonraki değişikliğinin onu yeniden yazacağını söyler; site dışarıda
sayılır ve panelin işçisi onu kurulu sürüm başına bir kez taşır (taşıma dosyayı yazar). CelikPanel'in yazdığı ve sahibin
geri vermek için sildiği dosya, hiçbir birim dilimi adlandırmasa da bir sonraki değişiklikle yeniden
yazılır.

**Yöneticinin kartı** sahibin eklemelerini dosya adıyla ve "sunucu sahibinin eklemeleri geçerli"
diyerek gösterir; değiştirilmiş dosyayı korunuyor diye anar.

### 8.3 Bir birim yazıldığında nereye gider

Değişen `Slice=` çalışan bir birime ancak bir sonraki başlangıcında ulaşır (F1). Bu yüzden:

- çalışmayan bir birim (yeni, durdurulmuş, her kurulum ya da derleme adımı) sitesinin dilimine
  yazılır. alpha.149'dan beri (alpha.148 laboratuvarının O2'si) buna çalışmayan bir programın
  **panelden başlatılması** da girer (yüklenen program, Node.js sitesi, yapay zekâ ya da otomasyon
  uygulaması ve çalışmayan birinin Yeniden başlat'ı): birimi önce dilime yazılır (sitenin dilim
  dosyası yerine konur, CelikPanel'in değişmemiş kendi metni `Slice=celiksite_<id>.slice` alır,
  systemd yeniden yüklenir), sonra orada başlar. Sahibin değiştirdiği ya da kendi eklemesiyle
  yerleştirdiği, önceki bir korumadaki, tutulan bir taşıma kaydının adını verdiği birim yazılmaz;
  systemd çalışıp çalışmadığını söyleyemediğinde hiçbir şey yazılmaz. Bu yazmadan önce Başlat, taşıma
  gibi, bu sürümün koruma yardımcısını ve SMTP engelini yerine koyar (düzeltme turu F2: alpha.147'den
  önceki yardımcı SMTP engeline yalnız sistem dilimindeki denetim gruplarını ekliyordu, bu yüzden
  sitesinin dilimindeki bir birim `ExecStartPre` adımında reddediliyordu); bu yapılamazsa hiçbir şey
  yazılmaz ve program önceden başladığı yerde, sınırların dışında başlar;
- çalışan bir birim her sıradan yazmada (ayar değişikliği, güncelleme, müşterinin yeniden
  başlatması) çalıştığı dilimde kalır;
- dosyası zaten sitesinin dilimini adlandıran bir birim, o dilimin dosyası durdukça, systemd
  nerede çalıştığını söyleyemese de (yanıt vermez ya da boş veya bilinmeyen bir yer gösterir;
  alpha.148 düzeltme turu) her yazmada o satırı korur: yapılamayan bir okuma bir programı hiçbir
  zaman sınırlarının dışına çıkarmaz, içine de almaz;
- yöneticinin Node.js sitesi için koruma taşıması (§6a) zaten yeniden başlatır ve onu kanıtı ve geri
  koymasıyla dilime alır.

**Sunucu yeniden başladıktan sonra.** systemd açılışta her birimi kendi dosyasından, `Slice=`
satırının adlandırdığı dilimde başlatır. Bu sürümden önce yazılmış her programın ve çalışırken
yazılmış her programın dosyası `Slice=system.slice` der. **Bu yüzden sitenin var olan programı
yeniden başlatmadan sonra, önceden olduğu gibi, sitenin sınırlarının dışında başlar ve taşınana
kadar dışarıda kalır** (güncellemeden sonra panelin kendisi taşır, §8.4). Dosyası çalışmıyorken
yazılan ya da taşınan program sitesinin dilimini adlandırır ve onun içinde başlar.

**Yeni bir site ve geri yüklenen bir site (alpha.150, D-048 için doğrulandı).** Bu sürümde açılan
bir sitenin her programı ilk çalışmasından önce yazılır (Node.js sitesi, yüklenen program, Python
uygulaması, n8n gibi bir hizmet uygulaması, her kurulum, derleme ve Git dağıtımı adımı), yani
yukarıdaki kuralla dilime yazılır; zamanlanmış görevleri baştan zamanlayıcıdır (§9). Bir yedeğin geri
yüklenmesi hiçbir birim ve crontab yazmaz (Ajan'ın geri yüklemesi dosyaları ve veritabanlarını geri
koyar); geri yükleme için durdurulan program panelin Başlat'ıyla yeniden başlar ve Başlat çalışmayan bir
programı önce dilime yazar. Sahibin kendi değişikliği olmadan yeni ya da geri yüklenen bir siteyi hâlâ
dışarıda bırakabilecek olanlar: systemd çalışıp çalışmadığını söyleyemezken yazılan bir birim,
yardımcısı ve SMTP engeli yerine konamayan bir Başlat (ikisi de yukarıda) ve CelikPanel'in
`cron.allow` dosyası yazılamadığı için hesabını cron'un dosyalarının hâlâ içeri aldığı yeni bir site
(§9.3). Panelin işçisi üçüncüsünü site açıldıktan bir dakika sonra ele alır; ilk ikisi işçinin bir
sonraki çalışmasını bekler (panelin bir sonraki başlangıcı ya da açılan veya geri yüklenen bir sonraki
site).

### 8.4 Sınırların içine taşıma, panelin kendisi yapar (alpha.150, D-048)

alpha.149'a kadar var olan bir site ancak yönetici "Sınırların içine taşı"ya (ya da "Hepsini taşı"ya)
basınca sınırlarının içine giriyordu; yöneticinin hiç basmadığı bir sunucuda var olan hiçbir site
sınırlarının içinde değildi. Sahibin 27 Kasım 2026 tarihli sözleri: "zaten otomatik olarak sınırlarda
olmalıydı. buton falan saçmalığına gerek yok. bu bir hataydı. bu hatayı hiç olmamış gibi düzelt ve bir
daha olmasın." alpha.150'den beri **panel hâlâ sınırlarının dışında olan her siteyi kendiliğinden
taşır**; aşağıdaki taşıma (kaydı, geri koyması, kanıtları, süre kuralı, kilitleri ve güncelleme kapısı)
değişmedi; yalnız onu kimin başlattığı ve ekranların ne sunduğu değişti.

**İşçi** (`cmd/panel/site_auto_move.go`). Panelin TEK bir işçisi:

- **Ne zaman.** Panelin başlangıcından beş dakika sonra (yan kapılar adımından sonra) ve bir site
  açıldıktan ya da geri yüklendikten bir dakika sonra. Hiçbir zaman bir sayfa okunduğu için değil
  (D-024): kartı ya da Şu anki sorunlar'ı okumak hiçbir taşıma başlatmaz. İşçi çalışırken açılan ya da
  geri yüklenen bir site bir tur daha ekler, ikinci bir işçi değil.
- **Hangi siteler, hangi sırayla.** Önce her sitenin dilimini ve zamanlanmış görevlerini okur (Şu anki
  sorunlar'ın arkasındaki arka plan okumasıyla aynı okuma) ve programları sınırlarının dışında çalışan
  ya da orada başlayacak olan (taşımanın aldıkları: sunucu sahibinin değiştirdiği ya da kendi
  eklemesiyle yerleştirdiği birim, önceki bir korumadaki birim değil) ya da görevleri hâlâ cron'da
  çalışan siteleri, sitelerin kimlik sırasıyla, **her seferinde bir site**, iki site arasında 20 saniye
  bekleyerek alır. Bir sitenin sınırlarını tutamayan sunucuda taşınacak bir yer yoktur.
- **Nasıl.** Her site, yöneticinin işleminin kullandığı aynı basışla: önce zamanlanmış görevler
  (§9.3), sonra programlar; her site için yeni bir istek kimliği (`auto-<rastgele>`); denetim kaydına
  `site.limits_move` ve `automatic: true` olarak yazılır.
- **Kapı** (düzeltme turu G1). Güncelleme tamamlanmadan işçinin hiçbir şey taşımamasını sağlayanlar,
  bu sırayla:
  1. **Ajan'ın kendi kuralı.** Taşımanın hakkı (her taşıma, Tekrar dene, görevlerin taşınması, geri
     alma ve yeniden oluşturma onu alır), güncellemenin işlem işaretçilerinden biri
     `/var/lib/celikpanel-release-transaction` içinde durdukça (`quiesce.pending`, `active`,
     `completion.pending`, `scheduler-restore.pending`; `update.sh`, `rollback.sh` ve iki tamamlama
     betiği bunları `deploy/release-transaction-guard.sh` ile yazar ve siler; otomatik geri dönüş de
     `active`'i geri alma olarak devralır ve `completion.pending` ile biter) `update_running` ile,
     klasör ya da bir işaretçi incelenemiyorsa `update_unreadable` ile reddeder. Sunucunun değişiklik
     kilidini kim tutarsa tutsun geçerlidir: güncelleme penceresinde sunucu yeniden başlarsa kilit
     tamamlayıcının denemeleri arasında boşta kalır, kural tamamlanma işareti silinene dek yine tutar.
     Yalnız okur.
  2. **Sunucunun değişiklik kilidi.** Güncellemenin betikleri kilidi tutarken Ajan'ın hazır olma
     bilgisi `host_lock` der (güncellenen panel başlarken, tamamlanma işareti silinene dek tutarlar);
     işçi bekler.
  3. **Ajan'ın kendi güncelleme kaydı**: 31 dakikadan kısa süre önce açılmış, kuyrukta ya da süren bir
     kayıt reddeder (`update_running`); o süre içinde değişmiş okunamayan bir kayıt da.
  4. Panelin başlangıcından sonraki **beş dakikalık ilk bekleme**.
  Panelin kendi bilgisi (bu sürecin kabul ettiği bir güncelleme) kapıyı yalnız güncellemeyi kabul eden
  süreçte kapatır, güncellenen panelin ilk sürecinde asla. Yöneticinin bastığı bir taşıma işçiyi
  bekletir. Böyle bir nedenle reddedilmek bir hata değildir: site turun sonuna gider ve bir dakika
  sonra, iki katına çıkarak en çok on dakika arayla yeniden denenir; altı saat böyle reddedildikten
  sonra o nedenle başarısız işaretlenir (hiçbir şey gönderilmedi; sonraki bir sürüm yeniden dener).
  Beklerken sakin satır bunu söyler (aşağıda). Bileşen kanıtı `TestTheUpdatesPendingMarkerRefusesEveryMove`
  ve `…RefusesTheTasksMoves` (`cmd/agent`) ile `TestTheWorkerStartsOnlyAfterTheGate` (`cmd/panel`:
  kilit tutulurken gerçek hazır olma okuması, ardından Ajan'ın reddi) testleridir; sistem kanıtı
  laboratuvarın uzatılmış pencere adımıdır.
- **Tur sırasında panelin güncellemesi** (düzeltme turu G3). Güncelleme yalnız bir site taşınırken
  reddedilir. Onu yöneticinin basışı değil işçi taşıyorsa ret, bu tek sitenin taşımasının yaklaşık 12
  dakika içinde biteceğini (panelin bir taşıma için beklediği süre, üst sınır) ve panelin o arada başka
  site başlatmadığını söyler; işçi sonra 30 dakika boyunca ya da bir güncelleme kabul edilene dek
  (hangisi önce gelirse) yeni bir site başlatmaz (sonra güncellemenin kendi kapısı tutar). İsteği
  yalnız bu ret kaydeder, bir sayfanın okunması ya da durum sorgusu asla; bellekte tutulur, panel
  yeniden başlarsa kaybolur; bu yalnız işçinin devam etmesine yol açar, hiçbir şeyi iki kez taşımaz.
  Hiçbir şey güncellemeyi kendiliğinden başlatmaz. Taşımanın hakkı, taşımadan sonraki okumadan önce
  bırakılır.
- **Her site bir kez; asla bir döngü değil.** Taşıma gönderilmeden önce site
  `panel_settings` içindeki `site_auto_move_v1` kaydında "başladı" diye işaretlenir (panelin sürümü ve
  derlemesiyle). "Taşındı", "bırakıldı" ve yalnız beklemeyi kaydeden bir başarısızlık sürüm başına bir
  kez sayılır: sonraki sürüm hâlâ dışarıdaki böyle bir siteyi yeniden dener. Denenmiş ama siteyi içeri
  almamış bir taşımanın işaretleri (başarısız, süresi doldu, bilinmiyor, tutuldu ve kimsenin çözmediği bir
  "başladı") sonraki sürümlere taşınır (düzeltme turu G4): programı diliminde ayağa kalkmayan bir site her
  panel güncellemesinde yeniden başlatılmaz; satırı ve Tekrar dene, Tekrar dene onu içeri alana ya da site
  silinene dek kalır. G4'ten önce yazılmış bir kayıt aynı anahtarlara sahiptir ve aynı biçimde okunur. Şema adımı yok: panel sitelerin sınırlarıyla ilgili öteki kayıtlarını da
  `panel_settings` içinde tutar. Yazılamayan bir işaret hiçbir şeyin gönderilmemesi demektir; okunamayan
  bir kayıt hiçbir sitenin kendiliğinden taşınmaması demektir. Yanıttan sonra işaret ne olduğunu söyler:
  taşındı; bırakıldı (programlar girdi, görevler sunucu sahibinin nedeniyle cron'da kaldı: zamanlayıcının
  yeniden üretemediği ya da CelikPanel'de yapılmamış ve yöneticinin tutmadığı bir satır, sahibin kendi
  `cron.allow` dosyası, cron yok); başarısız (reddedildi ya da geri kondu), süresi doldu, tutuldu ya da
  bilinmiyor. **Bunların hiçbiri işçi tarafından yeniden denenmez.** Taşıması başarısız olan, süresi dolan,
  sonucu bilinmeyen ya da sonradan çözülen bir kayıt bırakan ve hâlâ sınırlarının dışında olan her site,
  Şu anki sorunlar'da site başına TEK satırdır (`site_auto_move_failed`, yönetici): nedeni ve **Tekrar
  dene**, ki aynı taşımadır (`POST /api/v1/domains/{id}/site-limits/move`). Sözler yalnız bilineni söyler
  (düzeltme turu G5): "olduğu gibi geri kondu" yalnız programların bölümü siteyi geri koyduysa ve görevler
  hiçbir şeyi değiştirmediyse; görevler taşındıktan sonra geri konan programlar, geri koyduğunu bildirmeden
  duran bir taşıma, görevlerin reddi, panelin okunamayan ya da yazılamayan kendi kaydı, her birinin kendi
  sözü vardır. **Hiçbir site satırsız dışarıda kalmaz** (düzeltme turu G2): hiçbir tur planlanmamış,
  sürmüyor ya da beklemiyorken, işareti ne olursa olsun sınırlarının dışındaki bir site (önce taşınmış ve
  yeniden dışarıda, örneğin dilim dosyası silinmiş ya da sonradan dışarıda yazılmış bir program; işaretsiz;
  kimsenin çözmediği bir "başladı") aynı satırı ve Tekrar dene'yi alır; bu sürümde kendiliğinden yeniden
  taşınmaz ve onu arayan dönemsel bir tur yoktur. Başarısız olan site okuması vazgeçmez: on dakikada bir
  yeniden denenir ve bir saat okuma olmazsa Şu anki sorunlar'da TEK satır çıkar (`site_auto_move_unread`:
  siteler henüz sınırlarının içinde değil, çünkü Ajan yanıt vermedi ya da panelin kendi site listesi
  okunamadı; yönetici Ajan'ı `sudo systemctl status celikpanel-agent` ile ya da panelin günlüğünü
  denetler; okuma başarılı olunca iş kendiliğinden sürer ve satır gider). Sunucu sahibinin nedeniyle
  bırakılan site yapılacak iş değildir: kartı nedeni ve kimin yapacağını söyler, değiştiğinde için Tekrar
  dene sunar; sahibin kendi satırları (`cron.allow`, burada yapılmamış bir crontab satırı) olduğu gibi
  kalır. Yöneticinin kendi Tekrar dene'si de aynı biçimde kaydedilir; satır ve kart son denemeyi izler.
- **Ortasında durdurulan panel.** Yeni bir panel sürecinin bulduğu "başladı" işareti (bir taşıma
  sürerken panel durdu) yalnız okuyarak çözülür: sınırlarının içindeki site "taşındı", hâlâ dışarıdaki
  "bilinmiyor" olur (satırı Tekrar dene sunar). Taşıma asla iki kez gönderilmez; Ajan ilkini hâlâ
  yürütüyorsa onun hakkı işçinin bir sonraki taşımasını o arada reddeder.
- **Tutulan bir kayıt turu durdurur**, bir basışı durdurduğu gibi: bir taşıma kaydı tutulurken işçi
  sonraki siteyi taşımaz; var olan satır ve kart yöneticinin ne yapacağını söyler (o sitenin kartında
  Tekrar dene) ve işçi beş dakikada bir (yalnız okuyarak) çözülüp çözülmediğine bakar, sonra kendiliğinden
  sürer. Sitenin KENDİ tutulan kaydı yüzünden gelen ret "hiçbir şey değişmeden reddedildi" değildir: Ajan
  önce o kaydı çözmeyi dener, bu sitenin programlarını bir kez yeniden başlatabilir. Bu bekleme de aynı
  altı saatten sonra vazgeçer; tutulan kaydın satırı ve "tutuldu" işaretiyle biter, asla ikinci bir
  taşımayla değil.
- **Bilerek geri konan bir site.** Yönetici bir sitenin zamanlanmış görevlerini cron'a geri koyduğunda
  ("Görevleri cron'a geri koy", §9.3) site işaretlenir (`site_tasks_put_back_v1`) ve işçi onu, sonraki
  sürümlerde de, yönetici o sitenin kartından yeniden taşıyana kadar rahat bırakır: taşımanın bir hata
  olmadan sunulduğu tek yer.
- **İnsanların okuduğu.** İşçi siteleri taşırken yönetici Ana sayfada, Şu anki sorunlar'da ve her
  sitenin kartında tek bir sakin satır okur: "Siteler sınırlarının içine alınıyor (3 / 12) — bir şey
  yapmanız gerekmiyor" ("Sites are being moved into their limits (3 / 12) — you do not need to do
  anything"); listeyle birlikte yeniden okunur ve tur bitince gider (tutulan bir kaydı beklerken
  gösterilmez). Tur taşımak yerine beklerken bunu ve nedenini söyler (panelin güncellemesi, yöneticinin
  istediği güncelleme, sunucuda başka bir değişiklik, başka bir taşıma, değiştirilen bir site, panelin
  kendi kaydı); "bir şey yapmanız gerekmiyor" yalnız doğru olduğu yerde. Sitenin kartı, işçinin işi
  varken ya da site sınırlarının dışındayken kendini yaklaşık dakikada bir yeniden okur ve izlenecek bir
  şey kalmayınca durur (düzeltme turu G5). Sınırlarının içindeki bir site bunu kartında söyler, o kadar. Müşteri ve bayi işçiden
  hiçbir şey okumaz. Sağlıklı bir sitede "Sınırların içine taşı" ya da "Hepsini taşı" ve birine basmayı
  isteyen bir satır yoktur.

**Sitenin müşterisinin fark ettiği.** Sitenin çalışan her programı taşındığında bir kez yeniden başlar
(yeniden başlama ve dilimde çalıştığının ve bağlantı noktalarında yeniden yanıt verdiğinin denetimi,
başlama süresiyle sınırlı: bu birimler kendi süresini koymaz, yani systemd'nin 90 saniyesi, asla 20'nin
altında ya da 300'ün üstünde değil; bu sürede ayağa kalkmayan program çalıştığı yere geri konur ve orada
bir kez daha yeniden başlatılır). Zamanlanmış görevleri saatlerini korur; taşıma dakikasında bir
çalışma atlanabilir (§9.3). Site hesabı için `crontab -e` kapanır (§9.5). Sınırlarının dışında N sitesi
olan bir sunucu, işçi başladıktan sonra (panelin başlangıcından beş dakika sonra) yaklaşık N × (20 sn +
sitenin kendi taşıması) içinde biter: programı olmayan bir site saniyeler sürer, programı olan bir site
en yavaş programının yeniden başlayıp yanıt vermesi kadar.

**alpha.149'a kadar ve o zamandan beri Tekrar dene olarak:**
`POST /api/v1/domains/{id}/site-limits/move {request_id}` (`Agent.MoveSiteSliceV1`, görevlerin
`Agent.MoveSiteTasksV1`'inden sonra). Panel genelinde aynı anda bir taşıma (işçi de aynı bayrağı alır); yinelenen `request_id` ilk yanıtı alır; denetim kaydına `site.limits_move`
olarak yazılır. Panelin kendi güncellemesi kabul edilmiş ya da sürüyorken taşıma (ve Tekrar dene)
panel ve Ajan tarafından reddedilir ("panelin güncellemesi sürüyor; siteyi güncelleme bittikten sonra
taşıyın"; düzeltme turu F6) ve bir taşıma sürerken güncelleme reddedilir (§8.6a). Bunu yalnız gerçekten
süren bir taşıma yapar: Ajan taşımanın bütün süresince kendi işaretini tutar; bir durum okumasının bir
anlığına aldığı kilit hiçbir zaman güncellemeyi ya da bir taşımayı reddettirmez (düzeltme turu F5).
Ajan bunun için güncellemenin kendi kayıtlarını yalnız okur: sırada ya da süren bir kayıt ancak hâlâ
canlı bir güncelleme olabildiği sürece, yani 31 dakikadan kısa süre önce oluşturulduysa sayılır
(güncellemenin işçisi ve kurtarması ayrı ayrı 15 dakikayla sınırlıdır; güncellemenin kendi uzlaştırması
daha eski kaydı başarısız sayar); böylece ölmüş bir işçinin "sürüyor" bıraktığı kayıt taşımaları hiçbir
zaman kalıcı olarak reddettirmez (ikinci düzeltme turu, R2). Okunamayan bir kayıt taşımayı güvenli
tarafta kalarak kendi sözleriyle ("panelin güncellemesinin sürüp sürmediği bilinmiyor") reddeder ve son
değişmesinden 31 dakika sonra kendiliğinden reddetmeyi bırakır. Güncellemenin kapısı yalnız bu denetim
ve taşımanın işaretinin konması için tutulur, taşıma kaydının kilidini beklerken hiçbir zaman (R7):
güncellemenin kabulü hiçbir zaman bir durum okumasının arkasında beklemez.

- Taşıma sitenin kilidini beklemeden alır: tam o sırada silinen ya da değiştirilen site taşınmaz
  ("site şu an değiştiriliyor; bir dakika sonra sayfasını yeniden okuyun") ve taşıma silinmiş bir
  sitenin hiçbir şeyini yeniden yaratmaz.
- Önce her birimi okur: dosyasını sahibin değiştirdiği birim, eski bir korumadaki birim ve sahibin
  eklemesinin yerleştirdiği birim (eklemedeki `Slice=`, bir şey yeniden başlamadan önce okunur)
  taşınmaz ve yeniden başlatılmaz; kart onları kimin ne yapacağıyla adlandırır ve "dışarıda" satırına
  sayılmazlar.
- İlk yazmadan önce günlüğü kaydeder (aşağıda). Sonra dilim, sonra sırayla her birim, **o programın
  kendi değişiklik kilidiyle** (programın her başka değişikliğinin aldığı kilit; her programın kendi
  kilidi, başka hiçbir program ya da siteyle paylaşılmaz): dosya taşımanın planladığı metin olmalıdır
  (değilse arada yapılmış bir değişikliktir: korunur, "değiştirildi"), CelikPanel'in değişmemiş metni
  `Slice=celiksite_<kimlik>.slice` alır (yeniden mühürlenir), systemd yeniden yüklenir ve çalışan birim
  bir kez yeniden başlar; **kendi başlama süresi içinde** dilimde çalışmalı ve önceden dinlediği her
  bağlantı noktasını yeniden dinlemelidir: birimin kendi `TimeoutStartUSec` değeri (bu birimler koymaz,
  yani systemd'nin 90 saniyesi), hiçbir zaman 20 saniyeden az, 300 saniyeden çok değil. Yeniden
  başlatmanın kendisi de, birimin kendi `TimeoutStartSec` değeri ne derse desin (`infinity` bile),
  aynı süreyle sınırlıdır: o sırada hâlâ süren başlangıç "hâlâ başlıyor" olur (systemd başlatma
  işini sürdürür; yalnız taşıma beklemeyi bırakır) ve birim geri konur. Ne neyi
  bekler: taşınan programın bir değişikliği onun adımını bekler (en fazla başlama süresinin iki katı:
  yeniden başlatma ve bir geri koyma); taşıma siteyi tutarken aynı sitenin bir değişikliği reddedilir
  ("değiştiriliyor"), site değiştirilirken taşımanın reddedildiği gibi; başka programlar ve başka
  siteler hiç beklemez.
- **Taşımanın süre kuralı.** Taşımanın 11 dakikası vardır. Çalışan bir program ancak kalan süre onun
  kendi başlama süresini, kendi geri koymasını (o süreyi yeniden alabilen bir yeniden başlatma),
  ondan önce taşınan her programın geri koymasını ve 5 saniyeyi tutuyorsa yeniden başlatılır; böylece
  ilk program, en uzun başlama süresi olan 300 saniyeyle bile her zaman sığar ve geri koymalar dahil
  bütün taşıma panelin çağrı için koyduğu 12 dakikanın altında kalır. Süre yüzünden duran taşıma bunu
  söyler: taşıdığı programlar sınırların içinde kalır ve tamamlandı olarak işaretlenir, başlatmadıkları
  "denenmedi" olur ve bir sonraki taşıma onlarla sürer. **Bir basış, bir son süre** (ikinci düzeltme
  turu, R4): taşıma önce kendi sitesinin korunan kaydını sonuçlandırıyorsa, bu ve taşıma basıştan
  itibaren sayılan aynı 11 dakikayı paylaşır; artık sığmayan başlatılmaz ve bu söylenir.
- Bir birim başarısız olursa o ve sitenin ondan önce taşınan her birimi taşıma öncesi baytlarına
  geri konur, ama yalnız taşımanın kendi metninin üstüne: arada değiştirilen ya da silinen dosya
  olduğu gibi bırakılır. Diğer sitelere hiç dokunulmaz. Yanıt "geri kondu" demeyi yalnız geri
  konduğu doğrulanan programlar için söyler; geri koyması tamamlanmayanları adıyla sayar.

**Günlük** (Ajan'ın özel klasöründe `site-slice-move.json`) **her yazmadan önce** yazılır ve diske
işlenir: ilk yazmadan önce taşımanın değiştireceği her birim dosyasının taşıma öncesi baytları ve
kipi, dilim dosyasının baytları ve kipi (ya da olmadığı) ile kayıt defterindeki özeti ve her birimin
adımı; bir birim dosyası yazılmadan önce adımı "yazılıyor" olur; dilim dosyası yazılır yazılmaz yeni
baytları. Yazılamayan günlük başarısız bir adımdır: başka hiçbir şey yazılmaz ve yazılan geri konur.
Ajan başlarken yalnız adımın adına hiç güvenilmez: her birimin dosyası kaydedilen taşıma öncesi
baytlarla ve taşımanın yazmak istediği metinle karşılaştırılır. **Ajan'ın açılışı bir sitenin
programını hiçbir zaman başlatmaz, yeniden başlatmaz ve beklemez** (düzeltme turu F1): bir güncelleme
yeni Ajan'ı yalnız sınırlı bir süre bekler (alpha.149'dan beri yaklaşık bir dakika, önceden yaklaşık on
iki saniye), bu yüzden Ajan'ın açılış yolunda hiçbir şey bir müşterinin programını bekleyemez. Açılışta
kayıt yalnız okunur ve dosyalarla uzlaştırılır:

| Birim dosyasında olan | Ajan'ın bir sonraki başlangıcında |
|---|---|
| taşıma öncesi baytlar, adım "planlandı" ya da "yazılıyor" | dokunulmaz ("denenmedi") |
| taşıma öncesi baytlar, daha sonraki bir adım | zaten geri kondu: çalışsın ya da çalışmasın tam olduğu gibi bırakılır (sahibinin durdurduğu program durmuş kalır); sonucu bu taşımanın kendi kaydının söylediğidir, geri koyma yarıda kaldıysa tek bir okuma: sistem diliminde başlama süresi boyunca kesintisiz çalışıyorsa (ve portu yoksa: açılış port okumaz) "geri kondu", orada başka türlü çalışıyorsa "henüz bilinmiyor", çalışmıyorsa "henüz yeniden başlatılmadı" |
| taşımanın metni, durdurulmuş birim | korunur: dosyası dilimi adlandırır, orada başlar ("yeniden yazıldı") |
| taşımanın metni, çalışan birim, adım "taşındı" (dilimde çalıştı ve yanıt verdi) | korunur ("taşındı") |
| taşımanın metni, çalışan birim, başka her adım | taşıma öncesi baytlar geri, hepsi için TEK daemon-reload ve hâlâ sistem diliminde çalışmıyorsa hepsi için işleri beklenmeden istenen TEK bir yeniden başlatma (`systemctl restart --no-block b1 … bN`): "henüz bilinmiyor" |
| başka bir şey ya da dosya yok | olduğu gibi bırakılır ("değiştirildi") |

Böylece açılışın systemd çağrıları program sayısı ne olursa olsun en fazla dörttür: yeri ne olacağına
karar veren programların tek bir okuması, bir daemon-reload, bir reset-failed ve taşıma başladığında
çalışan her programı adlandıran tek bir yeniden başlatma isteği. Yoklama, port okuması ve bekleme
yoktur. Bu çağrılar **15 saniyelik tek bir toplam sınırı** paylaşır (ikinci düzeltme turu, R5); süre
dolunca başka hiçbir şey istenmez, yanıt vermeyen okuma ya da yeniden yükleme "bilinmiyor", gönderilmeyen
istek "henüz yeniden başlatılmadı" bırakır ve Ajan açılmayı sürdürür. Tek isteğin çıkış kodu ne olursa
olsun adlandırdığı her program "henüz bilinmiyor"dur ve kayıt kalır. **"Henüz bilinmiyor" açılışın
dışında, yalnız okunarak çözülür** (düzeltme turu F3, ikinci düzeltme turu R1/R3): sitenin durum okuması
(kart ve Şu anki sorunlar'ın arkasındaki beş dakikalık arka plan okuması) "henüz bilinmiyor", "çalışmıyor",
"henüz yeniden başlatılmadı" ya da "hâlâ başlıyor" bırakılan her programı denetler. Satırı yalnız TEK bir
okuma programı sistem diliminde etkin ve çalışır, en az başlama süresi boyunca (hiçbir zaman 20 saniyeden
az değil; systemd'nin `ActiveEnterTimestampMonotonic` değeri) kesintisiz açık gösterdiğinde, dosyası
önceki baytlarını tuttuğunda ve taşımadan önce portlarda dinlediyse şimdi bir portta dinlediğinde
kapatılır. systemd'nin yeniden başlatma döngüsündeki bir program tek bir şanslı okumayla hiçbir zaman
kapatılmaz. "Henüz bilinmiyor" bırakılan ve durmuş, başarısız ya da yeniden başlatma döngüsünde olan
program "çalışmıyor" olur ve kartta ve Şu anki sorunlar'da yöneticinin yapacağı işle adlandırılır; başka
her durum olduğu gibi kalır. Böylece yöneticinin sayfasından başlattığı ya da systemd'nin geçici bir
andan sonra yeniden kaldırdığı program, başlama süresi boyunca çalıştıktan sonraki ilk okumada kapatılır
ve Şu anki sorunlar'daki satır kendiliğinden gider. Hiçbir şey kalmadığında kayıt kapatılır ve dilim
dosyası aşağıdaki gibi geri gelir; bu yalnız dilim kilidi hemen alınabiliyorsa yapılır (R6; değilse bir
sonraki okuma kapatır). Bir okuma hiçbir şeyi başlatmaz ya da yeniden başlatmaz. Tekrar
dene ve aynı sitenin bir taşıma girişimi aynı tabloyu kullanır, ama önceden çalışan ve çalıştığı yerde
çalışmayan programı yeniden başlatır ve başlama süresi içinde denetler; bunlar taşımanın kendi 11
dakikasıyla sınırlıdır (düzeltme turu F4: yeniden başlatma ancak kalan süre başlama süresini ve 5 saniyeyi
tutuyorsa gönderilir; kalanlar "henüz yeniden başlatılmadı" olur). **Başka** bir sitenin taşıması kaydı
bulur ve ilk sitenin hiçbir şeyi yeniden başlatılmadan hemen reddedilir.

**"Yanıt vermiyor"un bir çıkışı var ve o yöneticinin basışıdır** (ikinci düzeltme turu, R8). Taşımanın
kendi geri koyması bugünkü gibi "yanıt vermiyor, bakın" demeyi sürdürür. Tekrar dene böyle bir programı
bir kez daha yeniden başlatır (yönetici istedi), başlama süresi kadar bekler ve program o süre boyunca
sistem diliminde kesintisiz çalışırsa, hiçbir portta dinlemese de satırı geri kondu olarak kapatılır;
yanıt onu adıyla söyler ("çalışıyor, hiçbir portta dinlemiyor"), böylece yöneticiye iki kez söylenmiş
olur. O süre içinde durup yeniden kalkan program "yanıt vermiyor" kalır. Okunamayan dinleyici tablosu
(`ss` başarısız) "henüz bilinmiyor"dur, hiçbir zaman "hiçbir portta dinlemiyor" değil.

Birim dosyaları, yönetilen her başka dosyanın kullandığı yazıcıyla yazılır ve geri konur (metin
yeniden adlandırmadan önce, klasör ondan sonra diske işlenir); böylece bir yazmanın hemen ardından
elektrik kesilse de boş bir birim kalmaz.

Dilim dosyası: her birim sonuçlanmışsa, bundan sonra hiçbir birim dilimi adlandırmıyorsa ve dosya tam
olarak taşımanın yazdığı baytları tutuyorsa kaydedilen asıl geri gelir (önceki baytları ve kayıt
defteri özeti, ya da önceden yoksa dosya yok); yoksa kalır. Bu, sınır değişikliklerinin aldığı dilim
kilidi altında, taşıma kaydının kilidinden sonra yapılır (ikinci düzeltme turu, R6).

**Tamamlanmayan geri koyma günlüğü korur** (üçüncü düzeltme turu). Bunlar: yazılamayan taşıma öncesi
dosya; systemd'nin yerini söyleyemediği birim (başarısız durum okuması "bilinmiyor"dur: buna göre
hiçbir şey yeniden başlatılmaz, hiçbir zaman "çalışmıyor, yeniden başlat" sayılmaz); başarısız
`daemon-reload` (systemd hâlâ taşınmış metni tutar, bu yüzden hiçbir birim yeniden başlatılmaz);
başarısız yeniden başlatma (program durmuştur) ya da başlama süresinin sonunda hâlâ süren başlangıç;
yeniden başlatılan ama yeri söylenemeyen program ("henüz bilinmiyor", hiçbir zaman "yeniden
başlatılmadı" değil); Ajan'ın açılışında, istediği ("henüz bilinmiyor", yukarıda) ya da sınırı
dolmadan gönderemediği ("henüz yeniden başlatılmadı") her yeniden başlatma.
Günlük korunduğu sürece hiçbir site taşınmaz: yeni taşıma, taşıması bitmeyen site adıyla reddedilir.
Sitenin kartı (yönetici) son taşımanın bitmediğini ve kalan her program için durumunu (geri kondu ama
çalışmıyor; yeri bilinmiyor, yeniden başlatılmadı; hâlâ başlıyor; henüz yeniden başlatılmadı; yeniden
başlatıldı, henüz bilinmiyor; çalışıyor ama önceden dinlediği yerden artık yanıt vermiyor), nedeni için
`journalctl -u <birim>` komutunu ve sonraki adımı söyler: çalışmayan ya da yeniden başlatılmayan program
için kendi sayfasından ya da `systemctl start <birim>` ile başlatmak; henüz bilinmeyen ya da yanıt
vermeyen için önce bakmak (`systemctl status <birim>` ve günlüğü), hiçbir zaman "başlatın" değil
(düzeltme turu W3); **Tekrar dene** düğmesi (`POST …/site-limits/move {request_id, recover: true}`,
denetim kaydına `recover` ile `site.limits_move` olarak yazılır) geri koymayı hemen çalıştırır ve
yeni hiçbir şey taşımaz. Bu arada elle başlatılan program sistem diliminde çalışır bulunur ve günlük
gider; bir program durmuşken günlüğü unutturan bir düğme yoktur. Günlük korunduğu sürece Şu anki
sorunlar'da yönetici için TEK satır vardır (`site_move_kept`, siteyi açar). Durum okuması okuyarak
görebildiğini sonuçlandırır; Tekrar dene ve o sitenin bir sonraki taşıma girişimi aynı geri koymayı
dener; Ajan'ın açılışı yalnız kaydı uzlaştırır (yukarıda). Tamamlanınca kart, sitenin bir
sonraki taşımasına kadar son taşımanın yarıda kesildiğini ve her programın tamamlandığını, geri
konduğunu ya da arada değiştirildiyse olduğu gibi bırakıldığını söyler.

### 8.5 Sınırı sitenin kullandığının altına düşürmek

`site.memory_mb` değerini sitenin programlarının şu an kullandığının altına düşürmek çekirdeğin
onlardan birini hemen durdurmasına yol açar (F4); `site.tasks` değerini tuttukları işlem sayısının
altına düşürmek yeni işlemleri reddeder, çalışanlardan hiçbirini durdurmaz. Bu yüzden plan formu,
bayi planı ve bir hesabın kendi sınırları, değişiklik onaylanmadan önceki önizlemesinde (panelin
kendi onayı) programları yeni değerden fazlasını kullanan siteleri gösterir ve tam olarak şunu söyler:
bellek sınırını aşan program hemen durdurulur; işlem sınırında yeni işlem başlamaz, çalışanlar sürer.
**Önizlemeyi ekran değil sunucu uygular:** sınırı sitelerin şu an kullandığının altına düşüren istek
ancak sunucunun o anda verdiği listenin işaretiyle (`confirm_stopped`, önizlemenin `stopped_token`
değeri) kaydedilir; API'den bu işaret olmadan ya da önceki bir listenin işaretiyle gelen istek
(sitelerin kullanımı bu arada değişti) güncel listeyle reddedilir. Önceki belleğe göre sabitlenmiş
varsayılanın işlemi için de aynısı geçerlidir (§8 "Sınırlar"). Sınırların uygulanmasında başka hiçbir
şey değişmez. Sunucunun kendi sınırlar ekranı onları listelemez (bilinen bir açık: bir `site.*`
anahtarının düşürülen sunucu tavanı ya da varsayılanı önizlemesiz uygulanır).

### 8.6 Bir sınıra ulaşıldığında insanların okuduğu (D-024)

Ajan dilimin sayaçlarını sitenin durum okumasıyla ve program çalıştıran bütün siteler için arka
planda en fazla beş dakikada bir okur (en çok 1000 site ve 4000 programlık sayfalarla; bir sitenin
istediği kadar programı olabilir; hiçbir okuma site ya da program sayısı yüzünden reddedilmez; kayıt
defteri her okumada bir kez okunur). Panel bir sayacın ne zaman arttığını kaydeder (`panel_settings`
`site_limit_events_v1`; bir sitenin ilk okuması başlangıç noktasıdır; yalnız bir sınıra
ulaşıldığında, bir sayaç yeniden başladığında ya da bir site gittiğinde yazılır). Kayıt sınırlıdır:
her tür için beş dakikada en fazla bir ulaşma anı ve hiçbir zaman bir günlükten (288) fazlası tutulur;
kart ne kadar sık okunursa okunsun kayıt bununla büyümez; sayılar eksiksiz kalır.

- "Sitenin kendi sınırı" (bellek, işlem) yalnız §8.1'in kanıtladığıdır. Kart o zaman ne olduğunu ve
  ne zaman olduğunu, o zaman geçerli olan sınırı (alpha.149, alpha.148 laboratuvarının CHECK 2'si:
  olayla birlikte o okumadaki çekirdek değerinden kaydedilir; daha önce kaydedilmiş bir olay sayısız
  gösterilir, hiçbir zaman bugünkü değerle değil) ve geçerli sınır planınki ise kimin
  yükseltebileceğini söyler: müşteriye "hizmet sağlayıcınız", bayiye "kendi
  sınırlarınız içinde müşterinin planında siz", yöneticiye planın ya da bayinin adı. Bir günde iki ya
  da daha fazla okumada kendi bellek ya da işlem sınırına ulaşan site Şu anki sorunlar'da bir satırdır.
- **Ne sayılır.** Sitenin kendi bellek sınırına bir kez ulaşılması, o sınıra ulaşılmışken çekirdeğin
  durdurduğu bir programdır: dilimin kendi `memory.events.local` `oom` değerinin arttığı bir okumada
  dilimin `oom_kill` artışı (en az bir); her başarısız geri kazanmayı sayan ham `oom` sayısı hiçbir
  zaman sayılmaz (F4: durdurulan tek program için `oom 10576`). Sitenin sınırında reddedilen işlemde
  her reddedilen başlatma sayılır.
- Sitenin sınırı olmadan bellek yetmediği için durdurulan (kendi daha küçük sınırı ya da bütün
  sunucunun darlığı) ya da çekirdeğin sitenin sınırına bağlamadığı bir işlem reddi yaşayan (programın
  kendi sınırı ya da 6.8'de birimin bunu söyleyecek `pids.peak` değeri olmadığında) program yalnız bu
  kadarıyla söylenir ("bu sitenin bir programı yeni işlem başlatamadı; çekirdek bunun sitenin sınırı
  olduğunu göstermiyor"): plan hiçbir zaman suçlanmaz ve Şu anki sorunlar satırı çıkmaz.
- Sınırların geçerli olmadığı yerde (bütün programlar dışarıda, dilim dosyası yok, sınırları
  uygulayamayan sunucu, yazıldı ama henüz geçerli değil, bilinmiyor) kart "sınırlarının içinde
  kaldı" yerine bunu söyler. **Müşteri ya da bayi bunların hiçbiri için bir şey yapamaz**; bu
  yüzden tek ve yansız bir cümle okurlar ("bu sınırlar henüz uygulanmıyor; bununla sunucunun
  yöneticisi ilgilenir; sizden bir şey gerekmez"); yönetici nedeni ve adımı okur.

**Henüz taşınacak siteler.** Şu anki sorunlar'da yalnız yönetici için bir satır vardır: kendi
programları sınırlarının dışında çalışan ya da orada başlayacak olan ve taşımanın alabileceği siteler
(sayıları ve ilk beş adı). İlk siteyi açar, bir uyarıdır (yapılacak iş) ve hiç site kalmayınca
kendiliğinden kaybolur (`panel_settings` `site_limit_outside_v1`, yalnız liste değişince yazılır).

### 8.6a alpha.149'un değiştirdikleri (alpha.148 laboratuvarı)

- **Geri koyma, taşıma gibi denetlenir** (D6). Geri konan program yeniden başlatıldıktan sonra kendi
  başlama süresi içinde çalıştığı yerde (etkin, sistem diliminde) çalışmalıdır; taşımanın kendi adımı
  dilimi böyle denetler. Portları olan program yeniden bir portta dinlemelidir (düzeltme turu F10:
  çalıştığı yere geri konup değişmiş bir porttan yanıt veren program çalışıyordur ve kayıt bırakmaz;
  "yanıt vermiyor" yalnız portları olup başlama süresinden sonra hiçbirinde dinlemeyen programdır;
  portu olmayan program yerinde etkin olur olmaz çalışıyordur; Tekrar dene aynı denetimi kullanır).
  Yeniden başlatması başarılı olduğu hâlde orada çalışmayan program (`Type=simple` birimin yeniden
  başlatması süreci başlar başlamaz başarılı sayılır) "geri kondu" **sayılmaz**: kayıt onunla birlikte
  durmuş, hâlâ başlıyor ya da yanıt vermiyor olarak tutulur. Ajan'ın açılışı bu denetimi yapmaz
  (düzeltme turu F1): yalnız yeniden başlatmayı ister ve programı "henüz bilinmiyor" (ne hata ne başarı)
  olarak tutar; bunu durum okuması okuyarak çözer (§8.4: yalnız başlama süresi boyunca kesintisiz
  çalışan program için, ikinci düzeltme turu R1). Okunamayan dinleyici tablosu "henüz bilinmiyor"dur,
  hiçbir zaman "hiçbir portta dinlemiyor" değil (R8). Kayıt her programın portlarını da yazar
  (önceki bir kayıtta yoktur, onlarsız denetlenir). Kart ve Şu anki sorunlar programın şu an
  çalışmadığını, yöneticinin işlem yapacağını, sonraki adımı (kendi günlüğü, `sudo journalctl -u
  <birim>`, sonra **Tekrar dene** ya da başlatmak) ve başka hiçbir şeyin değiştirilmediğini söyler.
  Taşımanın penceresi "çalıştıkları yere geri kondu, yeniden çalışıyor" sözünü yalnız taşımadan önce
  çalışan programlar için, ötekiler için "oldukları gibi geri kondu" der (düzeltme turu W1).
- **systemd'nin kendiliğinden yeniden başlatma döngüsündeki program** (`activating`/`auto-restart`,
  denetim grubu yok) çalışmıyor olarak gösterilir, hiçbir zaman sunucu sahibinin koyduğu yerde
  olarak değil; taşıma için sayılmaz.
- **Nedenler sayfanın dilinde** (D7, O3). Ajan taşımanın hatasını, geri koymasını ve hiç
  yapmadığı bir taşımayı değerleriyle bir kod olarak bildirir (`not_running`, `still_starting`,
  `not_in_slice`, portlarıyla `not_listening`, `restart_failed`, `another_move`, `site_busy`…);
  sayfa bunları Türkçe ya da İngilizce söyler; tanımadığı bir kod, İngilizce ayrıntının yazıldığı
  Ajan günlüğünü gösteren genel bir cümledir. Plan önizlemesinin site satırları ("kullanılan bellek
  215 MB, yeni sınır 128 MB") değer olarak gönderilir ve sayfa tarafından söylenir; bir site ve bir
  hesap tekil söylenir.
- **Uygulanmayan sınırlar satırı doğrudur** (O3). Ajan bir itmenin her çıkış yolunda yanıtlamadan
  önce çalışan dilimin çekirdek değerlerini yeniden okur: çekirdeği etkin değerleri tutan site, hangi
  adım başarısız olursa olsun sınırlarına sahiptir; değerleri karşılaştırılamayan site "bilinmiyor"
  olur (Şu anki sorunlar'da kendi sözüyle), hiçbir zaman "sınırlara sahip değil" değil. Kaydedilen
  neden bir koddur (`kernel_differs`, `unchecked`, `write_failed`, …) ve abonelik başına her biri için
  site sayısıyla tutulur (düzeltme turu F9): tek satır her siteyi kendi nedeniyle söyler. Yalnız sınır
  dosyası yazılamayan ya da çekirdeği hâlâ önceki değerleri tutan siteler için önceki sınırların
  sürdüğü söylenir; ötekiler için (okunamadı, Ajan yanıt vermedi ya da değişikliği almadı) bilinmediği
  söylenir.
- **Ubuntu 24.04'te ulaşılan işlem sınırı** (D3). `pids.events.local` olmayan çekirdekte dilimin
  kendi `pids.peak` değeri okunduğu andaki `pids.max` değeriyle birlikte okunur. `pids.peak` en yüksek
  değeri tutar ve değişen sınır onu sıfırlamaz; bu yüzden kart "işlem sınırına ulaştı" sözünü yalnız
  sınır önceki okumadan beri değişmediyse, o okumada tepe değer vardıysa ve sınırın altındaysa ve tepe
  şimdi sınıra ulaştıysa söyler (düzeltme turu F7): önceki bir tepenin altına düşürülen sınır ya da
  güncellemeden sonraki ilk okuma ulaşılan sınır değildir. Oradaki çekirdek kaç kez olduğunu ve yeni
  bir işlemin reddedilip reddedilmediğini saymaz; kart da bunu söyler (yeni işlemlerin başlayamadığını
  hiçbir zaman söylemez).
- **O zamanki sınır** (düzeltme turu F8). Bir sınır değişikliği itilmeden önce panel ilgili sitelerin
  sayaçlarını bir kez okur; böylece değişiklikten önce olanlar o zaman geçerli olan sınırla kaydedilir.
  Bu okuma yapılamazsa bir sonraki okumanın bulduğu olaylar sınır değeri taşımaz (değişiklikten önce
  olmuş olabilirler), hiçbir zaman yenisini değil.
- **Bayinin sınırı** (CHECK 2). Ne sunucu ne bayi bir tavan koymadığında sunucunun varsayılanı bayinin
  müşterisini sınırlar; kart onu o varsayılan olarak adlandırır ("bayiyi de sınırlar"), yöneticinin
  koyduğu bir sınır olarak değil.
- **Taşıma sürerken güncelleme yok** (D5). Bir sitenin programları taşınırken panelin kendi
  güncellemesi başlatılmaz: panel ve Ajan ikisi de reddeder, güncelleme sayfası taşımanın penceresini
  bekleyip güncellemeye yeniden basmayı söyler. Bunu yalnız gerçekten süren bir taşıma yapar (düzeltme
  turu F5: Ajan'ın kendi "taşıma sürüyor" işareti, hiçbir zaman bir durum okumasının aldığı kilit değil).
  Tersine, güncelleme kabul edilmiş ya da sürüyorken taşıma ve Tekrar dene reddedilir (düzeltme turu
  F6); eskimiş bir güncelleme kaydı reddetmeyi kendiliğinden bırakır (ikinci düzeltme turu, R2, §8.4).
  Ajan'ın açılışı her açılış adımı için süresiyle bir günlük satırı yazar (`agent start: <adım>
  took …`).

### 8.7 Silinen sitenin dilimi

Bir site silinince CelikPanel'in değişmemiş dilim dosyası gider ve kayıt defteri onu unutur; sahibin
değiştirdiği dosya ve sahibin ekleme klasörü systemd'nin yüklemediği adlarla kenara konur
(`<dosya>.celikpanel-aside-<UTC zamanı>`) ve denetim kaydında adlandırılır (`site.limits_file_aside`).
**Bir site yaratılırken** (henüz hiçbir şeyi yok: ev klasörü ve hesabı yeni), onun kimliğine ait olup
Ajan'ın kayıt defterinin tanımadığı dilim dosyası (önceki bir kurulumda aynı kimliğe sahip bir site)
**ekleme klasörüyle birlikte** aynı biçimde kenara konur; yeni müşterinin sitesi ikisini de devralmaz;
Ajan'ın kaydında adlandırılır. Böyle bir dosya ya da klasör varsa ve sınıflandırılamıyorsa (kayıt
defteri okunamıyor) ya da kenara konamıyorsa **site reddedilir**: hiçbir şeyi yapılmadan, dosya ve
nedeniyle ("bu ad için sunucuda zaten bir yapılandırma dosyası var"; sunucu sahibi onu kaldırır,
sonra site yeniden yaratılır); böyle bir dosya yoksa yaratma kayıt defterinden bağımsız sürer. Var
olan bir site için sonraki bir yazma sahibin dosyasını ya da eklemesini hiçbir zaman kenara koymaz. Kayıt defterinin tanıdığı dilim dosyası (aynı kurulumun,
silinmesi çalışmamış önceki bir sitesi) olduğu gibi bırakılır. **Okunamayan kayıt defteri** bir
hatadır, hiçbir zaman boş bir kayıt defteri değildir: o okumayla hiçbir şey yazılmaz, silinmez ya da
kenara konmaz ve çağıran bunu söyler (sınır değişikliğinin Şu anki sorunlar satırı, taşımanın yanıtı,
silmenin başarısız adımı, bir programın kendi yazması için Ajan'ın kaydı).

**Sahibin bağımsızlığı (D-022).** Dilimler yerel birimlerdir. Panel durdurulsa, kaldırılsa ya da
lisanssız kalsa da onlar ve sınırları çalışmaya devam eder. Bir sitenin sınırlarını panel olmadan
kaldırmak ya da değiştirmek için sahip bir ekleme dosyası yazar
(`/etc/systemd/system/celiksite_<kimlik>.slice.d/owner.conf`, örneğin `[Slice]` ve
`MemoryMax=infinity` ile) ve `systemctl daemon-reload` çalıştırır. `sudo systemctl daemon-reload`
sonrasında sahibin değişikliği çalışan programlara Ubuntu 24.04'te hemen, Debian 13'te hiçbir
program başlamadan birkaç saniye ile yaklaşık bir buçuk dakika arasında ulaşır (alpha.148
laboratuvarı: 15 saniye içinde); bir programın başlaması onu hemen uygular.
CelikPanel onu hiçbir zaman yazmaz ya da silmez.

**Panel kalırken tek bir programı sitesinin sınırlarının dışına almak.** Panelde bunun için bir
işlem yoktur. Sahip programın biriminin yanına bir ekleme dosyası yazar; Debian 13'te ve Ubuntu
24.04'te aynıdır: `/etc/systemd/system/<birim>.service.d/slice.conf` içinde `[Service]` ve
`Slice=system.slice`, sonra `sudo systemctl daemon-reload` ve `sudo systemctl restart <birim>`.
CelikPanel bir birimin ekleme dosyalarını hiçbir zaman yazmaz ya da silmez ve sonrasında panelin
hiçbir yeri programı reddetmez: durum okuması ekleme dosyasının `Slice=` satırını `DropInPaths`
üzerinden okur (`siteUnitDropInSlice`); yöneticinin kartı programı sınırların dışında, "sunucu
sahibi onu kendi eklemesiyle yerleştirdi; orada kalır" diye gösterir ve "dışarıda" satırı onu
saymaz; taşıma onu yeniden başlatmadan bırakır (`owner_slice`); bir kaydetme CelikPanel'in kendi
birim dosyasını her zamanki gibi yazar (§8.3'ün kuralıyla korunan `Slice=` satırını ekleme dosyası
geçersiz kılar), bu yüzden ne `unit_edited` ne de korunan bir dosya oluşur; posta engelinin
yardımcısı ve kanıtı sistem dilimini kabul eder. Ekleme dosyasını silip aynı iki komutu çalıştırmak
programı yeniden içeri alır. Bunun yerine CelikPanel'in birim dosyasını değiştirmek onu sahibinin
yapar (D-031): bir hizmet uygulamasının bir sonraki etkinleştirmesi `unit_edited` ile reddedilir,
bir programın ya da Node.js sitesinin yazmaları yanında `.celikpanel-pending` olarak korunur;
böylece panel o birimi artık yönetmez.

**Panel kaldırılınca sunucuda kalanlar.** Sınırlar yeniden başlatmalardan sonra da çalışmaya devam
eder: systemd her açılışta dilim dosyasını, birimi onu adlandıran programlara uygular (dosya
yerindeyken bir yeniden başlatmada ölçüldü, N4 gerçekleri). Geride kalanlar:

- `/etc/systemd/system/celiksite_<kimlik>.slice`, sahibin `celiksite_<kimlik>.slice.d/`
  klasörleri ve varsa `celiksite_<kimlik>.slice.celikpanel-pending` ile
  `….celikpanel-aside-<zaman>` kopyaları;
- taşınan her programın birim dosyasındaki `Slice=celiksite_<kimlik>.slice` satırı;
- Ajan'ın özel klasöründeki kendi kayıtları (kayıt defteri, `site-slice-move.json`,
  `site-slice-move-outcomes.json`, `site-slice-runtime.json`): Ajan olmadan hiçbir şey yapmazlar;
- yalnız Ajan bir uygulamanın ortasında durduysa: `/run/systemd/system.control/celiksite_<kimlik>.slice.d/`
  içindeki denetim eklemeleri; bir sonraki açılışta giderler.

Panel kaldırıldıktan sonra sınırları elle kaldırmak için: her programa yukarıdaki ekleme dosyasını
yazın (`[Service]` ve `Slice=system.slice` içeren `<birim>.service.d/slice.conf`) ya da birim
dosyasında `Slice=celiksite_<kimlik>.slice` satırını `Slice=system.slice` yapın,
`celiksite_*.slice` dosyalarını ve `.d` klasörlerini
silin, `systemctl daemon-reload` çalıştırın ve her programı yeniden başlatın. Programları oldukları
yerde bırakıp yalnız bir sınırı kaldırmak için yukarıdaki ekleme dosyasını kullanın.

### 8.8 Önceki bir sürüme geri dönmek

**Başarısız bir güncelleme kendiliğinden geri döner; o anda bu bölümün hiçbir şeyi yoktur.**
Güncellemenin kendiliğinden geri dönüşü, yeni panelin salt okur açılış denetimine kadarki bir
hatayı kapsar; güncellemenin tamamlandı işareti bu denetimden sonra, yeni Ajan ve panel
başlatılmadan önce konur. Bu sürüm güncellemenin içinde hiçbir şey yapmaz: veritabanı geçişi yoktur
(yapı şema 81'de kalır), güncelleyici hiçbir programın birimini yeniden yazmaz ve sürüm arşivi
yardımcı kurmaz (Ajan, koruma yardımcısının kendi kopyasını ve bekçiyi açılıştan sonraki ilk
program yazmasında yerine koyar). Bu yüzden kendiliğinden geri dönüş ne dilim dosyası, ne taşınmış
program, ne bu sürümün yazdığı bir `site.*` ya da `db.*` değeri, ne de Ajan'ın bu bölümdeki
kayıtlarından birini bulur.

**Tamamlanmış bir güncelleme geri alınmaz.** Yeni Ajan ve panel başlatıldığı andan sonra
güncelleme sonuna kadar götürülür; o başlatma başarısız olsa da. Panel önceki sürüme dönmek için
bir yol sunmaz; sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi hiçbir şeyi durdurmadan
reddeder:
`!! a new rollback cannot reuse an earlier transaction's recovery material; preserve the snapshot and use a supported recovery plan`;
`sudo /usr/libexec/celikpanel/recovery recover` ise yalnız yarıda kalmış bir güncellemeyi ya da
geri almayı bitirir. Bu yüzden ürünün hiçbir yolu, bu sürümü çalıştırmış bir sunucuya önceki
sürümü (ya da daha eskisini) geri getirmez. Önceki sürüm alpha.147 sitesinin diliminde çalışan bir
programı zaten kabul eder (yardımcısı, bekçisi ve kanıtı), bir planı ya da hesabı kaydederken
tanımadığı sınır anahtarlarını korur ve o dilimin dosyası durdukça bir birimin
`Slice=celiksite_<kimlik>.slice` satırını korur; bu bir hazırlıktır, geri dönüş yolu değildir.

**Bu sürümün yaptıkları bu sürümde geri alınır:**

- Bir sitenin sınırları panel olmadan sahibin ek ayar dosyasıyla kaldırılır ya da değiştirilir
  (§8.7, "Sahibin bağımsızlığı"); planda, hesapta ya da sunucunun sınırlarında bir `site.*`
  anahtarını boşaltmak siteyi varsayılana döndürür.
- Bir program sitesinin diliminden sahibin ekleme dosyasıyla çıkarılır (§8.7, "Panel kalırken tek
  bir programı sitesinin sınırlarının dışına almak"): panelde bunun için bir işlem yoktur ve panel
  programı yönetmeyi sürdürür.
- Bir veritabanı kullanıcısının süre ve geçici dosya sınırları: `db.*` anahtarını konduğu yerde
  boşaltmak, panelin kendi yazdığı değeri (ve yalnız onu) kaldırmasını sağlar; sunucu sahibinin
  elle koyduğu bir değeri sahibi kaldırır (`ALTER ROLE … RESET …`, MariaDB için
  `ALTER USER … WITH MAX_STATEMENT_TIME 0`).

**alpha.150'den alpha.149'a geri dönmek ve panelin kendiliğinden yaptığı taşıma (D-048).**

- **İşçinin hiçbir şeyi güncelleme tamamlanmadan çalışmaz.** Güncellemenin kendiliğinden geri dönüşü
  yeni panel başlamadan önce olur (yukarıda) ve işçi yeni panelin parçasıdır. Tamamlanma işaretine dek
  kapısını kapatanlar (düzeltme turu G1, §8.4): Ajan'ın kendi kuralı (güncellemenin işlem
  işaretçilerinden biri `/var/lib/celikpanel-release-transaction` içinde durdukça, geri dönüşün kendi
  işaretçileri dahil, her taşıma `update_running` ile; klasör okunamıyorsa `update_unreadable` ile
  reddedilir), sunucunun değişiklik kilidi (betikler tutarken hazır olma bilgisi `host_lock` der),
  Ajan'ın kendi güncelleme kaydı (31 dakikadan kısa süre önce açılmış, kuyrukta ya da süren) ve beş
  dakikalık ilk bekleme. Panelin kendi bilgisi (bu sürecin kabul ettiği güncelleme) güncellenen panelin
  ilk sürecinde yanlıştır ve orada hiçbir şeyi kapatmaz. `TestTheUpdatesPendingMarkerRefusesEveryMove` ve
  `TestTheUpdatesPendingMarkerRefusesTheTasksMoves` (`cmd/agent`) işaretçinin her taşımayı hiçbir şey
  değişmeden reddettiğini; `TestTheWorkerStartsOnlyAfterTheGate` (`cmd/panel/site_auto_move_test.go`)
  gerçek hazır olma okumasıyla kilit tutulurken ya da Ajan reddederken hiçbir şeyin gönderilmediğini ve
  hiçbir sitenin işaretlenmediğini kanıtlar. Kendiliğinden geri dönüş bu yüzden işçinin taşıdığı hiçbir
  site ve hiçbir işaret bulmaz. `update.sh` panel çalışırken ve tamamlanma işareti silinmeden önce
  öldürülürse işaretçi kalır ve Ajan'ın kuralı ileri tamamlama onu silene dek her taşımayı yine reddeder.
- **Ürünün dışında geri alınan tamamlanmış bir güncelleme** (ürün yolu değil, yukarıda): işçinin taşıdığı
  programlar birim dosyalarında `Slice=celiksite_<id>.slice` satırını korur; alpha.149 dilimi tanır
  (alpha.148'inkidir), dilim dosyası durdukça bu satırı korur ve onları orada başlatır; kendi "Sınırların
  içine taşı"sı onları "zaten" bulur. Zamanlanmış görevleri, yöneticinin taşıdığı bir site için §9.4'ün
  söylediği gibidir (zamanlayıcı olarak çalışmayı sürdürürler; alpha.149'un Zamanlanmış görevler ekranı
  onları okuyamaz). İşçinin işaretleri (`panel_settings` `site_auto_move_v1` ve `site_tasks_put_back_v1`)
  alpha.149'un okumadığı ayarlardır: orada hiçbir şey yapmazlar; sonraki alpha.150 ya da daha yenisi
  onları bulur (başka bir sürümün işaretleri yok sayılır; siteyi içeri almamış bir taşımanın işaretleri
  hariç, onları taşır, §8.4). alpha.149 hâlâ dışarıdaki bir sitede düğmesini yine sunar; orada hiçbir şey
  kendiliğinden taşınmaz.
- **Bilinen sınır:** tamamlanmış bir güncelleme ürünün dışında geri alınırsa, işçinin taşıdığı her sitenin
  (yalnız yöneticinin bastığı sitelerin değil) zamanlanmış görevleri alpha.149'un ekranının gösteremediği
  zamanlayıcılar olarak kalır ve bu hesapların her biri için `crontab -e` kapalı kalır.

## 9. Sitenin zamanlanmış görevleri kendi sınırları içinde (S4 R2b)

*22 Kasım 2026; 26 Kasım 2026'da alpha.149'un üstüne getirildi (programların taşımasındaki gibi
tek taşıma kaydı, güncelleme kapısı ve her basışa tek süre, §8.4) · Kaynakta var ve bileşen
testleriyle denendi; aşağıdaki gerçekler geçici Debian 13 ve Ubuntu 24.04 makinelerinde ölçüldü;
panelin iki sistemdeki laboratuvar turu açık (adımlar çekme isteğinde).*

Taşınmış bir sitenin zamanlanmış görevleri artık cron ile çalışmaz. Etkin her görev bir
systemd zamanlayıcı ve hizmet çiftidir: `celikcron-<site kimliği>-<n>.timer` ve `.service`.
Hizmet sitenin diliminde (§8), sitenin öteki programlarının ağ kurallarıyla çalışır. **Yeni
siteler baştan taşınmıştır. Var olan bir siteyi panelin kendisi taşır** (alpha.150, D-048),
programlarıyla birlikte, §8.4'ün işçisiyle; kimse bir şeye basmaz.

**Bu adımdan sonra hâlâ sınırların dışında çalışanlar.** Açıkça: sitenin PHP'si (PHP-FPM
havuzu; R3), henüz taşınmamış bir sitenin programları ve crontab'ı (panelin işçisi güncellemeden
sonra ona ulaşana kadar ya da taşıyamadığı bir site: Şu anki sorunlar onu Tekrar dene ile gösterir),
R2a'dan önce yazılmış bir
program (taşınana kadar sunucunun her yeniden başlatılmasından sonra yine, §8.3), taşınmış bir
sitenin hesabı için yeniden yapılan bir crontab (bildirilir, §9.4) ve bu adımdan önce kalıcı oturum
açmış bir site hesabının programları (§9.5).

### 9.1 Gerçek sistemlerde ölçülen gerçekler (22 Kasım 2026)

Temel görüntülerden başlatılan iki geçici makinede düz `crontab`, `systemctl` ve `loginctl`:
Debian 13 (çekirdek 6.12.105, systemd 257.13, cron 3.0pl1-197, polkitd 126 kurulu ve gerektikçe
başlıyor) ve Ubuntu 24.04.4 (çekirdek 6.8.0-138, systemd 255.4, cron 3.0pl1-184ubuntu2, polkitd 124
çalışıyor). Bir hücre başka demedikçe ikisi de aynı yanıtı verdi.

| | Soru | Yanıt |
|---|---|---|
| F1 | `/etc/cron.allow` bir hesabı dışarıda bırakıyor | hesabın **var olan crontab'ı her dakika çalışmayı sürdürür**; `crontab -u <hesap> -l`, `-r` ve dosya yükleme root için bile reddedilir ("The user … cannot use this program (crontab)"); root `/var/spool/cron/crontabs/<hesap>` dosyasını yine okuyabilir, silebilir ve yerinde yeniden yazabilir (yenisini oluşturamaz: `fs.protected_regular=2`); cron silinen ya da değişen dosyayı sinyal olmadan bir sonraki dakikada fark eder |
| F2 | Aynı satır cron ile ve zamanlayıcı + hizmetle (`User=`, `Slice=`) | aynı hesap, gruplar, ev klasörü, çalışma klasörü, `LANG`, yetenekler; farklı olanlar: `PATH` (cron `/usr/bin:/bin`, Ubuntu'da `/etc/environment` içindeki), `SHELL` (cron `/bin/sh` koyar), umask (cron 0002), oturumun giriş kimliği, systemd'nin ek değişkenleri, standart girdi (boş bir boru, `/dev/null`) ve standart hata (günlük) |
| F2 | Komutta `%`; iki `OnCalendar=` satırı; `AccuracySec=` | standart girdi bayt bayt aynı; iki satır da kabul edildi ve ikisinin sonraki zamanı listelendi; varsayılan doğruluk bir dakikadır, bu yüzden `AccuracySec=1s` cron'un dakikasını korur |
| F2 | Aralığından uzun süren bir iş | cron her seferinde yeni bir kopya başlatır (üst üste biner); zamanlayıcı hiçbir zaman ikinci bir kopya başlatmaz, iş çalışırken saati gelen bir zaman onu **bittikten hemen sonra bir kez daha** başlatır (`Type=oneshot` ve `Type=simple` aynı); günlük atlanan zaman için bir şey söylemez |
| F3 | Oturumu olmayan bir site hesabı (bir sitenin PHP'si gibi) `loginctl enable-linger <kendisi>` çalıştırır | dağıtımın polkitd'siyle **izin verilir** (`set-self-linger` herkes için "evet"); sonra kendi kullanıcı hizmetlerini diliminin dışında, `user@<uid>.service` içinde çalıştırır; polkitd olmayan Debian: root dışında her hesaba "Access denied" |
| F3 | Çağıran yönetici grubunda değilse yönetici parolası isteyen bir kural dosyası | polkit 124 ve 126'da çalışır: site hesabı "Interactive authentication required" alır, bir yönetici ve root yine başarır; var olan bir `/var/lib/systemd/linger/<hesap>` kalır (kalıcı oturum sürer, `systemd-logind` yeniden başlasa da) |
| F4 | Giden posta engeli | bir cron işi `/system.slice/cron.service` içinde çalışır ve engellenmez; sitenin dilimindeki bir hizmet ancak kendi cgroup'u eklenince engellenir (yardımcının `egress-add` adımı), dilimde olduğu için değil |

### 9.2 Dosyalar ve bir görevin çalışması

| Dosya | Ne |
|---|---|
| `/etc/celikpanel-cron/<site kimliği>.crontab` | sitenin görevleri crontab biçiminde, tek kaynak (0711 bir klasörde 0640 root:root; CelikPanel'in oluşturma başlığı ve altı satırlık bir `#|` girişi) |
| `/etc/celikpanel-cron/<site kimliği>.d/<n>.sh` | n numaralı görevin komutu, yazıldığı gibi (16 Aralık 2026'dan beri `%` sıradan bir karakterdir, cron'un standart girdi başlangıcı değildir; önceki bir sürümün yazdığı `<n>.in` bir sonraki yazımda kaldırılır); sitenin grubuyla root'a ait 0640, o grubun 0750 klasöründe |
| `/etc/celikpanel-cron/<site kimliği>.d/env` | crontab'ın `AD=değer` ayarları (systemd'nin root olarak okuduğu bir ortam dosyası) |
| `/etc/systemd/system/celikcron-<site kimliği>-<n>.service`, `.timer` | birimler, D-031 kuralıyla |

Komut ve girdisi hiçbir zaman bir birimin kendi ayarlarında durmaz: systemd bir birimin
ayarlarını her yerel hesaba söyler (`systemctl show`); bir crontab ise yalnız kendi hesabınca
okunur. Bir görev, metni aynı kaldıkça numarasını korur (hizmeti onu `# celikpanel-task:`
satırıyla adlandırır); böylece son çalışması kendisinin kalır.

**Hizmet** (`Type=oneshot`, `KillMode=process`, `NoNewPrivileges=yes`): sitenin dilim dosyasına
`ConditionPathExists=` (aşağıda), `User=` ve `Group=` sitenin hesabı, `Slice=`
sitenin dilimi, `WorkingDirectory=` ev klasörü, `UMask=0002`, `Environment=PATH=/usr/bin:/bin
SHELL=/bin/sh`, ardından `EnvironmentFile=-/etc/environment`, `-/etc/default/locale` ve sitenin
kendi ayar dosyası (sonraki dosya üstün gelir) (`StandardInput=` yok: 16 Aralık 2026'dan beri `%` komutun sıradan bir karakteridir), `ExecStart=<crontab'ın SHELL'i>
<n>.sh`, SMTP engelinin yardımcı satırları (§3; görevlerin kendi yardımcı kopyasıyla,
`/usr/lib/celikpanel-sandbox/sandbox-task-helper`, §9.4), `RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX
AF_NETLINK`, R4c12'den beri (sitenin programları ve PHP'si gibi) `SystemCallArchitectures=native`,
R5a'dan (işleme sürümü 5) beri tek çağrı süzgeci olarak `SystemCallFilter=~io_uring_setup
io_uring_enter io_uring_register` ile `SystemCallErrorNumber=EPERM` (sitenin programları ve PHP'si
gibi io_uring yok), programların günlük hız sınırı (`LogRateLimitIntervalSec=30s`, `LogRateLimitBurst=1000`)
ve `LimitCORE=0`, ayrıca systemd uygulayabiliyorsa yerel bağlantı ve meta veri adreslerine
`IPAddressDeny=`. Programların dosya sistemi korumasını (§1) **almaz**: bir cron işinin hiç olmadı,
olsaydı sitenin dosyalarını yazan görevleri durdururdu. PHP ve dosya sistemi görünümü R3'te gelir.
Tek korumalı alan satırı `InaccessiblePaths=-/run/celikpanel-ftp`, ek girişlerin kapalı
klasörleridir (§2.2, 15 Aralık 2026 laboratuvar düzeltme turu); çizim sürümü 3, var olan her görevin
birimini ajanın bir sonraki başlangıcında yeniden yazar. R4b'den beri tek listeyi gizler ve yalnız kendi
süreçlerini ve hesabını görür (§2.3); R4c'den beri o liste korumalı alan yardımcısının klasörünü de anar,
böylece bir görevin bağlama tablosu başka hiçbir sitenin klasörünü anmaz (§1a); bir görev diğer
sitelerin klasörlerini yine eskisi gibi listeleyemez, okuyamaz (§2.3).

**Bir görevin geçici klasörleri (R4b düzeltme turu).** Hizmet, bir sitenin kodunu çalıştıran öteki her
tür gibi `PrivateTmp=yes` alır (çizim sürümü 4): bir görevin `/tmp` ve `/var/tmp` klasörleri
kendisinindir, her çalışmanın başında boştur ve çalışma bitince kaldırılır. Bir çalışmadan ötekine
kalması gereken sitenin klasörüne aittir. Görevin çalışır bıraktığı bir süreç (aşağıda) çalışmanın
görünümünü korur; o görünümde bu klasörler çalışmadan sonra kaldırılmıştır. **Açık:** görevler için
`/dev/shm` sunucunun paylaşılan klasörü olarak kalır (özel bir `/dev/shm` yok); bir görev öteki
hesapların süreçlerinin orada bıraktığı paylaşılan bellek dosyalarının adlarını listeleyebilir ve
kiplerinin izin verdiklerini okuyabilir.

**Bir görevin içinde ek yetki yok (ikinci düzeltme turu).** Sitenin programlarındaki gibi
`NoNewPrivileges=yes` konur. systemd 257 ve 255'te ölçüldü: `User=` ile birlikte
`RestrictAddressFamilies=` bunu **getirmez** (o olmadan set-group-id bir `crontab` görevin içinde
grubunu aldı). Bu yüzden ek yetki isteyen bir program bir görevde çalışmaz: `sudo`, `su`, `crontab`,
`at`, dosya yetenekli `ping`, `dotlockfile` ve sunucunun kendi `sendmail` komutu; dolayısıyla bir
komut satırı betiğinden çağrılan ve iletiyi `sendmail`'e veren PHP `mail()` işlevi de. Bir görev
e-postayı 465 ya da 587 numaralı porttan bir girişle SMTP üzerinden gönderir: bu sunucudaki bir
posta kutusunun adı ve parolasıyla ya da dışarıdaki bir posta sağlayıcısındaki kendi hesabıyla (§3). Taşımanın ön
izlemesi böyle bir programı komut konumunda (komutun başında ya da `;`, `&&`, `||`, `|`'den sonra)
çağıran her görevi programın adına göre adlandırır. Bir görev 32 bitlik bir program da çalıştıramaz
(R4c12, 17 Aralık 2026): böyle bir program, sitenin programlarında ve PHP'sinde olduğu gibi, ilk sistem
çağrısında "Bad system call" ile durur.

**Bir görevin çalışır bıraktığı şey, sınırların içinde çalışmayı sürdürür (düzeltme turu).**
`KillMode=process` ile systemd, görev bitince yalnız görevin kendi kabuğunu durdurur; görevin arka
planda başlattığı bir süreç (`nohup worker &`, `setsid ./queue &`) birimin cgroup'unda kalır, yani
sitenin diliminde (bellek, süreç ve işlemci sınırları) ve SMTP engelinin altında: yardımcının
`egress-remove` adımı, içinde kendisinden başka bir süreç oldukça cgroup'u kümede tutar; koruyucu da
bir boşaltmadan sonra böyle cgroup'ları yeniden ekler (§3). İkisi de engel yönünde yanılır: yardımcı
görevin nerede çalıştığını ya da cgroup'unun süreçlerini okuyamazsa cgroup kümede kalır; koruyucu bir
görev cgroup'unun süreçlerini okuyamazsa onu içinde süreç varmış gibi ekler, yardımcı satırı
okunamayan çalışan bir birimi de yardımcısı engeli yüklüyormuş gibi ekler (alpha.150). Bir sonraki
çalışma yine başlar. systemd
çalışma bitince "Unit process <pid> (<ad>) remains running after unit stopped.", bir sonraki çalışma
başlarken "Found left-over process <pid> (<ad>) in control group while starting unit. Ignoring."
yazar; ikisi de beklenen satırlardır. Görevin hizmetini `systemctl stop` ile durdurmak onları
bitirmez; `systemctl kill <hizmet>` bitirir. Bir görevi kaldırmak (ya da sitenin cron'a geri
konması) da onları bitirmez, cron'un bitirmediği gibi: bir görevin geride bıraktığı süreç,
**yönetici bitirene kadar sitenin sınırları içinde çalışmayı sürdürür** (`systemctl kill
celikcron-<kimlik>-<n>.service`, görev kaldırıldıktan sonra da). Ölçüldü: birim dosyası kaldırıldıktan
sonra da birimin cgroup'unda, dilimin sınırları ve adres kuralı altında kalır; koruyucu onu cgroup'unun
yoluna bakarak SMTP engelinin altında tutar (§3). Hep çalışması gereken bir program sitenin
Programlar bölümüne aittir; müşteri onu orada görür, yeniden başlatır ve durdurur. Görev, biten işler
içindir.

**Önce sitenin sınır dosyası (düzeltme turu).** Sitenin dilim dosyası yerinde ve systemd'ce
yüklenmiş değilse sitenin hiçbir zamanlayıcısı açılmaz: yeni bir sitenin dosyası siteyle birlikte
yazılır, her Zamanlanmış görevler isteği sitenin sınırlarını taşır ve eksik dosyayı yazar, her
Panel açılışından sonraki yan kapılar adımı da eksik dosyayı Panel'in gönderdiği sınırlardan geri
koyar. Yazılamayan bir dosya, bir günlük satırı değil, kimin ne yapacağını söyleyen bir yanıttır:
bir kayıt, görevin sitenin sınırlarını beklediğini söyler (görev dosyası kaydedilir, zamanlayıcıları
henüz yazılmaz), taşıma hiçbir şey değişmeden reddedilir; açılışta dosyasını yerinde bulamayan
çalışan zamanlayıcılar bekletilir (durdurulur ve hatırlanır; dosyayı yerinde bulan ilk açılışta
yeniden başlar) ve Şu anki sorunlar'da bir satır çıkar.

**Panel olmadan da bekletilir (ikinci düzeltme turu).** Her görev hizmeti
`ConditionPathExists=/etc/systemd/system/celiksite_<kimlik>.slice` taşır. İki sistemde, iki yeniden
başlatmayla ölçüldü: dosya yokken systemd her çalışmayı **atlar** (bir bilgi satırı, "skipped, unmet
condition check"; birim başarısız sayılmaz, `systemctl --failed` boştur), sunucu yeniden başlasa da ve
hiç panel olmasa da. Zamanlanmış görevler ekranı böyle bir çalışmayı başarısız değil, atlandı diye
gösterir. **Sınır dosyası yokken çalışmazlar; dosya geri gelince bir sonraki saatlerinde yeniden
çalışırlar.** Ölçülen bir açık: `systemctl daemon-reload` **olmadan** geri konan bir dilim dosyası,
systemd'nin dosyasız yaptığı dilimi yerinde bırakır; sonraki çalışmalar bir yeniden yüklemeye ya da
yeniden başlatmaya kadar **sınırsız** çalışır. CelikPanel'in dosyayı kendi geri koyuşu (aboneliğin
sınırlarının kaydı, açılış adımı) onu yazar, systemd'yi yeniden yükler ve sınırları çalışan dilime
iletir; bekletilen zamanlayıcılar ancak ondan sonra yeniden başlar. Dosyayı elle geri koyan sunucu
sahibi hemen ardından `systemctl daemon-reload` çalıştırır.

**Zamanlayıcı**: satırdan çevrilen `OnCalendar=` (`internal/sitecron`): her değer listesi
systemd'nin listesi olarak, cron'un iki gün alanı için VEYA'sı (ikisi de `*` ile başlamıyorsa) iki
`OnCalendar=` satırı olarak, haftanın günü için `7` ve adlar, ay adları, aralıklarda adımlar ve
özel sözcükler; `@reboot` `OnBootSec=1min` olur, **etkinleştirilir ama başlatılmaz** (cron'un
`@reboot` satırlarını kendisi başlarken çalıştırması gibi, sunucunun her açılışından sonra bir kez
çalışır); `AccuracySec=1s`; `Persistent=false` (cron kaçırılanı yetiştirmez). Çevirinin bilmediği
bir satır (`L`, `W`, `#`, `?`, aralık dışında bir değer, geriye giden bir aralık, 0 adımı)
çevrilmez.

**Bir satır tam cron 3.0pl1'in okuduğu gibi okunur ya da reddedilir (düzeltme turu; Debian'ın
`entry.c`, `env.c` ve `cron.h` dosyaları).** Alanları yalnız bir ASCII boşluk ya da sekme ayırır;
görev dosyasında da ekranın zamanlamayı denetlemesinde de: bölünmez boşluk ya da başka bir Unicode
boşluğu alanın parçasıdır ve alan, cron'un reddettiği gibi reddedilir. Komut sondaki boşluklarını
korur. 999 bayt ya da daha uzun bir komut reddedilir (cron onu çok uzun diye reddeder); ekran da
kaydetmez. Bir ayar satırı `load_env`'i izler: `AD=` boş değerdir, `A="x` ve `A="x"y` ayar değildir
(cron onları iş olarak okur ve reddeder), tırnaklar ve sondaki boşluklar cron'un kaldırdığı gibi
kalkar, 1000 bayt ya da daha uzun bir ayar satırı reddedilir (cron onu sessizce keserdi). systemd'nin
bir ortam dosyasında okuyamayacağı bir değer (geçerli UTF-8 olmayan, U+FEFF, karakter olmayan bir kod
noktası, tırnak işareti, ters eğik çizgi, denetim karakteri) çevrilemeyen bir satırdır: taşımada
crontab'ı cron'da tutar, ayar dosyasına asla yazılmaz ve böyle bir satır taşıyan görev dosyasının
kaydı reddedilir. cron'un kabul edip çevirinin reddettiği birkaç biçim (`007` gibi ikiden çok basamaklı
sayılar, 99'dan büyük adımlar, `fri-sun` gibi geriye giden bir gün aralığı) nedeniyle gösterilir.
**Bazı cron'lar için zamanlamanın parçası olan bir ayar reddedilir (alpha.150 düzeltme turu):**
`CRON_TZ=`, `RANDOM_DELAY=` ve `START_HOURS_RANGE=` cronie'de (ve systemd-cron'da) işlerin ne zaman
çalıştığını değiştirir; Debian'ın ve Ubuntu'nun cron 3.0pl1'i ise onları sıradan ayar olarak tutar
(programında böyle bir ad yoktur). Bir zamanlayıcı yalnız ayarı tutardı, yani zamanlama sessizce
değişebilirdi; bir sunucunun hangi cron'u çalıştırdığı güvenilir biçimde ayırt edilemediği için böyle
bir satır taşımada bütün crontab'ı cron'da tutar (adı ve nedeni söylenerek) ve böyle bir satır tutan
görev dosyasının kaydı her sunucuda reddedilir. Sunucu sahibi satırı siler ve saati her görevin
kendi zamanlamasında verir. systemd-cron'un bir işin zamanını değiştiren kendi adları
(`PERSISTENT=`, `BATCH=`, `DELAY=`) **reddedilmez** (düzeltme turu 4, olduğu gibi): desteklenen
sistemler kendi dağıtımlarının cron'unu çalıştırır, onun için bunlar sıradan ayardır; onun yerine
systemd-cron çalıştıran bir sunucu böyle bir satırı yalnız ayar olarak tutar. **Go çalışma ortamının okuduğu adlar da öyledir (alpha.150 düzeltme
turu):** `GODEBUG`, `GOGC`, `GOMAXPROCS`, `GOMEMLIMIT`, `GOTRACEBACK` ve `GORACE`. Sitenin ayar
dosyası görevin root olarak çalışan yardımcı satırlarının (`ExecStartPre=+`) da ortamıdır; yardımcı,
ortamını ilk iş olarak temizleyen durağan bir Go programıdır, ama çalışma ortamı bunları ondan önce
okur. Böyle bir satır reddedilir (taşımada crontab'ı cron'da tutar ve çalışmıyor diye gösterilir),
ayar dosyasına hiçbir zaman yazılmaz; buna ihtiyaç duyan bir görev onu komutunda verir
(`GOGC=off ./is`).

**Bir cron işi ile bir zamanlayıcı görevi: farklar.**

| | cron işi | zamanlayıcı görevi |
|---|---|---|
| hesap, gruplar, ev klasörü, çalışma klasörü, `LANG`, kabuk | aynı | aynı |
| `SHELL`, umask | cron'un koyduğu gibi | aynı yapıldı (yukarıda) |
| `/etc/environment` bir `PATH` koyduğunda `PATH` | Debian: yine `/usr/bin:/bin`; Ubuntu: `/etc/environment`'taki | ikisinde de `/etc/environment`'taki (`Environment=`'tan sonra okunur; `/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin` ile ölçüldü); crontab'ın kendi `PATH=` satırı ikisinden de üstündür |
| hem `/etc/environment`'ta hem crontab'da konan bir değişken | `/etc/environment`'taki (PAM en son koyar) | crontab'ınki (sitenin kendi ayar dosyası en son gelir) |
| `/etc/environment` içinde `export AD=değer` satırları ve noktalı ya da tireli adlar (`BENIM.AD`, `BENIM-AD`) | `export` satırları alınır; noktalı ve tireli adlar yok sayılır | üçü de yok sayılır (systemd "Ignoring invalid environment assignment" yazar); görev yine başlar |
| `/etc/environment` içinde `AD = değer` (`=` çevresinde boşluk) ve girintili satırlar | yok sayılır; girinti atılır | `AD=değer` olarak alınır; girintili satır öndeki boşlukları adında taşır |
| `$0` | `/bin/sh` | görevin dosyası (`<n>.sh`) |
| ek ortam | — | `USER`, `INVOCATION_ID`, `JOURNAL_STREAM`, `MEMORY_PRESSURE_*`, `SYSTEMD_EXEC_PID`, `TRIGGER_*` |
| giriş kimliği (denetim) | PAM koyar | konmaz |
| standart girdi | boş bir boru ya da `%` işaretinden sonraki metin | `/dev/null` (ikisi de hemen biter); `%` komutun sıradan bir karakteridir (16 Aralık 2026) |
| çıktı | e-postayla gönderilmez (alpha.125'ten beri `MAILTO=""`) | çalışmayla birlikte günlükte saklanır |
| açık dosya üst sınırı (Ubuntu) | 1048576 | 524288 |
| saati geldiğinde hâlâ çalışıyorsa | ikinci bir kopya başlar | yeniden başlatılmaz; bittikten hemen sonra bir kez daha başlar |
| arka planda çalışır bırakılan bir süreç | çalışmayı sürdürür | sitenin diliminde ve §3'ün kuralı altında çalışmayı sürdürür; systemd bunu yazar (yukarıda) |
| set-user-id ya da set-group-id bir program (`sudo`, `crontab`, dosya yetenekli `ping`, `dotlockfile`, `at`, sunucunun `sendmail`'i ve dolayısıyla bir betikten PHP `mail()`) | yetkisini alır | yetkisi olmadan çalışır (`NoNewPrivileges=yes` açıkça konur) ve başarısız olabilir; e-posta bir girişle (bu sunucudaki bir posta kutusu ya da dışarıdaki bir posta sağlayıcısındaki bir hesap) SMTP üzerinden gider |
| 32 bitlik bir program | çalışır (çekirdeğin 32 bitlik programları çalıştırdığı yerde) | ilk sistem çağrısında "Bad system call" ile durur (`SystemCallArchitectures=native`, R4c12) |
| io_uring isteyen bir program | onu alır | ona izin verilmediğini öğrenir: Node.js onsuz devam eder (ölçüldü), io_uring'i şart koşan bir program çalışmaz (R5a) |
| sitenin sınır dosyası yok | — | çalışma atlanır (başarısız sayılmaz), yeniden başlatmadan sonra da, panel olmadan da |
| sunucu sahibinin giriş başına sınırları (`/etc/security/limits.conf`, `pam_limits`) | geçerlidir (cron bir PAM oturumu açar) | geçerli değildir (PAM oturumu yok); sitenin dilim sınırları geçerlidir |
| aynı saniyede başlayacak çok görev | hepsi o saniyede başlar (cron rastgele gecikme koymaz) | aynı: rastgele gecikme eklenmez |
| sınırlar, giden posta | yok; her porta posta | sitenin dilimi; §3'ün kuralı |

**İnsanların okuduğu.** Zamanlanmış görevler ekranı taşınmış bir site için uzun süren bir
çalışmanın iki yarısını tek cümlede ve bir sitenin fark edebileceği cron farklarını (arka planda
başlattığı şey sınırların içinde çalışmayı sürdürür; çıktı saklanır, e-postayla gönderilmez; giriş
oturumu yok, bu yüzden giriş başına sınırlar geçerli değil; set-user-id bir program yetkisi olmadan
çalışır; `$0`) söyler; taşımanın ön izlemesi yaygın bir set-user-id programı çağıran her görevi
adlandırır ve bir görevin nasıl e-posta gönderebileceğini (ya da bu sunucu üzerinden
gönderemeyeceğini, §3) söyler; her görev için son çalışmasını (ne zaman, ne kadar,
çıkış durumu ve systemd'nin onun için sözcüğü, kendi günlük kayıtlarından yazdığı son on satır),
ne zaman yeniden çalışacağını; sunucu sahibinin zamanlayıcısını kapattığı, CelikPanel'in
zamanlayıcısını yazıp henüz açamadığı (ikinci düzeltme turu: kendi durumu, asla "kapatıldı" değil;
bir kayıt ancak her yeni zamanlayıcı açıldığında uygulanmış sayılır ve bir sonraki açılış ya da kayıt
yeniden dener), birimi sunucuda değiştirilen, henüz zamanlanmamış ("yeniden kaydedin"), son çalışması
sitenin sınır dosyası olmadığı için atlanan ya da satırı çalışmayan (nedeniyle) görevleri de söyler. Sunucu yeniden başladıktan sonra o zamandan beri çalışmamış bir görev
"Sunucu açıldığından beri çalışmadı" der (systemd son çalışmayı o zaman unutur; günlük tutar).
Müşteri yalnız kendi sitesinin görevlerini görür. Biten bir çalışmanın son satırları günlükten bir
kez okunur ve saklanır (sınırlı bir önbellek); listenin bir okuması en çok sekiz günlük okuyucu
başlatır, henüz okunmamış çalışmaların satırları bir sonraki okumada görünür.

### 9.3 Var olan bir sitenin crontab'ını panelin kendisi taşır; geri alma

Panelin işçisi (§8.4, D-048) var olan her sitenin crontab'ını kendiliğinden zamanlayıcılara taşır;
sitenin programlarından önce, aynı basışta. Crontab'ı olmayan bir site de taşınır: hesabı cron'dan
çıkar (`crontab -e` onun için kapanır, §9.5) ve gelecekteki görevleri zamanlayıcıdır. Tekrar dene (siteyi
içeri almayan bir taşımanın yanında) ve bilerek geri konan bir sitenin taşıması önce bir **ön izleme**
okur (neyin neye dönüştüğü, birlikte gelen ayarlar ve duraklatılmış görevler, set-user-id bir
program çağıran bir görev ve e-posta gönderen bir görev: taşımadan sonra 25 numaralı port ona
kapalıdır ve 465 ya da 587 numaralı porttan SMTP ile gönderir; sunucu bunu sitelere açıyorsa bu
sunucunun kendi gönderim hizmetiyle ya da dışarıdaki bir posta sağlayıcısıyla, §3; öbür portlar
posta kuralının işi değildir). Çevrilemeyen bir satır ve
CelikPanel'de yapılmamış, yöneticinin tutmadığı bir satır (S4 R1) **bütün** crontab'ı cron'da tutar
ve adı söylenir; hiçbir şey yarım taşınmaz (işçi siteyi o zaman "bırakıldı" diye işaretler: programları
girer, görevleri cron'da kalır ve kart satırları kimin yapacağıyla söyler; Şu anki sorunlar'da yapılacak
iş olmaz). Taşıma, programların taşınmasıyla aynı kilitleri (aynı
anda tek taşıma; sitenin kilidi beklemeden, böylece silinmekte olan bir site taşınmaz) ve sitenin
görevlerinin her değişikliğinin kilidini tutar; hiçbir şeyi yeniden başlatmaz.

**Hesabı hâlâ iş kurabilen taşınmış bir site, CelikPanel'in yarattığı bir durum değildir (düzeltme
turu).** cron'un erişim dosyaları taşımadan sonra da hesaba (ya da uid'ini paylaşan bir girişe)
`crontab` kullandıracaksa, taşıma hiçbir şey değişmeden ve kimin ne yapacağı söylenerek reddedilir:
sunucu sahibinin kendi `/etc/cron.allow` dosyası onu adlandırıyorsa (sahip adı çıkarır ya da
CelikPanel kendi dosyasını yazsın diye dosyayı siler), CelikPanel'in dosyasını sahip sildiyse
(yönetici Şu anki sorunlar'da "Yeniden kapat"a basar) ya da hesaplar bir dizin hizmetinden geliyorsa
(sahip hesabı kendi dosyasıyla dışarıda tutar). Hesabı adlandıran bir `/etc/cron.deny` yeter. Ön
izleme de bunu söyler; hesabı izinli kalacak yeni bir site cron'da kalır - CelikPanel'in
`cron.allow` dosyası güncellendikten sonra yeniden denetlenir, böylece başarısız bir yazma da yeni
siteyi cron'da tutar (alpha.150 düzeltme turu).

**Kayıt** (taşımanın tek kaydı, Ajan'ın özel klasöründe `site-slice-move.json`: `tasks` bölümüyle
sürüm 3; programların taşıması sürüm 2 yazar): crontab'ın tam baytları (`crontab -l`'nin yazdığı
gibi) ve her adım, bir sonraki adım başlamadan yazılır. `source_written` adımından sonra aynı
crontab görev dosyasında da durur.

| Ulaşılan adım | Anlamı | Ajan'ın açılışında |
|---|---|---|
| planned | crontab'ın baytları kaydedildi | hiçbir şey ("denenmedi"); kaydından önce yazılmış bir görev dosyası kaldırılır |
| source_written | görev dosyası crontab'ı tutuyor | geri konur (aşağıda) |
| units_written | her zamanlayıcı ve hizmet yazıldı ve systemd'ce denetlendi, hiçbiri başlatılmadı | geri konur |
| cron_closed | `/etc/cron.allow` hesabı dışarıda bırakıyor (denetlendi) ve uid'inin bundan önce başlamış her `crontab` süreci sonlandırıldı (crontab'ın denetiminden daha önce geçmişti, yine de bir dosya kurabilirdi); bu süreçler listelenemezse taşıma burada başarısız olur ve geri konur, hiçbir şey silinmez (ikinci düzeltme turu); programı okunamayan ya da sonlandırılamayan bir uid süreci de böyledir (alpha.150 düzeltme turu: hiçbir zaman atlanmaz) ve liste hiçbir şey değişmeden önce bir kez okunur, böylece okunamayan bir liste taşımayı o anda reddeder. Bir sürecin programı bağlantının metniyle değil dosyasıyla tanınır (`/proc/<pid>/exe`'nin götürdüğü dosya `crontab` programınınkiyle karşılaştırılır; düzeltme turu 4): çekirdek, bir yolun olabileceğinden derin bir klasörden başlatılmış programın yolunu yazamaz, ama böyle bir program sitenin taşınmasını reddettiremez. Dosyası okunamayan bir süreç yine reddeder ve kendi koduyla söylenir: yönetici hesabın süreçlerine bakar ve ajanın günlüğünün adını verdiği süreci sonlandırır. Bir `crontab` süreci SIGKILL ile sonlandırılır ve beklenmez (olduğu gibi): biriktirme dosyası ondan sonra, bir sonraki adımda okunur ve sonlanmadan önce kurduğu bir crontab taşımayı geri koymaya çevirir | geri konur |
| crontab_emptied | kaydedilen crontab'ı tuttuğu denetlenen biriktirme dosyası doğrudan silindi (root yapabilir; `crontab -u` artık reddedilir) ve gittiği denetlendi | önce hesabın biriktirme dosyası okunur (aşağıda); crontab yoksa tamamlanır: zamanlayıcılar açılır ("taşındı"). Açılamazlarsa kayıt Tekrar dene için kalır ve açılışta geri konmaz (bu, açılışın yaptığından çok çağrı isterdi); zamanlayıcılar tek çağrıyla yeniden kapatılır - her zaman, sitenin sınır dosyası yok görünse de (Ajan durmadan önce gönderilmiş bir açma bazılarını açmış olabilir) - böylece sitenin görevlerinin Tekrar dene'ye kadar çalışmadığı bilinir |
| enabled | zamanlayıcılar etkinleştirildi ve başlatıldı | önce hesabın biriktirme dosyası okunur (aşağıda); crontab yoksa tamamlanır ("taşındı"). Crontab varsa (ya da dosya okunamıyorsa) zamanlayıcılar kapatılmadan önce kayıt `crontab_emptied` olarak yazılır (alpha.150 düzeltme turu 4); böylece crontab kalkınca sonraki geçiş zamanlayıcıları üstteki satırdaki gibi yeniden açar, kapalıyken asla "taşındı" demez |

**Taşıma anında bir çalışma kaçabilir, hiçbiri iki kez çalışmaz** (alpha.150 düzeltme turu):
zamanlayıcılar ancak crontab gittikten sonra başlar ve arada yeni bir dakika başlayabilir (cron'da
satır artık yok, zamanlayıcı henüz açık değil); o dakikada çalışacak bir görev bir sonraki zamanında
çalışır.

Sitenin kendi kodunun crontab'ı geri koyabileceği bir an yoktur: hesap, crontab'ı gitmeden önce
cron'un dışına çıkar. Crontab giderken hâlâ kaydedilen crontab olmalıdır: arada yapılan bir
değişiklik hiçbir zaman kaybolmaz (taşıma geri konur ve bunu söyler). **Geri koyma** taşımanın
zamanlayıcılarını kapatır, hesaba yeniden cron izni verir, kaydedilen crontab'ı yoksa geri yazar,
`crontab -l` ile denetler ve ancak ondan sonra zamanlayıcıları, dosyaları ve kaydı kaldırır. Crontab
ancak zamanlayıcıları kapatan çağrı başarı yanıtı verdikten sonra geri yazılır: yarıda başarısız
olan toplu bir `systemctl enable --now` bazılarını açık bırakmış olabilir ve yanlarındaki bir crontab
her görevi iki kez çalıştırırdı. Bu doğrulanamazsa ya da crontab geri yazılamazsa kayıt, görev
dosyası ve birimler kalır (kaydın adlandırdığı zamanlayıcılar sitenin sınırları izin veriyorsa
yeniden açılır); hiçbir şey kaybolmaz, hiçbir şey iki kez çalışmaz. Geri koyma, yazdığı ama aynı
biçimde geri okuyamadığı bir crontab'ın yanında zamanlayıcıları hiçbir zaman yeniden açmaz (alpha.150
düzeltme turu): biriktirme dosyasındaki kayıtlı crontab geri gelmiş sayılır; orada başka bir şey ya
da okunamayan bir dosya zamanlayıcıları kapalı ve kaydı yerinde tutar (görevler cron'dan çalışır).
**Bu bir geçiş için geçerlidir** (bilinen sınır, düzeltme turu 4): `source_written`, `units_written`
ya da `cron_closed` adımında tutulan bir kaydın sonraki geçişi (Tekrar dene, Ajan'ın açılışı) o anda
bulduğu her crontab'ı geri gelmiş sayar ve geri koymayı bitirir - zamanlayıcılar, dosyaları, görev
dosyası ve kayıt gider, crontab olduğu gibi kalır; kayıttaki crontab o zaman yalnız o crontab'ın
tuttuğu kadardır. `crontab_emptied` adımında aşağıdaki biriktirme dosyası denetimi kaydı tutar.
Taşıma, hesap için bir crontab varken hiçbir zaman "taşındı" demez.

**Tek kayıt, tek satır, Tekrar dene (alpha.150, alpha.149'un taşıma kaydının üstünde).** Görevlerin
taşıması ve geri alması programların taşımasıyla aynı tek kaydı tutar (§8.4). Kayıt dururken:

- **Her yeni taşıma ve geri alma** hiçbir şey değişmeden **reddedilir** (`kept_earlier`): başka bir
  sitenin kaydı hemen; aynı sitenin kaydı önce basışın kendi süresi içinde çözülür ve basış ancak
  çözülürse sürer. Panel, görevler bölümü "bilinmiyor" diyen ya da başlamadan reddedilen bir basışın
  programlar bölümünü başlatmaz ve panelin işçisi turunu kayıt çözülene kadar orada durdurur (§8.4).
- **Şu anki sorunlar'da tek satır** ("Sınırlara taşıma bitmedi") siteyi açar. Görev kaydı için
  sitenin zamanlanmış görevlerinin şu an nasıl çalıştığını Ajan'ın kaydettiği gibi söyler: yönetici
  Tekrar dene'ye basana dek **çalışmıyor** (crontab boşaltıldı, zamanlayıcılar kapalı); sınırlar
  içinde zamanlayıcı olarak çalışıyor; ya da geride kapalı zamanlayıcı dosyalarıyla cron'dan
  çalışıyor. Yalnız Ajan bunu bilemediyse çalışmıyor olabileceklerini söyler.
- **Sitenin kartı** aynısını, kaydın ulaştığı adımı, **Tekrar dene**'yi ve Tekrar dene çözemezse
  sunucu sahibinin görevleri elle cron'a geri koyma yolunu söyler (aşağıda).
- **Tekrar dene** kaydı çözer: adımı tamamlar ya da taşımayı geri koyar, basışın süresi içinde.
  Ajan'ın açılışı da kendi sınırı içinde dener (aşağıda).

**Kayıt dururken bir crontab (alpha.150 düzeltme turu).** `crontab_emptied` ve `enabled`
adımlarında, Ajan'ın açılışında da Tekrar dene'de de, önce hesabın biriktirme dosyası okunur (bir
dosya okuması, systemd çağrısı değil). Orada bir crontab - sunucu sahibi görevleri elle geri
koymuştur - ya da okunamayan bir biriktirme dosyası varsa **yanında zamanlayıcılar hiçbir zaman
açılmaz**: tek çağrıyla kapatılırlar ve kayıt kalır; kart ve Şu anki sorunlar görevlerin cron'dan
çalıştığını (dosya okunamıyorsa bunun bilinmediğini) söyler. Tekrar dene'de kayıttaki görevleri
tutan bir crontab - taşımadan önce `crontab -l`'nin yazdığı gibi ya da görev dosyasının bütünüyle
kurulmuş hâli - geri koymayı bitirir: zamanlayıcılar, dosyaları ve görev dosyası gider, cron hesaba
yeniden izin verir. Başka bir şey tutan crontab olduğu gibi bırakılır ve kayıt kalır (karşılaştırma
baytı baytınadır, yalnız "tutulur" yönüne yanılabilir); sunucu sahibi onu görev dosyasıyla
karşılaştırır ve birini tutar, kart da nasıl yapılacağını söyler (düzeltme turu 4), sonra yönetici
Tekrar dene'ye basar: **zamanlayıcıları tutmak için** sahip o crontab'ı siler (`sudo rm
/var/spool/cron/crontabs/<hesap>`, cronie'de `/var/spool/cron/<hesap>`; hesap için `crontab -r`
reddedilir) ve Tekrar dene zamanlayıcıları yeniden açar (`crontab_emptied` satırı); **kayıttaki
görevlerle cron'u tutmak için** sahip onu aynı biçimde siler ve aşağıdaki elle dönüş yolunu
çalıştırır, Tekrar dene de geri koymayı bitirir. Öteki adımlarda görevleri cron'dan çalışan bir
kaydı Tekrar dene crontab ne tutarsa tutsun bitirir (geri koymanın ve geri almanın kendi
satırları) ve kart yalnız bunu söyler.

**Elle cron'a geri dönüş yolu** (Tekrar dene kaydı çözemezse kart onu sitenin kimliği ve hesabıyla
verir; systemd 257'de atılacak birimlerle gerçekten çalıştırıldı, zaten var olan bir crontab ve her
adımda durduktan sonra ikinci bir çalıştırma da dahil, düzeltme turu 4; her adım yalnız bir
öncekisi başarılıysa çalışır):

```sh
{ [ ! -e /etc/cron.allow.celikpanel-before ] || sudo mv /etc/cron.allow.celikpanel-before /etc/cron.allow; } && { sudo test ! -e /var/spool/cron/crontabs/<hesap> && sudo test ! -e /var/spool/cron/<hesap> || { echo 'Stopped, nothing changed: <hesap> has a crontab. Press Try again.' >&2; false; }; } && sudo systemctl disable --now $(systemctl list-unit-files --no-legend 'celikcron-<kimlik>-*.timer' | awk '{print $1}') && sudo cp -p /etc/cron.allow /etc/cron.allow.celikpanel-before && echo <hesap> | sudo tee -a /etc/cron.allow >/dev/null && { sudo crontab -u <hesap> /etc/celikpanel-cron/<kimlik>.crontab; ok=$?; sudo mv /etc/cron.allow.celikpanel-before /etc/cron.allow && [ $ok = 0 ]; }
```

Sırasıyla: (1) daha önce yarıda kalmış bir çalıştırmanın bıraktığı `/etc/cron.allow` yedeği geri
konur; (2) **hesabın bir crontab'ı varsa hiçbir şeyi değiştirmeden durur** - biriktirme dosyasına
doğrudan bakılır (Debian ve Ubuntu'da `/var/spool/cron/crontabs/<hesap>`, cronie'de
`/var/spool/cron/<hesap>`), çünkü `/etc/cron.allow` dosyasının dışarıda bıraktığı bir hesap için
`crontab -l` root'a da reddedilir - böylece hiçbir crontab'ın üzerine yazılmaz; (3) sitenin
zamanlayıcıları adlarıyla listelenip kapatılır (`systemctl disable` desen almaz:
`'celikcron-<kimlik>-*.timer'` birim adı olarak reddedilir; hiçbiri listelenmezse bu adım başarısız
olur ve başka hiçbir şey çalışmaz); (4) `/etc/cron.allow` bir kenara kopyalanır; (5) hesaba o tek
`crontab` komutu için izin verilir (`/etc/cron.allow` dosyasının dışarıda bıraktığı bir hesap için
`crontab -u` root'a da reddedilir); (6) görev dosyası **şimdiki hâliyle** hesabın crontab'ı olarak
kurulur ve kopya - kurulum başarısız olsa da - baytı baytına geri konur; böylece CelikPanel'in
dosyası CelikPanel'in kalır ve başka hiçbir hesaba izin verilmez. Sunucuda kapatılmış bir görev
görev dosyasındaki gibi geri gelir (bir geri alma kaydı için de: adımlar hangi zamanlayıcıların
kapalı olduğunu okumaz). Sonra yönetici **Tekrar dene**'ye basar: crontab'ı yerinde bulur, geride
kalan zamanlayıcı dosyalarını ve kaydı kaldırır ve hesabın yeniden cron'u kullanmasına izin verir;
böylece siteler yeniden taşınabilir.

**Durduktan sonra yeniden çalıştırma** (ölçüldü): (1) ya da (2)'den sonra durduysa hiçbir şey
değişmemiştir, ikinci çalıştırma baştan başlar (crontab varken (2)'de yine durur); (3)'ten sonra
zamanlayıcılar zaten kapalıdır, ikinci çalıştırma onları yeniden kapatır ve sonuna kadar gider;
(4)'ten sonra (1) değişmemiş kopyayı geri koyar ve çalıştırma sonuna kadar gider; (5)'ten sonra (1)
hesabı yeniden çıkarır ve çalıştırma sonuna kadar gider (hesap bir kez listelenir, dosya
CelikPanel'inki olarak biter); kurulumdan sonra ama kopya geri konmadan durduysa (1)
`/etc/cron.allow`'u geri koyar ve crontab orada olduğu için (2) durur: yönetici Tekrar dene'ye
basar, o da crontab'ı yerinde bulur. Sonuna kadar giden her çalıştırma `/etc/cron.allow`'u baytı
baytına olduğu gibi ve yanında kopya olmadan bırakır. **`/etc/cron.allow` yoksa** (hesabı
`/etc/cron.deny` adlandıran bir sunucu) komut zamanlayıcılar kapandıktan sonra (4)'te durur, sonraki
her çalıştırmada da; sunucu sahibi o zaman hesabın adını `/etc/cron.deny`'den çıkarır ve `sudo
crontab -u <hesap> /etc/celikpanel-cron/<kimlik>.crontab` komutunu çalıştırır, yönetici de Tekrar
dene'ye basar. Crontab kurulmadan basılırsa Tekrar dene kaydı adımına göre çözer (`crontab_emptied`
adımından sonra: zamanlayıcılar yeniden açılır, yukarıdaki tablo).

**Ajan'ın açılışı sınırlıdır.** Bir görev kaydı Ajan'ın açılışında tek bir 15 saniyelik sınır
altında en çok **dört systemd çağrısıyla** çözülür (dilimin okunması, zamanlayıcıların açılıp
kapanması, bir yeniden yükleme); bu, her adım ve her hata için bir testle sayılır; açılış hiçbir
görevi ya da zamanlayıcıyı başlatmaz, durdurmaz, beklemez. Zamanında yanıt vermeyen bir çağrı
systemd'ye bırakılır ve bilinmiyor sayılır; ardından hiçbir şey gönderilmez. Açılışın çözemediği
kayıt Tekrar dene için kalır. **Sınırda bırakılan bir çağrı iptal edilmez** (alpha.150 düzeltme
turu, olduğu gibi): systemd onu tutar ve kayıt yazıldıktan sonra da yerine getirebilir - orada
bırakılan bir açma zamanlayıcıları sonradan açabilir ve sonraki bir Tekrar dene'nin kapatmasını
geçebilir. Bunun için systemd'nin sınırı aşacak kadar takılması gerekir; kayıt o zaman görevlerin
nasıl çalıştığının bilinmediğini söyler ve systemd yeniden yanıt verdiğinde bir Tekrar dene durumu
yeniden okur. Aynı sınır yalnız systemd çağrılarını kapsar: `crontab` komutu ve `cron.allow`
yazımları onunla kesilmez.

**Panelin güncellemesi.** Görevlerin taşıması, geri alması ve "Görev dosyasını yeniden kur" (§9.4)
programların taşımasıyla aynı hakkı alır: panelin güncellemesi sırada ya da sürüyorken
(`update_running`), bir güncelleme kaydı okunamazken (`update_unreadable`) ya da başka bir taşıma
sürerken (`another_move`) aynı sözlerle reddedilir; biri sürerken de güncelleme reddedilir (§8.4).

**Tek basış, tek süre.** Bir basış önce sitenin zamanlanmış görevlerini, sonra programlarını
taşımanın 11 dakikası içinde taşır: programlar bölümü görevler bölümünün bıraktığını alır, hiçbir
zaman fazlasını değil. Bir saniyeden az kaldıysa başlatılmaz; basış sürenin dolduğunu söyler ve bir
sonraki basış için her programı adlandırır. **Görevler bölümünün kendisi bu süreyle kesilmez**
(alpha.150 düzeltme turu): adımları, systemd çağrıları ve yazılan her birimin denetimi
(`systemd-analyze verify`, görev başına iki) sonuna kadar çalışır. Tek süre görevler bölümünden
sonra gelenler için geçerlidir. Görevler bölümü tek başına panelin basış için beklediğinden
(12 dakika; buna yalnız yavaş bir systemd'de çok büyük bir crontab ulaşır) uzun sürerse basış
sonucun bilinmediğini söyler, Ajan ise görevler bölümünü bitirmeyi sürdürür ve taşımanın hakkını
tutar: sayfa yeniden basmadan önce yeniden okunmasını söyler; o arada bir basış başka bir taşıma
sürüyor diye reddedilir.

**Geri alma** ("Görevleri cron'a geri koy", yönetici): sunucu sahibinin kendi `/etc/cron.allow`
dosyası hesabı dışarıda bırakıyorsa (ya da `/etc/cron.deny` onu adlandırıyorsa), görev dosyası elle
değiştirilmişse (ya da yoksa), hesabın yeniden bir crontab'ı varsa ya da sitenin zamanlayıcılarının
durumu okunamıyorsa (sunucu sahibinin hangi görevleri kapattığı bilinemezdi), hiçbir şey değişmeden
reddedilir. **Geri alma, sunucu sahibinin kapattığını yeniden başlatmaz (alpha.150 düzeltme turu,
D-022):** geri alma çalıştığında zamanlayıcısı etkin olmayan bir görev - sunucuda kapatılmış
(`systemctl disable --now`), CelikPanel'in yazıp henüz açamadığı değil - crontab'a CelikPanel'in
duraklatılmış satırı olarak (`# DISABLED: <satır>`), tek ve sabit bir yorum satırının, `# CelikPanel:
the task below stays paused, as its timer was switched off on the server.`, altında geri gelir
(düzeltme turu 4: bir satırın üstüne iki kez yazılmaz); yanıt bu görevleri ve zamanlayıcılarını
adlandırır, Zamanlanmış görevler ekranı birini yeniden başlatır. Sayılan, zamanlayıcının
**etkin** olup olmadığıdır: etkin olup yalnız durdurulmuş (`systemctl stop`) bir zamanlayıcının
görevi cron'a çalışır bir satır olarak geri gelir (düzeltme turu 4, olduğu gibi); yalnız bir sonraki
açılışa kadar etkin (`enable --runtime`) ya da maskelenmiş olan kapatılmış sayılır ve duraklatılmış
geri gelir. Ekran bu yorumu hiçbir zaman bir
görevin açıklaması olarak göstermez (üstündeki açıklama görevin açıklaması kalır) ve görevi
duraklatılmış gösterir; ekrandaki her kaydetme yorumu dışarıda bırakır, görev orada yeniden
başlatılınca yorum gider. Ekranda duraklatılmış bir görev görev dosyasında zaten böyle bir
satırdır ve olduğu gibi geri gelir. Bunun dışında crontab baytı baytına görev dosyasınınkidir. Geri
alma adım adım günlüğe yazılır; crontab ile zamanlayıcılar hiçbir zaman ikisi birden açık ya da
ikisi birden yok olmaz:

| Ulaşılan adım | Anlamı | Ajan'ın açılışında |
|---|---|---|
| undo_planned | yazılacak crontab (görev dosyasının baytları, sunucuda kapatılmış görevler duraklatılmış) ve açık zamanlayıcılar kaydedildi | kaydedilen zamanlayıcılar yeniden açılır, cron yeniden kapatılır ("denenmedi") |
| timers_disabled | bu zamanlayıcılar kapatıldı (çalışan bir görev durdurulmaz) | aynısı |
| cron_opened | CelikPanel'in `cron.allow` dosyası hesaba yeniden izin veriyor | biriktirme dosyası kaydedilen crontab'ı tutuyorsa tamamlanır ("geri alındı"); yoksa yukarıdaki gibi geri döner |
| crontab_written | crontab yazıldı ve denetlendi: `crontab -l` taşımadan önce verdiği baytların tam aynısını verir | tamamlanır: zamanlayıcılar ve dosyalar kaldırılır ("geri alındı") |

Cron açıkken sitenin kendi kodunun yaptığı bir crontab hiçbir zaman silinmez: geri dönüş onu bırakır
ve sınırların dışında çalışıyor diye bildirilir (§9.4). Geri almanın yazdığı crontab doğrulanamazsa
yalnız tam olarak geri almanın yazdığını tutan biriktirme dosyası yeniden kaldırılır; başka her dosya
olduğu gibi bırakılır ve yanıtta adı söylenir (ikinci düzeltme turu). Bir geri dönüşte zamanlayıcılar
yeniden açılamazsa ya da crontab geri geldikten sonra zamanlayıcı dosyaları kaldırılamazsa kayıt
yukarıdaki gibi kalır; kart ve Şu anki sorunlar görevlerin nasıl çalıştığını söyler (çalışmıyor ya
da cron'dan).

### 9.4 Sunucu sahibi ve görev dosyaları (D-022)

- **Ekranda.** Yönetici taşınmış bir sitenin görevlerini Zamanlanmış görevler ekranında
  değiştirir; CelikPanel görev dosyasını yazar ve yalnız değişen zamanlayıcıları oluşturur.
- **Elle, görev dosyasında.** CelikPanel sahibin dosyasını korur ve uygular: zamanlayıcıları onu
  ekrandaki bir sonraki kayıtta ve panelin her açılışından sonra izler (yan kapılar adımı, görev
  dosyası zamanlayıcıları yapıldığından beri değişen siteyi yeniden oluşturur). CelikPanel'in sonraki
  kendi değişiklikleri `<dosya>.celikpanel-pending` olarak yanında bekler ve ekran bunu söyler.
  Dosyayı geri vermek için sahip bekleyen dosyayı onun üzerine taşır.
- **Kaybolan bir görev dosyası (düzeltme turu).** Sitenin zamanlayıcıları dururken eksik bir görev
  dosyası bildirilecek bir durumdur, tek bir satırdan yeniden kurulacak bir durum değil: ekrandaki bir
  değişiklik nedeniyle reddedilir (öteki bütün görevleri silerdi). Yönetici ekranda tek bir işlem
  alır, "Görev dosyasını yeniden kur": önce dosyanın ne tutacağını gösterir — CelikPanel'in
  zamanlayıcıları en son neyden yaptığının, Ajan'ın özel klasöründe saklanan kopyası — sonra yazar.
  **Hesabın bir crontab'ı varken** (elle yarım kalmış bir geri alma ya da sahibin değiştirdiği bir
  birim dosyasını bırakan bir geri koyma) görevler o crontab'dan çalışır: yeniden kurma ve ön izlemesi
  reddedilir (her görevi iki kez çalıştırırdı); ekran görevlerin yeniden crontab'dan çalıştığını
  söyler ve geride kalan zamanlayıcı dosyalarını adlandırır; sunucu sahibi onları kaldırır
  (`sudo systemctl disable --now $(systemctl list-unit-files --no-legend 'celikcron-<kimlik>-*.timer'
  | awk '{print $1}') && sudo rm -f <adı söylenen dosyalar> && sudo systemctl daemon-reload`;
  ekranın yanıtı dosyaları adlandırır).
  Yeniden kurma birim yazar ve systemd'yi yeniden yükler; bu yüzden panelin güncellemesi ya da bir
  taşıma sürerken reddedilir, o sürerken de güncelleme (§9.3); sitenin bir taşıma kaydı dururken de
  kendisi ve ön izlemesi reddedilir: o kaydın Tekrar dene'si önce sitenin görevlerini çözer
  (alpha.150 düzeltme turu). Okunamayan bir taşıma kaydı her sitenin yeniden kurulmasını reddeder
  ve sözler bunun bu sitenin değil, bu sunucudaki bir taşımanın bitmediğini söyler (düzeltme turu 4).
- **Yerel olarak, birimlerde.** Değiştirilmiş bir `celikcron-*` birimi korunur (D-031) ve ekran onu
  adlandırır. Sahibin durdurduğu ya da kapattığı bir zamanlayıcı (`systemctl disable --now`) öyle
  kalır: değişen bir görev zamanlayıcısını yalnız çalışıyorsa yeniden başlatır; geri alma da
  kapatılmış birinin görevini cron'a duraklatılmış olarak geri koyar (§9.3).
- **Yeniden bir crontab.** Taşınmış bir hesap için var olan bir crontab her açılışta ve ekranın ve
  kartın her okumasında doğrudan biriktirme klasöründen okunur (Debian ve Ubuntu'da
  `/var/spool/cron/crontabs/<hesap>`, Arch'ta cronie ile `/var/spool/cron/<hesap>`) ve satırları
  sınırların dışında çalışıyor diye adlandırılır (yalnız yöneticiye). Yalnız hesap onu kendisi
  kuramayacaksa sunucu sahibinin diye söylenir: CelikPanel'in kendi, değişmemiş `cron.allow` dosyası,
  taşıma hesabın crontab'ı olmadığını denetlediğinden beri hesabı dışarıda tutuyorsa ve dosya ondan
  sonra yazıldıysa. Yoksa sözler sitenin kendi kodunun yapmış olabileceğini ve nedenini (cron hesaba
  izin verdi) söyler. Varken geri alma reddedilir.
- **CelikPanel olmadan.** Zamanlayıcılar, hizmetler ve dosyalar yereldir: panel durdurulsa,
  kaldırılsa ya da lisanssız kalsa da çalışmayı sürdürürler. Panel gittikten sonra
  `/etc/celikpanel-cron/<kimlik>.crontab` dosyasını düzenlemek **hiçbir** zamanlayıcıyı değiştirmez
  (o dosyayı birimlere yalnız panel çevirir); sahip bir görevi kendi dosyalarında değiştirir: saatini
  `/etc/systemd/system/celikcron-<kimlik>-<n>.timer` içinde, komutunu
  `/etc/celikpanel-cron/<kimlik>.d/<n>.sh` içinde, ardından `systemctl daemon-reload` (yeni bir görev
  yeni bir zamanlayıcı ve hizmet çiftidir, `systemctl enable --now <zamanlayıcı>` ile açılır). Her
  görevin çalışması önce `/usr/lib/celikpanel-sandbox/sandbox-task-helper`'ı çağırır (SMTP engeli,
  §3); CelikPanel'in dosyalarını kaldırmak görevleri de durdurur: onları kaldıran sahip önce siteyi
  cron'a geri koyar. Bir siteyi elle cron'a geri koymak için **önce zamanlayıcılar kapatılır, sonra
  crontab yazılır** (ikisi asla birlikte açık olmaz), her adım yalnız bir öncekisi başarılıysa,
  hesabın zaten bir crontab'ı varsa hiçbir şey yapılmaz (düzeltme turu 4: üzerine yazılırdı):
  `sudo test ! -e /var/spool/cron/crontabs/<hesap> && sudo test ! -e /var/spool/cron/<hesap> &&
  sudo systemctl disable --now $(systemctl list-unit-files --no-legend 'celikcron-<kimlik>-*.timer'
  | awk '{print $1}') && echo <hesap> | sudo tee -a /etc/cron.allow >/dev/null && sudo crontab -u
  <hesap> /etc/celikpanel-cron/<kimlik>.crontab` (`crontab -u`'nun root için de çalışması için
  `/etc/cron.allow` hesaba izin vermelidir ve panel artık cron'u kapatmadığı için sonra da izin
  verir; ilk altı `#|` satırı ve başlık satırı CelikPanel'in yorumlarıdır; `/etc/cron.allow` yoksa
  sahip hesabı onun yerine `/etc/cron.deny`'den çıkarır), sonra birimleri, klasörü ve görev
  dosyasını kaldırın ve `systemctl daemon-reload` çalıştırın.
- **Panel kaldırıldıktan sonra kalanlar.** Taşınmış sitelerin zamanlayıcıları, bekletilenler de
  (sitenin sınır dosyası yokken bekletilmiş kalırlar, §9.2); SMTP engeli, gönderim ayrığıyla son
  verildiği gibi (§3); taşınmış hesapları ve sonradan açılan her hesabı, sahip adını ekleyene ya da
  dosyayı silene kadar dışarıda tutan `/etc/cron.allow`; kalıcı oturum kuralı; ve site hesaplarının
  hizmet yöneticisi maskeleri (§9.5).
- **alpha.149'a dönmek (sürüm geçişi).** Şema değişmez (yerleşim 81).
  - **Başarısız bir güncelleme, bu sürümün Ajan'ı başlamadan kendiliğinden geri döner** (§8.8):
    güncelleme bu bölümün hiçbir görev birimini, görev dosyasını, `/etc/cron.allow` dosyasını,
    kalıcı oturum kuralını, maskesini, görev yardımcısını ya da kaydını kurmaz (her birini Ajan
    sonra yazar); geri dönüş bunların hiçbirini bulmaz.
  - **Tamamlanmış bir güncelleme geri alınmaz** (§8.8): panel geri dönüş yolu sunmaz, sürümün
    `rollback.sh` betiği tamamlanmış bir güncellemeyi reddeder ve kurtarma aracı yalnız yarıda
    kalmış olanı bitirir. Aşağıdakiler, alpha.149 buna rağmen bu sürümün sitelerin görevlerini
    taşıdığı bir sunucuya geri getirilseydi yapacaklarıdır.
  - **Görevler sitelerin sınırları içinde zamanlayıcı olarak çalışmayı sürdürür.** alpha.149 hiçbir
    `celikcron-*` birimini, `/etc/celikpanel-cron` dosyasını ya da görev kaydını tanımaz; onları ne
    kaldırır ne değiştirir. Kendi sitesinin diliminde duran bir görev hizmeti alpha.149 için o dilimi
    adlandırmış sayılır; dilim dosyası ve sınırları kalır. Görev birimleri kendi yardımcılarını
    çağırır: `/usr/lib/celikpanel-sandbox/sandbox-task-helper`; alpha.149 onu ne yönetir ne kaldırır,
    bu yüzden görevler SMTP engelinin altında başlar.
  - **SMTP engeli ve koruyucusu.** alpha.149 ilk program yazışında kendi SMTP engeli dosyasını ve
    koruyucusunu geri yazar: gönderim ayrığı gider (görevler bu sunucu üzerinden e-posta
    gönderemez); koruyucusu bir `nft flush ruleset`'ten sonra görevleri ve bıraktıklarını yine ekler,
    ama süreçlerini okuyamadığı bir görev cgroup'unu atlar.
  - **Zamanlanmış görevler ekranı.** `/etc/cron.allow` (CelikPanel'in dosyası; alpha.149 onu ne
    yazar ne siler) taşınmış hesapları ve sonra açılan her hesabı dışarıda tutar: alpha.149'un ekranı
    `/etc/cron.allow` hesabı listelemediği için crontab'ın okunamadığını söyler, zamanlayıcıları
    göstermez ve bu hesaplara görev ekleyemez. `/etc/celikpanel-cron/<kimlik>.crontab` dosyasını
    düzenlemek artık hiçbir zamanlayıcıyı değiştirmez.
  - **Kalıcı oturum kuralı** (`/etc/polkit-1/rules.d/49-celikpanel-linger.rules`) ve **site
    hesaplarının hizmet yöneticisi maskeleri** kalır; alpha.149 bunları tanımaz.
  - **Geri almanın duraklatılmış olarak geri koyduğu görevin üstündeki yorum** (§9.3) alpha.149
    için sıradan bir yorumdur: Zamanlanmış görevler ekranı onu İngilizce olarak o görevin açıklaması
    diye gösterir (üstüne yazılmış açıklama artık görünmez) ve görev orada yeniden başlatılınca da
    tutar. Görevin kendisi duraklatılmış kalır ve eskisi gibi yeniden başlatılır; yorum satırını
    sunucu sahibi elle siler.
  - **O anda tutulan bir görev kaydını** alpha.149'un açılışı programsız bir taşıma olarak okur:
    çözülmüş sayar ve siler. Crontab kaybolmaz - `source_written` adımından sonra görev dosyası onu
    tutar, daha önce de biriktirme dosyası tutuyordu - ama sitenin taşımasının bitmediğini artık
    hiçbir şey söylemez; crontab boşaltıldıktan sonra durmuş bir taşıma o sitenin görevlerini
    çalışmaz hâlde bırakır.
  - **Elle, taşınmış her site için** (root olarak; `<kimlik>` sitenin kimliği, `<hesap>` hesabı):
    önce zamanlayıcılar, sonra crontab, hiçbir zaman ikisi birden açık değil, her adım yalnız bir
    öncekisi başarılıysa ve hesabın zaten bir crontab'ı varsa hiçbir şey yapılmadan: `sudo test !
    -e /var/spool/cron/crontabs/<hesap> && sudo test ! -e /var/spool/cron/<hesap> && sudo systemctl
    disable --now $(systemctl list-unit-files --no-legend 'celikcron-<kimlik>-*.timer' | awk
    '{print $1}') && echo <hesap> | sudo tee -a /etc/cron.allow >/dev/null && sudo crontab -u
    <hesap> /etc/celikpanel-cron/<kimlik>.crontab` (ilk başlık satırı
    ve altı `#|` satırı CelikPanel'in yorumlarıdır; `/etc/cron.allow` yoksa sahip hesabı onun yerine
    `/etc/cron.deny`'den çıkarır). Önerilen sıra yine önce bu sürümde her sitenin görevlerini
    cron'a geri koymaktır (her sitenin Genel Bakış sayfasında "Görevleri cron'a geri koy").

### 9.5 Bir sitenin kendi işleri için son kapılar

**`/etc/cron.allow`** taşınmış sitelerin hesaplarının kendi crontab'larını kurmasını engeller. R1'in
`at.allow` kurallarıyla yazılır (`cmd/agent/side_doors_cron.go`): yalnız yoksa ve yalnız bir site
taşındıktan sonra; önce root, sonra bugün crontab kullanabilen her hesap (`/etc/cron.deny` içinde
adı geçmeyen), taşınmış sitelerin hesapları, CelikPanel'in araç hesapları ve bir sitenin kimliğini
paylaşan her giriş hariç (crontab, çağıranın uid'inin passwd'deki ilk adına göre karar verir).
Henüz taşınmamış bir site izinli kalır ve R1'in CelikPanel'de yapılmamış satırları işaretlemesi onun
için çalışmayı sürdürür. CelikPanel'in dosyası, CelikPanel'in yazdığı gibi kaldıkça her açılışta ve
her taşıma ya da geri almadan sonra güncellenir; sahibin dosyası bayt bayt korunur ve içinde adı
geçen taşınmış bir hesap Şu anki sorunlar'da bir satır olur; sahibin CelikPanel'in dosyasını silmesi
geçerli kalır (Şu anki sorunlar, "Yeniden kapat" ile); hesaplar bir dizin hizmetinden geliyorsa
hiçbir şey yazılmaz ve bu söylenir. Dosya bir hesabı dışarıda bıraktıktan sonra da hesabın var olan
crontab'ı çalışır (F1): taşıma onu kendisi boşaltır. Sahibin sonradan açtığı bir hesap, bir sonraki
Panel açılışından itibaren `crontab` kullanabilir (CelikPanel'in dosyası, `at.allow` gibi, o zaman
güncellenir); o zamana kadar ya da panel olmadan sahip adını dosyaya ekler ya da dosyayı siler —
dosyanın başlığı bunu söyler.

**Kalıcı oturum** polkitd kurulu olan yerde kapatılır: `/etc/polkit-1/rules.d/49-celikpanel-linger.rules`,
çağıran sistemin sahip olduğu bir yönetici grubunda değilse (`sudo`, `admin` ve `wheel` içinden;
Debian 13 ve Ubuntu 24.04'te `sudo`) `org.freedesktop.login1.set-self-linger` için "bir yöneticinin
parolası" yanıtını verir; CelikPanel'in oluşturma başlığını taşır ve ne yaptığını, nasıl geri
alınacağını kendi sözleriyle söyler (dosyayı silin; polkit değişikliği hemen okur). Yalnız bu üç
grup adı, `/etc/group`'un adlandırdığı haliyle sayılır: yöneticileri başka bir gruptan (örneğin bir
LDAP ya da SSSD grubundan) gelen bir sahip onlar için `sudo loginctl enable-linger <ad>` çalıştırır
ya da o grubu kurala ekler (dosya o zaman sahibinin olur ve CelikPanel onu korur); kuralın başlığı
bunu söyler. Sahibin değişikliği korunur; sahibin silmesi geçerli kalır (Şu anki sorunlar, "Yeniden kapat"). polkitd
olmadan systemd-logind zaten kalıcı oturumu yalnız root'a açtırır (F3). Ubuntu 22.04'te (polkit
0.105) kural dosyası okunmaz: adım kalıcı oturumu kapatılmamış diye bildirir. **Zaten kalıcı
oturumda olan hesaplar öyle kalır**: Şu anki sorunlar onları bitiren komutla adlandırır
(`loginctl disable-linger <hesap>`); hiçbir şey kendiliğinden kaldırılmaz.

**Bir site hesabının SFTP girişindeki kendi hizmet yöneticisi kapatılır (ikinci düzeltme turu).**
Debian 13 ve Ubuntu 24.04'te ölçüldü: bir site hesabının SFTP girişi `UsePAM yes` ve `pam_systemd`
ile sshd'den geçer; bu, `user@<uid>.service`'i `user.slice` içinde, sitenin diliminin ve SMTP
engelinin dışında başlatır; sitenin kendi kodu orada, bir oturum açık kaldıkça kendi birimlerini
çalıştırabilirdi (`~/.config/systemd/user` altına bırakılan birimler ya da oturum açıkken
`systemd-run --user`). `user@<uid>.service` maskelendiğinde SFTP girişi yine çalışır,
`/run/user/<uid>` yine yapılır ve hiçbir yönetici başlamaz. Bu yüzden her site hesabının uid'i bir
maske alır: `/dev/null`'a bağlanan `/etc/systemd/system/user@<uid>.service`. Bu, CelikPanel'in kendi
bağlantısıdır; bu bölümün öteki dosyaları gibi kaydedilir, bir site açılırken ve var olan siteler
için her Panel açılışından sonraki adımda yazılır (ardından `systemctl daemon-reload`) ve uid artık
bir site hesabına ait olmadığında (sitesi silindiğinde) kaldırılır. Maske yazıldığında açık olan bir
oturum yöneticisini bitene kadar tutar. root'a ya da bir yönetici hesabının (`sudo`, `admin` ya da
`wheel` üyesi) paylaştığı bir uid'e asla konmaz. O adda CelikPanel'in olmayan bir dosya ya da bağlantı
sunucu sahibinindir: korunur ve Şu anki sorunlar'da onu kapatan komutla adlandırılır; sahibin
CelikPanel'in bağlantısını kaldırması geçerli kalır ve aynı biçimde adlandırılır; yazılamayan bir maske
de adlandırılır. Panelin yapılandırdığı FTP hiçbir yönetici başlatmaz (ölçüldü). **Panel kaldırıldıktan
sonra maskeler kalır**; sahip birini `systemctl unmask user@<uid>.service` ile kaldırır.

**Bir site hesabının bu adımdan sonra hâlâ çalışır tutabildikleri**: sitesi taşındıktan ve polkitd
(ya da hiç polkitd olmaması) yukarıdaki gibi olduktan sonra kendisine ait yeni hiçbir şey —
crontab yok, `at` işi yok (R1), kalıcı oturumda kullanıcı yöneticisi yok, SFTP girişinde kullanıcı
yöneticisi yok. PHP'si (R3'e kadar) ve programları CelikPanel'in başlattığı yerde çalışır; daha önce
kalıcı oturum açmış bir kullanıcı yöneticisi sahip bitirene kadar, biten bir görevin geride bıraktığı
bir süreç de yönetici bitirene kadar sitenin sınırları içinde çalışmayı sürdürür (§9.2).

### 9.6 Bir site hesabının giriş oturumları sitenin sınırları içinde (17 Aralık 2026)

**Açık olan.** Bir site hesabının SSH ya da SFTP girişi `UsePAM yes` ve `pam_systemd` ile sshd'den
geçer: süreçleri (kabuk, başlattığı her komut ve yüklenmiş program, SFTP sunucusu) sitenin diliminde
değil, `user.slice` altındaki `user-<uid>.slice/session-<n>.scope` içinde yaşar. Bu değişikliğe kadar
SSH hakkı verilmiş bir hesap bu yüzden yüklenmiş programları sitenin sınırları dışında çalıştırıyordu
(tek sınır, dağıtımın bütün hesapların oturumları için sunucunun süreç sınırının `TasksMax=33%`'üydü).

**Şimdi geçerli olan.** Sitesinin sınırları olan her site hesabı için (ajan sitenin sınırlarını,
onları tutabilen bir sunucuda alır: dilim dosyasının yazıldığı koşulun aynısı) systemd'nin o hesabın
oturumları için kendi birimi `user-<uid>.slice`, CelikPanel'in kendi ek dosyasıyla sitenin dilimiyle
aynı üç sınırı taşır:
`/etc/systemd/system/user-<uid>.slice.d/40-celikpanel-site-limits.conf`:

```
[Slice]
MemoryMax=<sitenin belleği>M
MemorySwapMax=0
TasksMax=<sitenin süreç ve iş parçacıkları>
CPUQuota=<sitenin işlemci payı>%
```

Hesabın SSH ve SFTP oturumlarında çalıştırdığı her şey birlikte sitenin sayılarıyla sınırlıdır:
bellek sınırında çekirdek süreçlerinden birini durdurur, süreç sınırında yeni süreç ya da iş parçacığı
başlamaz, işlemci sınırı onu yavaşlatır. **Bu, sitenin diliminin yanında ayrı bir paydır**:
oturumların kullandığı ile sitenin programlarının kullandığı toplanmaz, her biri sitenin sayılarına
kadar kullanabilir. Hiçbir şey taşınmaz: ajan hiçbir süreci taşımaz, girişe hiçbir komut zorlanmaz,
PAM değiştirilmez. Sistemin kendi birimi ve kendi ayarlarıdır; panel durdurulduğunda ya da
kaldırıldığında çalışmayı sürdürür (D-022) ve `systemctl cat user-<uid>.slice` onu gösterir. Dosyanın
başlığı ne olduğunu, CelikPanel'in yazdığını ve onu kaldıran tek komutu söyler; uid'i ve sitenin
numarasını adlandırır, hesabı ya da alan adını asla (her yerel hesap onu okuyabilir).

- **Ne zaman yazılır.** Bir site açılırken (isteğin sınırlarından); her Panel açılışından sonra yan
  kapılar adımıyla, Panel'in sınırlarını gönderdiği her site için, böylece alpha.170'ten güncellenen
  bir sunucu sahibin hiçbir işlemi ve yeniden kurulum olmadan onu alır; ve sınırlar her değiştiğinde
  yeniden (dilim dosyalarını yazan aynı çağrı; henüz dilim dosyası olmayan bir site de ek dosyayı
  alır). SSH hakkı olmayan bir hesap da alır: SFTP oturumları aynı birime düşer ve hak sonradan
  verilebilir.
- **Ne zaman kalkar.** uid artık bir site hesabına ait olmadığında (ya da bir yönetici hesabı onu
  paylaşmaya başladığında): site silinirken ve sonraki her geçişte. Panelin bir sitenin sınırlarını
  kaldırmanın yolu yoktur (sitenin her anahtarı, kendi aralığı içinde, sunucunun ya da kodun
  varsayılanına döner); başka bir kaldırma yoktur.
- **Ek FTP/SFTP girişleri** ([FTP-LOGINS.md](FTP-LOGINS.md)) sitenin uid'ine sahiptir: SFTP
  oturumları aynı birime düşer ve kendi dosyaları olmadan bu payı paylaşır. FTP oturumları vsftpd'nin
  kendi biriminde, bu payın dışında kalır; müşterinin hiçbir programını çalıştırmazlar.
- **Sahibin hakları (D-031)**, dilim dosyasında ve hizmet yöneticisinin maskesinde olduğu gibi: o
  klasördeki başka bir dosya sahibindir ve dokunulmaz (systemd ek dosyaları adlarına göre okuduğundan,
  adı sonra sıralanan CelikPanel'inkini geçer); sahibin değiştirdiği CelikPanel dosyası korunur ve
  söylenir, CelikPanel'in metni yanında systemd'nin okumadığı `.celikpanel-pending` olarak bekler;
  sahibin onu silmesi geçerli kalır ve söylenir; bir yönetici hesabının (`sudo`, `admin` ya da `wheel`
  üyesi) paylaştığı bir uid'e ya da root'a asla yazılmaz. Her dosya §9.5'in öteki dosyaları gibi
  kum havuzu kaydına yazılır (tür `site_session_limits`). Sahibin o birimde kendi yaptığı
  `systemctl set-property user-<uid>.slice ...` ayarı, belirlediği anahtarlarda CelikPanel'in
  dosyasını geçer (`50-<Anahtar>.conf` dosyaları `40-celikpanel-site-limits.conf`'tan sonra
  sıralanır) ve adım bunu söyler: çalışan bir birimi geri okuduğunda (aşağıdaki açık oturum
  maddesi) hesabı adlandırır ve başka bir ek dosyanın karar verdiğini söyler.
- **Bir sitenin sınırlarını tutamayan sunucu** (birleşik cgroup hiyerarşisi yok ya da bellek, pids
  veya cpu denetleyicisi eksik) ek dosya almaz: sitenin sınırlarının kendi uyarısı bunu kapsar ve
  yeni hiçbir şey vaat edilmez.
- **Sayılar değişirken açık olan bir oturum onları kesilmeden alır.** systemd 257'de yeniden okuma,
  bir sitenin diliminde olduğu gibi (§8.2), değişen bir ek dosyayı yüklü bir birime uygulamaz
  (aşağıda ölçüldü): adım o zaman systemd'nin geçerli değerlerini `systemctl set-property --runtime`
  ile çalışan birime uygular, o çağrının yaptığı çalışma zamanı dosyalarını kaldırır ve systemd'nin
  uyguladığını geri okur. Dosyanın sayılarından farklı olan bir birim (başka bir ek dosya karar verir
  ya da çekirdek onları almadı) günlükte ve adımın yanıtında (`session_limits`) söylenir; sitenin
  sınırlarının durumunda oturumlara yer yoktur ve yeni bir ekran yoktur. Yüklü olmayan bir birim
  dosyayı hesabın bir sonraki girişinde alır.
- **Elle kaldırmak:** `rm /etc/systemd/system/user-<uid>.slice.d/40-celikpanel-site-limits.conf && systemctl daemon-reload`.
  systemd 257'de zaten açık olan bir oturum, hesap yeniden girene ya da oturumları bitene kadar
  sayıları tutar. Panel kaldırıldıktan sonra ek dosyalar kalır.

**Bir oturum için hâlâ farklı olan.** Bir oturum sitenin birimlerinden biri değildir: birimlerin dar
görünümüne (§2.3: tek gizli yollar listesi, hesabın süzülmüş `/etc/passwd` ve `/etc/group`'u, yalnız
kendi süreçleri) değil, hesabın kendi köküne ([FILE-ACCESS-VIEW.md](FILE-ACCESS-VIEW.md)) kapatılır ve
birimlerin sistem çağrısı kuralları (§1: `SystemCallFilter=` kümesi, io_uring yok) ona uygulanmaz.

**17 Aralık 2026'da ölçüldü** (WSL konuğu, Debian 13, systemd 257.13, çekirdek 6.18; atılacak bir
hesap, 127.0.0.1 üzerinde `UsePAM yes` ile kendine ait bir sshd'ye giriş yaparak; ek dosya 200 MB,
40 süreç ve %20; `user@<uid>.service`, §9.5'in bıraktığı gibi maskeli):

| Denetim | Görülen |
|---|---|
| Giriş | oturum `0::/user.slice/user-5002.slice/session-c3.scope` içinde; systemd `MemoryMax=209715200`, `TasksMax=40`, `CPUQuotaPerSecUSec=200ms`; çekirdek `memory.max` 209715200, `pids.max` 40, `cpu.max` `20000 100000` |
| Oturumda 400 MB ayırmak | durduruldu, çıkış 137; çekirdek: `oom-kill:constraint=CONSTRAINT_MEMCG,...,oom_memcg=/user.slice/user-5002.slice,...` ve `Memory cgroup out of memory: Killed process ... (python3)`; konuk çalışmayı sürdürdü |
| Bir fork döngüsü | `fork refused after 36 children: Resource temporarily unavailable` (oturumun kendi süreçleriyle 40) |
| 6 sn iki meşgul döngü | 1218 ms işlemci (%20), 81 dönemin `nr_throttled 78`'i |
| SFTP | `pwd` ve `ls` çalıştı |
| Birim süreç sınırındayken giriş | anahtar kabul edilir, sonra sshd `fatal: fork of unprivileged child failed` yazar ve istemci `Connection reset by peer` der; SFTP de aynı |
| Bir oturum açıkken sayılar değişti (300 MB, 60, %30) | systemd onları hemen gösterdi; çekirdek `daemon-reload`'dan sonra 200 MB, 40 ve %20'de kaldı; `systemctl set-property --runtime`'dan sonra 300 MB, 60 ve %30 tuttu, çalışma zamanı dosyaları kaldırılıp systemd yeniden okuduktan sonra da tuttu; oturum açık kaldı |
| Ek dosya kaldırıldı ve yeniden okundu | systemd `MemoryMax=infinity`, `TasksMax=41413` (dağıtımın %33'ü); çekirdek itme ya da sonraki girişe kadar önceki sayıları tuttu |
| Maskeyle | `LoadState=masked`, yönetici yok; `systemd-run --user`: `Failed to connect to user scope bus via local transport: No such file or directory`; `loginctl enable-linger`: `Could not enable linger: Access denied` (polkitd yok); `at`: `You do not have permission to use at.`; `crontab -l`: `You (r6sacct) are not allowed to use this program (crontab)` (`/etc/at.allow` ve `/etc/cron.allow` hesabı adlandırmazken) |
| Oturumun içinden öteki çıkış yolları | `systemd-run --scope`: `Failed to start transient scope unit: Access denied`; logind'e (`SetUserLinger`) ve systemd'ye (`StartTransientUnit`) `busctl` çağrıları: `Call failed: Access denied` (polkitd yok) |
| Çift fork'lu `nohup setsid`, sonra oturum bitti | geride kalan süreç `0::/user.slice/user-5002.slice/session-c16.scope` içinde (kapanan oturum), birimin sınırları altında kaldı |

Ölçülmeyen: Ubuntu 24.04 (systemd 255'i değişen bir dilim dosyasını yeniden okumada uygular, §8.1,
bu yüzden itme orada hiçbir şey değiştirmemelidir), Ubuntu 26.04 (daha yeni systemd'sinin yüklü bir
birimi yeniden okuması ölçülmedi) ve Arch; yukarıdaki çıkış yolları polkitd kuruluyken (orada
kalıcı oturumu §9.5'in kuralı kapatır; ötekiler polkit'in varsayılanlarıyla bir yöneticinin parolasını
ister); panel üzerinden gerçek bir site hesabı (betadan önceki
gerçek sistem denemesi).

## 10. Sitenin kendi PHP hizmeti

*2 Aralık 2026, iki bağımsız incelemeden sonra düzeltildi (3 Aralık 2026) · Yalnız bileşen
olarak test edildi, gerçek bir sistemde henüz kanıtlanmadı: bunun için hiçbir PHP-FPM, nginx ya
da birim başlatılmadı (deneme konuğunda php-fpm kurulu değil). Debian 13 ve Ubuntu 24.04
üzerindeki denetim henüz yapılmadı.*

**Hangi siteler.** Bu sürümden itibaren oluşturulan bir PHP sitesi (PHP türüyle eklenen bir alan
adı, bir içe aktarmanın oluşturduğu site, türü PHP'ye çevrilen site) PHP'sini dağıtımın ortak
`php<sürüm>-fpm` havuzu yerine kendine ait bir hizmette çalıştırır. Var olan siteler ortak
havuzda kalır; bu sürüm onları taşımaz. Bir sitenin sınırlarını tutamayan sunucu (bellek, pids ve
cpu denetleyicileriyle birleşik cgroup hiyerarşisi yok) yeni sitelere ortak havuzu vermeye devam
eder ve Ajan'ın günlüğü nedenini yazar. Sitenin biçimini tek kaynak olarak kaydı
(`sites.php_fpm_socket`) söyler: kendi soketi, kendi hizmeti demektir.

**Dosyaları** (yerel; sahip onları panel olmadan çalıştırabilir):

- birim `/etc/systemd/system/celikphp-<kimlik>.service` (`0644`), D-031 mühürlü başlık;
  `ExecStart=/usr/sbin/php-fpm<sürüm> -F -O -y /etc/celikpanel-php/<kimlik>.conf`;
- yapılandırma `/etc/celikpanel-php/<kimlik>.conf`, `root:<site grubu> 0640` olarak oluşturulur,
  yalnız bir `[global]` ve bir `[site<kimlik>]` havuzu; `/etc/celikpanel-php` klasöründe durur,
  yazıcı yazmadan önce bu klasörü açıkça `root:root 0711` yapar (ya da onarır): Ajan'ın
  `UMask=0027` ayarı onu `0750` yapardı ve hiçbir site hesabı içinden geçemezdi; kimse onu
  listelemez; orada gerçek klasör olmayan ya da root'un olmayan bir klasör nedeniyle reddedilir;
- soket: ana süreç `/run/celikphp/<kimlik>/fpm/php.sock` yolunu dinler (`listen =`), `0660`,
  yalnız web sunucusunun hesabına erişim listesiyle, site hesabına verilen tek klasörde, `fpm`
  (kip `0711`). Birimin başlangıçtan önceki root adımı (`ExecStartPre=+… php-socket-prepare`,
  aşağıda) o klasörü ve üstündekileri (root'un) yapar; birim systemd'den çalışma klasörü istemez
  ve tek yazılabilir yol olarak `/run/celikphp/<kimlik>`'i adlandırır
  (`ReadWritePaths=-/run/celikphp/<kimlik>`). Birimin başlangıçtan sonraki root adımı
  (`ExecStartPost=+… php-socket-lock`, aşağıda) `fpm`'i `root:root 0711` yapar, denetler ve
  ancak ondan sonra soketi root'un klasöründe `/run/celikphp/<kimlik>/php.sock` olarak yayımlar: nginx'in, panelin kaydının ve her
  root okuyucunun kullandığı yol budur, alpha.155'ten beri değişmedi. `ExecStopPost=+…
  php-socket-unpublish` onu her durdurmada kaldırır;
- birimin başlangıçta çağırdığı her şey, hiçbir önceki sürümün yazmadığı, değiştirmediği ya da
  silmediği iki addadır: yardımcı `/usr/lib/celikpanel-sandbox/sandbox-site-helper` (bağlama,
  SMTP engelinin `egress-add`/`egress-remove` adımları, soket adımları) ve bağlama şablonu
  `/etc/systemd/system/celikpanel-sitebind@.service`. Bunları yalnız `celikphp-*` ve
  `celiktool-*` kullanır; başka her birim `sandbox-helper` ve `celikpanel-sandbox@` ile kalır.
  Ajan, sunucuda bulunan her yardımcı kopyasını kendi başlangıcında bir kez kendi derlemesine
  getirir (3 Aralık 2026'dan beri; önceden yalnız bir sonraki koruma değişikliğinde, bu yüzden
  bir güncellemeden sonra o zamana kadar her birim başlangıcı önceki derlemenin yardımcısını
  çalıştırıyordu): aynı olan kopya yeniden yazılmaz, CelikPanel'in önceki kopyası değiştirilir,
  sahibin oraya koyduğu dosya korunur, orada olmayan kopya bir sonraki koruma değişikliğine
  bırakılır.

Sitenin hesabıyla, sitenin dilimi `celiksite_<kimlik>.slice` içinde (belleği, görevleri ve işlemci
payı sitenin sınırlarına sayılır; birimin kendi sınırı yoktur), §1'deki site korumasıyla ve PHP için
beş farkla çalışır: `UMask=0022` (yüklenen dosyalar web sunucusunca okunabilir kalır),
`PrivatePIDs=` yok, `RestrictSUIDSGID=` yok (uygulamaları sitenin set-group-ID belge
klasörlerinde klasör açar; nedeni ve geçerli olmaya devam edenler: §1, "Hesap"), sitenin bütün ev dizini boş barındırma ağacına bağlanır ve §1'in yollarına ek
olarak sistem veri yolu `/run/dbus` gizlenir (onun üzerinden her yerel hesap her birimin
özelliklerini okur; PHP-FPM'in, sitenin kodunun ya da bir adımın ihtiyaç duyduğu hiçbir şey ondan
geçmez: hesap aramaları `/etc/passwd` ya da systemd'nin userdb'sini, ad aramaları
`/etc/resolv.conf` ya da resolved'ın kendi soketini, hazır olma bildirimi notify soketini, posta
sendmail programını kullanır; diğer türler bu turda veri yolunu korur). Bir ev dizininin tamamını
yalnız `celikphp-*` birimi ve sitenin araç adımı `celiktool-*` (§10.1) bağlayabilir; yardımcı başka
her birimi reddeder. `SocketBindDeny=any` (çekirdeğin uyguladığı yerde): PHP'si hiçbir portu
dinlemez. SMTP engelinin listesindedir (§3).

**Soketin klasörleri, ana süreç başlamadan önce.** Birim systemd'den çalışma klasörü istemez
(Debian 13 ve Ubuntu 24.04'te ölçüldü: `RuntimeDirectory=` ile systemd o klasörü her adımın
görünümünde ayrıca bağlar, bu yüzden aşağıdaki yayımlama "invalid cross-device link" ile
reddedilir; ve bir yeniden yükleme `fpm`'i hesaba geri verir ve soketin erişim listesini kaldırır,
böylece web sunucusu bir sonraki başlatmaya kadar reddedilir). Birim tek yazılabilir yol, tek
bağlama olarak `/run/celikphp/<kimlik>`'i adlandırır (`ReadWritePaths=-/run/celikphp/<kimlik>`;
`-` klasör henüz yokken başlatmanın sürmesini sağlar, çünkü systemd hizmetin görünümünü
aşağıdaki adım klasörü yapmadan önce kurar). Root adımı `ExecStartPre=+… php-socket-prepare
--site=<kimlik>`, tanımlayıcılarla ve hiçbir bağlantı izlemeden: eksiklerse `/run/celikphp`'yi
ve `/run/celikphp/<kimlik>`'i `root:root 0755` yapar (ikisi de klasör, root'un ve başka kimsenin
yazamadığı olmalıdır; başka her durum reddedilir ve içindeki hiçbir şeye dokunulmaz); orada
kalmış yayımlanmış bir `php.sock`'u kaldırır; `fpm`'i yapar ya da orada olan bir `fpm`'i (bir
klasör, bağlantı değil; root'un ya da birimin hesabının) alır ve boşaltır: önceki bir
başlatmanın bıraktığı soketi ve klasör onlarınken sitenin programlarının oraya koyduğu her şeyi
(dosyalar ve bağlantılar kaldırılır, asla izlenmez; içindeki her klasör yalnız en çok 4 düzey
derinlikte ve bütün düzeyleriyle 256 girdiye kadar, yoksa adım reddeder, o klasörün adını verir ve sunucunun
yöneticisi onu bir sonraki başlatmadan önce sunucuda kaldırır); sonra `fpm`'i birimin hesabına ve
onun grubuna verir, `0711`. Hesabı birimden okur (`User=`) ve çalışan bir süreç gerektirmez;
başka hiçbir sitenin klasörüne dokunmaz. Retleri ve başarısızlıkları başlatmayı, başlangıçtan
sonraki adımla (aşağıda) aynı çıkış durumlarıyla (ret için `3`, başka durumda `1`) ve hizmetin
günlüğünde aynı türden satırlarla düşürür; Uygula böyle bir başlatmayı "başlatılmadı" olarak
bildirir, nedenini günlük söyler. Yeniden açılıştan sonra `/run` boştur: bu adım her şeyi yeniden
yapar ve hizmet panel olmadan sistemle başlar. SMTP engelinin `egress-add` adımından sonra
çalışır; ikisi farklı şeylere dokunur (engelin tablosu, soket klasörü), hiçbiri diğerinin
yaptığını okumaz ve birinin başarısızlığı başlatmayı düşürüp iki durdurma adımını da çalıştırır,
bu yüzden sıraları hiçbir şeyi değiştirmez.

**Soketin root adımı ve nginx'in neden hesabın sahip olduğu bir klasörü hiç kullanmadığı.** Ana
sürecin bağlanmasıyla herhangi bir root adımı arasında dinleme klasörü `fpm` sitenin kodunundur: kod
`php.sock`'un adını değiştirip yerine başka bir havuzun soketine bağlantı koyabilir ve bir
denetimden önce gerçeğini geri koyabilir (incelemede bulundu, 3 Aralık 2026). Bu yüzden nginx, panelin
kaydı ve hiçbir root okuyucu o klasörü kullanmaz: onlar `/run/celikphp/<kimlik>/php.sock` adını
kullanır; bu, root'un klasöründe yalnız adımın yaptığı bir addır. Başlangıçtan sonraki adım,
tanımlayıcılarla ve hiçbir bağlantı izlemeden: `/run/celikphp`'yi ve `<kimlik>`'i açar; bunlar
root'un olmalı ve başka kimse yazamamalıdır (başlangıçtan önceki adım öyle yapar; onları kim
yapmış olursa olsun başka her durum reddedilir ve içlerindeki hiçbir şeye dokunulmaz); orada kalmış yayımlanmış bir `php.sock`'u,
ne olursa olsun, kaldırır (onu oraya yalnız root koyabilir), böylece reddedilen bir başlatma nginx'e
hiç yol bırakmaz; `fpm`'i açar (hesabın ya da zaten root'un `0711`'i) ve önce `root:root 0711`
yapar (böylece hesap denetimle yayımlama arasında oradakini değiştiremez; `fpm` bundan sonra,
bir sonraki başlatmanın başlangıçtan önceki adımı onu yeniden hesaba verene kadar root'un `0711`'i
kalır: yeniden yükleme hiçbir adım çalıştırmaz ve hiçbir sahibi değiştirmez, soket erişim
listesini korur; sınırın dayandığı şey root'un klasöründeki yayımlanmış addır, yani burada denetlenen soketin ta kendisi; hesap onu ne yeniden adlandırabilir ne de
değiştirebilir); orada tam bir girdi
olduğunu denetler: `php.sock`, birimin hesabına ait bir soket (bağlantı değil); kilitli klasörün
tanımlayıcısı üzerinden ona root olarak bağlanır ve dinleyenin kimliğini çekirdekten okur (birimin
hesabıyla birimin ana süreci; hiçbir şey gönderilmez); sonra onu yayımlar: aynı soketin
`<kimlik>/php.sock` olarak sert bağlantısı (`linkat`, hiçbir bağlantı izlenmez), geri okunup aynı
aygıt ve düğüm olduğu doğrulanır. Başka her durum adımı, nedeni hizmetin günlüğünde yazılı olarak
düşürür (sitenin PHP'si hatayla cevap verir, başka hiçbir sitenin PHP'sine ulaşılmaz; kim işlem
yapar: sunucunun yöneticisi; sitenin PHP sürümünün yanındaki Uygula başarısız durumu temizleyip
hizmeti yeniden başlatır; sunucuda önce `systemctl reset-failed celikphp-<kimlik>`, sonra
`systemctl restart celikphp-<kimlik>`, çünkü başlatma sınırına ulaşıldıktan sonra yalın bir
yeniden başlatma reddedilir; soket yayımlanmadan önce yeniden denetlenir ve paneldeki satır bir
sonraki okumada kalkar; satır sitenin kendi kodunu yalnız reddedilen şey hesabın kendi `fpm`
klasöründeki bir girdiyse anar, yoksa adını verdiği klasörü yalnız root'un değiştirdiğini söyler);
böylece başlatma başarısız olur ve hiçbir şey yayımlanmaz. Ret kendine ait `3` durumuyla çıkar;
denetleyemeyen adım `1` ile çıkar, yoldaki bir klasörü eksik bulan adım da öyle: yalnız bir
klasörün yerindeki bağlantı ya da klasör olmayan bir şey rettir (3 Aralık 2026). Başarısız bir başlatma ya da
yeniden başlatmadan sonra Uygula adımın sonucunu birimden okur (`systemctl show <birim>
--property=ExecStartPost`, `code=exited ; status=3`) ve "başlatılmadı" değil, adımın reddettiğini
söyler (`php_service_socket_unsafe`: panelin "reddedildi" cevabı; yönetici için adımın nedeniyle,
müşteri için de yönetici bunu gidermeden yeniden basmanın işe yaramadığıyla).
`ExecStopPost=+… php-socket-unpublish` yayımlanmış adı her durdurmada, yeniden
başlatmada ve reddedilen başlatmada kaldırır (yoksa sorun değil; her zaman 0 ile çıkar ve ne
yaptığını söyler); böylece nginx o zaman "böyle bir dosya yok" (`502`) alır, asla başka bir soketi
değil; sonra, tanımlayıcıyla ve hiçbir bağlantı izlemeden, `fpm/php.sock`'u (ne olursa olsun) ve
boşsa `fpm`'in kendisini kaldırır; `fpm` içindeki başka her şey bir sonraki başlatmanın
başlangıçtan önceki adımına bırakılır (satırı bunu söyler). Böylece durmuş bir hizmet, durmuş ve
devre dışı bırakılmış olan da, root'un `<kimlik>`'ini bırakır (`root:root 0755`, `fpm` başka
girdiler tutmadıysa boş): bu beklenen durumdur, kusur değildir; sitenin silinmesi onu kaldırır,
başarısız bir oluşturma da. Yayımlamadan önce (süren bir başlatma) ve reddedilen bir adımdan sonra ziyaretçi nginx'in `502`'sini
alır. Her root okuyucu bağlanmadan önce yayımlanmış yolu denetler (Ajan'ın FPM yoklaması, dakikalık
okuma): klasörü root'un ve başka kimsenin yazamadığı, girdi sitenin hesabının bir soketi; oradaki bir
girdiyi yalnız root değiştirebilir, böylece denetlendiği gibi kalır. Reddedilen denetim kendi
nedenidir, asla "cevap vermiyor" değildir. Yeniden yükleme (`USR2`) ana süreci yeniden çalıştırır, o
da dinleyen soketini korur: hiçbir şey yeniden bağlanmaz ve yayımlanmış ad aynı soket kalır (kod
yeniden yükleme çalıştıramaz; laboratuvar bunu ve bir yeniden yüklemeden sonra `fpm`'in hâlâ
root'un `0711`'i olduğunu, soketin erişim listesini koruduğunu ve nginx'in sitenin PHP'sine hâlâ
ulaştığını kanıtlar).

**Onu ne korur, yaşamı.**

- *Yeniden açılış ve ortak hizmetin başlatılması:* `[Install] WantedBy=multi-user.target
  php<sürüm>-fpm.service`. Sistemle başlar; sürümün ortak hizmetinin başlatılması (sahibin
  durdurup başlatması, bunu yapan bir paket adımı) da onu yerel olarak başlatır. `systemctl
  disable celikphp-<kimlik>` (sahibin seçimi, güvenlik acil durumu) iki bağlantıyı da kaldırır.
  Birimin başlığı onu neyin başlatıp durdurduğunu tek satırda söyler.
- *`PartOf=php<sürüm>-fpm.service`* (asla `Requires=` ya da `BindsTo=`): ortak hizmetin sahip ya da
  paket yükseltmesi tarafından durdurulması veya yeniden başlatılması o sürümün çalışan site
  hizmetlerine taşınır. Durmuş ve devre dışı bir hizmeti ortak hizmet asla başlatmaz.
- *Başlatma sınırı* (3 Aralık 2026): on dakikada on başlatma
  (`[Unit]` içinde `StartLimitIntervalSec=600`, `StartLimitBurst=10`; diğer bütün türler beş
  dakikada beşte kalır). Ortak hizmetin her yeniden başlatılması, o sürümün çalışan her site
  hizmeti için bir başlatma sayılır; beş dakikada beş, ortak hizmetin beş yeniden başlatılmasından
  sonra bir sürümün bütün sitelerini durdurabilirdi. Kendi başlatması sürekli başarısız olan
  hizmeti sınır yine durdurur (hemen reddedilen biri yaklaşık yarım dakika sonra). CelikPanel'in
  kendi her yeniden başlatmasından önce başarısız durum ve başlatma sayısı temizlenir
  (`systemctl reset-failed`; sınırın kendisi kalır): Uygula, sürüm değişikliği, bir sunucu
  değişikliğinde yeniden yüklemeyi reddedenin yeniden başlatılması ve panelin ortak hizmeti
  yeniden başlatması (o sürümün her site hizmeti için). CelikPanel'in yapmadığı yeniden
  başlatmalar (sahibin, bir paket yükseltmesinin) ve sürümsüz tek PHP-FPM hizmetinin bir paket
  adımından sonraki yeniden başlatılması temizlenmez: on dakikada ondan fazlasından sonra sitenin
  hizmeti durur, "Şu anki sorunlar"da bir satırdır ve Uygula (ya da `systemctl reset-failed`,
  sonra `systemctl restart`) onu yeniden başlatır. Bu çalışmanın önceki bir derlemesinin yazdığı
  birim (yalnız laboratuvarlar) Uygula ya da sürüm değişikliği CelikPanel'in kendi metnini yeniden
  yazana kadar beş dakikada beşte kalır; ondan önce hiçbir şey bunu göstermez ve o Uygula'nın
  korumalı alan kanıtı onu bekler.
- *Bir eklentinin açılıp kapanması, sunucunun php.ini değişikliği:* önce ortak hizmet tam eskisi gibi
  değiştirilir, denetlenir ve yeniden yüklenir (başarısızlık onu geri koyar ve hiçbir siteye
  dokunmaz). Sonra sürümün çalışan site hizmetleri, aynı anda en çok sekizi, yeniden yüklenir (USR2,
  nazik); yeniden yüklemeyi reddeden bir kez yeniden başlatılır. Birinin başarısızlığı diğerlerinin
  kendi yüklemesini asla engellemez; sonunda çalışmayan hizmet "Şu anki sorunlar"da bir satırdır.
  Durmuş hizmet durmuş kalır ve ayarları bir sonraki başlangıcında okur.
- *Sitenin bir değişikliği* (havuz sayfası, PHP ayarları, plan, disk dolu, yapılandırma sayfası)
  sitenin kendi yapılandırmasını yazar, sitenin hesabıyla `php-fpm<sürüm> -t` ile denetler ve
  yalnız o hizmeti, yalnız çalışıyorsa ve yalnız yapılandırması değiştiyse yeniden yükler. Hiçbir
  şey ortak hizmeti ya da başka bir siteyi yeniden yüklemez. Böyle her istek sitenin aboneliğini ve
  alan adını taşır, Ajan hesabı bunlardan (site evinden) kanıtlar; bunlar olmadan gelen ya da hesabı
  başka yerde yaşayan bir istek hiçbir şey çalışmadan reddedilir, asla yalnız hesabın adıyla
  alınmaz. Site numarasının birim dosyası sunucudaysa onun `User=` satırı ve bağladığı ev de bu
  kanıtlanmış hesap ve ev olmalıdır, yoksa aynı ret: bir istek başka bir sitenin hizmetine
  numarasıyla ulaşamaz.
- *Sitenin PHP sürümünün yanındaki Uygula* (aynı sürüm) önce birimin çalışma ve etkinlik
  durumlarını okur; hizmeti başlatmadan önce başarısız durumunu ve başlatma sayacını temizler;
  CelikPanel'in birime ait kendi eskimiş bağlantısını kaldırır (başka bir PHP sürümünün ortak
  hizmetinin `.wants` klasöründeki `celikphp-<kimlik>.service`; yarıda kalmış bir sürüm
  değişikliği bırakabilir; yalnız birimin kendi dosyasına giden bir bağlantıysa; orada başka bir
  şey varsa olduğu gibi bırakılır ve Ajan'ın günlüğünde adı geçer; tek istisna: sahibin oraya
  elle kurduğu bağlantı, `systemctl add-wants php<diğer>-fpm.service celikphp-<kimlik>.service`,
  aynı bağlantıdır ve o da kaldırılır), sonra `daemon-reload`,
  `systemctl enable` ve başlatma gelir ve hizmeti kanıtlar. `systemctl reenable` asla
  kullanılmaz: onun devre dışı bırakma adımı birime giden her bağlantıyı, sahibinkileri de
  (`systemctl add-wants`, başka bir hedefin `.wants` klasöründeki bir bağlantı) kaldırırdı. Birimin sahibe ait ek
  dosyaları (sahibin kendi ayarları; CelikPanel onları asla okumaz, yazmaz ya da kaldırmaz),
  systemd'nin kendisinin o birim için saydığı dosyalardır (`systemctl show -p DropInPaths`),
  nerede olurlarsa olsunlar: birimin yanında (`celikphp-<kimlik>.service.d`), önek klasörü
  `celikphp-.service.d` içinde, üst düzey bir `service.d` içinde, `/run/systemd/system`
  altında ya da `systemctl set-property`'den (`system.control`); boş bir klasör ek dosya
  değildir. Değiştirilmiş bir birim gibi sahibin dosyalarıdır: korumalı alan kanıtı sitenin
  sınırlarını onlarla doğrulayamazsa hizmet başlatılır ve yeniden durdurulmaz; yanıt sınırların
  doğrulanamadığını, neyin başarısız olduğunu (önce, böylece hiçbir sınır onu kesmez) ve bu
  dosyaların var olduğunu ve neden olabileceğini söyler. Onlarla aynı biçimde karşılaşan bir sürüm
  değişikliği ve güvenlik acil durumunun bir siteyi başka sürüme taşıması da hizmeti yeni
  sürümde çalışır tutar ve geri taşımaz. Site
  numarasının birim dosyası sunucuda başka bir hesap ya da ev klasörü için zaten varsa (orada
  kalmış birimlerin yanına geri yüklenmiş bir panel veritabanı) sitenin oluşturulması hiçbir
  şey yazılmadan reddedilir (`per_site_php_identity`); var olan bir hizmetin her değişikliği
  gibi. Çalışan ama yayımlanmış soketi her root okuyucunun yaptığı denetimden
  geçmeyen (yok ya da o hizmetin kendi soketi değil) bir hizmet hiçbir PHP sayfası sunmaz: Uygula
  onu bir kez yeniden başlatır (yeniden yükleme değil: soketi, adımın denetiminden sonra, yalnız
  yeni bir başlatma yayımlar) ve yeniden denetler; cevap yeniden başlatıldığını söyler. Soketi
  denetimden geçen çalışan bir hizmet yeniden başlatılmaz; Uygula'ya iki kez basmak başka bir şey
  değiştirmez. Sahibin değiştirdiği birim ya da yapılandırma korunur (sürümün `-t`
  denetimi yapılandırmada yine çalışır): hizmet sahibin dosyasıyla başlar; cevap ve yönetici için
  bir uyarı satırı bunu, CelikPanel'in kendi metnine giden yolla (onu alın, sonra Uygula) söyler.
  Böyle bir hizmette sınırlar doğrulanamazsa hizmet durdurulmaz (sunucu sahibinindir); cevap bunu
  söyler. Başarısız bir Uygula yalnız kendi yaptığını geri alır (yalnız kendi başlattığını durdurur,
  yalnız kendi etkinleştirdiğini devre dışı bırakır, yalnız kendi oluşturduğu dosyaları siler,
  değiştirdiği dosyayı baytları, kipi ve sahibiyle geri koyar) ve bıraktığı durumu söyler.
- *Sitenin PHP sürümünün değişmesi*, şu sırayla: yeni sürümün programı yapılandırmayı denetler
  (metni değişmese de); birim yeni programı adlandırır; önceki sürümün ortak hizmetinin `.wants`
  klasöründeki kendi bağlantısı kaldırılır (Uygula'daki gibi; sahibin bağlantıları kalır);
  `daemon-reload`; etkin bir birim etkinleştirilir (`systemctl enable`), böylece bağlantısı
  yeni sürümün ortak hizmetinin klasöründe kurulur; devre dışı birim devre dışı kalır; bir kez `systemctl restart` (yalnız
  çalışıyorduysa); koruma kanıtı; FPM yoklaması. Herhangi bir başarısızlık önceki sürümün
  dosyalarını geri yazar ve onlarla yeniden başlatır. Durmuşken sürümü değiştirilen hizmet durmuş
  kalır; ekran bunu yanında Uygula ile söyler (CelikPanel sahibin durdurduğunu başlatmaz). Site
  başına tek birim ve tek soket iki programı yan yana çalıştıramaz; bu yüzden eski hizmet yenisi
  yanıt verene kadar çalışır tutulmaz: durdurmadan önce yapılabilecek her denetim önce yapılır.
  Bir çökmeyle yarıda kalan değişiklik, gösterilen sürümü çalışandan farklı bırakabilir; bu
  aralıklar ve geri dönüş yolu değişikliğin yanında yazılıdır: sayfanın gösterdiği sürümü yeniden
  seçin (o sürümün birimini yazar ve çalışmıyorsa hizmeti başlatır); hâlâ başka programla çalışan
  ana süreç birimin programını bir sonraki yeniden başlatmada alır (`sudo systemctl restart
  celikphp-<kimlik>`). Dakikalık okuma bu sürümde birimin programını kayıtla ve çalışan ana süreçle
  karşılaştırmaz.
- *Hizmet yok olmuşsa* (sahip dosyalarını kaldırdıysa): sürüm seçimi dışındaki her değişiklik devam
  yoluyla birlikte reddedilir; sitenin PHP sürümünü yeniden seçmek (yanındaki Uygula, sitenin zaten
  sahip olduğu sürüm için de) hizmeti yeniden kurar, başlatır ve yanıt verdiğini kanıtlar. Yalnız böyle
  bir hizmeti tutamayan sunucuda bu seçim siteye ortak havuzu verir.
- *Bir PHP sürümü için güvenlik acil durumu* sürümün site hizmetlerini her biri için tek adımda
  başlamaktan alıkoyar ve durdurur (`systemctl disable --now`; ortak hizmetinki `mask --now`);
  böylece acil durum sırasında ne yeniden açılış ne de ortak hizmetin başlatılması onları başlatır
  (`/etc/systemd/system` içindeki birim dosyasının yanına maske konamaz). Maskelenmezler: sahip
  birini yine elle başlatabilir. Kilit sürerken sürümün yanındaki Uygula acil durumun kendi
  sözleriyle reddedilir. Geri açış, tam olarak kilitten önce etkin olup çalışanları yeniden
  etkinleştirir ve başlatır; sahibin kilitten önce durdurduğu ya da devre dışı bıraktığı öyle kalır.
  Önce sürümün ortak hizmetini başlatır, site hizmetlerini ancak ondan sonra yeniden
  etkinleştirir ve çalışmış olanları başlatır: ortak hizmetin başlatılması o anda etkin olan her
  site hizmetini başlatır; bu sırayla kilitten önce etkin olup çalışmayan bir hizmet (elle
  durdurulmuş ya da başarısız olmuş) yeniden etkinleştirilir ve durmuş kalır.
  Acil durumun bir siteyi başka sürüme taşıması hizmetini kilitten önce çalıştığı gibi çalıştırır;
  müşterinin kilit altında olmayan başka bir sürümü kendisinin seçmesi de öyle: Uygula'ya bir kez
  basmak, kilitten önce etkin olup çalışan hizmeti o sürümde etkinleştirir ve başlatır (acil
  durumun taşımasıyla aynı istek); kilitten önce durmuş olan durmuş kalır. Böyle bir basış asla
  kilitli sürümde çalışır ya da etkin bırakılmaz; taşıma başarısız olursa hizmet oraya, kilidin
  bıraktığı gibi durmuş ve devre dışı olarak geri konur (o devre dışı bırakmanın kendisi
  başarısız olursa yanıt önce hizmetin bir sonraki açılışta başlayabileceğini söyler ve `sudo
  systemctl disable --now celikphp-<kimlik>.service` komutunu adlandırır). Böyle bir hizmeti
  başlatabilecek hiçbir şey bir kilit ya da geri açışla aynı anda çalışmaz: sürümün yanındaki
  Uygula, bir geçiş, yeni bir sitenin oluşturulması ve sürümün hizmetlerini yeniden başlatan bir
  sunucu PHP ayarı değişikliği, sürmekte olan bir kilidi ya da geri açışı bekler; kilit de
  onları bekler (her yerde tek sıra: önce acil durumun kilidi, sonra yönetilen yapılandırmaların
  kilidi). Ardından her biri önce sürümün ortak hizmetini okur: o maskeliyken Uygula, o sürüme
  geçiş ve o sürümde yeni bir site, hiçbir şey yazılmadan reddedilir (yeni site o zaman
  oluşturulmaz; ondan hiçbir şey kalmaz). Geçişin süre sınırı bu beklemeden sonra başlar. Böyle
  bir ret, yalnız panel o sürüm için bir güvenlik acil durumu kilidi tutarken güvenlik için geri
  çekilmiş bir sürüm diye adlandırılır; sunucu sahibinin kendisinin maskelediği bir ortak hizmet,
  yöneticiler için Ajan'ın satırıyla birlikte, bu sunucuda kapalı bir sürüm diye adlandırılır.
  Panelin sürümün birimlerini okuması ile kilit arasında sürüme gelen bir hizmet (hemen önce
  biten bir geçiş) kilidin kaydına kilitten hemen önceki haliyle girer; böylece geri açış onu
  yeniden etkinleştirir ve başlatır. Kaydın hâlâ içermediği bir hizmet (kilidin yanıtı yolda
  kayboldu) geri açışta durmuş bırakılır; satırı onu ayrıca durmuş bırakılmış olarak, sitenin
  PHP sürümünün yanındaki Uygula'yı çıkış yolu olarak göstererek adlandırır; geri açış
  başlatmadığı bir hizmeti asla başlattım demez. alpha.156'nın böyle bir hizmet için kilidi
  (durdurulmuş, devre dışı değil) geri açışta kilitli sayılır.
- *Sahibin hizmete kurduğu bağlantılar.* `systemctl disable` birime giden her bağlantıyı,
  sahibin elle kurduklarını da (`systemctl add-wants|add-requires <hedef>
  celikphp-<kimlik>.service`) kaldırır; `enable` ise yalnız birimin kendi bağlantılarını kurar.
  Bu yüzden CelikPanel böyle bir hizmeti her devre dışı bırakmadan önce (kilit, başarısız bir
  Uygula'nın geri alınması, başarısız bir taşımanın geri konması) sahibin bağlantılarını
  kaydeder: gerçek bir `/etc/systemd/system/<ad>.wants` ya da `.requires` klasöründe, birimin
  kendi kurulum klasörlerinden biri olmayan, birimin dosyasına giden her sembolik bağlantı.
  systemd'nin kendi kaçış dizileriyle yazılmış bir birim adı da sayılır
  (`srv-my\x2ddata.mount.wants`, `/srv/my-data`'nın bağlama birimi); adını CelikPanel'in bir
  birim adı olarak okumadığı ama birime giden bir bağlantı tutan bir klasör kaydedilmez, sahip o
  bağlantıyı yeniden kurabilsin diye kilidin yanıtında ve Ajan'ın günlüğünde adlandırılır.
  Kayıt yalnız root'undur
  (`/var/lib/celikpanel-agent-private/sandbox/celikphp-<kimlik>.owner-links.json`, `0600`,
  bütün olarak ve bölünmeden yazılır, önceki bir kayıtla birleştirilir ve hiçbir şey bulamayan
  bir tarama onu asla boşaltmaz). Her etkinleştirmeden sonra (geri açış, Uygula, taşıma) kayıtlı
  her eksik bağlantı yeniden kurulur ve systemd bir kez yeniden yüklenir. `systemctl disable`
  boşalttığı klasörü kaldırır; bu yüzden kayıtlı ama artık olmayan bir klasör, `add-wants`'ın
  yaptığı gibi bağlantıyla birlikte yeniden kurulur (`0755`, doğrudan `/etc/systemd/system`
  içinde); o adda gerçek klasör olmayan bir yol (bağlantı, dosya) ya da bağlantının adında başka
  bir şey asla kullanılmaz, yerine bir şey konmaz. Geri kurulamayan bir bağlantı yanıtta ve
  Ajan'ın günlüğünde tek satırda, sunucu sahibinin çalıştıracağı komutla (`sudo systemctl
  add-wants|add-requires '<hedef>' celikphp-<kimlik>.service`; kabuk bir kaçış dizisini korusun
  diye hedef tırnak içindedir) adlandırılır; kaydı korunur ve bir sonraki etkinleştirme yeniden
  dener. Kayıt, adını verdiği her bağlantı geri gelince silinir. Bilerek devre dışı bırakılmış
  bir hizmet kaydını korur; siteyi silmek onu kaldırır.
- *Türü PHP'ye çevrilen site* hizmetini sürüm seçimiyle aynı yazıcıdan alır, kaydı da soketini
  ancak hizmet yanıt verince alır; vhost sonra reddedilirse yazılan kaldırılır. *Türü PHP'den
  başka bir şeye çevrilen sitenin* hizmeti silmedeki gibi kaldırılır; bu kaldırma başarısız olursa
  tür değişikliği geri alınır ve hizmet yeniden başlatılır.
- *Silme* önce siteyi panelin araç adımlarına kapatır (§10.1): çalışan bir `celiktool-<kimlik>`
  öldürülür ve temizlenir, sitenin yeni bir adımı hiçbir çalıştırıcıyla başlamaz; 30 saniye sonra
  hâlâ çalışan varsa hiçbir şey kaldırılmaz ve silme eksik olarak bildirilir. Sitenin bir
  uygulaması kurulurken ya da kaldırılırken panel silmeyi sözlerle reddeder (ne çalışıyor; bitmesini
  bekleyin, sonra silin). Sonra hizmeti vhost'tan sonra, hesap ve ev dizininden önce kaldırır:
  `disable --now`,
  CelikPanel'in değişmemiş dosyaları silinir, sahibin değiştirdiği dosyalar ve ek dosyalar kenara
  alınır (`.celikpanel-aside-<zaman>`), içindekilerle birlikte soket klasörü
  `/run/celikphp/<kimlik>` (tanımlayıcılarla kaldırılır, hiçbir bağlantı izlenmez, `fpm` önce
  root'a verilir ve hesaba kapatılır; kaldırma sınırlıdır: toplam 1024 girdi ve 4 düzey klasör),
  `daemon-reload`, `reset-failed`. Sınır aşılırsa ya da sitenin hesabının bir programı klasörü
  bu sırada değiştirirse silme devam eder: klasör root'un ve hesaba kapalı olarak bırakılır,
  Agent'ın günlüğü adını verir ve sunucunun yeniden başlatılması onu temizler (ya da yönetici
  `rm -r` ile kaldırır). Durmayan hizmet dosyalarını korur ve silme orada durur, eksik olarak
  bildirilir. Başarısız bir oluşturma ya da Uygula yazdığını geri alır ve başlattığı hizmet
  durduktan sonra `/run/celikphp/<kimlik>`'i aynı yolla kaldırır; sınır aşılırsa geri alma da
  devam eder ve klasörü aynı biçimde bırakır. Sitenin numarasındaki bir unit dosyası başka bir
  hesap olarak çalışıyor ve bu sitenin ev dizinini bağlamıyorsa başka bir sitenindir (örneğin
  yedeğinden sonra yapılan sitelerin unit'lerinin yanına geri yüklenen bir panel veritabanı):
  silme, bir oluşturmanın geri alınması ve türü PHP'den başka bir şeye çevirme ona ve hizmetine
  dokunmaz (hiçbir `systemctl` çağrısı yok; yapılandırması, ek dosyaları ve soket klasörü
  olduğu gibi kalır), Agent'ın günlüğü adını verir. Silmenin yalnız site
  numarasıyla tuttuğu şeyler (sitenin sınır dosyası, zamanlanmış görevleri, çalışan bir uygulama adımı) o durumda yine kaldırılır (D-022: barındırılan bir iş yükü asla durdurulmaz; D-025: geri alma yalnız kendi
  işleminin yaptığını geri alır).
- *Sürüm kaldırma* bu siteleri sürümlerinin kullanıcısı sayar ve onlar varken reddedilir.

**İnsanların okuduğu.** Sitenin PHP sayfası sitenin PHP'sinin kendine ait bir hizmette çalıştığını
söyler; yönetici ayrıca adını `sudo systemctl status celikphp-<kimlik>` ve `sudo journalctl -u
celikphp-<kimlik>` ile okur (müşteri hiçbir zaman birim adı görmez). Hizmetler arka planda en çok
dakikada bir, hepsi tek bir `systemctl show` çağrısıyla okunur; okumak hiçbir şeyi başlatmaz,
değiştirmez. Bu okumadan yönetici için dört "Şu anki sorunlar" satırı gelir:

- çalışmayan hizmet (`site_php_stopped`): etkin ve çalışmıyor, ya da CelikPanel'in kaydı çalışması
  gerektiğini söylerken çalışmıyor ve devre dışı (neden `disabled`); sürümü güvenlik acil durumunun
  kilidindeyken devre dışı olan kilidindir ve satır değildir. Eylemi sitenin PHP ayarlarını açar;
  orada sürümün yanındaki Uygula başarısız durumu temizler, hizmeti etkinleştirip başlatır ve yanıt
  verdiğini denetler; sitenin "çalışmıyor" satırı da bu nedeni adlandırır;
- eksik ya da hizmetin kendisinin olmayan yayımlanmış soket (`site_php_socket_unsafe`: klasörü
  yalnız root'un değil, ya da `php.sock` yok veya sitenin hesabının bir soketi değil): ona hiçbir
  şey bağlanmaz, hiçbir şey değiştirilmez; sürümün yanındaki Uygula o hizmeti bir kez yeniden
  başlatır, soket yayımlanmadan önce yeniden denetlenir ve satır bir sonraki okumada kalkar;
- bu sürümün daha önceki bir derlemesinin yazdığı, hâlâ yayımlanmış yolu dinleyen yapılandırma
  (`site_php_socket_earlier`, uyarı; yalnız bir laboratuvar sunucusunda olur): durana kadar sunar,
  sonra başlamaz; sürümün yanındaki Uygula dosyaları yeniden yazar ve onu bir kez yeniden başlatır;
- sahibin değiştirdiği ve CelikPanel'in koruduğu birim ya da yapılandırma (`site_php_owner_file`,
  uyarı): hizmet sahibin dosyasıyla çalışır; eylemi sitenin yapılandırma dosyalarını açar, orada
  CelikPanel'in kendi metni alınabilir, sonra Uygula. Çalışan bir hizmetin sahibe ait ek
  dosyaları aynı türden kendi satırıdır; yalnız korumalı alan kanıtı (bir okuma: `systemctl
  show`, `nft list`; yalnız ek dosyaları olan çalışan bir hizmet için yapılır) sitenin
  sınırlarını onlarla doğrulamadığı sürece görünür; sınırların doğrulanamadığını, neyin
  başarısız olduğunu (kanıtın nedeni, uyarıda da) ve adını verdiği ek dosyaların var olduğunu ve
  neden olabileceğini söyler; sınırların onlarla doğrulandığı ek dosyalar satır açmaz. Kim
  yapar: sunucu sahibi, sunucuda (neyin başarısız olduğuna bakar; neden onlarsa ve
  kalmayacaklarsa onları kaldırır, sonra `systemctl daemon-reload` ve hizmetin yeniden
  başlatılması).

Yeniden başlatmalar kartı onu yeniden başlatmanın yalnız o sitenin PHP'sini kestiğini söyler. Site
kartı değişmedi: rakamları, sitenin diliminde çalışan hizmeti zaten içerir.

**Panel olmadan.** `systemctl status|reload|restart celikphp-<kimlik>`, `journalctl -u
celikphp-<kimlik>`; `/etc/systemd/system/celikphp-<kimlik>.service.d/` içindeki ek dosyalar
sahibindir ve site var oldukça CelikPanel onları asla yazmaz ya da silmez. Panel kaldırıldıktan sonra
birim ve yapılandırma kalır, site PHP sunmaya devam eder.

**alpha.156'ya dönüş.** Önce, kalanlar:

- alpha.156 bu sitelerin hizmetlerini göstermez, yönetmez: onları kendi okuyucularıyla okur, sunar
  (vhost denetimi sitenin kendi soketini kendi numarası için kabul eder), yapılandırmalarını
  gösterir ve değişikliklerini ve silinmelerini hizmeti kaldıran komutlarla birlikte reddeder
  (`SITE_PHP_OWN_SERVICE`).
- Yalnız yerel dosyalarla başlamaya, yeniden başlamaya ve yeniden açılıştan sonra gelmeye devam
  ederler: başlangıçta çağırdıkları her şey `sandbox-site-helper` ve
  `celikpanel-sitebind@.service` içindedir; alpha.156 bu iki adı ne yazar, ne değiştirir, ne siler
  (yalnız `sandbox-helper`, `sandbox-task-helper`, `egress.nft`, `egress-guard.sh` ve
  `celikpanel-sandbox@.service` dosyalarını yönetir; bu listeyi onun kodundan alınmış hâliyle bir
  test sabitler). Soketin hazırlama, yayımlama ve kaldırma adımları ve kurulum bölümünün iki
  bağlantısı bu dosyalarda ve birimdedir.
- Soket: nginx ve kayıt `/run/celikphp/<kimlik>/php.sock` yolunu korur; alpha.156 onu sitenin kendi
  numarası için kabul eder; hizmet onu her başlangıçta oraya yayımlamayı sürdürür. alpha.156'nın
  böyle bir sitenin PHP ekranları (PHP ayarları, havuz sayfası, PHP sınırları, düşürülen bir
  sınırın plan önizlemesi, bir uygulamanın kurulumdan sonraki yükleme boyutu) yapılandırmanın
  `listen =` değerini o yolla karşılaştırır; değer artık `…/<kimlik>/fpm/php.sock` adını taşır:
  sitenin değerlerini okuyamaz ve bunu söyler (ayarlar sayfası havuz göstermez, havuz sayfası
  sunucu hatasıyla cevap verir, sınırlar sayfası okuma hatasını gösterir) ya da hiçbirini okumaz
  (önizleme ve yükleme boyutu). Site sunmaya devam eder ve ona ait hiçbir şey değişmez: alpha.156'nın
  bu ekranlardan başlatabileceği her yazma, daha önce olduğu gibi, böyle bir site için hiçbir şey
  gönderilmeden reddedilir. Bu sürümü yeniden kurmak ekranları geri getirir. Elle işlem gerekmez ve
  önerilmez.
- alpha.156 kendi posta tablosunu ve bekçisini yükledikten sonra, yeni biçimdeki çalışan bir
  sitenin PHP'sini bekçi artık posta sınırına geri eklemez (alpha.156'nın bekçisi `celikphp-*`
  adını tanımaz); hizmetin bir sonraki başlangıcında kendi `ExecStartPre=+…sandbox-site-helper
  egress-add` adımı onu yeniden içeri koyar. Bir birimi hemen geri koyan tek komut: `sudo systemctl
  restart celikphp-<kimlik>`.
- Korunan bir birim ya da yapılandırmanın yanındaki `<dosya>.celikpanel-pending`, systemd'nin
  yüklemediği bir addır; alpha.156 onu ne okur ne siler. `/etc/celikpanel-php` `root:root 0711`
  kalır.
- Sahibin bağlantılarının kaydı (`celikphp-<kimlik>.owner-links.json`) kalır ve zararsızdır:
  alpha.156'nın geri açışı bu birimleri ne etkinleştirir ne de kaydı okur (yalnız kilidinin
  durdurduğunun maskesini kaldırır ve onu başlatır: `v0.1.0-alpha.156` etiketinde
  `cmd/agent/security_emergency.go:234-239`). Bu yüzden bu sürümün aldığı bir kilitte kaydedilen
  sahip bağlantıları alpha.156'nın geri açışından sonra eksik kalır; yeniden bu sürüme
  geçildikten sonra hizmetin bir sonraki etkinleştirilmesi (sitenin PHP sürümünün yanındaki
  Uygula) onları geri kurar, ya da sunucu sahibi `sudo systemctl add-wants|add-requires <hedef>
  celikphp-<kimlik>.service` komutunu çalıştırır.

Bilinen bir açık: bu sürümün bir kilitte devre dışı bıraktığı hizmeti alpha.156 geri açarsa hizmet
başlar ama devre dışı kalır; bir sonraki yeniden açılışta başlamaz ve sitenin PHP sayfaları hata
verir (alpha.156'da bunun satırı yoktur). Çıkış yolu `sudo systemctl enable --now
celikphp-<kimlik>` ya da yeniden bu sürüme geçildikten sonra sitenin PHP sürümünün yanındaki
Uygula'dır: bu sürümün "Şu anki sorunlar" satırı böyle devre dışı bir hizmeti adlandırır (neden
`disabled`).

İkinci bir açık: geri dönüldükten sonra kilidi alpha.156'nın kendisi
ALIRSA, sürümün paylaşılan hizmetini ve bu sitelerin kendi hizmetlerini durdurur ama onları
etkin bırakır (alpha.156'nın kilidi onları durdurur ama devre dışı bırakmaz). Kilit
sürerken bir yeniden açılış onları kurulum bağlantılarından, kilitli sürümde yeniden başlatır ve
alpha.156 bunun için bir satır göstermez. Kim işlem yapar: sunucunun yöneticisi, sunucuda, kilit
sürerken: kilitli sürümdeki her böyle site için `sudo systemctl disable --now celikphp-<kimlik>`
onları yeniden açılışta da durdurulmuş tutar (`grep -l "php-fpm<sürüm> "
/etc/systemd/system/celikphp-*.service` onları listeler). Kilit açıldıktan sonra `sudo systemctl
enable --now celikphp-<kimlik>` her birini yeniden başlatır; ya da yeniden bu sürüme geçildikten
sonra sitenin PHP sürümünün yanındaki Uygula başlatır (bu sürümün "Şu anki sorunlar" satırı devre
dışı hizmeti adlandırır). Bu sürümün aldığı kilit onları kendisi devre dışı bırakır.

### 10.1 Böyle bir site için panelin kendi adımları

*2 Aralık 2026, iki incelemeden sonra düzeltildi (3 Aralık 2026) · Yalnız bileşen olarak test
edildi, gerçek bir sistemde henüz kanıtlanmadı (birimin özellikleri systemd 249, 252, 255, 256,
257, 258 ve 262 için sabitlendi; `systemd-run`'ın kendisi çalıştırılmadı).*

**Ne taşınır.** PHP'si kendine ait bir hizmette çalışan bir site için panelin o sitenin hesabıyla
uygulama kataloğu (kurucu, ondan sonraki adımlar, sitenin klasörüne yazdığı dosyalar, kaldırmanın
izin sıfırlaması ve silmesi) ve WordPress araçları (envanter, doğrulanmış çekirdek ve eklenti
dosyalarının kopyası, WordPress'in kendi veritabanı adımı, bakım kipini açma ve kapama, bir
kopyanın kaynak siteyi okuması) için çalıştırdığı her komut geçici `celiktool-<site kimliği>.service`
birimi olarak çalışır:

```
systemd-run --unit=celiktool-<kimlik>.service --uid=<site hesabı> --gid=<site grubu> \
  --working-directory=<site evindeki klasör> --wait --pipe --collect --quiet \
  [--setenv=<çalıştırıcının ortamı>] --property=Type=exec \
  --property=RuntimeMaxSec=<süre + 60> --property=<koruma> -- <program> <sözcükler>
```

`Type=exec`: başlatma işi ancak program çalıştırıldığında biter; böylece hazırlığı düşen bir adım,
systemd'nin kendi satırıyla başarısız bir başlatma işidir (aşağıda).

**Koruması sitenin kendi PHP hizmetininkidir.** Özellikler `celikphp-<kimlik>` ile aynı işlevle
(§10'daki php türünün yönergeleri, hizmetin kendi profilinden) üretilir; adım sitenin dilimi
`celiksite_<kimlik>.slice` içindedir, bu yüzden belleği, görevleri ve işlemci payı sitenin
sınırlarına sayılır. Tam olarak iki satır farklıdır ve her birinin bir kez geçtiği denetlenir: site
evi adımın kendi bağlama noktasından bağlanır (yardımcı onu `celikphp-<kimlik>` için olduğu gibi
`celiktool-<kimlik>` için de bağlar; başka hiçbir birim bütün bir evi bağlayamaz) ve `UMask=`
hizmetin `0022`'si değil, çalıştırıcının kendi `0027`'sidir. Bir ekleme: panelin araç klasörleri
(`/var/lib/celikpanel-wordpress-tools`, `/var/lib/celikpanel-app-setup`) adımın görünümünde boş
ve salt-okur bir klasördür; yalnız komutun adını verdiği dosyalar salt-okur olarak geri bağlanır.
SMTP engeli (§3) ve bağlama birimi, her korumalı birimdeki aynı yardımcı satırlarından gelir;
çıkış bekçisinin listeleri `celiktool-*` adını tanır.

**Komut satırında ya da ortamda gizli bilgi yok.** systemd geçici bir birimin komutunu ve ortamını
her yerel hesaba gösterir ve başlangıcını günlüğe yazar. Katalog kurucusunun gizli bilgileri önceden
olduğu gibi standart girişten (`--pipe`) geçer; veritabanı kullanıcısı ve yöneticinin e-posta adresi
de öyle (komut satırında yer tutucular, değerler standart girişte, sitenin iki biçimi için de);
böylece e-posta adresindeki bir `$` artık adımı reddettirmez; WordPress araçları hiç gizli bilgi
geçirmez. `$` içeren bir sözcük reddedilir (systemd-run onu desteklenen bazı sürümlerde açar,
bazılarında açmaz); bu yüzden `sh -c <metin>` ya da `php -r <kod>` biçimindeki bir katalog adımı
sabit bir betik olarak çalışır: `/var/lib/celikpanel-app-setup/steps/<sha256>.sh|.php`, root'un,
`0644`, içeriğiyle adlandırılır, adıma salt-okur bağlanır. `/var/lib/celikpanel-app-setup` ya da
onun `steps/` klasöründeki bir dosya yazılmadan ya da kullanılmadan önce iki klasör de bağlantı
izlenmeden denetlenir: gerçek klasör, root'un, grubu ve başkaları yazamaz. Başka her durum adımı
"başlamadı" yapar (hiçbir şey çalışmaz; klasörde hiçbir şey okunmaz, yazılmaz, silinmez; klasörle
birlikte neden Ajan'ın günlüğündedir). Orada zaten duran bir betik ancak root'un, yalnız root'un
yazabildiği düzenli bir dosyaysa kullanılır; değilse yerine yenisi yazılır.

**Yaşamı.**

- Bir sitede aynı anda bir adım çalışır; ikincisi onu bekler, en çok kendi süresi bitene kadar.
- Bu adla kalmış bir birim, adım başlamadan önce durdurulur ve gitmiş olmalıdır.
- *Çağıranın süresi biter* (kataloğun ya da WordPress aracının kendi sınırı): birim öldürülür
  (`SIGKILL`) ve temizlenir; cevap çalıştırıcının kendi "zamanında bitmedi" cevabıdır. Bu sürenin
  bir dakika üstündeki `RuntimeMaxSec=`, Ajan'ın kendisi gittiğinde systemd'nin son güvencesidir
  (süre yoksa 7 500 saniye).
- *Ajan yeniden başlar:* bir isteğe hizmet etmeden önce, önceki bir Ajan'ın bıraktığı her
  `celiktool-*` birimini öldürür ve temizler; böylece böyle bir adım, alt süreçlerinin her zaman
  yaptığı gibi Ajan'ıyla birlikte biter. İşlemi, Ajan'ı durmuş bir işlem gibi cevap verir.
- *Çalıştırıcı bir kez seçilir:* bir işlem başladığında (bir uygulamanın kurulumu ya da
  kaldırılması, WordPress okuması, güncellemesi ya da kopyası) seçilir ve bütün adımlarında korunur.
  Başlangıçta yerinde olan sitenin kendi PHP hizmeti dosyalarını gitmiş bulan sonraki bir adım
  reddedilir ("başlamadı"), asla önceki çalıştırıcıyla çalıştırılmaz. Her katalog ve WordPress
  isteği panelin sitenin biçimine dair kaydını da taşır: kayıt "kendi hizmeti" der ve sunucuda
  ne o hizmetin dosyaları ne de CelikPanel'in onlara dair kaydı varsa adım reddedilir
  ("başlamadı"; yöneticinin satırı, sitenin PHP sürümünü PHP ayarları sayfasında yeniden
  seçmesini söyler, bu hizmeti yeniden kurar); bu kayıt olmadan (önceki bir panel) önceki gibi
  yalnız sunucu karar verir ve ortak biçimin kaydı bir sitenin kendi hizmetinin araç adımını
  asla elinden almaz.
- *Site silinir:* silme önce siteyi araç adımlarına kapatır (§10, Silme); silinmekte olan bir
  sitenin hiçbir adımı, hiçbir çalıştırıcıyla başlamaz.
- Buradaki hiçbir şey sitenin PHP hizmetini ya da ziyaretçilere hizmet eden bir şeyi yeniden
  yüklemez, yeniden başlatmaz, durdurmaz.

**İnsanların okuduğu** (D-024). Programının kendi çıkış koduyla biten bir adım önceki gibi cevap
verir. Üç sonuç yenidir ve systemd'nin adım başladığından beri birim hakkındaki kendi günlük
satırlarıyla (`_PID=1`; adımın bir süreci böyle bir satır yazamaz; bir sitede aynı anda tek adım
çalışır) ve sitenin dilim sayaçlarıyla ayrılır:

- *başlamadı*: yalnız systemd'nin satırları başlatma işinin düştüğünü söylediğinde (`Failed to
  start` ya da `Dependency failed for`, ve `Started` yok): hazırlık, bağlama birimi ya da
  yardımcının adımı düştü ve program hiç çalışmadı; ayrıca `systemd-run`'ın kendisi
  çalıştırılamadığında ya da adım dosyalarının bir klasörü reddedildiğinde (yukarıda). Tek başına
  çıkış durumu bir adımı asla "başlamadı" yapmaz: çalışmış bir program 200–245 dahil her durumla
  çıkabilir. Sunucunun yöneticisi işlem yapar; yöneticinin cümlesi `sudo journalctl -u
  celiktool-<kimlik> -n 50` komutunu anar, müşterininki hiçbir birim anmaz;
- *sitenin bellek sınırı*: systemd bir sonuç verdiyse birimin kendi `oom-kill` sonucu; yalnız
  hiçbir sonuç okunamadığında dilimin `oom_kill` sayacı (sitenin PHP hizmetinin öldürülmelerini de
  sayar). Başka hiçbir şey durdurulmadı; site daha az kullandığında yeniden başlatın ya da daha
  büyük plan;
- *sitenin görev sınırı* (dilimin `pids` sınır sayacı arttı; systemd bunun için birim sonucu
  vermez, bu yüzden sitenin PHP hizmeti sınıra ulaşırken düşen bir adım da burada sayılır):
  aynısı, süreçler için.

Bir sitenin kendi programları yalnız kendi adımını yanlış etiketleyebilir: dilimin sayaçlarını
paylaşırlar ve kendi çıkış durumlarını seçerler, bu yüzden o adımın sitenin bellek ya da görev
sınırıyla veya programının koduyla bittiğini okutabilirler; "başlamadı" için yine systemd'nin
kendi satırı gerekir ve başka hiçbir sitenin adımına dokunulmaz.

Katalog `APP_STEP_NOT_STARTED`, `APP_STEP_SITE_MEMORY` ya da `APP_STEP_SITE_TASKS` ile, WordPress
araçları `WORDPRESS_TOOL_NOT_STARTED`, `WORDPRESS_SITE_MEMORY_LIMIT` ya da
`WORDPRESS_SITE_TASK_LIMIT` ile cevap verir; aynı işlemi yeniden başlatmak kaldığı yerden sürdürür.
Site kartı değişmez: adımın kullanımı zaten sitenin dilimine sayılır.

**Olduğu gibi kalanlar.**

- Önceki biçimdeki bir site (PHP'si ortak havuzda) her zaman sahip olduğu çalıştırıcıları korur:
  ek grup olmadan ve korumasız, kendi hesabıyla; testler iki biçimi de sabitler.
- Bir adım, sitenin kendi PHP hizmeti gibi hesabının ek gruplarıyla çalışır: systemd onları
  hesaptan verir ve bırakmanın bir yolunu sunmaz; önceki çalıştırıcılar hiç ek grup vermezdi.
  CelikPanel'in bir site hesabına verdiği tek ek grup `celikpanel-site`'tır (sshd'nin barındırma
  hesapları için işareti) ve hiçbir dosya açmaz. Sahibin bir site hesabına elle eklediği grup o
  sitenin adımlarına ve PHP hizmetine de geçer.
- Veritabanı araçlarının istemcileri, çalışma ortamı ve hizmet uygulamalarının sabit klasör ve
  dosya komutları, sitenin PHP yapılandırma denetimi ve SQLite sahip işçisi müşteri kodu değil,
  sabit programlar çalıştırır ve çalıştıkları yerde kalır. Bir dosyayı yükleyen MariaDB istemcisi
  (geri yükleme, kopya, içe aktarma) `--sandbox --local-infile=0` ile başlar: bir dökümdeki `LOAD
  DATA LOCAL INFILE` yerel bir dosyayı okuyamaz (istemci, söylenmedikçe buna izin verir). Node.js ve
  Python derlemeleri, Git dağıtımları, hizmet uygulamaları ve zamanlanmış görevler zaten sitenin
  diliminde çalışıyordu.

**alpha.156'ya dönüş.** Kalanlar: `steps/` betikleri ve bekçi metnindeki `celiktool` adları
yerinde kalır, zararsızdır; klasörler `root:root 0755` kalır. alpha.156 bu adımları yeniden kendi
çalıştırıcılarıyla çalıştırır (bu sürümden önceki gibi, sitenin sınırları ve koruması dışında).
Sürüm düşürüldüğü anda çalışan bir adımı alpha.156'nın Ajan'ı durdurmaz; adım kendi
`RuntimeMaxSec=` süresinde biter.

## 11. Erişim tablosu: bir sitenin kendi sunucusunda nelere ulaşabileceği

*2 Aralık 2026, düzeltme 3 Aralık 2026 · Kaynakta ve bileşen testlerinde; üretilen dosya nft 1.1.3
ile `nft -c` denetiminden geçer ve yapılandırma matrisi onu desteklenen her sistemin nft'siyle
denetler. Debian 13 ve Ubuntu 24.04 laboratuvar turu henüz yapılmadı; o yapılana kadar bu bölüm
kanıtlanmış bir sunucuyu değil tasarımı anlatır.*

§3 bir sitenin programlarının kendi başına posta göndermesini engeller. Bu tablodan önce bir
sitenin kodunun **bu sunucunun kendisinde** nelere ulaşabileceğini hiçbir şey sınırlamıyordu:
Redis ve Memcached parola sormaz, posta imzalama hizmeti ve giden posta sınırları 127.0.0.1'deki
herkesle konuşur, panel yöneticinin adres listesini 127.0.0.1'e uygulamaz ve bir sitenin Node.js
programı ya da uygulaması başka bir site tarafından web sunucusunun parola korumalı klasörlerinin
ve askıya alma sayfasının etrafından dolaşılarak doğrudan portundan çağrılabiliyordu. Erişim
tablosu bu kapıları, paketin geldiği hesaba (`meta skuid`, site hesabının uid'i) göre çalışan tek
bir yerel nftables tablosuyla, `inet celikpanel_reach` ile kapatır. Bir site hesabının her
sürecini kapsar: programlarını, görevlerini, PHP'sini (ortak PHP hizmetinde de kendi hizmetinde
de) ve bir SSH oturumunu. Site olmayan hesaplara (root, web sunucusu, veritabanı motorları, posta
hizmetleri, panel) dokunulmaz.

### 11.0 İlk yüklemede neler çalışmaz, ne yapılır

**Bu sürümü kurmadan önce: şu anda bu sunucunun ortak Redis'ini ya da Memcached'ini kullanan
siteler.** İlk yüklemeden itibaren böyle bir site orada reddedilir: site, uygulamasının kendi
hatasını (bir önbellek ya da oturum hatası) gösterir, yönetici de o site için portu adlandıran bir
satır okur. Kesintisiz çalışmaya devam etmesi için sunucu sahibi, siteler kullanılırken hangi site
hesaplarının onlara bağlantı tuttuğuna bakar:

```
sudo ss -tnpe state established '( dport = :6379 or dport = :11211 ) and ( dst 127.0.0.0/8 or dst [::1] )'
```

Bu, yalnız bu sunucudaki bir Redis ya da Memcached'e 127.0.0.1 ya da ::1 üzerinden yapılan
bağlantıları listeler. **Başka bir sunucudaki** Redis ya da Memcached'e bağlı bir site kayıt
gerektirmez; böyle satırları saymayın. Siteler önbelleğe bu sunucunun kendi adreslerinden biriyle
ulaşıyorsa (`hostname -I` onları listeler), ikinci parantezin içine `or dst <o adres>` ekleyin;
yalnız karşı adresi (yerel adresten sonraki sütun) bu sunucunun kendisine ait olan satırları sayın.
Her satır bağlanan programı ve root olmayan bir hesap için numarasını `uid:<numara>` olarak
adlandırır (`getent passwd <numara>` hangi site olduğunu gösterir). Sahip her site ve port için
güncellemeden önce `/etc/celikpanel-reach/allow.nft` dosyasına bir satır yazar — örneğin
`add element inet celikpanel_reach owner_allow { 1012 . 6379 }`. Bu dosyanın üzerine asla
yazılmaz (CelikPanel zaten var olan bir dosyayı korur) ve tablodan hemen sonra yüklenir. Bir
önbelleğe alınan her site, ötekilerin orada tuttuklarını okuyup değiştirebilir: yalnız güvendiğiniz
tek bir müşterinin sitelerini alın (§11.3). Yalnız ara sıra bağlanan bir site görünmeyebilir;
Şu anki sorunlar'daki satırı onu ilk reddedilmeden sonra adlandırır.

Tablo varsayılan olarak kapalıdır ve kendiliğinden çalışır. İlk yüklendiğinde, daha önce çalışan
şu kullanımlar reddedilir. Kimsenin bunları araması gerekmez: Şu anki sorunlar reddedilen her
siteyi ve portu adlandırır (§11.2), müşteri de yalnız kendisinin yapabileceği tek bloğu okur.

| Ne durur | Neden reddedilir | Ne yapılır |
|---|---|---|
| Postayı `127.0.0.1:25`'e (ya da sunucunun adresinde 25'e) veren bir iletişim formu ya da posta eklentisi | Bu sunucudan posta oturum açılarak gönderilmelidir; 25'te her site herhangi bir başkası adına gönderebilirdi | **Sitenin sahibi**, siteyi bir posta kutusunun adı ve parolasıyla oturum açarak gönderecek biçimde ayarlar: bu sunucu web sitelerinin kullanabileceği posta gönderimi sunuyorsa bu sunucunun kendi **587** numaralı portundan, yoksa (burada böyle bir hizmet yoksa ya da §3'teki posta kuralı orada da web sitelerini reddediyorsa) dışarıdaki bir sağlayıcı üzerinden 465 ya da 587'den. Sitenin kartı iki yolu da anar; bu sunucunun hangisini sunduğunu söylemez. Yöneticinin değiştireceği bir şey yok. |
| Bu sunucudaki Redis (6379) ya da Memcached (11211) içinde oturumlar veya önbellekler | Parola sormazlar: her site her sitenin anahtarlarını okuyup değiştirebilirdi | Site başına **sunucu sahibi** karar verir: sahibin dosyasında o sitenin hesabı ve o port için bir kayıt (§11.3). İçeri alınan bütün siteler aynı anahtarları paylaşır; bu yüzden yalnız güvendiğiniz tek bir müşterinin sitelerini alın. Sitenin içinde kendine ait bir önbellek daha iyi yoldur. |
| Bir sitenin kodundan bu sunucuya FTP ya da SSH (kendini FTP ile güncelleyecek biçimde ayarlanmış bir uygulama) | Bir sitenin kodu kendi dosyalarını doğrudan yazar; kendi sunucusuna FTP ya da SSH gerekmez | **Sitenin sahibi** uygulamayı dosyalarını doğrudan yazacak biçimde ayarlar. |
| Sunucu sahibinin bu sunucuya kurduğu bir hizmet (başka herhangi bir port) | CelikPanel'in listesinde yok | **Sunucu sahibi**: o site için bir kayıt ya da her site için bir kayıt (§11.3). CelikPanel'in web sitelerine kapalı tuttuğu bir porttaki hizmet (Redis, Memcached ve SSH dışında) açılamaz: başka bir portta çalışmalıdır. |
| Hiçbir kaydın adlandırmadığı ikinci bir program portu (kendi portunu açan bir uygulama) | Yalnız sitenin kayıtlı portları yanıt verebilir (port koruması) | **Sunucu sahibi**: o sitenin hesabı için o portta dinleme ve ulaşma kayıtları (§11.3). |

### 11.1 Tablonun izin verdikleri

Bir site hesabı bu sunucunun kendi adreslerinde (127.0.0.1, ::1 ve sunucunun genel adresleri)
şunlara ulaşabilir:

- **DNS'e** (53) yalnız `/etc/resolv.conf`'un adlandırdığı çözümleyicilerde, tam adlandırıldığı
  gibi (hiçbiri adlandırılmamışsa sistemin o zaman sorduğu 127.0.0.1 ve ::1). Bu sunucunun kendi
  adresi olan ve ürünün DNS sunucusunun (BIND ya da PowerDNS) 53'te dinlediği adlandırılmış bir
  adres **yalnız UDP** için açıktır: bölge aktarımı TCP ister, böylece bir site o sunucudan
  barındırılan bütün bölgeleri isteyemez. CelikPanel o DNS sunucusunun en son tuttuğunu gördüğü
  adresleri 24 saat saklar; böylece tablo yazılırken yeniden başlayan bir DNS sunucusu orada TCP'yi
  açmış olmaz. Adlandırılmış öteki her çözümleyici: UDP ve TCP.
- **Web sunucusuna** (80, 443).
- **Veritabanı motorlarının portlarına** (bu sunucudaki MariaDB'nin ve her PostgreSQL kümesinin;
  panelin kayıtlarından ve motorların kendi dinleyicilerinden).
- **Posta oturum açma portlarına** — 110, 143, 465, 587, 993, 995 — site hesabı başına **aynı
  anda en çok dört bağlantı**.
- **Kendi programlarının portlarına** (bir Node.js sitesinin, bir uygulamanın ve ikinci portunun,
  yüklenmiş bir programın).
- **Sunucu sahibinin** kendi dosyasında **izin verdiklerine** (§11.3).

Bu sunucunun kendi adreslerindeki geri kalan her şey hemen reddedilir (bir TCP bağlantısı
sıfırlanır, bir UDP gönderimi başarısız olur; hiçbir şey beklemez). Başka sitelerin programları
bunlar arasındadır; bu sunucunun varsayılan olarak reddettiği hizmetler (posta süzgeçlerinin
oturum açması 4190, ikinci bir DNS sunucusunun 1953 ve 8053 portları, VPN tüneli 51820) ve şu **sabit liste de bilerek her siteye kapalıdır**.
Kaynakta tek bir listedir (`internal/sitesandbox/reach.go` içindeki `ReachClosedPorts`, yanında
`ReachOwnerOpenablePorts`); kurallar, bu tablo ve panelin satırları onu paylaşır:

| Port | Orada ne dinler | Sunucu sahibi onu tek bir siteye açabilir mi? |
|---|---|---|
| 21 | FTP: bir sitenin kodu kendi dosyalarını doğrudan yazar, kendi sunucusuna asla FTP ile bağlanmaz (FTP'nin aktarım portları da web sitelerine kapalıdır; bu yüzden bir kayıt yalnız oturum açmayı açardı) | hayır |
| 22 | SSH: aynı biçimde, bir sitenin kodu kendi sunucusuna asla SSH gerektirmez | evet, tam bir kayıtla (kendi oturum açmasını ister) |
| 25 | oturum açmadan verilen posta | hayır |
| 953 | DNS sunucusunun denetim kanalı | hayır |
| 1923 | panel (yeni kurulumların varsayılan portu) | hayır |
| 1924 | veritabanı araçlarının kapısı | hayır |
| 1925 | veritabanı aracının kapısı (CelikDBManager; yalnız araç kuruluyken dinler) | hayır |
| 2083 | alpha.114'ten önce yapılmış kurulumların paneli | hayır |
| 2084 | panelin kurtarma görünümü | hayır |
| 6379 | Redis (parola yok) | evet, tam bir kayıtla |
| 8081 | PowerDNS API'si | hayır |
| 8306 | veritabanı araçlarının yerel sunucusu | hayır |
| 8891 | posta imzalama hizmeti (OpenDKIM) | hayır |
| 8953 | DNS çözümleyicisinin denetim kanalı | hayır |
| 10024, 10025 | posta sisteminin içerik süzgeci: devir portu ve süzgeçten sonra posta sunucusuna geri dönüş yolu (oturum açmadan) | hayır |
| 10040 | giden posta sınırları (postfwd) | hayır |
| 11211 | Memcached (parola yok) | evet, tam bir kayıtla |
| 11332, 11333, 11334 | istenmeyen posta süzgeci (Rspamd; 11334 konsolu) | hayır |
| panelin yapılandırılmış portu | sahibi nereye taşıdıysa panel | hayır |

Bunlardan birini veritabanı portu olarak adlandıran bir kayıt onu açmaz; birini adlandıran bir
program kaydı da onu o sitenin portu yapmaz (başlatılması, portu başka bir programın tuttuğunu
söyleyen sözlerle reddedilir; §11.2). **Sunucu sahibi bunlardan üçünü, her seferinde yalnız tek
bir siteye açabilir:** Redis 6379, Memcached 11211 ve SSH 22; her biri o sitenin hesabı için tam
bir kayıtla (§11.3). Sahibin dosyasındaki hiçbir şey ötekileri açmaz — ne tam bir kayıt, ne bir
`owner_any` portu ya da aralığı: oradaki hizmetler bu sunucudaki bir çağırana güvenir (posta
imzalama hizmeti barındırılan her alan adı için imzalar, panel 127.0.0.1'i bir yöneticinin adresi
sayar, posta sunucusu burada kendisine verilen postayı oturum açmadan alır) ve FTP, açmanın hiçbir
yolu olmadan web sitelerine kapalıdır (bir sitenin kodu kendi dosyalarını doğrudan yazar).
Tablodaki bir port TCP ve UDP için aynı anlama gelir.

**Kuralların sırası (`output` zinciri, çıkış kancasının -150 önceliği).** Bağlantı izlemeden
sonra ve çıkış NAT'ından önce çalışır; böylece hedef sitenin gönderdiği gibi değerlendirilir: bir
konteyner çalışma ortamının yayımladığı bir port ya da sahibin yerel bir hizmete yönelttiği kendi
`dnat`'ı, sunucunun kendi adreslerinden birinden ulaşılınca her yerel port gibi reddedilir.
Sırayla:

1. Her SYN-ACK önce port korumasından geçer (`synack_guard`, aşağıda).
2. Site olmayan bir hesabın paketi: kabul edilir, başka bir şey sorulmaz.
3. Yukarıdaki çözümleyicilerde DNS (UDP ve TCP ya da yalnız UDP): kabul edilir. Bu, üst veri
   reddinden önce gelir, çünkü birkaç bulut DNS'i bağlantı-yerel bir adreste yanıtlar.
4. Bulut sağlayıcılarının üst veri adresleri — `169.254.0.0/16`'nın tamamı, `100.100.100.200`,
   `168.63.129.16` ve `fd00:ec2::254` — sahip hesabı `owner_metadata`'ya yazmadıkça reddedilir
   (sunucunun bulut hesabının kimlik bilgileri oradadır).
5. Yayın (broadcast) ve çoklu yayın (multicast) hedefleri (127.255.255.255 de): kapalı bir porta
   doğru yalnız sahibin Redis, Memcached ya da SSH için tam kaydı kabul edilir, geri kalanı
   `owner_allow` ya da `owner_any` ne tutarsa tutsun kaydedilir ve reddedilir; başka bir porta
   doğru, port hesabın kendi portu ya da sahibin portu değilse reddedilir (oradaki öteki
   protokoller reddedilir).
6. Başka bir sunucu: kabul edilir; bu tablo orada başka bir şey söylemez. Bu sunucunun bir IPv6
   anycast adresi bu sunucu sayılır.
7. Hedef olarak **sitenin kendi portları**: durum ya da yön ne olursa olsun kabul edilir.
8. **Sahibin tam kayıtları** (`owner_allow`: tek hesap, tek port): durum ya da yön ne olursa olsun
   kabul edilir — kapalı listeden önce; böylece sunucu sahibi Redis'i, Memcached'i ya da SSH'yi
   tek bir siteye açabilir. Bu kural öteki her kapalı portu (FTP'ninki dahil) ve panelin
   portlarını dışarıda bırakır; bu yüzden onlardan biri için tam bir kayıt hiçbir şey açmaz.
9. **Kapalı liste**, bağlantının durumuna ya da yönüne bakılmadan: kaydedilir, sonra reddedilir
   (TCP sıfırlamayla, geri kalanı hatayla). Durumsuzdur, çünkü bir sitenin sağlıklı hiçbir paketi
   bu portlardan birine gitmez: bir istemcinin kendi portu sunucunun yerel port aralığından
   (`net.ipv4.ip_local_port_range`, varsayılanı 32768'den başlar) bir porttur ve bu bölümdeki her
   port o aralığın altındadır. Böylece tablo yokken açılmış bir akış (bir temizleme, sunucunun
   güvenlik duvarının yeniden yüklenmesi) burada da kesilir. **Sunucunun yerel port aralığının
   başlangıcında ya da üstünde olan kapalı bir port bu ilk, durumsuz bölümde değildir:** aşağıdaki
   kurallarla, yalnız olağan durumlarda kapalı kalır (§11.2 aralığı düşürülmüş bir sunucuyu
   adlandırır); Redis, Memcached ya da SSH için tam bir kayıt dışında sahibin hiçbir kaydı onu
   açmaz (8. adım öteki her kapalı portu, 11. adım nerede olursa olsun her kapalı portu dışarıda
   bırakır). `net.ipv4.ip_local_port_range`'in başlangıcında ya da üstünde seçilmiş
   bir panel portu web sitelerine yalnız olağan durumlarda kapalıdır; onun altında bir port seçin.
10. Bir bağlantıya ait hata iletileri (`ct state related`): kabul edilir.
11. **Akışı kimin başlattığına değil, paketin nereye gittiğine bakılır.**
    `net.netfilter.nf_conntrack_tcp_loose` 1 iken (varsayılan) izleme kaydı yitmiş bir akış, sonra
    hangi taraf gönderirse ondan alınır; bu yüzden sağlıklı bir istemcinin paketleri yanıt gibi
    görünebilir. Bir istemcinin paketi bu nedenle her durumda hedef portuna göre değerlendirilir:
    oturum açma sınırı (hesap zaten dört bağlantı tutarken bir posta oturum açma portuna **yeni**
    bir TCP bağlantısı sıfırlanır; kurulmuş bağlantılar geçer), sonra sahibin her site için
    kayıtları (`owner_any`; port aralığında nerede olursa olsun, panelin portları dahil, asla
    kapalı bir porta doğru değil), sonra bu sunucunun hizmetleri (`server_tcp`: 80, 110, 143, 443, 465,
    587, 993, 995 ve veritabanı portları; asla kapalı bir port değil).
12. **Bir sitenin programının yerel istemcilere yanıtı:** kendi portundan ya da sahibin orada
    dinlemesine izin verdiği bir porttan (`owner_listen`), yerel port aralığının başlangıcında ya da
    üstündeki bir hedef porta (yerel bir istemcinin kendi portu hep oradadır) giden, yanıt
    yönündeki bir paket: kabul edilir, TCP ve UDP. Sahibin dosyasındaki hiçbir şeyin açmadığı
    kapalı bir porttaki (panelin portları dahil) bir `owner_listen` kaydı burada, 13. adımda ve
    port korumasında hiçbir şey vermez.
13. **Yalnız paketin geçerli biçimde izlenmediği yerde** (`ct state invalid` ya da `untracked`;
    sahibinin geri döngüde bağlantı izlemeyi kapattığı bir sunucuda olduğu gibi): kendi portundan
    ya da `owner_listen` portundan, yerel port aralığının başlangıcında ya da üstündeki bir hedef
    porta giden, çıplak bir SYN olmayan bir TCP paketi: kabul edilir (dinleyicisinin yanıtları).
    Kendi portundan izlenen bir akış, 11. adımda her akış gibi değerlendirilir; böylece bir program
    kendi portunu başka bir yere bağlantının kaynağı olarak kullanamaz.
14. **Kaydedilir, sonra reddedilir:** yanıt yönündeki bir paket yanıt verdiği porta göre
    (`guard_seen`), geri kalan her şey denediği porta göre (`reach_seen`) kaydedilir; hesap tek
    başına `seen_uids`'e girer; TCP sıfırlamayla, geri kalanı hatayla yanıtlanır.

**Port koruması (`synack_guard`, TCP).** Bir sitenin programı hâlâ boş herhangi bir portta dinleyen
bir soket açabilir, ama ona yapılan bir TCP bağlantısı hiç tamamlanmaz: bir site hesabının
SYN-ACK'i yalnız kendi portundan ya da bir `owner_listen` portundan (asla sahibin dosyasındaki
hiçbir şeyin açmadığı kapalı portlardan biri değil) geçer; başka her biri
kaydedilir ve düşürülür. Bu, yerel ve dışarıdaki istemciler için aynıdır. Böylece bir site, başka
bir programın portunu o program yeniden başlarken alıp bağlantılarını alamaz. FTP'nin pasif
portları etkilenmez (vsftpd onları kendi hesabıyla açar). Çekirdeğin **soketsiz** gönderdiği bir
SYN-ACK (SYN çerezi) de bu sunucunun kendi adreslerine doğru, root olmayan bir hesabın
bağlanabileceği ilk port (`net.ipv4.ip_unprivileged_port_start`, varsayılanı 1024) ve üstündeki bir
porttan düşürülür; böylece bir site çerezleri zorlayarak korumayı aşamaz. Bir çerez hiçbir hesap
taşımaz; bu yüzden bu düşürme yalnız sitelerle sınırlı değildir: **bir port bağlantı seli
altındayken** ve çekirdek onu çerezlerle yanıtlarken, bu sunucuda o porttaki hizmete TCP ile ulaşan
programlar da sel sürdükçe reddedilir; hizmetin yerel soket dosyası çalışmaya devam eder ve başka
sunuculardan gelen bağlantılar etkilenmez.

**`net.ipv4.tcp_syncookies=2`.** Çekirdek o zaman her bağlantıyı bir çerezle yanıtlar ve soketsiz
düşürme, 1024 ve üstündeki portlardaki her hizmetin her yerel TCP istemcisini reddederdi. Tablo o
zaman **bu tek kural olmadan** yazılır (geri kalan her şey geçerlidir) ve Şu anki sorunlar sunucu
sahibine bedelini söyler: bir sitenin kendisine ait olmayan boş bir portta dinleyen programı, bu
sunucunun bir programının o porta ilk gönderdiğini (bir parola, kimlik bilgisi taşıyan bir istek)
alabilir; yanıtları yine reddedilir, yalnız kendi port numarası rastlantıyla o sitenin
portlarından biri ya da sahibin açtığı bir kayıt olan yerel bir istemciye doğru reddedilmez. Ajan
`tcp_syncookies`, `ip_unprivileged_port_start` ve `ip_local_port_range` değerlerini tabloyu her
yazışında okur; panelin beş dakikada bir yaptığı okuma da onları yüklü dosyanın yazıldığı
değerlerle karşılaştırır: biri değiştiyse CelikPanel tabloyu yaklaşık beş buçuk dakika içinde
yeniden yazar ve yükler. O zamana kadar, sahip değeri 2'ye çektikten sonra (ve 1'de yazılmış bir
dosyayla yeniden başlatmadan sonra, panelin ilk adımına kadar) bu sunucunun programları 1024 ve
üstündeki portlardaki hizmetlerine TCP ile bağlanamaz ve web sitelerinin web sunucusunun
arkasındaki kendi programları hatayla yanıt verir. Bir programın başlangıcın altında bağlanmasına
izin veren dosya yetenekleri (`setcap cap_net_bind_service`) hesaba katılmaz. Koruma yalnız TCP
içindir.

**Başka sunuculara karşı** tablo, yukarıdaki üst veri adresleri ve yayın ile çoklu yayın dışında
hiçbir şeyi değiştirmez. Bir site başka bir siteyi programının portundan değil, genel adıyla (web
sunucusu üzerinden) çağırır.

### 11.2 Dosyalar, kayıt ve Şu anki sorunlar satırları

**Dosyalar ve birimler** (hepsi D-031 yönetilen dosyalarıdır: sahibin yaptığı bir değişiklik fark
edilir ve korunur; panel kaldırılınca çalışmaya devam ederler):

- `/usr/lib/celikpanel-sandbox/reach.nft` (kip 0600) — CelikPanel'in dosyası. Tabloyu, kümelerini
  ve sayaçlarını tanımlar, yalnız CelikPanel'in doldurduğu kümeleri (siteler, portları, sunucunun
  portları, çözümleyiciler) boşaltıp yeniden doldurur ve kuralları yazar; hepsi tek bir `nft -f`
  işleminde: yeniden yükleme hiçbir an tabloyu ortadan kaldırmaz. Sahibin kümeleri, oturum açma
  sınırının canlı kayıtları ve üç "görülen" küme dosya yeniden yüklenince içeriklerini korur;
  yalnız tablonun kendisi kaldırılınca boşalırlar (`nft flush ruleset`, `nft delete table`,
  sunucunun yeniden başlaması). CelikPanel dosyayı siteler, portları ya da yukarıdaki çekirdek
  ayarları değişince yeniden yazar; yüklenmeden önce `nft --check -f` ile denetlenir ve nft
  reddederse önceki dosya geri konup yüklenir. Bu sunucuda değiştirilmiş bir dosya korunur ve
  olduğu gibi yüklenir; CelikPanel'in metni yanına konur (`reach.nft.celikpanel-pending`) ve
  CelikPanel güncel siteleri ve portları yine kendi kümelerine koyar. O kümelerdeki değişiklikler
  kalıcı olmaz: öğeleri panelin kayıtlarını izler. **Kalıcı seçimler sahibin dosyasına aittir.**
- `/etc/celikpanel-reach/allow.nft` — sunucu sahibinin dosyası (§11.3). CelikPanel onu ilk kurulumda
  (ve yoksa Yeniden aç'ta) yalnız root'un okuyabileceği biçimde oluşturur (0600: kaydı olan
  hesapları adlandırır), başka hiçbir zaman yazmaz; zaten var olan bir dosyanın kipi sahibindir ve
  değiştirilmez; olmayan dosya boş bir listedir.
- `/etc/systemd/system/celikpanel-reach.service` — açılışta, `nftables.service`'ten sonra (yalnız
  sıralama) ve ağ açılmadan önce CelikPanel'in dosyasını, sonra sahibin dosyasını CelikPanel
  olmadan yükler. Sahibin dosyasındaki bir hata sunucuyu hiçbir zaman CelikPanel'in tablosu olmadan
  bırakmaz: o ikinci adımın hatası yok sayılır ve nft'nin sözleri günlüğe gider.
- `celikpanel-reach-guard.timer` ve `celikpanel-reach-guard.service`,
  `/usr/lib/celikpanel-sandbox/reach-guard.sh` ile — tablonun kendi koruyucusu (§11.4).
- `/run/celikpanel-reach.lock` — birimin yüklemeleri ve Ajan'ın yazmaları bu kilidi alır (`flock`;
  birim onu en çok 60 saniye bekler); böylece bir yükleme Ajan'ın değiştirmekte olduğu bir dosyayı
  okumaz.
- `/var/lib/celikpanel-agent-private/sandbox/reach-model.json` — Ajan'ın tabloya koyduklarının kendi
  kaydı (CelikPanel'in tabloyu kurup kurmadığı, birimi ve koruyucuyu bir kez açıp açmadığı,
  sitelerin portları ve bir başlatmanın onları ne zaman eklediği, reddedilen başlatmalar, DNS
  sunucusunun bilinen son adresleri). Türetilmiş bir durumdur: okunamayan bir kayıt
  `reach-model.json.unreadable` adıyla kenara alınır ve bu sunucunun dosyasından ve birimlerinden
  yeniden kurulur (neyin yitirildiğini §11.6 söyler). Panelin veritabanına hiçbir şey eklenmez.

**Kayıtlar ne zaman yazılır.** Tablo, Panel açıldıktan sonraki adımla (birkaç dakika sonra,
sunucu sakinken, hiçbir zaman bir güncelleme sırasında değil) panelin kaydettiği her site ve portla
birlikte yerine konur; yöneticinin Tekrar dene'si aynı adımı çalıştırır. Portu henüz tabloda
olmayan bir program kaydını **başlamadan önce** alır — birimi yazılırken ve panel üzerinden her
başlatma ya da yeniden başlatmada — ve bu olmazsa program başlatılmaz. Durmuş kalacak biçimde
yazılan bir program kaydını panel üzerinden başlatıldığında alır; başka bir yolla başlatılırsa
kayıtsız çalışır ve burada kimseye yanıt vermez. Yeni bir sitenin hesabı, hesap oluşturulur
oluşturulmaz, sitenin kodunu çalıştırabilecek herhangi bir şeyden önce tabloya konur; tablo
yüklüyken bu olmazsa site oluşturulmaz ve siteyi ekleyen kişi bir dakika sonra yeniden
denenebileceğini okur. Bir kayıt yalnız sitesi ya da programı panelin kayıtlarından çıkmışsa, o
hesabın hiçbir süreci portu dinlemiyorsa ve son 15 dakikada eklenmemişse silinir. Bir port aynı
anda tek bir hesabındır: panelin kayıtları bir portu iki site için adlandırdığında portu elinde
tutan hesap onu korur (yoksa önce oluşturulan site), adımda da başlatmada da; öteki site, portu
başka bir programın tuttuğunu söyleyen satırı alır. Kapalı bir portta başlatma da aynı biçimde
reddedilir. Panelin portu hiçbir zaman bir sitenin kaydının adlandırdığı bir porta taşınmaz.

**Yöneticinin okuduğu satırlar.** Her satır nedeni, kimin yapacağını, eylemi ve nasıl
kalkacağını söyler. **Hiçbir satır bir sitenin yaptığından üretilmiş bir komut taşımaz:** sabit
sözler yalnız ürünün kendi komutlarını ve dosyalarını, ürünün listesindeki sayıları ve çekirdeğin
dosyalarındaki değerleri anar.

| Satır | Kim yapar | Eylem | Nasıl kalkar |
|---|---|---|---|
| Henüz yerine konmadı: bir yükleme başarısız oldu (nft'nin sözleri), açılıştan sonraki adım hiç yanıt almadı ya da bilinen bir hata olmadan yerinde değil (örneğin nftables adımdan sonra kuruldu) | yönetici | Tekrar dene (nedenini Ajan'ın günlüğü söyler) | bir yükleme başarılı olunca. Panelin açılışından sonraki adım bittiğinden itibaren (açılıştan sonraki ilk dakikalarda satır yoktur) tablo yerinde olmadıkça ve sunucu sahibi onu kapatmadıkça satır kalır: panel son başarısız yüklemenin sözlerini hiçbir şey yüklemeyen okumaları boyunca korur. Koruyucu henüz yerinde değildir; bu yüzden Tekrar dene'ye ya da panelin sonraki açılışına kadar hiçbir şey kendiliğinden yeniden denemez; satır ve uyarısı o zamana kadar kalır |
| Bu sunucuda nftables kurulu değil, bu yüzden tablo yerine konamıyor | sunucu sahibi | dağıtımın `nftables` paketini kurar (Debian ve Ubuntu: `sudo apt install nftables`; Arch: `sudo pacman -S nftables`), sonra Tekrar dene | tablo yerine konunca. nftables kurulduktan sonraki okuma, Tekrar dene (ya da panelin sonraki açılışı) tabloyu yerine koyana kadar yerini yukarıdaki, bilinen bir hata olmadan yerinde olmayan tablonun satırına bırakır |
| Yüklü ve web sitelerini sınırlıyor, ama panelin tabloyu yerine koyduğuna dair kaydı yok (adım yükleme ile kayıt arasında kesildi ya da kayıt yazılamadı; nedeni biliniyorsa satır söyler). Sitelerin reddedilen portları listelenmeye devam eder | yönetici | Tekrar dene (kaydı yazar) | kayıt yazılınca |
| Yüklü değil (bir temizleme ya da açılışta yüklenmedi) | sunucu sahibi | koruyucunun zamanlayıcısı çalışırken bir şey gerekmez (bir dakika içinde yükler); yoksa Tekrar dene ya da `sudo systemctl restart celikpanel-reach.service`; satır, koruyucunun zamanlayıcısı kapalıyken bunu söyler | tablo yüklenince |
| nft CelikPanel'in dosyasını reddediyor | sunucu sahibi | `sudo nft -c -f /usr/lib/celikpanel-sandbox/reach.nft` satırı gösterir; CelikPanel'in metnini geri koyun, sonra Tekrar dene | yüklenince |
| Dosya bu sunucuda değiştirildi (korunuyor); o sürümde CelikPanel'in kümeleri yok | sunucu sahibi | CelikPanel'in metnini geri koyun (bekleyen dosyadadır) ya da eksik portu veya kümeleri ekleyin, sonra Tekrar dene | onu düzgün bulan sonraki adımda |
| Sahibin dosyası reddediliyor | sunucu sahibi | dosyayı düzeltin, sonra Tekrar dene ya da `sudo nft -f /etc/celikpanel-reach/allow.nft` | yüklenince |
| Kapatıldı; kapatıldı ama hâlâ yüklü; maskelendi | sunucu sahibi | **Yeniden aç** (maskeliyse önce adlandırılan birimler için `sudo systemctl unmask`) | açılıp yüklenince |
| Bir sitenin hesabı denetlenemedi (sınırlı değil) | yönetici | siteyi açın, hesabında neyin yanlış olduğuna bakın, Tekrar dene | onu denetleyen sonraki adımda |
| Sınırlı ama programlarının portlarının kaydı olmayan bir site (hesabı henüz kanıtlanmadı) | yönetici | aynı | aynı |
| Bir programın başlatılması reddedildi ya da durmuş bir programın henüz kaydı yok | yönetici | Tekrar dene; portu başka bir programın tuttuğu durumda o port sunucuda boşaltılır (yöneticinin gördüğü ret onu neyin tuttuğunu söyler: root, bir sistem hizmeti, başka bir sitenin ya da başka bir hesabın programı), sonra program yeniden başlatılır | kayıt yazılınca ya da program onunla çalışınca |
| Artık hiçbir sitenin sahip olmadığı bir hesap numarası için sahibin kaydı | sunucu sahibi | satırı silin, sonra `sudo nft -f /etc/celikpanel-reach/allow.nft` (bu numarayla sonradan açılan bir site onu alırdı) | kayıt gidince |
| Bu sunucu her bağlantıyı bir SYN çereziyle yanıtlıyor (`tcp_syncookies` 2) | sunucu sahibi | `sudo sysctl -w net.ipv4.tcp_syncookies=1` ve `/etc/sysctl.d/99-tcp-syncookies.conf` içinde `net.ipv4.tcp_syncookies=1` satırı | yaklaşık beş buçuk dakika içinde |
| root olmayan hesaplar 1024'ün altındaki portları kullanabiliyor | sunucu sahibi | `sudo sysctl -w net.ipv4.ip_unprivileged_port_start=1024` ve bu satır `/etc/sysctl.d/99-unprivileged-port-start.conf` içinde | aynı |
| Yerel port aralığı sabit listedeki bir portta ya da altında başlıyor | sunucu sahibi | `sudo sysctl -w net.ipv4.ip_local_port_range="32768 60999"` ve `/etc/sysctl.d/99-local-port-range.conf` içinde `net.ipv4.ip_local_port_range = 32768 60999` satırı (CelikPanel çekirdek ayarlarını değiştirmez) | aynı |
| Hâlâ ortak web sunucusu hesabıyla çalışan bir Node.js programı (önceki bir sürümde yapıldı: onu ne tablo ne port koruması sınırlar) | yönetici | sitenin sayfası, "Sitenin kendi kullanıcısıyla çalıştır" (ya da programı kaldırıp yeniden ekleyin) | sitenin hesabıyla çalışınca |
| Programları kendilerine ait olmayan portları dinleyen bir site (kaç tane, ilk onu) | yönetici | sitenin sayfası: programlarını durdurun ya da siteyi askıya alın | portlar bırakıldıktan sonra beş dakika içinde |
| Bir sitenin kodunun reddedildikleri (aşağıda) | yönetici, yalnız bilgi | — | son reddetmeden 24 saat sonra ya da porta izin verilince |

Yeni bir program için boş port kalmadığında program ya da Node.js sitesi ekleme bu nedenle
reddedilir ve kendisine ait olmayan portları dinleyen site satırına yönlendirir.

**Bir sitenin kodunun reddedildikleri.** Tablo, hangi site hesabının burada hangi porta
reddedildiğini (`reach_seen`), kendisinin olmayan bir porttaki yanıtları reddedilenin kim olduğunu
(`guard_seen`) ve reddedilen her hesabı tek başına (`seen_uids`) 24 saat hatırlar. Ajan'ın okuması
bunu **site ve port başına bir satıra** çevirir (birkaç port asla bir satırda değil; en çok 20
satır, sonra "ve N durum daha"). Her satır portun ne olduğunu panelin kayıtlarından ve Ajan'ın
okuduğu dinleyicilerden söyler — sitenin seçtiği hiçbir şeyden değil: **bilerek web sitelerine
kapalı** (sabit liste ve panelin portları, iki türde: Redis, Memcached ve SSH ile hiçbir şeyin
açmadıkları); başka bir sitenin **programı** (adıyla); **bu sunucunun bir hizmeti**
(orada root ya da bir sistem hesabı dinliyor); başka bir hesabın programı; **şu anda orada başka
hiçbir TCP programı dinlemiyor** (o an durmuş bir hizmet ya da UDP kullanan bir hizmet görünmezdi).
Bilerek kapalı olmayan bir port için satır, bu sitenin ona ulaşması (ya da orada yanıt vermesi)
gerekiyorsa sunucu sahibinin sahibin dosyasına sitenin hesap numarası için bir kayıt eklediğini
söyler; dosyanın notları nasıl yapılacağını anlatır. Redis, Memcached ve SSH için, onu bir
siteye yalnız sunucu sahibinin böyle bir kayıtla açabileceğini söyler; öteki her kapalı port için
onu bir siteye hiçbir şeyin açmadığını ve bir sitenin ulaşması gereken, sahibe ait bir hizmetin
başka bir portta çalışması gerektiğini söyler. Kapalı bir porttaki reddetme, onu bir `owner_any`
kaydı kapsasa ya da hiçbir şeyin açmadığı bir port olup tam bir kayıt onu adlandırsa da listelenir
(tablo onu yine de reddetti). Bir yanıt yalnız o hesap o portta
dinlerken ya da port yerel port aralığının başlangıcının altındaysa (orada hiçbir istemcinin kendi
portu yoktur) listelenir. Kodu **ondan fazla** farklı porta ulaşmaya çalışan bir site bunun yerine
tek bir satır alır — "bir tarama böyle görünür" — ilk on portla. Reddedilen denemelerin listeleri
doluyken reddedilen bir site portları olmadan bir satır alır; bu, sorunun o site olduğu anlamına
gelmez. Bir liste 4096 kaydının %90'ını ya da fazlasını tutarken bir satır daha, onun çoğunu tutan
siteyi adlandırır ve ne yapılacağını söyler (denemeler yine reddedilir; liste 24 saat içinde kendiliğinden boşalır).

**Müşterinin bloğu.** Port 25'i sitenin sahibi düzeltir: o **sitenin kendi kartında** her okuyan
(müşteri de, programı olmayan bir sitede de) tek ve sade bir blok görür — site postayı sunucuya
oturum açmadan vermeye çalıştı; bir posta kutusunun adı ve parolasıyla 587 numaralı porttan, bu
sunucu siteyi orada da reddediyorsa dışarıdaki bir posta sağlayıcısı üzerinden 465 ya da 587'den
gönderin (blok bu sunucunun ikisinden hangisini sunduğunu söylemez); başka hiçbir şey etkilenmez. Müşteriye hiçbir yol, tablo adı, komut ya da başka port gösterilmez.
Sınırların içine alınamayan bir siteyi ekleyen ya da kaydı yazılamayan bir program için Başlat'a
basan kişi hiçbir yol, tablo ya da komut anmayan tek ve sade bir cümle okur; nedenini yöneticinin
satırı söyler.

### 11.3 Bir siteye port açmak: sahibin dosyası

`/etc/celikpanel-reach/allow.nft` dosyasına satırlar yazın ve
`sudo nft -f /etc/celikpanel-reach/allow.nft` ile yükleyin (her açılışta ve CelikPanel'in
dosyasının her yüklenmesinden sonra da yüklenir). Dosya `flush set` satırlarıyla başlar, bu yüzden
her zaman listenin tamamıdır: sildiğiniz bir satır sonraki yüklemeden sonra gider. Kendi notları
her biçimi gösterir.

Yalnız hesabının uid'i 1012 olan site (`getent passwd 1012` hangisi olduğunu gösterir) buradaki
9200 portuna ulaşabilir (kayıt başına tek port):

```
add element inet celikpanel_reach owner_allow { 1012 . 9200 }
```

**CelikPanel'in web sitelerine kapalı tuttuğu portlardan böyle tam bir kayıt yalnız üçünü, o
tek siteye açar:** Redis 6379 ve Memcached 11211 — tek bir Redis'e ya da Memcached'e alınan her
site ötekilerin orada tuttuğunu okuyup değiştirebilir, bu yüzden yalnız güvendiğiniz tek bir
müşterinin sitelerini alın — ve SSH 22 (adrese göre yasaklayan araçlar bu sunucunun kendisinden
gelen oturum açma denemelerini yok sayar). **Öteki her kapalı port** (panelin, posta sisteminin,
DNS sunucusunun, veritabanı araçlarının ve FTP'nin: bir sitenin kodu kendi dosyalarını doğrudan
yazar; §11.1'deki tablo) **açılamaz**, ne tam bir kayıtla ne `owner_any` ile: bir sitenin
ulaşması gereken kendi hizmetiniz başka bir portta çalışmalıdır. Bir posta oturum açma portu için
tam bir kayıt o sitenin dört bağlantı sınırını da kaldırır.

Her web sitesi sizin bir hizmetinize 9200 portunda ulaşabilir:

```
add element inet celikpanel_reach owner_any { 9200 }
```

**Bir `owner_any` kaydı, port da olsa aralık da olsa, kapalı bir portu asla açmaz**; port
aralığında nerede olursa olsun (panelin portları dahil). Oturum açma sınırını da kaldırmaz.
İçindeki öteki her port her siteye açılır: bir aralık, içine düşerlerse başka sitelerin
programlarının portlarını (3001–3999, 21000–34999) ve bu sunucunun varsayılan olarak reddettiği
hizmetleri (1953 ve 8053: ikinci bir DNS sunucusu, paketinin varsayılanıyla yerel isteklere bölge
kopyası verir; 4190; 51820) de açar; bu yüzden aralıkları onlardan uzak tutun.

1012 sitesinin bir programı CelikPanel'in ona vermediği 9300 portunda yanıt verebilir:

```
add element inet celikpanel_reach owner_listen { 1012 . 9300 }
```

Açılamayan kapalı bir porttaki (§11.1'deki tablo, panelin portları dahil) bir `owner_listen`
kaydı hiçbir şey vermez.

O site bulut sağlayıcısının üst veri adreslerine ulaşabilir:

```
add element inet celikpanel_reach owner_metadata { 1012 }
```

Kayıtlar bir hesabın numarasını anar. **Bir web sitesi silinir ve yeni bir hesap sonradan aynı
numarayı alırsa kayıt yeni web sitesine geçer**: bir web sitesini silince kaydını da silin. Şu
anki sorunlar, numarasına artık hiçbir sitenin sahip olmadığı bir `owner_allow` kaydını adlandırır.
Yöneticinin site kartı, sahibin o site için ve her site için kayıtlarını yalnız okunur biçimde
listeler; açılamayan kapalı bir port için tam bir kayıt orada listelenmez (siteye hiçbir şey
vermez). nft'nin reddettiği bir dosya Şu anki sorunlar'da nft'nin iletisiyle adlandırılır; dosya
düzeltilene kadar CelikPanel'in tablosu sahibin eklemeleri olmadan yürürlükte kalır.

### 11.4 Görmek, kapatmak ve yeniden açmak

```
sudo nft list table inet celikpanel_reach
sudo nft list set inet celikpanel_reach reach_seen          # burada reddedilen site hesabı . port (24 saat)
sudo nft list set inet celikpanel_reach guard_seen          # yanıtı reddedilen site hesabı . port
sudo nft list set inet celikpanel_reach seen_uids           # reddedilen site hesapları (24 saat)
sudo nft list counter inet celikpanel_reach reach_refused            # reddedilen paketler
sudo nft list counter inet celikpanel_reach port_guard_dropped       # sitenin kendi portu olmayan bir portta el sıkışmalar
sudo nft list counter inet celikpanel_reach synack_nosocket_dropped  # düşürülen soketsiz SYN-ACK'ler
sudo nft list counter inet celikpanel_reach mail_guess_refused       # aynı anda beşinci oturum açma bağlantısı
```

**"Kapalı" nedir.** Açılış birimi `celikpanel-reach.service` kapatıldı ya da maskelendi ya da birim
dosyası silindi: CelikPanel buna uyar ve tabloyu kendiliğinden hiçbir zaman yeniden yüklemez.
**Kapalı olmayanlar:** `reach.nft`'yi silmek (panel onu yaklaşık beş buçuk dakika içinde yeniden
yazar ve yükler; koruyucu bu arada onu bekler) ve `nft flush ruleset` (koruyucu tabloyu yeniden
yükler).

**Kapatmak.** Her satırı ayrı çalıştırın (bir birim dosyasının olmadığını söyleyen bir satır
hiçbir şeyi değiştirmez; ötekiler yine kendi işini yapar):

```
sudo systemctl disable --now celikpanel-reach-guard.timer
sudo systemctl disable celikpanel-reach.service
sudo nft delete table inet celikpanel_reach
```

- **Bir sonraki açılış için kapatıldı, hâlâ yüklü** (birim kapatıldı ya da dosyası silindi, son
  satır çalıştırılmadan): sınırlar sunucu yeniden başlayana kadar geçerlidir ve CelikPanel bu
  arada yeni programların kayıtlarını yüklü tabloya eklemeye devam eder. Son satır işi bitirir.
- **Kapalı** (ve yüklü değil): web siteleri burada sınırlı değildir; CelikPanel dosyasını
  yüklemeden güncel tutar, böylece yeniden açılan tablo bu arada verilen her portu içerir.
- **Maskeli** (birimin ya da koruyucunun zamanlayıcısının `systemctl mask`'i): kapalıyla aynıdır
  ve maske kalkana kadar Yeniden aç hiçbir şey yapmaz. Maskeyi
  `sudo systemctl unmask celikpanel-reach.service celikpanel-reach-guard.timer` kaldırır; sonra
  Yeniden aç'a basın.

**Yeniden açmak.** Yöneticinin o satırdaki **Yeniden aç**'ı eksik olanı (birimi, koruyucuyu,
yoksa sahibin dosyasını) yazar, açar ve tabloyu yükler; iki kez basmak başka hiçbir şeyi
değiştirmez. Birimin dosyası yerindeyse elle:

```
sudo systemctl enable celikpanel-reach.service
sudo systemctl restart celikpanel-reach.service
sudo systemctl enable --now celikpanel-reach-guard.timer
```

(Yalnız `enable --now` tabloyu yeniden yüklemez: birim, hâlâ etkin sayılan tek seferlik bir
birimdir.) Panel yokken silinmiş bir birim elle geri konabilir; elle yazılmış bir dosya sunucu
sahibinindir ve CelikPanel onu olduğu gibi korur. `/etc/systemd/system/celikpanel-reach.service`:

```
[Unit]
Description=CelikPanel: what websites may reach on this server
DefaultDependencies=no
Wants=network-pre.target
After=nftables.service
Before=network-pre.target shutdown.target
Conflicts=shutdown.target
ConditionPathExists=/usr/lib/celikpanel-sandbox/reach.nft

[Service]
Type=oneshot
RemainAfterExit=yes
TimeoutStartSec=150s
ExecStart=/usr/bin/flock -w 60 /run/celikpanel-reach.lock /usr/sbin/nft -f /usr/lib/celikpanel-sandbox/reach.nft
ExecStart=-/usr/bin/flock -w 60 /run/celikpanel-reach.lock /bin/sh -c 'if [ -e /etc/celikpanel-reach/allow.nft ]; then exec /usr/sbin/nft -f /etc/celikpanel-reach/allow.nft; fi'

[Install]
WantedBy=sysinit.target
```

`/etc/systemd/system/celikpanel-reach-guard.service`:

```
[Unit]
Description=CelikPanel: keeps what websites may reach on this server loaded
After=network-pre.target

[Service]
Type=oneshot
TimeoutStartSec=180s
ExecStart=/bin/sh /usr/lib/celikpanel-sandbox/reach-guard.sh
SyslogLevel=notice
LogLevelMax=notice
NoNewPrivileges=yes
ProtectHome=yes
PrivateTmp=yes
```

`/etc/systemd/system/celikpanel-reach-guard.timer`:

```
[Unit]
Description=CelikPanel: keeps what websites may reach on this server loaded

[Timer]
OnBootSec=20s
OnUnitActiveSec=30s
AccuracySec=5s

[Install]
WantedBy=timers.target
```

Sonra `sudo systemctl daemon-reload` ve yukarıdaki üç satır.

**Koruyucu.** Koruyucunun betiği tabloyu her 30 saniyede (açılıştan 20 saniye sonra) denetler.
Açılış birimi kapatılmış, maskelenmiş ya da dosyası silinmişken (günlükte bir kez söylenir),
CelikPanel'in dosyası yokken (CelikPanel'in onu yazmasını bekler), sunucuda `nft` yokken ve nft'nin
"böyle bir tablo yok" dışındaki her yanıtında hiçbir şey yapmaz. Birim etkinken, dosyası yerindeyken
ve tablo yokken birimi yeniden başlatır; birim de iki dosyayı kilidin altında yeniden yükler. O
yükleme başarısız olursa aynı dosya bir dakika sonra, bu biçimde beş denemeden sonra her on dakikada
bir, dosya değişince de hemen yeniden denenir. Her zaman başarıyla biter (başarısız bir yükleme,
Şu anki sorunlar'ın adlandırdığı başarısız `celikpanel-reach.service` olarak görünür) ve günlüğe
yalnız bulduğu şey değişince satır yazar. Posta tablosunun koruyucusunun (§3) bunda payı yoktur.

**Panel kaldırıldıktan sonra** tablo yüklü kalır, her açılışta yüklenir ve koruyucusu onu yüklü
tutar; "Kapatmak"taki üç satır onu kaldırır, sonra dosyalar silinebilir.

### 11.5 Önceki sürüme geri dönmek

**Önce yapılacak iş.** Geri döndükten sonra sunucu sahibi tabloyu, her satırı ayrı çalıştırarak
kapatır:

```
sudo systemctl disable --now celikpanel-reach-guard.timer
sudo systemctl disable celikpanel-reach.service
sudo nft delete table inet celikpanel_reach
```

çünkü önceki sürüm verdiği bir porta hiçbir zaman kayıt vermez: orada yeni bir port verilen bir
program (açılan bir Node.js sitesi, kurulan bir uygulama, oluşturulan yüklenmiş bir program)
kimseye yanıt vermez ve ziyaretçilerin web sunucusu üzerinden ona istekleri hiç tamamlanmaz.

Önceki sürümün bu değişikliğin yazdıklarıyla yaptığı:

- `reach.nft`, sahibin dosyası, `reach-guard.sh`, `celikpanel-reach.service` ve koruyucunun birimi
  ile zamanlayıcısı: onları bilmez ve olduğu gibi bırakır. Yukarıdaki üç satır olmadan tablo yüklü
  kalır, her açılışta yüklenir ve bir temizlemeden sonra yeniden yüklenir, sahibin dosyası
  (oluşturulduğu gibi 0600) ondan sonra yüklenmeye devam eder ve donmuş tablo bu sürümün
  kurallarını korur (tam bir kayıt yalnız Redis'i, Memcached'i ve SSH'yi açar; öteki
  kapalı portları hiçbir şey açmaz); var olan siteler daha dar erişimlerini, programları da
  kayıtlarını korur, yeni programlar ve portlar ise kayıt almaz.
- Geri döndükten sonra açılan bir site, hesabı tabloda olan silinmiş bir sitenin numarasını
  almadıkça tabloda değildir: alırsa o sitenin kayıtlarını ve sınırlarını devralır.
- "Görülen" kümeler ve sayaçlar çekirdeğindir: tabloyla birlikte giderler.
- `reach-model.json` (ve korunmuş bir `reach-model.json.unreadable`): hiç okunmaz.
- Ajan'ın kendi yerel dosyalar listesi bu dosyaların kayıtlarını korur; önceki sürüm yalnız kendi
  kayıtlarını değiştirir.
- Panelin uyarı geçmişi bu satırların geçmiş uyarılarını korur; hâlâ açık olan biri, artık onu
  bildiren bir şey olmadığından yaklaşık on dakika içinde kendiliğinden kapanır.
- Panelin veritabanında geri alınacak bir şey yok: bu değişiklik tablo, sütun ya da ayar satırı
  eklemez.

Bu sürüm yeniden kurulunca bu seçime uyar: Şu anki sorunlar tablonun kapalı olduğunu söyler ve
Yeniden aç'ı sunar; basıldıktan sonra sonraki adım tabloyu günceller.

### 11.6 Hâlâ geçerli olanlar ve bu tablonun kapsamadıkları

**Bir sitenin hâlâ yapabildikleri ya da hâlâ bir bedeli olanlar:**

- **Bu sunucunun ya da CelikPanel'in bir hizmeti yeniden başlarken onun portunu tutmak**
  (Ubuntu 24.04'te ve systemd'nin BPF'siz olduğu her yerde): hizmet, o bırakana kadar başlayamaz.
  TCP üzerinden buradaki programlardan hiçbir şey almaz (port koruması); panel, programları
  kendilerine ait olmayan portları dinleyen bir siteyi adlandırır, ama başlayamayan bir hizmetin
  portunu tutan programı adlandırmaz (sunucuda `sudo ss -ltnp` adlandırır).
- **Bu sunucunun dışındaki istemcilere boş bir portta yanıt vermek**, root olmayan hesapların
  başlangıcında ya da üstünde, SYN çerezleriyle, o port sel altındayken (`tcp_syncookies` 2 ile her
  zaman); düşürülmüş bir `ip_unprivileged_port_start` ile 1024'ün altında da. Böyle bir porta
  dışarıdan ulaşılıp ulaşılamayacağına sunucunun güvenlik duvarı karar verir.
- **Bağlantı seli altında soketsiz düşürmenin bedeli:** bir port sel altındayken bu sunucuda
  onun hizmetine TCP ile ulaşan programlar da reddedilir; yerel soket dosyası çalışmaya devam eder.
- **`tcp_syncookies` 2 iken:** bir sitenin kendisine ait olmayan boş bir porttaki programı, bu
  sunucunun bir programının oraya ilk gönderdiğini alabilir (§11.1).
- **Bir UDP portunu tutmak** (koruma yalnız TCP içindir) ve oraya gönderileni almak; bu sunucudaki
  programlara yanıtları reddedilir, yalnız kendi portu rastlantıyla o sitenin portlarından biri,
  onun için tam bir kayıt ya da bir `owner_any` aralığının içinde (asla kapalı bir port değil)
  olan bir istemciye doğru reddedilmez.
- **TCP Fast Open:** sunucu sahibinin sunucu tarafında Fast Open'ı açtığı yerde, bir istemcinin
  SYN'iyle gönderdiği veri, koruma el sıkışmayı düşürmeden önce kendisine ait olmayan bir portta
  dinleyen programa ulaşır.
- **Bu sunucuda posta kutusu parolalarını yavaşça denemek**, aynı anda dört bağlantıyla. Tablo
  yokken açılıp sonra sunucu tarafından alınan bir oturum açma bağlantısı sayılmaz.
- **Reddedilen denemelerin listelerini doldurmak:** onun ve öteki her sitenin denemeleri yine
  reddedilir, ama liste boşalana kadar (24 saat içinde) öteki sitelerin portları listelenmez; bir
  satır onun çoğunu tutan siteyi adlandırır.
- **Dinleyen programlarla çok sayıda port tutmak:** onları tuttukça hiçbir yeni programa onlardan
  biri verilemez ve portunu tuttuğu bir program başlayamaz; satırı siteyi adlandırır.

**Tablo yokken açılmış akışlar** (bir temizleme aralığı, güvenlik duvarının yeniden yüklenmesi):

- Yerel port aralığının altındaki kapalı listedeki her hizmet her durumda reddedilir.
- Bir sitenin kendi portlarından birinden yerel port aralığının **içindeki** bir hedef porta
  (varsayılan olarak 32768'den: çalışma ortamının 30000–34999 program portları onunla örtüştüğü
  yerde, sahibin yüksek bir portu, orada seçilmiş bir panel portu) açtığı bir akış, bağlantı izleme
  onu öteki tarafın paketinden aldığında ya da paketin geçerli biçimde izlenmediği yerde sürer.
  Aralığın altındaki bir hedefe doğru her durumda kesilir.
- Bağlantı izlemenin önce sitenin kendi paketinden aldığı, sitenin kendi sunucu akışı bir kez
  kesilir (sıfırlamayla) ve istemci yeniden bağlanır.

**Belirli sunucuların sınırları:**

- **Ürünün DNS sunucusunun tuttuğu bir adreste DNS yalnız UDP'dir:** böyle bir sunucuda bir sitenin
  TCP gerektiren büyük yanıtları başarısız olur; çaresi `/etc/resolv.conf`'ta sunucu için bir
  çözümleyicidir.
- **İzlenmeyen geri döngü** (sunucu sahibi orada bağlantı izlemeyi kapattı): bir sitenin kendi UDP
  hizmeti yerel istemcilere yanıt veremez ve istemcinin portu satırında denediği bir port olarak
  görünebilir.
- **Yerel port aralığının altında bir kaynak portuna bağlanan yerel bir istemci** bir sitenin
  programıyla konuşursa yanıt alamaz: programın yanıtı reddedilir, bu yüzden istemci hemen
  reddedilmez, bağlantısı zaman aşımına uğrayana dek (yaklaşık iki dakika) bekler.
- **Düşürülmüş bir yerel port aralığı:** başlangıcında ya da üstündeki kapalı portlar yalnız olağan
  durumlarda kapalıdır (satırı bunu söyler); sahibin hiçbir kaydı onları açmaz, orada seçilmiş bir
  panel portu da aynı biçimde olağan durumlarda kapalı kalır.
- **Yerel port aralığının başlangıcı tablo yazılırken okunur.** Sunucu sahibi aralığı
  **düşürdükten** sonra, yerel istemcilere yanıt veren bir sitenin programı, CelikPanel tabloyu
  yeniden yazana kadar onların bir kısmını (web sunucusunun ona yaptığı bağlantıların yaklaşık
  yarısını) reddedebilir: panel çalışırken yaklaşık beş buçuk dakika içinde kendiliğinden, Tekrar
  dene ile hemen; panel dururken hiç. Sahip aralığı **yükselttikten** sonra hiçbir şey kesilmez.
- **Bu sunucudaki konteynerler ve sanal makineler** başka sunucular sayılır.
- **Sağlayıcının bu sunucuya bire bir eşlediği** ve sunucunun arayüzlerinden birinde olmayan
  **genel bir adres** başka bir sunucu sayılır: ona açılan bir bağlantı sağlayıcı üzerinden geri
  gelir ve yalnız bu sunucunun dışarıya sunduklarına ulaşır.
- **Çekirdek ayarları** sunucu sahibi değiştirince panel çalışırken yaklaşık beş buçuk dakika
  içinde izlenir; panel olmadan tablo en son yazıldığı gibi kalır.
- **CelikPanel'in onu ilk yazmasından önce maskelenmiş bir açılış birimi** sahibin "kapalı"sı
  olarak okunmaz.

**Kayıtların belirledikleri:**

- **Kapalı bir portta kayıtlı bir site** (20 Kasım 2026 port kurallarından önceki bir kayıt ya da
  durmuş bir sitenin portuna taşınan panel portu) o portu almaz: programı orada kimseye, web
  sunucusu da dahil, yanıt vermez ve panel siteyi adlandırır. Tek istisna önceden 1924'te kayıtlı
  bir Node.js sitesidir: o portu korur, kendi kodu kendi programına ulaşır, başka siteler ulaşamaz
  ve o kayıtlıyken veritabanı araçlarının kapısı kapalı kalır.
- **Hâlâ ortak web sunucusu hesabıyla çalışan bir program**, taşınana kadar ne tabloyla ne port
  korumasıyla sınırlıdır (satırı nasıl yapılacağını söyler).
- **Bayat bir kayıt:** Ajan'ın kaydından çıkarılması yitmiş bir site, sonraki adım onu düşürene
  kadar (birkaç dakika) kaydını korur; bu arada o porttaki başka bir sitenin başlatılması portun
  alındığını söyleyen satırla reddedilir.
- **Aynı anda iki kaydetme bir portu iki site için kaydederse:** ilki onu korur; öteki portun
  alındığını söyleyen satırı alır.
- **Okunamayan bir kayıt** bu sunucunun dosyasından ve birimlerinden **yeniden kurulur**:
  reddedilen başlatma notları yitirilir (satırları sonraki reddetmeyle geri gelir), her portun 15
  dakikalık tutuluşu yeniden kurulmadan başlar (daha geniş, asla daha dar: bir sitenin bıraktığı
  bir port kaydını on beş dakikaya kadar daha koruyabilir) ve son adımın bulduğu satırlar sonraki
  adımla geri gelir. **Kayıt da, Ajan'ın açılış birimini yazdığına dair notu da yitirilirse**,
  panelin sonraki açılışı kapatılmış birimi henüz kurulmamış sayar ve sunucu sahibi kapatmış
  olmasına rağmen tabloyu yeniden açar; sahip onu yeniden kapatır (§11.4).
- **Bir `owner_any` aralığı** içindeki her portu, başka sitelerin programları da dahil, her
  siteye açar; asla kapalı bir portu değil (§11.3).
- **Ortak PHP:** hâlâ ortak PHP hizmetindeki siteler tablonun içindedir, ama kendi PHP
  hizmetlerine taşınana kadar başka müşterilerin adlarını ve süreçlerini görmeye devam eder.
- **SSH hakkı:** verilmiş bir hesap yüklenmiş programları kendi giriş oturumlarında çalıştırır.
  Bunlar sitenin üç sınırını, sitenin diliminin yanında ve ona eklenmeyen ayrı bir pay olarak taşır
  (§9.6); ama sitenin birimleri değildir: birimlerin dar görünümünün ve sistem çağrısı kurallarının
  dışındadır, erişiminin dışında asla.

**Bu tablonun kapsamadıkları:**

- **Hedefi bir ana bilgisayar adı olan vekil (proxy) türünde bir site.** Web sunucusu (bir site
  hesabı değil) adı istek anında çözer; bu yüzden böyle bir site üzerinden bir müşteri bu sunucunun
  kendi portlarına geri döngüden ulaşabilir — yöneticinin adres listesinin ötesinden panelin oturum
  açması, istenmeyen posta süzgecinin konsolu, başka sitelerin programları. Bu tablo bunu göremez.
- Panel 127.0.0.1'i hâlâ yöneticinin adres listesinin içinde sayar (yukarıdaki madde ona nasıl
  ulaşıldığıdır).
- Sahibin **dışarıdaki** bir adresten yerel bir hizmete kendi yönlendirmesi "dışarısı" sayılır ve
  geçer.
- Unix soketleri (MariaDB'ninki, PostgreSQL'inki, posta hizmetlerininki): bu tabloyu değil dosya
  kipleri belirler. Bir sitenin yerel soket üzerinden kendi PostgreSQL rolü ve başka müşterilerin
  listeleyebildiği adlar bu tablonun konusu değildir.
- **Paylaşılan PHP hizmetinin yetenekleri** (10 Aralık 2026 notu). Paylaşılan PHP hizmeti
  dağıtımın kendi birimidir ve dağıtımın ona verdiği yetenek kümesini korur; CelikPanel'in bir
  sitenin kendi birimlerine yazdığı sınırlar onu değiştirmez. Orada yapılan tek deneme (9 Aralık
  2026 laboratuvarı) yine bu tabloyla değerlendirildi.
