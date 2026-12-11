# v0.1.0-alpha.164

[English](RELEASE-NOTES-v0.1.0-alpha.164.md)

> **Yayımlandı**, 11 Aralık 2026 (UTC): sürüm commit'i `9109f95fa`, GitHub ön sürümü 17:54:47Z, indirme portalı yaklaşık 17:58Z (dış denetim 27/27).

**Üç düzeltme getiren küçük bir sürüm.** Panelin VPN'inin PowerDNS'ten sonra
kurulduğu bir sunucuda yeni bir alan adının DNS değişikliği artık sunucudaki
bütün değişiklikleri bekletmez: denetim, sunucunun DNS hizmetine artık
gerçekten yanıt verdiği bir adreste sorar. Zamanlanmış görevler ekranı
çalıştıramadığı bir zamanı bir hata yerine anlaşılır bir cümleyle reddeder;
komutu olmayan bir görev de artık görev dosyasına yazılmaz. Bir
müşterinin ya da bayinin Hesabım sayfası uzak API hakkında, yalnız
yöneticinin bir şey yapabileceği bir satırı artık göstermez. Panelin
veritabanı düzeni değişmez (şema 82 kalır). **Kurulu panelleri yalnız
sahibi, panelin kendi güncelleme ekranından günceller.**

## alpha.163'ten güncelleme

1. Her zamanki gibi panelin kendi güncelleme ekranından güncelleyin.
2. **Panelin veritabanı düzeni değişmez** (şema 82 kalır). Yeni panel
   açılmadan başarısız olan bir güncelleme kendiliğinden alpha.163'e döner.
   Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.163'e dönmek"
   bölümüne bakın.
3. Kimsenin oturumu kapanmaz. Güncelleme hiçbir siteyi, web sunucusunu, PHP
   hizmetini, veritabanını, posta hizmetini, DNS hizmetini ya da programı
   yeniden başlatmaz: her biri çalışan sürecini korur.
4. **Değişiklikleri DNS denetimi yüzünden zaten bekleyen bir sunucu**
   (aşağıdaki ilk bölüme bakın), beklerken güncellemeyi başlatamaz: önce
   "Güncellemeden önce" bölümünü okuyun.

## Bu sürüm ne getirir

### Yeni bir alan adının DNS değişikliği artık sunucuyu bekletmez

**Kişinin gördüğü:** DNS'i PowerDNS'in yanıtladığı ve panelin VPN'inin
sonradan kurulduğu bir sunucuda yeni bir alan adı yapmak (ya da birini
kaldırmak) DNS değişikliğini yarım bırakıyordu; o andan sonra sunucudaki
her başka değişiklik, panelin güncellemesi de, "meşgul" olarak bekliyordu.
Panelin yardımcısını yeniden başlatmak işe yaramıyordu. Bir DNS
değişikliğinden sonraki denetim, sunucunun metin sırasına göre ilk
adresine soruyordu; bu, PowerDNS'in yanıt vermediği VPN adresi
`10.8.0.1` idi.

**Kişinin şimdi gördüğü:** bu sunucudaki bir DNS değişikliğinin her
denetimi, sunucunun kendi herkese açık adreslerinden, DNS hizmetinin 53
numaralı portta hem UDP hem TCP için dinlediği ilkine sorar. Bunun hangi
adres olduğu DNS hizmetinin dinleyen soketlerinden okunur; bulmak için
hiçbir soru gönderilmez. Denetimin kendisi önceki kadar sıkıdır ve
sunucunun geri döngü ya da bağlantı yerel adreslerine asla sormaz.

- **Bu yüzden zaten bekleyen bir sunucu**, beklerken güncellemeyi
  başlatamaz: "Güncellemeden önce" bölümü sahibine beklemeyi kaldıran dört
  kısa komut verir. Bekletilen DNS değişikliğini ardından panel kendi
  yeniden denemesiyle tamamlar; arkasında bekleyen değişiklikler sürer.
- **DNS hizmeti durmuşsa ya da dinlediği adresler elle değiştirilmişse** ve
  bu yüzden sunucunun herkese açık hiçbir adresinde yanıt vermiyorsa, yeni
  bir alan adı sunucuda hiçbir şey değişmeden önce, panelin DNS
  yazılımının çalışmadığını söyleyen sözleriyle reddedilir. Hiçbir şey
  kaydedilmez ve sunucudaki başka değişiklikler bu yüzden beklemez.
  Panelin yardımcısı aynı kuralı kendisi de uygular: böyle bir adres
  bulamazsa DNS değişikliğini hiçbir şeyi değiştirmeden reddeder ve
  sunucuyu bekletmez.

### Zamanlanmış görevler: ekranın çalıştıramadığı bir zaman ve komutu olmayan bir görev

**Kişinin gördüğü:** `@reboot` gibi bir zamanla kaydedilen bir görev bir
sunucu hatasıyla yanıtlanıyordu. Boş bir komutla kaydedilen bir görev kabul
ediliyor ve sitenin görev dosyasına komutu olmayan bir zaman olarak
yazılıyordu; ekran onu listelemiyor ve kaldıramıyordu.

**Kişinin şimdi gördüğü:** ikisi de kaydedilmez:

- **Ekranın çalıştıramadığı bir zaman** Türkçe ve İngilizce anlaşılır bir
  cümleyle reddedilir: zaman beş alan olarak yazılır (dakika, saat, ayın
  günü, ay, haftanın günü); örneğin her gün 03:00 için `0 3 * * *`; ya da
  listeden seçilir. `@reboot` ya da `@daily` gibi sözler bu ekranda kabul
  edilmez.
- **Komutu olmayan bir görev** (boş ya da yalnız boşluk): ekranda Kaydet
  düğmesi bir komut yazılana kadar kapalı kalır. Panele başka bir yoldan
  ulaşan bir istek anlaşılır bir cümleyle reddedilir ve görev dosyasına
  hiçbir şey yazılmaz.

Sunucu sahibinin görev dosyasına elle yazdığı satırlar değiştirilmez ve
kaldırılmaz. **Görev dosyasında zaten
bulunan boş bir görev satırı** yerinde kalır ve CelikPanel onu silmez;
sitenin öteki görevleri çalışmayı sürdürür ve görevleri sınırları içinde
çalışan bir sitede ekran onu çalışmayan satırlar arasında "komutu olmayan
bir zaman" olarak gösterir.

### Hesabım: kişinin bir şey yapamayacağı satır yok

**Kişinin gördüğü:** sunucuda uzak API kapalıyken bir müşterinin ya da
bayinin Hesabım sayfası, o kişinin hiç jetonu olmasa bile "Uzak API bu
sunucuda kapalı, bu yüzden şu an hiçbir jeton çalışmıyor. Yönetici
açabilir." satırını gösteriyordu.

**Kişinin şimdi gördüğü:** satır bir müşteriye ya da bayiye yalnız, uzak
API'nin kapalı olması yüzünden çalışmayan bir jetonu varsa gösterilir. Yönetici,
eskisi gibi yöneticiye yönelik satırı görür. İki satırın sözleri
değişmez.

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

**Değişiklikleri beklemeyen bir sunucuda bu güncellemeden önce hiçbir şey
yapmak gerekmez.**

Yalnız, değişiklikleri yukarıdaki DNS denetimi yüzünden zaten "meşgul"
olarak bekleyen bir sunucuda (DNS'i PowerDNS yanıtlıyor, panelin VPN'i
sonradan kuruldu ve yeni bir alan adının DNS değişikliği hiç bitmedi)
güncelleme, bekleme kalkana kadar başlayamaz. Sunucunun sahibi, sunucuda:

1. `sudo systemctl stop wg-quick@wg0` VPN'i kısa bir süre durdurur (bağlı
   cihazlar 4. adıma kadar VPN'i kaybeder).
2. `sudo systemctl restart celikpanel-agent` panelin yardımcısını yeniden
   başlatır; yardımcı beklemeyi kaldırır. Bu yaklaşık bir dakika sürer.
3. Panelin güncelleme ekranından güncelleyin.
4. `sudo systemctl start wg-quick@wg0` VPN'i yeniden başlatır.

Bekletilen DNS değişikliğini panel, 2. adımdan sonraki birkaç dakika
içinde kendiliğinden yeniden dener.

2. adımdan birkaç dakika sonra güncelleme ekranı hâlâ sunucuda başka bir
değişikliğin sürdüğünü söylüyorsa VPN yeniden başlatılır (4. adım) ve sahip yardımcının
son satırlarını `sudo journalctl -u celikpanel-agent -n 50` ile okur:
bekleyen bir DNS denetimi alan adını ve sorduğu adresi adlandırır. Bekleme
bundan sonra da sürüyorsa sunucuyu olduğu gibi bırakın ve o çıktıyı
CelikPanel desteğine gönderin.

## Güncellemeden sonra ne beklenir

- **Kimsenin oturumu kapanmaz.** Güncelleme, her güncellemede olduğu gibi
  sunucudaki paneli ve yardımcısını yeniden başlatır.
- **Güncelleme hiçbir siteyi, web sunucusunu, PHP hizmetini, veritabanını,
  posta, DNS, FTP ya da SSH hizmetini veya programı yeniden başlatmaz:**
  her biri çalışan sürecini korur. Web sunucusu ya da posta hizmeti, yeni
  panel açılırken yapılandırmasını bir kez yeniden okuyabilir.
- **Sonradan yapılan DNS değişiklikleri**, VPN çalışırken de sunucunun DNS
  hizmetinin yanıt verdiği adreste denetlenir.
- **Var olan zamanlanmış görevlere** dokunulmaz.
- **Barındırılan bir sitenin ziyaretçisinin fark ettiği:** güncelleme
  sırasında da sonrasında da hiçbir şey.

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme, eskisi gibi panel olmadan çalışır.**
- **DNS hizmetinin kendi yapılandırması** değiştirilmez: PowerDNS ve BIND
  dinledikleri adresleri oldukları gibi korur. Denetim yalnız onları izler.
- **Hiçbir hak değişmez.**
- **alpha.163 notlarının "Bu sürüm neyi değiştirmez" bölümündeki maddeler
  olduğu gibi kalır.**

## alpha.163'e dönmek

- **Başarısız olan bir güncelleme**, yeni panel açılmadan,
  **kendiliğinden alpha.163'e döner**.
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel geri dönme yolu
  sunmaz ve sürümün `rollback.sh` dosyası tamamlanmış bir güncellemeyi
  reddeder.
- **alpha.163 böyle bir sunucuda yeniden çalışırsa**, DNS denetimi yine
  sunucunun metin sırasına göre ilk adresine sorar ve yeni bir alan adının
  DNS değişikliği sunucuyu yeniden bekletebilir. Görevler ve sözler
  alpha.163'teki gibidir.

## Bilinen sınırlar

- **Ubuntu 24.04'te meta veri satırını yitiren çalışan program**
  (alpha.163'ün bilinen sınırı) olduğu gibi kalır: çalışan bir Node.js
  sitesi ya da bir sitenin kendi PHP hizmeti, satır çıkarıldıktan sonra da
  yeniden başlatılana kadar ona tabi kalır; bir Node.js sitesi Yeniden
  başlat düğmesiyle kurtulur. CelikPanel bunun için hiçbir şeyi yeniden
  başlatmaz.
- **DNS denetiminin sorduğu adres** denetim çalışırken okunur. DNS hizmeti,
  sunucuda bir değişiklik yapıldıktan sonra ve denetiminden önce orada
  yanıt vermeyi bırakırsa denetim başarısız olur ve değişiklik, bir
  değişiklikten sonraki her başarısız denetimde önceden olduğu gibi
  bekletilir. DNS hizmeti yeniden yanıt verdiğinde sunucunun sahibi
  beklemeyi `sudo systemctl restart celikpanel-agent` ile kaldırır.
- **Görev dosyasına elle yazılmış bir `@reboot` satırı** sahibinin yazdığı
  gibi kalır. Ekran onu henüz zamanlanmamış bir görev olarak gösterir;
  ekrandan kaydedilmesi yukarıdaki cümleyle reddedilir.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.
- **alpha.163'ün bilinen sınırları olduğu gibi kalır**
  ([alpha.163 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.163.tr.md)).

## Laboratuvarda denenenler

Üç düzeltme, alpha.163 laboratuvarının 11 Aralık 2026'da bulduklarını
yanıtlar. Son derleme aynı gün iki laboratuvar sunucusunda denendi:
PowerDNS'li Debian 13 (bir çiftin ana DNS sunucusu) ve BIND'li Ubuntu 24.04
(onun yedek DNS sunucusu). İkisinde de panelin isteğe bağlı VPN'i DNS
hizmetinden sonra kurulmuştu ve ikisi de alpha.163'ten başladı.

- **Bekleme ve ondan çıkış (Debian):** alpha.163'te yeni bir alan adı,
  bildirildiği gibi sunucudaki bütün değişiklikleri ve güncelleme
  düğmesini bekletti. "Güncellemeden önce" bölümündeki dört adım işe
  yaradı: bekleme 2. adımdan 48 saniye sonra kalktı, bekletilen DNS
  değişikliğini panel 2. adımdan 2 dakika 43 saniye sonra kendi yeniden
  denemesiyle tamamladı ve 4. adımdan sonra VPN değişmeden geri geldi.
- **Güncelleme:** Debian'da 1 dakika 22 saniye, Ubuntu'da 1 dakika 25
  saniye. Kimsenin oturumu kapanmadı, her hizmet ve site çalışan sürecini
  korudu, ziyaretçiler baştan sona yanıt aldı ve şema 82 kaldı. nginx
  (Debian) ve dovecot (ikisinde) yapılandırmasını bir kez yeniden okudu.
  Ubuntu'da başarısız olması sağlanan bir güncelleme iki dakikadan kısa
  sürede kendiliğinden alpha.163'e döndü.
- **VPN çalışırken alpha.164'te DNS denetimleri:** iki sunucuda da alan adı
  yapmak ve kaldırmak tamamlandı. Paketlerin kaydı, her denetimin
  sunucunun herkese açık adresine ve eşine gittiğini, hiçbirinin VPN
  adresine gitmediğini gösterdi; DNS hizmeti VPN adresinde de dinleyen
  BIND sunucusunda da böyleydi.
- **DNS hizmeti durmuşken ya da dinlediği adres elle değiştirilmişken
  (Debian):** yeni bir alan adı hiçbir şey değişmeden önce, panelin DNS
  yazılımının çalışmadığını söyleyen sözleriyle reddedildi. Hiçbir şey
  kaydedilmedi, başka hiçbir değişiklik beklemedi ve hizmet başlatıldıktan
  sonra aynı istek tamamlandı.
- **Zamanlanmış görevler:** `@reboot`, boş bir komut ve yalnız boşluktan
  oluşan bir komut iki sunucuda da, yeni görev olarak da değişiklik olarak
  da, görev dosyasına dokunulmadan reddedildi; olağan bir görev kaydedildi
  ve çalıştı. Görev dosyasında zaten bulunan boş bir satır baytı baytına
  yerinde kaldı, "komutu olmayan bir zaman" olarak gösterildi ve öteki
  görevler çalışmayı sürdürdü.
- **Hesabım:** uzak API kapalıyken jetonu olmayan bir müşteri ve bir bayi
  bununla ilgili hiçbir satır görmedi, jetonu olan bir müşteri satırı
  gördü, yönetici de yöneticiye yönelik satırı gördü.

Denenmeyenler: DNS hizmetinin dinlediği hiçbir adres bulamadığında
yardımcının kendi reddi (iki seferde de önce panelin reddi geldi;
yardımcınınkini aşağıdaki testler tutar); alpha.164'ün kendisinde
bekletilen bir DNS değişikliği (böyle bir durumu kurmak için yapılan üç
denemede değişiklik sunucuyu bekletmeden bekledi ve DNS hizmeti yeniden
yanıt verince tamamlandı); elle yazılmış bir `@reboot` satırının sunucunun
bir sonraki açılışında çalışıp çalışmadığı; alpha.163'ten devralınan
Ubuntu 24.04 sınırı; tamamlanmış bir güncellemeden sonra alpha.163'e
dönüş; Arch Linux.

## Kanıt

Şema değişikliği yok: şema 82 kalır (geçiş yok, yeni tablo yok, yeni ayar
satırı yok). Yayımlanmamış bir DNS yayını için yeni bir neden
(`dns_not_listening`) ve Zamanlanmış görevler ekranının iki yeni reddi
(`CRON_SCHEDULE_UNSUPPORTED`, `CRON_COMMAND_EMPTY`). Sürüm sırası
163 → 164. Risk özetinin özeti değişmez.

Bölümlere göre testler:

- DNS denetiminin hangi adrese sorduğu: `TestDNSAuthorityAnswerAddressChoice`,
  `TestEveryDNSCheckAsksTheBoundAddress`,
  `TestNoBoundAddressIsTheUnmetPrerequisite`,
  `TestDNSNotListeningIsRefusedWithoutAHold`,
  `TestAServerHeldByTheFirstAddressLetsGoAtStart`,
  `TestDNSPublicationFailureReasonReachesDeletionGuidance`; ekranda
  `web/tests/domain-deletion-pending.test.mjs`.
- Zamanlanmış görevler: `TestScreenScheduleAccepted`, `TestScreenCommandGiven`,
  `TestAnEmptyCommandLineAlreadyInTheFileDoesNotStopTheOthers`,
  `TestATaskWithoutACommandOrWithAnAtWordTouchesNothing`,
  `TestATimeTheScreenCannotRunOrAnEmptyCommandIsRefusedWithWords`.
- Hesabım: `web/tests/api-tokens-alpha128.test.mjs` ("with the remote API
  off, an account without a token sees no line about it").
