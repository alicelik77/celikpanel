# v0.1.0-alpha.158

[English](RELEASE-NOTES-v0.1.0-alpha.158.md)

> **Yayımlandı**, 5 Aralık 2026 (UTC): sürüm commit'i `6136ab5ec`, GitHub ön sürümü 12:57:22Z, indirme portalı yaklaşık 13:02Z (dış denetim 27/27).

**Bir güvenlik sürümü: bir sitenin hesabı ile bir PostgreSQL kullanıcısı
artık aynı adı taşıyamaz; CelikPanel artık bir PostgreSQL veritabanını
başka bir kümeye kopyalamıyor.** PostgreSQL, Debian ve Ubuntu'nun kurduğu
biçimiyle, bir sistem hesabının yerel soket üzerinden aynı adlı veritabanı
kullanıcısı olarak parolasız girmesine izin verir. Bir site, alan adından
türeyen bir sistem hesabıyla çalışır; bu yüzden bir müşteri, hesabı başka
bir müşterinin veritabanı kullanıcısı ya da CelikPanel'in kendi PostgreSQL
hesabı olan bir alan adı seçebiliyor ve sitenin kodu o veritabanlarını
kullanabiliyordu. Bu sürüm bu adları hiçbir şey oluşturulmadan reddeder ve
zaten var olan eşleşmeleri Şu anki sorunlar altında listeler. Bir PostgreSQL
veritabanının aynı sunucudaki başka bir kümeye kopyası, veritabanını
PostgreSQL yöneticisinin yetkileriyle okuyup yüklüyordu; CelikPanel artık bu
kopyayı yapmaz, daha önce yapılmış bir taşıma yine tamamlanabilir ya da
geri alınabilir. Başka bir şey eklenmez. Panelin veritabanı düzeni
değişmez. **Kurulu panelleri yalnız sahibi, panelin kendi güncelleme
ekranından günceller.**

## alpha.157'den güncelleme

1. Her zamanki gibi panelin kendi güncelleme ekranından güncelleyin.
2. **Panelin veritabanı düzeni değişmez** (şema 81'de kalır). Yeni panel
   açılmadan başarısız olan bir güncelleme kendiliğinden alpha.157'ye
   döner. Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.157'ye
   dönmek" bölümüne bakın.
3. **Güncellemeden önce bir şey yapmak gerekmez.** Kimsenin oturumu
   kapanmaz. Güncelleme hiçbir siteyi, web sunucusunu, PHP hizmetini ya da
   veritabanını yeniden başlatmaz ya da değiştirmez ("Güncellemeden sonra
   ne beklenir" bölümüne bakın).

## Bu sürüm ne getirir

### Bir sitenin hesabı ile bir PostgreSQL kullanıcısı aynı adı taşımaz

Bir sitenin sistem hesabı, `.` ve `-` işaretleri `_` olarak yazılmış ve 32
karakterde kesilmiş alan adıdır. CelikPanel'in oluşturduğu bir PostgreSQL
kullanıcısı bir alan adı ve bir veritabanından, bir veritabanı ve bir
addan ya da bir abonelik numarası ve bir addan adlandırılır. Bu yüzden
`shop-com-main.user` gibi bir alan adı, başka bir müşterinin `shop.com`
alan adındaki `main` veritabanının kullanıcısı olarak; `celikpanel.admin`
ise veritabanı kullanıcıları oluşturup değiştirebilen, CelikPanel'in kendi
PostgreSQL hesabı `celikpanel_admin` olarak çalışıyordu.

- **Hesabı bir PostgreSQL kullanıcısının adı olan yeni bir site
  reddedilir.** Bu; yöneticinin, bir bayinin ya da bir müşterinin eklediği
  alan adını (yalnız DNS için olanı da) ve içe aktarmayı kapsar. Burada
  PostgreSQL kullanıcısı, CelikPanel'in bu sunucuda kaydını tuttuğu bir
  kullanıcı ya da bu sunucudaki herhangi bir PostgreSQL kümesinin bir
  rolüdür; elle oluşturulan roller de dahildir. Panel adı denetler, panelin
  sunucudaki yardımcısı da bir şey oluşturmadan önce yeniden denetler.
  - Bir müşteri ya da bayi, kullanılan başka her ad için okuduğu ve başka
    hiçbir hesabı anmayan aynı yanıtı okur: "{name} buraya eklenemez: bu
    ad, üstündeki ya da altındaki bir ad bu sunucuda zaten kullanılıyor ya
    da sunucuya ayrılmış. Hiçbir şey değiştirilmedi. …"
  - Yönetici nedeni ve tek eylemi okur: "{name} sitesi {account} sistem
    hesabıyla çalışırdı ve {where} içinde bu adda[, {owner} alan adına
    ait] bir PostgreSQL kullanıcısı var. PostgreSQL bir sistem hesabının
    yerel soket üzerinden aynı adlı veritabanı kullanıcısı olarak parolasız
    girmesine izin verir; site o kullanıcının veritabanlarını
    kullanabilirdi. Hiçbir şey değiştirilmedi. Site için başka bir ad
    seçin." Hiçbir yanıt kimseye bir veritabanı kullanıcısını kaldırmasını
    söylemez.
- **PostgreSQL kuruluyken kullanıcıları okunamazsa** yeni bir site bu
  nedenle reddedilir. Bir müşteri şunu okur: "{name} şu an eklenemiyor:
  CelikPanel bu adı sunucunun veritabanı kullanıcılarıyla karşılaştıramadı.
  Hiçbir şey değiştirilmedi. Birkaç dakika sonra yeniden deneyin; sürerse
  sunucunun yöneticisine başvurun." Yönetici hangi PostgreSQL'in neden
  okunamadığını ve ne yapacağını okur: o PostgreSQL'i başlatmak
  (Bileşenler) ya da artık kullanılmayan bir kümeyi PostgreSQL kümeleri
  altında Arşivle ve kaldır ile kaldırmak, sonra siteyi yeniden eklemek.
- **`celikpanel_admin` adı, PostgreSQL kurulu olsun olmasın, CelikPanel'in
  kendi PostgreSQL hesabına ayrılmıştır:** o hesap PostgreSQL kurulunca
  oluşturulur ve bu, siteden sonra olabilir. Bir müşteri ya da bayi
  yukarıdaki olağan yanıtı okur; yönetici şunu okur: "{name} sitesi
  celikpanel_admin sistem hesabıyla çalışırdı; bu ad CelikPanel’in kendi
  PostgreSQL hesabına ayrılmıştır: PostgreSQL sitenin yerel soket
  üzerinden o hesap olarak parolasız girmesine izin verirdi. Hiçbir şey
  değiştirilmedi. Site için başka bir ad seçin."
- **`celikpanel_admin` adlı bir sistem hesabı varken** CelikPanel kendi
  PostgreSQL hesabını oluşturmaz ve ona yeni bir parola vermez. Barındırılan
  veritabanları ve siteler çalışmayı sürdürür; yalnız panelin o PostgreSQL'i
  yönetmesi bekler. Yönetici nedeni PostgreSQL hesap kartında ve "CelikPanel’in
  hesabını aç"a bastığında okur: bir site varsa "{domain} sitesinin
  yedeğini alın, siteyi kaldırın ve başka bir adla yeniden ekleyin. Sonra
  “CelikPanel’in hesabını aç”a basın."; site yoksa sunucunun sahibi o
  sistem hesabını kaldırır ya da ona başka bir ad verir.
- **Bir sistem hesabı adını taşıyan yeni bir PostgreSQL kullanıcısı
  reddedilir:** bir veritabanıyla oluşturulan kullanıcı, eklenen bir
  kullanıcı, hesap düzeyinde bir kullanıcı ve veritabanı araçlarının
  Kopyala işlemiyle yapılan bir kopyanın kullanıcısı; ad bir sitenin hesabı
  ya da sunucunun başka bir hesabıysa. Bir müşteri şunu
  okur: "{name} adı bu sunucuda bir veritabanı kullanıcısına verilemez.
  Başka bir ad seçin; hiçbir şey değiştirilmedi." Yönetici bunun bir sistem
  hesabının adı olduğunu ve nedenini okur.
- **Şu anda oluşturulan bir ad.** Aynı adı taşıyan bir site ile bir
  veritabanı kullanıcısı hiçbir zaman aynı anda oluşturulmaz: ikinci gelen
  "biraz sonra yeniden deneyin" yanıtını alır, asla "kullanılıyor" değil.
- **Şu anki sorunlar zaten var olan eşleşmeleri listeler;** yalnız yönetici
  görür. Hesabı giriş yapabilen bir PostgreSQL kullanıcısı olan her site
  için bir satır vardır; o adın her kaydı sitenin kendi aboneliğine aitse
  satır yoktur:
  - **başka bir müşterinin kullanıcısı** — "{domain} sitesi başka bir
    müşterinin PostgreSQL kullanıcısı olarak girebilir"; kritiktir, bir
    uyarı açar (uyarı e-postası açıksa gönderilir); ikisinden hangisinin
    kalkacağına yönetici karar verir ve satır siteyi ya da veritabanı
    kullanıcısını nasıl taşıyacağını söyler (Veritabanlarını aç);
  - **CelikPanel'in kendi PostgreSQL hesabı** — "{domain} sitesi
    CelikPanel’in kendi PostgreSQL hesabı olarak girebilir"; kritiktir, bir
    uyarı açar; kalkması gereken sitedir (Alan adlarını aç);
  - **bu sunucunun kendi PostgreSQL'inde CelikPanel'in kaydında olmayan bir
    kullanıcı** — "{domain} sitesi CelikPanel’in kaydında olmayan bir
    PostgreSQL kullanıcısı olarak girebilir"; bir uyarı satırıdır, kendi
    başına hiçbir zaman uyarı ya da e-posta olmaz; satır, bir şey
    kaldırmadan önce o kullanıcının nereden geldiğinin öğrenilmesini
    söyler (Alan adlarını aç).

  Her satır, iki taraftan biri kalktıktan sonraki ilk saatlik denetimde
  gider.

### CelikPanel artık bir PostgreSQL veritabanını başka bir kümeye kopyalamıyor

PostgreSQL sayfası bir veritabanını aynı sunucudaki başka bir PostgreSQL
kümesine kopyalamayı, ardından CelikPanel'in kaydını kopyaya geçirmeyi
öneriyordu. Kopya, veritabanını PostgreSQL yöneticisinin yetkileriyle okuyup
yüklüyordu. CelikPanel artık bu kopyayı yapmaz.

- **PostgreSQL sayfası artık kopyayı önermez.** Önerildiği yerde (iki
  çalışan küme, birinde veritabanları varken) artık tek bir satır nedenini
  ve kimin ne yapacağını söyler: "CelikPanel bir PostgreSQL veritabanını
  başka bir kümeye kopyalamaz: kopya, veritabanını PostgreSQL yöneticisinin
  yetkileriyle okuyup yüklerdi. Sunucunun yöneticisi bir veritabanını
  sunucuda taşıyabilir: diğer kümede kullanıcısını ve veritabanını
  oluşturur, dökümünü oraya postgres olarak değil, o kullanıcı olarak oturum
  açıp yükler. CelikPanel veritabanını bulunduğu kümede yönetmeye devam
  eder; elle oluşturulan sunucuda yönetilir."
- **API üzerinden gelen bir istek reddedilir ve hiçbir şey değiştirilmez.**
  Oturum açmış bir kişi de bir API anahtarı da aynı sözleri "Hiçbir şey
  değiştirilmedi." ile birlikte okur (`PG_COPY_CLOSED`). Hiçbir
  veritabanından bir şey okunmaz, hiçbir veritabanına bir şey yazılmaz;
  denetim kaydı reddedilen isteği veritabanı ve iki kümenin portlarıyla
  tutar.
- **Daha önce yapılmış bir taşıma yine tamamlanabilir ya da geri
  alınabilir.** Kartını ve işlemlerini korur: Kopyaya geçir, Geri geçir,
  geçişten sonra Kaynağı kaldır ve değişmeyen Kopyayı kaldır.
- **Geçişten ya da kaynak kaldırılmadan önce ne karşılaştırılır.**
  CelikPanel her tablonun satırlarını saymak yerine kaynağın yazma
  istatistiklerini (tablolarına eklenen, güncellenen ve silinen satırlar ve
  istatistiklerinin en son ne zaman sıfırlandığı) ve tablo listesini kopya
  yapılırken saklananla karşılaştırır; böylece hiçbir tablonun satırları
  okunmaz. Kopyadan sonra yazılmış bir kaynak, giden ya da eklenen bir
  tablo ve kopyadan beri sıfırlanmış istatistikler eskisi gibi reddedilir.
  Kaydı kaynakta hiç yazma saymamış bir kopya hiçbir şey kanıtlamaz
  (PostgreSQL temiz olmayan bir duruştan sonra istatistiklerini atar) ve
  hiçbir şey okunmadan reddedilir.
  - Reddedilen bir geçiş, kopyanın kaldırılmasını söyler (CelikPanel'in
    kaydı kopyayı gösteriyorsa önce geri geçirilir); ardından sunucunun
    yöneticisi veritabanını yukarıdaki satırın söylediği gibi sunucuda
    taşıyabilir.
  - Reddedilen bir kaynak kaldırma şunu söyler: "Kopya zaten kullanımda
    olabilir (geçişten sonra CelikPanel’in kaydı onu kullanır) ve o andan
    beri yazılanları içerebilir; bu yüzden ikisi de kaldırılmaz. Sunucunun
    yöneticisi kaynağı sunucuda kopyayla karşılaştırır ve yalnız kaynakta
    olanları kopyaya aktarır; kaynakta gereken bir şey kalmayınca veritabanı
    orada kaldırılır — kümesi, Kaynağı kaldır bunu kaydedene kadar
    çalışmaya devam eder — ardından Kaynağı kaldır bunu kaydeder."
    CelikPanel bir kaynağı ancak sunucudaki yardımcısı kaynağın gittiğini
    ve kopyanın durduğunu denetledikten sonra kaldırılmış olarak kaydeder.
- **PostgreSQL'i ya da kümelerinden birini, içinde veritabanları varken
  kaldırmak** eskisi gibi reddedilir; ret artık kopyayı göstermez ve
  ekranların sunduğunu adlandırır: "Önce her birini alan adının
  Veritabanları bölümündeki kartında Dışa aktar ile indirin, sonra orada
  silin." Bir küme için sunucunun yöneticisi bunun yerine bir veritabanını
  yukarıdaki satırın söylediği gibi sunucuda taşıyabilir.

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

- **Güncellemeden önce bir şey yapmak gerekmez.**
- **Hangi sürümlerden.** alpha.157'deki bir sunucu her zamanki gibi
  güncellenir. Daha eski bir sürümdeki sunucu da doğrudan güncellenir;
  böyle bir güncellemenin oturumlara ne yaptığı
  [alpha.154 sürüm notlarının](RELEASE-NOTES-v0.1.0-alpha.154.tr.md)
  "Güncellemeden önce" bölümünde anlatılır.
- **Güncellemeden önce var olan bir eşleşme yeniden adlandırılmaz,
  kaldırılmaz ya da kapatılmaz.** Site çalışmayı, veritabanı kullanıcısı
  işlemeyi sürdürür; Şu anki sorunlar eşleşmeyi, kimin ne yapacağıyla
  birlikte gösterir. Bunu sunucunun yöneticisi yapar: başka bir müşterinin
  kullanıcısıysa ikisinden hangisinin kalkacağına karar verir, genellikle
  sonra oluşturulanı; siteyi taşımak için sitenin yedeğini alır, siteyi
  kaldırır ve başka bir adla yeniden ekler; veritabanı kullanıcısını
  taşımak için o veritabanına başka bir kullanıcı ekler, uygulamayı ona
  geçirir, sonra eski kullanıcıyı kaldırır. Bir uygulamanın hâlâ girdiği
  bir kullanıcı asla önce kaldırılmaz.
- **Elle oluşturduğunuz PostgreSQL kullanıcıları.** Sunucudaki her kümenin
  her rolü, elle oluşturulmuş olsun olmasın, yeni bir sitenin hesabıyla
  karşılaştırılır ve o adda yeni bir site reddedilir. Zaten böyle bir rol
  olarak çalışan bir site yalnız listelenir (yukarıdaki uyarı satırı);
  bilerek oluşturulmuş bir rol kalabilir. Giriş yapamayan bir rol
  listelenmez; yine de kendi adında yeni bir siteyi reddettirir.
- **Güncellemeden önce yapılmış, bir PostgreSQL veritabanının başka bir
  kümeye taşınması** işlemleriyle birlikte listede kalır; önceden bir şey
  yapmak gerekmez. Kaynağını kaldırmadan önce kaynağa artık hiçbir şeyin
  yazmadığından emin olun ("Bu sürüm neye karşı korumaz" bölümüne bakın).

## Güncellemeden sonra ne beklenir

- **Kimsenin oturumu kapanmaz; bir müşterinin hiçbir şeyi yeniden
  başlatılmaz, yeniden yüklenmez ya da değiştirilmez.** Güncelleme, her
  güncellemede olduğu gibi paneli ve sunucudaki yardımcısını yeniden
  başlatır. Bu sürüm web sunucusunun, PHP'nin, sitelerin korumasının ya da
  PostgreSQL'in hiçbir dosyasını yazmaz; hiçbir hesabı ve hiçbir
  veritabanı kullanıcısını değiştirmez.
- **Barındırılan bir sitenin ziyaretçisinin fark ettiği: hiçbir şey.**
- **Ne okunur ve kim olarak.** Panelin açılışında ve sonra her saat
  (okunamayan bir okumadan beş dakika sonra) panel sitelerin ve veritabanı
  kullanıcılarının kendi kayıtlarını okur; yardımcısı da her PostgreSQL
  kümesinin kullanıcı adlarını okur: çalışan bir kümeye, yalnız okuyan tek
  ve sabit bir sorgu kümenin kendi hesabıyla sorulur; çalışmayan bir küme,
  başlatılmadan, rol dosyasından (veri klasöründeki `global/1260`)
  okunur. Hiçbir şey yazılmaz.
- **İlk satır ne zaman görünebilir.** Açılıştan sonraki ilk okuma bitene
  kadar Şu anki sorunlar, "Şu an bakılamayanlar" arasında "PostgreSQL
  kullanıcıları ve site hesapları (okunuyor)" der; bir eşleşme o andan
  sonra listelenir. Kritik bir satır, İzleme altında ayarlanan uyarı
  süresinden sonra uyarı olur.
- **PostgreSQL'i olmayan bir sunucu** yalnız ayrılmış adla karşılaşır:
  hesabı `celikpanel_admin` olacak bir site reddedilir. Hiçbir şey
  listelenmez ve bu nedenle başka hiçbir ad reddedilmez.
- **PostgreSQL'i olan bir sunucuda site eklemek biraz uzayabilir:** önce
  kullanıcı adları okunur. Yanıt vermeyen bir kümeye sınırlı bir süre
  tanınır, ardından site "yeniden deneyin" yanıtıyla reddedilir.
- **PostgreSQL sayfası artık başka bir kümeye kopyayı önermez;** daha önce
  yapılmış bir taşıma listede kalır: kopyaya geçebilir, geri dönebilir,
  kaynağı ya da kopyayı eskisi gibi kaldırabilirsiniz. Bir geçişten ya da
  kaynağın kaldırılmasından önce CelikPanel kaynağın yazma istatistiklerini
  ve tablo listesini okur; tablolarının satırlarını artık saymaz.

## Bu sürüm neye karşı korumaz

- **Yeni bir veritabanı kullanıcısının adıyla yalnız `/etc/passwd`
  içindeki hesaplar karşılaştırılır.** PostgreSQL'in peer girişi sistemin
  bütün hesap aramasına sorar: bir dizin hizmetinden (LDAP, sssd) gelen
  hesaplar ya da systemd'nin kendi dinamik kullanıcıları karşılaştırılmaz.
- **Temiz kapanmadan duran bir kümede oluşturulan bir kullanıcı** kümenin
  rol dosyasında henüz bulunmayabilir; küme yeniden çalışana kadar
  gözden kaçar.
- **PostgreSQL'in kendi erişim dosyaları okunmaz ya da değiştirilmez:**
  `pg_ident.conf` içindeki kullanıcı adı eşlemeleri izlenmez,
  `pg_hba.conf` sunucunun sahibinin tuttuğu gibi kalır. Var olan hiçbir
  hesap ya da veritabanı kullanıcısı yeniden adlandırılmaz ya da
  kaldırılmaz.
- **Bir müşteri, tahmin ettiği bir adın kullanıldığını** (başka bir ad
  kabul edilirken bu ad reddedilir; hesap adlarında da zaten böyleydi) ve
  bir adın şu anda oluşturulduğunu ("biraz sonra yeniden deneyin")
  anlayabilir; hiçbir yanıt kimin olduğunu söylemez.
- **Bir geçişten ya da bir taşımanın kaynağının kaldırılmasından önce,
  yazma istatistiklerinin saymadığı bir değişiklik görülmez:** `TRUNCATE`
  ile boşaltılan bir tablo, PostgreSQL'in iki yazma arasında temiz olmayan
  bir duruşu, büyük nesneler, yerinde yeniden yazılan bir tablo, yalnız
  yapı değişiklikleri ve dizi değerleri. Kaynağı kaldırmadan önce ona artık
  hiçbir şeyin yazmadığından emin olun.
- **alpha.157 notlarının "Bu sürüm neye karşı korumaz" bölümündeki
  maddeler olduğu gibi kalır:** alpha.157'den önce var olan PHP siteleri
  PHP'lerini sürümün ortak hizmetinde tutar; yeni bir PHP sitesinin
  PHP'sinin bu sunucuda ve dışarıda hâlâ ulaşabildikleri; bir sitenin
  hesabına elle eklenen bir grup; bir sitenin programlarının kendi kurucu
  adımını yanlış etiketlemesi; Node.js ve Python uygulamalarının
  hizmetlerin ayarlarını sistem veri yolundan okuması; posta maddeleri
  (dış sağlayıcılar, bu sunucunun adresinden oturumsuz posta kabul eden
  sunucular, bir kapsayıcının yayımladığı portlar, sunucunun arayüzlerinde
  olmayan bir genel adres, yönlendirmeler); ve onun listelediği daha eski
  notların maddeleri
  ([alpha.157 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.157.tr.md)).

## alpha.157'ye dönmek

- **Başarısız olan bir güncelleme kendiliğinden alpha.157'ye döner.** O
  zaman bu sürümden geride hiçbir şey kalmaz.
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel bir dönüş yolu
  sunmaz; sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi
  reddeder.
- **alpha.157'yi elle geri getirmeyin.** Getirilirse:
  - retler ve Şu anki sorunlar satırı durur; hesabı `celikpanel_admin`
    olan bir site yeniden kabul edilir ve böyle bir sistem hesabı varken
    CelikPanel'in PostgreSQL hesabı yeniden oluşturulur;
  - bu türden açık bir uyarı on dakika sonra bitti olarak işaretlenir,
    henüz bekleyen bir uyarı ilk dakikada silinir; alpha.157 ikisini de
    İzleme'de göstermez ve görülmemiş saymaz; biten satırlar uyarılar
    tablosunda 30 günlük temizliğe kadar kalır;
  - böyle bir uyarının henüz gönderilmemiş e-postası genel sözlerle gider:
    "Bir izleme sorunu sürüyor. Ayrıntı için İzleme'yi açın."
  - PostgreSQL sayfası ve API başka bir kümeye kopyayı yeniden sunar ve
    kopya veritabanını yeniden PostgreSQL yöneticisinin yetkileriyle okuyup
    yükler; bir geçişten ve bir taşımanın kaynağı kaldırılmadan önceki
    denetimler her tablonun satırlarını yeniden sayar;
  - başka hiçbir şey değişmez.
- **CelikPanel kaldırılırsa** PostgreSQL, kullanıcıları ve siteler olduğu
  gibi kalır.

## Bilinen sınırlar

- **Var olan bir eşleşme, yönetici taraflardan birini taşıyana kadar
  kalır.** Bir sitenin hesabı `celikpanel_admin` iken CelikPanel'in
  PostgreSQL hesabı oluşturulmaz ve parolası panelden değiştirilemez.
- **Bir veritabanını başka bir PostgreSQL kümesine taşımak sunucuda,
  sunucunun yöneticisi tarafından** PostgreSQL sayfasının söylediği yolla
  yapılır: diğer kümede veritabanının kullanıcısını ve veritabanını
  oluşturmak, dökümünü oraya postgres olarak değil, o kullanıcı olarak
  oturum açıp yüklemek. CelikPanel veritabanını bulunduğu kümede yönetmeye
  devam eder; elle oluşturulan sunucuda yönetilir.
- **Çalışan bir PostgreSQL kümesinde sistemin kendi veritabanlarından
  başka veritabanı yokken** PostgreSQL sayfası "CelikPanel PostgreSQL
  kümelerini okuyamadı; bu yüzden hiçbiri gösterilmiyor. Hiçbir şey
  değiştirilmedi. Tekrar deneyin." der ve hiçbir kümeyi listelemez; o
  kümede bir veritabanı olunca liste geri gelir. Bu, bu sürümden eskidir;
  laboratuvar buna elle oluşturulmuş ikinci bir kümede rastladı.
- **Çalışmayan ve rol tablosu yeniden yazılmış bir küme**
  (`VACUUM FULL pg_authid`) okunamamış sayılır: o küme çalışana kadar yeni
  bir site "yeniden deneyin" yanıtıyla reddedilir. 12'den eski bir
  PostgreSQL sürümünün çalışmayan bir kümesi için de aynısı geçerlidir.
- **Hesap düzeyinde bir kullanıcı oluşturulurken takılan yerel bir
  PostgreSQL** o adı tutar: o hesap adında yeni bir site, takılma sürdükçe
  "biraz sonra yeniden deneyin" okur.
- **Sunucunun kendi adresi ya da adıyla elle kaydedilmiş yerel bir
  PostgreSQL,** panelin hesap düzeyindeki kullanıcı denetiminde uzak bir
  PostgreSQL gibi ele alınır. Yardımcı orada bir kullanıcıyla aynı adı
  taşıyan yeni bir siteyi yine reddeder; Şu anki sorunlar böyle var olan
  bir eşleşmeyi CelikPanel'in kaydında olmayan bir kullanıcı olarak
  listeler.
- **Panel, bir site hâlâ oluşturulurken yardımcısını beklemeyi
  bıraktığında** o adı artık tutmaz; yardımcının kendi denetimi kendi
  tarafında sürer.
- **Şu anki sorunlar satırları** son saatlik okumadan gelir.
- **alpha.157'nin bilinen sınırları, bu sürümün dokunmadığı yerde olduğu
  gibi kalır:** alpha.157'den önce var olan PHP siteleri kendi hizmetlerine
  taşınmaz; sitenin kartı sitenin PHP hizmetini listelemez; yarıda kalan
  bir sürüm değişikliği; on dakikada on başlatma; başka bir PHP sürümünün
  kendi klasöründeki bir bağlantı; acil durum bittiğinde durmuş kalan bir
  sitenin kendi PHP hizmeti; sunucunun başlatmayı reddettiği bir sürüm
  değişikliği ya da Uygula; bir kurucu adımının süreç sınırı; bir WordPress
  aracı çalışırken bir alan adını silmek; yeni bir PHP sitesinden 25
  numaralı port ve PHP'nin `mail()` işlevi; `LOAD DATA LOCAL INFILE`
  satırı olan bir MariaDB dökümü; daha yeni bir sürümün yarım bıraktığı
  bir site PHP taşıması; elle etkinleştirilen bir hizmetten sonra acil
  durumu bitirmek; elle durdurulmuş ama etkin bırakılmış bir hizmet; yeni
  bir PHP sitesinin kendi dosyaları için "CelikPanel'inkini al"; panelin
  yardımcısı yeniden başlayınca yarıda kalan bir uygulama kurulumu;
  sunucuda hâlâ duran sitelerden eski bir yedekten geri yüklenen panel
  veritabanı; ve orada anlatıldığı gibi veritabanı araçları ve araç
  pencereleri ([alpha.157 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.157.tr.md)).

## Laboratuvarda denenenler

Laboratuvar denetimi bitti: iki deneme sunucusunda, PostgreSQL 17'li bir
Debian 13 ve PostgreSQL 16'lı bir Ubuntu 24.04 sunucusunda (PostgreSQL
oraya güncellemeden önce panelden kuruldu), 5 Aralık 2026'da yaklaşık 07:45
ile 10:50 UTC arasında tek tur. İki sunucu da alpha.157'den bu sürümün bir
derlemesine panelin kendi güncelleme sayfasından güncellendi; her birinde
bir yönetici, bir bayi ve bir müşteri giriş yapmıştı. Aşağıdaki sayılar
ölçülenlerdir.

- **Güncelleme** paneli düğmeye basıldıktan 79 ve 84 saniye sonra geri
  getirdi ve her sayfa bittiğini kendiliğinden, giriş formu göstermeden
  söyledi. Kimsenin girişi kapanmadı. nginx, PHP-FPM, MariaDB, PostgreSQL
  ve sitelerin kendi hizmetleri ana süreçlerini korudu (nginx bir kez
  kesintisiz yeniden yükledi). Dışarıdan bir okuyucu her sunucunun
  barındırılan bir sitesini yaklaşık saniyede bir sordu ve güncelleme
  boyunca her yanıtı aldı. Ardından her sunucuda bir müşteri PostgreSQL
  veritabanı olan yeni bir site oluşturdu; ikisi de çalıştı.
- **Adlar.** Güncellemeden önce, alpha.157'de, hesabı başka bir müşterinin
  veritabanı kullanıcısının adını taşıyan bir site ile hesabı
  `celikpanel_admin` olan bir site, iki sunucuda da PostgreSQL'e o adlarla
  parolasız girdi. Güncellemeden sonra böyle bir ad yeni bir site için iki
  sunucuda da reddedildi: müşteri kullanılan bir ad için verilen olağan
  yanıtı, yönetici nedeni ve tek eylemi okudu, İngilizce ve Türkçe; geride
  hesap, ana klasör ya da hizmet kalmadı. Bir sistem hesabının adını
  taşıyan yeni bir veritabanı kullanıcısı reddedildi ve kümenin
  kullanıcıları değişmedi. Debian sunucusunda bir sitenin dosya girişi
  PostgreSQL'e kendi adıyla giremedi.
- **Şu anki sorunlar.** Güncellemeden önce oluşturulan eşleşmeler panelin
  başlamasından bir saniye sonra, sonra her saat okundu: her sunucuda iki
  kritik satır ve bir uyarı satırı, yalnız yöneticiye gösterildi (bayi ve
  müşteriye liste verilmedi, satır da görmediler). Kritik bir satır ilk
  görüldükten on dakika sonra bir uyarı açıldı; uyarı satırı uyarı açmadı.
  Bir eşleşmenin bir tarafı kaldırıldıktan sonra satırı sonraki saatlik
  okumada gitti ve uyarısı on dakika sonra bitti olarak işaretlendi.
- **Çalışmayan bir küme.** Temiz durdurulmuş bir kümeyle ret, kullanıcıyı
  ve durmuş kümeyi yine adıyla söyledi; PostgreSQL 16 ve 17'de. Kümenin rol
  dosyası okunamadığında site "yeniden deneyin" ile reddedildi. Hemen
  ardından zorla sonlandırılan bir kümede elle oluşturulmuş bir kullanıcı,
  küme kapalıyken görülmedi; küme yeniden çalışınca sonraki saatlik okumada
  listelendi ("Bu sürüm neye karşı korumaz" bölümüne bakın). İkinci bir
  küme yanıt vermezken ret yaklaşık 11 saniye sonra geldi.
- **Ayrılan ad.** PostgreSQL'siz bir sunucuda hesabı `celikpanel_admin`
  olacak bir site reddedildi. Böyle bir sitenin güncellemeden önce var
  olduğu ve PostgreSQL'in sonradan panelden kurulduğu yerde o adla bir
  PostgreSQL hesabı oluşturulmadı; hesap kartı ve "CelikPanel’in hesabını
  aç"a basılması nedenini söyledi ve siteyi adıyla gösterdi.
- **Başka bir kümeye kopya.** Her sunucuda elle oluşturulmuş ikinci bir
  kümeyle PostgreSQL sayfası kopyayı önermedi ve yerinde tek satırı
  gösterdi (bir sunucuda İngilizce, diğerinde Türkçe okundu). Giriş yapmış
  bir kişinin isteği `PG_COPY_CLOSED` ile reddedildi ve denetim kaydında
  tutuldu; PostgreSQL her ifadeyi günlüğe yazarken kaynak veritabanına
  karşı hiçbir ifade çalışmadı ve diğer kümede hiçbir şey oluşturulmadı.
  Satırın sunucunun yöneticisine söylediği iş bir kez yazıldığı gibi
  yapıldı ve çalıştı. Tek kümeyle sayfa böyle bir satır göstermez. Bir
  müşteri için veritabanı araçlarının Dışa aktar, Kopyala ve içe aktarma
  işlemleri ile bir veritabanı yedeğinin geri yüklenmesi iki sunucuda da
  çalıştı.
- **Geri dönmek.** Bu sürümün kusurlu bir derlemesi kendiliğinden
  alpha.157'ye döndü: panel düğmeye basıldıktan 98 saniye sonra yeniden
  alpha.157 ile çalıştı ve güncelleme sayfası sürümün denendiğini ve geri
  alındığını söyledi. alpha.157'nin elle geri getirildiği yerde satır ve
  retler durdu; açık uyarılar on dakika sonra bitti olarak işaretlendi,
  uyarılar tablosunda kaldı ve İzleme'de gösterilmedi; yeniden güncellemek
  satırları geri getirdi.
- **Laboratuvarda denenmeyenler:** daha önce yapılmış bir taşımada kopyaya
  geçmek ve kaynağı ya da kopyayı kaldırmak (deneme sunucularına
  tamamlanacak bir taşıma verilemedi; "Kanıt" altındaki testler bunu
  kapsar); bir API anahtarıyla istenen kopyanın reddi (deneme sunucularında
  API anahtarları kapalıydı); hesap düzeyinde bir kullanıcı oluşturulurken
  yanıt vermeyen yerel bir PostgreSQL; ve panelin oluşturulmasını beklemeyi
  bıraktığı bir site.

## Kanıt

Şema değişikliği yok: `internal/db/migrations/` altında hiçbir dosya
değişmez; düzen 81'de kalır. Yeni bir ayar satırı yok; saatlik okumanın
sonucu panelin belleğinde tutulur. Kritik bir satır uyarı süresini
aştığında var olan uyarılar tablosuna yeni `postgresql_role_account`
türünde satırlar yazılır. Sayfanın ilk yükleme yolu: 361 KiB tavanının
357,82 KiB'ı, sıkıştırılmış olarak 112 KiB tavanının 111,05 KiB'ı. Her
birinin kendi bütçesi olan yeni ekran parçaları, hiçbiri yükseltilmedi:
retler (İngilizce 3,36 KiB, Türkçe 3,58 KiB, 4,5 KiB'tan), Şu anki
sorunlar satırları (3,20 ve 2,85 KiB, 4,5 KiB'tan) ve PostgreSQL hesap
kartının sözleri (1,29 ve 1,19 KiB, 2 KiB'tan). Kapatılan kopya da hiçbir
tablo, sütun ya da ayar eklemez; iki ret kodu ekler (panelden
`PG_COPY_CLOSED`, sunucudaki yardımcısından `COPY_CLOSED`); sözleri,
tavanı yükseltilmeyen PostgreSQL kümeleri ekranının parçasındadır.

Bölümlere göre testler:

- Ürünün kendi adlarından kurulan eşleşmeler: `cmd/panel/pg_peer_collision_test.go`.
- Bir müşteri ve yönetici için retler ve sözleri, okunamayan kullanıcılar,
  PostgreSQL'in olmaması, yardımcının kendi reddi ve veritabanı kullanıcısı
  reddi; bir müşteri kendisine ait olmayan hiçbir şey okumaz:
  `cmd/panel/pg_peer_names_test.go`
  (`TestPGPeerNamesCustomerReadsNothingThatIsNotTheirs`).
- Ayrılmış ad: `TestPGPeerKeptNameIsNeverASitesAccountWithoutPostgreSQL`,
  `TestPGPeerKeptNameAgentRefusalIsTheNameRulesAnswer`,
  `TestPGPeerKeptNameProvisioningRefusalReachesTheAdministrator`,
  `TestCreateSiteRefusesTheKeptPostgreSQLAccountNameWithoutPostgreSQL`,
  `TestProvisioningRefusesWhileASystemAccountHasTheAccountsName`.
- Şu anda oluşturulan bir ad: `cmd/panel/pg_peer_register_test.go`
  (`TestPGNamesSiteBeingMadeHoldsOffAUserOfItsAccountName`,
  `TestPGNamesHoldIsTakenAfterTheAccessCheck`).
- Şu anki sorunlar: `TestPGPeerAuditListsAPlantedCollisionAndNothingElse`,
  `TestPGPeerAuditAsksInPartsAndLeavesOutNamesItCannotAsk`
  (`cmd/panel/pg_peer_audit_test.go`).
- Yardımcının kullanıcıları okuması: `TestPGRoleNamesReadEveryClusterAndSayWhatCouldNotBeRead`,
  `TestPGRoleFileOverTheBoundIsUnreadNotAPrefix`,
  `TestPGRoleNamesWithoutPostgreSQLAndWhenItsClustersCannotBeListed`,
  `TestPGRoleNamesOnAHostWithOnePostgreSQL`,
  `TestPGRoleNamesRunsOnlyItsOneConstantStatement`,
  `TestCreateSiteRefusesAnAccountThatIsAPostgreSQLRole`,
  `TestNewPostgreSQLUserNamedLikeASystemAccountIsRefused`.
- Bir şey sorulmadan ya da okunmadan reddedilen kopya:
  `TestPGCopyIsRefusedAsClosedBeforeAMutationAndBeforeTheAgent`,
  `TestPGCopyClosedWordsMatchTheAgentAndTheOldCopyIsNotCalled`,
  `TestPGCopyRPCIsClosedBeforeAnythingIsAsked`,
  `TestPGCopyFunctionIsCalledFromNoProductionCode`,
  `TestPGLoadingClientsAppearOnlyInTheClosedCopy`,
  `TestServiceMutationPrivilegedCallsitesCarryTypedClaims`.
- Satır sayılmadan karşılaştırılan, daha önce yapılmış bir taşıma:
  `TestPGSourceCheckAndDropOfTheSourceReadOnlyTheCatalogue`,
  `TestPGTableListKeepsTheCountsFilter`,
  `TestPGStoredWriteMarkOfZerosProvesNothing`,
  `TestPGEmptyExpectationNeverDropsAnExistingSource`,
  `TestPGDropSourceWayOnHoldsWithoutARecord`,
  `TestPGSourceRemovedOnTheServerIsRecordedByRemoveTheSource`,
  `TestPGMoveMadeEarlierIsSwitchedAsItsOwnStepAndDroppedExplicitlyWhileTheCopyIsClosed`,
  `TestPGRemovingTheSourceWithoutAWriteRecordNamesItsOwnWayOnAndRecordsARemovalMadeOnTheServer`.
- İki dilde sözler: `web/tests/pg-peer-names.test.mjs`,
  `web/tests/pg-clusters-alpha108.test.mjs`,
  `web/tests/side-doors-problems.test.mjs`,
  `web/tests/pg-leftovers-alpha130.test.mjs`,
  `web/tests/dialog-shape-contract.test.mjs`.
