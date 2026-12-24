# v0.1.0-beta.8

[English](RELEASE-NOTES-v0.1.0-beta.8.md)

**Posta sağlığı artık sunucunuzun posta gönderdiği her adresi denetler;** IPv4
ve IPv6'ya ayrı ayrı bakar. Posta sunucusunun eksik IPv6 kaydını panel kendisi
ekler. Müşteriler ve bayiler için altı hazır plan baştan gelir. Postalarınızın
başka bir yerdeki kopyası da oranın bağlantısı ya da elektriği kesildiğinde
daha iyi toparlanır. Panelin veritabanı düzeni değişir (şema 88'den 89'a).
**Kurulu panelleri yalnız sahibi, panelin kendi güncelleme ekranından
günceller.**

## beta.7 gibi kurulur

- **Bu sürüm yeni kurulmuş bir sunucuya** kurulum komutuyla ya da beta.7
  çalıştıran bir sunucunun güncelleme ekranından sahibi tarafından kurulur.
- **alpha.169'dan önceki bir sürümle kurulmuş bir sunucu,** üzerinde web
  siteleri oluşturulmuşsa bu sürüme de güncellenmez; güncelleme, beta.7'de
  olduğu gibi hiçbir şey başlamadan reddedilir.

## Bu sürüm ne getiriyor

### Her adres için posta sağlığı

- **Bir sunucu hem IPv4 hem IPv6 üzerinden posta gönderebilir.** Şimdiye kadar
  yalnız IPv4 adresi denetleniyordu; bu yüzden Gmail, IPv6 üzerinden giden
  postayı reddederken sunucu sağlıklı görünebiliyordu.
- **Artık her adresin kendi sonucu var.** Alan adının posta sayfasındaki
  "Teslim edilebilirlik sağlığı", şimdi ne yazdığını, ne olması gerektiğini ve
  kimin değiştireceğini söyler; değerleri kopyala düğmeleriyle verir. Herkese
  açık IPv6 adresi olmayan bir sunucuda IPv6'dan söz edilmez.
- **Bir adresin ters adını** yalnız sunucuyu kiraladığınız firma
  değiştirebilir. Önce başka bir kaydın eklenmesi gerekiyorsa sayfa bunu söyler;
  çünkü bazı firmalar adı ancak o zaman kabul eder.
- **Posta sunucusunun eksik IPv6 kaydını (AAAA),** DNS bölgesini bu sunucuda ilk
  kurulum hazırladıysa panel bir kez kendisi ekler. Bölge bu sunucudaysa ama
  panel kaydı eklemediyse yönetici "AAAA kaydını ekle" düğmesine basar. DNS
  başka yerdeyse sayfa, kopyalayacağınız kaydı verir.
- **Panel var olan bir kaydı değiştirmez ya da silmez;** sizin sildiğiniz kaydı
  da geri koymaz.
- **Yeni bir sunucuda IPv6 kaydını ilk kurulum hazırlar.** Kurulumun son
  sayfası, firmanızda ayarlamanız gereken ters adları listeler.
- **IPv6 adresini içermeyen bir SPF kaydı** da yeni değeriyle birlikte
  gösterilir.

### Hazır planlar

- **Panelle altı plan gelir:** müşteriler için Başlangıç, Standart ve Pro;
  bayiler için Bayi Başlangıç, Bayi Standart ve Bayi Pro.
- **Sayıları:**

| Plan | Müşteri | Alan adı | Veritabanı | Posta kutusu | Disk |
|---|---|---|---|---|---|
| Başlangıç | - | 1 | 2 | 10 | 5 GB |
| Standart | - | 5 | 10 | 50 | 20 GB |
| Pro | - | 20 | 40 | 200 | 50 GB |
| Bayi Başlangıç | 10 | 20 | 40 | 100 | 50 GB |
| Bayi Standart | 25 | 50 | 100 | 250 | 100 GB |
| Bayi Pro | 50 | 100 | 200 | 500 | 200 GB |

- **Aylık trafikte sınır yoktur.** Giden postada saatlik sınır bir posta kutusu
  için 100, bir alan adı için 200, bir barındırma hesabı için 500 alıcıdır.
- **Öteki planlardan farkları yoktur:** düzenler, adını değiştirir ya da
  silersiniz. Silinen plan geri gelmez.
- **Neyi vermezler:** SSH, VPN, proxy siteler, Python uygulamaları, hesabın
  kendi programları ile yapay zekâ ve otomasyon uygulamaları. Sunucuda sunulan
  geri kalan her şeyi, sonradan kurduklarınızı da verirler.
- **İlk "Kaydet"ten sonra** böyle bir plan, her plan gibi tam olarak formda
  işaretli olanları verir. Sonradan kurduklarınız artık kendiliğinden
  eklenmez.
- **Plan formu daha anlaşılır:** boş bırakılan bir sınırın ne anlama geldiği
  tam yazılır, örneğin "sınır yok" ya da "Boşsa: en çok 512 MB". Yeni bir bayi
  planı da Bayi Standart'ın sayılarıyla başlar.

### Postaların başka bir yerdeki kopyasında düzeltmeler

- **Kopan bir bağlantıdan sonra** posta kutusu yeniden güncel sayılmadan önce
  oradaki kopyalar denetlenir; en yeni kopya orada kaybolduysa bir kez daha
  gönderilir.
- **Uzak yer yanıt vermez olursa** sayfa bunu yaklaşık bir dakika içinde, ne
  zamandan beri olduğuyla birlikte söyler. Yeniden yanıt verince gönderme
  kendiliğinden sürer.
- **Bir kutunun oradaki deposunun ayar dosyası boşsa** (orada elektrik kesilince
  böyle kalabilir) o kopyaları hiç kimse açamaz. "Oradan sil ve baştan başla…"
  artık yalnız o depoyu, siz onaylayınca siler ve kutu yeniden gönderilir.
- **Bu sunucunun orada bıraktığı** ve elektrik kesintisiyle geri gelen bir
  kilit kendiliğinden kalkar.
- **Yalnız eski kopyalar temizlenemiyorsa** sayfa en yeni kopyanın
  gönderildiğini söyler, temizliği ayrıca yazar.
- **"Şimdi gönder",** son göndermenin hemen ardından da daha yeni bir gecenin
  kopyasını gönderir.

### İki düzeltme daha

- **Geri getirilen postanın sonucu,** sayfayı yenileyince de yerinde durur.
- **Sistem veritabanlarındaki "Anlık görüntüyü indir",** `/tmp` alanı küçük bir
  sunucuda küçük bir veritabanını artık reddetmez.

## Güncelleme kendiliğinden ne yapar

- **Bir DNS kaydı ekleyebilir.** Panel açıldıktan yaklaşık üç dakika sonra posta
  sunucusunun eksik AAAA kaydını bir kez ekler. Bunu ancak şunların hepsi
  doğruysa yapar: o bölgeyi bu sunucuda ilk kurulum hazırlamıştır, adın yalnız
  bu sunucunun IPv4 adresi vardır, posta sunucunun kendi herkese açık IPv6
  adresinden çıkar ve posta hizmetleri IPv6'yı dinler. "Teslim edilebilirlik
  sağlığı" sonra kaydı CelikPanel'in eklediğini söyler.
- **Altı hazır planı ekler, hiç kimseyi bir plana geçirmez.** Var olan planlar,
  hesaplar ve haklar olduğu gibi kalır.
- **Uzak yere son göndermesi yarıda kalmış bir kutunun** oradaki kopyaları bir
  kez denetlenir.

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme önceki gibi panel olmadan çalışır.**
- **Kendi DNS kayıtlarınız kalır.** Güncelleme, yukarıdaki tek kayıt dışında DNS
  kaydı yazmaz.
- **Var olan veriler kalır.** Güncelleme panelin veritabanına bir sütun ile hazır
  planları ekler; var olan hiçbir planı ya da hesabı değiştirmez.

## beta.7'ye dönüş

**Tamamlanmış bir güncelleme geri alınmaz.** Panel bir dönüş yolu sunmaz;
sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi hiçbir şeyi
durdurmadan reddeder. Bir sunucu beta.7'ye ancak güncellemeden önce alınmış,
bütün sunucunun anlık görüntüsü ya da yedeği geri yüklenerek döner.

## Bilinen sınırlar

- **Önceki betaların bilinen sınırları sürer;**
  [beta.1](RELEASE-NOTES-v0.1.0-beta.1.tr.md#bilinen-sınırlar),
  [beta.3](RELEASE-NOTES-v0.1.0-beta.3.tr.md#bilinen-sınırlar),
  [beta.4](RELEASE-NOTES-v0.1.0-beta.4.tr.md#bilinen-sınırlar),
  [beta.5](RELEASE-NOTES-v0.1.0-beta.5.tr.md#bilinen-sınırlar),
  [beta.6](RELEASE-NOTES-v0.1.0-beta.6.tr.md#bilinen-sınırlar) ve
  [beta.7](RELEASE-NOTES-v0.1.0-beta.7.tr.md#bilinen-sınırlar) notlarında
  listelenir. beta.7'dekilerden ikisi artık orada yazıldığı gibi değildir:
  gönderme sürerken ulaşılamaz olan bir yer yarım saatte değil, yaklaşık bir
  dakikada söylenir; bu sunucunun orada bıraktığı kilit de aşağıdaki durum
  dışında kendiliğinden kalkar.
- **Posta sağlığı, güvenlik duvarının** IPv6 üzerinden postaya izin verip
  vermediğini denetlemez; başka bir firmanın posta sunucusu üzerinden
  gönderdiğiniz postayı da hesaba katmaz.
- **Bir IPv6 adresinin denetimi yanıt alamazsa** alan adının üstündeki kısa
  sağlık satırı postayı yine de tam gösterebilir; "Teslim edilebilirlik sağlığı"
  adresin sorgulanamadığını söyler.
- **İkinci bir DNS sunucusu varsa** o sunucunun kendi adlarına yine yalnız IPv4
  kaydı yazılır.
- **Adını değiştirmeden düzenlediğiniz bir hazır plan** "Hazır" işaretini
  yitirir ama adını korur; aynı adı taşıyan kendi planınızla karışabilir.
- **Bir hazır planın yalnız giden posta sınırlarını** posta sunucusunun
  sayfasında değiştirmek planı kaydetmek sayılmaz; "Hazır" işareti kalır.
- **Uzak yerde geri gelen bir kilit** ancak onu bu sunucu, bu sürümle ve son 24
  saat içinde kaldırdıysa kendiliğinden gider. Yoksa siz onu kılavuzdaki
  `restic unlock` komutuyla kaldırana kadar kalır.
- **Ayar dosyası boş bir depoyu başka bir kayıt ya da başka bir sunucu da
  kullanıyorsa** o depo sayfadan silinmez; "Yeni bir depo başlat…" ile onsuz
  sürdürülür.
- **Uzak yerden posta getirilirken ya da oradaki bir depo silinirken** sayfa, o
  yerin yanıt vermez olduğunu söylemez.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.

## Testlerle denetlendi

Adreslerin denetimi, eklenen kayıt, hazır planlar ve plan formu otomatik
testlerle denendi; sayfalarına örnek verilerle gerçek bir tarayıcıda bakıldı.
Uzak kopyanın düzeltmeleri gerçek `restic` programıyla da denendi: boş bir ayar
dosyası, yanlış bir parola cümlesi, kaybolmuş bir kopya ve geri gelen bir kilit
birbirinden ayırt edildi ve yukarıda yazıldığı gibi işlendi. Oradaki depo
gerçek bir sağlayıcı değil, bir benzeriydi.

## Gerçek sistemlerde denenenler

CHECK-SENTENCES-HERE
