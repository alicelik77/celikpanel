---
id: vpn
title: VPN: sunucuya güvenli erişim
roles: [admin, reseller, customer]
topics: [vpn]
keywords: [vpn, wireguard, cihaz, dizüstü, telefon, tünel, qr]
---

**VPN**, bir telefonun ya da bilgisayarın internete bu sunucu üzerinden, şifreli çıkmasını sağlar. WireGuard ile çalışır.

## Açmak (yönetici) {#server}

1. Sayfa bu sunucuda henüz VPN olmadığını söylüyorsa **WireGuard’ı kur** düğmesine basın.
2. VPN'in çalışmadığını söylüyorsa **VPN sunucusunu başlat** düğmesine basın.
3. Sunucu UDP 51820 portunu kabul etmelidir. Sunucuyu aldığınız firmanın kendi güvenlik duvarı varsa bu portu orada da açın.

## Cihaz eklemek {#devices}

1. **Cihaz ekle** altında `iş bilgisayarı` gibi bir ad yazın. Birden çok aboneliğe cihaz ekleyebiliyorsanız kimin için olduğunu seçin.
2. **Cihazı ekle** düğmesine basın. Üç adımlı bir pencere açılır: **Telefon** için okutulacak bir kod, **Bilgisayar** için indirilecek bir dosya.
3. Adımları izleyin. Cihaz bağlanınca pencerede **Bağlandı** yazar.
4. **Kurdum, kapat** düğmesine basın.

Her cihaz, VPN hakkı olan bir aboneliğe bağlıdır. Yönetici, hakkı olmayan bir abonelik için cihaz eklerse hak cihazla birlikte verilir ve sayfa bunu düğmenin yanında söyler. Durdurulmuş ya da süresi bitmiş bir hak ancak size sorulduktan sonra yeniden verilir.

:::warning
Ayarlar yalnız bir kez gösterilir ve gizlidir. Kaçırırsanız cihazı kaldırıp yeniden ekleyin.
:::

**Kaldır**, cihazın erişimini hemen keser.

## Bir şey uyuşmuyorsa {#sync}

Liste her cihaz için şu anda bağlı olup olmadığını, son bağlantısını ve ne kadar kullandığını söyler. Bir cihaz eklenemediyse ya da kaldırılamadıysa liste bunu o cihazın yanında, **Tekrar dene** düğmesiyle birlikte söyler. Yöneticinin gördüğü **Teknik ayrıntılar** bölümünde bağlantı adresi, VPN ağı, sunucunun açık anahtarı ve **Cihaz listesini sunucuyla eşitle** düğmesi vardır.

VPN hakkınız yoksa sayfa bunu söyler; sağlayıcınız verebilir.
