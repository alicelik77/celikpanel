# v0.1.0-beta.2

[English](RELEASE-NOTES-v0.1.0-beta.2.md)

> **Yayımlandı**, 18 Aralık 2026 (UTC): sürüm commit'i `2436d0b1c`, GitHub ön sürümü 13:49:56Z, indirme portalı yaklaşık 13:57Z (dış denetim 27/27).

**Her ekran panelin veritabanı aracını adıyla anıyor: CelikDBManager.**
Şimdiye kadar ekranlarda "Veritabanı aracı" yazıyordu ve aracın adı hiçbir
ekranda geçmiyordu. Bu sürüm yalnız sözcükleri değiştirir: hiçbir şey farklı
davranmaz, hiçbir şey çalıştırılmaz ya da kapatılmaz ve panelin veritabanı
düzeni değişmez (şema 82'de kalır). beta.1 ile aynı sürümü, CelikDBManager
v0.1.0-beta.3'ü taşır. **Kurulu panelleri yalnız sahibi, panelin kendi
güncelleme ekranından günceller.**

## beta.1 gibi kurulur

- **Bu sürüm yeni kurulmuş bir sunucuya** kurulum komutuyla ya da beta.1
  çalıştıran bir sunucunun güncelleme ekranından sahibi tarafından kurulur.
- **alpha.169'dan önceki bir sürümle kurulmuş bir sunucu,** üzerinde web
  siteleri oluşturulmuşsa bu sürüme de güncellenmez; güncelleme, beta.1'de
  olduğu gibi hiçbir şey başlamadan reddedilir.

## Bu sürüm ne getiriyor

### Her ekranda ad

- **Bileşenler:** aracın satırının adı CelikDBManager'dır; hazır paketler
  "PostgreSQL + CelikDBManager" ve "MariaDB + CelikDBManager" adını taşır.
  Aracı çalıştıran ve kapatan pencereler ile phpMyAdmin ve phpPgAdmin'in
  yanındaki not ("Yerini CelikDBManager aldı") da adı söyler.
- **Veritabanları:** bir veritabanının yanındaki Aç düğmesi, araç açılırken
  görünen sözler ve aracın neden açılamadığını ve ne yapılacağını söyleyen
  her cümle CelikDBManager'ı adıyla anar. Aracın kendi başlangıç sayfası ile
  bir pencere kapatıldığında ya da bir istek reddedildiğinde gösterdiği
  sayfalar da öyledir.
- **İlk kurulum** onu adımında ve hazır ekranında adıyla anar.
- **Ana sayfadaki işlem kayıtları, 1925 portu ve güvenlik duvarı notları,
  kılavuz ve desteklenen sistemler sayfaları** onu adıyla anar.
- **Adın ilk kez görüldüğü yerde bir cümle ne olduğunu söyler:** "Panelin
  veritabanı aracı CelikDBManager". Kapalı bir aracın kartı da bunu hem
  müşteriye hem yöneticiye söyler.
- **İngilizce ve Türkçe aynıdır.** Türkçede ad eklerini kesme işaretinden
  sonra alır ("CelikDBManager'ı çalıştır").

## Güncelleme ne YAPMAZ

- **Hiçbir şeyi çalıştırmaz ya da kapatmaz.** Kapalı araç kapalı, çalışan
  araç çalışır kalır.
- **Hiçbir ayarı, veritabanını ve barındırılan hizmeti değiştirmez.**

## Bu sürüm neyi değiştirmez

- **Aracın nasıl çalıştığını:** portu (1925), sunucudaki birimleri
  (`celikpanel-dbmanager@…`), korumalı alanı, kimin ne kadar süreyle
  açabildiği aynıdır.
- **phpMyAdmin ve phpPgAdmin:** çoğul "veritabanı araçları" sözü yine onları
  anar; kurulu bir kopya, yönetici kaldırana kadar durur.
- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme önceki gibi panel olmadan çalışır.**
- **Hiçbir hak değişmez.** Müşterinin ve bayinin hakları aynıdır.

## Bilinen sınırlar

- **beta.1'in bilinen sınırları sürer;**
  [onun notlarında](RELEASE-NOTES-v0.1.0-beta.1.tr.md#bilinen-sınırlar)
  listelenir.
- **Sunucunun kendi günlüğü önceki sözcükleri korur:** panelin ve ajanının
  günlüğe yazdığı satırlar ile aracın birimlerinin açıklamaları hâlâ
  "database tool" der.
- **Önceki sürümlerin notları ve değişiklik listeleri yayımlandıkları
  sözcüklerle kalır.**
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.

## Testlerle denetlendi

Aracı anan her cümle, İngilizce ve Türkçe, panelin kendi sözleriyle;
Bileşenler sayfasında hazır paketlerin adları; aracı çalıştıran ve kapatan
pencereler; ilk kurulumun adımı; kılavuz ve sitenin sayfaları kaynaklarıyla;
panelin sayfa dosyalarının boyut sınırları (hiçbiri yükseltilmedi). Değişen
her cümlenin bağımsız bir okuması, aracın kapalı olduğu yerde açıklamasız
anıldığını buldu; bu, yayından önce düzeltildi.

## Laboratuvarda denenenler

18 Aralık 2026'da, 2 GB bellekli ve Ubuntu 26.04.1 kurulu bir sanal makinede,
bu sürümün koduyla kısa bir deneme yapıldı. Bir sunucu kurulum komutuyla
beta.1 olarak kuruldu, kendi DNS'i (PowerDNS) ve postası olan tek sunucu
olarak ayarlandı ve hazır paketten PostgreSQL ile aracı aldı; bir müşterinin
alan adına bir veritabanı açıldı ve araçta açıldı. Sunucu sonra panelin kendi
güncelleme ekranından bu sürüme güncellendi.

Güncellemeden sonra gerçek bir tarayıcıda, İngilizce ve Türkçe görülenler:
Bileşenler satırı CelikDBManager, paketleri "PostgreSQL + CelikDBManager" ve
"MariaDB + CelikDBManager" diye adlandırır; Aç düğmesi ve araç açılırken
görünen sözler onu adıyla anar; araç, güncellemeden önce açılan veritabanını
içeriğiyle açtı; aracı kapatan pencere, kapalı bir aracın yöneticinin ve
müşterinin gördüğü kartı ve aracın yeniden çalıştırılması; ana sayfadaki Aç
işlem kayıtları. Hiçbir hizmet hata vermedi, site yanıt verdi, aracın
birimleri ve portu önceki gibiydi. Güncelleme boyunca açık bırakılan bir araç
penceresi "Veritabanını panelden yeniden açın." dedi. Bu sürümle yeni
kurulan ikinci bir sunucu, ilk kurulumun gözden geçirme ve hazır ekranlarında
CelikDBManager'ı adıyla andı ve Aç çalıştı.

Denenmeyenler: Debian; MariaDB; phpMyAdmin ya da phpPgAdmin kurulu bir sunucu
("Yerini CelikDBManager aldı" notu); gerçek bir sistemde kılavuz ve sitenin
sayfaları; 1925 portunun işlem kaydı; bir bayi; çift olarak iki sunucu;
lisans hizmetinden alınan bir lisans ve genel bir yetkiliden alınan bir
sertifika (ikisinin de yerini laboratuvarın kendisininki tuttu); Arch Linux.
