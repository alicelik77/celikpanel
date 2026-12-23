# v0.1.0-beta.6

[English](RELEASE-NOTES-v0.1.0-beta.6.md)

> **Yayımlandı:** 2026-12-23 (UTC): sürüm commit'i `5432fb6eb`, GitHub ön sürümü 17:16:30Z, indirme sitesi yaklaşık 17:22Z (herkese açık denetim 27/27).

**Postalar virüse karşı taranıyor, her posta programı aynı klasörleri buluyor.**
Posta sunucusu ile ClamAV'ın birlikte kurulu olduğu yerde her ileti ekleriyle
birlikte taranır; açılacak bir ayarı yoktur. Her posta kutusunda Drafts,
Sent, Junk ve Trash klasörleri baştan vardır; var olan posta kutularında da.
Debian 13 ve Ubuntu 26.04'te SpamAssassin artık postayı gerçekten puanlar.
CelikDBManager v0.1.0-beta.6'yı taşır. Panelin veritabanı düzeni değişmez
(şema 86). **Kurulu panelleri yalnız sahibi, panelin kendi güncelleme
ekranından günceller.**

## beta.5 gibi kurulur

- **Bu sürüm yeni kurulmuş bir sunucuya** kurulum komutuyla ya da beta.5
  çalıştıran bir sunucunun güncelleme ekranından sahibi tarafından kurulur.
- **alpha.169'dan önceki bir sürümle kurulmuş bir sunucu,** üzerinde web
  siteleri oluşturulmuşsa bu sürüme de güncellenmez; güncelleme, beta.5'te
  olduğu gibi hiçbir şey başlamadan reddedilir.

## Bu sürüm ne getiriyor

### Postaların virüse karşı taranması

- **Ne taranır:** gelen, giden ve sunucunun posta kutuları arasındaki her
  ileti, ekleriyle birlikte.
- **Virüslü iletiye ne olur:**
  - dışarıdan gelen ya da bir posta programının veya web sitesinin bir posta
    kutusunun parolasıyla gönderdiği ileti reddedilir ve gönderen tarafa bu
    bildirilir;
  - otomatik yanıt gibi sunucunun kendi oluşturduğu ileti düşürülür: kimseye
    teslim edilmez, bildirim de gitmez; "Bir ileti ulaştı mı?" onu düşürüldü
    olarak gösterir.
- **Antivirüs postayı hiçbir zaman durdurmaz.** ClamAV durmuşsa ya da yanıt
  vermiyorsa posta, en çok yaklaşık on saniye bekledikten sonra taranmadan
  teslim edilir. ClamAV yeniden yanıt verince tarama kendiliğinden sürer.
- **Nerede görürsünüz:** posta sunucusunun sayfasının (Bileşenler, Postfix,
  Yönet) en üstündeki satır postaların taranıp taranmadığını söyler;
  taranmıyorsa nedenini ve işe yarayan tek düğmeyi gösterir: "ClamAV'ı kur",
  "Bağla", "Başlat" ya da "Yeniden başlat". Tarama kesilirse "Şu anki
  sorunlar" da bunu söyler.
- **Yeni bir posta sunucusu ClamAV ile birlikte kurulur,** sunucunun belleği
  4 GB ya da daha çoksa. Daha azsa ClamAV önerilir ama işaretli gelmez, çünkü
  yaklaşık 1,1 GB bellek kullanır. ClamAV kurulamazsa posta kurulumu yine
  tamamlanır ve posta sunucusunun sayfası onu yeniden önerir.
- **Belleği 8 GB'tan az olan bir sunucuda** panel, virüs imzaları yenilenirken
  ClamAV'ın iki kat bellek kullanmasını önler. Kendi yazdığınız bir değer
  korunur.
- **Taramayı kalıcı olarak kapatmak için** sunucuda şunu çalıştırın:
  `sudo systemctl disable --now celikpanel-virus-scan@smtp celikpanel-virus-scan@local`.
  Panel onu güncellemeden sonra da kapalı bırakır ve bunu posta sunucusunun
  sayfasında söyler; oradaki "Bağla" taramayı yeniden açar.
- **ClamAV'ı kaldırmak:** Bileşenler'den kaldırdığınızda panel önce postayı
  ondan ayırır. Postfix'e kendi yazdığınız bir süzgeç satırı ClamAV'ı
  kullanıyorsa kaldırma, hiçbir şey değişmeden reddedilir ve o satır
  gösterilir.
- **Posta taranırken ClamAV'a yalnız root ve `clamav` grubu ulaşabilir.**
  Ona soran kendi programınız varsa hesabının bu grupta olması gerekir.

### Her posta programında aynı klasörler

- **Her posta kutusunda Drafts (taslaklar), Sent (gönderilenler), Junk
  (istenmeyen posta) ve Trash (çöp) baştan vardır** ve her biri görevine göre
  işaretlidir. Bu işaretleri okuyan bir posta programı, kendi dilinde yeni
  klasörler açmak yerine bunları kullanır.
- **Güncellemeden sonra var olan posta kutularında da bulunurlar.** Hiçbir
  ileti ve var olan hiçbir klasör değişmez.
- **Eskiden oluşmuş çift klasörler birleştirilmez ve silinmez;** örneğin
  "Sent" yanındaki "Gönderilmiş Öğeler". Boş olanı silebilirsiniz. İçinde
  posta varsa önce postayı taşıyın, sonra klasörü silin.

### Veritabanı aracı

CelikDBManager v0.1.0-beta.6, v0.1.0-beta.4'ün yerini alır:

- **Görünümler, işlevler, yordamlar ve bir tablonun tetikleyicileri**
  ekranlardan okunur, oluşturulur, değiştirilir ve silinir. Çalışacak
  komutları önce olduğu gibi görürsünüz.
- **PostgreSQL'de somutlaştırılmış bir görünümün satırları** okunabilir,
  sıralanabilir ve süzülebilir.
- **Çalıştırmadığınız değişiklikler sorulmadan kaybolmaz:** bir sekmeyi ya da
  bağlantıyı kapatırken veya panele dönerken araç önce sorar.
- **Düzeltme:** süre sınırı ya da durdurma bir değişikliğin son anına denk
  gelince araç, değişiklik yapılmış olabileceği hâlde hiçbir şeyin
  değişmediğini söylüyordu. Artık veritabanının yanıtını ya da sonucun
  bilinmediğini söyler.

### Düzeltmeler

- **SpamAssassin, Debian 13 ve Ubuntu 26.04'te postayı puanlamıyordu.** Panel
  orada onun süzgecini bulamıyordu ve posta ona uğramadan geçiyordu. Artık
  posta gerçekten puanlanır: istenmeyen posta sayılan ileti işaretli gelir,
  varsayılan olarak SpamAssassin'in raporunun içinde; siz öyle
  ayarladıysanız konusu da işaretlenir. Rspamd kullanan sunucular
  etkilenmemişti.
- **SpamAssassin'in kuralları her gün yenilenir.** Sistemin paketi bunu kapalı
  bırakır; paketle gelen kurallarla sıradan bir ileti yaklaşık 3 puan fazla
  alabiliyordu. Panel, SpamAssassin'i postaya bağlarken paketin kendi günlük
  yenilemesini bir kez açar. Siz kapatırsanız kapalı kalır. Ubuntu 22.04'ün
  paketinde bu yenileme yoktur.
- **Bir paketin çalışır bıraktığı program artık güncellemeyi engellemez.**
  SpamAssassin'in paketi, panel onu kurarken böyle bir program başlatır ve
  sonraki her güncelleme hiçbir şey değişmeden reddediliyordu. Güncelleme artık
  bu programı çalışır durumda kenara ayırır ve sürer. Programın geride kaldığı
  kesin değilse güncelleme yine reddedilir ve ekran ne yapacağınızı söyler.
- **Posta artık süzgeçlerden önce değil, sonra imzalanır.** Bir spam filtresi
  giden iletiyi değiştirdiğinde DKIM imzası iletiye uymuyordu.
- **Kurulum programının desteklenen sistemler bağlantısı** sayfayı iletinin
  dilinde açar.

## Güncelleme kendiliğinden ne yapar

- **Postası ve çalışan bir ClamAV'ı olan bir sunucuda** panel, sistemin kendi
  paket kaynaklarından tek bir küçük paketi, `clamav-milter`'ı kurar ve
  postayı ClamAV'a bağlar. Bu, panel açıldıktan yaklaşık iki dakika sonra
  başlar. ClamAV bir kez yeniden başlatılır; yeniden yanıt verene kadar posta
  taranmadan geçer.
- **Antivirüsü olmayan bir sunucuya antivirüs kurulmaz.** Posta sunucusunun
  sayfası onu önerir.
- **SpamAssassin olan bir sunucuda** puanlama, güncellemeden sonra panel
  açılınca başlar ve kurallarının günlük yenilemesi açılır.
- **Dört klasör** posta sunucusunun ayarlarına eklenir ve posta sunucusuna
  ayarları yeniden okutulur.
- **Kendi düzenlediğiniz ayarlar korunur:** içinde sizin kaydınız olan Postfix
  süzgeç listeleri ve düzenlediyseniz panelin Dovecot dosyası
  (`/etc/dovecot/conf.d/99-celikpanel.conf`). İlkinde panel postaların taranıp
  taranmadığını bilmez ve bunu söyler; ikincisinde dört klasör eklenmez.
- **Veritabanı aracı yenisiyle değiştirilir.** Kapalı araç kapalı, çalışan
  araç çalışır kalır.

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme önceki gibi panel olmadan çalışır;** virüs taraması da
  öyle.
- **Panelin veritabanı düzeni, kullanıcı adları, lisanslar ve haklar olduğu
  gibi kalır.** Posta kutusu boyutları, yönlendirmeler ve ileti içinde
  aramanın ayarı da.
- **Veritabanı aracını kimin ne kadar süreyle açabildiği** ve portu (1925).

## beta.5'e dönüş

- **Tamamlanmış bir güncelleme geri alınmaz.** Panel bir dönüş yolu sunmaz;
  sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi hiçbir şeyi
  durdurmadan reddeder. Bir sunucu beta.5'e ancak güncellemeden önce alınmış,
  bütün sunucunun anlık görüntüsü ya da yedeği geri yüklenerek döner.
- **Bir güncelleme başarısız olur ve sunucu beta.5'i kendiliğinden geri
  koyarsa** beta.5, bu sürümün posta süzgeci listesini sizin sanıp olduğu gibi
  bırakabilir. Listeyi yeniden panele bırakmak için önce
  `sudo postconf -X smtpd_milters non_smtpd_milters`, sonra
  `sudo systemctl restart celikpanel-panel` çalıştırın. Bu, bir sunucuda
  denenmedi.

## Bilinen sınırlar

- **Önceki betaların bilinen sınırları sürer;**
  [beta.1](RELEASE-NOTES-v0.1.0-beta.1.tr.md#bilinen-sınırlar),
  [beta.3](RELEASE-NOTES-v0.1.0-beta.3.tr.md#bilinen-sınırlar),
  [beta.4](RELEASE-NOTES-v0.1.0-beta.4.tr.md#bilinen-sınırlar) ve
  [beta.5](RELEASE-NOTES-v0.1.0-beta.5.tr.md#bilinen-sınırlar) notlarında
  listelenir.
- **25 MB'tan büyük iletiler taranmadan geçer;** parolayla korunan bir
  arşivin içi taranamaz.
- **ClamAV yeniden başladıktan sonraki ilk saniyelerde** bir ileti taranmadan
  geçebilir. ClamAV'ın ilk virüs imzaları inene kadar bütün posta taranmadan
  geçer.
- **Posta kutuları panelin yedeklerine dahil değildir.** Bir sitenin yedeği
  dosyalarını ve veritabanlarını tutar, postasını tutmaz. Postayı sunucunun
  kendi anlık görüntüsü ya da postanın başka bir kopyası korur.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.

## Testlerle denetlendi

Virüs taraması, gerçek paketlerle kapsayıcılarda denendi; Ubuntu 26.04'te
tamamı, Debian 13'te ana adımları: temiz posta geçiyor, zararsız EICAR deneme
virüsü reddediliyor ya da düşürülüyor, durmuş ya da yanıt vermeyen ClamAV
postayı geçiriyor, elle kapatılan tarama kapalı kalıyor, ClamAV kaldırılınca
geride bir şey kalmıyor. SpamAssassin'in puanlaması iki sistemde de görüldü.
Veritabanı aracı, panelin kendi kapısından MariaDB ile açıldı. Klasör
ayarlarının, Dovecot'un iki kuşağı için de testleri vardır.

## Gerçek sistemlerde denenenler

23 Aralık 2026'da, 4 GB bellekli iki Ubuntu 26.04 sunucusunda denendi. Bu
sürüm Debian 13 sunucusunda denenmedi.

- **Yeni kurulum:** ilk kurulum ClamAV'ı seçili önerdi ve posta taranır
  durumda bitti. Zararsız EICAR deneme virüsü 25 numaralı portta da bir posta
  kutusunun parolasıyla gönderildiğinde de reddedildi; temiz posta ulaştı.
  ClamAV durmuşken, tarama elle kapatılmışken ve ClamAV kaldırılırken posta
  ulaşmaya devam etti. SpamAssassin deneme amaçlı istenmeyen iletiyi
  işaretledi. Yeni posta kutularında dört klasör vardı; Türkçe web postası
  bunları kullandı. Veritabanı aracı bir MariaDB ve bir PostgreSQL
  veritabanında birer satırı değiştirdi.
- **beta.5'ten güncelleme, panelin güncelleme ekranından:** iki buçuk
  dakikadan kısa sürdü. Saniyede bir sorulan web sitesi, web postası, posta ve
  DNS baştan sona yanıt verdi; bu sırada gönderilen her ileti ulaştı. Panel
  ardından postayı ClamAV'a kendiliğinden bağladı ve EICAR reddedildi.
  SpamAssassin postayı puanlamaya başladı ve kurallarını yeniledi. beta.5'ten
  kalan bir posta kutusuna dört klasör eklendi; iletileri ve kendi klasörleri
  değişmedi.
- **Bu denemeyle düzeltildi:** bu güncellemenin ilk denemesi, SpamAssassin
  paketinin bir yardımcı programı hâlâ çalıştığı için hiçbir şey
  değiştirilmeden reddedildi. Güncelleme artık bu durumda sürüyor.
