# v0.1.0-beta.7

[English](RELEASE-NOTES-v0.1.0-beta.7.md)

> **Yayımlandı:** 2026-12-24 (UTC): sürüm commit'i `32b965d9b`, GitHub ön sürümü 00:59:28Z, indirme sitesi yaklaşık 01:03Z (herkese açık denetim 27/27).

**Postaların artık kendi yedekleri var.** Her posta kutusu her gece sunucuda
kendiliğinden kopyalanır ve silinen bir ileti ekrandan geri getirilir.
İsterseniz şifrelenmiş bir kopya da günde bir kez başka bir yere gider.
Ayrıca bir sitenin iletişim formu, sunucunun reddettiği ileti için artık
"gönderildi" yanıtı almaz. Panelin veritabanı düzeni değişir (şema 86'dan
88'e). **Kurulu panelleri yalnız sahibi, panelin kendi güncelleme ekranından
günceller.**

## beta.6 gibi kurulur

- **Bu sürüm yeni kurulmuş bir sunucuya** kurulum komutuyla ya da beta.6
  çalıştıran bir sunucunun güncelleme ekranından sahibi tarafından kurulur.
- **alpha.169'dan önceki bir sürümle kurulmuş bir sunucu,** üzerinde web
  siteleri oluşturulmuşsa bu sürüme de güncellenmez; güncelleme, beta.6'da
  olduğu gibi hiçbir şey başlamadan reddedilir.

## Bu sürüm ne getiriyor

### Her posta kutusunun gecelik kopyası

- **Açmanız gereken bir şey yok.** Sunucu saatiyle 02.30 dolayından başlayarak
  bütün posta kutuları sırayla kopyalanır. Bu sırada posta gelmeye devam eder.
- **Son 14 gece saklanır.** Yönetici, Sunucu menüsündeki "Posta yedekleri"
  sayfasında 3 ile 60 arasında bir sayı seçebilir.
- **Bir kopyada ne var:** bütün klasörlerdeki bütün iletiler, süzgeçler, posta
  kutusunun ayarları ve web postası kuruluysa oradaki kişiler ile ayarlar.
- **"Şimdi yedekle",** alan adının Posta bölümündeki "Posta yedekleri"
  sekmesinde hemen bir kopya daha alır.
- **Kopyalar az yer kaplar.** Kutuda duran bir ileti ikinci kez yer kaplamaz.
  Silinen bir iletinin yeri, onu tutan son kopya silinince boşalır.
- **Önce posta gelir.** Diskte 2 GB'tan az boş yer varsa kopya alınmaz ve en
  eski kopyalar silinir; her kutunun en yeni üç kopyası kalır.
- **Bir posta kutusu ya da alan adı silinince** kopyaları da postası gibi 30
  gün saklanır.

### Posta geri getirmek

- **"Posta geri getir…"** bir günün kopyasını posta kutusuyla karşılaştırır ve
  eksik iletileri gönderen, konu ve tarihle listeler. İletileri, klasörleri ya
  da hepsini seçersiniz.
- **Yalnız eksik olan geri gelir,** bulunduğu klasöre. Kutudaki hiçbir şey
  değiştirilmez, üzerine yazılmaz, silinmez; aynı düğmeye iki kez basmak
  hiçbir şeyi iki kez eklemez.
- **Debian 13 ya da Ubuntu 26.04 gerekir** (Dovecot 2.4). Daha eski sistemlerde
  gecelik kopyalar yine alınır; yönetici iletileri kılavuzdaki komutlarla
  kopyadan çıkarır.

### İsterseniz başka bir yerde de bir kopya

- **"Posta yedekleri"ndeki "Uzak yer ekle…"** her posta kutusunun en yeni
  kopyasını günde bir kez S3 uyumlu bir depoya ya da SFTP sunucusuna gönderir.
  İlk seferden sonra yalnız yeni olan gider. Yönetici bunu bütün alan adları
  için birden açabilir.
- **Kopyalar sunucudan çıkmadan önce** o yerin parola cümlesiyle şifrelenir.
  O olmadan onları hiç kimse açamaz; biz de açamayız. Ekran bunu ilk kopyadan
  önce söyler: parola cümlesini sunucunun dışında bir yere yazın.
- **Posta oradan da geri getirilebilir,** aynı ekrandan.
- **İşi `restic` programı yapar.** Sistemin kendi paketlerinden, biri uzak
  kopyayı açınca kurulur. Debian 13, Ubuntu 26.04 ya da sonrası gerekir.
- **Orada kaç günlük ve haftalık kopya kalacağını siz belirlersiniz.** Eski bir
  kopya, ancak yenisi oraya ulaşıp kopyalar sağlam bulunduktan sonra silinir.
  Panel orada bu sunucunun göndermediği kopyalar bulursa hiçbir eski kopyayı
  silmez ve yöneticiye sorar.
- **Bir sorun olduğunda** sayfa nedenini, kimin işlem yapacağını ve sonraki
  adımı söyler. İki gündür orada yeni kopyası olmayan bir kutu "Şu anki
  sorunlar"da da görünür.

### İki kopya da panel olmadan kullanılabilir

Gecelik kopyalar sıradan klasörlerdir; uzak yerdekiler de `restic` olan her
bilgisayarda açılan sıradan `restic` depolarıdır. Komutlar kılavuzun
"Sunucuyu CelikPanel'siz yönetmek" bölümündedir. Yeni kopyalar yalnız panel
çalışırken alınır ve gönderilir.

### Düzeltmeler

- **Bir iletişim formu, sunucunun reddettiği ileti için artık "gönderildi"
  yanıtı almaz.** Böyle bir form PHP'nin `mail()` işlevini kullanır. Posta
  sunucusu iletiyi reddettiğinde `mail()` yine de "gönderildi" diyor, ileti
  kayboluyordu. Artık "gönderilmedi" der ve form kendi hatasını gösterebilir.
- **Önceden "gönderildi" diyen bir form şimdi "gönderilmedi" diyebilir.** İletileri
  o zaman da kayboluyordu. Bir sitenin posta göndermesi için bir posta
  kutusunun kullanıcı adı ve parolası gerekir (587 ya da 465 numaralı portta
  SMTP); örneğin WordPress'te bunlar bir SMTP eklentisine yazılır. Sitelerin
  neyi gönderebileceği değişmez.
- **Önceki notlarımızdaki bir cümle yanlıştı.** v0.1.0-alpha.125'in notları bir
  sitede PHP `mail()` için "artık false döner" diyordu. Reddedilen bir ileti
  için bu doğru değildi: true dönüyordu. Bu sürümle birlikte doğrudur.
- **Posta sunucusunun sayfası,** kendi sınırları içinde çalışan sitelerin
  reddedilen denemelerini de artık sayar.
- **SFTP sunucusuna gönderilen kopyalar orada daha güvende.** Bir dosya, ancak
  sunucu onu diskine yazdığını bildirince gönderilmiş sayılır. Önceden orada
  elektrik kesilirse boş dosyalar kalabiliyordu. Bu, sitelerin yedekleri için de
  geçerlidir; SFTP sunucusunun bunu desteklemesi gerekir, OpenSSH destekler.
- **celikpanel.net'teki sorun bildirme formu,** yolda yarıda kesilen bir
  bildirimi artık tamamlanmış saymaz. Bu, panelin bir parçası değildir.

## Güncelleme kendiliğinden ne yapar

- **İlk gecelik kopyalar panel açıldıktan kısa süre sonra,** kutular sırayla
  kopyalanarak alınır. Sonrakiler gece alınır.
- **Biri uzak kopyayı açana kadar başka bir yere hiçbir şey gönderilmez ve
  `restic` kurulmaz.** Bir sitenin yedekleri zaten uzak bir yere gidiyorsa
  "Posta yedekleri", postaların da oraya gidip gitmeyeceğini bir kez sorar.
- **Var olan PHP siteleri `mail()` düzeltmesini panelden alır;** panel
  açıldıktan on dakika sonra başlar, bir düğmeye basmanız gerekmez. PHP bunun
  için ayarlarını yeniden okur. Sunucunun ortak PHP hizmetini kullanan bir
  sitede o anda süren bir istek yarıda kesilebilir.
- **Kendi düzenlediğiniz ayarlar korunur:** düzenlediğiniz bir PHP havuz dosyası
  ve PHP ayarlarına kendi yazdığınız `sendmail_path`.

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme önceki gibi panel olmadan çalışır.**
- **Bir sitenin kendi yedekleri olduğu gibi kalır.** Posta yine onların içinde
  değildir; kendi kopyaları vardır.
- **Var olan veriler kalır.** Güncelleme panelin veritabanına tablolar ekler,
  var olan hiçbir satırı değiştirmez. Kullanıcı adları, lisanslar ve haklar
  olduğu gibi kalır.

## beta.6'ya dönüş

**Tamamlanmış bir güncelleme geri alınmaz.** Panel bir dönüş yolu sunmaz;
sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi hiçbir şeyi
durdurmadan reddeder. Bir sunucu beta.6'ya ancak güncellemeden önce alınmış,
bütün sunucunun anlık görüntüsü ya da yedeği geri yüklenerek döner.

## Bilinen sınırlar

- **Önceki betaların bilinen sınırları sürer;**
  [beta.1](RELEASE-NOTES-v0.1.0-beta.1.tr.md#bilinen-sınırlar),
  [beta.3](RELEASE-NOTES-v0.1.0-beta.3.tr.md#bilinen-sınırlar),
  [beta.4](RELEASE-NOTES-v0.1.0-beta.4.tr.md#bilinen-sınırlar),
  [beta.5](RELEASE-NOTES-v0.1.0-beta.5.tr.md#bilinen-sınırlar) ve
  [beta.6](RELEASE-NOTES-v0.1.0-beta.6.tr.md#bilinen-sınırlar) notlarında
  listelenir. Posta kutularının yedeği olmadığı yolunda yazdıkları artık
  geçerli değildir.
- **Gecelik kopyalar postalarla aynı diskte durur.** Disk kaybolursa ikisi de
  kaybolur. Buna karşı yalnız başka bir yerdeki kopya yardım eder.
- **İki kopya arasında gelip silinen bir ileti** hiçbir kopyada bulunmaz.
- **Panel yalnız iletileri geri getirir.** Süzgeçler, ayarlar ve web postasının
  kişileri kopyalardadır, ama panel onları geri koymaz.
- **Panel, uzak yerdeki postayı henüz yeni bir sunucuya getiremez.** Kılavuz
  bunun yolunu komutlarla gösterir.
- **Gönderme yarıda kesilirse** yaklaşık son on dakikada gönderilenler,
  göndermenin ilk dakikalarında kesilirse o ana kadarkilerin hepsi yeniden
  gönderilir.
- **Gönderme sürerken uzak yere ulaşılamaz olursa** sayfa, nedenini yazmadan
  önce yaklaşık yarım saat "Gönderiliyor" diyebilir. Posta bundan etkilenmez;
  gönderme kendiliğinden yeniden denenir.
- **Uzak yerde elektrik kesilirse** orada `restic` programının bir kilidi
  kalabilir. Yeni kopyalar gitmeyi sürdürür, ama kılavuzdaki `restic unlock`
  komutuyla kilidi kaldırana kadar eskiler silinmez. Sayfa kopyaların kilitli
  olduğunu söyler.
- **Sunucunun saati bir ara ileri gitmişse** uzak yerdeki eski kopyalar, o tarih
  geçene ya da siz yeni bir depo başlatana kadar silinmez. Sayfa bunu söyler.
- **Uzak bir yerin parola cümlesi** panelde değiştirilemez.
- **Komut satırındaki PHP,** örneğin bir sitenin zamanlanmış görevlerinde,
  reddedilen bir ileti için hâlâ "gönderildi" der.
- **Düzenlediğiniz bir PHP havuz dosyası,** CelikPanel'in sürümünü alana kadar
  eski yanıtı verir.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.

## Testlerle denetlendi

Posta yedekleri gerçek programlarla, panelin ekranları olmadan, Debian 13 ve
Ubuntu 26.04 deneme sistemlerinde denendi: silinen iletiler klasörü, tarihi ve
işaretleriyle birer kez geri geldi; gecelik kopyalardan Debian 13'te, bir SFTP
sunucusundan ikisinde de. Yarıda öldürülen bir gönderme kopyaları kullanılır
durumda bıraktı. S3 yalnız bir benzeriyle denendi, gerçek bir sağlayıcıyla
denenmedi; uzak kopya da en çok yaklaşık 150 MB'lık posta kutularıyla denendi.
PHP'nin yanıtı Ubuntu 26.04'te PHP 8.5 ve Postfix ile denendi: reddedilen ileti
"gönderilmedi" yanıtını aldı, kabul edilen ileti bir kez ulaştı.

## Gerçek sistemlerde denenenler

- Ubuntu 26.04'te bir sunucu, kendi güncelleme ekranından beta.6'dan bu sürüme
  güncellendi. Posta, siteler, DNS ve web postası bu sırada hep yanıt verdi;
  dört kutudaki 1.204 ileti sonrasında baytı baytına aynıydı.
- Silinen iletiler bir gecelik kopyadan ve bir SFTP sunucusundan geri getirildi;
  her biri bir kez, kendi klasörüne, işaretleri ve tarihiyle geldi.
- Postalar SFTP sunucusuna gönderilirken o sunucu kapatıldı, elektriği kesildi
  ve panel yeniden başlatıldı. Gönderme her seferinde kendiliğinden sürdü;
  ardından en yeni kopya oradan eksiksiz geri yüklenebildi.
- Panel durdurulmuşken posta gelmeyi sürdürdü; kılavuzdaki komutlar bir gecelik
  kopyadaki ve SFTP sunucusundaki bütün iletileri geri getirdi.
- PHP `mail()`, reddedilen iletiler için "gönderildi" yerine "gönderilmedi"
  demeye, panel açıldıktan on dakika sonra kendiliğinden başladı.
- Sunucunun tamamı yeniden başlatıldıktan sonra bütün hizmetler kendiliğinden
  geri geldi ve sıradaki gece planlandı.
- Bunlar, sürüm tamamlanırken hazırlanan derlemelerde denendi; güncelleme,
  elektrik kesintisi ve yeniden başlatma son derlemede de denendi.
- Bu sürümle denenmeyenler: Debian 13'te güncelleme, gerçek bir S3 sağlayıcısı
  ve birkaç gigabaytlık bir uzak kopya.
