# Uzak yedekler

*alpha.118 · sahibin isteği "uzak yedek" · [English](REMOTE-BACKUPS.md)*

Sunucunun kendi diskindeki yedek, sunucu kaybedilince onunla birlikte gider. **Hedef**, sizin
denetiminizdeki başka bir yerdeki depolamadır. CelikPanel yedekleri oraya yalnız sizin
bildiğiniz bir parola cümlesiyle şifreleyip gönderebilir ve geri getirebilir.

**Yapılanlar.** İki tür hedef desteklenir:

- **S3 uyumlu nesne depolama:** AWS S3, Backblaze B2 (S3 API), Wasabi, MinIO ve Cloudflare R2.
- **SFTP sunucuları.**

Bunların üzerine şunlar gelir:

- Kaydetmeden önce bağlantı denemesi: küçük bir dosya yazılır, okunur ve silinir.
- Elle gönderme ("Ayrıca gönder…").
- Site başına zamanlama ve yönetici için tüm siteler zamanlaması; basit günlük ve haftalık
  saklama ile.
- Hedefteki yedeklerin listesi.
- Mevcut geri yükleme yolundan geri yükleme.

Burada anlatılan site yedeklerinin hepsi panelin içinde, Go ile yazılmıştır; CelikPanel onlar için
bir dış araç çalıştırmaz. **Postaların uzak kopyaları** (23 Aralık 2026) bunun dışındadır: onları
sistemin kendi paketlerindeki `restic` yapar, bkz. [Postaların uzak kopyaları](#postaların-uzak-kopyaları).

**Yapılmayanlar.**

- **Artımlı site yedeği.** Bir sitenin her uzak kopyası tam bir pakettir.
- **Panel yeniden başlayınca yarım kalan yüklemeyi kaldığı yerden sürdürmek.** İşlem aynı
  kimlikle yeniden çalışır ve paketi baştan gönderir.
- **Panel üzerinden başka bir sunucuya ya da başka bir siteye geri yükleme.** Bunun için
  [CelikPanel olmadan geri yükleme](#celikpanel-olmadan-geri-yükleme) adımlarını kullanın.

## Sahibin bağımsızlığı

- **Yerel yedekleriniz değişmez.** Onlar ve zamanlamaları önceki gibi çalışır. Uzak kopya ek bir
  özelliktir.
- **Zamanlanmış gönderim panelin otomasyonudur.** Panel kaldırılırsa artık bir şey gönderilmez.
  Gönderilmiş olanlar hedefinizde kalır ve CelikPanel olmadan açılır: dosyalar OpenPGP
  biçimindedir ve dağıtımın kendi `gpg` aracı onları açar.
- **CelikPanel uzak bir kopyayı yalnız sizin belirlediğiniz saklama kuralıyla siler.** Bir
  zamanlamanın saklama kuralı yalnız o zamanlamanın eski kopyalarını siler. Elle gönderilenlere ve
  başka bir zamanlamanın kopyalarına dokunmaz. Bir hedefi panelden kaldırmak, orada saklananları
  yerinde bırakır.

## Kim kullanabilir

| Kim | Ne yapabilir |
|---|---|
| Yönetici | **Sunucu geneli** hedef ekler. Bu hedefleri her site için kullanır. Her birini hesaplara **sunabilir**. Tüm siteler zamanlamasını kurar. |
| Bayi, müşteri | **Kendi** hedefini yalnız **Kendi uzak yedek hedefleri** yetkisiyle (`remote_backup_destinations`, D-042) ekler. Yöneticinin sunduğu hedefi her zaman seçebilir. |
| Ek kullanıcılar (ekip) | Hedef yönetmez. |

- **Her kuralı sunucu uygular.** Ekranlar yalnız izin verilmeyeni gizler.
- **Bir yetkinin kaldırılması çalışan zamanlamayı durdurmaz (D-042 P5).** Yalnız yeni seçim
  reddedilir.
- **Abonelik devrinden sonra önceki sahibin hedefi bu sitenin yedeklerini tutmaz.** Sonraki
  çalışma "hedef kullanılamıyor" diye durur; yeni sahibin verisi başkasının depolamasına gitmez.
- **Bayinin ya da müşterinin kendi hedefi başka bir makinenin kamusal adresi olmalıdır**
  (9 Aralık 2026). Panel şunları `REMOTE_DESTINATION_NOT_ALLOWED` koduyla reddeder:
  - bu sunucunun panelin görebildiği adresleri: ağ kartlarındaki adresler, Panel'in ortamındaki
    sunucu adresi ayarları (`CELIKPANEL_SERVER_IP`, `CELIKPANEL_SERVER_IPV6`) ya da bunlar yoksa
    bulduğu ana adresler ve sunucu kurulumunun kaydettiği adres;
  - yerel, özel, paylaşılan, bağlantı-yerel, bulut üst veri ve ayrılmış aralıklar; bir bulut
    sağlayıcısının kamusal adres alanındaki platform adresi (`168.63.129.16`) de bunlara dahil;
  - böyle bir IPv4 adresini taşıyan IPv6 biçimleri (IPv4 eşlemeli, IPv4 çevrilmiş, NAT64
    `64:ff9b::/96` ve 6to4) ve `::/96` aralığının tamamı;
  - bunlardan birine çıkan bir ad.

  Adresi hiçbir şey gönderilmeden önce yazıldığı gibi, sonra da gerçekten bağlanılan adres olarak
  değerlendirir; böylece sonradan içeriye çıkmaya başlayan bir ad da reddedilir. Kural, vekil
  sitenin hedef adresinin uyduğu kuraldır (`internal/netguard`). Yöneticinin hedefleri (sunucu
  geneli ya da hesaplara sunulan) özel ağda olabilir; oradaki bir depolama için yönetici hedefi
  ekler ve hesaplara sunar.
- **Reddi kim, nerede görür.** Denemede ve kayıtta hedefi ekleyen kişi reddi hemen görür; hiçbir
  şey kaydedilmez, hiçbir şey gönderilmez. Daha önce kaydedilmiş bir hedef değiştirilmez ve
  silinmez. Çalışmalarından biri (bir gönderim, zamanlanmış bir çalışma ya da bir geri yükleme)
  reddedildiğinde sitenin Yedekler sekmesi bunu o işlemde gösterir; hedefin sahibi de kendi
  hedefler ekranında (Hesabım, "Son denetim başarısız") görür, önceki başarılı denemenin yerine.
  Reddedilen zamanlanmış çalışma hiçbir şey göndermez ve siteyi o zamanlamanın uzak kopyası
  olmadan bırakır; o çalışma için alınan yerel kopya silinir, sitenin kendi yerel yedeklerine ve
  onların zamanlamasına dokunulmaz. Reddedilen geri yükleme hiçbir şey indirmez ve siteyi olduğu
  gibi bırakır. Yönetici hesapların hedeflerini görmez; etkinlik günlüğünde her reddedilen
  çalışma için bir kayıt vardır.
- **Teknik ayrıntılar yöneticinindir.** Herkes reddi kendi dilinde okur. Sunucunun kendi İngilizce
  metni (yazıldığı gibi ad, neyin reddedildiği) yalnız yöneticiye giden yanıtlardadır; bayi,
  müşteri, ekip üyesi ve "Farklı giriş yap" ile giren yönetici kodun cümlelerini alır, Teknik
  ayrıntılar görmez.
- **Bu sunucunun adresleri okunamadığında** bir hesabın hedefine bağlanılmaz (`REMOTE_ADDRESS_UNCHECKED`
  kodu, yönetici için karşılanmamış önkoşul): hiçbir şey gönderilmez, daha sonra yeniden denemek
  yoludur ve Panel'in günlüğü nedeni bir kez yazar. Yöneticinin hedefleri buna bağlı değildir.
- **Böyle bir hedef vekil sunucu kullanmaz.** Bir hesabın S3 hedefine doğrudan bağlanılır; bu
  yüzden internete yalnız bir vekil sunucu üzerinden çıkan bir sunucuda "ulaşılamıyor" diye
  başarısız olur.
- **Kuralın kapsamadıkları.** Bunlar bu sunucudan bilinemez ve reddedilmez:
  - bu sunucuya ulaşan ama ağ kartlarının hiçbirinde olmayan bir adres; sahibi onu Panel'in
    ortamındaki sunucu adresi ayarına (`CELIKPANEL_SERVER_IP` ya da `CELIKPANEL_SERVER_IPV6`, her
    biri tek adres) yazarsa reddedilir;
  - kamusal adres alanını kullanan bir sağlayıcı özel ağı;
  - bir ağın kendi NAT64 öneki (yalnız iyi bilinen ve yerel kullanım önekleri bilinir);
  - bu sunucuya adresi yüzünden güvenen başka makineler.

  Ret ayrıca içeriye çıkan bir adı çözülemeyen bir addan ayırır; adreste bir şeyin dinleyip
  dinlemediğini ise hiçbir zaman söylemez.

## Şifreleme ve parola cümlesi

Her nesne gönderilmeden önce bu sunucuda şifrelenir. Biçim OpenPGP simetrik şifrelemedir
(RFC 4880):

- AES-256 şifre.
- Yinelemeli ve tuzlu SHA-256 anahtar türetme.
- Bütünlük korumalı veri paketi (MDC).

Bu, `gpg --symmetric --cipher-algo AES256` komutunun yazdığının aynısıdır. `gpg` desteklenen her
sistemin resmi deposunda vardır: Debian 12/13 ve Ubuntu 22.04/24.04 main ile Arch core'da
`gnupg` paketi. Çoğu zaman zaten kuruludur.

- **Parola cümlesini hedefi eklerken siz seçersiniz.** En az 12 karakter olmalıdır; ekran sizin
  için güçlü bir tane de üretebilir. **Bir yere yazın ve bu sunucudan uzakta saklayın.** O
  olmadan bu yedekleri kimse açamaz; sunucu kaybolursa CelikPanel de onu geri getiremez.
- **Panel parola cümlesini mühürlü saklar** (diğer panel kimlik bilgileri gibi, panelin gizli
  anahtarıyla AES-256-GCM). Böylece zamanlanmış yedekleri şifreleyebilir ve geri yüklemede
  çözebilir. Parola cümlesi günlüklere yazılmaz. Hedefi yöneten kişi onu Posta yedekleri altında,
  kendi hesabının parolasını (iki adımlı girişte kodu da) yazarak yeniden görebilir; her seferi
  işlem kaydındadır. Başka bir hesap olarak girildiğinde sorulan, o hesabın kendi parolasıdır.
- **Bir hedefin parola cümlesi değiştirilemez,** çünkü oradaki yedekler ona bağlıdır. Yeni parola
  cümlesi için yeni bir hedef ekleyin.
- **Her hedef kısa bir denetim etiketi gösterir,** örneğin `3F2A-91C0`. Aynı etiket her yedeğin
  yan dosyasına da yazılır. Parola cümlesini açığa çıkarmadan bir dosyayı hangisinin açtığını
  söyler.

Depolamanın kimlik bilgileri de aynı biçimde mühürlenir: erişim anahtarı sırrı, SFTP parolası ya
da özel anahtar. Ekranlarda erişim anahtarı kimliğinin yalnız başı ve sonu görünür.

## SFTP: sunucunun anahtarı

**İlk bağlantıda bir kişinin onayı gerekir.** Panel SFTP sunucusunun anahtar parmak izini
gösterir, örneğin `SHA256:…`. Onaylamadan önce bunu sunucunun kendi parmak iziyle
karşılaştırın. SFTP sunucusunda şunu çalıştırın:

```sh
ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub
```

Yalnız ikisi aynıysa onaylayın. CelikPanel o anahtarı sabitler.

**Sunucu sonradan başka bir anahtar gösterirse hiçbir şey gönderilmez ve işlem durur.** Ekranda
"SFTP sunucusu başka bir anahtar gösteriyor" yazar. Sunucunun sahibine anahtarın gerçekten
değişip değişmediğini sorun. Yeni parmak izini yalnız değiştiyse hedefte onaylayın.

## Nerede saklanır

Yollar bucket klasörüne (önek) ya da SFTP klasörüne göredir:

```
<sunucu>/sites/<alanadı>-d<alan adı kimliği>/manual/<yedek>.cpbak.gpg
<sunucu>/sites/<alanadı>-d<alan adı kimliği>/manual/<yedek>.cpbak.gpg.json
<sunucu>/sites/<alanadı>-d<alan adı kimliği>/schedule-<n>/<yedek>.cpbak.gpg
```

- `<sunucu>` bu sunucunun adıdır ve ilk uzak yedekte sabitlenir. Böylece birden çok sunucu aynı
  bucket'ı paylaşabilir.
- **`.json` yan dosyası** düz metindir. İçinde şunlar bulunur:
  - site, yedek türü ve oluşturulma zamanı;
  - şifreli ve çözülmüş dosyanın boyutları ve SHA-256 özetleri;
  - parola cümlesi denetim etiketi;
  - çözme komutu.

  Hiçbir gizli bilgi içermez.

## Denetimler

- **S3'e yükleme.** Her istek verisinin SHA-256 ve MD5 özetini taşır; bozuk veriyi depolamanın
  kendisi reddeder. Büyük yedekler en az 16 MiB'lik parçalarla gider. Başarısız bir parça
  bellekten yeniden gönderilir. Başarısız bir yükleme iptal edilir; yarım nesne kalmaz. Yüklemeden
  sonra boyut geri okunur. Depolama bir özet (ETag) veriyorsa gönderilenin MD5'iyle
  karşılaştırılır.
- **SFTP'ye yükleme.** Dosya geçici, gizli bir adla yazılır ve tümüyle geri okunur. Boyutu ve
  SHA-256 özeti karşılaştırılır; ancak ondan sonra asıl adına taşınır.
- **Geri yükleme.** Nesnenin tamamı indirilir ve şu yollarla denetlenir:
  - yan dosyadaki SHA-256 özetiyle;
  - OpenPGP dosyasının içindeki bütünlük denetimiyle;
  - çözülmüş dosyanın SHA-256 özetiyle.

  Ardından Agent, hiçbir şey geri yüklenmeden önce paketi bir kez daha denetler: boyutunu ve
  SHA-256 özetini, bu siteye ve aboneliğe ait olduğunu ve her parçasının SHA-256 özetini. Geri
  yükleme sonra yerel geri yüklemeyle aynı yoldan gider: önce o anki durumun güvenlik yedeği
  alınır ve disk kotası uygulanır.

  Bu denetimler dosyanın bozulmadığını gösterir, onu kimin yazdığını değil: hedefe ve parolasına
  sahip olan herkes bir paketi değiştirebilir. Bu yüzden bir paket hiçbir zaman sitesinin kendi
  haklarından fazlasını almaz (20 Kasım 2026): veritabanı dökümleri her veritabanının kendi
  kullanıcısıyla yüklenir, veritabanı sunucusunun yöneticisi olarak asla (ayrıntısı
  [DATABASE-USERS.md](DATABASE-USERS.md) içindeki "SQL from a file" bölümünde).

## İşlemler ve size söyledikleri

- **Bir seferde tek işlem.** Her gönderme ve geri yükleme kalıcı kimliği (`rb-…`) olan bir
  işlemdir ve panel bunları sırayla çalıştırır.
- **İzlemek hiçbir şey başlatmaz.** Bir işlemi izleyen sayfa onu yalnız okur; ikinci bir yükleme
  başlatamaz. Aynı istek iki kez gelirse aynı işlem döner.
- **Yeniden başlatma aynı işlemi sürdürür.** Panel bir işlem sırasında yeniden başlarsa aynı
  işlem denetlenir ve sürdürülür.
- **Her işlem nedeni, kimin bir şey yapacağını, sonraki adımı ve işin nasıl süreceğini söyler
  (D-024).** Her hata şu sınıflardan birine girer:

  - **Eksik önkoşul.** Önce bir şeyin düzeltilmesi gerekir. Örneğin:
    - kimlik bilgileri reddedildi;
    - bucket'ta yetki yok;
    - bucket ya da klasör yok;
    - sunucu anahtarı değişti;
    - depolama dolu;
    - sunucu saati yanlış;
    - disk kotası doldu;
    - hedef kaldırıldı ya da bu site için kullanılamıyor;
    - bir hesabın kendi hedefi başka bir makinenin kamusal adresi değil ya da bunu denetlemek için
      bu sunucunun kendi adresleri okunamadı.
  - **Doğrulanmış hata.** Örneğin:
    - bütünlük denetimi tutmadı;
    - parola cümlesi dosyayı açmıyor;
    - paket bu sunucuca reddedildi.
  - **Sonucu bilinmiyor.** Depolamaya ulaşılamadı ya da panel yeniden başladı. CelikPanel kendisi
    yeniden dener: en çok 3 deneme, aralar giderek uzar. Yeniden denerken son hata saklanır ve
    gösterilir.

## Zamanlama ve saklama

- **Bir zamanlamanın belirledikleri:** günlük ya da haftalık, dosya ya da tam yedek ve kaç kopya
  saklanacağı.
  - **N günlük sakla:** en yeni N günün her birinin en yeni kopyası.
  - **M haftalık sakla:** en yeni M takvim haftasının her birinin en yeni kopyası.
- **Hiç silinmeyenler:** en yeni kopya her zaman kalır; zamanı okunamayan kopya hiç silinmez.
- **Ayrı yerel kopya.** Bir zamanlama her çalışmada kendi yerel yedeğini alır, gönderir, denetler
  ve sonra o yerel kopyayı siler. Sizin yerel yedeklerinize ve onların zamanlamasına dokunmaz.
- **Tüm siteler zamanlaması (yönetici):** sunucudaki her site için aynı biçimde çalışır.

## CelikPanel olmadan geri yükleme

Gerekenler: `.cpbak.gpg` dosyası, `.json` yan dosyası (isteğe bağlı, denetim için), parola
cümlesi ve `gpg` ile `tar`. Bu ikisi dağıtımın resmi paketlerinden gelir (`gnupg`, `tar`).

Sunucudaki yerel bir yedek (`/var/backups/celikpanel/subscriptions/<abonelik>/domains/<alan adı no>/*.cpbak`,
yalnız root) şifreli değildir: 4. adımdan başlayın. Silinip aynı adla yeniden oluşturulan bir
sitenin yolu da budur: yeni sitenin alan adı numarası yenidir; panel yalnız onun kendi
yedeklerini listeler ve önceki sitenin paketini başka bir sitenin yedeği olarak reddeder.

1. **İki dosyayı bucket'tan ya da SFTP klasöründen indirin.** İstediğiniz aracı kullanabilirsiniz:
   sağlayıcının web konsolu, `sftp`, `scp` ya da zaten kullanıyorsanız AWS CLI.
2. **İsteğe bağlı: indirmeyi denetleyin.** Çıktıyı `.json` dosyasındaki `encrypted_sha256` ile
   karşılaştırın:

   ```sh
   sha256sum full-20261103T020000.000000000Z-0123456789abcdef.cpbak.gpg
   ```

3. **Çözün.** Parola cümlesini yalnız sizin okuyabileceğiniz bir dosyaya yazın, sonra:

   ```sh
   install -m 600 /dev/null pass.txt && nano pass.txt
   gpg --batch --pinentry-mode loopback --passphrase-file pass.txt \
       --output site.cpbak --decrypt full-20261103T020000.000000000Z-0123456789abcdef.cpbak.gpg
   shred -u pass.txt
   ```

   Parola cümlesi yanlışsa ya da dosya bozulmuş veya değiştirilmişse `gpg` hata vererek durur.
   İsterseniz `sha256sum site.cpbak` çıktısını `plain_sha256` ile karşılaştırın.
4. **Paketi açın:**

   ```sh
   mkdir restore && tar -xzf site.cpbak -C restore
   ```

   İçinden şunlar çıkar:
   - `manifest.json`: paketin içeriği ve her parçanın SHA-256 özeti.
   - `payload/files.tar.gz`: sitenin dosyaları (dosya ve tam yedeklerde).
   - `payload/databases/<kimlik>.sql.gz`: her veritabanı için sıkıştırılmış bir döküm (veritabanı
     ve tam yedeklerde).
   - `payload/home.tar.gz` (yalnız `manifest.json` içinde `"version": 3` yazıyorsa): site ev
     dizinindeki program ya da Python uygulaması klasörü `app` ve her hizmet uygulamasının
     klasörü `apps/<uygulama>`; `manifest.json` bunları `areas` altında listeler (dosya ve tam
     yedeklerde).
5. **Dosyaları sitenin belge köküne geri koyun** (örnek yol):

   ```sh
   tar -xzf restore/payload/files.tar.gz -C /var/www/celikpanel/sites/example.com/public_html
   ```

   **Program ve uygulama klasörleri** (yalnız sürüm 3): önce programı ya da uygulamayı
   durdurun ve şimdiki klasörünü kenara taşıyın; sonra arşivi site ev dizinine (`public_html`
   klasörünü içeren klasör) açın ve dosyaları sitenin kendi hesabına ve o hesabın kendi
   grubuna verin, çünkü arşiv sahip bilgisi tutmaz (her `apps/<uygulama>` klasörü için de
   aynısı). Ev dizininin grubunu asla vermeyin: o grup web sunucusunundur ve web sunucusu
   programın klasörüne ulaşmamalıdır. İki noktalı `chown "$owner:"` hesabın kendi grubunu
   alır. Örnek yol:

   ```sh
   site=/var/www/celikpanel/sites/example.com
   tar -xzf restore/payload/home.tar.gz -C "$site"
   owner=$(stat -c %U "$site")
   chown -hR "$owner:" "$site/app"
   ```

   Ortam dosyaları (gizli değerler) hiçbir yedekte yoktur: programın okuduğu yere yeniden girin.

6. **Her veritabanını yükleyin**, root ya da postgres olarak değil, veritabanının kendi
   kullanıcısıyla: başkasının yazabildiği bir yerde duran paket veriden fazlasını taşıyabilir.
   - MariaDB ya da MySQL (`--sandbox` istemcinin kabuk ve dosya komutlarını reddeder,
     `--local-infile=0` dosyadaki `LOAD DATA LOCAL INFILE` satırının yerel dosya okumasını
     kapatır; MariaDB 10.5.25, 10.6.18, 10.11.8 ya da sonrası):

     ```sh
     gunzip -c restore/payload/databases/12.sql.gz | mariadb --sandbox --local-infile=0 -u veritabani_kullanicisi -p veritabani_adi
     ```

   - PostgreSQL: önce ters bölüyle başlayan satırların yalnız `\restrict`,
     `\unrestrict` ve bir tablonun verisini bitiren `\.` olduğuna bakın (başka her biri bir psql komutudur); sonra dökümü tek işlemde,
     kullanıcının kendi nesneleri önce düşürülerek yükleyin:

     ```sh
     gunzip -c restore/payload/databases/12.sql.gz | grep -n '^\\' | grep -v -e 'restrict ' -e ':\\\.$'
     gunzip -c restore/payload/databases/12.sql.gz | psql -X -v ON_ERROR_STOP=1 --single-transaction \
         -h 127.0.0.1 -U veritabani_kullanicisi -c 'DROP OWNED BY CURRENT_USER' -f - veritabani_adi
     ```

   Her kimliğin veritabanı adı `manifest.json` dosyasında yazar.

Bu adımlar `gpg` ve `tar` bulunan her sunucuda çalışır; CelikPanel olsun ya da olmasın.

## Postaların uzak kopyaları

Postalar site yedeklerinde yoktur. Her kutunun sunucuda gecelik kopyaları vardır; bir hedef bunların
en yenisini günde bir kez, geceden sonra alabilir. Kullanımı ve panelsiz yolu kılavuz anlatır
(`docs/guide/tr/19-mail-backups.md`, `docs/guide/tr/31-without-panel.md`).

- **Program.** `restic` 0.18 ya da sonrası, yalnız dağıtımın resmî paketlerinden: Debian 13, Ubuntu
  26.04 ve sonrası. Biri uzak kopyayı açtığında kurulur. Daha eski sistemler nedeniyle birlikte
  reddedilir. Yerine başka bir program tek bir yerde konabilir (`cmd/agent/mail_engine.go`
  içindeki `mailBackupEngine`).
- **Kapalı alanı.** Agent onu kendi dosya sistemi olan geçici bir birim olarak çalıştırır: o tek
  gecelik kopya (salt okunur), önbelleği ve bir soket. Ağı yoktur. Sokete Panel yanıt verir ve
  parçaları S3 ya da SFTP hedefine o taşır; hedefin giriş bilgileri `restic`'e hiç verilmez. Parola cümlesini
  standart girdisinden alır: bir argümanda, ortamda ya da dosyada durmaz.
- **Her kutuya bir depo**, hedefin klasörü altında:
  `<sunucu>/mail-<numara>/<alan adı>-d<alan adı no>/box-<ad>-m<kutu no>`, `restic`'in kendi düzeninde.
  Numara, aynı adlı iki sunucuyu birbirinden ayırır. Çoğaltılmış bir makinenin numarası aynıdır;
  "Başka bir sunucunun kopyaları" maddesine bakın.
- **Saklama.** Eski kopyalar, ancak en yenisi orada bulunup depo denetimden geçtikten sonra silinir.
  Haftada bir kez verinin bir bölümü geri okunur. Yönetici ile alan adı aynı hedefe gönderiyorsa
  günlük ve haftalık için büyük olan sayı geçerlidir.
- **Başka bir sunucunun kopyaları.** Bir depoda bu sunucunun göndermediği bir kopya göründüğü sürece
  oradan hiçbir şey silinmez; bu, Panel'in yazdıklarından ve bu sunucudaki gecelerden anlaşılır.
  Gönderme sürer; orada bu sunucunun mu devam edeceğini, yeni bir depo mu başlatılacağını yönetici
  söyler. Panelin veritabanı eski bir günden geri konduğunda da aynısı görülür. "Oradan sil" o zaman
  yalnız satırı kaldırır; iki hedef aynı depoya çıkıyorsa da öyledir.
- **Sıra.** Kutular birbiri ardına gider; sıra, en uzun süredir hizmet almayan müşteriye geçer.
- **Sınırlar.** Beş dakika boyunca tek bir bayt bile ilerlemeyen hedeften vazgeçilir; yavaş olan sürer.
  Hedefin yanıtı istenen ya da bildirilen uzunlukla, bir liste sayfa sayısıyla sınırlıdır. Bir deponun
  bu sunucudaki önbelleği en çok 2 GB, kullanılmayanların toplamı en çok 4 GB yer tutar; diskte
  2 GB'tan az boş yer kalınca iş durur.
- **Sessiz bir şey yok.** Kaybolan, bozulan, parola cümlesi değişen ya da başka bir kutunun olan bir
  depo o kutunun uzak kopyasını nedeniyle durdurur; yeni depo yalnız bir düğmeyle başlar. Bir kilit,
  ancak bu sunucunun bitmiş bir çalışmasından kaldıysa kaldırılır; hedefteki bir elektrik kesintisi onu
  bir gün içinde geri getirdiyse de öyledir.
- **Bağlantı koptuktan sonra** `restic`, kutu güncel sayılmadan önce depoyu önbelleği olmadan ve
  postayı okumadan yeniden denetler; bu denetimin yapılacağı panel yeniden başlasa da unutulmaz.
  Elektriği kesilen bir hedef, aldığını söylediği şeyi yitirmiş olabilir.
- **Boş bir ayar dosyası** (`config`; içeriğinden ve hedefin bildirdiği boyuttan anlaşılır) hiçbir
  parola cümlesiyle açılmaz. O depo ancak düğmesi ve onayıyla silinip baştan başlatılır.
- **Geri getirmek** gecelik kopyalarla aynı yoldan yürür: yalnız eksik olan getirilir, o da
  ancak diskte yaklaşık 3 GB boş kalıyorsa; böylece hiçbir gecelik kopyanın yerini almaz.

Yapılmayan: postayı bir hedeften panel üzerinden yeni bir sunucuya getirmek. Bunu kılavuzdaki komutlar yapar.

## Ayarlar

- **S3:**
  - uç nokta, örneğin:
    - `https://s3.eu-central-1.amazonaws.com`
    - `https://s3.us-west-004.backblazeb2.com`
    - `https://s3.eu-central-1.wasabisys.com`
    - `https://<hesap>.r2.cloudflarestorage.com`
    - MinIO adresiniz
  - bölge: boşsa `us-east-1`; R2 için `auto`.
  - bucket.
  - klasör (önek).
  - erişim anahtarı kimliği ve sırrı.
  - varsayılan olarak yol biçimli (path-style) adresleme; istenirse sanal makine biçimli
    (virtual-hosted).

  Yalnız `https://` kabul edilir. Anahtarın bucket'ta şu yetkileri olmalıdır: nesne yazma, okuma,
  listeleme ve silme; çok parçalı yüklemeyi başlatma, tamamlama ve iptal etme. Sağlayıcıda,
  bitmemiş çok parçalı yüklemeleri birkaç gün sonra silen bir yaşam döngüsü kuralı iyi bir ek
  güvencedir.
- **SFTP:**
  - sunucu ve kapı (port).
  - kullanıcı.
  - parola ya da özel anahtar (şifresiz PEM).
  - var olan, tam yolu yazılmış bir klasör.

  Panel alt klasörleri bu klasörün içinde kendisi açar.

## Açık konular

Şunlar yapılmadı:

- artımlı ya da tekilleştirilmiş site yedeği;
- yeniden başlatmadan sonra yüklemeyi kaldığı yerden sürdürme;
- panel üzerinden yeniden kurulmuş bir sunucuya ya da başka bir siteye geri yükleme;
- yöneticinin sunulan bir hedefi hangi hesapların göreceğini seçmesi (bugün tüm hesaplar görür);
- bayinin kendi hedefini müşterilerine sunması;
- yerel ağdaki MinIO için düz `http://` uç noktaları ve özel sertifika yetkilileri.
