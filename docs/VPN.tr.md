# VPN (WireGuard)

[English](VPN.md)

Yönetici VPN'i sunucuda kurar (UDP 51820, arayüz `wg0`, tünel `10.8.0.0/24`, sunucu
`10.8.0.1`); VPN hakkı olan müşteri ve bayiler cihaz ekler. Her cihaz yapılandırması tam
tüneldir (`AllowedIPs = 0.0.0.0/0`, DNS `1.1.1.1`). Kullanımı: kullanıcı kılavuzunun VPN
bölümü (`docs/guide/tr/30-vpn.md`).

## VPN istemcisi neye ulaşır (VPN'in süzgeci, 8 Aralık 2026; ilk düzeltme turu 10 Aralık 2026) {#forward-filter}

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
   - başka bir arayüzden `wg0`'a doğru yeni bir akış (cihaza yalnız yanıtlar ulaşır).
2. **`output`**, sunucunun kendi gönderdiği paketler: root dışındaki herhangi bir hesabın
   `wg0`'a doğru açtığı yeni akış. Barındırılan bir sitenin ya da programın kodu bir VPN
   cihazına bağlantı açamaz. Root hariç tutulur; sunucunun sahibi bir cihazı sunucudan yine
   deneyebilir. Soketi olmayan bir paket (çekirdeğin kendi sıfırlamaları ve ICMP hataları)
   eşleşmez: kuralın hesap eşleşmesi soketsiz paketle eşleşmez, ve bu paketler bir cihazın
   kendi trafiğine yanıttır, yani zaten yanıt (kurulu ya da ilişkili) sayılır.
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
güvenlik duvarının kararına göre; ve bir sağlayıcının, kuralda adı geçen adres dışındaki
kamusal adreslerdeki hizmetleri.

**Nerede durur.** Süzgeç, maskeleme satırının hemen arkasındaki tek bir `PostUp`
satırıdır; maskeleme satırı önceki sürümlerin yazdığı gibi bayt bayt kalır. Satır tek bir
nft işlemidir: gerekirse tabloyu ekler, her zinciri ekler, boşaltır ve doldurur; bu yüzden
her başlangıçta, CelikPanel'in `PostDown` satırı olmayan bir yapılandırmada da güvenlidir.
Her kural `celikpanel-vpn-filter-v1` işaret yorumunu taşır: süzgecin sürümü. `PostDown`
bütün tabloyu siler; VPN, CelikPanel durmuş ya da kaldırılmış olsa da aynı çalışır (D-022).

**Yeni kurulum** yapılandırmayı iki satırla yazar.

**VPN'i zaten çalışan sunucu** süzgeci panelin başlangıcından sonra bir adımla alır. Önce
salt-okur bir durum okunur: CelikPanel'in VPN kurmadığı ya da WireGuard yapılandırmasında
CelikPanel'in hiçbir işareti olmayan sunucuda hiçbir şey çalışmaz ve hiçbir şey gösterilmez.
Aksi hâlde adım kendi işinde (`vpn_forward_filter`), sunucu sakinken, arka plan değişiklik
kirasıyla (yan kapıların yöntemi), beşer dakika arayla en çok on iki kez dener:

- Yapılandırma ve çalışan tablo CelikPanel'in yazdığı gibiyse (süzgeçsiz ya da önceki bir
  sürümün satırıyla): çalışan tablo zincirleri "tablo ekle" içermeyen tek bir işlemle alır
  (VPN yeniden başlıyor ve tablo yoksa işlem bütünüyle başarısız olur, adım yeniden dener);
  arayüz açık kalır, bağlı cihazların bağlantısı sürer. Tablo geri okunur, sonra
  yapılandırma satırı alır (yazma dosyayı yeniden okur, bu arada değişmişse reddeder),
  sonra tablo bir kez daha okunur. Arayüz kapalıysa yalnız yapılandırma satırı alır. İkinci
  çalışma hiçbir şey değiştirmez.
- Ajan, satırı yazdığına dair küçük bir kaydı kendi özel durumunda tutar. Kayıt bunu
  söylüyor ve yapılandırma satırsız biçime dönmüşse satırı sunucunun sahibi kaldırmıştır:
  hiçbir şey yazılmaz; Şu anki sorunlar bunu ve cihazların yeniden neye ulaşabileceğini
  söyler.
- Yapılandırmayı, tabloyu ya da yapılandırmanın izinlerini sahip değiştirmişse: hiçbir şey
  değiştirilmez; Şu anki sorunlar bunu eklenecek tam satırla söyler.
- Adım başarısız olursa: VPN olduğu gibi çalışmaya devam eder. Arayüz asla kapatılmaz,
  maskeleme kuralına asla dokunulmaz, çalışan tablonun aldığı zincirler kalır (yalnız
  sınırlar).

**Şu anki sorunlar** (yalnız yönetici) iki olguyu ayrı tutar: çalışan VPN zincirleri
tutuyor, ve yapılandırma satırı tutuyor. Bir satır, ancak bir okuma (VPN sayfası ya da
saatlik okuma) ikisini birden gördüğünde kalkar. Bir satır durdukça ya da saklanan yanıt
süzgecin yerinde olduğunu söyledikçe VPN'in durumu saatte bir, yalnız okunarak, okunur:
yapılandırma satırı tutarken çalışan kurallar gitmişse (her tabloyu silen bir güvenlik
duvarı hizmeti yeniden başlatması), bir satır VPN yeniden başlatılınca kuralların yeniden
yükleneceğini söyler. Bir başlangıçtan sonraki her deneme sunucuyu meşgul bulduysa ve bir
okuma VPN'in süzgeçsiz çalıştığını söylüyorsa, bir satır bunun henüz denetlenemediğini,
şimdi eklenecek satırla söyler.

**Müşterinin VPN sayfası** bir cihazın neye ulaştığını yalnız süzgeç yerindeyken (hem
çalışırken hem yapılandırmada) söyler; aksi hâlde ulaşım hakkında hiçbir şey söylemez.

**Asla yapılmayan:** arayüzü yeniden başlatmak, CelikPanel'in olmayan bir yapılandırmayı
yeniden yazmak, maskeleme satırını değiştirmek, bir zinciri kaldırmak, sahibin kaldırdığı
satırı geri koymak, düğme.

**Önceki sürüme dönüş.** Önceki sürüm yeni biçimi kendi biçimi olarak tanır: yapılandırma
denetimi (başlık, işaret, `PostDown`) ve tablo denetimi (işaret, postrouting zinciri, tünel
ağı, maskeleme) ikisi de tutar; VPN'i yönetmeye devam eder. Eş eşitlemesi arayüz bölümünü
olduğu gibi bırakır, süzgeç satırı kalır. Çalışan bir tabloyu asla silmez (önceden olduğu
gibi yalnız arayüz kapalıyken kalmış olanı). Bu yüzden üç zincir geri dönüşten sonra da
kalır; ajanın kaydı özel durumunda okunmadan durur.
