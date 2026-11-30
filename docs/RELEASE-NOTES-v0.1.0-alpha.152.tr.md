# v0.1.0-alpha.152

[English](RELEASE-NOTES-v0.1.0-alpha.152.md)

> **Yayımlandı**, 30 Kasım 2026 (UTC): sürüm commit'i `09874d636`, GitHub ön sürümü 19:01:08Z, indirme portalı yaklaşık 19:04Z (dış denetim 27/27).

**Bir güvenlik sürümü: panelin kendi ana makine adındaki başka bir web
sitesinin ya da hizmetin tarayıcıya koyduğu ya da değiştirdiği bir giriş
çerezi artık bir kişiyi başka bir hesaba sokmaz.** Başka bir şey eklenmedi.
Panelin veritabanı düzeni değişmez. **Kurulu panelleri yalnız sahibi,
panelin kendi güncelleme ekranından günceller.**

## alpha.151'den güncelleme

1. Panelin kendi güncelleme ekranından, eskisi gibi güncelleyin.
2. **Panelin veritabanı düzeni değişmez** (şema 81 olarak kalır). Yeni panel
   açılmadan önce başarısız olan bir güncelleme kendiliğinden alpha.151'e
   döner. Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.151'e
   dönmek" bölümüne bakın.
3. **Güncellemeden önce yapılmış girişler çalışmayı sürdürür.** Bir kez
   giriş isteyen birkaç durum "Güncellemeden sonra ne beklenir" bölümünde
   sıralanır. Bir müşterinin hiçbir şeyi yeniden başlatılmaz, yeniden
   yüklenmez ya da kesintiye uğramaz.

## Bu sürüm neye karşı korur, neye karşı korumaz

- **Panelin kendi ana makine adını her bağlantı noktası paylaşır.** Tarayıcı,
  panelin giriş çerezini panelin tam ana makine adındaki her web sitesine ya
  da hizmete, bağlantı noktası ne olursa olsun gönderir; böyle bir web sitesi
  ya da hizmet tarayıcıda panelin adıyla bir çerez de koyabilir.
- **Bu sürümden itibaren böyle bir web sitesinin ya da hizmetin koyduğu ya
  da değiştirdiği bir çerez reddedilir.** Bu sürümün panel sayfaları onu,
  hiçbir hesapta bir şey yapılmadan ya da yazılmadan önce reddeder. Kişi
  giriş sayfasında tarayıcının gönderdiği çerezin bu sayfanın girişine ait
  olmadığını okur ve kendi hesabında devam etmek için bir kez giriş yapar.
- **Yapmadığı şey: böyle bir web sitesinin ya da hizmetin okuduğu bir çerez,
  bu sürümden önce olduğu gibi onun tarafından hâlâ kullanılabilir.** Bu
  yüzden alpha.148 sürüm notlarındaki cümle geçerliliğini korur: bu ana
  makine adı yalnız panel için kullanılmalıdır.

## Nasıl çalışır

Panel her girişte kendi sayfasına, yanıtının bir başlığında
(`X-CelikPanel-Session-Proof`) ikinci bir değer verir: giriş anahtarı.
Onu yalnız panelin sayfası, tarayıcının panelin tam adresi ve bağlantı
noktası için ayırdığı depoda saklar ve panele gönderdiği her istekle
birlikte yollar; başka birinin tarayıcıya koyduğu bir çerez bu anahtara ait
olmadığı için panel isteği reddeder. Anahtar panelin kendi gizli anahtar
dosyasından ve girişten hesaplanır; bu yüzden sunucuda yeni hiçbir şey
saklanmaz ve yedeklenecek yeni bir şey yoktur.

## Güncellemeden sonra ne beklenir

- **Güncelleme hiçbir girişi sonlandırmaz ve bir müşterinin hiçbir şeyini
  yeniden başlatmaz, yeniden yüklemez ya da kesintiye uğratmaz:** ne bir
  programı, ne bir zamanlanmış görevi, ne bir PHP havuzunu, ne web
  sunucusunu, ne bir veritabanı oturumunu. Sürerken panel kullanılamaz;
  barındırılan siteler, posta, DNS ve veritabanları çalışmaya devam eder.
  Yeni panel ilk açılışında tek bir ayar yazar: bu sürümün ilk açıldığı an.
- **Güncelleme sayfası, eskisi gibi, sonuna kendiliğinden ulaşır.**
  Güncelleme sırasında açık olan sayfalar, bu sürümü yükledikten sonra da,
  yeniden giriş istemeden çalışmayı sürdürür.
- **Güncellemeden eski bir girişten "Farklı giriş yap" önce bir kez giriş
  ister.** Sayfa bu sürümü yükledikten sonra, güncellemeden önce giriş
  yapmış bir kişinin ilk "Farklı giriş yap"ı giriş sayfasını şu satırla
  açar: "Panel güncellendi ve bu oturum güncellemeden önce açılmıştı. Devam
  etmek için yeniden giriş yapın; sunucuda hiçbir şey değişmedi." O tek
  girişten sonra "Farklı giriş yap" ve "Hesabıma dön" eskisi gibi çalışır.
  Güncelleme sırasında bir "Farklı giriş yap" oturumunda olan kişiden de,
  sayfa bu sürümü yükleyince, aynısı istenir. Güncellemeden önce açılmış ve
  bu sürümü henüz yüklememiş bir sayfadan başlatılan "Farklı giriş yap"
  yine çalışır; o sayfa bir sonraki yeniden yüklenişinde kişi bir kez giriş
  yapar ve giriş sayfası, andığı iki nedenden hiçbiri gerçekleşmemiş olsa
  da, sonraki maddedeki sözleri gösterir.
- **Başka bir bağlantı noktası ya da silinmiş site verileri.** Giriş
  anahtarı panelin tam adresi ve bağlantı noktası için saklanır. Bu sürümde
  yapılmış bir girişte, paneli aynı ana makine adının başka bir bağlantı
  noktasında açmak (örneğin yeni bir
  panel portu denenirken) ya da tarayıcının panel için sakladığı site
  verilerini silmek bir kez giriş ister; giriş sayfası şunu söyler: "Bu
  tarayıcıda bu sayfanın giriş anahtarı artık yok: site verileri silinmiş ya
  da panel başka bir adreste veya bağlantı noktasında açılmış. Yeniden giriş
  yapın; sunucuda hiçbir şey değişmedi."
- **Sayfanın sakladığını okumasına izin veren ama yeni bir şey saklamasına
  izin vermeyen bir tarayıcı** (bazı sıkılaştırılmış ya da gizli kipler)
  her yeniden yüklemede ve her yeni sekmede yeniden giriş yapar. Giriş
  sayfası bunu bir kez söyler: "Bu tarayıcı panelin giriş anahtarını
  saklamasına izin vermiyor; bu yüzden bu sekme kapanınca, sayfa yeniden
  yüklenince ve her yeni sekmede yeniden giriş yapmanız gerekir." Panel
  için site verileri tümüyle engellenmiş bir tarayıcı ise, bu sürümden
  önce olduğu gibi, panelin sayfalarını hiç açmaz (bkz. "Bilinen
  sınırlar").
- **Panelin önünde, panelin yanıtlarından bilinmeyen başlıkları çıkaran bir
  vekil sunucu ya da güvenlik programı:** giriş eskisi gibi çalışır ve giriş
  sayfası, tarayıcı ile panel arasındaki bir şeyin panelin giriş anahtarını
  çıkardığını söyler (her giriş sayfasında değil; bkz. "Bilinen sınırlar").
  Böyle bir tarayıcı yalnız bu sürümden önceki kadar korunur. Yönetici
  `X-CelikPanel-Session-Proof` yanıt başlığının geçmesine izin vermelidir.
- **Güncellenen panel açıldıktan yaklaşık beş dakika sonra** panel,
  alpha.150'den beri her güncellemeden sonra olduğu gibi, hâlâ sınırlarının
  dışında olan sitelere bir kez daha bakar; sınırlarının içindeki bir siteye
  dokunulmaz (bkz. alpha.151 sürüm notları).

## Panelle giriş çereziyle çalışan betikler

Giriş yapıp sonra panelin giriş çerezini (bir API belirteci değil) gönderen
bir betik için bu sürümde yapılacak bir şey yoktur: giriş anahtarını
taşımayan bir istek eskisi gibi kabul edilir. API belirteçleri etkilenmez.

## alpha.151'e dönmek

- **Başarısız olan bir güncelleme kendiliğinden alpha.151'e döner** ve bu
  sürümden geride hiçbir şey bırakmaz: tek ayar, yalnız yeni panel gerçekten
  açıldığında yazılır.
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel geri dönüş yolu sunmaz;
  sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi reddeder.
- **alpha.151'i elle geri getirmeyin.** Yine de geri getirilirse, bu
  sürümün yazdıklarını yok sayar: ayarı, başlığı ve tarayıcıların sakladığı
  anahtarları. Daha sonra bu sürüme ya da daha yeni bir sürüme yapılan bir
  güncellemeden sonra, alpha.151 altında giriş yapmış kişiler bir kez giriş
  yapar (ayar, bu sürümün ilk açıldığı anı korur).

## Bilinen sınırlar

- **Konulmuş bir çerezin hâlâ kabul edildiği durumlar.** İki durum:
  - güncellemeden sonraki 24 saat boyunca, güncellemeden önce yapılmış bir
    girişin çerezi, sayfası hiçbir giriş anahtarı tutmayan bir tarayıcıya
    konulduğunda (örneğin kişinin çıkış yaptığı ya da güncellemeden beri
    giriş yapılmamış bir tarayıcı);
  - giriş yanıtları başlık olmadan ulaşan bir tarayıcı (bkz. "Güncellemeden
    sonra ne beklenir"): yalnız bu sürümden önceki kadar korunur.

  Açık bırakılmış ve bu sürümü henüz yüklememiş bir alpha.151 sayfası da
  anahtar göndermez: bu sürümü yükledikten sonra korunur.
- **Panelin kendi sayfalarında çalışan bir betik** giriş anahtarını
  okuyabilir ve kişi yerine işlem yapabilir; bu sürüm buna karşı korumaz.
  Panelin açtığı veritabanı araçları panelin kendi adresi altında sunulur.
- **Tekrarlanan çerez koyma bir kişinin girişini tekrar tekrar
  kapatabilir.** Böyle bir web sitesi ya da hizmet panelin çerezini tekrar
  tekrar değiştirebilir; her seferinde kişiden giriş istenir ve giriş
  sayfası, yöneticinin onu değiştiren şeyi araması gereken ana makine adını
  söyler. Böyle bir web sitesi ya da hizmet, kendi adına çok sayıda çerez
  yazarak panelin çerezini tarayıcıdan dışarı da itebilir; o zaman kişiden
  "Oturumunuz sona erdi. Bulunduğunuz sayfaya dönmek için giriş yapın."
  genel sözleriyle, sayfa yeniden yüklendikten sonra ise hiçbir neden
  gösterilmeden giriş istenir: ikisi de nedeni söylemez.
- **Çıkarılmış giriş anahtarı uyarısı her giriş sayfasında görünmez.**
  Laboratuvarda, çıkıştan hemen sonra gelen giriş sayfasında ve tarayıcı
  yeniden başlatıldıktan sonraki ilk giriş sayfasında yoktu; giriş sayfası
  yeniden yüklenince göründü.
- **Panel için site verileri tümüyle engellenmiş bir tarayıcı** (sayfanın
  sakladığını okumak da başarısız olur) paneli açmaz: sayfa "CelikPanel
  beklenmeyen bir hatayla karşılaştı. Sayfayı yeniden yükleyerek güvenli
  biçimde tekrar deneyin." der. Bu, bu sürümle gelmedi: sayfanın başka
  bölümleri tarayıcının saklama alanını alpha.151'de de böyle okuyordu. O
  tarayıcıda panelin adresi için site verilerine izin verin.
- **Panel ilk açılışının anını kaydedemezse** (kendi veritabanı yazmayı
  reddederse) güncellemeden önceki girişler taşınmaz: herkes bir kez giriş
  yapar. Panelin günlüğü bunu söyler.
- alpha.151'in açık listesi, bu sürümün kapatmadığı yerde açık kalır
  ([alpha.151 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.151.tr.md)).

## Laboratuvarda denenenler

Laboratuvar denetimi bitti: iki deneme sunucusunda, bir Debian 13 ve bir
Ubuntu 24.04 sunucusunda, 30 Kasım 2026'da, yaklaşık 15:50 ile 17:10 UTC
arasında tek bir tur. İki sunucu da alpha.151 ile, bir yönetici, bir bayi
ve bir müşteri birkaç sekme ve tarayıcıda giriş yapmış durumda başladı ve
panelin kendi güncelleme sayfasından bu sürümün derlemelerine güncellendi.
Bu tur için panelin kendi ana makine adında kurulan bir web sitesi panelin
çerezini okudu ve başka çerezler koydu. Tarayıcı Chromium'du. Aşağıdaki
rakamlar ölçüldüğü gibidir; laboratuvarın karşılaştıkları "Bilinen
sınırlar"dadır.

- **Güncelleme,** düğmeye basılmasından sayfanın kendiliğinden bittiğini
  söylemesine kadar Debian 13'te 94, Ubuntu 24.04'te 102 saniye sürdü; bu
  sürümün iki derlemesi arasındaki ikinci güncelleme 74 ve 76 saniye.
  İkisi de kimsenin girişini kapatmadı: açık olan her sekme giriş formu
  görmeden devam etti ve bu sürümde yapılmış bir giriş, ikinci
  güncellemenin yeniden başlatmasından sonra da kullanılıyordu. Tek ayar
  her sunucuda bir kez, yeni panelin gerçek açılışında yazıldı.
- **Anahtar her istekle gider.** Bir girişten sonra sayfanın panele
  gönderdiği her istek anahtarı taşıdı: Debian 13'te sekiz sayfada 85
  isteğin 85'i, Ubuntu 24.04'te 58 isteğin 58'i. Girişin yanıtı anahtarı ve
  `Cache-Control: no-store` başlığını taşıdı.
- **Konulmuş bir çerez reddedilir.** İki sunucuda da (İngilizce ve Türkçe)
  web sitesi, giriş yapmış yöneticinin tarayıcısına bir müşterinin çerezini
  koydu: sayfanın sonraki isteği reddedildi, giriş sayfası nedeni söyledi
  ve ana makine adını andı, müşterinin hesabında hiçbir şey yapılmadı ve
  kaydedilmedi, tek bir giriş yöneticiyi geri getirdi. Aynı çerez çıkış
  yapılmış bir tarayıcıya konulduğunda da reddedildi.
- **Reddedilen bir istek hiçbir şey yazmaz.** Yanlış anahtarla ve anahtar
  tutulmadan gönderilen istekler, hiçbir çerez yazılmadan, girişin son
  kullanım zamanı değişmeden ve denetim kaydı oluşmadan reddedildi;
  karşılaştırma için başlıksız gönderilen aynı istek o zamanı değiştirdi.
- **"Bilinen sınırlar"daki 24 saatlik durum bir kez üretildi:** bir
  müşterinin güncellemeden önceki girişi, çıkış yapılmış bir tarayıcıya
  konulduğunda kabul edildi.
- **Web sitesinin okuduğu bir çerez,** bu notların söylediği gibi, başka
  bir makineden anahtar olmadan çalıştı. "Farklı giriş yap" ve "Hesabıma
  dön" böyle isteklere anahtar vermeden yanıt verdi.
- **Güncellemeden eski bir girişten "Farklı giriş yap"** (bir bayinin
  girişi) yukarıda verilen sözlerle reddedildi; ne bir oturum ne de bir
  "Farklı giriş yap" kaydı oluştu. Tek bir girişten sonra "Farklı giriş
  yap" ve "Hesabıma dön" çalıştı; her yanıt kendi girişinin anahtarını
  taşıdı. Güncellemeden beri yeniden yüklenmemiş bir sayfadan yapılan
  "Farklı giriş yap" çalıştı ve o sayfa yeniden yüklenince bir kez giriş
  istedi.
- **İki adımlı giriş ve parola değişikliği** (iki sunucuda): iki adımlı
  girişi açmak ve kapatmak ek bir giriş istemeden sürdü; kodla giriş
  çalıştı; parola değişikliği kişinin öbür tarayıcısındaki girişi kapattı
  ve ardından tek bir giriş yapıldı.
- **Silinmiş site verileri, gizli pencere, iki sekme, iki tarayıcı:**
  çerezin ve saklama alanının ya da yalnız saklama alanının silinmesi,
  duruma uyan sözlerle bir kez giriş istedi; gizli pencere, birinde yeni
  giriş yapıldıktan sonra iki sekme ve aynı anda giriş yapmış iki tarayıcı
  hatasız çalıştı.
- **Yolda çıkarılan başlık** (bu tur için kurulan, yalnız bu başlığı
  çıkaran bir vekil sunucu): giriş ilk denemede çalıştı ve yeniden
  istenmedi. O tarayıcıya konulan bir çerez, "Bilinen sınırlar"ın söylediği
  gibi, kabul edildi. Aynı tarayıcı vekil sunucu olmadan açıldığında
  sonraki girişinde anahtarı sakladı ve uyarı geri gelmedi.
- **Web sitesinin yazdığı çok sayıda çerez** panelin çerezini tarayıcıdan
  dışarı itti. Onlar oradayken giriş çalıştı; gittikten sonra tek bir
  giriş yetti.
- **Tarayıcıda saklanan çevrimdışı sayfa ve panel açılırken gösterilen
  sayfa** alpha.151'dekiyle aynı sözleri taşıdı; çevrimdışı sayfanın
  denetimi artık çerez göndermiyor.
- **Başarısız olacak biçimde hazırlanmış bir güncelleme** (Debian 13,
  alpha.151'den): sunucu kendiliğinden alpha.151'e döndü ve sayfa bunu
  söyledi; bu sürümün ayarı yazılmamıştı ve önceki girişler çalışmayı
  sürdürdü.
- **Laboratuvarda denenmeyenler:** panelin başka bir bağlantı noktasında
  açılması (iki deneme sunucusu birbirine bağlı ve bağlı bir sunucu port
  denemesini reddeder); tarayıcının sayfanın saklama alanını engelleyen
  kendi kipi (Chromium'da giriş çerezini koruyan böyle bir kip yok;
  saklama alanı laboratuvarca başarısız kılındığında sayfa "Bilinen
  sınırlar"da anılan hatayı gösterdi); başka bir sekme anahtarı az önce
  değiştirdiğinde sayfanın isteği bir kez daha göndermesi ve yanlış
  anahtarla yapılan çıkışın kullanım sayılmaması (yalnız testler);
  güncellemeden eski bir girişten bir yöneticinin "Farklı giriş yap"ı (bir
  bayininki denendi; ret aynıdır); tamamlanmış bir güncellemede
  `rollback.sh`; Chromium dışındaki tarayıcılar.

## Kanıt

Şema değişikliği yok: `internal/db/migrations/` altında hiçbir dosya
değişmez; düzen 81 olarak kalır. Tek bir ayar satırı:
`panel_settings` içinde `auth.signin_proof_since`; bu sürümün ilk gerçek
açılışında bir kez yazılır (açılış denetiminde asla), sonra hiç değişmez.
Yeni ret kodları, her biri hiçbir şey yazmayan bir 401 (ne `last_seen`, ne
sonlandırılan bir oturum, ne `Set-Cookie`): `SIGNIN_PROOF_MISSING` ve
`SIGNIN_PROOF_MISMATCH`; var olan `SIGNIN_FROM_BEFORE_UPDATE` de
güncellemeden eski bir girişten gelen "Farklı giriş yap"ı ve böyle bir
girişle gönderilen yanlış bir anahtarı yanıtlar. Yanlış anahtarla yalnız
`POST /api/v1/auth/logout` kabul edilir ve boşta kalma süresini ilerletmez.
Anahtar, girişte, ikinci adımında, iki adımlı giriş değişikliklerinde,
"Farklı giriş yap"ta ve "Hesabıma dön"de `Cache-Control: no-store` ile
`X-CelikPanel-Session-Proof` başlığında verilir; "Farklı giriş yap" ve
"Hesabıma dön" onu yalnız geldiği girişin anahtarını taşıyan bir isteğe
verir. Veritabanı araçlarının vekili her `X-CelikPanel-*` başlığını iki
yönde de çıkarır. Sayfanın ilk yükleme yolu anahtarın sarmalayıcısını
taşır: sıkıştırılmış tavanı 110'dan 111 KiB'a çıktı; ölçülen boyut
sıkıştırılmış 110,83 KiB'dır (ham 357,51 / 361 KiB; ham tavan değişmedi).

Bölümlere göre testler:

- Denetim ve bir reddin yazdıkları: `TestSigninProofIsCheckedWhenPresent`,
  `TestSigninProofLogoutExemptionIsNotUse`,
  `TestSigninProofAnonymousStillAuthRequired`,
  `TestSigninProofLeavesAPITokensAndRemoteDNSAlone`,
  `TestSigninProofRuleForBothSlices`.
- Güncellemeden önceki girişler ve ayar: `TestSigninProofTransition`,
  `TestSigninProofSinceIsWrittenOnceAndAFailureCarriesNothing`.
- Anahtarın verildiği yerler: `TestSigninProofHasThePagesForm`,
  `TestSigninProofIsIssuedAtEverySite`,
  `TestSigninProofLogInAsAndReturnNeedTheSessionsProof`,
  `TestSigninProofNeverOnCarryOverOrMe`,
  `TestSigninProofSourceHasOneIssuer`.
- Eskisi gibi kalanlar: `TestSigninProofInTheStartupRecoveryView`,
  `TestSigninProofDBToolProxyStripsPanelHeadersBothWays`.
- Sayfa: web `session-proof` (sarmalayıcı, Go testinden okunan anahtar
  biçimi, anahtarsız yanıtlanan bir giriş, İngilizce ve Türkçe nedenler ve
  bildirimler, çevrimdışı sayfanın kimlik bilgisi göndermeyen denetimi).
