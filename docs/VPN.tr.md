# VPN (WireGuard)

[English](VPN.md)

Yönetici VPN'i sunucuda kurar (UDP 51820, arayüz `wg0`, tünel `10.8.0.0/24`, sunucu
`10.8.0.1`); VPN hakkı olan müşteri ve bayiler cihaz ekler. Her cihaz yapılandırması tam
tüneldir (`AllowedIPs = 0.0.0.0/0`, DNS `1.1.1.1`). Kullanımı: kullanıcı kılavuzunun VPN
bölümü (`docs/guide/tr/30-vpn.md`).

## VPN kullanıcılarındaki bir değişiklik nasıl uygulanır (25 Aralık 2026) {#apply}

Bir değişiklik yeni yapılandırmayı `wg0.conf`'un yanına yazar, çalışan arayüzü `wg-quick strip`
ve `wg syncconf wg0` ile ona getirir, sonra onu `wg0.conf` olarak yerine koyar. İki araç
girdisini CelikPanel'in kendi klasöründen, `/etc/wireguard/.celikpanel-wg-apply`'dan okur
(izin 0700, dosyalar 0600); çünkü Ubuntu 26.04'teki AppArmor bir yapılandırmayı yalnız
`/etc/wireguard` altından okumalarına izin verir. CelikPanel sistemin AppArmor dosyalarını
değiştirmez. Klasör yalnız bir değişiklik uygulanırken vardır. Çökmenin bıraktığını bir sonraki
değişiklik, ajanın açılışı ya da WireGuard'ın kaldırılması siler; başkasının içine koyduğu
dosya kalır.

**Başarısız olursa.** Çalışan arayüzü değiştirebilen ilk çağrı `wg syncconf`'tur. Ondan önceki
bir hata nedeniyle birlikte temiz biter ve sunucu serbest kalır. O başladıktan sonra geri
alınamayan bir hatada ajan, arayüzde ne olduğunu kanıtlayamadığı için bir sonraki açılışına
kadar sunucudaki her değişikliği tutar.

**Tutulan sunucu.** Sunucunun sahibi `sudo systemctl restart celikpanel-agent` çalıştırır:
yalnız ajan yeniden başlar, denetimini açılışta bitirir ve değişiklikleri yeniden kabul eder.
Yine tutuluyorsa önce VPN kapatılır, sonra ajan yeniden başlatılır:

```
sudo systemctl disable --now wg-quick@wg0
sudo systemctl restart celikpanel-agent
```

WireGuard bileşenindeki **Başlat**, VPN'i başlatır ve sunucuyla birlikte açılmasını da yeniden
sağlar.

## VPN istemcisi neye ulaşır (VPN'in süzgeci, 8 Aralık 2026; düzeltme turları 10 Aralık 2026) {#forward-filter}

**Yanlış olan.** VPN'in ilk sürümünden (v0.1.0-alpha.1) beri VPN'in nftables tablosu
`inet celikpanel_vpn` yalnız bir maskeleme (masquerade) kuralı tutuyordu. VPN kurulumu IPv4
yönlendirmesini yalnız tünel için değil bütün sunucu için açar (`net.ipv4.ip_forward=1`).
VPN trafiğini hiçbir şey süzmüyordu; bir cihaz, kaynak adresi sunucununki olarak,
sağlayıcının özel ağına, bulut üst veri adreslerine ve başka hesapların VPN cihazlarına
ulaşabiliyordu; sunucudaki bir program da (herhangi bir hesabın sitesi) herhangi bir cihaza
bağlantı açabiliyordu.

**Kural.** Aynı tabloda, maskeleme zinciri `postrouting` dışında, üç zincir (filter kancası,
öncelik 0, varsayılan kabul) sayarak düşürür. Her kural `wg0`'ı giriş ya da çıkış olarak
anar; VPN'e girmeyen ve VPN'den çıkmayan trafik asla eşleşmez; sunucunun öteki arayüzleri
arasındaki yönlendirme sunucunun kendi güvenlik duvarının kararında kalır.

1. **`forward`**, sunucunun yönlendirdiği paketler:
   - bir cihazın `wg0`'a giden paketi (bir cihazdan ötekine);
   - bir cihazdan gelen her IPv6 paketi (tünel yalnız IPv4'tür; yalnız kendi `/32`
     adresine izin verilen eşlerden gelen IPv6'yı WireGuard zaten düşürür);
   - bir cihazın, başka bir makinenin kamusal adresi olmayan bir adrese giden paketi: tek
     kuralın IPv4 önekleri, `netguard.InternalIPv4Prefixes()` (`internal/netguard`; vekil
     site denetimi ve hesapların uzak yedek hedefleri aynı kurala göre karar verir, bir test
     kümeyi `netguard.IsInternal` ile eşit tutar): yerel döngü, özel, paylaşılan,
     169.254.169.254 ile bağlantı-yerel, bir sağlayıcının platform adresi `168.63.129.16`,
     belgeleme, çoklu yayın ve ayrılmış aralıklar;
   - bir cihazın maskeleme arayüzünden başka bir arayüzden çıkacak paketi;
   - bir cihazın 25 numaralı porta TCP'si: posta bir cihazdan kendi sağlayıcısının gönderim
     portlarıyla çıkar, asla doğrudan bu sunucunun adresinden çıkmaz;
   - başka bir arayüzden `wg0`'a doğru yeni bir akış (cihaza yalnız yanıtlar ulaşır);
   - akışı açanın yönünde `wg0`'a giden her paket (ikinci düzeltme turu): süzgeç
     eklendiğinde zaten açık olan, bir cihaza doğru akış da kesilir, yalnız yenileri değil.
     Bir cihazın kendi akışlarına dokunulmaz: onların `wg0`'a giden paketleri yanıttır.
2. **`output`**, sunucunun kendi gönderdiği paketler, root dışındaki herhangi bir hesaptan:
   `wg0`'a doğru yeni bir akış ve (ikinci düzeltme turu) akışı açanın yönünde `wg0`'a giden
   her paket; böylece süzgeç eklenmeden önce açılmış bir bağlantı da kesilir. Barındırılan
   bir sitenin ya da programın kodu bir VPN cihazına bağlantı açamaz. Root hariç tutulur;
   sunucunun sahibi bir cihazı sunucudan yine deneyebilir. Soketi olmayan bir paket
   (çekirdeğin kendi sıfırlamaları ve ICMP hataları) eşleşmez: kuralın hesap eşleşmesi
   soketsiz paketle eşleşmez, ve bu paketler bir cihazın kendi trafiğine yanıttır, yani
   zaten yanıt (kurulu ya da ilişkili) sayılır.
3. **`input`**, sunucunun kendisine gelen paketler: `wg0`'dan gelen her IPv6 paketi ve
   aynı kamusal-olmayan kümedeki, tünelin sunucu adresi `10.8.0.1` dışındaki bir adrese
   giden IPv4. Bir cihaz, yalnız sunucunun özel ağ adresinde dinleyen bir hizmete ulaşamaz.

Sunucunun kamusal adreslerinde ve `10.8.0.1` üzerinde sunduğu şey, her yerden olduğu gibi,
güvenlik duvarının kararında kalır.

**Maskeleme arayüzü** kurulumdaki varsayılan rotanın arayüzüdür; adıyla hem maskeleme
satırına hem süzgeç satırına yazılır. Varsayılan rota sonradan başka bir arayüze geçerse
(adı değişen bir ağ kartı, bir köprü, ikinci bir çıkış), VPN yeniden kurulana kadar
cihazların trafiği düşürülür: süzgeç kapalı kalarak bozulur, asla açık kalarak değil.

**Kapsanmayan.** Sunucunun kamusal adreslerinde ve tünel adresinde sunduğu her şey,
güvenlik duvarının kararına göre; bir sağlayıcının, kuralda adı geçen adres dışındaki
kamusal adreslerdeki hizmetleri; internetten erişimi sunucunun dışında süzülen bir sunucu
(bir sağlayıcının ağ güvenlik duvarı): cihaz o zaman sunucunun kendi güvenlik duvarının
izin verdiğine ulaşır, bu da internetin ulaştığından fazla olabilir; ve sahibin adres
çevirisiyle yayımladığı bir kapsayıcı (container) portu: cihaz ona ulaşmaz.

**Nerede durur.** Süzgeç, maskeleme satırının hemen arkasındaki tek bir `PreUp`
satırıdır; maskeleme satırı önceki sürümlerin yazdığı gibi bayt bayt kalır (ikinci düzeltme
turu; ilk düzeltme turunun `PostUp` biçimi hiç yayımlanmadı). wg-quick `PreUp` satırlarını
arayüzü oluşturmadan, eşlerini, adreslerini ve rotalarını vermeden ve `PostUp` satırlarını
çalıştırmadan önce çalıştırır; bu yüzden arayüz süzgeçsiz hiçbir şey yönlendirmez. Satır
tek bir nft işlemidir: tabloyu ekler (maskeleme satırının verdiği yorumla; iki satır aynı
tabloyu anar), her zinciri ekler, boşaltır ve doldurur; bu yüzden her başlangıçta,
CelikPanel'in `PostDown` satırı olmayan bir yapılandırmada da güvenlidir. Her kural
`celikpanel-vpn-filter-v1` işaret yorumunu taşır: süzgecin sürümü. Sürüm 1 henüz
yayımlanmadı; bu tur satırını ve kurallarını geçiş adımı olmadan değiştirir. `PostDown`
bütün tabloyu siler; VPN, CelikPanel durmuş ya da kaldırılmış olsa da aynı çalışır (D-022).

wg-quick `PreUp` satırından sonra durursa (arayüz oluşturulamaz; örneğin çalışan çekirdeği
WireGuard modülünü yükleyemeyen bir sunucuda), tabloda yalnız süzgecin zincirleri kalır ve
sunucu VPN üzerinden hiçbir şey yönlendirmez. CelikPanel'in kurulumu bu tabloyu kendi
tablosu olarak tanır ve arayüz kapalıyken, kalmış tam bir tablo gibi kaldırır. Önceki bir
sürüm onu tanımaz: o sürüme dönüldükten sonra, yönetici bu kalıntıyı
`sudo nft delete table inet celikpanel_vpn` ile silene kadar (başka bir şey tutmaz) o
sürümün VPN kurulumu onu reddeder.

**Yeni kurulum** önce ajanın satır kaydını, sonra iki satırlı yapılandırmayı yazar. Kayıt
yazılamazsa yapılandırma yazılmaz: kurulum başarısız olur, değişiklikleri geri alınır ve
yanıt, sunucunun yöneticisinin disk alanı açacağını ya da ajanın özel durum klasörünü
yazılabilir yapacağını, sonra VPN'i yeniden kuracağını söyler. Panelden yapılan bir kurulum
ya da WireGuard kurulumu aşağıdaki adımı çalıştırır ve saatlik okumayı panelin bir sonraki
başlangıcını beklemeden hemen başlatır.

**VPN'i zaten çalışan sunucu** süzgeci panelin başlangıcından sonra bir adımla alır. Önce
salt-okur bir durum okunur: CelikPanel'in VPN kurmadığı ya da WireGuard yapılandırmasında
CelikPanel'in hiçbir işareti olmayan sunucuda hiçbir şey çalışmaz ve hiçbir şey gösterilmez.
Aksi hâlde adım kendi işinde (`vpn_forward_filter`), sunucu sakinken, arka plan değişiklik
kirasıyla (yan kapıların yöntemi), beşer dakika arayla en çok on iki kez dener:

- Yapılandırma ve çalışan tablo CelikPanel'in yazdığı gibiyse (süzgeçsiz ya da önceki bir
  sürümün satırıyla, o sürümün yazdığı gibi tam olarak): çalışan tablo zincirleri "tablo
  ekle" içermeyen tek bir işlemle alır (VPN yeniden başlıyor ve tablo yoksa işlem bütünüyle
  başarısız olur, adım yeniden dener); arayüz açık kalır, bağlı cihazların bağlantısı sürer.
  Tablo geri okunur, sonra ajanın kaydı yazılır, sonra yapılandırma satırı alır (yazma
  dosyayı yeniden okur, bu arada değişmişse reddeder), sonra tablo bir kez daha okunur.
  Arayüz kapalıysa yalnız kayıt ve yapılandırma yazılır. İkinci çalışma hiçbir şey
  değiştirmez.
- Önceki bir sürümün satırı ya da zincirleri yalnız o sürümün tam yazımıyla tanınır (ikinci
  düzeltme turu): önceki bir işareti taşıyan ama o sürümün yazdığından farklı olan bir satırı
  ya da zinciri sahip değiştirmiştir; ona dokunulmaz.
- Ajan, satırı yazdığına dair küçük bir kaydı kendi özel durumunda tutar. Kayıt bunu
  söylüyor ve yapılandırma satırsız biçime dönmüşse satırı sunucunun sahibi kaldırmıştır:
  hiçbir şey yazılmaz; Şu anki sorunlar bunu ve cihazların yeniden neye ulaşabileceğini
  söyler. Okunamayan bir kayıt, adımın bunu ayıramadığı anlamına gelir: hiçbir şey yazmaz ve
  Şu anki sorunlar kaydın dosyasını yöneticiye adıyla söyler.
- Sahibin kendi yapılandırması (CelikPanel'in biçiminden değiştirilmiş), başka ne tutarsa
  tutsun güncel satırı tam olarak tutuyorsa: satır yerindedir ve hiçbir şey yazılmaz (ikinci
  düzeltme turu). Çalışan tablo süzgeci tutuyorsa ya da arayüz kapalıysa süzgeçli sayılır;
  arayüz açık ve süzgeç yüklü değilse "yüklü değil"dir; süzgecin zincirleri değiştirilmişse
  sahibin çalışır durumdaki değişikliğidir (aşağıda). Aksi hâlde yapılandırmayı, tabloyu ya
  da yapılandırmanın izinlerini sahip değiştirmişse: hiçbir şey değiştirilmez; Şu anki
  sorunlar bunu eklenecek tam satırla söyler.
- Adım başarısız olursa: VPN olduğu gibi çalışmaya devam eder. Arayüz asla kapatılmaz,
  maskeleme kuralına asla dokunulmaz, çalışan tablonun aldığı zincirler kalır (yalnız
  sınırlar).

**Kaldırılan satır asla geri konmaz**, ajanın kaydı satırı CelikPanel'in yazdığını
söylediği yerde. Kayıt yalnız CelikPanel'in az önce kurduğu VPN'i kaldırdığı yerde (bir
kurulumun kendi geri alması) silinir. Kalan durumlar: kayıt dosyası ajanın özel durumundan
elle silinirse (ya da bu durum satır yazılmadan önceki bir yedekten geri yüklenirse),
satırsız önceki biçimdeki bir yapılandırma hiç satır verilmemiş gibi görünür ve adım satırı
panelin bir sonraki başlangıcında ekler. Bir yapılandırma yazımı başarısız olur ve kayıt da
geri konamazsa (ikisi de bozulan bir diskte), bir sonraki çalışma hiç yazılmamış bir satır
için "kaldırıldı" diyebilir; bu hiçbir şey yazmamak yönünde bir yanılmadır ve ajanın
günlüğü bunu söyler.

**Şu anki sorunlar** (yalnız yönetici) iki olguyu ayrı tutar: çalışan VPN zincirleri tutuyor,
ve yapılandırma satırı tutuyor. Bir satır, ancak bir okuma (VPN sayfası ya da saatlik okuma)
ikisini birden gördüğünde kalkar. VPN'in durumu, bir okuma burada CelikPanel'in VPN'inin kurulu
olduğunu söyledikçe, saklanan yanıt ne derse desin, saatte bir, yalnız okunarak, okunur (ikinci
düzeltme turu); CelikPanel VPN'i olmayan yerde okuma biter, orada kira almaz ve satır yazmaz.
Yapılandırma satırı tutarken çalışan kurallar gitmişse (sunucunun güvenlik duvarı hizmetinin
her tabloyu silen bir yeniden başlatılması ya da yeniden yüklenmesi), daha önce saklanmış bir
yanıt olmasa da bir satır bunu söyler. Sözleri, son okumanın bulduğu CelikPanel koruyucusunun
durumuna göredir (alpha.165, aşağıda): yalnız koruyucu çalışırken (yerinde ve zamanlayıcısı
çalışıyorken), kuralları yaklaşık yarım dakika içinde kendiliğinden geri koyduğunu ve bir şey
yapmak gerekmediğini, satır birkaç dakika sonra hâlâ duruyorsa yöneticinin VPN'i yeniden
başlattığını (`sudo systemctl restart wg-quick@wg0`) söyler; koruyucunun öteki her durumu
hangisi olduğunu ve yöneticinin neyi çalıştıracağını söyler; durumu bilinmiyorsa sözler
koruyucu hakkında hiçbir şey söylemez. Bu satırı hangi okuma yazmış olursa olsun, bir sonraki
okuma iki dakika içinde ve satır durduğu sürece iki dakikada bir gelir; böylece kurallar geri
gelince satır da kısa sürede kalkar. Yapılandırma satırı tutarken süzgecin çalışan zincirleri
sunucuda değiştirilmişse, bu sahibin çalışır durumdaki değişikliğidir: kendi satırı, kararı
sunucunun sahibinin verdiğini, VPN'i yeniden başlatmanın (`sudo systemctl restart
wg-quick@wg0`, yönetici yapar) CelikPanel'in kurallarını geri getirip değişikliği sildiğini ve
CelikPanel'in hiçbir şeyi yeniden başlatmadığını ve yeniden yazmadığını söyler. Bir
başlangıçtan sonraki her deneme sunucuyu meşgul bulduysa ve bir okuma VPN'in süzgeçsiz
çalıştığını söylüyorsa, bir satır bunun henüz denetlenemediğini, şimdi eklenecek satırla
söyler.

**Müşterinin VPN sayfası** bir cihazın neye ulaştığını yalnız süzgeç yerindeyken (hem
çalışırken hem yapılandırmada) söyler; aksi hâlde ulaşım hakkında hiçbir şey söylemez.

**Asla yapılmayan:** arayüzü yeniden başlatmak, CelikPanel'in olmayan bir yapılandırmayı
yeniden yazmak, maskeleme satırını değiştirmek, çalışan bir zinciri kaldırmak, ajanın
kaydına göre sahibin kaldırdığı satırı geri koymak, düğme.

### Kurallar kendiliğinden geri gelir (alpha.165) {#rules-guard}

**Ne oluyor.** VPN'in `inet celikpanel_vpn` tablosu (maskeleme zinciri ve süzgecin üç
zinciri) yalnız yapılandırmanın satırlarıyla kurulur; wg-quick bu satırları arayüz
başlarken çalıştırır. `nft flush ruleset` ve dağıtımın `nftables.service` hizmetinin
başlatılması, durdurulması, yeniden başlatılması ya da yeniden yüklenmesi (kural dosyası
`/etc/nftables.conf` `flush ruleset` ile başlar; Debian'ın paketi güncellenirken hizmeti
yeniden başlatır) arayüz eşleriyle açık kalırken ve yönlendirme açıkken bütün tabloyu
siler. alpha.165'e kadar onu hiçbir şey geri koymuyordu.

**Kurallar yokken** (koddan ve kurallardan okunmuştur; bir sunucuda ölçülmemiştir): VPN'e
bağlı cihazlar birbirine ulaşabiliyordu. Sunucunun özel ya da VPN adresinde dinleyen
hizmetlerine ve yanıtları sunucunun üzerinden dönen, sunucunun arkasındaki her şeye (örneğin
kapsayıcılara ya da sunucuyu ağ geçidi olarak kullanan özel bir ağa) ulaşılabiliyordu. Bütün
kural takımının silindiği yerde panelin güvenlik duvarının kendi kuralları da, onun koruyucusu
onları geri koyana kadar yoktu. VPN üzerinden önceden açılmış bağlantılar çalışmayı
sürdürdü; internete yeni bağlantılar açılamadı. IPv6 kapalı kalır: her cihaza yalnız bir IPv4
adresi izinlidir.

**Koruyucu.** Ajanın yazdığı, öteki koruyucular gibi özet satırıyla mühürlü, sahibi root olan
ve kesin izinleriyle yazılan üç dosya; panel ve ajanı olmadan da çalışır:

- `/usr/local/libexec/celikpanel-vpn-guard` (küçük bir kabuk betiği),
- `/etc/systemd/system/celikpanel-vpn-guard.service` (tek seferlik, betiği çalıştırır),
- `/etc/systemd/system/celikpanel-vpn-guard.timer` (açılıştan 20 saniye sonra, sonra 30
  saniyede bir).

Koruyucu, her şeyin silinmesi için vardır: bir silme (`flush`) ya da güvenlik duvarı hizmetinin
yeniden başlatılması veya yeniden yüklenmesi. Her çalışmada, `wg0` arayüzü açıkken ve
`wg-quick@wg0` birimi başlamıyor ya da durmuyorken VPN'in tablosunu bir kez okur. Sınır (üç
zinciri) yalnız hepsi gitmişse, `/etc/wireguard/wg0.conf` dosyasının `PreUp` süzgeç satırı
yeniden çalıştırılarak geri konur; bir ya da ikisinin gitmesi sunucuda yapılmış bir
değişikliktir ve olduğu gibi bırakılır. Cihazları dışarı çıkaran maskeleme kuralı yalnız
koruyucu sınırı geri koyup üç zincirini geri okuduktan hemen sonra ya da böyle bir geri
koymadan maskeleme satırı hâlâ borçluyken ve sınırın üç zinciri yüklüyken sonraki bir çalışmada
geri konur. Sınır bütünken ve borç yokken gitmiş ya da içinde CelikPanel kuralı olmayan bir
maskeleme zinciri olduğu gibi bırakılır. Dosya sınırın satırını birebir tutmuyorsa (yalnız
maskeleme satırı olan önceki bir sürümün dosyası, ya da sahibin kaldırdığı, yoruma aldığı veya
değiştirdiği bir sınır satırı), dosyada başka ne olursa olsun hiçbir şey geri konmaz: cihazlar
sınır olmadan internete çıkarılmaz, günlük bunu bir kez söyler ve VPN'i yeniden başlatmak
dosyayı olduğu gibi çalıştırır. Bir satırı yalnız yapılandırmanın `[Interface]` bölümü onu
CelikPanel'in bu sunucunun maskeleme arayüzü için yazdığı biçimde bayt bayt tutarken çalıştırır
(betik kendi kopyasını taşır ve satırı bütün olarak karşılaştırır); çalıştırdığı o kopyadır,
dosyadan okunan metin asla çalıştırılmaz ve dosya hiç yazılmaz. Bir boşluk, bir şey
çalıştırılmadan önce iki saniye sonra yeniden okunur; böylece kendi satırlarının arasındaki
wg-quick bir silme sanılmaz. Betik nft'yi C yerel ayarında okur; kuralları her geri koyduğunda
günlüğe bir satır yazar, bir şeyi olduğu gibi bırakmaya başladığında ya da bir şeyi
yapamadığında (nft almadı, okunamadı) da nedeniyle birlikte bir satır yazar; her şeyi yüklü ya
da VPN'i açık değil bulan bir çalışma hiçbir şey yazmaz. nft bir satırı almadığında ya da
tabloyu veya yapılandırmayı okuyamadığında hatayla biter; böylece günlük ve `systemctl status
celikpanel-vpn-guard` hatayı gösterir. Kurallar yüklüyken ya da geri konduğunda, VPN açık
değilken ve kuralları olduğu gibi bıraktığında başarıyla biter. Son bulgusu yalnız root'un
yazabildiği `/run/celikpanel-vpn-guard.state` dosyasında durur; ajan ondan yalnız bulgunun
sabit adını okur.

**Dokunmadıkları, günlükte de söylenir:** sahibin değiştirdiği ya da kaldırdığı satır (günlük,
koruyucunun kopyasının yazıldığı maskeleme arayüzünü adıyla söyler), öteki her `PreUp` ya da
`PostUp` satırı, sahibin kendi yapılandırması, VPN kurallarının bir kısmı, nft'nin
okuyamadığı bir tablo. VPN'i yeniden başlatmak (`sudo systemctl restart wg-quick@wg0`)
dosyanın tamamını olduğu gibi çalıştırır.

**Aralık.** Kuralların gittiği an ile koruyucunun bir sonraki çalışması arasında en çok
yaklaşık 30 saniye (artı birkaç saniye) vardır. Bu aralıkta yukarıdaki ulaşım geçerlidir. Bu aralığı çekirdekte kapatmak (örneğin yönlendirmeyi
yalnız VPN arayüzü için kapatmak) incelendi ve yapılmadı: sunucunun genel yönlendirme
anahtarının her yazılışı (`sysctl --system`, bir VPN kurulumu ya da bir kapsayıcı çalışma
ortamı) her arayüzün anahtarını geri açar ve wg-quick'in yeniden başlatılması arayüzü
yeniden kurar; bu yüzden ancak aynı koruyucu, tabloyu geri koyduğu anda tutabilirdi.

**Bir sunucuya nasıl gelir.** Ajan onu süzgecin adımında (her panel başlangıcından sonra,
çoğunlukla on dakika içinde: adım başlangıçta panelin öteki işlerinin arkasında sırasını bekler
ve beş dakikada bir yeniden dener; ve panelden yapılan bir VPN kurulumundan sonra), yalnız
yapılandırma CelikPanel'in satırlarından birini tutuyorsa yerine koyar; bu sürümde kurulan bir
VPN'de de kurulumun sonunda, VPN açıldıktan sonra (oradaki bir hata kurulumu başarısız kılmaz;
adım yeniden dener). Önce koruyucuyu yerine koyduğunun kaydını, sonra dosyaları yazar; systemd
onları yeniden okur ve zamanlayıcı bir kez etkinleştirilip başlatılır; sonra kayıt
etkinleştirildiğini söyler. Bitmemiş bir yerine koyma (örneğin etkinleştirme başarısız olduysa)
bir sonraki adımda bitirilir; bu arada Şu anki sorunlar satırı bunu `sudo systemctl enable
--now celikpanel-vpn-guard.timer` ile söyler. Kayıt yokken koruyucunun dosyalarından bazıları
sunucudaysa hiçbir şey yazılmaz ve açılmaz. Başka hiçbir şey yeniden başlatılmaz: ne VPN, ne
cihazları, ne güvenlik duvarı. VPN'i olmayan sunucuya hiçbir şey gelmez. Koruyucunun
dosyalarının üst klasörleri denetlenmez. Koruyucunun durumu yalnız VPN'in kurallarını yüklü
bulmayan bir okumada, yöneticinin satırı için okunur.

**Kapatmak ve sahibin değişiklikleri.** `sudo systemctl disable --now
celikpanel-vpn-guard.timer` onu kapatır; CelikPanel onu yeniden açmaz (ajan, zamanlayıcıyı bir
kez etkinleştirdiğinin kaydını tutar). Sahibin değiştirdiği bir koruyucu dosyası olduğu gibi
kalır ve ajanın günlüğünde (`journalctl -u celikpanel-agent`) adıyla söylenir; CelikPanel
koruyucuyu yerine koyduktan sonra sahibin kaldırdığı bir dosya yeniden yazılmaz. Başka bir
sahibi ya da izni olan, bayt bayt aynı bir dosya root'un dosyası olarak kendi izniyle yeniden
yazılır ve ajanın günlüğü bunu söyler. Koruyucu yalnız zamanlayıcısı çalışırken açık sayılır:
zamanlayıcısı devre dışıyken, durdurulmuşken (`systemctl stop`) ya da maskelenmişken, ya da bir
koruyucu dosyası kaldırılmış ya da değiştirilmişken yüklü olmayan kurallar için Şu anki
sorunlar satırı hangisi olduğunu söyler ve CelikPanel bu yüzden hiçbir şeyi başlatmaz ya da
etkinleştirmez.

**Elle kaldırmak** (artık paneli olmayan bir sunucuda): zamanlayıcıyı kapatın
(`sudo systemctl disable --now celikpanel-vpn-guard.timer`), yukarıdaki üç dosyayı silin,
sonra `sudo systemctl daemon-reload` çalıştırın.

**Kaldırma.** WireGuard bileşenini panelden kaldırmak koruyucuyu da götürür: zamanlayıcısı
ve birimi durdurulup devre dışı bırakılır, değişmemiş dosyaları, `/run` içindeki durum
dosyası ve ajanın kaydı silinir; sahibin değiştirdiği bir dosya kalır ve ajanın günlüğünde
(`journalctl -u celikpanel-agent`) adıyla söylenir.

**Önceki sürüme dönüş.** Önceki sürüm yeni biçimi kendi biçimi olarak tanır: yapılandırma
denetimi (başlık, işaret, `PostDown`) ve tablo denetimi (işaret, postrouting zinciri, tünel
ağı, maskeleme) ikisi de tutar; VPN'i yönetmeye devam eder. Eş eşitlemesi arayüz bölümünü
olduğu gibi bırakır, süzgeç satırı kalır. Çalışan bir tabloyu asla silmez (önceden olduğu
gibi yalnız arayüz kapalıyken kalmış olanı). Bu yüzden üç zincir geri dönüşten sonra da
kalır; ajanın kaydı özel durumunda okunmadan durur. Tek ayrık durum, yukarıda adı geçen,
başarısız bir başlangıcın bıraktığı yalnız süzgeçli tablodur.
