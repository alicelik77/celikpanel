# v0.1.0-beta.12

[English](RELEASE-NOTES-v0.1.0-beta.12.md)

**Bu sürümle panel, bir iş yarıda kesildiğinde ya da sunucu yavaş olduğunda daha
dayanıklıdır.** Yeni sürümün ilk anlarındaki bir elektrik kesintisi paneli artık
kapalı bırakmaz; yarıda kesilen bir paket kurulumu tek düğmeyle tamamlanır. VPN
tek sayfadır: cihaza ad verin, ekleyin, bağlayın. İlk kurulum, yavaş bir sunucuda
bir yanıt uzun sürdü diye artık vazgeçmez. Panel Türkçe ve İngilizce sunulur.
Veritabanı düzeni değişmez (şema 91). **Kurulu panelleri yalnız sahibi, panelin
kendi güncelleme ekranından günceller.**

## beta.11 gibi kurulur

- **Bu sürüm yeni kurulmuş bir sunucuya** kurulum komutuyla ya da beta.11
  çalıştıran bir sunucunun güncelleme ekranından sahibi tarafından kurulur.
- **alpha.169'dan önceki bir sürümle kurulmuş bir sunucu,** üzerinde web
  siteleri oluşturulmuşsa bu sürüme de güncellenmez; güncelleme, beta.11'de
  olduğu gibi hiçbir şey başlamadan reddedilir.

## Bu sürüm ne getiriyor

### Elektrik kesintisiyle yarıda kalan güncelleme

- **Yeni sürümün ilk anlarındaki bir elektrik kesintisi,** paneli yeniden deneten
  komuta rağmen kalıcı olarak kapalı bırakabiliyordu. Sunucu artık yarım kalan
  yazmayı kendisi düzene sokar; sonra güncellemeyi tamamlar ya da önceki sürüme
  döner. Siteler, posta ve DNS bunu beklemez; sunucuyla birlikte açılır.
- **İndirme ya da denetim sırasında kesilen güncelleme** bunu açıkça söyler:
  hiçbir şey değişmedi, önceki sürüm eskisi gibi çalışıyor, güncellemeye yeniden
  basabilirsiniz. Önceden sahibin günlüğü okuması gerektiğini yazıyordu.
- **Panel altı dakikadan uzun süre yanıt vermezse** pencere artık yapılacak bir
  şey olmadığını söylemez. Sunucunun sahibinin sunucuda devam edeceğini yazar ve
  ne olduğunu okutan komutu gösterir.
- **Sunucu denemeyi bıraktıysa** günlüğü durduğunu, son denemenin neden
  durduğunu ve bir kez daha deneten komutu aynı satırda söyler.
- **Başlamayan bir güncelleme artık kendi sayfasını kilitlemez.** Sunucu yarım
  kalmış bir güncelleme olmadığını denetleyince sayfa bunu söyler ve güncelleme
  yeniden başlatılabilir.
- **Güncelleme, panelin kendi kısa bir işini** hemen reddetmek yerine en çok 30
  saniye bekler.
- **Yarıda kesilen bir indirmenin diskte bıraktığı** 80 MB'tan fazla yer, bu
  sürümden başlatılan ilk güncellemede temizlenir.

### Yarıda kesilen paket kurulumu için "Tamamla"

- **Elektrik kesintisinden ya da durdurulan bir kurulumdan sonra** sunucunun
  paket yöneticisi, yarım kalan iş tamamlanana kadar her değişikliği reddeder.
  Panel artık bu nedenin yanında **Tamamla** düğmesini gösterir: ilk kurulumda,
  Bileşenler'de, DNS sunucusu kartında ve kurmadan ya da kaldırmadan önceki
  sorularda. Sunucuda çalıştırılacak komut ikinci yol olarak yanında durur.
- **Bir kez sorar ve neyin yarım kaldığını adıyla söyler.** Sonra bu paketleri
  tamamlar, dosyaları yarıda kesilenleri yeniden kurar, onların gerektirdiği
  eksik paketleri sunucunun kendi kaynaklarından getirir. Bu sırada içlerinden
  bir program yeniden başlayabilir. Sonunda neyin tamamlandığını ve nasıl devam
  edeceğinizi yazar.
- **Hiçbir paketi kaldırmaz, kurulu başka bir paketi güncellemez, değiştirdiğiniz
  ayar dosyalarını korur.** Bundan fazlası gerekiyorsa durur, paketleri adıyla
  yazar ve kararı size bırakır.
- **İlk kurulumu yarıda kesilen bir posta ya da FTP programı,** CelikPanel onu
  ayarlayana kadar kapalı kalır.
- **Kurulum sırasındaki bir elektrik kesintisinden sonra** panel, biri onu
  yeniden başlatana kadar "kuruluyor" yazısında kalmaz. Sunucunun yapılanı
  denetlemesini en çok birkaç dakika bekler, sonra kendiliğinden sürdürür.

### VPN tek sayfada

VPN isteğe bağlıdır; WireGuard ile çalışır.

- **Bir ad yazıp "Cihazı ekle"ye basın.** Üç adımlı bir pencere açılır: telefon
  için okutulacak kod, bilgisayar için dosya. Cihaz bağlanınca pencerede
  "Bağlandı" yazar.
- **Önce VPN hakkı vermeniz artık gerekmez.** Yönetici, hakkı olmayan bir abonelik
  için cihaz eklerse hak aynı basışla verilir ve sayfa bunu düğmenin yanında
  söyler. Durdurulmuş ya da süresi bitmiş bir hak ancak size sorulduktan sonra
  yeniden verilir.
- **Liste her cihaz için** bağlı olup olmadığını, son bağlantısını ve ne kadar
  kullandığını gösterir. Eklenemeyen ya da kaldırılamayan cihazda bu yazar,
  yanında yeniden deneten düğme durur.
- **VPN kurulu değilse ya da çalışmıyorsa** önce bu görünür, yanında gereken tek
  düğmeyle. Yalnız yöneticiye gerekenler "Teknik ayrıntılar" altındadır.
- **Her değişikliği tutan bir sunucuda** sayfa artık nedenini, kimin ne
  yapacağını ve sonraki adımı söyler.

### Yavaş sunucular

- **İlk kurulum yavaş sunucuyu bekler.** Planın, DNS kayıtlarının ve son
  denetimin artık daha çok süresi var; sayfa bunun birkaç dakika sürebileceğini
  ve bir şey yapmanız gerekmediğini söyler.
- **Sunucunun kendi DNS kayıtları** zamanında denetlenemezse önceki durum geri
  konur ve kurulum onları en çok iki kez kendiliğinden yeniden yayımlar.
- **Henüz okunmamış bir listeye artık "sunulmuyor" denmez.** Sayfa sunucunun hâlâ
  okuduğunu söyler, yanıt gelince seçenekleri açar.
- **Meşgul bir sunucuya artık desteklenmiyor denmez,** suç da paket yöneticisine
  atılmaz. Panel yeniden sorar; yanıt gelmezse sunucunun meşgul olduğunu ve ne
  yapılacağını yazar.
- **Süren bir paket kurulumunu panelin kendi süre sınırı artık durdurmaz.**
  Kurulum biter, panel sonucunu sonra okur.
- **Panelin zamanlı işleri** (örneğin yük ölçümleri, uyarılar ve trafik sayımı)
  birkaç saniye sonra vazgeçip o turu kaybetmek yerine meşgul veritabanını
  bekler.

### CelikDBManager

- **Bu sürümle CelikDBManager DBM-VERSION-HERE gelir.** Panel o anda nasıl
  görünüyorsa öyle, açık ya da koyu renkte açılır. Panelin görünümünü
  değiştirdikten sonra veritabanını yeniden açın. Aracın kendi ayarlarında bir
  kez açık ya da koyu seçtiyseniz sizin seçiminizde kalır.
- **PostgreSQL şemaları** ekranlarından oluşturulur, yeniden adlandırılır ve boşsa
  silinir. PostgreSQL ve MariaDB'deki sayaçlar (sequence) da öyle. Tabloların
  açıklamaları yazılabilir; yazıp kaydetmediğiniz satırlar sorulmadan kaybolmaz.

### Ekranlar

- **Gök, Orman ve Kehribar stillerinde düğmeler daha koyudur;** üzerlerindeki yazı
  açık ve koyu görünümde okunur.
- **Telefonda** Hesabım, Kullanıcılar, program kataloğu, ilk kurulumun iki adımı,
  PowerDNS ve VPN sayfası artık yana kaymaz, yazıları sıkışmaz.
- **Türkçe ekranda İngilizce çıkan ret açıklamaları** artık Türkçedir: 68 cümle;
  çoğu sertifikalar, veritabanı adresleri, DNS ve oturumlarla ilgilidir.

### Düzeltmeler

- **Sertifikası elle yüklenmiş bir alan adının Güvenlik bölümü yeniden açılır.**
  "Bu bölüm yüklenemedi" diyebiliyordu.
- **Kurulum, değiştirdiğiniz ayar dosyasını korur.** Böyle bir dosya kurulumu
  yarıda durdurabiliyordu. Dosyanız olduğu gibi kalır, paketin yeni dosyası
  yanına konur.
- **DNS programı bir değişikliği alırken** alan adları listesi artık onun
  çalışmadığını söylemez. Program gerçekten durup yeniden çalışmaya başladığında
  "Alan adı ekle" kendiliğinden açılır.
- **Yeni parola belirleyen bağlantılar, yanlış API anahtarları ve web postasının
  adresi,** sınırlarında bir IPv6 ağını artık giriş sayfası gibi tek adres sayar.
  Aynı anda kullanılan çok sayıda parola bağlantısı sunucuyu yormaz: sayfa o
  zaman sunucunun meşgul olduğunu söyler, bağlantı birkaç saniye sonra yine
  çalışır.

### Türkçe ve İngilizce

- **Panel Türkçe ve İngilizce sunulur.** İspanyolca ya da Almanca seçili bir hesap
  ya da tarayıcı artık İngilizce görür; panelin gönderdiği postalar ve kılavuz da
  öyledir. Saklanan seçim silinmez; dil menüsünden istediğiniz zaman Türkçeyi ya
  da İngilizceyi seçebilirsiniz.

## Güncelleme kendiliğinden ne yapar

- **Hiçbir siteyi, iletiyi, DNS kaydını, planı, hesabı ya da parolayı
  değiştirmez.**
- **VPN'in gizli geçici dosyalarını siler;** beta.10'a kadarki sürümler bunları
  `/tmp` içinde bırakabiliyordu.

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme önceki gibi panel olmadan çalışır.**
- **Var olan veriler kalır;** panelin veritabanı düzeni de olduğu gibidir.
- **Önceden eklediğiniz VPN cihazları** bağlı kalır, yeni ayar gerekmez.

## beta.11'e dönüş

**Tamamlanmış bir güncelleme geri alınmaz.** Panel bir dönüş yolu sunmaz;
sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi hiçbir şeyi
durdurmadan reddeder. Bir sunucu beta.11'e ancak güncellemeden önce alınmış,
bütün sunucunun anlık görüntüsü ya da yedeği geri yüklenerek döner.

**Bir güncelleme başarısız olursa sunucu önceki sürümü kendiliğinden geri
getirir.** Bu sırada açık olan her panel sayfasını yenileyin. Yeni sürümden kalan
bir sayfa önceki sürümle çalışmayabilir; örneğin bir veritabanını açmak, sayfa
yenilenene kadar reddedilir.

## Bilinen sınırlar

- **Önceki betaların bilinen sınırları sürer;** yalnız beta.11'in üç sınırı
  burada düzeltildi: sertifikası elle yüklenmiş alan adının Güvenlik bölümü, BIND
  bir alan adını alırken görünen "BIND çalışmıyor" ve her değişikliği tutan
  sunucuda VPN sayfasının genel sözleri. Sınırlar
  [beta.1](RELEASE-NOTES-v0.1.0-beta.1.tr.md#bilinen-sınırlar),
  [beta.3](RELEASE-NOTES-v0.1.0-beta.3.tr.md#bilinen-sınırlar),
  [beta.4](RELEASE-NOTES-v0.1.0-beta.4.tr.md#bilinen-sınırlar),
  [beta.5](RELEASE-NOTES-v0.1.0-beta.5.tr.md#bilinen-sınırlar),
  [beta.6](RELEASE-NOTES-v0.1.0-beta.6.tr.md#bilinen-sınırlar),
  [beta.7](RELEASE-NOTES-v0.1.0-beta.7.tr.md#bilinen-sınırlar),
  [beta.8](RELEASE-NOTES-v0.1.0-beta.8.tr.md#bilinen-sınırlar),
  [beta.9](RELEASE-NOTES-v0.1.0-beta.9.tr.md#bilinen-sınırlar),
  [beta.10](RELEASE-NOTES-v0.1.0-beta.10.tr.md#bilinen-sınırlar) ve
  [beta.11](RELEASE-NOTES-v0.1.0-beta.11.tr.md#bilinen-sınırlar) notlarında
  listelenir.
- **Yarıda kalan her güncelleme kendiliğinden bitmez.** Sunucu üç kez dener, sonra
  sahibini bekler; örneğin bir dosya bozulduysa ya da disk doluysa. Panel o
  zamana kadar kapalı kalır; siteler, posta ve DNS çalışmayı sürdürür.
- **Bu sürüme güncellenirken açık olan sayfa hâlâ beta.11'indir.** Bir elektrik
  kesintisinden sonra yapılacak bir şey olmadığını söylemeyi sürdürebilir. Panel
  altı dakikadan uzun süre dönmezse sunucuda
  `sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50`
  komutuyla ne olduğunu okuyun.
- **"Tamamla", yarıda kesilen bir kaldırmayı tamamlamaz.** O iş sunucunun sahibine
  kalır ve sunucuda yapılır.
- **"Tamamla", eksik bir paket kurulu bir paketi değiştirecekse durur.** Pencere
  paketleri ve komutu yazar; komut değişiklikleri listeler ve yapmadan önce
  sorar.
- **Her VPN cihazı bir aboneliğe bağlıdır.** Henüz alan adı olmayan bir yöneticinin
  aboneliği yoktur ve kendisi için cihaz ekleyemez; sayfa bunu söyler.
- **Bir VPN cihazının ayarları yalnız bir kez gösterilir.** Kaçırırsanız cihazı
  kaldırıp yeniden ekleyin.
- **Çok yavaş bir sunucuda DNS kaydı değişikliğinin süresi yine yetmeyebilir.** O
  zaman önceki kayıtlar yanıt vermeyi sürdürür; sunucunun yoğunluğu azalınca
  yeniden deneyin.
- **Çok yavaş bir sunucuda ilk kurulumun planı,** sayfanın beklediğinden uzun
  sürebilir. Yeniden isteyin; siz başlatmadan hiçbir şey kurulmaz.
- **Gök, Orman ve Kehribar stillerinde** CelikDBManager Celik'in renkleriyle
  görünür.
- **Açık duran bir CelikDBManager penceresi,** panelin görünümü değişince kendi
  görünümünde kalır.
- **Seyrek görülen birkaç ret açıklaması hâlâ İngilizcedir;** bunlar en çok
  sunucudaki başka bir programdan gelen yazılardır.
- **Yeni ve henüz boş bir sitenin ilk sayfasını** beta.9 ile beta.11 arasındaki bir
  sürüm yazdıysa İspanyolca ve Almanca metni sayfada kalır; sayfa, sitenin kendi
  dosyasıdır.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.

## Testlerle denetlendi

Otomatik testler gerçek bir veritabanı dosyasına yazan bir programı yazmanın
ortasında bitirir ve kurtarmanın dosyayı düzene sokmasını denetler; kurtarmayı üç
denemeden sonra durdurup günlüğünün ne söylediğini okurlar. "Tamamla" için farklı
yerlerde kesilmiş kurulumlardan sonra gerçek paket yöneticilerinin verdiği
yanıtları, gereken bir kaldırmayı ya da güncellemeyi ve aynı anda çalışan ikinci
bir paket yöneticisini kullanırlar. VPN hakkı varken ve yokken cihaz ekler,
kaldırır ve yeniden denerler; sunucunun yanıtını geciktirir ya da hiç vermezler;
veritabanı aracına tanımadığı görünümler gönderirler; İspanyolca ya da Almanca
seçili bir hesabı açar ve her metnin Türkçe ve İngilizce bulunduğunu denetlerler.

## Gerçek sistemlerde denenenler

CHECK-SENTENCES-HERE
