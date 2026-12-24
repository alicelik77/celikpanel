# v0.1.0-beta.9

[English](RELEASE-NOTES-v0.1.0-beta.9.md)

> **Yayımlandı:** 2026-12-24 (UTC): sürüm commit'i `b60e7f5f5`, GitHub ön sürümü 14:09:48Z, indirme sitesi yaklaşık 14:13Z (herkese açık denetim 27/27).

**Panel artık İspanyolca ve Almanca da konuşuyor:** ekranları, kılavuzu ve bir
hesap hakkında yazdığı mektuplar. Dili küçük bir menüden seçersiniz. Güncelleme
sırasında sayfayı kaplayan pencere de artık güncelleme bitene kadar kalır.
Panelin veritabanı düzeni değişir (şema 89'dan 90'a). **Kurulu panelleri yalnız
sahibi, panelin kendi güncelleme ekranından günceller.**

## beta.8 gibi kurulur

- **Bu sürüm yeni kurulmuş bir sunucuya** kurulum komutuyla ya da beta.8
  çalıştıran bir sunucunun güncelleme ekranından sahibi tarafından kurulur.
- **alpha.169'dan önceki bir sürümle kurulmuş bir sunucu,** üzerinde web
  siteleri oluşturulmuşsa bu sürüme de güncellenmez; güncelleme, beta.8'de
  olduğu gibi hiçbir şey başlamadan reddedilir.

## Bu sürüm ne getiriyor

### Panel İspanyolca ve Almanca

- **Dört dil:** Türkçe, İngilizce, İspanyolca ve Almanca. Ekranlar, ilk
  kurulum, yardım ve panelin içindeki kullanım kılavuzu dördünde de vardır;
  tarihler, sayılar ve sıralama da dile uyar.
- **Küçük bir dil menüsü** üst çubukta, giriş sayfasında ve ilk kurulumda durur;
  her dil kendi adıyla yazar. Telefonda kişisel menünüzün içindedir. Türkçe ile
  İngilizce arasındaki düğmenin yerini alır.
- **İlk ziyarette** panel tarayıcınızın dilinde açılır; o dili bilmiyorsa
  İngilizce açılır. Daha önce kullandığınız bir tarayıcı, siz başka bir dil
  seçene kadar eski dilinde kalır.
- **Türkçe ya da İngilizcede kalırsanız** ekranlarda bu menü ve aşağıdaki
  düzeltilmiş cümleler dışında hiçbir şey değişmez.

### Tek dilde mektuplar

- **Hesabınızla ilgili mektuplar ve bildirimler** artık yalnız sizin dilinizde
  gelir; örneğin sınırlar, giden posta, güvenlik, zararlı yazılım ya da
  yöneticiler için izleme uyarıları hakkında olanlar.
- **Diliniz, menüden seçtiğiniz dildir.** Bu sürümle ilk kez oturum
  açtığınızda panel, ekranınızın dilini saklar. Sonra onu yalnız menüden
  yaptığınız bir seçim değiştirir; başka dildeki bir tarayıcıdan oturum açmak
  değiştirmez.
- **Dili saklanmamış bir hesaba** bu mektuplar önceki gibi İngilizce ve Türkçe
  birlikte gider. Ek bir adrese giden mektuplar da öyledir; çünkü panel orada
  kimin okuduğunu bilmez.
- **Unutulan parola için gelen mektup,** istendiği giriş sayfasının dilindedir.

### Yeni bir sitenin karşılama sayfası

- **Yeni ve henüz boş bir sitenin gösterdiği sayfa** ziyaretçinin tarayıcısına
  uyar: Türkçe, İngilizce, İspanyolca ya da Almanca; başka herkese İngilizce.
- **Zaten var olan sayfalar olduğu gibi kalır.**

### Düzeltmeler

- **Güncelleme sırasındaki pencere güncelleme bitene kadar kalır;** başlangıçtan
  en çok altı dakika sonra kalkar, sayfayı yenileseniz de yerinde durur. Şimdiye
  kadar panel daha yeniden başlarken, yaklaşık iki dakika sonra
  kaybolabiliyordu. Sunucu güncellemenin başladığını hiç doğrulamazsa pencere
  yine iki dakika sonra kalkar. **Bu, beta.9'dan başlattığınız güncellemeler
  için geçerlidir:** beta.9'a güncellerken hâlâ eski pencereyi görürsünüz.
- **Birbiriyle çelişen** ya da bir düğmenin veya sayfanın adını yanlış söyleyen
  İngilizce ve Türkçe cümleler, ekranlarda ve kılavuzda düzeltildi. Örneğin
  posta kuyruğunun düğmesi "Kuyruğu boşalt" diyordu; oysa bekleyen postaları
  gönderir, hiçbir şey silmez. Artık "Kuyruktakileri şimdi gönder" yazar.

## Güncelleme kendiliğinden ne yapar

- **Her hesaba,** mektuplarının dili için boş bir alan ekler. Hiç kimsenin dili
  tahmin edilmez: kişi bir sonraki oturumunda saklanır.
- **Hiçbir siteyi, posta kutusunu, DNS kaydını ya da planı değiştirmez.**

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme önceki gibi panel olmadan çalışır.**
- **Var olan veriler kalır.** Hesaplar, haklar, parolalar ve oturum açma
  eskisi gibidir.

## beta.8'e dönüş

**Tamamlanmış bir güncelleme geri alınmaz.** Panel bir dönüş yolu sunmaz;
sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi hiçbir şeyi
durdurmadan reddeder. Bir sunucu beta.8'e ancak güncellemeden önce alınmış,
bütün sunucunun anlık görüntüsü ya da yedeği geri yüklenerek döner.

## Bilinen sınırlar

- **Önceki betaların bilinen sınırları sürer;**
  [beta.1](RELEASE-NOTES-v0.1.0-beta.1.tr.md#bilinen-sınırlar),
  [beta.3](RELEASE-NOTES-v0.1.0-beta.3.tr.md#bilinen-sınırlar),
  [beta.4](RELEASE-NOTES-v0.1.0-beta.4.tr.md#bilinen-sınırlar),
  [beta.5](RELEASE-NOTES-v0.1.0-beta.5.tr.md#bilinen-sınırlar),
  [beta.6](RELEASE-NOTES-v0.1.0-beta.6.tr.md#bilinen-sınırlar),
  [beta.7](RELEASE-NOTES-v0.1.0-beta.7.tr.md#bilinen-sınırlar) ve
  [beta.8](RELEASE-NOTES-v0.1.0-beta.8.tr.md#bilinen-sınırlar) notlarında
  listelenir.
- **İspanyolca ve Almanca metinleri, ana dili bu diller olan biri okumadı.**
  Yanlış ya da tuhaf bir sözü lütfen
  ["Hata bildir"](https://github.com/alicelik77/celikpanel-feedback) ile
  bildirin.
- **CelikDBManager yalnız İngilizce ve Türkçe konuşur.** İspanyolca ya da
  Almanca panelden açılınca İngilizcedir.
- **Ziyaretçilerinizin gördüğü sayfalar,** bir site askıdayken, bakımdayken,
  aylık trafiğini doldurduğunda ya da daha kurulurken İngilizce ve Türkçe
  birliktedir.
- **Bir posta kutusuna %90 dolduğunda gelen ileti** İngilizce ve Türkçe kalır.
- **Komut satırı araçları ve günlükler** İngilizce ve Türkçe kalır.
- **Sunucunun seyrek görülen birkaç iletisi,** örneğin bir şeyi bekleyen bir
  alan adı silme işlemi hakkında, hâlâ İngilizce çıkabilir.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.

## Testlerle denetlendi

Mektuplar ve sunucunun cümleleri, İngilizce ve Türkçede önceki hâlleriyle
karşılaştırıldı: üretilen 38.485 metnin hiçbiri farklı değildi. Otomatik bir
test, bir cümlesi eksik olan ya da eski bir İngilizce cümleden çevrilmiş kalan
bir dilin sunulmasını reddeder. Hesaplardaki yeni alan, dolu bir veritabanında
otomatik testlerle denendi. Güncelleme sırasındaki pencere, arka planda
bırakılan bir sayfayla da, otomatik testlerde ve denetlenen bir saatle denendi.
Karşılama sayfasına gerçek bir tarayıcıda İngilizce ve Türkçe bakıldı.

## Gerçek sistemlerde denenenler

- Yalnız Ubuntu 26.04; bu sürüm Debian'da denenmedi.
- beta.8'den güncelleme panelin kendi güncelleme ekranından başlatıldı; posta,
  siteler, web postası ve DNS yanıt vermeyi sürdürdü; planlar, hesaplar ve posta
  kutuları sonrasında aynıydı.
- Bir sonraki güncellemenin penceresi, sekme arka plandayken sonuna kadar kaldı,
  sayfa yenilenince geri geldi ve "güncellendi" ile bitti.
- Bir müşteri paneli İspanyolca, bir bayi Almanca, yönetici Türkçe kullandı; her
  seçim çıkıştan sonra ve başka bir tarayıcıda korundu.
- Parola, sınır, durdurulan posta kutusu ve uyarı mektupları teslim edildi,
  İspanyolca ve Almanca okundu; hiç giriş yapmamış müşteri sınır ve durdurulan
  kutu mektuplarını İngilizce ve Türkçe aldı.
- Yeni ve boş bir sitenin sayfası ziyaretçinin tarayıcısına göre İspanyolca,
  Almanca, Türkçe ya da İngilizce göründü; beta.8'de açılmış sitenin sayfası
  değişmedi.
- Almanca yapılan ilk kurulum çalışan bir sunucuyla bitti; güncellenen sunucunun
  tamamı yeniden başlatılınca bütün hizmetler geri geldi.
