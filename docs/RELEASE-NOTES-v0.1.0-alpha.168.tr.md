# v0.1.0-alpha.168

[English](RELEASE-NOTES-v0.1.0-alpha.168.md)

> **Yayımlandı**, 13 Aralık 2026 (UTC): sürüm commit'i `b6d7293b6`, GitHub ön sürümü 00:00:25Z, indirme portalı yaklaşık 00:04Z (dış denetim 27/27).

**Veritabanı aracının programını ve ekranlarını taşıyan bir sürüm.** Her
sürüm artık CelikDBManager `v0.1.0-beta.1` ile derlenir: programı ve
ekranları, sürüm derlenirken imzasına göre denetlenir. Bir sunucu kurulurken
ya da güncellenirken hiçbir şey indirilmez. Hiçbir şey sunulmaz ve hiçbir
ekranda yeni bir şey görünmez: araç kurulu değildir, kapısı kapalı kalır ve
1925 numaralı portta hiçbir şey dinlemez. İki PHP veritabanı aracı önceden
olduğu gibi çalışır. Panelin veritabanı düzeni değişmez (şema 82 kalır).
**Kurulu panelleri yalnız sahibi, panelin kendi güncelleme ekranından
günceller.**

## alpha.167'den güncelleme

1. Önceden olduğu gibi panelin kendi güncelleme ekranından güncelleyin.
2. **Panelin veritabanı düzeni değişmez** (şema 82 kalır). Yeni panel
   başlamadan önce başarısız olan bir güncelleme kendiliğinden alpha.167'ye
   döner. Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.167'ye
   dönmek" bölümüne bakın.
3. Kimsenin oturumu kapanmaz. Güncelleme hiçbir siteyi, web sunucusunu, PHP
   hizmetini, veritabanını, posta hizmetini, DNS hizmetini, güvenlik
   duvarını, VPN'i ya da programı yeniden başlatmaz: her biri çalışan
   sürecini korur.

## Bu sürüm ne getirir

### Veritabanı aracı sürümün içinde gelir

- **Program**, panelin ve yardımcısının yanına,
  `/opt/celikpanel/bin/celikdbmanager` olarak, sahibi root ve kipi 0755
  olarak konur. Onu hiçbir şey başlatmaz.
- **Ekranlar** panelin kendi programının içindedir.
- **Sürüm derlenirken denetlenir.** Sürüm, tam olarak
  `deploy/dbmanager/PIN` dosyasında adı geçen araç sürümünü alır: imzası
  aracın açık anahtarıyla denetlenir, arşivinin her dosyası yerine, türüne ve
  kipine göre denetlenir ve program, PIN'in adını verdiği sağlama toplamına
  sahip olmalıdır. Dosyaları geçmeyen bir sürüm derlenmez. Bir sunucu kurulurken
  ya da güncellenirken araçtan hiçbir şey indirmez.
- **Lisansı ve bildirimleri** sürümün arşivinde,
  `third-party/celikdbmanager/` içindedir: lisansı, sürüm kaydı, tam
  kaynağının yayımlandığı yer ve yapıldığı parçaların lisansları. Bunlar
  sunucuya kopyalanmaz. CelikDBManager, kendi lisansıyla değiştirilmeden
  taşınan ayrı bir CELIKBROS programıdır; tek başına onun için hiçbir
  ücret alınmaz (`NOTICE` ve `LICENSE` bunu söyler).

### Durgun bir sunucuda ne değişir

- **Panel yardımcısına araç hakkında sorar.** Panel başlarken yardımcısından
  aracın çalışan her örneğini durdurmasını ister ve bu başarılı olana kadar
  yeniden ister; sonra aracın durumunu yardımcıdan her 30 saniyede bir okur.
  Bu isteklerin hiçbiri bir şey yazmaz. Aracın olmadığı bir sunucuda yanıt
  "kurulu değil"dir; bu yüzden kapı kapalı kalır. HTTPS olmadan çalışan bir
  panel hiçbir şey sormaz.
- **1925 numaralı port**, araç kurulu değilken boş kalır ve panelin sayfaları
  onu anmaz. Kurma düğmesi hiçbir ekranda yoktur ve araç bileşenler
  listesinde yer almaz.

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

**Bu güncellemeden önce hiçbir şey yapmak gerekmez.**

Güncelleme, her güncellemede olduğu gibi, çalışırken önceki programların bir
kopyasını saklar. Aracın programıyla birlikte saklanan her kopya ve
hazırlanan her sürüm yaklaşık 16,7 MB büyür.

## Güncellemeden sonra ne beklenir

- **Kimsenin oturumu kapanmaz.** Güncelleme, her güncellemede olduğu gibi,
  sunucudaki paneli ve yardımcısını yeniden başlatır.
- **Güncelleme hiçbir siteyi, web sunucusunu, PHP hizmetini, veritabanını,
  posta, DNS, FTP ya da SSH hizmetini, güvenlik duvarını, VPN'i ya da
  programı yeniden başlatmaz:** her biri çalışan sürecini korur.
- **Hiçbir ekranda yeni bir şey yok.** Veritabanı ekranları ve iki PHP
  veritabanı aracı önceden olduğu gibi görünür ve çalışır.
- **Yeni bir dosya:** `/opt/celikpanel/bin/celikdbmanager`. Aracın hiçbir
  hizmeti yoktur ya da çalışmaz ve 1925 numaralı portta hiçbir şey dinlemez.
- **Barındırılan bir sitenin ziyaretçisinin fark ettiği:** güncelleme
  sırasında da sonrasında da hiçbir şey.

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme, önceden olduğu gibi panel olmadan çalışır.**
- **İki PHP veritabanı aracı** önceden olduğu gibi 1924 numaralı porttaki
  kendi kapılarında açılır.
- **Hiçbir yetki değişmez.**
- **alpha.167 notlarının "Bu sürüm neyi değiştirmez" bölümündeki maddeler
  olduğu gibi kalır.**

## alpha.167'ye dönmek

- **Başarısız olan bir güncelleme**, yeni panel başlamadan önce
  **kendiliğinden alpha.167'ye döner.** Dönüş önceki programları tam olarak
  eski hâline koyar; böylece aracın program dosyası yine yoktur.
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel geri dönüş yolu sunmaz
  ve sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi reddeder.
- **alpha.167 yeniden çalışsaydı**, aracın program dosyasına bakmazdı:
  hiçbir ekran taşımadığı için kapısı kapalı kalır ve yardımcısına araç
  hakkında hiçbir şey sormaz.

## Bilinen sınırlar

- **Kaynaktan kurulmuş bir sunucuda** (yayımlanmış bir sürümden değil)
  aracın program dosyası yoktur ve paneli aracın ekranlarını taşımaz.
  Yayımlanmış bir sürüme güncelleme ikisini de getirir.
- **Programların saklanan her kopyası ve hazırlanan her sürüm**, sunucunun
  her birinden sakladığı sayı kadar, yaklaşık 16,7 MB büyüktür.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.
- **alpha.167'nin bilinen sınırları olduğu gibi kalır**
  ([alpha.167 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.167.tr.md)).

## Laboratuvarda denenenler

Son derleme 12 Aralık 2026'da birbirine bağlı iki laboratuvar sunucusunda
(Debian 13 ve Ubuntu 24.04; ikisi de alpha.167'den, panelin güncelleme
ekranından güncellendi) ve yeni kurulan bir Debian 13 sunucusunda denendi.

- **Derleme:** aracın dosyaları olmadan başlatılan sürüm derlemesi durdu ve
  neyin indirileceğini söyledi. Dosyalarla birlikte aracın imzasını ve
  sağlama toplamlarını denetledi; programını, lisans metinlerini ve
  ekranlarını yerine koydu.
- **Güncelleme:** kimsenin oturumu kapanmadı ve her hizmet çalışan sürecini
  korudu. Aracın programı yerindeydi: sahibi root, kipi 0755, sağlama toplamı
  PIN'deki değer. Beş dakika sonra 1925 numaralı portta hiçbir şey
  dinlemiyordu, aracın hiçbir hizmeti ya da süreci yoktu ve panelin hiçbir
  ekranı, bileşen listesi ya da sayfası onun adını anmıyordu. Panelin
  veritabanı şema 82'de kaldı.
- **Başarısız olan bir güncelleme:** bilerek bozulmuş bir derleme, panel
  durduktan yaklaşık bir dakika sonra kendiliğinden alpha.167'ye döndü ve
  güncelleme ekranı bunu tıklamadan söyledi. Güncellemeden önce programın
  yerine konan bir dosya değişmeden geri geldi ve araçtan hiçbir şey kalmadı.
- **Programlar yerine konurken kesilen bir güncelleme** yaklaşık 28 saniye
  sonra kendiliğinden alpha.167'ye döndü (Ubuntu): önceki programlar tam
  olarak yerindeydi ve aracın program dosyası yoktu. Barındırılan bir site
  tek bir yanıtı kaçırdı.
- **Sunucunun yeniden başlatılması:** siteler yanıt verdi, panel ve
  yardımcısı birer kez başladı, araçtan hiçbir şey başlamadı ve hiçbir
  hizmet hata vermedi.
- **Temiz kurulum:** Debian 13'te kurulum komutuyla. Aracın programı
  yerindeydi, araçtan hiçbir şey çalışmıyordu, 1925 numaralı portta hiçbir
  şey dinlemiyordu ve bileşen listesi onun adını anmıyordu.
- **Aracın kendisi, yalnız laboratuvar sunucularında elle açılarak** (hiçbir
  ekran onu sunmaz): panel 1925 numaralı portu yeniden başlamadan açtı ve
  araç kapatılınca yeniden kapattı. İki sunucuda da bir müşterinin
  PostgreSQL ve MariaDB veritabanları araçta açıldı; bir tablo oluşturuldu,
  satırlar eklendi, değiştirildi ve silindi, tablo kaldırıldı. Araç kendi
  sınırları içinde çalışmayı sürdürdü ve sistem hiçbir çağrısını reddetmedi.
- **Disk:** hazırlanan her sürüm yaklaşık 17 MB büyüdü.

Denenmeyenler: kaynaktan kurulmuş bir sunucu, araç açıldıktan sonra yapılan
bir geri dönüş, panelin başlarken yardımcısına yaptığı istekler
(başarılı olduklarında bunlar için hiçbir şey yazılmaz), Arch Linux.

## Kanıt

Şema değişikliği yok: şema 82 kalır (geçiş yok, yeni tablo yok, yeni ayar
satırı yok). Hiçbir kayıt biçimi değişmez. Güncellemenin ve dönüşün
programları yerine koyuşu, aracın programı için 0755 kipiyle yayımlanan
sabit bir yer kazanır: alpha.167'den bir güncelleme yeni sürümün programını
yerine koyar, bir dönüş ise önceki programları tam olarak eski hâline koyar;
bu da aracın program dosyasını bırakmaz. Güncelleme, hiçbir şeyi durdurmadan
önce yeni sürümün kurtarma takımını yerine koyar; böylece güncellemenin ve
dönüşünün her kaydını o takım yazar ve okur. Sürümün sağlama toplamı listesi
yeni dosyaları anar. Yardımcının uyumluluk bildirimi biçimini korur. Sürüm
sırası 167 → 168. Risk özetinin özeti değişmez.

Bölümlere göre testler:

- Aracın sürümünün denetimi: `TestParsePinIsStrict`,
  `TestCommittedPinAndKey`, `TestVerifyAcceptsTheReleaseLayout`,
  `TestVerifyRefusesEachMismatchWithItsWord`,
  `TestScreenNamesThatWouldChangeTheirFolderAreRefused`,
  `TestRealReleaseFiles`, `TestTwoFetchesAtOnce`.
- Aracı taşıyan derleme: `TestCurrentInACarryingBuildIsThePin`,
  `TestCurrentWithoutTheCarryingBuildIsNone`,
  `TestDBManagerCarriedScreensAreThePlacedRelease`, `TestManagementBuildTags`,
  `TestCarryingTagGatesOnlyItsFiles`, `TestHeaderConstraintsReadOnlyTheHeader`;
  sürüm arşivinin kendi testi `deploy/test-dns-owner-tools-package.sh` ve
  `deploy/test-bootstrap-update-contract.sh`; sürümün iki derlemesi aynı
  arşivi verir.
- Güncelleme, dönüş ve kurtarma:
  `TestDBManagerProgramOnTheRealUpdatePathAtEveryCheckpoint`,
  `TestDBManagerProgramMaterialPreparationKilledAtEveryPoint`,
  `TestDBManagerProgramFollowsCandidateAndSnapshotAtEveryCheckpoint`,
  `TestDBManagerProgramForwardCrashThenReturn`,
  `TestDBManagerProgramOwnerEditBlocksReturn`, `TestDBManagerProgramMaterial`,
  `TestDBManagerProgramMaterialCompletion`,
  `TestDBManagerProgramSlotNameIsTheSandboxProgram`;
  `deploy/test-dbmanager-carried-return.sh`, alpha.165'in kendi
  `rollback.sh` betiğiyle de.
- Panelin sayfa kuralları: `TestDBManagerPanelPolicyNamesTheDoorOnlyWhileItListens`
  ve `TestDBManagerPanelPolicy`.
