# v0.1.0-beta.11

[English](RELEASE-NOTES-v0.1.0-beta.11.md)

> **Yayımlandı:** 2026-12-26 (UTC): sürüm commit'i `7c80264e4`, GitHub ön sürümü 00:15:38Z, indirme sitesi yaklaşık 00:20Z (herkese açık denetim 27/27).

**Bu bir düzeltme sürümüdür; yanında birkaç iyileştirme var.** WireGuard, Ubuntu
26.04'e kurulabilir ve kullanıcıları değiştirilebilir. Bir hesap için yapılan çok
sayıda yanlış giriş denemesi nereden gelirse gelsin yavaşlatılır; her gün
kullandığınız tarayıcı bu yüzden dışarıda kalmaz. Alan adları listesi her alt
alan adını kendi alan adının altında gösterir. Panelin veritabanı düzeni
değişmez (şema 91). **Kurulu panelleri yalnız sahibi, panelin kendi güncelleme
ekranından günceller.**

## beta.10 gibi kurulur

- **Bu sürüm yeni kurulmuş bir sunucuya** kurulum komutuyla ya da beta.10
  çalıştıran bir sunucunun güncelleme ekranından sahibi tarafından kurulur.
- **alpha.169'dan önceki bir sürümle kurulmuş bir sunucu,** üzerinde web
  siteleri oluşturulmuşsa bu sürüme de güncellenmez; güncelleme, beta.10'da
  olduğu gibi hiçbir şey başlamadan reddedilir.

### Güncellemeden önce: WireGuard'dan beri her değişikliği reddeden sunucu

Ubuntu 26.04'te önceki bir sürümle WireGuard kurmak başarısız olabiliyor ve
sunucu ondan sonra her değişikliği reddedebiliyordu. O durumda güncelleme de
reddedilir. Önce sunucuda şu iki komutu çalıştırın:

```
sudo systemctl disable --now wg-quick@wg0
sudo systemctl restart celikpanel-agent
```

Komutlar VPN'i kapatır ve yalnız panelin ajanını yeniden başlatır. Siteler, posta
ve DNS çalışmayı sürdürür. Ardından panelin güncelleme ekranından güncelleyin,
sonra Bileşenler'de WireGuard satırındaki **Onar ve başlat**'a basıp onaylayın:
VPN'i başlatır ve sunucuyla birlikte açılmasını yeniden sağlar. Bu sorunu
yaşamayan bir sunucuda bunların hiçbiri gerekmez.

## Bu sürüm ne getiriyor

### Alan adları listesi

- **Alt alan adı kendi alan adının altında durur;** sunucunun kendi adı en
  baştadır. Bir alt alan adını bulan arama, bağlı olduğu alan adını da gösterir.
- **Liste, alan adının eklendiği günü gösterir.** Bir başlığa tıklamak listeyi
  ada, türe, diske, trafiğe ya da o güne göre sıralar; telefonda aynı işi tek bir
  alan yapar. Alt alan adları her sıralamada kendi alan adının altında kalır.
- **Sertifika işareti** bir adın yanında yalnız sorun varsa görünür: sertifika
  14 gün içinde bitiyordur ya da süresi dolmuştur. Yenilenemediyse işaret bunu da
  söyler. Son gününü okumak için adın önündeki kilidin üstüne gelin.
- **"Altyapı bölgesi" artık bütün ekranlarda ve kılavuzda "Sunucunun kendi adı"**
  diye geçer.

### Planlar

- **"Servis planları"nın yeni adı "Müşteri planları"dır;** böylece bayi
  planlarıyla karışmaz. İki sekmenin her biri, kimin için olduğunu söyleyen bir
  cümleyle başlar. Planların kendisi değişmedi.

### Panele giriş

- **Yanlış denemeler, nereden gelirse gelsin, kullanıcı adı başına sayılır.** On
  beş dakikada on yanlış denemeden sonra, hesabın tanımadığı bir tarayıcı 15
  dakika bekler. İkinci adımın yanlış kodları da sayılır. Bekleme kendiliğinden
  biter; kimsenin bir kilit açması gerekmez.
- **Daha önce giriş yapmış tarayıcının kendi sayacı vardır;** sınırı aynıdır.
  Başka yerde yapılan yanlış denemeler onu dışarıda bırakmaz. Ona yine her şey
  sorulur: parola, ikinci adım ve izin verdiğiniz adres. Panel onu bir girişten
  sonra 180 gün tanır. Yeni bir parola bunu bitirir; parolayı kendiniz
  belirlediğiniz tarayıcı tanınmaya devam eder.
- **Sayfa nedenini ve kaç dakika sonra yeniden deneneceğini söyler.** Yeni bir
  cihazdaysanız, sunucu posta gönderebiliyorsa ve hesabınızın onaylı bir adresi
  varsa beklemeniz gerekmez: parolayı postayla gelen bağlantıdan sıfırlayın ve
  o tarayıcıdan giriş yapın. Yöneticinin ya da sunucu komutunun belirlediği yeni
  bir parola da yeni bir tarayıcının hemen yeniden denemesini sağlar.
- **Adres başına sınır sürer;** bir IPv6 bağlantısı artık tek adres sayılır. Bir
  hesap için bekleme başladığında denetim günlüğüne bir kez yazılır.

### Düzeltmeler

- **WireGuard, Ubuntu 26.04'te çalışır.** Sistem WireGuard araçlarının ayarlarını
  yalnız kendi klasörlerinden okumasına izin verdiği için orada kurulum da
  kullanıcı eklemek, değiştirmek ya da kaldırmak da başarısız oluyordu. Panel
  artık o klasörü kullanır; sistemin koruması değiştirilmez.
- **VPN'de hiçbir şeye dokunmadan başarısız olan bir değişiklik artık sunucuyu
  tutmaz.** Nedenini söyleyerek biter; öteki her şey önceki gibi
  değiştirilebilir.
- **Tamamlanmayan bir WireGuard kurulumundan sonra pencere ne kaldığını söyler:**
  WireGuard'ın kurulduğunu, hangi adımın kaldığını, nedenini ve kimin ne
  yapacağını. Yeniden kurmak gerekmez.
- **WireGuard'ı Bileşenler'den başlatmak, sunucu yeniden başlayınca da VPN'i geri
  getirir.** Şimdiye kadar kalıcı olarak kapatılmış bir VPN yalnız bir sonraki
  yeniden başlatmaya kadar çalışıyordu.
- **Yavaş bir sunucuda alan adı eklemek ya da silmek,** DNS programının denetimi
  on saniyeden uzun sürdü diye artık "iç hata" ile bitmez. Denetimin artık 40
  saniyesi var. Yetmezse ekran bunu ve ne zaman yeniden deneneceğini söyler;
  denetim değişiklikten önceyse hiçbir şeyin değişmediğini de yazar.
- **Bir bileşenin sayfası daha hızlı açılır ve tek kaydırma çubuğu vardır.** Sayfa
  aynı listeyi sunucudan art arda üç kez istiyordu.
- **Panelin kendisi paket listesini okuyor diye bir kurulum artık reddedilmez.**
  Başka bir program, örneğin sistemin kendi güncellemesi, bir şey kuruyorsa
  kurulum en çok 30 saniye bekler ve bunu söyler.

### Lisans

- **Lisans metni artık lisansların ücretsiz olduğunu açıkça söyler.**

## Güncelleme kendiliğinden ne yapar

- **Hiçbir siteyi, iletiyi, DNS kaydını, planı, hesabı ya da parolayı
  değiştirmez.**
- **Panel henüz hiçbir tarayıcıyı tanımaz.** Her biri bir sonraki tam girişinde
  tanınır.

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme önceki gibi panel olmadan çalışır.**
- **Var olan veriler kalır;** panelin veritabanı düzeni de olduğu gibidir.
- **Web postasına, posta programlarına, FTP'ye, SFTP'ye ve SSH'ye giriş** eskisi
  gibidir; yeni bekleme yalnız panelin kendi girişindedir.

## beta.10'a dönüş

**Tamamlanmış bir güncelleme geri alınmaz.** Panel bir dönüş yolu sunmaz;
sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi hiçbir şeyi
durdurmadan reddeder. Bir sunucu beta.10'a ancak güncellemeden önce alınmış,
bütün sunucunun anlık görüntüsü ya da yedeği geri yüklenerek döner.

## Bilinen sınırlar

- **Önceki betaların bilinen sınırları sürer;** yalnız beta.10'un notlarındaki,
  yavaş sunucuda görülen "iç hata" burada düzeltildi. Sınırlar
  [beta.1](RELEASE-NOTES-v0.1.0-beta.1.tr.md#bilinen-sınırlar),
  [beta.3](RELEASE-NOTES-v0.1.0-beta.3.tr.md#bilinen-sınırlar),
  [beta.4](RELEASE-NOTES-v0.1.0-beta.4.tr.md#bilinen-sınırlar),
  [beta.5](RELEASE-NOTES-v0.1.0-beta.5.tr.md#bilinen-sınırlar),
  [beta.6](RELEASE-NOTES-v0.1.0-beta.6.tr.md#bilinen-sınırlar),
  [beta.7](RELEASE-NOTES-v0.1.0-beta.7.tr.md#bilinen-sınırlar),
  [beta.8](RELEASE-NOTES-v0.1.0-beta.8.tr.md#bilinen-sınırlar),
  [beta.9](RELEASE-NOTES-v0.1.0-beta.9.tr.md#bilinen-sınırlar) ve
  [beta.10](RELEASE-NOTES-v0.1.0-beta.10.tr.md#bilinen-sınırlar) notlarında
  listelenir.
- **Biri hesabınızın parolasını tahmin etmeyi sürdürdükçe** yeni bir tarayıcının
  defalarca beklemesi gerekebilir. Daha önce giriş yaptığınız tarayıcı ya
  da postayla parola sıfırlama sizi içeri alır. Onaylı adresi olmayan bir hesapta
  ve posta gönderemeyen bir sunucuda postayla sıfırlama yoktur.
- **Çerezlerini silen bir tarayıcı** ya da gizli pencere, panel için yeni bir
  tarayıcıdır.
- **Paneli yeniden başlatmak** girişteki bütün beklemeleri bitirir ve sayımı
  baştan başlatır.
- **VPN kullanıcılarındaki bir değişiklik çalışan VPN'e uygulanmaya başladıktan
  sonra başarısız olur** ve geri alınamazsa, sunucunun ajanı denetleyene kadar
  yine her değişikliği reddeder. `sudo systemctl restart celikpanel-agent` bu
  denetimi başlatır. Kurulum penceresi bunu söyler; VPN sayfasının kendisi ise
  yalnız genel olarak, yarım kalan bir değişikliğin sunucuyu tuttuğunu yazar.
- **Yavaş bir sunucuda Bileşenler sayfası ve ana sayfa hâlâ yavaş açılır;**
  yalnız tek bir bileşenin sayfası hızlandı.
- **Kurulum penceresi, yalnız panel okuma yaparken** kısa bir an paket
  yöneticisinin meşgul olduğunu söyleyebilir. Kendiliğinden yeniden bakar.
- **Alan adları listesi kısa bir an "BIND çalışmıyor" diyebilir:** BIND'in yeni
  bir alan adını aldığı saniyelerde açılırsa böyle yazar ve "Alan adı ekle"yi
  kapalı tutar. BIND çalışıyordur; sayfayı yenileyin.
- **Az önce parolası tahmin edilmeye çalışılmış bir kullanıcı adıyla açılan
  hesap** o beklemeyle başlar: ilk yeni tarayıcısı en çok 15 dakika bekler.
  Parolasını bir kez daha belirlemek beklemeyi bitirir.
- **Sertifikası elle yüklenmiş bir alan adının Güvenlik bölümü açılmayabilir**
  ve "Bu bölüm yüklenemedi" diyebilir. Sertifika siteye hizmet etmeyi sürdürür.
  Bu sürüm derlendikten sonra bulundu; alfa sürümlerinden beri paneldedir ve
  bir sonraki sürümde düzeltilir.
- **Diski yavaş bir sunucuda panelin kendisi güncelleme sırasında birkaç dakika
  kapalı kalabilir;** bu, güncelleme ekranının söylediğinden uzundur. Siteler,
  posta ve DNS bu sırada çalışmayı sürdürür.
- **Ubuntu 26.04'te VPN her başladığında sistem günlüğünde birkaç AppArmor
  "DENIED" satırı görünür.** Ubuntu'nun kendi WireGuard hizmetinden gelir, VPN'e
  etkisi yoktur.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.

## Testlerle denetlendi

Otomatik testler WireGuard'daki değişiklikleri, Ubuntu 26.04 gibi kendi klasörü
dışındaki her ayar dosyasını reddeden taklit araçlarla dener: bir değişiklik
uygulanır, çalışan VPN'e dokunulmadan önceki bir hata hiçbir şeyi tutmaz, sonraki
bir hata yine tutar, önceki bir sürümün tuttuğu sunucu ajan başlayınca serbest
kalır. Giriş için tek bir hesabı çok sayıda adresten, yanlış parolaları ve yanlış
kodları, aynı anda gelen çok sayıda denemeyi, var olmayan bir adı ve tanınan
tarayıcının sahte, süresi dolmuş ya da başka hesaba ait işaretlerini denerler.
Alan adları listesinin sırasını, sertifika işaretini, zamanında yanıt vermeyen
bir DNS denetimini ve paketler okunurken başlatılan bir kurulumu da denetlerler.

## Gerçek sistemlerde denenenler

- beta.10'da WireGuard kurulumu başarısız oldu ve sunucu değişiklikleri
  reddetti. Yukarıdaki iki komuttan sonra bu sürümün bir derlemesine güncelleme
  ekranından geçildi. Web siteleri, posta ve DNS saniyede bir soruldu, her
  seferinde yanıt verdi; hesaplar, posta kutuları ve iletiler sonra da aynıydı.
- Bu sürümle WireGuard başladı; VPN kullanıcıları eklendi ve kaldırıldı, bir
  cihaz panelin verdiği yapılandırmayla bağlandı. WireGuard kaldırılıp yeniden
  kuruldu. Sunucu yeniden başlatıldıktan sonra VPN kendiliğinden geri geldi.
- On ayrı adresten on yanlış paroladan sonra yeni bir tarayıcı doğru parolayla
  bile bekledi; daha önce oturum açmış tarayıcı girebildi. E-postadaki
  bağlantıyla, yöneticinin ya da sunucudaki komutun verdiği yeni parolayla yeni
  bir tarayıcı hemen girdi. Bekleme 15 dakika sonra kendiliğinden bitti.
- Dört alan adı art arda, hatasız silindi.
- Yalnız Ubuntu 26.04; bu sürüm Debian'da denenmedi. VPN üzerinden internet
  trafiği denenmedi.
