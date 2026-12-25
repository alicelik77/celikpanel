# v0.1.0-beta.10

[English](RELEASE-NOTES-v0.1.0-beta.10.md)

> **Yayımlandı:** 2026-12-25 (UTC): sürüm commit'i `369986718`, GitHub ön sürümü 00:08:04Z, indirme sitesi yaklaşık 00:12Z (herkese açık denetim 27/27).

**Bu bir düzeltme sürümüdür; yanında tek bir yeni anahtar var.** Alt alan adı
olan bir alan adı onlar silinmeden silinmez, ClamAV imzalarını yenilerken posta
virüs taramasını bekler, açtığınız giden posta sınırları sınırlayıcı kurulur
kurulmaz geçerli olur ve her posta kutusunda bir Arşiv (Archive) klasörü vardır.
Yeni olan: bir sitenin programı, aldığı dosyaları virüse karşı taratabilir. Panelin veritabanı düzeni değişir (şema 90'dan 91'e). **Kurulu
panelleri yalnız sahibi, panelin kendi güncelleme ekranından günceller.**

## beta.9 gibi kurulur

- **Bu sürüm yeni kurulmuş bir sunucuya** kurulum komutuyla ya da beta.9
  çalıştıran bir sunucunun güncelleme ekranından sahibi tarafından kurulur.
- **alpha.169'dan önceki bir sürümle kurulmuş bir sunucu,** üzerinde web
  siteleri oluşturulmuşsa bu sürüme de güncellenmez; güncelleme, beta.9'da
  olduğu gibi hiçbir şey başlamadan reddedilir.
- **Güncelleme sırasındaki pencere güncelleme bitene kadar kalır.** beta.9'un
  notları, beta.9'a güncellerken hâlâ eski pencerenin görüneceğini söylüyordu;
  beta.9'dan başlatılan bir güncelleme için bu artık geçerli değildir.

## Bu sürüm ne getiriyor

### Yüklenen dosyaların virüs denetimi

Ziyaretçilerden dosya alan bir program için, ClamAV kurulu bir sunucuda:

- **Programın sayfasında bir anahtar:** "Bu program yüklenen dosyaları virüse
  karşı taratabilsin". Biri açıp Kaydet'e basana kadar kapalıdır. Sitenin kendi
  müşterisi açabilir; sunucuda komut çalıştırmak gerekmez. Kaydedince çalışan
  program yeniden başlatılır.
- **Soran da karar veren de programdır.** Dosyayı tarayıcıya gönderir ve yanıtı
  alır; virüslü dosyaya ne olacağı programın kendi işidir. Anahtar tek başına
  sitenin dosyalarını taratmaz.
- **Programı geliştiren için:** adres `CLAMD_SOCKET` değişkenindedir; kendi
  yazdığınız değer kalır. Adres clamd protokolünü `PING`, `VERSION` ve
  `INSTREAM` ile konuşur; bir dosya en çok 25 MB olabilir. `ERROR` ile biten bir
  yanıt ya da bağlantı kurulamaması, dosyanın **denetlenmediği** anlamına gelir.
- **Tarayıcı yoksa program normal çalışır.** Sayfa tarayıcının kurulu
  olmadığını, hazırlandığını ya da durduğunu ve ne yapılacağını söyler. Yönetici
  ClamAV'ı kurunca yeniden kaydetmek gerekmez.
- **Panel olmadan da çalışır.** Tarayıcıya giden yol kendi başına küçük bir
  servistir: `celikpanel-virus-door`. Kılavuz durumuna nasıl bakılacağını, nasıl
  kalıcı olarak kapatılacağını ve panelin dışındaki bir programın onu nasıl
  kullanacağını gösterir.
- **Bunun için bir sitenin hesabını `clamav` grubuna eklemeyin.** beta.6'nın
  notları, kendi programınızın bu gruba girmesi gerektiğini söylüyordu; onun
  yerini bu anahtar, panelin dışındaki bir program için de kılavuzdaki yol alır.

### Düzeltmeler

- **Alt alan adı olan bir alan adı,** onlar silinmeden silinmez. Ekran alt alan
  adlarını adlarıyla gösterir, nedenini söyler ve onlara götürür. Şimdiye kadar
  alt alan adları çalışmaz oluyor, silme işlemi de hiç bitmiyordu. Birkaç alan
  adını birlikte seçerseniz önce alt alan adları silinir. Önceki bir sürümde
  böyle başlamış bir silme işlemi neyi beklediğini söyler ve alt alan adı
  silinince kendiliğinden sürer.
- **Açtığınız giden posta sınırları, sınırlayıcı kurulur kurulmaz geçerli olur;**
  dakikalar sonra değil. O ana kadar sayfa, sınırların uygulanmakta olduğunu
  söyler ve kendiliğinden değişir.
- **ClamAV imzalarını yenilerken posta virüs taramasını bekler.** Şimdiye kadar
  posta, on saniye yanıt gelmezse taranmadan teslim ediliyordu; oysa yenileme de
  büyük bir ek de bundan uzun sürebilir. Artık en çok dört dakika bekler;
  çoğu zaman bir dakikadan azdır. Antivirüs postayı yine hiçbir zaman durdurmaz:
  bu sürenin sonunda ya da ClamAV durmuşsa posta taranmadan teslim edilir.
- **Her posta kutusunda bir Archive (Arşiv) klasörü vardır;** Drafts, Sent, Junk
  ve Trash'in yanında durur ve amacına göre işaretlidir, böylece posta
  programlarının arşivle düğmesi onu kullanabilir. Var olan posta kutularına
  güncellemeden sonra gelir. Hiçbir ileti ve var olan hiçbir klasör değişmez.
- **Alan adının e-posta sayfasında** "Adres oluştur" ile "Postayı başka
  sunucudan kopyala…" listenin üstünde tek satırda durur.
- **Uyarı mektuplarının konusu** artık bir sözcüğün ortasında bitmez.
- **Denetim günlüğü** bir planın haklarını ve sınırlarını sözle yazar; artık
  "[object Object]" yazmaz.
- **İspanyolca ve Almanca ilk kurulum,** daha kurulacak olan bir şeye kurulmuş
  demez.
- **Bir sınırla ilgili mektup,** bayiye "sağlayıcıya" değil, sunucunun
  yöneticisine başvurmasını söyler.
- **Güvenlik sayfası,** otomatik güncellemelerin kaynaklarını sunucunun kendi
  sistemi ve sürümüyle, sözle gösterir.

## Güncelleme kendiliğinden ne yapar

- **Yeni anahtar için boş bir tablo ekler.** Anahtar her sitede kapalıdır.
- **Posta sunucusunun ayarlarına Archive klasörünü ekler.**
- **Hiçbir siteyi, iletiyi, DNS kaydını, planı ya da hesabı değiştirmez.**

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme önceki gibi panel olmadan çalışır.**
- **Var olan veriler kalır.** Hesaplar, haklar, parolalar ve oturum açma
  eskisi gibidir. Posta, önceki gibi virüse karşı taranır.

## beta.9'a dönüş

**Tamamlanmış bir güncelleme geri alınmaz.** Panel bir dönüş yolu sunmaz;
sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi hiçbir şeyi
durdurmadan reddeder. Bir sunucu beta.9'a ancak güncellemeden önce alınmış,
bütün sunucunun anlık görüntüsü ya da yedeği geri yüklenerek döner.

## Bilinen sınırlar

- **Önceki betaların bilinen sınırları sürer;**
  [beta.1](RELEASE-NOTES-v0.1.0-beta.1.tr.md#bilinen-sınırlar),
  [beta.3](RELEASE-NOTES-v0.1.0-beta.3.tr.md#bilinen-sınırlar),
  [beta.4](RELEASE-NOTES-v0.1.0-beta.4.tr.md#bilinen-sınırlar),
  [beta.5](RELEASE-NOTES-v0.1.0-beta.5.tr.md#bilinen-sınırlar),
  [beta.6](RELEASE-NOTES-v0.1.0-beta.6.tr.md#bilinen-sınırlar),
  [beta.7](RELEASE-NOTES-v0.1.0-beta.7.tr.md#bilinen-sınırlar),
  [beta.8](RELEASE-NOTES-v0.1.0-beta.8.tr.md#bilinen-sınırlar) ve
  [beta.9](RELEASE-NOTES-v0.1.0-beta.9.tr.md#bilinen-sınırlar) notlarında
  listelenir.
- **Virüs denetimi izni, sitenin hesabıyla çalışan her şey için geçerlidir:**
  programı, PHP'si ve zamanlanmış görevleri. Sayfa bunu söyler.
- **Her site için aynı anda bir dosya taranır,** iki dosya gönderilebilir. Ötekiler
  kısa bir süre sıra bekler; çok sayıda dosyayı birlikte gönderen bir program
  bazıları için hata alır ve yeniden sormalıdır. Bütün siteler birlikte,
  sunucunun her iki işlemcisi için bir tarama yapabilir: en az bir, en çok dört.
- **Bazı ClamAV kitaplıkları uymaz:** programın dosyanın kendisini göndermesi
  gerekir (`INSTREAM`); yalnız dosyanın yolunu gönderen bir kitaplık reddedilir.
- **Postanın taranmadığı yerde,** örneğin posta sunucusu olmayan bir sunucuda,
  ClamAV'a kimin sorabileceğini ClamAV'ın kendi paketinin ayarları belirler.
  Anahtar onları daraltmaz.
- **Bir hesabın ek kullanıcıları anahtarı görmez;** hâlâ sitenin kendi sınırları
  dışında çalışan bir Node.js uygulamasında da görünmez.
- **Bir sitenin yedeği anahtarı içermez.** Yedeği geri yüklemek onu olduğu gibi
  bırakır.
- **ClamAV imzalarını yenilerken** bir iletiyi göndermek daha uzun sürebilir; bu
  kadar beklemeyen bir posta programı gönderilemedi diyebilir.
- **Yavaş ya da çok yoğun bir sunucuda** alan adı eklemek ya da silmek, sunucunun
  DNS denetimi zamanında yanıt vermezse "iç hata" ile bitebilir. Alan adları
  listesine bakıp yeniden deneyin.
- **Bir posta programının önceden başka bir adla açtığı arşiv klasörü**
  birleştirilmez ve silinmez.
- **Panelin elle değiştirdiğiniz Dovecot ayar dosyası** yazdığınız gibi kalır ve
  Archive klasörünü almaz.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.

## Testlerle denetlendi

Virüs denetimi anahtarı otomatik testlerle denendi: üçü dışındaki her komut
tarayıcıya varmadan reddedilir, yalnız listedeki bir hesap geçer; boyut, süre ve
bağlantı sınırları tutar. Yeni tablo, dolu bir veritabanında otomatik testlerle
denendi. Otomatik testler ayrıca alt alan adı olan bir alan adını tek başına ve
birkaçıyla birlikte silmeyi dener, giden posta sınırlarını sınırlayıcı
kurulduktan sonra izler ve önceki bir sürümün posta ayarlarının tanınıp
yenisine getirildiğini denetler.

## Gerçek sistemlerde denenenler

Ubuntu 26.04, iki işlemcili bir sunucu:

- Güncelleme ekranından beta.9'dan bu sürümün bir derlemesine geçildi: posta, web
  sitesi ve DNS saniyede bir soruldu, her seferinde yanıt verdi; hesaplar, posta
  kutuları ve iletiler sonra da aynıydı. Son düzeltmeler ardından aynı yolla
  kuruldu.
- ClamAV imzalarını yenilerken dört web sitesi büyük dosyalar taratıyordu: deneme
  virüsü taşıyan 27 iletinin hepsi reddedildi, 27 temiz iletinin hepsi birer kez
  ulaştı. Posta en çok 77 saniye bekledi.
- ClamAV durdurulduğunda ya da kaldırıldığında posta saniyeler içinde, taranmadan
  ulaştı.
- Virüs tarayıcısını kullanmasına izin verilen program, panel dururken de yanıt
  aldı; izni olmayan reddedildi.
- Alt alan adı olan alan adı silinmedi ve sunucuda hiçbir şey değişmedi; alt alan
  adı silindikten sonra alan adı silinebildi. Sunucu yeniden başlatıldıktan sonra
  her şey geri geldi.
- Yalnız Ubuntu 26.04; bu sürüm Debian'da denenmedi.
