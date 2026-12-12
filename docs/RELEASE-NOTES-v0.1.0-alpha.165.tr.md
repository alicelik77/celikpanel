# v0.1.0-alpha.165

[English](RELEASE-NOTES-v0.1.0-alpha.165.md)

> **Yayımlandı**, 12 Aralık 2026 (UTC): sürüm commit'i `c363fddcd`, GitHub ön sürümü 06:26:11Z, indirme portalı yaklaşık 06:29Z (dış denetim 27/27).

**Tek başına çıkan bir güvenlik düzeltmesi.** Panelin isteğe bağlı VPN'i
kurulu bir sunucuda VPN'in kuralları (cihazlarının neye ulaştığını sınırlayan
kurallar ve trafiklerini internete taşıyan kural), sunucunun güvenlik duvarı
hizmeti yeniden başlatıldığında ya da yeniden yüklendiğinde siliniyordu ve
VPN çalışmaya devam ederken onları hiçbir şey geri koymuyordu. Artık VPN'in
kendi yapılandırma dosyasının satırlarından, panel olsa da olmasa da,
silindikten en çok yaklaşık 30 saniye (artı birkaç saniye) sonra
kendiliğinden geri gelirler. Panelin veritabanı düzeni değişmez (şema 82
kalır). **Kurulu panelleri yalnız sahibi, panelin kendi güncelleme
ekranından günceller.**

## alpha.164'ten güncelleme

1. Önceden olduğu gibi panelin kendi güncelleme ekranından güncelleyin.
2. **Panelin veritabanı düzeni değişmez** (şema 82 kalır). Yeni panel
   başlamadan önce başarısız olan bir güncelleme kendiliğinden alpha.164'e
   döner. Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.164'e
   dönmek" bölümüne bakın.
3. Kimsenin oturumu kapanmaz. Güncelleme hiçbir siteyi, web sunucusunu, PHP
   hizmetini, veritabanını, posta hizmetini, DNS hizmetini, güvenlik duvarını
   ya da programı yeniden başlatmaz: her biri çalışan sürecini korur. **VPN
   yeniden başlatılmaz** ve cihazları bağlı kalır.
4. VPN'i olan bir sunucuda, yeni panel başladıktan sonra çoğunlukla on
   dakika içinde panelin yardımcısı VPN kuralları koruyucusunu (aşağıda)
   yerine koyar ve zamanlayıcısını bir kez açar. Bunu, her başlangıçtan
   sonra VPN'in sınırını denetleyen adımda yapar; bu adım başlangıçta
   panelin öteki işlerinin arkasında sırasını bekler ve beş dakikada bir
   yeniden dener. Bu sürümde kurulan bir VPN onu kurulumunun sonunda alır.
   VPN'i olmayan sunucuya hiçbir şey gelmez.

## Bu sürüm ne getirir

### VPN'in kuralları kendiliğinden geri gelir

**Ne oluyordu:** VPN'in kuralları, `/etc/wireguard/wg0.conf` dosyasının
satırlarının VPN başlarken kurduğu kendi tablolarında durur. Sunucunun
güvenlik duvarı hizmetinin (`nftables.service`; kural dosyası her tabloyu
silerek başlar, Debian paketi güncellenirken onu yeniden başlatır) yeniden
başlatılması ya da yeniden yüklenmesi, ya da `nft flush ruleset`, VPN
cihazları bağlı olarak çalışmaya devam ederken bu tabloyu siliyordu. VPN
yeniden başlatılana kadar cihazları sınırlanmıyordu: birbirlerine
ulaşabiliyorlardı; sunucunun özel ya da VPN adresinde dinleyen hizmetlerine
ve yanıtları sunucunun üzerinden dönen, sunucunun arkasındaki her şeye
(örneğin kapsayıcılara ya da sunucuyu ağ geçidi olarak kullanan özel bir
ağa) ulaşılabiliyordu. Bütün kural takımının silindiği yerde panelin
güvenlik duvarının kendi kuralları da, onun koruyucusu onları geri koyana
kadar yoktu. VPN üzerinden önceden açılmış bağlantılar çalışmayı sürdürdü;
internete yeni bağlantılar açılamadı. Şu anki sorunlar bir saat içinde
bununla ilgili bir satır gösteriyor ve VPN yeniden başlatılınca kuralların
yeniden yükleneceğini söylüyordu.

**Şimdi ne görülür:** olağan durumda hiçbir şey. Panelin yardımcısının root'a
ait olarak yazdığı üç dosyadan oluşan VPN'e ait küçük bir koruyucu
(`/usr/local/libexec/celikpanel-vpn-guard`,
`/etc/systemd/system/celikpanel-vpn-guard.service` ve
`celikpanel-vpn-guard.timer`) 30 saniyede bir VPN'in çalışıp çalışmadığına ve
kurallarının yüklü olup olmadığına bakar. Silinmişlerse onları kuran
`/etc/wireguard/wg0.conf` satırlarını, önce sınırı, yeniden çalıştırır:

- **Yalnız her şey silindikten sonra.** Sınır yalnız bütün kuralları
  gitmişse geri konur; VPN'in kurallarının yalnız bir kısmı gitmişse bu
  sunucuda yapılmış bir değişikliktir, olduğu gibi bırakılır ve sunucunun
  günlüğünde söylenir.
- **Yalnız CelikPanel'in kendi satırları, tam CelikPanel'in yazdığı biçimde**
  `[Interface]` altında duruyorlarsa çalıştırılır. Sunucu sahibinin
  değiştirdiği ya da kaldırdığı bir satıra, dosyanın öteki satırlarına ve
  sahibin kendi VPN yapılandırmasına dokunulmaz; sunucunun günlüğü bunu
  söyler. Dosyadan okunan hiçbir şey çalıştırılmaz; dosya hiç değiştirilmez.
- **Cihazları internete çıkaran kural yalnız sınırdan hemen sonra** ve
  yalnız sınır bütünken geri gelir. Dosya sınırın satırını birebir
  tutmuyorsa hiçbir şey geri konmaz: cihazlar sınır olmadan internete
  çıkarılmaz.
- **Panel olmadan da çalışır:** CelikPanel'in öteki koruyucuları gibi
  sunucunun sıradan bir zamanlayıcısıdır; panel durdurulsa ya da kaldırılsa
  da çalışmaya devam eder.
- **Hiçbir şeyi yeniden başlatmaz:** ne VPN'i, ne cihazlarını, ne güvenlik
  duvarını.
- Kuralları her geri koyduğunda sunucunun günlüğüne
  (`journalctl -u celikpanel-vpn-guard`) bir satır yazar; bir şeyi olduğu
  gibi bırakmaya başladığında ya da bir şeyi yapamadığında da nedeniyle
  birlikte bir satır yazar. Her şeyi yüklü ya da VPN'i durmuş bulan bir
  bakış hiçbir şey yazmaz. nft bir satırı almadığında ya da kurallar
  okunamadığında çalışması hatayla biter; böylece
  `systemctl status celikpanel-vpn-guard` de bunu gösterir.

**Şu anki sorunlar satırı**, yüklü olmayan kurallar için, o sunucudaki
koruyucunun son bulduğuna göre konuşur. Yalnız koruyucu çalışırken (yerinde
ve zamanlayıcısı çalışıyorken) kuralların yaklaşık yarım dakika içinde
kendiliğinden geri geldiğini ve bir şey yapmak gerekmediğini söyler; satır
birkaç dakika sonra hâlâ duruyorsa yönetici VPN'i
`sudo systemctl restart wg-quick@wg0` ile yeniden başlatır (bağlı
cihazların tüneli birkaç saniye kesilir ve cihazlar kendiliğinden yeniden
bağlanır). Koruyucu kuralları geri koyamadıysa, olduğu gibi bıraktıysa,
henüz yerinde değilse, yerine konması bitmediyse, kapalıysa ya da
durdurulmuşsa, bir dosyası eksikse ya da değiştirilmişse satır hangisi
olduğunu söyler ve VPN'in
yeniden başlatılmasının yanında onun için gereken komutu verir. Satırı hangi
bakış açmış olursa olsun, panel iki dakika içinde ve satır durduğu sürece
iki dakikada bir yeniden bakar; böylece kurallar geri gelince satır da kısa
sürede kalkar. Bununla ilgili e-posta ancak satır bir süre durduktan sonra
gider ve koruyucunun açık olup olmadığını söyler. Düğme yoktur:
kendiliğinden olan şeyin düğmeye ihtiyacı yoktur.

**Kapatmak:** `sudo systemctl disable --now celikpanel-vpn-guard.timer`.
CelikPanel onu yeniden açmaz. Sunucu sahibinin değiştirdiği bir koruyucu
dosyası olduğu gibi kalır, sahibin kaldırdığı bir koruyucu dosyası yeniden
yazılmaz. **Elle kaldırmak**, artık paneli olmayan bir sunucuda:
zamanlayıcıyı yukarıdaki gibi kapatın, üç dosyayı silin, sonra
`sudo systemctl daemon-reload` çalıştırın.

**VPN'i panelden kaldırmak** (WireGuard bileşeni) koruyucuyu da kaldırır;
sahibin değiştirdiği bir koruyucu dosyası kalır ve ajanın günlüğünde
(`journalctl -u celikpanel-agent`) adıyla söylenir.

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

**Bu güncellemeden önce hiçbir şey yapmak gerekmez.**

VPN'i olan ve kuralları zaten gitmiş olabilecek bir sunucuda (VPN son
başladığından beri güvenlik duvarı hizmeti yeniden başlatıldıysa) kurallar
güncellemeden sonra çoğunlukla on dakika içinde kendiliğinden geri gelir.
Onları hemen geri koymak için yönetici sunucuda şunu çalıştırır:

`sudo systemctl restart wg-quick@wg0`

Bağlı cihazların tüneli birkaç saniye kesilir ve cihazlar kendiliğinden
yeniden bağlanır.

## Güncellemeden sonra ne beklenir

- **Kimsenin oturumu kapanmaz.** Güncelleme, her güncellemede olduğu gibi,
  sunucudaki paneli ve yardımcısını yeniden başlatır.
- **Güncelleme hiçbir siteyi, web sunucusunu, PHP hizmetini, veritabanını,
  posta, DNS, FTP ya da SSH hizmetini, güvenlik duvarını, VPN'i ya da
  programı yeniden başlatmaz:** her biri çalışan sürecini korur. Web sunucusu
  ya da posta hizmeti, yeni panel başladığında yapılandırmasını bir kez
  yeniden okuyabilir.
- **VPN'i olan bir sunucuda:** yeni panel başladıktan sonra çoğunlukla on
  dakika içinde koruyucunun üç dosyası belirir ve zamanlayıcısı
  etkinleştirilir.
  `systemctl status celikpanel-vpn-guard.timer` bunu gösterir.
- **Barındırılan bir sitenin ziyaretçisinin fark ettiği:** güncelleme
  sırasında da sonrasında da hiçbir şey.

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme, önceden olduğu gibi panel olmadan çalışır.**
- **VPN'in yapılandırma dosyası** koruyucu tarafından değiştirilmez; sınırın
  satırı ve maskeleme satırı alpha.163'ün yazdığı gibidir.
- **Güvenlik duvarı hizmeti ve kural dosyası** değiştirilmez: koruyucu onları
  izler, onlardan hiçbir şey istemez.
- **Hiçbir yetki değişmez.**
- **alpha.164 notlarının "Bu sürüm neyi değiştirmez" bölümündeki maddeler
  olduğu gibi kalır.**

## alpha.164'e dönmek

- **Başarısız olan bir güncelleme**, yeni panel başlamadan önce
  **kendiliğinden alpha.164'e döner.**
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel geri dönüş yolu sunmaz
  ve sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi reddeder.
- **alpha.164 böyle bir sunucuda yeniden çalışsaydı**, koruyucunun dosyaları
  ve zamanlayıcısı kalır ve çalışmaya devam ederdi: yalnız VPN'in yapılandırma
  dosyasına ihtiyaç duyarlar. alpha.164 onları tanımaz; bu yüzden orada VPN'i
  kaldırmak onları bırakırdı; çalışan bir VPN yokken hiçbir şey yapmazlar ve
  `sudo systemctl disable --now celikpanel-vpn-guard.timer` onları kapatır.

## Bilinen sınırlar

- **Kısa bir aralık kalır.** Kuralların silindiği an ile koruyucunun bir
  sonraki bakışı arasında en çok yaklaşık 30 saniye (artı birkaç saniye)
  vardır; bu sürede VPN'in cihazları yukarıda anlatıldığı gibi sınırlanmaz.
  Bu aralığı çekirdekte kapatmak incelendi ve yapılmadı: başka programların
  yazdığı genel yönlendirme anahtarı onu geri açardı.
- **nft'nin almadığı bir satır** günlükte adıyla söylenir. Sınırın satırı her
  bakışta yeniden denenir; cihazları dışarı çıkaran kural onsuz geri konmaz.
- **Meşgul bir sunucuda** koruyucu, panelin başlangıçtan sonraki adımı
  çalışabildiğinde yerine konur; o zamana kadar alpha.164'e göre hiçbir şey
  değişmez.
- **CelikPanel'in satırlarından hiçbirini birebir tutmayan bir yapılandırma
  dosyası** (örneğin Windows satır sonlarıyla yazılmış ya da satırları elle
  düzenlenmiş) koruyucu almaz. Koruyucu yerindeyken bir satır sonradan
  değiştirildiyse koruyucu onu çalıştırmaz, günlük bunu söyler ve VPN'i
  yeniden başlatmak dosyayı olduğu gibi çalıştırır.
- **Sahibin sınırın satırını kaldırdığı ya da değiştirdiği bir sunucuda**
  güvenlik duvarının kurallarının silinmesi, o ana kadar yüklü duran sınırı
  da internete çıkışı da götürür ve koruyucu ikisini de geri koymaz: VPN
  yeniden başlatılana kadar cihazlar, önceki sürümlerde olduğu gibi,
  sunucuya ve birbirlerine ulaşır, internete ulaşamaz. Koruyucunun günlüğü
  bunu söyler; Şu anki sorunlar bunun için bir satır göstermez.
- **Başka güvenlik duvarı araçları** (firewalld, ufw) bu sürümde
  denenmedi.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.
- **alpha.164'ün bilinen sınırları olduğu gibi kalır**
  ([alpha.164 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.164.tr.md)).

## Laboratuvarda denenenler

Son derleme 12 Aralık 2026'da iki laboratuvar sunucusunda denendi:
PowerDNS'li Debian 13 ve BIND'li Ubuntu 24.04. İkisi de panelin isteğe
bağlı VPN'i kurulu ve cihazlar bağlıyken alpha.164'ü çalıştırıyordu;
ikisi de panelin güncelleme ekranından güncellendi.

- **Güncelleme:** kimsenin oturumu kapanmadı; hiçbir hizmet, VPN ya da
  güvenlik duvarı hizmeti yeniden başlatılmadı (posta hizmeti
  yapılandırmasını bir kez yeniden okudu). Ziyaretçilerin sayfaları baştan
  sona yanıt verdi. Koruyucu iki sunucuda da panelin açılışından 8 dakika
  sonra yerindeydi. Ubuntu sunucusunda VPN'in kuralları güncellemeden önce
  silinmişti: Şu anki sorunlar bunu ve koruyucunun ne zaman geleceğini
  söyledi; koruyucu yerine konduktan 2 saniye sonra, hiçbir şey yeniden
  başlatılmadan, kuralları geri koydu.
- **Kuralların silinmesi:** iki sunucuda güvenlik duvarı hizmeti yeniden
  başlatıldıktan ve `nft flush ruleset` çalıştırıldıktan sonra, Debian'da
  ayrıca hizmet yeniden yüklendikten, durdurulduktan ve başlatıldıktan
  sonra VPN'in kuralları en çok 32 saniye içinde eskisiyle birebir aynı
  olarak geri geldi. Debian'da bu, panel ve yardımcısı durdurulmuşken ve
  sunucu yeniden başlatıldıktan sonra da böyle oldu. Koruyucu kuralları her
  geri koyuşunda günlüğe satırını yazdı. Hiçbir bakışta cihazları dışarı
  çıkaran kural sınır olmadan yüklü görülmedi.
- **Sahibin dosyası:** sınırın satırı yorum satırına çevrildiğinde (iki
  sunucu) üç dakika boyunca hiçbir bakışta bir şey geri konmadı. Bir cihaz
  internete ulaşamadı; sunucuya ve başka bir cihaza ulaştı, günlük nedenini
  bir kez söyledi. Satır kaldırıldığında ya da tek bir karakteri
  değiştirildiğinde de (Debian) hiçbir şey geri konmadı. Dosya eski hâline
  getirildiğinde kurallar koruyucunun bir sonraki bakışında geri geldi.
- **Olduğu gibi bırakılanlar:** ötekiler dururken elle kaldırılan tek bir
  sınır zinciri (Debian) ve bilerek durdurulan bir VPN (Ubuntu). VPN'in,
  koruyucunun bir bakışıyla aynı saniyede yeniden başlatılması tek bir kural
  takımı bıraktı.
- **Koruyucunun zamanlayıcısı durdurulmuşken:** Şu anki sorunlar,
  İngilizce ve Türkçe olarak, koruyucunun kapalı ya da durdurulmuş olduğunu
  ve kuralları kendiliğinden geri koyan bir şey olmadığını söyledi.
  Zamanlayıcı başlatıldıktan 2 saniye sonra kurallar geri geldi.
  Zamanlayıcı devre dışı bırakılmış ama hâlâ çalışıyorken (Ubuntu) koruyucu
  kuralları geri koymayı sürdürdü.

Bu sürümün daha önceki bir derlemesi aynı iki sistemde 11 ve 12 Aralık'ta
denendi. O deneme, son derlemenin düzelttiği ve yukarıdaki denemenin
kapsadığı iki kusur buldu: sınırın satırı yorum satırına çevrilmişken
cihazları dışarı çıkaran kural tek başına geri konuyordu ve koruyucunun
zamanlayıcısı durdurulmuşken Şu anki sorunlar kuralların kendiliğinden
geri geleceğini söylüyordu. O deneme, son derlemenin denemesinde
yinelenmeyen şunları da gördü: başarısız bir güncelleme iki dakikadan kısa
sürede kendiliğinden alpha.164'e döndü; VPN panelden kaldırılınca koruyucu
da onunla birlikte kalktı; VPN'i olmayan bir sunucuya koruyucu konmadı;
sahibin değiştirdiği bir koruyucu dosyası korundu; koruyucu, dil ayarı
Türkçe iken güvenlik duvarının yanıtlarını doğru okudu.

Denenmeyenler: firewalld ve ufw, `netfilter-persistent`, nftables paketinin
yeniden kurulması, doğrudan alpha.163'ten güncelleme, tamamlanmış bir
güncellemeden sonra alpha.164'e dönüş, uyarı e-postalarının metni
(laboratuvar sunucularında onaylanmış bir yönetici adresi yoktu) ve Arch
Linux.

## Kanıt

Şema değişikliği yok: şema 82 kalır (geçiş yok, yeni tablo yok, yeni ayar
satırı yok). VPN sınırının saklanan yanıtına isteğe bağlı bir alan (`guard`,
koruyucunun sabit durumlarından biri), panelin yardımcısına koruyucunun
durumunun bir okuması (`Agent.VPNRulesGuardV1`, yalnız okur) eklenir;
önceki bir panel ikisini de yok sayar. Sürüm sırası 164 → 165. Risk özetinin
özeti değişmez.

Bölümlere göre testler:

- Koruyucunun betiği, kabukla, nft, wg ve systemctl yerine geçenlere karşı
  çalıştırılarak: `TestVPNGuardPutsTheTableBackFromTheConfigurationsLines`,
  `TestVPNGuardPutsBackOnlyWhatAClearingTook`,
  `TestVPNGuardCompletesTheMasqueradeItOwes`,
  `TestVPNGuardRunsNoLineTheConfigurationDoesNotHoldExactly`,
  `TestVPNGuardEarlierFormIsNotLetOutWithoutTheLimit`,
  `TestVPNGuardNeverLetsOutWithoutTheLimit`,
  `TestVPNGuardEveryPutBackWritesItsLine`,
  `TestVPNGuardReadsTheSectionAsWgQuickDoes`,
  `TestVPNGuardDoesNothingWhenTheVPNIsNotUp`,
  `TestVPNGuardReadsNftInTheCLocale`,
  `TestVPNGuardLeavesAGapThatClosesByItself`,
  `TestVPNGuardOpensNothingWithoutTheFilter`,
  `TestVPNGuardJournalsAChangedReasonOnce`,
  `TestVPNGuardNamesTheOwnersOtherLines`; gerçek nft ile özel bir ağ ad
  alanında, `TestVPNGuardPutsTheTableBackForReal`.
- Koruyucunun metni ve nerede kurulduğu:
  `TestVPNGuardScriptCarriesTheConfigurationsExactLines`,
  `TestVPNGuardFilesAreSealed`, `TestVPNGuardIsMadeOnlyForCelikPanelsLines`.
- Yerine konması, durumu ve kaldırılması:
  `TestVPNGuardIsPutInPlaceOnlyWhereCelikPanelsVPNIs`,
  `TestVPNGuardFinishesAPlacementThatDidNotFinish`,
  `TestVPNGuardKeepsWhatTheOwnerChanged`, `TestVPNGuardWithoutItsRecord`,
  `TestVPNGuardFilesBelongToRoot`, `TestVPNGuardStateFollowsItsOwnFinding`,
  `TestVPNGuardIsOnOnlyWhileItsTimerRuns`,
  `TestVPNFilterStepPutsTheGuardInPlace`, `TestVPNGuardReadFillsItsState`,
  `TestSetupVPNWritesTheFilterRecordBeforeTheLine`,
  `TestVPNRemovalTakesTheGuardAlong`.
- Şu anki sorunlar satırı: `TestVPNRulesNotLoadedLineIsWordedByTheGuardsState`,
  `TestVPNReadKeepsTheGuardsLatestState`,
  `TestVPNReadComesSoonWhileRulesAreNotLoaded`,
  `TestVPNNotLoadedLineLeavesSoonWhoeverRaisedIt`;
  ekranda, `web/tests/vpn-rules-guard.test.mjs`.

`TestVPNGuardPutsTheTableBackForReal`, nft'si olmayan ya da ayrıcalıksız ağ
ad alanlarına izin vermeyen bir sistemde atlanır; CI günlüğü atlanan
testleri listelemez, bu yüzden orada çalışıp çalışmadığı görünmez.
