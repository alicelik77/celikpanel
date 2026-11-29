# v0.1.0-alpha.151

[English](RELEASE-NOTES-v0.1.0-alpha.151.md)

**Açılışta bir kesintiyi ve bir güvenlik açığını kapatan, panelin
güncelleme sayfasında da iki düzeltme getiren sürüm.** Veritabanlarına
dışarıdan erişim açık olan sunucularda bir yeniden başlatma, sunucuyu yarı
açılmış bırakabiliyor ya da açılışın ilk saniyelerinde veritabanı
portlarını adres süzgeci olmadan bırakabiliyordu. Panel artık kendi
dosyasını kendiliğinden düzeltir. Başka bir şey eklenmedi. Panelin
veritabanı düzeni değişmez. **Kurulu panelleri yalnız sahibi, panelin
kendi güncelleme ekranından günceller.**

## alpha.150'den güncelleme

1. Panelin kendi güncelleme ekranından, eskisi gibi güncelleyin. **Bu
   sürümü sunucunun bir sonraki yeniden başlatılmasından önce kurun.**
2. **Panelin veritabanı düzeni değişmez** (şema 81 olarak kalır). Yeni panel
   açılmadan önce başarısız olan bir güncelleme kendiliğinden alpha.150'ye
   döner. Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.150'ye
   dönmek" bölümüne bakın.
3. **Düzeltme bir müşterinin hiçbir şeyini yeniden başlatmaz, yeniden
   yüklemez ya da kesintiye uğratmaz.** Tek bir dosya yazar ve systemd'nin
   yapılandırmasını yeniden okumasını sağlar (bkz. "Güncellemeden sonra ne
   beklenir").
4. alpha.150'den beri her güncellemeden sonra olduğu gibi, güncellenen panel
   açıldıktan yaklaşık beş dakika sonra panel hâlâ sınırlarının dışında
   olan sitelere bir kez daha bakar; sınırlarının içindeki bir siteye
   dokunulmaz (bkz. "Güncellemeden sonra ne beklenir").

## Yeniden başlatma artık veritabanlarına dışarıdan erişimi olan bir sunucuyu yarı açılmış, veritabanı portlarını da açılışta süzgeçsiz bırakmaz

- **Hangi sunucular etkilenir.** Bir sitenin veritabanı için
  **Dışarıdan bağlantılar** altında en az bir adres listelenmiş olan
  (sunucunun yöneticisi bu bağlantıları **Güvenlik › Dışarıya açık
  olanlar**'dan açar), alpha.129 ile alpha.150 arasındaki bir sürümü
  çalıştıran ve sistemi açılışın başında ağı bekleyen sunucular: ağı
  systemd-networkd üzerinde cloud-init ile kuran bulut görüntüleri böyle
  çalışır. Denenenler Debian 13 ve Ubuntu 24.04 bulut görüntüleridir.
  Hiçbir veritabanı için adres listelenmemiş sunucular etkilenmez.
- **Ne oluyordu.** CelikPanel, veritabanı portlarının adres süzgeci için
  bir hizmet ve bir zamanlayıcı yazar: hizmet süzgeci ağ açılmadan önce
  yükler, zamanlayıcı da onu 30 saniyede bir yeniden yükler. Zamanlayıcı
  systemd'nin varsayılan sırasını koruyordu: ancak sistemin erken açılışı
  bittikten sonra başlıyordu. Bu bulut görüntülerinde erken açılışın
  kendisi ağı beklediği için bu sıra bir döngü oluşturuyordu; systemd de
  böyle bir döngüyü başlatmalardan birini atlayarak kırar. Hangisinin
  atlandığı açılıştan açılışa değişir:
  - **ağın kurulumunun (cloud-init) başlatması atlanırsa** sunucu sürekli
    "açılıyor" durumunda kalıyordu. Sitelerin programları ve zamanlanmış
    görevleri çalışmayı sürdürdü, hiçbir hizmet hata vermedi. Ama panel
    kendi açılış adımlarını, sitelerin sınırlarının içine taşınmasını ve
    güncelleme denetimini reddediyordu;
  - **ya da süzgecin kendi başlatması atlanırsa** sunucu açılıyor, ama
    veritabanı portları zamanlayıcı ilk kez çalışana kadar, yani açılıştan
    sonra 30 saniyeye kadar, adres süzgeci olmadan kalıyordu.
- **Bu sürüm ne yapar.** Güncelleme tamamlandıktan sonra yaklaşık bir
  dakika içinde CelikPanel kendi zamanlayıcı dosyasını
  (`/etc/systemd/system/celikpanel-database-remote-firewall.timer`) artık o
  sıraya katılmayan düzeltilmiş metinle değiştirir ve systemd'nin
  yapılandırmasını yeniden okumasını sağlar. Hiçbir şey yeniden
  başlatılmaz; süzgeç yüklü kalır, kurallar olduğu gibi kalır. Düzeltilmiş
  sıra sunucunun bir sonraki açılışından itibaren geçerlidir. Süzgecin
  hizmeti süzgeci yine ağdan önce yükler.
- **Sunucu sahibinin değiştirdiği bir zamanlayıcı dosyasına dokunulmaz.**
  Dosya hâlâ systemd'nin varsayılan sırasını koruyorsa yönetici
  **Şu anki sorunlar**'da ve Güvenlik sayfasının **Dışarıya açık olanlar**
  kartında tek bir satır görür; satır, o dosyanın `[Unit]` bölümüne
  eklenecekleri verir:

  ```
  DefaultDependencies=no
  Conflicts=shutdown.target
  Before=shutdown.target
  ```

  ardından `sudo systemctl daemon-reload` çalıştırılır. Satır değişiklikten
  sonra bir dakika içinde kalkar. Sahibin zaten düzelttiği bir dosya satır
  göstermez: varsayılan bağımlılıkları kapatan, hiçbir `After=` satırı ve
  ters eğik çizgiyle sürdürülen hiçbir satır içermeyen dosya (ek dosyaları
  dahil).
- **Sunucu sahibinin maskelediği bir zamanlayıcı maskeli kalır.** Sahip o
  zaman 30 saniyelik korumadan vazgeçmiş olur: süzgeci açılışta hizmeti ve
  kuralların her değişikliği yükler, ama başka bir program sunucunun
  güvenlik duvarı kurallarını değiştirdiğinde süzgeç kendiliğinden yeniden
  yüklenmez.
- **CelikPanel dosyasını yazamazsa** (örneğin disk doluysa) önceki metin
  kalır ve CelikPanel on dakikada bir yeniden dener. Yazma başarısız
  olduğunda ya da ajan önceki metni bulduktan bir saat sonra metin hâlâ
  duruyorsa yönetici **Şu anki sorunlar**'da ve **Dışarıya açık olanlar**
  kartında, ajanın günlüğünü gösteren tek bir satır görür
  (`sudo journalctl -u celikpanel-agent | grep 'database remote access'`).
  Okunamayan bir zamanlayıcı dosyası da böyle bir satır gösterir.

## Sunucu alpha.150 ya da öncesinde yeniden başlatıldıysa ve açılışını tamamlamadıysa

**AÇIK (laboratuvardan sonra doğrulanacak ya da çıkarılacak):** böyle bir
sunucu, açılışı tamamlanana kadar güncellemeyi denetleyemez ve kuramaz.
Sunucunun yöneticisi sunucunun kendisinde çalışır:

1. `systemctl is-system-running` komutu `starting` yanıtını verir.
2. `sudo journalctl -b --no-pager | grep -e 'ordering cycle'` komutu
   "Job <birim>/start deleted to break ordering cycle" satırını gösterir;
   `<birim>`, atlanan başlatmadır.
3. Onu başlatın: `sudo systemctl start -- <birim>`. Debian 13'te birim
   `cloud-init-network.service`, Ubuntu 24.04'te `cloud-init.service`
   olur. Açılışın yapmadan bıraktığı iş budur; sunucu bundan sonra
   açılışını tamamlar.
4. Panelde **Güncellemeleri denetle**'ye basın ve bu sürümü kurun.

alpha.150'de olağan biçimde açılmış bir sunucunun bunlara ihtiyacı yoktur:
bu sürümü bir sonraki yeniden başlatmadan önce kurun.

## Güncelleme sayfası

- **Tamamlanmayan ve önceki sürüme döndürülen bir güncellemeden sonra**,
  **Güncelle**'ye basan tarayıcının sayfası artık kendiliğinden
  "Güncelleme tamamlanmadı; önceki sürüm geri yüklendi" bildiriminde durur;
  sunucuda bir şey yapmak gerekmediğini ve güncellemenin yeniden
  başlatılabileceğini söyler. Önceden o tarayıcı, sayfa yenilendikten sonra
  da, bir **Güncelle** düğmesi olmadan "… güncellemesinin durumu şu an
  okunamadı" demeyi sürdürebiliyordu. Sunucunun kendi iletisi, içinde dosya
  yolları geçtiğinde sayfada yine gösterilmez.
- **Geri döndürülen bir güncelleme isteği** aynı sürüme yapılan sonraki bir
  güncelleme başarılı olduğunda da geri döndürüldüğünü söylemeyi sürdürür.
  Önceden sonraki başarı, önceki isteği de başarılı olarak yeniden
  yazıyordu.
- **Açılışını tamamlamamış bir sunucuda** **Güncellemeleri denetle** ve
  **Güncelle** artık sunucunun açılışını tamamlamadığını ve hiçbir şeyin
  değişmediğini söyler. Açılışın günlüğü systemd'nin atladığı başlatmayı
  gösteriyorsa yanıt onu adıyla söyler ve açılış birkaç dakika içinde
  kendiliğinden tamamlanmazsa çalıştırılacak komutu verir
  (`sudo systemctl start -- <birim>`). Önceden sayfa "Bu kurulumda imzalı
  güncelleme güveni kullanılamıyor" diyordu.
- Bu düzeltmeler bu sürümün sayfasında ve ajanındadır: alpha.151 ya da
  sonrasını çalıştıran bir sunucuda başlatılan güncellemeler için
  geçerlidir. alpha.151'e güncelleme alpha.150'nin sayfasından başlatılır;
  o güncelleme geri döndürülürse **Güncelle**'ye basan tarayıcı alpha.150
  sürüm notlarında anlatıldığı gibi beklemede kalabilir; başka bir tarayıcı
  ya da gizli bir pencere ne olduğunu gösterir.

## Güncellemeden sonra ne beklenir

- Şema adımı yok: düzen şema 81 olarak kalır. Tamamlanmış bir güncelleme
  geri alınmaz (bkz. "alpha.150'ye dönmek").
- **Güncellemenin kendisi bir müşterinin hiçbir şeyini yeniden başlatmaz
  ya da yeniden yüklemez:** ne bir programı, ne bir zamanlanmış görevi, ne
  bir PHP havuzunu, ne web sunucusunu, ne bir veritabanı oturumunu. Sürerken
  panel kullanılamaz; barındırılan siteler, posta, DNS ve veritabanları
  çalışmaya devam eder.
- **Zamanlayıcının düzeltilmesi, güncelleme artık geri döndürülemeyecek
  duruma gelene kadar bekler**; sonra ajanın açılışında o tek dosyayı yazar
  ve `systemctl daemon-reload` çalıştırır. Bu, bir müşterinin hiçbir şeyini
  yeniden başlatmaz, durdurmaz ya da yeniden yüklemez; süzgecin kuralları
  baştan sona yüklü kalır. Hiçbir veritabanı için adres listelenmemiş bir
  sunucuda böyle bir dosya yoktur ve hiçbir şey yapılmaz.
- **Yöneticinin görebileceği:** **Şu anki sorunlar**'da ve **Dışarıya açık
  olanlar** kartında tek bir satır; yalnız zamanlayıcı dosyasını sunucu
  sahibi değiştirdiyse, dosya yazılamıyorsa ya da okunamıyorsa.
- **Güncellenen panel açıldıktan yaklaşık beş dakika sonra** panel,
  alpha.150'den beri her güncellemeden sonra olduğu gibi, hâlâ sınırlarının
  dışında olan her siteye bir kez daha bakar:
  - sınırlarının içindeki bir siteye dokunulmaz;
  - zamanlanmış görevleri cron'da kalan bir sitenin (zamanlayıcıların aynen
    yapamadığı bir satır, CelikPanel'de yapılmamış ve yöneticinin
    benimsemediği bir satır ya da sunucu sahibinin kendi `/etc/cron.allow`
    dosyasının adını taşıdığı bir hesap yüzünden) görevleri bir kez daha
    denenir. Bunun için hiçbir program yeniden başlatılmaz. Neden ortadan
    kalktıysa görevler zamanlayıcıya dönüşür ve o sitenin hesabı için
    `crontab -e` bundan sonra reddedilir;
  - yeniden sınırlarının dışına çıkmış (örneğin sınır dosyası sunucuda
    silindiği için) ya da önceki taşıması yalnız beklemiş ve hiç
    başlamamış bir site taşınır: çalışan her programı, alpha.150 sürüm
    notlarında anlatıldığı gibi, sitenin sınırlarının içinde bir kez yeniden
    başlatılır;
  - önceki taşıması başarısız olmuş bir site kendiliğinden yeniden
    denenmez; **Tekrar dene** ile gösterilen satırı kalır.
- alpha.150'den beri panelin her açılışından sonra çalışan adımlar eskisi
  gibi çalışır; bir müşterinin hiçbir şeyini yeniden başlatmazlar.

## alpha.150'ye dönmek

- **Başarısız olan bir güncelleme kendiliğinden alpha.150'ye döner.**
  Zamanlayıcının düzeltilmesi, güncelleme artık geri döndürülemeyecek
  duruma gelene kadar beklediği için bir dönüş önceki zamanlayıcı metnini
  dokunulmamış bulur.
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel geri dönüş yolu
  sunmaz; sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi
  reddeder.
- **alpha.150'yi elle geri getirmeyin.** Bu sürümü çalıştırmış bir sunucuya
  yine de geri getirilirse:
  - düzeltilmiş zamanlayıcı, alpha.150 uzak erişim kurallarını bir sonraki
    kez baştan yazana kadar kalır (kurallarda ya da onları kimin
    kullanabileceğinde bir değişiklik, süresi dolan bir adres, bir adımı
    bekleyen bir kural ya da başarısız olmuş bir yazma). O yazma,
    alpha.150'nin önceki metnini sahibin değiştirdiği bir dosyanın ve bir
    maskenin de üstüne geri koyar; yeniden başlatma sorunu bir sonraki
    açılıştan itibaren geri gelir;
  - saklanan hiçbir şeyin biçimi değişmez: alpha.150 güncelleme isteklerini
    ve sayfanın sakladığı kayıtları eskisi gibi okur, ajanı da güncelleme
    isteklerini yeniden kendi kuralıyla ele alır; bu sürüm için yapılmış
    isteklere dokunmaz;
  - alpha.150'nin sayfası, iletisinde dosya yolları geçen geri döndürülmüş
    bir güncelleme için yeniden "… güncellemesinin durumu şu an okunamadı"
    der.

## Bilinen sınırlar

- **Sahibin zamanlayıcısının denetimi neyi okur.** Zamanlayıcı dosyasını ve
  kendi klasöründeki
  `/etc/systemd/system/celikpanel-database-remote-firewall.timer.d/` ek
  dosyaları (`*.conf`) okur; systemd'nin adının başlangıçları için okuduğu
  klasörlerdekileri de okur (`/etc/systemd/system` içinde
  `celikpanel-database-remote-.timer.d/`, `celikpanel-database-.timer.d/`,
  `celikpanel-.timer.d/`). `/run/systemd/system`,
  `/usr/lib/systemd/system` altındaki ek dosyaları ve bütün zamanlayıcılar
  için olan klasörü (`timer.d/`) okumaz. Okunamayan bir ek dosya satırı
  gösterir.
- **Günlüğü açılışın satırlarını tutmayan bir sunucu**, açılışını
  tamamlamadığını söyleyen sade yanıtı yine alır; ama atlanan başlatmanın
  adı ve komut o yanıtta yer almaz. Günlük hizmeti çekirdek günlüğüne
  ileten (`ForwardToKMsg=yes`) bir sunucuda durum budur: satırlar o zaman
  yalnız çekirdeğin günlüğündedir
  (`sudo dmesg | grep -e 'ordering cycle'`).
- **Süzgecin öbür dosyaları** (hizmeti, koruma betiği ve kural dosyası)
  CelikPanel'indir: kuralların bir değişikliği onları yeniden yazar, son
  kuralın kaldırılması da içlerinde ne olursa olsun onları kaldırır. Son
  kuralın kaldırılması, sahibin değiştirdiği ya da maskelediği bir
  zamanlayıcı dosyasını yerinde, durdurulmuş ve kapatılmış olarak bırakır.
- **Tamamlanmış bir güncelleme geri alınmaz** (bkz. "alpha.150'ye
  dönmek").
- alpha.150'nin açık listesi, bu sürümün kapatmadığı yerde açık kalır
  ([alpha.150 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.150.tr.md)). "Bir
  güncellemeyi başlatan tarayıcı onun nasıl başarısız olduğunu
  göstermeyebilir" sınırı, bu sürümde başlatılan güncellemeler için
  kapandı.

## Laboratuvarda denenenler

**AÇIK** (laboratuvardan sonra doldurulacak).

## Kanıt

Şema değişikliği yok: `internal/db/migrations/` altında hiçbir dosya
değişmez; düzen 81 olarak kalır. Saklanan hiçbir biçim değişmez. Yeni ve
ekleyici: ajanın durum okumasındaki `FilterTimer` alanı (`owner_changed`,
`uncorrected`, `unreadable`); Şu anki sorunlar türleri 60
(`database_remote_filter_timer`), 61
(`database_remote_filter_timer_uncorrected`) ve 62
(`database_remote_filter_timer_unreadable`); `host_boot_cycle` nedenli
`PANEL_UPDATE_HOST_STARTING` güncelleme reddi. Zamanlayıcının önceki metni
(alpha.129 ile alpha.150 arası), CelikPanel'in kendiliğinden değiştirdiği
tek metin olarak kodda tutulur.

Bölüme göre testler: İngilizce notlardaki "Evidence" bölümünde aynı adlarla
listelenmiştir ([English](RELEASE-NOTES-v0.1.0-alpha.151.md#evidence)).
