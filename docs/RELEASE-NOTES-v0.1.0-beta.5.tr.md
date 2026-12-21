# v0.1.0-beta.5

[English](RELEASE-NOTES-v0.1.0-beta.5.md)

> **Yayımlandı**, 21 Aralık 2026 (UTC): sürüm commit'i `366bf79d6`, GitHub ön sürümü 04:39:23Z, indirme portalı yaklaşık 04:45Z (dış denetim 27/27).

**Bir adres birkaç adrese yönlendirilebiliyor, iletilerin içinde arama yapılabiliyor, posta kutusu boyutları GB olarak.**
Yönlendirilen bir adres birkaç adrese gidebilir; bir posta kutusunun
postası, kutuda da kalarak yönlendirilebilir. İletilerin metninde arama,
büyük posta kutularında da hemen yanıt verebilir. Posta kutusunun boyutu GB
olarak yazılır ve gösterilir, yanında "Sınır yok" vardır; kopyalama aracı
her posta kutusu için diski korur. Catch-all adresi artık alan adının
posta kutularının postasını almaz. Panelin veritabanı düzeni iki adımda
değişir (şema 84'ten 86'ya). CelikDBManager v0.1.0-beta.4'ü taşır.
**Kurulu panelleri yalnız sahibi, panelin kendi güncelleme ekranından
günceller.**

## beta.4 gibi kurulur

- **Bu sürüm yeni kurulmuş bir sunucuya** kurulum komutuyla ya da beta.4
  çalıştıran bir sunucunun güncelleme ekranından sahibi tarafından kurulur.
- **alpha.169'dan önceki bir sürümle kurulmuş bir sunucu,** üzerinde web
  siteleri oluşturulmuşsa bu sürüme de güncellenmez; güncelleme, beta.4'te
  olduğu gibi hiçbir şey başlamadan reddedilir.

## Bu sürüm ne getiriyor

### Birkaç adrese yönlendirme

- **Nerede:** alan adının E-posta bölümünde, Yönlendirme sekmesinde; ya da
  bir posta kutusunun satırında, Diğer menüsünde "Yönlendir…". Zaten
  yönlendirilen bir posta kutusu orada kendi yönlendirmesini, değiştirilmek
  üzere açar.
- **Birkaç adres:** "Şunlara yönlendir" altına bir ya da birkaç adres yazın;
  her satıra bir tane, ya da boşluk, virgül veya noktalı virgülle ayırarak.
  Bir listeyi yapıştırabilirsiniz. Bir adres en çok 20 adrese
  yönlendirilebilir. İki kişiye ulaşması gereken bir adres, iki adresli tek
  bir yönlendirmedir.
- **"Posta kutusunda da kalsın"**, yönlendirilen adres burada bir posta
  kutusuysa sunulur ve yeni bir yönlendirmede işaretli gelir. Kaydet'ten
  önce form, postaya ne olacağını tek cümleyle söyler:
  - işaretliyse: "… adresine gelen posta, posta kutusunda kalır ve ayrıca
    şunlara da gider: …";
  - işaretli değilse: "… adresine gelen posta yalnız şunlara gider: ….
    … posta kutusuna artık posta düşmez.";
  - posta kutusu olmayan bir adres için: "… adresine gelen posta şunlara
    gider: …".
- **Bir yönlendirmeyi değiştirmek:** Yönlendirme sekmesinde satırındaki
  "Değiştir…" adres ekler ya da çıkarır ve "Posta kutusunda da kalsın"ı
  değiştirir. Her satır postanın nereye gittiğini söyler; yönlendirilen bir
  posta kutusunun satırı da bunu adresin altında söyler ("Ayrıca şunlara da
  gider: …" ya da "Yalnız şunlara gider: …. Bu kutuya düşmez.").
- **Neyin reddedildiği ve neden** (hiçbir şey kaydedilmez; form ne
  yapılacağını söyler):
  - yönlendirilecek adres yok;
  - posta adresi olmayan bir şey ya da iki kez yazılmış bir adres;
  - 20'den çok adres;
  - kendisine yönlendirilen bir adres, çünkü posta döner durur ve kimseye
    ulaşmaz;
  - kendi adresine yönlendirilen bir posta kutusu: postanın orada kalmasını
    "Posta kutusunda da kalsın" sağlar;
  - burada posta kutusu olmayan bir adres için "Posta kutusunda da kalsın";
  - yönlendirmesi olan bir adres için ikinci bir yönlendirme: onun yerine o
    yönlendirme değiştirilir ("O yönlendirmeyi değiştir");
  - bu arada biri aynı yönlendirmeyi kaydettiği için eskimiş bir formdan
    yapılan değişiklik: "Kayıtlı adresleri göster" kayıtlı olanı getirir.
- **Var olan yönlendirmeler güncellemeden sonra da aynı anlama gelir.** Her
  biri yine kendi tek adresine gider. Daha önce bir posta kutusunun kendi
  adresinde yapılmış bir yönlendirme, önceki gibi o kutunun postasını
  almaya devam eder; satırı artık bunu söyler ("Yalnız şunlara gider: ….
  Posta kutusuna artık düşmez."). Posta kutuda da kalsın isteniyorsa
  yönlendirmeyi değiştirip kutuyu işaretleyin.
- **Bir posta kutusunu silmek yönlendirmesini silmez;** onay, o adrese
  gelen postanın nereye gitmeye devam edeceğini söyler.
- **Takma adlar değişmedi:** bir posta kutusunun altındaki "Takma ad ekle",
  aynı formu, posta kutusu yönlendirilecek adres olarak yazılmış hâlde açar.

### Düzeltme: catch-all adresi posta kutularının postasını alıyordu

- **Yanlış olan:** catch-all adresi olan bir alan adında, o alan adının
  bir posta kutusuna gönderilen posta, posta kutusunun kendi yönlendirmesi
  yoksa posta kutusuna değil catch-all adresine gidiyordu. Catch-all
  adresi, ayarının da söylediği gibi, yalnız posta kutusu olmayan adreslere
  gelen posta içindir.
- **Ne zamandan beri:** catch-all adresini taşıyan her sürümde;
  v0.1.0-alpha.1'de de vardı.
- **Düzeltme:** catch-all adresi olan bir alan adının her posta kutusu,
  posta sunucusunun yönlendirme haritasında artık kendi satırına sahiptir;
  bu satırlar posta kutuları oluşturulup silindikçe güncel tutulur. Zaten
  catch-all adresi olan bir sunucuyu güncellemenin kendisi düzeltir:
  panel başlarken haritayı yeniden yazar.
- **Catch-all adresine zaten gitmiş olan posta oradadır, kaybolmadı.**
  Güncelleme onu posta kutularına geri getirmez.

### Posta kutusu boyutları GB olarak

- **Posta kutusunun en büyük boyutu GB olarak yazılır ve gösterilir:** posta
  kutusu oluşturulurken, listedeki "En büyük boyutu değiştir"de, "En büyük
  boyut" ve "Kullanılan" sütunlarında ve kopyalama penceresinin yeni posta
  kutularında. Yeni bir posta kutusu yine 1 GB alır.
- **Yeni posta kutusunun formu her seferinde 1 GB ile başlar.** Bir posta
  kutusu için seçilen "Sınır yok" bir sonrakine geçmez.
- **"Sınır yok"** alanın yanındadır. Seçilince şunu söyler: "Sınır olmadan
  posta kutusu, sunucunun diski dolana kadar büyüyebilir; dolu bir disk
  bütün alan adlarının postasını durdurur." Böyle bir posta kutusu "Sınır
  yok" gösterir; "Kullanılan" sütunu da miktarı "sınır yok" ile birlikte.
- **Var olan bir posta kutusunun boyutu değişmez;** artık GB olarak
  gösterilir (1 GB'tan küçükse MB olarak, örneğin "512 MB").
- **Barındırma planının en büyük posta kutusu sınırı sürer.** Posta
  sunucusunun sayfasında "Barındırma planlarının posta sınırları" da onu GB
  olarak alır. Böyle bir sınırı olan bir planda "Sınır yok" reddedilir:
  "Bu barındırma planı en çok … boyutunda posta kutusuna izin veriyor, bu
  yüzden sınırı olmayan bir posta kutusu seçilemez ve hiçbir şey
  değişmedi." Sunucu yöneticisi onu her zaman seçebilir.

### Kopyalama aracı diski korur

- **Disk, boyut sınırı olsun olmasın her posta kutusu için korunur.**
  Kopyalama diskte her zaman 2 GB boş bırakır. Denetle, bir posta kutusu
  sunucunun diskine sığmıyorsa bunu söyler ("Sunucunun diskine sığmıyor:
  kopyalanacak …, disk … alabilir"); Kopyalamayı başlat da diske birlikte
  sığmayan posta kutularını reddeder: "Bu posta kutuları birlikte sunucunun
  diskine sığmıyor". Süren bir kopyalama yer azalınca durur: "Bu sunucunun
  diski bu kopyalamaya yetmiyor ya da dolmak üzere: kopyalama, bütün alan
  adlarının postası çalışmaya devam etsin diye diskte her zaman 2 GB boş
  bırakır. Şimdiye kadar kopyalanan posta kalır."
- **Eski posta kutusu hâlâ okunurken de ilerleme gösterilir:** önce "Önce
  iletilerin başlıkları okunuyor: büyük bir posta kutusunda bu uzun sürer
  ve ileti sayacı bundan sonra başlar. Bir şey yapmanız gerekmiyor.", sonra
  klasör, iletiler ve eski sunucudan ne kadar okunduğu.
- **Posta kutusunun satırında, Diğer menüsünde "Postasını kopyala…"
  vardır:** kopyalama penceresini o tek posta kutusu için açar. Pencere ayrıca
  posta kutularının önce oluşturulması gerekmediğini söyler.

### İleti içinde arama

- **İletilerin metninde arama, büyük posta kutularında da her posta
  programında ve web postasında hemen yanıt verir.** Posta sunucusu her
  iletinin metninin dizinini tutar. Ekler okunmaz. Bir iletinin metninin
  ilk 512 KB'ı dizine eklenir (uzun bir kitap kadar); daha uzun bir
  iletinin geri kalanı eklenmez, posta kutusunun öteki iletileri eklenir.
- **Nerede:** posta sunucusunun sayfasında (Bileşenler'den açılan Postfix),
  "İleti içinde arama" kısmında. Onu yalnız sunucu yöneticisi görür, açar ve
  kapatır.
- **Yeni bir sunucu onu kendiliğinden alır:** posta sunucusunu kuran posta
  kurulumunda, henüz hiç posta kutusu yokken. Postası olan bir sunucu onu
  "Aç"a bir basışla alır. Güncelleme onu hiçbir zaman açmaz.
- **Bastıktan sonra ne olur:** dizin önce hazırlanır, sonra açılır. Panel
  önce posta sunucusunun arama ayarlarını kapalı biçimiyle yazar, sonra
  dizinin paketi eksikse onu sistemin kendi paket kaynaklarından kurar. Onay
  şunu söyler: "Paketin kurulması posta sunucusunu yeniden başlatabilir:
  posta programlarının bağlantısı bir an kopar ve kendiliğinden yeniden
  bağlanır." Ubuntu 26.04'te laboratuvar, kurulumun posta sunucusunu bir kez
  yeniden başlattığını gördü. Sonra posta kutularında zaten olan posta arka
  planda, her seferinde bir posta kutusu, en düşük öncelikle hazırlanır. Bu
  sırada aramalar tam önceki gibi çalışır: iletileri okurlar. Kısım ne kadar
  ilerlediğini gösterir ("Hazırlanıyor: 12 / 40 posta kutusu"). Her posta
  kutusu bitince panel ayarları açık biçimine geçirir; posta sunucusu
  onları denetler ve yeniden yükler. Durdur hazırlığı bekletir; Sürdür,
  yeniden başlatmadan sonra da kaldığı yerden devam eder.
- **Açıldıktan sonra:** posta sunucusu üzerinden kaydedilen posta (örneğin
  Gönderilenler'e) hemen dizine eklenir; posta sunucusunun teslim ettiği
  posta, posta kutusunun ilk aranışında eklenir ve her posta kutusuna günde
  bir kez ve başka sunucudan her kopyalamadan sonra yeniden bakılır. Posta
  sunucusu en çok iki işlemle dizine ekler; böylece büyük bir posta kutusu
  başka birinin aramasını bekletmez. Bir posta kutusunun dizinini iki
  dakikadan uzun beklemesi gereken bir arama (örneğin büyük bir
  kopyalamadan hemen sonra) posta programında "biraz sonra yeniden deneyin"
  yanıtı alır; biraz sonra yeniden denemek çalışır.
- **Aramada ne değişir:** bütün sözcükler ve başları bulunur; bir sözcüğün
  başka biçimleri de bulunur (varsayılan İngilizce; sistemde dil verisi
  varsa Türkçe de): ödeme, ödemeler'i de bulur. Bir sözcüğün ortasından bir
  parça, örneğin bir sipariş numarasının bir kısmı, artık bulunmaz. Aç'tan
  önceki onay bunu söyler.
- **Bedeli disktir.** Dizin, posta kutusunun boyut sınırına sayılmaz.
  Laboratuvarın makinesinde ölçüldü (Debian 13, Dovecot 2.4.1): 15.000
  olağan ileti (125 MB) yaklaşık 25 saniyede hazırlandı ve 28 MB dizin
  verdi; postanın yaklaşık beşte biri. Rastgele sözcüklerden oluşan,
  hiçbir sözcüğü yinelenmeyen posta en çok yeri tutar ve kendi boyutunun
  birkaç katı yer tutabilir: her biri yaklaşık 2 MB olan 150 böyle ileti
  (305 MB) 336 MB dizin verdi. Dizin her on iletide bir diske yazılır;
  böylece dizine ekleyen işlem küçük kalır: o posta için en çok 96 MiB
  bellek.
- **Ne kadar hızlı, aynı makinede ölçüldü:** 20.000 iletili (167 MB) bir
  posta kutusunda bir arama iletileri okuyarak 1,4 saniye, dizinden 0,04
  ile 0,06 saniye sürdü.
- **Disk azalınca:** hazırlık, postanın tutulduğu diskte 2 GB kalınca durur.
  Arama açıkken o disk bu kadar dolarsa panel, posta sunucusunun gerçekten
  tuttuğu ayarlara bakarak aramayı bir dakika içinde kapatır ve dizin
  dosyalarını korur. Postanın kendisi etkilenmez: iletiler eskisi gibi gelir
  ve okunur, aramalar iletileri okur. Kısım, sunucu yöneticisinin o diskte
  yer açıp ardından Sürdür'e basacağını söyler; arama kendiliğinden yeniden
  açılmaz, diskte 2 GB ya da daha az boş yer varken Aç ve Sürdür
  reddedilir.
- **Kapat önce sorar.** Aramalar sonra yeniden iletileri okur ve bir
  sözcüğün ortasından bir parça yeniden bulunur. Yalnız her posta kutusunun
  dizin dosyaları silinir; hiçbir iletiye dokunulmaz. Paket kurulu kalır.
- **Açılamadığında hiçbir şey değiştirilmez ve posta önceki gibi
  çalışır:** sistemin paket kaynakları dizin için bir paket sunmuyorsa
  (Ubuntu'da paket, kaynakların "universe" bölümündedir: sunucu yöneticisi
  o bölümü `sudo add-apt-repository universe` ile açar) ya da onu posta
  sunucusundan farklı bir sürümle sunuyorsa (önce sunucunun bekleyen
  güncellemelerini Sistem güncellemeleri'nden kurun); sonra yeniden Aç'a
  basın. Posta sunucusu ayarları reddederse ya da yeniden yüklerken
  almazsa kapalı ayarlar geri yazılır ve kısım nedenini söyler.

## Güncelleme kendiliğinden ne yapar

- **Panelin veritabanı düzeni iki adımda değişir** (şema 84'ten 86'ya).
  85. adım her yönlendirmeye "Posta kutusunda da kalsın" ayarını verir; var
  olan her yönlendirmede kapalıdır, böylece her biri önceki gibi teslim eder.
  86. adım, arama dizininin ayarını tutan yeni bir tablo ekler; ayar
  kapalıdır. Hiçbir yönlendirmenin adresleri ve başka hiçbir satır
  değişmez.
- **Bir alan adının catch-all adresi olan bir sunucuda** panel,
  başlarken posta sunucusunun yönlendirme haritasını bir kez yeniden yazar;
  böylece alan adının posta kutuları kendi postalarını alır. Ajan henüz yanıt
  vermiyorsa birkaç kez dener; olmazsa bir yönlendirmenin ya da catch-all
  adresinin bir sonraki değişikliği aynı haritayı yazar. Catch-all adresi
  yoksa hiçbir şey yazılmaz.
- **İleti içinde arama açılmaz** ve onun için hiçbir paket kurulmaz.
- **Posta kutusu boyutları ve yönlendirmeler değişmez;** boyutlar yalnız GB
  olarak gösterilir.
- **Kopyalama aracı kendiliğinden hiçbir şey yapmaz.**

## Güncelleme ne YAPMAZ

- **Hiçbir şeyi çalıştırmaz ya da kapatmaz; hiçbir programı kurmaz ya da
  kaldırmaz.**
- **Hiçbir posta kutusunun boyutunu ve hiçbir yönlendirmenin adreslerini
  değiştirmez.**
- **Hiçbir kullanıcı adını, lisansı ve hakkı değiştirmez.**

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme önceki gibi panel olmadan çalışır.** Yönlendirme
  haritası ve arama ayarları posta sunucusunun kendi dosyalarıdır.
- **Hiçbir hak değişmez.** Yönlendirme ve posta kopyalama önceki gibi alan
  adının posta hakkına bağlıdır. İleti içinde arama yalnız sunucu
  yöneticisinindir; yeni bir hak eklenmez.
- **Veritabanı aracı ve nasıl çalıştığı:** CelikDBManager v0.1.0-beta.4
  olarak kalır; portu (1925), birimleri, korumalı alanı, kimin ne kadar
  süreyle açabildiği beta.4'teki gibidir.
- **Sunucunun sahibinin değiştirdiği bir yapılandırma dosyası korunur** ve
  panel bunu söyler; arama ayarları dosyası da buna dahildir.

## beta.4'e dönüş

- **Tamamlanmış bir güncelleme geri alınmaz.** Panel bir dönüş yolu sunmaz;
  sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi hiçbir şeyi
  durdurmadan reddeder. beta.4, panelin veritabanını bu sürümün düzeninde
  (şema 86) açmaz. Bir sunucu beta.4'e ancak güncellemeden önce alınmış,
  bütün sunucunun anlık görüntüsü ya da yedeği geri yüklenerek döner.

## Bilinen sınırlar

- **beta.1'in bilinen sınırları sürer;**
  [onun notlarında](RELEASE-NOTES-v0.1.0-beta.1.tr.md#bilinen-sınırlar),
  beta.3'ünkiler ve beta.4'ünkiler de
  [beta.3'ün notlarında](RELEASE-NOTES-v0.1.0-beta.3.tr.md#bilinen-sınırlar)
  ve [beta.4'ün notlarında](RELEASE-NOTES-v0.1.0-beta.4.tr.md#bilinen-sınırlar)
  listelenir. Kopyalama aracının orada listelenen sınırları sürer:
  kopyalamanın iki yeri bütün sunucunun ortak yeridir, klasörleri "/" ile
  ayıran ve adında "." olan bir klasörü bulunan eski bir sunucu reddedilir,
  kopyalama burada Dovecot 2.4 ister ve laboratuvarın kendi eski sunucusunda
  denendi.
- **Kopyalamayı başlat, diske karşı yalnız bir başlatmanın posta
  kutularını toplar.** Ayrı ayrı başlatılan kopyalamalar başlarken birlikte
  sayılmaz; her biri boş kalan 2 GB'ta durur.
- **Posta aktarım programının teslim ettiği posta arama dizinine, posta
  kutusunun bir sonraki aranışında ya da günlük bakışta eklenir;** geldiği
  anda değil.
- **İleti içinde aramada denenmeyenler:** gerçek bir posta programının
  "biraz sonra yeniden deneyin" yanıtını nasıl karşıladığı, hazırlanırken
  silinen bir posta kutusu ve gerçekten dolu bir diskte aramanın
  kapatılması.
- **Barındırma planlarının hak düzenleyicisi, planın en büyük posta
  kutusunu hâlâ MB olarak gösterir;** posta sunucusu sayfasındaki
  "Barındırma planlarının posta sınırları" onu GB olarak gösterir.
- **Posta kutuları panelin yedeklerine dahil değildir.** Bir sitenin yedeği
  dosyalarını ve veritabanlarını tutar, postasını tutmaz. Panel bunu sunana
  kadar posta için sahibin koruması, sunucunun kendi anlık görüntüsü ya da
  postanın başka bir kopyasıdır.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.

## Testlerle denetlendi

Her değişiklik Linux'ta kendi testlerini taşır: birkaç adrese yönlendirme,
postanın posta kutusunda da kalması, her ret, posta sunucusunun okuduğu
yönlendirme haritası catch-all adresiyle ve onsuz, güncelleme adımından
sonra var olan yönlendirmeler; GB olarak posta kutusu boyutları ve "Sınır
yok", planın reddi, yeni posta kutusu formunun 1 GB ile başlaması ve
kopyalama aracının disk koruması; gerçek bir Dovecot 2.4.1 ile ileti içinde
arama (ayarlar kapalıyken hazırlanan, sonra açılıp aranan dizin, bellek
sınırı içinde dizine eklenen rastgele sözcüklü posta ve uzun bir ileti,
kapalı ayarları yerinde bırakan reddedilmiş bir ayar, kapatma), disk
bakışı ve Durdur ile Sürdür'lü arka plan geçişi.

## Gerçek sistemlerde denenenler

21 Aralık 2026'da, Ubuntu 26.04 kurulu sanal makinelerde (her biri 2 GB
bellek; posta deposu Dovecot 2.4.2), gerçek bir tarayıcıda, Türkçe arayüzle
ve sahibin yolundan. Gerçeklerinin yerine laboratuvarın kendi lisansı ve
sertifika yetkilisi, eski sağlayıcının yerine de bir laboratuvar posta
sunucusu kullanıldı. Her teslim, sunucunun 25 numaralı kapısına yapılan gerçek
bir teslimdi ve sonucu posta kutusunda okundu (tek istisna aşağıda
yazılı). **Bu sürüm yalnız Ubuntu
26.04'te denendi; Debian 13'te denenmedi.** Güncelleme ve aşağıda arama
dahil olmak üzere aramaya kadar olan her şey, bu sürümün kodunun son küçük
düzeltmelerinden (aramanın disk bakışı ve bellek sınırları, yeni posta kutusu
formu ve aramayı posta kurulumunda hangi sunucuların aldığı) önceki hâliyle;
baştan kurulumlar ve kısa bir tekrar ise bu sürümün son koduyla yapıldı.

- **Güncelleme.** Postası, yönlendirmeleri, catch-all adresi ve kopyalanmış
  posta kutuları olan v0.1.0-beta.4'teki bir sunucu, panelin kendi güncelleme
  ekranından iki dakikadan kısa sürede güncellendi; şema 84'ten 86'ya; tek
  panel ve tek ajan çalışıyordu, site ve panel yanıt veriyordu, posta
  programları çalışıyordu.
- **Catch-all, güncellemenin kendisiyle düzeldi.** Güncellemeden önce alan
  adının bir posta kutusuna gönderilen ileti kutuya değil catch-all adresine
  gitti. Güncellemeden sonra, hiçbir şeye basılmadan, o posta kutusuna
  gönderilen ileti kutuya, var olmayan bir adrese gönderilen ileti catch-all
  adresine gitti.
- **Yönlendirme.** Güncellemeden önceki iki yönlendirme tam önceki gibi
  teslim etti. İki adresli yeni bir yönlendirme ikisine de ulaştı. "Posta
  kutusunda da kalsın" işaretliyken yönlendirilen bir posta kutusu iletisini
  aldı, hedef de aldı; işaret kaldırılınca yalnız hedef aldı; yeniden
  işaretlenince yine ikisi. Kendisine yönlendirilen bir adres cümlesiyle
  reddedildi. Bir posta kutusunun yönlendirmesi silindikten sonra postası
  yeniden kutuya geldi.
- **Posta kutusu boyutları.** Güncellemeden önce 2048 MB ile oluşturulmuş
  bir posta kutusu 2 GB gösterdi. "Sınır yok" seçili bir posta kutusu posta
  aldı; 0,5 GB'lık bir posta kutusu 512 MB gösterdi.
- **Kopyalama aracı.** Posta kutusu satırındaki "Postasını kopyala…" pencereyi
  o posta kutusu için açtı. 10.000 iletili (yaklaşık 1 GB) bir posta kutusu,
  okunurken ilerleme göstererek üç buçuk dakikada kopyalandı; eski sunucuyla
  karşılaştırıldığında eksik ya da fazla ileti yoktu ve eski sunucunun
  günlüğünde yalnız okuma komutları vardı.
- **İleti içinde arama.** Güncellemeden sonra arama kapalıydı. Aç, önce
  ayarları kapalı biçimiyle yazdı, paketi kurdu (posta deposu bir kez yeniden
  başladı) ve 15 posta kutusunu arka planda hazırladı; hazırlığın tamamında
  posta deposunun kendi ayarları kapalı diyordu ve aramalar iletileri okuyarak
  yanıt verdi; Durdur bekletti, Sürdür devam ettirdi; sonra arama
  kendiliğinden açıldı. 10.000 iletili posta kutusunda bir arama iletileri
  okuyarak yaklaşık 6 saniye, dizinden 0,06 saniye sürdü; Türkçe sözcük
  biçimleri bulundu; sonradan teslim edilen bir ileti bulundu; bir sözcüğün
  ortasından bir parça bulunmadı, başlangıcı bulundu. Henüz dizinde olmayan
  5.000 iletili bir posta kutusu (iletileri, posta aktarım programının
  teslim ettiği biçimde doğrudan klasörüne yazıldı) ilk kez aranırken
  (52 saniye), başka iki kişinin 52 araması her biri 0,01 saniyede yanıt
  aldı. Kapat önce sordu, her posta kutusunun dizin dosyalarını sildi ve
  hiçbir ileti sayısı değişmedi; posta deposu çalışmayı sürdürdü, her
  adımdan sonra teslim ve oturum açma çalıştı.
- **Baştan kurulan bir sunucu.** Kurulum komutuyla kurulup posta ve web
  postasıyla ayarlanan bir sunucuda posta kurulumu tamamlandı ve arama hemen
  ardından açıktı; paketi posta adımında kurulmuştu. Teslim edilen üç ileti
  geldi ve bir arama dizinden 0,01 saniyede yanıt aldı; Kapat'tan sonra posta
  deposu çalışmayı sürdürdü, teslim ve oturum açma çalıştı. Son düzeltmeden
  önceki ilk böyle kurulumda, web postasıyla yapılan kurulumdan sonra arama
  kapalı kalmıştı; bu düzeltildi ve kurulum yinelendi. O kurulumda arama
  ekrandan açıldı, kapatıldı ve yeniden açıldı; bir yönlendirme iki posta
  kutusuna ulaştı; catch-all adresi öteki posta kutusunun postasını almadı;
  sınırı olmayan bir posta kutusundan sonra yeni posta kutusu formu yeniden
  1 GB gösterdi.

Denenmeyenler: Debian 13; web postası olmadan yalnız postayla bir ilk
kurulum; bir arama iki dakikadan uzun beklediğinde gerçek bir posta
programının verdiği yanıt (buradaki hiçbir arama o kadar sürmedi); dizini
hazırlanırken silinen bir posta kutusu; gerçekten dolu bir diske karşı disk
bakışı; başka bir sağlayıcının sunucusundan kopyalama.
