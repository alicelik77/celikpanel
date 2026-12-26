# Kesintilere dayanıklı işletim: mimari sözleşme ve uygulama denetimi

*14 Eylül 2026 · [English](RESILIENCE-CONTRACT.md) · D-025*

**Durum: uyulması gereken yön ve incelenmiş uygulama planı; tamamlanmış bir yetenek değildir.**
Sunucu sahibi, Frankfurt'ta art arda yaşanan sorunların ardından anayasanın ve
mimarinin incelenmesini istedi. Alpha80, gözlenen BIND ve geri alma hatalarını
düzeltir; bu sözleşmeyi bütünüyle hayata geçirmez. Bu belge hiçbir kurulu sunucuyu
değiştirmez. Kurulu panel güncellemelerini kullanıcı CelikPanel içinden başlatmaya
devam eder.

> **Tarihler üzerine düzeltme notu (9 Ekim 2026'da kaydedildi).** Aşağıdaki başlıklar ve bazı
> kod yorumları 2026-10-10, 2026-10-11 ve 2026-10-12 etiketlerini (ayrıca "10 Ekim 2026"
> gibi yazımları) taşır. Bunlar takvim tarihi değildir. Metin 2026-10-08 ve 2026-10-09
> günlerinde (yerel saat, UTC+3) işlendi; etiket saatten okunmadı, her iş turunda bir
> artırıldı. Kayıtlar birbirine bu etiketlerle atıf yaptığı için ("2026-10-10 birleştirmesi")
> etiketler olduğu gibi kalır. Her birini bir turun adı olarak okuyun:
>
> - 2026-10-10: ayar yazılarının ilk gerçek sistem ölçümü ve sonrasındaki iş (posta
>   yenilemesi, hizmet eylemleri, istek kimliği). 2026-10-09, 00:45-05:57 arasında
>   işlendi: `6746142ae`, `15818740a`, `874d12e43`, `faa5ef085`.
> - 2026-10-11: ikinci gerçek sistem ölçümü ve düzeltmeleri. 2026-10-09, 08:05-09:12
>   arasında işlendi: `76bef04b8`, `c523bbfd2`, `cfa329676`.
> - 2026-10-12: son gerçek sistem turu. 2026-10-09, 09:12-13:06 arasında işlendi:
>   `cfa329676`, `47a28dad0`, `dd1710256`, `557b554eb`.
> - 2026-10-09 etiketi daha önce aynı biçimde kullanıldı: "Veritabanı ve posta
>   yapılandırması: okunamayan dosya asla düzenleyici olmaz..." bölümü 2026-10-08'de
>   işlendi (`545b26337`).
>
> `set1-20261010`, `set2-20261011` ve `set3-20261012` kanıt dizinlerinin adları aynı
> etiketleri taşır. Gerçekte 2026-10-08 21:18-22:15 UTC, 2026-10-09 03:29-04:49 UTC ve
> 2026-10-09 07:00-08:46 UTC aralıklarında çalıştılar. Sağlama toplamı listeleri mühürlü
> olduğu için adları değişmez.
>
> Bu nottan sonra yazılan kayıtlar saat tarihini kullanır. 10, 11 veya 12 Ekim 2026
> tarihli olup burada listelenmeyen bir bölüm gerçektir. Bu belgede tur etiketi taşıyan
> bölümler: "Ayar yazılarının ilk gerçek sistem ölçümünden çıkan düzeltmeler", "Posta
> sertifikası yenilemesi ve Hizmetler sayfası", "Durum değiştiren istek tek bir kimlik
> taşır", "İkinci gerçek sistem ölçümünden çıkan düzeltmeler", "Son gerçek sistem turunun
> düzeltmeleri".

## Bulgu

Root yetkisi olmayan panel ile root yetkili agent arasındaki yetki ayrımı yararlılığını koruyor.
Eksik olan sınır; **bir kaynağı değiştirme yetkisi**, **kaynağın durumuna ilişkin
bilgi** ve **yönetim ile kurtarmanın erişilebilirliği** arasındadır. Güvenli olmayan
bir değişikliğin reddedilmesi, bugün bazı akışlarda yönetimin de kullanılamamasına
yol açıyor. Farklı bileşenler aynı kanıtı birbirinden bağımsız yorumluyor. Her hataya
yeni bir istisna eklemek, güvenilir bir işletici ortaya çıkarmayacak.

Eski anayasa güvenlik, sadelik, hız ve esneklik istiyordu. Çalışmayı sürdürme ve
kurtarma yükümlülüklerini açıkça tanımlamıyordu. Mutlak ifadeleri daha sonraki
kararlarla da çelişiyordu: tek bir arayüz yolu, tek bir kurtarma mekanizması demek
değildir; "yalnız panel üzerinden" kuralı, sunucu sahibinin yerel araçlarla yönetim
yapmasını veya panel kapalıyken kurtarma uygulamasını engelleyemez; küçük bir çalışma
ortamı hedefi, bağımsız bir kurtarma bileşenini yasaklamaz. D-022 ve D-024 istenen yönü
anlatıyordu, ancak bunu uygulayacak sınırları ve yaşam döngüsünün tamamını kapsayan
kabul koşullarını eksiksiz tanımlamıyordu.

Aynı hata sınıfı [26 Ağustos olayının](INCIDENT-2026-08-26-UPDATE-DNS-RECOVERY.md)
5. ve 6. bölümlerinde de kaydedilmişti. Bu aynı zamanda bir süreç hatasıdır:
çıkarılan dersi belgelemek ve tek bir yeniden üretim senaryosunu düzeltmek,
mimari yükümlülüğü sürüm yayımlama ölçütüne dönüştürmedi.

## Kaynak koda dayalı hata haritası

Temel alınan kanıtlar: Alpha79 olay kayıtları ve Alpha80 kaynak kod commit'i
`bd14d97efc5cfd19acd70ddf0edb9c6343317e2b`. Bağlantılar kodu veya test kapsamını
anlatır; Frankfurt ya da Boston'da gözlenmemiş güncel bir arıza bulunduğunu
ileri sürmez.

| Sınır | Gözlenen mekanizma | Gereken değişiklik |
|---|---|---|
| DNS durumu ve sahipliği | `dnsEngineStateReceipt`; DNS motorunu yönetme yetkisinin edinimini, yayın neslini/kataloğu, topolojiyi ve değişiklik işleminin kimliğini aynı yapıda tutuyor. Olağan yayın yalnız bazı alanları ilerletiyor; yapının tamamını eşit saymayı şart koşmak bunu reddetti. [Yazıcı](../cmd/agent/dns_engine_host.go), [sahiplik](../cmd/agent/dns_engine_ownership.go), [Alpha80 anlam denetimi](../cmd/agent/dns_engine_ownership_publication.go). | Değişmez yetki edinim kimliğini güncel yayın kanıtından ayır. Karşılaştırmaları kaydın rolüne göre tanımla. Bayt düzeyinde tam eşitliği, farklı amaçlı kayıtlar arasında değil, dondurulmuş bir işlem günlüğü veya snapshot için koru. |
| TLS yazıcısı ve snapshot okuyucusu | Go ile yazılan sertifika düzenleyicisi bir işlem kanıtı kaydını korudu; kabuk betiğindeki snapshot doğrulayıcısı bunu bilinmeyen dördüncü dosya olarak reddetti. [Düzenleyici](../cmd/agent/panel_cert_issue_files_linux.go), [snapshot](../deploy/panel-tls-snapshot.sh), [olay](UPDATE-TLS-RECOVERY-INCIDENT.md). | Sertifika düzenleme, yenileme, snapshot alma ve geri yükleme aynı sürümlü dosya şemasını kullansın; sürümler arası testler gerçek yazıcı çıktılarıyla çalışsın. |
| Güncelleme kontrol noktaları | Kalıcı `active` aşaması hem değişiklik öncesi yakalamayı hem de daha sonraki kurulu sistem değişikliğini kapsıyor. Bazı uyumluluk kontrolleri koordinatörler durdurulduktan sonra yapılıyor. [Güncelleyici](../update.sh). | Kurulu dosyalardaki değişikliği, snapshot'ın tamamlanmasını, çalışma durumunun doğrulanmasını ve temizliği ayrı kontrol noktalarıyla tanımla. Kurtarma kararlarını tam kontrol noktasına ve etkilenen kaynaklara bağla. |
| Yakalama ve normalleştirme | TLS normalleştirmesi, yakalamadan ve kurulu sürüm dosyalarına ait `mutation_started` bayrağından önce canlı dosyaların izinlerini/sahipliğini değiştirebiliyor. [Güncelleyici](../update.sh), [TLS yardımcısı](../deploy/panel-tls-snapshot.sh). | Gözlem ve yakalama salt okunur olmalı. Normalleştirme; değişiklik öncesi durumun kalıcı kopyası ve kurtarma kontrol noktası bulunan açık bir geçiş işlemi olmalı. İkili dosyalar değiştirilmedi diye sunucuda yapılan bu değişiklikler "değişmedi" olarak adlandırılamaz. |
| Kurtarma uygulaması | Çalıştırıcı, başarısız hedef sürümü seçip onun geri alma betiğini ve denetleyicilerini çağırıyor. Bu sürümün kilit ayrıştırıcısındaki hata kurtarmayı da devre dışı bıraktı. [Çalıştırıcı](../deploy/release-recovery-runner.sh), [geri alma](../rollback.sh), D-001. | Aday sürümün keyfi yaşam döngüsü kodunu çalıştırmayı gerektirmeyen, ayrı sürümlenen asgari bir kurtarma yürütücüsü ve manifest sözleşmesi oluştur. Yeni yürütücü kurtarma tatbikatlarını geçene kadar uyumluluğu kanıtlanmış önceki yürütücüyü koru. |
| Yönetime erişim | İlk Agent bağlantısı başarısız olduğunda panel, HTTPS hizmetini başlatmadan kapanıyor. Güncelleme durumu da uyumlu bir Agent gerektiriyor. [Başlangıç](../cmd/panel/main.go), [durum](../cmd/panel/system_update_handlers.go). | Normal Agent çalışmadan veya uygulama geçişi tamamlanmadan da kimlik doğrulamalı, dar kapsamlı kurtarma/durum erişimi kullanılabilir kalmalı. Birbiriyle uyumsuz şema ve dosyalarla sınırsız yönetimi başlatma. |
| Bilinmeyen durum | Lisansın bulunmaması, süresinin dolması ve doğrulamanın kullanılamaması aynı `can_use_panel=false` sonucuna indirgeniyor; ilk oturum sorgusu da bağlantı hatasını oturum yokluğu sayıyor. [Lisans](../cmd/panel/license.go), [arayüzde kimlik doğrulama](../web/src/App.tsx), [ilk kullanım](../web/src/components/LicenseOnboarding.tsx). | Nedenleri ve yeteneklere erişim kararlarını ayrı türlerle tanımla; belirsizlik başka bir tanıya dönüşemez. Kanıtın bulunmaması, kimlik doğrulamasını veya lisansa bağlı değişiklik haklarını sağlamaz. |
| Hizmet yaşam döngüsü | Panel TLS yakalaması ortak Certbot zamanlayıcılarını askıya alıyor. Posta sertifikası dağıtımı ve açılışta güvenlik duvarını geri yükleme hâlâ Agent'ı çağırıyor. [TLS yardımcısı](../deploy/panel-tls-snapshot.sh), [bağımsızlık denetimi](OWNER-INDEPENDENCE.md). | Panel sertifikasının yayımlanmasını, web sitesi/posta sertifikalarının yerel yenilenmesinden ve güvenlik duvarının açılışta çalışmasından ayır. Yönetim ikilileri yalnız boşta değil, sistemde yokken test et. |
| Kabul | Bileşen testleri, devir test düzenekleri ve kaynak kod sırası denetimleri, yerel hizmetlerle başarısız bir kurulu sistem güncellemesini ve otomatik geri yüklemeyi baştan sona gerçekleştirmiyor. [Kurtarma testleri](../deploy/test-release-recovery-contract.sh), [devir testi](../deploy/test-release-recovery-rollback-handoff.sh). | Gerçek önceki sürüm durumu; gerçek systemd, SQLite, TLS ve DNS ile çalışan hizmet kontrolleri kullanılarak tek kullanımlık sanal makinelerde yükseltme ve hata tatbikatları yapılmalı. |

## Uyulması gereken değişmezler

### 1. Sunucu sahibi yetkisini ve çalışan hizmetlerini korur

CelikPanel, sahibinin kabul ettiği işlemin sınırları içinde hareket eder. Yerel
hizmetler panelin erişilebilirliğinden ve lisansından bağımsız çalışmaya devam eder.
Agent, sahibin yaptığı değişiklikleri tespit etmelidir; bunları önbellekteki tercih
edilen bir yapılandırmayla sessizce değiştiremez. Başarısız bir panel güncellemesi
yerel DNS, web, posta, veritabanı veya cron işleyişini durdurmamalı; bunların
bağımsız yenileme veya açılış mekanizmasını askıda bırakmamalıdır.

Desteklenen hata modeli; sunucunun güvenilir bir kurtarma ortamını
çalıştırabildiğini, doğrulanmış kurtarma malzemesini okuyabildiğini ve sahibinin
kimliğini doğrulayabildiğini varsayar. Sunucunun yok olması, depolamanın okunamaması
veya kimlik doğrulama malzemesinin kaybı karşısında koşulsuz HTTPS erişimi garanti
edilemez. Bu bağımlılıkları ve geçerli haricî geri yükleme yolunu kaydet; bunların
başarısızlığını gizlemek için kimlik doğrulamayı asla zayıflatma.

Kimlik doğrulama ve en az yetki ilkesi zorunlu olmaya devam eder. Kurtarma erişimi,
yeni bir genel root API'si veya lisansı aşma yolu değildir. Gösterdiği durum
verisinin kapsamı sınırlı olmalı, hassas içerik gizlenmeli ve veri doğru sunucu
ile işleme bağlanmalıdır.

### 2. Kanıtın bir anlamı ve yaşam döngüsü vardır

Şemalarda ve API'lerde şu kavramları ayrı tut:

- sunucu sahibinin niyeti ve kabul edilmiş değişmez plan;
- yetki/edinim kimliği ve onun dönemi;
- yayımlanmış güncel yapılandırma ve revizyonu;
- bir gözlem, kaynağı/zamanı ve hâlâ kullanılabilir olup olmadığı;
- aynı işlemin yürütme, doğrulama ve kurtarma sonuçları.

Bilinmiyor, kullanılamıyor, yok, reddedildi ve başarısız birbirinden farklı
durumlardır. Zaman aşımı; başarısızlığın, başarının, lisansın dolmasının veya yeniden
başlatma izninin kanıtı değildir. Bir kurulum adımının tamamlanması, hizmetin şu anda
sağlıklı olduğunu veya dışarıdan karşılanması gereken bir önkoşulun sağlandığını
göstermez.

Her kalıcı kaydın tek bir şema sorumlusu, açık sürüm/geçiş kuralları ve ortak
doğrulayıcıları vardır. Üreticiler, okuyucular ve geri yükleyiciler; alanlar ve izin
verilen değişimler üzerinde aynı sözleşmeye uyar. Hiçbir "onarım", sırf eşitlik
kontrolünü geçirmek için çelişen bir kanıt kaydını diğerinin üzerine kopyalayamaz.
Geçiş, kayıtlar arasındaki ilişkiyi kanıtlar ve sonucu doğrulanana kadar özgün
kanıtı korur.

### 3. Güvenli olmayan eylemi kendi sınırında durdur

İşleme izin verme ve başarısızlık kararları, etkilenen kaynağı/yeteneği belirtir.
DNS yayın çakışması o yayını engeller; belirsiz kullanım hakkı, güncel hak
doğrulaması gerektiren yetenekleri engeller; Agent kesintisi onun ayrıcalıklı
eylemlerini engeller. Bunların hiçbiri tek başına yanlış bir aktivasyon hatası
tanısı koymayı veya kimliği doğrulanmış durum ve kurtarma erişimini kaldırmayı
haklı çıkarmaz.

Veritabanı geçişi veya ikili dosyaların birbiriyle uyumsuz olması, normal yönetimin
durmasını gerektirebilir. Bu durumda bağımsız kurtarma/durum erişimi kullanılabilir
kalmalıdır. Bu erişimi açık tutmak; değişmekte olan veritabanını güvenli olmayan
bir ikili dosyayla açma, değişiklik kilidini bırakma veya çakışan başka bir işleme
izin verme yetkisi değildir.

### 4. Her değişikliğin bir kurtarma sözleşmesi vardır

Bir kaynağı değiştirmeden önce şunları tanımla: tam kimlik ve yetkilendirme,
bağımlılıklar, etkilenen dosyalar/hizmetler, önkoşullar, gözlenebilir kontrol
noktaları, uyumlu sürümler, kurtarma işlemi ve nihai sonucun kanıtı. Keşif ve önizleme
salt okunurdur. Bilinen uyumsuzluklar, önlenebilir kesintiden önce denetlenir ve son
değişiklik bariyeri altında yeniden kontrol edilir. İzin veya sahiplik değişiklikleri
dahil üstveri normalleştirmesi bir değişikliktir. Uygulamadan önce değişiklik öncesi
durumu kalıcı olarak kaydet ve kurtarılabilir bir geçiş aşaması oluştur. Snapshot
yakalama, sözde salt okunur bir doğrulama adımının içine canlı geçiş gizleyemez.

Kurtarma en az şu durumları ayırt eder: değişiklikten önce reddedildi; yakalama
tamamlandı ve durum değişmedi; kısmen uygulandı; aday doğrulandı; çalışma durumu
doğrulandı; temizlik bekliyor. Desteklenen her kontrol noktasında yürütücü ya aynı
kabul edilmiş işleme devam etmeli, ya önceki durumu geri yükleyip doğrulamalı ya da
kanıtı koruyarak bağımsız kurtarma erişimi üzerinden sunucu sahibine somut bir
eylem göstermelidir. Doğrulanamayan geri yükleme başarı olarak bildirilemez.

Tarayıcı gözlemcidir; işi yürütme veya terk etme kararının yetkili kaynağı değildir.
Yeniden deneme politikası sınırlı, yinelendiğinde ek etki üretmeyen ve tek bir
işleme bağlıdır. Geçici olduğu bilinen bir okuma hatasını yeniden denemek ile
sonucu bilinmeyen bir değişikliği yeniden çalıştırmak farklı şeylerdir. Otomatik
geri alma yalnız incelenmiş işlemin etkileriyle sınırlıdır; sahibin daha sonra
yaptığı değişiklikleri veya ilgisiz başarılı işlemleri geri alamaz. Yeniden deneme
hakkı tükendiğinde; aynı işlemi, son doğrulanmış hatayı ve sahibin sonraki eylemini
koruyan, uygulanabilir yönlendirme içeren kalıcı bir durum oluşturulur. Aynı
koşullarda tekrarlanan kesin hata, otomatik değişiklik denemelerini sona erdirir;
desteklenen sunucu sahibi kurtarma yolu kullanılabilir kalır.

### 5. Kurtarma, adayın başarısızlığında da çalışmalıdır

Normal uygulama başlangıcından ve adayın güncelleme/geri alma kodundan ayrı,
kararlı bir kurtarma protokolü ve asgari bir yürütücü oluştur. Bu yürütücü;
güvenilir manifestleri, tam snapshot'ları, şema uyumluluğunu, kilitleri ve kaynak
kimliklerini lisans hizmetine veya çalışan bir aday Agent'a bağımlı olmadan
doğrulamalıdır. Arayüz ve sunucu sahibinin komut satırı aracı aynı sözleşmeyi
kullanır.

Bu, önerilen bir geçiştir; bugün başka bir sürümün geri alma betiğini çalıştırma
izni değildir. Uygulanana kadar desteklenen, tam olarak ilgili saklanmış sürüme
bağlı geri alma kuralları geçerlidir. Yeni yürütücü ancak mevcut snapshot'larla
uyumluluğu kanıtlandıktan ve çalışan bir önceki yürütücü korunduktan sonra
etkinleştirilebilir. Bilinmeyen manifest sürümlerinde kanıt ve desteklenen erişim
korunur; bunlar iyimser varsayımlarla yorumlanmaz.

Adayın çalışma durumu ve kurtarma uyumluluğu ortaya konana kadar kullanılabilirliği
doğrulanmış son sürümü ve onun kurtarma malzemesini koru. Gereksiz dosyaların
temizlenmesi, bu kanıtlardan sonra yapılan ayrı ve yeniden denenebilir bir işlemdir.

### 6. Hazır olma, ilerleme ve erişim birbirinden bağımsız kalır

Yürütme, doğrulama, kurtarma, bağlantı ve yeteneklere erişim kararlarını ayrı
modelle. Arayüz, nedeni ve sonraki eylemi yetkili durum kaynağından gösterir;
bunları sayfa yolundan, dönen simgeden, yalnız HTTP başarısından veya bir boolean
izin değerinden çıkarmaz. Başarıyla kurtarılan bir alt sistem, aynı işleme ait
yeni kanıt kullanarak yalnız kendi kayıtlı durumunu temizler.

Sayfa düzeninin veya üst katmanın yüklenememesi, yerleşik kurtarma görünümünü
erişilebilir bırakmalıdır. Sayfalar arasında gezinme imkânı ile çakışan değişiklik
işlemlerine izin verilmesi ayrı kontrollerdir. Yenileme/yeniden bağlantı sonrasında
açık talimatlar ve işlem kimliği erişilebilir kalır.

Lisans doğrulama politikası bu sözleşmeyle değişmez: D-039'dan beri kullanımdaki
panel yaklaşık saatte bir kontrol eder ve bir başarılı kontrol çevrimdışı en çok
yedi gün geçerlidir (D-047 otuz günü ve koruma durumunu onaylar; henüz
uygulanmadı). Önce türlerle ayrılmış kararları ve kurtarma yeteneklerini fiilen
uygulanan politikayla uyumlu hale getir; erişim hatalarını gizlemek için lisansın
geçerli sayıldığı süreyi sessizce uzatma. Geçmişteki ve güncel politika
[MEMBERSHIP_LICENSING.tr.md](MEMBERSHIP_LICENSING.tr.md) belgesinde uzlaştırıldı
(30 Ekim 2026). *(2026-11-14 düzeltmesi: bu paragraf alpha.64'ten D-039'a kadarki
"bir dakikalık" kuralı yazıyordu.)*

## Uygulama sırası ve tamamlanma kanıtı

Bunlar yapılacak işlerdir, tamamlanmış kutular değildir. Uçtan uca doğrulanabilir
dar kapsamlı adımları tercih et; ürünü tek seferde baştan yazma.

| Öncelik | Çıktı | Gerekli kabul kanıtı |
|---|---|---|
| P0.1 | Gerçek önceki sürüm çıktısıyla yeniden üretilebilir yerel yükseltme/otomatik geri alma tatbikatı; işlem kanıtının bağımsız yakalanması. | Önce yayımlanmış dosyalarla tek kullanımlık sanal makinelerde bilinen bir başarısız yaşam döngüsünü yeniden üret. Test, geri yükleme gövdesini gerçekten çalıştırmalı, hizmetleri yeniden başlatmalı ve sonucu incelemelidir. Taklit systemctl veya yalnız başarı döndüren bir alt süreç yeterli değildir. |
| P0.2 | Türlerle ayrılmış erişim/gözlem ve Agent ile adayın başlamasından bağımsız, kimlik doğrulamalı kurtarma/durum yolu. | İlk başlangıçta ve işlem sırasında Agent'ın kullanılamaması; lisans doğrulayıcısının mevcut süreden uzun kullanılamaması; sayfa yenileme ve üst katman yükleme hatası. Aynı işlem görünür kalır; ek değişikliğe veya yeni yetkiye izin verilmez. |
| P0.3 | Kararlı kurtarma manifesti/yürütücüsü ve açık güncelleme aşamaları. | Her aşamada ve geri alma sırasında hata uygula; kurtarma sürecini öldür veya sistemi yeniden başlat. Geliştiriciye özel script olmadan desteklenen son durum ve kurtarılabilir erişimi doğrula. Etkinleştirmeden önce eski snapshot uyumluluğunu kanıtla. |
| P0.4 | Ortak DNS/TLS dosya sözleşmeleri ve desteklenen geçişler. | Gerçek eski/yeni sertifika düzenleme, yenileme, kayıt ekleme/düzenleme/silme, snapshot ve geri yükleme üreticileri birlikte çalışır. Olağan revizyon değişiklikleri geçer; değişen sahip yetkisi, bozuk kanıt ve sahibin düzenlemeleri doğru sınırda reddedilir. |
| P0.5 | Bağımsız yenileme ve hizmetlerin açılışta çalışması. | Yönetim durdurulmuşken veya sistemde yokken DNS primary/secondary aktarımı, web isteği, veritabanı işlemi, posta teslimi/kimlik doğrulaması, cron, sertifika yenileme ve yeniden başlatma sonrası güvenlik duvarı; desteklendiği söylenen her birleşimde çalışır. |

### Kabul takibi ve değişiklik koşulları

Yukarıdaki P0 kimlikleri, takip edilen iş kalemleridir. Özet 26 Eylül'de gözden geçirildi; aşağıdaki tarihli deney notları kendi kapsamlarını korur. [Güncel yol haritası](../ROADMAP.tr.md#neredeyiz--26-eylül-2026), kalan işleri ve bağımlılık sırasını bir araya getirir:

| İş | Kayıtlı durum | Tamamlanma kanıtı |
|---|---|---|
| P0.1 | Kısmi — Arch ve Debian’da bir kontrol noktasında gerçek eski sürüme dönüş geçti | [Birim geçişi kabulü](../deploy/e2e/release-recovery/UNIT-TRANSITION.tr.md), SIGKILL sonrası gerçek geri yüklemeyi ve çalışan eski dosyaları kaydeder. Geniş hata/hizmet matrisi, tutarlı veritabanı içeriği ve imzalı aday kabulü hâlâ açıktır. |
| P0.2 | Kısmi — türlenmiş erişim, Agent bağımsız başlangıç gözlemi ve yerel kurtarma girişi uygulandı | [Erişim/gözlem kabulü](RECOVERY-ACCESS.tr.md) ve [bağımsız kurtarma ortamı](RECOVERY-RUNTIME.tr.md). Root/sudo durum ve kurtarma yolu Panel/Agent başlangıcına veya lisansa bağlı değildir. [Yerel AJ](../deploy/e2e/release-recovery/BOUND-WORKER.tr.md), tek kullanımlık Debian şema42→42 deneyinde gerçek worker sonlandırmasını, otomatik kurtarma sırasında yeniden başlatmayı, doğrulanmış geri almayı ve CLI/kimlik doğrulamalı HTTP/tarayıcı nihai sonuçlarının eşleşmesini kanıtlar. [Yerel AK](../deploy/e2e/release-recovery/BOOT-WAIT.tr.md), gerçek `starting` yönlendirmesini root CLI üzerinde ve aynı isteğin zamanlayıcıyla geri almaya ulaşmasını da kanıtlar. Diğer beklemeler, önceden bilinen hatanın gerçek beklemede korunması, beklerken HTTP/tarayıcı erişimi, arayüzden güncelleme başlatma, üretim imzası ve tam kesinti/erişim matrisi açıktır. |
| P0.3 | Kısmi — bağımsız kod/veri, atomik yayın ve seçili gerçek kurtarma SIGKILL/reboot sınırları geçti | [Bağımsız çalışma ortamı](../deploy/e2e/release-recovery/INDEPENDENT-RUNTIME.tr.md) ve [veri kabulü](../deploy/e2e/release-recovery/RECOVERY-MATERIAL.tr.md): saklanan adayın üç dosyası yokken Arch payload_restored SIGKILL ve Debian runtime_verified reboot aynı geri almayı otomatik tamamladı. Seçili kit geçişinin ayrı [kaynak sözleşmesi](RECOVERY-RUNTIME-PROMOTION.tr.md) ve [gerçek sistem kabul kaydı](../deploy/e2e/release-recovery/RUNTIME-PROMOTION.tr.md) vardır; Ayrı Arch/Debian deneyleri, başlatıcı geçişindeki kesintiden sonra sahip devamını ve kit geçişinden sonra otomatik uygulama geri almasını kanıtlar. Önceki başarısız deneyler kayıtlı kalır; bu sınırlı sonuçlar P0.3’ü kapatmaz. [İleri tamamlama verisi v2](RECOVERY-FORWARD-COMPLETION.tr.md), veritabanı hazır kontrol noktasından sonra üç saklanan aday dosyası yokken [sınırlı Arch/Debian gerçek sistem kabulüne](../deploy/e2e/release-recovery/FORWARD-COMPLETION.tr.md) sahiptir. [Ayrı kopyada veritabanı dönüşümü v3](RECOVERY-ISOLATED-DATABASE.tr.md), aday ayrı kopyayı dönüştürürken normal güncellemeyi active tutar; bağımsız doğrulamadan sonra atomik yayımlar. [Sınırlı gerçek Q/R kabulü](../deploy/e2e/release-recovery/ISOLATED-DATABASE.tr.md), gerçek Alpha64/schema38 başlangıcını kapsar: Arch ilk DB çalışma kopyasını koruyarak otomatik geri alır; Debian gerçek 38→42 dönüşümünü ve saklanan üç aday dosyasının kaybını otomatik tamamlar. Son kaynağa ait ayrı R kanıtı, 55 tablonun eski satırlarını ve yayın kayıtlarını doğrular. Ayrı [gerçek WAL kesintisi kanıtı](../deploy/e2e/release-recovery/NATIVE-WAL.tr.md), Debian ve Arch üzerinde dolu schema38 verisiyle tek bir fiziksel, commit edilmemiş yazma sınırını ve ardından aynı işlemin otomatik geri alınmasını kaydeder. WAL kanıtı tek başına dolu domain verisinin başarılı 38→42 dönüşümünü kanıtlamaz. Sonraki [gerçek exchange kabulü](../deploy/e2e/release-recovery/NATIVE-DATABASE-EXCHANGE.tr.md), Arch U ve Debian W üzerinde değiştirilen çiftte bu dönüşümü ve yayın makbuzundan önce ters exchange ile otomatik geri almayı doğrular; 55 eski tablo ve kesinti anındaki bütün satırlar korunur. Önceki belirsiz Debian U/V denemeleri kayıtlı kalır. Ayrı [Debian X iki kesintili kabulü](../deploy/e2e/release-recovery/NATIVE-EXCHANGE-RECOVERY.tr.md), gerçek exchange kesintisinden sonra yerel geri almayı payload_restored noktasında VM yeniden başlatmasıyla keser. İlk açılış denemesi systemd starting durumundayken başarısız olur; mevcut zamanlayıcı tekrar çalışıp aynı geri almayı tamamlar ve kesinti anındaki 99 satır korunur. Başarısız deneme saklanır. Bu sonunda otomatik kurtarma kanıtıdır; kesintisiz hizmet veya güç kaybı dayanıklılığı değildir. Sonraki [Arch Z kabulü](../deploy/e2e/release-recovery/NATIVE-EXCHANGE-RECOVERY.tr.md#z-arch-gerçek-sistem-kabulü), aynı iki kesinti sınırını geçer: erken açılıştaki iki hata korunur, mevcut zamanlayıcı aynı geri almayı tamamlar ve 100 eski satır değişmeden kalır. Z, başlangıçtaki çekirdek paketi yükseltmesini ve yeniden başlatma sonrasındaki farklı çalışan çekirdeği de kaydeder; güvenlik duvarı/VPN hazır oluşu iddia edilmez. Önceki Y hazırlık hatası korunur ve gerçek kesinti deneyi sayılmaz. Kalan arıza/gerçek hizmet matrisi kapanmaz. [WAL ve dolu SQL deney önkoşulları](../deploy/e2e/release-recovery/WAL-FIXTURE.tr.md), kontrollü yazıcı ve özel kopya testlerini ayrı tutar; gerçek sistem kabulü değildir. Önceki v2 deneyleri bu yeni sınırı kanıtlamaz. Tam aşama matrisi, imzalı kabul, eksik yedek veri bağımsızlığı, metadata geçişleri ve temizleme açıktır. |
| P0.4 | Kısmi - ortak DNS/TLS sözleşmeleri ve bağımsız DNS gözlemi; seçili Agent aracılı kurtarma ve sınırlı korumalı sahip CLI ters işlem kanıtları | [Posta sözleşmesi](MAIL-CERTIFICATE-ARTIFACT.md), [DNS sözleşmesi](DNS-ENGINE-ARTIFACT.md) ve [DNS deney dizini](../deploy/e2e/dns-kill-matrix/README.md) üretici, sahip değişikliği ve arıza kanıtlarının kesin kapsamını korur. Yetkili üst bölge varken [BIND V3 silme](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-V3-DELETION-TERMINAL-20260926.md) geçti. Debian sahip CLI kanıtı harici PowerDNS devralmasını, yönetilen PowerDNS-BIND geçişi geri almasını ve statik bir çalışan-BIND devralma geri almasını kapsar. Diğer ters işlem türleri ve platform/topoloji varyantları, bu dilimlerin dışındaki kesintili yerel temizlik, bütün üretici/geri yükleme geçişleri, üst bölgesiz ikincilde silme kanıtı ve tam DNS arıza matrisi açıktır. P0.4 açık kalır. |
| P0.5 | Kısmi — sınırlı güvenlik duvarı/posta bağımsızlığı ve yeniden açılışta yerel DNS hizmeti | [Güvenlik duvarı](../deploy/e2e/release-recovery/FIREWALL-UPDATE.md), [yönetimsiz posta devreye alma](../deploy/e2e/release-recovery/MAIL-ENROLLMENT-MANAGEMENT-ABSENT-BE.json), [tek PowerDNS açılışı](../deploy/e2e/dns-kill-matrix/NATIVE-PDNS-MANAGEMENT-ABSENT-BOOT-20260925.md) ve [BIND çifti kesinti/açılışı](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-PAIR-TARGET-STAGED-20260926.md) sınırlı kanıt sağlar. Tam gerçek sihirbaz/devreye alma kabulü, eski uygulamaya geri alma uyumu, farklı DNS motoru birleşimleri, Arch posta ve tam hizmet/yönetimsiz çalışma matrisi açık. Yönetimin devre dışı olması, çalıştırılabilir dosyaların yokluğu ve tam kaldırma ayrı koşullardır; genel kaldırma desteği iddia edilmez. |

P0.4 gerçek DNS kesinti kanıtına, gerçek yönetilen PowerDNS kaynağıyla beş tek sunuculu BIND hücresi eklendi: source-stopped/before-write, source-stopped/after-write, target-started/after-write, rolled-back/before-write ve rolled-back/after-write. Temiz Debian 13 deneylerinin her biri 137 ile öldürmeyi, aynı isteğin Agent aracılığıyla BIND durumuna toparlanmasını, yetkili UDP/TCP DNS yanıtlarını ve kurtarma sonrasında 30 saniye Agent/Panel/DNS sağlığını doğruladı. [DNS kesinti matrisi raporları](../deploy/e2e/dns-kill-matrix/README.md) kapsamı ve dosya özetlerini verir. Kalıcı DNS geçiş günlüğü v1 ve kurtarma gözlemi v1 değişmedi. Bu beş hücre, geçiş sırasında kesintisiz DNS, çift sunucu, yeniden başlatma/güç kaybı, sunucu sahibi değişikliği veya Agent bağımsız ters işlem kanıtı değildir; P0.4 ve kalan çalıştırılabilir matris açıktır.

Yaşam döngüsünü, kalıcı kanıtı, erişim koşullarını, kurtarmayı veya yerel hizmet
sahipliğini değiştiren her PR; etkilenen P0 işlerini/değişmezleri, önceki/sonraki
davranışı, uyumluluk ve geri alma etkilerini, tam kabul kanıtını belirtmelidir.
Burada listelenen kanıt olmadan bir değişiklik P0 işini tamamlandı sayamaz. Yerel
ortamdaki hata kapsamının eksik olması, yaşam döngüsünün hatalara dayanıklılığının
desteklendiği iddiasını engeller. Acil düzeltmeler; olayı, dar kapsamda etkilenen
sözleşmeyi, testleri ve kalan riskleri PR'da ve sürüm notlarında kaydetmelidir;
çözülmemiş takip kalemleri açık kalır. Bu elle yapılan inceleme koşulu şu andan
itibaren zorunludur; yaşam döngüsünün tamamını kapsayan otomatik CI kapısı henüz
oluşturulmamıştır.

Yeni özellik geliştirme, bu çözülmemiş temel işleri atlamak için kullanılamaz.
Acil bir olay düzeltmesi dar kapsamlı kanıtları ve sınırlarıyla yine
yayımlanabilir, ancak temelin tamamlandığı anlamına gelemez. Alpha80 böyle sınırlı
bir düzeltmedir; sözleşmenin tamamının kanıtı değildir.

[Systemd geçişi düzeltmesi](RECOVERY-RUNTIME.tr.md#işletim-sistemi-geçişinde-kurtarmayı-erteleme),
süre sınırı olan başlatma ertelemesiyle aynı bekleyen işlemi ve önceki hata kanıtını
korur. Salt-okur son doğrulamanın bekleyen işaretçiler için kurtarma başlatmasını da
engeller. Yerel sözleşmeler geçti. Yeni
[AB Arch deneyi](../deploy/e2e/release-recovery/NATIVE-EXCHANGE-RECOVERY.tr.md), iki
açılış ertelemesinden sonra aynı işlemin otomatik geri alındığını, açılış sonrası
sıfır kurtarma hatasını ve 55 tablodaki 102 eski satırın korunduğunu doğrular.
Ayrı [AD Debian deneyi](../deploy/e2e/release-recovery/NATIVE-EXCHANGE-RECOVERY.tr.md),
bir açılış ertelemesini, aynı işlemin otomatik geri alınmasını, açılış sonrası
sıfır kurtarma hatasını ve 55 tablodaki 100 eski satırın korunmasını doğrular.
Değişen yürütücünün bu Debian kabul sınırı kapanır; P0.1–P0.3 bütünüyle kapanmaz.
Tarayıcıdaki bekleme açıklaması [uyumlu ek gözlemle](RECOVERY-ACCESS.tr.md) uygulandı;
yeni gerçek worker→arayüz bağı kabulü ve geniş matris açıktır. Önceki X/Z hataları,
belirsiz AA sonucu ve yalnız hazırlıkta duran AC korunur.

[Kalıcı deneme sınırı](RECOVERY-DISPATCH-BUDGET.tr.md), snapshot başına
üç otomatik hak ve açık sahip devamıyla sınırsız alt işlem tekrarı açığını giderir.
Shell/Go sözleşmeleri geçti. Sınırlı AL kabulü aşağıda kaydedilmiştir; yayın
sınırındaki kesintiler ve tarayıcıya özel yönlendirme P0.2/P0.3 altında açıktır.
Önceki AJ/AK kanıtı yeni politikayı doğrulamaz.

## Hata matrisi

Sanal makine test düzeneği, gerçek durum içeren yayımlanmış bir kurulumdan
başlamalıdır: kayıtlarla dolu DNS kataloğu ve yerel secondary; geçmişi korunmuş,
düzenlenmiş ve yenilenmiş sertifikalar; gerçek bir panel veritabanı; çalışan örnek
hizmetler; yerel yenileme zamanlamaları. Her kalıcı kontrol noktasından önce/sonra
hata, süreç sonlandırma, yeniden başlatma, disk yazma hatası, paket kilidi
çekişmesi, Agent/API kaybı, lisans/DNS sağlayıcısının kullanılamaması, sahibin
düzenlemeleri ve güncellemeyle eşzamanlı TLS yenilemesi durumlarında güncelleme ve
geri almayı çalıştır. Hem olağan arayüz akışını hem de desteklenen sunucu sahibi
kurtarmasını kapsa.

Her durumda tam sürümleri, aşama/işlem kimliklerini, oluşturulan hatayı, kurulu
dosyaları, veritabanı ve hizmet kanıtlarını, yönetim/kurtarma erişilebilirliğini,
zamanlayıcıları/birimleri, sahibin değişikliklerini ve nihai sonucu kaydet.
Denetimler; yinelenen değişiklik, kaybolan kanıt veya sahibin sonraki değişikliğinin
kaybı, yanlış tamamlanma bildirimi ve ilgisiz hizmetlerin yaşam döngüsünde değişiklik
olmadığını kontrol etmelidir. Gerekli kanıtı elde edemeyen test geçmiş sayılmaz;
sonucu belirsizdir. Kurtarma süresi sınırları, desteklenen her işlem için ölçülüp
belirlenmelidir; evrensel bir kesintisizlik garantisi uydurulamaz.

## Bu inceleme şimdi neyi değiştiriyor?

Anayasa, D-025 ve ürün ilkeleri bu gereksinimleri açıkça tanımlıyor ve çelişen
eski ifadeleri gideriyor. İlk kaynak denetimi ve tamamlanma matrisi yapılacak işi
belirledi; yukarıdaki kabul takibi sonraki uygulamaları ve kanıtlarını kaydeder.
Bağımsız kurtarma yürütücüsü ve erişim yolu artık sınırlı kapsamda uygulanmıştır.
Bunların tam kabulü, dosya şeması geçişi ve yerel yenileme geçişi açık P0 işleridir.
Sunucu sahibinin uyguladığı Frankfurt geri alması ve Alpha80 olay düzeltmeleri,
olay ve sürüm notlarında ayrı kaydedilir.

[Debian AL deneme sınırı kabulü](../deploy/e2e/release-recovery/DISPATCH-BUDGET.tr.md),
yeni kitin yeniden başlatmaya rağmen üç kesilmiş girişimi koruduğunu, otomatik
kurtarmayı durdurduğunu ve tek açık sahip tekrarıyla aynı geri almayı tamamladığını
kanıtlar. Yayın sınırındaki güç kaybı, tarayıcı yönlendirmesi ve kalan P0.2/P0.3
matrisi açıktır.

[Arch AN kabulü](../deploy/e2e/release-recovery/DISPATCH-BUDGET.tr.md#arch-an-kabulü),
AL ile aynı adayda üç otomatik deneme sınırı ve açık kullanıcı komutuyla devam
sınırını doğrular. Önceki AM gözlemci hatası sonuçsuz olarak korunur. Birden çok
açılış bekleme yayını, tek kaydın değişmeden korunmasından ayrılır. Yalnız bu
Arch vakası kapanır; yayın anındaki güç kaybı, tarayıcı yönlendirmesi ve bütün
P0.2/P0.3 kabul kapsamı açık kalır.

[Otomatik kurtarma durma yönlendirmesi](RECOVERY-DISPATCH-BUDGET.tr.md#uyumlu-durma-yönlendirmesi-2026-09-22)
için uyumlu üretici/okuyucu sözleşmesi ve çift dilli UI/CLI davranışı eklendi.
Yerel katmanlar arası ve tarayıcı testleri geçti. Bu, P0.2'yi kapatmaz: yeni
bilginin gerçek yerel yürütücüden tarayıcıya kabulü ve Panel durmuşken doğrulanmış
erişim hâlâ kanıtlanmalıdır. AL/AN sonuçları bu yeni özelliğin kanıtı sayılmaz.

[Debian AO yerel kabulü](../deploy/e2e/release-recovery/DISPATCH-BUDGET.tr.md#debian-ao-yerel-durma-yönlendirmesi)
yeni durma kaydının üç gerçek kesintiden sonra seçili CLI'a TR/EN ulaştığını ve
tek kullanıcı devamıyla doğrulanan geri almanın eski durma kaydından üstün olduğunu
kanıtlar. Eski uygulamalar geri yüklenir; sonrasında yetkili HTTP aynı sonucu verir.
Debian'da yeni kayıttan CLI'a kabul kapanır; Panel durmuşken tarayıcı erişimi ve
tüm P0.2/P0.3 matrisi açık kalır.


[Debian AP bağımsız tarayıcı kabulü](../deploy/e2e/release-recovery/DISPATCH-BUDGET.md#debian-ap-independent-owner-browser-acceptance)
Panel ve Agent kapalıyken kurulu kurtarma okuyucusunu doğruladı. Kullanıcının
SSH tüneli, gerçek işlemin duraklama bilgisini geçici kodla EN/TR masaüstü ve
mobil tarayıcıya sundu; otomatik deneme kayıtları değişmedi. Ardından desteklenen
kullanıcı devamı eski servisleri geri getirdi; CLI ve yetkili HTTP sonucu eşleşti.
Yalnız bu Debian yedek erişim sınırı kapandı. Normal adresten otomatik erişim,
Arch/eski başlatıcı uyumu ve P0.2/P0.3'ün kalan hata matrisi açık. Önceki yalnız
yerel test sınırı bu AP vakası için aşıldı; tüm erişim kabulü tamamlanmış sayılmaz.


[Debian AR kullanıcı kurtarması kesinti kabulü](../deploy/e2e/release-recovery/DISPATCH-BUDGET.md#debian-ar-interrupted-owner-continuation)
kabul kaydından sonra kesilen kullanıcı kurtarmasının otomatik sayacı yenilemeden
durakladığını ve ikinci açık kullanıcı komutuyla aynı geri almanın tamamlandığını
doğruladı. İki kullanıcı ve üç otomatik deneme kaydı korundu; eski sürümün
çalışan süreçleri ile yetkili HTTP/CLI sonucu eşleşti. Yalnız bu Debian kabul
sınırı kapandı. Başarısız devam, Arch, diğer checkpoint'ler ve P0.3'ün kalan
matrisi açık.

Arch AU, gerçek güncellemede yeni firewall unit’i yayımlandıktan sonraki kesintiyi, otomatik geri almayı ve yeni açılışı doğruladı. [Kanıt ve sınırlar](../deploy/e2e/release-recovery/FIREWALL-UPDATE.md#arch-automatic-rollback-and-boot-au). Arch başarılı ileri güncelleme deneyi ve P0.5 bütünü açıktır. Eski Agent’ın geçici platform tespit hatasını kalıcı güncelleme reddi olarak saklaması ayrı bir P0.2 düzeltmesi gerektirir; test Agent’ını yeniden başlatmak bu kabul maddesini kapatmaz.

[Güncel platform gözlemi](UPDATE-PLATFORM-OBSERVATION.md), AU deneyinde bulunan süreç boyu ret önbelleğini düzeltir. Aynı süreçte bekleme/hazır geçişi ve sonradan geçersiz olan önkoşulun Start işlemini engellemesi race testlerinden geçti. Kalıcı şema değişikliği veya otomatik güncelleme tekrarı yoktur. Yeni adayla gerçek açılış/kabul deneyi ve P0.2 geneli açıktır.

[Ortak mail sertifika v1 sözleşmesi](MAIL-CERTIFICATE-ARTIFACT.md), kayıt/bekleyen yenileme/lineage ayrıştırmasını ve sertifika doğrulamasını Agent dışına taşır. Gerçek Alpha81 üreticisinin byte’ları yeni ortak ve Agent okuyucularında aynen korunur. Bu P0.4/P0.5 temel adımıdır; bağımsız yenileme tüketicisi, hook geçişi ve yönetim programları yokken gerçek yenileme kabulü açıktır.

[Ortak dosya okuyucusu](MAIL-CERTIFICATE-ARTIFACT.md#shared-descriptor-reader), Agent’ın gerçek mail sertifika okumalarında kullanılır. Eski dosya güven kuralları korunur; okuma sırasında sahibin değiştirdiği seçim geri yazılmadan reddedilir. Bağımsız yayın/yeniden yükleme ve Agent yokken yenileme kabulü açıktır; yeni kalıcı şema veya kurulu sistem geçişi yoktur.

[Arch AV ileri güncelleme ve açılış kanıtı](../deploy/e2e/release-recovery/PLATFORM-UPDATE-AV.md)
aynı aday yardımcı/birim, sahip etkinleştirme durumu, politika, ilgisiz tablo ve
HTTPS korunarak geçti. Yeni Agent, açılıştaki geçici ret sonrası aynı PID ve
süreç kimliğiyle hazır kontrol sonucu verdi. Bu sınırlı kabul tamamlandı;
P0.2/P0.3/P0.5 matrisi, üretim arayüzü/imza güveni ve bağımsız yenileme açık.

[Ortak sertifika yayınlama kilidi](MAIL-CERTIFICATE-ARTIFACT.md#shared-publication-exclusion)
eski sabit flock kimliğini korur; sınırlı beklemeyi destekler ve değiştirilmiş
kilidi izinlerini düzeltmeden reddeder. Agent ortak kodu kullanıyor; ayrı süreçle
kilitleme ve süreç kesintisi testleri geçti. Yerel yenileme, dış mutasyon kilidi,
hook geçişi ve yönetim yokken kabul P0.4/P0.5 kapsamında açık kalıyor.

[Ortak yerel Certbot okuyucusu](MAIL-CERTIFICATE-ARTIFACT.md#shared-native-certbot-source-reader)
gerçek Agent panel/mail yollarında aynı sınırlı live/archive okumasını kullanır.
Zincir, süre ve amaç denetimleri çağıranda korunur; mevcut olumsuz kaynak testleri
geçti. Yerel yenileme hook'u ve yönetim yokken kabul henüz tamamlanmadı.


[AX mail kabul deneyi](../deploy/e2e/release-recovery/MAIL-CONTRACT-AX.md), gerçek
servislerle ortak sözleşme üzerinden yenilemeyi, Debian yeniden başlatmasından
sonra TLS'nin korunmasını ve tamamlanmış yenileme tekrarında sahibin sertifika
seçimiyle bekleyen işin korunmasını doğruladı. P0.4/P0.5 kısmen kanıtlıdır:
yenileme hâlâ Agent kodunu kullanıyor; bağımsız yardımcının yetkilendirilmesi,
tekrar denemesi, hook geçişi ve panel kaldırma kabulü açıktır. Kurulu kullanıcı
panelinde değişiklik yapılmadı.


[Kabul edilmiş mail TLS planı](MAIL-CERTIFICATE-ARTIFACT.md#shared-accepted-mail-tls-plan)
Agent üreticisi ve kurtarma okuyucusunun kullandığı tek v1 sözleşmeye taşındı.
Gerçek Alpha81 üreticisinin boş/SNI kayıtları aynen korunuyor. Kabul edilmiş
planı okumak güncel sağlığı kanıtlamaz ve yeni yardımcıya değişiklik yetkisi
vermez; bağımsız yenileme işlemi ve gerçek sistem kabulü açıktır.


[Ortak mail sertifikası yayını](MAIL-CERTIFICATE-ARTIFACT.md#shared-immutable-publication)
Agent üreticisi tarafından kullanılıyor; hazırlanan dosyalarda ve sertifika
seçiminde gözlenen sahip değişikliklerini koruyor.
[AY gerçek sistem deneyi](../deploy/e2e/release-recovery/MAIL-CONTRACT-AY.md), bu
üretici ve ortak kabul edilmiş plan okuyucusuyla yenilemeyi, yeniden başlatmayı
ve sahip değişikliği sonrası tekrarı doğruladı. Şema geçişi veya bağımsız
yenileme yardımcısı iddiası yok; Agent işlem/kurtarma ve servis uyarlaması
hâlâ gerekli.


[Mail kurtarma temizliği](MAIL-CERTIFICATE-ARTIFACT.md#recovery-cleanup-shares-the-artifact-contract)
artık yalnız makbuz eşleşmesine değil, ortak tam nesil doğrulamasına dayanıyor.
Gözlenen sahip değişiklikleri, seçili nesiller ve ek dosyalar korunur. Bileşen
ve yarış testleri P0.4'ü ilerletir; yeni gerçek sistem kesintili kurtarma veya
bağımsız yenileme kabulü iddiası yoktur.


[Korunan AY sahibin incelemesiyle temizlik deneyi](../deploy/e2e/release-recovery/MAIL-CLEANUP-AY.md)
ortak temizliği gerçek dosya ve mail servisleriyle doğruladı: sahip dosyaları
korunur; sahibi çatışmayı açıkça giderince aynı işlemin hazırlığı temizlenir;
mail ve diğer bekleyen yenileme korunur. Kontrollü tamamlanmamış hazırlık deneyi,
çökme/açılış kurtarmasını veya P0.4/P0.5'in tamamını kanıtlamaz.


[Ortak sunucu kilidi](HOST-MUTATION-EXCLUSION.tr.md), gerçek Agent ve ayrı
kurtarma denetleyicisinde kullanılır. FIFO'da beklemeden veya dosyayı düzeltmeden
sahip değişikliklerini reddeder; mevcut dış flock kimliğini korur. Yerel süreç
ve kurtarma denetleyicisi testleri geçti. Bağımsız yenileme yetkisi/geçici
dizin kurulumu ve P0.3-P0.5'in tam kabul matrisi açıktır.


[Yerel mail yapılandırma sözleşmesi](MAIL-CERTIFICATE-ARTIFACT.md#shared-native-mail-configuration-contract),
gerçek Agent üreticileri ve kalıcı plan karşılaştırmasında paylaşılır. Alpha81
çıktı uyumluluğu, sahip değişiklikleri ve eksik gözlem testleri geçti. Bu
P0.4 ilerlemesidir; yapılandırma eşleşmesi yenileme yetkisi veya hizmet sağlığı
değildir. Agent'tan bağımsız yenileme ve P0.5'in tam kabul matrisi açıktır.


Dovecot lehçesi artık başarılı sürüm gözlemiyle doğrulanır; boş, bozuk
ve başarısız gözlem 2.4 sayılmaz. Desteklenmeyen sürüm ayrı reddedilir.
TLS önkoşulu dosya/snapshot değişikliğinden önce durur; sanal posta yazıcısı
ve kalıcı plan doğrulaması da doğrulanmış lehçe gerektirir. Mail race testleri
ve vet geçti; bu kaynak aşamasında native kabul ve bağımsız yenileme açıktır.


[Sonraki AY yerel sürüm gözlemi kabulü](../deploy/e2e/release-recovery/MAIL-DIALECT-AY.md)
paylaşılan ana makine kilidini ve yerel plan geri okumasını tam kaynak
sürümüyle doğrular. Gerçek hata veren sürüm komutu yapılandırmayı
değiştirmeden durur; yapılandırma, işlem kaydı, bekleyen yenileme ve
güvenilir SMTP/IMAP sertifikası korunur. Bağımsız yenileme, tüm etkin
yerel yapılandırma doğrulaması ve çökme kurtarması açık kalır.


[Ortak hizmet işlem defteri](SERVICE-MUTATION-LEDGER.md), Agent üreticisini
ve bağımsız kurtarma okuyucusunu aynı v1 sözleşmesine bağlar; yayın
makbuzları ve aktif işaretçi kuralları birlikte korunur. Eski üretici
baytları uyumluluk örneğidir; okunamayacak büyüklükte kayıt dosyaya
hazırlanmadan reddedilir. P0.3/P0.4 ilerler; bu tek başına sunucunun boşta
olduğunu veya bağımsız yenileme ve kesinti kabulünün bittiğini kanıtlamaz.

### Posta yenilemesinde yayın öncesi gözlem (2026-09-22)

[Mevcut yapılandırma kontrolü](MAIL-RENEWAL-OBSERVATION.md), ortak salt-okur
gözlemi ilk sertifika yayınına ve kuyruktaki yenilemeye bağlar. Sahibin
ayarlarıyla uyuşmazlık veya belirsiz gözlem sertifika hazırlanmadan durur;
bekleyen kaynak ve mevcut ayarlar korunur. Kalıcı şema değişmez. Yayından
sonraki sahip değişikliklerini koruyan kurtarma ve bağımsız yenileme açıktır;
bu sınırlı değişiklik P0.4/P0.5'i tamamlamaz.

### Posta yenilemesinin işlem yetkisi (2026-09-22)

Kuyruktaki yenileme artık genel kurtarma yöneticisi yerine
[dar kapsamlı yöneticiyi](MAIL-RENEWAL-OBSERVATION.md#scoped-unattended-admission-2026-09-22)
kullanır. Başka işi kurtaramaz, kayıtlarını temizleyemez, kesilen işi
başarısız varsayamaz veya başka sahibin eski işlemini devralamaz. Aynı
host/yayın kilitleri ve v1 işlem defteri korunur. Bu, P0.5 yetki ayrımını
ilerletir; bağımsız yenileme programını veya kesintili yerel kurtarma
kabulünü tamamlamaz.

### Posta sertifikasını devreye alma sınırı (2026-09-22)

Dar kapsamlı yenileme ve seçilmiş sürümün tam işlem kimliğiyle kurtarılması
[yalnız yeniden yükleme yolunu](MAIL-RENEWAL-OBSERVATION.md#reload-only-renewal-and-selected-version-recovery-2026-09-22)
kullanır. Güncel ayarlar ve çalışan servisler doğrulanır; kullanıcının
ayarları yeniden yazılmaz ve durdurduğu servis başlatılmaz. V1 kayıtları değişmez.
İlk kurulum geçişinin yeterli önceki durum kanıtı olmadan kesilmesi, açık bir
kullanıcı kurtarma gereksinimidir. Bağımsız yenileme ve P0.4/P0.5 kabulü tamamlanmadı.


BB yerel posta deneyi; yalnız yeniden yükleme ile yenilemeyi, yeniden
başlatma sonrası SMTP/IMAP hizmetini ve kontrollü yayımlama hatasından
sonra kullanıcı uyuşmazlığı giderdiğinde aynı işlemin kurtarılmasını
doğruladı. Kullanıcı ayarları ve belirsiz etkinleştirme kanıtı korundu.
[Sınırlı kanıt](../deploy/e2e/release-recovery/MAIL-CONTRACT-BB.md),
P0.3/P0.4/P0.5 tamamlandı veya bağımsız yenileme/güç kesintisi
kurtarması kanıtlandı anlamına gelmez.


Bekleyen posta yenilemesi ancak ortak işlem/yayımlama kilitleri altında,
seçili sertifikanın tam işlemine ait başarılı kalıcı yayımlama kaydıyla
silinir. Sertifika eşleşmesi tek başına yeterli değildir; yarım işlem,
belirsiz kanıt ve daha yeni kuyruk korunur. Şema değişikliği veya örtülü
genel kurtarma yoktur. P0.3/P0.5 ve ayrı izlenen yerel kabul işleri açıktır.


[Bağımsız posta yenileme girişi](MAIL-RENEWAL-EXECUTOR.md), ortak uygulamayı
kullanarak yalnız sınırlı kuyruk/işleme ve posta servislerini okuma/yeniden
yükleme eylemlerini sunar. Kurulu hizmet, hook veya unit değişikliği yapılmaz.
Kayıt, kalıcı sahiplik/runtime, yerel kabul ve yarım yenilemenin bağımsız
kurtarılması P0.3/P0.5 kapsamında ayrı ve açıktır.

### Yerel posta yenilemesi için önceki durum kaydı (2026-09-22)

P0.3/P0.5 için [geçiş ve önceki durum sözleşmesi](MAIL-RENEWAL-KIT.md#native-enrollment-before-image-contract-2026-09-22)
eklendi. Gerçek kalıtılmış kilit ve SIGKILL kullanan bileşen testleri yerel
dosyaları ve sahip değişikliği kanıtlarını korur. Bu yalnız hazırlık bileşenidir;
üretimden çağrılma, zamanlayıcıyı devreye alma ve geri alma henüz açılmadı.
Tam yerel güncelleme ve güç kesintisi kabulü açık kalır.

### Yerel posta dosyalarının geri alınması (2026-09-22)

[Özel dosya geçişi sözleşmesi](MAIL-RENEWAL-KIT.md#native-file-transition-and-inverse-exchange-2026-09-22),
P0.3/P0.5 için kalıcı dosya kimliklerini, saklanan eski dosyaları ve yönü
sabitlenmiş geri alma niyetini ekler. Süreç kesintisi testleri yayımı, geri almayı
ve geri almanın yeniden kesilmesini kapsar. Üretimde zamanlayıcıyı devreye alma,
kurtarma bağlantısı, kaldırma ve tam yerel güncelleme/iş yükü matrisi açıktır.

[Debian BE yüklü zamanlayıcı kabulü](../deploy/e2e/release-recovery/MAIL-LOADED-BE.md),
gerçek systemd yeniden yüklemesini iki yönde, iki süreç kesintisini ve aynı işlemin
geri alınmasını doğrular. Gerçek ExecStart nesilleri, zamanlayıcı tercihi ve
posta hizmetleri kontrol edildi. İlk kurulum, üretimden çağırma, eski uygulama
sürümüne dönüş uyumu ve güç kesintisi kabulü açık kalır.

### Başarısız posta yenilemesinin tekrar kabulü (2026-09-22)

P0.3/P0.5: Sonucu başarısız kaydedilmiş yenilemenin otomatik tekrarı, güncel defter
kilit altında okunarak v1 Attempt sayacı üzerinden sınırlandırılır. Üç otomatik
denemeden sonra hata ve kuyruk korunur. Sunucu sahibinin tam işlem kimliğiyle
istediği tek ek deneme sayacı sıfırlamaz; yeni işlem veya seçilmiş sertifika
kurtarması başlatmaz. [Sözleşme](MAIL-RENEWAL-KIT.md#failed-operation-retry-admission-2026-09-22).
Sertifika seçiminden önce kesinti kurtarması, sürümler arası işlem devralma,
üretimde ilk devreye alma ve tam gerçek sistem kabul matrisi açık kalır.

[Gerçek sistem başarısız deneme kanıtı](../deploy/e2e/release-recovery/MAIL-FAILED-BUDGET-BE.md)
üç ayrı yardımcı süreçte ayar çakışmasını koruyarak reddi, otomatik sınırda durmayı,
yanlış işlem kimliğinin reddini ve aynı işlemin açık kullanıcı devamıyla doğrulanmış
posta erişimine ulaşmasını kanıtlar. Otomatik zamanlayıcı çalışması, seçim öncesi
kesinti kurtarması ve üretimde ilk devreye alma bu deneyle kanıtlanmış değildir.

### Ortak DNS motoru kanıt rolleri (2026-09-22)

P0.4 artık tek bir [v1 üretici/okuyucu ve rol sözleşmesi](DNS-ENGINE-ARTIFACT.md)
kullanır. Gerçek Alpha81 edinim ve ekleme/düzenleme/silme üreticilerinin baytları
yeni ortak okuyucuyla aynen korunur. Motor dönemi, sahip ve çift yönü; yayın nesli
ve katalog ilerlemesinden ayrılır. Etkin ağaç kanıtı yine gereklidir. Kalıcı
şemaların ayrılması, kurulu kanıt geçişi ve tam gerçek üretici/geri yükleme matrisi
açıktır; bu kaynak değişikliği kurulu sunucuda geçiş yapmaz.

### İlk posta birimi yükleme sınırı (22 Eylül)

P0.3/P0.5 kapsamında ilk birim yükleme, yenilemeyi etkinleştirmekten ayrıldı.
Ayrı ve işleme bağlı kayıt yalnız devre dışı ve çalışmayan birimlerin yüklendiğini
kanıtlar; dosyalar geri alındıktan sonraki ters yükleme ise birimlerin yokluğunu
doğrular. Başarısız komut tek başına yokluk sayılmaz; ortak okuyucu eksiksiz yerel
kanıt ister. Süreç kesme ve sahip değişikliği testleri [posta yenileme
sözleşmesinde](MAIL-RENEWAL-KIT.md) kayıtlıdır. Yerel kurulum, zamanlayıcıyı
etkinleştirme ve eski uygulamaya geri dönüş uyumluluğu açık kalır.

### Yerel posta etkinleştirme kimliği (22 Eylül)

P0.3/P0.5 kapsamında ilk yerel etkinleştirme için dosya kimliğine bağlı ayrı plan
ve ters işlem eklendi. Yayın, sunucu sahibinin bağlantısını ezemez; etkinleştirme
geri alınmadan birim dosyalarının geri alınması engellenir. Her iki yön de
çalışmayan zamanlayıcıyı ve doğrulanmış yerel yeniden yüklemeyi gerektirir. Bu
özel bir bileşendir; eksik üst dizinin yayını, zamanlayıcının çalıştırılması ve
üretim akışına kabul henüz tamamlanmamıştır. [Sözleşme](MAIL-RENEWAL-KIT.md).

### İlk zamanlayıcı etkinliği ve sınırlı geri alma (2026-09-22)

P0.3/P0.5 özel activity/v1 sözleşmesi, sabit start/stop işlemlerini kesin dosya,
yükleme ve etkinleştirme zincirine bağlar; her yön en fazla üç kalıcı deneme alır.
Sahip değişiklikleri ve bilinmeyen sonuçlar korunur. Etkinlik geri alma, bağlantı
ve dosya geri almadan önce tamamlanır. [BE yerel kanıtı](../deploy/e2e/release-recovery/MAIL-ACTIVITY-BE.md)
gerçek start/stop ve iki süreç kesintisini doğrular. Eksik özel dizinden kaynaklanan
ilk fixture hatası korunmuştur; otomatik yenileme başarısı, üretim kaydı, tarihsel
geri alma uyumu ve bütün yerel hata matrisi açık kalır.

### Korunan ortak zamanlayıcı dizini (2026-09-22)

P0.3/P0.5, eksik ortak systemd wants dizinini özel parent/v1 kaydıyla kalıcı olarak
hazırlar ve yayımlar. Mevcut sahip içeriği korunur; ortak dizin geri almada silinmez.
[BE yerel kanıtı](../deploy/e2e/release-recovery/MAIL-PARENT-BE.md), eksik dizin yayımı,
yönetim yazılımları olmadan otomatik boş-kuyruk çağrısı ve iki süreç kesintisi
sonrası geri almayı doğrular. Özel günlük/grup hazırlığı, gerçek yenileme, üretim
kabulü, tarihsel geri alma ve tam hata matrisi açık kalır.


### Posta yenilemesi öncesi durum kaydı — 22 Eylül

P0.3/P0.5 kapsamında yeni yenilemeler, aktif işlem kaydından önce değişmez
`celikpanel-mail-renewal-before/v1` kanıtını yazar. Ortak salt-okur seçim kimliği,
önceki gerçek sertifika dosyalarını bağlar; aynı baytlarla yapılan sahip değişimini
de algılar. Mevcut v1 istek kimliği, önceki gerçek yerel denemenin üretici çıktısıyla
karşılaştırıldı. Sahip değişimi, belirsiz kanıt, üç gerçek SIGKILL noktası ve durum
kaydının işlem defterinden önce kalıcı olması sınandı. Tarihsel aktif işe eksik
kanıt sonradan üretilmez. Seçim öncesi yerel kurtarma ve tam ürün devreye alma
kabulü hâlâ açıktır; bu dilim P0 işlerini kapatmaz.


### Seçim öncesinde kesilen posta yenilemesi — 22 Eylül

[Yerel BE denemesi](../deploy/e2e/release-recovery/MAIL-UNSELECTED-BE.md), seçimden
önce üç kesinti sınırını ve kurtarma sonucunu yazarken ek bir SIGKILL durumunu
kanıtladı. Değişmez önceki seçim kaydı, aynı kaynak/derleme, değişmemiş hizmet
ayarları ve bitmiş işçi kanıtı; yalnız kesilen denemeyi başarısız kaydetmeye izin
verir. Ardından aynı istek kalan deneme bütçesiyle sürer. Kurtarma hazırlanmış
sertifikayı seçmez veya silmez; bilinen hatayı yok saymaz. İleri yayınlama da
başlangıçtan sonraki sahip değişimini yeniden kontrol eder. Yönetim ikilileri
yokken dört gerçek kesinti ve doğrulanmış SMTP/IMAP sonuçları kaydedildi. İki
başarısız hazırlık ayrı tutuldu. Ürün devreye alma, yeniden başlatma/güç kaybı,
tarihsel eksik kanıt ve derlemeler arası devam hâlâ açıktır; P0.3/P0.5 tamamlanmış
sayılmıyor.

### Yeniden açılışta otomatik posta yenilemesi — 22 Eylül

P0.3/P0.5: [BE gerçek açılış kanıtı](../deploy/e2e/release-recovery/MAIL-UNSELECTED-BOOT-BE.md),
sertifika seçilmeden kesilen aynı işi normal VM yeniden açılışından sonra yerel
zamanlayıcının otomatik tamamladığını gösterir. Panel ve Agent dosyaları yoktu;
açılıştan sonra elle devam komutu çalıştırılmadı. Sahibin ayarları, eski sertifika,
seçilmemiş geçici nesil ve önceki iş kayıtları korundu. SMTP/IMAP yeni sertifikayla
doğrulandı. Bu sınırlı açılış kabulü tamamlandı; güç kaybı, farklı derlemenin işi
devralması, üretim kaydı ve eski uygulama sürümüne dönüş uyumluluğu açık kalır.


## Agent uyumluluğunun işlem öncesinde denetlenmesi (22 Eylül 2026)

P0.3/P0.4/P0.5 için [uygulama uyumluluk sözleşmesi](AGENT-NATIVE-CONTRACT.md)
eklenmiştir. Yeni sürüm bildirimi tam Agent dosyasına bağlanır; güncelleme ve geri
alma, bağımsız posta yenilemesiyle uyumluluğu doğrulanmamış eski yazıcıyı
koordinatörler durmadan reddeder ve son değişiklik kilidi altında yeniden denetler.
Bildirim, Agent ile aynı atomik dizin değişiminde yayımlanır ve aynı geri alma
kanıtıyla korunur. Bu, eski ikililere sonradan uyumluluk verme, üretimde ilk
kaydı etkinleştirme veya tüm gerçek sistem geri alma kabulünü kapatma değildir.


[BE gerçek sistem uyumluluk kanıtı](../deploy/e2e/release-recovery/AGENT-COMPATIBILITY-BE.md),
çalışan bağımsız Debian postasının yanında salt-okur kabulü, Arch'ta kayıt yokluğu
ayrımını ve iki çekirdekte özel test dizinlerindeki atomik yayın/kesilme/tersine
çevirme adımlarını doğrular. Üretimde ilk kayıt ile tüm uygulamanın otomatik geri
alınması bu kanıtın kapsamına girmez.


### Birleşik yerel posta yenileme kurulumu (2026-09-22)

P0.3/P0.5 için dosya, yükleme, etkinleştirme, zamanlayıcı ve tek yönlü geri alma
adımları aynı kabul edilmiş kapsama bağlandı. Gerçek iki kilit ve her çağrıda dış
işlem yetkisi gerekir; geçmiş başarı güncel dosya/hizmet doğrulamasının yerine
geçmez. Aşama başına üç kalıcı daemon-reload denemesi vardır. Bilinen kilit beklemesi
kuyruğu veya işlem sonucunu tamamlamadan sonraki zamanlayıcı çağrısına bırakılır.
[Uygulama ve süreç testlerinin kapsamı](MAIL-RENEWAL-KIT.md#composite-enrollment-execution-2026-09-22)
üretim kabulü, süreçler arası kalıcı engel ve gerçek sistem birleşik kabulünü açık
tutar; P0 tamamlandı denmez.


[BE birleşik native kabulü](../deploy/e2e/release-recovery/MAIL-ENROLLMENT-BE.md)
gerçek Arch systemd üzerinde iki süreç kesintisi ve aynı işlemden kesin geri almayı
kanıtlar. Önceki hazırlık ve envanter kontrolü hataları ayrı tutulmuştur. Üretim
kabulü/kalıcı engel, gerçek posta yükü ve yeniden başlatma bu kanıtın kapsamı dışındadır.

### Kalıcı posta yenileme kurulum sahipliği (2026-09-22)

P0.2/P0.3/P0.5: ortak işlem kaydı, genel başlangıç kurtarmasının, süresi geçen
kiralamanın veya RPC çağrılarının serbest bırakamadığı kesin kurulum sahipliğini
tanır. Özel yazıcı aynı yayın protokolünü release/host/publication kilitleri altında
kullanır; ileri işlem veya geri alma tamamlanmadan güncel sonuç kanıtı ister.
Güncelleyici, etkin veya bilinmeyen işlemi koordinatörleri durdurmadan reddeder.
Geçmiş v1 kayıt baytları korunur; destek yeni isteğe bağlı Agent yetenek beyanında
açıkça belirtilir. [Kapsam ve 12 süreç kesintisi](MAIL-ENROLLMENT-RESERVATION.md)
üretimde doğrulanmış kabul/çalıştırma ile tam gerçek sistem işlem kabulünün yerine
geçmez. Bu bileşen testleri hiçbir P0 işini kapatmaz.


### DNS belge yayımı ve uygulama uyumluluğu (23 Eylül 2026)

P0.4 kapsamında DNS sahipliği ile değişen yayım bilgisi, state/v2 ve ownership/v2
belgelerinde ayrı sürümlü kayıtlar olarak saklanır. Eski v1 günlük/snapshot
baytları değiştirilmez; mevcut atomik yazıcı ve kabul edilmiş DNS işleminin
kilit/kanıt sınırları korunur. Güncelleme hazırlığında eski bir işlemi tamamlama,
DNS biçimini kendiliğinden ilerletmez. Bağımsız salt-okur uyumluluk denetimi,
servisleri durdurmadan ve yayım öncesinde hedef Agent’ın canlı DNS kanıtını
okuyabildiğini doğrular. Uygulama geri alma, sonraki DNS kayıtlarını eski snapshot
ile ezmez; uyumsuz hedefi reddeder.

[DNS geçiş sözleşmesi](DNS-ENGINE-ARTIFACT.md) süreç öldürme, birebir geri alma,
eski/yeni karışık kayıt ve sahip değişikliği testlerini açıklar. Bağımsız DNS işlem
kurtarıcısı ve bütün imzalı güncelleme/otomatik geri alma matrisi hâlâ açıktır.
Bu değişiklik bütün mimari planın tamamlandığı anlamına gelmez.

## Normal panel adresinde çevrimdışı yönlendirme (2026-09-23)

[Statik tarayıcı kurtarma kabuğu](OFFLINE-RECOVERY-SHELL.md), daha önce hazırlanmış
bir tarayıcı panel bağlantısını kaybettiğinde normal sayfa yenilemesinde açılır.
Mevcut işlem kimliği yalnız doğrulanmamış bir referans olarak korunur. Salt-okur
SSH kontrolleri gösterilir; panel gerçekten yanıt verince geri dönme seçeneği
sunulur. Yalnız genel statik dosyalar saklanır; oturum, lisans, API yanıtları veya
değişiklik yetkisi önbelleğe alınmaz. Gerçek Chrome'da bağlantıyı kapatma, İngilizce
masaüstü ve Türkçe mobil kontrolleri geçti. Bu çevrimdışı yönlendirmedir; panel
kapalıyken bağımsız ve kimlik doğrulamalı güncel durum erişimi değildir. Bu sınır
ve P0.2'nin kalan kabul işleri açıktır. Yeni tarayıcı, silinmiş önbellek veya
güvenilmeyen TLS bağlantısında bu kabuğun bulunacağı sözü verilmez.
### Ortak DNS geçiş günlüğü sözleşmesi — 23 Eylül 2026

P0.4 kapsamında tarihsel geçiş günlüğünün kodlayıcısı, okuyucusu, dondurulmuş
dosya/birim görüntüleri, kaynak edinim kimliği ve sabit sunucu yerleşimi kuralları
ortak pakete taşındı. [Kanıt ve sınırlar](DNS-ENGINE-ARTIFACT.md#shared-switch-journal-contract--2026-09-23):
Alpha81 üreticisinin gerçek çıktıları baytları değişmeden okunuyor; Agent ve ortak
paketin yarış denetimli testleri geçti. Günlük v1 ve içindeki kaynak v1/v2 baytları
korunuyor. Bağımsız değişiklik komutu eklenmedi; kabul edilmiş işlem yetkisi,
işçi/sunucu kilitleri ve yerel geri alma yürütücüsünün ayrılması ve kanıtlanması
hâlâ gerekiyor. Bu çalışma P0.4'ü kapatmıyor; kurulu sunucular değiştirilmedi.
Aynı P0.4 sınırında kabul edilmiş işlem ve tamamlanmış defter karşılaştırmaları
`dnsengineartifact.SwitchIdentity` içinde ortaklaştırıldı. Beklenen kimlik de
kanonik olmalı; kayıtlı işçinin biçimi kurtarma yetkisi vermiyor. Tarihsel evre ve
süre aşımı baytları korunuyor. Ortak paket ve Agent yarış denetimleri geçti;
bağımsız sunucu kilitleri, canlılık kontrolü ve yerel geri alma hâlâ açık.
P0.4 için [DNS geçişi kurtarma karar sırası](DNS-ENGINE-ARTIFACT.md#shared-switch-recovery-decision-sequence)
ortak pakete taşındı; Agent da bu sırayı kullanıyor. Günlük v1 ve evre baytları
değişmedi. Hata testleri doğrulama, kayıt ve geri alma sırasını ve belirsizlikte
kanıtların korunmasını denetliyor. Sunucu kilitleri, bağımsız yerel geri alma
ve tam gerçek sürüm kabulü hâlâ açık; kurulu sunuculara dokunulmadı.

P0.4 DNS geçişinde doğrulanamayan hedef için geri alma artık yalnızca hata
dönmesine dayanmaz: yeni otomatik ters işlem, günlüğün dondurduğu kaynak durumunun
kesin kanıtını gerektirir. Tarihsel günlük v1 baytları değişmedi. Belirsiz
denetimler kanıtları korur ve kullanıcı kurtarması gerektirebilir; bağımsız yerel
yürütücü ile tam hata matrisi kabulü hâlâ açıktır.

P0.4, DNS geçişinin v1 günlüğündeki kalıcı geri alma kararı yeniden başlatmada
ileri alma olarak sınıflandırılamaz; rolled-back evresi rolling-back evresine
dönmez. Ortak yarış testleri bu sırayı denetliyor. Bağımsız yerel kurtarma
kabulü hâlâ açık.

Dondurulmuş kaynak durumunun kesin karşılaştırması dnsengineartifact içinde
ortaklaştırıldı ve üç Alpha81 günlük örneğiyle denetlendi. Sunucu gözlemi ve
ters işlem hâlâ Agent'ta; bu bağımsız DNS kurtarması değildir.

Bileşen testi v1 geçiş günlüğünün v2 kaynak belgesiyle uyumunu da doğruluyor;
sonraki yayımı dondurulmuş kaynak saymıyor. Kurulu sistem geçişi ve gerçek
geri alma kabulü hâlâ açık.

### DNS geri alma günlüğü ile nihai işlem kaydı sırası — 25 Eylül 2026

P0.4/P0.3 ve anayasal 1/2/4 ilkeleri kapsamında Agent, geri alınmış DNS
geçiş günlüğünü işlem defterinin aynı isteğe ait kalıcı başarısızlık sonucu
yazılana kadar saklar. Doğrudan BIND geçişi/devralması ile PowerDNS
geçişi/devralması da günlüğü korur. Sonuçtan sonra yalnız birebir eşleşen
günlük silinir.
Aradaki yeniden başlatmada Agent yerel ters işlemi yeniden doğrular; yeni
bir DNS işlemi önceki günlüğü yalnız okur ve kendi yetkisiyle kurtarmaya
çalışmadan durur. Bağımsız salt-okur durum aracı bu kalmış kanıtı tanır
fakat değişiklik yetkisi vermez.
v1 günlük ve defter şemaları değişmedi; mevcut evrelerin kalıcılık sırası
değişti. Bileşen ve Agent testleri bu sınırı denetler. Gerçek süreç öldürme
ve yeniden başlatma matrisi, sahip değişikliği yarışları ve Agent'tan bağımsız
yerel ters işlem hâlâ açıktır; P0.3/P0.4 tamamlanmış sayılmaz.

P0.4 ve anayasal 3. ilke: boşta açılış kurtarmasında DNS günlüğü okunamazsa
veya yerel doğrulama belirsizse günlük korunur, fakat genel işlem yöneticisi
kilitlenmez. Yeni DNS işlemi kendi ön kontrolünde bu günlüğü reddeder; ilgisiz
sunucu işlemleri kendi kilit yolunu kullanabilir. Yerel açılış testi bu sınırı
denetler; gerçek hizmet sürekliliği kabulü değildir.


P0.4, anayasal 1/2/3 ilkeleri: DNS geri alma isleminin kalici basarisizlik
kaydi yazildiktan sonra gunlugun temizlenememesi artik butun Agent'i
kilitlemez ve ortak sunucu islem kilidini tutmaz. Gunluk ve hata DNS'e ozel
inceleme icin korunur; yeni DNS islemi bu belirsiz kaniti yine reddeder.
Etkin islem ve acilista kalan islem ayni siniri kullanir. v1 gunluk ve
defter semalari degismedi. Bilesen testi farkli sahipli gunlugun korundugunu,
kalici sonucu ve sunucu kilidinin serbest kaldigini dogrular. Gercek yeniden
baslatma, sahip degisikligi ve Agent'tan bagimsiz ters islem kabulu aciktir.

P0.4, anayasal 1/2/3 ilkeleri: Agent acilisinda yarim kalan DNS gecisinin
yerel sonucu dogrulanamazsa, yalniz bitmis iscinin kabul edilmis defter
kirasi birakilabilir. Bunun icin donmus gunluk istek, sahip, hedef ve
yeterlilik bilgileriyle tam eslesmeli ve ortak sunucu kilidi tutulmalidir.
`dns_native_recovery_unknown_after_restart` kalici neden kodu eski
belirsiz-birakilmis okuyucusunca taninir; salt-okur
`recovery dns-switch-status` komutu kullaniciya sonraki adimi aciklar. Gunluk
korunur, yeni DNS islemi
durur, sonraki acilis ayni kurtarmayi deneyebilir; ilgisiz sunucu islemleri
devam eder. Eksik, okunamayan veya uyusmayan gunlukte sunucu kilidi
korunur. v1 gunluk/defter semalari degismedi; yalniz ek bir nihai neden
tanindi. Yerel tam/eksik kanit ve ortak yetki testleri gecti. Gercek
yeniden baslatma, sahip degisikligi ve Agent'tan bagimsiz ters islem
kabulu halen aciktir.

P0.5, anayasanın 3/6 ilkeleri — Tarihsel DNS çifti kanıtı düzeltmesi (25 Eylül 2026): 12 Eylül BIND birincil/PowerDNS ikincil testinde katalog üyesi çıkarıldıktan sonra status: REFUSED, sıfır yanıt ve yetkili bayrağının yokluğu kaydedilmişken sonuç başarılı işaretlenmişti. Bu yanıt, ikincil bölgenin kaldırıldığını kanıtlamaz. Ham kanıt korunmuştur; eski test artık belirsizlikte başarısız olur ve İngilizce/Türkçe doğrulama, sahip bağımsızlığı ve Alpha72 sürüm notları kaldırmayı doğrulanmamış sayar. Yerel ekleme/değiştirme/aktarım/DNS hizmeti yeniden başlatma gözlemleri sınırlı kanıt olarak kalır. Bu P0.5 parçasını kapatmak için yeni bir yönetimsiz çift testinde katalogdan çıkarma sonrası ikincilin yerel bölge durumu ve yeniden açılış kanıtlanmalıdır. Kalıcı şema, üretim kurtarma yetkisi ve kurulu sunucu değişmedi.

P0.5, anayasanın 3/6 ilkeleri: [Eski yerel DNS çifti yeniden açılış denemesi](../deploy/e2e/dns-kill-matrix/NATIVE-DNS-PAIR-ARCHIVED-BOOT-RECHECK-20260925.md) başarısız bir kabul denemesidir. 12 Eylül BIND/PowerDNS çiftinin yeni alt disk katmanları, eski imajdaki celikpanel-firewall-restore.service hata verip network-pre.target bağımlılıktan başarısız olunca acil moda düştü. SSH ve çift DNS doğrulanamadı. Bu sonuç güncel imajdaki güvenlik duvarında kusur veya yönetimsiz çift sürekliliği kanıtı değildir. Eski ana diskler değişmedi, alt katmanlar silindi; güncel imajla çiftin açılış/aktarım/kaldırma denemesi açık kalır.

### 27 Eylül: kapsamı belirli DNS kurtarma kanıtı

[Tek sunuculu Debian PowerDNS→BIND geçişini geri alma deneyi](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-PROTECTED-OWNER-CLI-20260927.md),
korumalı bağımsız kullanıcı komutunu gerçek işlem ve kurtarma kesintileri,
sunucu sahibinin değişikliğini koruyarak ret ve düzenli yeniden başlatma
sonrasında aynı isteğin tamamlanmasıyla doğruladı. Panel ve Agent devre dışı
kaldı. Kaynak PowerDNS veritabanı yalnız doğrulanır; değiştirilmez veya geri
yüklenmez. P0.4 içindeki bu yerel kurtarma yolu doğrulandı; çalışan BIND'i
devralma, PowerDNS geçişi/yeniden kurulum geri almaları ve belirtilen diğer
platform/topoloji çeşitleri açıktır. P0.4 tamamlanmış değildir; imzalı sürüm,
açılışta otomatik kurtarma, kesintisiz hizmet veya güç kaybına dayanıklılık
kanıtı sayılmaz.

### Çalışan BIND devralmasının geri alınması — gerçek sistem kanıtı (2026-09-27)

P0.4 ve D-025: [Bağımsız sahip kurtarma denemesi](../deploy/e2e/dns-kill-matrix/NATIVE-BIND-ADOPTION-OWNER-CLI-20260927.md), Debian 13 üzerinde statik bir kullanıcı bölgesini sunan BIND'in kesintiye uğrayan devralmasının geri alınmasını doğruladı. V2 işlem günlüğü `SourceBIND` kanıtı taşır; `SourcePDNS` içermez. Kullanıcı dosyalarının içeriği ve sahipliği, yerel süreç kimliği ve UDP/TCP üzerinden yetkili DNS yanıtları doğrulanır.

Agent, `rolling-back/after-write` aşamasında SIGKILL ile sonlandırıldı. Aynı SOA seri numarasıyla yapılan kullanıcı değişikliği üzerine kurtarma; dosyayı, günlüğü, işlem defterini ve geçici paket sahiplik kaydını değiştirmeden durdu. Deneme düzeneği yalnızca kendi değişikliğini geri aldı. Bağımsız kurtarma aracı da kalıcı `rolled-back` kontrol noktasında sonlandırıldı; aynı istekle tekrar çalıştırılınca tamamlandı. Bu kontrol noktasından sonra ve son tekrarın öncesinde/sonrasında motor durumu ve geçici sahiplik kayıtları yoktu. BIND aynı süreçle çalışmaya devam etti. Son UDP/TCP sorguları yetkili `192.0.2.10` yanıtını verdi. Tamamlanmış isteğin yeniden çağrılması yeni değişiklik yapmadı; güncel sağlık durumunu bilinmiyor olarak bildirdi.

İlk deneme, geçici paket sahiplik kaydı kaldığı için kabul edilmedi ve kanıtı ayrı saklandı. Düzeltilmiş kodla yapılan yeni denemenin arşiv SHA-256 değeri `aa296895caa0dd73bdaea881e64c7dbd6ab2ab52a3e676cfe0397014e2511707`. Denetleyicinin bağımsız kurtarmaya devir sonucu bilerek `unverified` kaldı; son salt-okur gözlem `rolled_back_source_active` ve `converged=false` bildirdi. Bu değerler ileri geçişin başarıyla tamamlandığı anlamına gelmez. Kabul, bağımsız kurtarma ve ayrı yerel DNS kontrollerine dayanır.

Bu denemede yeniden başlatma yapılmadı. Tam kayıt kümesi, kesintisiz hizmet garantisi, diğer platform/topolojiler ve imzalı sürüm kabulü açık kalır. PowerDNS geçiş/yeniden kurulum kurtarmaları ile genel 1. madde/P0.4 tamamlanmış değildir.

### Aday panel başlangıç denetimi ve başlatma sonrası kanıt (2026-09-30)

P0.1/P0.2/P0.3, D-025 ilkeleri 2, 3, 4 ve 5. Paneli açılamayan bir aday geç ya da
hiç fark edilmiyordu: `completion.pending` sonrasında tek `systemctl is-active`,
işçi ve çalıştırıcı son kanıtında HTTP yok ve kurtarma malzemesi varken
`rollback.sh`'nin reddettiği bir geri alma komutu yazdırılıyordu.

- **Değişen.** Güncelleyici, ayrı veritabanı yayımlandıktan sonra ve
  `completion.pending` öncesinde panel hesabıyla salt-okur
  `panel --check-startup-readiness` çalıştırır; hata `active` aşamasında tipli bir
  hatadır (`candidate_panel_startup_check_failed`) ve mevcut kurtarma önceki
  sürüme döner. Gerçek başlatmadan sonra tek `is-active` yerine sınırlı kararlılık
  beklemesi gelir (en az 5 sn aynı ana PID ve sayaç, `RestartSec=3` üzerinde,
  ayrıca paneldan loopback `401 AUTH_REQUIRED`; olağan güncellemede denetlenen
  açık anahtarlara sabitli); hatası `completion` aşamasında kalır
  (`panel_start_unverified`). Tamamlanma özeti geri alma komutunu yalnız
  `rollback.sh` kabul edecekse yazar. Root CLI, sahip görünümü ve kurtarma ekranı
  iki nedeni EN/TR açıklar.
- **Şema veya sürüm geçişi yok.** Snapshot v6, malzeme v3, işaretçi dilbilgisi,
  kit protokolü 1 ve sekiz alanlı v1 gözlem kaydı değişmedi. Tipli neden isteğe
  bağlı, ek bir `<id>.failure` dosyasıdır (`celikpanel-recovery-failure/v1`, ilk
  neden geçerli); eski okuyucular açmaz. Eski tarayıcılar ek JSON alanını yok sayar.
- **Kurtarma davranışı.** Değişmedi: `update:active` geri alır,
  `update:completion` ileri tamamlar.
- **Kanıt.** Yalnız bileşen ve sözleşme testleri; gerçek sistem denemesi bekliyor.

Açık: denetimden geçip sonra çöken panel ileri tamamlanır ve desteklenen dönüş
yoktur; `completion.pending` sonrasında geri alma yoktur; panel dururken panel
adresinde canlı tarayıcı durumu yoktur (yalnız sahip SSH görünümü).

### Doğrulanmış geri almadan sonraki yönlendirme (P0.2, 2026-10-01)

P0.2 (doğru ve uygulanabilir durum), D-025 ilke 3 (tipli kanıt), D-024. upd2
Debian 13 kusurlu aday denemesinden (O1-O4).

- **Değişen.** Başarısız güncelleme bildirimi, aynı isteğin kurtarma gözlemini
  sahip yönlendirmesine eşler (geri alma doğrulandı: iki sürüm, tipli ya da genel
  neden, kim, sonraki eylem, devam; aksi hâlde kurtarma ekranının durum
  metinleri) ve işçi özetini ikincil "sunucunun bildirdiği" satırında tutar.
  Güncelleme denetimi, sunulan hedef commit için yerel gözlemlerden
  `previous_attempt` ekler (salt-okur, Agent RPC yok, sınırlı dizin taraması,
  bozuk ya da yabancı kayıtlar yok sayılır). Root CLI önce sade konuşur,
  belirteçleri son "Kayıtlı durum (destek için)" satırına taşır. Geri alma
  günlüğü, manifestin kapsadığı Agent yapı kaydı kurulu Agent baytlarına bağlıysa
  geri yüklenen commit'i yazar. Başlatma koruması bekletmeyi adlandırır. Deneme
  sınırında duraklatılmış kurtarma, duraklatma yönlendirmesinden önce
  güncellemenin tipli ilk nedenini de (mevcut hata ek dosyasından okunur) söyler.
- **Şema veya sürüm geçişi yok.** Gözlem v1, hata ek dosyası v1, snapshot v6,
  malzeme v3, işaretçi dilbilgisi, kit protokolü 1, tarayıcının sakladığı
  güncelleme kaydı ve CLI `--json` baytları değişmedi. Tek iletişim eki,
  `GET /api/v1/panel/update/check` yanıtındaki isteğe bağlı `previous_attempt`
  alanı ile kurtarma durumunun isteğe bağlı `first_failure_code` alanıdır (en
  sona eklenir; yalnız otomatik kurtarma duraklatılmışken ve ek dosya tipli bir
  neden bildirirken bulunur; CLI `--json` çıktısında da yalnız o durumda); eski
  Panel'ler göndermez, eski tarayıcılar yok sayar. Başlatma
  korumasının baytları değiştiği için, bu kaynaktan üretilen sürümlerde temel
  manifestindeki `start-guard-sha256` alanının biçimi değil değeri değişir.
- **Kurtarma davranışı.** Değişmedi: `update:active` geri alır,
  `update:completion` ileri tamamlar; koruma aynı çıkış koduyla aynı biçimde kabul
  ve ret eder; Başlat sahibin kararı olarak kalır.
- **Kanıt.** Yalnız bileşen testleri; gerçek sistem denemesi bekliyor.

### Ön denetim nedeni, denemeler arası yeniden deneme ve duraklamada yenileme (P0.1/P0.2/P0.5, 2026-10-01)

D-025 ilkeleri 1 (bağımsız yenileme askıda kalmamalı), 2 (tipli, korunan kanıt),
3 ve 4 (bir okumanın sınırlı yeniden denenmesi; deneme hakkı bitince kalıcı ve
uygulanabilir durum); D-022, D-024. upd3 gerçek sistem denemesinden (F1, F2, F3, O6).

- **Değişen.**
  - F1: `recovery verify-compatibility` `step=<adım>: <denetleyicinin ilk satırı>`
    döndürür (sınırlı, yazdırılabilir ASCII; iç çalışma ortamı, kilit ve üst veri
    hataları gizli kalır, yalnız adımları adlandırılır). `update.sh` seçili çalışma
    ortamının dört ön denetim adımını yakalar, EXIT tuzağı henüz yokken
    `code=recovery_runtime_preflight_failed state=unchanged` bildirir ve hata ek
    kaydını bu kodla yazar (anlık görüntü adı yokken commit doğrulanmış hedeften).
    Bu kodu taşıyan başarısız kayıt, isteği için sondur.
  - F1 yarışı: kod okumasıyla kanıtlandı, sunucuda gözlenmedi. WAL uyumlu
    denetleyici canlı veritabanını ve WAL'ı açmadan kopyalar; sabitlemeden sonra
    veritabanı, `-wal` veya `-shm` üst verisi değiştiyse kapalı kalarak reddeder
    (`verifyPath` boyut, mtime ve ctime karşılaştırır). Bu aralıktaki her Panel
    commit'i, checkpoint'i ya da paylaşılan bellek yazımı denetimi reddettirir ve
    ön denetim Panel çalışırken yapılır. Kaynağı açmadan ya da Panel'i durdurmadan
    tutarlı bir anlık görüntü mümkün değildir, ön denetim bunları yapamaz; bu
    yüzden reddeden denetleyici 2 sn'lik sınırlı bir beklemeden sonra bir kez daha
    okunur (zaman aşımından sonra asla). Aynı tek yeniden okuma yükseltme uyumluluk
    denetimine de uygulanır. Güncellemenin sonraki donmuş ve kilitli denetimleri
    değişmedi.
  - F3: deneme hakkı kalan başarısız bir otomatik deneme isteğe bağlı
    `celikpanel-recovery-automatic/v1` değeri `retry_scheduled`'ı yazar (yalnız
    `recovery_required/recovery_failed` kaydında). Okuyucular güncellemenin ilk
    tipli nedenini yeniden denerken (`retry_scheduled` ve kurtarma hatasından
    sonra `recovering`) ve duraklamada gösterir.
  - F2: bir ileri tamamlamanın (`update:completion`, `completion-scheduler`,
    `scheduler`) son kabul edilen denemesi (üçüncü otomatik deneme ya da sahip
    yeniden denemesi) başarısız olunca çalıştırıcı Certbot zamanlayıcısını mevcut
    geri yükleme işleviyle, bir kez ve sürüm kilidi altında kayıtlı güncelleme
    öncesi durumuna döndürür. Zaten eşleşiyorsa hiçbir şey değişmez; reddedilen
    bir geri yükleme (örneğin sahibin sonradan etkinleştirmeyi değiştirmesi)
    bildirilir, zorlanmaz. İleri yeniden deneme anlık görüntüyü doğruladıktan hemen
    sonra ve herhangi bir koordinatörü durdurmadan önce zamanlayıcıyı yeniden
    duraklatır; mevcut duraklatma kanıtı değişmiş etkinleştirmeyi reddeder. Geri
    alma yönleri (`update:active`, `rollback:*`) yenilemeyi duraklatılmış tutar ve
    nedenini söyler: geri alma panel TLS ağacını, bekleyen etkinleştirmeyi ve
    dağıtım kancasını anlık görüntüden geri yükler; yeniden denemeden önceki bir
    yenileme geri alınırdı. Kod kanıtı: ileri yeniden deneme
    (`validate_pending_update_snapshot`, `verify_installed_release_artifacts`,
    `VerifyInstalledCompletion`) yalnız anlık görüntü kopyasını doğrular, canlı
    sertifika dosyalarını karşılaştırmaz ve geri yüklemez; `panel_tls_restore_snapshot`
    ise geri alma yolunda canlı TLS ağacını değiştirir.
  - O6: bildirimin ikincil sunucu satırı iç belirteçleri içermez.
- **Şema veya sürüm geçişi: yok.** Gözlem v1, hata ek kaydı v1 dilbilgisi,
  otomatik ipucu v1 dilbilgisi, anlık görüntü v6, malzeme v3, işaretçi
  dilbilgisi, dağıtım makbuzları v1 ve kit protokolü 1 değişmedi. Yeni kapalı
  değerler: `recovery_runtime_preflight_failed` hata kodu ve `retry_scheduled`
  otomatik değeri; eski okuyucular ikisini de yok sayar ve genel metni gösterir.
  Durum JSON'u her anahtarı ve konumunu korur; `first_failure_code` artık yeniden
  denerken de görünebilir. Çalıştırıcı, güncelleyici ve `panel-tls-snapshot.sh`
  baytları değiştiği için temel ve kit manifestlerinin biçimi değil değerleri
  değişir.
- **Kurtarma davranışı.** Dağıtım, deneme hakkı (üç otomatik kabul ve açık sahip
  yeniden denemeleri) ve son kanıtlar değişmedi. Yeni değişiklikler: başarısız son
  ileri denemeden sonra zamanlayıcının geri yüklenmesi ve yeniden denemenin
  başında yeniden duraklatılması; ikisi de mevcut, doğrulanmış işlevlerle.
- **Kanıt.** Yalnız bileşen ve sözleşme testleri; gerçek sistem denemesi bekliyor.

Açık: duraklatılan bir geri alma, yeniden denemesi bitene kadar yenilemeyi
durdurulmuş bırakır; bağımsız `deploy/finalize-pending-update.sh` başlangıcında
yenilemeyi yeniden duraklatmaz; ön denetim duruşu bildirimi bu değişikliği içeren
kurulu bir Panel gerektirir; bu dört adım dışında EXIT tuzağından önceki durma
satırları hâlâ tipli özet taşımaz (örneğin `*_runtime_preparation_unconfirmed`).

#### Sahibin devamında başlatma sınırı (aynı tarih)

`celikpanel-panel.service` hata durumunda 3600 sn'de `StartLimitBurst=30` ile
yeniden başlar ve hiçbir yaşam döngüsü betiği birimin sayacını sıfırlamıyordu.
Çöken bir adayla üç ileri denemeden sonra sahibin yazdırılan yeniden denemesi
"start request repeated too quickly" ile reddedilebilirdi. Her betiğin mevcut
`systemctl` sarmalayıcısı artık yalnız `start celikpanel-panel.service` ve
`start celikpanel-agent.service` çağrılarını `release_unit_controlled_start`
üzerinden geçirir; bu yalnız o birim için `reset-failed` çalıştırır, sonra onu
başlatır. `Result=start-limit-hit` ile yine reddedilen başlatma, birimi ve
`sudo systemctl reset-failed <birim>` komutunu ardından yeniden denemeyle birlikte
`code=unit_start_limit_hit` olarak EN ve TR yazar; güncelleyici kodu özetinde de
taşır. Kapsanan başlatma yerleri: `update.sh` (normal denetimli başlatmalar,
sahip yeniden denemesi dahil bekleyen/ileri tamamlama, değişiklik öncesi yeniden
başlatma), `rollback.sh` (geri yüklenen başlatmalar, önceki hizmetlerin yeniden
başlatılması), `deploy/finalize-pending-update.sh`,
`deploy/finalize-pending-rollback.sh` ve `deploy/abort-pre-mutation-active-update.sh`.
Kurtarma çalıştırıcısı ve Go kurtarma ortamı bu birimlerden hiçbirini başlatmaz
(bu betikleri çalıştırır). `install.sh` yalnız ilk kurulumda yeniden başlatır
(yalnız-uygulama kipi daha önce çıkar) ve değişmedi. Şema geçişi yok; sözleşme
testi `deploy/test-unit-start-limit-contract.sh`. Kod bir gözlem değeri değildir;
sahip onu kurtarma günlüğünde okur.

### Reddedilen güncelleme denetimleri, anlık görüntü nedeni, bekleyen duraklama ve yenileme durumu (P0.1/P0.2/P0.5, 2026-10-01)

D-025 ilkeleri 2 (tipli, korunan kanıt), 3 (etkilenen sınırda durma), 4 (bir
okumanın sınırlı yeniden denenmesi; deneme hakkı bitince kalıcı ve uygulanabilir
durum) ve 1 (yenileme sahibin iş yüküdür); D-022, D-024. upd4 gerçek sistem
denemesinden (F4, F5, F6, O7, O8, O9; her biri bir örnek).

- **Değişen.**
  - F4: WAL'a duyarlı boşta denetimi tek eşzamanlı yazım reddini artık tipler:
    canlı veritabanı (aynı dosya, yazılmış) ya da `-wal`/`-shm` (yazılmış, son
    kapanışta silinmiş, aynı sahip ve kipte yeniden oluşturulmuş) okunurken
    değişti. Yalnız doğrudan dönen bu ret (başka hatayla birleşmemiş, özel
    kopyadan gelmeyen) 75 ile çıkar; meşgul kuyruk, geri alma günlüğü, değiştirilmiş
    ya da kipi değişmiş dosya dahil diğer her ret değişmeyen iletiyle 1 ile çıkar.
    `update.sh` iki canlı ön panel denetimini yalnız 75 çıkışında 2 sn sonra bir
    kez daha okur (`run_update_live_panel_probe`); dondurulmuş, durdurulmuş ve
    anlık görüntü kanıtları asla yeniden okunmaz, uyumluluk denetleyicisi a6dd5b1e
    kuralını korur. Dondurmadan önce reddeden her salt-okur denetim (ön panel ve
    Agent boşta denetimleri, kilit altındaki Agent denetimi, BIND ve posta/DNS
    uyumluluğu, ilk geçiş durumu), yalnız sonuç `state=unchanged` ise,
    `update_preflight_refused` kodunu `step=` (`idle_probe`, `agent_idle`,
    `bind_compatibility`, `application_compatibility`, `bootstrap_state`),
    `class=` (`concurrent_write`, `operation_active`, `check_failed`) ve
    denetleyicinin ilk tanı satırıyla bildirir; başarısız quiesce geri alması ya
    da sürdürülen active aşaması `update_failed` olarak kalır. Hata kaydı kodu
    yazar; istek için `recovery_runtime_preflight_failed` gibi son durumdur.
    Panel'in özet temizleyicisi 240 baytı aşan ya da `/` içeren gözden geçirilmiş
    güncelleyici satırını artık düşürmez: yalnız kapalı belirteçlerden (izinli kod,
    durum, `[a-z_]` adım ve sınıf, yalnız kendisi kısa ve düz ise serbest neden)
    kurulan bir biçim döndürür ve ayrıntıyı asla kopyalamaz. Bilinmeyen kodları,
    yolları, denetim karakterlerini ve URL'leri yine düşürür; tam satır Agent
    günlüğünde kalır.
  - F5: işlem tutarlı anlık görüntü ve kurtarma anlık görüntüsü yakalayan
    denetimle çalışır; hatada aracın ilk tanı satırı (zaman damgası çıkarılmış,
    yazdırılabilir ASCII, 240 bayt; başlangıç satırı atlanır) yazdırılır ve hata
    satırının `detail=` alanı olur; Agent onu günlüğe ve güncelleme durumuna yazar.
    Dondurmadan sonra veritabanına kimin yazabileceği kanıtlanamadı: Panel
    öldürülür ve cgroup'unun boş olduğu kanıtlanır, Agent durur, anlık görüntü
    dizini root 0700 olarak karantinaya alır ve panel UID'li ya da açık tanıtıcılı
    her süreci reddeder; ancak root süreçleri (kurtarma zamanlayıcısının
    çalıştırıcısı, sahip araçları) kanıtla dışlanmadı ve upd4 hatasının kendi
    nedeni kaydedilmedi. Bu yüzden orada yeniden okuma yok; sonraki deneme nedeni
    kaydeder.
  - F6: üçüncü otomatik deneme ya da sahibin yeniden denemesi başarısız olunca
    çalıştırıcı isteğe bağlı otomatik değer `pause_pending` yazar (yalnız
    `recovery_required/recovery_failed` kaydında) ve günlüğe sonraki zamanlayıcı
    çalışmasının duraklamayı kaydedeceğini yazar. Okuyucular `first_failure_code`
    alanını korur ve kurtarmanın son denemesini bitirdiğini söyler; "Sunucu
    sahibinin işlem yapması gerekiyor" yalnız kaydedilen duraklamayla görünür.
  - O8: güncelleyici, Certbot zamanlayıcılarını hizmet defterine ekledikten hemen
    sonra isteğe bağlı `<id>.renewal` yan dosyasını yazar
    (`celikpanel-recovery-renewal/v1`: `renewal_before_update=on|off`, ilk değer
    geçerli). Okuyucular onu yalnız duraklamada `renewal_before_update` olarak
    gösterir; `off`, "yenileme bu güncelleme için durduruldu" cümlesinin yerini
    alır.
  - O7/O9: yalnız metinler (aynı tarihli işlem yönlendirmesi kaydına bakın).
- **Şema veya sürüm geçişi: mevcut yapıtlar için yok.** Gözlem v1, hata yan
  dosyası v1 dil bilgisi, otomatik ipucu v1 dil bilgisi, anlık görüntü v6,
  malzeme v3, işaretçiler, dağıtım makbuzları ve kit protokolü 1 değişmedi. Yeni
  kapalı değerler: `update_preflight_refused` hata kodu, `pause_pending` otomatik
  değeri; eski okuyucular ikisini de yok sayar (önceki gibi genel metin). Eski
  okuyucuların hiç açmadığı yeni bir isteğe bağlı yan dosya:
  `celikpanel-recovery-renewal/v1`. Durum JSON'u her anahtarı ve konumunu korur;
  `renewal_before_update` en sona eklenir ve yalnız duraklamada bulunur. Panel
  denetleyicisinin çıkış kodu yalnız eşzamanlı yazım reddinde 1'den 75'e değişir.
  Betik ve ikili baytları değiştiği için manifestlerin biçimi değil değerleri
  değişir.
- **Kurtarma davranışı.** Değişmedi: dağıtım, üç denemelik hak, duraklama, sahip
  yeniden denemesi, geri alma ve ileri tamamlama ile her dondurulmuş kanıt. Tek
  yeni otomatik eylem, herhangi bir koordinatör dondurulmadan önce salt-okur canlı
  bir denetimin 2 sn sonra bir kez yeniden okunmasıdır; dondurma öncesi ret
  quiesce'i önceki gibi geri alır.
- **Kanıt.** Yalnız Go, kabuk sözleşmesi ve web testleri
  (`deploy/test-update-preflight-refusal-contract.sh`, yenileme duraklama
  sözleşmesi, `TestConcurrentPanelWriteIsTheOnlyRetryableIdleRefusal`,
  `TestPanelUpdateSummaryKeepsABoundedReviewedForm`, recoveryobs ve CLI testleri);
  gerçek sistem denemesi bekliyor.

Açık: F4 tetikleyicisi (hangi Panel yazımı) ve F5 nedeni belirlenmedi; uyumluluk
denetleyicisi zaman aşımı dışındaki her reddi hâlâ bir kez yeniden okur;
reddedilen denetim metinleri sunucu ekran katalogundadır (gelene kadar genel
neden); web ekranları O9 geçmiş satırını göstermez (SSH sahip görünümünde var; açılış katalogunda yer yok).

### Yol haritası 3. madde durumu: 2026-10-01 itibarıyla adı belli sınırlarla kapandı (P0.1/P0.2/P0.3/P0.5)

D-025 ilkeleri 1–6; D-022, D-024. Bu bir ürün değişikliği değil, saklanan kanıtın
değerlendirmesidir: bu girişle şema ya da sürüm geçişi ve kurtarma davranışı
değişikliği yoktur. **Hiçbir P0 işi bununla kapanmaz.** P0.1, P0.2, P0.3 ve P0.5
kısmi kalır; yukarıdaki tablo değişmedi. Her koşu kendi sonucunda
`native_evidence: false` kaydetti ve yargıyı bu girişe bıraktı.

**Ne ölçüldü.** Sahibin başlattığı güncelleme sürücüsünün altı koşusu (upd1
hiçbir güncellemeye ulaşmadı ve hiçbir şeyi kanıtlamaz; upd2–upd6 güncellemeleri
ölçtü)
([upd1](../deploy/e2e/release-recovery/evidence/upd1-20261001/README.md),
[upd2](../deploy/e2e/release-recovery/evidence/upd2-20261001/README.md),
[upd3](../deploy/e2e/release-recovery/evidence/upd3-20261001/README.md),
[upd4](../deploy/e2e/release-recovery/evidence/upd4-20261001/README.md),
[upd5](../deploy/e2e/release-recovery/evidence/upd5-20261002/README.md),
[upd6](../deploy/e2e/release-recovery/evidence/upd6-20261002/README.md)) geçici
Debian 13 ve Arch konuklarında koştu. Her hücrede sürücü sahip olarak giriş yapar
ve güncellemeyi Panel'in güncelleme başlatma API'siyle, yani güncelleme ekranının
kullandığı uç noktayla başlatır (tarayıcı yok); aday, konuk içi loopback
kaynağından gelir, deney anahtarıyla imzalıdır ve D-027 kabul lisansı altındadır;
DNS dışarıdadır. Tek bir istek kimliği Panel API'si, root CLI ve kurtarma
kayıtları boyunca izlenir.

| Yol haritası çıkış koşulu | Sonuç | Kanıt ve sınır |
|---|---|---|
| Sahibin arayüzden güncelleme kabulü | Ölçüldü, Debian 13 ve Arch | İyi aday kuruldu ve doğrulandı (Debian 13: upd2, upd4, upd5; Arch: upd3, upd4, upd5; upd3'ün Debian hücresi ön denetimde durdu ve kaynakta düzeltildi). Deney imzalama anahtarı ve loopback kaynağı; üretim imzası ve gerçek kaynak denenmedi. |
| Başarısız aday, otomatik geri alma | Ölçüldü, iki platform | `completion.pending` öncesinde başarısız olan aday (geçiş kusuru; başlangıç denetimi reddi) sahip işlemi olmadan önceki sürüme döner (geçiş kusuru: Debian upd2–upd4, Arch upd3 ve upd4; başlangıç denetimi: iki platform, upd3 ve upd4). |
| İkinci bir kurtarma arızası | Ölçüldü, platform başına bir sınır | Debian: `payload_restored` anında VM sıfırlama (upd2–upd4); Arch: `runtime_verified` anında SIGKILL (upd3, upd4); aynı geri alma tamamlanır. Diğer kontrol noktaları, güç kaybı ve sahibin yeniden denemesi sırasında arıza ölçülmedi. |
| `completion.pending` sonrasında başarısız olan aday | Ölçüldü, iki platform | Üç otomatik ileri deneme, `retry_scheduled`, `pause_pending`, `paused_retry_limit` anında duraklama ve ilk hata kodu korunur (gerçek başlatma hücreleri: iki platformda upd5; aynı sıra, sahip devamı hücrelerinde sahibin yeniden denemesinden önce gelir: Debian upd5 ve Arch upd6). Ürün ileri tamamlar; `completion.pending` sonrasında geri almaz (adı belli sınır). |
| Sahip devamı | Ölçüldü, iki platform en yeni ölçülen yapıda (`6cda60b8`) | Sahip nedeni kaldırdıktan sonra bir kez çalıştırılan, yazdırılmış `recovery recover --retry --snapshot …` komutu `succeeded/update_verified` ile biter (Debian upd4/upd5, Arch upd4/upd6). Neden, sahibin kaldırabileceği biriydi (tutulan bir bağlantı noktası). |
| Kimlik doğrulamalı yönlendirme tek işlemde uyuşur | Boşlukla ölçüldü | Panel yanıt verdiği sürece Panel API'si, root CLI ve kayıtlar uyuşur. Panel durmuşken durumu yalnız SSH üzerinden root CLI gösterir; duraklamadaki ekranlar tarayıcıdan değil, yapının kaynağından üretilir. |
| Korunan yerel hizmetler | Tohumlanan küme için ölçüldü | Cron hiç kesilmedi. Site, ikinci arızalı beş Debian hücresi dışında hiç kesilmedi; o hücrelerde site ve SMTP, VM sıfırlamasının çevresinde yaklaşık 22 sn'ye kadar erişilemezdi. Veritabanı satırları, kendiliğinden değişen tablolar dışında eşit; güvenlik duvarı korundu; yenileme zamanlayıcısı durumu upd4'ten itibaren korundu (upd3'te duraklamada kaybedildi, kaynakta düzeltildi; Arch'ta güncellemeden önce kapalıydı). SMTP yalnız Debian'da tohumlandı. |
| Yeniden açılış boyunca yönetim kapalıyken işletim (P0.5) | Ölçüldü, iki platform | Panel ve Agent kapalı, tek düzenli yeniden açılış (upd4, her hücrenin ikinci koşusu; ilk koşular düzenek kusurlarıyla başarısız oldu ve saklanıyor): site, veritabanı satırı, cron ve güvenlik duvarı kuralları hizmet verdi ya da mevcuttu; SMTP Debian'da. Yenileme zamanlayıcısı yeniden açılış öncesi durumunu korudu (Debian'da etkin, Arch'ta kapalı). Güvenlik duvarı, yönetim kapatma adımının devre dışı bırakmadığı bir geri yükleme biriminden gelir. Bu koşul için DNS, 2. madde çift kanıtındadır. Sertifika verme ya da yenilemenin kendisi çalıştırılmadı. |

**Bu koşuların bulup kaynakta kapattığı ürün kusurları** (her birinin yukarıda ya da
işlem yönlendirmesinde kendi tarihli girişi var): kurulum bileşeni olarak cron ve
plan incelemesinde Arch posta reddi; `completion.pending` öncesi aday başlangıç
denetimi ve başlatma sonrası kararlılık beklemesi; barındırma kökü geçiş makbuzu;
ön denetim nedeni ve değişmeyen son durum; ileri duraklamada geri yüklenen Certbot
zamanlayıcıları; her denetimli başlatmadan önce başlangıç sınırı sıfırlaması; tipli
değişiklik öncesi ret, anlık görüntü nedeni, `pause_pending` ve yenileme yan dosyası.

**Bu kapanışın adı belli sınırları (ilgili P0 işi altında açık kalırlar):**

- Platformlar: yalnız Debian 13 ve Arch. Ubuntu kanıtı yok; RHEL ailesi engelli
  önizleme olarak kalır. Arch'ta posta desteklenmez ve plan incelemesinde reddedilir.
- Dizüstü ana makinede tür başına az tekrar; türler farklı yapılarda en son
  ölçüldü (geçiş kusuru, başlangıç denetimi ve yönetim kapalı: `a6dd5b1e`; iyi
  aday, gerçek başlatma ve sahip devamı: `6cda60b8`); deney imzalama anahtarı,
  loopback kaynağı ve kabul lisansı. Üretim imzası, gerçek kaynak ve lisans hizmeti
  denenmedi.
- Hiçbir koşuda gerçek sistemde tetiklenmedi: canlı boşta denetiminin 2 sn sonraki
  yeniden okunması, tipli `update_preflight_refused` yolu ve güncelleme kartındaki
  tipli sunucu satırı, anlık görüntü nedeni satırı, `unit_start_limit_hit`.
- Güç kaybı hücresi yok; platform başına tek ikinci arıza sınırı; sahibin yeniden
  denemesi sırasında ikinci arıza yok; sahibin kaldıramayacağı neden yok.
- Başlayıp sonradan başarısız olan bir Panel ileri tamamlanır;
  `completion.pending` sonrasında geri alma yoktur.
- Panel durmuşken Panel'in adresinde canlı durum yok; hiçbir koşuda tarayıcı yer
  almadı, bu yüzden güncelleme, duraklama ve hata ekranlarının görünümü
  yakalanmadı.
- Duraklayan bir geri alma, sahip işlem yapana kadar yenilemeyi duraklatılmış tutar.
- Panel kaldırma yolu ve kaldırma iddiası yok; ölçülen tek yokluk koşulu
  yönetimin kapalı olmasıdır.
- Güncelleme, yayımlanmış alpha.80 arşivinden değil, aynı kaynak hattından
  üretilmiş bir taban yapıdan başlar; daha eski yayımlanmış şemalar yalnız yukarıdaki
  tabloda sayılan önceki kapsamı belirli denemelerle karşılanır.
- 18 yalnız-root paketleme sözleşmesi testi, 2026-10-01 arşiv içeriği değişikliği
  için derleme ana makinesinde root olarak çalıştırılmadı.

Hiçbir kurulu sunucuya dokunulmadı. Bu kapanış kurulu panel güncellemesine ve
sürüme yetki vermez.

### Aday incelemesi düzeltmeleri (P0.1/P0.2/P0.5, 2026-10-01)

D-025 ilkeleri 1 (yenileme sahibin iş yüküdür), 2 (tipli, korunan kanıt), 3
(etkilenen sınırda durma) ve 4 (deneme hakkı bitince kalıcı ve uygulanabilir
durum); D-022, D-024. Adayın salt-okur incelemesinden (F1-F4, N1-N3); gerçek
sistem denemesi yok.

- **Değişen.**
  - F1 (yayımlanmış `v0.1.0-alpha.80` sürümünden yükseltme): o sürümün Agent'ı
    `<id>.status` yazmaz; bu yüzden adayın bağlaması, tipli neden, yenileme durumu
    ve isteğin bütün kurtarma durumları kaydedilmeden kalıyor, root CLI
    "bilinmiyor" diyordu. Bu yoldaki kimlik: alpha.80'in Agent'ı işçisini geçici
    `celikpanel-self-update-<istek kimliği>.service` birimi olarak çalıştırır (32
    onaltılık hane olarak doğruladığı kimlik); onun `get.sh`'i, ilk geçiş ve aday
    `update.sh` o birimin cgroup'unda kalır; commit, işçinin `--expected-commit`
    olarak verdiği ve güncelleyicinin doğruladığı değerdir. `update.sh` artık
    bağlamadan hemen önce, yalnız ikisi de kanıtlanmışsa, ilk `running` kaydını yeni
    yalnız-oluşturan `release_observation_publish_initial` ile yazar (kilidi
    altındaki mevcut yayımlayıcı; isteğin herhangi bir kaydı varsa 3 döner ve hiçbir
    şeyi değiştirmez). Güncelleyici bu kaydı kendisi yazdıysa, güncel Agent'ın
    işçisinin yaptığı gibi kendi hata çıkışında `failed` geçişini de kaydeder.
    İşçi kimliği yoksa (sahibin kendi çalıştırması, desteklenmeyen cgroup düzeni)
    hiçbir şey yazılmaz; güncelleyicinin günlük satırı, çalıştırıcının bağlanmamış
    satırı ve root CLI'nin bilinmeyen durum metni, denemelerin ve duraklamadaki
    yeniden deneme komutunun yeri olarak artık
    `sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50`
    komutunu adlandırır.
  - F2: `preflight_staged_installer_runtime`, başlatma sonrası kanıtın kullandığı
    tam `/usr/bin/curl` yolunu (`CURL_BIN`) herhangi bir değişiklikten önce,
    komşu retlerle aynı metinle ister. `rollback.sh`,
    `deploy/finalize-pending-update.sh`, `deploy/finalize-pending-rollback.sh` ve
    `deploy/abort-pre-mutation-active-update.sh` curl ya da başka bir HTTP
    denetimi kullanmaz.
  - F3: quiesce kurtarması dondurulmuş güncellemeyi tasarım gereği geri alır ve 1
    ile çıkar; çalıştırıcı bunu başarısız deneme sayıyordu (`retry_scheduled` ya da
    `pause_pending`, hiç çözülmeyen). Başarısız alt işlemden sonra çalıştırıcı artık
    işaretçilere bakar; hiçbiri kalmadıysa ipucu yayımlamaz, hiçbir şeyi geri
    yüklemez ve yeniden deneme işlemine geçmez. `update:quiesce` için
    `failed/update_failed` kaydeder (güncelleme, sürüm ya da verileri değişmeden
    bitti) ve günlükte bunu söyler; diğer her aşama, çıkış kancasının düz
    `recovery_required/recovery_failed` kaydını (doğrulanmamış bitiş) sahip
    yönlendirmesiyle korur. Harcanan dağıtım makbuzu kalır (makbuzlar anlık görüntü
    başınadır).
  - F4: aday başlangıç denetimi yalnız IP değerini, boş ana makineyi ya da
    `localhost` değerini kabul ediyor ve başında sıfır olan bağlantı noktalarını
    reddediyordu; oysa `install.sh` `valid_panel_listen` ve `net.Listen`
    `host.example:2083` ve `02083` değerlerini kabul eder; böyle bir panelin her
    güncellemesi `listen_address_invalid` ile geri alınıyordu. Denetim artık kurulum
    dil bilgisini kabul eder (boş ana makine, `[A-Za-z0-9._-]+` biçiminde ad ya da
    IPv4 değeri, köşeli parantez içinde IPv6 değeri; 1..65535 aralığında 1-5 haneli
    bağlantı noktası). Ad çözümlemez: önceki sürüm zaten bu değerle dinliyor,
    çözümleyici kesintisi geri almaya yol açmamalı ve gerçek açılışta çözülemeyen
    bir ad başlatma sonrası kanıtta yakalanır. Güncelleyicinin loopback hedefi,
    kurulum dil bilgisi gibi addaki `_` karakterini kabul eder.
  - N1: otomatik deneme hakkı kalmışken kabul edilen sahip yeniden denemesi olağan
    yeniden deneme ipucunu (`retry_scheduled`) verir ve yenilemeye dokunmaz;
    `pause_pending` ve yenilemenin geri yüklenmesi yalnız üç otomatik deneme
    kullanıldığında uygulanır.
  - N2: başlangıç denetiminin tipli kodu ancak panel ortamı ayrıştırıldıktan sonra
    atanır; okuyucunun reddettiği bir girdi, yeni panelin denetlenmediğini söyleyen
    düz bir ayrıntıyla `update_failed` olarak kalır. Aşama yine `active` olduğundan
    otomatik geri alma değişmez.
  - N3: kurtarma çalışma ortamı ön denetim satırı "kurulu sürüm ve verileri
    değiştirilmedi" der ve Türkçe satır eklenir; kurtarma kiti o noktada önceden
    yükseltilmiş olabilir.
- **Şema veya sürüm geçişi: yok.** Gözlem v1, hata, yenileme ve otomatik yan
  dosyaları v1, anlık görüntü v6, malzeme v3, işaretçiler, dağıtım makbuzları ve
  kit protokolü 1 değişmedi. Yeni kapalı değer yok: güncelleyicinin kendi kaydı,
  Agent'ın kodlamasıyla bayt bayt aynı `running/update_running` ve
  `failed/update_failed` değerlerini, quiesce bitişi `failed/update_failed`
  değerini kullanır. CLI `--json` baytları değişmedi; bilinmeyen durum metnine bir
  cümle eklendi. Betik ve ikili baytları değiştiği için manifestlerin biçimi değil
  değerleri değişir.
- **Kurtarma davranışı.** Dağıtım, üç denemelik hak, geri alma, ileri tamamlama ve
  her kanıt değişmedi. Geri alınmış bir quiesce artık bekleyen bir yeniden deneme
  gibi görünmez; erken sahip yeniden denemesi artık duraklatmaz ve yenilemeyi geri
  yüklemez; `/usr/bin/curl` bulunmayan ana makine herhangi bir değişiklikten önce
  durur; ad ya da başında sıfır olan dinleme adresi artık geri almaya yol açmaz.
- **Kanıt.** Yalnız bileşen ve sözleşme testleri:
  `deploy/test-release-recovery-observation.sh`,
  `deploy/test-update-failure-report.sh`,
  `deploy/test-update-panel-start-readiness.sh`,
  `deploy/test-recovery-renewal-pause-contract.sh`,
  `deploy/test-recovery-runtime-shell-contract.sh`,
  `TestUpdaterInitialRecordForAHistoricalWorker`,
  `TestUnavailableStatusNamesTheRecoveryJournal`,
  `TestStartupReadinessAcceptsInstalledHostNameAndLeadingZeroPort`,
  `TestStartupListenAddressFollowsTheInstallGrammar`. Gerçek sistem denemesi
  bekliyor; hiçbir alpha.80 arşivi yükseltilmedi.

Açık: yayımlanmış alpha.80 arşivinden yükseltme gerçek sistemde çalıştırılmadı;
alpha.80 işçisiyle başarılı bir güncellemenin kaydı, aday Agent o isteğin durumunu
ilk kez uzlaştırana kadar `running` kalır (güncelleyici nihai kanıt iddia etmez);
CLI'nin zamanlanmış yeniden deneme metni erken sahip yeniden denemesinden sonra da
"son otomatik deneme" der; işaretçi bırakmadan başarısız olan quiesce dışı bir alt
işlem, duraklama kaydı olmadan `recovery_required` durumunda biter; web'deki
`panelUpdate.previousAttempt.stoppedTitle`/`stopped` ve
`panelUpdate.packageManagerBusy` metinleri ("kurulu olan hiçbir şey" / "kurulu
dosyalar" değişmeden durdu) düzeltilmedi (web kapsam dışı). 2026-10-01'de
düzeltildi (`706c1c91`): iki metin de artık kurulu sürümün ve verilerinin
değiştirilmediğini söyler.

### alpha.80 kaynağından adaya güncelleme: kapsamı belirli gerçek sistem kanıtı (P0.1/P0.2/P0.3, 2026-10-01)

D-025 ilkeleri 2, 4 ve 5; D-024. Yalnız kanıt: ürün değişikliği, şema ya da sürüm
geçişi ve kurtarma davranışı değişikliği yok. P0.1, P0.2 ve P0.3 kısmi kalır.

[upd7](../deploy/e2e/release-recovery/evidence/upd7-20261001/README.md), taban yapısı
mevcut kaynak hattı değil, yayımlanmış `v0.1.0-alpha.80` kaynağı olan ilk koşudur.
Taban, altı dosyalık bir lisans deney bağlantı noktasıyla yeniden derlenmiş etikettir;
güncelleme, geri alma, bootstrap, get ve sürüm betikleri, `deploy/`, `web/` ve
`cmd/agent` etiketle aynıdır (`build/baseline-ref-proof.txt`). İmzalı sürüm arşivi
değildir. Aday, yukarıdaki aday incelemesi düzeltmelerini taşıyan `48d21d58`dir.

- **Debian 13'te ölçüldü, her biri bir koşu.** İyi bir aday kuruldu ve doğrulandı.
  Yeni Panel'in başlaması engellendiğinde kurtarma üç ileri deneme yaptı,
  `retry_scheduled` ve `pause_pending` durumlarını gösterdi,
  `first_failure_code=panel_start_unverified` ile duraklattı; sahip nedeni
  kaldırdıktan sonra bir kez çalıştırılan yazdırılmış sahip yeniden denemesi
  `succeeded/update_verified` ile bitti. Geçiş kusurlu, `payload_restored` anında VM
  sıfırlamalı bir aday alpha.80'e döndü (`rollback_verified`); alpha.80 Panel'i ve
  Agent'ı, adayın kayıtları diskteyken başladı ve hizmet verdi.
- **İlk kayıt.** Root CLI, alpha.80 işçisi hâlâ etkinken `running` okudu. Bu, aday
  güncelleyicinin artık kayıt yazmayan bir işçi için oluşturduğu kayıtla uyumludur;
  hiçbir kanıt dosyası yazanı adlandırmadığı için bu bir çıkarımdır. Kayıt bu tek
  koşuda başarıdan sonra `running` kalmadı.
- **Sahibin gördüğü açıklar (ilk yükseltmenin sınırları; kurulu alpha.80'de
  düzeltilemez).** Otomatik dönüşten sonra alpha.80 Panel'i, sunucu
  `rollback_verified` olduğu hâlde ham hata satırını gösterir, kurtarma okuyucusu
  yoktur ve aynı sürümü yeniden sunar; yalnız root CLI onu başlatmamayı söyler.
  Başlangıçtan sonra yaklaşık 11 sn boyunca kurtarma CLI'si henüz yoktur, yaklaşık 6
  sn daha `observation=unavailable` okur.
- **Ölçülmedi.** alpha.80'den herhangi bir Arch yolu (iki başarısız deneme saklanıyor:
  ilkinde posta profili, ikincisinde güncellemeden önce 404 yanıtlayan tohumlanmış
  site; neden belirlenmedi). İmzalı alpha.80 arşivinin kendisi, bu tabanda cron
  sürekliliği, başlangıç denetimi türü, yönetim kapalı, üretim imzası, lisans
  hizmeti, tarayıcı.

### Boştaki PackageKit hizmeti paket yöneticisi etkinliği değildir (P0.1/P0.2, 2026-10-01)

D-025 ilkeleri 1 (sahibin PackageKit hizmeti yalnız okunur, asla durdurulmaz), 2
(meşgul, boşta ve yanıtlanamayan ayrı kalır; yanıtlanamayan meşgul kalır) ve 3
(güvensiz eylemi gerçek sınırında durdur: bir hizmetin varlığı değil apt/dpkg
kilidi); D-022, D-024.
[upd8](../deploy/e2e/release-recovery/evidence/upd8-20261001/README.md) F1/F2'den
(yalnız alpha.80'de ölçüldü). Kaynak okuması: HEAD'de aynı kural vardı; bu yüzden
HEAD'in kurulumu yalın Ubuntu 24.04'te aynı sıraya düşerdi (ürünün kendi apt
çalışması, ardından yaklaşık 300 sn boşta bekleyen `packagekitd`, ardından sonraki
adımın reddi); ölçülmedi.

- **Değişen.**
  - Tek kural, Agent'ta (`linuxPackageProcessBusyAt`): her çağrı yeri onu
    kullanır - değişiklik kabulü (`HOST_MUTATION_BUSY`), hazırlık okuması,
    güncelleme başlatma kabulü, öksüz işlem kurtarması, posta kaydı kabulü ve
    `update.sh`, `rollback.sh`, sonlandırıcılar ile kurtarma çalışma ortamının
    çalıştırdığı `--check-*-idle` denetimleri. Hiçbir ürün kabuk betiği kendi süreç
    listesini tutmaz (yeni `deploy/test-package-activity-rule-contract.sh`).
  - `packagekitd` yalnız işlem kanıtıyla meşgul sayılır: APT arka ucunu
    çalıştırmıyorsa (`libpk_backend_aptcc.so` bellek haritasında yoksa), bir alt
    süreci varsa (apt indirme yöntemleri, dpkg) ya da
    `/var/lib/dpkg/lock-frontend`, `/var/lib/dpkg/lock`,
    `/var/cache/apt/archives/lock` veya `/var/lib/apt/lists/lock` üzerinde bir
    kilit tutuyor ya da bekliyorsa (`/proc/locks`; bu dosyalarda sahibi
    belirtilmeyen kilit de sayılır). Okunamayan bellek haritası, durum ya da kilit
    tablosu veya ayrıştırılamayan satır meşgul bırakır. Yalnız `/proc` okunur;
    PackageKit'e asla bağlanılmaz, durdurulmaz, sinyal gönderilmez (hizmeti
    başlatabilecek ya da boşta sayacını sıfırlayabilecek D-Bus çağrısı yok).
    Listedeki diğer her ad ve dpkg/apt/rpm/pacman kilit denetimleri değişmedi.
  - Agent'ın paket etkinliği nedeniyle kabul reddi (ve posta kaydınınki) artık
    var olan `package_manager_active` nedenini taşır (aynı sentinel ve metin);
    Panel paket yöneticisi cümlesini gösterir.
  - `HOST_MUTATION_BUSY` ile reddedilen posta profili alt adımı ve kurulum adımı,
    `mail_profile_install_failed` / `server_setup_firewall_failed` (ve diğer adım
    kodları) yerine bu kodu ve nedenin cümlesini korur. Birleşik ya da başka
    nedenler adım kodunu korur.
- **Şema veya sürüm geçişi: yok.** Yeni kalıcı değer, iletişim alanı, kapalı değer
  ya da metin anahtarı yok; `HOST_MUTATION_BUSY` ve `package_manager_active` zaten
  var. Agent ve Panel ikili baytları değişir.
- **Kurtarma davranışı.** Değişmedi. Gerçek bir işlem, tutulan bir kilit ya da
  yanıtlanamayan bir soru öncekiyle aynı biçimde reddeder; ek bekleme ya da
  yeniden deneme yok. Güncelleme, geri alma ve sonlandırıcı denetimleri artık
  boştaki hizmet yüzünden reddedilmez.
- **Kanıt.** Yalnız bileşen ve sözleşme testleri:
  `TestPackageKitIdleDaemonIsNotPackageActivity`,
  `TestPackageKitTransactionIsPackageActivity`,
  `TestPackageKitUnanswerableQuestionStaysBusy`,
  `TestBeginRefusalForPackageActivityNamesThePackageManager`,
  `TestSetupFailuresKeepTheHostBusyCause`,
  `deploy/test-package-activity-rule-contract.sh`. Ubuntu'da gerçek sistem
  denemesi bekliyor.

Açık: Ubuntu'da çalıştırılmadı (Ubuntu'da boştaki `packagekitd`'nin bu kilitlerin
hiçbirini tutmadığı ve alt süreci olmadığı PackageKit'in APT arka ucundan
çıkarıldı, ölçülmedi); aşamaları arasındaki bir PackageKit işlemi (kilit almadan
önce çözümleme) görülmez, dışlamayı kilitler sağlar; APT dışı PackageKit arka
uçları hizmet çalıştıkça meşgul kalır; gerçek paket etkinliği nedeniyle reddedilen
kurulum adımı yine başarısız olur ve yeni incelenmiş plan ister (sınırlı bekleme
yok); kurulum sihirbazı `HOST_MUTATION_BUSY` için başlık eşlemez (genel "dikkat
gerekiyor" metnini gösterir, cümle ayrıntılarda; web kapsam dışı); hangi paket
işinin engellediği adlandırılmaz.

**Düzeltme, 2026-10-01 (upd9).** Yukarıdaki girdi yanlış arka uç dosyasını
adlandırır. [upd9](../deploy/e2e/release-recovery/evidence/upd9-20261001/README.md)
`efcba145`'i yalın Ubuntu 24.04'te ölçtü: PackageKit 1.2.8-2ubuntu1.5 APT arka
ucunu `libpk_backend_aptcc.so` olarak değil
`/usr/lib/x86_64-linux-gnu/packagekit-backend/libpk_backend_apt.so` olarak eşler
(`BackendName 'apt'`; çalışan hizmetin 88 okumasının hepsinde `grep -c aptcc` 0).
Kural bu yüzden hiçbir Ubuntu 24.04 hizmetini tanımadı ve boştaki `packagekitd`
~305 sn'lik ömrü boyunca meşgul kaldı: yeni kurulumda kurulum başladıktan 8 sn
sonra reddedildi, sahip yedi kez denedi, güncelleme başlatma hizmet kapanana dek
reddedildi (upd9 F1). Alt süreç yok ve kilit yok koşulları her okumada sağlandı.
Bileşen testi geçti, çünkü düzeneği aynı yanlış adı kullanıyordu.

- **Değişen.** Hizmet, bir `packagekit-backend` dizininden eşlenen en az bir dosya
  varsa ve bu dosyaların her birinin tam temel adı `libpk_backend_apt.so`
  (ölçülen) ya da `libpk_backend_aptcc.so` (aynı apt-pkg arka ucunun, üst kaynak
  onu "apt" diye yeniden adlandırmadan önceki adı; eski sürümler için tutuldu,
  ölçülmedi) ise APT arka ucunu çalıştırır. Her bellek haritası satırının yol
  sütunu karşılaştırılır, sonek değil: benzer ad (`libpk_backend_apt-x.so`), bu
  adın başka dizinde olması, mutlak olmayan ya da düzgün olmayan yol, değiştirilmiş
  dosya (` (deleted)`), yanında başka bir arka uç ya da hiç arka uç olmaması meşgul
  bırakır. dnf, zypp, alpm ve diğer her arka uç meşgul kalır; okunamayan kanıt
  meşgul bırakır. Alt süreç ve kilit koşulları değişmedi.
- **Ayrıca değişen (upd9 F2, F3).** Agent'ın güncelleme başlatma yanıtı tipli
  nedeni taşır (`SystemUpdateStartResponse.Reason`, eklemeli, eski Agent'ta boş);
  Panel paket etkinliği nedeniyle reddedilen başlatmayı genel
  `PANEL_UPDATE_START_REFUSED` yerine `HOST_MUTATION_BUSY` /
  `package_manager_active` ve o nedenin cümlesiyle yanıtlar; diğer her ret
  değişmedi. Panel'in bu neden için cümlesi artık "CelikPanel dışında bir şey" ya
  da "bir dakika" demez (iş CelikPanel'in kendi önceki adımı olabilir; süresi
  bilinmez).
- **Şema veya sürüm geçişi.** Bir eklemeli iletişim alanı (yukarıda); kalıcı değer
  yok. Agent ve Panel ikili baytları değişir.
- **Kurtarma davranışı.** Değişmedi; boştaki Ubuntu hizmeti artık reddettirmez.
- **Kanıt.** Yalnız bileşen testleri: düzenek artık upd9'un hizmetten okuduğu
  yolları kullanır (`TestPackageKitIdleUbuntu2404DaemonIsNotPackageActivity`
  `efcba145`'te başarısız olur),
  `TestPackageKitIdleLegacyAptccDaemonIsNotPackageActivity`,
  `TestPackageKitUnanswerableQuestionStaysBusy` içinde yeni benzer ad/başka arka
  uç durumları, `TestSystemUpdateStartRefusalForPackageActivityCarriesTheReason`,
  `TestPanelUpdateStartRefusedForPackageActivityNamesThePackageManager`. Ubuntu
  24.04'te gerçek sistem denemesi yeniden bekliyor; Debian 13'ün ve diğer
  sürümlerin arka uç adları ölçülmedi. Yukarıdaki kurulum sihirbazı başlığı açığı
  `fb04289b` ile kapandı.

### Ubuntu 24.04: alpha.80 kaynağından güncelleme ve paket etkinliği kuralı, kapsamı belirli gerçek sistem kanıtı (P0.1/P0.2/P0.3, 2026-10-02)

D-025 ilkeleri 1, 3 ve 6; D-022, D-024. Yalnız yukarıda kaydedilen değişiklikler
(`efcba145`, `c855a757` ile düzeltilen) için kanıt; başka ürün değişikliği, şema ya da
sürüm geçişi yok. P0.1, P0.2 ve P0.3 kısmi kalır.

- **alpha.80 kaynağından güncelleme
  ([upd8](../deploy/e2e/release-recovery/evidence/upd8-20261001/README.md)).**
  Ubuntu'da ilk güncelleme kanıtı; hücre başına bir son koşu, taban upd7'deki gibi
  (etiket lisans deney bağlantı noktasıyla yeniden derlendi, betikler ve Agent
  etiketle aynı). İyi bir aday kuruldu ve doğrulandı; yeni Panel'in başlaması
  engellendiğinde üç ileri deneme, `retry_scheduled`, `pause_pending`,
  `first_failure_code=panel_start_unverified` ile duraklama ve yazdırılan sahip
  yeniden denemesinin bir kez çalıştırılması `succeeded/update_verified` ile bitti;
  geçiş kusurlu, `payload_restored` anında VM sıfırlamalı bir aday alpha.80'e döndü
  (`rollback_verified`); Panel'i ve Agent'ı çalışıyordu. Site, SMTP ve cron yalnızca
  enjekte edilen sıfırlamayla kesildi. upd7'nin sahibin gördüğü açıkları (dönüşten
  sonra alpha.80 Panel'inin ham hata satırı göstermesi ve aynı sürümü yeniden
  sunması; ilk saniyelerde kurtarma CLI'sinin olmaması) burada da yinelenir.
- **Ubuntu'nun ortaya çıkardığı.** Yalın Ubuntu 24.04'te apt, her paket işleminden
  sonra `packagekitd`'yi başlatır ve hizmet yaklaşık 300 sn boşta kalır. alpha.80
  bunu paket yöneticisi etkinliği sayar; bu yüzden kurulumu hücre başına yedi sahip
  denemesi (yaklaşık 45 dakika) gerektirdi. İyi hücre dört kez koşuldu; ilk üçü, düzenek henüz bir sahibin yapacağı
  gibi beklemediği için kurulumda durdu ve saklanıyor.
- **İlk kural tutmadı
  ([upd9](../deploy/e2e/release-recovery/evidence/upd9-20261001/README.md)).**
  `efcba145` `libpk_backend_aptcc.so` arıyordu; Ubuntu 24.04
  `packagekit-backend/libpk_backend_apt.so` yükler. Adayın kendi kurulumu başladıktan
  8 sn sonra reddedildi ve hizmet yalnızca boştayken bir güncelleme başlatma reddedildi.
  Bileşen testleri geçmişti, çünkü düzenekleri aynı yanlış adı taşıyordu.
- **Düzeltilen kural tutuyor
  ([upd10](../deploy/e2e/release-recovery/evidence/upd10-20261001/README.md),
  `c67d1861`'den derlendi).** Adayın kurulumu (`web_mail`, sıradan sahip, bekleme
  yok) `packagekitd` baştan sona canlıyken tek denemede ret olmadan yalıtılmış
  ana makinenin `access_dns` beklemesine ulaştı. Sahibin kendi paket işi sürerken
  güncelleme başlatma `HOST_MUTATION_BUSY`, neden `package_manager_active` ile
  reddedildi; kurulu sürüm ve hizmet süreçleri değişmedi. Hizmet boştayken başlatma
  kabul edildi ve güncelleme doğrulandı. Çalışan hizmetin 176 okumasında yalnız o
  arka uç dosyasını eşledi, çocuğu yoktu ve kilit tutmuyor ya da beklemiyordu;
  Agent yalnızca boştaki hizmetin olduğu 41 gözlemin hepsinde `ready`, gerçek iş
  sırasında 16 gözlemin 16'sında meşgul yanıtladı. Yalın Debian 13'te PackageKit
  yok; paketi aynı arka uç dosya adıyla gelir
  (yalnız dosya listesi, kurulmadı).
- **Ölçülmedi.** Süren bir PackageKit işlemi (hizmetin kendisi için kuralın meşgul
  tarafı yalnız bileşen testleriyle kapsanır); Ubuntu 22.04; `aptcc` adı; Ubuntu'da
  başlatma denetimi türü ve yönetim kapalı; imzalı alpha.80 arşivi; paket
  hizmetleri farklı olabilecek sahibin gerçek sunucu imajı; tarayıcı. Hücre başına
  bir koşu.
- **Açık.** Gerçek paket etkinliği nedeniyle reddedilen bir kurulum adımı bekleyip
  devam etmek yerine hâlâ başarısız olur; başarısız adımın hatası neden alanı
  taşımaz (sihirbaz başlığını Panel'in cümlesinden seçer); yeni Panel bir
  güncelleme içinde başlarken sertifika başlangıç uzlaştırması ve milter bağlama
  için meşgul reddi günlüğe yazar, bunların sonra yeniden denenip denenmediği
  belirlenmedi.

### Güncelleme içinde reddedilen posta başlangıç işi sunucu boşalınca yeniden denenir (P0.1/P0.2, 2026-10-02)

D-025 ilkeleri 2 (meşgul, boş ve bilinmeyen ayrı kalır) ve 3 (gerçek sınırda,
Agent'ın ana makine kirası altındaki kabulünde dur); D-022 (yerel posta
yapılandırması değişmeden çalışmayı sürdürür), D-024.
[upd11](../deploy/e2e/release-recovery/evidence/upd11-20261002/README.md) F2'den:
posta kurulu Debian 13 ve Ubuntu 24.04'te bir güncelleme ya da geri alma içindeki
her Panel başlangıcında iki başlangıç adımı kabulde reddedildi ("another server
change or package-manager task is still running") ve yalnız bir sonraki Panel
başlangıcında çalıştı.

- **Kaynağa göre atlanan.** Sertifika başlangıç uzlaştırmasının yalnız posta
  bağımlıları adımı (`cert_startup_reconcile.go`; soy temizliği, bekleyen
  etkinleştirme ve vhost toplu işi çalıştı): tam posta SNI yayımı (kira altında
  `Agent.SyncMailTLSV2`), TLSA (bu sürümde işlem yapmaz) ve bekleyen sertifika
  giden kutusunun temizlenmesi; ve `Agent.WireMailFilters` (Postfix sanal/arama
  tablosu onarımı, takma ad veritabanı, milter zinciri). Meşgul reddi herhangi bir
  kalıcı iş ya da ana makine değişikliğinden önce gelir.
- **Sahibin kaybettiği.** Kararlı durumda hiçbir şey: ikisi de güncellemenin
  dokunmadığı yerel dosyaları yeniden doğrular. Şu durumlarda önemlidir: (a) o
  başlangıçta bir sertifika giden kutusu satırı (`activation_pending`/
  `dependents_pending`) varsa - güncellemenin yarıda kestiği bir kurulum ya da
  yenileme veya Panel'in başlangıçta çalıştırdığı yenileme turu (yenileme ve vhost
  çağrıları kira almaz, posta adımı alır): nginx yeni sertifikayı sunarken
  Postfix/Dovecot o alan adı için önceki anlık görüntüyü korur ve alan adının
  yeniden denemesine ya da bir sonraki Panel başlangıcına dek giden kutusunu başka
  hiçbir şey tüketmez (yenileme turu yalnız bitimine 30 gün kalan sertifikaları
  seçer); (b) ana makine Berkeley DB'siz bir Postfix'te `hash:` tablolar taşıyorsa,
  bağlamanın "yükseltmede" onardığı durum (o çalışana dek gelen her ileti 451 ile
  reddedilir); (c) bir sürüm ikisinden birinin yazdığını değiştirirse. Kaynak
  okuması; ölçülmedi (upd11 düzeneklerinde güvenli posta sertifikası yoktu).
- **Değişen.** Başlangıç, iki adımdan hangisinin meşgul ana makine nedeniyle
  reddedildiğini bildirir (`hostMutationBusyError`, sonucu belirsiz değil) ve aynı
  günlük satırında Panel'in onu yeniden deneyeceğini söyler. HTTP kabulünden sonra
  tek bir arka plan döngüsü 30 sn'de bir, en fazla 20 deneme (10 dakika) boyunca
  var olan danışma niteliğindeki hazırlık bilgisini (`Agent.ServiceMutationReadiness`
  ve Panel'in işlem denetimi, sessiz) okur ve yalnız boş dediğinde tam olarak
  reddedilen adımı yineler: tam SNI yayımı bir kez, ardından başlangıçtaki her giden
  kutusu alan adı, satır hâlâ bekliyorsa, o alan adının SSL kilidi altında sahibin
  yeniden deneme yolundan; ve bağlama bir kez, bir HTTP işlemi gibi
  `serviceMutationMu` altında. Tamamlanan adım bir daha çalışmaz; meşgul reddi
  yeniden denenir; doğrulanmış hata bir kez günlüğe yazılır ve bir sonraki
  başlangıca bırakılır. Deneme başına en fazla bir günlük satırı: tamamlanma, hata
  ya da sınırda `sudo systemctl restart celikpanel-panel` komutunu (ve alan adının
  SSL sayfasındaki "Etkinleştirmeyi yeniden dene"yi) adlandıran vazgeçme satırı.
  Başlangıç meşgul diye reddedilmediyse hiçbir şey yeniden denenmez.
- **Şema veya sürüm geçişi: yok.** Kalıcı değer, iletişim alanı, kapalı değer ya da
  metin anahtarı yok; Panel ikili baytları değişir, Agent değişmez.
- **Kurtarma davranışı.** Agent'ın ana makine kirası altındaki kabulü belirleyici
  kalır: bir güncelleyici, geri alma ya da başka bir değişiklik ana makineyi
  tutarken adım iş oluşturmadan yeniden reddedilir; hazırlık okuması yalnız
  danışma niteliğindedir. Panel yeniden başlatması aynı adımları başlangıçta yine
  çalıştırır. Giden kutusu baştan sona kalıcı ve sahip tarafından yeniden
  denenebilir kalır.
- **Kanıt.** Yalnız bileşen testleri, gerçek sistem denemesi bekliyor:
  `TestStartupDeferredRetryDecisionRetriesOnlyABusyRefusal`,
  `TestStartupDeferredRetryNoteMatchesThePolicy`,
  `TestStartupDeferredRetryStopsWithTheProcess`,
  `TestStartupDeferredRetryRunsOnceTheHostIsIdle`,
  `TestStartupDeferredRetryNothingDeferredStartsNothing`,
  `TestStartupDeferredRetryGivesUpWithTheOwnerLine`,
  `TestStartupDeferredRetryNeverRepeatsACompletedTask`,
  `TestStartupDeferredRetryDoesNotRepeatAVerifiedFailure`,
  `TestStartupCertificateDependentsRefusedAsBusyCompleteOnceIdle`,
  `TestStartupCertificateDependentsVerifiedFailureIsNotDeferred`,
  `TestStartupMilterWiringRefusedAsBusyIsWiredOnceIdle`.

Açık: gerçek sistemde koşulmadı; bir güncellemenin ya da geri almanın Panel'i
başladıktan sonra ana makineyi ne kadar tuttuğu 10 dakikalık pencereye karşı
ölçülmedi; başlangıçtan sonra oluşan bir giden kutusu satırı (kendi posta adımı
meşgul diye reddedilen bir yenileme) bu döngüyle yeniden denenmez ve alan adının
yeniden denemesini korur; Panel başlangıcındaki yenileme turu ana makine meşgulken
ertelenmez; ertelemeyi hiçbir ekran göstermez (yalnız günlük); bir güncelleme
boyunca güvenli posta sertifikası ölçülmedi.

### Tek bir aday, bütün güncelleme matrisi boyunca (P0.1/P0.2/P0.3/P0.5, 2026-10-02)

D-025 ilkeleri 1 ila 6; D-022, D-024. Yalnız kanıt; bu kayıtta ürün değişikliği
yok. P0.1, P0.2, P0.3 ve P0.5 kısmi kalır.

[upd11](../deploy/e2e/release-recovery/evidence/upd11-20261002/README.md), sahip
tarafından başlatılan güncelleme matrisinin her türünü, önceki koşuların kullandığı
art arda gelen yapılar yerine tek bir yapıda, `48e54657` üzerinde koştu (alpha.80
hücreleri başlangıç sürümleri için aynı işlemenin ikinci bir yapısını kullanır): 20
hücre, 23 koşu, üç hücre iki kez koşuldu.

- **Adayın kendi başlangıç sürümünden.** Debian 13: iyi, `payload_restored`
  noktasında sanal makine sıfırlamasıyla kusurlu, başlangıç denetimi, gerçek
  başlatma, sahibin devamı, yönetim kapalı yeniden başlatma. Arch: gerçek başlatma
  olmadan aynısı; ikinci hata `runtime_verified` noktasında bir SIGKILL. Ubuntu
  24.04: iyi, kusurlu, sahibin devamı, başlangıç denetimi, yönetim kapalı yeniden
  başlatma. Her iyi güncelleme doğrulandı, kusurlu ve başlangıç denetimi adaylarının
  hepsi kendiliğinden geri döndü, her ileri duraklama `pause_pending` ve
  geri yüklenen yenilemeyi gösterdi (Arch: "zaten kendi durumunda"), sahibin her
  yeniden denemesi bir kez çalıştı ve `succeeded/update_verified` ile bitti, üç
  yönetim kapalı yeniden başlatmanın üçü de hizmet verdi. Ubuntu'da kurulum,
  altı koşunun hepsinde `access_dns` beklemesine tek denemede ulaştı.
- **alpha.80 kaynağından** (lisans test bağlantısıyla yeniden derlendi): Debian 13
  iyi, kusurlu ve sahibin devamı; Ubuntu 24.04 iyi. Hepsi upd7 ve upd8'deki gibi;
  alpha.80 sınırları yinelenir (ham hata satırı, kurtarma okuyucusu yok ve geri
  dönüşten sonra aynı sürümün yeniden önerilmesi; yaklaşık 10 sn kurtarma komut
  satırı yok; Ubuntu'da yedi kurulum denemesi).
- **Temiz değil.** Ubuntu başlangıç denetimi: geri alma iki kez kaydedildi, ancak
  ilk koşu bir düzenek yarışında başarısız oldu ve ikincide ana makine uykuya
  girdi, bu yüzden iş yükü denetimleri geçersiz; Arch yönetim kapalı, bir düzenek
  cron penceresi kusurundan sonra ikinci bir koşu gerektirdi; Debian gerçek
  başlatma, bir kurulum reddinden sonra ikinci bir koşu gerektirdi (sonraki madde).
- **Kaydedilen.** (1) Posta bulunan bir sunucuda bir güncelleme ya da geri alma
  içinde başlayan Panel, sunucu tutulduğu için posta SNI yayımını ve milter
  bağlamasını atladı ve bunlar bir sonraki başlangıcına kadar yapılmadan kaldı;
  `6b6f8a0c` ile düzeltildi (sonraki kayıt), gerçek sistemde henüz ölçülmedi. (2)
  Bir Debian kurulum reddi (`HOST_MUTATION_BUSY`), webmail paket kurulumundan
  yaklaşık 10 sn sonra, meşgul işlem adlandırılmadı; aynı adım dokuz başka Debian
  koşusunda geçti. (3) Agent bir güncelleme içinde hiç `package_manager_active`
  yanıtı vermedi.
- **Çalıştırılan değişen yollar:** bir alpha.80 çalışanı için ilk durum kaydı
  (çıkarımla, dört hücre), `pause_pending` (beş koşu), ileri duraklamada yenileme
  geri yükleme, curl ön denetiminin yalnız geçen dalı. **Çalıştırılmayan:** curl
  reddi, başarısız kurtarma alt işleminden sonra işaretçisiz bitiş, ana makine adı
  ya da başında sıfır olan dinleme adresleri, `packagekitd` boştayken başlatılan bir
  güncelleme, Arch ya da Ubuntu'da gerçek başlatma.
- **Kanıtlanmayan.** Tekrarlanabilirlik (hücre başına bir koşu); imzalı alpha.80
  arşivi; üretim imzalaması, gerçek sürüm kaynağı, lisans hizmeti, DNS, yenilemenin
  kendisi, bir tarayıcı, güç kaybı; posta sertifikası olan bir sahip için atlanan
  posta adımlarının etkisi (düzeneklerde yoktu).

#### Debian 13'te ölçüldü (aynı tarih)

[upd12](../deploy/e2e/release-recovery/evidence/upd12-20261002/README.md),
`6b6f8a0c` ile derlendi: iyi aday, `payload_restored` anında sıfırlamalı kusurlu
aday ve sahibin devamı; `web_mail` profili, her biri bir koşu. Her hücrede
işlemin içinde başlayan Panel, yeni cümleyle iki başlangıç satırını yazdı ve
başlangıcından 38 ila 39 sn sonra tek bir deneme iki adımı da tek bir günlük
satırıyla tamamladı; ikinci deneme olmadı, 45 sn sonra da başka yazma olmadı.
Doğrulama bozulmadı: her işlem, ilk yazmadan 17 ila 25 sn önce son durumunu
kaydetmişti ve süreler upd11 ile örtüşüyor. Kaydedilen: her posta SNI yayımı,
bu değişiklikten önce de sonra da, adım tamamlanmasına rağmen `postfix/postmap …
fatal: unsupported map type: lmdb` satırını günlüğe yazıyor (günlüğü okuyan sahip,
hiçbir şeyi değiştirmeyen bir "fatal" satırı görür; açık); yeniden deneme, yerel posta
dosyalarını aynı içerikle yeniden yazıyor (sözleşmede yazdığı gibi onları yeniden
öne sürüyor). Ulaşılmayan: ikinci deneme, vazgeçme satırı, doğrulanmış bir başarısızlık,
bekleyen sertifika yeniden denemesi; düzenekte güvenli posta sertifikası yok;
Ubuntu ve Arch koşulmadı.

### Sürüm adayının kesin kodu, güncelleme matrisinin tamamında (P0.1/P0.2/P0.3/P0.5, 3 Ekim 2026)

D-025 ilkeleri 1 ila 6; D-022, D-024. Yalnız kanıt; ürün değişikliği yok. P0.1,
P0.2, P0.3 ve P0.5 kısmi kalır.

[upd13](../deploy/e2e/release-recovery/evidence/upd13-20261002/README.md),
önceki girişin matrisini bir kez daha `f6cdd5a0` üzerinde koştu; bu, bu adayın
bütün ürün değişikliklerini taşıyan işlemedir (alpha.80 hücreleri
`v0.1.0-alpha.80` kaynağından, test lisansı bağlantı noktasıyla başlar ve aynı
işlemenin ikinci bir yapısına güncellenir): 20 hücre, 21 koşu; bir Arch temel
kurulumu bir düzenek durum okuma yarışıyla durdu ve yeniden koşuldu. Her tam
koşu (21'den 20'si) upd11'deki gibi bitti: her iyi güncelleme doğrulandı, her
kusurlu ve başlangıç denetimi adayı platformun ikinci arızasından sonra
otomatik olarak geri döndü, Debian'da gerçek başlatma duraklaması
`pause_pending` ve geri yüklenen yenilemeyle, her sahip yeniden denemesi bir kez
`succeeded/update_verified` durumuna koşuldu, yönetim kapalıyken üç yeniden
başlatmanın üçünde de hizmet sürdü, Ubuntu başlangıç denetimi ilk temiz
koşusuyla, Ubuntu'da kurulum beş koşunun hepsinde tek denemede. Aday ürün
kusuru yok.

- **Ertelenen posta adımları (`6b6f8a0c`), şimdi üç platformun posta
  hücrelerinde.** Bir işlemin içinde başlayan on üç Panel, yeniden deneme
  cümlesiyle iki reddi de günlüğe yazdı; 30 sn'den uzun yaşayan on bir tanesi
  her iki adımı 38 ila 40 sn arasında tek denemede, her biri tek günlük
  satırıyla ve tekrar olmadan tamamladı; sahibin ilk denemeden önce durdurduğu
  iki Panel (yönetim kapalı) işi yeniden başlatmadan sonraki bir sonraki
  başlangıcında yaptı. Hiçbir işlemin doğrulaması bozulmadı. İlk denemenin
  ötesindeki yeniden deneme (yine meşgul, doğrulanmış başarısızlık, vazgeçme
  satırı, bekleyen sertifika yeniden denemesi) ulaşılmadı.
- **Çalıştırılmayan değişen yollar** (upd11 ile aynı): curl reddi, başarısız
  kurtarma alt işleminden sonra işaretçisiz bitiş, ana makine adı ya da başında
  sıfır olan dinleme adresleri, bir güncelleme içinde bildirilen paket
  etkinliği. Bir alpha.80 çalışanı için ilk durum kaydı yine durum dizisinden
  çıkarılmıştır.
- **Tekrarlanan sınırlar.** Dönüşten sonraki alpha.80 Panel ham başarısızlık
  satırını gösterir, kurtarma okuyucusu yoktur, aynı sürümü yeniden sunar ve
  posta adımlarını yeniden deneme olmadan atlar; başlangıçtan sonra durum
  olmadan ya da durum okunamaz hâlde yaklaşık 17 sn; Ubuntu'da yedi kurulum
  denemesi. CLI, bir sahip devam ettirme koşusunda, kurtarma kaydı görünmeden
  önce 18 sn boyunca bir kez `failed/update_failed` okudu (upd11'de de bir kez
  görüldü). postmap lmdb "fatal" satırı artık Debian'ın yanında Ubuntu'da da
  görülüyor.
- **Kanıtlanmayan.** Tekrarlanabilirlik (hücre başına bir koşu); Arch ya da
  Ubuntu'da gerçek başlatma; güvenli posta sertifikaları; imzalı alpha.80
  arşivi; üretim imzalaması, gerçek sürüm kaynağı, lisans hizmeti, DNS,
  yenilemenin kendisi, bir tarayıcı, güç kaybı; panel kaldırma.

### Açık sayfayı yalnızca bilinen olumsuz erişim sonucu değiştirir (P0.2, 2026-10-08)

D-025 ilkeleri 2, 3 ve 6; D-024. P0.2 kısmi kalır, hiçbir kabul işi kapanmaz.
Kaynak durumu, bileşen testleriyle; 8 Ekim 2026'da tek bir gerçek tarayıcıda,
yerel bir taklit sunucuya karşı incelendi ve düzeltildi (aşağıdaki "Tarayıcı
incelemesinden sonra düzeltilenler"); gerçek
sistem koşusu yok, kurulu panele dokunulmadı, lisans hizmetine bağlanılmadı.

**Bildirilen.** v0.1.0-alpha.81 çalışan kurulu bir sunucunun sahibi: bir sayfadan
bir süre ayrılınca ekranın tamamı "Lisans durumu kontrol edilemedi" oldu, eylem
"Panel erişimini kontrol et" idi; dönünce panel geri geldi, ama bırakıldığı
yerde değildi. Açık pencere, yazılanlar ve seçili sekme gitmişti. Aynı ekran,
günler önce bitmiş bir güncelleme için "Güncelleme ve kurtarma durumu:
Güncelleme doğrulandı" gösteriyordu. Lisans baştan sona geçerliydi.

**Mekanizma (`0f9e1067` kaynağından okundu, o sunucuda gözlenmedi).** Sunucunun
erişim kararı en çok 60 sn geçerlidir (`internal/licensing/license.go:28,197`,
`cmd/panel/license.go:225`). `web/src/components/LicenseOnboarding.tsx` içinde
hem 60 sn'lik aralık (`:55`) hem de süre dolmadan 15 sn önceki yenileme
(`:81-83`) gizli sekmeyi atlıyordu; süre zamanlayıcısı (`:84-88`) ardından
`allowed: null, failed: true` yazıyor, `:115` uygulamanın yerine tam kurtarma
sayfasını döndürüyor ve bütün sayfalar kaldırılıyordu. Odak (`:56,65`) yeniden
okuyor ve uygulama sıfırdan kuruluyordu. Okumaları süre dolduktan sonra yavaş
kalan ya da başarısız olan görünür bir sekme de aynı yola giriyordu.
`web/src/App.tsx` içindeki ilgili yollar: `PANEL_STARTING` ya da
`AUTH_STATUS_UNAVAILABLE` taşıyan her API yanıtı açık uygulamanın yerini
alıyordu (`:492-501`, `:509-513`); girişten sonraki ya da yüklemedeki hazır olma
okuması henüz sürerken "Panelin hazır olma durumu kontrol edilemedi" olarak
çiziliyordu (`:509-513`, `RecoveryAccess.tsx:106-107`); 401, giriş formunu
nedensiz gösteriyordu (`:486-491`, `:508`); `main.tsx:19-27`, arayüzün bir
parçası yüklenemediğinde tek söz etmeden yeniden yüklüyordu. Kurtarma sayfası,
kayıtlı güncelleme kaydını sonucu ne olursa olsun her yöneticiye çiziyordu.

**Değişen (yalnızca tarayıcı).** Bir kapı ekranı yalnızca BİLİNEN olumsuz sonuçta
değiştirir: eksik, süresi dolmuş ya da geçersiz olduğu bildirilen lisans,
doğrulanmış 401 ya da çıkış. Bilinmeyen ya da yalnızca henüz yenilenmemiş durum
açık sayfaları yerinde bırakır.

- `AccessHold` (yeni), erişim doğrulanmamışken sayfaları bağlı tutar ve
  erişilmez yapar: alt ağaç `inert` olur ve yardımcı teknolojiden gizlenir, ona
  yönelen olaylar yakalama aşamasında durdurulur, içine düşen odak dışarı
  alınır. Sunucu erişimi doğrulayana kadar içindeki hiçbir şey kullanılamaz;
  sunucu, güncel karar olmadan yönetim isteklerini eskisi gibi kendisi reddeder.
  Bırakıldığında odak, bulunduğu alana döner.
- 1,5 sn içinde yanıtlanan okuma hiçbir şey çizmez. Daha yavaş olan, erişimin
  kontrol edildiğini söyleyen kipli bir katman çizer. Erişimi doğrulamadan
  yanıtlanan okuma nedeni, kimsenin işlem yapması gerekmediğini ve sayfanın
  kaldığı yerden devam edeceğini çizer. Katman, kapatma yolu olmayan ortak
  diyalogdur; etkisiz alt ağacın dışında ve işlem katmanının üstündedir.
- Gizli sekme: süre dolduğunda karar kullanılmaz olur; bu başarısız okuma olarak
  kaydedilmez ve hiçbir şey okunmaz. Dönüş (görünürlük ya da odak) süreyi saate
  göre uygular; böylece geciktirilmiş bir zamanlayıcı süresi dolmuş kararı
  kullanımda bırakamaz. Dönüş tek bir okuma başlatır.
- Bilinmeyen durumda lisans yanıtı görünür sekmede 5 sn'de bir okunur (önce: 60
  sn'de bir ve odakta); oturum ve hazır olma 10 sn'de bir, artık okunamayan
  oturum için de (önce: yalnızca odakta). 30 sn sonra katman, bedeliyle birlikte
  "CelikPanel’i yeniden yükle" eylemini ekler.
- Açık bir sayfanın isteğinden gelen `PANEL_STARTING` ve
  `AUTH_STATUS_UNAVAILABLE` aynı bekletmeyi kullanır. Oturum durumunu yalnızca
  ilk bildirim değiştirir ve tek bir okuma başlatır; reddedilmeyi sürdüren
  sayfalar onu yeniden başlatamaz. Yinelenen lisans retleri için de aynısı
  geçerlidir.
- İlk yükleme ve giriş: süren oturum ve hazır olma okumaları "kontrol ediliyor"
  durumudur. "Kontrol edilemedi" için başarısız olmuş ya da zaman aşımına
  uğramış bir okuma gerekir. Tam kurtarma sayfası, henüz hiçbir şeyin bağlı
  olmadığı yükleme için kalır.
- Kayıtlı güncelleme kaydı, erişim ya da hazır olma kapısında yalnızca süren,
  başarısız olan, başarısızlıktan sonra geri alınan ya da sonucu okunamayan
  işlem için çizilir. Doğrulanmış güncelleme ya da kayıtlı işlem yokluğu hiçbir
  şey çizmez ve okunmaz. Yüklenemeyen arayüzün sayfası tam okuyucuyu korur.
- Açık sayfanın altında doğrulanan 401, giriş formunu nedeniyle gösterir. Adres
  korunur; giriş yapmak aynı sayfayı açar.
- Güncellemeden sonra yüklenemeyen arayüz parçası: neden gösterilir, sonra sayfa
  yeniden yüklenir; eskisi gibi 30 sn'de bir kez (önce 4 sn boyunca tek satır;
  tarayıcı incelemesinden beri 7 sn boyunca ortak pencere, aşağıya bakın). Hiçbir
  şey çizilmeden önce eskisi gibi hemen yeniden yüklenir.

**Değişmeyen.** Sunucu tarafındaki karar, 60 sn'lik geçerliliği, sunucunun karar
olmadan reddettikleri ve bilinen olumsuz sonucun ekranda yaptığı (etkinleştirme
sayfası, `/activate` yönlendirmesi, kiracı iletisi). Karar süresinden sonra
kullanılmaz ve uzatılmaz. Güncelleme izleyicisi, bekletme açıklanırken tam
olarak kurtarma sayfası gösterilirken olduğu gibi duraklatılır.

**Katmanın altındaki istekler duraklatılmaz.** Sunucu, güncel kararı yokken her
yönetim isteğini reddeder; bu yüzden katmanın altındaki bir sorgu hiçbir şeyi
değiştiremez. İstekleri tarayıcıda bekletmek, sunucuyla eşgüdümlü tutulan muaf
kurtarma ve güncelleme yolları listesi gerektirirdi; bekletilen istek de daha
sonra, kimsenin seçmediği bir anda çalışırdı. Sorgu yapan altı ekran için
kaynaktan okunan: pano değerleri ve uygulama durumu reddedilen sorguyu yok
sayar; panodaki ve bileşenler sayfasındaki sunucu değişikliği hazırlığı bir
sonraki okumaya kadar "doğrulanmadı" olur; izleme, grafiğini bir sonraki okumaya
kadar boşaltır; otomatik yenilemesi açık alan adı günlük görüntüleyicisi,
reddedilen her sorguda genel hata bildirimini katmanın arkasında gösterir;
kurulum kendi yeniden bağlanma yönlendirmesini gösterir. Hiçbiri yazılanı silmez.

**Şema veya sürüm geçişi.** Yok. Sunucu kodu, API alanı, saklanan kayıt ya da
tarayıcı depolama biçimi değişmez. Ekran kataloğuna on bir metin eklenir (EN ve
TR); `recovery.startingHelp` metninden bir cümle çıkarılır. Önceki arayüzü
çalıştıran sekme, yeniden yüklenene kadar önceki davranışı sürdürür.

**Kurtarma davranışı.** Erişim yeniden doğrulandı: bekletme biter, aynı sayfa
devam eder. Bekletme sırasında bilinen olumsuz sonuç: sayfalar kaldırılır ve
mevcut kapı gösterilir. Oturum sona erdi: nedeniyle giriş formu, aynı adres,
yazılanlar olmadan. Hâlâ bilinmiyor: katman kalır, okumalar sürer; sahip kontrol
edebilir ya da belirtilen bedelle yeniden yükleyebilir. Metin parçası gelmemişse
katman yine engeller ve yalnızca erişimin kontrol edildiğini söyler.

**Kanıt.** Yalnızca bileşen testleri: `web/tests/access-hold-runtime.test.mjs`
(yeni) ile `license-onboarding-runtime`, `recovery-access-runtime` ve
`panel-handover` içindeki güncellenen durumlar. Kapsanan: gizli sekmede süresi
dolan karar (sayfa kaldırılmaz, gizliyken okuma yok, dönüşte tek okuma, hiçbir
şey çizilmez), geciktirilmiş zamanlayıcı, yazılanı, seçili sekmeyi ve açık
pencereyi koruyan sayfanın üzerinde açıklanan bekletme, durdurulan olaylar ve
odak, bekletmeden her bilinen olumsuz sonuç, ilk yüklemede ve girişten sonra
kontrol durumu, gerçek fetch yakalaması üzerinden reddedilen arka plan
istekleri, kapıda bitmiş güncelleme, adresi değişmeyen sona ermiş oturum ve
yeniden yükleme satırı. 576 web testi geçer. Üretim derlemesi: kritik açılış
302,29 KiB ham / 93,46 KiB gzip (sınırlar 361 / 110), Ayarlar sayfası 272,99 /
79,77 KiB (sınırlar 280 / 80); hiçbir sınır yükseltilmedi. Tasarım denetleyicisi
değişen dosyalarda bulgu bildirmiyor.

**Tarayıcı incelemesinden sonra düzeltilenler (8 Ekim 2026).** İlkeler 2, 3 ve 6;
D-024. P0.2 kısmi kalır ve hiçbir kabul işi kapanmaz. `8a65d4ca` üzerinde,
gerçek bir tarayıcıda ve yerel bir taklit sunucuya karşı yapılan ilk geçiş,
bileşen testlerinin göstermediği kusurları gösterdi; bunlar aynı değişiklikte
düzeltildi ve geçiş yinelendi. Neyin kapsandığı ve kapsanmadığı
[işlem yönlendirmesinde](OPERATION-GUIDANCE.tr.md#erişim-ve-hazır-olma-kontrolleri-sayfayı-korur-açıklanan-bekletme-kontrol-durumu-sona-eren-oturum-2026-10-08)
kayıtlıdır.

- Katman, bileşen işlemi katmanının ve güncelleme kilidinin üstünde çizilir
  (100 ve 110'un üstünde 120) ve klavye odağını ikisine karşı da tutar. Önce
  güncelleme kilidi (110) katmanın (105) üstündeydi. Bekletme başladığında
  güncelleme kilidi yine bırakılır; çünkü izleyici duraklar.
- Katman ya da yeniden yükleme penceresi çizilirken sayfadaki tek karartma odur:
  altındaki her karartma kaldırılır (`web/src/index.css`, `:has()`). Üst üste
  iki karartma, katmanın korunduğunu söylediği sayfayı okunmaz kılıyordu.
  `:has()` desteklemeyen tarayıcı eskisi gibi iki karartmayı da çizer.
- Katmanın başlığı, odak halkası çizmeden programla odak alır; "kontrol
  ediliyor" katmanında boş gövde yoktur; güvenli adres bir adres gibi bölünür.
- Etkinleştirme sayfası kayıtlı güncelleme kaydını, diğer kapılar gibi yalnızca
  bitmemiş bir işlem için çizer. Lisans kararının yanında "Bu tarayıcıda kayıtlı
  güncelleme işlem kimliği yok…" gösteriyordu.
- Yüklenemeyen parçadan sonraki yeniden yükleme, her şeyin üstündeki ortak
  penceredir: neden, kaydedilmemiş girdinin kaybolacağı ve yeniden yüklemeyi öne
  almak için "CelikPanel’i yeniden yükle". 7 sn sonra kendiliğinden yeniden
  yüklenir. Altındaki sayfa örtülür.
- Erişim yolunun kendi verdiği kodlu ret artık ret olayını başlatmaz; erişim
  bilinmezken reddedilen bir istek en çok 5 sn'lik yeniden kontrol sıklığında
  okuma başlatır. Erişim yolu 200 ve tipli bir gövdeyle yanıt veren bugünkü
  sunucuyla ulaşılamaz; 28,7 sn'de 10.581 okuma üreten yapay bir 503 ile bulundu.
- Bekletme metni artık bir aralık söylemez ("birkaç saniyede bir"); ilk yükleme
  sayfaları kendiliğinden yeniden okuduklarını söyler.

Şema veya sürüm geçişi: yok. Sunucu kodu, API alanı, saklanan kayıt ya da
tarayıcı depolama biçimi değişmez; ekran kataloğuna bir metin eklenir ve beş
metin değişir (EN ve TR). Kurtarma davranışı yukarıdaki gibidir; tek fark,
yüklenemeyen parçadan sonraki yeniden yüklemenin artık öne alınabilmesidir.
Kanıt: güncellenen `access-hold-runtime`, `recovery-access-runtime`,
`dialog-shape-contract` ve `boot-copy-contract` testleri ile yeni `address-link`
testi; 616 web testi geçer. Üretim derlemesi: kritik açılış
303,73 KiB ham / 93,97 KiB gzip (sınırlar 361 / 110), Ayarlar sayfası
272,99 / 79,76 KiB (sınırlar 280 / 80); hiçbir sınır yükseltilmedi. Tasarım
denetleyicisi değişen dosyalarda bulgu bildirmiyor. Tarayıcı geçişi, taklit
sunucuya karşı tek bir Chrome'dur: gerçek sistem koşusu değildir ve hiçbir şeyi
kapatmaz.

**Açık.**

- Yalnızca tek bir Chrome'da, taklit sunucuya karşı görüldü (8 Ekim 2026): gizli
  sekmede zamanlayıcı geciktirmesi, görünürlük ve odak olaylarının sırası,
  `display: contents` öğesinde `inert`, odak döndükten sonra imleç, işlem
  katmanına ve güncelleme kilidine göre katman sırası, masaüstü ve telefon
  genişliğinde EN ve TR. Doğrulanmadı: ekran okuyucu duyurusu, başka herhangi
  bir tarayıcı, gerçek sunucu.
- Her sayfanın, katmanın altında kendi isteği reddedildiğinde ne yaptığı yalnızca
  sorgu yapan altı ekran için okundu; sayfa sayfa incelenmedi ve gözlenmedi.
  Günlük görüntüleyicisinin yinelenen hata bildirimi ve boşalan izleme grafiği
  olduğu gibi bırakıldı. Yanıtı kaybolan işlem, eskisi gibi kendi sözleşmesiyle
  uzlaştırılır.
- Gönderilmemiş girdi gerçek bir yeniden girişte korunmaz.
- Her sekme kendi başına bekletir; sekmeler arasında hiçbir şey paylaşılmaz.
- Sahibin sunucusunda neden saptanmadı; mekanizma koddan okundu.

### Başarısız bir okuma artık üç ayar ekranının sahibin durumunu ezmesine yol açmaz (ilkeler 1-4 ve 6, 2026-10-08)

D-025 ilkeleri 1 (sahibin değişikliklerini algıla; onları tercih edilen bir
yapılandırmayla asla değiştirme), 2 (bilinmeyen, yok demek değildir), 3 (güvensiz
yazıyı kendi sınırında durdur), 4 (bir değişiklik önce ön görüntüsünü okur) ve 6
(ekran varsayılanı değil, yetkili durumu gösterir); D-022, D-024. Hiçbir P0 işi
kapanmadı ya da ilerlemedi. `v0.1.0-alpha.81` kaynağının salt okunur
doğrulamasında bulundu; kurulu bir sunucuda gözlenmedi.

- **alpha.81'de doğrulanan.** Bunun dışında sağlıklı bir sunucuda tek bir
  başarısız okuma üç yerde yeterliydi.
  - *Sunucu posta politikası.* Başarısız bir `GET /mail/policy`, formu 25 MB,
    DNSBL kapalı ve hız sınırı yok hâlinde, Kaydet etkin olarak bırakıyordu.
    Kaydet, `smtpd_recipient_restrictions` değerini üç sabit girdi ve bölgelerle
    yeniden yazıyor, `message_size_limit` ile `smtpd_client_message_rate_limit`
    değerlerini ayarlıyor ve Postfix'i yeniden yüklüyordu. Agent ayrıca başarısız
    bir `postconf` okumasını başarıyla birlikte sıfır olarak yanıtlıyordu ve her
    kayıt, iyi bir okumadan sonra bile, sahibin eklediği kısıtları düşürüyordu;
    çünkü okuma onları hiç döndürmüyordu.
  - *Otomatik yedek zamanlaması.* Başarısız bir zamanlama okuması "kapalı /
    günlük / dosyalar / 7" formunu düzenlenebilir bırakıyordu. Aç, bunu gerçek
    zamanlamanın üstüne yazıyordu: tam yedek yalnız dosya yedeğine dönüyor ve
    sonraki çalışma 7'yi aşan zamanlanmış kopyaları buduyordu.
  - *Zamanlanmış görevler.* `crontab -l` komutunun herhangi bir nedenle başarısız
    olması boş crontab diye okunuyordu. Liste "Zamanlanmış görev yok" diyor ve
    eklenen tek görev bütün crontab'ın yerine geçiyordu.
- **Değişen.**
  - *Bilinmeyen bir hatadır.* Posta politikası okuması, crontab okuması ve cron
    listesi, geçerli durum okunamadığında hata yanıtlar; onun yerine sıfır,
    varsayılan ya da boş liste konmaz. `crontab -l` yalnız çıkış durumu 1, çıktı
    yok ve standart hatada tam olarak `no crontab for <kullanıcı>` olduğunda
    (komut `LC_ALL=C` ile çalışır) "crontab yok" sayılır; diğer her başarısızlık
    bilinmeyendir. Bir `postconf` değeri, yalnız komut başarılı olup bir değer
    satırı yazdığında bilinir.
  - *Sürümlü yazılar.* Her okuma yerel durumun bir sürümünü döndürür: dört
    Postfix değerinin (`message_size_limit`, `smtpd_recipient_restrictions`,
    `smtpd_client_message_rate_limit`, `anvil_rate_time_unit`), crontab
    baytlarının ya da zamanlama ayarlarının özeti (çalışma durumu dışarıda kalır;
    böylece bir arka plan çalışması bir kaydı eskitmez). Her yazı onu taşımak
    zorundadır. Sürüm yoksa: `409 SETTINGS_VERSION_REQUIRED`. Geçerli durum
    farklıysa: `409 SETTINGS_CHANGED`. Ön görüntü okunamıyorsa:
    `502 CURRENT_SETTINGS_UNREADABLE`. Üçünde de hiçbir şey yazılmaz. Posta ve
    cron için kararı Agent, kaynak başına tek kilit altında verir (Panel de eksik
    sürümü Agent'ı çağırmadan reddeder); zamanlama yazısı, satır hâlâ okunan
    ayarları tutuyorsa geçerli olan tek bir deyimdir.
  - *Alıcı kısıtları korunur.* Yazıcı listeyi artık baştan kurmaz. Postfix
    listeyi virgül ve boşlukta aynı biçimde böler ve bir argümanı sonraki öge
    olarak okur; bu yüzden her ögeyi sırasıyla korumak sahibin anlamını korur.
    Panel yalnız `reject_rbl_client <düz bölge>` girdilerini çıkarır ya da ekler
    (var olanların yanına, yoksa sona), sahibin ayraç biçimini korur ve istenen
    bölgeler zaten oradaysa hiçbir şey yazmaz. Boş bir değer yine `permit_mynetworks,
    permit_sasl_authenticated, reject_unauth_destination` tabanını alır. Yanıt
    süzgeçli ya da `warn_if_reject` arkasındaki bir DNSBL girdisi sahibindir ve
    ona dokunulmaz.
  - *Tahmin yerine ret.* Değer başka bir ayara başvuruyorsa (`variable`),
    kapanmamış bir süslü ayraç ya da bölgesiz bir `reject_rbl_client` içeriyorsa
    (`malformed`), iki permit girdisini birden içermeyen elle yazılmış bir
    listeyse (`no_baseline`) ya da `permit`, `reject` veya `defer` ile bitiyor ve
    yenisinin yanına konacağı bir DNSBL girdisi taşımıyorsa (`terminal`), DNSBL
    değişikliği `409 MAIL_POLICY_RESTRICTIONS_UNMANAGED` ile reddedilir. İleti
    boyutu ve hız yine kaydedilir. Okuma aynı gerekçeyi bildirir ve ekran o
    durumda DNSBL denetimi sunmaz.
  - *Yalnız değişen yazılır*, tek bir `postconf -e` ile; Postfix de yalnız o
    zaman yeniden yüklenir. 9 MB olarak gösterilen 10240000 baytlık bir sınır,
    ona dokunmayan bir kayıtla yuvarlanmaz. Panel'in aralığı dışındaki bir değer
    25 MB ile değiştirilmek yerine `400 MAIL_POLICY_INVALID` ile reddedilir; düz
    alan adı olmayan bir bölge de sessizce düşürülmek yerine reddedilir.
  - *Yinelenen cron görevleri.* Aynı zamanlama ve komutun yeniden eklenmesi
    `409 CRON_JOB_DUPLICATE` ile reddedilir (devre dışı bir kopya da sayılır; iki
    satır tek kimliği paylaşırdı). Yazılan crontab her zaman satır sonuyla biter.
  - *Ekranlar.* Üç ekran `loading | known | unknown` durumunu tutar. Yüklenirken
    bir okuma satırı, bilinmeyende Tekrar dene ile "yüklenemedi" gösterilir;
    ikisinde de form, "kapalı" durumu ya da boş liste gösterilmez. Eskimiş bir
    kayıt yazılanı korur, Kaydet'i devre dışı bırakır ve yeniden yüklemeyi sunar.
- **Şema veya sürüm geçişi.** Kalıcı şema ve geçiş yok: `main.cf`, crontab'lar ve
  `backup_schedules` biçimlerini korur. Eklemeli iletişim alanları: posta
  politikasında `version` ve `dnsbl_locked`, cron listesinde ve üç cron isteğinde
  `version`, Agent'ın posta politikası yanıtında `code` ve `reason`, zamanlama
  okuma ve yazma yanıtlarında `version`. **Artık zorunlu:**
  `PUT /api/v1/mail/policy`, `PUT …/backups/schedule`, `POST` ve `PUT …/cron`
  gövdesinde, `DELETE …/backups/schedule` ve `DELETE …/cron` isteklerinde sorgu
  değeri olarak `version`. Yeni ret kodları: `CURRENT_SETTINGS_UNREADABLE`,
  `SETTINGS_VERSION_REQUIRED`, `SETTINGS_CHANGED`, `CRON_JOB_DUPLICATE`,
  `MAIL_POLICY_RESTRICTIONS_UNMANAGED`, `MAIL_POLICY_INVALID`. Farklı sürümlerdeki
  Panel ve Agent bu üçünü yazamaz: yeni Panel, eski Agent'ın sürümsüz listesini
  reddeder; yeni Agent de eski Panel'i reddeder.
- **Kurtarma davranışı.** Her ret herhangi bir yazıdan önce gelir; telafi edilecek
  bir şey yoktur. Sahip sayfayı yeniden yükler ve geçerli duruma göre yeniden
  karar verir; hiçbir okuma bir yazıya dönüşecek biçimde yeniden denenmez.
  Reddedilen bir DNSBL değişikliği için sahip `/etc/postfix/main.cf` içindeki
  `smtpd_recipient_restrictions` değerini düzenler ve Postfix'i yeniden yükler.
  Postfix, cron ve zamanlanmış yedekler Panel olmadan eskisi gibi çalışmayı
  sürdürür.
- **Kanıt.** Yalnız bileşen testleri; gerçek sistem denemesi yok. Agent:
  `TestPlanRecipientRestrictionsPreservesWhatThePanelDoesNotManage`,
  `TestPlanRecipientRestrictionsRefusesWhatItCannotPlaceWithCertainty`,
  `TestGetMailPolicyReportsAFailedReadAsAnErrorNotAsZeros`,
  `TestSetMailPolicyRefusesWithoutACurrentVersion`,
  `TestSetMailPolicyWritesOnlyTheValuesThatChanged`,
  `TestSetMailPolicyKeepsOwnerAddedRestrictions`,
  `TestSetMailPolicyRefusesToRewriteRestrictionsItCannotPlace`,
  `TestSetMailPolicyRefusesInvalidValuesInsteadOfSubstitutingDefaults`,
  `TestReadCrontabTellsNoCrontabFromAFailedRead`,
  `TestListCronJobsReportsAFailedReadAsAnError`,
  `TestCronChangesNeverInstallACrontabBuiltFromAFailedRead`,
  `TestCronChangesRequireTheVersionOfTheCrontabTheyWereBuiltFrom`,
  `TestAddCronJobRefusesAnExactDuplicate`. Panel:
  `TestCronChangesWithoutAVersionAreRefusedBeforeTheAgent`,
  `TestCronHandlersAnswerCrontabProtectionRefusals`,
  `TestMailPolicyGetReportsAnUnreadablePolicyAndCarriesTheVersion`,
  `TestMailPolicyPutWithoutAVersionIsRefusedBeforeTheAgent`,
  `TestMailPolicyPutAnswersEachAgentRefusalWithItsTypedGuidance`,
  `TestBackupSchedulePutFromAFormThatNeverLoadedIsRefused`,
  `TestBackupScheduleWritesNeedTheVersionOfTheScheduleTheyReplace`. Web:
  `web/tests/current-settings-runtime.test.mjs`. Bir Debian geliştirme konuğunda
  salt okunur gözlem (Postfix 3.10): crontab'ı olmayan kullanıcı için
  `crontab -u <kullanıcı> -l`, çıkış durumu 1 ile ve çıktı vermeden
  `no crontab for <kullanıcı>` yazar; `postconf -h` her değer için bir satır,
  boş değer için boş bir satır yazar ve çok satırlı bir değeri tek satıra katlar.

Açık: gerçek bir sunucuda hiçbir şey koşulmadı. cronie'nin Arch'taki "crontab
yok" yanıtı kaynağından alındı, gözlenmedi; bunu farklı sözcüklerle söyleyen
başka bir cron uygulaması artık boş değil bilinmeyen olarak okunur. Posta
politikası yazısından sonra başarısız olan bir Postfix yeniden yüklemesi günlüğe
yazılır, bildirilmez. Agent'ın sürüm denetimi ile yazısı arasındaki bir sahip
düzenlemesi dışlanmış değildir (Panel'in kendi istekleri dışlanmıştır). Elle
yazılmış bir kısıt listesi, sahip onu değiştirene dek DNSBL'i Panel'in dışında
tutar. Yedek zamanlaması okuması Panel'in kendi veritabanıdır; tek bilinmeyen
durumu başarısız bir sorgudur. Bunun yanında bulunan ve değiştirilmeyen: devre
dışı bir zamanlanmış görev etkinleştirilemez, düzenlenemez ya da silinemez
(yazıcılar yorum satırlarını atlar); bir görevi silmek, üstündeki satırda duran
yorumu ya da devre dışı görevi de kaldırır; posta kuyruğu listesi başarısız bir
okumadan sonra "kuyruk boş" gösterir. Uygulama geneli `loading | known | unknown`
katmanı sonraki bir iştir; diğer ekranlar incelenmedi.

### Veritabanı ve posta yapılandırması: okunamayan dosya asla düzenleyici olmaz, kayıt neyin yerine geçtiğini söyler (ilkeler 1-4 ve 6, 2026-10-09)

D-025 ilkeleri 1 (sahibin yerel yapılandırması saptanır, yerine başkası konmaz),
2 (bilinmeyen; yok ya da boş değildir), 3 (güvensiz yazı kendi sınırında
durdurulur), 4 (bir değişiklik ön görüntüsünü okur, doğrular, yerine geçtiğini
saklar ve sınanmış bir tersi vardır) ve 6 (ekran yetkili durumu çizer); D-022,
D-024. Hiçbir P0 işi kapanmadı ya da ilerlemedi. `v0.1.0-alpha.81` kaynağının
salt-okur doğrulamasıyla bulundu; kurulu bir sunucuda gözlenmedi.

- **alpha.81'de doğrulanan.**
  - *PostgreSQL ve MariaDB yapılandırma düzenleyicileri çalışmıyordu ve dosyayı
    yok etmeye tek bir onarım uzaklığındaydı.* `saveConfig` dosyayı `text/plain`
    olarak gönderiyordu; `POST /api/v1/config` JSON okur, bu yüzden her Kaydet
    400 yanıtı alıyordu. Bu tesadüfün arkasında: başarısız bir okumadan sonra üç
    düzenleyici Kaydet açıkken hiç ayar (ya da "No access rules") gösteriyordu ve
    erişim kuralı düzenleyicisi `pg_hba.conf` dosyasını her zaman yorumları
    olmadan baştan yazıyordu. Tek bir başarısız okumadan sonra onarılmış bir
    Kaydet, yalnız yorumdan oluşan bir `pg_hba.conf` (PostgreSQL o zaman Panel'in
    kendi bağlantısı dahil her bağlantıyı reddeder) ya da boş bir
    `postgresql.conf` ya da seçenek dosyası yazardı. Agent'ın bu yollar için hiç
    denetimi yoktu: doğrulayıcı yok, boş içerik reddi yok, okunan dosyayla
    karşılaştırma yok; üstelik dosyanın sahibini ve kipini değiştirirdi. Ayar
    düzenleyicileri ayrıca ayrıştırabildikleri her satırı, yorum satırı hâlindeki
    bütün varsayılanlar dahil, yeniden yazıyor ve aynı adlı iki satıra tek değer
    veriyordu.
  - *Kurulu bir sunucuda "postgresql.conf bulunamadı"*: bileşen taraması sürdüğü
    sürece, tarama başarısız olunca da kalıcı olarak.
  - *Catch-all alanına adres okunmadan yazılabiliyordu* ve yazılan, görülmemiş
    adresin yerine upsert ile geçiyordu; başarısız bir okumadan sonra "Kapat"
    gizleniyordu.
  - *Başarısız bir okuma üç yerde daha olgu diye gösteriliyordu:* tek söz
    etmeyen boş bir posta kutusu listesi, "Web posta bu sunucuda kullanılamıyor",
    "Mail kuyruğu boş". Agent'ın kendisi `postqueue -j` komutunun her hatasını
    "kurulu değil, ileti yok" diye yanıtlıyordu ve bir kuyruk işlemi, sunucu ne
    yanıt verirse versin yapıldı diye duyuruluyordu.
  - *Zamanlanmış görevler.* Panel'in devre dışı bıraktığı bir görev
    etkinleştirilemiyor, değiştirilemiyor ya da silinemiyordu: yazıcılar `#` ile
    başlayan her satırı atlıyordu. Bir görevi silmek, üstündeki satır `#` ile
    başlıyorsa onu da (sahibin başlığını ya da devre dışı bir görevi) ve
    crontab'ın bütün boş satırlarını kaldırıyordu. Görev kimliği, `…/Aa.sh` ile
    `…/BB.sh` için aynı çıkan 32 bitlik bir dize toplamıydı.
  - *Politika yazıldıktan sonra başarısız olan bir Postfix yeniden yüklemesi*
    günlüğe yazılıyor ve başarılı bir kayıt diye yanıtlanıyordu.
- **Değişen.**
  - *Bilinmeyen bir hatadır.* `GET /api/v1/config`, dosyanın metnini okunan
    baytların sürümüyle ya da `502 CURRENT_SETTINGS_UNREADABLE` ile yanıtlar; boş
    bir dosya sürümü olan bilinen bir yanıttır, okunamayan dosya asla öyle
    değildir. Posta kuyruğu okuması, `postqueue -j` başarısız olduğunda, kuyruk
    girdisi olmayan bir satır yazdığında ya da sonuna dek okunamadığında `502
    MAIL_QUEUE_UNREADABLE` yanıtı verir; "Postfix bu sunucuda yok" bilinen bir
    yanıt olarak kalır.
  - *Sürümlü yazılar.* `POST /api/v1/config` `version` taşımak zorundadır.
    Herhangi bir şey yazılmadan önce Agent dosyayı sahibi ve kipiyle okur
    (okunamazsa hiçbir şey yazılmaz), sürümü karşılaştırır (`409
    SETTINGS_VERSION_REQUIRED`, `409 SETTINGS_CHANGED`), boş içeriği, NUL baytını
    ve 1 MiB'tan fazlasını reddeder (`422 CONFIG_INVALID`, gerekçeler `empty`,
    `shape`) ve aynı içeriği dosyaya ya da hizmete dokunmadan yanıtlar. Yerine
    koymanın kendisi okunan baytlara koşulludur; böylece doğrulama sırasında
    yapılmış bir sahip düzenlemesi de ezilmez. Catch-all `PUT` ve `DELETE`
    istekleri `version` taşır ve okunan satıra koşullu bir ifadeyle yazılır.
  - *Canlı dosyanın yerine geçmeden önce doğrulanır.*
    - `postgresql.conf`: kurulu `postgres`, dosyanın yanına konan bir kopyayı
      okur: `postgres -C config_file -D <dizin> -c config_file=<kopya> -c
      lc_messages=C`. Dosyayı ve içerdiği her dosyayı sunucunun kendi
      ayrıştırıcısı ve değer denetimleriyle okur, tek bir ayarı yazdırır ve
      çıkar; hiçbir şey başlatmaz ve kilit almaz. `-C` seçeneğinin başta olması,
      PostgreSQL'in root'a izin verdiği biçimdir. Debian ve Ubuntu'da kümenin
      kendi ikilisi (`/usr/lib/postgresql/<ana sürüm>/bin/postgres`), aksi hâlde
      `PATH` üzerindeki kullanılır.
    - MariaDB seçenek dosyası: kurulu `mariadbd` kopyayı okur: `mariadbd
      --defaults-file=<kopya> --datadir=<özel boş dizin> --help --verbose`.
      Bilinmeyen bir değişkeni, kullanılamayan bir değeri, bozuk bir grup
      başlığını ve herhangi bir gruptan önce gelen seçeneği reddeder. Dosyadan
      sonra verilen özel veri dizini, onu gerçek dizinden uzak tutar.
    - `pg_hba.conf`, kurulmadan önce PostgreSQL'e gösterilemez (sunucu yalnız
      `hba_file` ayarının adlandırdığı dosyayı okur). Bu yüzden Agent,
      PostgreSQL'in ayrıştırıcısının kabul etmediği değişmiş ya da eklenmiş bir
      satırı kendisi reddeder (`parse_hba_line` kuralları; değişmeden taşınan
      satırlar sahibindir ve yargılanmaz) ve yerel yönetici erişimini kaldıran
      bir dosyayı reddeder: geçerli dosya işletim sistemi hesabı `postgres`'in
      yerel soket üzerinden `peer` ya da `trust` ile `postgres` olarak
      bağlanmasına izin veriyorsa, yenisi de buna, dosyadan kesin olarak
      okunabilecek biçimde izin vermelidir (`422 CONFIG_INVALID`, gerekçe
      `lockout`). Dosya kurulduktan sonra ve yeniden yüklemeden önce çalışan
      sunucuya onun hakkında sorulur (`pg_hba_file_rules`, sorgu anında diskteki
      dosyayı ayrıştırır); sunucunun reddettiği dosya, hiç yüklenmeden geri
      konur.
    - Doğrulayan program çalıştırılamıyorsa hiçbir şey kurulmaz (`422
      CONFIG_INVALID`, gerekçe `no_validator`).
  - *Tersiyle birlikte kurulur.* Önceki dosya, dosyanın yanında
    `<ad>.celikpanel-backup-<UTC zamanı>` adıyla, sahibi ve kipiyle saklanır
    (hiçbir `include_dir` ya da `!includedir` yönergesinin okumadığı bir ad; en
    yeni on tanesi tutulur). Yeni dosya aynı sahip ve kiple atomik olarak yerine
    geçer. PostgreSQL yeniden yüklenir, asla yeniden başlatılmaz; birimin durmuş
    olduğu biliniyorsa hiçbir şey yeniden yüklenmez. Yeniden yükleme başarısız
    olursa önceki dosya geri konur (yalnız dosya hâlâ bu yazının kurduğu dosya
    iken), yeniden yüklenir ve yanıt, birimin günlüğünde bir hatayı adlandıran
    ilk satırı (parola atamaları silinmiş, en çok 300 karakter) taşıyan `502
    CONFIG_RELOAD_FAILED` olur (`restored`, ya da saklanan kopyanın adıyla
    `not_restored`). Yeniden yüklemeden sonra sunucuya hangi ayarları alamadığı
    ve hangilerinin yeniden başlatmayı beklediği sorulur. MariaDB seçenek
    dosyalarını yalnız başlarken okur ve onları yeniden okutan bir yeniden
    yüklemesi yoktur; bu yüzden ona dokunulmaz ve yanıt, değişikliğin sahibin
    kararı olan bir sonraki yeniden başlatmayı beklediğini söyler.
  - *Yalnız değişen satırlar.* Üç düzenleyici, okunan dosyayı yalnız değişen
    satırları değiştirilmiş olarak gönderir: bir ayar girintisini, boşluklarını,
    tırnaklamasını ve sondaki yorumunu korur; açılıp olduğu gibi bırakılan bir
    kural yeniden biçimlendirilmez; seçenekli, tırnaklı adlı, ağ maskeli, devam
    satırlı ya da sonunda yorum olan kurallar ile include yönergeleri yazıldığı
    gibi gösterilir ve asla yeniden yazılmaz ya da kaldırılmaz; yeni kurallar
    sona eklenir.
  - *Zamanlanmış görevler.* Görev, kendi metni kimliği olan tek satırdır; etkin
    ya da devre dışı. Bir değişiklik o satırı değiştirir, bir silme o satırı
    kaldırır ve başka hiçbir şeyi kaldırmaz. Kimlik bütün metinden türetilir.
    İki satırda duran aynı görev reddedilir (`409 CRON_JOB_AMBIGUOUS`); bir
    görevi bir başkasının kopyasına çevirmek reddedilir (`409
    CRON_JOB_DUPLICATE`).
  - *Posta politikası.* `postconf -e` başarılı olduktan sonra başarısız olan bir
    yeniden yükleme `mutation_applied: true` ile `502 MAIL_POLICY_NOT_RELOADED`
    olarak yanıtlanır; hiçbir şey geri alınmaz ve ekran, bildirimin altında
    kaydedilen değerleri gösterir.
  - *Ekranlar.* PostgreSQL ve MariaDB sayfaları, üç düzenleyici, ham dosya
    düzenleyicisi, bir alan adının posta sekmeleri, web posta kartı, catch-all,
    teslim edilebilirlik kartı ve posta kuyruğu, `lib/remote.ts` üzerinden
    `loading | known | unknown` tutar. Bilinmeyen, Tekrar dene ile "okunamadı"
    gösterir ve düzenleyici göstermez; Kaydet yalnız bilinen bir dosya için
    vardır; eskimiş bir kayıt yazılanı tutar, Kaydet'i kapatır ve yeniden
    yüklemeyi sunar; hizmetin kendi satırı, adlandırdığı alanın ya da kuralın
    yanında gösterilir.
- **Şema ya da sürüm geçişi.** Kalıcı şema ve geçiş yok: `postgresql.conf`,
  `pg_hba.conf`, seçenek dosyaları, crontab'lar ve `mail_catch_all` biçimlerini
  korur. Zamanlanmış görevin kimliği biçim değiştirir (8 yerine 16 onaltılık
  karakter); hiçbir zaman saklanmadı ve her listeyle yeniden okunur. **Artık
  zorunlu:** `POST /api/v1/config` ve `PUT …/mail/catch-all` gövdesinde, ayrıca
  `DELETE …/mail/catch-all` isteğinde sorgu değeri olarak `version`. Eklenen tel
  alanları: yapılandırma okumasında `Version`; yapılandırma yazısında `version`,
  `unchanged`, `backup`, `applied`, `daemon_check`, `restart_required`; catch-all
  yanıtlarında `version`; Agent'ın `UpdateConfig` yanıtında `Version` ve sonuç
  alanları, tipli hatasında `Reason`, `Detail`, `Line`, `Name`. Yeni ret kodları:
  `CONFIG_RELOAD_FAILED`, `MAIL_QUEUE_UNREADABLE`, `MAIL_POLICY_NOT_RELOADED`,
  `CRON_JOB_AMBIGUOUS`; `CONFIG_INVALID`, `reason` ve `vars` (`detail`, `line`,
  `name`) kazanır. Farklı sürümlerdeki bir Panel ile Agent yapılandırma dosyası
  yazamaz: yeni Panel eski Agent'ın sürümsüz okumasını, yeni Agent eski Panel'in
  sürümsüz yazısını reddeder.
- **Kurtarma davranışı.** İkisi dışında her ret canlı dosyaya dokunulmadan önce
  gelir; telafi edilecek bir şey yoktur. Bir değişikliği izleyen ikisi: çalışan
  sunucunun reddettiği bir `pg_hba.conf` ve başarısız bir yeniden yükleme, dosya
  hâlâ bu yazının kurduğu dosya ise önceki dosyayı geri koyar; bu yapılamadığında
  önceki sürüm adı verilen yedekte kalır ve sahip dosyayı sunucuda denetleyip
  hizmeti orada yeniden yükler. Yazılmış ve yeniden yüklenmemiş bir posta
  politikası geri alınmaz; sahip `sudo postfix check` çalıştırır, adlandırılanı
  düzeltir ve `sudo systemctl reload postfix` çalıştırır. PostgreSQL, MariaDB,
  Postfix ve cron, Panel olmadan tam olarak eskisi gibi çalışmayı sürdürür;
  yedekler, sahibin geri kopyalayabileceği sıradan dosyalardır.
- **Kanıt.** Bileşen testleri ve gerçekten çalıştırılan doğrulama programları.
  - Agent: `TestGetConfigAnswersAnUnreadableFileAsAnErrorNotAsEmpty`,
    `TestUpdateConfigRequiresTheVersionOfTheFileItReplaces`,
    `TestUpdateConfigRefusesEmptyAndMalformedContent`,
    `TestUpdateConfigWithTheSameContentWritesNothing`,
    `TestDatabaseConfigTargets`,
    `TestPostgreSQLConfIsValidatedInstalledBackedUpAndReloaded`,
    `TestPostgreSQLConfRefusedByPostgresChangesNothing`,
    `TestDatabaseConfigIsNotInstalledWithoutItsValidator`,
    `TestFailedReloadPutsThePreviousFileBack`,
    `TestFailedReloadThatCannotBeUndoneSaysSoAndKeepsTheOtherVersion`,
    `TestStoppedServiceIsNotReloaded`,
    `TestPostgresReportingAnErrorAfterTheReloadPutsTheFileBack`,
    `TestDatabaseConfigIsNotInstalledOverAFileThatChangedMeanwhile`,
    `TestMariaDBOptionFileIsValidatedInstalledAndNotReloaded`,
    `TestMariaDBOptionFileRefusedByMariaDBChangesNothing`,
    `TestHBAIsRefusedBeforeAnythingIsWritten`,
    `TestHBAIsShownToTheRunningServerBeforeItIsLoaded`,
    `TestOnlyTheNewestBackupsOfAFileAreKept`,
    `TestHBALineVerdictsAgreeWithPostgreSQL`,
    `TestValidateHBAJudgesOnlyTheLinesTheWriteChanges`,
    `TestHBALocalAdminAccess`, `TestHBALockoutRefusal`,
    `TestADisabledCronJobCanBeEnabledChangedAndDeleted`,
    `TestDeletingACronJobRemovesOnlyItsOwnLine`,
    `TestUpdatingACronJobRewritesOnlyItsOwnLine`,
    `TestCronJobsAreIdentifiedByTheirWholeText`,
    `TestACronJobThatStandsTwiceIsNotChanged`,
    `TestChangingACronJobIntoACopyOfAnotherIsRefused`,
    `TestPostfixQueueTellsAFailedReadFromAnEmptyQueue`,
    `TestSetMailPolicyReportsAFailedReloadAsWrittenNotReloaded`.
  - Panel: `TestConfigReadCarriesTheVersionAndAnUnreadableFileIsAnError`,
    `TestConfigWriteWithoutAVersionIsRefusedBeforeTheAgent`,
    `TestConfigWriteAnswersEachAgentRefusalWithItsTypedGuidance`,
    `TestConfigWriteAnswersWhatHappenedToTheService`,
    `TestCatchAllWritesNeedTheVersionOfTheCatchAllTheyReplace`,
    `TestMailQueueThatCouldNotBeReadIsNotAnEmptyQueue`,
    `TestMailPolicyWrittenButNotReloadedIsAVerifiedFailureAfterAChange`,
    `TestCronJobThatStandsTwiceIsATypedRefusal`.
  - Web: `web/tests/remote-state-mounted-batch2b.test.mjs`,
    `web/tests/db-config-text.test.mjs`, yeniden yazılan
    `web/tests/webmail-cta-ui-contract.test.mjs`.
  - Gerçek programlarla, bir Debian 13 geliştirme konuğunda, dağıtımın özel bir
    dizine açılmış (kurulmamış) paketlerinden: PostgreSQL 17.11'e karşı
    `TestRealPostgresValidatesACandidateFile` ve MariaDB 11.8.6'ya karşı
    `TestRealMariaDBValidatesACandidateFile` (program yoksa ikisi de atlanır).
    Aynı konukta, `/tmp` altında TCP dinleyicisi olmayan, sonra kaldırılan özel
    ve geçici bir PostgreSQL kümesi ve MariaDB veri diziniyle elle gözlenen:
    `postgres -C` root olarak yalnız `-C` başta iken, çalışan bir sunucunun
    yanında ve onu değiştirmeden çalışır, arkasında dosya bırakmaz; boş bir
    `postgresql.conf` ondan geçer (bunu durduran, Agent'ın kendi boş içerik
    reddidir); sunucunun reddettiği bir `pg_hba.conf`, `pg_ctl reload` çıkış
    durumunu 0 ve eski kuralları yürürlükte bırakır, `pg_hba_file_rules` satırı
    adlandırır; `TestHBALineVerdictsAgreeWithPostgreSQL` testinin 44 satırı o
    sunucunun verdiği yanıtlardır; yeniden yüklemeden sonra `pg_file_settings`
    ve `pending_restart`, `shared_buffers` ayarını adlandırır; özel veri diziniyle
    `mariadbd --help --verbose`, sunucu durmuşken de çalışırken de gerçek
    dizinin hiçbir dosyasına dokunmaz, yapılandırılmış `log_error` dosyasına bir
    şey yazmaz, bilinmeyen bir değişken için 7, kullanılamayan bir değer için 9,
    bozuk bir grup için 1 ile; eksik bir `!include`, düzelttiği aralık dışı bir
    değer ve sunucunun okumadığı bir gruptaki her şey için 0 ile çıkar; SIGHUP,
    MariaDB'ye dosyayı yeniden okutmaz.

Açık: gerçek bir sunucuda hiçbir şey çalıştırılmadı ve paketlenmiş bir PostgreSQL
biriminin gerçek `systemctl reload` işlemi denenmedi: birim adları (Debian ve
Ubuntu'da `postgresql@<ana sürüm>-<küme>`, başka yerde `postgresql`), başarısız
bir yeniden yüklemeden sonra seçilen günlük satırı ve `sudo -u postgres psql`
komutunun düzenlenen kümeye ulaşması kaynaktan ve bileşen testlerinden gelir.
PostgreSQL 15 ve 16 ile MariaDB 10.11 çalıştırılmadı; `postgres -C` ve `mariadbd
--help --verbose` uzun süredir vardır, ancak farklı bir ileti sözü yalnız alanın
yanında gösterilen satırı ve ayarı etkiler, reddi değil. Oracle MySQL (`mysqld
--validate-config`) ele alınmadı: `mysqld` MariaDB gibi çalıştırılır. Hiçbir
programın doğrulamadığı: `postgres -C` komutunun denetlemedikleri (makinenin
sağlayamadığı bir `shared_buffers`, yüklenemeyen bir sertifika dosyası) ancak
yeniden yüklemeden sonra ya da bir sonraki başlatmada yakalanır; sunucunun
okumadığı seçenek dosyası grupları; eksik bir `!include`. Ulaşılabilir bir
sunucu olmadan (durmuş, ya da `psql` komutunun ulaştığından başka bir küme)
`pg_hba.conf` denetimi yalnız Agent'ın satır kurallarıdır; bunlar herhangi bir
PostgreSQL sürümünün sahip olduğu her yöntem ve seçenek adını kabul eder.
Agent'ın okuması ile koşullu yerine koyması arasındaki bir sahip düzenlemesi
reddedilir; yerine koyma ile bir geri koyma arasındaki anda yapılanın üstüne
yazılmaz ve geri koyma yapılmamış kalır. Zamanlanmış bir görevi silmek artık
üstündeki yorumu kaldırmaz; bu yüzden Panel'in bir görev için yazdığı açıklama,
görev silindikten sonra crontab'da kalır ve altındaki görevle birlikte
listelenir; Panel kendi açıklamalarını sahibin yorumlarından ayırt edemez. Zaman
aşımına uğrayan bir web posta yoklaması sunucu tarafından hâlâ "kullanılamıyor"
diye yanıtlanır. Taşınmayan: uzak-durum izin listesinin diğer 47 dosyası (bu
partinin ilk parçası aynı ağaçta durmadan önce 56).

### Ayar yazılarının ilk gerçek sistem ölçümünden çıkan düzeltmeler (ilkeler 1-4 ve 6, 2026-10-10)

D-025 ilkeleri 1 (sahibin yerel yapılandırması algılanır, değiştirilmez), 2
(bilinmeyen; yok, boş ya da başarı değildir), 3 (güvensiz yazı kendi sınırında
durdurulur), 4 (bir değişiklik ön görüntüsünü okur, doğrular, yerine geçtiğini
saklar ve sınanmış bir geri alması vardır) ve 6 (ekran yetkili durumu gösterir);
D-022, D-024. Hiçbir P0 işi kapanmadı ya da ilerlemedi. Kaynak: 2026-10-08
tarihli `set1` koşusu; yukarıdaki iki kaydın ayar yazıları ilk kez paketlenmiş
hizmetlerle karşılaştı (tek kullanımlık QEMU/KVM konukları: Debian 13, Ubuntu
24.04, Arch; kanıt `deploy/e2e/release-recovery/evidence/set1-20261010/`).
Buradaki hiçbir şey kurulu bir sunucuda gözlenmedi. O koşu iki aday hata (P1,
P2) ve beş gözlem (O1-O5) ölçtü; bu kayıt onları kaynakta düzeltir.

- **Ölçülen.**
  - *P1, Ubuntu 24.04: Postfix yeniden yüklenmediği hâlde posta politikası
    kaydı `200 success` yanıtladı.* Sahip `main.cf` içinde
    `default_process_limit = 200 # raised for the campaign` satırını yeniden
    yüklemeden bırakmıştı. Agent `systemctl reload-or-restart postfix`
    çalıştırdı. Ubuntu'da `postfix.service` tek atımlık bir sarmalayıcıdır
    (`ExecStart=/bin/true`, `ExecReload=/bin/true`) ve hizmetin kendisi
    `postfix@-.service` birimine aittir; günlük `Reload failed for
    postfix@-.service` dedi, `systemctl` 0 ile çıktı, `main.cf` 46 hızını
    tutuyordu ve Postfix 45 ile çalışıyordu. `postfix.service` birimi gerçek
    birim olan Debian 13 aynı sıra için `502 MAIL_POLICY_NOT_RELOADED`
    yanıtladı.
  - *P2, üç platformun üçü: iki kez başarısız olan yeniden yüklemeden sonra
    yanıt, önceki `postgresql.conf` dosyasının geri konamadığını söyledi; oysa
    konmuştu.* Kullanılan neden, `ExecReload` komutu PostgreSQL'e sinyal
    gönderip sonra başarısız olan, sahibe ait bir birim ekiydi. İlk yeniden
    yükleme başarısız oldu, önceki dosya geri kondu (bayt bayt aynı; sahip, grup
    ve kip aynı), onunla yapılan yeniden yükleme de başarısız oldu ve yanıt
    `CONFIG_RELOAD_FAILED` / `not_restored` oldu; aynı dosyanın bir kopyasını
    "diğer sürüm" diye adlandırdı. Aynı koşu, "sunucu hâlâ eski ayarlarla
    çalışıyor" demenin de varsayılamayacağını gösterdi: ilk, "başarısız"
    yeniden yükleme sunucuya YENİ dosyayı çoktan okutmuştu.
  - *O1.* `max_connections = plenty`, "MariaDB dosyayı denetledi ve kabul
    ediyor" diye kaydedildi: `mariadbd --help --verbose` 0 ile çıkar ve
    `[Warning] ... option 'max_connections': unsigned value 0 adjusted to 10`
    yazar.
  - *O2.* Her satırda bir kısıt olacak biçimde yazılmış bir
    `smtpd_recipient_restrictions`, bir DNSBL kaydından sonra tek satır olarak
    geri geldi (ögeler, sıra ve ayraçlar korundu).
  - *O3.* Yönlendirme, neden olmayan bir nedeni adlandırdı. Okunamayan
    zamanlanmış görevler: "bu sayfanın arkasındaki hizmetin çalıştığını
    denetler" (nedenler, site kullanıcısını içermeyen `/etc/cron.allow` ve yeri
    değiştirilmiş bir kuyruk diziniydi). Okunamayan posta kuyruğu: "Postfix'in
    çalıştığını denetler" (neden yukarıdaki `main.cf` satırıydı; Postfix
    durmuşken `postqueue -j` kuyruğu doğrudan okur ve başarılı olur).
  - *O4.* `502 MAIL_POLICY_NOT_RELOADED` gövdesi, cümlesi "gösterilen değerler
    kaydedilen değerlerdir" dediği hâlde politika taşımıyordu.
  - *O5.* Bileşen taraması Debian ve Ubuntu'da `postgresql.conf` ve
    `pg_hba.conf` dosyalarını ikişer kez listeledi.
- **Değişen.**
  - *P1: Postfix ya da Dovecot'un yeniden yüklenmesi, başlatılması ve yeniden
    başlatılması doğrulanır; asla `systemctl` çıkış durumundan çıkarılmaz*
    (`cmd/agent/mail_service_verify.go`). Postfix: önce `postfix check` (reddi,
    kendi satırıyla doğrulanmış hatadır ve hiçbir şey yeniden yüklenmez); çalışan
    ana süreç `postfix reload` ile yeniden yüklenir; bu, her paketlemenin birimin
    yeniden yüklemesi olarak çalıştırdığı komuttur (Debian 13 ve Arch
    `ExecReload=postfix reload`; Ubuntu'nun örneği `postmulti -i - -p reload`,
    yani varsayılan örnek için `postfix reload`), dolayısıyla çıkış durumu
    örneğindir; sonrasında `postfix status` hâlâ çalışan bir ana süreç
    bildirmelidir. Başlatma ya da yeniden başlatma yine systemd üzerinden
    yapılır; böylece hizmetin sahibi birim kalır ve sonuç `postfix status` ile
    ana sürecin kimliğine (`<queue_directory>/pid/master.pid`) göre, en çok 15
    saniye içinde değerlendirilir. Dovecot: önce `doveconf -n`; `systemctl
    restart` sonrasında `dovecot.service` etkin ve çalışır olmalı, iki okumada
    aynı ana süreci göstermeli ve yeniden başlatmadan sonra bu süreç yeni bir
    süreç olmalıdır. Üç sonuç vardır: doğrulandı, doğrulanmış hata (adım
    `check`, `reload`, `start` ya da `verify`) ve bilinmiyor (bir komut
    çalıştırılamadı ya da yanıt vermedi). Kullanıldığı yerler: posta politikası
    kaydı; posta yığını kurulumu; posta süzgeci bağlama ve DKIM (milter
    zincirinden sonraki yeniden yükleme, sonucu atılan bir `reload-or-restart`
    idi); posta gönderim kurulumu ve Dovecot kurtarması; posta TLS uzlaştırması
    ve geri alması; ham dosya düzenleyicisinin `/etc/postfix` dosyasından
    sonraki yeniden yüklemesi.
  - *P1, onunla birlikte değişen davranış.* Durmuş bir Postfix artık posta
    politikası kaydıyla, süzgeç bağlamayla ya da ham dosya kaydıyla
    başlatılmaz: durmuş bırakılır ve yanıt bunu söyler (`applied:
    not_running`). Onu yalnız kurulum (posta yığını, TLS) başlatır. Süzgeç
    bağlama ve DKIM, Postfix'in zinciri almadığı doğrulandığında artık başarı
    bildirmek yerine başarısız olur.
  - *P1, yanıtlar.* `502 MAIL_POLICY_NOT_RELOADED`, her biri için bir cümleyle
    `check`, `reload` ya da `verify` gerekçesini ve `vars.detail` içinde
    Postfix'in kendi satırını taşır. Belirlenemeyen sonuç, yeni `502
    MAIL_POLICY_RELOAD_UNKNOWN` yanıtıdır. Her cümledeki kurtarma komutu `sudo
    postfix reload` komutudur; Postfix'in neye itiraz ettiğini yazar ve her
    platformda aynıdır; Ubuntu'da `sudo systemctl reload postfix`
    sarmalayıcıdır. `200`, `applied` taşır: `reloaded`, `not_running`,
    `unchanged` ya da, aşağıdaki ek düzeltmeden beri, `unchanged_reloaded`.
  - *P2: yanıt, doğrulanana göre sınıflandırılır* (`cmd/agent/db_config.go`).
    (a) önceki dosya yerinde ve birim onu yeniden yükledi: eskisi gibi
    `restored`. (b) önceki dosya yerinde ve birimin yeniden yüklemesi yine
    başarısız: sunucuya doğrudan söylenir (`postgres` hesabıyla yerel soket
    üzerinden `SELECT pg_reload_conf()`) ve ne yaptığı sorulur. Değişiklikten
    önceki ayarlarla çalıştığı, yalnız şu üçü birlikte sağlandığında söylenir:
    yanıt bu dosya hakkındadır (`config_file` / `hba_file`);
    `pg_conf_load_time()`, sinyalin gönderildiği andan sonradır (PostgreSQL onu
    yalnız yeniden okuma sözdizimi ya da değer hatası olmadan sona vardığında
    ayarlar; böyle bir hatada hiçbir şey uygulamaz); ve `pg_file_settings` (ya
    da `pg_hba_file_rules`) diskteki dosyalarda hata bildirmez. O zaman
    `restored_unit_reload_failed`. Bundan azı `restored_running_unknown`
    yanıtıdır. (c) önceki dosya geri konamadı (diskteki dosya artık bu yazının
    kurduğu dosya değil ya da yazı başarısız oldu): `not_restored`; yalnız bu
    yanıt bir kopya adlandırır ve o kopya önceki dosyadır. (a) ve (b)
    durumlarında kopya kaldırılır, çünkü diskteki dosya o dosyadır; var olmayan
    bir "diğer sürüm" adlandırılmaz. Aynı sınıflandırma, PostgreSQL başarılı bir
    yeniden yüklemeden sonra hata bildirdiğinde ve geri konan dosyanın yeniden
    yüklemesi başarısız olduğunda da uygulanır. Yanıt, yeniden yüklemesi
    başarısız olan birimi taşır (`vars.unit`).
  - *O1.* `mariadbd --help --verbose` çıktısında bir değerin yazıldığı gibi
    kullanılmayacağını söyleyen bir `[Warning]` (`option '<ad>': ... adjusted
    to ...`, `option '<ad>': boolean value ... wasn't recognized`), kaydı
    MariaDB'nin satırı ve seçeneğin adıyla `CONFIG_INVALID` / `daemon` olarak
    reddeder. Diğer uyarılar reddetmez (boş özel veri dizininde `mysql.plugin`
    tablosu yoktur; stok bir Debian ya da Ubuntu dosyası ikili günlük olmadan
    `expire_logs_days` ayarlar; kaldırılmış bir seçenek). Sunucudaki dosyanın
    zaten ürettiği bir uyarı bu değişikliğin değildir: yalnız o durumda geçerli
    dosya da aynı yolla okunur ve zaten söylediği dışarıda bırakılır.
  - *O3.* Hiçbir cümle doğrulanmamış bir nedeni adlandırmaz. Agent'ın
    "okunamadı" yanıtları sabit ilk satırını korur ve iki satır daha taşıyabilir:
    Agent'ın kendisinin doğruladığı bir neden ve sunucunun kendi programının
    yazdığı ilk satır (300 karakterle sınırlı, parola atamaları silinmiş).
    `cron_allow`: `crontab` kullanıcıyı reddettiğini söyledi VE
    `/etc/cron.allow` o kullanıcı olmadan var. `cron_deny`: aynı satır,
    `cron.allow` yok ve `/etc/cron.deny` kullanıcıyı içeriyor.
    `postfix_config`: `postqueue`, `fatal: bad ... configuration: ...` ya da
    `main.cf` ya da `master.cf` ile bir satır adlandıran bir fatal yazdı. Geri
    kalan her şey, satırıyla birlikte "okunamadı"dır. Ayar ekranlarının ortak
    cümlesi artık hizmetin çalıştığını denetlemeyi söylemez.
  - *O4.* Yazılmış bir politikadan sonraki `502` gövdesi, yeni sürümüyle
    `policy` taşır; ekran onu ikinci bir okuma yapmadan gösterir.
  - *O5.* Neden: bileşenin Debian ve Ubuntu'da iki birimi vardır
    (`postgresql.service`, bir sarmalayıcı, ve `postgresql@<sürüm>-<küme>`) ve
    her birimin taraması bileşenin dosyalarını döndürür. Panel'in birleştirmesi
    her dosyayı, çözüldüğü yola göre karşılaştırarak bir kez listeler; tek bir
    dosyanın iki adından dosyanın kendisi olan ad tutulur, çünkü Agent sembolik
    bağ üzerinden yazmayı reddeder (Debian'da `/etc/mysql/my.cnf`,
    `mariadb.cnf` dosyasına çözülür).
- **Değişmeyen ve nedeni.**
  - *O2.* Geliştirme konuğunda özel, geçici bir yapılandırma dizininde ölçüldü
    (Postfix 3.10): satırlara yayılan bir değerle `postconf -e` 1 ile çıkar,
    `postconf: fatal: -e, -X, or -# accepts no multi-line input`. Sahibin
    düzenini korumak bu yüzden `main.cf` dosyasını yerinde düzenleyen ikinci bir
    yazıcı gerektirir (son mantıksal atama, devam satırları, aralarındaki
    yorumlar, sahibi ve kipi koruyan atomik bir yer değiştirme ve Postfix'in
    aynı değeri okuduğunun denetimi). Bu, Postfix'in yaptığını değiştirmeyen bir
    fark için, arkasında gerçek sistem ölçümü olmayan, sahibin dosyasına yeni
    bir yazı yoludur. Olduğu gibi bırakıldı.
- **Yönlendirmede belirtilen platform sınırı.** `/etc/cron.allow` dosyası bir
  site kullanıcısını içermeyen bir sunucuda Panel o kullanıcının crontab'ını ne
  okuyabilir ne yazabilir: Debian ve Ubuntu'nun `crontab -u <kullanıcı>` komutu
  kullanıcıyı root için bile reddeder. Panel bunu söyler ve hiçbir şeyi
  değiştirmez; `cron.allow` dosyasını düzenlemez.
- **Şema ya da sürüm geçişi.** Veritabanı şeması ve kalıcı durum yok. Agent
  RPC, eklemeli: `MailPolicyResponse.Stage` ve `.Applied`,
  `mail_policy_reload_unknown` kodu; `ConfigRPCError.Unit`,
  `restored_unit_reload_failed` ve `restored_running_unknown` gerekçeleri; iki
  "okunamadı" yanıtını `cause=` ve `detail=` satırları izleyebilir. HTTP,
  eklemeli: `MAIL_POLICY_RELOAD_UNKNOWN`; `MAIL_POLICY_NOT_RELOADED` üzerinde
  `reason` ve `policy`; başarılı politika kaydında `applied`; iki
  `CONFIG_RELOAD_FAILED` gerekçesi ve `vars.unit`; `CURRENT_SETTINGS_UNREADABLE`
  / `scheduled_tasks` üzerinde `detail` (neden belirteci) ve `vars.detail`;
  `MAIL_QUEUE_UNREADABLE` üzerinde `reason` ve `vars.detail`. Panel ve Agent tek
  bir sürümle birlikte kurulur. Bu kayıttan eski bir Panel, daha yeni bir
  Agent'ın kanıt satırlı "okunamadı" yanıtını tanımaz ve genel iç hatasını
  yanıtlar, asla boş liste değil; eski bir Panel iki yeni gerekçe için, daha
  önce olduğu gibi `not_restored` gösterir.
- **Kurtarma davranışı.** Hiçbir şey kendiliğinden yeniden denenmez ve daha
  önce geri alınmayan hiçbir şey geri alınmaz. Postfix'in almadığı yazılmış bir
  politika yazılı kalır; sahip, Postfix'in adlandırdığı satırı düzeltir ve `sudo
  postfix reload` çalıştırır. Tutulmayan bir yapılandırma değişikliği önceki
  dosyayı yerinde bırakır; birimin yeniden yüklemesi onunla da başarısız
  olduğunda sahibe hangi birim olduğu ve nedenin yalnız bu değişiklik olmadığı
  söylenir.
- **Kanıt.** Yalnız bileşen testleri; gerçek sistemde yeniden koşu bekliyor.
  Agent: `mail_service_verify_test.go` (hizmet yeniden yüklenmediği hâlde 0 ile
  çıkan sarmalayıcı, `postfix check` tarafından reddedilen yeniden yükleme,
  başarı, duran ana süreç, bilinmeyen sonuç, durmuş Postfix, yeniden
  başlatmadan sonra çıkan Dovecot); `mail_policy_reload_test.go`;
  `db_config_set1_linux_test.go` (her P2 dalı, yetersiz kalan her okuma,
  `pg_hba.conf` ve kanıt klasöründe kayıtlı MariaDB satırları fikstür olarak);
  `unreadable_evidence_test.go`. Panel: `set1_corrections_test.go`. Ekranlar:
  `web/tests/remote-state-mounted-batch2b.test.mjs` içinde dört bağlanmış
  durum. Geliştirme konuğunda elle, salt okunur ya da özel geçici bir dizinde:
  yukarıdaki `postconf -e` reddi ve `postfix` komutunun `fatal:` satırını uçbirim
  olmayan standart hataya yazması.
- **Açık.**
  - Buradaki hiçbir düzeltme gerçek hizmetlerde ölçülmedi. Gerçek sistemdeki
    yeniden koşu, platform başına şunu göstermelidir: P1 Ubuntu sırasının
    gövdesinde `policy` ile `502 MAIL_POLICY_NOT_RELOADED` / `check`
    yanıtlaması ve sağlıklı bir kaydın `postfix/master ... reload` günlük
    satırı ve aynı ana süreçle `200` / `reloaded` yanıtlaması; P2 birim eki
    sırasının hiçbir kopya adlandırmadan ve bırakmadan
    `restored_unit_reload_failed` yanıtlaması, `SHOW work_mem` önceki değerde;
    O1 `plenty` değerinin MariaDB'nin satırıyla reddi ve stok dosyaların hâlâ
    kabulü; O3 ölçülen üç neden; O5 dosya başına tek girdi.
  - Değişmedi: sertifika yenileme yolu (`mail_host_certificate_reload.go`) hâlâ
    `systemctl reload postfix.service` çalıştırır ve `systemctl is-active` ile
    değerlendirir; Ubuntu'da bunlar sarmalayıcınındır; o yolun komut kapsamı
    kapalıdır ve `postfix check` çalıştırmamalıdır. Hizmetler sayfasının genel
    hizmet eylemleri, sarmalayıcı birimler `postfix` (Ubuntu) ve `postgresql`
    (Debian, Ubuntu) için de hâlâ `systemctl` çıkış durumunu bildirir.
  - Ek düzeltme, aynı tarih, yalnız bileşen testleri
    (`cmd/agent/mail_policy_rpc.go`, `mail_policy_reload_test.go`,
    `cmd/panel/set1_corrections_test.go`): hiçbir şeyi değiştirmeyen bir kayıt
    hiçbir şeyi yeniden yüklemiyordu; bu yüzden "yeniden yüklenmedi" yanıtından
    sonraki ikinci, değişmemiş kayıt, Postfix hâlâ önceki değerlerle çalışırken
    `200` / `unchanged` yanıtlıyordu. Kabul edilen her kayıt artık aynı
    doğrulanmış yeniden yüklemeyle biter. Hiçbir şey yazılmaz, bunun için hiçbir
    durum kaydedilmez (Postfix çalışan ana sürecin ne tuttuğunu bildiremez ve
    Agent önceki sonucu hatırlamaz), durmuş Postfix durmuş bırakılır; şema,
    kalıcı kayıt ya da sürüm değişmez. `200` o zaman `unchanged_reloaded`
    (çalışıyor, yeniden yüklendi) ya da `unchanged` (durmuş) taşır; hâlâ
    başarısız olan yeniden yükleme, `mutation_applied` taşımayan aynı `502`
    yanıtıdır, çünkü o istek hiçbir şeyi değiştirmedi. Hâlâ açık: bu, gerçek bir
    hizmette ölçülmedi ve yeniden yükleme, Postfix dosyayı zaten çalıştırıyorken
    de, böyle her kayıtta istenir.
  - `postfix check` eksik kuyruk dizinlerini de oluşturur; Debian 13 biriminin
    her başlatmadan önce çalıştırdığı komuttur. Postfix'in, çalışan bir ana
    sürecin tuttuğu değerleri bildiren bir arayüzü yoktur; bu yüzden "ayarları
    aldı", kendi denetimi, kendi yeniden yükleme komutu ve hâlâ çalışan bir ana
    süreçtir.
  - PostgreSQL okuması, `psql` komutunun varsayılan olarak ulaştığı kümeye
    ulaşır; başka bir küme için yanıt `restored_running_unknown` olur.
    `pg_conf_load_time()` değerinin yalnız hatasız bir yeniden okumada
    ilerlediği PostgreSQL'in kaynak davranışındandır, burada ölçülmedi. Okuma
    bir saniye bekler.
  - MariaDB: yalnız yukarıdaki iki uyarı biçimi rettir; Oracle MySQL ele
    alınmaz.
  - Ek düzeltme, aynı tarih: zamanlanmış görevler ekranı doğrulanmış nedeni
    (`cron.unknown.cron_allow`, `cron.unknown.cron_deny`) sunucu sahibinin
    kuralı olarak, crontab'ın satırını da (`cron.unknown.said`) diğer her
    yanıtta yansız cümlenin altında gösterir; bağlanan durumlar
    `web/tests/remote-state-mounted-batch4.test.mjs` içindedir. Hâlâ açık:
    reddedilen bir zamanlanmış görev yazımı genel cümleyi gösterir.
    `postfix.queue.unknown` ve `mailpolicy.unknown` katalog girdileri artık
    kullanılmıyor.

### Posta sertifikası yenilemesi ve Hizmetler sayfası: sonuç, sarmalayıcı birimin çıkış durumu değil, hizmetin gösterdiğidir (ilkeler 1, 2 ve 4; P0.4/P0.5; 2026-10-10)

D-025 ilkeleri 1 (sahip yetkisini ve çalışan hizmetlerini korur), 2 (bilinmeyen
başarı değildir; kanıtın bir anlamı vardır) ve 4 (bir değişiklik kurtarma
sözleşmesini taşır); D-022 (yenileme Panel ve Agent olmadan çalışır), D-024.
P0.4 (posta TLS sözleşmesinin etkinleştirme adımı) ve P0.5 (bağımsız yenileme).
Hiçbir P0 işi kapanmadı ya da ilerlemedi. Kaynak: yukarıdaki kaydın `set1`
ölçümünden (P1) sonra açık bıraktığı iki iş. Buradaki hiçbir şey kurulu bir
sunucuda gözlenmedi ve hiçbiri gerçek hizmetlerde ölçülmedi.

- **Saptanan: bir sertifika değiştikten sonra Postfix ya da Dovecot'u yeniden
  yükleyen ya da yeniden başlatan her yol.**
  1. *Sunucu sertifikasının ilk alınması* (Agent RPC
     `IssueMailHostCertificateV1`): `applyMailHostCertificateSelection`
     (`cmd/agent/mail_host_certificate_rpc.go`) posta TLS uzlaştırmasını
     çalıştırır; onun `reloadMailTLSService` işlevi
     (`cmd/agent/mail_tls_rpc.go`) yukarıdaki kayıttan beri doğrulanmış
     yardımcıları kullanır (`postfix check`, `postfix status`, `postfix
     reload`, `postfix status`; Dovecot için `doveconf -n` ve yerinde kalan bir
     ana süreç). Sarmalayıcı birimde doğrudur. Posta adları için müşteri
     sertifikaları (SNI) aynı yolu izler ve yalnız Panel istediğinde
     (`resyncMailTLS`); onlar için yerel bir kanca yoktur.
  2. *Sunucu sertifikasının yenilenmesi.* Certbot'un dağıtım kancası yalnız
     kuyruğa yazar: kit kancası `<nesil>/renew --queue`, önceki Agent kancası
     `agent --deploy-mail-host-certificate` çalıştırır
     (`internal/mailrenewalkit/deploy-hook`, `legacy-deploy-hook`). Kuyruğu
     her dakika Agent'ın işçisi (`runMailHostCertificateRenewalWorker`) ve
     kayıtlı bir sunucuda `celikpanel-mail-renewal.service` (`renew
     --process-pending`, beş dakikada bir zamanlayıcı) tüketir; ortak
     kilitleri önce alan işi yapar. İkisi de aynı kodu çalıştırır:
     `publishMailHostCertificateSource` -> `reloadMailHostCertificateSelection`
     -> `observeOrReloadMailHostTLS`
     (`cmd/agent/mail_host_certificate_reload.go`): `systemctl reload
     postfix.service`, sonra `systemctl reload dovecot.service`; her biri o
     komutun çıkış durumuyla ve aynı iki birimin `systemctl is-active --quiet`
     yanıtıyla değerlendirilir; kabul edilmiş yapılandırma öncesinde, arasında
     ve sonrasında yeniden okunur.
  3. *Zaten seçilmiş bir sertifikanın kurtarılması* (Agent başlangıcı,
     yardımcının otomatik yeniden denemesi, `--retry-selected`):
     `reconcilePersistedMailHostCertificateHostAt`
     (`cmd/agent/mail_host_certificate_files_linux.go`) aynı
     `reloadMailHostCertificateSelection` işlevini çağırır.
  4. *Geri alma.* Posta TLS uzlaştırmasının geri alması doğrulanmış
     yardımcıları kullanır (yol 1). Yenilemenin hizmet geri alması yoktur:
     seçilen sertifika seçili kalır ve işlem açık kalır.
  5. *Panel sertifikası* yalnız nginx'i yeniden yükler.
- **Ubuntu 24.04'te yol 2 ve 3.** `postfix.service`; `Type=oneshot`,
  `RemainAfterExit=yes`, `ExecStart=/bin/true`, `ExecReload=/bin/true`
  değerleriyle gelir; hizmetin kendisi `ReloadPropagatedFrom=postfix.service`
  taşıyan `postfix@-.service` birimidir (birim metinleri:
  `evidence/set1-20261010/set1-ubuntu/run-a/steps/09-s2-mail-policy/native-text/postfix-unit.txt`).
  `systemctl reload postfix.service`, örneğin yeniden yüklemesi ne yaparsa
  yapsın 0 ile çıkar (ölçüldü, P1); `systemctl is-active postfix.service`, ana
  süreç durmuşken sarmalayıcı adına "active" der (birim metninden; ölçülmedi).
  Böylece bir yenileme, Postfix'in yeniden yüklendiğine ya da çalıştığına dair
  kanıt olmadan etkinleştirildi diye kaydediliyordu. Debian 13'ün
  `postfix.service` birimi gerçek birimdir (`ExecReload=postfix reload`; aynı
  kanıt klasörü), Arch'ınki de öyle; orada iki komut hizmetin kendisine aittir.
  Dovecot: kanıtta birim metni yok. Yukarı akış paketlemesine göre
  `dovecot.service` üç platformda tek gerçek birimdir ve `ExecReload=doveadm
  reload` taşır; o komut yalnız bir sinyal iletir, bu yüzden 0 çıkışı Dovecot'un
  yapılandırmasını yeniden okuduğunu söylemez. Posta kurulumu Arch'ta
  reddedilir; yenileme yolu Debian ve Ubuntu'da çalışır.
- **Yenileme yolunun komut kapsamı neden "kapalı".** Kit bildiriminin bir alanı
  ya da bir protokol sürümü değildir. Yardımcının içine derlenmiş bir listedir:
  `validateIndependentMailCommand` (`cmd/agent/mail_renewal_entry.go`):
  `dovecot --version`, `doveconf -n`, dokuz sabit ayar için `postconf -h`, iki
  sabit birim için `systemctl reload` ve `systemctl is-active --quiet`; her biri
  dört sistem dizininden birindeki kurallı yoluyla. Yardımcı bunu her
  başlatmadan önce (`runMailHostCertificateCommand`) ve yeniden çalıştırılan
  gözetmende (`service_mutation_supervisor_linux.go`) bir kez daha denetler.
  `TestIndependentMailSupervisorCommandScope` koruma testi listeyi sabitler ve
  reddedilenler arasında `/usr/sbin/postfix check` komutunu adıyla sayar.
  `MAIL-RENEWAL-EXECUTOR.md` ve `MAIL-RENEWAL-OBSERVATION.md` bunu yardımcının
  sözleşmesi olarak belirtir; yardımcının ve korumalı alanının gerçek sistem
  kabulü (BB, BD, BE) tam olarak bu listeyi ölçmüştür. `postfix check`
  komutunun dışarıda tutulmasının kendi nedeni vardır: eksik kuyruk dizinlerini
  oluşturur; yenileme ise sahibin elindekini gözleyebilir ve yeniden
  yükleyebilir ama değiştiremez. Kit bildirimi
  (`celikpanel-mail-renewal-runtime/v1`) yardımcının baytlarını bağlar; farklı
  bir liste farklı bir yardımcıdır, dolayısıyla farklı bir nesildir; her sürüm
  derlemesi de zaten budur. Biçim değişikliği sayılacak olan birim şablonudur
  (`ProtectSystem=full`, `NoNewPrivileges`, `PrivateTmp`): okuyucu yalnız tam
  v1 şablonunu tanır.
- **Değişen, yenileme (yol 2 ve 3).** Bir hizmete gönderilen tek şey
  `systemctl reload` olarak kalır: birimin kendi yeniden yüklemesidir, sahibinin
  ona eklediği her şeyle birlikte; komut listesi de değişmedi. Çıkış durumu ve
  `is-active` artık sonuç değildir. Her hizmetin yeniden yüklenmesinden ve
  yeniden gözlenmesinden sonra yardımcı, o hizmetin bu sunucudaki kendi
  dinleyicileriyle TLS el sıkışması yapar ve sunulan sertifikayı seçili olanla
  karşılaştırır (`cmd/agent/mail_served_certificate.go`): Postfix için 465,
  sonra STARTTLS ile 587 ve 25; Dovecot için 993, 995, sonra STARTTLS/STLS ile
  143 ve 110; `127.0.0.1` ve `::1` üzerinde, yalnız geri döngüde hiçbir şey
  yanıt vermezse bu sunucunun öteki adreslerinde. Sunucu adı gönderilmez; bu
  yüzden hizmet varsayılan sertifikasını, yani sunucu sertifikasını sunar. Ad
  çözülmez ve başka bir sunucuya bağlanılmaz. Sınırlıdır: bağlanmak için bir
  saniye, bir alışveriş için üç, hizmet başına dokuz. Üç yanıt vardır: bir
  dinleyici seçili sertifikayı sunar (doğrulandı); dinleyiciler yanıt verir ve
  bekleme süresinde hiçbiri onu sunmaz (doğrulandı: etkin değil); hiçbir
  dinleyici TLS ile yanıt vermez (bilinmiyor). Bilinmeyen ve "etkin değil"
  yanıtlarının ikisi de işlemi, daha önce başarısız bir yeniden yüklemenin
  yaptığı gibi açık bırakır; hiçbiri etkinleştirildi diye kaydedilmez. Bunun
  için komut gerekmez; bu yüzden yardımcının mevcut korumalı alanında çalışır
  (v1 birimi ağı kısıtlamaz).
- **Değişen, Hizmetler sayfası (`POST /api/v1/service/action`).** Agent artık
  yalnız `systemctl` çıkış durumuyla yanıt vermez
  (`cmd/agent/service_action_verify.go`).
  - *Postfix ve Dovecot* doğrulanmış yardımcıları kullanır. Postfix: başlatma,
    yeniden başlatma ve yeniden yükleme için önce `postfix check`; reddi
    yanıtın kendisidir. Yeniden yükleme `postfix reload` ve sonrasında çalışan
    bir ana süreçtir; başlatma ve yeniden başlatma systemd üzerinden gider ve
    `postfix status` ile ana sürecin süreç kimliğine göre değerlendirilir;
    durdurma, `postfix status` ana sürecin çalışmadığını söylediğinde
    doğrulanır. Dovecot: önce `doveconf -n`; `systemctl reload` (artık durmuş
    bir Dovecot'u başlatamaz), başlatma, yeniden başlatma; her birinin ardından
    iki okuma boyunca yerinde kalan bir ana süreç aranır; durdurma, birimin ana
    sürecinin kalmamasıyla doğrulanır. Çalışan bir hizmette "Başlat" hiçbir
    şeyi değiştirmez ve bunu söyler; durmuş bir hizmette "Yeniden yükle"
    başarısız olur ve onu başlatmaz.
  - *Başka her birime* önce ne olduğu sorulur (`systemctl show`: `Type`,
    `ExecStart`, `Wants`, `ConsistsOf`, `PropagatesReloadTo`). Tek başlatma
    komutu `/bin/true` olan bir oneshot birim sarmalayıcıdır: Debian ve
    Ubuntu'nun `postgresql.service` birimi; arkasında
    `postgresql@<sürüm>-<küme>.service` vardır. Eylemi, systemd'nin adını
    verdiği örnek birimlerle değerlendirilir: başlatmada istediği birimler
    etkindir; yeniden başlatmada onlar ve çalışmakta olanlar yeni bir ana
    süreçle etkindir; durdurmada hiçbiri etkin değildir; yeniden yüklemede
    çalışan her biri, o andan sonra çalışmış bir yeniden yükleme komutu
    (`ExecReload`) ile `ReloadResult=success` gösterir ve hâlâ etkindir. Eylem
    için arkasında hiçbir şey olmayan bir sarmalayıcı ya da okunamayan durum
    bilinmeyendir; durum eylemden önce okunamıyorsa hiçbir şey gönderilmez.
  - *Kendi hizmetini çalıştıran bir birim* iş sonucunu ve sözlerini korur
    (nginx, Arch'ın `postgresql.service` birimi, doğrudan adı verilen bir örnek
    birim, `wg-quick@`).
  - *Katalogda yalnız iki birim sarmalayıcıdır:* `postfix` (Ubuntu 24.04; 13
    öncesi Debian) ve `postgresql` (Debian, Ubuntu). Öteki birim adları üç
    platformda gerçek birimler ya da onların takma adlarıdır.
  - *Yanıtlar.* `reason` değeri `check`, `reload`, `start`, `stop`, `verify`
    ya da `command` olan `502 SERVICE_ACTION_FAILED` ve `502
    SERVICE_ACTION_UNKNOWN`; ikisi de `vars.unit`, `vars.action`,
    `vars.command` (sahibin hizmetin kendi yanıtını okumak için çalıştırdığı
    komut), `vars.detail` (sınırlı tek satır) ve hizmetin sahibi başka bir
    birimse `vars.owner_unit` taşır. Başarısız bir eylem eskiden `500`
    "internal server error" yanıtlıyordu. Denetim kaydı, bilinmeyen bir sonuç
    için `failed` yerine `unknown` der.
- **Değişmeyen ve nedeni.**
  - *Yardımcının komut kapsamı.* `postfix reload`, `postfix status`, `doveadm
    reload` ve `systemctl show` kapsamın dışında kalır. Postfix'in kendi
    komutlarını yardımcının korumalı alanından çalıştırmak hiç ölçülmedi ve
    birimin yeniden yüklemesini atlamak olurdu. El sıkışması, yenilemenin
    sorduğu soruyu yanıtlar.
  - *Yayımdan önceki denetim* hâlâ `is-active` kullanır. Yayımı reddedebilen bir
    el sıkışması, dinleyicilerine ulaşamadığı bir sunucudan yenilenmiş
    sertifikayı esirgerdi; Postfix durmuşken yayımlanan bir sertifika hiçbir
    şeye zarar vermez, çünkü Postfix başladığında onu okur.
  - *Mevcut bir sunucunun kayıtlı yardımcısı.* Aşağıdaki geçişe bakın.
- **Şema ya da sürüm geçişi.**
  - Kalıcı durumda yok: defter v1, kabul edilmiş plan v1, makbuz v1, kit
    bildirimi şeması ve üç yerel şablon bayt bayt aynıdır; veritabanı şeması
    değişmez.
  - Yardımcının baytları her sürümde olduğu gibi değişir; bu yüzden bu kaydı
    içeren bir sürümün kit nesli farklıdır. Kayıtlı bir sunucu, kaydolduğu
    nesli korur: kancası ve birimi o neslin `renew` dosyasını adlandırır, bir
    Panel güncellemesi yeni nesli yalnız onun yanına yayımlar
    (`prepare-mail-renewal-runtime`) ve "mevcut bağımsız zamanlamalar,
    geçerli kitleriyle birlikte korunur" (`MAIL-ENROLLMENT-RESERVATION.md`).
    Dolayısıyla: önceki Agent kancasını taşıyan bir sunucu denetimi, sahibi
    Paneli güncellediğinde alır; böyle bir sürümden itibaren kaydolan bir
    sunucu onu yardımcısında taşır; zaten kayıtlı bir sunucu onu yalnız
    güncellenmiş Agent'ın işçisi kuyruğu yardımcının zamanlayıcısından önce
    aldığında görür, Agent yokken hiç görmez. Kayıtlı bir sunucuyu daha yeni
    bir nesle taşımak aşağıda tasarlandı, uygulanmadı.
  - Agent RPC, eklemeli: `ServiceActionResult.Outcome`, `.Stage`, `.Applied`,
    `.Detail`, `.Unit`. Daha eski bir Panel bunları yok sayar ve başarı olmayan
    her yanıtta yine `Error` görür. HTTP, eklemeli: yukarıdaki iki kod;
    başarılı bir yanıt `outcome`, `applied` ve `unit` kazanır. Panel ve Agent
    tek sürümle birlikte kurulur.
- **Kurtarma davranışı.**
  - *Yenileme.* Seçili sertifika seçili kalır; ayarlara, deftere, kuyruğa ve
    sertifika kanıtına dokunulmaz. İşlem açık kalır ve aynı istek tarafından
    mevcut sınır içinde yeniden denenir (üç yürütme, sonra sahibin açık
    `--retry-selected` ya da `--retry-failed` komutu); başarısız bir yeniden
    yüklemeden sonra olduğu gibi. Yardımcının günlük satırı ve Agent'ın kayıt
    satırı artık hangi hizmet olduğunu, "tamamlanmadı" mı "doğrulanamadı" mı
    olduğunu, komutu (`postfix reload`, `doveadm reload`, `postfix status`) ve
    aynı işlemin süreceğini söyler. Bir işlem açıkken sonraki bir yenileme
    kabul edilmez; bu zaten böyleydi.
  - *Hizmetler sayfası.* Hiçbir şey yeniden denenmez ve hiçbir şey geri
    alınmaz. Reddedilen bir yapılandırma başlatmayı, yeniden başlatmayı ve
    yeniden yüklemeyi, bir şey gönderilmeden önce durdurur; durdurma her zaman
    gönderilir. Önbellekteki hizmet taraması, başarısız ya da bilinmeyen bir
    yanıttan sonra da tazelenir.
- **Kanıt.** Yalnız bileşen testleri; gerçek sistem ölçümü bekliyor.
  `cmd/agent/mail_served_certificate_test.go` (Postfix önceki sertifikayı
  sunarken 0 ile çıkan bir sarmalayıcı; yeniden yüklemesinden sonra onu koruyan
  Dovecot; önce eski, sonra yeni bir süreç; dinleyici yok; TLS sunmayan bir
  dinleyici; tek bir sunucu adresine bağlanmış bir hizmet; her STARTTLS; iptal
  edilmiş bir işlem; cümleler; komut kapsamının genişlememesi);
  `mail_host_certificate_reload_test.go` (yeniden yükle, gözle, sor sırası;
  denetimsiz bir yeniden yükleme reddedilir); `service_action_verify_test.go`
  (hizmet izlemezken 0 ile çıkan bir sarmalayıcıda Postfix ve Dovecot
  eylemleri; her eylem için arkasındaki birimlerle değerlendirilen bir
  sarmalayıcı, kanıt klasöründeki `ExecReload` metni örnek veri olarak;
  bilinmeyen; iş sonucunu koruyan gerçek birimler);
  `cmd/panel/service_action_outcome_test.go`. Hiçbir test posta sunucusu
  gerektirmez; dinleyiciler bellektedir. Ayrıcalıklı komut korumasına girdi
  eklenmedi: her komut mevcut başlatıcılardan geçer ve el sıkışması bir süreç
  değil, bir bağlantıdır.
- **Açık.**
  - *Gerçek hizmetlerde ölçülmedi.* Bir gerçek sistem hücresi, Ubuntu 24.04 ve
    Debian 13'te, Panel ve Agent durmuşken ve işi kayıtlı yardımcı yaparken
    şunları göstermelidir: (a) sağlıklı bir yenileme: 465, 587, 993 üzerinde
    sunulan parmak izi öncesinde önceki, sonrasında seçili sertifikaya eşittir,
    işlem tamamlanır, günlük Postfix ve Dovecot'un yeniden yüklemesini
    gösterir; (b) örneğin yeniden yüklemesi başarısızken Ubuntu (P1'deki gibi
    `main.cf` içinde Postfix'in reddettiği bir satır): `systemctl reload
    postfix.service` 0 ile çıkar ve işlem açık kalır ya da tamamlanır;
    dinleyicilerin ne sunduğu her iki durumda da kaydedilir; (c) `postfix@-`
    durmuş ve sarmalayıcı etkinken Ubuntu: "doğrulanamadı", hiçbir şey
    etkinleştirildi diye kaydedilmez, sahip Postfix'i başlattıktan sonra
    tamamlanır; (d) `local.conf` içinde reddettiği bir satırla Dovecot:
    `doveadm reload` 0 ile çıkar, önceki sertifika kalır, "tamamlanmadı"; (e)
    el sıkışmaları yardımcının korumalı alanında başarılı olur; (f) örnek
    durmuşken Ubuntu'da `systemctl is-active postfix.service` ne der.
    Hizmetler sayfası için: reddedilen bir `main.cf` ile Ubuntu'da `postfix`
    için Yeniden yükle ve Yeniden başlat; Debian ve Ubuntu'da `postgresql`,
    her eylem, başlamayan bir kümeyle ve sahibin başarısız yeniden yükleme
    kancasıyla; gerçek `ConsistsOf`, `Wants`, `PropagatesReloadTo`,
    `ReloadResult` ve `ExecReload` değerleri; üç platformda Dovecot'un birim
    metni.
  - *Postfix için "doğrulandı" neyi kanıtlar.* Yayımdan sonra başlayan bir
    Postfix sunucu süreci, ana süreç yeniden yüklenmemiş olsa bile seçili
    sertifikayı okur; boşta bekleyen bir süreç `max_idle` içinde çıkar. Denetim
    bir dinleyicinin seçili sertifikayı sunduğunu kanıtlar; zaten çalışmakta
    olan her sürecin değiştirildiğini kanıtlamaz.
  - *Posta dinleyicilerine bu sunucudan ulaşılamayan bir sunucu* (kendi
    adreslerinin hiçbirinde 25, 465, 587 ya da 110, 143, 993, 995 üzerinde TLS
    yok) ya da sahibi `master.cf` içinde her dinleyiciye başka bir sertifika
    vermiş bir sunucu: yenileme sertifikayı yayımlar, yeniden yükler, sonra
    sahip sürdürene kadar "doğrulanamadı" ya da "tamamlanmadı" olarak açık
    kalır ve sonraki bir yenileme onun arkasında bekler. Bu kayıttan önce böyle
    bir sunucu kanıt olmadan etkinleştirildi diye kaydediliyordu. CelikPanel'in
    kurduğu yığın bu kapıları açar.
  - *Tasarlandı, uygulanmadı: kayıtlı bir sunucuyu daha yeni bir yardımcı
    nesline taşımak.* Dosya, yüklü birim ve ters işlem yapı taşları vardır ve
    gerçek sistem kanıtları bulunur (tam önceki kitle
    `celikpanel-mail-renewal-transition/v1`, ön görüntü v1, dosyalar v1, yüklü
    v1; `MAIL-RENEWAL-KIT.md`). Eksik olanlar: kaydınkinin yanında bir
    "yükseltme" işlemi için, yalnız sahibin gözden geçirdiği adımla kabul
    edilen kalıcı bir ayırma ve dağıtıcı; çalışan bir yenilemenin birimini
    değiştirmek yerine onu beklemek; uygulama geri alma kuralı (kabul edildiği
    Agent bildirimi geri yüklendiğinde önceki nesle ters işlem); ve sahibin
    göreceği ekran. Üç şablon değişmedikçe bildirim şeması v1 kalır; `v2`
    yalnız bir şablon ya da bildirim alanı değişirse gerekir ve o zaman okuyucu
    ikisini de tanımalıdır. Sahip, posta sertifikası durumunda yenileme
    yardımcısının hangi sürümden olduğunu görür (yardımcı zaten
    `--inspect-build-identity` yanıtlar); bu kayıttan önceyse, hizmetleri
    sundukları sertifikayı doğrulamadan yeniden yüklediğini, onu taşıyan tek
    bir gözden geçirilmiş eylemle ve Panel olmayan bir sunucu için aynı eylemin
    yeni değişmez yardımcının root komutu olarak verilmiş biçimiyle birlikte
    görür. O zamana kadar kayıtlı bir Ubuntu sunucusunun sahibi bir yenilemeden
    sonra şunu karşılaştırır: `openssl s_client -connect localhost:465
    </dev/null 2>/dev/null | openssl x509 -noout -fingerprint -sha256` ile
    `openssl x509 -noout -fingerprint -sha256 -in
    /etc/ssl/celikpanel/_mail/host/current/fullchain.pem`; farklıysa `sudo
    postfix reload` çalıştırır.
  - *Ekran metni (2026-10-10 birleştirmesi).* Katalogda
    `err.SERVICE_ACTION_FAILED.*` ve `err.SERVICE_ACTION_UNKNOWN` girdileri
    İngilizce ve Türkçe vardır; Hizmetler ekranları onları hizmetin satırı,
    komut ve hizmeti çalıştıran birimle birlikte yerinde gösterir (bu tarihli
    işlem yönlendirmesi kaydı). Doğrulanmış hata hata yüzeyinde, bilinmeyen
    sonuç dikkat yüzeyinde durur. Sahte sunucuya karşı tarayıcıda incelendi;
    gerçek bir hizmette değil.
  - *Sarmalayıcı yalnız olumlu kanıtla tanınır.* `systemctl show` eylemden önce
    okunamıyorsa birim kendi iş sonucunu korur.
  - `StartServiceMutation` RPC'si (Postfix ve Dovecot; bir posta hizmeti
    kurulduğunda kullanılır) artık aynı doğrulanmış yoldan başlatır.

### Durum değiştiren istek tek bir kimlik taşır; yineleme yanıtlanır, bir daha çalıştırılmaz (ilkeler 2, 4 ve 6, 2026-10-10)

D-025 ilkeleri 2 (zaman aşımı; başarısızlığın, başarının ya da yeniden başlatma
izninin kanıtı değildir; bilinmeyen ayrı bir durumdur), 4 (tarayıcı gözlemcidir;
yeniden deneme sınırlı, yinelenebilir ve tek bir işleme bağlıdır) ve 6 (bir
işlemin kimliği yeniden yükleme ya da yeniden bağlanmadan sonra erişilebilir
kalır); anayasanın 3. kuralı ("yenileme, yeniden bağlanma ve zaman aşımı asla
yinelenen işe yetki vermez"); D-024, D-029. Hiçbir P0 işi kapanmadı ya da
ilerlemedi. Gerçek tarayıcı incelemesiyle ve `7a64bda91` kaynağının salt-okur
dökümüyle bulundu; kurulu bir sunucuda gözlenmedi.

- **`7a64bda91` kaynağında doğrulandı.**
  - *Tarayıcı isteği kendiliğinden yineler.* Bir POST gönderilirken bağlantı
    sıfırlanırsa Chrome onu yeniden gönderir: tek tıklama Panel'e üç kez
    ulaştı. Durum değiştiren yaklaşık 115 rotadan 12'si iki kez çalıştığında
    zararlıdır.
  - *Sıfırlama ilk denemeyi yarıda bırakıyordu.* İşleyiciler bağlantının
    bağlamını Agent çağrısına ve sonrasındaki veritabanı yazımlarına veriyordu.
    İptal edilen Panel dönerken Agent sürdürüyor, yineleme de bu duruma karşı
    çalışıyordu.
  - *Bu kaydın sekiz rotası; her biri kodda okundu ve
    `TestRequestIdentityEightRoutesRepeatTheirEffectWithoutTheGuard` ile
    yeniden üretildi:*
    - alan adı yedeğinin geri yüklenmesi: Agent'ta kilit yoktu; her geliş bir
      güvenlik yedeği yazıyor, belge kökünü değiştiriyor ve veritabanlarını
      yan yana içe aktarıyordu;
    - cPanel içe aktarımı: iki Agent çağrısı arasında, site yarı aktarılmış
      hâlde duruyordu
      (`TestImportApplyWithoutTheGuardStopsWhenTheConnectionGoesAway`);
      yineleme sonra "alan adı zaten var" diye reddediliyordu;
    - Let's Encrypt yeniden düzenleme: her geliş bir düzenleme daha zorluyordu
      (üç geliş, üç düzenleme);
    - elle yedek: iş anahtarı yoktu; iş kilidi alınmıyor ve her geliş için bir
      arşiv üretiliyordu;
    - Panel'in veritabanı motorundaki kendi hesabı: her gelişte yeni parola;
      iki gelişi ayıran bir şey yoktu ve kayıt bağlantının bağlamında
      yazılıyordu;
    - VPN eşi: her gelişte yeni anahtarlar ve yeni adres (üç eş);
    - veritabanı sunucusunda veritabanı: MariaDB ikinci `CREATE DATABASE IF NOT
      EXISTS` komutunu kabul eder, yineleme mevcut kayıtta başarısız olur ve
      telafisi ilk isteğin oluşturup kaydettiği veritabanını siler;
    - alan adının veritabanı: motorda oluşturuluyor, Panel'de kaydedilmiyordu.
- **Değişen.**
  - *Koruma* (`cmd/panel/request_identity.go`), kimlik doğrulamanın içinde ve
    yönlendiricinin önünde. Sekiz rotadan birine gelen istek
    `X-CelikPanel-Request-Id` (32 küçük harfli onaltılık karakter) taşımalıdır;
    taşımıyorsa yanıt `428 REQUEST_ID_REQUIRED` olur ve işleyiciye ulaşılmaz.
    İlk geliş bir `running` satırı yazar ve işleyiciyi, bağlantının iptal
    edemeyeceği, rotanın süre sınırıyla sınırlı bir bağlamda çalıştırır (geri
    yükleme 40 dk, içe aktarım 2 sa, sertifika 25 dk, yedek 35 dk,
    veritabanları 15 dk, motor hesabı 12 dk, VPN eşi 10 dk). Yanıt önce
    saklanır, sonra gönderilir. Satırı yazılamayan işleyici hiç başlamaz.
  - *Yineleme* (aynı kimlik, kullanıcı ve yöntem + yol + sorgu + gövdenin
    SHA-256'sı) satırdan yanıtlanır. İlki sürerken en çok 20 saniye bekler,
    sonra aynı kimlikle `409 REQUEST_IN_PROGRESS` alır. Aynı kimlik başka bir
    şey için gelirse `409 REQUEST_ID_REUSED`.
  - *Bilinmeyen, bilinmeyen olarak kalır.* Önceki sürecin ya da beklenmedik biçimde
    duran bir işleyicinin `running` bıraktığı satır `interrupted` olur;
    yinelemesi `409 REQUEST_OUTCOME_UNKNOWN` alır ve istek o kimlikle bir daha
    asla çalıştırılmaz.
  - *Gizli bilgiler saklanmaz.* Motor hesabı ve VPN eşi rotaları, o isteğin
    ürettiği parolayı taşıyan veritabanı yanıtı ve 64 KiB'ı aşan her yanıt
    yalnızca durum kodunu saklar; yineleme `409
    REQUEST_COMPLETED_RESULT_NOT_RETAINED` alır (ilk deneme hatayla bittiyse
    `failed` gerekçesiyle). İstek gövdesi hiçbir zaman saklanmaz.
  - *Agent'ta.* Bir alan adının geri yüklemesi sürerken ikincisi, hiçbir şey
    okunmadan ve yazılmadan reddedilir (Panel'de `409
    BACKUP_RESTORE_IN_PROGRESS`). Elle alınan yedek istek kimliğini iş anahtarı
    olarak gönderir (`request:<kimlik>`); böylece Agent'ın iş kilidi ve bu işin
    daha önce yayımladığı arşivi araması geçerli olur.
  - *Panel'de.* Bir veritabanı sunucusunun kendi hesabının açılması, yeniden
    anahtarlanması ve kaldırılması sırayla çalışır; her biri satırı kilit
    altında yeniden okur.
  - *Tarayıcıda.* Tek fetch yakalayıcısı başlığı, gövdesinde `request_id`
    taşımayan, GET olmayan her `/api/` çağrısına ekler; eylem başına tek
    kimlik, başka kökene asla. Sekiz rotada kaybolan yanıt (bağlantı hatası ya
    da JSON olmayan bir 408, 429, 502, 503, 504; Panel'in bu durum kodlarından
    biriyle gelen kendi reddi yanıtın kendisidir ve gösterilir) 1,5 saniye
    sonra aynı kimlikle bir kez daha istenir ve o yanıt kullanılır. O da yanıt
    getirmezse, ya da Panel `REQUEST_OUTCOME_UNKNOWN` ya da
    `REQUEST_IN_PROGRESS` yanıtlarsa, sekiz ekranın her biri sonucu, uzak durum
    kuralının dördüncü partisinin kimliksiz bir değişiklik için yaptığı gibi
    bilinmiyor diye gösterir: hangisinin olduğunu söyleyen, yerinde duran bir
    bildirim, salt-okur bir yeniden okuma ve o okuma yanıtlanana dek kapalı
    kalan değiştiren ya da kaldıran denetimler. Tek seferlik sonucu kimseye
    ulaşmadan yapılmış değişiklik, neyin yapıldığını ve ne yapılacağını
    söyler. İçe aktarım sayfası isteğinin kimliğini ve
    tam gövdesini tutar: salt-okur kontrolden sonra yeniden başlatmak aynı
    istektir; sunucu onu ilk çalışmadan yanıtlar ve iki kez içe aktaramaz.
  - Diğer her rota, başlık olsun olmasın, eskisi gibi davranır.
- **Şema ya da sürüm geçişi.** Göç 43 (`043_request_identities.sql`),
  `request_identities` tablosunu ve bitiş dizinini olağan defter üzerinden
  oluşturur; mevcut hiçbir tablo değişmez. Eski bir Panel, 43. girdiyi taşıyan
  defterde açılmayı reddeder
  (`TestOlderReleaseRefusesALedgerWithTheRequestIdentitiesEntry`); geri dönüş,
  önceki her göçte olduğu gibi güncelleme öncesi anlık görüntünün geri
  yüklenmesidir. Tablo sahibin verisini tutmaz: onu kaybeden bir geri
  yüklemeden sonra yineleme bir ilk geliştir; bu değişiklikten önce de öyleydi.
  **Artık zorunlu:** sekiz rotada başlık. Eklemeli: durum değiştiren diğer her
  çağrıdaki başlık (yok sayılır), korunan yanıtlardaki
  `X-CelikPanel-Request-Id` ve `X-CelikPanel-Request-Replayed`, korumanın
  retlerindeki `vars.request_id`, elle yedeklerde `CreateRequest.JobKey` (eski
  Agent'ın zaten okuduğu bir alan), Agent yanıtı `RESTORE_IN_PROGRESS`. Yeni ret
  kodları: `REQUEST_ID_REQUIRED`, `REQUEST_ID_REUSED`, `REQUEST_IN_PROGRESS`,
  `REQUEST_OUTCOME_UNKNOWN`, `REQUEST_COMPLETED_RESULT_NOT_RETAINED`,
  `BACKUP_RESTORE_IN_PROGRESS`. Güncellemeden önce açılmış sayfa, yeniden
  yüklenene dek sekiz rotada reddedilir.
- **Kurtarma davranışı.** Hiçbir şey kendiliğinden yeniden denenmez ya da
  onarılmaz. Panel açılışta, herhangi bir uygulama isteğine hizmet vermeden
  önce her `running` satırını `interrupted` yapar; bu sürecin çalıştırmadığı
  bir `running` satırı, yinelemesi geldiğinde de aynı biçimde ele alınır;
  böylece başarısız bir açılış geçişi ya da sonucun yazılamaması, kimsenin
  yürütmediği bir işi beklemeye dönüşemez. Yarıda kalan isteğin sonucu
  bilinmez: sahip sayfadaki mevcut durumu kontrol eder ve değişikliği yalnızca
  eksikse yeniden yapar. Agent'ın işi, Panel'in süre sınırıyla ya da Panel'in
  yeniden başlamasıyla iptal edilmez; yerel hizmetler Panel olmadan eskisi
  gibi çalışmayı sürdürür ve satırlar 24 saat sonra silinir.
- **Kanıt.** Bileşen testleri; gerçek sistem denemesi yok.
  - Panel, koruma: `TestRequestIdentityFirstArrivalRunsAndReplayIsAnsweredFromTheRow`,
    `TestRequestIdentityNeverStoresTheRequestBody`,
    `TestRequestIdentityIsRequiredOnProtectedRoutesAndIgnoredElsewhere`,
    `TestRequestIdentityReusedForADifferentRequestIsRefused`,
    `TestRequestIdentityReplayWhileRunningWaitsThenSaysInProgress`,
    `TestRequestIdentityRunningRowsAreInterruptedAtStartAndNeverReExecuted`,
    `TestRequestIdentityOversizeAnswerKeepsOnlyItsStatus`,
    `TestRequestIdentitySecretAnswersAreNeverStored`,
    `TestRequestIdentityExpirySweep`,
    `TestRequestIdentityHandlerPanicLeavesATruthfulRow`,
    `TestRequestIdentityHandlerOutlivesTheConnection`,
    `TestRequestIdentityConcurrentArrivalsRunOnce`,
    `TestRequestIdentityHandlerDoesNotRunWithoutItsRow`,
    `TestKeyedLocksSerialisePerKeyAndForgetIdleKeys`.
  - Panel, sekiz rota; ürünün yönlendiricisi üzerinden, sahte bir Agent ya da
    veritabanı sürücüsüyle: `TestRequestIdentityEightRoutesSentThreeTimesInARow`,
    `TestRequestIdentityEightRoutesSentThreeTimesAtOnce` (tek etki, aynı yanıt;
    tek seferlik yanıtı tam olarak bir geliş alır),
    `TestRequestIdentityEightRoutesRepeatTheirEffectWithoutTheGuard`,
    `TestRequestIdentityRoutesMuxMirrorsMain`,
    `TestImportApplyIsNotCutWhenTheConnectionGoesAway`,
    `TestImportApplyWithoutTheGuardStopsWhenTheConnectionGoesAway`,
    `TestDatabaseAdminAccountChangesAreSerialisedPerServer`,
    `TestRestoreRefusedByTheAgentWhileAnotherRunsIsANamedRefusal`. İçe aktarım
    durumu, içe aktarımın ikinci Agent çağrısında biter; bütün bir içe aktarım
    çalıştırılmadı.
  - Agent: `TestOnlyOneRestoreOfADomainHoldsTheLock`,
    `TestConcurrentRestoreClaimsNeverOverlap`,
    `TestRestoreBackupIsRefusedWhileAnotherRestoreOfTheDomainRuns`,
    `TestSecondRestoreOfADomainIsRefusedWhileTheFirstRuns`,
    `TestManualBackupWithTheRequestJobKeyPublishesOnce`.
  - Göç: `TestRequestIdentitiesMigrationContracts`,
    `TestRequestIdentitiesMigrationAppliesToAnExistingDatabase`,
    `TestOlderReleaseRefusesALedgerWithTheRequestIdentitiesEntry`.
  - Web: `web/tests/request-identity-runtime.test.mjs` (ayrıca: Panel'in kendi
    reddi asla yeniden sorulmaz; sekiz ekran için sonucu bilinmeyen değişikliğin
    tek tanımı); `web/tests/remote-state-mounted-batch4.test.mjs` içindeki yedek
    durumları; `web/tests/service-action-outcome.test.mjs` (yalnız-durum
    yanıtları); `web/tests/remote-state-mounted.test.mjs` içindeki içe aktarım
    durumu. Düzenek: `deploy/e2e/dns-pair-acceptance/test_panel_api.py` (sürücü,
    güvenli olmayan isteklerini web arayüzünün yaptığı gibi adlandırır);
    `test_populated_database.py`, `test_database_exchange_rows.py` ve
    `test_guest_populated_baseline.py` (43 şeması sabiti).

Açık: gerçek, kurulu bir Chrome, bu korumanın sözleşmesini tutan yerel bir
sahte sunucuya karşı çalıştırıldı (`web/tools/browser-inspect`; `idbackup`,
`idrestore`, `idcertificate`, `iddomaindb`, `idserverdb`, `idaccount`,
`idpeer`, `idimport`, `idrefusal`, `serviceaction` senaryoları; sekiz
yapılandırmanın her birinde 53 durum: 1440x900 ve 390x844, İngilizce ve Türkçe,
açık ve koyu). Bağlantı gerçekten sıfırlandığında tek tıklama sahte sunucuya en
çok 10 kez ulaştı (Chrome'un kendiliğinden yinelediği istekler ve sayfanın tek
ikinci sorusu), her varış tek kimlikle; sekiz değişikliğin her biri bir kez
yapıldı. Bu, tarayıcının bu korumaya değil, bir sahte sunucuya karşı ölçümüdür.
Sekizden birinin ortasında hiçbir Panel yeniden başlatılmadı; gerçek bir geri
yükleme, içe aktarım, sertifika düzenleme, yedek ya da veritabanı motoru
çalıştırılmadı. Rota süre sınırları ve
20 saniyelik bekleme seçilmiştir, ölçülmemiştir. Süre sınırı Panel'in
işleyicisini sınırlar; Agent RPC'sinin iptal edemediği Agent işini sınırlamaz.
Korunan bir istek sürerken duran Panel, Agent'ın işini uzlaştırılmamış bırakır:
satır "bilinmiyor" der ve sahip kontrol eder. Sahibin başlattığı panel
güncellemesi, Panel'i durdurmadan önce henüz `running` istek kimliklerine
bakmıyor. Koruma aynı isteğin yinelemesini yanıtlar; iki ayrı tıklama iki
istektir ve ikisi de çalışır; yalnızca rotanın kendi kilidinin reddettiği ya da
sıraya koyduğu yerler ayrıdır (geri yükleme, motor hesabı, sertifika). Motor
hesabı yanıtı parola taşımaz, yine de yalnızca durum kodu olarak saklanır;
ekran bu yinelemeyi olduğu gibi, başarı olarak ele alır. Elle alınan yedek
artık, zamanlanmış yedeğin zaten yaptığı gibi, alan adının yedek dizinindeki
okunamayan bir `.cpbak` dosyasında durur. Güncelleme düzeneğinin dolu
veritabanı kanıtı (`deploy/e2e/release-recovery/populated_database.py`),
2026-10-10 birleştirmesinden beri 38 ve 42'nin yanında 43 şemasını da sabitler:
göç defteri özeti `a0b5c4247f83...` ve şema özeti `48cbd3b47573...`; 43 göç
dosyasından, çevrimdışı testlerinin girdisini kurduğu yolla hesaplandı (aynı
hesap mevcut iki sabiti de üretir); 66 tablo: 42 şemasının 65 tablosu ve
`request_identities`. `verify_copy` ve `guest_populated_baseline.py verify
--expected-version` 43'ü kabul eder; `database_exchange_rows.verify_pair`
adayın hangi sabitlenmiş şemaya ulaştığını kendi defterinden okur, onu o sabite
bağlar ve yalnız göç içeren bir değişimden sonra `request_identities`
tablosunun boş olmasını ister. Bu adayı doğrulayan bir deneme, 42 verdiği yerde
43 verir. Onunla hiçbir deneme çalıştırılmadı. Panel'de bir veritabanı
kullanıcısının parolasını belirleyen bir denetim yoktur; bu yüzden "üretilmiş
veritabanı parolası yeniden belirlenir" (D-029) motorda yapılır; ekran bunu
söyler. Kapsanmayan: dökümün diğer zararlı rotaları (hizmet ve uygulama yeniden
başlatma, planlar, kayıtlar), yinelemeden sonra yanlış bildiren yaklaşık 38
rota, sınıflandırılamayan 7 rota ve sürüm belirteci taşıyan rotalar.

### İkinci gerçek sistem ölçümünden çıkan düzeltmeler (ilkeler 1-4 ve 6, 2026-10-11)

D-025 ilkeleri 1 (sahibin yerel yapılandırması algılanır, değiştirilmez), 2
(bilinmeyen; yok, boş ya da başarı değildir), 3 (güvensiz yazı kendi sınırında
durdurulur), 4 (bir değişiklik ön görüntüsünü okur, doğrular ve sınanmış bir
geri alması vardır) ve 6 (ekran yetkili durumu gösterir); D-022, D-024, D-029.
Hiçbir P0 işi kapanmadı ya da ilerlemedi. Kaynak: tek kullanımlık QEMU/KVM
konuklarında (Debian 13, Ubuntu 24.04, Arch; kanıt
`deploy/e2e/release-recovery/evidence/set2-20261011/`) 2026-10-09 (UTC) tarihli
`set2` koşusu. O koşu bundan önceki kaydın düzeltmelerini doğruladı ve üç aday
hata (P3, P4, P5) ile O6-O15 gözlemlerini ölçtü. Buradaki hiçbir şey kurulu bir
sunucuda gözlenmedi. Bu kayıt onları kaynakta düzeltir; düzeltmelerin hiçbiri
gerçek hizmetlerde ölçülmedi.

- **Ölçülen.**
  - *O15, tarayıcıya yanıtlanan bir gizli bilgi.* `POST
    /api/v1/import/cpanel/inspect` her posta kutusunun parola özetini
    yanıtlıyordu (`mail_accounts[].crypt_hash`): işleyici Agent'ın yanıtını
    geldiği gibi kodluyordu. Uygulama rotası arşivi zaten sunucuda yeniden
    okuyordu; sayfa arşivin yolunu ve sahibin seçimlerini gönderiyordu,
    özetleri asla göndermiyordu.
  - *P3, başarısız bir Yeniden yükle, kimsenin okumadığı "önceki ayarlarıyla
    çalışmayı sürdürüyor" sözüyle yanıtlandı.* (a) Sahibin, `ExecReload` komutu
    sunucuya sinyal gönderip sonra başarısız olan bir ek dosyasıyla PostgreSQL:
    örneğin `ReloadResult` değeri `exit-code` idi ve `pg_conf_load_time()`
    ilerlemişti; sunucu dosyalarını yeniden okumuştu. (b) Durmuş bir Postfix ya
    da Dovecot için Yeniden yükle aynı cümleyi aldı.
  - *O8, `main.cf` reddedilirken Postfix'i Durdur, ana süreç gitmiş olduğu
    hâlde `502 SERVICE_ACTION_UNKNOWN` ile yanıtlandı.* `postfix status` yanıt
    vermeden önce `main.cf` dosyasını okur; bu durumda yanıt veremez.
  - *P4, bir içe aktarımın dosya adımı, `homedir/public_html/` dizin üyesini
    taşıyan arşivi reddetti* ("unsafe cpmove member path"), rota `202` ve
    `status: pending` ile yanıtladı; alan adı, posta kutusu ve veritabanı içe
    aktarıldı, site dosyaları aktarılmadı. Bekleyen bir şey yoktu: her adım
    bitmişti.
  - *P5, Arch: PHP sitesi oluşturulamadı, bu yüzden her içe aktarım `500`
    yanıtladı.* Havuz dosyası Debian düzeni olan `/etc/php/8.5/fpm/pool.d/`
    altına yazılıyordu ve yeniden yükleme `php8.5-fpm` adlı bir birimi
    adlandırıyordu.
  - *O9.* Sertifika çıkarmayan bir certbot çalışması `500 INTERNAL` "internal
    server error" ile yanıtlandı.
  - *O10.* `database-servers/{id}/databases`, yeni kullanıcının parolasını
    çağıran göndermiş olsa da yanıtlıyordu; bu yüzden yanıt saklanmıyor ve
    yineleme yalnız-durum reddini alıyordu.
  - *O11.* Kurulum yalnızca genel bir DNS kaydını beklerken, yürütücüsünün
    çözümleyicilere yeniden sorduğu anlarda bir hizmet işlemi `409
    server_setup_busy` ile reddedildi.
  - *O14.* Veritabanları sayfası bir MariaDB 10.11.14 için `15.1` (Ubuntu
    24.04: istemcinin sürümü), Arch'ta ise `VERSION()` yazısının kendisini
    gösterdi.
- **Değişen.**
  - *İçe aktarım önizlemesi ve özetler*
    (`internal/transport/cpmove_contracts.go`, `cmd/agent/cpmove_rpc.go`,
    `cmd/panel/import_handlers.go`). Tarayıcıya, her alanı adıyla yazılmış
    kendi türü yanıtlanır: bir posta kutusu adresi, kotası ve `has_password`
    değeridir. `CpmoveMailAccount.CryptHash` hiçbir zaman JSON olarak kodlanmaz
    (`json:"-"`); Agent'tan Panel'e yerel RPC üzerinden ve yalnızca Panel
    istediğinde (`CpmoveInspectRequest.IncludeMailHashes`) gider; bunu yalnızca
    postalı bir içe aktarımın uygulanması ister. Uygulama, eskisi gibi, arşivi
    sunucuda yeniden okur. Parola alanı bir crypt özeti olmayan (askıya
    alınmış) posta kutusu artık atlanmak yerine `has_password: false` ile
    listelenir ve uygulama onu sessizce geçmek yerine içe aktarılmamış bir adım
    olarak bildirir.
  - *Başarısız bir yeniden yükleme yalnızca doğrulananı söyler*
    (`cmd/agent/service_action_verify.go`,
    `cmd/panel/service_action_outcome.go`, `internal/transport/rpc.go`). Üç
    yeni aşama. `not_running`: durmuş bir Postfix ya da Dovecot'un, ya da
    arkasında çalışan birim olmayan bir sarmalayıcının yeniden yüklenmesi;
    `409` ile yanıtlanır, hizmete hiçbir şey gönderilmemiştir. `reload_reread`
    ve `reload_not_reread`: yalnız PostgreSQL. Agent, yeniden yüklemeden önce
    yerel soket üzerinden ve sinyal göndermeden postmaster'ın süreç kimliğini
    (`postmaster.pid`), `pg_postmaster_start_time()` ve `pg_conf_load_time()`
    değerlerini okur; birimin başarısız diye bildirdiği bir yeniden yüklemeden
    sonra onları yeniden okur. Yalnızca iki okuma da aynı sunucu sürecine ve o
    süreç birimin ana sürecine aitse, daha geç bir yükleme zamanı "dosyalarını
    yeniden okudu", iki kez okunan değişmemiş bir zaman "okumadı" demektir.
    Başka her durumda ve sorulamayan her hizmette aşama yalın `reload` olur;
    cümlesi iki durumdan hiçbirini ileri sürmez.
  - *Postfix'i Durdur, ana sürece bakılarak değerlendirilir*
    (`cmd/agent/mail_service_verify.go`). Agent `systemctl stop postfix`
    komutundan sonra `<queue_directory>/pid/master.pid` içindeki süreç
    kimliğini ve `/proc/<pid>/comm` dosyasını okur: o kayıt yoksa ya da başka
    bir programa aitse ana süreç gitmiştir. Durdurma için artık `postfix check`
    sorulmaz. Yalnızca sürece bakılamıyorsa, eskisi gibi, Postfix'in kendisine
    sorulur ve yalnızca o zaman reddedilen bir yapılandırma sonucu bilinmez
    kılabilir.
  - *Bir arşivin dizin üyeleri* (`cmd/agent/cpmove_extract_linux.go`). Dizin
    olan bir üyenin adından, tar'ın onu sakladığı biçimdeki tek sondaki eğik
    çizgi atılır. Dayanak: tar biçimi (POSIX ustar tür bayrağı `5`; GNU tar,
    Python'un `tarfile` modülü ve Go'nun `tar.FileInfoHeader` işlevi çizgiyi
    yazar) ve içe aktarımın adı zaten temizleyen kendi incelemesi; depoda
    gerçek bir cPanel arşivi yok ve koşuda da yoktu. Diğer her ret yerinde ve
    sınanıyor: herhangi bir yerdeki `..` bileşeni, ters eğik çizgi, NUL,
    sondaki çift eğik çizgi, hiçbir şeye temizlenen yük yolu, sonda eğik
    çizgili dosya adı, sembolik bağlar, sabit bağlar, aygıtlar.
  - *İçe aktarım neye vardığını yanıtlar* (`cmd/panel/import_handlers.go`).
    Seçilen her parça aktarıldığında `200` ve `status: "active"`; yoksa
    `status: "partial"`, `code: IMPORT_PARTIAL`, `imported` ve `not_imported`
    listeleri, `domain_status` ve bir `message` (D-024). Hiçbir zaman `202` ya
    da `status: "pending"` yanıtlamaz. Oluşturulamayan bir site, çıplak bir
    `500` yerine `502 IMPORT_SITE_NOT_CREATED` olur.
  - *Tek birimli bir sunucuda PHP-FPM* (`internal/services/php_layout.go` ve
    Debian yollarını kuran beş dosya; `cmd/agent/site_rpc.go`,
    `cmd/agent/vhost_rpc.go`). Karar: Arch'ta PHP siteleri desteklenmek üzere
    tasarlanmıştır. Kaynaktaki dayanak: katalog `php-fpm` paketini pacman için
    eşler ve Arch'ın tek birimini adlandırır, kopya listesi o düzende sürümü
    programa sorar ve yetenek okuması, Alan adı ekle orada PHP sunsun diye
    değiştirilmiştir (B3b). Düzen, kopya listesinin okuduğu gibi sunucudan
    okunur: `/etc/php` altında kendi ağacı olan bir sürüm sürümlü düzendir; o
    ağacı olmayan ama `/etc/php/php-fpm.d` dizini olan sunucu tek birimli
    düzendir (havuzlar `/etc/php/php-fpm.d/` altında, birim `php-fpm`, program
    `php-fpm`, `/etc/php/php.ini`, soketler `/run/php-fpm/` altında). Soketin
    sahibi, var olan web sunucusu hesabıdır (`www-data`, `nginx`, `http`).
  - *certbot hatası türlenir* (`cmd/agent/certbot_failure.go`,
    `cmd/panel/certificate_issue_failure.go`). Agent, certbot'un kendi
    çıktısını üç tür için okur (otoriteye ulaşılamadı, otorite bir doğrulamayı
    reddetti, otoritenin bir sınırına ulaşıldı), `timeout` ve `tool` türlerini
    ve sınırlı tek bir satırı ekler. Yanıt, türü `reason` olarak taşıyan `502
    CERTIFICATE_ISSUE_FAILED` olur; certbot'un satırı yalnızca yöneticiye
    gider.
  - *Bekleyen bir kurulum hizmet işlemlerini reddetmez*
    (`cmd/panel/server_setup_operations.go`). Kural: satırı `running` iken bir
    yürütme değişiklik yapıyor sayılır; bulunduğu adım yalnızca genel
    çözümleyicilere soran genel adres denetimi (`access_dns`) ise sayılmaz.
    Yürütme olarak okunamayan satır değişiklik yapıyor sayılır.
  - *Çağıranın gönderdiği parola geri gönderilmez*
    (`cmd/panel/database_v2_handlers.go`). Veritabanı ve veritabanı kullanıcısı
    rotaları `password_set: true` yanıtlar; `password` yalnızca isteğin kendisi
    ürettiğinde gelir. Böylece ilk yanıt saklanır ve diğerleri gibi yinelenir.
    Gönderilen bir parolayı geri yansıtan başka bir rota bulunmadı.
  - *MariaDB sürümü sunucunundur* (`internal/services/mariadb_driver.go`,
    `version_detector.go`, `cmd/panel/database_admin_account_handlers.go`).
    Panel'in üzerinde hesabı olduğu her durumda çalışan motora, kendi yanıtını
    işaretleyen bir ifadeyle (`version=...`) sorulur; hizmet taraması istemciye
    değil sunucu programına sorar (`mariadbd --version`).
- **API değişiklikleri (sürüm notları için).**
  - `POST /api/v1/import/cpanel/inspect`: `mail_accounts[].crypt_hash` kalktı;
    `mail_accounts[].has_password` (mantıksal) yeni. Arşivde parolası olmayan
    posta kutusu artık listelenir.
  - `POST /api/v1/import/cpanel/apply`: bir parçası aktarılmadan biten içe
    aktarım için `202` yerine `200`; `status` değeri `active` ya da `partial`
    (eskiden `active` ya da `pending`); yeni alanlar `domain`, `domain_status`,
    `code`, `message`, `imported`, `not_imported`. Yeni ret `502
    IMPORT_SITE_NOT_CREATED`.
  - `POST /api/v1/service/action`: yeni gerekçeler `not_running` (`409` ile
    yanıtlanır), `reload_reread`, `reload_not_reread`; `main.cf` reddedilirken
    Postfix'i Durdur, ana süreç gittiyse `200` yanıtlar.
  - `POST /api/v1/domains/{id}/ssl/letsencrypt`: sertifika çıkarmayan bir
    certbot çalışması için `500 INTERNAL` yerine `reason` taşıyan `502
    CERTIFICATE_ISSUE_FAILED`.
  - `POST /api/v1/database-servers/{id}/databases` ve `.../users`: `password`
    yalnızca istek onu ürettiğinde; `password_set` yeni.
- **Değişmeyen ve nedeni.**
  - O6 ve O7 (yeniden başlatılan Panel süren bir geri yüklemeyi kesmez;
    öldürülen bir Panel'den sonra Agent onu bitirmişken satır sonucun
    bilinmediğini söyler) D-029'un tarif ettiği şeydir; satırı Agent ile
    uzlaştırmak bu kaydın parçası değildir.
  - O12: MariaDB için Yeniden yükle, systemd'nin kendi satırıyla yanıtlanır.
    Hizmetler ekranları yalnızca Başlat, Durdur ve Yeniden başlat gönderir; bu
    yüzden hiçbir ekran o Yeniden yükle'yi sunmaz, ona API üzerinden ulaşılır.
    O13 ve O2 değişmedi.
  - Bir kurulumun diğer DNS beklemeleri (`primary_dns`, `infrastructure_dns`)
    yeniden denetlenirken hizmet işlemlerini reddetmeyi sürdürür: yeniden
    denetimleri yerel DNS kayıtları yayımlayabilir. Son doğrulamanın (ters DNS
    denetimini de taşıyan) beklemesi satırı hiçbir zaman `running` yapmaz; bu
    yüzden hiç reddetmedi.
  - Tek birimli bir sunucuda eklenti dizinleri (`mods-available`, `conf.d`)
    hâlâ Debian'ınkilerdir ve PHP sürüm değişimi soket yolunu hâlâ Panel'de
    kurar; böyle bir sunucuda geçilecek tek bir sürüm vardır.
  - Bir motor için kaydedilmiş sürüm, Panel'in o motordaki hesabı yeniden
    oluşturulana dek kalır.
  - Alan Adları sayfası, bir alan adının `pending` durumunu bekliyor olabilecek
    bir silme sayar ve işaretini sorar; kısmi bir içe aktarımın bıraktığı alan
    adının işareti yoktur ve sıradan bir satır olarak çizilir.
- **Şema ya da sürüm geçişi.** Veritabanı şeması ve kalıcı durum yok. Agent'ın
  RPC'si adla aktarılan alanlar kazanır: `CpmoveMailAccount.HasPassword`,
  `CpmoveInspectRequest.IncludeMailHashes`, `IssueLetsEncryptResponse.Failure`
  ve `FailureDetail`, ve üç `ServiceActionResult.Stage` değeri. Arşiv çağrıları
  Panel ile Agent'ın aynı derleme olmasını zaten şart koşar. Yeni alanları
  olmayan bir Agent ile karşılaşan Panel, bir özet geldiyse posta kutusunu
  parolalı gösterir, certbot hatasını eskisi gibi yanıtlar ve kendisine
  gönderilmeyen bir aşama için seçecek cümlesi olmaz. Güncellemeden önce
  yazılmış bir `request_identities` satırı, süresi dolana dek sakladığı yanıtı
  eski biçimiyle yineler.
- **Kurtarma davranışı.** Hiçbir şey kendiliğinden yeniden denenmez. Kısmi bir
  içe aktarım alan adını ve aktarılanları yerinde bırakır; sahip eksik
  parçaları elle ekler ya da alan adını kaldırıp arşivi yeniden içe aktarır;
  var olan bir alan adına içe aktarım reddedilir. Başarısız bir sertifika
  isteği hiçbir şey eklememiştir: certbot'un ondan bıraktığı, yanıttan önce
  kaldırılır ve sitenin sahip olduğu sertifika hizmet vermeyi sürdürür.
  Başarısız diye bildirilen bir yeniden yüklemeyi Panel yinelemez ve
  PostgreSQL'e ne yaptığını öğrenmek için sinyal gönderilmez.
- **Kanıt.** Yalnız bileşen testleri; gerçek sistemde yeniden koşu bekliyor.
  Agent: `cpmove_set2_linux_test.go` (tar'ın yazdığı biçimde bir arşiv, her
  ret, özetlerin yalnızca uygulamaya verilmesi),
  `service_action_verify_test.go` ve `mail_service_verify_test.go` (her
  PostgreSQL okuması, durmuş bir hizmet, ana sürece bakılarak değerlendirilen
  Durdur), `certbot_failure_test.go`. Panel: `set2_corrections_test.go` (hiçbir
  yanıt, saklanan yanıt ya da günlük satırı özet biçimli bir değer taşımaz;
  kısmi yanıt; sertifika yanıtı; gönderilen parola yansıtılmaz ve yanıtı
  yinelenir; motora sürümü sorulur), `server_setup_busy_rule_test.go`,
  `service_action_outcome_test.go`. Hizmetler: `php_layout_test.go`. Ekranlar:
  `web/tests/set2-corrections.test.mjs` ve yerel döngü taklidine karşı gerçek
  bir Chrome (`web/tools/browser-inspect`, `importpreview`, `importresult`,
  `reloadwording`, `certfailure` senaryoları; masaüstü ve telefon, İngilizce ve
  Türkçe, açık ve koyu). Gerçek bir cPanel arşivi, bir sertifika otoritesi ya
  da bir Arch sunucusu kullanılmadı.
- **Açık.**
  - Buradaki hiçbir düzeltme gerçek hizmetlerde ölçülmedi. Gerçek sistemdeki
    yeniden koşu şunları göstermelidir: önizleme ve saklanan her yanıt özetsiz,
    posta kutusu parolasıyla içe aktarılmış; dizin üyeli bir arşiv tümüyle içe
    aktarılmış ve başarısız bir dosya adımı `200` / `partial` ile yanıtlanmış;
    PostgreSQL kanca dizisi `reload_reread`, durmuş bir Postfix ve Dovecot
    `409` / `not_running`, `main.cf` reddedilirken Postfix'i Durdur `200` /
    `stopped` ile yanıtlanmış; Arch'ta bir PHP sitesi oluşturulmuş, sunulmuş ve
    silinmiş, bir içe aktarım tamamlanmış; bir certbot hatası `502
    CERTIFICATE_ISSUE_FAILED` ile yanıtlanmış; kurulum `access_dns` adımında
    beklerken hiç `server_setup_busy` yok; gönderilen veritabanı parolası
    yansıtılmamış ve yinelemesi satırdan yanıtlanmış; üç platformda da
    sunucunun MariaDB sürümü.
  - Arch'ta paketlenmiş birimin sıkılaştırması altında bir PHP sayfasının
    çalışıp çalışmadığı ve bir sitenin soketinin orada `/run/php-fpm` altında
    durup duramayacağı yalnızca o koşuyla saptanır.
  - Gerçek cPanel arşivleri (iç içe `homedir.tar` olarak ev dizini, askıya
    alınmış posta kutuları, büyük siteler) içe aktarılmadı.

### Son gerçek sistem turunun düzeltmeleri (ilke 1-4 ve 6, 2026-10-12)

D-025 ilke 1 (sahibin yerel yapılandırması algılanır, değiştirilmez), 2
(bilinmeyen; yok, boş ya da başarı değildir), 3 (güvensiz yazma kendi sınırında
durdurulur), 4 (bir değişiklik ön görüntüsünü okur, doğrular ve sınanmış bir
tersine sahiptir) ve 6 (ekran yetkili durumu çizer); D-022, D-024, D-029.
Hiçbir P0 işi kapanmadı ya da ilerlemedi. Kaynak: 2026-10-09 (UTC) tarihli
`set3` koşusu; tek kullanımlık QEMU/KVM konuklarında (Debian 13, Ubuntu 24.04,
Arch; kanıt `deploy/e2e/release-recovery/evidence/set3-20261012/`). Koşu, bir
önceki kaydın düzelttiği her işi Debian 13 ve Ubuntu 24.04 üzerinde ve
yayımlanmış v0.1.0-alpha.81 sürümünden başlayan güncelleme matrisinin tümünü
geçti; Arch üzerinde bir aday kusur (P5b) ve O16-O21 gözlemlerini ölçtü.
Buradaki hiçbir şey kurulu bir sunucuda gözlenmedi. Bu kayıt onları kaynakta
düzeltir; düzeltmelerin hiçbiri gerçek hizmetlerde ölçülmedi.

- **Ölçülen.**
  - *P5b, Arch: PHP sitesi yine oluşturulamadı.* Havuz yazıldı ve PHP-FPM onu
    kabul etti; ardından nginx sanal konağı reddetti (`open()
    "/etc/nginx/snippets/fastcgi-php.conf" failed`). PHP sanal konağı
    `snippets/fastcgi-php.conf` dosyasını içeriyordu; bu dosyayı Debian ve
    Ubuntu'nun nginx paketleri (nginx-common) getirir, Arch'ınki getirmez.
    Arch, `/etc/nginx` içinde `fastcgi.conf` ve `fastcgi_params` dosyalarını
    getirir ve `snippets` dizini yoktur. Agent sanal konağı eski haline getirdi
    ve hesabı kaldırdı; Panel `500 INTERNAL`, içe aktarım `502
    IMPORT_SITE_NOT_CREATED` yanıtını verdi. O tek dosya elle
    yerleştirildiğinde (ikinci okuma, bir sahip işlemi) site oluşturuldu,
    paketin kendi birimi altında kendi hesabıyla PHP çalıştırdı, temiz silindi
    ve her içe aktarım tamamlandı.
  - *O21.* O konukta sitenin soketi `/run/php-fpm/php8.3-fpm-site2.sock` idi;
    oysa tek PHP 8.5.11'dir. Oluşturma işleyicisi Panel'in kendi diskinde
    `/etc/php/<sürüm>/fpm` okuyor, bir şey bulamayınca sabit `8.3` değerini
    alıyordu.
  - *O16.* Durmuş bir nginx'in ve durmuş PostgreSQL sarmalayıcısının yeniden
    yüklenmesi, systemd'nin satırıyla ("postgresql.service is not active,
    cannot reload.") `502` / `command` yanıtını aldı: systemd yeniden
    yüklemeyi, Agent'ın kendi okuması uygulanmadan reddetti. Yalnızca Postfix
    ve Dovecot `409` / `not_running` yanıtı alıyordu.
  - *O17.* Mutlak yolla adlandırılmış bir arşiv üyesi içe aktarımın dışında
    bırakıldı ve yanıt bundan tek söz etmeden `200` / `active` oldu. Onun için
    hiçbir şey yazılmamıştı.
  - *O19.* Reddettiği bir main.cf ile Postfix durdurulduktan sonra yanıt doğru
    bir başarıydı (ana süreç gitmişti) ve systemd birimi `failed`,
    `Result=exit-code` gösteriyordu (Debian 13'te `postfix.service`, Ubuntu
    24.04'te `postfix@-.service`). Günlük nedenini gösterir: birimin kendi
    durdurma komutu (`postfix stop`) önce main.cf dosyasını okur ve 1 ile çıkar
    ("fatal: bad numerical configuration"); systemd de süreçleri kendisi
    sonlandırır.
  - *O18.* Kusurlu bir adaydan otomatik geri dönüşten sonra güncelleme denetimi
    aynı sürümü, `previous_attempt: {phase: recovered}` ile yine sunar. İçinde
    tipli bir neden yalnızca kurtarma kaydı bir neden tutuyorsa bulunur
    (başlangıç denetimi adayı); geçişi başarısız olan adayda bulunmaz.
- **Değişen.**
  - *PHP devri sanal konakta açık yazılır*
    (`internal/services/templates/nginx/vhost.conf.tmpl`). Debian'ın
    `snippets/fastcgi-php.conf` dosyasının altı yönergesi onun yerine, onun
    sırasıyla üretilir: `fastcgi_split_path_info`, `try_files
    $fastcgi_script_name =404` koruması, `set $path_info`, `fastcgi_param
    PATH_INFO`, `fastcgi_index index.php`, `include fastcgi.conf`. İçermeden
    sonraki satırlar değişmedi. Bir sanal konak artık yalnızca nginx'in kendi
    dosyaları olan ve her paketin kurduğu `fastcgi.conf` ile `fastcgi_params`
    dosyalarını içerir. Sunucuya dosya eklenmez ve sahibin hiçbir dosyasına
    dokunulmaz. İçermeyle üretilmiş bir sitenin yeniden üretimi, içermenin
    açılmış haliyle aynı yapılandırmadır: nginx bir içermeyi, içerilen dosyanın
    metni onun yerindeymiş gibi okur.
  - *Web sunucusunun reddettiği site öyle yanıtlanır*
    (`internal/services/nginx_generator.go`, `cmd/agent/site_rpc.go`,
    `internal/services/site_orchestrator.go`,
    `cmd/panel/domain_web_server_refused.go`). Kendi durumuyla çıkan `nginx -t`
    tiplidir (`NginxConfigRefusedError`); tersi sonuna kadar uygulanmış bir
    sanal konak değişikliği de öyledir (`VhostRestoredError`: dosya ve bağlantı
    eski halindedir, nginx önceki yapılandırmayı kabul etmiş ve yeniden
    yüklenmiştir). Agent yalnızca ikisi birden geçerliyse, nginx'in ilk
    `[emerg]` satırıyla `WebServerRefusedConfig` yanıtını verir. Panel `502
    SITE_WEB_SERVER_REFUSED` yanıtını verir; `reason`, sitenin Agent üzerindeki
    silinmesinin (düzenleyicinin telafisi; yalnızca sanal konak, havuz, hesap
    ve site dizini gittiğinde başarı yanıtlar) doğrulanıp doğrulanmadığını
    söyler. nginx'in satırı yalnızca yöneticiye gösterilir.
  - *Yeni bir sitenin PHP sürümü, sunucunun çalıştırdığı bir sürümdür*
    (`cmd/panel/domain_handlers.go`, `domain_php_handlers.go`,
    `internal/services/service_scanner.go`). Oluşturma işleyicisi Agent'ın
    bildirdiği en yeni sürümü alır (tek ve sürümsüz PHP-FPM'li bir sunucuda
    programın kendi yanıtı) ve adı verilen ama sunucunun çalıştırmadığı bir
    sürümü hiçbir şey oluşturulmadan reddeder (`409
    PHP_VERSION_NOT_INSTALLED`). Sürüm değişikliği, Debian'ın yolunu kurmak
    yerine Agent'ın havuzu yazdığı soketi kaydeder
    (`services.PHPFPMSocketPath`). Liste, sitesi olmayan bir alan adı için PHP
    sürümü yanıtlamaz (`8.3` yanıtlıyordu). PHP-FPM için listelenen
    yapılandırma dosyaları kurulu düzenin dosyalarıdır; sürüm varsayılmaz.
  - *Uygulama birimi, sunucunun web sunucusu hesabıyla çalışır*
    (`cmd/agent/app_rpc.go`). Panel `www-data` ister; bu hesabın olmadığı yerde
    birim, ürünün geri kalanının okuduğu sırayla `nginx` ya da `http` ile
    yazılır.
  - *Çalışmayan her şeyin yeniden yüklenmesi `not_running` olur*
    (`cmd/agent/service_action_verify.go`). Hiçbir şey gönderilmeden önce
    okunur: bir sarmalayıcı, yeniden yüklemesinin ulaştığı her birim `inactive`
    ya da `failed` ise; başka her birim, yüklüyse ve kendisi `inactive` ya da
    `failed` ise. Arada bir durum, yüklü olmayan bir birim ve okunamayan bir
    durum, hizmet yöneticisinin kendi yanıtını korur.
  - *Birimi `failed` işaretli bırakan Durdur bunu söyler ve işareti bırakır*
    (`cmd/agent/service_action_verify.go`,
    `cmd/panel/service_action_outcome.go`). Karar: Agent `systemctl
    reset-failed` çalıştırmaz. İşaret, systemd'nin birimin durdurma komutunun
    ne yaptığına dair kendi kaydıdır ve sahibin o sunucudaki kendi `systemctl
    stop postfix` komutunun bıraktığı kayıtla aynıdır; yani Panel kendi yerel
    durumunu eklemez. İşareti silmek, yapılandırmanın reddedildiğini ve
    hizmetin bu haliyle başlatılamayacağını gösteren tek yerel belirtiyi
    `systemctl --failed` çıktısından ve izlemeden kaldırır, ayrıca birimin
    başlatma sınırı sayaçlarını sıfırlardı; bir Durdur'dan bu istenmedi.
    Agent'ın gönderebileceği hiçbir şey işareti önlemez: systemd, birimi
    durdurmanın her yolunda birimin durdurma komutunu çalıştırır. Birim
    durdurmadan önce ve doğrulanmış bir durdurmadan sonra okunur; önce `failed`
    olmayan ve sonra `failed` olan birim, başarının içinde (`note`),
    systemd'nin sonucuyla ve Postfix için kendi denetiminin şu an yazdığı
    satırla bildirilir.
  - *İçe aktarımın dosya adımının dışarıda bıraktıkları sayılır ve
    adlandırılır* (`cmd/agent/cpmove_left_out.go`, `cpmove_extract_linux.go`,
    `cmd/panel/import_handlers.go`). Her üye şunlardan tam birinde biter: içe
    aktarıldı; adımın tümü eskisi gibi reddedildi, artık üyeyi ve ne olduğunu
    adlandırarak (sembolik bağ, katı bağ, aygıt düğümü, adlandırılmış boru,
    `..`, ters eğik çizgi ya da NUL içeren ad, boyut ya da sayı sınırını aşan
    içerik); adı yüzünden reddedilip dışarıda bırakıldı (mutlak yol), bu da
    `member:<ad>` adımı olarak, en çok 20 tane ve ardından bir sayıyla
    listelenir ve içe aktarımı `partial` yapar; ya da `homedir/public_html`
    dışındadır, bu da arşivde bulunduğu klasöre göre sayılır ve dosya adımının
    kendi satırında söylenir. Tek eksiği reddedilen üyeler olan bir içe aktarım
    `domain_status: active` ile `partial` olur: seçilen her parça yerindedir ve
    aynı arşivin aynı girdileri yine reddedilirdi.
  - *Güncelleme kartı Başlat'tan önce daha önce ne olduğunu söyler*
    (`web/src/components/PanelUpdateCard.tsx`). Burada denenmiş ve geri
    döndürülmüş bir sürümün kendi başlığı vardır; sunucunun şu an neyi
    çalıştırdığını, kaydedilen nedeni ya da neden kaydedilmediğini ve yeniden
    başlatmanın ne yaptığını söyler. Sürüm gizlenmez ve Başlat kapatılmaz.
  - *H42* (`deploy/e2e/release-recovery/build-upd1-artifacts.sh`): başarısız
    olan ya da reddedilen bir dist derlemesi, ardından önceki bir derlemenin
    aynı adla bıraktığı arşivle devam edilmek yerine derleyiciyi durdurur.
- **Debian düzenine dair aranan diğer varsayımlar.**
  - Burada düzeltilenler: snippet dosyası; sabit `8.3`; sürüm değişikliğinin
    soket yolu; uygulama biriminin hesabı olarak `www-data`; yapılandırma
    taramasının PHP-FPM dosya listesi.
  - Zaten sunucudan okunanlar ve ikinci Arch okumasında çalıştığı görülenler:
    sanal konak dizinleri (`sites-available`, `sites-enabled`; web sunucusunun
    kurulum adımı bunları Arch'ın `nginx.conf` dosyasına ekler), web sunucusu
    hesabı, PHP-FPM'in havuz dizini, birimi ve soket dizini, `/var/log/nginx`.
  - Düzeltilmeyenler: tek birimli bir sunucuda PHP eklenti dizinleri hâlâ
    Debian'ınkilerdir; MariaDB'nin ayar dosyası
    `/etc/mysql/mariadb.conf.d/50-server.cnf` yoludur;
    `DetectInstalledPHPVersion` hâlâ yalnızca sürümlü ağaçları okur (web
    postası kurulumu onu yalnızca Debian'da var olan paket adları için
    kullanır); statik oluşturulmuş bir site PHP'yi barındırma türü
    değişikliğiyle alır ve bu Arch üzerinde denenmedi.
- **API değişiklikleri (sürüm notları için).**
  - `POST /api/v1/domains/create`: nginx siteyi reddettiğinde `500 INTERNAL`
    yerine, `reason` `removed` ya da `cleanup_unconfirmed`, `vars` ve yönetici
    için `details` ile `502 SITE_WEB_SERVER_REFUSED`; adı verilen ama sunucunun
    çalıştırmadığı bir PHP sürümü için `409 PHP_VERSION_NOT_INSTALLED`.
  - `POST /api/v1/import/cpanel/apply`: bu neden için `502
    IMPORT_SITE_NOT_CREATED` yerine `502 SITE_WEB_SERVER_REFUSED`
    (`import_removed`, `import_cleanup_unconfirmed`); `member:<ad>` ve
    `members:<n>` adımları; yalnızca böyle girdiler eksikse `domain_status:
    active` ile `status: partial`; dosya adımının `detail` alanı daha uzundur.
  - `POST /api/v1/service/action`: durmuş her birimin yeniden yüklenmesi için
    `409` / `not_running` (`502` / `command` idi); başarılı bir Durdur `note`
    taşıyabilir.
  - `GET /api/v1/domains`: sitesi olmayan bir alan adı için `php_version`
    boştur.
- **Değişmeyen ve nedeni.**
  - Paketin `/etc/nginx/snippets/fastcgi-php.conf` dosyasını düzenlemiş bir
    sahip: bir sitenin sanal konağı, bir sonraki yeniden üretiminden sonra o
    dosyayı artık okumaz. Dosya yerinde bırakılır ve paketteki halinden farklı
    olduğunu hiçbir şey algılamaz.
  - Barındırma türü, sertifika ya da site ayarı değişikliği sırasında nginx'in
    aynı reddi hâlâ önceki hatasını yanıtlar; yeni yanıtı yalnızca site
    oluşturma ve içe aktarım taşır.
  - Site klasörünün altındaki bir `..` bileşeni, bağ ya da aygıt hâlâ dosya
    adımının tümünü reddeder; yalnızca mutlak bir ad tek başına dışarıda
    bırakılır.
  - O18: denetim sürümü yine sunar ve sürüm taban dosyası geri dönüşten sonra
    adayın sıra numarasında kalır. Güncellemenin kendi satırını ("offline panel
    database migration failed ...") geri dönüşten sonraki sonuç bildirimi
    gösterir; Başlat'tan önceki kart tipli nedeni ya da neden kaydedilmediğini
    gösterir.
  - O20 (yayımlanmış alpha.81'in Arch üzerindeki `web_mail` planı) bu kaynağın
    değil, başlangıç sürümünün koşum sınırıdır.
- **Şema ya da sürüm geçişi.**
  - Veritabanı şeması ve kalıcı durum yok. Agent'ın RPC'si adıyla aktarılan
    alanlar kazanır: `CreateSiteResponse.ErrorDetail` ve
    `web_server_refused_config` hata kodu; `ServiceActionResult.Notice`,
    `NoticeUnit`, `NoticeResult`, `NoticeDetail`;
    `CpmoveExtractResponse.Refused`, `RefusedCount`, `OutsideCount`,
    `OutsideGroups`. Bunlar olmayan bir Agent ile karşılaşan Panel eskisi gibi
    yanıtlar. (Dördüncü gerçek sistem koşusuna göre 2026-10-09'da düzeltildi;
    bu cümlenin önceki hali, diskteki sanal konak dosyalarının bir
    güncellemeyle yeniden yazılmadığını söylüyordu. Yazılıyor: Debian 13 ve
    Ubuntu 24.04'te ölçüldü, güncellenen Panel kendi açılışında barındırılan
    siteleri yeniden üretiyor — günlük satırı "certificate startup reconcile:
    restored 2 hosted vhosts with one nginx validation and reload" — bu yüzden
    v0.1.0-alpha.81'in oluşturduğu bir site, sahibin hiçbir işlemi olmadan,
    snippet içermeyen yeni metni almıştı; on istek güncellemeden önce, sonra
    ve daha sonraki bir kayıttan sonra aynı yanıtlandı. Önceki sürümlerin Panel
    açılışı da aynı üretimi yapar; sahibin üretilmiş bir sanal konak dosyasında
    kendi yaptığı düzenlemenin o açılışta neyle karşılaştığı ölçülmedi.)
    Sonraki bir üretim (sertifika, ayar, barındırma değişikliği) aynı
    yapılandırmadır. Bir sürümle zaten kaydedilmiş siteler ve soketler onu
    korur.
- **Kurtarma davranışı.**
  - Hiçbir şey kendiliğinden yeniden denemez. nginx'in reddettiği site,
    Agent'ın kendi tersi ve Panel'in telafisiyle yeniden kaldırılır; bu
    doğrulanmadığında alan adı satırı, Alan Adları sayfasından silinebilsin
    diye tutulur. Durmuş bir birimin yeniden yüklenmesi hiçbir şey göndermez.
    Bir Durdur'un ardından hiçbir zaman `reset-failed` gelmez. Reddedilen
    üyeleri olan bir içe aktarım, içe aktardığı her şeyi korur ve alan adını
    bitmiş diye işaretler.
- **Kanıt.**
  - Yalnızca bileşen testleri; Arch üzerindeki gerçek sistem denetimi bekliyor.
    Services: `nginx_php_handoff_test.go` (üretilen PHP konumu, yönerge
    yönerge, içermenin yerine Debian'ın dosyası konmuş eski konumdur; dosyanın
    metni set3 koşusunun kaydettiği SHA-256 ile sabitlenmiştir; hiçbir proje
    türünün sanal konağı `snippets/` altında bir dosya adlandırmaz ve nginx'in
    iki dosyasından başkasını içermez), `set3_corrections_test.go`. Agent:
    `set3_corrections_test.go`, `cpmove_set3_linux_test.go`. Panel:
    `set3_corrections_test.go`. Ekranlar:
    `web/tests/set3-corrections.test.mjs`, `panel-update-card-mounted.test.mjs`
    ve yerel taklit sunucuya karşı gerçek bir Chrome
    (`web/tools/browser-inspect`, `siterefused`, `importentries`, `stopnote`,
    `updaterolledback` senaryoları; masaüstü ve telefon, İngilizce ve Türkçe,
    açık ve koyu).
  - Debian 13'ün kendi nginx'iyle yerel bir denetim (`nginx` ve `nginx-common`
    1.26.3-3+deb13u7; geliştirme konuğunun özel bir dizinine indirilip açıldı,
    kurulmadı; yalnızca yerel döngü adresi): paketin
    `snippets/fastcgi-php.conf` dosyası sabitlenen SHA-256 değerine sahiptir
    (`a9dd98bf...411f2`); `nginx -t`, önceki kaynağın ürettiği sanal konağı
    snippet bulunan bir düzende kabul eder ve onsuz, Arch'ta ölçülen satırla
    reddeder; `nginx -t`, bu kaynağın ürettiği sanal konağı `snippets` dizini
    olmayan bir düzende kabul eder; ve 17 istek için (bir betik, bir sorgu
    dizgisi, `PATH_INFO`, eksik bir betik, ön denetleyici, statik bir dosya,
    noktalı bir dosya, ACME konumu) durum kodu ve her FastCGI parametresi,
    sırasıyla, ikisinde de aynıdır. Denetlenmeyen: Ubuntu'nun paketi, Arch'ın
    nginx'i, PHP-FPM'in kendisi.
- **Açık.**
  - Gerçek sistem denetimi Arch üzerinde şunları göstermelidir: stok bir
    sunucuda oluşturulan PHP sitesi, sitenin hesabıyla çalışan bir PHP sayfası,
    silinen site, tamamlanan içe aktarım; kurulu PHP'nin sürümünü taşıyan soket
    ve kayıtlı sürüm. Sanal konak şablonu değiştiği için Debian 13 ve Ubuntu
    24.04 üzerinde: `/etc/nginx/snippets/fastcgi-php.conf` dosyasının
    sabitlenen SHA-256 değerine sahip olduğu; oluşturulan PHP sitesi, çalışan
    PHP sayfası, `PATH_INFO` ve eksik bir betiğin eskisi gibi yanıtlandığı;
    yayımlanmış alpha.81'in oluşturduğu bir sitenin bu kaynakla yeniden
    üretildiği, `nginx -t` komutunun geçtiği ve sayfanın hâlâ sunulduğu.
  - Ayrıca ölçülecekler: reddedilen sitenin, ondan hiçbir şey kalmadan `502
    SITE_WEB_SERVER_REFUSED` yanıtını alması; durmuş nginx, MariaDB ve
    PostgreSQL sarmalayıcısının yeniden yüklenmesinin `409` yanıtını alması;
    reddedilen main.cf ile Postfix'in durdurulmasının not ile `200` yanıtını
    alması ve birimin hâlâ `failed` olması; mutlak üyenin listelenmesi ve alan
    adının `active` olması.
  - Gerçek cPanel arşivleri içe aktarılmadı; site klasörü dışındaki girdilerin
    sayımı yalnızca deneme arşivlerinde görüldü.

### set4 gerçek sistem ölçümünden sonraki düzeltmeler (ilke 2, 3 ve 6, 2026-10-09)

D-025 ilke 2 (bilinmeyen; yok, boş ya da başarı değildir), 3 (güvensiz işlem
kendi sınırında durdurulur) ve 6 (ekran yetkili durumu çizer); D-022, D-024.
Hiçbir P0 işi kapanmadı ya da ilerlemedi. Kaynak: tek kullanımlık QEMU/KVM
konuklarında 2026-10-09 (UTC) tarihli `set4` koşusu (kanıt
`deploy/e2e/release-recovery/evidence/set4-20261009/`); bir ürün hatası (Ubuntu
24.04 üzerinde 10. işi) ve iki yanlış ifade (5. ve 6. gözlemleri) buldu. Ayrıca
aynı günün `set4b` ölçümü (kanıt
`deploy/e2e/release-recovery/evidence/set4b-20261009/`); önce o Durdur
sırasında Agent'ın ne okuduğunu, sonra düzeltmeyi ölçtü. Buradaki hiçbir şey
kurulu bir sunucuda gözlenmedi. 2026-10-09 takvim tarihidir; üstteki kayıtların
2026-10-10 ile 2026-10-12 arasındaki tarihleri tur etiketleridir.

- **Ölçülen.**
  - *10. iş, Ubuntu 24.04: Durdur, Postfix durmadan yanıtlandı ve birim,
    systemd onu hâlâ durdururken okundu.* Ürünün set4'ün ölçtüğü haliyle kurulu
    olduğu bir konukta, `postfix check` denetiminin reddettiği bir main.cf ile
    Panel üzerinden yapılan beş Durdur'un beşi de `note` olmadan `200
    {"applied":"stopped","outcome":"verified","success":true}` yanıtını verdi;
    `postfix@-.service` her seferinde `failed` (`Result=exit-code`) olarak
    bitti. Agent üzerindeki `strace` (beşin ikisi) onun ne okuduğunu gösterir.
    Durdurmadan önce iki birim de `LoadState=loaded`, `ActiveState=active`,
    `Result=success` yanıtını verdi; yani örnek birim "failed değil" diye
    sayıldı. `systemctl stop postfix` komutundan sonra `postconf -h
    queue_directory` 0 ile çıktı; hata akışına "/usr/sbin/postconf: warning:
    /etc/postfix/main.cf: #comment after other text is not allowed: # raised
    for the campa..." satırını, ardından çıktısına `/var/spool/postfix` yazdı.
    Agent iki akışı tek arabellek olarak okur ve arabelleğin tümünü dizin
    saydı: uyarı satırı, bir satır sonu ve `/var/spool/postfix/pid/master.pid`
    parçalarından oluşan bir yolu açtı, çekirdek "böyle bir dosya yok" dedi ve
    bu "burada hiç ana süreç başlamadı" diye okundu. Ana sürece bir kez bakıldı
    ve durdurma komutu döndükten 29 ile 82 ms sonra gitmiş sayıldı. Agent
    ardından iki birimi birer kez okudu: `postfix.service` `inactive`,
    `postfix@-.service` `ActiveState=deactivating`, `Result=success`. Failed
    değil; dolayısıyla not yok.
  - *Anlar, tek bir saat üzerinde.* Agent'ın başlattığı programların çekirdek
    izi ve systemd'nin kendi durum zaman damgaları (`strace` olmadan üç
    Durdur): `systemctl stop postfix`, `postfix@-.service` `active` durumundan
    çıktıktan 1 ile 3 ms sonra döndü; Agent'ın o birimi okuması, birim `active`
    durumundan çıktıktan 82 ile 102 ms sonra başladı; ana süreç 1008 ile 1057
    ms sonra bitti ve birim, ana süreç bittikten 2 ile 4 ms sonra `failed`
    oldu. Yani Agent birimi, Postfix durmadan yaklaşık 0,9 saniye önce okudu
    ve durdurmayı doğrulanmış saydı. (Kanıtın giriş denetiminden sonra
    düzeltildi, 2026-10-09: bu cümlenin önceki hali yanıtın o anda
    "verildiğini" söylüyordu. HTTP yanıtının kendisi 1,9 ile 3,3 saniye sürdü;
    yani çağırana Postfix durduktan sonra ulaştı. Erken olan, yanıtın
    dayandığı okumaydı.) Aynı
    konukta sahibin kendi `systemctl stop postfix` komutu, 10 ms'de bir
    örneklenerek: komut 24 ms sonra döndü; birim, durdurma komutu (`postmulti
    -i - -p stop`; main.cf'i reddeder ve Postfix'in kendi bir saniyelik
    beklemesinden sonra 1 ile çıkar) komutun gönderilmesinden 1028 ms sonra
    bitene dek `deactivating (stop)`, `Result=success` gösterdi; ana süreç 3 ms
    sonra bitti ve birim ondan 3 ms sonra `failed (failed)`, `Result=exit-code`
    oldu.
  - *set4 kaydının çıkarımı ve onun yerine ölçülen.* set4'ün README dosyası
    günlüğün zaman damgalarını "birim, systemd onu failed olarak işaretlemeden
    önce bir kez okundu (işaret, ana süreç bittikten 4 ms sonra gelir)" diye
    okumuş ve bunun bir çıkarım olduğunu söylemişti. Tek okuma doğrudur; neden
    ise 4 ms'lik bir aralık değildir. Birim işaretten yaklaşık 0,9 saniye önce
    okundu, çünkü ana süreç ilk bakışta gitmiş sayılmıştı.
  - *Debian 13.* Aynı Durdur set4'te notu iki kez verdi. Orada
    `postfix.service` hizmeti kendisi çalıştırır ve `systemctl stop postfix` o
    birimin bütün durdurulması bittikten sonra döner; bu yüzden tek okuma
    `failed` gördü. Ana süreç aramasının postconf yanıtını orada da yanlış
    okuyup okumadığı düzeltmeden önce ölçülmedi; kod ve uyarı aynıdır.
  - *set4'ün 5. gözlemi.* Otomatik geri dönüşten sonra güncelleme denetimi tek
    bir zaman taşır: `previous_attempt.finished_at`. Kart onu "{time} tarihinde
    başlatıldı" diyen bir cümleye koyuyordu. İkisinin de bilindiği hücrede
    sahibin başlatması 12:06:13Z, `finished_at` ise 12:07:43Z idi.
  - *set4'ün 6. gözlemi.* Dış DNS kipindeki bir sunucuda `do_dns: false` ile
    yapılan içe aktarım üç platformda da `imported: [domain, files, dns, ...]`
    yanıtını verdi: `dns` adımı "external DNS ownership preserved; ..." ile
    `ok` bitmişti ve her `ok` adım içe aktarılmış diye listeleniyordu.
- **Değişen.**
  - *Kuyruk dizini, postconf yanıtının tek bir satırıdır*
    (`cmd/agent/mail_service_verify.go`, `postfixQueueDirectory`,
    `postconfOnePath`). postconf'un başlatıldığı adla, ardından `: ` ve
    `warning`, `error`, `fatal` ya da `panic` ile başlayan satır postconf'un
    kendi iletisidir ve dışarıda bırakılır; geriye tam olarak bir satır kalmalı
    ve o satır temiz bir mutlak yol olmalıdır. Başka her şey (satır yok, iki
    satır, göreli yol) bir dizin değildir ve hiçbir şey ileri sürülmez. Ana
    süreci okuyan iki işlev de bunu kullanır (`postfixMaster`,
    `postfixMasterProcess`).
  - *"master.pid yok", ancak dizini varsa bir şey söyler*
    (`postfixMasterProcess`). Eksik dosya eskiden her yol için "bu kuyruk
    diziniyle hiç ana süreç başlamadı" demekti. Artık yalnızca
    `<queue_directory>/pid` var olan bir dizinse bunu söyler; değilse ana
    sürece bakılamamıştır ve reddedilen bir main.cf ile Durdur, süreç
    aranamadığında zaten olduğu gibi, bilinmeyen sonuçtur.
  - *Birim, durulduğunda okunur* (`cmd/agent/service_action_verify.go`,
    `noteStopLeftUnitFailed`). systemd izlenen bir birimi `activating`,
    `deactivating` ya da `reloading` gösterdiği sürece birim yeniden okunur:
    bir durdurmanın bütün birimleri için toplam en çok 30 okuma, 500 ms arayla;
    o dosyadaki diğer bütün doğrulamaların kullandığı aralık ve sınır. Bu
    sırada yalnızca `systemctl show` gönderilir. `failed` olarak biten birim
    eskisi gibi bildirilir (`unit_marked_failed`); Postfix'in denetimi bir
    satır yazıyorsa o satırla birlikte.
  - *Durulmayan birim öyle söylenir*
    (`transport.ServiceActionNoticeUnitNotSettled`,
    `cmd/panel/service_action_outcome.go`, `ServiceActionNotice.tsx`). Sınır,
    birim hâlâ iki durum arasındayken dolarsa ya da birim durdurmadan önce
    okunduğu halde sonra okunamazsa başarı, `reason` değeri `unit_not_settled`
    (ve `vars.state`) ya da `unit_state_not_read` olan bir `note` taşır. Susmak
    "birime bakıldı ve temiz" diye okunurdu. Not, bir işaret olduğunu da
    olmadığını da ileri sürmez; komutu hiçbir şeyi değiştirmeyen `systemctl
    status <unit>` komutudur. Durdur'un kendisi `verified` kalır: hizmetin
    kendi sürecinin gittiği görülmüştür.
  - *Güncelleme kartının cümlesi zamanı denemenin bitişi olarak adlandırır*
    (`web/src/i18n/screens/server/en.ts`, `tr.ts`,
    `panelUpdate.previousAttempt.recovered`). Yalnızca metin; kart ve cümleye
    verdiği değer değişmedi.
  - *Hiçbir şey içe aktarmayan adım ne içe aktarılmıştır ne de başarısızdır*
    (`cmd/panel/import_handlers.go`, `web/src/components/ImportPage.tsx`).
    Böyle bir adım `ok: true` kalır ve `state` taşır (`left_to_owner`,
    `not_chosen`, `none_in_archive`, `none_imported`); yanıt onu `left_out`
    altında listeler. Arşivin kayıtları içe aktarılmadığında her DNS kipinde
    `dns` için, hiçbiri aktarılmadığında `mail` ve `forwarders` için, arşivin
    site klasörü boş olduğunda `files` için geçerlidir. `ok`, onunla birlikte
    `status` ve `IMPORT_PARTIAL` eskisi gibi belirlenir: içe aktarımı yalnızca
    başarısız olan bir adım kısmi yapar.
- **API değişiklikleri (sürüm notları için).**
  - `POST /api/v1/service/action`: Postfix'in durdurulması, ana süreci
    bittiğinde yanıtlanır (Ubuntu 24.04 üzerinde reddedilen bir main.cf ile
    eskisinden yaklaşık bir saniye sonra). Başarılı bir Durdur, `reason` değeri
    `unit_not_settled` ya da `unit_state_not_read` olan ve `vars` içinde
    `pending_unit`, `command`, `state` taşıyan bir `note` taşıyabilir; bir
    birim iki durum arasındayken Durdur yaklaşık 15 saniyeye kadar daha uzun
    sürebilir.
  - `POST /api/v1/import/cpanel/apply`: `steps[].state` (isteğe bağlı) ve
    `left_out` listesi yenidir; `imported`, adımı `state` taşıyan bir parçayı
    artık adlandırmaz. `status`, `code`, `not_imported` ve her `detail`
    değişmedi.
  - `GET /api/v1/panel/update/check`: değişmedi.
- **Değişmeyen ve nedeni.**
  - İki akışı birden tutabilen bir arabellekten postconf değeri okuyan diğer
    yerler (`cmd/agent/mail_tls_rpc.go` `snapshotMailTLSState`,
    `cmd/agent/mail_tls_sync_commit.go`, `cmd/agent/mail_stack_rpc.go`
    `postconfExpandedContext`): bu düzeltme yapılırken kaynakta görüldü,
    ölçülmedi, burada değiştirilmedi. Çalıştırıcılarının iki akışı karıştırıp
    karıştırmadığı saptanmadı.
  - Başka bir sarmalayıcının arkasındaki örnek birimler
    (`postgresql@<version>-<cluster>`), onları zaten durulana dek okuyan
    `verifyWrapperAction` ile değerlendirilir; notun okuduğu birimler arasında
    değildirler.
  - Geri döndürülmeden başarısız olan ya da hiçbir şeyi değiştirmeden duran bir
    denemenin cümleleri aynı zamanla "{time} tarihinde denendi" der ve olduğu
    gibi kalır.
  - İçe aktarım sayfasında dışarıda bırakılan parçaların bir listesi yoktur ve
    bir adımın `detail` satırı sunucunun İngilizcesi olarak kalır.
- **Şema ya da sürüm geçişi.**
  - Veritabanı şeması ve kalıcı durum yok. `ServiceActionResult.Notice`, adıyla
    aktarılan bir değer daha kazanır; onu bilmeyen bir Panel bu değer için not
    vermez; bu, daha önce verdiği yanıttır. `steps[].state` ve `left_out`
    eklemelidir; `state` alanını bilmeyen bir sayfa böyle bir adımı eskisi gibi
    içe aktarılmış diye listeler.
- **Kurtarma davranışı.**
  - Hiçbir şey kendiliğinden yeniden denemez. Bir birim için bekleme sınırlıdır
    ve birime hiçbir şey göndermez; bir Durdur'un ardından hiçbir zaman
    `reset-failed` gelmez. Ana süreci aranamayan ve yapılandırmasını Postfix'in
    reddettiği bir Durdur bilinmeyen sonuç olarak kalır ve yinelenmez.
- **Kanıt.**
  - Bileşen testleri. Agent: `set4_corrections_test.go` (postconf'un yazdığı
    baytlar, `strace` kaydındaki haliyle, dizini verir; ana süreci durdurmadan
    1009 ms sonrasına dek yaşayan ve birimi 1013 ms'ye dek `deactivating` olan
    bir sunucuda ölçülen sıra: Durdur ana süreç bittikten sonra, notla
    yanıtlanır; daha geç durulan bir birim, temiz biten bir birim, sınır içinde
    hiç durulmayan bir birim (`unit_not_settled` notu, 29 okuma, durdurmadan
    sonra okumadan başka hiçbir şey), okunamayan bir birim; tek bir yol olmayan
    postconf yanıtı bilinmeyen sonuç olarak kalır; Debian düzeni notu
    beklemeden ilk okumada verir). Panel: `set4_corrections_test.go` (iki not,
    içe aktarımın üç listesi, işleyicinin adımları),
    `set2_corrections_test.go`, `set3_corrections_test.go`. Ekranlar:
    `web/tests/set4-corrections.test.mjs`, `set3-corrections.test.mjs` ve yerel
    taklit sunucuya karşı gerçek bir Chrome (`web/tools/browser-inspect`;
    `stopnote`, `updaterolledback`, `importentries`, `importleftout`
    senaryoları; masaüstü ve telefon, İngilizce ve Türkçe).
  - Gerçek sistem, düzeltmeden önce: `set4b-20261009/diagnostic/` (yukarıdaki
    kayıt; `run-a` koşusu ilk Durdur'dan önce sürücünün bir kusurunda durdu ve
    yalnızca ondan önceki okumaları tutar).
  - Gerçek sistem, düzeltmeden sonra: `set4b-20261009/remeasure/`; aday
    (çalışma ağacının düzeltmeleri, tek kullanımlık bir kopyanın tek commit'i
    olarak; set4'ün kendi adayını derlediği gibi derlendi) temiz kuruldu.
    Ubuntu 24.04: dört Durdur'un dördü notla (`unit_marked_failed_config`,
    `failed_unit` `postfix@-.service`, `result` `exit-code`) `200` yanıtını
    verdi; birim sonrasında hâlâ `failed` idi ve `reset-failed` gönderilmedi;
    main.cf geri yüklendikten sonra Başlat çalıştı. Üçünün çekirdek izi, ana
    sürece daha önce bir kez bakılırken üç kez bakıldığını, sonuncusunun ana
    süreç bittikten sonra olduğunu (birim `active` durumundan çıktıktan 1013
    ile 1025 ms sonra) ve birimlerin okunmasının birim `failed` olduktan 145
    ile 513 ms sonra başladığını gösterir. Debian 13: dört Durdur'un dördü,
    set4'te olduğu gibi `postfix.service` için notla `200` yanıtını verdi;
    `systemctl stop postfix` orada 1066 ile 1083 ms sürdü ve ardından ana
    sürece bir kez bakıldı. İkisinde de `do_dns: false` ile yapılan içe aktarım
    `imported: [domain, files, mail, forwarders, database:...]`, `left_out:
    [dns]`, `status: active` yanıtını verdi. Windows ana makinesi Ubuntu
    hücresi sırasında, aday kurulmadan önce 43 dakika uyudu; bunun neyi
    etkileyip neyi etkilemediğini kanıt README dosyası söyler. Gerçek sistemde
    ölçülmeyenler: iki yeni not, diğer üç içe aktarım durumu, güncelleme kartı,
    herhangi bir ekran, Arch.
- **Açık.**
  - Düzeltmeden önce ana süreç araması Debian 13 üzerinde ölçülmedi; postconf'u
    uyarı vermeye iten ama `postfix check` denetiminin kabul ettiği bir main.cf
    ile (örneğin kullanılmayan bir parametre) hiçbir Durdur ölçülmedi: eski
    arama orada da, geride `failed` bir birim kalmadan, Durdur'u erken
    yanıtlardı.
  - Yukarıda adı geçen diğer postconf değeri okumaları, postconf'u uyarı
    vermeye iten bir main.cf ile ölçülmeli ve uyarıyı değere katıyorlarsa
    düzeltilmelidir.
  - Hiçbir konuk bir birimi beklemenin tamamı boyunca iki durum arasında
    tutmadı; iki yeni notun gerçek sistem kaydı yoktur.

### postconf'tan okunan değer tek bir satırdır: Postfix'in kendi uyarısı asla değer sayılmaz, okunamayan bir ayar da değişikliği başlamadan durdurur (ilke 2 ve 4, 2026-10-09)

D-025 ilke 2 (bilinmeyen; yok, boş ya da başarı değildir) ve 4 (bir değişiklik
ön görüntüsünü okur ve sınanmış bir tersine sahiptir); D-022, D-024. Yol,
güvenli posta sertifikası yoludur: anlık görüntüsü ve geri almasıyla posta TLS
değişikliği (P0.4 alanı: birbirine uyan anlık görüntü ve geri yükleme
üreticileri) ve yerel yenileme yolunda da bir posta sertifikası yayımının
önünde duran geri okuma (P0.5 alanı). Hiçbir P0 işi kapanmadı ya da ilerlemedi.
Kaynak: bu okumaları kaynakta görülmüş ve ölçülmemiş diye adlandıran bir önceki
kayıt ve gerçek postconf'un bir gerçek sistem okuması (kanıt
`deploy/e2e/release-recovery/evidence/set4c-20261009/`). Buradaki hiçbir şey
kurulu bir sunucuda gözlenmedi. Kusur yayımlanmış alpha.81'de de vardır.
2026-10-09 takvim tarihidir.

- **`1f182a483` kaynağında doğrulanan.**
  - Agent'ın her posta komutu, iki çıktı akışı tek arabellekte toplanarak
    çalıştırılır (`cmd/agent/mail_command.go`: `runMailTLSCommand`,
    `runMailTLSMutationCommand`, `CombinedOutput`).
  - *Anlık görüntü.* `snapshotMailTLSState` (`cmd/agent/mail_tls_rpc.go`) dokuz
    Postfix ayarını `postconf -h <ad>` ile okuyor ve her birinin kırpılmış
    arabelleğini değer olarak tutuyordu. İki posta TLS giriş noktası
    tarafından, `reconcileMailTLSHost` başında, ilk değişiklikten önce
    çağrılır. Bundan sonraki herhangi bir hatada `rollback` dosyaları geri
    yüklüyor, ardından her ayar için `postconf -e <ad>=<tutulan metin>`
    çalıştırıyordu.
  - *Geri okuma.* `verifyMailTLSConfiguration`
    (`cmd/agent/mail_tls_sync_commit.go`) aynı ayarları aynı biçimde okuyor ve
    kırpılmış arabelleği kabul edilmiş değerle eşitlik için karşılaştırıyordu.
    Bir posta TLS değişikliğinden sonra ve bir posta sertifikası yayımlanmadan
    önce, yerel yenileme yolunda da çalışır. Arabellekteki bir uyarı bu yüzden
    farklı bir ayarı eşleştiremezdi; eşleşen bir ayarı farklı gösterirdi.
  - *Genişletilmiş okuma.* `postconfExpandedContext`
    (`cmd/agent/mail_stack_rpc.go`) yalnızca posta kurulumunun alias veritabanı
    onarımını besler; o da metni virgüllerden ve ilk iki noktadan böler ve
    dosyayı arar.
- **Ölçülen** (gerçek postconf, `postconf -c <özel dizin>`, her okumada çıkış
  durumu 0; `reading/`, `reading-2/`).
  - Başka bir metinden sonra yorum taşıyan satır: önce uyarı, sonra değer
    yazılır. Kullanılmayan parametre: önce değer, sonra uyarı. Ayarlanmamış bir
    ayar: boş bir satır, sonra uyarı. Yoluyla başlatıldığında ileti
    `/usr/sbin/postconf: warning: ` ile, adıyla başlatıldığında `postconf:
    warning: ` ile başlar. `postconf -d mail_version` iki satırın hiçbiriyle
    uyarı yazmadı.
  - Eski anlık görüntünün tuttuğu metin, geri almanın kendi komutuna özel bir
    main.cf üzerinde verildi. Ayarlanmış bir ayar (iki satır): postconf "fatal:
    -e, -X, or -# accepts no multi-line input" ile 1 döndürür ve main.cf
    değişmez; yani o ayar geri yüklenmezdi. Ayarlanmamış bir ayar, main.cf'te
    kullanılmayan bir parametre varken: tutulan metin yalnızca uyarı satırıdır,
    postconf 0 döndürür ve main.cf'e `tls_server_sni_maps = /usr/sbin/postconf:
    warning: ...: unused parameter: campaign_note=raised for the campaign`
    satırı eklenir. Demek ki "geri alma uyarıyı main.cf'e yazar" ifadesi
    ayarlanmamış bir ayar için doğrulandı, ayarlanmış bir ayar için çürütüldü.
  - Ölçülmeyenler: böyle bir main.cf ile bir posta TLS değişikliğinin, bir geri
    almanın ya da bir sertifika yayımının kendisi (sertifika gerektirir); bu
    ayarlar için Ubuntu 24.04'ün Postfix 3.8.6 sürümü (`queue_directory` için
    uyarısı set4b'dedir); Postfix'in yazılan satırla ne yaptığı.
- **Bu değişiklikten önce bundan ne çıkıyordu** (kaynak ve okumalar birlikte;
  hiçbiri çalıştırılmadı).
  - main.cf'te `postfix check` denetiminin kabul ettiği kullanılmayan bir
    parametre varken: bir posta TLS değişikliği ayarlarını uyguluyor, sonra
    doğrulanamıyordu (her geri okuma farklı çıkıyordu) ve değişmiş ama
    doğrulanmamış olarak bitiyordu; bir posta sertifikası yayımı her seferinde
    "current Postfix/Dovecot TLS settings could not be verified" ile
    duraklatılıyordu; yarı yolda başarısız olan bir değişiklik de, ayarlanmamış
    her ayarın değeri uyarı satırı olan bir main.cf'e geri dönüyordu.
- **Değişen.**
  - *postconf'tan okunan değer için tek kural* (`cmd/agent/postconf_value.go`,
    `postconfOneValue`). postconf'un kendi iletisi olan satır (başlatıldığı ad,
    `: `, ardından `warning`, `error`, `fatal` ya da `panic`) yanıtın parçası
    değildir. Geriye, satır sonuyla biten tam olarak bir satır kalmalıdır; o
    satır değerdir ve boş olabilir. Başka her şey bilinmeyendir. Bir önceki
    kaydın kuyruk dizini de artık aynı işlevi izler.
  - *Anlık görüntü değerleri alır, aksi halde reddeder*
    (`snapshotPostfixTLSSettings`). Okunamayan bir ayar işlemi orada
    `postconfUnreadError` ile bitirir: hiçbir şey değiştirilmemiştir, sonuç
    "dokunulmadı"dır ve neden ayarın, okumanın ve sahibin çalıştıracağı iki
    komutun adını verir.
  - *Geri yükleme yalnızca değer yazar* (`restorePostfixTLSSettings`). Satır
    sonu ya da postconf iletisi taşıyan metin `postconf -e` komutuna verilmez;
    ayar geri yüklenmedi diye bildirilir.
  - *Geri okuma değeri karşılaştırır* (`verifyMailTLSConfiguration`). Tek bir
    değer olmayan okuma "doğrulanmadı"dır; ne eşleşmedir ne de fark.
  - *Genişletilmiş okuma değeri ya da bir hata döndürür*
    (`postconfExpandedContext`).
  - *Akışlar yine tek arabellek olarak okunur.* Üç çalıştırıcı ve test
    ikizleri, her posta komutu için tek bir arabellek döndüren aynı imzayı
    paylaşır; akışları ayrı okumak bu ek yerini bütün çağıranlar için
    değiştirirdi. Kural bunun yerine okumanın yapıldığı yerdedir; etkilenen
    testlerin ikizleri de artık postconf gibi yanıt verir (her değer için bir
    satır, ayarlanmamış bir ayar için boş bir satır).
- **postconf ya da doveconf çıktısını okuyan diğer yerler.**
  - Burada düzeltilenler: yukarıdaki üçü ve `postfixQueueDirectory`.
  - Etkilenmeyenler, yalnızca standart çıktı (`exec.Command(...).Output()`):
    `postconfValue`, `postconfExpanded` (`mail_stack_rpc.go`), posta sağlık
    okuması (`mail_health_rpc.go`), posta politikası okuması
    (`mail_policy_rpc.go`; zaten bir değer satırı ister), `doveconf -h
    mail_plugins` (`mail_rpc.go`).
  - Etkilenmeyenler, yalnızca çıkış durumu kullanılır, çıktı ise ancak bir
    hatanın metni olur: her `doveconf -n` (`dovecot_dialect.go`,
    `mail_service_verify.go`, `mail_stack_rpc.go`, `mail_submission_rpc.go`,
    `mail_tls_rpc.go`, `main.go`), `postfix check`, `postfix status` ve
    `postconf -e`, `-M`, `-P` yazmaları.
  - İki akışı birden okuyan, değiştirilmeyenler:
    `internal/services/version_detector.go` içindeki `postconf -d mail_version`
    (hizmet için gösterilen sürüm; ölçüldü: `-d` ile iki satır için uyarı
    yazılmaz; başka bir iletiyle sürüm bilinmiyor diye gösterilirdi, ondan
    hiçbir şey yazılmaz) ve `dovecot --version` (`dovecotIs24WithRunner`: ilk
    alan bir sürüm olmalıdır, yoksa lehçe bilinmeyendir ve işlem durur;
    Dovecot'un orada hata akışına yazıp yazamayacağı ölçülmedi).
  - `cmd/agent` ya da `internal/` içinde hiçbir yer `postconf -n` ya da
    `postconf -M` çıktısını ayrıştırmaz.
- **API değişiklikleri (sürüm notları için).** Biçimde yok. main.cf'i
  postconf'u uyarı vermeye iten bir sunucuda posta TLS değişikliği ve posta
  sertifikası yayımı artık başka her sunucudaki gibi çalışır. Okunamayan bir
  ayar için yeni bir neden metni vardır (işlem yönlendirmesi, aynı tarih).
- **Şema ya da sürüm geçişi.** Yok: veritabanı şeması yok, kalıcı durum yok,
  RPC alanı yok. Anlık görüntü tek bir işlem boyunca bellekte yaşar.
- **Kurtarma davranışı.** Önce: postconf'tan bir uyarı varken geri alma,
  ayarlanmamış her ayarın değeri olarak uyarı satırını yazıyor ve ayarlanmış
  hiçbir ayarı geri yükleyemiyordu; bunu "rollback incomplete" diye
  bildiriyordu (sonuç "belirsiz"; defteri tutar). Sonra: anlık görüntü
  değerleri tutar, dolayısıyla aynı geri alma onları geri yükler; okunamayan
  bir ayar işlemi ilk değişiklikten önce durdurur; geri yükleme değer olarak
  okunmamış bir metni asla yazmaz. Önceki gibi hiçbir şey kendiliğinden yeniden
  denemez.
- **Kanıt.**
  - Yalnızca bileşen testleri, ölçülen baytlarla
    (`cmd/agent/set4c_postconf_value_test.go`): kural, ölçülen her biçimde ve
    tek bir değer olmayan biçimlerde; anlık görüntü, uyarı önce, sonra ya da
    boş bir satırdan sonra geldiğinde değerleri tutar; işlem, okumadan başka
    hiçbir şey gönderilmeden anlık görüntüde durur; geri yükleme dört değerin
    ikisini yazar ve asla bir uyarı satırı yazmaz; geri okuma, bir uyarının
    ardındaki kabul edilmiş ayarları doğrular, uyarı kabul edilmiş değeri
    taşısa da farklı bir ayarı reddeder ve tek bir değer olmayan okuma için
    "doğrulanmadı" der; genişletilmiş okuma; ve bir postconf bulunan yerde özel
    bir yapılandırma diziniyle gerçek postconf'a karşı kural (geliştirme
    konuğunda çalıştı, Postfix 3.10.13).
  - Gerçek sistem: `set4c-20261009/` altındaki iki okuma. Bunlar Agent'ın
    değil, postconf'un okumalarıdır.
- **Açık.**
  - main.cf'i postconf'u uyarı vermeye iten bir konukta, ilk değişikliğinden
    sonra başarısız olan bir posta TLS değişikliği ve bir posta sertifikası
    yayımı: geri almanın her ayarı geri yüklediği ve yayımın geçtiği ölçülmedi.
  - Bu ayarlar için Postfix 3.8.6 (Ubuntu 24.04) ve Arch'ın Postfix'i.

### v0.1.0-alpha.82'nin yayımlanması, yedinci gerçek sistem kaydı ve gerçek sunucularda gözlenen başlık (P0.2 alanı; ilke 2 ve 6; D-030; 2026-10-10)

D-025 ilke 2 (bilinmeyen; yok, boş ya da başarı değildir) ve ilke 6 (ekran
doğrulananı söyler); D-024; D-030. **Hiçbir P0 işi kapanmaz ya da ilerlemez.**
P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi bir yayımı ve
bir ölçümü kaydeder; kod, şema ya da kurtarma davranışını değiştirmez.
2026-10-10 saat tarihidir.

- **Yayımlama.** v0.1.0-alpha.82'yi 10 Ekim 2026'da sahip yayımladı: #205
  numaralı çekme isteği `main`'e `2a0af8866` olarak birleştirildi (squash),
  bu commit üzerinde `v0.1.0-alpha.82` açıklamalı etiketi, etiketin CI
  koşusunda 22 işin 22'si başarılı ve tam altı dosya (genel arşiv ve sağlama
  toplamı, linux/amd64 arşivi ve sağlama toplamı, imzalı manifest v2 ve imza;
  platform arşivi SHA-256
  `a37671064f2ea0b08fd5e0e25c14218bb8b005067855bf9c13af2fc653ffe4bc`,
  65.894.979 bayt, sıra 82), portalı sahip `deploy/publish-download-portal.ps1`
  ile yayımladı. Birleştirme, etiket, CI koşusu ile dosya boyutları ve
  özetleri bu girdi için depo barındırıcısından okundu; altı dosyanın yerel
  doğrulaması, portal derlemesi ve provası, portal işlemi (`committed`, 26
  istekli bir tur) ve genel sitenin okunması sahip ile sürümü hazırlayan kişi
  tarafından bildirilmiştir ve burada bir dosyada kayıtlı değildir. [Sürüm
  notlarının](RELEASE-NOTES-v0.1.0-alpha.82.tr.md) "Yayımlama kaydı" bölümü
  bunları sıralar. Hiçbir asistan kurulu bir paneli güncellemedi ya da ona
  dokunmadı.
- **Kurulu paneller (sahip bildirdi).** Sahip kurulu iki sunucuyu (biri
  Ubuntu 24.04, biri Debian 13) 10 Ekim 2026'da panelin kendi güncelleme
  ekranından güncelledi; ikisi de v0.1.0-alpha.82'yi bildiriyor. Bu sahibin
  denemesidir, buradaki hiçbir iş için kabul kanıtı değildir.
- **D-030'un gerçek sunucularda gözlenmesi.** Kurulu her Panel'in
  `Strict-Transport-Security` başlığı güncellemeden önce ve sonra dışarıdan
  okundu: önce `max-age=31536000; includeSubDomains`, sonra
  `max-age=31536000`. Tarayıcıda okunmadı. Altıncı koşuya (laboratuvar
  konukları) iki kurulu sunucudaki gözlemi ekler; bir işi kapatmaz.
- **Yedinci gerçek sistem kaydı**
  (`deploy/e2e/release-recovery/evidence/set7-20261010/`; bu yazılırken
  commit edilmemişti ve kabul denetimi bitmemişti; hükümler kaydın kendi
  hükümleridir): yayımlanmış kodda geçici Debian 13 konuklarına karşı gerçek bir
  Chrome. (1) alpha.82 arayüzü, güncelleme karttan başlatıldı: GEÇTİ, Ayarlar
  sayfası 24 sn'lik kesintinin yaklaşık 8–10 sn'si boyunca bekletme katmanının
  altında bağlı ve etkisiz kaldı, kaldığı yerden devam etti. (2) alpha.81
  arayüzü: sayfanın yerini yaklaşık 78 sn boyunca tam ekran lisans sayfası aldı;
  sahibin önceki güncellemedeki ekranı yeniden üretildi. (3) sekme 631 sn
  gizli: GEÇTİ, gizliyken istek yok, dönüşte tek sessiz okuma. (4) Panel
  yeniden başlarken gizli: GEÇTİ, yeniden başlatmanın 0,5 sn'den kısa sürmesi,
  yani yoklama aralıklarından kısa olması sınırıyla. (5) `/setup`, `/` ve
  `/settings?section=updates` yollarının soğuk tam sayfa yüklemesi: **üçünde de
  BAŞARISIZ**; `RecoveryAccess`'in (mandal listesindeki dönüştürülmemiş bir
  kapı) tam sayfa "Panel erişimi denetleniyor" ekranı, hiçbir oturum okuması
  yanıtlanmadan boyandı; hızlı bağlantıda yaklaşık 80–100 ms, 2 Mbit/sn ve
  300 ms'ye kısılmış bağlantıda yaklaşık 1,7 sn. "Sessiz süre (1,5 sn) geçene
  ya da bir okuma erişimi doğrulamadan yanıtlayana kadar hiçbir şey çizilmez"
  kuralını bu kapı karşılamıyor. Ölçülmeyenler: Ubuntu, başlıklı tarayıcı,
  telefon görünümü, Türkçe, HTTP önbelleği açık yükleme, kurulu herhangi bir
  sunucu.
- **Açık sunum işleri, P0.2 alanı (erişim kapıları ve doğru durum); hiçbiri
  v0.1.0-alpha.82'de düzeltilmedi.** Güncellemeden sonra kurulu sunuculardan
  sahibin dört gözlemi; yedinci kaydın `RecoveryAccess` bulgusu üçüncü gözlemle
  aynı kapıdır, beşinci bir iş değildir; aşağıdaki beşinci madde dönüştürülmemiş
  dosyaların süregelen listesidir:
  1. alpha.81 arayüzünden başlatılan güncellemeden sonra Panel'in yeniden
     başlaması sırasında tam ekran "License status could not be checked" sayfası
     (sahip Ubuntu sunucusunda bildirdi, Debian sunucusunda görmedi;
     laboratuvar yalnız alpha.81 arayüzüyle yeniden üretti).
  2. Debian sunucusunun güncellemeler sayfasında kart v0.1.0-alpha.82'yi kurulu
     gösterirken köşedeki bir bildirim T+02:03'te hâlâ güncellemenin
     uygulandığını ve güncellemelerin kilitli olduğunu söylüyordu:
     güncelleme bildirimi ile kart birbirini tutmuyor (sahip bildirdi). Bu,
     ilke 6'yı ve P0.2'nin uç sonuçların uyuşması kuralını ilgilendirir.
  3. `RecoveryAccess` ilk yükleme ekranı: `/setup` için sahip bildirdi, üç yol
     için yedinci kayıtta (5. hücre) ölçüldü.
  4. Kurulum sihirbazı sayfası, son adım "In progress" derken "This operation
     stopped" ve "A required check needs attention" diyor; neden kapalı
     bölümlerin altında: durdu/sürüyor çelişkisi ve D-024'ün önce neden ve
     kimin işlem yapacağı kuralı karşılanmıyor (sahip bildirdi; alpha.81'de
     de aynıydı).
  5. Sunucuyu hâlâ eski biçimde okuyan 31 arayüz kaynak dosyası, yukarıdaki
     kapılar dahil, dönüştürülmemiş kalır (mandal listesi).
  Sözcükler aynı tarihli [işlem yönlendirmesindedir](OPERATION-GUIDANCE.tr.md).
- **Şema ya da sürüm geçişi.** Yok. **Kurtarma davranışı.** Değişmedi.
- **Kanıt.** Yukarıda anılan kayıtlar; CI koşusu ve sürüm dosyaları depo
  barındırıcısından okunduğu hâliyle. Bir asistan kurulu bir sunucuda hiçbir şey
  gözlemedi.
- **Açık.** Yukarıdakilerin hepsi. Soğuk sayfa yüklemesi bu girdinin ölçülmüş
  tek başarısızlığıdır; bir bitiş ölçütü iddia edilmez.

### İlk sayfa yüklemesinde yanıtlanmamış erişim sayfası yok; bekletme katmanı okuduğu nedeni söyler (P0.2 alanı; ilke 2 ve 6; 2026-10-10)

D-025 ilke 2 (bilinmeyen; yok, başarısız ya da lisans kararı değildir) ve 6
(hazır olma, ilerleme ve erişim bağımsız kalır; ekran doğrulananı söyler);
D-024. **Hiçbir P0 işi kapanmadı ya da ilerlemedi**; P0.2 kısmi kalır ve her açık
kabul işi açık kalır. Bileşen testleri ve geri döngü taklidine karşı bir
tarayıcı koşusuyla kaynak durumu: bileşen testli ve taklit tarayıcılı; gerçek
bir sistemde ölçülmedi. Yukarıdaki girdideki açık sunum işlerinden 3. maddeyi
ve yalnız sözcükleriyle 1. maddeyi yanıtlar (sayfayı değiştiren alpha.81
arayüzü değişmedi). 2026-10-10 saat tarihidir.

- **Bulgu (yedinci gerçek sistem kaydı, hücre 5).** `/setup`, `/` ve
  `/settings?section=updates` soğuk tam yüklemesinde, oturum açık ve sağlıklıyken,
  hiçbir oturum okuması yanıt vermeden tam sayfa "Panel erişimi kontrol
  ediliyor" 18 yüklemenin 18'inde çizildi. **Kaynaktaki neden**
  (`a9c95d437`'de): `web/src/components/RecoveryAccess.tsx:118` (`checking`
  nedeni için `waiting`) `:121-128`'i, yani başlık, yardım, "Kontrol ediliyor…"
  ve "CelikPanel’i yeniden yükle"yi, sessiz süre olmadan ilk çiziminden itibaren
  çiziyordu. Bir yükleme sırasında onu iki üst bileşen çizer:
  `web/src/App.tsx:510` (tembel yüklenen güncelleme sağlayıcısı gelirken
  `<Suspense fallback={<StandaloneRecovery loading />}>`; `:495-497` bu
  beklemeyi, oturum ve hazır olma doğrulandıktan sonra da, `checking`'e
  eşler) ve `App.tsx:471` (`AuthGate`, kendi oturum okuması sürerken
  `if (!shown)`). Her biri kendi oturum okumasını başlatır; kaydın gördüğü
  gibi her yükleme `auth/me` ve `panel/availability`'yi iki kez okur.
- **Bulgu (hücre 1).** Güncellemenin planlı yeniden başlatması sırasında
  bekletme katmanı "lisans sonucunu okuyamadı" dedi. **Neden:**
  `web/src/components/LicenseOnboarding.tsx:169` her başarısız erişim okuması
  için bekletmeye `cause="license"` veriyordu, `:179` tam sayfa için de aynısını
  yapıyordu; `:57`/`:63` kopan bağlantıyı, Panel'in önündeki bir şeyin reddini
  ve okunamayan lisans sonucunu aynı `failed` durumuna çeviriyordu.
- **Değişiklik.** Yeni bir kanca, `web/src/lib/quietRead.ts`
  (`QUIET_READ_MS = 1500`, `ACCESS_HOLD_QUIET_MS`'ye eşit), ilk beklemeyi sessiz
  süre geçene kadar ekrandan uzak tutar; bir başkasının açıklanmış beklemesi
  ekrandayken beklemeye başlayan bileşen onu sürdürür. `RecoveryAccess` ilk
  bekleme sırasında (`checking` ve oturumu doğrulanmış ama arayüzü yolda olan
  durum için yeni `loading`) yalnızca sayfa zeminini, sonra açıklanmış beklemeyi
  ve 30 sn sonra yeniden yüklemeyi çizer (**dokuzuncu kayıttan, 2026-10-10,
  beri: 15 sn'de "Şimdi kontrol et" ve 30 sn'de yeniden yükleme, ikisi de sayfa
  yüklemesinden sayılır; aşağıdaki o tarihli girdiye bakın**); diğer her neden
  eskisi gibi, hemen çizilir. `LicenseOnboarding` ilk erişim okuması için aynısını yapar ve her
  okumanın gösterdiği nedeni kaydeder (`AccessReadCause`: yanıt yok ya da
  Panel'den gelmeyen bir ret → `availability`; `PANEL_STARTING` → `starting`;
  lisans sonucu kullanılamayan bir yanıt ya da bir isteğin lisans reddi →
  `license`; gövdesi çözümlenemeyen bir başarı durumu da `license`tır, neden
  çözümlemeden önce ayarlanır); neden bekletmeye ve tam sayfaya verilir.
  `AccessHold`, bu tarayıcının güncelleme kaydı `active` iken yanıt vermeyen
  Panel'i (yalnız `availability` nedeni) bir güncellemenin yeniden başlatması
  olarak adlandırır (`web/src/lib/recoveryObservation.ts` içinde
  `savedUpdateUnfinished`; yalnızca sunum ipucu). **Bu girdinin ikinci
  okumasında düzeltildi (2026-10-10):** kaydın yaş sınırı yoktu; bu tarayıcının
  bitişini hiç görmediği kayıt ipucunu sonraki her kesinti için koruyordu. Artık
  güncellemeyi yalnız güncellemenin başlangıcından sonraki 30 dakika içinde anar
  (`UPDATE_CAUSE_WINDOW_MS`, kaydın `created_at` alanından okunur; başlangıç
  zamanı olmayan, daha eski ya da gelecekte görünen başlangıç genel "Panel az
  önce yanıt vermedi" cümlesini bırakır) ve sözcükler hüküm değil olasılık
  söyler: "Panel yanıt vermiyor; bir güncelleme onu yeniden başlatıyor olabilir"
  ve "Lisansın geçerli olup olmadığı Panel yanıt verene kadar bilinmiyor; bu
  konuda hiçbir karar verilmedi" (önceden: "... bir güncelleme sırasında" ve
  "Bu bir lisans sorunu değildir"; okumanın ortaya koymadığı bir lisans
  hükmünü ilan ediyordu, ilke 2'ye aykırı). Kaydın anahtarı bir kez tanımlanır
  (`UPDATE_MARKER_KEY`) ve güncelleme izleyicisi onu içe aktarır. Yükleme
  beklemesinin yarım dakika sonraki kendi cümlesi vardır
  (`recovery.waitingProlongedLoading`). `RecoveryAccess` iki adresini `readRemote` ile okur; uzak-durum
  mandalı listesinden çıkar (31'den 30 dosyaya; `valueFromFailure` 1,
  `swallowedFailure` 1, `rawRead` 2 kaldırıldı).
- **Şema ya da sürüm geçişi.** Yok: hiçbir API, kalıcı kayıt ya da erişim
  kuralı değişmedi. **Kurtarma davranışı.** Değişmedi: arayüz yüklenirken ya da
  yüklenemedikten sonra, kapalı ya da başlayan Panel için kurtarma sayfası
  okuması yanıt verir vermez çizilir; sessiz süre yalnızca hiçbir okuma yanıt
  vermemişken geçerlidir.
- **Kanıt.** `web/tests/recovery-access-runtime.test.mjs`,
  `web/tests/access-hold-runtime.test.mjs` (bileşen düzeyi; aynı tarihli işlem
  yönlendirmesi girdisine bakın). Geri döngü taklidinde tarayıcı koşusu
  (`web/tools/browser-inspect`, `coldload`, `coldslow`; kısılmış Chrome):
  yayımlanmış kod üç yolun hepsinde kapıyı yaklaşık 1,4 sn çizdi (o koşunun
  konsol çıktısı depoda tutulmaz; yedinci kayıt aynı kısıtlamada gerçek bir
  Panel'de yaklaşık 1,7 sn ölçtü); değişiklik taklitte hiçbirinde sayfadan önce
  bir cümle çizmedi. İkinci okuma: 30 dakikalık pencereyle aynı testler (eski
  ve tarihsiz kayıt, pencerenin sınırları, tek anahtar) ve taklit tarayıcı
  koşusu (`waitcopy`: 5 dakikalık ve 31 dakikalık kayıtla bekletme, yarım
  dakika sonra yükleme beklemesi; İngilizce ve Türkçe; ekran görüntülerine
  bakıldı). Bileşen testli ve taklit tarayıcılı; gerçek bir sistemde ölçülmedi.
- **Dokuzuncu gerçek sistem kaydı (2026-10-10) ve 15 sn düzeltmesi.** Kayıt
  (`deploy/e2e/release-recovery/evidence/set9-20261010/`, hücre 2; gerçek
  Chrome, konukta gerçek Panel, arayüz `7c3a05809`'dan) soğuk yüklemeyi gerçek
  bir sistemde ölçtü: geçer (sessiz zemin, ardından 1,57-1,62 sn sonra
  açıklanmış bekleme; üç yolda, EN ve TR). Her oturum okuması 35 sn
  tutulduğunda daha eski bir yol buldu: **kaynaktaki neden** (`e1d14eb83`'te)
  `web/src/auth/usePanelSession.ts:35` okumayı 15000 ms sonra kesiyor,
  `:44`/`:51` `auth_unavailable` yapıyordu; `web/src/App.tsx:471-472` (kurtarma
  yolu için `:498`) bunu `RecoveryAccess`'e bilinen olumsuz `auth` olarak
  veriyordu (başlık "Oturumunuz kontrol edilemedi", "CelikPanel’i yeniden
  yükle" hemen); her kendiliğinden yeniden okuma ise `RecoveryAccess.tsx:174-175`
  çiziyordu (`checking && !user`: `recovery.checkingHelp`). Okumanın kendi
  sınırı böylece bir bilinmeyeni bildirilmiş bir hataya çeviriyordu (ilke 2'ye
  aykırı). **Değişiklik:** kanca, erişim denetiminin herhangi bir okumasının
  yanıt verip vermediğini (`answered`, oturum açılınca sıfırlanır) ve
  yanıtlanmış bir hatanın ne dediğini kaydeder (`AccessReadFailure`:
  `network`, HTTP durum koduyla `status`, `invalid`; durum kodu korunsun diye
  `api.me` artık `ApiResponseError` fırlatır). Bir okuma yanıt verene kadar
  sınırına ulaşan okuma `unanswered`'dır ve iki üst bileşen de beklemeyi
  sürdürür (`cause` `checking`); bağlı sayfaların üzerindeki bekletme kendi
  nedenini korur. `RecoveryAccess` beklemeyi `useAccessWaitStage`
  (`web/src/lib/quietRead.ts`) aşamalarıyla çizer: 15 sn'de "Şimdi kontrol et",
  30 sn'de yarım dakika cümlesi ve yeniden yükleme; sayfanın ilk beklemesi için
  gezinme başlangıcından (aksi hâlde oturum açıldıktan sonraki ilk okumadan)
  sayılır, yeniden okuma onu asla yeniden başlatmaz; yalnız sahibin istediği
  denetim meşgul çizilir ve ikinci bir okuma başlatmak yerine süren okumaya
  katılır. Yanıtlanmış hata nedeniyle birlikte hemen gösterilir. **Şema ya da
  sürüm geçişi:** yok. **Kurtarma davranışı:** okumalar, sınırları ve
  aralıkları değişmedi. **Kanıt:** `web/tests/recovery-access-runtime.test.mjs`
  (aşamalar, yeniden okuma, yanıtlanmış hatalar),
  `web/tests/access-hold-runtime.test.mjs`; taklit tarayıcı `coldslow35` (35
  sn tutma, EN ve TR; 1,6, 15,2, 25,2 ve 31 sn ekran görüntülerine bakıldı).
  15 sn/30 sn yolu bileşen testli ve taklit tarayıcılı; gerçek bir sistemde
  yeniden ölçülmedi. **Gözlem (değiştirilmedi):** kurtarma hizmet çalışanı
  kaydın oturum açılmış tarayıcı bağlamlarında kayıtlı değildi (hücre 4c ve
  set7); bu yüzden durmuş Panel'de Chrome'un kendi hata sayfası göründü; hücre
  4a'nın oturumsuz üç yüklemesini (yeni bir bağlam) ise bir çalışan denetliyordu
  (`sw_controlled: true`). **Neden on birinci kayıtta daraltıldı (set11 hücre
  E, 2026-10-11); mekanizma çıkarımdır:** ürün değil, laboratuvar
  tarayıcısının uzun bir Windows yolundaki diskte duran Chrome profili —
  çalışanın kaydı CacheStorage'ı açamayıp başarısız oldu (`installing →
  redundant`); başka bir konukta kısa bir yoldaki profil ise onu kaydetti ve
  Panel durdurulmuşken ürünün çevrimdışı sayfasını gösterdi. Bu, kontrollü bir
  karşılaştırma değildir (farklı bir konuk ve tarayıcı süreci). Yol uzunluğunun
  mekanizma olduğu çıkarımdır; yolu adlandıran bir Chrome satırından okunmadı
  ve kayıt karakter sayısı vermez. 2026-10-11 tarihli kayıttan beri canlı
  tarayıcı araçları kısa profiller oluşturur ve 120 karakteri aşan yolu
  reddeder (`web/tools/browser-inspect/profile-dir.mjs`).
- **Önceki bir yanıttan sonra bilinmeyen, bilinmeyen olarak kalır (ilke 2; ikinci tur,
  2026-10-10; açıktı).** Önceden herhangi bir okuma yanıt verdikten sonra
  kendi 15 sn sınırına ulaşan sonraki okuma, son okunan nedenle bilinen olumsuz
  sonuç olarak çiziliyordu. **Değişiklik:** sınıra ulaşmak her zaman
  bilinmeyendir. `usePanelSession` bunu kaydeder (`limitHit`; yalnız okumanın
  kendi zamanlayıcısı onu kuşağı güncelken kestiğinde; her yanıtla ve oturum
  açmayla temizlenir); önceki bir okuma yanıt vermiş olsun olmasın
  `unanswered` onun için geçerlidir, bu yüzden iki üst bileşen de `checking`
  tutar; bekleme o okumanın başladığı andan sayılır (`beginAccessWaitAt`), bu
  yüzden "Şimdi kontrol et" hemen, yeniden yükleme 15 sn sonra sunulur,
  yeniden okumalar hiçbir şeyi yeniden başlatmaz ve bir yanıt gösteren sayfa
  sessiz süre boyunca boşaltılmaz (`afterAnswer`). Önceki yanıtlanmış bir hata
  yalnız "Bu beklemeden önce bilinen son durum: …" (`recovery.lastKnown`)
  olarak adlandırılır, asla karar olarak değil. **Şema ya da sürüm geçişi:**
  yok. **Kurtarma davranışı:** okumalar, sınırlar ve aralıklar değişmedi; bağlı
  sayfaların üzerindeki bekletme değişmedi. **Kanıt:**
  `web/tests/recovery-access-runtime.test.mjs` (bir yanıt, sonra sınır; bir
  hata, sonra sınır; sonraki yanıt hemen çizilir), taklit tarayıcı
  `a83session` (masaüstü ve telefon, EN ve TR, 4, 26,5 ve 41 sn'de örnekler,
  ekran görüntülerine bakıldı). Bileşen testli ve taklit tarayıcılı; gerçek
  sistemde ölçülmedi.
- **Açık.** 15 sn/30 sn yolunun konukta gerçek sistem yeniden ölçümü (soğuk
  yüklemenin kendisini dokuzuncu kayıt ölçtü) ve her kurulu sunucu; HTTP
  önbelleği açıkken yükleme; gerçek bir güncelleme sırasında bekletme
  katmanının sözcükleri; yükleme başına iki oturum okuması (burada
  değiştirilmedi); tarayıcının sabitleme olmadan güvendiği bir sertifikayla
  kurtarma hizmet çalışanı (oturum açılmış laboratuvar bağlamlarında neden
  kaydolmadığı kesinleşmedi, daraltıldı: laboratuvar tarayıcısının uzun
  yoldaki diskte duran profili, set11 hücre E; mekanizma çıkarımdır); mandal listesinin kalan 30 dosyası.

### Kurulum sayfasının son denetimi ve güncelleme bildirimi: durmuş çalışma sürmüyordur, kurulu hedefte süren güncelleme "doğrulanıyor"dur (P0.2 alanı; ilke 2 ve 6; D-024; 2026-10-10)

D-025 ilke 2 (bilinmeyen yok, boş ya da başarı değildir) ve 6 (ekran doğrulananı
söyler); D-024; P0.2 alanı (doğru durum: güncelleme bildirimi ile kart
uyuşur). **Hiçbir P0 işi kapanmadı ya da ilerlemedi**; bütün kabul işleri açık
kalır. Bileşen testli ve taklit tarayıcılı; gerçek bir sistemde ölçülmedi.
Yedinci kayıt girdisindeki (iki girdi yukarıda) açık sunum işlerinden 2. ve 4.
maddeyi yanıtlar; 1., 3. ve 5. maddelere bu girdi dokunmaz (hemen yukarıdaki
girdi 3. maddeyi ve 1. maddenin sözcüklerini ele alır). 2026-10-10 saat
tarihidir.

- **Nedenler, koddan okunduğu hâliyle.** 4. madde: son denetimi beklerken planı
  yeniden açılan çalışma `failed`, `server_setup_plan_revised` kodu ve
  `verification` aşamasıyla kaydedilir (`cmd/panel/server_setup_revise.go`);
  sayfa işaret tutmadığında en son çalışmayı gösterir ve onu genel cümleyle hata
  olarak çizdi, adım listesi ise bu aşamada son adımı sürüyor saydı. 2. madde:
  Agent'ın güncelleme kaydı, yeni Panel başladıktan sonra güncelleyici çıkıp son
  kanıt geçene kadar `running` kalır (`cmd/agent/system_update_worker_linux.go`);
  bildirim her `running` okumasında ve ilk okumadan önce yer tutucu olarak
  "uygulanıyor" diyordu, kart ise yanıt veren Panel'in sürümünü okuyordu. İki
  neden de sahibin sunucularında okunmadı.
- **Değişen.** Kurulum: posta kimliği denetimi ek tipli `reason` ve `vars`
  taşır (`setupMailIdentityCheck`, `server_setup_readiness.go`); sayfa yeniden
  açılan planı böyle söyler, açık denetimleri ve yardımlarını adım listesinin
  üstüne açık olarak koyar ve her adımın durumunu adlandırır (sizi bekliyor,
  gereksinimler bekleniyor, kontrol edilemedi, başarısız, durduruldu,
  başlamadı).
  Güncelleme: `GET /api/v1/panel/update/status` (ve vazgeçme yanıtı), kayıt
  `running` iken yanıt veren Panel'in sürümü ve commit'i güncellemenin hedefiyle
  aynıysa ek `phase: "verifying"` taşır (`panelUpdateStatusPhase`; arşiv özeti
  ve sıra numarası karşılaştırılmaz; vazgeçme yanıtı ikinci okumadan beri testle
  kapsanır); bildirim ve kart o zaman "kuruldu,
  doğrulanıyor", okuma başarısızsa nedeniyle "okunamadı", ilk okumadan önce
  "okunuyor" der; bitmiş kayıt bildirim bırakmaz (değişmedi). Güncelleme
  penceresindeki saat "UTC" etiketli değil, dilimiyle yerel saattir.
- **Şema ya da sürüm geçişi.** Saklanan yok: kurulum denetiminde iki ek JSON
  alanı (çalışma kaydının içinde saklanır, eski kayıtlarda yoktur ve onlar genel
  cümlelerini korur) ve güncelleme durum yanıtında bir alan (eski arayüz yok
  sayar). **Kurtarma davranışı.** Değişmedi; hiçbir şey farklı başlamaz,
  yinelenmez ya da geri alınmaz. Kurulum akışı, yönlendirmesi ve önkoşulları
  (D-021) değişmedi.
- **Kanıt.** `cmd/panel/known_state_gates_test.go` (tipli nedenler; eski ve
  hedef Panel için, her durumda aşama); WSL Debian geliştirme konuğunda
  `go test ./cmd/panel/...` başarılı, `go vet` ve `gofmt` temiz.
  `web/tests/setup-final-check-mounted.test.mjs` (yeniden açılarak durmuş, sahibi
  bekleyen, karşılanmamış önkoşul, bilinmeyen, başarısız; EN ve TR; neden
  listenin üstünde ve açık) ve `web/tests/update-tracking-mounted.test.mjs`
  (doğrulanıyor, bilinmiyor, bitti, okunuyor; saat etiketi). Geri döngü
  taklidine karşı gerçek bir Chrome, `finalcheck` ve `updatephase`
  senaryoları, masaüstü ve telefon, İngilizce ve Türkçe: ekran görüntülerine
  bakıldı.
- **Açık.** Gerçek bir sistemde ölçülmedi: ters DNS'i yanlış olan bir sunucu
  (tipli neden gerçek bir Agent'tan hiç okunmadı), sahibin kendi kurulum kaydı,
  gerçek bir güncellemenin doğrulama aralığı, kurulu bir sunucu. Telefonda köşe
  bildirimi taklitte kartın durum satırını örtüyor (değiştirilmedi). **Tipli
  nedendeki açık, ikinci okumada kodda kapandı (2026-10-10):** Agent'ta
  başarısız bir ters DNS sorgusu ad da hata da bildirilmeden dönüyordu
  (`7c3a05809`'da `cmd/agent/mail_health_rpc.go:42-46`,
  `mail_health_dns.go:75-79`); bu yüzden sayfa, sonucun bilinmediği yerde ters
  DNS adı bulunamadı diyordu (ilke 2). Artık Agent'ın sağlık yanıtı ek olarak
  `reverse_dns_lookup` (`looked_up` ya da `failed`) ve
  `reverse_dns_lookup_error` (`timeout`, `no_resolver`, `refused`, `other`)
  taşır; NXDOMAIN başarısızlık değil yanıttır (doğrulanmış yokluk); başarısız
  sorgu denetimi `reverse_dns_unknown` nedeni (`ip`, `error`) ile `unknown`
  (`mail_identity_unavailable`) yapar ve sayfa bunu "{ip} adresinin ters DNS
  kaydı şu an sorgulanamadı; bu, kaydın ayarlı olup olmadığını göstermez.
  Gereksinimleri tekrar kontrol edin." cümlesi ve "Kontrol edilemedi" adım
  durumuyla gösterir. Sıradaki doğrulanmış sahip eylemi (kurallı ad, genel
  adres, posta adı) yine önce gelir. Posta sunucusu adı kurallı olmayan plan
  artık `mail_name_not_canonical` (`name`) nedenini taşır. Sorgu alanı
  göndermeyen eski bir Agent'ın boş PTR'si için cümle artık "bulunamadı" değil
  "doğrulanamadı" der. Eşleşen PTR'den sonra ileri sorgunun başarısızlığı aynı
  bilinmeyen olarak bildirilir; iki sorgu ayrılmaz. Şema: Agent'ın sağlık
  yanıtında ve kurulum denetiminde ek JSON alanları; saklanan hiçbir şey
  değişmez. Kanıt: `cmd/agent/mail_health_dns_test.go` (PTR ve adres için
  NXDOMAIN, REFUSED, SERVFAIL, kapalı bağlantı noktası, yanıt vermeyen
  çözümleyici, çözümleyici yok, sorgulanamayan ad),
  `cmd/panel/known_state_gates_test.go` (sorgu sonucu olan ve olmayan dört
  neden, her hata sınıfıyla bilinmeyen, kurallı olmayan ad, vazgeçme yanıtının
  aşaması), bağlanmış test ve taklit tarayıcı koşusu (`finalcheck` 90e-90g).
  Bileşen testli ve taklit tarayıcılı; gerçek bir sistemde ölçülmedi:
  çözümleyicileri yanıt vermeyen gerçek bir Agent okunmadı. Bildirimi sekmenin yüklediği arayüz
  çizer; önceki sürümdeki bir sekmeden başlatılan güncelleme `phase` alanını yok
  sayar. Yedinci kayıt girdisinin 1. ve 5. maddesi açık kalır; 3. madde hemen
  yukarıdaki girdiyle kaynakta ele alınır, ölçülmedi.

### Sahibin değiştirdiği site yapılandırma dosyası korunur ve adlandırılır; hiçbir üretim onun üzerine yazmaz (ilke 1, 2, 4 ve 6; D-031; 2026-10-10)

D-025 ilkeleri 1 (Agent sahibin değişikliğini algılar, önbellekteki tercih
edilen yapılandırmayla değiştirmez), 2 (bilinmeyen, yok ve başarısız ayrı
durumlardır; her yapıt için sürüm kuralıyla tek kalıcı kayıt), 4 (değişiklik
ön görüntüsünü okur, saklar ve aynen geri koyar; üst veri ön görüntünün
parçasıdır) ve 6 (ekran sunucunun okuduğu durumu çizer); D-022, D-024, D-029
(üç seçim korumalı rotalardır). **Hiçbir P0 işi kapanmadı ya da ilerlemedi**;
P0.4/P0.5 açık kalır. Kaynakta bileşen testleriyle uygulandı; gerçek sistem
hücreleri (denetim §9) sonra gelir. 2026-10-10 saat tarihidir.

- **Önce (ölçüldü, set8, yayımlanmış alpha.82, Debian 13 / Ubuntu 24.04 /
  Arch).** Her başlangıç, yeniden başlatma ve Genel kaydı, barındırılan her
  sanal konağı veritabanından üretip diskteki dosyanın üzerine yazıyordu:
  sahibin düzenlemeleri, değiştirmeleri ve include'ları sessizce gidiyordu;
  kaldırılan sanal konak yeniden yazılıyordu; değişmemiş dosyalar her başlangıçta
  yeniden yazılıp (yeni inode) nginx yeniden yükleniyordu; kaydetme günlüğe satır
  yazmıyordu; oluşturma metni (`server_name X;`) başlangıç metninden
  (`server_name X www.X;`) farklıydı; değişmez (immutable) bir dosya tüm
  başlangıç toplu işini bozuyor, başarısız geri alma etkin bağlantısını
  siliyordu; Panel sahibin `root:root` dosyasının üzerine `root:celikpanel 0644`
  yazıyordu.
- **Değişen.**
  - *Dosya biçimi v2.* Panel'in yazdığı her sanal konak
    `# celikpanel-render v2 sha256=<bu satırdan sonraki her baytın 64 onaltılık özeti>`
    ile başlar (`internal/services/managed_vhost.go`). "Bu hâlâ CelikPanel'in
    metni mi" sorusunun yetkilisi başlıktır: dosyayla gider, veritabanı geri
    yüklemesinden etkilenmez, okumak için Panel gerekmez.
  - *Agent'ta sınıflandırıcı:* yok; yönetilen ve değişmemiş (başlık özeti
    gövde özetine eşit ya da dondurulmuş eski bir üretime bayt bayt eşit
    başlıksız dosya); sahip düzenlemiş; yabancı (başlık yok, defterde kayıtlı
    özet var); okunamaz (bağlantı, sıradan dosya değil, izin, 4 MiB'den büyük,
    okuma hatası; asla izlenmez); kökeni bilinmiyor. Her üretimden önce,
    genel nginx değişiklik kilidi altında çalışır; yol önce lstat edilir,
    bağlantı ya da sıradan olmayan dosya asla izlenmez ve açılan dosya aynı dosya
    olmalıdır. Dondurulmuş bir üretime bayt bayt eşit başlıksız dosya
    `adopted_from` ile yönetilen ve değişmemiş bildirilir; onu gören ilk üretim
    başlıkla yeniden yazar. İlk satırı CR ile biten (CRLF yazan düzenleyici) dosya
    yine başlık sayılır; böylece o düzenleme yabancı değil, sahip düzenlemesidir.
  - *Üretim kuralı:* yönetilen ve değişmemiş dosya yalnız metin farklıysa
    değiştirilir (aynı baytlar: yazma yok, `nginx -t` yok, yeniden yükleme yok);
    yok olan dosya yalnız oluşturmada ve "yeniden oluştur"da yazılır (başlangıçta
    ve ayarlarla asla); başka her dosya korunur, Panel'in metni
    `<dosya>.celikpanel-pending` içinde tutulur. Yazma önceki dosyanın kipini,
    sahibini ve grubunu korur, geçici dosya ve tek yeniden adlandırmayla yapılır
    ve dosyanın hâlâ sınıflandırılan dosya olduğunu yeniden denetler. Başarısız
    yeniden adlandırma (değişmez dosyada EPERM) dosyaya ve etkin bağlantısına
    dokunmaz; o sitenin tipli reddidir (`write_refused`, sistem hatası adıyla,
    `EPERM`), diğer siteler yazılır, bir kez sınanır, bir kez yeniden yüklenir.
    Böyle bir dosya okunmuş ama değiştirilmemiştir: alan adının sayfası, liste
    satırı ve rozeti, diskteki dosya reddin kaydedildiği dosya olduğu sürece onu
    `unwritable` (`unreadable` değil) yanıtlar; defter göç 044'ün durum
    kümesini korur ve `unreadable` + `write_refused` saklar. Sayfa sistem
    hatasını ve değiştirmeyi şimdi neyin reddettiğini (dosyanın ya da dizininin
    değiştirilemez ya da yalnızca eklenebilir özniteliği, salt okunur dosya
    sistemi; Agent salt okunur ölçer) adlandırır, CelikPanel'in yazmak istediği
    metni gösterir ve bir okuma olan "Yeniden kontrol et"i sunar (onuncu gerçek
    sistem kaydı düzeltmesi, 2026-10-11: bileşen testli; ölçülmedi; kayıt
    sayfanın nedensiz `managed_unchanged` yanıtladığını ölçtü). "Yeniden
    kontrol et" (sayfanın okuması) reddedilmiş bir değiştirmenin satırına
    bulduğunu yazar; böylece Alan Adları satırı aynı şeyi söyler: koruma
    sürüyorsa yalnız zaman; aynı baytlarda koruma yoksa CelikPanel'in metni
    `protection_removed` nedeniyle `managed_unchanged` saklanır ve sayfa
    "CelikPanel’in metnini şimdi yaz"ı sunar (`POST …/site-config/apply`, istek
    kimliğiyle, yalnız o site için bir ayar değişikliğinin üretimi; dosyada
    sahibe ait bir şey olmadığından tarihli kopya yok; bir sonraki başlangıç ya
    da kaydedilen değişiklik de onu yazar), sahibin dosyası ne ise öyle
    saklanır; başka baytlarda dosya şimdiki hâliyle, asla yazılmaz. Sahibin
    dosyasında reddedilen bir "al": sayfa, satır ve rozet için tek sıra
    (okunamıyor > değiştirilemiyor > eksik > sahibin düzenlediği / yabancı /
    kökeni bilinmeyen > managed_unchanged; `services.SiteFileShownState`) üçünü
    de `unwritable` yapar; sayfa iki olguyu da adlandırır (`file_state`) ve üç
    seçimi korur; Agent bir koruma ölçtüğü sürece "al" hiçbir yazmadan önce
    `409 SITE_CONFIG_UNWRITABLE` ile yanıtlanır (2026-10-11 ikinci düzeltme:
    bileşen testli ve sahte tarayıcıda bakıldı; gerçek sistemde ölçülmedi;
    şema: yok, `protection_removed` bir `state_reason` değeridir). Yeni ya da
    yeniden oluşturulan dosya `root:celikpanel 0644`'tür (onuncu kayıtta
    ölçüldü). `nginx -t` reddederse ya da
    yeniden yükleme başarısız olursa o çağrıda yazılan her dosya (ve yaptığı
    bağlantı) baytı, kipi ve sahibiyle geri konur; "al"ın tarihli kopyası kalır.
    Korunan dosyanın bekleyen metni, dosya yeniden CelikPanel'in metni olunca
    silinir.
  - *Tipli yanıtlar, eklemeli:* `FileTrigger`, `RecordedSHA256`,
    `ExpectedFileSHA256`, `ExpectedRenderSHA256`; `ApplyVhostResponse.File`,
    `ApplyVhostsResponse.Items/Counts`, `CreateSiteRequest.ServerNames`,
    `CreateSiteResponse.SiteFile`, `site_config_exists` kodu ve
    `Agent.InspectSiteFile` (istek `probe_validation` koymadıkça salt okunur;
    aşağıda). Bunları göndermeyen eski bir Agent'tan gelen yanıt
    `unknown` (`agent_does_not_report`) olarak kaydedilir; asla "değişmedi"
    okunmaz.
  - *Başlangıçta site başına yalıtım:* girdisi hazırlanamayan site yalnız
    kendisinin hatasıdır; dosyası yazılmayan sitenin bekleyen sertifika
    etkinleştirmesi beklemede kalır. Başlangıç satırı yazılan, değişmeyen,
    korunan, okunamayan ya da değiştirilemeyen, eksik, başarısız ve devralınan
    dosyaları sayar; her tek site üretimi, Agent yanıtladıysa, siteyi ve sonucu
    adlandıran bir satır yazar (kaydetme yolu dahil); Agent'ın hiç yanıtlamadığı
    üretim yalnız hatayı yazar.
  - *Oluşturma = başlangıç:* orkestratör Panel'in kendi yönetilen ana makine
    adlarını `CreateSite` ile gönderir; oluşturma metni başlangıç metnine bayt
    bayt eşittir. Yeni sitenin yolunda CelikPanel'in değişmemiş metni olmayan bir
    dosya korunur ve site reddedilir (`SITE_CONFIG_EXISTS`); Panel yalnız
    kayıtları siler, o dosyayı sildirmez.
  - *Sahibin ekleme noktası:* `include /etc/nginx/celikpanel-sites.d/<alan adı>/*.conf;`
    posta adlarının yalnız doğrulama bloğu ile yalnızca HTTPS'e yönlendiren düz
    HTTP bloğu dışındaki her server bloğunda (yönlendirme sitesinin yönlendirme
    blokları taşır); dizin sanal konak yazılırken
    oluşturulur (0755), içindeki hiçbir şeye Panel yazmaz, dokunmaz, silmez (site
    silme dahil). Onuncu gerçek sistem kaydı `root:celikpanel 0750` ölçtü
    (Agent'ın `UMask=0027` ayarı); 2026-10-11'den beri kip oluşturmadan sonra
    açıkça 0755 yapılır: bu dizin, CelikPanel'in kendi ekleme dizini ve
    CelikPanel'in oluşturduğu üst dizin için (bileşen testli; ölçülmedi). Grup
    kimin okuyacağını belirlemez: nginx'in ana süreci yapılandırmasını root
    olarak okur. Zaten var olan dizin kipini korur. Silinen sitenin CelikPanel'in değişmemiş metni olmayan sanal
    konağı silinmeden önce tarihli bir kopya olarak bırakılır.
  - *CelikPanel'in kendi ekleme noktası ve korunan dosyada sertifikalar (adım
    1b, 2026-10-10; aynı gün ikinci tur).* Her server bloğu ayrıca `include
    /etc/nginx/celikpanel-managed.d/<alan adı>/*.conf;` taşır; ACME HTTP-01
    konumu sanal konağa değil oraya yazılır (`acme-http-01.conf`, aynı başlık,
    sanal konak gibi sınıflandırılır: sahibin değişikliği korunur); sanal
    konakla birlikte yazılır, siteyle birlikte kaldırılır
    (`internal/services/managed_vhost.go`, `ApplyManagedVhosts`: nginx
    reddederse sanal konaklarla birlikte geri konur). Korunan bir dosyanın
    doğrulamaya izin verip vermediği **ölçülür** (ilke 2): yalnız bir işlem
    istediğinde (`ApplyVhostRequest.ProbeValidation`: alım, yenileme, takma ad
    sertifikası yolu ve defter nedeni `certificate_validation` iken site-config
    okuması) Agent, yoksa CelikPanel'in doğrulama dosyasını yayımlar (bir
    `nginx -t` ve yeniden yükleme, retde geri konur), rastgele adlı ve
    içerikli bir yoklama dosyasını `<doğrulama kökü>/.well-known/acme-challenge/`
    içine yazar (istek başına sunulur, yeniden yükleme gerekmez),
    80 numaralı bağlantı noktasındaki nginx'e onu her doğrulama adını Host
    vererek, korunan dosyanın o adı taşıyan 80 bloklarının dinlediği adreslerde
    sorar (joker adres ya da böyle bir bloğun taşımadığı ad için 127.0.0.1;
    2026-10-11'den beri, `managed_vhost_listen.go`; yönlendirme yalnız aynı ada
    izlenir) ve kaldırır
    (`internal/services/managed_vhost_probe.go`). `validation`: `ready` (her ad
    içeriği sundu), `include_missing` (bir site adı sunulmadı), `names_missing`
    (yalnız doğrulama adı sunulmadı), `challenge_kept`, `challenge_failed` ya da
    `unknown` (bir ad için 80 numaralı bağlantı noktasında yanıt yok, daha önceki
    bir ad sunulmamış olsa bile; doğrulama dizini eksik; ya da yoklama dosyası
    oluşturulamadı; asla "hazır değil" değil), ilk ad ve nginx'in HTTP koduyla.
    Hazır korunan dosyada alım (`cmd/panel/domain_ssl_handlers.go`,
    `prepareCertificateValidation`) dosyaya dokunmadan sertifikayı ister; son
    üretim korunur, bu yüzden sertifika defterde etkinleşir ve CelikPanel'in
    bekleyen metninde tutulur; defter nedeni `certificate`, yenileme durumu
    `waiting_for_owner`, yanıt `200
    {"status":"waiting_for_owner","expires_at":…,"pending_reason":"certificate"}`;
    site kapatılmaz ve dosyanın sertifikası, varsa, sunulmayı sürdürür (hiç
    sertifikası olmayan site TLS'siz kalır); posta TLS'i yeni sertifikayı
    hemen izler. Hazır olmayan korunan dosya hiçbir istekten önce reddedilir:
    `409 SITE_CONFIG_OWNER_EDITED`, `reason` `certificate_validation`, `detail`
    doğrulama durumu, `vars.include`, `vars.name`, `vars.status`; defter nedeni
    `certificate_validation`. Bilinmiyorsa: `503 CERTIFICATE_VALIDATION_UNKNOWN`,
    defter nedeni yok. Yenileme (`cmd/panel/cert_renewal.go`) aynı yolları
    izler; dosyanın durdurduğu yenileme hiçbir istekten önce `failed` değil
    `waiting_for_owner` olur; yoklaması yanıt almayan yenileme hiçbir şey
    kaydetmez; yalnız zamanlama yeniden dener (`runDueCertRenewals`: 12 saatte
    bir ve başlarken, otomatik yenilemeli Let's Encrypt, 30 gün içinde
    dolacaklar; ilk alım ve hazır korunan dosyada yenilenen sertifika yeniden
    denenmez ve sayfanın zamanlama cümlesi artık bunu söyler). Sertifika
    nedenleri `state_reason` içinde durur ve dosya korundukça sonraki
    üretimlerde kalır (`RecordSiteFileResult`). `certificate` nedeni,
    CelikPanel'in metni yerine geçince ya da korunan dosya etkin sertifikayı
    gösterince biter (`observeSiteFileCertificate`) ve bu `waiting_for_owner`ı
    da bitirir. `certificate_validation` nedeni CelikPanel'in metniyle,
    yoklaması hazır olan sonraki sertifika işleminde ve yoklaması hazır olan
    site-config okumasında biter (`endCertificateValidationReason`: tek koşullu
    UPDATE, yenilemenin `waiting_for_owner` durumu bırakılır, yanıtta
    `resolved_reason`; sayfa sertifikanın yeniden istenebileceğini söyler ve
    alan adları listesini yeniden okur, böylece bildirim, rozet ve pano kaydı
    gider). Eksik ya da okunamayan dosya hâlâ neden yazmaz, bu yüzden onu geri
    koymak bir yenilemenin koyduğu `waiting_for_owner`ı bir sonraki yenileme
    tamamlanana dek bitirmez (açık). Pano bekleyen her sertifikayı başta ve gün
    sayısı ne olursa olsun, kullanılan sertifikaya göre sıralı listeler (önce
    süresi dolmuş, sonra en az günü kalan); süresi dolmuş olan "{days} gün önce
    doldu" diye yazılır. Takma ad sertifikası yolu
    (`cmd/panel/alias_certificates.go`, `issueAliasCertificateSnapshot`,
    `activateAliasCertificateVhost`) aynı iki yolu izler (korunan dosyada geri
    koyma üretimi yok; tipli ret; hazır korunan dosya sahibini bekler). SSL
    yanıtı nedeni adlandırır (`waiting_for_owner_reason`: `certificate` ya da
    `certificate_validation`) ve sekme bunu söyler; müşterinin ulaşabildiği her
    cümle (SSL sekmesi, retler) işi yapanı sunucu yöneticisi olarak adlandırır,
    Yapılandırma dosyası sayfası yalnız yöneticiler için kalır. Sertifika
    kademesi (`web/src/lib/sslTier.ts`) `invalid`, `untrusted` ve `expired`ı
    `waitingForOwner`dan önce koyar; o da denetlenemeyen bir güvenden önce
    gelir. Bileşen testli ve taklit tarayıcılı; yoklama gerçek bir nginx'e
    sormadı; gerçek sistemde ölçülmedi.
  - *Sahibin seçimleri* (`cmd/panel/site_config.go`): `GET …/site-config`
    (salt okunur; yalnız defter nedeni `certificate_validation` iken yoklamayı
    çalıştırır: doğrulama kökünde bir yoklama dosyası, CelikPanel'in doğrulama
    dosyası yoksa ya da eskiyse o dosya ve bir `nginx` denetimi ile yeniden
    yükleme; ölçülen `ready` nedeni bitirir; Agent'ın sınıflandırmasını ve
    sunucuda hesaplanan, taraf başına ≤ 4000 satır ve 64 KiB ile
    sınırlı birleşik farkı döndürür; `authorization|password|passwd|secret|token|api[_-]?key|
    private[_-]?key|cookie` ile (büyük/küçük harf fark etmez) eşleşen satır
    yönergesini korur ve değeri gizlenir, yorum satırı değiştirilir; başka kimlik
    bilgileri tanınmaz); `POST
    …/keep` (`keep_mine` dosya özetiyle kaydedilir; dosyanın baytlarına,
    başlığına bile dokunulmaz); `POST …/take` (gösterilen dosya ve metin
    özetlerine bağlı; sahibin baytı, kipi ve sahibiyle tarihli
    `.celikpanel-backup-<UTC>` kopyası, sonra Panel'in metni, `nginx -t`, yeniden
    yükleme, retle geri koyma); `POST …/recreate` (yalnız yok olan dosyada).
    Yalnız yönetici; üç POST D-029'un korumalı rotalarıdır.
- **Şema ya da sürüm geçişi.** 44. göç (`044_managed_site_files.sql`)
  `managed_site_files` tablosunu ve alan adı dizinini olağan defterle kurar; var
  olan hiçbir tablo değişmez; göç satır yazmaz, dosyaya dokunmaz. Eski Panel
  (alpha.82, şema 43) 44. girdiyi taşıyan defteri reddeder; geri alma, her göçte
  olduğu gibi güncelleme öncesi anlık görüntünün geri yüklenmesidir (aşağı göç
  yoktur). Dosya
  biçimi: sürümsüz "Generated by CelikPanel" başlığından `celikpanel-render v2`'ye;
  okuyucular: bu sürüm ikisini de okur (eski dosyayı dondurulmuş şablonlarla);
  eski sürüm başlığı hiç okumaz, dosyanın üstüne yazar (aşağıda). Sürüm kayması:
  derleme eşleşmesi (`ExpectedBuildCommit`) başka sürümden bir Agent'ın Panel'in
  üretimlerini yanıtlamasını engeller; başlangıç toplu işi reddedilir; siteye
  ait sonuç olmadan yanıtlayan ya da `Agent.InspectSiteFile` olmayan bir Agent
  `unknown` (`agent_does_not_report`) diye kaydedilir ve gösterilir. Düzenek şema 44'ü 38, 42 ve 43'ün yanına sabitler
  (`populated_database.py`: defter `55efb384c7d1…`, şema `afcb7db4bf3b…`, 67
  tablo; `guest_populated_baseline.py` 44'ü kabul eder;
  `database_exchange_rows.py` yalnız göç değişiminden sonra tablonun boş
  olmasını ister).
- **Göçün ilk durumu (D-031 öncesi dosyalar).** 44. göçün SQL'i değil (o satır
  yazmaz, dosyaya dokunmaz), başlıksız dosyayı gören ilk üretim, normalde
  güncellemeden sonraki ilk başlangıç yapar. v0.1.0-alpha.81 (`a0beb7263`)
  ve v0.1.0-alpha.82 (`2a0af8866`) şablonları dondurulmuş olarak gömülüdür
  (SHA-256 sabit). Başlıksız dosya, Panel'in şimdi gönderdiği doğrulanmış veriyle
  üretilen dört metinle bayt bayt karşılaştırılır: her sürümün
  başlangıç/kaydetme metni ve oluşturma metni (yalnız alan adı, takma ad yok,
  doğrulama adı yok, sertifika yok, yönlendirme yok; aynı proje türü, belge kökü
  ve PHP soketi). Eşit → devralınır: bu sürümün metni olarak başlıkla yeniden
  üretilir, eski baytlara eklenmiş bir başlık değildir; sahibin eklemeleri onda
  olamazdı, çünkü dosya CelikPanel'in kendi metniyle bayt bayt eşitti (onuncu
  gerçek sistem kaydında ölçüldü); `adopted_from` kaydedilir:
  `v0.1.0-alpha.8x` ya da `v0.1.0-alpha.8x (creation)`, metni eşleşen en yeni
  sürüm (ikisi de eşleşirse alpha.82; ölçüldü), defterde kalıcı;
  değilse → kökeni bilinmiyor, asla yazılmaz.
  Girdilere göre "eşitleme" bilerek yapılmaz: sertifika yolu, takma adları, PHP
  sürümü ya da doğrulama adları eski sürümün son üretiminden sonra değişen ya da
  geçici adla oluşturulan dosya kökeni bilinmiyor olur — sahibin "CelikPanel'inkini
  al" ile çözdüğü, güvenli taraftaki yanlış pozitif; o satırları eşitlemek tam
  onlardaki sahip düzenlemesini devralabilirdi. Adım sürdürülebilirdir ve kararı
  "devral" olmayan hiçbir dosyayı yazmaz. İlk durum: başlangıç satırı "N
  devralındı, M bilinen her CelikPanel metninden farklı olduğu için bırakıldı" ve
  Alan Adları listesindeki satır.
- **Kurtarma davranışı.** Önce: Panel'in başlangıcı sahibin dosyalarını
  değiştiren sessiz bir onarımdı. Sonra: başlangıç yalnız CelikPanel'in kendi
  değişmemiş dosyalarını onarır; sahibin dosyaları kanıttır ve korunur; karar
  sahibindir; hiçbir şey kendiliğinden yeniden denenmez. **Eski bir sürüme dönüş
  korumayı kaldırır** (eski sürüm başlangıcında her sanal konağı eskisi gibi
  yazar); yeniden ileri gelindiğinde eski sürümün metni tanınıp devralınır. Sürüm
  notları bunu söylemelidir. Sonradan ölçülen: onuncu yerel kaydın dönüş
  hücresi alpha.81 başlangıcının her sanal konağı yeniden yazdığını ölçtü, on
  birinci kaydın başlangıç denetimi hücresi (set11 F) bunu yeniden ölçtü; o
  hücrenin adayı başlangıç denetimini başlamadan önce geçemez, bu yüzden o yolda
  hiçbir dosyaya hiç başlık yazılmaz. Otomatik dönüş yalnız adayın başlangıcı ya
  da başlangıç denetimi başarısız olduğunda çalışır, başarılı bir aday
  başlangıcından sonra hiçbir zaman; bu yüzden eski sürümün başlıklı bir dosyaya
  ne yaptığı yalnız elle yapılan bir sürüm düşürmede ortaya çıkar ve bu kapsam
  dışıdır (adayın başlangıcının, sanal konak uzlaştırması başlıkları yazdıktan
  sonra başarısız olup olamayacağı ölçülmedi; eski başlangıç o dosyaları da her
  sanal konak gibi yeniden yazar). Eski başlangıcın başlıklı dosyaya yaptığı
  (`2a0af8866`'daki `cmd/panel/cert_startup_reconcile.go` ve
  `NginxGenerator.ApplyVhosts` içinde okundu, `a0beb7263`'te aynı yol; koşulmadı):
  barındırılan her siteyi veritabanından üretir ve koşulsuz yazar; böylece başlık
  satırı, sahibin düzenlemesi ve `include …/celikpanel-sites.d/<alan adı>/*.conf`
  satırı dosyadan gider; sahibin `.conf` dosyaları, tarihli kopyalar, bekleyen
  dosyalar ve include dizinleri diskte kalır ama bu sürümün Paneli yeniden
  çalışana dek nginx sahibin eklemelerini okumaz (ve anlık görüntü geri
  yüklemesi defteri kaybettiyse dosyalardan yeniden kurulur). Yerel hizmetler
  Panel olmadan çalışmayı sürdürür: başlık bir nginx yorumudur, ekleme dizini
  sıradan nginx'tir. **Bu girdideki hiçbir şey gerçek sistemde ölçülmedi.**
- **Kanıt (bileşen testleri, gerçek sistem koşusu yok).** Hizmetler (14),
  Agent (6 ve derleme kapısı matrisi), Panel (7), orkestratör (2), göç (3), web
  `web/tests/site-config-mounted.test.mjs` (14), düzenek
  (`test_populated_database.py`, `test_database_exchange_rows.py`); adlar İngilizce
  sürümdedir. Tarayıcı: loopback sahte sunucuya karşı gerçek Chrome, `siteconfig`
  senaryosu, masaüstü ve telefon, İngilizce ve Türkçe, açık ve koyu; ekran
  görüntülerine bakıldı.
- **Açık / ölçülmedi.** Denetimin §9 hücrelerinin tamamı Debian 13, Ubuntu
  24.04 ve Arch'ta. İkinci adım (PHP-FPM havuzu, uygulama birimi) bu paragraf yazılırken
  uygulanmamıştı; aşağıdaki ikinci adım girdisiyle değiştirildi (2026-10-11:
  kaynakta, bileşen testli, ölçülmedi); artık havuz kaydetme ve PHP sürümü
  değişikliği sahibin değiştirdiği havuzu yeniden yazmaz.
  `nginx -t` hâlâ tüm yapılandırmayı yargılar: başka yerdeki bozuk bir sahip
  dosyası her üretim toplu işini düşürür (dosyaları geri konur), eskisi gibi.
  Panel'in kendi ACME sanal konağı, webmail ve veritabanı araçları sanal konakları
  kapsanmaz. Geçici ad (`<noktalar tireli alan adı>.celik.panel`,
  `CreateSiteRequest.UseTemporary`'den; hiçbir Panel rotası ya da ekranı onu
  ayarlamaz) Panel ana makine adlarını gönderdiğinde (`SetSiteServerNames`,
  `cmd/panel/main.go`'da hep ayarlı) artık yeni sitenin sanal konağına yazılmaz:
  Panel'in türetmesi (`managedSiteHostnames`: alan adı, üst düzey alan adında
  `www.`, takma adlar) geçici ad taşımaz; sonraki başlangıç ya da kaydetme onu
  zaten hep kaldırıyordu; oluşturma artık başlangıcın yazdığı metni yazar. Denetimin
  "benimkini koru, sonra sertifika alımı" hücresi yukarıdaki adım 1b ile
  kaynakta ele alındı (bileşen testleri `TestIssuanceOnAKeptFile…`,
  `TestRenewalOnAKeptFile…`, `TestCertificateReasonEnds…`,
  `managed_vhost_certificate_test.go` hizmet testleri, bağlı test ve sahte
  sunucuda tarayıcı); gerçek sistemde ölçülmedi: Panel'in ekleme dizini
  üzerinden gerçek certbot doğrulaması ve korunan dosyalı gerçek nginx yok. Adım
  1b'den önce korunmuş bir dosyada ekleme satırı yoktur ve sahibi bekler.
  **Adım 1b'nin ikinci turundan sonra açık kalanlar (yalnız (1) yanıtlandı):**
  (1) 2026-10-11'de yanıtlandı (set11 hücre A6, `10.0.2.15:80`'e bağlı bir
  bloğun yoklama 127.0.0.1'e sorduğu için `include_missing` olarak
  reddedildiğini ölçtü): yoklama artık korunan dosyanın her ad için 80
  bloklarının dinlediği adreslere sorar — IPv4 joker adresi 127.0.0.1'de, IPv6
  joker adresi adın hiçbir `listen`'i IPv4 joker adresi değilse `::1`'de, bu
  sunucunun açık bir adresi (arayüz adresine eşit) o adreste, hiçbir 80
  bloğunun taşımadığı ad (ya da okunamayan veya 1 MiB'den büyük korunan dosya)
  önceki gibi 127.0.0.1'de; hazır = her ad her adresinde sunuldu; yanıt veren
  adres `vars.address`'tir; bir adın `listen`'leri arasındaki bu sunucunun
  olmayan açık bir adres (`listen`'deki ana makine adı dahil) ret değil
  bilinmeyendir: alım, takma ad yolu ve yenileme hazır bir yoklamadaki gibi
  sürer (sınama yetkilinin denemesidir; reddedilen doğrulamayı türlü yanıtlayan
  yalnız SSL sekmesindeki alımdır, `CERTIFICATE_ISSUE_FAILED` neden
  `validation`, Agent certbot çıktısını öyle sınıflamışsa; takma ad yeniden alma
  yolu düz bir `409` verir, yenileme hatasını türlü neden olmadan kaydeder),
  başarılı yanıt
  `validation_probe` `not_run`, `validation_unknown_reason`
  `address_not_local`, adresi ve cümleyi taşır, Panel'in günlüğü kaydeder
  (defter sütunu yok, şema değişikliği yok); `503
  CERTIFICATE_VALIDATION_UNKNOWN` yoklamanın yerel bir nedenle yapılamadığı
  durumlarda kalır (`internal/services/managed_vhost_listen.go`,
  `cmd/panel/site_config_certificate.go`; bileşen testli; gerçek bir sistemde
  ölçülmedi); (2) site-config okumasında CelikPanel kendi doğrulama dosyasını
  yayımlarken başarısız olan `nginx -t` ya da yeniden yükleme, neden ilgisiz
  bir dosya olsa bile `challenge_failed` bildirilir; (3) eksik ya da okunamayan
  dosya neden yazmaz, bu yüzden durdurduğu yenileme bekleme durumunu ancak
  bir sonraki tamamlanan yenilemede bitirir; (4) SSL sekmesinin süre ayrıntısı
  süresi dolmuş sertifika için eksi gün yazıyordu (`ssl.days`) — 11 Ekim
  2026'da `ead69cdcc` işlemesinde giderildi (`ssl.daysAgo`, "süresi {n} gün
  önce doldu"; işlemenin test kümeleri geçti ama bu ifadeyi sabitleyen test
  yok; gerçek sistemde ölçülmedi); (5) gerçek bir
  barındırma müşterisi oturumunda çizen tarayıcı koşusu kayıtlı değildir; (6)
  hazır bir yoklama nginx'in yolu dosyanın dinlediği adreslerde sunduğunu gösterir, DNS'in ya
  da güvenlik duvarının sertifika otoritesini içeri aldığını göstermez; hiçbir
  şey gerçek bir nginx'e karşı ölçülmedi. Alan
  adları listesi satırı sahibin kararlarından hesaplanır: kökeni bilinmeyen bir
  dosyanın şimdiki "benimkini koru" kararı yokken çizilir, hepsinin kararı
  olunca kalkar; hiçbir şey olduğu gibi bırakılmadıysa çizilmez. Şema: yok
  (nedenler var olan `state_reason`'ı kullanır; `renewal_status`
  `waiting_for_owner` değerini kazanır); eklemeli Agent alanları
  `internal/transport/site_files.go` içindedir.
- **İkinci adım: PHP-FPM havuzu ve uygulama birimi (2026-10-11; bileşen
  testli ve sahte tarayıcıyla denendi; gerçek sistemde ölçülmedi).**
  Etkilenen: CelikPanel'in bir site için yazdığı iki diğer dosya için ilke 1,
  2, 4 ve 6. *Biçim:* havuz (`/etc/php/<s>/fpm/pool.d/site<N>.conf` ya da
  sunucunun tek `php-fpm.d` dizini) INI yorum başlığıyla başlar
  (`; celikpanel-render v2 sha256=<gövdenin özeti>`); birim
  (`/etc/systemd/system/celikapp-<N>.service`)
  `# celikpanel-render v2 sha256=…` ile. *Sınıflandırma noktası:* havuz
  `services.ApplyManagedSiteFile` içinde; onu `applySitePoolLocked`
  (kaydetme, alma, yeniden oluşturma, uygulama), `switchSitePoolLocked` (PHP
  sürümü değişikliği önce kaynağı sınıflandırır, hedefi yalnız orada dosya
  yoksa yazar), `CreatePool` (oluşturma) ve `DeletePoolByName` (CelikPanel'in
  değişmemiş metni olmayan dosyanın kaldırmadan önce tarihli kopyası) çağırır;
  birim `ApplyAppUnit` (`cmd/agent/app_rpc.go`, aynı işlevle) ve
  `RemoveAppUnit` (kaldırmadan önce tarihli kopya) içinde. Agent'ın eski havuz RPC'leri
  (`UpdatePHPPoolConfig`, `MigratePHPPool`) hâlâ aynı kuraldan geçer ve korunan
  dosyayı Panelin geri okuduğu belirteçli bir hatayla bildirir
  (`site_file_held kind=… state=…`); Panel artık havuz kaydetme ve PHP sürümü
  değişikliğini `Agent.ApplySitePool` ile yapar ve `Agent.MigratePHPPool`
  Panel'in çağrı politikasından çıkarıldı (genel PHP sayfasının havuz
  kaydetmesi, havuz adıyla, hâlâ `UpdatePHPPoolConfig` kullanır). *Üretim kuralı:* vhost'unki gibi (aynı
  baytlar: yazma yok, yeniden yükleme yok; korunan: metin yanında
  `<dosya>.celikpanel-pending` içinde, tipli 409; alma gösterilen özetlere
  bağlı, tarihli kopyayla; okunamayan ya da sembolik bağlantı: reddedilir);
  yazmadan sonra havuz için `php-fpm -t` ve yeniden yükleme, birim için
  `systemctl daemon-reload`; biri başarısız olursa önceki baytlar kip ve
  sahipleriyle geri konur ve hizmet yeniden yüklenir
  (`SITE_CONFIG_SERVICE_REFUSED`). Birim değişikliği uygulamayı eskisi gibi
  etkinleştirir ve yeniden başlatır; birimde alma onu yalnız çalışıyorsa
  yeniden başlatır (`try-restart`). *Sahibin genişletme yerleri:* havuzun
  yönergeleri dosyanın içinde (korunur ve adlandırılır, asla düşürülmez);
  birimin drop-in dizini `<birim>.service.d/*.conf`, hiç yazılmaz, silinmez
  (birim kaldırılınca da kalır). *Değerler:* havuzun süreç yöneticisi
  değerlerini tutan veritabanı sütunu yoktur; CelikPanel'in metni onları
  kaydetmeden, yoksa kendi bekleyen metninden (başlığı doğrulanan bekleyen
  dosya), yoksa dosyanın o anahtarlardaki değerlerinden, yoksa
  varsayılanlardan alır ve kaydetmedeki gibi sınırlar. *Benimseme:* her
  sürümün oluşturma kimliği ve taşıdığı değerlerle üretilen
  `legacyPoolFormat`'a (alpha.81/82'nin `renderPool`'u,
  `internal/services/legacy_site_file_texts.go` içinde dondurulmuş) bayt bayt
  eşit başlıksız havuz ya da aynı istek ve Agent'ın kendi `PATH`'iyle
  alpha.81 ya da alpha.82 birimine bayt bayt eşit başlıksız birim benimsenir
  (en yeni sürüm adlandırılır) ve bir sonraki yazmada bu sürümün metni olarak
  yazılır; başka her dosya bilinmeyen kökenlidir. *Şema:* yok; 44. göçün
  `kind` sütunu `php_pool` ve `app_unit` taşır (dosya yolu başına bir satır;
  PHP sürümü değişikliği yeni yol için satır başlatır). *API:* `GET
  …/site-config` vhost'un üst düzey alanlarını korur ve `files[]` (her dosya
  aynı biçimde, `kind` ve kendi `actions` ile), `overall_state` ve
  `overall_kind` ekler; POST yolları `kind` alır (varsayılan `nginx_vhost`);
  sayfanın okuması, satır başka bir şey söylüyorsa havuzun ve birimin
  gözlenen durumunu kaydeder (yalnız veritabanı, sunucuda hiçbir şey). Alan
  Adları satırı sitenin geçerli dosyaları arasında en kötü sunulan durumu
  gösterir (eşitlikte vhost önce), vhost değilse `kind` ile. *Kurtarma:*
  sahibin dosyası reddedilen her işlem boyunca hizmette kalır; alma tarihli
  kopya bırakır; siteyi silmek düzenlenmiş havuz ya da birimin kopyasını
  bırakır. *Sürüm eşleşmesi:* `Agent.InspectSitePool` ve `Agent.ApplySitePool` Panel'in
  derleme işlemine bağlıdır (`cmd/agent/build_gate_contract_test.go`) ve Panel
  eski havuz RPC'lerine asla geri dönmez; `Agent.InspectAppUnit` ve
  `Agent.ApplyAppUnit` de aynı biçimde derleme kapısından geçer (2026-10-11;
  isteğin eklemeli `ExpectedBuildCommit` alanı, derleme kapısı matrisindeki
  girdiler; başka derlemeden bir Agent “panel/agent build mismatch” yanıtlar
  ve hiçbir şey yazmaz). *HTTP:* retler `409 SITE_CONFIG_{OWNER_EDITED,MISSING,UNWRITABLE,
  EXISTS}` (`reason` tür, `detail` durum; UNWRITABLE için neden) ve
  `502 SITE_CONFIG_SERVICE_REFUSED` (`detail` `config_refused` ya da
  `reload_failed`; `restore` `confirmed` | `unconfirmed`, 2026-10-11; vhost'un
  `SITE_CONFIG_NGINX_REFUSED` yanıtında da; taşıma: eklemeli
  `SiteFileResult.Restore`, onu `services.ApplyManagedSiteFile`, PHP sürüm
  değişikliği ve vhost toplu işinin geri alması doldurur; Panel yalnız Agent
  bildirdiğinde ve hatası “rollback incomplete” demediğinde `confirmed` der,
  geri koyma bilgisi yoksa `unconfirmed`; Agent'ın satırı yalnız yöneticiye
  `details` içinde gider ve doğrulanmamış cümle sunucu yöneticisinin dosyayı
  sunucuda kontrol edeceğini söyler); bilinmeyen tür `400`, sitede olmayan tür `409
  SITE_CONFIG_NOT_APPLICABLE`; ölçülen korumada “al”, her tür için, hiçbir şey
  yazılmadan `409 SITE_CONFIG_UNWRITABLE`. Dosyalar arası en kötü durum
  vhost'un tek öncelik sırasını kullanır (`services.SiteFileWorstState`;
  eşitlikte vhost önce); Agent'ın okumadığı dosya (`unknown`, `not_read` ya da
  `agent_does_not_report`) bilinen-iyi değildir, bu yüzden `managed_unchanged`in
  üstünde sıralanır ve gözlenen her sorun onun üstündedir (2026-10-11:
  okunamıyor > değiştirilemiyor > yok > korunan > unknown > managed_unchanged;
  sayfanın `overall_state` alanı ve Alan Adları satırı, rozeti o zaman bir
  yapılandırma dosyasının okunamadığını `kind` ile söyler). *Yapılmayan:* havuz ve birim Panelin açılışında üretilmez ve
  gözlenmez, açılış satırı onları saymaz; site oluşturma havuz ya da birim
  defter satırı yazmaz (satır sayfanın ilk okumasında ya da ilk kaydetme,
  sürüm değişikliği veya birim değişikliğinde başlar); havuzun değerleri havuz dosyası ve
  bekleyen metni dışında hiçbir yerde tutulmaz; genel PHP sayfasının havuz
  kaydetmesi (havuz adıyla) tipli reddi yalnız hata belirteçleri üzerinden
  verir. *Kanıt:* services (`site_pool_file_test.go`), Agent
  (`app_unit_site_file_test.go`), Panel (`site_config_files_test.go`), takılı
  sayfa testi, browser-inspect batch10 `siteconfigfiles` (EN/TR,
  masaüstü/telefon); set10 düzeneği m, n ve o bölümlerini çevrimdışı
  testleriyle kazanır. Konukta koşulmadı. 2026-10-11 düzeltmeleri (bilinmeyen
  değişmemişin üstünde; geri koyma bilgisi; birimin derleme kapısı) bileşen
  testli ve sahte tarayıcıda denendi (services
  `TestSitePoolFailedSaveSaysWhetherTheRestoreHeld`,
  `TestNginxRefusalWhoseRestoreHeldIsConfirmed`; Panel
  `site_config_restore_test.go`; Agent derleme kapısı matrisi; web
  `api-error.test.mjs`, takılı sayfa testi; batch10 görüntüleri `100p6a`,
  `100p8`); gerçek sistemde ölçülmedi.
- **On ikinci yerel kayıttan düzeltmeler (set12, 2026-10-11).** Bulgular on
  ikinci kayıtta Debian 13, Ubuntu 24.04 ve Arch'ta ölçüldü
  (`deploy/e2e/release-recovery/evidence/set12-20261011/`); yeni kod bileşen
  testli ve gerçek bir Chrome'da geri döngü sahtesine karşı denendi; gerçek
  sistemde ölçülmedi. Etkilenen: 2, 4 ve 6. ilkeler (okunmayan dosya sağlam
  gösterilmez; geri koyma bir hizmeti düşürmemeli; CelikPanel başarısız olsa da
  sahibin hizmeti çalışır). *(1) Okunmayan dosya (U hücresi):* satır yalnız
  defter satırlarından kuruluyordu ve başarısız okuma satır yazmıyordu (sayfa
  `unknown`/`not_read` derken satır `managed_unchanged`).
  `services.RecordSiteFileUnread` artık gözlemi, `RecordSiteFileRecheck`'in
  yeniden denetimi yazdığı gibi, türün en yeni satırına yazar: durum
  `unknown`, `state_reason` `not_read` ve ":" ardından hata sınıfı
  (`timeout`, `agent_unreachable`, `agent_error`,
  `render_input_unavailable`) ya da `agent_does_not_report` (sınıf yok),
  `observed_at`; özet, yol ya da karar değişmez;
  yalnız `managed_unchanged` (`protection_removed` olmayan) ya da `unknown`
  kayıtlı satır değişir, böylece bilinen bir sorun gizlenmez; yanıt veren bir
  sonraki okuma onu değiştirir (`observeOtherSiteFile`). Sayfanın okumasından
  (`withOtherSiteFiles`, zaman aşımına uğrayan okuma isteğin bağlamını
  tükettiği için kendi 5 sn'lik bağlamıyla) ve `agent_does_not_report` için
  çağrılır; tek dosyalık seçimler (koru, al, yeniden oluştur, uygula) kayıt
  yazmaz. Başka her kayıtlı durum (sahibince düzenlenmiş, `foreign`, kaynağı
  bilinmeyen, değiştirilemez, eksik, okunamaz) korunur. Eklemeli API: `site_config.reason`, `site_config.read_error`,
  sayfadaki dosyanın `read_error` alanı. Şema: yok (44. göçün `state_reason`
  alanı serbest metin). *(2) Geri koyma (RP1 hücresi):* Agent, `php-fpm -t`'nin
  az önce reddettiği yapılandırmayla (havuz dizininde sahibe ait başka bir
  dosya) PHP-FPM'i yeniden yükledi; yanıt `confirmed` derken PHP-FPM üçünde de
  `failed` oldu. `ApplyManagedSiteFile` artık geri konan dosyayı yeniden okur,
  yazmadan önce hizmetin durumunu okur (`ManagedSiteFile.ServiceActive`,
  `systemctl is-active`, 5 sn) ve geri koymadan sonra `restoreService`
  çalıştırır: birimde önce koşulsuz `daemon-reload` çalışır; önceden
  çalışmıyorsa denetim de yeniden yükleme de yok (`not_running`);
  aksi hâlde denetim (`RestoreCheck`, varsayılan doğrulama adımı:
  `php-fpm -t`; birimde `systemd-analyze verify`, 15 sn, araç yoksa
  `ErrServiceCheckUnavailable`) ve yalnız geçen denetim
  yeniden yükler (`RestoreReload`: birimde `try-restart`); ret →
  `not_reloaded`, `config_refused_elsewhere`, denetimin satırı (araç yoksa
  `check_unavailable`, yalnız birim); başarısız yeniden yükleme ya da
  `daemon-reload` → `reload_failed`, `restore: unconfirmed`; yeniden
  okunamayan bir geri koyma → `restore: unconfirmed`, yeniden yükleme eskisi
  gibi, `service` yok. Vhost toplu
  işlemi aynısını `finishManagedRollbackFrom` içinde yapar (geri koymadan sonra
  nginx -t reddederse Service `not_reloaded` olan `VhostRestoredError`,
  yeniden yükleme yok; site oluşturmanın `WEB_SERVER_REFUSED_CONFIG` yanıtı
  yeniden yüklenmiş geri koymayla sınırlı kalır). Taşıma: eklemeli
  `SiteFileResult.Service`, `ServiceReason`, `ServiceCheck`, `ServiceActive`;
  HTTP: `SITE_CONFIG_SERVICE_REFUSED` ve `SITE_CONFIG_NGINX_REFUSED` üzerinde
  eklemeli `service`, `service_reason`, `service_active`
  (`true|false|unknown`); `vars.line` ve `details` içindeki satır yalnız
  yönetici için. Kurtarma: hizmet önceden yüklediği yapılandırmayı korur;
  yönetici adı verilen dosyayı düzeltip yeniden yükler; "confirmed" artık
  önceki baytların geri geldiği (yeniden okunarak) anlamına gelir, hizmete ne
  olduğunu `service` söyler. *(3) Birim PATH'i (gözlem, Debian a koşusu):*
  ölçülen: birimin `Environment=PATH=` satırı Node dizinini adlandırdığı hâlde
  çıplak `node` `/bin/sh -lc` altında 127 ile çıktı (`node: not found`); neden
  (`/bin/sh -l`'in `/etc/profile`'ı yeniden okuması) bir çıkarımdır, kaydın
  hiçbir dosyası profili göstermez. Bu sürümün birimi açık bir
  `Environment=PATH=` (birimin Node sürümü varsa Panel'in Node dizini,
  ardından sistem dizinleri) ve `ExecStart=/bin/sh -c '…'` yazar; alpha.82/81
  metinleri benimseme için donmuş kalır (`AppUnitParams.LegacyPathEnv`,
  `-lc`). Yeni birim gerçek bir sistemde çalışmadı. *(4) Görünür yanıt:* sayfanın yanıtı belirdiğinde görünür alana
  kayar ve `role="status"` taşır. *Yapılmadı:* PHP sürümü değiştirmenin ikinci
  adımı (kaynak sürümün havuzunu silmek) ve oradaki hatadan sonraki temizlik
  hâlâ denetimsiz yeniden yükler (ilk adımı, hedef havuzu yazmak, bu kuralı
  alır); defter satırı olmayan dosya hâlâ Alan Adları listesinde yoktur;
  başarısız olan bir geri koyma ölçülmedi. *alpha.83 adayında düzeltildi
  (bileşen testli; gerçek sistemde ölçülmedi):* `not_reloaded` cümleleri
  "Ardından CelikPanel’in metnini hâlâ istiyorsanız yeniden seçin." ile biter;
  `service_active: false` iken web, hizmetin çalışmaya devam ettiğini söyleyen
  cümle yerine `…not_reloaded.stopped` cümlesini seçer ("… şu anda çalışmıyor,
  bu yüzden yeniden yüklenmedi; yapılandırması başka bir dosya yüzünden
  reddediliyor. Denetimin adını verdiği sorunu giderin ({line}), sonra …
  kendiniz başlatın."); zaman aşımına uğrayan, başlatılamayan ya da çıktısız
  başarısız olan bir `systemd-analyze verify` `check_unavailable` olur
  ("birimin denetimi bu sunucuda çalıştırılamadı … yönetici birimi denetleyip
  uygulamayı elle yeniden başlatır"); yalnız çıktısı olan sıfırdan farklı
  çıkış ret sayılır (`appUnitVerifyOutcome`). Hâlâ açık: sunucunun kendi yedek
  cümlesi (ekran kataloğu yüklü değilken) durmuş durumu bilmez. *Kanıt:* services
  `TestSitePoolPutBackReloadsOnlyAConfigurationTheCheckAccepts`,
  `TestNginxPutBackLeavesAStoppedNginxAlone`,
  `TestNginxRefusalPutsBackEveryWrittenFileExactlyAndLeavesKeptFiles`
  (güncellendi: doğrulandı, yeniden yüklenmedi); Agent
  `TestAppUnitRestoreRestartsOnlyAVerifiedUnit`,
  `TestAppUnitPathDoesNotDependOnALoginShell`,
  `TestAppUnitVerifyOutcomeSortsRefusalFromAnUnknownResult`; Panel
  `site_config_set12_test.go`; web `site-config-mounted.test.mjs`; batch10
  görüntüleri `100p6a`, `100p8`, `100p9`. Ayrıcalıklı başlatma bekçisi iki
  yeni başlatmayı adlandırır (`internal/hostcmd/privileged_command_guard_test.go`:
  `internal/services/site_file_service.go:systemctl`, `systemctl is-active`,
  5 sn; `cmd/agent/app_rpc.go:<computed>`, `systemd-analyze verify`, 15 sn,
  salt okunur); bu sözleşme bekçinin envanterini başka yerde belgelemez.

- **On üçüncü yerel kayıttan düzeltmeler (set13, 2026-10-11).** On üçüncü
  kaydın bir gözlemi
  (`deploy/e2e/release-recovery/evidence/set13-20261011/`, Observations) ve bir
  simetri; bileşen testli; gerçek bir sistemde ölçülmedi. Etkilenen: 2. ve 4.
  ilke (Alan adları satırı sayfanın artık sunmadığı bir seçimi istememeli;
  yazımın yanıtı hizmetin durumunu adlandırır). Şema ya da sürüm geçişi yok;
  defter sütunları mevcut olanlardır. *(1) Reddedilen almadan sonra vhost
  satırı:* sahip CelikPanel'in metnini elle geri koyduktan sonra satır bir
  sonraki yazıma kadar `foreign` / `nginx_refused` kaldı.
  `services.RecordSiteFileObservation` (`inspectSiteConfig`'in yoklama okuması
  `recheckWriteRefusal`'dan sonra çağırır), satır farklıysa, `managed_unchanged`
  ya da korunan bir okumanın durumunu, nedenini, dosya özetini ve zamanını
  yazar; gövde özetini, yazılan sürümü, bekleyen metni, yedeği ya da kararı asla
  değiştirmez, reddedilen değiştirmeyi yeniden denetime bırakır,
  aynı baytlardaki `protection_removed`'ı korur ve `managed_unchanged` üzerinde ret nedenini
  bitirir. Kurtarma davranışı: yanıtlanan bir sonraki okuma uyuşmayan satırı
  düzeltir; başarısız ya da okunamayan okuma burada bir şey yazmaz (set12'nin
  okunamadı gözlemi onu kapsar). Havuz ve birim satırları
  (`observeOtherSiteFile`) aynı baytlarda ret nedeni taşıyan
  `managed_unchanged` satırın nedenini de bitirir. *(2) 200'de `service`:*
  hizmeti yeniden yükleyen bir yazım `service: reloaded` ve `service_active`
  yanıtlar (Agent ölçmediyse `true`). Kanıt: Panel
  `site_config_observe_test.go` (reddedilen alma → elle geri koyma → yine
  düzenleme, satır ve liste; karar özeti; korunan `protection_removed`; biten
  havuz `config_refused`; vhost ve havuz için 200'ün alanları). Açık: gerçek
  bir sistemde ölçülmedi; vhost'un yok, okunamıyor ve yazılamıyor okumaları
  hâlâ yalnız yazım yolları ve yeniden denetimce yazılır; yerel
  güncelleme/otomatik geri alma dayanıklılığının kabul işleri değişmedi ve
  açık.

### v0.1.0-alpha.83'ün yayımlanması (P0.2 alanı; ilke 2 ve 6; D-031; 2026-10-11)

D-025 ilke 2 (bilinmeyen; yok, boş ya da başarı değildir) ve ilke 6 (ekran
doğrulananı söyler); D-024; D-031. **Hiçbir P0 işi kapanmaz ya da ilerlemez.**
P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi bir yayımı
ve sonradan okunan ve bildirilenleri kaydeder; kod, şema ya da kurtarma
davranışını değiştirmez. 2026-10-11 yayımın saat tarihidir; kurulu sunucuların
okunması ve sahibin bildirimi 2026-10-12 tarihlidir.

- **Yayımlama.** v0.1.0-alpha.83'ü 11 Ekim 2026'da sahip yayımladı: #206
  numaralı çekme isteği `main`'e `0447558e956d4c02c7bf06b368def0924856f8fc`
  olarak squash ile birleştirildi (ağacı, çekme isteğinin son commit'i
  `304da2466`'nın ağacına eşit; o commit'teki CI çalışan 23 işin 23'ü, yayımlayan
  iş yalnız bir etiket için çalıştığından atlandı), `CELIKPANEL_RELEASE_SEQUENCE`
  depo değişkeni etiketlemeden önce 83 yapıldı, o commit'te
  `v0.1.0-alpha.83` açıklamalı etiketi oluşturuldu, etiketin 24 işlik CI koşusu
  başarıyla tamamlanıp 16:22:31 UTC'de altı dosyayla ön sürüm yayımladı
  (platform arşivi SHA-256
  `6275bebed2b581bad58d4323217ed14defb54d06c23cef5af94218da573aefe5`,
  66.132.418 bayt, sıra 83) ve indirme portalını sahip
  `deploy/publish-download-portal.ps1` ile yayımladı (durum `committed`, 26
  istekli tek genel doğrulama turu, `status: ok`). Dosyaların yerel
  doğrulaması, portal derlemesi ve provası ve sonrasında genel sitenin okunması
  sürümü hazırlayan kişinin bildirdikleridir, burada bir dosyada kayıtlı
  değildir. [Sürüm notlarının](RELEASE-NOTES-v0.1.0-alpha.83.tr.md) "Yayımlama
  kaydı" bölümü bunları sayar.
- **Kurulu paneller.** Bu girdi 11 Ekim 2026'da yazıldığında güncellenmemişti.
  Bunu her sahip panelin kendi güncelleme ekranından başlatır. 12 Ekim
  2026'da 18:36 UTC'de dışarıdan yapılan bir okuma (salt-okunur, HTTPS
  üzerinden, oturum açmadan; sahibinden başka kimse sunuculara dokunmadı,
  sürümü hazırlayan kişi güncellemeyi başlatmadı, izlemedi ve doğrulamadı)
  kurulu iki sunucunun da v0.1.0-alpha.83'ün arayüz derlemesini sunduğunu
  gösterdi: doğrulanmış arşivdeki `web/dist/index.html` ile aynı derlenmiş
  arayüz dosyaları; biri arşivdeki kopyayla bayt bayt aynı (aynı SHA-256);
  `Last-Modified` 11 Ekim 2026 19:27:52 UTC ve 19:28:17 UTC. Yani sahip
  ikisini de panelin kendi güncelleme ekranından 11 Ekim 2026'da güncelledi.
  Bu okuma, güncellemenin panel içindeki doğrulama sonucunu, Agent'ın
  sürümünü, ilk başlangıcın site yapılandırma dosyalarıyla ne yaptığını ya da
  sahibin gördüğü herhangi bir şeyi göstermez. **Sahip 12 Ekim 2026'da
  bildirdi** (iki ekran görüntüsü, İngilizce arayüz, sunucu başına bir tane;
  sahibin gözlemi, laboratuvarda hiçbir şey ölçülmedi): iki kenar çubuğu da
  `CelikPanel · v0.1.0-alpha.83 · build 0447558e956d` yazıyor ve derleme
  kimliği sözcüğün ortasından satır kırıyor; bu yüzden başka bir numara gibi
  okunabilir (görünüşle ilgili, sonraki sürüm için açık). İlk sunucu (alan adı
  yok) Pano'ya düşüyor; "System services" "Unknown" diyor ve bileşen
  durumunun eski olduğunu, Bileşenler'in yeniden taranması gerektiğini söyleyen
  cümle var; onun için ne hata ne lisans sayfası bildirildi. İkinci sunucu,
  planı güncellemeden önce yeniden açıldığı ve son denetimi hiç bitmediği için
  kurulum sayfasına, 5. adıma düşüyor. Sayfa "Setup stopped: its plan was
  reopened" diyor; bunun hata olmadığını ve kendiliğinden hiçbir şeyin
  sürmeyeceğini, hangi denetimin beklediğini (posta ana makine adı ile onun
  genel DNS ve ters DNS (PTR) kayıtları) ve sonraki eylemi (planı gözden
  geçirip yeniden başlatmak) söylüyor; son adım dışında her adım "Completed"
  diyor, son adım "Stopped", hiçbiri "In progress" demiyor. Bu, yukarıdaki
  alpha.82 girdisindeki dördüncü sahip gözleminin (durdu ve sürüyor bir arada)
  kurulu bir sunucuda çözülmüş görülmesidir; yalnız sahibin ekran görüntüsüne
  dayanır. Sürümü hazırlayan kişinin 12 Ekim 2026'da dışarıdan okuduğu: o
  sunucunun posta ana makine adı adresine çözülüyor, ama adresin ters (PTR)
  kaydı başka bir ana makine adını söylüyor; bu yüzden bekleyen denetim, sahip
  o kaydı barındırma sağlayıcısında, CelikPanel dışında değiştirene kadar
  geçmeyecek; bu sahip tarafında karşılanmamış bir önkoşuldur, Panel hatası
  değildir. **Bildirilmeyenler:** yeniden başlatma sırasında tam ekran lisans
  sayfasının görünüp görünmediği; güncelleme bildirimi ile kartın uyuşup
  uyuşmadığı; kurulum adresine doğrudan yüklemede anlık lisans sayfasının
  hâlâ görünüp görünmediği; güncellemenin panel içindeki doğrulama sonucu;
  Agent'ın sürümü; `postconf -n >/dev/null` çıktısı. İki sunucunun da alan
  adı yok; bu yüzden ilk başlangıcın site yapılandırma dosyalarını devralması
  orada devralacak bir şey bulmadı ve Alan Adları listesindeki "olduğu gibi
  bırakıldı" satırı görünemez: sahibin elle düzenlemesinin bir Panel
  başlangıcında ne ile karşılaştığı kurulu bir sunucuda görülmedi. Ayrıntılar
  [sürüm notlarında](RELEASE-NOTES-v0.1.0-alpha.83.tr.md) ("Yayımlama kaydı",
  12. ve 13. maddeler). Bu girdi hiçbir iş için kabul kanıtı değildir.
- **Şema ya da sürüm geçişi.** Bu girdide yok (sürümün kendisi 43'ten 44'e
  veritabanı şeması taşır; yukarıdaki D-031 girdisinde kayıtlıdır).
  **Kurtarma davranışı.** Değişmedi.
- **Açık.** Yukarıdaki girdilerin açık bıraktığı her şey; bunlar arasında on
  üçüncü gerçek sistem kaydından sonra yapılan son değişikliklerin yalnız
  bileşen testlerinin bulunması da var.

### v0.1.0-alpha.84'ün yayımlanması (P0.2 alanı; ilke 2 ve 6; D-024; D-032; 2026-10-13)

D-025 ilke 2 (bilinmeyen; yok, boş ya da başarı değildir) ve ilke 6 (ekran
doğrulananı söyler); D-024; D-032. **Hiçbir P0 işi kapanmaz ya da ilerlemez.**
P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi bir yayımı
ve sonradan okunanları kaydeder; kod, şema ya da kurtarma davranışını
değiştirmez. 2026-10-13, içindeki her şeyin saat tarihidir.

- **Yayımlama.** v0.1.0-alpha.84'ü 13 Ekim 2026'da sahip yayımladı.
  v0.1.0-alpha.83'ün yayımlanma kaydı (#207 numaralı çekme isteği, yalnız
  belgeler) önce squash olarak birleştirildi ve `main` `c1623ff71` oldu; aday
  dal sonra `main`'i içine aldı (birleştirme commit'i `dc0ed2747`, tek çakışma
  yol haritasının alpha.83 girdisindeydi ve `main`'in metnine göre çözüldü) ve
  o uçtaki CI 24 işin 24'ünü geçti. #208 numaralı çekme isteği `main`'e
  `f0157e6c8f1614cff176821172f8a9067493e625` olarak squash ile birleştirildi
  (ağacı, çekme isteğinin son commit'i `dc0ed2747`'nin ağacına eşit; o
  commit'teki CI, koşu 38418859503, çalışan 23 işin 23'ü, yayımlayan iş yalnız
  bir etiket için çalıştığından atlandı). `CELIKPANEL_RELEASE_SEQUENCE` depo
  değişkeni etiketlemeden önce 84 yapıldı ve o commit'te `v0.1.0-alpha.84`
  açıklamalı etiketi (etiket nesnesi
  `e735308d19fab5166a2f2f4a2860b857ad0e9362`) oluşturuldu. **Süreç notu.**
  Sahip etiketi, `main` commit'indeki koşu sürerken gönderdi (8 işi bitmişti,
  hiçbiri başarısız olmamıştı); koşu sonradan başarıyla tamamlandı.
  "`main`'deki koşu bitti, sonra etiket" sırası amaçlanan sıradır ve bu kez
  izlenmedi (düzeltme 2026-10-14: bu notun önceki hâli yayımlayan işin yalnız
  paketleme işine bağlı olduğunu, test işlerine bağlı olmadığını söylüyordu;
  oysa yayımlayan iş paketleme işine, o da aynı koşunun her test ve derleme
  işine bağlıdır, yani bir etiketin dosyaları ancak o koşu geçtikten sonra
  yayımlanır; iki koşu arasındaki sıraya dair not geçerlidir); aynı ağaç çekme
  isteğinde 24 işin 24'ünü geçmişti. Bu bir
  süreç notudur, sürümün kusuru değildir. Etiketin CI koşusu (38419289967), 24
  iş, başarılı, 15:30:58 UTC'de altı dosyayla ön sürüm yayımladı (platform
  arşivi SHA-256
  `6dc899e5dabaf471978cde47bfde4a0a649b7c3f6941b1431284c84c9743c301`,
  66.131.994 bayt, sıra 84) ve indirme portalını sahip
  `deploy/publish-download-portal.ps1` ile yayımladı (durum `committed`, 26
  istekli tek genel doğrulama turu, `status: ok`; sahip bildirdi). Dosyaların
  yerel doğrulaması, portal derlemesi ve provası ve sonrasında genel sitenin
  16:16 UTC'de okunması sürümü hazırlayan kişinin bildirdikleridir, burada bir
  dosyada kayıtlı değildir. [Sürüm notlarının](RELEASE-NOTES-v0.1.0-alpha.84.tr.md)
  "Yayımlama kaydı" bölümü bunları sayar.
- **Kurulu paneller.** Bu girdi 13 Ekim 2026'da yazıldığında güncellenmemişti.
  Genel sitenin okunduğu sırada kurulu iki sunucu da hâlâ v0.1.0-alpha.83'ün
  arayüz derlemesini sunuyordu (başlangıç sayfaları alpha.84'ün değil, alpha.83
  arşivinin derlenmiş arayüz dosyasına başvuruyor). Her sahip güncellemeyi
  panelin kendi güncelleme ekranından başlatır. Aynı gün, daha sonra, 16:59
  UTC'de dışarıdan yapılan bir okuma (salt-okunur, HTTPS, oturum açılmadan;
  sunuculara sahipten başka kimse dokunmadı, sürümü hazırlayan kişi
  güncellemeyi başlatmadı, izlemedi ya da doğrulamadı) kurulu iki sunucunun da
  v0.1.0-alpha.84'ün arayüz derlemesini sunduğunu gösterdi: doğrulanmış
  arşivdeki `web/dist/index.html` ile aynı derlenmiş arayüz dosyası, her
  sunucuda bayt bayt aynı (aynı SHA-256), `Last-Modified` 13 Ekim 2026
  16:57:37 UTC ve 16:57:50 UTC. Yani sahip ikisini de panelin kendi güncelleme
  ekranından 13 Ekim 2026'da güncelledi. Bu okuma güncellemenin panel
  içindeki doğrulama sonucunu, Agent'ın sürümünü ya da ilk başlangıcın ne
  yaptığını göstermez. Sahip sonra iki ekran görüntüsü bildirdi (İngilizce
  arayüz, sunucu başına bir tane): ikisinin kenar çubuğu v0.1.0-alpha.84
  yazıyor, yapı kimliği hâlâ sözcüğün ortasından satır kırıyor; ilk sunucu,
  "System services" kartı sahip hiçbir şeye basmadan "5 / 5 running /
  installed" diyen bir Dashboard'a düşüyor; ikinci sunucu alpha.83'ten beri
  değişmeyen kurulum sayfasına düşüyor, son denetimi yalnız sahibinin
  değiştirebileceği bir ters DNS (PTR) kaydını bekliyor (bu sürümün kusuru
  değildir). Bildirilmeyenler: güncellemenin panel içindeki doğrulama sonucu,
  Agent'ın sürümü, güncelleme sırasında tam ekran lisans sayfası, `postconf -n
  >/dev/null` çıktısı; iki sunucunun da alan adı yok, bu yüzden ilk
  başlangıcın site dosyalarını devralması devralacak bir şey bulmadı ve D-031
  sorusu kurulu sunucularda açık kalır. Ayrıntılar [sürüm
  notlarında](RELEASE-NOTES-v0.1.0-alpha.84.tr.md) ("Yayımlama kaydı", 14. ve
  15. maddeler). Bu sahibin gözlemi ve dışarıdan bir okumadır; bu girdi hiçbir
  iş için kabul kanıtı değildir.
- **Şema ya da sürüm geçişi.** Yok: bu sürüm hiçbir şema değişikliği taşımaz
  (veritabanı şeması 44 kalır). **Kurtarma davranışı.** Değişmedi.
- **Açık.** Yukarıdaki girdilerin açık bıraktığı her şey; bunlar arasında on
  yedinci gerçek sistem kaydının bıraktığı iki açık madde ve [sürüm
  notlarında](RELEASE-NOTES-v0.1.0-alpha.84.tr.md) sayılan sınırlar da var.

### v0.1.0-alpha.85 adayı (P0.1/P0.2 alanı; ilke 2 ve 6; D-024; D-032; D-033; 2026-10-15)

D-025 ilke 2 (bilinmeyen; yok, boş ya da başarı değildir) ve ilke 6 (ekran
doğrulananı söyler); D-024; D-032; D-033. **Hiçbir P0 işi kapanmaz ya da
ilerlemez.** P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi
yayımlanmamış bir adayı kaydeder; 2026-10-15 girdinin saat tarihidir, andığı
ölçüm 14 ve 15 Ekim 2026 UTC'de çalıştı.

- **Adayın değiştirdikleri.** Bekleyen ekranlar (D-033): kurulum sahibin geçen
  kontrolüyle tamamlanır (`GET /api/v1/setup?check=1&manual=1` bekleyen
  çalışmayı uyandırır; istek hiçbir şeyi tamamlamaz ve hiçbir şey başlatmaz),
  "henüz bilinmiyor" ile biten 60 sn'lik bir sınırla "Kurulum tamamlanıyor"
  gösterir ve ters DNS beklemesini adıyla söyler; 37 bekleme durumunun
  denetimi 19'unu değiştirdi, her kendiliğinden yeniden okuma bir GET'tir (güncelleme
  kartınınki ve yayılan bir alan adınınki aynı anda tektir ve yalnız görünürken
  çalışır; kurulum penceresininki ve kurulum sayfasınınki görünürlüğe bakmaz); alpha.84'ün O4–O6 gözlemleri,
  Posta paketleri kartı, türlü posta profili cümleleri, sunucunun saatiyle
  HSTS'nin kalan süresi (`hsts_retire_remaining_seconds`) ve kenar çubuğundaki
  yapı kimliği. Agent'ta posta kimliği sorgusu, ilk ters DNS yanıtı eskiyse
  sonraki çözümleyiciye sorar. Güncelleme yolunda, kurtarma çalıştırıcısında,
  sürüm tabanında ya da yerel hizmetlerde değişiklik yok. Hangi denetimin
  hangi koda dayandığını [sürüm notları](RELEASE-NOTES-v0.1.0-alpha.85.tr.md)
  söyler.
- **Dokunulan ilkeler.** İlke 2: sınırlı bir bekleme bir hata ya da olumsuz bir
  durumla değil "henüz bilinmiyor" ile biter ve bilinen bir hata kendi
  sözlerini korur; ekran görüntüsü turu, sonuç bilinmezken karşılanmamış bir
  önkoşul gibi okunan "Gereksinimler bekleniyor" etiketini değiştirdi. İlke 6:
  sahibin payına düşen iş bitmişken ekran artık "Sizi bekliyor" demez ve
  reddedilen bir okuma hata yüzeyinde değil dikkat yüzeyinde durur. Yoklama
  asla bir değişiklik başlatmaz ya da kabul etmez (D-024).
- **Şema ya da sürüm geçişi.** Yok: alpha.84 etiketi ile aday arasında taşıma
  yok (veritabanı şeması 44 kalır). Sürüm sırası, sürüm hazırlığı `5443fe055`'te
  önceki olarak alpha.84 sürüm commit'i `f0157e6c8` ile 84'ten 85'e geçer;
  geçiş kuralları değişmedi. **Kurtarma davranışı.** Değişmedi.
- **Kanıt.** On sekizinci gerçek sistem kaydı,
  [set16](../deploy/e2e/release-recovery/evidence/set16-20261014/README.md)
  (14 Ekim 2026 22:16:46Z ile 15 Ekim 2026 00:01:17Z UTC arası; geçici
  QEMU/KVM konukları; test lisanslı derlemeler; `native_evidence: false`).
  Güncellemeyi ve kendiliğinden geri dönüşü iki dağıtımda ölçtü: Debian 13'e
  temiz kurulum; Debian 13 ve Ubuntu 24.04'te alpha.84 etiketinin yerel yeniden
  derlemesinden (`9f86eb43…`, yayımlanan `6dc899e5…` ile bayt bayt aynı değil)
  sabit commit `d5d673eb`'ye (`89cf88397` artı sıra politikası) güncelleme, her
  biri `succeeded / update_verified`, taban 85, defter 44; ve ikisinde de
  kendiliğinden geri dönen kusurlu bir aday (`524f86dd`, yalnız-taşıma kusuru,
  bir konuk sıfırlaması), `recovered / rollback_verified`, iki otomatik deneme,
  Panel ve Agent alpha.84 olarak yanıt verdi. Her geri dönüşten sonra veritabanı
  karşılaştırması `equal-except-volatile` idi: `managed_site_files`'ta yalnız
  `observed_at` değişti, kararlı özet eşit (Debian `a39f9b86…`, Ubuntu
  `985eed03…`); bu, set15'in açık bulgusunu bu sabit commit için yanıtlar
  (yoklayıcı değişikliği `a87ce0b97`). Bileşen testleri:
  `go test ./cmd/panel/...` 1542 geçti, 6 atlandı; `go test ./cmd/agent/...`
  temiz bir bağlama ad alanında 1798 geçti, 29 atlandı; `npm test` 1391/1391.
- **Açık.** Her geri dönüşten sonra kurtarma temel dosyası, çalışan derleme
  alpha.84 olduğu hâlde kusurlu adayı adlandırmayı sürdürür (`524f86dd…`, sıra
  85) ve taban 85 okur: set12 ve set15'in örüntüsü, kaydedildi ve
  yargılanmadı. Tek ana makinede hücre başına tek çalıştırma; Arch
  çalıştırılmadı; temiz Ubuntu kurulumu yok; sürüm hazırlığı commit'i (85
  önyükleme sabitleri) ölçülmüş hiçbir derlemede yok; "Kurulum tamamlanıyor"a
  ve güncelleme kartının meşgul durumuna gerçek sistemde ulaşılamadı; hiçbir
  kurulu sunucu ölçülmedi. set16 bir ölçümdür, kabul kanıtı değildir ve hiçbir
  P0 satırını kapatmaz. Yukarıdaki girdilerin açık bıraktığı her şey açık
  kalır.

### v0.1.0-alpha.85'in yayımlanması (P0.1/P0.2 alanı; ilke 2 ve 6; D-024; D-032; D-033; 2026-10-15)

D-025 ilke 2 (bilinmeyen; yok, boş ya da başarı değildir) ve ilke 6 (ekran
doğrulananı söyler); D-024; D-032; D-033. **Hiçbir P0 işi kapanmaz ya da
ilerlemez.** P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi
bir yayımı kaydeder; kod, şema ya da kurtarma davranışını değiştirmez.
2026-10-15, içindeki her şeyin saat tarihidir.

- **Yayımlama.** v0.1.0-alpha.85 15 Ekim 2026'da yayımlandı. Sahip #210 numaralı
  çekme isteğini `main`'e
  `36c33c4531ee6c1306d324db7a666403176f3bf7` olarak squash ile birleştirdi
  (ağacı `c451c26de3cb179251e8dfd4b033ec7a9e18005e`; çekme isteğindeki CI: 23
  iş başarılı, 1 iş atlandı; yayımlayan iş yalnız bir etiket için çalışır). O
  `main` commit'indeki koşu (38685686782) önce başarısızlıkla sonuçlandı: iki
  iş ("Platform portability - Linux arm64 compile only" ve "Panel race - Server
  setup") hiçbir adım çalışmadan başarısız oldu; ikisinde de GitHub'ın,
  `actions/setup-go@v6`'nın codeload adresinde bir eylemin bulunamadığı hatası
  vardı. Sürümü hazırlayan kişi başarısız işleri yeniden çalıştırdı ve koşu
  başarıyla sonuçlandı: 24 iş, 0 başarısız. Etiket ancak bundan sonra
  gönderildi; yani "`main`'deki koşu bitti, sonra etiket" sırası bu kez
  izlendi. Sahip `CELIKPANEL_RELEASE_SEQUENCE` depo değişkenini 84'ten 85'e
  çıkardı ve `v0.1.0-alpha.85` açıklamalı etiketini (etiket nesnesi
  `c491a103f2f6913f58e5ba418a3361188ef11dde`) oluşturup gönderdi. Etiketin CI
  koşusu (38688902643), 24 iş, başarılı, 2026-10-15T06:10:06Z'de altı dosyayla
  ön sürüm yayımladı (platform arşivi SHA-256
  `cb6424b712052df2768f6c16dd6a66c8ea05a13393e71933c38ae639c3fb0792`,
  66.146.417 bayt, sıra 85). İndirme portalını sahip değil, sürümü hazırlayan
  kişi `deploy/publish-download-portal.ps1` ile yayımladı (durum `committed`,
  26 sınırından 26 istekli tek genel doğrulama turu, `status: ok`); sahibin 15
  Ekim 2026 tarihli talimatı uyarınca; bu sürümden itibaren birleştirme, depo
  değişkeni, etiket ve portal yayımı hazırlayan kişiye aittir, kurulu panel
  güncellemelerini ise yalnız sahip yapar. Dosyaları ve portal paketini
  hazırlayan kişi bir indirmeden denetledi ve genel siteyi 06:24:40Z'de
  dışarıdan okudu (hazırlayan kişi bildirdi, burada bir dosyada kayıtlı
  değil). Sınırlar: etiketin dosyaları bir derleme konuğundaki klondan değil,
  Windows'ta `git archive` ile alındı ve canlı sitenin bir kopyasında terfi
  aracı provası yapılmadı. [Sürüm notlarının](RELEASE-NOTES-v0.1.0-alpha.85.tr.md)
  "Yayımlama kaydı" bölümü bunları sayar.
- **Yayımlama betiğinin açık kusuru.** `deploy/publish-download-portal.ps1`'in
  göreli betik yoluyla yapılan ilk çağrısı, hiçbir aktarım olmadan parametre
  bağlama aşamasında durdu (`$PSScriptRoot` bir parametre varsayılanında boş);
  mutlak yolla çağrı başarılı oldu. Sonraki sürüm için açık: varsayılanları
  betiğin gövdesinde hesaplamak.
- **Kurulu paneller.** Bu girdi 15 Ekim 2026'da yazıldığında güncellenmemişti;
  sahip sonra panelin kendi güncelleme ekranından güncelledi ve aynı gün
  bildirdi (yaklaşık 07:00Z'de alınan altı ekran görüntüsü ve bir mesaj;
  09:58Z'de kaydedildi). İkisi de Current version v0.1.0-alpha.85 ve commit
  `36c33c45…` gösteriyor, kenar çubuğundaki yapı kimliği tek satırda. Sahibin
  gözlemleri, dışarıdan bir okuma ve kabul kanıtı değil: Frankfurt'un
  güncellemesi sırasında sayfa, güncellemenin kendi beklenen yeniden başlatması
  içinde, uyarı renginde bir "could not be read just now, so it is not known
  whether it has finished" bildirimi ve aynı şeyi söyleyen bir toast gösterdi;
  sahip bunun, ortada sorun yokken sorun gibi okunduğunu söylüyor. **Sonraki
  sürüm için açık (D-033, D-024; ilke 2 olduğu gibi kalır, bilinmeyen sonuç
  başarısızlık değildir):** beklenen yeniden başlatma penceresinde T+ sayacıyla
  sakin ilerleme, uyarı yüzeyi ve "bilinmiyor" ifadesi yalnız pencere geçtikten
  sonra ya da doğrulanmış başarısızlıkta, ve bir bildirim şeridi artı bir toast
  yerine tek bir bildirim (`web/src/components/SystemUpdateOperation.tsx`,
  `web/src/components/PanelUpdateCard.tsx`). Boston'un Panosu güncellemeden
  sonra 5 / 5 hizmeti, türlenmiş kısmi posta profili metnini ve "Nothing
  CelikPanel read needs action" yazısını gösterdi; öncesinde (alpha.84) Needs
  attention bir okumada başarısız olmuştu, neden bilinmiyor. Frankfurt'un Panosu
  güncellemeden hemen sonra "Checking…" durumlarını gösterdi; sonuç yakalanmadı.
  "Recent activity" hâlâ ham denetim kimliklerini gösteriyor (set16 O3).
  Bildirilmedi, bu yüzden kaydedilmedi: güncelleme sırasında tam ekran lisans
  sayfası, Agent'ın sürümü, Frankfurt'un güncellemeden sonraki kurulum son adımı
  ve `postconf -n >/dev/null` çıktısı. Tam liste [sürüm
  notlarında](RELEASE-NOTES-v0.1.0-alpha.85.tr.md), "Kurulu panel
  güncellemelerinden sonra sahibin gözlemleri" altında. Bu girdi hiçbir işi
  kapatmaz ve hiçbir P0 işini ilerletmez.
- **Şema ya da sürüm geçişi.** Yok: bu sürüm hiçbir şema değişikliği taşımaz
  (veritabanı şeması 44 kalır); sürüm sırası 5443fe055 sürüm hazırlığında,
  önceki olarak alpha.84 sürüm commit'i `f0157e6c8` ile 84'ten 85'e geçti.
  **Kurtarma davranışı.** Değişmedi.
- **Açık.** Yukarıdaki girdilerin açık bıraktığı her şey; bunlar arasında
  [sürüm notlarında](RELEASE-NOTES-v0.1.0-alpha.85.tr.md) sayılan sınırlar var:
  hiçbir kurulu sunucunun ölçülmemesi (kurulu panel güncellemelerinden sonra
  sahibin gözlemleri ekran görüntüleri ve dışarıdan bir okumadır, ölçüm
  değil), "Finishing setup" ve güncelleme kartının meşgul durumuna gerçek
  sistemde ulaşılamaması ve set16'nın bir sabit commit üzerinde çalışması.
  Güncelleme ekranının beklenen yeniden başlatma sırasında sorun gibi görünen
  bildirimi sonraki sürüm için açık.

### v0.1.0-alpha.86 adayı (P0.1/P0.2 alanı; ilke 2 ve 6; D-024; D-032; D-033; 2026-10-15)

D-025 ilke 2 (bilinmeyen; yok, boş ya da başarı değildir) ve ilke 6 (ekran
doğrulananı söyler); D-024; D-032; D-033. **Hiçbir P0 işi kapanmaz ya da
ilerlemez.** P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi
yayımlanmamış bir adayı kaydeder; 2026-10-15 girdinin saat tarihidir.

- **Adayın değiştirdikleri.** Güncellemenin kendi planladığı yeniden başlama
  sırasında güncelleme ekranı (sahibin 15 Ekim 2026'da ikinci kurulu sunucunun
  alpha.85'e gerçek güncellemesi sırasındaki gözlemi): sunucu o isteğin etkin
  olduğunu son söyledikten sonra bağlantıyı yitiren ya da 5xx yanıt alan okuma,
  dönen simge ve T+ sayacıyla "yeniden başlıyor" olarak gösterilir; uyarı ve
  "bilinmiyor" metni yalnız güncellemenin başlangıcından 6 dakika ve ilk kopan
  okumadan en az 2 dakika sonra ya da kendi metnini koruyan doğrulanmış bir
  hatayla gelir; kart ve köşe bildirimi aynı şeyi söylemek yerine tek bildirim
  (`web/src/lib/systemUpdateTracking.ts`, `SystemUpdateOperation.tsx`,
  `PanelUpdateCard.tsx`). Burada adı geçen kendiliğinden yeniden okumalar GET
  kalır: alpha.85'in sekmenin görünürlüğüne bakmıyor diye listelediği bileşen
  kurma penceresinin ve kurulum sayfasının okumaları artık yalnız sekme
  görünürken çalışır (`web/src/lib/visibleReads.ts`), güncelleme kartının ve
  yayılan alan adının yeniden okumaları zaten öyleydi; diğer yeniden okumalar
  bunun için denetlenmedi. Hiçbir cümle sahipten
  yeniden tarama istemez; Dashboard, Bileşenler sayfası ve bir bileşenin kendi
  sayfası doğrulanamayan kayıtlı bileşen kaydına koşullu bir kontrolle yanıt
  verir (bir okuma, bir kez, döngü yok; tutulan kontrol tek izlemeyle
  kendiliğinden sürer). `system` kullanıcı adı ayrıldı
  (`400 USERNAME_RESERVED`); var olan hiçbir satır değişmez. Agent'ın posta
  sağlık yanıtı, ters DNS yanıtının arkasındaki çözümleyiciyi adlandıran iki ek
  alan kazanır. Ayrıca: sayfanın dil özniteliği, arayüz dilinde bileşen adları
  ve açıklamaları ile denetim eylemleri, posta profili cümleleri, Mağaza'nın
  bilinmeyen durumu ve yayımlama betiğinin varsayılanları. Gerçek sistem
  kayıtlarından (aşağıda) sonra yalnız web'de üç düzeltme: izlenen güncelleme
  Panel'i yeniden başlatırken lisans kapısı son olumlu kararını korur ve
  hiçbir şey çizmez (`e8aa9c5c0`, set17 D1), `503 PANEL_STARTING` yanıtı
  oturumu işaretlemez (`b7b0f4766`) ve izleme okumasını iki dakikadan önce
  kaybettiğinde hâlâ tutulan gezinti kilidi, izleme güncellemenin kaydını
  yeniden okuyana dek, en geç başlangıçtan 6 dakika sürer (`7265d3c99`,
  set17b F1, sürümü hazırlayanın 15 Ekim 2026 kararı, D-033 ve sahibin 13 Ekim
  2026 tarihli kalıcı talimatı altında; sahibin kararı değil); hepsi tarayıcının
  saatiyle
  güncellemenin kendi yeniden başlama penceresine bağlı, yalnız okuma.
  Güncelleme yolunun kendisinde, kurtarma çalıştırıcısında, sürüm tabanında ya
  da yerel hizmetlerde değişiklik yok. Hangi denetimin hangi koda dayandığını
  [sürüm notları](RELEASE-NOTES-v0.1.0-alpha.86.tr.md) söyler.
- **Dokunulan ilkeler.** İlke 2: güncellemenin beklenen yeniden başlaması
  içindeki bir kesinti, sınır geçene dek bilinmeyen sonuç olarak gösterilmez;
  sınırdan sonra da hata değil "henüz bilinmiyor"dur; doğrulanmış bir hata
  kendi metnini korur. O pencere içinde ne lisans kapısı ne oturum kapısı
  beklenen kesintiyi bir tutmaya çevirir; Panel'den gelen her yanıt eskisi
  gibi uygulanır ve pencereden sonra var olan pencereler görünür. Bileşen
  durumu bilinmeyen bir Mağaza ürünü artık
  desteklenmiyor diye anılmaz. İlke 6: denetim günlüğü bir eylemi yazan aktörü
  adlandırır ve yeni bir hesap ya da ekip üyesi `system` diye adlandırılamaz,
  böylece bir kişi "Sistem" olarak gösterilmez (bu adı taşıyan var olan bir
  satıra dokunulmaz). Yoklama asla bir
  değişiklik başlatmaz ya da kabul etmez (D-024); tutulan kontrolün izlemesi bir
  okumadır.
- **Şema ya da sürüm geçişi.** Yok: alpha.85 etiketi ile aday arasında taşıma
  yok (veritabanı şeması 44 kalır). Sürüm sırası, sürüm hazırlığı `313f3eea2`'de
  önceki olarak alpha.85 sürüm commit'i
  `36c33c4531ee6c1306d324db7a666403176f3bf7` ile 85'ten 86'ya geçer; geçiş
  kuralları değişmedi. **Kurtarma davranışı.** Değişmedi.
- **Kanıt.** Bileşen testleri: `go test -v ./cmd/panel/...
  ./internal/transport/... ./internal/auth/...` 1602 üst düzey test geçti, 6
  atlandı, 0 başarısız (`8fe746582`'de ve yeniden `21f07e7a8`'de);
  `go test ./cmd/agent/...` temiz bir bağlama ad alanında 1799 geçti, 29
  atlandı (`1abe1717d`'de); `21f07e7a8`'den sonra hiçbir Go dosyası
  değişmedi; `npm test` üç web düzeltmesinden önce 1463/1463 ve `7265d3c99`'da
  1483/1483. Taklide karşı tarayıcı incelemeleri: 13. tur (yeniden başlama
  bildirimi, 8 yapılandırmada üç durum), 14. tur (8 yapılandırmada 23 durum) ve
  15. tur (bir yeniden başlama boyunca lisans kapısı, `PANEL_STARTING` ve
  kilit, 8 yapılandırmada). Gerçek sistem kayıtları (test lisanslı yapılarla
  QEMU/KVM konukları; ölçümdür, kabul değildir): `313f3eea2`'de
  `deploy/e2e/release-recovery/evidence/set17-20261015/README.md` ve
  `ecd2a5f08`'de `deploy/e2e/release-recovery/evidence/set17b-20261015/README.md`
  (yaklaşık 3 dakikalık yeniden başlama kesintisini bir laboratuvar gecikmesi
  yaptı; ürünün özelliği değildir). Sonuç: beş aday koşusunun hepsinde
  güncelleme sayfası "bilinmiyor" metninden ve uyarı yüzeyinden 0 örnekle
  sakin yeniden başlamayı gösterdi; alpha.85'in sayfası üç denetim koşusunda
  ikisini de gösterdi; her iyi güncelleme `update_verified`, iki kusurlu
  güncelleme `recovered`/`rollback_verified`, her defter karşılaştırması
  `equal-except-volatile` bitti; set17 D1 set17b'nin iki koşusunda yeniden
  üretilmedi (mekanizma kanıtlanmadı); set17b F1 sonradan değiştirildi.
- **Açık.** Gerçek sistem kayıtları `313f3eea2`'yi ve `ecd2a5f08`'i ölçtü;
  `7265d3c99`'un F1 kilit uzatması gerçek sistemde ölçülmedi; oturum kapısının
  `PANEL_STARTING` yolu gerçek sistemde çalışmadı (set17b'de 0 yanıt); 6
  dakikalık gecikme metni gerçek sistemde üretilmedi; Ubuntu 24.04 ve Arch
  set17b'de, Arch ve temiz Ubuntu kurulumu hiçbirinde koşulmadı; çözümleyici
  cümlesine ulaşılamadı; 6 dakikalık sınır laboratuvar güncellemelerine ve bir
  sahip gözlemine dayanır; yeni güncelleme
  ekranı ancak bundan sonraki güncellemede görülür; çözümleyici alanları bir
  sunucuya ancak Agent güncellemesiyle ulaşır; denetim günlüğü aktör türü
  saklamaz; hiçbir kurulu sunucu ölçülmedi. alpha.85 girdilerinin açık kalemleri
  açık kalır; aralarında geri dönüşten sonra kurtarma temel dosyası (set12,
  set15, set16 ve yeniden set17) ve "Kurulum tamamlanıyor"a ve güncelleme kartının meşgul
  durumuna gerçek sistemde ulaşılamaması vardır. Yukarıdaki girdilerin açık
  bıraktığı her şey açık kalır.

### v0.1.0-alpha.86'nın yayımlanması (P0.1/P0.2 alanı; ilke 2 ve 6; D-024; D-032; D-033; 2026-10-15)

D-025 ilke 2 (bilinmeyen; yok, boş ya da başarı değildir) ve ilke 6 (ekran
doğrulananı söyler); D-024; D-032; D-033. **Hiçbir P0 işi kapanmaz ya da
ilerlemez.** P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi
bir yayımı kaydeder; kod, şema ya da kurtarma davranışını değiştirmez.
2026-10-15, içindeki her şeyin saat tarihidir.

- **Yayımlama.** v0.1.0-alpha.86 15 Ekim 2026'da yayımlandı; hepsini sürümü
  hazırlayan kişi yaptı, sahibin 15 Ekim 2026 tarihli talimatı uyarınca
  (birleştirme, depo değişkeni, etiket ve portal yayımı hazırlayan kişiye
  aittir; kurulu panel güncellemelerini yalnız sahip yapar). #213 numaralı
  çekme isteği (CI: 24 iş, hepsi başarılı ya da atlandı) `main`'e
  `8d260f317e58bed7fcd84c6cbb01823c4fe3f166` olarak squash ile birleştirildi
  (ağacı `5aaee3d01a4c80632ee3e1abec2c11c986da90df`). `main` commit'indeki koşu
  (38795120470) 24 işle başarıyla sonuçlandı ve etiket ancak koşu bittikten
  sonra gönderildi; yani "`main`'deki koşu bitti, sonra etiket" sırası
  izlendi. Hazırlayan kişi `CELIKPANEL_RELEASE_SEQUENCE` depo değişkenini
  85'ten 86'ya çıkardı ve `v0.1.0-alpha.86` açıklamalı etiketini (etiket nesnesi
  `8399668a3fc600ed3951c1c3c22739b3f4ffa35d`) oluşturup gönderdi. Etiketin CI
  koşusu (38797990342), 24 iş, başarılı, 2026-10-15T20:18:29Z'de altı dosyayla
  ön sürüm yayımladı (platform arşivi SHA-256
  `5949a0fd36f8a9f9f0308749962ec92c641df0e8cdbce72ed6b6316578a16a7d`,
  66.159.282 bayt, sıra 86). Hazırlayan kişi indirme portalını
  `deploy/publish-download-portal.ps1` ile yayımladı (durum `committed`, 26
  istekten 26'sıyla tek genel doğrulama turu, `status: ok`). Dosyaları ve portal
  paketini hazırlayan kişi bir indirmeden denetledi ve genel siteyi
  20:27:35Z'de dışarıdan okudu (hazırlayan kişi bildirdi, burada bir dosyada
  kayıtlı değil). Sınırlar: etiketin dosyaları bir derleme konuğundaki klondan
  değil, Windows'ta `git archive` ile alındı; canlı sitenin bir kopyasında terfi
  aracı provası yapılmadı; arşiv alpha.85'in paketiyle dosya dosya
  karşılaştırılmadı; yayımlayıcının kendi testi
  (`deploy/test-download-portal-publisher.ps1`) çalıştırılmadı.
  [Sürüm notlarının](RELEASE-NOTES-v0.1.0-alpha.86.tr.md) "Yayımlama kaydı"
  bölümü bunları sayar.
- **Yayımlama betiği.** Portal betiğin mutlak yoluyla yayımlandı; bu çağrı,
  adayın yaptığı göreli yol kusuru düzeltmesini denemedi.
- **Kurulu paneller.** Bu girdi 15 Ekim 2026'da yazıldığında güncellenmemişti.
  Bunu yalnız sahip, panelin kendi güncelleme ekranından başlatır. Sahibin
  bildireceği ve o zamana kadar kaydedilmeyecek olanlar: her sunucunun
  güncelleme sonucu ve güncelleme sayfasının yeniden başlama sırasında
  gösterdiği (sakin bildirim, kapı iletişim kutusunun olmaması, kilit),
  güncelleme sırasında tam ekran lisans sayfası, Agent'ın sürümü, Frankfurt'un
  güncellemeden sonraki kurulum son adımı ve `postconf -n >/dev/null` çıktısı.
  Bu girdi hiçbir iş için kabul kanıtı değildir.
- **Şema ya da sürüm geçişi.** Yok: bu sürüm hiçbir şema değişikliği taşımaz
  (veritabanı şeması 44 kalır); sürüm sırası `313f3eea2` sürüm hazırlığında,
  önceki olarak alpha.85 sürüm commit'i
  `36c33c4531ee6c1306d324db7a666403176f3bf7` ile 85'ten 86'ya geçti.
  **Kurtarma davranışı.** Değişmedi.
- **Açık.** Yukarıdaki girdilerin açık bıraktığı her şey; bunlar arasında
  [sürüm notlarında](RELEASE-NOTES-v0.1.0-alpha.86.tr.md) sayılan sınırlar var:
  hiçbir kurulu sunucunun ölçülmemesi, `7265d3c99`'un F1 kilit uzatmasının ve
  oturum kapısının `PANEL_STARTING` yolunun gerçek sistemde ölçülmemesi ve yeni
  güncelleme ekranının kurulu bir sunucuda ancak bundan sonraki güncellemede
  görülmesi.

### v0.1.0-alpha.87 adayı (P0.2 alanı; ilke 1, 2 ve 6; D-021; D-024; D-033; 2026-10-16)

D-025 ilke 1 (sunucu sahibi yetkisini ve çalışan hizmetlerini korur), 2 (kanıtın
bir anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş ya da başarılı
değildir) ve 6 (hazır olma, ilerleme ve erişim birbirinden bağımsız kalır); D-021; D-024; D-033. **Hiçbir P0 işi kapanmaz ya da
ilerlemez.** P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi
yayımlanmamış bir adayı kaydeder; 2026-10-16 girdinin saat tarihidir.

- **Adayın değiştirdikleri.** Tam eş olarak ikinci kurulu sunucunun birinci
  bölümü. Tamamlanmış bir kurulum genişletilebilir
  (`POST /api/v1/setup/extend`, `begin` ve `cancel` eylemleri): sihirbaz
  tamamlanmış değerlerle yeniden açılır, inceleme neyin değiştiğini, neyin
  kurulacağını ve neyin kaldığını söyler ve çalıştırma, tek uçuşuyla var olan
  incelenmiş çalıştırıcıdır; genişletme tamamlanma kaydını korur ve zorunlu
  değildir, böylece hazırlanmış bir sunucu asla kuruluma geri yönlendirilmez;
  "Genişletmeden vazgeç" tamamlanmış taslağı geri getirir ve hiçbir şey
  kaldırmaz. Hazırlanmış bir sunucuda Bileşenler posta penceresi profili bir
  genişletmeye ekler; böylece posta kurulumun genel DNS denetiminden, güvenilir
  sertifikasından ve yenilemesinden, ters DNS ve 25 numaralı bağlantı noktası
  denetimlerinden geçer; kurulumu bitmemiş bir sunucu, artık kendinden imzalı
  bittiğini söyleyen doğrudan kurulumu korur. Düzeltilen posta sunucusu adı
  yalnız işlemi kabul edilince kaydedilir. Bir DNS çiftinin ikincilinde posta
  kutusu, kaydı oluşturamayan bir DNS sayfası yerine birincili ve tam kaydı
  adlandırır (`mail_dns_guidance`); panel hiçbir kayıt oluşturmaz. set18'den
  sonra: taslakta bir genişletme varken kurulum işlemi yanıtı tamamlanmış
  çalışma için ek alan `superseded` taşır (D1), başlayan çalışma ilk adımını
  adlandırır (O1) ve basılan "Kayıtlı işleme devam et", bir okuma işlemin
  ilerlediğini gösterene kadar tek uçuşlu kalır (O3; yalnız okuma).
  `internal/` ya da `cmd/agent/` altında hiçbir şey değişmedi; güncelleme
  yolunda, kurtarma çalıştırıcısında, sürüm tabanında ya da yerel hizmetlerde
  değişiklik yok. Hangi kontrolün hangi koda dayandığını
  [sürüm notları](RELEASE-NOTES-v0.1.0-alpha.87.tr.md) söyler.
- **Dokunulan ilkeler.** İlke 1: genişletme kurulu bir bileşeni asla
  kaldırmaz, durdurmaz ya da değiştirmez ve ondan vazgeçmek kısmen çalışmış bir
  genişletmenin kurduğu hiçbir şeyi kaldırmaz. İlke 2: yerini almış tamamlanmış
  bir çalışma, kurulumu genişletilen bir sunucuda "Tamamlanma doğrulanamadı"
  olarak gösterilmez; alan yalnız başarılı çalışmada tutulur, böylece süren bir
  çalışmayı ya da bir hatayı gizleyemez; inceleme her ayarı önce ve sonra ve
  kalanları gösterir ve meşgul bir sunucunun reddettiği posta sunucusu adı
  kaydedilmez. İlke 6: genişletme tamamlanma kaydını korur; böylece
  hazırlanmış bir sunucunun hazır olma durumu geri alınmaz ve sunucu
  genişletilirken ya da genişletme çalışırken sahip kuruluma yönlendirilmez. Durum sorgusu asla bir değişiklik başlatmaz ya da kabul
  ettirmez (D-024).
- **Şema ya da sürüm geçişi.** Yok: alpha.86 etiketi ile aday arasında taşıma
  yok (`git diff --stat 8d260f317..HEAD -- internal/ cmd/` hiçbir taşıma
  dosyası adlandırmaz; veritabanı şeması 44'te kalır). Genişletme tabanı,
  kurulum durum satırıyla aynı işlemde yazılıp silinen bir `panel_settings`
  satırıdır (`server_setup_extension_base`). Sürüm sırası, sürüm hazırlığı
  `471377d60`'da önceki olarak alpha.86 sürüm commit'i
  `8d260f317e58bed7fcd84c6cbb01823c4fe3f166` ile 86'dan 87'ye çıkar; geçiş
  kuralları değişmedi. **Kurtarma davranışı.** Değişmedi. Genişletme, var olan
  çalıştırıcı, tek uçuşu ve kurtarmasıyla olağan incelenmiş bir kurulum
  çalışmasıdır; bir genişletmeden vazgeçmek yalnız kurulum kaydını değiştirir.
- **Kanıt.** Bileşen testleri: `go test -count=1 -v ./cmd/panel/...` 1558 üst
  düzey test geçti, 6 atlandı, 0 kaldı, 1675 alt test geçti (`bef12820e`'de,
  `6b363ac46` ile aynı Go kodu; sürümü hazırlayanın WSL konuğundaki ölçümü, bir
  dosyada kayıtlı değil); `npm test` 1499'da 1499, bu belgelerin gerçeklik
  denetimi de `b6c43a4b5`'te yeniden koştu. Agent koşulmadı
  (değişmedi). Taklide karşı 16. tarayıcı inceleme turu (8 yapılandırmada 36
  durum; yedi kusur düzeltildi). Gerçek sistem kayıtları (Debian 13 QEMU/KVM
  konukları, test lisanslı derlemeler, konuğun içinde bir laboratuvar DNS
  yanıtlayıcısı ve bir laboratuvar ACME sunucusu; ölçümdür, kabul değildir):
  `5d54aba1e`'de `deploy/e2e/release-recovery/evidence/set18-20261015/README.md`
  ve `6b363ac46`'da
  `deploy/e2e/release-recovery/evidence/set18b-20261016/README.md`; ikisi de
  `90b3fe2f2`'deki teslim alma düzeltmeleriyle. Sonuç: kurulum ve Core Mail ekleyen
  bir genişletme, bu kanıt klasöründe ilk kez genel DNS denetimi, güvenilir
  sertifikalar ve "Kurulum tamamlanıyor" üzerinden gerçek sistemde hazır
  duruma ulaştı; set18 D1'i kaydetti, set18b D1, O1 ve O3'ün düzeldiğini ve
  yeni kusur olmadığını gözledi.
- **Açık.** İkinci bölüm (sahibin üç kararı: birincilin bir eşin posta sunucusu
  adını taşıması, altyapı bölgesi için bir düzenleyici, ana makine
  kayıtlarının uzak DNS bağlantısıyla kendiliğinden aktarılması); ikincil DNS
  kutularına gerçek sistemde ulaşılmadı; çözümleyicilerin ayrıştığı cümle ve
  yavaş "Kurulum tamamlanıyor" çeşidi üretilmedi; genel ACME ve DNS yolu
  ölçülmedi (yalnız laboratuvar); Ubuntu 24.04 ve Arch koşulmadı; ham
  dosyalarda gözlenen ve değerlendirilmeyenler: yalnız web kurulumunda her
  Panel başlangıcında "not a valid FQDN" günlük satırı, `cron DEATH` satırları,
  güvenilir posta sertifikası ardından gelirken kendinden imzalı yedek
  bildirimi ve kurulumun kendi planlı yeniden başlaması çevresinde lisans
  kapısının erişim şeridi (alpha.86'nın yeniden başlama payı yalnız
  güncellemenin yeniden başlamasını kapsar); O2 ve O4 değerlendirilmedi, O5
  ("Özel kurulum" etiketi) D-021 ve D-033 altında sürümü hazırlayanın kararıyla
  olduğu gibi bırakıldı; sürümü hazırlayanın birinci bölüm için verdiği her karar
  sahibin onayına açıktır, hiçbiri sahibin kararı değildir; hiçbir kurulu sunucu
  ölçülmedi. Yukarıdaki girdilerin açık bıraktığı her şey
  açık kalır.

### v0.1.0-alpha.87'nin yayımlanması (P0.2 alanı; ilke 1, 2 ve 6; D-021; D-024; D-033; 2026-10-16)

D-025 ilke 1 (sunucu sahibi yetkisini ve çalışan hizmetlerini korur), 2 (kanıtın
bir anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş ya da başarılı
değildir) ve 6 (hazır olma, ilerleme ve erişim birbirinden bağımsız kalır);
D-021; D-024; D-033. **Hiçbir P0 işi kapanmaz ya da ilerlemez.** P0.1–P0.5
kısmi kalır ve her açık kabul işi açık kalır. Bu girdi bir yayımı kaydeder; kod,
şema ya da kurtarma davranışını değiştirmez. 2026-10-16, içindeki her şeyin saat
tarihidir.

- **Yayımlama.** v0.1.0-alpha.87 16 Ekim 2026'da yayımlandı; hepsini sürümü
  hazırlayan kişi yaptı, sahibin 15 Ekim 2026 tarihli talimatı uyarınca
  (birleştirme, depo değişkeni, etiket ve portal yayımı hazırlayan kişiye
  aittir; kurulu panel güncellemelerini yalnız sahip yapar). #215 numaralı
  çekme isteği (CI: 24 iş, hepsi başarılı ya da atlandı) `main`'e
  `a8cddcb546302daa0f5eb65b18fe6b9566b69e66` olarak squash ile birleştirildi
  (ağacı `c63a9600572cba0dc6bd19ecb0388acb45b395c4`). `main` commit'indeki koşu
  (38834849023) 24 işle başarıyla sonuçlandı ve etiket ancak koşu bittikten
  sonra gönderildi; yani "`main`'deki koşu bitti, sonra etiket" sırası
  izlendi. Hazırlayan kişi `CELIKPANEL_RELEASE_SEQUENCE` depo değişkenini
  86'dan 87'ye çıkardı ve `v0.1.0-alpha.87` açıklamalı etiketini (etiket nesnesi
  `f277e0b469acd3a33b9fb87c3327566ef1c2ba04`) oluşturup gönderdi. Etiketin CI
  koşusu (38836331003), 24 iş, başarılı, 2026-10-16T01:57:38Z'de altı dosyayla
  ön sürüm yayımladı (platform arşivi SHA-256
  `d7b33548d431c05f99e2d98d3052692647a3c662c9cb57d60fb03bf5e5a91d60`,
  66.182.207 bayt, sıra 87). Hazırlayan kişi indirme portalını
  `deploy/publish-download-portal.ps1` ile yayımladı (durum `committed`, 26
  istekle tek genel doğrulama turu, `status: ok`). Dosyaları ve portal paketini
  hazırlayan kişi bir indirmeden denetledi ve genel siteyi 02:04:42Z'de
  dışarıdan okudu (hazırlayan kişi bildirdi, burada bir dosyada kayıtlı değil).
  Sınırlar: etiketin dosyaları bir derleme konuğundaki klondan değil,
  Windows'ta `git archive` ile alındı; canlı sitenin bir kopyasında terfi aracı
  provası yapılmadı; arşiv alpha.86'nın paketiyle dosya dosya
  karşılaştırılmadı; yayımlayıcının kendi testi
  (`deploy/test-download-portal-publisher.ps1`) çalıştırılmadı.
  [Sürüm notlarının](RELEASE-NOTES-v0.1.0-alpha.87.tr.md) "Yayımlama kaydı"
  bölümü bunları sayar.
- **Kurulu paneller.** Bu girdi 16 Ekim 2026'da yazıldığında güncellendiği
  bildirilmemişti ve sahip alpha.86 güncellemelerini de henüz bildirmedi:
  alpha.87, alpha.86'dan yaklaşık 5,5 saat sonra yayımlandı. Güncellemeyi yalnız
  sahip, panelin kendi güncelleme ekranından başlatır. Güncelleyicinin sıra
  tabanı alpha.85'ten ya da alpha.86'dan doğrudan alpha.87'ye güncellemeye izin
  verir (politikanın `previous_commit` değeri bir derleme sözleşmesi
  sabitlemesidir, kurulum önkoşulu değildir); bu,
  `cmd/agent/system_update_contract.go` dosyasının okunmasından ve `cmd/` altında
  `previous_commit` denetiminin bulunmamasından çıkarılmıştır, ölçülmemiştir.
  Sahibin bildireceği ve o zamana kadar kaydedilmeyecek olanlar: her sunucunun
  güncelleme sonucu (hangi sürümden olursa olsun), güncelleme sayfasının
  yeniden başlama sırasında gösterdiği (alpha.86'dan güncellemede sakin
  yeniden başlama bildirimi kurulu bir sunucuda ilk kez görülmelidir;
  alpha.85'ten güncellemede görünen sayfa alpha.85'inkidir), tam ekran lisans
  sayfası, Agent'ın sürümü, Frankfurt'un kurulum son adımı, `postconf -n
  >/dev/null` çıktısı ve Boston'un hazır ekranında "Bu sunucunun kurulumunu
  genişletin" seçeneğinin görünüp görünmediği. Bu girdi hiçbir iş için kabul
  kanıtı değildir.
- **Şema ya da sürüm geçişi.** Yok: bu sürüm hiçbir şema değişikliği taşımaz
  (veritabanı şeması 44 kalır; genişletme tabanı tek bir `panel_settings`
  satırıdır); sürüm sırası `471377d60` sürüm hazırlığında, önceki olarak alpha.86
  sürüm commit'i `8d260f317e58bed7fcd84c6cbb01823c4fe3f166` ile 86'dan 87'ye
  geçti. **Kurtarma davranışı.** Değişmedi.
- **Açık.** Yukarıdaki girdilerin açık bıraktığı her şey; bunlar arasında
  [sürüm notlarında](RELEASE-NOTES-v0.1.0-alpha.87.tr.md) sayılan sınırlar var:
  ikinci bölümün (sahibin üç kararı) sürümde olmaması, hiçbir kurulu sunucunun
  ölçülmemesi, ikincil DNS kutularına gerçek sistemde ulaşılmaması ve genel
  ACME ve DNS yolunun, Ubuntu'nun ve Arch'ın koşulmamış olması.

### v0.1.0-alpha.88 adayı (P0.1/P0.2 alanı; ilke 2 ve 6; D-024; D-032; D-033; 2026-10-16)

D-025 ilke 2 (kanıtın anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş ya
da başarı değildir) ve 6 (hazırlık, ilerleme ve erişim birbirinden bağımsız
kalır); D-024; D-032; D-033. **Hiçbir P0 işi kapanmaz ya da ilerlemez.** P0.1
ile P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi yayımlanmamış
bir adayı kaydeder; 16 Ekim 2026 girdinin saat tarihidir.

- **Adayın değiştirdiği.** Güncellemenin yaşam döngüsü değil, ilerlemesinin
  nasıl gösterildiği (sahibin 16 Ekim 2026 tasarımı): Agent güncelleyicinin
  indirme ve doğrulama ilerlemesini okur (salt okur, yalnız `Lstat`; kabulün,
  kurtarmanın ya da kaydın durumunun girdisi asla değildir); Panel başlatma ve
  durum yanıtlarında beş adım bildirir (eklemeli `plan`), bir adımı yalnız
  kanıtla bitmiş sayar ve güncellemesinin yeniden başlamasını bir kez ölçer;
  sayfa her adım için bir çubuk, planlı bir adım olarak yeniden başlamayı ve
  gecikme ya da hata metnini yalnız 6 dakikalık pencereden sonra ya da
  doğrulanmış hatada çizer. [Sürüm notları](RELEASE-NOTES-v0.1.0-alpha.88.tr.md)
  hangi denetimin hangi koda dayandığını söyler.
- **Dokunulan ilkeler.** İlke 2: bir adım yalnız sunucunun kanıtıyla bitmiş
  çizilir; pencere içindeki kayıp okuma planlı yeniden başlamadır, pencereden
  sonraki bilinmeyen okuma gecikme metnini korur. İlke 6: gezinme kilidi,
  lisans ve oturum kapılarının toleransı ve tek bildirim değişmedi. Durum
  sorgusu hiçbir şey başlatmaz; durum okumasının tek yazımı, güncelleme başına
  bir kez yapılan kayıt amaçlı ölçümdür (D-024).
- **Şema ya da sürüm geçişi.** Yok: alpha.87 etiketi ile aday arasında taşıma
  yok (`git diff --name-only a8cddcb5..HEAD` hiçbir taşıma dosyası adlandırmaz;
  veritabanı şeması 44 kalır). Bir eklemeli `panel_settings` anahtarı,
  `panel_update_last_restart` (`{"request_id", "seconds"}`); Agent RPC'sinde ve
  Panel'in başlatma ve durum yanıtlarında eski sayfaların yok saydığı eklemeli
  alanlar. Sürüm sırası `7231afdbf` sürüm hazırlığında, önceki olarak alpha.87
  sürüm commit'i `a8cddcb546302daa0f5eb65b18fe6b9566b69e66` ile 87'den 88'e
  geçer; geçiş kuralları değişmedi. **Kurtarma davranışı.** Değişmedi: hiçbir
  defter, işaret, işlem, sürüm tabanı ya da kurtarma çalıştırıcısı değişmedi.
- **Kanıt.** Bileşen testleri: `07aaa50d5`'te `npm test` 1523'te 1523;
  `go test ./cmd/panel/... ./internal/transport/...` 1602 test ve 1695 alt
  test geçti, 6 atlandı, ve `go test ./cmd/agent/...` 1805 test ve 2838 alt
  test geçti, 29 atlandı; ikisi de `b63da83e0`'da WSL konuğunda (Agent temiz
  bağlama ad alanında); sahte sunucuya karşı tarayıcı turu 17 (8
  yapılandırmada 9 durum, bir kusur düzeltildi). **Sahibin 16 Ekim 2026
  talimatıyla gerçek sistem kanıtı yok.**
- **Açık.** Agent'ın ilerleme okuması, taban zaman damgası ve yeniden başlama
  ölçümü gerçek bir güncelleme sırasında gözlenmedi; adımlar ilk kez
  alpha.88'den güncellemede görülür; aynı sürümün yeniden denenmesi doğrulama
  sınırını bildirmez; hiçbir kurulu sunucu ölçülmedi. Yukarıdaki girdilerin
  açık bıraktığı her şey açık kalır.

### v0.1.0-alpha.89 adayı (alpha.88'den beri kod değişikliği yok; D-024; D-032; D-033; 2026-10-16)

- **alpha.88'den beri kod değişikliği yok.** `git diff --stat 1cb3628ff HEAD -- cmd internal web` boştur; sürüm sırası 88'den 89'a geçer (yalnız sürüm hazırlığı). **Hiçbir P0 işi kapanmaz ya da ilerlemez**; P0.1 ile P0.5 kısmi kalır.
- **Şema ve kurtarma.** Şema 44, geçiş yok; kurtarma davranışı değişmez. Sahibin 16 Ekim 2026 talimatıyla gerçek sistem kanıtı yok.
- **Açık.** alpha.88 girdisinin açık bıraktığı her şey açık kalır; adım görünümü ilk kez alpha.88'den güncellemede gözlenir. Bkz. [sürüm notları](RELEASE-NOTES-v0.1.0-alpha.89.tr.md).

### v0.1.0-alpha.88 ve v0.1.0-alpha.89'un yayımlanması (yayımda kod değişikliği yok; ilke 2 ve 6; D-024; D-032; D-033; 2026-10-16)

D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş ya
da başarılı değildir) ve 6 (hazır olma, ilerleme ve erişim birbirinden bağımsız
kalır); D-024; D-032; D-033. **Hiçbir P0 işi kapanmaz ya da ilerlemez.**
P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi iki yayımı ve
sahibin güncellemelere ilişkin bildirimini kaydeder; kod, şema ya da kurtarma
davranışını değiştirmez. 2026-10-16, içindeki her şeyin saat tarihidir.

- **Yayımlama.** İki sürüm de 16 Ekim 2026'da sürümü hazırlayan kişi tarafından
  yayımlandı, sahibin 15 Ekim 2026 talimatı uyarınca (kurulu panel
  güncellemelerini yalnız sahip yapar). v0.1.0-alpha.88: #217 numaralı çekme
  isteği `1cb3628ff1969f3fc2e9f0d848b7adf629a815b0` olarak squash ile
  birleştirildi (ağaç `abc2a0a3ee177f064d6b8af8304d66ae1feb1c63`); `main` koşusu
  38865909812 başarılı, 24 iş (hazırlayan kişinin zincir betiği önce erken durdu,
  çünkü `gh run watch` koşu bitmeden döndü; herhangi bir değişken ya da etiket
  adımından önce güvenle durdu ve devam ettirildi); değişken 87'den 88'e;
  açıklamalı etiket (nesne `851766854005a2a223edd9e097afd7853a02ff30`) `main`
  koşusundan sonra; etiket koşusu 38867798325 başarılı; sürüm
  2026-10-16T07:49:41Z; arşiv SHA-256
  `feaf77476a100425a2f048b47ece9da85a45585b5b8f3387692b497ad04a45d3`, 66.196.013
  bayt. v0.1.0-alpha.89: #218 numaralı çekme isteği
  `ac36fccf4e4238a8bc4624356a478ba8dab20b34` olarak squash ile birleştirildi
  (ağaç `29f08b6bef1ca6e19c4f02890f83cfeb3f678433`); `main` koşusu başarılı;
  değişken 88'den 89'a; etiket koşusu 38874797963 başarılı; sürüm
  2026-10-16T08:57:23Z; arşiv SHA-256
  `58c6911be7a1b640b0bafb595a8c2b54451d70d8238d51b1c726a76bb7f59526`, 66.195.105
  bayt; arayüz paketi alpha.88'inkiyle bayt bayt aynı. Dosyaları ve portal
  paketlerini hazırlayan kişi bir indirmeden denetledi ve portalı her biri için
  hazırlayan kişi yayımladı (committed, genel doğrulama ok, 26 istek, sonra
  dışarıdan okuma); hazırlayan kişi bildirdi, burada bir dosyada kayıtlı değil.
  Sınırlar: etiket dosyaları Windows'ta `git archive` ile, canlı sitenin
  kopyasında terfi aracı provası yok, önceki paketle dosya dosya karşılaştırma
  yok, yayımlayıcının kendi testi çalıştırılmadı. Her sürüm notlarının
  "Yayımlama kaydı" bunları sayar.
- **Kurulu paneller (sahibin bildirimi, iki ekran görüntüsü, yaklaşık 09:30Z).**
  Sahip iki güncellemeyi de panelin kendi güncelleme ekranından başlattı. İki
  sunucu da önceki sürümünden doğrudan alpha.89'a geçti (sıra tabanı buna izin
  verir): Frankfurt alpha.87'den, Boston bildirilmeyen bir sürümden (alpha.85 ya
  da sonrası). Hiçbir sunucu alpha.88'i çalıştırmadı. İkisi de geçerli sürüm
  v0.1.0-alpha.89'u, `ac36fccf4e42…` commit'ini ve beş tamamlanmış adımlı bir
  kartı gösterir. Güncelleme önceki sürümün sayfasında çalıştığı için yeniden
  başlama sırasındaki canlı adım görünümü (ilke 6: ilerleme erişimden bağımsız
  gösterilir) görülmedi; ilk kez bir sonraki güncellemede, alpha.89'dan görülür.
  alpha.88 tasarımının kaydettiği yeniden başlama ölçümü ve Agent'ın ilerleme
  okuması bu bildirimle doğrulanmış değildir. Bildirilmeyen: lisans sayfası,
  Agent'ın sürümü, Frankfurt'un kurulum son adımı, Boston'un "Bu sunucunun
  kurulumunu genişletin" seçeneği, `postconf -n`. Bu girdi hiçbir iş için kabul
  kanıtı değildir.
- **Şema ya da sürüm geçişi.** Yok: ikisinde de şema 44; sürüm sırası 87'den
  88'e ve 88'den 89'a sürüm hazırlıklarında (`7231afdbf` ve alpha.89 hazırlığı)
  geçti. **Kurtarma davranışı.** Değişmez. Sahibin 16 Ekim 2026 talimatıyla
  gerçek sistem kaydı yok.
- **Açık.** alpha.88 ve alpha.89 aday girdilerinin açık bıraktığı her şey; bunlar
  arasında: Agent'ın ilerleme okuması, taban zaman damgası ve yeniden başlama
  ölçümü gerçek bir güncellemede gözlenmedi; canlı adım görünümü henüz
  görülmedi; aynı sürümün yeniden denenmesi doğrulama sınırını bildirmez; ve
  Frankfurt'un sayfasında iyi bir "yeni güncelleme yok" durumunun uyarı
  simgesiyle çizilmesi D-033 maddesi.

### v0.1.0-alpha.90 adayı (alpha.89'dan beri bir D-033 arayüz düzeltmesi; D-024; D-033; 2026-10-16)

- **Değişiklik.** Güncelleme kartı, yeni güncelleme bulamayan denetimi onay olarak ("En son sürümü kullanıyorsunuz.", onay işareti), bulunan güncellemeyi ve süren hazırlık okumasını nötr olarak çizer; uyarı işareti okunamayan denetim, hazır olmayan sunucu, başlatılamayan güncelleme ve daha önce başarısız olan deneme için kalır. Yalnız arayüz; sürüm sırası 89'dan 90'a geçer. **Hiçbir P0 işi kapanmaz ya da ilerlemez**; P0.1 ile P0.5 kısmi kalır.
- **Şema ve kurtarma.** Şema 44, geçiş yok; kurtarma davranışı değişmez. Sahibin 16 Ekim 2026 talimatıyla gerçek sistem kanıtı yok.
- **Açık.** alpha.88 ve alpha.89 girdilerinin açık bıraktığı her şey açık kalır; canlı adım görünümü ve yeniden başlama ölçümü ilk kez alpha.89'dan güncellemede gözlenir. Bkz. [sürüm notları](RELEASE-NOTES-v0.1.0-alpha.90.tr.md).

### v0.1.0-alpha.91 adayı (ikinci sunucu tam eş olarak, 2. bölüm: boşluk 4, 5 ve 6; D-022; D-024; D-033; 16 Ekim 2026)

- **Değişiklik.** Altyapı bölgesi birincide kayıt düzenleyicisiyle bir Alan adları girdisi olarak listelenir (`/api/v1/dns/infrastructure-zones` altında yönetici yolları; kurulumun oluşturduğu kayıtlar `managed_by` kurulumdur ve değiştirmek `INFRASTRUCTURE_DNS_RECORD_MANAGED_BY_SETUP` ile reddedilir); birincinin planına eşin posta sunucusu adı eklenir; ikincil, ana makine kaydını var olan yetkili uzak DNS bağlantısı üzerinden birinciden kurulum adımı başına bir kez ister ve bağlantı yoksa ya da ret varsa elle girilecek kesin kaydı gösterir. **Hiçbir P0 işi kapanmaz ya da ilerlemez**; P0.1 ile P0.5 kısmi kalır.
- **Şema ve kurtarma.** Şema 44, geçiş yok. Yeni `panel_settings` anahtarları (`remote_dns_host_record:<zone>:<name>:<type>`, `server_setup_peer_host_record:<request id>`) ve JSON alanları eklemelidir; eski plan kimliğini korur. Uzak DNS alıcısında tek yeni makine ucu, `POST /api/v1/dns/remote/receiver/host-record`, bağlantının var olan makine kimlik bilgisini kullanır; asla üzerine yazmaz, her DNS yayımıyla aynı kilitler altında çalışır ve denetim kaydına yazılır. Kurtarma davranışı değişmez. Bölge kopyalaması yerel birincil/ikincil aktarım olarak kalır ve bu uca bağlı değildir (D-022); eksik bir birincil ya da bağlantı durmuş bir hizmet değil, elle girilecek kayıt bırakır.
- **Kanıt.** Bileşen, bağlı ve Go testleri (`go test ./cmd/panel` 1581 üst düzey test geçti, 6 atlandı, 1687 alt test geçti; web 1534 / 1534, alpha.90 birleştirmesinden önce) ve bir sahte tarayıcı toplu denemesi; sahibin 16 Ekim 2026 talimatıyla gerçek sistem kaydı yok; kurulu hiçbir sunucuda ölçüm yok.
- **Açık.** alpha.88, alpha.89 ve alpha.90 girdilerinin açık bıraktığı her şey açık kalır; otomatik kayıt, iki kurulu panel arasındaki kanalı gerektirir ve bu kanal gözlenmemiştir. Bkz. [sürüm notları](RELEASE-NOTES-v0.1.0-alpha.91.tr.md).

### v0.1.0-alpha.92 adayı (Certbot yenilemesi güncelleme boyunca sahibin iş yükü kalır; kurtarma ekranı; D-022; D-024; D-025; D-033; 16 Ekim 2026)

- **İlke (D-025, yerel hizmet sahipliği).** Güncelleme yalnız kendine ait olanı, yenileme zamanlayıcılarının zamanlamasını duraklatır ve geri verir; sahibin yenileme hizmetini asla durdurmaz, başlatmaz, sıfırlamaz. Geri yüklenen zamanlayıcının başlattığı, zaten süren ya da güncellemeden önce başarısız olmuş bir çalışma sahibin sonucudur, güncelleme hatası değildir. Olay: Frankfurt'un 16 Ekim 2026 güncellemesi (alpha.89'dan alpha.90'a) "Certbot renewal scheduler state could not be restored" ile durdu; `certbot.timer` (Persistent=true) yeniden açılınca telafi yenilemesi hemen başlamıştı.
- **Değişiklik.** `deploy/panel-tls-snapshot.sh`: duraklatma zamanlayıcıları durdurur ve çalışan bir yenilemeyi salt-okur bekler (hizmet başına en çok 180 sn); geri yükleme zamanlayıcılara yükleme, etkinleştirme ve etkinlik durumunu verir ve tanımlarını denetler, hizmetlere yalnız etkinleştirme durumunu verir ve zamanlayıcı açılınca bir yenilemenin başlayıp başlamadığını günlüğe yazar (öncesi ve sonrası çalışma kimliği); TLS kaydı başarısız bir yenileme hizmetini kabul eder. `update.sh`: yalnız zamanlayıcının kaldığı ileri aşama `update_finishing_scheduler` bildirir (tipli yan dosya `celikpanel-recovery-failure/v1`). Panel: kurtarma başarısız bir işleme sahipken güncelleme planında ek `retrying` adımı, kurtarma doğruladığında bütün adımlar tamam. Web: kurtarma işleme sahipken sakin "Güncelleme tamamlanıyor", kurtarmayla gelen başarı sayfada ve kartta "güncellendi" olarak (tarayıcı kaydının ek `recovered` işareti), kırmızı yalnız sahibin işlem yapması gerektiğinde, sunucunun satırı "Ayrıntılar"ın içinde, temiz kopyalanan yapı satırı. **Hiçbir P0 işi kapanmaz ya da ilerlemez**; P0.1–P0.5 kısmi kalır.
- **Şema ve kurtarma.** Şema 44, geçiş yok; güncelleme anlık görüntü biçimi değişmedi (başarısız yenileme hizmeti `inactive`, yani çalışmıyor olarak kaydedilir). Zamanlayıcı geri yüklemesini tekrarlayan bir kurtarma denemesi, önceki denemenin zamanlayıcı açılışıyla başlayan yenilemeyi durdurmak yerine bitmesini bekler; başarısız bir yenileme hizmeti artık her denemeyi başarısız kılmaz. 180 sn sınırını aşan bir yenileme duraklatmayı reddeder (güncelleme bir şey değiştirmeden durur ya da kurtarma yeniden dener); asla kesilmez.
- **Kanıt.** systemctl yerine geçen yerel birimlere benzer işlevle ve negatif kontrollerle sözleşme testleri (önceki yardımcı Frankfurt'un satırını yeniden üretir): `deploy/test-panel-tls-snapshot-contract.sh`, `deploy/test-recovery-renewal-pause-contract.sh`, `deploy/test-update-failure-report.sh`. Değişen betikleri okuyan 38 kabuk sözleşmesinden 34'ü Windows çalışma ağacı bağlamasında geçer; üçü aynı commit'in LF dışa aktarımından geçer (çalışma ağacının CRLF kopyası ve bağlamanın hızı orada başarısızlığa ya da zaman aşımına yol açtı) ve biri önce `make dns-owner-tools` gerektirir. Go: `./cmd/panel` 1583 üst düzey test geçti, 6 atlandı; `./cmd/recovery` 185 geçti; `./internal/recoveryobs` 22 geçti, 1 atlandı (1911 alt test); `./cmd/agent/...` 1805 geçti, 29 atlandı, 2838 alt test (temiz bağlama ad alanı). Web 1551 / 1551; üretim yapısı ve paket bütçesi geçer. Yerel laboratuvar kaydı [set19](../deploy/e2e/release-recovery/evidence/set19-20261016/README.md): güncellemenin kendi zamanlayıcı açılışı yenilemeyi başlattı ve güncelleme `previous_failure=none` ile `update_verified` bitti; yenileme hizmeti güncellemeden önce başarısızken güncelleme aynı biçimde bitti ve hizmet başarısız kaldı; sayfa hiçbir zaman uyarı ya da kırmızı çizmedi. Kurulu bir sunucuda hiçbir şey ölçülmedi.
- **Açık.** Sakin görünümü çalışan sürümün sayfası çizer; ilk kez alpha.92'den başlayan güncellemelerde görülür; yardımcıları paylaşan geri alma yolları yalnız sözleşme testleriyle sınandı; Frankfurt güncellemesinin kaydı kapatılmış bir tarayıcı onun için "güncellendi" kartı tutmaz; alpha.88–alpha.91 girdilerinin açık bıraktığı her şey açık kalır. Bkz. [sürüm notları](RELEASE-NOTES-v0.1.0-alpha.92.tr.md).

### v0.1.0-alpha.90, v0.1.0-alpha.91 (etiketlendi, portalda yok) ve v0.1.0-alpha.92'nin yayımlanması (yayımda kod değişikliği yok; ilke 2 ve 6; D-022; D-024; D-025 yerel hizmet sahipliği; D-033; 2026-10-16)

D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş ya
da başarılı değildir) ve 6 (hazır olma, ilerleme ve erişim birbirinden bağımsız
kalır), ve alpha.92 aday girdisinin andığı yerel hizmet sahipliği ilkesi; D-022;
D-024; D-033. **Hiçbir P0 işi kapanmaz ya da ilerlemez.** P0.1–P0.5 kısmi kalır
ve her açık kabul işi açık kalır. Bu girdi üç sürümü ve sahibin iki güncellemeye
ilişkin bildirimlerini kaydeder; kod, şema ya da kurtarma davranışını
değiştirmez. 2026-10-16, içindeki her şeyin saat tarihidir.

- **Yayımlama.** Bütün adımları sürümü hazırlayan kişi yaptı, sahibin 15 Ekim
  2026 talimatı uyarınca; kurulu panel güncellemelerini yalnız sahip yaptı.
  v0.1.0-alpha.90: #220 numaralı çekme isteği
  `1743ac69edb0e5723dc60d992b53094dcc4b1431` olarak squash ile birleştirildi
  (ağaç `bbfa5305cc8c5b6bb4a34a2e640633582dc7534b`); `main` koşusu başarılı;
  değişken 89'dan 90'a; açıklamalı etiket (nesne
  `9c98483d71b4a747f522f87c476f22125868bca7`); etiket koşusu başarılı; sürüm
  2026-10-16T14:42:18Z; arşiv SHA-256
  `3719aba4f60b3eb3da0762b2d1c57302b628cdb6c958d72c2a5ac0430e2ff3e1`, 66.194.918
  bayt; portal yayımlandı ve 14:51:50Z'de dışarıdan okundu.
  v0.1.0-alpha.91: #221 numaralı çekme isteği
  `356109b532b9d0d0df5dd31fc19e9932918a9648` olarak squash ile birleştirildi;
  `main` koşusu başarılı; değişken 90'dan 91'e; etiket; etiket koşusu başarılı;
  sürüm 2026-10-16T15:48:29Z; **bilerek portala konmadı**, çünkü aşağıdaki
  Frankfurt olayı güncelleyici kusurunun onda da olduğunu gösterdi; dosya
  denetimi ve portal paketi yok. v0.1.0-alpha.92: #222 numaralı çekme isteği
  `961f2cb2fcaeb48c08fc58828d15fe0b231e1e1a` olarak squash ile birleştirildi
  (ağaç `091d5fb23cb16cbd217c8c1191033185a7d50b81`; ilk CI koşusu, çevrimdışı
  deneme düzeneğinin yansıtılmış kod listelerinde `update_finishing_scheduler`
  olmadığı için başarısız oldu, `5f662635f` ile düzeltildi, sonra 24 işin 24'ü);
  `main` koşusu başarılı; değişken 91'den 92'ye; açıklamalı etiket (nesne
  `16a8a961aa9f06948902e4c972c4ce6603cc50fc`); etiket koşusu başarılı; sürüm
  2026-10-16T18:51:22Z; arşiv SHA-256
  `3e243da119a252988df80745d77f3e500b6856c60717fa4b2b8f94e1e54e4795`, 66.240.132
  bayt; `update.sh` ve `deploy/panel-tls-snapshot.sh` yeni kodu içerir; portal
  `-PreviousVersion v0.1.0-alpha.90` ile yayımlandı (canlı portal alpha.91'i hiç
  sunmadı) ve 18:59:09Z'de dışarıdan okundu. Dosyaları ve portal paketlerini
  hazırlayan kişi bir indirmeden denetledi; hazırlayan kişi bildirdi, burada bir
  dosyada kayıtlı değil. Önceki yayımlama sınırları kalkmış olarak
  bildirilmedi. Her sürüm notlarının "Yayımlama kaydı" bunları sayar.
- **Kurulu paneller, alpha.89'dan alpha.90'a (sahibin ekran görüntüleri).**
  Boston temiz güncellendi. Frankfurt'un güncellemesi T+01:23'te kırmızı çarpı
  ve sunucunun ham satırı "Certbot renewal scheduler state could not be
  restored" gösterdi, T+01:39'da aynı işlem için "Güncelleme doğrulandı":
  güncelleyici öldükten 16 sn sonra sunucunun kendi kurtarması güncellemeyi
  bitirdi (ilke 2: hatayı sayfa değil sunucu doğruladı ve son duruma sahip
  hiçbir işlem yapmadan ulaşıldı). Bu, alpha.92 aday girdisinin düzelttiği olaydır
  (D-025 yerel hizmet sahipliği: güncelleme, geri yüklenen zamanlayıcının
  başlattığı bir yenilemeyi kendi hatası saymamalıdır). Yanında gözlenenler:
  tarayıcı sert yeniden yüklemeye kadar alpha.89 arayüzünü korudu (neden
  araştırılmadı); yeniden yüklemeden sonra güncelleme kurtarma kaydı üzerinden
  bittiği için "güncellendi" kartı yoktu; kart kopyalanınca kısa ve tam yapı
  kimliği yapışık yapıştı. Canlı adım görünümü görüldü diye bildirilmedi
  (ilke 6).
- **Kurulu paneller, alpha.90'dan alpha.92'ye (sahibin ekran görüntüleri,
  yaklaşık 19:10Z).** İki sunucu da sürümü, commit `961f2cb2fcae…`'yi, kenar
  çubuğundaki build'i ve beş tamamlanmış adımlı "v0.1.0-alpha.92 sürümüne
  güncellendi" kartını gösterir; Frankfurt da, hata ve kurtarma olmadan. Her
  sunucuda bir güncelleme: yenileme düzeltmesinin kabulü değildir (Frankfurt'ta
  bir telafi yenilemesinin başlayıp başlamadığı bildirilmedi) ve sakin
  "Güncelleme tamamlanıyor" görünümü ilk kez bir sunucu alpha.92'den
  güncellenirken görülür. Bildirilmeyen: güncelleme sırasındaki canlı adım
  görünümü, Frankfurt'un Alan adları'ndaki altyapı bölgesi satırı, Boston'un eş
  sunucu kaydıyla posta genişletmesi, lisans sayfası, Agent'ın sürümü,
  `postconf -n`. Bu girdi hiçbir iş için kabul kanıtı değildir.
- **Şema ya da sürüm geçişi.** Yok: üçünde de şema 44; sürüm sırası sürüm
  hazırlıklarında 89'dan 90'a, 90'dan 91'e ve 91'den 92'ye geçti. **Kurtarma
  davranışı.** Yayımla değişmez. Sahibin 16 Ekim 2026 talimatıyla alpha.90 ve
  alpha.91 için gerçek sistem kaydı yok; alpha.92'nin kendi kodunu set19 (bir
  laboratuvar kaydı) ölçtü.
- **Açık.** alpha.90, alpha.91 ve alpha.92 aday girdilerinin açık bıraktığı her
  şey; bunlar arasında: canlı adım görünümü henüz görüldü diye bildirilmedi;
  sakin "Güncelleme tamamlanıyor" görünümü ilk kez alpha.92'den güncellemede
  görülür; bir güncellemeden sonra önceki arayüzü koruyan tarayıcı ve kaydı
  kapanmış bir tarayıcıda kurtarmayla biten güncellemeden sonra eksik kart;
  değiştirilen yardımcıları paylaşan geri alma yolları yalnız sözleşme testleriyle
  denendi; ikinci sunucu işi (alpha.91 kodu, alpha.92 ile teslim) kurulu bir
  sunucudan bildirilmedi.

### v0.1.0-alpha.93 adayı (alpha.92'deki kurulu sunuculardan altı küçük düzeltme; D-024; D-032; D-033; 16 Ekim 2026)

- **Değişiklik.** Tamamlanmış bir posta profili, onun bütün bileşenlerini içeren başka bir profil aynı taramada doğrulanmışsa doğrulanmış sayılır (Webmail ile Spam Korumalı Posta doğrulanmışken Frankfurt'ta Temel Posta Onar istiyordu); yalnız bileşen durumu yine kanıt değildir ve kendi son denemesi süren ya da başarısız olan profil durumunu korur. Bir posta profili yalnız posta bileşenleriyle (Postfix, Dovecot, Rspamd, Roundcube) kurulu sayılır; böylece Boston'da yalnız Nginx artık "Kısmen kurulu" okunmaz. Sayfa "Web postayı onar"ı olağan bir eylem olarak çizer, doğrulanmış postayı düz sözle söyler, Son etkinlikte posta profillerini adıyla anar ve sayıları doğru söyler. **Hiçbir P0 işi kapanmaz ya da ilerlemez**; P0.1–P0.5 kısmi kalır.
- **Şema ve kurtarma.** Şema 44, geçiş yok; kurtarma davranışı değişmedi; yeni tipli hata ya da uyarı kodu yok. Yönetilen hizmetler yanıtı artık kendi `latest_attempt_status` değeri `none` olan `verified: true` bir posta profili taşıyabilir; paketlenmiş sayfanın kapalı çözücüsü bunu kabul eder ve kendi denemesi süren ya da başarısız olan doğrulanmış profili yine reddeder.
- **Kanıt ve açık.** Go `./cmd/panel/...`: vet temiz; 1585 üst düzey test geçer, 6 atlanır, 1696 alt test geçer; iki yeni test ve karşı denetimleri (makbuz yok, doğrulanmamış makbuz, Temel Posta'nın süren ya da başarısız kendi denemesi, taramada hazır olmayan büyük profil, tek yönlü ilişki; yalnız web parçaları için denetim olarak Roundcube ve Postfix). Web 1558/1558 (yeni bir test dosyası ve Web postayı onar tonu için bağlanmış bir Bileşenler testi); `tsc --noEmit` ile paket bütçeli üretim derlemesi geçer. Sahibin 16 Ekim 2026 talimatıyla gerçek sistem kaydı yok; kurulu bir sunucuda hiçbir şey ölçülmedi. Düzeltmeler sahip alpha.93'e panelin kendi güncelleme ekranından geçtikten sonra görülür; alpha.88–alpha.92 girdilerinin açık bıraktığı her şey açık kalır. Bkz. [sürüm notları](RELEASE-NOTES-v0.1.0-alpha.93.tr.md).

### v0.1.0-alpha.93'ün yayımlanması (yayımda kod değişikliği yok; ilke 2 ve 6; D-022; D-024; D-025; D-033; 2026-10-16)

D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş ya
da başarılı değildir) ve 6 (hazır olma, ilerleme ve erişim birbirinden bağımsız
kalır); D-022; D-024; D-033. **Hiçbir P0 işi kapanmaz ya da ilerlemez.**
P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi tek bir sürümü
kaydeder; kod, şema ya da kurtarma davranışını değiştirmez. 2026-10-16, içindeki
her şeyin saat tarihidir.

- **Yayımlama.** Bütün adımları sürümü hazırlayan kişi yaptı, sahibin kalıcı
  talimatı uyarınca; kurulu panel güncellemelerini yalnız sahip yapar. #224
  numaralı çekme isteği `0897ee9238bdfee295149adfe8b16968dd6fe0de` olarak
  birleştirildi; `v0.1.0-alpha.93` açıklamalı etiketi (nesne
  `c64b60021c3fc6b6bb506e99bdaf6b1354f531cf`, ağaç
  `7b18e5252045eef74264a946d41efcbbc927b545`); 2026-10-16T22:04:09Z'de altı
  dosyalı ön sürüm; arşiv SHA-256
  `887fbe30a29c6fa364bfafc44ec676414c32e41758417738ff4cecc287f9fc39`, 66.240.206
  bayt; manifest sıra 93 ve doğrulanan bir imza (aynı anahtar); `get.sh` 93'ü
  sabitler; politika 92'den sonra 93. Portal paketi (SHA-256
  `b27504acc26d7c291d7e0ec3ebfb051ac04996b27af65e78e99c3a0ea934f83c`, iki kez aynı
  derlendi) önceki v0.1.0-alpha.92 ile yayımlandı: committed, genel doğrulama 26
  istekten 26'sı, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`, ardından dışarıdan
  okundu. Hazırlayan kişi bir WSL konuğunda bir indirmeden denetledi; hazırlayan
  kişi bildirdi, burada bir dosyada kayıtlı değil.
- **Sürüm zincirinde bir olay; hiçbir sürümü etkilemedi.** Zincirin ilk koşusu,
  çekme isteğinin birleştirmesi çakışma yüzünden reddedildikten sonra betik devam
  ettiği için yanlış commit'i etiketledi; CI'ın politika koruması etiketi
  ("tag does not match policy version") henüz hiçbir sürüm ya da dosya yokken
  reddetti (ilke 2: etiketin yanlış olduğuna betiğin kanaati değil koruma karar
  verdi). Etiket silindi ve betik artık çekme isteği birleştirilmemişse, `main`
  onun birleştirme commit'ine eşit değilse ya da `main`'in politika sürümü
  etiketle aynı değilse durur. Bu, ürüne değil sürüm araçlarına yapılmış bir
  düzeltmedir ve hiçbir kurulu sunucu hakkında kanıt değildir.
- **Gerçek sistem kaydı.** Yayım için yok; alpha.93 için de yok, sahibin 16 Ekim
  2026 talimatıyla. alpha.93'ün kodunu yalnız bileşen ve bağlanmış testler
  kapsar (yukarıdaki aday girdisine bakın).
- **Kurulu paneller.** Boston ve Frankfurt bu yazılırken alpha.92'deydi; sahip
  henüz ikisini de alpha.93'e güncellememişti. Kurulu bir sunucudan hiçbir şey
  kaydedilmedi ve çıkarılmamalıdır (ilke 6: bir sürümün yayımlanması hiçbir
  sunucunun durumu değildir).
- **Şema ya da sürüm geçişi.** Yok: şema 44; sürüm sırası sürüm hazırlığında
  92'den 93'e geçti. **Kurtarma davranışı.** Yayımla ve alpha.93 ile değişmez.
- **Açık.** alpha.93 aday girdisinin ve alpha.90–alpha.92 girdilerinin açık
  bıraktığı her şey; bunlar arasında: altı düzeltme henüz bir kurulu sunucuda
  görülmedi; sakin "Güncelleme tamamlanıyor" görünümü ilk kez alpha.92'den
  güncellemede görülür; canlı adım görünümü görüldü diye bildirilmedi;
  değiştirilen yardımcıları paylaşan geri alma yolları yalnız sözleşme testleriyle
  denendi.

### v0.1.0-alpha.94 adayı (hazır paketler ve Bileşenler renk düzeltmeleri; D-034; D-024; D-033; 17 Ekim 2026)

- **Değişiklik.** Hazır paketler (D-034): Panel'deki bir kayıt (`cmd/panel/bundles.go`) her paketin durumunu aynı bileşen taramasından ve posta profillerinden türetir ve yönetilen hizmetler yanıtına eklemeli `bundles` alanı olarak ekler. Bileşenler her kategori için bir şerit çizer; bir veritabanı ya da web paketi eksik bileşenlerini olağan bileşen kurulumuyla, birer işlem olarak kurar; her biri, ancak öncekinin işlemi, yani bu adımın kendi işlemi taze bir taramayla bittikten sonra ve sayfanın değişiklik kapısı yeniden okunduktan sonra gönderilir; bir hata, bu adımın olmayan bir işlem ya da kapalı bir kapı sırayı nedeniyle durdurur ve yalnız sahibin Devam et'i sürdürür. Bir posta paketinin eylemi Onar'dır (profil kurulumu, değişmeden); bir veritabanı ya da web paketinin Doğrula'sı yalnız okur. Posta hataları ve uyarıları şeritte ve Posta paketleri kartının yerini alan Pano'nun salt okunur Hazır paketler kartında yeniden söylenir. Bileşenler renk düzeltmeleri yalnız çizimi değiştirir. **Hiçbir P0 işi kapanmaz ya da ilerlemez**; P0.1–P0.5 kısmi kalır.
- **Şema ve kurtarma.** Şema 44, geçiş yok; yeni Agent iş türü, işlem türü ya da tipli hata kodu yok; güncelleyici, geri alma ve kurtarma yollarına dokunulmadı, bu yüzden bu sürüm için yerel kayıt gerekmez (ve sahibin 16 Ekim 2026 talimatıyla yapılmadı). Posta profillerinin engelleyen denetimleri ve hazırlığı davranış değişikliği olmadan ortak yardımcılara taşındı (posta profili görünümü testleri değişmeden geçer; eski posta kartlarının ön yüz kaynak sözleşmesi şerit için yeniden yazıldı). Bir sıra yalnız sayfanın belleğinde yaşar: yeniden yükleme ya da kaybolan bir sayfa bileşenleri işlemlerin bıraktığı gibi bırakır ve paket o zaman yalnız kurulacak eksik parçalarla yeniden sunulur; işlem izleyicinin uçuştaki bir işlemi kendi kurtarması değişmedi.
- **Kanıt ve açık.** Go `./cmd/panel/` ve `./internal/...` (66 paket): vet ve gofmt temiz; 2844 üst düzey test geçer, 42 atlanır, 4278 alt test geçer, hiçbiri başarısız değil; `./cmd/panel/` içinde 1594 üst düzey test geçer, 6 atlanır (dokuz yeni hazır paket testi; posta profili görünüm testleri değişmeden geçer). Web 1582 / 1582; paket sözlerinin Panel'in kod listesine karşı bir sözleşme testi, yola göre çözücü ve şeridin seçimleri, ve durumların, Onar ile Doğrula'nın, Apache ayrımının, kurulu görünümün ve bir yedek izleyici üzerinden sıranın bağlanmış testleri (birer birer adım; taze tarama olmadan adım yok; bir hata, başka bir ekranın işlemi ve kapalı bir kapı sırayı ayrı ayrı durdurur; yeniden yüklemeden sonra devam yok); `tsc --noEmit` ile paket bütçeli üretim derlemesi geçer. Tarayıcı turu 19 yalnız taklit üzerinde. Kurulu bir sunucuda hiçbir şey ölçülmedi; sıra gerçek bir Agent'a karşı çalışmadı; alpha.88–alpha.93 girdilerinin açık bıraktığı her şey açık kalır. Bkz. [sürüm notları](RELEASE-NOTES-v0.1.0-alpha.94.tr.md).

### v0.1.0-alpha.94'ün yayımlanması (yayımda kod değişikliği yok; ilke 2 ve 6; D-022; D-024; D-025; D-034; 2026-10-17)

D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş ya
da başarılı değildir) ve 6 (hazır olma, ilerleme ve erişim birbirinden bağımsız
kalır); D-022; D-024; D-034. **Hiçbir P0 işi kapanmaz ya da ilerlemez.**
P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi tek bir sürümü
kaydeder; kod, şema ya da kurtarma davranışını değiştirmez. 2026-10-17, içindeki
her şeyin saat tarihidir.

- **Yayımlama.** Bütün adımları sürümü hazırlayan kişi yaptı, sahibin kalıcı
  talimatı uyarınca; kurulu panel güncellemelerini yalnız sahip yapar. #226
  numaralı çekme isteği `d506a05e8c003dffee8de2e1268402865520bd6b` olarak
  birleştirildi; sürüm sırası değişkeni etiketlemeden önce 93'ten 94'e geçti;
  `main` koşusu ve etiket koşusu başarılı oldu; `v0.1.0-alpha.94` açıklamalı
  etiketi (nesne `d17aa39f13568a6254eeb5f1ab271eccff5eb5be`, ağaç
  `7c1fd69a4dd1c43953037a344f7850dc150922b6`); 2026-10-17T00:30:13Z'de altı
  dosyalı ön sürüm; arşiv SHA-256
  `bec3c015317fecc226d0a282ecf7e30547e305a621e7fa70943947c6ef0a6788`, 66.259.323
  bayt; manifest sıra 94 ve doğrulanan bir imza (aynı anahtar); `get.sh` 94'ü
  sabitler; politika 93'ten sonra 94. Portal paketi (SHA-256
  `b493b72b09e49301fdce059a52ad2d0b92f892dd0e82c1ce1f1550c4b6dcf215`, iki kez aynı
  derlendi) yaklaşık 00:48Z'de önceki v0.1.0-alpha.93 ile yayımlandı: committed,
  genel doğrulama 26 istekten 26'sı, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`,
  ardından dışarıdan okundu. Hazırlayan kişi bir WSL konuğunda bir indirmeden
  denetledi; hazırlayan kişi bildirdi, burada bir dosyada kayıtlı değil. Sürüm
  zinciri temiz çalıştı; olay yok.
- **Gerçek sistem kaydı.** Yayım için yok; alpha.94 için de yok, sahibin 16 Ekim
  2026 talimatıyla. alpha.94'ün kodunu yalnız bileşen ve bağlanmış testler
  kapsar (yukarıdaki aday girdisine bakın).
- **Kurulu paneller.** Boston ve Frankfurt bu yazılırken alpha.92'deydi; sahip
  henüz ikisini de güncellememişti ve alpha.93'e güncellediğini de bildirmemişti.
  alpha.93 ya da alpha.94 için kurulu bir sunucudan hiçbir şey kaydedilmedi ve
  çıkarılmamalıdır (ilke 6: bir sürümün yayımlanması hiçbir sunucunun durumu
  değildir).
- **Şema ya da sürüm geçişi.** Yok: şema 44; sürüm sırası sürüm hazırlığında
  93'ten 94'e geçti. **Kurtarma davranışı.** Yayımla ve alpha.94 ile değişmez.
- **Açık; incelemede bulundu ve sonraki bir sürüme bırakıldı.** (1) Sayfanın bir
  paketin kurulum adımları arasındaki kapısı, durumun doğrulanamadığını bildiren
  bir işareti bir çizim boyunca kaçırabilir; ana makinenin hazır olma durumu her
  adımdan önce yine taze okunur ve sunucu kabul etmemesi gereken değişikliği
  reddeder (ilke 2: doğrulanmamış işaret o çizim için yok sayılmış olur).
  (2) Bileşenler yolunda Doğrula (bir yeniden tarama) bir kurulum sürerken
  basılabilir ve o zaman "meşgul" reddi alır. (3) Kapı okunurken şerit, henüz
  hiçbir şey gönderilmeden "kuruluyor" der (kısa süre). Üçü de bir P0 işini
  değiştirmez.
- **Açık; devreden.** alpha.94 aday girdisinin ve alpha.90–alpha.93 girdilerinin
  açık bıraktığı her şey; bunlar arasında: paket sırası gerçek bir Agent'a karşı
  çalışmadı; hazır paketler, Pano kartı ve renkler henüz bir kurulu sunucuda
  görülmedi; sakin "Güncelleme tamamlanıyor" görünümü ilk kez alpha.92'den
  güncellemede görülür; canlı adım görünümü görüldü diye bildirilmedi;
  değiştirilen yardımcıları paylaşan geri alma yolları yalnız sözleşme testleriyle
  denendi.

### v0.1.0-alpha.95 adayı (her sunucuda tek hazır paket listesi ve alpha.94'ün açık üç inceleme maddesi; ilke 2, 3 ve 6; D-034 değişikliği; D-024; D-033; 17 Ekim 2026)

- **Etkilenen ilkeler ve P0 alanı.** D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: sahibin gördüğü durum, taramanın ve Panel'in paket durumlarının ortaya koyduğudur; bilinmeyen, yok, kurulu değil ya da sıfır değildir; bu yüzden eski bir tarama tek soluk satırdır ve kimsenin almadığı bir sayı çizgi kalır), ilke 3 (güvensiz eylem gerçek sınırında durdurulur: bir paketin adımları arasındaki kapı ve Doğrula üzerindeki tutma) ve ilke 6 (hazırlık, ilerleme ve erişim bağımsız kalır: Pano kartı ve çipler tek kuralla sayar ve bir yoklama asla değişiklik başlatmaz). P0.1/P0.2 alanı (doğru, uygulanabilir durum). **Hiçbir P0 işi kapanmaz ya da ilerlemez**; P0.1–P0.5 kısmi kalır.
- **Değişiklik.** (1) Şerit, her sunucuda aynı hazır paketleri aynı kayıt sırasıyla, her çipte bir durumla çizer (alpha.94'ün "kurulu satır ve en çok bir öneri daha" kuralı geri çekildi) ve Pano kartı çiplerin çizildiği gibi sayar (eklentiler dahil kaydın her girdisi; "kurulabilir" kurulabilir ya da kısmi demektir; engelli hariç; "içinde" kurulu ve doğrulanmış sayılır). (2) alpha.94'ün açık üç inceleme maddesi kapandı: bir paketin kurulum adımları arasındaki kapı, doğrulanmamış durum bayrağını değiştiği anda eşzamanlı ayarlanan bir referans üzerinden, ana makinenin hazırlık okumasından önce ve sonra okur (ilke 2: bayrak bir çizim için yok sayılmaz); bir bileşen paketinin Doğrula'sı, bir bileşen işlemi sürerken (kilitli izleyici, etkin bir paket sırası ya da ana makinenin `panel_operation_active` veya `agent_mutation_active` bildirmesi) nedeni gösterilerek tutulur ve değişiklikler başka nedenlerle tutulurken yalnız okuduğu için kullanılabilir kalır (ilke 3); çip, kurulum isteği kabul edilene kadar "X kurulmadan önce sunucu denetleniyor…" der, "X kuruluyor" yalnız sonra (ilke 6: ilerleme var olmadan iddia edilmez). (3) Roundcube kalıntıları: soluk bir not ve Agent'ın silme yollarını ve asla dokunulmayanları sıralayan bir onay penceresiyle nötr bir "Kalıntıları temizle…" düğmesi; Bileşenler satırında yalnız Panel'in kendi denetim kaydı yarım kalmış bir Roundcube kurulumu ya da kaldırması gösterdiğinde (eklemeli yük alanı `webmail_cleanup`) ya da webmail profilinin son denemesi başarısız olduğunda sunulur, Roundcube'un kendi sayfasında ise her zaman; Panel bunun için bir Agent okuması olmadığından dosyaların diskte kalıp kalmadığını iddia etmez. (4) Yalnız çizim: satır eylemi simgeleri ve Durdur simgesi, önkoşul rozetleri, kenar çubuğu sayıları, Pano'nun hâlâ her okumanın yanıtlanmasını ve taze bir bileşen taraması isteyen "dikkat gerektiren bir şey yok" cümlesi ve Pano kutusu ile kenar çubuğu rozetinin artık paylaştığı Alan adları sayısı (`domainsCount`: alan adları artı bağımsız altyapı DNS bölgeleri; sayı yalnız iki okuma da yanıtlandığında, okunmayan bölge listesi için "alan adları + 0" değil bilinmeyen), böylece kutu, rozet ve sayfa uyuşur. Sürümler: okunana bir değişiklik yok; çizgilerden oluşan masaüstü sütunu kaldırıldı ve bir sürüm yalnız tarama onu bildiği yerde gösterilir.
- **Şema, Agent ve kurtarma.** Şema 44, geçiş yok; Agent değişikliği yok; yeni Agent iş türü, işlem türü ya da tipli hata kodu yok; güncelleyici, geri alma ve kurtarma yollarına dokunulmadı, bu yüzden bu sürüm için **gerçek sistem kaydı** gerekmez (ve sahibin 16 Ekim 2026 talimatıyla yapılmadı). Bir sıra yine yalnız sayfanın belleğinde yaşar; yeniden yükleme bileşenleri işlemlerin bıraktığı gibi bırakır ve paket yalnız eksik parçalarla yeniden sunulur. Tarayıcı sahtesi artık sürüm uydurmaz.
- **Kanıt ve açık.** Web testleri: ready-bundles-ui-contract ve ready-bundles-mounted (Boston biçimli ve Frankfurt biçimli bir yük, aynı çipler, Boston'da görünen MariaDB, Frankfurt'ta içinde görünen Temel Posta, nedeniyle engelli bir eklenti, kurulabilir çiplere eşit Pano sayısı, şeritte Onar bağlantısı yok, kurulu çipin Onar ya da Doğrula'lı penceresi, üç inceleme maddesi, kalıntılar penceresi), installed-alpha94-corrections, dashboard-mail-stack-card-contract, service-list-layout-contract, remote-state-mounted-batch3, mail-profile-ui-contract ve service-availability-contract; Go: bundles testi (ana paketinden önce bir eklenti MariaDB ya da PostgreSQL ister) ve posta profili ön yüz sözleşmesi. Bileşen ve bağlanmış testler gerçek sistem davranışını kanıtlamaz. Kurulu bir sunucuda hiçbir şey ölçülmedi; sıra gerçek bir Agent'a karşı çalışmadı; her bileşen için kurulu paket sürümleri okunmuyor (açık yol haritası işi); Roundcube dosyalarının diskte kalıp kalmadığını Panel göremez (kendi denetim kaydına dayanır); alpha.88–alpha.94 girdilerinin açık bıraktığı her şey açık kalır. Bkz. [sürüm notları](RELEASE-NOTES-v0.1.0-alpha.95.tr.md).
- **Adayın bağımsız incelemesi (17 Ekim 2026).** Bağımsız bir inceleme on sorun buldu; adayda düzeltildiler ve yukarıdaki girdi düzeltilmiş davranışı anlatır. İlke 2 (bilinmeyen, kurulu değil, yok ya da sıfır değildir): "içinde" yalnız, kendisi de kurulu ve doğrulanmış olan ve başarısız ya da süren denemesi bulunmayan içerilen paket için çizilir ve sayılır, aksi halde nedeniyle "doğrulanmadı"; Alan adları sayısı okunmayan bir bölge listesi için asla "alan adları + 0" değildir. İlke 3 (güvensiz eylem gerçek sınırında durdurulur, güvenli olan durdurulmaz): Doğrula, bir bileşen işlemi sürerken tutulur ve `host_lock_busy` ile `package_manager_active` durumunda kullanılabilir kalır, çünkü yeniden tarama ucu yalnız çalışan bir sunucu kurulumunda, etkin bir hizmet işleminde ya da etkin bir Agent değişikliğinde reddeder. İlke 6 (ilerleme var olmadan iddia edilmez): Roundcube kalıntıları sunumu bir tahmine değil, Panel'in kendi kaydına dayanır. On değişiklik: (1) kalıntılar yalnız Panel kaydı ya da başarısız bir webmail denemesiyle sunulur, Roundcube'un kendi sayfasında her zaman; (2) kurulu paket penceresi paketi betimler; (3) çiplerin altındaki satırlar başarısız ya da süren denemeler ve doğrulanmamış ya da kısmen kurulu çiplerdeki uyarılardır, asla "parçalar zaten var"; (4) "içinde" yukarıdaki gibi; (5) tek Alan adları sayısı; (6) doğrulanmamış ve denemesi olan her paket için tek Pano satırı; (7) engelli çip, tam nedenini çiplerin altında gösteren sessiz bir düğmedir; (8) Doğrula yukarıdaki gibi; (9) EN ifadesi "2/3 · installing PHP-FPM", Türkçe ilerleme "n/m bileşen kurulu"; (10) "Kur" diyen bir posta çipi posta penceresini kurulum biçiminde açar. Şema ve sürüm geçişi: yok (şema 44; yük alanı var olan denetim kaydından okunan eklemeli JSON); Agent değişikliği yok; gerçek sistem kaydı yok; kurtarma davranışı değişmedi. son aday ağacındaki kanıt: web `npm test` 1599 geçti, 0 başarısız, `npm run build` başarılı; Go `./cmd/panel/` ve `./internal/...` 7124 geçti, 0 başarısız, 44 atlandı, `go vet ./cmd/panel/` ve gofmt temiz (yeni Go testi webmail_cleanup_record_test); sürüm sözleşmeleri önceki ağaçta geçti ve girdileri değişmedi. Tarayıcı 20. grubu inceleme düzeltmelerinden önce iki kez incelendi ve **onlardan sonra yeniden çalıştırılmadı**. Hâlâ açık: Panel diskteki kalıntıları göremez; kurulu bir sunucuda hiçbir şey ölçülmedi; P0.1–P0.5 kısmi kalır.

### v0.1.0-alpha.95'in yayımlanması (yayımda kod değişikliği yok; ilke 2 ve 6; D-022; D-024; D-025; D-034; 2026-10-17)

D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş ya
da başarılı değildir) ve 6 (hazır olma, ilerleme ve erişim birbirinden bağımsız
kalır); D-022; D-024; D-034. **Hiçbir P0 işi kapanmaz ya da ilerlemez.**
P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi tek bir sürümü
kaydeder; kod, şema ya da kurtarma davranışını değiştirmez. 2026-10-17, içindeki
her şeyin saat tarihidir.

- **Yayımlama.** Bütün adımları sürümü hazırlayan kişi yaptı, sahibin kalıcı
  talimatı uyarınca; kurulu panel güncellemelerini yalnız sahip yapar. Önce iki
  bağımsız inceleme yapıldı (birincisi on sorun buldu, hepsi düzeltildi;
  ikincisi sürümü yayıma hazır buldu). #228 numaralı çekme isteği
  `5f3cb1a2fa336c529740a20e9a543b8ac086dc8d` olarak birleştirildi; sürüm sırası
  değişkeni etiketlemeden önce 94'ten 95'e geçti; `main` koşusu ve etiket koşusu
  başarılı oldu; `v0.1.0-alpha.95` açıklamalı etiketi (nesne
  `44764f09aa74546bb5b5704fabde8bf1930fc803`, ağaç
  `0e9d3c486cae7250c4d4c4d525d50fd37c56920a`); 2026-10-17T11:01:22Z'de altı
  dosyalı ön sürüm; arşiv SHA-256
  `9d9116f3199f453c508a605403cf4e6c63c099145dbef0b98cc402abc0852ef5`, 66.259.462
  bayt; manifest sıra 95 ve doğrulanan bir imza (aynı anahtar); `get.sh` 95'i
  sabitler; politika 94'ten sonra 95. Portal paketi (SHA-256
  `4f11dc01376626e6db9160f4716b65fa044b4084bd9b24991bced6b5a9985ca1`, iki kez aynı
  derlendi) yaklaşık 11:09Z'de önceki v0.1.0-alpha.94 ile yayımlandı: committed,
  genel doğrulama 26 istekten 26'sı, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`,
  ardından dışarıdan okundu. Hazırlayan kişi bir WSL konuğunda bir indirmeden
  denetledi; hazırlayan kişi bildirdi, burada bir dosyada kayıtlı değil. Sürüm
  zinciri temiz çalıştı; olay yok.
- **Gerçek sistem kaydı.** Yayım için yok; alpha.95 için de yok, sahibin 16 Ekim
  2026 talimatıyla ve güncelleyici değişmediği için. alpha.95'in kodunu yalnız
  bileşen ve bağlanmış testler kapsar (yukarıdaki aday girdisine bakın).
- **Kurulu paneller.** Sahip 17 Ekim 2026'da Boston ve Frankfurt'u panelin kendi
  güncelleme ekranından alpha.94'e güncelledi ve Pano ile Bileşenler ekran
  görüntülerini gönderdi (ikisi de yapı `d506a05e8c00`); alpha.95'in düzelttiği
  şey bunlardır (aday girdisine bakın). Boston'un Bileşenler sayfasının bir ekran
  görüntüsü, başlıkları tekrarlanan, birleştirilmiş tam sayfa bir yakalamaydı ve
  sayfa kusuru olarak okunmaz. Kurulu bir sunucuda alpha.95'ten hiçbir şey
  kaydedilmedi ve çıkarılmamalıdır (ilke 6: bir sürümün yayımlanması hiçbir
  sunucunun durumu değildir).
- **Şema ya da sürüm geçişi.** Yok: şema 44; sürüm sırası sürüm hazırlığında
  94'ten 95'e geçti. **Kurtarma davranışı.** Yayımla ve alpha.95 ile değişmez.
  Sürümü hazırlayan kişi yeni Roundcube kaydı okumasını denetim kaydının en yeni
  20.000 girdisiyle sınırladı; bu yüzden bu pencerenin ötesindeki çok eski yarım
  bir kurulum ya da kaldırma o okumayla görülmez (ilke 2: görülmeyen, yok
  demek değildir; Roundcube'un kendi sayfasındaki bağlantı durur).
- **Açık; incelemede bulundu ve sonraki bir sürüme bırakıldı.** (1) Doğrula (bir
  yeniden tarama), ana makinenin paket yöneticisi ya da ana makine kilidi
  meşgulken hâlâ "meşgul" yanıtı alabilir. (2) Başarısız bir Webmail denemesi,
  sonradan temiz bir kaldırma yapılsa bile Roundcube temizleme önerisini satırda
  tutar. (3) Roundcube sayfasındaki temizleme bağlantısı, sayfa yeniden
  yüklenirse onayı yeniden açar. (4) Telefonda pencere düğmeleri 34 piksel
  yüksekliğindedir. (5) Tarayıcı ekran denetimi (20. grup) son inceleme
  düzeltmelerinden sonra yeniden çalıştırılmadı. (6) Her bileşen için kurulu
  paket sürümlerinin okunması açıktır. Hiçbiri bir P0 işini değiştirmez.
- **Açık; devreden.** alpha.95 aday girdisinin ve alpha.90–alpha.94 girdilerinin
  açık bıraktığı her şey; bunlar arasında: paket sırası gerçek bir Agent'a karşı
  çalışmadı; düzeltilmiş hazır paket listesi, Pano kartı, temizleme önerisi ve
  Alan adları sayısı henüz bir kurulu sunucuda görülmedi; canlı adım görünümü
  görüldü diye bildirilmedi; değiştirilen yardımcıları paylaşan geri alma yolları
  yalnız sözleşme testleriyle denendi.

### v0.1.0-alpha.96 adayı (güncelleme keşfi, salt-okur, ve güncelleme ekranı; ilke 2, 3 ve 6; D-035; D-022; D-024; D-032; D-033; 17 Ekim 2026)

D-025'in 2. ilkesi (kanıtın bir anlamı ve bir yaşam döngüsü vardır: saklı bir
keşif sonucu kuralla temizlenir ve bilinmeyen; yok, boş ya da başarı değildir),
3. ilkesi (güvensiz eylem gerçek sınırında durdurulur: Başlat hâlâ keşfi yeniden
çalıştırır ve tam olarak aynı hedefi ister, ve hiçbir şey bir zamanlamadan,
yoklamadan ya da bildirimden başlamaz) ve 6. ilkesi (hazır olma, ilerleme ve
erişim birbirinden bağımsız kalır: zamanlanmış denetim, bir değişiklik sürerken
başarısız sayılmaz, atlanır; ve yoklama asla değişiklik başlatmaz). P0.1/P0.2
alanına (doğru, uygulanabilir durum) yalnız sahibin güncellemeden önce gördüğü
kadarıyla dokunulur. **Hiçbir P0 işi kapanmaz ya da ilerlemez**; P0.1–P0.5 kısmi
kalır ve her açık kabul işi açık kalır. 17 Ekim 2026, içindeki her şeyin saat
tarihidir.

- **Bu sürümün dokunduğu.** Güncelleme keşfi (salt-okur) ve güncelleme ekranı.
  Güncelleyicinin değiştirme yoluna **dokunmaz**: `update.sh`, `get.sh`'ın
  davranışı, Agent'ın sistem güncelleme işçisi, geri alma ve kurtarma
  değişmedi; Agent değişikliği, yeni Agent RPC'si ya da iş türü yok. Bu yüzden
  bu sürüm için sahibin 16 Ekim 2026 talimatıyla **gerçek sistem kaydı yapılmaz**
  (güncelleyicinin değiştirme yolu değişmedikçe gerçek sistem kaydı yok).
- **Değişiklik.** (1) Panel işlemindeki bir döngü, "Güncellemeleri denetle"
  düğmesiyle aynı salt-okur keşfi tek bir ortak işlev üzerinden yapar: Panel
  başladıktan yaklaşık 2 dakika sonra, sonra her 12 saatte bir (başlangıçta 30
  saniye, sonra 30 dakika sapma); bir denetim 40 saniyeyle sınırlı; sunucuda
  değişiklik yok, güncelleme kaydı yok (hazır olma okuması hazır olma uç
  noktasınınkidir: Panel'in değişiklik kilidi `TryLock` ile yalnız süren bir
  işlemin süreç içi denetimi için alınır ve danışma Agent okumasından önce
  bırakılır). Başarısızlıktan sonra bir sonraki deneme 1 saat, sonra 3 saat, sonra
  12 saatlik dönemdir; başarı bunu sıfırlar. Panel son bir saat içinde bir
  güncelleme başlatmayı kabul ettiyse, Agent'ın danışma niteliğindeki hazır olma
  okuması süren bir değişiklik ya da doğrulayamadığı bir durum bildiriyorsa, bir
  sunucu kurulumu sunucuyu değiştiriyorsa (bir DNS kaydı beklerken değil) ve Agent
  yanıt vermiyorsa atlanır, başarısızlık sayılmaz ve 1 saat sonra yeniden denenir;
  meşgul bir paket yöneticisi onu atlatmaz. Atlanma yalnız bellekte tutulur. Panel
  kapanırken asla çalışmaz; yarıda kalan bir denetim hiçbir şey tutmaz. Sahip
  kapatabilir ("Güncellemeleri otomatik denetle", varsayılan açık); kapalı olması,
  zamanlamanın ağ okuması yapmaması demektir. (2) Sonuç Panel'in ayarlar
  tablosunda saklanır (`panel_update_discovery` anahtarı, `panel_update_last_restart`
  mekanizması; şema değişikliği yok). **Zamanlanmış denetim, bir güncelleme kabul
  edilmiş ya da sürüyorken asla yazmaz**; düğme de yazmaz: yazmadan hemen önce
  Panel hiçbir kilit tutmadan Agent'ın hazır olma durumunu okur, sonra değişiklik
  kilidini (`TryLock`) yalnız hiçbir güncellemenin kabul edilmediğini ve süren
  Panel işlemi olmadığını yeniden okumak ve ayarı yazmak için tutar; aksi hâlde sonuç
  bellekte tutulur, gösterilir ve bir sonraki boşta geçişte yazılır, çünkü
  güncelleyicinin sabitlenmiş salt-okur ön denetimi sırasında Panel veritabanına
  yazmak o denetimi durdurur (ilke 2 ve 3). Atlanma asla yazılmaz ve bilinen bir
  sonucun yerini almaz. Başarısız bir denetim ondan önce bulunan sürümü korur.
  Başlangıçta, yönetim açılmadan önce, başka bir yapının yazdığı ya da bu yapının
  zaten olduğu ya da ondan eski olan bir sürümü adlandıran kayıt temizlenir. Neden
  kodları, doğrulanmış bir başarısızlığı, bilinmeyen bir sonucu (zaman aşımı) ve
  bir atlanmayı ayrı tutar (ilke 2). Bu kurallar, adayın bağımsız incelemesinden
  (17 Ekim 2026) sonra düzeltilmiş olanlardır: ilk biçim atlanmaları yazıyordu ve
  bir güncelleme kabul edilirken yazabiliyordu. (3) Yeni okuma
  `GET /api/v1/panel/update/discovery` (yöneticiler; Agent çağrısı yok, ağ okuması
  yok; diğer güncelleme okumaları gibi lisans kilitliyken de okunabilir) ve anahtar
  için `PUT` (lisans kilidinden geçmez); yaşlar sunucunun saatiyle ölçülür (D-032
  saat kuralı). `/update/status` zaten var ve tek bir güncelleme isteğini istek
  kimliğiyle yanıtlıyor; bu yüzden okumanın kendi yolu var. (4) Yöneticiler, yalnız
  bir sürüm varken, bir kenar çubuğu bağlantısı, "Sonra hatırlat" olan tek sessiz
  Pano satırı (o tarayıcıda 24 saat, try/catch'li localStorage) ve bir Ayarlar
  noktası görür; başarısız ya da bilinmeyen bir otomatik denetim güncelleme
  kartının dışında hiçbir şey göstermez; alarm rengi yok. (5) Güncelleme kartı
  kayıtlı sonucu bilerek açılır: tek durum satırı, en çok tek bildirim, sade bir
  "Güncellemeden önce" listesi, hazır olma sonucu, tek dolu düğme. (6) Kurtarma
  aracının `mode` ve `owner` adımları için metinler ve genel bir salt-okur denetim
  nedeninin altında sunucunun ilk tanı satırı. (7) alpha.95'in dört açık işi:
  ana makine herhangi bir nedenle hazır değilken, sunucunun hazır olma nedeniyle
  tutulan Doğrula (meşgul bir ana makine kilidinde ya da paket yöneticisinde
  Doğrula'nın kullanılabilir kaldığı alpha.95 notunu tersine çevirir; ilke 3);
  Roundcube temizleme kaydı, Panel'in denetim girdisi ile posta profilinin son
  denemesinden yenisi (ilke 2); onay penceresi açıldıktan sonra
  `?cleanup=roundcube`'ün adresten kaldırılması; telefonlarda pencere alt
  düğmelerinin en az 44 px olması.
- **Şema, sürüm geçişi ve kurtarma.** Şema 44, geçiş yok; sürüm sırası 95'ten 96'ya
  sürüm hazırlığında geçer. Başka ya da eski bir yapının yazdığı keşif kaydı
  başlangıçta temizlenir; böylece bildirim bir güncellemeden sonra yaşayamaz.
  Kurtarma davranışı değişmedi: bu sürümdeki hiçbir şey bir güncellemenin, geri
  almanın ya da kurtarmanın parçası değildir ve hiçbir barındırılan iş yükü
  denetime bağlı değildir (D-022).
- **Kanıt ve açık.** İnceleme düzeltmelerinden sonraki son ağaçta: Go
  `./cmd/panel/` ve `./internal/...` 7147 geçti, 0 başarısız, 43 atlandı (keşif
  testleri `-race` altında da); web `npm test` 1623 geçti, 0 başarısız ve derleme
  bütçesi içinde. Tarayıcı grubu (21, inceleme düzeltmelerinden sonra yeniden
  çalıştırılmadı) ve sürüm sözleşmesi testleri
  [sürüm notlarındadır](RELEASE-NOTES-v0.1.0-alpha.96.tr.md).
  Bileşen, bağlanmış ve taklit tarayıcı testleri gerçek sistem davranışını
  kanıtlamaz. **Kurulu bir sunucuda hiçbir şey ölçülmedi**; zamanlanmış denetim
  gerçek bir Agent'a ya da gerçek sürüm sunucusuna karşı çalışmadı (Go testlerinde
  Agent taklittir; tarayıcı turu loopback üzerinde bir taklit kullanır);
  Frankfurt'un alpha.95 güncellemesinin salt-okur denetiminde durmasının nedeni
  **bilinmiyor** (Ayrıntılar metni sahipten bekleniyor); her bileşen için kurulu
  paket sürümlerinin okunması açık kalır; alpha.88–alpha.95 girdilerinin açık
  bıraktığı her şey açık kalır. Kurulu panelleri yalnız sahipleri, panelin kendi
  güncelleme ekranından günceller. P0.1–P0.5 kısmi kalır.

### v0.1.0-alpha.96'nın yayımlanması (yayımda kod değişikliği yok; ilke 2 ve 6; D-022; D-024; D-025; D-035; 2026-10-17)

D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş ya
da başarılı değildir) ve 6 (hazır olma, ilerleme ve erişim birbirinden bağımsız
kalır); D-022; D-024; D-035. **Hiçbir P0 işi kapanmaz ya da ilerlemez.**
P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi tek bir sürümü
kaydeder; kod, şema ya da kurtarma davranışını değiştirmez. 2026-10-17, içindeki
her şeyin saat tarihidir.

- **Yayımlama.** Bütün adımları sürümü hazırlayan kişi yaptı, sahibin kalıcı
  talimatı uyarınca; kurulu panel güncellemelerini yalnız sahip yapar. Önce iki
  bağımsız inceleme yapıldı (birincisi on iki sorun buldu; aralarında,
  zamanlanmış denetimin bir güncellemenin salt-okur denetimi sırasında panel
  veritabanına yazması vardı, hepsi düzeltildi; ikincisi sürümü yayıma hazır buldu
  ve iki temizlik yapıldı). #230 numaralı çekme isteği
  `08faa91e5a8c6622072b40f0f87c9c388035c9a3` olarak birleştirildi; sürüm sırası
  değişkeni etiketlemeden önce 95'ten 96'ya geçti; `main` koşusu ve etiket koşusu
  başarılı oldu; `v0.1.0-alpha.96` açıklamalı etiketi (nesne
  `61eb922045079c0828e4872ad90d1b76d39007c2`, ağaç
  `aa73450d100c10e2a8fccdc45862e8da0deb5a9e`); 2026-10-17T18:03:34Z'de altı
  dosyalı ön sürüm; arşiv SHA-256
  `eeb14706f7dc57f1824ff2f22f3794d0e65adbb7d456000e978f6b3ebc5fac02`, 66.291.958
  bayt; manifest sıra 96 ve doğrulanan bir imza (aynı anahtar); `get.sh` 96'yı
  sabitler; politika 95'ten sonra 96. Portal paketi (SHA-256
  `890ef8f1c90b960b9935b5207ef4d5ec624d368b800b525e372fc1b80868b730`, iki kez aynı
  derlendi) yaklaşık 18:10Z'de önceki v0.1.0-alpha.95 ile yayımlandı: committed,
  genel doğrulama 26 istekten 26'sı, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`,
  ardından dışarıdan okundu. Hazırlayan kişi bir WSL konuğunda bir indirmeden
  denetledi; hazırlayan kişi bildirdi, burada bir dosyada kayıtlı değil.
- **Sürüm zinciri olayları.** İki tane, hiçbiri bir sürümü etkilemedi. İlk CI
  koşusu iki sürüm-kurtarma deneme düzeneği testinde başarısız oldu, çünkü
  düzenek güncelleme kartının Türkçe metnini ve sonuç mantığını yansıtır; yeni
  ifade ve değişen bir ifade yansıtılmamıştı; dalda düzeltildi. Ardından bir
  yardımcının deneme düzeneği çalışması, ortak deponun git yapılandırmasında
  başıboş bir çalışma-ağacı ayarı bıraktı; bu, sürümü hazırlayanın makinesinde
  git'i kullanılmaz kıldı ve zinciri zaman aşımına uğrattı; o tek satır
  kaldırıldı ve zincir yeniden çalıştırıldı. Düzenek kartın mantığının bir
  kopyasıdır, bu yüzden karttan ayrışabilir; kartın kendisinin bir denetimi
  değildir.
- **Gerçek sistem kaydı.** Yayım için yok; alpha.96 için de yok, sahibin 16 Ekim
  2026 talimatıyla ve güncelleyicinin değiştirme yolu değişmediği için.
  alpha.96'nın kodunu yalnız bileşen, bağlanmış ve taklit tarayıcı testleri
  kapsar (yukarıdaki aday girdisine bakın).
- **Kurulu paneller.** Sahip 17 Ekim 2026'da Boston ve Frankfurt'un alpha.95'e
  güncellemesini panelin kendi güncelleme ekranından başlattı. Frankfurt'un
  güncellemesi hiçbir şeyi değiştirmeden salt-okur denetimde durdu (salt-okur bir
  denetim mevcut kurulumu doğrulayamadı); sunucu alpha.94'te kaldı ve neden
  **bilinmiyor** (Ayrıntılar metni gelmemişti; ilke 2: bilinmeyen, belirli bir
  adımın doğrulanmış hatası değildir). Boston'un sonucu bildirilmemişti. Kurulu
  bir sunucuda alpha.96'dan hiçbir şey kaydedilmedi ve çıkarılmamalıdır (ilke 6:
  bir sürümün yayımlanması hiçbir sunucunun durumu değildir). alpha.96, hâlâ
  alpha.95'te olan bir panele kendini duyuramaz, çünkü zamanlanmış denetim yalnız
  alpha.96'dan itibaren vardır; o panelin sahibi güncelleme ekranına kendisi
  bakmalıdır.
- **Şema ya da sürüm geçişi.** Yok: şema 44; sürüm sırası sürüm hazırlığında
  95'ten 96'ya geçti. **Kurtarma davranışı.** Yayımla ve alpha.96 ile değişmez.
- **Açık; sonraki bir sürüme bırakıldı.** (1) Türkçe ekran katalogları neredeyse
  dolu; daha fazla metin eklenmeden bölünmelidir. (2) Sunucu meşgulken bellekte
  tutulan elle denetim sonucu yeniden başlatmada kaybolur. (3) Kurulu bir
  sunucuda ya da gerçek sürüm sunucusuna karşı hiçbir şey ölçülmedi. (4) Tarayıcı
  21. grubu son inceleme düzeltmelerinden sonra yeniden çalıştırılmadı. (5)
  Frankfurt'un alpha.95 durmasının nedeni. (6) Her bileşen için kurulu paket
  sürümlerinin okunması açıktır. Hiçbiri bir P0 işini değiştirmez.
- **Açık; devreden.** alpha.96 aday girdisinin ve alpha.90–alpha.95 girdilerinin
  açık bıraktığı her şey; bunlar arasında: zamanlanmış denetim gerçek bir Agent'a
  ya da gerçek sürüm sunucusuna karşı çalışmadı; yeni güncelleme kartı ve
  bildirimler henüz bir kurulu sunucuda görülmedi; değiştirilen yardımcıları
  paylaşan geri alma yolları yalnız sözleşme testleriyle denendi.

### v0.1.0-alpha.97 adayı (kurulu paket sürümleri, salt-okur bir Agent yeteneği; ekran kataloğunun bölünmesi; bir güncellemenin neden durduğu; ilke 2, 3 ve 6; D-036; D-024; D-034 değişikliği; D-035; 2026-10-21)

D-025'in 2. ilkesi (kanıtın bir anlamı ve bir yaşam döngüsü vardır: gösterilen sürüm
paket veritabanının yanıtıdır, korunan bir okuma ne zaman okunduğuyla işaretlenir ve
bilinmeyen asla bir çizgi, bir varsayılan ya da bir tahmin değildir), 3. ilkesi
(güvensiz eylem gerçek sınırında durdurulur: sürüm okuması paket yöneticisini bir
paket işlemi tutarken asla çalışmaz ve kendisi kilit almaz) ve 6. ilkesi (hazır olma,
ilerleme ve erişim birbirinden bağımsız kalır: meşgul bir paket yöneticisi taramayı
başarısız kılmadan okumayı atlar ve bir yoklama asla değişiklik başlatmaz). P0.1/P0.2
alanına (doğru, uygulanabilir durum) sahibin Bileşenler'de, bileşen sayfalarında ve
durdurulmuş bir güncellemede gördüğü kadarıyla dokunulur. **Hiçbir P0 işi kapanmaz ya
da ilerlemez**; P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. 2026-10-21,
içindeki her şeyin saat tarihidir.

- **Bu sürümün dokunduğu.** (1) **Bir Agent değişikliği**: yeni bir salt-okur
  yetenek, `Agent.InstalledPackageVersionsV1` (D-036). Sabit argv (Debian/Ubuntu'da
  `dpkg-query -W -f=…`, Arch'ta `pacman -Q`), kabuk yok, ağ yok, 10 saniyelik zaman
  aşımı, 8 MiB çıktı sınırı, bileşen taraması başına tüm katalog için bir sorgu;
  sorulan paketler çağıranın değil Agent'ın kendi kataloğundandır. Sorgudan önce
  süreç tablosunu ve çekirdeğin kilit tablosunu apt/dpkg kilit dosyaları ve
  pacman'in kilit dosyası için okur; asla kilit almaz, değiştirme hazır olma
  denetiminin kullandığı anlık yoklamayı bile. Meşgul ya da okunamayan bir durum
  "meşgul" yanıtı verir ve hiçbir şey sorgulanmaz. (2) Panel'in RPC politikası
  yöntemi bir okuma olarak kabul eder (hızlı okuma zaman aşımı, ana makine yetkisi
  yok), diğer bileşen tarama okumaları gibi; hiçbir şeyi değiştirmediği için her
  paket ailesinde kabul edilir. (3) Panel yanıtı mevcut tarama önbelleğiyle birlikte
  eklemeli bir JSON alanı olarak saklar ve Agent meşgul yanıtı verdiğinde önceki
  sürümleri, korunmuş olarak işaretleyerek tutar. (4) Bileşenler satırları ve
  paylaşılan bileşen sayfası başlığı sürümleri gösterir (D-036). (5) Ekran kataloğu,
  her dilde kendi paket bütçeleri olan dokuz parçaya bölünür. (6) Durdurulmuş bir
  güncellemenin söylediği: meşgul bir paket yöneticisi, `compatibility` adımı,
  sınırlı temizlenmiş bir tanı, bir adımın sözleri yüklenirken genel neden yok.
  Güncelleyicinin değiştirme yoluna **dokunmaz**: `update.sh`, `get.sh`'ın
  davranışı, Agent'ın sistem güncelleme işçisi, geri alma ve kurtarma
  değişmedi ve yeni bir Agent iş türü yok. Bu yüzden bu sürüm için sahibin 16 Ekim
  2026 talimatıyla (güncelleyicinin değiştirme yolu değişmedikçe gerçek sistem
  kaydı yok) **gerçek sistem kaydı yapılmaz**.
- **Frankfurt'un alpha.95 durmasının doğrulanan nedeni.** Sahibin Frankfurt'taki
  salt-okur komutları (2026-10-21) saklanan
  `code=package_manager_busy state=unchanged reason=the host package manager is active`
  satırını döndürdü (2026-10-17T12:25:23Z; Debian'ın otomatik paket güncellemeleri
  çalışıyordu). Güncelleme hiçbir şeyi değiştirmeden bitti (ilke 3 tuttu:
  güncelleyici kendi sınırında durdu). Sayfa yalnız genel nedeni gösterdi, çünkü
  kaydın nedeni (bir kurtarma çalışma zamanı ön denetim durması) ile özetin kodu
  farklıydı, Panel uzun özetlerin tanılarını atıyordu, `compatibility` adımının sözü
  yoktu ve alpha.94 ekran kataloğu yüklenene kadar genel nedeni gösterdi (ilke 2:
  sahibe ulaşan, bilinenden azdı). Aday bunun nasıl söylendiğini düzeltir;
  güncelleyici değişmedi. Ayrıntılar [OPERATION-GUIDANCE](OPERATION-GUIDANCE.tr.md)
  içinde, "Frankfurt'taki alpha.95 duruşu neden gerekçesiz göründü".
- **Şema, sürüm geçişi ve kurtarma.** Şema 44, geçiş yok; sürüm sırası sürüm
  hazırlığında 96'dan 97'ye geçer. alpha.97'den önce yazılmış bir tarama önbelleği
  satırı her sürümü bilinmeyen olarak çözülür. Bir güncelleme sırasında Panel ve
  Agent bir an için farklı yapılarda olabilir; okumaya sahip olmayan bir Agent'ı
  çağıran bir Panel bir hata alır ve hiçbir sürüm göstermez, tarama sürer. Kurtarma
  davranışı değişmez: bu sürümdeki hiçbir şey bir güncellemenin, bir geri almanın ya
  da bir kurtarmanın parçası değildir ve hiçbir barındırılan iş yükü sürüm okumasına
  bağlı değildir (D-022).
- **Kanıt ve açık.** Aday ağacında: Go `./cmd/panel/` ve `./internal/...` ve Agent
  `./cmd/agent/` (Agent, WSL notlarının istediği gibi temiz bir bağlama ad alanında),
  `go vet` ve gofmt temiz; web `npm test` ve derleme yeni parça başına bütçeler
  içinde; temiz bir klonda sürüm-kurtarma düzeneği; tarayıcı 22. grubu (taklit
  sunucu). Sayılar [sürüm notlarındadır](RELEASE-NOTES-v0.1.0-alpha.97.tr.md).
  Bileşen, bağlanmış ve taklit tarayıcı testleri gerçek sistem davranışını
  kanıtlamaz. **Kurulu bir sunucuda hiçbir şey ölçülmedi**: sürüm okuması, sahte bir
  çalıştırıcıyla yapılan birim testleri dışında gerçek bir paket veritabanına karşı
  çalışmadı ve meşgul yoklamasının kilit tablosu okuması düzenek dosyalarına karşı
  sınanır. Açık: kurulu sunucular ölçülmedi; kritik açılış yolunun bütçesinde
  1,8 KiB kaldı (yalnız bir nedeni bekleyen satır yeni açılış metnidir, çünkü güncelleme
  penceresi sayfaların üstünde bağlanır); alpha.88'den alpha.96'ya girdilerin açık bıraktığı her
  şey açık kalır. Kurulu paneller yalnız sahipleri tarafından, panelin kendi güncelleme
  ekranından güncellenir. P0.1 ila P0.5 kısmi kalır.
- **Adayın bağımsız incelemesinden sonra düzeltildi (2026-10-21).** İlke 3: sürüm
  sorgusu artık kendi süreç grubunda, sabit bir ortamla çalışır (`LC_ALL=C`,
  `LANG=C`, sabit bir `PATH`, devralınan hiçbir şey; böylece `DPKG_ADMINDIR` ya da
  benzeri onu başka yere yönlendiremez) ve çıktısı 8 MiB tavanı geçtiği anda grup
  öldürülür, yanıt "okuma tavanından büyük"tür, asla yarım bir yanıt değil (testler
  gerçek bir süreci küçük bir tavanın ve küçük bir zaman aşımının ötesine götürür ve
  alt sürecinin kalmadığını denetler). İlke 2: yalnız "ii" değil, dpkg'nin her
  kurulu durumu sayılır; kilit tablosu okuması 1 MiB ile sınırlıdır ve inode'u
  olmayan kilidi atlar; canlı bir pacman olmadan kalan pacman kilit dosyası artık
  sonsuza dek meşgul demek değildir; bir günden uzun korunan okuma sunucu
  yöneticisinin neye bakacağını söyleyen kısa bir satır ekler. İlke 6: sayfanın kendi
  taraması sürümleri Panel'in değişiklik kirasını almadan önce okur (bir işlemin
  sonundaki taze tarama onları yine o işlemin kirası içinde okur, çünkü taramayı
  değişiklikten sonraki durum yapan o kiradır). Durma penceresinin nedeni sonsuza dek
  beklemez: yüklü sözler hemen gösterilir, diğerleri en çok 10 saniye bekler ve
  alpha.97'nin neden metinleri açılış kopyasından ayarlar ekran parçasına taşındı
  (açılış yolu 361 KiB'ın 359,20'si).
- **Ters geçiş, alpha.97'den alpha.96'ya.** Kurulu bir panel veritabanının güncelleme
  öncesi anlık görüntüsü olmadan alpha.96'ya geri alınırsa bileşen tarama önbelleği
  ek `package_versions*` alanlarını korur ve alpha.96 bu satırı iki biçimde okur.
  Bileşenler sayfası, Pano ve bileşen sayfaları onu Go'nun hoşgörülü `encoding/json`
  çözücüsüyle okur; bu çözücü bilmediği alanları yok sayar, satır okunur. Mağaza ise
  okumaz: alpha.96'daki `strictScanObservations` (`cmd/panel/store_backend.go`)
  bilinmeyen alanları reddeder; bu yüzden alpha.96'nın Mağazası, alpha.96'nın sonraki
  bileşen taraması satırı bu alanlar olmadan yeniden yazana dek
  `component_state_invalid` der ("Bu sunucunun bileşenleri için saklanan kayıt
  okunamadı …"). O tarama, bir yönetici Pano'yu, Bileşenler'i ya da bir bileşen
  sayfasını açık tuttuğunda kendiliğinden gelir (Mağaza ayrıca 15 dakikalık tazelik
  penceresinden eski olmayan bir tarama ister). **Bilinen, kurtarılabilir açık**:
  hiçbir şey kaybolmaz ve onarılacak bir şey yoktur; sonraki taramayla kendiliğinden
  düzelir. Bir Go testi alpha.97 satırını alpha.96'nın iki çözücüsünün eşleriyle çözer
  ve hoşgörülü olanın okuduğunu, katı olanın reddettiğini denetler. Kurulu bir
  sunucuda ölçülmedi.

### v0.1.0-alpha.97'nin yayımlanması (yayımda kod değişikliği yok; ilke 2 ve 6; D-022; D-024; D-025; D-036; 2026-10-21)

D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş
ya da başarılı değildir) ve 6 (hazır olma, ilerleme ve erişim birbirinden
bağımsız kalır); D-022; D-024; D-036. **Hiçbir P0 işi kapanmaz ya da
ilerlemez.** P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi
tek bir sürümü kaydeder; kod, şema ya da kurtarma davranışını değiştirmez.
2026-10-21, içindeki her şeyin saat tarihidir.

- **Yayımlama.** Bütün adımları sürümü hazırlayan kişi yaptı, sahibin kalıcı
  talimatı uyarınca; kurulu panel güncellemelerini yalnız sahip yapar. Önce üç
  bağımsız inceleme turu yapıldı (bulguların hepsi düzeltildi: tutulan dpkg
  durumları, çıktı sınırının etiketi ve gerçek süreç testleri, sonsuza dek
  bekleyebilen bir neden satırı, temizleyicinin yol işlemesindeki boşluklar,
  alpha.97'den alpha.96'ya Mağaza çözücüsü notu). #232 numaralı çekme isteği
  `0c1a8917ef3f8141702fa41ae085f64d62a713f0` olarak birleştirildi; sürüm sırası
  değişkeni etiketlemeden önce 96'dan 97'ye geçti; `main` koşusu ve etiket
  koşusu başarılı oldu; `v0.1.0-alpha.97` açıklamalı etiketi (nesne
  `e5c64bcc3569513050ebfc89c01185a69cabbfb0`, ağaç
  `67db021959466f61a2defc232194d897c1eb9cb7`); 2026-10-21T20:24:20Z'de altı
  dosyalı ön sürüm; arşiv SHA-256
  `3784fa392b016a9fbd18ffc372f7017c8c2aab5d3643bf319c25e53514800aa3`, 66.312.385
  bayt; manifest sıra 97 ve doğrulanan bir imza (aynı anahtar); `get.sh` 97'yi
  sabitler; politika 96'dan sonra 97; `bin/agent` içinde
  `InstalledPackageVersionsV1` var. Portal paketi (SHA-256
  `61ade15eee9ecd7e136d0eee599534a96c628d6bb38ae2365c0c74f56e339197`, iki kez
  aynı derlendi) yaklaşık 20:36Z'de önceki v0.1.0-alpha.96 ile yayımlandı:
  committed, genel doğrulama 26 istekten 26'sı,
  `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`, ardından dışarıdan okundu. Hazırlayan
  kişi bir WSL konuğunda bir indirmeden denetledi; hazırlayan kişi bildirdi,
  burada bir dosyada kayıtlı değil. Sürüm zinciri hiçbir olay olmadan çalıştı.
- **Gerçek sistem kaydı.** Yayım için yok; alpha.97 için de yok, sahibin 16 Ekim
  2026 talimatıyla ve güncelleyicinin değiştirme yolu değişmediği için.
  alpha.97'nin kodunu, salt-okur Agent yeteneği dahil, yalnız bileşen,
  bağlanmış, taklit tarayıcı ve gerçek süreç testleri kapsar (yukarıdaki aday
  girdisine bakın).
- **Kurulu paneller.** Sahibin 21 Ekim 2026 tarihli Ayarlar ekran görüntüsü
  Boston'u v0.1.0-alpha.96'da (yapı 08faa91e5a8c) gösterdi. Sahip, Frankfurt'un
  alpha.95 durması için iki salt-okur komutu çalıştırdı; saklanan satır `!!
  CELIKPANEL_UPDATE_FAILURE code=package_manager_busy state=unchanged reason=the
  host package manager is active detail=` idi (2026-10-17T12:25:23Z). Bu, önceki
  bilinmeyeni doğrulanmış bir nedene çevirir (ilke 2): Debian'ın otomatik paket
  güncellemeleri çalışıyordu ve sunucu değişmeden kaldı. Frankfurt'un bundan
  sonraki güncellemesi bildirilmedi. Kurulu bir sunucuda alpha.97'den hiçbir şey
  kaydedilmedi ve çıkarılmamalıdır (ilke 6: bir sürümün yayımlanması hiçbir
  sunucunun durumu değildir). Sahip ayrıca GitHub hesabının adını değiştirdi
  (celikbros → alicelik77); depo `alicelik77/celikpanel` ve eski ad kalıcı
  olarak yönlendirilir.
- **Şema ya da sürüm geçişi.** Yok: şema 44; sürüm sırası sürüm hazırlığında
  96'dan 97'ye geçti. **Kurtarma davranışı.** Yayımla ve alpha.97 ile değişmez;
  aday girdisinin anlattığı dışında (alpha.97'nin yazdığı bir kayıt alpha.96
  tarafından okunursa alpha.96'nın sonraki bileşen taramasıyla düzelir).
- **Açık; sonraki bir sürüme bırakıldı.** (1) Sürümler henüz bir kurulu sunucuda
  görülmedi. (2) Kritik açılış yolunda 1,8 KiB bütçe kaldı. (3) Genel portal
  hâlâ `celikbros/...` GitHub adreslerine bağlanıyor (yönlendirilirler; portal
  bir sonraki değiştiğinde güncellenecek). (4) Ayarlar için menü düzeni önerisi
  sahibin kararını bekliyor. (5) Frankfurt'un alpha.95 durmasından sonraki
  güncellemesi bildirilmedi. Hiçbiri bir P0 işini değiştirmez.
- **Açık; devreden.** alpha.97 aday girdisinin ve alpha.90–alpha.96 girdilerinin
  açık bıraktığı her şey; bunlar arasında: zamanlanmış güncelleme denetimi
  gerçek bir Agent'a ya da gerçek sürüm sunucusuna karşı çalışmadı; güncelleme
  kartı ve bildirimler henüz bir kurulu sunucuda görülmedi; değiştirilen
  yardımcıları paylaşan geri alma yolları yalnız sözleşme testleriyle denendi.

### v0.1.0-alpha.98 adayı (yalnız gezinme: her sayfa adının söylediği yerde; Agent, güncelleyici ya da şema değişikliği yok; ilke 2 ve 6; D-037; D-024; D-025; 2026-10-22)

D-025'in 2. ilkesi (kanıtın bir anlamı ve bir yaşam döngüsü vardır: Güvenlik
sayfası Fail2ban'ı yalnız saklanan bileşen kaydından okur ve kimsenin almadığı bir
kayıt "henüz denetlenmedi"dir, asla "kurulu değil") ve 6. ilkesi (hazır olma,
ilerleme ve erişim birbirinden bağımsız kalır: Güvenlik sayfası açıkken ana makine
değişiklik hazırlığını her 5 saniyede bir okuma olarak okur ve bir yoklama asla
değişiklik başlatmaz; kurulum geçidi ve çevrimdışı kurtarma kabuğu taşınan adresleri
erişilebilir tutar). P0.1/P0.2 alanına (doğru, uygulanabilir durum) yalnız bir
ekranın ve yönlendirme metninin nerede durduğu kadarıyla dokunulur. **Hiçbir P0 işi
kapanmaz ya da ilerlemez**; P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır.
Bu girdi, gerçek sistem güncelleme ve otomatik geri alma dayanıklılığının tamamlandığı
iddiası değildir. 2026-10-22, içindeki her şeyin saat tarihidir.

- **Bu sürümün dokunduğu.** Web arayüzü: menü, Sunucu altındaki üç yeni sayfa (DNS ve
  eş sunucular, Güvenlik, Bakım), Hesabım, dört bölümlü bir Ayarlar, eski adreslerden
  yönlendirmeler ve eski yerleri adlandıran metinler ile bağlantılar (D-037). Sunucu
  tarafında yalnız metinler: yönlendirme yanıtlarının taşıdığı eylem adresleri
  (`/settings?section=dns` `/dns-infrastructure` oldu; Panel sertifikasının eksik
  iletişim e-postası reti artık eylem taşımaz, çünkü hiçbir ekran onu değiştiremez)
  ve iki
  İngilizce yedek ileti. Agent'a, güncelleyiciye (`update.sh`, `get.sh`, sistem
  güncelleme işçisi, geri alma ve kurtarma), hiçbir API'ye, role, şemaya, yoklamaya ya
  da bileşen davranışına **dokunmaz**. Bu yüzden bu sürüm için **gerçek sistem kaydı
  yapılmaz**, sahibin 16 Ekim 2026 talimatı uyarınca (güncelleyicinin değiştirme yolu
  değişmedikçe gerçek sistem kaydı yok).
- **Sahibin işlettiği kurtarma yolu: değişmedi.** CelikPanel güncellemeleri, güncelleme
  kartının ve bildirimlerinin bulunduğu Ayarlar'da kalır; sahip her kurulu panel
  güncellemesini eskisi gibi panelin kendi güncelleme ekranından başlatır. Çevrimdışı
  kurtarma kabuğunun rota listesi yeni adresleri kazandı; davranışı bunun dışında
  aynıdır. Sahibin panel olmadan yapabildiği hiçbir şey bir ekranın nerede olduğuna
  bağlı değildir (D-022). **Kurulu panel güncelleme yolu: değişmedi.**
- **Erişim kapıları.** Kurulum geçidi, kurulum gerekirken `/account`, `/security`,
  `/dns-infrastructure` ve `/maintenance`'ı `/settings` gibi erişilebilir tutar. Her
  sayfanın ve API'nin rolleri değişmedi: yalnız yer taşındı. Eski bir adresten
  yönlendirme, hedefin kendi rol korumasına çıkar; hiç Ayarlar'a ya da hesap bölümüne
  sahip olmamış bir ek kullanıcı (ekip üyesi) hâlâ ana sayfaya gönderilir ve
  `/settings`'i açan bir bayi ya da müşteri `/account`'a gönderilir. Bir web testi, her
  ürün içi bağlantının ve her Go yönlendirme eyleminin bir rotaya ve var olan bir
  Ayarlar bölümüne çözüldüğünü denetler.
- **Şema, sürüm geçişi ve kurtarma.** Şema 44, geçiş yok; sürüm sırası sürüm
  hazırlığında 97'den 98'e geçer. alpha.98 yeni bir şey yazmaz ve kalıcı hiçbir şeyi
  değiştirmez, bu yüzden çevrilecek saklı bir kayıt yoktur. *alpha.97'den alpha.98'e:*
  alpha.98, alpha.97'nin yazdığı her şeyi okur; bir yer iminden ya da eski bir Panel'in
  yönlendirme bağlantısından gelen eski bir adres (`/settings?section=account`,
  `security`, `dns`, `system-databases`) yeni sayfaya ileri yönlendirilir. *alpha.98'den
  alpha.97'ye geri* (örneğin bir geri almadan sonra): yeni `/security`, `/maintenance`,
  `/dns-infrastructure` ve `/account` adresleri alpha.97'ye bilinmez; bunlardan birine
  giden bir yer imi ya da bağlantı alpha.97'nin Panel sayfasına düşer ve alpha.97
  kendi Ayarlar bölümlerini eski adreslerinde gösterir. **Bilinen, zararsız geri alma
  davranışı:** hiçbir şey kaybolmaz, hiçbir şeyin onarılması gerekmez ve kişi aynı
  ekranlara alpha.97'nin kendi menüsünden ulaşır. Herhangi bir saklı kaydın bir
  yönlendirme eylemi adresi tutup tutmadığı burada denetlenmedi; tutsaydı, alpha.97'de
  izlenmesi aynı biçimde Panel sayfasında biterdi. Kurulu bir sunucuda ölçülmedi.
- **Kanıt ve açık.** Aday ağaçta: web `npm test` 1697 geçti (alpha.97'de 1675), yeni
  testler `web/tests/menu-layout-alpha98.test.mjs` içinde (rol başına menü,
  yönlendirmeler, çözülen her web bağlantısı ve her Go yönlendirme eylemi, bağlanan
  kişisel menü, Fail2ban durumları, iki dilde yeni etiketler, her yeni sayfanın başlığı
  ve taşınan içeriği); Go 7156 geçti, 0 başarısız; yapı bütçelerinin içinde, kritik açılış yolu ham
  361 KiB'den 329,16 ve sıkıştırılmış 110 KiB'den 100,37; inceleme turu yalnız
  ekranların gösterdiği kodlu retleri "errors" ekran parçasına taşıdı (öncesinde
  360,75; tavan yükseltilmedi). Sözleri henüz gelmemiş bir ret sunucunun cümlesini ya
  da genel hatayı gösterir, asla anahtarını; kabuğun ekranlardan önce gösterdiği
  kodlar (erişim, lisans, güncelleme izleyicisi, işlem katmanı, istek kimliği)
  kabukta kalır. Sayılar [sürüm
  notlarında](RELEASE-NOTES-v0.1.0-alpha.98.tr.md). Bileşen ve bağlanmış testler
  gerçek sistem davranışını kanıtlamaz. **Kurulu bir sunucuda hiçbir şey
  ölçülmedi**: yeni düzen bir tanesinde görülmedi. Açık: panel sertifikasının iletişim
  adresi olarak istediği yönetici e-postasını değiştiren bir ekran yok (ret bunu
  söyler ve eylem taşımaz); alpha.88–alpha.97 girdilerinin açık bıraktığı her
  şey açık kalır. Kurulu paneller yalnız sahipleri tarafından, panelin kendi güncelleme
  ekranından güncellenir. P0.1–P0.5 kısmi kalır.
- **Sahibin alpha.97'den gördüğü (2026-10-22).** Sahibin ekran görüntüsü, Boston'un
  alpha.97'de olduğunu ve Bileşenler'de gerçek sürümlerin göründüğünü gösterir
  (PowerDNS 4.8.3, Nginx 1.24.0, PostgreSQL 16.15, certbot 2.9.0, Fail2ban 1.0.2,
  nftables 1.0.9, cron 3.0pl1, Node.js 24.21.0). Bu, D-036'nın kurulu bir sunucudaki
  ilk ölçümüdür ve bu bileşenler için "ölçülmedi"yi "bir sunucuda görüldü"ye çevirir
  (ilke 2: görülen söylenir, fazlası söylenmez). Frankfurt'un alpha.97 durumu
  bildirilmedi, bu yüzden D-034 değişikliğinin açık işi açık kalır ve gerçek bir
  sunucuda korunan bir okuma ya da meşgul bir paket yöneticisi hâlâ görülmedi.

### v0.1.0-alpha.98'in yayımlanması (yayımda kod değişikliği yok; ilke 2 ve 6; D-022; D-024; D-025; D-037; 2026-10-22)

D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş
ya da başarılı değildir) ve 6 (hazır olma, ilerleme ve erişim birbirinden
bağımsız kalır); D-022; D-024; D-037. **Hiçbir P0 işi kapanmaz ya da
ilerlemez.** P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi
tek bir sürümü kaydeder; kod, şema ya da kurtarma davranışını değiştirmez.
2026-10-22, içindeki her şeyin saat tarihidir.

- **Yayımlama.** Bütün adımları sürümü hazırlayan kişi yaptı, sahibin kalıcı
  talimatı uyarınca; kurulu panel güncellemelerini yalnız sahip yapar. Önce bir
  bağımsız inceleme yapıldı (12 bulgu ve bir bulgu daha, hepsi düzeltildi) ve
  yeniden yapılan bir denetim sürümü yayıma hazır buldu. #234 numaralı çekme
  isteği `c249a9ba236212bfcdf6eddb590f55bccc5bac9c` olarak birleştirildi; sürüm
  sırası değişkeni etiketlemeden önce 97'den 98'e geçti; `main` koşusu ve etiket
  koşusu başarılı oldu; `v0.1.0-alpha.98` açıklamalı etiketi (nesne
  `8696ddbc3880bf2fd2cf794f0c1cc03e27065c86`, ağaç
  `838d69121bf3213d7a71ec6fbf7437f7575413aa`); 2026-10-22T01:01:25Z'de altı
  dosyalı ön sürüm; arşiv SHA-256
  `23820e87c8266e8321937ae9a2ea2a4b9864b1fd6fa30dace900836365948279`, 66.317.470
  bayt; manifest sıra 98 ve doğrulanan bir imza (aynı anahtar); `get.sh` 98'i
  sabitler; politika 97'den sonra 98. Portal paketi (SHA-256
  `1cb3374ee47f73f3b45a2b5a9ce12888bda0dd59d9a2ef2bb3a0ef64de416174`, iki kez
  aynı derlendi) yaklaşık 01:11Z'de önceki v0.1.0-alpha.97 ile yayımlandı:
  committed, genel doğrulama 26 istekten 26'sı,
  `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`, ardından dışarıdan okundu. Hazırlayan
  kişi bir WSL konuğunda bir indirmeden denetledi; hazırlayan kişi bildirdi,
  burada bir dosyada kayıtlı değil. Sürüm zinciri hiçbir olay olmadan çalıştı.
- **Kimlik.** alpha.98'den başlayarak `main` üzerindeki sürüm commit'i, açıklamalı
  etiket ve itmeler Mehmet Ömer Efe Çelik <momerefe@gmail.com> adına yapılır:
  sahip 21 ve 22 Ekim 2026'da `momerefe` hesabına yazma erişimi verdi ve GitHub
  CLI'yı o hesapla oturum açtırdı. Bu, yayım adımlarını kimin imzaladığını
  değiştirir, neyi denetlediklerini değil; imzalı manifest ve anahtarı öncekiyle
  aynıdır.
- **Gerçek sistem kaydı.** Yayım için yok; alpha.98 için de yok, sahibin 16 Ekim
  2026 talimatıyla ve güncelleyicinin değiştirme yolu değişmediği için.
  alpha.98'in kodunu yalnız bileşen, bağlanmış ve taklit tarayıcı testleri kapsar
  (yukarıdaki aday girdisine bakın).
- **Kurulu paneller.** Boston'un alpha.97 sürümleri yukarıdaki girdide kayıtlı.
  Kurulu bir sunucuda alpha.98'den hiçbir şey kaydedilmedi ve çıkarılmamalıdır
  (ilke 6: bir sürümün yayımlanması hiçbir sunucunun durumu değildir).
  Frankfurt'un alpha.95 durmasından sonraki güncellemesi bildirilmedi.
- **Şema ya da sürüm geçişi.** Yok: şema 44; sürüm sırası sürüm hazırlığında
  97'den 98'e geçti. **Kurtarma davranışı.** Yayımla ve alpha.98 ile değişmez;
  aday girdisinin anlattığı dışında (alpha.97'ye dönüşten sonra bir yer iminden
  gelen eski adres alpha.97'nin Panel sayfasına düşer).
- **Açık; sonraki bir sürüme bırakıldı.** (1) Yeni düzen hiçbir kurulu sunucuda
  görülmedi. (2) Hiçbir ekran, panel sertifikasının iletişim adresi olarak
  istediği yönetici e-postasını değiştirmiyor (D-037). (3) Açık oturumlar
  yapılmadı. (4) Frankfurt'un alpha.95 durmasından sonraki güncellemesi
  bildirilmedi. Hiçbiri bir P0 işini değiştirmez.
- **Açık; devreden.** alpha.98 aday girdisinin ve alpha.90–alpha.97 girdilerinin
  açık bıraktığı her şey; bunlar arasında: zamanlanmış güncelleme denetimi
  gerçek bir Agent'a ya da gerçek sürüm sunucusuna karşı çalışmadı; güncelleme
  kartı ve bildirimler henüz bir kurulu sunucuda görülmedi; değiştirilen
  yardımcıları paylaşan geri alma yolları yalnız sözleşme testleriyle denendi.

### v0.1.0-alpha.99 adayı (durum değiştiren tek yeni rota: kişinin kendi e-postası; Agent, güncelleyici ya da şema değişikliği yok; ilke 2, 4 ve 6; D-037 değişikliği; D-029; D-024; D-025; 2026-10-22)

D-025'in 2. ilkesi (kanıtın bir anlamı ve yaşam döngüsü vardır: gelmeyen bir yanıt
"bilinmiyor"dur, asla hata ya da başarı değildir; kart saklanan adresi yeniden
okur), 4. ilkesi (her değişikliğin bir kurtarma sözleşmesi vardır: kaybolan bir
yanıt ya da bir yineleme asla ikinci bir değişikliğe izin vermez; bu yüzden rota
D-029 istek kimliği korumasının altındadır) ve 6. ilkesi (hazır olma, ilerleme ve
erişim birbirinden bağımsız kalır: pencerenin sınırlı beklemesi bir okumayla biter
ve bir okuma ya da ikinci bir sorma asla ikinci bir değişiklik başlatmaz). P0.1/P0.2
alanına (doğru, uygulanabilir durum) yeni retler ve panel sertifikasının
yönlendirmesi kadarıyla dokunulur. **Hiçbir P0 işi kapanmaz ya da ilerlemez**;
P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi, gerçek sistem
güncelleme ve otomatik geri alma dayanıklılığının tamamlandığı iddiası değildir.
2026-10-22, içindeki her şeyin saat tarihidir.

- **Bu sürümün dokunduğu.** Durum değiştiren tek yeni rota, `PUT
  /api/v1/auth/email`: giriş yapmış kişi mevcut parolasını verdikten sonra Panel'in
  `users` tablosundaki kendi adresini onunla değiştirir (D-037 değişikliği); artık
  `/account#email` eylemini taşıyan panel sertifikası eksik iletişim reti; ve web
  arayüzü (Hesabım'da bir "E-posta adresim" kartı, ek kullanıcının kişisel
  menüsünde "E-postayı değiştir" öğesi, pencere, yönlendirme metinleri ve Hesabım'ı
  açan düğmeler). Agent'a, güncelleyiciye (`update.sh`, `get.sh`, sistem güncelleme
  işçisi, geri alma ve kurtarma), şemaya, yoklamaya, hiçbir bileşene ya da katalog
  parçalarının bölünmesine **dokunmaz**. Bu yüzden bu sürüm için **gerçek sistem
  kaydı yapılmaz**, sahibin 16 Ekim 2026 talimatı uyarınca (güncelleyicinin
  değiştirme yolu değişmedikçe gerçek sistem kaydı yok); güncelleme kartının
  metinlerini ve sonuç mantığını yansıtan sürüm kurtarma düzeneği de çalıştırılmaz,
  çünkü güncellemeyle ilgili hiçbir dosya değişmedi.
- **İstek kimliği (D-029).** Koruma bu rotayı korur: koruduğu ilk `PUT`'tur (önceden
  yalnız `POST` rotalarını koruyordu). İstek `X-CelikPanel-Request-Id`'yi taşır;
  kimliksiz bir istek işleyiciden önce `428 REQUEST_ID_REQUIRED` ile reddedilir ve
  işleyicinin kendisi korumadan geçmeden ulaşılırsa çalışmayı reddeder. Aynı kimlik
  ilk gelişin saklanan yanıtıyla (`X-CelikPanel-Request-Replayed: 1`) yanıtlanır ve
  adresi asla ikinci kez değiştirmez; başka bir adresle aynı kimlik `409
  REQUEST_ID_REUSED`'dır. Rotanın süre sınırı 30 saniyedir. **Saklanan özet
  yalnız yeni adresindir:** gövdenin anahtarları tam olarak `email` ve
  `current_password` olmalıdır (Go'nun JSON çözümü anahtarları harf gözetmeden eşler;
  bu yüzden başka her yazım reddedilir) ve rota başına bir özet kancası yalnız yeni
  adresi, yeniden kodlanmış olarak özetler; okunamayan bir gövde sabit bir özet alır.
  Başarı yanıtı adres taşımaz; bu yüzden bir `request_identities` satırı ne parolayı
  ne de adresi tutar. Web arayüzü her tıklamada tek kimlik gönderir, yanıt
  kaybolduğunda (bağlantı koptu ya da bir ağ geçidi yanıt verdi) aynı kimlikle bir
  kez daha sorar ve sonucu bilinmeyen bir gönderiden sonra aynı adresin sonraki
  Kaydet'ini, kesin bir yanıt gelene dek aynı kimlikle gönderir; Panel'in o kimlik
  için kesin olan `REQUEST_OUTCOME_UNKNOWN` yanıtından sonra sonraki Kaydet yeni bir
  eylemdir.
- **Yazım.** Tek doğrulayıcı (`mutationpayload.CanonicalContactEmail`, panel
  sertifikasının dışa açılan kendi iletişim denetimi); başka bir hesabın kullandığı
  adres büyük-küçük harf gözetmeden karşılaştırılarak reddedilir ve `users.email`
  üzerindeki `UNIQUE` kısıtı (`001_full_schema.sql`'den beri) son sözü söyler;
  yazım, doğrulanan adres ve parola özeti üzerinde karşılaştır-ve-yaz biçimindedir,
  bu yüzden arada başka yerde yapılan bir değişiklik bildirilir
  (`account_email_changed_elsewhere`), asla üstüne yazılmaz. Hiçbir ret bir şey
  değiştirmez. Her deneme, parola değiştirmeyle paylaşılan tek bir yeniden
  kimlik doğrulama sınırına (`reauth`, hesap ve istemci adresi başına, 5 dakikada 10)
  sayılır. Oturumlar sonlandırılmaz. Tek bir `account.email.changed`
  denetim kaydı adresi değil kullanıcıyı adlandırır.
- **Sahibin işlettiği kurtarma yolu: değişmedi.** CelikPanel güncellemeleri yerinde
  kalır; sahip her kurulu panel güncellemesini panelin kendi güncelleme ekranından
  başlatır. Sahibin panel olmadan yapabildiği hiçbir şey bir panel kullanıcısının
  adresine bağlı değildir (D-022): barındırılan hiçbir hizmet yeniden
  yapılandırılmaz ve bir e-posta değişikliği hiçbir sertifika için hiçbir şey
  istemez, yenilemez ya da yeniden denemez. Panel sertifikası isteği adresi istek
  yapıldığında okur. Bir sunucu kurulum planı incelendiği adresi kimliğinde tutar;
  bu yüzden bir değişiklikten sonra zaten incelenmiş bir plan başlatılırken
  reddedilir ("gereksinimler değişti, güncel planı inceleyin") ve yeni inceleme yeni
  adresi alır; zaten çalışan bir kurulum başladığı planın adresini korur. **Kurulu
  panel güncelleme yolu: değişmedi.**
- **Erişim kapıları.** Rota, kendi parolasını değiştirebilen her role açıktır
  (yönetici, bayi, müşteri, ek kullanıcı); ne yalnız yöneticiye özeldir ne de ek
  kullanıcıya kapalı listededir. Başka kökenden ya da kökensiz bir `PUT`, var olan
  CSRF denetimiyle engellenir. **Lisans kapısı değişmedi:** rota, lisansı kilitli
  panelin kurtarma listesine eklenmedi (parola değiştirme listededir); panel lisans
  nedeniyle kilitliyken e-posta değiştirme diğer rotalar gibi reddedilir. O listeyi
  değiştirmek lisans politikasıdır ve bu sürümün dışındadır.
- **Şema, sürüm geçişi ve kurtarma.** Şema 44, geçiş yok; yeni dizin yok (`UNIQUE`
  kısıtı zaten var). Sürüm sırası sürüm hazırlığında 98'den 99'a geçer.
  *alpha.98'den alpha.99'a:* alpha.99, alpha.98'in yazdığı her şeyi okur; adres
  sütunu hep olduğu sütundur. *alpha.99'dan alpha.98'e geri* (örneğin bir geri
  almadan sonra): alpha.98 aynı `users` satırını okur; alpha.99'da değiştirilen bir
  adres kalır ve alpha.98'in onu yeniden değiştirecek bir ekranı yoktur (sertifika
  reti bunu söyler). Yeni rota için bir `request_identities` satırı orada
  zararsızdır: alpha.98 rotayı korumaz ve saatlik süpürme satırı 24 saat sonra
  kaldırır. **Kurtarma davranışı:** bir değişikliğin satırı `running` iken Panel
  yeniden başlarsa o satır `interrupted` olur; o kimliğin yinelenmesi `409
  REQUEST_OUTCOME_UNKNOWN` ile yanıtlanır ve asla yeniden çalıştırılmaz. Kişi sayfayı
  yeniler; kart saklanan adresi okur ve gösterir; hâlâ eskisiyse yeni bir tıklama
  (yeni bir kimlik) onu değiştirir. Kurulu bir sunucuda ölçülmedi.
- **Kanıt ve açık.** Aday ağaçta: Go `CelikPanel-S2-Debian` konuğunda aday ağaçta `go test ./cmd/panel/ ./internal/...` (-timeout 45m, CGO kapalı): 64 paket geçti, 2895 üst düzey test geçti, 42 atlandı, 0 başarısız (4279 alt test geçti); gofmt ve go vet temiz; dört rolün işleyici testleri
  (oturumlar sürer, tek denetim satırı, içinde adres yok), hiçbir şeyi değiştirmeyen
  her ret (geçersiz biçimler, aynı adres, başka harf büyüklüğüyle dahil alınmış bir
  adres, yanlış ya da eksik parola, bilinmeyen alan, iki JSON nesnesi, kimliksiz ya
  da bozuk kimlikli istek, yanlış yöntem), başka kökenden ve kökensiz `PUT`'un
  engellenmesi, kilitlenmeye sayılan yanlış parolalar (testin üçüncü denemesi doğru
  parolayla bile reddedilir; başka bir hesap etkilenmez), tek kimliğin yinelenmesi
  (aynı yanıt, tek denetim satırı; başka adresle yeniden kullanılan kimlik
  reddedilir; saklanan özette parola yok), eski bir okumaya karşı
  karşılaştır-ve-yaz, korumasız çalışmayı reddeden işleyici, rota kapıları ve
  `/account#email` ile reddedilen, değişiklikten sonra yeni adresi taşıyan ve
  değişikliğin hiçbir sertifika istemediği panel sertifikası isteği;
  `internal/mutationpayload` içinde bir doğrulayıcı testi. Web `npm test` 1709 testin 1709'u geçti (yeni `tests/own-email-mounted.test.mjs`: İngilizce ve Türkçe 11 test; Ayarlar'da sertifika retinin bandı için yeni bir bağlı test; ek kullanıcının menü öğesi), `npm run build` her bütçenin içinde geçti (kritik açılış yolu 361 KiB'nin 329,93'ü).
  Tarayıcı denetimi 24 8 yapılandırmanın her birinde 13 durum (104 ekran görüntüsü), iki kez bakıldı: ilk bakış telefonda ret bandının düğmesini 28 px buldu, artık en az 44 px; ikinci bakış başka bir şey bulmadı; kişisel menüdeki dil seçici (telefonda 28 px) bu sürümden eskidir ve değişmedi; ekran görüntüleri ve tarayıcı sürücüsü sonra silindi. Sürüm sırası politikası (98'den 99'a), indirme
  portalı ve imzalı sürüm manifesti sözleşmeleri geçti. Sayılar [sürüm
  notlarında](RELEASE-NOTES-v0.1.0-alpha.99.tr.md). Bileşen ve bağlanmış testler
  gerçek sistem davranışını kanıtlamaz. **Kurulu bir sunucuda hiçbir şey
  ölçülmedi.** Açık: e-posta değiştirme hiçbir kurulu sunucuda görülmedi; yeni adres
  ona gönderilen bir iletiyle doğrulanmaz; açık oturumlar yapılmadı; alpha.88–alpha.98
  girdilerinin açık bıraktığı her şey açık kalır. Kurulu paneller yalnız sahipleri
  tarafından, panelin kendi güncelleme ekranından güncellenir. P0.1–P0.5 kısmi kalır.
- **Güvenlik incelemesi düzeltmeleri (22 Ekim 2026, hiçbir yayımdan önce).**
  Panel sertifikasının iletişim kapısı ve kurulum planının iletişim engeli artık
  `mail.ParseAddress` yerine `CanonicalContactEmail` kullanır; böylece
  `admin@localhost`, `root@myhost` ya da ASCII dışı bir adres (`--create-admin`
  onu denetlemediği için mümkündür) sonra yönlendirmesiz başarısız olmak yerine
  `/account#email` eylemli kodlu reddi ve kurulum engelini alır. Gövdenin
  anahtarları tamdır (`Current_Password` ya da `current_paſsword` anahtarı artık
  özetin yanından parola alanına ulaşmaz); özet yalnız adrestir; başarı yanıtı adres
  taşımaz; e-posta ve parola değiştirme tek sınırı paylaşır; bilinmeyen sonuçtan
  sonra aynı kimlik yeniden kullanılır. Bilinen sınırlar: yalnız harf büyüklüğüyle
  ayrılan adreslere aynı anda yapılan iki değişiklik birlikte geçebilir (`UNIQUE`
  kısıtı tam karşılaştırır; bu sürümde dizin eklenmez); sertifika yetkilisi herkese
  açık olmayan bir alan adını (`.test`, `.local`, `example.com`) yine reddedebilir.
  Yukarıdaki testler ve kanıt düzeltilmiş ağaca aittir.
- **Sahibin alpha.98'den gördüğü (2026-10-22).** Sahip iki kurulu sunucunun da
  alpha.98'de olduğunu bildirdi: Boston'un ve Frankfurt'un Panel sayfaları yeni
  menüyü gösteriyor. Frankfurt'un alpha.94'ten güncellemesi, meşgul bir paket
  yöneticisi yüzünden alpha.95'te durmasından sonra tamamlandı. Bu, "yeni düzen
  hiçbir kurulu sunucuda görülmedi"yi "ikisinde de, Panel sayfasında görüldü"ye
  çevirir ve "Frankfurt'un alpha.95 durmasından sonraki güncellemesi bildirilmedi"yi
  yanıtlar (ilke 2: görülen söylenir, fazlası söylenmez). Frankfurt'un paket
  sürümleri bildirilmedi, bu yüzden D-034 değişikliğinin açık işi Frankfurt için
  açık kalır; gerçek bir sunucuda korunan bir okuma ya da meşgul bir paket yöneticisi
  hâlâ görülmedi.

### v0.1.0-alpha.99'un yayımlanması (yayımda kod değişikliği yok; ilke 2 ve 6; D-022; D-024; D-025; D-037; 2026-10-22)

D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş
ya da başarılı değildir) ve 6 (hazır olma, ilerleme ve erişim birbirinden
bağımsız kalır); D-022; D-024; D-037. **Hiçbir P0 işi kapanmaz ya da
ilerlemez.** P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi
tek bir sürümü kaydeder; kod, şema ya da kurtarma davranışını değiştirmez.
2026-10-22, içindeki her şeyin saat tarihidir.

- **Yayımlama.** Bütün adımları sürümü hazırlayan kişi yaptı, sahibin kalıcı
  talimatı uyarınca; kurulu panel güncellemelerini yalnız sahip yapar. Önce iki
  bağımsız güvenlik incelemesi turu yapıldı (ilki: fazla gevşek iletişim
  kapıları, büyük-küçük harfi yok sayan anahtarlarla tekrar özetine ulaşabilen
  bir parola, eksik bir sıralama testi, saklanan yanıtta adres, ayrı sınırlayıcı
  sayaçları; ikincisi: zorunlu bir düzeltme, `REQUEST_OUTCOME_UNKNOWN` sonrasında
  "sonuç bilinmiyor" durumunda döngüye giren bir pencere) ve hepsi düzeltildi.
  #236 numaralı çekme isteği `7ce52a17b416f8ffcf64931e08a2c3234bfa2f51` olarak
  birleştirildi; sürüm sırası değişkeni etiketlemeden önce 98'den 99'a geçti;
  `main` koşusu ve etiket koşusu başarılı oldu; `v0.1.0-alpha.99` açıklamalı
  etiketi (nesne `e9de364565e1e87c92f3e419369fda1f78bc1708`, ağaç
  `971776526f398812b66921482f8d779e57c132a9`); 2026-10-22T13:07:25Z'de altı
  dosyalı ön sürüm; arşiv SHA-256
  `b749b7f469cf4d78c3b3ce7bc8cd0f9ef8f864a96f097f8b4258810d359f68e6`, 66.326.418
  bayt; manifest sıra 99 ve doğrulanan bir imza (aynı anahtar); `get.sh` 99'u
  sabitler; politika 98'den sonra 99. Portal paketi (SHA-256
  `95fcb5c61dc0c15321078bb7e9b36a6722e0fe629fe228541faf75f5566937a3`, iki kez
  aynı derlendi) yaklaşık 13:16Z'de önceki v0.1.0-alpha.98 ile yayımlandı:
  committed, genel doğrulama 26 istekten 26'sı,
  `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`, ardından dışarıdan okundu. Hazırlayan
  kişi bir WSL konuğunda bir indirmeden denetledi; hazırlayan kişi bildirdi,
  burada bir dosyada kayıtlı değil. Sürüm zinciri hiçbir olay olmadan çalıştı.
- **Gerçek sistem kaydı.** Yayım için yok; alpha.99 için de yok, sahibin 16 Ekim
  2026 talimatıyla ve hiçbir Agent, güncelleyici ya da şema dosyası
  değişmediği için. alpha.99'un kodunu yalnız bileşen, bağlanmış ve taklit
  tarayıcı testleri kapsar (yukarıdaki aday girdisine bakın).
- **Kurulu paneller.** Sahibin iki sunucunun da alpha.98'de olduğunu bildirmesi
  yukarıdaki girdide kayıtlı. Kurulu bir sunucuda alpha.99'dan hiçbir şey
  kaydedilmedi ve çıkarılmamalıdır (ilke 6: bir sürümün yayımlanması hiçbir
  sunucunun durumu değildir).
- **Şema ya da sürüm geçişi.** Yok: şema 44; sürüm sırası sürüm hazırlığında
  98'den 99'a geçti. **Kurtarma davranışı.** Yayımla ve alpha.99 ile değişmez;
  aday girdisinin anlattığı dışında (alpha.98'e dönüş, alpha.99'da değiştirilen
  adresi korur; bir değişiklik sırasında yeniden başlama `REQUEST_OUTCOME_UNKNOWN`
  yanıtı verir ve o kimliği bir daha çalıştırmaz).
- **Açık; sonraki bir sürüme bırakıldı.** (1) E-posta değiştirme hiçbir kurulu
  sunucuda görülmedi. (2) Kayıtlı sınırlar duruyor: yalnız büyük-küçük harfle
  ayrılan adreslere aynı anda yapılan iki değişiklik birlikte geçebilir; Let's
  Encrypt herkese açık olmayan bir alan adındaki adresi reddedebilir;
  `--create-admin` verilen adresi doğrulamaz. (3) Kurulum planının iletişim
  engeli her plan için hâlâ geçerli; bu sonraki bir karara bırakıldı. Hiçbiri bir
  P0 işini değiştirmez.
- **Açık; devreden.** alpha.99 aday girdisinin ve alpha.90–alpha.98 girdilerinin
  açık bıraktığı her şey; bunlar arasında: yeni adres bir iletiyle
  doğrulanmıyor; açık oturumlar yapılmadı; zamanlanmış güncelleme denetimi gerçek
  bir Agent'a ya da gerçek sürüm sunucusuna karşı çalışmadı; değiştirilen
  yardımcıları paylaşan geri alma yolları yalnız sözleşme testleriyle denendi.

### v0.1.0-alpha.100 adayı (kaldırma penceresi için salt-okunur tek yeni rota; Bileşenler'in ilk görünümü; Sunucu kurulumunun yeri; ilk üç basamaklı ön sürüm numarası; güncelleyici ya da şema değişikliği yok; ilke 2, 3 ve 6; D-037 değişikliği; D-010; D-024; D-033; D-025; 2026-10-22)

D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: kaldırma penceresi
yalnız koddaki kaldırma yolunun yaptığını ve Panel'in kaydettiğini söyler; bir
dağıtım paketinin kendi kaldırma betiği, verisi hakkında karar veren olarak
adlandırılır, asla betimlenmez), 3 (yerel hizmet sahipliği: kaldırmanın yaptığı
hiçbir şey değişmedi; pencere artık CelikPanel'in kendisinin başka hiçbir şey
silmediğini söyler) ve 6 (hazırlık, ilerleme ve erişim bağımsız kalır: pencerenin
okuması kaldırmayı asla tutmayan ve asla değişiklik başlatmayan tek, sınırlı bir
GET'tir; kurulum kapısı ve çevrimdışı kurtarma kabuğu yeni `/server-setup` adresini
bilir). P0.1/P0.2 alanına (doğru, eyleme dönük durum) dokunulur. **Hiçbir P0 işi
kapanmaz ya da ilerlemez**; P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır.
Bu girdi, yerel güncelleme ve otomatik geri alma dayanıklılığının tamamlandığı
iddiası değildir. İçindeki her şeyin saat tarihi 22 Ekim 2026'dır.

- **Bu sürümün dokunduğu.** Salt-okunur tek Panel rotası,
  `GET /api/v1/service/removal-impact` (`/api/v1/service/` önekiyle yalnız
  yöneticiler; `no-store`; kataloğu, saklanan bileşen kaydını, Panel
  veritabanını ve panel sertifikası dosyasını okur; yeni Agent çağrısı ve
  değişiklik yok: sunucu profili önbellekteki Agent bilgilerinden gelebilir,
  güvenlik duvarı motoru için duvarın durumu var olan okumayla, sınırlı biçimde
  okunur; saklı kayıt yoksa `SERVICE_STATE_UNVERIFIED`). Kaldırma işleyicisi ve `Agent.UninstallService`
  artık rotanın bildirdiği adlandırılmış aynı koşulları sorar
  (`uninstallRewiresMailFilters`, `uninstallReconfiguresDatabaseTools`,
  `core.UninstallPurgesAllVersions`); yaptıkları değişmedi. Web arayüzü: kaldırma
  penceresi, Bileşenler sayfasının ilk görünümü, Sunucu kurulumu sayfası ve
  bağlantıları, üç bölümlü Ayarlar. Bir yönlendirme eylemi adresi
  (`/settings?section=setup` yerine `/server-setup`). Sürüm sırası 99'dan ilk üç
  basamaklı sayı olan 100'e geçer; her sürüm karşılaştırmasının denetimi sürüm
  notlarındadır ve metin sıralaması bulmadı.
  Güncelleyiciye (`update.sh`, sabitleri dışında `get.sh`, sistem güncelleme
  işçisi, geri alma ve kurtarma), hiçbir role, şemaya ya da yoklamaya **dokunmaz**.
  Bu yüzden sahibin 16 Ekim 2026 talimatıyla bu sürüm için **yerel kayıt
  yapılmaz**.
- **Sahibin işlettiği kurtarma yolu: değişmedi.** CelikPanel güncellemeleri
  Ayarlar'da kalır; sahip her kurulu panel güncellemesini panelin kendi güncelleme
  ekranından başlatır. Kaldırma penceresi hiçbir kaldırmayı değiştirmez: var olan
  bekçi (`SERVICE_HAS_DEPENDENTS`), çakışma ve gereksinim retleri, DNS motorlarının
  kendi akışı ve yerel cron reddi kalır. **Kurulu panel güncelleme yolu:
  değişmedi.**
- **Erişim kapıları.** Yeni rota yalnız yöneticiler içindir (yetki matrisi: yönetici
  izinli, bayi ve müşteri reddedilir, anonim kimlik doğrulanmamış). `/server-setup`,
  Ayarlar → Sunucu kurulumu gibi yalnız yöneticiler içindir; kurulum kapısı kurulum
  gerekirken onu ulaşılabilir tutar; bir yönlendirme sayfanın kendi bekçisine
  götürür.
- **Şema, sürüm geçişi ve kurtarma.** Şema 44, geçiş yok; yeni hiçbir şey kalıcı
  yazılmaz (görünüm seçimi önceki gibi tarayıcıda kalır). *alpha.99'dan
  alpha.100'e:* alpha.100 alpha.99'un yazdığı her şeyi okur; hatırlanan "catalog"
  ya da "installed" görünümü geçerlidir, olmayan artık Kurulu görünümü açar; eski
  `/settings?section=setup` bağlantısı yönlendirilir. *alpha.100'den alpha.99'a geri*
  (örneğin bir geri almadan sonra): `/server-setup` alpha.99'a bilinmez, bu yüzden
  bir yer imi alpha.99'un Pano'suna düşer ve alpha.99 Sunucu kurulumunu yine
  Ayarlar'da gösterir; pencere genel uyarısına döner. **Bilinen, zararsız geri
  dönüş davranışı:** hiçbir şey kaybolmaz ya da onarım gerektirmez. Sıra tabanının
  100'ü 99'un üstünde sıralaması Agent, Panel, ilke ve kurtarma temeli testleriyle
  kanıtlanır. Kurulu bir sunucuda ölçülmedi.
- **Kanıt ve açık işler.** Aday ağacında: Go `CelikPanel-S2-Debian` konuğunda `go test ./cmd/panel/ ./internal/...` (-timeout 45m, CGO kapalı): 64 paket tamam, 2913 üst düzey test geçti, 42 atlandı, 0 başarısız (4282 alt test geçti); temiz bir mount ad alanında `go test ./cmd/agent/...`: 1821 üst düzey test geçti, 29 atlandı, 0 başarısız (2838 alt test geçti); gofmt temiz ve `go vet ./cmd/... ./internal/...` temiz; web `npm test` 1740
  testin 1740'ı geçti; derleme bütçelerin içinde (kritik açılış yolu 361 KiB'nin
  331,08 KiB'i; hiçbir sınır yükseltilmedi); sürüm sırası ilkesi, indirme
  portalı ve imzalı sürüm manifesti sözleşmeleri ile sürüm-kurtarma düzeneği geçti;
  tarayıcı grubu 25'e iki kez bakıldı. Sayılar [sürüm
  notlarındadır](RELEASE-NOTES-v0.1.0-alpha.100.tr.md). Bileşen ve bağlanmış
  testler yerel davranışı kanıtlamaz. **Kurulu bir sunucuda hiçbir şey ölçülmedi.**
  Açık: bir dağıtım paketinin kendi kaldırma betiğinin sildikleri okunmaz;
  pencerenin listeleri yalnız Panel'in kaydettiklerini tutar; alpha.90–alpha.99
  girdilerinin açık bıraktığı her şey açık kalır. Kurulu paneller yalnız
  sahiplerince, panelin kendi güncelleme ekranından güncellenir. P0.1–P0.5 kısmi
  kalır.
- **İnceleme düzeltmeleri (22 Ekim 2026, her yayından önce).** Yine ilke 2:
  pencere, sunucu kurulumunun gerektirdiği ve Panel'in sertifikalarını onunla
  yenilediği ve güvenlik duvarını onunla uyguladığı certbot ile güvenlik duvarı
  motoru için "Bu sunucuda başka hiçbir şey X bileşenine bağlı değil" diyordu;
  artık o sertifikaları ve güvenlik duvarının durumunu adlandırır ve ikisini de
  sunucu kurulumunun gerektirdiğini söyler; bir önbellek için yalnız
  CelikPanel'in onu hangi sitelerin kullandığını kaydetmediğini söyler; apt'ın
  sistem genelindeki `--auto-remove`'unu ve pacman'ın bağımlılık kaldırmasını
  aileye göre söyler; veritabanı uyarısını kendi satırına koyar; birimi olmayan
  bir aracın durdurulduğunu söylemez; katalog paketi olmayan bir ailede kaldırmanın
  (Agent'ın reddettiği gibi) reddedileceğini söyler ve Roundcube'un kalan
  paketlerini tam adlandırır. İkinci bir tur kendi hatasını taşıyan bir güvenlik duvarı yanıtını "bilinmiyor" yaptı, güvenlik duvarı motorunu CelikPanel'in panel güvenlik duvarını artık uygulayamayacağı, değiştiremeyeceği ve geri yükleyemeyeceği (yüklenmiş kurallar sunucu yeniden başlayana dek kalabilir) biçiminde anlatır, WireGuard'ın VPN eşlerini ve vsftpd'nin FTP hesaplarını ekler, certbot listesini Panel'in yenilediği ve kurulumun kaydettiğiyle daraltır, güvenlik duvarı okumasının bir güvenlik duvarı değişikliğini beklemesini önler ve boş durumu "CelikPanel bu sunucuda X bileşenine bağlı başka hiçbir şey kaydetmiyor" diye daraltır. Agent testleri yukarıda kayıtlıdır. Kaldırmanın
  kendisi değişmedi.

### v0.1.0-alpha.100'ün yayımlanması (yayımda kod değişikliği yok; ilke 2 ve 6; D-022; D-024; D-025; D-037; 2026-10-22)

D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş
ya da başarılı değildir) ve 6 (hazır olma, ilerleme ve erişim birbirinden
bağımsız kalır); D-022; D-024; D-037. **Hiçbir P0 işi kapanmaz ya da
ilerlemez.** P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi
tek bir sürümü kaydeder; kod, şema ya da kurtarma davranışını değiştirmez.
2026-10-22, içindeki her şeyin saat tarihidir.

- **Yayımlama.** Bütün adımları sürümü hazırlayan kişi yaptı, sahibin kalıcı
  talimatı uyarınca; kurulu panel güncellemelerini yalnız sahip yapar. Önce üç
  bağımsız inceleme turu yapıldı (kaldırma penceresi certbot, nftables ve
  WireGuard için "hiçbir şey bağlı değil" diyordu; apt'ın otomatik kaldırmasının
  ifadesi; veritabanı uyarısının yeri; bilinmeyen güvenlik duvarı durumunun kapalı
  gösterilmesi; sertifikaların sayılış biçimi; FTP hesaplarının SFTP hesaplarıyla
  karıştırılması) ve hepsi düzeltildi; kaldırmanın davranışının değişmediği
  doğrulandı. #238 numaralı çekme isteği
  `3eeff24561799fb028c3c14f5da55a5de5bba866` olarak
  birleştirildi; sürüm sırası değişkeni etiketlemeden önce 99'dan 100'e geçti;
  `main` koşusu ve etiket koşusu başarılı oldu. **Hiçbir sürümü etkilemeyen bir
  olay:** ilk CI koşusu Go araç zinciri sözleşmesinde durdu, çünkü kararlar
  kaydında düz bir test komut satırı vardı; cümle yeniden yazıldı ve zincir
  yeniden çalıştırıldı. `v0.1.0-alpha.100` açıklamalı etiketi (nesne
  `7fc97f6efbc222d370b3518fa3fbde3fa854601f`, ağaç
  `ffd7b6b6cbf90e9da0975bf298712d6a7db6268b`); 2026-10-22T19:03:06Z'de altı
  dosyalı ön sürüm; arşiv SHA-256
  `2f3855ac9d31b1484b52da681b388b77fbe7ee318560244e9a7d2fcc8e2667b8`, 66.343.534
  bayt; manifest sıra 100 ve doğrulanan bir imza (aynı anahtar); `get.sh` 100'ü
  sabitler; politika 99'dan sonra 100. Bu, üç basamaklı ilk ön sürümdür; sürümü
  taşıyan ya da sıralayan her yer okundu ve hiçbiri onu keser ya da metin olarak
  sıralamaz. Portal paketi (SHA-256
  `f59809d953ddd1a61095acc10b8a053bb87e50904a9bafbaf23f61416510198f`, iki kez
  aynı derlendi) yaklaşık 19:16Z'de önceki v0.1.0-alpha.99 ile yayımlandı:
  committed, genel doğrulama 26 istekten 26'sı,
  `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`, ardından dışarıdan okundu. Hazırlayan
  kişi bir WSL konuğunda bir indirmeden denetledi; hazırlayan kişi bildirdi,
  burada bir dosyada kayıtlı değil.
- **Gerçek sistem kaydı.** Yayım için yok; alpha.100 için de yok, sahibin 16 Ekim
  2026 talimatıyla ve güncelleyicinin değişiklik yolunda ya da şemada hiçbir dosya
  değişmediği için. alpha.100'ün kodunu yalnız bileşen, bağlanmış ve taklit
  tarayıcı testleri kapsar (yukarıdaki aday girdisine bakın).
- **Kurulu paneller.** Bu yazılırken kurulu bir sunucuda alpha.99 ya da
  alpha.100'den hiçbir şey bildirilmemişti ve çıkarılmamalıdır (ilke 6: bir
  sürümün yayımlanması hiçbir sunucunun durumu değildir). Aynı gün sahip Eylül
  çekme isteklerinin kapatılmasını onayladı; 53'ünün tamamı (#151–#203) #204
  numaralı çekme isteği (alpha.81) aracılığıyla zaten `main`'deydi ve bu kanıtla
  kapatıldı, açık çekme isteği kalmadı; bu hiçbir kodu ya da P0 işini değiştirmez.
- **Şema ya da sürüm geçişi.** Yok: şema 44; sürüm sırası sürüm hazırlığında
  99'dan 100'e geçti. **Kurtarma davranışı.** Yayımla ve alpha.100 ile değişmez;
  yeni rota salt-okunurdur ve hiçbir değişiklik başlatmaz.
- **Açık; sonraki bir sürüme bırakıldı.** (1) alpha.99 ve alpha.100'den hiçbiri
  kurulu bir sunucuda ölçülmedi. (2) Bir dağıtım paketinin kendi kaldırma
  betiğinin sildikleri okunmaz. (3) Kurulum planının iletişim engeli her plan için
  hâlâ geçerli; bu sonraki bir karara bırakıldı. (4) Kaldırma penceresindeki
  pacman `-Rns` ifadesi biraz geniş (zararsız). Hiçbiri bir P0 işini değiştirmez.
- **Açık; devreden.** alpha.100 aday girdisinin ve alpha.90–alpha.99 girdilerinin
  açık bıraktığı her şey; bunlar arasında: yeni adres bir iletiyle
  doğrulanmıyor; açık oturumlar yapılmadı; zamanlanmış güncelleme denetimi gerçek
  bir Agent'a ya da gerçek sürüm sunucusuna karşı çalışmadı; değiştirilen
  yardımcıları paylaşan geri alma yolları yalnız sözleşme testleriyle denendi.

### v0.1.0-alpha.101 adayı (hazır paketler araçlarıyla birlikte hizmetlerdir; kurulu paketin penceresi; Debian "really" kısa biçimi; Agent, güncelleyici ya da şema değişikliği yok; ilke 2, 3 ve 6; D-034 değişikliği; D-036 notu; D-022; D-024; D-033; D-025; 2026-10-23)

D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: kurulu paketin penceresi
her parçanın durumunu ve sürümünü satırların kullandığı aynı tarama verisinden
söyler, çalışmayan bir parça öyle adlandırılır ve bir sürüm yalnız paketin
gerçekte dağıttığı sürüme kısaltılır), 3 (yerel hizmet sahipliği: bir paket olağan
katalog bileşenlerini kurar, başka bir şey kurmaz; kurulu başka bir bileşenin
doldurduğu bir rol, örneğin Apache'ninki, kullanılır ve asla değiştirilmez;
sistemin sunmadığı bir parça, bir alt kümeyi kurmak yerine paketin tamamını
engeller) ve 6 (hazırlık, ilerleme ve erişim bağımsız kalır: geri çekilen Doğrula,
sayfanın Yeniden tara düğmesinin zaten yaptığı bir okumaydı ve hiçbir yoklama
kurulum başlatmaz). P0.1/P0.2 alanına (doğru, eyleme dönük durum) dokunulur.
**Hiçbir P0 işi kapanmaz ya da ilerlemez**; P0.1–P0.5 kısmi kalır ve her açık kabul
işi açık kalır. Bu girdi, yerel güncelleme ve otomatik geri alma dayanıklılığının
tamamlandığı iddiası değildir. Sahibin kararı ve kod 22 Ekim 2026 tarihlidir; bu
girdi 23 Ekim 2026'da yazıldı (saat tarihleri).

- **Bu sürümün dokunduğu.** Panel'e derlenmiş paket kaydı (`cmd/panel/bundles.go`
  içindeki `bundleDefinitions`): "PostgreSQL + phpPgAdmin" ve "MariaDB +
  phpMyAdmin", tek bileşenli veritabanı paketlerinin ve eklentilerinin yerini alır
  (kimlikler korunur, ad kodları değişir); bir aracın üzerinde çalıştığı web
  sunucusu ve PHP-FPM bir rolü kullanan önkoşullardır; Panel `verify` yerine
  `none` gönderir. Panel'in sürüm kısa biçimi (`upstreamPackageVersion`, Debian'daki
  "really" sürümü), yanıt oluşturulurken türetilir. Web arayüzü: çiplerin adları,
  kurulu paketin penceresi (her parçanın durumu ve sürümü, Doğrula yok), sayfanın
  paket yanıtını okuması (yanıtın taşımadığı bir kimlik listeyi reddetmek yerine
  dışarıda bırakılır; daha eski bir Panel'in `verify`'ı kabul edilir ve düğme
  çizmez), üç noktayla biten ve ipucunda tam metni olan tek çalışma ortamı sürümü.
  Sürüm sırası 100'den 101'e geçer.
  Agent'a, hiçbir Agent iş türüne ya da RPC'sine, güncelleyiciye (`update.sh`,
  sabitleri dışında `get.sh`, sistem güncelleme işçisi, geri alma ve kurtarma),
  hiçbir role, şemaya ya da yoklamaya **dokunmaz**. Bu yüzden sahibin 16 Ekim 2026
  talimatıyla bu sürüm için **yerel kayıt yapılmaz**.
- **Sahibin bağımsızlığı (D-022): değişmedi.** Paketler, yerel paketlerle kurulan
  katalog bileşenleri üzerinde kısayollardır; bir paketin kurduğu hiçbir şey
  çalışmayı sürdürmek için panele bağlı değildir ve bir paket hiçbir şeyi
  kaldırmaz.
- **Kurtarma davranışı (D-033, D-024): değişmedi.** Bir paket kurulumu hâlâ birer
  birer, her biri öncekinin taze bir taramayla bitmesinden sonra gönderilen olağan
  bileşen kurulumlarıdır; ilk hata sırayı nedeniyle durdurur, başarısız bileşenin
  kendi yönlendirmesi ekranda kalır ve Devam et yalnız eksik olanı kurar. Kurulu
  hiçbir şey kaldırılmaz. Doğrulanmamış kurulu bir paket hangi parçanın
  çalışmadığını, kimin işlem yapacağını ve işin nasıl süreceğini söyler (parçayı
  satırından başlatmak ya da Yeniden tara). **Kurulu panel güncelleme yolu:
  değişmedi**; sahip her kurulu panel güncellemesini panelin kendi güncelleme
  ekranından başlatır.
- **Erişim kapıları.** Değişmedi: paket yanıtı ve bileşen kurulumları var olan
  yetkilendirmelerini korur; hiçbir rota eklenmedi.
- **Şema, sürüm geçişi ve kurtarma.** Şema 44, geçiş yok; yeni hiçbir şey kalıcı
  yazılmaz. *alpha.100'den alpha.101'e:* saklanmış taramalar önceki gibi okunur ve
  bir "really" sürümünün kısa biçimi, yanıt oluşturulurken türetildiği için hemen
  doğrudur; `db.postgresql` ya da `db.mariadb` bağlantısı, artık aracını da içeren
  aynı pakete varır. *alpha.101'den alpha.100'e geri* (örneğin bir geri almadan
  sonra): alpha.100'ün kendi kaydı ve penceresi geri gelir (tek bileşenli
  veritabanı paketleri, eklentiler, Doğrula); tarayıcıda hâlâ açık bir alpha.101
  sayfası alpha.100'ün yanıtını okur, tek bileşenli paketlerini bileşenleriyle
  adlandırır (emekli ad kodlarının sözü yoktur) ve `verify` için düğme çizmez.
  **Bilinen, zararsız geri dönüş davranışı:** hiçbir şey kaybolmaz ya da onarım
  gerektirmez; bileşenlerin kendisine dokunulmaz. Kurulu bir sunucuda ölçülmedi.
- **Kanıt ve açık işler.** Aday ağacında: Go testleri (sahibin kuralını zorlayan
  kayıt sözleşmesi testi; Boston, Frankfurt, Apache ve Arch biçimli paket testleri;
  birleşen paketleri adlandıran kaldırma etkisi testi; gerçek Debian ve Ubuntu
  sürüm metinleriyle kısa biçim testleri) ve web testleri (hazır paket bağlı ve
  sözleşme testleri, sürüm hücresi testleri, yeni adlarla kaldırma penceresi
  testleri). Sonuçlar: Panel'in ve iç paketlerin Go testleri `CelikPanel-S2-Debian` konuğunda son ağaçta geçti: 64 pakette 7.199 geçti, 44 atlandı, 0 başarısız (gofmt ve vet temiz; geri çekilen Doğrula bağlantısını hâlâ isteyen bir ön yüz sözleşme testi önce düzeltildi); web testleri geçti: 1.745/1.745; derleme hiçbir bütçe değişmeden geçti. Tarayıcı incelemesi (alpha.101 kaydıyla 19. ve 20. gruplar; 1440 px ve 390 px, İngilizce ve Türkçe, açık ve koyu): Boston ve Frankfurt biçimli şeritler, Boston'ın PostgreSQL + phpPgAdmin planı ve kurulumu (2/2 adımı phpPgAdmin), Frankfurt'un kurulu paket pencereleri ve MariaDB'nin durduğu bir pencere, Pano kartı; bir kusur bulundu ve düzeltildi (sürüm durum sözcüğünden sonraki noktaya yapışıyordu; artık mono yazıyla ayrı duruyor) ve ekranlara yeniden bakıldı; ham kod yok, Türkçe sayfada İngilizce yok, yatay taşma yok. Ekran görüntüleri silindi.
  Sürüm sırası ilkesi sözleşmesi Git Bash'te; indirme portalı ve imzalı sürüm
  manifesti sözleşmeleri `CelikPanel-S2-Debian` konuğunda geçti. Bileşen ve bağlı
  testler yerel davranışı kanıtlamaz. **Kurulu bir sunucuda hiçbir şey ölçülmedi.**
  Açık: paketlerin bir veri kataloğuna taşınıp taşınmayacağı sahibe bırakıldı;
  D-036 açık işi, düzeltilmiş kısa biçim Frankfurt'ta görülene dek Frankfurt için
  açık kalır; alpha.90–alpha.100 girdilerinin açık bıraktığı her şey açık kalır.
  Kurulu paneller yalnız sahiplerince, panelin kendi güncelleme ekranından
  güncellenir. P0.1–P0.5 kısmi kalır.

### v0.1.0-alpha.101'in yayımlanması (yayımda kod değişikliği yok; ilke 2 ve 6; D-022; D-024; D-025; D-034; D-036; 2026-10-22)

D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş
ya da başarılı değildir) ve 6 (hazır olma, ilerleme ve erişim birbirinden
bağımsız kalır); D-022; D-024; D-034; D-036. **Hiçbir P0 işi kapanmaz ya da
ilerlemez.** P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi
tek bir sürümü kaydeder; kod, şema ya da kurtarma davranışını değiştirmez.
2026-10-22 (UTC), içindeki her şeyin tarihidir; sürüm commit'i
2026-10-23T01:34:29+03:00 taşır, bu 22:34:29Z ile aynı andır.

- **Yayımlama.** Bütün adımları sürümü hazırlayan kişi yaptı, sahibin kalıcı
  talimatı uyarınca; kurulu panel güncellemelerini yalnız sahip yapar. #240
  numaralı çekme isteği `f860053bea4772f008337238e5787c857fbb5efb` olarak
  birleştirildi (yazar Mehmet Ömer Efe Çelik); `v0.1.0-alpha.101` ön sürümü
  2026-10-22T23:13:34Z'de yayımlandı. Yayımdan önce hazırlayan kişi dosyaları
  denetledi: arşiv SHA-256
  `6de8f594705e22250c56a6c45fe6a2b10c6c1e7db270eeb706878f3069c5f549`,
  66.346.084 bayt; sağlama toplamları, manifest ve arşiv üyeleri; manifestin yayın
  anahtarıyla (SHA-256 `7eadeb0b…c68bb`) doğrulanan imzası; içerik korumaları;
  `get.sh` 101'i sabitler; politika 100'den sonra 101 der; arayüz paketi
  `app-EnAd5I-6.js`. Portal paketi iki kez bayt bayt aynı derlendi ve terfi
  aracının açma ve normalleştirme adımı onu kabul etti; portal yaklaşık 23:22Z'de
  yayımlandı: committed, genel doğrulama 26 istekten 26'sı, ardından dışarıdan
  okundu (`latest.txt` v0.1.0-alpha.101, `latest.json` sıra 101 ve `f860053…`
  commit'i). Hazırlayan kişi denetledi ve bildirdi, burada bir dosyada kayıtlı
  değil.
- **Gerçek sistem kaydı.** Yayım için yok; alpha.101 için de yok, sahibin 16 Ekim
  2026 talimatıyla ve güncelleyicinin değişiklik yolunda ya da şemada hiçbir dosya
  değişmediği için. alpha.101'in kodunu yalnız bileşen, bağlanmış ve taklit
  tarayıcı testleri kapsar (yukarıdaki aday girdisine bakın).
- **Kurulu paneller.** Sahip hem Boston'a hem Frankfurt'a alpha.100'de bakmıştı.
  alpha.101 henüz hiçbir kurulu sunucuda değil; bu yazılırken ondan hiçbir şey
  bildirilmemişti ve çıkarılmamalıdır (ilke 6: bir sürümün yayımlanması hiçbir
  sunucunun durumu değildir).
- **Şema ya da sürüm geçişi.** Yok: şema 44; sürüm sırası sürüm hazırlığında
  100'den 101'e geçti. **Kurtarma davranışı.** Yayımla ve alpha.101 ile değişmez.
- **Açık; sonraki bir sürüme bırakıldı.** (1) alpha.101'den hiçbir şey kurulu bir
  sunucuda ölçülmedi; sahibin güncelledikten sonraki alpha.101 gözlemi henüz
  gelmedi ve D-036 açık işi, düzeltilmiş kısa biçim Frankfurt'ta görülene dek
  Frankfurt için açık kalır. (2) Kurulum planının iletişim e-postası gereksinimi
  her sunucu planı için geçerli; bu bir karara bırakıldı. (3) Paketlerin bir veri
  kataloğuna taşınıp taşınmayacağı sahibe bırakıldı. Hiçbiri bir P0 işini
  değiştirmez.
- **Açık; devreden.** alpha.101 aday girdisinin ve alpha.90–alpha.100
  girdilerinin açık bıraktığı her şey.

### v0.1.0-alpha.102 adayı (kurucu yöneticinin e-postasını sertifika iletişim kuralıyla denetler; Agent, güncelleyici ya da şema değişikliği yok; ilke 1 ve 3; D-021 değişikliği; D-022; D-024; D-025; 2026-10-23)

D-025 ilke 1 (sahip yetkisini korur: mevcut kurulumların saklanan adresleri
yeniden denetlenmez ve değiştirilmez; sahibin kararı iletişim e-postasını zorunlu
tutar) ve 3 (güvensiz eylemi gerçek sınırında durdur: sertifika isteğinin
reddedeceği bir adres artık kurulumdan sonra Sunucu kurulumunda değil, ilk
verildiği yerde, etkileşimli istemde ya da hiçbir şey kurulmadan çalışan
yalnız-doğrulama denetiminde reddedilir). P0.1/P0.2 alanına (doğru, eyleme dönük
durum) dokunulur. **Hiçbir P0 işi kapanmaz ya da ilerlemez**; P0.1–P0.5 kısmi
kalır ve her açık kabul işi açık kalır. Bu girdi, yerel güncelleme ve otomatik
geri alma dayanıklılığının tamamlandığı iddiası değildir. Sahibin kararları ve kod
23 Ekim 2026 tarihlidir.

- **Bu sürümün dokunduğu.** Panel'in yönetici oluşturma yolu
  (`cmd/panel/admin_cli.go`): etkileşimli istem, katı kimlik bilgisi ayrıştırıcısı
  ve yalnız-doğrulama kipi `mutationpayload.CanonicalContactEmail` kullanır; adres,
  kendi e-posta değişikliğinin sakladığı gibi bu kanonik biçimde saklanır.
  `install.sh`'nin ilk yönetici ön denetiminde bir ret cümlesi; bu denetime yalnız
  kurulumda ulaşılır (güncelleyicinin yalnız-uygulama kipinde hemen döner). Sürüm
  sırası sabitlerle birlikte 101'den 102'ye geçer. Agent'a, herhangi bir Agent iş
  türüne ya da RPC'ye, güncelleyiciye (`update.sh`, sabitleri dışında `get.sh`,
  sistem güncelleme işçisi, geri alma ve kurtarma), herhangi bir role, arayüze,
  şemaya ya da sorgulamaya **dokunmaz**. Bu yüzden sahibin 16 Ekim 2026 talimatıyla
  bu sürüm için **gerçek sistem kaydı yapılmaz**.
- **Denetimlerin sırası (`install.sh`'de doğrulandı).** Kimlik bilgisi dosyası,
  herhangi bir paket, ürün, güven ya da hizmet değişikliğinden önce (root,
  platform ve imzalı güven kilidi ön denetimlerinden sonra) çalışan
  `preflight_first_administrator_admission` içinde aday panelin yalnız-doğrulama
  kipiyle okunur ve denetlenir. Etkileşimli istem önceden olduğu gibi kurulumdan
  sonra `ensure_first_administrator` içinde çalışır; durmak yerine yeniden sorar.
- **Sahibin bağımsızlığı (D-022): değişmedi.** Denetim panelin kendi kullanıcı
  kaydıyla ilgilidir; hiçbir barındırılan hizmet farklı yapılandırılmaz.
- **Kurtarma davranışı (D-024): yönlendirme iyileşti, yol aynı.** Reddedilen
  kimlik bilgisi dosyası hiçbir şey kurulmadan kurulumu durdurur, dosyaya dokunmaz,
  neyin düzeltileceğini ve aynı komutun yeniden çalıştırılacağını söyler;
  reddedilen etkileşimli yanıt yeniden sorulur. Sertifika isteğinin reddedeceği bir
  adresi olan eski bir kurulum Sunucu kurulumu engelini ve "Hesabım’ı aç"
  bağlantısını korur. **Kurulu panel güncelleme yolu: değişmedi**; her kurulu panel
  güncellemesini sahip, panelin kendi güncelleme ekranından başlatır.
- **Erişim kapıları.** Değişmedi; yol eklenmedi. Başka hiçbir yol yönetici rollü
  hesap oluşturmaz (hesap API'si yönetici hedeflerini reddeder, ekip üyeleri
  sunucu kurulumunu açamayan müşteri rollü ek kullanıcılardır, kontrol düzlemi
  geri yüklemesi arşivdeki yöneticileri değiştirmeden getirir).
- **Şema, sürüm geçişi ve kurtarma.** Şema 44, göç yok; yeni bir şey saklanmaz.
  *alpha.101'den alpha.102'ye:* saklanan hiçbir adrese dokunulmaz. *alpha.102'den
  alpha.101'e geri* (örneğin bir geri almadan sonra): alpha.101'in daha zayıf
  kurucu denetimi geri gelir; alpha.102'nin sakladığı adresler onun için de
  geçerlidir. Hiçbir şey kaybolmaz ya da onarım gerektirmez.
- **Kanıt ve açık.** Aday ağaçta: istemin (doğrulayıcının kabul ettiğini tam olarak
  kabul eder), katı ayrıştırıcının, oluşturma yolunun (veritabanı değişikliğinden
  önce ret, kanonik saklama, ret durumunda mevcut yöneticinin değişmemesi),
  yalnız-doğrulama kipinin (alanı adlandıran, değer içermeyen hata) ve kimlik
  bilgisi dosyasıyla oluşturma yolunun Go testleri. Son ağaçta `CelikPanel-S2-Debian` konuğunda geçti (Panel ve iç paketler, 45 dakika sınırı, CGO kapalı): 64 pakette 7.219 geçti, 44 atlandı, 0 başarısız (2.921 üst düzey test); gofmt ve go vet temiz. `archlinux` konuğunda taze bir klonda sürüm sırası politikası ("101 -> 102; historical bootstrap sequence 101"), indirme portalı, imzalı sürüm manifesti, önyükleme güncellemesi, ilk kurulum imzalı güven, yeni kurulum giriş sınırı ve kurulum yerelleştirme sözleşmeleri geçti; `install.sh` değiştiği için çalıştırılan çevrimdışı sürüm kurtarma düzeneği de geçti (1.109 test, 1 atlandı); Go araç zinciri sözleşmesi `CelikPanel-S2-Debian` konuğunda geçti (yalnız sabitlenmiş 1.26.5 kabul edildiğinden `archlinux` konuğunun Go 1.27'sini tasarım gereği reddeder). Hiçbir test verisinin değişmesi gerekmedi: kabuk ve düzenek verilerindeki her örnek yönetici adresi kuralı zaten geçiyor. Bileşen
  testleri gerçek sistem davranışını kanıtlamaz. **Kurulu bir sunucuda ya da
  gerçek bir ilk kurulumda hiçbir şey ölçülmedi.** Açık: sahibin iki sunucuyu Beta
  1'de temiz yeniden kurması ilk kurulum yolu için yaklaşan kabul adımıdır,
  yayımlanmış bir iddia değil; sertifika yetkilisi genel olmayan bir alan adındaki
  adresi yine reddedebilir; alpha.90–alpha.101 girdilerinin açık bıraktığı her şey
  açık kalır. Kurulu panelleri yalnız sahipleri, panelin kendi güncelleme
  ekranından günceller. P0.1–P0.5 kısmi kalır.

### v0.1.0-alpha.102'nin yayımlanması (yayımda kod değişikliği yok; ilke 2 ve 6; D-021 değişikliği; D-022; D-024; D-025; 2026-10-23)

D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş
ya da başarılı değildir) ve 6 (hazır olma, ilerleme ve erişim birbirinden
bağımsız kalır); D-021 değişikliği; D-022; D-024. **Hiçbir P0 işi kapanmaz ya da
ilerlemez.** P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi
tek bir sürümü kaydeder; kod, şema ya da kurtarma davranışını değiştirmez.
2026-10-23 (UTC), içindeki her şeyin tarihidir; sürüm commit'i
2026-10-23T12:08:45+03:00 taşır, bu 09:08:45Z ile aynı andır.

- **Yayımlama.** Bütün adımları sürümü hazırlayan kişi yaptı, sahibin kalıcı
  talimatı uyarınca; kurulu panel güncellemelerini yalnız sahip yapar. #242
  numaralı çekme isteği `085cc400131072f3bcda81b560bfcf98dad47f03` olarak
  birleştirildi (yazar Mehmet Ömer Efe Çelik); `v0.1.0-alpha.102` ön sürümü
  2026-10-23T09:50:14Z'de yayımlandı. Yayımdan önce hazırlayan kişi dosyaları
  denetledi: arşiv SHA-256
  `84d281de4cd983f7fb1c1ab4097ccecdd07397ec99870c053d98afbb07cc2753`,
  66.350.990 bayt; sağlama toplamları, manifest ve arşiv üyeleri; manifestin yayın
  anahtarıyla (SHA-256 `7eadeb0b…c68bb`) doğrulanan imzası; içerik korumaları;
  `get.sh` 102'yi sabitler; `install.sh` etiketinkidir; politika 101'den sonra 102
  der; Panel ikilisi kurucunun yeni e-posta iletisini taşır. Portal paketi iki kez
  bayt bayt aynı derlendi ve terfi aracının açma ve normalleştirme adımı onu kabul
  etti; portal yaklaşık 10:02Z'de yayımlandı: committed, genel doğrulama 26
  istekten 26'sı, ardından dışarıdan okundu (`latest.txt` v0.1.0-alpha.102,
  `latest.json` sıra 102 ve `085cc40…` commit'i). Hazırlayan kişi denetledi ve
  bildirdi, burada bir dosyada kayıtlı değil.
- **Gerçek sistem kaydı.** Yayım için yok; alpha.102 için de yok, sahibin 16 Ekim
  2026 talimatıyla ve güncelleyicinin değişiklik yolunda ya da şemada hiçbir dosya
  değişmediği için. alpha.102'nin kodunu yalnız bileşen ve kabuk sözleşme testleri
  ile çevrimdışı sürüm kurtarma düzeneği kapsar (yukarıdaki aday girdisine bakın).
- **Kurulu paneller.** Sahip Boston'ı ve Frankfurt'u en son alpha.100'de
  gözlemledi. alpha.101 ve alpha.102 portalda; ikisinden birini çalıştırdığı
  bilinen bir kurulu sunucu henüz yok, bu yazılırken alpha.102'den hiçbir şey
  bildirilmemişti ve çıkarılmamalıdır (ilke 6: bir sürümün yayımlanması hiçbir
  sunucunun durumu değildir).
- **Şema ya da sürüm geçişi.** Yok: şema 44; sürüm sırası sürüm hazırlığında
  101'den 102'ye geçti. **Kurtarma davranışı.** Yayımla ve alpha.102 ile değişmez.
- **Açık; sonraki bir sürüme bırakıldı.** (1) alpha.102'den hiçbir şey kurulu bir
  sunucuda ya da gerçek bir ilk kurulumda ölçülmedi; sahibin güncelledikten
  sonraki alpha.102 gözlemi henüz gelmedi, Beta 1'de iki sunucunun temiz yeniden
  kurulması yaklaşan kabul adımıdır, yayımlanmış bir iddia değil. (2) Sertifika
  yetkilisi genel olmayan bir alan adındaki adresi yine reddedebilir. (3)
  Paketlerin bir veri kataloğuna taşınıp taşınmayacağı sahibe bırakıldı. Kurulum
  planının iletişim e-postası açık işi sahibin kararıyla kapandı. Hiçbiri bir P0
  işini değiştirmez.
- **Açık; devreden.** alpha.102 aday girdisinin ve alpha.90–alpha.101
  girdilerinin açık bıraktığı her şey.

### v0.1.0-alpha.103 adayı (güncelleme ekranı açılınca yeniden denetler; durdurulan güncelleme kartı boş bırakmaz; Agent, güncelleyici ya da şema değişikliği yok; ilke 2 ve 6; D-035 değişikliği; D-022; D-024; D-025; 2026-10-23)

D-025 ilke 2 (kanıtın anlamı ve yaşam döngüsü vardır: otomatik denetim açıkken
güncelleme ekranının açılması, belirtilen bir koşul tutmadıkça on dakikadan eski
bilinen bir sonucu yeniden denetler; sunulan her şey yaşıyla gösterilir ve
başarısız, atlanan, yanıtsız ya da okunamayan denetim bilinen teklifi korur ve
hangisi olduğunu söyler) ve 6 (hazırlık, ilerleme ve erişim bağımsız
kalır: durdurulan bir güncellemenin açık bildirimi artık teklifi, önceki denemeyi
ve hazırlık okumasını gizlemez; Başlat'ı tutan güncelleme kilidi değişmedi; hiçbir
okuma bir değişiklik başlatmaz). P0.1/P0.2 alanına (doğru, eyleme dönük durum)
dokunulur. **Hiçbir P0 işi kapanmaz ya da ilerlemez**; P0.1–P0.5 kısmi kalır ve her
açık kabul işi açık kalır. Bu girdi, yerel güncelleme ve otomatik geri alma
dayanıklılığının tamamlandığı iddiası değildir. Sahibin gözlemleri ve kod 23 Ekim
2026 tarihlidir.

- **Bu sürümün dokunduğu yerler.** Panel'in güncelleme keşfi
  (`cmd/panel/system_update_discovery.go`): otomatik denetim açıkken ve bilinen
  sonuç on dakikadan eskiyse mevcut keşfi zamanlamanın atlama ve yazma
  kurallarıyla çalıştıran, 50 saniyeyle sınırlı, yalnız yöneticilere açık yeni bir
  okuma, `GET /api/v1/panel/update/discovery/refresh`; zamanlama, "Güncellemeleri
  denetle" işleyicisi ve açılış hiçbir zaman yan yana sürüm denetimi yapmasın diye
  tek bir kapı (`cmd/panel/system_update_handlers.go` düğme için onu alır; düğmenin
  okuması artık zamanlamanınki gibi 40 saniyeyle sınırlıdır); bekleyen zamanlanmış
  denetim koşullarını yeniden okur (on dakika içinde tamamlanan bir denetimin hemen
  ardından okumaz ve bu arada kabul edilen bir başlatmada atlar); açılış denetimi
  ve kaydı istekten ayrılmış, 50 saniyeyle sınırlı bir bağlamda çalışır, böylece
  tarayıcı ayrılsa da tamamlanan okuma saklanır. Lisans
  kilidi istisnası yeni okumayı, diğer güncelleme okumaları gibi, yöneticiler için
  (yalnız GET) kabul eder. Web güncelleme kartı, ortak keşif okuyucusu ve
  güncelleme sağlayıcısının eklemeli `stopped` değeri
  (`web/src/components/PanelUpdateCard.tsx`, `web/src/lib/panelUpdateDiscovery.ts`,
  `web/src/components/SystemUpdateOperation.tsx`). Sürüm sırası sabitlemelerle 102'den
  103'e geçer. Agent'a, hiçbir Agent iş türüne ya da RPC'ye, güncelleyiciye
  (`update.sh`, sabitlemeleri dışında `get.sh`, sistem güncelleme işçisi, geri alma
  ve kurtarma), başlatma işleyicisine ve tam hedefi yeniden denetlemesine,
  tarayıcının güncelleme kilidine, hiçbir role, şemaya ya da 12 saatlik
  zamanlamanın zamanlarına **dokunmaz**. Bu yüzden sahibin 16 Ekim 2026 talimatı
  gereği **gerçek sistem kaydı yapılmaz**.
- **Boston'daki boş kartın kök nedeni.** Kart, sağlayıcının `active` değeri doğru
  olduğunda durum satırını, teklifi, önceki denemeyi ve hazırlık okumasını
  gizliyordu; `active` güncelleme kilididir (`systemUpdateMutationLocked`) ve
  başarısız bir son sonuç, onaylanana kadar onu tutar (`terminalBlocks`). Kenar
  çubuğu ve Ayarlar öğesi saklanan keşfi doğrudan okuduğu için "Güncelleme var"
  demeyi sürdürdü. Sağlayıcı artık izlenen isteğin hiçbir şeyi değiştirmeden ya da
  doğrulanarak geri dönerek bittiğini de söyler (`failedUpdateGuidance` durumu
  `unchanged` ya da `rolled_back`); kart bunu süren bir güncelleme saymaz ve
  teklifi, nedeniyle denemeyi ve paket yöneticisi satırını gösterir; Başlat
  tutulur ve nedeni kartın en üstündedir. Kilit gevşetilmedi.
- **Sahip bağımsızlığı (D-022): değişmedi.** Başarısız ya da atlanan bir denetim
  hiçbir şeyi engellemez; panel ve barındırılan hizmetler eskisi gibi çalışır;
  otomatik denetim kapalıyken ekranın açılması hiçbir yere sormaz.
- **Kurtarma davranışı (D-024).** Doğrulanmış hata, karşılanmayan koşul ve
  bilinmeyen sonuç kartta ayrı kalır ("Son otomatik denetim: … — … doğrulanmış bir
  yanıt alınamadı"; "Açılışta yeniden denetlenmedi: …"; "… zamanında yanıt vermedi;
  bu yüzden sonucu bilinmiyor."; ve okumanın kendi hatası, "Açılışta yapılan
  denetim okunamadı: panel bir hatayla ya da okunamayan bir yanıtla döndü."); her
  birinde gösterilenin yaşı ve sahibin şimdi
  denetleyebileceği söylenir. Durdurulan güncellemede kimin işlem yapacağı (sahip
  bildirimi kapatır ve paket yöneticisi boşalınca yeniden başlatır) ve işin nasıl
  süreceği (hiçbir şey kendiliğinden başlamaz; kartın sessiz yeniden okuması yalnız
  okur) söylenir. **Kurulu panel güncelleme yolu: değişmedi**; her kurulu panel
  güncellemesini sahibi panelin kendi güncelleme ekranından başlatır.
- **Güncelleme sırasında yazma.** Açılış denetimi, Panel son bir saatte bir
  güncelleme başlatmayı kabul ettiyse ya da sunucu süren bir değişiklik
  bildiriyorsa çalışmaz; sonucu mevcut kurala göre yazılır (bir güncelleme kabul
  edilmiş ya da sürüyorken asla; boşta bir geçişe kadar bellekte tutulur).
- **Şema, sürüm geçişi ve kurtarma.** Şema 44, geçiş yok; saklanan keşif kaydı
  biçimini korur. *alpha.102'den alpha.103'e:* saklanan kayıt eskisi gibi okunur.
  *alpha.103'ten alpha.102'ye geri* (örneğin bir geri almadan sonra): yeni okuma
  kalkar ve kart saklanan sonucu alpha.102'nin gösterdiği gibi gösterir; hiçbir şey
  kaybolmaz ya da onarım gerektirmez.
- **Kanıt ve açık işler.** Aday ağaçta: açılış denetimi (eski sonuç yeniden denetlenir, on dakika içindeki taze sonuç denetlenmez, otomatik denetim kapalıyken Agent çağrısı yapılmaz, bir güncelleme kabul edilmişken ya da sunucu kilidi tutulurken denetim yapılmaz, meşgul paket yöneticisi onu tutmaz, başarısız denetim teklifi korur, yanıt vermeyen Agent atlama sayılır, kapıyı beklerken biten istek hiçbir şey saklamaz, tarayıcı ayrılsa da tamamlanan açılış denetimi saklanır, düğme, açılışlar ve zamanlama arasında aynı anda tek sürüm denetimi, bekleyen zamanlanmış denetim koşullarını yeniden okur (tamamlanmış bir denetimin hemen ardından okuma yok, bu arada kabul edilen başlatmada atlama), düğmenin okuması 40 saniyeyle sınırlı, yalnız yöneticiler, lisans kilidinde okunabilir); son Go ağacında `CelikPanel-S2-Debian` konuğunda geçti (Panel ve iç paketler, 45 dakika sınırı, CGO kapalı): 7.229 geçti, 44 atlandı, 0 başarısız (2.973 üst düzey test), başarısız paket yok; gofmt ve go vet temiz; web 1.757 test geçti (eski
  ardından en yeni teklif, taze sonuç, otomatik denetim kapalı,
  başarısız/atlanan/yanıtsız/okunamayan denetim, durdurulan güncellemenin bildirimi
  kapanınca yapılan denetim, bildirimden çizilen denemedeki kayıtlı neden,
  güncelleme izlenirken denetim yapılmaması ve
  kenar çubuğuyla tutarlı Boston duruşu için bağlanmış testler) ve üretim derlemesi
  bütçeleri içinde; tarayıcı incelemesi 26. grup (40 durum, EN/TR, açık/koyu,
  1440/390; bakıldı, düzeltildi, yeniden bakıldı; yerel sahte sunucu); `archlinux`
  konuğunda temiz bir kopyada çevrimdışı sürüm kurtarma düzeneği (1.109 test, 1
  atlandı) ile sürüm sırası, indirme portalı ve imzalı manifest sözleşmeleri geçti.
  Bileşen testleri gerçek sistem davranışını kanıtlamaz. **Kurulu bir sunucuda
  hiçbir şey ölçülmedi**; açılış denetimi gerçek bir Agent'a ya da gerçek sürüm
  sunucusuna karşı çalışmadı. Açık: Sonraki bir sürüme kaydedilen eksikler: (a) bildirimi bilinmeyen,
  kurtarma ya da dikkat durumunda olan başarısız bir güncellemede kart hâlâ yalnız
  sürümü ve anahtarı gösterir, kenar çubuğu ise "Güncelleme var" der (Başlat'ı
  tutmak doğrudur; kartın hiçbir şey söylememesi eksiktir); (b) açılış denetimi yan
  etkisi olan bir GET'tir (bir sürüm okuması ve bir ayar yazması); oturum çerezi
  SameSite=Lax olduğu için oturumu açık bir yöneticinin siteler arası üst düzey bir
  gezinmesiyle tetiklenebilir; on dakikada bir tamamlanmış okumayla sınırlıdır ve
  mevcut `/update/check` ile aynı açıklığa sahiptir; (c) durdurulan güncellemenin
  bildirimi açıkken köşe bildirimi geniş ekranda kartın bir kısmını hâlâ örter.
  alpha.90–alpha.102 girdilerinin açık bıraktığı her şey açık kalır. Kurulu panelleri yalnız sahipleri,
  panelin kendi güncelleme ekranından günceller. P0.1–P0.5 kısmi kalır.

### v0.1.0-alpha.103'ün yayımlanması (yayımda kod değişikliği yok; ilke 2 ve 6; D-035 değişikliği; D-022; D-024; D-025; 2026-10-23)

D-025 ilke 2 (kanıtın bir anlamı ve yaşam döngüsü vardır: bilinmeyen; yok, boş
ya da başarılı değildir) ve 6 (hazır olma, ilerleme ve erişim birbirinden
bağımsız kalır); D-035 değişikliği; D-022; D-024. **Hiçbir P0 işi kapanmaz ya da
ilerlemez.** P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır. Bu girdi
tek bir sürümü kaydeder; kod, şema ya da kurtarma davranışını değiştirmez.
2026-10-23 (UTC), içindeki her şeyin tarihidir; sürüm commit'i
2026-10-23T16:23:04+03:00 taşır, bu 13:23:04Z ile aynı andır.

- **Yayımlama.** Bütün adımları sürümü hazırlayan kişi yaptı, sahibin kalıcı
  talimatı uyarınca; kurulu panel güncellemelerini yalnız sahip yapar. Çekme
  isteğinden önce adayın bağımsız bir incelemesi bir zorunlu düzeltme (açık bir
  durdurma bildirimi, sayfa yenilemeleri boyunca açılış denetimini devre dışı
  bırakıyordu) ve daha küçük bulgular buldu; hepsi düzeltildi. #244 numaralı çekme
  isteği `f780d5f08d0f295fbf7d249a853d9c130cd28779` olarak birleştirildi (yazar
  Mehmet Ömer Efe Çelik); `v0.1.0-alpha.103` ön sürümü 2026-10-23T14:08:46Z'de
  yayımlandı. Yayımdan önce hazırlayan kişi dosyaları denetledi: arşiv SHA-256
  `8a065499b59764cbefbdbe1dc16cfe754b240d865f00191484f75ec2e4ae9a00`,
  66.351.430 bayt; sağlama toplamları, manifest ve arşiv üyeleri; manifestin yayın
  anahtarıyla (SHA-256 `7eadeb0b…c68bb`) doğrulanan imzası; içerik korumaları;
  `get.sh` 103'ü sabitler; `install.sh` etiketinkidir; politika 102'den sonra 103
  der; Panel ikilisi yeni açılış denetimi yolunu taşır; arayüz paketi
  `app-DVVjTxvw.js`. Portal paketi iki kez bayt bayt aynı derlendi ve terfi
  aracının açma ve normalleştirme adımı onu kabul etti; portal yaklaşık
  14:17Z'de yayımlandı: committed, genel doğrulama 26 istekten 26'sı, ardından
  dışarıdan okundu (`latest.txt` v0.1.0-alpha.103, `latest.json` sıra 103 ve
  `f780d5f…` commit'i). Hazırlayan kişi denetledi ve bildirdi, burada bir dosyada
  kayıtlı değil.
- **Gerçek sistem kaydı.** Yayım için yok; alpha.103 için de yok, sahibin 16 Ekim
  2026 talimatıyla ve Agent'ta, güncelleyicinin değişiklik yolunda ya da şemada
  hiçbir dosya değişmediği için. alpha.103'ün kodunu yalnız bileşen ve kabuk
  sözleşme testleri ile çevrimdışı sürüm kurtarma düzeneği kapsar (yukarıdaki aday
  girdisine bakın); bileşen testleri gerçek sistem davranışını kanıtlamaz.
- **Kurulu paneller.** Sahibin 23 Ekim 2026 tarihli ekran görüntülerine göre:
  Frankfurt'u sahip alpha.100'den alpha.102'ye başarıyla güncelledi; Boston'ın
  alpha.102 güncellemesi paket yöneticisi meşgul olduğu için hiçbir şey değişmeden
  durdu ve Boston bilindiği kadarıyla hâlâ alpha.100'de. alpha.103'ü çalıştırdığı
  bilinen bir kurulu sunucu yok, bu yazılırken alpha.103'ten hiçbir şey
  bildirilmemişti ve çıkarılmamalıdır (ilke 6: bir sürümün yayımlanması hiçbir
  sunucunun durumu değildir).
- **Şema ya da sürüm geçişi.** Yok: şema 44; sürüm sırası sürüm hazırlığında
  102'den 103'e geçti. **Kurtarma davranışı.** Yayımla ve alpha.103 ile değişmez
  (alpha.103'ten alpha.102'ye yönü yukarıdaki aday girdisi anlatır).
- **Açık; sonraki bir sürüme bırakıldı.** (1) alpha.103 aday girdisinde kaydedilen
  üç bilinen eksik. (2) alpha.103'ten hiçbir şey kurulu bir sunucuda ya da gerçek
  sürüm sunucusuna karşı ölçülmedi; sahibin, panelin kendi güncelleme ekranından
  güncelledikten sonraki alpha.103 gözlemi (Boston'ın yeniden denemesi dahil)
  henüz gelmedi, Beta 1'de iki sunucunun temiz yeniden kurulması yaklaşan kabul
  adımıdır, yayımlanmış bir iddia değil. (3) Paketlerin bir veri kataloğuna
  taşınıp taşınmayacağı sahibe bırakıldı. Hiçbiri bir P0 işini değiştirmez.
- **Açık; devreden.** alpha.103 aday girdisinin ve alpha.90–alpha.102
  girdilerinin açık bıraktığı her şey.

### Aday v0.1.0-alpha.104 (bir kaldırma adını söylemediği hiçbir şeyi kaldırmaz; PHP araçları seçilen ve kanıtlanan bir PHP sürümünde çalışır; Agent kaldırma yolu değişti; 1, 2, 3 ve 6. ilkeler; D-037 değişikliği; D-022; D-024; D-025; D-029; D-036; 23 Ekim 2026)

D-025 ilkeleri 1 (sahip çalışan hizmetlerini korur: sahibin istediği bir kaldırma,
adını söylemeden başka bir bileşeni götürmemeli ya da barındırılan bir aracı
durdurmamalıdır; bu sürüme tam olarak Frankfurt'ta bunun olması yol açtı: PHP-FPM
8.4'ü kaldırmak phpMyAdmin'i sildi, web postasını ve phpPgAdmin'i durdurdu), 2
(kanıtın bir anlamı vardır: bir kaldırmanın neyi alacağının kanıtı paket
yöneticisinin kendi benzetimidir; bilinmeyen ya da meşgul bir okuma bilinmeyen kalır,
asla "başka hiçbir şey etkilenmez" olmaz), 3 (güvensiz eylem sınırında durdurulur:
hiçbir unit durdurulmadan ya da paket kaldırılmadan önce reddeden Agent'tır,
tarayıcı değil) ve 6 (ilerleme ve hazır olma doğru kalır: PHP'si eksik bir PHP aracı
"Kurulu" değildir; bir taşıma sürerken gösterilir ve ancak kanıtından sonra
korunur). P0.1/P0.2 alanına (doğru, uygulanabilir durum) dokunulur; olay P0.5'in
kaygısında (sahibin iş yükleri çalışmayı sürdürür) yaşandı. **Hiçbir P0 işi
kapatılmaz ya da ilerletilmez**; P0.1–P0.5 kısmi kalır ve her açık kabul işi açık
kalır. Bu girdi, yerel güncelleme ve otomatik geri alma dayanıklılığının tamamlandığı
iddiası değildir.

- **Bu sürüm neye dokunur.** *Agent:* her paket kaldırma
  (`cmd/agent/package_removal_plan.go`, `pkg_rpc.go`, `install_rpc.go`): apt üç
  biçimde benzetilir (autoremove olmadan temizleme, autoremove ile, ve önceden var
  olan autoremove kümesi) ve son açık liste bir kez daha, gerçek `apt-get purge -y -o
  APT::Get::AutomaticRemove=false <liste>` ile aynı argümanlarla, hemen öncesinde
  yinelenerek, tümü `packageOperationMu` altında; pacman'ın `-Rns --print` çıktısı ve
  "breaks dependency" reddi; DNF erişilmez kalır. Kaldırma, hiçbir unit
  durdurulmadan planlanır. Yeni salt-okur `Agent.ServiceRemovalPreviewV1` (paket
  kilidini asla beklemez; Panel'in 30 saniyesinin altında, 25 saniyeyle sınırlı) ve `Agent.PHPToolBindingsV1`; kendi
  `php_tool_bind` işi ve adım yetkisiyle yeni makine değişikliği
  `Agent.BindPHPToolV1`. Web postası, phpMyAdmin ve phpPgAdmin bağları
  (`php_tool_binding.go`): üretilen nginx satırı gerçektir (sahibin değişikliği
  kazanır), `/var/lib/celikpanel-agent-private/php-tool-bindings.json` içinde
  hatırlanır; yeniden üretimler bağlı sürümü korur ve aracın eklenti paketlerini
  sağlar; alfabetik "en yeni soket" seçimi kalktı; CelikPanel'e ait bir PHP denetim
  betiği (`/var/lib/celikpanel-php-check/check.php`) her aracın kendi soketinden,
  Panel vekillerinin asla iletmediği `/__celikpanel_php_check/<araç>` yolunda
  sunulur. *Panel:* kaldırma okuması benzetimi taşır (tek sürüm için `?package=`);
  `GET /api/v1/service/php-tools`; `POST /api/v1/service/php-tools/bind` (istek
  kimliğiyle korunur, bir seferde tek hizmet değişikliği, denetim kaydı); kaldırmada
  `move_tools_to`; türlü retler; tarama kurulu her aracın bağını saklar. *Web:*
  pencereler, sürüm listesi, hazır olmayan satır ve aracın PHP sürümü kartı. Sürüm
  sırası 103'ten 104'e geçer. Güncelleyiciye (`update.sh`, iğneleri dışında `get.sh`,
  sistem güncelleme çalışanı, geri alma ve kurtarma), şemaya, sitelerin PHP seçimine
  ya da herhangi bir role **dokunmaz**.
- **Kök neden (olay).** `removePackagesContext`, önizleme olmadan `apt-get purge -y
  --auto-remove <paketler>` çalıştırıyordu: APT, temizlenene bağlı her paketi
  (php-mysql üzerinden phpmyadmin, dağıtımın php-* meta paketleri) ve kullanılmaz
  kalan her otomatik kurulmuş paketi sistem genelinde kaldırır. Pencerenin sözü
  yalnız siteleri kapsıyordu. Ayrıca `detectFPMSocket`, web postası ve veritabanı
  araçları için her yeniden üretimde alfabetik olarak son `/run/php/php*-fpm.sock`
  soketini seçiyordu; araçların PHP sürümü hiçbir zaman bir karar değildi; 8.4
  kaldırıldığında üç yapılandırma da hâlâ `php8.4-fpm.sock` adını taşıyordu.
- **Sahip bağımsızlığı (D-022).** Yerel yapılandırma gerçek kalır: aracın nginx
  satırı okunur, sahibin değişikliği korunur; sahibin açık seçimi olmadan hiçbir şey
  bir aracı taşımaz; sahibin bir paketini alacak kaldırma yapılmaz, reddedilir.
  Denetim betiği ve kayıt CelikPanel'in kendi dosyalarıdır.
- **Kurtarma davranışı (D-024).** Reddedilen kaldırma hiçbir şeyi değiştirmez, yolda
  olanı ve sonraki adımı adlandırır; başarısız benzetim ve değişen yanıt kendi
  retleridir (REMOVAL_SIMULATION_FAILED, REMOVAL_PLAN_CHANGED); unit'ler
  durdurulduktan sonra değişen yanıt kısmi değişiklik olarak bildirilir
  (MutationApplied). Kanıtı başarısız olan bir taşıma önceki yapılandırmayı bayt
  bayt geri koyar, nginx'i yeniden yükler ve bunu söyler (PHP_TOOL_PROBE_FAILED,
  `restored`); geri koyma da başarısız olursa sunucu yöneticisi dosyayla birlikte
  adlandırılır. "Taşı, sonra kaldır" ilk başarısız taşımada durur: taşınan araçlar
  doğrulanmış sürümlerinde kalır, başarısız olan geri konur, diğerlerine dokunulmaz
  ve sürüm kaldırılmaz. **Kurulu panel güncelleme yolu: değişmedi**; her kurulu panel
  güncellemesini sahip, panelin kendi güncelleme ekranından başlatır.
- **Şema, sürüm geçişi ve kurtarma.** Şema 44, geçiş yok; tarama kaydına eklemeli bir
  `php_binding` alanı gelir. *alpha.103'ten alpha.104'e:* hiçbir şey taşınmaz; her
  aracın bağı mevcut nginx satırından okunur (Frankfurt: 8.4); kayıt dosyası bir
  araç ilk kez yapılandırıldığında ya da taşındığında yazılır. alpha.104'ün yeniden
  ürettiği yapılandırmalar PHP denetim konumunu taşır. *alpha.104'ten alpha.103'e*
  (örneğin bir geri almadan sonra): alpha.103 kaydı ve denetim konumunu yok sayar;
  bir sonraki yeniden üretimi yine alfabetik olarak son soketi seçer (alpha.103'ün
  davranışı); denetim betiği zararsız ve kullanılmaz kalır.
- **İnceleme düzeltmeleri (aynı aday, bağımsız bir incelemeden sonra).** İlke 1 ve
  3: Panel hiçbir aracı taşımadan önce aynı paket için Agent'ın salt-okur kaldırma
  denetimini sorar; yanıt "checked" değilse ya da başka bir şey alacaksa hiçbir
  şeyi taşımaz (REMOVAL_CHECK_UNAVAILABLE / REMOVAL_WOULD_REMOVE_OTHERS); araçlar
  taşındıktan sonra kaldırma olmayan her yanıt onları taşır (kaybolan Agent yanıtı
  için REMOVAL_UNKNOWN_AFTER_MOVES) ve bileşenler yeniden taranır;
  `/api/v1/service/uninstall` istek kimliğiyle korunur (D-029), sınırı üç taşımayı
  ve kaldırmayı kapsar. Kaldırma planı unit'ler durmadan önce ve durduktan sonra
  yeniden benzetilir; durdurmadan sonraki bir değişiklik
  her unit'in kaydedilen etkin/çalışır durumunu geri koyar (takma adlar gerçek unit'iyle)
  (PLAN_CHANGED hiçbir şeyin değişmediği anlamına gelir; başarısız yeniden başlatma
  kısmi değişikliktir). Başka bir sürümün PHP eklenti paketi olan öksüz ekler ve
  önceden var olan öksüzlere dokunulmaz (yanlış ret yok). Kurulumlar
  (`installPackagesContext`, sabitlenmiş kurulum) tam argümanlarını benzetir ve her
  kaldırmayı reddeder. İlke 2 ve 6: başarısız taşıma ekranda çevrilen
  yapılandırılmış bir neden taşır (`missing_extensions`, `wrong_version`,
  `http_status`, `nginx_rejected`, …), bilinmeyen türler alıntılanır; geri koyma
  sözü başarısız adımı adlandırır; yanıt yerine gelen geçit sayfası "bilinmiyor"dur;
  "başka sürüm yok" yalnız sürümler okunduğunda söylenir; her bağ
  `extensions_present` taşır (paket varlığı, yüklendiğinin kanıtı değil) ve false
  olduğunda satır "Hazır değil" der. D-022: CelikPanel'in kendi biçiminin
  (alpha.1'den beri her biçim; boş dosya da onundur) ötesinde değiştirilmiş veritabanı araçları ya da web
  postası yapılandırması yeniden üretilmez (PHP_TOOL_CONFIG_OWNER_EDITED); araçlar
  yapılandırması atomik yazılır ve kipi ve sahibiyle bir anlık görüntüden geri
  konur. Sürümü gitmiş hatırlanan bağ kullanılmaz. Araç kurulumundan sonra başka
  bir aracın PHP sorunu bir uyarıdır (`php_tool_problems`), başarısız kurulum değil.
  Şema değişmez; eklenen alanları (`cause`, `extensions_present`, `tool_problems`)
  alpha.103 yok sayar.
- **Kanıt.** Temiz bir bağlama ad alanında Agent paketi: 4.709 geçti (1.864 üst
  düzey), 29 atlandı, 0 başarısız. Panel ve iç paketler (45 dakika sınırı, CGO
  kapalı): 7.239 geçti, 44 atlandı, 0 başarısız, 64 paket; gofmt ve go vet temiz.
  Web 1.783 geçti; derleme bütçelerinin içinde. Tarayıcı 27. grup (17 durum × 8
  yapılandırma, inceleme durumları dahil; bakıldı, düzeltildi, yeniden bakıldı).
  `archlinux` içinde temiz klon: sıra (103 → 104), portal ve bildirim sözleşmeleri
  ile çevrimdışı sürüm kurtarma düzeneği (1.109 test, 1 atlandı). **Gerçek sistem,
  iki atılabilir Debian 13 sanal makinesi (QEMU/KVM)**, aday dalın temiz bir
  klonundan yapı etiketli Agent testi (her arşivin `evidence/commit.txt` dosyası).
  İlk koşu: Frankfurt kaldırması phpmyadmin ve phppgadmin adıyla reddedildi ve paket
  kümesi değişmedi; temiz bir kaldırma tam olarak benzetim listesini kaldırdı;
  phpPgAdmin PHP 8.5'e taşındı ve kanıtlandı; kanıtı başarısız olan bir taşıma bayt
  bayt geri alındı ([kanıt](../deploy/e2e/removal-safety/alpha104-debian13-20261023/README.md),
  arşiv SHA-256 `617147598c5cdbb67e2356aa1cc486a1c649837433c142101933d6c536982ec1`;
  önceki iki koşu başarısız oldu ve orada kayıtlıdır: sayfa tek başına eklentileri
  kanıtlamadı ve yeniden yüklemenin hemen ardından eski nginx işçileri yanıt verdi).
  İkinci koşu, incelemeden sonra, son Agent koduyla: aynı iki kaldırma; Roundcube
  Agent'ın kendi koduyla kuruldu ve 8.4'te yanıt verdi; web postası 8.5'e taşındı,
  kanıtlandı, geri taşındı ve başarısız bir kanıt (8.5'in FPM'inde intl kapalı)
  `missing_extensions`/intl nedeniyle reddedilip bayt bayt geri alındı; Agent'ın
  PHP-FPM 8.4'ü gerçek kaldırması REMOVAL_TOOLS_BOUND ile reddedildi, paket kümesi
  değişmedi ve php8.4-fpm çalışır kaldı
  ([kanıt](../deploy/e2e/removal-safety/alpha104-review-debian13-20261023/README.md),
  arşiv SHA-256 `8f9dca047f4412fa1196269ca02a199ac740bcb879b6846aa57b892492a44ce2`).
  Bileşen testleri ve iki sanal makine kurulu sunuculardaki davranışı kanıtlamaz.
- **Açık.** Kurulu bir sunucuda hiçbir şey ölçülmedi; pacman kaldırma ve kurulum
  koruması yolları yalnız bileşen testleriyle, DNF erişilmez; Panel'in "taşı, sonra
  kaldır" isteği, tarayıcı ve Agent RPC'leri sanal makine koşularının parçası
  değildi; "Hazır değil · eksik eklentiler" paket varlığını okur (paketleri olup bir
  eklentiyi yüklemeyen PHP taşımanın kanıtıyla bulunur). alpha.90 ile alpha.103
  girdilerinin açık bıraktığı her şey açık kalır. P0.1–P0.5 kısmi kalır.

### Aday v0.1.0-alpha.105 (paketler sürümleri gösterir ve sahibe seçtirir; araçlar ilk kurulumda kanıtlanır; beklenmeyen kurulumlar önce gösterilir; Agent kurulum yolu değişti; 1, 2, 3 ve 6. ilkeler; D-034 değişikliği; D-022; D-024; D-025; D-029; D-033; D-036; 24 Ekim 2026)

D-025 ilkeleri 1 (sahip çalışan hizmetlerini ve seçimini korur: bir kurulum başka
bir PHP'yi, ikinci bir web sunucusunu ya da bir veritabanı sunucusunu adını
söylemeden getirmemelidir), 2 (kanıtın anlamı vardır: bir kurulumun ne getireceğinin
kanıtı paket yöneticisinin kendi benzetimidir; başarısız ya da meşgul bir okuma
"denetlenemedi" kalır), 3 (güvensiz eylem sınırında durdurulur: Agent kurmadan hemen
önce paket kilidi altında yeniden denetler ve onaylanmamış dikkat çeken bir paketi
reddeder) ve 6 (hazır olma doğru kalır: kanıtı geçemeyen bir araç "Kurulu" değil,
"Hazır değil"dir). **Hiçbir P0 işi kapanmaz ya da ilerlemez**; P0.1–P0.5 kısmi kalır
ve her açık kabul işi açık kalır. Bu girdi, yerel güncelleme ve otomatik geri alma
dayanıklılığının tamamlandığı iddiası değildir.

- **Bu sürümün dokunduğu yerler.** *Agent:* kurulum yolu. Kurulumlar, isteğin
  onaylamadığı dikkat çeken bir paketi reddeden bir benzetim korumasıyla çalışır
  (APT `-s`, pacman `--print`; DNF ulaşılamaz). Yeni salt-okur
  `Agent.ServiceInstallPreviewV1` (adım sahiplenmesi yok; paket kilidini asla
  beklemez). Kendi adım sahiplenmesiyle yeni `Agent.ProvePHPToolV1`, aracın kendi
  kurulum işinin içinde çalışır; ilk kurulumda doğrulanmış alpha.104 taşımasıyla
  kurulu başka bir PHP'ye geçebilir. EnableRepo, InstallService ve ConfigureDBTools
  işlerini tutulan adım altında çalışan yardımcılarda yapar. *Panel:*
  `GET /api/v1/service/install-preview`; kurulum isteğinde `php_version`,
  `check_installs`, `confirmed_installs` alanları (yalnız çalışan işlemde). *Web:*
  paket penceresinin sürümleri, Değiştir, uyarılar, retler ve onay; bileşen kurulum
  penceresinin onayı. *CI:* "Panel race — Server setup" parçası "(1/2)" ve "(2/2)"
  olarak bölündü (54 ve 70 test), zaman sınırı değişmedi. Güncelleyiciye
  (`update.sh`, sabitlemeleri dışında `get.sh`, sistem güncelleme işçisi, geri alma
  ve kurtarma), şemaya ya da herhangi bir role **dokunmaz**; hiçbir güncelleme
  dosyası değişmediği için sürüm kurtarma düzeneği koşturulmadı.
- **Sahibin bağımsızlığı (D-022).** Yerel yapılandırma gerçeğin kendisi kalır;
  önerilen sürüm işaretlenir, asla zorlanmaz; sahip bir uyarıya rağmen devam
  edebilir. Yeni depo eklenmez.
- **Kurtarma davranışı (D-024).** Reddedilen bir kurulum hiçbir şeyi değiştirmez ve
  paketleri ile sonraki eylemi (onaylayın ya da başka bir PHP sürümü seçin) söyler.
  Başarısız bir kanıt aracı kurulu ve neden ile sonraki eylemle (Yönet'te bir PHP
  sürümü seçin) "Hazır değil" bırakır. Başarısız bir yedek taşıma önceki
  yapılandırmayı geri koyar. Her kurulum sunucuda denetlenir; yeniden süren bir kurulum
  PHP sürümünü ve onaylanan adları işlem kaydından (`operation_data`, şema
  değişikliği yok) geri alır ve yeniden denetlenir. **Kurulu panel güncelleme yolu: değişmedi**; her
  kurulu panel güncellemesini sahip, panelin kendi güncelleme ekranından başlatır.
- **Şema, sürüm geçişi ve kurtarma.** Şema 44, geçiş yok; sürüm sırası 104'ten
  105'e. *alpha.104'ten alpha.105'e:* güncelleme hiçbir şeyi taşımaz ya da kurmaz;
  zaten kurulu araçlar bağlarını korur. Başarısız bir kurulum kanıtı yeni bir Agent
  dosyasına kaydedilir (`/var/lib/celikpanel-agent-private/php-tool-proofs.json`,
  sürüm 1) ve sonradan geçen bir kanıtla silinir. *alpha.105'ten alpha.104'e geri:*
  alpha.104 o dosyayı okumaz, bu yüzden böyle bir araç alpha.104 kuralına göre
  okunur; kurulumlar alpha.104 korumasına döner (bir kurulum asla paket kaldırmaz).
- **Kanıt.** Agent 4723 geçti, 29 atlandı (temiz bir bağlama ad alanında); Panel ve iç paketler 7243 geçti, 44 atlandı; web
  1796 geçti; üretim derlemesi bütçelerinin içinde. **Gerçek sistem, atılabilir bir Debian 13 sanal makinesi
  (QEMU/KVM)**, aday dalından derlenen yapı etiketli Agent testi: yalın PHP 8.3
  üzerinde tek başına phpMyAdmin'in benzetimi PHP 8.4 paketlerini getireceğini
  söyledi ve onaysız kurulumu hiçbir şey kurulmadan reddedildi; PostgreSQL + PHP-FPM
  8.3 + phpPgAdmin'de dikkat çeken paket yoktu, hiçbir `php8.4-*` ya da `apache2*`
  paketi olmadan kuruldu ve phpPgAdmin 8.3'te kanıtlandı; FPM paketi olmayan bir PHP
  sürümü reddedildi; 8.3'ün FPM'inde pgsql kapalıyken bir onarım kanıtı nedeniyle
  başarısız oldu ve taşımadı, ilk kurulum kanıtı ise 8.4'e geçti ve kanıtlandı
  ([kanıt](../deploy/e2e/bundle-versions/alpha105-debian13-20261024/README.md),
  arşiv `cp-a105-evidence.tar.gz`, SHA-256
  `183e4275b0a5811e3b7330f969965fdef03157d5696a6e836356829361d1f2f8`). Sanal makine,
  `archlinux` WSL konuğundaki yeniden kullanılabilir temel kalıp
  `/var/tmp/cp-base-images/debian13-base.qcow2` üzerinde bir katman olarak çalıştı
  (24 Ekim 2026'da kuruldu; nginx ve üreticinin PHP deposu yapılandırılmış, PHP yok;
  SHA-256 `e1c1173b677dcd4b19686241d3980804200106b6844868e9a0d55b4d4453caec`);
  sonraki sürümler için saklanır. Bileşen testleri ve bir sanal makine, kurulu
  sunuculardaki davranışı kanıtlamaz.
- **Açık.** Kurulu bir sunucuda hiçbir şey ölçülmedi; pacman önizlemesi yalnız
  bileşen testleriyle, DNF ulaşılamaz; Panel'in önizleme yolu, tarayıcı penceresi ve
  paket sırası sanal makine denemesinin parçası değildi; dikkat çeken kurulum olarak
  Apache yalnız bileşen testleriyle. Paketleri listeleyen bir pencerenin olmadığı yerlerde
  (Sunucu kurulumu, posta profilleri, eklenen bir sürüm, Onar) dikkat çeken bir
  kurulum onaylanmaz, reddedilir. Apache kuralı yalnız Debian ve Ubuntu adlarını
  bilir; pacman denetimi gerçek `-Syu` işlemi değildir. alpha.90–alpha.104 girdilerinin açık bıraktığı her şey açık kalır. P0.1–P0.5
  kısmi kalır.

### Aday v0.1.0-alpha.106 (kaldırma hangi sürüm olduğunu söyler ve yanıtla başlar; yalnız web; ilke 2; D-037 değişikliği; D-024; 24 Ekim 2026)

D-025 ilke 2 (kanıtın anlamı vardır): reddedilen kaldırma önce ret olarak söylenir ve
asla neyi götüreceğiyle anlatılmaz; paket yöneticisinin listesi Ayrıntılar altında
kalır. **Hiçbir P0 işi kapanmaz ya da ilerlemez**; P0.1–P0.5 kısmi kalır ve her açık
kabul işi açık kalır. Yalnız arayüz: Agent ya da Panel değişikliği yok; sürüm sırası
(106) dışında şema ya da sıra geçişi yok (şema 44). Kurtarma davranışı değişmedi:
reddedilen kaldırma hiçbir şeyi değiştirmez ve Kapat sunar; başarısız bir okuma yine
kaldırmayı asla tutmaz ve Kaldır'a basılınca Agent yeniden denetler. Kanıt: web
1805 test geçti (sürüm sorusu, reddedilen bütün kaldırma ve reddedilen sürüm için
bağlanmış pencere testleri), üretim derlemesi bütçelerinin içinde ve bir sahte sunucu
üzerinde tarayıcı bakışı (EN ve TR, 1440 ve 390, açık). Kurulu bir sunucuda ölçülmedi.

### Aday v0.1.0-alpha.107 (her bileşenin sürümleri, kullanımı ve güvenliği; Agent depo, paket ve kurulum yolları; şema 44'ten 45'e; ilke 1, 2 ve 4; D-038; D-022; D-024; 24 Ekim 2026)

D-025 ilke 1 (sahibin hizmetleri panel olmadan çalışır): bu sürümün sunucuya yazdığı
her dosya, işletim sisteminin kendi başına okuduğu ve sahibin kaldırabileceği yerel
yapılandırmadır (`/etc/apt/preferences.d/celikpanel-<id>.pref`,
`/etc/apt/apt.conf.d/52celikpanel-vendor-origins`); değiştirilmiş olanı korunur ve
adlandırılır, asla yeniden yazılmaz; otomatik güncellemeler asla kapatılmaz. İlke 2
(kanıtın anlamı vardır): her yeni kartta (güncellemeler, yeniden başlatmalar, destek
tarihleri, işletim sistemi sürümü) bilinmeyen bilinmeyen kalır; reddedilen bir kurulum
paketleri adlandırır. İlke 4 (sessiz taşıma yok): sürümler, uygulama hesapları ve web
postası yalnız istenince taşınır, kanıtlanır ve olmazsa geri konur.

- **Agent değişiklikleri.** Üretici depoları yalnız sahibin depo kartından onayladığı
  eylemle sınırlanır (önce plan, SHA-256'sı ve `apt-get -s upgrade` farkı gösterilir;
  sahibin sildiği bir dosya asla yeniden yazılmaz; 24 Ekim 2026 incelemesi); üretici
  deposu varken yalın bir
  kurulum dağıtımın tam varsayılan paketini alır; kurulum koruması yükseltmeleri
  ayırır ve bir dağıtım paketinin üreticiden gelen bir paketle değiştirilmesini
  reddeder; PostgreSQL ve MariaDB purge edilmez, kaldırılır; güncellemeler, yeniden
  başlatmalar, Node.js yamaları ve işletim sistemi bilgileri için yeni salt-okur
  RPC'ler; her biri kendi hizmet değişiklik işinde çalışan yeni, onaylı değişiklikler
  (depo sınırlaması, güncellemeler ek dosyası, web postası güncellemesi, bir
  uygulamanın dosya sahibinin taşınması; bu taşıma uygulamayı durdurur ve sahipleri
  yalnız kök olarak açılan dizini üzerinden değiştirir).
- **Şema 44'ten 45'e.** Geçiş 045 `audit_logs.details` (JSON, en çok 8 KiB) ve
  `sites.app_run_as` (`site`, `web` ya da NULL) ekler; ikisi de boş bırakılabilir ve
  ekleyicidir. alpha.106 Panel'i 45 numaralı geçiş defterini reddeder; bu yüzden ona
  kurtarma, güncelleme öncesi anlık görüntünün geri yüklenmesidir; sürüm kurtarma
  düzeneği geçiş 45'i ve şema özetini sabitler. İşletim sistemi kaydı bir
  `panel_settings` satırıdır.
- **Kurtarma.** Web postası güncellemesi önce ağacı ve veritabanını arşivler, atomik
  olarak değiştirir ve web postası yanıt vermezse bayt bayt geri değiştirir; bir
  Node.js taşıması ya da uygulama hesap taşıması birimi (ve dosyaları) geri koyar;
  yazılamayan bir sınırlama, hiçbir şey yayımlanmadan açmayı reddeder; onaydan sonra
  metni değişmiş bir ek dosya reddedilir.
- **Kanıt.** Agent, Panel ve iç paketler, sürüm kurtarma düzeneğinin sabitlemeleri ve
  web testleri (sayılar sürüm notlarında); bir sahte sunucu üzerinde tarayıcı bakışı
  (EN ve TR, 1440 ve 390, açık); atılabilir bir Debian 13 sanal makinesinde bir
  gerçek sistem denemesi
  ([deploy/e2e/d038/alpha107-debian13-20261024](../deploy/e2e/d038/alpha107-debian13-20261024/README.md)),
  ayrıca incelemeden sonra sahibin sınırlaması için ikinci, kısa bir deneme (arşiv
  SHA-256 `6a360711…24f72f7`). Kurulu bir sunucuda ölçülmedi; Panel'in yeniden
  başlatılması sanal makine denemelerinin parçası değildi; pacman ve DNF yolları
  yalnız bileşen testleriyle. **Hiçbir P0 işi kapanmaz ya da ilerlemez**; P0.1–P0.5
  kısmi kalır ve her açık kabul işi açık kalır.

### Aday v0.1.0-alpha.108 (iki yol, yan yana PostgreSQL ana sürümleri, sahibin alpha.107 bulguları; Agent depo, kurulum, PHP aracı ve PostgreSQL yolları; şema 45'ten 46'ya; ilke 1, 2 ve 4; D-038 değişikliği; D-022; D-024; 25 Ekim 2026)

D-025 ilke 1 (sahibin hizmetleri panel olmadan çalışır): bir üretici deposu yalnız
sınırlamasıyla ve kaynağının işletim sisteminin kendi otomatik güncellemelerindeki
yeriyle birlikte açılır; böylece paketleri panel olmadan yamalanır; her dosya sahibin
kaldırabileceği yerel apt yapılandırmasıdır; sahibin yazdığı hiçbir şey yeniden
yazılmaz ve zaten açık olan hiçbir şey kapatılmaz. PostgreSQL kümeleri
postgresql-common'ın kendi kümeleridir, her biri kendi portunda, işletim sistemi
tarafından çalıştırılır. İlke 2 (kanıtın anlamı vardır): bir anahtarın bitiş tarihi
geçerli en yeni kendi imzasınınkidir ve "apt artık kabul etmiyor" yalnız apt
bildirdiğinde söylenir; bir PHP aracının başarısız kanıtı kendi nedenini adlandırır;
bir veritabanı taşıması her tablonun satır sayısıyla kanıtlanır; bilinmeyen
bilinmeyen kalır. İlke 4 (sessiz taşıma yok): bir veritabanının kaydı ve bir sitenin
saklı sunucusu ve portu yalnız kanıttan sonra sahibin ayrı onayıyla değişir, kaynak
bırakılana dek geri alınabilir biçimde; panelin araçları varsayılan olarak
dağıtımın PHP'sinde kalır.

- **Agent değişiklikleri.** Agent.VendorLanePlanV1 (salt-okur) ve
  Agent.EnableVendorLaneV1 (`vendor_lane` işi): sınırlama, kaynağın yeri, sonra
  kaynak satırı; tek bir plan özetiyle onaylanır; başarısız bir ilk açma yazdıklarını
  geri alır; otomatik güncellemeler kapalıyken ilk açma reddedilir. Depo kaydı,
  kapatılmış bir depodan kurulu kalanları tutar. Anahtarın geçerliliği paket paket
  okunur. PHP denetim dosyası birimin umask'i altında 0755/0644 yazılır ve bir
  kanıtla onarılır (`php_tool_prove` işi; aynı sürümde bağlama yalnız kanıtlar).
  PostgreSQL: kümeler okuması, kanıtlı ve geri almalı bir port değişikliği
  (`pg_cluster_port`), satır sayısı kanıtlı bir veritabanı kopyası
  (`pg_database_copy`), kaynağı bırakma (`pg_database_drop`) ve bir küme
  veritabanı tuttuğu sürece reddedilen kaldırma. Kaldırma önizlemeleri sistemin kendi
  izlerini ekler (salt-okur, sınırlı).
- **Şema 45'ten 46'ya.** Geçiş 046 `database_servers.cluster` (boş bırakılabilir;
  her eski satırda NULL, o kaydın portundaki küme demektir) ve
  `postgresql_database_moves` tablosunu ekler. alpha.107 Panel'i 46 numaralı geçiş
  defterini reddeder; bu yüzden ona kurtarma, güncelleme öncesi anlık görüntünün geri
  yüklenmesidir; sürüm kurtarma düzeneği geçiş 46'yı sabitler (defter `6ae06313…`,
  şema `b5b65789…`). Sunulan sürümler seçimi bir `panel_settings` satırıdır.
- **Kurtarma.** Yazılamayan bir yol adımı, taze bir depoyu kaynak satırı olmadan
  bırakır; yanıt vermeyen bir port değişikliği eski dosyayı geri koyar, yeniden
  başlatır ve kanıtlar; başarısız olan ya da kanıtlanmayan bir kopya, oluşturduğu
  rollerle birlikte kaldırılır ve kaynağa asla dokunulmaz; kaybolan bir yanıt geri
  okunur, asla yeniden gönderilmez.
- **Kanıt.** Agent 4822 geçti, 29 atlandı; Panel ve iç paketler 7945 geçti, 45
  atlandı, 0 başarısız; web 1906 geçti; sürüm kurtarma düzeneği geçiş 46'yı sabitler;
  bir sahte sunucu üzerinde tarayıcı bakışı (EN ve TR, 1440 ve 390, açık); atılabilir
  bir Debian 13 sanal makinesinde bir gerçek sistem denemesi
  ([deploy/e2e/d038/alpha108-debian13-20261025](../deploy/e2e/d038/alpha108-debian13-20261025/README.md),
  arşiv SHA-256 `effaf7ce…a1604698`); ilk denemesi kümesiz kurulan bir PGDG ana
  sürümünü buldu, bu sürümde düzeltildi. Kurulu bir sunucuda ölçülmedi; Panel'in
  yeniden başlatılması sanal makine denemesinin parçası değildi; pacman ve DNF yolları
  yalnız bileşen testleriyle; Ubuntu 24.04, gerçek paketin sayfa düzenekleriyle,
  sanal makine denemesiyle değil. **Hiçbir P0 işi kapanmaz ya da ilerlemez**;
  P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır.

### Aday v0.1.0-alpha.109 (eski yapılandırmalardan da çalışan kalıcı bir işlem olarak web postası güncellemesi; panelin kökeninde bekletilen web postası arayüzü; kurulum onayları; Agent web postası güncellemesi ve PHP aracı kanıtı yolları; şema değişmez; ilke 1, 2 ve 6; D-022; D-024; D-038; 26 Ekim 2026)

D-025 ilke 2 (kanıtın bir anlamı vardır): bir web postası güncellemesinin sonucu
panelin işlem kaydına yazılır ve ekran onu geri okur; gelmeyen bir yanıt bilinmiyor
olarak söylenir; güncelleme sırasında panel yeniden başlarsa sonuç kurulu sürümden
salt okunarak uzlaştırılır, asla yeniden başlatılarak değil. Kanıt denetimi, giriş
sayfasını ve stil dosyasının CSS olarak gelmesini ister. İlke 1 (sahibin hizmetleri
panelsiz çalışır): denetim konumu yalnız CelikPanel'in kendi biçimindeki
yapılandırmaya, adresleri ve soketleri korunarak eklenir; nginx doğrular; sahibin
değiştirdiği dosya gerekçesiyle reddedilir (D-022). İlke 6 (bir anda bir değişiklik):
güncelleme, satırı son durumuna gelene dek hizmet değişikliği kilidini ve ajan
kirasını tutar; aynı istek kimliği aynı işlemi döndürür.

- **Agent değişiklikleri.** `Agent.UpdateRoundcubeV1` bir şey değiştirmeden ve bir
  PHP aracının kanıtından önce denetim betiği ve nginx konumu yerine konur
  (`CONFIG_OWNER_EDITED` güncellemeyi hiçbir şey değişmeden durdurur). Yanıt, geri
  konan ağacın yanıt verip vermediğini söyler. Web postası kanıtı giriş sayfasının
  adını verdiği stil dosyasını çeker (`asset_unreadable`).
- **Panel değişiklikleri.** `POST /api/v1/service/roundcube/update` bir
  `webmail_update` hizmet işlemi kaydeder ve 202 döner; iş istekten bağımsız bir
  bağlamda sürer; `GET` `last_update` ve `webmail_ready` ekler. Panelin kökenindeki web
  postası panelin sıkı kuralını korur (`script-src 'self'`, `X-Frame-Options: DENY`);
  bu yüzden kendi kökenine kavuşana dek arayüzü orada tasarım gereği çizilmez; yarıda
  kalan bir güncelleme yalnız salt okunur `Agent.WebmailProofV1` geçince "güncellendi"
  der.
- **Şema.** Yok (46): var olan `service_operations` tablosu.
- **Kurtarma.** Başarısız kanıt önceki ağacı bayt bayt geri koyar (alpha.107'den beri
  olduğu gibi); reddedilen denetim konumu önceki nginx dosyasını geri koyar; yarıda
  kalan güncelleme salt okunarak uzlaştırılır.
- **Kanıt.** Agent 4828 geçti, 29 atlandı (`nobody` olarak da); Panel 3448 geçti, 6 atlandı; iç paketler geçer; web 1921 geçti; sahte veriyle tarayıcı bakışı; atılabilir bir Debian 13 sanal makinesinde Frankfurt'un 404'ünü yeniden üreten ve güncellemeyi kanıtlayan bir gerçek sistem denemesi ([deploy/e2e/d038/alpha109-debian13-20261026](../deploy/e2e/d038/alpha109-debian13-20261026/README.md), arşiv SHA-256 `e77d1ab4…960f7ee`); yarış bölümleri yerelde koşturulmadı. Kurulu bir sunucuda ölçülmedi. **Hiçbir P0 işi kapanmaz ya
  da ilerlemez**; P0.1–P0.5 kısmi kalır ve her açık kabul işi açık kalır.

### Aday v0.1.0-alpha.110 (web postası sunucunun kendi nginx'iyle kendi adresinde; panelin /webmail/ yolu yalnız yönlendirir; Ajan web postası adresi yolları; şema değişikliği yok; ilke 1, 2 ve 6; D-022; D-024; D-038; 26 Ekim 2026)

D-025 ilke 1 (sahibin hizmetleri panel olmadan çalışır): adresindeki web postası,
Roundcube'un ağacı ve web postasının bağlı PHP-FPM'iyle sunulan tek bir yerel nginx
dosyasıdır; sertifikası işletim sisteminin zamanlayıcısıyla yenilenen bir certbot
soyudur, nginx'i certbot'un kendi kancası yeniden yükler; panel dururken de yanıt
verir. Sahibin değiştirdiği dosya, certbot çalışırken değişse bile asla üzerine
yazılmaz ya da silinmez (D-022). İlke 2 (kanıtın anlamı vardır): adres yalnız Ajan
onu ad üzerinden HTTPS ile kanıtladıktan sonra kaydedilir (sunulan sertifika soyun
sertifikasıdır; PHP sürümü ve uzantıları; kuralıyla giriş sayfası; CSS olarak stil
dosyası); her genel çözümleyicinin görmediği DNS hazır sayılmaz; gelmeyen yanıt
bilinmiyordur. İlke 6 (bir anda tek değişiklik): kurma ve kaldırma, hizmet değişiklik
kilidi ve kendi ajan işleri altında kalıcı hizmet işlemleridir; aynı istek kimliği
aynı işlemi döndürür.

- **Ajan değişiklikleri.** `Agent.EnableWebmailAddressV1` (`webmail_address` işi),
  `Agent.RemoveWebmailAddressV1` (`webmail_address_remove` işi),
  `Agent.WebmailAddressStatusV1` (salt okunur). `nginx -T` içindeki ad çakışmaları
  (HTTPS, 80 portu, açık genel dinleme adresleri) hiçbir şey değişmeden reddedilir;
  sonraki her hatada dosya eski haline döner, sertifika kalır. Web postasının PHP
  sürümünün yeniden bağlanması ve Roundcube'un kaldırılması adres dosyalarını izler.
  Roundcube'un kendi satırları (`use_https`, `session_samesite`) yalnız
  yapılandırmasının CelikPanel biçimine eklenir.
- **Panel değişiklikleri.** `GET/POST /api/v1/service/roundcube/address`, `POST
  .../check` (salt okunur), `POST .../remove`, yalnız yönetici. `/webmail/` adrese
  yönlendirir ya da panelin sıkı kuralı altında durağan bir sayfa gösterir; Roundcube
  ters vekili kaldırıldı. Yarıda kalan işlemler `Agent.WebmailAddressStatusV1`'den
  salt okunarak uzlaştırılır.
- **Şema.** Yok (46): `panel_settings` (`webmail_address`) ve mevcut
  `service_operations` tablosu.
- **Kurtarma.** alpha.109'a dönüş etkin adresi çalışır bırakır (dosyası ve sertifikası
  yereldir); alpha.109'un `/webmail/` yolu yeniden geri tutulan vekildir. Adres elle
  `rm`, `nginx -t` ve yeniden yüklemeyle kaldırılır.
- **Kanıt.** Ajan 4840 geçti, 29 atlandı (`nobody` olarak da); Panel 3450 geçti, 6 atlandı; iç paketler geçer; web 1947 geçti; sahte veride tarayıcı bakışı (grup 33); atılabilir bir Debian 13 sanal makinesinde atılabilir bir
  test CA'sıyla tek gerçek sistem koşusu ([deploy/e2e/d038/alpha110-debian13-20261026](../deploy/e2e/d038/alpha110-debian13-20261026/README.md), arşiv SHA-256 `cf485342…888497b6`).
  Kurulu bir sunucuda ölçülmedi. **Hiçbir P0 işi kapanmaz ya da ilerlemez**; P0.1–P0.5
  kısmi kalır ve her açık kabul işi açık kalır.

### Dal fix/site-cert-native-renewal (web sitesi sertifikalarını işletim sisteminin certbot'u yeniler; Ajan sertifika verme, yenileme durumu ve lineage yolları; şema değişikliği yok; ilke 1, 2 ve 3; D-040; D-022; D-024; D-031; 30 Ekim 2026)

İlke 1: bu değişiklikle verilen web sitesi sertifikası `/etc/letsencrypt` içinde,
işletim sisteminin zamanlayıcısıyla yenilenen bir certbot lineage'ıdır; nginx live
dosyaları adlandırır, düz sh kancası nginx'i yeniden yükler; Panel ve Ajan gerekmez.
İlke 2: yenileme durumu işletim sisteminin kendi dosyalarından okunur; bilinmeyen
hiçbir şey kaydetmez, bilinen hatanın yerini almaz; sahibin değiştirdiği ayar
`owner_configured` olarak söylenir ve korunur. İlke 3: Ajan yerel lineage'ı yenilemez;
yerine yenisi gelen lineage'a `autorenew = False` yazılır. Şema yok (46); ek
`renewal_status` değerleri `os_<durum>`. Önceki sürüme dönüşte yerel dosyalar sunmaya
ve yenilenmeye devam eder. Kanıt: bileşen testleri ve atılabilir Debian 13 chroot'ta
Pebble'a karşı bir deneme ([deploy/e2e/d040](../deploy/e2e/d040/README.md)). P0.5 yalnız
web sitesi yenilemesi (web ve posta SNI'ı) için ilerledi; yeniden başlatma
ve kalan matris açık; P0.1–P0.5 kısmi kalır.

### Dal fix/cert-mail-known-gaps (önceki sürümün web sitesi sertifikaları işletim sisteminin yenilemesine taşınır; Dovecot 2.3 posta SNI'ı, Ubuntu 24.04 ve Arch ölçüldü; şema değişikliği yok; ilke 1, 2 ve 4; D-040 eki; D-022; D-024; 30 Ekim 2026)

İlke 1: önceki sürümün web sitesi sertifikası bir sonraki yenilemesinden sonra çalışan
Panel'e bağlı kalmaz; 12 saatlik iş onu Yeniden al yoluyla yerel lineage'a taşır
(EAB sağlayıcıları hariç: bilgiler saklanmaz, kart Yeniden al der). İlke 2: başarısız
taşıma `move_failed_<tür>` ve sonraki adımıyla kaydedilir; gelmeyen yanıt hiçbir şey
kaydetmez; sonraki eski yol yenilemesi taşıma hatasını silmez. İlke 4: eski sertifika,
yerel satır etkin olup nginx'in denenmiş yapılandırması onu adlandırana kadar sunulur;
sonraki hatalar yenileme kuyruğunundur; kaydedilmeden kalan lineage açılış
uzlaştırmasıyla silinir; bitimine 14 gün kala başarısız taşıma eski yenilemeye döner.
Matris gerçek Dovecot/Postfix'te SNI el sıkışmalarını ve kancalı yenilemeyi denetler;
Arch Dovecot ve MariaDB ölçülür. Şema yok (46). Kanıt:
[cert-mail-20261030](../deploy/e2e/dns-pair-acceptance/evidence/cert-mail-20261030/).
Kurulu sunucu, gerçek CA ve taşımanın gerçek Ajan/CA ile denemesi ölçülmedi; P0.5 kısmi
kalır.

### Aday v0.1.0-alpha.111 (Beta 1 kurulumu: kurulum sihirbazı v2, kodla katılma, kurulum bağlantısı, DNS sayfası; Ajan DNS kurulumu, geri alma, sertifika ve nokta güncellemesi yolları; şema değişikliği yok; ilke 1, 2, 4 ve 6; D-021 değişiklikleri; D-022; D-024; D-025; D-028 değişikliği; 29 Ekim 2026)

D-025 ilke 1 (sahip yetkisini ve çalışan hizmetlerini korur): iki sunucu DNS'i DNS
yazılımının kendi bölge aktarımıyla çoğaltır, asla panel üzerinden değil; panel ve
ajan durdurulmuşken sahibin yerel `rndc` değişikliği yedeğe ulaştı, sonra fark
edildi ve korundu; yazılım kartında ve DNS sayfasında tek bildirim, asla üzerine
yazılmaz. Kurulumun yazdığı ve sahibin sildiği ya da değiştirdiği kayıt sonraki bir
planla geri eklenmez. İlke 2 (kanıtın anlamı vardır): kaybolan ya da okunamayan
yanıt bilinmiyordur, asla "henüz değil" ya da hata değildir (kayıt kuruluşu
denetimi, genel kayıt okuması, DNS özeti, katılma); doğrulanmış hata, eksik önkoşul
ve bilinmeyen sonuç kendi kodlarını korur; yeni verilmiş sertifika bu sunucunun
saatine göre beklenir, daha büyük kayma saniyesiyle kodlanır. İlke 4 (her
değişiklik bir kurtarma sözleşmesi taşır): adım, yeniden başlatmadan ya da panel
yeniden başladıktan sonra aynı işlem olarak sürer; açılmakta olan sunucu
beklemedir ve hiçbir şey gönderilmez; meşgul sunucu başlatmayı bekletir, bir alt
işlem yalnız hiçbir şeyin çalışmadığı kanıtıyla yeniden kabul edilir; kaybolan
katılma yanıtı aynı istektir ve tek katılma verir; hiçbir paket yerleştirmeyen DNS
kurulumu kendi geri alınmasını kanıtlar. İlke 6 (hazırlık, ilerleme ve erişim
ayrıdır): durum sorgusu asla değişiklik yapmaz; her bekleme kimin işlem yapacağını
ve sıradaki adımı söyler; ana sunucu, yedek hazır olduğunu bildirene kadar
bağlantıyı tutar.

- **Ajan değişiklikleri.** Panel ve posta sunucusu sertifikaları bu saate göre
  geçerli bir yaprak için (en çok iki dakika, salt okunur) bekler, daha büyük
  kaymayı kodlar (`panel_cert_source_wait.go`); hiçbir paket yerleştirmeyen ilk DNS
  kurulumu geri alınmasını kanıtlar (tam makbuz, birim yok, 53 portunda hiçbir şey
  yok); ana DNS sunucusu olarak PowerDNS yalnız denenen 4.9 serisinin Debian'ın
  kendi arşivindeki yapısından; kurulum önizlemesi dağıtım nokta güncellemelerini
  listeler, kurulum yalnız onaylananların tam eşini kabul eder; SpamAssassin ve
  ClamAV'ın yardımcı birimleri hizmetin kendisi sayılmaz.
- **Panel değişiklikleri.** Sihirbazın taslak alanları ve bileşen listesi; `GET
  /api/v1/setup/provider-records`, `/public-records`, `/delegation` ve `GET
  /api/v1/dns/overview` (yalnız yönetici, salt okunur, paylaşılan sınırlı
  yanıtlar); katılma kodları ve kurulum bağlantısı (`/api/v1/setup/peer/...`:
  adlar, hazır bildirimi, bırakma, DKIM), anahtarlı özetler ve anahtar dosyasıyla
  mühürlenen gizli değerler (`k1:`); her yürütmede bir kez katılma bağlaması; DNS
  adımlarından sonra posta; tek posta alıcısı; açılmakta ya da meşgul sunucu ve saat
  kayması için kodlu beklemeler; kayıt güncellemesinde `expected_content`.
- **Şema.** Yok (46): `panel_settings` ile var olan kurulum, DNS ve kayıt tabloları.
- **Kurtarma.** Yarıda kalan adımlar aynı işlem olarak sürer; bilinen hatalar
  sıradaki adımıyla adımda kalır; Planı düzenle başarısız adımı kurtarır. Bir
  kurulumun ortasında alpha.110'a dönüş ölçülmedi; test sunucuları yeniden kurulur
  ve önceki alfa kurulumlarından yükseltme yolu vaat edilmez.
- **Kanıt.** Ajan 4870 geçti, 29 atlandı, ortamdan gelen bilinen bir hata; Panel
  3601 geçti, 6 atlandı; iç paketler geçer; web 1980 geçti; bir laboratuvar ağında
  atılabilir sanal makinelerde temiz kurulumdan dört koşu, dördüncüsü adayın ürün
  kodu `68a9915a0` üzerinde iki sunuculu iki düzen için uçtan uca
  ([deploy/e2e/dns-pair-acceptance/evidence/beta1d-20261029](../deploy/e2e/dns-pair-acceptance/evidence/beta1d-20261029/SUMMARY.md)
  ve yanındaki önceki üç klasör). Gerçek sistemde ölçülmedi: lisans davranışı,
  koşu ortasında meşgul bekleme, büyük kaymada posta sertifikası, yalın 401
  bağlantı reddi, IPv6 ve ters DNS. Kurulu bir sunucuda ölçülmedi. **Hiçbir P0 işi
  kapanmaz ya da ilerlemez**; P0.1–P0.5 kısmi kalır ve her açık kabul işi açık
  kalır.

### Dal fix/a114-f1-update (alpha.113 PowerDNS ana sunucusu güncellemeyi alabilir ve alpha.113'e dönebilir; v3 DNS kanıtına açık Agent bildirimi; şema değişikliği yok; ilke 1, 2, 3 ve 6; D-022; D-024; D-025; 1 Kasım 2026)

- **Olay.** alpha.114 laboratuvar koşusu 1 (E7): sahibin alpha.113'ten
  güncellemesi iki PowerDNS ana sunucusunda da salt-okur denetimde durdu
  (`update_preflight_refused`, `application_compatibility`, `state=unchanged`).
  Bağımsız `verify-dns-application`, alpha.81'de hiçbir sürüm v3 yazmadan konan
  bir kapıyla her v3 durum, sahiplik ve günlük belgesini reddediyordu; yeni
  PowerDNS ana sunucuları o günden beri v3 yazıyor. Katılan PowerDNS yedeği
  güncellendi: v3 yalnız ana sunucuya ait bir kayıttır
  (`ValidateNativeCatalogStateV3` birincil rol ister) ve yedeğin ayrık v2
  belgeleri iki sürümün de taşıdığı v2 bildirimiyle kabul edilir. Denetleyicinin
  210 baytlık girişi ayrıca 240 baytlık güncelleyici satırında nedeni kesiyordu.
- **Sözleşme.** Agent yerel sözleşmesine baytlara bağlı, isteğe bağlı
  `dns_native_catalog_policy: pdns-native-catalog-v3` eklenir; denetleyici bunu
  Debian 4.9 ve Arch 5.1 işaretlerine sabitler, hiç genişletmez (yeni işaret ya da
  belge şeması yeni değer ister). alpha.113, hiçbir Agent bildiremeden v3 yazdı:
  Agent'ı imzalı sözleşmesindeki tam kaynak commit'iyle (`d3f3a323d`, v2 kanıt ve
  benimseme okuyucu bildirimleriyle) kabul edilir; DNS kanıt paketi, Agent DNS motoru
  kodu, kurtarma çalışma ortamı ve sözleşme o commit ile alpha.114 tümleştirme tabanı
  arasında bayt bayt aynıydı. Önceki sürümlerin Agent'ları v3 için reddedilmeye,
  v4 günlükleri reddedilmeye devam eder.
- **Kurtarma.** alpha.113'e uygulama geri dönüşü yerel DNS kanıtını yerinde
  bırakır; adayın çalışma ortamı geri gelen alpha.113 Agent'ını bu kanıt için kabul
  eder. Ret yine hiçbir şeyi değiştirmez; satırı sahibe bütün ulaşır, bildirim
  hizmetlerin çalıştığını, sunucuda yapılacak bir şey olmadığını, aynı sürümün aynı
  yerde duracağını ve sonraki adımın düzeltilmiş sürüm olduğunu söyler (TR/EN).
- **Kanıt.** Yalnız bileşen testleri: iki işaret × durum, sahiplik, ikisi birden,
  günlük ve v1 günlüklü durum × güncel, alpha.113, bildirimsiz ve yabancı biçimli
  Agent'lar, kanıt baytları değişmeden; katılan yedeğin v2 kanıtı; ROADMAP.md'deki en
  yeni yayımlanmış sürüm `NativeCatalogV3Releases` içinde yoksa ya da işaretleri iki
  yönde karşılanmıyorsa düşen test. PowerDNS ana sunucusunun gerçek 113 → 114
  güncellemesi ve 114 → 113 geri dönüşü henüz ölçülmedi. **Hiçbir P0 işi kapanmaz**;
  P0.3/P0.4 kısmi kalır.

### Dal fix/a114-h2-update-quiesce (reddedilen güncelleme panel ve Agent'ı çalışır bırakır; durmuş quiesce aşaması kurtarılabilir; şema değişikliği yok; ilke 1, 3 ve 4; P0.3; D-024; D-025; 1 Kasım 2026)

- **Olay.** alpha.114 lab koşusu 3 (Arch): tamamlanan geri alma denemesinden 11 sn
  sonra alpha.113'ten güncelleme quiesce aşamasını yayımladığında panelin kendi
  30 saniyelik yeniden denemesi ayrıcalıklı bir Agent işlemi başlatmıştı. Ön Agent
  denetimi doğru biçimde reddetti (`agent_idle`). İptal ise her koordinatörün
  cgroup'unda yalnız MainPID olmasını istedi; meşgul Agent'ın cgroup'unda o işlemin
  yardımcı süreçleri de vardı. İptal güvenli kapalı kaldı, `quiesce.pending`
  korunarak iki koordinatör de durduruldu. Sonraki her kurtarma denemesi ve sahibe
  yazdırılan tek seferlik yeniden deneme özgün süreçlerin yeniden canlı olmasını
  istediği için hiç başaramazdı: panel `failed`, Agent `inactive`, kurtarma üç
  denemeden sonra durdu. Barındırılan hizmetler çalışmaya devam etti. İptal kodu
  alpha.113'tekiyle aynıydı.
- **Sözleşme.** İptal her koordinatörü bir kez sınıflar: kaydedilmiş tam süreç
  (durum, MainPID, başlangıç zamanı) sürdürülür, MainPID yanında yardımcı süreçlere
  izin verilir; durduğu kanıtlanan kayıtlı etkin süreç (önceki güvenli kapalı iptal,
  çökme ya da yeniden başlatma; başlangıç koruması systemd'nin onu yenilemesini
  engelledi) ancak tam işaretçi kaldırıldıktan sonra, önce Agent sonra panel olmak
  üzere yeniden başlatılır ve doğrulanır; başka her süreç güvenli kapalı kalır.
  Dondurma ve yükseltme kanıtları katı tek-PID kuralını korur. Kilitsiz ön Agent
  denetimleri (quiesce yayımından önce ve hemen sonra) süren Agent işleminin ya da
  paket yöneticisinin bitmesi için en çok 60 sn, 3 sn aralıkla bekler; bilinmeyen
  veya güvensiz kanıt ile kilitli ve dondurulmuş kanıtlar hiç beklemez.
- **Kurtarma.** Ret artık `update_preflight_refused`, adım `agent_idle`,
  `state=unchanged` ile ve iki koordinatör çalışırken biter. Koşu 3 durumunda kalan
  sunucu, bu güncelleyiciyi taşıyan sürümle bir sonraki otomatik denemede ya da
  sahibin yeniden denemesinde kurtulur. Başarısız yeniden başlatma tam işaretçiyi
  yeniden kurar ve kurtarma zamanlayıcısıyla sınırlı kalır. Kalan açık: kurtarma
  süreci işaretçi kaldırılması ile yeniden başlatma arasında öldürülürse
  koordinatörler, yeniden açılışa ya da `systemctl start` komutuna kadar işaretçisiz
  ve durmuş kalır.
- **Kanıt.** Yalnız bileşen testleri (`deploy/test-update-quiesce-exit-contract.sh`,
  `deploy/test-update-enrollment-preflight.sh`, `deploy/test-bootstrap-update-contract.sh`):
  meşgul, dondurulmamış ve yardımcılı Agent ile koşu 3 reddi; yardımcılı askıdaki
  Agent; iki koordinatör durmuş; biri çalışan biri durmuş; başarısız yeniden
  başlatma; beklenmeyen çalışan birim. Gerçek Arch dizisi henüz yeniden ölçülmedi.
  **Hiçbir P0 işi kapanmaz**; P0.1/P0.3 kısmi kalır.

### Dal fix/a118-setup-dns (Agent'ın hiç kabul etmediği kurulum DNS işlemi bilinmeyen sonuçta kalmaz, bekler ve sürer; şema değişikliği yok; ilkeler 2 ve 4; P0.4; D-021; D-024; D-025; 2026-11-03)

- **Olay.** alpha.118 adayı laboratuvar D1, iki temiz Debian 13 kurulumundan birinde:
  kurulum `01-dns` adımı `server_setup_dns_result_unknown` durumunda kaldı; denetim
  kaydında aynı saniyede `setup.accepted` ve `setup.reconcile_required` vardı;
  değişim `activating` durumunda kaldı, PowerDNS hiç kurulmadı ve Agent'ın değişiklik
  defterinde istek için iş yoktu (kurulumdan beri değişmemişti). Kurulumun DNS adımı
  değişimi Agent'tan makine kirasını istemeden önce kaydeder; Agent kirayı defterine
  yazmadan reddetti (örneğin paket yöneticisi ya da makine kilidi meşguldü), bu
  yüzden başarısız iş ve geri alma kanıtı hiç oluşamadı. Günlüğe hiçbir şey
  yazılmadı. Kod yolu alpha.117'den beri değişmedi (bilinmeyen süre sınırı
  alpha.81'den beri): alpha.118 gerilemesi değil, eski ve ara sıra görülen bir hata.
- **Sözleşme.** "Hiç kabul edilmedi" salt-okur kanıtlanır: tam ilk kurulum değişimi
  hâlâ bağlı, `activating` evresinde ve kabul işaretçisiyle durur; Agent istek için
  iş ve tutma bildirmez; DNS değişim günlüğü yoktur; hiçbir DNS motoru çalışmaz; işin
  yokluğu çalışma durumu okunduktan sonra yeniden okunur. Kanıt varsa adım bekler
  (tipli meşgul retti için `server_setup_host_busy`, değilse
  `server_setup_dns_not_admitted`) ve sonraki geçiş aynı isteği aynı sahip
  kimliğiyle yeniden ister. Agent istek başına ve makine başına tek kira verir; ikinci
  bir değişiklik başlayamaz. 30 dakikalık sınır aşılınca kanıt DNS kilitleri altında
  yinelenir ve ayrılan işlem değişmeden bırakılır (`rolled_back`, denetim
  `change_not_committed`); adım `server_setup_host_stayed_busy` ya da
  `server_setup_dns_not_admitted_failed` ve "Düzeltilmiş planı incele" ile durur.
  Geri almayı kanıtlamak için başarısız Agent işine ihtiyaç duyan sahibin DNS
  uzlaştırması (Sunucu → DNS) da böyle bir işlemi aynı kanıtla bırakır. Kanıt yoksa
  önceki uzlaştırma/bilinmeyen yolu değişmez.
  Kurulum DNS hatası artık günlüğe yazılır.
- **Kurtarma.** D1 durumunda kalmış bir sunucu: sahibin panel güncellemesi paneli
  yeniden başlatır; açılış kurtarması (değişmedi; kaynaksız kurulum işlemini çalışma
  durumu kanıtıyla bitirir) işlemi hiçbir şeyi kısıtlamadan geri alınmış kaydeder;
  kurulum `server_setup_dns_rolled_back` gösterir ve sahip Düzeltilmiş planı
  incele'yi seçer. Yeniden başlatma olmadan sonraki kurulum geçişi aynı isteği
  yeniden ister. Kalan açıklar: laboratuvar koşusundaki ret nedeni kaydedilmedi ve
  gerçek sistemde yeniden üretilmedi; iş yokken motor çalışıyorsa ya da günlük
  duruyorsa sonuç sahibin durum komutu için bilinmeyen kalır; yalnız kaynaksız ilk
  kurulumlar kapsanır (motor değişikliği ya da yeniden kurulumun reddedilen kirası
  önceki yolda kalır); Agent reddedilen kira için hâlâ bir şey yazmaz.
- **Kanıt.** Yalnız bileşen testleri (`cmd/panel/server_setup_dns_not_admitted_test.go`):
  laboratuvar sırası (kabul, sonra kira reddi; önceki kodda bilinmeyen sonuçla
  başarısız olur), meşgul yeniden deneme, aynı isteğin tek değişim çağrısıyla
  sürmesi, süren iş / kalan günlük / çalışan motorun asla başlamamış sayılmaması,
  meşgul ve düz ret için bekleme ve sınırlı bırakma, ardından düzeltilmiş planın
  kurulması; sahibin uzlaştırmasıyla bırakma; yeniden başlatmada kısıtlamadan
  bitirme. Gerçek sistem koşusu yok. **Hiçbir P0 işi kapanmaz**; P0.4 kısmi kalır.

### Dal a133/dnsproof4 (DNS eş denetim kaydının yarım kalan değişikliğini sonraki deneme tamamlar; kanıtlanamayanın kendi nedeni var; şema değişikliği yok; ilkeler 2, 3 ve 4; P0.4; D-024; D-025; 2026-11-13)

- **Olay.** alpha.133 lab'ı, boşta sunucu, BIND yedekli PowerDNS ana sunucu:
  alpha.132'de kendiliğinden bir yeniden denetim, önceki silmenin tüketilmiş
  denetim kaydını kaldırırken hazırlığın 8 saniyesini doldurdu. alpha.132'nin
  kaldırması kaydı boş bir mezar taşıyla takas ediyor, sonra bir şey silmeden
  önce bitiş denetimini (adımın bağlamında tam yerel DNS denetimiyle) çalıştırıyordu
  (`v0.1.0-alpha.132`'de `internal/dnspeerjournal/store_linux.go` 231-288); süre
  dolunca takastan sonra bu denetim başarısız oldu ve iki dosya da kaldı: 0 baytlık
  kayıt dosyası ve tüketilmiş kaydı tutan `.dns-peer-retired-*`. `455b31173` her özel
  ara dosyayı reddetti (`countOrphanStages`) ve hiçbir şey onarmadı; ekran kimsenin
  bir şey yapması gerekmediğini söylerken silme hiç bitmedi.
- **`455b31173`'te kalan neden.** Günlüğe artık bağlam ulaşmıyordu (tutulan
  denetimler), ama takas ile son silme arasında öldürme, elektrik kesintisi ya da
  bir hata (tutulan denetimin başarısız olması, fsync ya da silme hatası) aynı durumu
  bırakıyordu; takastan önce ya da sonra öldürülen bir yazma da bir ara dosya
  bırakıyordu ve her biri sonraki bütün kanıtları durduruyordu. Ayrıca bir dizin
  tanımlayıcısında ilkinden sonraki her ara dosya listelemesi dizinin sonundan
  okuyup hiçbir şey görmüyordu.
- **Değişiklik.** Kaldırma, tutulan kilitler altındaki aynı bitiş kanıtından sonra
  kaydın özel bir ada tek bir `RENAME_NOREPLACE` ile taşınmasıdır; ardından hiçbir
  şey onu durduramaz ve tamamlanması (kimlik denetimi, fsync, silme, fsync) onarımın
  kullandığı yordamdır. `Recover` (iki günlükte de) hazırlıkta tutulan denetimler
  altında önce çalışır ve tam olarak şu durumları tamamlar ya da geri alır: yok ya da
  geçerli bir kaydın yanında boş ara dosya (silinir); yok ya da 0 baytlık bir kaydın
  yanında, işlemi tutulan kilitler altında okunan iş kaydında bitmiş-yayımlanmış
  görünen kaldırılmış kayıt (silinir, önce 0 baytlık kayıt); yok bir kaydın yanında
  denetim ara dosyası (hiç yayımlanmadı, silinir); içeriğiyle kaydın önceki hâli ya
  da hiç yayımlanmamış sonraki hâli olan denetim ara dosyası (silinir). Hiçbir zaman
  kayıt yazmaz ya da geri koymaz. Gerisi (iki ara dosya, yabancı ya da güvensiz
  dosyalar, tek başına 0 baytlık kayıt, bir kaydın yanında kaldırılmış kayıt, işlemi
  bitmemiş kaldırılmış kayıt) ve iş kaydının bitmiş göstermediği başka bir işlemin
  kaydı `dns_peer_journal_unresolved`'dır: dokunulmaz, kendiliğinden yeniden
  denetlenmez, yöneticilere tek bildirim gider, ekran yöneticiyi ve tek sonraki adımı
  adlandırır. Ara dosya listelemeleri dizini baştan okur.
- **Tek kullanım neden korunur.** Bir yanıt yalnız ConsumeOnce ile, etkin denemenin
  günlükteki güncel bekleyen kaydına karşı kabul edilir. Onarım yalnız bu kayıt
  olmayan dosyaları ya da işlemi bitmiş bir kaydı siler; kabul edilebilir yanıtları
  yalnız azaltabilir ve her sonraki denetimin yeni bir nonce'u vardır. Hiç
  yayımlanmamış bir ara dosya hiç gönderilmedi (yayım, takastan önce biter). Bitmiş
  bir silmenin kanıtı tüketilmiş kayıt değil, iş kaydının bitiş makbuzudur; böyle bir
  durum olmayan sahip değişiklikleri incelenmek üzere kalır.
- **Ekran.** Silme durumu `follow_up` (`automatic`, `stuck`, `stopped`, `person`) ve
  `next_check_at` alanlarını kazanır. Alan Adları kutusu kitin Guidance bloğudur: ne
  bekliyor, tek cümleyle neden, kim yapar ("Sizin bir şey yapmanız gerekmiyor" yalnız
  `automatic` için), sonraki adım, sonraki denetimin saati, sayfanın kendi düğmesi ve
  yalnız yöneticiler için kapalı Ayrıntılar altında komutlar. Silme penceresi ve
  bildirim aynı cümleleri kullanır (yeni tembel yüklenen ekran parçası
  `deletionGuide`; açılış yolunda 0,11 KiB gzip kaldı).
- **Kanıt.** WSL konuğunda bileşen ve üretim yolu testleri: lab durumu, Frankfurt'un
  sağlam durumu, alpha.133 ve alpha.132 kaldırmasının ve her yazmanın her dosya
  işleminde durma (o işlemdeki dizinin kopyası), onarımın içinde durma, reddedilen
  durumların değişmemesi, dizinde hiçbir şey kalmaması, onarımdan sonra hazırlığın
  süresinin dolması, süresi geçmiş adım bağlamı; panel: çözülemeyen neden için
  kendiliğinden deneme olmaması ve tek bildirim, `follow_up` değerleri. Henüz gerçek
  sistem koşusu yok; lab `a133-idle` anlık görüntüsünü yeniden koşar.
- **Kalan.** İş kaydından düşmüş (128 işin ötesi) ya da başarısız bir işlemin kaydı
  kaldırılmaz, çözülemeyen sayılır. Çözülemeyen durum için sahip eylemi yok (öneri:
  adı yazılarak onaylanan "denetim kaydını kenara koy ve yeniden denetle"). Elektrik
  kesintisine dayanıklılık dosya sisteminin dosya ve dizin fsync'ine uymasına
  bağlıdır; bir ara dosyanın yazılması ile fsync'i arasındaki elektrik kesintisi,
  baytları kayıt olmayan tam boyutlu bir ara dosya bırakabilir: bu durum
  onarılmaz, çözülemeyen sayılır. Silmenin diğer nedenleri önceki uzun
  metinlerini korur. **Hiçbir P0 işi
  kapanmaz**; P0.4 kısmi kalır.
- **İnceleme düzeltmeleri (aynı dal, 2026-11-13).** Yöneticilere bir yayın için
  giden tek bildirim artık güncel durumunu söyler: takılan bir yayın "bir kişi
  yapmalı" durumuna geçince aynı bildirim yeni metni alır, yeniden gösterilir ve
  yeniden postalanır (`reviseAccountNotice`); yönetici bir şey yaptıktan sonra
  neden değişince ve yayın bitince kaldırılır. Silme penceresi, toplu silme notları
  ve DELETE yanıtı sunucunun `follow_up` alanını izler: yalnız `automatic` kimsenin
  bir şey yapması gerekmediğini söyler; pencere komutlar için kutunun Ayrıntılar'ına
  yönlendirir; Diğer → Sil…'e yalnız yönetici gönderilir, satırı Sil sunmayan bir
  neden için asla (`dns_peer_catching_up` takılma bildirimi dahil). Bir kanıt
  adımının süresi dolduktan sonra bulunan durum (çözülemeyen kayıt, eşleşme,
  Agent'ın kendi önkoşulu) kendi kodunu korur. Çözülemeyen nedenin API yedek
  metninde komut ya da özel yol yok. Sahibin sunucusu biçiminde test eklendi
  (istek denemesi 4, iş kaydı denemesi 183, bu silme 162. denemede bekliyor).
- **Yalnız root ile çalışan testler.** Günlük deposu testleri
  (`internal/dnspeerjournal`, `internal/pdnspeerjournal`) root ister;
  `cmd/agent/dns_engine_peer_journal_repair_linux_test.go` içindeki üretim yolu
  testleri ayrıca boş, özel bir agent-private dizini ve
  `CELIKPANEL_TEST_REAL_PEER_JOURNAL=1` ister. CI bunları atlar. Geliştirme
  konuğunda root olarak yukarıdaki İngilizce bölümdeki komutla çalıştırılır;
  `dns_engine_peer_journal_repair_linux_test.go` testlerinden hiçbiri SKIP
  dememelidir.

### Dal a133/proofwait (yanıt vermeyen yedek DNS sunucusu her zaman beklemedir; kendiliğinden yeniden denetimler yalnız çözülemeyen denetim kaydında ya da bu sunucuda sahibin değişikliğinde durur; şema değişikliği yok; ilkeler 1, 3 ve 4; P0.4; D-022; D-024; D-025; 2026-11-13)

- **Olay.** alpha.133 lab'ı, ikinci boşta çalışma (`194a4b4e4`), PowerDNS ana
  sunucu ve SSH bağlantı noktası engellenmiş bir BIND yedek: `w9.test` için iki
  yeniden denetim `dns_peer_proof_timeout:peer_exchange` (`exchange=10.001s`),
  üçüncüsü `dns_peer_inspection_unknown` (`exchange=10s`) ile bitti. Yedek
  yeniden yanıt verdikten sonra da silme, biri Diğer → Sil…'e basana kadar
  bekledi; kutu tek bir jargon satırıydı.
- **Neden.** Değişim adımının bağlamı ile bağlayıcının kendi yoklayıcı süresi
  aynı an için iki zamanlayıcıdır: `net`, bağlantının yazma süresini
  `ctx.Deadline()`'dan koyar (Go 1.26.5'te `net/fd_unix.go` 78-82) ve
  `ctx.Done()` henüz açıkken yoklayıcının zaman aşımını döndürür (119-125).
  Aktarım o zaman `peer_inspection_unavailable` döndürdü (`194a4b4e4`'te
  `internal/dnspeertransport/transport_linux.go` 239-241) ve `stepWithin`
  `ctx.Err()`'i boş okudu (`cmd/agent/dns_engine_peer_budget.go` 183); dokuzda
  bir, çalışma zamanının hangi zamanlayıcıyı önce çalıştırdığıdır. Panelin
  işçisi her kod için "next automatic re-check in 1m0s" yazdı ama
  `dns_peer_inspection_unknown` yeniden denetlenmiyordu
  (`cmd/panel/dns_peer_pending_guidance.go` 61-77). Davranış koda uyuyordu;
  günlük satırı yanlıştı.
- **Aktarım.** SSH değişimi hatalarını ayırır. Yanıt yok (`peer_no_answer`):
  bağlanma başarısız (reddedildi, yol yok, zaman aşımı), bağlantı sunucu
  anahtarından önce bitti, sıfırlandı ya da süresi doldu, ya da komutun
  sonucundan önce koptu. Kabul edilemeyen yanıt: sunucu anahtarı denetiminden
  önce başarısız anahtar değişimi (doğrulanmayan sunucu anahtarı imzası, ortak
  anahtar algoritması yok, protokol hatası, ilk baytları `SSH-` olmayan başka
  bir hizmet), kayıtlı anahtarın ya da oturumun reddi, çok büyük yanıt,
  sıfırdan farklı çıkış. Sabitlenmişten başka bir SSH sunucu anahtarı
  `peer_host_key_changed`; bu sunucunun kendi kaydı ya da anahtar dosyası
  `peer_enrollment_invalid` olur ve `Inspect` bunları geçirir. Agent yanıt
  yokluğunu `dns_peer_proof_timeout:peer_exchange`'e, başka sunucu anahtarını
  yeni gözden geçirilmiş `dns_peer_enrollment_changed:host_key`'e, bu sunucunun
  anahtarını `dns_peer_enrollment_changed`'e, gerisini
  `dns_peer_inspection_unknown`'a eşler.
- **Adım sınırı.** Bir adım süresinin dolup dolmadığını süre sınırından da
  okur (`dnsPeerStepDeadlineMargin`, 100 ms), ama yalnız süresi dolan bir
  denetim, değişimin "yanıt yok"u ya da gözden geçirilmiş kodu veya bulgusu
  olmayan bir hata için. Gözden geçirilmiş kod ya da bulgu (bir yoklamanın ya da
  son yeniden denetimin bulduğu sahip değişikliği, yedeğin verdiği yanıt)
  kodunu korur; onun için yalnız `ctx.Err()` karar verir.
- **Yeniden denetim kuralı** (`transport.DNSPeerPendingStopsAutomaticRechecks`;
  Agent'ın günlük satırı, panel ve web için tek kural). Kendiliğinden yeniden
  denetimler, başka bir denetimin sonucu kanıtlanabilir biçimde
  değiştiremeyeceği yerde (`dns_peer_journal_unresolved`) ya da durumun, sunucu
  sahibinin bu sunucunun DNS'ini elle değiştiriyor olabileceğini söylediği
  yerde durur (`dns_peer_owner_edit_unknown`, yalın ya da `operation_attempt`,
  `engine_state`, `active_engine`, `native_binding`, `deletion_receipt`,
  `producer_catalog`, `catalog_probe`, `authority` denetimleriyle): CelikPanel
  sahibin değişikliğinin üzerinden kendiliğinden iş yapmaz (D-022) ve yeniden
  denetim `RecoverZone`'u çalıştırır; onun ön denetimleri bu değişikliklerin
  birkaçını her Agent değişikliğini bekleten belirsizlik sayar
  (`cmd/agent/dns_engine_rpc.go` 313-345 ve 412-443; PowerDNS bölge satırları,
  `dns_engine_pdns.go` 975-987; tek etkin motor, `dns_engine_host.go` 3218;
  BIND dönemi, eski durum ve tek etkin denetimleri, 1209-1251 ve 1331).
  Yedek tarafındaki `transfer_observed` ve `zone_answered` denetimleri bu yerel
  ön denetimlerden sonra, yayılımın içinde gözlenir ve yayılımın her sonucu
  bekleme olarak sarılır (`dns_engine_pdns_propagation.go` 263-276,
  `dns_engine_bind_propagation.go` 184); kendiliğinden kalırlar. `authority` bu
  sunucunun katalog seri numarasını izleyebildiği için kişi durumudur. Diğer
  her neden 15 sn'den 5 dk'ya ikiye katlanarak yeniden denetlenir, nedeni ne
  olursa olsun üst üste altı bekleme sonucundan sonra "takıldı"; hiçbir şeyin
  yeniden denetlemediği bir duruma dönmez. Gözden geçirilmiş bekleme sonucu
  olmayan tekrarlanan hatalar kendiliğinden denemeleri yine bitirir
  (`stopped`, ilke 4).
- **Bildirimler.** Her kişi durumu yöneticilere tek bildirim gönderir
  (`takePersonNotice`); neden değişince kaldırılır. Takılma bir kez bildirilir;
  takılmanın nedeni değişince saklanan metin yeniden gösterilmeden ve
  postalanmadan yerinde güncellenir; metni değişmeyecek bir bildirime
  dokunulmaz. Silmenin bildirimi Alan Adları sayfasını açar.
- **Ekran.** Her gözden geçirilmiş neden neden, kim yapar, tek sonraki adım ve
  nasıl süreceğini söyler (web kılavuzu, `deletionGuide` ve `deletionGuidePeer`
  parçaları); bu sunucuda sahibin değişikliği yöneticiyi adlandırır, "değişikliği
  tamamlayın, ardından Diğer → Sil…" der ve kendiliğinden biteceğini asla
  söylemez; değişen sunucu anahtarı, erişimi yeniden kurmadan önce gerçek bir
  yeniden kurulum ya da anahtar değişikliğinin doğrulanmasını ister (bunun için
  düğme yok; adımlar Ayrıntılar altındaki dns-peer-enroll aracıdır). Liste
  bekleyen silmeyi her durumda, başarısız bir okumadan sonra da okumayı sürdürür.
- **Kurtarma.** Güncellenmiş panelde yeniden denetlenen bir kodla bekleyen silme
  sonraki taramada yeniden denetlenir ve neden ortadan kalkınca biter. Bu
  sunucuda sahibin değişikliğiyle bekleyene dokunulmaz; yönetici değişikliği
  bitirdikten sonra Diğer → Sil…'e basar. Saklanan biçim değişmez;
  `dns_peer_enrollment_changed:host_key` mevcut hata kodu alanında yeni bir
  bileşik koddur (eski bir panel yalın nedenin metnini gösterir).
- **Kanıt.** WSL konuğunda bileşen ve üretim yolu testleri: her biçim için
  yerel döngü sunucularına ve bağlayıcılara karşı gerçek SSH değişimi
  (reddedildi, yarışan bağlayıcı zamanlayıcısı, önce bağlam, yol yok, sessiz
  bağlantı noktası, sıfırlama, komuttan sonra kopma, başka sunucu anahtarı,
  doğrulanmayan imza, yalnız RSA anahtarlı sunucu, bağlantı noktasında başka
  hizmet, anahtar reddi, oturum reddi, sıfırdan farklı çıkış, eksik yerel
  anahtar); w9 dalgası; sınırdan 50 ms önce gelen gözden geçirilmiş bulgular;
  panelin uzlaştırıcısı w9 dizisinde, reddeden yedekte, bu sunucunun her sahip
  değişikliği denetiminde (taramalar boyunca ve yeniden başlatmadan sonra Agent
  çağrısı yok, tek bildirim, basış sürdürür) ve değişen nedenlerde; her kod ve
  bileşik için web koruması; ikinci sekmedeki ve başarısız okumadan sonraki
  liste. Gerçek sistemde çalıştırılmadı.
- **Yeniden inceleme düzeltmeleri.** Değişimden sonraki katalog denetimi
  sırasında yanıt vermeyi bırakan yedek (bu sunucunun kendi kataloğu
  eşleşirken yoklaması `dnsPeerBehind`), aynı gözlem için dalganın okuması
  olan `dns_peer_catching_up` olur, `owner_edit_unknown:catalog_probe` değil
  (`dns_engine_peer_after_inspection.go`); `catalog_probe` bu sunucunun kendi
  farkı için kalır. Kişi kodlarını üreten her yer bir kez gözden geçirildi;
  hepsi yalnız yerel kanıt okur: yerel yeniden denetimler
  (`recheckBINDPeerLocalEvidence`, `recheckPDNSPeerLocalEvidence*`,
  `recheckPDNSNativeBindingAt`, kaydedilen üretici kataloğu), iş kaydı denemesi
  (`peerCurrentPendingCodeAt`), BIND yapılandırması
  (`pendingExactBINDV3OwnerEdit`), `catalog_probe` ve `authority` (bu sunucunun
  kaydı) ve denetim kaydı uzlaştırması (`dns_peer_journal_unresolved`).
  Uzlaştırıcının, süren bir işi bekleyen kendi denemesi, iş durdurucu bir kodla
  beklemede biterse artık kurtarmayı çalıştırmaz (`reconcileDNSZoneEngineLease`);
  bir kişinin basışı yine çalıştırır. Sunucu anahtarı Ayrıntıları aracın kabul
  ettiği sırayı verir (`primary-revoke`, yalnız kayıt dosyasını kenara alır ve
  DNS çoğaltmasını sürdürür; ardından ilk kurulum adımları); kurulum var olan
  bir erişimin yerine asla yenisini koymaz ve yönlendirme artık bunu söylemez.
- **Açık.**
  - Bu sürümden önce kendiliğinden olan kodlar (`dns_peer_catching_up`,
    `dns_peer_proof_timeout`, `dns_peer_journal_unknown`) ve bu sürümün yeniden
    denetlediği kodlar, sahip bekleme sırasında bu sunucunun DNS'ini
    değiştirirse aynı Agent beklemesine yine ulaşabilir: sonraki yeniden
    denetimin `RecoverZone` ön denetimleri değişikliği belirsizlik sayar. Doğru
    düzeltme, iki `RecoverZone` yolunda da sahip değişikliği biçimli her ön
    denetim hatasını, `pendingExactBINDV3OwnerEdit`'in BIND yapılandırma
    denetimi için yaptığı gibi bekleyen bir sahip değişikliği olarak
    sınıflandırmaktır. Denenmedi.
  - Sonucu değişmeyen yeniden denetlenmiş bir deneme yaklaşık dört satır yazar
    (Agent'ın "stopped at step", "step times … outcome" ve "recovery remains
    pending" satırları ile panelin "still waits" satırı), yavaş aralıkta 5
    dakikada bir; Agent'ın üç satırını bire indirmek küçük bir değişiklik
    değil, bırakıldı.
  - Metni kaldırılan bir bildirimle aynı olan yeni bir kişi dönemi yeniden
    gösterilmez (kabul edilebilir: o kodları yalnız bir basış değiştirir).
  - Güncelleme sırasında bir alpha.132 paneli güncellenmiş Agent ile konuştuğu
    birkaç saniye boyunca yeni bileşik kodu
    `dns_peer_enrollment_changed:host_key` gözden geçirilmemiş sayar
    (önceki bileşik kodlarla aynı sınıf).
  - Gerçek sistemde ölçülmedi; lab w9'u yineler. **Hiçbir P0 işi kapanmadı**;
    P0.4 kısmi kalır.

### Dal a134/certcover (alan adının sertifikası neyi koruduğunu söyler ve mail.<alan adı> adını varsayılan olarak kapsar; şema 77 -> 78; ilke 1, 2 ve 4; P0.5 değişmedi; D-022; D-024; D-025; 2026-11-13)

- **Kusur.** Sahibin bildirimi: sitenin sertifikası `mail.<alan adı>` adını
  kapsamıyordu; bu adla ayarlanmış programlar uyarı veriyordu ve hiçbir ekran
  sertifikanın hangi adları koruduğunu söylemiyordu. Tasarım:
  [CERTIFICATE-COVERAGE.md](CERTIFICATE-COVERAGE.md).
- **Sözleşme.** Yeni sertifika isteği `mail.<alan adı>` adını yalnız posta bu
  sunucudaysa ve genel DNS adı burada gösteriyorsa içerir; başka yeri gösteren,
  adresi olmayan ya da denetlenemeyen ad dışarıda kalır ve istek sürer; hiçbir
  sertifika kuruluşundan başarısız olacak bir ad istenmez. Posta sertifikayı
  yalnız o ad için sunar; sunucunun posta adı her bağlantı noktasında kendi
  sertifikasını korur, programlara söylenen ad değişmez. Var olan sertifikalar
  kendiliğinden yeniden alınmaz: liste eksiği tek eylemle gösterir ("Posta adını
  da kapsa"); bu eylem adı açıkça ister ve ad artık burayı göstermiyorsa hiçbir
  kuruluşa sorulmadan reddedilir. Burayı göstermeyen ad karşılanmamış önkoşuldur
  (kendi etiketi, kimin ne yapacağı, gösterilecek adres, salt-okur "Yeniden
  denetle"); hata değildir.
- **Şema geçişi.** 078 göçü `domains.mail_clients_use_own_name` (0/1, varsayılan 0)
  ekler ve etkin sertifikası daha önce postayı koruyan her alan adı için 1 yazar;
  güncellemeden sonra hiçbir programa başka ad söylenmez. Eklemelidir; önceki
  sürüm 078 içeren kaydı reddeder; geri dönüş güncelleme öncesi anlık görüntüden
  geri yüklemedir (D-025).
- **Kurtarma.** İstek eskisi gibi hazırlık alanında yürür (D-029): reddedilen ya da
  başarısız istek eski sertifikayı, dosyalarını ve postayı değiştirmez. Posta yeni
  adı sunmaya bilinen bir hayır derse kayıt ve posta geri alınır ve yanıt bunu
  söyler ("Postada da kullan" yeniden dener); sonucu bilinmeyen adım mevcut
  bekleyen durumunu ve yeniden denemesini korur. Panel yokken yenileme certbot'un
  kendi zinciri ve yerel dağıtım kancasıdır, değişmedi (P0.5); panelin hâlâ
  kendisi yenilediği sertifika posta adını korur ve yenisinde ister.
- **Kanıt.** WSL konuğunda bileşen testleri ve `web/tests/certificate-coverage-alpha134.test.mjs`.
  Gerçek sertifika kuruluşu yok, gerçek sistemde çalıştırılmadı; lab adımları
  CERTIFICATE-COVERAGE.md §8'de. **Hiçbir P0 işi kapanmadı.**

### Dal a134/progbackup (site yedeği sitenin programını, Python uygulamasını ve hizmet uygulaması verisini içerir; paket bildirimi sürüm 3; Agent yedek ve geri yükleme yolları; şema değişikliği yok; ilkeler 1, 2 ve 4; D-022; D-024; D-025; 2026-11-12)

- **Kusur.** Bir sahibin sunucusunda salt-okur bulundu: dosya ve tam yedek
  yalnız `public_html`'i arşivliyordu; program sitesinin `app/` klasörü
  (program, yapılandırma, veri) hiçbir yedekte yoktu ve ekran bunu söylemiyordu.
  Python uygulamaları ve hizmet uygulamaları (`apps/<uygulama>`) da yedek
  dışındaydı. Tasarım: [SITE-BACKUP-CONTENTS-DESIGN.md](SITE-BACKUP-CONTENTS-DESIGN.md).
- **Sözleşme.** Dosya ya da tam yedek `public_html`'i eskisi gibi ve Agent'ın
  bulduğu site ev dizini alanlarını (`app`, `apps/<uygulama>`) içerir; her alan
  yalnız adı konmuş derleme önbelleklerini, geçici derleme klasörlerini, hizmet
  uygulamalarının yeniden kurulan program dosyalarını, özel dosyaları ve site
  hesabına ait olmayan dosyaları dışarıda bırakır; dışarıda kalan her öğe
  gerekçesi ve boyutuyla kaydedilir. Alan içindeki bağlantılar bağlantı olarak
  saklanır, asla izlenmez. Ortam dosyaları hiçbir zaman arşivlenmez. Geri
  yükleme `app`'i `public_html` gibi değiştirir (hazırlanır, sahibi site hesabı,
  arşivdeki kipler, tek yeniden adlandırma, sonraki adım başarısız olursa önceki
  klasör geri konur); hizmet uygulaması alanları adlandırılır ve geri
  yüklenmez. Programı içeren yedeğin geri yüklemesi çalışan programı önce
  durdurur, sonra Programlar sekmesinin kendi denetimi ve kapılarıyla yeniden
  başlatır; sahibin durdurduğu program durmuş kalır; geri koyma başarısızsa
  program durmuş bırakılır.
- **Biçim geçişi.** Bildirim sürüm 3 (`home`, `areas`, `left_out`) yalnız bir
  alan varsa yazılır; alanı olmayan site değişmemiş sürüm 2 paketini alır. RPC
  protokolü 2 kalır; `Info`, `RestoreResponse` ve yeni salt-okur
  `Agent.BackupContentsV1` eklemelidir. Eski paketler eskisi gibi geri yüklenir.
  Eski sürüm sürüm 3 paketini listelemez, geri yüklemez, içe almaz (hiçbir şey
  yazılmadan kapalı kalır) ve dosyayı diskte bırakır; sahip yeniden
  güncelleyince görünür. Uzak kopyalar aynı baytlardır.
- **Kurtarma.** Hiçbir şey kendiliğinden yeniden denenmez. Programın
  durdurulması ile başlatılması arasında duran Panel programı durmuş ve
  devre dışı bırakır; korunan isteğin sonucu bilinmez ve sahip programı
  Programlar sekmesinden başlatır. Program işlem kilidi geri yüklemeyle
  paylaşılmaz: geri yüklemenin denetiminden sonra başlayan işlem kalan açıktır.
- **Kanıt.** Bileşen testleri: `cmd/agent/backup_home_linux_test.go`,
  `cmd/panel/domain_backup_program_test.go`,
  `web/tests/site-backup-contents-mounted.test.mjs`. Gerçek sistemde
  çalıştırılmadı. **Hiçbir P0 işi kapanmadı.**

### Dal a134/dbrights (veritabanı hakları tam adla, önceki haklar daraltılır, silinen veritabanının hakları her yerden kaldırılır; şema 78 -> 79; anayasa 1, 2 ve 3; P0.1-P0.3 açık kalır; D-022; D-024; D-025; 2026-11-14)

- **Kusur.** MariaDB veritabanı düzeyindeki bir yetkinin veritabanı adını
  kalıp olarak okur (`_` herhangi bir karakter). CelikPanel'in her adında `_`
  var; bu yüzden bir müşterinin hakkı başka bir müşterinin veritabanına
  erişebiliyordu: alpha.133 laboratuvarında MariaDB 11.8.6 ve 10.11.14'te
  ölçüldü (`labd_1__wp` üzerindeki hak `labd_12_wp`'de tablo açtı). Tasarım
  ve her kural: [DATABASE-USERS.md](DATABASE-USERS.md).
- **Sözleşme.** CelikPanel'in yazdığı her yetki tam (kaçışlı) adı anar,
  oturumunda `NO_AUTO_CREATE_USER` ile çalışır ve geri okunur; başarısız geri
  okuma bilinmeyen sonuçtur. Önceki yetkiler yalnız kayıtlı kullanıcı /
  veritabanı çiftleri için daraltılır (anayasa 1: tam kaynak; sahibin
  satırları komutlarıyla listelenir, asla değiştirilmez). Silinen
  veritabanının hakları her hesaptan ve rolden gider. MariaDB'nin 64
  karakterine sığmayan tam ad (ölçüldü: kesilerek saklanır) yeni
  veritabanında reddedilir, üretilen adlarda kısaltılır, cPanel içe
  aktarmasında atlanıp adlandırılır, var olanlarda kalıp biçiminde kalır ve
  listelenir. MySQL 8 dönüştürülmez, listelenir.
- **Değişiklik ve denetim noktaları (anayasa 2).** Daraltma bir
  değişikliktir: her satır için önce önceki hâl `database_grant_forms`'a
  yazılır; sonra tam yetki, denetim, kalıbı geri alma, denetim; motorun
  kapısı altında satır satır; kesinti motordan devam eder; üç başarısızlık bir
  gün bekler. Yalnız bu sürüme son güncelleme doğrulandıktan sonra, açılışın
  ilk dakikalarında değil, sunucu meşgulken değil ve bu makinede yalnız aynı
  sürümden bir Agent ile çalışır.
- **Doğru durum (anayasa 3).** Her motor için `database_grant_form_engines`
  bekliyor (`waiting_since` ile), engelli (nedeniyle) ve bilinmiyor (kayıtlar
  okunamadı) durumlarını ayrı tutar; `mysql.db`'yi okuyamayan hesap için
  `grants_unverifiable_since`; aynı nedenle 24 saatten sonra tek bildirim,
  bırakılan satırlar varken tek bildirim.
- **Şema geçişi.** Göç 079 `database_grant_forms` (iki tablo; eklemeli).
  alpha.133 078 ya da 079 içeren bir kaydı reddeder; dönüş güncelleme öncesi
  anlık görüntünün geri yüklenmesidir. Daraltılmış yetkiler motorda kalır ve
  çalışır; alpha.133'ün onlarla davranışı DATABASE-USERS.md'de yazılı. Yeniden
  güncelleme motordan devam eder. Release-recovery laboratuvar kanıtı 079'u
  sabitler.
- **Kanıt.** `internal/mariadbgrant`, `cmd/panel` ve `cmd/agent` testleri,
  `internal/db` göç testi, `internal/recoveryobs`; bağlı web testleri
  `database-grant-forms-mounted` ve `database-name-too-long-alpha134`. Motor
  testleri geliştirmede gerçek bir MariaDB 11.8.6'ya karşı çalıştı; MariaDB
  10.11, ikinci kayıtlı sunucu ve iki müşteri denetimi laboratuvarındır. Açık:
  `partial_revokes` ile MySQL 8; listelenen satırı tek basışla daraltma;
  kayıtlı sunucunun "yetki yok" yanıtının hâlâ "kimlik bilgisi reddedildi"
  görünmesi. **Hiçbir P0 işi kapanmadı.**

### Dal a134/deldomain (alan adı silme veritabanlarını sorar ve siteden hiçbir şey bırakmaz; silmeden kalanlar 30 gün tutulur, sonra kaldırılır; şema değişikliği yok; anayasa 1, 2, 3 ve 6; D-022; D-024; D-025; 2026-11-14, alpha.135 ile yayımlanır)

- **Kusur.** Sahibin sunucusunda salt-okur ve alpha.133 incelemesinde
  bulundu: alan adı silme, panelin veritabanı kayıtlarını zincirleme
  siliyor, veritabanları ise motorda görünmez kalıyordu; sitenin crontab'ı,
  günlükleri ve sertifika denetim klasörü kalıyordu; silinen alan adının ya
  da posta kutusunun postası karantinada (kutu için canlı klasörde, aynı
  adresle yeniden açılan kutunun gördüğü yerde) listesiz ve sonsuz
  kalıyordu.
- **Sözleşme.** Veritabanı seçimi ("bırak", varsayılan, ya da "sil") kabul
  edilen plandır ve silme işaretiyle saklanır (sürümlü `panel_settings`
  kaydı); yeniden deneme onu yineler, öteki seçimi adlandıran yeniden deneme
  hiçbir şey değişmeden reddedilir (`DOMAIN_DELETION_PLAN_FIXED`). "Bırak"
  veritabanlarının alan adı bağını çözer; "sil" her birini tek veritabanı
  silme yolundan (`deleteDatabaseRecord`, alpha.134'ün hak kaldırması dahil)
  birer birer siler, yeniden deneme kalanlardan sürer. Son adım hâlâ bağlı
  olan her veritabanının bağını satır silmeyle aynı işlemde çözer; hiçbir
  silme bir veritabanı kaydını zincirleme silmez. Silinen alan adının ya da
  posta kutusunun saklanan postası ve silinen alan adının bu sunucudaki
  yedekleri tek listede (`deletion_hold_v1:<id>`) 30 gün tutulur (sahip,
  14 Kasım 2026), sonra alan adı ya da kutu gitmişse dönemsel adım onları
  kaldırır; uzak yedekleme hedeflerine dokunulmaz.
- **Değişiklik ve denetim noktaları (anayasa 2).** Her silme aşaması
  türlüdür; doğrulanmış hata işaretle saklanır ve durum okumasında adıyla
  söylenir, kaybolan yanıt bilinmiyordur ve hiçbir şey saklamaz. Tutulan
  öğenin kaldırılmasını Agent öğenin türünden ve kimliğinden çıkarır (iki
  saklama yerinden birinin altında tam bir klasör, `os.Root` ile, bağlantı
  izlenmez, kendisi bağlantı olan öğe reddedilir, zaten gitmiş öğe kaldırıldı
  sayılır, yapı kapılı); başarısız (Agent yanıt verdi) ya da bilinmeyen
  (yanıt yok) kaldırma nedeniyle saklanır, bir saat sonra, sonra en çok
  günde bir yeniden denenir. Durum okuması hiçbir şey kaldırmaz.
- **Sahip verisi ve bağımsızlık (anayasa 1 ve 6).** Saklama yerleri posta
  kökü ve yedek deposu altında düz klasörlerdir; panel yokken hiçbir şey
  kaldırılmaz, sahip onları sistemin kendi araçlarıyla kopyalar ya da
  siler. Önceki sürümlerin bıraktıkları (posta karantinası, artık var
  olmayan alan adlarının yedekleri) güncellemeden sonraki ilk adımda
  listeye alınır ve 30 günleri o zaman başlar; listeye almak diskte hiçbir
  şey değiştirmez. Sürüm notları sahibe güncellemeden sonra listeye
  bakmasını söyler.
- **Şema / sürüm geçişi.** Şema değişikliği yok (079). alpha.134'e dönüş
  veritabanı geri yüklemesi gerektirmez: alpha.134 kayıtları yok sayar ve
  tutulan klasörlere dokunmaz (ne listeler ne kaldırır); yeniden güncelleme
  onları kayıtlarından bulur. Yeni Agent çağrıları
  `DeletionHoldingInventoryV1` (okur) ve `RemoveHeldItemV1` (yapı kapılı);
  posta ve site taşıma alanları eklemelidir.
- **Kanıt.** `cmd/panel/deletion_holding_test.go`,
  `cmd/panel/domain_delete_cleanup_test.go` (`databaseDeletionAnswerFor`
  ile yalnız yöneticiye verilen hak bilgileri dahil),
  `cmd/panel/domain_delete_saga_test.go`,
  `cmd/agent/deletion_holding_linux_test.go`,
  `cmd/agent/site_delete_cleanup_test.go`, yapı kapısı matrisi;
  `web/tests/domain-delete-question-mounted.test.mjs`,
  `web/tests/remote-state-mounted.test.mjs`. `90293c5c2` üzerinde bir
  laboratuvar denemesi (Debian 13 ve Ubuntu 24.04, ikisi de alpha.134'ten
  panelin kendi sayfasıyla güncellendi; ağır hata yok): listeye alma
  güncellemede, yeniden başlatmada ve iki turda diskte hiçbir şey
  değiştirmedi; zamanı gelen kaldırma, başarısız kaldırma ve yeniden
  denemesi, "Şimdi sil" ve "Hepsini şimdi sil" tam listedeki öğeleri sildi;
  tutulan klasörlerdeki bağlantılar bağlantı olarak silindi, yerine bağlantı
  konmuş klasör reddedildi; veritabanı seçimiyle ve seçimsiz alan adı silme
  iki motorda da siteden hiçbir şey bırakmadı. Denenmedi: alpha.134'e dönüş.
  Açık: tutulan öğeler için "geri ver" yok; alan adı adlı klasördeki eski
  yedekler listelenmez; boş tutulan yedek klasörü 0 B görünür; önceki
  sürümlerin silmelerinin posta ve yedek dışında bıraktıkları (günlükler,
  crontab, ACME klasörü, veritabanları ve kullanıcılar) ne listelenir ne
  silinir; dönemsel kaldırma güncellemenin doğrulanmasına bağlı değildir
  (tek koruması en az 30 gündür); yerine bağlantı konmuş tutulan klasör
  reddedilir ama sonra gitmiş sayılıp listeden düşer, bağlantı kalır;
  yarıda kalan bir kaldırma klasörün geri kalanını silmiş olur. **Hiçbir P0
  işi kapanmadı.**

### Dal a135/mailrow (her posta kutusu kendi web postasını açar; gönderim sınırları satırda; yerinde kalan posta, oraya kutu açılmadan önce saklamaya alınır; şema değişikliği yok; anayasa 1, 2 ve 3; D-024; 2026-11-14)

- **Kusur.** alpha.135'ten önce posta kutusunu silmek klasörünü alan
  adının canlı posta klasöründe bırakıyordu; aynı adresle (başka biri için)
  yeniden açılan kutu eski postayı görüyordu. Sahibin istekleri (13 Kasım
  2026): her kutu için web postası bağlantısı; gönderim sınırları kartı
  anlaşılmıyordu.
- **Sözleşme.** `AddMailAccount`, alan adının kaydıyla, o adreste hiçbir
  hesabın sahip olmadığı klasörü önce saklama klasörüne taşır
  (`left-<alan adı kimliği>-<16 hex>`, öteki silmeler gibi 30 gün) ve sonra
  kutuyu boş açar; adımın sonraki bir hatası klasörü geri koyar.
  `LeftMailFoldersV1` canlı klasörlerdeki böyle klasörleri salt-okur
  listeler (yanıt başına en çok 500; liste kısaltıldığında bunu söyler);
  `HoldLeftMailFolderV1` (yapı kapılı) yönetici isteyince birini taşır,
  klasörü adresten çıkarır, posta kutusu olan adresi reddeder.
  Güncellemede ya da okumada hiçbir şey taşınmaz. Satırdaki "Web posta",
  web postasının kendi adresini yalnız `_user` ile açar (parola, jeton ya da
  oturum yok). Gönderim sınırları yalnız uygulanırken gösterilir; sınır
  değişikliği bir kez kaydedilir, kaybolan yanıt yeniden okunarak denetlenir.
- **Şema / sürüm geçişi.** Şema değişikliği yok; eklemeli taşıma alanları
  (`LeftDomainID`, giden posta görünümünün saat ve 7 gün sayıları).
  alpha.134'e dönüş tutulan klasörleri yerinde bırakır.
- **Kanıt.** `cmd/panel/deletion_holding_left_test.go`,
  `cmd/panel/mail_outgoing_test.go`, `cmd/panel/domain_mail_handlers_test.go`,
  `cmd/agent/deletion_holding_left_linux_test.go`;
  `web/tests/mail-rows-alpha135.test.mjs` ve uyarlanan posta testleri.
  `90293c5c2` üzerindeki laboratuvar denemesi: yeniden açılan kutu boş
  başladı, alpha.134'ün yerinde bıraktığı bir klasörün üzerinde de; "30 gün
  saklamaya al" kalan bir klasörü taşıdı. Denenmedi: satırdan web postasını
  açmak, sınırlar uygulanırken sınır satırı. Açık: başka bir kutunun web
  postası oturumu açık tarayıcı o oturumu açar. **Hiçbir P0 işi
  kapanmadı.**

### Dal a136/idle-probe (ana makine değişiklik kilidinin salt-okur denetimi, kilit tablosunun atladığı tutucuyu bulur; tamamlanamayan okuma anlık flock ile karar verir; şema değişikliği yok; ilke 2 ve 3; P0.2/P0.3 kabul girdileri; D-024; D-025; 2026-11-15, aday alpha.136)

- **Kusur.** `hostmutationlock.ProbeIdle` ve `Holders` `/proc/locks`
  dosyasını okuyordu; çekirdek bu dosyayı her read() çağrısında bir parça
  üretir ve satır sırasından sürdürür; iki parça arasında başka kilitler
  bırakılınca tutucunun satırı atlanır. Konuk kanıtı (alpha.135): bir alt
  süreç kilidi tutarken 5000 denetimden 1094'ü "boşta" dedi, her biri
  bağımsız bir EWOULDBLOCK ile tutulduğu doğrulandı; CI'da
  `TestHoldersNameAnotherProcess` ara sıra başarısız oldu. Denetim
  `--check-service-mutation-idle` denetimlerini (güncelleme ön denetimi,
  kurtarma ortamı yükseltmesi, Panel hazır olma) ve posta kurulum devrini
  besler.
- **Sözleşme.** Kilit tablosunun adını verdiği tutucu kesindir (meşgul).
  Tablo kimseyi göstermezse her sürecin tanımlayıcıları okunur
  (`descriptorFlockHolders`): her `/proc/<pid>/fd/<n>` için
  `AT_STATX_DONT_SYNC` ile bir `statx`, `fdinfo` kilit satırı yalnız kilit
  dosyasının kendisine ait tanımlayıcı için (aynı aygıt ve inode). `/proc`
  ve her fd dizini artan numarayla listelenir; denetim boyunca kilidi tutan
  süreç her zaman ziyaret edilir; devralınan tanımlayıcılar kilidi paylaşan
  her süreçte gösterir. Bu okuma kilit almaz (salt-okur denetimin hiçbir
  yazıcıyı meşgul göstermemesi kuralı, 2026-10-30, okumanın tamamlandığı her
  yerde korunur; root olarak çalışan Agent ve güncelleme denetleyicileri
  buna dahildir). Okuma tamamlanamaz ve kimseyi bulamazsa (CAP_SYS_PTRACE
  yok, okunamayan süreç, 5 sn sınırı aşıldı) `ProbeIdle` mevcut anlık flock
  ile karar verir: kesin, asla "belirlenemedi" değil, böylece hiçbir sunucu
  güncellenemez kalmaz; engellemeyen alımı o ana düşen yazıcı meşgul cevabı
  alır, aynı anda iki böyle denetim birinin meşgul demesine yol açabilir,
  asla boşta değil. `Holders` bir tutucunun adını veremediğinde boş cevap
  yerine `ErrUnknown` döndürür; posta günlüğündeki "adı alınamadan bıraktı"
  sözü tam bir okuma gerektirir.
- **Şema / sürüm geçişi.** Yok. Kalıcı kayıt ya da kablo alanı değişmez;
  alpha.135'e dönmek eski denetimi geri getirir.
- **Kurtarma davranışı.** Yollar değişmedi: denetim hiçbir şeyi değiştirmez;
  meşgul cevabını aynı işlem önceki gibi bekler ya da yeniden dener
  (güncelleme ön denetimi 60 sn, yükseltme yeniden okur, posta devrini Panel
  yeniden gönderir).
- **Kanıt.** `internal/hostmutationlock/descriptors_linux_test.go`: lock
  churn altında bir gerileme testi (alpha.135'in kodunda root ve yetkisiz
  kullanıcıyla 20 denemenin 20'si, `-race` ile 5'in 5'i başarısız; bu dalda
  hiçbiri), tablodan eksik tutucu, tamamlanamayan okuma, tükenen süre, yetki
  yokluğu ve anlık flock'un kapsamı; değişmemiş
  `TestHoldersNameAnotherProcess` dış churn altında alpha.135'te 300
  denemenin 47 ve 38'inde, burada hiçbirinde başarısız oldu. Boşta denetim
  maliyeti: 96.908 tanımlayıcı 0,41 sn (ortanca). Bir CI adımı denetimi ve
  Agent boşta denetimlerini root olarak çalıştırır. Henüz gerçek sistem
  yaşam döngüsü denemesi yok.
- **Açık.** Kurtarma ortamı yükseltmesi (`runPromotionCompatibility`) boşta
  denetimini yapar ama başlatıcı/seçim değişimi boyunca ana makine
  değişiklik kilidini tutmaz; arada bir Agent değişikliği başlayabilir ve
  sonraki bir kurtarma, yeni ortamın hiç kanıtlanmadığı kayıtlarla
  karşılaşabilir; kendi değişikliği için listelendi. Denetimin göremediği
  tutucular: bu `/proc`'un göstermediği bir PID ad alanındaki süreç, hiçbir
  tanımlayıcı olmadan tutulan kilit. Başlatılamayan denetleyici hâlâ
  desteklenmeyen protokol olarak bildiriliyor. **Hiçbir P0 işi
  kapanmadı.**

### Dal a137/update-preflight (güncelleme, beklemeyen denetimlerinden önce sunucunun kısa bir paket işini bekler; paket taraması sırasında sona eren süreç gitmiş sayılır; şema değişikliği yok; ilke 2 ve 3; P0.2/P0.3 kabul girdileri; D-024; D-025; 2026-11-15, aday alpha.137)

- **Kusur.** Ubuntu 24.04'te ilk güncelleme basışı, hiçbir şey paket
  değiştirmezken `package_manager_busy` (durum değişmedi) ile duruyordu
  (alpha.133 ve alpha.136 laboratuvarları). Güncelleyicinin kendi
  `systemctl daemon-reload`'ları (`update.sh` birim korumaları,
  `deploy/release-transaction-guard.sh` üzerinden; kurtarma temeli)
  `apt-daily.timer`'ın rastgele gecikmesini yeniden çeker: systemd v255 her
  yeniden yüklemeden sonra zamanlayıcıyı yeniden bekleme durumuna alır
  (`timer_coldplug` → `timer_enter_waiting` → `add_random`,
  `FixedRandomDelay=no`) ve apt 2.7.14'ün zamanlayıcısında
  `RandomizedDelaySec=12h` vardır; bu yüzden bir yeniden yükleme
  `apt-daily.service`'i hemen başlatabilir. İlk adımları (`apt-helper
  wait-online`, `apt.systemd.daily`) Agent için paket etkinliği değildi;
  birkaç saniye sonraki `apt-get check` ve `apt-get update` öyleydi. Ubuntu
  Pro'nun `APT::Update::Pre-Invoke` kancası ardından `apt-news.service` ve
  `esm-cache.service`'i başlatır (`python3`; esm-cache kendi apt kökünü
  kullanır, apt-news tek bir dosya indirir; hiçbiri sistemin apt/dpkg
  kilidini almaz). 60 sn'lik sınırlı bekleme
  (`preflight_mutations_before_quiesce`), her boşta kanıtını paket
  yöneticisi dahil tutulan kilit altında yineleyen ve hiç beklemeyen
  `preflight_bind_before_quiesce`'ten sonra çalışıyordu. Ayrıca bir süreç
  listelenmesiyle `/proc/<pid>/comm` okunması arasında sona erince (ESRCH)
  paket taraması hata döndürüyordu; güncelleme bunu geçici saymaz
  (laboratuvarda bin denetimde bir kadar).
- **Sözleşme.** Paket etkinliğine yalnız Agent karar verir
  (`cmd/agent/service_mutation_lock_linux.go`); artık `apt.systemd.dai`
  (`apt-daily` ve `apt-daily-upgrade`'i çalıştıran
  `/usr/lib/apt/apt.systemd.daily`'nin çekirdekteki adı) ve `apt-helper`'ı
  da sayar; böylece günlük apt işi ilk anından meşguldür, unattended-upgrade
  kendi kilit tutuşları arasında da. Önceden meşgul sayılan her şey yine
  meşgul sayılır. Güncelleyicinin kilitsiz ön denetimi önce bekler (en çok
  60 sn, 3 sn'de bir, yalnız okur) ve neyi beklediğini söyler: sunucunun
  paket yöneticisi ya da bir Agent işlemi. Sonraki her kanıt (kilit
  altındaki BIND ön denetimi, dondurmadan önceki kilitli denetim, son
  dondurulmuş kanıt) paket etkinliğini beklemeden yine reddeder. ENOENT ya
  da ESRCH ile başarısız olan süreç başına `/proc` okuması bitmiş bir
  süreçtir (`comm`, `status`); PackageKit'in `maps`'inde eksik dosya ancak
  süreç dizini de yoksa sayılır; başka her hata yine reddedilir.
- **Şema / sürüm geçişi.** Yok. Sürüm sırası 136 → 137; kalıcı kayıt ya da
  kablo alanı değişmez; alpha.136'ya dönmek eski sırayı ve taramayı geri
  getirir. Duyuru hedef sürümün `update.sh` çıktısındadır; sahibin
  görebileceği hiçbir günlük onu tutmaz (aşağıdaki laboratuvar düzeltmesi).
- **Kurtarma davranışı.** Değişmedi. Ret yine mevcut cümlelerle tipli
  `package_manager_busy`, `state=unchanged` duruşuyla biter; ekrandan
  yeniden deneme döngüsü yok, durum sorgusu ikinci bir güncelleme başlatmaz
  (D-024).
- **Kanıt.** Sahte `/proc` ile Agent testleri: `comm`'da ESRCH ve ENOENT,
  `status` ve `maps`'te ESRCH, haritası eksik canlı hizmet meşgul kalır,
  EACCES/EIO yine reddeder, `apt.systemd.dai` ve `apt-helper` meşgul,
  python3 okuyucuları değil. Kabuk sözleşmesi
  `deploy/test-update-enrollment-preflight.sh`: paket reddi en çok 60 sn,
  kendi TR/EN satırlarıyla beklenir, bitişi duyurulur, bekleme BIND ön
  denetiminden önce çalışır. Tam `./internal/... ./cmd/agent ./cmd/panel`
  alpha.136 ile karşılaştırıldı: aynı başarısız küme. Okunan kaynaklar:
  systemd v255 `timer.c`, apt 2.7.14 birimleri ve `apt.systemd.daily`,
  ubuntu-pro-client kancası, birimleri ve betikleri (noble paketi değil,
  üst kaynak `main`). Henüz gerçek sistem yaşam döngüsü denemesi yok.
- **Açık.** Bekleme ile son dondurulmuş kanıt arasındaki birkaç saniyede
  başlayan bir paket işi güncellemeyi beklemeden, değişiklik yapmadan yine
  durdurur. Güncelleme penceresi canlı bir "… bekleniyor" satırı değil,
  duran bir not gösterir (bunun için güncelleyiciden panele yeni bir kanal
  gerekir). Ölçülmedi: alpha.136 laboratuvarında hangi denetimin reddettiği
  ve Ubuntu 24.04'teki `comm` adları. **Hiçbir P0 işi kapanmadı.**

### Dal a137/update-preflight, laboratuvar düzeltmesi (kurtarma kitinin hazırlığında meşgul sunucu tipli değişmemiş duruşla biter; o duruşun kilitli bıraktığı sayfa kapatılabilir; şema değişikliği yok; ilke 2 ve 3; P0.2/P0.3 kabul girdileri; D-024; D-025; 2026-11-15, aday alpha.137)

- **Kusur (alpha.137 laboratuvarı, `cbb6e0f27`, Debian 13).** Bir `apt-get
  install` basıştan yedi saniye sonra dpkg kilitlerini aldı. Güncellemenin
  ilk boşta denetimi kurtarma kitinin kendi geçiş denetleyicisidir
  (`internal/recoveryruntime` `runPromotionChecker`; `update.sh`
  `prepare_independent_recovery_runtime` içinden `recovery prepare-runtime`
  çalıştırır; kurtarma niyetinden, birim korumalarından ve her yeniden
  yüklemeden önce). 60 sn bekledi, sonra `runtime_unsupported_protocol` ile
  reddetti; `update.sh` EXIT tuzağı daha yokken tipsiz "independent recovery
  runtime preparation is unconfirmed" ile çıktı, tipli özet de hata eki de
  yazılmadı. Agent işçi birimini başarısız bıraktı
  (`systemUpdateStoppedUnchanged` yalnız tipli değişmemiş satırları
  tanıyordu); kurtarma gözlemi "failed, update_failed, terminal proof none"
  olarak kaldı ve onu değiştirecek hiçbir şey yoktu (kurtarmanın işlemi
  yoktu); pencere bunu hâlâ gelecek bir kurtarma sandı (`failedUpdateGuidance`:
  ilerleme tonu, kapatma yok), sakladığı işlemi ve dolayısıyla güncelleme
  kilidini tuttu, kart güncelleme sunmadı. Kod kilidi sunucu durumunda
  değil, tarayıcının sakladığı işlemde tutar. 2. laboratuvar denemesi (19
  Kasım 2026), önceki derlemenin takılı bıraktığı bir sunucuda yeni bir
  tarayıcı oturumunun kilitli olmadığını ve güncellemeyi sunduğunu, güncellemenin
  de başarılı olduğunu doğruladı; asıl profil artık olmadığından "aynı tarayıcı
  kilitli kalır" yeniden denenmedi.
- **Sözleşme.** 60 sn'lik sınırlı bekleme artık önce çalışır
  (`preflight_host_idle_before_recovery_runtime`, kitin hazırlığından önce);
  sınırdan sonra süren ret, yalnız o denetim için `fail_update_preflight`
  tarafından yazılan tipli değişmemiş duruştur (aşağıdaki inceleme
  düzeltmesi). Sınırından sonra ve geçiş
  niyetinden önce sunucuyu hâlâ meşgul bulan geçiş denetleyicisi
  `runtime_package_manager_busy` ya da `runtime_operation_active` döndürür;
  `recovery prepare-runtime` bunu `update.sh`'ın zaten tiplediği adım ve
  cümleyle bildirir, `update.sh` `recovery_runtime_preflight_failed` /
  `package_manager_busy` değişmemiş duruşuyla biter
  (`recovery_runtime_preparation_attempted=0`: hiçbir şey seçilmedi; etkisiz
  kit kopyası hiçbir şey seçmez, runtime-status "none" der). Niyetten sonra
  aynı ret mevcut `runtime_unsupported_protocol`'dür ve geçiş bekler. Başka
  her hazırlık hatası "unconfirmed" kalır. Agent tipsiz hazırlık duruşunun
  birimini de temizler (kayıt kalır). Pencere bu duruşu kapatılabilir gösterir
  ("kurulu sürümü değiştirmeden durdu"), yalnız okuyan `sudo
  /usr/libexec/celikpanel/recovery runtime-status --lang en|tr` ve her
  yanıtın anlamıyla (aşağıdaki inceleme düzeltmesi); kapatınca kart
  güncellemeyi yeniden sunar.
- **Şema / sürüm geçişi.** Yok; aynı sürümün ürettiği ve okuduğu iki yeni
  kurtarma ortamı neden kodu. Düzeltmeler hedef sürümün `update.sh`'ında ve
  kurtarma kitindedir; alpha.137'ye güncellemede etkilidir; önceki bir
  sürümde kilitlenmiş sayfa, 2. laboratuvar denemesinin doğruladığı gibi
  başka bir tarayıcıdan açılır (sürüm notları).
- **Kurtarma davranışı.** Niyetten ya da hizmetler durduktan sonraki her şey
  için değişmedi; herhangi bir değişiklikten önceki meşgul sunucu artık
  kurtarılacak bir şey olarak bildirilmez.
- **Kanıt.** Kurtarma ortamı testleri (sınırını geçen denetleyici paket
  yöneticisini ya da işlemi adlandırır; meşgul yanıttan sonra başka bir ret
  mevcut rettir; yerel alt süreç senaryoları: niyetten önce meşgul hiçbir
  niyet bırakmaz ve runtime-status "none" der, niyetten sonra meşgul geçiş
  bekler); `cmd/recovery` bildirimi; kabuk sözleşmeleri (hazırlıktan önceki
  ilk bekleme, tuzaktan önceki tipli duruşuyla; meşgul hazırlık tiplidir,
  desteklenmeyen yine "unconfirmed"dır); laboratuvarın tam kaydıyla Agent'ın
  temizleme kuralı; laboratuvarın tam kaydıyla pencere (iki dil). Canlı
  bekleme satırının görünmediği bulundu (Agent bir hatanın yalnız son
  satırını saklar); yapılmadı.
- **Açık.** Beklemeler ile son denetimler arasında ya da geçişin iki
  uyumluluk okuması arasında başlayan bir paket işi güncellemeyi yine
  durdurur (değişiklik yapmadan ya da var olan bekleyen bir geçişle).
  Pencerede canlı bekleme durumu yok. **Hiçbir P0 işi kapanmadı.**

### Dal a137/update-preflight, inceleme düzeltmesi (tipsiz hazırlık duruşunda sahibe söylenen; tek ilk denetim bayrağı; yeniden denemede kit kopyası yok; paket taraması yalnız root'a ait süreçleri sayar; şema değişikliği yok; ilke 2 ve 3; P0.2/P0.3 kabul girdileri; D-024; D-025; 2026-11-19, aday alpha.137)

- **Kusurlar (`ca652f6f9`, `b79309eac` için bağımsız inceleme).** Pencere,
  kitin geçiş niyetinden sonraki hataları da (hazır, başlatıcı ya da seçim
  yayımlanmış) kapsayan tipsiz "preparation is unconfirmed" duruşu için
  "Hiçbir şey değiştirilmedi" diyordu; komutunda `--lang` yoktu, notlar ise
  Türkçe yanıtları alıntılıyordu; notlardaki elle
  `systemctl reset-failed 'celikpanel-self-update-*'` adımı Agent'ın bilerek
  tuttuğu çözülmemiş gerçek hataları da temizlerdi; kapatılan pencereden
  sonra kart "tamamlanmadı" diyordu; "kilit tarayıcınındır" doğrulanmadan
  kesin bilgi olarak yazılmıştı; `fail_update_preflight` "henüz EXIT tuzağı
  yok"u "hiçbir şey değişmedi" sayıyordu; erken denetim ön denetim Agent'ını
  `validate_preflight_binary`'den önce çalıştırıyordu; meşgul duruştan
  sonraki her yeniden deneme bir `.promote-*` kit kopyası bırakıyordu
  (`installPromotionBundle`: yeniden adlandırma EEXIST ile karşılaşıyor,
  aşama dizini kalıyordu); `promotionHostBusyError` `Error` ile
  `runtime_unsupported_protocol`, `ReasonCode` ile `runtime_read_failed`
  diyordu; paket taraması her süreci `comm` adıyla sayıyordu, bu yüzden
  sıradan bir barındırma hesabı `apt` ya da `dpkg` adlı bir süreçle güvenlik
  sürümleri dahil her güncellemeyi bekletebiliyordu.
- **Sözleşme.** Pencere ve kart doğrulananı söyler: kurulu sürüm ve verileri
  değiştirilmedi; kurtarma aracının kendi hazırlığı yarım kalmış olabilir;
  sunucu sahibi yalnız okuyan
  `sudo /usr/libexec/celikpanel/recovery runtime-status --lang en|tr`
  komutunu (sayfanın dilinde; araçta `--lang` alpha.81'den beri var)
  çalıştırır ve yanıtının söylediğini yapar: geçiş yok, hazır ya da
  tamamlandığı doğrulandı -> yeniden başlat; başlatıcı kuruldu ya da kit
  seçildi -> önce `recover`; kanıt doğrulanamadı -> dosyaları ve günlüğü
  koru, başlatma. Notlar, bu sözleşme ve sayfa aynı cümleleri alıntılar.
  Notlardaki elle sıfırlama adımı kaldırıldı (Agent girişimin birimini
  başarılı güncellemeden sonra temizler). Tipli ön denetim özetleri
  (`package_manager_busy`, `update_preflight_refused`,
  `recovery_runtime_preflight_failed`, her biri `state=unchanged`) ve
  doğrulanamayan hazırlık satırı kartta "kurulu sürümü değiştirmeden durdu"
  olarak okunur; başka her özet kendi sözlerini korur.
  `fail_update_preflight` kendi özetini yalnız ilk denetimin yerel
  `update_preflight_reports_unchanged_stop` bayrağı varken yazar; diğer her
  çağıran `die` / `fail_before_active` ile kalır. Ön denetim ikilileri ilk
  denetimden önce doğrulanır. Geçiş aşama dizini özet dizinine dönüşmediyse
  silinir. `promotionHostBusyError` `runtime_unsupported_protocol`'e açılır.
  Paket taraması paket yöneticisi adını yalnız gerçek, etkin, saklı ya da
  dosya sistemi kullanıcı kimliklerinden biri root olan süreç için sayar;
  durumu okunamayan ya da düzgün bir `Uid:` satırı olmayan süreç eskisi
  gibi sayılır; okunurken sona eren gitmiştir. PackageKit hizmetinin adı da
  boşta kanıtından önce aynı sahip kuralından geçer.
- **Şema / sürüm geçişi.** Yok. Güncellemenin kendi boşta denetimleri hedef
  sürümün Agent'ını (`update.sh`, `PREFLIGHT_AGENT`'ın güvenilir sürümün
  `bin/agent`'ı olmasını şart koşar; 2. laboratuvar denemesi bunu gördü) ve
  yeni kitin denetleyicisini çalıştırır; tarama kuralı alpha.137'ye
  güncelleme sırasında zaten etkilidir; yalnız basmadan önceki panel hazırlık
  kapısı (kurulu Agent) o güncelleme bitene dek eski kuralı korur.
- **Kurtarma davranışı.** Değişmedi. Yeniden denemenin güvenlik sorunu hiç
  yoktu; artık kit kopyası biriktirmez. Önceki sürümlerin bıraktığı kopyalar
  kalır (etkisiz; silinmesi alpha.139 için listelendi).
- **Kanıt.** Yerel alt süreç senaryosu "iki kez meşgul": `.promote-*`
  kalmaz; denetleyici testi: `Error` ve `ReasonCode` aynı; Agent tarama
  testleri: sıradan hesabın aynı adlı süreci sayılmaz, root'unki ve herhangi
  bir root kimliği sayılır, okunamayan ya da bozuk sahip sayılır, sona eren
  gitmiştir; bağlı pencere testi (iki dil: `--lang`'li komut, yalnız
  okuduğunu söyleyen not, ardından yanıtlar; asla "hiçbir şey
  değiştirilmedi"); bağlı kart testi (doğrulanamayan hazırlık ve kaydı neden
  tutmayan iki tipli duruş durmuş okunur, komut yalnız ilkinde);
  `deploy/test-update-preparation-stop-contract.sh` (die satırı bir kez
  geçer, iki okuyucu onu kaydedildiği gibi ve başka hiçbir şeyi eşlemez, tek
  çağrısı kurtarma niyetinden ve EXIT tuzağından önce gelir, tipli meşgul
  bildirimleri kurtarma aracının kendi metnidir); kayıt ön denetimi testi
  bayrağı ve doğrulama sırasını sabitler. İki kabuk testi de artık CI'da
  koşar.
- **Laboratuvar (2. deneme, 19 Kasım 2026, `e83a0fc41`).** Önceki derlemenin
  takılı bıraktığı sunucuda yeni bir tarayıcı oturumu: kilit yok,
  "güncellemeleri denetle" etkin, sunucu hazır, güncelleme sunuldu; başarılı
  oldu ve yeni Agent eski girişimin başarısız birimini temizledi. O oturumda
  önceki girişim bildirimi gösterilmedi; "aynı tarayıcı kilitli kalır"
  yeniden denenmedi (asıl profil artık yoktu). Sıradan bir hesabın `apt` ve
  `dpkg` adlı süreçleri: hazırlık hazır, 50 denetimin 50'si boşta; root
  altında aynısı: meşgul. Bulunan: doğrulanamayan duruştan sonra girişim
  biriminin `OnFailure=` sürüm kurtarması kilit boşalınca kit geçişini
  tamamladı, sonra "selected recovery entry could not be verified …
  runtime_changed" yazdı ve sonraki zamanlayıcı çalışmasına dek başarısız
  çıktı (alpha.139).
- **Açık.** Paket araçlarının her desteklenen dağıtımdaki `comm` adları
  ve kullanıcı kimlikleri kaynaklarından ve paketlemelerinden belirlendi,
  her birinde ölçülmedi. **Hiçbir P0 işi kapanmadı.**

### Dal a139/programs-tab (bir program ile bir yapay zekâ uygulaması artık birbirinin alan adını almaz; bir alan adının tuttuğu her şey kaldırıldığı yerde gösterilir; şema değişikliği yok; ilke 1 ve 3; D-022; D-024; D-025; 2026-11-19, aday alpha.138)

- **Neden burada.** Aşağıdaki üç ret, bir alan adında bir hizmeti
  yayımlayan yaşam döngüsü işlemlerinin (yapay zekâ uygulamasının kurulması
  ve güncellenmesi, programın yayına alınması) kabul kararlarıdır: bu
  sözleşmenin 3. ilkesine göre güvensiz işlemi kendi sınırında durdururlar,
  1. ilkesine göre de çalışan bir hizmet sessizce değiştirilmez.
- **Kusur.** Bir alan adı aynı anda bunlardan yalnız birine yayımlanır
  (sitenin türü `runtime_app` ya da `service_app`). Programı oluşturulmuş
  (tür ancak programın yayına alınmasıyla değişir) ya da yayında olan bir
  alan adına yapay zekâ uygulaması kurulabiliyor, yayındaki bir programın
  üzerine yapay zekâ uygulaması güncellenebiliyor (güncelleme onu yeniden
  yayımlar), bir yapay zekâ uygulaması alan adına hizmet verirken program
  yayına alınabiliyordu. Her biri alan adını ötekinden alıyor, ötekinin
  birimi ulaşılamaz biçimde çalışmayı sürdürüyordu; ardından alan adı
  silinemiyordu (`refuseDomainDeleteWithRuntimeApp` / `...WithServiceApp`),
  sayfa da plana ve türe bakarak onu kaldıran kartı artık çizmiyordu.
- **Sözleşme.** `handleServiceAppInstall`, alan adında bir `runtime_apps`
  kaydı varsa ya da türü `runtime_app` ise, uygunluk yoklamasından, onaydan
  ve her kayıttan önce `program_created` ile reddeder; kurulumun işlemi
  (`createServiceAppInstall`) `runtime_apps`'i yeniden sayar, böylece arada
  oluşturulan bir program da aynı biçimde reddedilir. `handleServiceAppUpdate`
  aynı nedenle reddeder. `handleRuntimeAppDeploy`, bir `service_app_installs`
  kaydı varken, hiçbir işlem kaydedilmeden önce `app_installed` ile reddeder.
  Durdurma, başlatma, günlükler, anahtarlar, ayarlar ve kaldırma iki tarafta
  da izinli kalır. Alan adı listesi `holds_program` / `holds_app` taşır
  (bütün liste için birer sorgu; yanlışken ve ekip üyesine yazılmaz); sayfa,
  plan ya da tür ne derse desin bir alan adının tuttuğu her şeyin kartını
  çizer; oluşturma ya da kurma formu yalnız plan içeriyor ve tür yenisini
  alıyorsa görünür (`NEW_REFUSED_ON`, sunucunun koşullarıyla aynı), öteki
  türe hizmet veren alan adında onu yeniden yayımlayacak hiçbir şey görünmez.
- **Şema / sürüm geçişi.** Şema değişikliği yok; iki ek yanıt alanı.
  alpha.137'ye dönmek önceki kabulleri geri getirir.
- **Kurtarma.** İkisini birden tutan bir alan adı (önceki bir sürümden) iki
  kartı da gösterir; sahip istemediğini var olan kaldırma işlemiyle kaldırır,
  ardından alan adı silinebilir.
- **Kanıt.** `cmd/panel/service_apps_test.go`
  (`TestServiceAppRefusedWhereAProgramUsesTheDomain`,
  `TestServiceAppInstallTransactionRefusesAProgram`,
  `TestServiceAppUpdateRefusedWhereAProgramUsesTheDomain`),
  `cmd/panel/runtime_apps_test.go`
  (`TestRuntimeDeployRefusedWhileAnAppUsesTheDomain`),
  `cmd/panel/domain_app_records_test.go`;
  `web/tests/programs-section-alpha138.test.mjs` (ekranın ret tablosu
  sunucunun kaynağındaki koşullarla karşılaştırılır; tutulan kartlar role,
  türe ve plana göre; ekranın kuralı sunucunun iki reddiyle, tür ve öteki türün kaydıyla karşılaştırılır). Laboratuvar (bir deneme, alpha.138 adayı): yayındaki bir programın alan adında doğrudan yapay zekâ uygulaması kurulumu `program_created` ile reddedildi, hiçbir şey kaydedilmedi, program 45 denetimin 45'ine yanıt verdi; plan hakkı kapalı, oluşturulmuş bir program gösterildi, kaldırıldı ve alan adı silindi. Laboratuvarda üretilemedi: ikisini birden tutan alan adı (Debian 13 / Ubuntu 24.04 sunucularına yapay zekâ uygulaması kurulamıyor).
- **Açık.** Sunucunun İngilizce yedek retleri hâlâ "the Programs tab" der.
  **Hiçbir P0 işi kapanmadı.**

### Dallar a140/host-record-receiver ve a140/dnsadd (ana makine kaydı alıcısı doğru ve zamanında yanıt verir; web postasının kaydı için "Ekle…"; şema değişikliği yok; ilke 2 ve 3; D-022; D-024; D-025; 2026-11-20, aday alpha.139)

- **Neden burada.** Ana makine kaydı alıcısı ve uzak DNS yayım alıcısı DNS
  değişikliklerinin kabul noktalarıdır: yanıtlarını ilke 3 (sınırda durur,
  hiçbir şey yarım uygulanmaz) ve ilke 2 (bilinmeyen asla hata ya da başarı
  olarak söylenmez) yönetir.
- **Kusur (alpha.135 laboratuvarı).** Bir yedeğin isteği var olmayan bir kayıt
  için CONFLICT aldı: `applyRemoteDNSHostRecord` kurulum anlık görüntüsünü
  okuyordu; bu, altında ya da üstünde barındırılan herhangi bir bölge varsa
  bütün altyapı bölgesini reddeder, her inceleme hatası da CONFLICT oluyordu.
  `serviceMutationMu` / `dnsPublicationMu`'yu ~29 sn tutan bir alan adı
  silmesinin arkasında bir istek sınırsız `Lock()` ile gönderenin 10 sn başlık
  sınırını aşarak bekledi; iptal edilen istek iptal edilmiş bağlamda yeniden
  yetkilendirmede düştü ve ne günlüğe ne denetime yazan bir yoldan 401 aldı.
- **Sözleşme.** Başka bir barındırılan bölge yüzünden ana makine kaydı yalnız o
  bölge adı yanıtlıyorsa reddedilir (`readInfrastructureDNSSnapshotForHost`,
  tam aday adlar; `OUTSIDE_ZONE`); bölge durumuna dayanan retler
  `REMOTE_DNS_HOST_RECORD_ZONE_REVIEW`; CONFLICT addaki çakışmadır. İki alıcı da
  iki kilidi 3 sn içinde `TryLock` ile alır (`lockRemoteDNSReceiver`), alamazsa
  hiçbir şey uygulamadan `Retry-After` ile 503 döner (ana makine kaydı:
  kodsuz, eski ikinciller bilinmiyor okusun diye; yayım: `REMOTE_DNS_BUSY`);
  kilitlerden sonra kimlik bilgisi okunamazsa 503, kesin iptal 401. Hiçbir şey
  uygulamayan her ana makine kaydı yanıtı koduyla bir günlük satırı ve denetim
  kaydı yazar. Yazmadan sonraki yayım kısa kesilmez; yineleme o sürerken
  meşgul, sonra `present`. Kurulum incelemesinin bölge geneli kuralı değişmedi;
  çakışma nedeninin kendi engeli (`server_setup_infrastructure_dns_zone_overlap`)
  ve katılma beklemesi (`server_setup_peer_zone_overlap`) var.
- **"Ekle…".** Yedek sunucunun isteği (`webmail_address_dns_record.go`) her
  503'ü `busy` (lisans kodları kendi nedenini korur), yanıtsız kalan teslim
  edilmiş isteği `unknown/no_answer` sayar; sayfa 25 sn sonra yeni bir istek
  kimliğiyle bir kez yeniden sorar, sonra kararı kişiye bırakır ("Yeniden
  sor", aynı onay). Hiçbir yoklama değişiklik göndermez.
- **Şema / sürüm geçişi.** Yok; eklemeli yanıtlar ve bu sunucunun kendi
  yanıtında bir sonuç daha. Eski bir ikincil ZONE_REVIEW'u genel reddi, meşgul
  503'ü bilinmiyor olarak okur; eski bir birincille eşleşen yeni bir ikincil o
  birincilin CONFLICT'ini ve sınırsız beklemesini görür.
- **Kurtarma.** Meşgul ya da bilinmeyen bir son, bir yinelemenin çoğaltacağı
  hiçbir şey uygulamaz: alıcı içeriğe göre idempotenttir.
- **Kanıt.** `cmd/panel/remote_dns_host_record_receiver_test.go` (gerçek TLS
  üzerinden sınır içinde meşgul, ana bölgenin yanında alt bölge, bölge durumu
  kodları, ayrılan gönderen, yavaş bir yayım sırasında ve sonrasında yineleme,
  kurulum ikincilinin davranışı); `webmail_address_dns_record_tls_test.go`
  (gerçek TLS üzerinden üretim alıcısına karşı istek: laboratuvar durumu
  eklendi ile biter, meşgul, yanıt yok sonra zaten var, eski bir birincilin
  CONFLICT'i); `server_setup_zone_overlap_test.go`; web
  `webmail-dns-add-alpha135.test.mjs`, `setup-zone-overlap-alpha139.test.mjs`.
- **Açık.** Gerçek bir çiftte laboratuvar denemesi. Kimlik doğrulama katmanının
  kendi 401'leri günlük satırı yazmaz. Kurulum incelemesinin bölge geneli
  kuralının kendisi (daha dar bir kural ayrı bir kulvar). **Hiçbir P0 maddesi
  kapanmadı.**

### fix/db-delete-once ve fix/ai-apps-truthful dalları (veritabanı kimliğine bağlı olarak bir kez silinir; bekletilen alan adı silme beklediğini söyler; yapay zekâ uygulamaları neyin eksik olduğunu söyler; şema değişikliği yok; ilke 2 ve 4; D-024; D-025; 2026-11-20, aday alpha.140)

- **Neden burada.** Veritabanı silme iki adımlı bir değişikliktir (motorun
  silmesi, sonra panelin kayıtları) ve yeniden denemesi sahibin kurtarma
  yoludur: ilke 4 (motor adımından önce kalıcı denetim noktası, sınırlı ve
  yinelenebilir devam, asla ikinci bir bilinmeyen değişiklik) ve ilke 2
  (bilinmeyen, yok ya da başarısız değildir).
- **Kusur (taşınan 12. madde, düzeltmeden önce gösterildi).** Her basış
  `DROP DATABASE IF EXISTS <ad>` gönderiyordu. Kaybolan yanıt, kaldırılamayan
  kullanıcı ya da haklar veya yazılamayan kayıtlardan sonra kayıt listede
  kalıyordu; arada aynı adla açılan veritabanı (müşterinin kendi kullanıcısı
  silme bitene dek o ada tam adlı haklarını korur; elle; geri yüklemeyle ya da
  bir kurulumla) sonraki basışla içindekilerle birlikte siliniyordu; alan adı
  silmenin yeniden denemesinde de aynısı.
- **Sözleşme.** Panel ilk silmeden önce veritabanının kimliğini okur
  (`Agent.DatabaseIdentityV1`: PostgreSQL oid'i; bu makinenin MariaDB'sinde
  veritabanı dizininin aygıtı, düğüm numarası, düğüm kuşağı ve doğum zamanı;
  kaydın kendi hesabıyla: PostgreSQL oid'i, MariaDB'de yok) ve hiçbir şey
  silinmeden önce `panel_settings` `database_delete_v1:<id>` (durum `sent`)
  olarak yazar. `Agent.DropDatabaseOnceV1` yalnız motor o kimliği gösterirken
  siler (silindi / yok / başkası; istemcisi hata veren silme ifadesi yeniden
  okunur). Üçünden sonra işaret `dropped` olur ve sonraki basışlar yalnız
  kullanıcıları ve kayıtları bitirir; arada aynı adla açılan veritabanı
  kullanıcılarıyla bırakılır. Kimliksiz sonraki basış hiçbir şey silmez
  (`DATABASE_DELETE_UNVERIFIED`). Doğrulanmış ret ya da hata bu basışın
  yazdığı işareti siler; bilinmeyen sonuç onu tutar; kayıtların işlemi onu
  (ve bir zincirleme silmenin sahipsiz bıraktıklarını) kaldırır.
- **Bekletilen alan adı silme (alpha.138 laboratuvarı).** Yedeğin bölge
  listesi onayı için bekletilen bir kaldırma, uzlaştırıcı kuruluyken
  yayımlayıcı hazır olduğunda da aynı bekleme olarak okunur (yedek onayladı;
  sonraki denetim onu yayımlar); "incomplete" yalnız uzlaştırıcı kurulu
  değilse, kaldırmayı bir kenara koyduysa ya da hazır motor yoksa. Salt okur.
- **Yapay zekâ uygulamaları (PR #338).** Sürümle kurulan bir bileşen için
  genel kurulum isteği hiçbir şey sıraya girmeden reddedilir
  (`COMPONENT_INSTALLED_BY_VERSION`); uygulamaların olguları eklemedir; yeni
  bir yaşam döngüsü değişikliği yok.
- **Şema / sürüm geçişi.** Yok. Eklenen panel ayarı satırları, Agent
  çağrıları ve ret kodları. Eski bir Agent'ta iki çağrı da yok, bu yüzden
  karışık bir çift hiçbir şey silmez; alpha.139 işaret satırlarını görmezden
  gelir (silmesi eskisi gibi davranır).
- **Kurtarma.** Herhangi bir yerde kesilen silme aynı Sil ile sürer:
  işaretten önce hiçbir şey olmadı; `sent` ile sonraki basış saklanan kimliğe
  bağlıdır; `dropped` ile silmeden biter. Hiçbir şey kendiliğinden yeniden
  denenmez.
- **Kanıt.** `cmd/panel/database_delete_once_test.go` (alpha.139'da başarısız
  oldu: MariaDB ve PostgreSQL'de kaybolan yanıt, kalan kullanıcılar, kimlik
  yok, alan adı yeniden denemesi, kaydın kendi hesabı),
  `database_delete_test.go`, `domain_deletion_pending_dns_test.go`;
  `cmd/agent/database_drop_once_test.go` (gerçek ext4'te dizin kimliği);
  `component_installed_by_version_test.go`, `service_apps_os_test.go`; web
  `databases-page-alpha133.test.mjs`, `ai-apps-truthful-alpha140.test.mjs`.
- **Açık.** Gerçek MariaDB ya da PostgreSQL çalışmadı (laboratuvar).
  Oluşturmanın geri alma adımları kendi isteklerinin yaptığını hâlâ adıyla
  siliyor; "başka bir veritabanı bu adı taşıyor" sonunun kaydı panelden
  kapatma yolu yok. **Hiçbir P0 maddesi kapanmadı.**

### security/s1-sql-rights, fix/pg-utf8 ve fix/withdraw-open-webui dalları (dosyadan gelen SQL veritabanı sahibinin haklarıyla çalışır; yöneticinin PostgreSQL oturumları sabit arama yoluyla; yeni PostgreSQL veritabanları UTF-8 ve başka hesaplara kapalı; Open WebUI geri çekildi; şema değişikliği yok; anayasa 1; ilke 4; D-022; D-024; D-025; 2026-11-20, aday alpha.141)

- **Neden burada.** Veritabanı geri yükleme sahibin kurtarma yoludur ve
  yüklemesi motorun yöneticisinden veritabanının kendi hesabına geçer: ilke 4
  (her ret güvenlik yedeğinden ve bir şey yazılmadan önce verilir) ve
  anayasa 1 (yetkili Agent müşteri içeriğini root ya da motor yöneticisi
  haklarıyla asla çalıştırmaz).
- **Kusur (20 Kasım 2026 kiracı yalıtımı denetimi; düzeltmeden önce özel
  motorlarda gösterildi).** Geri yükleme (yerel ya da müşterinin yönettiği
  uzak bir hedeften), başarısız bir geri yüklemeden sonra geri konan
  güvenlik kopyası, veritabanı, site ve WordPress kopyaları ve cPanel içe
  aktarması dosyayı korumalı kip olmadan root olarak `mysql` ya da postgres
  olarak `psql` ile yüklüyordu; yöneticinin bir müşteri veritabanındaki
  PostgreSQL oturumları o veritabanının arama yolunu kullanıyordu.
- **Sözleşme.** Tek bir yükleyici (`cmd/agent/database_owner_load.go`):
  MariaDB'de `--no-defaults --sandbox --local-infile=0` istemcisi, veritabanının kendi
  kullanıcısı olarak, sitenin hesabı altında (korumalı kipi olmayan istemci
  reddedilir, yerine başkası konmaz; DEFINER yükleyen kullanıcı olarak
  yazılır; hiçbir şey yüklenmeden ikili günlük kapısı okunur); PostgreSQL'de
  protokol üzerinden sahip rolüyle tek işlemde (yönetici rolü ya da sahip
  olmayan reddedilir). Panel her veritabanının kayıtlı hesabını gönderir.
  Yöneticinin her PostgreSQL istemcisi `search_path=pg_catalog,pg_temp` ile
  başlar (`cmd/agent/pg_admin_session.go`, bir testle korunur). Yeni
  PostgreSQL veritabanları: template0, UTF-8, `ALLOW_CONNECTIONS false`,
  `REVOKE ALL … FROM PUBLIC`, açılır, geri okunur; kapatılamayan veritabanı
  bu çağrının yaptığı rolle birlikte kaldırılır.
- **Şema / sürüm geçişi.** Yok (şema 079). Eklenen istek alanları, ret
  kodları, salt-okur `PostgreSQLDatabaseEncodingsV1` ve katalogdaki
  `withdrawn`. Eski bir Panel'le yeni bir Agent, hesap olmadığı için geri
  yükleme ve kopyaları hiçbir şey yazmadan reddeder; alpha.140'a dönmek
  önceki yükleme yolunu geri getirir.
- **Kurtarma.** Reddedilen geri yükleme hiçbir şeyi değiştirmedi (güvenlik
  yedeği alınmadı); PostgreSQL tek işlemini korur; MariaDB güvenlik kopyasını
  aynı hesabın haklarıyla geri koyar. Panelsiz durumda paket biçimi aynıdır
  ve belgelenen elle geri yükleme her dökümü veritabanının kendi kullanıcısı
  olarak yükler.
- **Kanıt.** `cmd/agent/sql_rights_engine_test.go` (dört saldırı alpha.140'ta
  düşer, burada gerçek MariaDB 11.8.6 ve PostgreSQL 17.12'de geçer),
  `sql_rights_replay_engine_test.go`, `pg_admin_session_test.go`,
  `database_owner_load_test.go`, `sql_rights_linux_test.go`,
  `pg_utf8_engine_test.go`, `service_apps_withdrawn_test.go`.
- **Açık.** Henüz laboratuvar denemesi yok. Bir veritabanını başka bir
  PostgreSQL kümesine taşımak onu hâlâ kümenin sahibinin haklarıyla geri
  yükler; alpha.141'den önce açılan veritabanları başka hesapların oturum
  açmasına açık kalır; eklenen PostgreSQL kullanıcıları, geri yüklemenin
  yeniden kurduğu nesnelerdeki haklarını yitirir. **Hiçbir P0 maddesi
  kapanmadı.**

### security/s2-names ve security/s3-files-mail dalları (başka bir hesabın ya da sunucunun adları, portları ve dosyaları müşterinin erişimi dışında; şema 79 -> 80, yalnız tetikleyiciler; anayasa 1; ilke 1 ve 4; D-022; D-024; D-025; 2026-11-20, aday alpha.142)

- **Neden burada.** Alan adı oluşturma ve silme yaşam döngüsü yollarıdır,
  veritabanı tetikleyicisi bir şema geçişidir; site silmenin hesap adımları
  ve tek seferlik dosya kipi düzeltmesi sunucudaki durumu değiştirir:
  anayasa 1 (her işlem tam kendi kaynakları için yetkilendirilir), ilke 1
  (sahibin değiştirdiği kipler ve kendi `disable_symlinks` satırı korunur)
  ve ilke 4 (retler hiçbir şey yapılmadan verilir; telafi yalnız kendi
  işleminin yaptığını kaldırır).
- **Kusurlar (20 Kasım 2026 kiracı yalıtımı denetimi; her biri düzeltmeden
  önce bir testle gösterildi).** Bir müşterinin aboneliği başka bir hesabın
  ya da sunucunun kendi adlarına eşit, altında ya da üstünde bir ad
  alabiliyordu (var olan altyapı bölgesi yeni alan adına veriliyordu); iki
  alan adı aynı sistem hesabını türetiyor, reddedilen oluşturmanın telafisi
  öbür sitenin zamanlanmış görevlerini ve FTP girişlerini siliyordu; bir
  Node.js sitesinin portu sunucunun kendi hizmetlerinin portu olabiliyordu;
  nginx başka bir hesabın dosyasına giden bağlantıyı izliyordu; siteye özel
  yapılandırma dosyaları herkesçe okunabiliyordu; müşteri yönergeleri PHP
  sınırlarını kaldırabiliyor ya da nginx'e root olarak dosya okutabiliyordu;
  Alan adı ekle, istekte adı geçen aboneliği erişim denetiminden önce
  okuyordu.
- **Sözleşme.** Panelde tek ad kuralı (`cmd/panel/hostname_claim.go`),
  aboneliğe ad veren her yolda (oluşturma, takma ad, içe aktarma, devir) ve
  yeniden veritabanında (göç 080: alan adı ekleme, yeniden adlandırma ve
  taşıma; takma ad ekleme ve güncelleme; aboneliğin sahip değişikliği).
  Yöneticinin kendi aboneliği böyle bir adı bilerek tutabilir; sıradan bir
  hesaba adı kim tutarsa tutsun aynı yanıt verilir. Adın alacağı hesap
  oluşturmadan önce denetlenir; Agent, adıyla yapılan her adımdan önce
  hesabın ev dizinini kanıtlar. Node.js portları 3001-3999 arasından,
  hiçbir zaman bir sunucu hizmetininki değil; Agent yeniden reddeder. Dosya
  sunan her blokta `disable_symlinks if_not_owner`; siteye özel dosyalar
  0640, barındırma kökü 0711, bir kez düzeltilir, sahibin değiştirdiği
  kipler korunur.
- **Şema / sürüm geçişi.** 79 -> 80: altı tetikleyici; tablo, sütun ya da
  satır değişmez. Çakışma tutan bir veritabanı da geçer ve çalışmayı
  sürdürür (yalnız yeni verilen ya da el değiştiren ad karşılaştırılır);
  eski sürüm bu kaydı reddeder, alpha.141'e dönüş güncellemeden önceki
  anlık görüntünün geri yüklenmesidir. Eklemeli: `HOSTNAME_NOT_AVAILABLE`,
  `APP_PORT_NOT_ALLOWED`, `TRANSFER_NAME_OVERLAP` ret kodları, Agent'ın
  `site_identity_exists` yanıtı, site parçasının `refused` sonucu, "Şu anki
  sorunlar"da üç tür, bir Agent makbuz dosyası (`tenant-file-modes-v1.done`).
- **Kurtarma.** Güncelleme hiçbir şeyi silmez ya da yeniden adlandırmaz: bir
  kurulumun zaten tuttuğu adlar ve portlar kalır ve yapılacakla birlikte
  "Şu anki sorunlar"da listelenir; başka bir sitenin hesabına rastlayan
  silme kendi parçaları için tamamlanır. Dosyalardaki her değişiklik panel
  olmadan da çalışan doğal nginx yapılandırması ya da dosya kipidir; sahip
  `chmod` ya da kendi `disable_symlinks` satırıyla geri alır, CelikPanel
  onun seçimini korur.
- **Kanıt.** alpha.141'de başarısız olup burada geçen kanıt testleri:
  `TestNameRuleProof*`, `TestNameRuleParentLookupWaitsForTheAccessCheck`
  (cmd/panel), `TestDeleteSiteLeavesAnotherSitesAccountCrontabAndLoginsAlone`,
  `TestNodeVhostRefusesAPortOfTheServersOwnServices`, `TestTenantIsolation*`
  (cmd/agent, internal/services); `TestSchema79DatabaseWithOverlapsUpgradesAndKeepsWorking`;
  bağlantı kuralı Debian 13'ün nginx 1.26.3'ünde; sürüm kurtarma
  laboratuvarı şema 80'i sabitler.
- **Açık.** Henüz laboratuvar çalışması yok. Web sunucusunun grubu hâlâ her
  site klasörünü okuyabilir (site başına grup gelene kadar engel bağlantı
  kuralıdır); hesap adları alan adlarından türetilir; posta, barındırılan
  her alan adı için imzalanır (sonraki sürüm). **Hiçbir P0 maddesi
  kapanmadı.**

### security/s3b-mail-signing, security/s1b-pg-leftovers ve fix/a143-lab-corrections dalları (posta yalnız göndericinin kendi alan adı için imzalanır, bağımsız incelemeden sonra fix/a143-mail'de düzeltildi; alpha.141'den önce açılan PostgreSQL veritabanları, bağımsız incelemeden sonra fix/a143-pg'de düzeltildi, küme taşıması çıkarıldı; alpha.142 laboratuvarının dört düzeltmesi; şema 80 -> 81, yalnız tetikleyiciler; anayasa 1; ilke 1, 2, 3 ve 4; D-022; D-024; D-025; 2026-11-21, aday alpha.143)

- **Neden burada.** Panelin açılışındaki posta onarım adımı doğal OpenDKIM
  ve Postfix ayarlarını yazar; PostgreSQL döngüsü doğal veritabanı haklarını
  değiştirir; veritabanı tetikleyicisi bir şema geçişidir; site
  silmenin uygulama birimi temizliği ve tek seferlik kip düzeltmesi yaşam
  döngüsü adımlarıdır: anayasa 1 (her işlem tam kendi kaynakları için
  yetkilendirilir), ilke 1 (sahibin düzenlediği `opendkim.conf`, süzgeç
  ayarları ve dosya kipleri korunur), ilke 2 (iddiadan önce doğrulanmış
  durum: her kapatma ve geri alma sonucunu geri okur; işlem başladıktan sonra
  kaybolan yanıt bilinmeyendir ve motordan uzlaştırılır, hiçbir zaman
  "değişmedi" sayılmaz), ilke 3 (durum sorgusu ikinci bir değişiklik
  başlatmaz: PostgreSQL sayfasını ya da "Şu anki sorunlar"ı okumak hiçbir
  şeyi değiştirmez; kapatmalar sıraya konur, başarısız olan her saat yeniden
  denenmez) ve ilke 4 (retler hiçbir
  şey yapılmadan verilir).
- **Kusurlar (her biri düzeltmeden önce bir testle gösterildi).** OpenDKIM,
  `From:` satırında barındırılan bir alan adı geçen her iletiyi, kimliği
  doğrulanmış ve yerel istemciler için ve 25. portta imzalıyordu; böylece
  başka bir müşterinin adresini taşıyan posta o müşterinin imzasıyla
  çıkıyordu (ilk sürümün bağımsız incelemesi şunları buldu: otomatik yanıt
  başka bir hesabın adresinden imzalı yanıt verebiliyordu; site postası,
  `authorized_submit_users` panelinki değilken `From:` satırına göre
  imzalanıyor, yine de yerinde gösteriliyordu; 25. port listesi sahibin
  sonradan eklediği süzgeçlerin önüne geçiyor ve OpenDKIM'den sonra da
  kalıyordu; yeniden adlandırmadan sonra kaçırılan yeniden başlatma hiç
  yapılmıyordu; durum yalnız açılışta kaydediliyordu; Arch'a OpenDKIM'inin
  reddettiği bir satır öneriliyordu; geri alma varsayılanları dosyaya
  yazıyordu); alpha.141'den önce açılan PostgreSQL veritabanları PUBLIC'in
  CONNECT ve TEMPORARY haklarını koruyordu (ilk sürümün bağımsız incelemesi
  şunları buldu: COMMIT'ten sonra kaybolan yanıt geri almanın kaydını
  siliyordu, başarısız kapatma saatte bir yeniden deneniyor ve gizleniyordu,
  hiçbir şeyin sahibi olmadan veritabanını kullanan roller görülmüyordu, bir
  rol adı koruma bloğunun dolar tırnaklı gövdesini bitirebiliyordu, tarama
  sayfayla büyüyordu ve yöneticinin yeniden açtığı veritabanı sonsuza dek
  uyarıyordu); alpha.142 laboratuvarından: bir müşterinin
  sunucu ya da yönetici adının altındaki kendi alan adının içinde alt alan
  adı reddediliyordu, yöneticiye uzak bir sahip söyleniyordu, hata veren bir
  Node.js birimi sitesinin silinmesini engelliyordu ve korunan sahip
  kipleri adlandırılmıyordu.
- **Sözleşme.** `SenderMacro {auth_authen}` imza anahtarını girişe bağlar;
  25. port smtpd'si `main.cf` süzgeç listesini OpenDKIM'siz alır, liste her
  açılışta ve posta süzgeci adımında yeniden hesaplanır ve OpenDKIM artık
  kurulu ya da listede değilken bunların ilkinde silinir (`$değişken` ya da
  `{ }` grubu içeren bir `main.cf` listesi CelikPanel'in önceki 25. port
  değerini korur ve bunu söyler, `port25_variable_own`, ya da
  `port25_variable` bildirir); otomatik yanıt yalnız kutunun kendi
  adresinden ya da aynı hesabın alan adlarından ona yönlendirilmiş bir
  adresten verilir (panel ve Agent; önceki yanıtlar yabancı adres olmadan
  yeniden yazılır, bir kez söylenir ve denetim kaydına geçer; bu her
  açılışta, her saat ve bir adın kimde olduğunu ya da bir adresin nereye
  teslim edildiğini değiştiren her işlemden hemen sonra, posta kilidi
  altında olur; yapılamayan yeniden yazma yanıtı kapatır, o da
  uygulanamazsa kutu başına saatlik yeniden denenen bir "Şu anki sorunlar"
  satırıdır); imza yalnız `authorized_submit_users` `root, vmail`
  olduğunda yerinde gösterilir ve imzayı değiştiren her yol durumunu
  kaydeder (erken dönüş bilinmeyendir); `SenderMacro`'suz bir derleme önceki
  yapılandırmayı korur, bunu söyler ve ona seçenek asla önerilmez.
  Eski bir veritabanı kendiliğinden yalnız dokunulmamış varsayılan
  haklarda, içinde hiçbir izi olan kayıt dışı rol yokken, kayıtlı her
  kullanıcının rolü varken, kümesinde izleme ya da çoğaltma rolü yokken ve
  bir günlük izlemeden sonra kapatılır (izleme başladıktan en az 24 saat ve
  en az 24 denetim sonraki ilk denetim; haklarının, içindeki rollerin,
  sahibinin ya da kayıtlı kullanıcılarının değişmesi onu yeniden başlatır;
  kayıt dışı bir rolün bir kez bağlı görülmesi onu bitirir); aksi hâlde
  onaylı tek kapatmayla listelenir. Kapatma "kapatıldı", "doğrulanmış olarak
  kapatılmadı" ya da "bilinmiyor" diye yanıtlanır; bilinmeyen kaydı korur ve
  her şeyden önce motorun durumundan uzlaştırılır; başarısız kapatma
  nedenini korur ve yalnız olgular değişince ya da yönetici basınca yeniden
  denenir; kapatmalar sıraya konur. Her kapatmanın tam bir geri alması
  vardır (panel ve düz SQL); yöneticinin yeniden açtığı veritabanı sayfada o
  tercih olarak kalır, "Şu anki sorunlar"dan çıkar, bir daha kendiliğinden
  kapatılmaz. Küme taşıması alpha.142'deki gibidir (sahip haklarıyla
  yüklemesi çıkarıldı; ROADMAP güvenlik dizisi 6. madde).
  Ad kuralı, alan hesap N'nin altında olduğu bir R tutuyorsa ve R bir sunucu
  adının ya da yöneticinin tuttuğu bir adın altındaysa N'yi muaf tutar;
  diğer her şey panelde ve göç 081'de reddedilmeye devam eder.
  `RemoveAppUnit`, değişmeyen kanıtından önce tam o birim için `systemctl
  reset-failed` çalıştırır; kip düzeltmesi korunan her kipi adlandırır.
- **Şema / sürüm geçişi.** 80 -> 81: göç 081, 080'in altı tetikleyicisini
  aynı adlarla kaldırıp yeniden oluşturur; tablo, sütun ya da satır yok,
  bu yüzden çakışma tutan bir veritabanında da uygulanır; eski sürüm kaydı
  reddeder, alpha.142'ye dönüş güncellemeden önceki anlık görüntünün geri
  yüklenmesidir. Eklemeli: `WireMailFiltersResponse.signing`, "Şu anki
  sorunlar" türleri `mail_signing` ve `postgresql_databases_open`, sürüme
  bağlı Agent çağrıları `PostgreSQLPublicAccessScanV1/CloseV1/UndoV1`
  (`unknown`, `missing`, `replication` yanıtları),
  panel_settings satırları `postgresql_public_v1:<kimlik>` ve
  `postgresql_public_list_v1`.
- **Kurtarma.** Yeni bir `opendkim.conf`, yeniden adlandırmadan önce
  `opendkim -n` ile denetlenir ve OpenDKIM onunla çalışmazsa geri konur
  (açılışta ve ikinci incelemeden beri `ConfigureDKIMSigning`'de de);
  Postfix yazmaları herhangi bir hatada ters sırayla geri alınır (varsayılanında
  olan ayar yeniden silinir) ve Postfix yeniden yüklenir; OpenDKIM'in yeniden
  başlatılması yeniden adlandırmadan önce borç olarak kaydedilir ve bir
  kesintiden sonraki açılışta yapılır; yeniden başlatma sırasında iki
  süzgeç listesi de CelikPanel'inse posta imzasız geçer
  (`milter_default_action = accept`), biri sahibinkiyse sahibin
  `milter_default_action` değeri ya da Postfix'in varsayılanı `tempfail`
  geçerlidir (gönderen sunucu yeniden dener; 587'deki kişi yeniden gönderir). Herhangi bir yerde kesilen kapatma
  veritabanını dokunulmamış ya da haklarıyla kapatılmış bırakır, panelin
  kaydını da motor hangisi olduğunu gösterene dek korur; veritabanı o zamandan beri değişmişse geri alma reddedilir ve
  hiçbir şey değiştirmez. Hepsi panel olmadan da çalışan doğal yapılandırma
  ve haklardır; sahip bunları `docs/TENANT-ISOLATION.tr.md` ve
  `docs/DATABASE-USERS.md` içinde adı geçen düz ayar ya da komutlarla geri
  alır.
- **Kanıt.** `TestMailSigningKeyFollowsTheLoginNotTheFromHeader` ve dağıtım
  matrisinde Debian 12/13 ve Ubuntu 22.04/24.04'ün gerçek OpenDKIM'i;
  posta düzeltme turunun `TestMailAutoresponderRefusesAnotherAccountsAddress`,
  `TestMailAutoresponderStoredForeignAddressIsRemovedAtStart`,
  `TestMailSigningLocalSubmitDecidesTheState`,
  `TestMailSigningPort25FollowsTheOwnersLaterMainList`,
  `TestMailSigningOwedRestartIsMadeAtTheNextStart` testleri ve matrisin
  gerçek `postconf` durumları;
  özel PostgreSQL 17.12'de
  `TestS1bClosingAnOldDatabaseKeepsItsUsersAndRefusesOthers` ve düzeltme
  turunun `TestS1bFix*` testleri (COMMIT'ten sonra kaybolan yanıt, sütun
  hakları, ayarlar, ilkeler ve kullanıcı eşlemeleri, dolar tırnaklı gövdeyi
  bitirecek adlı bir rol, rolü olmayan kayıtlı kullanıcı, mantıksal
  çoğaltma abonesi, tek tarama oturumunda 300 veritabanı), panelin
  `TestPGPublic*` testleri;
  `TestOwnSubdomainUnder*RuleAndTriggersAgree`,
  `TestSchema80DatabaseWithServerZoneOverlapsUpgradesAndLetsOwnSubdomainsIn`,
  `TestOlderReleaseRefusesALedgerWithTheOwnSubdomainEntry`,
  `TestAppUnitRemovalForgetsAFailedUnit`,
  `TestTenantIsolationModesAreTightenedOnceThenLeftToTheOwner`; sürüm
  kurtarma laboratuvarı şema 81'i sabitler.
- **Açık.** Henüz laboratuvar çalışması yok. Arch Linux'un OpenDKIM'inde
  `SenderMacro` yok: orada girişle gönderilen posta, `From:` satırında
  geçen barındırılan her alan adı için hâlâ imzalanır; panelin kaydetmediği
  veritabanlarına dokunulmaz; istisnayla açılan alt alan adı "Şu anki
  sorunlar"da hâlâ listelenir; SQL_ASCII bir PostgreSQL sunucusu hâlâ
  laboratuvarda denenmedi; kapatma yalnız PostgreSQL 17'de çalıştırıldı;
  taşıma müşterilerin veritabanı kodunu hâlâ yöneticinin haklarıyla
  çalıştırır. **Hiçbir P0 maddesi kapanmadı.**

### fix/a144-lab-corrections dalı (alpha.143 laboratuvarının altı bulgusu ve web postası adresinin bir güvenlik düzeltmesi; şema değişikliği yok; anayasa 1 ve 3; ilke 2, 3 ve 4; D-022; D-024; D-025; 2026-11-22, aday alpha.144)

- **Sayfadan uzun yaşayan değişiklikler.** Yöneticinin PostgreSQL kapatması ya
  da geri alması, yeni posta kutusu ve otomatik yanıt tarayıcının bağlantısında
  çalışıyordu; sayfadan çıkmak Panel'i Agent'ın işi ile kaydı arasında
  kesiyordu. Artık istek kimliğiyle (D-029), rotanın süre sınırıyla, ayrık bir
  bağlamda çalışırlar. Sayfadan çıkmak hiçbir şey bırakmaz; Panel'in durması
  istek satırını "bilinmiyor" bırakır, kapatma kaydı motordan uzlaştırılır,
  satırı olmayan posta kutusu açıkça söylenir ve yönetici onu alabilir.
- **Alma.** Panel yalnız CelikPanel'in kendi biçimindeki ve içinde ileti
  olmayan kutuyu alır; posta kilidi altında var olan bir satıra yeniden
  bakar; satır kaydedilmeden önce parolayı değiştirir; gerisi
  sahibin kalır (D-022).
- **Takma ad DNS'i.** CelikPanel'in eklediği kayıtlar `alias_dns_v1:<takma ad>`
  notunda, kayıtlarla aynı işlemde tutulur; kaldırma yalnız onları siler, o
  da bölge şu an takma adın alan adının şu anki hesabına aitken (abonelik
  devrinden sonra ikisi birlikte geçmiştir ve kayıtlar gider; başka hesabın
  bölgesinde hiçbir şey silinmez, not temizlenir ve Panel'in günlüğü kaydı
  adlandırır). Bitmeyen yayın bölgeyi işaretler, saatlik tur yayımlar; alan
  adı silmeyi asla durdurmaz; bölgesinin DNS kipi okunamayan işaret sonraki
  tura kalır.
- **Web postası adresi.** Yalnız `index.php` çalışır; bağlı klasörler yalnız
  durağan dosya verir; nokta dosyaları ve yedek görünümlü adlar reddedilir.
  Önceki biçimdeki dosyalar Agent'ın ilk açılışında bir kez yeniden yazılır;
  sahibin dosyası korunur, metin yanına konur; ikisi de dosya yeni biçime
  geçene dek Şimdiki sorunlar'da bir satırdır. alpha.143'e otomatik geri dönüş
  yeni dosyayı sahibinki sayar ve korur: web postası çalışmaya devam eder,
  hiçbir şey yeniden açılmaz.
- **Gece döndürmeden sonra trafik günlükleri.** nginx işçileri (`www-data`)
  `/var/log/celikpanel` klasöründen geçemiyordu; her döndürmeden sonra hata
  yazıp döndürülen dosyaya yazmayı sürdürüyorlardı. Agent'ın açılışında bir
  kez: CelikPanel'in ürettiği kipteki kök sahipli klasör 0700 → 0711 ya da
  0750 → 0751; trafik klasörü 0755 → 0710, sahibi root ve grubu web
  sunucusunun grubu (yalnız çalışan süreçler geçer; hiçbir sitenin hesabı
  başka sitenin günlüğünü açamaz); diğerlerinin okuyabildiği trafik
  günlükleri 0644 → 0640; sertifika aracının günlük klasörü 0700 kalır;
  başka kip (sahibi ve grubuyla), grubu ne web sunucusunun ne de
  CelikPanel'in verdiği (root, celikpanel) olan 0710 kipli trafik klasörü,
  bağlantı ya da başka sahip korunur ve adlandırılır. Yeni kurulumlar günlük
  klasörünü 0711, trafik klasörünü o grupla 0710 açar ve bir sitenin ilk
  günlüğünü 0640 oluşturur; web sunucusunun hesabına yalnız bunları
  oluştururken bakılır (bakılamazsa sitenin trafik ayarı olduğu gibi kalır,
  günlükte tek satır). CelikPanel'in döndürme dosyası her yeni günlüğü o
  hesap için 0640 oluşturur (yönetilen metin: sahibin değiştirdiği dosya
  korunur). Web sunucusunun kendi ortak hesabıyla çalışan programlar (henüz
  kendi hesabına taşınmamış Node.js siteleri, açıksa dağıtımın varsayılan
  PHP havuzu) günlükleri hâlâ okuyabilir: günlükler zaman ve bayt sayısı
  tutar, adres tutmaz; o programlar her sitenin sunulan dosyalarını zaten
  okur.
- **Laboratuvar.** 22 Kasım 2026'da bir deneme (PowerDNS'li Debian 13 ana ve
  BIND'li Ubuntu 24.04 yedek; ikisi de alpha.143 durumundan panelin kendi
  güncelleme sayfasıyla güncellendi; `6ed1f94a0`'dan yapılan, yalnız
  laboratuvara ait alpha.152 etiketi): ağır hata yok; web postası adresi
  düzeltmesi, ayrılan yollar, alma retleri, takma ad kayıtları ve trafik
  klasörü kipleri yukarıda yazıldığı gibi davrandı (bkz. sürüm notlarının
  "Laboratuvarda denetlenenler" bölümü). Web postasının posta
  gönderemediğini (yapılandırması postayı STARTTLS olmadan 587 numaralı
  porta veriyor; bu daldan eski) ve iki görünüm bulgusunu buldu; alpha.145'e
  planlandı.
- **Açık.** Tarayıcı bağlamını Agent değişikliğine
  veren diğer işleyiciler sonraki bir iş için listelendi; kendi bölgesi olan
  takma ad hâlâ DNS kaydı almaz; laboratuvarın denetlemedikleri sürüm
  notlarında listeli. **Hiçbir P0 işi kapanmadı.**

### fix/a145-webmail-send dalı (web postasının yerel kapısı kapandı; web postası gönderebilir; alpha.144 laboratuvarının iki görünüm bulgusu; şema değişikliği yok; anayasa 1 ve 3; ilke 2 ve 4; D-022; D-024; D-025; 2026-11-23, aday alpha.145)

- **Web postasının yerel kapısı (anayasa 1).** `/run/celikpanel-webmail.sock`
  soketi 0666'dır (nginx öyle açar): sunucudaki her hesap Roundcube'un
  `public_html` altındaki her dosyayı (eklentiler, temalar, `program/`)
  okuyabiliyor ve oradaki her `.php` dosyasını çalıştırabiliyordu. Artık
  kapalı bir liste yanıt verir (`/webmail/`, `/webmail/index.php`,
  `/webmail/skins/` altındaki stil dosyaları, CelikPanel'in PHP denetimi);
  Panel'in hazırlık denetimi ve Agent'ın PHP aracı kanıtı yalnız bunları
  sorar. Önceki biçimler CelikPanel'indir (tam metin) ve RPC hizmetinden önce
  Agent'ın açılışında bir kez yeniden yazılır (`nginx -t`, tek yeniden
  yükleme, hata olursa önceki dosya geri konur, açılış sürer); sahibin
  dosyası, CelikPanel'in metni yanında ve Şu anki sorunlar satırıyla korunur
  (adressiz adres türleri); yanındaki metin web postasıyla birlikte adıyla
  silinir. Soket taşınmaz, kipi değişmez.
- **Web postasının yapılandırması (ilke 4: yeniden yazma bir değişikliktir).**
  CelikPanel'in önceki metnindeki `config.inc.php` (adres satırlarıyla ya da
  onlarsız, tam eşitlik) Agent'ın açılışında bir kez yeniden yazılır; sahip ve
  kip yeni dosyaya yeniden adlandırmadan önce verilir, `des_key` korunur;
  başarısız yazma dosyayı olduğu gibi bırakır, "yeniden yazılamadı" diye
  söylenir (neden ve yeniden başlatma, asla elle düzenleme) ve bir sonraki
  açılışta yeniden denenir. Sahibin dosyası korunur, CelikPanel'in metni
  yanında (0600), gönderemediği sürece tek bir Şu anki sorunlar satırı (canlı
  okunur; kendiliğinden kalkar).
- **Takma ad DNS'i (ilke 2).** Bir bölgenin takma ad bekleme işareti yalnız
  bölgenin şimdiki kayıtlarının bir yayını yayın kilitleri altında
  tamamlanınca silinir (bekletilen yeniden yayın, bekleyen bir yayından sonraki
  izleyen yayın ya da saatlik turun adımıyla yeni bir yayın); sonradan
  kaydedilen bir kayıt işaretini korur.
- **Geri alma.** alpha.144'e dönüşte web postası göndermeyi sürdürür ve yerel
  kapı kapalı kalır; alpha.144 iki yeni metni sahibin değiştirdiği dosyalar
  sayar (web postasının yapılandırma adımı, PHP taşıması ve adres satırları
  güncelleme yeniden yapılana dek reddedilir).
- **Kanıt.** `TestA145*` (agent ve panel), `web/tests/a145-webmail-send-lab.test.mjs`;
  dağıtım yapılandırma matrisi yeni yerel kapı dosyasını işler ve nginx ile
  denetler; bağımsız bir inceleme onu gerçek bir nginx üzerinde çalıştırdı.
- **Laboratuvar.** Açık (liste PR #357'de).
- **Açık.** Web postası gönderemezken Webmail kartı Onar'ı yine sunar;
  "gönderemiyor" okuması sahibin kendi sertifika seçeneklerini ve `/* */`
  yorumlarını atlar; sokete ileten sahibin kendi bloğu yalnız oturum açma
  sayfasını ve stil dosyalarını alır. **Hiçbir P0 işi kapanmadı.**

### Dal fix/d1-stuck-operation (Finish'i başarısız olan kalıcı işlemi çalışan panel kapatır; kalp atışı kira bitmeden durur; şema değişmez; anayasa 2 ve 3; ilke 2 ve 4; P0.2; D-024; D-025; 23 Kasım 2026, alpha.145 laboratuvarından sonra)

- **Kusur (alpha.145 laboratuvarı, D1).** Yanıtsız kalan tek bir kira
  yenilemesi, Agent adımı sürerken işlemin işçisini durdurdu; Agent adım
  sürerken Finish'i reddetti ve Panel satırını kapatmadan döndü. Satır
  `running` kaldı ve `celikpanel-panel` yeniden başlayana dek her bileşen ve
  kurulum değişikliği reddedildi.
- **İlke 2 (zaman aşımı başarısızlığın, başarının ya da yeniden başlatma
  izninin kanıtı değildir).** Çalışan panel artık Agent'ın işini hiçbir şey
  değiştirmeden iş bitene dek okur, sonra tek satırı başlangıç kurtarmasının
  çalıştırdığı kodla kapatır (`reconcileInterruptedServiceOperationLocked`,
  ikisi için tek işlev). Agent'ın kaydı olmayan iş bilinmiyordur, bitmiş
  değildir: satır kapatılamamış kalır. İki dakika boyunca hiçbir okumayı
  yanıtlamayan Agent satırı kapatılamamış bırakır ve süreç kilidi bırakılır.
  Yarıda kalan iş hâlâ etkinken Agent başka her kirayı reddeder, bu yüzden iki
  ayrıcalıklı adım aynı anda çalışmaz; iş bittikten sonra güvenlik duvarı,
  DNS, posta TLS ve benzeri tek başına değişiklikler yeniden kabul edilir
  (kilidi alırlar, satırı değil), yarıda kalan kurulum panelin bir sonraki
  açılışında yeniden çalıştırılmadan önce, yarım kalmış bir bileşenin yanında
  çalışabilirler. Yöneticinin bu sırada gördüğü: bileşen ve kurulum
  değişiklikleri kapatılamamış satırın sözleriyle reddedilir (önce Agent'ı
  denetleyin, sonra panelin web işlemini yeniden başlatın); eski iş etkinken
  tek başına bir değişiklik Agent'ın "başka bir değişiklik hâlâ sürüyor"
  reddini alır. Tasarım gereği engellenmez: yarım bir kurulum bir güvenlik
  duvarı değişikliğini engellememelidir.
- **İlke 4 (geçici bir okumayı yinelemek, sonucu bilinmeyen bir değişikliği
  yeniden çalıştırmak değildir).** Değişen: işi
  `service_mutation_lease_expired` ile biten (adımı başarılı olmuş olabilir)
  bir kurulum, birlikte kurma, birlikte kaldırma, posta profili, çalışma
  ortamı ya da kurulum adımı, bir kişinin yeniden başlatmasından sonra değil,
  Agent'taki aksaklıktan yaklaşık 20 saniye sonra çalışan panel tarafından
  baştan yeniden çalıştırılır. Sınır: satır ve çalışan panel başına bir kez,
  bellekte tutulur; her yeniden başlatma, önceden olduğu gibi, bir kez daha
  izin verir. Dayandığı varsayım: kurulum adımlarının yinelenmesi zararsızdır
  (başlangıç tasarımı bunu zaten varsayıyordu). Web postası güncellemesi ya
  da adresi yalnız okunur. Kapatmanın yeniden deneme döngüsü yalnız ilk
  ayrıcalıklı eşitlemeden önce çıkan hataları yeniden sorar. Sunucu meşgul
  olduğu için Agent'ın reddettiği yeniden çalıştırma iki dakika boyunca
  yeniden istenir, sonra çalışan panelde kapatılamamış bırakılır;
  başka adımı olmayan başlangıçta satır doğru olanla biter ("sunucu meşgul
  kaldığı için yeniden çalıştırılamadı; ilk çalışmasının ne yaptığı
  bilinmiyor"; yönetici bileşeni denetler) ve başka değişiklikler yeniden
  kabul edilir. Asla "başlatılamadı" denmez.
- **Kalp atışı.** İşçi Agent'ın kesin yanıtıyla ya da Agent'ın yanıtladığı
  son yenilemeden (gönderildiği andan sayılarak) 45 saniye sonra durdurulur;
  bir yenileme kalan sürenin tamamı kadar bekleyebilir, yanıtsız kalan
  yaklaşık bir saniye sonra yeniden istenir ve ilki kiranın istendiği andan
  sayılarak planlanır: durma en geç Agent'ın 60 saniyelik kirası bitebilmeden
  15 saniye önce gelir ve nedeniyle günlüğe yazılır (v0.1.0-beta.11'e kadar 20 ve 15 saniye). Çalışan
  paket yöneticisi bu durdurmanın dışındadır; kendisi biter. Kural her tek başına değişikliği de yönetir
  (güvenlik duvarı, DNS, posta TLS, sertifikalar, VPN, web postası). Agent'ın
  kira kuralları değişmedi.
- **Şema ya da sürüm geçişi.** Yok. Kapatma aşamaları ve ret nedenleri
  bellektedir (okumaların üstüne konur); satırlar var olan aşama ve kodlarla
  yazılır. Saklanan tek yeni değer `service_operation_unsettled` uyarı
  türüdür; önceki sürüm onu genel uyarı satırıyla gösterir. Bir kurulum
  adımının satırı kabul edilen nokta güncellemelerini de `operation_data`
  içinde tutar (önceki sürümün yok saydığı ek bir anahtar).
- **Kurtarma davranışı.** Başlangıç kurtarması aynı işlevdir; kapatılamayan
  satır kendi ekranında, her retteki ve Şu anki sorunlar'da adlandırılır
  (sunucu sahibi önce Agent'ı denetler, sonra panelin web işlemini yeniden
  başlatır).
- **Kanıt.** `cmd/panel/d1_stuck_operation_test.go` (adım sayan sahte Agent:
  çakışma yok, ikinci çalışma sırasında yeniden başlatma, web postası
  güncellemesi ve adresi, kurulum, posta profili, sınırlar, ölçeklenmiş bir
  kiraya göre ölçülen kalp atışı durması), `web/tests/d1-stuck-operation.test.mjs`.
- **Açık.** Henüz gerçek sistem kanıtı yok (laboratuvar adımları L1–L8 PR'da);
  her kurulum yolunun başarılı ilk çalışmadan sonra yinelenmesinin gerçekten
  zararsız olduğu laboratuvarda gözlenir (L3), kanıtlanmadı; P0.2 işlem
  ortasında ulaşılamayan Agent için ilerledi, kapanmadı. **Hiçbir P0 işi
  kapanmadı.**

### Dal fix/a149-db-limits (Agent panelin sözüyle hiçbir ayrıcalıklı veritabanı hesabını değiştirmez; veritabanı kullanıcılarının sınırları Agent üzerinden; şema değişmez; anayasa 1; ilke 4; D-022; D-024; D-025; 26 Kasım 2026, aday alpha.149)

- **Neden burada.** Ayrıcalıklı Agent'ın bir erişim kapısını değiştirir:
  panelin adını verdiği bir veritabanı hesabına dokunan (parola, kilit,
  silme, hak geri alma, sınırlar, nesnelerin sahibi ve alıcısı olarak
  veritabanı sahibi) ya da bir veritabanını silen, boşaltan, içine yükleyen
  veya açan her Agent çağrısı.
- **Sözleşme.** Agent hesabın nelere sahip olduğunu kendisi okur ve sıradan
  bir hesap değilse hiçbir şeyi değiştirmeden reddeder; aynı denetim yazının
  kendi işleminde (PostgreSQL) ya da bileşik ifadesinde (MariaDB) yinelenir;
  okunamayan durum reddedilir (`cmd/agent/database_account_guard.go`,
  docs/DATABASE-USERS.md). Veritabanının sahibi de aynı kurala uyar (yalnız
  süper kullanıcı olmadığı ve hiçbir `pg_*` rolünün üyesi olmadığı sürece
  `celikpanel_admin` istisnadır). Hiçbir Agent çağrısı motorun kendi sistem
  veritabanlarına dokunmaz. Ret, ekranların kişinin dilinde söylediği bir
  koddur.
- **Bunun verdiği güven sınırı.** PostgreSQL 16 ve sonrasında ele geçirilmiş
  bir panele karşı gerçek bir sınırdır. MariaDB'de ve PostgreSQL 15 ya da
  daha eskisinde panelin kendi veritabanı hesabı zaten bu ağırlıkta haklara
  sahiptir (DATABASE-ADMIN-ACCOUNT.md: `ALL PRIVILEGES ON *.* WITH GRANT
  OPTION`; 16'dan önce CREATEROLE kendine `pg_*` rollerini verebilir); orada
  ret ele geçirilmiş bir panele karşı değil, yanlışlıklara karşı korur.
  Başka bir sitenin veritabanını yalnız panelin kendi denetimleri korur.
- **Şema / sürüm geçişi.** Yok. Eklemeli yanıt alanları (`account_refused`,
  `account_refused_name`) ve `panel_settings` kayıtları (`db_role_limits_v1`
  içinde `connections`, `unknown`, `prev`; `db_limits_unapplied_v1`);
  alpha.148 bunları yok sayar. alpha.148'e dönmek önceki çağrıları geri
  getirir; ret hiçbir durum tutmaz.
- **Kurtarma.** Ret hiçbir şeyi değiştirmedi; sunucunun yöneticisi işlemi
  sunucunun kendisinde yapar. MariaDB yerine çalışan yerel MySQL yönetilmez
  (`unsupported_engine`); yöneticinin elle kaldırdığı hesap yok sayılır, bu
  yüzden silme o zaman tamamlanır.
- **Kanıt.** `cmd/agent` içinde çağrı ve motor başına birim testleri
  (denetim, veritabanı sahibi, sistem veritabanları, MariaDB yerine MySQL) ve
  `cmd/panel` (sınır kayıtları); gerçek motor testi
  `database_account_guard_engine_test.go` (bir laboratuvar adımı).
- **Açık.** Henüz laboratuvar çalışması yok (pull request'teki laboratuvar
  listesi). PostgreSQL kuralı parametre ayrıcalıklarına, yönetici
  işlevlerine doğrudan verilmiş EXECUTE haklarına ve süper kullanıcının
  çalıştırdığı nesnelere sahip rollere bakmaz. **Hiçbir P0 işi kapanmadı.**

### Dal security/s1-signin-proof (güvenlik kulvarı A2, dilim S1: giriş kanıtı verilir ve gönderildiğinde denetlenir; şema değişmez; anayasa 1 ve 3; ilke 1, 2 ve 6; D-022; D-024; D-025; 29 Kasım 2026)

- **Neden burada.** Panelin erişim kapısını (`requireAuth`) değiştirir. Giriş
  çerezleri (güvenlik kulvarı A1, alpha.148) `__Host-` adlarını taşır; aynı
  alan adı altındaki başka bir ana makine adı onları artık koyamaz. Çerezler
  bağlantı noktalarını ayırmaz; panelin kendi ana makine adındaki bir site ya
  da hizmet onları yine alır ve koyabilir. Bu dilimden sonra da doğrudur:
  **o ana makine adı yalnız paneli sunmalıdır.**
- **Sözleşme.** Oturum çerezine yeni bir oturum jetonu koyan her yer (giriş,
  ikinci adımı, üç iki adımlı doğrulama değişikliği, "Farklı giriş yap",
  Geri dön) `issueSessionCookie` üzerinden geçer (`cmd/panel/signin_proof.go`);
  o, `secret.key` dosyasından türetilen anahtarla `celikpanel-signin-proof/v1`
  etiketi ve jetonun HMAC-SHA256 değerini `X-CelikPanel-Session-Proof`
  başlığında, `Cache-Control: no-store` ile gönderir. Geçişin taşıması ve
  `/auth/me` onu hiç göndermez; hiçbir uç nokta var olan bir oturumun
  kanıtını yalnız çerezler için vermez: "Farklı giriş yap" ve Geri dön yeni
  çerezin kanıtını yalnız istek geldiği oturumun kanıtını taşıdığında
  gönderir (Geri dön için "Farklı giriş yap" oturumunun kanıtı); başlıksız
  isteğe yalnız çerezi verir. Panelin sayfası (`web/src/auth/sessionProof.ts`,
  ilk yüklenen) kanıtı panelin kökeninin yerel deposunda tutar (tarayıcı
  depoyu engellerse sekme için bellekte; kişi o zaman sekme kapanınca, sayfa
  yeniden yüklenince ve her yeni sekmede yeniden giriş yapar) ve aynı
  kökendeki her `/api/` isteğine onu ya da `absent` değerini ekler. Bir
  girişin yanıtı kanıtsız gelirse (panelin önündeki bir şey başlığı
  kaldırmışsa) sayfa bir kanıt gelene kadar önceki sürüm gibi hiç başlık
  göndermez ve giriş sayfası bunu bir kez söyler. `requireAuth` onu oturum
  okunur okunmaz,
  bir şey yazan ya da oturum bitiren her adımdan önce denetler: başlığı yanlış
  ya da `absent` olan istek 401 alır (`SIGNIN_PROOF_MISMATCH`,
  `SIGNIN_PROOF_MISSING`, ilk açılıştan önceki bir oturum için
  `SIGNIN_FROM_BEFORE_UPDATE`) ve hiçbir şey yazmaz (`last_seen` yok, biten
  oturum yok, `Set-Cookie` yok). Yanlış kanıtla yalnız
  `POST /api/v1/auth/logout` kabul edilir. Başlıksız istek eskisi gibi geçer
  (`proofRequired = false`). `/dbtool/` vekili her `X-CelikPanel-*` başlığını
  iki yönde de kaldırır.
- **Ne yapar.** Panelin ana makine adındaki bir hizmetin tarayıcıya koyduğu
  çerez artık kişiyi başka bir hesaba sokmaz: bu sürümün sayfasının her isteği
  hiçbir şey yapılmadan reddedilir ve giriş sayfası ne olduğunu söyler. İki
  istisna vardır: ilk açılıştan sonraki 24 saat boyunca, güncellemeden önce
  açılmış bir oturum, sayfası kanıt tutmayan bir tarayıcıya konursa taşınır
  (böyle bir oturumun kanıtı yoktur); ve giriş yanıtları kanıtsız gelen bir
  tarayıcı (panelin önündeki bir şey başlığı kaldırıyorsa) hiç kanıt
  göndermez ve bir girişin yanıtı kanıtı getirene kadar yalnız önceki
  sürümdeki kadar korunur.
- **Ne yapmaz.** Böyle bir hizmetin okuduğu çerez, kanıt sonraki bir dilimde
  zorunlu olana kadar tek başına çalışır (başlıksız istek geçer); böyle bir
  hizmet kişinin oturumunu yine kapatabilir (çerez koyarak ya da doldurarak).
  Panelin kendi sayfalarında çalışan bir betiğe karşı hiçbir şey korumaz.
  Veritabanı araçları hâlâ panelin kökeninde açılır.
- **Şema / sürüm geçişi.** Yok. Tek `panel_settings` satırı,
  `auth.signin_proof_since`, panel sunmaya başlamadan önce ilk gerçek açılışta
  bir kez yazılır (`INSERT OR IGNORE`); `--check-startup-readiness` o noktadan
  önce döner ve hiçbir şey yazmaz. Yazılamazsa bilinmez kalır: önceki hiçbir
  oturum taşınmaz, herkes bir kez giriş yapar (hata yalnız panelin günlüğüne
  yazılır; "Şu anki sorunlar" listesinde satırı yoktur). İlk açılıştan önceki oturumlar
  `absent` gönderen bir sayfa için taşınır ("Farklı giriş yap" değil, yalnız
  `/api/`); kendi 24 saatleriyle biterler. Taşınan bir oturum "Farklı giriş
  yap" açamaz (401 `SIGNIN_FROM_BEFORE_UPDATE`; hiçbir şey oluşturulmaz:
  oturum, çerez ya da "Farklı giriş yap" denetim kaydı yok; taşınan oturumun
  kendi kullanımı, yaptığı her istekte olduğu gibi kaydedilir; bir giriş
  bunu bitirir). Yanlış kanıt asla taşınmaz. Kanıtı zorunlu kılan
  dilim, bu dilim kurulduktan en az 48 saat sonra gelir: güncellemeden önceki
  bir oturum ilk açılıştan sonra 24 saate kadar yaşar ve ondan, önceki sürümün
  bir sayfasıyla (başlıksız) açılan "Farklı giriş yap" oturumu 24 saat daha
  yaşayabilir.
- **Kurtarma.** Yeni panel başlamadan geri dönen güncelleme bu dilimden bir
  şey bırakmaz (satırı yalnız gerçek açılış yazar). Yeniden çalışan eski bir
  sürüm satırı, başlığı ve saklanan kanıtları yok sayar; bu sürüm sonra yeniden
  başlarsa satır ilk anını korur, eski sürümde açılan oturumlar bir kez
  reddedilir (`SIGNIN_PROOF_MISSING` ya da `SIGNIN_PROOF_MISMATCH`) ve kişi
  giriş yapar.
- **Kanıt.** `cmd/panel/signin_proof_test.go` (`TestSigninProof*`) ve
  `web/tests/session-proof.test.mjs`; laboratuvar adımları çekme isteğinde.
- **Açık.** Laboratuvar çalışması yok. Kanıt henüz zorunlu değil. **Hiçbir P0
  işi kapanmaz.**

### Dal security/b1-dbtools-port (güvenlik kulvarı A2, dilim B1: veritabanı araçları kendi kapılarında, 1924 numaralı portta açılır; şema değişmez; anayasa 1 ve 3; ilke 1, 3 ve 6; D-022; D-024; D-025; 30 Kasım 2026)

- **Neden burada.** Panelin erişim kapısını değiştirir (oturum çerezi
  okunduktan sonraki kabul, `requireAuth` ve yeni bir kapı tarafından
  kullanılan tek bir işlev olur), panel sürecine ikinci bir dinleyici ve
  panelin açılışından sonra bir güvenlik duvarı adımı ekler.
- **Sözleşme.** `admitSessionCookie` (`cmd/panel/middleware.go`),
  `requireAuth`'un daha önce kendi içinde yaptığı kabuldür: panelin portunda
  tam olarak önceki gibi davranır (mevcut `requireAuth`, giriş çerezi ve
  giriş kanıtı testleri değişmeden geçer). Araçların kapısı
  (`dbtool_gate.go`) onu `/dbtool/<araç>/` yolları için giriş kanıtı
  olmadan kullanır (bir sayfa geçişi kanıt taşımaz; yerini tek kullanımlık
  geçiş ve araç kaydının panel oturumuna bağlılığı alır) ve bir araç
  isteğini yalnız kişi yaptığında oturumun kullanımı sayar (güvenli olmayan bir
  yöntemle gönderilen bir form ya da sorgu ya da tarayıcının kullanıcı işaretiyle bir pencerede ya da çerçevede bir sayfa
  geçişi; düzeltme turu 1, ikinci düzeltme turunun sözleri). Geçiş (`POST
  /api/v1/dbtools/<araç>/pass`, `dbtool_pass.go`) bir `/api/` isteğinin
  bütün kapılarından geçer; ekip üyeleri orada reddedilir. Dinleyici
  (`dbtool_listener.go`) kendi işleyicisi ve panelin TLS yapılandırmasıyla
  ikinci bir `http.Server`'dır; `main` içinde yalnız açılış kapısı
  açıldıktan sonra başlar. Bağlanamama, sunmanın sona ermesi ya da bir panik
  yakalanır, günlüğe yazılır ve gösterilir (Şu anki sorunlar, araç kartı);
  süreci asla bitirmez. Panelin portunda `/dbtool/` hiçbir çerez okumayan
  bir yönlendirmedir (`dbToolPanelOriginRedirect`, her kimlik
  doğrulamadan önce). 1924 numaralı port bir portun yeniden seçildiği yerde
  ayrılmıştır (`internal/panellisten` `ChoiceRefusal`: panel portu, panel ve
  Agent tarafından; bir Node.js sitesinin yeni portu, panel tarafından);
  mevcut bir sitenin işlenip işlenmeyeceğine ya da sınırlarına taşınıp
  taşınmayacağına karar veren ortak kuralda değildir (ikinci düzeltme
  turu, 1. madde); kayıtlı portu 1924 olan bir Node.js sitesi portunu ve
  sahip olduğu her şeyi korur,
  her bağlanmadan önce sorulur (panelin tanımadığı, 1924'ü kullanan ve o
  anda durmuş bir program anlaşılamaz); iki aracın katalog girdisi de
  güvenlik duvarından TCP 1924 ister; istenen küme onu yalnız kapı portu
  kullanabildiği sürece tutar (hiçbir nedenden çakışma yok, HTTPS açık;
  ikinci düzeltme turu, 2. madde).
- **Ne yapar.** phpMyAdmin ve phpPgAdmin panelden kendi kökenlerinde
  (`https://<ana-makine>:1924`), kendi sayfa kurallarıyla açılır; panelin
  kökeninde artık hiçbir araç içeriği sunulmaz. Her araç isteği panel
  girişi, lisans, askı ve rolle yeniden kabul edilir.
- **Ne yapmaz.** Giriş kanıtı hâlâ zorunlu değildir (dilim S2): o zamana dek
  panelin ana makine adındaki bir hizmetin okuduğu panel çerezi her yerden
  bütün panel oturumudur; onunla bir geçiş ve kişinin açık araç girişi de
  alınır. Araç çerezi ve panel çerezi birlikte açık bir araç oturumuna yalnız
  kişinin kendi ağ adresinden (aynı NAT, bir VPN çıkışı, aynı IPv6 /64)
  ulaşır. Bir aracın kendi çerezleri panelin belleğinde kalır (düzeltme turu
  1): böyle bir hizmet artık bir araç girişini okuyamaz ya da yerleştiremez.
  Araçların yerel sunucusu hâlâ her yerel hesap için `127.0.0.1:8306`'yı
  dinler; canlı bir araç oturumunun çerezi olmadan yerel bir program
  alpha.152'de sahip olduğundan fazlasına sahip değildir; phpMyAdmin'den
  yüklemeler 1 MiB ile sınırlı kalır (dilim C). Aynı sitenin başka bir
  kökenindeki bir sayfa kişiyi hâlâ sayfa geçişiyle bir araca gönderebilir
  (yanıtı okuyamaz). Araçların portundaki bir betik kişiyi hâlâ panelden
  çıkarabilir ve iki araçtan birinde açık olan veritabanı girişiyle iş
  yapabilir. **O ana makine adı yalnız paneli sunmalıdır.**
- **Şema / sürüm geçişi.** Şema değişmez. Yazılanlar: güvenlik duvarı adımı
  1924'ü kendiliğinden içeri aldığında ya da onu ilk kez uygulanmış
  bulduğunda tek bir `panel_settings` satırı, `dbtools.firewall_opened`
  (`auth.signin_proof_since` gibi, yalnız gerçek açılışın adımı tarafından
  yazılır); kapının Şu anki sorunlar türlerinin mevcut `monitoring_alerts`
  satırları ve uyarı postaları; bir araç isteği panel oturumunun kullanımı
  olduğunda `sessions.last_seen_at`. Geçişler, araç oturumları ve araçların
  çerez kavanozları panelin belleğinde yaşar (yeniden başlatma onları
  bitirir). Güvenlik duvarı adımı mevcut eşitlemeyi (`syncFirewallLocked`,
  bir Agent güvenlik duvarı işi) kurulum başına en çok bir kez, bir
  açılıştan en az üç dakika sonra, sunucu sakinken (yeni kabul edilmiş
  güncelleme, panel ya da Agent değişikliği, makine kilidi ya da paket
  yöneticisi yokken) ve yalnız duvar açık, bir araç kurulu, 1924
  uygulanmamış ve uygulanan küme başka yönden CelikPanel'in kendisininken
  (böylece yalnız o portu değiştirir) kullanır. Daha eski bir sürüm satırı
  yok sayar. `--check-startup-readiness` bunların hepsinden önce döner:
  hiçbir şeye bağlanmaz, hiçbir şey yazmaz.
- **Kurtarma.** Yeni panel başlamadan önce geri dönen bir güncelleme bu
  dilimden hiçbir şey bırakmaz (dinleyici ve güvenlik duvarı adımı yalnız
  gerçek açılıştan sonra vardır). Panel kapalıyken "ileriye tamamlanmış"
  bir açılış: 1924'ü hiçbir şey dinlemez ve güvenlik duvarına
  dokunulmamıştır. Güncellemenin Agent'ı beklemesi ve defter denetimi asla
  uzamaz (adımın ilk Agent çağrısı açılıştan üç dakika sonradır). Daha eski
  bir sürüm yeniden çalışırsa `/dbtool/`'u yeniden panelin kökeninde sunar
  (önceki gibi görüntülenmez) ve 1924'ü yeniden port olarak kabul eder;
  1924, o sürümün bir sonraki güvenlik duvarı eşitlemesi kaldırana dek
  CelikPanel'in duvarında açık kalabilir ve orayı hiçbir şey dinlemez.
- **Kanıt.** `cmd/panel/dbtool_gate_test.go`, `dbtool_listener_test.go`,
  `dbtool_fixround1_test.go`, `dbtool_jar_test.go` ve
  `dbtool_firewall_once_test.go` (`TestDBTools*`), güncellenen rota matrisi
  ve vekil testi ile `web/tests/dbtools-door-b1.test.mjs`; laboratuvar
  adımları çekme isteğinde.
- **Açık.** Laboratuvar çalışması yok. Kanıt henüz zorunlu değil (S2);
  araçların yerel sunucusunun özel sokete taşınması ve büyük yüklemeler
  (C). **Hiçbir P0 maddesi kapanmaz.**

### Dal security/s2-proof-required (güvenlik kulvarı A2, dilim S2: giriş kanıtı zorunlu; şema değişmez; anayasa 1 ve 3; ilke 1, 2 ve 6; D-022; D-024; D-025; 1 Aralık 2026)

- **Neden burada.** Panelin erişim kapısını (`requireAuth`,
  `admitSigninProof`) değiştirir: `proofRequired` artık `true`. Yukarıdaki
  S1 ve B1 kayıtlarının kanıtın henüz zorunlu olmadığını söyleyen cümleleri
  o dalları anlatır; bu kayıt onların yerini alır.
- **Sözleşme.** Panelin portunun oturum çereziyle kabul ettiği her istek
  (aynı `requireAuth` üzerinden açılış kurtarma görünümü dahil), çerezin
  adlandırdığı oturumun kanıtını taşımalıdır; başlıksız istek `absent`
  sayılır. Reddedilen istek 401 alır (`absent` dışındaki her değer için,
  oturum ne kadar eski olursa olsun `SIGNIN_PROOF_MISMATCH`; başlık yoksa
  ya da `absent` ise ilk açılıştan önceki bir oturumda
  `SIGNIN_FROM_BEFORE_UPDATE`, değilse `SIGNIN_PROOF_MISSING`) ve hiçbir şey
  yazmaz: `last_seen` yok, biten oturum yok, `Set-Cookie` yok, denetim
  satırı yok, günlük satırı yok. Kanıtsız kabul edilen tek istek
  `POST /api/v1/auth/logout`tur ve yalnız oturumu kapatır (kullanım
  sayılmaz). API jetonları ve uzak DNS makine istekleri çerezden önce karara
  bağlanır ve değişmez; güncellemenin anonim yoklaması hâlâ 401
  `AUTH_REQUIRED` alır. 1924 numaralı porttaki veritabanı araçları kapısı
  kanıtı denetlemez (bir gezinme başlık taşıyamaz); geçişi kanıt isteyen
  bir `/api/` isteğiyle verilir ve yalnız panel çerezi orada hiçbir şey
  açmaz. Sayfa (`web/src/auth/sessionProof.ts`) başlığı her zaman gönderir;
  yeni oturum veren bir yanıt (giriş, ikinci adımı, üç iki adımlı doğrulama
  değişikliği, "Farklı giriş yap", Geri dön) kanıtsız gelirse ya da
  saklanan kanıtla giden bir istek `SIGNIN_PROOF_MISSING` alırsa (başlık
  ulaşmadı: yoldaki bir şey onu isteklerden çıkarıyor) sayfa o oturumu
  kendi çıkışıyla kapatır, giriş sayfasında kalır ve panelin kendi erişim
  denetimi (`auth/me`, `panel/availability`) kanıtı taşıyan bir isteğe
  yanıt verene dek her yüklemede nedenini söyler; böylece yanıtı kanıtı
  taşıyan bir giriş, istekler onu hâlâ kaybederken nedeni gizlemez. Kanıt
  kuralı `SIGNIN_FROM_BEFORE_UPDATE` kodunu yalnız başlık yoksa ya da
  `absent` ise, ilk açılıştan önceki bir oturumda verir; ama çerez adları
  geçişi aynı kodu kanıt kabul edildikten sonra da verir (düz addaki bir
  oturum çerezi), bu yüzden sayfa yalnız `SIGNIN_PROOF_MISSING` yanıtını
  "başlık ulaşmadı" diye okur.
- **Ne yapar.** Panelin ana makine adındaki bir web sitesinin ya da
  hizmetin okuduğu çerez tek başına işe yaramaz; yerleştirdiği çerez kişiyi
  başka bir hesaba sokmaz; parolayla giren bir betik girişin yanıtındaki
  kanıtı göndermelidir.
- **Ne yapmaz.** Böyle bir hizmet kişiyi yine oturumdan çıkarabilir ve bir
  veritabanı aracı açıkken iki çerezle, kişinin kendi ağ adresinden o aracın
  girişini yeniden kullanabilir. Panelin kendi sayfalarında çalışan bir
  betiğe karşı koruma yoktur.
- **Şema / sürüm geçişi.** Yok; yeni satır yok. Geçişe
  `auth.signin_proof_since` satırı karar verir (alpha.152'nin ilk açılışı ya
  da doğrudan atlamada bu sürümün ilk açılışı yazar;
  `--check-startup-readiness` asla yazmaz). alpha.152 ya da alpha.153'ten:
  o sürümlerin sayfalarının açtığı oturumlar kanıtlarını tutar, hiçbir şey
  sorulmaz. Daha eski bir sürümden doğrudan atlamada taşıma, o satırı kendi
  açılışında yazan panel süreci başladığında var olan yönetici
  oturumlarını, tam olarak onları kapsar (o anda, süreç hiçbir isteğe yanıt
  vermeden önce bir kez okunur) ve o sürecin çalışma süresinin en çok bir
  saati boyunca sürer: süre sürecin monoton saatiyle ölçülür, bu yüzden
  sunucunun saatini geri ya da ileri almak onu uzatmaz ve ona oturum
  eklemez; uykuya alınan bir makine uykuda geçen süreyi saymaz (güncelleme
  sayfası sonuna kendiliğinden ulaşır); bayiler, müşteriler,
  ekip üyeleri, "Farklı giriş yap" oturumları ve o açılıştan sonra açılan
  her oturum (kayıtlı zamanı ne derse desin) bir kez giriş yapar
  (`SIGNIN_FROM_BEFORE_UPDATE`, kayıtlı zamanı kaydedilen andan sonra olan
  oturumda `SIGNIN_PROOF_MISSING`); taşınan oturum "Farklı giriş yap"
  açamaz. Satırı hazır bulan bir açılış, satırda hangi zaman yazarsa yazsın
  kimseyi taşımaz: o saat içinde panelin yeniden başlaması taşımayı bitirir
  (yönetici bir kez giriş yapar); alpha.152 ya da alpha.153'ü zaten
  çalıştırmış bir sunucu, satır eksik olmadıkça (alpha.152 yazamadıysa,
  veritabanı satırı olmayan bir kopyadan geri yüklendiyse, satır elle
  silindiyse) hiç taşımaz; satır eksikse o açılış çalıştığında var olan
  yönetici oturumları, o açılışın çalışma süresinin en çok o saati boyunca
  yalnız çerezle kullanılabilir.
  alpha.152'nin ilk açılışından sonra daha eski bir sürümün sayfasının
  açtığı oturumun kanıtı yoktur: bu sürümün sayfası `SIGNIN_PROOF_MISSING`
  gösterir ve bir giriş bunu bitirir; hâlâ açık duran alpha.152'den önceki
  bir sürümün sayfası her girişten sonra kendi sözlerini ("tarayıcınız
  girişi saklamadı", paneli kendi adresinden açın) gösterir; bu sözlerin
  istediği gibi yeniden yüklenene dek böyle kalır.
- **Kurtarma.** Yeni panel başlamadan dönen bir güncelleme bu dilimden
  hiçbir şey bırakmaz. alpha.153 yeniden çalışırsa kanıtı yalnız varken
  denetler: bu sürümün sayfası çalışmaya devam eder ve bu sürüm yeniden
  çalışana dek yalnız çerez yine işe yarar; sonra o sürümün oturumları
  kanıtlarını korur ve başka bir şey sorulmaz.
- **Kanıt.** `cmd/panel/signin_proof_test.go` (`TestSigninProofIsRequired`,
  `TestSigninProofTransition`, `TestSigninProofCarryBelongsToTheStartThatWroteTheRow`,
  `TestSigninProofCarryIsTheSessionsThatExistedAtTheStart`,
  `TestSigninProofCookieAloneNeitherKeepsNorEndsASession`,
  `TestSigninProofNoRouteAnswersTheCookieAlone`,
  `TestSigninProofDBToolsPassNeedsTheProofAndTheCookieAloneOpensNothing`,
  `TestSigninProofSessionAnswersAreThePanelsOwn` ve diğerleri) ve
  `web/tests/session-proof.test.mjs`; laboratuvar adımları çekme isteğinde.
- **Açık.** Laboratuvar çalışması yok. **Hiçbir P0 maddesi kapanmaz.**

### Dal security/c1-dbtools-activity (güvenlik kulvarı A2, dilim C1: boşta kalma ayarı açık bir araç penceresine karşı da işler; araçların kapısı ne olduğunu söyler; şema değişmez; anayasa 1 ve 3; ilke 1, 3 ve 6; D-022; D-024; D-025; 1 Aralık 2026)

- **Neden burada.** Bir erişim kapısını değiştirir: araçların kapısında hangi isteğin panel
  oturumunun kullanımı sayıldığını (boşta kalma ayarı kabulün parçasıdır), 1924 numaralı portta
  kapının kendi iki yolunu ekler ve kapının ilettiğini değiştirir (araçların belgelerinde bir
  etiket; araçların bir belgeye verdiği 413 kapının sayfası olur).
- **Sözleşme.** `admitSessionCookie` (`cmd/panel/middleware.go`) araçların kapısında artık kendi
  başına kullanım kaydetmez: `toolsDoorUse` kaydı yalnız hazırlar, kapı onu (`recordToolsDoorUse`)
  bütün denetimler, kabulünkiler ve kendisininkiler, geçtikten sonra yazar; panelin portunda hiçbir
  şey değişmedi (`panelDoor`, mevcut testler değişmeden). Araçların kapısında kullanım yalnız
  kişinin başlattığı bir sayfa geçişi (`dbToolsRequestIsUse`: `Sec-Fetch-Mode: navigate` ile
  `Sec-Fetch-User: ?1`) ve kapının kendi bildirimi `POST /.celikpanel/activity`'dir
  (`dbtool_activity.go`); bildirim bir araç isteğiyle aynı kabulden (`admitDBToolsSession`, ortak;
  istemci adresini ana makine adından hemen sonra, oturumun aracından, ömründen ve boşta kalma
  süresinden önce denetler: başka bir adresten gelen istek yalnız adres sözlerini alır ve hiçbir şeyi
  değiştirmez) ve ek olarak gönderilmiş bir `Sec-Fetch-Site: same-origin`'den geçer, araç oturumu başına
  sınırlıdır (sınıra ancak araç oturumu, adresi ve panel çerezi eşleştikten sonra bakılır) ve 204
  ile yanıtlanır. `GET /.celikpanel/activity.js` hiçbir çerez okumayan, gömülü sabit bir dosyadır.
  Kapı, bir aracın kodlanmamış ve `</head>` etiketini ilk 256 KiB içinde, belgenin kendi baytları
  üzerinde HTML standardının belirteç ayırıcısının okuduğu gibi bulduğu 200 `text/html` belgesine
  tek bir sabit etiket ekler (emin olmadığı yerde hiç eklemez); yalnız o bölümü tutar, kalanını
  dokunmadan akıtır, aynı anda en çok 32 belge, bir istemci adresinden en çok 4 belge okur (sonraki
  dokunulmadan geçer; panele ortak bir adresten ulaşan kişiler bu dördü paylaşır, bir IPv6 istemcisi
  /64'üyle sayılır ve yanıtlarını okumayan bir istemci yerlerini yazma başarısız olana dek tutar; bu
  yüzden her biri kendi meşru araç oturumuna sahip birkaç böyle adres bir süre bütün yerleri yine
  alabilir ve sayfalar o zaman etiketsiz geçer), o yeri belgenin uzunluğuyla doğrusal bir işle bulur, indirmelere (satır içi
  olmayan `Content-Disposition`) etiket eklemez ve belgeleri `Accept-Encoding: identity` ile ister;
  başka her yanıt bayt bayt geçer. Bir araç oturumunun sonu
  nedeniyle bellekte kaydedilir (2000 kayıt, 24 saat; yalnız oturumun bağlandığı adrese söylenir,
  kayıt o adresin özetini tutar; `dbtool_ended.go`); araç çerezi panel sürecinin gizli olmayan bir
  adıyla başlar. Bir aracın her kaldırılması (`Agent.UninstallService`'in üç çağıranı) onu, kabul
  edilmiş değişikliğin içinde Agent'ın kaldırma çağrısından hemen önce, o çağrı bitene kadar
  kaldırılıyor diye işaretler (`dbtool_removal.go`). Kapı kendi gövde sınırını koymaz (alpha.153'teki
  gibi); araçların sunucusunun bir belge isteğine verdiği 413 kapının sayfası olur, tarayıcının
  durdurduğu bir yükleme kendi sayfasını alır (`dbtool_upload.go`). Durum her rol için `opening` ve
  `not_let_in` taşır; güvenlik duvarı adımı beş dakika sonra yeniden denemeyi sürdürür (bir deneme
  panelin değişiklik kilidini tutar, o anda başlayan bir yönetici değişikliğine "meşgul" denir).
- **Yaptığı.** Açık bir araç penceresi panel girişini boşta kalma ayarına karşı artık açık tutmaz;
  kişinin oradaki tıklamaları, tuşları, tekerleği ve dokunuşları dakikada en çok bir kez tutar.
  Kapanan pencere tek nedeni söyler; kaldırılan bir araç, araçların sunucusunun aldığından büyük bir
  dosya ve açılıştan sonraki ilk dakikalar nginx'in çıplak sayfalarıyla ya da doğru olmayan iki
  nedenle değil panelce söylenir. Etiket almayan bir araç sayfası (başlık bölümü 256 KiB içinde
  değil, kapı emin değil, 32 belge ya da aynı adresten - o adresin arkasındaki herkesçe paylaşılan,
  bir IPv6 istemcisi için /64'ü - 4 belge okunuyor, bir indirme, kodlanmış ya da
  HTML olmayan bir yanıt) daha az sayılır, hiçbir zaman daha çok değil.
- **Yapmadığı.** Bir araç sayfasındaki bir betik bildirimi hâlâ gönderebilir ve pencere açık
  kaldıkça kendi kişisinin oturumlarını canlı tutabilir; panelin ana makine adındaki bir web sitesi
  de iki çerezle, kişinin kendi ağ adresinden bunu yapabilir (açık araca da ulaşabildiği gibi).
  Getirme üst verisi göndermeyen bir tarayıcı bir araçta çalışırken bile boşta kalma süresinden
  sonra çıkarılır. Araçların yerel sunucusu, gövde sınırı (nginx'in) ve zaman sınırları ve yerel
  adresi değişmez (Agent'ın dilimi). Bir tarayıcıda aynı anda tek araç kalır.
- **Şema / sürüm geçişi.** Yok. İki kullanım türü için `sessions.last_seen_at` dışında hiçbir şey
  yazılmaz; neden kaydı, kaldırma işareti ve sınırlar bellekte yaşar.
- **Kurtarma.** Yeni panel açılmadan geri dönen bir güncelleme bu dilimden hiçbir şey bırakmaz.
  alpha.154 yeniden çalışırsa: kapısı her araç `POST` isteğini yeniden kullanım sayar (bilinen sınır
  geri gelir), `/.celikpanel/activity.js` ve `/.celikpanel/activity` isteklerine kendi sayfasıyla
  yanıt verir, böylece açık bırakılmış bir sayfadaki etiket hiçbir şey yapmaz, ve bu sürümün araç
  çerezlerini bilinmeyen sayar (kişi aracı yeniden açar); geri alınacak kayıtlı bir şey yoktur.
- **Kanıt.** `cmd/panel/dbtool_activity_test.go` (`TestDBToolsUseIsOnlyThePersonsNavigation`,
  `TestDBToolsActivityReportIsTheOnlyOtherUse`, `TestDBToolsActivityScriptIsTheDoorsConstantFile`,
  `TestDBToolsActivityPathsAreNotThePanels`, `TestDBToolsDoorAddsItsTagOnlyToToolDocuments`,
  `TestDBToolsAsksOnlyDocumentsUnencoded`, `TestDBToolsHeadEndFollowsTheTokenizer`,
  `TestDBToolsActivityTagIsAConstant`, `TestDBToolsPoliciesLetTheSameOriginScriptRun`,
  `TestDBToolsRefusedReportsSpendNobodysLimit`), `dbtool_activity_scan_test.go`
  (`TestDBToolsTagLandsOnTheDocumentsOwnBytes`, `TestDBToolsHeadScanNeverPanicsAndKeepsTheBytes`),
  `dbtool_activity_stream_test.go` (`TestDBToolsRewriteHoldsABoundedPart`,
  `TestDBToolsRewritesInFlightAreLimited`, `TestDBToolsRewritesShareIsPerClientAddress`),
  `dbtool_activity_linear_test.go` (`TestDBToolsHeadScanIsLinear`), `dbtool_activity_round2_test.go`
  (`TestDBToolsDownloadGetsNoTag`, `TestDBToolsFirstPartIsNoLargerThanTheDeclaredLength`),
  `dbtool_address_test.go` (`TestDBToolsAnotherAddressIsToldOnlyTheAddress`), `dbtool_ended_test.go`,
  `dbtool_removal_test.go` (`TestDBToolsRefusedRemovalClosesNoWindow`,
  `TestDBToolsRemovalMarkOutlivesACancelledRequest`, `TestDBToolsRefusedRemovalCallLeavesTrueWords`
  ile), `dbtool_upload_test.go`, `dbtool_opening_test.go`, güncellenen
  `TestDBToolsToolPollingDoesNotKeepThePanelAwake`;
  `web/tests/dbtools-activity-c1.test.mjs`, `web/tests/dbtools-door-c1.test.mjs`; laboratuvar adımları
  çekme isteğinde.
- **Açık.** Laboratuvar çalıştırılmadı. **Hiçbir P0 işi kapanmadı.**

### Dal sandbox/r3-0-php-readers (R3-0: panel ve Ajan PHP'si kendine ait bir PHP hizmetinde çalışan siteyi okur ve kabul eder; bu biçimi hiçbir şey yazmaz; şema değişmez; anayasa 1 ve 3; ilke 1, 2 ve 4; D-022; D-024; D-025; 1 Aralık 2026)

- **Neden burada.** Barındırılan PHP'nin yerel hizmet sahipliğini yalnız
  okunan tarafta değiştirir: R3 kulvarı her PHP sitesini dağıtımın ortak
  `php<sürüm>-fpm` hizmetinden `celikphp-<kimlik>.service` hizmetine
  taşıyacak (yapılandırma `/etc/celikpanel-php/<kimlik>.conf`, soket
  `/run/celikphp/<kimlik>/php.sock`). Daha yeni bir sürümden bu sürüme
  döndürülen sunucu bu siteleri sunmaya ve göstermeye devam etsin diye bu
  sürüm o biçimi anlamalıdır.
- **Sözleşme.** Sitenin biçimini tek kaynak olarak kayıtlı soketi
  (`sites.php_fpm_socket`) söyler (`services.SitePHPPlaceOf`). Ajan'ın
  vhost denetimi `/run/celikphp/<kimlik>/php.sock` yolunu yalnız o sitenin
  kendi numarası için kabul eder. Havuz sayfası, PHP ayarları ekranı, planın
  önizlemesi ve site yapılandırması sayfası sitenin kendi yapılandırmasının
  `[site<kimlik>]` bölümünü okur. Site yapılandırması sayfası onun üzerinde
  Yeniden kontrol et dışında hiçbir eylem sunmaz; havuz sayfası ve PHP ayarları
  ekranı denetimlerini göstermeye devam eder ve oradaki kayıt nedeniyle
  birlikte reddedilir (aşağıda). Böyle bir
  site için her havuz yazımı (kaydet, ayarlar, sürüm değişikliği, planın ve
  diskin yeniden yazımı, al, yeniden oluştur, uygula, oluştur, güvenlik acil
  durumunun taşıması) ve sitenin silinmesi, Ajan'a o hizmetin birim dosyası
  ya da yapılandırması sunucuda hâlâ var mı diye bir kez okutulduktan sonra
  hiçbir şey yazılmadan `SITE_PHP_OWN_SERVICE` ile reddedilir; Ajan aynı
  yazımları kendisi de reddeder (`per_site_php`). Daha yeni sürüm
  kurulamıyorsa sunucunun sahibi sitenin hizmetini sunucuda durdurup kaldırır
  (`sudo systemctl disable --now celikphp-<kimlik>`, ardından
  `/etc/systemd/system/celikphp-<kimlik>.service` ve
  `/etc/celikpanel-php/<kimlik>.conf` silinir ve `sudo systemctl
  daemon-reload` çalıştırılır; yöneticiye gösterilen ret bunları site için
  yazar); iki dosya da yoksa panel siteyi her site gibi siler, PHP sürümü
  seçimi ya da havuz sayfasının kaydı siteye bu sürümün kendi havuzunu ve
  kaydını verir. Bir PHP sürümündeki güvenlik acil durumu o
  sürümün siteye ait hizmetlerini de durdurur (birim dosyalarının
  `ExecStart=` satırından okunur) ve geri açışta yalnız önceden çalışanları
  yeniden başlatır; onları maskelemez. Yeniden başlatma gereksinimi onları
  PHP sayar. Daha yeni bir sürümün site taşıma kaydı (`php` bölümlü 4.
  sürüm) ve `site_auto_move_v1` içindeki `php` bölümü bayt bayt korunur,
  hiçbir zaman kapatılmaz ya da yeniden yazılmaz.
- **Yapmadığı.** Yeni biçimin hiçbir birimini, yapılandırmasını, soketini,
  kaydını ya da vhost'unu yazmaz, hiçbir şey başlatmaz ve taşımaz (bir
  kaynak taraması bunu kanıtlar). Acil durumda siteye ait hizmeti yeniden
  açılışta durmuş tutmaz (`/etc/systemd/system` içindeki birim dosyasının
  yanına maske konamaz); buna yazan sürüm karar verir.
- **Şema / sürüm geçişi.** Yok; ayar satırı yok. Taşıma alanları eklemelidir
  (`PHPForm`, `SiteID`); boş biçim, önceki her istekte olduğu gibi ortak
  biçimdir.
- **Kurtarma.** alpha.154'e dönmek hiçbir şey bırakmaz: yeni biçimden hiçbir
  sunucuda bir şey yoktur ve hiçbir şey yazılmadı. Hiçbir sitenin yeni
  biçimde olmadığı sunucuda kimsenin gördüğü hiçbir şey değişmez.
- **Kanıt.** `internal/services/site_php_form_test.go`,
  `internal/services/site_php_form_writers_test.go`
  (`TestNothingInThisReleaseWritesThePerSitePHPForm`),
  `cmd/agent/site_php_form_test.go`, `cmd/panel/site_php_form_test.go`; her
  test kendi parçası çıkarılınca başarısız olur.
- **Açık.** Laboratuvar çalışması yok (okunacak siteye ait hizmet henüz
  yok). **Hiçbir P0 maddesi kapanmaz.**

### Dal sandbox/r3a-php-service (yeni bir PHP sitesinin PHP'si kendine ait bir hizmette çalışır; hizmeti CelikPanel yazar, değiştirir, kilitler ve kaldırır; var olan sitelere dokunulmaz; şema değişmez; anayasa 1 ve 3; ilke 1, 2 ve 4; D-022; D-024; D-025; D-031; 2 Aralık 2026)

- **Neden burada.** Barındırılan PHP'nin yerel hizmet sahipliğini değiştirir:
  bu sürümden itibaren oluşturulan bir PHP sitesi (PHP türüyle bir alan adı,
  bir içe aktarma, türü PHP'ye çevrilen site) dağıtımın ortak
  `php<sürüm>-fpm` hizmetindeki bir havuz yerine sitenin dilimi ve
  korumasında `celikphp-<kimlik>.service`, yapılandırması
  `/etc/celikpanel-php/<kimlik>.conf` ve soketi
  `/run/celikphp/<kimlik>/php.sock` alır. Var olan siteler, ortak hizmetler
  ve araçların ve web postasının havuzları bu yüzden değiştirilmez, yeniden
  yüklenmez ya da yeniden başlatılmaz. Tam anlatım: SITE-SANDBOX.tr.md §10;
  böyle bir PHP'nin ulaşabildikleri: TENANT-ISOLATION.tr.md §3a.
- **Sözleşme.** Sitenin biçimini tek kaynak olarak kaydı söylemeye devam
  eder. Ajan'ın yazıcısı tek bir kurtarılabilir işlemdir (önce önkoşullar;
  yapılandırma sitenin hesabıyla `php-fpm<sürüm> -t` ile denetlenir; birim;
  `daemon-reload`; `enable --now`; koruma kanıtı; FPM yoklaması) ve vhost
  soketi ancak hizmet yanıt verdikten sonra adlandırır; bir yazımdan sonraki
  başarısızlık yalnız o çağrının yaptığını geri alır (3 Aralık 2026'dan
  beri, aşağıdaki blok). Her değişiklik yalnız o sitenin hizmetini yeniden yükler ya da
  yeniden başlatır; sürüm değişikliği önce yeni programı denetler ve herhangi
  bir başarısızlıkta önceki sürümün dosyalarını geri koyup onlarla yeniden
  başlatır. Bir sunucu olayı (eklenti, sunucu php.ini) ortak hizmet onu
  aldıktan sonra sürümün çalışan site hizmetlerine, aynı anda en çok sekizine,
  ulaşır; birinin başarısızlığı diğerlerini asla durdurmaz.
  `PartOf=php<sürüm>-fpm.service` ortak hizmetin durdurulmasını ya da yeniden
  başlatılmasını onlara taşır; kurulum bölümünün ikinci bağlantısı
  (`WantedBy=php<sürüm>-fpm.service`, 3 Aralık 2026'dan beri) onun başlatılmasının
  onları da başlatmasını sağlar. Güvenlik acil durumu onları tek adımda
  başlamaktan alıkoyar ve durdurur (`disable --now`; maskelemez); geri açış tam olarak
  önceden etkin olup çalışanları yeniden etkinleştirir ve başlatır; önceki
  durum kaydı `Disabled` alanını kazanır. Geri açış önce ortak hizmeti
  başlatır, site hizmetlerini ancak sonra etkinleştirir ve çalışmış olanları
  başlatır (4 Aralık 2026'dan beri): onun başlatılması o anda etkin olan her
  site hizmetini başlatır; böylece kilitten önce etkin olup çalışmayan bir
  hizmet durmuş kalır. Silme ve türün PHP'den başka bir
  şeye çevrilmesi hizmeti kaldırır (sahibin değiştirdiği dosyalar kenara
  alınır); başarısız bir kaldırma silmeyi durdurur (eksik olarak bildirilir)
  ya da tür değişikliğini geri alıp hizmeti yeniden başlatır. Sitenin
  numarasındaki bir unit dosyası başka bir hesap olarak çalışıyor ve bu
  sitenin ev dizinini bağlamıyorsa başka bir sitenindir: silme, bir oluşturmanın
  geri alınması ve tür değişikliği ona ve hizmetine dokunmaz, Agent'ın
  günlüğü adını verir (4 Aralık 2026'dan beri; D-022: barındırılan bir iş
  yükü asla durdurulmaz; D-025: geri alma yalnız kendi işleminin yaptığını
  geri alır). Yok olmuş bir
  hizmet, sitenin PHP sürümü yeniden uygulanınca yeniden kurulur. Kaydın
  çalışmasını söylediği hâlde çalışmayan hizmet (etkin, ya da acil durum
  kilidi dışında devre dışı) bir "Şu anki sorunlar" satırıdır (arka planda en
  çok dakikada bir, tek çağrıyla okunur; okumak hiçbir şeyi başlatmaz).
- **Yapmadığı.** Var olan hiçbir siteyi taşımaz, yeni sürüm yanıt verene kadar
  eski hizmeti çalışır tutmaz (site başına tek birim ve tek soket iki programı
  çalıştıramaz), bir okumada hiçbir şey başlatmaz ve güvenlik acil durumuna
  sahibin bir hizmeti elle başlatmasını engelleyecek bir yol vermez. Panelin
  bir site için rakamları PHP hizmetini (dilimini) içerir; site kartı onun için
  bir birim listelemez.
- **Şema / sürüm geçişi.** Yok; ayar satırı yok. Taşıma alanları eklemelidir
  (`OwnServiceStart`, `OwnServiceEnable`, `Disabled`, iki yeni Ajan çağrısı
  `Agent.SitePHPServicesV1` (okuma) ve `Agent.RemoveSitePHPServiceV1`); okuma
  çağrısını bilmeyen Ajan, böyle hizmeti olmayan Ajan sayılır ve
  alpha.156'nın (ve daha önceki sürümlerin) önceki durum kayıtları
  (`Disabled` yok) eskisi gibi okunur.
- **Kurtarma.** Kesilen oluşturma en fazla yapılandırmayı, birimi ve hiçbir
  vhost'un adlandırmadığı etkin bir hizmeti bırakır; oluşturmanın geri
  alınması (sitenin silinmesi) onu durdurur, devre dışı bırakır ve
  CelikPanel'in değişmemiş dosyalarını kaldırır. Kesilen bir değişiklik önceki
  ya da yeni yapılandırmayı bütün olarak bırakır (her biri bölünmeden
  yazılır); yenisi hizmetin bir sonraki yeniden yüklenmesinde ya da
  başlamasında yüklenir. Kesilen bir sürüm değişikliği birimi kayıttakinden
  başka bir sürümde bırakabilir (SITE-SANDBOX.tr.md §10: sayfanın gösterdiği
  sürümü yeniden seçin). Kesilen bir kaldırma eksik bildirilir ve yinelenir.
  alpha.156'ya dönüş: hizmetler yalnız yerel
  dosyalarla başlamayı sürdürür (kalanları aşağıdaki 3 Aralık 2026 bloğunun
  Kurtarma maddesi sayar). alpha.156 böyle bir siteyi kendi okuyucuları ve
  sözleriyle sunar, gösterir, değiştirilmesini ve silinmesini
  reddeder ve hizmetini kaldıran komutları adlandırır; alpha.156'nın kilidi
  bu hizmetleri durdurur ama devre dışı bırakmaz (maskelemez de), bu yüzden
  kilit sürerken bir yeniden açılış onları yeniden başlatır (yöneticinin
  komutlarını SITE-SANDBOX.tr.md §10 verir); kilidin açılması kilitten
  önce çalışanları başlatır. Bilinen açık: bu sürümün bir
  kilitte devre dışı bıraktığı hizmeti alpha.156 geri açarsa hizmet başlar
  ama devre dışı kalır; bir yeniden açılıştan sonra `sudo systemctl enable
  --now celikphp-<kimlik>` ya da bu sürümde sitenin PHP sürümünün yanındaki
  Uygula'ya kadar başlamaz. Geri dönmek var olan hiçbir siteyi değiştirmez;
  giden posta korumasının metni alpha.156'nınkine döner.
- **Kanıt.** `cmd/agent` (`site_php_service_test.go`,
  `site_php_create_test.go`, `site_php_change_test.go`,
  `site_php_events_test.go`, `site_php_service_transition_test.go`,
  `site_php_form_test.go`), `cmd/panel` (`site_php_form_test.go`,
  `site_php_service_create_test.go`, `site_php_service_events_test.go`,
  `hosting_php_own_service_test.go`, `hosting_php_transition_test.go`),
  `internal/services` (`site_php_service_test.go`,
  `site_php_form_writers_test.go`: biçimi yalnız listelenen işlevler yazar),
  `internal/sitesandbox`, `internal/sandboxbind`,
  `web/tests/site-php-own-r30.test.mjs`,
  `web/tests/site-php-service-r3a.test.mjs` içindeki bileşen testleri; her
  biri kendi parçası çıkarılınca başarısız olur. Gerçek bir PHP-FPM, nginx
  ya da birim başlatılmadı.
- **Açık.** Yalnız bileşen olarak test edildi, gerçek bir sistemde henüz
  kanıtlanmadı: Debian 13 ve Ubuntu 24.04 üzerindeki denetim (gerçek bir
  sunucuda böyle bir sitenin hizmetini oluşturmak, değiştirmek, sürümünü
  değiştirmek, kilitlemek ve silmek) henüz yapılmadı. Var olan siteler taşınmaz. **Hiçbir P0
  maddesi kapanmaz.**

### Dal sandbox/r3a-php-service (PHP'si kendine ait bir hizmette çalışan sitenin katalog kurucuları ve WordPress araçları o sitenin sınırları ve koruması içinde çalışır; önceki biçimdeki sitelere dokunulmaz; şema değişmez; anayasa 1 ve 3; ilke 1, 2 ve 4; D-022; D-024; D-025; 2 Aralık 2026)

- **Neden burada.** Panelin bir site hesabıyla komut çalıştırdığı yeri
  değiştirir (yaşam döngüsü ve yerel hizmet sahipliği): PHP'si kendine ait
  bir hizmette çalışan bir site için (yukarıdaki blok) her uygulama kataloğu adımı (kurucu, ondan
  sonraki adımlar, dosya yazmaları, kaldırma) ve her WordPress aracı adımı
  (envanter, doğrulanmış kopyalar, WordPress'in veritabanı adımı, bakım,
  bir kopyanın kaynağını okuması), Ajan'ın hiçbir koruması olmayan doğrudan
  alt süreci yerine, sitenin diliminde ve sitenin kendi PHP hizmetinin
  korumasıyla geçici `celiktool-<site kimliği>.service` birimi
  (`systemd-run --wait --pipe --collect --quiet`) olarak çalışır. Tam
  açıklama: SITE-SANDBOX.tr.md §10.1; erişim: TENANT-ISOLATION.tr.md §3a.
- **Sözleşme.** Adımın özellikleri, php türünün site hizmeti için kendi
  yönergeleriyle üretilir; tam olarak iki satır değiştirilir (adımın kendi
  ev bağlama kaynağı, çalıştırıcının `UMask=0027`'si) ve panelin araç
  klasörleri boş ve salt-okur gösterilir, yalnız adı verilen dosyalar geri
  bağlanır. Birimin komutunda ya da ortamında hiçbir gizli bilgi taşınmaz
  (yalnız standart giriş); `$` içeren sözcük reddedilir, bu yüzden
  `sh -c`/`php -r` metinleri `/var/lib/celikpanel-app-setup/steps` altında
  içerikle adlandırılmış, root'a ait sabit betiklere dönüşür. Bir sitede
  aynı anda bir adım; bu adla kalmış birim adımdan önce temizlenir.
  Çağıranın süresi bitince birim öldürülür ve temizlenir, çalıştırıcının
  kendi süre aşımı cevabı döner; bir dakika üstündeki `RuntimeMaxSec=`
  systemd'nin son güvencesidir. Başlayan Ajan, hizmet vermeden önce her
  `celiktool-*` birimini öldürür ve temizler. Programın kendi çıkış kodu
  dışındaki sonuçlar (başlamadı, sitenin bellek sınırı, görev sınırı)
  systemd'nin kendi günlük satırlarından (`_PID=1`) ve dilimin
  sayaçlarından ayrılır; kendi kodları ve sözleri vardır (birimi ve günlük
  komutunu yalnız yöneticiler okur). Ziyaretçilere hizmet eden hiçbir şey
  yeniden yüklenmez, yeniden başlatılmaz, durdurulmaz.
- **Yapmadıkları.** Önceki biçimdeki bir site için hiçbir şeyi değiştirmez
  (çalıştırıcıları, ortamı ve grupları önceki gibidir; testler iki biçimi de
  sabitler), var olan hiçbir siteyi taşımaz; veritabanı araçlarının
  istemcilerini, çalışma ortamı ve hizmet uygulamalarının sabit komutlarını,
  PHP yapılandırma denetimini ve SQLite sahip işçisini (müşteri kodu değil,
  sabit programlar) değiştirmez. Bir adım, sitenin kendi PHP hizmeti gibi
  hesabının ek gruplarıyla çalışır; önceki çalıştırıcılar hiç ek grup
  vermezdi. Site kartı değişmez.
- **Şema / sürüm geçişi.** Yok. Taşıma eklemeli: kataloğun kurulum ve
  kaldırma cevaplarında `StepLimit`, WordPress kodları
  `WORDPRESS_TOOL_NOT_STARTED`, `WORDPRESS_SITE_MEMORY_LIMIT`,
  `WORDPRESS_SITE_TASK_LIMIT`; bunları bilmeyen bir panel çalıştırıcının
  metnini önceki gibi gösterir. Giden posta korumasının listeleri ve
  bağlama yardımcısının bütün ev kuralı `celiktool` adını tanır.
- **Kurtarma.** Kesilen bir adım, Ajan'ı önceden durduğundaki gibi
  öldürülmüş bir adımdır: katalog ve WordPress işlemlerinin kendi kurtarması
  (yeniden başlatın; kaldığı yerden sürer) değişmez. alpha.156'ya dönüş: bu
  adımları yeniden kendi çalıştırıcılarıyla çalıştırır; `steps/` betikleri
  ve koruma metnindeki `celiktool` adları kalır, zararsızdır; sürüm
  düşürüldüğü anda çalışan bir adımı alpha.156'nın Ajan'ı durdurmaz, adım
  kendi `RuntimeMaxSec=` süresinde biter.
- **Kanıt.** Bileşen testleri: `internal/sitesandbox/tool_test.go`
  (systemd 249, 252, 255, 256, 257, 258 ve 262'de özellikler, retler),
  `egress_r2b_test.go` ve `php_kind_test.go` (koruma),
  `internal/sandboxbind/php_home_test.go`, `cmd/agent/site_tool_step_test.go`
  (iki çalıştırıcının iki biçimi, betikler, süre aşımında öldürme, sonuçlar,
  sitede aynı anda bir adım, Ajan başlangıcı),
  `cmd/panel/site_tool_step_words_test.go`,
  `internal/services/site_php_form_writers_test.go`,
  `web/tests/site-tool-steps-r3a2.test.mjs`. `systemd-run` çalıştırılmadı;
  hiçbir birim başlatılmadı.
- **Açık.** Yalnız bileşen olarak test edildi, gerçek bir sistemde henüz
  kanıtlanmadı (Debian 13 ve Ubuntu 24.04 üzerindeki denetim henüz
  yapılmadı); var olan siteler taşınmaz. **Hiçbir P0 maddesi kapanmaz.**

### Dal sandbox/r3a-php-service (iki bağımsız incelemeden sonraki düzeltmeler: bir site hizmetinin başladığı yerel dosyalar, soket klasörü, yazıcısı ve işlemleri, araç adımları; şema değişmez; anayasa 1 ve 3; ilke 1, 2 ve 4; D-022; D-024; D-025; D-031; 3 Aralık 2026)

- **Neden burada.** Yukarıdaki iki bloğun iki bağımsız incelemesi şunları
  buldu: sitenin kodu kendi soket klasörü üzerinden nginx'i başka bir hesabın
  PHP havuzuna yöneltebiliyordu; alpha.155'e dönmek yeni biçimdeki her siteyi
  bir sonraki başlangıcında durduruyordu; Ajan'ın umask ayarı altında her yeni
  PHP sitesi reddediliyordu; ayrıca bir dizi yaşam döngüsü açığı. Düzeltmeler
  yerel hizmet sahipliğini (birimin başladığı dosyalar, soket klasörünün
  sahibi), yaşam döngüsünü (Uygula, sürüm değişikliği, kilit, silme) ve erişim
  kapılarını (değişiklik isteğinin kimliği) değiştirir. Tam anlatım:
  SITE-SANDBOX.tr.md §10 ve §10.1; erişim: TENANT-ISOLATION.tr.md §3a.
- **Sözleşme.** `celikphp-*` ve `celiktool-*` birimlerinin başlangıçta
  çağırdığı her şey `/usr/lib/celikpanel-sandbox/sandbox-site-helper` ve
  `celikpanel-sitebind@.service` içindedir; bu adları hiçbir önceki sürüm
  yazmaz, değiştirmez, silmez. Ana süreç hesabın dinleme klasöründe
  `/run/celikphp/<kimlik>/fpm` dinler; birim systemd'den çalışma klasörü
  istemez, tek yazılabilir yol olarak `/run/celikphp/<kimlik>`'i adlandırır
  (`ReadWritePaths=-/run/celikphp/<kimlik>`) ve başlangıçtan önceki root adımı
  (`php-socket-prepare`) klasörleri bağlantı izlemeden root'un yapar, kalmış
  bir `fpm`'i sabit bir sınır içinde boşaltır ve hesaba verir; nginx, kayıt ve her root okuyucu yalnız root'un klasöründeki
  `/run/celikphp/<kimlik>/php.sock` yolunu kullanır. Birimin başlangıçtan sonraki root adımı (`php-socket-lock`)
  klasörleri bağlantı izlemeden açar, yalnız root'un olmayan bir `<kimlik>`
  klasörünü reddeder, kalmış yayımlanmış adı kaldırır, önce `fpm`'i
  `root:root 0711` yapar, sonra yalnız tek bir girdiyi kabul eder: `php.sock`,
  birimin hesabına ait, dinleyeni (çekirdekten okunur) birimin ana süreci olan
  bir soket; ancak ondan sonra onu, geri okunup aynı düğüm olduğu doğrulanan
  bir sert bağlantı olarak yayımlar; başka her durum başlatmayı sabit bir
  satırla düşürür ve hiçbir şey yayımlanmaz. `ExecStopPost=+…
  php-socket-unpublish` yayımlanmış adı her durdurmada kaldırır, sonra
  `fpm/php.sock`'u ve boş bir `fpm`'i; silme ve başarısız bir oluşturma ya da
  Uygula `/run/celikphp/<kimlik>`'i tanımlayıcılarla, hiçbir bağlantı
  izlemeden, `fpm`'i önce root'a verip hesaba kapatarak ve sınırlı olarak
  (toplam 1024 girdi ve 4 düzey klasör) kaldırır; sınır aşılırsa ya da sitenin
  hesabının bir programı klasörü bu sırada değiştirirse silme ya da geri alma devam
  eder, klasör root'un ve hesaba kapalı olarak bırakılır, Agent'ın günlüğü
  adını verir ve sunucunun yeniden başlatılması onu temizler; her root okuyucu bağlanmadan önce yayımlanmış yolu denetler. `/etc/celikpanel-php` açıkça
  `root:root 0711` yapılır ve öyle tutulur. Kurulum bölümü `multi-user.target`
  ve `php<sürüm>-fpm.service` adlarını taşır; sürüm değişikliği etkin bir
  birimi yeniden etkinleştirir, böylece bağlantısı taşınır. php türü ve araç
  adımı `/run/dbus` yolunu gizler. Değişiklik isteği sitenin aboneliğini ve
  alan adını taşır, Ajan hesabı bunlardan kanıtlar, asla yalnız adla değil.
  Uygula önce birimin durumlarını okur, başarısız durumu temizler, sahibin
  dosyasını korur ve bunu söyler, kanıtlayamadığı hizmeti asla durdurmaz,
  yalnız değişiklik olunca yeniden yükler; başarısız bir Uygula yalnız kendi
  yaptığını geri alır ve bıraktığı durumu adlandırır. Acil durum kilidi her
  birim için tek adımdır (`disable --now`, `mask --now`) ve kilit altında
  Uygula reddedilir. Altıncı düzeltme turundan beri (3 Aralık 2026) böyle bir
  birimi etkinleştirebilecek ya da başlatabilecek hiçbir şey bir kilit ya da
  geri açışla aynı anda çalışmaz: Uygula, bir geçiş, yeni bir sitenin
  oluşturulması ve sürümün hizmetlerini yeniden başlatan bir sunucu PHP
  ayarı değişikliği, Ajan'ın acil durum kilidi muteksini baştan sona tutar
  (yönetilen yapılandırmaların kilidinden önce alınır; her yerde tek sıra);
  sürümün ortak hizmeti maskeliyken Uygula, o sürüme geçiş ve o sürümde yeni
  bir site bu muteks altında, hiçbir şey yazılmadan reddedilir; geçişin süre
  sınırı bu beklemeden sonra başlar. Ret, yalnız Panel o sürümün bir kilidini
  tutarken güvenlik için geri çekilmiş bir sürüm diye adlandırılır; sunucu
  sahibinin kendisinin maskelediği ortak hizmet bu sunucuda kapalı bir sürüm
  diye adlandırılır (yöneticiler için Ajan'ın satırıyla). Kilidin yanıtı
  değiştirdiği her birimi hemen önceki durumuyla adlandırır; Panel, saklı
  önceki durum kaydında olmayan her birini (Panel birimleri okuduktan sonra
  bir geçişin sürüme taşıdığı bir hizmet) adım bitmeden ekler, böylece geri
  açış onu da geri koyar; kaydın hâlâ içermediği bir hizmet durmuş bırakılır
  ve satırı onu, sitenin PHP sürümünün yanındaki Uygula'yı çıkış yolu olarak
  göstererek ayrıca adlandırır; asla başlatıldı demez. Böyle bir birimin her
  devre dışı bırakılmasından önce (kilit, başarısız bir Uygula'nın geri
  alınması, başarısız bir taşımanın geri konması) sunucu sahibinin ona elle
  kurduğu bağlantılar (`add-wants`/`add-requires`: `/etc/systemd/system`
  içinde, birimin kurulum klasörlerinden biri olmayan gerçek bir `.wants` ya
  da `.requires` klasöründe birimin dosyasına giden bağlantı) kaydedilir
  (systemd'nin kendi `\xNN` kaçış dizilerini taşıyan bir klasör adı sayılır;
  adı bir birim adı olarak okunmayan ama böyle bir bağlantı tutan klasör
  kaydedilmez, cevapta ve günlükte adlandırılır); her etkinleştirmeden
  sonra (geri açış, Uygula, bir geçiş ya da taşıma) kayıtlı her eksik
  bağlantı yeniden kurulur; `systemctl disable` boşalttığı klasörü
  kaldırdıysa klasörüyle birlikte (doğrudan `/etc/systemd/system` içinde
  tek bir `0755` klasör; orada gerçek klasör olmayan bir yol asla
  kullanılmaz); kayıt her bağlantı geri gelince silinir; geri kurulamayan
  bağlantı komutuyla adlandırılır ve kaydı bir sonraki etkinleştirme için
  korunur (4 Aralık 2026'dan beri). Sunucu olayları aynı anda sekiz hizmeti yeniden yükler.
  Silme önce siteyi araç adımlarına kapatır (çalışan adım öldürülür ve
  temizlenir); bir işlemin çalıştırıcısı bir kez seçilir ve hizmet dosyaları
  gitmiş bir adım reddedilir. Bir araç adımı yalnız systemd'nin kendi başlatma
  işi satırıyla "başlamadı" sayılır (`Type=exec`), bellek sonu birimin kendi
  sonucuyla; adım dosyalarının klasörleri kullanılmadan önce denetlenir
  (root'un, başkası yazamaz, bağlantı değil); veritabanı kullanıcısı ve
  yöneticinin e-postası standart girişten geçer. Bir dosyayı yükleyen MariaDB
  istemcisi `--sandbox` yanında `--local-infile=0` ile çalışır.
- **Yapmadığı.** Çöken bir sürüm değişikliğinde birimin programını kayıtla ve
  çalışan ana süreçle karşılaştırmaz (yalnız aralıklar ve geri dönüş yolu
  yazılıdır); bir araç adımının ek gruplarını bırakmaz (systemd yapamaz;
  sahibin elle eklediği grup geçer); Node.js/Python türleri sistem veri yolunu
  korur; WordPress işleminin silmeye karşı Panel kapısı yoktur (Ajan'ın silmesi
  adımını durdurur); görev sınırı hâlâ dilimin sayacından okunur.
- **Şema / sürüm geçişi.** Yok; ayar satırı yok. Taşıma alanları eklemelidir:
  `SitePoolRequest.SubscriptionID`, `.DomainID` (yeni biçimdeki bir site için
  bunları göndermeyen Ajan isteği `per_site_php_identity` ve sözleriyle
  reddedilir, asla adla alınmaz), `SitePHPServiceState.SocketUnsafe`,
  `.OwnerFiles`, `.ListensEarlier` (bu dalın daha önceki bir derlemesinin
  yazdığı yapılandırma; Uygula onu yeniden yazar ve bir kez yeniden
  başlatır), `per_site_php_kept`, `per_site_php_limits_unconfirmed`,
  `per_site_php_version_locked` nedenleri, başarı cevabının `own_service`
  alanı, `SitePHPServiceState.LimitsUnconfirmed` ve `SiteFileResult.LimitsWhy`
  (koruma kanıtının doğrulayamadığı; yalnız yöneticiler okur),
  `SetEmergencyUnitLockResponse.OwnerLinks` (`owner_links`: kilidin
  kaydedemediği ya da geri açışın geri kuramadığı bir sahip bağlantısı,
  sahibin komutuyla; daha önceki bir Panel onu yok sayar),
  `SetEmergencyUnitLockResponse.ChangedFrom` (`changed_from`, altıncı
  düzeltme turu: kilidin değiştirdiği her birim, kilidin muteksi altında
  hemen önce okunan durumuyla; daha önceki bir Ajan göndermez, daha önceki
  bir Panel yok sayar) ve `SITE_PHP_OWN_SERVICE` retinin `version_off`
  nedeni. Panelin bir birim adımı için saklı önceki durum kaydı
  (`security_emergency_before_images`, şema değişikliği yok) yine asla
  değiştirilmez; altıncı düzeltme turundan beri bir kilitten sonra
  `changed_from` içinde olup kendisinde olmayan birimlerle tamamlanır
  (saklı metne karşı karşılaştır-ve-yaz; saklı bir birim durumunu korur).
  Sabitlenmiş giden posta bekçisi özeti değişti
  (`internal/sitesandbox/egress_r2b_test.go` bekçinin yeni metnini sabitler;
  o metin `celikphp-*` ve `celiktool-*` adlarını ve site yardımcısının
  `egress-add` adımını anar). Yeni kalıcı kanıt,
  yalnız root'un: sahibin bağlantılarının kaydı,
  `/var/lib/celikpanel-agent-private/sandbox/celikphp-<kimlik>.owner-links.json`
  (`0600`, JSON `{"unit": "celikphp-<kimlik>.service", "folders":
  ["<ad>.wants", …]}`, bütün olarak bölünmez bir yeniden adlandırmayla
  yazılır). Yazan: Ajan, yukarıda sayılan her devre dışı bırakmadan önce,
  önceki bir kayıtla birleştirerek (hiç bağlantı bulamayan bir tarama onu
  asla boşaltmaz). Okuyan: Ajan, yukarıda sayılan her etkinleştirmeden
  sonra; adını verdiği her bağlantı geri gelince onu siler (geri kurulamayan
  bir bağlantı onu korur, bir sonraki etkinleştirme yeniden dener); sitenin
  silinmesi de onu siler. Okunamayan kayıt
  korunur ve cevapta ve günlükte adlandırılır, asla "yok" sayılmaz. Daha
  önceki bir derleme (alpha.156 ve öncesi) onu ne okur, ne yazar, ne siler.
- **Kurtarma.** alpha.156'ya dönüşte önce kalanlar: alpha.156 bu hizmetleri
  göstermez, yönetmez (okur, sunar, değiştirilmelerini ve silinmelerini onları
  kaldıran komutlarla reddeder); yalnız yerel dosyalarla başlamaya, yeniden
  başlamaya ve yeniden açılıştan sonra gelmeye devam ederler (alpha.156 iki
  yeni addan hiçbirini yönetmez); alpha.156 kendi posta tablosunu ve bekçisini
  yükledikten sonra yeni biçimdeki çalışan bir sitenin PHP'si bir sonraki
  başlangıcına kadar posta sınırının dışındadır (kendi `ExecStartPre` adımı
  onu geri koyar; `sudo systemctl restart celikphp-<kimlik>` bunu hemen
  yapar); korunan bir dosyanın yanındaki `.celikpanel-pending` ne okunur ne
  silinir; alpha.156'nın böyle bir sitenin PHP ekranları değerlerini okuyamaz
  (`listen =` değeri `fpm` klasörünü adlandırır) ve bunu söyler ya da hiçbirini
  okumaz; başlatabilecekleri her yazma ise, daha önce olduğu gibi, hiçbir şey
  gönderilmeden reddedilir. Sahibin bağlantılarının kaydı kalır ve
  zararsızdır: alpha.156'nın geri açışı bu birimleri ne etkinleştirir ne de
  kaydı okur (yalnız kilidinin durdurduğunun maskesini kaldırır ve onu
  başlatır: `v0.1.0-alpha.156` etiketinde
  `cmd/agent/security_emergency.go:234-239`); bu yüzden bu sürümün aldığı
  bir kilitte kaydedilen bağlantılar alpha.156'nın geri açışından sonra
  eksik kalır; yeniden bu sürüme gelindikten sonra bir sonraki
  etkinleştirme (sitenin PHP sürümünün yanındaki Uygula) onları geri kurar,
  ya da sunucu sahibi `sudo systemctl add-wants|add-requires <hedef>
  celikphp-<kimlik>.service` komutunu çalıştırır. Yeniden bu sürüme gelmek
  korunan hiçbir şeyi değiştirmez.
  Reddedilen soket adımı başarısız bir başlatmadır: neden giderildikten sonra
  `sudo systemctl restart celikphp-<kimlik>`. Başarısız bir Uygula adlandırdığı
  durumu bırakır. Bir kilitten sonra tamamlanan önceki durum kaydı (altıncı
  düzeltme turu), daha önceki bir Panelin okuduğu aynı JSON'dur. Panel onu
  tamamlayamazsa (veritabanı yazmayı reddederse) adım bitmez ve yeniden
  denenir, ama kilidin bir sonraki yanıtı zaten kilitlediği bir birimi artık
  adlandırmaz: geri açış o hizmeti durmuş bırakır ve bunu söyler; sitenin
  PHP sürümünün yanındaki Uygula onu başlatır.
- **Kanıt.** Her biri kendi değişikliği olmadan düştüğü gösterilen bileşen
  testleri: `internal/sandboxbind/php_socket_linux_test.go`, `internal/sitesandbox`
  (`site_helper_test.go`, `php_kind_test.go`, `tool_test.go`,
  `egress_r2b_test.go`), `internal/services` (`site_php_service_test.go`,
  `site_php_config_owner_linux_test.go`), `cmd/agent`
  (`site_php_fix_round_test.go`, `site_php_fix_round2_test.go`,
  `site_tool_close_test.go`, `site_tool_step_test.go`,
  `site_php_events_test.go`, `security_emergency_test.go`,
  `database_owner_load_test.go`), `cmd/panel` (`site_php_fix_round_test.go`,
  `site_php_fix_round2_test.go`). Yayımlanmış soket:
  `internal/sitesandbox/php_publish_proof_test.go`,
  `cmd/agent/site_php_socket_publish_test.go`,
  `cmd/panel/site_php_socket_earlier_test.go` ve `php_socket_linux_test.go`
  içindeki, önceki adımda düştüğü gösterilen incelemecinin dizisi. Sahibin
  bağlantıları, kilit altında geçiş, ek dosyaların yanında neyin başarısız
  olduğu ve soket adımının retleri: `cmd/agent/site_php_fifth_round_test.go`,
  `cmd/panel/site_php_fifth_round_test.go`,
  `cmd/panel/site_php_fourth_round_test.go`,
  `internal/sandboxbind/php_socket_fifth_round_linux_test.go`,
  `web/tests/site-php-fifth-round-r3a.test.mjs`. Bir kilit sürümünü
  tutarken böyle bir hizmeti neyin başlatabileceği, kilidin kaydı ve geri
  açışın sözleri, sahibinin maskelediği bir sürüm ve sahibin kaçış dizili
  bir birime bağlantısı (altıncı düzeltme turu):
  `cmd/agent/site_php_sixth_round_test.go`,
  `cmd/panel/site_php_sixth_round_test.go`,
  `web/tests/site-php-service-r3a.test.mjs`,
  `web/tests/site-php-third-round-r3a.test.mjs`. Hiçbir PHP-FPM, nginx,
  birim ya da `systemd-run` başlatılmadı.
- **Açık.** Yalnız bileşen olarak test edildi, gerçek bir sistemde henüz
  kanıtlanmadı: Debian 13 ve Ubuntu 24.04 üzerindeki denetim (böyle bir
  sitenin hizmetini oluşturmak, değiştirmek, sürümünü değiştirmek,
  kilitlemek, geri açmak ve silmek; soket adımı; sahibin yanına koyduğu
  bağlantılar ve ayarlar; bir kilit alınırken basılan Uygula ya da geçiş;
  böyle bir sitenin araç adımları) henüz yapılmadı; var olan siteler
  taşınmaz. **Hiçbir P0 maddesi kapanmaz.**

### Dal security/c2-dbtools-upstream-key (güvenlik kulvarı A2, dilim C2: veritabanı araçlarının yerel sunucusu yalnız paneli yanıtlar; şema değişmez; anayasa 1, 2 ve 3; ilke 1, 3 ve 6; D-022; D-024; D-025; 1 Aralık 2026)

- **Neden burada.** Ajanın sunucudaki nginx'te sahip olduğu bir dosyayı
  (`/etc/nginx/conf.d/celikpanel-dbtools.conf`) değiştirir, bir Ajan dosyası
  (`/etc/celikpanel/dbtools-upstream.key`), yan kapılar işinin bir alt adımını
  ve panelin kapısının içeri gönderdiğini ekler: barındırılan sitelerle
  sunucunun kendisi arasında bir erişim kapısıdır.
- **Sözleşme.** Ajan anahtarı üretir (32 rastgele bayt, onaltılık; 0640
  root:celikpanel; `cmd/agent/dbtools_upstream_key.go`); bir anahtar yalnız
  kendisi için yazıldığı anahtarlı biçim kadar yaşar: onu denetlemeyen bir
  biçim (önceki bir biçim ya da hiç dosya olmaması) anahtarlı biçime her
  geçtiğinde ve adım nginx anahtarlı biçimi yükledikten sonra önceki bir
  biçimi geri koyduğunda (ve nginx önceki biçimi yeniden yüklediğinde) yeni
  bir anahtar üretilir; yalnız yeniden yazılan anahtarlı bir biçim
  anahtarını korur (ikinci düzeltme turu, 1. madde). Orada olup tam böyle
  olmayan bir anahtar dosyası asla kullanılmaz ve kendiliğinden
  değiştirilmez. Araçların dosyasının anahtarlı biçimi (0600 root) anahtarı
  taşımayan her isteği sunucu düzeyinde, hiçbir konumdan önce (nginx'in
  rewrite aşaması) 403 ile geri çevirir; isteği PHP'ye veren her konum
  `fastcgi_param HTTP_X_CELIKPANEL_TOOLS ""` (nginx o zaman başlığı
  göndermez) ve `HTTPS on` yazar; `client_max_body_size 8m` ve
  `fastcgi_read_timeout 300s` yalnız `nginx -T` sunucu sahibinin araçların
  sunucusunun devraldığı böyle bir değer koymadığını gösterdiğinde yazılır
  (`dbtools_upstream_limits.go`; belirsiz olan her şey konmuş sayılır).
  CelikPanel'in önceki biçimlerini anahtarlı biçime yalnız yan kapılar işi
  (başlangıçtan üç dakika sonra, sunucu sakinken, güncelleme içinde asla) ve
  yöneticinin Tekrar dene düğmesi geçirir (`dbtools_upstream_step.go`): önce
  `nginx -T` (sahibin nedenleriyle bir ret hiçbir şeyi değiştirmez), güncel
  dosya yazılmaz, değilse yazma, `nginx -t`, kesintisiz yeniden yükleme;
  önce yanıt veren araçlar anahtarla yanıt vermelidir; her ret önceki dosyayı
  geri koyar. "Güncel", "yüklenmiş" demektir (üçüncü düzeltme turu, 3.
  madde): araçların sunucusuna Ajanın denetlenen bağlantısıyla bir kez
  anahtarsız sorulur; dosyayı yalnız onun reddi güncel yapar; değilse
  `nginx -t` ve bir kesintisiz yeniden yükleme, soru yeniden sorulur, yine
  geri çevirmeyen bir sunucu "başarısız"dır. Anahtarlı biçim önceki 0644 bir dosyanın üzerine de tam 0600
  ve root'un olarak yayımlanır (yazıcının `ForceMode` seçeneği; geçici
  dosyası ilk baytından itibaren bu kiptedir) ve geri okunur; öyle olmayan
  bir dosya nginx onu okumadan geri konur, geri konan anahtarlı biçim de
  0600 olur (ilk düzeltme turu, 1. madde). CelikPanel'in kendi
  biçimlerinden biri olmayan bir araç dosyası, içinde ne olursa olsun,
  sunucu sahibinindir (üçüncü düzeltme turu, 1. madde): asla yazılmaz, onun
  için anahtar üretilmez ya da ona anahtar konmaz, Ajanın kendi denetimi
  ona yalnız anahtarsız sorar ve tek bir durumu (`owner_config`) ile sunucu
  sahibine tek bir uyarı satırı vardır (bulunan, anlamı, iki yol: onu
  silmek ve CelikPanel kendi biçimini yazsın diye her aracın PHP sürümünü
  yeniden seçmek ya da olduğu gibi bırakmak). CelikPanel yalnız kendi
  yazdığı dosyayı anahtarlar. Kurma, kaldırma ve taşıma dosyanın biçimini korur; eksik bir
  dosya anahtarlı yazılır, anahtar o zaman üretilir (5. madde); iki isteğe
  bağlı satır olmadan, çünkü onları yalnız adım yazar: adımın bir sonraki
  çalışmasıyla gelirler (bir sonraki başlangıç ya da Şu anki sorunlar'da bir
  satırı gösteriliyorsa onun Tekrar dene düğmesi). Bunlar ve
  alt adım aynı anda çalışamaz: hepsi sunucunun tek değişiklik kirası
  altındaki bir hizmet değişikliğinin adımlarıdır. Kapı
  (`cmd/panel/dbtool_upstream_key.go`) `127.0.0.1:8306` adresine yalnız
  oradaki dinleyici root'un olduğunda bağlanır: çekirdeğin soket tablosu
  (`internal/loopbackowner`) her yeni bağlantıdan hemen önce aktarıcının
  bağlantı kurma adımında okunur, hiçbir yanıt saklanmaz (ikinci düzeltme
  turu, 2. madde; havuzdaki bir bağlantı yapıldığında denetlenmiştir ve bir
  TCP bağlantısı öbür ucunu değiştiremez); başka bir hesabın dinleyicisi ya
  da okunamayan bir tablo kapının kendi sayfasını alır. Anahtarı yalnız
  araçların sunucusu bir isteği ret metniyle geri çevirdikten sonra gönderir
  (anahtarı o zaman okur, bellekte tutar, bir sonraki retten sonra yeniden
  okur ve gövdesiz bir isteği bir kez daha gönderir) ve yalnız anahtarlı
  her isteğin yanıtı anahtarlı biçimin işaretini (`X-CelikPanel-Tools-Keyed`)
  taşıdıkça (3. madde); başka her ret kapının kendi sayfasını alır; her
  `X-CelikPanel-*` başlığı iki yönde de kaldırılır. Ajanın kendi denetimi
  önce anahtarsız sorar ve anahtarı yalnız ret metninden sonra gönderir;
  her isteği aynı biçimde denetlenen yeni bir bağlantıyla gider ve hiçbir
  yönlendirmeyi izlemez. Sınırları okuyan kodun kesinlikle okuyamadığı bir
  yapılandırma dökümü (iki kez yazılmış bir ad, okunamayan metin) ya da
  herhangi bir dosyasının metni o dosyanın diskteki içeriği olmayan bir
  döküm değer konmuş sayılır (4. madde; ikinci düzeltme turu, 4. madde).
- **Ne yapar.** Bir sitenin programı, bir PHP sitesi, zamanlanmış bir görev
  ya da başka herhangi bir yerel hesap `127.0.0.1:8306` adresine sorduğunda,
  araçların hiçbir PHP'si çalışmadan 403 alır. Araçlar kapıdan eskisi gibi
  açılır. Tek kesinti, dosyanın her yazılışında bir kesintisiz nginx yeniden
  yüklemesidir (alt adım onu sunucu başına bir kez ve yalnız değişmesi
  gerektiğinde yeniden yazar, güncel bir dosyayı da yalnız nginx onu
  yüklememişse bir kez yeniden yükler; kurma, kaldırma ya da taşıma eskisi gibi bir
  kez yükler); müşterinin ya da sahibin hiçbir şeyi yeniden başlatılmaz;
  PHP-FPM'e dokunulmaz.
- **Ne yapmaz.** root anahtarı okuyabilir; çekirdek bir işçinin belleğini
  okumasına izin verdiğinde nginx'in işçi hesabının bir süreci de (her işçinin
  tuttuğu TLS anahtarlarını okuyabileceği gibi); yan kapılar adımı dağıtımın o
  hesapla çalışan kendi PHP havuzunu hiçbir şey kullanmıyorsa kapatır. Daha
  eski bir açık kalır: araçların PHP-FPM soketleri web sunucusunun hesabınındır
  (kip 0660, `cmd/agent/php_tool_pool.go`); bu yüzden o hesabın bir süreci
  nginx'i aşarak araçların PHP'siyle doğrudan FastCGI konuşabilir. nginx
  durmuşken başka bir hesap 8306'yı dinleyebilir; kapıdan ya da Ajandan
  hiçbir şey almaz (ona hiçbir bağlantı yapılmaz; nginx durduğunda açık
  olan bir bağlantı nginx'indir ve onunla birlikte kapanır; geriye kalan,
  çekirdeğin tablosunun okunduğu an ile bağlanılan an arasıdır). İlk
  düzeltme turundan önce kapı isteklerini oraya iletirdi; ikinciden önce
  nginx durduktan sonraki bir saniyeye kadar. Daha eski bir kalıntı
  kalır: nginx durmuşken sunucudaki başka bir hesap araçların yerel
  portunu alabilir ve nginx o program durdurulana kadar başlayamaz
  (panelin dinleyici sayfası ve Ajanın denetimi portu adlandırır).
  Anahtarlı biçim geri alındığında, kapının önceki biçimin ilk yanıtı
  gelmeden gönderdiği istekler (çoğunlukla bir tane) anahtarı o biçimin
  PHP'sine götürür: adımın geri koymasından sonra o anahtar değiştirilmiştir;
  sahibin kendi değiştirmesinden sonra ise artık hiçbir şeyin denetlemediği
  anahtar dosyasının anahtarıdır, ta ki bir sonraki anahtarlama yenisini
  üretene kadar. Sunucu sahibinin kendi eliyle doğan bir kalıntı: kapı ret
  metnine anahtarla karşılık verir, bu yüzden CelikPanel'in ret metnini
  kendi araç dosyasına yazan bir sahibe kapı anahtarı gönderir; CelikPanel o
  dosyanın anahtarla ne yaptığını denetlemez. Aracın kendi penceresindeki bir istek, C1'de olduğu gibi,
  kişinin geçerli oturumlarıyla kapıdan geçer. Web postasının yerel soketi
  değişmez.
- **Şema / sürüm geçişi.** Panelin veritabanında yok. Sunucuda: anahtar
  dosyası (yeni) ve araçların dosyasının anahtarlı biçimi; ikisini de bir
  güncelleme yazmaz.
- **Kurtarma.** Alt adımdan önce geri dönen bir güncelleme ondan hiçbir şey
  bırakmaz. Ondan sonra önceki sürüm anahtarlı dosyayı CelikPanel dışında
  değiştirilmiş okur: kapısı anahtar göndermez (araçlar 403 verir), Ajanı
  araçların kurulmasını, kaldırılmasını ve taşınmasını kendi sözleriyle
  reddeder ve her başlangıçta, kendisine yanıt vermeyen araçları denerken
  kendi hesabında çalışan her araç için nginx'i bir kez kesintisiz yeniden
  yükler. Tek eylem: `/etc/nginx/conf.d/celikpanel-dbtools.conf` silinir,
  sonra aracın PHP sürümü Yönet penceresinde yeniden seçilir (önceki sürüm
  kendi biçimini yazar). Geride kalan anahtar dosyası zararsızdır; bu sürüm
  bir sonraki başlangıcında o biçimi yeni bir anahtarla yeniden anahtarlar. CelikPanel'i
  kaldırmak CelikPanel'den hiçbir şeye ihtiyaç duymayan bir dosya bırakır:
  nginx başlar ve yerel adreste 403 verir.
- **Kanıt.** `cmd/agent/dbtools_upstream_key_test.go`,
  `dbtools_upstream_limits_test.go`, `dbtools_upstream_step_test.go`,
  `dbtools_upstream_orders_test.go`, `dbtools_upstream_mode_linux_test.go`
  (geçici bir klasörde gerçek yazıcı);
  `internal/secureconfigwriter/writer_linux_test.go`,
  `internal/loopbackowner/loopbackowner_test.go`;
  `cmd/panel/dbtool_upstream_key_test.go`,
  `dbtool_upstream_listener_test.go`, `dbtool_server_side_doors_test.go`;
  `web/tests/side-doors-problems.test.mjs`; laboratuvar adımları çekme
  isteğinde.
- **Açık.** Laboratuvar çalıştırılmadı; gerçek bir nginx başlatılmadı ya da
  yeniden yüklenmedi. **Hiçbir P0 işi kapanmadı.**

### Dal sandbox/mail-rule-outside-submission (sitelerin giden posta kuralı: 25 numaralı port her yerde reddedilir, bu sunucunun kendi 465 ve 587'si önceki gibi, başka sunuculardaki 465 ve 587'ye izin verilir; şema değişmez; anayasa 1 ve 2; ilke 1, 3 ve 4; D-022; D-024; D-025; 2 Aralık 2026)

- **İlke.** SMTP engelinin kümesindeki her üye için (bir sitenin programları
  ve görevleri), IPv4 ve IPv6'da: 25 numaralı port her adrese reddedilir; bu
  sunucunun kendi 465 ve 587'si (`lo` üzerinden çıkan trafik), dosyada
  gönderim ayrığı yoksa reddedilir; Ajan bu ayrığı yalnız o portlar
  CelikPanel'in kendi, değişmemiş gönderim hizmetleriyken yazar (koşul ve
  denetim değişmedi); başka her sunucudaki 465 ve 587'ye izin verilir (sahibin
  2 Aralık 2026 kararı). Kural dışarıdaki hiçbir adresi anmaz. Tablonun adı,
  kümesi, sayacı (her reddi sayar), giriş zinciri, küme üyelerini koruyan
  tek seferlik yeniden yükleme ve bir birimin başlarken kapalı kalması
  değişmedi; güvenlik duvarının kendi tablosuna dokunulmaz.
- **Şema / sürüm geçişi.** Veritabanında yok, ayar satırı yok: geçiş
  sunucudaki `/usr/lib/celikpanel-sandbox/egress.nft` dosyasının metnidir.
  Ajan, CelikPanel'in değişmemiş önceki metnini engeli bir sonraki yazışında
  (panelin açılıştaki yan kapılar adımı, posta gönderim adımı ya da yazdığı
  ilk program, görev ya da site taşıma) değiştirir ve bir kez yükler;
  güncellemenin kendisi bundan hiçbir şey yazmaz ve hiçbir sitenin birimi
  yeniden başlatılmaz (yalnız `daemon-reload` ve koruyucu zamanlayıcının
  `enable --now` adımı). Sunucu sahibinin değiştirdiği dosya korunur ve
  kararı o verir; CelikPanel'in metni yanında bekler (kural değişmedi,
  D-022).
- **Kurtarma.** Koruyucu (tabloyu okuması alpha.150'den beri değişmedi; aynı
  sürüme katılan sitenin kendi PHP hizmeti yalnız birim listesini
  değiştirir) yeni ve önceki
  metinleri var sayar, bu yüzden 30 saniyede bir boşuna yüklemez ve
  `nft flush ruleset` sonrasında diskteki dosyayı yükler. Başarısız bir
  güncelleme bu sürümün Ajanı başlamadan geri döner ve önceki dosyayı bulur.
  Önceki sürüm tamamlanmış bir güncellemeden sonra yine de geri getirilirse
  ilk böyle adımında kendi dosyasını yazar; o zamana kadar yeni kural yüklü
  kalır, koruyucusu onu var sayar ve yardımcısı her birim başlarken diskteki
  dosyayı yükler. Kimsenin bir şey yapması gerekmez ve her birim başlar.
- **Kanıt.** `internal/sitesandbox/egress_outside_submission_test.go` (iki
  metin birebir sabitlenir; port, hedef ve ayrık üzerinden karar tablosu
  işlenmiş kuralların sırasından çıkarılır);
  `internal/sitesandbox/egress_going_back_test.go` (bu sürümün ve
  alpha.155'in, alpha.156'nınkiyle bayt bayt aynı olan koruyucusu iki yeni
  metni ve iki önceki metni tanır,
  boşaltılmış zinciri yeniden yükler); `cmd/agent/sandbox_egress_update_test.go` (güncellenmiş
  sunucunun açılış adımı önceki dosyayı değiştirir, bir kez yükler, hiçbir
  birimi yeniden başlatmaz, ikinci kez hiçbir şey yüklemez, sahibin dosyasını
  korur). Her test kendi parçası çıkarılınca başarısız olur (çekme isteğinde
  listelenir). İki metnin `nft -c` denetimi nft 1.1.3 üzerinde atılacak bir
  ad alanında, cgroup eşleşmesi değiştirilerek (o konuk onu çözemiyor;
  önceki sürümün kanıtlanmış metni de orada aynı biçimde başarısız olur);
  CI'daki yapılandırma matrisi iki metni desteklenen sistemlerde denetler.
- **Açık.** Henüz laboratuvar çalışması yok: bir görevin ve bir programın
  dışarıdaki 587'ye ulaşması, 25'te her yerde ve ayrık yokken yerel
  465/587'de reddedilmesi; güncellemeden sonra birim yeniden başlatılmadan
  tablo; koruyucunun onardığı `nft flush ruleset`; yeniden başlatma. Bu
  sunucunun 465 ve 587'sinde parola tahminini CelikPanel hâlâ sınırlamıyor
  (R4). **Hiçbir P0 maddesi kapanmaz.**

### Dal security/pg-peer-name-collision (güvenlik dilimi R4a: bir sitenin hesabı ile bir PostgreSQL kullanıcısı aynı adı taşımaz; şema değişmez; anayasa 1 ve 3; ilke 1, 3 ve 6; D-022; D-024; D-025; 3 Aralık 2026)

- **Neden burada.** Barındırılan sitelerle sunucunun veritabanları arasına
  bir erişim kapısı (yeni siteler ve yeni PostgreSQL kullanıcıları adlarına
  göre reddedilir), Ajanın her PostgreSQL kümesinin rollerini okuması ve bir
  Şu anki sorunlar satırı ekler.
- **Sözleşme.** PostgreSQL'in yerel soket bağlantılarındaki `peer` kuralı
  (`pg_createcluster`'ın varsayılanı) X adlı bir sistem hesabının X rolü
  olarak parolasız girmesine izin verir; CelikPanel `pg_hba.conf` dosyasını
  değiştirmez (sahibin dosyası, D-022). Onun yerine, hiçbir şey yazılmadan:
  hesabı CelikPanel'in bu sunucuda kaydettiği bir PostgreSQL kullanıcısının
  ya da buradaki herhangi bir kümenin bir rolünün adı olan yeni site
  (`Agent.PostgreSQLRoleNamesV1`, salt okunur: çalışan küme sahibi olarak
  sorulur, durmuş küme `global/1260` dosyasından okunur) panel tarafından
  (tek ad kuralı: `HOSTNAME_NOT_AVAILABLE`, yönetici için `database_role`
  nedeni, diğerleri için genel yanıt) ve yeniden Ajanın `CreateSite`
  işlemince (`site_account_database_role`) reddedilir; okunamayan roller
  siteyi bu nedenle reddeder (`database_roles_unread`, "Yeniden deneyin"),
  PostgreSQL olmayan bir sunucuda rol yoktur. Adı bir sistem hesabının ya da
  bir site hesabının adı olan, bu sunucudaki yeni bir PostgreSQL kullanıcısı
  panel (`DATABASE_USER_NAME_RESERVED`) ve Ajan (`name_reserved`) tarafından
  reddedilir. Ajanın denetimleri hesap ya da rol oluşana kadar tek bir
  kilidi paylaşır; panelin kendisinin yaptığı hesap düzeyi kullanıcılar için
  panel kendi sürecinde o anda oluşturulan adların bir listesini tutar: bir
  site hesabı ve böyle bir kullanıcı adını denetimden önce listeye koyar ve
  oluşturma bitince çıkarır; öbür tarafın tuttuğu bir ad "biraz sonra
  yeniden deneyin" ile reddedilir (`HOSTNAME_NOT_AVAILABLE`,
  `database_name_busy` nedeni; `DATABASE_USER_NAME_BUSY`); yeni bir site
  adını listeye ancak çağıranın erişim denetiminden sonra koyar.
  CelikPanel'in kendi PostgreSQL hesabının adı (`celikpanel_admin`,
  `transport.PostgreSQLRoleNameKept` listesinden; CelikPanel'in
  PostgreSQL'de yaptığı, bir site hesabının eşit olabileceği tek sabit rol
  adı) PostgreSQL kurulu olsun ya da olmasın, sunucunun hesapları ve
  PostgreSQL'in rolleri okunmadan ve hiçbir şey oluşturulmadan önce bir
  site için panel (`account_kept`) ve Ajan (`site_account_name_kept`)
  tarafından reddedilir. Bir sistem hesabı bu adı taşırken Ajan o hesabı oluşturmaz ve
  ona yeni parola vermez: hiçbir şey göndermeden önce adı aynı kilit altında
  arar ve `NameIsSystemAccount` yanıtını verir; panel yöneticiye sitenin alan
  adıyla `DATABASE_ADMIN_ACCOUNT_NAME_TAKEN` yanıtını verir ve PostgreSQL
  hesap kartı da aynısını söyler. Panelin
  başlangıcında ve her saat çalışan salt okunur bir denetim, hesabı giriş
  yapabilen bir PostgreSQL rolünün adı olan her site için bir satır gösterir
  (`postgresql_role_account`); o adın her kaydı sitenin kendi aboneliğine
  aitse göstermez: başka bir aboneliğin kullanıcısı (kritik), CelikPanel'in
  kendi veritabanı hesabı (kritik) ya da CelikPanel'in kaydı olmayan bir rol
  (uyarı; uyarı denetimine verilmez). Denetim bir kümedeki rolü değil adı
  yargılar; bağlantısı başka bir aboneliğin kullanıcısı için Veritabanları'nı,
  diğerlerinde Alan adları'nı açar. Denetimin sonucu bellekte tutulur;
  Ajana en çok 20.000 adlık parçalarla sorar ve harf, rakam ve alt çizgiden
  oluşmayan adları dışarıda bırakır. Okuma, içine hiçbir ad konmayan tek bir
  sabit `SELECT` gönderir ve durmuş bir kümenin rol dosyasını salt okunur
  açar; 16 MiB'tan büyük, tam sayfa olmayan, eksik okunan ya da okunurken
  büyüyen bir rol dosyası o kümeyi "okunamadı" yapar, asla daha kısa bir
  liste vermez.
- **Ne yapar.** Var olan siteler, kullanıcılar ve dosyalar için hiçbir şey
  değişmez; site eklemek Ajana bir kez daha sorar (45 saniyeyle sınırlı;
  süre dolarsa site bir nedenle ve "Yeniden deneyin" ile reddedilir).
- **Ne yapmaz.** Var olan hiçbir hesap ya da rol yeniden adlandırılmaz ya da
  kaldırılmaz, `pg_hba.conf` dosyasına dokunulmaz; hiçbir yanıt kimseye
  bir uygulamanın hâlâ girdiği bir veritabanı kullanıcısını kaldırmasını
  söylemez.
  `pg_ident.conf` eşlemeleri okunmaz. Yalnız `/etc/passwd` içindeki
  hesaplar karşılaştırılır (LDAP, sssd ve systemd'nin kendi kullanıcıları
  karşılaştırılmaz). Temiz kapanmadan durmuş bir kümenin yalnız önceden
  yazma günlüğünde bulunan bir rolü, o küme yeniden çalışana kadar görülmez.
  Bir müşteri, tahmin ettiği bir adın kullanımda olduğunu bir retten
  anlayabilir; hesap adları da zaten böyle yanıt veriyordu; o anda
  oluşturulan bir adı alınmış bir addan da ayırabilir. Panelin bu sunucunun
  bir PostgreSQL'ine yaptığı kendi çağrılarının süre sınırı yoktur: takılan
  bir motor, hesap düzeyi bir kullanıcının adını takıldığı sürece listede
  tutar. Rol tablosu yeniden yazılmış (`VACUUM FULL pg_authid`) durmuş bir
  küme okunamadı sayılır. Elle sunucunun
  kendi adresiyle kaydedilmiş yerel bir PostgreSQL, panelin hesap düzeyi
  kullanıcı denetiminde başka bir sunucu sayılır (Ajan böyle bir siteyi yine
  reddeder, denetim çifti listeler). Ajan bir siteyi hâlâ oluştururken panel
  Ajanı beklemeyi bırakırsa panelin listesi adı çoktan bırakmıştır. Bir
  veritabanını başka bir kümeye taşımak var olan rollerini orada yeniden
  yapar (yeni ad yoktur); yalnız, eksik rollerden biri bu sunucudaki
  herhangi bir sistem hesabıyla aynı adı taşıyorsa taşıma reddedilir
  (`ROLE_NAME_IS_ACCOUNT`; aynı kilit altında, rol tanımları okunmadan
  önce aranır; hesaplar okunamazsa da reddedilir,
  `ROLE_ACCOUNTS_UNREADABLE`): hiçbir şey oluşturulmaz ya da kopyalanmaz,
  kaynak değişmez ve yönetici çifti çözüp veritabanını yeniden taşır.
- **Şema / sürüm geçişi.** Yok: tablo, sütun ya da ayar eklenmez. Var olan
  uyarılar tablosu (`monitoring_alerts`), kritik bir satır uyarı
  gecikmesinden uzun sürünce yeni `postgresql_role_account` türünde satırlar
  alır; uyarı e-postası açık olsun ya da olmasın.
- **Kurtarma.** Bir sistem hesabı CelikPanel'in kendi PostgreSQL hesabının
  adını taşırken o hesap oluşturulmaz ya da değiştirilmez: barındırılan
  veritabanları ve siteler çalışmayı sürdürür, yalnız panelin o PostgreSQL'i
  yönetmesi (panelden veritabanı ve kullanıcı eklemek) bekler. Yönetici
  nedeni, siteyi ve yapılacak işi PostgreSQL hesap kartında ve düğmeye
  basınca okur; site gidince (yedek, kaldırma, başka bir adla yeniden
  ekleme) "CelikPanel'in hesabını aç"a basmak hesabı oluşturur. Hiçbir şey
  kendiliğinden yeniden sormaz: otomatik bulma hesabı yalnız yeni yaptığı
  bir kayıtta bir kez açar ve nedeni günlüğe yazar; onu yeniden deneyen bir
  döngü yoktur. Önceki bir sürüme dönüş: retler ve satır durur, hesabı
  `celikpanel_admin` olan bir site yeniden kabul edilir ve böyle bir sistem
  hesabı varken hesap yeniden oluşturulur. alpha.157 sürümü bu uyarı türünü
  tanımaz (`v0.1.0-alpha.157` etiketinde denetlendi,
  `cmd/panel/monitoring_alerts.go:243-275`): bekleyen bir satır ilk
  dakikasında silinir, açık bir satır on dakika sonra bitti olarak
  işaretlenir ve biten satırlar 30 günlük temizlik
  (`cmd/panel/metrics.go:362`) onları silene kadar tabloda kalır. alpha.157
  onları göstermez: `decodeAlerts`
  (`web/src/components/MonitoringDetail.tsx:78-79`) türünü tanımadığı her
  uyarıyı dışarıda bırakır ve görülmemiş sayısı bu süzülmüş listeden alınır
  (`:88`). Böyle bir satırın henüz gönderilmemiş e-postası genel sözlerle
  gider (`monitoring_alerts.go:896-897`). Başka hiçbir şey değişmez.
  CelikPanel'i kaldırmak PostgreSQL'i olduğu gibi bırakır.
- **Kanıt.** `cmd/panel/pg_peer_names_test.go` (ürünün kendi adlarından
  kurulan çakışma, her ret ve sözleri, okunamayan roller, Ajanın reddi,
  müşteri kendisine ait olmayan hiçbir şey okumaz);
  `cmd/panel/pg_peer_register_test.go` (oluşturulan adlar listesi: önce
  site (ad denetiminde ve Ajanda bekletilerek) ve önce kullanıcı, içe
  aktarma, her dönüşte bırakma, erişim denetiminden sonra tutma);
  `cmd/panel/pg_peer_kept_name_test.go` (CelikPanel'in kendi hesabının adı
  PostgreSQL olmadan reddedilir, müşterinin yanıtı sıradan bir retle bayt
  bayt aynıdır, Ajanın reddi, hesap açmanın düğmede, kartta ve otomatik
  bulmada reddi, bir kez sorulur);
  `cmd/agent/pg_kept_name_test.go` (CreateSite bu adı hiçbir şey okunmadan
  reddeder; bir sistem hesabı bu adı taşırken hesap açma hiçbir şey
  göndermez);
  `cmd/agent/pg_move_names_test.go` (sistem hesabı adında bir rol
  oluşturacak taşıma hedefe hiçbir şey göndermez ve hiçbir şey kopyalamaz;
  okunamayan hesaplar onu reddeder; hedefte olan bir rol ilgilendirmez;
  kilit her dönüşte bırakılır);
  `cmd/panel/pg_peer_audit_test.go` (üç tür, uyarı denetiminin satırları,
  parçalarla sorma ve sorulamayan adları dışarıda bırakma);
  `cmd/agent/pg_role_names_test.go` (her küme okunur, durmuş kümeler
  dosyalarından, sınırı aşan ya da tam sayfa olmayan rol dosyası okunamadı
  sayılır, PostgreSQL yok, okunamayan kümeler, CreateSite ve iki veritabanı
  kullanıcısı yolu hiçbir komuttan önce reddeder ve kodun söz dizimi
  üzerinde `TestPGRoleNamesRunsOnlyItsOneConstantStatement`);
  `web/tests/pg-peer-names.test.mjs`; laboratuvar adımları çekme isteğinde.
- **Açık.** Laboratuvar çalıştırılmadı; gerçek bir PostgreSQL'e
  bağlanılmadı. **Hiçbir P0 işi kapanmadı.**

### Dal security/pg-move-closed (bir PostgreSQL veritabanının başka bir kümeye kopyalanması kapatıldı; önceden yapılmış bir taşıma satır sayılmadan bitirilir; şema değişmez; anayasa 1; ilke 1 ve 4; D-022; D-024; D-025; 5 Aralık 2026, aday alpha.158)

- **Neden burada.** Bir erişim kapısını (başka bir kümeye kopya reddedilir)
  ve önceden yapılmış bir taşımanın kurtarma yolunu (geçişinden ve kaynağı
  kaldırılmadan önceki denetimleri) değiştirir: anayasa 1 (ayrıcalıklı
  Agent müşteri içeriğini root ya da motor yöneticisi yetkileriyle asla
  çalıştırmaz) ve ilke 1 (sahip yetkisini korur: veritabanını sunucuda
  PostgreSQL'in kendi araçlarıyla sahip taşır) ile ilke 4 (ret, hiçbir şey
  okunmadan ya da yazılmadan önce verilir).
- **Kusur.** Kopya, veritabanını PostgreSQL yöneticisinin yetkileriyle
  okuyup yüklüyordu. Veritabanının kendi kullanıcısı olarak yükleyen bir
  yeniden yapım daha çok tasarım ister; o zamana dek kopya kapalıdır.
- **Sözleşme.** Panelin `POST /api/v1/service/postgresql/moves` uç noktası
  (oturumlar ve API jetonları) isteğin biçimi denetlendikten sonra, bir
  hizmet değişikliği başlamadan ve Agent'a sorulmadan 409
  `PG_COPY_CLOSED` döndürür ve reddedilen isteği denetim kaydına yazar
  (veritabanı ve kümelerin portları). Agent'ın `CopyPostgreSQLDatabaseV1`
  çağrısı biçim denetiminden sonra, hiçbir hizmet değişikliği adımı, sorgu
  ya da istemci aracı olmadan `COPY_CLOSED` döndürür. Kopyayı yapan işlev
  ağaçta kalır, hiçbir üretim kodundan çağrılmaz (bir test kaynakları
  okur). PostgreSQL sayfası kopya sunmaz; tek bir satır nedenini ve kimin
  ne yapacağını söyler. Geçişten ve kaynak kaldırılmadan önceki denetimler
  (`PostgreSQLSourceCheckV1`, beklenen kaynakla
  `DropPostgreSQLDatabaseV1`) veritabanına yalnız yazma sayaçlarını ve
  sıradan tablolarının yalnız katalogdan okunan listesini gönderir: tablo
  sayısı kanıttakiyle aynı olmalı ve kanıtın tuttuğu her tablo hâlâ var
  olmalıdır; satırlar yeniden sayılmaz. Hizmet değişikliği türü
  `pg_database_copy` ve adım adı bilinir kalır; önceki işlerin kayıtları
  okunur.
- **Kurtarma davranışı.** Önceki bir sürümün yaptığı taşıma önceki gibi
  geçirilir, geri geçirilir, kaynağı ya da kopyası kaldırılır. Kaynağının
  değişmediği kanıtlanamazsa (kopyadan sonra yazılmış, giden ya da eklenen
  bir tablo, sıfırlanmış istatistikler, yazma sayaçları olmayan bir kanıt,
  üç sayacı da sıfır olan saklı bir işaret: PostgreSQL temiz olmayan bir
  duruştan sonra istatistiklerini atar) hiçbir şey geçirilmez ya da
  kaldırılmaz ve sözler soran adımın devam yolunu söyler. Geçişten önce
  (kayıt hâlâ kaynağı kullanır): kopyayı kaldırın, sonra sunucunun
  yöneticisi veritabanını sunucuda, diğer kümede kullanıcısını ve
  veritabanını oluşturup o kullanıcı olarak yükleyerek taşıyabilir. Kaynak
  kaldırılmadan önce (kopya zaten kullanımda olabilir, geçişten sonra
  CelikPanel'in kaydı onu kullanır, ve o andan beri yazılanları içerebilir):
  ikisi de kaldırılmaz; yönetici ikisini sunucuda karşılaştırır, yalnız
  kaynakta olanları aktarır ve veritabanını orada kaldırır, kümesini Kaynağı
  kaldır bunu kaydedene kadar çalışır tutar, ardından Kaynağı kaldır bunu
  kaydeder (Agent kopyanın var olduğunu ve kaynağın gittiğini tam olarak
  denetler ve kopya dururken zaten gitmiş bir kaynak için herhangi bir
  denetimden önce Dropped yanıtı verir; yazma sayaçları olmayan bir kanıt
  için panel Agent'a boş bir beklenti, sıfırlardan oluşan bir yazma işareti
  gönderir, Agent bunu asla kanıt saymaz, bu yüzden hâlâ var olan bir
  kaynak asla kaldırılmaz ve panel bir kaynağın gittiğine küme listesinden
  asla kendisi karar vermez). CelikPanel
  bir veritabanını kaydının gösterdiği kümede yönetir; elle oluşturulan
  sunucuda yönetilir. Kopyanın kaldırılması değişmedi. Bu değişiklik hiçbir veritabanını kaynaksız bırakmaz. Panel
  olmadan hiçbir şey değişmez: kümeler, veritabanları ve önceki bir kopya
  olduğu gibi kalır.
- **Şema / sürüm geçişi.** Yok: tablo, sütun ya da ayar yok; iki ekleyici
  ret kodu (`transport.PostgreSQLCopyClosedCode`,
  `PostgreSQLCopyClosedPanelCode`). Bu Agent ile eski bir panel
  `COPY_CLOSED` yanıtını başarısız bir kopya olarak alır (hiçbir şey
  kaydedilmez). alpha.157'ye geri dönmek kopyayı yeniden, yeniden
  yöneticinin yetkileriyle sunar ve denetimler satırları yeniden yönetici
  olarak sayar.
- **Kanıt.** `cmd/agent/pg_move_closed_test.go` (çağrı reddeder ve sunucu
  ne sorgu, ne akış, ne istemci aracı, ne adım, ne de çalışma klasörünü
  görür; `copyPGDatabase` üretim kodunda, çağrı ya da değer olarak, yalnız
  kendi tanımında geçer, yalnız kapalı kopyanın kullandığı parçalar
  (oluşturduğu roller, saydığı satırlar) yalnız kendi tanımlarında ve
  kapalı kopyanın içinde geçer; `"pg_restore"` ve `"pg_dumpall"` yalnız kapalı
  kopyanın içinde geçer; tablo listesi sayımların katalog koşulunu korur;
  kaynak denetimi ve kaynağın kaldırılması veritabanına tam olarak izin
  verilen iki ifadeyi gönderir, hiçbirinde `count(` ya da `query_to_xml`
  yoktur, her durum bugünkü kodları korur ve kendi adımının devam yolunu
  söyler; sıfırlardan oluşan saklı bir işaret iki adımda da hiçbir şey
  okunmadan reddedilir; sunucuda zaten kaldırılmış bir kaynak kaldırma
  tarafından kaydedilir; boş bir beklenti var olan bir kaynağı asla
  kaldırmaz ve kümelerin durumuna göre Dropped, `COPY_MISSING` ya da
  `CLUSTER_DOWN` yanıtı verir); `service_mutation_step_policy_test.go` (kapalı
  çağrı adım almaz); `pg_move_test.go` (kapalı kopyanın kendi testleri
  işleve karşı çalışmaya devam eder);
  `cmd/panel/postgresql_clusters_handlers_test.go` (bir oturum ve bir jeton
  için değişiklikten ve Agent'tan önce ret; cümleler Agent'ınkilerle aynı;
  `pgCopyToCluster` yalnız kendi tanımında geçer; yerleştirilmiş önceki bir
  taşıma geçirilir ve kaynağı kaldırılır; yazma sayaçları olmayan bir
  kanıtın kaynağını kaldırmak Agent'a boş bir beklentiyle sorar, retini
  kaynağın kendi devam yoluyla iletir ve kaldırmayı yalnız Agent'ın Dropped
  yanıtında kaydeder, küme listesi kaynağı göstermeyecek olsa da); web
  `pg-clusters-alpha108.test.mjs` (ayrıca: geçirilmiş durumda reddedilen bir
  kaynak kaldırma iki dilde de kendi sözlerini gösterir),
  `pg-leftovers-alpha130.test.mjs`,
  `dialog-shape-contract.test.mjs`.
- **Açık.** Kopya yeniden açılmadan önce yeniden yapılır. Denetimler artık
  satır saymaz. Geçişten ya da kaldırmadan önce şunları görmezler: yazma
  sayaçlarının saymadığı bir değişiklik (bir `TRUNCATE`); PostgreSQL'in iki
  yazma arasında temiz olmayan bir duruşu; büyük nesneler; yerinde yeniden
  yazılan bir tablo; yalnız yapı değişiklikleri; dizi değerleri. Yönetici
  kaynağı kaldırmadan önce ona hiçbir şeyin yazmadığından emin olur. Bir sistem
  hesabıyla aynı adı taşıyan veritabanı kullanıcısı yüzünden bir taşımanın
  reddi (yukarıdaki kayıt) artık yaşanmaz. alpha.141 kaydının bir
  veritabanını başka bir kümeye taşımak konusunda açık bıraktığı satır açık
  kalır. Laboratuvar çalıştırılmadı; gerçek bir PostgreSQL'e bağlanılmadı.
  **Hiçbir P0 işi kapanmadı.**

### Dal sandbox/r4a-reach-table (bir sitenin kendi sunucusunda ulaşabildikleri, site hesabının uid'ine göre tek bir yerel nftables tablosu; şema değişmez; anayasa 1 ve 3; ilke 1, 2 ve 3; D-022; D-024; D-025; D-031; 2 Aralık 2026, düzeltildi 3 Aralık 2026)

- **Neden burada.** CelikPanel'in sunucuda sahip olduğu yerel bir hizmet
  (bir tablo, dosyası, sahibin dosyası, bir açılış birimi ve tablonun
  kendi koruyucu hizmeti ve zamanlayıcısı) ve barındırılan programlar için
  erişim kapıları ekler: bir sitenin programı kendi portunun kaydı
  yazılmadan başlatılmaz (birim yazılırken ve panel üzerinden her başlatma
  ya da yeniden başlatmada), bir PostgreSQL kümesi de portu sitelere
  açılmadan oluşturulmaz ya da taşınmaz.
- **Sözleşme.** `/usr/lib/celikpanel-sandbox/reach.nft` (0600) D-031
  yönetilen bir dosyadır: `nft --check` ile denetlenir, tek ve bölünmez bir
  `nft -f` ile yüklenir, nft yenisini reddederse önceki dosya geri konup
  yüklenir, sunucuda değiştirilmiş bir dosya korunur ve olduğu gibi
  yüklenir (CelikPanel'in metni yanında; güncel sitelerin öğeleri ondan
  sonra uygulanır; bu kümeleri olmayan bir sürüm kendi Şu anki sorunlar
  satırıdır). Kuralları sırasıyla: CelikPanel'in ve sistemin hesaplarına
  dokunulmaz; DNS yalnız `/etc/resolv.conf` dosyasının adlandırdığı
  çözümleyicilerde (ürünün DNS motorunun tuttuğu adreste yalnız UDP);
  bulut üst veri adresleri reddedilir; başka sunuculara dokunulmaz; bir
  sitenin kendi programlarının portları; sahibin tam kaydı (bir hesap, bir
  port), kapalı listeden önce durur ve kapalı portlardan o tek hesaba
  yalnız Redis'i, Memcached'i ve SSH'yi açar (FTP'ninki dahil öteki bir
  kapalı port ya da bir panel portu için kayıt, bir yayın ya da çoklu yayın
  adresine doğru da, hiçbir şey açmaz; böyle bir porttaki bir `owner_listen`
  kaydı hiçbir şey vermez); kapalı liste (panelin portları, veritabanı araçlarının kapısı ve
  yerel sunucusu, FTP, SSH, 25 numaralı port, posta imzalama, sınır ve
  süzgeç hizmetleri, Redis, Memcached, DNS denetim kanalları ve PowerDNS
  API'si), port sunucunun yerel port aralığının altındaysa her bağlantı
  durumunda reddedilir; posta giriş portları aynı anda en çok dört; sahibin
  `owner_any` kayıtları, nerede olursa olsun kapalı bir portu asla açmaz;
  sunucunun web, posta
  ve veritabanı portları; bir sitenin kendi portlarından yanıtlar; geri
  kalan her şey reddedilir ve kaydedilir (24 saat, site hesabı ve porta
  göre). Bir port bekçisi, bir sitenin kendine ait olmayan herhangi bir
  porttaki el sıkışma yanıtını düşürür (TCP; `net.ipv4.tcp_syncookies` 2
  iken soketsiz kısmı olmadan).
  `/etc/celikpanel-reach/allow.nft` sahibindir: bir kez oluşturulur (0600,
  yalnız root okur; var olan bir dosyanın kipi sahibinindir), hiç
  yeniden yazılmaz ya da yeniden oluşturulmaz, CelikPanel'in dosyasından
  sonra yüklenir; reddedilmesi sunucuyu hiçbir zaman CelikPanel'in tablosu
  olmadan bırakmaz. `celikpanel-reach.service` ikisini açılışta
  `nftables.service`'ten sonra ve ağdan önce, CelikPanel olmadan yükler.
  `celikpanel-reach-guard.timer` (30 sn; açılıştan 20 sn sonra) onu yalnız
  birim etkinse, dosyası yerindeyse ve nft "böyle bir tablo yok" diyorsa
  yeniden başlatır; başarısız bir yükleme bir dakika sonra, beş böyle
  denemeden sonra on dakikada bir ve dosya değişince hemen yeniden
  denenir; her zaman 0 ile çıkar ve her değişiklikte bir kez yazar.
  Birimin yüklemeleri ve Ajan'ın yazmaları `/run/celikpanel-reach.lock`
  üzerinde `flock`'u paylaşır. "Kapalı" sahibindir: birim kapatıldı,
  maskelendi ya da dosyası silindi (silinmiş bir `reach.nft` kapalı
  değildir: yeniden yazılır). Yüklü olup olmadığı ikinci bir olgudur:
  kapalı ama yüklü tablo bir sonraki açılışa kadar yeni programların
  kayıtlarını almaya devam eder; kapalı ve yüklü olmayan tablo kapalı
  bırakılır, dosyası güncel tutulur, hiç yüklenmez. Tek düğme, Yeniden aç,
  ikisini de geri alır (bir birim maskeliyken değil). Bir port aynı anda
  tek bir hesaba verilir; bir kayıt yalnız kayıtlar onu artık tutmuyorsa,
  o hesabın hiçbir süreci onu dinlemiyorsa ve 15 dakikadan eskiyse
  silinir. Her durumun kimin yapacağını söyleyen Şu anki sorunlar satırı
  vardır (`docs/SITE-SANDBOX.tr.md` §11.2).
- **Yapmadıkları.** Site olmayan hiçbir hesaba, başka sunuculara
  bağlantılara (üst veri adresleri ve yayın/çoklu yayın dışında), posta
  tablosunun kurallarına ya da koruyucusuna (`egress.go` main'dekiyle bayt
  bayt aynıdır) veya unix soketlerine dokunmaz. Sahibin dışarıdaki bir
  adresten yönlendirmesini ve web sunucusunun ana bilgisayar adı hedefini bu
  sunucuya çözdüğü vekil türünde bir siteyi görmez. PostgreSQL'in yerel
  soket üzerinden aynı adlı rollerini, başka müşterilerin listeleyebildiği
  adları, görevlerin ve PHP'nin nereye bağlanabileceğini ve panelin
  127.0.0.1'i adres listesinin içinde saymasını değiştirmez. Bir sitenin
  programının bir hizmetin boş portunu o hizmet yeniden başlarken
  tutmasını durdurmaz (yalnız o programın orada bu sunucunun
  programlarından TCP almasını önler).
- **Şema / sürüm geçişi.** Yok; ayar satırı yok, panel tablosu yok.
  Ajan'ın kendi kaydı
  `/var/lib/celikpanel-agent-private/sandbox/reach-model.json`'dır:
  `installed`, `enabled_once`, `enable_pending` (açılış birimi ilk kez
  yazılmadan önce yazılır, `enabled_once` ile silinir; böylece yazma ile
  etkinleştirme arasında kesilen bir adım sahibin kapatması sayılmaz,
  tamamlanır; o olmadan CelikPanel'in yazdığı ve systemd'nin kapalı ya da
  maskeli dediği bir birim sahibin kapatmasıdır), `guard_enabled_once`,
  `sites` (hesap, uid, portlar, her portun ne zaman eklendiği),
  `database_ports`, `refused` (site hesabı başına bir not), `unresolved`,
  `kept_sets_missing`, `unproven`, `dns_engine_held`, `dns_engine_seen_at`
  (24 saat tutulduğu görülmeyen bir adres düşer). Bir yapımın bilmediği
  alan yok sayılır; olmayan alan boş ya da "henüz değil" okunur, böylece
  bu değişikliğin önceki bir yapımının kaydında koruyucu bir sonraki
  adımda bir kez açılır ve DNS zamanları bir sonraki eşitlemede dolar;
  önceki bir yapımın tek `last_refused` yuvası bir kez `refused` içine
  okunur ve bir daha yazılmaz. Okunamayan bir kayıt bir sonraki yazmada
  `reach-model.json.unreadable` adıyla kenara taşınır ve bu sunucudan
  yeniden kurulur (dosyadaki hesaplar, programların portları ve
  veritabanı portları; kurulu ve etkin bilgisi Ajan'ın yerel dosyalar
  listesinden; her port o andan 15 dakika tutulur; son reddedilen başlatma
  artık bilinmez); bir okuma onu yalnız bellekte kurar ve hiçbir şeyi
  taşımaz. Üç RPC (`Agent.SyncReachV1` kendi iş adımında, `turn_on` ile;
  `Agent.ReadReachV1` ve `Agent.ReachHeldPortsV1` salt okunur); önceki bir
  Panel onları hiç çağırmaz, bu Panel de önceki bir Ajan'ın "can't find
  method" yanıtını "henüz değil" sayar. Durum okuması önceki bir Panel'in
  yok saydığı alanlar kazanır (`seen`, `seen_full`, `wide`, `masked`,
  `guard_off`, `render_stale`, `syncookies_always`, ayrıcalıksız ve yerel
  port başlangıçları). Program denetim istekleri programın hesabını ve
  portunu kazanır (önceki bir Ajan onları yok sayar).
- **Kurtarma.** Yeniden yükleme tek bir işlemdir; bir temizleme, birim
  etkinken tablonun kendi koruyucusuyla 30 saniye içinde onarılır; bozuk
  bir sahip dosyası CelikPanel'in tablosunu yürürlükte bırakır; reddedilen
  yeni bir dosya öncekini geri koyar; açılıştan sonra yanıt almayan bir
  adım Tekrar dene'li bir satırdır; reddedilen bir program başlatma
  Başlat'a basana tek bir cümleyle reddedilir, yöneticinin satırı nedenini
  söyler. Önceki bir sürüme dönmek tabloyu, birimini ve koruyucusunu
  çalışır bırakır; o sürüm hiçbir kayıt eklemez, bu yüzden sonradan
  verilen bir port yanıt veremez ve yeniden kullanılan bir hesap numarası
  silinmiş bir sitenin kayıtlarını devralır: sahibin işi her biri ayrı
  çalıştırılan üç satırdır,
  `sudo systemctl disable --now celikpanel-reach-guard.timer`,
  `sudo systemctl disable celikpanel-reach.service` ve
  `sudo nft delete table inet celikpanel_reach` (`docs/SITE-SANDBOX.tr.md`
  §11.5). Panel kaldırıldıktan sonra tablo kalır; aynı üç satır onu
  kaldırır. Birim dosyası yerindeyken elle yeniden açma yolu
  `sudo systemctl enable celikpanel-reach.service`,
  `sudo systemctl restart celikpanel-reach.service` ve
  `sudo systemctl enable --now celikpanel-reach-guard.timer`'dır; maskeli
  bir birim önce
  `sudo systemctl unmask celikpanel-reach.service celikpanel-reach-guard.timer`
  ile açılır.
- **Kanıt.** `internal/sitesandbox/reach_test.go` (altın dosya ve örnek,
  her kural sabitlenmiş, beş görünümlü karar matrisi `TestReachFlowMatrix`,
  port bekçisi, kapalı liste, `TestReachOwnerAnyNeverOpensClosed`, birim
  ve sahip şablonu), `internal/sitesandbox/reach_guard_test.go`
  (koruyucunun metni sabitlenmiş, "hiçbir şey yapmaz" durumları, yeniden
  denemesi, 0 ile çıkış), `cmd/agent/site_reach_test.go` (aralarında
  `TestReachUnreadableRecordIsRebuilt`,
  `TestReachUnfinishedEnableIsFinished`,
  `TestReachLostRecordKeepsTheOwnersOff`,
  `TestReachMaskedTurnOnChangesNothing`, `TestReachDeletedFileIsNotOff`),
  `cmd/agent/site_reach_control_test.go`,
  `cmd/agent/site_reach_source_test.go`,
  `cmd/agent/site_reach_lock_linux_test.go`, `cmd/panel/site_reach_test.go`,
  yapılandırma matrisinin `nftables.sandbox-reach` ve
  `nftables.sandbox-reach-owner` durumları, `web/tests/reach-r4a.test.mjs`,
  `web/tests/reach-mail-card-r4a-mounted.test.mjs` ve bağlanmış Şu anki
  sorunlar testi; üretilen dosyalarda `nft -c`.
- **Açık.** Debian 13 ve Ubuntu 24.04 laboratuvar turu (çekme isteğinin
  listesi) yapılmadı: gerçek bir geri döngüde port bekçisi ve soketsiz
  düşürme, her bağlantı durumunda kapalı liste, kapalı ve maskeli
  durumlar ve Yeniden aç, bir temizlemeden sonra koruyucu ve yeniden
  denemesi, görülen kümelerin dolması ve boşalması, Redis oturumlu bir site
  ve 25'te bir iletişim formu olan bir sunucuda ilk yükleme, okunamayan
  bir kayıt, bozuk bir sahip dosyasıyla yeniden başlatma ve adımdan önce
  kendiliğinden geri dönen bir güncelleme. **Hiçbir P0 maddesi
  kapanmadı.**

### Dal dbmanager/s2a-delivery (veritabanı aracının S2a dilimi: sürüm CelikDBManager'ın programını ve ekranlarını sürüm derlemesinde doğrulanmış olarak taşır; kurtarma yayımı programın yuvasını kazanır; şema değişikliği yok; anayasa 2 ve 3; değişmezler 2, 4 ve 5; P0.1 ve P0.3 girdileri; D-022; D-024; D-025; D-050; 2026-12-12)

- **Neden burada.** Kurtarma yürütücüsünün sözleşmesini (kaynak yayımında
  yeni sabit bir yuva, P0.3), bir güncellemenin, bir geri dönüşün ve
  sürümün denetimlerinin kurulu bin için kanıtladığını (değişmezler 2 ve 5)
  ve bir sürüm derlemesinin neye güvendiğini (değişmez 4: bir sürüm dosyası
  ancak doğrulandıktan sonra yerleşir) değiştirir. Hiçbir şey sunmaz,
  başlatmaz, açmaz ya da bağlamaz.
- **Sözleşme.** `make dist` sabitlenmiş sürümü (`deploy/dbmanager/PIN`,
  aracın açık anahtarı `deploy/dbmanager/signing-key.pem`)
  `internal/dbmanagerrelease` ile doğrular (yalnız Go standart kitaplığı;
  her neden için tek bir ret sözcüğü); sonra `bin/celikdbmanager` (0755),
  `third-party/celikdbmanager/` (LICENSE, RELEASE, SOURCE,
  THIRD-PARTY-NOTICES), panelin içine değiştirilmeden gömülen `screens/`
  klasörü ve Ajan'da sabitlemenin program sağlaması, bellek rakamı ve büyük
  yanıt sınırı yerleşir (`celikpanel_dbmanager_carried` derleme etiketiyle
  okunan üretilmiş bir dosya; bağlama zamanı değişkeni yok). Ajan'ın yerel
  uyumluluk bildirimini üreten araç (`deploy/agent-native-contract`) tam
  olarak bu etiketle derlenmiş bir yönetim Ajan'ını kabul eder; posta
  yenileme yardımcısının etiketi, kabul lisansı etiketi ve taşıma
  etiketinin yanındaki her etiket yine yardımcı derlemesi sayılıp
  reddedilir. `make build`,
  birim testleri ve kaynaktan kurulum hiçbir şey taşımaz:
  `dbmanagerpin.Current()` yanlıştır ve kapı `DBM_NO_SCREENS` der. İlk
  kurulum programı doğrulanmış hazır sürümden yerleştirir (0755 root) ve
  kaynaktan derlemenin bırakacağı bir programı kaldırır, bunu tek satırla
  söyler; o yolda normal dosya olmayan bir şey kurulumu, yolu adlandıran
  bir cümleyle durdurur. Kurtarma yayımının
  bin kaynağında dördüncü yönetilen yuva `celikdbmanager`'dır, 0755
  yayımlanır: güncellemede adayı izler (adayın baytları; aday taşımıyorsa
  yok); geri dönüşte anlık görüntünün bin ağacı onunla ya da onsuz tam geri
  gelir. `update.sh` programın baytlarını güvenilen sürümünkiyle aynı,
  dosyayı root'a ait, 0755 ve tek bağlantılı ister; `rollback.sh` ve iki
  bekleyen tamamlayıcı türünü ve baytlarını karşılaştırır (geri dönüşün
  yayımı görüntünün ağacını üst verisiyle birlikte tam geri getirir).
  Dördü de sürüm ya da görüntü taşımıyorsa dosyanın olmamasını ister.
  Taşıyan bir panel, araç kurulu olsun ya da olmasın her sunucuda kapının
  başlangıcını (Ajan üzerinden `StopInstances`, başarılı olana dek
  yeniden denenir) ve Ajan'ın `State` yanıtını 30 saniyede bir okumasını
  çalıştırır: bu kod yayımlanmış bir sunucuda ilk kez bu sürümle çalışır.
  İkisi de hiçbir şey yazmaz; araç kurulu değilken kapı kapalı kalır ve
  hiçbir şey bağlanmaz. Panelin sayfaları kapının kökenini içerik güvenlik
  ilkesinde yalnız kapı dinlerken adlandırır.
- **Kurtarma davranışı.** Güncelleme, hiçbir koordinatör durmadan adayın
  kurtarma kitini seçer (`update.sh` `prepare_independent_recovery_runtime`);
  böylece o işlemin her niyetini, makbuzunu ve malzeme kaydını taşıyan
  sürümün kendi kiti yazar ve okur. Önceki kit yalnız seçim tamamlanmadıysa
  seçilidir ve o zaman hiçbir şey durmamış, yayımlanmamıştır. Araçtan önceki
  bir sürüme geri dönüş programı bin değişimiyle birlikte kaldırır (D.8'in
  "geri gelen bin fazladan dosyaları tutarsa program dosyası" durumu
  doğmaz). Önceki sürümün kendi `rollback.sh` dosyası taşıyan sürümden geri
  dönüşün kodu değildir: geri dönüş adayın ya da seçili kitin
  `rollback.sh` dosyasını çalıştırır.
- **Şema / sürüm geçişi.** Şema, kayıt biçimi ya da sürüm değişikliği yok.
  Niyet ve malzeme şemaları aynıdır; değişen, bin hedefinin hangi aday
  dosyasını tuttuğudur. Bir işlemin kayıtlarını yazan ve okuyan aynı seçili
  kittir. Yuvası olmayan bir kit taşıyan bir işlemin kaydını okusaydı onu
  reddederdi (malzeme denetiminden `ErrUnavailable`, niyet denetiminden
  `ErrOwnerChanged`); başka bir ağaç yayımlamazdı. Sonraki her kit yuvayı korur. Yerel uyumluluk
  bildirimi (`bin/agent-native-contract.json`) biçimini korur; taşıyan
  Ajan'ın gömülü derleme ayarları taşıma etiketini adlandırır ve
  sunucudaki hiçbir okuyucu derleme etiketlerine bakmaz. Sahibin taşıyan sürümden
  önce bin'e koyduğu `celikdbmanager` adlı bir dosya artık yerinde kalmaz,
  adayı izler.
- **Kanıt.** `internal/dbmanagerrelease/verify_test.go` (her uyuşmazlık
  kendi sözcüğüyle; işlenmiş sabitleme ve anahtar; varsa gerçek sürüm
  dosyaları), `internal/recoverypublication/dbmanager_program_linux_test.go`
  (güncellemenin ve geri dönüşün her yayım denetim noktasında SIGKILL, dört
  görüntü/aday çifti, gerçek bir güncellemenin yolunda: kurtarma malzemesi
  v3 hazırlanır, bin ve web yayımlanır, sonra yalnız malzemeden geri
  dönülür; aynısı malzemesiz eski yolda; ilk taşıyan sürüm için malzeme
  hazırlığının her noktasında SIGKILL; yarım kalan güncellemeden geri
  dönüş; güncellemeden sonra değişen bir program geri dönüşü durdurur ve
  kanıt olarak korunur; malzeme v3 programı bağlar, tamamlama kanıtı ve
  aday olmadan geri dönüş), etiketli ve etiketsiz `internal/dbmanagerpin`
  testleri, panelin taşınan ekran testi, `deploy/agent-native-contract`
  etiket kabul testi (ve taşıyan bir Ajan ile posta yardımcısıyla gerçek
  ürün testi; etiketin kapsadığı her dosyayı adlandıran bir test),
  `v0.1.0-alpha.165` sürümünün gerçek `rollback.sh` dosyasıyla
  `deploy/test-dbmanager-carried-return.sh` (ayrıca `update.sh`'ın kip ve
  bağlantı retleri gerçek dosyalarla, ilk kurulumun yerleştirmesi ve dört
  betiğin UTF-8 olduğu), panelin sayfa ilkesi testi gerçek kapıyla, CI
  paket işinin indirme, gerçek dosya testi ve yeniden üretilebilir çift
  derlemesi.
- **Açık.** Debian 13 ve Ubuntu 24.04 laboratuvar turu (çekme isteğinin
  listesi): sahibin komutuyla ilk kurulum, önceki sürümden güncelleme,
  başarısız bir güncellemenin geri dönüşü, tamamlanmış bir güncellemeden
  sonra geri dönüş, yönetim durmuşken kurtarma tatbikatı ve yeniden
  başlatma; güncellemenin denetimli başlangıcı panelin kapı başlangıcının
  yanında, araç olmayan bir sunucuda güncellemeden sonraki beş dakika
  boyunca panelin günlüğü, kapının durumu, 1925 portu ve aracın birimleri;
  yarıda kesilen güncellemeler ve geri dönüşler, kaynaktan kurulum,
  sahibin aynı adlı dosyası. Doğrudan bir Ajan kurulumunun yazdığı birim dosyaları (bu
  dilimde hiçbir panel yolu bunu sunmaz) araçtan önceki bir sürüme geri
  dönüşte etkisiz olarak kalır. **Hiçbir P0 maddesi kapanmadı.**

### Dal fix/bag1-package-original-is-not-the-owners (yeni bir sunucu postasını imzalar: opendkim paketinin kendi `/etc/opendkim.conf` dosyası sahibin değişikliği değildir; postayı imzasız bırakan bir sahip dosyası bunu söyler; şema değişikliği yok; anayasa 1 ve 3; değişmezler 1 ve 2; D-022; D-024; D-025; 2026-12-16)

- **Neden burada.** Ajanın, yerel bir hizmetin yapılandırma dosyasının
  kime ait olduğuna nasıl karar verdiğini (değişmez 1: sahibin
  değişiklikleri fark edilir ve korunur, üzerine asla yazılmaz) ve imza
  durumunun ne bildirdiğini (değişmez 2: paket yöneticisinin
  yerleştiremediği bir dosya paketin değil, "bilinmiyor"dur) değiştirir.
- **Kusur.** alpha.143'ten beri `openDKIMConfKind`
  (`cmd/agent/mail_signing_bind.go`) CelikPanel'in olmayan her metni
  sahibin sayıyordu. İlk kurulumun posta adımı OpenDKIM'i kurar ve sonra
  imzayı ayarlar; bu yüzden hep paketin kendi dosyasıyla karşılaştı, onu
  korudu ve postayı imzasız bıraktı. alpha.143'ten beri laboratuvarlar,
  CelikPanel'in önceki metnini zaten yazmış sürümlerden güncellenen
  sunucularda yapıldı; o metin tanınır.
- **Sözleşme.** Dördüncü tür olan paketin özgün dosyası yalnız paket
  yöneticisinin kaydıyla kanıtlanır: dosya bir kez okunur, MD5'i
  `dpkg-query -S`'in adlandırdığı tek paket (yönlendirme yok) için
  `dpkg-query -W -f '${Conffiles}'` kaydındaki sağlama toplamıyla ya da
  `pacman -Qqo`'nun adlandırdığı paketin pacman yerel veritabanındaki
  `%BACKUP%` satırıyla karşılaştırılır. Sabit bağımsız değişkenler, kabuk
  yok. Başarısız sorgu, kayıt yokluğu, eskimiş ya da henüz kurulmamış
  kayıt, yönlendirme, iki sahip ya da başka bir paket yöneticisi
  "bilinmiyor"dur; dosya korunur ve sahibinki olarak bildirilir. Paketin
  özgün dosyası CelikPanel'in önceki metniyle aynı yoldan değiştirilir
  (`opendkim -n`, yer değiştirmeden önce kaydedilen borçlu yeniden
  başlatma, yer değiştirme, OpenDKIM çalışmazsa önceki baytları geri koyan
  yeniden başlatma). Baytları önce bir kez
  `/etc/opendkim.conf.package-original` dosyasına kopyalanır (0644,
  üzerine asla yazılmaz); kopya yazılamazsa hiçbir şey değiştirilmez.
  `.celikpanel-pending` metni, dosya değiştirildiğinde ya da zaten
  CelikPanel'in metni olduğunda ve yalnız CelikPanel'in kendi metniyse
  silinir. OpenDKIM'in okuduğu gibi okunduğunda `inet:8891@127.0.0.1`
  adresinde (ya da 8891'de bütün adreslerde) bir `KeyTable`, bir
  `SigningTable` ve imzalama kipiyle dinlemeyen bir sahip dosyası yeni
  `conf_kept_unsigned` durumudur: Şu anki sorunlar ve izleme giden
  postanın imzasız çıktığını, sunucu sahibinin bu ayarları ekleyip
  OpenDKIM'i ve paneli yeniden başlattığını söyler; `Include`, bir makine
  adı ya da okumanın yargılayamadığı bir şey içeren dosya `conf_kept`
  kalır.
- **Şema / sürüm geçişi.** Şema, kayıt ya da sürüm değişikliği yok.
  `conf_kept_unsigned`, Ajanın bildirdiği ve panelin metin olarak
  sakladığı imza durumunun yeni bir değeridir; önceki bir panel
  bilinmeyen bir durumu bilinmiyor olarak okur (Şu anki sorunların
  "bilinmiyor" sözleri).
- **Kurtarma davranışı.** Yer değiştirmeyle yeniden başlatma arasında
  kesilirse borçlu yeniden başlatma kaydı, CelikPanel'in önceki metninde
  olduğu gibi, sonraki açılışta OpenDKIM'i yeniden başlatır. OpenDKIM
  CelikPanel'in metniyle başlamazsa paketin baytları geri konur, OpenDKIM
  onlarla çalışır ve not, sonraki panel açılışı yeniden deneyene kadar
  postanın imzasız kaldığını söyler. Sahip paketin dosyasını
  `/etc/opendkim.conf.package-original` dosyasını `/etc/opendkim.conf`
  üzerine kopyalayarak geri alır; sonraki panel açılışı onun yeniden
  paketin dosyası olduğunu kanıtlar ve değiştirir; onu kullanımda tutmak
  için en az bir yerinde değiştirir, böylece dosya onun olur.
- **Kanıt.** Debian 13'ün `opendkim` 2.11.0~beta2-9.1+b1 paketinin
  gerçek `/etc/opendkim.conf` dosyasıyla (`cmd/agent/testdata/opendkim/`)
  `cmd/agent/opendkim_package_original_test.go`: kopyayla ve bekleyen
  metin olmadan değiştirilir ve bağlanır; OpenDKIM başlamazsa geri konur
  (açılış ve imza ayarı); hiçbir şey kanıtlamayan on kayıt; değişmiş tek
  bayt; istenen dosyayla bekleyen metin; sahibin imzasız dosyası;
  pacman'ın kaydı; ayrıştırıcılar. Yeni durum için
  `cmd/panel/mail_signing_problem_test.go` ve
  `web/tests/mail-signing-unsigned.test.mjs`.
- **Açık.** Ubuntu 24.04'ün paket dosyası indirilmedi (konuğun deposu
  Debian'ındır); Arch'ın kaydı gerçek bir Arch'ta okunmadı. Betadan önceki
  birleşik Debian 13 ve Ubuntu 24.04 turu postalı bir ilk kurulumu denetler
  (`docs/TENANT-ISOLATION.tr.md` §6, torba 1 adımları). Sahibin sayılan
  öteki paket dosyaları çekme isteğinde listelenir. **Hiçbir P0 maddesi
  kapanmadı.**
- **Bağımsız incelemeden sonraki düzeltme turu (16 Aralık 2026).**
  `conf_kept_unsigned` yalnız Postfix'in `smtpd_milters` listesi
  (`postconf -h`, gönderimin kullandığı liste) CelikPanel'in
  `127.0.0.1:8891` adresindeki OpenDKIM'ini adlandırdığında verilir;
  sahibin başka bir soketi adlandıran kendi listesi, okunamayan bir liste
  ve `s` içermeyen bir `Mode` yargılanmaz ve önceki `conf_kept`/`bound`
  yolunu izler. Paketin özgün dosyası yalnız iki milter listesi de
  CelikPanel'in kendi listesiyken (boş liste sayılır) ya da
  `127.0.0.1:8891` adresini adlandırırken değiştirilir; aksi halde
  korunur ve not onun paketin dosyası olduğunu söyler. Uyarı ve Şu anki
  sorunlar sözleri anahtarı olmayan bir dosyayı da kapsar. Kopya
  yazılamazsa hiçbir şeyin değişmediği iki yolda da sınanır; başka
  içerikli bir `.package-original` olduğu gibi bırakılır ve günlük satırı
  bunu söyler. Kanıt: aynı test dosyasındaki
  `TestOwnersWorkingSetupOnItsOwnSocketIsNotUnsigned`,
  `TestPackageOriginalIsKeptWhenTheOwnersMilterListPointsElsewhere`,
  `TestPackageOriginalIsNotReplacedWhenItsCopyCannotBeWritten` ve çıplak
  yol soket satırı. Şema değişikliği yok.

### Dal fix/dns-engine-follow-up-and-deleted-zone (tamamlanmış bir DNS sunucusu değişikliği meşgul sunucudan sonra son adımını bitirir; PowerDNS altında silinmiş bir bölge BIND'e geçişi artık engellemez; şema ya da işaret biçimi değişikliği yok; değişmezler 4 ve 6; P0.4 girdisi; D-022; D-024; D-025; 17 Aralık 2026)

- **Kapsam.** Tamamlanmış bir DNS sunucusu değişikliğinin son adımı (güvenlik
  duvarı eşitlemesi ya da devralınan bir PowerDNS'in düzene sokulması, ve
  bileşen taraması) yalnız sunucu meşgul olduğu için reddedildiyse
  kendiliğinden yeniden çalışır: sınırlı (24 deneme, yayın bekleyicisinin
  aralıkları), tek tek, yalnız başka hiçbir değişiklik sunucu kilidini
  tutmazken, kartın Durumu yenile düğmesinin çalıştırdığı yoldan; asla bir
  geçiş başlatamaz. Yeni bir DNS sunucusu değişikliği önce bu adımı çalıştırır,
  aksi halde hiçbir şey kaydedilmeden 409 `DNS_ENGINE_FOLLOW_UP_PENDING`
  döner. PowerDNS kaynak denetimi, PowerDNS altında silinmiş bir bölgenin
  silme makbuzunu kabul eder; başka her kalıntı yine reddedilir, artık
  `pdns_authority_outside_manifest` nedeniyle.
- **Bağımsız incelemeden sonraki düzeltme turu (17 Aralık 2026).** Kartın ve
  409'un söyledikleri, doğru olmadıkları üç durumda artık doğrudur: (C1)
  "kendiliğinden bitirir" yalnız kendiliğinden bir deneme hâlâ sıradayken
  söylenir; son denemeden sonra (o deneme de meşgul diye reddedildiyse de)
  yönetici ve Durumu yenile adlandırılır. (C2) Uyarı yalnız adımın bir
  çalışması tam o değişiklik için hâlâ bekler durumda bittikten sonra
  gösterilir (değişikliğin kimliği sonucun not edildiği yerde tutulur, görünüm
  yapılırken karşılaştırılır); böylece bir değişikliğin tamamlanmasıyla
  adımının bitişi arasındaki saniyeler artık yanlış bir "bitmedi" göstermez.
  Panel yeniden başlayınca bellek boştur: açılış kurtarması panelin sayfaları
  sunulmadan önce adımı bir kez çalıştırır ve sonucunu not eder. (C3) Uyarı
  görünürken kart durumu kendisi yeniden okur (yalnız GET; sıradaki
  kendiliğinden denemeden yaklaşık 5 sn sonra, yoksa 30 sn'de bir, 10 sn ile
  5 dakika arasında); adım bitince uyarı kalkar. Meşgul kuralı, yayın
  bekleyicisinin sıkı kuralıdır (başka bir hatayla birleşmiş bir meşgul reddi
  meşgul sayılmaz). Kanıt: `cmd/panel/dns_engine_follow_up_test.go`
  (`TestDNSEngineBusyFollowUpStopsAfterItsAttempts`,
  `TestDNSEngineFollowUpNoticeIsNotShownWhileTheStepStillRuns`,
  `TestDNSEngineFollowUpNoticeAfterAPanelRestart`,
  `TestDNSEngineFollowUpBusyClassification`) ve
  `web/tests/dns-engine-follow-up.test.mjs`; yalnız bileşen testleri.
- **Açık.** Bekleyicinin durumu yalnız bellektedir. Okunamayan bir
  tamamlanma sonrası işareti bütün DNS sunucusu kartını "durum alınamadı"
  yapar (güvenli tarafta kapanır). Kurtarma adımı çalıştırmadan durursa
  (etkin yetkiyle eşleşmeyen bir işaret), 409 son not edilen meşgul durumunu
  tekrarlar, `pending` metnindeki Durumu yenile aynı biçimde başarısız olur ve
  yeniden başlatmadan sonra kart uyarı göstermez. Yeniden kurma işleminin
  işareti yoktur ve meşgul reddinden sonra yeniden denemez. İlk kurulumun DNS
  adımı beklerken söyledikleri ("uzlaştırılıyor", "sonuç bilinmiyor") gerçek
  neden değildir, adım kendiliğinden bitse de. Bunların hiçbiri gerçek bir
  makinede gösterilmedi; adımlar betadan önceki birleşik Debian 13 ve Ubuntu
  26.04 denemesindedir. **Hiçbir P0 işi kapanmaz.**

### Yavaş sunucu ilk kurulumunu bitirir ya da sürdürebileceği yerde durur (26 Aralık 2026)

25 Aralık 2026'da yavaş bir sanal makinede görüldü (v0.1.0-beta.11): inceleme
vazgeçti, bir paket işlemi yarıda öldürüldü ve temiz bir geri almadan sonra
kurulum sayfası duraklatılmış kaldı. İlkeler 2, 3, 4 ve 6; D-024 ve D-025.

- **Paket yöneticisi.** Paketleri ya da listelerini değiştiren komut, işlemin
  kirasının, iptalinin ve süresinin dışında çalışır
  (`cmd/agent/package_manager_run.go`). Bitene kadar işlemin işçisi olarak
  kayıtlı kalır; işlem sonra kaydedilmiş nedeniyle sona erer ve panelin var olan
  sonuç okuması onu bulur. Sona ermiş işlem paket işlemi başlatmaz. Salt-okur
  benzetim ve sorgular sınırlarını korur.
- **systemd'nin geç yanıtı.** Yanıtsız kalan birim sorusu 30 saniye boyunca
  yeniden sorulur, sonra bilinmiyor sayılır; asla "etkin değil" denmez.
  Yanıtlanmış bir ret doğrulanmış hata olarak kalır. systemd'nin hazır olup
  olmadığı sorusu (`internal/hostplatform`, şimdiye kadar 3 saniyelik tek soru)
  aynı kurala uyar: her biri 10 saniye, 30 saniye boyunca yeniden sorulur. Yanıt
  gelmezse güncelleme denetimi "henüz bilinmiyor" der, asla "desteklenmiyor"
  demez; henüz başlamamış kurulum adımı, kurma, kaldırma ve DNS yazılımı
  değişikliği 10 dakikaya kadar bekler, sonra paket yöneticisini değil
  systemd'yi adlandırarak durur.
- **Geri alma kanıtı.** Etkinleştirmesi başladıktan sonra geri alınan ilk BIND
  kurulumu named'i durmuş, devre dışı ve maskesiz bırakır. Agent artık bu biçimi
  de kanıtlar (`dns_engine_rollback_stopped_again.go`): tam bu başarısız istek,
  günlük yok, motor durumu yok, kendi kurulum makbuzu, BIND önceden yoktu,
  hiçbir birim etkinleştirilmiş, maskeli, hatalı ya da çalışır değil, süreç yok,
  genel 53 numaralı bağlantı noktasını dinleyen yok. Kurulum geri alınan adımı
  gösterir ve düzeltilmiş plan sunar.
- **Son kontrol.** Kurulumun son kontrolündeki sorular birbiri ardına, her biri
  kendi süresiyle sorulur (yerel dinleyici 15 sn, Agent'a bir soru 45 sn, posta
  sunucusunun kimliği 60 sn, DNS 150 sn); eskiden hepsine birlikte 18 sn vardı.
  Yanıtsız soru bilinmiyor sayılır, asla "hazır değil" ya da karşılanmış denmez;
  ötekilerin yanıtları kalır. Sayfanın istediği tam kontrol en geç 10 dakikada
  biter ve sayfa bundan uzun bekler.
- **Şema ya da sürüm geçişi.** Yok; saklanan kanıt değişmedi.
- **Kanıt.** Yerine konmuş paket yöneticisi ve systemctl ile bileşen testleri.
- **Açık.** Gerçek yavaş bir makinede gösterilmedi. Agent'ın kendi servisini
  durdurmak (`KillMode=control-group`, 30 saniye) paket işlemini yine sona
  erdirir. **Hiçbir P0 işi kapanmaz.**

### Dal fix/recheck-update (temiz duran güncelleme bunu söyler; Agent'ın kısa işini bekler; yavaş sunucuya DNS'ini kanıtlaması için süre verilir; duraklayan kurtarma nedenini korur; şema değişmez; ilke 1, 3 ve 4; P0.3; D-024; 2026-12-26)

- **Kusurlar (gerçek sistemde yeniden deneme, 26 Aralık 2026).** Temiz bir durma
  `recovery_required` diye bildiriliyor, güncelleme sayfası kilitli kalıyordu.
  Agent'ın kısa bir komutu güncellemeyi reddettiriyordu. Yavaş sunucuda yeni DNS
  kayıtlarının kanıtı 45 saniyesine sığmıyor, zamanlı işler meşgul veritabanında
  vazgeçiyor, başarısız veritabanı adımı neden bırakmıyordu. Kurtarmanın duraklama
  satırları nedeni sahibin okuduğu satırların dışına itiyordu.
- **Şimdi.** Güncelleyici işaretini durmadan sonra yeniden okur: `unchanged` yalnız
  işaret, hizmetler ve temizlik kanıtlanınca, yoksa `recovery_required`.
  `nothing_open`, bu isteğin işleminin, çalışanının ve kurtarmasının kalmadığını
  sayfaya bildirir; o olmadan sayfa kilitli kalır. Kurulum DNS kayıtlarını
  kendiliğinden ancak Agent geri almayı kanıtlayınca, en çok iki kez yeniden yayımlar.
- **Korunan.** Donmuş tek süreç, defter ve kilit kanıtları; kurtarmanın koruması,
  üç denemesi ve komutları. Bilinmeyen sonuç asla başarı sayılmaz.
- **Kurtarma.** Agent beklenirken gelen kesinti, var olan kurtarmanın çözdüğü
  hazırlık işaretini bırakır. DNS denemelerinin sayısı kurulumla birlikte saklanır
  ve yeniden başlatmada kaybolmaz.
- **Şema ya da sürüm geçişi.** Yok: `nothing_open` ek bir yanıt alanıdır.
- **Kanıt.** `cmd/agent`, `cmd/panel`, `cmd/recovery` ve `web/tests` bileşen testleri
  ile `deploy/` içindeki güncelleme ve kurtarma betik testleri.
- **Açık.** Henüz gerçek sunucuda gösterilmedi. Boş nedenin kendi sebebi
  bilinmiyor. **Hiçbir P0 işi kapanmadı.**

### Yarıda kesilen paket kurulumu panelden tamamlanır (26 Aralık 2026)

Şimdiye kadar panel tek komutu adlandırıyor, sunucunun sahibi çalıştırıyordu.
Tamamla düğmesi aynı işi Agent üzerinden yapar; komut ikinci yol olarak kalır.
İlkeler 2, 4 ve 6; D-022, D-024, D-025 ve D-056.

- **Ne okur, ne yapar.** `Agent.UnfinishedPackagesV1` yalnız dpkg'nin kendi
  durumunu okur. `Agent.FinishPackagesV1` onaylanan istek başına bir kez, paket
  yöneticisini çalıştıran tek yerde iş yapar (`cmd/agent/package_finish.go`,
  `package_manager_run.go`): kirası ve kaydı olan tek işlem, asla iki tane
  birden değil, başka bir paket yöneticisi çalışırken değil, saatimizle asla
  durdurulmaz.
- **Ne yapabilir.** `dpkg --configure -a`, sonra hâlâ yarım kalan varsa tek bir
  `apt-get install --fix-broken --no-remove`; var olan ayar dosyaları korunur.
  `reinstreq` işaretlileri yeniden kurabilir ve yarım kalan bir paket gerektirdiği
  için sunucuda olmayan paketleri kurabilir. Bir paketi kaldıracak ya da kurulu
  başka bir paketi değiştirecek benzetim, işi apt başlamadan durdurur; yanıt
  bunları adlandırır.
- **Kapalı program kapalı kalır.** Hiç ayarlanmamış program, kurulumun kendi
  işaretiyle maskeli tutulur; paketi onu dağıtımın ayarlarıyla açamaz. Eksik bir
  paketle gelen program da apt başlamadan aynı biçimde tutulur; tutulamazsa apt
  başlamaz.
- **Kurtarma.** Ortada bir elektrik kesintisi ya da yeniden başlatmadan sonra
  satır yalnız okuyarak sonuçlandırılır (yarım kalan yok, hâlâ yarım,
  bilinmiyor); hiçbir şey kendiliğinden yeniden başlamaz, aynı düğme geriye
  kalanı yapar.
- **Şema ya da sürüm geçişi.** Yok: `service_operations` içinde yeni bir tür
  değeri; yeni kayıt yok.
- **Kanıt.** `cmd/agent/package_finish_test.go`,
  `cmd/panel/package_finish_handlers_test.go`,
  `web/tests/package-finish.test.mjs`; yerine konmuş dpkg ve apt ile bileşen testleri. İki
  komutun kendisi, gerçek kesintilerden sonra atılacak bir Debian 13'te gerçek apt
  ve dpkg ile çalıştı.
- **Açık.** Gerçek bir sunucuda henüz gösterilmedi. DNS sunucusunun birimleri
  maskeliyken ölen Agent o maskeyi bırakır: kapalıdır, açık değil. Yarıda
  kesilen bir kaldırma için ve kaynaklardaki sürümü ilerlemiş eksik bir paketin
  kurulması kurulu bir paketi değiştirecekse, sahip yine sunucuda işlem yapar. Kapalı tutulan bir FTP ya da Exim paketi bileşen yeniden kurulunca
  açılır; ilk kurulum, kurulu gördüğü bileşen için bunu yapmaz. **Hiçbir P0 işi
  kapanmaz.**

### Dal fix/recheck-setup (elektrik kesintisinden sonraki başlangıç Agent'ın kararını bekler; kapalı tutulan posta programlarını kendi adımları açar; yarım paket ayrı bir durumdur; şema değişmez; ilke 2, 3 ve 4; P0.2; D-024; 2026-12-26)

- **Kusurlar (gerçek sistemde yeniden deneme, 26 Aralık 2026).** Panelin
  başlangıcı kesilen değişikliği Agent karar vermeden bir kez okuyor, sonra
  "kuruluyor"da kalıyordu. **Tamamla** Dovecot'u kapalı tuttuktan sonra kurulum
  süremiyordu. Kurulumun DNS adımı yarım paketleri adlandırmıyordu. Değiştirilmiş
  bir ayar dosyası kurulumu durduruyordu.
- **Şimdi.** Agent "henüz karar verilmedi"yi ayrı bir yanıt olarak verir; panel
  başlangıcını bekletmeden yedi dakika içinde yeniden sorar. Posta adımı kapalı
  tutulan programı ancak programın kendi denetimi panelin ayarlarını kabul
  ettikten sonra açar ve çalıştığını kanıtlar. Her apt kurulumu ve benzetimi,
  sahibin değiştirdiği ayar dosyasını korur.
- **Korunan.** Yarım paket, onu tam isteyen her kanıtta reddedilmeyi sürdürür.
  Bilinmeyen sonuç asla başarı sayılmaz; yeniden sormak, Agent karar verene
  kadar yalnız okur.
- **Kurtarma.** Bekleyiş sırasındaki kesinti aynı bekleyişi yeniden başlatır.
  Programı açmakla başlatmak arasındaki kesinti, zaten kabul edilmiş ayarları
  bırakır.
- **Şema ya da sürüm geçişi.** Yok.
- **Kanıt.** `cmd/agent`, `cmd/panel` ve `web/tests` içindeki bileşen testleri.
- **Açık.** Henüz gerçek sunucuda gösterilmedi. Kesilen bir başlangıcın sertifika
  temizliği ve site dosyalarının yeniden yazılması yalnız sonraki başlangıçta
  çalışır. **Hiçbir P0 işi kapanmadı.**

### Dal fix/beta12-corrections, yeniden deneme düzeltmeleri (bir paketin içindeki elektrik kesintisinden sonra Tamamla ve kesilen değişiklik; güncellemenin son denetimleri kısa bir paket komutunu bekler; şema değişmez; ilke 2, 3 ve 4; P0.2; D-024; 2026-12-27)

- **Kusurlar (gerçek sistemde yeniden deneme, 26 Aralık 2026).** Elektrik, DNS
  sunucusunun paketi açılırken kesildi. Panelin başlangıcı değişikliğe karar
  veremeyip bileşen değişikliklerini, onlarla birlikte durumu açacak tek şey
  olan **Tamamla**'yı da kapattı ve panelin yeniden başlatılmasını istedi. Yeni
  paneli zaten yanıt veren bir güncelleme, kontrollü başlatmalardan sonraki tek
  sorusu kısa bir paket komutuna rastladığı için durdu; kayıt Agent'ın defterini
  suçladı. Kurulum planı başka bir yazım sürerken kaydedilemedi; geri alınan DNS
  adımı Tamamla'yı sunmadı.
- **Şimdi, başlangıç.** Tamamla kapalı durumdan üç koşulda geçer: durum başarısız
  başlangıç kurtarmasından gelir, Agent o anda yarım paket adlandırır, Agent'ta ve
  panelde başka işlem yoktur. Sınırlı bir arka plan sorusu yalnız okur; paketler
  tamamlanınca, sahibin kendi komutundan sonra da, panel aynı başlangıç
  uzlaştırmasını yeniden çalıştırır ve durum ancak o sonuna vardığında açılır.
- **Şimdi, güncelleme.** Sürüm kilidi altındaki boşta denetimi, tek nedeni paket
  etkinliğiyse 75 ile biter; öteki her şey bundan önce kanıtlanmıştır. Kontrollü
  başlatmadan sonra güncelleme, geri alma ve iki sonlandırıcı yalnız bu durumda
  bütün denetimi yeniden ister; bir çalışmada toplam 60 saniye. Duruş ve kayıt
  denetimin kendi nedenini taşır.
- **Korunan.** Öteki bütün işlemler kapalı kalır. Geri alınmış DNS değişikliğinin
  kanıtı değişmez. Uzlaştırılmış yazımdan sonraki hata asla yinelenmez. Etkin ya da
  okunamayan defter hemen reddedilir. Hiçbir süreç paket denetiminden muaf değildir;
  önceki sorudan hiçbir şey hatırlanmaz. 75'i bilmeyen eski denetleyici önceki gibi
  hemen reddeder.
- **Kurtarma.** Soru sırasındaki yeniden başlatma, soruyu aynı kanıttan yeniden
  başlatır. Kesilen bir Tamamla önce sonuçlandırılır ve yeniden basılabilir.
  Sınırda duran güncelleme bekleyen işaretini korur; otomatik kurtarma tamamlar.
- **Şema ya da sürüm geçişi.** Yok.
- **Kanıt.** `cmd/panel`, `cmd/agent` ve `web/tests` içindeki bileşen testleri;
  `deploy/test-idle-after-start-wait.sh`; `TestRecoveryAgentCheckerStandalone`
  içinde çalışan bir `apt-get -s` yanında gerçek denetleyici.
- **Açık.** Henüz gerçek sunucuda gösterilmedi. Panel en çok bir gün okur; sonra
  Tamamla ya da yeniden başlatma yeniden sorar. **Hiçbir P0 işi kapanmadı.**
