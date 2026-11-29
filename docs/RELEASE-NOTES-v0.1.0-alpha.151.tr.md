# v0.1.0-alpha.151

[English](RELEASE-NOTES-v0.1.0-alpha.151.md)

> **Yayımlandı**, 29 Kasım 2026 (UTC): sürüm commit'i `361442b77`, GitHub ön sürümü 09:37:01Z, indirme portalı yaklaşık 09:41Z (dış denetim 27/27).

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
  - **ağın kurulumunun (cloud-init) başlatması atlanırsa** Debian 13'te
    sunucu sürekli "açılıyor" durumunda kalıyordu. Sitelerin programları
    ve zamanlanmış görevleri çalışmayı sürdürdü, hiçbir hizmet hata
    vermedi. Ama panel kendi açılış adımlarını, sitelerin sınırlarının
    içine taşınmasını ve güncelleme denetimini reddediyordu. Ubuntu
    24.04'te sunucu açılışını yine de tamamladı;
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
  yüklenmez. Zamanlayıcı çalışırken maskelenirse systemd onu hatalı sayar;
  sistem de
  `sudo systemctl reset-failed celikpanel-database-remote-firewall.timer`
  çalıştırılana kadar `degraded` görünür.
- **CelikPanel dosyasını yazamazsa** (örneğin disk doluysa) önceki metin
  kalır ve CelikPanel on dakikada bir yeniden dener. Yazma başarısız
  olduğunda ya da ajan önceki metni bulduktan bir saat sonra metin hâlâ
  duruyorsa yönetici **Şu anki sorunlar**'da ve **Dışarıya açık olanlar**
  kartında, ajanın günlüğünü gösteren tek bir satır görür
  (`sudo journalctl -u celikpanel-agent | grep 'database remote access'`).
  Okunamayan bir zamanlayıcı dosyası da böyle bir satır gösterir.

## Sunucu alpha.150 ya da öncesinde yeniden başlatıldıysa ve açılışını tamamlamadıysa

Böyle bir sunucu, açılışı tamamlanana kadar güncellemeyi denetleyemez ve
kuramaz. Bu durum Debian 13'te görüldü; Ubuntu 24.04'te laboratuvarın
sunucusu her yeniden başlatmada açılışını kendiliğinden tamamladı.
Sunucunun yöneticisi sunucunun kendisinde çalışır:

1. `systemctl is-system-running` komutu `starting` yanıtını verir.
2. `sudo journalctl -b --no-pager | grep -e 'ordering cycle'` komutu
   "Job <birim>/start deleted to break ordering cycle" satırını gösterir;
   `<birim>`, atlanan başlatmadır. Debian 13'te bu
   `cloud-init-network.service` olur.
3. Onu başlatın: `sudo systemctl start -- <birim>`. Açılışın yapmadan
   bıraktığı iş budur; laboratuvarda sunucu beş saniye sonra açılışını
   tamamlamıştı.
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
- **Geri döndürülen bir güncelleme isteği**, aynı sürüme yapılan sonraki
  bir güncelleme başarılı olduğunda artık başarılı olarak kaydedilmez:
  başarısız olmuş bir istek olarak kalır, sunucunun kurtarma kaydı da
  sunucunun geri döndürüldüğünü söylemeyi sürdürür. Önceden sonraki
  başarı, önceki isteği de başarılı olarak yeniden yazıyordu.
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
- **Açılışını tamamlamamış bir sunucunun yeniden başlatılmasından önce
  açık bırakılmış bir sayfa**, sunucunun açılışını tamamlamadığını
  söyleyen yanıtın üstünde "Sunucu güncellemeye hazır." satırını ve
  basılabilir bir **Güncelle** düğmesini göstermeyi sürdürebilir. Düğmeye
  basmak hiçbir şeyi değiştirmez; yeni açılan bir sayfa sunucuda
  değişikliklerin geçici olarak yapılamadığını söyler ve düğmesi
  basılamaz.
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

Laboratuvar denetimi bitti: deneme sunucusu çiftinde, bir Debian 13
sunucusunda (PostgreSQL 17, MariaDB 11.8) ve bir Ubuntu 24.04 sunucusunda
(MariaDB 10.11), 29 Kasım 2026'da UTC yaklaşık 05:45 ile 07:35 arasında
bir çalışma. İki sunucu da alpha.150 ile, bir veritabanı için listelenmiş
bir adres ve önceki zamanlayıcı metniyle başladı ve panelin kendi
güncelleme sayfasından bu sürümün derlemelerine güncellendi. Çalışma
boyunca dışarıdan bir denetim, veritabanı portlarını listelenmemiş bir
adresten saniyede bir denedi. Aşağıdaki sayılar ölçüldüğü gibidir;
laboratuvarın karşılaştıkları "Bilinen sınırlar" bölümündedir.

- **alpha.150'de, güncellemeden önce.** Debian 13, üç yeniden başlatma:
  ikisi sunucuyu "açılıyor" durumunda bıraktı
  (`cloud-init-network.service` başlatması atlandı), biri süzgecin kendi
  başlatmasını atladı: veritabanı portu listelenmemiş adrese 22 saniye
  boyunca yanıt verdi. Ubuntu 24.04, altı yeniden başlatma: hiçbiri
  sunucuyu "açılıyor" durumunda bırakmadı; biri süzgecin kendi
  başlatmasını atladı (21 saniye), beşi `cloud-init.service` başlatmasını
  atladı ve sunucu yaklaşık on saniye içinde açılışını tamamladı.
- **Yarı açılmış bir sunucudan çıkış yolu** (Debian 13, alpha.150'de):
  `sudo systemctl start -- cloud-init-network.service` hemen döndü, sunucu
  beş saniye sonra açılışını tamamlamıştı ve **Güncellemeleri denetle**
  bundan sonra sürümü sundu.
- **Güncelleme**, düğmeye basılmasından sayfanın bittiğini söylemesine
  kadar 70 ile 76 saniye sürdü. Zamanlayıcı dosyası, güncellenmiş ajan
  başladıktan yaklaşık on saniye sonra düzeltildi. Hiçbir şey yeniden
  başlatılmadı, süzgecin kuralları olduğu gibi yüklü kaldı ve
  listelenmemiş adrese yanıt verilmedi.
- **Güncellemeden sonraki yeniden başlatmalar:** iki sunucuda toplam
  yedi. Hiçbir başlatma atlanmadı; süzgeç açılışın yaklaşık 3,5 ile 4,3.
  saniyeleri arasında, ağın hizmeti başlamadan önce (yaklaşık 5 ile 7.
  saniyeler) yüklendi; her sunucu 12 ile 20 saniye içinde açılışını
  tamamladı. Bütün çalışma boyunca listelenmemiş adrese yalnız yukarıda
  anılan iki alpha.150 yeniden başlatmasında yanıt verildi.
- **Bu sürümde yarı açılmış bir sunucu** (Debian 13, önceki metin elle
  geri konarak): ajan dosyayı o açılışın yaklaşık üçüncü dakikasında
  düzeltti. **Güncellemeleri denetle** ve **Güncelle** sunucunun
  açılışını tamamlamadığını söyledi, `cloud-init-network.service` adını
  ve komutu verdi. Komuttan sonra aynı sayfa güncellemeyi başlattı ve
  güncelleme tamamlandı.
- **Elle değiştirilmiş bir zamanlayıcı dosyası** iki sunucuda da olduğu
  gibi kaldı; yönetici tek bir satır gördü, bayi ve müşteri hiçbir satır
  görmedi. Satır, üç satır eklendikten 16 ve 38 saniye sonra kalktı.
  **Maskelenmiş bir zamanlayıcı** iki sunucuda da maskeli kaldı ve
  kurallardaki bir değişiklik uygulandı. **Son kuralın kaldırılması**
  (Debian 13) sahibin dosyasını yerinde, durdurulmuş ve kapatılmış olarak
  bıraktı.
- **Yazılamayan bir zamanlayıcı dosyası** (deneme için değiştirilemez
  yapıldı, iki sunucuda): yöneticinin satırı göründü, satırın verdiği
  komut da nedeni gösterdi. Neden kaldırıldıktan sonra, başarısız
  denemeden on dakika sonraki deneme dosyayı düzeltti ve satır bir
  dakika içinde kalktı.
- **Güncelleyicisi öldürülen bir güncelleme**, iki sunucuda da yarım
  dakika sonra kendiliğinden önceki sürüme döndü. **Güncelle**'ye basan
  tarayıcının sayfası kendiliğinden "Güncelleme tamamlanmadı; önceki
  sürüm geri yüklendi" bildiriminde durdu; güncelleme aynı tarayıcıdan
  yeniden başlatıldı ve tamamlandı.
- **Geri dönmek:** alpha.150'den, başarısız olacak biçimde hazırlanmış
  bir sürüme yapılan güncelleme kendiliğinden alpha.150'ye döndü ve
  zamanlayıcı dosyasına dokunmadı. alpha.150'nin kendi kural değişikliği
  ise düzeltilmiş bir dosyanın üstüne önceki metni geri yazdı;
  "alpha.150'ye dönmek" bölümünde anlatıldığı gibi.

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
