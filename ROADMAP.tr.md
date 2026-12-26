# CelikPanel Yol Haritası

*Son güncelleme: 25 Kasım 2026 · [English](ROADMAP.md)*

---

## Anayasa — Her Kararın Süzgeci

Her özellik, commit ve tasarım kararı bu gereksinimleri karşılamalıdır.
Bunlar mevcut uygulamanın karşıladığı iddiası değil, bağlayıcı yükümlülüklerdir.
[Dayanıklı çalışma sözleşmesi ve kaynak incelemesi](docs/RESILIENCE-CONTRACT.tr.md),
açık P0 işlerini, uygulama sırasını ve kapatılmaları için gereken kanıtı kaydeder (D-025).

### 1. Güvenlik ve sunucu sahibinin yetkisi
- Yönetim erişiminde kimlik doğrula; her eylemi ilgili kaynaklar için yetkilendir. En az yetki, yerel kimlik doğrulamalı IPC, parametreli SQL ve gizli değerler için `crypto/rand` kullan.
- Root yetkisi olmayan Panel ile ayrıcalıklı Agent ayrı kalır. Normal ayrıcalıklı otomasyon yetkili Agent API'sini kullanır; desteklenen kullanıcı kurtarmasının ayrı ve dar bir sözleşmesi vardır. Yapay zekâ planlayıcısı veya kurtarma ekranı sınırsız root çalıştırma yetkisi kazanmaz.
- Sunucu sahibi hizmetleri kendi araçlarıyla yönetebilir. Sahibinin değişikliklerini algıla ve açıkça uzlaştır; önbellekteki hedefe uydurmak için sessizce üzerlerine yazma (D-022).
- Kanıt belirsizse ilgili güvensiz değişikliği engelle. Doğrulanmamış yetki vermeden, kimlik doğrulamalı tanı ve desteklenen kurtarma erişimini koru.

### 2. Süreklilik ve kurtarılabilirlik
- Panel kesintisi, lisans kaybı veya panelin kaldırılması; barındırılan işleri ve hizmetlerin kendi yenileme, zamanlama ve açılış mekanizmalarını durdurmamalıdır. Bağımsızlık iddiasından önce kalan bağımlılıklar giderilip sınanmalıdır.
- Her değişiklik; etkilenen kaynakları, salt-okur ön kontrolü, kalıcı kontrol noktalarını, sınırlı tekrar/kurtarmayı ve sonuç kanıtını tanımlar. İzin veya sahiplik normalleştirmesi de değişikliktir.
- Aday sürüm, normal Agent, uygulama şema geçişi veya lisans doğrulayıcı çalışmadığında kurtarma kullanılabilir kalmalıdır. Karışık ya da doğrulanmamış uygulama durumu normal yönetimi engelleyebilir; bağımsız kurtarma yolunu ortadan kaldıramaz.
- Aday sürüm ve kurtarma uyumluluğu doğrulanana kadar son doğrulanmış kullanılabilir durum ile kurtarma malzemesi korunur. Temizlik bu kanıttan sonra gelir.
- Otomatik onarım, kabul edilen işlemin kuralları belli ve tekrarlandığında ek etki yaratmayan devamı veya telafisidir. Eksik kanıt uydurmaz, sahibinin sonraki değişikliklerini geri almaz, doğrulamayı atlamaz veya sonucu belirsiz ikinci bir değişiklik başlatmaz.

### 3. Gerçeği yansıtan durum ve ortak sözleşmeler
- Sahibin niyeti, yetki, yayımlanmış yapılandırma, gözlem, yürütme, doğrulama ve kurtarma ayrı tutulur. Bilinmeyen; yok, başarısız, süresi dolmuş veya tamamlanmış değildir.
- Her kalıcı çıktının sürümlü tek bir üretim/okuma/geri yükleme sözleşmesi ve açık desteklenen geçişleri vardır. Kanıt rolüne göre karşılaştırılır; geçerli yayımlama kaydın yalnız bir bölümünü ilerletiyorsa bütün kayıt eşitliği aranmaz.
- Tamamlanmış kurulum adımı geçmiş yürütmenin kanıtıdır; güncel sağlık kanıtı değildir. Mevcut neden, sorumlu kişi, sonraki eylem ve aynı işlemin nasıl süreceği açıklanır (D-024).
- Tarayıcı yetkili işlem durumunu gözlemler. Yenileme, yeniden bağlanma ve zaman aşımı ikinci işi yetkilendirmez veya tamamlanma anlamına gelmez.

### 4. Sadelik
- Her olağan işin kullanıcı için tek ve açık yolu olur. Tarayıcı ile desteklenen kullanıcı kurtarması aynı işlem sözleşmesini paylaşır; tek ekran, kurtarmanın tek arıza noktası olamaz.
- Özellik somut kullanıcı ihtiyacı için eklenir. Kabul edilen kapsam içinde güvenli varsayılanlar kullanılır; gelişmiş seçimler gerektiğinde gösterilir.
- Kullanılmayan hizmetlerin özel menüleri arayüzü doldurmaz. Kullanıcının işi tamamlamasına yardımcı olan kurulum keşfi, gerçek çakışmalar ve kurtarma eylemleri görünür kalır.
- Olağan işler panelden yapılabilmelidir. Sahibin kendi araçlarıyla yönetimi ve kurtarması desteklenir; elle kurtarma, kurtarmayı yasaklama gerekçesi değil otomasyon açığının kanıtıdır.

### 5. Kanıtla ölçülen hız
- API yanıtında 100 ms altı, hızlı arayüz tepkisi ve asgari kurulumda 60 saniye hedefleri korunur. Bir hedefin karşılandığı söylenmeden ölçülen platform ve kapsam kaydedilir.
- Çalışma ortamı küçük tutulur. Mevcut Panel/Agent yetki ayrımı, hizmetlerin kendi yaşam döngüsü ve bağımsız kurtarma mekanizması tek binary söyleminden önce gelir.
- Hız; doğrulamayı, kurtarılabilir kontrol noktalarını veya arıza testlerini atlamayı haklı çıkarmaz.

### 6. Esneklik ve bağımsızlık
- Türleri belirli API'ler, modüler hizmetler ve standart protokoller kullanılır; isteğe bağlı otomasyon, hizmetin çalışmasından ayrıdır.
- Yedekler ve dışa aktarımlar standart biçimdedir. Yönetim yazılımı sahibinin verisinin sahibi olamaz veya veriyi rehin tutamaz.
- Standart DNS çoğaltması karşı tarafta panel veya lisans gerektirmez. Ayrı yetkilendirilen uzaktan kayıt yönetimi isteğe bağlıdır.
- Kurulu panel güncellemelerini yalnız kullanıcı CelikPanel'in güncelleme ekranından başlatır. Yayınlama, tanı ve desteklenen geri alma asistana kurulum izni vermez.

### Dürüstlük ve sürüm kabul kuralı

Test, güvenlik incelemesi ve dokümantasyon gereklidir. Yaşam döngüsü desteği ayrıca
geçici ve gerçek sistem hizmetleri kullanan ortamlarda eksiksiz arıza geçiş kanıtı
ister: gerçek önceki sürüm durumu, başarısız güncelleme, fiilen otomatik geri yükleme,
kurtarmanın kesilmesi/yeniden başlatma, sahibin değişikliklerinin korunması,
yönetim kurtarması ve hizmet kontrolleri. Bileşen testleri, taklit servis yöneticisi
ve tek başına başarılı kurulum bu sözleşmeyi kanıtlamaz.

Her yaşam döngüsü değişikliği; etkilenen ilkeyi, şema/sürüm geçişini, kurtarma
davranışını ve kabul kanıtını adlandırır. Ölçülmemiş veya sonucu belirsiz işler
açık kalır. Dar kapsamlı bir olay düzeltmesi sınırları belirtilerek yayımlanabilir;
bu, temel P0 işlerini kapatmaz veya ilgisiz özellik genişlemesini haklı çıkarmaz.
Dayanıklı çalışma iddiasından önce D-025'in kabul matrisi uygulanıp geçmelidir.
Sistemin mümkün olan her arızayı kendiliğinden gidereceği vaat edilmez.


---

## Önümüzdeki Yol — 7 Kasım 2026

Bu bölüm bundan sonra ne yapılacağını tek yerde toplar. Aşağıdaki eski
"Neredeyiz" ve sürüm bölümleri tarihsel kayıttır; sıra ve öncelik için bu
bölüm geçerlidir. Sürüm numaraları hedeftir: her sürüm laboratuvar turunu
geçmeden yayımlanmaz, bitmeyen iş sürümü bekletmez, bir sonrakine kalır ve
bu bölümde öyle yazılır.

### Neredeyiz

- **Son sürüm:** v0.1.0-beta.11 (satır 104), 26 Aralık 2026'da yayımlandı:
  yayımlanmış beta.10 üzerine sıradan bir güncelleme (`release/beta11`
  dalından açılan sürüm PR'ı #568); yanında birkaç iyileştirme olan bir
  düzeltme sürümü. WireGuard Ubuntu 26.04'e kurulabilir ve kullanıcıları
  değiştirilebilir; çalışan VPN'e dokunmadan başarısız olan bir VPN
  değişikliği artık sunucuyu tutmaz; yanlış giriş denemeleri kullanıcı adı
  başına her yerden sayılır, 15 dakikada on denemeden sonra 15 dakika
  bekletilir, daha önce giriş yapmış tarayıcının kendi sayımı vardır; alan
  adları listesi alt alan adlarını alan adının altında gösterir; "Servis
  planları" artık "Müşteri planları"dır; lisans metni lisansların
  ücretsiz olduğunu söyler. Panelin veritabanı düzeni değişmez (şema 91);
  tamamlanmış bir güncelleme geri alınmaz. Yeni kurulmuş bir sunucuya ya da
  beta.10 çalıştıran bir sunucunun güncelleme ekranından sahibi tarafından
  kurulur. Ubuntu 26.04'te denendi; denemede Debian 13 yoktu. Neyin
  denetlendiği notlardadır
  ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-beta.11.tr.md)). Önceki
  betaların bilinen sınırları, beta.11'in notları başka söylemedikçe sürer
  ([beta.1'in notları](docs/RELEASE-NOTES-v0.1.0-beta.1.tr.md),
  [beta.3'ün notları](docs/RELEASE-NOTES-v0.1.0-beta.3.tr.md),
  [beta.4'ün notları](docs/RELEASE-NOTES-v0.1.0-beta.4.tr.md),
  [beta.5'in notları](docs/RELEASE-NOTES-v0.1.0-beta.5.tr.md),
  [beta.6'nın notları](docs/RELEASE-NOTES-v0.1.0-beta.6.tr.md),
  [beta.7'nin notları](docs/RELEASE-NOTES-v0.1.0-beta.7.tr.md),
  [beta.8'in notları](docs/RELEASE-NOTES-v0.1.0-beta.8.tr.md),
  [beta.9'un notları](docs/RELEASE-NOTES-v0.1.0-beta.9.tr.md),
  [beta.10'un notları](docs/RELEASE-NOTES-v0.1.0-beta.10.tr.md)).
- **Sahibin 23 Kasım 2026'da ürünle ilgili kararları:** herkese açık site ve
  sürüm notları ürünün ne olduğunu ve ne yaptığını söyler, iç soruları ya da
  süreci asla söylemez, ürünün sınırlarını sade sözlerle yazar; lisans
  koşulları D-047'de değiştirildiği gibidir (`docs/DECISIONS.tr.md`).
- **Sahip, site hakkında, 23 Kasım 2026:** teknik bilgi sayfası tasarımını
  onayladı ve "yayınla" dedi; düzeltilen bir sorunun düzeltildi olarak
  göründüğü bir hata bildirimi bölümü ve sürümlere göre değişiklik listesi
  istedi. Site ikisini de depodan üretilen sabit sayfalar olarak gösterir.
  Bildirim formu (siteden ve panellerden gönderilen bildirimler) ile üyelik
  ve abonelik hizmeti kendi yollarıdır (PR #361; önce Stripe); site yalnız
  bugün var olanı söyler.
- **Sahibin 23 Kasım 2026 yönü:** "üründe bilinen güvenlik açığı olmamalı" ve
  "ilk beta bir an önce". Bu yüzden müşteri ayırma dilimleri ilk betadan önce
  ZORUNLUDUR ve artık onun onayını beklemez: R1 (PR #348), R2a (PR #349) ve
  R2b (PR #353) kendi dallarında yapıldı ve incelendi; her biri bağımsız
  incelemelerinden ve kendi laboratuvar denemesinden sonra kendi sürümü
  olarak, birer birer çıkar ve her biri sahibe sade sözlerle anlatılır
  (her güncellemeyi kendisi kurar); R3 güncellemeden sonra oluşturulan PHP
  siteleri için yapıldı ve alpha.157'de yayımlandı; R4'ün ilk kısmı (web
  sitelerinin kendi sunucularında nelere ulaşabileceği, PR #401) yapıldı ve
  alpha.162'de yayımlandı, öteki kısmı (diğer sitelerin hesap adları bir
  sitenin kendi koduna görünmez) beta.1'de yayımlandı (PR #466 ve PR #482,
  sürüm PR'ı #475 ile taşındı; kalanlar notlarının bilinen sınırlarındadır). R1
  alpha.147'de yayımlandı; R2a alpha.148'de yayımlandı; bir düzeltme turu olan alpha.149 yayımlandı;
  D-048'in kendiliğinden taşımasıyla birlikte sürüm PR'ı #376'ya katılan R2b
  (PR #353) alpha.150'de yayımlandı. İlk betadan
  önceki bilinen güvenlik açıklarının tek listesi aşağıda tutulur
  ("alpha.145'ten sonraki plan").
- **Sahibin sunucuları:** son salt-okur doğrulamada (22 Kasım 2026)
  Frankfurt ve Boston alpha.144'teydi. Onları yalnız sahip, panelin kendi
  güncelleme ekranından günceller.
- **Laboratuvar kapsamı:** alpha.142 bir laboratuvar sunucusu çiftinde
  (Debian 13 ve Ubuntu 24.04, 21 Kasım 2026) bir denemeden ağır hatasız
  geçti; dört bulgusu alpha.143'te düzeltildi. alpha.143 aynı çiftte
  iki denemeden geçti (21–22 Kasım 2026): ikisinde de ağır hata yok;
  birinci denemenin beş kusuru son kodda düzeltildi, altı bulgusu alpha.144'te
  düzeltildi. alpha.144 aynı çiftte, web postası adresli ilk deneme
  olan bir denemeden geçti (22 Kasım 2026): ağır hata yok; üç bulgusu
  alpha.145'te düzeltildi. alpha.145 aynı çiftte bir denemeden geçti (23
  Kasım 2026): ağır hata yok; karşılaştığı sınır bilinen sınır olarak
  yazıldı. alpha.146 (site) aynı çiftte bir denemeden geçti (23 Kasım
  2026): ağır hata yok. alpha.147 aynı çiftte bir denemeden geçti (24
  Kasım 2026): ağır hata yok; karşılaştıkları bilinen sınır olarak
  yazıldı. alpha.148 aynı çiftte bir denemeden geçti (25 Kasım 2026):
  sınırlar, taşıma ve giriş çerezi düzeltmeleri çalıştı; karşılaştıkları
  bilinen sınır olarak yazıldı. alpha.149 aynı çiftte bir denemeden geçti
  (26 Kasım 2026): güncellemeler, başarısız bir güncellemenin geri dönüşü,
  veritabanı retleri ve sınırları ve taşıma çalıştı; karşılaştıkları
  bilinen sınır olarak yazıldı. alpha.150 aynı çiftte bir denemeden geçti
  (28 Kasım 2026): güncellemeler, her sitenin kendiliğinden sınırlarının
  içine taşınması, güncellemeler ve duruşlar boyunca zamanlanmış görevler
  ve başarısız bir güncellemenin geri dönüşü çalıştı; karşılaştıkları
  bilinen sınır olarak yazıldı. alpha.151 aynı çiftte bir denemeden geçti
  (29 Kasım 2026): düzeltilmiş zamanlayıcıyla hiçbir yeniden başlatmada bir
  başlatma atlanmadı ve zaten yarı açılmış bir sunucuda sahibin çıkış yolu
  Debian 13'te çalıştı; karşılaştıkları bilinen sınır olarak yazıldı.
  alpha.152 aynı çiftte bir denemeden geçti (30 Kasım 2026): iki
  güncelleme de kendiliğinden bitti ve kimsenin girişini kapatmadı,
  konulmuş bir çerez ikisinde de hiçbir şey yazılmadan reddedildi;
  karşılaştıkları bilinen sınır olarak yazıldı.
  alpha.153 aynı çiftte iki turdan geçti (30 Kasım ve 1 Aralık 2026): ilki,
  sürümde düzeltilen iki kusurda durdu; ikincisinde iki güncelleme de
  kendiliğinden bitti ve kimsenin girişini kapatmadı, veritabanı araçları
  1924 numaralı porttan çalıştı ve 465 ile 587 numaralı portlarda hiçbir
  posta gönderimi kaybolmadı; karşılaştıkları bilinen sınır olarak yazıldı.
  alpha.154 aynı çiftte tek turdan geçti (1 Aralık 2026): iki güncelleme de
  kendiliğinden bitti ve kimsenin girişini kapatmadı, panelin çerezi tek
  başına denendiği her yerde reddedildi, yolda çıkarılan bir giriş anahtarı
  döngü olmadan nedeniyle bitti ve MariaDB'nin ana makine adı çözümlemesi
  kapalı bir sunucuda panelden MariaDB veritabanları oluşturuldu;
  karşılaştıkları bilinen sınır olarak yazıldı.
  alpha.155 aynı çiftte tek turdan geçti (2 Aralık 2026): iki güncelleme de
  kendiliğinden bitti ve kimsenin girişini kapatmadı, dokunulmayan bir
  veritabanı aracı penceresi boşta kalma ayarıyla kapanırken tıklayan, yazan
  ya da kaydıran kişiler girişli kaldı, araçların sayfaları (bir tablonun
  adında Türkçe büyük harfler varken de) bozulmadı ve kapanan her pencere
  nedenini söyledi; karşılaştıkları bilinen sınır olarak yazıldı.
  alpha.141'in
  bulguları taşınanlar listesinde; şablonları SQL_ASCII olan bir
  PostgreSQL sunucusu hâlâ denetlenmedi (hiçbir laboratuvar sunucusunda
  yok). Hiçbir denemenin bakmadığı işler sürüm notlarında yazılı.

### Çalışma kuralları (değişmez)

- Kurulu paneli yalnız sahip, panelin kendi güncelleme ekranından günceller.
- Güvenlik ve kararlılık her zaman önce gelir; yalnız dağıtımın resmî
  paketleri kullanılır.
- Her yeni özellik laboratuvarda, sahibin yazdığı kurulum ve güncelleme
  yolundan uçtan uca denenir; denenmeyen kısım sürüm notunda açıkça yazılır.
- Her işlemde ilerleme adımları, sorun ve çözümü birlikte, tarayıcı penceresi
  yok, listeler kendiliğinden yenilenir, ekranlar sade kalır.
- Sunucu sahibi panel olmadan da hizmetlerini çalıştırabilir.

### Sıradaki sürümler

**alpha.133 — Görünürlüğe göre veritabanı listesi, yerine taşınan sunucu işleri, içeriğine göre boyutlanan alanlar (13 Kasım 2026'da yayımlandı)**
Bkz. satır 56.

**alpha.134 — Sertifikanın neyi koruduğu, site yedeğinde program, tam adlı veritabanı hakları (14 Kasım 2026'da yayımlandı)**
Üç işlik küçük bir sürüm (sahip, 13 Kasım 2026). Bkz. satır 57.
1. Sitenin sertifikası neyi koruduğunu söyler: sitenin ve postasının her adı, ne zamana kadar
   korunduğu ya da neden korunmadığı. Yeni sertifika, `mail.<alan adı>` bu sunucuyu
   gösteriyorsa onu da kapsar; bu adı içermeyen mevcut sertifika eksiği ve tek basışlık
   çözümü gösterir.
2. Site yedeği sitenin programını, Python uygulamasını ve hizmet uygulaması verisini içerir.
3. MariaDB hakları tam olarak tek bir veritabanı adına verilir, mevcutlar dönüştürülür; silinen
   bir veritabanını anan her hak her hesaptan ve rolden kaldırılır.

**alpha.135 — Alan adı silme ve geride bıraktıkları, posta kutusu satırları (15 Kasım 2026'da yayımlandı)**
İki işlik küçük bir sürüm (sahip: küçük sürümler). Bkz. satır 58.
1. Alan adı silinirken veritabanlarına ne olacağı sorulur ve geride kalanlar temizlenir; postası
   ve yedekleri, silinen posta kutusunun postası Bakım'daki tek listede 30 gün tutulur.
2. Her posta kutusu için web postası bağlantısı; gönderim sınırları kutunun satırında tek satır;
   önceki bir kutunun postası üzerine açılan kutu önce o postayı saklamaya alır.

**alpha.136 — Ana makine kilidi denetimi (15 Kasım 2026'da yayımlandı)**
Tek başına çıkan bir dayanıklılık düzeltmesi (sahip, 15 Kasım 2026). Bkz. satır 59.
1. Ana makine kilidinin boşta denetimi, yoğun bir sunucuda bir değişiklik kilidi tutarken "boşta"
   diyebiliyordu: `/proc/locks`'u parça parça okuyordu ve başka kilitler alınıp bırakılırken
   kilidi tutanı kaçırabiliyordu (CI'da `TestHoldersNameAnotherProcess` testinin ara sıra
   başarısız olmasıyla görüldü; kusur alpha.113'ten beri her sürümde var). Artık "boşta" demeden önce
   süreç başına tam bir okumayla doğrular; kilitler hızla alınıp bırakılırken çalışan bir
   gerileme testi eklendi.

**alpha.137 — Güncelleme kısa bir paket işini bekler (19 Kasım 2026'da yayımlandı)**
İki işlik küçük bir sürüm (alpha.136 laboratuvarı). Bkz. satır 60.
1. Ubuntu'da ilk güncelleme basışı, hiçbir şey paket değiştirmezken "paket yöneticisi meşguldü"
   diyerek durabiliyordu: güncellemenin hizmet tanımlarını kendi yeniden yüklemesi sistemin
   günlük paket denetimini başlatabiliyor, güncellemenin sınırlı beklemesi de hiç beklemeyen bir
   denetimden sonra çalışıyordu. Bekleme artık önce gelir ve neyi beklediğini söyler; günlük paket
   denetimi ilk adımından tanınır; paketler gerçekten değişirken güncelleme yine hiç ilerlemez.
2. Paket yöneticisi taraması okurken sona eren bir süreç, denetimin reddetmesine yol açmak yerine
   gitmiş sayılır (bin denetimde bir kadar).
3. alpha.137 laboratuvarından: basıştan yedi saniye sonra başlayan bir paket kurulumu, kurtarma
   aracının kendi denetiminin güncellemeyi "preparation is unconfirmed" diyerek durdurmasına yol
   açtı; hiçbir şey değişmemişti ama sayfa güncelleme düğmesi olmadan kilitli kaldı. Güncelleme
   artık bir şey hazırlamadan önce bekler, kurtarma aracının değişiklikten önce hâlâ meşgul bulduğu
   sunucu her zamanki değişiklik yapmadan "paket yöneticisi meşgul" duruşudur, bu duruşu gösteren
   sayfa kapatılıp güncelleme yeniden başlatılabilir (önceki bir sürümde kilitli kalmış sayfa başka
   bir tarayıcıdan açılır).

**alpha.138 — Programlar kendi bölümünde, bir program asla elinden alınmaz, her posta kutusunun ayarları (19 Kasım 2026'da yayımlandı)**
İki işlik küçük bir sürüm (sahip, 19 Kasım 2026). Bkz. satır 61.
1. Bir alan adının programları ve yapay zekâ uygulamaları Site'ın hemen ardında kendi bölümünde,
   Programlar'da; eski bağlantılar onu orada açar. İçinde yapılabilecek bir şey olduğunda
   gösterilir; bir alan adının tuttuğu her şey (bir program ya da uygulama kaydı) plan ya da site
   türü ne derse desin orada kaldırılabileceği yerde gösterilir.
2. Bir program ile bir yapay zekâ uygulaması artık birbirinin alan adını almaz: sunucu, bir
   programın kullandığı alan adında yapay zekâ uygulamasının kurulmasını ya da güncellenmesini ve
   bir yapay zekâ uygulamasının kullandığı alan adında programın yayına alınmasını reddeder; sayfa
   bunları sunmaz.
3. Her posta kutusu bağlantı bilgilerini gösterir (Diğer → Bağlantı bilgileri…), Tümünü kopyala
   ile ve parola asla olmadan; posta programlarına, alt alan adları ve web sitesi olmayan alan
   adları için de, bu sunucunun gerçekten sunduğu posta adı verilir.
4. Dört stil Celik, Gök, Orman ve Kehribar (sahip, 20 Kasım 2026: hiçbir stil başka bir firmanın
   ürün adını taşımaz); daha önce seçilen stil korunur.

**alpha.139 — Ana DNS sunucusu doğru yanıt verir, web postasının kaydı için "Ekle…" (20 Kasım 2026'da yayımlandı)**
İki işlik küçük bir sürüm (alpha.135 laboratuvarı). Bkz. satır 62.
1. Bir yedek DNS sunucusunun ana DNS sunucusundan ana makine kaydı isteği zamanında doğru yanıt
   alır: ana alan adının altında başka bir yerdeki bir müşteri bölgesi onu artık reddettirmez, bir
   ret bir kaydın mı çakıştığını yoksa bölgenin kendisinin mi gözden geçirilmesi gerektiğini
   söyler, ana sunucu DNS kilitlerini yalnız kısa süre bekler ve sonra "meşgul, hiçbir şey
   eklenmedi" der, hiçbir şey eklemeyen her yanıt orada bir günlük satırı ve denetim kaydı bırakır.
2. Bir çiftin yedek DNS sunucusunda web postası adres denetiminde "Kopyala"nın yanındaki "Ekle…"
   ana DNS sunucusundan web postasının kaydını eklemesini ister: adımlarıyla, her yanıt için doğru
   bir sonla, "zamanında yanıt yok"tan sonra güvenli tek bir kendiliğinden yeniden soruşla ve
   meşgul ya da bilinmiyor sonrası "Yeniden sor" ile.
3. Kurulum incelemesinin bölge geneli kuralı (değişmedi) incelemede ve katılmada kendi nedeniyle
   söylenir, bir kayıt çakışması ya da katılan sunucunun adları olarak değil; panel portu kartı
   başka hiçbir firmanın ürününü anmaz.

**alpha.140 — Veritabanı bir kez silinir, bekleyen silme bunu söyler, yapay zekâ uygulamaları neyin eksik olduğunu söyler (20 Kasım 2026'da yayımlandı)**
Taşınan dört işin küçük düzeltme sürümü. Bkz. satır 63.
1. Veritabanı silme, silinmesi istenen veritabanını bir kez siler: ilk silmeden önce veritabanının
   motordaki kimliğini saklar; yanıtı kaybolan, yarıda duran ya da bir adımı bitmeyen silmeden sonraki
   basış, arada aynı adla açılmış bir veritabanını asla silmez; kimlik bilinmiyorsa ayırt edemediği
   hiçbir şeyi silmez ve kimin ne yapacağını söyler. Alan adının veritabanlarını silen alan adı silme
   için de aynısı geçerli.
2. Yedek DNS sunucusunu bekleyen bir alan adı silmenin hemen ardından durum, beklediğini ve
   kendiliğinden biteceğini söyler; liste kendiliğinden boşalır.
3. Web postasının kaydı için "Ekle…"nin meşgul sonunda ilk adım, ana DNS sunucusunun yanıt verdiğini
   gösterir.
4. Bir yapay zekâ ya da otomasyon uygulamasının "henüz kurulamaz" satırı, uygulamanın neye ihtiyaç
   duyduğunu, bu sunucuda ne olduğunu ve sonraki adımı okuyanın dilinde söyler; yöneticinin eylemi
   Bileşenler → Node.js'i ya da Bileşenler → Python'u açar; Node.js için genel kurulum isteği hiçbir
   şey sıraya girmeden reddedilir; sunucunun işletim sisteminin çalıştıramadığı bir uygulama
   müşterilere ve bayilere gösterilmez, sunulamaz.

**alpha.141 — Geri yükleme veritabanı sahibinin haklarıyla çalışır, PostgreSQL veritabanları UTF-8'dir ve başka hesaplara kapalıdır, Open WebUI geri çekildi (20 Kasım 2026'da yayımlandı)**
Bir güvenlik sürümü (sahip, 20 Kasım 2026). Bkz. satır 64.
1. Bir yedekten, kopyadan ya da içe aktarmadan gelen SQL, kabuğa ulaşamayan bir istemciyle
   veritabanı sahibinin haklarıyla çalışır; yöneticinin bir müşterinin veritabanındaki PostgreSQL
   oturumları o müşterinin işlevlerini artık çalıştırmaz.
2. Panelin oluşturduğu PostgreSQL veritabanları UTF-8'dir ve başka hesaplara kapalıdır; veritabanı
   kartı her veritabanının metin kodlamasını ve UTF-8 olmayan bir veritabanı için çıkış yolunu
   söyler.
3. Open WebUI katalogdan çıkarıldı; bir alan adının zaten tuttuğu kurulum çalışmayı sürdürür ve
   kaldırılabilir.

**alpha.142 — Kimse başka bir hesabın adlarını, portlarını ya da dosyalarını alamaz (21 Kasım 2026'da yayımlandı)**
Bir güvenlik sürümü (sahip, 20 Kasım 2026). Bkz. satır 65.
1. Bir müşterinin ya da bayinin aboneliği, başka bir hesabın adına ya da sunucunun kendi adlarından
   birine eşit, onun altında ya da üstünde bir ad hiçbir zaman almaz; panel ve veritabanı bunu,
   adı kim tutarsa tutsun tek bir yanıtla reddeder; bir kurulumun zaten tuttuğu adlar "Şu anki
   sorunlar"da listelenir.
2. Sistem hesabı başka bir sitede ya da sistemde olan bir alan adı hiçbir şey yapılmadan
   reddedilir; Agent, bir hesabın adıyla yapılan her şeyden önce ev dizinini kanıtlar.
3. Bir Node.js sitesinin portu 3001-3999 arasından gelir ve hiçbir zaman başka bir sitenin ya da
   sunucunun kendi hizmetlerinin portu olmaz.
4. Web sunucusu bir bağlantıyı yalnız bağlantının sahibinin dosyasına izler; siteye özel
   yapılandırma dosyalarını her hesap okuyamaz; müşteri yönergeleri bu kuralları ya da PHP
   sınırlarını kaldıramaz.

Laboratuvar denetimi bitti (tek deneme, 21 Kasım 2026): ağır hata yok; güncellemeden sonra başka
bir hesabın hiçbir şeyine ulaşılamadı (bağlantı üzerinden dosya, ad, ortak bir sistem hesabı
üzerinden zamanlanmış görev ya da FTP girişi, sunucu portu yok); iki sunucu da kendiliğinden
güncellendi (yaklaşık 1,5 ve 3 dakika), şema 79 → 80 zaten var olan bir çakışmayla uygulandı.
Dört bulgusu alpha.143'e gider.

**alpha.143 — Posta yalnız gönderenin kendi alan adı için imzalanır; eski PostgreSQL veritabanları (22 Kasım 2026'da yayımlandı)**
Bir güvenlik sürümü (sahip, 20 Kasım 2026). Bkz. satır 66.
1. Giden posta yalnız gönderen hesabın kendi alan adı için imzalanır (`security/s3b-mail-signing`,
   PR #346, bağımsız incelemeden sonra `fix/a143-mail`'de düzeltildi): girişle gönderilen posta
   girişin alan adı için imzalanır, 25. port hiç imzalamaz, otomatik yanıt yalnız kutunun kendi
   adreslerinden verilir (önceki yanıtlar ilk açılışta yabancı adresi kaybeder, bir kez söylenir) ve
   site hesapları girişsiz posta teslim edebildiği sürece imza yerinde gösterilmez.
2. alpha.141'den önce açılan PostgreSQL veritabanları başka hesaplara kapatılır
   (`security/s1b-pg-leftovers`, bağımsız incelemeden sonra `fix/a143-pg`'de düzeltildi). Bir
   veritabanını sahiplerinin haklarıyla başka bir PostgreSQL kümesine taşımak bu sürümden çıkarıldı
   (güvenlik dizisi 6. madde).
3. alpha.142 laboratuvarının dört bulgusu (hiçbiri güvenlik ya da veri kaybı değil;
   `fix/a143-lab-corrections`, PR #350): alan adı sunucunun kendi adlarından birinin ya da
   yöneticinin tuttuğu bir adın altında olan bir müşteri onun alt alan adlarını ekleyebilir (böyle
   bir alan adı "Şu anki sorunlar"da hâlâ sunucunun adlarıyla çakışıyor diye listelenir: sahibe
   açık bir soru);
   yöneticinin başka bir hesaba ad yerleştirme reddi o hesabın daha yakın adını söyler;
   uygulaması hatalı durumdaki bir Node.js sitesi tek basışta silinir (önceden: root olarak
   `systemctl reset-failed celikapp-<id>.service`, ardından yeniden Sil); aracının günlüğü,
   sahibin değiştirdiği ve korunan dosya kipini sayar ve adlandırır.

Laboratuvar denemesi bitti (PowerDNS'li Debian 13 ana ve BIND'li Ubuntu 24.04 yedek sunucuda iki
deneme; ikisi de alpha.142 durumundan panelin kendi sayfasıyla güncellendi): ikisinde de ağır hata
yok. Birinci deneme (21–22 Kasım 2026, ilk düzeltme turundan sonraki kod) dört görünüm ve ifade
kusuru ile kalkmayan bir durum buldu; ikinci düzeltme turu bunları düzeltti ve ikinci deneme (22 Kasım
2026, son kod) beşinin de düzeldiğini buldu. Son kodda iki güncelleme de kendiliğinden, her biri
yaklaşık üç dakikada bitti; şema 80 → 81 altı ad kuralıyla, hizmetler yanıt veriyor, yeni hatalı birim
yok. Kanıtlanan: alpha.142'nin kodunda açık olan her yol kapalı (başka bir müşterinin "Kimden"iyle
yapılan giriş yalnız girişin kendi alan adı için imzalanır; 25. port girişsiz imzalanmaz; başka bir
müşterinin adresinden yanıt veren yanıt o adresi ilk açılışta kaybetti, bir kez söylendi ve onu yeniden
kaydetmek kimin olduğu söylenmeden reddedilir); yanıtlar, adlandırdıkları ad gidince aynı istekte
yeniden yazılır, bu yapılamazsa kapatılır ve söylenir; sahibin düzenlediği imza dosyası korunur ve
"Şu anki sorunlar" satırı giriş ayarı dosyaya girince kendiliğinden kalkar; eski PostgreSQL
veritabanları bir gün izlenir (bu arada başka hesaplar hâlâ bağlanabilir), sonra kendiliğinden
kapatılır ve Geri al hemen gösterilir, geri alınan yeniden kapatılmaz, sahibin beklettiği kapatma
yaklaşık yarım dakikada "hiçbir şey değiştirilmedi" diye yanıtlanır ve yeniden gönderilmez; kendi alan
adının içindeki alt alan adı yanıt verir, diğer hesaplar tek ret cümlesini almaya devam eder, hata
veren Node.js sitesi silinir. Altı bulgusu alpha.144'e gider.

**alpha.144 — Web postasının adresi; alpha.143 laboratuvarının düzeltmeleri (22 Kasım 2026'da yayımlandı)**
Küçük bir sürüm (düzeltme şeridi `fix/a144-lab-corrections`, PR #355, sürüm PR'ı). Bkz. satır 67.
1. Güvenlik: web postasının kendi adresi alpha.110'dan beri bir Roundcube eklentisinin klasöründeki
   PHP olmayan her dosyayı veriyor (örneğin bir eklentinin yapılandırmasının bir kopyası) ve
   eklentilerin PHP dosyalarını doğrudan çalıştırıyordu; artık yalnız Roundcube'un giriş noktasını
   çalıştırır ve yalnız sayfalarının yüklediği durağan dosyaları verir. Var olan sunucular aracının
   ilk açılışında düzeltilir (`nginx -t`, yeniden yükleme, başarısızlıkta önceki dosya geri konur);
   sahibin düzenlediği adres dosyası korunur, CelikPanel'in metni yanına konur; korunan bir dosya ya
   da geri alınan bir yeniden yazma "Şu anki sorunlar"da tek satırdır.
2. alpha.143 laboratuvarının altı bulgusu: sayfadan ayrılırken oluşturulan posta kutusu ya da
   kaydedilen otomatik yanıt panel kaydını korur (yollar istek kimliği korumasının işlem
   adımlarıdır); sunucuda kaydı olmadan bulunan posta kutusu açıkça söylenir ve yönetici onu yalnız
   içinde posta yokken, her zaman yeni bir parolayla alabilir; sayfası bırakılan bir PostgreSQL
   kapatması kaybolmuş diye kaydedilmez; başarısız kapatmanın penceresi "Yapılmadı — hiçbir şey
   değiştirilmedi" adımında biter ve nedenin türünü söyler; takma ad ve sertifika retleri sayfanın
   dilinde söylenir; tek veritabanı tekil söylenir.
3. Trafik rakamları her gece günlük döndürmesinden sonra web sunucusunun bir sonraki yeniden
   yüklenmesine dek eksik sayılıyordu (çalışan süreçleri `/var/log/celikpanel` içinden
   geçemiyordu); klasör ilk açılışta bir kez geçilebilir olur, `traffic` klasörü yalnız geçilebilir,
   sahibin seçtiği kip korunur ve adlandırılır.
4. Yeni, küçük: aynı hesabın, DNS'ini bu sunucunun tuttuğu bir alan adının içindeki takma ad o
   bölgede sitenin adres kayıtlarını alır (önceki hiçbir sürüm yapmıyordu); o addaki sahibin kaydı
   asla değiştirilmez ve yanına bir şey eklenmez; bekleyen bir yayın her saat yeniden denenir ve bir
   alan adı silmesini asla durdurmaz. Kendi başına bir alan adı olan takma ad bölge almaz (sahibin
   kararı); önceden oluşturulan takma adlar kaydını kaldırılıp yeniden eklenince alır.

Laboratuvar denemesi bitti (bir deneme, 22 Kasım 2026, PowerDNS'li Debian 13 ana ve BIND'li Ubuntu
24.04 yedek sunucuda; ikisi de alpha.143 durumundan panelin kendi sayfasıyla güncellendi): ağır hata
yok. İki güncelleme de kendiliğinden, her biri yaklaşık bir buçuk dakikada bitti; şema adımı yok (81'de
kalır), yeni hatalı birim yok, güncelleme boyunca siteler ve web postası yanıt verdi (web postası adresi
olan sunucuda web sunucusu bir kez yeniden yüklendi). Kanıtlanan: alpha.143'ün kodunda web postasının
adresi konan bir yedek kopyayı ve metin dosyasını içerikleriyle verdi ve bir eklentinin PHP dosyasını
çalıştırdı; güncellemeden sonra bunlar, bir `config.inc.php.dist`, `composer.json` ve `.sql`/`.log`/`.md`
dosyaları "bulunamadı" yanıtı verir, nokta ile başlayan dosyalar reddedilir; web postasının betikleri,
stilleri, resimleri ve giriş noktası yanıt vermeyi sürdürür; web postası müşteri olarak baştan sona
kullanıldı (oturum açma, listeleme, iki ekli bir ileti, düzenleyici, bir ayar, bir eklentinin ayarları,
kişiler), başarısız istek ya da konsol hatası yok; sahibin düzenlediği adres dosyası birebir korundu,
"Şu anki sorunlar"daki tek satır sahip metni alınca kalktı; başka bir web sunucusu dosyası bozukken
önceki dosya aynen geri kondu ve satır bozuk dosyayı adlandırdı. Posta: sayfadan ayrılırken
oluşturulan posta kutusu ve kaydedilen yanıt kaydedilir; sunucuda kaydı olmadan bulunan posta kutusu
müşteriye açıkça söylenir ve yönetici onu yeni bir parolayla alır (eskisi artık oturum açmaz); içinde
posta olan reddedilir ve parolası korunur; başka bir hesabın alan adı reddedilir ("bulunamadı"). Takma
adlar: iki sunucudan yanıt verdi ve kaldırınca çekildi; sahibin kendi kaydı olduğu gibi bırakıldı;
geçersiz ve yinelenen adlar sayfanın dilinde reddedildi; yedek sunucuya ulaşılamazken takma ad bekledi
ve sunucu dönünce kısa süre sonra yayımlandı. PostgreSQL: sayfası bırakılan kapatma, sahip bir kilit
tutarken de gerçek sonucunu gösterdi ("hiçbir şey değiştirilmedi" ve nedeni); başarısız kapatma
"Yapılmadı — hiçbir şey değiştirilmedi" adımında nedenin türü ve sunucunun tırnak içindeki iletisiyle
biter. Trafik günlükleri: klasör kipleri tasarlandığı gibi, elle konan klasör grubu korundu ve
adlandırıldı, yeni bir sitenin ilk günlüğü kapalı, döndürme dosyası bir kez yeniden yazıldı; bir
sitenin kendi hesabı zorla yapılan bir döndürmeden önce de sonra da başka bir sitenin günlüğünü
okuyamadı ve klasörü listeleyemedi; döndürmeden sonra "Permission denied" satırı yok. Hiçbiri güvenlik
ya da veri kaybı olmayan üç bulgu alpha.145'e gider (aşağıda). Denetlenmeyenler: tekil "Şu anki
sorunlar" satırı (ulaşılamayan durum; testler), sayfası bırakılan Geri al ve Yeniden oku, döndürmeden
sonraki trafik rakamı, yedek sunucuya ulaşılamazken silinen alan adı, abonelik taşımasından sonra takma
ad, sertifikalı takma ad, ikinci sunucuda web postası, veritabanı web araçları, diğer PostgreSQL
sürümleri. Hiçbir P0 işi kapanmadı.

**alpha.145 — Web postasının yerel kapısı kapandı; web postası gönderebilir; alpha.144 laboratuvarının iki görünüm düzeltmesi (23 Kasım 2026'da yayımlandı)**
Küçük bir sürüm (düzeltme şeridi `fix/a145-webmail-send`, PR #357, sürüm PR'ı), iki bağımsız salt-okur
incelemeden sonra düzeltildi. Satır 68'e bakın.
1. Güvenlik: web postasının yerel kapısı (`/run/celikpanel-webmail.sock`, `/run` altında 0666: ağa
   değil, sunucudaki her hesaba açık) alpha.13'ten beri (alpha.1–12'de 127.0.0.1'de) web postasının
   herkese açık klasöründeki her dosyayı (eklenti ve tema klasörleri: eklenti ayarlarının artık
   kopyaları, nokta dosyaları, `composer.json`, SQL dosyaları) veriyor ve eklenti betiklerini
   çalıştırıyordu. Artık yalnız CelikPanel'in kendi denetimlerini yanıtlar (oturum açma sayfası, stil
   dosyaları, PHP denetimi); kurulu sunucular Agent'ın ilk açılışında düzeltilir (`nginx -t`,
   yeniden yükleme, hata olursa önceki dosya geri konur); sahibin değiştirdiği dosya, CelikPanel'in
   metni yanında ve Şu anki sorunlar'da tek satırla korunur.
2. Web postası gönderebilir: hiç gönderemiyordu (gönderim hizmetiyle şifresiz konuşuyordu; hizmet
   girişi yalnız şifreli bağlantıda kabul eder). Şifreleme açık, yalnız 127.0.0.1'e; orada
   sertifikanın adı ve zinciri denetlenmez; başka hiçbir adres için hiçbir şey gevşetilmez. İlk
   açılışta kendiliğinden düzeltilir; sahibin değiştirdiği yapılandırma CelikPanel'in metni yanında ve
   Şu anki sorunlar'da tek satırla korunur; CelikPanel'in yeniden yazamadığı kendi önceki metni,
   nedeni giderip Agent'ı yeniden başlatmayı söyler; web postası gönderemezken Webmail kartı
   "doğrulanmış" demez.
3. alpha.144 laboratuvarının iki görünüm bulgusu: takma adın beklemesi bölgesi yayımlanınca
   (bekletilen ya da bekleyen yayın) biter ve bölgenin uyarısı değişikliği yeniden yapmayı istemez;
   PostgreSQL kapatma penceresinin başlığı sonucu söyler.

Laboratuvar denetimi: yapıldı (tek deneme, 23 Kasım 2026 UTC 05:21 ile yaklaşık 06:50 arası; posta ve
web postasının kendi adresi olan PowerDNS'li Debian 13 ana sunucu ile BIND'li Ubuntu 24.04 yedek
sunucu, ikisi de alpha.144'ün kodundan panelin kendi sayfasıyla `e10c2ddb6`'ya, laboratuvara özel
alpha.153 etiketiyle güncellendi): ağır hata yok. İki güncelleme kendiliğinden (yaklaşık 4,5 ve 4
dk), şema adımı yok, her birinde bir yeniden yükleme. Yerel kapı güncellemeden önce bir site hesabına
konan eklenti kopyasını verdi ve konan PHP'yi çalıştırdı, güncellemeden sonra iki sunucuda da
"bulunamadı" dedi; web postası 127.0.0.1:587 üzerinden şifreli ve posta kutusunun girişiyle gönderdi,
göndericinin alan adı adına imzalandı; yabancı kimlik reddedildi; 587 ve 465 değişmedi; yeniden
başlatma hiçbir şeyi değiştirmedi; sahibin değiştirdiği kapı dosyası ve yapılandırma korundu, her biri
için Şu anki sorunlar'da tek satır çıktı ve kendiliğinden gitti; çeşitlemeler tasarlandığı gibi;
takma ad beklemesi bekletilen değişiklik yayımlanınca bitti; PostgreSQL başlıkları sonucu söylüyor.
Bir kez karşılaşılan, bu sürümden eski: bir Roundcube güncellemesi sunucuda bitti ama panel onu bir
panel yeniden başlatmasına dek "güncelleniyor" gösterdi (bilinen sınır). Yapılmayanlar: kendi imzalı
sertifika durumu, başka bir ad için zincir reddi (yalnız ad denetimi), Ubuntu sunucusunda gönderim
(orada posta hizmeti yok), gönderemezken Webmail kartı, yavaş yedek yolunda takma ad beklemesi,
"yeniden yazılamadı" satırının ekranı, yeniden kurulum kanıtı, Geri al penceresinin "bilinmiyor"
sonucu, Arch Linux. Hiçbir P0 işi kapanmadı.

**alpha.147 — Müşteri ayırma R1; uzun değişiklikler artık "sürüyor" diye kalmıyor; site başına sınırlara hazırlık (24 Kasım 2026'da yayımlandı)**
Sürüm PR'ı PR #348'dir (`security/s4-r1-side-doors`); içine PR #358 (site dilimleri için ileriye
uyumluluk) ve PR #366 (takılan işlem düzeltmesi) birleştirildi; R1 dört, diğer ikisi ikişer bağımsız
incelemeden geçti. Bkz. satır 70.
1. Güvenlik, müşteri ayırma R1: phpMyAdmin, phpPgAdmin ve web postası kendi sistem hesaplarıyla
   çalışır (`celikpanel-<araç>`, kendi PHP-FPM havuzu, kendi veri klasörü); panelin yan kapılar adımı
   ilk açılıştan sonra onları Yönet penceresinin doğrulanmış taşımasıyla taşır, başarısızlıkta geri
   koyar; web postasının ağacı her site hesabına kapalı, onun hesabı tek bir erişim listesi
   girdisiyle geçer (erişim listesi olmayan dosya sisteminde web postası web hesabında kalır ve Şu
   anki sorunlar nedenini söyler); `at`, CelikPanel'in olmadığı yerde yazdığı bir `/etc/at.allow` ile
   site hesaplarına kapalı; panel dışında eklenen crontab satırları işaretlenir, agent onları
   tutulana kadar değiştirmez ya da etkinleştirmez; dağıtımın `www` havuzu yalnız dokunulmamışsa,
   yanında başka bir havuz varsa ve bir web sunucusunun yüklediği hiçbir şey kullanmıyorsa kapatılır
   (başka web sunucuları ve Apache'nin `.htaccess` izinleri onu açık tutar); sahibin geri alması
   geçerlidir, her biri için tek bir "yeniden kapat" eylemi vardır. Debian ve Ubuntu; Arch Linux'ta
   araçlar ve havuz olduğu gibi kalır.
2. Düzeltme (PR #366): sonunu panelin kaydedemediği uzun bir değişikliği çalışan panelin kendisi
   sonuçlandırır (web postası güncellemesi ya da adresi yalnız okunur, yarıda kalan kurulum bir kez
   daha baştan çalıştırılır); tek bir geç yanıt artık bir değişikliği durdurmaz; sonuçlanamayan,
   agent denetimi ve panelin yeniden başlatılmasıyla anılır.
3. Arka planda (PR #358): bu sürüm, site başına sınırları getiren sürümden geri dönülebilecek güvenli
   bir sürümdür (posta engeli yardımcısının yer sırası, sınır satırları korunur, birimin dilim satırı
   korunur).

Laboratuvar denetimi: 24 Kasım 2026'da Debian 13 ve Ubuntu 24.04 çiftinde bitti, ağır hata yok;
neyin denetlendiği, neyin denetlenmediği ve laboratuvarın karşılaştıkları sürüm notlarında. Hiçbir P0 işi kapanmadı.

**alpha.148 — Müşteri ayırma R2a: bir sitenin programları kendi sınırlarının içinde; giriş çerezleri (25 Kasım 2026'da yayımlandı)**
Sürüm PR'ı PR #349'dur (`security/s4-r2a-site-slice`), yayımlanmış alpha.147 üzerinde; üç bağımsız
incelemeden ve üç düzeltme turundan geçti. PR #368 (giriş çerezleri) ona birleştirildi ve yayından
sonra kapatılır. Bkz. satır 71.
1. Güvenlik, müşteri ayırma R2a: bir sitenin programları (yüklenen
   programlar, Python uygulamaları, Node.js uygulaması, hizmet uygulamaları, bunların kurulum, derleme
   ve dağıtım adımları) sitenin kendi systemd dilimi `celiksite_<kimlik>.slice` içinde çalışır; dilimin
   bellek (takas yok), işlem ve işlemci sınırları hepsini birlikte sınırlar; plan anahtarları
   `site.memory_mb`, `site.tasks`, `site.cpu_percent` (varsayılan 512 işlem, %200, bellek 3072 MB ile
   sunucu belleğinin %75'inden küçük olanı, ilk açılışta sabitlenir; bayi sunucunun varsayılanıyla
   sınırlı); çalışan bir program yöneticinin taşımasına kadar çalıştığı yerde kalır (program başına
   bir yeniden başlatma; yarıda kalan bir taşımayı bitiren ya da geri koyan bir günlük); kullanımın
   altına düşürülen bir sınır ancak durduracağı sitelerin listesiyle kaydedilir; "yürürlükte" ancak
   çekirdeğin tuttuğudur; sahibin dilim değişiklikleri ve ek dosyaları korunur (D-031), dilimler panel
   olmadan çalışır (D-022).
2. Veritabanı kullanıcıları: isteğe bağlı `db.statement_seconds` ve `db.idle_in_transaction_seconds`
   (kullanıcının oturumunun değiştirebildiği varsayılanlar) ve `db.temp_file_mb` (PostgreSQL). Bu
   sürümde bir sitenin sınır konduğunda var olan MariaDB kullanıcılarına ulaşırlar; sonradan
   oluşturulan bir kullanıcı onları planın veritabanı anahtarlarının bir sonraki değişikliğinde alır;
   sitelerin PostgreSQL kullanıcılarına ulaşmazlar (laboratuvar ve kod, 25 Kasım 2026).
3. Bu sürümde bir sitenin sınırlarının içinde olmayanlar: PHP-FPM havuzu (R3), zamanlanmış görevleri ve
   açık kalan kullanıcı yöneticileri (R2b) ve güncellemeden önce çalışan programlar, taşınana kadar.
4. Güvenlik, giriş çerezleri (güvenlik şeridi A1, PR #368; iki bağımsız incelemeden ve iki düzeltme
   turundan sonra sürüm PR'ına birleştirildi): HTTPS üzerinden `__Host-` çerez adları; böylece aynı alan
   adı altında başka bir ana makine adındaki bir web sitesi panelin girişini artık koyamaz,
   gölgeleyemez ya da değiştiremez; iki kez gönderilen bir ad reddedilir (başka bir web sitesinin
   bütün alan adı için koyduğu çerez tarayıcıda kalır, panel onu yok sayar); oturumu açık bir
   tarayıcıdan başka bir siteden gelen `/api/` isteği reddedilir; "Farklı giriş yap"tan sonra çıkış
   ya da "Farklı giriş yap" oturumunun başka bir yolla sona ermesi tarayıcıda yönetici girişi
   bırakmaz; `/dbtool/` aracısı panelin çerezlerini ya da `Authorization` başlığını iletmez; giriş
   sayfası iki kez gönderilen bir girişin ve güncellemeden önceki bir girişle yeni açılan bir sayfanın
   nedenini söyler; yöneticinin güncellemeden önceki oturumu
   güncelleme sayfasında taşınır, öteki herkes bir kez yeniden giriş yapar. Panelin kendi ana makine
   adındaki bütün hizmetler, bağlantı noktası ne olursa olsun, onun çerezlerini paylaşır.

Laboratuvar denetimi: 25 Kasım 2026'da Debian 13 ve Ubuntu 24.04 çiftinde bitti (laboratuvar etiketi
156, baş `83d6e043c`); neyin denendiği, neyin denenmediği ve laboratuvarın karşılaştıkları sürüm
notlarındadır. Ondan çıkan sonraki işler: veritabanı sınırlarının sitelerin PostgreSQL kullanıcılarına ve
bir planın sınırı konduktan sonra oluşturulan kullanıcılara ulaşması; geri konduktan sonra çalışmayan
bir programı taşımanın doğru söylemesi; kartın ve taşıma penceresinin nedenlerinin sayfanın dilinde
olması; güncelleme sırasında açık olan sayfalar için giriş nedeni. Hiçbir P0 işi kapanmadı.

**alpha.149 — Ajan veritabanı sunucusunun yönetici hesaplarını reddeder; veritabanı sınırları PostgreSQL'e ulaşır; taşıma doğruyu söyler (26 Kasım 2026'da yayımlandı)**
Yayımlanmış alpha.148 üzerinde yeni özellik içermeyen bir düzeltme turu: sürüm PR'ına
(`release/v0.1.0-alpha.149`) birleştirme commit'leriyle katılan üç şerit: PR #372
(`fix/a149-agent-wait`), PR #371 (`fix/a149-limits`) ve PR #370 (`fix/a149-db-limits`); her biri kendi
bağımsız incelemelerinden ve düzeltme turlarından sonra; üç PR yayından sonra kapatılır. Bkz. satır 72.
1. Güvenlik (burada kapanan daha eski bir bulgu): hiçbir ajan çağrısı, panelin adını verdiği bir
   veritabanı hesabını (parola, kilit, silme, yetki geri alma, sınırlar, nesnelerin sahibi ve alıcısı
   olarak bir veritabanının sahibi) ajan onu kendisi sıradan bulmadıkça değiştirmez; yazmadan önce ve
   yazmanın kendi işleminde (PostgreSQL) ya da bileşik ifadesinde (MariaDB 10.1+) yeniden okunur;
   yönetici yetkisi taşımadığı sürece `celikpanel_admin` tek sahip istisnasıdır; hiçbir ajan çağrısı bir
   sistem veritabanını silmez, boşaltmaz, içine yüklemez, vermez ya da açmaz; bir MariaDB veritabanı
   başka bir ana makinedeki aynı adlı bir hesabın yanında yapılmaz. PostgreSQL 16+'da gerçek bir sınır;
   MariaDB'de ve PostgreSQL 15 ya da öncesinde yanlışlıklara karşı bir koruma. MariaDB'nin yerindeki
   yerel bir MySQL yönetilmez (`unsupported_engine`). `celikpanel_admin`'in sahibi olduğu bir veritabanında
   nesneleri olan eklenmiş bir PostgreSQL kullanıcısı kaldırılmaz (`owns_objects`; panelin hesabına REASSIGN
   yok; yönetici önce onları verir).
2. Veritabanı sınırları: veritabanı kullanıcısı oluşturan her yol için tek işlev; PostgreSQL sınırları
   kayıtlı, sıradan site rollerine dar ajan çağrısı `SetPostgreSQLRoleLimitsV1` ile; sahibin değerleri
   korunur (PostgreSQL bağlantı sınırı dahil); sonuçlar Şu anki sorunlar'da nedenine göre (tür 47),
   Yeniden uygula ve sınırlı bir saatlik turla.
3. Site başına sınırlar: geri koyma doğrulanır (bir program ancak başlama beklemesinden sonra, yerinde,
   portları varsa dinlerken çalışıyor sayılır); ajanın açılışı bir müşterinin programını hiçbir zaman
   beklemez (tek bir 15 s sınırı altında en çok dört systemd çağrısı); bir durum okuması tutulan
   kayıtları yalnız okuyarak çözer; her basışa tek süre sınırı; panelden başlatılan durmuş bir program
   diliminde başlar; Ubuntu 24.04 işlem sınırı tepesi; nedenine göre uygulanmamış satırı; taşıma
   sırasında güncelleme ve güncelleme sırasında taşıma yok (eskimiş bir güncelleme kaydı 31 dakika
   sonra reddetmeyi bırakır).
4. Güncellemeler: güncellemenin ve kurtarmasının beş ajan açılış beklemesi 10–14 s yerine yaklaşık bir
   dakikadır (200 × 0,3 s, 300 × 0,2 s); sınırdan sonraki güvenli duruş değişmedi.

Laboratuvar denetimi: 26 Kasım 2026'da Debian 13 ve Ubuntu 24.04 çiftinde bitti (laboratuvar etiketleri
158 ile 160 arası, baş `578b98e6f`); neyin denendiği, neyin denenmediği ve laboratuvarın karşılaştıkları
sürüm notlarındadır. Hiçbir P0 işi kapanmadı.

**alpha.150 — Müşteri ayırma R2b: bir sitenin zamanlanmış görevleri sınırlarının içinde; her site kendiliğinden sınırlarının içinde; yeniden başlatmaya dayanan bir güncelleme (28 Kasım 2026'da yayımlandı)**
Yayımlanmış alpha.149 üzerinde düzeltmeler içeren bir güvenlik sürümü; sürüm PR'ı #376'da
(`release/v0.1.0-alpha.150`) birleşti: PR #374 (`fix/a150-reboot-finalize`) ve PR #353
(`security/s4-r2b-tasks`) birleştirme commit'leriyle, ardından birleşmiş dalın üzerinde kurulan
kendiliğinden taşıma (D-048); her bölüm kendi bağımsız incelemelerinden ve düzeltme turlarından
sonra. PR #353 ve #374 yayımdan sonra kapatılır. Bkz. satır 73.
1. Güvenlik, R2b: bir sitenin crontab'ı, sitenin diliminde SMTP engelinin altında
   `celikcron-<id>-<n>` zamanlayıcı ve hizmet çiftlerine dönüşür (`NoNewPrivileges=yes`, dilim dosyası
   yokken bekletilir); tek taşıma kaydı altında (sürüm 3, bir görevler bölümü) günlüklü geri koyma ve
   geri almayla taşınır, cron ve zamanlayıcılar asla birlikte açık olmaz, ajanın açılışında en çok
   dört systemd çağrısı; `/etc/cron.allow` (sahibin kendi dosyası korunur), polkit "lingering"
   kuralı ve `user@<uid>.service` maskeleri bir sitenin kendi işleri için son kapıları kapatır;
   sitelerin programları ve görevleri için gönderim istisnası yalnız gönderim hizmeti CelikPanel'in
   kendisininse.
2. Kendiliğinden taşıma (sahip, 27 Kasım 2026; D-048): panelin bir işçisi hâlâ sınırlarının dışında
   olan her siteyi, önce görevleri sonra programlarıyla, tek tek, her sürümde site başına bir kez
   taşır; kapısı, bir sürüm işlemi işareti varken ajanın reddi, sunucunun değişiklik kilidi, ajanın
   güncelleme kaydı ve ilk beş dakikalık beklemedir; taşınamayan bir site Tekrar dene ile tek bir Şu
   anki sorunlar satırıdır ve kendiliğinden yeniden denenmez (sürümler arasında da); bir çalışma
   sırasında güncelleme yapılabilir; "Sınırların içine taşı" ve "Hepsini taşı" düğmeleri kaldırıldı.
3. Güncellemeler: `service-states.boot-id` açılış kaydı, güncellemenin, bekleyen tamamlanmasının ve
   bekleyen dönüşünün gerçek bir açılışın güvenlik duvarı geri yüklemesini kabul etmesini (üç betikte
   aynı kural) ve yeniden başlatmadan sonra kaydedilmiş bir süreç karşılaştırmasını atlamasını sağlar;
   öldürülen bir güncelleyicinin kaydı işleminin başlayıp başlamadığını söyler.
4. Düzeltmeler: başlamadan reddedilen bir güncellemeden sonra güncelleme sayfası; bir reddin yönetici
   başlığı; kullanıcıları reddedilen bir veritabanı silme; taşımanın yanıtı tek sade sözcükle.

Laboratuvar denetimi: 28 Kasım 2026'da Debian 13 ve Ubuntu 24.04 çiftinde bitti (laboratuvar etiketleri
161 ile 174 arası, sonuncusu baş `262bae383`); neyin denendiği, neyin denenmediği ve laboratuvarın
karşılaştıkları sürüm notlarındadır. Hiçbir P0 işi kapanmadı.

**alpha.151 — Yeniden başlatma artık uzak veritabanı erişimi olan bir sunucuyu yarı açılmış, veritabanı portlarını da açılışta süzgeçsiz bırakmaz; güncelleme sayfası geri döndürülen bir güncellemede durur (29 Kasım 2026'da yayımlandı)**
Yayımlanmış alpha.150 üzerinde, güncelleme sayfasında iki düzeltmeyle bir kesinti ve güvenlik
düzeltmesi; `release/v0.1.0-alpha.151` dalından açılan sürüm PR'ında PR #378 (`fix/a151-boot-cycle`)
kendi bağımsız incelemesinden ve düzeltme turundan sonra birleştirme commit'iyle katıldı. PR #378
yayımdan sonra kapatılır. Bkz. satır 74.
1. Uzak veritabanı süzgecinin koruma zamanlayıcısı (`celikpanel-database-remote-firewall.timer`,
   alpha.129 ile alpha.150 arası) `DefaultDependencies=no`, `Conflicts=shutdown.target`,
   `Before=shutdown.target` alır; hizmet değişmez ve süzgeci yine `network-pre.target`'tan önce
   yükler. Debian 13 ve Ubuntu 24.04 zincirlerinin yerine konan birimler üzerinde bir sıralama grafiği
   testi, önceki metinle laboratuvarın döngüsünü aynen üretir, düzeltilmiş metinle hiçbir döngü bulmaz.
2. Ajan, önceki metinle bayt bayt aynı bir zamanlayıcıyı açılışında, güncelleme sunucuyu artık geri
   döndüremeyecek duruma geldiğinde ve systemd yanıt verdiğinde (ya da üç dakikalık "açılıyor"dan
   sonra) değiştirir: atomik bir yazma ve tek bir `daemon-reload`; hiçbir şey başlatılmaz,
   durdurulmaz ya da yeniden başlatılmaz; dosya önceki metin oldukça ya da okunamadıkça yeniden dener
   ve yöneticiye söylenir (Şu anki sorunlar türleri 60–62 ve Güvenlik sayfasının "Dışarıya açık
   olanlar" kartı). Sahibin değiştirdiği bir zamanlayıcının üzerine sıradan yazıcı da dahil asla
   yazılmaz; maskelenmiş bir zamanlayıcı sahibin kararıdır; son kuralın kaldırılması sahibin
   zamanlayıcısını yerinde bırakır.
3. Yarı açılmış bir sunucuda güncelleme denetimi ve başlatması 503 `PANEL_UPDATE_HOST_STARTING`
   yanıtını verir; bu açılışın günlüğünün systemd tarafından silindiğini söylediği başlatma işleri ve
   `sudo systemctl start -- <birimler>` ile `host_boot_cycle` olarak ayrıntılanır; "systemd hazır
   değil" anlamındaki öbür bütün retler eski yanıtlarını korur.
4. Güncelleme sayfası: sayfanın denetiminden geçmeyen bir özet artık bütün durum yanıtını geçersiz
   kılmaz; böylece basan tarayıcı geri döndürülen bir güncellemede durur (laboratuvar D13); ajanın
   deposu, kendi kanıtıyla bitmiş bir isteği aynı hedef için başka bir istek başarılı olduğunda artık
   yükseltmez (laboratuvar D14).

Hâlâ açık (bu sürümde yok): `Agent.AbandonSystemUpdate`'in sunucu kimliği olmadan çalışabilmesi
önerisi (etkisi ajanın kendi deposundaki bir kayıttır) sahibin kararına kalan bir güvenlik
değişikliğidir; yarı açılmış sunucu yolunda artık gerekmez. Laboratuvar denetimi: 29 Kasım 2026'da
bitti (sürüm notlarının "Laboratuvarda denenenler" bölümü); karşılaştıkları notların bilinen
sınırlarındadır. Hiçbir P0 işi kapanmadı.

**alpha.152 — Panelin ana makine adındaki başka bir hizmetin koyduğu ya da değiştirdiği bir giriş çerezi artık bir kişiyi başka bir hesaba sokmaz (30 Kasım 2026'da yayımlandı)**
Yayımlanmış alpha.151 üzerinde bir güvenlik sürümü; `release/v0.1.0-alpha.152` dalından açılan
sürüm PR'ında PR #381 (`security/s1-signin-proof`, güvenlik şeridi A2, dilim S1) bağımsız
incelemesinden ve düzeltme turundan sonra birleştirme commit'iyle katıldı. PR #381 yayımdan sonra
kapatılır. Bkz. satır 75.
1. Oturum çerezine yeni bir oturum belirteci koyan her yer (giriş, ikinci adımı, üç iki adımlı giriş
   değişikliği, "Farklı giriş yap", Hesabıma dön) `issueSessionCookie` üzerinden geçer; o da
   `Cache-Control: no-store` ile `X-CelikPanel-Session-Proof` = `secret.key`'den türetilen bir
   anahtarla HMAC(`celikpanel-signin-proof/v1`, belirteç) gönderir. "Farklı giriş yap" ve Hesabıma
   dön kanıtı yalnız geldiği oturumun kanıtını taşıyan bir isteğe verir; geçişin taşıması ve
   `/auth/me` asla vermez.
2. `requireAuth` başlığı oturum okunur okunmaz denetler: yanlış ya da `absent` bir kanıt 401 ile
   yanıtlanır (`SIGNIN_PROOF_MISMATCH`, `SIGNIN_PROOF_MISSING` ya da `SIGNIN_FROM_BEFORE_UPDATE`) ve
   hiçbir şey yazmaz; yanlış kanıtla yalnız `POST /api/v1/auth/logout` geçer, boşta kalma saatini
   ilerletmeden. Başlıksız bir istek geçer (`proofRequired = false`). İlk açılıştan
   (`auth.signin_proof_since`, gerçek açılışta bir kez yazılır) önceki bir oturum, kanıt tutmayan bir
   sayfa için taşınır; "Farklı giriş yap" için asla.
3. Sayfa (`web/src/auth/sessionProof.ts`, ilk içe aktarılan) kanıtı kökeninin yerel deposunda tutar
   (engelliyse bellekte, bir bildirimle), aynı kökenli `/api/` istekleriyle onu ya da `absent`
   gönderir, bir girişin yanıtı kanıtsız geldiyse hiçbir şey göndermez (bir bildirimle) ve başka bir
   sekme onu değiştirdiyse bir kez yeniden dener. Çevrimdışı sayfanın yoklaması kimlik bilgisi
   göndermez; `/dbtool/` vekili her `X-CelikPanel-*` başlığını iki yönde de çıkarır. Açılış yolunun
   gzip tavanı 110'dan 111 KiB'a çıkar.

Hâlâ açık (bu sürümde yok): kanıt zorunlu değil (böyle bir hizmetin okuduğu bir çerez tek başına
hâlâ çalışır; o ana makine adı yalnız panel için kullanılmalıdır); panelin kendi kökenindeki bir
betiğe (veritabanı araçları dahil) karşı koruma yok. Sürüm sırası 151 → 152; şema 81 kalır (geçiş
yok). Laboratuvar denetimi: 30 Kasım 2026'da bitti (sürüm notlarının "Laboratuvarda denenenler"
bölümü); karşılaştıkları notların bilinen sınırlarındadır. Hiçbir P0 işi kapanmadı.

**alpha.153 — Veritabanı araçları kendi portlarında, 1924'te açılır ve artık panelin kökeninde sunulmaz (1 Aralık 2026'da yayımlandı)**
Yayımlanmış alpha.152 üzerinde bir güvenlik sürümü; `release/v0.1.0-alpha.153` dalından açılan
sürüm PR'ında PR #383 (`security/b1-dbtools-port`, güvenlik şeridi A2, dilim B1) bağımsız
incelemelerinden ve düzeltme turlarından sonra birleştirme commit'iyle katıldı; PR #387 de (465 ve
587 numaralı portların düzeltmesi, kendi bağımsız incelemesinden sonra) katıldı. İkisi de yayımdan
sonra kapatılır. Bkz. satır 76.
1. Kapı (`cmd/panel/dbtool_listener.go`, `dbtool_gate.go`): panel sürecinin kendi işleyicisi ve
   panelin TLS yapılandırmasıyla, panelin dinleme adresinde ve 1924 numaralı portta ikinci bir
   `http.Server`'ı; yalnız `startupGate.Open()`'dan sonra başlar (`--check-startup-readiness`'ta
   asla); bağlanamama, sunumun bitmesi ya da bir panik yakalanır ve gösterilir (Şu anki sorunlar
   türleri `dbtools_port_panel`, `dbtools_port_site`, `dbtools_port_other`,
   `dbtools_port_unchecked`, araçlar kartı), paneli asla durdurmaz; her bağlanmadan önce panel
   1924'te kayıtlı bir Node.js sitesi olup olmadığını sorar ve varsa portu asla almaz. Orada `/api/`
   404, başka bir ana makine adı 421, araç oturumu olmayan her şey tek bir durağan sayfadır.
2. Geçiş (`POST /api/v1/dbtools/<araç>/pass`, `dbtool_pass.go`): bir `/api/` isteğinin her kapısı;
   ekip üyeleri ve API belirteçleri reddedilir; araç şu anda kurulu olmalıdır; 32 rastgele bayt,
   bellekte özetlenmiş, tek kullanımlık, 60 sn, oturum belirtecinin özetine, hesaba, araca ve ana
   makine adına bağlı. Kullanılınca `__Host-celikpanel_dbtool` (Secure, HttpOnly, SameSite=Strict)
   ve araca bir 303 verir.
3. Her araç isteği: kaydın oturumuna ait bir araç çerezi ve bir panel çerezi, geçişin kullanıldığı
   istemci adresi (IPv6'da /64), ortak kabul `admitSessionCookie` (`requireAuth`'tan değişmeden
   taşındı; 1924'te giriş kanıtı olmadan, kullanım yalnız güvensiz bir yöntem ya da kişinin yaptığı
   bir gezinme için sayılır), aracın hâlâ kurulu olması; yalnız temiz yollar; getirme üst verisi
   kuralları. Kapıdan hiçbir çerez geçmez: araçların `Set-Cookie`'leri panel oturumu ve araç başına
   bir kavanoza girer (`dbtool_jar.go`, sınırlı, hiç günlüğe yazılmaz); oturumla, aracın
   kaldırılmasıyla ve süreçle biter. Araçların yanıtları kendi politikalarını taşır (ikinci bir CSP,
   COOP, CORP, `frame-ancestors 'self'`); panelin sayfaları COOP'u ve kapı için `connect-src`'yi
   kazanır.
4. Panelin portunda `/dbtool/`, her kimlik doğrulamadan önce `/databases`'e bir 303'tür. 1924 bir
   portun yeni seçildiği yerde reddedilir (panel portu, bir Node.js sitesinin yeni portu); var olan
   bir sitenin işlenip işlenmeyeceğine karar veren kuralda yer almaz, bu yüzden onu tutan bir site
   onu korur.
5. Güvenlik duvarı adımı (`dbtool_firewall.go`): iki aracın katalog girdisi kapı onu kullanabildikçe
   TCP 1924 ister; daha önce aracı olan bir sunucu açılıştan en az üç dakika sonra, sakin bir
   sunucuda, yalnız güvenlik duvarı açıksa ve uygulanan kümesi 1924 olmadan CelikPanel'in istediği
   kümeyse tek bir eşitleme alır; kurulum başına bir kez (`panel_settings` satırı
   `dbtools.firewall_opened`); aksi halde Şu anki sorunlar `dbtools_firewall`, Portu aç ile.

Hâlâ açık (bu sürümde yok): giriş kanıtı zorunlu değil (panelin ana makine adındaki bir hizmetin
okuduğu panel çerezi tüm panel oturumudur ve onunla bir geçiş de alınır; araç ve panel çerezleri
birlikte açık bir araca kişinin kendi ağ adresinden ulaşır); araçların `127.0.0.1:8306` üzerindeki
yerel sunucusuna her yerel hesap ulaşır ve phpMyAdmin üzerinden yüklemeler 1 MiB'ta kalır; aynı
sitenin başka bir kökenindeki bir sayfa kişiyi bir araca gönderebilir; getirme üst verisi göndermeyen
bir tarayıcı. O ana makine adı yalnız panel için kullanılmalıdır. Sürüm sırası 152 → 153; şema 81
kalır (geçiş yok). Laboratuvar denetimi: 1 Aralık 2026'da bitti (iki tur; sürüm notlarının "Laboratuvarda denenenler" bölümü); karşılaştıkları notların bilinen sınırlarındadır. Hiçbir P0 işi kapanmadı.

**alpha.154 — Giriş kanıtı zorunlu; panel, ana makine adı çözümlemesi kapalıyken kendi MariaDB'sine ulaşır (1 Aralık 2026'da yayımlandı)**
Yayımlanmış alpha.153 üzerinde bir güvenlik sürümü; `release/v0.1.0-alpha.154` dalından açılan
sürüm PR'ında PR #386 (giriş kanıtı zorunlu) ve PR #388 (panelin kendi MariaDB bağlantısı)
birleştirme commit'leriyle katıldı. İkisi de yayımdan sonra kapatılır. Bkz. satır 77.
1. Kapı (`cmd/panel/signin_proof.go`, `requireAuth`, `admitSigninProof`): `proofRequired` `true`'dur;
   başlığı olmayan bir istek `absent` sayılır. Reddedilen bir istek 401 ile yanıtlanır (`absent`
   dışındaki her değer için `SIGNIN_PROOF_MISMATCH`; başlık yoksa ya da `absent` ise, ilk
   açılıştan önceki bir oturum için `SIGNIN_FROM_BEFORE_UPDATE`, aksi halde `SIGNIN_PROOF_MISSING`)
   ve hiçbir şey yazmaz (`last_seen` yok, sonlandırılan oturum yok, `Set-Cookie` yok, denetim
   satırı yok, günlük satırı yok). Kanıtsız yalnız `POST /api/v1/auth/logout` geçer ve kullanım
   sayılmaz. API belirteçleri ve uzak DNS makine istekleri çerezden önce karara bağlanır. Araçların
   1924'teki kapısı kanıtı denetlemez (bir gezinme başlık taşıyamaz); geçişi kanıt gerektiren bir
   `/api/` isteğiyle üretilir ve panel çerezi tek başına orada hiçbir şey açmaz.
2. Geçiş: yeni satır yok; `auth.signin_proof_since` (alpha.152'nin ilk açılışı ya da doğrudan
   güncellemede bu sürümün ilk açılışı) karar verir. Yalnız `INSERT OR IGNORE`'u gerçekten ekleyen
   süreç, hizmet vermeden önce bir kez, o anda var olan oturumları okur (`auth.SessionStore.Keys`)
   ve bu kümeden bir yöneticinin oturumunu, "Farklı giriş yap" değilse, `/api/` üzerinde, kendi
   monoton saatinin bir saati boyunca taşır; satırı bulan bir açılış kimseyi taşımaz; bu yüzden o
   saat içinde yeniden başlama taşımayı bitirir ve alpha.152 ya da alpha.153 çalıştırmış bir sunucu,
   satır yoksa dışında, hiç taşımaz.
3. Sayfa (`web/src/auth/sessionProof.ts`): kanıtsız gelen bir oturum yanıtı ya da saklanan kanıtla
   gidip `SIGNIN_PROOF_MISSING` ile yanıtlanan bir istek o oturumu sayfanın kendi çıkışıyla bitirir
   ve nedeni, panelin kendi erişim denetimi kanıtı taşıyan bir isteği yanıtlayana kadar her
   yüklemede korur (EN/TR sözler, açılan iki faktörlü doğrulama dahil); giriş döngüsü yok. Açılış
   yolunun gzip tavanı 111'den 112 KiB'a çıkar.
4. MariaDB (`internal/services/mariadb_driver.go`): CelikPanel'in kendi hesabı (`celikpanel_admin`),
   `localhost` ve 3306 numaralı portta (ya da portsuz) bir kayıtta `host="localhost"` ve
   `protocol=socket` yazar; diğer her kayıt adlandırdığı yere `protocol=tcp` ile bağlanır. ERROR
   1130, tek başına ya da istemcinin 2002'si içinde, `DatabaseEngineRefusalHostNotAllowed`'dır
   (409 `DATABASE_ENGINE_HOST_REFUSED`, EN/TR sözler, sayfa bağlantısı yok); hak formları kutusu
   onun için önceki nedenini korur. MariaDB'de hiçbir şey yazılmaz, yeniden başlatılmaz ya da
   yeniden yüklenmez.

Hâlâ açık (bu sürümde yok): panelin ana makine adındaki bir web sitesi ya da hizmet kişinin girişini
kapatabilir (çıkış ayrığı, çerez taşkını), konulmuş bir çerezle bir sonraki isteği reddettirebilir,
iki çerezle açık bir araca kişinin kendi ağ adresinden ulaşabilir ve alpha.152'den önceki bir
sürümden doğrudan güncellemeden sonra (ya da satır yoksa) taşınan bir yönetici oturumunun çerezini o
saat boyunca tek başına kullanabilir; panelin kendi kökenindeki bir betiğe karşı korunulmaz;
alpha.153'ün araçlarla ilgili kalan riskleri sürer. O ana makine adı yalnız panel için
kullanılmalıdır. Sürüm sırası 153 → 154; şema 81 kalır (geçiş yok). Laboratuvar denetimi: 1 Aralık 2026'da bitti (tek tur; sürüm notlarının "Laboratuvarda denenenler" bölümü); karşılaştıkları notların bilinen sınırlarındadır.
Hiçbir P0 işi kapanmadı.

**alpha.155 — Boşta kalma ayarı açık bir veritabanı aracı penceresine karşı da işler; araçların kapısı ne olduğunu söyler (2 Aralık 2026'da yayımlandı)**
Yayımlanmış alpha.154 üzerinde bir güvenlik sürümü; `release/v0.1.0-alpha.155` dalından açılan
sürüm PR'ında PR #392 (araçların kapısı: kullanım sayılan ve sözleri) ve PR #395 (PHP'si kendine ait
bir hizmette çalışan bir sitenin okuyucuları) birleştirme commit'leriyle katıldı. İkisi de yayımdan
sonra kapatılır. Bkz. satır 78.
1. Kullanım (`cmd/panel/dbtool_activity.go`, `dbtool_activity.js`, `middleware.go`): araçların
   kapısında kabul edilen bir istek, yöntemi ne olursa olsun panel oturumunun kullanımı değildir;
   kullanım, kişinin başlattığı bir gezinme (`Sec-Fetch-Mode: navigate` ile `Sec-Fetch-User: ?1`) ya
   da kapının etkinlik bildirimidir (`POST /.celikpanel/activity`: bir araç isteğiyle aynı kabul,
   bulunan bir `Sec-Fetch-Site: same-origin`, araç oturumu başına dakikada 10, 204); yalnız her
   denetim geçtikten sonra kaydedilir. Bildirimi sabit bir betik (`GET /.celikpanel/activity.js`,
   gizli bilgi yok, çerez okumaz) güvenilir bir işaretçi, tuş, tekerlek ya da dokunma olayından sonra
   dakikada en çok bir kez gönderir; kapı etiketini, ilk 256 KiB içinde, 200 dönen sıkıştırılmamış
   bir HTML belgesi, çerçeve ya da iframe yanıtının ilk gerçek `</head>` öncesine, baytları HTML
   ayrıştırıcısının okuduğu gibi bularak ve doğrusal işle ekler; aynı anda en çok 32 belge, istemci
   adresi başına 4 (IPv6 için /64); geri kalan her şey bayt bayt geçer.
2. Tek neden (`dbtool_ended.go`): bir araç oturumunun her bitişi nedenini kaydeder (2000 kayıt, 24
   saat, çerezin özetiyle, yalnız bağlı istemci adresine söylenir); araç çerezi onu veren panel
   sürecinin adını taşır, böylece başka bir sürecin çerezi "panel yeniden başlatıldı" okur. Kapı
   istemci adresini ana makine adından hemen sonra denetler: başka bir adresten yalnız adres sözleri,
   hiçbir şey değişmez.
3. Kaldırma (`dbtool_removal.go`): `Agent.UninstallService`'in üç çağıranı aracı çağrıdan hemen önce
   işaretler, çağrı bitene kadar; pencereleri kapının sayfasını (409) alır ve geçiş oluşturulmaz.
   Araçların web sunucusunun fazla büyük diye reddettiği bir gövde, bir belge için kapının sayfası
   olur (`dbtool_upload.go`); kapı kendi sınırını eklemez. Araç durumu, güvenlik duvarı adımı
   sürerken ya da adım 1924'ü içeri almamaya karar verdikten veya başarısız olduktan sonra her rol
   için `opening` / `not_let_in` der.
4. Okuyucular (`internal/services/site_php_form.go`, `cmd/panel/site_php_form.go`,
   `cmd/agent/site_php_form.go`): kaydedilen soket biçime karar verir; Ajan'ın vhost denetimi
   `/run/celikphp/<id>/php.sock`'u yalnız o site için kabul eder; havuz sayfası, PHP ayarları, bir
   planın önizlemesi ve site yapılandırma sayfası `/etc/celikpanel-php/<id>.conf` dosyasının
   `[site<id>]` bölümünü okur; `celikphp-<id>.service` ya da yapılandırması orada oldukça her havuz
   yazımı ve silme reddedilir (`SITE_PHP_OWN_SERVICE`); ikisi de yoksa silme ve bir PHP sürümü seçimi
   (bu sürümün ortak havuzu) yapılır; güvenlik acil durumu bir sürümün siteye ait birimlerini
   durdurur (asla maskelemez); daha yeni bir sürümün site taşıma kaydı ve otomatik taşıma
   işaretlerinin `php` parçası bayt bayt korunur. Bir kaynak taraması, site başına biçimi hiçbir
   şeyin yazmadığını kanıtlar.

Hâlâ açık (bu sürümde yok): bir aracın sayfasındaki bir betik etkinlik bildirimini gönderebilir ve o
pencere açık kaldıkça kendi kişisinin panel oturumunu açık tutabilir; panelin ana makine adındaki,
iki çerezi de kişinin kendi ağ adresinden kullanan bir web sitesi ya da hizmet de aynısını yapabilir;
kapının etiketlemediği bir sayfa (256 KiB'ı aşan başlık bölümü, emin olunamayan bir tarama, bir
indirme, dolu ortak yerler) daha az sayılır; getirme üst verisi göndermeyen bir tarayıcının girişi bir
araçta çalışırken kapanır; alpha.153 ve alpha.154'ün kalan riskleri sürer. O ana makine adı yalnız
panel için kullanılmalıdır. Sürüm sırası 154 → 155; şema 81 kalır (geçiş yok). Laboratuvar denetimi:
açık. Hiçbir P0 işi kapanmadı.

**alpha.156 — Veritabanı araçlarının yerel web sunucusu yalnız paneli yanıtlar (3 Aralık 2026'da yayımlandı)**
Yayımlanmış alpha.155 üzerinde bir güvenlik sürümü; `release/v0.1.0-alpha.156` dalından açılan
sürüm PR'ı PR #393'ü (`security/c2-dbtools-upstream-key`) bir birleştirme commit'iyle taşır. Yayından
sonra kapatılır. Bkz. satır 79.
1. Anahtar (`cmd/agent/dbtools_upstream_key.go`): 32 rastgele bayt, onaltılık,
   `/etc/celikpanel/dbtools-upstream.key` içinde (0640 root:celikpanel); onu denetlemeyen bir biçim
   anahtarlı biçime her dönüştüğünde ve adım, nginx anahtarlı biçimi yükledikten sonra eski bir biçimi
   geri koyduğunda yeni bir anahtar; yalnız yeniden yazılan anahtarlı biçim anahtarını korur; tam
   olarak böyle olmayan bir anahtar dosyası asla kullanılmaz ve kendiliğinden değiştirilmez.
2. Anahtarlı biçim: 0600 root (daha önceki 0644 bir dosyanın üzerine de; geçici dosya ve geri okuma),
   herhangi bir konumdan önce 403 `celikpanel-dbtools-key-refused` döndüren, `$http_x_celikpanel_tools`
   üzerinde sunucu düzeyinde bir `if`, her PHP bloğunda `fastcgi_param HTTP_X_CELIKPANEL_TOOLS ""`,
   her yanıtta `X-CelikPanel-Tools-Keyed` işareti; `client_max_body_size 8m` ve
   `fastcgi_read_timeout 300s` yalnız `nginx -T` miras alınan bir değer göstermediğinde
   (`dbtools_upstream_limits.go`; emin olunamayan her şey ayarlanmış sayılır).
3. Adım (`dbtools_upstream_step.go`): yalnız yan kapılar işi (bir açılıştan üç dakika sonra, sunucu
   sakinken, bir güncellemenin içinde asla) ve Tekrar dene (`ReClose` `dbtools_server`); `nginx -T`,
   yazma, geri okuma, `nginx -t`, bir kesintisiz yeniden yükleme, önceden yanıt veren araçlar yanıt
   vermelidir; her ret önceki dosyayı geri koyar. "Güncel", nginx'in anahtarsız bir isteği reddetmesi
   demektir; değilse bir yeniden yükleme ve soru yeniden. CelikPanel'in kendi biçimlerinden tam olarak
   biri olmayan bir araç dosyası sahibindir (`owner_config`): asla yazılmaz, asla anahtarlanmaz. Şu
   anki sorunlar satırları `dbtools_server_owner_config`, `_key`, `_key_write`, `_nginx_owner`,
   `_failed`, her biri Tekrar dene ile.
4. Kapı (`cmd/panel/dbtool_upstream_key.go`, `internal/loopbackowner`): `127.0.0.1:8306`'ya yalnız
   dinleyici root'a aitse bağlanır; bu, her yeni bağlantıdan önce bağlanma adımında okunur; anahtarı
   yalnız ret metninden sonra ve yanıtlar işareti taşıdıkça gönderir; her `X-CelikPanel-*` başlığı iki
   yönde de kaldırılır; yanıtlayamadığı bir ret, başka bir hesabın dinleyicisi ve okunamayan bir soket
   tablosu kapının kendi sayfalarını alır.

Hâlâ açık (bu sürümde yok): web sunucusunun hesabına ait bir süreç araçların PHP-FPM soketleriyle
nginx'i atlayarak FastCGI üzerinden doğrudan konuşabilir; root ve çekirdeğin izin verdiği yerde
nginx'in çalışan hesabı anahtarı okuyabilir; nginx durmuşken başka bir hesap 8306 numaralı portu
alabilir (panelden hiçbir şey almaz; nginx o zaman açılamaz); adım bir açılıştan sonra çalışana kadar
yerel sunucu her hesabı eskisi gibi yanıtlar; alpha.153–alpha.155'in panelin ana makine adıyla ilgili
kalan riskleri sürer. O ana makine adı yalnız panel için kullanılmalıdır. Sürüm sırası 155 → 156; şema
81 kalır (geçiş yok). Laboratuvar denetimi: açık. Hiçbir P0 işi kapanmadı.

**alpha.157 — Her yeni PHP sitesi kendine ait bir PHP hizmetinde; dışarıdaki bir hizmet üzerinden posta (4 Aralık 2026'da yayımlandı)**
Yayımlanmış alpha.156 üzerinde bir güvenlik sürümü; `release/v0.1.0-alpha.157` dalından açılan sürüm
PR'ı PR #397'yi ve onun içinde PR #398'i bir birleştirme commit'iyle taşır (birleşik ağaç PR #397'nin
başına eşittir). Yayından sonra kapatılır. Bkz. satır 80.
1. Hizmet: `celikphp-<id>.service` (0644) sürümün PHP-FPM ana sürecini sitenin hesabıyla
   `celiksite_<id>.slice` içinde, sitenin korumalı alanıyla çalıştırır (öbür sitelerin dosyaları, PHP
   soketleri ve sistem ileti yolu gizli, dinleme yok, 25 numaralı port yok); `WantedBy=multi-user.target
   php<ver>-fpm.service`, `PartOf=php<ver>-fpm.service`, kendi başlama sınırı (on dakikada on).
   Ayarları `/etc/celikpanel-php/<id>.conf` (root ve sitenin grubu, 0640, 0711 bir klasörde).
   Başlamadan sonraki bir root adımı ana sürecin soketini, yalnız o ana sürecin kendisine aitse,
   `/run/celikphp/<id>/php.sock` olarak yayımlar; okuyucular yayımlanan yolu denetler.
2. Nerede kullanılır: PHP türüyle eklenen bir alan adı, bir içe aktarma, barındırma türünün PHP'ye
   çevrilmesi (ortak havuzu olan bir site onu tutar); bir sitenin sınırlarını tutamayan bir sunucu
   ortak biçimi korur. Böyle bir sitenin her değişikliği yalnız kendi hizmetini yeniden yükler; bir
   sürüm değişikliği onu bir kez yeniden başlatır ve başarısızlıkta geri konur. Uygula etkinleştirir,
   başlatır ve denetler; sahibin değiştirdiği birim ya da ayar dosyası korunur ve adıyla söylenir;
   sahibin ek dosyalarına asla dokunulmaz, sınırlar onlarla doğrulanamazsa yanıt ve bir Şu anki
   sorunlar uyarısı neyin başarısız olduğunu söyler.
3. Güvenlik acil durumu bu hizmetleri ortak olanı maskelemeden önce devre dışı bırakır ve durdurur;
   yeniden açılışta durmuş kalırlar; acil durumun tuttuğu bir sürüme geçiş reddedilir; sahibin
   bağlantıları her devre dışı bırakmadan önce
   `/var/lib/celikpanel-agent-private/sandbox/celikphp-<id>.owner-links.json` içine kaydedilir ve her
   etkinleştirmeden sonra geri konur; başka bir sürümün `php<ver>-fpm.service.wants` klasöründeki
   bağlantı hariç.
4. Böyle bir sitenin kurucuları ve WordPress araçları aynı korumalı alanla dilimin içinde
   `celiktool-<id>` adımları olarak çalışır; her site için kurucunun e-posta adresi ve veritabanı
   kullanıcısı standart girişten gider ve döküm yükleyici `--local-infile=0` ile başlar.
5. Posta kuralı (`inet celikpanel_egress`): 25 numaralı port her adreste reddedilir; 465 ve 587
   numaralı portlar yalnız bu sunucunun kendi adreslerinde, CelikPanel'in değiştirilmemiş kendi
   gönderme hizmeti için yazılan istisna geçerli değilse reddedilir. Güncellemeden sonraki ilk açılış
   tabloyu bir kez yazar ve hiçbir şeyi yeniden başlatmaz.

Hâlâ açık (bu sürümde yok): güncellemeden önce var olan PHP siteleri PHP'lerini sürümün ortak
hizmetinde, sınırlarının dışında tutar; yeni bir PHP sitesinin PHP'si sunucunun geri döngü
hizmetlerine ve dış adreslere hâlâ ulaşır; başka bir sürümün kendi klasöründeki bir bağlantı
kaldırılır; yarıda kalan bir sürüm değişikliği sayfanın sürümünü çalışandan farklı bırakabilir.
Sürüm sırası 156 → 157; şema 81 kalır (geçiş yok). Laboratuvar denetimi: 4 Aralık 2026'da bitti
(bir Debian 13 ve bir Ubuntu 24.04 deneme sunucusunda üç tur, sonuncusu son derlemeyle): her
güncelleme paneli düğmeye basıldıktan 62 ile 83 saniye sonra geri getirdi, kimsenin girişi
kapanmadı ve hiçbir sitenin kendi PHP hizmeti yeniden başlatılmadı; kusurlu bir derleme
kendiliğinden alpha.156'ya döndü; laboratuvarın karşılaştıkları notların bilinen sınırlarındadır.
Hiçbir P0 işi kapanmadı.

**alpha.158 — Bir sitenin hesabı ile bir PostgreSQL kullanıcısı aynı adı taşımaz; CelikPanel artık bir PostgreSQL veritabanını başka bir kümeye kopyalamıyor (5 Aralık 2026'da yayımlandı)**
Yayımlanmış alpha.157 üzerinde bir güvenlik sürümü; `release/v0.1.0-alpha.158` dalından açılan
sürüm PR'ı #409, PR #403'ü (`security/pg-peer-name-collision`) bir birleştirme commit'iyle (orada
`main` ile birleştirildi; Şu anki sorunlar türü 77. sıraya geçer) ve PR #411'i
(`security/pg-move-closed`) bir birleştirme commit'iyle taşır. Yayımlandıktan sonra kapatılır.
Satır 81'e bakın.
1. Retler: hesabı bu sunucunun kayıtlı bir PostgreSQL kullanıcısı ya da buradaki herhangi bir
   kümenin bir rolü olan yeni bir site (herkesin eklediği alan adı, yalnız DNS olanı da, ve içe
   aktarma) (`Agent.PostgreSQLRoleNamesV1`, salt okur: çalışan bir kümeye sahibi olarak sorulur,
   duran bir küme `global/1260` dosyasından okunur); panel denetler, Ajan da sitenin hiçbir şeyi
   oluşturulmadan önce `accountRoleNamesMu` altında yeniden denetler. Okunamayan roller siteyi
   reddettirir ("yeniden deneyin"). Müşteriler ve bayiler tek ad kuralının olağan yanıtını okur.
2. Ayrılmış ad `celikpanel_admin` (`transport.PostgreSQLRoleNameKept`) PostgreSQL kurulu olsun
   olmasın bir siteye verilmez; böyle bir sistem hesabı varken Ajan CelikPanel'in PostgreSQL
   hesabını ne oluşturur ne değiştirir (hesap kartında ve düğmede
   `DATABASE_ADMIN_ACCOUNT_NAME_TAKEN`).
3. Herhangi bir sistem hesabıyla aynı adı taşıyan yeni bir veritabanı kullanıcısı
   (`DATABASE_USER_NAME_RESERVED`) reddedilir. Aynı adı taşıyan bir site ile bir kullanıcı hiçbir
   zaman aynı anda oluşturulmaz (panelin oluşturulan adlar listesi, Ajanın kilidi). (PR #403 eksik
   bir rolü böyle bir adla oluşturacak bir veritabanı taşıma işlemini de reddediyordu,
   `PG_COPY_ROLE_NAME_IS_ACCOUNT`; 5. maddeyle bu ret artık hiç gelmez.)
4. Şu anki sorunlar, panelin açılışında ve saatte bir, salt okur: `postgresql_role_account` üç
   türde (başka bir müşterinin kullanıcısı ve CelikPanel'in kendi hesabı kritik, uyarıyla; kaydı
   olmayan bir rol bir uyarı satırı, kendi başına hiçbir zaman uyarı olmaz).
5. Bir PostgreSQL veritabanının başka bir kümeye kopyası kapatıldı (PR #411): kopya veritabanını
   PostgreSQL yöneticisinin yetkileriyle okuyup yüklüyordu. PostgreSQL kartı artık onu önermez
   (tek bir satır, `pgc.move.closed`, nedenini ve sunucunun yöneticisinin bir veritabanını
   sunucuda, kendi kullanıcısı olarak yükleyerek taşıdığını söyler);
   `POST /api/v1/service/postgresql/moves`, bir hizmet değişikliğinden ve Ajana sorulmadan önce 409
   `PG_COPY_CLOSED` ile reddedilir (`postgresql.database.copy.refused` olarak denetim kaydına
   yazılır), Ajan da herhangi bir adımdan önce `COPY_CLOSED` yanıtını verir. Daha önce yapılmış bir
   taşıma geçir, geri geçir, kaynağı kaldır ve kopyayı kaldır işlemlerini korur; bir geçişten ve
   kaynak kaldırılmadan önceki denetimler yalnız yazma sayaçlarını (`pg_stat_user_tables`) ve
   olağan tabloların katalogdan okunan listesini okur, satırlar yeniden sayılmaz; sıfırlardan oluşan
   saklı bir yazma işareti hiçbir şey kanıtlamaz (`SOURCE_UNKNOWN`); bir kaynak ancak Ajanın Dropped
   yanıtıyla kaldırılmış olarak kaydedilir. Kapatılan işlev ağaçta kalır, hiçbir üretim kodundan
   çağrılmaz.

Hâlâ açık (bu sürümde yok): yalnız `/etc/passwd` hesapları karşılaştırılır; temiz kapanmadan duran
bir kümenin yalnız önyazma günlüğündeki bir rol gözden kaçar; `pg_ident.conf` eşlemeleri okunmaz;
var olan bir eşleşme yeniden adlandırılmaz; bir müşteri kullanılan ya da oluşturulan bir adı
anlayabilir; bir geçişten ya da bir taşımanın kaynağı kaldırılmadan önce karşılaştırma, yazma
sayaçlarının saymadığı bir değişikliği görmez (`TRUNCATE`, iki yazma arasında temiz olmayan bir
duruş, büyük nesneler, yerinde yeniden yazılan bir tablo, yalnız yapı değişiklikleri, dizi
değerleri); bir veritabanını sahiplerinin haklarıyla başka bir kümeye taşımak yapılmadı (güvenlik
dizisi 6. madde açık kalır; sunucunun yöneticisi bir veritabanını sunucuda taşır). Sürüm sırası
157 → 158; şema 81 kalır (geçiş yok). Laboratuvar denetimi: 5 Aralık 2026'da bitti (PostgreSQL
17'li bir Debian 13 ve PostgreSQL 16'lı bir Ubuntu 24.04 sunucusunda tek tur): güncellemeler paneli
düğmeye basıldıktan 79 ve 84 saniye sonra geri getirdi ve kimsenin girişi kapanmadı; bu tür adlar
yeni siteler için reddedildi, Şu anki sorunlar var olan eşleşmeleri yalnız yöneticiye listeledi ve
kopya `PG_COPY_CLOSED` ile reddedildi; kusurlu bir derleme kendiliğinden alpha.157'ye döndü;
laboratuvarın karşılaştıkları notların bilinen sınırlarındadır. Hiçbir P0 işi kapanmadı.

**alpha.159 — Bağlantı bilgileri tek kutuda; Programlar bir programın dosyalarının nereye gittiğini söyler (5 Aralık 2026'da yayımlandı)**
Yayımlanmış alpha.158 üzerinde bir açıklık sürümü; `release/v0.1.0-alpha.159` dalından açılan
sürüm PR'ı #417, PR #412'yi (`ui/clear-connection-details`), PR #413'ü (`ui/programs-plain-words`)
ve PR #416'yı (`ui/a159-corrections`, PR #413'ü içerir) birleştirme commit'leriyle taşır; dalda dört
düzeltme de vardır. Yayımlandıktan sonra kapatılır. Satır 82'ye bakın.
1. Bağlantı bilgileri (PR #412, yalnız web): bir sitenin FTP, SFTP ve SSH bölümünün en üstünde tek
   bir kutu (`ConnectionDetails`, `connectionDetails` ekran parçası), erişim kapalıyken de ve onu
   değiştiremeyen okuyan için de: durum, kullanıcı adı, parolanın durumu (asla değeri; erişim
   kapalıyken kilitli tutulan parola belirlenmiş sayılır), SFTP'nin ve FTP'nin sunucusu ve portu,
   başlangıç klasörü ve üstündeki kapalı `/`, her biri Kopyala ile. `server.ftp_installed` yanlışsa
   hiçbir FTP yolu sunulmaz. Değişiklik listesi, Ajanın türünden ve eyleminden kurulan düz
   cümlelerdir; yönetici hedefi de okur. Aynı kutu bir veritabanının kartını açar.
2. Programlar ve dosya yöneticisi (PR #413, web ve belgeler): SFTP (ya da SSH) ile `app/bin`
   (`app/src`) klasörüne, Kopyala ve bir bağlantıyla SFTP klasörü `/<alan adı numarası>/app/bin`,
   asla `public_html` değil; 755 ya da 750 izni; çalışırken derleyen ortamlar (`--jitless` ya da
   bir Node.js sitesi); veritabanını zamanlanmış görevle ya da İçe aktar ile kurmak; dosya
   yöneticisi `public_html` adını ve 10 MB sınırını söyler; BPF eksiği satırı iki kuralını ve kimin
   ne yapacağını anar.
3. PR #416: Ortam değişkenleri penceresi (sıkışık satırlar, "Birkaç tane yapıştır"); henüz
   dinlemeyen, etkin olduktan sonra `runtimeAppStartTimeout` (2 dakika) içinde okunan etkin bir
   program `not_listening` değil `starting` olur (Ajanın `ActiveEnterTimestampMonotonic` değerinden
   `active_for_ms`; okuma hiçbir şey başlatmaz); dışarıdan bağlantılar bölümü neden okunamadığını
   söyler, son yanıtı salt okunur tutar ve kendiliğinden düzelir; Panel veritabanının numarasını ve
   başarısız adımı günlüğe yazar.
4. Düzeltmeler: Panel, kümeler görünümünün boş listelerini (ve port önizlemesinin oturumlarını)
   `[]` olarak yazar, çünkü net/rpc'nin gob kodlaması boş liste taşımaz; web de eksik ya da null bir
   listeyi boş okur; Ajanın giriş denetimi sözleri SFTP der; 10 MiB'tan büyük bir dosyayı web
   göndermeden, Panel de Ajana sormadan 413 `FILE_TOO_LARGE` ile reddeder (16 MiB gövde sınırı
   aşıldığında da); Programlar sekmesindeki sunucu yolları ve birim adları yöneticinindir (diğer
   herkes için `runtime.independent.customer`); `app_folder_not_owned` durumunun sonraki adımı
   hiçbir okuyanı göremediği bir satıra göndermez.

Hâlâ açık (bu sürümde yok): çalışırken kod derleyen bir program, program türünün koruması içinde
`--jitless` ister; dosya yöneticisi en çok 10 MB'lık tek dosya alır ve hiçbir arşivi açmaz;
"başlıyor" en çok iki dakikalık başlangıç beklemesi kadar sürer; alpha.153 ile alpha.158 arasının
kalan riskleri sürer. Sürüm sırası 158 → 159; şema 81 kalır (geçiş yok). Laboratuvar denetimi:
5 Aralık 2026'da bitti (bir tur ve son düzeltmelerden sonra ikinci bir bakış; sürüm notlarının
"Laboratuvarda denenenler" bölümü). Hiçbir P0 işi kapanmadı.

**alpha.160 — Node.js ve Java programları için ayar (6 Aralık 2026'da yayımlandı)**
Yayımlanmış alpha.159 üzerinde bir sürüm; `release/v0.1.0-alpha.160` dalından açılan sürüm PR'ı #421,
PR #414'ü (`feature/program-jit`, D-049, sahibin 5 Aralık 2026 kararı) bir birleştirme commit'iyle
taşır. Yayımlandıktan sonra kapanır. Satır 83'e bakın.
1. Ayar (`runtime_apps.jit`, yalnız program türü, varsayılan kapalı): Kaydet ile kaydedilir,
   yalnız kişinin bastığı bir Yayına al ile uygulanır; açıkken birim `MemoryDenyWriteExecute=yes`
   olmadan (bir açıklama ve `# celikpanel-program-jit: yes` işaretiyle) yazılır, kanıt `no` değerini
   ve sahibin kendi `yes` değerini kabul eder; kapalıyken `no` değerini reddeder. Korumalı alan
   kuşağı 3 kalır; var olan hiçbir birim yeniden yazılmaz.
2. `program_jit` izni: 082 geçişi onu `program_apps` tutan her açık hak takımına ekler; Sınırsız
   takımlar onu kendiliğinden alır; planlar ve bayiler yalnız daraltır; denetim anında yönetici olan
   planlarla sınırlanmaz. Oluşturma (`jit_create_not_granted`) ve Ayarlar
   (`jit_settings_not_granted`) izin olmadan açmayı reddeder; açık tutan bir kayıt kabul edilir.
   Ayarlar yazımı eski değere ve çalışan bir işlem olmamasına bağlıdır (`settings_changed`, `busy`).
3. Sonradan kapatılan bir yetki: istek ve yayına alma işlemi Yayına al'ı doğrulamada ve
   birim yazılmadan hemen önce yeniden, birim yazımında sürdürülen bir yayına almada da reddeder
   (`jit_not_granted`, izni veren adıyla); Panelin kayıtlarını okuyamayan bir denetim
   `gate_unread` (bilinmeyen) ile biter. Başlat, Durdur, Yeniden başlat, ortam değişkenleri, günlük
   ve kaldırma açık kalır.
4. Durum okuması yüklü `MemoryDenyWriteExecute` değerini ve birim dosyasının satırı dışarıda bırakıp
   bırakmadığını ya da taşıyıp taşımadığını bildirir; kart böylece "Bir sonraki Yayına al’da
   uygulanır" durumunu sahibin kendi drop-in'inden iki yönde de ayırır (yalnız gösterim).
5. Risk özeti: yüklenen programlar için `jit_memory`; iki tür için de `loopback_port` ve
   `other_ports` yerine uygulandığı gibi yazılmış `own_port`, `inside_services` ve `other_listen`.
   Özet (digest) yüklenen programlar ve kaynaktan derlemeli ya da derlemesiz Python uygulamaları
   için değişir (`offer_stale`); alpha.159'un kaynaktan derleme özeti yalnız kutuyu işaretli
   başlatır. Kart Başlat ve Yeniden başlat düğmelerini yalnız bir bekleme, bir askı ve kabul
   edilmemiş düşük bir düzey için kapatır, kapalı türü ve kimin işlem yapacağını adlandırır.

Hâlâ açık (bu sürümde yok): yöneticinin ayarı açık programların bir listesi yoktur; Türkçe kartta
sunucunun İngilizce başlama hatası satırı; program oluşturmak `app/bin` oluşturmaz; Ajan birimi
yazdıktan sonra kesilen ve sürdürülürken reddedilen bir yayına alma o birimi Başlat için bırakır;
eski yayına alma denetimi Panel veritabanının okunamamasını `agent_unreachable` olarak bildirir;
bir program 127.0.0.1'deki ve yerel soketlerdeki hizmetlere ulaşır (risk özeti artık bunu söyler);
alpha.153 ile alpha.159 arasının kalan riskleri sürer. Sürüm sırası 159 → 160; şema 81 → 82 (082
geçişi, yalnız ekleme; geri dönüş güncelleme öncesi anlık kopyanın geri yüklenmesidir).
Laboratuvar denetimi: 6 Aralık 2026'da bitti (son iki düzeltme turundan önceki bir derlemeyle bir
tur, ardından son derlemenin kısa denemesi; sürüm notlarının "Laboratuvarda denenenler" bölümü);
karşılaşılanlar notların bilinen sınırlarındadır. Hiçbir P0 işi kapanmadı.

**alpha.161 — Arch Linux'ta PostgreSQL yerel girişleri denetler; Arch Linux deneyseldir; Mağaza ve Katalog yönetimi doğru olanı söyler (6 Aralık 2026'da yayımlandı)**
Yayımlanmış alpha.160 üzerine bir güvenlik sürümü; `release/v0.1.0-alpha.161` dalından açılan
sürüm PR'ı #424, PR #420'yi (`security/arch-pg-local-auth`) ve PR #423'ü (`fix/store-clarity`)
birleştirme commit'leriyle taşır, ve D-051 (sahibin 6 Aralık 2026 tarihli kararı). Yayımlandıktan sonra kapanır. Bkz. satır 84.
1. CelikPanel'in Arch Linux'ta oluşturduğu bir PostgreSQL kümesi `--auth-local=peer` ve
   `--auth-host=scram-sha-256` ile oluşturulur. `pg_hba.conf` dosyası hâlâ tam olarak initdb'nin
   yapılandırılmamış kuralları olan bir küme (CelikPanel'in doğrulanmış uzaktan erişim bloğu bir
   yana) yan kapılar adımıyla bir kez değiştirilir; Panel açıldıktan yaklaşık 3 dakika sonra ve
   hizmet değişikliği kilidi tutulurken asla: `local all all` önüne `local all postgres peer`,
   `local all all` ve geri döngü satırlarına `scram-sha-256` (ya da `md5`), yerel çoğaltmaya
   `peer`; yapılandırma düzenleyicisinin yazımı (dosyanın yanında yedek, PostgreSQL'e sorulur,
   yeniden yükleme, asla yeniden başlatma yok); Ajan'ın özel durumundaki `pg-local-auth.json`
   kaydı.
2. Salt-okur bir ön denetim değişikliği şu durumlarda durdurur: kullanılabilir parolası olmayan
   giriş rolleri, soketten görülen programlar (adlandırılır, hatırlanır, sonra "Değişikliği şimdi
   yap"), parolası saklı doğrulayıcıyla eşleşmeyen ya da soketten yönetici olarak giren yerel bir
   kayıt ve henüz açılmamış CelikPanel hesabı (yalnız değişiklik yapılmak üzereyken açılır).
   Sahibin dosyası, sahibin geri alması ve adı `postgres` olmayan bir yönetici rolü, Erişim
   kuralları düzenleyicisinin kabul ettiği tek bir çözümle sunucunun yöneticisine bırakılır.
3. Arch Linux'ta MariaDB `--skip-test-db` ile kurulur; mevcut bir veri dizininde adı olmayan ilk
   kurulum hesapları ve `test` ile `test\_%` üzerindeki `PUBLIC` yetkileri tam yazıldıkları gibi
   duruyorlarsa `FLUSH PRIVILEGES` ile kaldırılır; hiçbir veritabanı silinmez.
4. D-051: Arch Linux deneyseldir; sürüm adayları Debian ve Ubuntu'da denenir. Sitenin sistemler
   tablosu ve özeti, kurulum aracının Arch Linux'taki satırı, panelin sistem açıklaması ve kurulum
   sihirbazının PowerDNS satırı bunu söyler. Hiçbir kod yolu değişmez.
5. PR #423: yöneticinin Mağazası mevcut koşullu bileşen denetimini
   (`POST /api/v1/managed-services/scan?max_age_seconds=300`) kendisi gönderir, kartların üstünde
   tek bir satırla; bilinmeyen bir durum asla "desteklenmiyor" diye adlandırılmaz. Katalog yönetimi
   eksik koruma uyarısını bir kez ve eksik kodları yerine sözlerle gösterir; dağıtım Python'unun
   nedeni bir koddur (`RuntimePythonResponse.code`) ve okurun dilinde sözlendirilir. Tür sunucuda
   sunulmadığı için reddedilen bir Kaydet ya da Yayına al, `server` nedenli ve eylemsiz `NOT_OFFERED`
   yanıtı alır; Programlar sekmesi, başkasının kaldırdığı bir uyarı gösterirken her 20 saniyede bir
   yeniden okur. Programlar'daki her işlem kilitli ilerleme penceresinde çalışır; bir hata tek
   kutudur, saklanan iletiden okuma anında ayrıştırılan parametrelerle koduna göre sözlendirilir
   (`published`, `vars`, `output`, `output_from`; yeni hiçbir şey saklanmaz) ve sitenin
   ziyaretçilerinin ne aldığını söyler. Risk özeti ve özeti değişmez.

Hâlâ açık (bu sürümde yok): başarısız bir yeniden yayına almadan sonra yeni program sitenin
ziyaretçilerine yanıt vermeyi sürdürür; Şu anki sorunlar PostgreSQL giriş durumlarını taşımaz; bu etkinlik
satırlarının ayrıntı satırı Türkçe sayfada İngilizcedir; soketten görülen roller bir Ajan yeniden
başlatmasından sonra yalnız kaydında hatırlanır; son turun düzeltmeleri yalnız testlerle
kanıtlandı; `md5` sonradan sıkılaştırılmaz; CelikPanel'in veritabanı kullanıcıları için sakladığı
parolalar değişiklikten önce karşılaştırılmaz; soket klasörü olarak yazılmış bir kayıt denetlenmez;
alpha.153 ile alpha.160 arasının kalan riskleri sürer. Sürüm sırası 160 → 161; şema 82 kalır (geçiş
yok, yeni ayar satırı yok). Laboratuvar denetimi: 6 Aralık 2026'daki Arch Linux laboratuvarı son
küçük turdan önceki başta çalıştı; son derlemenin kısa denemesi 6 Aralık 2026'da Debian ve Ubuntu'da durduran bir kusur olmadan çalıştı. Hiçbir
P0 işi kapanmadı.

**alpha.162 — Web siteleri kendi sunucularında yalnız ihtiyaç duyduklarına ulaşır, bir program yalnız kendi portunda yanıt verir (10 Aralık 2026'da yayımlandı)**
Yayımlanmış alpha.161 üzerine bir güvenlik sürümü; `release/v0.1.0-alpha.162` dalından açılan
sürüm PR'ı #430, PR #401'i (`sandbox/r4a-reach-table`) bir birleştirme commit'iyle taşır (çakışma yok;
birleşik ağaç PR #401'in baş ağacıdır). Yayımlandıktan sonra kapanır. Bkz. satır 85.
1. Gönderen hesaba (`meta skuid`, site hesaplarının uid'leri) göre karar veren tek bir yerel
   nftables tablosu, `inet celikpanel_reach`, bir site hesabının her sürecini kapsar (programlar,
   görevler, ortak ve kendi hizmetindeki PHP, SSH). Bu sunucunun kendi adreslerinde bir site yalnız
   `/etc/resolv.conf`'un adlandırdığı çözümleyicilerdeki DNS'e (ürünün DNS sunucusunun TCP 53'ü
   tuttuğu yerde yalnız UDP), 80/443'e, veritabanı portlarına, posta giriş portlarına (aynı anda
   beşinci yeni bağlantı kesilir), kendi programlarının portlarına ve sahibin kayıtlarına ulaşır;
   sabit kapalı liste (`ReachClosedPorts`) ve diğer her şey hemen reddedilir (TCP sıfırlama); bulut
   meta veri adresleri reddedilir. Port koruyucusu sitenin kendisine ait olmayan bir porttan gelen
   SYN-ACK'i düşürür. `docs/SITE-SANDBOX.tr.md` §11.
2. Dosyalar ve birimler: `/usr/lib/celikpanel-sandbox/reach.nft` (D-031 yönetimli; sahibin bir
   değişikliği korunur), `/etc/celikpanel-reach/allow.nft` (sahibin; bir kez 0600 oluşturulur, asla
   yeniden yazılmaz; `owner_allow` kapalı portlardan yalnız 22, 6379 ve 11211'i, tek bir hesaba
   açar), `celikpanel-reach.service` (açılışta, `WantedBy=sysinit.target`, panel olmadan) ve
   koruyucunun birimi ve zamanlayıcısı (her 30 sn). Sahibin "kapalı" kararına (devre dışı,
   maskelenmiş, birim kaldırılmış) uyulur; Yeniden aç onu geri alır. Ajan'ın `reach-model.json`
   kaydı türetilmiş durumdur (okunamazsa yeniden kurulur).
3. İlk yükleme, panelin açılışından dört dakika sonraki adımıdır, bir güncellemenin içinde asla
   (`tryBackgroundServiceMutation`); kayıtlar bir program başlamadan önce ve yeni bir sitenin
   hesabı oluşur oluşmaz yazılır. Şu anki sorunlar'da her durum ve reddedilen her site ve port için
   bir satır vardır (bir sitenin yaptığından üretilmiş komut yok). Sözler: müşterinin 25 numaralı
   port bloğu, Başlat, barındırma ve yeni site retleri, Node.js ortamının ve yapay zekâ
   uygulamalarının hataları (sunucunun İngilizcesi yalnız yöneticiye). Risk özetinin sözleri
   değişir; özeti değişmez (kodlar aynı).

Hâlâ açık (bu sürümde yok): Ubuntu 24.04'te bir site bir hizmetin boş portunu o hizmet yeniden
başlarken tutabilir; hedefi bir ana makine adı olan vekil türünde bir site tablonun dışındadır;
Unix soketleri; ortak PHP hizmeti dağıtımın yeteneklerini korur; çözümleyici ürünün DNS sunucusu
olduğunda TCP üzerinden DNS; yavaş posta kutusu parola denemeleri; düşürülmüş yerel port aralığı
bir sonraki yazıma kadar; başarısız bir ilk yükleme Tekrar dene'yi bekler; laboratuvarın kesin
olmayan satırları (başarısız bir Yeniden aç'ın bir sonraki okumada "kapalı" okunması, değişmiş
dosya satırının "yükler" demesi, tarama satırının düşürülen yanıtları sayması, ikinci port
satırı); diğer sitelerin hesap adları (R4'ün öteki kısmı); alpha.153 ile alpha.161 arasının kalan
riskleri sürer. Sürüm sırası 161 → 162; şema 82 kalır (geçiş yok, yeni ayar satırı yok).
Laboratuvar denetimi: 9 Aralık 2026'da Debian 13 ve Ubuntu 24.04'te son turdan önceki başta bir
deneme (alpha.161'e dönüş denenmedi); son derlemenin kısa denemesi 10 Aralık 2026'da Debian ve
Ubuntu'da durdurucu bir hata olmadan yapıldı. Hiçbir P0 işi kapanmadı ya
da ilerlemedi: laboratuvardaki yeniden başlatma panel varken yapıldı ve tablonun yönetimsiz ya da
kaldırılmış hiçbir kipi denenmedi (P0.5).

**alpha.163 — VPN cihazları yalnız internete, hesapların yedek hedefleri yalnız herkese açık adreslere ulaşır, site programları Ubuntu'da ve Debian 12'de de bulut meta veri adreslerinden uzak durur (11 Aralık 2026'da yayımlandı)**
Yayımlanmış alpha.162 üzerine bir güvenlik sürümü; `release/v0.1.0-alpha.163` dalından açılan
sürüm PR'ı #434, PR #426'yı (`dbmanager/s1-agent`), PR #429'u (`security/vpn-forward-filter`; PR #428'i,
`security/backup-destination-addresses`, taşır) ve PR #432'yi
(`sandbox/address-block-without-bpf-framework`) birleştirme commit'leriyle ve daldaki iki birleştirme
düzeltmesiyle taşır. Yayımlandıktan sonra kapanır. Bkz. satır 86.
1. Herkese açık olmayan adreslerin tek listesi, `internal/netguard` (`InternalIPv4Prefixes`,
   `Judge`, `CheckHost`, `Guard`); vekil türü sitenin hedef denetimi, uzak yedek hedefleri ve VPN
   süzgeci onu okur.
2. VPN (PR #429): `/etc/wireguard/wg0.conf` içindeki yerel bir `PreUp` satırı (işaret
   `celikpanel-vpn-filter-v1`) `inet celikpanel_vpn` içine üç zinciri arayüz oluşmadan önce yükler:
   bir cihazın trafiği yalnız başka makinelerin herkese açık adreslerine, adres çevirme arayüzünden
   iletilir; cihazdan cihaza, IPv6, TCP 25 ve herkese açık olmayan liste düşürülür; root dışındaki
   herhangi bir hesaptan `wg0`'a giden yeni bir akış düşürülür. Eski biçimli bir sunucuda panelin
   adımı (açılıştan yaklaşık üç dakika sonra, beşer dakika arayla 12 deneme, arka plan kirasıyla)
   zincirleri tek bir nft işlemiyle çalışırken ekler, sonra satırı yazar; arayüz asla kapatılmaz.
   Sahibin değiştirdiği bir yapılandırma ya da çalışan tablo olduğu gibi bırakılır ve Şu anki
   sorunlar'da eklenecek satırla adlandırılır; sahibin çıkardığı bir satır asla geri konmaz. Yanıt
   var olan `vpn_forward_filter_v1` ayar satırında tutulur.
3. Uzak yedek hedefleri (PR #428): bir bayiye ya da müşteriye ait bir hedefe yalnız başka bir
   makinenin herkese açık adresinde ulaşılır; deneme ve kayıtta ve yeniden bağlantıda (S3 ve SFTP)
   değerlendirilir; daha önce kaydedilmiş bir hedef bir sonraki çalışmasında hiçbir bağlantıdan önce
   reddedilir; yöneticinin hedefleri değişmez; teknik ayrıntı yöneticinindir.
4. Meta veri engeli (PR #432): site programları, Python uygulamaları, hizmet uygulamaları, Node.js
   siteleri, bir sitenin kendi PHP hizmeti, zamanlanmış görevler ve araç adımları, birleşik cgroup
   hiyerarşisinin olduğu ve sunucunun hiçbir çözümleyicisinin meta veri adreslerinin içinde olmadığı
   her yerde (`AddressBlockEnforced`) bu adresler için `IPAddressDeny=` taşır; artık yalnız
   systemd'nin BPF çerçevesi olan yerde değil. Yan kapılar adımı satırı CelikPanel'in değişmemiş
   birimlerinde yerinde ekler ya da çıkarır, hiçbir şeyi yeniden başlatmaz ve görevleri bir kez yeniden oluşturur (systemd, birimler için ve görevi olan her site için dosyalarını yeniden okur). İki not (çözümleyici içeride, konteyner)
   hiçbir şeyi kapatmaz; risk özetlerinin özetleri değişmez.
5. Veritabanı aracının ilk bölümü (PR #426, D-050): Ajan aracın birimlerini oluşturabilir,
   mühürleyebilir, geri okuyabilir, hazırlayabilir ve durdurabilir; derlemesi programı taşımaz
   (`DBM_NOT_CARRIED`; programı taşıyan ilk sürüm alpha.168'dir), hiçbir şey sunulmaz ve dönüşün `rollback.sh` dosyası aracın birimlerini
   durdurur. PR #432 ile birleşince aracın meta veri engeli BPF çerçevesine değil, program türünün
   kendi koşuluna (`AddressBlockEnforced`) uyar.

Hâlâ açık (bu sürümde yok): Ubuntu 22.04 ve Debian 12 ölçülmedi; Ubuntu 24.04'te çalışan bir Node.js sitesi ve bir sitenin kendi PHP hizmeti, biriminden çıkarılan satıra yeniden başlatılana kadar tabi kalır; ortak PHP hizmeti, bir sitenin
hesabıyla çalıştırılan komutlar, SSH ve SFTP oturumları ve henüz sınırlarının içine alınmamış
sitelerin görevleri meta veri satırı taşımaz; cgroup soket süzgeci olmayan bir çekirdek algılanmaz;
VPN'in yazılı sınırları (sunucunun herkese açık ve tünel adreslerinde sunduklarına güvenlik
duvarının izin verdiği ölçüde ulaşılır; bilinmeyen bir herkese açık adresteki sağlayıcı iç hizmeti;
yeri değişen varsayılan yol; sahibin yalnız çalışan kurallara eklediği süzgeç); bu sunucuya ulaşan
ama hiçbir ağ kartında olmayan bir adresteki, herkese açık adres alanındaki bir sağlayıcı özel
ağındaki ya da bir ağın çeviri önekindeki uzak yedek hedefleri; yalnız vekil sunucuyla internete
çıkan bir sunucuda bir hesabın S3 hedefi; veritabanı aracının açık işleri (gerçek sistem listesinin
6, 8, 10, 11, 12, 14 ve 15. maddeleri; programı taşıyan ilk derlemeden önceki 25 numaralı port
kapısı; PostgreSQL'in adres kurallarının kanıtlanmadığı yerde dışarı bağlantılar); alpha.153 ile
alpha.162 arasının kalan riskleri sürer. Sürüm sırası 162 → 163; şema 82 kalır (geçiş yok, yeni
ayar satırı yok). Laboratuvar denetimi: veritabanı aracının bölümü 10 Aralık 2026'da Debian 13 ve
Ubuntu 24.04'te durdurucu bir hata olmadan; son derleme 11 Aralık 2026'da Debian 13 ve Ubuntu 24.04'te Güncellemeler ekranından güncellenerek denendi; hiçbir ziyaretçi, oturum ya da hizmet etkilenmedi; karşılaşılanlar notların bilinen sınırlarındadır.
Hiçbir P0 işi kapanmadı ya da ilerlemedi: PR #429 ve PR #426 P0.5'i, PR #432 P0.1'i adlandırır ve
yönetimsiz, kaldırılmış ya da yerel güncelleme/geri alma denemesi yapılmadı.

**alpha.145'ten sonraki plan (sahip, 22 ve 23 Kasım 2026)**
Sahip 22 Kasım'da sunucularına riskli hiçbir değişikliğin gönderilmemesini, 23 Kasım'da üründe
bilinen güvenlik açığı olmamasını ve ilk betanın bir an önce çıkmasını istedi. Aşağıdakiler için söz
verilen bir sürüm numarası ya da tarih yoktur.

- **Müşteri ayırma — ilk betadan önce ZORUNLU.** R1, yan kapılar (PR #348: veritabanı araçları ve
  web postası kendi hesaplarında, kullanılmayan hazır PHP-FPM havuzu kapalı, `at` site hesaplarına
  kapalı, CelikPanel dışında eklenen zamanlanmış görev satırları gösterilir), R2a, plan sınırları ve
  veritabanı süre sınırlarıyla site başına bir dilim (PR #349), ve R2b, bir sitenin zamanlanmış
  görevleri sınırlarının içinde zamanlayıcı olarak (PR #353), kendi dallarında yapıldı ve bağımsız
  olarak incelendi. Birer birer, her biri bağımsız incelemelerinden ve kendi laboratuvar denemesinden
  sonra kendi sürümü olarak çıkar; her biri öncesinde sahibe sade sözlerle anlatılır (her güncellemeyi
  kendisi kurar). R3 (site başına bir PHP hizmeti, sitenin korumalı alanının içinde) güncellemeden
  sonra oluşturulan PHP siteleri için yapıldı, alpha.157'de yayımlandı (PR #397, sürüm PR'ı #404 ile taşındı); var olan PHP siteleri
  taşınmaz. R4 (siteler arasında sunucunun iç adresi üzerinden erişim yok; diğer sitelerin hesap
  adları görünmez): ilk kısmı, web sitelerinin kendi sunucularında nelere ulaşabileceği (PR #401),
  alpha.162'de yayımlandı (sürüm PR'ı #430 ile taşındı); diğer sitelerin hesap adlarının bir sitenin kendi
  koduna görünmemesi beta.1'de yayımlandı (PR #466 ve PR #482, sürüm PR'ı #475 ile taşındı).
- **İlk betadan önce bilinen güvenlik açıklarının tek listesi (açık).** İlk beta bilinen güvenlik
  açığı olmadan çıkar; bu liste önce kapanır ya da her maddesi sahibe anlatılır. Her biri nerede
  planlandığıyla:
  - müşteri ayırma dilimleri: R1 — alpha.147'de yayımlandı; R2a (PR #349) — alpha.148'de yayımlandı; R2b
    (PR #353) — alpha.150'de yayımlandı (sürüm PR'ı #376'ya katıldı); R3 — panel ve Ajan PHP'si
    kendine ait bir hizmette çalışan bir siteyi okur ve kabul eder, alpha.155'te yayımlandı (PR #395,
    sürüm PR'ı #396'ya katıldı; böyle bir hizmet kurmaz); güncellemeden sonra oluşturulan her PHP
    sitesi sınırlarının içinde kendine ait bir PHP hizmetinde, alpha.157'de yayımlandı (PR #397, sürüm PR'ı #404 ile taşındı);
    güncellemeden önce var olan PHP siteleri taşınmaz — açık; R4 — web sitelerinin kendi
    sunucularında nelere ulaşabileceği (PR #401) — alpha.162'de yayımlandı (sürüm PR'ı #430 ile taşındı); diğer sitelerin hesap adları
    bir sitenin kendi koduna görünmez — beta.1'de yayımlandı (PR #466 ve PR #482, sürüm PR'ı #475 ile
    taşındı; kalanlar notlarının bilinen sınırlarındadır);
  - sunucudaki bir PostgreSQL kullanıcısıyla (başka bir müşterininki ya da CelikPanel'in kendi
    hesabı) aynı adı taşıyan ve PostgreSQL'in yerel `peer` kuralının parolasız içeri aldığı bir site
    hesabı — yeni siteler, yeni veritabanı kullanıcıları ve veritabanı taşıma işlemleri için
    reddedilir, var olan eşleşmeler Şu anki sorunlar'da listelenir, alpha.158'de yayımlandı (PR #403,
    sürüm PR'ı #409 ile taşındı); var olan eşleşmeler yeniden adlandırılmaz ve `/etc/passwd` dışındaki
    hesaplar karşılaştırılmaz — açık;
  - veritabanını PostgreSQL yöneticisinin yetkileriyle okuyup yükleyen, bir PostgreSQL
    veritabanının başka bir kümeye kopyası — kopya kapatılarak kapandı, alpha.158'de yayımlandı (PR #411,
    sürüm PR'ı #409 ile taşındı): panel ve Ajan onu hiçbir şey okunmadan reddeder, daha önce yapılmış
    bir taşıma satır sayılmadan tamamlanır. Bu, aşağıdaki satırı kapatmaz: bir veritabanını
    sahiplerinin haklarıyla taşımak yapılmadı;
  - var olan sitelerin ancak yöneticinin basmasıyla sınırlarının içine girmesi (kimsenin basmadığı bir
    sunucuda hiçbiri girmemişti) — alpha.150'de yayımlandı (D-048: her site kendiliğinden);
  - uzak veritabanı süzgecinin koruma zamanlayıcısı bulut görüntülerinde açılışta bir sıralama
    döngüsü kurduğu için veritabanı portlarının açılışta 30 saniyeye kadar adres süzgeci olmadan
    kalması ya da sunucunun yarı açılmış kalması — alpha.151'de yayımlandı (PR #378, sürüm PR'ı #379'a katıldı);
  - panelin ajanının, panelin sözüyle bir veritabanı yönetici hesabını değiştirmesi, kaldırılan bir
    kullanıcının nesnelerini yönetici bir sahibe ya da panelin kendi veritabanı hesabına vermesi ya da bir
    sistem veritabanını silmesi — alpha.149'da yayımlandı
    (PR #370, sürüm PR'ına katıldı);
  - aynı alan adı altında başka bir ana makine adındaki bir web sitesinin koyabildiği, gölgeleyebildiği
    ya da değiştirebildiği giriş çerezleri; "Farklı giriş yap" ve "Çıkış yap"tan (ya da oturumun başka
    bir yolla sona ermesinden) sonra tarayıcıda kalan yönetici girişi; veritabanı araçlarına iletilen
    panel girişi — alpha.148'de yayımlandı (PR #368, PR #349'a birleştirildi);
  - çerez tek başına yetmez: girişin çerezinden fazlasına bağlanması, böylece panelin kendi ana makine
    adındaki (hangi bağlantı noktasında olursa olsun) bir hizmet onu kullanamaz ya da değiştiremez —
    konulmuş ya da değiştirilmiş bir çerez sayfalarda reddedilir, alpha.152'de yayımlandı (PR #381,
    sürüm PR'ı #382'ye katıldı); böyle bir hizmetin okuduğu bir çerezin tek başına işe yaramaması için
    kanıt zorunlu, alpha.154'te yayımlandı (PR #386, sürüm PR'ı #391'e katıldı); böyle bir hizmet kişinin girişini
    hâlâ kapatabilir ve açık bir araca kişinin kendi ağ adresinden ulaşabilir (alpha.154 notlarındaki
    kalan riskler) — açık;
  - veritabanı araçları kendi kökenlerinde — panelin ana makine adının kendi portunda (1924; sahibin
    24 Kasım 2026 kararı), panelin kökeninde araç içeriği yok ve araçların çerezleri panelde,
    alpha.153'te yayımlandı (PR #383, sürüm PR'ı #385'e katıldı); boşta kalma ayarının açık bir araç
    penceresine karşı da işlemesi, alpha.155'te yayımlandı (PR #392, sürüm PR'ı #396'ya katıldı);
    hâlâ panelin ana makine adını
    paylaşırlar (alpha.153 ve alpha.155 notlarındaki kalan riskler: bir aracın sayfasındaki bir betik
    ya da iki çerezi de kişinin kendi ağ adresinden kullanan böyle bir hizmet, bir araç açıkken o
    panel oturumunu açık tutabilir) — açık; araçların `127.0.0.1:8306` üzerindeki yerel sunucusu,
    yan kapılar adımı bir açılıştan sonra çalıştığında yalnız panelin anahtarını yanıtlar,
    alpha.156'da yayımlandı (PR #393, sürüm PR'ı #400 ile taşındı); web sunucusunun hesabına ait bir süreç araçların PHP'siyle hâlâ FastCGI
    üzerinden doğrudan konuşabilir (alpha.156 notlarındaki kalan riskler) — açık;
  - sahiplerinin haklarıyla PostgreSQL sunucu taşıması — şerit açık, planlanmadı
    (alpha.158'den beri panel başka bir kümeye kopya yapmaz; sunucunun yöneticisi bir veritabanını
    sunucuda taşır);
  - diğer hesapların okuyabildiği posta arama dosyaları — planlanmadı;
  - yedek hedefi denemesi (birinin adına bir hedefe ulaşmak) — bir bayinin ya da müşterinin
    hedefine yalnız başka bir makinenin herkese açık adresinde ulaşılır, alpha.163'te yayımlandı
    (PR #428, sürüm PR'ı #434 ile taşındı); alpha.163 notlarındaki sınırlar açık kalır;
  - tek bir ağı paylaşan VPN eşleri — bir cihazın trafiği yalnız başka makinelerin herkese açık
    adreslerine iletilir, cihazdan cihaza reddedilir, alpha.163'te yayımlandı (PR #429, sürüm PR'ı
    #434 ile taşındı); alpha.163 notlarındaki VPN sınırları açık kalır;
  - systemd'nin BPF çerçevesi olmayan yerde (Ubuntu 22.04, Ubuntu 24.04, Debian 12) bulut meta veri
    engeli olmayan site programları — alpha.163'te yayımlandı (PR #432, sürüm PR'ı #434 ile
    taşındı); Ubuntu 22.04 ve Debian 12 ölçülmedi;
  - eski MariaDB joker hakları — planlanmadı;
  - çalışma ortamları klasörü — planlanmadı;
  - iç gönderim adresi ve web postasının yerel kapısı üzerinden parola denemesi (istemci adresine göre
    çalışan bir sınır bunu görmez) — planlanmadı;
  - ortak web hesabında kalan programların trafik günlüklerini okuması — R1/R2a'da planlandı.
- **PostgreSQL sunucu taşıması — şerit açık.** Bir veritabanını sahiplerinin haklarıyla başka bir
  PostgreSQL kümesine taşımak (aşağıda güvenlik dizisi 6. madde, kabul listesi açık).
- **Lisans 1. aşama ve yeni site — sahibi bekliyor.** Lisans 1. aşama (PR #327): süresi geçmiş ya
  da doğrulanamayan lisans hiçbir güvenlik işlemini ve başka bir sunucunun işini engellemez; süre
  bitimi uyarıları (D-047); sahibin laboratuvar kararını bekliyor. Yeni celikpanel.net sitesi
  (PR #333) sahibin yayımla demesini bekliyor.
- **Açık: hâlâ tarayıcının isteğiyle çalışan değişiklikler.** alpha.144'ün ayırdığı dört yolun
  dışında başka panel değişiklikleri tarayıcının isteğini hâlâ aracının işine geçirir: sunucu
  çalışırken sayfadan ayrılınırsa değişiklik sunucuda panelin kaydı olmadan bitebilir ya da yalnız
  yanıtı kaybolur (zamanlanmış görevler, posta yönlendiricileri ve her şeyi yakalayan adres, bir posta
  kutusunun parolası, boyut sınırı ve silinmesi, DKIM, bir sitenin SSL ve PHP ayarları, dosya
  erişimi, DNS kurulumu ve DNSSEC, VPN, bir yedeği silmek, katalog uygulamaları, veritabanı içe
  aktarma ve diğerleri). İşleyiciye göre, geride ne kaldığıyla birlikte liste PR #355'te ("6c");
  her biri kendi sınırına dek, istek kimliği başına bir kez çalışacak (D-029).
- **Karar verildi, planlandı, yapılmadı (sahip, 22 Kasım 2026): sunucunun kendi alan adının altındaki
  adlar.** Bir sunucu müşterilere kendi alan adının altında ad yalnız yöneticinin açık izniyle
  verebilir.

**Taşınanlar (sürüm atanmadı)**
1. PostgreSQL şablonları SQL_ASCII olan (sahibin Ubuntu 24.04 sunucusu gibi C yerel ayarıyla
   kurulmuş) bir sunucuda laboratuvar denemesi: sayfadan oluşturulan UTF-8 veritabanı, bir
   SQL_ASCII veritabanının kartındaki uyarı ve UTF-8 olmayan bir baytta durmasıyla UTF-8'e
   Kopyala. alpha.141 laboratuvarının sunucularında yalnız UTF-8 kümeler vardı; bunlar yalnız
   testlerde, özel veritabanı sunucularında çalıştı (alpha.141 laboratuvarı).
2. Uzak bir yedeğin nereden geldiğinin işareti: panel kendi yaptığı paketleri işaretler, geri
   yükleme bir paketin bu panelden gelmediğini söyler; asla bir kapı değil, paket panelsiz de geri
   yüklenebilir kalmalı (alpha.141 incelemesi).
3. Open WebUI geri çekildiğinden beri hiçbir katalog uygulamasının kullanmadığı Python hizmet
   uygulaması yolu sonraki bir temizlikte kaldırılır (sahip, 20 Kasım 2026).
4. PostgreSQL: veritabanı oluşturulurken isteğe bağlı bir sıralama dili ve UTF-8 olmayan bir
   veritabanı için yerinde "UTF-8'e dönüştür" (alpha.141).
5. Alan adının adını taşımayan veritabanı ve veritabanı kullanıcısı adları (alpha.141 incelemesi).
6. PostgreSQL: bir geri yüklemeden sonra panelin veritabanına eklediği kullanıcılar, geri yüklemenin
   yeniden kurduğu nesnelerdeki haklarını geri alır; bugün alpha.141'den önce olduğu gibi onlarsız
   kalırlar (alpha.141 incelemesi).
7. MariaDB olayları (event) bir yedeğin veritabanı dökümüne girer (alpha.141 incelemesi).
8. alpha.140 laboratuvarının yapay zekâ uygulamalarında ulaşamadıkları: hem bir program hem bir
   yapay zekâ uygulaması tutan bir alan adı (iki kart; uygulama kuruluyken yayına alma reddi;
   ikisinden birini kaldırma) ve n8n sunulduğu halde Node.js 24 eksikken müşterinin "Node.js'i
   yönetici kurar" satırı. n8n (Debian 13) o laboratuvarda ekranın yolundan kuruldu.
9. İki saati karıştıran bir yer daha: `cmd/panel/database_remote_start.go:42`, kayıtlı kabul
   zamanı değiştirilebilir güncelleme saatinden (`panelUpdateNow`) gelen
   `panelUpdateRecentlyAdmitted`'a gerçek zamanı veriyor; henüz sabit tarihli bir test oraya
   ulaşmıyor (disk kullanımı saatini düzeltirken bulundu, PR #328).
10. PostgreSQL artıkları testi saatini 8 Kasım 2026'ya sabitliyor ve yeni yazılmış bir dosyanın
   gerçek zamanıyla karşılaştırıyor (`cmd/agent/pg_leftovers_test.go:51`); makinenin saati
   9 Ekim 2026'dan sonra olduğu sürece zararsız, ama tarihe bağlı olmamalı.
11. Güncelleme paket yöneticisini ya da başka bir işlemi beklerken güncellemenin sunucu denetimi
   adımında canlı bir "… bekleniyor" durumu. Bugün güncelleyicinin kendi satırları sahibin
   okuyabileceği hiçbir yerde tutulmuyor (Agent bir hatanın yalnız son satırını saklar);
   güncelleyicinin neyi beklediğini panele söylemesinin bir yolu gerekir (alpha.137 laboratuvarı;
   2. denemede yine görüldü).
12. Bileşen kaldırma penceresinin "Kaldır" düğmesi pencere hâlâ "…okunuyor…" derken basılabiliyor
   ve o zaman hiçbir şey yapmıyor.
13. Başlatılamayan bir kurtarma denetleyicisi (örneğin dosyası çalıştırılamıyorsa) "desteklenmeyen
   protokol" olarak bildiriliyor; bildirim gerçekte ne olduğunu söyler.
14. Panelin arka plan işleri (otomatik DKIM, saklama döngüsü) kapanışta veritabanı kapanmadan önce
   durdurulur ve bitmeleri beklenir (bugün zararsız "database is closed" günlük satırları
   bırakıyorlar).
15. Bir durdurmanın "bilinmiyor" bıraktığı otomatik DKIM kaydı sonraki açılışta sürdürülür (bugün
   bunu yalnız kartın "Tekrar dene" düğmesi yapıyor).
16. Panel, saklanan bir öğenin kaydını kaldırmakla denetim satırını yazmak arasında kapanırsa o tek
   denetim satırı eksik kalabiliyor; ikisi aynı adımda yazılır.
17. CelikPanel'in motor hesabının geride kalmış kopyaları kendiliğinden onarılır.
18. Kullanıcının hesaplarını bırakan bir silmeden sonra aynı adla veritabanı açma reddi, adı
   neyin boşa çıkaracağını okuyanın dilinde söyler.
19. PostgreSQL: başka bir veritabanına eklenen kullanıcı, veritabanının kendi kullanıcısına ait
   tablolarda da hak alır.
20. Eklenen bir kullanıcıyı kaldırmak, hesabı kalırken artık "kaldırıldı" demez.
21. Veritabanları listesinde boyutlar, bütün liste için tek seferde okunarak.
22. Önceki sürümlerin alan adı silmelerinin posta ve yedek dışında bıraktıkları: sitenin
   günlükleri, sahipsiz bir crontab, sertifika denetim klasörü, motorlarda duran ve hiçbir
   listenin göstermediği veritabanları ve kullanıcılar.
23. alpha.135 laboratuvarının kusurları: açık Alan Adları sekmesi başka yerde yapılan silmeyi
   izler; yerine bağlantı konmuş tutulan klasör bağlantı durdukça listede kalır; yarıda kalan
   silme yarım silinmiş klasör bırakmaz; "30 gün saklamaya al" sonrasında "Tamamlandı" altında
   "Sunucuda çalışılıyor…" satırı kalmaz; ana sayfa etkinlik akışı tutulan öğeleri sözcüklerle
   anar; alan adı silme sonucundaki haklar paragrafı tek satır olur, kalanı kapalı ayrıntılarda;
   saklama listesindeki klasör yolları kapalı başlar.
24. Önceki sürümler, kitin hazırlığı durduktan sonra aynı sürümün her yeniden denemesinde
   `/usr/libexec/celikpanel/recovery-runtimes/v1/` altında gizli bir `.promote-*` klasöründe
   kurtarma kitinin etkisiz bir kopyasını bırakabiliyordu (alpha.137 artık bırakmaz); zaten var
   olanları hiçbir şey silmiyor (alpha.137 incelemesi).
25. "the host package manager or mutation lock is busy" reddi sahibe "başka bir sunucu işlemi hâlâ
   sürüyor" olarak söyleniyor; paket yöneticisini ya da kilidi adlandırır (alpha.137 incelemesi).
26. "Hazırlık doğrulanamadı" duruşundan sonra girişim biriminin `OnFailure=`'u sürüm kurtarmasını
   başlatıyor; o, paket kilidi boşalınca kurtarma kitinin geçişini kendisi tamamlıyor, sonra "The
   selected recovery entry could not be verified … runtime_changed" yazıyor ve sonraki zamanlayıcı
   çalışmasına dek başarısız işaretli kalıyor; oysa `runtime-status` az önce eski başlatıcının bu
   geçişi kendisi bitiremeyeceğini söylemişti; ne olduğunu söyler, başarısız olmaz (alpha.137
   laboratuvarı 2).
27. Daha eski, durmuş bir güncellemenin kapatılmamış bildirimini hâlâ tutan bir tarayıcı, güncelleme
   kartında en yenisi yerine o eski girişimi (ve onun komutunu değil) gösteriyor; en yeni girişim
   gösterilir (alpha.137 laboratuvarı 2).
28. Posta kutusu bağlantı penceresi, sunucu sunuyorsa, birçok posta programının bu ayarları posta
   adresinden kendiliğinden bulduğunu söyler (kendiliğinden kurulum) (alpha.138 posta kulvarı).
29. Site türü değişikliğinin ya da alan adı silmenin ardındaki, sunucunun kendi İngilizce retleri "the
   Programs tab" ve "the AI & automation tab" yerine "the Programs section" der; sayfanın kendi
   sözleri zaten öyle der (alpha.138).
30. Kullanım kılavuzunun sayfaları ve hesap sayfaları yeni celikpanel.net sitesine uyacak biçimde
   yeniden biçimlendirilir.
31. Roundcube sayfası Türkçe bir sayfada günlüğün altında İngilizce "-- No entries --" satırını
   gösteriyor; okuyanın dilinde söylenir (alpha.139 laboratuvarı).
32. Postanın eksik olduğu yerde Roundcube kurulumu iç rol adlarıyla ("smtp-server, imap-server")
   reddediliyor; Postfix ve Dovecot adlandırılır ve kurulmaları önerilir (alpha.139 laboratuvarı).
33. Çifti zaten katılmış bir sunucuda sunucu kurulumunun özeti, dokunulmayacaklar arasında "katılacak
   sunucu henüz bağlanmadı" satırını listeliyor; nedeni bulunur ve doğrusu söylenir (alpha.139
   laboratuvarı).
34. Sunucu kurulumunun adımlarından yanıtlar değişmeden geçmek, adım başına etkinlik listesine bir
   `server.setup.draft` satırı yazıyor (bir özete giden yolda 15); değişmeyen bir yanıt hiçbir şey
   yazmaz (alpha.139 laboratuvarı).
35. Bileşenler'den kurulan bir Node.js sürümü, HTTPS ile indirilen resmî SHASUMS256.txt dosyasına
   göre denetleniyor, ama o dosyanın PGP imzası (SHASUMS256.txt.asc) denetlenmiyor. İmza,
   CelikPanel'de tutulan Node.js sürüm anahtarlarıyla denetlenir; o anahtarlar değiştiğinde ne
   yapılacağının planıyla birlikte (20 Kasım 2026 çalışma ortamı önerisi).
36. Bitmeyen bir oluşturmanın geri alma adımları, o isteğin az önce yaptığını hâlâ adıyla siliyor
   (alan adı veritabanının kayıt adımı, site kopyası, uygulama kataloğu, WordPress, veritabanı
   araçlarının kopyası); bunlar da silme gibi kimliğe bağlanır (alpha.140 incelemesi).
37. Veritabanı silme, arada aynı adla açılmış ya da istenenden ayırt edemediği bir veritabanıyla
   karşılaşınca panelde girişi bitirmenin kendi yolu yok: yönetici o veritabanını sunucuda kaldırır
   ya da yeniden adlandırır, ardından Sil silmeyi tamamlar. O veritabanını tutup girişi kapatmanın
   bir yolu sunulur (alpha.140 incelemesi).
38. Bir yapay zekâ ya da otomasyon uygulamasının kurulumu, başlamadan önce gereken boş diski (ve
   belleği) denetler ve süren bir kurulum sayfadan durdurulabilir (kalan uygulamalar için).
   alpha.140 laboratuvarında Open WebUI'ın kurulumu 23 GB'lık bir diski %96'ya çıkardı (en yoğun
   anda yaklaşık 15 GB) ve kart onu durdurmanın hiçbir yolunu sunmadı (alpha.140 laboratuvarı).
39. Python onarımının onayı eklediği paketleri (python3-venv, python3.12-venv) adlandırır; bugün
   onay gerektiren başka bir şey olmadığını söylüyor (alpha.140 laboratuvarı).
40. Yanıtı kaybolan bir silmeden sonra "silmeden sonra bu adla bir veritabanı açılmış" cümlesi
   kullanıcılarına dokunulmadığını söylüyor; oysa MariaDB'de kullanıcı ilk basışla zaten
   kaldırılmıştı ve panel onu hâlâ listeliyordu; her kullanıcı için doğrusu söylenir (alpha.140
   laboratuvarı).
41. Bir alan adı silme sırasında veritabanı adımı, veritabanları silinirken yaklaşık 9 sn "İşlenecek
   veritabanı yoktu" diyor (sonuç doğru) (alpha.140 laboratuvarı; alpha.141 laboratuvarında yine
   görüldü).
42. "Silmeden sonra bu adla bir veritabanı açılmış" durumu yöneticinin vereceği bir karardır, hata
   değil; kırmızı hata rengiyle gösterilmez (alpha.140 laboratuvarı).
43. `GET /api/v1/service/operation` en son işlem olarak hâlâ daha eski, başarısız bir genel Node.js
   kurulumunu döndürüyor (alpha.140 laboratuvarı).
44. Sertifika onayı, sunucu hangi sertifika kuruluşuna ayarlanmış olursa olsun "Let's Encrypt"
   diyor; ayarlı olanı adlandırır (alpha.140 laboratuvarı).
45. Dosyada bir istemci komutu ya da veritabanı sahibinin haklarını aşan bir komut bulunduğu için
   reddedilen geri yükleme sayfada genel bir hata gibi okunuyor ("geri yükleme başarılı olmadı,
   güvenlik yedeği yerel listede"); sayfa, işlemin saklanan ayrıntısı gibi nedenini söyler
   (alpha.141 laboratuvarı).
46. Uzak bir hedeften her geri yükleme indirilen paketi sitenin yerel yedek listesinde bırakıyor ve
   aynı adlı bir paketin sonraki geri yüklemesi o yerel kopya silinene dek reddediliyor ("a
   different backup with this name already exists"); indirilen kopya geride kalmaz ya da geri
   yükleme onu kullanır (alpha.141 laboratuvarı).
47. Sunucunun kabul etmediği veritabanı parolası reddi, Türkçe cümlenin altında İngilizce teknik bir
   satır gösteriyor; okuyucunun dilinde söylenir (alpha.141 laboratuvarı).
48. Bir sitenin Yedekler bölümü "bu sitenin yedeğinin neleri içereceği okunamadı" diyor (alpha.141
   güncellemesinden önce ve sonra); nedeni bulunur ve doğrusu söylenir (alpha.141 laboratuvarı).
49. Ubuntu 24.04'te Bileşenler'den PostgreSQL'i kaldırmak ikinci bir basış istedi: Kaldır'a ilk
   basıştan sonra pencere açık kaldı ve PostgreSQL kurulu kaldı (alpha.141 laboratuvarı).
50. Web sunucusunun grubu hâlâ her sitenin klasörünü okuyor; site başına bir grup (alpha.142, S3 hattı).
51. Site hesapları alan adıyla değil numarayla adlandırılır (alpha.142, S2 ve S3 hatları).
52. PHP ve zamanlanmış görevler site korumalı alanının içinde, hesap başına sınırlarla (S4).
53. Postfix'in adres eşlemelerini yalnız posta hizmetleri okur (alpha.142, S3 hattı).
54. Arch Linux'ta posta kutusu girişiyle gönderilen posta, OpenDKIM paketinde `SenderMacro`
    olmadığından, "Kimden" satırında geçen barındırılan her alan adı için hâlâ imzalanıyor; orada
    imzayı girişe bağlayan başka bir yol (alpha.143, S3b hattı). Şu anki sorunlar bunu orada söyler ve
    seçeneği asla önermez (alpha.143 incelemesi).
55. Bir sunucu adının ya da yöneticinin bir adının altındaki müşteri alan adının ve içinde açılan
    alt alan adlarının "Şu anki sorunlar"da sunucunun adlarıyla çakışıyor diye listelenmeye devam
    edip etmeyeceği: sahibin kararı (alpha.143 laboratuvar düzeltmeleri).

**Güvenlik dizisi (sahip, 20 Kasım 2026: root yalnız yöneticidedir; her hesap kendi korumalı alanında)**
1. Bir dosyadan gelen SQL veritabanı sahibinin haklarıyla çalışır; yöneticinin PostgreSQL oturumları
   sabit bir arama yoluyla başlar (S1, alpha.141).
2. Adlar, sistem hesapları ve portlar: hiçbir hesap başka bir hesabın ya da sunucunun adlarını,
   hesabını ya da portlarını alamaz (S2, alpha.142).
3. Dosyalar ve web: bağlantılar, siteye özel dosya kipleri ve müşteri yönergeleri her hesabın
   dosyalarını o hesapta tutar (S3 1-2. bölümler, alpha.142).
4. E-posta: her hesabın postası o hesapta kalır; yalnız gönderenin kendi alan adı için imzalama
   alpha.143'te (S3b; OpenDKIM'i bunu yapamayan Arch Linux'ta hâlâ açık).
5. Sınırlar: hesap başına işlem, bellek, disk ve veritabanı kullanımı sınırları (S4, açık; R1, R2a
   ve R2b dilimleri kendi dallarında yapıldı ve incelendi, sahibin onayını bekliyor, hiçbiri bir
   sürüme konmadı; R3 ve R4 yapılmadı).
6. Bir veritabanını başka bir PostgreSQL kümesine taşımak kopyayı sahiplerinin haklarıyla yükler
   (açık; `security/s1b-pg-leftovers` şeridi, bağımsız incelemeden sonra 21 Kasım 2026'da alpha.143
   adayından çıkarıldı; değişikliği onu ele alacak şerit için yama olarak saklanır). alpha.157'ye
   kadar taşıma müşterilerin veritabanı kodunu yöneticinin haklarıyla çalıştırıyordu; taşımayı yalnız
   yönetici başlatabiliyordu (alpha.141'in bilinen sınırı). Yayımlanan alpha.158'de kopya kapatıldı
   (PR #411): panel başka bir kümeye kopya yapmaz, sunucunun yöneticisi bir veritabanını sunucuda
   taşır. Madde açık kalır; kabulü, panel bir veritabanını yeniden başka bir kümeye kopyalamadan önce
   geçerlidir. Kabul, incelemenin bulgularından, hepsi açık: (1) hiçbir tablo ya da alan kısıtı, satırlardan sonra geri yüklenen başka hiçbir şey de,
   müşterinin kodunu yöneticinin haklarıyla çalıştırmaz; (2) yükleme rolü aynı anda birden çok
   sahibin üyeliğini taşımaz, müşteri kodu onu değiştiremez, saklayamaz, yeniden kullanamaz; silinemeyen
   rol girişsiz, parolasız ve üyeliksiz kalır; (3) müşterinin örtük dönüşümü üzerinden yabancı anahtar
   doğrulaması yönetici olarak çalışmaz (önce bir laboratuvar denemesi); (8) veritabanı hakları
   PostgreSQL varsayılanı olan bir kaynak kopyada da onları korur ve her ret hedefe bir şey yazılmadan
   önce gelir; (10) yükleme rolünün parolası sunucuya hiç düz metin olarak ulaşmaz; (11) hedefte
   yönetici olup kaynakta olmayan bir rol reddedilir; (12) hedefin en düşük sürümleri CVE-2023-39417
   düzeltmesini içerir.

Dizinin kalıcı kuralı (21 Kasım 2026): her güvenlik şeridi bir sürüme katılmadan önce bağımsız olarak
incelenir. Dört incelemenin (korumalı alan R1 ve R2a, alpha.143'ün posta imzası ve PostgreSQL
şeritleri) her biri testlerin ve CI'ın geçirdiği kusurlar bulduktan sonra karar verildi.

Ardından gelen tasarım sürümleri, onaylanan sırayla (sahip, 12 Kasım 2026). Her biri kendi
bölümlerinin içini onaylı çizimlere göre yeniden tasarlar; küçük sürümler, hazır olunca yayımlanır;
hiçbir sürüm numarası söz verilmez.

**Tasarım sürümü 1 — Genel Bakış, alan adı listesi ve müşterinin ana sayfası**
Alan adının Genel Bakış'ı, alan adı listesi ve müşterinin ana sayfası çizildiği gibi; her birinin
gereken özet ve sağlık bilgileri satır başına değil tek istekte okunur.

**Tasarım sürümü 2 — E-posta**
E-posta bölümü çizildiği gibi.

**Tasarım sürümü 3 — Veritabanları bölümü**
Alan adının Veritabanları bölümü çizildiği gibi; dışarıdan bağlantı, yönetici sunucu anahtarını
açtığında orada onaylı tek bir yeniden başlatmayla hazırlanır; daha anlaşılır PostgreSQL ayarları
(geçerli değerler, CelikPanel'in satırları işaretli).

**Tasarım sürümü 4 — Alan adı ve DNS, Güvenlik**
Kayıt düzenleme ve Alan adı ve DNS bölümü çizildiği gibi; Güvenlik bölümü (sertifika, korumalı
klasörler, zararlı yazılım taraması) çizildiği gibi.

**Tasarım sürümü 5 — Site ve Dosyalar**
Site ve Dosyalar bölümleri çizildiği gibi.

**Tasarım sürümü 6 — Yedekler ve Gelişmiş**
Yedekler ve Gelişmiş bölümleri çizildiği gibi; gerektirdikleri sunucu ayarı taşımalarıyla.

**Tasarım sürümü 7 — Yönetici, bayi ve hesap sayfaları**
İkinci onaylı önerinin sayfaları (sahip, 12 Kasım 2026).

Önceki alpha.132 planından da taşınanlar, dokundukları ekranların sürümüne yerleşir: Mağaza
katalog yönetimi, bir iznin neden eksik olduğu, lisans hizmeti kesintisinin adıyla söylenmesi.

**Tasarım sürümlerinden sonra — Uygulama sınırları ve sertleştirme**
1. Node.js, Python ve hizmet uygulamaları için bellek ve işlemci sınırı,
   planın tavanları içinde.
2. Gerçek kullanımdan sınır önerileri (bir site sürekli sınıra dayanıyorsa
   yöneticiye söylenir).
3. Sunucu varsayılanı olarak sembolik bağ sertleştirmesi ve site başına
   `open_basedir`: önce katalogdaki uygulamalarla laboratuvarda denenir.
4. Güncellemenin son veritabanı denetimi hâlâ canlı veritabanını kopyalıyor;
   daha güvenli tasarım (docs/UPDATE-LATE-DATABASE-PROOF.md) uygulanır ya da
   gerekçesiyle açık kalır.

**Sonraki adaylar (sıra talebe göre):** siteye ayrılmış IP adresi (bir
sitenin adresini değiştirmek o adresteki bütün sitelerin varsayılanını
etkilediği için önce testler), HTTP/3, web uygulaması güvenlik duvarı
(sahip kararına bağlı), WordPress tek tıkla yönetici girişi, müşterinin
ikincil DNS bölgesi, uzak veritabanı sunucuları, uzun listelerde arama.

### PostgreSQL yönetim aracı (ayrı ürün)

Sahibin 7 Kasım 2026 isteği: PostgreSQL'e özgü, güçlü bir yönetim aracı.
Genel araçlar (Adminer, phpPgAdmin) PostgreSQL'in rollerini, şemalarını,
eklentilerini ve performans araçlarını iyi yönetmiyor; pgAdmin'in web sürümü
ağır ve Debian ile Ubuntu'nun resmî paketleri arasında değil.

- **Biçim:** ayrı bir program, kendi sürümüyle; CelikPanel olmadan da
  çalışır. CelikPanel'e Bileşenler'den kurulan bir bileşen olarak bağlanır ve
  panelin içinden açılır. Eklenti pazarı değildir: aracı biz yazar, biz
  imzalarız.
- **Dil:** Go (panel ve ajanla aynı derleme, imza ve test düzeni; `pgx`
  sürücüsü). Rust ancak PostgreSQL protokolünün arasına giren bir iş
  gerekirse yeniden konuşulur.
- **Güvenlik:** müşteri yalnız kendi veritabanı kullanıcısıyla bağlanır,
  hiçbir zaman yönetici yetkisiyle; her sorgunun süre ve sonuç sınırı vardır;
  her değişiklik kayda geçer.
- **Aşama 0:** tasarım belgesi; sahiple konuşulmadan kodlamaya başlanmaz.
- **Aşama 1 (işletme):** roller ve yetkiler, şemalar, izin verilen listeden
  eklentiler, boyut ve şişme, vacuum, en yavaş sorgular, açık bağlantıları
  görme ve sonlandırma.
- **Aşama 2 (veri):** tablo gezme, sorgu yazma, sorgu planı.
- **İş bölümü:** sunucu ayarları (iki motor için de) ve veritabanı/kullanıcı
  oluşturma panelde kalır; veritabanının içi araçta. MariaDB için resmî
  paketi olan phpMyAdmin yeterli.
- **Zaman:** tasarım belgesi alpha.129'dan sonra; kodlama tarihi belgeyle
  birlikte konuşulur.

### Beta öncesi bitmesi gerekenler

Aşağıdaki "v0.6 – v0.9 — Beta Programı" bölümünün bugünkü durumu:

| İş | Durum |
|---|---|
| Kullanım kılavuzu (panel içinde ve celikpanel.net'te) | Var (alpha.119) |
| API belgesi (OpenAPI) | Yok |
| Destek politikası (hangi sürüm ne kadar desteklenir) | Yok |
| Kişisel veri: hesap verisini dışa aktarma ve silme raporu | Yok |
| Lisans ve iş modeli kararı, fiyat ilkesi | Karar verildi (sahip, 14 Kasım 2026, D-047): sunucu başına yılda 99 USD, hiçbir şey sayılmaz, tek sürüm; kilit yerine ek süre ve koruma durumu; beta boyunca ücretsiz. [Tasarım](docs/LICENCE-SUBSCRIPTION-DESIGN.md) |
| Lisans 1. aşama: güvenlik işlemleri ve sunucu eşi lisans durumu yüzünden asla engellenmez; bitişten 30, 7 ve 1 gün önce uyarı | Tasarlandı |
| Lisans 2. aşama: 30 gün ek süre, koruma durumu, 30 günlük çevrimdışı süre (v1'in yanında imzalı lisans dosyası v2) | Tasarlandı |
| Lisans 3. aşama: üyelik hizmetinde sipariş, yenileme, iade, hatırlatma ve işletmeci aracı, sahte ödeme sağlayıcısıyla | Tasarlandı |
| Lisans 4. aşama: gerçek ödeme sağlayıcısı, beta boyunca deneme kipinde | Sağlayıcı seçimini bekliyor |
| Lisans 5. aşama: lisans metinleri ve koşullar; 1.0'da beta katılımcılarına ücretsiz ilk yıl ve kurucu fiyatı | Tasarlandı; kurucu fiyatı sahibi bekliyor |
| "Neden CelikPanel" belgesi | Yok |
| Hafif marka ayarı (panel adı, logo, renk) | Yok |
| Kendi kendine kayıt (varsayılan kapalı, kötüye kullanım freniyle) | Yok |
| Hızlı arama (Ctrl+K, yalnız gezinme) | Yok |
| İlk yönetici tarayıcıdan oluşturulsun | Bugün kurulum komutu parolayı terminalde soruyor; gerekip gerekmediği konuşulacak |
| Dayanıklılık sözleşmesindeki adı belli sınırların yeniden gözden geçirilmesi | Beta duyurusundan önce |
| En az üç dış işletmeci, en az bir ay gerçek sitelerle | Beta'nın kendisi |

Beta'ya çıkış ölçütleri aşağıdaki bölümde yazılı olanlardır; değiştirilecekse
gerekçesiyle değiştirilir.

### Sahibin kararını bekleyenler

1. **Joker sertifika** (`*.alanadi`): tasarım notu,
   [docs/WILDCARD-CERTIFICATE-DESIGN.md](docs/WILDCARD-CERTIFICATE-DESIGN.md)
   (yalnız PowerDNS'te, DNS ile doğrulanır; BIND'de açık bir ret).
2. **Web uygulaması güvenlik duvarı (ModSecurity):** Arch'ta resmî paketi
   yok, Ubuntu'da yalnız topluluk deposunda. Seçenekler: yalnız resmî paketi
   olan sistemlerde sunmak ya da yapmamak.
3. **Lisanslar (model D-047 ile karara bağlandı):** açık kalanlar ödeme
   sağlayıcısı (yurt dışı için satıcı-aracı, Türkiye için ileride iyzico ya da
   PayTR; mali müşavirin yanıtından sonra) ve kurucu fiyatı; tasarımın sahibe
   soruları [k bölümündedir](docs/LICENCE-SUBSCRIPTION-DESIGN.md#k-open-questions-for-the-owner).
4. **PostgreSQL aracı:** açık kaynak mı, ayrı depo mu.
5. **Beta:** ne zaman ve hangi işletmecilerle.

### Bilerek yapılmayanlar (değişmedi)

Docker katmanı, eklenti pazarı, panel içi terminal, telemetri ve tam
ziyaretçi analitiği; gerekçeler aşağıdaki "Bilinçli Hedef-Dışılar"
bölümünde. Ayrıca düz FTP (alpha.117'den beri yalnız TLS'li), çözülebilir
biçimde saklanan posta parolası ve sahibin 4 Kasım 2026 kararıyla parolasız
posta gönderimi.

### Ufuk (1.0 sonrası)

Sunucu kümesi (sahibin 31 Ekim 2026 isteği): tek marka alan adı ve çok
sayıda sunucu; iki sunuculu çift sahibin sunucularında kanıtlanmadan
başlanmaz. Ayrıntı aşağıdaki "1.0 Sonrası" bölümünde.

---

## Neredeyiz — 26 Eylül 2026

**Güncel öncelik: ürünü genişletmeden önce D-025 mimari dayanıklılık işini tamamlamak.**
Bu inceleme, yerel kaynağın `f253d318` commit'ine kadarki durumunu ve saklanan kabul
raporlarını kapsar. Frankfurt/Boston'un yeniden incelendiği, yeni sürüm yayımlandığı
veya değişikliklerin kurulu olduğu anlamına gelmez. P0.1–P0.5'in tamamı **kısmi**;
hiçbiri kapanmış değil. Anayasa gereksinimleri ve mevcut iş kimlikleri değişmedi.

### Kanıtlanan kapsam ve kalan işler

| Mevcut iş | Belirli kapsamda uygulanan veya doğrulanan | Kapatmak için gereken |
|---|---|---|
| P0.1 — Gerçek güncelleme/geri alma | Arch/Debian üzerinde gerçek eski sürüme dönüş; sonraki şema geçişi ve kurtarma deneylerinde gerçek Alpha64 schema38 verisi. [Kanıt](deploy/e2e/release-recovery/ISOLATED-DATABASE.md). | Desteklenen güncelleme/arıza/hizmet matrisi ve üretim imzalı aday kabulü tamamlanmalı; seçili aşamanın geçmesi bütün güncellemenin kabulü değildir. |
| P0.2 — Erişim ve doğru durum | Bağımsız, kimlik doğrulamalı kurtarma/durum girişi; seçili CLI, HTTP ve tarayıcı sonuçları eşleşiyor. Gerçek açılış beklemesinde tekrarlar aynı işlemi koruyor. [Kanıt](deploy/e2e/release-recovery/BOUND-WORKER.md). | Gerçek bekleme/hata/yeniden bağlanma durumları, bilinen hatanın korunması, beklerken tarayıcı erişimi ve üretim güven zinciriyle kullanıcının başlattığı güncelleme yolu. |
| P0.3 — Bağımsız kurtarma | Ayrı korunan kurtarma kodu/verisi, ayrı kopyada DB dönüşümü ve atomik yayın; geri alma sırasında seçili kesintiler ve yeniden açılış sonrasında kesinti anındaki satırlar korunarak otomatik kurtarma. [İki arızalı deney](deploy/e2e/release-recovery/NATIVE-EXCHANGE-RECOVERY.md). | Kalan kontrol noktaları, eksik yedek yakalama, dosya izin/sahiplik geçişleri, eski sürüm uyumu ve güvenli temizlik. Sonunda kurtulma, kesintisiz hizmet veya güç kaybı dayanıklılığı değildir. |
| P0.4 — Ortak DNS/TLS sözleşmeleri | DNS sahiplenme/yayın rolleri ayrıldı; ortak TLS ve DNS okuyucuları, bağımsız DNS gözlemi ve seçili Agent aracılı arıza kurtarması mevcut. [Sözleşme](docs/DNS-ENGINE-ARTIFACT.md). | Desteklenen **Agent'tan bağımsız DNS geri alma yürütmesi**, gerçek kesinti/sahip değişikliği kabulü, bütün üretici/geri yükleme geçişleri ve yetkili üst bölge bulunmayan ikincilde silme kanıtı. Henüz kullanıma açılmayan ters işlem kodu ve salt-okur gözlem bu açığı kapatmaz. |
| P0.5 — Hizmet bağımsızlığı | Sınırlı güvenlik duvarı/posta yenileme ve devreye alma kurtarması; raporda belirtilen yönetimsiz veya yönetim devre dışı açılışlarda tek PowerDNS ve BIND/BIND çiftinin hizmet vermesi. [Posta kanıtı](deploy/e2e/release-recovery/MAIL-ENROLLMENT-MANAGEMENT-ABSENT-BE.json); [DNS kanıtı](deploy/e2e/dns-kill-matrix/NATIVE-BIND-PAIR-TARGET-STAGED-20260926.md). | Farklı DNS motorlarının çiftleri, tam kurulum/devreye alma ve eski uygulama uyumu; desteklendiği söylenen her yönetimsiz/kaldırılmış durumda web/DB/posta/cron/yenileme/güvenlik duvarı kontrolleri. Yönetimi devre dışı bırakmak, tamamen kaldırmak değildir. |

Ayrıntılı [kabul kaydı](docs/RESILIENCE-CONTRACT.tr.md), başarısız denemeleri ve
kesin sınırları korur. Yeni kanıt mevcut P0 maddesini günceller;
yeni bir mimari plan başlatmaz.

### Sürüm durumu — 10 Ekim 2026

Bu alt bölüm sürümlerin nerede durduğunu kaydeder (10 Ekim 2026'da yazıldı;
v0.1.0-alpha.83'ün girdisi 11 Ekim 2026'da aday olarak eklendi, aynı gün
yayımlanması için değiştirildi ve 12 Ekim 2026'da kurulu sunucuların
okunması ve sahibin bildirimi için bir kez daha değiştirildi;
v0.1.0-alpha.84'ün girdisi 13 Ekim 2026'da aday olarak eklendi, aynı gün
yayımlanması için değiştirildi ve yine o gün kurulu sunucuların okunması ve
sahibin bildirimi için bir kez daha değiştirildi; v0.1.0-alpha.85'in
girdisi 15 Ekim 2026'da aday olarak eklendi ve aynı gün yayımlanması için
değiştirildi; v0.1.0-alpha.86'nın girdisi 15 Ekim 2026'da aday olarak
eklendi ve aynı gün set17 ve set17b gerçek sistem kayıtları ile
yayımlanması için değiştirildi; v0.1.0-alpha.87'nin girdisi 16 Ekim 2026'da
aday olarak eklendi ve aynı gün yayımlanması için değiştirildi;
v0.1.0-alpha.88'in girdisi 16 Ekim 2026'da aday olarak eklendi ve aynı gün
yayımlanması için değiştirildi; v0.1.0-alpha.89'un girdisi 16 Ekim 2026'da aday
olarak eklendi ve aynı gün yayımlanması ile sahibin iki güncellemeye ilişkin
bildirimi için değiştirildi; v0.1.0-alpha.90'ın girdisi 16 Ekim 2026'da aday
olarak eklendi ve aynı gün yayımlanması ile sahibin güncellemeye ilişkin
bildirimi için değiştirildi; v0.1.0-alpha.91'in girdisi 16 Ekim 2026'da aday
olarak eklendi ve aynı gün değiştirildi (etiketlendi, bilerek indirme portalında
yok); v0.1.0-alpha.92'nin girdisi 16 Ekim 2026'da aday olarak eklendi ve aynı
gün yayımlanması ile sahibin güncellemeye ilişkin bildirimi için değiştirildi); v0.1.0-alpha.93'ün girdisi 16 Ekim 2026'da aday olarak eklendi ve aynı gün
yayımlanması için değiştirildi; v0.1.0-alpha.94'ün girdisi 17 Ekim 2026'da aday olarak eklendi ve aynı gün
yayımlanması için değiştirildi; v0.1.0-alpha.95'in girdisi 17 Ekim 2026'da aday
olarak eklendi ve aynı gün yayımlanması ile sahibin alpha.94 ekranlarına ilişkin bildirimi için değiştirildi; v0.1.0-alpha.96'nın girdisi 17 Ekim 2026'da aday olarak eklendi ve aynı gün yayımlanması ile sahibin alpha.95 güncellemesine ilişkin bildirimi için değiştirildi; v0.1.0-alpha.97'nin girdisi 21 Ekim 2026'da aday olarak eklendi ve aynı gün yayımlanması ile sahibin gözlemleri için değiştirildi; v0.1.0-alpha.98'in girdisi 22 Ekim 2026'da aday olarak eklendi ve aynı gün yayımlanması ile yeni commit kimliği için, sonra sahibin güncellemeye ilişkin bildirimi için yeniden değiştirildi; v0.1.0-alpha.99'un girdisi 22 Ekim 2026'da aday olarak eklendi ve aynı gün yayımlanması için değiştirildi; v0.1.0-alpha.100'ün girdisi 22 Ekim 2026'da aday olarak eklendi ve aynı gün yayımlanması için değiştirildi; v0.1.0-alpha.101'in girdisi 23 Ekim 2026'da aday olarak eklendi ve 23 Ekim 2026'da yayımlanması için değiştirildi; v0.1.0-alpha.102'nin girdisi 23 Ekim 2026'da aday olarak eklendi ve 23 Ekim 2026'da yayımlanması için değiştirildi; v0.1.0-alpha.103'ün girdisi 23 Ekim 2026'da aday olarak eklendi ve 23 Ekim 2026'da yayımlanması için değiştirildi; v0.1.0-alpha.104'ün girdisi 23 Ekim 2026'da aday olarak eklendi ve 23 Ekim 2026'da yayımlanması için değiştirildi; v0.1.0-alpha.105'in girdisi 24 Ekim 2026'da aday olarak eklendi ve 24 Ekim 2026'da yayımlanması için değiştirildi; v0.1.0-alpha.106'nın girdisi 24 Ekim 2026'da aday olarak eklendi ve 24 Ekim 2026'da yayımlanması için değiştirildi; v0.1.0-alpha.107'nin girdisi 24 Ekim 2026'da aday olarak eklendi ve 24 Ekim 2026'da yayımlanması için değiştirildi; v0.1.0-alpha.108'in girdisi 25 Ekim 2026'da aday olarak eklendi; v0.1.0-alpha.109'un girdisi 26 Ekim 2026'da aday olarak eklendi; v0.1.0-alpha.110'un girdisi 26 Ekim 2026'da aday olarak eklendi; v0.1.0-alpha.111'in girdisi 29 Ekim 2026'da aday olarak eklendi). Hiçbir P0
durumunu
değiştirmez: P0.1–P0.5'in tamamı hâlâ **kısmi**; yukarıdaki ve aşağıdaki her açık
kabul işi açık kalır.

- **v0.1.0-alpha.81 yayımlandı.** `v0.1.0-alpha.81` etiketi `a0beb726`
  üzerindedir (4 Ekim 2026); bu, yayımlanmış `main` dalının ucudur. Sunucu
  sahibinin bildirdiği ve burada bir dosyada kayıtlı olmayanlar: yayımlama
  adımları (#204 numaralı çekme isteğinin birleştirilmesi, etiket, portal
  yayını), altı imzalı dosyanın doğrulanması ve sahibin kurulu iki paneli (biri
  Ubuntu 24.04, biri Debian 13) 8 Ekim 2026'da panelin kendi güncelleme
  ekranından güncellemesi. Depoda bu kurulu sunuculara ait bir kanıt dosyası
  yoktur; bu yüzden bu bir ölçüm değil, sahibin bildirimidir ve buradaki hiçbir
  iş için kabul kanıtı olarak kullanılmaz.
- **v0.1.0-alpha.82 10 Ekim 2026'da yayımlandı.** Sahibin 10 Ekim
  2026 (saat tarihi) üç kararı: numara v0.1.0-alpha.82'dir; son kod yayımlamadan
  önce yeni kurulur ve ölçülür (yapıldı, aşağıdaki altıncı koşu); Panel'in
  `Strict-Transport-Security` başlığı Panel'in kendi ana makine adıyla
  sınırlanır ve bu sürüme girer ([D-030](docs/DECISIONS.tr.md), `72b879eea`).
  Sahibin kendi denemesi, kurulu iki sunucunun sahip tarafından panelin
  güncelleme ekranından başlatılan güncellemesiydi; bunun için geçici sunucu
  kullanılmadı. Sürüm, `fix/setup-handover-guidance` dalıydı (#205 numaralı
  çekme isteği): aday girdisi yazılırken `a0beb726`'dan sonra 37 commit (uç
  `85aa05272`). `cmd/`, `internal/` ya da `web/` altında bir dosyayı
  değiştiren son commit `72b879eea`'dir; ondan sonraki commit'ler test düzeneği,
  kanıt, belge ve sürüm sırası hazırlığı ekler
  ([sürüm notu](docs/RELEASE-NOTES-v0.1.0-alpha.82.tr.md); aşağıdaki ayrıntılar
  onun "Yayımlama kaydı" bölümündedir).
  İçeriği: bilmediği olumsuz bir durumu söylemek yerine "denetleniyor" ya da
  "denetlenemedi" gösteren ekranlar; hangi durumdan kurulduğunu sürümüyle
  taşıyan ve durum eskimişse reddedilen ayar kayıtları (posta politikası, yedek
  zamanlaması, zamanlanmış görevler, yapılandırma dosyaları, catch-all);
  hizmetin sonradan gösterdiğine göre yanıtlanan yeniden yüklemeler ve hizmet
  işlemleri; sekiz rotada durum değiştiren her isteğin tek bir kimlik taşıması,
  böylece yinelenen isteğin yeniden çalıştırılmadan yanıtlanması
  ([D-029](docs/DECISIONS.tr.md)); cPanel içe aktarımı, sertifika istekleri ve
  Arch'ta PHP siteleri için düzeltmeler; `postconf`'tan okunan değerler için
  tek kural. Bu kural, yayımlanmış v0.1.0-alpha.81'de de bulunan bir posta
  sertifikası kusurunu düzeltir.
  - *Geçici konuklarda, 8 ve 9 Ekim 2026'da ölçülenler (Debian 13,
    Ubuntu 24.04, Arch; kayıt bir sayı vermedikçe hücre başına tek sıra):*
    gerçek cron, Postfix, PostgreSQL ve MariaDB üzerinde ayar kayıtları
    ([birinci koşu](deploy/e2e/release-recovery/evidence/set1-20261010/README.md));
    o koşunun yol açtığı düzeltmeler, hizmet işlemleri ve istek kimliği
    ([ikinci koşu](deploy/e2e/release-recovery/evidence/set2-20261011/README.md));
    ikinci tur düzeltmeler ve yayımlanmış v0.1.0-alpha.81'den sahibin başlattığı
    güncelleme; on hücrenin tamamı beklenen sonuca ulaştı
    ([üçüncü koşu](deploy/e2e/release-recovery/evidence/set3-20261012/README.md));
    son düzeltmeler, `557b554eb` hâliyle yeni kurulmuş konuklarda: Arch dahil
    üç platformda PHP sitesi oluşturuldu, çalıştı ve silindi; yayımlanmış
    v0.1.0-alpha.81'in oluşturduğu site Debian 13 ve Ubuntu 24.04'te güncelleme
    boyunca on isteği aynı biçimde yanıtladı; tek bir denetim geçmedi:
    Ubuntu 24.04'te Postfix durdurulduktan sonraki not
    ([dördüncü koşu](deploy/e2e/release-recovery/evidence/set4-20261009/README.md));
    o hatanın nedeni ve düzeltmesi, yeni kurulmuş Ubuntu 24.04 ve Debian 13
    konuklarında dörder durdurma
    ([ek ölçüm](deploy/e2e/release-recovery/evidence/set4b-20261009/README.md)).
    İlk üç dizinin adı, koşuların yapıldığı günlerden daha ileri tarihler
    taşır. Konuklar ağdan yalıtılmış değildir: dışarıya doğru NAT yapan QEMU
    kullanıcı ağında çalışırlar. Saptanan şudur: sürüm kaynağının her hücrede, Let's Encrypt adlarının bazı
    hücrelerde (hangilerinde ve hücrenin hangi anında olduğunu sürüm notları
    söyler) konuğun kendi loopback adresine sabitlenmesi, lisans adımının test
    derlemesince yanıtlanması ve ham kayıtlarda kurulu hiçbir sunucunun adının
    ya da adresinin bulunmaması. Konukların trafiği kaydedilmedi.
  - *Yalnız bir okuma olarak ölçülen:* `main.cf` uyarı verdirdiğinde gerçek
    `postconf`'un ne yazdırdığı ve eski kodun sakladığı metinle eski geri alma
    komutunun ne yaptığı
    ([okuma](deploy/e2e/release-recovery/evidence/set4c-20261009/README.md);
    Postfix 3.10.13, bir geliştirme konuğunda özel bir yapılandırma dizini).
    Buna dayanan düzeltmenin (`67b62cc0f`) yalnız bileşen testleri var: böyle
    bir dosyayla posta TLS değişikliği, geri alınması ve sertifika yayımı
    çalıştırılmadı.
  - *`67b62cc0f` hâlinde ölçülen, 9 Ekim 2026:* güncelleme matrisi bir kez
    daha, üçüncü koşunun aynı on hücresi, her biri bir kez
    ([beşinci koşu](deploy/e2e/release-recovery/evidence/set5-20261009/README.md)).
    O kod son koddan yalnız `72b879eea`'nin başlık kuralıyla ayrılır (bir
    satır kod, açıklaması ve testi).
    On hücrenin tamamı üçüncü koşunun `cfa329676` hâlinde ölçtüğü sonuca ulaştı;
    her adımın kararı, sonuç ve karşılaştırılan olgular aynıydı: Debian 13, Ubuntu 24.04
    ve Arch'ta doğrulanan güncelleme; üçünde de yayımlanmış v0.1.0-alpha.81'e
    otomatik dönüş; başarısız başlangıç denetiminden sonra dönüş (Debian 13);
    sahibin devam ettirmesi (Debian 13, Ubuntu 24.04); yeniden açılış boyunca
    yönetimin kapalı olması (Debian 13). v0.1.0-alpha.81'in oluşturduğu site
    güncelleme boyunca on isteği aynı biçimde yanıtladı (Debian 13,
    Ubuntu 24.04); güncellenmiş sunucuda platform başına bir Postfix durdurma
    notla yanıtlandı. Bu koşuda konukların diskleri bellekteydi; bu yüzden
    süreleri önceki koşularla karşılaştırılamaz. Ana makine koşunun büyük
    bölümünde "modern bekleme" kaydetti; örnekleyiciler duraklama göstermiyor.
  - *Son kodda (`72b879eea`) ölçülen, 9 Ekim 2026 21:46–23:21 UTC (yerel saatle
    10 Ekim 2026), altıncı gerçek sistem kaydı:* kodun Arch, Debian 13 ve
    Ubuntu 24.04'te yeni kurulumu, dördüncü koşunun ve ek ölçümünün
    denetimleriyle (PHP sitesi, üç listesiyle içe aktarım, mutlak adlı arşiv
    girdisi, reddedilen site, durmuş hizmetlerin yeniden yüklenmesi; Postfix
    durdurma notu Debian 13 ve Ubuntu 24.04'te, Arch'ta değil); Panel'in
    başlığının konukta çalışan Panel'den, her birinde on bir HTTPS yanıtı olan 14
    okumayla okunması: bu koddan okunan her yanıtta tam olarak
    `max-age=31536000`, her güncellemeden önce yayımlanmış v0.1.0-alpha.81'in her
    yanıtında `max-age=31536000; includeSubDomains`, Panel'in bağlantı noktasına
    düz HTTP için başlıksız `400`; ve yayımlanmış v0.1.0-alpha.81'den platform
    başına doğrulanmış bir güncelleme
    ([altıncı koşu](deploy/e2e/release-recovery/evidence/set6-20261009/README.md)).
    İlk Arch hücresinde bir düzenek kuralı düştü ve hücre yeniden koşulunca
    geçti; hiçbir ürün denetimi düşmedi. Ölçülmeyenler: v0.1.0-alpha.82 etiketli
    bir arşivin yeni kurulumu, tarayıcıda herhangi bir şey, yönetilen
    sertifikası olan bir Panel'de başlık, konukların trafiği.
  - *Yayımlama, 10 Ekim 2026 (aksi belirtilmedikçe UTC).* Sahip #205 numaralı
    çekme isteğini `2a0af8866` squash commit'i olarak `main`'e birleştirdi
    (07:15'te birleşti, depo barındırıcısından okundu), üzerinde
    `v0.1.0-alpha.82` açıklamalı etiketini oluşturdu (08:01) ve gönderdi;
    `CELIKPANEL_RELEASE_SEQUENCE` depo değişkenini sahip birleştirmeden önce
    82 yapmıştı (sahip bildirdi). Etiketin CI koşusu 22 işin 22'siyle
    başarıyla tamamlandı (08:01–08:21, depo barındırıcısından okundu) ve tam altı
    dosya yayımladı: genel arşiv ve sağlama toplamı, linux/amd64 arşivi ve
    sağlama toplamı, imzalı manifest v2 ve imzası. Platform arşivi SHA-256
    `a37671064f2ea0b08fd5e0e25c14218bb8b005067855bf9c13af2fc653ffe4bc`,
    65.894.979 bayt, sıra 82 (boyut ve özet depo barındırıcısından okundu); o
    barındırıcı sürümü 08:21:32'de yayımlanmış gösterir. Portalın
    `published_at` alanındaki 07:15:10 commit'in zamanıdır. Altı dosya etiketin
    özel bir klonunda doğrulandı (sürümü hazırlayan kişi bildirdi, burada bir
    dosyada kayıtlı değil): sağlama toplamları, genel arşivin platform
    arşiviyle bayt bayt aynılığı, `release.commit` ve `release.tree`'nin
    etikete eşitliği, önyükleme üyelerinin etiketinkilerle aynılığı, iki sürüm
    koruyucusunun geçmesi, manifest imzasının izlenen açık anahtarla
    doğrulanması, programlarda kabul-lisansı derleme etiketinin bulunmaması.
    İndirme portalı dört platform dosyasından imza öncesi kipte derlendi,
    yeniden üretilebilir biçimde paketlendi (paket SHA-256
    `aa19c55826e04bf7de470af44adb2bba864595e4648620bcf45793bf7fad215e`,
    132.163.894 bayt), alpha.81 portalını tutan bir deneme kökü üzerinde
    `promote-download-portal.py` ile yerelde prova edildi ve sahip tarafından
    yaklaşık 09:36'da `deploy/publish-download-portal.ps1` ile yayımlandı:
    işlem `status: committed`, 26 istekli tek bir genel doğrulama turu
    (`status: ok`), yedeğin tutulduğunu bildirdi (sahip bildirdi). Sonrasında
    genel sitenin bağımsız okunması (sürümü hazırlayan kişi, bir dosyada
    kayıtlı değil): `releases/latest.txt`, `latest.json` (sıra 82 ve commit),
    sunulan manifest, imza ve sağlama toplamı, `get.sh` ve açık anahtar
    etiketin dosyalarıyla uyuşuyor; alpha.81 arşivi hâlâ sunuluyor. **Kurulu
    paneller (sahip bildirdi):** sahip kurulu iki sunucuyu (biri Ubuntu 24.04,
    biri Debian 13) 10 Ekim 2026'da panelin kendi güncelleme ekranından
    güncelledi; ikisi de v0.1.0-alpha.82'yi ve `2a0af8866`'yı bildiriyor.
    Her Panel'in `Strict-Transport-Security` başlığı dışarıdan, önce ve sonra
    okundu: önce `max-age=31536000; includeSubDomains`, sonra
    `max-age=31536000`: D-030'un gerçek sunucularda gözlenmesi; tarayıcıda
    değil. Hiçbir asistan kurulu bir paneli güncellemedi ya da ona dokunmadı.
  - *Yayımlanmış kodda gerçek bir Chrome'da ölçülen, 10 Ekim 2026, yedinci
    gerçek sistem kaydı*
    ([yedinci koşu](deploy/e2e/release-recovery/evidence/set7-20261010/README.md);
    kabul denetiminden sonra commit edildi, kayıt denetimin daralttıklarını
    taşır): geçici Debian 13 konukları, Chrome 154 başsız, etiketlerin kaynağı
    kabul testi lisansıyla yeniden derlendi, yayımlanmış arşivler değil. (1)
    alpha.82 arayüzü, güncelleme karttan başlatıldı: **geçti** — Ayarlar sayfası,
    25 sn'lik kesintinin yaklaşık 9–11 sn'si boyunca bekletme katmanının
    altında bağlı ve etkisiz kaldı, kaldığı yerden devam etti. (2) alpha.81
    arayüzü: sayfanın yerini 89 sn'lik kesintinin yaklaşık 78 sn'si boyunca
    tam ekran "Lisans durumu denetlenemedi" sayfası aldı; sahibin anlattığı
    ekran (iki kesinti karşılaştırılamaz). (3) sekme 631 sn
    gizli, Panel çalışıyor: **geçti**, gizliyken sıfır istek, dönüşte tek
    sessiz okuma. (4) Panel yeniden başlarken gizli: **geçti**, yeniden
    başlatmanın 0,5 sn'den kısa sürmesi, yani yoklama aralıklarından kısa
    olması sınırıyla. (5) `/setup`, `/` ve `/settings?section=updates`
    yollarının soğuk tam sayfa yüklemesi, 18 yükleme: **üç yolda da
    başarısız**: henüz dönüştürülmemiş bir kapı olan `RecoveryAccess`'in tam
    sayfa "Panel erişimi denetleniyor" ekranı, hiçbir oturum okuması
    yanıtlanmadan boyandı; hızlı bağlantıda yaklaşık 80–100 ms, 2 Mbit/sn ve
    300 ms'ye kısılmış bağlantıda yaklaşık 1,7 sn. "Sessiz süre (1,5 sn)
    geçene ya da bir okuma erişimi doğrulamadan yanıtlayana kadar hiçbir şey
    çizilmez" kuralını bu kapı karşılamıyor. Ölçülmeyenler: Ubuntu, başlıklı
    tarayıcı, telefon görünümü, Türkçe, HTTP önbelleği açık yükleme, kurulu
    herhangi bir sunucu. Hiçbir P0 işi kapanmaz ya da ilerlemez.
  - *Hangi denetim hangi koda dayanıyor:* ayar kayıtları `c4cf7fd9d`;
    düzeltilmiş ayar kayıtları, hizmet işlemleri ve istek kimliği `faa5ef085`;
    ikinci düzeltmeler ve ilk güncelleme matrisi `cfa329676`; yeni kurulmuş
    sunucu denetimleri `557b554eb`; platform başına dört Postfix durdurma
    `1f182a483` ile aynı dosyalar; on hücreli güncelleme matrisi `67b62cc0f`;
    yeni kurulum, başlık ve platform başına bir güncelleme `72b879eea`. Son
    kodda yinelenmeyenler: ilk üç koşunun ayar kaydı, istek kimliği ve tam
    hizmet işlemi hücreleri ile on güncelleme hücresinin yedisi. Hiçbir gerçek
    sistemde çalıştırılmayan: düzeltilmiş posta sertifikası yolu (anlık görüntü,
    geri yükleme, geri okuma).
  - *Sonraki sürüme açık iş ve bitiş ölçütü:* Panel'in kendi başlangıcı,
    barındırılan sitelerin web sunucusu yapılandırmasını yeniden yazar; bu
    adayda da önceki sürümlerde de. Sahibin böyle bir dosyadaki el
    düzenlemesinin o başlangıçta neyle karşılaştığı ölçülmedi ve anayasanın 1.
    bölümündeki kurala (sahip değişikliklerini algıla, asla sessizce ezme)
    göre denetlenmedi. Bitiş: sahibin düzenlediği bir site yapılandırma
    dosyasının bir Panel başlangıcı ve bir güncelleme boyunca gerçek sistemde
    okunması; ürün düzenlemeyi ya algılayıp bildirir ya da ezme, açıkça
    yazılmış ve belgelenmiş bir sınırdır.
  - *Yalnız bileşen testleri olanlar:* `e2be8af30` (MariaDB olmayan bir
    `mysqld`, MariaDB dosyasının denetimi olarak kabul edilmez), durdurmadan
    sonra durumu oturmayan ya da okunamayan birim için iki yeni not ve posta
    sertifikası yenilemesinin sunulan sertifikayı denetlemesi.
  - *Açık ve sürüm notlarında adıyla yazılı:* arayüzün 31 kaynak dosyası
    sunucuyu hâlâ eski biçimde okuyor (erişim kapıları, kurulum sihirbazı,
    güncelleme ve işlem katmanları, Hizmetler sayfaları ve başkaları); sekiz
    rotanın dışındaki durum değiştiren rotalarda istek kimliği yok; bağımsız
    posta yenileme yardımcısı zaten kurulu olan sunucu kurulu yardımcısını
    korur; ilk altı gerçek sistem koşusunda gerçek bir Panel'e karşı hiçbir
    ekran çizilmedi (yedincisi yalnız güncelleme ve ilk sayfa yüklemesi için
    çizdi); yayımlanmış sürümden güncelleme imzalı arşivden değil, etiketin
    kaynağının deneme lisansıyla derlenmesinden ölçüldü; 58 karakterlik bir
    site adını olağan nginx reddeder; sertifika doğrulama dizini, reddedilen
    bir oluşturmadan ve bir silmeden sonra yerinde kalır.
  - *Sonraki sürüme açık işler (10 Ekim 2026, yayımlamadan sonra).* Hiçbiri
    v0.1.0-alpha.82'de düzeltilmedi ve hiçbiri bir P0 durumunu değiştirmez:
    1. Ubuntu sunucusunda sahibin gözlemi: v0.1.0-alpha.81 arayüzünden
       başlatılan güncelleme, Panel'in yeniden başlaması sırasında tam ekran
       "License status could not be checked" sayfasını gösterdi ve kendiliğinden
       toparlandı; aynı biçimde başlatılan Debian sunucusunda görünmedi (sahip
       bildirdi; laboratuvar alpha.81 ekranını yeniden üretti, yedinci kayıt).
    2. Debian sunucusunun güncellemeler sayfasında sahibin gözlemi: kart
       v0.1.0-alpha.82'yi kurulu gösterirken köşedeki bir bildirim, T+02:03'te
       hâlâ güncellemenin uygulandığını ve güncellemelerin kilitli olduğunu
       söylüyordu. İkisi birbirini tutmuyordu (sahip bildirdi).
    3. Sahibin gözlemi: `/setup` sayfasının soğuk tam yüklemesi bir an tam sayfa
       "Checking panel access" ekranı gösterir (sahip bildirdi). Yedinci kayıt,
       5. hücre, aynısını `/setup`, `/` ve güncellemeler sayfasında ölçtü:
       `RecoveryAccess` kapısı hiçbir oturum okuması yanıtlanmadan boyuyor.
       Bilinen-durum kuralına henüz dönüştürülmemiş kapılar listesindedir.
    4. Sahibin gözlemi: kurulum sihirbazı sayfası en üstte "This operation
       stopped ... A required check needs attention" derken son adım "Verify
       the prepared server - In progress" diyor, neden de kapalı "Checks and
       how to continue" ve "Technical details" bölümlerinin altında; D-024
       nedeni ve kimin işlem yapacağını listeden önce ister. alpha.81'de de
       aynıydı (sahip bildirdi).
    5. Sahibin üretilmiş bir site yapılandırma dosyasındaki düzenlemesinin bir
       Panel başlangıcında neyle karşılaştığının denetimi (yukarıdaki açık iş,
       değişmedi).
    6. alpha.82 sınırlarından ertelenen kalanlar: dönüştürülmemiş 31 arayüz
       kaynak dosyası; istek kimliği olmayan durum değiştiren rotalar; kurulu
       yenileme yardımcılarının taşınması; `postconf` uyarısının ardındaki posta
       sertifikası yolu, bir sunucuda hiç ölçülmedi; arşivin hâlâ taşıdığı
       satıcı yayın araçları ve iki tek seferlik kurtarma betiği (sahip kararı,
       11 Ekim 2026: v0.1.0-alpha.83'te kalırlar; çıkarılmaları sonraki bir
       sürümün paketleme değişikliğidir); bir DNSBL kaydının tek satıra çevirdiği Postfix kısıtlama
       listesi; ve bir veritabanı kullanıcısının parolası için denetimin
       bulunmaması.
  - Bu sürüm hiçbir P0 işini kapatmaz ve ilerletmez. Yayımlanması kurulu hiçbir
    paneli güncellemedi; iki kurulu paneli sahip, panelin kendi güncelleme
    ekranından güncelledi.
- **v0.1.0-alpha.83 yayımlandı, 11 Ekim 2026; sahip kurulu iki sunucuyu da 11
  Ekim 2026'da ona güncelledi (12 Ekim 2026'da dışarıdan gözlendi); sahip 12
  Ekim 2026'da iki ekran görüntüsü bildirdi, aşağıda kayıtlı, açık
  kısımlarıyla.** Sahibin 11 Ekim
  2026 (saat tarihi) iki kararı: numara v0.1.0-alpha.83'tür; ve sahibin
  koruduğu site yapılandırma dosyaları ([D-031](docs/DECISIONS.tr.md)) bu sürüme
  girer. Onlarla birlikte kaydedilen: v0.1.0-alpha.82'nin daraltılmış
  `Strict-Transport-Security` başlığı ([D-030](docs/DECISIONS.tr.md)) kurulu iki
  sunucuda güncellemeden önce ve sonra dışarıdan okundu (sahip bildirdi, yukarıdaki
  yayımlama girdisinde); bu sürüm onu değiştirmez. Sürüm `fix/alpha83-known-state-gates`
  dalıydı, `main`'e #206 numaralı çekme isteği: aday girdisi yazılırken `2a0af8866`'dan
  sonra 44 commit. `cmd/`, `internal/` ya da `web/src` altında test olmayan bir
  dosyayı değiştiren son commit `40f02ecb6`'dır; ondan sonraki commit'ler test,
  kanıt, belge ve sürüm hazırlığı ekler (sürüm sırası 83, kurucunun önyükleme
  sabitleri ve README sürüm satırları, `cmd/`, `internal/` ya da `web/` altında
  hiçbir dosyayı değiştirmeyen `ab67d9fc4` içinde); bu türden yeni commit'ler
  sayıyı artırır, bunu değiştirmez
  ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.83.tr.md); aşağıdaki
  ayrıntılar "Yayımlama kaydı"nda). İçeriği:
  sahibin değiştirdiği bir sitenin nginx dosyası, PHP-FPM havuzu ve uygulama
  birimi korunur ve adlandırılır, alan adının sayfasında üç seçenekle (veritabanı
  şeması 43'ten 44'e, 044 numaralı geçiş); korunan bir dosya için sertifika
  istenmeden önce bir denetimle, CelikPanel'in kendi dizininden yayımlanan
  sertifika doğrulaması; reddedilen bir değişiklik önceki dosyayı geri koyar ve
  hizmeti yalnız hizmetin kendi denetimi kabul ederse yeniden yükler; ilk sayfa
  yüklemesi söyleyecek bir şey olana kadar hiçbir şey çizmez, sayfa üzerindeki
  katman okuduğu nedeni söyler, güncelleme bildirimi ve kart birbirini tutar ve
  duran bir kurulum nedenini adımların üstünde söyler.
  - *Geçici konuklarda ölçülen, 10 ve 11 Ekim 2026 (UTC), yedinciden on üçüncüye
    gerçek sistem kayıtları* (test lisanslı derlemeler; v0.1.0-alpha.81 ve
    alpha.82'den güncellemeler yayımlanmış arşivlerden değil, etiketlerinin
    kaynağından yeniden derlenmiş sürümlerden; dışarıya NAT yapan QEMU kullanıcı
    ağı, trafik kaydedilmedi; loopback'e sabitlenmiş adlar; tek ana makine):
    [yedinci](deploy/e2e/release-recovery/evidence/set7-20261010/README.md)
    (alpha.81 ve alpha.82 arayüzleri gerçek bir Chrome'da, Debian 13),
    [sekizinci](deploy/e2e/release-recovery/evidence/set8-20261010/README.md)
    (alpha.82'nin sahip düzenlemesiyle yaptığı, üç platform),
    [dokuzuncu](deploy/e2e/release-recovery/evidence/set9-20261010/README.md)
    (gerçek bir Chrome'da ilk yükleme, erişim beklemesi ve bir güncelleme,
    Debian 13),
    [onuncu](deploy/e2e/release-recovery/evidence/set10-20261010/README.md)
    (D-031'in ilk bölümü, üç platform),
    [on birinci](deploy/e2e/release-recovery/evidence/set11-20261011/README.md)
    (düzeltmeleri: Debian 13 ve Ubuntu 24.04; include dizinleri, kilitli dosya
    ve bir doğrulama durumu için Arch),
    [on ikinci](deploy/e2e/release-recovery/evidence/set12-20261011/README.md)
    (havuz, birim ve alpha.82'den güncelleme, üç platform) ve
    [on üçüncü](deploy/e2e/release-recovery/evidence/set13-20261011/README.md)
    (ondan sonraki düzeltmeler, yalnız Debian 13 ve Ubuntu 24.04; Arch
    koşulmadı). Her kaydın kabul denetimindeki daraltmaları kendi metnini daraltır
    ve bu özete üstün gelir. Ölçülen kod, son koddan sürüm notunda adı geçen
    değişikliklerle ayrılır; on üçüncü kayıttan sonraki değişikliklerin (işin
    nasıl süreceğini ve "çalışmıyor" durumunu söyleyen cümleler, verify zaman
    aşımı, bulduğunu kaydeden sayfa okuması, başarılı bir seçimin `service`
    alanı) yalnız bileşen testleri var.
  - *Çekme isteğinde sürekli tümleştirme:* 11 Ekim 2026'da 10:20, 11:40, 11:44
    ve 11:49 UTC'deki uçların koşularının her biri 23 denetimin 23'ünü geçti
    (dosya yayımlama işi yalnız bir sürüm etiketinde çalışır); 11:44 UTC'deki uç
    ürün kodundaki son değişikliği taşır. Onlardan önceki altı koşu bir testin
    sahte Agent'ındaki veri yarışı yüzünden başarısız olmuştu ve test kodunda
    düzeltildi. 12:09 UTC'den sonra yapılan commit'lerin koşuları buraya
    girilmedi.
  - *Yayımlama, 11 Ekim 2026 (UTC).* Sahip #206 numaralı çekme isteğini
    `main`'e `0447558e956d4c02c7bf06b368def0924856f8fc` olarak squash ile
    birleştirdi (ağaç `7adde05327ecadb3c7d3451ec9b08fab9494a480`; çekme
    isteğinin son commit'i `304da2466`'nın ağacına eşit); o commit'teki CI
    (koşu 38145660891) çalışan 23 işin 23'ünü geçti, dosya yayımlayan iş yalnız
    bir etiket için çalıştığından atlandı. `main` dalının koruması yalnız
    "Release — reproducible archive and checksum" istiyordu (2026-10-11'de
    okundu); bu yüzden bölünen yarış dilimleri için ad değişikliği gerekmedi.
    Sahip etiketlemeden önce `CELIKPANEL_RELEASE_SEQUENCE` depo değişkenini 83
    yaptı, sonra o commit'te `v0.1.0-alpha.83` açıklamalı etiketini (etiket
    nesnesi `f5772a5b96fe8a341c63fd71a27a750bade4e382`) oluşturup gönderdi.
    Etiketin CI koşusu (38153704563) 24 işle başarıyla tamamlandı ve sürümü
    16:22:31'de ön sürüm olarak altı dosyayla yayımladı. Platform arşivi
    `celikpanel-v0.1.0-alpha.83-linux-amd64.tar.gz`, 66.132.418 bayt, SHA-256
    `6275bebed2b581bad58d4323217ed14defb54d06c23cef5af94218da573aefe5`, sıra 83.
    Dosyalar, etiketin bir klonundan yerel bir derleme konuğunda denetlendi
    (sürümü hazırlayan kişi bildirdi, burada bir dosyada kayıtlı değil): iki
    sağlama toplamı dosyası tutuyor; iki arşiv bayt bayt aynı; imzalı manifest
    sıra 83'ü, v0.1.0-alpha.83 sürümünü, yukarıdaki commit'i, bu özeti ve
    boyutu söyler, `published_at` 2026-10-11T14:03:46Z; Ed25519 imzası
    etiketteki `deploy/release-signing-ed25519.pem` ile doğrulanır (arşivdeki
    kopya ve arşivdeki `libexec/get.sh`'nin sabitlediği dosyayla aynı);
    arşivdeki `release.commit` ve `release.tree` etikete eşit; arşivdeki
    `install.sh`, `libexec/get.sh` ve açık anahtar etiketinkilerle bayt bayt
    aynı; iki sürüm koruyucusu 0 koduyla çıkıyor; önyükleme sabitleri sıra 83 ve
    v0.1.0-alpha.83. İndirme portalı paketi etiketten, altı dosyayla imza
    öncesi kipte, iki kez aynı sonuçla derlendi (132.634.305 bayt, SHA-256
    `6787d0b42ff70621fe1a2ee46c75d336ca24092108a2182e6c35a2da0f5c94d2`); sözleşme
    testi ile genel doğrulayıcı (17 test) ve terfi (14 test) testleri geçti ve
    gerçek terfi aracının alpha.82 sitesinin deneme kopyası üzerindeki yerel
    provası 26 istekle `committed` bitti. Sahip portalı
    `deploy/publish-download-portal.ps1` ile yayımladı (önceki v0.1.0-alpha.82,
    hedef v0.1.0-alpha.83): durum `committed`, yedek tutuldu, 26 istekli tek
    bir genel doğrulama turu (`status: ok`), başarı işaretçisi bir kez yazıldı
    (sahip bildirdi). Sonrasında genel sitenin dışarıdan salt-okunur okunması
    (sürümü hazırlayan kişi, bir dosyada kayıtlı değil): `releases/latest.txt`
    `v0.1.0-alpha.83`'tür, `latest.json` commit'i ve özeti söyler, sunulan
    manifest, imza ve sağlama toplamı doğrulanmış dosyalarla bayt bayt aynıdır,
    arşiv adresi `Content-Length: 66132418` ile 200 yanıtlar (yeniden
    indirilmedi), `get.sh` sıra 83'ü ve v0.1.0-alpha.83'ü sabitler ve alpha.82
    manifesti hâlâ sunuluyor. **Kurulu paneller: bu yayımlama kaydı 11 Ekim
    2026'da yazıldığında güncellenmemişti.** Bunu her sahip panelin kendi
    güncelleme ekranından başlatır. **12 Ekim 2026'da 18:36 UTC'de dışarıdan
    yapılan bir okuma** (salt-okunur, HTTPS üzerinden, oturum açmadan; sahibinden
    başka kimse sunuculara dokunmadı, sürümü hazırlayan kişi güncellemeyi
    başlatmadı, izlemedi ve doğrulamadı) kurulu iki sunucunun da v0.1.0-alpha.83'ün
    arayüz derlemesini sunduğunu gösterdi: başlangıç sayfaları doğrulanmış
    arşivdeki `web/dist/index.html` ile aynı derlenmiş arayüz dosyalarına
    başvuruyor; bu dosyalardan biri, her sunucudan okunduğunda, arşivdeki
    kopyayla bayt bayt aynı (aynı SHA-256); `Last-Modified` tarihleri 11 Ekim
    2026 19:27:52 UTC (ilk sunucu) ve 19:28:17 UTC (ikinci sunucu); ikisi de
    hâlâ `Strict-Transport-Security: max-age=31536000` gönderiyor. Bu,
    her sunucudaki Panel sürecinin bu sürümün arayüzünü sunduğunu, yani sahibin
    ikisini de panelin kendi güncelleme ekranından 11 Ekim 2026'da, yaklaşık
    19:27–19:28 UTC'de güncellediğini gösterir. Güncellemenin panel içindeki
    doğrulama sonucunu, Agent'ın sürümünü, ilk başlangıcın site yapılandırma
    dosyalarıyla ne yaptığını (kaçı devralındı, kaçı olduğu gibi bırakıldı) ya
    da sahibin ekranda gördüğü herhangi bir şeyi göstermez. Bu okuma kabul
    kanıtı değildir. **Sahibin 12 Ekim 2026'da bildirdikleri** (iki ekran
    görüntüsü, İngilizce arayüz, sunucu başına bir tane; sahibin gözlemi, kabul
    kanıtı değil, laboratuvarda hiçbir şey ölçülmedi): iki sunucuda da kenar
    çubuğu `CelikPanel · v0.1.0-alpha.83 · build 0447558e956d` yazıyor (sürüm
    commit'inin 12 karakterlik öneki) ve derleme kimliği sözcüğün ortasından
    satır kırıyor. İlk sunucu (barındırma amacı "Custom setup", alan adı yok)
    Pano'ya düşüyor; "System services" kartı "Unknown" ("Component status is
    outdated. Open Components to rescan.") ve "Needs attention" kutusu kurulu
    bileşenlerin yakın zamanda denetlenmediğini söylüyor; onun için ne hata ne
    lisans sayfası bildirildi. İkinci sunucu, kurulum planı güncellemeden önce
    yeniden açıldığı ve son denetimi hiç bitmediği için kurulum sayfasına, 5.
    adıma düşüyor: adımların üstünde sayfa "Setup stopped: its plan was
    reopened" diyor, bunun hata olmadığını, kendiliğinden hiçbir şeyin
    sürmeyeceğini, hangi denetimin beklediğini ve sonraki eylemi (planı gözden
    geçirip yeniden başlatmak) söylüyor; son adım "Verify the prepared server"
    "Stopped" diyor, diğer her adım "Completed"; hiçbiri "In progress"
    demiyor. Bu, alpha.82'deki kurulum sayfası gözleminin (durdu ve sürüyor bir
    arada) kurulu bir sunucuda çözülmüş görülmesidir. Sürümü hazırlayan kişinin
    12 Ekim 2026'da dışarıdan okuduğu: o sunucunun posta ana makine adı
    sunucunun adresine çözülüyor, ama adresin ters (PTR) kaydı başka bir ana
    makine adını söylüyor; bu yüzden bekleyen son denetim, sahip PTR kaydını
    barındırma sağlayıcısında, CelikPanel dışında değiştirene kadar
    geçmeyecek. Bildirilmeyenler: yeniden başlatma sırasında tam ekran lisans
    sayfasının görünüp görünmediği; güncelleme bildirimi ile kartın uyuşup
    uyuşmadığı; kurulum adresine doğrudan yüklemede anlık lisans sayfasının
    hâlâ görünüp görünmediği; güncellemenin panel içindeki doğrulama sonucu;
    Agent'ın sürümü; Alan Adları listesi (iki sunucunun da alan adı yok;
    "olduğu gibi bırakıldı" satırı onlarda görünemez ve ilk başlangıcın site
    dosyalarını devralması orada devralacak bir şey bulmadı); `postconf -n
    >/dev/null` çıktısı. Ayrıntılar sürüm notlarının "Yayımlama kaydı"
    bölümünün 12. ve 13. maddelerinde.
  - *Sonraki sürüme açık, sürümün sınırları sürüm notunun listelediği gibi:*
    kenar çubuğundaki derleme kimliğinin sözcüğün ortasından satır kırması
    (sahibin ekran görüntüleri, 12 Ekim 2026; başka bir numara gibi
    okunabilir); hiç ölçülmemiş bir PHP sürümü değişikliği; on üçüncü kayıtta olmayan Arch; bir
    havuz ya da birimde "Benimkini koru", "Yeniden oluştur" ve "CelikPanel'in
    metnini şimdi yaz" ile nginx ve bir uygulama için "çalışmıyor" durumu, hiçbir
    laboratuvarda koşulmadı; bir sitenin silinmesinde CelikPanel'in kendi include
    dizininin kaldırılmasına bakılmadı; hiçbir laboratuvarda sertifika
    alınmadı, çalışmayan bir denetimin başarı yanıtındaki alanlar hiç görülmedi;
    ilk başlangıcın yazımları kurulu bir sunucunun dosyalarında ölçülmedi; bir
    dönüşten sonra ikinci güncelleme yapılmadı; bilinen-durum kuralına
    dönüştürülmemiş 30 arayüz kaynak dosyası (88 yer); istek kimliği olan on iki
    rota, geri kalanı yok; güncellemenin değiştirmediği kurulu posta yenileme
    yardımcıları; bir sunucuda hiç ölçülmemiş, `postconf` uyarısının ardındaki
    posta sertifikası yolu; bir DNSBL kaydının tek satıra çevirdiği Postfix
    kısıtlama listesi; bir veritabanı kullanıcısının parolası için denetimin
    bulunmaması. "Sahibin üretilmiş bir site yapılandırma dosyasındaki elle
    düzenlemesinin bir Panel başlangıcında neyle karşılaştığı" açık işi bu
    sürümle yanıtlanır ve açık kalır: kurulu iki sunucu da bu sürümün arayüzünü
    sunuyor, ama alan adları yok; bu yüzden ilk başlangıcın onlarda devralacağı
    site dosyası yoktu ve soru kurulu bir sunucuda yanıtlanmış değil; sürüm
    siteleri olan kurulu bir sunucuda görülene kadar açık kalır.
  - Bu sürüm ve yayımlanması hiçbir P0 işini kapatmaz ve ilerletmez.
    Yayımlanması kurulu hiçbir paneli güncellemedi; güncellemeyi yalnız sahip,
    panelin kendi güncelleme ekranından başlatır.
- **v0.1.0-alpha.84 yayımlandı, 13 Ekim 2026; sahip kurulu iki sunucuyu da 13
  Ekim 2026'da ona güncelledi; dışarıdan ve sahibin ekran görüntülerinde
  görüldü, gözlemlerin hepsi bildirilmedi.** 13 Ekim 2026'da aday olarak
  yazıldı, aynı gün yayımlanması için değiştirildi ve yine o gün kurulu
  sunucular için bir kez daha değiştirildi. Sahip
  13 Ekim 2026'da numaranın v0.1.0-alpha.84 olduğuna karar verdi. Sahibin 12 Ekim 2026 kararı,
  v0.1.0-alpha.83 güncellemesinden sonra: Dashboard bileşenleri kaynak
  harcamadan kendiliğinden kontrol eder ([D-032](docs/DECISIONS.tr.md)). Aday
  `feat/alpha84-dashboard-self-check` dalıydı, `main`'in `0447558e9`'undan
  (v0.1.0-alpha.83 adayının birleştirilmesi), `main`'e #208 numaralı çekme
  isteği (yayımlandığı güne kadar taslak). Commit'leri:
  `a5830dd3e` (Dashboard'ın "Sistem servisleri" kartı
  kendiliğinden kontrol eder: en çok 300 sn'de bir, yalnız sekme görünürken,
  aralıklı zamanlayıcı yok, yeniden deneme döngüsü yok, dört ayrı durum, süren
  bir değişiklik için tutulma durumu), `f6eaa0b57` (on dördüncü gerçek sistem
  kaydı, yalnız kanıt), `e6de64a5b` (sayfa bir taramayı onu aldığı andan
  tarihler: o kaydın D1 kusuru), `1a74eeda5` (sunucu bir taramanın yaşını
  bildirir, `scan_age_seconds`; ulaşılamayan bir Agent tarama işleyicisinde ve
  on bir değiştirici işleyicinin kabul denetiminde `503 AGENT_UNREACHABLE`
  yanıtlar), `fb5ec06f8` (takip eden gerçek sistem kaydı set14b, 13 Ekim 2026,
  yalnız kanıt: ürün kodu yok), `7024534bc` (13 Ekim 2026: lisans denetimi o
  kaydın D2 kusurundan sonra kalan süreyi bildirir, `valid_for_seconds`; tipli
  Agent yanıtı ortak hata yazıcısına taşınır ve güvenlik duvarı okumasına ile
  sistem denetimine ulaşır, O3 gözlemi; Bileşenler sayfası, bir işlemin
  tamamlanmış olabileceğini söylemek yerine başarısız bir okumada durumu
  okuyamadığını söyler, O2 gözlemi), `68b79b372` (13 Ekim 2026: okuma şeridinin
  metni okunur bir genişlikte kalır; yalnız sınıflar), `4ed7b1278` (yalnız
  belgeler), `c76861cde` (13 Ekim 2026: on altıncı gerçek sistem kaydı,
  set14c, yalnız kanıt: ürün kodu yok), `6e264615f` (yalnız belgeler),
  `1636b73f0` (13 Ekim 2026: sürüm hazırlığı: 84 sürüm sırası politikası,
  önyükleme sabitleri, sürüm satırları ve üç sözleşme testi; `cmd/`, `internal/`
  ya da `web/` altında hiçbir dosya), `aa7dac2b2` (sürüm notu taslağı; yalnız
  belgeler) ve `e6ed563ad` (13 Ekim 2026: on yedinci gerçek sistem kaydı, set15,
  yalnız kanıt: ürün kodu yok). Şema değişikliği yok, yeni rota yok
  ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.84.tr.md)).
  - *Ölçülen: on dördüncü gerçek sistem kaydı*
    ([set14](deploy/e2e/release-recovery/evidence/set14-20261012/README.md),
    12 Ekim 2026 UTC; İngilizce masaüstü pencereli Debian 13 ve Türkçe telefon
    pencereli Ubuntu 24.04, gerçek, başsız bir Chrome; yalnız `a5830dd3e`'nin
    test lisanslı derlemesi). Bayat yüklemede tam bir koşullu tarama, tazede
    hiç, görünür tutulan sayfada 300 sn'den önce olmamak üzere bir tane daha,
    gizliyken hiç ve gösterilince bir tane, "bir değişiklik sürüyor" diye
    gösterilen ve tek takibi olan `409 service_operation_busy` ve Agent
    durmuşken "Kontrol edilemedi" ve düğmeyle gösterilen bir `500`; bir kontrol
    için Agent'ın CPU'su yaklaşık 0,2 ile 0,4 sn. D1 kusuru (konuğun saati
    ileriyken kart her kontrolden sonra 20 ile 29 sn "Son 5 dakikada kontrol
    edilmedi" dedi) orada bulundu ve `e6de64a5b` ile `1a74eeda5`'te düzeltildi.
    Sınırları: Arch koşulmadı; `server_setup_busy` ve hiç kontrol edilmemiş
    durum ölçülmedi; taramanın sunucu tarafı duvar süresi ölçülmedi; tutulma
    durumuna yalnız önce taramayan bir değişiklikle ulaşılır. Kaydın her kabul
    denetimi düzeltmesi kendi metnini daraltır ve bu özete üstün gelir.
  - *Ölçülen: on beşinci gerçek sistem kaydı, set14b*
    ([set14b](deploy/e2e/release-recovery/evidence/set14b-20261013/README.md),
    13 Ekim 2026 UTC; tek geçici Debian 13 konuğu, gerçek, başsız bir Chrome;
    `1a74eeda5`'in test lisanslı derlemesi). Konuğun saati 1,5 sn ileriyken
    bayat bir yükleme tek koşullu tarama gönderdi ve kart "Son 5 dakikada
    kontrol edilmedi" karesi olmadan doğrudan sonuca geçti (D1 gitti);
    `scan_age_seconds` tarama taşıyan her yanıtta bir sayıydı. Agent durmuşken
    Dashboard (İngilizce ve Türkçe), Bileşenler sayfası ve bir servis yeniden
    başlatma isteği, sahibin sonraki adımıyla ve soket yolu olmadan `503
    AGENT_UNREACHABLE` yanıtladı, nginx değişmedi; Agent başlatıldıktan sonra
    düğmeye bir basış bir tarama gönderdi. Bileşenler sayfası tek koşullu tarama
    gönderdi. **D2 kusuru, laboratuvarda bulundu; düzeltmesinden sonra on
    altıncı kayıtta ölçüldü:** konuğun saati 418 sn geriyken hiçbir Panel
    sayfası açılmadı (lisans denetimi 90 sn'de 19 kez okundu); bu yüzden
    taramanın yaşının "geride kalan saat" ölçümü yapılamadı. Ölçülmeyen: Ubuntu,
    Arch, pencere kuralı (on dördüncü kayıttan beri değişmedi).
  - *Ölçülen: on altıncı gerçek sistem kaydı, set14c*
      ([set14c](deploy/e2e/release-recovery/evidence/set14c-20261013/README.md),
      13 Ekim 2026 UTC; tek geçici Debian 13 konuğu, gerçek, başsız bir Chrome;
      `68b79b372`'nin test lisanslı derlemesi). Konuğun saati tarayıcınınkinden
      önce yedi dakika geride, sonra yedi dakika ileriyken Dashboard 130 ile 192
      ms'de açıldı, lisans erişimini 90 sn'de saat doğruyken olduğu gibi dört
      kez okudu, tam bir koşullu tarama gönderdi ve sonucu gösterdi; her erişim
      yanıtı `valid_for_seconds` taşıdı (42,5 ile 60,0 sn) ve sayfa ondan
      türettiği son tarihten 15 sn önce yeniden okudu (D2 gitti). Agent
      durmuşken güvenlik duvarı okuması, sistem denetimi ve bir yeniden başlatma
      isteği yalnız `code` ve `error` ile ve soket yolu olmadan `503
      AGENT_UNREACHABLE` yanıtladı, nginx değişmedi ve Dashboard kartı "Kontrol
      edilemedi" dedi (O3). Bileşenler sayfası Agent cümlesi ve Yeniden tara ile
      "Component state could not be read" / "Bileşen durumu okunamadı" gösterdi,
      "tamamlanmış olabilir" sözünü hiç; Agent başlatıldıktan sonra bir basış
      tek koşulsuz tarama gönderdi ve şerit gitti (O2). Değişen kodda kusur yok.
      Ölçülmeyen: Ubuntu, Arch, bir işlemden sonra "tamamlanmış olabilir"
      şeridi, konuğun NTP ayarları. Sonraki sürüm için gözlemler: O4, O5, O6 ve
      çevrilmemiş posta yığını metni (aşağıda).
  - *Ölçülen: on yedinci gerçek sistem kaydı, set15, yayımlama öncesi ölçüm*
    ([set15](deploy/e2e/release-recovery/evidence/set15-20261013/README.md),
    13 Ekim 2026 UTC; geçici konuklar, gerçek, başsız bir Chrome; `1636b73f0`'ın
    kendisinin ve alpha.83 etiketinin kaynağından yeniden yapılmış bir
    derlemenin test lisanslı derlemeleri). Debian 13 (İngilizce) ve Ubuntu 24.04
    (Türkçe) temiz kurulumları: sürüm v0.1.0-alpha.84, şema 44, arşivde ve kurulu
    kopyada önyükleme sabitleri 84, alan adı ve ilk durum satırı yok,
    `valid_for_seconds` ve `scan_age_seconds` var, bayat her Dashboard
    yüklemesinde tam bir koşullu tarama (1126 ms ve 1590 ms), tarama bayatlayınca
    Bileşenler sayfasının koşullu taraması (Ubuntu; Debian ölçülmedi).
    Debian 13'te alpha.83 yeniden derlemesinden adaya güncelleme, üç koşu, her
    biri `update_verified`, şema öncesinde ve sonrasında 44 (etiket ile aday
    arasında göç yok); güncellemeden sonra Dashboard kendiliğinden kontrol etti
    (bir tarama, "6 / 6"), Posta yığınları kartının kendi "Yeniden taramak için
    Bileşenleri aç" metni yaklaşık 1,2 sn görüldü (bilinen açık madde, yeni
    değil). Kusurlu aday kendiliğinden döndü (`recovered`, `rollback_verified`,
    iki deneme, `payload_restored`da yeniden başlatma) ve Panel alpha.83 olarak
    yanıtladı. **Açık, kaydedildi ve hükme bağlanmadı:** geri dönüşten sonra
    laboratuvarın veritabanı karşılaştırması `managed_site_files`'ı farklı buldu
    (yalnız özetler; kaynaktan olası neden Panel'in her başlangıçta
    `observed_at` ve öteki gözlem alanlarını yeniden yazması,
    `internal/services/site_file_ledger.go` 263 ile 273, 297 ile 300, 327, 391,
    426. satırlar; satırlardan doğrulanmadı); ve kurtarma temeli dosyası,
    çalışan yapı alpha.83 ve alt sınır 84 iken hâlâ kusurlu adayı adlandırır
    (örüntü upd2 ve upd7'den zaten bilinir). Ana makine c koşusu sırasında
    yaklaşık iki saat uyudu; o koşunun iş yükü hükmü ortam yüzünden başarısız
    oldu, a ve b koşuları geçti. Koşulmadı: Arch, Debian'da bayat Bileşenler
    yüklemesi, kusurlu geri dönüşten sonraki okumalar. Sürüm hazırlığının
    ölçülen hiçbir derlemede olmadığı önceki sınırı kapatır. Hiçbir P0 satırını
    kapatmaz.
  - *`7024534bc`'de bileşen testleri (ondan sonra `68b79b372` yalnız sınıfları
    değiştirdi; `npm test` 1339 / 1339):* `go test ./cmd/panel/...
    ./internal/...` 7028 geçti, 44 atlandı, 0 başarısız; `npm test` 1339 / 1339;
    `npm run build` bütçe içinde. D2'nin düzeltmesi (`valid_for_seconds`),
    güvenlik duvarı ve sistem denetimi okumalarındaki Agent yanıtı (O3) ve
    Bileşenler sayfasının okuma şeridi (O2) bileşen testliydi ve on altıncı
    kayıt onları ölçtü.
  - *Burada yanıtlanan, daha önce listelenmemiş olanlar:* sahibin kartın neden
    kendiliğinden kontrol etmediği sorusu (D-032, `a5830dd3e`); on dördüncü
    kaydın O1 gözlemi, Agent durmuşken genel iç hata (`1a74eeda5`); on beşinci
    kaydın D2 kusuru, tarayıcınınkinden geride bir sunucu saatinin hiçbir
    sayfanın açılmasına izin vermemesi, ve aynı kaydın O2 ile O3 gözlemleri
    (`7024534bc`, bileşen testli, sonra on altıncı kayıtta ölçüldü).
  - *Yayımlama, 13 Ekim 2026 (UTC).* v0.1.0-alpha.83'ün yayımlanma kaydı (#207
    numaralı çekme isteği, yalnız belgeler) önce sahip tarafından squash olarak
    birleştirildi; `main` `c1623ff71` oldu. Aday dal sonra `main`'i içine aldı
    (birleştirme commit'i `dc0ed2747`; tek çakışma yukarıdaki alpha.83
    girdisindeydi ve `main`'in metnine göre çözüldü), #208 numaralı çekme isteği
    taslak olmaktan çıktı ve o uçtaki CI 24 işin 24'ünü geçti. Sahip #208'i
    `main`'e `f0157e6c8f1614cff176821172f8a9067493e625` olarak squash ile
    birleştirdi (ağaç `df896a5b7288110b5418225a1439241f84a8ba49`; çekme
    isteğinin son commit'i `dc0ed2747`'nin ağacına eşit); o commit'teki CI
    (koşu 38418859503) çalışan 23 işin 23'ünü geçti, dosya yayımlayan iş yalnız
    bir etiket için çalıştığından atlandı. Sahip etiketlemeden önce
    `CELIKPANEL_RELEASE_SEQUENCE` depo değişkenini 84 yaptı, sonra o commit'te
    `v0.1.0-alpha.84` açıklamalı etiketini (etiket nesnesi
    `e735308d19fab5166a2f2f4a2860b857ad0e9362`) oluşturup gönderdi. **Süreç
    notu:** sahip etiketi, `main` commit'indeki koşu sürerken gönderdi (8 işi
    bitmişti, hiçbiri başarısız olmamıştı); koşu sonradan başarıyla tamamlandı.
    "`main`'deki koşu bitti, sonra etiket" sırası amaçlanan sıradır ve bu kez
    izlenmedi (düzeltme 2026-10-14: bu notun önceki hâli yayımlayan işin yalnız
    paketleme işine bağlı olduğunu, test işlerine bağlı olmadığını söylüyordu;
    oysa yayımlayan iş paketleme işine, o da aynı koşunun her test ve derleme
    işine bağlıdır, yani bir etiketin dosyaları ancak o koşu geçtikten sonra
    yayımlanır; iki koşu arasındaki sıraya dair not geçerlidir); aynı ağaç
    çekme isteğinde 24 işin 24'ünü geçmişti. Bu bir süreç notudur, sürümün kusuru değildir. Etiketin CI koşusu
    (38419289967) 24 işle başarıyla tamamlandı ve sürümü 15:30:58'de ön sürüm
    olarak altı dosyayla yayımladı. Platform arşivi
    `celikpanel-v0.1.0-alpha.84-linux-amd64.tar.gz`, 66.131.994 bayt, SHA-256
    `6dc899e5dabaf471978cde47bfde4a0a649b7c3f6941b1431284c84c9743c301`, sıra
    84. Dosyalar etiketteki bir klondan yerel bir derleme konuğunda denetlendi
    (sürümü hazırlayan kişi bildirdi, burada bir dosyada kayıtlı değil): iki
    sağlama toplamı dosyası tutuyor, iki arşiv bayt bayt aynı, imzalı manifest
    (`published_at=2026-10-13T15:04:13Z`) ve Ed25519 imzası etiketteki
    anahtarla doğrulanıyor (SHA-256
    `7eadeb0b156f1a821575c4293fe664b44b8004bcdb5e9e770122cb5c144c68bb`;
    arşivdeki kopya ve `libexec/get.sh`'deki sabitle aynı), arşivde kayıtlı
    commit ve ağaç etikete eşit, arşivdeki `install.sh`, `libexec/get.sh` ve
    açık anahtar etiketin dosyalarıyla bayt bayt aynı, içerik denetimi ve
    kabul-lisansı denetimi ikisi de 0 koduyla çıktı, önyükleme sabitleri sıra 84
    ve v0.1.0-alpha.84. İndirme portalı paketi etiketin çıkış yapılmış
    kopyasından imza öncesi kipte derlendi (132.639.245 bayt, SHA-256
    `dd1b93d26b4a7d3ebc1a7fd618f75be210a941c66a95b83e28965ec3a30f856f`, iki
    kez bayt bayt aynı, 54 üye, dosya düzeni alpha.83 paketininkiyle aynı);
    sözleşme testi geçti, etiketin kopyasında genel doğrulayıcı (17) ve terfi
    (14) testleri OK'ti ve gerçek terfi aracının alpha.83 sitesinin deneme
    kopyasındaki yerel provası 26 istekten sonra önceki sürüm ve yedek
    korunarak `committed` ile bitti. Sahip portalı
    `deploy/publish-download-portal.ps1` ile yayımladı (önceki
    v0.1.0-alpha.83, hedef v0.1.0-alpha.84); sahibin bildirdiği: durum
    `committed`, `httpdocs.before-v0.1.0-alpha.84.20261013T160559Z…` yedeği
    sunucuda tutuluyor, tek genel doğrulama turu `status: ok` (26 istek, bir
    arşiv indirmesi, 66.671.880 bayt) ve `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`
    işaretçisi bir kez yazıldı. Genel sitenin 16:16 UTC'de dışarıdan
    salt-okunur okunması (sürümü hazırlayan kişi): `latest.txt`
    `v0.1.0-alpha.84`'tür; `latest.json` sıra 84'ü, commit'i ve SHA-256'yı
    söyler; yayımlanan manifest, imza ve sağlama toplamı dosyası doğrulanmış
    GitHub dosyalarıyla bayt bayt aynıdır; arşiv adresi `Content-Length:
    66131994` ile 200 yanıtlar (yeniden indirilmedi); `get.sh` sıra 84'ü ve
    v0.1.0-alpha.84'ü sabitler; alpha.83 manifesti hâlâ sunuluyor. **Kurulu
    paneller: bu yayımlama kaydı 13 Ekim 2026'da yazıldığında güncellenmemişti.**
    Aynı okumada kurulu iki sunucu da hâlâ v0.1.0-alpha.83'ün arayüz derlemesini
    sunuyordu (başlangıç sayfaları alpha.84'ün değil, alpha.83 arşivinin
    derlenmiş arayüz dosyasına başvuruyor). Her sahip güncellemeyi panelin
    kendi güncelleme ekranından başlatır. **Sahip aynı gün, daha sonra, 13 Ekim
    2026'da güncelledi.** 16:59 UTC'de dışarıdan yapılan bir okuma (salt-okunur,
    HTTPS, oturum açılmadan; sunuculara sahipten başka kimse dokunmadı; sürümü
    hazırlayan kişi güncellemeyi onlarda başlatmadı, izlemedi ya da
    doğrulamadı) iki sunucunun da v0.1.0-alpha.84'ün arayüz derlemesini
    sunduğunu gösterdi: doğrulanmış arşivdeki `web/dist/index.html` ile aynı
    derlenmiş arayüz dosyası, her sunucuda bayt bayt aynı (aynı SHA-256),
    `Last-Modified` 16:57:37 UTC ve 16:57:50 UTC; ikisi de hâlâ
    `Strict-Transport-Security: max-age=31536000` gönderiyor. Bu, her Panel'in
    bu sürümün arayüzünü sunduğunu gösterir; güncellemenin panel içindeki
    doğrulama sonucunu, Agent'ın sürümünü ya da ilk başlangıcın ne yaptığını
    göstermez. **Sahibin 13 Ekim 2026'da bildirdikleri** (iki ekran görüntüsü,
    İngilizce arayüz, sunucu başına bir tane; sahibin gözlemi, kabul kanıtı
    değil, laboratuvarda hiçbir şey ölçülmedi; sahibin mesajı kurulum sayfası
    görüntüsünü ilk sunucununki olarak adlandırdı, ama görüntünün kendi kenar
    çubuğu ikinci sunucuyu adlandırıyor; bu yüzden gösterdiklerine göre
    kaydedildi): iki sunucuda da kenar çubuğu `CelikPanel · v0.1.0-alpha.84 ·
    build f0157e6c8f16` yazıyor ve yapı kimliği hâlâ sözcüğün ortasından satır
    kırıyor ("build f01", sonraki satırda "57e6c8f16"); bilinen açık madde,
    değişmedi. İlk sunucu (barındırma amacı "Custom setup", alan adı yok)
    Dashboard'a düşüyor; "System services" kartı "5 / 5 running / installed"
    diyor, "Unknown" ve "Open Components to rescan" yok ve sahibin hiçbir şeye
    basması gerekmedi (alpha.83 güncellemesinden sonra aynı kart "Unknown"
    demişti ve sahip elle yeniden taramıştı); "Needs attention" kutusu
    CelikPanel'in okuduğu hiçbir şeyin işlem gerektirmediğini söylüyor; "Mail
    stacks" kartı "Partially installed" diyor; bu sunucu için ne bir hata ne de
    bir lisans sayfası bildirildi. İkinci sunucu kurulum sayfasına, 5. adıma
    düşüyor, "Setup stopped: its plan was reopened"; alpha.83'ten beri
    değişmedi: son adım dışında her adım "Completed", son adım "Stopped",
    hiçbiri "In progress" değil. Bu beklenen durum: bekleyen son denetim, ters
    (PTR) kaydın posta ana makinesini söylemesini gerektiriyor ve 13 Ekim
    2026'da genel bir çözümleyiciyle yapılan okuma PTR'nin hâlâ sahibin alan
    adına ait başka bir ana makine adını söylediğini gösteriyor; yani sahibin
    barındırma sağlayıcısındaki işlemi hâlâ bekliyor; bu sürümün bir kusuru
    değildir. Bildirilmeyenler: güncellemenin panel içindeki doğrulama sonucu,
    Agent'ın sürümü, güncelleme sırasında tam ekran lisans sayfasının görünüp
    görünmediği, `postconf -n >/dev/null` çıktısı; iki sunucunun da alan adı
    yok, bu yüzden ilk başlangıcın site dosyalarını devralması devralacak bir
    şey bulmadı ve D-031 sorusu kurulu sunucularda açık kalır; alpha.83'ten beri
    değişmedi. Yayımlanma ürün kabulü değildir. [Sürüm
    notları](docs/RELEASE-NOTES-v0.1.0-alpha.84.tr.md)nın "Yayımlama kaydı"
    bölümü (kurulu sunucular için 14. ve 15. maddeler) her adımı kimin attığını
    ya da bildirdiğini söyler.
  - *Sonraki sürüme açık, bu sürümün sınırları sürüm notunun listelediği gibi:*
    Dashboard'daki posta yığını kartının hâlâ kendi bayat kopyası ve "Yeniden
    taramak için Bileşenleri aç" düğmesi var; kenar çubuğundaki yapı kimliği bir
    sözcüğün ortasından bölünüyor (sahibin alpha.83 güncellemesinden sonraki
    gözlemi, alpha.84 güncellemesinden sonra yeniden görüldü); Ubuntu (değişikliklerden sonra), Arch, `server_setup_busy` ve hiç
    kontrol edilmemiş durum ölçülmedi; bir işlemden sonra "tamamlanmış olabilir"
    şeridi ve konuğun NTP ayarları ölçülmedi; bu adaya güncelleme yalnız Debian
    13'te, alpha.83 etiketinin yeniden derlemesinden ölçüldü; otomatik geri
    dönüşten sonra `managed_site_files` açık bulgusu ve geri dönüşten sonra
    kusurlu adayı adlandıran kurtarma temeli dosyası (yukarıdaki on yedinci
    kayda bakın);
    `mock.mjs` laboratuvar aracı ile `cold-load-set9.mjs`/`cold-load-set11.mjs`
    erişim denetiminde hâlâ yalnız `valid_until` gönderir;
    `DomainSSLSettings`teki HSTS geri çekme hâlâ bir sunucu zaman damgasını
    tarayıcının saatiyle karşılaştırır; Agent yanıtındaki "hiçbir şey
    değiştirilmedi", aynı istekte daha önce bir değişiklik olmadığını varsayar
    (birleşik-hata koruması toplu hataları kapsar; bir şeyi değiştirip sonra
    ayrı, birleşmemiş bir bağlantıda başarısız olan bir işleyici yine de bunu
    söylerdi); on altıncı kaydın O4 gözlemi (Türkçe Bileşenler sayfası güvenlik
    duvarı şeridinin sunucu cümlesini İngilizce gösteriyor,
    `ServiceList.tsx:3259-3271`, `:3286`, `:3393`), O5 (güvenlik duvarı şeridi
    yalnız açılışta okunur, `ServiceList.tsx:3289-3291`, `:3318`), O6
    (Dashboard'ın "İlgi istiyor" kutusu Agent'ı adıyla söylemiyor,
    `Dashboard.tsx:895`, `:1163-1165`; satırların hepsi `68b79b372`'de) ve
    Türkçe Bileşenler sayfasında çevrilmemiş posta yığını metni; ve yukarıdaki
    alpha.83 adayının, bu sürümün ele almadığı her sınırı.
  - Bu sürüm ya da yayımlanması hiçbir P0 işini kapatmaz ve ilerletmez.
    P0.1–P0.5 **kısmi** kalır. Yayımlanması kurulu hiçbir paneli güncellemedi;
    güncellemeyi yalnız sahip, panelin kendi güncelleme ekranından başlatır.
- **v0.1.0-alpha.85 yayımlandı, 15 Ekim 2026; sahip iki kurulu sunucuyu da
  güncelledi (aynı günün bildirimi).** 15 Ekim 2026'da aday olarak yazıldı ve aynı gün yayımlanması
  için değiştirildi. Numarayı,
  sahibin 13 Ekim 2026 tarihli kalıcı talimatı uyarınca sürümü hazırlayan seçti:
  v0.1.0-alpha.85 (sürüm hazırlığı `5443fe055`). Sahibin 14 Ekim 2026
  kararı, kurulu ikinci sunucudaki kurulumun son adımından sonra: sahibi
  bekleten bir ekran beklediğini gösterir ya da yapılacak bir şey olmadığını
  söyler ve bir sınırdan sonra dürüst bir "henüz bilinmiyor" ile biter
  ([D-033](docs/DECISIONS.tr.md)). Aday `fix/alpha85-setup-finish-wait`
  dalıydı, `main`'in `e3c8f735a`'sından (v0.1.0-alpha.84'ün yayımlanma kaydı).
  Ürün commit'leri: `a94f83cb0` (ilk ters DNS yanıtı eskiyse Agent sonraki
  çözümleyiciye sorar), `febbe09e3` (kurulum, sahibin geçen yeniden
  kontrolüyle tamamlanır, `GET /api/v1/setup?check=1&manual=1`), `c714238d6`
  ve `e358ebe3c` ("Kurulum tamamlanıyor" etkin ve sınırlı gösterilir, "Ters
  DNS bekleniyor", tamamlanırken "Planı düzenle" yok), `2e273cc55` ile
  `1c5454c53` arası (bekleme durumu denetiminin on altı değişikliği: kurulumun
  yeniden bağlanması, Bileşenler güvenlik duvarı şeridi, alpha.84'ün O4 ve
  O5'i, Dashboard'ın ilgi bildirimi, O6, Posta paketleri kartı, türlü posta
  profili cümleleri, sunucu değişikliği beklemeleri, uzun isteklerde dönen
  simgeler, HSTS'nin kalan süresi `hsts_retire_remaining_seconds`, kenar
  çubuğundaki yapı kimliği, laboratuvar taklidinin `valid_for_seconds`'ı),
  `8e68b3ce2`, `3abbe3f76` ve `0ad26074d` (denetimin sahibin aynı gün karar
  verdiği 16., 25. ve 35. satırları) ve `8dfc3ff69`, `733b798db`, `795f31674`
  ve `89cf88397` (ekran görüntüsü turunun düzeltmeleri). Bunların yanında:
  `8b09e4e61` (yayımlayan iş hakkında alpha.84 kayıtlarında bir düzeltme),
  `a87ce0b97` (sürüm kurtarma yoklayıcısı `managed_site_files` satırlarını ve
  kararlı bir özeti kaydeder), `0b43ee81e` (on ikinci tarayıcı incelemesi
  turu), `a945a4dbf` ve `e3feee06d` (set16 düzeneği ve on sekizinci gerçek
  sistem kaydı, yalnız kanıt) ve belgeler. Şema değişikliği yok, yeni rota yok
  ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.85.tr.md)).
  - *Ölçülen: on sekizinci gerçek sistem kaydı, set16, yayımlama öncesi ölçüm*
    ([set16](deploy/e2e/release-recovery/evidence/set16-20261014/README.md),
    14 Ekim 2026 UTC; geçici QEMU/KVM konukları, gerçek, başsız bir Chrome;
    sabit commit `d5d673eb`'nin (`89cf88397` artı sıra politikası) ve
    yayımlanan arşivle bayt bayt aynı olmayan, alpha.84 etiketinin yerel
    yeniden derlemesinin test lisanslı derlemeleri). Debian 13'e temiz kurulum:
    sürüm v0.1.0-alpha.85, şema 44. Debian 13 ve Ubuntu 24.04'te alpha.84'ten
    güncelleme, her biri `update_verified`, taban 85, defter 44, Alan adları tek
    satır `managed_unchanged`. Kusurlu aday ikisinde de kendiliğinden geri
    döndü (`recovered`, `rollback_verified`, iki otomatik deneme) ve geri
    dönüşten sonra defter `equal-except-volatile` idi; `managed_site_files`'ta
    yalnız `observed_at` değişti, kararlı özet eşit: bu, alpha.84'ün açık
    bulgusunu bu sabit commit için yanıtlar. Tarayıcıda: Dashboard her
    laboratuvarda yükleme başına bir koşullu tarama gönderdi ve güncellenen adaylarda
    Posta paketleri kartı "Yeniden taramak için Bileşenleri aç" olmadan kontrol ediliyor →
    "Hazır" geçti; konuğun saati yaklaşık ±90 sn kaymışken sayfa her seferinde açıldı; Agent
    durmuşken (yalnız Debian) Türkçe güvenlik duvarı şeridi dikkat yüzeyinde
    Türkçe konuştu ve tek Yeniden tara'dan sonra "Güvenlik duvarı: Açık" dedi
    (O4, O5), "İlgi istiyor" Agent'ı adıyla söyledi (O6); kenar çubuğundaki
    yapı kimliği 1280×800 ve 390×844'te tek satırda durdu. Ulaşılamayan ya da
    ölçülmeyen: "Kurulum tamamlanıyor" (hiçbir laboratuvar konuğunun ters DNS
    adı yok), güncelleme kartının meşgul durumu, Arch, temiz bir Ubuntu
    kurulumu, Posta paketleri kartının bekletilme durumu. O1–O3 gözlemleri
    (sayfanın dil niteliği, İngilizce bir güvenlik duvarı motoru adı, ham
    denetim işlemi kimlikleri), önceden var olan ve yargılanmayan. Adayın
    hiçbir kusuru gözlenmedi. Hiçbir P0 satırını kapatmaz.
  - *Bileşen testleri:* `go test ./cmd/panel/...` 1542 geçti, 6 atlandı, 0
    başarısız (`1c5454c53`'te; ondan sonra hiçbir Go değişmedi);
    `go test ./cmd/agent/...` WSL konuğunda temiz bir bağlama ad alanında 1798
    geçti, 29 atlandı, 0 başarısız (`a94f83cb0` ile `e358ebe3c` arası); `npm test` 1391/1391 ve
    bütçe içinde `npm run build` (15 Ekim 2026'da `5443fe055`'te yeniden
    çalıştırıldı); sürüm hazırlığının üç sözleşme testi geçer. On ikinci
    tarayıcı incelemesi turu: taklide karşı 8 yapılandırmada 31 durum;
    kusurları set16'dan önce düzeltildi.
  - *Burada yanıtlanan, daha önce listelenmemiş:* sahibin kurulu ikinci
    sunucudan bildirimi (kurulumun tamamlanması, ters DNS beklemesi); D-033 ve
    denetimi.
  - *alpha.84 listesinden burada yanıtlanan:* O4, O5 ve O6; Posta paketleri
    kartının bayat kopyası; Türkçe Bileşenler sayfasındaki çevrilmemiş posta
    profili metni; kenar çubuğundaki yapı kimliğinin sözcük ortasından
    kırılması; HSTS süresinin iki saati karşılaştırması; laboratuvar
    araçlarının yalnız `valid_until` göndermesi; otomatik geri dönüşten sonraki
    `managed_site_files` bulgusu (set16'nın sabit commit'i için).
  - *Yayımlama, 15 Ekim 2026 (UTC).* Sahip #210 numaralı çekme isteğini
    `main`'e `36c33c4531ee6c1306d324db7a666403176f3bf7` olarak squash ile
    birleştirdi (ağacı `c451c26de3cb179251e8dfd4b033ec7a9e18005e`); çekme
    isteğindeki CI: 23 iş başarılı, 1 iş atlandı (yayımlayan iş, yalnız
    etiket). O `main` commit'indeki koşu (38685686782) önce başarısızlıkla
    sonuçlandı: 2 iş ("Platform portability - Linux arm64 compile only" ve
    "Panel race - Server setup") hiçbir adım çalışmadan başarısız oldu; ikisinde
    de GitHub'ın şu hatası vardı: "An action could not be found at the URI
    https://codeload.github.com/actions/setup-go/tar.gz/924ae3a1…"
    (`actions/setup-go@v6` indirilemedi). Sürümü hazırlayan kişi başarısız
    işleri yeniden çalıştırdı; koşu başarıyla sonuçlandı: 24 iş, 0 başarısız.
    Etiket ancak bundan sonra gönderildi; yani "`main`'deki koşu bitti, sonra
    etiket" sırası bu kez izlendi. Sahip `CELIKPANEL_RELEASE_SEQUENCE` depo
    değişkenini 84'ten 85'e çıkardı ve `v0.1.0-alpha.85` açıklamalı etiketini
    (etiket nesnesi `c491a103f2f6913f58e5ba418a3361188ef11dde`) oluşturup
    gönderdi. Etiketin CI koşusu (38688902643) 24 işle başarıyla tamamlandı ve
    sürümü 2026-10-15T06:10:06Z'de altı dosyayla ön sürüm olarak yayımladı.
    Platform arşivi, genel arşivle bayt bayt aynı, 66.146.417 bayt, SHA-256
    `cb6424b712052df2768f6c16dd6a66c8ea05a13393e71933c38ae639c3fb0792`, sıra
    85. Dosyaları sürümü hazırlayan kişi bir indirmeden denetledi (`gh release
    download`; hazırlayan kişi bildirdi, burada bir dosyada kayıtlı değil): iki
    `.sha256` dosyası doğrulanır; manifest (332 bayt: sıra 85, sürüm
    v0.1.0-alpha.85, commit `36c33c45…`, `published_at` 2026-10-15T05:14:06Z,
    linux/amd64) ve 64 baytlık Ed25519 imzası, izlenen
    `deploy/release-signing-ed25519.pem` ile (SHA-256
    `7eadeb0b156f1a821575c4293fe664b44b8004bcdb5e9e770122cb5c144c68bb`;
    alpha.84'ünkiyle aynı) `openssl pkeyutl -verify -rawin -pubin` kullanılarak
    doğrulanır; arşivde 234 üye var, içindeki `libexec/get.sh` 85 /
    v0.1.0-alpha.85'i sabitler, `release-sequence-policy` 85 der, önceki 84
    `f0157e6c8f1614cff176821172f8a9067493e625`, `release.commit` `main`
    commit'idir, arayüz paketi `web/dist/assets/app-Br53Jd-B.js`'tir (242.703
    bayt, SHA-256
    `33930d92e988c87ad677de54a3e2ef5c4b53361b64c777686eb4f0121806eda4`;
    alpha.84'ünki `app-CX7VTgkx.js` idi) ve içerik denetçisi ile kabul-lisansı
    denetçisi ikisi de 0 döndürdü. Sınır: etiketin dosyaları bir derleme
    konuğundaki klondan değil, Windows'ta `git archive` ile alındı. İndirme
    portalı paketi `deploy/build-download-portal.sh` ile imza öncesi kipte
    derlendi (özel anahtar kullanılmadı): 132.665.325 bayt, SHA-256
    `80358e4b84551778906833a9750bff2ab66a79ddfca0653668a7ae2565c8d69b`, 54 üye,
    iki kez bayt bayt aynı derlendi; `releases/latest.txt` v0.1.0-alpha.85;
    paketlenen `get.sh` (SHA-256
    `9b0cf04f0cd52578d837c37c41cea5adf19d81b0eb8d8b2fdbd2c1aeaf598d2f`)
    etiketinkine eşit. Canlı sitenin bir kopyasında terfi aracı provası
    yapılmadı. Portalı sahip değil, sürümü hazırlayan kişi yayımladı; sahibin 15
    Ekim 2026 tarihli talimatı uyarınca ("bunları neden sen yapmıyorsun…
    benden istiyorsun"; bu sürümden itibaren birleştirme, depo değişkeni, etiket
    ve portal yayımı hazırlayan kişiye aittir, kurulu panel güncellemelerini ise
    yalnız sahip yapar), `deploy/publish-download-portal.ps1` ile
    (`-PreviousVersion v0.1.0-alpha.84 -TargetVersion v0.1.0-alpha.85
    -TransferTimeoutSeconds 1800`). Göreli betik yoluyla yapılan ilk çağrı
    hiçbir aktarım olmadan parametre bağlama aşamasında durdu (`Join-Path :
    Cannot bind argument to parameter 'Path' because it is an empty string`,
    19. satır: `$PSScriptRoot` bir parametre varsayılanında boş). Betiğin mutlak
    yolu ve açık `-Promoter` ile `-PublicVerifier` ile yapılan ikinci çağrı
    başarılı oldu: terfi aracı `status: committed`, önceki v0.1.0-alpha.84,
    yedek `httpdocs.before-v0.1.0-alpha.85.20261015T062427Z…`, genel doğrulama
    `status: ok` (26 sınırından 26 istek, 66.686.303 baytlık bir arşiv GET'i),
    `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`. 06:24:40Z'de dışarıdan okuma:
    `releases/latest.txt` v0.1.0-alpha.85'tir; `get.sh`
    `Strict-Transport-Security: max-age=15768000; includeSubDomains` ile
    sunuluyor ve 85'i sabitliyor; `releases/latest.json` sıra 85'i, `36c33c45…`
    commit'ini ve `cb6424b7…` SHA-256'sını söyler. **Kurulu paneller: bu kayıt
    yazılırken güncellenmemişti; sahip sonra güncelledi.** Bunu yalnız sahip,
    panelin kendi güncelleme ekranından başlatır ve iki sunucu için de öyle yaptı
    (15 Ekim 2026 tarihli altı ekran görüntüsü ve bir mesaj, yaklaşık 07:00Z'de
    alındı; 09:58Z'de kaydedildi). İkisi de Current version v0.1.0-alpha.85,
    commit `36c33c45…` gösteriyor ve kenar çubuğundaki yapı kimliği tek satırda.
    Sahibin gözlemleri, dışarıdan bir okuma ve kabul kanıtı değil: Frankfurt'un
    güncellemesi sırasında sayfa, güncellemenin kendi beklenen yeniden
    başlatması içinde, uyarı renginde bir "could not be read just now, so it is
    not known whether it has finished" bildirimi ve aynı şeyi söyleyen bir toast
    gösterdi; sahip bunun, ortada sorun yokken sorun gibi okunduğunu söylüyor.
    **Sonraki sürüm için açık (D-033, D-024):** beklenen yeniden başlatma
    penceresinde T+ sayacıyla sakin ilerleme; uyarı yüzeyi ve "bilinmiyor"
    ifadesi yalnız pencere geçtikten sonra ya da doğrulanmış başarısızlıkta;
    bir bildirim şeridi artı bir toast yerine tek bir bildirim (bakılacak kod:
    `web/src/components/SystemUpdateOperation.tsx`,
    `web/src/components/PanelUpdateCard.tsx`). Boston'un Panosu güncellemeden
    sonra 5 / 5 hizmeti, türlenmiş kısmi posta profili metnini ve "Nothing
    CelikPanel read needs action" yazısını gösterdi; Needs attention güncellemeden
    önce (alpha.84) bir okumada başarısız olmuştu, neden bilinmiyor. Frankfurt'un
    Panosu güncellemeden hemen sonra "Checking…" durumlarını gösterdi; sonuç
    yakalanmadı. "Recent activity" hâlâ ham denetim kimliklerini gösteriyor
    (set16 O3). Bildirilmedi, bu yüzden kaydedilmedi: güncelleme sırasında tam
    ekran lisans sayfası, Agent'ın sürümü, Frankfurt'un güncellemeden sonraki
    kurulum son adımı ve `postconf -n >/dev/null` çıktısı. Laboratuvar ortamı notu, ürün gerçeği değil: laboratuvar
    bilgisayarı KB5127648 numaralı Windows güncellemesinden sonra KVM'yi kaybetti
    (AMD; microsoft/WSL sorunları #41917 ve #41918) ve sahip set16'yı
    çalıştırmak için o güncellemeyi kaldırdı. Yayımlanma, ürün kabulü değildir.
    [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.85.tr.md), "Yayımlama
    kaydı", her adımı kimin yaptığını ve kimin bildirdiğini söyler.
  - *Sonraki sürüm için açık, sürüm notlarının saydığı bu sürümün sınırlarıyla:*
    `deploy/publish-download-portal.ps1` göreli betik yoluyla çöker, çünkü
    parametre varsayılanları `$PSScriptRoot`'u kullanır (varsayılanlar betiğin
    gövdesinde hesaplanmalı); hiçbir kurulu sunucu ölçülmedi; "Kurulum tamamlanıyor"a ve güncelleme
    kartının meşgul durumuna gerçek sistemde ulaşılamadı (yalnız bağlanan
    testler ve taklide karşı tarayıcı), bileşen kilidinin yeniden bağlanmasına,
    yayılan alan adı kontrollerine ve HSTS'nin kalan süresine de; yanıt veren
    çözümleyici adlandırılmaz; sonraki çözümleyici değişikliği yalnız bir Agent
    güncellemesinden sonra etkili olur; set16 bir sabit commit çalıştırdı, bu
    yüzden sürüm hazırlığı `5443fe055` (85 sabitleri) ölçülmüş hiçbir derlemede
    yok; alpha.84 tabanı yayımlanan arşivle bayt bayt aynı olmayan yerel bir
    derlemeydi; kurtarma temel dosyası bir geri dönüşten sonra kusurlu adayı
    adlandırır (set12, set15, set16); set16'nın O1–O3'ü; şablonlu metin
    (`component_not_installable`, roller, posta profilleri dışında "rescan");
    Arch; ve yukarıdaki alpha.84 sürümünün bu sürümün ele almadığı her sınırı.
  - Bu sürüm ya da yayımlanması hiçbir P0 işini kapatmaz ve ilerletmez.
    P0.1–P0.5 **kısmi** kalır; set16 bir ölçümdür, kabul değildir.
    Yayımlanması kurulu hiçbir paneli güncellemedi; güncellemeyi yalnız sahip,
    panelin kendi güncelleme ekranından başlatır.

- **v0.1.0-alpha.86 15 Ekim 2026'da yayımlandı; hiçbir kurulu sunucu henüz
  güncellenmedi.** 15 Ekim 2026'da aday olarak yazıldı, aynı gün set17 ve set17b
  gerçek sistem kayıtları ile yayımlanması için güncellendi.
  v0.1.0-alpha.86 numarasını, sahibin 13 Ekim 2026 tarihli kalıcı talimatı
  uyarınca sürümü hazırlayan seçti (sürüm hazırlığı `313f3eea2`; önceki olarak
  alpha.85 sürüm commit'i `36c33c45…` ile 85'ten sonra sıra 86). İş, sahibin
  15 Ekim 2026'da ikinci kurulu sunucunun alpha.85'e gerçek güncellemesi
  sırasındaki gözlemiyle başladı: panel güncellemenin planının söylediği gibi
  yeniden başlarken güncelleme sayfası uyarı renginde "şu an okunamadı; bu
  yüzden bitip bitmediği bilinmiyor" bildirimi ve aynı şeyi T+02:59 ile
  söyleyen bir köşe bildirimi gösterdi; sahibin sözleri özetle: hiçbir sorun
  yokken bu bir sorun gibi görünüyor. D-033 ve D-024 uygulanır; yeni karar
  kaydedilmez (D-033 altındaki tarihli bir not bu adayın onu nasıl uyguladığını
  listeler). Sahibin 15 Ekim 2026 tarihli "devam. sorun yok." yanıtı, bu
  sürümün eldeki kalemlerle çıkacağına ve ikinci sunucu işinin sonra geleceğine
  karar verdi. Aday, `main`'in `36c33c453` commit'inden ayrılan
  `fix/alpha86-update-restart-notice` dalıydı. Ürün commit'leri: `8e27dd0eb` ve
  `15d80851e` (güncellemenin kendi yeniden başlaması, başlangıçtan 6 dakika ve
  ilk kopan okumadan en az 2 dakikalık bir sınır içinde sakin ilerleme olarak,
  iki bildirim yerine tek bildirimle), `f89551e9b` (yayımlama betiği yardımcı
  betik varsayılanlarını gövdede çözer), `0082c9d08` ve `1abe1717d` (okumalar
  yalnız sekme görünürken, sekme yeniden gösterilince hemen bir okuma),
  `d2c0add01` (sayfanın dil özniteliği, set16 O1), `151969774` ve `ef7690fc0`
  (27 bileşen adı ve açıklaması arayüz dilinde, O2), `8a5f299fa`, `8a3729cbe`
  ve `7956001d0` (179 denetim eylemi cümle olarak; listeyi kaynaktan türeten
  bir Go testiyle, O3), `4372fc86e` ve `8fe746582` (`system` aktörü "Sistem"
  diye söylenir ve `system` kullanıcı adı ayrıldı, `USERNAME_RESERVED`),
  `cd2275e47`, `d2b58e7e9`, `297f1f0b1`, `00138c530`, `a6bdf410b` ve
  `21f07e7a8` (hiçbir cümle yeniden tarama istemez; Dashboard, Bileşenler
  sayfası ve bir bileşenin kendi sayfası doğrulanamayan kaydı kendileri
  kontrol eder ve tutulan kontrol kendiliğinden sürer), `80d763949`,
  `0a81043cf` ve `370afa2c9` (`component_not_installable` içinde platform,
  posta profillerinde rol adları ve çoğul gereksinimler), `e2c630faa` (Agent,
  ters DNS yanıtının arkasındaki çözümleyiciyi adlandırır:
  `reverse_dns_resolver` ve `reverse_dns_resolvers_disagree`) ve `1f564fdb0`,
  `01861bfc9` ve `e2853c873` (Mağaza'nın "Durum henüz bilinmiyor"u ve on
  dördüncü tarayıcı turunun düzeltmeleri) ve gerçek sistem kayıtlarından sonra
  `e8aa9c5c0` (set17 D1: lisans kapısı son olumlu kararını güncellemenin
  yeniden başlaması boyunca korur), `b7b0f4766` (oturum kapısı
  `503 PANEL_STARTING` yanıtını güncellemenin yeniden başlamasına bırakır) ve
  `7265d3c99` (set17b F1: gezinti kilidi yeniden başlamayı en geç
  başlangıçtan 6 dakikaya dek kapsar; sürümü hazırlayanın 15 Ekim 2026 kararı,
  D-033 ve sahibin 13 Ekim 2026 tarihli kalıcı talimatı altında, sahibin kararı
  değil); üçü de yalnız web'de. Ayrıca: `a45c1bfcb` (14. tarayıcı turu; 13. tur
  `15d80851e` içinde), `59e793b2b`, `389ce2831` ve `155a984ea` (15. tarayıcı
  turu), `4a29f4754`, `0bf1ee601` ve `1f9495f7b` (düzenekleriyle set17 ve
  set17b gerçek sistem kayıtları), `d72e4528a` (kabuldeki düzeltmeleri),
  `498dc49e1` (`main`'den birleştirilen bir laboratuvar testi yarışı) ve
  belgeler. Şema değişikliği yok, yeni yol yok
  ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.86.tr.md)).
  - *Ölçülen:* adayın daha önceki commit'lerinde, test lisanslı yapılarla
    QEMU/KVM konuklarında iki gerçek sistem kaydı; kabul kanıtı değildir:
    `313f3eea2`'de
    [set17](deploy/e2e/release-recovery/evidence/set17-20261015/README.md)
    (Debian 13'te temiz kurulum; Debian 13 ve Ubuntu 24.04'te alpha.85'ten iyi
    ve kusurlu güncelleme, `update_verified` ve
    `recovered`/`rollback_verified`, defter `equal-except-volatile`; adayın
    kendi güncelleme sayfası iki kez) ve `ecd2a5f08`'de
    [set17b](deploy/e2e/release-recovery/evidence/set17b-20261015/README.md)
    (Debian 13; bir laboratuvar gecikmesiyle yapılmış yaklaşık 3 dakikalık
    yeniden başlama kesintisi; ürünün özelliği değil, laboratuvar
    değişikliği). Sonuç: adayın güncelleme sayfası beş aday koşusunun hepsinde
    (set17'de iki, set17b'de üç) "bilinmiyor" metninden ve uyarı yüzeyinden 0
    örnekle sakin yeniden başlamayı gösterdi; alpha.85'in sayfası üç denetim
    koşusunun hepsinde ikisini de gösterdi; set17 D1'i kaydetti (iki koşunun
    birinde lisans kapısının penceresi yeniden başlamanın üstünde), düzeltmesini
    taşıyan adayda set17b'nin iki koşusunda yeniden üretilmedi (mekanizma
    kanıtlanmadı); set17b F1'i kaydetti (kilit kesintinin ortasında T+120
    sn'de bitti), sonradan `7265d3c99`'da değiştirildi ve bu gerçek sistemde
    ölçülmedi. `PANEL_STARTING` sayfaya hiç ulaşmadı; 6 dakikalık gecikme
    metni üretilmedi. Doğruluk kaynağı README'lerdir; sürüm notları onları
    özetler.
  - *Bileşen testleri:* `go test -v ./cmd/panel/... ./internal/transport/...
    ./internal/auth/...` 1602 üst düzey test geçti, 6 atlandı, 0 başarısız
    (`8fe746582`'de ve aynı sayılarla yeniden `21f07e7a8`'de);
    `go test ./cmd/agent/...` 1799 geçti, 29 atlandı, 0 başarısız, WSL
    konuğunda temiz bağlama ad alanında (`1abe1717d`'de; Agent'ın derlediği
    hiçbir şey ondan sonra değişmedi); `21f07e7a8`'den sonra hiçbir Go dosyası
    değişmedi, bu yüzden Go yalnız web'deki düzeltmelerden sonra yeniden
    koşulmadı; `npm test` 1463/1463 (`00138c530`'da ve yeniden `313f3eea2`'de),
    ardından `7265d3c99`'da 1483/1483 (ve yeniden `155a984ea`'da) ve bütçe
    içinde `npm run build`; sürüm hazırlığının üç sözleşme testi geçer. 13.
    tarayıcı turu: taklide karşı 8 yapılandırmada yeniden başlama bildiriminin
    üç durumu; 14. tur: 8 yapılandırmada 23 durum, ardından düzeltilen altı
    kusur ve `npm run build`'in bulduğu yedinci bir düzeltme (paket bütçesi);
    15. tur: 8 yapılandırmada bir yeniden başlama boyunca lisans kapısı, oturum
    kapısının `PANEL_STARTING`'i ve kilit.
  - *Burada alpha.85 listesinden ve sahibin bildiriminden yanıtlanan:*
    beklenen yeniden başlama sırasında sorun gibi görünen bildirim (c);
    yayımlama betiğinin `$PSScriptRoot` kusuru; görünürlüğe bağlanmamış kurma
    penceresi ve kurulum okumaları; set16'nın O1–O3'ü ve iki kurulu sunucuda
    ham denetim kimlikleri (h); şablonlu metin (`component_not_installable`,
    roller, posta profilleri dışında "rescan"); yanıt veren çözümleyici
    (kaynakta; Agent güncellemesi ister). Hepsi kaynakta ve bileşen
    testleriyle; hiçbiri gerçek sistemde ölçülmedi.
  - *Yayımlama, 15 Ekim 2026 (UTC).* Hepsini sürümü hazırlayan kişi yaptı,
    sahibin 15 Ekim 2026 tarihli talimatı uyarınca (birleştirme, depo
    değişkeni, etiket ve portal yayımı hazırlayan kişiye aittir; kurulu panel
    güncellemelerini yalnız sahip yapar). #213 numaralı çekme isteği (CI: 24 iş,
    hepsi başarılı ya da atlandı) `main`'e
    `8d260f317e58bed7fcd84c6cbb01823c4fe3f166` olarak squash ile birleştirildi
    (ağacı `5aaee3d01a4c80632ee3e1abec2c11c986da90df`). `main` commit'indeki
    koşu (38795120470) 24 işle başarıyla sonuçlandı; etiket ancak koşu
    bittikten sonra gönderildi, yani "`main`'deki koşu bitti, sonra etiket"
    sırası izlendi. Hazırlayan kişi `CELIKPANEL_RELEASE_SEQUENCE` depo
    değişkenini 85'ten 86'ya çıkardı ve `v0.1.0-alpha.86` açıklamalı etiketini
    (etiket nesnesi `8399668a3fc600ed3951c1c3c22739b3f4ffa35d`) oluşturup
    gönderdi. Etiketin CI koşusu (38797990342) 24 işle başarıyla tamamlandı ve
    sürüm 2026-10-15T20:18:29Z'de ön sürüm olarak altı dosyayla yayımlandı.
    Platform arşivi, genel arşivle bayt bayt aynı, 66.159.282 bayt, SHA-256
    `5949a0fd36f8a9f9f0308749962ec92c641df0e8cdbce72ed6b6316578a16a7d`, sıra 86.
    Dosyaları hazırlayan kişi bir indirmeden denetledi (`gh release download`;
    denetimler `CelikPanel-S2-Debian` konuğunda; hazırlayan kişi bildirdi,
    burada bir dosyada kayıtlı değil): iki `.sha256` dosyası doğrulanır;
    manifest (332 bayt: biçim v2, sıra 86, sürüm v0.1.0-alpha.86, commit
    `8d260f31…`, `published_at` 2026-10-15T19:35:12Z, linux/amd64, arşivin
    SHA-256'sı ve boyutu eşleşir) ve 64 baytlık Ed25519 imzası, izlenen
    `deploy/release-signing-ed25519.pem` ile `openssl pkeyutl -verify -rawin
    -pubin` kullanılarak doğrulanır (SHA-256
    `7eadeb0b156f1a821575c4293fe664b44b8004bcdb5e9e770122cb5c144c68bb`,
    alpha.85'inkiyle aynı); arşivde 237 üye var, `libexec/get.sh` 86 /
    v0.1.0-alpha.86'yı sabitler (SHA-256
    `0a71748503e8e8b67766577a269379eb48f92da968f1daf00f5f6c47a286dbf7`),
    `release-sequence-policy` 86 der, önceki 85
    `36c33c4531ee6c1306d324db7a666403176f3bf7`, `release.commit` ve
    `release.tree` etiketinkilerle eşittir, ikili dosyalar go1.26.5 trimpath
    CGO_ENABLED=0'dır, bekçiler 0 döndürdü ve arayüz paketi
    `web/dist/assets/app-DAGE4avW.js`'tir (248.116 bayt, SHA-256
    `262f8434444ad325249c8949b34f9d4cd3ee7bc2839aa088986ad8a166dba33c`;
    alpha.85'inki `app-Br53Jd-B.js` idi). Sınırlar: etiketin dosyaları bir
    derleme konuğundaki klondan değil, Windows'ta `git archive` ile alındı;
    arşiv alpha.85'in paketiyle dosya dosya karşılaştırılmadı. İndirme portalı
    paketi `deploy/build-download-portal.sh` ile imza öncesi kipte derlendi
    (özel anahtar kullanılmadı): 132.691.628 bayt, SHA-256
    `a36496cdca0547609b12e2aaa0d103127d5ea3ed9cebd976a857dc865151e72b`, 54
    üye, iki kez bayt bayt aynı derlendi; `releases/latest.txt`
    v0.1.0-alpha.86; terfi aracının paket kuralları paketi kabul etti; etikette
    portal sözleşme testi 0 döndürdü, genel doğrulayıcı testleri 17'de 17, terfi
    testleri 14'te 14 geçti. Canlı sitenin bir kopyasında terfi aracı provası
    yapılmadı ve `deploy/test-download-portal-publisher.ps1` çalıştırılmadı.
    Portal `deploy/publish-download-portal.ps1` ile yayımlandı (mutlak yol, açık
    `-Promoter` ve `-PublicVerifier`, `-PreviousVersion v0.1.0-alpha.85
    -TargetVersion v0.1.0-alpha.86 -TransferTimeoutSeconds 1800`):
    `CELIKPANEL_PORTAL_UPLOAD_READY`, `CELIKPANEL_PORTAL_UPLOAD_PINNED`, terfi
    aracı `status: committed`, önceki v0.1.0-alpha.85, yedek
    `httpdocs.before-v0.1.0-alpha.86.20261015T202726Z…`, genel doğrulama
    `status: ok` (26 istekten 26'sı), `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`;
    mutlak yolla yapılan bu çağrı göreli yol kusurunun düzeltmesini denemedi.
    20:27:35Z'de dışarıdan okuma: `releases/latest.txt` v0.1.0-alpha.86'dır
    (yayımdan önce 20:24:59Z'de v0.1.0-alpha.85 okunuyordu); `get.sh`
    `Strict-Transport-Security: max-age=15768000; includeSubDomains` ile
    sunuluyor ve 86'yı sabitliyor; `releases/latest.json` sıra 86'yı,
    `8d260f31…` commit'ini ve `5949a0fd…` SHA-256'sını söyler. **Kurulu
    paneller: bu kayıt yazılırken güncellenmemişti.** Bunu yalnız sahip,
    panelin kendi güncelleme ekranından başlatır. Sahibin bildireceği ve o
    zamana kadar kaydedilmeyecek olanlar: iki sunucunun güncelleme sonucu ve
    güncelleme sayfasının yeniden başlama sırasında gösterdiği (sakin bildirim,
    kapı iletişim kutusunun olmaması, kilit), güncelleme sırasında tam ekran
    lisans sayfası, Agent'ın sürümü, Frankfurt'un güncellemeden sonraki kurulum
    son adımı ve `postconf -n >/dev/null` çıktısı. Yayımlanma ürün kabulü
    değildir. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.86.tr.md),
    "Yayımlama kaydı", her adımı kimin yaptığını ve bildirdiğini söyler.
  - *Sonraki sürüm için açık, sürüm notlarının saydığı bu sürümün sınırlarıyla:* gerçek sistem
    kayıtları `313f3eea2`'yi ve `ecd2a5f08`'i ölçtü; bu yüzden `7265d3c99`'un
    F1 kilit uzatması (kilidin iki dakikadan sonra panel yanıt verene dek
    tutulması ve değişen satırı) gerçek sistemde ölçülmedi; oturum kapısının
    `PANEL_STARTING` yolu gerçek sistemde çalışmadı; 6 dakikalık gecikme metni
    üretilmedi; Ubuntu 24.04 ve Arch set17b'de, Arch ve temiz Ubuntu kurulumu
    hiçbirinde koşulmadı; 6 dakikalık sınır laboratuvar güncellemelerine ve bir
    sahip gözlemine dayanır; yeni güncelleme ekranı ancak bundan sonraki
    güncellemede görülür; çözümleyici cümlesi Agent güncellemesi ister;
    denetim günlüğü aktör türü saklamaz; hiçbir kurulu sunucu ölçülmedi; ve
    yukarıdaki alpha.85 sürümünün bu sürümün ele almadığı her sınırı ("Kurulum
    tamamlanıyor"a ve güncelleme kartının meşgul durumuna gerçek sistemde
    ulaşılamadı, geri dönüşten sonra kurtarma temel dosyası, Arch, sahibin
    alpha.85 güncellemesinden sonra bildirmedikleri).
  - Bu sürüm ve yayımlanması hiçbir P0 işini kapatmaz ve ilerletmez. P0.1–P0.5
    **kısmi** kalır. Yayımlanması kurulu hiçbir paneli güncellemedi;
    güncellemeyi yalnız sahip, panelin kendi güncelleme ekranından başlatır.

- **v0.1.0-alpha.87 yayımlandı, 16 Ekim 2026; hiçbir kurulu sunucunun
  güncellendiği henüz bildirilmedi.** 16 Ekim 2026'da aday olarak yazıldı ve aynı
  gün yayımlanması için değiştirildi.
  v0.1.0-alpha.87 numarasını sahibin 13 Ekim 2026 tarihli kalıcı talimatı
  uyarınca sürümü hazırlayan seçti (sürüm hazırlığı `471377d60`, 86'dan sonra
  sıra 87, önceki olarak alpha.86 sürüm commit'i `8d260f31…`). Sahibin, ikinci
  kurulu sunucunun (Boston, ikincil DNS) web sitelerini ve postayı birincinin
  (Frankfurt, birincil DNS) tam eşi olarak barındırması hedefinin birinci
  bölümüdür; sahibin 15 Ekim 2026 tarihli "devam. sorun yok." yanıtı bu işi
  alpha.86'nın sonrasına bıraktı. main `e3c8f735a` (13 Ekim 2026 tarihli main) üzerinde
  salt-okur bir inceleme sekiz boşluk buldu; sahibin kararını gerektirmeyen beşi düzeltildi
  ve ikinci bölüm için sahibin üç kararı açık kalır: birincilin kendi kurulumu
  eşin posta sunucusu adını taşısın mı, birincildeki altyapı bölgesi için bir
  düzenleyici ve ana makine kayıtları uzak DNS bağlantısıyla kendiliğinden mi
  gitsin. O zamana dek Boston'un posta sunucusu adının kaydını sahip
  Frankfurt'ta ya da DNS sağlayıcısında yapar. D-021 ve D-033 uygulanır; yeni
  karar kaydedilmez (ikisinin altında tarihli notlar). Sürümü hazırlayanın birinci
  bölüm için verdiği kararlar (sürüm notlarında listelidir; set18b O5'in "Özel
  kurulum" etiketi de bunlardandır) D-021, D-033 ve sahibin 13 Ekim 2026 tarihli
  kalıcı talimatı altında verildi; hiçbiri sahibin kararı değildir ve sahip
  onaylayabilir ya da değiştirebilir. Aday,
  `feat/alpha87-second-server` dalıydı (#215 numaralı çekme isteği),
  `main`'in alpha.86 sürüm commit'i `8d260f317`'den. Ürün commit'leri:
  `99e90ac74` (`POST /api/v1/setup/extend`, genişletme işareti ve tabanı,
  durum alanları `extension` ve `extension_base`), `eddc11610` (düzeltilen
  posta sunucusu adı yalnız işlemi kabul edilince kaydedilir), `60ea75c1c`
  (ikincil DNS sunucusunda posta kutusu birincili ve tam kaydı adlandırır,
  `mail_dns_guidance`), `f51d98e4b` (hazır ekranından ve Ayarlar'dan "Bu
  sunucunun kurulumunu genişletin", incelemenin üç bloğu, "Genişletmeden
  vazgeç"; her açık denetim için tek türlü cümle), `450af0d88` ve `32f0a3766`
  (hazırlanmış sunucuda kurulum üzerinden Bileşenler postası, posta sunucusu
  adının "Değiştir"i, ikincil kutusu), `c40f14f87` ve `b67987865` (16.
  tarayıcı turundan yedi düzeltme) ve `6b363ac46` (set18 D1: genişletme artık
  tamamlanmış çalışmayla açılmaz, ek alan `superseded`; O1: başlayan çalışma
  ilk adımını adlandırır; O3: basılan devam tek uçuşlu kalır). Ayrıca:
  `343d3eb9e` (işlem yönlendirmesi girdisi), `5d54aba1e` (16. tarayıcı turu),
  `ddea67344` ve `0be5c8e5a` (düzenekleriyle set18 ve set18b gerçek sistem
  kayıtları), `90b3fe2f2` (teslim alma düzeltmeleri), `main`'in birleştirilmesi
  (`bef12820e`) ve belgeler. Şema değişikliği yok (44; genişletme tabanı bir
  `panel_settings` satırıdır); `internal/` ya da `cmd/agent/` altında hiçbir
  şey değişmedi ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.87.tr.md)).
  - *Ölçülen:* iki gerçek sistem kaydı; test lisanslı derlemelerle Debian 13
    QEMU/KVM konukları ve bu kanıt klasöründe ilk kez konuğun içinde bir
    laboratuvar DNS yanıtlayıcısı ve bir laboratuvar ACME sunucusu (pebble);
    dışarı giden 443 paket sunucuları dışında reddedildi, 25 numaralı bağlantı
    noktasını konuğun kendi Postfix'i yanıtladı; kabul kanıtı değil:
    [set18](deploy/e2e/release-recovery/evidence/set18-20261015/README.md)
    `5d54aba1e`'de (genel DNS denetimi ve güvenilir panel sertifikasıyla "Your
    server is ready"e kurulum; Bileşenler posta yolu; posta kaydı beklemesi,
    posta sertifikası, 1.1.1.1'i adlandıran ters DNS cümlesi ve "Finishing
    setup" üzerinden Core Mail ekleyen genişletmenin hazır duruma varışı; D1
    kaydedildi, genişletme tamamlanmış çalışmayla açılıyordu) ve
    [set18b](deploy/e2e/release-recovery/evidence/set18b-20261016/README.md)
    `6b363ac46`'da (aynı akış, her adıma sayfada basılarak ekranda; D1, O1 ve
    O3'ün düzeldiği gözlendi; yeni kusur yok; O5, posta eklendikten sonra
    "Özel kurulum" amaç etiketi, kaydedildi ve olduğu gibi bırakıldı). Doğruluk
    kaynağı README'lerdir; sürüm notları onları özetler.
  - *Bileşen testleri:* `npm test` 1499'da 1499 (set18 düzeltmelerinden sonra
    ve yeniden `bef12820e`'de); `go test -count=1 -v ./cmd/panel/...` 1558
    üst düzey test geçti, 6 atlandı, 0 kaldı, 1675 alt test geçti,
    `bef12820e`'de (`6b363ac46` ile aynı Go kodu; sürümü hazırlayanın WSL konuğundaki ölçümü,
    bir dosyada kayıtlı değil), `go vet` ve gofmt temiz;
    Agent koşulmadı (değişmedi). 16. tarayıcı turu: taklide karşı 8
    yapılandırmada 36 durum, yedi kusur düzeltildi. Sürüm hazırlığının sıra
    politikası sözleşmesi geçiyor ("86 -> 87"); portal ve imzalı bildirim
    sözleşmeleri WSL konuğunda geçiyor (sürümü hazırlayanın bildirimi, bir dosyada
    kayıtlı değil).
  - *Yayımlama, 16 Ekim 2026 (UTC).* Hepsi sürümü hazırlayan kişi tarafından,
    sahibin 15 Ekim 2026 tarihli talimatı uyarınca (birleştirme, depo değişkeni,
    etiket ve portal yayımı hazırlayana aittir; kurulu panel güncellemelerini
    yalnız sahip yapar). #215 numaralı çekme isteği (CI: 24 iş, hepsi başarılı ya
    da atlandı) `main`'e `a8cddcb546302daa0f5eb65b18fe6b9566b69e66` olarak squash
    ile birleştirildi (ağaç `c63a9600572cba0dc6bd19ecb0388acb45b395c4`). `main`
    commit'indeki koşu (38834849023) 24 işle başarıyla sonuçlandı; etiket ancak
    koşu bittikten sonra gönderildi, yani "`main`'deki koşu bitti, sonra etiket"
    sırası izlendi. Hazırlayan kişi `CELIKPANEL_RELEASE_SEQUENCE` depo değişkenini
    86'dan 87'ye çıkardı ve `v0.1.0-alpha.87` açıklamalı etiketini (etiket
    nesnesi `f277e0b469acd3a33b9fb87c3327566ef1c2ba04`) oluşturup gönderdi.
    Etiketin CI koşusu (38836331003) 24 işle başarıyla tamamlandı ve sürüm
    2026-10-16T01:57:38Z'de ön sürüm olarak altı dosyayla yayımlandı. Platform
    arşivi, genel arşivle bayt bayt aynı, 66.182.207 bayt, SHA-256
    `d7b33548d431c05f99e2d98d3052692647a3c662c9cb57d60fb03bf5e5a91d60`, sıra 87.
    Dosyaları hazırlayan kişi bir indirmeden denetledi (`gh release download`;
    denetimler `CelikPanel-S2-Debian` konuğunda; hazırlayan kişi bildirdi, burada
    bir dosyada kayıtlı değil): iki `.sha256` dosyası doğrulanır; manifest (332
    bayt: biçim v2, sıra 87, sürüm v0.1.0-alpha.87, commit `a8cddcb5…`,
    `published_at` 2026-10-16T01:23:21Z, linux/amd64, arşivin SHA-256'sı ve
    boyutu eşleşir) ve 64 baytlık Ed25519 imzası, izlenen
    `deploy/release-signing-ed25519.pem` ile `openssl pkeyutl -verify -rawin
    -pubin` kullanılarak doğrulanır (SHA-256
    `7eadeb0b156f1a821575c4293fe664b44b8004bcdb5e9e770122cb5c144c68bb`; alpha.85
    ve alpha.86'nınkiyle aynı); arşivde 237 üye var, `libexec/get.sh` 87 /
    v0.1.0-alpha.87'yi sabitler (SHA-256
    `7c8823849cb2fb310b4a58d178364c9ed4d89c4d94908f0cf0856df3fb577b5d`),
    `release-sequence-policy` 87 der, önceki 86
    `8d260f317e58bed7fcd84c6cbb01823c4fe3f166`, `release.commit` ve
    `release.tree` etiketinkilerle eşittir, ikili dosyalar go1.26.5 trimpath
    CGO_ENABLED=0 ile derlenmiştir ve kabul etiketi yoktur, bekçiler 0 döndürdü,
    arayüz paketi `web/dist/assets/app-D8EjyWzW.js`'tir (248.119 bayt, SHA-256
    `b86955f5b8d4f1b3f0af15612c983b118037390e1cc01615cafa1ace4a184cb1`;
    alpha.86'nınki `app-DAGE4avW.js` idi). Sınırlar: etiketin dosyaları bir
    derleme konuğundaki klondan değil, Windows'ta `git archive` ile alındı; arşiv
    alpha.86'nın paketiyle dosya dosya karşılaştırılmadı. İndirme portalı paketi
    `deploy/build-download-portal.sh` ile imza öncesi kipte derlendi (özel
    anahtar kullanılmadı): 132.735.450 bayt, SHA-256
    `d7ec2b4940457d0b9bbe717d50506fd343ebed869b1f441348d670f35dbcf88c`, 54 üye,
    iki kez bayt bayt aynı derlendi; `releases/latest.txt` v0.1.0-alpha.87; terfi
    aracının paket kuralları kabul etti; etikette portal sözleşme testi 0
    döndürdü, genel doğrulayıcı testleri 17'de 17, terfi testleri 14'te 14
    geçti; dört portal betiği alpha.86'dan beri değişmedi. Canlı sitenin bir
    kopyasında terfi aracı provası yapılmadı ve
    `deploy/test-download-portal-publisher.ps1` çalıştırılmadı. Portal
    `deploy/publish-download-portal.ps1` ile yayımlandı (mutlak yol, açık
    `-Promoter` ve `-PublicVerifier`, `-PreviousVersion v0.1.0-alpha.86
    -TargetVersion v0.1.0-alpha.87 -TransferTimeoutSeconds 1800`):
    `CELIKPANEL_PORTAL_UPLOAD_READY`, `CELIKPANEL_PORTAL_UPLOAD_PINNED`, terfi
    aracı `status: committed`, önceki v0.1.0-alpha.86, yedek
    `httpdocs.before-v0.1.0-alpha.87.20261016T020434Z…`, genel doğrulama
    `status: ok` (26 istek), `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`. 02:04:42Z'de
    dışarıdan okuma: `releases/latest.txt` v0.1.0-alpha.87'dir (yayımdan önce
    02:02:54Z'de v0.1.0-alpha.86 okunuyordu); `get.sh`
    `Strict-Transport-Security: max-age=15768000; includeSubDomains` ile
    sunuluyor ve 87'yi sabitliyor; `releases/latest.json` sıra 87'yi,
    `a8cddcb5…` commit'ini ve `d7b33548…` SHA-256'sını söyler. **Kurulu paneller:
    bu kayıt yazılırken güncellendiği bildirilmemişti.** Bunu yalnız sahip,
    panelin kendi güncelleme ekranından başlatır. alpha.87, alpha.86'dan
    yaklaşık 5,5 saat sonra ve sahip herhangi bir sunucuyu alpha.86'ya
    güncellediğini bildirmeden önce geldi; bu yüzden alpha.86 gözlemleri de hâlâ
    açıktır; güncelleyicinin sıra tabanı alpha.85'ten ya da alpha.86'dan doğrudan
    alpha.87'ye güncellemeye izin verir (politikanın `previous_commit` değeri bir
    derleme sözleşmesi sabitlemesidir, kurulum önkoşulu değildir;
    `cmd/agent/system_update_contract.go` dosyasının okunmasından ve `cmd/`
    altında `previous_commit` denetiminin bulunmamasından çıkarılmıştır, ölçülmüş
    bir güncelleme değildir). Sahibin bildireceği ve o zamana kadar
    kaydedilmeyecek olanlar: iki sunucunun güncelleme sonucu (hangi sürümden
    olursa olsun), güncelleme sayfasının yeniden başlama sırasında gösterdiği
    (alpha.86'dan güncellemede sakin yeniden başlama bildirimi kurulu bir
    sunucuda ilk kez görülmelidir; alpha.85'ten güncellemede görünen sayfa
    alpha.85'inkidir), tam ekran lisans sayfası, Agent'ın sürümü, Frankfurt'un
    kurulum son adımı, `postconf -n >/dev/null` ve Boston'un hazır ekranında
    "Bu sunucunun kurulumunu genişletin" seçeneğinin görünüp görünmediği.
    Yayımlanma ürün kabulü değildir. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.87.tr.md),
    "Yayımlama kaydı", her adımı kimin yaptığını ve bildirdiğini söyler.
  - *Sonraki sürüm için açık, bu sürümün sürüm notlarının saydığı sınırlarla:*
    ikinci bölüm (sahibin üç kararı); ikincil DNS kutularına gerçek sistemde
    ulaşılmadı; çözümleyicilerin ayrıştığı cümle ve yavaş "Kurulum
    tamamlanıyor" çeşidi üretilmedi; genel ACME ve DNS yolu değil,
    laboratuvar; yalnız Debian 13; ham dosyalarda gözlenen ve
    değerlendirilmeyenler: yalnız web kurulumunda her Panel başlangıcında
    "not a valid FQDN" günlük satırı, `cron DEATH` satırları, güvenilir posta
    sertifikası ardından gelirken bir "self-signed fallback" bildirimi (D-033
    adayı bir iş) ve kurulumun kendi planlı yeniden başlaması çevresinde lisans
    kapısının "latest access check failed" şeridi (alpha.86'nın güncelleme
    yeniden başlama payı bunu kapsamaz); O2 ve O4 değerlendirilmedi, O5
    sürümü hazırlayanın kararıyla olduğu gibi bırakıldı; hiçbir kurulu sunucu
    ölçülmedi; ve yukarıdaki alpha.86 sürümünün bu sürümün
    ele almadığı her sınırı.
  - Bu sürüm ya da yayımlanması hiçbir P0 işini kapatmaz ya da ilerletmez.
    P0.1–P0.5 **kısmi** kalır. Yayımlanması hiçbir kurulu paneli güncellemedi;
    bunu yalnız sahibi, panelin kendi güncelleme ekranından başlatır.

- **v0.1.0-alpha.88 16 Ekim 2026'da yayımlandı; hiçbir kurulu sunucu onu çalıştırmadı.**
  Aday olarak yazıldı, aynı gün yayımlanması için değiştirildi. Numarayı sahibin 13
  Ekim 2026 tarihli kalıcı talimatı uyarınca sürümü hazırlayan seçti (sürüm
  hazırlığı `7231afdbf`, 87'den sonra sıra 88, önceki olarak alpha.87 sürüm
  commit'i `a8cddcb5…`). Tek konu: sahip 16 Ekim 2026'da Frankfurt'u
  alpha.85'ten alpha.87'ye güncelleyip eski "bağlantı kesildi" uyarısını
  görünce her adım için bir ilerleme çubuğu, bir sonrakinin altta belirmesini,
  ürkütücü hiçbir şey olmamasını ve sonda güncel durumu istedi. Aday (`main`'in
  `89995199f` noktasından `feat/alpha88-update-steps` dalı): Agent
  güncelleyicinin indirme ve doğrulama ilerlemesini okur (`b1d2ee381`); Panel
  başlatma ve durum yanıtlarında beş adım bildirir ve yeniden başlamayı
  `panel_settings` içinde `panel_update_last_restart` anahtarına ölçer
  (`22cdc2c4a`); sayfa her adım için bir çubuk, tek sakin cümleli planlı bir
  adım olarak yeniden başlamayı ve sonda "sürümüne güncellendi"yi çizer
  (`8b96ca5ce`, `b63da83e0`); adımların yanındaki kilit cümlesi kısaldı
  (`07aaa50d5`). D-024, D-032 ve D-033 uygulanır; yeni karar yok. Şema
  değişikliği yok (44) ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.88.tr.md)).
  - *Ölçülen:* web `npm test` `07aaa50d5`'te 1523'te 1523; Go `b63da83e0`'da
    (panel ve transport 1602 test, 1695 alt test, 6 atlanan; Agent 1805 test,
    2838 alt test, 29 atlanan, temiz ad alanı); tarayıcı turu 17 (8
    yapılandırmada 9 durum, bir kusur düzeltildi). **Sahibin 16 Ekim 2026
    talimatıyla gerçek sistem kaydı yok.**
  - *Açık:* Agent'ın ilerleme okuması, taban zaman damgası ve yeniden başlama
    ölçümü gerçek bir güncellemede gözlenmedi; adımlar ilk kez alpha.88'den
    güncellemede görülür (alpha.88'e güncelleme alpha.87'nin sayfasında
    çalışır), bu yüzden alpha.89 aynı kodla gelir; aynı sürümün yeniden
    denenmesi doğrulama sınırını bildirmez; hiçbir kurulu sunucu ölçülmedi.
    Hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 **kısmi** kalır;
    yayımlanma kabul olmaz.
  - *Yayımlama, 16 Ekim 2026 (UTC).* Sürümü hazırlayan kişi tarafından, sahibin
    15 Ekim 2026 talimatı uyarınca; kurulu panel güncellemelerini yalnız sahip
    yapar. #217 numaralı çekme isteği `main`'e
    `1cb3628ff1969f3fc2e9f0d848b7adf629a815b0` olarak squash ile birleştirildi
    (ağaç `abc2a0a3ee177f064d6b8af8304d66ae1feb1c63`); üzerindeki koşu
    (38865909812) 24 işle başarıyla sonuçlandı (hazırlayan kişinin zincir betiği
    önce erken durdu, çünkü `gh run watch` koşu bitmeden döndü; herhangi bir
    değişken ya da etiket adımından önce güvenle durdu ve devam ettirildi); depo
    değişkeni 87'den 88'e çıkarıldı; `v0.1.0-alpha.88` açıklamalı etiketi (nesne
    `851766854005a2a223edd9e097afd7853a02ff30`) `main` koşusundan sonra
    gönderildi; etiketin koşusu (38867798325) başarıyla sonuçlandı; sürüm
    2026-10-16T07:49:41Z'de ön sürüm olarak altı dosyayla yayımlandı. Bir
    indirmeden `CelikPanel-S2-Debian` konuğunda denetlendi (hazırlayan kişi
    bildirdi, burada bir dosyada kayıtlı değil): arşivler bayt bayt aynı,
    66.196.013 bayt, SHA-256
    `feaf77476a100425a2f048b47ece9da85a45585b5b8f3387692b497ad04a45d3`;
    manifest sıra 88, imza doğrulanır (anahtar `7eadeb0b…`); 237 üye;
    `libexec/get.sh` 88'i sabitler; politika 87'den sonra 88; `release.commit`
    ve `release.tree` etiketinkilerle eşit; go1.26.5 trimpath CGO_ENABLED=0;
    arayüz `app-DAi4coqL.js` (248.222 bayt). Portal paketi 132.766.352 bayt,
    SHA-256 `83bfe1327b4802f7c2d9b1ffdbb371227b1418a84c33a36cb8a83b502bfa63b5`,
    iki kez aynı derlendi, terfi aracı kabul etti; hazırlayan kişi yayımladı
    (committed, yedek `httpdocs.before-v0.1.0-alpha.88.20261016T080028Z…`,
    doğrulama ok, 26 istek); 08:00:37Z'de dışarıdan okundu (latest.txt, get.sh
    sabitlemesi ve latest.json hep 88). **Kurulu paneller:** sahip iki
    güncellemeyi de panelin kendi güncelleme ekranından başlattı ve ikisi de
    önceki sürümünden doğrudan alpha.89'a geçti; yani hiçbiri alpha.88'i
    çalıştırmadı (alpha.89 girdisine bakın). Sınırlar: etiket dosyaları
    Windows'ta `git archive` ile, canlı sitenin kopyasında terfi aracı provası
    yok, alpha.87'nin paketiyle dosya dosya karşılaştırma yok, yayımlayıcının
    kendi testi çalıştırılmadı. Yayımlanma kabul değildir. Kim neyi yaptı ve
    kim neyi bildirdi, [sürüm notlarının](docs/RELEASE-NOTES-v0.1.0-alpha.88.tr.md)
    "Yayımlama kaydı"nda yazılıdır.

- **v0.1.0-alpha.89 16 Ekim 2026'da yayımlandı; iki kurulu sunucuyu da sahibi,
  önceki sürümlerinden doğrudan buna güncelledi.** Aday olarak yazıldı, aynı gün
  değiştirildi. alpha.88 ile aynı ürün kodu
  (`git diff --stat 1cb3628ff HEAD -- cmd internal web` boştur); sahibin 16 Ekim 2026 talimatıyla hemen ardından çıkar, böylece güncelleme adımları ilk kez alpha.88'den güncellemede görülür; numarayı sürümü hazırlayan seçti. 88'den sonra sıra 89, şema 44, gerçek sistem kaydı yok; P0.1–P0.5 **kısmi** kalır ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.89.tr.md)).
  - *Yayımlama, 16 Ekim 2026 (UTC).* Sürümü hazırlayan kişi tarafından, aynı
    talimatla. #218 numaralı çekme isteği `main`'e
    `ac36fccf4e4238a8bc4624356a478ba8dab20b34` olarak squash ile birleştirildi
    (ağaç `29f08b6bef1ca6e19c4f02890f83cfeb3f678433`); `main` koşusu başarılı;
    değişken 88'den 89'a; `v0.1.0-alpha.89` etiketi; etiketin koşusu
    (38874797963) başarılı; sürüm 2026-10-16T08:57:23Z'de altı dosyayla
    yayımlandı. Bir indirmeden denetlendi (hazırlayan kişi, burada bir dosyada
    kayıtlı değil): arşivler bayt bayt aynı, 66.195.105 bayt, SHA-256
    `58c6911be7a1b640b0bafb595a8c2b54451d70d8238d51b1c726a76bb7f59526`;
    manifest sıra 89, imza doğrulanır; 237 üye; `get.sh` 89'u sabitler;
    politika 88'den sonra 89; `release.commit` ve `release.tree` etiketinkilerle
    eşit; arayüz paketi alpha.88'inkiyle bayt bayt aynı (doğrudan
    karşılaştırıldı). Portal paketi 132.763.175 bayt, SHA-256
    `bb36ebce7b52261988651d9df234ebe9c26b45ec605feacb5bda9f2da1649f1e`;
    hazırlayan kişi yayımladı (committed, yedek
    `httpdocs.before-v0.1.0-alpha.89.20261016T090510Z…`, doğrulama ok, 26
    istek); 09:05:19Z'de dışarıdan okundu (hepsi 89, HSTS var). **Kurulu
    paneller, sahibin bildirdiği (16 Ekim 2026, iki ekran görüntüsü, yaklaşık
    09:30Z):** sahip iki güncellemeyi de panelin kendi güncelleme ekranından
    başlattı. Frankfurt (alpha.87'den) ve Boston (çalıştırdığı sürümden;
    bildirilmedi, alpha.85 ya da sonrası) doğrudan alpha.89'a geçti; sıra tabanı
    buna izin verir. İkisinin Ayarlar, CelikPanel güncellemeleri sayfası geçerli
    sürüm v0.1.0-alpha.89 ve commit `ac36fccf4e42…` gösterir, kenar çubuğu
    build `ac36fccf4e42` der ve "v0.1.0-alpha.89 sürümüne güncellendi" kartı beş
    tamamlanmış adım sayar: yeniden yüklemeden sonra alpha.89 arayüzü sunucunun
    adım planını çizer. Yeniden başlama sırasındaki canlı adım görünümü
    **görülmedi** (her güncelleme önceki sürümün sayfasında çalıştı); ilk kez
    bir sonraki güncellemede, alpha.89'dan görülür. Frankfurt'un sayfası "Bu
    kanalda yeni güncelleme yok." metnini bir uyarı üçgeni simgesiyle gösterir:
    iyi bir durum uyarı simgesiyle çizilmiş; sonraki sürüm için D-033 maddesi,
    burada değiştirilmedi. Bildirilmeyen: lisans sayfası, Agent'ın sürümü,
    Frankfurt'un kurulum son adımı, Boston'un "Bu sunucunun kurulumunu
    genişletin" seçeneği, `postconf -n`. Yayımlanma kabul değildir; hiçbir P0 işi
    kapanmaz ya da ilerlemez; P0.1–P0.5 **kısmi** kalır. Ayrıntı
    [sürüm notlarının](docs/RELEASE-NOTES-v0.1.0-alpha.89.tr.md) "Yayımlama
    kaydı"nda.

- **v0.1.0-alpha.90 yayımlandı, 16 Ekim 2026; sahip iki kurulu sunucuyu da bu sürüme güncelledi, Frankfurt kendi kurtarması üzerinden.** Aday olarak yazıldı ve aynı gün değiştirildi. alpha.89'dan beri bir düzeltme (D-033): "Güncellemeyi kontrol et" bir şey bulmadığında Ayarlar, CelikPanel güncellemeleri sayfası, uyarı üçgenli "Bu kanal için yeni güncelleme yok." yerine normal yüzeyde onay işaretiyle "En son sürümü kullanıyorsunuz." der; aynı kartta bulunan bir güncelleme ve süren hazırlık okuması nötrdür, uyarı işareti yalnız okunamayan denetim, hazır olmayan sunucu, başlatılamayan güncelleme, daha önce başarısız olan deneme ve alpha uyarısında kalır. Sahibin 16 Ekim 2026 talimatıyla ("90'ı çıkar") çıkar; böylece adım adım güncelleme görünümü alpha.89'dan güncellemede canlı görülür; numarayı sürümü hazırlayan seçti. 89'dan sonra sıra 90, şema 44, geçiş yok, gerçek sistem kaydı yok; P0.1–P0.5 **kısmi** kalır ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.90.tr.md)).
  - *Yayımlama, 16 Ekim 2026 (UTC).* Sürümü hazırlayan kişi tarafından, sahibin
    15 Ekim 2026 talimatı uyarınca; kurulu panel güncellemeleri sahibindi. #220
    numaralı çekme isteği `main`'e `1743ac69edb0e5723dc60d992b53094dcc4b1431`
    olarak squash ile birleştirildi (ağaç
    `bbfa5305cc8c5b6bb4a34a2e640633582dc7534b`); `main` koşusu başarılı;
    değişken 89'dan 90'a; açıklamalı etiket `v0.1.0-alpha.90` (nesne
    `9c98483d71b4a747f522f87c476f22125868bca7`); etiket koşusu başarılı; sürüm
    2026-10-16T14:42:18Z'de altı dosyayla yayımlandı. Bir indirmeden denetlendi
    (hazırlayan kişi, burada bir dosyada kayıtlı değil): arşivler bayt bayt aynı,
    66.194.918 bayt, SHA-256
    `3719aba4f60b3eb3da0762b2d1c57302b628cdb6c958d72c2a5ac0430e2ff3e1`;
    manifest sıra 90 (`published_at` 2026-10-16T13:58:20Z), imza doğrulanır
    (anahtar `7eadeb0b…`); 237 üye; `get.sh` 90'ı sabitler; politika 90, önceki
    89; `release.commit` ve `release.tree` etiketinkilerle eşit; arayüz
    `app-HNXfBLHb.js` (248.218 bayt). Portal paketi 132.762.586 bayt, SHA-256
    `b2a31a43d2b1e497b7dc9da53f405d79fa70d7193cb86f518f5d367e74b3acef`, 54 üye,
    iki kez aynı derlendi, terfi aracı kabul etti, testler ok; hazırlayan kişi
    yayımladı (committed, yedek
    `httpdocs.before-v0.1.0-alpha.90.20261016T145144Z…`, doğrulama ok, 26
    istek); 14:51:50Z'de dışarıdan okundu (latest.txt, get.sh sabiti ve
    latest.json hep 90). **Kurulu paneller, sahibin bildirdiği (ekran
    görüntüleri, 16 Ekim 2026, alpha.89'dan güncelleme):** Boston temiz güncellendi
    (kart "v0.1.0-alpha.90 sürümüne güncellendi", build `1743ac69edb0`, beş adım,
    ardından "Güncellemeyi kontrol et"ten sonra yeşil "En son sürümü
    kullanıyorsunuz."). Frankfurt'un güncellemesi T+01:23'te kırmızı çarpı ve
    "reviewed updater failed: exit status 1: Certbot renewal scheduler state
    could not be restored" gösterdi, T+01:39'da aynı işlem için
    (`13193201ba7a3d832bb64cc6d972f8a5`) "Güncelleme doğrulandı"; tarayıcısı
    Ctrl+Shift+R'ye kadar alpha.89 arayüzünü korudu (kenar çubuğu alpha.89,
    "Geçerli sürüm" alpha.90), yeniden yüklemeden sonra güncelleme kurtarma kaydı
    üzerinden bittiği için "güncellendi" kartı yoktu. Boston'un kartı
    kopyalanınca yapı satırı kısa ve tam kimlik yapışık yapıştı. Frankfurt
    hatasının nedeni ve düzeltmesi: alpha.92 girdisi. Canlı adım görünümü görüldü
    diye bildirilmedi. Yayımlanma kabul değildir; hiçbir P0 işi kapanmaz ya da
    ilerlemez; P0.1–P0.5 **kısmi** kalır. Ayrıntı [sürüm
    notlarının](docs/RELEASE-NOTES-v0.1.0-alpha.90.tr.md) "Yayımlama
    kaydı"nda.
- **v0.1.0-alpha.91 16 Ekim 2026'da etiketlendi ve GitHub'da yayımlandı, bilerek indirme portalına konmadı; hiçbir kurulu sunucu onu çalıştırmadı.** Aday olarak yazıldı ve aynı gün değiştirildi. Sahibin 16 Ekim 2026 tarihli üç kararından ("önerin gibi olacak": ikinci sunucu tam bir web ve posta eşi olabilir; altyapı bölgesi birincide Alan adları'nın normal bir girdisidir, kurulumun oluşturduğu kayıtları kurulum korur ve sahibin kendi kayıtları korunur; ikinci sunucunun ana makine kayıtları var olan yetkili uzak DNS bağlantısı üzerinden birinciye otomatik gider, elle girmek de mümkün kalır) ve kullanıcıların kendi sunucularını yapılandırdığı sözünden (panel sunar; karar kullanıcınındır) sonra ikinci sunucu tam eş olarak, 2. bölüm. Boşluk 4: eşin posta sunucusu adı birincinin planında; boşluk 5: Alan adları'nda altyapı bölgesi, kayıt düzenleyicisi ve `managed_by`; boşluk 6: `POST /api/v1/dns/remote/receiver/host-record` ve ikincilin adım başına bir kez gönderdiği istek ile sonucunun kurulum sayfasında gösterilmesi. Numarayı sahibin 13 Ekim 2026 tarihli kalıcı talimatı uyarınca sürümü hazırlayan seçti; sekiz uygulama seçimi hazırlayanındır, onaylanacaktır. 90'dan sonra sıra 91, şema 44, geçiş yok, sahibin 16 Ekim 2026 talimatıyla gerçek sistem kaydı yok; kurulu hiçbir sunucuda ölçüm yok; P0.1–P0.5 **kısmi** kalır ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.91.tr.md)).
  - *Etiket, 16 Ekim 2026 (UTC).* Sürümü hazırlayan kişi tarafından, sahibin
    15 Ekim 2026 talimatı uyarınca. #221 numaralı çekme isteği `main`'e
    `356109b532b9d0d0df5dd31fc19e9932918a9648` olarak squash ile birleştirildi;
    `main` koşusu başarılı; değişken 90'dan 91'e; etiket `v0.1.0-alpha.91`;
    etiket koşusu başarılı; GitHub sürümü 2026-10-16T15:48:29Z'de altı dosyayla
    yayımlandı. **Hazırlayan kişinin kararıyla portala konmadı:** Frankfurt'un
    alpha.89'dan alpha.90'a güncellemesi alpha.91'de de bulunan bir güncelleyici
    kusurunu gösterdi; bu yüzden ikinci sunucu işi alpha.92 ile gelir. Onun için
    dosya denetimi ve portal paketi yapılmadı; canlı portal alpha.90'dan
    alpha.92'ye geçti ve sahibin güncellemeleri alpha.90'dan alpha.92'ye gitti.
    Yayımlanma kabul değildir; hiçbir P0 işi kapanmaz ya da ilerlemez;
    P0.1–P0.5 **kısmi** kalır. Ayrıntı [sürüm
    notlarının](docs/RELEASE-NOTES-v0.1.0-alpha.91.tr.md) "Yayımlama
    kaydı"nda.
- **v0.1.0-alpha.92 yayımlandı, 16 Ekim 2026; sahip iki kurulu sunucuyu da alpha.90'dan bu sürüme güncelledi, Frankfurt'ta hata ve kurtarma olmadan.** Aday olarak yazıldı ve aynı gün değiştirildi. Frankfurt'un 16 Ekim 2026 güncellemesi (alpha.89'dan alpha.90'a, işlem `13193201ba7a3d832bb64cc6d972f8a5`) son adımında durdu: `certbot.timer` yeniden açılınca Certbot'un telafi yenilemesi hemen başladı (`Persistent=true`) ve zamanlayıcıyı geri yükleme yenileme hizmetinin boşta olmasını istiyordu; sunucunun kendi kurtarması güncellemeyi 16 sn sonra tamamladı. Güncelleyici artık sahibin yenileme çalışmasını asla durdurmaz, başlatmaz, sıfırlamaz (D-022, D-025): yalnız zamanlayıcıları duraklatır, çalışan bir yenilemeyi salt-okur bekler (en çok 180 sn), başarısız son çalışmayı sahibin sonucu sayar ve hizmetleri yalnız yükleme ve etkinleştirmeden denetler; ileri yöndeki zamanlayıcı adımının kendi hata kodu var: `update_finishing_scheduler`; kurtarma işleme sahipken güncelleme sayfası ek bir `retrying` adımıyla sakin "Güncelleme tamamlanıyor" görünümünü korur ve güncellemeyi doğrulayan bir kurtarma sayfada ve güncelleme kartında "güncellendi" olarak görünür (D-024, D-033); yapı satırı göründüğü gibi kopyalanır. alpha.91 etiketlendi ama portala konmadı; bu yüzden alpha.92 onun ikinci sunucu işini de getirir. 91'den sonra sıra 92, şema 44, geçiş yok; bir yerel laboratuvar kaydı, set19 (Debian 13, QEMU, test lisanslı yapılar): güncellemenin kendi zamanlayıcı açılışı yenilemeyi başlattı ve güncelleme hatasız, kurtarmasız `update_verified` ile bitti; güncellemeden önce başarısız olmuş yenileme hizmeti sahibin durumu olarak kaldı ve güncelleme aynı biçimde bitti; sayfa sakin kaldı; P0.1–P0.5 **kısmi** kalır ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.92.tr.md)).
  - *Yayımlama, 16 Ekim 2026 (UTC).* Aynı talimatla sürümü hazırlayan kişi
    tarafından. #222 numaralı çekme isteği `main`'e
    `961f2cb2fcaeb48c08fc58828d15fe0b231e1e1a` olarak squash ile birleştirildi
    (ağaç `091d5fb23cb16cbd217c8c1191033185a7d50b81`); ilk CI koşusu "Verify
    offline release-recovery fixture contracts (no VM)" işinde başarısız oldu
    (koşum düzeneğinin yansıtılmış kod listelerinde
    `update_finishing_scheduler` yoktu), `5f662635f` ile düzeltildi, sonra 24
    işin 24'ü; `main` koşusu başarılı; değişken 91'den 92'ye; açıklamalı etiket
    `v0.1.0-alpha.92` (nesne `16a8a961aa9f06948902e4c972c4ce6603cc50fc`); etiket
    koşusu başarılı; sürüm 2026-10-16T18:51:22Z'de altı dosyayla yayımlandı. Bir
    indirmeden denetlendi (hazırlayan kişi, burada bir dosyada kayıtlı değil):
    arşivler bayt bayt aynı, 66.240.132 bayt, SHA-256
    `3e243da119a252988df80745d77f3e500b6856c60717fa4b2b8f94e1e54e4795`; manifest
    sıra 92 (`published_at` 2026-10-16T18:09:41Z), imza doğrulanır (aynı
    anahtar); 241 üye; `get.sh` 92'yi sabitler; politika 92, önceki 91;
    `release.commit` ve `release.tree` etiketinkilerle eşit; arşivin
    `deploy/panel-tls-snapshot.sh` dosyasında `_panel_tls_wait_service_idle` ve
    `_panel_tls_note_owner_failed_renewal`, `update.sh` dosyasında
    `update_finishing_scheduler` var; arayüz `app-DomwK8kh.js` (248.892 bayt).
    Portal paketi 132.855.924 bayt, SHA-256
    `809e4f501a020ee54a847c580406f8698d1eb0809aa287be27316f00dd72ffcd`, 54 üye,
    iki kez aynı derlendi, terfi aracı kabul etti, testler ok; hazırlayan kişi
    `-PreviousVersion v0.1.0-alpha.90` ile yayımladı (canlı portal alpha.91'i
    hiç sunmadı): committed, yedek
    `httpdocs.before-v0.1.0-alpha.92.20261016T185901Z…`, doğrulama ok, 26 istek;
    18:59:09Z'de dışarıdan okundu (hepsi 92). **Kurulu paneller, sahibin
    bildirdiği (iki ekran görüntüsü, yaklaşık 19:10Z, alpha.90'dan
    güncelleme):** ikisi de geçerli sürüm v0.1.0-alpha.92'yi, commit
    `961f2cb2fcae…`'yi, kenar çubuğunda build `961f2cb2fcae`'yi ve beş
    tamamlanmış adımlı "v0.1.0-alpha.92 sürümüne güncellendi" kartını gösterir,
    Frankfurt da: bu kez hata yok, kurtarma yok (her birinde bir güncelleme;
    Certbot düzeltmesinin kabulü değil). Güncelleme sırasında sayfanın gösterdiği
    (alpha.90'ın sayfasının çizdiği canlı adım görünümü) bildirilmedi.
    Bildirilmeyen: Frankfurt'un Alan adları'ndaki "Altyapı bölgesi" satırı,
    Boston'un eş sunucu kaydıyla posta genişletmesi, lisans sayfası, Agent'ın
    sürümü, `postconf -n`. Yayımlanma kabul değildir; hiçbir P0 işi kapanmaz ya
    da ilerlemez; P0.1–P0.5 **kısmi** kalır. Ayrıntı [sürüm
    notlarının](docs/RELEASE-NOTES-v0.1.0-alpha.92.tr.md) "Yayımlama
    kaydı"nda.
- **v0.1.0-alpha.93 yayımlandı, 16 Ekim 2026; bu yazılırken kurulu sunucular ona güncellenmemişti.** Aday olarak yazıldı ve aynı gün değiştirildi. Sahibin alpha.92 çalıştıran iki kurulu sunucudan aldığı ekran görüntülerinden (16 Ekim 2026) altı küçük düzeltme; her birine sahip aynı gün karar verdi (D-024, D-032, D-033): Temel Posta, onun bütün bileşenlerini içeren doğrulanmış daha büyük bir profil (Webmail, Spam Korumalı Posta) aynı taramada aynı uzlaştırmayı kanıtlıyorsa doğrulanmış sayılır; böylece Frankfurt'ta Temel Posta artık Onar istemez (yalnız bileşen durumu yine kanıt değildir; süren ya da başarısız kendi denemesi durumunu korur); "Web postayı onar" Yönet gibi çizilir ve yalnız sunucu bir webmail sorunu bildirdiğinde sarıdır; Pano "Posta bu sunucuda kurulu ve doğrulanmış." der; yalnız web sunucusu parçaları olan posta profili "Kısmen kurulu" değil "Kurulu değil"dir (Boston); Son etkinlik kurulumun hazırladığı posta profilini adıyla anar; sayılar doğru söylenir ("1 öğe"; İngilizcede "1 item"). Numarayı, sahibin 13 Ekim 2026 tarihli kalıcı talimatıyla sürümü hazırlayan seçti. 92'den sonra sıra 93, şema 44, geçiş yok, sahibin 16 Ekim 2026 talimatıyla gerçek sistem kaydı yok; kurulu bir sunucuda hiçbir şey ölçülmedi; P0.1–P0.5 **kısmi** kalır ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.93.tr.md)).
  - *Yayım, 16 Ekim 2026 (UTC).* Sürümü hazırlayan kişi tarafından, sahibin kalıcı
    talimatı uyarınca; kurulu panel güncellemeleri sahibindir. #224 numaralı
    çekme isteği `main`'e `0897ee9238bdfee295149adfe8b16968dd6fe0de` olarak
    birleştirildi. Sürüm zincirinin ilk koşusu yanlış commit'i etiketledi
    (çekme isteğinde çakışma olduğu için birleştirme reddedildi, betik yine de
    devam etti); CI'ın politika koruması onu reddetti ("tag does not match policy
    version"), hiçbir sürüm oluşmadı, etiket silindi ve zincir betiği artık
    çekme isteği birleştirilmemişse, `main` onun birleştirme commit'ine eşit
    değilse ya da `main`'in politika sürümü etiketle aynı değilse durur. İkinci
    koşu `v0.1.0-alpha.93` açıklamalı etiketini (nesne
    `c64b60021c3fc6b6bb506e99bdaf6b1354f531cf`, ağaç
    `7b18e5252045eef74264a946d41efcbbc927b545`) ve 2026-10-16T22:04:09Z'de altı
    dosyayla yayımlanan bir ön sürümü üretti. `CelikPanel-S2-Debian` WSL
    konuğunda bir indirmeden denetlendi (hazırlayan kişi, burada bir dosyada
    kayıtlı değil): arşivler bayt bayt aynı, 66.240.206 bayt, SHA-256
    `887fbe30a29c6fa364bfafc44ec676414c32e41758417738ff4cecc287f9fc39`; manifest
    sıra 93 (`published_at` 2026-10-16T21:21:23Z), imzası `openssl pkeyutl
    -verify -rawin -pubin` ile doğrulanır (anahtar `7eadeb0b…`); iki içerik
    koruması 0; Go go1.26.5, CGO kapalı, trimpath; `get.sh` 93'ü sabitler;
    politika 92'den sonra 93 (`961f2cb2…`); arayüz `app-BskYbaLr.js` (248.904
    bayt). Portal paketi 132.853.434 bayt, SHA-256
    `b27504acc26d7c291d7e0ec3ebfb051ac04996b27af65e78e99c3a0ea934f83c`, 54 girdi,
    iki kez aynı derlendi; sözleşme testi 0, genel doğrulayıcı 17 test, terfi 14
    test; hazırlayan kişi önceki v0.1.0-alpha.92 ile yayımladı: committed, yedek
    `httpdocs.before-v0.1.0-alpha.93.20261016T221039Z…`, doğrulama 26 istekten
    26'sı, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; yayımdan sonra dışarıdan
    okundu (`latest.txt` v0.1.0-alpha.93, `latest.json` sıra 93). **Kurulu
    paneller:** Boston ve Frankfurt bu yazılırken alpha.92'deydi; sahip henüz
    ikisini de güncellememişti, bu yüzden kurulu bir sunucudan hiçbir şey
    kaydedilmedi. Yayımlanma kabul değildir; hiçbir P0 işi kapanmaz ya da
    ilerlemez; P0.1–P0.5 **kısmi** kalır. Ayrıntı için [sürüm
    notları](docs/RELEASE-NOTES-v0.1.0-alpha.93.tr.md), "Yayım kaydı".
- **v0.1.0-alpha.94 yayımlandı, 17 Ekim 2026; bu yazılırken kurulu sunucular ona güncellenmemişti.** Aday olarak yazıldı ve aynı gün değiştirildi. Hazır paketler (sahibin 17 Ekim 2026 kararı, D-034): katalogdaki bileşenlerin üzerinde kısayollar, mağaza ürünü değil. Bileşenler'in en üstündeki üç posta paketi kartı yerini her kategorinin başındaki tek bir "Hazır paketler" satırına bırakır (posta mevcut posta profilleri üzerinden; eklenti olarak phpPgAdmin ve phpMyAdmin'li bir PostgreSQL paketi ve bir MariaDB paketi; Nginx + PHP-FPM); Panel bunları aynı taramadan ve posta profillerinden türetir; bir veritabanı ya da web paketi eksik bileşenlerini olağan bileşen kurulumuyla birer birer kurar, ilk hatada o bileşenin yönlendirmesiyle durur ve yalnız sahibin Devam et'i ile sürer. Panonun Posta paketleri kartı yerini tek bir sakin Hazır paketler kartına bırakır. 16 Ekim 2026 tasarım incelemesinin Bileşenler renk düzeltmeleri mevcut DESIGN.md kuralları olarak uygulanır (dinlenirken nötr satır simgeleri, kırmızı durmuş hizmetli dört durum noktası tonu, çerçeveli satır Kur düğmesi, tek satırlık sağlıklı güvenlik duvarı, tek haritadan çizgi simgeleri, sabit sütunlar, telefonda 44 piksellik satır eylemleri). Numarayı, sahibin 13 Ekim 2026 tarihli kalıcı talimatıyla sürümü hazırlayan seçti. 93'ten sonra sıra 94, şema 44, geçiş yok, yeni Agent iş türü yok, sahibin 16 Ekim 2026 talimatıyla gerçek sistem kaydı yok; kurulu bir sunucuda hiçbir şey ölçülmedi; P0.1–P0.5 **kısmi** kalır ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.94.tr.md)).
  - *Yayım, 17 Ekim 2026 (UTC).* Sürümü hazırlayan kişi tarafından, sahibin kalıcı
    talimatı uyarınca; kurulu panel güncellemeleri sahibindir. #226 numaralı
    çekme isteği `main`'e `d506a05e8c003dffee8de2e1268402865520bd6b` olarak
    birleştirildi. Sürüm sırası değişkeni etiket yapılmadan önce 93'ten 94'e
    geçirildi; `main` koşusu ve etiket koşusu başarılı oldu ve sürüm zinciri
    temiz çalıştı (olay yok). `v0.1.0-alpha.94` açıklamalı etiketi (nesne
    `d17aa39f13568a6254eeb5f1ab271eccff5eb5be`, ağaç
    `7c1fd69a4dd1c43953037a344f7850dc150922b6`) sürüm commit'ini gösterir; ön
    sürüm 2026-10-17T00:30:13Z'de altı dosyayla yayımlandı.
    `CelikPanel-S2-Debian` WSL konuğunda 17 Ekim 2026'da bir indirmeden
    denetlendi (hazırlayan kişi, burada bir dosyada kayıtlı değil): arşivler bayt
    bayt aynı, 66.259.323 bayt, SHA-256
    `bec3c015317fecc226d0a282ecf7e30547e305a621e7fa70943947c6ef0a6788`; manifest
    sıra 94 (`published_at` 2026-10-16T23:46:25Z), imzası `openssl pkeyutl
    -verify -rawin -pubin` ile doğrulanır (anahtar `7eadeb0b…`); iki içerik
    koruması 0; Go go1.26.5, CGO kapalı, trimpath; `get.sh` 94'ü sabitler;
    politika 93'ten sonra 94 (`0897ee92…`); arayüz `app-C9mMpV6A.js` (249.028
    bayt). Portal paketi 132.891.376 bayt, SHA-256
    `b493b72b09e49301fdce059a52ad2d0b92f892dd0e82c1ce1f1550c4b6dcf215`, 54 girdi,
    iki kez aynı derlendi; sözleşme testi 0, genel doğrulayıcı 17 test, terfi 14
    test; hazırlayan kişi yaklaşık 00:48Z'de önceki v0.1.0-alpha.93 ile
    yayımladı: committed, yedek
    `httpdocs.before-v0.1.0-alpha.94.20261017T004816Z…`, doğrulama 26 istekten
    26'sı, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; yayımdan sonra dışarıdan
    okundu (`latest.txt` v0.1.0-alpha.94, `latest.json` sıra 94). **Kurulu
    paneller:** Boston ve Frankfurt bu yazılırken alpha.92'deydi; sahip henüz
    ikisini de güncellememişti ve alpha.93'e güncellediğini de bildirmemişti; bu
    yüzden alpha.93 ya da alpha.94 için kurulu bir sunucudan hiçbir şey
    kaydedilmedi. İncelemede bulunan üç küçük iş sonraki bir sürüme açık
    bırakıldı (sürüm notları, "Yapılmayanlar"). Yayımlanma kabul değildir;
    hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 **kısmi** kalır. Ayrıntı için
    [sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.94.tr.md), "Yayım kaydı".
- **v0.1.0-alpha.95 yayımlandı, 17 Ekim 2026; hiçbir kurulu sunucu ona güncellenmedi.** Aday olarak yazıldı ve aynı gün değiştirildi. `fix/alpha95-bundle-consistency` dalında, `main`'in alpha.94 sürüm işlemesinden (`d506a05e8c003dffee8de2e1268402865520bd6b`) yazıldı. Sahip, Boston ve Frankfurt'ta (alpha.94) Bileşenler ve Pano'ya baktı ve "ok. sorunları tekrar değerlendir ve düzelt" dedi (sahibin 17 Ekim 2026 kararı, D-034 değişikliği). Her Bileşenler kategorisi artık her sunucuda aynı hazır paketleri aynı sırayla, her çipte durumuyla gösterir; bu, alpha.94'ün "kurulu satır ve en çok bir öneri daha" kuralını (sürümü hazırlayanın hatası) geri çeker; o kural Boston'da MariaDB paketini, Frankfurt'ta Temel Posta'yı gizliyor ve Pano sayısını listeden farklı yapıyordu. Kart ve çipler için tek sayma kuralı (eklentiler dahil, engelli hariç, "içinde" kurulu sayılır). Kurulu çipler Onar (posta) ya da Doğrula (bileşenler) penceresi açar. alpha.94'ün üç inceleme maddesi kapandı (adım kapısının doğrulanmamış bayrağı, bir bileşen işlemi sürerken tutulan Doğrula, istek kabul edilene kadar "X kurulmadan önce sunucu denetleniyor…"). Satır eylemleri tek çerçeveli simge düğmesini ve dur işaretli Durdur simgesini paylaşır; çizgilerden oluşan masaüstü sürüm sütunu gitti, çünkü Panel sürümleri yalnız PHP-FPM ve Node.js için okur (yeni Agent RPC'si yok; **açık iş: her bileşen için kurulu paket sürümünü okumak**); Roundcube kalıntıları soluk bir not ve Agent'ın yollarını sıralayan bir "Kalıntıları temizle…" onayı alır; bu, satırda yalnız Panel'in kendi denetim kaydı yarım kalmış bir Roundcube kurulumu ya da kaldırması gösterdiğinde sunulur (Panel diski hâlâ göremez), Roundcube'un kendi sayfasında ise her zaman; kenar çubuğu sayıları sade sayılardır; Pano'nun Alan adları kutusu ve kenar çubuğundaki Alan adları rozeti, alan adları artı Alan adları sayfasının listelediği altyapı DNS bölgelerini tek bir yardımcıyla sayar, böylece kutu, rozet ve sayfa uyuşur. Adayın bağımsız incelemesi on sorun buldu, adayda düzeltildi (D-034 değişikliği): yalnız Panel kaydıyla kalıntılar, paketi betimleyen kurulu paket penceresi, çiplerin altında dürüst satırlar, "içinde" yalnız kendisi doğrulanmış ve başarısız ya da süren denemesi olmayan paket için, tek Alan adları sayısı, doğrulanmamış ve denemesi olan paket başına tek Pano satırı, nedenini gösteren sessiz düğme olarak engelli çipler, meşgul ana makine kilidi ya da paket yöneticisinde kullanılabilir Doğrula, EN ifadesi "2/3 · installing PHP-FPM" ve "n of m installed", ve "Kur" diyen posta çipi için kurulum biçimi. O ağaçtaki kanıt: web `npm test` 1599 geçti, `npm run build` başarılı; Go `./cmd/panel/` ve `./internal/...` 7124 geçti, 0 başarısız, 44 atlandı; tarayıcı 20. grubu inceleme düzeltmelerinden sonra yeniden çalıştırılmadı. 94'ten sonra sıra 95, şema 44, geçiş yok, Agent değişikliği yok, yeni Agent iş türü yok, güncelleyici değişmedi; bu yüzden gerçek sistem kaydı yok; kurulu bir sunucuda hiçbir şey ölçülmedi; P0.1–P0.5 **kısmi** kalır ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.95.tr.md)).
  - *Yayım, 17 Ekim 2026 (UTC).* Sürümü hazırlayan kişi tarafından, sahibin kalıcı
    talimatı uyarınca; kurulu panel güncellemeleri sahibindir. #228 numaralı
    çekme isteği `main`'e `5f3cb1a2fa336c529740a20e9a543b8ac086dc8d` olarak
    birleştirildi. Sürüm sırası değişkeni etiket yapılmadan önce 94'ten 95'e
    geçirildi; `main` koşusu ve etiket koşusu başarılı oldu ve sürüm zinciri
    temiz çalıştı (olay yok). Sürümden önce iki bağımsız inceleme yapıldı:
    birincisi on sorun buldu (hepsi düzeltildi), ikincisi sürümü yayıma hazır
    buldu; sürümü hazırlayan kişi ayrıca yeni Roundcube kaydı okumasını denetim
    kaydının en yeni 20.000 girdisiyle sınırladı. `v0.1.0-alpha.95` açıklamalı
    etiketi (nesne `44764f09aa74546bb5b5704fabde8bf1930fc803`, ağaç
    `0e9d3c486cae7250c4d4c4d525d50fd37c56920a`) sürüm commit'ini gösterir; ön
    sürüm 2026-10-17T11:01:22Z'de altı dosyayla yayımlandı.
    `CelikPanel-S2-Debian` WSL konuğunda 17 Ekim 2026'da bir indirmeden
    denetlendi (hazırlayan kişi, burada bir dosyada kayıtlı değil): arşivler bayt
    bayt aynı, 66.259.462 bayt, SHA-256
    `9d9116f3199f453c508a605403cf4e6c63c099145dbef0b98cc402abc0852ef5`; manifest
    sıra 95 (`published_at` 2026-10-17T10:22:04Z), imzası `openssl pkeyutl
    -verify -rawin -pubin` ile doğrulanır (anahtar `7eadeb0b…`); iki içerik
    koruması 0; Go go1.26.5, CGO kapalı, trimpath; `get.sh` 95'i sabitler;
    politika 94'ten sonra 95 (`d506a05e…`); arayüz `app-DU840jYm.js` (250.651
    bayt). Portal paketi 132.890.919 bayt, SHA-256
    `4f11dc01376626e6db9160f4716b65fa044b4084bd9b24991bced6b5a9985ca1`, 54 girdi,
    iki kez aynı derlendi; sözleşme testi 0, genel doğrulayıcı 17 test, terfi 14
    test; hazırlayan kişi yaklaşık 11:09Z'de önceki v0.1.0-alpha.94 ile
    yayımladı: committed, yedek
    `httpdocs.before-v0.1.0-alpha.95.20261017T110941Z…`, doğrulama 26 istekten
    26'sı, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; yayımdan sonra dışarıdan
    okundu (`latest.txt` v0.1.0-alpha.95, `latest.json` sıra 95). **Kurulu
    paneller:** sahip 17 Ekim 2026'da Boston ve Frankfurt'u alpha.94'e panelin
    kendi güncelleme ekranından güncelledi ve Pano ile Bileşenler ekran
    görüntülerini gönderdi (ikisi de yapı `d506a05e8c00`); alpha.95'in
    düzelttiği şey bu ekran görüntüleridir. Boston'un Bileşenler sayfasının bir
    ekran görüntüsü, başlıkları tekrarlanan, birleştirilmiş tam sayfa bir
    yakalamaydı; normal ekran görüntülerinde sayfa sağlamdı, bu yüzden kusur
    olarak kaydedilmedi. Kurulu bir sunucuda alpha.95'ten hiçbir şey kaydedilmedi.
    Küçük işler sonraki bir sürüme açık bırakıldı (sürüm notları,
    "Yapılmayanlar"). Yayımlanma kabul değildir; hiçbir P0 işi kapanmaz ya da
    ilerlemez; P0.1–P0.5 **kısmi** kalır. Ayrıntı için [sürüm
    notları](docs/RELEASE-NOTES-v0.1.0-alpha.95.tr.md), "Yayım kaydı".
- **v0.1.0-alpha.96 yayımlandı, 17 Ekim 2026; hiçbir kurulu sunucu ona güncellenmedi.** Aday olarak yazıldı ve aynı gün değiştirildi. 17 Ekim 2026'da `feat/alpha96-update-notice` dalında, alpha.95'in yayım kaydından sonraki `main`'den yazıldı (alpha.95 sürüm işlemesi `5f3cb1a2fa336c529740a20e9a543b8ac086dc8d`). Sahip alpha.95'e güncellerken kendi sözleriyle şunu istedi: "belirli periodlarda güncellemeleri kontrol etmeli ve güncelleme var diye uyarmalı. güncelleme konusunda yardımcı olmalı." (düzenli aralıklarla güncellemeleri denetlemeli ve güncelleme var diye uyarmalı; güncellemede yardımcı olmalı; D-035). Panel artık kendiliğinden bakar: başladıktan yaklaşık 2 dakika sonra ve ardından her 12 saatte bir salt-okur sürüm denetimi; 40 saniyeyle sınırlı; başarısızlıktan sonra 1 saat, 3 saat ve sonra yine 12 saatlik dönem; son bir saat içinde bir güncelleme başlatma kabul edildiyse, sunucu süren bir değişiklik bildiriyorsa, sunucu kurulumu sunucuyu değiştiriyorsa ya da Agent yanıt vermiyorsa atlanır (başarısızlık sayılmaz, yalnız bellekte tutulur); sonuç Panel'in ayarlar tablosunda saklanır (şema değişikliği yok), ama bir güncelleme kabul edilmiş ya da sürüyorken asla (bir sonraki boşta geçişe kadar bellekte tutulur) ve yalnız yöneticilere gösterilir: kenar çubuğunda küçük bir bağlantı, Pano'nun en üstünde "Sonra hatırlat" (o tarayıcıda 24 saat) olan tek sessiz bir satır ve Ayarlar gezinmesinde bir nokta; asla alarm rengiyle değil ve başarısız bir denetim için güncelleme kartının dışında asla. Sahip zamanlamayı Ayarlar → CelikPanel güncellemeleri içinde kapatabilir (varsayılan açık). Güncelleme kartı kayıtlı sonucu bilerek açılır; tek durum satırı, önceki bir deneme için en çok tek bir bildirim, sade bir "Güncellemeden önce" listesi ve tek dolu "… sürümüne güncelle" düğmesi vardır; sahibin Frankfurt ekran görüntüsünde görülen yinelenen satırlar ve ikinci sarı kutu gitti. Hiçbir şey kendiliğinden güncellenmez: güncellemeyi yalnız bir yönetici panelin kendi güncelleme ekranından başlatır. API: okuma `GET /api/v1/panel/update/discovery` (ayrı bir yol, çünkü `/update/status` zaten tek bir güncelleme isteğinin durumunu yanıtlıyor); anahtar için `PUT`. Sözü olmayan iki kurtarma aracı adımının (`mode`, `owner`) artık İngilizce ve Türkçe metni var, ve genel bir neden altında sunucunun ilk tanı satırını gösterir. Sahibin, Frankfurt'un alpha.95 güncellemesinin salt-okur denetiminde durduğu gözlemi, bilinenlerle kaydedildi (sunucu alpha.94'te kaldı; gösterilen neden genel olandı; neden **bilinmiyor** ve tahmin edilmedi; Ayrıntılar metni sahipten bekleniyor). alpha.95'in dört açık işi kapandı (sunucu herhangi bir nedenle hazır değilken Doğrula tutulur; Roundcube temizleme kaydı, Panel'in denetim girdisi ile posta profilinin son denemesinden yenisini alır; onay penceresi açıldıktan sonra `?cleanup=roundcube` adresten kaldırılır; telefonlarda pencere alt düğmeleri en az 44 px), ve tarayıcı 21. grubu, alpha.95'in incelemesinden sonra yeniden çalıştırılmayan 20. grubun yerini alır (sonuç sürüm notlarında). 95'ten sonra sıra 96, şema 44, geçiş yok, Agent değişikliği yok, yeni Agent iş türü yok, güncelleyicinin değiştirme yolu değişmedi, bu yüzden gerçek sistem kaydı yok (sahibin 16 Ekim 2026 talimatı). Kurulu bir sunucuda hiçbir şey ölçülmedi; zamanlanmış denetim gerçek bir Agent'a ya da gerçek sürüm sunucusuna karşı çalışmadı; **açık işler: her bileşen için kurulu paket sürümlerini okumak; Frankfurt'un alpha.95 salt-okur denetim durmasının nedeni**. P0.1–P0.5 **kısmi** kalır; hiçbir P0 işi kapanmaz ya da ilerlemez ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.96.tr.md)).
  - *Yayım, 17 Ekim 2026 (UTC).* Sürümü hazırlayan kişi tarafından, sahibin kalıcı
    talimatı uyarınca; kurulu panel güncellemeleri sahibindir. #230 numaralı
    çekme isteği `main`'e `08faa91e5a8c6622072b40f0f87c9c388035c9a3` olarak
    birleştirildi. Sürüm sırası değişkeni etiket yapılmadan önce 95'ten 96'ya
    geçirildi; `main` koşusu ve etiket koşusu başarılı oldu. Sürümden önce iki
    bağımsız inceleme yapıldı: birincisi 12 sorun buldu (aralarında, zamanlanmış
    denetimin bir güncellemenin salt-okur denetimi sırasında panel veritabanına
    yazması; düzeltildi), ikincisi sürümü yayıma hazır buldu ve önerdiği iki
    temizlik yapıldı. Sürüm zincirinde, hiçbiri bir sürümü etkilemeyen iki olay
    oldu: ilk CI koşusu iki sürüm-kurtarma deneme düzeneği testinde başarısız oldu
    (düzenek güncelleme kartının Türkçe metnini ve sonuç mantığını yansıtır; yeni
    "denetle" ifadesi ve değişen bir ifade orada yansıtılmamıştı; dalda
    düzeltildi); ardından bir yardımcının deneme düzeneği çalışması, ortak
    deponun git yapılandırmasında başıboş bir çalışma-ağacı ayarı bıraktı; bu,
    sürümü hazırlayanın makinesinde git'i kullanılmaz kıldı ve zinciri zaman
    aşımına uğrattı (o tek satır kaldırıldı ve zincir yeniden çalıştırıldı).
    `v0.1.0-alpha.96` açıklamalı etiketi (nesne
    `61eb922045079c0828e4872ad90d1b76d39007c2`, ağaç
    `aa73450d100c10e2a8fccdc45862e8da0deb5a9e`) sürüm commit'ini gösterir; ön
    sürüm 2026-10-17T18:03:34Z'de altı dosyayla yayımlandı.
    `CelikPanel-S2-Debian` WSL konuğunda 17 Ekim 2026'da bir indirmeden
    denetlendi (hazırlayan kişi, burada bir dosyada kayıtlı değil): arşivler bayt
    bayt aynı, 66.291.958 bayt, SHA-256
    `eeb14706f7dc57f1824ff2f22f3794d0e65adbb7d456000e978f6b3ebc5fac02`; manifest
    sıra 96 (`published_at` 2026-10-17T17:22:53Z), imzası `openssl pkeyutl
    -verify -rawin -pubin` ile doğrulanır (anahtar `7eadeb0b…`); iki içerik
    koruması 0; Go go1.26.5, CGO kapalı, trimpath; `get.sh` 96'yı sabitler;
    politika 95'ten sonra 96 (`5f3cb1a2…`); arayüz `app-BNx0yp-r.js` (256.533
    bayt). Portal paketi 132.959.242 bayt, SHA-256
    `890ef8f1c90b960b9935b5207ef4d5ec624d368b800b525e372fc1b80868b730`, 54 girdi,
    iki kez aynı derlendi; sözleşme testi 0, genel doğrulayıcı 17 test, terfi 14
    test; hazırlayan kişi yaklaşık 18:10Z'de önceki v0.1.0-alpha.95 ile
    yayımladı: committed, yedek
    `httpdocs.before-v0.1.0-alpha.96.20261017T181008Z…`, doğrulama 26 istekten
    26'sı, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; yayımdan sonra dışarıdan
    okundu (`latest.txt` v0.1.0-alpha.96, `latest.json` sıra 96). **Kurulu
    paneller:** sahip 17 Ekim 2026'da Boston ve Frankfurt'un alpha.95'e
    güncellemesini panelin kendi güncelleme ekranından başlattı. Frankfurt'un
    güncellemesi bir şeyi değiştirmeden önce salt-okur denetimde durdu (salt-okur
    bir denetim mevcut kurulumu doğrulayamadı); sunucu alpha.94'te kaldı ve
    sahipten Ayrıntılar metni istendi; bu yazılırken gelmemişti, neden
    **bilinmiyor**. Boston'un sonucu bildirilmemişti. Sahip düzenli güncelleme
    denetimi, bir güncelleme bildirimi ve güncellemede yardım istedi; alpha.96 bu
    işi yapar. Kurulu bir sunucuda alpha.96'dan hiçbir şey kaydedilmedi ve
    alpha.96, hâlâ alpha.95'te olan bir panele kendini duyuramaz (zamanlanmış
    denetim yalnız alpha.96'dan itibaren vardır). Yayımdan sonra açık:
    Frankfurt'un durmasının nedeni; Türkçe ekran katalogları neredeyse dolu ve
    daha fazla metin eklenmeden bölünmelidir; sunucu meşgulken bellekte tutulan
    elle denetim sonucu yeniden başlatmada kaybolur; kurulu bir sunucuda ya da
    gerçek sürüm sunucusuna karşı hiçbir şey ölçülmedi; tarayıcı 21. grubu son
    inceleme düzeltmelerinden sonra yeniden çalıştırılmadı; her bileşen için
    kurulu paket sürümlerinin okunması. Yayımlanma kabul değildir; hiçbir P0 işi
    kapanmaz ya da ilerlemez; P0.1–P0.5 **kısmi** kalır. Ayrıntı için [sürüm
    notları](docs/RELEASE-NOTES-v0.1.0-alpha.96.tr.md), "Yayım kaydı".
- **v0.1.0-alpha.97 yayımlandı, 21 Ekim 2026; sürümleri henüz bir kurulu sunucuda görülmedi.** Aday olarak yazıldı ve aynı gün değiştirildi. alpha.96'nın yayım kaydından sonra `main` üzerinden `feat/alpha97-component-versions` dalında yazıldı (alpha.96 sürüm kaydı `08faa91e5a8c6622072b40f0f87c9c388035c9a3`). Dört şey. (1) **Her bileşen için kurulu paket sürümleri** (D-036; D-034 değişikliğinin açık işi): yeni bir salt-okur Agent yeteneği, `Agent.InstalledPackageVersionsV1`, bileşen taraması başına bir kez sistem paket veritabanına sorar (Debian/Ubuntu'da `dpkg-query -W`, Arch'ta `pacman -Q`; sabit argv, 10 saniyelik zaman aşımı, çıktı sınırı, ağ yok, kilit alınmaz) ve bir paket işlemi sürerken asla çalışmaz (önce süreç ve kilit tablolarını okur ve meşgul yanıtı verir; Panel o zaman önceki sürümleri, korunmuş olarak işaretleyerek tutar). Panel onu bir okuma olarak kabul eder, mevcut tarama önbelleğiyle birlikte eklemeli bir alan olarak saklar (eski satırlar bilinmeyen olarak okunur; şema değişikliği yok) ve Bileşenler satırlarında yukarı akış kısa biçimini (yalnız en az bir sürüm biliniyorsa masaüstü sütunu; telefonda açıklamanın altında), her bileşen sayfasının başlığında kaynağıyla tam sürümü gösterir; paketleri farklı olanlar "birden çok sürüm" der; bilinmeyen bir şey söylemez. (2) **Ekran kataloğu bölündü**: her dilde dokuz parça (setup, sites, siteConfig, dnsCertificates, components, mailDatabases, security, dashboard, settings), her birinin en az %25 pay bırakılarak belirlenmiş kendi paket bütçesi var; anahtarlar, `t()` ve TypeScript eşlik tipleri değişmedi ve bir çalışma zamanı testi her parçanın her anahtarını iki dilde okur. (3) **Frankfurt'un alpha.95 güncellemesinin neden durduğu, doğrulandı:** sahibin salt-okur komutları saklanan `code=package_manager_busy state=unchanged` satırını döndürdü (Debian'ın otomatik paket güncellemeleri çalışıyordu, 2026-10-17T12:25:23Z); hiçbir şey değiştirilmedi. Sayfa, nedenin ona nasıl ulaştığındaki dört sebeple yalnız genel nedeni söyledi (OPERATION-GUIDANCE, "Frankfurt'taki alpha.95 duruşu neden gerekçesiz göründü"); aday durdurma penceresinde ve güncelleme kartının bildiriminde (hazır olma yeniden okuması paket yöneticisinin ne zaman boşaldığını söyler) meşgul bir paket yöneticisini sakin bir dille adlandırır, bir salt-okur denetim durmasıyla sınırlı, temizlenmiş bir tanı satırı tutar, `compatibility` adımına sözler verir ve bir adımın sözleri yüklenirken genel nedeni asla göstermez. (4) Tarayıcı 19. ve 20. grupları sürümleri yalnız yeni alanların bildireceği biçimde bildirir (örnek Debian 13 ve Ubuntu 24.04 metinleri) ve 22. grup sürümleri çizer. Bir Agent değişikliği (salt-okur yetenek, RPC politikası), ama güncelleyicinin değiştirme yolu değişmedi, bu yüzden gerçek sistem kaydı yok (sahibin 16 Ekim 2026 talimatı). Bağımsız bir incelemeden sonra aynı gün düzeltildi: dpkg'nin her kurulu durumu sayılır, sorgu çıktı tavanında öldürülür ve sabit bir ortamla çalışır, kilit tablosu okuması sınırlıdır, bayat bir pacman kilidi artık sonsuza dek meşgul demek değildir, bir günden uzun korunan okuma kısa bir satır ekler, sayfanın taraması sürümleri değişiklik kirası dışında okur ve bir durma nedeni sözlerini en çok 10 saniye bekler (yeni nedenler artık ekran metnidir). Sıra 96'dan sonra 97, şema 44, geçiş yok. Kurulu bir sunucuda hiçbir şey ölçülmedi. P0.1–P0.5 **kısmi** kalır; hiçbir P0 işi kapanmaz ya da ilerlemez ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.97.tr.md)).
  - *Yayım, 21 Ekim 2026 (UTC).* Sürümü hazırlayan kişi tarafından, sahibin
    kalıcı talimatı uyarınca; kurulu panel güncellemeleri sahibindir. #232
    numaralı çekme isteği `main`'e `0c1a8917ef3f8141702fa41ae085f64d62a713f0`
    olarak birleştirildi. Sürüm sırası değişkeni etiket yapılmadan önce 96'dan
    97'ye geçirildi; `main` koşusu ve etiket koşusu başarılı oldu ve sürüm
    zinciri sorunsuz çalıştı. Sürümden önce üç bağımsız inceleme turu yapıldı;
    bulguları düzeltildi (tutulan dpkg durumları, çıktı sınırının etiketi ve
    gerçek süreç testleri, sonsuza dek bekleyebilen bir neden satırı,
    temizleyicinin yol işlemesindeki boşluklar ve alpha.97'den alpha.96'ya
    Mağaza çözücüsü notu). `v0.1.0-alpha.97` açıklamalı etiketi (nesne
    `e5c64bcc3569513050ebfc89c01185a69cabbfb0`, ağaç
    `67db021959466f61a2defc232194d897c1eb9cb7`) sürüm commit'ini gösterir; ön
    sürüm 2026-10-21T20:24:20Z'de altı dosyayla yayımlandı.
    `CelikPanel-S2-Debian` WSL konuğunda 21 Ekim 2026'da bir indirmeden
    denetlendi (hazırlayan kişi, burada bir dosyada kayıtlı değil): arşivler
    bayt bayt aynı, 66.312.385 bayt, SHA-256
    `3784fa392b016a9fbd18ffc372f7017c8c2aab5d3643bf319c25e53514800aa3`; manifest
    sıra 97 (`published_at` 2026-10-21T19:40:33Z), imzası `openssl pkeyutl
    -verify -rawin -pubin` ile doğrulanır (anahtar `7eadeb0b…`); iki içerik
    koruması 0; Go go1.26.5, CGO kapalı, trimpath; 257 üye; `get.sh` 97'yi
    sabitler; politika 96'dan sonra 97 (`08faa91e…`); arayüz `app-Ckmq5jcD.js`
    (256.924 bayt); `bin/agent` içinde `InstalledPackageVersionsV1` var. Portal
    paketi 132.999.066 bayt, SHA-256
    `61ade15eee9ecd7e136d0eee599534a96c628d6bb38ae2365c0c74f56e339197`, 54
    girdi, iki kez aynı derlendi; sözleşme testi 0, genel doğrulayıcı 17 test,
    terfi 14 test; hazırlayan kişi yaklaşık 20:36Z'de önceki v0.1.0-alpha.96 ile
    yayımladı: committed, yedek
    `httpdocs.before-v0.1.0-alpha.97.20261021T203644Z…`, doğrulama 26 istekten
    26'sı, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; yayımdan sonra dışarıdan
    okundu (`latest.txt` v0.1.0-alpha.97, `latest.json` sıra 97). **Kurulu
    paneller ve sahibin gözlemleri:** sahip 21 Ekim 2026'da, Boston'un
    v0.1.0-alpha.96'da (yapı 08faa91e5a8c) olduğunu gösteren bir Ayarlar ekran
    görüntüsü gönderdi. Sahip, Frankfurt'un alpha.95 durması için 21 Ekim
    2026'da kendisine verilen iki salt-okur komutu çalıştırdı; saklanan satır
    `!! CELIKPANEL_UPDATE_FAILURE code=package_manager_busy state=unchanged
    reason=the host package manager is active detail=` idi
    (2026-10-17T12:25:23Z): Debian'ın otomatik paket güncellemeleri çalışıyordu,
    sunucuda hiçbir şey değişmedi ve alpha.97 ekranın bunu söylemesini sağlar.
    Frankfurt'un bundan sonraki güncellemesi bu yazılırken bildirilmemişti.
    Sahip ayrıca GitHub hesabının adını değiştirdi (celikbros → alicelik77);
    depo artık `alicelik77/celikpanel`, eski `celikbros/celikpanel` adı kalıcı
    olarak yönlendirilir. alpha.97'nin okuduğu sürümler henüz bir kurulu
    sunucuda görülmedi. Yayımdan sonra açık: Boston ve Frankfurt'taki sürümler
    (açık iş ancak sahip bunları gördüğünde kapanır); kritik açılış yolunda 1,8
    KiB bütçe kaldı; genel portal hâlâ `celikbros/...` GitHub adreslerine
    bağlanıyor (yönlendirilirler; portal bir sonraki değiştiğinde
    güncellenecek); Ayarlar için menü düzeni önerisi sahibin kararını bekliyor.
    Yayımlanma kabul değildir; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5
    **kısmi** kalır. Ayrıntı için [sürüm
    notları](docs/RELEASE-NOTES-v0.1.0-alpha.97.tr.md), "Yayım kaydı".
- **v0.1.0-alpha.98 yayımlandı, 22 Ekim 2026; henüz hiçbir parçası kurulu bir sunucuda değil.** Aday olarak yazıldı ve aynı gün değiştirildi. alpha.97'nin yayım kaydından sonra `main` üzerinden `feat/alpha98-menu-layout` dalında yazıldı (alpha.97 sürüm kaydı `0c1a8917ef3f8141702fa41ae085f64d62a713f0`). **Yalnız gezinme** (D-037): her sayfa adının söylediği yerdedir. Sahip 21 Ekim 2026'da Ayarlar'daki her şeyin ayarlarla ilgili olup olmadığını sordu ("ayarlardaki bu alt menüdeki her şey ayarlar ile mi ilgili?"), her işlemin yerinin doğru olması ve herkesin aradığını kolayca bulması gerektiğini söyledi ve 22 Ekim 2026'da, bir taslaktan ve bir ikinci düşünce düzeltmesinden sonra taslağı onayladı ("menu düzeni taslağı ok."). (1) **Sunucu** üç sayfa kazanır: **DNS ve eş sunucular** (`/dns-infrastructure`; Ayarlar → DNS altyapısı idi), **Güvenlik** (`/security`: ayarlarıyla güvenlik duvarı kutusu, saklanan bileşen kaydından okunan ve bileşen sayfasına bağlantısı olan Fail2ban durumu ve Ayarlar → Sunucu güvenliği olan salt-okur dışa açık hizmet denetimi) ve **Bakım** (`/maintenance`; Ayarlar → Sistem veritabanları idi). (2) **Ayarlar dört şey tutar:** Panel adresi ve HTTPS ("Panel HTTPS" idi), Lisans, CelikPanel güncellemeleri ve Sunucu kurulumu; böyle bir ayar olmadığı için yöneticilerin tümü için bir politika bölümü uydurulmadı. (3) **Hesabım** (`/account`, sağ üstteki kişisel menüde ilk sırada) Ayarlar → Hesap güvenliği olan iki faktörlü doğrulama panelini ve aynı parola penceresini açan bir Parola kartını tutar; Ayarlar'daki tek bölümü kendi hesapları olan bayiler ve müşteriler artık boş bir Ayarlar görmez. (4) **Eski bağlantılar çalışır:** her `/settings?section=` adresi yeni sayfasına yönlendirilir (yerine koyma), bayi ya da müşteri için `/settings` `/account`'a gider ve panelin kendi bağlantıları, yönlendirme metinleri ve sunucunun yönlendirme eylemi adresleri (Go) yeni yerleri doğrudan adlandırır. (5) Sahibin onayladığı ikinci düşünceler: İçe aktar Sunucu altında, Sunucu kurulumu Ayarlar'da kalır; Mağaza ve VPN, bayiler ve müşteriler kullandığı için Barındırma altında kalır. (6) Genel portalın GitHub bağlantıları, hesap adı değiştirildikten sonra artık `github.com/alicelik77/...` adresini gösterir (portal bir sonraki yayımlandığında etkili olur). **API, Agent, güncelleyici, şema, rol, yoklama ya da bileşen davranışında hiçbir şey değişmedi**, bu yüzden gerçek sistem kaydı yok (sahibin 16 Ekim 2026 talimatı). Şema 44, geçiş yok. Aday ağaçtaki kanıt: web 1697 geçti (alpha.97'de 1675), yeni testler `web/tests/menu-layout-alpha98.test.mjs` içinde; Go 7156 geçti, 0 başarısız; sürüm kurtarma düzeneği taze bir `archlinux` klonunda 1109 test OK (1 atlandı), sürüm sırası sözleşmesi de geçti; tarayıcı denetimi 23 iki kez bakıldı (durmuş çizilen çalışan Fail2ban, hâlâ "Ayarlar" diyen güvenlik duvarı bağlantısı ve Türkçe denetim satırlarındaki "firewall" düzeltildi); yalnız ekranların gösterdiği kodlu retleri "errors" katalog parçasına taşıyan bir inceleme turundan sonra kritik açılış yolu ham 361 KiB'den 329,16 ve sıkıştırılmış 110 KiB'den 100,37 (öncesinde 360,75; tavan yükseltilmedi). Aynı inceleme turu güvenlik duvarı kutusuna kendi modülünü, her ekrana tek çalışma kuralını ("active (exited)" çalışmıyordur), metinlerde kalan eski yer adlarının düzeltilmesini ve henüz hiçbir ekranın değiştiremediği sertifika iletişim e-postası için dürüst bir reti getirdi (D-037). **Sahibin alpha.97'nin Boston'daki gözlemi (22 Ekim 2026):** sahibin ekran görüntüsü, Boston'un alpha.97'de olduğunu ve Bileşenler'de gerçek sürümlerin göründüğünü gösterir (PowerDNS 4.8.3, Nginx 1.24.0, PostgreSQL 16.15, certbot 2.9.0, Fail2ban 1.0.2, nftables 1.0.9, cron 3.0pl1, Node.js 24.21.0): D-036'nın kurulu bir sunucudaki ilk ölçümü. Frankfurt'un alpha.97 durumu bildirilmedi. Açık: yeni düzen hiçbir kurulu sunucuda görülmedi; Frankfurt'taki sürümler; **yöneticinin kendi e-postasını (sertifikanın iletişim adresi) değiştiren bir ekran yok; taslakta geçen açık oturumlar yapılmadı**. alpha.97'nin "genel portal hâlâ `celikbros/...` adreslerine bağlanıyor" ve "Ayarlar menü düzeni önerisi sahibin kararını bekliyor" açık işleri bu adayla kaynakta yanıtlandı. Aday kabul değildir; P0.1–P0.5 **kısmi** kalır; hiçbir P0 işi kapanmaz ya da ilerlemez ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.98.tr.md)).
  - *Yayım, 22 Ekim 2026 (UTC).* Sürümü hazırlayan kişi tarafından, sahibin
    kalıcı talimatı uyarınca; kurulu panel güncellemeleri sahibindir. Bu, tümüyle
    sahibin kendi GitHub kimliğiyle yapılan ilk sürümdür: sahip 21/22 Ekim
    2026'da `momerefe` hesabına yazma erişimi verdi ve GitHub CLI'yı `momerefe`
    olarak oturum açtırdı; böylece `main` üzerindeki sürüm commit'i, açıklamalı
    etiket ve itmeler Mehmet Ömer Efe Çelik <momerefe@gmail.com> adınadır. #234
    numaralı çekme isteği `main`'e `c249a9ba236212bfcdf6eddb590f55bccc5bac9c`
    olarak birleştirildi. Sürüm sırası değişkeni etiket yapılmadan önce 97'den
    98'e geçirildi; `main` koşusu ve etiket koşusu başarılı oldu ve sürüm zinciri
    sorunsuz çalıştı. Sürümden önce bir bağımsız inceleme yapıldı (12 bulgu ve bir
    bulgu daha, hepsi düzeltildi) ve yeniden yapılan bir denetim sürümü yayıma
    hazır buldu. `v0.1.0-alpha.98` açıklamalı etiketi (nesne
    `8696ddbc3880bf2fd2cf794f0c1cc03e27065c86`, ağaç
    `838d69121bf3213d7a71ec6fbf7437f7575413aa`, etiketleyen Mehmet Ömer Efe
    Çelik) sürüm commit'ini gösterir; ön sürüm 2026-10-22T01:01:25Z'de altı
    dosyayla yayımlandı. `CelikPanel-S2-Debian` WSL konuğunda 22 Ekim 2026'da bir
    indirmeden denetlendi (hazırlayan kişi, burada bir dosyada kayıtlı değil):
    arşivler bayt bayt aynı, 66.317.470 bayt, SHA-256
    `23820e87c8266e8321937ae9a2ea2a4b9864b1fd6fa30dace900836365948279`; manifest
    sıra 98 (`published_at` 2026-10-22T00:15:48Z), imzası `openssl pkeyutl
    -verify -rawin -pubin` ile doğrulanır (anahtar `7eadeb0b…`); iki içerik
    koruması 0; Go go1.26.5, CGO kapalı, trimpath; 267 üye; `get.sh` 98'i
    sabitler; politika 97'den sonra 98 (`0c1a8917…`); arayüz `app-qbukM16Q.js`
    (258.759 bayt). Portal paketi 133.007.110 bayt, SHA-256
    `1cb3374ee47f73f3b45a2b5a9ce12888bda0dd59d9a2ef2bb3a0ef64de416174`, 54
    girdi, iki kez aynı derlendi; sayfaları yalnız `github.com/alicelik77/...`
    adresine bağlanır; sözleşme testi 0, genel doğrulayıcı 17 test, terfi 14
    test; hazırlayan kişi yaklaşık 01:11Z'de önceki v0.1.0-alpha.97 ile yayımladı:
    committed, yedek `httpdocs.before-v0.1.0-alpha.98.20261022T011052Z…`,
    doğrulama 26 istekten 26'sı, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; yayımdan
    sonra dışarıdan okundu (`latest.txt` v0.1.0-alpha.98, `latest.json` sıra 98;
    canlı ana sayfa `github.com/alicelik77/` adresine bağlanır). **Kurulu paneller
    ve sahibin gözlemleri:** Boston'un alpha.97 sürümleri (yukarıdaki aday
    girdisinde zaten kayıtlı) yinelenmez; alpha.98'den hiçbir şey bir kurulu
    sunucuda değil ve Frankfurt'un alpha.95 durmasından sonraki güncellemesi
    bildirilmedi. Yayımdan sonra açık: yeni düzen hiçbir kurulu sunucuda
    görülmedi; yöneticinin kendi e-postasını değiştiren bir ekran yok (D-037);
    açık oturumlar yapılmadı. Yayımlanma kabul değildir; hiçbir P0 işi kapanmaz ya
    da ilerlemez; P0.1–P0.5 **kısmi** kalır. Ayrıntı için [sürüm
    notları](docs/RELEASE-NOTES-v0.1.0-alpha.98.tr.md), "Yayım kaydı".
  - *Sahibin güncellemeye ilişkin bildirimi, 22 Ekim 2026.* Sahip iki kurulu
    sunucuyu güncelledi ve ikisinin de alpha.98'de olduğunu bildirdi: Boston'un ve
    Frankfurt'un Panel sayfaları yeni menüyü gösteriyor. Frankfurt'un alpha.94'ten
    güncellemesi tamamlandı; daha önceki alpha.95 güncellemesi salt-okur denetimde
    meşgul bir paket yöneticisi yüzünden durmuştu (alpha.97 ile kaydedildi). Bu,
    "yeni düzen hiçbir kurulu sunucuda görülmedi" ve "Frankfurt'un alpha.95
    durmasından sonraki güncellemesi bildirilmedi" maddelerini yanıtlar. Sahibin
    Panel sayfalarında gördüğüdür, taşınan her sayfanın denetimi değildir;
    Frankfurt'un Bileşenler'deki paket sürümleri bildirilmedi, bu yüzden D-036'nın
    açık işi Frankfurt için açık kalır. Sürümü hazırlayan kişi iki sunucuda da hiçbir
    şey ölçmedi. Hiçbir P0 işi kapanmaz ya da ilerlemez.
- **v0.1.0-alpha.99 yayımlandı, 22 Ekim 2026; henüz hiçbir parçası kurulu bir sunucuda değil.** Aday olarak yazıldı ve aynı gün değiştirildi. alpha.98'in yayım kaydından sonra `main` üzerinden `feat/alpha99-own-email` dalında yazıldı (alpha.98 sürüm kaydı `c249a9ba236212bfcdf6eddb590f55bccc5bac9c`). **Giriş yapmış kişi kendi e-posta adresini değiştirebilir** (D-037 değişikliği); alpha.98'in bıraktığı açık iş; sahip yapılmasını 22 Ekim 2026'da onayladı ("ok"). (1) **Hesabım**, Parola ile İki adımlı giriş arasında üçüncü bir kart kazanır: "E-posta adresim" (`/account#email`); güncel adresi ve yeni adres ile mevcut parolayı soran küçük bir pencereyi açan bir Değiştir düğmesini gösterir. Hesabım sayfası olmayan ek kullanıcı (ekip üyesi), kişisel menüde "Parolayı değiştir"in yanında bir e-posta değiştirme öğesi alır. (2) **Sunucu tarafı:** `PUT /api/v1/auth/email`, parola değiştirmenin yanında ve aynı rollere açık (yönetici, bayi, müşteri, ek kullanıcı). Mevcut parola gerekir ve yanlış tahminler parola değiştirmenin sınırlayıcısına sayılır; D-029'un istek kimliği koruması onu korur (koruduğu ilk `PUT`; bir yineleme asla ikinci kez değiştirmez; saklanan özet yalnız yeni adresi tutar, anahtarlar tamdır ve başarı yanıtı adres taşımaz; süre sınırı 30 sn); tek doğrulayıcı, panel sertifikasının kendi iletişim denetimidir, bu yüzden kabul edilen bir adres sertifika isteğinin her zaman kabul ettiği bir adrestir; başka bir hesabın kullandığı adres reddedilir (büyük-küçük harf gözetmeden; var olan `UNIQUE` kısıtı son sözü söyler); yazım karşılaştır-ve-yaz biçimindedir, bu yüzden başka yerde yapılan bir değişiklik bildirilir, üstüne yazılmaz; oturumlar sürer; adressiz tek bir `account.email.changed` denetim kaydı. (3) **Panel sertifikası** adresi istendiğinde okur; eksik iletişim reti ve kurulum planının iletişim engeli artık "E-posta adresinizi Hesabım'da (sağ üst menü) ayarlayın" der ve Hesabım'ı açan bir düğme sunar. Bir e-posta değişikliği hiçbir sertifika için hiçbir şey istemez, yenilemez ya da yeniden denemez; incelenmiş bir kurulum planı değişiklikten sonra yeniden incelenmelidir ve çalışan bir kurulum planının adresini korur. (4) **Lisans kapısı değişmedi:** panel lisans nedeniyle kilitliyken e-posta değiştirme diğer rotalar gibi reddedilir (parola değiştirme erişilebilir kalır); kilitli bir panelin neyi kabul ettiğini değiştirmek lisans politikasıdır ve bu sürümün dışındadır. **Agent, güncelleyici, şema, yoklama, bileşen ya da katalog parçası bölünmesi değişikliği yok**; bu yüzden gerçek sistem kaydı yok (sahibin 16 Ekim 2026 talimatı) ve güncellemeyle ilgili hiçbir dosya değişmediği için sürüm kurtarma düzeneği gerekmez. Şema 44, geçiş yok; sürüm sırası 98'den 99'a geçer. Aday ağaçta kanıt: Go `CelikPanel-S2-Debian` konuğunda aday ağaçta `go test ./cmd/panel/ ./internal/...` (-timeout 45m, CGO kapalı): 64 paket geçti, 2895 üst düzey test geçti, 42 atlandı, 0 başarısız (4279 alt test geçti); gofmt ve go vet temiz; dört rolün işleyici testleri, hiçbir şeyi değiştirmeyen her ret, başka kökenden ve kökensiz `PUT` için CSRF denetimi, kilitlenme, tek kimliğin yinelenmesi, karşılaştır-ve-yaz, koruma ve rota kapıları, panel sertifikasının reti ve yeni adresi, ayrıca bir doğrulayıcı testi; web `npm test` 1709 testin 1709'u geçti (yeni `tests/own-email-mounted.test.mjs`: İngilizce ve Türkçe 11 test; Ayarlar'da sertifika retinin bandı için yeni bir bağlı test; ek kullanıcının menü öğesi), `npm run build` her bütçenin içinde geçti (kritik açılış yolu 361 KiB'nin 329,93'ü); tarayıcı denetimi 24 8 yapılandırmanın her birinde 13 durum (104 ekran görüntüsü), iki kez bakıldı: ilk bakış telefonda ret bandının düğmesini 28 px buldu, artık en az 44 px; ikinci bakış başka bir şey bulmadı; kişisel menüdeki dil seçici (telefonda 28 px) bu sürümden eskidir ve değişmedi; ekran görüntüleri ve tarayıcı sürücüsü sonra silindi; sürüm sırası politikası, indirme portalı ve imzalı sürüm manifesti sözleşmeleri geçti. **Sahibin alpha.98 bildirimi (22 Ekim 2026):** iki kurulu sunucu da alpha.98'de (Boston'un ve Frankfurt'un Panel sayfaları yeni menüyü gösteriyor) ve Frankfurt'un alpha.94'ten güncellemesi, meşgul bir paket yöneticisi yüzünden alpha.95'te durmasından sonra tamamlandı. Açık: e-posta değiştirme hiçbir kurulu sunucuda ölçülmedi; yeni adres ona gönderilen bir iletiyle doğrulanmaz; açık oturumlar yapılmadı; Frankfurt'un paket sürümleri bildirilmedi. alpha.98'in "yöneticinin kendi e-postasını değiştiren bir ekran yok" açık işi bu adayda kaynakta yanıtlanır. Aday kabul değildir; P0.1–P0.5 **kısmi** kalır; hiçbir P0 işi kapanmaz ya da ilerlemez ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.99.tr.md)).
  - *Yayım, 22 Ekim 2026 (UTC).* Sürümü hazırlayan kişi tarafından, sahibin
    kalıcı talimatı uyarınca; kurulu panel güncellemeleri sahibindir. #236
    numaralı çekme isteği `main`'e `7ce52a17b416f8ffcf64931e08a2c3234bfa2f51`
    olarak birleştirildi; yazarı Mehmet Ömer Efe Çelik <momerefe@gmail.com>.
    Sürüm sırası değişkeni etiket yapılmadan önce 98'den 99'a geçirildi; `main`
    koşusu ve etiket koşusu başarılı oldu ve sürüm zinciri sorunsuz çalıştı.
    Sürümden önce iki bağımsız güvenlik incelemesi turu yapıldı: ilki iletişim
    kapılarının fazla gevşek olduğunu, büyük-küçük harfi yok sayan anahtarlarla
    bir parolanın tekrar özetine ulaşabildiğini, eksik bir sıralama testini,
    saklanan yanıtta adresin bulunduğunu ve ayrı sınırlayıcı sayaçlarını buldu;
    ikincisi zorunlu bir düzeltme buldu: `REQUEST_OUTCOME_UNKNOWN` sonrasında
    pencere "sonuç bilinmiyor" durumunda döngüye giriyordu. Hepsi düzeltildi.
    `v0.1.0-alpha.99` açıklamalı etiketi (nesne
    `e9de364565e1e87c92f3e419369fda1f78bc1708`, ağaç
    `971776526f398812b66921482f8d779e57c132a9`, etiketleyen Mehmet Ömer Efe
    Çelik) sürüm commit'ini gösterir; ön sürüm 2026-10-22T13:07:25Z'de altı
    dosyayla yayımlandı. `CelikPanel-S2-Debian` WSL konuğunda 22 Ekim 2026'da bir
    indirmeden denetlendi (hazırlayan kişi, burada bir dosyada kayıtlı değil):
    arşivler bayt bayt aynı, 66.326.418 bayt, SHA-256
    `b749b7f469cf4d78c3b3ce7bc8cd0f9ef8f864a96f097f8b4258810d359f68e6`; manifest
    sıra 99 (`published_at` 2026-10-22T12:23:11Z), imzası `openssl pkeyutl
    -verify -rawin -pubin` ile doğrulanır (anahtar `7eadeb0b…`); iki içerik
    koruması 0; Go go1.26.5, CGO kapalı, trimpath; 267 üye; `get.sh` 99'u
    sabitler; politika 98'den sonra 99 (`c249a9ba…`); arayüz `app-CfcdYww_.js`
    (259.484 bayt); `bin/panel` içinde `account_email` var. Portal paketi
    133.025.091 bayt, SHA-256
    `95fcb5c61dc0c15321078bb7e9b36a6722e0fe629fe228541faf75f5566937a3`, 54
    girdi, iki kez aynı derlendi; sayfaları yalnız `github.com/alicelik77/...`
    adresine bağlanır; sözleşme testi 0, genel doğrulayıcı 17 test, terfi 14
    test; hazırlayan kişi yaklaşık 13:16Z'de önceki v0.1.0-alpha.98 ile
    yayımladı: committed, yedek
    `httpdocs.before-v0.1.0-alpha.99.20261022T131614Z…`, doğrulama 26 istekten
    26'sı, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; yayımdan sonra dışarıdan
    okundu (`latest.txt` v0.1.0-alpha.99, `latest.json` sıra 99). **Kurulu
    paneller ve sahibin bildirdikleri:** sahibin iki sunucunun da alpha.98'de
    olduğunu bildirmesi yukarıdaki aday girdisinde kayıtlı ve yinelenmez;
    alpha.99'dan henüz hiçbir şey bir kurulu sunucuda değil. Yayımdan sonra açık:
    e-posta değiştirme hiçbir kurulu sunucuda ölçülmedi; kayıtlı sınırlar duruyor
    (yalnız büyük-küçük harfle ayrılan adreslere aynı anda yapılan iki değişiklik
    birlikte geçebilir; Let's Encrypt herkese açık olmayan bir alan adındaki
    adresi reddedebilir; `--create-admin` verilen adresi doğrulamaz); kurulum
    planının iletişim engeli her plan için hâlâ geçerli, bu da sonraki bir karara
    bırakıldı. Yayımlanma kabul değildir; hiçbir P0 işi kapanmaz ya da ilerlemez;
    P0.1–P0.5 **kısmi** kalır. Ayrıntı için [sürüm
    notları](docs/RELEASE-NOTES-v0.1.0-alpha.99.tr.md), "Yayım kaydı".
- **v0.1.0-alpha.100 yayımlandı, 22 Ekim 2026; henüz hiçbir parçası kurulu bir sunucuda değil.** Aday olarak yazıldı ve aynı gün değiştirildi. alpha.99'un yayın kaydından sonra `main` üzerinden `feat/alpha100-removal-and-setup` dalında yazıldı (alpha.99 sürüm commit'i `7ce52a17b416f8ffcf64931e08a2c3234bfa2f51`). alpha.99'dan sonra sahip önerilen bir Bileşenler yeniden tasarımına baktı ve neden daha iyi olacağını sordu; mevcut sayfa seçilen görünümü zaten hatırlıyor ve kataloğu katlıyor, bu yüzden geniş yeniden tasarım **geri çekildi** ve sahip tam olarak üç şeyi onayladı (22 Ekim 2026, "1 evet, 2 b, 3 evet"; [D-037 değişikliği](docs/DECISIONS.tr.md)). (1) **Kaldırma penceresi neyin etkileneceğini adıyla ve neyin kaldığını söyler:** salt-okunur `GET /api/v1/service/removal-impact` (yalnız yöneticiler; katalog, saklanan bileşen kaydı ve Panel veritabanı; yeni Agent çağrısı ve değişiklik yok; sunucu profili önbellekteki Agent bilgilerinden, güvenlik duvarı motorunun durumu var olan okumadan gelebilir) Panel'in bileşen üzerinde barındırdıklarını (siteler, PHP ya da Node.js siteleri, veritabanları, e-posta adresleri ve yönlendirmeler, spam süzgeci için posta alan adları, Roundcube için posta kutuları; en çok beş ad, ardından "+N tane daha"), ona ihtiyaç duyan kurulu bileşenleri, eksik bıraktığı hazır paketleri ve güvenlik duvarı portlarını ya da "CelikPanel bu sunucuda X bileşenine bağlı başka hiçbir şey kaydetmiyor" cümlesini söyler; pencere bir kez, görünür ve 10 saniyeyle sınırlı bekleyerek okur, okuyamazsa "okunamadı — kaldırma yine izinli, önce kontrol edin" der, kaldırmayı asla tutmaz ve asla değişiklik başlatmaz; silinen ve kalan cümleleri koddaki kaldırma yolunu izler (paketler yapılandırma dosyalarıyla ve apt'ta artık hiçbir şeyin ihtiyaç duymadığı, otomatik kurulmuş her paketle — sistemin tamamında — ya da pacman'da başka hiçbir şeyin ihtiyaç duymadığı bağımlılıklarla silinir; apt'ta PHP-FPM ve PostgreSQL için kurulu her sürüm; spam süzgecinde Postfix yeniden bağlanır; veritabanı araçları yeniden ayarlanır; Roundcube'un ağacı, ayarları, adres defteri veritabanı ve `/webmail/` kaydı; CelikPanel kendisi başka bir şey silmez ve bir paketin kendi kaldırma betiğinin sildikleri iddia edilmez); kaldırma işleyicisi ve Agent artık yanıtın bildirdiği aynı küçük koşulları sorar. Var olan bekçiler, retler ve DNS motorlarının kendi akışı değişmedi. (2) **Bileşenler'in ilk ziyareti Kurulu görünümü açar** (D-010); kataloğu yalnız hatırlanan "katalog" seçimi açar; Roundcube kalıntı teklifi görünür kalır. (3) **Sunucu kurulumu Sunucu → Sunucu kurulumu'na taşınır** (`/server-setup`, Bileşenler'in hemen altında, yalnız yöneticiler): `/settings?section=setup` onunla değiştirilir, Pano'daki kullanım amacı kartı ve her ürün içi bağlantı oraya gösterir ve Ayarlar'da üç bölüm kalır. **İlk üç basamaklı ön sürüm numarası:** her sürüm ayrıştırıcısı, sıralayıcısı ve karşılaştırması (Agent güncelleyicisi ve tabanı, Panel keşfi, sürüm sırası ilkesi, kurtarma temeli, `get.sh`, CI etiket denetimi, portal oluşturucu ve yükseltici, web çözücüsü, düzenek) okundu; hiçbiri sürümleri metin olarak sıralamıyor ve testler artık sürümlerin karşılaştırıldığı her yerde alpha.100 > alpha.99 olduğunu kanıtlıyor. **Güncelleyicinin değişiklik yolunda ya da şemada değişiklik yok**; bu yüzden yerel kayıt yok (sahibin 16 Ekim 2026 talimatı); şema 44, geçiş yok; sürüm sırası 99'dan 100'e. Aday ağacındaki kanıt: Go `CelikPanel-S2-Debian` konuğunda `go test ./cmd/panel/ ./internal/...` (-timeout 45m, CGO kapalı): 64 paket tamam, 2913 üst düzey test geçti, 42 atlandı, 0 başarısız (4282 alt test geçti); temiz bir mount ad alanında `go test ./cmd/agent/...`: 1821 üst düzey test geçti, 29 atlandı, 0 başarısız (2838 alt test geçti); gofmt temiz ve `go vet ./cmd/... ./internal/...` temiz; web `npm test` 1740 testin 1740'ı geçti (`tests/removal-dialog-alpha100.test.mjs` 20 test, `tests/server-setup-page-alpha100.test.mjs` 10 test), `npm run build` her bütçenin içinde (kritik açılış yolu 361 KiB'nin 331,08 KiB'i); sürüm sırası ilkesi (taze klon, `archlinux` konuğu), indirme portalı ve imzalı sürüm manifesti sözleşmeleri geçti; hiçbir güncelleme metni değişmediği hâlde sürüm-kurtarma düzeneği taze klonda geçti (1109 test, 1 atlandı); tarayıcı grubu 25, 8 yapılandırmanın her birinde 13 durum (104 ekran görüntüsü), iki kez bakıldı: ilk bakış telefonda "okunamadı" bildiriminin Tekrar dene düğmesini 34 px buldu (artık en az 44 px), sayfasında iki kez "Sunucu kurulumu" yazıldığını ve gereksinim satırının ters okunduğunu buldu; hepsi düzeltildi; ikinci bakış başka bir şey bulmadı; Ayarlar'daki "Sertifika al" (telefonda 34 px) daha eskidir ve değişmedi; ekran görüntüleri ve tarayıcı sürücüsü silindi. Açık: kurulu bir sunucuda hiçbir şey ölçülmedi; bir dağıtım paketinin kendi kaldırma betiğinin sildikleri okunmaz; panel dışında yapılandırılan bir şey pencerenin listelerinde yoktur. Bağımsız bir inceleme (22 Ekim 2026, her yayından önce) kaldırma davranışını değişmemiş buldu ve pencereyi düzeltti: certbot ve güvenlik duvarı motoru artık "hiçbir şey bağlı değil" yerine yenilenmesi duracak sertifikaları, panel güvenlik duvarını ve sunucu kurulumunun gereksinimini adlandırır; önbellekler yalnız CelikPanel'in onları hangi sitelerin kullandığını kaydetmediğini söyler; apt'ın sistem genelindeki `--auto-remove`'u ve pacman'ın bağımlılık kaldırması aileye göre söylenir; veritabanı uyarısı kendi satırıdır; birimi olmayan araçlar için durdurulduğu söylenmez; katalog paketi olmayan bir ailede kaldırmanın reddedileceği söylenir; Roundcube'un kalan ve başarısız okuma cümleleri tamdır; Agent testleri kaydedilir. İkinci bir tur (aynı gün) kendi hatasını taşıyan bir güvenlik duvarı yanıtını "bilinmiyor" yaptı, güvenlik duvarı motorunu "CelikPanel panel güvenlik duvarını artık uygulayamaz, değiştiremez ve geri yükleyemez; yüklenmiş kurallar sunucu yeniden başlayana dek kalabilir" diye anlattı, WireGuard'ın VPN eşlerini ve vsftpd'nin FTP hesaplarını ekledi, certbot listesini otomatik yenilenen site sertifikaları, Panel'in yönettiği panel sertifikası ve sunucu kurulumunun kaydettiği posta sunucusu sertifikalarıyla daralttı, güvenlik duvarı okumasının bir güvenlik duvarı değişikliğini beklemesini önledi ve boş durumu "CelikPanel bu sunucuda X bileşenine bağlı başka hiçbir şey kaydetmiyor" diye daralttı. Aday kabul değildir; P0.1–P0.5 **kısmi** kalır; hiçbir P0 işi kapanmaz ya da ilerlemez ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.100.tr.md)).
  - *Yayım, 22 Ekim 2026 (UTC).* Sürümü hazırlayan kişi tarafından, sahibin
    kalıcı talimatı uyarınca; kurulu panel güncellemeleri sahibindir. #238
    numaralı çekme isteği `main`'e `3eeff24561799fb028c3c14f5da55a5de5bba866`
    olarak birleştirildi; yazarı Mehmet Ömer Efe Çelik <momerefe@gmail.com>.
    Sürüm sırası değişkeni etiket yapılmadan önce 99'dan 100'e geçirildi; `main`
    koşusu ve etiket koşusu başarılı oldu. Bir olay hiçbir sürümü etkilemedi:
    ilk CI koşusu Go araç zinciri sözleşmesinde durdu, çünkü kararlar kaydında
    düz bir test komut satırı yer alıyordu; cümle yeniden yazıldı ve zincir
    yeniden çalıştırıldı. Sürümden önce üç bağımsız inceleme turu yapıldı
    (bulgular: kaldırma penceresi certbot, nftables ve WireGuard için "hiçbir şey
    bağlı değil" diyordu; apt'ın otomatik kaldırmasının ifadesi; veritabanı
    uyarısının yeri; bilinmeyen güvenlik duvarı durumunun kapalı gösterilmesi;
    sertifikaların sayılış biçimi; FTP hesaplarının SFTP hesaplarıyla
    karıştırılması) ve hepsi düzeltildi; kaldırmanın kendi davranışının
    değişmediği doğrulandı. `v0.1.0-alpha.100` açıklamalı etiketi (nesne
    `7fc97f6efbc222d370b3518fa3fbde3fa854601f`, ağaç
    `ffd7b6b6cbf90e9da0975bf298712d6a7db6268b`, etiketleyen Mehmet Ömer Efe
    Çelik) sürüm commit'ini gösterir; ön sürüm 2026-10-22T19:03:06Z'de altı
    dosyayla yayımlandı. Bu, üç basamaklı ilk ön sürümdür: manifest, `get.sh`
    sabitleri, `latest.txt`, `latest.json`, `index.json` ve sürüm başına yollar
    v0.1.0-alpha.100 ve sıra 100'ü kesilmeden taşır; sürüm sıralaması denetlendi
    (her yerde sayısal). `CelikPanel-S2-Debian` WSL konuğunda 22 Ekim 2026'da bir
    indirmeden denetlendi (hazırlayan kişi, burada bir dosyada kayıtlı değil):
    arşivler bayt bayt aynı, 66.343.534 bayt, SHA-256
    `2f3855ac9d31b1484b52da681b388b77fbe7ee318560244e9a7d2fcc8e2667b8`; manifest
    sıra 100 (`published_at` 2026-10-22T18:17:33Z), imzası `openssl pkeyutl
    -verify -rawin -pubin` ile doğrulanır (anahtar `7eadeb0b…`); iki içerik
    koruması 0; Go go1.26.5, CGO kapalı, trimpath; 268 üye; `get.sh` 100'ü
    sabitler; politika 99'dan sonra 100 (`7ce52a17…`); arayüz `app-DBhnHj6L.js`
    (260.590 bayt); `bin/panel` içinde `removal-impact` var. Portal paketi
    133.059.310 bayt, SHA-256
    `f59809d953ddd1a61095acc10b8a053bb87e50904a9bafbaf23f61416510198f`, 54
    girdi, iki kez aynı derlendi; sayfaları yalnız `github.com/alicelik77/...`
    adresine bağlanır; sözleşme testi 0, genel doğrulayıcı 17 test, terfi 14
    test; hazırlayan kişi yaklaşık 19:16Z'de önceki v0.1.0-alpha.99 ile
    yayımladı: committed, yedek
    `httpdocs.before-v0.1.0-alpha.100.20261022T191552Z…`, doğrulama 26 istekten
    26'sı, `CELIKPANEL_DOWNLOAD_PORTAL_PUBLISHED`; yayımdan sonra dışarıdan
    okundu (`latest.txt` v0.1.0-alpha.100, `latest.json` sıra 100). **Kurulu
    paneller ve sahibin bildirdikleri:** bu yazılırken alpha.99 ya da alpha.100'den
    kurulu bir sunucuda hiçbir şey bildirilmemişti. Aynı gün sahip Eylül çekme
    isteklerinin kapatılmasını onayladı: 53'ünün tamamı (#151–#203) #204 numaralı
    çekme isteği (alpha.81) aracılığıyla zaten `main`'de bulundu ve bu kanıtla
    kapatıldı; açık çekme isteği kalmadı. Yayımdan sonra açık: alpha.99 ve
    alpha.100'den hiçbiri kurulu bir sunucuda ölçülmedi; bir dağıtım paketinin
    kendi kaldırma betiğinin sildikleri okunmaz; kurulum planının iletişim engeli
    her plan için hâlâ geçerli, bu da sonraki bir karara bırakıldı; kaldırma
    penceresindeki pacman `-Rns` ifadesi biraz geniş (zararsız). Yayımlanma kabul
    değildir; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 **kısmi** kalır.
    Ayrıntı için [sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.100.tr.md),
    "Yayım kaydı".
- **v0.1.0-alpha.101 yayımlandı, 22 Ekim 2026 (UTC); henüz hiçbir parçası kurulu bir sunucuda değil.** Aday olarak yazıldı ve yayımlanması için değiştirildi. alpha.100'ün yayın kaydından sonra `main` üzerinden `fix/alpha101-real-bundles` dalında yazıldı (alpha.100 sürüm commit'i `3eeff24561799fb028c3c14f5da55a5de5bba866`). 22 Ekim 2026'da sahip iki kurulu sunucuya da alpha.100'de baktı. Frankfurt'ta tek bileşenli veritabanı paketlerini gereksiz buldu ve şöyle karar verdi: "bundle diyip tek servisi kurmak nedir. saçmalık. postgresql ve phpPgAdmin bundle dır mariadb ve phpMyAdmin bundle dır. Diğer tüm bundle lar da böyle dir." (paket, bir hizmet ile ona eşlik eden araçlardır; [D-034 değişikliği](docs/DECISIONS.tr.md)). (1) **Hazır paketler, araçlarıyla birlikte hizmetlerdir.** "PostgreSQL + phpPgAdmin" (PostgreSQL, Nginx, PHP-FPM, phpPgAdmin) ve "MariaDB + phpMyAdmin" (MariaDB, Nginx, PHP-FPM, phpMyAdmin), tek bileşenli veritabanı paketlerinin ve onların phpPgAdmin ve phpMyAdmin eklentilerinin yerini alır; bağlantılar çalışmayı sürdürsün diye `db.postgresql` ve `db.mariadb` kimlikleri kalır, bir sayfa daha eski bir Panel'in tek bileşenli paketini asla araçlı bir paket diye adlandırmasın diye ad kodları değişir; posta paketleri ve Nginx + PHP-FPM değişmedi; kayıtta altı girdi vardır. Bir aracın üzerinde çalıştığı web sunucusu ve PHP-FPM, kurulu başka bir bileşenin doldurduğu rolü kullanan önkoşullardır (Apache altında Nginx "gerekmiyor"dur; Nginx + PHP-FPM Apache'nin yanında engelli kalır); sistemin sunmadığı bir parça, hiçbir zaman bir alt kümeyi değil, paketin tamamını engeller (Arch'ta "PostgreSQL + phpPgAdmin" "phpPgAdmin bu sistemde kullanılamıyor" der; MariaDB + phpMyAdmin kurulabilir kalır). Paketler kodda (`cmd/panel/bundles.go`) tanımlı kalır ve Panel'e derlenir; değiştirmek bir sürüm gerektirir; sahip isterse ileride bir veri kataloğu mümkündür. Go'daki bir kayıt sözleşmesi testi sahibin kuralını zorlar (en az iki bileşen ve bunlardan en az biri yalnız önkoşul değil; posta paketleri tam olarak kendi posta profilleridir; emekli kimlikler ve kodlar geri gelmez). (2) **Kurulu paketin penceresi**, "Zaten kurulu" yerine her parçanın kendi durumunu ve sürümünü satırların kendi verisinden söyler ("Çalışıyor · 1.26.3", "Kurulu · 5.2.1", "Durdu"); ipucunda tam paket sürümü vardır. Doğrula ve cümlesi geri çekildi (sayfanın Yeniden tara düğmesi bileşenleri yeniden okur); doğrulanmamış kurulu bir bileşen paketi çalışmayan parçayı gösterir ve onu satırından başlatmayı ya da Yeniden tara'yı kullanmayı söyler, kendi düğmesi yoktur; posta paketleri Onar'ı korur; Panel `verify` yerine `none` gönderir ve sayfa daha eski bir Panel'den gelen `verify`'ı yine kabul eder; sayfa yanıtın taşımadığı bir kimliği bütün listeyi reddetmek yerine dışarıda bırakır. (3) **Frankfurt'ta phpMyAdmin'in sürümü "5.2.2-really…" okunuyordu.** Panel'in kısa biçimi artık Debian'daki "really"den sonraki sürümü alır (`5.2.2-really5.2.1-1` 5.2.1 okunur); yanıt oluşturulurken türetildiği için saklanmış taramalar da hemen doğru okunur; bir satırdaki tek çalışma ortamı sürümü artık üç noktayla biter ve ipucunda tam metni vardır ([D-036 notu](docs/DECISIONS.tr.md)). Panel'in alpha.100 durumlarından türettiği biçimde: Boston "PostgreSQL + phpPgAdmin · Kur" gösterir (penceresi PostgreSQL ve Nginx'i korur, PHP-FPM'i, ardından phpPgAdmin'i var olan D-033/D-024 sırasıyla birer birer kurar) ve Pano kartı "Henüz kurulu yok · 6 kurulabilir" der; Frankfurt iki veritabanı paketini de kurulu ve doğrulanmış gösterir ve "6 kurulu ve doğrulandı" der. Boston gözlemlerine (kenar çubuğunda Sunucu kurulumu, Pano'daki kullanım amacı düğmesi, PostgreSQL kaldırma penceresi, E-posta adresim kartı) bakıldı; bu sürüm onları değiştirmez. **Agent, güncelleyici, sürüm kurtarma ya da şema değişikliği yok**; bu yüzden yerel kayıt yok (sahibin 16 Ekim 2026 talimatı); şema 44, geçiş yok; sürüm sırası 100'den 101'e. Aday ağacındaki kanıt: Go testleri (kayıt sözleşmesi testi; Boston, Frankfurt, Apache ve Arch biçimli paket testleri; birleşen paketleri adlandıran kaldırma etkisi testi; gerçek Debian ve Ubuntu sürüm metinleriyle kısa biçim testleri) ve web testleri (hazır paket bağlı ve sözleşme testleri, sürüm hücresi testleri, yeni adlarla kaldırma penceresi testleri). Sonuçlar: Panel'in ve iç paketlerin Go testleri `CelikPanel-S2-Debian` konuğunda son ağaçta geçti: 64 pakette 7.199 geçti, 44 atlandı, 0 başarısız (gofmt ve vet temiz; geri çekilen Doğrula bağlantısını hâlâ isteyen bir ön yüz sözleşme testi önce düzeltildi); web testleri geçti: 1.745/1.745; derleme hiçbir bütçe değişmeden geçti. Tarayıcı incelemesi (alpha.101 kaydıyla 19. ve 20. gruplar; 1440 px ve 390 px, İngilizce ve Türkçe, açık ve koyu): Boston ve Frankfurt biçimli şeritler, Boston'ın PostgreSQL + phpPgAdmin planı ve kurulumu (2/2 adımı phpPgAdmin), Frankfurt'un kurulu paket pencereleri ve MariaDB'nin durduğu bir pencere, Pano kartı; bir kusur bulundu ve düzeltildi (sürüm durum sözcüğünden sonraki noktaya yapışıyordu; artık mono yazıyla ayrı duruyor) ve ekranlara yeniden bakıldı; ham kod yok, Türkçe sayfada İngilizce yok, yatay taşma yok. Ekran görüntüleri silindi. Sürüm sırası ilkesi sözleşmesi Git Bash'te geçti ("100 -> 101; historical bootstrap sequence 100"); indirme portalı ve imzalı sürüm manifesti sözleşmeleri `CelikPanel-S2-Debian` konuğunda geçti (Windows'taki Git Bash'te bu ikisi Windows OpenSSL'inin satır sonlarında ve NTFS'in tutamadığı dosya kiplerinde durur; bu bir ürün bulgusu değildir). Açık: alpha.101'den hiçbir şey kurulu bir sunucuda ölçülmedi; paketlerin bir veri kataloğuna taşınıp taşınmayacağı sahibe bırakıldı. Aday kabul değildir; P0.1–P0.5 **kısmi** kalır; hiçbir P0 işi kapanmaz ya da ilerlemez ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.101.tr.md)).
  - *Yayım, 22 Ekim 2026 (UTC).* Sürümü hazırlayan kişi tarafından, sahibin
    kalıcı talimatı uyarınca; kurulu panel güncellemeleri sahibindir. #240
    numaralı çekme isteği `main`'e `f860053bea4772f008337238e5787c857fbb5efb`
    olarak birleştirildi; yazarı Mehmet Ömer Efe Çelik <momerefe@gmail.com>
    (commit 2026-10-23T01:34:29+03:00 taşır; bu, manifestin `published_at`
    değeri olan 22:34:29Z'dir). `v0.1.0-alpha.101` ön sürümü
    2026-10-22T23:13:34Z'de yayımlandı. Hazırlayan kişi yayımdan önce denetledi
    (burada bir dosyada kayıtlı değil): arşivler 66.346.084 bayt, SHA-256
    `6de8f594705e22250c56a6c45fe6a2b10c6c1e7db270eeb706878f3069c5f549`; sağlama
    toplamları, manifest, arşiv üyeleri, içerik korumaları ve imza (yayın
    anahtarıyla doğrulandı, SHA-256 `7eadeb0b…c68bb`) denetlendi; `get.sh` 101'i
    sabitler; politika 100'den sonra 101 der; arayüz paketi `app-EnAd5I-6.js`.
    Portal paketi iki kez derlendi ve bayt bayt aynı çıktı; terfi aracının kendi
    açma ve normalleştirme adımı onu kabul etti. Hazırlayan kişi portalı
    yaklaşık 23:22Z'de yayımladı: durum `committed`, genel doğrulama 26 istekten
    26'sı tamam; yayımdan sonra dışarıdan okundu: `releases/latest.txt`
    v0.1.0-alpha.101 der, `latest.json` sıra 101'i ve `f860053…` commit'ini
    gösterir. **Kurulu paneller ve sahibin bildirdikleri:** sahip hem Boston'a hem
    Frankfurt'a alpha.100'de bakmıştı (bu sürüm buna yanıt verir); alpha.101 henüz
    hiçbir kurulu sunucuda değil ve bu yazılırken ondan hiçbir şey
    bildirilmemişti. Yayımdan sonra açık: alpha.101'den hiçbir şey kurulu bir
    sunucuda ölçülmedi (sahibin, panelin kendi güncelleme ekranından güncelledikten
    sonraki gözlemi); kurulum planının iletişim e-postası gereksinimi her sunucu
    planı için geçerli, bu bir karara bırakıldı; paketlerin bir veri kataloğuna
    taşınıp taşınmayacağı sahibe bırakıldı. Yayımlanma kabul değildir; hiçbir P0
    işi kapanmaz ya da ilerlemez; P0.1–P0.5 **kısmi** kalır. Ayrıntı için [sürüm
    notları](docs/RELEASE-NOTES-v0.1.0-alpha.101.tr.md), "Yayım kaydı".
- **v0.1.0-alpha.102 yayımlandı, 23 Ekim 2026 (UTC); henüz hiçbir parçası kurulu bir sunucuda değil.** Aday olarak yazıldı ve yayımlanması için değiştirildi. alpha.101'in yayın kaydından sonraki `main` üzerinden açılan `fix/alpha102-install-email` dalında yazıldı (alpha.101 sürüm commit'i `f860053bea4772f008337238e5787c857fbb5efb`). alpha.99–alpha.101'in bıraktığı açık iş (kurulum planının iletişim e-postası engeli her plana uygulanıyor) karara bağlandı: sahip "iletişim epostası zorunlu olarak gerekiyor ise zorunlu olmalı. kurulumda eposta belirtiyoruz" dedi; engel her planda kalır (ilk kurulum her zaman panelin HTTPS sertifikasını ister ve sertifika yetkilisi yöneticinin adresini iletişim adresi olarak ister; sertifika adımı olmayan tek plan zaten geçerli sertifikası olan bir sunucunun planıdır, o durumda adres kayıtlıdır); ardından adresin ilk verildiği yerde denetlenmesini onayladı ("ok. yap") ([D-021 değişikliği](docs/DECISIONS.tr.md)). **Kurucu yöneticinin e-postasını sertifika iletişim kuralıyla denetler** (`mutationpayload.CanonicalContactEmail`; kurulum planının, sertifika isteğinin ve kendi e-posta değişikliğinin doğrulayıcısı): etkileşimli istemde reddedilen adres (`ali`, `ali@`, `@x.com`, `a b@x.com`, `ali@localhost`) örnekli iki dilli bir satır yazar ve soru yeniden sorulur, değer hiç yazdırılmaz; böyle bir adres içeren kimlik bilgisi dosyası hiçbir şey kurulmadan çalışan yalnız-doğrulama denetiminde reddedilir ve `install.sh` artık dosyaya dokunulmadığını, hiçbir şey kurulmadığını ve neyin düzeltileceğini söyler; yönetici oluşturma komutunun mevcut bir kullanıcı için yeniden çalıştırılması da aynı kurala bağlıdır ve ret hiçbir şeyi değiştirmez. Adres, kendi e-posta değişikliğinin sakladığı gibi doğrulayıcının kanonik biçiminde saklanır. Mevcut kurulumlar etkilenmez (göç yok, yeniden denetim yok; eski geçersiz bir adres için yol Sunucu kurulumu engeli ve "Hesabım’ı aç" olarak kalır). Başka hiçbir yol yönetici oluşturmaz (hesap API'si yönetici hedeflerini reddeder; ekip üyeleri sunucu kurulumunu açamayan müşteri rollü ek kullanıcılardır), bu yüzden ekip üyesi denetimi değişmez; `get.sh` yalnız sabitlerini değiştirir. **Agent, güncelleyici, sürüm kurtarma, arayüz ya da şema değişikliği yok**, bu yüzden gerçek sistem kaydı yok (sahibin 16 Ekim 2026 talimatı); şema 44, göç yok; sürüm sırası 101'den 102'ye geçer. Aday ağaçtaki kanıt: Son ağaçta `CelikPanel-S2-Debian` konuğunda geçti (Panel ve iç paketler, 45 dakika sınırı, CGO kapalı): 64 pakette 7.219 geçti, 44 atlandı, 0 başarısız (2.921 üst düzey test); gofmt ve go vet temiz. `archlinux` konuğunda taze bir klonda sürüm sırası politikası ("101 -> 102; historical bootstrap sequence 101"), indirme portalı, imzalı sürüm manifesti, önyükleme güncellemesi, ilk kurulum imzalı güven, yeni kurulum giriş sınırı ve kurulum yerelleştirme sözleşmeleri geçti; `install.sh` değiştiği için çalıştırılan çevrimdışı sürüm kurtarma düzeneği de geçti (1.109 test, 1 atlandı); Go araç zinciri sözleşmesi `CelikPanel-S2-Debian` konuğunda geçti (yalnız sabitlenmiş 1.26.5 kabul edildiğinden `archlinux` konuğunun Go 1.27'sini tasarım gereği reddeder). Hiçbir test verisinin değişmesi gerekmedi: kabuk ve düzenek verilerindeki her örnek yönetici adresi kuralı zaten geçiyor. Açık: kurulu bir sunucuda ya da gerçek bir ilk kurulumda hiçbir şey ölçülmedi; Beta 1'de sahip temiz ilk kurulum denemesi için iki sunucuyu da silip yeniden kuracak; bu yaklaşan bir kabul adımıdır, yayımlanmış bir iddia değil; sertifika yetkilisi genel olmayan bir alan adındaki adresi yine reddedebilir. Aday kabul değildir; P0.1–P0.5 **kısmi** kalır; hiçbir P0 işi kapanmaz ya da ilerlemez ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.102.tr.md)).
  - *Yayım, 23 Ekim 2026 (UTC).* Sürümü hazırlayan kişi tarafından, sahibin
    kalıcı talimatı uyarınca; kurulu panel güncellemeleri sahibindir. #242
    numaralı çekme isteği `main`'e `085cc400131072f3bcda81b560bfcf98dad47f03`
    olarak birleştirildi; yazarı Mehmet Ömer Efe Çelik <momerefe@gmail.com>
    (commit 2026-10-23T12:08:45+03:00 taşır; bu, manifestin `published_at`
    değeri olan 09:08:45Z'dir). `v0.1.0-alpha.102` ön sürümü
    2026-10-23T09:50:14Z'de yayımlandı. Hazırlayan kişi yayımdan önce denetledi
    (burada bir dosyada kayıtlı değil): arşivler 66.350.990 bayt, SHA-256
    `84d281de4cd983f7fb1c1ab4097ccecdd07397ec99870c053d98afbb07cc2753`; sağlama
    toplamları, manifest, arşiv üyeleri, içerik korumaları ve imza (yayın
    anahtarıyla doğrulandı, SHA-256 `7eadeb0b…c68bb`) denetlendi; `get.sh` 102'yi
    sabitler; `install.sh` etiketinkidir; politika 101'den sonra 102 der; Panel
    ikilisi kurucunun yeni e-posta iletisini taşır. Portal paketi iki kez derlendi
    ve bayt bayt aynı çıktı; terfi aracının kendi açma ve normalleştirme adımı onu
    kabul etti. Hazırlayan kişi portalı yaklaşık 10:02Z'de yayımladı: durum
    `committed`, genel doğrulama 26 istekten 26'sı tamam; yayımdan sonra dışarıdan
    okundu: `releases/latest.txt` v0.1.0-alpha.102 der, `latest.json` sıra 102'yi
    ve `085cc40…` commit'ini gösterir. **Kurulu paneller ve sahibin
    bildirdikleri:** sahip Boston'ı ve Frankfurt'u en son alpha.100'de gözlemledi;
    alpha.101 ve alpha.102 portalda, ve ikisinden birini çalıştırdığı bilinen bir
    kurulu sunucu henüz yok. alpha.99–alpha.101'in bıraktığı açık iş (kurulum
    planının iletişim e-postası) sahibin kararıyla kapandı: zorunlu kalır ve
    kurulumda denetlenir. Yayımdan sonra açık: alpha.102'den hiçbir şey kurulu bir
    sunucuda ya da gerçek bir ilk kurulumda ölçülmedi (sahibin, panelin kendi
    güncelleme ekranından güncelledikten sonraki gözlemi; sahibin Beta 1'de iki
    sunucuyu da temiz yeniden kurması yaklaşan kabul adımıdır, yayımlanmış bir
    iddia değil); paketlerin bir veri kataloğuna taşınıp taşınmayacağı sahibe
    bırakıldı; sertifika yetkilisi genel olmayan bir alan adındaki adresi yine
    reddedebilir. Yayımlanma kabul değildir; hiçbir P0 işi kapanmaz ya da
    ilerlemez; P0.1–P0.5 **kısmi** kalır. Ayrıntı için [sürüm
    notları](docs/RELEASE-NOTES-v0.1.0-alpha.102.tr.md), "Yayım kaydı".
- **v0.1.0-alpha.103 yayımlandı, 23 Ekim 2026 (UTC); henüz hiçbir parçası kurulu bir sunucuda değil.** Aday olarak yazıldı ve yayımlanması için değiştirildi. alpha.102'nin yayım kaydından sonraki `main`'den `fix/alpha103-fresh-update-check` dalında yazıldı (alpha.102 sürüm commit'i `085cc400131072f3bcda81b560bfcf98dad47f03`). Sahibin 23 Ekim 2026'daki iki gözlemi, iki sunucu da alpha.100'de ([D-035 değişikliği](docs/DECISIONS.tr.md)): Frankfurt'ta güncelleme ekranı, alpha.102 yayımdayken, "Check for updates"e basılana kadar 12 saatlik zamanlamanın saklanan sonucu olan alpha.101'i sundu ("güncellemede her zaman en son versiyonu göstermedi … sol alt kısımda 101 nolu güncellemeyi gösterdiğinde ve onu tıkladığımda güncelleme ekranında en son güncelleme görünmesi gerekmez miydi"); sahip ardından Frankfurt'u alpha.102'ye güncelledi. Boston'da alpha.102 güncellemesi meşgul paket yöneticisi yüzünden hiçbir şeyi değiştirmeden durdu ve bu bildirim açıkken güncelleme kartı yalnız kurulu sürümü, Teknik ayrıntılar'ı ve anahtarı gösterdi; kenar çubuğu ve Ayarlar öğesi "Güncelleme var · v0.1.0-alpha.102" diyordu. **Güncelleme ekranı açılınca artık yeniden denetler**: bilinen sonuç on dakikadan eskiyse ve otomatik denetim açıksa yalnız yöneticilere açık yeni bir okuma, `GET /api/v1/panel/update/discovery/refresh`, aynı keşfi zamanlamanın atlama ve yazma kurallarıyla, 50 saniyeyle sınırlı ve zamanlama ve düğmeyle aynı anda tek sürüm denetimi olarak çalıştırır; kart bekleyişi bilinen teklifi koruyarak ve Başlat'ı tutarak gösterir, ardından en yeni sürümü gösterir; kenar çubuğu, Ayarlar öğesi ve Pano satırı onu izler; başarısız, atlanan, yanıtsız ya da okunamayan denetim teklifi yaşı ve nedeniyle korur (HTTP hatası ya da okunamayan yanıt, zamanında gelmeyen yanıttan ayrı söylenir); tamamlanan açılış denetimi tarayıcı ayrılsa da saklanır ve zamanlama başka bir denetimin hemen ardından yeniden okumaz; otomatik denetim kapalıyken hiçbir yere sorulmaz ve teklifin yaşı gösterilir. **Durdurulan bir güncelleme kartı boş bırakmaz**: boş kartın nedeni, kartın tarayıcının güncelleme kilidi tutulurken durum satırını, teklifi, önceki denemeyi ve hazırlık okumasını gizlemesiydi; onaylanmayı bekleyen başarısız bir sonuç da bu kilidi tutar; sağlayıcı artık isteğin hiçbir şeyi değiştirmeden ya da doğrulanarak geri dönerek bittiğini söyler, kart da teklifi, nedeniyle denemeyi, paket yöneticisinin durumunu ("hâlâ meşgul" / "işini bitirdi") ve en üstte Başlat'ın bildirimin kapanmasını beklediğini gösterir; bildirim kapanınca, bilinen sonuç on dakikadan eskiyse kart yeniden denetler, böylece sunucunun değişmiş diye reddedeceği bir sürümü sunmaz (bağımsız inceleme). Kilit, başlatma işleyicisinin tam hedefi yeniden denetlemesi, Agent ve güncelleyici değişmedi. **Agent, güncelleyici, sürüm kurtarma ya da şema değişikliği yok**, bu yüzden gerçek sistem kaydı yok (sahibin 16 Ekim 2026 talimatı); şema 44, geçiş yok; sürüm sırası 102'den 103'e geçer. Aday ağaçtaki kanıt: açılış denetimi (eski sonuç yeniden denetlenir, on dakika içindeki taze sonuç denetlenmez, otomatik denetim kapalıyken Agent çağrısı yapılmaz, bir güncelleme kabul edilmişken ya da sunucu kilidi tutulurken denetim yapılmaz, meşgul paket yöneticisi onu tutmaz, başarısız denetim teklifi korur, yanıt vermeyen Agent atlama sayılır, beklerken biten istek hiçbir şey saklamaz, düğme, açılışlar ve zamanlama arasında aynı anda tek sürüm denetimi, yalnız yöneticiler, lisans kilidinde okunabilir); son Go ağacında `CelikPanel-S2-Debian` konuğunda geçti (Panel ve iç paketler, 45 dakika sınırı, CGO kapalı): 7.229 geçti, 44 atlandı, 0 başarısız (2.973 üst düzey test), başarısız paket yok; gofmt ve go vet temiz; web 1.757 test geçti ve derleme bütçeleri içinde; tarayıcı 26. grup (40 durum, EN/TR, açık/koyu, 1440/390; bakıldı, düzeltildi, yeniden bakıldı); `archlinux` konuğunda temiz bir kopyada çevrimdışı sürüm kurtarma düzeneği (1.109 test, 1 atlandı) ile sürüm sırası ("102 -> 103"), indirme portalı ve imzalı manifest sözleşmeleri geçti. Açık: kurulu bir sunucuda hiçbir şey ölçülmedi; açılış denetimi gerçek bir Agent'a ya da gerçek sürüm sunucusuna karşı çalışmadı; durdurulan güncellemenin bildirimi açıkken köşe bildirimi geniş ekranda kartın bir kısmını hâlâ örter. Aday kabul değildir; P0.1–P0.5 **kısmi** kalır; hiçbir P0 işi kapanmaz ya da ilerlemez ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.103.tr.md)).
  - *Yayım, 23 Ekim 2026 (UTC).* Sürümü hazırlayan kişi tarafından, sahibin
    kalıcı talimatı uyarınca; kurulu panel güncellemeleri sahibindir. #244
    numaralı çekme isteği `main`'e `f780d5f08d0f295fbf7d249a853d9c130cd28779`
    olarak birleştirildi; yazarı Mehmet Ömer Efe Çelik <momerefe@gmail.com>
    (commit 2026-10-23T16:23:04+03:00 taşır; bu, manifestin `published_at`
    değeri olan 13:23:04Z'dir). `v0.1.0-alpha.103` ön sürümü
    2026-10-23T14:08:46Z'de yayımlandı. Çekme isteğinden önce adayın bağımsız bir
    incelemesi bir zorunlu düzeltme (açık bir durdurma bildirimi, sayfa yenilemeleri
    boyunca açılış denetimini devre dışı bırakıyordu) ve daha küçük bulgular
    buldu; hepsi düzeltildi; sürüm notlarında kaydedilen eksikler ve Dayanıklılık sözleşmesi girdisindeki üç eksik kayıtlı kalır.
    Hazırlayan kişi yayımdan önce denetledi (burada bir dosyada kayıtlı değil):
    arşivler 66.351.430 bayt, SHA-256
    `8a065499b59764cbefbdbe1dc16cfe754b240d865f00191484f75ec2e4ae9a00`; sağlama
    toplamları, manifest, arşiv üyeleri, içerik korumaları ve imza (yayın
    anahtarıyla doğrulandı, SHA-256 `7eadeb0b…c68bb`) denetlendi; `get.sh` 103'ü
    sabitler; `install.sh` etiketinkidir; politika 102'den sonra 103 der; Panel
    ikilisi yeni açılış denetimi yolunu taşır; arayüz paketi `app-DVVjTxvw.js`.
    Portal paketi iki kez derlendi ve bayt bayt aynı çıktı; terfi aracının kendi
    açma ve normalleştirme adımı onu kabul etti. Hazırlayan kişi portalı yaklaşık
    14:17Z'de yayımladı: durum `committed`, genel doğrulama 26 istekten 26'sı
    tamam; yayımdan sonra dışarıdan okundu: `releases/latest.txt`
    v0.1.0-alpha.103 der, `latest.json` sıra 103'ü ve `f780d5f…` commit'ini
    gösterir. **Kurulu paneller ve sahibin bildirdikleri:** sahibin 23 Ekim
    2026 tarihli ekran görüntülerine göre Frankfurt'u sahip alpha.100'den
    alpha.102'ye başarıyla güncelledi (alpha.103'e yol açan eski alpha.101
    teklifinden sonra); Boston'ın alpha.102 güncellemesi paket yöneticisi meşgul
    olduğu için hiçbir şey değişmeden durdu ve Boston bilindiği kadarıyla hâlâ
    alpha.100'de. alpha.103'ü çalıştırdığı bilinen bir kurulu sunucu yok. Yayımdan
    sonra açık: sürüm notlarındaki bilinen eksikler (Dayanıklılık sözleşmesi girdisinde kaydedilen üç eksik); sahibin, panelin kendi
    güncelleme ekranından güncelledikten sonraki alpha.103 gözlemi (Boston'ın
    yeniden denemesi dahil); alpha.103'ten hiçbir şey kurulu bir sunucuda ya da
    gerçek sürüm sunucusuna karşı ölçülmedi; sahibin Beta 1'de iki sunucuyu da
    temiz yeniden kurması yaklaşan kabul adımıdır, yayımlanmış bir iddia değil;
    paketlerin bir veri kataloğuna taşınıp taşınmayacağı sahibe bırakıldı.
    Yayımlanma kabul değildir; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5
    **kısmi** kalır. Ayrıntı için [sürüm
    notları](docs/RELEASE-NOTES-v0.1.0-alpha.103.tr.md), "Yayım kaydı".

- **v0.1.0-alpha.104 23 Ekim 2026'da (UTC) yayımlandı: sürüm commit'i `98c4750b4`, GitHub ön sürümü 22:03:19Z, yapıtlar ve imza doğrulanıp dış denetim geçtikten (26/26) sonra indirme portalı yaklaşık 22:10Z; hiçbir parçası henüz kurulu bir sunucuda değil.** alpha.103'ün yayım kaydından sonraki `main`'den `fix/alpha104-safe-removal` dalında yazıldı (alpha.103 sürüm commit'i `f780d5f08d0f295fbf7d249a853d9c130cd28779`). Sahibin 23 Ekim 2026'da Frankfurt'taki olayı (Debian 13, alpha.103; [D-037 değişikliği](docs/DECISIONS.tr.md)): sürüm listesinden PHP-FPM 8.4'ü kaldırmak (pencere yalnız site denetimi söz vermişti) `apt-get purge -y --auto-remove` üzerinden phpMyAdmin'i, dağıtımın PHP paketlerini ve yaklaşık 35 kütüphaneyi de sildi ve PHP 8.4'ten sunulan web postası ile phpPgAdmin'i durdurdu. Sahip her düzeltmenin bu sürümde çıkmasına karar verdi. **Bir kaldırma adını söylemediği hiçbir şeyi kaldırmaz:** her paket kaldırma (apt ve pacman; DNF erişilmez kalır), hiçbir unit durdurulmadan önce paket yöneticisinin kendi benzetimiyle planlanır; beklenen küme adı söylenen paketler, kaldırılan sürümün paketleri ve yalnız bu kaldırmanın kullanılmaz bıraktıklarıdır; başka her şey (başka bir bileşenin paketi, bileşenin kendi dağıtım paketi, başka bir ters bağımlılık, bir kurulum) kaldırmayı adıyla reddeder; gerçek kaldırma, aynı benzetim bir kez daha yapıldıktan sonra benzetimi yapılan tam listeyi tek paket kilidi altında çalıştırır. **Her PHP aracı sahibin seçtiği PHP sürümünde çalışır:** web postası, phpMyAdmin ve phpPgAdmin nginx satırlarının adını verdiği sürüme bağlıdır (sahibin değişikliği kazanır), her yeniden yapılandırmada orada tutulur (alfabetik "en yeni soket" seçimi kalktı), yalnız aracın Yönet penceresinden, eklentileri sağlanarak, nginx denetlenip yeniden yüklenerek ve aracın kendi soketinden bir kanıtla (CelikPanel'in sürüm ve eklenti denetimi, sonra aracın sayfası) ya da bayt bayt geri almayla taşınır. Kaldırma pencereleri benzetimin yanıtını, ek kaybı sonraki adımla, bir sürümdeki araçları ve siteleri adlandırır ve yalnız araçlar engelse "… sürümüne taşı, sonra kaldır" sunar; sürüm listesi her sürümü kimin kullandığını söyler; PHP'si eksik araç "Hazır değil" der; Debian 13'te phpMyAdmin 5.2.2 okunur. Agent kaldırma yolu değişti, bu yüzden gerçek sistem kaydı yapıldı: atılabilir bir Debian 13 sanal makinesi Frankfurt kaldırmasını phpmyadmin ve phppgadmin adıyla reddetti, temiz bir kaldırmada tam olarak benzetim listesini kaldırdı, phpPgAdmin'i kanıtla PHP 8.5'e taşıdı ve kanıtı başarısız olan bir taşımayı geri aldı ([kanıt](deploy/e2e/removal-safety/alpha104-debian13-20261023/README.md)). Şema 44, geçiş yok; sıra 103'ten 104'e. Aday ağaçtaki kanıt: Agent 4.702 geçti, 29 atlandı, 0 başarısız (temiz bağlama ad alanı); Panel ve iç paketler 7.238 geçti, 44 atlandı, 0 başarısız; web 1.772 geçti ve derleme bütçeleri içinde; tarayıcı 27. grup (88 ekran görüntüsü; bakıldı, düzeltildi, yeniden bakıldı); `archlinux` içinde temiz bir klonda sıra, portal ve bildirim sözleşmeleri ile çevrimdışı sürüm kurtarma düzeneği (1.109 test, 1 atlandı). Açık: kurulu bir sunucuda hiçbir şey ölçülmedi; pacman yalnız bileşen testleriyle; Roundcube'un taşınması sanal makinede koşturulmadı; taramanın "hazır değil" durumu soketin varlığına dayanır; kaldırma yolu istek kimliğiyle korunmaz. Aday kabul değildir; P0.1–P0.5 **kısmi** kalır; hiçbir P0 işi kapanmaz ya da ilerlemez ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.104.tr.md)).

- **v0.1.0-alpha.105 24 Ekim 2026'de (UTC) yayımlandı: sürüm commit'i `0a51195cd`, GitHub ön sürümü 09:38:34Z, yapıtlar ve imza doğrulanıp dış denetim geçtikten (26/26) sonra indirme portalı yaklaşık 09:45Z; hiçbir parçası henüz kurulu bir sunucuda değil.** alpha.104'ün yayım kaydından sonraki `main`'den `feat/alpha105-bundle-versions` dalında yazıldı (alpha.104 sürüm commit'i `98c4750b4a5d4ad67447468bcfdde3a3b848465a`). Sahip, paketlerin sürümleri nasıl seçtiğini ve uyumu zorlamaları gerekip gerekmediğini sordu ve ilkeyi hatırlattı: **öner, uyar, asla dayatma** ([D-034 değişikliği](docs/DECISIONS.tr.md), 24 Ekim 2026). Paket penceresi her parçanın sürümünü gösterir ("8.4 · dağıtımın sürümü · önerilen"); **Değiştir** o parçanın kendi kurulumunun sunduklarını listeler (üreticinin PHP deposu, PGDG; yeni depo yok); kurulu parçalar kendi sürümlerini korur; seçilen PHP paketin veritabanı aracını taşır ("PHP 8.3 üzerinde çalışır"). Çalışamayacak bir PHP hiçbir şey değişmeden reddedilir; sınanmamış ya da eski bir PHP uyarıdır. phpMyAdmin, phpPgAdmin ve Roundcube ilk kurulumda kanıtlanır; geçemezse doğrulanmış taşımayla eklentileri olan kurulu başka bir PHP'ye geçer, olmazsa nedeniyle "Hazır değil"; bir onarım kanıtlanır ama asla taşınmaz. Paket yöneticisinin kendi benzetimi bir kurulumun istenenin ötesinde ne getireceğini (başka bir PHP, Apache, başka bir bileşen, bir veritabanı sunucusu) söyler; paket ve bileşen kurulum pencereleri sahip onaylayana kadar Kur'u tutar, sunucu kurmadan hemen önce paket kilidi altında yeniden denetler ve onaylanmamış dikkat çeken bir paketi reddeder; okunamayan denetim "denetlenemedi" der. Agent kurulum yolu değişti, bu yüzden atılabilir bir Debian 13 sanal makinesinde gerçek sistem kaydı yapıldı: PHP 8.3 üzerinde tek başına phpMyAdmin onaysız reddedildi ve hiçbir şey kurulmadı, PHP 8.3 paketi başka PHP olmadan kuruldu ve kanıtlandı, bir ilk kurulum kanıtı 8.3'ten 8.4'e geçti ([kanıt](deploy/e2e/bundle-versions/alpha105-debian13-20261024/README.md)). Şema 44, geçiş yok; sıra 104'ten 105'e; güncelleyici değişmedi, bu yüzden sürüm kurtarma düzeneği koşturulmadı. CI: "Panel race — Server setup" parçası "(1/2)" ve "(2/2)" olarak bölündü. Aday ağacındaki kanıt: Agent 4723 geçti, 29 atlandı (temiz bir bağlama ad alanında); Panel ve iç paketler 7243 geçti, 44 atlandı; web 1796 geçti; üretim derlemesi bütçelerinin içinde. Açık: kurulu bir sunucuda hiçbir şey ölçülmedi; pacman önizlemesi yalnız bileşen testleriyle; posta profili, Sunucu kurulumu, ek PHP sürümü ve Onar kurulumları onayın kapsamında değil. Aday kabul değildir; P0.1–P0.5 **kısmi** kalır; hiçbir P0 işi kapanmaz ya da ilerlemez ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.105.tr.md)).
- **v0.1.0-alpha.106 24 Ekim 2026'de (UTC) yayımlandı: sürüm commit'i `a8f90616f`, GitHub ön sürümü 12:36:00Z, yapıtlar ve imza doğrulanıp dış denetim geçtikten (26/26) sonra indirme portalı yaklaşık 12:40Z; hiçbir parçası henüz kurulu bir sunucuda değil.** alpha.105'in yayım kaydından sonraki `main`'den `fix/alpha106-clear-removal` dalında yazıldı (alpha.105 sürüm commit'i `0a51195cd294be5f009f2a2b72e1dd372094e524`). Frankfurt'ta (alpha.105) sahip 8.6, 8.5 ve 8.4 kuruluyken PHP-FPM satırının kaldır düğmesine bastı ve hangi sürümün kaldırılacağını sordu; Panel haklı olarak reddetti, ama ret listenin ortasında "tam olarak şu 80 paketi kaldırır" cümlesinin yanındaydı ([D-037 değişikliği](docs/DECISIONS.tr.md), 24 Ekim 2026). Birden çok sürümü olan çalışma ortamı artık önce **hangi sürüm** olduğunu sorar (her birini kimin kullandığı; "Tüm sürümler" ayrı); tek sürümde başlık onu adlandırır. Her kaldırma penceresi yanıtla başlar ("PHP-FPM şu an kaldırılamaz"), nedenler her biri bir kez, bağlantılarla **Ne yapabilirsiniz** (önce adı geçen bileşeni kaldırmak, siteleri taşımak, tutmak) ve teknik kısım **Ayrıntılar** altında; reddedilen kaldırma Kapat ve görünür biçimde kullanılamaz "Kaldırılamaz" sunar. Bileşen sayfalarının metni kendi katalog parçasına taşındı (Bileşenler parçası boyut tavanını aşmıştı). Yalnız web: Agent ya da Panel değişikliği yok, sıra 106, şema 44. Web 1805 geçti; üretim derlemesi bütçelerinin içinde; hiçbir Go paketi değişmedi. Kurulu bir sunucuda ölçülmedi.
- **v0.1.0-alpha.107 24 Ekim 2026'de (UTC) yayımlandı: sürüm commit'i `2e68e6039`, GitHub ön sürümü 21:06:26Z, yapıtlar ve imza doğrulanıp dış denetim geçtikten (26/26) sonra indirme portalı yaklaşık 21:13Z; hiçbir parçası henüz kurulu bir sunucuda değil.** D-038 kaydından sonraki `main`'den `feat/alpha107-d038` dalında yazıldı (alpha.106 sürüm commit'i `a8f90616f6472300fe6bc29868fa962247da51ad`). Sahip, güvenlik yamalarının zorlanması gerekip gerekmediğini ve tek bir eski sürümün bütün sunucuyu riske sokup sokmadığını sordu ve her bileşen için tek bir ilkeyi onayladı ([D-038](docs/DECISIONS.tr.md)); `main`'in salt-okur denetimi on iki açık buldu ve sahip bunların tek sürümde kapatılmasını onayladı ([D-038 değişikliği](docs/DECISIONS.tr.md)). **Üretici depoları sahibi tarafından sınırlanabilir:** depo kartı planı gösterir (tam apt kural metni ve SHA-256'sı, üreticiyi izlemeye devam eden paketler, `apt upgrade` farkı) ve onaylanınca yalnız o metni yazar; hiçbir şey kendiliğinden sınırlamaz ve sahibin sildiği bir kural asla yeniden yazılmaz. Bir dağıtım paketinin yerine geçecek bir kurulum adıyla reddedilir, yalnız üreticinin sağladığı bir sürümün ortak paketi (`php-common`, `libpq5`) adlandırılır ve onaylanır ve yalın bir kurulum dağıtımın tam varsayılanını alır (`php8.4-fpm`, `postgresql-17`). **Güvenlik → Güvenlik güncellemeleri** işletim sisteminin otomatik güncellemelerini, bekleyen güncellemeleri, kapsamadıkları üretici kaynaklarını ve onların dışında kalanları okur; sınırlanmış kaynakları ekleyen, onaylanmış tek bir ek dosya yazar. **Veri korunur:** PostgreSQL ve MariaDB kaldırılır, purge edilmez. **Paket yöneticisinin dışında:** Roundcube imza, arşiv, atomik değiştirme, kanıt ve geri almayla güncellenir; Node.js yama bildirimleri site başına taşımalarla gelir, kanıtlanır ya da geri konur. Yeniden başlatmalar ve yeniden açılış (Bakım), onaylarıyla tarihli bir destek tablosu, sitenin kendi kullanıcısıyla çalışan yeni Node.js uygulamaları, denetim ayrıntıları (şema 45), depo kartı ve bir işletim sistemi yükseltmesinden sonra salt-okur denetimiyle desteklenen işletim sistemi listesi (Sunucu kurulumu). Agent depo, paket ve kurulum yolları değişti, bu yüzden atılabilir bir Debian 13 sanal makinesinde gerçek sistem kaydı ve sürüm incelemesinden sonra sahibin sınırlaması için ikinci, kısa bir deneme yapıldı; önceki üç deneme bu sürümde düzeltilen üç kusur buldu ([kanıt](deploy/e2e/d038/alpha107-debian13-20261024/README.md)). Şema 44'ten 45'e (geçiş 045, ekleyici); sıra 107. Aday ağacındaki kanıt: Agent 4771 geçti, 29 atlandı (temiz bağlama ad alanı); Panel ve iç paketler 7925 geçti, 45 atlandı, 0 başarısız; web 1844 geçti ve üretim derlemesi bütçelerinin içinde; tarayıcı grubu 30. Açık: kurulu bir sunucuda hiçbir şey ölçülmedi; pacman ve DNF bileşen testleriyle; D-038 değişikliğinin kalan olarak saydığı maddeler. Aday kabul değildir; P0.1–P0.5 **kısmi** kalır; hiçbir P0 işi kapanmaz ya da ilerlemez ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.107.tr.md)).
- **v0.1.0-alpha.108 25 Ekim 2026'de (UTC) yayımlandı: sürüm commit'i `f99ae9f3e`, GitHub ön sürümü 18:26:34Z, yapıtlar ve imza doğrulanıp dış denetim geçtikten (26/26) sonra indirme portalı yaklaşık 18:35Z; hiçbir parçası henüz kurulu bir sunucuda değil.** alpha.107'nin yayım kaydından sonraki `main`'den `feat/alpha108-safe-lanes` dalında yazıldı (alpha.107 sürüm commit'i `2e68e6039e5d21160c28944ad9fd74b83747ec4d`). Boston ve Frankfurt'u alpha.107'ye güncelledikten sonra sahip, güvenlik ve stabilitenin her zaman özgürlükten önce geldiğine ve PostgreSQL ana sürümlerinin yerinde yükseltilmek yerine yan yana çalışacağına karar verdi ([D-038 değişikliği](docs/DECISIONS.tr.md), 25 Ekim 2026). **İki yol:** varsayılan olarak işletim sisteminin paketleri, yalnız bir üreticinin getirdiği sürümler kilitli olarak ve kimin yamaladığıyla listelenir; Sury ya da PGDG yalnız, sınırlamayı, kaynağın otomatik güncellemelerdeki yerini ve kaynak satırını bu sırayla yazan, gösterilen ve onaylanan tek bir işlemle açılır (otomatik güncellemeler kapalıyken reddedilir); zaten açık bir depo eksik adımlarını tek bir **Tamamla…** ile gösterir, Güvenlik güncellemeleri üzerinden de; müşteriler hiçbir zaman depo açamaz; kapatmak hiçbir şeyi kaldırmaz ve ondan gelenleri artık güncellenmiyor diye işaretler; panelin PHP araçları dağıtımın PHP'sinde kalır. **Yan yana PostgreSQL:** portlarıyla kümeler, gösterilen portta başka bir ana sürüm, kanıtlı ve geri almalı port değişiklikleri, tablo başına satır sayısı kanıtlı veritabanı taşımaları ve ayrı geçiş ve bırakma adımları, bir küme veritabanı tuttuğu sürece reddedilen ana sürüm kaldırma (şema 46). **Sahibin bulguları:** her kurulum yolu önizlemeyi gösterir (sürüm listesi ve Onar göstermiyordu); Boston'un phpPgAdmin kanıtı Agent'ın umask'inde başarısız oldu (Yeniden denetle ile onarılır; "çalışmıyor" yalnız öyleyse); aynı sürümde bir PHP seçimi yalnız kanıtlar; Sury anahtarının bitişi en yeni kendi imzasınınkidir; yerleşim düzeltmeleri, daralan bir kenar çubuğu, doğrudan bir web postası Güncelle'si, sahip komutlarında `sudo`. **Kalan D-038 maddeleri:** müşterilere sunulan sürümler, denendi işaretleri, bir kaldırmadan önce sistemin kendi izleri. Agent depo, kurulum, PHP aracı ve PostgreSQL yolları değişti, bu yüzden saklanan temel imajdan atılabilir bir Debian 13 sanal makinesinde gerçek sistem kaydı yapıldı; ilk denemesi kümesiz kurulan bir PGDG ana sürümünü buldu, bu sürümde düzeltildi ([kanıt](deploy/e2e/d038/alpha108-debian13-20261025/README.md)). Şema 45'ten 46'ya (geçiş 046, ekleyici); sıra 108. Aday ağacındaki kanıt: Agent 4822 geçti, 29 atlandı (temiz bağlama ad alanı); Panel ve iç paketler 7945 geçti, 45 atlandı, 0 başarısız; web 1906 geçti ve üretim derlemesi bütçelerinin içinde; tarayıcı grubu 31. Açık: kurulu bir sunucuda hiçbir şey ölçülmedi; Ubuntu 24.04 sanal makine denemesi yok; pacman ve DNF'nin üretici yolu yok. Aday kabul değildir; P0.1–P0.5 **kısmi** kalır; hiçbir P0 işi kapanmaz ya da ilerlemez ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.108.tr.md)).
- **v0.1.0-alpha.109 25 Ekim 2026'de (UTC) yayımlandı: sürüm commit'i `c7a05c7dc`, GitHub ön sürümü 23:46:32Z, yapıtlar ve imza doğrulanıp dış denetim geçtikten (26/26) sonra indirme portalı yaklaşık 23:52Z; hiçbir parçası henüz kurulu bir sunucuda değil.** alpha.108'in yayım kaydından sonraki `main`'den `fix/alpha109-webmail-update` dalında yazıldı (sürüm commit'i `f99ae9f3ec045ea45c7eada690d052c0767848f5`). Frankfurt'un Roundcube 1.6.20 güncellemesi geri alındı; eski bir sürümün yazdığı web postası yapılandırmasında CelikPanel'in PHP denetimi için konum yoktu (HTTP 404): denetim ve konumu artık bir güncellemeden ya da kanıttan önce, yalnız CelikPanel'in kendi biçiminde yerine konur. Güncelleme sunucuda kalıcı bir işlemdir (yeniden yüklenince yeniden bağlanır, asla iki kez gönderilmez, panel yeniden başlarsa salt okunarak uzlaştırılır) ve sonucu satırda kalır. Panelin kendi adresindeki web postası panelin sıkı betik kuralını korur; arayüzü orada tasarım gereği çizilmez, kendi adresini bekler (sonraki adım) ve Web postasını aç henüz sunulmaz. Kurulum onayları gruplu liste. Şema değişmez (46); sıra 109. Aday ağaçtaki kanıt: Agent 4828 geçti, 29 atlandı (temiz bağlama ad alanı; `nobody` olarak da); Panel 3448 geçti, 6 atlandı; iç paketler geçer; web 1921 geçti; atılabilir bir Debian 13 sanal makinesinde gerçek sistem denemesi Frankfurt'un 404'ünü yeniden üretti ve güncellemeyi kanıtladı ([kanıt](deploy/e2e/d038/alpha109-debian13-20261026/README.md)); tarayıcı grubu 32. Açık: kurulu bir sunucuda hiçbir şey ölçülmedi; Ubuntu sanal makine denemesi yok; yarış bölümleri CI'da. Aday kabul değildir; P0.1–P0.5 **kısmi** kalır; hiçbir P0 işi kapanmaz ya da ilerlemez ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.109.tr.md)).
- **v0.1.0-alpha.110 26 Ekim 2026'de (UTC) yayımlandı: sürüm commit'i `3abeb40d1`, GitHub ön sürümü 04:52:06Z, yapıtlar ve imza doğrulanıp dış denetim geçtikten (26/26) sonra indirme portalı yaklaşık 04:58Z; hiçbir parçası henüz kurulu bir sunucuda değil.** alpha.109'un sürüm commit'i `c7a05c7dc04cd133528e9aa4b67f21c0132369cb` üzerindeki `main`'den `feat/alpha110-webmail-origin` dalında yazıldı. Web postası panelin kökeninden ayrılır; orada Roundcube'da çalışan bir betik panelin API'sini oturum açmış yönetici olarak çağırabilirdi (sahip onayı 26 Ekim 2026, [D-038 değişikliği](docs/DECISIONS.tr.md)): yöneticinin seçtiği sunucu başına bir **web postası adresi** (sunucu öneki gerekmez; posta sunucusu adı önerilir), genel DNS ve güvenlik duvarına karşı salt okunur denetlenir (eklenecek kayıt; bölge bu paneldeyse bölgenin kendi düzenleyicisiyle eklenir; başka yeri gösteren ad beklenen ve gerçek adreslerle reddedilir), sonra tek onaylı işlem: certbot sertifikası (nginx üzerinden HTTP-01, işletim sisteminin zamanlayıcısıyla yenilenir) ve Roundcube'u bağlı PHP-FPM'iyle, kendi kuralıyla sunan tek yerel nginx dosyası; ad üzerinden HTTPS ile kanıtlanır, hatada eski haline döner (sertifika kalır). Panelin `/webmail/` yolu yalnız oraya yönlendirir; Roundcube vekili kaldırıldı; bağlantılar yalnız adrese döner. Web postası panel dururken de yanıt verir (D-022). Şema değişikliği yok (46); sıra 110. Aday ağaçta kanıt: Ajan 4840 geçti, 29 atlandı (`nobody` olarak da); Panel 3450 geçti, 6 atlandı; iç paketler geçer; web 1947 geçti; atılabilir Debian 13 sanal makinesinde atılabilir test CA'sıyla gerçek sistem koşusu ([kanıt](deploy/e2e/d038/alpha110-debian13-20261026/README.md)); tarayıcı grubu 33. Açık: kurulu bir sunucuda hiçbir şey ölçülmedi; Ubuntu sanal makine denemesi yok; gerçek CA yok; yarış parçaları CI'da; birden çok sunucu için tek adres ve müşterilerin `webmail.<alanadı>` adları yapılmadı. Aday kabul değildir; P0.1–P0.5 **kısmi** kalır; hiçbir P0 işi kapanmaz ya da ilerlemez ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.110.tr.md)).
- **v0.1.0-alpha.111 29 Ekim 2026'de (UTC) yayımlandı: sürüm commit'i `34786df48`, GitHub ön sürümü 11:33:42Z, yapıtlar ve imza doğrulanıp dış denetim geçtikten (26/26) sonra indirme portalı yaklaşık 11:44Z; hiçbir parçası henüz kurulu bir sunucuda değil.** alpha.110'un yayın kaydı (`79059a644`; sürüm commit'i `3abeb40d137e2664988a2a3735f2a44361f5774b`) üzerindeki `main`'den `feat/setup-wizard-v2` dalında yazıldı. Tek sürüm, alpha.111–alpha.115 olarak planlananları getirir, Beta 1 kurulumu: kurulum sihirbazı v2 (önce ana alan adı, bir ya da iki sunucu, görevler, ana alan adından adlar, DNS'in yeri: ana DNS sunucusu ikisinden biri olabilen sahibin kendi çifti, dış sağlayıcı ya da tek başına bir sunucu); ikinci sunucu kodla katılır (24 karakter, ilk panelin anahtarına sabitli, bir kez gösterilir, 24 saat, adres başına 5 ve toplam 50 yanlış deneme, kaybolan yanıtta tek katılma); var olan kayıtların içe alınması ve posta kayıtları (MX, birleştirilmiş SPF, DMARC, DKIM), açık görev olarak ters DNS; ad sunucuları ve glue için canlı kayıt kuruluşu denetimi (bilinmeyen asla "henüz değil" sayılmaz); tek tablo olarak DNS sayfası (`GET /api/v1/dns/overview`, Postayı taşı, ilk site); sunucular arasındaki kurulum bağlantısı (sabitli anahtar, anahtarlı özetler ve mühürlü gizli değerler, yedek hazır olduğunu bildirene kadar kalır, görevle adlandıran metinler); DNS'ten sonra posta, tek posta alıcısı (`server_setup_peer_mail_both`); açılmakta ya da meşgul olan sunucu ve sertifika yetkilisinin gerisinde kalan saat için beklemeler; sahibin yerel DNS değişikliği korunur ve bildirilir. Önceki alfa kurulumlarından yükseltme yolu vaat edilmez: test sunucuları yeniden kurulur (temiz işletim sistemi, müşteri kurulum komutu, ilk sunucuda sihirbaz, ikincide katılma kodu, kayıt kuruluşunda NS ve glue). Şema değişikliği yok (46); sıra 111. Aday ağaçta kanıt: Ajan 4870 geçti, 29 atlandı, ortamdan gelen bilinen bir hata (`TestTheReal1620ArchiveVerifiesWithThePinnedKey`); Panel 3601 geçti, 6 atlandı; iç paketler geçer; web 1980 geçti; bir laboratuvar ağında atılabilir sanal makinelerde temiz kurulumdan dört koşu ([birinci](deploy/e2e/dns-pair-acceptance/evidence/beta1-20261029/SUMMARY.md), [ikinci](deploy/e2e/dns-pair-acceptance/evidence/beta1b-20261029/SUMMARY.md), [üçüncü](deploy/e2e/dns-pair-acceptance/evidence/beta1c-20261029/SUMMARY.md), [dördüncü](deploy/e2e/dns-pair-acceptance/evidence/beta1d-20261029/SUMMARY.md)): adayın ürün kodu `68a9915a0` üzerindeki dördüncüsü iki sunuculu iki düzeni de uçtan uca hazır duruma getirdi; yeniden başlatmalar sürdü, hiçbir şey iki kez yapılmadı. Açık: kaynak denetimi yalnız IPv4; bağlantısını yitiren ikinci sunucu yeni kodla yeniden katılır; sahibin yerel DNS değişikliğinden sonra devralma ya da geri verme yok; kurulumdan sonra ve kurtarmada PowerDNS kaynağı yalnız sürüm kuralıyla; "ikinci sunucuyu sonra ekle" ve "Ana DNS'i taşı" yok; iki sunucuda posta reddedilir; meşgul diye reddedilen sürdürülmüş kurulum doğrulanmış hatadır; posta adımında saatin geri atlaması onu düşürebilir (Planı düzenle kurtarır); gerçek sistemde ölçülmedi: lisans davranışı, koşu ortasında meşgul bekleme, büyük saat kaymasında posta sertifikası, yalın 401 bağlantı reddi, IPv6 ve ters DNS; kurulu bir sunucuda hiçbir şey ölçülmedi; yarış parçaları CI'da. Aday kabul değildir; P0.1–P0.5 **kısmi** kalır; hiçbir P0 işi kapanmaz ya da ilerlemez ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.111.tr.md)).

### Son DNS sonuçları ve sınırları

- [Güncel kaynakla BIND/PowerDNS gerçek sunucu denemesi](deploy/e2e/dns-kill-matrix/NATIVE-BIND-PDNS-CURRENT-SOURCE-SMOKE-20260927.md), Debian üzerinde yönetilen BIND'den Arch üzerinde panelsiz PowerDNS'e ilk aktarımı doğruladı. SOA, NS ve seçili A yanıtları UDP/TCP üzerinden iki konuk yeniden açılmadan önce ve sonra eşleşti; gerçek Panel ve Agent birimleri kapalı kaldı. Paket yerel ve imzasızdı. Sonraki kayıt değişiklikleri, ters topoloji, kurulu sunucular ve güncelleme kurtarması bu denemede doğrulanmadı; P0.4/P0.5 açık.
- [Geçici PowerDNS birincil/BIND ikincil gerçek DNS denemesinde](deploy/e2e/dns-kill-matrix/evidence/pdns-master-bind-20260928/contract.json), Debian PowerDNS 4.9.17 üzerinde `MASTER` üye ve katalog, panelsiz Arch BIND'e aktarıldı; iki taraf UDP/TCP'de aynı SOA/A yanıtlarını verdi. Ayrı [yerel geçiş ölçümü](deploy/e2e/dns-kill-matrix/evidence/pdns-native-transform-20260927/contract.json), PowerDNS'in SOA/seri, `CATALOG-HASH`, WAL/SHM ve farklı katalog PTR adını ürettiğini gösterdi. Üreticiye göre AXFR ayrıştırıcısının odak testleri var; ürün geçişi, yeniden açılış ve bağımsız geri alma denenmedi. Eşlenik birincil kurulum kapısı kapalı.
- DNS çiftinde PowerDNS birincil yolu, Agent değişikliği başlamadan kurulumda ve motor ön izlemesinde engelleniyor. [Başarısız yerel denemede](deploy/e2e/dns-kill-matrix/NATIVE-PDNS-BIND-PEER-STAGE2-20260927.md) PowerDNS üretici kataloğu değişmiş bulundu; [PowerDNS belgesi](https://doc.powerdns.com/authoritative/catalog.html) otomatik seri artışını açıklıyor. V1 bu canlı hedefi veya güvenli geri almayı kanıtlayamıyor. V3 durum/sahiplik ve işlem günlüğü kodu ile başlangıç öncesi korumalı geri alma eklendi. Kullanıcının onayladığı tamamlanmış günlük arşivleme kaynak kodda uygulandı; arşivin kalıcı yazılması ve etkin kaydın kaldırılması için kesinti testleri var. Aynı işleme bağlı Agent aracılı başlangıç sonrası ileri kurtarmanın kontrol noktası ve sahip değişikliği odaklı paket testleri var; ürünün gerçek kesinti ve yeniden açılış kabulü açık. Hedef Agent v3 okuyucusunu açıkça bildirmedikçe (`pdns-native-catalog-v3`, alpha.114) ya da bu kanıtı yazan alpha.113'ün tam Agent'ı olmadıkça V3 kanıtında uygulama değişimi reddedilir; eski kanıt politikası işareti tek başına yetmez (alpha.114 E7); güvenlik kapısı kapalı ve P0.4/P0.5 açık.
- [Yeni PowerDNS birincil V3 gerçek sistem kesinti denemesinde](deploy/e2e/dns-kill-matrix/evidence/pdns-v3-native-20260928/README.md) başlangıçta yapılandırılmamış Debian birincil ve panelsiz Arch BIND ikincil kullanıldı. `target-enable-intent` kesintisinden sonra ayrı sürecin aynı isteği ilk kurtarma girişiminde tamamladığı işlem defterinde `succeeded` olarak kaydedildi; V3 günlük arşivlendi ve yönetim devre dışıyken birincil yeniden açıldıktan sonra iki uç UDP/TCP üzerinden yetkili yanıt vermeyi sürdürdü. Önceki deneme, Debian PowerDNS SOA adlarını düzeltirken katalog NS içeriğini değiştirmediği için güvenle bilinmiyor durumunda kaldı; sonraki makine uzlaştırması geçmiş hata kaydını korudu. SSH ile başlatılan iki kesinti `255` bildirdi; üçüncü temiz denemede systemd bağımsız olarak `Result=signal`, `ExecMainStatus=9` (SIGKILL) kaydetti ve aynı istek yine ilk kurtarma girişiminde tamamlandı. Kabuk çıkışı `137` iddia edilmiyor. Var olan BIND birincilden PowerDNS geçişi, sahip düzenlemeleri, bağımsız geri alma, diğer kesinti noktaları ve çiftin tüm yaşam döngüsü açık; genel kurulum kapısı ve P0.4/P0.5 kapanmadı.
- [Yeni PowerDNS V3 başlangıç öncesi bağımsız geri alma](deploy/e2e/dns-kill-matrix/evidence/pdns-v3-prestart-20260928/README.md), geçici Debian sunucuda gerçek SIGKILL sonrasında ayrı ve doğrulanmış sahip CLI ile bir kez tamamlandı. Önceki iki temiz deneme, etkiden önce güvenli ret vererek kapalı/maskeli birimin cgroup alanı ve yalnız yerel DNS dinleyicisi hakkındaki aşırı katı denetimleri ortaya çıkardı; odak testleriyle düzeltildi. Başarılı deneme PowerDNS'i önceki kapalı durumuna döndürdü, aday veritabanı ile etkin günlüğü kaldırdı ve geri alma kararını yönetim kapalıyken yeniden açılış boyunca korudu. Eski kurulum isteğinin kaydı doğru biçimde başarısız kaldı. Gerçek sistem denemesinde yeniden açılış sonrası tam istek sorgusu geçici kilit yokluğunda çalışmadı; günlük yokken yalnız kalıcı sonuç kaydını okuyan yeni yol, odak testlerini ve önceki gerçek geri almanın kanonik kaydıyla ayrı bir geçici Debian yeniden açılış denemesini geçti. Bu, üretici/ters işlemin veya kurulu kurtarma paketinin yeniden denenmesi değildir. Sonraki kesintiler, motor göçü ve genel kullanım izni açık. P0.4/P0.5 kısmi kalır.
- İlerideki ayrı motor geçişi açığı: mevcut eşli yönetilen BIND birincilini PowerDNS birincile taşımak, yeni V3 veya tek sunuculu V4 yoluyla kanıtlanmış değildir. Bu geçiş için ayrı eşli kaynak/hedef kanıtı ve kurtarma denemeleri gerekir. Yeni PowerDNS birincil/BIND ikincil kurulumunun kabulünden ayrıdır.
- İki topolojinin doğrudan kabul yolu: geçici BIND birincil/PowerDNS ikincil çiftinde ilk yetki, tamamlanmış düzenleme, sahibi tarafından kaydedilmiş SSH ile tamamlanmış silme/yeniden ekleme ve yönetim kapalıyken yeniden açılış kanıtı var; sıradan sahip kaydı ve kesinti hücreleri açık. [Yeni PowerDNS birincil/BIND ikincil V3 denemesinde](deploy/e2e/dns-kill-matrix/evidence/pdns-v3-zone-20260928/README.md) gerçek target-enable-intent SIGKILL sonrasında aynı isteğe bağlı ayrı süreç kurtarması, üst bölgesi yetkili bir alt alan için tamamlanmış ekleme/düzenleme/silme/yeniden ekleme ve yönetim kapalıyken iki yerel DNS hizmetinin yeniden açılış sonrası yanıtı kanıtlandı. Bu denemede üst bölgesiz silme, ikincinin yerel yokluk kanıtı için yetkili kayıt olmadan doğru biçimde beklemede kaldı. Genel kurulum/RPC izni, sıradan sahip kaydı, sonraki kesinti hücreleri, sahip düzenlemeleri ve bağımsız ters işlem açık; P0.4/P0.5 ile eşli birincil kapısı tamamlanmadı.
- [Sahibin çalıştırdığı BIND inceleyici kaydı denemesi](deploy/e2e/dns-kill-matrix/evidence/owner-bind-enrollment-20260928/README.md), geçici Debian/Arch sunucularda yerel birincil/ikincil kaydı, sabit komutlu SSH kimlik doğrulaması, yeniden açılışta kalıcılık, açık yetki kaldırma ve yerel BIND hizmetinin devamını doğruladı. Son ikincil durumu yapılandırılmıştır; geçerli silme kanıtı değildir. Aktarılmış katalogla geçerli sorgu, ürünün sunucu anahtarı sabitlemesi, yarım kurulum temizliği/anahtar yenileme, Debian ikincil ve paketleme açık; P0.4/P0.5 kısmi kalır.
- Daha sonraki [sahip kayıtlı PowerDNS birincil/BIND ikincil üst bölgesiz silme denemesi](deploy/e2e/dns-kill-matrix/evidence/pdns-bind-owner-proof-20260928/README.md), sabitlenmiş ürün SSH aktarımını ve aktarılan katalog/yerel BIND bölge gözlemini kullandı. Gerçek V3 Agent silmesi kalıcı tamamlanmış işlem kaydına ulaştı; ikincil yeniden açıldıktan sonra yönetim kapalıyken katalog boş ve bölge yüklenmemişti. Yalnız bu eski deneme açığı kapandı. Ürün paketleme/izin, diğer kesintiler ve bağımsız ters işlem açık; P0.4/P0.5 kısmi.
- [Açık sahip kaydı devam yolu](deploy/e2e/dns-kill-matrix/evidence/owner-bind-resume-20260928/README.md), birebir hazırlanmış BIND inceleyici dosyalarını ve kısıtlı hesabı yeniden kullanıyor. Geçici Arch denemesinde hazırlanmış SSH kesinti durumları tamamlandı, bitmiş kayıt anahtarı değiştirmeden tekrarlandı, açık iptal sonrası yeniden yetki verildi ve sahip SSH düzenlemesi korunarak devam reddedildi. Yerel BIND çalıştı. Bu bir süreç sonlandırma/güç kaybı denemesi değildir; Debian, diğer kesintiler, temizlik/anahtar döndürme ve ürün paketleme açıktır.
- [Debian sahip yetkilendirmesini sürdürme ve arşiv bütünleştirmesi](deploy/e2e/dns-kill-matrix/evidence/owner-bind-debian-20260928/README.md), güncel sıkı hesap denetimleriyle gerçek Debian BIND/OpenSSH üzerinde geçti. Normal CLI, sahibin SSH değişikliğini korudu; anahtar kapalı, BIND aktif kaldı. Kaynak paketleme artık yetkilendirme başlatmadan isteğe bağlı sahip araçlarını taşıyor. Gerçek dist tarifi, gerçek araçlar ve ilgisiz bileşenlerin etkisiz test dosyalarıyla izin, checksum/bozulma ve umask tekrarlanabilirlik kontrollerini geçti. Bu sonuç Debian devam noktalarını ve kaynak arşiv bütünleştirmesini kapatır; tam yetkilendirme, genel kullanım kapısı, imzalı sürüm ve bağımsız geri alma açık kalır.
- Bağımsız yeni-PowerDNS V3 yürütücü denetimi, Linux üzerinde `syscall.Stat_t` döndüren `os.Lstat`/`File.Stat` çağrılarından yanlışlıkla `unix.Stat_t` bekliyordu. Gerçek root sahipli dosya testi, doğru dosyanın reddedildiğini yeniden üretti. Düzeltmeden sonra kurtarma paketinin bütün testleri geçti; değişmiş içerik, yanlış sahip/izin, özel izin bitleri ve sembolik/sabit bağlantılar reddediliyor. Yalnız geçici dosyalar kullanan root testi CI sistemine bağlandı. Şema ve kurtarma kararı değişmedi; bu dosya kanıtı düzeltmesidir, gerçek bağımsız kurtarmanın kabulü değildir.
- [Yönetilen BIND V3 silme işlemi](deploy/e2e/dns-kill-matrix/NATIVE-BIND-V3-DELETION-TERMINAL-20260926.md), yetkili üst bölge sunan, panelsiz ikincille doğrulanmış sonuca ulaştı. Yerel bölge kaldırılması yeniden açılışta korundu. Üst bölge kanıtı yokken silme beklemede kalıyor; yalnız `REFUSED` yokluk kanıtı sayılmıyor.
- [Çift sunucuda target-staged/after-write](deploy/e2e/dns-kill-matrix/NATIVE-BIND-PAIR-TARGET-STAGED-20260926.md), gerçek SIGKILL, aynı isteğin Agent aracılığıyla kurtarılması, ikincile aktarım ve yönetim devre dışıyken yeniden açılışı geçti. Yeniden açılış gözlemleri, özet değeri alınan arıza arşivinden ayrı belgelenmiştir.
- [PowerDNS sahip değişikliği reddi](deploy/e2e/dns-kill-matrix/NATIVE-PDNS-OWNER-EDIT-20260925.md), sonlandırma sonrası sahibin düzenlemesini, günlüğü ve çalışan DNS hizmetini korudu. Bu sınırlı ret kanıtıdır; her değişiklik anındaki yarış güvenliği veya bağımsız geri alma değildir.
- Tek sunucuda yönetilen BIND üzerinden başlangıçta kapalı ve devre dışı PowerDNS hedefine geçiş için V4 kanıtı ve korumalı sahip CLI geri alması kaynak kodda var. Tam aday dosya canlı veritabanı adına taşınmış fakat PowerDNS henüz başlamamış ve servisi kayıtlı devre dışı durumda kalmışsa, kaynak durduruldu aşamasında aynı dosya özel dizine geri alınabiliyor. Kaynak kod, servis etkin fakat henüz çalışmıyorsa bunu yalnız kalıcı V4 etkinleştirme niyetiyle kabul ediyor ve önce servisi kayıtlı devre dışı duruma getiriyor. Üretici henüz bağlı değil; gerçek sistem kesinti/yeniden açılış denemesi ve PowerDNS başladıktan sonraki geri alma kabulü yok. [Kesin kapsam](docs/DNS-ENGINE-ARTIFACT.md#standalone-bind-to-powerdns-v4-recovery-code-scope-2026-09-27). P0.4 açık.
- [DNS envanterinde](deploy/e2e/dns-kill-matrix/README.md) 510 ham birleşim var: 268 uygulanabilir/çalıştırılabilir, 242 gerekçeli kapsam dışı. **268, geçen test veya hazır deney ortamı sayısı değildir.** Yönetilen BIND ve eski ikincil kaynak hazırlayıcıları, çift sunucunun sonraki aşamaları ve çalıştırılmamış hücreler açık. Aynı hücrenin tekrarı aşama kapsamını artırmaz.
- 12 Eylül farklı motorlu çiftin silme iddiası düzeltildi: olumsuz DNS yanıtı yeterli kanıt değildi. Yeni BIND/BIND başarısı, geçmiş BIND/PowerDNS kabulünü kapatmıyor.

- 29 Eylül 2026: `e9d1019d` kaynağının salt-okur denetimi [DNS kurtarma kabul kütüğünü](docs/DNS-RECOVERY-ACCEPTANCE.tr.md) üretti. Kurtarma sözleşmesi olmayan tek erişilebilir yol bulundu: tek sunucuda veya çiftin ikincilinde çalışan BIND'i PowerDNS'e çevirmek eski V1 günlüğünü yazıyor, yalnız Agent'ın kendi ters işlemine dayanıyor ve gerçek sistemde hiç denenmemişti. [D-026](docs/DECISIONS.tr.md) bunu bu sürümde desteklenmiyor ilan etti; Panel, kurulum ve Agent artık değişiklik başlamadan reddediyor (`bind_source_pdns_switch_unsupported`), ekranda neden ve sonraki adım yazıyor. Var olan günlüğün açılış kurtarması bu kapıdan geçmez. İlk kurulumlarda Agent'ın aynı işlemle kurtarması kabul edildi. Kill-matrix düzeneği boş tek sunucu PowerDNS ve boş tek sunucu BIND target-verified hücrelerini hazırlayacak biçimde genişletildi; bu hazırlıktır, kanıt değildir; 268 çalıştırılabilir sayısı değişmedi. `cmd/panel` ve yeni `cmd/agent` testleri yerelde geçti; `cmd/agent` paketinin tamamı yerel WSL konuğunda hiçbir kullanıcı/grup düzeninde temiz koşmuyor ve `e9d1019d`'de de aynı biçimde düşüyor; tam doğrulama itilmemiş dal için CI işi olarak açık.
- 29 Eylül–1 Ekim 2026: kesinti matrisinin 4–12. grupları ve iki geçici CelikPanel sunucusunda yedi ürün akışı çift koşusu 2. maddeyi adı belli sınırlarla kapattı ([kütük](docs/DNS-RECOVERY-ACCEPTANCE.tr.md)). [7. çift](deploy/e2e/dns-pair-acceptance/evidence/pair7-20261001/README.md) BIND/BIND, BIND/PowerDNS ve PowerDNS/BIND düzenlerinde her adımı geçti: sahibin `dns-peer-enroll` kaydından sonra ikincilde kanıtlanan bölge silme, yeniden ekleme, panel ve Agent kapalıyken DNS yanıtlamaya devam ederken yeniden açılış ve yönetimin dönüşü dahil; [12. grup](deploy/e2e/dns-kill-matrix/evidence/batch12-zero-zone-complete-20261001/README.md) sıfır bölgeli boş PowerDNS birincil hücrelerini, kayıttan sonra sürdürülen ebeveynsiz silmeyle tamamladı. Yalnızca bu gerçek sistem koşularının bulduğu on bir ürün kusuru yol boyunca kaynakta kapatıldı; her biri kanıtıyla kütükte. Boş çift PowerDNS birincili kapısı ölçülen kapsam içinde ana hatta açık ([D-028](docs/DECISIONS.tr.md)). P0.4 ve P0.5 kısmi kalıyor: bölge eşitleme içinde SIGKILL yok, dizüstü ana makinede yalnızca test amaçlı lisansla hücre başına tek çalıştırma, damga kabulü ve kanıt süre aşımı gerçek sistemde görülmedi, kurulu sunucuya dokunulmadı.

### Sıradaki işler ve bağımlılık sırası

| Sıra | Mevcut plandaki iş | Bitiş kanıtı |
|---|---|---|
| 1 | P0.4: [DNS kurtarma kabul kütüğü](docs/DNS-RECOVERY-ACCEPTANCE.tr.md) (29 Eylül 2026), ürünün başlatabildiği her DNS motoru değişikliğini geçti / adı belli eksik / desteklenmiyor durumlarından birine bağlar. [D-026](docs/DECISIONS.tr.md) ile çalışan BIND→PowerDNS geçişi artık Panel, kurulum ve Agent'ta her topolojide reddediliyor (`bind_source_pdns_switch_unsupported`; bileşen testleri geçti); ilk kurulumlarda Agent'ın aynı işlemle kurtarması kabul edilen sözleşme. Debian'da korumalı sahip CLI kurtarması için dört sınırlı gerçek sistem kanıtı var: harici PowerDNS devralması, PowerDNS-BIND geçişi geri alması, çalışan-BIND devralması geri alması ve yeni PowerDNS V3 başlangıç öncesi ters işlemi. 29 Eylül 2026'da dört boş kurulum hücresi gerçek sistemde koştu ([kanıt](deploy/e2e/dns-kill-matrix/evidence/fresh-install-20260929/README.md)): boş PowerDNS hedef başladıktan sonra ve boş BIND hedef başladıktan sonra (Debian ve Arch) aynı istekle kurtarıldı; boş PowerDNS hedef başlamadan önce kesilince **düştü** — geri almanın durmuş hedef kanıtı hiç başlamamış, kurulumun maskelediği birimi reddediyordu. `1c336f6d` ile düzeltildi; `target-staged` ve `intent` hücrelerinin düzeltilmiş kaynakla [yeniden koşusu](deploy/e2e/dns-kill-matrix/evidence/fresh-install-rerun-20260929/README.md) açılışta geri aldı ve aynı isteğin yeniden denemesiyle tamamlandı. Sahip komutu yönlendirmesi (D-024) kaynakta kapandı: durum komutu ve Agent ret metinleri tam sahip komutunu ve istek kimliğini söylüyor ya da hiçbirinin uygulanmadığını açıkça belirtiyor. Bu iş açık bir kod eksiğini ortaya çıkardı: yeniden açılan Agent kirasını bıraktıktan sonra (`released-undecided`) `recover-dns-bind-switch`, `recover-dns-bind-adoption` ve `recover-dns-pdns-adoption` günlüğü reddediyor; yani Agent çalışırken yarıda kesilen PowerDNS→BIND geçişinin veya devralmanın kabul edilen sahip komutu yok. Önceki gerçek sistem kanıtları Agent kapalıyken alınmıştı. Kabul kuralı (yalnız Agent'ın bilerek bıraktığı iş; şema değişikliği yok, defter yeniden yazılmıyor; doğru metin okuma anında hesaplanıyor) ve denetleyicinin `--owner-inverse-after-restart` akışı kaynakta. Gerçek sistem sonucu: `7ad24282` üzerindeki ilk koşu güvenlik denetimleri geçerek düştü (sahip komutu hiç başlamamış, koruma maskeli BIND hedefini reddetti), `411398d9` ile düzeltildi ve `target-staged` ile `intent` hücrelerinin [yeniden koşusu](deploy/e2e/dns-kill-matrix/evidence/owner-inverse-after-restart-rerun-20260929/README.md) Agent yeniden başlamış ve çalışırken geçti — PowerDNS baştan sona aynı süreçle hizmet verdi, BIND hiç başlamadı. Ardından kaynak durdurulduktan sonraki kesintiler (`source-stopped`, `target-started`) akışın kritik çeşidinde [geçti](deploy/e2e/dns-kill-matrix/evidence/owner-inverse-critical-20260929/README.md): PowerDNS tek yetkili olarak yeniden hizmet verdi, bölge seri numarası değişmedi; ölçülen PowerDNS kesintisinin üst sınırı 21,6 sn ve 9,4 sn oldu, bu hücrelerde DNS yapısı gereği kesintisiz değildir. **1. madde 29 Eylül 2026 itibarıyla adı belli sınırlarla kapandı** (aynı günkü sahip kararı): tek sunucuda boş BIND, boş PowerDNS, PowerDNS→BIND ve harici PowerDNS devralması, hedef başlamadan önce ve sonra aynı işlemle kurtarma için gerçek sistem kanıtına sahip; kurtarma sözleşmesi olmayan yollar kodda reddediliyor. [Kütükte](docs/DNS-RECOVERY-ACCEPTANCE.tr.md) adlarıyla 2. maddeye taşınanlar: bütün çiftli topolojiler, Agent çalışırken BIND ve PowerDNS devralması (yalnız bileşen testi), durmuş BIND devralma ve BIND yeniden kurulumu (gerçek sistem denemesi yok), V2 before-write ve rolled-back hücreleri, yeniden açılış hücreleri, yeniden çalıştırma çıkış kodu ve diskte kalan artıklar. 1. maddenin kapanması P0.4'ü kapatmaz. Boş çift ikincil hücreleri, düzenekte olmayan panelsiz yerel birincil eşi gerektiriyor; 2. maddeye taşındı ve açık kalıyor. 1. madde/P0.4 tamamlanmamıştır. | [Kabul kütüğü](docs/DNS-RECOVERY-ACCEPTANCE.tr.md); [Çalışan-BIND devralması](deploy/e2e/dns-kill-matrix/NATIVE-BIND-ADOPTION-OWNER-CLI-20260927.md), [PowerDNS-BIND geçişi geri alması](deploy/e2e/dns-kill-matrix/NATIVE-BIND-PROTECTED-OWNER-CLI-20260927.md), [PowerDNS devralması](deploy/e2e/dns-kill-matrix/NATIVE-PDNS-PROTECTED-OWNER-CLI-20260926.md) ve [yeni PowerDNS V3 başlangıç öncesi ters işlem](deploy/e2e/dns-kill-matrix/evidence/pdns-v3-prestart-20260928/README.md). Deneme sınırları ilgili raporlarda yer alır. |
| 2 | P0.4/P0.5: eksik kaynak/ikincil deney ortamlarını ve üst bölge ya da uzak panel gerektirmeyen uygulanabilir silme doğrulamasını tamamla. 1. maddeden taşınanlar (29 Eylül 2026, [kütükte](docs/DNS-RECOVERY-ACCEPTANCE.tr.md) adlarıyla): boş çift ikincil hücreleri için panelsiz yerel birincil eş, Agent çalışırken devralma geri almaları, durmuş BIND devralma ve BIND yeniden kurulum hücreleri, V2 before-write ve rolled-back hücreleri, yeniden açılış hücreleri. **2. madde 1 Ekim 2026 itibarıyla adı belli sınırlarla kapandı** ([kütük bölümü](docs/DNS-RECOVERY-ACCEPTANCE.tr.md)). Kesinti matrisi 4–12. grupları koştu (panelsiz BIND ve PowerDNS birincil eşler; başlamadan önce ve sonra kesilen boş BIND ve PowerDNS ikincilleri, yönetim kapalıyken yeniden açılışlar; durmuş BIND devralma; V2 before-write ve rolled-back hücreleri; genel RPC üzerinden tek bölgeli ve sıfır bölgeli boş çift PowerDNS birincili, tutulan sahip düzenlemeleri, Agent'ın bıraktığı işin sahip komutuyla bitirilmesi, sahip kaydından sonra sürdürülen ebeveynsiz silme) ve ürün akışı çift sürücüsü iki geçici CelikPanel sunucusunda yedi kez koştu; [7. çift](deploy/e2e/dns-pair-acceptance/evidence/pair7-20261001/README.md) BIND/BIND, BIND/PowerDNS ve PowerDNS/BIND düzenlerinde her adımı geçti: kurulum, bölge ekleme, kayıt düzenleme, sahip kaydından sonra ürünün kanıtıyla bölge silme (`dns-peer-enroll`, BIND ve PowerDNS ikincilleri), yeniden ekleme, panel ve Agent kapalıyken DNS yanıtlamaya devam ederken yeniden açılış ve yönetimin dönüşü. Yalnızca gerçek sistem koşularının bulduğu on bir ürün kusuru yol boyunca kaynakta kapatıldı (sıfır bölgeli katalog denetimi, sihirbaz durumları ve lisans yenileme, müşteri arşivindeki kanıt, Arch'ta rndc anahtarı, PowerDNS bildirim bağlantı noktası, yönetilen ikincilde yerel katalog aktarımı ve denetleyici nedenleri, yalnızca DNS'li alan adında posta aşaması, yönetilen PowerDNS ikincilinde sahip denetleyicisi, BIND birincil planının kaynak durumu, sahip değişikliği sanılan daemon damgası, dalga sınırında atılan olumlu kanıt). Bu kanıtla boş çift PowerDNS birincili kapısı ölçülen kapsam içinde ana hatta açık ([D-028](docs/DECISIONS.tr.md)). Kütük satırları 3, 5, 6, 12 ve 17 sınırlarıyla GEÇTİ; 8 ve 14 EKSİK kalıyor; adı belli sınırlar (hücre başına tek çalıştırma, dizüstü ana makine, yalnızca test amaçlı lisans, bölge eşitleme içinde SIGKILL yok, damga kabulü ve kanıt süre aşımı gerçek sistemde görülmedi, güncelleme tetikleyicisi olmayan sürüm-1 BIND ikincili, müşteri arşivindeki düzenek) kütükte. 2. maddenin kapanması P0.4 ya da P0.5'i kapatmaz ve kurulu panel güncellemesine yetki vermez. | Desteklenen gerçek birincil/ikincil birleşimleri ekleme/düzenleme/silme, yüklenen yerel bölge durumu ve yeniden açılışı kanıtlar; belirsizlikte aynı işleme yönelik uygulanabilir kurtarma yolu sunulur. Deney altyapısı açığı kapsam dışı sayılamaz. |
| 3 | P0.1–P0.5: kalan uçtan uca güncelleme, erişim, şema, TLS/devreye alma ve hizmet matrisini kapat. **3. madde 1 Ekim 2026 itibarıyla adı belli sınırlarla kapandı** ([sözleşme bölümü](docs/RESILIENCE-CONTRACT.tr.md#yol-haritası-3-madde-durumu-2026-10-01-itibarıyla-adı-belli-sınırlarla-kapandı-p01p02p03p05)). Geçici Debian 13 ve Arch konuklarında sahibin başlattığı güncelleme koşuları upd2–upd6 (upd1 hiçbir güncellemeye ulaşmadı) şunları ölçtü: oturum açmış sahip olarak Panel'in güncelleme başlatma API'siyle kurulan iyi aday; tamamlanmadan önce başarısız olan adayın, ikinci bir arızadan sonra da (Debian'da VM sıfırlama, Arch'ta SIGKILL) otomatik olarak önceki sürüme dönmesi; tamamlandıktan sonra başarısız olan adayın üç kez yeniden denenmesi, nedeni korunarak duraklaması ve sahibin yazdırılmış yeniden denemesinden sonra bitmesi; cron'un hiç kesilmemesi ve sitenin yalnız enjekte edilen VM sıfırlaması çevresinde kesilmesi (en çok yaklaşık 22 sn); Panel ve Agent kapalıyken yeniden açılış boyunca site, veritabanı, cron ve güvenlik duvarının hizmet vermeye devam etmesi (SMTP Debian'da) ve yenileme zamanlayıcısının durumunu koruması. Bu koşuların bulduğu ürün kusurları kaynakta kapatıldı. 3. maddenin kapanması hiçbir P0 işini kapatmaz: deney imzası ve loopback kaynağı, az tekrar ve tarayıcı yok, Ubuntu yok, güç kaybı yok, tamamlandıktan sonra geri alma yok, Panel durmuşken Panel'in adresinde canlı durum yok ve gerçek sistemde tetiklenmeyen yollar sözleşme bölümünde adlarıyla kalır. | Kullanıcının arayüzden güncelleme başlatması, başarısız aday, otomatik geri alma, kurtarmadaki ikinci arıza, kimlik doğrulamalı yönlendirme ve korunan hizmetler tek işlemde doğrulanır. İddia edilen her platform/sürüm birleşiminin kanıtı saklanır. |
| 4 | Kesin adayın sürüm incelemesi ve kısa kullanıcı test yolu. **Aday incelemesi tamamlandı; adayın kesin kodu (`f6cdd5a0`) 2–3 Ekim 2026'da güncelleme matrisinin bir tam koşusundan geçti ve yayımlama sahibi bekliyor** ([sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.81.tr.md)). Müşteri arşivi artık düzeneği, test betiklerini ve kanıtı taşımıyor; imzalama adımı bunları taşıyan arşivi reddediyor. Güncelleme yolunun salt-okur incelemesi yedi kusur buldu, yedisi de kaynakta düzeltildi (bileşen testleri; kalan açıklar sözleşme bölümünde listelenir); en önemlisi, v0.1.0-alpha.80'in başlattığı işçinin durum kaydı yazmamasıydı, bu yüzden yeni yönlendirme ilk yükseltmede hiç görünmüyordu. Bu ilk yükseltme sonra, durum başına tek çalıştırmayla, test lisansıyla yeniden derlenen alpha.80 kaynağından (imzalı arşivden değil) Debian 13 ve Ubuntu 24.04'te ölçüldü (iyi aday, sahibin devam ettirmesi, alpha.80'e dönen kusurlu aday); Arch'ta alpha.80'den ölçülmedi. Ubuntu, boştaki bir paket yardımcısının kurulumu engellediğini ve güncelleme başlatmayı reddettirebildiğini ortaya çıkardı; ilk düzeltme gerçek sistemde tutmadı, düzeltilmişi ölçüldü. Sahip için açık olanlar: sürüm numarası; yalnız root ile çalışan paketleme testleri (18), geçici bir makinede veya CI'da; üretim imzalaması ve uyum denetimi; satıcıya ait yayımlama araçlarının arşivde kalıp kalmayacağı; sahip testi; kurulu panellerin her güncellemesi. İnceleme düzeltmelerinden sonra Panel'in posta başlangıç adımlarını ertelenmiş yeniden denemesi eklendi ve ölçüldü, ardından tüm matris son kodda bir kez daha koşuldu (upd13: 20 hücre, aday kusuru yok). Adı belli sınırlar sürüm notlarında; hiçbir P0 işi kapanmadı. **9 Ekim 2026 durumu:** sürüm `v0.1.0-alpha.81` olarak yayımlandı (etiket `a0beb726` üzerinde, 4 Ekim 2026). Sahibin bildirdiği ve burada bir dosyada kayıtlı olmayanlar: yayımlama adımları (#204 numaralı çekme isteğinin birleştirilmesi, etiket, portal yayını), altı imzalı dosyanın doğrulanması ve kurulu iki panelin (biri Ubuntu 24.04, biri Debian 13) 8 Ekim 2026'da panelin kendi güncelleme ekranından güncellenmesi. | Gerekli kabul işleri kapanır veya bilinçli olarak dar kapsamlı sürümün açık sınırları belirtilir. İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 5 | `v0.1.0-alpha.82` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümüne bakın). **10 Ekim 2026'da yayımlandı (etiket `2a0af8866` üzerinde; 22 CI işinin 22'si; altı dosya; portalı sahip yayımladı; kurulu iki sunucuyu sahip panelin güncelleme ekranından güncelledi); numara v0.1.0-alpha.82 (sahibin 10 Ekim 2026 kararı).** Yedinci bir gerçek sistem kaydı, yayımlanmış koda karşı gerçek bir Chrome, güncelleme penceresi ve gizli sekme hücrelerini geçti, soğuk sayfa yüklemesinde (`RecoveryAccess` kapısı) kaldı; kabul denetimindeki daraltmalarıyla saklanıyor. 8 ve 9 Ekim 2026'daki dört gerçek sistem koşusu, bir ek ölçüm ve `postconf`'un bir okuması; ayar kayıtlarını, hizmet işlemlerini, istek kimliğini, yayımlanmış v0.1.0-alpha.81'den güncellemeyi (`cfa329676` hâliyle) ve yeni kurulmuş konuklarda son düzeltmeleri (`557b554eb` hâliyle, Arch'ta PHP siteleri dahil) ölçtü; geçmeyen tek denetim, Ubuntu 24.04'te Postfix durdurulduktan sonraki not, düzeltildi ve yeniden ölçüldü. `postconf` düzeltmesi (`67b62cc0f`) gerçek programın bir okumasına ve bileşen testlerine dayanır. Güncelleme matrisi 9 Ekim 2026'da `67b62cc0f` hâlinde, beşinci bir koşuda yinelendi: on hücrenin tamamı, her biri bir kez ve konuk diskleri bellekteyken, üçüncü koşunun ölçtüğü sonuca ulaştı. Ardından son kod (`72b879eea`; Panel'in daraltılmış `Strict-Transport-Security` başlığını ekler, [D-030](docs/DECISIONS.tr.md)) altıncı bir koşuda üç platformda yeni kuruldu, başlığı konuklarda okundu ve platform başına bir güncelleme doğrulandı. Son kodda yinelenmeyenler: ayar kaydı, istek kimliği ve tam hizmet işlemi hücreleri ile yedi güncelleme hücresi. Gerçek bir sistemde çalıştırılmayan: düzeltilmiş posta sertifikası yolu. Sahibin 10 Ekim 2026'da karara bağladıkları: numara; yayımlamadan önce yeni kurulum ölçümü; başlık değişikliği. Sahibin kendi denemesi, kurulu iki sunucunun sahip tarafından panelin güncelleme ekranından başlatılan güncellemesidir; geçici sunucu kullanılmaz. Sahibin 10 Ekim 2026'da yaptıkları: sürüm sırası değişkeni, birleştirme, etiket ve portal yayını; üretim imzalaması etiket üzerinde CI içinde çalıştı ve dosyalar doğrulandı; kurulu iki panelin güncellemesi (sahip başlattı). Sonraki sürüme taşınan: sahibin üretilmiş bir site yapılandırma dosyasındaki düzenlemesinin bir Panel başlangıcında neyle karşılaştığının denetimi ve "Sürüm durumu" altındaki açık liste ("Sonraki sürüme açık işler (10 Ekim 2026, yayımlamadan sonra)"); bu liste kurulu güncellemelerden dört sahip gözlemini ve ilk yükleme ara ekranını içerir. Hiçbir P0 işi kapanmadı ve ilerlemedi. | Beşinci ve altıncı koşular saklanır ([güncelleme matrisi](deploy/e2e/release-recovery/evidence/set5-20261009/README.md), [yeni kurulum ve başlık](deploy/e2e/release-recovery/evidence/set6-20261009/README.md)) ve [sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.82.tr.md) hangi denetimin hangi koda dayandığını söyler. Sürüm, açık kalan sınırlarını belirtir. İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 6 | `v0.1.0-alpha.83` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **11 Ekim 2026'da yayımlandı (etiket `0447558e9` üzerinde; etiketin CI'ı 24 iş, başarılı; altı dosya; portalı sahip yayımladı); sahip kurulu iki sunucuyu da 11 Ekim 2026'da ona güncelledi, 12 Ekim 2026'da dışarıdan arayüzünü sunarken gözlendi ve sahibin 12 Ekim 2026 tarihli iki ekran görüntüsünde görüldü (kayıtlı, açık kısımlarıyla); numara v0.1.0-alpha.83 (sahibin 11 Ekim 2026 kararı); D-031 bu sürüme girer.** Yedi gerçek sistem kaydı (yedinciden on üçüncüye, 10 ve 11 Ekim 2026, geçici konuklar, test lisanslı derlemeler, etiketlerin yeniden derlenmiş kaynağından güncellemeler) alpha.81 ve alpha.82 arayüzlerini gerçek bir Chrome'da, adayın ilk yüklemesini ve erişim beklemesini, v0.1.0-alpha.82'nin sahip düzenlemesiyle yaptığını, D-031'in ilk bölümünü, düzeltmelerini, ikinci adımını (havuz, uygulama birimi) alpha.82'den güncellemeyle ve ondan sonraki düzeltmeleri, kaydın aksini söylediği yerler dışında Debian 13, Ubuntu 24.04 ve Arch'ta ölçtü; on üçüncü kayıt yalnız Debian 13 ve Ubuntu 24.04'te koştu. On üçüncü kayıttan sonra yapılan değişikliklerin yalnız bileşen testleri var. Sahibin 11 Ekim 2026'da yaptıkları: sürüm sırası değişkeni 83 yapıldı, satıcının yayın araçları ile iki kurtarma betiğinin arşivde kalacağına karar verildi, birleştirme, etiket, portal yayımı; altı imzalı dosyayı etikette CI üretti ve denetlendi (`main` korumasının okunması zorunlu denetimlerde ad değişikliği gerekmediğini gösterdi). Kurulu paneller: yayımlama kaydı 11 Ekim 2026'da yazıldığında güncellenmemişti; 12 Ekim 2026'da dışarıdan yapılan bir okuma ikisinin de bu sürümün arayüzünü sunduğunu gösterdi, yani sahip ikisini de panelin kendi güncelleme ekranından 11 Ekim 2026'da güncelledi. Sahibin 12 Ekim 2026 tarihli iki ekran görüntüsü, ikisinin de kenar çubuğunda v0.1.0-alpha.83'ü (derleme kimliği sözcüğün ortasından satır kırıyor), ilk sunucuda bir Pano'yu, ikincisinde ise "Setup stopped: its plan was reopened" diyen, son adımı "Stopped" olan ve hiçbir adımı "In progress" olmayan, son denetimi yalnız sahibin değiştirebileceği bir ters DNS (PTR) kaydını bekleyen kurulum sayfasını gösteriyor. Bildirilmeyenler: yeniden başlatma sırasında tam ekran lisans sayfası, güncelleme bildirimi ile kart, kurulum adresine doğrudan yüklemede anlık lisans sayfası, güncellemenin panel içindeki doğrulama sonucu, Agent'ın sürümü, `postconf -n >/dev/null` çıktısı; iki sunucunun da alan adı yok, bu yüzden ilk başlangıcın site dosyası devralması orada devralacak bir şey bulmadı ve Alan Adları satırı görülemez. Hiçbir P0 işi kapanmaz ya da ilerlemez; bu sahibin gözlemidir, kabul kanıtı değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.83.tr.md) hangi denetimin hangi koda dayandığını söyler ve sınırları sayar; kayıtlar `deploy/e2e/release-recovery/evidence/` altındadır. İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 7 | `v0.1.0-alpha.84` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **13 Ekim 2026'da yayımlandı (etiket `f0157e6c8` üzerinde; etiketin CI'ı 24 iş, başarılı; altı dosya; portalı sahip yayımladı); kurulu iki sunucuyu da sahip 13 Ekim 2026'da ona güncelledi (16:16 UTC'de dışarıdan yapılan okumada hâlâ v0.1.0-alpha.83'ün arayüz derlemesini sunuyorlardı; 16:59 UTC'de alpha.84'ünkini sunuyorlardı) ve sahibin 13 Ekim 2026 tarihli iki ekran görüntüsünde görüldü (kaydedildi, açık kısımlarla); numara v0.1.0-alpha.84 (sahibin 13 Ekim 2026 kararı); D-032 bu sürüme girer.** Dashboard'ın "Sistem servisleri" kartı bileşenleri kendiliğinden kontrol eder, sunucu bir taramanın yaşını ve lisansın kalan süresini söyler, ulaşılamayan Agent adıyla söylenir. Dört gerçek sistem kaydı (on dördüncüden on yediye, 12 ve 13 Ekim 2026, geçici konuklar, test lisanslı derlemeler, gerçek başsız Chrome) bunu ölçtü: on yedinci, sürüm commit'inin kendisinde, Debian 13 ve Ubuntu 24.04'e temiz kurulumları ve yalnız Debian 13'te alpha.83'ten güncellemeyi kapsadı ve iki açık madde bıraktı. Sahibin 13 Ekim 2026'da yaptıkları: #207 sonra #208'in birleştirilmesi, sürüm sırası değişkeninin 84 yapılması, etiket, portal yayımı; altı imzalı dosyayı etikette CI üretti ve denetlendi. Süreç notu: etiket, `main` commit'indeki CI koşusu sürerken gönderildi (koşu sonradan geçti; aynı ağaç çekme isteğinde 24 işin 24'ünü geçmişti); (düzeltme 2026-10-14: yayımlayan iş paketleme işine, o da aynı koşunun her test ve derleme işine bağlıdır; yani bir etiketin dosyaları ancak o koşu geçtikten sonra yayımlanır; `main` koşusu ile etiket arasındaki sıraya dair not geçerlidir). Kurulu paneller: yayımlama kaydı yazıldığında güncellenmemişti; 13 Ekim 2026'da dışarıdan yapılan bir okuma ikisinin de bu sürümün arayüzünü sunduğunu gösterdi; yani sahip ikisini de panelin kendi güncelleme ekranından güncelledi. Sahibin iki ekran görüntüsü ikisinin kenar çubuğunda v0.1.0-alpha.84'ü (yapı kimliği hâlâ sözcüğün ortasından satır kırıyor), ilk sunucuda "System services" kartı hiçbir şeye basılmadan "5 / 5 running / installed" diyen bir Dashboard'u, ikincisinde alpha.83'ten beri değişmeyen kurulum sayfasını gösteriyor; son denetimi yalnız sahibinin değiştirebileceği bir ters DNS (PTR) kaydını bekliyor. Bildirilmeyenler: güncellemenin panel içindeki doğrulama sonucu, Agent'ın sürümü, güncelleme sırasında tam ekran lisans sayfası, `postconf -n >/dev/null` çıktısı; iki sunucunun da alan adı yok, bu yüzden D-031 sorusu kurulu sunucularda açık kalır. Hiçbir P0 işi kapanmaz ya da ilerlemez; yayımlanma ürün kabulü değildir ve bu sahibin gözlemi ile dışarıdan bir okumadır, kabul kanıtı değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.84.tr.md) hangi denetimin hangi koda dayandığını söyler ve sınırları sayar; kayıtlar `deploy/e2e/release-recovery/evidence/` altındadır. İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 8 | `v0.1.0-alpha.85` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **15 Ekim 2026'da yayımlandı (etiket `36c33c45` üzerinde; etiketin CI'ı 24 iş, başarılı; altı dosya; portalı sürümü hazırlayan kişi yayımladı); yayımlama kaydı yazılırken kurulu paneller güncellenmemişti, sonra sahip onları panelin kendi güncelleme ekranından güncelledi (15 Ekim 2026 bildirimi, 09:58Z'de kaydedildi); v0.1.0-alpha.85 numarasını sahibin 13 Ekim 2026 tarihli kalıcı talimatı uyarınca sürümü hazırlayan seçti (sürüm hazırlığı `5443fe055`, 84'ten sonra sıra 85); D-033 bu sürüme girer.** Sahibin kurulu ikinci sunucudaki son kurulum adımından sonra 14 Ekim 2026'da koyduğu kural: sahibi bekleten bir ekran beklediğini gösterir ya da yapılacak bir şey olmadığını söyler ve bir sınırdan sonra dürüst bir "henüz bilinmiyor" ile biter. Kurulum sahibin geçen kontrolüyle tamamlanır ve ters DNS beklemesini adıyla söyler; 37 bekleme durumunun denetimi 19'unu değiştirdi (önce 16, sonra sahibin aynı gün karar verdiği 3); alpha.84'ün O4–O6'sı, Posta paketleri kartı, türlü posta profili cümleleri, sunucunun saatiyle HSTS'nin kalan süresi ve kenar çubuğundaki yapı kimliği düzeltildi; Agent eski bir PTR yanıtında sonraki çözümleyiciye sorar. Bir gerçek sistem kaydı (on sekizinci, set16, 14 Ekim 2026, geçici konuklar, bir sabit commit'in test lisanslı derlemeleri, gerçek başsız Chrome) Debian 13'e temiz kurulumu ve Debian 13 ile Ubuntu 24.04'te alpha.84'ten sağlam ve kusurlu güncellemeyi ölçtü (`update_verified`; `recovered` / `rollback_verified`; geri dönüşten sonra defter `equal-except-volatile`, yalnız `observed_at`). Gerçek sistemde ulaşılamayan: "Kurulum tamamlanıyor" ve güncelleme kartının meşgul durumu. 15 Ekim 2026'da yapılanlar: #210 numaralı çekme isteğini sahip squash ile birleştirdi; `main` commit'indeki koşu, `actions/setup-go@v6` indirilemediği için iki işte hiçbir adım çalışmadan bir kez başarısız oldu, sürümü hazırlayan kişi onu yeniden çalıştırdı ve başarılı oldu, etiket ancak ondan sonra gönderildi (amaçlanan sıra izlendi); sahip sürüm sırası değişkenini 85 yaptı ve etiketi gönderdi; CI altı dosyayı imzaladı; dosyaları ve portal paketini hazırlayan kişi bir indirmeden denetledi; portalı hazırlayan kişi yayımladı (ilk çağrı, `$PSScriptRoot` bir parametre varsayılanında boş olduğundan hiçbir aktarım olmadan parametre bağlama aşamasında durdu: sonraki sürüm için açık). Sahibin güncellemelerden sonraki bildirimi (ekran görüntüleri, dışarıdan bir okuma, kabul kanıtı değil): iki sunucu da v0.1.0-alpha.85 gösteriyor ve kenar çubuğundaki yapı kimliği tek satırda; Frankfurt'un güncelleme sayfası, güncellemenin kendi beklenen yeniden başlatması sırasında uyarı renginde bir "could not be read just now / not known whether it has finished" bildirimi ve bir toast gösterdi, sahip bunun ortada sorun yokken sorun gibi okunduğunu söylüyor (sonraki sürüm için D-033 ve D-024 altında açık: beklenen pencerede T+ sayacıyla sakin ilerleme, uyarı ve "bilinmiyor" ifadesi yalnız pencereden sonra ya da doğrulanmış başarısızlıkta, tek bildirim; `web/src/components/SystemUpdateOperation.tsx`, `PanelUpdateCard.tsx`); Boston'un Panosu 5 / 5 hizmeti ve "Nothing CelikPanel read needs action" yazısını gösterdi (önceki başarısız okumanın bilinen nedeni yok); Frankfurt'un Panosu "Checking…" durumlarını gösterdi, sonuç yakalanmadı; "Recent activity"de ham denetim kimlikleri duruyor. Bildirilmeyenler: tam ekran lisans sayfası, Agent'ın sürümü, Frankfurt'un güncellemeden sonraki kurulum son adımı, `postconf -n >/dev/null`. Sürümü hazırlayan kişi hiçbir kurulu sunucuyu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; yayımlanma ürün kabulü değildir ve set16 bir ölçümdür, kabul kanıtı değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.85.tr.md) hangi denetimin hangi koda dayandığını söyler ve sınırları sayar; kayıtlar `deploy/e2e/release-recovery/evidence/` altındadır. İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 9 | `v0.1.0-alpha.86` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **15 Ekim 2026'da yayımlandı (etiket `8d260f31` üzerinde; etiketin CI'ı 24 iş, başarılı; altı dosya; portalı sürümü hazırlayan kişi yayımladı); yayımlama kaydı yazılırken kurulu paneller güncellenmemişti; v0.1.0-alpha.86 numarasını sahibin 13 Ekim 2026 tarihli kalıcı talimatı uyarınca sürümü hazırlayan seçti (sürüm hazırlığı `313f3eea2`, 85'ten sonra sıra 86); D-033 ve D-024 uygulanır, yeni karar yok.** Sahibin 15 Ekim 2026'da alpha.85'e gerçek güncelleme sırasındaki gözlemi: güncellemenin kendi yeniden başlaması, hiçbir sorun yokken durumun bilinmediğini söyleyen bir uyarı ve köşe bildirimiyle gösterildi. Aday o yeniden başlamayı sakin ilerleme olarak gösterir, uyarıyı ve "bilinmiyor" metnini bir sınırdan (başlangıçtan 6 dakika, ilk kopan okumadan en az 2 dakika) ya da doğrulanmış bir hatadan sonraya bırakır ve bunu tek bildirimle söyler. Ayrıca: yayımlama betiğinin göreli yol kusuru; okumalar yalnız sekme görünürken; set16 O1–O3 (sayfa dili, Türkçe 27 bileşen adı ve açıklaması, cümle olarak 179 denetim eylemi); `system` kullanıcı adı ayrıldı; hiçbir cümle yeniden tarama istemez ve bir bileşenin kendi sayfası doğrulanamayan kaydı kendisi kontrol eder; posta profili cümlelerinde platform ve rol adları; ters DNS cümlesinin arkasındaki çözümleyici (Agent güncellemesi ister); Mağaza'nın "Durum henüz bilinmiyor"u; gerçek sistem kayıtlarından sonra lisans kapısı ve oturum kapısı güncellemenin yeniden başlaması boyunca sessiz kalır (set17 D1) ve gezinti kilidi yeniden başlamayı en geç başlangıçtan 6 dakikaya dek kapsar (set17b F1, sürümü hazırlayanın D-033 altındaki kararı, sahibin kararı değil); üçü de yalnız web'de. Bileşen testleri (`7265d3c99`'da web 1483/1483) ve taklide karşı 13.–15. tarayıcı turları; gerçek sistem kayıtları [set17](deploy/e2e/release-recovery/evidence/set17-20261015/README.md) (`313f3eea2`'de) ve [set17b](deploy/e2e/release-recovery/evidence/set17b-20261015/README.md) (`ecd2a5f08`'de; bir laboratuvar gecikmesiyle yapılmış yaklaşık 3 dakikalık yeniden başlama kesintisi): adayın sayfası beş aday koşusunun hepsinde "bilinmiyor" metni olmadan sakin kaldı, alpha.85'in sayfası onu gösterdi; set17 D1 set17b'nin iki koşusunda yeniden üretilmedi (mekanizma kanıtlanmadı); set17b'den sonraki F1 değişikliği ve `PANEL_STARTING` yolu gerçek sistemde ölçülmedi. 15 Ekim 2026'da yapıldı, hepsini sürümü hazırlayan kişi sahibin talimatıyla yaptı: #213 squash olarak birleştirildi; `main` commit'indeki koşu başarılı oldu (24 iş) ve etiket ancak ondan sonra gönderildi (öngörülen sıra izlendi); sürüm sırası değişkeni 85'ten 86'ya çıkarıldı; CI altı dosyayı imzaladı; dosyaları ve portal paketini hazırlayan kişi bir indirmeden denetledi; portalı yayımladı (çağrı mutlak yolla yapıldı, bu yüzden göreli yol düzeltmesi onunla denenmedi) ve genel siteyi dışarıdan okudu. Sınırlar: etiket dosyaları Windows'ta `git archive` ile, canlı sitenin kopyasında terfi aracı provası yok, alpha.85'in paketiyle dosya dosya karşılaştırma yok, yayımlayıcının kendi testi çalıştırılmadı. Sahibin güncellemeden sonra bildireceği: iki sunucunun güncelleme sonucu ve güncelleme sayfasının yeniden başlama sırasında gösterdiği (sakin bildirim, kapı iletişim kutusunun olmaması, kilit), tam ekran lisans sayfası, Agent'ın sürümü, Frankfurt'un kurulum son adımı, `postconf -n >/dev/null`. Hiçbir kurulu sunucu ölçülmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; yayımlanma kabul olmaz. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.86.tr.md) hangi denetimin hangi koda dayandığını söyler ve sınırları sayar; kayıtlar `deploy/e2e/release-recovery/evidence/` altındadır. İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 10 | `v0.1.0-alpha.87` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **16 Ekim 2026'da yayımlandı (etiket `a8cddcb5`'te; etiketteki CI 24 iş, başarılı; altı dosya; portalı sürümü hazırlayan kişi yayımladı); yayımlama kaydı yazılırken kurulu panellerin güncellendiği bildirilmemişti; v0.1.0-alpha.87 numarasını sahibin 13 Ekim 2026 tarihli kalıcı talimatı uyarınca sürümü hazırlayan seçti (sürüm hazırlığı `471377d60`, 86'dan sonra sıra 87); D-021 ve D-033 uygulanır, yeni karar yok.** Tam eş olarak ikinci kurulu sunucunun birinci bölümü: tamamlanmış bir kurulum genişletilebilir (`POST /api/v1/setup/extend`, "Bu sunucunun kurulumunu genişletin", neyin değiştiğini, neyin kurulacağını ve neyin kaldığını gösteren bir inceleme, "Genişletmeden vazgeç" hiçbir şey kaldırmaz); hazırlanmış sunucuda Bileşenler postası kurulumun adımlarından ve denetimlerinden geçer; kayıtlı posta sunucusu adı düzeltilebilir ve reddedilen bir değişiklik onu olduğu gibi bırakır; ikincil DNS sunucusu "DNS'i yapılandır" yerine birincili ve tam kaydı adlandırır (`mail_dns_guidance`); her açık denetim için tek türlü cümle; set18'den sonra genişletme artık tamamlanmış çalışmayla açılmaz (D1, `superseded`), başlayan çalışma ilk adımını adlandırır (O1) ve basılan devam tek uçuşlu kalır (O3). Bileşen testleri (web 1499/1499; `bef12820e`'de `./cmd/panel` 1558 geçti, 6 atlandı, 1675 alt test; Agent değişmedi) ve 16. tarayıcı turu (8 yapılandırmada 36 durum, yedi kusur düzeltildi); Debian 13'te kendi DNS'i ve ACME'si olan bir laboratuvarda gerçek sistem kayıtları [set18](deploy/e2e/release-recovery/evidence/set18-20261015/README.md) (`5d54aba1e`'de) ve [set18b](deploy/e2e/release-recovery/evidence/set18b-20261016/README.md) (`6b363ac46`'da): kurulum ve Core Mail genişletmesi hazır duruma, D1 set18'de kaydedildi ve set18b'de O1 ve O3 ile düzeldiği gözlendi, yeni kusur yok. Açık: ikinci bölümün sahibe ait üç kararı (o zamana dek Boston'un posta kaydı Frankfurt'ta ya da DNS sağlayıcısında elle yapılır); ikincil DNS kutularına gerçek sistemde ulaşılmadı; genel ACME/DNS yolu, Ubuntu ve Arch koşulmadı; teslim almadaki ham dosya gözlemleri (FQDN günlük satırı, `cron DEATH`, kendinden imzalı yedek bildirimi, kurulumun yeniden başlaması çevresindeki erişim şeridi) değerlendirilmedi. 16 Ekim 2026'da yapılanlar, hepsi sahibin talimatıyla sürümü hazırlayan kişi tarafından: #215 numaralı çekme isteği squash ile birleştirildi; `main` commit'indeki koşu başarılı oldu (24 iş) ve etiket ancak ondan sonra gönderildi (öngörülen sıra izlendi); sürüm sırası değişkeni 86'dan 87'ye çıkarıldı; CI altı dosyayı imzaladı; dosyaları ve portal paketini hazırlayan kişi bir indirmeden denetledi; portalı hazırlayan kişi yayımladı ve genel siteyi dışarıdan okudu. Sınırlar: etiket dosyaları Windows'ta `git archive` ile, canlı sitenin bir kopyasında terfi aracı provası yok, alpha.86'nın paketiyle dosya dosya karşılaştırma yok, yayımlayıcının kendi testi çalıştırılmadı. alpha.86'dan yaklaşık 5,5 saat sonra ve sahip herhangi bir sunucuyu alpha.86'ya güncellediğini bildirmeden önce yayımlandı; güncelleyicinin sıra tabanı alpha.85'ten ya da alpha.86'dan doğrudan alpha.87'ye güncellemeye izin verir (koddan okundu, ölçülmedi). Sahibin güncellemeden sonra bildireceği: iki sunucunun güncelleme sonucu (hangi sürümden olursa olsun), güncelleme sayfasının yeniden başlama sırasında gösterdiği, tam ekran lisans sayfası, Agent'ın sürümü, Frankfurt'un kurulum son adımı, `postconf -n >/dev/null` ve Boston'un hazır ekranında "Bu sunucunun kurulumunu genişletin" seçeneğinin görünüp görünmediği. Hiçbir kurulu sunucu ölçülmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.87.tr.md) hangi denetimin hangi koda dayandığını söyler ve sınırları sayar; kayıtlar `deploy/e2e/release-recovery/evidence/` altındadır. İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 11 | `v0.1.0-alpha.88` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **16 Ekim 2026'da yayımlandı (etiket `1cb3628f`'te; etiketin koşusu başarılı; altı dosya; portalı sürümü hazırlayan kişi yayımladı); hiçbir kurulu sunucu onu çalıştırmadı, çünkü ikisi de doğrudan alpha.89'a geçti; v0.1.0-alpha.88 numarasını sahibin 13 Ekim 2026 tarihli kalıcı talimatı uyarınca sürümü hazırlayan seçti (sürüm hazırlığı `7231afdbf`, 87'den sonra sıra 88); D-024, D-032 ve D-033 uygulanır, yeni karar yok.** Sahibin Frankfurt'u alpha.85'ten alpha.87'ye güncelledikten sonraki 16 Ekim 2026 tasarımı: güncellemenin her adımı için bir çubuk (indirme, doğrulama, hazırlık, tek adım olarak kurma ve yeniden başlatma, onay), tek sakin cümleli planlı bir adım olarak yeniden başlama, sonda "{version} sürümüne güncellendi", gecikme ya da hata metni yalnız 6 dakikalık pencereden sonra ya da doğrulanmış hatada, tek bildirim, adımların yanında kısa bir kilit cümlesi. Agent ilerleme okuması, Panel planı ve yeniden başlama ölçümü (`panel_settings` `panel_update_last_restart`), sayfa adımları. Bileşen testleri (web 1523'te 1523; Go panel ve transport 1602/1695/6, Agent 1805/2838/29) ve tarayıcı turu 17 (9 durum × 8, bir kusur düzeltildi). Sahibin talimatıyla gerçek sistem kaydı yok; adımların ilk kez alpha.88'den güncellemede görülmesi hedeflenmişti, bu yüzden alpha.89 aynı kodla geldi. Hiçbir kurulu sunucu ölçülmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.88.tr.md) hangi denetimin hangi koda dayandığını söyler ve sınırları sayar. İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 12 | `v0.1.0-alpha.89` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **16 Ekim 2026'da yayımlandı (etiket `ac36fccf`'te; etiketin koşusu başarılı; altı dosya; portalı sürümü hazırlayan kişi yayımladı); numarayı sahibin 13 Ekim 2026 tarihli kalıcı talimatı uyarınca sürümü hazırlayan seçti; sahibin 16 Ekim 2026 talimatıyla alpha.88'in hemen ardından çıktı.** alpha.88 ile aynı ürün kodu (`git diff --stat 1cb3628ff HEAD -- cmd internal web` boştur). Sahip iki kurulu sunucuyu da panelin kendi güncelleme ekranından, önceki sürümlerinden doğrudan buna güncelledi (Frankfurt alpha.87'den); ikisi de sürümü, commit'i ve beş tamamlanmış adımlı bir kartı gösterir (iki ekran görüntüsü, yaklaşık 09:30Z). Yeniden başlama sırasındaki canlı adım görünümü görülmedi (güncelleme önceki sürümün sayfasında çalıştı): ilk kez bir sonraki güncellemede, alpha.89'dan görülür. İyi bir durumun ("yeni güncelleme yok") uyarı simgesiyle çizilmesi sonraki sürüm için D-033 maddesidir. Sahibin talimatıyla gerçek sistem kaydı yok. Lisans sayfası, Agent sürümü, Frankfurt'un kurulum son adımı, Boston'un genişletme seçeneği ve `postconf -n` bildirilmedi. Hiçbir P0 işi kapanmaz ya da ilerlemez; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.89.tr.md) geri kalan her şey için alpha.88 notlarına bakar. İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 13 | `v0.1.0-alpha.90` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **16 Ekim 2026'da yayımlandı (etiket `1743ac69` üzerinde; etiket koşusu başarılı; altı dosya; portalı sürümü hazırlayan kişi yayımladı); numarayı sahibin 13 Ekim 2026 tarihli kalıcı talimatı uyarınca sürümü hazırlayan seçti; sahibin 16 Ekim 2026 talimatıyla ("90'ı çıkar") çıkar.** Bir D-033 düzeltmesi: yeni güncelleme bulamayan denetim uyarı üçgeni yerine onay işaretiyle "En son sürümü kullanıyorsunuz." der; kartın diğer iyi ya da nötr durumları artık uyarı gibi çizilmez. Sahip iki kurulu sunucuyu da panelin kendi güncelleme ekranından bu sürüme güncelledi: Boston temiz (kart "güncellendi", sonra yeşil "En son sürümü kullanıyorsunuz."); Frankfurt son adımda yenileme zamanlayıcısının telafi çalışması yüzünden başarısız göründü ve 16 sn sonra kendi kurtarmasıyla bitti (neden ve düzeltme alpha.92'de); tarayıcı sert yeniden yüklemeye kadar alpha.89 arayüzünü korudu ve sonra "güncellendi" kartı yoktu (ekran görüntüleri). Canlı adım görünümü görüldü diye bildirilmedi. Sahibin talimatıyla gerçek sistem kaydı yok. Sürümü hazırlayan kişi hiçbir kurulu sunucuyu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.90.tr.md). İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 14 | `v0.1.0-alpha.91` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **16 Ekim 2026'da etiketlendi (etiket `356109b5` üzerinde; etiket koşusu başarılı; GitHub'da altı dosya), bilerek indirme portalına konmadı, bu yüzden hiçbir kurulu sunucu onu çalıştırmadı; numarayı sahibin 13 Ekim 2026 tarihli kalıcı talimatı uyarınca sürümü hazırlayan seçti.** İkinci sunucu tam eş olarak, 2. bölüm (boşluk 4, 5 ve 6): altyapı bölgesi kayıt düzenleyicisiyle Alan adları girdisi olarak, eşin posta sunucusu adı birincinin planında ve ana makine kaydının yetkili uzak DNS bağlantısı üzerinden birinciden istenmesi; bağlantı yoksa ya da ret varsa elle girilecek kesin kayıt gösterilir. Otomatik kayıt için iki kurulu panel arasındaki kanal gerekir. Sunuculara alpha.92 ile ulaşır, çünkü Frankfurt'un alpha.89'dan alpha.90'a güncellemesi bu sürümde de bulunan bir güncelleyici kusurunu gösterdi. Sahibin 16 Ekim 2026 talimatıyla gerçek sistem kaydı yok. Hiçbir kurulu sunucu ölçülmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.91.tr.md). İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 15 | `v0.1.0-alpha.92` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **16 Ekim 2026'da yayımlandı (etiket `961f2cb2` üzerinde; etiket koşusu başarılı; altı dosya; portalı sürümü hazırlayan kişi önceki sürüm alpha.90 ile yayımladı, çünkü canlı portal alpha.91'i hiç sunmadı); numara, alpha.91'in portala konmaması yönündeki 16 Ekim 2026 kararından gelir.** Güncelleyicinin Certbot yenileme düzeltmesi (Frankfurt'un 16 Ekim 2026 güncellemesi), tipli `update_finishing_scheduler` kodu, sakin "Güncelleme tamamlanıyor" görünümü ve kurtarmayla gelen başarının "güncellendi" olarak gösterilmesi, temiz kopyalanan yapı satırı; alpha.91'in ikinci sunucu işini de getirir. Bir yerel laboratuvar kaydı, set19. Sahip iki kurulu sunucuyu da alpha.90'dan bu sürüme panelin kendi güncelleme ekranından güncelledi; ikisi de sürümü, commit'i ve beş tamamlanmış adımlı bir kartı gösterir, Frankfurt da hata ve kurtarma olmadan (iki ekran görüntüsü, yaklaşık 19:10Z). Güncelleme sırasındaki canlı adım görünümü, Frankfurt'un Alan adları'ndaki altyapı bölgesi satırı, Boston'un posta genişletmesi, lisans sayfası, Agent'ın sürümü ve `postconf -n` bildirilmedi. Sürümü hazırlayan kişi hiçbir kurulu sunucuyu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.92.tr.md). İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 16 | `v0.1.0-alpha.93` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **16 Ekim 2026'da yayımlandı (etiket `0897ee92` üzerinde; altı dosya; portalı sürümü hazırlayan kişi yayımladı); numarayı, sahibin 13 Ekim 2026 tarihli kalıcı talimatıyla sürümü hazırlayan seçti.** alpha.92'deki kurulu sunuculardan altı küçük düzeltme: doğrulanmış daha büyük bir profille doğrulanan Temel Posta, sakin bir "Web postayı onar" düğmesi, doğrulanmış posta için düz sözler, hiç posta bileşeni olmayan posta paketi için "Kurulu değil", Son etkinlikte profil adları, doğru söylenen sayılar. Sahibin 16 Ekim 2026 talimatıyla gerçek sistem kaydı yok. Sürüm zincirinin ilk koşusu yanlış commit'i etiketledi ve henüz hiçbir sürüm yokken CI tarafından reddedildi; ikinci koşu bu sürümü üretti (ayrıntı sürüm notlarında). Boston ve Frankfurt bu yazılırken alpha.92'deydi, henüz güncellenmemişti; kurulu bir sunucudan hiçbir şey kaydedilmedi. Sürümü hazırlayan kişi hiçbir kurulu sunucuyu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.93.tr.md). İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 17 | `v0.1.0-alpha.94` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **17 Ekim 2026'da yayımlandı (etiket `d506a05e` üzerinde; altı dosya; portalı sürümü hazırlayan kişi yayımladı); numarayı, sahibin 13 Ekim 2026 tarihli kalıcı talimatıyla sürümü hazırlayan seçti.** Her Bileşenler kategorisinin başında Hazır paketler ve Panoda tek bir Hazır paketler kartı (D-034), Bileşenler renk düzeltmeleriyle. Sahibin 16 Ekim 2026 talimatıyla gerçek sistem kaydı yok. Sürüm zinciri temiz çalıştı. Boston ve Frankfurt bu yazılırken alpha.92'deydi, henüz güncellenmemişti; kurulu bir sunucudan hiçbir şey kaydedilmedi. İncelemede bulunan üç küçük iş açık bırakıldı (sürüm notları, "Yapılmayanlar"). Sürümü hazırlayan kişi hiçbir kurulu sunucuyu ölçmedi; paket sırası gerçek bir Agent'a karşı çalışmadı; hiçbir P0 işi kapanmaz ya da ilerlemez; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.94.tr.md). İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 18 | `v0.1.0-alpha.95` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **17 Ekim 2026'da yayımlandı (etiket `5f3cb1a2` üzerinde; altı dosya; portalı sürümü hazırlayan kişi yayımladı); numarayı, sahibin 13 Ekim 2026 tarihli kalıcı talimatıyla sürümü hazırlayan seçti.** Her sunucuda aynı hazır paket listesi, her çipte durumuyla (sahibin 17 Ekim 2026 kararı, D-034 değişikliği), Pano kartı ve çipler için tek sayma kuralı, alpha.94'ün açık üç inceleme maddesi kapandı, satır eylemleri için tek çerçeveli simge düğmesi ve dur işaretli Durdur simgesi, çizgilerden oluşan sürüm sütunu yok, Roundcube kalıntılarını temizleme (satırda yalnız Panel'in yarım kalmış kurulum ya da kaldırma kaydıyla sunulur), kutu, kenar çubuğu rozeti ve sayfa için tek Alan adları sayısı, sade kenar çubuğu sayıları ve bağımsız incelemenin on düzeltmesi (web 1599 ve Go 7124 test geçti; tarayıcı 20. grubu inceleme düzeltmelerinden sonra yeniden çalıştırılmadı). Şema, Agent ya da güncelleyici değişikliği yok, bu yüzden gerçek sistem kaydı yok. Açık: her bileşen için kurulu paket sürümleri okunmuyor ve beş küçük iş sonraki bir sürüme bırakıldı (sürüm notları, "Yapılmayanlar"). Sürüm zinciri temiz çalıştı. Sahip Boston ve Frankfurt'u alpha.94'e güncelledi ve bu sürümün düzelttiği ekran görüntülerini gönderdi; kurulu bir sunucuda alpha.95'ten hiçbir şey kaydedilmedi. Sürümü hazırlayan kişi hiçbir kurulu sunucuyu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.95.tr.md). İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 19 | `v0.1.0-alpha.96` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **17 Ekim 2026'da yayımlandı (etiket `08faa91e` üzerinde; altı dosya; portalı sürümü hazırlayan kişi yayımladı); numarayı, sahibin 13 Ekim 2026 tarihli kalıcı talimatıyla sürümü hazırlayan seçti.** Panel daha yeni imzalı bir sürümü kendiliğinden arar (başladıktan yaklaşık 2 dakika sonra, sonra her 12 saatte bir; salt-okur, sınırlı, geri çekilmeli, Ayarlar'dan kapatılabilir; D-035) ve yöneticilere sakin bir dille söyler: kenar çubuğunda küçük bir bağlantı, "Sonra hatırlat" olan tek sessiz Pano satırı, Ayarlar gezinmesinde bir nokta; asla alarm rengi yok ve başarısız denetim için güncelleme kartının dışında hiçbir şey yok. Güncelleme kartı güncellemede yardımcı olmak için yeniden kuruldu: tek durum satırı, en çok tek bildirim, sade bir "Güncellemeden önce" listesi, tek dolu düğme. Hiçbir şey kendiliğinden güncellenmez. Bilinmeyen iki salt-okur denetim adımı için metinler, genel bir nedenin altında sunucunun ilk tanı satırı ve alpha.95'in dört açık işi kapandı. Sıra 96, şema 44, geçiş yok; Agent ya da güncelleyici değişikliği yok, bu yüzden gerçek sistem kaydı yok. Açık: kurulu bir sunucuda hiçbir şey ölçülmedi ve zamanlanmış denetim gerçek bir Agent'a ya da gerçek sürüm sunucusuna karşı çalışmadı; Frankfurt'un alpha.95 salt-okur denetim durmasının nedeni bilinmiyor (Ayrıntılar metni sahipten bekleniyor); her bileşen için kurulu paket sürümleri okunmuyor. Aynı gün bağımsız bir incelemeden sonra düzeltildi: keşif, bir güncelleme kabul edilmiş ya da sürüyorken asla yazmaz ve atlanma yalnız bellektedir. Son ağaç: Go 7147 geçti, 0 başarısız, 43 atlandı; web 1623 geçti, 0 başarısız; derleme bütçesi içinde. Sürüm zincirinde hiçbir sürümü etkilemeyen iki olay oldu (güncelleme kartının metnini yansıtan bir deneme düzeneği güncellenmemişti; bir yardımcının çalışmasından kalan başıboş bir git ayarı sürümü hazırlayanın makinesinde git'i bir süre durdurdu); ikisi de düzeltildi ve zincir yeniden çalıştırıldı. Sahip Boston ve Frankfurt'un alpha.95'e güncellemesini başlattı; Frankfurt'unki salt-okur denetimde durdu ve alpha.94'te kaldı (neden bilinmiyor, Ayrıntılar bekleniyor), Boston'un sonucu bildirilmemişti. Kurulu bir sunucuda alpha.96'dan hiçbir şey kaydedilmedi ve alpha.96, hâlâ alpha.95'te olan bir panele kendini duyuramaz. Ayrıca açık: Türkçe ekran katalogları neredeyse dolu; sunucu meşgulken bellekte tutulan elle denetim sonucu yeniden başlatmada kaybolur; tarayıcı 21. grubu son inceleme düzeltmelerinden sonra yeniden çalıştırılmadı. Sürümü hazırlayan kişi hiçbir kurulu sunucuyu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.96.tr.md). Herhangi bir yayımdan önce imzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 20 | `v0.1.0-alpha.97` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **21 Ekim 2026'da yayımlandı (etiket `0c1a8917` üzerinde; altı dosya; portalı sürümü hazırlayan kişi yayımladı); numarayı, sahibin 13 Ekim 2026 tarihli kalıcı talimatıyla sürümü hazırlayan seçti.** Paket veritabanının salt-okur bir Agent sorgusundan her bileşen için kurulu paket sürümleri (D-036): Bileşenler satırlarında kısa biçim, her bileşen sayfasının başlığında kaynağıyla tam sürüm, paketler farklıysa "birden çok sürüm", bilinmiyorsa hiçbir şey, paket yöneticisi meşgulken önceki okuma korunur ve işaretlenir. Ekran kataloğu kendi bütçeleri olan (en az %25 pay) dokuz parçaya bölündü. Frankfurt'un alpha.95 durmasının meşgul bir paket yöneticisi (Debian'ın otomatik paket güncellemeleri) olduğu doğrulandı; durdurma penceresi ve güncelleme kartı artık bunu söylüyor, bir salt-okur denetim durması sınırlı, temizlenmiş bir tanı satırı tutuyor, `compatibility` adımının sözleri var ve bir adımın nedeni genel neden yerine kendi sözlerini bekliyor. Tarayıcı taklitleri sürümleri yalnız yeni alanların bildireceği biçimde bildiriyor; 22. grup eklendi. Bir Agent değişikliği (salt-okur yetenek ve RPC politikası); güncelleyicinin değiştirme yolu değişmedi, bu yüzden gerçek sistem kaydı yok. Sıra 97, şema 44, geçiş yok. Sürümden önce üç bağımsız inceleme turu yapıldı ve sürüm zinciri sorunsuz çalıştı. Sahibin 21 Ekim 2026 tarihli ekran görüntüsü Boston'un alpha.96'da olduğunu gösteriyor; Frankfurt'un alpha.95 durmasının saklanan satırı, paket yöneticisinin meşgul olduğunu doğruladı; sahip ayrıca GitHub hesabının adını değiştirdi (depo artık `alicelik77/celikpanel`). Açık: sürümler hiçbir kurulu sunucuda ölçülmedi (açık iş ancak sahip bunları Boston ve Frankfurt'ta gördüğünde kapanır); kritik açılış yolunda 1,8 KiB bütçe kaldı; genel portal hâlâ `celikbros/...` GitHub adreslerine bağlanıyor (yönlendirilirler); Ayarlar menü düzeni önerisi sahibin kararını bekliyor; Frankfurt'un alpha.95 durmasından sonraki güncellemesi bildirilmedi. Sürümü hazırlayan kişi hiçbir kurulu sunucuyu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.97.tr.md). İmzalı dosyalar ve kurtarma uyumu doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 21 | `v0.1.0-alpha.98` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **22 Ekim 2026'da yayımlandı (etiket `c249a9ba` üzerinde; altı dosya; portalı sürümü hazırlayan kişi yayımladı); numarayı, sahibin 13 Ekim 2026 tarihli kalıcı talimatıyla sürümü hazırlayan seçti.** Yalnız gezinme (D-037): Sunucu, DNS ve eş sunucular, Güvenlik (güvenlik duvarı, Fail2ban durumu, dışa açık hizmet denetimi) ve Bakım (sistem veritabanları) sayfalarını kazanır; Ayarlar Panel adresi ve HTTPS, Lisans, CelikPanel güncellemeleri ve Sunucu kurulumunu tutar; kişinin kendi iki faktörlü doğrulaması ve parolası kişisel menüdeki Hesabım'dadır. Eski `/settings?section=` bağlantıları yönlendirilir; bayiler ve müşteriler artık boş bir Ayarlar görmez; ürün içi bağlantılar, yönlendirme metinleri ve sunucunun yönlendirme eylemi adresleri yeni yerleri adlandırır; genel portalın GitHub bağlantıları artık `alicelik77`'yi gösterir. API, Agent, güncelleyici, şema, rol ya da yoklama değişikliği yok, bu yüzden gerçek sistem kaydı yok. Web 1697 geçti; Go 7156 geçti, 0 başarısız; yalnız ekranların gösterdiği retler "errors" katalog parçasına taşındıktan sonra kritik açılış yolu 361 KiB'den 329,16 (öncesinde 360,75). Sahibin 22 Ekim 2026 tarihli ekran görüntüsü Boston'un alpha.97'de olduğunu ve Bileşenler'de gerçek sürümlerin göründüğünü gösteriyor, D-036'nın kurulu bir sunucudaki ilk ölçümü; Frankfurt bildirilmedi. Önce bir bağımsız inceleme (12 bulgu ve bir bulgu daha, hepsi düzeltildi) ve yeniden bir denetim yapıldı; sürüm zinciri sorunsuz çalıştı. Bu, tümüyle sahibin kendi GitHub kimliğiyle yapılan ilk sürümdür (sürüm commit'i, etiket ve itmeler Mehmet Ömer Efe Çelik adınadır). Yayımda açık: yeni düzen hiçbir kurulu sunucuda görülmedi; yöneticinin kendi e-postasını değiştiren bir ekran yok; açık oturumlar yapılmadı; Frankfurt'un alpha.95 durmasından sonraki güncellemesi bildirilmedi. **Sahibin bildirimi, 22 Ekim 2026:** iki kurulu sunucu da alpha.98'de (Boston'un ve Frankfurt'un Panel sayfaları yeni menüyü gösteriyor); Frankfurt'un alpha.94'ten güncellemesi, meşgul bir paket yöneticisi yüzünden alpha.95'te durmasından sonra tamamlandı. Bu, ilk ve son açık maddeyi yanıtlar; e-posta maddesi alpha.99 adayı için kaynakta yapıldı. Sürümü hazırlayan kişi hiçbir kurulu sunucuyu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.98.tr.md). İmzalı dosyalar ve kurtarma uyumu herhangi bir yayımdan önce doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 22 | `v0.1.0-alpha.99` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **22 Ekim 2026'da yayımlandı (etiket `7ce52a17` üzerinde; altı dosya; portalı sürümü hazırlayan kişi yayımladı); numarayı, sahibin 13 Ekim 2026 tarihli kalıcı talimatıyla sürümü hazırlayan seçti.** Giriş yapmış kişi kendi e-posta adresini değiştirir (D-037 değişikliği): Hesabım'da bir "E-posta adresim" kartı (`/account#email`) ve ek kullanıcı için kişisel menüde bir e-posta değiştirme öğesi; kendi parolasını değiştirebilen her rol için `PUT /api/v1/auth/email`, mevcut parola (parola değiştirmeyle paylaşılan tek yeniden kimlik doğrulama sınırı), D-029 istek kimliği koruması (koruduğu ilk `PUT`; saklanan özet yalnız yeni adresi tutar), 22 Ekim 2026 güvenlik incelemesinden sonra aynı doğrulayıcıdaki iki iletişim kapısı (panel sertifikası ve kurulum planı), panel sertifikasının kendi adres doğrulayıcısı, bir adres bir hesap, karşılaştır-ve-yaz yazımı, süren oturumlar ve adressiz bir denetim kaydıyla. Panel sertifikasının eksik iletişim reti ve kurulum planının iletişim engeli kişiyi Hesabım'a gönderir; bir e-posta değişikliği hiçbir sertifika istemez; lisans kapısı değişmedi. Agent, güncelleyici, şema, yoklama, bileşen ya da katalog parçası bölünmesi değişikliği yok; bu yüzden gerçek sistem kaydı yok ve sürüm kurtarma düzeneği çalıştırılmadı. Go `CelikPanel-S2-Debian` konuğunda aday ağaçta `go test ./cmd/panel/ ./internal/...` (-timeout 45m, CGO kapalı): 64 paket geçti, 2895 üst düzey test geçti, 42 atlandı, 0 başarısız (4279 alt test geçti); gofmt ve go vet temiz; web `npm test` 1709 testin 1709'u geçti (yeni `tests/own-email-mounted.test.mjs`: İngilizce ve Türkçe 11 test; Ayarlar'da sertifika retinin bandı için yeni bir bağlı test; ek kullanıcının menü öğesi), `npm run build` her bütçenin içinde geçti (kritik açılış yolu 361 KiB'nin 329,93'ü); tarayıcı denetimi 24 8 yapılandırmanın her birinde 13 durum (104 ekran görüntüsü), iki kez bakıldı: ilk bakış telefonda ret bandının düğmesini 28 px buldu, artık en az 44 px; ikinci bakış başka bir şey bulmadı; kişisel menüdeki dil seçici (telefonda 28 px) bu sürümden eskidir ve değişmedi; ekran görüntüleri ve tarayıcı sürücüsü sonra silindi. Sahibin 22 Ekim 2026 bildirimi: iki kurulu sunucu da alpha.98'de ve Frankfurt'un alpha.94'ten güncellemesi tamamlandı. Sürümden önce iki bağımsız güvenlik incelemesi turu yapıldı (bütün bulgular düzeltildi) ve sürüm zinciri sorunsuz çalıştı. Açık: e-posta değiştirme hiçbir kurulu sunucuda ölçülmedi; yeni adres bir iletiyle doğrulanmaz; açık oturumlar yapılmadı; kayıtlı sınırlar duruyor (yalnız harf büyüklüğüyle ayrılan çift adres yarışı, Let's Encrypt'in herkese açık olmayan alan adlarını reddetmesi, `--create-admin`'in doğrulama yapmaması); kurulum planının iletişim engeli her plan için hâlâ geçerli. Sürümü hazırlayan kişi hiçbir kurulu sunucuyu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.99.tr.md). İmzalı dosyalar ve kurtarma uyumu herhangi bir yayımdan önce doğrulanır; kurulu panel güncellemesini yalnız kullanıcı başlatır. |
| 23 | `v0.1.0-alpha.100` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **22 Ekim 2026'da yayımlandı (etiket `3eeff245` üzerinde; altı dosya; portalı sürümü hazırlayan kişi yayımladı); numarayı, sahibin 13 Ekim 2026 tarihli kalıcı talimatıyla sürümü hazırlayan seçti.** Kaldırma penceresi, salt-okunur bir Panel yanıtından ve kaldırma yolunun kendi koşullarından bir kaldırmanın bu sunucuda neyi etkileyeceğini ve neyi silip neyi bıraktığını adlandırır; Bileşenler'in ilk ziyareti Kurulu görünümü açar; Sunucu kurulumunun Sunucu altında, Bileşenler'in hemen altında kendi sayfası vardır ve Ayarlar'da üç bölüm kalır (D-037 değişikliği; geniş Bileşenler yeniden tasarımı önerildi ve geri çekildi). İlk üç basamaklı ön sürüm numarası: sürümlerin metin olarak sıralandığı bir yer bulunmadı; testler sürümlerin karşılaştırıldığı her yerde alpha.100 > alpha.99 olduğunu kanıtlar. Güncelleyicinin değişiklik yolunda ya da şemada değişiklik yok, bu yüzden yerel kayıt yok; sıra 100, şema 44. Go `CelikPanel-S2-Debian` konuğunda `go test ./cmd/panel/ ./internal/...` (-timeout 45m, CGO kapalı): 64 paket tamam, 2913 üst düzey test geçti, 42 atlandı, 0 başarısız (4282 alt test geçti); temiz bir mount ad alanında `go test ./cmd/agent/...`: 1821 üst düzey test geçti, 29 atlandı, 0 başarısız (2838 alt test geçti); gofmt temiz ve `go vet ./cmd/... ./internal/...` temiz; web 1740 testin 1740'ı geçti; derleme bütçelerin içinde (açılış yolu 361 KiB'nin 331,08 KiB'i); tarayıcı grubu 25'e iki kez bakıldı. Önce üç bağımsız inceleme turu yapıldı (bulguların hepsi düzeltildi; kaldırmanın davranışının değişmediği doğrulandı) ve hiçbir sürümü etkilemeyen bir olaydan sonra sürüm zinciri yeniden çalıştı (kararlar kaydındaki düz bir test komut satırı Go araç zinciri sözleşmesini durdurdu; cümle yeniden yazıldı). Açık: alpha.99 ve alpha.100'den hiçbiri kurulu bir sunucuda ölçülmedi; bir dağıtım paketinin kaldırma betiğinin sildikleri iddia edilmez; kurulum planının iletişim engeli her plan için hâlâ geçerli. Sürümü hazırlayan kişi kurulu sunucu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.100.tr.md). Her yayından önce imzalı ürünleri ve kurtarma uyumluluğunu doğrulayın; kurulu panel güncellemelerini yalnız kullanıcı başlatır. |
| 24 | `v0.1.0-alpha.101` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **22 Ekim 2026'da yayımlandı (sürüm commit'i `f860053b`; ön sürüm 23:13:34Z'de; portalı sürümü hazırlayan kişi yaklaşık 23:22Z'de yayımladı).** Hazır paket, bir hizmet ile ona eşlik eden araçlardır (D-034 değişikliği; sahibin Frankfurt'un alpha.100 ekranlarından sonraki 22 Ekim 2026 kararı): "PostgreSQL + phpPgAdmin" ve "MariaDB + phpMyAdmin" tek bileşenli veritabanı paketlerinin ve eklentilerinin yerini alır (kimlikler korunur, ad kodları değişir); bir aracın üzerinde çalıştığı web sunucusu ve PHP-FPM başka bir bileşenin doldurduğu rolü kullanır; sistemin sunmadığı bir parça paketin tamamını engeller (Arch'ta phpPgAdmin); paketler Panel'e derlenmiş kalır; Go'daki bir kayıt sözleşmesi testi kuralı zorlar. Kurulu paketin penceresi her parçanın durumunu ve sürümünü söyler; Doğrula geri çekildi (Yeniden tara yeniden okur; posta Onar'ı korur). Sürümün kısa biçimi Debian'daki bir "really" sürümünü doğru okur (Frankfurt'ta phpMyAdmin "5.2.2-really…"; D-036 notu) ve tek bir çalışma ortamı sürümü artık sessizce kırpılmaz. Agent, güncelleyici, sürüm kurtarma ya da şema değişikliği yok, bu yüzden yerel kayıt yok; sıra 101, şema 44. Go 7.199 geçti, 44 atlandı, 0 başarısız; web 1.745/1.745; derleme bütçeler içinde; şeritler ve pencereler 1440 ve 390 px'te tarayıcıda incelendi, bir kusur düzeltildi ve yeniden bakıldı. Sürüm sırası ilkesi, indirme portalı ve imzalı sürüm manifesti sözleşmeleri geçti. Yayımdan önce hazırlayan kişi dosyaları denetledi (sağlama toplamları, manifest, imza, arşiv üyeleri, `get.sh` sabiti 101, politika 100'den sonra 101, içerik korumaları, arayüz paketi `app-EnAd5I-6.js`); portal paketi iki kez bayt bayt aynı derlendi ve genel doğrulama 26/26 ile yayımlandı. Sahip iki kurulu sunucuyu da alpha.100'de görmüştü; alpha.101 ikisinde de yok. Açık: alpha.101'den hiçbir şey kurulu bir sunucuda ölçülmedi (sahibin güncelledikten sonraki gözlemi); kurulum planının iletişim e-postası gereksinimi her sunucu planı için geçerli (karar bekliyor); paketler için bir veri kataloğu sahibe bırakıldı. Sürümü hazırlayan kişi kurulu sunucu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.101.tr.md). Her yayından önce imzalı ürünleri ve kurtarma uyumluluğunu doğrulayın; kurulu panel güncellemelerini yalnız kullanıcı başlatır. |
| 25 | `v0.1.0-alpha.102` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **23 Ekim 2026'da yayımlandı (sürüm commit'i `085cc400`; ön sürüm 09:50:14Z'de; portalı sürümü hazırlayan kişi yaklaşık 10:02Z'de yayımladı).** Sahip kurulum planının iletişim e-postasının her planda zorunlu kalmasına karar verdi (D-021 değişikliği, 23 Ekim 2026: ilk kurulum her zaman panelin HTTPS sertifikasını ister) ve adresin kurulumda denetlenmesini onayladı: kurucunun istemi, kimlik bilgisi dosyası ve (hiçbir şey kurulmadan çalışan) yalnız-doğrulama denetimi sertifika iletişim doğrulayıcısını kullanır; reddedilen istem yanıtı iki dilli bir satırla yeniden sorulur, reddedilen dosya neyin düzeltileceğini söyleyerek kurulumu durdurur; adres kanonik biçimde saklanır; ret durumunda mevcut yönetici değişmez; mevcut kurulumlar yeniden denetlenmez. Başka hiçbir yol yönetici oluşturmadığı için ekip üyesi denetimi değişmez. Agent, güncelleyici, arayüz ya da şema değişikliği yok, bu yüzden gerçek sistem kaydı yok; sıra 102, şema 44. Go 7.219 geçti, 44 atlandı, 0 başarısız; kabuk sözleşmeleri ve çevrimdışı sürüm kurtarma düzeneği (1.109 test, 1 atlandı) geçti. Yayımdan önce hazırlayan kişi dosyaları denetledi (sağlama toplamları, manifest, imza, arşiv üyeleri, `get.sh` sabiti 102, `install.sh` etiketinkidir, politika 101'den sonra 102, içerik korumaları, Panel ikilisinin kurucunun yeni e-posta iletisini taşıması); portal paketi iki kez bayt bayt aynı derlendi ve genel doğrulama 26 istekten 26'sıyla yayımlandı. Sahip Boston'ı ve Frankfurt'u en son alpha.100'de gözlemledi; alpha.101 ve alpha.102 ikisinde de değil. İletişim e-postası açık işi sahibin kararıyla kapandı (zorunlu, kurulumda denetlenir). Açık: kurulu bir sunucuda ya da gerçek bir ilk kurulumda hiçbir şey ölçülmedi (sahibin güncelledikten sonraki gözlemi); sahibin iki sunucuyu Beta 1'de temiz yeniden kurması yaklaşan kabul adımıdır, yayımlanmış bir iddia değil; paketler için bir veri kataloğu sahibe bırakıldı. Sürümü hazırlayan kişi hiçbir kurulu sunucuyu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.102.tr.md). Her yayından önce imzalı ürünleri ve kurtarma uyumluluğunu doğrulayın; kurulu panel güncellemelerini yalnız kullanıcı başlatır. |
| 26 | `v0.1.0-alpha.103` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisine bakın). **23 Ekim 2026'da yayımlandı (sürüm commit'i `f780d5f0`; ön sürüm 14:08:46Z'de; portalı sürümü hazırlayan kişi yaklaşık 14:17Z'de yayımladı).** Güncelleme ekranı açılınca, bilinen sonuç on dakikadan eskiyse ve otomatik denetim açıksa yeniden denetler (D-035 değişikliği, 23 Ekim 2026: Frankfurt'un ekranı alpha.102 yayımdayken alpha.101'i sundu): zamanlamanın atlama ve yazma kurallarıyla, yalnız yöneticilere açık yeni bir okuma, aynı anda tek sürüm denetimi, bilinen teklifi koruyan ve Başlat'ı tutan görünür bekleme; kapalıyken hiçbir yere sorulmaz. Durdurulan güncellemenin açık bildirimi kartı artık boşaltmaz (Boston): teklif, nedeniyle önceki deneme ve paket yöneticisinin durumu gösterilir, Başlat bildirimi bekler; güncelleme kilidi değişmedi. Agent, güncelleyici ya da şema değişikliği yok, bu yüzden gerçek sistem kaydı yok; sıra 103, şema 44. Go 7.229 geçti, 44 atlandı, 0 başarısız; web 1.757 geçti; tarayıcı 26. grup; çevrimdışı sürüm kurtarma düzeneği (1.109 test, 1 atlandı) ve kabuk sözleşmeleri geçti. Çekme isteğinden önce bağımsız bir inceleme bir zorunlu düzeltme (açık bir durdurma bildirimi, sayfa yenilemeleri boyunca açılış denetimini devre dışı bırakıyordu) ve daha küçük bulgular buldu; hepsi düzeltildi. Yayımdan önce hazırlayan kişi dosyaları denetledi (sağlama toplamları, manifest, imza, arşiv üyeleri, `get.sh` sabiti 103, `install.sh` etiketinkidir, politika 102'den sonra 103, içerik korumaları, Panel ikilisi yeni açılış denetimi yolunu taşır); portal paketi iki kez bayt bayt aynı derlendi ve genel doğrulama 26 istekten 26'sı ile yayımlandı. Frankfurt'u sahip alpha.100'den alpha.102'ye başarıyla güncelledi; Boston'ın alpha.102 güncellemesi meşgul bir paket yöneticisi yüzünden hiçbir şey değişmeden durdu ve Boston bilindiği kadarıyla hâlâ alpha.100'de; alpha.103'ü çalıştırdığı bilinen bir kurulu sunucu yok. Açık: kayıtlı bilinen eksikler; kurulu bir sunucuda ya da gerçek sürüm sunucusuna karşı hiçbir şey ölçülmedi (sahibin güncelledikten sonraki gözlemi, Boston'ın yeniden denemesi dahil); sahibin Beta 1'de iki sunucuyu da temiz yeniden kurması yaklaşan kabul adımıdır, yayımlanmış bir iddia değil; paketler için bir veri kataloğu sahibe bırakıldı. Kurulu bir sunucuyu sürümü hazırlayan kişi ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; yayımlanma kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.103.tr.md). Herhangi bir yayımdan önce imzalı yapıtları ve kurtarma uyumluluğunu doğrulayın; kurulu panel güncellemelerini yalnız kullanıcı başlatır. |
| 27 | `v0.1.0-alpha.104` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisi). **Yayımlandı, 23 Ekim 2026 (sürüm commit'i `98c4750b4`; ön sürüm 22:03:19Z; portal yaklaşık 22:10Z).** 23 Ekim 2026 Frankfurt olayından sonra (PHP-FPM 8.4'ü kaldırmak phpMyAdmin'i sildi, web postasını ve phpPgAdmin'i durdurdu; D-037 değişikliği): her paket kaldırma paket yöneticisinin kendi benzetimiyle planlanır ve adını söylemediği bir şeyi kaldıracaksa, hiçbir unit durmadan reddedilir; gerçek kaldırma benzetimi yapılan tam listeyi tek kilit altında çalıştırır. Web postası, phpMyAdmin ve phpPgAdmin nginx satırlarının adını verdiği PHP sürümünde kalır ve yalnız aracın Yönet penceresinden, eklentileri sağlanarak ve kendi soketlerinden kanıtla ya da bayt bayt geri almayla taşınır; kaldırma pencereleri ek kaybı, araçları ve siteleri adlandırır ve "taşı, sonra kaldır" sunar; sürüm listesi her sürümü kimin kullandığını söyler; PHP'si eksik araç "Hazır değil" der; phpMyAdmin'in Debian 13 sürümü 5.2.2 okunur. Agent kaldırma yolu değişti: atılabilir bir Debian 13 sanal makinesinde gerçek sistem kaydı. Sıra 104, şema 44. Agent 4.702 geçti; Go 7.238 geçti, 44 atlandı, 0 başarısız; web 1.772 geçti; tarayıcı 27. grup; kabuk sözleşmeleri ve çevrimdışı sürüm kurtarma düzeneği (1.109 test, 1 atlandı) geçti. Açık: kurulu bir sunucuda hiçbir şey ölçülmedi; pacman bileşen testleriyle; Roundcube'un taşınması sanal makinede koşturulmadı. Sürüm hazırlayıcı hiçbir kurulu sunucuyu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; aday kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.104.tr.md). Herhangi bir yayından önce imzalı yapıtları ve kurtarma uyumluluğunu doğrulayın; kurulu panel güncellemelerini yalnız kullanıcı başlatır. |
| 28 | `v0.1.0-alpha.105` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisi). **Yayımlandı, 24 Ekim 2026 (sürüm commit'i `0a51195cd`; ön sürüm 09:38:34Z; portal yaklaşık 09:45Z).** Paketler her parçanın sürümünü gösterir ve sahibe değiştirtir; önerilen işaretlenir, asla zorlanmaz (D-034 değişikliği: öner, uyar, asla dayatma); çalışamayacak bir PHP hiçbir şey değişmeden reddedilir, sınanmamış olan uyarılır; PHP araçları ilk kurulumda doğrulanmış bir yedekle kanıtlanır, olmazsa "Hazır değil"; bir kurulumun kendi benzetimi başka bir PHP'yi, Apache'yi, başka bir bileşeni ya da bir veritabanı sunucusunu adlandırır ve onaylanana kadar Kur'u tutar, kurmadan önce paket kilidi altında yeniden denetlenir. Agent kurulum yolu değişti: atılabilir bir Debian 13 sanal makinesinde gerçek sistem kaydı. Sıra 105, şema 44. Agent 4723 geçti, 29 atlandı (temiz bir bağlama ad alanında); Go 7243 geçti, 44 atlandı; web 1796 geçti; üretim derlemesi bütçelerinin içinde. Açık: kurulu bir sunucuda hiçbir şey ölçülmedi; pacman bileşen testleriyle; dört kurulum yolu onayın dışında. Sürüm hazırlayıcı hiçbir kurulu sunucuyu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; aday kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.105.tr.md). Herhangi bir yayından önce imzalı yapıtları ve kurtarma uyumluluğunu doğrulayın; kurulu panel güncellemelerini yalnız kullanıcı başlatır. |
| 29 | `v0.1.0-alpha.106` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisi). **Yayımlandı, 24 Ekim 2026 (sürüm commit'i `a8f90616f`; ön sürüm 12:36:00Z; portal yaklaşık 12:40Z).** Kaldırma hangi sürüm olduğunu söyler: birden çok sürümü olan çalışma ortamı önce sorar; her birini kimin kullandığı ve ayrı "Tüm sürümler"; her başlık neyin gideceğini söyler. Her kaldırma penceresi yanıtla başlar, nedenler her biri bir kez, bağlantılarla yapılabilecekler, teknik kısım Ayrıntılar altında; reddedilen kaldırma Kapat ve "Kaldırılamaz" sunar (D-037 değişikliği). Yalnız web; sıra 106, şema 44. Web 1805 geçti; üretim derlemesi bütçelerinin içinde; hiçbir Go paketi değişmedi. Açık: kurulu bir sunucuda hiçbir şey ölçülmedi. Sürüm hazırlayıcı hiçbir kurulu sunucuyu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; aday kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.106.tr.md). Herhangi bir yayından önce imzalı yapıtları ve kurtarma uyumluluğunu doğrulayın; kurulu panel güncellemelerini yalnız kullanıcı başlatır. |
| 30 | `v0.1.0-alpha.107` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisi). **Yayımlandı, 24 Ekim 2026 (sürüm commit'i `2e68e6039`; ön sürüm 21:06:26Z; portal yaklaşık 21:13Z).** D-038'in on iki açığı tek sürümde kapatıldı: üretici depoları yalnız sahibi tarafından depo kartından, önce gösterilerek sınırlanır (bir dağıtım paketinin yerine geçmek adıyla reddedilir, kurulumlar tam varsayılanı alır), işletim sisteminin güvenlik güncellemeleri üretici kaynakları için onaylanmış bir ek dosyayla gösterilir, veritabanı motorları purge edilmeden kaldırılır, Roundcube güncellemeleri ve Node.js yama bildirimleri kanıt ve geri almayla, yeniden başlatmalar ve yeniden açılış, tarihli bir destek tablosu, sitenin kullanıcısıyla çalışan yeni Node.js uygulamaları, denetim ayrıntıları, depo kartı ve desteklenen işletim sistemi listesi. Agent yolları değişti: atılabilir bir Debian 13 sanal makinesinde gerçek sistem kaydı. Sıra 107, şema 45. Agent 4771 geçti, 29 atlandı; Go 7925 geçti, 45 atlandı, 0 başarısız; web 1844 geçti; üretim derlemesi bütçelerinin içinde; tarayıcı grubu 30. Açık: kurulu bir sunucuda hiçbir şey ölçülmedi; pacman ve DNF bileşen testleriyle. Sürüm hazırlayıcı hiçbir kurulu sunucuyu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; aday kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.107.tr.md). Herhangi bir yayından önce imzalı yapıtları ve kurtarma uyumluluğunu doğrulayın; kurulu panel güncellemelerini yalnız kullanıcı başlatır. |
| 31 | `v0.1.0-alpha.108` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisi). **Yayımlandı, 25 Ekim 2026 (sürüm commit'i `f99ae9f3e`; ön sürüm 18:26:34Z; portal yaklaşık 18:35Z).** İki yol (varsayılan olarak işletim sisteminin paketleri; Sury ve PGDG yalnız sınırlama ve otomatik güncellemelerle onaylanmış tek bir işlem olarak, açık sunucularda eksik adımlar tamamlanır); yan yana PostgreSQL ana sürümleri (kendi portları, kanıtlı port değişiklikleri ve veritabanı taşımaları, bir küme veritabanı tuttuğu sürece reddedilen kaldırma); sahibin alpha.107 bulguları (her kurulum önizlenir, phpPgAdmin'in kanıtı, kaybolan bağlama yanıtı, Sury anahtarının bitişi, yerleşim, kenar çubuğu, web postası Güncelle'si, `sudo`); müşterilere sunulan sürümler, denendi işaretleri ve kaldırma izleri. Agent yolları değişti: atılabilir bir Debian 13 sanal makinesinde gerçek sistem kaydı. Sıra 108, şema 46. Agent 4822 geçti, 29 atlandı; Go 7945 geçti, 45 atlandı, 0 başarısız; web 1906 geçti ve üretim derlemesi bütçelerinin içinde; tarayıcı grubu 31. Açık: kurulu bir sunucuda hiçbir şey ölçülmedi; Ubuntu 24.04 sanal makine denemesi yok. Sürüm hazırlayıcı hiçbir kurulu sunucuyu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; aday kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.108.tr.md). Herhangi bir yayından önce imzalı yapıtları ve kurtarma uyumluluğunu doğrulayın; kurulu panel güncellemelerini yalnız kullanıcı başlatır. |
| 32 | `v0.1.0-alpha.109` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisi). **Yayımlandı, 25 Ekim 2026 (sürüm commit'i `c7a05c7dc`; ön sürüm 23:46:32Z; portal yaklaşık 23:52Z).** Frankfurt'un eski yapılandırmadan web postası güncellemesi (önce PHP denetim konumu), sonucu satırda kalan kalıcı bir işlem olarak güncelleme, gruplu kurulum onayları; web postasının arayüzü kendi adresine dek panelin kökeninde bekletilir. Agent web postası güncelleme ve kanıt yolları değişti: atılabilir bir Debian 13 sanal makinesinde gerçek sistem kaydı. Sıra 109, şema 46. Agent 4828 geçti, 29 atlandı; Panel 3448 geçti, 6 atlandı; web 1921 geçti; tarayıcı grubu 32. Açık: kurulu bir sunucuda hiçbir şey ölçülmedi; Ubuntu sanal makine denemesi yok. Sürümü hazırlayan kurulu bir sunucu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; aday kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.109.tr.md). Her yayından önce imzalı yapıtları ve kurtarma uyumluluğunu doğrulayın; kurulu panel güncellemelerini yalnız kullanıcı başlatır. |
| 33 | `v0.1.0-alpha.110` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisi). **Yayımlandı, 26 Ekim 2026 (sürüm commit'i `3abeb40d1`; ön sürüm 04:52:06Z; portal yaklaşık 04:58Z).** Sunucunun kendi nginx'iyle kendi adresinde web postası (salt okunur DNS ve güvenlik duvarı denetimi, certbot sertifikası ve yerel dosyayla tek onaylı işlem, HTTPS kanıtı, hatada geri alma); panelin `/webmail/` yolu yalnız yönlendirir. Ajan web postası ve sertifika yolları değişti: atılabilir Debian 13 sanal makinesinde gerçek sistem kaydı. Sıra 110, şema 46. Ajan 4840 geçti, 29 atlandı (`nobody` olarak da); Panel 3450 geçti, 6 atlandı; iç paketler geçer; web 1947 geçti; tarayıcı grubu 33. Açık: kurulu bir sunucuda hiçbir şey ölçülmedi; Ubuntu sanal makine denemesi yok; gerçek CA yok. Sürümü hazırlayan kurulu bir sunucu ölçmedi; hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; aday kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.110.tr.md). Her yayından önce imzalı yapıtları ve kurtarma uyumluluğunu doğrulayın; kurulu panel güncellemelerini yalnız kullanıcı başlatır. |
| 34 | `v0.1.0-alpha.111` sürüm incelemesi (yukarıdaki "Sürüm durumu — 10 Ekim 2026" bölümünde bu sürümün girdisi). **Yayımlandı, 29 Ekim 2026 (sürüm commit'i `34786df48`; ön sürüm 11:33:42Z; portal yaklaşık 11:44Z).** Tek sürümde Beta 1 kurulumu (alpha.111–.115 olarak planlanan): kurulum sihirbazı v2, kodla katılma, sahibin kendi DNS çifti, dış sağlayıcı ya da tek başına bir sunucu, canlı kayıt kuruluşu denetimi, DNS sayfası, kurulum bağlantısı, tek alıcıyla DNS'ten sonra posta, bekleme ve kurtarma metinleri. Önceki alfa kurulumlarından yükseltme yolu yok: test sunucuları yeniden kurulur. Sıra 111, şema 46. Ajan 4870 geçti, 29 atlandı, ortamdan gelen bilinen bir hata; Panel 3601 geçti, 6 atlandı; iç paketler geçer; web 1980 geçti; temiz kurulumdan dört laboratuvar sanal makine koşusu, dördüncüsü adayın ürün kodunda uçtan uca. Açık: sürüm notlarındaki bilinen sınırlar; lisans davranışı, IPv6 ve ters DNS gerçek sistemde ölçülmedi; kurulu bir sunucuda hiçbir şey ölçülmedi. Hiçbir P0 işi kapanmaz ya da ilerlemez; P0.1–P0.5 kısmi kalır; aday kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.111.tr.md). Her yayından önce imzalı yapıtları ve kurtarma uyumluluğunu doğrulayın; kurulu panel güncellemelerini yalnız kullanıcı başlatır. |
| 35 | `v0.1.0-alpha.112` sürüm incelemesi. **Yayımlandı, 29 Ekim 2026 (sürüm commit'i `95c23ef41`; ön sürüm 17:22:09Z; portal yaklaşık 17:28Z, genel kontrol 26/26).** Yalnız ilk kurulumu düzeltir: herkese açık `get.sh` komutu `runtime_unsafe_metadata` ile duruyordu, çünkü `umask 077` ile açma kurtarma kitlerini 0700/0600 bırakıyordu; ilk kurulum dalı artık arşivin izinlerini yalnız root'a ait hazırlık ağacında geri yükler, güncelleme dalının zaten yaptığı gibi. Giriş sınırı sözleşmesi (gerçek `get.sh`, imzalı test portalı) izinleri denetler. Sıra 112, şema 46. Kanıt: gerçek alpha.111 arşivi kurucunun doğrulayıcısınca önce reddedildi, sonra kabul edildi. Açık: herkese açık komutla tam laboratuvar kurulumu yok; ölçüm sahibin ilk kurulumudur. Hiçbir P0 işi kapanmadı veya ilerlemedi. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.112.tr.md). Kurulu panelleri yalnız kullanıcı günceller. |
| 36 | `v0.1.0-alpha.113` sürüm incelemesi. **Yayımlandı, 31 Ekim 2026 (sürüm commit'i `d3f3a323d`; ön sürüm 04:36:22Z; portal yaklaşık 04:40Z, genel kontrol 26/26).** CelikPanel başkalarına açılmadan önce sahibin sunucularının yeniden kurulacağı sürüm; Arch Linux sunucu seçeneği olarak eklenir. İlk gerçek kurulumların ve altı son laboratuvar kabul koşusunun bulduklarını düzeltir (D1–D12): her yerde sunucunun tam adı; alan adı eklerken SSL ve http→https; statikten PHP'ye geçiş; ziyaretçiye yazılım sürümü gösterilmez; Debian 13 Dovecot 2.4'te posta okuma; her gönderim hizmetinde ve PHP `mail()`'de DKIM imzası ve Rspamd; postası olan her alan adına kendiliğinden DKIM; certbot zamanlayıcısıyla yenileme (D-040); lisansın çevrim dışı süresi (D-039); resmi paketlerle ve PowerDNS ile Arch; çift sunucuda terminal işi gerektirmeyen bölge silme; bekleyen yayının kendiliğinden toparlanması; tek başına PowerDNS'te bölge silme; katalog yeniden damgalandıktan sonra silme; kurulumun meşgul sunucuyu bekleyip katılmadan sonra sürmesi; açılışta Panel'in systemd'yi beklemesi. Sıra 113, şema 46. Kanıt: beş sürümde dağıtım yapılandırma matrisi; `e8e7ab4e6` üzerinde 6. koşu, sahibin `get.sh` komutuyla kurulan Debian 13 + Ubuntu 24.04 (kodla katılma) ve tek başına Arch'ta tamamen temiz ([özet](deploy/e2e/dns-pair-acceptance/evidence/final-alpha113-run6-20261031/SUMMARY.md)). Açık: sürüm notlarındaki bilinen sınırlar; kurulu bir sunucuda hiçbir şey ölçülmedi. Hiçbir P0 işi kapanmaz ya da ilerlemez; aday kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.113.tr.md). Kurulu panelleri yalnız kullanıcı günceller. |
| 37 | `v0.1.0-alpha.114` sürüm incelemesi. **Yayımlandı, 2 Kasım 2026 (sürüm commit'i `e71a71bd3`; ön sürüm 00:07:54Z; portal yaklaşık 00:12Z, dış denetim 27/27).** İlk gerçek sunucuların gösterdiklerinin düzeltmeleri, kullanıcılar ve bayiler (planlar, kotalar, havuzlar, hesap verebilir "Olarak giriş yap", e-postayla parolamı unuttum ve davetler), Plesk ile küçük farklar (korumalı klasörler, yönlendirmeler, ofis dışı yanıtı, iki adımlı giriş kurtarma kodları, DNS genel görünümü), sahibin elindeki işletim sistemi güncellemeleri (Debian/Ubuntu otomatik ya da elle, Panel'de bekleyen güncellemeler, desteklenen sistemler sayfası), varsayılan olarak web sitesi olan ana alan adı, kodla katılan sunucuda posta ve yeni kurulumlar için 1923 panel portu ([D-041](docs/DECISIONS.tr.md); kurulu sunucular 2083'ü korur, eşli sunucu alpha.115'e kadar değişikliği reddeder). Laboratuvar koşu 1 ve 2'nin düzeltmelerini içerir (E1–E8, E-new-1..5 ve ekran bulguları). Sıra 114, şema 51 (047–051 geçişleri). Kanıt: Go 69 paket tamam (7897 test), Agent 5081 geçti, dağıtım sözleşmeleri, web 2215 geçti ve paket bütçesi; laboratuvar koşu 1 ve 2 (ikisi de yayımlanamaz, her bulgu düzeltildi); koşu 3 hedefli kontrol bekliyor. Açık: sürüm notlarındaki bilinen sınırlar (eşli sunucuda port değişikliği, joker karakterli sertifika, SMTP aktarıcısı, katılan sunucudaki davet postasının DKIM hizası); kurulu hiçbir sunucuda ölçüm yok. Hiçbir P0 işi kapanmaz veya ilerlemez; aday kabul değildir. | [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.114.tr.md). Kurulu panel güncellemelerini yalnız kullanıcı başlatır. |
| 38 | `v0.1.0-alpha.115` sürüm incelemesi. **Yayımlandı, 2 Kasım 2026 (sürüm commit'i `ac05968aa`; ön sürüm 10:22:27Z; portal yaklaşık 10:27Z, dış denetim 27/27).** Küçük düzeltme sürümü: ana alan adı değişince kurulum eski alan adının kayıt cevaplarını düşer ve reddedilen taslakta sunucunun nedenini söyler; panel sekmesi CelikPanel işaretini gösterir. Sahibin tercihiyle yalnız otomatik kontroller. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.115.tr.md). | Yayımlandı |
| 39 | `v0.1.0-alpha.116` sürüm incelemesi. **Yayımlandı, 2 Kasım 2026 (sürüm commit'i `3ab50130a`; portal yaklaşık 18:59Z, dış denetim 27/27).** Güvenlik: vekil site hedefi sunucunun içini gösteremez. Düzeltmeler: kurulum desteklenmeyen sistemi en başta reddeder; kurulum posta sertifikasını postadan önce alır; kurulumda yanıltıcı sertifika uyarısı yok; bayi/müşteri için VPN sayfası; kota açıkları kapandı. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.116.tr.md). | Yayımlandı |
| 40 | `v0.1.0-alpha.117` sürüm incelemesi. **Yayımlandı, 3 Kasım 2026 (sürüm commit'i `b22348ff8`; ön sürüm 02:08:57Z; portal yaklaşık 02:13Z, dış denetim 27/27).** Planlar, haklar ve hareket alanı (D-042): Sınırsız / Plan / Özel, sunucuda zorlanan haklar, gerçek kullanıma göre bayi havuzu; askıya alma ve bitiş tarihi; şifre değişimli devir; FTP-TLS/SFTP ve kapalı ortamda SSH; güvenlik acil durumu (D-043); postanın ilk andan güvenilir sertifikası; sertifika düğmesi yönlendirmesi. Şema 51'den 56'ya. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.117.tr.md). | Yayımlandı |
| 41 | `v0.1.0-alpha.118` sürüm incelemesi. **Yayımlandı, 4 Kasım 2026 (sürüm commit'i `70c61f9d7`; ön sürüm 00:29:10Z; portal yaklaşık 00:32Z, dış denetim 27/27). alpha.119 çalışması sırasında bulunan bir güvenlik düzeltmesi (yönetici yetkisi bir sitenin bağlarını izliyordu: servis uygulaması ortam dosyası, geri yükleme, arşiv, WordPress, kota uyarısı) etiketten önce birleştirildi ve laboratuvar 5. ve 6. turlarında yeniden denetlendi.** İşleyen plan sınırları (D-044): yalnız siteyi kapatan aylık web trafiği, yüklemeyi durduran ve 7 gün sonra askıya alan ölçülmüş disk (dosya, posta, veritabanı), %90 uyarılı posta kotası; sabitlenmiş ve denetlenen sürümlerle, yönetici sunma adımlı uygulama kataloğu (PrestaShop, Nextcloud, Drupal, Joomla, MediaWiki, phpBB); WordPress araçları (önce yedekli güncelleme, deneme kopyası); karantinalı ClamAV taraması; S3 uyumlu depolamaya ya da SFTP'ye şifreli uzak yedek; kapalı site hizmeti olarak n8n ve Open WebUI. Şema 56'dan 61'e. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.118.tr.md). | Yayımlandı |
| 42 | `v0.1.0-alpha.119` sürüm incelemesi. **Yayımlandı, 4 Kasım 2026 (sürüm commit'i `7e4ebeb49`; ön sürüm 06:17:49Z; portal yaklaşık 06:22Z, dış denetim 27/27). Laboratuvar 5. turu alpha.117'den 119'a doğrudan güncellemeyi Debian 13 ve Ubuntu 24.04'te denetledi.** Her rol için panelin içinde kullanım kılavuzu (ekrana göre "?", aramalı /help, atlanabilir ilk giriş turu, aynı kılavuz indirme sitesinde); site korumasında, yayımlamadan önce kanıtlanan site hizmetleri olarak yüklenen programlar (Go, Rust ya da sunucunun işlemcisi için başka bir program) ve Python web uygulamaları (WSGI/ASGI, dağıtımın Python'u, PyPI'den yalnız hazır paketle kurulum, sabitlenmiş gunicorn/uvicorn); site koruması (sürüme göre systemd ayarları, posta portu çıkış engeli, uygulama klasörünün root'a ait bağlaması, 3. kuşak) alpha.118 yapay zekâ uygulamalarına da, yöneticinin tek seferlik taşımasıyla; yalnız yöneticiye ait geliştirici araçları olarak Go ve Rust. Şema 61'den 63'e. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.119.tr.md). | Yayımlandı |
| 43 | `v0.1.0-alpha.120` sürüm incelemesi. **Yayımlandı, 4 Kasım 2026 (sürüm commit'i `bb3aa249d`; ön sürüm 09:54:22Z; portal yaklaşık 10:00Z, dış denetim 27/27).** Sahibin alpha.119 güncellemesinden sonra Bileşenler: kurulu olmayan çekirdek sunucu programları Kur düğmeli kendi satırını korur; güvenlik acil durumu adımları bileşenin kendi sayfasına ve Güvenlik sayfasına taşındı (rozet yalnız açıkken); Python sürümünü gösterir; sayfa `/components` adresinde, eski `/services` bağlantıları yönlendirilir. Şema değişmedi. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.120.tr.md). | Yayımlandı |
| 44 | `v0.1.0-alpha.121` sürüm incelemesi. **Yayımlandı, 4 Kasım 2026 (sürüm commit'i `ba0a53d11`; yalnız çalıştırıcıya özgü bir denetimin bir kez yeniden çalıştırılmasından sonra ön sürüm 13:40:33Z; portal yaklaşık 13:45Z, dış denetim 27/27).** Sahibin alpha.119/120 güncellemelerinden sonraki düzeltmeler: Ubuntu 24.04'te PGDG PostgreSQL 18, PGDG'nin `postgresql-common` ve `postgresql-client-common` paketlerini yalnız dağıtımın sürümü yetmediğinde adıyla ister (`libpq5` gibi vendor_shared olarak onaylanır; Debian 13 ve 17/16 yolları değişmedi); yanıt veremeyen kurulum denetimi nedenini, kimin ne yapacağını ve sonraki adımı söyler, etkin deponun paketi bulunamazsa listelerini bir kez tazeler; güncellemeden sonraki açılış işlerinin tuttuğu meşgul reddi bunu söyler; Güncelle düğmesi duran denemenin bildirimini salt-okur denetimden sonra kapatıp tek basışta başlatır; Ana sayfa sunucunun kendi adı genel DNS'te çözülmüyorsa söyler, bölge bu paneldeyse gözden geçirilen kaydı önerir. Şema değişmedi. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.121.tr.md). | Yayımlandı |
| 45 | `v0.1.0-alpha.122` sürüm incelemesi. **Yayımlandı, 4 Kasım 2026 (sürüm commit'i `f4f6252ff`; ön sürüm 20:54:41Z; portal yaklaşık 20:58Z, dış denetim 27/27).** Sahibin Boston sorusundan sonra tek Bileşenler listesi ("phpPgAdmin ve phpMyAdmin neden ayrı ayrı kurulamıyor?"): Kurulu/Katalog görünümleri kalktı; sunulan her bileşen kendi bölümünde, kurulular önce gösterilir, ilk ziyarette her bölüm açıktır (katlanan bölümleri tarayıcı hatırlar); kurulu olmayan bileşenin kendi kurulum penceresini açan Kur düğmesi vardır ya da neden kurulamadığı tek satırda yazar (çakışma, burada sunulmuyor; posta motorları posta kurulumuna, DNS motorları DNS sayfasına yönlendirir); kısmen kurulu hazır paket neyi ekleyeceğini adıyla söyler ("Ekle: phpPgAdmin"); dosya erişimi, virüs taraması, yapay zekâ uygulamaları, Python uygulamaları, VPN ve Güvenlik eksik bileşenin kurulum penceresine bağlanır; onaylanmadan hiçbir şey başlamaz. Şema değişmedi. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.122.tr.md). | Yayımlandı |
| 46 | `v0.1.0-alpha.123` sürüm incelemesi. **Yayımlandı, 5 Kasım 2026 (sürüm commit'i `d7b5f1ab5`; ön sürüm 07:19:47Z; portal yaklaşık 07:50Z, dış denetim 27/27).** Tek bileşen bağımlılık kuralı (D-045), önce kaldırmaya uygulandı: tek harita her bileşenin neyi gerektirdiğini, neyi sağladığını ve neyle çakıştığını bildirir; kaldırma ona bağlı her bileşeni, siteyi, veritabanını, posta kutusunu, uygulamayı, sertifikayı, VPN eşini ve karantinadaki dosyayı adıyla sayar ve reddeder (müşteri verisi hep reddedilir, zorlama yok); başka hiçbir şeyin kullanmadığı yaprak bileşenler sunucuda tek, kalıcı, sürdürülebilir `service_remove_together` işlemiyle birlikte kaldırılır, yenilenen sayfa ya da yeniden başlayan panel bu işleme yeniden bağlanır; kaldırılan bileşenin ya da sürümün teklifleri planlardan, bayi daraltmalarından ve özel setlerden geri çekilir; bağlı uygulama birimi olan Node.js sürümü reddedilir (`RUNTIME_UNITS_BOUND`); güvenlik acil durumu aynı bağımlıları gösterir; nftables olmayan Fail2ban, Güvenlik duvarı motorunu Kur düğmesiyle adıyla verir. Debian 12 / Ubuntu 22.04 kurulum düzeltmeleri (systemd 249'un 0777 özel soketi, birleşik /usr altında `/lib` BIND birimi); panel veritabanı meşgulken kurulum adımı hata vermek yerine bekler ve yeniden dener (yaklaşık on dakika); PowerDNS yalnız denendiği yerde sunulur (ana sunucu olarak Debian 13 ve Arch, yedek sunucu olarak ayrıca Ubuntu 24.04), diğerlerinde BIND. Şema değişmedi. 5 Kasım 2026 laboratuvar turu (yeni Debian 12, Ubuntu 22.04, Debian 13, Ubuntu 24.04): kurulum dördünde de tamamlandı; Ubuntu 22.04'te BIND'in başlamasını, Bileşenler sayfasındaki birlikte kaldırma reddini ve bileşen kurulumunda meşgul veritabanı beklemesini buldu ve düzeltti; bilinen sınırlar sürüm notlarında. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.123.tr.md). | Yayımlandı |
| 47 | `v0.1.0-alpha.124` sürüm incelemesi. **Yayımlandı, 5 Kasım 2026 (sürüm commit'i `8f782e664`; ön sürüm 15:14:59Z; portal yaklaşık 15:58Z, dış denetim 27/27).** Bileşen düzeyinde kurulum (D-045): kurulum penceresi bir bileşenin neyi gerektirdiğini tek bağımlılık haritasından söyler (sürümüyle kurulu, birlikte kurulacak ya da burada kurulamaz ve nedeni; Kur kapalıyken kimin ne yapacağı), Kur tek, kalıcı, sürdürülebilir `service_install_together` işlemi başlatır (önce gerekenler, sonra bileşen; `INSTALL_PLAN_CHANGED` / `INSTALL_REQUIREMENT_UNAVAILABLE` retleri; başarısızlıkta kurulanlar korunur ve adıyla söylenir); phpMyAdmin, phpPgAdmin ve Roundcube için PHP sürümü seçimi; PHP sürümü kaldırma reddi o sürümdeki PHP araçlarını adıyla verir; depo değişikliği "üretici" yerine deponun adını söyler; biten işlemin notları tembel yüklenen `componentInstall` bölümünde (açılış yolu rahatladı). Tutulan veritabanı kilidi altında denetim kayıtları asla düşmez (`recordAudit`, `<data>/audit-pending.json`, sıralı yeniden yazma); hizmet işlemi durum yazımları yeniden dener ve görünür `panel_busy` bekleme durumu gösterir; kurulum da aynı beklemeyi gösterir. 5 Kasım 2026 Frankfurt olayından sonra yalnız bir Agent (`agent --version` soketi yeniden oluşturan ikinci bir Agent başlatmıştı): `--version`, tanınmayan seçenekler reddedilir, örnek kilidi, soket grubu dizininden, reddedilen soket tek güvenli komutla `AGENT_UNREACHABLE` (503). Agent, çözülmüş kendini güncelleme birimlerinin systemd başarısız işaretini temizler. PowerDNS ana + yedek çiftinde DNSSEC imzalama türlü 409 ile reddedilir, düğme nedeniyle kapalıdır. İlk kurulum makinenin kendi adını A kaydı olarak ekler. Parolasız posta 1. aşama (D-046): Postfix sayfası son 30 günde parolasız posta gönderen siteleri listeler ve gönderim posta kutusu sunar; sunucuda hiçbir şey değişmedi, kapatma alpha.125'te. Ubuntu 22.04 yalıtım eşitliği 24.04 ile bir testle sabitlendi. Şema değişmedi. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.124.tr.md). | Yayımlandı |
| 48 | `v0.1.0-alpha.125` sürüm incelemesi. **Yayımlandı, 6 Kasım 2026 (sürüm commit'i `ed6086469`; ön sürüm 03:00:52Z; portal yaklaşık 03:05Z, dış denetim 27/27, sistemler sayfası elle karşılaştırıldı).** Parolasız posta kapatıldı (D-046 2. aşama): `authorized_submit_users = root, vmail` ve `permit_mynetworks` içermeyen `smtpd_relay_restrictions`, ilk panel başlangıcında yalnız her biri Postfix'in varsayılanını ya da CelikPanel'in kaydettiği değeri taşırken yazılır (sahibin değeri korunur ve CelikPanel'in biçiminin yanında gösterilir), `postfix check` ve doğrulanmış yeniden yükleme, başarısızlıkta önceki değerler geri yazılır ve bir sonraki başlangıçta yeniden denenir, önce/sonra `mail-passwordless.json` içinde; panelin hesap postası `Agent.SendAccountMailV1` ile gider (root olarak sendmail); site crontab'ları bir kez ve panel onları her yazdığında `MAILTO=""` alır (sahibin `MAILTO`'su korunur, root'unkine dokunulmaz); sunucunun kendi posta kutularına yerel teslim serbest kalır. Güncelleme: geç güncelleme/geri alma veritabanı kanıtı yalnız türlü eşzamanlı yazma reddini yeniden okur ve denetleyicinin nedenini hata ayrıntısına koyar; güncellemenin ilk sunucu denetimi biten bir Agent işlemi ya da paket görevi için 60 saniyeye kadar bekler, açılıştaki posta işi kabul edilmiş güncellemeyi bekler; Agent, başladıktan sonra sürüm kurtarmanın tamamladığı kendini güncelleme denemesinin başarısız birimini temizler. Daha hızlı panel: toplu ve önbellekli Agent envanteri (dpkg/systemd parmak izleri, her değişiklikte düşer), değişiklik kilidi tutmayan ve sayfayı kullanılabilir bırakan Bileşenler denetimi, dosyaların gzip'i (Go'nun compress/gzip'iyle bellekte, derleme anında kopya yok; sürüm arşivi derleme makinesine bağlı değil) ve gizli bilgi taşımayan JSON okumaları, gizli sekmede duran yoklamalar. Türlü 409 `MAIL_ACCOUNT_EXISTS` ve `SITE_HAS_NO_PHP` (PHP sürümü ve PHP havuzu). Şema değişmedi. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.125.tr.md). | Yayımlandı |
| 49 | `v0.1.0-alpha.126` sürüm incelemesi. **Yayımlandı, 6 Kasım 2026 (sürüm commit'i `14a90360c`; ön sürüm 16:26:12Z; portal yaklaşık 16:31Z, dış denetim 27/27).** Panelin kendi onayları ve ilerlemesi (D-024): `lib/confirmAction.ts` + `ConfirmHost` bütün yerel `confirm`/`alert` çağrılarının yerini alır (`no-native-dialogs` koruması); onaylanan `action` tembel yüklenen `OperationProgress` penceresinde çalışır, sayfa iş bitene dek kilitlidir (Tamamlandı ya da neden, kimin ne yapacağı ve sonraki adım); alan adı silme sunucu aşamalarını izler (DELETE yanıtı, `deletion-status` `stage` ve çalışan isteğin işleyicinin bellekte tuttuğu canlı `step` değeri; yalnız okuma, ikinci DELETE yok), başka bir DNS sunucusunu bekleyen silme en fazla 10 dakika kilitler, sonra kendiliğinden sürer; anahtar başına tek bildirim. PowerDNS ana + BIND yedekte takılı kalan bağlı sunucu silmesi: BIND eş günlüğü aynı işlemin, aynı üye kümesi üzerinde kesin daha yüksek katalog seri numarasıyla bekleyen bir sınamanın yerine geçmesine izin verir; BIND denetleyicisi loopback adresi başına named MainPID'ine ait birden çok soketi kabul eder (≤ 8); Agent başlarken çalışan sürümün DNS denetim aracını yalnız dağıtılmış bir özetin ya da eksik dosyanın yerine koyar (eski kopya ve kayıt `/var/lib/celikpanel-agent-private/dns-check-tool/` altında; sahibin dosyası korunur ve tek komutla adı verilir); yinelenen silme basışı 202 `deletion_already_running` yanıtlar ve hiçbir şey başlatmaz; trafik silinmekte olan alan adlarını atlar ve `unknown_sites` adlarını verir; plan yazılımı yalnız bir hesabın seçtikleridir (sunucu bileşenleri hiç sunulmaz; kayıtlı satırlar korunur ve yok sayılır). İzleme 1. aşama: 30 saniyelik aralık ortalaması işlemci ve 1 saniyelik kısa tepe (`cpu_peak`), N vCPU, RFC 3339 aralık/budama sınırı düzeltmesi, 5 dakikalık (7 gün) ve 1 saatlik (30 gün) özetler, ≤ 360 noktada 1s/6s/24s/7g/30g aralıkları, `GET /api/v1/metrics/problems` + `ProblemsNow` (İzleme ve Ana sayfa, gizli sekmede durur). Kurtarma bekçisinin boşta hızlı yolu (bash yerleşikleri; `/run` damgasını yalnız tam yol yazar, bu yüzden tam kit denetimi her açılışta ve en az saatte bir çalışır; boşta 11–15 ms işlemci) ve başarısız kit denetiminde sahibe yol gösterme. Geçiş 064 `metrics_history` (ekleyici). [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.126.tr.md). | Yayımlandı |
| 50 | `v0.1.0-alpha.127` sürüm incelemesi. **Yayımlandı, 7 Kasım 2026 (sürüm commit'i `0c7aefe86`; ön sürüm 01:47:11Z; portal yaklaşık 01:56Z, dış denetim 27/27).** Onaylanan her değişiklik için gerçek adımlar (D-024, D-029): ortak adım deposu `cmd/panel/operation_steps.go`, `GET /api/v1/operation-progress/{request id}` (yalnız gönderen, yalnız okur; running/done/unknown), `X-CelikPanel-Operation-Step`, istek kimliğine göre isteğe bağlı korumalı yollar (`operation_step_routes.go`; korumalı `POST /domains/{id}/php`); Let's Encrypt, yedek geri yükleme/alma, PHP sürümü, uygulama kurulumu ve WordPress araçları için adımlar (yenilemeden sonra yeniden açılır), ardından sertifika yükleme/kaldırma, posta şifrelemesi, DNS kayıtları, PowerDNS onarımı, php.ini, barındırma türü, hizmetler, zararlı yazılım, veritabanı/kullanıcı/hesap silme; tembel `lib/requestProgress.ts`, ekran parçası `opsteps`; ilk giriş turu ConfirmHost/OperationProgress altında bekler. Alan adı sayfasının görüntü denetimleri (D-024): ekranlar Ajanın DNS çalışma kanıtını ve ana DNS sunucusunun hazır oluşunu son bilinen yanıt üzerinden okur (`cmd/panel/display_checks.go`: 30 sn taze, sonra anahtar başına tek denetim çalışırken `rechecking` ile sunulur; hatalar saklanmaz; DNS ile ilgili değişiklikler onu düşürür; değişiklikler canlı kanıtları kullanır); paralel SOA soruları (en çok 8), bağlantı, posta sağlığı ve posta kimlik doğrulama sorguları; uygulama önkoşulları 4'er 4'er ve 30 sn yanıtlarla; kullanım son ölçümden sunulur (15 dk sonra arkada tek ölçüm, ekleyici `DiskOnly` Ajan isteği); `useRereadWhileRechecking` (görünür sekme, en çok 6 okuma, 4 sn arayla). PostgreSQL: ifadeler yalnız çalışan kümeye (kaldırılmış/durdurulmuş port olgularıyla reddedilir; boş kayıt çalışan kümeye yerleşir, içinde bir şey olan kayıt asla taşınmaz; D-024 yönlendirmeli `PG_CLUSTER_UNAVAILABLE`), yedek kimliği ve manifest küme ana sürümünü ve portunu taşır (farklı ana sürüme geri yükleme güvenlik yedeğinden önce reddedilir; alpha.127 öncesi manifestler geçerli), phpPgAdmin sunucu listesi yalnız paketin conffile'ı ya da CelikPanel'in kaydettiği yazım iken hizalanır; retler bantta bir kez söylenir (`lib/useRefusal.ts`). Parola kuralı: ortak testdata ile `internal/passwordpolicy`, parola belirleyen her uç noktada `PASSWORD_WEAK`, her parola alanında `PasswordInput` + `lib/passwordPolicy.ts` (koruma testi), get.sh/install.sh/`panel --create-admin` kuralı (CI'da `deploy/test-admin-password-rule.sh`). Role göre sonraki eylem: yönetici kurma/açma eylemini alır (`AdminInstallLink`, `adminInstallAction`, `CopyCommand`, `useOperationNoteOpener`), diğerlerine kimin işlem yapacağı söylenir; sahip adı yalnız yöneten yönetici ya da bayiye; yeni ekran parçası `adminNext`. İzleme 2–3. aşama: `Agent.ServiceHealthV1` (tek toplu `systemctl show`), ağ/disk hızları, ani yük süreç görüntüleri (yalnız kısa ad ve sahip), doğrulanmış yöneticilere e-postalı uyarı durum makinesi (özet, saatte 4, anahtar başına 6 saat, sonuç kaydedilir), 5 dakikada bir site denetimi, `/api/v1/metrics/{services,alerts,alerts/settings,alerts/seen,sites}`; geçiş 065 `monitoring_alerts` (ekleyici). Site korumasında Node.js siteleri (`internal/sitesandbox` üzerinden `celikapp-`/`celikappinst-` birimleri, kurulum adımı, Bileşenler → Node.js altında kanıtlı ya da geri alınan yönetici taşıması, sahibin düzenlediği birimler korunur; tembel parça `nodeSandbox`). Artakalanlar: Postfix yokken sessiz başlangıç posta TLS'i, Ajan başlangıcında boş `celikpanel-sites.d` süpürmesi, docs/UPDATE-LATE-DATABASE-PROOF.md (son kanıt güncelleyicide kalır), DNS denetim aracı geri dönüş notu. Web: ekran parçası yükleyici listesi tembel `src/i18n/screenParts.ts` modülüne taşındı (kritik açılış 356.26 / 361 KiB ham, 109.12 / 110 KiB gzip) ve alan adı sayfasının Veritabanları sekmesi tembel yüklenir (DomainDetail 152.42 / 160.25 KiB); hiçbir bütçe yükseltilmedi. Sürüm sırası 126 → 127. Laboratuvar turu geçti, 10 durum (açık: ekip üyesi kaldırma tek genel adımda kalır; ikinci tur adım akışları yenilemeden sonra yeniden açılmaz; beş sistemde Node.js koruması, kaçış takımı 10. madde, gerçek bir Express/Next.js taşıması). [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.127.tr.md). | Yayımlandı |
| 51 | `v0.1.0-alpha.128` sürüm incelemesi. **Yayımlandı, 7 Kasım 2026 (sürüm commit'i `818a03e36`; ön sürüm 10:48:24Z; portal yaklaşık 10:56Z, dış denetim 27/27).** Sınırlar içinde site ayarları (G2, G5, G10, G13, G17, G21; docs/SITE-LIMITS.md): tek tavan modeli sunucu ⊇ bayi ⊇ plan ya da Özel ⊇ site (`setting_policy`, `setting_ceilings`, `registerSettingKey`, `subscriptionSettingLimits`, `set_by` ile `SETTING_ABOVE_LIMIT` reddi); site başına PHP değerleri sitenin havuzunda `php_admin_value` olarak, ayrıca `celikpanel-managed.d/<domain>/site-settings.conf` (doğrula, yeniden yükle, geri koy; sahibin düzenlemesi korunur), sahibin tavanları 512 MB / 300 sn / 256 MB / 20 işlem; uygulama yükleme boyutunun devralınması, kırpma bildirimleri, işlem sınırı içinde yeni havuzlar; planda düşen tavanların ön izlemesi, yalnız uyaran aşım politikası ve uyarı düzeyleri, plan kopyalama, bayi havuzundan fazla dağıtma, Özel abonelik/bayi tavanları; zamanlanmış görev sayısı ve aralık sınırları; motorun kendisinde veritabanı bağlantı sınırları (MariaDB `MAX_USER_CONNECTIONS`, PostgreSQL `CONNECTION LIMIT` alpha.127 yerleşim kuralıyla rolün kendi çalışan kümesinde); parola düzeyi; `php_settings`, `php_version` izinleri ve isteğe bağlı `nginx_directives` (tek sunum deposu, `admin_offered_permissions`). Giden posta sınırları (G1; docs/OUTGOING-MAIL-LIMITS.md): resmî paketlerden postfwd bileşeni, yönetici açana dek kapalı, öz-denetim ve geri koymalı kural dosyası ve listeler, yalnız submission/smtps üzerinde end-of-data politikası, hata durumunda geçirir; saatte 500/750/1000 alıcı, yeniden açılış zamanıyla 4xx, ani artışta parola değişene dek durdurma (5xx), saatte en çok bir bildirim; planın posta ayarları (`mail_plan_limits`) zincirin `mail.*` anahtarlarıyla birleşir (sıkı olan geçerli). Posta işleri (G9, G12, G20, G25, G30'un bir kısmı): toplu posta kutusu işlemleri, posta kutusunu boşaltma, posta kutusu altında takma adlar, plan başına en büyük posta kutusu, alan adı başına yalnız gönderme ve bilinmeyen adres yanıtı, teslim sorgusu, Postfix bağlantı sınırı. Web (G3, G8, G19, G26, G27, G28, G32): site başına web ayarları ve ek nginx yönergeleri (yasak listesi, yol kuralı, geri almalı `nginx -t`), hata sayfaları, sayfa önbelleği, yalnız döndürülmüş dosyaları silen günlük saklama, Node.js ortamı ve betikleri, güvenlik yedekli site kopyalama, site korumasında Git ile dağıtım. Uzak API (G15; docs/REMOTE-API.tr.md): yönetici açana dek kapalı, `remote_api` plan izni, bir kez gösterilen `cpk_` jetonları (SHA-256 saklanır), sabit rota listesinde (artık ziyaretçi istatistikleri de) okuma ya da okuma-değiştirme kapsamı, oluştururken yeniden doğrulama, hız sınırları, sahibin dönem/e-posta bağı, denetim. Ek FTP/SFTP girişleri (G16; docs/FTP-LOGINS.md): giriş başına bir klasör, korumalı alan yardımcısıyla (`openat2` altında, tanımlayıcıyla) root'a ait bir hapse bağlanır, `ForceCommand internal-sftp` ile SFTP `Match User`, vsftpd CelikPanel'inse TLS'li FTP, sitenin uid'i, sınır zincirinde `ftp.max_logins` (10), kaçış matrisi beş sistemin hepsinde 64/64 (Arch: pam_shells parolalı SFTP'yi reddeder, TLS'li FTP kullanılır; TLS verisi için vsftpd seccomp alanı kapalı). İşletim (G4, G11, G18, G22, G23, G29, G31; docs/PANEL-ACCESS.tr.md, docs/CERTIFICATE-REQUESTS.md): işlem bekleyenleri önce gösteren ve e-posta tercihli kişi başına tek bildirim listesi (`account_notices`, `notification_preferences`, `raiseAccountNotice`), abonelik bitiş uyarıları, boşta kalma süresi ve yönetici adres listesiyle (yönetici API jetonları için de) kendi ve tüm oturumlar, kendi işlem kaydı, alan adı sağlık şeridi, sunucuyu yeniden başlatma/saat/en yoğun işlemler, sunucu sertifikaları özeti, CSR ve verilen sertifikanın bir siteye kurulması (anahtar Ajanda kalır; panel ve posta sunucusu hedefleri nedeniyle reddedilir), bayinin müşteri oturumlarını görmesi, panoda son etkinlik. Veri (G7, salt okunur G14, G24): veritabanı araçları (dışa aktarma, veritabanının kendi kullanıcısıyla güvenlik kopyalı içe aktarma, kopyalama, denetleme/onarma, boyut), türlü geri yükleme retleri, adres saklamayan ziyaretçi istatistikleri, sunucunun IP adresleri. Yalnız tasarım notu: G6 WAF, G12 otomatik yapılandırma, G14 ayrılmış IP, G20 kurtarma adresi, G30'un geri kalanı. Geçişler 066 `site_setting_limits`, 067 `mail_outgoing`, 068 `site_web_settings`, 069 `site_visitor_stats`, 070 `api_tokens`, 071 `ftp_logins`, 072 `panel_operations` (eklemeli; 066 planlara ve aboneliklere NOT NULL varsayılanlar ekler, laboratuvar sabitlerinde kanıtlanır). Web: alan adı sayfasının posta sekmesi tembel yüklenir; hiçbir bütçe yükseltilmedi (kritik açılış 356.42 / 361 KiB ham, 109.20 / 110 KiB gzip). Sürüm sırası 127 → 128. Liste sınır kırpma bildirimlerini (`rights_notices`) ve posta G1 bildirimlerini (`mail_outgoing_notices`) kopyalamadan da okur; görüldü bilgisi sahibi olan depoya gider; ayrı bloklar kaldırıldı. Debian 13 + Ubuntu 24.04 üzerinde iki laboratuvar turu geçti (güncelleme 68–93 sn, geri alma, sıfırdan kurulum; 14 hata düzeltildi; açık: diğer üç sistem yalnız otomatik testlerle, günlük saklama ve büyük site kopyası denenmedi). [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.128.tr.md). | Yayımlandı |
| 52 | `v0.1.0-alpha.129` sürüm incelemesi. **Yayımlandı, 7 Kasım 2026 (sürüm commit'i `667dba6ba`; ön sürüm 23:17:29Z; portal yaklaşık 23:22Z, dış denetim 27/27).** Veritabanları (docs/DATABASE-USERS.md): iki ekranda veritabanı kullanıcısına parola değişikliği (MariaDB her ana makine, PostgreSQL rolün kendi kümesinde SCRAM; bilinen uygulamalar yeni parolayı alır), sonraki nesneler için varsayılan yetkilerle yalnız okuyan ve okuyup yazan kullanıcılar, bağlantı rehberi (yönetici için SSH tüneli), motor işaretli kartlar, dışa aktarma adında motor, her yolda dışlayıcı oluşturma (`DATABASE_NAME_TAKEN`; var olan veritabanı, kullanıcı ya da rol devralınmaz). Veritabanına dışarıdan bağlanma (sahibin 7 Kasım 2026 kararı; docs/DATABASE-REMOTE-ACCESS.md): isteğe bağlı `database_remote` plan izni, kural başına bir veritabanı/kullanıcı/adres (en çok 10 adres, geniş ve özel aralıklar reddedilir), sahibin ağ satırları engelleyen PostgreSQL `hostssl` SCRAM bloğu, yerel hesapla eşit tutulan adres başına `REQUIRE SSL` MariaDB hesapları (parola, yetki, sınır, askı kilidi), süzgeç yüklü olduğu kanıtlandıkça açık güvenlik duvarı (bekçi zamanlayıcı), kurallar TLS, yöneticinin yeniden başlatmasıyla ağda dinleme ve yanlış parola yavaşlatma (Fail2ban günlük kuralı, `auth_delay`) yürürlüğe girene dek bekler; üç bağımsız güvenlik incelemesi, her bulgu düzeltildi. Posta: yeniden açılan kutu aynı saatte yeniden durdurulabilir (açılış tabanı); postfwd 1.x sayımlar korunarak yeniden başlatılır (Debian 12, Ubuntu 22.04). Alan adı silme: DNS'i bekleyen silme kendiliğinden biter (anahtar için durum adresi), başarısız bitirme için sınırlı geri çekilme ve tek bildirim. alpha.128'in Debian 12/Ubuntu 22.04/Arch laboratuvarından düzeltmeler: Ubuntu 22.04 güncelleme ve geri alma (systemd 249, `--kill-who`; alpha.123'ten beri bozuktu), biten denetim bilinmiyor sayılır ve BIND'i asla durdurmaz (`internal/checkresult`, yeniden denemeler), durmuş DNS motoru başlatma komutuyla gösterilir, Arch'ta `mariadb` istemcisi, veritabanı kaldırılmadığında site kopyası kayıtları korunur. Geçişler 073 `mail_outgoing_resume_baseline`, 074 `database_remote_rules` (eklemeli). Sürüm sırası 128 → 129. 7 Kasım 2026 laboratuvar turu düzeltmeleriyle geçti (dışarıdan bağlanma: sertifika klasörü okunur ve onarılır, MariaDB Fail2ban süzgeci gerçek satırlarla eşleşir ve önceki sürümünün yerini alır, doğrulanmayan ekleme kısa sürede yeniden uygulanır; yedeğin bölge listesini bekleyen silmenin durumu). Açık: MariaDB ad yazınca Fail2ban'dan kaçıyor (alpha.130), açılış takılırken uygulama yok, `nft flush ruleset` panel güvenlik duvarını yeniden başlatmaya dek siliyor. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.129.tr.md). | Yayımlandı |
| 53 | `v0.1.0-alpha.130` sürüm incelemesi. **Yayımlandı, 8 Kasım 2026 (sürüm commit'i `67d6131d5`; ön sürüm 16:43:42Z; portal yaklaşık 16:49Z, dış denetim 27/27).** Posta: kendiliğinden ayarlanan programlar (üst alan adı başına sabit nginx yanıtlarıyla Thunderbird autoconfig ve Outlook Autodiscover; HTTPS yalnız sertifika adları kapsıyorsa, adlar yalnız genel DNS buraya gösteriyorsa eklenir; eksik bölge kayıtları tek tıkla eklenir, var olan asla değiştirilmez; docs/MAIL-AUTOCONFIG.md), sunucu genelinde aktarma sunucusu (`celikpanel-relay` taşıyıcısı, zorunlu TLS üzerinden SASL, mühürlü parola, hiçbir şey göndermeyen oturum açma denemesi, sahibin aktarma ayarları fark edilir ve üzerine yazılmaz, kapatınca artık kalmaz; docs/MAIL-RELAY.md), sunucu genelinde alt adresleme (`recipient_delimiter = +`, Debian/Ubuntu'nun kendi satırı korunur, Dovecot yalnız okunur) ve sunucu genelinde gönderen izin/engel listesi (`check_sender_access`, asla OK değil, kendi alan adları reddedilir; docs/MAIL-SERVER-SETTINGS-DESIGN.md), yazılı güvenlik incelemesinden sonra posta kutusu kurtarma adresi ve sıfırlama bağlantısı (doğrulanmış adres, parola parmak izine, abonelik sahibine ve alan adı satırına bağlı 30 dakikalık tek kullanımlık bağlantı, herkese aynı yanıt, hız sınırları, Ajan'da karşılaştırıp yazma; docs/MAILBOX-RECOVERY-REVIEW.md), elle durdurulan gönderim hiçbir parola değişikliğiyle açılmaz. Veritabanına dışarıdan bağlanma (docs/DATABASE-REMOTE-ACCESS.md): yalnız adres yasaklayan MariaDB Fail2ban kuralı ve onayla CelikPanel'in kendi seçenek dosyasında kapatılan ad çözme, paket varsayılanı öneklerde PostgreSQL Fail2ban katmanı, süreli erişim (varsayılan 1 gün, 7 gün, süresiz; süre bitimi eşitleme döngüsünce kayıtla kaldırılır), sunucu açılırken süzgeçten çıkarma (D5), `nft flush ruleset` sonrasında kayıtlı kurallardan panel güvenlik duvarının geri kurulması (D6), Veritabanları sayfasında yönetici bölümü, sunucu ayrıntısı içermeyen müşteri görünümü. Haklar (docs/PLANS-AND-RIGHTS.md §15): her sunumun tek deposu (Sunulanlar sekmesinden isteğe bağlı izinler `admin_offered_permissions`'a gider; katalogda yönetilen öğeler `OFFERED_IN_CATALOG` ile salt okunur; `VERSION_WITHDRAWN`; eski gizli girdiler geri çekilmiş sunum olarak taşınır, hiçbir şey açılmaz), her yanıtta öğenin durumu, her ekranda aynı izin başlıkları, müşterinin değiştirebileceği ayar yalnız müşterinin değer seçtiği yerde, Türkçe katalog metinleri. İşletim (docs/A130-OPS-LAB.md): SSH parola girişi sshd'nin karar verdiği gibi okunur ve sahip tarafından `00-celikpanel.conf` ile kapatılır (kilitlenme koruması, yalnız yeniden yükleme), panel TLS denetimi sertifikanın kendi adıyla sorar, güvenlik güncellemeleri kartı düz sözlerle ve bekleyen yeniden başlatmayla, yanlış 'Postfix çalışmıyor' yok (hizmetin çalıştığını kanıtlayan birimin canlı okunması; eski taramalar 'denetlenmedi'), her tarih arayüz dili biçimleyicisinden. Simgeler: her bileşenin kendi simgesi, kendi çizdiğimiz fil ve deniz aslanı motor işaretleri. PostgreSQL ve kalıntılar (docs/LEFTOVERS-AUDIT.md): Debian/Ubuntu'da sürüm kaldırma paketleri tamamen temizler (istemci paketi de; yapılandırma, veri ve günlükler temizlikten sonra silinir; initdb'nin oluşturduğundan fazlasını taşıyan küme önce arşivlenir; küme veritabanı taşıdıkça yine reddedilir), yeni kalıntı kümeler açılıştan sonra bir kez 30 günlük, yalnız root'a açık `-auto` arşiviyle kaldırılır, diğerlerine Arşivle ve kaldır sunulur (`pg_leftover_remove`, adımlar check/archive/records), yapılandırma düzenleyicileri yalnız çalışan kümeler için ve küme seçimiyle, kuralı ya da ayarı neden ve çözümüyle adlandıran ret uyarısı, Dovecot/Postfix/postfwd/Node.js kaldırmaları CelikPanel'in dosyalarını hâlâ CelikPanel'inse götürür. Laboratuvar düzeltmeleri: veritabanına dışarıdan bağlanma panel açılışında hizmet kilidi almaz (durumdan okunan özet, 3 dakika boyunca ya da sunucu meşgulken tam uygulama yok, kilitsiz daraltma), böylece sürüm kurtarmanın boşta denetimi onu asla beklemez; kalıntı temizliği kaldırılan sürümün `rc` ve kullanılmayan istemci paketlerini de güvenli kaldırma yoluyla temizler, açılıştan 10 dakika sonra ve yalnız sakin sunucuda (kayıt `postgresql.cluster.leftover.purged`/`.failed`); tek sürüm kaldırma yeniden çalışır (`versionFromPackage`, küme satırlarında "PostgreSQL N'yi kaldır"); PostgreSQL'in tamamen kaldırılması hiçbir şey bırakmaz (`rc` paketler, istemci/belge paketleri, `postgresql-common`, boş klasörler, gereksiz `libpq5`, CelikPanel'in PGDG kaynağı/anahtarı/önceliği); apt temizlemesi yalnız sahibin systemd ek ayarlarını geri koyar, bileşenin kendi klasörlerini boşaltıp kaldırır, sahibe ait olabilecek dosyaları ve değişmiş yapılandırma dosyalarını `/var/backups/celikpanel/kept/<bileşen>-<zaman>/` altına kopyalar (yanıtta adıyla), Dovecot kaldırılınca `/etc/dovecot/users` da gider ve posta kurulumu Dovecot'u programından tanır; BIND ikincillerinde CelikPanel'in kendi `Match User celikpeer` bloğu SSH parola girişini kapatmayı artık engellemez, ek ayar root:root olduğundan yeniden açma çalışır; posta "Şimdi ayarla" isteği (`matchDomainSubroute` içinde `mail/autoconfig`) artık 404 vermez; onaylanan MariaDB `skip-name-resolve` satırı sonraki kuralla yeniden yazılır; izleme Debian 13'te çalışan `postfix.service` birimini okur (Ubuntu'nun çıkmış sarmalayıcısında yine `postfix@-`); dışarıdan erişimi kapatan yazmalar (kaldırma, daha erken bitiş, sunucu anahtarını kapatma) `PANEL_STARTING` sırasında kilitsiz daraltmayla kabul edilir, açma yine 503 (plan/haklar geri çekmesi ve süre bitimi taraması açılışı bekler); systemd açılırken reddedilen yazma çıplak 500 yerine `Retry-After: 15` ve EN/TR yönlendirmeyle 503 `HOST_STARTING` döner. Yalnız tasarım notu: joker sertifika (docs/WILDCARD-CERTIFICATE-DESIGN.md, sahibin kararı gerekli), DKIM anahtar değişimi, Dovecot sınırları, alan adına özel gönderen listeleri, alan adına özel aktarma; sahibin kararını bekleyen kalıntılar (MariaDB verisi, Roundcube veritabanı, WireGuard anahtarları, posta verisi, Arch phpMyAdmin ini). Geçişler 075 `database_remote_rule_expiry`, 076 `mailbox_recovery`, 077 `mail_relay` (eklemeli). Sürüm sırası 129 → 130. Laboratuvar turu düzeltmelerinden sonra geçti (QEMU, Debian 13 ilk sunucu + Boston'un PostgreSQL geçmişini taşıyan katılmış Ubuntu 24.04: 129 → 130 70–84 saniye, şema 77, zorla başarısız bırakılan güncelleme ilk denemede geri alındı, panel 29–31 saniye kapalı; kanıt laboratuvar dalında `deploy/e2e/dns-pair-acceptance/evidence/a130/`; denenmeyenler: Arch, IPv6 kuralları, Roundcube oturumunun kapanması, bayi eksikliği uyarısı). [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.130.tr.md). | Yayımlandı |
| 54 | `v0.1.0-alpha.131` sürüm incelemesi. **Yayımlandı, 11 Kasım 2026 (sürüm commit'i `b0bc1393b`; ön sürüm 18:12:58Z; portal yaklaşık 18:17Z, dış denetim 27/27).** Veritabanına dışarıdan bağlanma PostgreSQL kümesinin port değişikliğini izliyor (Boston, 8 Kasım 2026: 5433 → 5432 sonrasında her kural reddedildi, güvenli tarafta kaldı): Ajan kaydı sürüm 2 her kümenin veri klasörünü taşır (sürüm 1 okunurken dönüştürülür, ilk uygulama baştan sona; 130 Ajanı sürüm 2'yi reddeder ve hiçbir şeyi değiştirmez), her uygulama portu kümesini kaybetmiş kaydı onarır (veri klasöründen ya da CelikPanel'in kendi ayarlarının tam olarak tek kümede bulunmasından; belirsizlik hiçbir şey açmaz), kanıtlanmış port değişikliği kaydı, süzgeç portunu ve eski Fail2ban kuralını taşır ve tam uygulama ister; sunucu anahtarı açıkken son adres gidince dinleme, TLS ve `auth_delay` kalır (yalnız anahtarı kapatmak geri alır); MariaDB etkilenmez. Müşteri kartı: satır yerleşimi, yeni bitiş için açık Uygula/Vazgeç, sunucunun kendi adı, sakin sahip ayarı metni, aralıklar, elle yenileme yok. Geçiş yok (şema 77). Sürüm sırası 130 → 131. Laboratuvar geçti (Ubuntu 24.04: 130'da yeniden üretildi, güncellemeden sonra yeniden başlatmasız 404 saniyede kendiliğinden düzeldi, 5432 → 5434 port değişikliği 6 saniyede izlendi; kanıt laboratuvar dalında `deploy/e2e/dns-pair-acceptance/evidence/a131/`). Açık: yönetici kartı adres yokken motoru açık gösterir; anahtarın yeniden tasarımı ve bütün ekranlar için açık kaydetme kuralı alpha.132'de. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.131.tr.md). | Yayımlandı |
| 55 | `v0.1.0-alpha.132` sürüm incelemesi. **Yayımlandı, 12 Kasım 2026 (sürüm commit'i `8c9c9ce64`; ön sürüm 07:31:20Z; portal yaklaşık 08:21Z, dış denetim 27/27).** İlk küçük tasarım sürümü (sahip, 12 Kasım 2026). Tek kaydetme biçimi: ortak taslak, kaydetme çubuğu, değişiklik işaretleri, sunucuda değişen değer notu ve panelin kendi penceresinde çıkış sorusu (yönlendirici bağlantıları, Geri/İleri, bölüm ve Kullanıcılar sekmesi değişimi; `beforeunload` tek yerde) `components/kit/save` içinde; tıklayınca kaydeden her ayar denetimi dönüştürüldü (parça parça rapor veren sertifika ayarları, WordPress otomatik güncellemeleri, haftalık tarama, PHP havuzu, web ayarları ve yönergeleri, Node.js değişkenleri, program ayarları, site türü, www yönlendirmesi, otomatik yedekler, gönderim sınırları, otomatik yanıt, diğer girişler, zamanlanmış görevler, yazmadan önce yeniden okuyan dosya düzenleyici; Sunulanlar, sunulan sürümler, adım adım uygulanan PHP eklentileri, güncelleme denetimi, posta kuralları, bildirimler, plan formları, sunucu sınırları, parola düzeyi); kaybolan yanıt ikinci kez gönderilmez; değişince kaydeden her denetimde bir sözleşme testi artık başarısız olur (istisnasız). Programları ve hizmet uygulamalarını kaldırmak için yapılandırılmış onay (gidecekler/kalacaklar, yazılan ad). Alan adı sayfası: yeniden gruplanmış dokuz bölüm (Genel Bakış, Site, Dosyalar, E-posta, Veritabanları, Alan adı ve DNS, Güvenlik, Yedekler, Gelişmiş), her biri tembel parça (sayfa parçası 160 → 17 KiB); yer `?section=&part=` içinde; eski `?tab=` (sunucunun kurduğu bağlantılar, `account_notices.fix_path`, sağlık `{tab, sub}`) kalıcı eşleme tablosuyla korunur ve yerinde yeniden yazılır; planın kapattığı bölüm yerinde soluk kalır ve kimin ekleyeceğini söyler; ekip üyeleri yalnız verilen bölümleri görür. Satır düğmeleri: alan adı listesinde "Diğer" menülü `RowActions` (Sil… sonda), sözcükle türler ve durumlar (`siteKindWord`, `StateLabel`), tek `Guidance` kutusu, retlerde "Ayrıntı". Eski sekmeleri anan metinler artık bölümleri anıyor (EN, TR, kılavuz). Geçiş yok (şema 77), Go ya da Ajan değişikliği yok. Sürüm sırası 131 → 132. Açık: bölümlerin içi bugünkü ekranlar (133–138'de yeniden tasarlanır); dosya düzenleyicide denetim-yazma aralığı; PHP eklentileri birer birer; program/Python tür sözcüğü; "Diğer" menüsü yalnız alan adı listesinde; gerçek sistem denemesi: alpha.131'den panelin kendi güncelleme ekranıyla güncelleme, Ubuntu 24.04, tek sunucu, laboratuvar, üç deneme. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.132.tr.md). | Yayımlandı |
| 56 | `v0.1.0-alpha.133` sürüm incelemesi. **Yayımlandı, 13 Kasım 2026 (sürüm commit'i `ec3fa904b`; ön sürüm 18:39:47Z; portal yaklaşık 18:44Z, dış denetim 27/27).** İkinci küçük tasarım sürümü (sahip, 12 Kasım 2026). Tek görünürlük kuralıyla veritabanı listesi: `GET /api/v1/databases/visible` (`visibleOwnerIDs`: yönetici hepsi, bayi kendisi + müşterileri, müşteri kendisi; ekip üyesine boş liste; yalnız adlar, sahipler, alan adları, motorlar ve kullanıcı adları, asla parola, bağlantı sırrı ya da içerik; Ajan sorulamadığında `engines` null, bu sürümde `size_bytes` null); veritabanı silme ve veritabanı kullanıcısına yeni parola, çağıranın ilk aboneliğine göre değil kaydın sahibinin görünürlüğüne göre yetkilendirilir (olmayan ve başkasına ait aynı yanıtı alır; rol matrisi testi; `database.delete` denetim satırı yapanı ve sahibi yazar); yeni `components/databases/DatabasesPage.tsx` (Sahibi sütunu, arama, sıralanan başlıklar, telefonda kartlar, müşteriye alan adına göre gruplu, Aç / Yeni parola ver… / Sil… satır işlemleri ve yazılan ad, "Hangi alan adı için?" alan adının formunu `?create=1` ile açar); eski sayfa, iki penceresi ve 60 anahtar kaldırıldı. Sunucu işleri taşındı: dışarıdan bağlantı anahtarı Güvenlik › Dışarıya açık olanlar'a (açık kaydetme, motor başına hazırlık yol gösterme kutularıyla, Ajan cümlesi Ayrıntı altında), CelikPanel'in motor hesabı MariaDB/PostgreSQL sayfalarına; MariaDB'nin `bind-address = 0.0.0.0` ipucu kaldırıldı. Alan boyutları: `index.css` içinde altı belirteç, `src/components` altındaki her alan boyutlu, istisnasız koruma testi. alpha.132 artıkları: plan sınırları aralık dışı değeri kapalı Kaydet'in yanında adlandırır, aktarma formu kaydetme takımında ve hiçbir şey kaydetmeyen bağlantı denemesiyle, alan adı silme gidenleri ve kalanları yazılan adla listeler, "Parola"/"Tekrar dene". Kara liste denetimi: yanıtlar her listenin belgelediği kodlara göre okunur (listede / listede değil / nedeniyle denetlenemedi); geriye uyumlu gob alanları Outcome, Reason, Sublists; eski Ajanın yanıtı "denetlenemedi"; SORBS çıkarıldı. Program ya da hizmet uygulaması sitesinde Site bölümü o parçayla başlar; Genel Bakış kutucuğu orada ne çalıştığını söyler. İki sunuculu DNS çiftinde takılan alan adı silme (12 Kasım 2026): eş kanıtı günlüğü tam yerel motor denetimini deneme başına 12 kez (her biri ~1,7 s) süre sınırları içinde çalıştırıyordu; yazma içi denetleyici artık yalnız yazmaya yetki vereni denetler (iki kilit, tam iş kaydı denemesi, kayıt) ve tam denetim kanıtın dayandığı dört noktada bir kez çalışır; önceki bitmiş işlemin doğrulama kaydı önce tutulan denetimler altında emekliye ayrılır; sınırlar hazırlık 8 → 10 s, tüketme 20 → 18 s, toplam 60 s; iki kanıt yolu tek kuyruğu paylaşır; panel bir yeniden denetim için 90 s bekler ve bırakılan süren denemeyi yineleme saymaz; son 1–3 s'deki bir sahip düzenlemesi tek-tüketmeden sonra bulunur (bekler + yeniden dener, asla başarı değil; docs/DNS-ENGINE-ARTIFACT.md); mevcut hata kodu alanında `dns_peer_proof_timeout:local_check` / `:peer_exchange` neden kodları; doğru EN/TR metinler, başarısız değil bekliyor, biten adımlar bitti olarak okunur; aynı nedenle 6 bekleyen yeniden denetimden sonra yöneticilere tek `dns_publication_stuck` bildirimi, yeniden denetimler sürer; günlük eki ve iş kaydı v1 kalır. Laboratuvar turu 1 (`455b31173` üzerinde boşta deneme): önceki doğrulama kaydını emekliye ayırırken kesilen bir alpha.132 yeniden denetimi 0 baytlık bir kayıt ve sahipsiz bir emekli dosyası bıraktı; sonraki her yeniden denetim reddedilirken ekran kimsenin bir şey yapmasına gerek olmadığını söylüyordu; artık emekliye ayırma tek adımdır, hazırlığın başındaki `Recover` yarım kalan her emekliye ayırmayı ya da yazmayı onarır, kanıtlayamadığı durum yeni `dns_peer_journal_unresolved` nedenidir (kendiliğinden yeniden denetlenmez, yönetici adlandırılır, tek bildirim); silme durumuna isteğe bağlı `follow_up` / `next_check_at` eklendi; bekleme şeridi, pencere ve bildirim tembel yüklenen `deletionGuide` parçasında tek kısa `Guidance` kutusudur. Güncelleme penceresi: erişim beklemesinden sonra sürer; hiçbir şey değişmeden reddedilen istek başarısız systemd birimi bırakmaz; silinmeyi bekleyen alan adında yapılandırma eksik rozeti yok, disk kullanımı ölçülmez, ana sayfa sertifika listesinde yer almaz. Geçiş yok (şema 77). Sürüm sırası 132 → 133. Liste ve alan adı sayfası için tek veritabanı silme (`cmd/panel/database_delete.go`): CelikPanel'in kendi yerel motoru Ajan üzerinden (saklı kimlik bilgisi yok), diğer her kayıt kendi sürücüsüyle ve yalnız veritabanı silinerek; veritabanı için açılan kullanıcılar, başka veritabanı kullanmıyorsa, elle verilmiş hakları yoksa ve motora kendi hesabıyla ulaşılmıyorsa silinir (kalan her kullanıcı öncesinde ve sonrasında nedeniyle adlandırılır); PostgreSQL oturumları önce sonlandırılır; motor hesabı o motorun her yerel kaydına yazılır; türlü sonuçlar ve denetim satırları; motor başına sınırlı geçit (`DATABASE_ENGINE_BUSY`); çevrilmiş retler; laboratuvar denemesi 3'ten sonra silmenin bıraktığı her hesap (paylaşılan kullanıcılar ve aynı adla elle açılmış hesaplar dâhil), motor veritabanının gittiğini doğruladıktan sonra silinen veritabanı üzerindeki haklarını kaybeder; kısmi sonuçlar grup grup söylenir ve denetlenir. Yanıt vermeyen yedek DNS sunucusu her zaman kendiliğinden beklemedir; tek kural (`DNSPeerPendingStopsAutomaticRechecks`) kendiliğinden yeniden denetimleri yalnız sahip düzenlemesi durumlarında ve çözülemeyen denetim kaydında durdurur; kişi durumu başına tek bildirim; her neden için tam yol gösterme tembel yüklenen `deletionGuidePeer` parçasında; boştaki lab çiftinde ölçülen DNS doğrulaması 6,5–8,0 s. Açık: program dosyaları ve verisi site yedeğinde yok; alan adı silme veritabanlarını sunucuda bırakır; önceden kurulan sunucularda veritabanı kullanıcılarının bağlantı sınırı, motor hesabına yeni parola verilene dek uygulanmayabilir (onarım alpha.135'te); kendi hesabıyla ulaşılan motorda kullanıcı silme yapılmıyor; CelikPanel dışında başka adla açılmış bir MariaDB hesabı silinen veritabanı üzerindeki haklarını korur; MariaDB hakları hâlâ ad kalıbıyla verilir, bu yüzden bir kullanıcının hakları adı yalnız kendi adında `_` olan yerlerde ayrılan başka bir veritabanını da kapsayabilir (tam ad hakları ve dönüştürme alpha.134'te); yarım kalan bir silmeden sonra Sil'e yeniden basmak arada aynı adla açılmış veritabanını siler (silmenin hatırlanması alpha.135'te); PostgreSQL yalnız-haklar kipine uyar (paylaşılan rol asla silinmez) ve iki motor da doğrulanmış silme olmadan yalnız-haklar isteğini reddeder; Adayda 4. laboratuvar denetimi geçti: silmenin ele aldığı hesaplarda silinen veritabanını anan hak kalmıyor (MariaDB 11.8.6 ve 10.11.14, `::1`/ağ maskeli aynı adlı elle açılmış hesaplar, tablo/sütun/yordam hakları, paylaşılan kullanıcılar), ilgisiz haklara dokunulmuyor, iki veritabanının paylaştığı PostgreSQL 17 rolü kalıyor, iki sunucu panelin kendi sayfasıyla 95 s ve 108 s'de güncellendi; yanıt vermeyen yedek daha önce gerçek bir PowerDNS/BIND çiftinde doğrulandı; laboratuvarda denetlenmeyenler: ad yeniden açıldıktan sonra kalan hesapla oturum, kısmi sonuç, sahip düzenlemesi kişi durumu, değişen yedek anahtarı, yöneticinin kaydettiği ikinci motor. Açık kalanlar: daha önce kaldırılmış bir kullanıcının adıyla elle açılmış hesap haklarını korur; kullanıcının hesaplarını bırakan bir silmeden sonra aynı adla veritabanı yeniden açılamaz; motor hesabına yeni parola verilene dek var olan kullanıcıyı başka veritabanına eklemek reddedilir; başka veritabanına eklenen PostgreSQL kullanıcısı yalnız CelikPanel hesabının sonradan açtığı tablolarda hak alır; eklenmiş kullanıcıyı kaldırmak hesabı kalsa da kaldırıldı der; bazı veritabanı adımları yerelliği hâlâ adrese göre belirliyor; boyut sütunu yok; posta adı kapsamı sertifika ekranında yok; çözülemeyen denetim kaydı için panelde henüz işlem yok (adın yazılmasıyla onaylanan sahip işlemi planlandı); güncelleyiciden önce başarısız olan güncelleme işçisi işaretini sonraki başarıya dek korur; Gelişmiş, silinmeyi bekleyen alan adı için hâlâ Yeniden oluştur önerebilir; laboratuvar tekrarı bekliyor. [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.133.tr.md). | Yayımlandı |
| 57 | `v0.1.0-alpha.134` sürüm incelemesi. **Yayımlandı, 14 Kasım 2026 (sürüm commit'i `3aed2ac05`; ön sürüm 18:00:14Z; portal yaklaşık 18:03Z, dış denetim 27/27).** Üç işlik küçük bir sürüm (sahip, 13 Kasım 2026). Sertifikalar neyi koruduklarını söyler (docs/CERTIFICATE-COVERAGE.md): salt-okur `GET /api/v1/domains/{id}/ssl/coverage` sitenin ve postasının her adını (site adları, web postası, posta programlarına söylenen ad, `mail.<alan adı>`, otomatik ayar adları) korunuyor (hangi sertifikayla, ne zamana kadar), korunmuyor (tek neden, en çok bir eylem) ya da bilinmiyor diye listeler; başka yeri gösteren ya da adresi olmayan ad karşılanmamış önkoşuldur ve hangi DNS kaydını kimin değiştireceğini, hangi adrese yöneltileceğini söyler (D-024); korunmayan adlar listenin başındadır. Yeni ya da yinelenen istek, posta bu sunucudaysa ve genel DNS adı burada gösteriyorsa `mail.<alan adı>`'nı içerir (varsayılan işaretli, dışarıda bırakmak için `exclude_mail`; aksi hâlde sertifika kuruluşuna hiç sorulmaz); posta bu ad için yalnız alan adının sertifikasını sunar (Postfix SNI girdisi, Dovecot `local_name`), sunucunun posta adı ve programlara söylenen ad değişmez; bu adı içermeyen mevcut sertifika eksiği "Posta adını da kapsa" ile gösterir (adı açıkça ister; ad artık burayı göstermiyorsa hiçbir kuruluşa sorulmadan reddedilir); postanın bilinen reddi kaydı ve postayı geri alır; panel yokken yenileme certbot zinciri ve yerel dağıtım kancası olarak kalır (P0.5 değişmedi). Göç 078 `domain_mail_client_name` (`domains.mail_clients_use_own_name`, eski anahtardan doldurulur; eklemeli). Site yedekleri site evinin `app` (program, Python uygulaması) ve `apps/<app>` (hizmet uygulamaları) alanlarını içerir (docs/SITE-BACKUP-CONTENTS-DESIGN.md): yedekten önce arşivleyen yürüyüşle ölçülür (`GET …/backups/contents`, salt-okur `Agent.BackupContentsV1`), dışarıda bırakılan her öğe nedeni ve boyutuyla adlandırılır, bağlantılar bağlantı olarak saklanır, ortam dosyaları hiç arşivlenmez; paket bildirimi sürüm 3 yalnız bir alan varsa yazılır (yoksa değişmemiş sürüm 2); geri yükleme `app`'i hazırlık klasöründen sitenin sahibi ve arşivdeki kiplerle değiştirir, çalışan programı çevresinde durdurup başlatır (sahibin durdurduğu program durmuş kalır); hizmet uygulaması alanları adlandırılır, geri yüklenmez; eski sürüm sürüm-3 paketini hiçbir şey yazmadan reddeder; panelsiz geri yükleme adımları docs/REMOTE-BACKUPS.tr.md'de. Veritabanı hakları (docs/DATABASE-USERS.md): CelikPanel'in yazdığı her MariaDB yetkisi tam (kaçışlı) veritabanı adını anar ve `NO_AUTO_CREATE_USER` ile geri okunur (alpha.133 laboratuvarı: `labd_1__wp` üzerindeki hak `labd_12_wp`'ye erişti); önceki yetkiler panelin saatlik turunda kendiliğinden dönüştürülür, yalnız güncelleme doğrulandıktan sonra ve yalnız kayıtlı kullanıcı/veritabanı çiftleri için (`database_grant_forms`'ta önceki hâl → tam yetki → denetim → kalıbı geri alma → denetim; kesintiden sonra motordan devam; üç başarısızlık bir gün bekler); kendisine ait olduğunu kanıtlayamadığı satırlar Bileşenler → MariaDB'de komutlarıyla listelenir ve ana sayfada tek bildirim çıkar, asla değiştirilmez; bekliyor / engelli / bilinmiyor her motor için ayrı tutulur (`database_grant_form_engines`: `waiting_since`, `grants_unverifiable_since`; 24 saatten sonra tek bildirim); silinen veritabanının hakları her hesaptan ve rolden gider (artık aynı adlı rolden de), yalnız kalıp olarak uyan ve başka bir veritabanına erişen sahip satırları bırakılır ve listelenir; tam biçimi 64 karakteri aşan adlar (MariaDB 11.8.6 keserek saklar) yeni veritabanında reddedilir, üretilen adlarda kısaltılır, cPanel içe aktarmasında atlanıp adlandırılır, var olanlarda kalıp biçiminde kalır ve listelenir; MySQL 8 yalnız listelenir. `ServiceManagementPage` ve giriş sayfasının demo hesapları açılış yolundan çıktı. İlkeler: anayasa §1 (tam kaynak; sahip satırlarına dokunulmaz), §2 (hak düzeltmesi önceki hâl ve denetim noktalarıyla bir değişikliktir), §3 (bekliyor, engelli ve bilinmiyor ayrı); P0.1–P0.3 açık kalır. Sürüm sırası 133 → 134; şema 77 → 79 (078 sertifikalar, 079 `database_grant_forms`; alpha.133'e dönüş güncelleme öncesi anlık görüntünün geri yüklenmesidir, D-025; daraltılmış yetkiler motorda kalır ve çalışır). Açık: sertifika kapsamı gerçek bir sertifika kuruluşuna karşı çalıştırılmadı; site yedekleri laboratuvarda yalnız bir site programıyla denendi; siteyi silip yedeğini yeni bir siteye geri yüklemek henüz çalışmıyor (paket kendi sitesine ve aboneliğine bağlı; yeni siteye geri yükleme sonraki bir sürümde; elle adımlar docs/REMOTE-BACKUPS.tr.md'de); hizmet uygulaması verisini panel geri yüklemez; site evinde üç alanın dışındaki dosyalar; sonradan burayı göstermeye başlayan adlar kendiliğinden eklenmez; veritabanı hakları yalnız geliştirmede gerçek bir MariaDB 11.8.6'ya karşı denendi (MariaDB 10.11, ikinci kayıtlı sunucu ve iki müşteri denetimi laboratuvarda); MySQL 8 dönüştürülmez (`partial_revokes` doğrulanmadı); listelenen satırı tek basışla daraltma yok; hesabı `mysql.db`'yi okuyamayan kayıtlı sunucu doğrulanamaz; kayıtlı sunucunun "yetki yok" yanıtı hâlâ "kimlik bilgisi reddedildi" görünür; üç laboratuvar denemesi geçti, sonuncusu sürümün kendisiyle (MariaDB 11.8.6, PostgreSQL 17 ve certbot 4.0 ile Debian 13; MariaDB 10.11.14 ve certbot 2.9 ile Ubuntu 24.04; ikisi de alpha.133'ten panelin kendi sayfasıyla güncellendi; yalnız laboratuvarın kendi deneme sertifika kuruluşu): veritabanı hakları, sertifikalar, programlı site yedekleri ve veritabanı oluşturma; laboratuvarda denenmeyenler: Python uygulamasını geri yükleme, hizmet uygulamasının yedek verisi, siteyi silip yeniden açıp geri yükleme, fazla uzun adlı cPanel içe aktarması, MySQL 8, genel bir sertifika kuruluşu. **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.134.tr.md). | Yayımlandı |
| 58 | `v0.1.0-alpha.135` sürüm incelemesi. **Yayımlandı, 15 Kasım 2026 (sürüm commit'i `1f3e08234`; ön sürüm 06:02:00Z; portal yaklaşık 06:05Z, dış denetim 27/27).** İki işlik küçük bir sürüm (sahip: küçük sürümler); iki kulvar yayımlanmış alpha.134 üzerine gerçek birleştirme commit'leriyle alındı; üçüncü kulvar (DNS "Ekle" düğmesi, `a135/dnsadd`) alındı, laboratuvarda başarısız oldu ve geri alındı. Alan adı silme: soruda önce veritabanı seçimi ("bırak", varsayılan, veritabanlarının bağını çözer, listede kalırlar; "sil" her birini tek veritabanı silme yolu `deleteDatabaseRecord` ile, alpha.134'ün hak kaldırması ve sonuçta yalnız yöneticiye verilen hak bilgileriyle siler), kabul edilen plan silme işaretiyle saklanır ve yeniden denemede yinelenir (öteki seçim için `DOMAIN_DELETION_PLAN_FIXED`), sitenin crontab'ı, günlükleri ve sertifika denetim klasörü kaldırılır, gönderim sınırı listeleri yeniden yazılır. Silmelerden kalanlar: silinen alan adının ya da posta kutusunun postası ve silinen alan adının bu sunucudaki yedekleri Bakım'daki tek listede 30 gün tutulur (`panel_settings` içinde `deletion_hold_v1:<id>` kayıtları, şema değişikliği yok), dönemsel adımla kaldırılır (tam bir klasör, yapı kapılı, başarısız ve bilinmeyen ayrı tutulur ve yeniden denenir), Şimdi sil / Hepsini şimdi sil / İndir, ana sayfada bir satır ve %85 disk uyarısında anılır; önceki sürümlerin posta karantinasında ve yedek deposunda bıraktıkları güncellemede listeye alınır, 30 günleri o zaman başlar. Posta kutusu satırları: Web posta (web postasının kendi adresi, yalnız `_user`), Parola…, Diğer; gönderim sınırları yalnız uygulanırken satırda tek satır; önceki bir silmenin bıraktığı klasör üzerine açılan kutu önce onu saklamaya alır; Bakım yerinde kalan postayı listeler (yanıt başına en çok 500, kısaltıldığında söylenir). Birleştirme: yeni testlerde ve ekranlarda örnek adlar; sürüm sırası 134 → 135. Laboratuvar: `90293c5c2` üzerinde bir deneme (MariaDB 11.8.6 ve PostgreSQL ile Debian 13; MariaDB 10.11.14 ile Ubuntu 24.04; ikisi de alpha.134'ten panelin kendi sayfasıyla güncellendi), ağır hata yok: listeye alma diskte hiçbir şey değiştirmedi, zamanı gelen kaldırma, başarısız kaldırma ve yeniden deneme, Şimdi sil / Hepsini şimdi sil, bağlantı güvenliği, veritabanı seçimiyle ve seçimsiz alan adı silme iki motorda, yeniden açılan kutu boş; denenmedi: satırdan web postası, uygulanırken sınır satırı, alpha.134'e dönüş, süreler. Bilinen sınırlar ve laboratuvar kusurları (alpha.136'ya taşındı): önceki silmelerin posta ve yedek dışında bıraktıkları ne listelenir ne silinir; tutulanlar için "geri ver" yok; açık Alan Adları sekmesi başka yerdeki silmeyi izlemez; yerine bağlantı konmuş tutulan klasör listeden düşer; yarıda kalan kaldırma; artık bir ilerleme satırı; etkinlik akışında iç anahtarlar; uzun haklar paragrafı ve açık klasör yolları. Sürümün denetimlerini kendi kendine başarısız olan iki test durdurdu: yerel kurtarma çalışma ortamı fikstürleri (`TestFreshInstallerEnrollmentSharedDirectory`, `TestPromotionInheritedLock`, `TestPromotionFixedEntryRealExec`, `TestPromotionCommittedEntryIgnoresRetiredLoss`) dosyalarını AWS'de çalışan CI makinelerinin çalıştırmaya kapalı bağladığı `/run` altından çalıştırıyordu, artık her biri kendi tmpfs'ini bağlıyor (yayından önce test düzeltmesi); `TestHoldersNameAnotherProcess` ise başka kilitler alınıp bırakılırken kilit tablosu okumasının ana makine değişiklik kilidini tutanı kaçırabildiğini gösterdi, bu, önceki her sürümde de bulunan bir ürün kusurudur, burada değiştirilmedi ve alpha.136'nın ilk işidir. Yayımlanan sürümün PR ve ana dal denetimleri yeniden çalıştırmadan geçti; etiket çalıştırması bir kez yeniden çalıştırıldı, çünkü yeni bir test (`TestMailboxMadeWithoutLeftMailSaysNothingMore`) geçici klasörü silinmeden önce otomatik DKIM işini durdurmuyordu (nedeni belirlendi; test bu kayıtla düzeltildi). Şema 079'da kalır. **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.135.tr.md). | Yayımlandı |
| 59 | `v0.1.0-alpha.136` sürüm incelemesi. **Yayımlandı, 15 Kasım 2026 (sürüm commit'i `b04c94c75`; ön sürüm 11:26:43Z; portal yaklaşık 11:32Z, dış denetim 27/27).** Tek başına çıkan bir dayanıklılık düzeltmesi (sahip, 15 Kasım 2026), tek kulvar (`a136/idle-probe`, PR #323). Ana makine değişiklik kilidinin salt-okur denetimi (`hostmutationlock.ProbeIdle`, `Holders`) `/proc/locks`'u okuyordu; çekirdek bu dosyayı her read() çağrısında bir parça üretir ve satır sırasından sürdürür, bu yüzden başka kilitler alınıp bırakılırken kilidi tutanın satırı atlanabiliyordu: konukta bir alt süreç kilidi tutarken 5000 denetimden 1094'ü "boşta" dedi (CI: `TestHoldersNameAnotherProcess`, "child's lock not busy"). Tablonun adını verdiği tutucu kesin kalır; "kimse yok" cevabı artık her sürecin tanımlayıcılarıyla doğrulanır (tanımlayıcı başına `AT_STATX_DONT_SYNC` ile bir `statx`, `fdinfo` yalnız kilit dosyası için; `/proc` ve fd dizinleri artan numarayla listelenir, bu yüzden denetim boyunca tutan atlanmaz; 96.908 tanımlayıcı 0,41 sn; 5 sn sınır). Bu okuma kilit almaz (alpha.114 kuralı korunur); tamamlanamadığı yerde (CAP_SYS_PTRACE yok, okunamayan süreç, sınır aşıldı) `ProbeIdle` mevcut anlık flock ile karar verir (kesin; o anın içine düşen bir yazıcı meşgul cevabı alır), böylece hiçbir sunucu güncellenemez hâlde kalmaz; `Holders` "bıraktı" yerine "belirlenemedi" der. Agent'ın boşta denetimlerini (güncelleme ön denetimi, kurtarma ortamı yükseltmesi, Panel hazır olma) ve posta devrini besler. Kanıt: lock churn altında bir gerileme testi (eski kod root ve yetkisiz kullanıcıyla 20 denemenin 20'sinde, `-race` ile 5'in 5'inde başarısız), dış churn altında değişmemiş test (eski 300'de 47 ve 38, yeni 0), yeni bir root adımıyla CI. Değiştirilmedi, kendi değişikliği için açık: kurtarma ortamı yükseltmesi boşta denetimini yapar ama başlatıcı/seçim değişimi boyunca ana makine kilidini tutmaz. Sınırlar: başka bir PID ad alanındaki tutucu, tanımlayıcısız tutulan kilit. Laboratuvar: `21b9c0d2c` üzerinde bir deneme (Debian 13 ve Ubuntu 24.04, saniyede yaklaşık iki bin ilgisiz kilit alımı), ağır hata yok: ikisi de panelin kendi sayfasıyla güncellendi (Ubuntu ikinci basışta); gerçek bir kurulum kilidi tutarken 300 denetimin 300'ü işlem sürüyor dedi (işlem kaydından), kayıt bir kenara konunca 270'in 270'i meşgul dedi, CAP_SYS_PTRACE ile de onsuz da; boştayken 300'ün 300'ü (ortanca 19 ms, en çok 62 ms, 155 süreç), yetki olmadan da 300'ün 300'ü; bir posta kutusu ile alan adı açıp silme çalıştı. Denenmedi: gerçekten bir işlem sürerken güncellemeye basmak, süreler. alpha.137'ye taşınan laboratuvar bulguları: Ubuntu'da ilk basış "paket yöneticisi meşgul" diye durdu, paket yöneticisi taraması sırasında sona eren bir süreç denetimin hemen reddetmesine yol açabilir, kaldırma penceresinin "Kaldır" düğmesi hâlâ okurken basılabiliyor. Şema 079'da kalır. **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.136.tr.md). | Yayımlandı |
| 60 | `v0.1.0-alpha.137` sürüm incelemesi. **Yayımlandı, 19 Kasım 2026 (sürüm commit'i `2b0fc4df7`; ön sürüm 13:18:03Z; portal yaklaşık 13:22Z, dış denetim 27/27).** İki işlik küçük bir sürüm (alpha.136 laboratuvarı), tek kulvar (`a137/update-preflight`, PR #326), PR #328'in saat düzeltmesiyle. (1) Ubuntu 24.04'te ilk güncelleme basışı, hiçbir şey paket değiştirmezken "paket yöneticisi meşgul" diyerek durabiliyordu: güncellemenin kendi `systemctl daemon-reload`'ları (birim korumaları, kurtarma temeli) `apt-daily.timer`'ın rastgele gecikmesini yeniden çekiyor (systemd v255 `timer_coldplug` → `timer_enter_waiting` → `add_random`, `FixedRandomDelay=no`; apt 2.7.14 `RandomizedDelaySec=12h`) ve `apt-daily.service`'i hemen başlatabiliyor (`apt-helper wait-online`, `apt.systemd.daily update`: `apt-get check`, `apt-get update`; Ubuntu Pro'nun `APT::Update::Pre-Invoke` kancası `apt-news`/`esm-cache`'i başlatır, bunlar sistemin apt/dpkg kilidini almayan python3 okuyucularıdır). Agent'ın taraması apt-daily'nin ilk adımlarını tanımıyordu ve 60 sn'lik sınırlı bekleme, her boşta kanıtını kilit altında yineleyen ve hiç beklemeyen BIND ön denetiminden sonra çalışıyordu. Artık `apt.systemd.dai` ve `apt-helper` paket etkinliği sayılır, bekleme önce çalışır ve neyi beklediğini söyler (TR/EN günlük satırları; pencerenin sunucu denetimi notu paket yöneticisini ve duruşu anar); beklemeyen her kanıt paket etkinliğini yine reddeder ve önceden meşgul sayılan her şey yine meşgul sayılır. (2) ESRCH ile başarısız olan süreç başına `/proc` okuması, ENOENT gibi bitmiş bir süreçtir (`comm`, `status`, PackageKit'in `maps`'i; eksik harita ancak süreç dizini de yoksa sayılır); bin denetimde bir kadar ret oluyordu. (3) `cbb6e0f27` üzerinde ilk laboratuvar denemesi (Debian 13): basıştan yedi saniye sonra dpkg kilitlerini alan bir `apt-get install`, kurtarma kitinin geçiş denetleyicisinin (`internal/recoveryruntime` `runPromotionChecker`) 60 sn beklemesine ve `runtime_unsupported_protocol` ile reddetmesine yol açtı; `update.sh` EXIT tuzağından önce tipsiz "independent recovery runtime preparation is unconfirmed" ile çıktı, bu yüzden Agent işçi birimini başarısız bıraktı ve pencere kurtarma kaydının yalın "failed"ini hâlâ gelecek bir kurtarma sandı: kilitli, güncelleme düğmesi yok (kod kilidi tarayıcının sakladığı işlemde tutar; 2. laboratuvar denemesi böyle takılı bir sunucuda yeni bir tarayıcı oturumunun kilitli olmadığını ve güncellemeyi sunduğunu, güncellemenin de başarılı olduğunu doğruladı; asıl profil artık olmadığından "aynı tarayıcı kilitli kalır" yeniden denenmedi). Artık ilk sınırlı bekleme hazırlıktan önce çalışır (`preflight_host_idle_before_recovery_runtime`, tuzak yokken yazılan tipli değişmemiş duruş), geçiş niyetinden önce hâlâ meşgul denetleyici `runtime_package_manager_busy` / `runtime_operation_active` ve tipli `package_manager_busy` / `recovery_runtime_preflight_failed` değişmemiş duruşudur (niyetten sonra mevcut ret kalır), Agent tipsiz hazırlık duruşunun birimini temizler, pencere bu duruşu `recovery runtime-status --lang en|tr` ve her yanıtın ne anlama geldiğiyle kapatılabilir gösterir (kurulu sürüm ve veriler değişmedi; kitin kendi hazırlığı yarım kalmış olabilir); pencere kapatıldıktan sonra kart bunun ve kaydı neden tutmayan tipli duruşların için "kurulu sürümü değiştirmeden durdu" der. Raporlanmamış iki kaydın incelemesi (19 Kas): `fail_update_preflight` kendi özetini yalnız ilk denetim için yazar ("henüz EXIT tuzağı yok" yerine testle sabitlenen açık bir yerel bayrak); ön denetim ikilileri o denetim birini çalıştırmadan önce doğrulanır; yeniden deneme artık `.promote-*` kit kopyası bırakmaz; meşgul denetleyici reddi `Error` ve `ReasonCode` ile aynı okunur; tek bir sözleşme "unconfirmed" satırını, Agent ve web okuyucularını ve kurtarma aracının tipli bildirimlerini tek metin tutar; sağlamlaştırma: Agent'ın paket taraması paket yöneticisi adını yalnız root kullanıcı kimliği olan süreç için sayar (sahibi okunamayan yine sayılır), böylece sıradan bir hesabın `apt` ya da `dpkg` adlı süreci artık her güncellemeyi bekletmez. Canlı bekleme satırının görünmediği bulundu (Agent bir hatanın yalnız son satırını saklar); yapılmadı, alpha.139 için listelendi. Ayrıca: disk kullanımı işçisi yazdığı ve karşılaştırdığı her an için tek saat (`usageNow`), bütçesi için tekdüze saat kullanır (PR #328; gerçek saat testlerin sabitlediği 15 Kasım 12:00'yi geçince beş test başarısız oluyordu; sunucuda davranış değişmez); `cmd/panel` yarış testleri ölçülen sürelere göre 33 parçada koşar (bir parça, başarısız test olmadan, yavaş çalıştırıcılarda 8 dakikalık sınırına ulaşıyordu) ve go işinin araç zinciri sözleşmesi her `cmd/panel` testini go1.26.5 ile listeler, her biri tam bir parçada değilse başarısız olur (`fix/ci-race-slices`, PR #329'da ölçüldü, buraya birleştirildi). Açık: bekleme ile son dondurulmuş denetim arasındaki birkaç saniyede başlayan bir paket işi güncellemeyi yine değişiklik yapmadan durdurur; pencerede canlı bir "… bekleniyor" satırı yok; alpha.136 laboratuvarında hangi denetimin reddettiği ve noble'daki `comm` adları ölçülmedi. Sürüm sırası 136 → 137; şema 079'da kalır. Laboratuvar: bitti, iki deneme. 1. deneme (`cbb6e0f27`): güncellemenin kendi yeniden yüklemesinin başlattığı günlük denetimle Ubuntu ilk basışı tamamlandı; sona eren süreçler arasında 2.000 denetim hiç reddetmedi; (3)'ü buldu. 2. deneme (`e83a0fc41`, 19 Kasım, ağır hata yok): Debian'da beklemesiz boşta güncelleme; basıştan 7 sn sonra başlayan gerçek kurulum yaklaşık bir dakika bekletti ve değişiklik yapmadan durdu (düğme geri geldi, birim başarısız kalmadı), sonraki basış başarılı; kit denetleyicisi meşgul sunucuyla iki kez: tipli duruş, geride hiçbir şey yok (`.promote-*` yok, runtime-status "none"); niyetten sonra oluşturulan doğrulanamayan duruş: pencere, TR ve EN runtime-status, tek yeniden deneme tamamladı; apt-daily ile çakışan Ubuntu ilk basışı; sıradan hesabın `apt`/`dpkg`'si güncellemeyi bekletmedi (50/50 boşta), root'unki bekletti; önceki derlemenin takılı bıraktığı sunucu yeni bir tarayıcı oturumundan güncellendi ve eski başarısız birim temizlendi; dpkg kilidi tutulurken güncelleme hiç ilerlemedi. Denenmeyenler: bekleme satırları (hiçbir yerde tutulmuyor), posta kutusu açma, "aynı tarayıcı kilitli kalır". Bulunan ve alpha.139'a taşınan: kit geçişini kendisi tamamladıktan sonra sürüm kurtarmasının `runtime_changed` satırı; eski kapatılmamış bildirimi olan tarayıcının kartta o girişimi göstermesi; hiçbir yerde tutulmayan bekleme satırları. "Hazırlık doğrulanamadı" penceresi 2. denemeden sonra kendi doğru açılış cümlesini aldı (yalnız metin). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.137.tr.md). | Yayımlandı |
| 61 | `v0.1.0-alpha.138` sürüm incelemesi. **Yayımlandı, 19 Kasım 2026 (sürüm commit'i `edf77685a`; ön sürüm 21:27:56Z; portal yaklaşık 22:11Z, dış denetim 27/27).** İki işlik küçük bir sürüm (sahip, 19 Kasım 2026); yayımlanmış alpha.137'nin üzerine gerçek birleştirme commit'leriyle iki kulvar: `a139/programs-tab` (PR #330, sürüm PR'ı) ve `a139/mailbox-settings` (PR #332). (1) Bir alan adının programları ve yapay zekâ uygulamaları Site bölümünden çıkıp Site'ın hemen ardında kendi bölümlerine, Programlar'a geçer (on bölüm; açık menünün yanında 1440 piksele tek satırda sığsın diye sekmelerin yan boşluğu 12 → 10 piksel): "Programlar ve Python uygulamaları" ile "Yapay zekâ ve otomasyon" kartları değişmeden, sitenin kendi kartı önce; Site'ta Site türü, Uygulamalar, PHP ayarları, Yönlendirmeler kalır; Genel Bakış'ta bir kutucuk; her eski adres (`?tab=programs`, `?tab=ai`, alpha.132–137'nin `?section=site&part=programs|ai` adresi) onları Programlar'da açar ve yerinde yeniden yazılır (ayrıldığı bölümle adlandırılan parça kendi bölümüne götürülür); kılavuz (konu `domain.programs`, yapay zekâ konusu `domain.programs.ai`) ve "Site bölümü" ya da "Programlar sekmesi" diyen cümleler Programlar bölümünü anar (EN, TR). Bölüm, içinde yapılabilecek bir şey olduğunda çizilir: site zaten o türdeyse, alan adı o türden bir kayıt tutuyorsa ya da plan içeriyor ve site türü yenisini alıyorsa kart çizilir (`NEW_REFUSED_ON`: program `node`/`service_app`, yapay zekâ uygulaması `node`/`service_app`/`runtime_app` üzerinde reddedilir; sunucunun koşullarıyla aynıdır ve bir test onları kaynağından okur); ekip üyesine ve yalnız DNS alan adına asla; Node.js sitesinde yoktur. (2) Bir program ile bir yapay zekâ uygulaması artık birbirinin alan adını almaz: sunucu, hiçbir şey kaydetmeden önce, program kaydı olan (yayında ya da yalnız oluşturulmuş) ya da türü `runtime_app` olan bir alan adında yapay zekâ uygulamasının kurulmasını (işleyici ve işlemi; neden `program_created`) ve güncellenmesini, bir yapay zekâ uygulaması kuruluyken de programın yayına alınmasını (`app_installed`) reddeder; önceden ikisi de alan adını ötekinden alabiliyordu, ardından alan adı silinemiyordu ve ekran, plan ve türe bakarak, kalanı kaldıran kartı artık çizmiyordu. Alan adı listesi `holds_program` / `holds_app` taşır (ek alanlar; yanlışken ve ekip üyesine yazılmaz; bütün liste için birer sorgu) ve Programlar, plan ya da tür ne derse desin, bir alan adının tuttuğu her şeyin kartını çizer; böyle bir kart onu yönetmeye ve kaldırmaya yarayanları sunar, oluşturma formunu yalnız plan içeriyor ve tür yenisini alıyorsa, öteki türe hizmet veren alan adında onu yeniden yayımlayacak hiçbir şeyi sunmaz (yayına alma, Aç, güncelleme ya da kurulumu yeniden deneme yok). (3) Her posta kutusu satırının Diğer menüsü "Bağlantı bilgileri…" ile başlar: kullanıcı adı, IMAP, POP3 seçeneği ve SMTP, bağlantı noktası ve güvenlikle, satırın web postası bağlantısı, değer başına kopyalama ve Tümünü kopyala (sayfanın dilinde düz metin, parola asla) içeren panel penceresi; sunucu söylüyorsa giden posta oturum açma satırı; posta burada kurulu değilse engel satırı ve kapalı Tümünü kopyala; gösterilen ad doğrulanmamışsa bilinmiyor satırı ve kopyalanan metinde not; posta kutusu oluşturuldu bildirimi onu önerir ve eylemli bildirimler kapatılana dek kalır; salt-okur ekip üyesi onu Web postası'nın yanından açar. (4) `mail/setup` (Ayarlar sekmesi ve pencere) her alan adı için posta programlarına verilen posta adını söyler (`mailClientHost`: sunucunun kendi posta adı ya da postayı sunan bir sertifikayla seçilmiş `mail.<alan adı>`; autoconfig'de `mail_host` olarak taşınır); alt alan adlarına, sitesi olmayan alan adlarına ve adı kullanımda olan alan adlarına, bu sunucunun ne seçtiği ne de eşleşen sertifikayla sunduğu `mail.<alan adı>` veriliyordu. Bilinen sınırlar: Node.js çalıştırma denetimleri Site → Site türü altında kalır; sunucunun İngilizce yedek retleri hâlâ "Programs tab" der; postası olmayan sunucuda alt alan adının posta adı "ulaşmayabilir" der; pencerede kendiliğinden kurulum ipucu yok. Sürüm sırası 137 → 138; şema 079 olarak kalır. Laboratuvar: bitti, `7f92ef233` üzerinde bir deneme (Debian 13 ve Ubuntu 24.04, etiket derlemesi 145), ağır hata yok: ikisi de panelin kendi sayfasından kendiliğinden güncellendi; yayındaki bir programın alan adında doğrudan n8n kurulumu `program_created` ve cümlesiyle reddedildi, hiçbir şey kaydedilmedi, program 45 denetimin 45'ine yanıt verdi; planın `program_apps` hakkı kapalıyken oluşturulmuş, hiç yayına alınmamış bir program kaldırma düğmesiyle gösterildi, kaldırıldı ve alan adı silindi; on girişli satır 1440'ta (tek satır) ve 390'da (kendi içinde kayar, sayfa kaymaz); eski adresler Programlar'a varır; posta kutusu penceresi iki genişlikte TR/EN, parolasız Tümünü kopyala, yeni posta kutusu düğmesi; `mail/setup` bir alt alan adı ve sıradan bir alan adı için `mail.dr.test` adını verir, 993, 995 ve 587'de sertifikayla eşleşir, IMAP oturumu açılır; çiftte bir alan adı oluşturulup silindi. Denenmedi: ikisini birden tutan alan adı (laboratuvarın Debian 13 / Ubuntu 24.04 sunucularına yapay zekâ uygulaması kurulamıyor: Node.js 24, Python 3.11–3.12 yok), Node.js sitesi, doğrulanmamış posta adı uyarısı. Laboratuvardan sonra düzeltildi (yalnız ekran): oluşturulmuş bir program tutan PHP alan adı yapay zekâ kartının Kur düğmesini sunuyordu (`program_created` ile reddedilir); ekranın kuralı artık sunucu gibi öteki türün kaydında da reddeder (`newRefused(kind, type, holds)`, sunucunun iki reddiyle her tür ve kayıt için karşılaştırılır); o kart çizilmez, uygulama kaydının yanında program oluşturma da sunulmaz. Programlar'daki kılavuz "?" düğmesi tam sayfa bir yakalamada bölümün başında açılır göründü; normal pencere yüksekliğinde Programlar kısmına kayar (ölçüldü, 39. grup `y39guide`). Dört stil yeniden adlandırıldı (sahip, 20 Kasım 2026): `celik`, `sky` (Sky / Gök), `forest` (Forest / Orman), `amber` (Amber / Kehribar); adlar metin kataloğundan, saklanan eski kimlik yenisi olarak okunur ve geri yazılır. Laboratuvarda bulunan, alpha.145'e taşınanlar: n8n'in "henüz kurulamaz" satırı iki dili karıştırır ve olanaksız bir Node.js kurulumunu gösterir; yedek DNS sunucusunu bekleyen alan adı silme önce durdu der; Debian 13 / Ubuntu 24.04'e yapay zekâ uygulaması kurulamıyor. **Hiçbir P0 maddesi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.138.tr.md). | Yayımlandı |
| 62 | `v0.1.0-alpha.139` sürüm incelemesi. **Yayımlandı, 20 Kasım 2026 (sürüm commit'i `f1e35edf3`; ön sürüm 02:33:00Z; portal yaklaşık 02:36Z, dış denetim 27/27).** İki işlik küçük bir sürüm (alpha.135 laboratuvarı), yayımlanmış alpha.138 üzerinde iki kulvar: `a140/host-record-receiver` (PR #334, içine alındı) ve `a140/dnsadd` (sürüm PR'ı). (1) Uzak DNS ana makine kaydı alıcısı (`POST /api/v1/dns/remote/receiver/host-record`, D-022'nin isteğe bağlı yetkili kayıt otomasyonu, kopyalamadan ayrı) doğru ve zamanında yanıt verir. alpha.135 laboratuvarında bir yedeğin isteği var olmayan bir kayıt için CONFLICT aldı (kurulum anlık görüntüsü, altında bir müşteri bölgesi olduğu için bütün altyapı bölgesini reddetti) ve DNS kilitlerini ~29 sn tutan bir alan adı silmesinin arkasında, ana sunucunun günlüğünde iz bırakmayan "bilinmiyor" aldı (gönderenin 10 sn başlık sınırı geçti; iptal edilen istek yeniden yetkilendirmede düştü ve hiçbir şey yazmayan bir yoldan 401 aldı). Şimdi: başka bir barındırılan bölge yüzünden ana makine kaydı yalnız o bölge adı yanıtlıyorsa reddedilir (`OUTSIDE_ZONE`; `readInfrastructureDNSSnapshotForHost`, tam adlar); `CONFLICT` yalnız addaki çakışmadır, bölge durumuna dayanan retlerin kodu `REMOTE_DNS_HOST_RECORD_ZONE_REVIEW`; alıcı DNS kilitlerini en çok 3 sn dener ve `Retry-After` ile 503 meşgul döner, kodsuz, böylece alpha.137/138 ikincil bunu bilinmiyor okur ve yeniden sorar; şu an okunamayan kimlik bilgisi iptal değil meşguldür; hiçbir şey uygulamayan her yanıt bir günlük satırı ve denetim kaydı bırakır (`dns.remote.host_record.refused`, kodu ile), ayrılan gönderen dahil. Yazmadan sonraki yayım gönderene sığsın diye kesilmez: yineleme o sürerken meşgul, sonra `present` olur, asla ikinci yazma olmaz. Uzak DNS yayım alıcısı aynı sınırla bekler (503 `REMOTE_DNS_BUSY`). Kurulum ikincili her 503'ü bilinmiyor okur (iki dakika sonra yeniden sorar) ve ZONE_REVIEW için kendi metnini gösterir. (2) Bir çiftin yedek DNS sunucusunda web postası adres denetiminde "Kopyala"nın yanında "Ekle…" (alpha.135 kulvarı yeniden uygulandı, sonra değişti): meşgul "hiçbir şey eklenmedi" ve "Yeniden sor…" (yeni istek kimliği) ile biter; taşımanın 10 sn'si içinde yanıt yoksa görünür 25 sn bekleme sonrası bir kez yeniden sorulur ve "present" onu eklendi olarak bitirir; ZONE_REVIEW ana sunucunun yöneticisini adlandırır; CONFLICT cümlesi hem bir çakışma hem eski bir ana sunucunun bölge geneli nedeni için doğrudur; denetim `webmail.address.dns_record.busy`; adres kartı yalnız Roundcube sayfasında yüklenir (PostgreSQL bileşen sayfası onunla rota bütçesini aşıyordu). (3) Kurulum incelemesinin bölge geneli çakışma kuralı değişmedi ama kendi nedeniyle söylenir: plan incelemesi engeli `server_setup_infrastructure_dns_zone_overlap`, katılma beklemesi `server_setup_peer_zone_overlap` (önceden bir kayıt çakışıyor / katılan sunucunun adlarını değiştirin diyordu). Panel portu kartı artık cPanel'i anmıyor; üç açıklama artık Plesk'i anmıyor. Sürüm sırası 138 → 139; şema 079'da kalır. Laboratuvar: bitti, 20 Kasım 2026'da bir deneme (UTC 19 Kas 23:49 – 20 Kas 00:43; alpha.138 durumundan Debian 13 PowerDNS ana ve Ubuntu 24.04 BIND yedek, `944363ee4`'ten derlenen yalnız laboratuvara ait alpha.146 etiketi), ağır hata yok: ikisi de panelin kendi sayfasından kendi kendine güncellendi (her biri yaklaşık 1,5 dk, hatalı birim yok, DNS yanıtları öncesinde ve sonrasında aynı); ana alan adının altında müşteri bölgeleri varken (alpha.135 hatası) yeni bir ad için "Ekle…" kaydı ekledi, kart yenilemeden hazır oldu, kayıt iki sunucuda da yanıtlandı, ana sunucu `created` olarak günlüğe ve denetime yazdı; bir alan adı silmesinin yaklaşık 3. saniyesinde basılan "Ekle…" yaklaşık 2 sn'de meşgul ile bitti, hiçbir şey yazılmadı, `REMOTE_DNS_BUSY` günlüğe ve denetime yazıldı, silmeden sonra "Yeniden sor…" kaydı ekledi (başka bir silmenin 6. saniyesindeki önceki basış kilitler için 3 sn'den az bekledi ve uygulandı, tasarlandığı gibi); müşteri bölgesinin içindeki bir ad bölge dışı cümlesiyle bitti; zaten başka yeri gösteren bir ad kartın kendi "başka bir sunucuyu gösteriyor" satırını gösterdi, "Ekle…" yok (doğrudan gönderilen istek: CONFLICT, kayıt değişmedi); araya giren bir CNAME: ret cümlesi, CONFLICT, değişmedi; ana alan adının dışındaki bir ad: yalnız Kopyala; yedekteki bir müşteri: denetim yok, "Ekle…" yok, istekler 403; kurulum planı incelemesi bölge çakışması cümlesini gösterdi (TR, EN), başlatma kapalı, genişletme temiz iptal edildi; olağan sayfalar ve çiftte bir alan adı oluşturulup silindi. Denetlenmedi: katılma çakışması cümlesi (katılan bir sunucu gerekir), ekrandaki eski port cümlesi (iki laboratuvar sunucusu da 1923 kullanıyor; iki sunucunun sunduğu arayüz dosyalarında EN ve TR olarak bulundu, cPanel'i anan dosya yok), 25 sn sonraki kendiliğinden yeniden soru (yanıtsız kalan istek olmadı). Bulunan ve alpha.145'e taşınanlar (hiçbiri güvenlik ya da veri kaybı değil): Roundcube günlüğü Türkçe sayfada İngilizce "-- No entries --" gösteriyor; Roundcube kurulum reddi iç rol adlarını anıyor; katılmış bir çiftteki kurulum özeti "katılacak sunucu henüz bağlanmadı" diyor; meşgul sonu ilk adımın bekleme saatini koruyor; kurulum adımlarından yanıtlar değişmeden geçmek adım başına bir `server.setup.draft` satırı yazıyor. **Hiçbir P0 maddesi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.139.tr.md). | Yayımlandı |
| 63 | `v0.1.0-alpha.140` sürüm incelemesi. **Yayımlandı, 20 Kasım 2026 (sürüm commit'i `feef6da42`; ön sürüm 12:56:56Z; portal yaklaşık 13:00Z, dış denetim 27/27).** Taşınan dört işin küçük düzeltme sürümü (alpha.138 ve alpha.139 laboratuvarları; önceki listenin 1, 2, 3, 12 ve 30. maddeleri), yayımlanmış alpha.139 üzerinde iki kulvar: `fix/ai-apps-truthful` (PR #338, birleştirme commit'iyle içine alındı) ve `fix/db-delete-once` (sürüm PR'ı, #339). (1) Veritabanı silme, silinmesi istenen veritabanını bir kez siler. Önceden her basış `DROP DATABASE IF EXISTS <ad>` gönderiyordu; kayıtlar silmenin ardından gelmediğinde (kaybolan yanıt, kaldırılamayan kullanıcı ya da haklar, yazılamayan kayıtlar) kayıt listede kalıyordu ve arada aynı adla açılmış bir veritabanı (silme bitene dek o ada tam adlı haklarını koruyan müşterinin kendi kullanıcısıyla, elle, bir geri yüklemeyle ya da bir kurulumla) sonraki basışla içindekilerle birlikte siliniyordu; alan adının veritabanlarını silmesi istenen alan adı silme de yeniden denemesinde aynısını yapıyordu. Şimdi silme önce veritabanının kimliğini okur (PostgreSQL'in oid'i; bu makinenin MariaDB'sinde veritabanı dizininin aygıtı, düğüm numarası, düğüm kuşağı ve doğum zamanı; Agent'ın yeni `DatabaseIdentityV1`'i) ve hiçbir şey silinmeden önce kaydın bir işaretinde saklar (`panel_settings` `database_delete_v1:<id>`); `DropDatabaseOnceV1` yalnız motor o kimliği gösterirken siler (silindi, yok, başkası; istemcisi hata veren silme ifadesi yeniden okunur). Ondan sonraki basışlar yalnız kullanıcıları ve kayıtları bitirir; arada açılmış veritabanı kullanıcılarıyla bırakılır ("exists"); kimlik yoksa ayırt edilemeyen hiçbir şey silinmez (`DATABASE_DELETE_UNVERIFIED`, yönetici sunucuda karar verir). Doğrulanmış bir ret işareti siler, bilinmeyen sonuç işareti tutar, kayıtların işlemi onu kaldırır. Şema değişikliği yok. (2) Yedek DNS sunucusunun bölge listesi onayını bekleyen alan adı silme, yedek onayı çoktan verdiği ve kurulu uzlaştırıcı kaldırmayı sonraki denetiminde yayımladığı halde "durdu … yeniden silin" diyordu (alpha.138 laboratuvarında 51 sn); uzlaştırıcı kuruluyken hazır bir yayımlayıcı artık aynı beklemedir (`dns_peer_catching_up`, çift yoksa `dns_removal_waiting`); "incomplete" yalnız onu kendiliğinden yayımlayan bir şey yoksa. (3) "Ekle…"nin meşgul sonu ilk adımı tamamlanmış gösterir ("{server} sunucusu yanıt verdi"). (4) Yapay zekâ ve otomasyon uygulamaları: sürümle kurulan bir bileşen (Node.js) için genel kurulum isteği hiçbir şey sıraya girmeden reddedilir; "henüz kurulamaz" satırı yapılandırılmış olgulardan okuyanın dilinde kurulur (uygulamanın ihtiyacı, sunucuda olan, sonraki adım); yöneticinin eylemi Bileşenler → Node.js'i ya da Bileşenler → Python'u açar; sunucunun işletim sisteminin çalıştıramadığı bir uygulama müşterilere ve bayilere gösterilmez ve sunulamaz. alpha.138 notlarındaki "Debian 13 ve Ubuntu 24.04'te yapay zekâ uygulamaları kurulamaz" cümlesi alpha.140'ın notlarında düzeltildi. Laboratuvar denemesi (bir deneme, 20 Kasım 2026, alpha.139 durumundan PowerDNS'li Debian 13 ana ve BIND'li Ubuntu 24.04 yedek, `06fcfae31`'den derlenen yalnız laboratuvara ait alpha.147 etiketi), ağır hata yok: iki güncelleme panelin kendi sayfasından (ikisi de günlük paket işini bekledi); MariaDB ve PostgreSQL'de düz veritabanı silme; kesilen bir yanıttan sonra yeni satırlarla aynı adlı bir veritabanı (Ubuntu 24.04'te müşterinin kendi kullanıcısıyla, Debian 13'te elle açılan) MariaDB'de (iki sistemde) ve PostgreSQL'de TR ve EN yeniden basılan Sil'den sağ çıktı, sayfa nedenini söyledi, elle silindikten sonra Sil bitirdi; kimlik hiç boş değildi (MariaDB düğüm numarasını yeniden kullandı; kuşak ve doğum zamanı ayırdı; PostgreSQL oid ile); her kesilen yanıt silme yapılmış, kullanıcılar ya da haklar kalmış olarak bitti; bir MariaDB ve bir PostgreSQL veritabanıyla alan adı silme; kurulumdan önce Debian 13'te yapay zekâ uygulamaları (Türkçe satırlar, Node.js sürüm listesi, Open WebUI sunulamaz ve müşterilere görünmez); genel Node.js kurulumu reddedildi, hiçbir şey sıraya girmedi; sayfadan Node.js 24 ve n8n (9 dk 24 sn, yaklaşık 3 GB, HTTPS, yeniden başlatmadan sağ çıktı); Ubuntu 24.04'te Python onarımı (python3-venv, python3.12-venv) ve sayfadan Open WebUI, her yerde ilk kurulumu (6 dk 18 sn, klasör 8,3 GB, dururken yaklaşık 2 GB bellek; pip sırasında kök dosya sistemi 23 GB'ın %96'sına çıktı); 390 px'te TR ve EN "Ekle…"nin meşgul sonu. Denetlenmeyenler: "yedek DNS sunucusunu bekliyor" cümlesi (iki alan adı silme de 12-14 sn'de bitti, çünkü yedek silme sırasında onayladı; "durdu … yeniden silin" de görünmedi); müşterinin "Node.js'i yönetici kurar" satırı; tek alan adında bir program ve bir yapay zekâ uygulaması (süre). Bulunan ve alpha.145'e taşınanlar (hiçbiri güvenlik ya da veri kaybı değil): yapay zekâ uygulaması kurulumunu durdurmanın yolu ve öncesinde boş disk denetimi yok; Debian 13 Programlar bölümünde Open WebUI için "Katalog yönetiminde sunun" (Open WebUI'ın kaldırılmasıyla ortadan kalkar: sahip 20 Kasım 2026'da Open WebUI'ı geri çekti, alpha.141 onu katalogdan çıkarır); Python onarımının ön izlemesi paket adlandırmıyor; MariaDB kullanıcıyı zaten kaldırmışken "kullanıcılarına dokunulmadı"; alan adı silme sırasında yaklaşık 9 sn "İşlenecek veritabanı yoktu"; aynı adlı veritabanı durumu kırmızı hata renginde; son hizmet işlemi eski, başarısız bir genel Node.js kurulumu; sertifika onayı her zaman Let's Encrypt diyor. **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.140.tr.md). | Yayımlandı |
| 64 | `v0.1.0-alpha.141` sürüm incelemesi. **Yayımlandı, 20 Kasım 2026 (sürüm commit'i `cccb08fab`; ön sürüm 19:46:26Z; portal yaklaşık 19:49Z, dış denetim 27/27).** Bir güvenlik sürümü (sahip, 20 Kasım 2026: root yalnız yöneticidedir); yayımlanmış alpha.140 üzerinde üç hat: `security/s1-sql-rights` (sürüm PR'ı, #343), `fix/pg-utf8` (PR #340) ve `fix/withdraw-open-webui` (PR #341), birleştirme commit'leriyle katıldı. (1) Bir dosyadan gelen SQL (bir yedeğin dökümü, bu sunucudan ya da müşterinin yönettiği uzak bir hedeften; başarısız bir geri yüklemeden sonra geri konan güvenlik kopyası; veritabanı, site ve WordPress kopyaları; cPanel içe aktarması; müşterinin içe aktarması) yalnız hedef veritabanının kendi hesabıyla yüklenir: MariaDB'de korumalı kipteki istemciyle, veritabanının kendi kullanıcısı olarak ve sitenin hesabı altında (tanımlayıcılar yükleyen kullanıcı olarak yazılır; korumalı kipi olmayan istemci reddedilir, yerine başkası konmaz; hiçbir şey yüklenmeden önce ikili günlük kapısı denetlenir), PostgreSQL'de protokol üzerinden sahip rolüyle tek işlemde (yönetici rolü ya da sahip olmayan rol reddedilir); cPanel içe aktarması yalnız yeni veritabanında hakkı olan, sonra kaldırılan geçici bir hesapla. Önceden geri yükleme ve kopya bunu motorun yöneticisi olarak çalıştırıyordu (`mysql` korumalı kip olmadan root olarak, `psql` postgres olarak). Panel her veritabanının kayıtlı hesabını geri yükleme ve kopyayla gönderir; eksik ya da reddedilen hesap güvenlik yedeğinden önce reddedilir (`BACKUP_RESTORE_DATABASE_ACCOUNT`, `BACKUP_RESTORE_CLIENT_UNSAFE`, `BACKUP_RESTORE_NEEDS_ADMINISTRATOR`; uzakta `DATABASE_ACCOUNT`, `DATABASE_CLIENT_UNSAFE`, `DATABASE_NEEDS_ADMINISTRATOR`). (2) Yöneticinin her PostgreSQL oturumu (psql, pg_dump, pg_restore; postgres ya da bir kümenin sahibi olarak) tek bir yardımcıyla `pg_catalog, pg_temp` arama yoluyla başlar; başka her başlatmada bir koruma testi düşer. (3) Panelin oluşturduğu PostgreSQL veritabanları template0'dan UTF-8'dir (17'den itibaren yerleşik C.UTF-8), oluşturduğu kümeler UTF-8'dir, var olan kümeler asla değiştirilmez; veritabanı kartı her veritabanının metin kodlamasını tek bir uyarı ve çıkış yoluyla (Kopyala) gösterir; bir dökümün SQL_ASCII istemci kodlaması her yüklemede denetlenir; yeni bir veritabanı başka hesaplara kapalıdır (`ALLOW_CONNECTIONS false`, `REVOKE ALL … FROM PUBLIC`, sonra açılır, geri okunur); önceden açılmış veritabanları sonraki bir sürüme dek başka hesapların oturum açmasına açık kalır. (4) Open WebUI katalogdan çıkarıldı (sahip, 20 Kasım 2026); bir alan adının zaten tuttuğu kurulum görünür kalır, çalışır ve kaldırılabilir. Sürüm sırası 140 → 141; şema 079'da kalır. Laboratuvar denetimi (tek deneme, 20 Kasım 2026, UTC 15:25'ten yaklaşık 16:55'e, alpha.140 durumundan PowerDNS'li Debian 13 ana ve BIND'li Ubuntu 24.04 yedek, `68b8d1d20`'den derlenen yalnız laboratuvara ait alpha.148 etiketi), ağır hata yok: iki güncelleme de panelin kendi sayfasından, kendiliğinden (yaklaşık 2 ve 2,5 dk, hatalı birim yok, DNS yanıtları önce ve sonra aynı); Debian 13'te müşterinin kendi uzak hedefinde değiştirilmiş bir paket (istemci komutları, her hakkı ya da yönetici niteliğini veren bir komut, kimin çalıştırdığını kaydeden bir satır; sonra yalnız SQL), MariaDB ve PostgreSQL'de, güncelleme öncesi ve yeni: her geri yükleme reddedildi, işaret dosyası yok, kazanılan hak yok, öbür müşterinin satırları değişmedi, güvenlik yedeği geri kondu; veritabanının arama yolu onlara çevrilmiş PostgreSQL işlevleri ve işleçleri yöneticinin oturumlarınca çalıştırılmadı (Denetle, Dışa aktar, kart bilgisi; her oturum sabit arama yoluyla başladı; sahibin kendi oturumu onları çalıştırdı); güncellemeden önce alınmış yerel bir yedek ve yeni bir yedek iki motorda da Türkçe harflerle geri yüklendi; iki motorda Kopyala (PostgreSQL kopyası UTF-8 ve yalnız kendi kullanıcısına açık); parola panelin dışında değiştirildikten sonra geri yükleme hiçbir şey yazılmadan reddedildi, Yeni parola ver… ile geri yüklendi; yeni bir PostgreSQL veritabanı başka hesabın yeni ve eski kullanıcısını reddetti, sahibi bağlandı, önceden açılmış bir veritabanı öbür kullanıcıyı hâlâ içeri aldı (bilinen sınır); yeni veritabanları Türkçe gidiş-dönüşle UTF-8 ve kartta "Metin: UTF-8"; Open WebUI katalogdan ve Programlar'dan kalktı, sunma ve kurma reddedildi, kuyruğa bir şey girmedi. Denetlenmeyenler: şablonları SQL_ASCII olan bir PostgreSQL sunucusu (iki laboratuvar sunucusunda da yoktu: Debian 13'ün 17'si de, bu denemede alpha.140'ın koduyla Bileşenler'den PGDG'den kurulan Ubuntu 24.04'ün 16'sı da UTF-8 C.UTF-8 idi), bu yüzden orada UTF-8 oluşturma, kartın uyarısı ve SQL_ASCII'den Kopyala yalnız özel motorlarda çalıştı; Ubuntu 24.04'te değiştirilmiş paketle MariaDB; site kopyası, İçe aktar, WordPress kopyası, cPanel içe aktarması; eklenen kullanıcıların kapalı bir veritabanına bağlanması; var olan bir Open WebUI kurulumu. Bulunan ve Taşınanlar: bir veritabanını başka bir PostgreSQL kümesine taşımak müşterinin işlevlerini hâlâ yöneticinin haklarıyla çalıştırıyor (alpha.143); alpha.145'e: SQL_ASCII bir kümede laboratuvar denemesi (ilk madde); PostgreSQL'de bir veritabanına eklenen kullanıcılar geri yüklemenin yeniden kurduğu nesnelerdeki haklarını yitiriyor; MariaDB olayları yedeklerde yok; laboratuvardan (hiçbiri güvenlik ya da veri kaybı değil): reddedilen değiştirilmiş paket genel bir hata gibi okunuyor; uzak geri yükleme indirilen paketi yerel listede bırakıyor ve aynı adlı geri yüklemeyi engelliyor; Türkçe parola reddinin altında İngilizce teknik satır; "bu sitenin yedeğinin neleri içereceği okunamadı"; PostgreSQL'i kaldırmak ikinci basış istedi; alan adı silinirken yine "işlenecek veritabanı yoktu". **Hiçbir P0 maddesi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.141.tr.md). | Yayımlandı |
| 65 | `v0.1.0-alpha.142` sürüm incelemesi. **Yayımlandı, 21 Kasım 2026 (sürüm commit'i `7e51e951a`; ön sürüm 12:51:06Z; portal yaklaşık 12:54Z, dış denetim 27/27).** Bir güvenlik sürümü (sahip, 20 Kasım 2026: root yalnız yöneticidedir; bir bayi ya da müşteri başka bir müşterinin ya da sunucunun hiçbir şeyine ulaşamaz); yayımlanmış alpha.141 üzerinde iki hat: `security/s2-names` (sürüm PR'ı, #344) ve `security/s3-files-mail` (PR #345, birleştirme commit'iyle katıldı). (1) Tek ad kuralı, panelde (`cmd/panel/hostname_claim.go`) aboneliğe ad veren her yolda (oluşturma, takma ad, cPanel içe aktarma, abonelik devri) ve yeniden veritabanında (göç 080, altı tetikleyici): başka bir hesabın adına ya da sunucunun kendi adlarından birine (altyapı bölgeleri, alan adı olmayan bölgeler, panelin, makinenin, ad sunucularının, postanın ve web postasının adları, eş sunucunun adları, ana alan adı) eşit, onun altında ya da üstünde bir ad, bir müşterinin ya da bayinin aboneliği için reddedilir; yöneticinin kendi aboneliği bilerek tutabilir; sıradan bir hesap adı kim tutarsa tutsun tek yanıt alır (`HOSTNAME_NOT_AVAILABLE`), yönetici nedeni görür; var olan bir bölge hiçbir zaman bir müşterinin alan adına verilmez; adlarını alacak hesabın tutamayacağı devirler reddedilir (`TRANSFER_NAME_OVERLAP`); Alan adı ekle, adı geçen aboneliği erişim denetiminden sonra okur. (2) Türetilen sistem hesabı başka bir sitede ya da sistemde olan alan adı oluşturmadan önce reddedilir; Agent `site_identity_exists` yanıtını verir ve hesabın adıyla yapılan her adımdan önce ev dizinini kanıtlar (crontab, FTP girişleri, dosya erişimi, süreçler, hesap; WordPress araçları ve katalog kurulumu). (3) Bir Node.js sitesinin portu 3001-3999 arasından gelir ve hiçbir zaman panelin, hizmetlerinin ya da hizmet uygulaması ve program aralığının portu olmaz; Agent böyle bir portu yeniden reddeder (`APP_PORT_NOT_ALLOWED`). (4) Bir sitenin dosyalarını sunan her blokta `disable_symlinks if_not_owner` (sahibin kendi ayarı korunur); siteye özel vhost, ek ve PHP-FPM havuz dosyaları 0640, barındırma kökü 0711, bir kez düzeltilir, sahibin değiştirdiği kipler korunur; müşteri yönergeleri bağlantı kuralını kaldıramaz, klasör listeleyemez, PHP ayarlarını değiştiremez, nginx'e root olarak dosya okutamaz; kullanılan bir FTP giriş adı tek yanıt alır. (5) "Şu anki sorunlar", bir kurulumun zaten tuttuğu ve kuralın reddettiği adları ve Node.js portlarını listeler (`name_overlap`, `name_server_reserved`, `node_port_reserved`); var olan hiçbir şey değiştirilmez. Sürüm sırası 141 → 142; şema 079 → 080 (yalnız tetikleyiciler; çakışma tutan veritabanı da geçer ve çalışır; sürüm kurtarma laboratuvarı 80'i sabitler). Laboratuvar denetimi (tek deneme, 21 Kasım 2026, UTC 09:07'den yaklaşık 10:57'ye, alpha.141 durumundan PowerDNS'li Debian 13 ana ve BIND'li Ubuntu 24.04 yedek, `9377f1cc8`'den derlenen yalnız laboratuvara ait alpha.149 etiketi; aynı bayinin ayrı hesaplardaki iki müşterisi), ağır hata yok: güncellemeden önce (alpha.141'in kodu) ikinci müşterinin birinci müşterinin alan adı altındaki adı iki sunucuda da DNS'te yanıt verdi ve zamanlanmış görevinin onun dosyalarına ve web grubunun okuyabildiği bir sunucu dosyasına koyduğu bağlantılar içerikleriyle sunuldu; iki güncelleme de panelin kendi sayfasından, kendiliğinden (yaklaşık 1,5 ve 3 dk), şema 79 → 80 o çakışma dururken uygulandı ve panel onu listeledi (`name_overlap`), yeni hatalı birim yok, web, posta portları, DNS (iki sunucudan aynı yanıtlar), MariaDB ve PostgreSQL önceki gibi yanıt verdi, certbot deneme çalıştırmaları başarılı; güncellemeden sonra bağlantı üzerinden dosya yok (onun dosyalarına ya da sunucu dosyasına giden her bağlantı kendi sayfasını, 404'ü ya da 403'ü verdi; korunan bir klasörün içinde ve bağlantıyla değiştirilen bir site klasöründe de; onun dosyasını gösteren hata sayfası kaydedilirken reddedildi; kendi dosyasına giden bağlantı sunulmayı sürdürdü; Günlükler ekranının cümlesi TR ve EN), ad yok (onun alan adlarının ve sunucunun adlarının altında, onlara eşit ve üstünde, alan adı ve takma ad olarak: kimseyi adlandırmayan aynı cümle, hiçbir şey oluşturulmadı, hiçbir DNS yanıtı değişmedi; çakışma sayfadan silindi ve "Şu anki sorunlar" satırı kalktı), ortak bir sistem hesabı üzerinden zamanlanmış görev ya da FTP girişi yok (hiçbir şey yapılmadan reddedildi; onun hesapları, crontab'ları ve FTP girişleri değişmedi ve oturum açıyor; tek bir hesaba varan iki uzun ad için de aynı; kullanılan bir FTP giriş adı kimin tuttuğu söylenmeden yanıtlandı), sunucu portu yok (yeni bir Node.js sitesi 3001'i aldı; 8306, 11334, 3306, bir programın portu, 34000 ve başka bir sitenin portu `APP_PORT_NOT_ALLOWED` ile reddedildi, vhost'lar değişmedi); iki sunucuda siteye özel vhost ve havuzlar 0640, barındırma kökü 0711, sahibin değiştirdiği kip korundu, öbür müşterinin site hesabı barındırma kökünü listeleyemedi ve onun dosyalarını okuyamadı; yönetici bir alan adı oluşturdu, takma ad ekledi ve sildi; olağan sayfalar. Sayfanın yolu dışında: port retleri ve yöneticinin başka bir hesaba ad yerleştirmesi API'den; konan dosyalar, sahibin değiştirdiği kip, certbot'un laboratuvar sertifika yetkilisine kaydı ve iki `reset-failed` çağrısı root olarak. Denetlenmeyenler: güncellemeden sonra bir sunucu portundaki var olan Node.js sitesi ve Node.js genel klasöründeki bağlantı (alpha.141 böyle bir site açmayı zaten reddetti, durum hazırlanamadı); müşteri yönergesinin ekrandaki reddi (laboratuvarın müşterilerine yönergeler kutusu sunulmadı; yalnız testler); güncellemeden sonra web postası ve veritabanı web aracı (açılmadı); bir müşterinin ikinci sunucuda denediği adlar (orada hesabı yok). Bulunan, alpha.143'e planlananlar (hiçbiri güvenlik ya da veri kaybı değil): sunucunun adlarından birinin altındaki bir müşteri alan adına alt alan adı eklenemiyor (kimseyi adlandırmayan ret) ve bu alan adı "Şu anki sorunlar"da sunucunun adlarıyla çakışıyor diye listeleniyor (bu arada yönetici alt alan adını kendi hesabında ekleyebilir); yöneticinin reddi, adı tutan hesabın daha yakın adı yerine sunucunun adını söylüyor; uygulaması hatalı bir Node.js sitesi silinmiyor ve "Silinmeyi bekliyor"da kalıyor (çıkış yolu: root olarak `systemctl reset-failed celikapp-<id>.service`, ardından yeniden Sil; önceki sürümlerin de öyle davranıp davranmadığı belirlenmedi); aracının günlüğü, sahibin değiştirdiği kip korunduğu hâlde "0 kept" diyor. **Hiçbir P0 maddesi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.142.tr.md). | Yayımlandı |
| 66 | `v0.1.0-alpha.143` sürüm incelemesi. **Yayımlandı, 22 Kasım 2026 (sürüm commit'i `462c854fb`; ön sürüm 07:21:01Z; portal yaklaşık 07:24Z, dış denetim 27/27).** Bir güvenlik sürümü (sahip, 20 Kasım 2026: root yalnız yöneticidedir; bir bayi ya da müşteri başka bir müşterinin ya da sunucunun hiçbir şeyine ulaşamaz), yayımlanmış alpha.142 üzerinde üç şerit, `release/v0.1.0-alpha.143` sürüm dalına katıldı: `security/s3b-mail-signing` (PR #346, üç commit'i; bağımsız incelemeden sonra `fix/a143-mail`'de düzeltildi), `security/s1b-pg-leftovers` (çekme isteği yok; kendi değişikliği tek commit; küme taşıması çıkarıldı ve eski veritabanlarını kapatması bağımsız incelemeden sonra `fix/a143-pg`'de düzeltildi) ve `fix/a143-lab-corrections` (PR #350, tek commit'e indirildi). (1) Giden posta yalnız göndericinin kendi alan adı için imzalanır: `opendkim.conf` içindeki `SenderMacro {auth_authen}` imza anahtarını posta kutusu girişine bağlar (gönderim giriş ister; giriş posta kutusunun tam adresidir); sunucuda girişsiz oluşan posta (panel bildirimleri, root'un zamanlanmış işleri, otomatik yanıtlar; bu yolla yalnız root ve vmail posta teslim edebilir) eskisi gibi `From:` ile imzalanır ve `authorized_submit_users` `root, vmail` değilken imza yerinde gösterilmez; otomatik yanıt yalnız kutunun kendi adresinden ya da aynı hesabın alan adlarından ona yönlendirilmiş bir adresten verilir (panel ve aracı denetler; önceki yanıtlar ilk açılışta yabancı adresi kaybeder, yanıt penceresinde bir kez söylenir ve denetim kaydına yazılır); 25. port smtpd'si `main.cf` süzgeç listesini OpenDKIM'siz alır, her açılışta yeniden hesaplanır (sahibin süzgeçleri kalır; `main.cf` listesi değişken kullanırken korunur ve adıyla söylenir) ve OpenDKIM artık kurulu değilken sonraki açılışta ya da posta bağlamasında silinir, böylece OpenDKIM orada gelen imzaları artık denetlemez; otomatik yanıt, bir adı kimin tuttuğunu ya da bir adresin nereye teslim edildiğini değiştiren her işlemin içinde yeniden denetlenir, yeniden yazılamayan yanıt kapatılır ya da Şu anki sorunlar'da adıyla söylenir; yeni `opendkim.conf` önce `opendkim -n` ile denetlenir, OpenDKIM onunla çalışmazsa geri konur, yeniden başlatması dosya yerine konmadan önce borç olarak kaydedilir ve bir kesintiden sonraki açılışta yapılır, Postfix yazmaları hatada ters sırayla geri alınır, varsayılanında olan ayarlar yeniden silinir; imzayı değiştiren her yol durumunu kaydeder (erken dönüş bilinmeyendir, asla önceki "yerinde" değil); sahibin düzenlediği `opendkim.conf`, `main.cf` süzgeç listesi ya da 25. port süzgeç ayarı korunur (CelikPanel'in metni yanında `opendkim.conf.celikpanel-pending` olarak) ve "Şu anki sorunlar"da adlandırılır (`mail_signing`, her durum için sahibin somut adımıyla bir cümle); `SenderMacro`'suz derleme (Arch Linux paketi) önceki yapılandırmayı korur, bunu söyler ve ona seçenek asla önerilmez. (2) Küme taşımasının sahip haklarıyla yüklemesi bağımsız incelemeden sonra çıkarıldı: taşıma alpha.142'deki gibi davranır ve müşterilerin veritabanı kodunu hâlâ yöneticinin haklarıyla çalıştırır (güvenlik dizisi 6. madde, kabul listesi açık). (3) alpha.141'den önce açılan PostgreSQL veritabanları başka hesaplara kapatılır: panelin kendisi (`PostgreSQLPublicAccessScanV1/CloseV1/UndoV1`, sürüme bağlı; açılıştaki sakin dakikalardan, doğrulanmış güncellemeden ve sakin sunucudan sonra, ardından saatte bir) yalnız dokunulmamış varsayılan haklarda, içinde hiçbir izi olan kayıt dışı rol yokken (her nesne türünün sahipleri ve hakları, sütun hakları, veritabanına özel ayarlar, ilke rolleri, kullanıcı eşlemeleri, yayınlar, abonelikler), kayıtlı her kullanıcının rolü varken, kümede izleme ya da çoğaltma rolü yokken ve bir günlük izlemeden sonra kapatır (başladıktan en az 24 saat ve en az 24 denetim sonraki ilk denetim; bir değişiklik onu yeniden başlatır; kayıt dışı bir rolün bir kez bağlı görülmesi onu bitirir); kapatma kendini motorun içinde sınırlar (kilit 30 sn, komut 60 sn) ve ajan bir istemciyi 3 dakika sonra sonlandırır; bilinmeyen ya da kaybolan yanıt kaydı korur, hiçbir şeyi yeniden göndermez ve ancak ajan o kapatmanın hiçbir parçasının çalışmadığını doğruladıktan sonra motorun durumundan uzlaştırılır, başarısız kapatma nedeniyle gösterilir ve her saat yeniden denenmez, bir veritabanının kapatmaları sıraya konur (her veritabanına bir kilit); yöneticinin oturumları sahibin veritabanı ayarlarına karşı PostgreSQL'in varsayılanlarını sabitler; üç denetimden fazla okunamayan veritabanı Şu anki sorunlar'da listelenir (`postgresql_databases_unreadable`); diğer her biri "Şu anki sorunlar"da (`postgresql_databases_open`) ve PostgreSQL sayfasında, bulunanla ve onaylı tek kapatmayla listelenir; her kapatmanın tam geri alması var (panel ve düz SQL); bir yöneticinin yeniden açtığı veritabanı sayfada o tercih olarak kalır, "Şu anki sorunlar"dan çıkar, bir daha kendiliğinden kapatılmaz; küme başına tek tarama oturumu, sayfa son taramayı okur; MariaDB değişmez; başka makinelerde kayıtlı sunuculara dokunulmaz. (4) alpha.142 laboratuvarının dört bulgusu: alan adı bir sunucu adının ya da yöneticinin tuttuğu bir adın altında olan müşteri, onun içinde yeniden alt alan adı ve takma ad ekleyebilir (panelde `checkHostnameClaim`, devir denetimi ve göç 081; diğer her şey reddedilmeye devam eder; böyle adlar "Şu anki sorunlar"da hâlâ listelenir, sahibe açık bir soru); yöneticiye en yakın sahip söylenir; `RemoveAppUnit` tam o birim için `systemctl reset-failed` çalıştırır, böylece uygulaması hata veren Node.js sitesi tek basışta silinir; tek seferlik kip düzeltmesi korunan her sahip kipini adlandırır ve sayar. Sürüm sırası 142 → 143; şema 080 → 081 (yalnız tetikleyiciler; sürüm kurtarma laboratuvarı 81'i sabitler). Laboratuvar denetimi (PowerDNS'li Debian 13 ana ve BIND'li Ubuntu 24.04 yedekte iki deneme; her biri alpha.142 durumundan panelin kendi sayfasıyla güncellendi; aynı bayinin ayrı hesaplardaki iki müşterisi), ikisinde de ağır hata yok: birinci deneme (21 Kasım 2026 UTC 22:30'dan 22 Kasım yaklaşık 01:40'a, `c012e3eac`'den derlenen yalnız laboratuvara ait alpha.150 etiketi, ilk düzeltme turundan sonraki kod) dört görünüm ve ifade kusuru (bir denetimin kendi kapatması Yeniden oku olmadan gösterilmiyordu, geri almanın açıkça yazdığı varsayılana "CelikPanel dışında değiştirilmiş" deniyordu, başarısız kapatmanın cümlesi "hiçbir şey değiştirilmedi" ile "bilinmiyor"u birlikte ve Türkçe sayfada İngilizce söylüyordu, yanıt penceresi tek adres için çoğul diyordu) ve kalkmayan bir durum (`SenderMacro {auth_authen}` içeren sahip imza dosyası "Şu anki sorunlar"da adlandırılmaya devam ediyordu) buldu; ikinci düzeltme turu bunları düzeltti ve ikinci deneme (22 Kasım 2026 UTC 03:38'den yaklaşık 05:24'e, `1d3d8801a`'den derlenen yalnız laboratuvara ait alpha.151 etiketi, son kod) beşinin de düzeldiğini buldu. Son deneme: iki güncelleme de kendiliğinden (her biri yaklaşık 3 dk), şema 80 → 81 altı tetikleyiciyle, hizmetler ve iki sunucudan DNS yanıt veriyor, yeni hatalı birim yok. Güncellemeden önce (alpha.142'nin kodu, birinci deneme) ikinci müşterinin, birinci müşterinin `From:`u ile yaptığı giriş onun alan adıyla `d=` imzalandı ve doğrulandı, sitesinin 127.0.0.1:25'e postası onun alan adı için imzalandı ve onun adresli yanıtı kabul edilip onun adına imzalandı. Sonra: o giriş yalnız kendi alan adı için imzalandı; girişsiz 25. port geri döngüde ve genel adreste imzasız; yabancı yanıt adresi ilk açılışta çıkarıldı (günlük ve denetim `mail.autoresponder.addresses_removed`), tekil olarak bir kez söylendi, yeniden kaydetmek kimin olduğu söylenmeden reddedildi (TR, EN); olağan posta imzalandı ve doğrulandı; yönlendirilen sahte ileti eklenmiş imza almadı (birinci deneme); bir yanıtın adlandırdığı yönlendirmeyi kaldırmak ve alan adını silmek yanıtı aynı istekte yeniden yazdı, Dovecot durmuşken yanıt kapatıldı ve bu söylendi; sahibin `opendkim.conf`u yanında bekleyen metinle ve tek `mail_signing` satırıyla birebir korundu, sahip `SenderMacro {auth_authen}` ekleyince satır (bekleyen dosyayla birlikte) kendiliğinden kalktı, yeni bir alan adı anahtarını aldığında da dosya sahibinin kaldı (alpha.142'nin kodu o yolda onu değiştirmişti); açık `authorized_submit_users` ve tutulan 8891 portu her biri adlandırıldı; 25. port sahibin süzgecine uydu (birinci deneme). PostgreSQL: izleme tarihleriyle gösterildi (birinci deneme); izleme günü boyunca hiçbir şey kapatılmadı, bu sırada başka bir hesap hâlâ bağlandı; bağlı görülen kayıtsız bir rol izlemeyi bitirdi ve adlandırıldı (birinci deneme); izleme kaydı bir gün geri alınınca (her denemede yazılı tek yazma) sonraki saatlik denetim veritabanını kapattı, başka hesap reddedildi, kendi kullanıcıları girdi, sayfa kapatmayı Yeniden oku olmadan Geri al ile gösterdi, Geri al önceki hakları geri verdi ("CelikPanel dışında değiştirilmiş" denmedi) ve sonraki denetim yeniden kapatmadı; sahip veritabanının satırını tutarken yapılan kapatma yaklaşık 31 sn'de "hiçbir şey değiştirilmedi" (kilit zaman aşımı) diye yanıtlandı, istemci kalmadı, yeniden gönderilmedi; başarısız kapatma nedenini sayfanın dilinde, sunucunun iletisini tırnak içinde söyler; sahibin veritabanı ayarları (salt okunur, rol, lock_timeout 0) engel olmadı; silinen veritabanının kaydı onunla gitti; güncellemeden sonra açılan veritabanı baştan kapalı (birinci deneme). Düzeltmeler: sunucu bölgesi altındaki kendi alan adının içinde bir alt alan adı iki sunucudan yanıt verdi (birinci deneme); diğer müşteri sunucu bölgesi, onun altında bir ad, panel ve posta adları ve bir takma adın altındaki ad için aynı cümleyle reddedildi; yöneticiye en yakın sahip söylendi (birinci deneme, API); uygulaması hata veren Node.js sitesi tek basışta silindi. Sayfanın yolu dışında: posta sunucusunun ve OpenDKIM'in dosyalarında sahip gibi değişiklikler, elle konan yeniden başlatma işareti (birinci deneme), Dovecot ve OpenDKIM'i durdurup başlatma, 8891'de sahte bir dinleyici, ikinci müşterinin sitesine konan bir posta betiği, dışarıdan deneme postası, certbot'un laboratuvar sertifika yetkilisine kaydı, veritabanlarını alpha.141 öncesi duruma getiren veritabanı yöneticisi adımları (varsayılan ACL, sütun hakkı olan bir raporlama rolü, silinen kayıtlı kullanıcı rolü), sahibin veritabanı ayarları ve açık tutulan işlem, saatlik denetimi öne almak için panel yeniden başlatmaları, her denemede laboratuvar panelinin veritabanına bir izleme kaydını bir gün geri alan tek yazma, yöneticinin API ile yerleştirmesi. Denetlenmeyenler: web postası ve veritabanı web araçları (web postası adresi yok, araçlar kurulu değil; alpha.142'den taşındı, açık); bir yanıt alan adını adlandırırken abonelik devri (yalnız istek ve onay; testler); anahtarı olmayan alan adının girişi (her alan adı bir anahtar alır); panel bildiriminin imzası (göndermenin yolu bulunamadı; testler); sahibin ayarlarıyla bir veritabanının yedeklenmesi ve geri yüklenmesi (süre); kapatmanın kaydından hemen sonra istemciyi sonlandırmak (motor testleri); yabancı yanıtla ilk açılışta aracının durmuş olması (ikinci bir yazma gerekirdi); korunan kip günlük satırı (tek seferlik düzeltme zaten çalışmıştı); sağlıklı bir Node.js sitesinin açılıp silinmesi (süre); 17 dışındaki PostgreSQL; SQL_ASCII şablonlar; küme taşıması (bu sürümde değil). Bulunan, alpha.144'e planlananlar (hiçbiri güvenlik ya da veri kaybı değil): müşterinin kendi alan adının içindeki takma ad laboratuvar çiftinde DNS kaydı almadı (önceki sürümler belirlenmedi); kapatma sürerken PostgreSQL sayfasından ayrılan yönetici, kapatma bittiği hâlde yanıtı "kaybolmuş" yapıyor ("gönderildi, henüz doğrulanmadı", yeniden gönderilmez, Geri al olmadan asla kapalı gösterilmez); başarısız kapatmanın penceresi "sunucuda çalışılıyor"u kırmızı işaretle tutuyor ve sayfanın dilinde yalnız genel bir neden veriyor; bir takma ad sertifika reddi Türkçe sayfada İngilizce; İngilizce "Problems now" satırı "1 PostgreSQL databases" diyor; alpha.143'ten eski (alpha.142'nin kodu, birinci deneme, yeniden denenmedi): posta kutusu oluşturulurken sayfadan ayrılmak onu sunucuda panel satırı olmadan bırakabiliyor ve yeniden oluşturmak iç hatayla yanıtlanıyor (çıkış yolu: sunucuda kaldırmak ya da başka ad kullanmak). **Hiçbir P0 maddesi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.143.tr.md). | Yayımlandı |
| 67 | `v0.1.0-alpha.144` sürüm incelemesi. **Yayımlandı, 22 Kasım 2026 (sürüm commit'i `99e65fc3d`; ön sürüm 22:55:55Z; portal yaklaşık 22:59Z, dış denetim 27/27).** Küçük bir sürüm (sahip, 22 Kasım 2026: sunucularına riskli hiçbir değişiklik gönderilmez; kum havuzu dilimleri R1, R2a ve R2b, PR #348, #349 ve #353, onun onayını bekler ve bu sürümde yoktur), yayımlanmış alpha.143 üzerinde bir şerit: `fix/a144-lab-corrections` (PR #355, sürüm PR'ı), bağımsız salt-okur bir incelemeden sonra düzeltildi. (1) Güvenlik: web postasının kendi adresi (`celikpanel-webmail-origin-<host>.conf`, kökü Roundcube'un `public_html`'i, alpha.110'dan beri) bir eklentinin klasöründeki PHP olmayan her dosyayı veriyordu (bir eklentinin `config.inc.php.bak`'ı, doldurulmuş bir `config.inc.php.dist`, `.sql`, `.log`, `.ini`, `.yml`, `composer.json`) ve her eklentinin PHP dosyasını doğrudan çalıştırıyordu; Roundcube'un `program/include` ve `program/localization` klasörlerine ulaşılamıyordu. Artık PHP yalnız `= /index.php` için çalışır; `/plugins/`, `/skins/` ve `/program/` altında yalnız Roundcube sayfalarının yüklediği durağan türler (ve `/skins/` altındaki `.html`) verilir; nokta dosyaları ve yedek, döküm, günlük ve ayar adları her yerde reddedilir; geri kalan her şey 404 yanıtı verir. Aracı, CelikPanel'in önceki biçimini ilk açılışında, RPC hizmetinden önce bir kez yeniden yazar (yaz → `nginx -t` → yeniden yükle, başarısızlıkta önceki dosya bayt bayt geri konur); sahibin düzenlediği dosya korunur, yanına `<dosya>.celikpanel-pending` konur; korunan bir dosya ya da geri alınan bir yeniden yazma (nginx denetiminin adlandırdığı dosyayla) kendiliğinden kalkan bir "Şu anki sorunlar" satırıdır (`webmail_address_kept`, `webmail_address_refused`, `Agent.WebmailAddressFormsV1` ile okunur). Unix soketli web postası sunucusuna ağdan ulaşılamaz ve değişmedi. (2) alpha.143 laboratuvarının altı bulgusu: posta kutusu oluşturma, otomatik yanıt kaydı ve yöneticinin PostgreSQL kapatma, geri alma ve Yeniden oku işlemleri istek kimliği korumasının işlem adımı yollarıdır (D-029; ayrılmış, kendi sınırına dek, kimlik başına bir kez; saklanan özet parolayı dışarıda bırakır), böylece sayfadan ayrılmak artık satırı olmayan bir posta kutusu ya da kaybolmuş diye kaydedilen bir kapatma bırakmaz; aracının "zaten var" yanıtı `MAIL_ACCOUNT_ON_SERVER_ONLY`'dir (409): müşteriye yöneticiye sorması söylenir, yönetici yalnız CelikPanel'in kendi biçimindeki ve içinde posta olmayan bir kutuyu alabilir (`POST …/mail/accounts/adopt`, yalnız yönetici; derlemeye bağlı ve salt-okur `Agent.MailboxOnServerV1` iki satırı posta kilidi altında okur ve klasördeki iletileri sayar), posta kilidi altında var olan bir satıra yeniden bakılır, parolası her zaman parola adımıyla değiştirilir (`MAIL_ACCOUNT_ADOPT_REFUSED`: `gone`, `incomplete`, `elsewhere`, `mail_found`, `folder_unknown`; denetim kaydı `mail.account.adopt`); başarısız kapatmanın penceresi "Yapılmadı — hiçbir şey değiştirilmedi" adımında biter ve nedeni, tırnak içindeki iletiden önce nedenin türünü söyler (`in_use`, `timeout`, `connection`, `rights`, `missing`, `refused`; sunucunun İngilizce iletisinden eşlenir); takma ad ve sertifika retleri EN/TR metinlerle kodlandı, durum kodları değişmedi (`ALIAS_INVALID`, `ALIAS_CONFLICT`, `ALIAS_NOT_FOUND`, `ALIAS_CERTIFICATE_REISSUE_FAILED`, `ALIAS_CERTIFICATE_NOT_COVERING`, `HSTS_REMOVAL_BLOCKED`, `SSL_NO_ACTIVE_CERTIFICATE`); tek veritabanı "Şu anki sorunlar"da ve uyarı postasında tekil söylenir. (3) Trafik günlükleri: root aracısı `/var/log/celikpanel` klasörünü `UMask=0027` altında 0700 ya da 0750 oluşturuyordu; bu yüzden nginx'in çalışan süreçleri (`www-data`, `celikpanel` grubunun dışında) her gece döndürmesinden sonra günlüklerini yeniden açamıyor (çalışan süreç ve günlük başına bir `[emerg] … Permission denied`) ve bir sonraki yeniden yüklemeye dek döndürülen `.log.1`'e yazmayı sürdürüyordu: trafik eksik sayılıyordu. Aracının açılışındaki bir kezlik düzeltme (makbuz `log-root-modes-v2.done`) klasörü 0711 (0700'den) ya da 0751 (0750'den), `traffic` klasörünü sahibi root ve grubu web sunucusunun grubu olan 0710 (0755'ten) yapar; böylece yalnız web sunucusunun çalışan süreçleri geçer ve hiçbir sitenin hesabı başka bir sitenin trafik günlüğünü açamaz (web sunucusunun ortak hesabıyla hâlâ çalışan programlar — henüz kendi hesabına taşınmamış Node.js siteleri, açıksa dağıtımın varsayılan PHP havuzu — onları okuyabilir: zaman ve bayt sayıları, adres yok; her sitenin sunulan dosyalarını zaten okurlar); diğerlerinin okuyabildiği trafik günlükleri 0640 olur, bir sitenin ilk günlüğü web sunucusu açmadan önce 0640 oluşturulur ve döndürme dosyası (yönetilen metin, sahibin değiştirdiği korunur) her yeni günlüğü web sunucusunun hesabı için 0640 oluşturur; web sunucusunun hesabına yalnız klasörü ya da ilk günlüğü oluştururken bakılır ve bakılamazsa sitenin trafik ayarı olduğu gibi kalır; sertifika aracının klasörü 0700 kalır; başka her kip (sahibi ve grubuyla), grubu ne web sunucusunun ne root'un ne de celikpanel'in olan 0710 kipli bir `traffic` klasörü, bir bağlantı ya da başka bir sahip korunur ve günlükte adlandırılır; yeni kurulumlar günlük klasörünü 0711, trafik klasörünü o grupla 0710 yapar. Yeniden yükleme yapılmaz: güncellemeden sonraki ilk geceden itibaren çalışan süreçler yol üzerinden yeniden açar. (4) Yeni, küçük: bu sunucunun aynı hesap için tuttuğu bir bölgenin (sahibin aboneliklerinin en uzun üst düzey alan adı, DNS yerel) içindeki takma ad o bölgede sitenin A/AAAA kayıtlarını alır, bölgeyle yayımlanır (ikincil sunucuya bölgenin aktarımıyla), sertifika yeniden verilirken verilmeden önce, takma ad eklenmezse geri çekilir; yalnız CelikPanel'in eklediği not edilir (`panel_settings` `alias_dns_v1:<takma ad>`, aynı işlemde) ve kaldırılır, alan adı silindiğinde de, kendi DNS kipi ne olursa olsun, abonelik devrinden sonra da, bölge şu an takma adın alan adının şu anki hesabına aitken (başka hesabın bölgesinde hiçbir şey kaldırılmaz, not temizlenir ve Panel'in günlüğü kaydı adlandırır); DNS kipi okunamayan bekleyen bölge işaretini sonraki tura saklar; CelikPanel'in eklemediği herhangi bir adres kaydı olan ad `kept` yanıtını verir ve hiçbir şey yazılmaz; bitmeyen bir yayın bölgeyi bekliyor diye işaretler, saatlik tur onu yayımlar, takma ad satırı bunu söyler ve alan adı silmesi asla bunda durmaz. Önceki hiçbir sürüm takma ad için DNS yayımlamadı; kendi başına bölge olan takma ad almaz (sahibin kararı); önceden oluşturulan takma adlar kaydını yeniden eklenince alır. Sürüm sırası 143 → 144; şema 081'de kalır (göç yok). Laboratuvar denemesi (bir deneme, 22 Kasım 2026 UTC 19:02'den yaklaşık 20:30'a, PowerDNS'li Debian 13 ana ve BIND'li Ubuntu 24.04 yedek; ikisi de alpha.143 durumundan panelin kendi sayfasıyla `6ed1f94a0`'a, yalnız laboratuvara ait alpha.152 etiketiyle güncellendi; web postası adresli ilk deneme, adres güncellemeden önce sayfadan verildi): ağır hata yok. İki güncelleme de kendiliğinden (her biri yaklaşık 1,5 dk), şema adımı yok, yeni hatalı birim yok, her birinde bir panel ve bir aracı; ana sunucuda nginx bir kez yeniden yüklendi ve bir site ile web postası boyunca her saniye yanıt verdi; yedek sunucu yeniden yüklenmedi. Güncellemeden önce (alpha.143'ün kodu) adres, konan `plugins/archive/config.inc.php.bak` ve metin dosyasını içerikleriyle ve `composer.json`'ı verdi, `plugins/archive/archive.php`'yi PHP-FPM'e verdi; sonra günlük "rewritten in the current form" dedi, bunlar, `config.inc.php.dist`, `composer.json`, `.sql`, `.log` ve `.md` 404, `.htaccess`, `.env` ve `.git/config` 403 yanıtı verir; `app.min.js`, stil dosyaları, resimler, `blank.tiff`, bir temanın sayfası ve `index.php` 200 verir; web postası tarayıcıda müşteri olarak baştan sona kullanıldı (oturum açma, listeleme, iki eki de indirilen PDF ve metin ekli bir ileti, düzenleyici, kaydedilip geri okunan bir ayar, arşiv eklentisinin ayarları, kişiler): 0 yanıt ≥ 400, 0 başarısız istek, 0 konsol hatası; sahibin düzenlediği adres dosyası yanında `.celikpanel-pending` ile birebir korundu ve tek `webmail_address_kept` satırı (TR, EN), sahip metni dosyanın yerine alıp nginx'i yeniden yükleyince kendiliğinden kalktı; başka bir `conf.d` dosyası bozukken önceki dosya birebir geri kondu, siteler ve web postası yanıt vermeyi sürdürdü ve `webmail_address_refused` satırı o dosyayı adlandırdı. Posta: sayfadan hemen ayrılırken oluşturulan posta kutusu ve kaydedilen otomatik yanıtın satırları var (kutu oturum açar); `MAIL_ACCOUNT_ON_SERVER_ONLY` müşteriye açıkça söylendi (TR, EN); yöneticinin alması yeni bir parola koydu (yenisi oturum açar, eskisi reddedilir); içinde ileti olan kutu reddedildi (`mail_found`), parolası değiştirilmedi ve iletisi korundu; başka bir hesabın alan adı üzerinden alma 404, başka bir alan adının adresi 400 yanıtı verir. Takma adlar: ilk bakışta iki sunucudan yanıt, kaldırınca ikisinde NXDOMAIN; müşterinin kendi A kaydı olan ad korundu (hiçbir şey eklenmedi, not yok) ve söylendi; geçersiz ve yinelenen adlar Türkçe reddedildi; yedek sunucuya ulaşılamazken takma ad bekliyor diye işaretlendi ve sunucu döndükten yaklaşık 15 sn sonra yayımlandı. PostgreSQL: sayfası bırakılan kapatma gerçek sonucunu gösterdi; sahibin kilidine takılan ve sayfası aracı yanıt vermeden bırakılan kapatma "kapatılamadı … hiçbir şey değişmedi" sonucunu nedenin türü ve sunucunun iletisiyle gösterdi, yeniden gönderilmedi; sayfadan Geri al hakları geri verdi; başarısız kapatma (kayıtlı bir rol silinmişken) "Yapılmadı — hiçbir şey değiştirilmedi" adımında bitti, tür `missing`, sunucu iletisi tırnak içinde (TR, EN). Trafik günlükleri: `/var/log/celikpanel` 0750 → 0751, `traffic` 0755 → 0710 root:www-data, certbot 0700 korundu, günlükte tek blok, makbuz `log-root-modes-v2.done`, döndürme dosyası bir kez `create 0640 www-data www-data` olarak yeniden yazıldı; yedek sunucuda grubunu laboratuvarın elle koyduğu 0710 kipli `traffic` klasörü korundu ve adlandırıldı; yeni bir sitenin ilk günlüğü 0640 www-data; başka bir sitenin hesabı, zorla yapılan bir döndürmeden önce ve sonra günlüğü okuyamadı ve klasörü listeleyemedi; sonra yeni `[emerg]` satırı yok ve yeni istekler yeni dosyada. Laboratuvarın sayfanın yolundan ayrıldığı yerler: web postası ağacına konan dosyalar, adres dosyasının ve başka bir nginx dosyasının sahip biçiminde düzenlenmesi ve aracının yeniden başlatılması, panel durmuşken iki posta kutusunun panel satırlarını silen tek yazma (alpha.143'ün kodunda sayfadan ayrılan iki deneme açığı yeniden üretmemişti), veritabanı yöneticisinin adımı (eski durum hakları, silinen kayıtlı rol) ve sahibin kilidi, elle konan klasör grubu, zorla döndürme, ulaşılamaz yapılan yedek sunucu, sunucuda teslim edilen deneme iletileri, API'den gönderilen hesaplar arası iki alma reddi. Denetlenmeyenler: tekil "Şu anki sorunlar" satırı (izlenen veritabanları açık sayılmaz; yalnız test), sayfası bırakılan Geri al ve Yeniden oku, döndürmeden sonraki trafik rakamı, yedek sunucuya ulaşılamazken silinen alan adı, abonelik devrinden sonra takma ad kaldırma (istek ve onay akışı), sertifikalı takma ad ve Türkçe sertifika ve HSTS retleri, Günlükler sayfası, yedek sunucuda web postası, veritabanı web araçları, 17 dışındaki ya da İngilizce olmayan iletili PostgreSQL, SQL_ASCII şablonlar. Bulunanlar (hiçbiri güvenlik ya da veri kaybı değil), alpha.145'e planlandı: web postası gönderemiyor (Roundcube'un `smtp_host` değeri `tls://` olmadan `localhost:587`, gönderim hizmeti ise AUTH'u yalnız STARTTLS'den sonra sunuyor; aynı metin alpha.143'te de var; hangi sürümden beri olduğu belirlenmedi); bir takma ad satırı kayıt yayımlandıktan sonra saatlik tura dek (yaklaşık 29 dk) "yayımlanmayı bekliyor" dedi, bu arada bölgenin bildirimi değişikliği yeniden yapmayı söylüyordu; başarısız kapatmanın penceresi "Tamamlanmadı"nın üstünde sürmekte olan başlığını tutuyor. Açık: PostgreSQL başarısızlık türleri İngilizce ileti metninden eşlenir (SQLSTATE sonra); tarayıcının isteğini hâlâ bir aracı değişikliğine geçiren diğer işleyiciler (PR #355'te listeli, "6c"); güncellemeden sonraki ilk gece hâlâ eski dosya tanıtıcılarıyla geçer; Unix soketli web postası sunucusu önceki konumlarını korur. **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.144.tr.md). | Yayımlandı |
| 68 | `v0.1.0-alpha.145` sürüm incelemesi. **Yayımlandı, 23 Kasım 2026 (sürüm commit'i `2584a566e`; ön sürüm 08:56:20Z; portal yaklaşık 09:00Z, dış denetim 27/27).** Küçük bir sürüm (sahip, 23 Kasım 2026: "üründe bilinen güvenlik açığı olmamalı", "ilk beta bir an önce"; müşteri ayırma dilimleri R1, R2a, R2b, PR #348, #349 ve #353, ilk betadan önce zorunludur ve kendi sürümleri olarak birer birer çıkar; bu sürümde yoktur), yayımlanmış alpha.144 üzerinde bir şerit: `fix/a145-webmail-send` (PR #357, sürüm PR'ı), iki bağımsız salt-okur incelemeden sonra düzeltildi (ikincisi yeni yerel kapı dosyasını gerçek bir nginx üzerinde çalıştırdı). (1) Güvenlik: web postasının yerel kapısı (`/run/celikpanel-webmail.sock`; nginx onu `/run` altında 0666 açar, bu yüzden sunucudaki her hesap bağlanabiliyordu; ağ değil) alpha.13'ten beri (alpha.1–12'de 127.0.0.1'de) Roundcube'un `public_html` altındaki her dosyayı (bağlı `plugins`/`skins` ve `program/`: eklenti ayarlarının artık kopyaları, nokta dosyaları, `composer.json`, SQL dosyaları) veriyor ve oradaki her `.php` dosyasını çalıştırıyordu; artık kapalı bir liste: `= /webmail/`, `= /webmail/index.php` (tek PHP), `/webmail/skins/` altındaki stil dosyaları, CelikPanel'in PHP denetimi; gerisi 404. Çağıranlar (Panel'in hazırlık denetimi, Agent'ın PHP aracı kanıtı: denetim, sayfa ve stil dosyası) yalnız bunlara ihtiyaç duyar. Agent'ın ilk açılışında `applyWebmailNginxMutation` ile düzeltilir (`nginx -t`, tek yeniden yükleme, hata olursa önceki dosya geri konur, açılış sürer); sahibin değiştirdiği dosya yanında `.celikpanel-pending` ve Şu anki sorunlar'da tek satırla korunur (adressiz adres türleri). (2) Web postası gönderebilir: Roundcube 1.6 STARTTLS'i yalnız `tls://` adı için başlatır (`rcube_smtp.php` 97–99, 163–171, 196); panel `localhost:587` yazıyordu ve gönderim hizmeti şifreleme istiyor (alpha.1'den beri: hiç çalışmadı). Artık `tls://127.0.0.1:587`, yalnız 127.0.0.1 anahtarlı `smtp_conn_options` ile (orada zincir ve ad denetlenmez; başka her ad tam denetimi korur). Önceki metin ilk açılışta yeniden yazılır (kip, sahip, `des_key` korunur); sahibin değiştirdiği yapılandırma `config.inc.php.celikpanel-pending` ve Şu anki sorunlar'da tek satır `webmail_cannot_send` ile korunur (iki satır aynen; CelikPanel'in yeniden yazamadığı kendi metni: neden ve yeniden başlatma, asla elle düzenleme); web postası gönderemezken Webmail profili tamam sayılmaz. (3) Takma adın beklemesi bölgesinin bekletilen ya da bekleyen yayını tamamlanınca biter; bölgenin uyarısı kayıtların kendiliğinden yayımlanacağını söyler; PostgreSQL kapatma penceresinin başlığı sonucu söyler. Şema değişikliği yok (81'de kalır); yalnız ekleme alanlar. Laboratuvar denetimi: tek deneme, 23 Kasım 2026, ağır hata yok (alpha.145 bölümüne bakın). Açık: web postası gönderemezken Webmail kartı Onar'ı yine sunar; "gönderemiyor" okuması sahibin kendi sertifika seçeneklerini ve `/* */` yorumlarını atlar; sokete ileten sahibin kendi bloğu yalnız oturum açma sayfasını ve stil dosyalarını alır; alpha.144'e dönüşte iki yeni metin sahibin değiştirdiği sayılır. **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.145.tr.md). | Yayımlandı |
| 69 | `v0.1.0-alpha.146` sürüm incelemesi. **Yayımlandı, 23 Kasım 2026 (sürüm commit'i `8917ed407`; ön sürüm 13:27:13Z; portal yaklaşık 13:31Z, dış denetim 27/27).** Kendi küçük sürümü olarak yeni herkese açık site (sahip, 23 Kasım 2026: teknik bilgi sayfası tasarımı onaylandı, "yayınla"; düzeltilen sorunların düzeltildi göründüğü bir hata bildirimi bölümü; sürümlere göre değişiklikler), yayımlanmış alpha.145 üzerinde tek yol: `site/datasheet` (PR #359, sürüm PR'ı), sitedeki her ifadenin bağımsız doğruluk incelemesinden sonra. Sitenin üreticisi (`site/`, Go, PHP yok) sayfaları `download-portal/` içine yazar: ana sayfa (gerçek bir ekranın yanında özellik listesi), kurulum, sistemler, lisans, sürümler, alpha.141'den itibaren sürümlere göre değişiklikler (`site/changelog/<sürüm>.json`) ve bilinen sorunlar (`site/problems.json`, CP-2026-1'den 17'ye kadar vakalar, kendi sözlerimizle, durumları ve onları düzelten sürüm, sorun bildirme yolu); her sayı, testlerin denetlediği alıntılanmış bir ifadeyle bir depo satırına dayanır. Panelin ve ajanın kodunda hiçbir şey değişmez; site dışında yalnız portalın hazırlanması, yayımlanması ve dışarıdan denetimi (`deploy/build-download-portal.sh`, `promote-download-portal.py`, `verify-download-portal-public.py`), bunların sözleşme testleri ve sürüm sabitlemeleri farklıdır. Şema değişikliği yok (81 olarak kalır). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.146.tr.md). | Yayımlandı |
| 70 | `v0.1.0-alpha.147` sürüm incelemesi. **Yayımlandı, 24 Kasım 2026 (sürüm commit'i `eef8fe894`; ön sürüm 04:31:04Z; portal yaklaşık 04:35Z, dış denetim 27/27).** Sürüm PR'ına iki başka parça birleştirilmiş müşteri ayırma R1 (PR #348, dal `security/s4-r1-side-doors`): PR #358, site dilimleri için ileriye uyumluluk, ve PR #366, takılan işlem düzeltmesi; yayımlanmış alpha.146 üzerinde. R1: veritabanı araçları ve web postası kendi sistem hesaplarında ve PHP-FPM havuzlarında (web postasının ağacı tek bir erişim listesi girdisiyle her site hesabına kapalı), `at` site hesaplarına kapalı, panel dışında eklenen crontab satırları görünür ve tutulana kadar değiştirilemez, dağıtımın kullanılmayan `www` havuzu sahibin geri alması gözetilerek kapalı; dört bağımsız incelemeden ve dört düzeltme turundan sonra. PR #366: çalışan panel yarıda kalan bir işlemin kaydını kendisi sonuçlandırır; yenileme kuralı son yanıtlanan yenilemeden sayar ve tek başına değişikliklere de uygulanır. PR #358: site başına sınırlar sürümünden geri dönülecek sürüm. Şema değişikliği yok (81 olarak kalır). Laboratuvar denemesi 24 Kasım 2026'da bitti, ağır hata yok (neyin denetlendiği ve denetlenmediği: sürüm notları). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.147.tr.md). | Yayımlandı |
| 71 | `v0.1.0-alpha.148` sürüm incelemesi. **Yayımlandı, 25 Kasım 2026 (sürüm commit'i `0c07d0281`; ön sürüm 21:34:14Z; portal yaklaşık 21:38Z, dış denetim 27/27).** Yayımlanmış alpha.147 üzerinde müşteri ayırma R2a (PR #349, dal `security/s4-r2a-site-slice`): bir sitenin programları (yüklenen programlar, Python uygulamaları, Node.js uygulaması, hizmet uygulamaları ve adımları; PHP-FPM havuzu ve zamanlanmış görevleri değil), sitenin kendi systemd dilimi `celiksite_<kimlik>.slice` içinde, hepsi için birlikte bellek, işlem ve işlemci sınırlarıyla çalışır (plan anahtarları `site.*`, ilk açılışta sabitlenen ve sunucunun belleğine bağlı bir bellek varsayılanı, sunucunun varsayılanıyla sınırlı bayi); çalışan programlar yöneticinin taşımasıyla girer (her biri bir kez yeniden başlar; yarıda kalan bir taşımayı bitiren ya da geri koyan bir günlükle); kullanımın altına düşürülen bir sınır ancak durduracağı sitelerin listesiyle kaydedilir; kart "yürürlükte" sözünü yalnız çekirdeğin kendi değerlerinden söyler; veritabanı kullanıcıları için isteğe bağlı süre ve geçici dosya sınırları (`db.*`); bunlar bu sürümde bir sitenin sınır konduğunda var olan MariaDB kullanıcılarına ulaşır, sitelerin PostgreSQL kullanıcılarına ulaşmaz; posta engeli yardımcısının yer sırası main'in alpha.147'den beri taşıdığı sıradır. Üç bağımsız incelemeden ve üç düzeltme turundan sonra. Bir sitenin sınırlarının içinde olmayanlar: PHP'si (R3), zamanlanmış görevleri ve açık kalan kullanıcı yöneticileri (R2b). Sürüm PR'ına birleştirilen ikinci bölüm: güvenlik şeridi A1, giriş çerezleri (PR #368, dal `security/signin-cookies`, iki bağımsız incelemeden ve iki düzeltme turundan sonra): HTTPS üzerinden `__Host-` adlı giriş çerezleri, böylece aynı alan adı altında başka bir ana makine adındaki bir web sitesi onları artık koyamaz, gölgeleyemez ya da değiştiremez; iki kez gönderilen bir çerez adı reddedilir (başka bir web sitesinin bütün alan adı için koyduğu çerez tarayıcıda kalır, panel onu yok sayar); oturumu açık bir tarayıcıdan başka bir siteden gelen `/api/` isteği reddedilir (fetch metadata); "Farklı giriş yap"tan sonra "Çıkış yap" ya da "Farklı giriş yap" oturumunun başka bir yolla sona ermesi tarayıcıda operatör girişi bırakmaz; `/dbtool/` aracısı panelin çerezlerini ya da `Authorization` başlığını iletmez ve hiçbir aracın onları koymasına ya da silmesine izin vermez; yöneticinin güncellemeden önceki oturumu 24 saat içinde güncelleme sayfasının kendi `/api/` istekleriyle bir kez taşınır, öteki herkes bir kez yeniden giriş yapar. Şema değişikliği yok (81 olarak kalır; tek bir `panel_settings` satırı). Laboratuvar denemesi 25 Kasım 2026'da bitti (etiket 156, baş `83d6e043c`, Debian 13 ve Ubuntu 24.04): iki güncelleme de yönetici oturumu açıkken kendiliğinden bitti ve bir müşterinin hiçbir şeyi yeniden başlatılmadı; sınırlar bir müşterinin kendi programına karşı, panel durdurulmuşken ve yeniden başlatmadan sonra da tuttu; taşıma, sahibin elle komutları ve giriş çerezi düzeltmeleri çalıştı; notlar yalnız laboratuvarın doğruladığını ya da kodun kesinleştirdiğini söyler (denenmeyenler ve bilinen sınırlar: sürüm notları). Sonraki işler: veritabanı sınırlarının sitelerin PostgreSQL kullanıcılarına ve bir planın sınırı konduktan sonra oluşturulan kullanıcılara ulaşması; geri konduktan sonra çalışmayan bir programı taşımanın doğru söylemesi; kartın nedenlerinin sayfanın dilinde olması; güncelleme sırasında açık olan sayfalar için giriş nedeni. **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.148.tr.md). | Yayımlandı |
| 72 | `v0.1.0-alpha.149` sürüm incelemesi. **Yayımlandı, 26 Kasım 2026 (sürüm commit'i `c04064161`; ön sürüm 14:21:27Z; portal yaklaşık 14:26Z, dış denetim 27/27).** Yayımlanmış alpha.148 üzerinde bir düzeltme turu (yeni özellik yok); `release/v0.1.0-alpha.149` sürüm PR'ında birleştirme commit'leriyle katılan üç şerit: PR #372 (`fix/a149-agent-wait`), PR #371 (`fix/a149-limits`) ve PR #370 (`fix/a149-db-limits`), her biri bağımsız incelemelerden ve düzeltme turlarından sonra. (1) Güvenlik, daha eski bir bulgu: hiçbir ajan çağrısı, panelin adını verdiği bir veritabanı hesabını değiştirmez, bir veritabanının sahibini de nesnelerin sahibi ve alıcısı olarak kullanmaz, ajan onu sıradan bir hesap bulmadıkça (PostgreSQL'de süper kullanıcı, CREATEROLE, CREATEDB, REPLICATION, BYPASSRLS yok, `pg_*` ya da yetkili üyelik yok; MariaDB'de genel yetki, rol, PROXY ya da `mysql` üzerinde yetki yok); önce ve yazmanın işleminde ya da bileşik ifadesinde yeniden okunur; yetkisiz olduğu sürece `celikpanel_admin` tek sahip istisnası; sistem veritabanları hiçbir zaman silinmez, boşaltılmaz, içine yüklenmez, verilmez, açılmaz ya da kapatılmaz; bir MariaDB veritabanı başka bir ana makinedeki aynı adlı bir hesabın yanında hiçbir zaman yapılmaz; retler kod olarak (`DATABASE_ACCOUNT_REFUSED`), TR ve EN sözlerle; MariaDB'nin yerindeki yerel bir MySQL `unsupported_engine` yanıtını alır; `celikpanel_admin`'in sahibi olduğu bir veritabanında nesneleri olan eklenmiş bir PostgreSQL kullanıcısı kaldırılmaz (`owns_objects`, panelin hesabına REASSIGN yok). PostgreSQL 16+'da gerçek bir sınır, MariaDB'de ve PostgreSQL 15 ya da öncesinde yanlışlıklara karşı bir koruma. (2) Planın veritabanı sınırları veritabanı kullanıcısı oluşturan her yola ve `SetPostgreSQLRoleLimitsV1` ile (PostgreSQL süper kullanıcısı olarak, yalnız kayıtlı, üyeliği olmayan sıradan site rollerine, dört sınırlı ayar) sitelerin PostgreSQL kullanıcılarına ulaşır; sahibin değerleri panelin kaydıyla korunur (PostgreSQL bağlantı sınırı dahil; önceki sürümlerin yazdığı bir sınır bir sonraki değişikliği izler); sonuçlar Şu anki sorunlar'da nedenine göre (tür 47, `db_limits_unapplied_v1`), Yeniden uygula ve saatlik sınırlı bir çalışmayla. (3) alpha.148 laboratuvarından sonra site başına sınırlar: doğrulanan geri koyma; ajanın açılışı sınırlı (en çok dört systemd çağrısı, 15 s) ve hiçbir programı beklemez; tutulan kayıtların dilim kilidi altında yalnız okuyarak çözülmesi; her basışa tek süre sınırı; durmuş bir programın diliminin içinde başlatılması; Ubuntu 24.04 tepesi; nedenine göre uygulanmamış satırı; taşıma sırasında güncelleme ve güncelleme sırasında taşıma yok. (4) Güncellemenin ve kurtarmasının beş ajan açılış beklemesi yaklaşık bir dakika. Sürüm sırası 148 → 149; şema 81 olarak kalır (göç yok). Laboratuvar denemesi 26 Kasım 2026'da bitti (etiketler 158 ile 160 arası, baş `578b98e6f`, Debian 13 ve Ubuntu 24.04): iki güncelleme de, ajan başlangıçta 20 sn bekletildiğinde de, yönetici oturumu açıkken kendiliğinden bitti ve bir müşterinin hiçbir şeyi yeniden başlamadı; başarısız bir güncelleme ikisinde de kendiliğinden alpha.148'e döndü; 70 sn bekletilen bir ajan güvenle durduruldu ve sahibin kurtarma komutu güncellemeyi bitirdi; MariaDB 11.8/10.11 ve PostgreSQL 16/17'deki retler, sahibin değerleri korunarak PostgreSQL kullanıcılarına ulaşan sınırlar, nesne sahibi eklenmiş bir kullanıcının reddedilen kaldırılması, durmuş bir programın diliminin içinde başlaması ve taşımanın doğru yanıtı çalıştı (denenmeyenler ve bilinen sınırlar, aralarında güvenlik duvarı kuralları ilk kaydedildiğinden beri yeniden başlatılmamış bir sunucuda güncelleme sırasında sunucunun yeniden başlatılması: sürüm notları). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.149.tr.md). | Yayımlandı |
| 73 | `v0.1.0-alpha.150` sürüm incelemesi. **Yayımlandı, 28 Kasım 2026 (sürüm commit'i `147d8971f`; ön sürüm 22:00:02Z; portal yaklaşık 22:04Z, dış denetim 27/27).** Yayımlanmış alpha.149 üzerinde düzeltmeler içeren bir güvenlik sürümü; sürüm PR'ı #376'da (`release/v0.1.0-alpha.150`) birleşti: PR #374 (`fix/a150-reboot-finalize`) ve PR #353 (`security/s4-r2b-tasks`) birleştirme commit'leriyle, ardından birleşmiş dal üzerinde kendiliğinden taşıma (D-048); her biri bağımsız incelemelerden ve düzeltme turlarından sonra. (1) Güvenlik, müşteri ayırma R2b: bir sitenin zamanlanmış görevleri sitenin diliminde SMTP engelinin altında yerel `celikcron-<id>-<n>` zamanlayıcıları olarak, tek taşıma kaydı (sürüm 3) altında günlüklü geri koyma ve geri almayla taşınır; `/etc/cron.allow`, polkit "lingering" kuralı ve `user@<uid>.service` maskeleri bir site hesabının kendi crontab'ını, "lingering"ini ve SFTP hizmet yöneticisini kapatır; sahibin kendi dosyaları korunur (D-022). (2) Güncellemeden sonra her site kendiliğinden sınırlarının içinde (sahip, 27 Kasım 2026, D-048): panelin bir işçisi, önce görevler sonra programlar, tek tek, her sürümde site başına bir kez; kapısı bir sürüm işlemi işareti varken ajanın reddidir; taşınamayan bir site Tekrar dene ile tek bir Şu anki sorunlar satırıdır; düğmeler kaldırıldı. (3) Güncelleme, bekleyen tamamlanması ve bekleyen dönüşü sunucunun yeniden başlatılmasından sonra biter (`service-states.boot-id`; gerçek bir açılışın güvenlik duvarı geri yüklemesi kabul edilir, başka hiçbir şey). (4) Güncelleme sayfası, bir reddin başlığı, bir veritabanı silmenin yanıtı ve taşımanın sözcüğü için düzeltmeler. Sürüm sırası 149 → 150; şema 81 kalır (geçiş yok). Laboratuvar denemesi 28 Kasım 2026'da bitti (etiketler 161 ile 174 arası, sonuncusu baş `262bae383`, Debian 13 ve Ubuntu 24.04, ikisi de programları ve zamanlanmış görevleri sınırlarının dışında çalışan sitelerle alpha.149'dan başladı): güncellemeler yaklaşık bir ile bir buçuk dakika sürdü ve hiçbir sitenin programını yeniden başlatmadı; taşımalar güncellenen panel açıldıktan yaklaşık beş dakika sonra, tek tek ve yaklaşık 20 sn arayla başladı, çalışan her program bir kez yeniden başlatıldı ve birkaç saniye içinde geri geldi, ikinci bir güncelleme hiçbir şeyi taşımadı; bir taşıma sırasında basılan güncelleme nedenini bir saniye içinde gösterdi; zamanlanmış görevler güncellemeler boyunca, ajan bir saatten uzun süre durmuşken ve panel ile ajanı durmuşken her dakika çalıştı, hiçbiri kaçmadı ve hiçbiri iki kez çalışmadı; başarısız bir güncelleme basıştan yaklaşık 80 ile 90 sn sonra, öldürülen bir güncelleyici öldürülmesinden yaklaşık yarım dakika sonra kendiliğinden geri döndü (denenmeyenler ve bilinen sınırlar: sürüm notları). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.150.tr.md). | Yayımlandı |
| 74 | `v0.1.0-alpha.151` sürüm incelemesi. **Yayımlandı, 29 Kasım 2026 (sürüm commit'i `361442b77`; ön sürüm 09:37:01Z; portal yaklaşık 09:41Z, dış denetim 27/27).** Yayımlanmış alpha.150 üzerinde bir kesinti ve güvenlik düzeltmesi, güncelleme sayfasında iki düzeltmeyle; `release/v0.1.0-alpha.151` dalından açılan sürüm PR'ı #379'da PR #378 (`fix/a151-boot-cycle`) bağımsız incelemesinden ve düzeltme turundan sonra birleştirme commit'iyle katıldı. (1) Uzak veritabanı süzgecinin koruma zamanlayıcısı (alpha.129 ile alpha.150 arası) varsayılan bağımlılıklarını koruyordu ve systemd-networkd üzerinde cloud-init kullanan bulut görüntülerinde açılışta bir sıralama döngüsü kuruyordu (alpha.150 laboratuvarı): sunucu "açılıyor" durumunda kalıyor ya da süzgecin kendi başlatması atlanıyordu (portlar 30 saniyeye kadar süzgeçsiz); zamanlayıcıda artık `DefaultDependencies=no` var, ajan CelikPanel'in önceki metnini güncelleme artık geri dönemeyecek duruma gelince kendiliğinden değiştirir (tek dosya, tek `daemon-reload`, hiçbir şey yeniden başlatılmaz), yapamadıkça yeniden dener ve yöneticiye söyler; sahibin değiştirdiği ya da maskelediği bir zamanlayıcı korunur (D-022), ne ekleneceğini söyleyen tek bir satırla. (2) Yarı açılmış bir sunucuda güncelleme denetimi ve başlatması, atlanan birim ve komutla `PANEL_UPDATE_HOST_STARTING` yanıtını verir. (3) Güncelleme sayfası geri döndürülen bir güncellemede durur (laboratuvar D13); geri döndürülen bir istek artık başarılı olarak yeniden yazılmaz (laboratuvar D14). Sürüm sırası 150 → 151; şema 81 kalır (geçiş yok). Zaten yarı açılmış bir sunucuda sahibin çıkış yolunu laboratuvar Debian 13'te doğruladı (Ubuntu 24.04'te hiçbir yeniden başlatma "açılıyor" durumunda kalmadı). Açık: yarı açılmış bir sunucuda bir güncellemeden vazgeçme önerisi (sahibin kararı). Laboratuvar denemesi 29 Kasım 2026'da bitti (yaklaşık 05.45 ile 07.35 UTC arası, Debian 13 ve Ubuntu 24.04; denenenler, denenmeyenler ve bilinen sınırlar: sürüm notlarının "Laboratuvarda denenenler" ve "Bilinen sınırlar" bölümleri). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.151.tr.md). | Yayımlandı |
| 75 | `v0.1.0-alpha.152` sürüm incelemesi. **Yayımlandı, 30 Kasım 2026 (sürüm commit'i `09874d636`; ön sürüm 19:01:08Z; portal yaklaşık 19:04Z, dış denetim 27/27).** Yayımlanmış alpha.151 üzerinde bir güvenlik sürümü; `release/v0.1.0-alpha.152` dalından açılan sürüm PR'ı #382'de PR #381 (`security/s1-signin-proof`, güvenlik şeridi A2, dilim S1) bağımsız incelemesinden ve düzeltme turundan sonra birleştirme commit'iyle katıldı. Panel her yeni girişe ikinci bir değer, giriş kanıtını verir (`X-CelikPanel-Session-Proof`; oturum belirtecinin `secret.key`'den türetilen bir anahtarla HMAC'i; hiçbir şey saklanmaz, yedeklenecek yeni bir şey yoktur), yalnız çereze yeni bir oturum belirteci girdiğinde; "Farklı giriş yap" ve Hesabıma dön yalnız oturumunun kanıtını taşıyan bir isteğe. Sayfa onu kökeninin deposunda tutar ve `/api/` istekleriyle gönderir; `requireAuth` onu, varsa, hiçbir şey yazılmadan önce denetler: panelin tam ana makine adındaki bir web sitesinin ya da hizmetin koyduğu ya da değiştirdiği bir çerez reddedilir (401 `SIGNIN_PROOF_MISMATCH` / `SIGNIN_PROOF_MISSING`, hiçbir şey yazılmaz); tek istisna 24 saatliktir: güncellemeden önceki oturumların, sayfası kanıt tutmayan bir tarayıcıya konulması. Başlıksız bir istek hâlâ geçer (kanıt henüz zorunlu değil); bu yüzden böyle bir hizmetin okuduğu bir çerez hâlâ çalışır: o ana makine adı yalnız panel için kullanılmalıdır. Yanıtı başlıksız gelen bir giriş, bir bildirimle, eskisi gibi çalışır. Sürüm sırası 151 → 152; şema 81 kalır (geçiş yok; tek ayar satırı `auth.signin_proof_since`). Laboratuvar denetimi (tek tur, 30 Kasım 2026 UTC yaklaşık 15:50–17:10, bir Debian 13 ve bir Ubuntu 24.04 laboratuvar sunucusu, ikisi de alpha.151 durumundan panelin kendi sayfasıyla güncellendi): ağır kusur yok. İki güncelleme de kendiliğinden bitti (94 sn ve 102 sn; bu sürümün iki derlemesi arasındaki ikinci güncelleme 74 sn ve 76 sn), kimsenin girişi kapanmadı, ayar satırı gerçek açılışta bir kez yazıldı; girişten sonra sayfanın her isteği başlığı taşıdı (85/85, 58/58); giriş yapmış yöneticinin tarayıcısına konulan müşteri çerezi ikisinde de reddedildi (neden ve ana makine adı gösterildi, müşterinin hesabında hiçbir şey yapılmadı ve kaydedilmedi, tek girişle dönüldü); reddedilen istekler hiçbir şey yazmadı (başlıksız karşılaştırma isteği yazdı); 24 saatlik istisna bir kez üretildi ve başlığı çıkaran bir vekil sunucu denendi (giriş ilk denemede, o tarayıcı yalnız eskisi kadar korunuyor), ikisi de notların söylediği gibi; laboratuvar sitesinin okuduğu çerez başlıksız çalıştı, "Farklı giriş yap" ve dönüş ona kanıt vermedi; güncellemeden eski bir bayi girişinden "Farklı giriş yap" hiçbir şey oluşturulmadan reddedildi; iki adımlı giriş değişiklikleri, parola değişikliği, silinmiş site verileri, gizli pencere, iki sekme ve iki tarayıcı anlatıldığı gibi; başarısız olacak biçimde hazırlanmış bir güncelleme ayar satırı yazılmadan kendiliğinden alpha.151'e döndü. Denenmeyenler: başka bir panel portu (laboratuvar çifti bağlı), tarayıcının saklama alanını engelleyen kendi kipi, sayfanın tek yeniden denemesi ve çıkış istisnasının boşta kalma saati (yalnız testler), Chromium dışındaki tarayıcılar. Bulunanlar, hiçbiri bu sürümde güvenlik ya da veri kaybı değil, notların bilinen sınırlarında: çıkarılmış başlık uyarısı her giriş sayfasında görünmüyor; güncellemeden önceki bir sayfadan başlatılan "Farklı giriş yap" sayfa yeniden yüklenince uymayan sözlerle bir kez giriş istiyor; çerez yığını nedeni söylemeden giriş istiyor; site verileri tümüyle engellenmiş bir tarayıcı paneli açmıyor (alpha.151'de de böyleydi). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.152.tr.md). | Yayımlandı |
| 76 | `v0.1.0-alpha.153` sürüm incelemesi. **Yayımlandı, 1 Aralık 2026 (sürüm commit'i `24ecc8b9b`, etiketlenen commit: sürüm PR'ı `9928b2873` (#385) olarak birleştirildi, etiketlenen commit ilk main çalıştırması testler arasındaki bir yarış yüzünden başarısız olunca yalnız testlere bir düzeltme (#389) ekler; ön sürüm 07:14:53Z; portal yaklaşık 07:18Z, dış denetim 27/27).** Yayımlanmış alpha.152 üzerinde bir güvenlik sürümü; `release/v0.1.0-alpha.153` dalından açılan sürüm PR'ı #385'te PR #383 (`security/b1-dbtools-port`, güvenlik şeridi A2, dilim B1) bağımsız incelemelerinden ve iki düzeltme turundan sonra birleştirme commit'iyle katıldı. phpMyAdmin ve phpPgAdmin kendi kapılarında, panelin ana makine adının 1924 numaralı portunda açılır (panel sürecinin ikinci bir dinleyicisi, açılış kapısından sonra; bağlanamama paneli asla durdurmaz ve tek bir eylemle gösterilir); tek kullanımlık bir geçişle girilir (60 sn, tek kullanım, panel oturumuna, hesaba, araca ve ana makine adına bağlı); her araç isteği ortak kabul `admitSessionCookie` üzerinden yeniden kabul edilir (panelin portunda değişmedi), geçişin kullanıldığı istemci adresinden; kapıdan hiçbir çerez geçmez (araçların çerezleri bellekte, panel oturumu ve araç başına bir kavanozda); boşta kalma saatini bir değişiklik (`POST`) ya da kişinin açtığı bir sayfa ilerletir, phpMyAdmin'in kendi `POST` istekleri de sayılır (notların bilinen sınırları). Panelin kökeninde araç içeriği yok (`/dbtool/` Veritabanları'na yönlendirir; araçlar orada hiç düzgün görüntülenmemişti). 1924 bir portun yeni seçildiği yerde reddedilir; onu tutan bir Node.js sitesi onu ve sahip olduğu her şeyi korur; 1924'teki panelin kendisi, bir site ya da başka bir program araçları kapalı tutar ve Şu anki sorunlar kimin işlem yapacağını söyler. Bir güvenlik duvarı adımı TCP 1924'ü kurulum başına bir kez, açılıştan en az üç dakika sonra, yalnız CelikPanel'in kurallarından başka bir fark yoksa içeri alır (`dbtools.firewall_opened`); aksi halde Portu aç. Sürüm sırası 152 → 153; şema 81 kalır (geçiş yok; tek ayar satırı). Hâlâ açık: giriş kanıtı zorunlu değil (okunmuş bir panel çerezi tüm oturumdur ve bir geçiş alır), araçların yerel sunucusuna her yerel hesap ulaşır, 1 MiB yüklemeler, aynı siteden bir araca gezinme; o ana makine adı yalnız panel için kullanılmalıdır. Laboratuvar denetimi: 1 Aralık 2026'da bitti (iki tur; durduran kusur yok; denenenler ve denenmeyenler sürüm notlarında). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.153.tr.md). | Yayımlandı |
| 77 | `v0.1.0-alpha.154` sürüm incelemesi. **Yayımlandı, 1 Aralık 2026 (sürüm commit'i `4e106d35c`; ön sürüm 21:10:58Z; portal yaklaşık 21:15Z, dış denetim 27/27).** Yayımlanmış alpha.153 üzerinde bir güvenlik sürümü; `release/v0.1.0-alpha.154` dalından açılan sürüm PR'ı #391'de PR #386 (giriş kanıtı zorunlu) ve PR #388 (CelikPanel'in kendi MariaDB bağlantısı) birleştirme commit'leriyle katıldı. alpha.152'nin giriş kanıtı zorunludur (`cmd/panel/signin_proof.go` içinde `proofRequired = true`): panelin portunun oturum çereziyle kabul ettiği her istek, açılış kurtarma görünümü dahil, oturumunun kanıtını taşımalıdır; başlığı olmayan bir istek `absent` sayılır ve hiçbir şey yazılmadan önce 401 ile reddedilir (`SIGNIN_PROOF_MISMATCH`, `SIGNIN_FROM_BEFORE_UPDATE`, `SIGNIN_PROOF_MISSING`); kanıtsız yalnız `POST /api/v1/auth/logout` geçer ve kullanım sayılmaz; API belirteçleri ve uzak DNS makine istekleri değişmez; araçların 1924'teki kapısı kanıtla bir `/api/` isteğinin ürettiği bir geçiş ister ve panel çerezi tek başına orada hiçbir şey açmaz. Geçiş `auth.signin_proof_since` satırını okur (yeni satır yok): alpha.152 ya da alpha.153'ten hiçbir şey istenmez; daha eski bir sürümden doğrudan güncellemede yalnız o satırı ekleyen açılışın süreci o anda var olan yönetici oturumlarını kendi monoton saatinin bir saati boyunca, "Farklı giriş yap" için değil, taşır; diğer herkes bir kez giriş yapar. Sayfa, kanıtı iki yönden birinde geçmeyen bir oturumu bitirir ve nedeni bir giriş çalışana kadar her yüklemede korur (döngü yok); parolayla giriş yapan betikler girişin yanıtındaki kanıtı göndermelidir. CelikPanel'in kendi MariaDB hesabı yerel soketten bağlanır (`host="localhost"`, `protocol=socket`); böylece MariaDB'nin ana makine adı çözümlemesi kapalıyken de eşleşir; orada alpha.130'dan beri panelin MariaDB'deki her işlemi "yanıt vermedi" diye başarısız oluyordu; diğer kayıtlar TCP'de kalır; ERROR 1130 `DATABASE_ENGINE_HOST_REFUSED`'dır (409); MariaDB'de hiçbir şey yazılmaz ya da yeniden başlatılmaz. Açılış yolunun gzip tavanı 111'den 112 KiB'a çıkar (ölçülen 111.03). Sürüm sırası 153 → 154; şema 81 kalır (geçiş yok, yeni ayar satırı yok). Hâlâ açık: panelin ana makine adındaki bir hizmet kişinin girişini kapatabilir, bir sonraki isteği reddettirebilir, açık bir araca kişinin kendi ağ adresinden ulaşabilir ve alpha.152'den önceki bir sürümden doğrudan güncellemeden sonraki saatte taşınan bir yönetici çerezini tek başına kullanabilir; o ana makine adı yalnız panel için kullanılmalıdır. Laboratuvar denetimi: 1 Aralık 2026'da bitti (tek tur; durduran kusur yok; denenenler ve denenmeyenler sürüm notlarında). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.154.tr.md). | Yayımlandı |
| 78 | `v0.1.0-alpha.155` sürüm incelemesi. **Yayımlandı, 2 Aralık 2026 (sürüm commit'i `1eddcbeeb`; ön sürüm 16:29:34Z; portal yaklaşık 16:33Z, dış denetim 27/27).** Yayımlanmış alpha.154 üzerinde bir güvenlik sürümü; `release/v0.1.0-alpha.155` dalından açılan sürüm PR'ı #396'da PR #392 (veritabanı araçlarının kapısı: kullanım sayılan ve sözleri) ve PR #395 (PHP'si kendine ait bir PHP hizmetinde çalışan bir sitenin okuyucuları) birleştirme commit'leriyle katıldı. 1924 numaralı portta bir aracın gönderdiği hiçbir istek panel oturumunun kullanımı sayılmaz: kullanım, kişinin başlattığı bir gezinme (`Sec-Fetch-User: ?1`) ya da kapının etkinlik bildirimidir (`POST /.celikpanel/activity`, bir araç isteğiyle aynı kabul, `Sec-Fetch-Site: same-origin`, araç oturumu başına dakikada 10); bunu, kapının bir aracın HTML belgelerine eklediği sabit bir betik (ilk 256 KiB içinde `</head>` önüne, baytları HTML ayrıştırıcısının okuduğu gibi bularak; aynı anda en çok 32 belge, istemci adresi başına 4) kişinin kendi olayından sonra dakikada en çok bir kez gönderir; kullanım yalnız her denetim geçtikten sonra kaydedilir. Açık bir phpMyAdmin penceresi panel oturumunu artık boşta kalma ayarından uzun süre açık tutmaz. Kapanan bir araç penceresi tek nedenini söyler (24 saat, en çok 2000 kayıt, yalnız bağlı istemci adresine; araç çerezi kendi panel sürecini adlandırır, böylece yeniden başlama söylenir); kapı istemci adresini ana makine adından hemen sonra denetler. Bir aracın kaldırılması, Ajan çağrısından hemen önceden itibaren (üç çağıranın hepsi) pencerelerini kapının sayfasıyla kapatır; araçların web sunucusunun sınırını aşan bir gövde, bir belge için kapının sayfasını alır, kapının kendi sınırı yoktur; araç durumu her rol için `opening` / `not_let_in` der. Panel ve Ajan, PHP'si `celikphp-<id>.service` içinde çalışan (`/etc/celikpanel-php/<id>.conf`, `/run/celikphp/<id>/php.sock`) bir siteyi okur ve kabul eder: sunulur, gösterilir, o hizmet oradayken her yazım ve silme reddedilir (`SITE_PHP_OWN_SERVICE`), hizmet gidince silme ve bu sürümün ortak havuzu yapılır; güvenlik acil durumu böyle birimleri durdurur ve maskelemez; daha yeni bir sürümün taşıma kaydı bayt bayt korunur; bu sürümde hiçbir şey o biçimi yazmaz. Sürüm sırası 154 → 155; şema 81 kalır (geçiş yok, yeni ayar satırı yok). İlk yükleme yolu değişmez (357.78 KiB ham). Hâlâ açık: bir aracın sayfasındaki bir betik ya da iki çerezi de kişinin kendi ağ adresinden kullanan, panelin ana makine adındaki bir hizmet, bir araç açıkken o panel oturumunu açık tutabilir; kapının etiketlemediği bir sayfa daha az sayılır; getirme üst verisi göndermeyen bir tarayıcının girişi bir araçta çalışırken kapanır; o ana makine adı yalnız panel için kullanılmalıdır. Laboratuvar denetimi: 2 Aralık 2026'da bitti (tek tur; sürüm notlarının "Laboratuvarda denenenler" bölümü); karşılaştıkları notların bilinen sınırlarındadır. **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.155.tr.md). | Yayımlandı |
| 79 | `v0.1.0-alpha.156` sürüm incelemesi. **Yayımlandı, 3 Aralık 2026 (sürüm commit'i `f8cd228ce`; ön sürüm 00:26:43Z; portal yaklaşık 00:30Z, dış denetim 27/27).** Yayımlanmış alpha.155 üzerinde bir güvenlik sürümü; `release/v0.1.0-alpha.156` dalından açılan sürüm PR'ı #400, PR #393'ü (`security/c2-dbtools-upstream-key`, güvenlik şeridi A2) bir birleştirme commit'iyle taşır. Veritabanı araçlarının yerel nginx sunucusu (`127.0.0.1:8306`, `/etc/nginx/conf.d/celikpanel-dbtools.conf`) yalnız panelin anahtarını taşıyan istekleri yanıtlar (`X-CelikPanel-Tools`; `/etc/celikpanel/dbtools-upstream.key` içinde 32 rastgele bayt, 0640 root:celikpanel; onu denetlemeyen bir biçim anahtarlı biçime her dönüştüğünde yeni bir anahtar): sunucu düzeyindeki bir `if` geri kalan her şeyi herhangi bir konumdan önce 403 ile geri çevirir; böylece bir sitenin programı, bir PHP sitesi, zamanlanmış bir görev ya da başka herhangi bir yerel hesap araçların hiçbir PHP'sine ulaşmaz. Anahtarlı biçim 0600 root'tur, başlığın FastCGI parametresini boş bırakır, yanıtlarını işaretler (`X-CelikPanel-Tools-Keyed`) ve `client_max_body_size 8m` ile `fastcgi_read_timeout 300s` satırlarını yalnız `nginx -T` miras alınan bir değer göstermediğinde ekler. CelikPanel'in kendi eski biçimlerini ona yalnız yan kapılar işi (bir açılıştan üç dakika sonra, sunucu sakinken, bir güncellemenin içinde asla) ve yöneticinin Tekrar dene düğmesi getirir (`nginx -T`, yazma, geri okuma, `nginx -t`, bir kesintisiz yeniden yükleme, araçlar yanıt vermelidir; her ret önceki dosyayı geri koyar); güncel bir dosya yalnız nginx anahtarsız bir isteği reddettiğinde güncel sayılır. CelikPanel'in kendi biçimlerinden tam olarak biri olmayan bir araç dosyası sahibindir (`owner_config`): asla yazılmaz, asla anahtarlanmaz. Panelin kapısı anahtarı yalnız ret metninden sonra ve yanıtlar işareti taşıdıkça gönderir, yalnız root'a ait bir dinleyiciye bağlanır (her yeni bağlantıdan önce bağlanma adımında denetlenir, `internal/loopbackowner`) ve her `X-CelikPanel-*` başlığını iki yönde de kaldırır. Beş Şu anki sorunlar satırı (`dbtools_server_*`) kimin işlem yapacağını söyler, her biri Tekrar dene ile. Sürüm sırası 155 → 156; şema 81 kalır (geçiş yok, yeni ayar satırı yok). İlk yükleme yolu değişmez (357.78 KiB ham, 111.03 KiB gzip). Hâlâ açık: web sunucusunun hesabına ait bir süreç araçların PHP soketleriyle doğrudan FastCGI konuşabilir; nginx durmuşken başka bir hesap 8306 numaralı portu alabilir (panelden hiçbir şey almaz); adım bir açılıştan sonra çalışana kadar yerel sunucu her hesabı eskisi gibi yanıtlar; alpha.153–alpha.155'in panelin ana makine adıyla ilgili kalan riskleri sürer; o ana makine adı yalnız panel için kullanılmalıdır. Laboratuvar denetimi: 2 Aralık 2026'da bitti (iki tur; sürüm notlarının "Laboratuvarda denenenler" bölümü); karşılaştıkları notların bilinen sınırlarındadır. **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.156.tr.md). | Yayımlandı |
| 80 | `v0.1.0-alpha.157` sürüm incelemesi. **Yayımlandı, 4 Aralık 2026 (sürüm commit'i `0c491324d`; ön sürüm 12:02:09Z; portal yaklaşık 12:06Z, dış denetim 27/27).** Yayımlanmış alpha.156 üzerinde bir güvenlik sürümü; `release/v0.1.0-alpha.157` dalından açılan sürüm PR'ı #404, PR #397'yi ve onun içinde PR #398'i bir birleştirme commit'iyle taşır (birleşik ağaç PR #397'nin başına eşittir). Güncellemeden sonra oluşturulan her PHP sitesi (PHP türüyle eklenen bir alan adı, bir içe aktarma, barındırma türünün PHP'ye çevrilmesi) PHP'sini `celikphp-<id>.service` içinde sitenin hesabıyla `celiksite_<id>.slice` ve sitenin korumalı alanı içinde çalıştırır (öbür sitelerin dosyaları, PHP soketleri ve sistem ileti yolu gizli, dinleme yok, 25 numaralı port yok); ayarları `/etc/celikpanel-php/<id>.conf` içindedir (root ve sitenin grubu, 0640); bir root adımı ana sürecin kendi soketini `/run/celikphp/<id>/php.sock` olarak yayımlar ve başka her şeyi reddeder; böyle bir sitenin her değişikliği yalnız kendi hizmetini yeniden yükler; Uygula onu etkinleştirir, başlatır ve denetler; sahibin değiştirdiği bir dosya korunur, sahibin ek dosyalarına asla dokunulmaz ve sınırlar onlarla doğrulanamazsa adlarıyla söylenir; güvenlik acil durumu bu hizmetleri ortak olanı maskelemeden önce devre dışı bırakır ve durdurur, yeniden açılışta durmuş tutar ve tuttuğu bir sürüme geçişi reddeder; sahibin bağlantıları kaydedilir ve geri konur, başka bir sürümün kendi `.wants` klasöründeki bağlantı hariç. Dört Şu anki sorunlar satırı (`site_php_stopped`, `site_php_socket_unsafe`, `site_php_owner_file`, `site_php_socket_earlier`) ve `site_down` nedeni `own_php_stopped` kimin işlem yapacağını söyler. Böyle bir site için katalog kurucuları ve WordPress araçları aynı sınırların içinde `celiktool-<id>` adımları olarak çalışır; her site için kurucunun e-posta adresi ve veritabanı kullanıcısı standart girişten gider ve döküm yükleyici `--local-infile=0` ile başlar. Güncellemeden önce var olan PHP siteleri taşınmaz. Posta kuralı (`inet celikpanel_egress`): bir sitenin programları, görevleri, uygulamaları ve yeni PHP hizmetleri başka sunucuların 465 ve 587 numaralı portlarına ulaşabilir; 25 numaralı port her adreste reddedilir; bu sunucunun kendi 465 ve 587 numaralı portları CelikPanel'in değiştirilmemiş kendi gönderme hizmeti olmadıkça kapalı kalır. Güncellemeden sonraki ilk açılış var olan korumalı alan yardımcı kopyalarını yeniler, posta tablosunu bir kez yazar (bir `daemon-reload`, bir `nft -f`) ve hiçbir şeyi yeniden başlatmaz. Sürüm sırası 156 → 157; şema 81 kalır (geçiş yok, yeni ayar satırı yok). İlk yükleme yolu: 357.82 KiB ham, 111.04 KiB gzip. Hâlâ açık: güncellemeden önce var olan PHP siteleri PHP'lerini sınırlarının dışında tutar; yeni bir PHP sitesinin PHP'si sunucunun geri döngü hizmetlerine ve dış adreslere hâlâ ulaşır; yarıda kalan bir sürüm değişikliği sayfanın sürümünü çalışandan farklı bırakabilir; alpha.153–alpha.156'nın kalan riskleri sürer. Laboratuvar denetimi: 4 Aralık 2026'da bitti (üç tur; sürüm notlarının "Laboratuvarda denenenler" bölümü); karşılaştıkları notların bilinen sınırlarındadır. **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.157.tr.md). | Yayımlandı |
| 81 | `v0.1.0-alpha.158` sürüm incelemesi. **Yayımlandı, 5 Aralık 2026 (sürüm commit'i `6136ab5ec`; ön sürüm 12:57:22Z; portal yaklaşık 13:02Z, dış denetim 27/27).** Yayımlanmış alpha.157 üzerinde bir güvenlik sürümü; `release/v0.1.0-alpha.158` dalından açılan sürüm PR'ı #409, PR #403'ü (`security/pg-peer-name-collision`) onu `main` ile birleştiren bir birleştirme commit'iyle (`postgresql_role_account` Şu anki sorunlar sırasında 77'ye geçer) ve PR #411'i (`security/pg-move-closed`) bir birleştirme commit'iyle taşır. PostgreSQL'in yerel `peer` kuralı bir sistem hesabının aynı adlı rol olarak parolasız girmesine izin verir; bir sitenin hesabı (`.` ve `-` işaretleri `_` olan, 32 karakterde kesilen alan adı) başka bir müşterinin veritabanı kullanıcısı ya da `celikpanel_admin` olabiliyordu. Hesabı bu sunucunun kayıtlı bir PostgreSQL kullanıcısı ya da buradaki herhangi bir kümenin bir rolü (`Agent.PostgreSQLRoleNamesV1`, salt okur) olan yeni bir site, hiçbir şey oluşturulmadan önce panel tarafından ve Ajan tarafından `accountRoleNamesMu` altında yeniden reddedilir; okunamayan roller onu "yeniden deneyin" ile reddettirir; müşteriler ve bayiler tek ad kuralının olağan yanıtını, yönetici nedeni ve tek eylemi okur. `celikpanel_admin` PostgreSQL kurulu olsun olmasın hiçbir siteye verilmez; böyle bir sistem hesabı varken CelikPanel'in PostgreSQL hesabı ne oluşturulur ne değiştirilir. Herhangi bir sistem hesabıyla aynı adı taşıyan yeni bir veritabanı kullanıcısı reddedilir. Veritabanını PostgreSQL yöneticisinin yetkileriyle okuyup yükleyen, bir PostgreSQL veritabanının başka bir kümeye kopyası kapatıldı: PostgreSQL kartı bunun yerine tek bir satır gösterir (`pgc.move.closed`), panel bir hizmet değişikliğinden ve Ajana sorulmadan önce 409 `PG_COPY_CLOSED` yanıtını verir (denetim kaydına yazılır), Ajan herhangi bir adımdan önce `COPY_CLOSED`; daha önce yapılmış bir taşıma işlemlerini korur, bir geçişten ve kaynağı kaldırılmadan önceki denetimler yalnız yazma sayaçlarını ve tabloların katalogdan okunan listesini okur (satır sayımı yok; sıfırlardan oluşan bir yazma işareti hiçbir şey kanıtlamaz). Şu anki sorunlar (panelin açılışında ve saatte bir, salt okur) var olan eşleşmeleri üç türde listeler; iki kritik tür uyarı açar. Var olan eşleşmeler yeniden adlandırılmaz. Sürüm sırası 157 → 158; şema 81 kalır (geçiş yok, yeni ayar satırı yok). İlk yükleme yolu: 357.82 KiB ham, 111.05 KiB gzip. Hâlâ açık: bir veritabanını sahiplerinin haklarıyla başka bir kümeye taşımak yapılmadı (güvenlik dizisi 6. madde; sunucunun yöneticisi bir veritabanını sunucuda taşır); bir geçişten ya da bir kaynağın kaldırılmasından önceki karşılaştırma, yazma sayaçlarının saymadığı bir değişikliği görmez; yalnız `/etc/passwd` hesapları karşılaştırılır; temiz kapanmadan duran bir kümenin yalnız önyazma günlüğündeki bir rol gözden kaçar; `pg_ident.conf` okunmaz; alpha.153–alpha.157'nin kalan riskleri sürer. Laboratuvar denetimi: 5 Aralık 2026'da bitti (bir tur; sürüm notlarının "Laboratuvarda denenenler" bölümü); karşılaştıkları notların bilinen sınırlarındadır. **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.158.tr.md). | Yayımlandı |
| 82 | `v0.1.0-alpha.159` sürüm incelemesi. **Yayımlandı, 5 Aralık 2026 (sürüm commit'i `dfa9bd5da`; ön sürüm 22:27:51Z; portal yaklaşık 22:32Z, dış denetim 27/27).** Yayımlanmış alpha.158 üzerinde bir açıklık sürümü; `release/v0.1.0-alpha.159` dalından açılan sürüm PR'ı #417, PR #412'yi (`ui/clear-connection-details`), PR #413'ü (`ui/programs-plain-words`) ve PR #416'yı (`ui/a159-corrections`) birleştirme commit'leriyle taşır; dalda dört düzeltme de vardır. Bir sitenin FTP, SFTP ve SSH bölümü tek bir Bağlantı bilgileri kutusuyla (`ConnectionDetails`) başlar, erişim kapalıyken de ve onu değiştiremeyen okuyan için de: durum, kullanıcı adı, parolanın durumu (asla değeri), SFTP'nin ve FTP'nin sunucusu ve portu, başlangıç klasörü ve üstündeki kapalı `/`, her biri Kopyala ile; FTP kurulu değilse hiçbir FTP yolu sunulmaz; değişiklik listesi Ajanın türünden ve eyleminden düz cümlelerdir (hedef yalnız yöneticiye); aynı kutu bir veritabanının kartını açar. Programlar sekmesi, dosya yöneticisi, `docs/RUNTIME-APPS` ve Ajanın giriş denetimi sözleri `public_html`'in yanındaki `app/bin` (`app/src`) klasörüne SFTP (ya da SSH) ile yüklemeyi söyler, SFTP klasörünü `/<alan adı numarası>/app/bin` Kopyala ile gösterir, 755 ya da 750 iznini, çalışırken derleyen ortamları (`--jitless` ya da bir Node.js sitesi) ve veritabanını kurmayı anar; sunucu yolları ve birim adları yöneticinindir. Dosya yöneticisi `public_html` adını ve 10 MB sınırını söyler; daha büyük bir dosyayı web göndermeden, Panel de Ajana sormadan 413 `FILE_TOO_LARGE` ile reddeder. Ortam değişkenleri penceresinin satırları sıkışıktır ve "Birkaç tane yapıştır" vardır; henüz dinlemeyen etkin bir program `runtimeAppStartTimeout` (2 dakika) içinde `starting` olur (Ajanın `active_for_ms` değeri; okuma hiçbir şey başlatmaz); dışarıdan bağlantılar bölümü neden okunamadığını söyler ve kendiliğinden düzelir; PostgreSQL kümeleri görünümü boş listeleri `[]` olarak yazar (gob boş liste taşımaz) ve web eksik ya da null listeleri boş okur. Hiçbir koruma ya da yetki değişmez. Sürüm sırası 158 → 159; şema 81 kalır (geçiş yok, yeni ayar satırı yok). İlk yükleme yolu: 357,83 KiB ham, 111,06 KiB gzip. Hâlâ açık: çalışırken kod derleyen bir program, program türünün koruması içinde `--jitless` ister; dosya yöneticisi en çok 10 MB'lık tek dosya alır ve hiçbir arşivi açmaz; alpha.153 ile alpha.158 arasının kalan riskleri sürer. Laboratuvar denetimi: 5 Aralık 2026'da bitti (bir tur ve son düzeltmelerden sonra ikinci bir bakış; sürüm notlarının "Laboratuvarda denenenler" bölümü). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.159.tr.md). | Yayımlandı |
| 83 | `v0.1.0-alpha.160` sürüm incelemesi. **Yayımlandı, 6 Aralık 2026 (sürüm commit'i `db4fc5ea6`; ön sürüm 08:58:45Z; portal yaklaşık 09:05Z, dış denetim 27/27).** Yayımlanmış alpha.159 üzerinde bir sürüm; `release/v0.1.0-alpha.160` dalından açılan sürüm PR'ı #421, PR #414'ü (`feature/program-jit`, D-049) bir birleştirme commit'iyle taşır. Yüklenen bir programda "Bu program çalışırken kod derler (Node.js, Java ve benzerleri)" ayarı vardır (`runtime_apps.jit`, yalnız program türü, varsayılan kapalı, yalnız bir Yayına al ile uygulanır): birimi o zaman `MemoryDenyWriteExecute=yes` olmadan (yerine bir açıklama ve bir işaret satırı) yazılır ve o kayda göre kanıtlanır (`no` ya da sahibin kendi `yes` değeri); korumalı alanın geri kalanı kalır, kuşağı 3 kalır. `program_jit` izni ("Çalışırken kod derleyen yüklenmiş programlar") 082 geçişiyle `program_apps` tutan her açık hak takımına eklenir (Sınırsız takımlar onu kendiliğinden alır); planlar ve bayiler yalnız daraltır; yönetici planlarla sınırlanmaz. Oluşturma ve Ayarlar izin olmadan açmayı reddeder (`jit_create_not_granted`, `jit_settings_not_granted`); sonradan kapatılan bir yetki yalnız Yayına al'ı doğrulamada ve birim yazılmadan hemen önce, sürdürmede de reddeder (`jit_not_granted`, izni veren adıyla); denetimin okuma hatası `gate_unread` olur; Ayarlar yazımı koşulludur (`settings_changed`). Durum okuması yüklü değeri ve birim dosyasının satırını bildirir; kart böylece bekleyen bir Yayına al'ı sahibin kendi drop-in'inden ayırır. Risk özeti `jit_memory` satırını kazanır; `loopback_port` ve `other_ports` yerine uygulandığı gibi yazılmış `own_port`, `inside_services`, `other_listen` gelir; yüklenen programların ve Python uygulamalarının her teklifi bir kez eskir (`offer_stale`), alpha.159'un kaynaktan derlemeli teklifi kutusunu işaretli tutar; kart Başlat, Durdur ve Yeniden başlat düğmelerini bir bekleme, bir askı ve kabul edilmemiş düşük bir düzey dışında açık tutar, kapalı türü ve kimin işlem yapacağını adlandırır. Sürüm sırası 159 → 160; şema 81 → 82 (082 geçişi, yalnız ekleme). İlk yükleme yolu: 357,97 KiB ham, 111,10 KiB gzip. Hâlâ açık: ayarı açık programların yönetici listesi yok; Türkçe kartta sunucunun İngilizce başlama hatası satırı; program oluşturmak `app/bin` oluşturmaz; Ajan birimi yazdıktan sonra reddedilen bir sürdürme birimi Başlat için bırakır; eski yayına alma denetiminin okuma hatası `agent_unreachable` olarak okunur; bir program 127.0.0.1'deki ve yerel soketlerdeki hizmetlere ulaşır; alpha.153 ile alpha.159 arasının kalan riskleri sürer. Laboratuvar denetimi: 6 Aralık 2026'da bitti (son iki düzeltme turundan önceki bir derlemeyle bir tur, ardından son derlemenin kısa denemesi; sürüm notlarının "Laboratuvarda denenenler" bölümü); karşılaşılanlar notların bilinen sınırlarındadır. **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.160.tr.md). | Yayımlandı |
| 84 | `v0.1.0-alpha.161` sürüm incelemesi. **Yayımlandı, 6 Aralık 2026 (sürüm commit'i `1f10dea94`; ön sürüm 19:28:13Z; portal yaklaşık 19:32Z, dış denetim 27/27).** Yayımlanmış alpha.160 üzerine bir güvenlik sürümü; `release/v0.1.0-alpha.161` dalından açılan sürüm PR'ı #424, PR #420'yi (`security/arch-pg-local-auth`) ve PR #423'ü (`fix/store-clarity`) birleştirme commit'leriyle taşır (ikisi de çakışmasız birleşti; ikisi de `web/scripts/check-bundle-budget.mjs` dosyasında farklı parçaların tavanlarını değiştirir ve her iki tarafın rakamı durur), ve D-051. Arch Linux'ta CelikPanel'in oluşturduğu bir PostgreSQL kümesi sokette `peer`, geri döngüde `scram-sha-256` ile başlatılır; hâlâ initdb'nin yapılandırılmamış `pg_hba.conf` dosyasındaki bir küme yan kapılar adımıyla bir kez değiştirilir (Panel açıldıktan yaklaşık 3 dakika sonra, hizmet değişikliği kilidi altında asla): önce `local all postgres peer`, `local all all` ve geri döngüye `scram-sha-256` (eski parolalar varken `md5`), yerel çoğaltmaya `peer`; yapılandırma düzenleyicisi üzerinden (dosyanın yanında yedek, PostgreSQL'e sorulur, yeniden yükleme, asla yeniden başlatma yok), `pg-local-auth.json` içinde kayıtlı. Salt-okur bir ön denetim kullanılabilir parolası olmayan rolleri, soketten görülen programları (adlandırılır, hatırlanır, "Değişikliği şimdi yap"), parolası PostgreSQL'in doğrulayıcısıyla eşleşmeyen ya da soketten yönetici olarak giren yerel bir kaydı ve CelikPanel'in kendi hesabını (yalnız değişiklik yapılmak üzereyken açılır) bekler; sahibin dosyası, sahibin geri alması ve adı `postgres` olmayan bir yönetici rolü, Erişim kuralları düzenleyicisinin kabul ettiği tek bir çözümle sunucunun yöneticisine bırakılır. Arch Linux'ta MariaDB: `--skip-test-db`; adı olmayan ilk kurulum hesapları ve `test` ile `test\_%` üzerindeki `PUBLIC` yetkileri tam yazıldıkları gibiyse kaldırılır. Öteki paket aileleri hiçbir şey çalıştırmaz. D-051: Arch Linux deneyseldir; sürüm adayları Debian ve Ubuntu'da denenir; sitenin sistemler tablosu, Arch Linux'taki kurulum aracı, panelin sistem açıklaması ve kurulum sihirbazının PowerDNS satırı bunu söyler. PR #423: yöneticinin Mağazası mevcut koşullu bileşen denetimini kendisi ister ve bilinmeyen bir durum asla "desteklenmiyor" olmaz; Katalog yönetimi eksik korumayı bir kez, sözlerle adlandırır; Python nedeni okurun dilinde sözlendirilen bir koddur; sunucuda sunulmayan bir tür `server` nedenli, eylemsiz `NOT_OFFERED` ile reddedilir; Programlar sekmesi kendiliğinden temizlenir; Programlar'daki her işlem kilitli ilerleme penceresinde çalışır ve bir hata, ziyaretçilerin ne aldığını söyleyen, koduna göre sözlendirilmiş tek kutudur (görünüm alanları okuma anında hesaplanır, hiçbir şey saklanmaz). Risk özetinin özeti değişmez. Sürüm sırası 160 → 161; şema 82 kalır (geçiş yok, yeni ayar satırı yok). İlk yükleme yolu: 358,12 KiB ham, 111,17 KiB gzip (tavan yükseltilmedi); `dbConfig` sözlerinin tavanı PR #420'de 25 / 6,75'ten 27,75 / 7,25 KiB'ye, Türkçe `runtimeApps` sözlerinin tavanı PR #423'te 55 / 14,25'ten 55,75 / 14,375 KiB'ye yükseltildi. Hâlâ açık: başarısız bir yeniden dağıtımdan sonra yeni program ziyaretçilere yanıt vermeyi sürdürür; Şu anki sorunlar PostgreSQL giriş durumlarını taşımaz; Türkçe Etkinlik sayfası bu satırların ayrıntısını İngilizce gösterir; soketten görülen roller bir Ajan yeniden başlatmasından sonra yalnız kaydında kalır; son turun düzeltmeleri yalnız testlerle kanıtlandı; `md5` sonradan sıkılaştırılmaz; CelikPanel'in veritabanı kullanıcıları için sakladığı parolalar değişiklikten önce karşılaştırılmaz; soket klasörü olarak yazılmış bir kayıt denetlenmez; alpha.153 ile alpha.160 arasının kalan riskleri sürer. Laboratuvar denetimi: 6 Aralık 2026'daki Arch Linux laboratuvarı son küçük turdan önceki başta çalıştı (sürüm notlarının "Laboratuvarda denenenler" bölümü); son derlemenin kısa denemesi 6 Aralık 2026'da Debian ve Ubuntu'da durduran bir kusur olmadan çalıştı. **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.161.tr.md). | Yayımlandı |
| 85 | `v0.1.0-alpha.162` sürüm incelemesi. **Yayımlandı, 10 Aralık 2026 (sürüm commit'i `89c6173da`; ön sürüm 20:42:22Z; portal yaklaşık 20:45Z, dış denetim 27/27).** Yayımlanmış alpha.161 üzerine bir güvenlik sürümü; `release/v0.1.0-alpha.162` dalından açılan sürüm PR'ı #430, PR #401'i (`sandbox/r4a-reach-table`) bir birleştirme commit'iyle taşır (çakışma yok; birleşik ağaç PR #401'in baş ağacıdır). Site hesaplarının uid'lerine (`meta skuid`) göre karar veren tek bir yerel nftables tablosu, `inet celikpanel_reach`, bir site hesabının her sürecini kapsar; bu sunucunun kendi adreslerinde bir site yalnız `/etc/resolv.conf`'un adlandırdığı çözümleyicilerdeki DNS'e (ürünün DNS sunucusunun TCP 53'ü tuttuğu yerde yalnız UDP), 80/443'e, veritabanı portlarına, posta giriş portlarına (aynı anda beşinci yeni bağlantı kesilir), kendi programlarının portlarına ve sahibin kayıtlarına ulaşır; sabit kapalı liste ve diğer her şey hemen reddedilir, bulut meta veri adresleri de; port koruyucusu sitenin kendisine ait olmayan bir porttan gelen SYN-ACK'i düşürür. `reach.nft` D-031 yönetimlidir; sahibin `/etc/celikpanel-reach/allow.nft` dosyası bir kez (0600) oluşturulur ve asla yeniden yazılmaz, tam kayıtları kapalı portlardan yalnız 22, 6379 ve 11211'i tek bir hesaba açar; `celikpanel-reach.service` açılışta panel olmadan yükler, koruyucusu (her 30 sn) bir temizlemeden sonra yeniden yükler; sahibin "kapalı" kararına (devre dışı, maskelenmiş, birim kaldırılmış) uyulur ve Yeniden aç onu geri alır. İlk yükleme, panelin açılışından dört dakika sonraki adımıdır, bir güncellemenin içinde asla; kayıtlar bir program başlamadan önce ve yeni bir sitenin hesabı oluşur oluşmaz yazılır. Şu anki sorunlar'da her durum ve reddedilen her site ve port için, bir sitenin yaptığından üretilmiş komut taşımayan bir satır vardır. Bir Node.js sitesinin ortam retlerinde ve yapay zekâ uygulamalarının hatalarında sunucunun İngilizcesi yalnız yöneticiye gider. Risk özetinin sözleri değişir; özeti değişmez. Sürüm sırası 161 → 162; şema 82 kalır (geçiş yok, yeni ayar satırı yok). İlk yükleme yolu: 358,30 KiB ham, 111,26 KiB gzip (tavan yükseltilmedi); var olan hiçbir ekran bölümünün tavanı yükseltilmedi (altı yeni bölüm). Hâlâ açık: Ubuntu 24.04'te bir site bir hizmetin boş portunu o hizmet yeniden başlarken tutabilir; hedefi bir ana makine adı olan vekil türünde bir site tablonun dışındadır; Unix soketleri; ortak PHP hizmeti dağıtımın yeteneklerini korur; çözümleyici ürünün DNS sunucusu olduğunda TCP üzerinden DNS; yavaş posta kutusu parola denemeleri; düşürülmüş yerel port aralığı bir sonraki yazıma kadar; başarısız bir ilk yükleme Tekrar dene'yi bekler; laboratuvarın kesin olmayan satırları; diğer sitelerin hesap adları; alpha.153 ile alpha.161 arasının kalan riskleri sürer. Laboratuvar denetimi: 9 Aralık 2026'da Debian 13 ve Ubuntu 24.04'te son turdan önceki başta bir deneme (alpha.161'e dönüş denenmedi); son derlemenin kısa denemesi 10 Aralık 2026'da Debian ve Ubuntu'da durdurucu bir hata olmadan yapıldı. **Hiçbir P0 işi kapanmadı ya da ilerlemedi.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.162.tr.md). | Yayımlandı |
| 86 | `v0.1.0-alpha.163` sürüm incelemesi. **Yayımlandı, 11 Aralık 2026 (sürüm commit'i `d53ecde7d`; ön sürüm 10:47:57Z; portal yaklaşık 10:51Z, dış denetim 27/27).** Yayımlanmış alpha.162 üzerine bir güvenlik sürümü; `release/v0.1.0-alpha.163` dalından açılan sürüm PR'ı #434, PR #426'yı (`dbmanager/s1-agent`), PR #429'u (`security/vpn-forward-filter`; PR #428'i, `security/backup-destination-addresses`, taşır) ve PR #432'yi (`sandbox/address-block-without-bpf-framework`) birleştirme commit'leriyle taşır; Go çakışmaları iki yan korunarak birleştirildi (Şu anki sorunlar sırası: `site_address_block` 102, VPN süzgecinin beş türü 103–107; iki başlatma çağrısı, önce erişim adımı; adım politikası sayısı 53) ve bir birleştirme düzeltmesi veritabanı aracının meta veri engelini program türünün kendi koşuluna bağlar. Herkese açık olmayan adreslerin tek listesi `internal/netguard`; vekil hedef denetimi, uzak yedekler ve VPN süzgeci onu okur. VPN: `wg0.conf` içindeki yerel bir `PreUp` satırı (işaret `celikpanel-vpn-filter-v1`) `inet celikpanel_vpn` içine üç zinciri arayüz oluşmadan önce yükler; bir cihazın trafiği yalnız başka makinelerin herkese açık adreslerine, adres çevirme arayüzünden gider (cihazdan cihaza, IPv6, TCP 25 ve herkese açık olmayan liste düşürülür) ve root dışındaki herhangi bir hesaptan `wg0`'a giden yeni bir akış düşürülür; eski biçimli bir sunucuda panelin adımı (açılıştan yaklaşık üç dakika sonra, 12 deneme, arka plan kirası) zincirleri tek bir nft işlemiyle çalışırken ekler ve sonra satırı yazar, arayüzü asla kapatmaz; sahibin değiştirdiği yapılandırma ya da tablo olduğu gibi bırakılır ve eklenecek satırla adlandırılır, çıkarılmış bir satır asla geri konmaz; yanıt var olan `vpn_forward_filter_v1` ayar satırındadır. Uzak yedekler: bir bayinin ya da müşterinin hedefine yalnız başka bir makinenin herkese açık adresinde ulaşılır; deneme ve kayıtta ve yeniden S3 ve SFTP bağlantısında değerlendirilir; daha önce kaydedilmiş bir hedef bir sonraki çalışmasında hiçbir bağlantıdan önce reddedilir (reddedilen zamanlanmış çalışma yerel kopyasını siler; reddedilen geri yükleme siteyi olduğu gibi bırakır); yöneticinin hedefleri değişmez; teknik ayrıntı yöneticinindir. Meta veri engeli: `AddressBlockEnforced` olan her yerde (birleşik cgroup hiyerarşisi, reddedilen adreslerin içinde çözümleyici yok) site programları, Python uygulamaları, hizmet uygulamaları, Node.js siteleri, bir sitenin kendi PHP hizmeti, görevler ve araç adımları meta veri adresleri için `IPAddressDeny=` taşır; yan kapılar adımı onu CelikPanel'in değişmemiş birimlerinde yerinde ekler ya da çıkarır, hiçbir şeyi yeniden başlatmaz ve görevleri bir kez yeniden oluşturur (systemd, birimler için ve görevi olan her site için dosyalarını yeniden okur); çözümleyici ve konteyner notları hiçbir şeyi kapatmaz. Veritabanı aracının ilk bölümü (D-050): Ajan aracın birimlerini oluşturur, mühürler, geri okur, hazırlar ve durdurur; derlemesi programı taşımaz (`DBM_NOT_CARRIED`; programı taşıyan ilk sürüm alpha.168'dir); dönüşün `rollback.sh` dosyası aracın birimlerini durdurur. Risk özetinin özeti değişmez. Sürüm sırası 162 → 163; şema 82 kalır (geçiş yok, yeni ayar satırı yok). İlk yükleme yolu: 358,30 KiB ham, 111,25 KiB gzip (tavan yükseltilmedi); var olan hiçbir ekran bölümünün tavanı yükseltilmedi (üç yeni bölüm). Hâlâ açık: Ubuntu 22.04 ve Debian 12 ölçülmedi; ortak PHP hizmeti, bir sitenin hesabıyla çalıştırılan komutlar, SSH ve SFTP oturumları ve henüz sınırlarının içine alınmamış sitelerin görevleri meta veri satırı taşımaz; cgroup soket süzgeci olmayan bir çekirdek algılanmaz; VPN'in ve yedek hedeflerinin yazılı sınırları; veritabanı aracının açık gerçek sistem maddeleri, 25 numaralı port kapısı ve PostgreSQL'in adres kurallarının kanıtlanmadığı yerde dışarı bağlantıları; alpha.153 ile alpha.162 arasının kalan riskleri sürer. Laboratuvar denetimi: veritabanı aracının bölümü 10 Aralık 2026'da Debian 13 ve Ubuntu 24.04'te durdurucu bir hata olmadan; son derleme 11 Aralık 2026'da Debian 13 ve Ubuntu 24.04'te Güncellemeler ekranından güncellenerek denendi; hiçbir ziyaretçi, oturum ya da hizmet etkilenmedi; karşılaşılanlar notların bilinen sınırlarındadır. **Hiçbir P0 işi kapanmadı ya da ilerlemedi.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.163.tr.md). | Yayımlandı |
| 87 | `v0.1.0-alpha.164` sürüm incelemesi. **Yayımlandı, 11 Aralık 2026 (sürüm commit'i `9109f95fa`; ön sürüm 17:54:47Z; portal yaklaşık 17:58Z, dış denetim 27/27).** Yayımlanmış alpha.163 üzerine küçük bir sürüm; `fix/dns-check-address-and-tasks` dalından açılan sürüm PR'ı #436. Bir DNS değişikliğinden sonraki denetim, metin sırasına göre ilk genel adrese soruyordu; DNS'i PowerDNS'in yanıtladığı ve panelin VPN'inin sonradan kurulduğu bir sunucuda bu VPN'in adresiydi ve sunucudaki her değişiklik bekletiliyordu. Artık tek bir seçim (`cmd/agent/dns_authority_address.go`) her çağırana (tek başına denetimler, BIND ve PowerDNS silme, çiftin yerel kanıt adresi; PowerDNS katalog kimliği de onu kullanır) ve açılıştaki kurtarmaya hizmet eder: sunucunun genel adreslerinden, var olan sırayla, `named` ya da `pdns_server` hizmetinin 53 numaralı portta hem UDP hem TCP için bağlı olduğu ilki (tam adres ya da joker), dinleyen soketlerden okunur, asla bir sorguyla değil; 53 numaralı porttaki başka soketler atlanır, DNS hizmetinin okunamayan bir satırı hatadır, geri döngü, bağlantı yerel ve belirtilmemiş adreslere asla sorulmaz ve kanıtlar önceki kadar sıkıdır. Böyle bir adres yoksa PowerDNS V3 ve BIND bölge eşitlemeleri hiçbir değişiklikten önce yeni `dns_not_listening` nedeniyle reddeder (karşılanmamış bir önkoşul, hiçbir şey bekletilmez, EN ve TR sözlerle). alpha.163'te zaten bekleyen bir sunucu, beklerken güncellemeyi başlatamaz; notlar sahibine dört kısa komut verir. Zamanlanmış görevler: `@` ile yazılan bir zaman ve boş ya da yalnız boşluktan oluşan bir komut, panelde ve ajanda `internal/sitecron` içindeki tek kuralla, 400 ve anlaşılır bir cümleyle reddedilir (`CRON_SCHEDULE_UNSUPPORTED`, `CRON_COMMAND_EMPTY`); hiçbir şey kaydedilmez; görev dosyasında zaten bulunan satırlar değiştirilmez (boş bir satır çalışmayan satırlar arasında gösterilmeye devam eder, ötekiler çalışmayı sürdürür). Hesabım: bir müşterinin ya da bayinin uzak API'nin kapalı olduğunu söyleyen satırı yalnız etkin bir jetonla; sözler değişmedi. Risk özetinin özeti değişmez. Sürüm sırası 163 → 164; şema 82 kalır (geçiş yok, yeni ayar satırı yok). İlk yükleme yolu: 358,30 KiB ham, 111,26 KiB gzip (tavan yükseltilmedi). Hâlâ açık: yardımcının kendi `dns_not_listening` reddi ve bu derlemede bekletilen bir değişikliğin yardımcının açılışında kurtulması yalnız testlerle kanıtlıdır; bekleyen bir sunucu beklerken güncellemeyi başlatamaz; sahibin `@reboot` satırı henüz zamanlanmamış bir görev olarak gösterilir; Ubuntu 24.04'te çıkarılmış bir `IPAddressDeny=` satırına tabi kalan birim (alpha.163'ün bilinen sınırı) değişmedi; alpha.153 ile alpha.163 arasının kalan riskleri sürer. Laboratuvar denetimi: son derleme 11 Aralık 2026'da PowerDNS'li Debian 13 ve BIND'li Ubuntu 24.04'te, ikisinde de VPN DNS hizmetinden sonra kurulmuş ve alpha.163'ten güncellenerek, durdurucu bir hata olmadan denendi; tamamlanmış bir güncellemeden sonra alpha.163'e dönüş ve Arch Linux denenmedi (sürüm notlarının "Laboratuvarda denenenler" bölümü). **Hiçbir P0 işi kapanmadı ya da ilerlemedi.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.164.tr.md). | Yayımlandı |
| 88 | `v0.1.0-alpha.165` sürüm incelemesi. **Yayımlandı, 12 Aralık 2026 (sürüm commit'i `c363fddcd`; ön sürüm 06:26:11Z; portal yaklaşık 06:29Z, dış denetim 27/27).** Yayımlanmış alpha.164 üzerine tek başına çıkan bir güvenlik düzeltmesi; `security/vpn-rules-guard` dalından açılan sürüm PR'ı #439. `nftables.service` hizmetinin yeniden başlatılması, yeniden yüklenmesi ya da durdurulması veya `nft flush ruleset`, `wg0` eşleriyle birlikte açık kalırken `inet celikpanel_vpn` tablosunu siliyordu ve VPN yeniden başlatılana kadar onu hiçbir şey geri koymuyordu. VPN'in kendi koruyucusu, `/usr/local/libexec/celikpanel-vpn-guard` (sh) ile `celikpanel-vpn-guard.service` ve `celikpanel-vpn-guard.timer` (açılıştan 20 sn sonra, sonra her 30 sn), Ajan tarafından root'a ait mühürlü yönetimli dosyalar olarak yazılır ve panel olmadan çalışır: `wg0` açıkken ve değişmiyorken sınırın üç zinciri yalnız hepsi gittiğinde, betiğin CelikPanel'in `PreUp` süzgeç satırının kendi kopyasıyla ve yalnız yapılandırmanın `[Interface]` bölümü o satırı bayt bayt tutuyorken geri konur; adres çevirme kuralı yalnız sınır geri konup geri okunduktan hemen sonra ya da yüklü bir sınırın yanında hâlâ borçluyken; sınırın satırı yoksa hiçbir şey geri konmaz; kısmi bir değişiklik bırakılır; her geri koyuş ve bulgunun her değişikliği günlüğe bir kez yazılır; dosyadan okunan hiçbir şey değerlendirilmez ve dosya asla yazılmaz. Panelin her açılışından sonraki süzgeç adımı (genellikle yaklaşık on dakika içinde) ve bir VPN kurulumunun sonu koruyucuyu bir kez yerine koyar; sahibin değiştirdiği ya da kaldırdığı bir koruyucu dosyası ve sahibin kapattığı bir zamanlayıcı olduğu gibi bırakılır; WireGuard bileşenini kaldırmak koruyucunun değişmemiş dosyalarını da kaldırır. Şu anki sorunlar "kurallar yüklü değil" satırını yeni salt-okur `Agent.VPNRulesGuardV1` ile okunan koruyucu durumuna göre sözlendirir (açık, yapamadı, bıraktı, yerinde değil, yerine konuyor, kapalı, kaldırılmış, değiştirilmiş, kaydı kayıp) ve satır durdukça iki dakika içinde yeniden bakar; düğme yok. Sürüm sırası 164 → 165; şema 82 kalır (geçiş yok). Hâlâ açık: bir silinmeden sonra en çok yaklaşık 30 saniyelik (artı birkaç saniye) bir aralık; sahibin sınırın satırını kaldırdığı ya da değiştirdiği yerde bir silinme, VPN yeniden başlatılana kadar cihazları sınırsız (ve internetsiz) bırakır ve Şu anki sorunlar bunun için bir satır göstermez; firewalld, ufw, `netfilter-persistent` ve nftables paketinin yeniden kurulması denenmedi; uyarı e-postalarının metinleri gerçek bir sistemde görülmedi; alpha.153 ile alpha.164 arasının kalan riskleri sürer. Laboratuvar denetimi: daha önceki bir derleme 11 ve 12 Aralık 2026'da Debian 13 ve Ubuntu 24.04'te iki durdurucu hata buldu, ikinci düzeltme turunda düzeltildi; son derleme 12 Aralık 2026'da PowerDNS'li Debian 13 ve BIND'li Ubuntu 24.04'te, VPN kurulu ve cihazlar bağlıyken alpha.164'ten güncellenerek, durdurucu bir hata olmadan denendi; alpha.163'ten güncelleme, tamamlanmış bir güncellemeden sonra alpha.164'e dönüş ve Arch Linux denenmedi (sürüm notlarının "Laboratuvarda denenenler" bölümü). **Hiçbir P0 işi kapanmadı ya da ilerlemedi.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.165.tr.md). | Yayımlandı |
| 89 | `v0.1.0-alpha.166` sürüm incelemesi. **Yayımlandı, 12 Aralık 2026 (sürüm commit'i `98363c049`; ön sürüm 13:52:00Z; portal yaklaşık 13:55Z, dış denetim 27/27).** Yayımlanmış alpha.165 üzerine bir düzeltme getiren küçük bir sürüm; `fix/recovery-page-returns` dalından açılan sürüm PR'ı #441 (CP-2026-78 numaralı sorun). Tarayıcının kopan bağlantı için sakladığı sayfa (`web/recovery-offline.html`, `web/src/offline/`) hemen "Panel bağlantısına ulaşılamıyor" diyor, SSH komutları veriyor ve panel yanıt verdiği hâlde "Paneli aç" düğmesine basılana kadar böyle kalıyordu. Artık bir seferde tek bir durum gösterir: ilk iki dakikası boyunca bir bekleme (bu tarayıcının güncelleme kaydı 30 dakikadan yeni ve gelecekte olmayan bir başlangıç taşıyorken "Panel yeniden başlıyor", yoksa "Panel bekleniyor"; dönen bir işaret, komut yok, düğme yok, 3 saniyede bir denetim); iki dakika yanıt gelmezse önceki yardım ve sahibin salt-okur komutları (15 saniyede bir denetim); bir yanıt sayfayı iki durumda da panele kendiliğinden döndürür, bir sekmede iki dakika içinde en çok iki kez (sekmenin oturum deposunda sayılır, yalnız sayı olarak geri okunur); bu süre içinde üçüncü bir yanıt ya da yazılamayan bir depo, yalnız "Panel yeniden yanıt veriyor" başlığını ve "Paneli aç" düğmesini gösterir. Arka plandaki bir sekme sormayı sürdürür ve döner; yeniden gösterilen bir sekme iki dakikayı yeniden başlatır ve hemen sorar. Neyin panelin yanıtı sayıldığı kuralı değişmedi ve `web/src/lib/panelAnswer.ts` içinde ortaktır; sayfanın denetimi yine kimlik bilgisi göndermez. Uygulamanın, bir bölümü yüklenemediğinde yaptığı kendi yeniden yüklemesi (`main.tsx`, `UpdateReloadNotice`) artık yeniden yüklemeden önce aynı yanıtı bekler. Sayfa bir güncellemenin sonucunu asla söylemez ve hiçbir işlem başlatmaz. Yalnız panelin web dosyaları değişir (panelin ve yardımcısının programlarında değişiklik yok). Sürüm sırası 165 → 166; şema 82 kalır (geçiş yok). İlk yükleme yolu: 358,89 KiB ham, 111,60 KiB gzip (tavan yükseltilmedi). Hâlâ açık: bu sürüme güncelleme, önceki sayfayı saklayan bir tarayıcıda hâlâ o sayfayla karşılaşır; "Panel yeniden başlıyor", bu tarayıcı bir güncelleme başlattıktan sonra 30 dakika boyunca, panel başka bir nedenle yanıt vermeyi bıraktığında da gösterilir; sayfanın sekme için hiçbir şey saklamasına izin vermeyen bir tarayıcı kendiliğinden dönmek yerine "Paneli aç" düğmesini gösterir; panel, 60 dakika boyunca tıklama ya da tuşa basma olmazsa yöneticinin oturumunu kapatır (bir ayar), uzun bir işlemi izlemek kullanım sayılmaz ve öncesinde hiçbir uyarı gösterilmez; alpha.153 ile alpha.165 arasının kalan riskleri sürer. Laboratuvar denetimi: son derleme 12 Aralık 2026'da Debian 13 ve Ubuntu 24.04'te, tarayıcı güncelleme ekranında bırakılarak panelin güncelleme ekranından alpha.165'ten iki kez güncellenerek, durdurucu bir hata olmadan denendi; bu sürüme güncelleme sırasında önceki sayfa (görünmedi), iki dakika içinde üçüncü bir dönüş, sekme için hiçbir şey saklamayan bir tarayıcı, başarısız olan bir güncelleme ve Arch Linux denenmedi (sürüm notlarının "Laboratuvarda denenenler" bölümü). **Hiçbir P0 işi kapanmadı ya da ilerlemedi.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.166.tr.md). | Yayımlandı |
| 90 | `v0.1.0-alpha.167` sürüm incelemesi. **Yayımlandı, 12 Aralık 2026 (sürüm commit'i `30e013267`; ön sürüm 20:57:38Z; portal yaklaşık 21:01Z, dış denetim 27/27).** Yayımlanmış alpha.166 üzerine veritabanı aracının görünmeyen bir bölümünü daha taşıyan bir sürüm; `release/alpha167-dbtool-door` dalından açılan, PR #433'ün (`dbmanager/s2b-door`, kapı) ve PR #437'nin (`dbmanager/s2d-mail-port`, posta portu engeli ve kapının 3. ve 4. düzeltme turları) yerini alan sürüm PR'ı #444; D-050, `docs/DBMANAGER-JOIN-DESIGN.md` B, C ve D bölümleri. Kapı: 1925 numaralı portta kendine ait bir TLS dinleyicisi, geçiş izni yolu, hedef işlevi, aracın denetim soketine kayıt, pencere başına tek saat, 30 saniyede bir tarama, her yazıcıdan hemen sonraki bitişler, doğrulanan bitişler ve güvenlik durdurması, başlangıçta her örneğin durdurulması ve panelin çıkışında sınırlı durdurma, kimin ne yapacağını ve sonraki adımı söyleyen durumlar. Yalnız aracın ekranlarını taşıyan bir derlemede, HTTPS'te, araç kuruluyken ve port boşken bağlanır; bu derleme ne ekranları ne de programı taşır, bu yüzden her sunucuda kapı kapalı kalır (`DBM_NO_SCREENS`), panel araç için yardımcıya hiçbir çağrı yapmaz, 1925'te hiçbir şey dinlemez, güvenlik duvarı açılmaz ve panelin politikası portu anmaz; yardımcının aracın birimlerini yazma isteklerinin her biri hiçbir şeyin yazılmadığını söyler (`DBM_NOT_CARRIED`). Hiçbir şey sunulmaz. 1925 numaralı port, 1924'ün ayrıldığı yerlerde ayrılır: panelin portu ve bir Node.js sitesinin portu olarak reddedilir (onda kayıtlı bir site onu korur) ve site erişim tablosu, panelin açılışından yaklaşık dört dakika sonraki erişim adımından itibaren sitelerin programlarını onda reddeder. PostgreSQL'in onlara ağ verdiği yerde aracın örnekleri sitelerin SMTP engeline bağlıdır: hizmet şablonu program türünün çıkış satırlarını taşır, kum havuzu yardımcısı ve bekçi tam olarak `/celikpanel_dbmanager.slice` içindeki `celikpanel-dbmanager@<N>.service` birimini kabul eder, engelin üç yanıtı (tutar, tutamaz, bilinmiyor) ayrı tutulur ve engeli tutamayan bir sunucuda araç PostgreSQL veritabanları için açılmaz (`DBM_NO_MAIL_BLOCK`); aracın kendi birimi ayrıca `@privileged`, `@resources` ve `@clock` gruplarını reddeder ve başka hiçbir türün çıktısı değişmez. İki PHP veritabanı aracı değişmedi. Yardımcının araç kaydı biçimini korur; motor girdisi eklemeli bir `closed` alanı kazanır. Risk özetinin özeti değişmez. Sürüm sırası 166 → 167; şema 82 kalır (geçiş yok). İlk yükleme yolu: 358,89 KiB ham, 111,60 KiB gzip (tavan yükseltilmedi). Hâlâ açık: sunucunun kendisindeki başka bir hizmeti 1925 numaralı portta kullanan bir sitenin programı güncellemeden sonra reddedilir; kapı gerçek sistemlerde yalnız aracın programını ve ekranlarını taşıyan, laboratuvara özel bir derlemeyle denendi ve aracın kurulu olmasını gerektiren gerçek sistem maddeleri açık kalır; alpha.153 ile alpha.166 arasının kalan riskleri sürer. Laboratuvar denetimi: son derleme 12 Aralık 2026'da birbirine bağlı Debian 13 ve Ubuntu 24.04'te, panelin güncelleme ekranından alpha.166'dan güncellenerek, durdurucu bir hata olmadan denendi; iki PHP veritabanı aracında oturum açmak, başarısız olan bir güncelleme, 1925 numaralı portu zaten kullanan bir site, başka bir sunucuya bağlı olmayan bir sunucu, sunucu sahibinin posta engelinin dosyalarında kendi yaptığı değişiklik ve Arch Linux denenmedi (sürüm notlarının "Laboratuvarda denenenler" bölümü). **Hiçbir P0 işi kapanmadı ya da ilerlemedi.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.167.tr.md). | Yayımlandı |
| 91 | `v0.1.0-alpha.168` sürüm incelemesi. **Yayımlandı, 13 Aralık 2026 (sürüm commit'i `b6d7293b6`; ön sürüm 00:00:25Z; portal yaklaşık 00:04Z, dış denetim 27/27).** Yayımlanmış alpha.167 üzerine veritabanı aracının programını ve ekranlarını taşıyan bir sürüm; `release/alpha168-dbtool-delivery` dalından açılan, PR #442'nin (`dbmanager/s2a-delivery`) yerini alan sürüm PR'ı #445; D-050, `docs/DBMANAGER-JOIN-DESIGN.md` E bölümü. Her sürüm CelikDBManager `v0.1.0-beta.1` ile derlenir: `make dist`, `deploy/dbmanager/PIN` içinde adı geçen sürümü aracın açık anahtarıyla (`deploy/dbmanager/signing-key.pem`) kendi doğrulayıcımız `internal/dbmanagerrelease` ile denetler (yalnız Go standart kitaplığı: imza, manifest, arşiv, her girdinin yolu, türü ve kipi, programın sağlama değeri ve durağan bir linux/amd64 ELF), programı `bin/celikdbmanager` (0755) olarak ve `third-party/celikdbmanager/` klasörünü (`LICENSE`, `RELEASE`, `SOURCE`, `THIRD-PARTY-NOTICES`) yerleştirir, ekranları değiştirmeden panele gömer, paneli ve Ajanı `celikpanel_dbmanager_carried` etiketiyle derler ve ikisinin de onu aldığını kanıtlar; paketleme yarısı `dist-assemble`, adı verilmeyen bir çağıranı reddeder. `make dbmanager-fetch` dosyaları bu deponun kendi `carried-celikdbmanager-v0.1.0-beta.1` sürümünden arşivin sağlama değeriyle adlandırılan bir önbelleğe alır ya da `DBM_FILES` bir klasör gösterir; kurulumda ya da güncellemede hiçbir şey indirilmez; `make build`, birim testleri ve kaynaktan kurulum hiçbirini taşımaz. Hiçbir şey sunulmaz: aracı taşıyan, HTTPS'teki bir panel açılışında Ajandan aracın her örneğini durdurmasını ister (`DBManager.StopInstances`, başarılı olana kadar yinelenir) ve 30 saniyede bir durumunu okur (`DBManager.State`); ikisi de hiçbir şey yazmaz, araç "kurulu değil" okunur, kapı kapalı kalır, 1925'e hiçbir şey bağlanmaz ve panelin politikası kapının kökenini yalnız kapı dinlerken anar. Yeni kurulum programı doğrulanmış hazır bir sürümden yerleştirir (root, 0755) ve yolunda bir klasörü ya da bağlantıyı reddeder; hazır güncelleme onu 0755 olarak hazırlar; kurtarma yayımının bin kaynağı sabit `celikdbmanager` yuvasını kazanır; `update.sh`, `rollback.sh` ve iki bekleyen tamamlayıcı onu denetler; bir geri dönüş anlık görüntünün bin ağacını tam olarak geri koyar. Ajanın yerel uyumluluk bildiriminin üreticisi tam olarak taşıma etiketini kabul eder. `NOTICE` ve `LICENSE` 3. bölüm taşınan aracı anar; lisansın sürüm numarası değişmedi. Saklanan her kopya ve hazırlanan her sürüm yaklaşık 16,7 MB büyür. Laboratuvar çiftinin derleme betiği taşıma etiketini korur. Hiçbir kayıt biçimi değişmez. Sürüm sırası 167 → 168; şema 82 kalır (geçiş yok). İlk yükleme yolu: 358,89 KiB ham, 111,60 KiB gzip (tavan yükseltilmedi). Hâlâ açık: kaynaktan kurulmuş bir sunucu, yayımlanmış bir sürüme güncellenene kadar ne programı ne de ekranları taşır; araç açıldıktan sonra yapılan bir geri dönüş ve panelin açılışta Ajana yaptığı istekler (başarılı olduklarında hiçbir şey yazılmaz) gerçek sistemde denenmedi; teslimin laboratuvarda koşulmayan gerçek sistem maddeleri (tamamlanmış bir güncellemeden sonra geri dönüş, panel ve Ajan durmuşken kurtarma alıştırması, indirme sırasında kesinti, kendiliğinden geri dönüşün ortasında yeniden başlatma, malzeme adımında çökmeden sonra kurtarma takımı, sonraki bir güncellemeden önce elle kaldırılan ya da değiştirilen program) açık kalır; alpha.153 ile alpha.167 arasının kalan riskleri sürer. Laboratuvar denetimi: son derleme 12 Aralık 2026'da birbirine bağlı Debian 13 ve Ubuntu 24.04'te, panelin güncelleme ekranından alpha.167'den güncellenerek, ve yeni kurulan bir Debian 13 sunucusunda, durdurucu bir hata olmadan denendi; kaynaktan kurulmuş bir sunucu, araç açıldıktan sonra yapılan bir geri dönüş, panelin açılışta yardımcısına yaptığı istekler ve Arch Linux denenmedi (sürüm notlarının "Laboratuvarda denenenler" bölümü). **Hiçbir P0 işi kapanmadı ya da ilerlemedi.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.168.tr.md). | Yayımlandı |
| 92 | `v0.1.0-alpha.169` sürüm incelemesi. **Yayımlandı, 15 Aralık 2026 (sürüm commit'i `406e82f0d`; ön sürüm 09:48:48Z; portal yaklaşık 09:52Z, dış denetim 27/27).** Yeni kurulmuş sunucular için bir sürüm; `release/alpha169-beta1` dalından açılan, PR #448'in (`dbmanager/s3`, veritabanı aracının açılması ve kullanılması), PR #449'un (`beta1/applications`, Uygulamalar ve sitenin sayfası), PR #451'in (`beta1/login-roots`, bir sitenin diğer girişlerinin klasörleri) ve PR #450'nin (`beta1/start-folder`, başlangıç klasörü ve bir sitenin gerçek klasörü) yerini alan ve onları bu sırayla tek dalda birleştiren sürüm PR'ı #452; D-050, `docs/DBMANAGER-JOIN-DESIGN.md`. Veritabanı aracı: sunucunun yöneticisi taşınan CelikDBManager `v0.1.0-beta.3` sürümünü (sürüm derlenirken `deploy/dbmanager/PIN` sabitine göre doğrulanır) Bileşenler'den ya da bir aboneliğin Veritabanları bölümünden açar; her veritabanında, aracı yeni bir sekmede o veritabanının kullanıcısıyla oturumu açılmış olarak açan bir Aç düğmesi vardır; parolasını panelin saklamadığı bir veritabanı kullanıcısı güncel parolasını girebilir, parola yalnız veritabanı onu kabul ettiğinde saklanır (kullanıcı başına bir seferde bir denetim, sınırlı sayıda ret); araca ulaştıktan sonra yanıtı geri gelmeyen bir istek "yapılmadı" diye değil, "bilinmiyor" diye söylenir; 1925 numaralı port yalnız bir kişi aracı açtığında ya da "1925 portuna izin ver" düğmesine bastığında açılır ve kapının kendi adımı onu yalnız CelikPanel'in kurallarından tek fark o iken kaldırır; sunucu sahibinin aracın birimlerindeki, zararsızlar için adı konmuş kısa listede olmayan bir ayarı aracın korumasını düşürmek olarak okunur ve sahibin dosyası korunur; MariaDB ya da PostgreSQL kuran yeni bir sunucunun ilk kurulumu aracı açar, bu kurulum bir kez durup sürdürüldüğünde de; bir güncelleme hiçbir şeyi açmaz ve hiçbir porta izin vermez. İki PHP veritabanı aracı artık yeni kurulmaz; birinin kurulu olduğu yerde çalışmayı sürdürür ve onu yalnız yönetici kaldırır. Uygulamalar, bir alan adında Site'nin hemen ardından gelen kendi bölümüdür: statik dosyalar için oluşturulup sonra PHP'ye çevrilen bir site, yalnız CelikPanel'in karşılama sayfasını tutarken bir uygulama alabilir, kurucunun retleri sade sözlerle söylenir ve biten bir kurulum hazırlık klasörü bırakmaz; sitenin sayfasında PHP ayarları sürümü ve beş sınırı görünür tutar, yönlendirmeler ve korunan klasörler önce listelerini gösterir ve bir alan adının silinmesi sunucunun neyi kendiliğinden bitirdiğini ve bir denemenin ne zaman başarısız olduğunu söyler (“Bu silme işlemini tekrar dene”). Bir sitenin klasörü `/var/www/celikpanel/sites/<alan-adı>` olur; CelikPanel siteyi oluştururken klasörü işaretler ve site üzerindeki her adımdan önce bu işareti kanıtlar; bekleyen bir adım harekete geçmeden önce siteyi yeniden okur; SFTP, FTP ve komut satırı siteyi alan adıyla gösterir, her hesap kendi kökünün içine kapatılır ve hiçbir ekran bir site ya da abonelik numarasını klasör olarak göstermez; bir silme, yavaş adımlarından önce sitenin oturum açmasını kapatır, sitenin çalışan bir adımının arkasında asla beklemez ve işareti olmayan bir klasörü reddeder; SSH sunucusunun reddettiği bir dosya erişimi değişikliği hesabı olduğu gibi bırakır. Bir sitenin diğer FTP ve SFTP girişlerinin klasörleri (`/run/celikpanel-ftp`) sitenin kum havuzundaki her programından, zamanlanmış görevinden, uygulamasından ve PHP hizmetinden gizlenir ve kanıt bu gizli yolu taşımayan bir birimi reddeder; sitenin klasörünün yerine yenisini koyan bir adımdan sonra her giriş kendiliğinden yeni klasöre bağlanır. Daha önceki bir sürümle kurulmuş bir sunucu, güncelleme tarafından hiçbir şey değişmeden reddedilir (`update_preflight_refused`, `site_layout` adımı); `install.sh` ve kurulum komutu da onda hiçbir şeyi değiştirmez; hiçbir şey dönüştürülmez. Sürüm sırası 168 → 169; şema 82 kalır (geçiş yok); görev biriminin oluşturma sürümü 3 olur. İlk yükleme yolu: 111,75 KiB gzip (tavan yükseltilmedi). Hâlâ açık: sürüm PR'ının açık kabul maddeleri; açık bırakılan bir araç sayfasına aracın kapatıldığı söylenmez; Uygulamalar'dan kurulan WordPress'in Kaldır düğmesi yoktur; girişlerin klasörü yokken başlayan bir zamanlanmış görev, o çalışma sırasında oluşturulan bir girişi gizlemez; son adımları meşgul bir sunucuya denk gelen bir silme “Bu silme işlemini tekrar dene” düğmesini bekler; sürdürülen tek sunuculu bir kurulum eşleşen bir sunucuyu sorar; alpha.153 ile alpha.168 arasının kalan riskleri sürer. Laboratuvar denetimi: 14 ve 15 Aralık 2026'da gerçek sistemlerde iki deneme, yeni kurulmuş ve birbirine bağlanmış Debian 13 ve Ubuntu 24.04 sunucularında ve tek sunucu olarak kurulan yeni kurulmuş üçüncü bir Debian 13 sunucusunda; ilki bir durdurucu hata buldu (bir sitenin zamanlanmış görevi sitenin diğer girişlerinin klasörlerini okuyabiliyordu), bu hata bir düzeltme turunda giderildi ve yeniden denetim durdurucu bir hata bulmadı; alpha.168'den bir güncelleme reddedildi ve hiçbir şeyi değiştirmedi; uzak bir yedek hedefi, Firefox, Türkçede bayi ve ekip üyesi ve Arch Linux denenmedi (sürüm notlarının "Laboratuvarda denenenler" bölümü). **Hiçbir P0 işi kapanmadı; P0.1 açık kalır.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.169.tr.md). | Yayımlandı |
| 93 | `v0.1.0-alpha.170` sürüm incelemesi. **Yayımlandı, 15 Aralık 2026 (sürüm commit'i `e396b5219`; ön sürüm 14:42:29Z; portal yaklaşık 16:43Z, dış denetim 27/27).** Yayımlanmış alpha.169 üzerine CelikPanel'in kendi sunucuları için bir sürüm; `release/alpha170-own-licence` dalından açılan sürüm PR'ı #454; D-047, 15 Aralık 2026 tarihli değişiklik. Lisans hizmetini çalıştıran sunucu da dahil bir sunucu, bir operatör lisansıyla çalışabilir: root'un yerleştirdiği (`root:celikpanel`, 0640) ve panelin yalnız okuduğu `/etc/celikpanel/operator-license.json` dosyası; bir bağlantı izlenmeden açılır, yalnız sahibi root olan, grubun ya da başkalarının yazamadığı, en çok 8 KiB'lık sıradan bir dosya olarak kabul edilir; kapalı `celikpanel-operator-license-v1` alanlarını taşıyan bir `{"payload","signature"}` zarfıdır ve ikinci bir anahtarla (`PublicKeyHex` yanında `OperatorPublicKeyHex`; lisans hizmetinin imzalı kaydı hiçbir zaman operatör lisansı olarak doğrulanmaz, tersi de olmaz) `/etc/machine-id` dosyasından gelen tek bir sunucu kimliği için, en çok 366 günlüğüne Ed25519 ile imzalanır. Geçerli olduğu sürece panel açıktır (`active`, `operator` türü, lisans sayfasında sahibi ve bitiş tarihi) ve lisans hizmetine hiç bağlanmaz: denetim yok, yeniden deneme yok, "Tekrar kontrol et" cevabını dosyadan verir, bir etkinleştirme reddedilir ve `license.json` ne karar için okunur ne de yazılır. Bitişten otuz gün önce lisans sayfası ve ana sayfa yeni bir dosya ister; bitişten sonra panel, sıradan bir lisans onu açmıyorsa süresi biten bir lisans gibi kapalıdır ve bir lisans anahtarı girilebilir; sunucunun saatinden sonraki bir tarihle imzalanmış bir dosya ya da geri alınan bir saat `clock_behind` nedeniyle `verification_unavailable` verir ve "Tekrar kontrol et", yalnız saati ileri gittiği için kapanıp saati düzeltilmiş bir paneli açar. Kabul edilmeyen bir dosya hiçbir şeyi açmaz ve hiçbir şeyi kapatmaz: lisans tam dosya yokmuş gibi değerlendirilir ve yalnız yönetici, nedeni ve sonraki adımı söyleyen tek bir cümle görür. Dosyayı kaldırmak bir sonraki istekte sıradan lisansı geri getirir. İmzalama aracı `cmd/operator-licence` (`new-key`, `sign`, `public`, `--show`) anahtarı tutan kişinin kendi bilgisayarında çalışır ve bir CelikPanel sunucusunda başlamayı reddeder; gizli yarı yalnız bir parolayla mühürlü olarak saklanır (argon2id, AES-256-GCM); `sign` bir dosyayı imzalayan saatten beş dakika önceye tarihler ve onu yerleştiren bloğu yazdırır. `make dist` önce sabitlenmiş operatör anahtarını denetler ve o boş ya da kullanılamazken sürüm derlemeyi reddeder; sürüm bekçisi imzalama aracını taşıyan bir ağacı reddeder. Müşterilerin lisansları, yetkiler ve barındırılan hizmetler değişmez; bir güncelleme hiçbir lisans dosyası yerleştirmez. Sürüm sırası 169 → 170; şema 82 kalır (geçiş yok). İlk yükleme yolu: 111,75 KiB gzip (tavan yükseltilmedi). Etkilenen: erişim kapısı (P0.2, erişim ve doğru durum) ve kalıcı lisans kanıtı; kurtarma: dosyayı kaldırmak ya da alpha.169'a dönüş, bir sonraki istekte sıradan lisans yolunu geri getirir. Hâlâ açık: dosya sunucunun makine kimliğine bağlıdır (yeniden kurulan bir sistem ya da `/etc/machine-id` dosyasındaki bir değişiklik yeni bir dosya gerektirir); panel dururken geri alınan bir saat yalnız dosyanın imzalandığı andan on dakikadan fazla önceye düşüyorsa fark edilir; alpha.153 ile alpha.169 arasının kalan riskleri sürer. Laboratuvar denetimi: yok; Linux'ta ve imzalama aracı için ayrıca Windows'ta testlerle denetlendi (her yeni güvenlik testi, denetimi çıkarıldığında başarısız olurken görüldü; aracın terminal istemi bir Windows konsolunda bir deneme düzeneğiyle denetlendi); yayımlanmadan önce gerçek sistemlerde çalıştırılmadı; Arch Linux denenmedi (sürüm notlarının "Testlerle denetlendi" bölümü). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-alpha.170.tr.md). | Yayımlandı |
| 94 | `v0.1.0-beta.1` sürüm incelemesi. **Yayımlandı, 18 Aralık 2026 (sürüm commit'i `82ea7e35c`; ön sürüm 04:21:58Z; portal yaklaşık 04:28Z, dış denetim 27/27).** İlk beta; yayımlanmış alpha.170 üzerine sıradan bir güncelleme; `release/beta1` dalından açılan sürüm PR'ı #475, PR #456 ile #471 arasını, #474'ü, #476 ile #492 arasını (yayın kaydı #455 hariç) taşır. Bir sitenin kendi kodunun gördüğü sitenin kendisidir: programlar, sitenin kendi PHP hizmeti, araç adımları ve zamanlanmış işler için tek bir gizli yollar listesi; her site hesabına kendi hesap dosyası; yalnız kendi süreçleri; systemd'nin uyguladığı yerde işler için özel bir `/tmp` ve port yok; sitelerin klasörlerinin, girişlerinin ve dosya erişimi görünümlerinin altına bağlandığı üç klasör (`/run/celikpanel-sandbox`, `/run/celikpanel-ftp`, `/var/www/celikpanel/access`) kendi başına bağlama noktasıdır ve her site biriminde ve işinde gizlidir; Agent'ın bir sitenin hesabıyla çalıştırdığı işler (veritabanı içe aktarma, geri yükleme, kopyalama ya da taşıma, uygulama kurulum adımları, PHP'nin kendi denetimleri) sitenin diliminde geçici bir kapsamda (IP ağı yok, sitenin sınırları, kendi bağlama ad alanında bir işin görünümü, geri okunur, `NoNewPrivileges`) tek bir adımdan geçer; adım yapamadığını ya da kanıtlayamadığını türüyle reddeder; MariaDB istemcisine geçici klasör ve düzenleyici verilmez (#466). Bir Node.js indirmesi yalnız sağlama listesindeki yayıncı imzası sabitlenmiş bir anahtarla doğrulandığında kurulur (D-054; 20 çizgisi artık sunulmaz) (#462). Ubuntu 26.04 LTS, dağıtımın PHP 8.5 ve PostgreSQL 18 paketleriyle (#460), 24.04'teki gibi üretici depolarıyla (#478) ve 24.04'ün rollerinde PowerDNS ile (#481) desteklenir; orada ilk kurulumun kendi DNS sunucusu BIND'dir. Yeni bir sunucu postasını imzalar: OpenDKIM paketinin dokunulmamış dosyası değiştirilir ve `.package-original` olarak saklanır (#459); aynı kanıt vsftpd'nin paket dosyalarını da kapsar (#471). Tek sunucunun ilk kurulumu: doğru cümleler, çalışan bir DNS adımı, sertifika duruşunun gerçek nedeni, bir rolün yerini tutan program (#458); bir sitenin sertifikası sunucunun kendi adlarını dışarıda bırakır ve `/etc/ssh` altındaki dosya `root:root` olur (#461); sabitlenmiş çizginin en yeni imzalı Roundcube'u (#457); bekleyen işlemler, güncellemenin paket tutucusu, disk bildirimleri ve işlerde yüzde işareti (#468); güncellemenin veritabanı denetimleri okunurken değişen bir veritabanını yeniden okur, doğrulanmış bir geri dönüş kendi çalışma biriminin başarısız işaretini temizler, ulaşılamayan bir sürüm sunucusu böyle anılır (#469); günlük ClamAV tek seferlik güncelleyicisi güncelleyici hizmetin yanında kapatılır (#467); ilk gün düzeltmeleri (#465); katalog sabitlemeleri (#464); operatör lisans aracının anahtarı programın yanında (#456); yalnız deneme düzeneği (#463, #470). Bunlardan sonra: bir adım yalnız bir işin soket türlerini açar (#474) ve bir sitenin kodu io_uring kullanamaz (#476); ClamAV güncelleyici hizmeti açılışta artık düşmez (#477); bir site hesabının SSH ve SFTP oturumları bir `user-<uid>.slice` ek dosyasıyla sitenin sınırları içinde çalışır (#479); sitenin bellek sınırının durdurduğu bir MariaDB içe aktarması ya da geri yüklemesi bunu tek bir cümleyle söyler (#480); imzalı bir PowerDNS bölgesi değiştirilebilir ve silinebilir kalır, yönetilen ek dosya `gsqlite3-pragma-journal-mode=DELETE` satırını yazar; alpha.170'in kurduğu bir PowerDNS'te bu satır yoktur (#484); ilk gerçek sistem denemesinden sekiz düzeltme (#483); çalışan bir site biriminin kendi hesap dosyaları bir hesap değişikliğinden sonra yeniden bağlanır, sunucunun dosyalarından yalnız onarımın kendi bağlamasını kaldıran bir ağla (#482); alpha.170'in PowerDNS ek dosyası güncellemeden sonra yönetilen bir biçim olarak kalır (#485); paketin FTP sunucusunu devralan her yol FTP'nin portlarını açar ve bir alt alan adının başarısız DNS adımı onu neyin bitireceğini söyler (#486); tek bir Ubuntu 26.04 sunucusunun ilk kurulumu PowerDNS'i sunucunun kendi DNS sunucusu olarak, Ubuntu'nun kendi arşivinin 5.0 dizisi yapısıyla sunar (#487, D-028'in 17 Aralık 2026 değişikliği); sistem hesabı olmayan bir alan adı (yalnız DNS ya da silinmekte olan) artık erişim tablosunun dışında diye anılmaz, onun için bulunan bir hesap tabloda kalır (#488); tamamlanmış bir DNS sunucusu değişikliğinin son adımı (güvenlik duvarında DNS portu, bileşen denetimi) meşgul bir sunucudan sonra kendiliğinden yeniden çalışır, yeni bir değişiklik sunucu hatası yerine bu gerekçeyle reddedilir ve silinmiş bir bölgenin makbuzu PowerDNS'ten BIND'a geçişi artık engellemez (#489); nedeni CelikPanel'in bakmamış olması olan bir Şu anki sorunlar satırı bunu söyler (#490); dosya erişimi klasörü hiç oluşturulmamış bir sunucuda site silme artık durmaz (#491); sunucuya ulaşan bir ilk kurulum başlatması, sayfa beklemeyi bıraksa da tek bir başlatma olarak sonuna kadar çalışır (#492). Değişiklik listesi `v0.1.0-beta.N` ve `v0.1.0-rc.N` adlarını kabul eder ve alfalardan sonra sıralar. Sürüm sırası 170 → 171; şema 82 kalır (geçiş yok). İlk yükleme yolu: 111,83 KiB gzip (tavan yükseltilmedi). Laboratuvar denetimi: 17 ve 18 Aralık 2026'da gerçek sistemlerde üç deneme, Debian 13 ve Ubuntu 26.04.1, üçüncüsü bu sürümün koduyla (sürüm notlarının "Laboratuvarda denenenler" bölümü); iki sunuculu çift, canlı lisans hizmeti ve Arch Linux denenmedi. Etkilenen: yerel hizmet sahipliği ve site birimlerinin kalıcı kanıtı (P0.5), güncelleme yolu (P0.1); kurtarma: alpha.170'e dönüş sıradan geri dönüştür; üç bağlama noktası `/var/www` ayrılmadan önce `umount -R /var/www/celikpanel/access` ile bırakılır (`docs/OWNER-INDEPENDENCE.md`). Hâlâ açık: sürüm notlarının "Bilinen sınırlar" bölümü; alpha.153 ile alpha.170 arasının kalan riskleri sürer. **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-beta.1.tr.md). | Yayımlandı |
| 95 | `v0.1.0-beta.2` sürüm incelemesi. **Yayımlandı, 18 Aralık 2026 (sürüm commit'i `2436d0b1c`; ön sürüm 13:49:56Z; portal yaklaşık 13:57Z, dış denetim 27/27).** Yayımlanmış beta.1 üzerine sıradan bir güncelleme; `release/beta2` dalından açılan sürüm PR'ı #495, PR #494'ü taşır; D-050, 18 Aralık 2026 tarihli değişiklik. Panelin her ekranı, İngilizce ve Türkçe, "Veritabanı aracı" yazan yerde panelin veritabanı aracını CelikDBManager adıyla anar: Bileşenler ve hazır paketler ("PostgreSQL + CelikDBManager", "MariaDB + CelikDBManager"), aracı çalıştıran ve kapatan pencereler, Veritabanları ve Aç, aracın kendi sayfaları, ilk kurulum, ana sayfadaki işlem kayıtları, kılavuz ve desteklenen sistemler sayfaları; bir ekran aracı tanıttığında ve kapalı bir aracın kartında bir cümle onun ne olduğunu söyler. Yalnız sözcükler değişir: hiçbir şey farklı davranmaz, güncelleme hiçbir şeyi çalıştırmaz ya da kapatmaz, taşınan CelikDBManager `v0.1.0-beta.3` kalır; anahtarlar, kodlar, birim adları, birimlerin açıklamaları ve günlük satırları sözcüklerini korur. Sürüm sırası 171 → 172; şema 82 kalır (geçiş yok). İlk yükleme yolu: 359,59 KiB ham, 111,84 KiB gzip (tavan yükseltilmedi). Hâlâ açık: sürüm notlarının "Bilinen sınırlar" bölümü (beta.1'inkiler sürer). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-beta.2.tr.md). Laboratuvar denetimi: 18 Aralık 2026'da Ubuntu 26.04.1 üzerinde (2 GB) kısa bir deneme: kendi DNS'i (PowerDNS), postası, PostgreSQL'i ve aracı olan bir beta.1 sunucusu panelin kendi güncelleme ekranından güncellendi; sonrasında Bileşenler, paketler, Aç, aracı çalıştıran ve kapatan pencereler, kapalı bir aracın kartı ve ana sayfadaki işlem kayıtları CelikDBManager'ı İngilizce ve Türkçe adıyla andı, güncellemeden önce açılan veritabanı içeriğiyle açıldı ve hiçbir hizmet hata vermedi; yeni kurulan ikinci bir sunucu onu ilk kurulumda adıyla andı. Denenmeyenler: Debian, MariaDB, phpMyAdmin ya da phpPgAdmin kurulu bir sunucu, çift, lisans hizmeti, genel bir sertifika yetkilisi, Arch Linux. | Yayımlandı |
| 96 | `v0.1.0-beta.3` sürüm incelemesi. **Yayımlandı, 20 Aralık 2026 (sürüm commit'i `425b5fbec`; ön sürüm 00:44:36Z; portal yaklaşık 00:51Z, dış denetim 27/27).** Yayımlanmış beta.2 üzerine sıradan bir güncelleme; `release/beta3` dalından açılan sürüm PR'ı #514, PR #497, #499, #500, #498, #501, #503, #504, #502, #505, #508, #506, #509, #507, #511, #512 ve #513'ü taşır; D-055 ve 19 Aralık 2026 tarihli değişikliği, D-056, D-050'nin 19 Aralık 2026 tarihli değişikliği. Exim kurulu bir sunucuda (sistemle gelmiş ya da Debian 13 ve Ubuntu 26.04'te `apt-get install exim4` ile kurulmuş) ilk kurulum hangi posta sunucusunun kullanılacağını sorar (önerilen Postfix): Exim yalnız sahibin onayıyla, pencere paket yöneticisinin götüreceği her paketi (`exim4` ile Exim'in kendi paketleri, bsd-mailx ve yalnız bunlar için kurulanlar), `/etc/exim4` altındaki dosyalarının nereye kopyalandığını ve silinmeyen bekleyen postayı listeledikten sonra kaldırılır; paket yöneticisine bir şey kurduracak bir kaldırma (kurulu başka bir paket posta sunucusu istiyorsa) hiçbir şey değiştirilmeden, o paketi ve onu kaldıran komutu söyleyerek reddedilir; "Exim kalsın" onu olduğu gibi bırakır ve e-posta kurmaz. Apache'nin ve Exim'in sekiz klasörü, bir sitenin kodunu çalıştıran her birimin tek gizli yollar listesine girer; yayımlanmış sürümlerin satırları dondurulmuş metindir, böylece güncellemeden sonra beta.1 ya da beta.2'nin yazdığı her çalışan site birimi yeniden yazılır ve birer birer bir kez yeniden başlatılır, durmuş olan durmuş kalır, elle değiştirilmiş olan bırakılır ve listelenir (zamanlanmış işlerin oluşturma sürümü 6). Posta: daha büyük bir ileti boyutu kaydetmek Postfix'in posta kutusu dosya sınırlarını aynı yazmada yükseltir, durmuş teslim Postfix sayfasının en üstünde ve Şu anki sorunlar'da "Posta teslimini düzelt" ile gösterilir, Dovecot'un kota eki, kotayla Dovecot'un `quota_storage_grace` payının (varsayılanı 10 MB) toplamından büyük bir iletiyi RCPT'de reddeder (kotayı aşan daha küçük bir ileti yine saklanır; Ubuntu 26.04'te Dovecot 2.4.2 ile ölçüldü); Alan adı ekle Yönlendirme sunar (hedef adres ve 301 ya da 302; aynı kuralla Panel'de ve yeniden Agent'ta denetlenir; tek işlem, önce web sitesi sonra Yönlendirme ile aynı sonuç); posta TLS adımının Finish yanıtı başka bir isteğin işiyle gelirse ilk kurulum, Bileşenler ve posta profili sonucun doğrulanamadığını ve yeniden başlatmayı söyler (Panel'in kuralı değişmedi); bir hesabın kullanıcı adı değiştirilebilir (kendi adı mevcut parolayla, yönetilen bir hesabınki parola sıfırlamanın kuralıyla; yönetici oluşturma komutu yalnız bir yöneticiyi değiştirir), Bileşenler yalnız sunucuya kurulabilenleri ya da kurulu olanları listeler, beklemedeki bir paket kurulu sayılır ve CelikDBManager `v0.1.0-beta.4` taşınır. Apache'nin düz ve PHP siteler için site yazıcısı ve hizmet olarak Exim satırları kapalı olarak koddadır; ikinci bir web ve posta sunucusu için ayrılan yerler bir sunucuda hiçbir şeyi değiştirmez. Sürüm sırası 172 → 173; şema 82 → 83 (geçiş 83: site dosyaları kaydı Apache'nin türünü de tutar, her satır korunur; tamamlanmış bir güncelleme geri alınmaz: `rollback.sh` onu reddeder; beta.2'ye ancak güncellemeden önce alınmış, bütün sunucunun anlık görüntüsü ya da yedeğiyle dönülür). Açılış yolu: 293,57 KiB ham, 92,05 KiB gzip; oturum açılmış bölüm: 81,21 KiB ham, 27,98 KiB gzip; en büyük rota (DNSPeersPage): 266,20 KiB ham, 73,29 KiB gzip (#513 ile ölçüldü; #513'te bir tavan yükseltildi: Bileşenler metin bölümü, ham 64 → 66 KiB, gzip 17 → 18 KiB, şimdi 64,24 ve 16,53). Hâlâ açık: sürüm notlarının "Bilinen sınırlar" bölümü (beta.1'inkiler sürer). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-beta.3.tr.md). 19 Aralık 2026'da gerçek sistemlerde denendi (Debian 13 ve Ubuntu 26.04, gerçek tarayıcı, sahibin yolu: beta.2 adaya güncellendi; Debian'da Exim sorusu ve kaldırılması; web postası adımında bir kez durdu, ikinci başlatma bitirdi), ardından #511 ve #512 iki sistemde ayrı ayrı tarayıcıda, #513 testlerle, bitmiş sürüm de iki sistemde bir kez daha beta.2 üzerine güncelleme olarak, bir yönlendirme alan adı eklenerek denendi. | Yayımlandı |
| 97 | `v0.1.0-beta.4` sürüm incelemesi. **Yayımlandı, 20 Aralık 2026 (sürüm commit'i `bc5a57ec9`; ön sürüm 16:49:33Z; portal yaklaşık 16:55Z, dış denetim 27/27).** Yayımlanmış beta.3 üzerine sıradan bir güncelleme; `release/beta4` dalından açılan sürüm PR'ı #520, PR #516, #517, #518 ve #519'u taşır. Postayı başka sunucudan kopyalama: bir alan adının E-posta bölümünde pencere, eski sağlayıcıdaki her posta kutusunu denetler (993 numaralı portta TLS ile IMAP, yazılan ad için geçerli bir sertifika, herkese açık bir adres) ve iletilerini, eski sunucuyu değiştirecek her komutu reddeden bir aracı üzerinden, posta deposunun kendi tek yönlü eşitlemesiyle buradaki aynı adresin posta kutusuna kopyalar; eski parola yalnız çalışma süresince Ajan'ın belleğindedir; bir posta kutusunun ilk kopyasında burada hiçbir şey silinmez, yeniden kopyalama ise posta kutusunu eski sunucudaki haline göre günceller (son kopyadan beri orada silinen burada da silinir); pencere bunu söyler ve önce onay ister (sunucu, daha önce kopyalanmış bir posta kutusunu bu onay olmadan başlatmaz); bütün sunucu için aynı anda iki posta kutusu, kopyalama başına altı saat, posta kutusunun sınırının altında %5 ile 50 MB'tan büyük olanı kadar pay (sınır yoksa diskte 2 GB boş), kişi ve eski sunucu başına beş dakikada on reddedilen oturum açma (her oturum açmadan önce bir yer alınır, Denetle onu eski sunucu reddetmedikçe geri verir, son bir saatte denetlenmemiş bir başlatma satırı da bir yer alır); kopyalaması bekleyen ya da süren bir posta kutusunun veya alan adının silinmesi reddedilir; burada Dovecot 2.4. Web postası adresini kendisi alır (kaydedilmiş posta ana makine adı, yoksa `webmail.` ve panelin kendisine ait diye kaydettiği bir alan adı); kişinin işlemiyle aynı denetimden, bölge düzenleyicisinden ve kalıcı etkinleştirmeden geçer; sertifika yetkilisine yalnız panelin kendi sorgusu adın bu sunucuya ulaştığını gördükten sonra ve bir UTC gününde en çok üç kez sorulur; kaldırma kaldırılmış kalır, "Web postasını adressiz bırak" sahibin beklemesini bitirir. Veritabanları listesindeki Aç CelikDBManager'ı açar. Güncelleme, panelin sahibi olduğu ilk sertifika çiftini katı denetimden önce `root:<panel grubu> 0640` yapar; kurulum programı çifti 60 saniyeye kadar bekler. Sürüm sırası 173 → 174; şema 83 → 84 (geçiş 84: yeni `mail_copy_runs` tablosu, var olan hiçbir satır değişmez; tamamlanmış bir güncelleme geri alınmaz: `rollback.sh` onu reddeder, beta.3'e ancak güncellemeden önce alınmış, bütün sunucunun anlık görüntüsü ya da yedeğiyle dönülür). Açılış yolu: 293,57 KiB ham, 92,04 KiB gzip; oturum açılmış bölüm: 81,30 KiB ham, 28,02 KiB gzip; en büyük rota (DNSPeersPage): 266,20 KiB ham, 73,31 KiB gzip (var olan hiçbir tavan yükseltilmedi; web postası adresinin yeni metin bölümünün kendi tavanı var). Hâlâ açık: sürüm notlarının "Bilinen sınırlar" bölümü (beta.1'in ve beta.3'ün sınırları sürer). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-beta.4.tr.md). Laboratuvar denetimi: yapıldı (tek deneme, 20 Aralık 2026 UTC 14:05'ten itibaren, yalnız Ubuntu 26.04, gerçek tarayıcıda: ilk sertifika çifti panelin kullanıcısına ait duruma getirilmiş bir beta.3 sunucusunun güncellenmesi, web postasının adresini kendiliğinden alması ve ikinci kopyadan önceki onayıyla posta kopyalama; Debian 13'te denenmedi; sürüm notlarının "Gerçek sistemlerde denenenler" bölümü) | Yayımlandı |
| 98 | `v0.1.0-beta.5` sürüm incelemesi. **Yayımlandı, 21 Aralık 2026 (sürüm commit'i `366bf79d6`; ön sürüm 04:39:23Z; portal yaklaşık 04:45Z, dış denetim 27/27).** Yayımlanmış beta.4 üzerine sıradan bir güncelleme; `release/beta5` dalından açılan sürüm PR'ı #527, PR #522, #523, #524, #525 ve #526'yı taşır. Yönlendirme: yönlendirilen bir adres, yazılarak ya da yapıştırılarak en çok 20 adrese gider; Panel'de ve yeniden Ajan'da denetlenir; "Posta kutusunda da kalsın" (bir posta kutusunun yeni yönlendirmesinde işaretli) posta kutusunun postasını kutuda da tutar ve Ajan'ın yönlendirme haritası için tek yerinde `src src,d1,…` olarak yazılır; her ret kodludur ve sonraki adımı söyler, daha önceki bir durumdan kurulan değişiklik sürümüyle reddedilir (409), değişiklik (PUT) de ekleme gibi alan adının posta hakkıyla korunur; var olan yönlendirmeler aynı anlamı taşır. Düzeltme: catch-all adresi olan bir alan adında, kendi yönlendirmesi olmayan bir posta kutusuna gelen posta catch-all adresine gidiyordu (catch-all adresini taşıyan her sürümde; v0.1.0-alpha.1'de de vardı); böyle her posta kutusunun artık haritada kendi satırı vardır, posta kutuları oluşturulup silindikçe güncel tutulur ve Panel, bir catch-all varsa başlarken haritayı yeniden yazar. Posta kutusu boyutları GB olarak, "Sınır yok" ile yazılır ve gösterilir (0 olarak saklanır, Dovecot'un kendi sınırsız sözcükleriyle yazılır; planın en büyük posta kutusu sınırı altında yönetici dışında herkese reddedilir; planların hak düzenleyicisi hâlâ MB gösterir); kopyalama aracı her posta kutusunu Denetle'de, Başlat'ta (bir başlatmanın satırları birlikte) ve kopyalarken diskin 2 GB tabanının üstündeki yeriyle sınırlar, okunan miktarı ve başlık aşamasını gösterir; posta kutusunun satırı kopyalama penceresini o posta kutusu için açar; yeni posta kutusunun formu her seferinde 1 GB ile başlar (#525). İleti içinde arama (yalnız yönetici): posta deposunun kendi dizini (sistemin flatcurve paketi, yalnız kurulu Dovecot'un tam sürümüyle kurulur; Ubuntu'da "universe"dan), önce dizin, sonra açma: ayarlar paketten önce kapalı biçimiyle yazılır, aramalar hâlâ iletileri okurken her posta kutusu özel bir ayar dosyasıyla arka planda, her seferinde bir tane, en düşük öncelikle hazırlanır, sonra açık biçim uygulanır, denetlenir ve yeniden yüklenir (yeniden yükleme başarısızsa kapalı biçim geri yazılır); bir iletinin metninin ilk 512 KB'ı, her on iletide bir diske yazılarak, 256 MiB'lık iki dizin işlemiyle; iki dakikadan uzun bekleyen bir arama "biraz sonra yeniden deneyin" yanıtı alır; dakikalık bir bakış, postanın diskinde 2 GB ya da daha az boş yer kalınca sunucunun gerçekten tuttuğuna bakarak aramayı kapatır, bunun altında Aç ve Sürdür reddedilir; güncelleme onu hiçbir zaman açmaz; yeni bir sunucu onu posta sunucusunu kuran posta kurulumunda, yalnız henüz posta kutusu yokken alır (#526: web postasıyla yapılan kurulumun web sunucusu ve PHP'si artık önceden var olan posta sayılmaz). Sürüm sırası 174 → 175; şema 84 → 86 (geçiş 85: `email_forwardings.keep_in_mailbox`, var olan her satır için 0; geçiş 86: yeni, tek satırlı `mail_search_index` tablosu, kapalı; var olan hiçbir değer değişmez; tamamlanmış bir güncelleme geri alınmaz: `rollback.sh` onu reddeder, beta.4'e ancak güncellemeden önce alınmış, bütün sunucunun anlık görüntüsü ya da yedeğiyle dönülür). Açılış yolu: 293,57 KiB ham, 92,04 KiB gzip; oturum açılmış bölüm: 81,30 KiB ham, 28,01 KiB gzip; en büyük rota (DNSPeersPage): 266,20 KiB ham, 73,30 KiB gzip (var olan hiçbir tavan yükseltilmedi; posta kutusu boyutlarının ve yönlendirmenin yeni metin bölümlerinin kendi tavanları var). Hâlâ açık: sürüm notlarının "Bilinen sınırlar" bölümü (beta.1'in, beta.3'ün ve beta.4'ün sınırları sürer). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-beta.5.tr.md). Laboratuvar denetimi: yapıldı (21 Aralık 2026 UTC, yalnız Ubuntu 26.04, gerçek tarayıcıda ve gerçek teslimlerle: beta.4'ten güncelleme, catch-all adresinin güncellemenin kendisiyle düzelmesi, yönlendirme, posta kutusu boyutları, kopyalama aracı ve aramanın açılması, hazırlanması, kendiliğinden açık duruma geçmesi, durdurulması, sürdürülmesi ve kapatılması; sonra son kodun baştan kurulumları, bunlarda arama posta kurulumundan sonra açık; Debian 13'te denenmedi; hangi bölümün hangi kodla denendiği sürüm notlarının "Gerçek sistemlerde denenenler" bölümünde) | Yayımlandı |
| 99 | `v0.1.0-beta.6` sürüm incelemesi. **Yayımlandı 2026-12-23 (sürüm commit'i `5432fb6eb`; ön sürüm 17:16:30Z; indirme sitesi yaklaşık 17:22Z, herkese açık denetim 27/27).** Yayımlanmış beta.5 üzerine sıradan bir güncelleme; `release/beta6` dalından açılan sürüm PR'ı #547, PR #539, #541, #544 ve #546'yı taşır (#529–#538 ve #542 yalnız herkese açık siteyi ve üyelik hizmetini değiştirir, sunucuya kurulan hiçbir şeyi değiştirmez). Posta sunucusu ile bir antivirüsün kurulu olduğu her yerde postalar virüse karşı taranır, düğmesi yoktur (#539): ClamAV'ın kendi posta köprüsü, panelin biriminden çalışarak Postfix'in süzgeç zincirinde en başta, spam filtresinden ve OpenDKIM'den önce durur; böylece imzalanan, çıkanın kendisidir. SMTP ile gelen virüs reddedilir (550), sunucuda oluşturulan postadaki virüs günlüğe yazılarak düşürülür; durmuş ya da yanıt vermeyen antivirüs postayı durdurmaz (en çok on saniye, sonra ileti geçer); ileti başına en çok 25 MB taranır. ClamAV, belleği 4 GB ya da daha çok olan yeni bir posta sunucusunda önceden seçilidir ve kurulamaması posta kurulumunu başarısız kılmaz; postası ve çalışan bir ClamAV'ı olan sunucu, eksik tek paketi panel açıldıktan sonra kayıtlı tek bir kurulum işlemiyle alır; sahibinin kapattığı tarama Bağla'ya basılana kadar kapalı kalır; ClamAV kaldırılırken önce posta ondan ayrılır, sahibin kendi süzgeç satırı onu kullanıyorsa kaldırma reddedilir; posta ClamAV'dan geçerken sokete yalnız root ve `clamav` grubu ulaşır. Düzeltme: SpamAssassin'in süzgeç adresi Debian 13 ve Ubuntu 26.04'te hiç okunmuyordu, bu yüzden posta orada puanlanmıyordu; artık puanlanır ve süzgeci Postfix'in listesine girerken paketin kendi günlük kural yenilemesi bir kez açılır (#546). Düzeltme: bir paketin Agent'ın denetim grubunda bıraktığı arka plan programı (SpamAssassin'in paketi `gpg-agent` başlatır) sonraki her güncellemeyi reddettiriyordu; geride kaldığı kanıtlanan program artık değişiklik kilidi altında, çalışır durumda kendi systemd kapsamına taşınır ve katı tek süreç denetimi yeniden sorulur (#546). Her posta kutusu Drafts, Sent, Junk ve Trash klasörlerini abone olunmuş ve işaretli olarak, iki Dovecot lehçesinde de, panelin kendi ek dosyası ve var olan başlangıç onarımıyla sunar; var olan hiçbir klasör ya da ileti değişmez (#541). CelikDBManager v0.1.0-beta.4 → v0.1.0-beta.6; birimleri, korumalı alanı, ağ kuralları ve bellek sınırı aynıdır; kapı 345 sn yerine 360 sn bekler (#544). Bu sürüm PR'ı ayrıca kurulum programının ve `get.sh`'nin desteklenen sistemler bağlantısını iletinin dilindeki sayfaya götürür. Sürüm sırası 175 → 176; şema 86, değişmedi (tamamlanmış bir güncelleme geri alınmaz: `rollback.sh` onu reddeder, beta.5'e ancak güncellemeden önce alınmış, bütün sunucunun anlık görüntüsü ya da yedeğiyle dönülür). Açılış yolu: 293,57 KiB ham, 92,06 KiB gzip; oturum açılmış bölüm: 81,30 KiB ham, 28,01 KiB gzip; en büyük rota (DNSPeersPage): 266,26 KiB ham, 73,33 KiB gzip. Hâlâ açık: sürüm notlarının "Bilinen sınırlar" bölümü (önceki betaların sınırları sürer). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-beta.6.tr.md). Laboratuvar denetimi: 23 Aralık 2026, yalnız Ubuntu 26.04 (Debian 13'te denenmedi): yeni kurulum ve #546 düzeltmesiyle panelin güncelleme ekranından başlatılan beta.5 güncellemesi (ilk denemesi #546'nın düzelttiği nedenle reddedilmişti); notların "Gerçek sistemlerde denenenler" bölümüne bakın. | Aday |
| 100 | `v0.1.0-beta.7` sürüm incelemesi. **Yayımlandı 2026-12-24 (sürüm commit'i `32b965d9b`; ön sürüm 00:59:28Z; indirme sitesi yaklaşık 01:03Z, herkese açık denetim 27/27).** Yayımlanmış beta.6 üzerine sıradan bir güncelleme; `release/beta7` dalından açılan sürüm PR'ı #550, PR #545'i (içinde #540 ve #543 ile) ve #549'u taşır (#548 yalnız beta.6'nın yayınını kaydeder). Posta yedekleri (#545), üç bölüm. Geceler: her posta kutusu sunucu saatiyle iki buçuktan başlayarak her gece bir kez, sırayla ve en düşük öncelikle, postanın yanında sıradan bir klasör olarak kopyalanır (iletiler sabit bağ, küçük dosyalar gerçek kopya); 14 gece saklanır (3 ile 60 arası), diskte en az 2 GB boş kalır, her kutunun en yeni üç kopyası kalır ve silinen bir kutunun kopyaları 30 gün saklanır. Geri getirme: yalnız kopyada olup kutuda olmayan, yazmadan hemen önce yeniden bakılarak, bulunduğu klasöre; kutudaki hiçbir şey değişmez; Dovecot 2.4 ile posta ve yedekleri yönetme hakkı gerekir. Uzak kopya, yalnız biri açınca: günde bir kez, yerin parola cümlesiyle şifrelenerek, bir S3 ya da SFTP yerinde her posta kutusu için bir `restic` deposu; `restic` (0.18 ya da sonrası) yalnız dağıtımın kendi paketlerinden gelir, ağı ve yerin kimlik bilgileri olmayan bir birimde çalışır, tek soketine Panel yanıt verir; eski kopyalar ancak en yenisi orada bulunup depo denetimden geçtikten sonra silinir ve depoda bu sunucunun göndermediği bir kopya varken hiç silinmez. İki tür kopyayı açmak için de panel gerekmez (D-022); her durum nedenini, kimin işlem yapacağını ve sonraki adımı söyler (D-024). Düzeltme (#549; D-046'nın 23 Aralık 2026 tarihli değişikliği): PHP'nin `mail()` işlevi, posta sunucusunun reddettiği ileti için true dönüyordu, çünkü Postfix'in `sendmail`'i 75 durumuyla biter ve PHP bunu gönderilmiş sayar; CelikPanel'in site havuzu metnindeki tek `sendmail_path` satırı her hatayı 1 durumuna çevirir. Var olan siteler bunu panelden, açılışından on dakika sonra başlayarak, var olan denetimli havuz yazmasıyla alır; sahibin kendi havuz dosyası ya da `sendmail_path`'i korunur (D-031). alpha.125'in notları bu yanıtın zaten false olduğunu söylüyordu; beta.7'nin notları bunu düzeltir. #549 ayrıca sitenin kendi sorun bildirme formunu değiştirir, sunucuya kurulan bir şey değildir. Bu sürüm PR'ı ayrıca herkese açık sitenin yedek metinlerini dokuz dilinde ve gerçek sistem denemesinin bulduğu dört kusuru düzeltir: web postasının verileri küçük `/tmp`'li sunucuda da kopyalanır, posta geri getiren sayfa sonucunu gösterir, uzak kopyayla ilgili iki cümle ve bir SFTP yerine gönderilen dosyanın saklanmış sayılmadan önce o sunucunun diskine yazılması. Etiketlenen commit olan #551 yalnız bir testi değiştirir. Sürüm sırası 176 → 177; şema 86 → 88 (geçiş 87: `mail_night_settings` ve `mail_night_copies`; geçiş 88: `mail_remote_plans`, `mail_remote_stores`, `mail_remote_copies` ve `mail_remote_engine`; var olan hiçbir tablo ya da satır değişmez; tamamlanmış bir güncelleme geri alınmaz: `rollback.sh` onu reddeder, beta.6'ya ancak güncellemeden önce alınmış, bütün sunucunun anlık görüntüsü ya da yedeğiyle dönülür). Açılış yolu: 293,64 KiB ham, 92,07 KiB gzip; oturum açılmış bölüm: 81,92 KiB ham, 28,18 KiB gzip; en büyük rota (DNSPeersPage): 266,56 KiB ham, 73,58 KiB gzip (var olan hiçbir tavan yükseltilmedi; yeni metin bölümlerinin kendi tavanları var). Hâlâ açık: sürüm notlarının "Bilinen sınırlar" bölümü (önceki betaların sınırları sürer; yalnız posta kutularının artık kendi kopyaları vardır). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-beta.7.tr.md). Laboratuvar denetimi: notların "Gerçek sistemlerde denenenler" bölümüne bakın. | Aday |
| 101 | `v0.1.0-beta.8` sürüm incelemesi. **Yayımlandı 2026-12-24 (sürüm commit'i `d7502e189`; ön sürüm 07:28:42Z; indirme sitesi yaklaşık 07:38Z, herkese açık denetim 27/27).** Yayımlanmış beta.7 üzerine sıradan bir güncelleme; `release/beta8` dalından açılan sürüm PR'ı #556, PR #553, #554 ve #555'i taşır (#552 yalnız beta.7'nin yayınını kaydeder). Posta sağlığı (#553): postanın çıktığı her adresi posta sunucusu görevi söyler (D-056); IPv4 ve IPv6'nın her birinin, şimdi ne yazdığını, ne olması gerektiğini ve kimin değiştireceğini söyleyen kendi sonucu vardır (D-024); yanıtsız kalan bir sorgu eksik sayılmaz ve herkese açık IPv6'sı olmayan sunucuda IPv6'dan söz edilmez. Posta sunucusunun eksik AAAA kaydını Panel, açılışından üç dakika sonra bir kez ekler; bunu yalnız ilk kurulumun bu sunucuda hazırladığı bir bölgede ve adın kayıtları, gönderen adres, dinlenen portlar ile herkese açık DNS buna izin veriyorsa yapar; yapılan `panel_settings` içinde hatırlanır, sahibin sildiği ya da değiştirdiği kayıt geri konmaz (D-022); başka durumda yöneticinin tek düğmesi tam o kaydı ekler ya da kayıt kopyalanmak üzere verilir. Yeni bir kurulum A'nın yanında AAAA'yı da hazırlar; son sayfası barındırma sağlayıcısında ayarlanacak ters adları listeler. Hazır planlar (#554): geçiş 89'un sıradan satırlar olarak bir kez yazdığı üç hizmet ve üç bayi planı; ilk kaydına kadar böyle bir planın hakları tek yerde okunan bir kuraldır (SSH, VPN, proxy siteler, Python uygulamaları, hesabın kendi programları ile yapay zekâ ve otomasyon uygulamaları dışında sunulan her şey); hiç kimse bir plana geçirilmez; plan formu boş bir sınırın ne anlama geldiğini tam yazar. Uzak posta kopyasının düzeltmeleri (#555): kopan bir bağlantıdan sonra kutu, ancak `restic`'in depo denetimi geçip en yeni kopya orada bulununca günceldir; yanıt vermeyen yer yaklaşık bir dakikada söylenir; ayar dosyası boş bir depo, onaylanan bir işlemle silinip baştan başlatılabilir; bırakılmış olup elektrik kesintisinin 24 saat içinde geri getirdiği kilit kaldırılır, başkası kaldırılmaz; "Şimdi gönder" daha yeni bir gecenin kopyasını da gönderir. Aynı PR, geri getirilen postanın sonucunu sayfa yenilenince de korur ve bir sistem veritabanının anlık görüntüsünü `/tmp`'deki yerle değil kendi boyutuyla sınırlar. Laboratuvar denetiminden sonraki düzeltmeler aynı PR'dadır: SPF, DKIM ve DMARC düğmeleri yalnız kendi kaydını yazar, sahibinkini değiştirmek yerine tamamlar ve önce şu anki ile yeni değeri gösterir (beta.7'ye kadar SPF düğmesi alan adının kendi adındaki bütün TXT kayıtlarının üzerine yazıyordu); kopan bağlantıdan sonraki denetim yeni bir bağlantı açar; posta yedekleri sayfası başarısız bir okumadan sonra kendiliğinden yeniden okur; sistem veritabanının anlık görüntüsünü sayfanın kendisi ister; oturum kanıtı onu düz bir forma vermiyordu (alpha.154'ten beri). Sürüm sırası 177 → 178; şema 88 → 89 (geçiş 89: `rights_sets.ready_rule` sütunu ve altı planın satırları; var olan hiçbir plan ya da hesap değişmez; tamamlanmış bir güncelleme geri alınmaz: `rollback.sh` onu reddeder, beta.7'ye ancak güncellemeden önce alınmış, bütün sunucunun anlık görüntüsü ya da yedeğiyle dönülür). Açılış yolu: 293,64 KiB ham, 92,08 KiB gzip; oturum açılmış bölüm: 82,06 KiB ham, 28,26 KiB gzip; en büyük rota (ServerSetup): 274,38 KiB ham, 78,60 KiB gzip (iki metin bölümünün tavanı yükseltildi: `rights` 19 KiB, `mailRemoteLines` 5,25 KiB; yeni `mailAddresses` ve `mailRecords` bölümlerinin kendi tavanları var). Hâlâ açık: sürüm notlarının "Bilinen sınırlar" bölümü (önceki betaların sınırları sürer; yalnız beta.7'nin notlarda anılan ikisi değişmiştir). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-beta.8.tr.md). Laboratuvar denetimi: notların "Gerçek sistemlerde denenenler" bölümüne bakın. | Aday |
| 102 | `v0.1.0-beta.9` sürüm incelemesi. **Yayımlandı 2026-12-24 (sürüm commit'i `b60e7f5f5`; ön sürüm 14:09:48Z; indirme sitesi yaklaşık 14:13Z, herkese açık denetim 27/27).** Yayımlanmış beta.8 üzerine sıradan bir güncelleme; `release/beta9` dalından açılan sürüm PR'ı #558 her şeyi taşır (#557 yalnız beta.8'in yayınını kaydeder). Panel İspanyolca ve Almanca (D-057): dokuz dilin tek listesi `web/src/i18n/languages.ts` ve `internal/languages` içindedir, ikisini bir test bir arada tutar; yalnız eksiksiz bir dil sunulur; İngilizce ve Türkçe dışındaki her dil `web/scripts/translations.mjs` ve sözlük üzerinden gelir; ekranlar, yardım, kılavuz, ilk kurulum ve kurtarma sayfası listeye uyar; dil, her dili kendi adıyla yazan tek bir menüden, ilk ziyarette tarayıcıdan seçilir. Sunucunun kendi metinleri (ekranlara verdiği yanıtlar, mektuplar, sayfalar) `internal/languages/texts` içinden gelir; bir yanıt sunulan bütün dilleri taşır ve eski alan adlarını korur. Bir hesaba giden mektup, sahibinin menüden seçtiği dildedir; dil, oturum açılmış ilk ziyarette saklanır ve yalnız oradaki bir seçimle değişir (`GET`/`PUT /api/v1/me/language`, yalnız oturumun kendi hesabı; başka biri olarak oturum açılmışken reddedilir); saklanmış dil yoksa ya da adresi kimin okuduğu bilinmiyorsa mektup İngilizce ve Türkçe birlikte kalır. Yeni, boş bir sitenin karşılama sayfası ve adresi olmayan web postası sayfası ziyaretçinin tarayıcısına uyar. Güncelleme penceresinin düzeltmesi (D-024): sunucunun güncellemenin sürdüğünü söylemesinden sonuca kadar, başlangıçtan en çok altı dakika, sayfa yenilense de kalır; sunucu hiç yanıt vermediyse iki dakika; bu sürümden başlatılan güncellemeler için geçerlidir. Birbiriyle çelişen ya da bir düğmenin veya sayfanın adını yanlış söyleyen İngilizce ve Türkçe cümleler ekranlarda ve kılavuzda düzeltildi. Sürüm sırası 178 → 179; şema 89 → 90 (geçiş 90: boş `users.language` sütunu; hiçbir satır değişmez; D-025'in durumları: beta.8'den güncelleme `TestAccountLanguageMigrationKeepsEveryAccountAsItWas` ve dolu veritabanıyla, başarısız bir güncellemeden dönüş güncelleme öncesi anlık görüntüyle, eski bir yedek bir sonraki açılıştaki aynı adımla; tamamlanmış bir güncelleme geri alınmaz: `rollback.sh` onu reddeder, beta.8'e ancak güncellemeden önce alınmış, bütün sunucunun anlık görüntüsü ya da yedeğiyle dönülür). Açılış yolu: 297,65 KiB ham, 93,72 KiB gzip; oturum açılmış bölüm: 82,91 KiB ham, 28,57 KiB gzip; en büyük rota (ServerSetup): 273,55 KiB ham, 78,51 KiB gzip (İngilizce ve Türkçenin tavanları değişmedi; öteki her dilin dosyalarının kendi tavanı var ve bir okur tek dil indirir). Hâlâ açık: sürüm notlarının "Bilinen sınırlar" bölümü (önceki betaların sınırları sürer; çevirileri ana dili o olan biri okumadı; hâlâ yalnız İngilizce ve Türkçe konuşan yerler). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-beta.9.tr.md). Laboratuvar denetimi: notların "Gerçek sistemlerde denenenler" bölümüne bakın. | Aday |
| 103 | `v0.1.0-beta.10` sürüm incelemesi. **Yayımlandı 2026-12-25 (sürüm commit'i `369986718`; ön sürüm 00:08:04Z; indirme sitesi yaklaşık 00:12Z, herkese açık denetim 27/27).** Yayımlanmış beta.9 üzerine sıradan bir güncelleme ve bir düzeltme sürümü; `release/beta10` dalından açılan sürüm PR'ı #560 her şeyi taşır. Tek bir yeni anahtar (D-058): bir sitenin programı, aldığı dosyaları sunucunun antivirüsüne sorabilir; anahtar programın sayfasındadır, kapalı gelir ve o sayfayı açabilen herkes değiştirebilir (`GET`/`PUT /api/v1/domains/{id}/program/virus-scan`, her değişiklik denetim günlüğünde). Posta taranırken tarayıcının kendi soketi her siteye kapalıdır; önünde, kendi program dosyası, iki systemd birimi ve yalnız çalışırken var olan bir hesabı olan ayrı bir süzgeç durur (`internal/virusdoor`): yalnız `PING`, `VERSION` ve `INSTREAM`, bir dosya için en çok 25 MiB, yalnız çekirdeğin söylediği ve `/etc/celikpanel-virus-door/list/accounts` dosyasında (hiçbir site okuyamaz) yazan hesaplar için geçer; bağlantı, gönderme, tarama ve süre sınırlarıyla posta tarayıcıyı boş bulur. Panel ve Agent olmadan çalışır, sahibin eklediği satır ya da kapatması kalır (D-022); tarayıcının olmaması bir programın başlamasını engellemez, sayfa nedeni ve sonraki adımı söyler (D-024); tarayıcının yarısı antivirüs görevinde tek bir yerdir (D-056). Düzeltmeler: alt alan adı olan bir alan adının silinmesi hiçbir şey değişmeden, silme işaretini yazan işlemde de bir kez daha reddedilir (eskiden alt alan adları çalışmaz oluyor, silme işlemi hiç bitmiyordu); önceki bir sürümde başlamış olanı bekler, onları adıyla söyler ve kendiliğinden sürer; giden posta sınırları, işçinin bir sonraki turunda değil, sınırlayıcının kurulumu ya da kaldırılması bittiğinde uygulanır; posta, imzalarını yenilerken yanıt vermeyen ClamAV'ı on değil en çok 240 saniye bekler; her posta kutusunda dört standart klasörün yanında Archive da vardır, panelin kendi Dovecot dosyası ve var olan başlangıç onarımıyla, hiçbir ileti ya da var olan klasör değişmeden; alan adının e-posta sayfasındaki iki işlem tek satırda durur; bir uyarının konusu tam bir sözcükle biter; denetim günlüğü hakları ve sınırları sözle yazar; İspanyolca ve Almanca ilk kurulum önceden "kuruldu" demez; sınır mektubu, okuyanına kimin daha fazlasını verebileceğini söyler; güvenlik sayfası güncelleme kaynaklarında sunucunun kendi dağıtımını yazar. Sürüm sırası 179 → 180; şema 90 → 91 (geçiş 91: boş `program_virus_scan` tablosu; bir satır, anahtarı açık bir sitedir ve siteyle birlikte gider; var olan hiçbir tablo ya da satır değişmez; D-025'in durumları: beta.9'dan güncelleme `TestProgramVirusScanStartsOffAndGoesWithTheSite` ve dolu veritabanıyla, başarısız bir güncellemeden dönüş güncelleme öncesi anlık görüntüyle, eski bir yedek bir sonraki açılıştaki aynı adımla; tamamlanmış bir güncelleme geri alınmaz: `rollback.sh` onu reddeder, beta.9'a ancak güncellemeden önce alınmış, bütün sunucunun anlık görüntüsü ya da yedeğiyle dönülür). Açılış yolu: 297,68 KiB ham, 93,75 KiB gzip; oturum açılmış bölüm: 82,91 KiB ham, 28,57 KiB gzip; en büyük rota (ServerSetup): 273,55 KiB ham, 78,49 KiB gzip (var olan hiçbir tavan yükseltilmedi; yeni metin parçası `domainSubdomains` kendi tavanını taşır). Hâlâ açık: sürüm notlarının "Bilinen sınırlar" bölümü (önceki betaların sınırları sürer). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-beta.10.tr.md). Laboratuvar denetimi: notların "Gerçek sistemlerde denenenler" bölümüne bakın. | Aday |
| 104 | `v0.1.0-beta.11` sürüm incelemesi. **Yayımlandı 2026-12-26 (sürüm commit'i `7c80264e4`; ön sürüm 00:15:38Z; indirme sitesi yaklaşık 00:20Z, herkese açık denetim 27/27).** Yayımlanmış beta.10 üzerine sıradan bir güncelleme ve birkaç iyileştirmeyle bir düzeltme sürümü; `release/beta11` dalından açılan sürüm PR'ı #568 her şeyi taşır. Düzeltmeler: Ubuntu 26.04'ün AppArmor'ı altında WireGuard (`wg-quick strip` ve `wg syncconf` dosyalarını panelin `/etc/wireguard` altındaki, yalnız bir değişiklik uygulanırken var olan kendi klasöründen okur; hiçbir AppArmor dosyası değişmez); arayüzü değiştirebilen ilk çağrı olan `wg syncconf`'tan önceki bir hata, denemede de Agent'ın açılış kurtarmasında da nedeniyle biter ve hiçbir şeyi tutmaz, sonraki bir hata önceki gibi tutulur (D-025); kurulum penceresi ve `agent_held` reddi neyin kaldığını, nedenini ve kimin ne yapacağını söyler (D-024); WireGuard'ın Başlat'ı birimini de etkinleştirir (D-022); DNS programının denetimi 10 yerine 40 saniye bekler, süre yetmezse panel genel bir iç hata yerine `DNS_CHECK_TIMED_OUT` yanıtını verir; bir bileşenin sayfası saklanan kayıtları bir kez ister ve tek kaydırma çubuğu vardır; yeni bir işlemin kabulü Agent'ın kendi salt-okur paket sorgularını artık saymaz ve başka bir programın paket işini en çok 30 saniye bekler, güncellemenin, kurtarmanın, sürdürülen işlemlerin ve posta sertifikası yenilemenin denetimleri eskisi kadar katıdır. Giriş: yanlış parolalar, ikinci adım kodları ve kurtarma kodları nereden gelirse gelsin kullanıcı adı başına sayılır; 15 dakikada on yanlıştan sonra kendiliğinden biten 15 dakikalık bir bekleme gelir; daha önce girişi tamamlamış tarayıcı, hesaba ve kimlik bilgisi dönemine bağlı imzalı bir işareti 180 gün taşır, bu işaret ona ayrı bir sayaç verir ve parolanın, ikinci adımın ya da listelenen adreslerin yerine asla geçmez; var olmayan bir ad aynı yanıtı alır; IPv6 adresi /64'üyle sayılır; aynı anda az sayıda parola denetlenir; sayaçlar yalnız panelin belleğindedir. İyileştirmeler: alan adları listesi (alt alan adları kendi alan adının altında, eklendiği gün, sıralama, alan adı sağlığının kendi 14 gün kuralıyla sertifika işareti; "Altyapı bölgesi" artık "Sunucunun kendi adı") ve "Servis planları" yerine "Müşteri planları", her sekme kimin için olduğunu söyler. Site ve sürüm derlemesi artık herkese açık bir depodan okumaz; lisans ve her betanın notları sitenin sayfalarıdır ve bu sürümle yayına girer. Lisans metni (sürüm 1.2) lisansların ücretsiz olduğunu açıkça söyler. Sürüm sırası 180 → 181; şema 91'de kalır, geçiş yok (D-025'in durumları: beta.10'dan güncelleme saklanan hiçbir veriyi değiştirmez; beta.10'un Agent'ının tuttuğu bir sunucunun güncellemesi reddedildiği için önce notlardaki iki komutla serbest bırakılması gerekir; başarısız bir güncellemeden dönüş güncelleme öncesi anlık görüntüyle; tamamlanmış bir güncelleme geri alınmaz: `rollback.sh` onu reddeder, beta.10'a ancak güncellemeden önce alınmış, bütün sunucunun anlık görüntüsü ya da yedeğiyle dönülür). Açılış yolu: 300,76 KiB ham, 94,55 KiB gzip; oturum açılmış bölüm: 83,50 KiB ham, 28,76 KiB gzip; en büyük rota (ServerSetup): 273,79 KiB ham, 78,57 KiB gzip (var olan hiçbir tavan yükseltilmedi). Hâlâ açık: sürüm notlarının "Bilinen sınırlar" bölümü (önceki betaların sınırları sürer; yavaş sunucudaki "iç hata" dışında). **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-beta.11.tr.md). Laboratuvar denetimi: notların "Gerçek sistemlerde denenenler" bölümüne bakın. | Aday |
| 105 | `v0.1.0-beta.12` sürüm incelemesi. **Aday.** Yayımlanmış beta.11 üzerine sıradan bir güncelleme; `release/beta12` dalından açılan sürüm PR'ı #570 her şeyi taşır. Yarıda kalan güncellemeler: kurtarma, elektrik kesintisinin panelin veritabanında bıraktığı yazmayı değişmeyen boşta denetiminden önce düzene sokar (hizmetlerin durduğu kanıtlanır, özel bir kopyada denenir, bütünlük denetlenir); bu, tamamlamada, sürdürülen güncellemede ve sürdürülen dönüşte geçerlidir; yanıt vermeyen panelin üstündeki sayfa altı dakika sonra sözlerini değiştirir; değişimden önce kesilen güncelleme `update_interrupted` olarak kaydedilir; duraklayan kurtarma ve başlatma koruması duraklamayı, nedeni ve komutu söyler; `update.sh` temiz bir duruştan sonra işaretini yeniden okuyup `unchanged` bildirir, Agent `nothing_open` yanıtını verince sayfa açılır; yakalama, Agent'ın kendi kısa yardımcılarını en çok 30 saniye bekler ve bütün kanıtları yineler; `get.sh` yarıda kesilen indirmenin klasörlerini siler. Yarım kalan paketler: "Tamamla" (yalnız yönetici, tek Agent işlemi, isteği paket ya da komut adı taşımaz) `dpkg --configure -a`, ardından önce benzetimle denenen `--no-remove` ile apt `--fix-broken`, sonra dpkg'nin hâlâ işaretlediği paketleri adıyla yeniden kurmayı çalıştırır; kurulu başka bir paket kaldırılacak ya da değişecekse durur, ayar dosyalarını korur, ilk ayarı hiç bitmemiş programı kapalı tutar; her kurulum ve önizlemesi değiştirilmiş ayar dosyalarını koruyan tek bir bağımsız değişken listesi kullanır; elektrik kesintisinden sonraki açılış, Agent yarım kalan işleme karar verene kadar en çok yedi dakika yeniden sorar; panelin saati süren bir paket komutunu asla durdurmaz (D-022, D-024, D-025, D-056). VPN tek sayfadır; kimin ne yapabileceğine ilişkin sunucu kuralları değişmedi. Yavaş sunucular: kurulumun planının, son denetiminin, DNS kanıtının (kanıtlanmış bir geri almadan sonra en çok iki deneme daha), bileşen listesinin, systemd sorularının ve zamanlı veritabanı yazmalarının kendi, daha uzun sınırları vardır; yanıtsız soru "bilinmiyor"dur, asla "yok" ya da "desteklenmiyor" değildir. CelikDBManager DBM-VERSION-HERE panelin görünümünü (açık ya da koyu) geçiş izninden alır. Düzeltmeler: elle yüklenmiş sertifikayla Güvenlik bölümü; yeniden yüklenen DNS programına durmuş denmez; 68 ret açıklaması panelin her dilinde; Gök, Orman ve Kehribar'ın düğme karşıtlığı; telefon ekranları; parola bağlantıları, API anahtarları ve web postasının kapısı IPv6'yı /64'üyle sayar, parola bağlantıları kendi kapılarının arkasında özetlenir. Panel Türkçe ve İngilizce sunulur; saklanmış İspanyolca ya da Almanca seçim korunur ve İngilizce gösterir (D-057). Sürüm sırası 181 → 182; şema 91'de kalır, geçiş yok (D-025'in durumları: beta.11'den güncelleme saklanan hiçbir veriyi değiştirmez; başarısız bir güncellemeden dönüş güncelleme öncesi anlık görüntüyle; tamamlanmış bir güncelleme geri alınmaz: `rollback.sh` onu reddeder, beta.11'e ancak güncellemeden önce alınmış, bütün sunucunun anlık görüntüsü ya da yedeğiyle dönülür). Açılış yolu: 305,41 KiB ham, 96,03 KiB gzip; oturum açılmış bölüm: 85,34 KiB ham, 29,46 KiB gzip; "Tamamla" için iki rotanın tavanı yükseltildi: ServerSetup 80,50 KiB, ServiceList 81,25 KiB gzip. Hâlâ açık: sürüm notlarının "Bilinen sınırlar" bölümü (önceki betaların sınırları sürer; orada adı geçen üç beta.11 sınırı dışında); her kesinti kendiliğinden düzelmez. **Hiçbir P0 işi kapanmadı.** [Sürüm notları](docs/RELEASE-NOTES-v0.1.0-beta.12.tr.md). Laboratuvar denetimi: notların "Gerçek sistemlerde denenenler" bölümüne bakın. | Aday |

**Açık iş (alpha.95, 17 Ekim 2026): her bileşen için kurulu paket sürümünü okumak.** Bileşen taraması bir sürümü yalnız PHP-FPM ve Node.js için doldurur (çalışma ortamı örneklerinden). Agent'ın birim başına ikili yoklaması bir paket sürümü değildir, birkaç birim için güvenilmezdir ve birimi olmayan araçları kapsamaz; bu yüzden Bileşenler satırları sürümü yalnız bilindiği yerde söyler. Gerçek yanıt yeni bir Agent RPC'si ya da genişletilmiş `dpkg`/`pacman` sorguları ister; henüz hiçbir sürümün parçası değildir ([D-034 değişikliği](docs/DECISIONS.tr.md)). **Güncelleme 2026-10-21: v0.1.0-alpha.97 adayı için kaynakta uygulandı** ([D-036](docs/DECISIONS.tr.md)): bileşen taraması başına paket veritabanının salt-okur bir Agent sorgusu, Bileşenler satırlarında ve her bileşen sayfasında gösterilir; bilinmeyen, bilinmeyen olarak kalır. **Hâlâ açık:** hiçbir kurulu sunucuda ölçülmedi; açık iş ancak sahip Boston ve Frankfurt'ta gerçek sürümleri gördüğünde kapanır. **Güncelleme 2026-10-22: Boston ölçüldü.** Sahibin ekran görüntüsü, Boston'un alpha.97'de olduğunu ve Bileşenler'de gerçek sürümlerin göründüğünü gösterir (PowerDNS 4.8.3, Nginx 1.24.0, PostgreSQL 16.15, certbot 2.9.0, Fail2ban 1.0.2, nftables 1.0.9, cron 3.0pl1, Node.js 24.21.0): D-036'nın kurulu bir sunucudaki ilk ölçümü. **Bundan sonra hâlâ açık:** Frankfurt'un alpha.97 durumu bildirilmedi, bu yüzden açık iş kapanmaz; tek bir sunucunun tek bir ekran görüntüsü de her bileşenin, meşgul bir paket yöneticisinin ya da korunan bir okumanın denetimi değildir. **Güncelleme 22 Ekim 2026 (alpha.98):** sahip Frankfurt'un alpha.98'de olduğunu bildirdi, ama Bileşenler'deki sürümlerini bildirmedi; bu yüzden açık iş açık kalır. **Güncelleme 22 Ekim 2026 (alpha.100; alpha.101 adayıyla kaydedildi):** sahibin Frankfurt ekranı Bileşenler'de paket sürümlerini gösterdi; phpMyAdmin'in kısa biçimi "5.2.2-really…" okunuyordu, çünkü Debian'daki bir "really" sürümü gerçekte dağıtılan sürüme kısaltılmıyordu. Bu, v0.1.0-alpha.101 adayı için kaynakta düzeltildi ([D-036 notu](docs/DECISIONS.tr.md)). Açık iş açık kalır: düzeltilmiş kısa biçim henüz hiçbir kurulu sunucuda görülmedi.

**Aynı adayda kapandı (alpha.98, 22 Ekim 2026): kritik açılış yolunda 0,25 KiB bütçe kalmıştı** (ham 361 KiB'den 360,75). İnceleme turu tavanı yükseltmek yerine yalnız ekranların gösterdiği kodlu retleri "errors" ekran parçasına taşıdı: ham 361 KiB'den 329,16, sıkıştırılmış 110 KiB'den 100,37. **Açık iş (alpha.98):** panel sertifikasının iletişim adresi olarak istediği yönetici e-postasını değiştiren bir ekran yok; kendi e-postasını Hesabım'dan değiştirmenin bir yolu yapılacak. **v0.1.0-alpha.99 adayı için kaynakta kapandı (22 Ekim 2026)** ([D-037 değişikliği](docs/DECISIONS.tr.md)): sahip yapılmasını onayladı ("ok"); giriş yapmış kişi mevcut parolasını verdikten sonra kendi adresini Hesabım'da (ek kullanıcı kişisel menüden) değiştirir ve panel sertifikasının reti oraya yönlendirir. alpha.98'de açıktı. **Hâlâ açık:** hiçbir kurulu sunucuda ölçülmedi.

Yeni test eklemeden önce hangi açık kabulün kapanacağı belirtilir.
Geçen deney, ancak ilgili değişiklik veya adı konmuş belirsizlik nedeniyle tekrarlanır.
Kanıt saklanıp kontrol edildikten sonra geçici konuklar durdurulur ve doğrulanmış
geçici diskleri temizlenir; kurtarma malzemesi ve sahibin verisi korunur.

**Bitiş tarihi:** mevcut kanıtla belirlenmiş değil. Kalan uygulama ve deney altyapısı
açıkları varken güvenilir yüzde veya kesin tarih verilemiyor. Bağımsız DNS yolu ve
eksik deney kapsamı doğrulandığında süre yeniden değerlendirilir; bitiş, küçük
commit sayısına değil mevcut kabul koşullarının karşılanmasına bağlıdır.

### Yapay zekâ asistanı aşaması — işlem/kurtarma temelinden sonra

Kullanıcının istediği yapay zekâ asistanı planda: gözlenen durumu açıklayacak,
kullanıcının yetkilendirdiği panel işlerini aynı türlenmiş ve kapsamı sınırlı
işlem API'leriyle yapmasına yardımcı olacak. Planı gösterecek, izinleri koruyacak,
işlem kimliğini kaybetmeyecek ve doğrulanmış sonucu bildirecek. Kabul deneyleri;
izin reddini, kullanılamayan hizmeti, kesilen isteği ve ikinci değişiklik üretmeyen
tekrarı kapsamalı. Sınırsız root, eksik kanıt uydurma, lisans atlama veya kurulu
panel güncellemesi başlatma yetkisi almayacak. Yapay zekâ entegrasyonu kuralları
belli kurtarmanın yerine geçmez; bu incelemede uygulanmış sayılmıyor.

---

## Sürüm Merdiveni

Aşağıdaki sürüm merdiveni önceki aşamaların tarihsel kaydıdır. Geçmiş başarılı
kurulum sonuçları ve mimari değerlendirmeler, 14 Eylül dayanıklılık sözleşmesinin
karşılandığını göstermez; bu kabul çalışması açık kalmaktadır.

Varış noktası: **v1.0 — bir yabancının temiz VPS'e dakikalar içinde kurabildiği,
üzerinde gerçek hosting işi yürütebildiği ve güvenebildiği panel.** Aşağıdaki her şey o yolun taşı.

17 Temmuz güncellemesiyle merdivene üç yeni gereksinim işlendi — muğlak "ileride" değil, basamak basamak:
1. **Panel-içi yardım/ipuçları:** temel taşları v0.2.5'te (mevcut borç kalemlerinin doğal uzantısı olarak),
   kullanıcıya dönük içerik v0.3'te, yardım merkezi + sihirbaz + palet v0.6–0.9'da.
2. **Bayi + müşteri birinci sınıf deneyim:** kapı açan dilim v0.2.5/B1'de, gövde v0.3'te
   (tahsilat yetkisi dahil), `additional_user` gerçek özelliği v0.35'te.
3. **Ücretsiz katmanlı abonelik/plan sistemi:** veri modeli + dönem/iptal/askı makinesi + ödeme defteri +
   bayi havuzu v0.3'te, "her vaat uygulanır ya da silinir" dürüstlüğü v0.35'te, ödeme sağlayıcı kararı
   (iade/chargeback dahil) v0.5'te, self-signup + kötüye kullanım freni v0.6–0.9'da.

### ✅ v0.0 — Devralma *(3 Temmuz 2026)*
~23 bin satır devralındı: mimari sağlam (Panel + root Agent, SQLite) ama güvensiz
(açık TCP agent, SQL injection, kimlik doğrulama yok) ve arayüz sahte veriyle dolu.
Karar verildi: devam, sıfırdan yazma yok.

### ✅ v0.1 — Güvenli Çekirdek + Kanıtlı Golden Path *(3–10 Temmuz 2026 — tarihsel v0.1.0 aşaması)*
Sekiz gün, dört cephe, hepsi push'lu:
- **Güvenlik (Faz 0):** agent Unix socket + token arkasında · oturum kimliği (argon2id) + 2FA/TOTP ·
  SQL injection temizliği · CSRF/başlıklar/hız sınırı · gosec yüksekleri kapandı · sızmış parola etkisiz.
- **Barındırma çekirdeği (Faz 1–3):** domain tipleri (php/statik/node/proxy/yönlendirme) + alt alanlar ·
  gerçek oto-yenilemeli SSL · otoriter DNS (PowerDNS/SQLite eşitleme, DNSSEC, DANE) ·
  tam posta yığını (TLS+SNI, kimlikli gönderim 587/465, DKIM imzalama, sunucu politikası,
  teslim edilebilirlik sağlık ekranı) · veritabanları v2 · tek tık WordPress · cPanel içe aktarıcı v1 ·
  hesaplar (yönetici/bayi/müşteri, planlar, kotalar, yerine-geçme) · haklar + WireGuard VPN ·
  saklama süreli zamanlanmış yedek · denetim günlüğü · güvenlik duvarı (varsayılan-reddet) ·
  servis kaldırma · otomatik güvenlik yaması · yönetilen vendor depoları (PGDG sürüm seçimi).
- **İşletim (Faz 2):** `install.sh` (tek komut → giriş ekranı) · anlık görüntülü `update.sh` · `rollback.sh` ·
  systemd unit'leri · **golden path Ubuntu'da uçtan uca kanıtlı**: temiz kurulum → domain → HTTPS →
  dünyaya cevap veren kendi DNS'i → Gmail INBOX'a DKIM imzalı posta.
- **Ürün ve tasarım:** Plesk yoğunluğunda arayüz, açık/koyu, TR+EN · tasarım sistemi claude.ai/design'da
  (tasarım döngüsü: tarif et → ajan gerçek bileşenlerle çizer → süz → yayınla) · self-hosted marka
  fontları · tüm sayfalarda yeni ölçek · kurulum yolculuklu canlı pano.
- **Alfa çalışma modeli (D-008):** operatör paneli gerçek müşteri gibi sürer; çarptığı her duvar ürün
  düzeltmesi olur. İki günde ~20 gerçek hata bu yolla bulunup yayınlandı.

**Çıkış ölçütü karşılandı:** golden path uçtan uca kanıtlı (Ubuntu) · panel kendi güncellemesini taşıyor · alfa modeli işliyor.

### 🔶 v0.2 — Alfa Tamam: Debian Yeniden-Kanıtı *(tarihsel aşama; güncel öncelik yukarıda)*
Aynı golden path, üretim VPS'inde (Debian 13) **tamamen panel tıklamalarıyla** yeniden kanıtlanacak:
- ✅ Yalnız-panel kurulum (sıfır ek paket) · ✅ PowerDNS panelden kuruldu ·
  ✅ yönetim sayfası dürüst (config görünürlüğü, çalışan onarım)
- ⏳ Sıradaki tıklamalar: otomatik onarım → ilk domain → panel Let's Encrypt sertifikası →
  kayıt operatörüne DS kaydı → web sunucusu + canlı site → posta yığını → **Debian'dan Gmail INBOX**
- Çıktıkça kalan alfa pürüzleri + `autodiscover` (posta istemci otomatik ayarı)
- Dış engel: kayıt operatöründeki alan adı askısı (operatörün işi)

**Çıkış ölçütü:** bir ziyaretçi `https://celikpanel.cloud`'u açabiliyor ve oradan atılan posta Gmail
INBOX'ına düşüyor — yapılandıran her tıklama panelde, hiçbiri kabukta değil.

### 🩺 v0.2.5 — Borç Ödeme (Otopsi reçetesi) + Temel Taşlar
11 Tem 2026 adli denetimi ([AUTOPSY](docs/AUTOPSY.tr.md)) canlı kırıklar ve yapısal borç çıkardı;
karar: **refaktör, rewrite değil.** B0 (kanamayı durdur: ölü TypeID sabitleri, admin-olmayana kırık
Databases sayfası, ölü kod) aynı gün kapandı. Kalanı sırayla: **B1** tek API (v2→v1, kiracı kapsamı
auth'tan, OpenAPI + üretilen istemci) · **B2** route+authz tablosu · **B3** servis bilgisinin tek
sahibi katalog · **B4** UI disiplini (tek Button/fmtBytes/modal) · **B5** golden-path smoke CI.

Üç yeni gereksinimin temel taşları **ayrı iş olarak değil, B1–B5'in doğal uzantısı olarak** bu basamağa döşenir
(sonradan eklenirse hepsi ikinci kez kırılır):
- **B1'e ek — hata sözleşmesi:** tüm hata gövdeleri `{code, message, hint?, action?}` standardına geçer.
  `code` makine-okur sabittir (örn. `DNS_SERVER_REQUIRED`), `hint` i18n anahtarıyla ön yüzde çözülür,
  `action` panel-içi link olabilir ("PowerDNS kur" → /services). Tüm bilinçli retler kodlu: D-009 409'u,
  kota 409'ları, çakışma grupları, entitlement 402'si. Ön yüzde tek `ErrorBanner` bileşeni; hata gövdesi
  OpenAPI şemasında tanımlı — üretilen istemci bir kez doğru doğar.
- **B1'e ek — Databases self-servisinin önü:** sunucu-kaydı admin'de kalır; DB/kullanıcı CRUD uçları
  kiracı kapsamıyla müşteri+bayiye açılır; `nav.ts` geçici admin kilidi kalkar; phpMyAdmin vekili
  sahiplik doğrular. (v0.3'ün gerçek ön koşulu — sert kısıtın nedeni budur.)
- **B2'ye ek — fail-closed rol:** kullanıcı kaydı okunamayan istek boş rolle asla ilerlemez (bugün
  `middleware.go`'da Role='' ile devam ediyor). Route+authz tablosunun üstüne **rol×uç matris testi**:
  `--demo` tohum hesaplarıyla her (uç × admin/bayi/müşteri/anonim) hücresi beklenen 200/403/404'e
  karşı doğrulanır; tabloya kayıtsız uç testte fail eder.
- **B3'e ek — Setup Journey dürüstlüğü:** journey adımları paket varlığından değil, katalogdan gelen
  gerçek servis durumundan (kurulu + etkin + koşuyor) okunur. Saha kanıtı zaten var: Hostinger Arch
  imajındaki uyuyan bind "DNS kuruldu: Done" saydı (16 Tem). Bu senaryo B5 smoke'una regresyon olarak girer.
- **B3'e ek — katalogda tür ayrımı + "kurulu-önce" varsayılan (20 Tem, D-010):** `ManagedService`'e
  `Kind` (service/runtime/tool) ve `Role` alanları girer; php-fpm ve yeni **node** kalemi `Kind=runtime`,
  phpMyAdmin/phpPgAdmin `Kind=tool` olur. Satır çizimi `Kind`'e dallanır ve `Daemonless = len(SystemNames)==0`
  sezgisi silinir (bugün üç ayrı şeyi işaretliyor). **Sürümler satır değil, satırın içinde** (sürüm
  çekmecesi) — liste patlaması kaynağında kesilir. Servisler sayfası "kurulu-önce": "kurulu olmayanı gizle"
  varsayılan AÇIK, kategoriler katlı, arama her zaman tüm katalogda ve ikisini de geçersiz kılar. Ayrı
  `/runtimes` ya da `/apps` sayfası açılmaz.
- **B3'e ek — sürüm birinci sınıf + Node katalogda ilan edilir:** tek agent sözleşmesi
  `Agent.ListServiceInstances(id)` her örnek için Version/Unit/Path/Managed/SizeBytes döner
  (`DetectInstalledPHPVersions` ve `ListNodeVersions` bunun ilk iki uygulaması); `extractVersion` switch'i
  ve `"default"` sentinel'i gider. **Node.js yeteneği zaten kodda var** (`runtime_rpc.go`, `app_rpc.go`)
  ama katalogda ilan edilmiyor — yeni kod değil, görünürlük işi. node kalemi web sunucusunu `Requires` ile
  şart koşar (bugün hiçbir yerde ifade edilmeyen reverse-proxy gereksinimi deklaratif olur).
- **B3'e ek — PHP çoklu-sürüm gerçek olur (Sury):** D-002 "✅ yapıldı" diyordu ama yalnız yarısı yapılmış —
  tespit ve site başına seçim çalışıyor, çoklu sürüm KURULUMU yok (`php-fpm`'de `Repo` tanımlı değil,
  kodda `sury` geçen tek satır yok). PGDG için var olan `ManagedRepo` mekanizması php-fpm'e uygulanır:
  Debian/Ubuntu'da yan yana `php8.x-fpm` panelden kurulur; Arch'ta dürüstçe "tek dağıtım sürümü" denir.
  "Seçici var, seçenek yok" hali biter.
- **B3'e ek — runtime kurulumunun tek adresi + sahiplik defteri:** `AdminNodeInstall` (HostingTypePanel)
  silinir; kur/kaldır yalnız Servisler'deki sürüm çekmecesinde (sürüm uçları parametreli — Hestia 5050'ye
  düşülmez). Serbest semver kutusu kalkar, agent LTS listesini çeker (3-5 adlandırılmış seçenek).
  "Sistem yorumlayıcısı" kaçağı kaldırılır — panel yalnız kendi kurduğuyla çalışır. `site_runtimes`
  defteri + `RuntimeUsage`/`Dependents`: kullanımdaki sürüm/servis kaldırılamaz, B1 sözleşmesiyle kodlu
  ret (`RUNTIME_IN_USE`, `SERVICE_HAS_DEPENDENTS`) + engelleyen site listesi döner (bugün 40 site
  kullanırken php-fpm tek tıkla kaldırılabiliyor).
- **B3'e ek — proje tipi tek kaynak + Node oluşturmada seçilebilir:** `CreationProjectTypes` (3 tip) ile
  `validProjectTypes` (5 tip) tek `ProjectTypes` tablosundan türetilir. Add Domain'e "Node.js Uygulaması"
  kartı gelir (alan adı + sürüm + başlangıç komutu; port otomatik). Ön-denetimler tablodan okunur; node
  için de web sunucusu şartı **kaydetmeden önce** kodlu retle döner — bugünkü "PHP'de düğmeyi kapat,
  Node'da kaydet ve agent'ta patlat" asimetrisi kod düzeyinde imkânsızlaşır. Çalışan uygulamalar Node
  runtime satırının altında sayılır ("3 uygulama · 1 hatalı") ve domain'e link verir.
- **B4'e ek — yardım katmanının atomu:** `ui.tsx`'e tek Tooltip/InfoTip bileşeni (HelpCircle + i18n'li
  açıklama, klavye erişilebilir); mevcut 6 Info callout ve ≥10 kritik "ne bu?" alanı (DNSSEC DS, DKIM,
  catch-all, SNI…) taşınır. Yeni ipucunun tek bariz yolu bu bileşendir.
- **B4'e ek — i18n disiplini:** JSX'te çıplak string yakalayan lint (App.tsx'teki "Coming soon..." gider;
  vsftpd yer tutucusu ya dürüst i18n'li EmptyState olur ya nav'dan düşer) · en.ts/tr.ts anahtar eşitliği
  kontrolü (`tools/check-i18n`) CI'da — eksik anahtar sessizce İngilizce'ye düşemez.
- **B5'e ek — framework adı CI kapısı (D-011):** Go kaynaklarında
  `laravel|symfony|django|nextjs|ghost` grep'i sıfır eşleşme vermeli (i18n dizeleri hariç). Kural
  Markdown'da kalırsa iki yıl dayanmaz; enum sabiti/DB kolonu/API değeri/systemd unit adı bir kez
  framework adı taşıdığında katalog örtük olarak doğar ve DB'de kalıcılaştığı için geri alınamaz.
- **Sürüm tekliği + CHANGELOG:** annotated git tag (ilk aday v0.2.0) · sürüm `-ldflags` ile iki binary'ye
  gömülür, `/api/v1/panel/version`'dan servis edilir, Layout.tsx'teki sabit "v0.1.0" silinir · Keep-a-Changelog
  biçiminde CHANGELOG.md + CHANGELOG.tr.md başlar; `update.sh` çıkışında "değişiklikler: CHANGELOG.md" basılır.

**Çıkış ölçütü:** AUTOPSY B1–B5 kapalı · rol×uç matrisi CI'da koşuyor ve hiçbir uç anonim/boş-rol için
200 dönmez · tüm 4xx ön-denetimleri kodlu, ErrorBanner çeviriyor · `panel --version`, UI alt bilgisi ve
git tag aynı diziyi söylüyor · web'de i18n dışı kullanıcıya görünür İngilizce string sayısı 0 (lint CI'da) ·
müşteri rolüyle DB oluştur → phpMyAdmin'e gir → başkasının DB'sine erişim 404 (üçü de B5 smoke'unda) ·
**temiz sunucuda Servisler sayfası en çok 4 satır** (kurulu olmayan hiçbir kalem çizilmez) · Node sürümü
kurmanın panelde tek yolu Servisler'dir (`AdminNodeInstall` kod tabanında yok) · Add Domain'den tek formda
çalışan Node sitesi kuruluyor ("önce statik kur sonra tipi çevir" adımı yok) · Debian'da panelden ikinci bir
PHP sürümü kurulup bir siteye atanıyor (Sury), Arch'ta aynı ekran dürüstçe "tek dağıtım sürümü" diyor ·
kullanımdaki PHP sürümünü/servisi kaldırma denemesi kodlu retle dönüyor ve engelleyen site listesini
gösteriyor · proje tipi listesi tek dosyada; her ölçüt iki test sunucusunda doğrulanmış.
**Sert kısıt: v0.3, B1 bitmeden başlayamaz.**

### 🚨 v0.2.6 — Emanet Edilebilirlik Zemini *(yeni basamak, 25 Tem 2026)*
Yol haritası hazırlanırken yapılan kod denetimi **üç canlı veri-kaybı/yalan kusuru** buldu. Bunlar
sıradaki her özelliğin önüne geçer: bir panel, müşterinin sitesini emanet edilebilir olmadan satılamaz.
Üçü de kodda doğrulandı, tahmin değil.

**Zeminin üç deliği:**
1. **"Tam yedek" veritabanını içermiyor.** `createFullBackup`, kendi yorumuyla birlikte dosya
   yedeğine düşüyor (*"For now, just backup files"*). Riskli bir değişiklik öncesi "Tam yedek" alan
   operatör, geri yüklediğinde veritabanını geri alamaz — güvenlik ağı kılığında sessiz veri kaybı.
   Aynı sebeple `full_` arşivinin geri yüklenmesi de yalnız dosyaları döndürür.
2. **Geri yükleme yanlış veritabanının üzerine yazabiliyor.** Hedef ad, dosya adından alt çizgiyle
   bölünüp ilk parça alınarak çıkarılıyor: `wp_site1` veritabanının yedeği `wp` adlı veritabanına
   dönüyor. Alt çizgi veritabanı adlarında yaygın olduğu için bu, **başka bir müşterinin verisinin
   üzerine yazmak** demektir.
3. **Kurulum, servisin başlayıp başlamadığına bakmıyor.** `systemctl enable --now` sonucu yutuluyor
   ve ardından koşulsuz "kuruldu" deniyor. Anayasanın birinci kuralı ("kurulunca çalışır") tam da
   kurulum anında ölçülmüyor.

**Zeminin dört yapısal eksiği:**
4. **Şablon düzeltmeleri eski sitelere ulaşmıyor** (config drift, AUTOPSY C bölümü). Kapatılmış iki
   güvenlik bulgusu — `.env`'in düz metin sunulması ve PHP kaynağının indirilmesi — düzeltmeden ÖNCE
   oluşturulmuş her sitede hâlâ açık. "Tüm vhost'ları yeniden üret" yolu yok.
5. **Dört site ayarı sunucuya hiç gitmiyor.** Belge kökü, www/https yönlendirmesi, HSTS/zorunlu-HTTPS
   ve alan takma adları veritabanına yazılıyor, nginx'e ulaşmıyor. Operatör ayarı değiştiriyor, ekran
   onaylıyor, sunucu eskisini sunmaya devam ediyor.
6. **SSL kaldırmak vhost'u yenilemiyor** — bir sonraki yeniden yüklemede patlamaya hazır yapılandırma
   bırakıyor.
7. **Apache koltuğu alıyor ama Apache yazıcısı yok.** Tek vhost üreteci nginx'e ait
   (`internal/services/nginx_generator.go`, şablon dizini yalnız `nginx/`). Apache kurmak 80 portunu
   karartır. Yazıcı yazılana dek satır dürüstçe reddedilmeli.

**Çıkış ölçütü:** "Tam yedek" arşivi açıldığında içinde veritabanı dökümü VAR ve her arşiv kendi
içindekiler dosyasını taşıyor · geri yükleme hedefi dosya adından tahmin edilmiyor, içindekiler
dosyasından okunuyor (alt çizgili ad iki sunucuda da doğru veritabanına dönüyor) · geri yükleme
öncesi otomatik anlık görüntü alınıyor · kurulum, başlatma başarısızsa "kuruldu" demiyor ve günlük
kuyruğunu gerekçe olarak gösteriyor · panelden değiştirilen dört site ayarı sunucuda ölçülebiliyor ·
SSL kaldırıldıktan sonra `nginx -t` geçiyor · tek vhost yazıcı kaldı ve "tüm siteleri yeniden üret"
düğmesi eski siteleri de düzeltiyor (iki eski güvenlik bulgusu eski sitelerde de kapanıyor) ·
Apache satırı yazıcı yokken kodlu retle kapalı · CI gerçek bir panel açıp bu ölçütlerin duman
betiklerini koşuyor. **Sert kısıt: v0.3 bu basamak bitmeden başlayamaz.**

### v0.3 — Çok Kiracılı Gerçeklik
Birden fazla kiracıya utanmadan satabilmek. Dört ayak: müşteri ve bayi kendi başına yaşayabiliyor;
plan/abonelik makinesi "ücretsiz katman + ücretli plan"ı **girişten çıkışa** ifade edebiliyor
(satın alma kadar iptal de birinci sınıf); cPanel'den gelenin ilk hafta aradığı asgariler yerinde;
ilk gerçek kiracıdan önce üretim güveni tamam.

**Müşteri ve bayi birinci sınıf:**
- Müşteri kendi aboneliğini görür: `GET /api/v1/my/subscription` (B1 kiracı kapsamı üstüne) — plan adı,
  kotalar, canlı kullanım (domain/DB/mail sayısı + ölçülen disk). Dashboard'a "Planım" kartı: doluluk
  çubukları, %80 üstü uyarı rengi, "Yükselt" düğmesi. 409 kota hatası ekrandaki sayılarla tutarlıdır.
- Parola kurtarma: tek kullanımlık, 15 dk ömürlü, argon2id-hash'li token; posta panelin kendi MTA'sından.
  E-posta doğrulama gelir — doğrulanmamış adrese sıfırlama gönderilmez.
- Davet akışı: kullanıcı oluşturmada parola opsiyonel; verilmezse hesap "pending" açılır, ilk-parola
  bağlantısı postayla gider. Bayi müşterisinin parolasını hiçbir kanaldan görmez/iletmez.
- Parola değişimi ve sıfırlama, hedefin diğer tüm oturumlarını düşürür ("sızmış parola etkisiz" sözünün
  tamamlanması — bugün açık oturum parola değişiminden sağ çıkıyor).
- Impersonation hesap verir: `impersonate.start/stop` audit_logs'a yazılır; bürünme altındaki eylemlerde
  `acting_as` alanı gerçek operatörü işaretler; panelin üstünde kalıcı "X olarak görüntülüyorsunuz — çık" şeridi.
- **Bayi tahsilat yetkisi:** bayi, kendi ağacındaki abonelikler için askıya alma/devam ettirme,
  "ödendi işaretle" ve plan değiştirme çağırabilir (B1 kiracı kapsamı süzer); hepsi `acting_as`'lı
  audit'e düşer. Müşterisinin abonelik + ödeme durumunu bayi de görür. Ödemeyen müşterisini kesemeyen
  bayi tahsilatı operatöre taşır — "bayi birinci sınıf" sözü tahsilatsız yarımdır.
- Rol-farkındalıklı onboarding (mevcut journey kart deseni, kütüphane yok): müşteri için "ilk domain →
  SSL → ilk posta kutusu → istemcini bağla"; bayi için "plan → ilk müşteri → abonelik". Canlı tamamlanma
  izler, bitince kaybolur.
- Sayfa başı açıklamalar: 12 rota + 8 domain sekmesi için birer-iki cümle TR+EN (`pages.<id>.desc`).
  Kısıt üreten 5 yere "Neden?" açıklaması (D-002, D-003, D-009, çakışma grubu, pkg desteği) — metinler
  DECISIONS kayıtlarıyla tutarlı; kısıt açıklamasız duvar olarak çarpmaz.

**Plan ve abonelik makinesi (ücretsiz katmanın temeli):**
- Planlara fiyat: `service_plans`'a `price_cents, currency, billing_period, is_free, is_public, sort_order,
  kdv_included`. Admin "Free — 1 domain, 0₺" ve "Pro — 10 domain, X₺/ay" planlarını panelden tanımlar;
  ürün fiyatları kod sabitinden DB'ye taşınır. Müşteri kendi planının adını ve fiyatını görür.
- **Sunum defteri (D-017 / D-014'ün eksik halkası):** `plan_offerings` (plan ↔ teklif-kimliği) tek
  kanonik uzayda — `component:<id>[:<sürüm>]`, `integration:acme:<id>`, `product:<id>`. Her seçici uç
  (php sürümleri, node sürümleri, SSL sağlayıcıları) çağıranın etkin kümesine süzülür: mevcut(admin) ∩
  plan(bayi); eylem uçları `NOT_OFFERED` kodlu retle yeniden doğrular. Kısıt bildirmeyen plan her şeyi
  sunar (geriye dönük kırılma yok); admin kayıt-defteri kalemlerini (örn. bir CA'yı) sunucu genelinde
  kapatabilir. Çıkış ölçütü: bayi planından PHP 7.4'ü ve ZeroSSL'i çıkarır → müşterisinin seçicilerinde
  görünmez, API'den denerse kodlu ret + audit.
- **Dönem modeli** ("yükselttim, ne ödüyorum?" sorusunun cevabı): abonelikte `current_period_start/end`;
  kural en basit dürüst olandır ve DECISIONS'a yazılır — yükseltme anında yeni dönem başlar (kıst yok,
  bu açıkça ilan edilir); düşürme ve iptal dönem sonunda uygulanır; `expires_at` dönem ucundan türetilir.
  v0.5 webhook'u bu alanları uzatır — tanımsızlığın üstüne sağlayıcı entegrasyonu kurulmaz.
- Abonelik askısı gerçek etki üretir (bugün `status`/`expires_at` ölü alan): suspended/expired abonelikte
  yeni kaynak 403, vhost'lar geri-alınabilir "hesap askıda" sayfasına döner, posta teslimi durur (kutular
  silinmez). `expires_at` geçmiş abonelikler günlük döngüde expired'a çekilir + grace period alanı.
  Manuel "ödendi işaretle" düğmesi aynı makineyi sürer — ödeme sağlayıcı kararı v0.5'te, makine bugünden çalışır.
- **İptal birinci sınıftır** ("veri rehin tutulmaz" sözünün abonelik hali): müşteri-tetiklemeli
  "dönem sonunda iptal" (`cancel_at_period_end`); dönem sonunda otomatik Free'ye düşüş. Kullanım Free
  kotasını aşıyorsa makine kilitlenmez: **zorunlu-düşürme modu** — kaynak silinmez, aşan kısım dondurulur
  (yeni kaynak 403 + aşan vhost'lar askı sayfası) + taşan kaynak listesi + X günlük tasfiye süresi +
  bilgilendirme postası. `subscription.cancel` audit'e düşer. (Aynı mod v0.6'daki trial bitişini de sürer —
  insansız düşürme 409'a çarpıp sonsuza dek Pro'da kalamaz.)
- Plan değiştirme (yükseltme monetizasyonun ana akışıdır): `PUT /api/v1/subscriptions/{id}/plan` — kotalar
  plandan yeniden kopyalanır; **insanlı** düşürmede mevcut kullanım > yeni kota ise 409 + taşıran kaynak
  listesi; **insansız/zorunlu** modda yukarıdaki dondurma kuralı. Audit'e `subscription.plan_change`.
  Müşterinin "Yükselt" talebi ilk aşamada operatöre bildirim üretir.
- **Ödeme defteri** (manuel modda bile ödemenin izi kalır): `payments` tablosu
  (subscription_id, amount_cents, currency, period, method=manual|provider, marked_by, created_at).
  "Ödendi işaretle" bu tabloya yazar; v0.5 webhook'u aynı tabloyu besler. Müşteri "Planım" kartının
  altında ödeme geçmişini görür + yazdırılabilir basit makbuz. "Ne ödedim, ne aldım" panelden cevaplanır.
- **Süre bildirimleri** (en ucuz tahsilat aracı): `expires_at`−7/−3/−1 gün ve grace başlangıcında
  müşteriye (bayili senaryoda bayiye de) panelin kendi MTA'sından posta; askı anında "neden + nasıl açılır"
  postası. Müşteri askıyı ziyaretçisinden değil postasından öğrenir.
- **Bayi havuzu bir plan türüdür** (ticari hayatı olan kota): `reseller_pools` (max_customers, toplam
  disk/domain/DB) bayi planına bağlanır — havuz boyutları + fiyatı bayi planında yazar; "Yükselt" akışının
  bayi sürümü havuzu büyütür. Abonelik açılırken bayinin ağacındaki toplam taahhüt havuzla karşılaştırılır,
  aşımda 409 + kalan-havuz mesajı; Users'da doluluk çubuğu. **Zincir kuralı** (DECISIONS'a): bayi askıya
  düşerse ağacında yeni kaynak 403, ama mevcut müşteri siteleri/postası grace sonuna dek yaşar — masum
  son-müşteri bayisinin borcu yüzünden anında karartılmaz.
- Bayiye ait plan: ölü `service_plans.owner_id` canlanır — bayi kendi planını kurar (kotalar havuzunu
  aşamaz), listede global + kendi planlarını görür, yalnız kendi müşterisine atar; "apply to subscribers"
  kopyalaması owner kapsamına saygılıdır.
- **Lisanslı ürünler ve satış zinciri (D-012, 20 Tem — üçüncü-taraf baştan kapsamda):** hak, disk gibi bir
  **havuz** olur; `reseller_pools` deseni ürünlere genişler (admin kontenjanı → bayi → müşteri; admin
  doğrudan müşteriye de satabilir). Ürün tanımına `license_model {server|seat}` + `seat_unit
  {mailbox|site|subscription|server}` girer — *seat* modelinde fazla tahsis gerçek para ve lisans ihlali
  olduğundan havuz sertçe uygulanır (kodlu ret, uyarı değil). Lisans anahtarı A4'ün `enc:v1` mekanizmasıyla
  mühürlenir. Fiyat tek sayı olmaktan çıkar (satıcı→admin, admin→bayi, bayi→müşteri; bayiye-ait-plan
  deseniyle aynı). Görünürlük hakkı izler: bayi almadıysa müşterisi ürünü hiç görmez (bayi isterse
  "satın al" tanıtımını açar). Kurulu olmayan ürüne hak satılamaz → kodlu ret. Geri alma, abonelik
  askısıyla AYNI kural (yeni tahsis 403, mevcut kullanım grace sonuna dek yaşar, veri silinmez).
  **Dürüstlük sınırı UI'da ve dokümanda yazar:** panel yalnız kendi tahsis kaydını uygular; satıcı farklı
  sayabilir (mutabakat ekranı gösterilir ama fatura satıcının gerçeğidir) ve **alt-lisanslama hakkı
  operatörle satıcı arasındadır** — panel bunu doğrulamaz, doğruladığını iddia etmez.
- Faturalama defteri: `plan.create/update/delete`, `subscription.plan_change`, `subscription.cancel`,
  `subscription.suspend/resume`, `quota.exceeded` audit olayları — "bu kota ne zaman, kim tarafından
  değişti" sorusu ihtilaf sorusudur, kayıtsız kalınmaz.
- **Mağaza seçki ilkesi (operatör, 24 Tem): farklılaşma, herkesin sunduğunu sunmakta değil,
  görmezden geldiği MÜKEMMEL açık kaynak alternatiflerini birinci sınıf sunmaktadır.** "Birçok panel
  hep aynı şeyleri sunuyor; her alanda güzel alternatifler var, bunları sunmamız gerekir." Mağaza
  kataloğu kurulurken her kategoride yerleşiğin yanına modern FOSS alternatifi bilinçle aranır.
  İlk adaylar (operatör kararı 24 Tem: grommunio elendi — kendi vendor deposuna + ağır dağıtıma
  özgü yığına bağlı olması "her Linux'ta tek yol" ilkesine aykırı): Stalwart (tek-binary modern posta
  sunucusu — taşınabilir) · restic/borg (yedekleme) · Uptime Kuma (izleme). Her aday, girmeden önce canlı
  paket/depo doğrulamasından geçer (Buypass dersi: dış uç da bayatlıyor) VE dağıtımdan bağımsız
  kurulabilmelidir (D-004: dağıtıma özgü çözüm kabul edilmez; webmail için Roundcube resmi
  tarball'ı — Node deseni — çekirdek yol oldu).

**Barındırma asgarileri (cPanel'den gelenin ilk haftası):**
- FTP (vsftpd) uçtan uca — ölçütlü: domain başına hesap, site kullanıcısının docroot'una chroot,
  **FTPS zorunlu** (düz FTP reddedilir — güvenlik varsayılandır). Kanıt: FileZilla ile bağlan → yükle →
  site canlıda değişir; chroot dışına çıkma denemesi başarısız.
- Webmail (Roundcube) — ölçütlü: katalogdan tek tık kurulum; `webmail.<domain>` vhost + Let's Encrypt +
  Dovecot bağlantısı otomatik. Kanıt: panelde açılan posta hesabı, kabuğa hiç dokunmadan webmail'den
  Gmail'e posta atıp cevabını okuyor. (Roundcube "panel için" değil "panelin kurduğu servis"tir — dış
  bağımlılık yasağına dokunmaz.)
- Dosya yöneticisi cilası — üç ölçülebilir kalem: (1) zip/tar.gz yükle-ve-aç + seçileni sıkıştır-indir,
  (2) metin dosyası yerinde düzenleme (sahiplik/izin korunur), (3) izin görüntüle/değiştir (777'ye uyarı).
  Kanıt: bir WordPress tema zip'i yalnız dosya yöneticisiyle kurulup sitede görünüyor.
- Gürültülü komşu freni: site/abonelik başına systemd slice (CPUWeight + MemoryMax, plan alanı olarak;
  alan ancak uygulamasıyla birlikte gelir — ölü alan doğmaz). PHP-FPM havuzları ve `celikapp-*` unit'leri
  ilgili slice'a bağlanır; CloudLinux lisansı gerekmez. Kanıt: bir kiracıda sonsuz döngü PHP koşarken
  komşu site <1 sn açılıyor.
- OS seviyesinde disk uygulaması (ROLES ertelenenleri) · cPanel içe aktarıcının **gerçek** müşteri
  arşiviyle kanıtı (DB kullanıcıları dahil) · WordPress Toolkit derinliği (güncelleme, sertleştirme,
  klon/staging).
- **Framework barındırma ilkelleri (D-011, 20 Tem):** Laravel/Symfony/Django'yu katalogsuz barındırmanın
  önündeki dört gerçek engel — hiçbiri framework'e özel değil, hepsi eksik *jenerik* yetenek:
  (1) **docroot alt dizin seçimi** — bugün `public_html`'e sabit; açılır kutu framework adı değil YOL
  değeri listeler (`(kök) | public | public_html`). (2) **Site kullanıcısı kimliğiyle komut ucu** —
  `composer install`, `artisan migrate`, `npm ci` çalıştırabilmek (bugün kod tabanında `composer` sıfır
  kez geçiyor; kullanıcı SSH'a itiliyor). Çıktı akışlı, zaman aşımlı, audit'li. (3) **Uzun süreli süreç
  (queue worker)** — bugün üç bağımsız engel var: `RunAsUser: "www-data"` sabiti, `req.Port <= 0` reddi,
  `project_type == "node"` kilidi; `celikapp-*` unit soyutlaması portsuz/site-kullanıcılı işçiyi de
  taşımalı. (4) **Site cron'u** — scheduler ayrı bir kavram değil, sıradan bir crontab satırı.
  Bunların üstüne **preset**: framework varsayılanlarını forma ÖN-DOLDURAN düğme (tip değil, kurucu
  değil); D-011'in yapısal saflık şartına tabidir — tek yeni alan ya da tek `if framework ==` dalı
  gerektiren preset reddedilir, preset sayısı 3'ü aşarsa strateji tartışması açılır.
- **DNS sağlayıcı soyutlaması (D-009 yeniden tartımı + 18 Tem operatör kararı):** DNS bir SEÇİM olmalı,
  dayatma değil. Panel bugün tam kayıt setini hesaplayıp tek yere (kendi PowerDNS'i) yazıyor; o "yazıcı"
  takılabilir kılınır — üç arka uç, operatör seçer (domain başına da olabilir):
  (1) **Kendi PowerDNS'i** (varsayılan, sıfır-bağımlılık: her şeyi tek kutuda isteyen için — panel
  otoriter, ns1/ns2 bu sunucu);
  (2) **Cloudflare-sınıfı yönetilen DNS** (operatör API token'ı verir — DNS-edit kapsamlı; panel AYNI kayıt
  setini PowerDNS SQL yerine sağlayıcının API'sine yazar; zone yoksa oluşturur). **Güvenlik için önerilen
  yol** ve operatörün 18 Tem gözlemi: :53 kutuda açık kalmaz, DDoS'u Cloudflare yutar, tek-nokta arıza
  kalkar. Plesk'in "Cloudflare DNS Integration" eklentisinin dürüst çekirdek karşılığı;
  (3) **Dış/elle** (panel hiçbir şey yazmaz; "şu kayıtları girin" listesi + mail-auth'taki canlı doğrulama).
  Downstream'in tamamı (mail-auth kayıtları, HTTP-01 sertifikası, panel hostname'i) değişmeden çalışır —
  çünkü değişen yalnız yazıcı, hesaplanan kayıt seti aynı. **Otomatikleştirilemeyen TEK adım dürüstçe
  söylenir:** registrar'daki nameserver delegasyonu (celikhost.com'un NS'ini Cloudflare'e ya da bu sunucuya
  yöneltmek) hiçbir sağlayıcı API'sinde yoktur; panel bunu gösterir + doğrular, o tek tıkı insan registrar'da
  atar. Karar (hangi arka uçlar, hangisi varsayılan, öneri metni) DECISIONS'a; abstraction seam v0.3'te +
  (1) ve (3) yolları; (2) Cloudflare arka ucu v0.4'te (bkz. yönetilen DNS backend'i).
- **Panel kimliği — rehberli hostname + sertifika (18 Tem saha boşluğu):** bugün panelin kendi adının
  (örn. `boston.celikhost.com`) çözülür olması TASARLANMADI — operatör test sunucusunda bunu operatör-dışı
  el (başka sunucunun panelinden kayıt) çözdü; bu, D-008'in yasakladığı gizli elle adımdır. Panel, kendi
  hostname'ini domain kurmakla aynı dürüst üç yolla ele almalı: (a) **bu panel adının ana zone'unu kendisi
  sunuyorsa** → tek tık A kaydını kendi zone'una yaz (tek-sunucu, zone şablonunun kendi-FQDN tohumlamasının
  genellemesi); (b) **DNS dışarıda/başka sunucuda** → "şu A kaydını girin: `<host>` → `<IP>`" göster ve
  mail-auth'taki canlı DNS doğrulamasıyla çözülene dek bekle, sonra sertifikayı sun; (c) **zaten çözülüyor**
  → doğrudan sertifikaya geç. Sertifika akışı (v0.2) bu ön-adımın üstüne oturur — "install.sh → giriş →
  gerçek sertifika" zincirinde artık elle DNS boşluğu kalmaz. Çok-sunucu oto-kaydı (kardeş sunucunun adını
  zone-otoritesi sunucuya kaydettirme) bilinçli olarak çok-sunucu özelliğine (1.0-sonrası) ait — orada
  panel-arası güven modeli gerekir; o güne dek (b) yolu N sunucuyu dürüstçe karşılar.

**Üretim güveni (ilk kiracıdan önce şart):**
- Sır şifrelemesi öne çekildi: A4'ün kanıtlı `enc:v1` mekanizması TOTP secret'larına ve panelin sakladığı
  özel anahtarlara (DKIM, WireGuard) genişler; eski satırlar açılışta idempotent mühürlenir. (v0.5'te
  yalnız dış denetim doğrulaması kalır — ilk kiracının 2FA sırrı aylarca düz metin beklemez.)
- Kiracı-başına rate limit: pahalı uçlar (sertifika alma, yedek tetikleme, import, DNS toplu yazma)
  abonelik anahtarlı limitle korunur; Let's Encrypt başarısız deneme sayacı + "LE limitine yaklaşıldı"
  dürüst uyarısı — tek kiracının döngüsü herkesin sertifikasını engelleyemez.
- Migrasyon disiplini (expand/contract): yıkıcı şema değişikliği iki sürüme bölünür (N'de ekle+çift yaz,
  N+1'de kaldır) — rollback veri kaybetmez. CI'ya iki test: temiz DB'ye tam zincir + dolu v(N−1) fixture
  üstüne güncel zincir; `rollback.sh` anlık görüntüden sonra yazılmış satır sayısını raporlayıp açık onay
  ister; "geri alma, snapshot sonrası değişiklikleri kaybeder" cümlesi belgelidir.
- CI güvenlik kapıları: `gosec` ve `govulncheck` her PR'da; ağ kullanan bağımlılık denetimleri paket adlarını ve
  sürümlerini yapılandırılmış kayıt servisine gönderdiği için açık işletmen onayı gerektirir; istisnalar
  `#nosec` + gerekçe. (v0.5 dış denetimi bu kapıların aylık yeşil geçmişiyle karşılanır.)
- Yazılı terfi ritüeli (OPERATIONS.md): (1) CI yeşil → (2) iki test sunucusunda (boston/Debian,
  frankfurt/Arch) `update.sh` + golden-path smoke → (3) üretim. Kanal netleşir: main=edge (test
  sunucuları), tag=stable (üretim yalnız tag'li commit çalıştırır).
- `release.yml`: `v*` tag push'unda CI ortamında `make dist` → SHA256SUMS → GitHub Release'e
  tarball+checksum+CHANGELOG bölümü otomatik.

**Çıkış ölçütü:** bir bayi + iki müşteri **bir hafta self-servis** işliyor — parola sıfırlama, davet,
kota görüntüleme, DB, FTP, webmail dahil; operatör dokunuşu sıfır · admin panelden Free + Pro planı
tanımlıyor, bir abonelik tek çağrıyla Pro'ya taşınıyor, audit kaydı düşüyor · iptal eden Pro müşterisi
dönem sonunda otomatik Free'ye düşüyor; kotayı aşan kaynakları dondurulmuş ve listelenmiş, verisi silinmemiş ·
süresi dolmak üzere olan abonelik −7/−3/−1 postalarını alıyor; askıya düşen "neden + nasıl açılır" postası
alıyor · her "ödendi işaretle" payments defterine düşüyor ve müşteri makbuzunu panelden görüyor · askıya
alınan abonelik 60 sn içinde askı sayfası dönüyor, devam ettirilince veri kaybı sıfır · 10 GB havuzlu bayi
6+6 GB iki aboneliği açamıyor (ikincisi 409); bayi ödemeyen müşterisini kendi başına askıya alıp
"ödendi işaretle" ile geri açabiliyor · gerçek bir cPanel hesabı tek tıkla taşınıyor · dış DNS kararı
DECISIONS'a işlenmiş · v0.3.0 tag'i insan eli değmeden indirilebilir release üretmiş.

### v0.35 — Plan Dürüstlüğü: Ölü Alan Kalmasın
Kısa basamak. Şemada/katalogda olup uygulanmayan her vaat ya uygulanır ya silinir — Dürüstlük kuralının
plan hali. Satılan planın her satırı gerçek olmadan ücretli katman "bitti" sayılmaz:
- `bandwidth_quota_mb`: ya uygula ya kaldır. Uygulama: usage ölçümünden abonelik-düzeyi aylık sayaç
  (dönem başı sıfırlanır); nginx log yalnız web trafiğini sayar — mail/FTP hariç olduğu plan metninde
  dürüstçe yazılır.
- Aşım politikası — "limit ne zaman ısırır" sorusunun tek cevabı: plan başına
  `enforcement ∈ {block_new, notify, suspend_writes}`; %80 ve %100 eşiklerinde müşteriye + operatöre
  posta; Dashboard "Needs attention"a kota satırı.
- Posta kutusu kotası: `mailbox_quota_mb` + Dovecot quota plugin'i (mevcut dosya-tabanlı desenle,
  idempotent tam-durum-itme). `business_email` bu limiti yükseltir — ürünün ilk gerçek kapısı.
- Ürün kapıları: Addons'ta listelenen her ürün ya en az bir `requireEntitlement` kapısına bağlı ya satın
  alınamaz. `extra_ip` tesisatı v0.5'e dek "yakında" işaretli; `firewall` müşteri-görünür bir özellik
  doğana dek katalogdan çıkar. Satın alınmadan da çalışan "satılık" ürün kalmaz. **`app_installer`
  gerçekliğe indirilir (D-011):** bugünkü "WordPress *ve diğer uygulamalar*" ifadesi tek girişli bir
  listeyi çoğul plan özelliği olarak satıyor — satış tarafına doldurulacak boş kova gösteriyor ve liste
  plan özelliğine bağlandığı an giriş silmek sözleşme ihlaline dönüyor. Ürün adı "WordPress tek-tık
  kurulumu" olur; çoğul ifade kaldırılır.
- `additional_user` gerçek özellik olur: müşteri hesabına bağlı (`parent_id`), `user_permissions` ile
  kaynak-bazlı izin (domain listesi + dosya/mail alt izinleri), kendi girişi. (CHECK genişletme ve
  frontend'deki ölü rol dallarının dürüstlüğü v0.2.5/B2'de yapılır.)
- Kullanıcı-detay görünümü: bir müşterinin abonelikleri + kota doluluğu, domainleri, entitlement'ları,
  son girişi (`users.last_login_at`) ve son 10 audit satırı tek ekranda — "bu müşteri neden 409 alıyor"
  sorusu 4 ekran gezdirmez. Admin tümünü, bayi kendi ağacını görür (v0.3 tahsilat yetkisinin ekranı).
- Cron güvenilirliği: her iş için son çalışma zamanı + çıkış kodu + son çıktı kuyruğu; başarısız işte
  domain sahibine posta (mevcut posta yığını, yeni bağımlılık yok).

**Çıkış ölçütü:** şema ile uygulama arasında tek ölü kota/durum alanı yok (alan alan denetim listesiyle
kanıtlı) · %80 doluluğa ulaşan test aboneliği 5 dk içinde posta alıyor, %100'de politika uygulanıyor ·
100 MB kotalı kutuya 101. MB "Quota exceeded" ile reddediliyor · Addons'taki her ürün kapılı ya da satın
alınamaz · ek kullanıcı yalnız izinli domain'in sekmelerini görüyor · bilerek exit 1 dönen cron listede
kırmızı ve sahibinin INBOX'ında.

### v0.4 — İşletim Güveni
Operatörün gece 3'te ihtiyaç duyduğu şeyler:
- İzleme + uyarı (servis düştü, disk doldu, sertifika hatası → posta/webhook) · panelde log görüntüleyici
- **Metrik tarihi (Plesk kıyasından, 17 Tem):** bugünkü kartlar anlık değer gösterir, hikâye göstermez.
  Agent'ta hafif örnekleyici — CPU/RAM/disk/trafik N saniyede bir SQLite halkalı tabloya, eski veri
  otomatik seyreltilir (dış bağımlılık YOK: Prometheus/Grafana değil, anayasa korunur). Pano kartlarına
  sparkline (kart sade kalır); karta tıklayınca 24 saat / 7 gün detay grafiği. Uyarı eşikleri aynı
  veriyi okur — grafik ve alarm tek altyapının iki yüzü. Çok-lokasyonlu dış uptime izleme bilinçli
  hedef-dışı: dürüst cevap heartbeat + "UptimeRobot/360 kullanın".
- **Uyarı kanalının kendi sağlığı:** uyarılar posta VE webhook'tan bağımsız iki kanaldan gider (posta
  kuyruğa giremezse webhook'a düşer) + dışa dönük heartbeat — panel N dakikada bir operatörün seçtiği
  dış uca ping atar, kesilince alarm DIŞARIDAN çalar. En olası arıza, uyarıyı taşıyacak kanalın ölmesidir.
- Uzak yedek hedefleri (S3/FTP) + ürün özelliği olarak geri yükleme tatbikatı — **iki sertleştirmeyle:**
  (1) **Panel state felaket yedeği:** SQLite (online backup API ile tutarlı kopya) + `secret.key` +
  DKIM/WireGuard anahtarları + panel sertifikaları tek arşivde, domain yedekleriyle aynı saklama süresiyle
  uzak hedefe. `secret.key` kaybı = tüm mühürlü sırlar geri dönüşsüz; "domainler yedekte ama panelin
  beyni yok" durumu kabul edilmez. (2) **İstemci tarafında şifreleme:** uzak hedefe çıkan her arşiv
  panelde şifrelenir; yedek anahtarı `secret.key`'den ayrı tutulur ve kurulumda bir kez gösterilir —
  "anahtarsız yedek okunamaz" dürüstlüğü UI'da yazar.
- **Müşteri self-servis geri yükleme:** yedek listesinden tam site / tek dizin-dosya / DB dump dönüşü —
  onay modalı + audit kaydıyla. "Her kullanıcının sorununu sen mi çözeceksin?" sorusunun en pahalı
  cevabı restore'dur; müşteri gece 3'te kendi bozduğunu kendi döner.
- **İkincil DNS gerçeği:** bugün ns1/ns2 aynı makineyi gösteriyor (tek nokta arızası);
  ikinci ucuz VPS'e secondary PowerDNS (AXFR) ya da dürüst belgeleme (11 Tem eklendi)
- **Yönetilen DNS backend'i (Cloudflare-sınıfı) — v0.3 soyutlamasının somut sağlayıcısı:** Settings'te
  "DNS sağlayıcısı" seçimi; Cloudflare arka ucu = scoped API token + zone oto-oluşturma + `syncZoneToDNS`
  seam'ine ikinci yazıcı (aynı kayıt seti, farklı hedef). İkincil-DNS tek-nokta sorununun en temiz
  cevabı da budur: DNS'i tümüyle Cloudflare'e vermek, ikinci VPS'e AXFR kurmaktan basit ve daha güvenli.
  Panel :53'ü hiç açmaz; "güvenlik varsayılandır" ilkesiyle bu yolu ÖNERİR ama dayatmaz (kendi PowerDNS'i
  isteyen için sıfır-bağımlılık varsayılan kalır). Registrar NS delegasyonu dürüstçe elle adım olarak
  gösterilir + doğrulanır. Bu, panelin kendisine dış bağımlılık DEĞİLDİR — operatörün seçtiği opsiyonel
  arka uç (MariaDB↔PostgreSQL seçimi gibi); token operatörün, panel internetsiz de tam çalışır.
- Arayüzden tek tık panel güncellemesi (update.sh'ın ön yüzü) · WebSocket canlı bildirimler
- **Güncelleme zinciri sertleşir:** release-binary kanalı birincil olur — `update.sh` sürüm tarball'ını
  indirir, **imza doğrular** (minisign/cosign; açık anahtar install.sh'a gömülü, rotasyon planı yazılı),
  SHA256 doğrular, derleme adımını atlar. Üretim sunucusunda Go/Node toolchain'i gerekmez (saldırı
  yüzeyi + küçük VPS'te OOM + bit düzeyinde fark, üçü birden kapanır); `--from-source` geliştirici/test
  sunucularına kalır. Doğrulama başarısızsa mevcut sürümde kalınır + "Needs attention" + audit kaydı.
- **Güncelleme sonrası self-check:** bitişte otomatik smoke — panel HTTP 200 + login render + agent
  socket ping + `PRAGMA quick_check`; kalan varsa çıktı "rollback.sh önerilir" der, tek-tık akışında
  geri alma düğmesi sunulur.
- **Arıza matrisi — "panel öldü, hosting yaşıyor" kanıtı:** panel process kill → web/DNS/posta serviste
  (testle ölçülür), panel `Restart=on-failure` ile kendine gelir; "kırılma camı" runbook'u (panel
  açılmıyorsa SSH'tan teşhis adımları) D-008'e acil durum istisnası olarak yazılır.
- **CelikPanel→CelikPanel taşıma:** hesap-düzeyi export arşivi (domainler + docroot + DB dump + maildir +
  DNS zone + DKIM anahtarı + abonelik/kota metadata'sı tek imzalı tar'da); karşı sunucuda cPanel
  içe aktarıcının inspect→onay→apply akışı bu formatı da tanır. "Veri rehin tutulmaz" sözünün tam hali;
  sunucu değişimi hosting işinin rutinidir.
- **Ziyaretçi istatistiği (minimal, bilinçli sınırlı):** trafik ölçümü zaten nginx access log'unu okuyor;
  aynı geçişten günlük hit / tekil IP / ilk 10 sayfa / ilk 10 referrer çıkarılıp domain Overview'a kart
  olur. Tam analitik (oturum, coğrafya, gerçek zamanlı) hedef-dışıdır — dürüst cevap: "siteye
  Plausible/GA koyun".
- **Audit bütünlüğü:** yazma hatası sayaçlanıp "Needs attention"a düşer (eylemi bloklamadan ama sessiz
  de kalmadan); audit için yapılandırılabilir saklama süresi + budama.
- **Aktif oturumlar:** Settings'te oturum listesi (oluşturma, son kullanım, IP) + tekil/toplu sonlandırma;
  admin Users'tan hedefin oturumlarını düşürebilir.
- **Temiz başlangıç:** panel, kendisinin kurmadığı katalog servislerini "yabancı" diye işaretler
  (audit log'da `service.install` kaydı olmayan her katalog servisi) ve operatör onayıyla kaldırmayı
  önerir — sahiplen ya da tahliye et, Import felsefesinin aynası. Saha kanıtı (16 Tem): Hostinger
  Arch imajı uyuyan bir bind ile geldi; kurulum yolculuğu "DNS kuruldu: Done" saydı. B3 üstüne oturur.
- **Pano SSL/TLS özeti** (Plesk kıyasından, 17 Tem): yakında dolacak / geçerli / sertifikasız site
  sayıları tek kartta — "90 günde sessizce ölen sertifika" sınıfı, panelin yüzünde görünür olur
- **Pano Mail Queue kartı** (Plesk kıyasından, 17 Tem): Total/Deferred/Held + tek tık kuyruk
  temizleme — operatörün gece 3'te ilk baktığı yer
- **Kendi kendine teşhis:** operatörün 17 Tem'de sorduğu soru tasarım ölçütü — "her kullanıcının
  sorununu sen mi çözeceksin?" Panel, bugün elle teşhis edilen sınıfları kendisi denetlemeli:
  DNS delegasyonu bu sunucuya bakıyor mu, **panelin kendi hostname'i BU sunucuya çözülüyor mu** (18 Tem:
  boston.celikhost.com kaydı frankfurt'un zone'unda yaşıyordu, boston'ın haberi yoktu — bu bağ görünmezdi),
  sertifika yenileme zamanlayıcısı gerçekten koşuyor mu, servis config'i motoru gerçekten başlatabiliyor mu.
  Bulgu = "Needs attention" satırı + tek tık onarım (Plesk'in Repair Kit'inin dürüst karşılığı)

- **Katalog genişlemesi — Python, Arch'ta veritabanları, göç kolu (25 Tem 2026):**
  - **Python çalışma ortamı.** Bugün panelde Python **yok** — ne katalogda bir kalem, ne kodda bir
    satır; `hosting_handlers.go`'daki yorum "go/python sonradan eklenebilsin diye" diyor ama kalem hiç
    açılmadı. Node'un kullandığı üç ilkel zaten var ve büyük ölçüde genel: site başına systemd unit
    (`ApplyAppUnit`/`ControlAppUnit`/`AppUnitStatus`/`AppUnitLogs`), önündeki ters vekil ve sürüm
    çekmecesi. Python'un eklediği üç şey: **site başına sanal ortam (venv)**, **uygulama sunucusu
    seçimi** (gunicorn/uvicorn — WSGI ve ASGI ayrımı ürün kararıdır, gizlenemez) ve Add Domain'de
    "Python Uygulaması" kartı. **Sistem python3'ü kullanmak yok:** Node'da bilerek kaldırılan
    "sistem yorumlayıcısı" kaçağı burada açılmaz — panel yalnız kendi kurduğuyla çalışır.
    Django/Flask/FastAPI barındırma, cPanel'in "Setup Python App"ine karşılık gelen ve ücretsiz
    panellerin çoğunun kötü yaptığı yerdir; yeni kavram gerektirmeyen en büyük pazar genişlemesi.
  - **Arch'ta veritabanları.** MariaDB ve PostgreSQL Arch'ta hiç sunulmuyor; sebep katalogda
    "kurulum sonrası ilk hazırlık" alanının olmaması (`initdb` / `mariadb-install-db` adımı ifade
    edilemiyor). **Tek katalog alanı** iki bileşeni açar, dağıtım matrisindeki iki boşluğu kapatır ve
    Arch'ta tek tık WordPress'i mümkün kılar. "OS bağımsızlığı" iddiasının ölçülebilir sınavı budur.
  - **DNS bölge içe/dışa aktarma (+ CAA).** Kimse içeri giden yol olmadan panel değiştirmez; zone
    aktarımı en ucuz göç koludur ve panelin kendi yetkili DNS'ine sahip olması bunu yapısal olarak
    kolaylaştırır.

  **Çıkış ölçütü:** iki dağıtımda da panelden Python sürümü kurulup Add Domain'den tek formda çalışan
  bir Django/FastAPI sitesi ayağa kalkıyor (venv site başına, unit çalışıyor, ters vekil doğru) ·
  Arch'ta panelden MariaDB VE PostgreSQL kurulup ilk veritabanı oluşturuluyor · dağıtım matrisinde
  bu üç hücre artık boş değil · bir cPanel zone dosyası panele aktarılıp alan adı sorgulara doğru
  cevap veriyor.

**Çıkış ölçütü:** öldürülen servis bir dakikada uyarı üretiyor; fişi çekilen sunucu 5 dakikada **dış**
alarm üretiyor · geri yükleme tatbikatının tanımı: temiz VPS'te `install.sh` + panel-state restore +
domain yedekleri ile tam sunucu ayağa kalkıyor ve DKIM imzalı posta **aynı anahtarlarla** INBOX'a düşüyor ·
uzak depodaki hiçbir nesne şifresiz değil · üretim VPS'inde Go/Node kurulu olmadan sürüm güncellemesi
başarılı; bozuk imzalı tarball reddediliyor ve audit'e düşüyor · müşteri sildiği `wp-config.php`'yi
panelden tek başına geri getiriyor · arıza matrisindeki her hücre en az bir kez tatbik edilmiş.

### v0.5 — Güvenlik Derinliği
- WAF kararı (ModSecurity ya da dürüst alternatif) · fail2ban derin entegrasyonu · ClamAV zamanlanmış site taramaları
- Sır şifrelemesinin dış denetimle doğrulanması (uygulama v0.3'te yapıldı: TOTP + DKIM + WG anahtarları `enc:v1`)
- Dış güvenlik denetimi · dedicated IP tesisatı (satılabilir `extra_ip` — v0.35'ten beri "yakında" duran kapı açılır)
- **API token yönetimi:** kullanıcı başına adlandırılmış token (crypto/rand, DB'de yalnız hash, bir kez
  gösterim, kapsam: salt-okunur/tam, iptal); token'lı istekler kiracı-kapsam süzgecinden geçer ve audit'e
  düşer. "Her şey önce API" sözü, curl ile kullanılamayan bir API ile tutulamaz.
- **SFTP/SSH anahtar yönetimi:** site kullanıcısı için müşteri public key ekler/siler (defter panelde,
  agent `authorized_keys`'i tam-durum-itme ile yazar); parola girişi ve shell **varsayılan kapalı**
  (internal-sftp + chroot docroot); `access.ssh_key.add` audit'te. Düz FTP'nin ötesini isteyen ajans ve
  CI/rsync/git-hook akışlarının yolu budur; panel-içi terminal bilinçli hedef-dışı.
- **2FA derinliği:** etkinleştirmede 8 tek-kullanımlık kurtarma kodu (argon2id hash'li, bir kez gösterilir);
  login'de "kurtarma kodu kullan" dalı; "admin/bayi için 2FA zorunlu" ayarı — zorunluysa 2FA'sız kullanıcı
  ilk girişte kurulum ekranına kilitlenir.
- **Ödeme entegrasyonu karar kaydı (D-0xx):** sağlayıcı sınıfı = hosted-checkout / Merchant-of-Record
  (Stripe Checkout / Paddle / iyzico sınıfı — kart verisi panele asla girmez, PCI kapsamı sıfır); panel
  yalnız **webhook tüketicisidir**: abonelik↔sağlayıcı-müşteri eşleme tablosu + imza doğrulamalı,
  idempotent tek webhook ucu (işlenen event_id defteri) + `payment.event` audit'i. Olay sözleşmesi üç
  sınıftır: "ödendi" → dönem uzar (payments defterine satır), "ödenmedi" → grace → askı (v0.3 makinesi),
  **"iade/chargeback"** → iade: ilgili dönemin uzatması geri alınır (`expires_at` kısalır) +
  `payment.refund` audit'i + operatör bildirimi; chargeback: otomatik askı + "Needs attention" satırı
  (chargeback aynı zamanda kötüye-kullanım sinyalidir). Fatura PDF'i sağlayıcıdan link. Manuel "ödendi
  işaretle" modu sağlayıcısız operatör için kalır; **ilk sürümde sağlayıcı entegrasyonu yalnız operatör
  düzlemindedir, bayi tahsilatı manuel akışla sürer (bilinçli ve yazılı).** Anayasa kısıtı: tek binary +
  SQLite — ödeme çekirdeğe gömülmez.

**Çıkış ölçütü:** dış denetim yüksek önem bulgu vermiyor · bir müşteri panelden dedicated IP satın alıp
kullanıyor · dokümandaki tek curl örneği token ile domain açıyor; iptal edilen token anında 401 ·
DB dump'ında ve dataDir'de grep ile tek düz sır bulunamıyor · sahte webhook event'i test sunucusunda
`expires_at` uzatıyor; aynı event ikinci kez etkisiz; refund event'i uzatmayı geri alıyor · kurtarma
koduyla giriş bir kez başarılı, ikincide 403; zorunluluk açıkken 2FA'sız bayi giremiyor · anahtarlı
müşteri sftp ile yalnız kendi docroot'unu görüyor, shell denemesi reddediliyor.

### v0.6 – v0.9 — Beta Programı
- OpenAPI dokümantasyonu (API-first sözünün kanıtı) · yönetici ve kullanıcı kılavuzları TR+EN
- **Yardım merkezi + derin bağlantı:** docs/ altındaki markdown'dan üretilen statik TR+EN site (üretici
  basit, panele dış bağımlılık girmez); her panel sayfasının başlığında sabit slug'la doküman sayfasına
  giden yardım ikonu (`pages.<id>` → `/help/<lang>/<slug>`); kırık slug'ları yakalayan test B5 CI'ında.
  Doküman panele bağlanmazsa ölü doğar.
- **Tarayıcıdan ilk-açılış:** DB'de hiç admin yoksa panel tek seferlik ilk-açılış moduna girer —
  `install.sh`'ın ürettiği tek-kullanımlık token'la tarayıcıdan admin oluşturulur, admin oluşunca mod
  kalıcı kapanır. "install.sh → giriş ekranı" vaadinin ortasındaki "terminale dön, CLI çalıştır" adımı
  kalkar; korumasız ilk-kurulum ucu olmasın diye aceleye değil bu sürüme kondu.
- **Self-signup + kötüye kullanım freni** (ücretsiz katmanın ölçeklenme yolu): e-posta doğrulamalı kayıt
  formu — **varsayılan KAPALI** (güvenlik varsayılandır), açan operatör free plana bağlar; disposable-domain
  listesi + IP başına kayıt hız sınırı. Fren: free planda saatlik giden posta üst sınırı (mail_policy
  deseni üstüne), yeni hesapta ilk 24 saat gönderim bekletme seçeneği, kaynak oluşturma hız sınırı.
  Deneme: plan başına `trial_days` → `expires_at` otomatik dolar, dolunca **zorunlu-düşürme moduyla**
  free'ye iner (v0.3 kuralı — insansız geçiş 409'a çarpamaz). Tek kötü müşteri, teslim edilebilirlik
  ekranıyla kazanılan IP itibarını yakabilir — signup freni olmadan açılmaz.
- **Komut paleti:** Ctrl+K — nav + domain listesi + servis sayfaları tek fuzzy arama; ilk sürümde yalnız
  gezinme (eylem çalıştırma yok — güvenlik yüzeyi büyümez), yanına "?" kısayol listesi; dış bağımlılıksız,
  rol süzgecine uyar. Bugünkü 12 rotada lüks olurdu; beta operatörünün günlük verimi için doğru an burası.
- **SUPPORT.md (TR+EN):** 1.0 öncesi yalnız en son minor destek görür, güvenlik düzeltmeleri son minor'a
  patch gelir; yükseltme yolu "her sürümden en yenisine, migration zinciri fixture testleriyle kanıtlı";
  v1.0'da N−1'e genişler. Beta davetiyle birlikte yayında — cevap o anda uydurulmaz.
- **KVKK/GDPR asgarileri:** veri ihracı = taşıma arşivinin müşteri-tetiklemeli hali; hesap silme DB
  kaskadına ek maildir + docroot + hesabın yedek arşivlerini kapsar ve "neyin silindiği" raporu üretir;
  log/audit saklama süreleri yapılandırılabilir ve belgeli.
- Gerçek dış beta kullanıcıları; onların duvarları düzeltme olur (alfa modeli, ölçeklenmiş)
- Performans hedefleri ölçülüp uygulanıyor (<100 ms API)
- **Lisans/iş modeli kararı** (öneri: open core) → repo görünürlüğü buna göre. Kararla birlikte iki
  taahhüt DECISIONS'a yazılır: (1) **iki düzlem ayrımı** — operatörün kendi müşterisinden para alması
  (panelin özelliği) ile CelikPanel'in operatörden para alması (lisans) ayrı düzlemlerdir; birincinin
  hiçbir tablosu/ucu ikinciye telemetri/lisans denetimi taşımaz, panel internetsiz ortamda tam çalışır.
  (2) **Fiyat konumu:** fiyat sunucu başınadır, barındırılan hesap/domain sayısına göre **asla**
  ölçeklenmez — cPanel'in 2019 sonrası hesap-başına modeli panel tarihinin en büyük göçünü tetikledi;
  bu vaat geç ilan edilirse beta "bu da büyüyünce cPanel'leşir" şüphesiyle gelir.
- **"Neden CelikPanel" belgesi** (docs/WHY.tr.md + WHY.md): üç sütun (CelikPanel/cPanel/Plesk) —
  kurulum ayak izi, varsayılan güvenlik, tek binary vs servis ormanı, TR-birinci-sınıf, fiyat ilkesi;
  artı bilinçli eksiklerin gerekçeli itirafı (her ret bir DECISIONS kaydına link). Karşılaştırmayı
  rakip pazarlaması yapmadan biz yaparız — dürüstçe.
- **Hafif marka özelleştirme:** global "panel adı + logo + vurgu rengi" ayarı (tek tablo satırı;
  login + sidebar + posta şablonları tek kaynaktan okur). Bayi-başına marka 1.0-sonrasıdır.

**Çıkış ölçütü:** ≥3 dış operatör ≥1 ay gerçek site işletiyor; dokümantasyon sorularını bizden önce
cevaplıyor · temiz VPS'te SSH'a dönmeden tarayıcıdan admin oluşturulup giriş yapılıyor; token'sız/ikinci
deneme 403 · doğrulamasız e-postayla hesap açılamıyor; free hesap saatte N+1'inci postada sınırlanıyor ·
her panel sayfasından çalışan doküman bağlantısı var, kırık slug testi CI'da · beta duyurusu fiyat
ilkesi ve WHY sayfasıyla çıkmış · SUPPORT.md yayında ve v0.3.0→güncel atlama testi CI'da yeşil.

### 🎯 v1.0 — Genel Çıkış
- Temiz VPS → dakikalar içinde çalışan panel, dokümante, kendi kendini güncelleyen
- "Domain → canlı site" arka arkaya 100 kez hatasız (Faz 1 sözü, artık CI'da)
- cPanel'den taşınma defalarca kanıtlı · fiyatlandırma/lisans yayında

**Çıkış ölçütü:** dokümandan başka hiçbir yardım almayan bir yabancı, temiz VPS'te kurulumdan canlı
HTTPS'li siteye ve INBOX'a düşen postaya kendi başına ulaşıyor · "domain → canlı site" 100/100 CI'da ·
en az bir gerçek cPanel göçü ve bir CelikPanel→CelikPanel taşıma üretimde kanıtlı · fiyat/lisans sayfası
ve SUPPORT politikası yayında.

### 1.0 Sonrası — ufuk *(talep sürer, hayal sürmez)*
Her biri ancak gerçek talep varsa, bilinçli hedef-dışılara uygun biçimde:
- **Sunucu kümesi (sahibin isteği, 31 Ekim 2026).** Tek marka alan adı (örneğin celikhost.com) ve çok
  sayıda sunucu; müşteriler herhangi birine yerleşir, her müşterinin sitesi, veritabanları ve postası
  kendi sunucusundadır. Bugün iki sunucu kodla katılarak bir DNS çifti olur (ana ve yedek DNS) ve her biri
  kendi müşterilerini barındırır. Küme şunları ekler: bölge listesini paylaşan üç ve daha çok sunucu,
  bütün sunucuları tek ekrandan görmek, müşteri açılırken sunucuyu seçmek ve bir müşteriyi kanıtla bir
  sunucudan ötekine taşımak. Her sunucu ötekiler ya da CelikPanel olmadan da çalışmayı ve hizmet vermeyi
  sürdürür (sahibin bağımsızlığı). Öncelik ikinci sunucu dolmaya yaklaşınca yükselir; iki sunuculu çift
  sahibin sunucularında kanıtlanmadan başlanmaz.
- Çoklu sunucu (panel-arası güven modeli + **kardeş sunucu DNS oto-kaydı**: yeni bir CelikPanel sunucusu,
  marka domain'inin zone-otoritesi olan diğer CelikPanel'e kendi hostname A kaydını, operatörün verdiği
  API token'ıyla kaydettirir — bugün elle yapılan boston.celikhost.com adımının ürünleşmiş hali; v0.3'ün
  (b) dış-DNS yolu bu gelene dek N sunucuyu karşılar) · BSD agent arka ucu · faturalama entegrasyonları (WHMCS vb.)
- **Plesk/DirectAdmin içe aktarıcıları** — ancak gerçek talep (≥5 somut göç isteği) doğunca; cPanel
  içe aktarıcının inspect→onay→apply deseni yeniden kullanılır. O güne kadar dürüst cevap dokümante:
  "Plesk'ten geliyorsanız şimdilik elle taşıma kılavuzu."
- **Bayi-başına white-label** (özel giriş domain'i, bayi logosu) — hafif global marka v0.6–0.9'da;
  bayi-başına ancak bayi satışları bunu gerektirirse.
- **Hosted hizmet** (CelikPanel'in kendisinin VPS+panel kiralaması) — pazar yeri gibi peşin reddedilmez
  ama şimdi tasarlanmaz; açılırsa self-hosted ürünün mimarisine tek satır telemetri/phone-home taşımaz.
- Pazar yeri **asla** (AltaVista hatası).

---

## Bilinçli Hedef-Dışılar

Sadelik hayır diyebilmektir. Bunlar **bilerek** yok — ve retlerin çoğu ürünün ta kendisidir:

- ❌ **Docker/konteyner katmanı** — hedef pazar klasik hosting; doğrusu native. Rekabet cümlesi de budur:
  Plesk kurulumu yüzlerce paket ve düzinelerce servis getirir; CelikPanel iki binary getirir. Bu fark
  bir eksik değil, üründür.
- ❌ **Akla gelen her servise yönetim ekranı** — kurulu olmayan görünmezdir.
- ❌ **Tema/görünüm pazarları, portal vitrinleri, eklenti pazarı** — AltaVista hatası; ayrıca üçüncü-taraf
  kod çalıştırmama garantisi, "root Agent'a yalnız Panel erişir" ilkesinin doğal sonucudur. Eklenti
  pazarı bu garantiyi satar.
- ❌ **Genel uygulama kataloğu yarışı (Softaculous'un 400+ girişi)** — sığ-geniş katalog bakım
  karadeliğidir ve talep ezici biçimde WordPress'tedir. Katalog ancak (a) gerçek talep kanıtı ve
  (b) WordPress kalitesinde uçtan uca kurulum (resmi tarball, doğrulama, tam yapılandırma) **birlikte**
  sağlanınca tek tük büyür. Konum: WordPress'te herkesten derin, katalogda bilerek dar.
- ❌ **Tam ziyaretçi analitiği** (oturum, coğrafya, gerçek zamanlı) — v0.4'teki minimal log kartıyla
  yetinilir; ötesini isteyene dürüst cevap: siteye Plausible/GA koyun. AWStats klonu sadelik süzgecini geçmez.
- ❌ **Panel-içi terminal** — saldırı yüzeyi ve sadelik; SFTP/SSH anahtar yönetimi (v0.5) meşru ihtiyacı karşılar.
- ❌ **Çoklu sunucu / cluster (şimdilik)** — tek sunucu kusursuz olmadan dağıtık sistem hayali yok.
  Sahip sunucu kümesini 31 Ekim 2026'da ufka ekledi (1.0 Sonrası'na bakın); iki sunuculu çiftin
  kanıtlanmasını bekler.
- ❌ **Panelin kendisi için dış bağımlılık** (Redis, harici DB, mesaj kuyruğu) — tek binary + SQLite kalır.
  Ödeme bile çekirdeğe gömülmez; panel yalnız webhook tüketicisidir (v0.5 kararı).
- ❌ **Telemetri / phone-home** — panel dış ağa kendi iradesiyle istek atmaz (operatörün kurduğu
  heartbeat ve gelen webhook hariç). Lisans modeli ne olursa olsun bu değişmez.
- ❌ **BSD desteği (şimdilik)** — **ama seçenek bilinçle korunuyor ve asla fork olarak değil.** Panel↔agent
  RPC sözleşmesi tasarım gereği OS-nötr: panel (HTTP/SQLite/UI/iş mantığı) zaten FreeBSD'ye çapraz
  derlenen taşınabilir Go; yalnız agent'ın "elleri" (systemd/apt/nftables) Linux'a özgü. Gerçek talep
  doğarsa (örn. hosting'çileri BSD'ye iten bir Linux güven krizi) hamle, aynı RPC yüzeyinin arkasına
  BSD agent arka ucu koymaktır — haftalarla ölçülen iş, tek ürün. İki CelikPanel asla olmayacak.
  Bunu ucuz tutan disiplin: yeni agent özellikleri "ne"yi (RPC yüzeyi) "nasıl"dan (exec çağrıları)
  ayrı tutar — kod zaten böyle yazılıyor. *(Karar: 8 Temmuz 2026.)*

---

## Tarihsel Durum — 29 Ağustos 2026

**Sürüm:** artık tek kaynaklı — sürüm ve commit bağlama anında HER İKİ binary'ye gömülüyor,
`/api/v1/panel/version` sunuyor, panelin alt bilgisi oradan okuyor ve panel ile agent farklı yapıdaysa
uyarı gösteriyor. Elle yazılmış "v0.1.0" metni silindi. İki test sunucusu aynı commit'te doğrulandı.
**Güncel canlı kimlik:** Önceki iki sunuculu eşleşen-commit gözlemi tarihsel
kanıttır; iki sunucunun güncel durumunu kanıtlamaz. Canlı değerleri
[tarihli canlı durum kaydında](docs/LIVE-STATE-2026-08-29.tr.md) yeniden doğrulayın.
**Merdivendeki yer:** v0.2 sürüyor; v0.2.5'in birçok kalemi yolda kapandı; **yeni v0.2.6 basamağı
v0.3'ün önüne girdi** (yukarıdaki üç veri-kaybı kusuru sebebiyle).

**Temmuz ikinci yarısında kapanan canlı kırıklar (hepsi iki sunucuda kanıtlı):** spam filtresi artık
gerçekten süzüyor (milter zinciri tek sahipli; GTUBE testi iki dağıtımda da reddedildi) · Arch'ta
Postfix gelen HER postayı reddediyordu (harita tipi artık keşfediliyor: lmdb/hash/btree/texthash) ·
WireGuard kurulunca gerçekten çalışıyor · agent artık istekten gelen yola/URL'e güvenmiyor
(yol beyaz listesi + sembolik bağ reddi; depo anahtarı kendi katalogdan) · yapılandırma editörü
yaz→doğrula→**geri al** yapıyor (nginx/postfix/dovecot/apache doğrulayıcıları) · koltuk kuralı artık
agent'ta uygulanıyor (arayüz engelliyordu, API kabul ediyordu) · takma ad unit'i artık kurulu
saymıyor · güncelleme betiği artık bayat yapı kurmuyor.

**Yeni yetenekler:** her yönetim sayfasında **Yardım** düğmesi (21 bileşen için özel içerik + türe
göre 3 genel yedek, tamamı TR+EN; yardımsız sayfa yapısal olarak imkânsız) · boş yönetim sayfası
yasağı (D-019) · dağıtım destek matrisi **katalogdan üretiliyor** ve bayatlarsa test kırmızı yanıyor ·
"bu dağıtımda sunulmuyor" rozeti · izleme sayfası · Valkey kataloğa eklendi (yeni bileşenin gerçek
maliyeti: 2 kaynak dosya, sıfır Go kodu).

**Borç durumu:** üretilen OpenAPI istemcisi, tek bildirimsel route/authz tablosu, arayüz tekleştirmesi
ve ölçülmüş uçtan uca gecikme açık. D-017 kanonik teklif kimliklerini tanımlıyor; kalıcı Mağaza satırları
ise hâlâ düz eski kimlikleri kullanıyor ve geçiş açık bir veri/API uyumluluk migration'ı gerektiriyor.
CI artık yalnız derlemiyor: Go biçim/derleme/vet/test/race, shell ve depo sözleşmeleri, kilitli web
derlemesi ve bağımlılık kapısı ile yeniden üretilebilir sürüm ürünlerini denetliyor.

**Depo anlık görüntüsü:** Ölçüm gerektiğinde tam commit üzerinde
`bash tools/repo-metrics.sh` çalıştırılır. Çıktı, üretilen kaynak-ağaç
kanıtıdır; satır, dosya, rota, migration veya komut-yeri sayıları bu yol
haritasına elle kopyalanıp tutulmaz. Komut çıktısını tam commit'iyle birlikte
inceleme veya release kanıtına kaydedin. Bu ölçüm iki sunucunun dağıtılmış
build'ini kanıtlamaz.


---

## Bu Belge Nasıl Güncellenir

- **Her önemli karar commit ile buraya işlenir.** Gerekçe [DECISIONS](docs/DECISIONS.tr.md)'a, borç
  [AUTOPSY](docs/AUTOPSY.tr.md)'ye; bu dosyaya yalnız merdivendeki yeri ve ölçütü yazılır.
- Yeni istek buraya **"ileride" diye giremez**: ya bir sürüm basamağına ölçülebilir çıkış ölçütüyle
  yazılır ya da Bilinçli Hedef-Dışılar'a gerekçesiyle eklenir. Üçüncü yol yok.
- Çıkış ölçütü karşılanmadan sonraki basamağa geçilmez; bir ölçüt değişecekse değişiklik gerekçesiyle
  birlikte commit'lenir (sessiz sulandırma yok).
- Her işlemede "Son güncelleme" tarihi ve "Neredeyiz" bölümü tazelenir; İngilizce eş (ROADMAP.md)
  aynı commit'te güncellenir.
