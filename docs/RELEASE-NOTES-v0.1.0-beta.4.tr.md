# v0.1.0-beta.4

[English](RELEASE-NOTES-v0.1.0-beta.4.md)

> **Yayımlandı**, 20 Aralık 2026 (UTC): sürüm commit'i `bc5a57ec9`, GitHub ön sürümü 16:49:33Z, indirme portalı yaklaşık 16:55Z (dış denetim 27/27).

**Posta başka bir sunucudan kopyalanabiliyor; web postası adresini kendisi alıyor.**
Bir alan adının posta kutuları, eski sağlayıcıdaki postalarının bir
kopyasıyla doldurulabilir; böylece alan adı postasını kaybetmeden sunucu
değiştirebilir. Web postası, yöneticinin bir adres yazmasına gerek kalmadan
adresini alır. Veritabanları listesindeki Aç veritabanı aracını açar; ilk
başlangıcı yavaş olmuş bir sunucunun ilk güncellemesi de artık sertifika
denetiminde durmaz. Panelin veritabanı düzeni değişir (şema 83'ten 84'e).
CelikDBManager v0.1.0-beta.4'ü taşır. **Kurulu panelleri yalnız sahibi,
panelin kendi güncelleme ekranından günceller.**

## beta.3 gibi kurulur

- **Bu sürüm yeni kurulmuş bir sunucuya** kurulum komutuyla ya da beta.3
  çalıştıran bir sunucunun güncelleme ekranından sahibi tarafından kurulur.
- **alpha.169'dan önceki bir sürümle kurulmuş bir sunucu,** üzerinde web
  siteleri oluşturulmuşsa bu sürüme de güncellenmez; güncelleme, beta.3'te
  olduğu gibi hiçbir şey başlamadan reddedilir.

## Bu sürüm ne getiriyor

### Postayı başka sunucudan kopyalamak

- **Alan adının E-posta bölümünde, Hesaplar sekmesinde "Postayı başka
  sunucudan kopyala…" düğmesine basın.** Pencere, eski sağlayıcıdaki her
  posta kutusunun iletilerini buradaki aynı adresin posta kutusuna,
  klasörleri, okundu işaretleri ve tarihleriyle birlikte kopyalar.
- **Adımlar:** eski sağlayıcının posta sunucusu adını, posta ayarlarında ve
  sertifikasında yazdığı gibi yazın ve İleri'ye basın. Alan adının her posta
  kutusu için bir satır vardır: eski sunucudaki parolasını yazın; eski
  sunucu adresten başka bir adla oturum açıyorsa o adı "Farklı kullanıcı
  adı" altına yazın. "Posta kutusu ekle" burada olmayan bir adresi ekler;
  "Satırları yapıştır" birçok "adres parola" satırını birden alır ve
  yapıştırılan metni saklamaz. Denetle'ye basın, "Başlamadan önce" kısmını
  okuyun, sonra Kopyalamayı başlat'a basın.
- **Denetle hiçbir şeyi değiştirmez.** Her satır, eski sunucunun oturum
  açmayı kabul edip etmediğini, orada kaç klasör, ileti ve megabayt
  olduğunu ve bunların buradaki posta kutusuna sığıp sığmadığını söyler.
  Yalnız denetimden geçen ve sığan satırlar kopyalanır.
- **Burada olmayan bir posta kutusunu pencere önce oluşturur;** gösterilen
  boyutla ve yazdığınız parolayla. Bu parola bu sunucunun parola kuralına
  uymuyorsa pencere buradaki posta kutusu için yeni bir parola ister.
- **Eski sunucu 993 numaralı portta TLS ile IMAP sunmalı; sertifikası
  güvenilir bir yayıncıdan gelmeli ve yazdığınız ad için geçerli olmalıdır.**
  143 numaralı port kullanılmaz. Sertifika başka adlar içinse satır o adları
  söyler; onlardan birini yazabilirsiniz. Ad herkese açık bir adrese
  çıkmalıdır: özel bir adres ya da bu sunucunun kendisi reddedilir.
- **Pencereyi ya da tarayıcıyı kapatabilirsiniz:** kopyalama sürer; E-posta
  bölümü "Kopyalanıyor: klasör x/y, şimdiye kadar n/m ileti." satırını ve
  Durdur düğmesini gösterir. Durdur kopyalamayı bitirir; kopyalanmış olan
  kalır.

Söz verdikleri:

- **Eski sunucu yalnız okunur.** Orada hiçbir şey silinmez ya da
  değiştirilmez; iletiler okundu olarak bile işaretlenmez.
- **Eski parola kopyalama için kullanılır ve saklanmaz;** ne panelin
  veritabanında ne bir günlükte. Yeniden kopyala onu yeniden sorar.
- **Bir posta kutusunun ilk kopyasında burada hiçbir şey silinmez.** Posta
  kutusunda zaten olan posta kalır.
- **Yeniden kopyalama, posta kutusunu eski sunucudaki haline göre
  günceller.** Yalnız eski sunucuda yeni olan kopyalanır; bu aracın daha
  önce kopyaladığı posta yeniden kopyalanmaz. Son kopyadan beri eski
  sunucuda silinen iletiler burada da silinir. Buraya doğrudan gelen
  iletilere ve burada yaptıklarınıza (okuma, klasöre koyma, silme)
  dokunulmaz.
- **Daha önce kopyalanmış bir posta kutusu onayınız olmadan yeniden
  kopyalanmaz.** Denetle bunu satırında zaten söyler: "Daha önce
  kopyalandı: yeniden kopyalama, son kopyadan beri eski sunucuda silinen
  iletileri burada da siler. Başlamadan önce bunu onaylarsınız."
  Kopyalamayı başlat ardından panelin kendi "Yeniden kopyalansın mı?"
  penceresini açar; pencere o posta kutularını sayar ("Bu posta kutuları
  daha önce kopyalandı: …") ve şunları söyler: "Son kopyadan beri eski
  sunucuda silinen iletiler burada da silinir.", "Buraya doğrudan gelen
  iletilere ve burada yaptıklarınıza (okuma, klasöre koyma, silme)
  dokunulmaz. Eski sunucuda hiçbir şey değiştirilmez." ve "Son kopyalama
  bitene kadar eski posta kutusunu "kopyalandı" diye boşaltmayın: yeniden
  kopyalama o iletileri burada da siler." Düğmeleri "Anladım, yeniden
  kopyala" ve "Vazgeç"tir. İlk kez kopyalanan posta kutuları listelenmez ve
  onaysız başlar; sunucu, daha önce kopyalanmış bir posta kutusunu bu onay
  olmadan başlatmaz.
- **Kopyalama sürerken eski sunucuya gelen posta o kopyalamayla gelmeyebilir.**
  Bitiş satırı bunu söyler: oraya sonradan gelen posta için daha sonra
  yeniden kopyalayın.
- **Buradaki bir posta kutusuna başka bir yolla gelmiş posta** (bu araçla
  kopyalanmamış) tanınmaz ve iki kez görünebilir. İçinde zaten posta olan
  bir posta kutusu için Denetle bunu söyler.

Sınırları:

- **Aynı anda iki posta kutusu kopyalanır;** ötekiler sıralarını bekler.
- **Bir posta kutusunun bir kopyalaması altı saat sonra biter.** Yeniden
  kopyala kaldığı yerden sürer ve bu aracın daha önce kopyaladığını yeniden
  kopyalamaz.
- **Kopyalama posta kutusunu boyut sınırının bir pay kadar altında tutar;**
  bu pay sınırın %5'i ile 50 MB'tan büyük olanıdır, böylece yeni posta
  kabul edilmeye devam eder. Kopyalama bu paya ulaşınca durur; şimdiye kadar
  kopyalanan posta kalır ve satır, posta kutusunun boyutunu yükseltip
  yeniden kopyalamanızı söyler. Boyut sınırı olmayan bir posta kutusuna
  kopyalama, diskte her zaman 2 GB boş bırakır.
- **Denetimler de sınırlıdır:** sunucu aynı anda iki posta kutusunu denetler.
- **Eski sunucuda oturum açma, bir kişi ve bir eski sunucu için beş dakikada
  on reddedilen denemeyle sınırlıdır:** her oturum açma önce bir yer alır,
  Denetle bu yeri eski sunucu oturum açmayı reddetmedikçe geri verir; sınır
  aşılınca o sunucuya birkaç dakika hiçbir şey gönderilmez ve satır kaç
  dakika olduğunu söyler. Son bir saatte denetlenmemiş bir posta kutusu
  kopyalama başlarken bir yer alır; bu yüzden sınır aşılmışsa başlamaz ve
  satırı önce denetlemenizi söyler.
- **Bir pencereye en çok 200 posta kutusu** sığar.
- **Postası kopyalanan ya da sırasını bekleyen bir posta kutusunun veya
  alan adının silinmesi reddedilir;** ret, önce kopyalamanın durdurulmasını
  söyler.

Sunucu değiştiren bir alan adı için sıra:

1. Alan adını ve posta kutularını burada ekleyin (ya da posta kutularını
   pencereye oluşturtun) ve postasını kopyalayın.
2. Alan adının postasını (MX kaydını ve kullandığı adları) bu sunucuya
   çevirin. Yeni posta artık buraya gelir.
3. Birkaç gün sonra, arada eski sunucuya gelenleri de kopyalamak için
   bir kez daha kopyalayın.
4. Bu son kopyalama bitene kadar kimse eski posta kutusunu boşaltmasın:
   yeniden kopyalama, orada silineni burada da siler.

### Web postası adresini kendisi alır

- **Web postası kurulu ve adressizse panel ona kendisi bir adres verir:**
  ilk kurulumun web postası adımından sonra, Roundcube Bileşenler'den
  kurulduktan sonra ve web postası zaten kurulu ama adressiz olan bir
  sunucuda, panel başladıktan birkaç dakika sonra.
- **Ad panelin kendi kayıtlarından gelir:** panelde kaydedilmiş posta ana
  makine adı; o yoksa `webmail.` ve panelin kendisine ait olduğunu bildiği
  bir alan adı (ilk kurulumun ana alan adı ya da sunucunun bir DNS bölgesi).
  İkisi de panelin kendisinin yanıt verdiği bir ad olamaz. Böyle bir ad
  yoksa web postası adres almaz; Roundcube sayfası ve Şu anki sorunlar,
  yöneticiden bir adres yazmasını ister.
- **Panel, yöneticinin Roundcube sayfasında yapacağının aynısını yapar:**
  adın aynı denetimi; bu sunucunun sunduğu ve bir yöneticinin sahip olduğu
  bölgede, kaydın bölgenin kendi kayıt düzenleyicisiyle eklenmesi; sertifika;
  web sunucusunun dosyası ve web postasının o adreste yanıt verdiğinin
  denenmesi. Eklediği her kayıt değişiklik geçmişine yazılır.
- **Roundcube sayfası neyi beklediğini** (DNS, sertifika ya da yalnız sizin
  yapabileceğiniz bir şey, eklenecek kayıtlarla birlikte) ve kimin işlem
  yapacağını söyler. Sizden bir şey gerekmeyen yerde kendisi yeniden bakar
  ve bitirir.
- **Adres önceki gibi "Adresi değiştir…" ile değiştirilebilir.**
- **Kaldırdığınız adres kaldırılmış kalır.** Siz ona bir adres verene kadar
  panel web postasına kendiliğinden yeniden adres vermez; yeniden
  başlatmadan ya da güncellemeden sonra da.
- **Sizi beklediği yerde sayfa "Web postasını adressiz bırak" düğmesini de
  sunar.** Panel o zaman durur ve size bunu artık sormaz; posta programları
  önceki gibi çalışır; web postasına istediğiniz zaman sayfadan adres
  verebilirsiniz.
- **Bileşenler'deki Roundcube satırı,** web postasının adresini aldığını,
  adresin yolda olduğunu (panel DNS'i ya da sertifikayı bekliyor), sizin
  işlem yapmanız gerektiğini ya da web postasının adresi olmadığını söyler
  ve web postası adresi ayarlarına bağlantı verir. Sayfayı yenilemeden
  kendiliğinden güncellenir.

### Veritabanları

- **Sol menüdeki Veritabanları sayfasında Aç artık veritabanını
  CelikDBManager'da açar.** Önceden, kartında ayrı bir Aç düğmesi olan,
  alan adının Veritabanları bölümüne götürüyordu. Veritabanının adı yine o
  bölüme götürür. Araç veritabanını açamıyorsa Aç bölüme gider; oradaki kart
  nedenini söyler.

### Güncelleme ve kurulum

- **İlk başlangıcı yavaş olmuş bir sunucunun ilk güncellemesi artık
  sertifika denetiminde durmaz.** Böyle bir sunucuda panel ilk sertifika
  dosyalarını, kurulum programı sertifika klasörünün sahiplerini ayarladıktan
  sonra oluşturmuştu. Bir sertifika verildikten sonra ilk güncelleme "file
  metadata is unsafe: /var/lib/celikpanel/tls/panel.key" ile duruyor,
  otomatik kurtarma da aynı denetimde duruyor, panel geri gelmiyordu. Böyle
  bir sunucuyu bu sürüme güncellemek, denetimden önce yalnız bu iki dosyayı
  kendiliğinden düzeltir (sahibi root, grubu panelin grubu, kipi 0640;
  içerikleri değişmeden).
- **Kurulum programı panelin ilk sertifikasını,** sertifika klasörünün
  sahiplerini ayarlamadan önce 60 saniyeye kadar bekler. Sertifika hiç
  oluşmazsa durur ve panelin günlüğünü okuyup kurulumu yeniden
  çalıştırmanızı söyler.

## Güncelleme kendiliğinden ne yapar

- **Panelin veritabanı düzeni değişir** (şema 83'ten 84'e): posta
  kopyalamalarının geçmişini tutan yeni ve boş bir tablo eklenir. Var olan
  hiçbir tablo ya da satır değişmez.
- **Panelin iki ilk sertifika dosyası, panelin sahibi olduğu yerde
  düzeltilir;** yukarıda anlatıldığı gibi. Güncellemenin root'a ait bulduğu
  dosyalar olduğu gibi kalır.
- **Web postası kurulu ve adressiz olan bir sunucuda, panel başladıktan
  yaklaşık iki dakika sonra** panel ona yukarıda anlatıldığı gibi bir adres
  verir. Bu sunucunun sunduğu ve bir yöneticinin sahip olduğu bir DNS
  bölgesine adresin kayıtlarını ekleyebilir. Kendi sorgusu adın bu sunucuya
  ulaştığını görmeden hiçbir sertifika yetkilisine sormaz; günde en çok üç
  kez sorar. Web postasının adresi olan ya da adresi kaldırılmış bir
  sunucuda hiçbir şey yapmaz.
- **Posta kopyalama kendiliğinden hiçbir şey yapmaz.** Biri Kopyalamayı
  başlat'a basmadıkça hiçbir şey kopyalanmaz.

## Güncelleme ne YAPMAZ

- **Hiçbir şeyi çalıştırmaz ya da kapatmaz; hiçbir programı kurmaz ya da
  kaldırmaz.**
- **Web postasının zaten sahip olduğu adresi değiştirmez.**
- **Hiçbir kullanıcı adını, lisansı ve hakkı değiştirmez.**

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme önceki gibi panel olmadan çalışır.** Süren bir
  kopyalama, panelin ajanı durunca durur; kopyalanmış olan kalır.
- **Hiçbir hak değişmez.** Posta kopyalamak alan adının posta hakkına
  bağlıdır: alan adının postasını yönetebilen onu kopyalayabilir; yalnız
  okuyabilen bir ekip üyesi onu görmez.
- **Veritabanı aracı ve nasıl çalıştığı:** CelikDBManager v0.1.0-beta.4
  olarak kalır; portu (1925), birimleri, korumalı alanı, kimin ne kadar
  süreyle açabildiği beta.3'teki gibidir.
- **Sunucunun sahibinin değiştirdiği bir yapılandırma dosyası korunur** ve
  panel bunu söyler.

## beta.3'e dönüş

- **Tamamlanmış bir güncelleme geri alınmaz.** Panel bir dönüş yolu sunmaz;
  sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi hiçbir şeyi
  durdurmadan reddeder. beta.3, panelin veritabanını bu sürümün düzeninde
  (şema 84) açmaz. Bir sunucu beta.3'e ancak güncellemeden önce alınmış,
  bütün sunucunun anlık görüntüsü ya da yedeği geri yüklenerek döner.

## Bilinen sınırlar

- **beta.1'in bilinen sınırları sürer;**
  [onun notlarında](RELEASE-NOTES-v0.1.0-beta.1.tr.md#bilinen-sınırlar),
  beta.3'ünküler de
  [onun notlarında](RELEASE-NOTES-v0.1.0-beta.3.tr.md#bilinen-sınırlar)
  listelenir.
- **Kopyalamanın iki yeri bütün sunucunun ortak yeridir.** Hesaplara adil
  sıra veren bir şey yoktur: çok sayıda posta kutusu başlatan bir hesap,
  kopyalamaları bitene kadar ötekileri bekletir.
- **Klasörleri "/" ile ayıran ve adında "." olan bir klasörü bulunan eski
  bir sunucu** denetimde reddedilir; denetim klasörün adını söyler. Klasörün
  adını eski sunucuda değiştirip yeniden denetleyin.
- **Kopyalama, bu sunucunun posta deposunun 2.4 sürümünü ister** (Debian 13
  ve Ubuntu 26.04'teki gibi Dovecot). Dovecot 2.3 olan bir sunucuda satır
  "Bu sunucunun posta deposu başka sunucudan kopya alamıyor" der ve sunucu
  yöneticisinin nedeni ajanın günlüğünde okuyacağını söyler.
- **Kopyalama laboratuvarın kendi eski sunucusunda denendi** (Dovecot),
  başka sağlayıcıların sunucularında denenmedi. İnternet üzerinden bir
  kopyalama, eski sağlayıcının izin verdiği hız kadar sürer.
- **İki kopyalama arasında burada sildiğiniz bir ileti normalde silinmiş
  kalır;** buradaki bir klasör tümüyle boşaltıldıysa iletileri sonraki
  kopyalamayla geri gelebilir.
- **Panelin web postası adresi için bir bölgeye eklediği kayıtlar,** adres
  kaldırıldığında ya da web postası adressiz bırakıldığında orada kalır;
  artık istemiyorsanız onları bölgenin kayıtlarından silin.
- **Güncellemesi sertifika denetiminde durmuş ve otomatik kurtarması
  beklemeye geçmiş bir sunucu kendiliğinden düzelmez.** Sahibi iki dosyanın
  sahibini ve kipini root olarak ayarlar:
  `chown root:celikpanel /var/lib/celikpanel/tls/panel.crt /var/lib/celikpanel/tls/panel.key`
  ve `chmod 0640 /var/lib/celikpanel/tls/panel.crt /var/lib/celikpanel/tls/panel.key`;
  sonra kurtarmanın yazdığı komutla bir kez yeniden dener
  (`sudo /usr/libexec/celikpanel/recovery recover --retry --snapshot …`,
  `celikpanel-release-recovery.service` günlüğünde) ve güncelleme
  ekranından yeniden günceller.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.

## Testlerle denetlendi

Her değişiklik Linux'ta kendi testlerini taşır: kopyalamanın denetimi ve her
reddi, eski sunucuya yalnız okuyan bağlantı, bir dakikadan uzun süren bir
kopyalama, boyut, süre ve oturum açma sınırları (aynı anda gönderilen
birçok oturum açma dahil), daha önce kopyalanmış bir posta kutusunun
istediği onay, kopyalama sürerken bir posta kutusunun silinmesinin reddi; web postasına verilen ad, her bekleme
durumu ve kimin işlem yapacağı, kaldırılmış kalan bir adres ve sertifika
isteklerinin günlük sınırı; Veritabanları listesindeki Aç, listenin iki
biçiminde; iki sertifika dosyasının düzeltilmesi ve kurulum programının
beklemesi.

## Gerçek sistemlerde denenenler

20 Aralık 2026'da, Ubuntu 26.04 kurulu yeni bir sanal makinede (2 GB bellek),
gerçek bir tarayıcıda, Türkçe arayüzle ve sahibin yolundan: v0.1.0-beta.3 ile
kurulmuş bir sunucu (kendi DNS'i, posta, adressiz web postası) panelin kendi
güncelleme ekranından bu sürüme güncellendi. Gerçeklerinin yerine
laboratuvarın kendi lisansı ve sertifika yetkilisi, eski sağlayıcının yerine
de bir laboratuvar posta sunucusu kullanıldı. **Bu sürüm yalnız Ubuntu
26.04'te denendi; Debian 13'te denenmedi.**

- **Güncelleme.** Sunucunun iki ilk sertifika dosyası önce, güncellemeyi
  daha önce durduran duruma (sahibi panelin kullanıcısı) getirildi.
  Güncelleme tamamlandı; sonrasında iki dosyanın sahibi root, kipi 0640'tı
  ve içerikleri değişmemişti; tek panel ve tek ajan çalışıyordu; site ve
  panel yanıt veriyordu.
- **Web postası.** Güncellemeden yaklaşık iki dakika sonra panel, hiçbir şey
  yazılmadan web postasına sertifikasıyla birlikte bir adres verdi. Adresi
  değiştirmek çalıştı. Kaldırılan adres panel yeniden başlatıldıktan sonra
  da kaldırılmış kaldı; Bileşenler satırı web postasının adresi olmadığını
  söyledi.
- **Posta kopyalama.** İki posta kutusu (3.011 ve 30 ileti) tek başlatmayla
  kopyalandı; eski sunucuyla karşılaştırıldığında eksik ya da fazla ileti
  yoktu, hiçbir işaret ve tarih farklı değildi. 10.000 iletili (yaklaşık
  1 GB) bir posta kutusu 140 saniyede tek geçişte kopyalandı; boyutu ona
  yetmediğinde denetim onu reddetti ve hiçbir şey başlamadı. Bir posta
  kutusuna kopyalama sürerken onu silmek reddedildi; Durdur kopyalamayı
  durdurdu. Sonra eski sunucuda iki ileti silindi ve üç ileti teslim edildi,
  buraya da bir ileti teslim edildi: yeniden başlatmak onay penceresini
  gösterdi; Vazgeç hiçbir şey başlatmadı; onaydan sonra o iki ileti burada
  da yoktu, üç yeni ileti buradaydı ve buraya teslim edilen ileti duruyordu.
  Denemenin tamamında eski sunucunun günlüğünde yalnız okuma komutları
  vardı; eski parola hiçbir işlem parametresinde, ortam değişkeninde,
  günlükte ya da dosyada yoktu.

Denenmeyenler: Debian 13; bu sürümle baştan bir ilk kurulum; web postasını
adressiz bırakmak; web postasında oturum açmak; başka bir sağlayıcının
sunucusundan kopyalama.
