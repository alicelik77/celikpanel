# v0.1.0-alpha.160

[English](RELEASE-NOTES-v0.1.0-alpha.160.md)

> **Yayımlandı**, 6 Aralık 2026 (UTC): sürüm commit'i `db4fc5ea6`, GitHub ön sürümü 08:58:45Z, indirme portalı yaklaşık 09:05Z (dış denetim 27/27).

**Node.js ve Java gibi çalışırken kod derleyen programlara artık program
program izin verilebilir.** Yüklenen bir programın (Programlar) Ayarlar'ında
yeni bir ayar var: "Bu program çalışırken kod derler". Bu ayar açıkken
yalnız o program, bu tür çalışma ortamlarının ihtiyaç duyduğu, hem
yazılabilen hem çalıştırılabilen belleği kullanabilir; programın öteki
bütün sınırları kalır. Bu ayarı kimin açabileceğine yeni bir izin karar
verir. Yöneticinin programları sunmadan önce okuduğu risk özetine bir satır
eklenir ve portlarla ilgili satırları artık neyin uygulandığını tam olarak
söyler. **Özet değiştiği için yönetici, güncellemeden sonra yüklenen
programları ve Python uygulamalarını her sunucuda bir kez yeniden sunar**
("Güncellemeden sonra ne beklenir" bölümüne bakın). Panelin veritabanı
düzeni değişir (şema 82). **Kurulu panelleri yalnız sahibi, panelin kendi
güncelleme ekranından günceller.**

## alpha.159'dan güncelleme

1. Her zamanki gibi panelin kendi güncelleme ekranından güncelleyin.
2. **Panelin veritabanı düzeni değişir** (şema 82): her program yeni ayarı
   kapalı olarak alır, yeni izin de yüklenen programların zaten dahil olduğu
   yerlere eklenir. Hiçbir satır değiştirilmez ya da silinmez. Yeni panel
   açılmadan başarısız olan bir güncelleme kendiliğinden alpha.159'a döner;
   panelin veritabanı, güncellemenin hiçbir şeyi değiştirmeden önce aldığı
   anlık kopyadan geri konur. Tamamlanmış bir güncelleme geri alınmaz;
   aşağıdaki "alpha.159'a dönmek" bölümüne bakın.
3. **Güncellemeden önce bir şey yapmak gerekmez.** Kimsenin oturumu
   kapanmaz. Güncelleme hiçbir siteyi, web sunucusunu, PHP hizmetini,
   veritabanını ya da programı yeniden başlatmaz ya da değiştirmez.
4. **Güncellemeden sonra yönetici, yüklenen programları ve Python
   uygulamalarını** Mağaza → Katalog yönetimi bölümünde, her sunucuda bir
   kez, **yeniden sunar.** O zamana kadar çalışan çalışmaya devam eder,
   başlatılabilir, durdurulabilir ve yeniden başlatılabilir; program
   oluşturmak, ayarlarını kaydetmek ve Yayına al bekler.

## Bu sürüm ne getirir

### Node.js ve Java programları için ayar

Bir programın Ayarlar'ında (Programlar → program → Ayarlar) **"Bu program
çalışırken kod derler (Node.js, Java ve benzerleri)"** kutusu vardır;
altında şu satır durur: "Yalnız programınız buna ihtiyaç duyuyorsa açın.
Program o zaman hem yazılabilen hem çalıştırılabilen bellek oluşturabilir;
koruma bunu normalde yasaklar. Korumanın geri kalanı olduğu gibi kalır.
Değişiklik Yayına al’a bastığınızda uygulanır." Aynı kutu program oluşturan
formda da vardır.

- **Yalnız yüklenen programlar için.** Bir Python uygulamasında böyle bir
  ayar yoktur; sunucu bir Python uygulaması için onu reddeder.
- **Varsayılan olarak kapalıdır;** bugün var olan her program için de her
  yeni program için de.
- **Kaydet'ten önce hiçbir şey değişmez,** Yayına al'dan önce de sunucuda
  hiçbir şey değişmez: Kaydet "Kaydedildi. Bir sonraki yayına almada
  uygulanır." yanıtını verir ve program olduğu gibi çalışmaya devam eder.
- **Kart ayarı gösterir:** "Çalışırken kod derler · Açık" ya da "Kapalı";
  çalışan program ayarı henüz izlemiyorsa yanında "Bir sonraki Yayına al’da
  uygulanır".
- **Yayına alınmış bir programda kutunun işaretini kaldırmak,** Kaydet'ten
  önce şunu söyler: "Bu kapalıyken, buna ihtiyaç duyan bir program bir
  sonraki Yayına al’da başlamaz."
- **Ayarı kapalı yüklenen bir program başlarken durursa,** kart, çalışırken
  kod derleyen bir programın bu ayarı istediğini söyler ve "Ayarlar’da aç"
  seçeneğini sunar. Bu, Ayarlar'daki kutuyu işaretler ve hiçbir şeyi
  kaydetmez; altındaki satır önce Kaydet'e, sonra Yayına al'a basmayı
  söyler. İzin dahil değilse kart bunun yerine kime başvurulacağını söyler.

### Neyi değiştirir, neyi değiştirmez

Ayar açıkken programın hizmeti, hem yazılabilen hem çalıştırılabilen belleği
yasaklayan tek kural olmadan ve nedenini söyleyen bir açıklamayla yazılır.
Geri kalan her şey önceki gibi kalır: sitenin kendi hesabı, yalnız kendi
klasörü, başka hiçbir sitenin dosyaları ya da işlemleri yok, kendi klasörü
dışından hiçbir şey başlatılmaz, aynı ağ kuralları, aynı bellek, işlemci ve
işlem sınırları. Laboratuvarın iki sunucusunda ayarı kapalı ve açık bir
program arasındaki tek fark bu kuraldı; bir deneme programının böyle bir
belleğe yönelik iki girişimi reddedilmekten izin verilmeye geçti, öteki her
girişim aynı yanıtı aldı ("Laboratuvarda denenenler" bölümüne bakın).

### "Çalışırken kod derleyen yüklenmiş programlar" izni

- **Yüklenen programların dahil olduğu her yerde varsayılan olarak
  açıktır.** Güncelleme onu izinleri tek tek sayan ve yüklenen programları
  içeren her plana, bayiye ve aboneliğe ekler; bütün izinleri olan bir plan
  onu kendiliğinden alır. Yüklenen programları içermeyen bir plan hiçbir
  şey almaz.
- **Yönetici** onu, her izin gibi, bir planın dışında bırakabilir ya da
  bütün sunucuda gizleyebilir (Kullanıcılar → Haklar ve Planlar:
  "Çalışırken kod derleyen yüklenmiş programlar · Yalnız yüklenen
  programların dahil olduğu yerde geçerlidir."). **Bayi** onu kendi
  müşterileri için yalnız daraltabilir.
- **İzin yoksa** kutu gösterilmez; ayar açık bir oluşturma reddedilir
  ("Hiçbir şey oluşturulmadı: bu abonelikte “Çalışırken kod derleyen
  yüklenmiş programlar” yok. Eklemesini … isteyin ya da programı bu ayar
  kapalıyken oluşturun."); Ayarlar'da açmak hiçbir şey değiştirilmeden
  reddedilir; Programlar sekmesi de böyle bir programın burada daha
  başlarken durduğunu ve kime başvurulacağını söyler: yönetici ya da adıyla
  bayi.
- **Yöneticinin bir müşterinin programındaki kendi işlemi,** her izinde
  olduğu gibi planlarla sınırlanmaz.

### İzin sonradan kapatılırsa

- **Çalışan çalışmaya devam eder; başlatılabilir, durdurulabilir ve yeniden
  başlatılabilir.** Günlük, ortam değişkenleri ve kaldırma çalışır; Ayarlar
  da kutu açık bırakılarak öteki ayarları kaydeder.
- **Yayına al, hiçbir şey değişmeden önce, nedeniyle reddedilir:** "Hiçbir
  şey değişmedi: “çalışırken kod derler” bu abonelikte yok. Eklemesini …
  isteyin ya da programın Ayarlar’ında bu ayarı kapatıp yayına alın.
  Çalışan bir program çalışmaya devam eder." Kart da ayarın yanında aynısını
  söyler ve o zaman asla "Bir sonraki Yayına al’da uygulanır" demez.
- **Hiçbir şey sessizce geri değiştirilmez.** Yayına al kuralı kendiliğinden
  asla geri yazmaz; bunun için hiçbir şey bir programı yeniden başlatmaz.

### Sunucu sahibinin kendi kısıtı

Bir sunucunun sahibi kendi systemd ayarıyla (bir drop-in) kısıtı tek bir
program için yeniden açabilir. CelikPanel buna uyar, üzerine asla yazmaz ve
kart bunu söyler: "Bu sunucunun sahibi kendi ayarıyla bu program için kısıtı
yeniden açtı. Programın bir sonraki başlangıcından itibaren hem yazılabilen
hem çalıştırılabilen bellek yine yasaktır ve sahip kendi ayarını kaldırana
kadar bu ayarın etkisi yoktur; sunucunun yöneticisine başvurun. Yayına al
bunu değiştirmez." Tersi de adıyla söylenir: ayarı kapalı bir program için
kısıtı kapatan bir sahip ayarı; Yayına al o zaman o programı koruma
denetiminde durdurur.

### Risk özeti

Yönetici, yüklenen programları ya da Python uygulamalarını sunmadan önce
Mağaza → Katalog yönetimi bölümünde risk özetini okur.

- **Yüklenen programlar için yeni bir satır,** "Kalan riskler" altında:
  "Sahibi “çalışırken kod derler” ayarını açan bir program, hem yazılabilen
  hem çalıştırılabilen bellek oluşturabilir; korumanın geri kalanı yine
  neye ulaşabileceğini sınırlar. Bir plan “Çalışırken kod derleyen
  yüklenmiş programlar” iznini dışarıda bırakabilir."
- **Portlarla ilgili satırlar artık neyin uygulandığını tam olarak
  söyler,** yüklenen programlar ve Python uygulamaları için. "Yapabilir":
  "CelikPanel’in sitenin HTTPS adresinden yayımladığı kendi portunda
  dinlemek; 127.0.0.1 dışında bir adreste dinlediği görülen program Yayına
  al’da reddedilir, sonra kartında bildirilir" ve "Bu sunucunun kendisinde
  dinleyen her şeye (127.0.0.1 ve yerel soketler) bağlantı açmak;
  veritabanları, başka sitelerin programları ve CelikPanel’in kendi portu
  buna dahildir; girişi olan her biri kendi girişini ister". "Korumalı alan
  engeller": "Kendi portu dışında dinlemek". "Ağ": "CelikPanel onu
  ziyaretçilere alan adının adresinden, web sunucusu üzerinden HTTPS ile
  yayımlar". Önceki satırlar, korumalı alanın öteki iç hizmetlere ulaşmayı
  engellediğini ve bir programa yalnız sitenin HTTPS adresinden
  ulaşıldığını söylüyordu; ikisi de uygulanmıyordu ve kaldırıldı.

### Bir teklif kapalıyken Programlar kartı

Yüklenen programlar ya da Python uygulamaları sunucuda sunulmuyorken (teklif
geri çekildiyse ya da bir sürüm risk özetini değiştirdiyse) ya da
aboneliğin planı onları dışarıda bırakıyorsa:

- **Başlat, Durdur ve Yeniden başlat açık kalır.** Yalnız sunucunun
  reddettiği yerde kapanırlar: bir güvenlik beklemesi, askıya alınmış bir
  abonelik ya da yöneticinin kabul etmediği düşük bir koruma düzeyi. Dolu
  bir disk için de aynısı geçerlidir.
- **Kart neyin beklediğini ve kimin işlem yapacağını söyler,** türü kendi
  adıyla anarak (bir Python uygulamasının kartında "Python uygulamaları"):
  "Yüklenen programlar şu anda bu sunucuda sunulmuyor. Çalışan çalışmaya
  devam eder ve yayına alınmış bir program yine başlatılabilir,
  durdurulabilir, yeniden başlatılabilir; günlük, ortam değişkenleri ve
  kaldırma çalışır. Yayına al ve ayarları kaydetmek bekler." Ardından
  "Yöneticiden bu türü yeniden sunmasını isteyin" ya da, bir plan türü
  dışarıda bırakıyorsa, onu ekleyebilecek kişi adıyla. Yönetici bunu nerede
  yapacağını okur: "Katalog yönetiminde risk özetini okuyun ve bu türü
  yeniden sunun" ya da "Bu türü Kullanıcılar altında bu aboneliğin planına
  ekleyin".
- **Yayına al** teklif kapalıyken kapalıdır; **Kaydet** açık kalır ve sunucu
  onu nedeniyle yanıtlar.

### Kaynaktan derlemeyle yapılmış bir Python teklifi

Yöneticinin alpha.159'da "Paketlerin kaynaktan derlenmesine de izin ver"
işaretliyken yaptığı bir Python teklifi her teklif gibi yeniden sorulur;
Katalog yönetimindeki kaydı kaynaktan derlemeyi seçilmiş olarak, kutu zaten
işaretli gösterir. Gösterildiği gibi yeniden sunmak onu korur. Önceki seçim
teklifi asla kendiliğinden açmaz.

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

- **Güncellemeden önce bir şey yapmak gerekmez.**
- **Hangi sürümlerden.** alpha.159'daki bir sunucu her zamanki gibi
  güncellenir. Daha eski bir sürümdeki bir sunucu da doğrudan güncellenir;
  böyle bir güncellemenin oturumlarla ne yaptığı
  [alpha.154 sürüm notlarının](RELEASE-NOTES-v0.1.0-alpha.154.tr.md)
  "Güncellemeden önce" bölümünde anlatılır.
- **Yeniden sunma anını planlayın.** Güncellemeden hemen sonra, yönetici
  her türü yeniden sunana kadar kimse program ya da Python uygulaması
  oluşturamaz, bir programın ayarlarını kaydedemez ya da onu yayına alamaz
  (sonraki bölüm). Çalışan programlar etkilenmez.

## Güncellemeden sonra ne beklenir

- **Kimsenin oturumu kapanmaz; hiçbir site, web sunucusu, PHP hizmeti,
  veritabanı, FTP ya da SSH hizmeti veya program yeniden başlatılmaz ya da
  değiştirilmez.** Güncelleme, her güncellemede olduğu gibi paneli ve
  sunucudaki yardımcısını yeniden başlatır. Hiçbir programın hizmetini
  yeniden yazmaz: bir programın hizmeti yalnız biri Yayına al'a bastığında
  değişir. **Posta:** panelin her başlangıcında, dolayısıyla her
  güncellemede, panel posta sunucusunun ayarlarını denetler ve Postfix'e
  ayarlarını yeniden okutur; CelikPanel'in Dovecot ayarları gerektirdiğinde
  Dovecot'a da. İkisi de yeniden başlatılmaz, yeniden yüklenir: çalışmaya
  devam eder ve tuttuğu bağlantıları korur.
- **Barındırılan bir sitenin ziyaretçisinin fark ettiği: hiçbir şey.**
- **Düzen adımı** (şema 81 → 82) ayarı her program için kapalı olarak,
  izni de yüklenen programların dahil olduğu yerlere ekler. Var olan hiçbir
  satırı değiştirmez.
- **Ekranlar hemen değişir:** kutu, kartın satırı ve yeni sözler bir sonraki
  sayfa yüklemesinde oradadır.

**Güncellemeden sonra yönetici, yüklenen programları ve Python
uygulamalarını her sunucuda bir kez yeniden sunar.** Risk özeti değiştiği
için alpha.159'da yapılan teklifler (yüklenen programlar ve kaynaktan
derlemeli ya da derlemesiz Python uygulamaları), yönetici özeti okuyup her
türü yeniden sunana kadar kapalıdır: Mağaza → Katalog yönetimi, tür,
"… okudum", Müşterilere sun. O zamana kadar:

- **çalışan her program çalışmaya devam eder;** yayına alınmış bir program
  başlatılabilir, durdurulabilir ve yeniden başlatılabilir; günlüğü, ortam
  değişkenleri ve kaldırma çalışır;
- **program ya da Python uygulaması oluşturmak, bir programın ayarlarını
  kaydetmek ve Yayına al bekler;**
- **yönetici** Katalog yönetiminde her türü "Sunulmuyor" olarak, şu satırla
  görür: "Bu sürüm risk özetini değiştirdi. Yeniden okuyup yeniden sunun; o
  zamana kadar kimse program oluşturamaz, bir programın ayarlarını
  kaydedemez veya yayına alamaz. Zaten çalışan programlar çalışmaya devam
  eder; Başlat da etkilenmez.";
- **bir müşteri ya da bayi** her programın kartında türün şu anda bu
  sunucuda sunulmadığını, çalışanın çalışmaya devam ettiğini ve yöneticiden
  onu yeniden sunmasını istemesini okur;
- **yöneticinin bir teklif için kabul ettiği düşük bir koruma düzeyi,** tür
  yeniden sunulurken eskisi gibi yeniden kabul edilir.

## Bu sürüm neyi değiştirmez

- **Başka hiçbir koruma kaldırılmaz.** Yalnız o tek kural, yalnız ayarı açık
  bir program için, yalnız iznin dahil olduğu yerde. Kimin neyi
  görebildiği, açabildiği ya da değiştirebildiği bunun dışında alpha.159'daki
  gibidir.
- **Node.js siteleri ve Python uygulamaları eskisi gibidir.** Bir Node.js
  sitesinde bu kısıt hiç yoktu; bir Python uygulamasında böyle bir ayar
  yoktur. Risk özetlerinin port satırları yukarıdaki gibi yazılır.
- **Bir program, sunucunun kendi iç adresinde dinleyen hizmetlere**
  (127.0.0.1 ve yerel soketler) **yine bağlantı açabilir,** risk özetinin
  artık söylediği gibi; girişi olan her hizmet kendi girişini ister.
- **Dosya yöneticisi ve yüklemeler** alpha.159'daki gibidir: bir programın
  dosyaları SFTP ile `app/bin` içine yüklenir, Yükle düğmesi de en çok
  10 MB'lık tek dosya alır.
- **alpha.159 ve alpha.158 notlarının "Bu sürüm neyi değiştirmez" ve "Bu
  sürüm neye karşı korumaz" bölümlerindeki maddeler olduğu gibi kalır;**
  bu sürümün yanıtladığı tek madde dışında: çalışırken kod derleyen bir
  program, ayarın izinli olduğu yerde artık `--jitless` istemez.

## alpha.159'a dönmek

- **Başarısız olan bir güncelleme, yeni panel açılmadan, kendiliğinden
  alpha.159'a döner:** panelin veritabanı güncellemenin önce aldığı anlık
  kopyadan geri konur; düzen yine şema 81 olur, ayar da izin de yoktur. O
  zaman hiçbir programda bu ayar yoktur, çünkü yeni sürümde hiçbir Yayına al
  çalışmadı.
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel bir dönüş yolu
  sunmaz; sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi
  reddeder.
- **alpha.159'u elle geri getirmeyin.** alpha.159 bu sürümün düzen adımını
  taşıyan bir panel veritabanını açmaz; ancak güncellemeden önceki panel
  veritabanıyla geri getirilebilirdi. Getirilirse:
  - ayarı açık yayına alınmış bir program çalışmaya devam eder ve hizmeti
    bu sürümün yazdığı gibi, kural olmadan kalır; alpha.159 onu bu hizmetle
    olduğu gibi başlatır, durdurur ve yeniden başlatır, kartı da ayardan
    hiç söz etmez;
  - o programın alpha.159'daki bir sonraki Yayına al'ı hizmetini kuralla
    yeniden yazar; çalışırken kod derleyen bir program o zaman başlarken
    durur (alpha.159'un kartı o zaman `--jitless` ya da bir Node.js sitesi
    önerir);
  - teklifler güncellemeden önceki gibidir, alpha.159'da yeniden sunmadan
    açıktır; izin artık yoktur;
  - güncellemeden sonra panelde yapılan ya da değiştirilen hiçbir şey o
    veritabanında yoktur.
- **Bundan sonra bu sürümü yeniden kurmak,** her programda ayarı kapalı
  olarak başlatır: böyle bir programı yayına almadan önce ayarı Ayarlar'da
  yeniden açın ve her türü yeniden sunun.
- **Güncellemenin kendisi sırasında,** panel ile yardımcısından biri yeni,
  öteki henüz eskiyken, her biri ötekinin yanıtlarını okur: eski panel yeni
  yardımcının ayar hakkında eklediğini bir kenara bırakır, yeni panel de
  eski bir yardımcıdan gelen yanıtla "Bir sonraki Yayına al’da uygulanır"
  göstermez.
- **CelikPanel kaldırılırsa** her program, hizmeti en son nasıl yazıldıysa
  öyle, kuralla ya da kuralsız çalışmaya devam eder.

## Bilinen sınırlar

- **Bir program başlarken durduğunda sunucunun yanıtının bir satırı Türkçe
  arayüzde hâlâ İngilizcedir** ("Sunucunun yanıtı: the program stopped while
  starting …"); çevresindeki Türkçe cümleler nedeni ve yapılacak işi
  söyler.
- **Yöneticinin ayarı açık programların tek bir listesi yoktur.** Her
  programın kartı ayarı gösterir.
- **Bir program oluşturmak klasörlerini oluşturmaz.** Henüz `app/bin`
  klasörü olmayan bir sitede (örneğin statik bir sitede), programı
  Programlar sekmesinin gösterdiği klasöre yüklemeden önce `app` ve
  `app/bin` klasörlerini SFTP ile oluşturun.
- **Belli bir anda kesilen bir Yayına al.** Panel, bir Yayına al programın
  hizmetini yazarken, hizmet yazıldıktan sonra ama adım kaydedilmeden önce
  durursa ve Yayına al sürmeden önce izin kapatılırsa, Yayına al reddedilir
  ama yazdığı hizmet kalır; Başlat o zaman programı ayar açıkken çalıştırır.
- **CelikPanel bir Yayına al'ın beklemesini, teklifini ya da askısını
  denetlerken kendi kayıtlarını okuyamazsa,** Yayına al "sunucu yanıt
  vermedi" ile biter. (Ayarın iznini denetlemek bu durumu olduğu gibi
  adlandırır.)
- **Yönetici bir türü yeniden sunduğunda zaten açık olan bir Programlar
  sayfası,** sayfa yeniden yüklenene kadar bildirimini ve kapalı Yayına al
  düğmesini korur.
- **Bir tür sunulmuyorken Kaydet'in yanıtı** Türkçe arayüzde türün adını
  İngilizce yazar ve "Planıma bak" düğmesini gösterir; oysa türü yalnız
  yönetici yeniden sunabilir. Karttaki bildirim kimin işlem yapacağını
  söyler. Katalog yönetiminde Python uygulamalarının bildirimi programlardan
  söz eder.
- **alpha.159'un bilinen sınırları olduğu gibi kalır:** "başlıyor" systemd
  programı başlattıktan sonra en çok iki dakika sürer; FTP satırı sunucunun
  durumuna bağlıdır; ve onun listelediği alpha.158 bilinen sınırları
  ([alpha.159 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.159.tr.md)).

## Laboratuvarda denenenler

İki deneme sunucusunda, tam korumalı bir Debian 13 ve systemd'sinde BPF
desteği olmayan (eksiği yöneticinin kabul ettiği) bir Ubuntu 24.04
sunucusunda, 6 Aralık 2026'da iki tur; ilkinde İngilizce, ikincisinde
Türkçe: yaklaşık 01:30 ile 02:55 UTC arasında ana tur, 06:32 ile 07:04 UTC
arasında da son derlemenin kısa denemesi (bu bölümün sonunda). Ana turda
iki sunucu da alpha.159'dan bu sürümün bir derlemesine panelin kendi
güncelleme sayfasından güncellendi; her birinde bir yönetici, bir bayi ve
bir müşteri giriş yapmıştı. **Ana tur, bu sürümün son iki düzeltme
takımından önce yapılmış bir derlemeyle çalıştı:** bir teklif kapalıyken
kartın Başlat ve Yeniden başlat düğmeleri, risk özetinin port satırları,
kaynaktan derleme seçiminin korunması, bir Python uygulamasının kartında
türün adı ve hizmet yazılmadan hemen önce iznin denetlenmesi ondan sonra
düzeltildi. Kısa deneme bunların ilk üçüne son derlemede baktı. Aşağıdaki
sayılar ölçülenlerdir.

- **Güncellemeye** 01:33:45 ve 01:34:01 UTC'de basıldı; yeni panel 01:35:03
  ve 01:35:20'de çalışıyordu. Her güncelleme sayfası sonuna kendiliğinden,
  giriş formu göstermeden ulaştı; öteki açık sekmeler çalışmaya devam etti.
  Web sunucusu, veritabanları, PHP, PostgreSQL ve çalışan her program
  süreçlerini ve başlama zamanlarını korudu; bir programın hizmet dosyası
  değişmedi ve yeniden başlatılmadı. Dışarıdan bir okuyucu her sunucunun
  barındırılan bir sitesini yaklaşık saniyede bir sordu ve 01:33'ten
  02:37'ye kadar her birinden 3733 yanıtın 3733'ünü aldı. Yönetici değişen
  risk özetini yeni satırıyla gördü ve yeniden sundu.
- **Node.js v26.14.0:** ayar kapalıyken başlamadı, kart olası nedeni ve
  yapılacak işi söyledi; açıkken çalıştı ve sitesi yanıt verdi. **Java
  (Eclipse Temurin 21.0.13.1+2):** Debian sunucusunda, kapalı ve açık,
  aynısı.
- **Ayarın değiştirdiği,** iki sunucuda: bir deneme programının hem
  yazılabilen hem çalıştırılabilen belleğe yönelik iki girişimi
  reddedilmekten izin verilmeye geçti; öteki her girişim (başka klasörler,
  başka işlemler, başka hesaplar, ağ) aynı yanıtı aldı; systemd'nin
  hizmete bakışı yalnız o tek kuralda farklıydı.
- **İzin kapatıldı,** Node.js ayar açıkken çalışırken: süreç, hizmet
  dosyası ve yeniden başlatma sayısı reddedilen Yayına al'lar ve panelin
  yeniden başlatılması boyunca değişmedi; Yayına al yukarıdaki sözlerle,
  İngilizce ve Türkçe, reddedildi; ayar kapatılınca bir Yayına al
  Node.js'i beklendiği gibi başlarken durdurdu; izin geri gelince yine
  çalıştı. İzin yokken kutu gösterilmedi, ayarı açan bir istek de
  reddedildi.
- **Sahibin kendi kısıtı** (bir drop-in): kart bunu söyledi; bir Yayına al
  programı başlarken durdurdu ve drop-in'e dokunmadı; kaldırılınca program
  yine çalıştı.
- **Geri dönüş.** Bu sürümün kusurlu bir derlemesi, Debian sunucusunun bir
  kopyasında kendiliğinden alpha.159'a döndü: panel basıştan yaklaşık 1
  dakika 33 saniye sonra yine alpha.159'da çalışıyordu; şema 81, yeni
  sütun yok, dosyalar öncekiyle aynı ve çalışan bir programa dokunulmadı.
- **Laboratuvarda denenmeyenler:** Node.js ayar açıkken çalışırken bu
  sürümün üzerine gelen kusurlu bir derlemeden geri dönüş; ürünün bu ayar
  için kendi kaçış denemesi (laboratuvarın deneme programı aynı girişimleri
  yaptı); bir oluşturmanın Türkçe reddinin bir ekranda görülmesi (form izin
  yokken kutu göstermez); Ubuntu sunucusunda Java.

**Son derlemenin kısa denemesi**, aynı iki sunucuda, 6 Aralık 2026:

- **Güncellemeye,** ana turun derlemesinden son derlemeye, panelin kendi
  güncelleme sayfasından 06:32:28 ve 06:32:44 UTC'de basıldı; yeni panel
  06:33:59 ve 06:34:14'te çalışıyordu. Her sayfa sonuna kendiliğinden
  ulaştı, kimsenin oturumu kapanmadı; dışarıdan bir okuyucu 06:32 ile 06:55
  arasında her sunucunun barındırılan bir sitesinden 1335 yanıtın 1335'ini
  aldı. Veritabanları, PHP ve çalışan her program süreçlerini ve başlama
  zamanlarını korudu; programların hizmet dosyaları değişmedi. Debian
  sunucusunda web sunucusunu o dakikalarda Debian'ın kendi otomatik paket
  güncellemesi yeniden başlattı (daha yeni bir nginx paketi kurdu); onu
  güncelleme yeniden başlatmadı ve hiçbir yanıt kaybolmadı.
- **Türler yeniden sunulmadan önce:** Katalog yönetimi yüklenen programları,
  Ubuntu sunucusunda Python uygulamalarını da, yukarıda aktarılan sözlerle
  "Sunulmuyor" olarak gösterdi; kaynaktan derlemeyle yapılmış Python teklifi
  kutusu işaretli geldi. Bir müşterinin çalışan programının kartında Durdur
  ve Yeniden başlat açık, Yayına al kapalıydı; yukarıda aktarılan bildirim
  İngilizce ve Türkçe göründü. Bir program yeniden başlatıldı, durduruldu
  ve başlatıldı; başka hiçbir şey değişmedi. Ayarlar'da Kaydet
  nedeni söyleyerek yanıt verdi ve hiçbir şey kaydetmedi.
- **Risk özeti** İngilizce ve Türkçe, yukarıda aktarıldığı gibi okundu.
- **Yeniden sunulduktan sonra** Node.js programı ayar açıkken yayına
  alındı, çalıştı ve sitesinden yanıt verdi. İzin aboneliğinden alınınca
  Yayına al, yukarıdaki sözlerle İngilizce ve Türkçe reddedildi ve program
  sürecini korudu; izin geri verilince yeniden yayına alındı.
- **Bu denemede görülen:** yönetici türü yeniden sunduğunda zaten açık olan
  bir Programlar sayfası, sayfa yeniden yüklenene kadar bildirimini korudu
  ("Bilinen sınırlar" bölümüne bakın).
- **Bu denemede denenmeyenler:** teklifi kapalıyken bir Python
  uygulamasının kartı (iki sunucuda Python uygulaması yoktu); izni olmayan
  bir müşterinin program oluşturması (böyle bir müşterinin Ayarlar formu
  kutu göstermedi, sekme kime sorulacağını söyledi); iznin bir Yayına al'ın
  adımları arasında kapatılması.

## Kanıt

Şema 81 → 82: `082_runtime_app_jit.sql` geçişi `runtime_apps.jit` sütununu
(0 ya da 1, varsayılan 0) ekler ve `permission:program_jit` iznini,
izinleri tek tek sayan ve `permission:program_apps` tutan her hak takımına
`INSERT OR IGNORE` ile yazar; var olan hiçbir satır değişmez. alpha.159,
kaydında 82 numaralı girdi olan bir veritabanını reddeder. Risk özetinin
özeti (digest) yüklenen programlar ve kaynaktan derlemeli ya da derlemesiz
Python uygulamaları için değişir. Yardımcının bir program hakkındaki yanıtı
üç alan kazanır (kuralın yüklü değeri ve hizmet dosyasının kuralı dışarıda
bırakıp bırakmadığı ya da taşıyıp taşımadığı), bir programın hizmetini
yazan ve kanıtlayan istek de bir alan (ayar); eski bir yardımcı bunları
göndermez. Yeni nedenler: `jit_create_not_granted`,
`jit_settings_not_granted`, `jit_not_granted`, `jit_kind`,
`settings_changed` ve yayına almanın `gate_unread` nedeni. Sayfanın ilk
yükleme yolu: 361 KiB sınırının 357.97 KiB'ı, sıkıştırılmış olarak 112 KiB
sınırının 111.10 KiB'ı; hiçbir sınır yükseltilmedi (Programlar sekmesinin
Türkçe sözleri: 55 KiB'ın 54.67'si, sıkıştırılmış 14.25 KiB'ın 13.93'ü).

Bölüm bölüm testler:

- Ayarlı ve ayarsız hizmet ve kaydı izleyen kanıt:
  `TestTheSwitchOffUnitIsByteForByteTheAlpha158Unit`,
  `TestTheUnitFileSaysWhetherItLeavesTheLineOut`,
  `internal/sitesandbox/program_jit_test.go`,
  `internal/siteruntime/program_jit_test.go`,
  `TestRuntimeAppRenderIgnoresTheJITFlagForAPythonTarget`.
- Düzen adımı: `TestSchema81DatabaseUpgradesWithTheJITColumnAndThePermission`
  ve 82'ye sabitlenen çevrim dışı sürüm kurtarma örnekleri.
- İzin, oluşturma, Ayarlar ve Yayına al:
  `TestRuntimeJITCreateAndSettingsNeedTheRight`,
  `TestRuntimeJITSettingsKeepASwitchAlreadyOnAfterTheRightClosed`,
  `TestRuntimeJITRefusalNamesTheGrantorOfEachLayer`,
  `TestRuntimeJITStaleSaveWritesNothingAndTheOperationChecksTheRecordItRenders`,
  `TestRuntimeJITAdministratorActingIsNotLimitedByPlans`,
  `TestRuntimeJITOperationGateReadsTheRecordedActorsRoleNow`,
  `TestRuntimeJITResumeAtTheRenderAfterTheRightClosedIsRefusedBeforeTheRender`,
  `TestRuntimeJITGateThatCannotReadTheRecordsSaysSoAndChangesNothing`.
- Sahibin kendi ayarı ve kartın okuması:
  `TestRuntimeAppStatusReadsWhetherTheFileLeavesTheLineOut`,
  `TestRuntimeJITAppliedTellsTheOwnersOwnSetting`.
- Risk özeti ve teklifler: `TestTheRiskSummarySaysOnlyWhatThisReleaseEnforces`,
  `TestRuntimeEveryAlpha159OfferIsAskedAgain`,
  `TestRuntimeStaleOfferKeepsStartAndTheViewTellsWhoActs`,
  `TestRuntimeAlpha159SourceBuildOfferIsStaleAndKeepsTheChoice`.
- Ekranlar, İngilizce ve Türkçe: `web/tests/program-jit.test.mjs`,
  `web/tests/programs-plain-words.test.mjs`.
