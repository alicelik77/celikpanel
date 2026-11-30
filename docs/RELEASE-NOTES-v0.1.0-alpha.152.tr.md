# v0.1.0-alpha.152

[English](RELEASE-NOTES-v0.1.0-alpha.152.md)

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
  sayfa bu sürümü yükleyince, aynısı istenir.
- **Başka bir bağlantı noktası ya da silinmiş site verileri.** Giriş
  anahtarı panelin tam adresi ve bağlantı noktası için saklanır. Bu sürümde
  yapılmış bir girişte, paneli aynı ana makine adının başka bir bağlantı
  noktasında açmak (örneğin yeni bir
  panel portu denenirken) ya da tarayıcının panel için sakladığı site
  verilerini silmek bir kez giriş ister; giriş sayfası şunu söyler: "Bu
  tarayıcıda bu sayfanın giriş anahtarı artık yok: site verileri silinmiş ya
  da panel başka bir adreste veya bağlantı noktasında açılmış. Yeniden giriş
  yapın; sunucuda hiçbir şey değişmedi."
- **Sayfanın hiçbir şey saklamasına izin vermeyen bir tarayıcı** (bazı
  sıkılaştırılmış ya da gizli kipler) her yeniden yüklemede ve her yeni
  sekmede yeniden giriş yapar. Giriş sayfası bunu bir kez söyler: "Bu
  tarayıcı panelin giriş anahtarını saklamasına izin vermiyor; bu yüzden bu
  sekme kapanınca, sayfa yeniden yüklenince ve her yeni sekmede yeniden
  giriş yapmanız gerekir."
- **Panelin önünde, panelin yanıtlarından bilinmeyen başlıkları çıkaran bir
  vekil sunucu ya da güvenlik programı:** giriş eskisi gibi çalışır ve giriş
  sayfası bir kez, tarayıcı ile panel arasındaki bir şeyin panelin giriş
  anahtarını çıkardığını söyler. Böyle bir tarayıcı yalnız bu sürümden önceki
  kadar korunur. Yönetici `X-CelikPanel-Session-Proof` yanıt başlığının
  geçmesine izin vermelidir.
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
  söyler.
- **Panel ilk açılışının anını kaydedemezse** (kendi veritabanı yazmayı
  reddederse) güncellemeden önceki girişler taşınmaz: herkes bir kez giriş
  yapar. Panelin günlüğü bunu söyler.
- alpha.151'in açık listesi, bu sürümün kapatmadığı yerde açık kalır
  ([alpha.151 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.151.tr.md)).

## Laboratuvarda denenenler

**AÇIK** (laboratuvardan sonra doldurulacak).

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
