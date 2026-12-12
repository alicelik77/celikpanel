# v0.1.0-alpha.166

[English](RELEASE-NOTES-v0.1.0-alpha.166.md)

> **Yayımlandı**, 12 Aralık 2026 (UTC): sürüm commit'i `98363c049`, GitHub ön sürümü 13:52:00Z, indirme portalı yaklaşık 13:55Z (dış denetim 27/27).

**Bir düzeltme getiren küçük bir sürüm.** Panel bir an yanıt vermediğinde,
örneğin bir güncelleme sırasında yeniden başlarken, tarayıcının kopan
bağlantı için sakladığı sayfa artık bekler ve panel yanıt verir vermez
panele kendiliğinden döner. Artık "Panel bağlantısına ulaşılamıyor" ve SSH
komutlarıyla açılmaz; panel yanıt verdiğinde de bir tıklama beklemez.
Panelin veritabanı düzeni değişmez (şema 82 kalır). **Kurulu panelleri
yalnız sahibi, panelin kendi güncelleme ekranından günceller.**

## alpha.165'ten güncelleme

1. Önceden olduğu gibi panelin kendi güncelleme ekranından güncelleyin.
2. **Panelin veritabanı düzeni değişmez** (şema 82 kalır). Yeni panel
   başlamadan önce başarısız olan bir güncelleme kendiliğinden alpha.165'e
   döner. Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.165'e
   dönmek" bölümüne bakın.
3. Kimsenin oturumu kapanmaz. Güncelleme hiçbir siteyi, web sunucusunu, PHP
   hizmetini, veritabanını, posta hizmetini, DNS hizmetini, güvenlik
   duvarını, VPN'i ya da programı yeniden başlatmaz: her biri çalışan
   sürecini korur.
4. **Yeni sayfa bir tarayıcıya, o tarayıcı bu sürümün panelini açtığında
   gelir.** Bu güncellemenin kendisi sırasında tarayıcı hâlâ önceki sayfayı
   saklar: "Güncellemeden önce" bölümüne bakın.

## Bu sürüm ne getirir

### Kopan bağlantı sayfası panele kendiliğinden döner

**Kişinin gördüğü:** bir güncelleme hatasız çalıştı ve doğrulandı. Tarayıcı
ardından kopan bağlantı için sakladığı sayfayı gösterdi: "Panel bağlantısına
ulaşılamıyor", "Bağlantı geri gelmezse" başlıklı, SSH komutları içeren bir
bölüm ve düğmelerin altında küçük bir satır: "Panel yanıt veriyor. … paneli
açın." Sayfa, "Paneli aç" düğmesine basılana kadar böyle kaldı. Ortada bir
sorun yoktu ve sayfa kişiyi boş yere bir terminale yönlendirmişti. Kişi böyle
bir sayfanın neden var olduğunu sordu.

**Kişinin şimdi gördüğü:** sayfa bir seferde üç şeyden birini gösterir.

- **İlk iki dakikası boyunca bir bekleme.** Bu tarayıcı son 30 dakika içinde
  bir güncelleme başlattıysa "Panel yeniden başlıyor", başlatmadıysa "Panel
  bekleniyor" başlığı ve tek bir açıklama: güncelleme sırasında panel
  yeniden başlar ve bu genellikle bir dakikadan kısa sürer (ya da: panel az
  önce yanıt vermedi); sayfa panele kendiliğinden döner; bir şey yapmanız
  gerekmez.
  Beklerken ekranda bir işaret döner. Hiçbir komut ve hiçbir düğme yoktur.
  Sayfa panele 3 saniyede bir sorar.
- **Panel yanıt verir vermez, panel.** Sayfa kendiliğinden döner: açılamayan
  adrese ya da panelin başlangıç sayfasına. Bunu bir tarayıcı sekmesinde iki
  dakika içinde en çok iki kez yapar; panel bu süre içinde üçüncü kez yanıt
  verirse sayfa "Panel yeniden yanıt veriyor" başlığını, tek bir cümleyi ve
  "Paneli aç" düğmesini gösterir, başka hiçbir şeyi göstermez.
- **İki dakika yanıt gelmezse, yardım.** Sayfa önceden gösterdiğini gösterir:
  sunucunun durumunu göremediğini, güncellemenin kayıtlı kimliğini ve sunucu
  yöneticisinin kurtarmanın durumunu SSH ile okuyabileceği komutları. 15
  saniyede bir sorar ve panel yanıt verdiğinde yine kendiliğinden döner.
- **Arka planda bırakılan bir sekmede de aynısı.** Sayfa, sekmesi
  görünmezken de sormayı sürdürür (tarayıcı o sırada daha seyrek sorabilir)
  ve panel yanıt verdiğinde ona kendiliğinden döner. Kişi sekmeye geri
  döndüğünde iki dakika yeniden başlar: bekleme ekranını görür ve sayfa
  hemen sorar.

Sayfa yalnız panelin yanıt verdiğini kanıtlar. Bir güncellemenin başarılı mı
başarısız mı olduğunu asla söylemez ve sunucuda hiçbir şey başlatmaz. Neyin
panelin yanıtı sayıldığı değişmez.

**Panelin kendi yeniden yüklemesi de paneli bekler.** Panelin bir bölümü
yüklenemediğinde, büyük olasılıkla sayfa açıkken panel güncellendiği için,
sayfa kısa bir uyarıdan sonra kendini yeniden yükler. Bu yeniden yükleme artık
panel yanıt verene kadar bekler; böylece panel yeniden başlarken yukarıdaki
sayfaya düşmez. Biten bir güncellemeden sonraki yeniden yükleme zaten panelin
kendi yanıtını izliyordu ve değişmez.

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

**Bu güncellemeden önce hiçbir şey yapmak gerekmez.**

Bu güncelleme sırasında tarayıcı hâlâ önceki sayfayı saklar. O sayfa
görünürse, düğmelerinin altındaki küçük satır panelin yeniden yanıt
verdiğini söyler; o zaman "Paneli aç" panele döner. Hiçbir komut gerekmez.

## Güncellemeden sonra ne beklenir

- **Kimsenin oturumu kapanmaz.** Güncelleme, her güncellemede olduğu gibi,
  sunucudaki paneli ve yardımcısını yeniden başlatır.
- **Güncelleme hiçbir siteyi, web sunucusunu, PHP hizmetini, veritabanını,
  posta, DNS, FTP ya da SSH hizmetini, güvenlik duvarını, VPN'i ya da
  programı yeniden başlatmaz:** her biri çalışan sürecini korur.
- **Tarayıcı yeni sayfayı**, güncellemeden sonra paneli ilk açtığında saklar.
  O andan sonra yanıtsız geçen bir an yukarıdaki beklemeyi gösterir.
- **Barındırılan bir sitenin ziyaretçisinin fark ettiği:** güncelleme
  sırasında da sonrasında da hiçbir şey.

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme, önceden olduğu gibi panel olmadan çalışır.**
- **Tarayıcının sakladıkları** değişmez: yalnız sayfanın kendi herkese açık
  dosyaları; panelin yanıtları, oturum ya da bir güncellemenin durumu asla.
  Sayfanın güvenlik kuralları olduğu gibi kalır.
- **Hiçbir yetki değişmez.**
- **alpha.165 notlarının "Bu sürüm neyi değiştirmez" bölümündeki maddeler
  olduğu gibi kalır.**

## alpha.165'e dönmek

- **Başarısız olan bir güncelleme**, yeni panel başlamadan önce
  **kendiliğinden alpha.165'e döner.**
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel geri dönüş yolu sunmaz
  ve sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi reddeder.
- **alpha.165 yeniden çalışsaydı**, tarayıcı paneli bir sonraki açışında
  alpha.165'in sayfasını yeniden saklardı.

## Bilinen sınırlar

- **Bu sürüme güncelleme**, önceki sayfayı saklayan bir tarayıcıda hâlâ o
  sayfayla karşılaşır ("Güncellemeden önce" bölümüne bakın).
- **"Panel yeniden başlıyor"** başlığı, bu tarayıcı bir güncelleme
  başlattıktan sonra 30 dakika boyunca gösterilir; panel bu sürede başka bir
  nedenle yanıt vermeyi bıraktığında da. İki dakikadan sonra sayfa yardımı önceden
  olduğu gibi gösterir.
- **Sayfanın sekme için hiçbir şey saklamasına izin vermeyen bir tarayıcı**,
  panel yanıt verdiğinde kendiliğinden dönmek yerine "Panel yeniden yanıt
  veriyor" başlığını ve "Paneli aç" düğmesini gösterir: bu olmadan sayfa
  dönüşlerini sayamazdı.
- **Temizlendikten sonra paneli açmamış bir tarayıcıda**, yeni bir
  tarayıcıda ya da tarayıcının güvenmediği bir adreste saklı sayfa hiç
  yoktur; tarayıcı önceden olduğu gibi kendi hata sayfasını gösterir.
- **Panel, 60 dakika boyunca tıklama ya da tuşa basma olmazsa yöneticinin
  oturumunu kapatır.** Süre bir ayardır ("Panel erişimi", "Bu kadar süre
  kullanılmayınca oturumu kapat"). Güncelleme gibi uzun bir işlemi izlemek
  kullanım sayılmaz ve oturum kapanmadan önce hiçbir uyarı gösterilmez.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.
- **alpha.165'in bilinen sınırları olduğu gibi kalır**
  ([alpha.165 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.165.tr.md)).

## Laboratuvarda denenenler

Son derleme 12 Aralık 2026'da iki laboratuvar sunucusunda denendi: Debian
13 ve Ubuntu 24.04. İkisi de alpha.165'i çalıştırıyordu ve tarayıcı
güncelleme ekranında bırakılarak panelin güncelleme ekranından güncellendi:
önce bu sürümün son derlemesine, sonra tarayıcı yeni sayfayı saklıyorken
aynı derlemenin ikinci bir kopyasına.

- **Güncellemeler:** kimsenin oturumu kapanmadı ve her hizmet çalışan
  sürecini korudu (posta hizmeti yapılandırmasını bir kez yeniden okudu).
  İki seferde de kişi panelin güncelleme ekranında kaldı ve güncellemenin
  sonucunu tıklamadan gördü; ikincisinde bu, panel yeniden yanıt verdikten
  yaklaşık 17 saniye sonraydı. İlk güncelleme sırasında önceki sayfa
  görünmedi. Arka planda bırakılan ikinci bir sekme yeni sürüme
  kendiliğinden geçti.
- **Panel bilerek durdurulup sayfa yenilendiğinde:** tarayıcı, son 30
  dakikada bir güncelleme başlatmışsa "Panel yeniden başlıyor", başlatmamışsa
  "Panel bekleniyor" başlığını gösterdi; Türkçe ve İngilizce, hareket eden
  işaretiyle, komut ve düğme olmadan. Sayfa panele 3 saniyede bir sordu ve
  panel başladıktan sonra 6 saniye içinde panele kendiliğinden döndü; kişinin
  oturumu açıktı.
- **Yanıtsız geçen iki dakika:** yardım iki dakikadan sonra göründü. Sayfa
  bundan sonra 15–17 saniyede bir sordu ve panel başladığında yine
  kendiliğinden döndü.
- **Arka planda bırakılan bir sekme** sormayı sürdürdü ve kendiliğinden
  döndü. Arka plandayken yardıma ulaşmış bir sekme, panel hâlâ duruyorken
  öne getirildiğinde yeniden beklemeyi gösterdi ve hemen sordu (Ubuntu).
- **Her dönüşten sonra** panel 10–32 saniye boyunca kendi "Panel
  başlatılıyor" ekranını, ardından tıklama gerekmeden sayfayı gösterdi.
- **Sayfanın sorduğu:** tek isteği, panelin yanıt verip vermediğine dair
  kendi denetimiydi. Her sayfa bir kez döndü.

Denenmeyenler: bu sürüme güncelleme sırasında önceki sayfa (görünmedi), iki
dakika içinde üçüncü bir dönüş, sayfanın sekme için hiçbir şey saklamasına
izin vermeyen bir tarayıcı, başarısız olan bir güncelleme, Arch Linux.

## Kanıt

Şema değişikliği yok: şema 82 kalır (geçiş yok, yeni tablo yok, yeni ayar
satırı yok). Panelin ve yardımcısının programlarında değişiklik yok:
değişiklik yalnız panelin web sayfalarındadır. Tarayıcının sakladığı sayfa
biçimini korur; tarayıcı onu, paneli ilk açtığında bu sürümün sayfasıyla
değiştirir. Sürüm sırası 165 → 166. Risk özetinin özeti değişmez.

Testler:

- Sayfanın zamana ve güncelleme kaydına göre üç durumu, her durumda ve
  görünmeyen bir sekmede kendiliğinden dönüş, sekme yeniden görününce
  yeniden başlayan bekleme, yeniden başlama başlığının 30 dakikası, iki
  dakikada en çok iki dönüş sınırı, tek "yeniden
  yanıt veriyor" durumu, beklemede komut ve düğme olmaması, neyin panelin
  yanıtı sayıldığının kuralı ve İngilizce ile Türkçe sözlerin anahtar anahtar
  eşleşmesi: `web/tests/recovery-page-returns.test.mjs`.
- Paneli bekleyen kendi yeniden yüklemesi:
  `web/tests/access-hold-runtime.test.mjs`.
- Tarayıcı çalışanının testleri (`web/tests/recovery-worker.test.mjs`)
  değişmedi ve geçiyor.
