# v0.1.0-alpha.159

[English](RELEASE-NOTES-v0.1.0-alpha.159.md)

> **Yayımlandı**, 5 Aralık 2026 (UTC): sürüm commit'i `dfa9bd5da`, GitHub ön sürümü 22:27:51Z, indirme portalı yaklaşık 22:32Z (dış denetim 27/27).

**Bir açıklık sürümü: bağlantı bilgileri tek kutuda durur, Programlar
sekmesi de bir programın dosyalarının nereye gittiğini söyler.** Bir sitenin
FTP, SFTP ve SSH bölümü ile bir veritabanının kartı artık bir programın
gerek duyduğu bilgilerle, her biri kopyalanmaya hazır olarak başlar.
Programlar sekmesi, dosya yöneticisi ve sunucunun iletileri, bir programın
dosyalarının SFTP ile `public_html`'in yanındaki bir klasöre yüklendiğini,
asla dosya yöneticisiyle yüklenmediğini söyler. Birkaç ekran olanı daha
açık söyler: bir programın Ortam değişkenleri penceresi, az önce başlatılmış
bir program, bir veritabanının dışarıdan bağlantıları, Yükle düğmesi için
fazla büyük bir dosya ve henüz veritabanı tutmayan bir kümeyle PostgreSQL
sayfası. Hiçbir koruma ve hiçbir yetki değişmez. Panelin veritabanı düzeni
değişmez. **Kurulu panelleri yalnız sahibi, panelin kendi güncelleme
ekranından günceller.**

## alpha.158'den güncelleme

1. Her zamanki gibi panelin kendi güncelleme ekranından güncelleyin.
2. **Panelin veritabanı düzeni değişmez** (şema 81'de kalır). Yeni panel
   açılmadan başarısız olan bir güncelleme kendiliğinden alpha.158'e
   döner. Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.158'e
   dönmek" bölümüne bakın.
3. **Güncellemeden önce bir şey yapmak gerekmez.** Kimsenin oturumu
   kapanmaz. Güncelleme hiçbir siteyi, web sunucusunu, PHP hizmetini,
   veritabanını, FTP ya da SSH hizmetini ya da programı yeniden başlatmaz
   ya da değiştirmez ("Güncellemeden sonra ne beklenir" bölümüne bakın).

## Bu sürüm ne getirir

### Bir sitenin FTP, SFTP ve SSH bölümü: bağlantı bilgileri tek kutuda

Bir sitenin Dosyalar → FTP, SFTP ve SSH bölümünde, başlığın hemen altında
tek bir **Bağlantı bilgileri** kutusu durur. Yönetici, bayi ve müşteri onu
erişim kapalıyken de, okuyan erişimi değiştiremediğinde de görür.

- **Ne gösterir.** İlk satırı durumdur: "Erişim açık." ya da "Erişim
  kapalı. Aşağıdan açın; sonra bu bilgilerle bağlanırsınız." Ardından
  kullanıcı adı, parolanın durumu, SFTP sunucusu ve portu, FTP sunucusu ve
  portu ve başlangıç klasörü gelir. Her değer seçilebilir ve kendi Kopyala
  düğmesi vardır; tarayıcı kopyalamaya izin vermezse değer seçilir ve bir
  satır elle kopyalamayı söyler. Sitenin adı henüz sunucuya ulaşmıyorsa
  kutunun altındaki bir satır onun yerine bağlanılacak sunucu adresini
  verir. Kutu yalnız içindekiler kadar geniştir.
- **Parola asla gösterilmez.** Satırı bir parola belirlenip
  belirlenmediğini söyler: "Belirlendi. CelikPanel parolayı saklamaz ve
  gösteremez; unuttuysanız aşağıdan yenisini belirleyin." ya da parola
  olmadığını ve nereden belirleneceğini. Erişim kapalıyken sunucunun kilitli
  tuttuğu bir parola belirlenmiş sayılır, çünkü erişimi açmak kilidi çözer.
  Sunucu SFTP için yalnız SSH anahtarı kabul ediyorsa satır bunu söyler.
- **FTP sunucuda kurulu değilse** FTP satırı "Bu sunucuda kurulu değil;
  SFTP kullanın." der. O zaman FTP ile ilgili hiçbir şey bağlanma yolu
  olarak sunulmaz: FTP sunucusu ya da portu, programın adımlarında FTP
  adımı ve pasif portlar yoktur; adımlar yalnız SFTP'nindir. Yönetici,
  FTP'yi kurma bağlantısıyla bildirimi görmeye devam eder; bayi ve müşteri
  bunu yalnız kutuda okur.
- **Başlangıç klasörü** programa yazılan değerdir. Altındaki kısa satır,
  bunun sitenin kendi klasörü olduğunu, web sunucusunun gösterdiği
  dosyaların bunun içindeki `public_html` klasöründe, program sitesinin
  programının `app/bin` içinde olduğunu ve üstündeki klasörün (`/`) kapalı
  olduğunu, bu yüzden `/` için "Permission denied" (izin yok) yazısının
  beklenen bir şey olduğunu söyler. Programın varsayılan uzak klasörü
  belirleyen adımı da aynısını ve bu adımın gerekli olduğunu söyler.
- **Aşağıdaki form yalnız değişiklik yapar.** Parola alanı hesabı adıyla
  anar ("… için parola" ya da "… için yeni parola") ve parolayla ilgili bir
  seferde tek bir cümle görünür.
- **Değişiklik listesi** ("Sunucuda şunlar değişecek:"), bir değişiklik
  kaydedilmeden önce gösterilir ve artık panelin dilinde düz cümlelerdir,
  örneğin "SFTP … için açılır; hesap kendi klasörüne kapatılır." Bayi ve
  müşteri hiçbir yol okumaz; yönetici her cümlenin ardından dosyayı ya da
  hizmeti de okur. Yeni bir parolanın belirlenmesi listenin bir cümlesidir;
  parolanın kendisi asla gösterilmez.
- **Erişim açıldıktan sonra** ileti "Erişim açık. Bu bölümün en üstündeki
  bilgilerle bağlanın." der ve kutu görünmüyorsa sayfa ona geri kayar.
- **Komut satırı (SSH) sunucuda sunulmuyorsa** bayi ve müşteri uyarı
  kutusunun yerinde tek sakin bir satır okur; yönetici kurma düğmesiyle
  bildirimi görmeye devam eder.

### Bir veritabanının kartında aynı kutu

Bir alan adının Veritabanları bölümündeki bir veritabanının kartı, onun
bağlantı bilgileriyle başlar: sunucu, port, veritabanı, veritabanıyla
oluşturulan kullanıcı ve parolanın durumu ("Veritabanı oluşturulurken
belirlendi; aşağıda Kullanıcılar bölümünde Yeni parola ile yenisi
verilir."), her biri Kopyala düğmesiyle. Veritabanının başka kullanıcıları
da varsa kullanıcı satırı, diğerlerinin Kullanıcılar bölümünde listelendiğini
söyler. Kişinin kendi bilgisayarından giriş yolu (yönetici için bir SSH
tüneli, diğer herkes için paneldeki web aracı) eskisi gibi aşağıda kapalı
durur.

### Programlar sekmesi bir programın dosyalarının nereye gittiğini söyler

Dosya yöneticisinin en üst düzeyi, her site türü için sitenin
`public_html` klasörüdür. Bir programın `app` klasörü onun yanındadır,
dosya yöneticisinin ulaşamadığı yerdedir. Programlar sekmesi eskiden
insanları Dosyalar bölümüne gönderiyordu; orada oluşturulan bir klasör
`public_html`'in içine düşer ve ziyaretçiler içindekileri indirebilir.

- **Her yükleme cümlesi SFTP (ya da SSH) der:** `app/bin` (Python
  uygulaması için `app/src`) klasörüne, `public_html`'in yanına; kullanıcı
  adı ve sunucunun nerede olduğunu da söyler: Dosyalar → FTP, SFTP ve SSH
  bölümünün en üstündeki Bağlantı bilgileri.
- **Klasör, SFTP programının gösterdiği biçimiyle**
  (`/<sitenin numarası>/app/bin`) bir Kopyala düğmesi ve Dosyalar → FTP,
  SFTP ve SSH bölümüne bir bağlantıyla, tek bir uyarıyla birlikte
  gösterilir: "Bir programın dosyalarını asla public_html içine koymayın:
  oradakileri ziyaretçiler indirebilir."
- **Programın gerek duyduğu izinler** söylenir: 755 ya da 750, sitenin
  hesabı çalıştırabilir, başka hesaplar değiştiremez; setuid ya da setgid
  reddedilir.
- **Çalışırken kod derleyen çalışma ortamları.** Bir program
  oluşturulurken ve yüklenen bir programın başlama hatasının yanında
  sekme, Node.js'in bir programın koruması içinde daha başlarken durduğunu,
  başka böyle ortamların da (Java ve benzerleri) durabileceğini söyler,
  çünkü koruma aynı anda hem yazılabilen hem çalıştırılabilen belleğe izin
  vermez. Node.js, çalışırken derlememesi söylenirse başlar (`--jitless`;
  daha yavaş çalışır); ya da bir Node.js uygulaması Node.js sitesi olarak
  çalışır (Site → Site türü), orada böyle bir kısıt yoktur. Python
  uygulamaları bunun dışındadır.
- **Veritabanını kurmak.** Sekme, programın kendi kurulum komutunu bir kez
  zamanlanmış görev olarak çalıştırmayı (Gelişmiş → Zamanlanmış görevler;
  görev sitenin hesabıyla ama programın Ortam değişkenleri olmadan çalışır)
  ve bir SQL dosyasını Veritabanları bölümündeki İçe aktar ile yüklemeyi
  söyler.
- **Sunucudaki yollar yöneticinindir.** Uygulama klasörünün sunucudaki
  yolunu ve programın hizmet adını yalnız yönetici okur. Bayi ve müşteri
  şunu okur: "Bu program sunucuda kendi hizmeti olarak çalışır;
  CelikPanel'in kendisi çalışmazken de çalışmaya devam eder."
- **Sunucunun bir programın dosyalarıyla ilgili kendi iletileri,** sekmede
  "Sunucunun yanıtı: …" biçiminde görünenler, artık onlar da SFTP (ya da
  SSH) der.
- **Uygulama klasörü sitenin hesabına ait değilse** sonraki adım şöyledir:
  "Sunucunun yöneticisi uygulama klasörünü sitenin hesabına geri verir;
  klasörün yolunu yönetici bu sayfanın altında görür."

### Dosya yöneticisi en üst düzeyini ve sınırını söyler

- En üst düzey "~" yerine `public_html` adıyla gösterilir, yanında tek bir
  satırla: "public_html sitenin herkese açık klasörüdür. Sitenin diğer
  klasörlerine (örneğin bir programın app klasörüne) SFTP ile ulaşılır."
- Bir yüklemeden önce şunu söyler: "Yükle düğmesi bir seferde tek dosya
  alır, en çok 10 MB. Daha büyük dosyalar, çok sayıda dosya ve açılacak
  arşivler SFTP ile yüklenir (Dosyalar → FTP, SFTP ve SSH)."
- **10 MB'tan büyük bir dosya** okunmadan ve gönderilmeden ekranda
  reddedilir: "Bu dosya Yükle düğmesinin aldığından büyük (10 MB), bu yüzden
  yüklenmedi. SFTP ile yükleyin (Dosyalar → FTP, SFTP ve SSH)." Panel de
  böyle bir dosyayı sunucudaki yardımcısına sormadan aynı biçimde reddeder
  (`FILE_TOO_LARGE`). Şimdiye kadar 10 MB'ı biraz aşan bir dosya genel bir
  sunucu hatasıyla, daha büyüğü ise dosyanın adıyla ilgili bir yanıtla
  bitiyordu.

### Bir programın Ortam değişkenleri penceresi

- Her değer için sıkışık tek bir satır: ad, değer, Gizli ve kaldır, geniş
  ekranda tek satırda, dar ekranda alt alta. Satırın çoğunu değer alır ve
  bir satır değiştiğinde yerinden kaymaz.
- **Birkaç tane yapıştır**, bir `.env` dosyasındaki gibi `AD=değer`
  satırlarını alır. Boş satırlar ve `#` ile başlayan satırlar atlanır,
  `export ` atılır ve bir değerin çevresindeki bir çift tırnak kaldırılır.
  Listede zaten olan bir ad değiştirilir, değeri zaten aynıysa
  değiştirilmez ve sonuç bunu ayrıca sayar; metnin anmadığı bir satır olduğu
  gibi kalır. Kullanılamayan bir satır, satır numarasıyla kutunun altında
  listelenir ve eklenmez; iki kez verilen bir ad için sonraki satır
  kullanılır.
- Yapıştırılan bir değer, adında PASSWORD, SECRET, TOKEN ya da KEY geçtiğinde
  ya da değer içinde kullanıcı ve parola olan bir adres olduğunda
  kendiliğinden Gizli işaretlenir; Kaydet'ten önce işaret kaldırılabilir.
- CelikPanel'in ya da korumalı alanın belirlediği, bu yüzden reddedilen
  adlar, böyle bir ad yazıldığı ya da yapıştırıldığı yerde listelenir.
  Kaydet'e basılana kadar hiçbir şey kaydedilmez.

### Az önce başlatılmış bir program "başlıyor" olarak görünür

Çalışan ama henüz dinlemeyen, systemd onu başlattıktan sonraki iki dakika
içinde okunan bir program sorun olarak değil, başlıyor olarak gösterilir
("Program başlıyor; CelikPanel yeniden bakıyor.") ve sekme, program
dinleyene ya da iki dakika geçene kadar 4 saniyede bir yeniden okur.
Ondan sonra "dinlemiyor" eskisi gibi geçerlidir. Okumak hiçbir şey
başlatmaz.

### Bir veritabanının dışarıdan bağlantıları neden okunamadıklarını söyler

Bir veritabanı kartının "Dışarıdan bağlantılar" bölümü okunamadığında
nedenini ve kimin ne yapacağını söyler: sunucu yanıt vermedi (CelikPanel
30 saniyede bir kendiliğinden yeniden dener), veritabanı bu hesapta
bulunamadı (sayfayı yeniden yükleyin; sürerse sağlayıcı ilgilenir) ya da
sunucu, adı söylenen bir hatayla yanıt verdi. En son okunan liste ekranda,
güncel olmayabilir diye işaretli kalır ve hiçbir değişiklik sunmaz. Bölüm
sayfa yeniden yüklenmeden kendiliğinden düzelir. Sunucunun yöneticisi için
panelin günlüğü veritabanını numarasıyla ve başarısız olan adımla anar.

### Henüz veritabanı tutmayan bir kümeyle PostgreSQL sayfası

Çalışan bir PostgreSQL kümesi sistemin kendi veritabanları dışında
veritabanı tutmadığı sürece PostgreSQL sayfası "CelikPanel PostgreSQL
kümelerini okuyamadı; bu yüzden hiçbiri gösterilmiyor." diyor ve hiçbir
kümeyi listelemiyordu. Artık veritabanı olmayan o küme de dahil her kümeyi
listeler.

### Sunucunun systemd'sinde BPF desteği olmadığında

Bunu söyleyen satır artık orada uygulanmayan iki kuralı (bir programın
yalnız kendi iç portunda dinlemesi ve bulut sağlayıcısının üst veri
adresinin engeli) adıyla anar, korumanın geri kalanının yürürlükte olduğunu
söyler ve kimin ne yapacağını söyler: sunucunun yöneticisi, o sunucuda
yüklenen programlar ve Python uygulamaları yayına alınmadan önce bu eksiği
Mağaza → Katalog yönetimi bölümünde kabul eder.

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

- **Güncellemeden önce bir şey yapmak gerekmez.**
- **Hangi sürümlerden.** alpha.158'deki bir sunucu her zamanki gibi
  güncellenir. Daha eski bir sürümdeki sunucu da doğrudan güncellenir;
  böyle bir güncellemenin oturumlara ne yaptığı
  [alpha.154 sürüm notlarının](RELEASE-NOTES-v0.1.0-alpha.154.tr.md)
  "Güncellemeden önce" bölümünde anlatılır.
- **Eski sözlere uyularak `public_html` içine konmuş bir programın
  dosyaları** olduğu yerde kalır: güncelleme hiçbir dosyayı taşımaz ya da
  silmez. Bir program yalnız `public_html`'in yanındaki `app/bin`
  (Python uygulaması için `app/src`) klasöründen çalışır ve `public_html`
  içindekileri ziyaretçiler indirebilir: programı SFTP ile Programlar
  sekmesinin gösterdiği klasöre koyun ve `public_html` içindeki kopyayı
  silin.

## Güncellemeden sonra ne beklenir

- **Kimsenin oturumu kapanmaz; hiçbir site, web sunucusu, PHP hizmeti,
  veritabanı, FTP ya da SSH hizmeti veya program yeniden başlatılmaz ya da
  değiştirilmez.** Güncelleme, her güncellemede olduğu gibi paneli ve
  sunucudaki yardımcısını yeniden başlatır. Bu sürüm web sunucusunun,
  PHP'nin, FTP'nin, SSH'nin, veritabanlarının ya da sitelerin korumasının
  hiçbir dosyasını yazmaz; hiçbir hesabı, parolayı, erişimi ya da programı
  değiştirmez. **Posta:** panelin her başlangıcında, dolayısıyla her
  güncellemede, panel posta sunucusunun ayarlarını denetler ve Postfix'e
  ayarlarını yeniden okutur; CelikPanel'in Dovecot ayarları gerektirdiğinde
  Dovecot'a da. İkisi de yeniden başlatılmaz, yeniden yüklenir: çalışmaya
  devam eder ve tuttuğu bağlantıları korur.
- **Barındırılan bir sitenin ziyaretçisinin fark ettiği: hiçbir şey.**
- **Ekranlar hemen değişir:** kutular, sözler ve Ortam değişkenleri
  penceresi bir sonraki sayfa yüklemesinde oradadır. Biri kaydedene kadar
  bir sitenin erişimiyle ilgili hiçbir şey değişmez.
- **Bir programın durum okuması** aynı okumada systemd'ye programın ne
  zamandan beri çalıştığını da sorar; yine yalnız okur.

## Bu sürüm neyi değiştirmez

- **Hiçbir koruma ve hiçbir yetki değişmez.** Kimin neyi görebildiği,
  açabildiği ya da değiştirebildiği alpha.158'deki gibidir; yalnız
  ekranların söyledikleri değişir ve sunucudaki yollar ile hizmet adları
  artık yalnız yöneticiye gösterilir.
- **Çalışırken kod derleyen bir program** bu sürümde bir programın koruması
  içinde yine `--jitless` ister ya da bir Node.js sitesi olarak çalışır.
- **Dosya yöneticisi** bir yüklemede yine en çok 10 MB'lık tek dosya alır ve
  hiçbir arşivi açmaz; daha büyük dosyalar, çok sayıda dosya ve arşivler
  SFTP ile yüklenir.
- **Postanın bağlantı ayarları** eskisi gibi gösterilir.
- **alpha.158 notlarının "Bu sürüm neye karşı korumaz" bölümündeki maddeler
  olduğu gibi kalır**
  ([alpha.158 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.158.tr.md)).

## alpha.158'e dönmek

- **Başarısız olan bir güncelleme kendiliğinden alpha.158'e döner.** O
  zaman bu sürümden geride hiçbir şey kalmaz.
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel bir dönüş yolu
  sunmaz; sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi
  reddeder.
- **alpha.158'i elle geri getirmeyin.** Getirilirse:
  - eski ekranlar geri gelir: kutusuz erişim bölümü, Programlar
    sekmesinin Dosyalar bölümünü gösteren eski sözleri, dosya yöneticisinin
    "~" işareti, eski Ortam değişkenleri penceresi, bir programın ilk
    saniyelerinde "dinlemiyor" yazısı ve dışarıdan bağlantıların tek
    cümlesi;
  - çalışan bir küme veritabanı tutmadığı sürece PostgreSQL sayfası yine
    kümelerin okunamadığını söyler ve 10 MB'ı biraz aşan bir dosya yine
    genel bir sunucu hatasıyla biter;
  - hiçbir veri işin içinde değildir: bu sürüm yeni hiçbir şey saklamaz;
  - başka hiçbir şey değişmez.
- **Güncellemenin kendisi sırasında,** panel ile yardımcısından biri yeni,
  öteki henüz eskiyken, her biri ötekinin yanıtlarını okur: eski panel yeni
  yardımcının eklediğini bir kenara bırakır, yeni panel de eski
  yardımcıdan gelen bir programı eskisi gibi, "başlıyor" olmadan okur.
- **CelikPanel kaldırılırsa** siteler, programlar ve FTP, SFTP ve SSH
  erişimi olduğu gibi kalır.

## Bilinen sınırlar

- **"Başlıyor" en çok iki dakika sürer,** systemd programı başlattıktan
  sonra; dinlemesi daha uzun süren bir program ondan sonra eskisi gibi
  "dinlemiyor" olarak okunur. Başlat ve Yeniden başlat, sunucu isteği
  aldığında yine hemen döner; gerisini "başlıyor" satırı ve yeni okumaları
  gösterir.
- **FTP satırı sunucunun durumuna bağlıdır.** Sunucunun durumu okunmadığı
  sürece kutu FTP satırı göstermez ve programın adımları yalnız
  SFTP'nindir.
- **alpha.158'in bilinen sınırları,** bu sürümün dokunmadığı yerlerde
  olduğu gibi kalır: bir sitenin hesabı ile aynı adlı bir PostgreSQL
  kullanıcısından oluşan var olan bir eşleşme; bir veritabanını başka bir
  PostgreSQL kümesine taşımak, bunu sunucunun yöneticisi sunucuda yapar;
  çalışmayan ve rol tablosu yeniden yazılmış bir küme; hesap düzeyinde bir
  kullanıcı oluşturulurken takılan yerel bir PostgreSQL; sunucunun kendi
  adresi ya da adıyla elle kaydedilmiş yerel bir PostgreSQL; bir site
  oluşturulurken panelin yardımcısını beklemeyi bırakması; son saatlik
  okumadan gelen Şu anki sorunlar satırları; ve onun listelediği alpha.157
  bilinen sınırları
  ([alpha.158 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.158.tr.md)). Onun
  veritabanı tutmayan bir kümeyle PostgreSQL sayfası maddesini bu sürüm
  kapatır.

## Laboratuvarda denenenler

Laboratuvar denetimi bitti: iki deneme sunucusunda, bir Debian 13 (FTP,
PostgreSQL 17 ve systemd'de BPF desteğiyle) ve bir Ubuntu 24.04 sunucusunda
(FTP, PostgreSQL ve BPF desteği olmadan), 5 Aralık 2026'da yaklaşık 18:10
ile 19:25 UTC arasında tek tur. İki sunucu da alpha.158'den bu sürümün bir
derlemesine panelin kendi güncelleme sayfasından güncellendi; her birinde
bir yönetici, bir bayi ve bir müşteri giriş yapmıştı. Aşağıdaki sayılar
ölçülenlerdir.

- **Güncellemeye** 18:15:28 ve 18:15:44 UTC'de basıldı; yeni panel 18:17:12
  ve 18:17:54'te yanıt verdi. Her güncelleme sayfası sonuna kendiliğinden,
  giriş formu göstermeden ulaştı ve kimsenin oturumu kapanmadı. Web
  sunucusu, veritabanları, PHP ve yüklenen programlar süreçlerini ve
  başlama zamanlarını korudu. Dışarıdan bir okuyucu her sunucunun
  barındırılan bir sitesini yaklaşık saniyede bir sordu ve güncelleme
  boyunca her birinden 3320 yanıtın 3320'sini aldı.
- **Bağlantı bilgileri.** Kutu, erişim kapalıyken ve açıkken, bir müşteri,
  bir bayi ve yönetici için, İngilizce ve Türkçe, anlatıldığı gibi okundu
  ve içinde hiçbir parola değeri yoktu. Yalnız kutudaki değerlerle açılan
  gerçek bir SFTP oturumu başlangıç klasöründe başladı, orada
  `public_html` klasörünü buldu ve sözlerin dediği gibi `/` reddedildi.
  FTP'nin kurulu olduğu yerde şifreli FTP (FTP over TLS) kutudaki sunucu ve
  hesabın parolasıyla girdi; kurulu olmadığı yerde satır bunu söyledi ve
  SFTP'yi önerdi.
- **Veritabanları.** Bir MariaDB ve bir PostgreSQL veritabanına kartlarındaki
  değerlerle ulaşıldı: yönetici tarafından kartın anlattığı SSH tüneliyle;
  müşterinin MariaDB veritabanına ayrıca kartın adını verdiği web aracıyla.
- **Bir program.** Bir program SFTP ile Programlar sekmesinin gösterdiği
  klasöre yüklendi, oluşturuldu ve yayına alındı; sitesi yanıt verdi. Ortam
  değişkenleri penceresinde üç değer elle yazıldı ve on üç satır
  yapıştırıldı; kullanılamayan satırlar nedenleriyle listelendi; Kaydet'ten
  sonra sunucunun sakladığı, girilenle ad ad aynıydı ve gizli değerler bir
  daha gösterilmedi.
- **Başlıyor.** 20 saniye sonra dinleyen bir program önce başlıyor, sonra
  çalışıyor olarak, sayfa yeniden yüklenmeden okundu. Hiç dinlemeyen bir
  program başlıyor olarak, yaklaşık iki dakika sonra da "dinlemiyor" olarak
  okundu. Sekme açıkken programın başlama zamanı değişmedi: okumak hiçbir
  şey başlatmadı.
- **Dosya yöneticisi.** 11 MB'lık bir dosya ekranda reddedildi ve hiçbir şey
  gönderilmedi; aynı dosya doğrudan panele gönderildiğinde 413
  (`FILE_TOO_LARGE`) yanıtı geldi; 9 MB'lık bir dosya eksiksiz yüklendi.
- **Öteki noktalar.** PostgreSQL sayfası bir kullanıcının hiçbir
  veritabanını tutmayan bir kümeyi ana kümenin yanında listeledi. Başka bir
  müşterinin veritabanını numarasıyla isteyen bir müşteriye "bulunamadı"
  yanıtı verildi ve panelin günlüğünde numarayı anan tek bir satır kaldı.
  BPF desteği olmayan sunucu, uygulanmayan iki kuralı ve kimin ne yapacağını
  söyleyen satırı gösterdi.
- **Geri dönmek.** Bu sürümün kusurlu bir derlemesi kendiliğinden
  alpha.158'e döndü: panel düğmeye basıldıktan yaklaşık 1 dakika 48 saniye
  sonra, önceki dosyalarla, yeniden alpha.158 ile çalıştı ve güncelleme
  sayfası sürümün denendiğini ve geri alındığını söyledi.
- **Laboratuvarda denenmeyenler:** bir müşterinin PostgreSQL veritabanı için
  web aracı (PostgreSQL değerleri tünelle denendi); PostgreSQL'i olmayan
  Ubuntu sunucusunda boş bir kümeyle PostgreSQL sayfası.

Bu sürümün son düzeltmelerinden sonra aynı gün aynı iki sunucuda ikinci bir
bakış yapıldı: ikisi de düzeltilmiş derlemeye panelin kendi güncelleme
sayfasından güncellendi (düğmeye 20:19:46 ve 20:20:03 UTC'de basıldı; yeni
panel 20:21:11 ve 20:21:43'te yanıt verdi). Her güncelleme sayfası sonuna
kendiliğinden ulaştı, kimsenin oturumu kapanmadı, web sunucusu,
veritabanları, PHP ve yüklenen programlar süreçlerini ve başlama
zamanlarını korudu ve her sunucunun barındırılan bir sitesi dışarıdaki bir
okuyucuya güncelleme boyunca 1001 yanıtın 1001'ini verdi. Ortam
değişkenleri penceresine İngilizce ve Türkçe, masaüstü ve telefon
genişliğinde yeniden bakıldı: 21 karakterlik bir ad ve 30 karakterlik bir
adres tam göründü, bir satır değiştiğinde içinde hiçbir şey kaymadı,
telefonda ad ve değer kutuları aynı genişlikteydi, kaydetmeden çıkmak
saklananı korudu ve aynı on üç satır yeniden yapıştırıldığında "0 eklendi,
2 değiştirildi, 6 zaten aynıydı" yazdı. Düzeltilen cümleler ekranlarda
görüldü: "Sonra:" satırı, yükleme adımlarının başlığının bir kez yazılması,
değişiklik listesinde yeni parolanın anılması ve erişim kapatılırken FTP
cümlesi. Yukarıdaki öteki denemeler yeniden yapılmadı.

## Kanıt

Şema değişikliği yok: `internal/db/migrations/` altında hiçbir dosya
değişmez; düzen 81'de kalır. Yeni ayar satırı yok. Panelin bir yanıtının
biçimi değişir: PostgreSQL kümeleri görünümü boş bir listeyi `null` yerine
`[]` olarak yazar. Yardımcının bir programla ilgili yanıtına tek bir alan
eklenir: programın ne kadar süredir çalıştığı. Tek bir ret kodu yenidir
(`FILE_TOO_LARGE`, 413). Sayfanın ilk yükleme yolu: 361 KiB tavanının
357,83 KiB'ı, sıkıştırılmış olarak 112 KiB tavanının 111,06 KiB'ı. Kendi
bütçesi olan yeni bir ekran parçası, hiçbir tavan yükseltilmedi: bağlantı
bilgileri (6 KiB'ın İngilizce 4,04 KiB'ı, Türkçe 4,35 KiB'ı).

Bölümlere göre testler:

- Bir sitenin FTP, SFTP ve SSH bölümündeki ve bir veritabanının kartındaki
  kutu: `web/tests/clear-connection-details.test.mjs`,
  `web/tests/file-access-review-alpha159.test.mjs`,
  `web/tests/file-access-admin-guidance-alpha127.test.mjs`,
  `web/tests/file-access-ssh-tools-alpha118.test.mjs`.
- Programlar sekmesinin ve dosya yöneticisinin sözleri, yalnız yöneticiye
  gösterilen yollar: `web/tests/programs-plain-words.test.mjs`,
  `web/tests/programs-admin-paths.test.mjs`.
- Sunucunun bir programın dosyalarıyla ilgili iletileri:
  `TestEntryCheckWordsSaySFTPNotTheFileManager`,
  `TestAgentEntryCheckFilesDoNotSendPeopleToTheFileManager`.
- Yükle düğmesi için fazla büyük bir dosya:
  `TestFileManagerUploadTooLargeSaysTheLimitAndSFTP`,
  `web/tests/file-upload-too-large.test.mjs`.
- Ortam değişkenleri penceresi ve başlayan bir program:
  `web/tests/runtime-env-paste.test.mjs`,
  `web/tests/programs-after-lab-alpha159.test.mjs`,
  `web/tests/runtime-apps-alpha119.test.mjs`,
  `TestRuntimeAppStatusSaysHowLongTheProgramHasBeenUp`,
  `TestRuntimeAppStartingWithinTheStartWaitIsNotAProblem`,
  `TestRuntimeViewSaysStartingAndTheReadStartsNothing`.
- Dışarıdan bağlantılar: `web/tests/db-remote-unread.test.mjs`,
  `TestDatabaseRemoteViewNotFoundLeavesOneNumberedLogLine`,
  `TestDatabaseRemoteViewServerErrorNamesTheDatabaseAndTheStep`.
- Boş bir kümeyle PostgreSQL sayfası:
  `TestPGClustersEmptyListsAreWrittenAsListsNotNull`,
  `web/tests/pg-clusters-empty-lists.test.mjs`.
