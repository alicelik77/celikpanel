# VPN (WireGuard)

[English](VPN.md)

Yönetici VPN'i sunucuda kurar (UDP 51820, arayüz `wg0`, tünel `10.8.0.0/24`, sunucu
`10.8.0.1`); VPN hakkı olan müşteri ve bayiler cihaz ekler. Her cihaz yapılandırması tam
tüneldir (`AllowedIPs = 0.0.0.0/0`, DNS `1.1.1.1`). Kullanımı: kullanıcı kılavuzunun VPN
bölümü (`docs/guide/tr/30-vpn.md`).

## VPN istemcisi neye ulaşır (yönlendirme süzgeci, 8 Aralık 2026) {#forward-filter}

**Yanlış olan.** VPN'in ilk sürümünden (v0.1.0-alpha.1) beri VPN'in nftables tablosu
`inet celikpanel_vpn` yalnız bir maskeleme (masquerade) kuralı tutuyordu ve IPv4
yönlendirmesi açık. Yönlendirilen paketleri hiçbir şey süzmüyordu; bir cihaz, kaynak
adresi sunucununki olarak, sağlayıcının özel ağına, bulut üst veri adreslerine ve başka
hesapların VPN cihazlarına ulaşabiliyordu.

**Kural.** VPN arayüzünden gelen bir paket yalnız başka bir makinenin kamusal adresine,
maskeleme kuralının kullandığı arayüzden yönlendirilir. Aynı tabloda, `forward` zincirinde
(filter kancası, varsayılan kabul) dört kural böyle bir paketi sayarak düşürür:

1. VPN arayüzünün kendisine giden (bir cihazdan ötekine);
2. her IPv6 paketi (tünel yalnız IPv4'tür: sunucudaki eşler yalnız kendi `/32`
   adreslerine izin verir, WireGuard onlardan gelen IPv6'yı zaten düşürür; kural hiçbirinin
   yönlendirilmediğini tutar);
3. başka bir makinenin kamusal adresi olmayan aralıkların tek listesindeki bir IPv4
   adresine giden, `sitesandbox.NotPublicIPv4()` (`internal/sitesandbox/addresses.go`):
   yerel döngü, özel, paylaşılan (100.64/10), 169.254.169.254 ile bağlantı-yerel,
   `DeniedAddresses` içindeki üst veri adresleri, çoklu yayın ve ayrılmış aralıklar. Vekil
   site denetimi aynı listeyi okur (`proxyTargetInternalPrefixes =
   sitesandbox.NotPublicPrefixes`) ve bir test ikisini eşit tutar;
4. maskeleme kuralınınkinden başka bir arayüzden çıkacak olan (bu sunucunun tünel
   ötesindeki kendi ağları: ikinci ağ kartı, kapsayıcı köprüleri).

Sunucunun kendisine gelen paketlere (input) ve VPN arayüzünden gelmeyen paketlere
dokunulmaz. Cihazlar DNS olarak `1.1.1.1` alır ve tünel adresi `10.8.0.1` üzerinde hiçbir
şey kullanmaz; internete sunucu üzerinden, sunucunun kamusal hizmetlerine dışarıdan gelir
gibi ulaşır.

**Nerede durur.** Süzgeç tek bir nft işlemidir; maskeleme satırının hemen arkasına ikinci
bir `PostUp` satırı olarak yazılır, maskeleme satırı önceki sürümlerin yazdığı gibi bayt
bayt kalır. `wg-quick` onu arayüzle birlikte açar, `PostDown` tabloyla birlikte kaldırır;
VPN, CelikPanel durmuş ya da kaldırılmış olsa da aynı çalışır (D-022).

**Yeni kurulum** yapılandırmayı iki satırla yazar.

**VPN'i zaten çalışan sunucu** süzgeci panelin başlangıcından sonra bir kez, kendi işinde
(`vpn_forward_filter`), sunucu sakinken, arka plan değişiklik kirasıyla (yan kapıların
yöntemi) alır:

- Yapılandırma ve çalışan tablo tam olarak önceki bir sürümün yazdığı gibiyse: çalışan
  tablo zinciri alır (tek işlem, arayüz açık kalır, bağlı cihazların bağlantısı sürer),
  geri okunur, sonra yapılandırma satırı alır; süzgeç yeniden başlatmadan sonra da
  oradadır. Arayüz kapalıysa yalnız yapılandırma satırı alır. İkinci çalışma ikisini de
  bulur ve hiçbir şey değiştirmez.
- Yapılandırmayı ya da tabloyu sahip değiştirmişse (arayüz bölümünde ya da tabloda
  süzgeç dışında başka bir şey): hiçbir şey değiştirilmez. Şu anki sorunlar bunu
  yöneticiye eklenecek tam satırla söyler; satır, bir okuma süzgeci gördüğünde (VPN
  sayfası ya da satır durdukça saatlik okuma) kendiliğinden kalkar.
- Adım başarısız olursa: VPN olduğu gibi çalışmaya devam eder. Arayüz asla kapatılmaz,
  maskeleme kuralına asla dokunulmaz, çalışan tablonun aldığı zincir kalır (yalnız
  sınırlar). Şu anki sorunlar bunu söyler; bir sonraki başlangıç yeniden dener.

**Asla yapılmayan:** arayüzü yeniden başlatmak, tam olarak CelikPanel'in olmayan bir
yapılandırmayı yeniden yazmak, maskeleme satırını değiştirmek, bir zinciri kaldırmak,
düğme.

**Önceki sürüme dönüş.** Önceki sürüm yeni biçimi kendi biçimi olarak tanır: yapılandırma
denetimi (başlık, işaret, `PostDown`) ve tablo denetimi (işaret, postrouting zinciri, tünel
ağı, maskeleme) ikisi de tutar; VPN'i yönetmeye devam eder. Eş eşitlemesi arayüz bölümünü
olduğu gibi bırakır, süzgeç satırı kalır. Çalışan bir tabloyu asla silmez (önceden olduğu
gibi yalnız arayüz kapalıyken kalmış olanı). Süzgeç geri dönüşten sonra da kalır.
