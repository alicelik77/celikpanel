# Müşteriler arası ayrım: dosyalar, bağlantılar, adlar ve posta imzası

*20 Kasım 2026 · Kaynakta var, bileşen testlerinden geçti. Bağlantı kuralı Debian 13'ün kendi
nginx 1.26.3 programıyla, ayrı bir deneme klasöründe de denendi. Debian 13 ve Ubuntu 24.04
üzerinde iki müşteriyle laboratuvar turu hâlâ açık (adımlar sonda).*

İngilizcesi: [TENANT-ISOLATION.md](TENANT-ISOLATION.md).

Sahibin 20 Kasım 2026 kuralı: root yalnız yöneticidedir. Bir bayi ya da müşteri başka bir
müşterinin ya da sunucunun hiçbir şeyini okuyamaz, değiştiremez, listeleyemez. Bu sayfa, bir
müşterinin web sunucusu üzerinden başka bir müşterinin dosyasını okumasına ve bir site hesabının
sunucuda başka hangi sitelerin olduğunu öğrenmesine karşı yapılanları anlatır.

## 1. Sitenin klasöründeki bağlantılar

**Sorun.** nginx'in işçi süreci her sitenin dosyasını web sunucusunun grubuyla (`www-data`,
`nginx` ya da `http`) okur: her site ev dizini `<site hesabı>:<web grubu> 0750`'dir. Bu
değişiklikten önce, müşterinin kendi klasörüne koyduğu bir bağlantı (zamanlanmış görevle, SFTP
ile, PHP'nin `symlink()` işleviyle ya da bir Node.js sitesiyle) nginx tarafından bu grubun
okuyabildiği her dosyaya izleniyordu: başka bir sitenin veritabanı parolalı ayar dosyası, web
postasının ve veritabanı araçlarının gizli bilgileri. nginx'in varsayılanı `disable_symlinks off`'tur.

**CelikPanel'in artık yazdığı.** Bir sitenin dosyalarını sunan her sunucu bloğunda (PHP ve statik
siteler, Node.js sitesinin `public/` klasörü; içlerindeki parolalı klasörler, hata sayfaları ve
sertifika doğrulama konumu dahil):

```nginx
disable_symlinks if_not_owner;
```

nginx bir bağlantıyı yalnız bağlantının ve gösterdiği dosya ya da klasörün sahibi aynıysa izler.
`from=` bilerek yok: `from=<belge kökü>` ile nginx belge kökünün kendisini denetlemez; site hesabı
kendi ev dizininin sahibidir, `public_html`'i başka bir sitenin klasörüne giden bir bağlantıyla
değiştirebilir. `from=` olmadan yolun tamamı denetlenir.

Kaynak: nginx belgeleri, `disable_symlinks` (ngx_http_core_module,
<https://nginx.org/en/docs/http/ngx_http_core_module.html#disable_symlinks>, 20 Kasım 2026'da
okundu). Yönerge nginx 1.1.15'ten beri var; Debian 13 (1.26) ve Ubuntu 24.04 (1.24) ikisinde de
bulunur, dağıtım yapılandırma matrisi üretilen dosyayı her sürümün kendi `nginx -t`'siyle denetler.
Belgeye göre `on` ve `if_not_owner` ek işlem yükü getirir: yolun her parçası açılır ve sahibi
karşılaştırılır, istek başına birkaç sistem çağrısı.

Debian 13'ün nginx 1.26.3 programıyla, iki ayrı hesaba ait sitelerden oluşan ayrı bir deneme
ağacında ölçüldü:

| İstek | Önce | Şimdi |
|---|---|---|
| A sitesinde B'nin dosyasına giden bağlantı | 200, B'nin dosyası | 404 (`try_files` yoksa 403) |
| A sitesinde root'a ait ortak bir dosyaya giden bağlantı | 200 | 404 |
| A sitesinde A'nın kendi dosyasına giden bağlantı | 200 | 200 |
| A'nın `public_html`'i B'nin klasörüne giden bağlantıyla değiştirildi | 200 | 404 (403); belge kökünün yolunu `from=` ile verince 200 |
| A'nın `public_html`'i A'nın başka bir klasörüne giden bağlantı (yayın düzeni) | 200 | 200 |

**Gerçek bir sitede değişen.** Sitenin kendi dosyasına ya da klasörüne giden bağlantı çalışmaya
devam eder. Başka bir hesaba ya da root'a ait dosyaya giden bağlantı (örneğin `/usr/share`
altındaki ortak bir kütüphane) artık sunulmaz: dosyanın bir kopyasını siteye koyun. Yedekten geri
yüklenen bağlantılar çalışır: geri yükleme bağlantıları sitenin hesabına verir.

**Bağlantının neden çalışmadığı nasıl öğrenilir (D-024).** nginx nedeni sitenin hata günlüğüne
yazar: `openat() "<yol>" failed (40: Too many levels of symbolic links)`. Barındırma → Günlükler →
Hata günlüğü bu satırların üstünde satırın ne demek olduğunu ve ne yapılacağını tek düz cümleyle
söyler.

**Sahibin kendi kuralı korunur (D-022).** Sunucu sahibi bir site için `disable_symlinks`'i kendisi
koyduysa (`/etc/nginx/celikpanel-sites.d/<alan adı>/` içinde bir dosya, değiştirdiği bir site
ayar dosyası ya da yöneticinin ek yönergeleri), CelikPanel kendi satırını yazmaz: nginx aynı
blokta yönergeyi iki kez kabul etmez ve sahibin seçimi geçerli kalır.

**Var olan siteler.** Güncellemeden sonra Panel açılırken her sitenin sanal konak dosyası yeniden
üretilir. Hâlâ CelikPanel'in değişmemiş metni olan dosya yeni satırı alır. Sahibin değiştirdiği
dosya olduğu gibi korunur; CelikPanel'in yeni metni yanında `<dosya>.celikpanel-pending` olarak
durur ve site Barındırma → Yapılandırma'da listelenir; ne zaman alınacağına sahip karar verir
(D-031).

Web postasının ve veritabanı araçlarının sanal konakları değişmedi: klasörleri yalnız root'un
değiştirebildiği paket dosyalarıdır, müşteri oraya bağlantı koyamaz. Yalnız doğrulama yapan bloklar
(`mail.<alan adı>`, posta ayar adları) root'a ait bir klasörden yalnız sertifika doğrulamasını sunar.

## 2. Bayi ve müşterilerin ek nginx yönergeleri

Yalnız yönetici sunduysa ve plan içeriyorsa. Bayi ya da müşteri metninde artık reddedilenler
(yöneticinin metni sınırlanmaz):

| Yönerge | Neden |
|---|---|
| `disable_symlinks` | yukarıdaki bağlantı kuralını bir konumda kaldırırdı |
| `autoindex`, `random_index` | nginx belgesine göre `disable_symlinks`'i dikkate almazlar; bir bağlantı üzerinden başka sitenin klasörünü listelerlerdi |
| `xslt_stylesheet` | dosyasını nginx'in ana süreci yapılandırmayı her yüklediğinde root olarak okur |
| `fastcgi_param` / `scgi_param` / `uwsgi_param` `PHP_VALUE` ya da `PHP_ADMIN_VALUE` | php-fpm bunları istek için php.ini ayarı olarak uygular; planın PHP sınırlarını kaldırabilirlerdi ([php.net, FPM yapılandırması](https://www.php.net/manual/en/install.fpm.configuration.php); php-src `sapi/fpm/fpm/fpm_main.c` tam olarak bu ikisini okur) |

`auth_basic_user_file`, sitenin ev dizinindeki bir dosya için izinli kalır. Agent artık metni
yazmadan önce dosyanın `/`'den hiçbir bağlantı izlenmeden ulaşılan düz bir dosya olduğunu da
kanıtlar (openat2, RESOLVE_NO_SYMLINKS); önceden yalnız yolun harfleri denetleniyordu. Sonradan
bağlantıya dönüşen dosya sitenin bir sonraki üretiminde reddedilir. Parolalı klasörler özelliği
bunların hiçbirine gerek duymaz.

Güncellemeden önce kaydedilmiş ve yeni kuralların reddettiği bir metin artık kullanılmaz: bir
sonraki üretimde CelikPanel kendi kopyasını kaldırır (sahibin değiştirdiği kopya korunur), Web
sunucusu ekranı hangi satırın artık izinli olmadığını söyler. Sitenin başka hiçbir şeyi değişmez.

## 3. Bir site hesabının başka siteler hakkında öğrenebildikleri

- **Site başına yapılandırma dosyaları.** Sanal konak dosyaları, CelikPanel'in her site için
  yazdığı ekleme dosyaları (`/etc/nginx/celikpanel-managed.d/<alan adı>/`) ve PHP-FPM havuzları
  artık `0644` değil `0640` yazılır (root ve Agent'ın grubu `celikpanel`). nginx'in ve PHP-FPM'in
  ana süreçleri yapılandırmayı root olarak okur. systemd birimleri `0644` kalır: systemd bir
  birimin ayarlarını D-Bus üzerinden her yerel kullanıcıya zaten söyler.
- **Barındırma kökü.** `/var/www/celikpanel` ve içindeki `sites` klasörü `0711`'dir: her hesap
  içinden geçer, yalnız root listeler. Bir sitenin ev dizini `sites/<alan adı>`'dır (D-053);
  bu yüzden korumalı alanın dışındaki bir hesap, bir alan adının klasörü var mı diye içine
  girmeyi deneyerek anlayabilir. Bu, ad hizmetinin zaten yayımladığından (barındırılan her alan
  adı DNS'te yanıt verir) ve `/etc/passwd`'in zaten listelediğinden (site hesabının adı alan
  adından yapılır) fazlasını söylemez; ev dizininin kendisi `<site hesabı>:<web grubu> 0750`
  kalır.
- **Ek girişler (FTP/SFTP).** Kullanımdaki bir ada, kimde olursa olsun (başka aboneliğin girişi,
  bir sistem hesabı ya da grubu) tek cevap verilir: "the name … cannot be used on this server".

**Var olan sunucular.** Agent güncellemeden sonraki ilk açılışında, hiçbir iş almadan önce kipleri
bir kez düzeltir: hâlâ `0644` olan CelikPanel'in kendi değişmemiş dosyaları `0640`, `0755` olan
barındırma kökü `0711` olur. `sites` klasörü her site kurulurken `root:root 0711` yapılır ve hiç
`0755` olmadı. Başka her kip sahibin seçimidir ve korunur;
Agent'ın günlüğü bunu yazar (`tenant file modes: kept …`). Bir makbuz
(`/var/lib/celikpanel-agent-private/tenant-file-modes-v1.done`) düzeltmenin yapıldığını kaydeder;
sahibin sonradan koyduğu kip asla geri çevrilmez. Eski kipleri isteyen sahip için geri alma:
dosyalara `chmod 0644`, barındırma köküne `chmod 0755`; CelikPanel sonraki her yazmada dosyanın kipini korur.

**Hâlâ görünenler ve nedeni.** `/etc/passwd` her site hesabını listeler ve hesap adı alan adından
yapılır; `/etc/nginx` ile `/var/log/nginx` içindeki dosya adları ve `/proc`'ta her süreç komut
satırıyla görünür. Bunlar 4. bölümdeki değişiklikleri gerektirir.

**Sitenin kendi birimlerinden (R4b, 16 Aralık 2026).** Sitenin kodunu çalıştıran her birimin
(programlar, Python uygulamaları, hizmet uygulamaları, Node.js siteleri, sitenin kendi PHP hizmeti,
bunların derleme, kurulum ve araç adımları ve zamanlanmış görevler) içinde `/etc/passwd` ve
`/etc/group` yalnız sistemin hesaplarını ve sitenin kendi hesabını tutan süzülmüş bir kopyadır;
nginx'in dosyaları, günlükler, posta eşlemeleri, bölge dosyaları, birim dosyaları ve sistem veri yolu
gizlidir; zamanlanmış görev yalnız kendi hesabının süreçlerini görür
([SITE-SANDBOX.tr.md](SITE-SANDBOX.tr.md) §2.3). Sitenin SSH, SFTP ve FTP oturumları ve önceki
sürümlerin ortak havuzundaki bir sitenin PHP'si böyle birimler değildir; yukarıdaki görünümü korur.

**Bağlama tablosu (R4c, 17 Aralık 2026).** Altına sitelerin klasörleri bağlanan klasörlerin
(`/run/celikpanel-sandbox`, çalışan her site birimi için bir bağlama; `/run/celikpanel-ftp`, girişlerin
hapisleri; `/var/www/celikpanel/access`, dosya erişimi görünümleri, yalnız dosya erişimi olan sunucuda) her biri
kendine ait bir eş grubunda paylaşımlı olan kendi bağlama noktasıdır (korumalı alan yardımcısı bunu her
bağlamadan önce, ajan da kendi denetiminde yapar) ve yukarıdaki her birim üçünü de gizler; bu, her
klasörün bağlamasının birimdeki kopyasını ayırır, böylece sonra yapılan bir bağlama birimde konacak yer
bulamaz. Bu yüzden bir sitenin birimi çekirdeğin bağlama tablosundan
(`/proc/self/mountinfo`) kendi klasörünü okur, başka hiçbir sitenin klasör adını (alan adını) okumaz;
programı ya da PHP'si ondan önce başlamış bir sitenin de, sonra başlayan bir sitenin de; sahibin kendi
bağlamaları ve ayırmaları her birime ulaşmaya devam eder ve bir sitenin bağlaması site durunca diğer
her hizmetten çıkar ([SITE-SANDBOX.tr.md](SITE-SANDBOX.tr.md) §1a, §2.3). Zamanlanmış bir görev diğer
sitelerin klasörlerini eskisi gibi listeleyemez, okuyamaz (sitelerin klasörü `0711`'dir).

**Bir hesap değişikliğinden sonra (R7, 17 Aralık 2026).** Herhangi bir hesabı açmak ya da silmek
`/etc/passwd` ve `/etc/group` dosyalarını yeniden adlandırarak değiştirir; bu, süzülmüş kopyayı çalışan
her site biriminden kaldırıyordu: o andan bir sonraki başlangıcına kadar bir sitenin kodu her müşterinin
hesap adını ve klasörünü yeniden okuyordu. Artık ajan çalışan her birimin kopyasını o birimin içine
salt-okur olarak geri bağlar ve geri okur: kendi hesap ve paket komutlarından hemen sonra, işlem yanıt
vermeden önce; `/etc` üzerindeki izlemesi dosyaların herhangi biri tarafından değiştirildiğini
gördüğünde; başlangıcında ve on dakikada bir. Sunucunun kendi bağlama ad alanına asla girmez (bir birimin
root yardımcıları birim başlarken ya da dururken orada çalışır), hâlâ root olarak çalışan bir sürece ve
dosyanın üzerinde durduğu bağlamanın hâlâ sunucununkilerin eşi olduğu bir ad alanına da girmez; böylece
onarım sunucunun kendi dosyalarına bağlama yayılımıyla da ulaşamaz; bunlardan biri anlaşılamıyorsa onarım
reddedilir. Yine de sunucunun kendi dosyaları üzerinde onarımın kendi bağlaması durursa (ne zaman
belirdiğiyle değil, dosya sistemi ve görünüm klasörünün altındaki kaynağıyla ya da systemd'nin gizli
dosyalar düğümü olmasıyla tanınır) ajan onu bir
geçiş baktığı anda kaldırır: bir onarım sırasında hemen, ya da bir onarımdan sonraki denetim
yapılamadığında veya ajan yeniden başladığında bir sonraki geçişin başında; sonra onarımı kapatır ve
Şu anki sorunlar'da kritik olarak adlandırır. CelikPanel'in olmayan bir bağlama (sahibinki), onarımınkinin
üstündeki de, asla kaldırılmaz; günlük onu sunucunun iki bağlama tablosunun her birinde bir kez adlandırır.
systemd'nin gizli dosyalar düğümünün ya da görünüm klasörünün içindeki bir dosyanın bu dosyalardan biri
üzerindeki bağlaması, kim yapmış olursa olsun, onarımınki sayılır (bkz. SITE-SANDBOX.tr.md §2.4). Kalan, yeniden adlandırma ile onarım arasındaki andır: izlemeyle onlarca milisaniye, bir ile
dört site hesabıyla ölçüldü; her görünüm değiştiğinde site sayısıyla büyür, çünkü her geçiş önce
görünümleri yeniden yazar. Seyrek bir kaza değildir: bir sitenin kendi panel kullanıcısı onu istediği an
doğurabilir (FTP ya da SFTP girişleri ekleyip kaldırarak, SSH'yi açıp kapatarak) ve o sitenin döngüde
okuyan bir süreci bu anda gerçek `/etc/passwd` dosyasının tamamını okuyabilir (her hesabın adı, uid'i ve
ev klasörü; dosyaları asla). Ajan dururken de çalışan bir birim bir sonraki başlangıcına dek gerçek
dosyaları okur ([SITE-SANDBOX.tr.md](SITE-SANDBOX.tr.md) §2.4).

## 3a. Yeni bir PHP sitesinin PHP'sinin ulaşabildikleri (2 Aralık 2026)

*Yalnız bileşen olarak test edildi, gerçek bir sistemde henüz kanıtlanmadı; Debian 13 ve Ubuntu
24.04 üzerindeki denetim henüz yapılmadı.* Bu sürümden itibaren oluşturulan bir PHP sitesi
PHP'sini kendine ait bir hizmette, `celikphp-<kimlik>`, sitenin hesabıyla, sitenin diliminde ve
site korumasında çalıştırır ([SITE-SANDBOX.tr.md](SITE-SANDBOX.tr.md) §10). Var olan siteler
ortak havuzu korur; bu sürüm onları taşımaz.

**Artık yapamadıkları:**

- başka sitelerin dosyalarını görmek: barındırma ağacı boş, salt okunur bir tmpfs'tir ve içine
  yalnız sitenin kendi ev dizini geri bağlanır;
- başka bir sitenin PHP yapılandırmasını okumak (`/etc/celikpanel-php/<kimlik>.conf`
  `root:<site grubu> 0640`'tır, yalnız o sitenin grubu okur; klasör `root:root 0711`'dir, içinden
  geçilir ama listelenemez);
- başka bir sitenin PHP soketine bağlanmak: `/run/celikphp/<kimlik>/php.sock` `0660`'tır ve
  erişim kuralı yalnız web sunucusunun hesabına izin verir, klasörü listelenemez; ortak `/run/php`
  ve `/run/php-fpm` gizlidir;
- kendi soketinin yerine başka bir havuzun (web postasının, veritabanı araçlarının, önceki
  biçimdeki bir sitenin) soketine bağlantı koyup yolu izleyen nginx'e sitenin dosyasını başka bir
  hesapla çalıştırtmak: ana süreç hesabın `/run/celikphp/<kimlik>/fpm` klasöründe dinler; nginx
  o klasörü hiç kullanmaz. Her başlatmadan önce birimin bir root adımı o klasörü yapar, orada
  kalanı bağlantı izlemeden boşaltır ve hesaba verir. Ana süreç dinlemeye başlayınca birimin root adımı o klasörü `root:root
  0711` yapar (böylece sitenin hesabı denetimle yayımlama arasında oradakini değiştiremez;
  sınırın dayandığı şey root'un klasöründeki yayımlanmış addır, hesap onu ne yeniden
  adlandırabilir ne de değiştirebilir), onu
  bağlantı izlemeden denetler (tam bir girdi, `php.sock`, dinleyeni hizmetin ana süreci olan,
  sitenin hesabına ait bir soket) ve ancak ondan sonra aynı soketi root'un klasöründe, nginx'in
  kullandığı yol olan `/run/celikphp/<kimlik>/php.sock` sert bağlantısı olarak yayımlar;
  reddedilen adım hiçbir şey yayımlamaz, her durdurma yayımlanmış adı kaldırır. Root'un kendi
  okuyucuları bağlanmadan önce yayımlanmış yolu denetler ([SITE-SANDBOX.tr.md](SITE-SANDBOX.tr.md)
  §10);
- sistem veri yolu üzerinden sunucunun birimlerinin özelliklerini (bir araç adımının komut satırı
  dahil) okumak: `/run/dbus` ondan ve araç adımlarından gizlidir;
- panelin klasörlerine, `/root`'a ya da posta kuyruğuna ulaşmak;
- yetki ya da yetenek kazanmak, hata ayıklama, bağlama (mount) ve ham G/Ç sistem çağrılarını
  kullanmak;
- bir portu dinlemek (`SocketBindDeny=any`, çekirdeğin uyguladığı yerde);
- 25 numaralı porttan posta göndermek (SITE-SANDBOX.tr.md §3'teki SMTP engeli);
- bulut üst veri adreslerine ulaşmak.

**Hâlâ yapabildikleri:** bu sunucunun kendisindeki hizmetlere ve gizlenmemiş soketlerine bağlanmak:
web sunucusu, veritabanları, posta giriş portları, DNS, sitenin kendi programları, sunucu sahibinin
açtıkları ve hesabının açabildiği yerel soketler; girişi olan her biri kendi girişini ister. Web
sitelerinin bu sunucuda erişebildikleri henüz sınırlanmamışsa (güncellemeden birkaç dakika sonraki ilk panel adımından itibaren Şu anki sorunlar bunu sunucunun yöneticisine söyler) orada
dinleyen her şey de buna dahildir; kuruluysa Redis ya da Memcached, başka sitelerin programları ve
CelikPanel'in kendi portu dahil (erişim tablosu, aşağıdaki "Bir sitenin kendi sunucusunda
ulaşabildikleri"). Dış adreslere de bağlanır (587 ya da 465 üzerinden dış bir sağlayıcıyla posta
dahil). Bu sunucunun kendi 465 ve 587 portları hariç: bu sunucunun arayüzlerinden birinde
yapılandırılmış bir adrese giden trafik geri döngü arayüzünden çıkar ve orada bu iki port,
CelikPanel'in kendi posta gönderim hizmetleri için istisna yazılmadıkça sitenin koduna kapalıdır
(SITE-SANDBOX.tr.md §3'teki posta kuralı). R4b'den beri `/etc/passwd` ve `/etc/group` dosyaları
yalnız sistemin hesaplarını ve kendi hesabını tutar, `/etc/nginx` ve `/var/log` ondan gizlidir
(bölüm 3); başka hesapların süreçleri ondan gizlidir
(`ProtectProc=invisible`, systemd 247 ve sonrası).

**Panelin böyle bir site için kendi adımları** (2 Aralık 2026, yalnız bileşen olarak test edildi): bir uygulama
kataloğunun kurucusu, ondan sonraki adımlar ve kaldırması ile WordPress araçlarının envanteri,
dosya kopyaları, veritabanı adımı ve bakım anahtarı, tam olarak bu korumayla, sitenin diliminde
`celiktool-<kimlik>` olarak çalışır; buna ek olarak panelin araç klasörleri boş ve salt-okur
görünür, yalnız adı verilen dosyalar geri bağlanır ([SITE-SANDBOX.tr.md](SITE-SANDBOX.tr.md)
§10.1). Önceden bunlar sitenin hesabıyla, hiçbir koruma olmadan çalışıyordu; bu yüzden bir kurucu
ya da WordPress'in kendi veritabanı adımı, sitenin denetlediği kodu sitenin PHP'sinden daha geniş
erişimle çalıştırıyordu. Önceki biçimdeki bir site (PHP'si ortak havuzda) bu adımları önceki
çalıştırıcılarla, hesabıyla ve hiçbir koruma olmadan çalıştırır.

Bu adımlar için ayrıca geçerli olanlar (iki bağımsız incelemeden sonra düzeltildi, 3 Aralık 2026):

- bir katalog kurucusunun veritabanı kullanıcısı ve yöneticinin e-posta adresi, her yerel hesabın
  okuyabildiği komut satırında değil, parolalarla birlikte standart girişten geçer;
- bir adımın sabit dosyalarının klasörleri, bir dosyaları yazılmadan ya da kullanılmadan önce
  denetlenir (root'un, başkası yazamaz, bağlantı değil);
- bir adım hesabının ek gruplarını korur (systemd bunları bırakmanın yolunu sunmaz): CelikPanel'in
  bir site hesabına verdiği tek ek grup sshd'nin işareti `celikpanel-site`'tır ve hiçbir dosya
  açmaz; sahibin bir site hesabına elle eklediği grup sitenin adımlarına ve PHP hizmetine de geçer;
- bir sitenin silinmesi önce çalışan adımını durdurur ve silinmekte olan sitenin hiçbir adımı
  başlamaz;
- bir dökümü yükleyen MariaDB istemcisi (geri yükleme, kopya, içe aktarma) `--sandbox
  --local-infile=0` ile çalışır; böylece bir `LOAD DATA LOCAL INFILE` satırı hesabın okuyabildiği
  bir dosyayı okuyamaz.

## 3b. Bir sitenin klasörü alan adıyla adlandırılır (13 Aralık 2026)

*Kaynakta, bileşen testleriyle; Debian 13 ve Ubuntu 24.04 üzerindeki deneme açık
([DECISIONS.tr.md](DECISIONS.tr.md) D-053).* Bir sitenin ev dizini artık
`subscriptions/<abonelik numarası>/sites/<alan adı numarası>` değil,
`/var/www/celikpanel/sites/<alan adı>`'dır.

- **Ad nereden gelir.** Panel adı, isteğin sahiplik denetiminden geçen alan adı için kendi
  veritabanı satırından okur; bir isteğin metni hiçbir zaman bir klasörü adlandırmaz. Agent bir
  adı yalnız kendi kanonik biçimine zaten eşitse kabul eder, ötekini türlü bir cevapla reddeder;
  bir adı asla düzeltmez. Bir sitenin klasöründe iş yapan ve ad taşımayan istek reddedilir.
- **Ad neden klasör adı olarak güvenlidir.** Kanonik: küçük harf, sonda nokta yok, yalnız harf,
  rakam, tire ve nokta; bu yüzden içinde `/`, `..` ya da baştaki nokta olamaz ve WordPress hazırlık
  klasörleriyle (`.wordpress-stage-*`, root'un, `0700`) karşılaşamaz. Tekil: Panel'in
  veritabanında her ad için, büyük küçük harf ayrılmadan, tek satır vardır. Hiç yeniden
  adlandırılmaz: CelikPanel'de bir alan adını yeniden adlandıran hiçbir yol yoktur; başka bir
  hesaba geçen site klasörünü korur.
- **Duvarlar.** Bir yolu iki numarayla karşılaştıran her denetim artık onu addan türetilen ev
  dizinine karşılaştırır ve her birinin, denetim kaldırılınca ya da gevşetilince başarısız olan bir
  testi vardır: saklanan ya da gönderilen belge kökü `sites/<ad>/public_html`'e eşit olmalıdır; bir
  hesabın ev dizini tam olarak `sites/<ad>` olmalıdır (site hesap adları bire bir değildir:
  `my-shop.com` ile `my.shop.com` aynı hesap adını verir, kanıt ev dizinidir); "bu bir sitenin
  hesabı mı" sorusu tam olarak `sites/<geçerli kanonik ad>`'ı kabul eder, altını ya da yanını
  değil; korumalı alan yardımcısının yürüyüşü barındırma kökü (root'un) → `sites` (root'un) → ev
  dizini (sitenin hesabı) biçimindedir ve bağlantı izlemez; dosya erişimi, ek girişlerin
  klasörleri, Dosya yöneticisinin ve içe aktarmanın kökleri, WordPress klasörleri, sitenin
  kullanım sayımı ve oluşturmanın var olan ev dizinini reddetmesi aynı ev dizininden başlar.
- **Root'a ait bir kat eksik.** Eski yolda taban ile ev dizini arasında root'a ait iki klasör vardı
  (`subscriptions` ve `subscriptions/<n>/sites`); şimdi tek klasör `sites`'tır. `root:root
  0711`'dir, yürüyüş başka türlüsünü reddeder; hiçbir hesap orada klasör oluşturamaz, adını
  değiştiremez ya da yerine başkasını koyamaz. İkinci kat kendi başına hiçbir şeyi ayırmıyordu:
  yürüyüş her adımı kanıtlar ve bir aboneliğin siteleri onu zaten paylaşıyordu.
- **Numara kullanmaya devam edenler.** Sertifika denetim klasörü, yedek deposu ve kayıtları, birim
  adları, soketler, trafik günlüğü, veritabanı adları ve dosya erişimi kaydının `subscription=`
  anahtarı. Hiçbiri bir sitenin ev dizini değildir.
- **Önceki bir siteden kalan klasör.** Silinip yeniden eklenen bir alan adı aynı klasörle
  karşılaşır. O klasör ya da sitenin hesabı hâlâ dururken ad eklenemez: yönetici klasörü ve ne
  yapacağını okur; müşteri ya da bayi, yolu görmeden, bunu hizmet sağlayıcının düzelteceğini okur.
- **Disk sayımı.** Bir aboneliğin kullanımı, Panel'in adını verdiği sitelerin ev dizinlerinin
  toplamıdır. Eksik bir ev dizini bildirilir, ölçüm o zaman kısmidir ve sınırın altındaki kısmi bir
  ölçüm hiçbir şeyi kaldırmaz.
- **Eski düzendeki sunucular.** Hiçbiri dönüştürülmez: `/var/www/celikpanel/subscriptions` içinde
  herhangi bir girdi varken güncelleme hiçbir şeyi değiştirmeden durur.
- **Ev klasörünün işareti (14 Aralık 2026).** Adla anılan bir klasör, bir site için gönderilen
  isteğin aynı adlı sonraki bir siteye ulaşmasına yol açabilirdi. CreateSite ev klasörünü yaptıktan
  hemen sonra ona yalnız root'un okuyup yazabildiği `trusted.celikpanel.site` özniteliğini koyar
  (alan adının kimliği ve oluşturma isteğinin kimliği); ev klasörünün sahibi olan site hesabı
  işareti okuyamaz, koyamaz, değiştiremez, kaldıramaz (bir deneme, testin bir iş parçacığında hesabı
  oynar ve "böyle bir öznitelik yok" ile "işleme izin yok" yanıtlarını alır). Ev klasörünü kaldıran
  her adım işareti kanıtlar: oluşturmanın geri alınması yalnız kendi oluşturma kimliğini taşıyan evi
  kaldırır, ev yoksa adla bağlı hiçbir şeye dokunmaz; bir kişinin silmesi yalnız alan adının
  kimliğini taşıyan evi kaldırır. Başka bir site için işaretli ev bırakılır ve yönetici bunu okur.
  Klasörü işaretsiz olan ya da işareti okunamayan bir sitenin bir kişi tarafından silinmesi, sitenin
  hiçbir şeyi kapatılmadan ve kaldırılmadan reddedilir: Panel silme başlamadan önce Agent'a
  denetletir, site yanıt vermeyi sürdürür ve yönetici yeniden silmeden önce hangi klasörü siteler
  klasörünün dışına taşıyacağını okur (son düzeltme turu).
  Dosya erişimi ve sıraya alınmış veritabanı parolası değişikliği isteğin alan adı kimliğini
  işaretle karşılaştırır; Panel bir ad gönderen her sıradaki, yeniden denenen ya da sürdürülen
  adımdan önce alan adı satırını kimliğiyle yeniden okur. Her denetimin, kaldırıldığında başarısız
  olan bir testi vardır (D-053, 14 Aralık 2026 eki).
- **Bir sitenin her adımı işareti kanıtlar (14 Aralık 2026, son düzeltme turu).** Sitenin adıyla
  gelen ve sitenin ev klasöründe, günlüklerinde ya da hazırlık alanında okuyan veya yazan, ya da
  sitenin hesabını, hizmetlerini veya zamanlanmış görevlerini değiştiren her Agent adımı önce ev
  klasörünün isteğin alan adı kimliğinin işaretini taşıdığını kanıtlar; olmayan, işaretsiz,
  okunamayan ya da başka bir kimlikle işaretli ev, hiçbir şey okunmadan ve yazılmadan türlü bir
  cevapla reddedilir; kimliği 0 ya da daha küçük olan istek de reddedilir. Aynı sitenin bir adımı
  ile silinmesi birbirini dışlar (alan adı kimliği başına bir kilit). Silme, süren bir adımın
  arkasında hiç beklemez: önündeki denetim bir kez dener, silmenin kendisi birkaç saniye; sitenin
  bir adımı hâlâ sürüyorsa hiçbir şey değişmez ve kişi sitenin başka bir işinin sürdüğünü ve
  beklemesini okur; başlamış bir silmenin içinde bu, web sitesi aşamasının kendi duruşudur ve “Bu
  silme işlemini tekrar dene” sürdürür. Sitenin sonraki adımları bekleyen bir silmenin arkasında
  sıraya girmez. Kanıtlamayan az sayıdaki adım
  gerekçeleriyle `cmd/agent/site_step_proof_linux_test.go` dosyasında listelenir; bir sitenin yeni
  bir adımı iki listede de yoksa bir test başarısız olur. Panel böyle bir adımdan hemen önce alan
  adının satırını kimliğiyle okur; satır işlemin başladığı adı ve aboneliği artık taşımıyorsa
  hiçbir şey göndermez. Alan adı kimlikleri yeniden kullanılmaz (`domains.id` `AUTOINCREMENT`'tir);
  bir kimliğin geri gelebileceği tek durum Panel veritabanının daha eski bir kopyadan geri
  yüklenmesidir ve o zaman da Agent'ın işareti klasörü yapan sitenin kimliğini taşır.
- **Silme önce girişi kapatır (14 Aralık 2026, son düzeltme turu).** Hesabın hiçbir şeyi
  kaldırılmadan önce girişi kapatılır (hesap kilitlenir ve süresi dolar, dosya erişimi satırı ve ek
  girişlerinin parolaları kaldırılır), sonra hesabın her süreci bir tanımlayıcısı üzerinden
  sonlandırılır ve gittiği kanıtlanır; erişim klasörü, hesap ve ev ancak bundan sonra gider. Hesap
  kaldırılmadan hemen önce evin üst klasörü root'a verilir ve kapatılır; böylece kalan bir ev, aynı
  uid'yi alan sonraki bir hesabın erişemeyeceği bir yerdir. Ev yalnız hesap gittiğinde kaldırılır;
  kaldırılamayan ev root'un ve kapalı kalır. Sonlandırılamayan bir süreç
  silmeyi kendi nedeniyle durdurur; yönetici hesabı ve hâlâ çalışanı nasıl görüp sonlandıracağını
  okur. 15 Aralık 2026 laboratuvar düzeltme turundan beri (bir silme başladıktan 0,66 sn sonra yeni
  bir SFTP oturumu kabul edilmişti) girişin kapanması, site klasörünün kanıtından ve araç adımlarının
  kapanmasından sonraki ilk adımdır; web sunucusu dosyasından ve daha yavaş her adımdan önce gelir.
- **Kaldırma ya da sayma hiçbir derinlikte vazgeçmez; bitirilemeyen sayım kısıtlar.** Bir hesabın
  yazabildiği bir ağacın kaldırılması ya da disk sayımı, içinde bulunduğu klasörlerin doğrulanmış
  zinciriyle tanımlayıcı üzerinden yürür; bir geçişten büyük bir ağaç birkaç geçişte kaldırılır.
  Bir başlangıç klasörünün geçici klasörü sitenin disk kullanımıyla birlikte sayılır; sayılamayacak
  kadar çok girdi tutan geçici klasör, oradaki gereksizler silinene kadar aboneliğin yüklemelerini
  kısıtlı tutar. Hesap o klasörde dosyaları yer değiştirirken yapılan bir sayım onları kaçırabilir
  (inceleme SF1, 14 Aralık 2026).
- **İşareti tutamayan bir dosya sistemi** sitenin oluşturulmasını kendi yanıtıyla reddeder: yönetici
  siteler klasörünün genişletilmiş öznitelikleri saklayan bir dosya sisteminde (ext4, XFS ya da
  Btrfs) olması gerektiğini okur; müşteri ya da bayi sunucuyu sağlayıcının düzelteceğini okur.
  "Hiçbir şey oluşturulmadı" yalnız geri alma doğrulandıktan sonra söylenir.

## 4. Açık kalanlar (öneri, yapılmadı)

- Veritabanı aracının örneği kendi gizli yollar listesini korur: bağlama tablosunda sitelerin
  bağlamalarını ve girişlerin hapislerini, başladığı anda var olanları da sonrakileri de gösterir (R4c).
  alpha.170'in yazdığı ve site görünümü adımının henüz bu sürümün biçimine getirmediği bir site birimi
  ya da sahibin değiştirdiği bir birim, başladığı anda var olan bağlamaları ve sonrakileri alpha.170'teki
  gibi gösterir (SITE-SANDBOX.tr.md §2.3).
- Zamanlanmış bir görevin `/dev/shm` klasörü sunucunun paylaşılan klasörüdür (SITE-SANDBOX.tr.md
  §9.2).

- Her ev dizininde web sunucusunun grubu yerine site başına bir grup; böylece siteler arasında
  bağlantı kuralından başka engel de olur.
- `/proc`'un `hidepid` ile, izleme için bir grupla bağlanması.
- Var olan her sitenin PHP'sinin programların aldığı systemd korumasında çalışması. Yeni PHP
  siteleri bunu 2 Aralık 2026'dan beri alır (bölüm 3a); var olan siteler ortak PHP-FPM
  havuzunda kalır. Zamanlanmış görevler bunu S4 R2b'den beri alır.
- Site hesaplarının alan adıyla değil numarayla adlandırılması.
- Postfix tabloları `vmailbox`, `virtual` ve `vmailbox_domains` ve dizinleri R4b'den (16 Aralık
  2026) beri `root:postfix 0640`: ajan onları böyle yazar ve var olanları başlarken düzeltir;
  Postfix'in süreçleri onları başlarken (root yetkisini bırakmadan önce) açar ve değişmiş birini açmak
  için yeniden başlar; `postfix` grubu onları her iki durumda da okur. Hâlâ açık:
  otomatik yanıtlayıcının iletim tablosu (`/etc/postfix/celikpanel_transport`) `0644` kalır ve
  otomatik yanıtlayıcısı olan posta kutularını adlandırır; yeni kiplerle teslim, yönlendirme ve oturum
  açma SITE-SANDBOX.tr.md §2.3'teki gerçek sistem denetimini bekler.

R4c3 ile kapandı (17 Aralık 2026): CelikPanel'in kendisinin bir sitenin hesabıyla bir birimin dışında
çalıştırdıkları (bir veritabanı yüklemesi, bir uygulamanın kurulum adımları, bir uygulama klasörünün
mkdir, rm ve mv işlemleri, bir hizmet uygulamasının kabuk adımları, önceki PHP biçimindeki bir sitenin
WordPress aracı), `/run/celikpanel-sandbox`, `/run/celikpanel-ftp` ve `/var/www/celikpanel/access`
klasörlerinin altında hiçbir şeyin bağlı olmadığı kendine ait bir bağlama ad alanında çalışır; bu
klasörlerden var olan her biri başlangıçtan önce kendine ait bir eş grubunda paylaşımlı olan kendi bağlama
noktası yapılır (görünümlerin klasörü yalnız dosya erişimi olan sunucuda); böylece böyle bir sürecin
bağlama tablosunu okuyan bir sitenin PHP'si ya da görevi orada başka bir site bulmaz, ne komut
başlamadan önce yapılmış bir bağlamayı ne de komut çalışırken yapılanı; çekirdeğin bu ad alanına izin
vermediği ya da bir klasörün kendi bağlama noktası yapılamadığı yerde hiçbir şey çalıştırılmaz
(SITE-SANDBOX.tr.md §2.3).

R4c6 ile kapandı (17 Aralık 2026): böyle bir adımın dosyalara bakışı, aynı sitenin zamanlanmış bir
görevininkinden asla geniş değildir (sınırları, ağı ve portları R4c8'e dek genişti: aşağıda). Bir sitenin PHP'si ya da görevi aynı hesapla çalışır ve adımın
komutunun `/proc/<pid>/root` yolunu izleyerek kendi korumalı alanının dışına çıkabiliyordu (sunucunun
`/proc/1/mountinfo` dosyası, bütün `/etc/passwd`, biriminin gizledikleri, sunucunun `/var/tmp`
klasörüne bir yazma; R4c5 yeniden okumasının N1 ve N2 bulguları, N2 alpha.170'te de vardı). Artık adım,
hesaba geçmeden önce kendi ad alanında görevin görünümünü tek kaynaktan (`sitesandbox.TaskDirectives`)
kurar: tek gizli yollar listesi kapalı, hesabın kendi `/etc/passwd` ve `/etc/group` kopyası, kendine ait
`/tmp` ve `/var/tmp`, yalnız hesabın süreçlerini gösteren kendine ait bir `/proc`; bunu yeniden okur ve
bir parçası eksikse hiçbir şey çalıştırmaz; komut başlamadan önce hesaba hiç görünmez
(SITE-SANDBOX.tr.md §2.3, ölçüldü). Sunucunun adımı reddettiği yerde o sunucuda şunlar, sunucunun satırı
bütünüyle yöneticinin önkoşulu olarak İngilizce ve Türkçe söylenerek durur: veritabanı içe aktarma, geri
yükleme ve taşıma; uygulama kurma ve kaldırma; PHP'si kendine ait bir hizmette çalışan yeni siteler; bir
sitenin PHP ayarları ve PHP sürümü değişimi; önceki PHP biçimindeki bir sitenin WordPress aracı. Çalışan
siteler çalışmayı sürdürür ve hiçbir şey değişmez.

R4c8 ile kapandı (17 Aralık 2026): bir veritabanına yüklenen dosya hiçbir program başlatmaz ve bir adım
sınırda ve ağda da bir görevden fazlası değildir. R4c7 yeniden okuması, MariaDB'nin `--sandbox` kipinin
`edit` (`\e`) komutuna hâlâ izin verdiğini buldu; bu komut, müşterinin dosyasının geri kalanını tuş
vuruşu olarak okuyan bir düzenleyici başlatıyordu (`:!<komut>` sitenin hesabıyla çalışıyordu).
İstemcinin ortamı artık her zaman `TMPDIR=/nonexistent`, `EDITOR=/bin/false` ve `VISUAL=/bin/false`
taşır, bu yüzden `\e` bir hatayla biter (her istemci komutu Debian 13 istemcisiyle ölçüldü: başka hiçbiri
program başlatmaz ya da dosya yazmaz; `connect <db> <host>` bir makinenin 3306 portuna bağlanır). Bir
sitenin sınırlarını tutabilen sunucuda her adım, kendisinin katılıp kanıtladığı kendine ait geçici bir
kapsamda çalışır: sitenin diliminde (bellek, işlemci ve süreç sınırları) ya da dilimi olmayan bir hesap
için kendi sınırları olan sabit bir kapsamda; IP ağı yok, systemd'nin uyguladığı yerde port yok,
NoNewPrivileges ayarlı, adımdan sonra geride hiçbir şey yok (SITE-SANDBOX.tr.md §2.3). R4c10'dan
(17 Aralık 2026) beri adımın komutu her sunucuda bir zamanlanmış görevin adres ailesi kuralını da taşır
(`AF_UNIX`, `AF_INET`, `AF_INET6` ve `AF_NETLINK` dışındaki bir aile için bir `socket()` çağrısı bir
görevde olduğu gibi başarısız olur; R4c9 yeniden okumasının N1 bulgusu), bu yüzden adım açabildiği soket
türlerinde de artık bir görevden geniş değildir. R4c12'den (17 Aralık 2026) beri bir görevin birimi
`SystemCallArchitectures=native` taşır ve adımın süzgeci bir çağrıyı aynı biçimde (SIGSYS) sonlandırır:
64 bitlik bir sürecin bu aileleri bir görevde de adımda da açabildiği 32 bitlik x86 çağrısı artık kuralı
aşamaz ve bir görev 32 bitlik bir program çalıştıramaz. Bir io_uring soket isteği (`IORING_OP_SOCKET`)
`socket()` çağrısı değildir ve kural onu görmez; R5a'dan (17 Aralık 2026) beri io_uring, bir sitenin kodunu
çalıştıran her birimde ve adımda kapalıdır: böyle her birim (programları, kendi PHP hizmeti, araç adımları, derleme ve
kurulumları, görevleri) ve adımın süzgeci `io_uring_setup`, `io_uring_enter` ve `io_uring_register`
çağrılarını "Operation not permitted" ile yanıtlar; böylece bu dolambaçlı yol da kapanır (ölçüldü,
0'dan 46'ya aileler). Bir sitenin
sınırlarını tutamayan sunucuda adım önceki gibi kapsamsız çalışır. Açık kalanlar: böyle bir sunucu;
R4c7 yeniden okumasının adlandırdığı öteki kapılar (F4, F5, F8) ve sitenin küçük bellek sınırının artık
durdurduğu bir yükleme; bunlar gerçek sistem denemesini bekler.

## 5. Laboratuvar adımları (Debian 13 ve Ubuntu 24.04, iki müşteri A ve B)

1. Güncellemeden önce: A bir zamanlanmış görev ekler:
   `ln -s <B'nin ev dizini>/public_html/<bir dosya> <A'nın belge kökü>/x.txt`;
   `curl https://a.test/x.txt` B'nin dosyasını sunar. `/etc/nginx/sites-available/*.conf`,
   `/etc/php/*/fpm/pool.d/*.conf`, `/var/www/celikpanel` ve `/var/www/celikpanel/sites`
   için `stat -c '%a %n'` çıktısını not edin.
2. Sahip paneli kendi güncelleme ekranından günceller.
3. `curl https://a.test/x.txt` reddedilir (404); A'nın hata günlüğünde satır, Günlükler ekranında
   cümle görünür. A'nın kendi dosyasına giden bağlantı sunulur.
4. A, `public_html`'ini B'nin `public_html`'ine giden bir bağlantıyla değiştirir: reddedilir.
5. Siteler, PHP, web postası, phpMyAdmin/phpPgAdmin, parolalı bir klasör, özel bir hata sayfası ve
   `certbot renew --dry-run` çalışmaya devam eder.
6. 1. adımdaki kipler artık `640`/`711`; sahibin güncellemeden önce değiştirdiği kip aynı kalır;
   Agent'ın günlüğü ikisini de listeler.
7. Yönerge hakkı olan A: `location /x/ { disable_symlinks off; }`, `autoindex on;`,
   `fastcgi_param PHP_ADMIN_VALUE "memory_limit=-1";` ve bağlantı olan bir
   `auth_basic_user_file` her biri düz bir nedenle reddedilir.
8. A, B'ninkiyle aynı adlı bir ek giriş ekler: cevap bu adın kimde olduğunu söylemez.

## 6. Posta yalnız göndericinin kendi alan adıyla imzalanır

*20 Kasım 2026, sürüm adayının bağımsız incelemesinden sonra 21 Kasım 2026'da düzeltildi ·
Kaynakta var, bileşen testlerinden geçti; dağıtım yapılandırma matrisi CelikPanel'in
`opendkim.conf` dosyasını her sürümün kendi OpenDKIM'iyle denetler, `miltertest` ile (Debian ve
Ubuntu) her deneme iletisini hangi alan adıyla imzaladığını sorar ve CelikPanel'in kendi
kararlarını her sürümün gerçek `postconf` ve `opendkim -n` komutlarıyla çalıştırır. Laboratuvar
turu açık (adımlar aşağıda).*

**Sorun.** OpenDKIM, istemci kimliğini doğrulamışsa ya da sunucunun kendisinden bağlanmışsa,
`From:` satırında barındırılan bir alan adı geçen her iletiyi imzalıyordu ve 25. kapı dahil her
smtpd üzerindeydi. Bir posta kutusu `From:` satırına başka bir müşterinin adresini yazarak posta
gönderebiliyor, bir web sitesinin kodu da iletiyi geri döngü üzerinden 25. kapıya verebiliyordu;
ikisi de bu sunucudan o müşterinin DKIM imzasıyla çıkıyor, alıcılar onu gerçek sanıyordu.

**CelikPanel'in artık koyduğu.**

- `opendkim.conf` içinde `SenderMacro {auth_authen}`: OpenDKIM imza anahtarını `From:` satırına
  göre değil, SASL girişine göre seçer. Kaynaklar: opendkim.conf(5) "SenderMacro"; `opendkim.c`
  (2.11.0, `mlfi_eoh`): boş olmayan makro değeri imzalama tablosunda aranan adrestir, boş değer
  `From:` satırına döner; Postfix `{auth_authen}`'i MAIL FROM ile gönderir (`postconf -d
  milter_mail_macros`). Submission (587/465) giriş ister ve bu sunucuda giriş posta kutusunun tam
  adresidir; gönderilen posta girişin kendi alan adıyla imzalanır ya da hiç imzalanmaz. Zarf
  göndericisi (`{mail_addr}`) kullanılmadı: Postfix boş gönderici için
  `reject_sender_login_mismatch` denetimini atlar (`smtpd_check.c`) ve boş değer `From:`'a döner.
- 25. kapıdan posta alan smtpd (`smtp/inet`, ya da postscreen arkasında `smtpd/pass`) kendi
  `-o smtpd_milters=` ayarını alır: panelin her açılışında `main.cf`'teki liste, sunucu sahibinin
  kendi süzgeçleri dahil, yalnız OpenDKIM çıkarılarak (virgülle, boşluksuz: `master.cf` orada
  boşluk kabul etmez). 25. kapıya gelen hiçbir şey, dışarıdan ya da bir siteden geri döngüyle, bu
  sunucuca imzalanmaz. OpenDKIM artık kurulu değilken (birimi ya da `opendkim.conf` dosyası
  gitmişse) ya da `main.cf` listesinde OpenDKIM kalmadığında ayar, sonraki panel açılışında ya da
  sonraki posta süzgeci adımında (bir bileşenin kurulması ya da kaldırılması) yeniden silinir;
  OpenDKIM'i kendi başına kaldıran bir bileşen ya da düğme yoktur. CelikPanel kendi değerini
  yazdıklarının kaydından tanır (`/var/lib/celikpanel-agent-private/mail-port25-milters.json`);
  kayıt yoksa (22 Kasım 2026) içeriğinden: `main.cf` listesinin OpenDKIM'siz hâline eşit olan ya da
  yalnız bir CelikPanel sürümünün yazdığı girdilerden oluşan değer. Daha önceki bir liste için
  yazılmış değer o zaman sahibinki sayılıp korunur (OpenDKIM'i dışarıda bırakır; sahip onu
  `postconf -PX smtp/inet/smtpd_milters` ile silip paneli yeniden başlatana dek sonradan eklenen
  süzgeç 25. kapıya ulaşmaz). `main.cf` OpenDKIM'i tutar; submission, smtps ve sahibin eklediği
  smtpd'ler onu korur.
- OpenDKIM'in adresi `main.cf` listesinde, Postfix'in aynı uç nokta için kabul ettiği her yazılışla
  tanınır (22 Kasım 2026). Postfix `inet` taşıma adını birebir karşılaştırır (`src/milter/milter8.c`,
  `milter8_connect`) ve gerisini `host_port(buf, &host, "localhost", &port, NULL)` ile ayrıştırır
  (`src/util/inet_connect.c`, `src/util/host_port.c`): `[host]:port` (host `IPv6:adres` olabilir),
  son iki noktadan bölünen `host:port`, boş host `localhost` demektir, ya da yalnız port; adlar ve
  adresler çözülür. Kabul edilenler: `inet:127.0.0.1:8891`, `inet:[127.0.0.1]:8891`,
  `inet:localhost:8891`, `inet:[localhost]:8891`, `inet::8891`, `inet:8891`,
  `inet:[IPv6:::ffff:127.0.0.1]:8891`, `inet:::ffff:127.0.0.1:8891`, host adının her harf biçimi,
  portun baştaki sıfırları. OpenDKIM sayılmayanlar: başka bir adres (`::1` başka bir uç noktadır),
  numara yerine hizmet adı, bir `unix:` soketi.
- `main.cf` listesi süzgeçlerini bir `$değişken` ya da `{ }` grubuyla adlandırıyorsa CelikPanel onu
  tek tek okuyamaz; bu yüzden 25. kapıda hiçbir şeyi değiştirmez (22 Kasım 2026). Bir 25. kapı
  girdisinde kendi önceki değeri varsa o değer geçerli kalır: OpenDKIM'i dışarıda bırakır, ama
  listeye sonradan eklenen her süzgeci de; silinmez, çünkü o zaman 25. kapı OpenDKIM'i
  adlandırıyor olabilecek listeye uyardı. Durum `port25_variable_own`'dur. Böyle bir değer yoksa
  25. kapı listeye uyar ve hâlâ imzalanabilir: `port25_variable`. Şu anki sorunlar her birini
  adımıyla söyler (süzgeçleri `smtpd_milters`'a adlarıyla yazın ve paneli yeniden başlatın), elle
  değiştirilmiş bir girdinin sözleriyle asla söylemez.

**İmzalanmaya devam edenler ve hangi kimlikle.**

| Posta | Kim teslim eder | Hangi alan adıyla imzalanır |
|---|---|---|
| 587/465 üzerinden posta programı ya da web postası; posta kutusu girişiyle gönderen site kodu ya da eklentisi | SASL girişi | girişin kendi alan adı |
| Ofis dışında yanıtları | Dovecot'un Sieve'i, `vmail` olarak, `sendmail` ile | `From:` satırı: kutunun kendi adresi ya da aynı hesabın bir alan adından kutuya yönlendirilmiş ek adres; yanıt kaydedilirken, her açılışta, her saat ve bir adın kimde olduğunu ya da bir adresin nereye gittiğini değiştiren her işlemden hemen sonra denetlenir (aşağıda); böyle bir değişiklikle yeniden yazma arasındaki saniyelerde ya da yeniden yazma yapılamadıkça (Şu anki sorunlar) önceki yanıt hâlâ verilebilir |
| Panelin bildirimleri (davet, parola postası) | Agent, `root` olarak, `sendmail` ile | sahibin ana alan adındaki `no-reply@` |
| Sunucunun cron ve sistem postası | `root`, `sendmail` ile | `From:` alan adı (sunucunun kendi adı) |
| Yönlendirmeler, tümünü yakalama, "kopya tut ve yönlendir" | Postfix'in sanal takma adları, 25. kapıdan gelen iletinin kuyruğu içinde | imzalanmaz; özgün imza dokunulmadan geçer |
| Bir sitenin `mail()` ya da `sendmail` çağrısı | reddedilir (`authorized_submit_users = root, vmail`, alpha.125) | — |
| Bir sitenin girişsiz 25. kapıya verdiği posta | — | imzalanmaz |

Sunucuda girişsiz teslim edilen postanın girişi yoktur; OpenDKIM onu `From:` satırına göre
imzalar. Sunucuya bunu kim yaptırabilir (21 Kasım 2026):

- Müşteriler kendi Sieve betiğini veremez: ManageSieve dinleyicisi kurulmaz (Debian ve Ubuntu'nun
  `dovecot-managesieved` paketi CelikPanel'in kurduklarından değildir), web postasının süzgeç eki
  yoktur, posta klasörleri `vmail`'indir ve yanıt ayarları Agent'ın betiğe çevirdiği alanlardır,
  hiçbir zaman betik metni değil. CelikPanel'in yazdığı tek betik ofis dışında yanıtıdır (Sieve
  `vacation`, `date`, `relational`).
- Yanıtın `From:` satırı kutunun adresi ya da gelen iletinin adlandırdığı ek adrestir
  (Pigeonhole'un `vacation :addresses`'i). Bu düzeltmeden beri ek adres, aynı hesabın bir alan
  adından kutuya yönlendirilmiş olmalıdır; Panel bunu kendi kayıtlarından, Agent da sunucunun kendi
  yönlendirme tablosundan yeniden denetler; ret yalnız adresin kutunun kendi adresi olmadığını
  söyler. Pigeonhole'un `sieve_vacation_use_original_recipient` ayarı kapalı kalır; yönlendirilmiş
  bir kopyanın özgün alıcısı asla `From:` olmaz. Önceden kaydedilmiş yanıtlar güncellemeden sonraki
  ilk açılışta başka adresler olmadan yeniden yazılır; yanıt penceresi hangi adreslerin
  çıkarıldığını bir kez söyler ve denetim kaydına yazılır.
- 22 Kasım 2026 (ikinci inceleme): aynı denetim ve yeniden yazma, bir adın kimde olduğunu ya da bir
  adresin nereye teslim edildiğini değiştiren her işlemin hemen ardından ve içinde çalışır: abonelik
  devri, alan adı silme (posta adımından sonra), alan adı ekleme (içe aktarmayla da), yönlendirme ya
  da catch-all ekleme, değiştirme ya da kaldırma (içe aktarmayla da), posta kutusu ekleme (içe
  aktarmayla da); ayrıca başka her şeye karşı ağ olarak her saat. Her kutu, satırı yeniden okunarak
  Panel'in posta kilidi altında denetlenir; böylece müşterinin aynı yanıtı kaydetmesiyle yeniden
  yazma birbirinin üzerine yazmaz. Agent'ın yapamadığı bir yeniden yazma (yanıt yok, başka sürüm,
  Dovecot durmuş, bir ret), uygulanabildiği yerde yanıtı kapatır (yanıtı kapatmak ne Dovecot'un
  çalışmasını ne adreslerin denetlenmesini ister); pencere o zaman yanıtın kapatıldığını ve
  kaydetmenin onu yeniden açacağını söyler. Bu da uygulanamazsa yabancı adres etkin kalır: Şu anki
  sorunlar kutu başına bir satır gösterir (`mail_autoresponder_foreign`, yönetici, adımıyla: Agent
  yanıt vermiyor, başka sürümde ya da reddetti), pencere bunu söyler ve iş bitene dek her açılışta
  ve her saat yeniden denenir. Olağan bir güncellemeden sonra Agent, Panel'in ilk açılışında asla
  önceki sürüm değildir: `update.sh` iki ikiliyi de kurup doğrular, Agent'ı başlatır ve Panel'i
  başlatmadan önce onu bekler.
- Yönlendirmeler `sendmail`'den ya da OpenDKIM'den yeniden geçmez: `From:` satırı sahte olan ve
  yönlendirme adresine gönderilen dış ileti burada imzalanmaz.
- `authorized_submit_users` yalnız `root` ve `vmail` ile sınırlı değilse (sahibin kendi değeri ya
  da geri alınmış değişiklik), sitelerin programları barındırılan her alan adı adına imzalı posta
  gönderebilir. İmza o zaman yerinde gösterilmez: Şu anki sorunlar bunu yazılacak satırla söyler;
  sahibin dosyasında hiçbir şey değiştirilmez.

Bir posta kutusu bugün takma alan adı adına gönderemez (zarf göndericisi kendi adresi olmalıdır);
bu yüzden orada bir şey değişmez.

**Gelen posta.** OpenDKIM hâlâ imzala ve doğrula kipinde çalışır ama artık 25. kapıda değildir;
gelen postanın imzalarını denetlemez ve ona kendi `Authentication-Results` satırını eklemez.
Rspamd kuruluysa gelen postanın DKIM (ve DMARC) denetimini spam puanı için sürdürür;
spamass-milter imzaları yalnız SpamAssassin'in DKIM eki çalışıyorsa puanlar; spam süzgeci yoksa bu
sunucuda onları hiçbir şey denetlemez. CelikPanel'in hiçbir parçası `Authentication-Results`
satırını okumaz.

**Seçeneği olmayan OpenDKIM.** `SenderMacro` yalnız dağıtım açtığında derlenir. 20 Kasım 2026'da
paketlerde ölçüldü: Debian 11, 12, 13 ve Ubuntu'nun 2.11.0 paketlerinde (24.04:
`2.11.0~beta2-9build4`) var; Arch Linux'un `opendkim 2.11.0beta2-2` paketinde ne bu seçenek ne Lua
var. Agent önce kurulu OpenDKIM'e sorar (yalnız o satırı içeren bir dosyayla `opendkim -n`);
bilmiyorsa CelikPanel önceki yapılandırmayı korur, 25. kapı yine imzaya kapalıdır ve Şu anki
sorunlar orada posta kutusu parolasıyla gönderilen postanın hâlâ `From:` satırına göre
imzalandığını söyler (bilinen sınır). Böyle bir sistemde sahibin `opendkim.conf` dosyası korunur ve
yanına hiçbir şey konmaz: sunucu sahibine OpenDKIM'inin reddettiği bir satırı eklemesi asla
söylenmez.

**Var olan sunucular.** Panelin her açılışında (Dovecot eki ve submission chroot'u ile aynı posta
onarımı adımında), şu sırayla:

1. Süzgeç listeleri: önce `main.cf` (listeler CelikPanel'inse onlarla birlikte
   `milter_default_action = accept`), sonra 25. kapı girdileri (`postconf -P`, ya da silmek için
   `-PX`), ardından `postfix check` ve Postfix'in doğrulanmış biçimde alması gereken bir yeniden
   yükleme. Almazsa yazılan her ayar birebir geri konur (Postfix'in varsayılanında olan ayar
   yazılmaz, yeniden silinir) ve Postfix öncekilerle yeniden yüklenir.
2. `opendkim.conf`: dosya önceki bir sürümün yazdığıyla birebir aynıysa CelikPanel'in yeni metni
   yanına yazılır ve `opendkim -n` ile denetlenir; yeniden başlatma borç olarak kaydedilir; ancak
   sonra metin dosyanın yerine konur, OpenDKIM yeniden başlatılır ve doğrulanır. OpenDKIM onunla
   çalışmazsa önceki dosya geri konur ve OpenDKIM onunla başlatılır. Yarıda kesilen bir açılışın
   borç bıraktığı yeniden başlatma, dosya zaten CelikPanel'inki olsa da sonraki açılışta yapılır;
   OpenDKIM'in çalıştığı doğrulanana dek imza yerinde gösterilmez. Bir alan adının imzasını kurmak
   (`ConfigureDKIMSigning`) 22 Kasım 2026'dan beri aynı sırayı izler: önce tablolar, sonra yeni
   metin dosyanın yanına ve `opendkim -n`, borçlu yeniden başlatma, yer değiştirme ve OpenDKIM onunla
   çalışmazsa önceki metni geri koyan bir yeniden başlatma. OpenDKIM yeniden başlarken iki liste de
   CelikPanel'inse Postfix postayı imzasız geçirir (`milter_default_action = accept`, 1. adım).
   Listelerden biri sahibinkiyse `accept` yazılmaz; onun `milter_default_action` değeri, o da yoksa
   Postfix'in varsayılanı `tempfail` geçerlidir ve panelin notu bunun ne yaptığını söyler: gönderen
   bir posta sunucusu geçici hata alır ve kendiliğinden yeniden dener; 587'deki bir posta programı
   kullanıcısına hata gösterir ve kişi yeniden gönderir.

**Sahibin kendi ayarları (D-022).** Sahibin değiştirdiği `opendkim.conf` yazdığı gibi korunur;
CelikPanel'in metni yanına `opendkim.conf.celikpanel-pending` olarak konur. OpenDKIM'in okuduğu gibi
okunduğunda (satır başına bir `Ad değer`, adlarda büyük/küçük harf fark etmez, `#` açıklamadır)
`SenderMacro {auth_authen}` içeren, başka bir `SenderMacro` değeri ve `Include` içermeyen bir sahip
dosyası yerindedir: imza bağlı sayılır, diğer durumlar olağan biçimde değerlendirilir ve bekleyen metin
silinir (alpha.143 laboratuvarı, 22 Kasım 2026). Sahibin `main.cf`'te
yazdığı süzgeç listesi korunur ve 25. kapı onu OpenDKIM'siz izler. Bir 25. kapı girdisindeki kendi
`-o smtpd_milters` ayarı korunur; OpenDKIM'i adlandırıyorsa bildirilir. OpenDKIM'i ya da süzgeçleri
değiştirebilen her adım (açılış, bir bileşenin kurulması ya da kaldırılması, posta kurulumu, DKIM
imzalama) imza durumunu kaydeder; gelmeyen bir yanıt "bilinmiyor" olarak kaydedilir. Şu anki
sorunlar dosyayı ya da ayarı ve sunucu sahibinin somut adımını söyler; sonraki bir adım her şeyi
yerinde bulunca satır kalkar.

**Paketin kendi dosyası sahibin değişikliği değildir (torba 1, 16 Aralık 2026).** Yeni kurulan bir
sunucu OpenDKIM'i dağıtımdan alır ve paket kendi `/etc/opendkim.conf` dosyasını getirir.
alpha.143'ten beri bu dosya sahibin değişikliği sayılıp korunuyordu; bu yüzden yeni bir sunucunun
postası imzasız çıkıyordu: Debian 13'te paketin dosyası OpenDKIM'i Postfix'in postayı verdiği yerde
değil yerel bir sokette dinletir ve hiçbir anahtar adlandırmaz. CelikPanel artık paket yöneticisine
sorar. Baytları, paket yöneticisinin dosyanın sahibi olan paket için kaydettiği sağlama toplamını
taşıyan dosya paketin özgün dosyasıdır: Debian ve Ubuntu'da `dpkg-query -S` ve o paketin
`Conffiles` kaydı, Arch'ta pacman'ın yerel veritabanındaki paketin `%BACKUP%` kaydı. Bu dosya
CelikPanel'in önceki metniyle aynı yoldan değiştirilir: `opendkim -n`, borçlu yeniden başlatma, yer
değiştirme ve OpenDKIM CelikPanel'in metniyle çalışmazsa paketin dosyasını geri koyan bir yeniden
başlatma. Yer değiştirmeden önce paketin baytları bir kez `/etc/opendkim.conf.package-original`
dosyasına kopyalanır ve bu kopyanın üzerine asla yazılmaz. Paketin dosyasını kullanmak isteyen sahip
onu `/etc/opendkim.conf` üzerine kopyalar, en az bir yerinde değiştirir (değişmemiş kopya yeniden paketin
dosyasıdır ve sonraki panel açılışı onu değiştirir) ve OpenDKIM'i yeniden başlatır. Paket yöneticisi
bir şey söyleyemediğinde (sorgu başarısız olur, kayıt yoktur, dosya başka yere yönlendirilmiştir,
kayıt eskimiştir, başka bir paket yöneticisi vardır) dosya korunur ve eskisi gibi bildirilir.
Bekleyen metin, dosya değiştirildiğinde ya da zaten CelikPanel'in metni olduğunda silinir.
OpenDKIM'i `inet:8891@127.0.0.1` adresinde bir `KeyTable` ve bir `SigningTable` ile dinletmeyen bir
sahip dosyası, posta başka bir müşterinin alan adıyla hâlâ imzalanabilir diye değil, posta imzasız
çıkıyor diye ve sunucu sahibinin adımıyla bildirilir.

Bağımsız incelemeden sonraki düzeltme turu (16 Aralık 2026): "posta imzasız çıkıyor" yalnız
Postfix'in gönderimin kullandığı `smtpd_milters` listesi CelikPanel'in `127.0.0.1:8891`
adresindeki OpenDKIM'ini adlandırdığında söylenir. OpenDKIM'i kendi soketinde ve onu adlandıran
kendi milter listesiyle çalıştıran ya da listeleri okunamayan sahip için önceki sözler kalır;
`s` içermeyen bir `Mode` taşıyan dosya yargılanmaz. Paketin dosyası yalnız iki milter listesi de
CelikPanel'in kendi listesiyken (boş liste de sayılır) ya da `127.0.0.1:8891` adresini
adlandırırken değiştirilir; biri sahibin kendi listesiyse ve başka yeri gösteriyorsa dosya korunur
ve not onun paketin dosyası olduğunu söyler. Başka içerikli bir
`/etc/opendkim.conf.package-original` dosyası zaten varsa olduğu gibi bırakılır ve günlük satırı
bunu söyler.

**Laboratuvar adımları** (ikilinin ana sunucusu postayı barındırır, Debian 13'te ve Ubuntu
24.04'te; laboratuvardaki bir alıcı her iletinin `From:` ve `DKIM-Signature: d=` değerini
gösterir):

1. Güncellemeden önce, a yolu: `anna@a.test` posta kutusuyla
   `swaks --server <ana>:587 --tls --auth-user anna@a.test --from anna@a.test --header 'From: ceo@b.test' --to <alıcı>`:
   alıcı `d=b.test` gösterir. b yolu: `a.test`'in bir sitesinden 127.0.0.1:25'e bağlanıp
   `MAIL FROM:<x@b.test>`, `From: x@b.test` ile `a.test`'in alıcıya yönlendiren bir adresine
   gönderin: `d=b.test`. `anna@a.test` üzerinde ek adresi `ceo@b.test` (B müşterisinin alan adı)
   olan ofis dışında yanıtı: dışarıdan `To: ceo@b.test` ile ileti gönderin: yanıt
   `From: ceo@b.test`, `d=b.test` gösterir.
2. Sahip paneli kendi güncelleme ekranından günceller.
3. `/etc/opendkim.conf` SenderMacro satırını içerir; `postconf -P smtp/inet/smtpd_milters` yalnız
   spam süzgecini gösterir (ya da hiçbir şeyi); `ls /var/lib/celikpanel-agent-private/opendkim-restart-owed`
   hiçbir şey bulmaz.
4. a yolu yeniden: `d=a.test`. DKIM anahtarı olmayan bir alan adının girişi: imza yok (`From:`
   alan adı değil). Girişli boş gönderici: `d=a.test`. b yolu yeniden, 127.0.0.1:25'e ve genel
   adrese: imza yok.
5. Başka bir alan adının kimliğiyle web postası: girişin alan adının `d=` değeri. Panel bildirimi:
   sahibin ana alan adının `d=` değeri. Dışarıdan, barındırılan bir alan adının sahte `From:`
   satırıyla yönlendirilen ileti: teslim edilir, imza eklenmez.
6. 1. adımdaki yanıt: yanıt penceresi `ceo@b.test`'in çıkarıldığını bir kez söyler; denetim
   kaydında satırı vardır; aynı ileti yeniden `anna@a.test`'ten yanıt alır (kutuyu adlandırmıyorsa
   hiç almaz). `ceo@b.test`'i yeniden kaydetmek tarafsız cümleyle reddedilir.
7. `postconf -e 'authorized_submit_users = static:anyone'`, panel yeniden başlatılır: Şu anki
   sorunlar yazılacak satırı gösterir; bir siteden `From: ceo@b.test` ile `mail()` `d=b.test` ile
   çıkar (satırın söylediği). `root, vmail`'e geri alınır, panel yeniden başlatılır: satır kalkar.
8. Sahip `main.cf` `smtpd_milters`'a bir süzgeç ekler (örneğin `inet:127.0.0.1:7777`), panel
   yeniden başlatılır: `postconf -P smtp/inet/smtpd_milters` spam süzgecini ve o süzgeci gösterir,
   OpenDKIM'i değil; Şu anki sorunlar 25. kapı satırı göstermez. OpenDKIM'i kaldıran bir bileşen
   yoktur: root olarak `systemctl disable --now opendkim` çalıştırılır ve `/etc/opendkim.conf`
   kenara alınır (`mv /etc/opendkim.conf /root/`), sonra panel yeniden başlatılır: CelikPanel'in
   hiçbir `-o smtpd_milters` ayarı kalmaz. Sonraki adımlardan önce dosya geri konur ve panel
   yeniden başlatılır.
9. Öldürme denemesi: açılış sürerken `opendkim.conf` yer değiştirmesiyle yeniden başlatma arasında
   Agent durdurulur (örneğin `strace` ya da bir kesme noktasıyla, `systemctl kill -s KILL
   celikpanel-agent`), panel yeniden başlatılır: OpenDKIM yeniden başlatılır, SenderMacro ile çalışır
   (`/proc/<pid>` başlangıç zamanı dosyanın değişme zamanından sonra), kayıt silinmiştir.
10. Sahibin tuttuğu bir süzgeç listesi ve `milter_default_action` olmadan, uzlaştırma yeniden
    başlatması sırasında 587 üzerinden posta gönderilir: posta programı geçici hata alır ve kişi
    yeniden gönderir; panelin o açılıştaki günlüğü bunu söyler.
11. Ana sunucunun bir kopyasında: `/etc/opendkim.conf` elle değiştirilir, panel yeniden
    başlatılır: dosya değişmez, yanında `opendkim -n -x` ile başlayan
    `opendkim.conf.celikpanel-pending` vardır, Şu anki sorunlar dosyayı ve satırı söyler, posta
    akar. Sahibin dosyasına `SenderMacro {auth_authen}` eklenir, `systemctl restart opendkim`, panel
    yeniden başlatılır: satır kalkar, `opendkim.conf.celikpanel-pending` silinmiştir, sahibin dosyası
    değişmemiştir (`sha256sum`) ve `authorized_submit_users = static:anyone` ayarlıyken Şu anki
    sorunlar bunun yerine o durumu gösterir.

22 Kasım 2026'da eklendi (alpha.143'ün ikinci incelemesi):

12. A müşterisi `a.test` ve `a2.test` alan adlarını iki abonelikte tutar; `x@a2.test` →
    `anna@a.test` yönlendirmesi; `anna@a.test` üzerinde ek adresi `x@a2.test` olan yanıt.
    `a2.test`'in aboneliği B müşterisine devredilir: devir yanıt vermeden önce yanıt penceresi
    `x@a2.test`'in çıkarıldığını söyler ve denetim kaydında `subscription_transfer` ile satır
    vardır; dışarıdan `anna@a.test`'e `To: x@a2.test` ile gelen ileti `anna@a.test`'ten yanıt alır,
    asla `From: x@a2.test` değil.
13. Aynısı, bunun yerine `a2.test` silinerek (`domain_deleted` satırı) ve yönlendirme kaldırılarak
    (`forwarding_changed` satırı).
14. Dovecot durdurulur (`systemctl stop dovecot`), `anna@a.test` üzerindeki yanıt veritabanında
    (`email_autoresponders`) yeniden `x@a2.test`'i adlandıracak biçimde ayarlanır, panel yeniden
    başlatılır: yanıt kapatılır, penceresi bunu ve kaydetmenin onu yeniden açacağını söyler. Sonra
    aynı satırla Agent durdurulur (`systemctl stop celikpanel-agent`), panel yeniden başlatılır:
    Şu anki sorunlar "anna@a.test: otomatik yanıt hâlâ yabancı bir adresten gidiyor" satırını
    Agent adımıyla gösterir; yanıt penceresi `x@a2.test`'i adlandırır. Agent ve Dovecot başlatılır,
    saatlik tur beklenir (ya da panel yeniden başlatılır): satır kalkar.
15. `postconf -e 'owner_milters = inet:127.0.0.1:8891, inet:127.0.0.1:11332, inet:127.0.0.1:7777'`
    ve `postconf -e 'smtpd_milters = $owner_milters'`, panel yeniden başlatılır:
    `postconf -P smtp/inet/smtpd_milters` hâlâ CelikPanel'in önceki değerini gösterir; Şu anki
    sorunlar "25. kapı, main.cf’e sonradan eklenen filtreleri atlıyor" der, asla "elle
    değiştirildi" demez. Önceki değeri olmayan bir kopyada: 25. kapı için hiçbir şey yazılmaz ve
    Şu anki sorunlar gelen postanın hâlâ imzalanabileceğini söyler. Liste adlarıyla geri yazılır,
    panel yeniden başlatılır: satır kalkar.
16. `postconf -e 'smtpd_milters = inet:[127.0.0.1]:8891, inet:127.0.0.1:7777'`, panel yeniden
    başlatılır: `postconf -P smtp/inet/smtpd_milters` yalnız `inet:127.0.0.1:7777`'yi gösterir;
    b yolunun 25. kapı postası imzalanmaz.
17. `sha256sum /etc/opendkim.conf`; 8891 numaralı port tutulur (`systemctl stop opendkim`, sonra
    `python3 -m http.server 8891 --bind 127.0.0.1`) ve DKIM anahtarı alan bir alan adı eklenir:
    alan adının imza adımı OpenDKIM'in çalışmadığını söyler, `sha256sum` değişmez, Şu anki sorunlar
    imza hatası satırını gösterir. Program durdurulur, panel yeniden başlatılır: satır kalkar.

16 Aralık 2026'da eklendi (torba 1), her sistemde postayı barındıran yeni kurulmuş bir sunucuda:

- `/etc/opendkim.conf` `SenderMacro {auth_authen}` satırını içerir; `md5sum
  /etc/opendkim.conf.package-original`, `dpkg-query -W -f '${Conffiles}' opendkim` komutunun
  `/etc/opendkim.conf` için verdiği sağlama toplamına eşittir; `/etc/opendkim.conf.celikpanel-pending`
  yoktur; `ss -ltn` `127.0.0.1:8891` gösterir; barındırılan bir alan adının posta kutusundan giden
  ileti alıcıya o alan adının `DKIM-Signature: d=` değeriyle ulaşır; Şu anki sorunlar imza satırı
  göstermez.
- `cp /etc/opendkim.conf.package-original /etc/opendkim.conf`, panel yeniden başlatılır: dosya
  yeniden CelikPanel'in metnidir ve kopya değişmemiştir (`sha256sum`).
- `/etc/opendkim.conf` paketin dosyası ile sahibin bir satırından (örneğin `LogWhy yes`) oluşan bir
  dosyayla değiştirilir, OpenDKIM ve panel yeniden başlatılır: dosya değişmez, bekleyen metin
  yanındadır, Şu anki sorunlar sahibin adımıyla "Giden posta DKIM imzası olmadan çıkıyor" gösterir.
  Bekleyen metin dosyanın üzerine kopyalanır, OpenDKIM ve panel yeniden başlatılır: satır kalkar ve
  `opendkim.conf.celikpanel-pending` silinmiştir.
- Düzeltme turunda eklendi: sahibin kendi kurulumu, OpenDKIM
  `Socket local:/var/spool/postfix/opendkim/opendkim.sock` ile, CelikPanel'in tabloları ve
  `SenderMacro {auth_authen}` ile, ve `postconf -e smtpd_milters=unix:opendkim/opendkim.sock
  non_smtpd_milters=unix:opendkim/opendkim.sock`; OpenDKIM, Postfix ve panel yeniden başlatılır:
  bir posta kutusundan giden ileti imzalı ulaşır, Şu anki sorunlar "Giden posta DKIM imzası
  olmadan çıkıyor" satırını göstermez.

alpha.141'den önce açılan PostgreSQL veritabanları (`docs/DATABASE-USERS.md`, düzeltme turunun
ikinci incelemesi), aynı sunucularda, A müşterisinin alpha.140 ya da öncesiyle açılmış ve bir gün
izlenmiş eski veritabanı `a_shop` ile (sahibi `a_owner`, kayıtlı okuyucu `a_reader`):

18. A veritabanının satırını tutar: `psql -U a_owner a_shop`, sonra `BEGIN; GRANT CONNECT ON
    DATABASE a_shop TO a_reader;` ve oturumu açık bırakır. Yönetici Kapat'a basar: yanıt yaklaşık
    30 saniye içinde gelir ve veritabanı sunucusunun kapatmadığını ya da sonucun bilinmediğini
    söyler; sayfa onu asla Geri al düğmesi olmadan kapalı göstermez ve oturum açıkken hiçbir şey
    kapatılmaz (`SELECT datacl FROM pg_database WHERE datname = 'a_shop'` değişmez). Yanıttan
    sonra `ps -ef | grep celikpanel-pgpublic` hiçbir istemci göstermez. A oturumu bitirir
    (`ROLLBACK;`); Yeniden oku: sayfa durumu söyler (açık, hatası ve zamanıyla); yeniden Kapat:
    kapalı, Geri al ile.
19. Geri al, sonra 18. adım panelin kendi kapatmasıyla tekrarlanır: oturum açıkken saatlik denetim
    beklenir. PostgreSQL sayfası veritabanını "kapatma gönderildi, sonucu henüz doğrulanmadı" ile
    açık ya da başarısız kapatma olarak gösterir, asla yeniden izleniyor diye göstermez ve sonraki
    denetimde ikinci bir kapatma gönderilmez (`journalctl -u celikpanel` bir tane gösterir).
20. `a_owner` olarak: `ALTER DATABASE a_shop SET default_transaction_read_only = on; ALTER DATABASE
    a_shop SET role = 'a_owner'; ALTER DATABASE a_shop SET lock_timeout = '1ms';`. Yeniden oku:
    veritabanı okunur; Kapat: kapalı; Geri al: yeniden açık. Alan adı sayfasından `a_shop`
    yedeklenip geri yüklenebilir.
21. Küme dört saat durdurulur (ya da bir kopyada `a_shop`, `ALTER DATABASE a_shop ALLOW_CONNECTIONS
    false` ile her bağlantıyı reddeder, sonra `true` ile geri alınır): sayfa nedeniyle "Şu an
    okunamadı" gösterir;
    dördüncü saatlik denetimden sonra Şu anki sorunlar ve uyarı postası onu nedeni ve adımıyla
    okunamadı diye listeler. Küme başlatılır, Yeniden oku: satır kalkar.
22. Kaydı olan bir veritabanı silinir (`SELECT key FROM panel_settings WHERE key LIKE
    'postgresql_public_v1:%'` öncesi ve sonrası, python3'ün sqlite3 modülüyle okunur):
    kaydı onunla birlikte gider.
23. (alpha.143 laboratuvar düzeltmeleri) Bir denetim `a_shop`'u kendiliğinden kapattıktan sonra
    PostgreSQL sayfası Yeniden oku'ya basmadan açılır: kapatmayı gösterir (CelikPanel, zamanı, Geri
    al), veritabanını asla açık göstermez ve hiçbir bulgu boş bir iki noktayla bitmez.
24. Yönetici olarak `a_reader` elle silinir (`a_shop` içinde `REASSIGN OWNED`/`DROP OWNED`
    sonrasında `DROP ROLE a_reader`), sonra Türkçe sayfada Kapat'a basılır: pencere hiçbir şeyin
    değişmediğini, nedenini Türkçe ve veritabanı sunucusunun kendi iletisini tırnak içinde söyler;
    asla "bilinmiyor" demez; listedeki başarısız satırı da aynısını söyler.
25. Bir kapatma geri alınır: `datacl` yazılmış varsayılandır (sırası değişebilir
    `{=Tc/a_owner,a_owner=CTc/a_owner}`); veritabanı "CelikPanel dışında değiştirilmiş" demeden "Bir
    yöneticinin yeniden açtıkları" altında listelenir.
26. Tek yabancı adres adlandıran yanıtın notu tekil, iki adres adlandıranınki çoğul söyler (Türkçe ve
    İngilizce).

## 7. Yan kapılar: veritabanı araçları, web postası, varsayılan PHP-FPM havuzu, `at` ve site crontab'ları

*23 Kasım 2026 · Kaynakta var, bileşen testlerinden geçti; web postası ağacındaki erişim listesi, deneme
sunucusunun ext4 dosya sisteminde gerçek dosyalar, sahipler ve erişim denetimleriyle denendi.
Debian 13 ve Ubuntu 24.04 laboratuvar turu açık (adımlar istekte).*

**Sorun.** phpMyAdmin, phpPgAdmin ve web postası (Roundcube), dağıtımın varsayılan PHP-FPM
havuzunda, grubu her sitenin evini okuyan web sunucusu hesabıyla çalışıyordu; birindeki bir hata
her siteyi okuyordu. Varsayılan havuz, hiçbir şey kullanmasa da açık kalıyordu. Bir sitenin kendi
kodu, sınırlarının dışında çalışan `at` işleri ve crontab satırları kurabiliyor, hiçbir şey
bunları göstermiyordu.

**CelikPanel her Panel başlangıcından sonra bir kez ne yapar (yan kapılar adımı); sonra
durumları her saat ve bir aracın Yönet penceresindeki her taşımadan sonra, hiçbir şeyi
değiştirmeden yeniden okur:**

1. *Her araç kendi hesabında.* `celikpanel-webmail`, `celikpanel-phpmyadmin` ve
   `celikpanel-phppgadmin` (girişi, evi yok, başka hiçbir grupta değil); her birinin bağlı olduğu
   PHP sürümünde kendi havuzu var (`/etc/php/<s>/fpm/pool.d/celikpanel-<araç>.conf`; soketi web
   sunucusu hesabının, 0660). Taşıma, Yönet penceresinin doğrulanan adımıdır: kendi havuzu,
   nginx denetlenip yeniden yüklenir, araç kendisi olarak yanıt vermelidir; vermezse her şey
   geri gelir. Sahibin değiştirdiği yapılandırma korunur (D-022).
2. *Web postası ağacı.* `/var/lib/celikpanel-webmail` kökü, kurulumun bıraktığı gibi
   `root:<web grubu> 0750` kalır, başkalarına kapalıdır. İçinden yalnız web postasının hesabı
   geçer: tek bir erişim listesi girdisiyle, `user:celikpanel-webmail:--x`. Girdi, hiçbir
   bağlantı izlenmeden açılan bir tanıtıcı üzerinde `fsetxattr` ile yazılır (`acl` paketine gerek
   yok). Web sunucusu `public_html`'e (içindeki `plugins`, `skins` ve `program/js` ağacın içine
   bağlantıdır) kökün grubuyla ulaşır. `db/`, `temp/` ve `logs/` hesabın olur; `config/`
   `root:<hesap> 0750` olur; web grubunun okuduğu eklenti yapılandırması hesabın grubunu alır.
   Hiçbir site hesabı dosya sisteminde ağaca giremez; web postasının yerel sunucusu da yalnız
   CelikPanel'in kendi denetimlerine yanıt verir (aşağıya bakın). Erişim listesini kabul etmeyen dosya sisteminde taşıma
   hiçbir şey değişmeden durur: web postası web sunucusu hesabında kalır, Şu anki sorunlar
   nedenini ve sahibin ne yapabileceğini söyler. Web postası güncellemeleri girdiyi yeni ağaca,
   yayımlanmadan önce koyar.
3. *Varsayılan havuz* (`www.conf`): paketin dokunulmamış dosyasıysa (dpkg'nin kendi MD5'i),
   yüklenen hiçbir web sunucusu yapılandırması soketini anmıyorsa ve başka bir havuz kalıyorsa
   kapatılır. "Yüklenen", nginx'in geçerli yapılandırmasıdır (`nginx -T`) ve yalnız Apache
   programı kuruluysa Apache'nin yüklediği dosyalardır: `/etc/apache2` altında `*-available`
   klasörleri dışındaki her dosya, etkin bağlantılar ve bunların içe aldığı her şey. PHP-FPM
   paketinin kendi `/etc/apache2/conf-available/php<s>-fpm.conf` dosyası, standart sunucuda onu
   hiçbir şey etkinleştirmediği için kullanıcı sayılmaz; izlenemeyen bir Apache içe alması (bir
   değişken, sonraki satıra süren bir satır) kendisi kullanıcı sayılır ve satırıyla anılır. Yüklenen yapılandırmada soketi anan, tam satır yorum olmayan her satır;
   aynı sokete başka bir yazılışla ya da bağlantıyla ulaşan (aygıt ve düğüm numarasıyla
   karşılaştırılır) ya da hiç izlenemeyen bir `unix:` yolu; ya da adresi değişken olan bir
   `*_pass` havuzu açık tutar. Tek ayrık, CelikPanel'in mührünü taşıyan ve değişmemiş bir site
   dosyasındaki kendi ters vekil satırıdır, `proxy_pass $celikpanel_upstream;`: bu değişken
   yalnız `http(s)://ad[:port]` tutar. Havuz şu durumlarda da, birim ya da satır anılarak açık
   tutulur: etkin ya da çalışan bir Apache (`apache2` ya da `/etc/apache2-<ad>` klasörü aynı
   biçimde okunan bir `apache2@<ad>` örneği) yüklediği yapılandırmada `.htaccess` dosyalarının bir
   şeyi değiştirmesine izin veriyorsa (`None` dışında bir `AllowOverride` ya da
   `AllowOverrideList`); bir `httpd`, `lighttpd`, Caddy ya da OpenLiteSpeed birimi etkin ya da
   çalışıyorsa (yapılandırmaları okunmaz); birimler listelenemiyorsa. Bakılmayanlar: sokete
   doğrudan bağlanan programlar (işlem kodu önbelleğini sıfırlayan bir cron işi, havuzun durum
   sayfasını okuyan bir izleme aracı), systemd dışında başlatılan bir web sunucusu ve `nginx -T`'nin
   yazdırmadığı kod (bir Lua dosyası). Bunlardan biri havuzu kullanıyorsa sahip havuzu eski adına
   döndürür (aşağıya bakın); CelikPanel onu sonra açık bırakır. Yani yalnız nginx kullanan
   standart bir Debian 13 ya da Ubuntu 24.04 sunucusunda havuz, okunan hiçbir şey onu
   göstermiyorsa ve yanında bir site ya da araç havuzu çalışıyorsa kapatılır. Kapatma, adını `www.conf.off-by-celikpanel` yapmaktır; `php-fpm -t` ve yeniden yükleme ile
   denetlenir, reddedilirse geri konur. Bir sürüm hiç havuzsuz bırakılmaz: son diğer havuzu
   gitmeden önce (site silinir ya da taşınır, araç taşınır ya da kaldırılır) varsayılan havuz geri
   konur. Bir sürümün havuzlarındaki her tutma, yazma, silme, deneme ve yeniden yükleme tek bir
   sunucu kilidi altındadır.
4. *`at`* site hesaplarına kapatılır: at paketi kuruluysa ve `/etc/at.allow` yoksa CelikPanel,
   bugün at kullanabilen her hesabı, site hesapları (ve bir site hesabının kimliğini paylaşan her
   hesap) dışında listeleyen bir dosya yazar. Site hesaplarının bekleyen at işleri listelenir
   (numara, hesap, zaman), asla silinmez.
5. *Site crontab'ları.* CelikPanel'de yapılmamış satırlar sitenin Zamanlanmış görevler
   listesinde işaretlenir (yalnız Sil; yönetici Kalsın diyebilir) ve Şu anki sorunlar'da
   sayılır. Agent böyle bir satırı, tutulmadan değiştirmez ya da etkinleştirmez.

**Diskte tutulanlar** (hepsi root'un, `/var/lib/celikpanel-agent-private/` içinde):

| Dosya | Ne tutar | Ne zaman silinir |
|---|---|---|
| `php-tool-accounts.json` | bir aracın başarısız taşınması (sürüm, neden) | taşıma başarılı olunca |
| `php-tool-files-<araç>.json` | değişen her yolun sahibi, grubu, kipi (özel bitlerle), kökün erişim listesi ve CelikPanel'in koyduğu | araç kendi havuzunda yanıt verince ya da geri alma bitince |
| `stock-pools-off.json` | CelikPanel'in kapattığı sürümler ve başlayıp bitmemiş bir kapatma | dosya olarak hiçbir zaman; bir sürümün satırı sürüm geri konunca gider |
| `at-allow.sha256` | CelikPanel'in `/etc/at.allow` dosyasının özeti, yazarken `pending <yeni> <önceki>` | hiçbir zaman (sahibin silmesi onunla anlaşılır) |
| `site-crontabs/<hesap>.json`, `site-crontabs/baseline-v1` | CelikPanel'in açıkladığı crontab satırlarının özetleri | site hesabı silinince |

Panel kendi kayıtlarını kendi veritabanında tutar: yan kapıların son yanıtını ve yöneticinin
son "Yeniden kapat" işini, zamanıyla (Panel'in yeniden başlamasıyla kesilen iş "bilinmiyor" diye
söylenir).

**Her adım nasıl toparlanır.** Ters sıranın elektrik kesintisini sahibin işi gibi göstereceği her
yerde kayıt, anlattığı değişiklikten önce yazılır: aracın dosyaları değişmeden önce, varsayılan
havuzun "kapatılıyor" işareti adı değişmeden önce, `at.allow` dosyasının bekleyen kaydı dosyadan
önce. Arada elektrik kesilirse bir sonraki başlangıç bunu CelikPanel'in bitmemiş adımı olarak
okur. Bitmiş kayıtlar, doğruladıkları değişiklikten sonra gelir (kapalı diye kaydedilen havuz,
CelikPanel'in diye kaydedilen `at.allow`); satır ekleyen crontab değişikliği de bilerek önce
crontab'ı, sonra kaydını yazar: arada elektrik kesilirse yeni satır CelikPanel'de yapılmamış diye
görünür, hiçbir satır gizlenmez. nginx değiştirilmeden kesilen araç taşıması yeniden denenir ve başarısız olursa ilk denemenin
kaydettiği geri konur; sonra kesilen bir kez yeniden yüklenir ve yeniden sorulur; yine yanıt
vermeyen araç Şu anki sorunlar'da bir satırdır (kim, ne yapar). Geri alma bir yolu yalnız
CelikPanel'in koyduğu gibi duruyorsa geri koyar; taşımanın kendi oluşturduğu dosya (phpMyAdmin'in
`conf.d/celikpanel-own-account.php` dosyası) taşımanın yazdığını hâlâ tutuyorsa silinir; zaten
gitmiş bir yolun geri konacak bir şeyi yoktur ve böyle söylenir; o arada değişen korunur ve adı
söylenir. "Kapatılıyor" diye işaretli varsayılan havuz bitirilir (deneme ve yeniden yükleme) ya da
yeniden karar verilir; reddedilen bir kapatmada havuz, işaret kalkmadan önce eski adına döner;
CelikPanel'in adıyla ama kaydı olmadan yeniden adlandırılmış bulunan havuz, kapalı diye
kaydedilmeden önce denetlenir (`php-fpm -t` ve yeniden yükleme). Kaydı bekleyen `at.allow`
bitirilir ya da yeniden yazılır. Satır kaldıran crontab değişikliği önce o satırsız kaydı yazar.
Saatlik okuma adımın kilidini alır, daha yeni bir yanıtın yerine asla geçmez ve bir aracı ancak
art arda iki deneme başarısız olunca çalışmıyor sayar.

**Sahip her birini panel olmadan nasıl geri alır (D-022).**

- Varsayılan havuz: `www.conf.off-by-celikpanel` yeniden `www.conf` yapılır, PHP-FPM yeniden
  yüklenir. CelikPanel açık bırakır ve listeler; yalnız yöneticinin açıkça "Yeniden kapat" demesi
  (yalnız o havuz) yeniden kapatır.
- `at`: `/etc/at.allow` silinir; yeniden `/etc/at.deny` geçerli olur. CelikPanel dosyayı
  kendiliğinden yeniden yazmaz; "Yeniden kapat" (yalnız o dosya) yeniden yazar.
- Crontab satırı: crontab root olarak düzenlenir. CelikPanel'in yazmadığı satırlar listelenir,
  asla onun tarafından silinmez.
- Yalnız web postasının girdisi: `setfacl -x u:celikpanel-webmail /var/lib/celikpanel-webmail`
  (okumak için `getfacl`). Web postası o zaman dosyalarını okuyamaz; CelikPanel girdiyi
  kendiliğinden geri koymaz ve bunu söyler; web postasının Yönet penceresinde PHP sürümünü seçmek
  girdiyi geri koyar.
- Araçları yeniden web sunucusu hesabına almak. Panelde bunun bir eylemi yoktur (bir aracın PHP
  sürümünü seçmek kendi hesabını korur); elle, bu sırayla, root olarak (`www-data`, Debian ve
  Ubuntu'da web sunucusunun grubudur; `<s>`, bir aracın çalıştığı her PHP sürümüdür):
  1. Önce kapatılmış her varsayılan havuz geri konur, böylece araçların döneceği soket var olur:
     `mv /etc/php/<s>/fpm/pool.d/www.conf.off-by-celikpanel /etc/php/<s>/fpm/pool.d/www.conf && systemctl reload php<s>-fpm`.
  2. Dosyalar, kurulumun koyduğu gibi web sunucusunun grubuna geri verilir
     (`applyRoundcubePermissions`; phpMyAdmin'in iki paket dosyası paketin bıraktığı gibi):
     `chown -R root:www-data /var/lib/celikpanel-webmail`,
     `chmod 0750 /var/lib/celikpanel-webmail`,
     `chmod 0770 /var/lib/celikpanel-webmail/db /var/lib/celikpanel-webmail/temp /var/lib/celikpanel-webmail/logs`,
     `chmod -R g+rwX /var/lib/celikpanel-webmail/db /var/lib/celikpanel-webmail/temp /var/lib/celikpanel-webmail/logs`,
     `chmod 0640 /var/lib/celikpanel-webmail/config/config.inc.php`,
     `setfacl -x u:celikpanel-webmail /var/lib/celikpanel-webmail`;
     `rm /etc/phpmyadmin/conf.d/celikpanel-own-account.php`,
     `chgrp www-data /etc/phpmyadmin/config-db.php /var/lib/phpmyadmin/blowfish_secret.inc.php`.
  3. Web sunucusu yeniden varsayılan soketlere çevrilir, sonra denetlenip yeniden yüklenir:
     `sed -i 's#php\([0-9.]*\)-fpm-celikpanel-[a-z]*\.sock#php\1-fpm.sock#g' /etc/nginx/conf.d/celikpanel-webmail.conf /etc/nginx/conf.d/celikpanel-dbtools.conf /etc/nginx/conf.d/celikpanel-webmail-*.conf`,
     sonra `nginx -t && systemctl reload nginx`.
  4. Araçların kendi havuzları kaldırılır: `rm /etc/php/<s>/fpm/pool.d/celikpanel-*.conf && systemctl reload php<s>-fpm`.
  5. En son hesaplar ve veri klasörleri:
     `userdel celikpanel-webmail; userdel celikpanel-phpmyadmin; userdel celikpanel-phppgadmin; rm -r /var/lib/celikpanel-php-tools`.
- **Panel gidince artık güncel tutulmayanlar:** `/etc/at.allow` son yazıldığı gibi kalır; sonradan
  açılan bir hesap, sahip onu eklemeden `at` kullanamaz. Bir PHP sürümünün son havuzunu kaybetmesini
  de artık hiçbir şey önlemez: varsayılan havuz kapalıyken bir sürümün son diğer havuzunu kaldırmak
  PHP-FPM'in başlamamasına yol açar (önce varsayılan havuzu geri koyun).

**Önceki sürüme dönmek (alpha.146).** Başarısız bir güncellemenin otomatik geri dönüşü yalnız
yeni panel başlatılmadan önce olur (yeni panelin açılış denetimi de o ana kadardır); o sırada bu
değişikliklerin hiçbiri yoktur, çünkü yan kapılar adımı yeni panelin açılışından yaklaşık üç
dakika sonra çalışır. Yeni panel başlatıldıktan sonra güncelleme sonuna kadar götürülür, geri
alınmaz. Tamamlanmış bir güncellemeyi ürün geri almaz: güncelleme yedeği için kurtarma verisi
yazar ve sürümün `rollback.sh` dosyası böyle bir yedeği hiçbir şeyi durdurmadan, adımdan önce de
sonra da, şu satırla reddeder:
`!! a new rollback cannot reuse an earlier transaction's recovery material; preserve the snapshot and use a supported recovery plan`.
`sudo /usr/libexec/celikpanel/recovery recover` yalnız yarıda kalmış bir işlemi tamamlar.
Yöneticinin elinde bunun yerine bu sürümün kendi geri alması vardır: kapatılmış bir varsayılan
havuz adı geri verilerek açılır (yukarıda; CelikPanel onu sonra açık bırakır) ve `at`,
`/etc/at.allow` silinerek yeniden açılır; araçları web sunucusu hesabına geri koyan bir panel işlemi
yoktur (yukarıdaki elle adımlar laboratuvarda denenmedi).

Yalnız eksiksiz olsun diye, alpha.146'nın (alpha.144 ve alpha.145 gibi) bu değişikliğin çalıştığı
bir sunucuda çalışsaydı neyi korumayacağı: bir aracın kendi soketini tanımaz; bu yüzden aracın
çalıştığı PHP sürümünün kaldırılmasını reddetmez ve araçların Yönet pencerelerinde PHP sürümü
görünmez; web postasının kendi güncellemesi başarısız olur ve eski ağacı geri koyar (yeni ağaç
hesabın girdisini ve klasörlerini almaz); varsayılan havuzu kapalı bir PHP sürümünün son sitesini
silmek ya da taşımak reddedilir (alpha.146 varsayılan havuzu geri koymaz); yan kapıların Şu anki
sorunlar satırları görünmez.

**Bir site hesabının hâlâ ulaşabildiği.** Dosya sisteminde web postası ağacının altında hiçbir
şey. Araçların soketleri web sunucusunundur (0660) ve site hesabı o grupta değildir; müşteriler
hiçbir `*_pass` yönergesi yazamaz. Varsayılan soketi zararsız bir yönergede anan müşteri o havuzu
açık tutar ve bundan bir şey kazanmaz.

Web postasının panelin yerel soketindeki sunucusu (`/run/celikpanel-webmail.sock`; nginx Unix
dinleme soketini 0666 kipiyle oluşturur, bu yüzden her yerel hesap bağlanabilir) alpha.145'ten
beri yalnız CelikPanel'in kendi sorduklarına yanıt verir: `/webmail/` (Roundcube'un giriş
noktası, orada çalışan tek PHP), `/webmail/skins/` altındaki stil dosyaları ve CelikPanel'in PHP
denetimi; geri kalan her şey bulunamaz. Bu değişiklikle o PHP web postasının kendi havuzunda,
kendi hesabıyla çalışır. Veritabanı araçlarının `127.0.0.1:8306` üzerindeki sunucusuna
C2 dilimine kadar her yerel hesap aynı biçimde ulaşıyordu (aşağıda: o zamandan beri yalnız panelin
anahtarını yanıtlar; bir sitenin hesabını orada erişim tablosu da reddeder, aşağıda "Bir sitenin
kendi sunucusunda ulaşabildikleri"); araçların 1924 numaralı porttaki kendi kapısından ise (B1
diliminden beri, aşağıda) ekip üyesi olmayan, oturum açmış her panel kullanıcısı
ulaşır: paketlerin kendi dosyalarını (kod, belgeler, örnek SQL; gizli bilgi yok) verir ve `.php`
dosyalarını araçların kendi hesaplarıyla çalıştırır; veritabanlarını araçların kendi girişleri
korur.

## Giriş kanıtı zorunlu (1 Aralık 2026)

Tarayıcı panelin çerezlerini, portu ne olursa olsun, panelin ana makine adındaki her web sitesine ya
da hizmete gönderir. Bu değişiklikten beri panelin portunun oturum çereziyle kabul ettiği her istek, o
oturumun giriş kanıtını da (`X-CelikPanel-Session-Proof`) taşımalıdır: bu değeri yalnız panelin kendi
sayfası saklar (panelin tam şemasına, ana makine adına ve portuna ait yerel deposu) ve panel onu
yalnız yeni bir oturumla verir (`cmd/panel/signin_proof.go`, `proofRequired`). Kanıtsız istek, hiçbir
şey yapılmadan ve yazılmadan reddedilir.

**Panelin ana makine adındaki bir web sitesinin ya da hizmetin artık yapamadıkları.** Panelin
çerezlerini alır, ama onlarla panelde iş yapamaz: yalnız çerezle gelen her panel isteği reddedilir,
hiçbir şey yazmaz (kullanım kaydedilmez, bu yüzden bir oturumun boşta kalıp bitmesini engelleyemez;
hiçbir oturum sonlandırılmaz) ve kanıt almaz. Veritabanı araçları için geçiş alamaz (geçiş, kanıt
isteyen bir `/api/` isteğiyle verilir). Kişinin girişinin yerine geçemez: yerleştirdiği çerez, kişinin
sayfasının tuttuğu kanıta ait değildir ve reddedilir (`SIGNIN_PROOF_MISMATCH`); kişi hiçbir zaman başka
bir hesabın içinde çalışmaz.

**Hâlâ yapabildikleri.** Kişiyi oturumdan çıkarmak: çıkış, kanıtsız kabul edilen tek istektir (oturumu
bitirmek bir kazanç sağlamaz); çerez yerleştirmek ya da taşırmak panelin çerezini düşürür. Bir
veritabanı aracı açıkken panel çerezi ve araç çereziyle birlikte, yalnız kişinin kendi ağ adresinden, o
aracın girişini yeniden kullanmak (yukarıda). alpha.152'den önceki bir sürümden doğrudan atlamadan
sonra, `auth.signin_proof_since` satırını kendi açılışında yazan panel süreci başladığında var olan
yönetici oturumları, o sürecin çalışma süresinin bir saati boyunca taşınır (uykuya alınan bir makine
uykuda geçen süreyi saymaz; bkz. `docs/RESILIENCE-CONTRACT.tr.md`): o saat içinde böyle bir yöneticinin
çerezi tek başına, o yöneticinin yapabildiği her şeyi yapabilir; kalıcı giriş bilgileri
oluşturmak da buna dahildir (bir API jetonu, başka bir yönetici hesabı). Panelin kendi sayfalarında
çalışan bir betiğe karşı koruma yoktur.

**Kimi etkiler.** Bu sürümün sayfası kanıtı her zaman gönderir. Parolayla girip sonra çerezle `/api/`
çağıran bir betik, girişin yanıtından `X-CelikPanel-Session-Proof` başlığını okumalı ve her istekle
göndermelidir (`deploy/e2e/dns-pair-acceptance/panel_api.py` böyle yapar). API jetonları ve uzak DNS
makine istekleri etkilenmez. Tarayıcı ile panel arasında bu başlığı yolda, panelin yanıtlarından ya da
sayfanın isteklerinden çıkaran bir şey (sunucunun önündeki bir vekil sunucu ya da güvenlik programı, ya
da kişinin kendi ağındaki ya da bilgisayarındaki bir program) panelin onun üzerinden kullanılmasını,
lisans girişi ve panelin kendi güncellemesi dahil, engeller: sayfa o girişi kapatır ve giriş sayfası, o
şeyi kim yönetiyorsa başlığın iki yönde de geçmesini sağlamasını ya da panelin onun üzerinden değil
doğrudan açılmasını söyler.

## Veritabanı araçları kendi kapılarında (30 Kasım 2026)

**Önce.** Panel phpMyAdmin ve phpPgAdmin'i kendi kökeninde bir vekil üzerinden
(`/dbtool/<araç>/`), panelin sayfa kuralıyla sunuyordu. Araçlar orada hiç görüntülenmedi
(phpMyAdmin satır içi betik, phpPgAdmin çerçeve ister) ve aracın içeriği panelin kökenindeydi.

**Şimdi** (`cmd/panel/dbtool_gate.go`, `dbtool_pass.go`, `dbtool_listener.go`,
`dbtool_firewall.go`; sayfada `web/src/lib/dbToolsOpen.ts` ve `components/DatabaseWebTools.tsx`):

- Panel süreci, açılış kapısı açıldıktan sonra (`--check-startup-readiness` içinde asla) kendi
  dinleme adresinin 1924 numaralı portunda, kendi işleyicisi ve panelin sertifikasıyla ikinci bir
  dinleyici açar. Alamadığı port tek eylemli bir Şu anki sorunlar satırıdır: 1924'te panelin
  kendisi (panel portunu değiştirin), bir Node.js sitesi (o sitenin portunu yeniden kaydedin), başka
  bir program (sunucu sahibi portu boşaltır, sonra Tekrar dene; panel portu kendi içinde yeniden
  açar, sunucuda hiçbir şeyi değiştirmez). Bu, paneli, bir güncellemeyi ya da onun otomatik geri
  dönüşünü asla durdurmaz. Kayıtlı portu 1924 olan bir Node.js sitesi, programı durmuşken de (sunucu
  açılışı, kendi yeniden başlatması ya da yayını, bir çökme) portunu korur: panel her bağlanmadan önce
  böyle bir siteyi sorar ve portu asla almaz; okuyamadığı bir denetim (açılışta meşgul bir veritabanı)
  kendi satırıdır (Tekrar dene yeniden sorar), asla bir bağlanma değildir. Panelin anlayamadığı tek durum, tanımadığı bir programın
  1924'ü kullanması ve o anda durmuş olmasıdır.
- **Aç**, `POST /api/v1/dbtools/<araç>/pass` ister (bir `/api/` isteğinin bütün kapıları; ekip
  üyeleri reddedilir; araç kurulu olmalıdır). Geçiş 32 rastgele bayttır, bellekte özetiyle tutulur,
  tek kullanımlıktır, 60 saniye geçerlidir; panel oturumuna, hesaba, araca ve ana makine adına
  bağlıdır; bir oturumun en çok 5 açık geçişi olur. Sayfa tıklamanın içinde boş bir pencere açar,
  onun bu sayfaya dönüş yolunu keser ve onu `https://<ana-makine>:1924/.celikpanel/enter?t=…`
  adresine gönderir.
- Kapı geçişi yalnız aynı oturumun panel çerezi ve panelin kendi istekleriyle aynı kabulden sonra
  (tek işlev, `admitSessionCookie`) kullanır, kendi çerezinde (`__Host-celikpanel_dbtool`, Secure,
  HttpOnly, SameSite=Strict, tarayıcıyla biter) bir araç oturumu verir ve `/dbtool/<araç>/`
  adresine 303 ile yönlendirir. Sonraki her istek tam bir araç çerezi ve araç oturumunun yapıldığı
  oturumun tam bir panel çerezini, geçişin kullanıldığı andaki istemci adresini (IPv6'da /64) ister ve bütün kabulden
  yeniden geçer: iptal edilmiş, boşta kalmış, askıya alınmış, lisanssız ya da reddedilen bir oturum,
  sona ermiş bir "Farklı giriş yap" ya da kaldırılmış bir araç, aracı sonraki istekte kapatır. Hangi
  araç isteğinin panel oturumunun kullanımı sayıldığı aşağıda boşta kalma ayarı bölümünde yazar: ondan önce
  bir aracın her `POST` isteği sayılıyordu ve açık bir phpMyAdmin penceresi bir panel oturumunu boşta
  kalma ayarını geçtikten sonra da açık tutuyordu (alpha.153 laboratuvarı, 1 Aralık 2026). Aynı sitenin
  başka bir kökeninden (kardeş bir ana makine adı, bu adın başka bir portu) yalnız üst düzey sayfa
  geçişi kabul edilir; yol temizliğinin değiştireceği ya da kodlanmış nokta, eğik çizgi veya ters eğik
  çizgi taşıyan bir yol, araca hiçbir şey ulaşmadan reddedilir (404).
- Kapıdan hiçbir çerez geçmez. Araca giderken kapı tarayıcının bütün `Cookie` başlığını,
  `Authorization` başlığını, her `X-CelikPanel-*` başlığını ve istemcinin `X-Forwarded-*` ile
  `Forwarded` başlıklarını kaldırır; `X-Forwarded-Proto: https` ve tek bir `X-Forwarded-For` koyar;
  araç yalnız kendi kavanozunun çerezlerini alır. Araçtan hiçbir `Set-Cookie` tarayıcıya ulaşmaz: her
  biri panelin o panel oturumu ve o araç için bellekte tuttuğu bir kavanoza girer (`dbtool_jar.go`;
  Path RFC 6265'in verdiği gibi, `Max-Age=0`, `Max-Age` olmadan geçmiş bir `Expires` ya da boş
  değerle silme uygulanır, 0'dan büyük bir `Max-Age` geçmiş bir `Expires`'tan üstün gelir; yalnız
  silen bir yanıt kavanoz açmaz; `Set-Cookie2` de `Set-Cookie` gibi kaldırılır; kavanoz başına en çok
  32 çerez ve 16 KiB, önce en eski çerez gider, 4 KiB'tan büyük çerez tutulmaz; hesap başına en çok 10
  kavanoz, önce o hesabın kendi en uzun süredir kullanılmayanı gider, böylece bir hesap başkalarının
  araç girişlerini dışarı itemez; toplam en çok 1000 kavanoz, önce en uzun süredir kullanılmayan
  gider; hiçbir zaman günlüğe yazılmaz). Aç'a yeniden basmak aynı kavanozu bulur. Kavanoz, panel oturumu nasıl biterse bitsin
  onunla biter (çıkış, parola ya da iki adımlı giriş değişikliği, "Farklı giriş yap" ve Dönüş, 24
  saatlik son, boşta kalma), araç kaldırılınca ve panel süreciyle biter. Araçtan gelirken kapı ayrıca
  `Clear-Site-Data`, `X-CelikPanel-*` ve `Service-Worker-Allowed` başlıklarını kaldırır ve kendi
  kuralını ekler (ikinci bir `Content-Security-Policy`, çerçeve ve form yalnız araçların
  kökeninden, `X-Frame-Options: SAMEORIGIN`, COOP ve CORP `same-origin`, `nosniff`, `no-referrer`,
  HSTS). Orada `/api/` 404, başka bir ana makine adı 421'dir; araç oturumu olmayan her istek,
  araçların nereden açılacağını söyleyen tek küçük sayfayı alır.
- Panelin kendi portunda `/dbtool/`, hiçbir çerez okumadan Veritabanları sayfasına yönlendirir;
  panelin sayfaları `Cross-Origin-Opener-Policy: same-origin` taşır.
- İki araç da kurulu olduğu ve kapı portu kullanabildiği sürece CelikPanel'in güvenlik duvarından TCP
  1924 ister: panelin kendisi, bir Node.js sitesi ya da başka bir program portu tutarken, site
  denetimi okunamazken ya da panel HTTPS'siz çalışırken istemez - yoksa portu tutan şeye internetten
  doğrudan, bir sitenin web sunucusunu, sertifikasını ve askısını atlayarak ulaşılabilirdi. Böyle bir
  çakışma kayıtlıyken duvar 1924'ü hâlâ içeri alıyorsa çakışmanın kendi satırı bunu söyler ve 1924'ü
  kapat'ı sunar (aynı güvenlik duvarı güncellemesi; artık 1924'ü dışarıda bırakır). Daha önce aracı
  olan sunucu, panelin açılışından en az üç dakika sonra, sunucu sakinken, duvar açıksa, 1924
  uygulanmamışsa ve duvardaki geri kalan her şey CelikPanel'in kendi kurallarıysa bir kez eşitlenir;
  böylece eşitleme yalnız o portu değiştirir. Bu kurulum başına en çok bir kez olur (`panel_settings`
  satırı `dbtools.firewall_opened`); ondan sonra eksik bir 1924'ü açmak sahibin işidir. Başka bir fark
  olduğunda, o bir kezden sonra ya da başarısızlıkta Şu anki sorunlar'da Portu aç düğmeli tek bir
  satır çıkar (bir kurulumun yaptığı güvenlik duvarı güncellemesinin aynısı); satır okunamaz ya da
  yazılamazsa satır, panelin bir açılışı kaydedemediğini ve bu yüzden portu kendiliğinden açmadığını
  söyler. Güvenlik duvarının bir okuması (Şu anki sorunlar'ınki, kartınki, Güvenlik duvarı
  sayfasınınki) 1924'ü içeri alınmış gösterir göstermez, kim almış olursa olsun, satır kalkar.
  Duvar kapalıysa hiçbir şeye dokunulmaz; kart portu kişinin tarayıcısından denetler (yanıt veriyor,
  vermiyor, denetlenemedi). 1924 bir portun yeniden seçildiği yerde reddedilir: panel portu olarak
  ve bir Node.js sitesinin yeni portu olarak.

**Yazılanlar.** Şema değişmez. Güvenlik duvarı adımı 1924'ü kendiliğinden açtığında (ya da onu ilk
kez uygulanmış bulduğunda) tek bir `panel_settings` satırı, `dbtools.firewall_opened`; kapının Şu
anki sorunlar türlerinin (`dbtools_port_*`, `dbtools_firewall`) mevcut `monitoring_alerts` satırları
ve uyarı postaları; bir araç isteği aşağıda boşta kalma ayarı bölümünde tanımlandığı gibi panel oturumunun
kullanımı olduğunda `sessions.last_seen_at`. Geçişler, araç oturumları ve araçların çerez kavanozları yalnız bellekte
yaşar.

**1924 numaralı porttaki bir Node.js sitesi.** Panel Node.js sitelerine 3001'den yukarı (3001-3999)
port verir, 1924'ü asla vermez; ve 20 Kasım 2026 güvenlik sürümünden beri adı verilen bir port da bu aralıkta olmalıdır;
bir site 1924'ü ancak sahibinin ondan önceki seçimiyle tutar. Böyle bir site bu sürümle hiçbir şey
kaybetmez: programı portunu korur (site kayıtlı oldukça kapı portu hiç almaz); web sunucusu
yapılandırması, sertifika yenilemesi, askıya alma, SSL, takma ad ve posta TLS değişiklikleri ve
sınırlarının içine taşınması eskisi gibi çalışır - 1924 yalnız bir portun yeniden seçildiği yerde
reddedilir (bir Node.js sitesinin yeni portu, panel portu), onu zaten tutan bir site için değil.
Portu taşınana kadar kapalı kalan yalnız veritabanı araçlarıdır (phpMyAdmin, phpPgAdmin); Şu anki
sorunlar ve araç kartı siteyi adıyla ve nasıl taşınacağıyla söyler. Sahibi sitenin Node.js
ayarlarını yeniden kaydederek onu taşır: site 3001-3999 arasından boş bir port alır, programı o portu
dinlemelidir ve Tekrar dene araçları açar.

**Kalanlar.**

- Araçların portundaki bir betik (bir araçtaki açık) iki araçtan birinde açık olan veritabanı
  girişinin yapabildiği her şeyi yapabilir (iki araç tek kökeni paylaşır), çerez yerleştirerek ya
  da taşırarak kişiyi panelden çıkarabilir ve kendi penceresinde benzer bir sayfa gösterebilir.
  Panelde iş yapamaz: panelin deposu başka bir kökenindir, aynı siteden `/api/` istekleri
  reddedilir, POST istekleri köken denetimine takılır, paneli çerçeveleyemez ve panelin penceresi
  ondan kesiktir (opener, COOP).
- Panelin ana makine adındaki bir web sitesi ya da hizmet araç çerezini ve panel çerezini alır
  (çerezler porta göre değil ana makine adına göre gider). Açık bir araç oturumu onlara yalnız
  kişinin kendi ağ adresinden (aynı NAT, bir VPN çıkışı, aynı IPv6 /64) yanıt verir ve orada kapı
  böyle bir isteğe kişinin açık araç girişini verir; başka yerden araç çerezi reddedilir. Giriş
  kanıtı zorunlu olduğundan beri (yukarıdaki bölüm) yalnız panel çerezi panelde hiçbir şey yapamaz ve
  geçiş alamaz; 1924 numaralı portta da hiçbir şey açmaz (orada girmek için bir geçiş, bir araç
  isteği için de araç çerezi gerekir). Böyle bir hizmetin iki çerezle hâlâ yapabileceği, yalnız kişinin kendi ağ
  adresinden ve yalnız orada bir araç açıkken (araç oturumu panel oturumuyla, panelin boşta kalma
  süresi boyunca kullanılmayınca ya da 24 saat sonra biter), o aracın girişini yeniden kullanmaktır;
  kapının etkinlik bildirimini oraya kendisi göndererek de (boşta kalma ayarı bölümü, aşağıda), bunu yineledikçe o
  panel oturumunun boşta kalıp bitmesini engelleyebilir.
- Ayrıca kapananlar: bir aracın kendi çerezleri tarayıcıya hiç ulaşmaz; böyle bir
  site artık canlı bir araç girişini okuyup araçların yerel sunucusuna yeniden gönderemez, kişinin
  saldırganın veritabanı girişine yazması için kendi araç oturumunu da (panelin ana makine adından ya
  da `Domain=` ile kardeş bir addan) yerleştiremez.
- C2 dilimiyle (aşağıda), yan kapılar adımı bir başlangıçtan sonra çalışınca kapandı: araçların yerel
  sunucusu yalnız panelin anahtarını taşıyan istekleri yanıtlar; yerel bir hesap orada araçların
  hiçbir PHP'si çalışmadan 403 alır. O zamana dek ve bu değişiklikten önce o, barındırılan bir sitenin
  programı dahil her yerel hesap için `127.0.0.1:8306` üzerinde ulaşılabilirdi (erişim tablosu,
  aşağıda "Bir sitenin kendi sunucusunda ulaşabildikleri", bir sitenin hesabını orada her durumda
  reddeder). Canlı bir araç
  oturumunun çerezi olmadan (o artık panelden çıkmaz) böyle bir program alpha.152'de sahip olduğundan
  fazlasına sahip değildir: araçların giriş sayfaları, paketlerin kendi dosyaları ve onların araçların
  kendi hesaplarıyla çalışan PHP'si; yalnız zaten elinde olan veritabanı bilgileriyle giriş yapar.
  phpMyAdmin'den yüklemeler araçların yerel web sunucusunun sınırıyla (C2 dilimine kadar nginx'in
  varsayılanı olan 1 MiB, o zamandan beri sunucunun sahibinin nginx'in http düzeyinde değer koymadığı
  yerde 8 MiB, koyduğu yerde sahibin kendi değeri; kapı kendi sınırını eklemez) ve araçların
  çalıştığı PHP ile sınırlı kalır. Kart büyük içe aktarmaları panelin kendi İçe aktar düğmesine
  gönderir; dilim C1'den beri kapı, o sunucunun bir belgeyi reddetmesine kendi sayfasıyla yanıt verir.
- Aynı sitenin başka bir kökenindeki bir sayfa kişiyi hâlâ üst düzey sayfa geçişiyle (bir bağlantı,
  bir formun GET isteği, açtığı bir pencere) açık bir aracın bir adresine gönderebilir; yanıtı
  okuyamaz ve böyle bir isteğin neyi değiştirebileceği araçların kendi belirteçlerine dayanır.
- Hiç `Sec-Fetch-*` başlığı göndermeyen bir tarayıcı (eski ya da alışılmadık bir tarayıcı) araçları
  yine kullanabilir: kapı getirme üst verisi olmayan bir isteği kabul eder; bu yüzden böyle bir
  tarayıcının başka bir kökenden gelen aynı site istekleri kendi isteklerinden ayırt edilmez ve 1 Aralık
  2026'dan beri araçların kapısında gönderdiği hiçbir şey panel oturumunun kullanımı sayılmaz (bir
  sayfa geçişini kişinin kendisininki olarak işaretleyemez, etkinlik bildirimi de `Sec-Fetch-Site:
  same-origin` ister): bir araçta çalışırken boşta kalma süresinden sonra çıkarılır.
- Geçişler ve araç oturumları yalnız bellekte yaşar: panel yeniden başlayınca biterler ve kişi
  aracı yeniden açar.

## Boşta kalma ayarı açık bir araç penceresine karşı da işler; kapı ne olduğunu söyler (1 Aralık 2026)

**Boşta kalma.** Bir aracı kullanmak paneli kullanmak sayılır: aracın penceresinde bir tıklama, tuş ya
da kaydırma panel girişinizi, dakikada en çok bir kez, açık tutar. Kendiliğinden yenilenen ya da
denetleyen bir araç sayfası tutmaz; açık bırakılan araç penceresi panelin boşta kalma süresiyle kapanır.

Ayrıntısı (`cmd/panel/dbtool_activity.go`, `dbtool_activity.js`):

- Bir aracın gönderdiği hiçbir istek, yöntemi ne olursa olsun, kendi başına kullanım sayılmaz
  (phpMyAdmin her sayfadan sonra, oturumu canlı tutmak için ve otomatik yenilemede kendiliğinden
  `POST` istekleri gönderir). Araçların kapısında kullanım yalnız kişinin başlattığı bir sayfa geçişi
  (`Sec-Fetch-Mode: navigate` ile `Sec-Fetch-User: ?1`, bir pencerede ya da çerçevede) ve kapının
  kendi etkinlik bildirimi `POST /.celikpanel/activity`'dir. Bir kullanım, panel oturumunun ve araç
  oturumunun son kullanımını yalnız isteğin bütün denetimleri geçtikten sonra ilerletir; reddedilen
  bir istek hiçbir şey yazmaz.
- Bildirimi kapının kendi küçük betiği `/.celikpanel/activity.js`, kişinin bir araç sayfasındaki kendi
  işaretçi, tuş, tekerlek ya da dokunma olayından sonra (bir sayfa betiğinin ürettiği olay sayılmaz),
  panelin kendi sayfalarında olduğu gibi dakikada en çok bir kez gönderir. 409'dan (araç kaldırılıyor
  ya da kurulu değil: kapı onun bütün pencerelerini kapatmıştır) sonra o sayfa bir daha bildirim
  göndermez. 401 ya da 403'ten sonra, 204'ten sonraki gibi tam bir dakika bekler; böylece araç oturumu
  geri gelen bir sayfa kendiliğinden yeniden sayılır, oturumu gitmiş bir sayfa ise dakikada en çok bir
  reddedilen bildirim gönderir. 401, pencerenin girişinin bittiği (araç oturumunun 24 saati ya da boşta
  kalma süresi doldu, panelin giriş çerezi gelmedi, panel girişinin kendisi bitti: araç oturumu da
  onunla biter) ya da iki panel giriş çerezinin (ya da iki "Farklı giriş yap" çerezinin) geldiği
  anlamına gelir; ikincisi hiçbir şeyi bitirmez. 403 şunlardan biri demektir: bildirim araçların kendi
  kökeninden geldiğini söylemedi; araç çerezi gelmedi ya da zaten bitmiş bir araç oturumunu
  adlandırıyor; iki araç çerezi geldi; istek, araç oturumunun açıldığı istemci adresinden başka bir
  adresten geliyor (IPv4 ile IPv6 arasında gidip gelen ya da ağ değiştiren bir tarayıcı); araç çerezi
  başka bir girişe ait (kapı onu siler); panel girişi artık başka bir hesabı adlandırıyor (araç
  oturumu biter); ya da panelin kendi kabulü reddetti: lisans yok, hesap ya da aboneliği askıya
  alınmış, bir ekip üyesinin kapsamı, panelin adres listesi ya da o kabulün başka bir reddi. İki araç
  çerezi, başka bir adres, araçların kökenini taşımayan bir bildirim ve panel kabulünün retleri araç
  oturumunu canlı bırakır; neden ortadan kalkınca oturum yeniden kullanılabilir. Başka bir nedenle
  başarısız olan bir bildirim (ağ yok, 204, 401, 403 ya da 409'dan başka bir yanıt) o dakikayı
  başlatmaz, bu yüzden bir sonraki olay on saniye sonra yeniden bildirebilir. Aracın sayfasına hiçbir
  zaman hata fırlatmaz ve onun hiçbir şeyine dokunmaz.
  Kapı onu araçların sayfalarına tek bir sabit etiket olarak, bir belge, çerçeve ya da iç çerçeve
  isteğine verilen, kodlanmamış 200 `text/html` yanıtının ilk `</head>` etiketinden önce ekler; böyle
  belgeleri araçtan `Accept-Encoding: identity` ile ister. O yeri belgenin kendi baytları üzerinde,
  HTML standardının belirteç ayırıcısının okuduğu gibi bulur (yorumlar, kaçışlı durumlarıyla
  betikler, stiller, başlıklar ve benzerleri, öznitelik değerleri) ve emin olmadığı yere hiçbir şey
  eklemez. Belgenin yalnız ilk 256 KiB'ını okur (phpMyAdmin sayfalarının başlık bölümü yaklaşık
  10 KiB'tır) ve kalanını dokunmadan akıtır; aynı anda en çok 32 belge, bunların da en çok 4'ü bir
  istemci adresinden (böylece belge açıp okumayan bir istemci yalnız kendi payını tutar). Panele
  ortak bir adresten ulaşan kişiler bu dördü paylaşır; bir IPv6 istemcisi /64'üyle sayılır. Yanıtlarını
  okumayan bir istemci yerlerini yazma başarısız olana dek tutar; bu yüzden her biri kendi meşru araç
  oturumuna sahip birkaç böyle adres bir süre bütün yerleri yine alabilir ve sayfalar o zaman etiketsiz
  geçer (o pencere daha az sayılır, hiçbir zaman daha çok değil). O yeri
  bulmak, belge ne olursa olsun, okunan baytların en çok birkaç katına mal olur. Bir indirme (satır içi
  olmayan bir `Content-Disposition`) etiket almaz. Başka her yanıt bayt bayt aynen geçer. Araçların kendi kuralları aynı kökenden gelen dosyanın çalışmasına izin verir
  (phpMyAdmin 5.2.1 ve 5.2.2: `script-src 'self' 'unsafe-inline' 'unsafe-eval'`; phpPgAdmin 7.14.7
  hiç göndermez; kapının kendi `default-src 'self' ...` kuralı).
- İki yol da yalnız 1924 numaralı portta vardır ve onlara bir araç değil kapı yanıt verir. Betik
  hiçbir gizli bilgi taşımaz, hiçbir çerez okumaz ve herkes için aynıdır (bu yüzden bir araç
  oturumunun var olup olmadığını hiç söylemez); yalnız panelin ana makine adı altında yanıt verir ve
  başka bir siteye hiç vermez. Bildirim, araçların kendi kökeninden geldiğini söylemelidir
  (`Sec-Fetch-Site: same-origin`, gönderilmiş olarak), bir araç isteğiyle aynı kabulden geçer (o
  oturumun tek bir araç çerezi ve tek bir panel çerezi, istemci adresi, panel oturumunun bütün kabulü),
  araç oturumu başına dakikada 10 ile sınırlıdır ve gövdesiz 204 ile yanıtlanır. Sınıra ancak araç
  oturumu, istemci adresi ve kendi panel çerezi eşleştikten sonra bakılır; bu yüzden reddedilen bir
  bildirim kimsenin sınırını harcamaz.
- Boşta kalma süresinden uzun yalnız gözleriyle okuyan kişi, panelin kendi sayfalarında olduğu gibi
  çıkarılır.

Bir araç sayfasındaki bir betiğin (bir araçtaki açık) hâlâ yapabileceği: bildirimi kendisi göndermek
ve böylece o pencere açık kaldıkça kendi kişisinin panel ve araç oturumlarını canlı tutmak; o kişi
olarak araçta zaten iş yapabilir. Gerçek bir kullanıcı hareketi olmadan kullanıcı işaretli bir sayfa
geçişi yapamaz. Panelin ana makine adındaki bir web sitesi bir tarayıcıya bildirimi göndertemez
(onun istekleri same-site'tır, bildirim same-origin ister); iki çerezle ve kişinin kendi ağ
adresinden, onu bir sunucudan gönderip o oturumları canlı tutabilir, tıpkı oradan açık araca
ulaşabildiği gibi (araçların kapısından kalan, yukarıda).

**Pencere tek nedeni söyler** (`dbtool_ended.go`; önceden "kullanılmadı, panel yeniden başladı ya da
başka bir girişe ait" diye üçünü birden söylüyordu). Bir araç oturumunu bitiren her yer nedenini
kaydeder: kişi çıkış yaptı, "Farklı giriş yap" (operatörün kendi pencereleri), "Hesabıma dön"
(bırakılan hesabın içinde açılan pencereler), boşta kalma (boşta kalma ayarının dakikalarıyla), en
uzun süredir kullanılmayanı dışarı iten daha yeni bir pencere, aracın kaldırılması ya da artık kurulu
olmaması, pencerenin panelin giriş çerezi olmadan gelen bir isteği (araç oturumu biter; pencere kişinin
çıkış yaptığını değil, çerezin gelmediğini söyler), panel girişinin başka bir nedenle bitmesi (parola
ya da iki adımlı giriş değişikliği, iptal, 24 saatlik son). Yeniden başlama bellekte hatırlanamaz; bu
yüzden araç çerezi, onu veren panel sürecinin gizli olmayan bir adıyla başlar. Kayıt en çok 2000
nedeni 24 saat tutar, bütün çerezin özetiyle okunur ve yalnız araç oturumunun bağlandığı istemci
adresinden gelen bir isteğe söylenir (kayıt o adresin yalnız özetini tutar); böylece nedeni yalnız
çerezin oradaki sahibi öğrenir. Yerleştirilmiş, uydurulmuş ya da başkasına ait bir çerez, başka bir
panel sürecini adlandırıyorsa (uydurulmuş olsun olmasın) "panel yeniden başlatıldı", o oturumun kendi
adresinden gönderilen başka bir girişin canlı araç çereziyse "başka bir giriş", aksi hâlde
"bilinmiyor" görür; bitmiş bir oturumun başka bir adresten gönderilen çerezi de "bilinmiyor" görür.
Başka her adresten gelen canlı bir araç çerezine - tek başına ya da panel çereziyle, bir araç için ya
da etkinlik bildirimi için - yalnız adresin onun açıldığı adres olmadığı söylenir: kapı adresi ana
makine adından hemen sonra, oturumun aracından, ömründen ve boşta kalma süresinden önce denetler; bu
yüzden böyle bir istek bunların hiçbirini öğrenmez, hiçbir oturumu bitirmez, hiçbir saati ilerletmez ve
hiçbir kayıt yazmaz.

**Kaldırılan bir araç** (`dbtool_removal.go`). Agent'ın kaldırma çağrısı başladığı andan o çağrı
bitene kadar - Bileşenler sayfasının Kaldır'ı, başka bir bileşenle birlikte kaldırma (PostgreSQL
phpPgAdmin'i de götürür), güvenlik acil durumunun kaldırması; panelin bir bileşeni kaldırdığı yalnız
bunlardır - pencereleri kapının sayfasını gösterir (409), geçiş üretilmez ve hiçbiri kullanılmaz;
kaldırılınca kapı bunu hemen bilir, başarısız bir kaldırma aracın yeniden açılmasına izin verir.
İşaret, kabul edilmiş değişikliğin içinde, çağrıdan hemen önce konur: ondan önce reddedilen bir
kaldırma (başka bir değişiklik sürüyor, sunucu meşgul) hiçbir pencereye dokunmaz; beklemeyi bırakan
bir istek, Agent hâlâ kaldırıyor olabilirken işareti kaldırmaz.

**Araçların aldığından büyük bir dosya** (`dbtool_upload.go`). Kapı kendi sınırını koymaz: bir isteğin
gövdesini araçların yerel web sunucusuna akıtır; o sunucunun sınırı, önceden olduğu gibi,
nginx'inkidir (varsayılanı 1 MiB ya da sunucunun sahibinin nginx'in http düzeyinde koyduğu daha büyük
bir değer). O sunucu bir gövdeyi fazla büyük diye reddederse, bir belge isteği (bir içe aktarma formu)
hiçbir şeyin içe aktarılmadığını ya da değişmediğini söyleyen ve panelin kendi İçe aktar düğmesini
gösteren kapının kendi sayfasını (413) alır; bir betiğin isteği aracın kendi yanıtını alır, böylece araç
kendi hatasını gösterebilir. Tarayıcının tamamlanmadan durdurduğu bir yükleme "araçların web sunucusu
yanıt vermedi" yerine kendi sayfasını alır.

**Açılıştan sonraki ilk dakikalar.** 1924'ü CelikPanel'in güvenlik duvarından içeri alan adım bitmemiş
ve duvar onu henüz içeri almıyorken (dakikada en çok bir kez okunur) her rolün araç durumu `opening`
der: müşterinin ya da bayinin kartı o zaman panelin portu birkaç dakika içinde kendiliğinden açtığını
söyler. Adım portu içeri almadan bittikten sonra durum `not_let_in` der ve onların kartı, yöneticinin
portu Şu anki sorunlar'dan içeri aldığını söyler; yöneticinin kendi güvenlik duvarı satırı değişmez.
Adım, önceden olduğu gibi beş dakika sonra yeniden dener ve üç dakikalık ilk beklemesi kalır: bir
deneme Agent'ı okurken panelin sunucu değişikliği kilidini tutar ve o anda başlatılan bir yönetici
kurulumuna ya da kaldırmasına başka bir işlemin sürdüğü söylenir; bu yüzden denemeler seyrek kalır.

**Bir tarayıcıda aynı anda tek araç** kalır: tarayıcı tek bir araç çerezi tutar, bu yüzden bir aracı
açmak ötekinin penceresini kapatır (bu, bir araçtaki açığın öteki aracın açık girişini kullanmasını da
önler). Kart bunu Aç düğmelerinin yanında söyler, kapının sayfası ne olduğunu söyler.

**phpPgAdmin'in veritabanı listesi.** phpPgAdmin her veritabanı kullanıcısına sunucudaki bütün
veritabanlarının adını ve sahibini gösterir, çünkü PostgreSQL bu listeyi her kullanıcıya gösterir;
phpPgAdmin'de gizlemek hiçbir şeyi gizlemez. Bir kullanıcı yalnız bağlanabildiği veritabanlarının
boyutunu görür ve yalnız onları açabilir.

**Yazılanlar.** Yeni bir şey yok: şema adımı yok, ayar satırı yok. `sessions.last_seen_at` yalnız
yukarıdaki iki kullanım türü için. Neden kaydı, kaldırma işareti ve sınırlar panelin belleğinde yaşar.

**Kalanlar.** Hiç getirme üst verisi göndermeyen bir tarayıcı bir araçta çalışırken bile boşta kalma
süresinden sonra çıkarılır (yukarıda). Bir araç sayfası şu durumlarda betiği almaz ve o pencere daha az
sayılır, hiçbir zaman daha çok değil: başlık bölümü ilk 256 KiB içinde bitmiyorsa, kapı başlık
bölümünün nerede bittiğinden emin değilse (bir betiğin çift kaçışlı durumu, svg ya da math,
plaintext, başlık bölümü bitmeden bir select, frameset ya da template, açık bırakılmış bir öğe), aynı
anda 32 belge ya da aynı istemci adresinden 4 belge okunuyorsa (panele o adresten ulaşan herkesçe
paylaşılır; bir IPv6 istemcisi /64'üyle sayılır; yanıtlarını okumayan bir istemci yerlerini yazma
başarısız olana dek tutar, bu yüzden kendi araç oturumları olan birkaç böyle adres bir süre bütün
yerleri alabilir), yanıt bir indirmeyse (satır içi olmayan
bir `Content-Disposition`) ve yanıt kodlanmışsa ya da HTML değilse; sayfanın kendisi o zaman bayt bayt
gelir. Bildirimi 409 alan (araç kaldırılıyor ya da kurulu değil) bir sayfa bir daha bildirim
göndermez; 401 ya da 403'ten sonra en erken bir dakika sonra yeniden bildirir, böylece araç oturumu
geri gelen bir pencere kendiliğinden yeniden sayılır. Araçların yerel sunucusu, gövde sınırı (nginx'in) ve
60 saniyelik sınırı Agent'ın dilimine kadar değişmez.

## Veritabanı araçlarının yerel sunucusu yalnız paneli yanıtlar (güvenlik kulvarı A2, dilim C2, 1 Aralık 2026)

Bu dilime kadar araçların `127.0.0.1:8306` üzerindeki yerel nginx sunucusu
sunucunun her hesabını yanıtlıyordu: barındırılan bir sitenin programı, bir
PHP sitesi ya da zamanlanmış bir görev, önünde panel girişi, lisans, askı ya
da sınır olmadan phpMyAdmin'in ve phpPgAdmin'in giriş sayfalarına
ulaşıyordu. Artık:

- **Yalnız panelin tuttuğu bir anahtar.** Ajan onu üretir (32 rastgele
  bayt) ve `/etc/celikpanel/dbtools-upstream.key` dosyasına yazar; kip
  0640, sahip root, grup `celikpanel`: root ve panel okur, hiçbir site
  hesabı okuyamaz. Bir anahtar yalnız kendisi için yazıldığı anahtarlı
  biçim kadar yaşar: anahtar istemeyen bir dosya (önceki bir biçim ya da
  hiç dosya olmaması) anahtarlı biçime her geçtiğinde yeni bir anahtar
  üretilir; yan kapılar adımı nginx anahtarlı biçimi yükledikten sonra
  önceki bir biçimi geri koyduğunda da yeniden üretilir; yalnız yeniden
  yazılan anahtarlı bir biçim (bir araç kurulur, kaldırılır ya da taşınır)
  anahtarını korur. Orada olup tam böyle olmayan (başka kip, sahip ya da grup,
  boş, anahtar değil) bir anahtar dosyası asla kullanılmaz ve kendiliğinden
  değiştirilmez; Şu anki sorunlar sunucu sahibine onu silmesini söyler,
  Tekrar dene yenisini üretir.
- **Araçların sunucusu önce onu ister.** Yan kapılar adımı bir panel
  başlangıcından sonra (üç dakika sonra, sunucu sakinken, güncelleme içinde
  asla) çalıştıktan sonra CelikPanel'in
  `/etc/nginx/conf.d/celikpanel-dbtools.conf` biçimi yalnız root'un okuduğu
  (0600) ve `X-CelikPanel-Tools` başlığı anahtar olmayan her isteği 403 ile
  geri çeviren bir dosya olur. Önceki dosya 0644 olsa da 0600 ve root'un
  olarak yazılır (geçici dosyası da ilk baytından itibaren) ve her
  yazmadan sonra geri okunur: öyle olmayan bir dosya nginx onu okumadan
  geri konur. Araç dosyası olmayan bir sunucuya kurulan araç hemen
  anahtarlı biçimi alır (anahtar o zaman üretilir). Denetim, nginx'in konum
  aramadan önce çalıştırdığı, sunucu bloğunun kendi rewrite yönergesidir;
  bu yüzden onsuz hiçbir durağan dosyaya, PHP denetimine ya da araçların
  PHP'sine ulaşılmaz. Araçların PHP'si başlığı hiç almaz: isteği PHP'ye
  veren her konum o parametreyi boş yazar, nginx de o zaman başlığı
  göndermez. Anahtarlı biçimin her yanıtı, 403'ü de, `X-CelikPanel-Tools-Keyed`
  işaretini taşır.
- **Panelin kapısı onu yalnız sunucunun kendi nginx'ine gönderir.** Kapı
  `127.0.0.1:8306` adresine her yeni bağlantıdan hemen önce çekirdeğin
  dinleyen soketler tablosunu okur, hiçbir yanıtı saklamaz: oradaki
  dinleyici root'un olmalıdır (nginx dinleyen soketlerini root olarak
  açar). Bir istek ya böyle yeni bir bağlantıyla ya da önceki bir istekten
  açık kalmış, yapıldığında aynı biçimde denetlenmiş bir bağlantıyla gider
  (bir TCP bağlantısı öbür ucundaki programı değiştiremez). Başka bir
  hesabın dinleyicisi ya da okunamayan bir tablo kapının kendi sayfasını
  alır ve hiçbir şey gönderilmez: ne bağlantı, ne istek, ne çerez, ne
  giriş, ne anahtar; hiçbir şey dinlemiyorsa "araç yanıt vermiyor" sayfası
  gelir. Kapı anahtarı yalnız araçların sunucusu bir isteği ret metniyle
  geri çevirdikten sonra gönderir (anahtarı o zaman dosyasından okur,
  bellekte tutar ve bir sonraki retten sonra yeniden okur) ve yalnız
  anahtarlı her isteğin yanıtı işareti taşıdıkça; işaretsiz bir yanıt onu
  durdurur, yanıtlarını işaretleyip hiç geri çevirmeyen bir sunucu ise onu
  hiç almaz. Bir tarayıcının gönderdiği her `X-CelikPanel-*` başlığını (`-`
  yerine `_` ile olanı da) kaldırır ve dışarıya ondan, işaret de dahil,
  hiçbir şey gitmez. Anahtarla yanıtlayamadığı bir ret kapının kendi
  sayfasını alır: araçların sunucusu ile panel henüz anlaşmıyor, yönetici
  Şu anki sorunlar'ı okur. Ajanın araçları kendi denetimi önce anahtarsız
  sorar ve anahtarı yalnız ret metninden sonra gönderir; anahtarlı ya da
  anahtarsız her isteği aynı biçimde denetlenen yeni bir bağlantıyla gider
  ve hiçbir yönlendirmeyi izlemez. Anahtarlı biçim geri alındığında,
  kapının önceki biçimin ilk yanıtı gelmeden gönderdiği istekler (çoğunlukla
  bir tane) anahtarı yine o biçimin PHP'sine götürür: adımın kendi geri
  koymasından sonra o anahtar az önce değiştirilmiştir ve hiçbir şey açmaz;
  sunucu sahibi anahtarlı dosyayı anahtarı denetlemeyen bir dosyayla
  değiştirdiğinde ise o anahtar, artık hiçbir şeyin denetlemediği anahtar
  dosyasının anahtarıdır, ta ki bir sonraki anahtarlama yenisini üretene
  kadar.
- **Sunucu sahibinin dosyası sahibinin kalır.** CelikPanel'in kendi
  biçimlerinden biri olmayan bir araç dosyası, içinde ne olursa olsun,
  sunucu sahibinindir: CelikPanel onu asla yazmaz, onun için anahtar
  üretmez, anahtarını asla ona koymaz ve araçları kendi denetimi ona yalnız
  anahtarsız sorar. CelikPanel yalnız kendi yazdığı dosyayı anahtarlar.
  Şu anki sorunlar sunucu sahibine tek bir uyarı gösterir: dosya CelikPanel
  dışında değiştirildi; CelikPanel onu yönetmez ve anahtarını ona koymaz,
  bu yüzden sunucudaki diğer hesapların araçların yerel sunucusuna ulaşıp
  ulaşamayacağı o dosyanın belirlediği gibidir; o dosya panele izin verdiği
  sürece araçlar panelden açılmaya devam eder: anahtarsız ya da dosya hâlâ
  CelikPanel'in anahtarını CelikPanel'in kendi biçimi gibi istiyorsa o
  anahtarla. (Kapı anahtarı ret metninden sonra gönderir ve yanıtlar işareti
  taşıdıkça göndermeyi sürdürür; işaret yoksa bir sayfa yüklemesi anahtarla
  yeniden gönderilir, ama bir form kapının kendi sayfasını alır. Dosya
  sahibinken yeni bir anahtar üretilmez.) İki yol: dosyayı silmek ve
  her aracın PHP sürümünü Yönet penceresinde yeniden seçmek (CelikPanel o
  zaman yalnız paneli yanıtlayan kendi biçimini yazar), sonra Tekrar dene'ye
  basmak; ya da dosyayı olduğu gibi bırakmak. nginx yapılandırmasını başka
  bir dosyanın nedeniyle reddettiğinde hiçbir şey değişmez ve nginx'in ilk
  satırı aktarılır.
- **Güncel, yüklenmiş demektir.** CelikPanel'in güncel anahtarlı biçimindeki
  bir dosya yeniden yazılmaz ve yalnız araçların sunucusu anahtarsız bir
  isteği geri çeviriyorsa, yani nginx onu yüklemişse güncel sayılır (bir
  yazma ile onun yeniden yüklenmesi arasındaki bir çökmeden sonra nginx
  önceki, açık biçimi sunmayı sürdürürdü). Değilse nginx yapılandırması
  denetlenir (`nginx -t`), nginx bir kez kesintisiz yeniden yüklenir ve soru
  yeniden sorulur; yine geri çevirmeyen bir sunucu Şu anki sorunlar'da
  yalnız paneli yanıtlamıyor olarak gösterilir.
- **Yüklemeler ve süre.** Anahtarlı biçim phpMyAdmin'in 8 MiB'a kadar dosya
  almasına ve PHP'yi 300 saniye beklemesine izin verir; yalnız sunucu sahibi
  nginx'in http düzeyinde böyle bir değer koymadıysa (koyduysa o geçerli
  kalır; CelikPanel'in kesinlikle okuyamadığı bir yapılandırma dökümü değer
  konmuş sayılır, herhangi bir dosyasının metni o dosyanın diskteki içeriği
  olmayan bir döküm de; dökümün kendi dosya başlığı biçimindeki bir sahip
  yorumu tam bunu doğurur). PHP sürümünün `php.ini` dosyasıyla gelen PHP sınırları
  değiştirilmez. Bu iki satırı yalnız yan kapılar adımı yazar: araç dosyası
  yokken yazılan anahtarlı bir biçim (o sırada hiç aracı olmayan bir
  sunucuya kurulan bir araç ya da dosya silindikten sonra PHP sürümü
  seçilen bir araç) adım bir sonraki panel başlangıcında (ya da Şu anki
  sorunlar'da bir satırı gösteriliyorsa onun Tekrar dene düğmesiyle)
  yeniden çalışana kadar ikisini de taşımaz; o zamana kadar nginx'in kendi
  varsayılanları (1 MiB, 60 saniye) geçerlidir ve daha büyük bir dosya
  kapının kendi sayfasını alır. Kurma, kaldırma ve taşıma anahtarlı bir
  biçimin taşıdığı satırları korur.

Yerel bir hesabın hâlâ yapabildiği: `127.0.0.1:8306` adresine sormak ve
araçların hiçbir PHP'si çalışmadan 403 almak; nginx başlığı anahtarla, önce
uzunluklarını karşılaştırdıktan sonra C kütüphanesinin bir seferde çok bayt
karşılaştıran dize karşılaştırmasıyla tümüyle karşılaştırır, bu yüzden
süresi yerel adres üzerinden işe yarar hiçbir şey söylemez; anahtarı (256
bit) tahmin etmek de uygulanabilir değildir. Anahtar yalnız root'un ve
panelin okuduğu iki dosyadadır; hiçbir günlükte, Şu anki sorunlar
satırında, Ajanın yanıtında ya da sayfada geçmez; nginx'in kendi yapılandırma
dökümü (`nginx -T`) root ister. nginx'in işçi hesabının bir süreci, çekirdek
izin verdiğinde onu bir işçinin belleğinden okuyabilir; her işçinin tuttuğu
TLS anahtarlarını okuyabileceği gibi; yan kapılar adımı dağıtımın o hesapla
çalışan kendi PHP havuzunu hiçbir şey kullanmıyorsa kapatır. Panelin kendi
portu `/dbtool/` isteğini yalnız Veritabanları sayfasına yönlendirir; web
postasının yerel sunucusu araçları sunmaz. nginx durursa herhangi bir hesap
onun yerine yine 8306'yı dinleyebilir, ama panelden ya da Ajandan hiçbir şey
almaz: her yeni bağlantı yapılmadan hemen önce denetlenir ve root'un olmayan
bir dinleyiciye hiçbir bağlantı yapılmaz; nginx durduğunda açık olan bir
bağlantı nginx'indir ve onunla birlikte kapanır (ilk düzeltme turundan önce
böyle bir dinleyici kapının isteklerini açık pencerelerin araç çerezleriyle
alırdı; ikinciden önce nginx durduktan sonraki bir saniyeye kadar). Geriye
kalan, çekirdeğin tablosunun okunduğu an ile bağlantının yapıldığı an
arasıdır; o arada nginx'in durması ve öbür programın portu alması
gerekir. Bu dilimin kapatmadığı daha eski bir kalıntı: nginx durmuşken
sunucudaki başka bir hesap araçların yerel portunu alabilir ve nginx o
program durdurulana kadar başlayamaz (panelin, sunucunun kendisinin olmayan
bir dinleyici için gösterdiği sayfa ve Ajanın denetimi portu adlandırır).
Bu dilimin kapatmadığı daha eski başka
bir açık: araçların PHP-FPM soketleri web sunucusunun hesabınındır (kip
0660, `cmd/agent/php_tool_pool.go` içindeki `listen.owner` ve
`listen.group`); bu yüzden o hesapla çalışan bir süreç, nginx'i ve anahtar
denetimini aşarak araçların PHP'siyle doğrudan FastCGI konuşabilir. Yan
kapılar adımı dağıtımın o hesapla çalışan kendi PHP havuzunu hiçbir şey
kullanmıyorsa kapatır; bir şey kullandığı için açık kaldığı yerde orada
çalışan PHP bunu yapabilir. Sunucu sahibinin kendi eliyle doğan bir kalıntı:
kapı araçların sunucusunun ret metnine anahtarla karşılık verir, bu yüzden
CelikPanel'in ret metnini kendi araç dosyasına yazan bir sahibe kapı
anahtarı gönderir; CelikPanel o dosyanın anahtarla ne yaptığını denetlemez.

Geri dönüş: alt adımdan önce geri dönen bir güncelleme bu dilimden hiçbir şey
bırakmaz. Alt adımdan sonra önceki sürüm yeniden çalışırsa kapısı anahtar
göndermez ve araçlar 403 verir; Ajanı anahtarlı dosyayı CelikPanel dışında
değiştirilmiş okur ve araçların kurulmasını, kaldırılmasını ve taşınmasını
kendi sözleriyle reddeder; her başlangıçta, kendisine yanıt vermeyen
araçları denerken kendi hesabında çalışan her araç için nginx'i bir kez kesintisiz
yeniden yükler (bu sürüm dosyanın her yazılışında bir kez yükler). Tek eylem:
`/etc/nginx/conf.d/celikpanel-dbtools.conf` silinir, sonra aracın PHP sürümü
Yönet penceresinde yeniden seçilir. CelikPanel'i kaldırmak CelikPanel'den
hiçbir şeye ihtiyaç duymayan bir dosya bırakır: nginx başlar ve yerel adreste
403 verir.

## Bir sitenin hesabı ile bir PostgreSQL kullanıcısı aynı adı taşımaz (güvenlik dilimi R4a, 3 Aralık 2026)

**Açık.** Debian ve Ubuntu'da her PostgreSQL kümesinin `pg_hba.conf`
dosyası yerel soket bağlantılarına `peer` kuralını verir (`local all all
peer`, `pg_createcluster`'ın varsayılanı; laboratuvar iki sistemde de
okudu): X adlı bir sistem hesabı soket üzerinden X adlı PostgreSQL
kullanıcısı olarak parolasız girer. Bir sitenin hesabı, alan adının `.` ve
`-` yerine `_` konmuş ve 32 karakterde kesilmiş hâlidir; bir alan adının
bilinen bir üst düzey adı olması gerekmez. CelikPanel PostgreSQL
kullanıcılarını `<ad olarak alan adı>_<veritabanı>_user` (veritabanıyla
yapılan kullanıcı), `<veritabanı>_<ad>` (eklenen kullanıcı) ve
`s<abonelik>_<ad>` (hesap düzeyi kullanıcı) diye adlandırır. Bu yüzden bir
müşteri `shop-com-main.user` ekleyebiliyordu; site hesabı
`shop_com_main_user`, başka bir müşterinin `shop.com` alan adının `main`
veritabanının kullanıcısıdır: sitenin PHP'si, zamanlanmış görevleri ya da
SFTP kabuğu `psql -U shop_com_main_user shop_com_main` çalıştırıp o
veritabanını okuyup değiştirebiliyordu. `shop-com-main.rw` eklenen `rw`
kullanıcısına, `s5.app` 5 numaralı aboneliğin hesap düzeyi kullanıcısına,
32 karakterde kesilen bir alan adı da onunla aynı biçimde başlayan 32
karakterlik herhangi bir role ulaşıyordu (`cmd/panel/pg_peer_names_test.go`
bunları ürünün kendi adlandırma işlevlerinden kurar). Tek ad kuralı bunları
durdurmuyordu: adlar alt alan adı değil, tire kullanır. MariaDB etkilenmez:
soketle girişi yalnız `root` ve `mysql` içindir (laboratuvar, iki sistem);
diğer her kullanıcı parolasını ister.

**Hiçbir şey yazılmadan reddedilenler** (panel denetler, Ajan yeniden
denetler; `cmd/panel/pg_peer_names.go`, `cmd/agent/pg_role_names.go`):

- **Hesabı bir PostgreSQL kullanıcısının adı olan yeni site** - yöneticinin,
  bir bayinin ya da müşterinin eklediği bir alan adı ya da bir içe aktarma -
  hesap, CelikPanel'in bu sunucudaki bir PostgreSQL'de kaydettiği bir
  kullanıcının ya da bu sunucudaki herhangi bir kümenin bir rolünün adıysa:
  çalışan küme sorulur, durmuş küme kendi dosyalarından okunur, sunucu
  sahibinin elle yaptığı bir rol de buna dahildir. Müşteri ya da bayi tek ad
  kuralının, başka hesaplar hakkında hiçbir şey söylemeyen yanıtını okur
  ("{name} buraya eklenemez: bu ad, üstündeki ya da altındaki bir ad bu
  sunucuda zaten kullanılıyor ya da sunucuya ayrılmış. ..."); yönetici
  nedenini, kullanıcının nerede olduğunu (küme; CelikPanel'in kaydettiği
  bir kullanıcı için "PostgreSQL, port N" ve ait olduğu alan adı) ve tek
  bir eylemi okur: "Hiçbir şey değiştirilmedi. Site için başka bir ad
  seçin." Hiçbir ret kimseye bir veritabanı kullanıcısını kaldırmasını
  söylemez. PostgreSQL kurulu ama kullanıcıları okunamıyorsa (Ajan yanıt
  vermez ya da bir küme ne yanıt verir ne de dosyalarından okunabilir) site
  bu nedenle reddedilir: müşteri "{name} şu an eklenemiyor: CelikPanel bu
  adı sunucunun veritabanı kullanıcılarıyla karşılaştıramadı. Hiçbir şey
  değiştirilmedi. Birkaç dakika sonra yeniden deneyin; sürerse sunucunun
  yöneticisine başvurun." okur; yönetici hangi küme olduğunu, nedenini ve
  iki çıkış yolunu okur: "Geçici bir aksaklıksa birkaç dakika sonra yeniden
  deneyin. Değilse bunu sunucunun yöneticisi yapar: o PostgreSQL'i başlatın
  (Bileşenler) ya da artık kullanılmayan bir kümeyse PostgreSQL kümeleri
  altında Arşivle ve kaldır ile kaldırın; sonra siteyi yeniden ekleyin."
  PostgreSQL olmayan bir sunucuda çakışacak kullanıcı yoktur. Yalnız DNS
  için eklenen bir alan adı da, hesap adları kuralının zaten yaptığı gibi,
  aynı biçimde reddedilir.
- **Sistem hesabı adında yeni PostgreSQL kullanıcısı** - bu sunucudaki bir
  PostgreSQL'de veritabanıyla yapılan kullanıcı, eklenen kullanıcı, hesap
  düzeyi kullanıcı ya da bir kopyanın kullanıcısı - adı sunucunun herhangi
  bir hesabının ya da bir sitenin hesabının adıysa. Müşteri "{name} adı bu
  sunucuda bir veritabanı kullanıcısına verilemez. Başka bir ad seçin;
  hiçbir şey değiştirilmedi." okur; yönetici bunun bir sistem hesabının adı
  olduğunu ve neden reddedildiğini okur. Sunucunun hesapları okunamıyorsa
  Ajan da reddeder ve bunu söyler.
- **Hesabı CelikPanel'in kendi PostgreSQL hesabının adı olacak site**
  (`celikpanel_admin`, `celikpanel.admin` alan adının hesabı), PostgreSQL
  kurulu olsun ya da olmasın. O hesap PostgreSQL kurulduğunda, yani siteden
  sonra da oluşturulabilir ve her müşterinin veritabanı kullanıcılarını
  oluşturup değiştirebilir. Panel de Ajan da bu adı, sunucunun hesapları ve
  PostgreSQL'in rolleri okunmadan ve hiçbir şey oluşturulmadan önce
  reddeder. Bu, CelikPanel'in PostgreSQL'de oluşturduğu ve bir
  sitenin hesabının eşit olabileceği tek sabit rol adıdır; CelikPanel'in
  orada oluşturduğu diğer her rolün adını bir kişi verir ya da ad bir alan
  adından veya veritabanından gelir ve var olan rollerle karşılaştırılır.
  Müşteri ya da bayi tek ad kuralının yanıtını okur; yönetici şunu okur:
  "{name} sitesi celikpanel_admin sistem hesabıyla çalışırdı; bu ad
  CelikPanel’in kendi PostgreSQL hesabına ayrılmıştır: PostgreSQL sitenin
  yerel soket üzerinden o hesap olarak parolasız girmesine izin verirdi.
  Hiçbir şey değiştirilmedi. Site için başka bir ad seçin."
- **Bu adda bir sistem hesabı varken CelikPanel'in kendi PostgreSQL
  hesabı.** Ad ayrılmadan önce eklenmiş bu adda bir site ya da sunucuda
  oluşturulmuş bu adda bir sistem hesabı olduğu gibi kalır; o var oldukça
  CelikPanel ne kendi PostgreSQL hesabını oluşturur ne de ona yeni bir
  parola verir (Ajan, hiçbir şey göndermeden önce adı yeni bir sitenin
  hesabıyla aynı kilit altında arar). Barındırılan veritabanları ve siteler
  çalışmayı sürdürür; yalnız panelin o PostgreSQL'i yönetmesi (panelden
  veritabanı ve kullanıcı eklemek) bekler. Yönetici nedenini o PostgreSQL'in
  hesap kartında ve "CelikPanel’in hesabını aç"a bastığında okur: hesabın
  hangi sitenin olduğu, sonra "{domain} sitesinin yedeğini alın, siteyi
  kaldırın ve başka bir adla yeniden ekleyin." ve "Sonra “CelikPanel’in
  hesabını aç”a basın." Hiçbir siteye ait olmayan bir sistem hesabını
  sunucunun sahibi sunucuda kaldırır ya da ona başka bir ad verir.
  Panel kendiliğinden yalnız az önce oluşturduğu bir PostgreSQL kaydı için,
  kayıt başına bir kez sorar ve nedeni günlüğe yazar; hiçbir döngü yeniden
  sormaz. CelikPanel'in hesabı ve böyle bir site ikisi de zaten varsa hiçbir
  şey oluşturulmaz ya da değiştirilmez; saatlik denetim bu çifti listeler.
  Bir veritabanının bu sunucudaki başka bir PostgreSQL kümesine taşınması
  da böyle bir çifti yaymaz: orada bu sunucudaki herhangi bir sistem
  hesabıyla aynı adı taşıyan bir veritabanı kullanıcısı oluşturacak taşıma
  reddedilir (Ajan adları aynı kilit altında, rol tanımları okunmadan önce
  arar), hiçbir şey oluşturulmaz ya da kopyalanmaz, kaynak değişmez ve
  yönetici hangi veritabanı kullanıcıları olduğunu, nedenini, önce çiftin
  çözüleceğini (Şu anki sorunlar onu listeliyorsa satırı nasıl yapılacağını
  söyler) ve veritabanının sonra yeniden taşınacağını okur.
- **Denetim ile yazma arasında** hiçbir ad öbür tarafça alınamaz. Ajanda
  tek bir kilit yeni siteyi, veritabanıyla yapılan kullanıcıyı, eklenen
  kullanıcıyı, CelikPanel'in kendi hesabını ve bir veritabanı taşımasının
  başka bir kümede yaptığı kullanıcıları kapsar. Hesap düzeyi kullanıcıları Ajan değil, panel kendi
  motor hesabıyla yapar; onlar için panel o anda oluşturulan adların bir
  listesini tutar: yeni bir site (eklenen bir alan adı ya da bir içe
  aktarma) hesabının adını, çağıranın o aboneliğe alan adı ekleme hakkı
  denetlendikten sonra ve kendi denetiminden önce listeye koyar ve oluşturma
  bittiğinde, site oluşsa da oluşmasa da çıkarır; bu sunucudaki bir
  PostgreSQL'de yeni bir hesap düzeyi kullanıcı adını denetiminden önce
  koyar ve kullanıcı oluşturulduğunda ya da reddedildiğinde çıkarır. Ad öbür
  taraftaysa yanıt "ad alınmış" değil, "biraz sonra yeniden deneyin"dir:
  müşteri "{name} şu an eklenemiyor: adı şu anda denetlenemedi. Hiçbir şey
  değiştirilmedi. Biraz sonra yeniden deneyin; sürerse sunucunun
  yöneticisine başvurun." ya da "{name} adı şu anda bir veritabanı
  kullanıcısı için denetlenemedi. Hiçbir şey değiştirilmedi. Biraz sonra
  yeniden deneyin." okur; yönetici hangi adın oluşturulduğunu okur.

**Var olan kurulumlarda gösterilen.** Şu anki sorunlar, panelin
başlangıcında ve her saat (yapılamayan bir okumadan beş dakika sonra) salt
okunur olarak, hesabı bu sunucudaki herhangi bir kümede giriş yapabilen bir
PostgreSQL rolünün adı olan her site için yöneticiye bir satır gösterir;
o adın her kaydı sitenin kendi aboneliğine aitse göstermez (orada hiçbir
sınır aşılmaz). Üç tür vardır:

- **Başka bir aboneliğin PostgreSQL kullanıcısı** (kritik): sitenin
  programları o kullanıcının veritabanlarını okuyup değiştirebilir.
  İkisinden hangisinin kalkacağına sunucunun yöneticisi karar verir;
  genellikle sonra oluşturulan kalkar: ya site (yedeğini alın, kaldırın,
  başka bir adla yeniden ekleyin) ya da veritabanı kullanıcısı (onu tutan
  alan adının Veritabanları sayfasında o veritabanına başka bir kullanıcı
  ekleyin, uygulamayı yeni kullanıcıya geçirin, sonra eski kullanıcıyı
  kaldırın; bir uygulamanın hâlâ girdiği veritabanı kullanıcısı asla
  kaldırılmaz). Bağlantı Veritabanları'nı açar.
- **CelikPanel'in kendi PostgreSQL hesabı** (kritik): bu hesap veritabanı
  kullanıcıları oluşturup değiştirebilir; bu yüzden kalkması gereken
  sitedir (yedek, kaldırma, başka bir adla yeniden ekleme). Bağlantı, sitenin
  kaldırıldığı Alan adları'nı açar.
- **CelikPanel'in bu sunucunun kendi PostgreSQL'inde kaydı olmayan bir
  rol** (uyarı): sunucuda oluşturulmuş, daha önceki bir kaldırmadan kalmış
  ya da CelikPanel'e bu sunucunun başka bir adresiyle kaydedilmiş bir
  PostgreSQL'e ait olabilir; satır, bir şey kaldırmadan önce hangisi
  olduğunun öğrenilmesini ve bir uygulamanın hâlâ girdiği veritabanı
  kullanıcısının asla önce kaldırılmadığını söyler. Site aynı biçimde kalkar
  ya da rol gerekmiyorsa sunucunun sahibi onu sunucuda kaldırır; sahibin o
  site için bilerek oluşturduğu bir rol kalabilir. Bağlantı Alan adları'nı
  açar. Bu tür uyarı denetimine verilmez; tek başına hiçbir zaman uyarıya
  ya da uyarı e-postasına dönüşmez.

Denetim bir kümedeki bir rolü değil bir adı değerlendirir: adın herhangi
bir kümedeki rolü sayılır ve her kaydı sitenin kendi aboneliğine ait olan
bir ad, rolü hangi kümede olursa olsun listelenmez. Her satır, site ya da
rol kalktıktan sonraki ilk saatlik denetimde kalkar.
Denetim hiçbir şeyi değiştirmez, hiçbir ayar yazmaz; okunamayan roller
listenin "denetlenmedi" satırında söylenir, asla sorunsuz diye gösterilmez.
Hesabı yalnız harf, rakam ve alt çizgiden oluşmayan bir site bu okumanın
dışında kalır (CelikPanel'in oluşturduğu hiçbir rolün böyle bir adı
yoktur); 20.000'den çok sitesi olan bir sunucu parça parça okunur. Kritik
bir satır, Şu anki sorunlar'ın her satırı gibi uyarı denetimine
verilir: uyarı gecikmesinden uzun sürerse bir uyarı olarak tutulur (var
olan uyarılar tablosunda `postgresql_role_account` türünde bir satır;
uyarı e-postası açık olsun ya da olmasın) ve uyarı e-postası açıksa bu
sözlerle gönderilir.

**Kalanlar.** CelikPanel `pg_hba.conf` dosyasını değiştirmez (dosya sahibin
dosyasıdır, D-022; Ajanın kümenin sahibi olarak kendi erişimi de `peer`
kuralına dayanır) ve var olan hiçbir hesabı ya da kullanıcıyı yeniden
adlandırmaz, kaldırmaz. Okuma hiçbir şeyi değiştirmez: Ajan içine hiçbir
ad konmayan tek bir sabit `SELECT` gönderir ve durmuş bir kümenin rol
dosyasını salt okunur açar; bir test ikisini de kodun kendisi üzerinde
sabitler (`TestPGRoleNamesRunsOnlyItsOneConstantStatement`). Var olan bir
sitenin hesap adıyla sonradan elle yapılan, giriş yapabilen bir rol, bir
sonraki saatlik
denetimde CelikPanel'in kaydı olmayan bir rol olarak listelenir. Bir
veritabanını başka bir kümeye taşımak var olan kullanıcılarını orada
yeniden yapar (yeni ad yoktur); orada oluşturulacak kullanıcılardan biri
bu sunucudaki bir sistem hesabıyla aynı adı taşıyorsa taşıma reddedilir
(yukarıda); öbür kümede zaten olan bir kullanıcı olduğu gibi kalır.
Kullanıcısı kendi aboneliğindeki bir sitenin hesabıyla aynı adı taşıyan
bir veritabanının taşınması da (saatlik denetimin listelemediği bir çift)
aynı biçimde reddedilir.

**Kapsanmayanlar.**

- Yalnız `/etc/passwd` içindeki hesaplar karşılaştırılır (CelikPanel'in
  programları sistemin hesap aramasını kullanmaz). PostgreSQL'in `peer`
  kuralı sistemin bütün hesap aramasına sorar; LDAP'tan, sssd'den ya da
  systemd'nin kendi kullanıcılarından gelen hesaplar karşılaştırılmaz.
- Temiz kapanmadan durmuş bir kümenin yalnız önceden yazma günlüğünde
  (write-ahead log) bulunan bir rolü (çökmeden hemen önce oluşturulmuş)
  henüz rol dosyasında değildir: dosyalarından okunan durmuş küme onu küme
  yeniden çalışana kadar görmez; saatlik denetim onu o zaman listeler.
- Sahibin `pg_ident.conf` dosyasına eklediği eşlemeler sahibin işidir ve
  okunmaz.
- Bir müşteri, tahmin ettiği bir adın kullanımda olduğunu bir reddin bir
  kabulden farkından anlayabilir; hesap adları da zaten böyle yanıt
  veriyordu. Şu anda oluşturulan bir adı ("biraz sonra yeniden deneyin"
  yanıtı) alınmış bir addan da ayırt edebilir. Yanıt adın kime ait olduğunu
  söylemez.
- Panelin bu sunucudaki bir PostgreSQL'e yaptığı kendi çağrılarının bir süre
  sınırı yoktur: böyle bir motor hesap düzeyi bir kullanıcının oluşturulması
  sırasında takılırsa, o kullanıcının adı oluşturulan adlar listesinde
  kalır ve o hesap adındaki yeni bir site, motor takılı kaldıkça "biraz
  sonra yeniden deneyin" yanıtını alır.
- Rol tablosu yeniden yazılmış (`VACUUM FULL pg_authid`) durmuş bir kümenin
  rolleri artık CelikPanel'in okuduğu dosyada değildir: o küme okunamadı
  sayılır ve yeni bir site, küme çalışana kadar "yeniden deneyin" ile
  reddedilir.
- Bu sunucudaki bir PostgreSQL elle yerel olarak değil, sunucunun kendi
  adresi ya da adıyla kaydedildiyse panel, yeni bir hesap düzeyi
  kullanıcıyı denetlerken onu başka bir sunucu sayar. Hesabı oradaki bir
  rolün adı olan yeni bir site yine reddedilir (Ajan sunucunun her kümesini
  okur) ve saatlik denetim bu türden var olan bir çifti (CelikPanel'in
  kaydı olmayan bir rol olarak) listeler.
- Ajan bir siteyi hâlâ oluştururken panel Ajanı beklemeyi bırakırsa,
  panelin oluşturulan adlar listesi hesabın adını çoktan bırakmıştır;
  Ajanın kendi kilidi kendi yollarında geçerli kalır.

**Geri dönüş.** Önceki bir sürüm reddetmeyi bırakır ve satır göstermez;
hesabı `celikpanel_admin` olan bir siteyi yeniden kabul eder ve bu adda
bir sistem hesabı varken CelikPanel'in kendi PostgreSQL hesabını oluşturur.
Başka hiçbir şey değişmez. Tutulan tek şey uyarılar tablosundaki
`postgresql_role_account` türündeki uyarı satırlarıdır. alpha.157 sürümü
bu türü tanımaz: bekleyen bir satır ilk dakikasında silinir, açık bir satır
on dakika sonra bitti olarak işaretlenir ve biten satırlar 30 günlük
temizlik onları silene kadar tabloda kalır. alpha.157 onları göstermez:
İzleme'nin uyarı listesi tanımadığı bir türü dışarıda bırakır ve
görülmemiş olarak saymaz. Böyle bir satırın henüz gönderilmemiş
e-postası genel sözlerle gider: "Bir izleme sorunu sürüyor. Ayrıntı için
İzleme'yi açın."

## Bir PostgreSQL veritabanının başka bir kümeye kopyalanması kapatıldı (güvenlik, 5 Aralık 2026, aday alpha.158)

**Neyin, neden reddedildiği.** CelikPanel bir PostgreSQL veritabanını aynı
sunucunun başka bir kümesine artık kopyalamaz: kopya, veritabanını
PostgreSQL yöneticisinin yetkileriyle okuyup yüklüyordu. PostgreSQL sayfası
kopyayı artık sunmaz; başlatılabileceği yerde tek bir satır nedenini ve
bunun yerine ne yapıldığını söyler. Yine de gelen bir istek (açık kalmış
eski bir sayfa, bir API jetonu) panel tarafından hiçbir değişiklik
başlamadan ve Agent'a sorulmadan `PG_COPY_CLOSED` ile, Agent tarafından da
hiçbir şey okunmadan `COPY_CLOSED` ile reddedilir. Hiçbir veritabanından
okunmaz, hiçbirine yazılmaz; denetim kaydı reddedilen isteği veritabanı ve
iki kümenin portlarıyla yazar. Panelde ve Agent'ta aynı olan sözler
(Türkçesi): "CelikPanel bir
PostgreSQL veritabanını başka bir kümeye kopyalamaz: kopya, veritabanını
PostgreSQL yöneticisinin yetkileriyle okuyup yüklerdi. Hiçbir şey
değiştirilmedi. Sunucunun yöneticisi bir veritabanını sunucuda taşıyabilir:
diğer kümede kullanıcısını ve veritabanını oluşturur, dökümünü oraya
postgres olarak değil, o kullanıcı olarak oturum açıp yükler. CelikPanel
veritabanını bulunduğu kümede yönetmeye devam eder; elle oluşturulan
sunucuda yönetilir." Sayfadaki satır aynı şeyi "Hiçbir şey
değiştirilmedi." olmadan söyler (orada hiçbir şey istenmedi).

Bu sonraki adım bir ekranın değil, sunucunun işidir: bu sürümün hiçbir
ekranı bir yöneticinin ya da müşterinin yeni bir veritabanının hangi
kümede oluşturulacağını seçmesine izin vermez (yeni bir PostgreSQL
veritabanı aboneliğin çalışan bir kümedeki kaydına gider); bu yüzden
veritabanı araçlarının Dışa aktar ve İçe aktar işlemleri bir veritabanını
seçilen kümeye taşıyamaz. Roller bir kümeye aittir; bu yüzden veritabanının
kullanıcısı önce diğer kümede oluşturulur. CelikPanel'in veritabanı kaydı
bulunduğu kümede kalır: panel veritabanını orada yönetmeye devam eder, başka
bir kümede elle oluşturulan veritabanı sunucuda yönetilir.

**Önceden yapılmış bir taşımanın hâlâ yapabildikleri.** Önceki bir sürümün
yaptığı taşıma kartını ve işlemlerini korur: CelikPanel'in kaydını kopyaya
geçirmek, geri geçirmek, geçişten sonra kaynağı kaldırmak, kopyayı
kaldırmak. Geçişten ve kaynak kaldırılmadan önceki denetimler artık yalnız
PostgreSQL'in katalogunun ve istatistiklerinin söylediğini karşılaştırır:
kaynağın yazma sayaçları (tablolarına eklenen, güncellenen ve silinen
satırlar ile istatistiklerinin en son ne zaman sıfırlandığı) ve sıradan
tablolarının listesi (kopyadaki kadar tablo ve kopyanın kanıtında yazan her
tablonun hâlâ orada olması). Satırlar yeniden sayılmaz; böylece
veritabanının hiçbir tablosu yöneticinin yetkileriyle okunmaz. Kopyadan
sonra yazılmış bir kaynak, giden ya da eklenen bir tablo, kopyadan beri
sıfırlanmış istatistikler önceki gibi reddedilir. Saklanan yazma sayaçlarının
üçü de sıfır olan bir kanıt hiçbir şey kanıtlamaz (PostgreSQL temiz olmayan
bir duruştan sonra istatistiklerini atar; "hiç yazılmadı" ile "istatistik
kayboldu" ayırt edilemez) ve hiçbir şey okunmadan kanıtlanamaz diye
reddedilir. Her ret, soran adımın devam yolunu söyler. Geçişten önce
(CelikPanel'in kaydı hâlâ kaynağı kullanır): kopyayı kaldırın, sonra
sunucunun yöneticisi veritabanını yukarıdaki gibi sunucuda taşıyabilir.
Kaynak kaldırılmadan önce (kopya zaten kullanımda olabilir, geçişten sonra
CelikPanel'in kaydı onu kullanır, ve o andan beri yazılanları içerebilir):
ikisi de kaldırılmaz; sunucunun yöneticisi kaynağı sunucuda kopyayla
karşılaştırır, yalnız kaynakta olanları kopyaya aktarır, kaynakta gereken
bir şey kalmayınca veritabanını orada kaldırır, kümesini Kaynağı kaldır bunu
kaydedene kadar çalışır tutar ve Kaynağı kaldır bunu kaydeder (Agent
kopyanın var olduğunu ve kaynağın gittiğini tam olarak denetler; yazma
sayaçları olmayan bir kanıt ona boş bir beklenti olarak gönderilir ve bu,
hâlâ var olan bir kaynağı asla kaldırmaz). Kopyanın kaldırılması değişmedi.

**Bunun kanıtlamadığı.** Yazma sayaçları veri değil, istatistiktir.
Karşılaştırma şunları görmez:

- sayaçların saymadığı bir değişiklik, örneğin `TRUNCATE` ile boşaltılan
  bir tablo (önceki satır sayımı onu görürdü);
- PostgreSQL'in iki yazma arasında temiz olmayan bir duruşu: istatistikler
  atılır, ondan önceki yazmalar artık sayılmayabilir;
- büyük nesneler (large objects): bunlar sıradan tablo değildir;
- aynı adla yerinde yeniden yazılan bir tablo;
- yalnız yapı değişiklikleri (bir sütun, bir dizin, bir işlev): satır
  yazmazlar;
- dizi (sequence) değerleri: bir tablonun satırı değildir.

Kaynağı kaldırmadan önce yönetici ona artık hiçbir şeyin yazmadığından
emin olur.

Bir sistem hesabıyla aynı adı taşıyan bir veritabanı kullanıcısı yüzünden
bir taşımanın reddi (önceki bölüm) artık hiç yaşanmaz: kopya yapılmaz.

**alpha.157'ye geri dönmek.** Kopya PostgreSQL sayfasında ve API'de yeniden
sunulur ve veritabanını yeniden yöneticinin yetkileriyle okuyup yükler;
geçişten ve kaynak kaldırılmadan önceki denetimler her tablonun satırlarını
yeniden yönetici olarak sayar. Bu değişiklik hiçbir şey saklamaz: şema
adımı yok, ayar yok.

## Bir sitenin kendi sunucusunda ulaşabildikleri (2 Aralık 2026)

Bir sitenin kodu (programları, görevleri, ortak hizmetteki ya da kendi hizmetindeki PHP'si ve bir
SSH oturumu) bu sunucuda yalnız ihtiyaç duyduğuna ulaşır: web sunucusu, `/etc/resolv.conf`
dosyasının adlandırdığı çözümleyicilerde DNS, veritabanı motorları, posta giriş portları (aynı anda
en çok dört bağlantı), kendi programlarının portları ve sunucu sahibinin izin verdikleri. Sunucudaki
diğer her şey anında reddedilir. Bunu, bağlantının geldiği hesaba göre çalışan tek bir yerel
nftables tablosu yapar; açılışta CelikPanel olmadan yüklenir, `nft flush ruleset` sonrasında kendi
bekçisi onu yeniden yükler ve panel kaldırılınca kalır. Nasıl çalıştığı, dosyaları, sunucu sahibinin
bir siteye nasıl port açacağı ve **ilk yüklendiğinde neyin çalışmayı bıraktığı ve ne yapılacağı**:
[SITE-SANDBOX.tr.md](SITE-SANDBOX.tr.md) §11.0–§11.6.

Kapattıkları, ürün diliyle:

- **Redis ve Memcached**'in parolası yok; herhangi bir site her sitenin anahtarlarını (oturumlar,
  önbellekteki sayfalar, sepetler) okuyup değiştirebilir ya da boşaltabilirdi. Artık hiçbir site
  onlara ulaşmaz; sunucu sahibi o sitenin hesabı için tam bir girdiyle tek bir siteye izin verebilir
  (bir önbelleğe izin verilen bütün siteler onun anahtarlarını paylaşır). Böyle bir girdinin
  açtığı kapalı portlar yalnız Redis, Memcached ve SSH'dir; ötekileri, FTP dahil, hiçbir şey açmaz.
- **Başka bir sitenin programı.** Bir site başka bir sitenin Node.js programını ya da uygulamasını,
  o sitenin parola korumalı klasörlerini, IP kurallarını ve askıya alma sayfasını aşarak doğrudan
  portundan çağırabiliyordu. Artık bir sitenin programına yalnız web sunucusu ulaşır; bir site başka
  bir siteyi genel adıyla çağırır.
- **Panelin 127.0.0.1'den girişi**: orada yöneticinin adres listesi uygulanmaz; bir site o listeyi
  aşarak yönetici parolalarını deneyebilir ve sahibin SSH tüneliyle girişini kilitletebilirdi. Artık
  reddedilir (1923, panelin ayarlı portu, 2083, kurtarma görünümü 2084 ve araçların kapısı 1924).
- **Posta imzalama hizmeti (OpenDKIM, 8891)**: bir site ondan postayı başka bir müşterinin posta
  kutusu adına imzalamasını isteyebilirdi. Artık reddedilir.
- **Bu sunucuda 25 numaralı porttan imzasız posta**: bir sitenin kodu postayı giriş yapmadan yerel
  posta sunucusuna verebilirdi. Artık reddedilir; bir site 587 üzerinden bir posta kutusunun adı ve
  parolasıyla gönderir (denediğinde kartı bunu söyler).
- **Giden posta sınırları (postfwd, 10040)**: bir site başka bir posta kutusunun sayaçlarını
  artırıp gerçek postasının reddedilmesine yol açabilirdi. Artık reddedilir.
- **Posta sisteminin içerik süzgeci (10024, 10025)**: bir site postayı oturum açmadan süzgece ya
  da süzgeçten sonra posta sunucusuna geri dönüş yoluna verebilirdi. Artık reddedilir.
- **Rspamd** (11332–11334): Debian'da denetleyici 127.0.0.1'den parola istemez (tarama geçmişi,
  eğitim, eşikler). Artık reddedilir.
- **DNS sunucularının denetim kanalları (953, 8953) ve PowerDNS API'si (8081)**, **veritabanı
  araçlarının yerel sunucusu (8306)**, **kendi sunucusuna FTP (21) ve SSH (22)**: reddedilir.
- **Sunucunun kendi adresi üzerinden barındırılan her bölgenin aktarımı**: bir site DNS'i yalnız
  `/etc/resolv.conf` dosyasının adlandırdığı çözümleyicilere sorar; ürünün kendi DNS sunucusunun
  tuttuğu adreste yalnız UDP üzerinden.
- **Bulut sağlayıcısının üst veri adresleri** (sunucunun bulut hesabının kimlik bilgileri):
  sunucu sahibi birine izin vermedikçe sitelere reddedilir.
- **Hizmeti yeniden başlarken bir portu tutup bu sunucunun programlarının oraya gönderdiklerini
  almak**: bir sitenin programı artık kendine ait olmayan hiçbir portta onlarla bir TCP bağlantısını
  tamamlayamaz.
- **Tablo yokken açılmış bir bağlantı** (bir boşaltma, sunucunun güvenlik duvarının yeniden
  yüklenmesi) kapalı bir hizmete: tablo geri gelince kesilir.
- **Bu sunucunun giriş portlarında posta kutusu parolası denemek**: site başına aynı anda en çok
  dört bağlantı.

Yöneticiye, site ve port başına, bir sitenin kodunun son 24 saatte neyin reddedildiği ve portun ne
olduğu söylenir (her biri Şu anki sorunlar'da bir satır; hiçbir satır bir sitenin yaptığından
kurulmuş bir komut taşımaz); müşteri yalnız kendi sitesinin kartında 25 numaralı port uyarısını
okur. Girdisi verilemeyen bir program başlatma, Başlat'a basana ya da sitenin barındırma ayarlarını
kaydedene tek bir düz cümleyle reddedilir (önceki ayar geçerli kalır); yöneticinin satırı nedenini
söyler.

Hâlâ geçerli olanlar (tamamı SITE-SANDBOX.tr.md §11.6'da):

1. Ubuntu 24.04'te (ve systemd'nin BPF'siz olduğu her yerde) bir sitenin programı bu sunucunun ya da
   CelikPanel'in bir portunu o hizmet yeniden başlarken tutabilir; hizmet program bırakana dek
   başlayamaz; TCP üzerinden buradaki programlardan hiçbir şey almaz. Panel o programı adlandırmaz
   (`sudo ss -ltnp` adlandırır).
2. Bu sunucunun dışındaki istemcilere karşı bir sitenin programı, ayrıcalıksız başlangıçta ya da
   üstündeki boş bir portta SYN çerezleriyle hâlâ yanıt verebilir (o port sel altındayken ya da
   `net.ipv4.tcp_syncookies=2` ile her zaman); böyle bir porta ulaşılıp ulaşılamayacağına sunucunun
   güvenlik duvarı karar verir.
3. Bir port bağlantı seli altındayken, o hizmete TCP üzerinden ulaşan bu sunucudaki programlar da
   reddedilir; hizmetin yerel soket dosyası çalışmaya devam eder.
4. `net.ipv4.tcp_syncookies=2` ile bir sitenin programı kendine ait olmayan boş bir portta, bu
   sunucunun bir programının oraya ilk gönderdiğini (bir parola, kimlik bilgileri taşıyan bir istek)
   alabilir. Şu anki sorunlar bunu sunucu sahibine, onu 1'e geri getiren komutla söyler.
5. Port bekçisi yalnız TCP'dir: bir sitenin programı bir UDP portunu tutup oraya gönderileni
   alabilir. Sunucu sahibinin sunucular için TCP Fast Open'ı açtığı yerde, bir SYN ile gönderilen
   veri kendine ait olmayan bir porttaki programa ulaşır.
6. Bu sunucudaki posta kutusu parolaları bir siteden hâlâ yavaşça, dörder dörder denenebilir.
7. Tablo yokken bir sitenin kendi portlarından birinden, sunucunun yerel port aralığının içinde
   (varsayılan 32768'den başlar) kapalı olmayan bir porta açtığı bir bağlantı tablonun dönüşünden
   sonra da sürebilir. O aralığın altındaki her kapalı hizmet kesilir.
8. DNS çözümleyicisi ürünün kendi DNS sunucusu olan bir sunucuda, bir sitenin TCP gerektiren DNS
   yanıtları başarısız olur. Sahibinin `ip_local_port_range` değerini kapalı bir portun altına
   indirdiği bir sunucuda o port yalnız olağan durumlarda kapalıdır (Şu anki sorunlar bunu söyler)
   ve aralık düşürüldükten sonra CelikPanel tabloyu yeniden yazana kadar bir sitenin programı bazı
   yerel istemcileri reddedebilir. Bu sunucudaki kapsayıcılar ve sanal makineler başka sunucular
   sayılır.
9. Sunucu sahibinin bir `owner_any` girdisi içindeki her portu, başka sitelerin programları dahil,
   her siteye açar; nerede olursa olsun asla kapalı bir portu değil. Tek bir site için tam bir
   girdi, kapalı portlardan yalnız Redis 6379'u, Memcached 11211'i ve SSH 22'yi o siteye açar;
   sahibin dosyasındaki hiçbir şey öteki kapalı portları (FTP 21 dahil) açmaz, bir yayın ya da
   çoklu yayın adresine doğru da açmaz ve böyle bir porttaki bir `owner_listen` girdisi hiçbir
   şey vermez.
10. Daha önceki bir sürümün yaptığı ve hâlâ ortak web sunucusu hesabıyla çalışan bir Node.js programı,
    taşınana dek ne tabloyla ne port bekçisiyle sınırlıdır (Şu anki sorunlar onu adlandırır).
11. Hâlâ ortak PHP hizmetindeki siteler tablonun içindedir, ama PHP'leri kendi PHP hizmetlerine
    taşınana dek bu sunucudaki başka müşterilerin adlarını ve süreçlerini görmeye devam eder.
12. SSH hakkı verilen bir hesap yüklenen programları kendi giriş oturumlarında çalıştırır. Bunlar
    sitenin üç sınırını, sitenin diliminin yanında ve ona eklenmeyen ayrı bir pay olarak taşır
    ([SITE-SANDBOX.tr.md](SITE-SANDBOX.tr.md) §9.6); ama sitenin birimleri değildir: birimlerin dar
    görünümünün ve sistem çağrısı kurallarının dışındadır (erişiminin dışında asla).
13. Bir sitenin yerel soket üzerinden kendi PostgreSQL rolü ve başka müşterilerin listeleyebildiği
    adlar bu tablonun parçası değildir; unix soketlerine dosya kipleri karar verir.
14. **Hedefi bir ana makine adı olan vekil türünde bir site**, müşterisinin web sunucusu üzerinden
    bu sunucunun kendi portlarına (aralarında adres listesini aşan panel girişi) ulaşmasını sağlar.
    Bu tablo onu göremez ve panel 127.0.0.1'i hâlâ yöneticinin adres listesinin içinde sayar.
