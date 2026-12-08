# v0.1.0-alpha.161

[English](RELEASE-NOTES-v0.1.0-alpha.161.md)

> **Yayımlandı**, 6 Aralık 2026 (UTC): sürüm commit'i `1f10dea94`, GitHub ön sürümü 19:28:13Z, indirme portalı yaklaşık 19:32Z (dış denetim 27/27).

**Arch Linux için bir güvenlik sürümü: CelikPanel'in orada kurduğu
PostgreSQL artık yerel girişleri denetliyor.** Arch Linux'ta PostgreSQL'in
kendi ilk kurulum adımı yerel girişleri denetimsiz kabul eden kurallar
yazıyordu ve CelikPanel onları olduğu gibi bırakıyordu. Bu sürüm o
kuralları bir kez, kendiliğinden, Debian ve Ubuntu'nun bir kümeye verdiği
kurallara çevirir: yerel soketten yönetici rolü yalnız kendi sistem
hesabıyla, diğer her veritabanı kullanıcısı parolasıyla girer. Arch
Linux'taki MariaDB ilk kurulumun örnek hesaplarını artık tutmaz. Debian ve
Ubuntu sunucuları hiçbir zaman bu durumda olmadı ve onlarda hiçbir şey
değişmez. Mağaza, Katalog yönetimi ve Programlar sekmesi her şeyi bir kez,
düz sözlerle söyler ve kendiliğinden güncellenir; Programlar'daki her işlem
panelin ilerleme penceresinde çalışır. **Arch Linux artık deneyseldir**:
sürüm adayları Debian ve Ubuntu'da denenir. Panelin veritabanı düzeni
değişmez (şema 82 kalır).
**Kurulu panelleri yalnız sahibi, panelin kendi güncelleme ekranından
günceller.**

## alpha.160'tan güncelleme

1. Her zamanki gibi panelin kendi güncelleme ekranından güncelleyin.
2. **Panelin veritabanı düzeni değişmez** (şema 82 kalır). Yeni panel
   açılmadan başarısız olan bir güncelleme kendiliğinden alpha.160'a döner.
   Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.160'a dönmek"
   bölümüne bakın.
3. **Debian ve Ubuntu'da güncellemeden önce bir şey yapmak gerekmez.**
   Kimsenin oturumu kapanmaz. Güncelleme hiçbir siteyi, web sunucusunu, PHP
   hizmetini, veritabanını ya da programı yeniden başlatmaz ya da
   değiştirmez.
4. **PostgreSQL'li bir Arch Linux sunucusunda önce "Güncellemeden önce"
   bölümünü okuyun.** Güncellemeden yaklaşık üç dakika sonra, PostgreSQL'e
   parolasız giren yerel işler ve programlar kendi kullanıcılarının
   parolasını ister.

## Bu sürüm ne getirir

### Arch Linux'ta PostgreSQL yerel girişleri denetler

Bu yalnız, PostgreSQL'i hâlâ PostgreSQL'in ilk kurulum adımının yazdığı
kuralları değiştirilmeden taşıyan bir Arch Linux sunucusunu ilgilendirir.

- **CelikPanel'in Arch Linux'ta oluşturduğu yeni bir PostgreSQL kümesi**,
  Debian ve Ubuntu'nun bir kümeye verdiği gibi yerel sokette `peer`,
  geri döngü satırlarında `scram-sha-256` ile oluşturulur.
- **Kuralları hâlâ tam olarak ilk kurulumunkiler olan mevcut bir küme**,
  yeni panel açıldıktan yaklaşık üç dakika sonra, sunucu sakinken bir kez,
  kendiliğinden değiştirilir. CelikPanel ilk kurulumun `local all all`
  kuralının önüne bir satır ekler: `local all postgres peer`; `local all
  all` ve geri döngü `host` satırları `scram-sha-256` alır (bir veritabanı
  kullanıcısı eski bir parola biçimini taşıdığı sürece `md5`); yerel
  çoğaltma `peer` alır. Öteki her satır olduğu gibi kalır. Önceki dosya
  yanında `pg_hba.conf.celikpanel-backup-<zaman>` adıyla saklanır.
  PostgreSQL'e önce yeni dosyayı kabul edip etmediği sorulur, sonra
  yeniden yüklenir, yeniden başlatılmaz: açık bağlantılar kesilmez.
- **Sunucu sahibinin gördüğü**, Bileşenler'deki PostgreSQL sayfasının en
  üstünde:
  - değişiklikten önce: "Bu PostgreSQL’e yerel girişler henüz
    denetlenmiyor (…). CelikPanel değişikliği kendiliğinden yapar; sonra
    yerel soketten yöneticisi yalnız kendi sistem hesabıyla, diğer her
    veritabanı kullanıcısı parolasıyla girer.";
  - sonra: "{zaman} tarihinden beri bu PostgreSQL’e yerel girişler parola
    istiyor: yerel soketten yöneticisi postgres yalnız postgres sistem
    hesabıyla (sudo -u postgres psql), diğer her veritabanı kullanıcısı
    parolasıyla girer. Sunucunun yöneticisi postgres olarak giren işi o
    sistem hesabıyla çalıştırır, parolasız giren başka iş ya da programa
    kullanıcısının parolasını verir." Etkinlik kaydında değişiklik için
    aynı sözlerle bir satır vardır.
- **Yalnız yerel soketten parolasız giren programlar görüldüyse**
  (yöneticiden başka bir veritabanı kullanıcısıyla), değişiklik
  kendiliğinden yapılmaz. Sayfa o kullanıcıları ve ilk görüldükleri günü
  adlandırır, her programın kendi kullanıcısının parolasına sahip olduğunu
  kontrol etmeyi söyler ve **"Değişikliği şimdi yap"** düğmesini sunar.
  Düğmeye basılınca açık bağlantılar kesilmez. CelikPanel o programları
  hatırladığı sürece bu değişikliği sonradan kendiliğinden yapmaz.
- **Değişiklik şu durumlarda da bekler:** bir veritabanı kullanıcısı
  parolasız ya da süresi dolmuş bir parolayla girebiliyorsa, CelikPanel'in
  bu PostgreSQL için tuttuğu kayıtlardan birinin parolası PostgreSQL'in
  tuttuğuyla aynı değilse, böyle bir kayıt yerel soketten yönetici olarak
  giriyorsa ya da CelikPanel orada önce kendi hesabını açamadıysa. Her
  satır kullanıcıları ya da kayıtları ve tek eylemi adlandırır, ardından
  **Tekrar dene** gelir.
- **Yerel girişleri hâlâ denetimsiz kabul eden başka kurallı bir dosya**,
  değişiklikten sonra geri konmuş ilk kurulum kuralları ve yönetici rolünün
  adı `postgres` olmayan bir küme sunucunun yöneticisine bırakılır. Sayfa
  bunu söyler ve aynı sayfadaki Erişim kuralları düzenleyicisinin kabul
  ettiği tek bir yol verir: "Bu sayfadaki Erişim kuralları’nda en üste
  “local all postgres peer” satırını koyun, her “trust” satırına bir parola
  yöntemi (“scram-sha-256”, veritabanı kullanıcılarında hâlâ eski parolalar
  varken “md5”) verin ve kaydedin; bu uyarı o zaman kalkar."
- **Debian ve Ubuntu'da** bu adım hiçbir şey yapmaz: Arch Linux'un paket
  ailesi dışındaki her sistemde hiçbir şey okumadan döner ve panel orada
  bunun için hiçbir hesap açmaz.

### Arch Linux'ta MariaDB'nin ilk kurulum hesapları

- **Arch Linux'ta yeni bir MariaDB** örnek veritabanı ve örnek hesaplar
  olmadan kurulur.
- **Arch Linux'ta mevcut bir MariaDB**, ilk kurulum adımının yazdığı gibi
  duruyorlarsa, adı olmayan ilk kurulum örnek hesaplarını (`localhost`
  üzerinde ve sunucunun kendi ana bilgisayar adı üzerinde) ve `test`
  veritabanları üzerindeki açık yetkileri kaybeder. Hiçbir veritabanı
  silinmez, başka hiçbir hesaba dokunulmaz. MariaDB'nin yetki tabloları
  yeniden yüklenir; MariaDB yeniden başlatılmaz. Bir etkinlik satırı neyin
  kaldırıldığını söyler; örnek veritabanlarında tablo varsa onları
  adlandırır ve kullanıcılarının artık kendilerine ait bir yetkiye ihtiyaç
  duyduğunu söyler.

### Mağaza, Katalog yönetimi ve Programlar doğru olanı söyler

Değişen sözler, sözlerin durduğu yer ve bir ekranın ne zaman yeniden
okuduğudur. Sunucuda kabul edilen, kaydedilen ya da sunulan hiçbir şey
değişmez.

- **Güncellemeden hemen sonra Mağaza.** Yöneticinin Mağazası bu sunucunun
  bileşenlerini kendisi denetler. Denetim sürerken kartların üstünde tek
  bir satır durur ve bir şey yapmanız gerekmediğini söyler; denetim bitince
  kartlar kendiliğinden dolar. Durumu bilinmeyen bir kart yalnız bunu söyler
  ve artık "Bu sunucuda desteklenmiyor" demez. Denetim bitemezse aynı satır
  nedenini söyler ve "Yeniden denetle" sunar. Bir bayinin Mağazası denetim
  başlatmaz; durum bilinmezken, sayfa görünür oldukça her 20 saniyede bir
  yeniden okur.
- **Katalog yönetimi.** Eksik koruma uyarısı her türün bölümünde değil,
  sayfanın en üstünde bir kez durur. Durum bir kod yerine "eksik koruma
  kabul edilerek sunuldu" der. Python satırı bütünüyle arayüzün dilindedir;
  "Python kur" yalnız kurmanın çözüm olduğu yerde durur. Bir türün
  yeniden sunulması gerektiğini söyleyen uyarı türünü adlandırır.
- **Programlar sekmesi.** Yöneticinin yeniden izin vermesi gereken bir tür
  için uyarı nedenini, yerini (Mağaza → Katalog yönetimi → tür) ve düğmeyi
  ("Müşterilere sun") söyler. Yönetici yanında "Katalog yönetimini aç"
  düğmesini görür. Türe yeniden izin verilince uyarı kendiliğinden kalkar
  ve Yayına al açılır: böyle bir uyarı gösterirken sekme her 20 saniyede bir
  yeniden okur. Sunucuda izin verilmeyen bir tür için Kaydet'in yanıtı
  türü arayüzün dilinde adlandırır, yalnız yöneticinin izin verebileceğini
  söyler ve "Planıma bak" göstermez.
- **Programlar'daki her işlem ilerleme penceresinde.** Yayına al, Yeniden
  yayına al, Başlat, Durdur, Yeniden başlat ve Kaldır, panelin kilitli ilerleme
  penceresinde sunucunun adımları ve geçen süreyle çalışır; "Tamamlandı"
  ile ya da neden, kimin işlem yapacağı ve sonraki adımla biter. Kaldır
  önce yine kendi sorusunu sorar. Hızlı ikinci bir basış başka bir şey
  göndermez.
- **Bir hata bir kez söylenir**, tek kutuda, arayüzün dilinde: Türkçe
  ekranda bizim İngilizce cümlemiz durmaz. Sitenin ziyaretçilerinin şimdi
  ne aldığını söyler: örneğin programı sağlık yoluna hatayla yanıt veren
  bir yeniden yayına almadan sonra ziyaretçiler, çalışan bir sürüm yayına
  alınana kadar programın kendi yanıtını alır. Sistemin kendi hata metni, etiketiyle,
  yalnız yöneticiye gösterilir.

### Arch Linux deneyseldir

CelikPanel bugünkü hâliyle Arch Linux'ta kurulur ve çalışır, ama sürüm
adayları yalnız Debian ve Ubuntu'da denenir ve sürekli güncellemeler
çalışanı değiştirebilir. Sistemler sayfası bunu söyler
([celikpanel.net/tr/sistemler.html](https://celikpanel.net/tr/sistemler.html));
Arch Linux'taki kurulum aracı ve panelin sistem açıklaması da söyler.

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

- **Debian ve Ubuntu: güncellemeden önce bir şey yapmak gerekmez.**
- **Hangi sürümlerden.** alpha.160'taki bir sunucu her zamanki gibi
  güncellenir. Daha eski bir sürümdeki sunucu da doğrudan güncellenir; böyle
  bir güncellemenin oturum açmalarla ne yaptığı
  [alpha.154 sürüm notlarının](RELEASE-NOTES-v0.1.0-alpha.154.tr.md)
  "Güncellemeden önce" bölümünde, programlar ve Python uygulamalarıyla ne
  yaptığı [alpha.160 sürüm notlarının](RELEASE-NOTES-v0.1.0-alpha.160.tr.md)
  "Güncellemeden sonra ne beklenir" bölümünde anlatılır.

**PostgreSQL'li Arch Linux: güncellemeden sonra PostgreSQL'e parolasız
giren yerel işler ve programlar parolayı ister.** CelikPanel'in baktığı
anda böyle bir program bağlı değilse değişiklik güncellemeden yaklaşık üç
dakika sonra kendiliğinden yapılır ve kimseye sorulmaz. Yalnız ara sıra
çalışan bir iş görülmez. Bu sırayla:

1. **Güncellemeden önce**, bu sunucuda PostgreSQL'e parolasız gireni
   bulun: zamanlanmış işler (root'un ve sitelerin), betikler, CelikPanel
   dışında alınan yedekler ve parolası boş site ayarları.
2. **Her birine kendi veritabanı kullanıcısının parolasını verin**
   (ayarlarında ya da çalıştığı sistem hesabının bir `.pgpass` dosyasında).
   `postgres` olarak giren bir iş bunun yerine `postgres` sistem hesabıyla
   çalışır (`sudo -u postgres …`; örneğin root'un `psql -U postgres` ya da
   `pg_dump -U postgres` işi).
3. **Güncellemeden sonra** Bileşenler'deki PostgreSQL sayfasını açın.
   "Henüz denetlenmiyor": değişiklik dakikalar içinde gelir. "Değişikliği
   şimdi yap" ile programların adları: adı geçen her programın parolasına
   sahip olduğunu kontrol edin, sonra düğmeye basın. "… tarihinden beri":
   değişiklik yapılmıştır.
4. **Bir iş sonradan durursa**, sayfa ve etkinlik kaydı ne zamandan beri
   olduğunu söyler; ona kendi kullanıcısının parolasını verin ya da
   `postgres` olarak giriyorsa `postgres` sistem hesabıyla çalıştırın.

CelikPanel'in PostgreSQL'le kendisinin yaptığı işler (sitelerin
veritabanları ve kullanıcıları, parola değişiklikleri, yedekleme ve geri
yükleme, uzaktan erişim) değişiklikten sonra çalışmayı sürdürür.

## Güncellemeden sonra ne beklenir

- **Kimsenin oturumu kapanmaz.** Güncelleme, her güncellemede olduğu gibi
  paneli ve sunucudaki yardımcısını yeniden başlatır.
- **Debian ve Ubuntu'da hiçbir site, web sunucusu, PHP hizmeti, veritabanı,
  FTP ya da SSH hizmeti veya program yeniden başlatılmaz ya da
  değiştirilmez.** **Posta:** panelin her açılışında, dolayısıyla her
  güncellemede, panel posta sunucusunun ayarlarını denetler ve Postfix'e
  onları yeniden okutur; CelikPanel'in Dovecot ayarları gerektiriyorsa
  Dovecot'a da. İkisi de yeniden yüklenir, yeniden başlatılmaz.
- **Arch Linux'ta**, yeni panel açıldıktan yaklaşık üç dakika sonra ve
  yalnız sunucu sakinken: PostgreSQL'in kural dosyası bir kez değiştirilir
  ve PostgreSQL onu yeniden yükler (yeniden başlatma değildir; açık
  bağlantılar kesilmez); MariaDB'nin ilk kurulum hesapları kaldırılır ve
  yetki tabloları yeniden yüklenir (yeniden başlatma değildir). Güncelleme
  ya da başka bir hizmet değişikliği hâlâ sürüyorsa adım bekler ve beş
  dakika arayla en çok on iki kez yeniden dener; hâlâ bekleyen saatlik
  turda yeniden denenir. Adım, güncelleme hâlâ geri dönebilecekken asla
  çalışmaz.
- **Barındırılan bir sitenin ziyaretçisinin fark ettiği:** Debian ve
  Ubuntu'da hiçbir şey. Arch Linux'ta, kodu PostgreSQL'e CelikPanel'in
  sitelerinin yaptığı gibi kendi kullanıcısının parolasıyla giren bir site
  için hiçbir şey; kodu PostgreSQL'e parolasız giren bir site ise parolası
  verilene kadar değişiklikten itibaren veritabanına ulaşamaz.
- **Tekliflerin yeniden sunulması gerekmez.** Yüklenen programların ve
  Python uygulamalarının risk özeti bu sürümde değişmez; alpha.160'ta
  yapılan teklifler açık kalır ve bu sürüm yüzünden kimsenin programları
  ya da Python uygulamalarını yeniden sunması gerekmez.
- **Ekranlar hemen değişir:** PostgreSQL sayfasının satırı, Mağaza, Katalog
  yönetimi, Programlar sekmesi, sistemler sözleri ve kurulum sihirbazının
  sözleri bir sonraki sayfa yüklemesinde oradadır.

## Bu sürüm neyi değiştirmez

- **Başka hiçbir koruma ve hiçbir hak değişmez.** Kimin neyi görebileceği,
  açabileceği ya da değiştirebileceği alpha.160'taki gibidir.
- **Debian ve Ubuntu sunucuları** PostgreSQL'lerini ve MariaDB'lerini
  oldukları gibi korur.
- **Programların, Python uygulamalarının ve Node.js sitelerinin sunucuda
  yaptıkları** alpha.160'taki gibidir; yalnız Programlar sekmesinin
  işlemlerini ve hatalarını nasıl gösterdiği değişir.
- **Arch Linux'taki bir sunucu sahibinin bilmesi gereken iki şey**, olduğu
  gibi:
  - yerel soketten yöneticininkinden başka bir programın bağlı görülmediği
    yerde değişiklik güncellemeden sonraki ilk denemede kendiliğinden
    yapılır; kimseye sorulmaz;
  - sonrasında PostgreSQL'in yönetici rolüyle başka bir sistem hesabından
    giren bir iş (örneğin root'un kendi `psql -U postgres` işi) Debian ve
    Ubuntu'daki gibi reddedilir: böyle işler `postgres` sistem hesabıyla
    çalışır.
- **alpha.160 notlarının "Bu sürüm neyi değiştirmez" altındaki maddeleri
  olduğu gibi kalır.**

## alpha.160'a dönmek

- **Başarısız olan bir güncelleme**, yeni panel açılmadan **kendiliğinden
  alpha.160'a döner.** PostgreSQL kurallarındaki değişiklik o zamana kadar
  yapılmamıştır: yeni panel açıldıktan sonra üç dakika bekler ve
  güncelleme kilidini tuttuğu sürece asla çalışmaz.
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel geri dönüş yolu
  sunmaz ve sürümün `rollback.sh` dosyası tamamlanmış bir güncellemeyi
  reddeder.
- **Arch Linux'ta değişiklik geri dönmekle geri alınmaz.** alpha.160 böyle
  bir sunucuda yeniden çalışsaydı PostgreSQL'in kural dosyası bu sürümün
  yazdığı gibi kalırdı ve önceki dosya yanında
  `pg_hba.conf.celikpanel-backup-<zaman>` olarak dururdu. alpha.160
  CelikPanel'in değişiklik kaydını ne okur ne değiştirir. CelikPanel'in
  kendi giriş yolu (yerel soketten `postgres` sistem hesabı) çalışmayı
  sürdürür; alpha.160 bir kaydın parolasıyla giremezse yönetici PostgreSQL
  sayfasında CelikPanel'in hesabına yeni bir parola verir.
- **Önceki kuralları isteyen sunucu sahibi**, saklanan dosyayı
  `pg_hba.conf` üzerine geri kopyalar ve PostgreSQL'e yeniden yükletir ya
  da PostgreSQL sayfasındaki Erişim kuralları'nı düzenler. CelikPanel
  dosyayı onun koyduğu gibi bırakır, bu sürüm yeniden kurulduktan sonra da;
  önceki kurallar geri geldiğinde sayfa yerel girişlerin yeniden denetimsiz
  olduğunu söyler. Saklanan dosya, CelikPanel'in dosyanın yanında tuttuğu
  son on kopyadan biridir: o dosyanın CelikPanel üzerinden on sonraki
  değişikliği onu kaldırır.
- **MariaDB'nin kaldırılan ilk kurulum hesapları** geri dönmekle geri
  konmaz.

## Bilinen sınırlar

- **Şu anki sorunlar, PostgreSQL giriş durumlarını listelemez.** Bir
  kişiyi bekleyen durumlar (soketten görülen programlar, parolasız
  kullanıcılar, bir kaydın parolası, açılamamış CelikPanel hesabı, sahibin
  dosyası, sahibin geri alması) PostgreSQL sayfasında ve etkinlik kaydında
  durur.
- **Türkçe Etkinlik sayfasında** bu etkinlik satırlarının ayrıntı satırı
  İngilizcedir.
- **Soketten görülen programlar yeniden başlatmalar boyunca yalnız
  CelikPanel'in değişiklik kaydında hatırlanır.** O kayıt kenara alınır ve
  yardımcı bir sonraki otomatik denemeden önce yeniden başlatılırsa o
  deneme değişikliği yapabilir.
- **İlk görülmeden sonra başka programlar da görülürse** sayfa onları
  adlandırır, ama etkinlik kaydı yalnız ilk görülenleri adlandırır. Sayfa
  üç ad ve kaç tane daha olduğunu gösterir; en çok 32 ad saklanır.
- **Eski parolalar varken seçilen `md5`**, sonradan `scram-sha-256`'ya
  sıkılaştırılmaz.
- **CelikPanel'in veritabanı kullanıcıları için sakladığı parolalar** (geri
  yükleme onları 127.0.0.1 üzerinden kullanır) değişiklikten önce
  karşılaştırılmaz; PostgreSQL'in tutmadığı saklı bir parola sonradan geri
  yüklemenin kendi sözleriyle reddedilir.
- **Sunucusu bir soket klasörü olarak yazılmış bir kayıt** değişiklikten
  önce denetlenmez.
- **PostgreSQL'in özetlemeden önce dönüştürdüğü, ASCII dışı karakterler
  taşıyan bir kayıt parolası** eşleşmiyor diye adlandırılır.
- **Bir dosya değiştirildikten hemen sonra**, PostgreSQL onu okuduğunu
  doğrulayana kadar sayfa "henüz denetlenmiyor" diyebilir; saatlik tur bunu
  bitirir.
- **Panel ve yardımcısı farklı sürümlerdeyken** (bir güncelleme sırasında)
  sayfa yerel giriş satırı göstermez.
- **Değişiklik için CelikPanel'in kendi hesabı açılırken çıkan bir panel
  veritabanı hatası** "kendi hesabını açamadı" olarak, Tekrar dene ile
  gösterilir; satırın söylediği gibi hesabı PostgreSQL sayfasında açmak
  bunu çözer.
- **Değişiklik için açılan bir hesabın etkinlik satırı**, panel açılışla
  satır arasında durursa eksik kalır.
- **Kuralların her uzaktan erişim değişikliği** dosyanın yanında, eskisi
  gibi, bir kopya daha bırakır; CelikPanel son onunu tutar.
- **Sunucu sürüm sunucusunun adını çözemediğinde** güncelleme sayfası, ad
  çözmeyi adlandırmak yerine imzalı güncelleme güveninin kullanılamadığını
  söyler ve okuyanı Güvenlik'e gönderir.
- **Başarısız olan bir yeniden yayına almadan sonra** yeni program, çalışan
  bir sürüm yayına alınana kadar sitenin ziyaretçilerine kendi yanıtını vermeyi
  sürdürür; önceki program yanıt vermeye devam etmez. Hata bunu söyler.
- **Panelin tanımadığı bir hata iletisi**, "Sunucunun yanıtı" etiketiyle
  sunucunun kendi sözleri olarak gösterilir.
- **Katalog yönetiminde** her türün satırı sayfanın en üstündeki eksik
  koruma uyarısına başvurur; o uyarıyı gösteren bölüm okunamazsa satırın
  üstünde başvuracağı bir şey kalmaz.
- **Tür sunucuda izinli olmadığı için Kaydet reddedildiğinde** ret,
  programın kartının en üstünde durur; Kaydet'in yanındaki satır ise
  değişikliği hâlâ kaydedilmemiş sayar.
- **Bir yayına alma sürerken sayfa yeniden yüklendiğinde** iki üç saniye
  boyunca önceki bir hatanın kutusu, süren yayına almanın satırıyla
  birlikte durabilir.
- **alpha.160'ın bilinen sınırları olduğu gibi kalır**
  ([alpha.160 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.160.tr.md));
  bu sürümün kapattığı dördü dışında: açık bir Programlar sayfasının
  uyarısını yeniden yüklenene kadar tutması; Kaydet'in yanıtının türü
  İngilizce adlandırıp "Planıma bak" göstermesi; Katalog yönetiminde Python
  uygulamaları uyarısının programlardan söz etmesi; ve Türkçe arayüzde bir
  başlatma hatasının İngilizce satırı.

## Laboratuvarda denenenler

6 Aralık 2026'da alpha.160 içeriğindeki bir Arch Linux makinesi (Ağustos
bulut görüntüsü, kurulum aracı tarafından tümüyle güncellendi; PostgreSQL
18.7, MariaDB 13.1.2) sahibin yoluyla 09:24–09:26 UTC'de bu düzeltmeye
güncellendi; kimse oturumdan düşmedi, hiçbir site yanıtı kaybolmadı.
Yaklaşık üç dakika sonra CelikPanel initdb'nin denetimsiz yerel kurallarını
kendiliğinden değiştirdi ve önceki dosyayı yanında sakladı. PostgreSQL yeni
kuralları hatasız kabul etti; siteler ve CelikPanel'in veritabanı ekranları,
yedekleme, geri yükleme ve uzaktan erişim çalışmayı sürdürdü. Açık soket
oturumları, yanlış kayıt parolası, sahibin kendi düzenlemesi, sahibin geri
alması, reddedilen bir satır, adı değiştirilmiş yönetici rolü ve root ile
site zamanlanmış işleri ayrı ayrı denendi; yeni kurulan bir küme ve
değişikliğin ortasında durdurulan Agent denenmedi.

- **Laboratuvar, son küçük düzeltme turundan önceki bir derlemede
  çalıştı:** üç satırın paylaştığı tek çözüm cümlesi, sayfanın
  CelikPanel'in bellekte tuttuğu programları okuması, aynı hesap ve porttaki
  iki kaydın ana bilgisayara göre ayrılması ve değişiklikten sonraki
  satırın CelikPanel'in uzaktan erişim bloğunun yanında kalması, laboratuvarın
  karşılaştıklarından yola çıkılarak ondan sonra düzeltildi ve yalnız
  testlerle kanıtlandı.
- **Laboratuvarda ayrıca denenmeyenler:** `md5` veritabanı kullanıcıları,
  CelikPanel'in hesabı açılırken okunamayan bir kayıt, sunucusu bir soket
  klasörü olan bir kayıt ve önceki sürüme dönüş.
- **Sürüm denemesinde Arch Linux makinesi yoktur** (Arch Linux deneyseldir).

**Son derlemenin Debian ve Ubuntu'daki kısa denemesi.** 6 Aralık 2026'da
sürüm, alpha.160 kurulu bir Debian 13 ve bir Ubuntu 24.04 sunucuda sahibin
yoluyla kuruldu (14:51–14:55 UTC); kimsenin oturumu kapanmadı, hiçbir
ziyaretçi yanıtı kaybolmadı (site başına 2.445 yanıt, hepsi 200), hiçbir
şey yeniden başlamadı; PostgreSQL kuralları ve MariaDB hesapları olduğu
gibi kaldı ve hiçbir şeyin yeniden sunulması gerekmedi. Programı 503
yanıtı veren bir yeniden yayına alma, ilerleme penceresinde nedeni, kimin
yapacağını ve ziyaretçilerin ne aldığını Türkçe ve İngilizce tek kutuda
söyleyerek bitti; ikinci basış hiçbir şey göndermedi; Başlat, Durdur ve
Yeniden başlat yalnız o programa dokundu. Yönetici yüklenen programları
sunmayı bırakıp yeniden sununca, müşterinin açık sekmesi uyarıyı gösterdi
ve Yayına al'ı yaklaşık on bir saniyede kendiliğinden yeniden açtı. Katalog
yönetimi eksik koruma uyarısını bir kez gösterdi, kod göstermedi.

- **Bu denemede görülmedi:** Mağaza'nın sunucunun bileşenlerini denetlerken
  gösterdiği satır. Mağaza açıldığında durum zaten biliniyordu, bu yüzden
  denetim çalışmadı; o bölüm yalnız testlerle kanıtlandı.
- **Bu denemede çalıştırılmadı:** ilerleme penceresinde Kaldır ve bir
  Python uygulamasının yayına alınması; bir bayinin Mağazasının yeniden
  okuması ölçülmedi.
- **Bu denemeden sonra, yalnız sözlerde düzeltildi:** risk özetinin bir
  satırı, artık sayfanın en üstünde duran uyarı için "aşağıda adı geçen"
  diyordu.

## Kanıt

Şema değişikliği yok: şema 82 kalır (geçiş yok, yeni tablo yok, yeni ayar
yok). Yardımcı kayıtlarını mevcut özel durum klasöründe dosya olarak tutar
(`pg-local-auth.json`, `mariadb-first-run.json`). Yardımcının yanıtlarına
ve panelin isteğine isteğe bağlı yeni alanlar eklenir; daha eski bir
yardımcı onlarsız yanıt verir ve hiçbir şey gösterilmez. Risk özetinin
özeti değişmez. Programlar görünümü okunduğu anda hesaplanan alanlar
kazanır (sitenin programı gösterip göstermediği; bir hatanın parçaları);
yeni hiçbir şey saklanmaz. Sürüm sırası 160 → 161. Sayfanın ilk yükleme
yolu: 361 KiB tavanının 358,12 KiB'si, sıkıştırılmış 112 KiB tavanının
111,17 KiB'si; bu tavan yükseltilmedi. Bu sürümün sözleri için iki tavan
yükseltildi (ham / sıkıştırılmış): veritabanı ayarları sözleri 25 / 6,75
KiB'den 27,75 / 7,25 KiB'ye (Türkçe dosya 27,41 / 7,08 KiB'de, İngilizce
25,44 / 6,51 KiB'de duruyor) ve Programlar sekmesinin Türkçe sözleri 55 /
14,25 KiB'den 55,75 / 14,375 KiB'ye (Türkçe dosya 55,75 / 14,32 KiB'de,
İngilizce 51,70 / 13,25 KiB'de duruyor).

Bölümlere göre testler:

- Kurallar ve değişiklikleri: `TestPGHBAIsInitdbTrustRecognisesWhatInitdbWritesFor16To18`,
  `TestPGHBAInitdbRewriteChangesOnlyTheMethods`,
  `TestPGHBAInitdbRewriteTheConvertedRules`,
  `TestPGHBALocalTrustJudgesTheRulesPostgreSQLReads`,
  `TestCloseArchPGLocalAuthChangesTheUnconfiguredFileOnce`,
  `TestArchPGLocalAuthWritesTheFileTheWayTheEditorDoes`,
  `TestArchPGLocalAuthAFailingReloadLeavesTheFile`.
- Başka sistemler ve sahibin dosyaları:
  `TestCloseArchPGLocalAuthLeavesOtherFamiliesAlone`,
  `TestCloseArchPGLocalAuthNeverWritesTheOwnersFile`,
  `TestCloseArchPGLocalAuthLeavesTheOwnersUndo`,
  `TestCloseArchPGLocalAuthLeavesAClusterWhoseAdministratorIsNotPostgres`,
  `TestPGLocalAuthRemedyIsAcceptedByTheEditor`.
- Değişikliği durduranlar: `TestCloseArchPGLocalAuthNeverConvertsBehindASeenProgram`,
  `TestCloseArchPGLocalAuthChangesNothingWhenSomeoneWouldBeRefused`,
  `TestCloseArchPGLocalAuthChecksEveryLocalRecordsPassword`,
  `TestPGVerifierMatchesPostgreSQLsStoredVerifiers`,
  `TestCloseArchPGLocalAuthWaitsForThePanelsOwnAccount`.
- Panelin tarafı: `TestSideDoorsStepAsksForTheAccountsOnlyWhenTheChangeIsAboutToRun`,
  `TestPGLocalAccountsOpensTheAccountWhereNoneAndSendsEveryLocalRecord`,
  `TestPGLocalAuthChangeLeavesOneActivityLineAtTheTimeItWasMade`,
  `TestPGLocalAuthHourlyRoundTriesOnlyWhatIsDue`.
- MariaDB: `TestArchMariaDBInstallDBLeavesOutTheTestDatabaseAndTheAccountsWithoutAName`,
  `TestRemoveArchMariaDBFirstRunDefaultsRemovesExactlyThemOnce`,
  `TestRemoveArchMariaDBFirstRunDefaultsLeavesWhatTheOwnerChanged`,
  `TestRemoveArchMariaDBFirstRunDefaultsSaysARefusalAndRunsOnlyOnArch`.
- İngilizce ve Türkçe ekranlar: `web/tests/pg-local-auth-arch.test.mjs`.
- Mağaza, Katalog yönetimi ve Programlar:
  `TestPythonViewPassesTheReasonCode`,
  `TestRuntimeSaveWhileNotOfferedOnTheServerNamesOnlyTheAdministrator`,
  `TestStoreComponentRecordStatesDoNotSendAnyoneBack`,
  `TestDistributionPythonNamesItsReasonByCode`,
  `TestRuntimeHealthFailureSaysWhatTheSiteAnswers`,
  `TestRuntimeOperationPartsSeparateOurSentenceFromOthers`; bağlanmış ekran
  testleri `web/tests/store-clarity-store-mounted.test.mjs`,
  `store-clarity-catalog-mounted.test.mjs`,
  `store-clarity-programs-mounted.test.mjs` ve
  `programs-progress-mounted.test.mjs`.
