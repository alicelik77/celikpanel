# v0.1.0-alpha.170

[English](RELEASE-NOTES-v0.1.0-alpha.170.md)

> **Yayımlandı**, 15 Aralık 2026 (UTC): sürüm commit'i `e396b5219`, GitHub ön sürümü 14:42:29Z, indirme portalı yaklaşık 16:43Z (dış denetim 27/27).

**Bir sunucu kendisi için imzalanmış, hiçbir zaman çevrimiçi denetlenmeyen
bir lisans dosyasıyla çalışabilir.** Bu sürüm CelikPanel'in kendi sunucuları
içindir: lisans hizmetini çalıştıran sunucu da dahil bir sunucu, CelikPanel'in
operatör anahtarını tutan kişinin kendi bilgisayarında yalnız o sunucu için
imzaladığı bir lisans dosyasıyla çalışabilir. Panel dosyayı okur ve onun için
lisans hizmetine hiç sormaz. Müşterilerin lisansları değişmez. Panelin
veritabanı düzeni değişmez (şema 82'de kalır). **Kurulu panelleri yalnız
sahibi, panelin kendi güncelleme ekranından günceller.**

## alpha.169 gibi kurulur

- **Bu sürüm yeni kurulmuş bir sunucuya** kurulum komutuyla ya da alpha.169
  çalıştıran bir sunucunun güncelleme ekranından sahibi tarafından kurulur.
- **alpha.169'dan önceki bir sürümle kurulmuş bir sunucu,** üzerinde web
  siteleri oluşturulmuşsa bu sürüme de güncellenmez; güncelleme, alpha.169'da
  olduğu gibi hiçbir şey başlamadan reddedilir.

## Bu sürüm ne getiriyor

### Tek bir sunucu için imzalanmış lisans dosyası

- **Dosya `/etc/celikpanel/operator-license.json` dosyasıdır.** Onu root
  yerleştirir; panel yalnız okur. Makine kimliğiyle belirtilen tek bir sunucu
  için imzalanır ve en çok imzalandıktan bir yıl sonra olan bitiş tarihinde
  biter. Yeni bir dosya imzalanıp yeniden yerleştirilerek yenilenir.
- **Geçerli olduğu sürece panel açıktır ve lisans hizmetine hiç bağlanmaz:**
  denetim yok, yeniden deneme yok; "Tekrar kontrol et" cevabını dosyadan
  verir. Lisans sayfası sunucunun kendisi için imzalanmış bir lisansla
  çalıştığını söyler, sahibini ve bitiş tarihini yazar ve çevrimiçi
  denetlenmediğini belirtir. Lisans anahtarı formu, "Tekrar kontrol et" ve
  hesap bağlantısı gösterilmez.
- **Bitişten otuz gün önce** lisans sayfası ve ana sayfa dosyanın hangi gün
  bittiğini ve sunucunun sahibinin yeni bir dosya imzalayıp sunucuya
  yerleştireceğini söyler.
- **Bitişten sonra** panel, sunucudaki sıradan bir lisans onu açmıyorsa,
  süresi biten bir lisans gibi kapalıdır. Lisans anahtarı girilebilir.
- **Kabul edilmeyen bir dosya hiçbir şeyi açmaz ve hiçbir şeyi kapatmaz.**
  Sunucunun lisansı dosya yokmuş gibi değerlendirilir; yönetici nedeni
  (örneğin başka bir sunucu için imzalanmış ya da root dışındaki kullanıcılar
  tarafından yazılabilir) ve sunucunun sahibinin sonraki adımını söyleyen tek
  bir cümle görür. Müşteriler ve bayiler bundan hiçbir şey görmez.
- **Dosyayı kaldırmak,** bir sonraki istekte sıradan lisansı geri getirir.
- **Başka bir anahtarla imzalanmış dosya hiçbir zaman kabul edilmez;** lisans
  hizmetinin imzalı kaydı böyle bir dosya olarak okunmaz, tersi de olmaz.

### İmzalama aracı

- **`operator-licence` anahtarı tutan kişinin kendi bilgisayarında**
  (önce Windows) çalışır, hiçbir zaman bir sunucuda çalışmaz: bir CelikPanel
  sunucusunda başlamayı reddeder ve onu taşıyan bir sürüm, sürüm derlenirken
  reddedilir.
- **`new-key`** anahtar çiftini bir kez üretir ve gizli yarısını en az 12
  karakterlik, yalnız İngilizce harfler, rakamlar ve işaretlerden oluşan bir
  parolayla mühürler. Bir anahtarın üzerine asla yazmaz.
- **`sign`** bir sunucu için makine kimliğinden, sahibinden ve gün sayısından
  (verilmezse 365, en çok 366) bir dosya imzalar, onu anahtarın yanına yazar
  ve sunucunun sahibinin dosyayı doğru sahip ve izinle yerleştirmek için
  sunucunun root terminaline yapıştıracağı tek bir blok yazdırır. Dosya
  imzalandığı andan beş dakika önceden başlayarak geçerlidir; böylece saati
  sunucununkinden en çok on dakika ileri olan bir bilgisayar paneli kapatmaz.
- **`public`** anahtarın açık yarısını yazdırır.
- **`--show`** parolanın yazılırken yalnız ekranda görünmesini sağlar.

## Güncelleme ne YAPMAZ

- **Hiçbir lisans dosyası yerleştirmez.** Dosya olmadan panel tam alpha.169
  gibi çalışır.
- **Hiçbir lisansı değiştirmez:** lisans anahtarı ve lisans hizmetinin
  cevapları olduğu gibi kalır.

## Bu sürüm neyi değiştirmez

- **Müşterilerin lisansları:** böyle bir dosyası olmayan her sunucu lisansını
  tam önceki gibi alır, denetler ve korur.
- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme panelden bağımsız olarak eskisi gibi çalışır.**
- **Hiçbir yetki değişmez.** Müşterinin ve bayinin yetkileri aynıdır.

## Bilinen sınırlar

- **Dosya sunucunun makine kimliğine bağlıdır.** Yeniden kurulan bir sistem ya
  da `/etc/machine-id` dosyasındaki her değişiklik yeni bir dosya gerektirir.
- **Panel dururken geri alınan bir saat** yalnız dosyanın imzalandığı andan
  on dakikadan fazla önceye düşüyorsa fark edilir (dosya o andan beş dakika
  önceden başlayarak geçerlidir, panel de beş dakika daha tanır); panel
  çalışırken geri alınan saat hemen fark edilir.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.

## Testlerle denetlendi

Dosyanın biçimi, her reddi (bozuk, başka anahtar, başka sunucu, bağlantı,
sahibi root olmayan ya da başkalarınca yazılabilen dosya, fazla büyük dosya,
sırası bozuk ya da 366 günden uzun tarihler), saniyesine kadar bitiş, saat,
panelin çok sayıda istekte, zorlanmış bir denetimde ve bir etkinleştirmede
lisans hizmetine hiç bağlanmaması, dosyanın kaldırılması, lisans sayfası ve ana
sayfa, imzalama aracının komutları, anahtar olmadan ya da imzalama aracıyla
sürüm derlemenin reddi; Linux'ta, araç için ayrıca Windows'ta. Dosyanın
biçimine, retlerine, bitişine, saate ve lisans hizmetine hiç bağlanılmaması
kuralına ilişkin denetimlerin her biri, kodun kendi parçası çıkarıldığında
başarısız olurken görüldü. İmzalama aracının terminal istemi otomatik bir
testle değil, bir Windows konsolunda bir deneme düzeneğiyle denetlendi.

Denetlenmeyen: bu sürüm yayımlanmadan önce gerçek sistemlerde çalıştırılmadı.
