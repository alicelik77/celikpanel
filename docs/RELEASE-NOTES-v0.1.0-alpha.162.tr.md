# v0.1.0-alpha.162

[English](RELEASE-NOTES-v0.1.0-alpha.162.md)

> **Yayımlandı**, 10 Aralık 2026 (UTC): sürüm commit'i `89c6173da`, GitHub ön sürümü 20:42:22Z, indirme portalı yaklaşık 20:45Z (dış denetim 27/27).

**Bir güvenlik sürümü: web siteleri kendi sunucularında yalnız ihtiyaç
duyduklarına ulaşır ve bir sitenin programı yalnız kendi portunda yanıt
verir.** Şimdiye kadar bir web sitesinin kodu, kendi sunucusunda web
siteleri için hiç düşünülmemiş hizmetlere ve başka web sitelerinin
programlarına bağlanabiliyordu. Bu sürümle birlikte bir sitenin kodu
(programları, zamanlanmış görevleri, PHP'si ve SSH oturumları) kendi
sunucusunda yalnız bir web sitesinin ihtiyaç duyduğuna ulaşır; oradaki her
şey hemen reddedilir. Bu, güncellemeden birkaç dakika sonra kendiliğinden
yerine konur; hiçbir şeye basmak gerekmez. Bir sitenin daha önce kendi
sunucusunda yaptığı bazı şeyler bundan sonra reddedilir: önce
"Güncellemeden önce" bölümünü okuyun. Panelin veritabanı düzeni değişmez
(şema 82 kalır). **Kurulu panelleri yalnız sahibi, panelin kendi güncelleme
ekranından günceller.**

## alpha.161'den güncelleme

1. **Önce aşağıdaki "Güncellemeden önce" bölümünü okuyun.** Bir sitenin
   kendi sunucusunda yapmış olabileceği ve bu güncellemeden sonra reddedilen
   şeyleri ve kimin işlem yapacağını adlandırır.
2. Her zamanki gibi panelin kendi güncelleme ekranından güncelleyin.
3. **Panelin veritabanı düzeni değişmez** (şema 82 kalır). Yeni panel
   açılmadan başarısız olan bir güncelleme kendiliğinden alpha.161'e döner.
   Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.161'e dönmek"
   bölümüne bakın.
4. Kimsenin oturumu kapanmaz. Ne güncelleme ne de onun yerine koyduğu
   koruma hiçbir siteyi, web sunucusunu, PHP hizmetini, veritabanını ya da
   programı yeniden başlatır.

## Bu sürüm ne getirir

### Web siteleri kendi sunucularında nelere ulaşabilir

Şimdiye kadar bir web sitesinin kodu, kendi sunucusunda web siteleri için
hiç düşünülmemiş hizmetlere ve başka web sitelerinin programlarına kendi
portlarından bağlanabiliyordu. Artık bir sitenin kodu kendi sunucusunda
yalnız şunlara ulaşır:

- sunucunun kendisinin kullandığı çözümleyicilerde **DNS**;
- **web sunucusu** (80 ve 443 numaralı portlar);
- bu sunucunun **veritabanları** (MariaDB ve her PostgreSQL kümesi);
- **posta giriş portları** (110, 143, 465, 587, 993, 995), site başına aynı
  anda en çok dört yeni bağlantı;
- **kendi programlarının portları**;
- sunucu sahibinin kendi dosyasında **izin verdikleri** (aşağıda).

Sunucunun kendisindeki diğer her şey hemen reddedilir: bağlantı kesilir,
hiçbir şey beklemez. Bu, bir sitenin her sürecini kapsar: Node.js
programını, uygulamalarını ve yüklenen programlarını, zamanlanmış
görevlerini, PHP'sini (ortak PHP hizmetinde de kendi hizmetinde de) ve bir
SSH oturumunu. İnternetteki diğer sunuculara eskisi gibi ulaşılır; bulut
sağlayıcısının meta veri adresleri reddedilir. **Her sitenin programı yalnız
kendi portunda yanıt verir:** kendisine ait olmayan bir port açan program
orada hiçbir bağlantı almaz. Başka bir siteye eskisi gibi genel adıyla, web
sunucusu üzerinden ulaşılır.

### Koruma kendiliğinden

Bunun için hiçbir şeye basılmaz. Yeni panel açıldıktan yaklaşık dört dakika
sonra, sunucu sakinken CelikPanel tabloyu kendiliğinden yerine koyar
(laboratuvarda: panelin açılışından dört dakika sonra, Debian'da da
Ubuntu'da da). Bundan sonra tablo sunucunun kendisinindir: bir açılış birimi
onu sunucunun her açılışında ağ kurulmadan önce yükler, bir koruyucu da
güvenlik duvarının kuralları temizlendikten sonra (laboratuvarda 18 ile 27
saniye içinde) ya da dosyası silindikten sonra (bir sonraki yazımda;
laboratuvarda üç dakikadan kısa sürede, tablo bu arada yüklü kaldı) onu
kendiliğinden geri koyar. Yeniden başlatmadan sonra dört saniye içinde, her
site programından önce yüklendi. Yeni bir site ve yeni bir program, kodları
çalışmadan önce tabloya konur.

### Bir müşterinin ve bir bayinin gördükleri

- **Bir sitenin kendi kartında,** sitenin kodu postayı sunucuya oturum
  açmadan vermeye çalıştığında tek bir sade blok: "Bu sitenin postası bu
  yolla gönderilmiyor". Postayı oturum açarak, bir posta kutusunun adı ve
  parolasıyla 587 numaralı porttan, sunucu siteyi orada da reddederse
  dışarıdaki bir posta sağlayıcısı üzerinden 465 ya da 587 numaralı porttan
  göndermeyi söyler. Kartı okuyan herkes görür, programı olmayan bir sitede
  de.
- **Başlat, bir barındırma kaydı ya da yeni bir site reddedildiğinde,**
  çünkü CelikPanel programa portunu veremedi ya da sitenin hesabını tabloya
  koyamadı, arayüzün dilinde tek bir sade cümle hiçbir şeyin
  değiştirilmediğini (barındırma kaydında: önceki ayarın geçerli kaldığını),
  sunucunun yöneticisinin nedenini gördüğünü ve sonra ne yapılacağını
  söyler. Portu başka bir program tutuyorsa onu sunucunun yöneticisinin
  boşaltması gerektiğini söyler. Hiçbir yol, tablo adı ya da komut
  gösterilmez.

### Yöneticinin gördükleri

Şu anki sorunlar'da tablonun her durumu için, kimin işlem yapacağını ve
sonraki eylemi söyleyen bir satır vardır: henüz yerine konmadı ya da hata
bilinmeden yerinde değil (**Tekrar dene**); nftables kurulu değil (sunucu
sahibi dağıtımın `nftables` paketini kurar, sonra Tekrar dene); yüklü değil;
CelikPanel'in dosyasını nft kabul etmiyor; dosya bu sunucuda değiştirilmiş;
sahibin dosyası kabul edilmiyor; sunucu sahibi kapattı (**Yeniden aç**;
maskelenmiş bir birim önce satırın adlandırdığı `sudo systemctl unmask`
komutunu ister). Son 24 saatte kodu bir porttan reddedilen her site ve port
için bir satır siteyi, portu ve portun ne olduğunu adlandırır ve sunucu
sahibinin onu o siteye açıp açamayacağını söyler; böyle bir satır son
reddetmeden 24 saat sonra kendiliğinden kalkar. Başlatılması reddedilen bir
program, tabloya konamayan bir site, programları kendilerine ait olmayan
portları dinleyen bir site ve tablonun dayandığı çekirdek ayarları için ayrı
satırlar vardır. Bir sitenin portunu başka bir program tutuyorsa
yöneticinin gördüğü ret, onu neyin tuttuğunu adlandırır (sistem yöneticisinin
hesabı, bir sistem hizmeti, başka bir web sitesinin programı ya da başka bir
hesabın programı). Hiçbir satır, bir sitenin yaptığından üretilmiş bir komut
taşımaz.

### Son söz sunucu sahibinindir

- **Sahibin kendi dosyası,** `/etc/celikpanel-reach/allow.nft`, bir kez,
  yalnız root'un okuyabileceği biçimde oluşturulur ve CelikPanel onu asla
  yeniden yazmaz; zaten var olan bir dosya olduğu gibi kalır
  (`cmd/agent/site_reach.go:998`). CelikPanel'in tablosundan hemen sonra,
  açılışta da yüklenir. Sahip onunla bir siteye bir porta (örneğin kendi bir
  hizmetine) ya da her siteye bir porta ulaşma izni verir; web sitelerine
  bilerek kapalı tutulan portlardan yalnız Redis, Memcached ve SSH, her biri
  bir seferde tek bir siteye açılabilir. Notları her biçimi gösterir. İçindeki
  bir hata CelikPanel'in tablosunu geçerli bırakır ve Şu anki sorunlar
  dosyayı adlandırır.
- **Tablonun sunucunun kendisinde kapatılmasına** (`celikpanel-reach.service`
  biriminin devre dışı bırakılması ya da maskelenmesi veya birim dosyasının
  kaldırılması) uyulur: CelikPanel bunu sahibin "kapalı" kararı olarak okur
  ve tabloyu kendiliğinden yeniden yüklemez (`cmd/agent/site_reach.go:1153`);
  koruyucusu da birim açık değilken hiçbir şey yapmaz
  (`internal/sitesandbox/reach.go:1049`). Şu anki sorunlar bunu söyler ve Yeniden
  aç'ı sunar: birim devre dışı ama tablo hâlâ yüklüyken tablonun sonraki
  yeniden başlatma için kapatıldığını ama hâlâ geçerli olduğunu; tablo da
  kaldırıldıktan sonra kapalı olduğunu. Sahibin CelikPanel'in kendi
  dosyasında yaptığı bir değişiklik korunur ve olduğu gibi yüklenir;
  CelikPanel kendi metnini yanına koyar ve bunu Şu anki sorunlar'da söyler.

### Küçük düzeltmeler

- **Bir Node.js sitesinin ortam değerleri:** her ret nedeni arayüzün dilinde,
  işe yaradığı yerde kişinin verdiği adla (örneğin iki kez verilen bir ad)
  söyler; sunucunun kendi İngilizcesi yalnız yöneticiye gösterilir.
- **Yapay zekâ ve otomasyon uygulamaları:** bir kurulum ya da güncelleme
  başarısız olduğunda sunucunun iletisi yalnız yöneticiye gösterilir;
  başkaları nedeni yöneticinin gördüğünü okur.
- **"Sitenin kendi kullanıcısıyla çalıştır":** bir müşteri ya da bayi artık
  sunucunun İngilizcesini okumaz; geri konamayan bir taşıma bunu söyler.
- **Yeni bir program için boş port kalmadığında** yanıtın iki dilde de kendi
  sözleri vardır.
- **Yüklenen programların ve yapay zekâ ve otomasyon uygulamalarının risk
  özeti,** bir programın bu sunucuda nelere ulaşabileceğini tablonun
  uyguladığı gibi söyler.

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

**Bu güncellemeden sonra bir sitenin kendi sunucusunda yaptığı bazı şeyler
reddedilir.** Hiçbir şey silinmez ve barındırılan siteler ziyaretçilerine
hizmet vermeyi sürdürür; bunlardan birini yapan bir site, aşağıda adı geçen
kişi işlem yapana kadar o kısım için kendi uygulamasının hatasını gösterir
(bir önbellek ya da oturum hatası, gönderilmeyen bir iletişim formu).

| Güncellemeden sonra reddedilen | Kim işlem yapar | Nasıl görülür, ne yapılır |
|---|---|---|
| Postayı sunucunun 25 numaralı portuna oturum açmadan veren bir iletişim formu ya da posta eklentisi | sitenin sahibi | Güncellemeden sonra sitenin kartı bloğu gösterir, Şu anki sorunlar da siteyi ve 25 numaralı portu adlandırır. Postayı bir posta kutusunun adı ve parolasıyla oturum açarak gönderin: bu sunucu web sitelerine bunu sunuyorsa onun 587 numaralı portundan, sunmuyorsa dışarıdaki bir posta sağlayıcısı üzerinden 465 ya da 587'den. |
| Bu sunucunun ortak Redis'inde (6379) ya da Memcached'inde (11211) oturumlar ya da önbellekler | sunucunun sahibi | Güncellemeden önce, siteler kullanılırken: `sudo ss -tnpe state established '( dport = :6379 or dport = :11211 ) and ( dst 127.0.0.0/8 or dst [::1] )'` bu sunucunun önbelleğine bağlı site hesaplarını listeler (`uid:<numara>`; hangi site olduğunu `getent passwd <numara>` gösterir). Her biri için `/etc/celikpanel-reach/allow.nft` dosyasına bir satır ekleyin, örneğin `add element inet celikpanel_reach owner_allow { 1012 . 6379 }`. Bir önbelleğe alınan her site ötekilerin orada tuttuğunu okuyup değiştirebilir: yalnız güvendiğiniz tek bir müşterinin sitelerini alın. Burada gözden kaçan bir site ilk retten sonra Şu anki sorunlar'da adlandırılır. |
| Bir sitenin kodundan kendi sunucusuna FTP ya da SSH (kendini FTP ile güncelleyecek biçimde ayarlanmış bir uygulama) | sitenin sahibi | Güncellemeden sonra Şu anki sorunlar siteyi ve portu adlandırır. Uygulamayı dosyalarını doğrudan yazacak biçimde ayarlayın. |
| Sunucu sahibinin bu sunucuya kendi portunda kurduğu bir hizmet | sunucunun sahibi | Güncellemeden sonra Şu anki sorunlar siteyi ve portu adlandırır. Sahibin dosyasına o site ya da her site için bir kayıt ekleyin (dosyanın notları iki biçimi de gösterir). CelikPanel'in web sitelerine kapalı tuttuğu bir portta, Redis, Memcached ve SSH dışında, duran bir hizmet başka bir porta taşınır. |
| Hiçbir kaydın adlandırmadığı ikinci bir port açan bir program | sunucunun sahibi | Şu anki sorunlar siteyi ve portu adlandırır. Sahibin dosyasına o sitenin hesabı için o portta dinleme ve ulaşma kayıtları. |

Sahibin dosyası zaten varsa olduğu gibi korunur: güncellemeden önce oraya
konan satırlar ilk seferde tabloyla birlikte yüklenir.

## Güncellemeden sonra ne beklenir

- **Kimsenin oturumu kapanmaz.** Güncelleme, her güncellemenin yaptığı gibi
  sunucudaki paneli ve yardımcısını yeniden başlatır.
- **Güncelleme hiçbir siteyi, web sunucusunu, PHP hizmetini, veritabanını,
  FTP ya da SSH hizmetini veya programı yeniden başlatmaz ya da
  değiştirmez.** **Posta:** panelin her açılışında, dolayısıyla her
  güncellemede, panel posta sunucusunun ayarlarını denetler ve Postfix'e,
  CelikPanel'in onun için ayarları bunu gerektiriyorsa Dovecot'a da
  ayarlarını yeniden okutur. İkisi de yeniden yüklenir, yeniden başlatılmaz.
  İki laboratuvar denemesinden birinde web sunucusu da panelin açılışında
  ayarlarını bir kez, yeniden başlatılmadan yeniden okudu; ötekinde okumadı.
- **Yeni panel açıldıktan yaklaşık dört dakika sonra,** sunucu sakinken,
  CelikPanel tablonun dosyasını, açılış birimini ve koruyucusunu yazar,
  onları açar ve tabloyu yükler. Bunun için başka hiçbir şey yeniden
  başlatılmaz: tablo tek bir nft işlemiyle yüklenir, systemd yalnız birim
  dosyalarını yeniden okur. Güncelleme ya da sunucudaki başka bir değişiklik
  hâlâ sürüyorsa adım bekler ve beş dakika arayla on iki kereye kadar yeniden
  dener; güncelleme geri dönebilecekken asla çalışmaz.
- **Tablo için nftables kurulu olmalıdır.** CelikPanel'in kurulum aracı onu
  her sunucuya kurar. Eksik olduğu yerde Şu anki sorunlar, nftables kurulu
  olmadığı için web sitelerinin bu sunucuda nelere ulaşabileceğinin
  sınırlanmadığını söyler; sunucu sahibi dağıtımın `nftables` paketini kurar
  ve Tekrar dene'ye basar.
- **Sunumların yeniden yapılması gerekmez.** Risk özetinin özeti bu sürümde
  değişmez (`internal/siteruntime/siteruntime.go:255` ve
  `internal/serviceapps/catalog.go:289` risk kodlarını özetler, sözlerini
  değil; hiçbir kod değişmez); alpha.161'de yapılan sunumlar açık kalır.
- **Barındırılan bir sitenin ziyaretçisinin fark ettiği:** güncelleme
  sırasında hiçbir şey. Tablo yerine konduğu andan itibaren, yalnız bir web
  sitesinin ihtiyaç duyduğunu kullanan bir sitede hiçbir şey; "Güncellemeden
  önce" bölümündeki şeylerden birini yapan bir site, o kısım düzeltilene
  kadar kendi hatasını gösterir.

## Bu sürüm neyi değiştirmez

- **Barındırılan işler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme eskisi gibi panel olmadan çalışır.** Tablo, kendi
  systemd birimleriyle sunucunun kendi nftables durumudur. Panel ya da
  yardımcısı durdurulduğunda ya da kaldırıldığında tablo yüklü kalır, açılış
  birimi onu sunucunun her açılışında yükler
  (`internal/sitesandbox/reach.go:985`; dosyaları doğrudan `nft` ile yükler,
  `:981`–`:982`) ve koruyucusunun zamanlayıcısı bir temizlemeden sonra onu
  30 saniyede bir geri koyar (`internal/sitesandbox/reach.go:993`–`:994`).
  Bunların hiçbiri paneli gerektirmez. Bu arada panelin dönmesini bekleyen:
  yeni bir port verilen bir program tabloya eklenmez ve tablonun dayandığı
  çekirdek ayarlarındaki bir değişiklik izlenmez.
- **Elle kaldırmak için** sunucu sahibi her satırı ayrı ayrı çalıştırır:

  ```
  sudo systemctl disable --now celikpanel-reach-guard.timer
  sudo systemctl disable celikpanel-reach.service
  sudo nft delete table inet celikpanel_reach
  ```

  sonra `/etc/systemd/system/celikpanel-reach.service` dosyasını, yanındaki
  `celikpanel-reach-guard.service` ve `celikpanel-reach-guard.timer`
  dosyalarını, `/usr/lib/celikpanel-sandbox/reach.nft` ve `reach-guard.sh`
  dosyalarını ve `/etc/celikpanel-reach/` klasörünü silebilir.
- **Web sitelerinin posta kuralları** (25 numaralı port her yerde kapalı,
  diğer sunucuların 465 ve 587'si açık) ve koruyucuları alpha.161'deki
  gibidir.
- **Hiçbir yetki değişmez;** bu sunucunun dışında bir web sitesi daha önce
  ulaştığına ulaşır (bulut sağlayıcısının meta veri adresleri dışında).
- **alpha.161 notlarının "Bu sürüm neyi değiştirmez" altındaki maddeleri
  olduğu gibi kalır.**

## alpha.161'e dönmek

- **Başarısız olan bir güncelleme**, yeni panel açılmadan **kendiliğinden
  alpha.161'e döner.** Tablo o zamana kadar yerine konmamıştır: onu yeni
  panel açıldıktan yaklaşık dört dakika sonra panelin adımı yerine koyar
  (`cmd/panel/site_reach.go:53`, `cmd/panel/main.go:1663`'te başlatılır) ve
  bu adım güncelleme kilidini tuttuğu sürece asla çalışmaz
  (`cmd/panel/site_reach.go:305`).
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel geri dönüş yolu sunmaz
  ve sürümün `rollback.sh` dosyası tamamlanmış bir güncellemeyi reddeder.
- **alpha.161, bu sürümün tabloyu yerine koyduğu bir sunucuda yeniden
  çalışsaydı** bunların hiçbirini tanımaz ve olduğu gibi bırakırdı: tablo
  yüklü kalır, açılış birimi onu sunucunun her açılışında yükler, koruyucusu
  bir temizlemeden sonra yeniden yükler ve sahibin dosyası, bu sürümün
  kurallarıyla, hâlâ ondan sonra yüklenir. Var olan siteler daha dar erişimi
  korur ve programları portlarını korur. alpha.161 tabloya yeni hiçbir şey
  koymaz: orada yeni bir port verilen bir program (açılan bir Node.js sitesi,
  kurulan bir uygulama, oluşturulan bir yüklenen program) web sunucusu dahil
  kimseye yanıt vermez, orada oluşturulan bir site de tabloyla sınırlanmaz.
  CelikPanel'in tablo kaydını alpha.161 okumaz ve orada Şu anki sorunlar'da
  bu satırların hiçbiri yoktur.
- **Önceki durumu isteyen bir sunucu sahibi** tabloyu "Bu sürüm neyi
  değiştirmez" altındaki üç satırla kaldırır ve orada adı geçen dosyaları
  silebilir. Bu sürüm yeniden kurulduğunda bu tercihe uyar: Şu anki sorunlar
  tablonun kapalı olduğunu söyler ve Yeniden aç'ı sunar.

## Bilinen sınırlar

- **Ubuntu 24.04'te** (ve systemd'nin BPF desteği olmayan her yerde) bir
  sitenin programı, bu sunucudaki bir hizmetin boş portunu o hizmet yeniden
  başlarken tutabilir; port bırakılana kadar hizmet başlayamaz. Orada bu
  sunucunun programlarından hiçbir şey almaz. Şu anki sorunlar, programları
  kendilerine ait olmayan portları dinleyen bir siteyi adlandırır; portu
  hangi programın tuttuğunu `sudo ss -ltnp` gösterir.
- **Unix soketleri bu tablonun dışındadır:** eskisi gibi dosya kipleri
  belirler.
- **Vekil türünde bir sitenin bir ana makine adına ilettiği istekler** sitenin
  hesabıyla değil, web sunucusuyla yapılır; bu yüzden bu tablo onları
  değerlendirmez.
- **Ortak PHP hizmeti** dağıtımın kendi birimidir ve dağıtımın ona verdiği
  yetenekleri korur; CelikPanel'in bir sitenin kendi birimlerine yazdığı
  sınırlar onu değiştirmez. Yapılan tek denemede trafiği yine tablo
  tarafından değerlendirildi.
- **Bu sunucunun kullandığı DNS çözümleyicisi ürünün kendi DNS sunucusuysa,**
  bir sitenin TCP gerektiren DNS yanıtları başarısız olur.
- **Posta giriş portları web sitelerine açık kalır,** site başına aynı anda
  en çok dört yeni bağlantıyla: bu sunucudaki bir posta kutusunu, internetten
  olduğu gibi, parolası korur.
- **Yerel port aralığının başlangıcı** tablo yazılırken okunur. Sunucu sahibi
  onu düşürdükten sonra, CelikPanel tabloyu yeniden yazana kadar (panel
  çalışırken yaklaşık beş buçuk dakika içinde, Tekrar dene ile hemen) bir
  sitenin programı bazı yerel istemcileri reddedebilir.
- **İlk yükleme başarısız olduğunda,** Tekrar dene'ye ya da panelin bir
  sonraki açılışına kadar hiçbir şey kendiliğinden yeniden denemez; Şu anki
  sorunlar'daki satır bunu söyler.
- **Başarısız olan bir "Yeniden aç"tan sonra** satır, dosya hâlâ kabul
  edilmezken bir sonraki okumada "kapattı" satırına dönebilir.
- **Değiştirilmiş bir dosyanın satırı,** tablo yüklü değilken de
  CelikPanel'in dosyayı olduğu gibi yüklediğini söyler.
- **Birçok portu deneyen bir sitenin satırı,** yalnız programının
  yanıtlarının reddedildiği portları da sayar; reddedilen bir port hakkındaki
  satır, o portun sitenin kendi programının açtığı bir port olduğunu
  söylemez.
- **Şu anki sorunlar site ve port başına bir satır gösterir** (en çok 20,
  sonra kaç tane daha olduğu); ondan fazla port deneyen bir site bunun
  yerine ilk onuyla tek bir satır gösterir.
- **25 numaralı port bloğu** posta göndermenin iki yolunu da adlandırır;
  bu sunucunun hangisini sunduğunu söylemez.
- **Bir portu tutan,** hesabıyla değil türüyle adlandırılır (root, bir
  sistem hizmeti, başka bir web sitesinin programı, başka bir hesabın
  programı).
- **Arch Linux deneyseldir:** bu sürüm orada denenmedi.
- **alpha.161'in bilinen sınırları olduğu gibi kalır**
  ([alpha.161 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.161.tr.md)).

## Laboratuvarda denenenler

9 Aralık 2026'da (02:22–04:10 UTC) bir Debian 13 sunucusu (nft 1.1.3,
systemd 257) ve bir Ubuntu 24.04 sunucusu (nft 1.0.9, systemd 255) sahibin
yolundan 1 dk 17 sn ve 1 dk 26 sn içinde güncellendi; kimsenin oturumu
kapanmadı, hiçbir şey yeniden başlatılmadı (her süreç öncesinde ve
sonrasında aynıydı) ve hiçbir ziyaretçi yanıtı kaybolmadı (deneme boyunca
5.178 sorgu). Tablo her panelin açılışından 4 dk 01 sn sonra kendiliğinden
yerine kondu; bu sürede Şu anki sorunlar'da hiçbir satır çıkmadı. Tablo
temizlemelerden sonra 18 ile 27 saniye içinde geri geldi, dosyası
silindikten 2 dk 42 sn sonra yeniden yazıldı (tablo bu arada yüklü kaldı)
ve bir yeniden başlatmadan 3,93 saniye sonra, her site programından önce
yüklendi.

Bir sitenin kendi PHP hizmetinden, ortak PHP hizmetinden, bir programdan ve
bir zamanlanmış görevden kapalı portlar, başka sitelerin program portları ve
meta veri adresi hemen reddedildi; veritabanları (TCP ve soket üzerinden),
web sunucusu, DNS, 587'den oturum açılarak gönderilen posta ve dış adresler
çalışmayı sürdürdü, bir WordPress kurulumu da çalıştı. Başka bir sitenin
portunu dinleyen bir site hiçbir şey almadı; program Başlat'tan sonra
yeniden yanıt verdi. Sahibin dosyasındaki tam bir kayıt Redis'i yalnız tek
bir siteye açtı; açılamayan portlar için kayıtlar hiçbir şey açmadı. Yeniden
aç tabloyu yükledi ve iki birimi de açtı. Yeni bir site ve silinmesi,
kendisine ait olmayan portları dinleyen bir sitenin ve çekirdek ayarlarının
satırları, okunamayan bir kaydın yeniden kurulması, DNS sunucusunun
adresinde reddedilen TCP üzerinden DNS ve temizlemeler boyunca web
sunucusuna açık kalan bir bağlantı denendi.

- **Laboratuvar son düzeltme turundan önceki derlemede çalıştı.**
  Karşılaştığı şeyler ondan sonra düzeltildi. Son derlemenin denemesi
  (aşağıda) düzeltilmiş yanıtların çoğunu gerçek sunucularda gördü; sitenin
  portunu başka bir program tutarken yapılan barındırma kaydı, reddedilen bir
  satırın son cümlesi ve port 25 bloğunun iki yolu yalnız testlerle
  kanıtlandı. Karşılaştıkları:
  bir ortam değeri reddedildiğinde Türkçe bir müşterinin okuduğu İngilizce bir
  cümle; sitenin portunu başka bir program tutarken yapılan bir barındırma
  kaydının iç hatayla yanıtlanması; bir retin kişiye hiçbir ekranın seçtirmediği
  bir portu seçmesini söylemesi; Tekrar dene'nin sonunun başka bir sitenin
  satırını sayması; tablo yüklüyken panelin kaydı olmadığında "henüz
  sınırlanmadı" denmesi; önbellek satırlarının SSH'nin cümlesini taşıması;
  reddedilen her satırın bir programın yanıtlarıyla ilgili bir cümleyle
  bitmesi; bir uyarının başlığında portunun olmaması; 25 numaralı port
  bloğunun yalnız bu sunucunun 587 numaralı portunu adlandırması.
- **alpha.161'e dönüş orada denenmedi:** laboratuvarda önceki sürümün
  panelini ve yardımcısını bu derlemenin üzerine geri koymanın bir yolu yok
  (güncelleme ekranı yalnız ileri gider; önceki denemeler yalnız bütün
  makinenin daha eski bir anlık görüntüsüne dönerek geri gitti).
- **Ayrıca denenmedi:** portu tabloya yazılamayan çalışan bir program; kendi
  587 numaralı portu olmayan bir sunucu; bir portu adlandıran iki kayıt;
  açılış biriminin yazılmasıyla açılması arasında kesilen bir adım; hâlâ web
  sunucusunun hesabıyla çalışan bir program; 1924'te kayıtlı bir site;
  başarısız olan gerçek bir ilk yükleme (yerine bir yaklaşık deneme
  yapıldı); tablo yazılırken yeniden başlayan DNS sunucusu ve adreslerinin
  24 saatlik saklanması; açık kalan bir veritabanı bağlantısı ve izlenmeyen
  geri döngü; kapsayıcılar, VRF, 500 site, bir bağlantı seli ve gerçek bir
  bulutun meta veri hizmeti; Arch Linux.

**Son derleme 10 Aralık 2026'da denendi** (18:19–19:01 UTC). alpha.161
çalıştıran bir Debian 13 sunucusuna ve bir Ubuntu 24.04 sunucusuna sahibin
yoluyla kuruldu. Güncelleme Debian'da 1 dk 15 sn, Ubuntu'da 1 dk 23 sn sürdü.
Kimsenin oturumu kapanmadı, hiçbir şey yeniden başlatılmadı (her süreç önce
ve sonra aynıydı) ve hiçbir ziyaretçi yanıtı kaybolmadı (her sunucuda 1.524
sorgu). Tablo her panelin açılışından 4 dk 01 sn sonra kendiliğinden yerine
kondu; bu aralıkta Şu anki sorunlar'da hiçbir satır yoktu. "Güncellemeden
önce" bölümünün dediği gibi güncellemeden önce elle yapılan bir sahip
dosyası baytı baytına korundu ve tabloyla birlikte yüklendi. "Güncellemeden
önce" bölümündeki `ss` komutu ortak önbelleğin portunu tutan siteyi buldu;
sonradan elle eklenen bir kayıt da panelin kendi yazmalarından sonra yerinde
kaldı.

İki sunucuda da bir sitenin PHP hizmetinden ve kendi programı olan bir
siteden panelin portları, başka programların portları ve bulutun meta veri
adresi hemen reddedildi; sitenin kendi portu ve veritabanları yanıt verdi.
Şu anki sorunlar ve uyarılar şunlar için Türkçe ve İngilizce okundu: iki kez
verilen bir ortam adı, root'un tuttuğu bir port, ortak önbellek, kaydı
olmadan yüklü bir tablo, sonraki yeniden başlatma için kapatılmış tablo ve
sahibin yukarıdaki üç satırla kaldırdığı tablo. Her biri kimin işlem
yapacağını ve ne yapılacağını söyledi; Tekrar dene ve Yeniden aç her
seferinde tek basışta bitti. Bu kez denenmeyenler: bir yeniden başlatma, bir
temizleme ya da silinen bir dosya ve ardından koruyucunun tabloyu geri
getirmesi (9 Aralık'ta denendi), alpha.161'e dönüş, Arch Linux, sitenin
portunu root tutarken yapılan bir barındırma kaydı, başarısız olan bir
Yeniden aç ve önceki laboratuvarın geri kalanı.

## Kanıt

Şema değişikliği yok: şema 82 kalır (geçiş yok, yeni tablo yok, yeni ayar
yok). Yardımcı tablo kaydını var olan özel durum klasöründe bir dosya olarak
tutar (`sandbox/reach-model.json`); okunamayan bir kayıt kenara alınır ve
sunucudan yeniden kurulur. Yardımcının yanıtlarında ve panelin isteklerinde
yeni isteğe bağlı alanlar var; daha eski bir yardımcı adımın kendisinde
olmadığını yanıtlar ve Şu anki sorunlar tablonun yerine konmadığını söyler.
Risk özetinin özeti değişmez. Sürüm sırası 161 → 162. Sayfanın ilk yükleme
yolu: 361 KiB tavanın 358,30 KiB'ı, sıkıştırılmış 112 KiB tavanın 111,26'sı;
o tavan yükseltilmedi. Hiçbir ekran bölümünün var olan tavanı yükseltilmedi:
Programlar sekmesinin Türkçe sözleri alpha.161'deki 55,75 / 14,375 KiB
tavanın altında durur (55,59 / 14,26 KiB). Yeni sözler, her birinin kendi
tavanı olan altı yeni bölümdedir (ham / sıkıştırılmış): 7 / 2,4, 8,5 / 2,75,
6 / 2,5, 6 / 2,5, 2,75 / 1,375 ve 6,5 / 2,5 KiB.

Bölümlere göre testler:

- Tablonun kuralları, her bağlantı durumunda paket paket:
  `TestReachFlowMatrix`, `TestReachEveryRuleIsPinned`, `TestReachVerdicts`,
  `TestReachRefusalsResetTCP`, `TestReachOwnerAnyNeverOpensClosed`,
  `TestReachOwnerAllowOpensOnlyThree`, `TestReachOwnerListenGivesNothingOnNever`,
  `TestReachClosedPortsOneSource`, `TestReachClosedListAndPanelListen`,
  `TestReachRulesetPinned`, `TestReachSynCookiesAlways`.
- Koruyucu ve birimler: `TestReachGuardLoadsTheTableAgain`,
  `TestReachGuardDoesNothingWhenOff`, `TestReachGuardWithoutNFT`,
  `TestReachGuardTextPinned`, `TestReachGuardUnitAndTimer`, `TestReachUnitText`,
  `TestTheMailGuardHasNoReachLine`.
- Sahibin tercihleri ve yardımcının kaydı: `TestReachTurnedOffByOwner`,
  `TestReachLostRecordKeepsTheOwnersOff`, `TestReachMaskedTurnOnChangesNothing`,
  `TestReachDeletedFileIsNotOff`, `TestReachOwnerChangedFile`,
  `TestReachOwnerFileCreatedPrivate`, `TestReachUnreadableRecordIsRebuilt`,
  `TestReachLoadedButNotRecorded`, `TestReachUnwritableRecordWhileLoaded`.
- Bir program başlamadan ve bir site oluşturulmadan önceki kayıtlar:
  `TestReachEveryProgramStartWritesItsEntry`,
  `TestReachControlStartsWriteTheEntryFirst`,
  `TestCreateSiteReachEntryRightAfterTheAccount`,
  `TestReachNewSiteAccountRefusedOnlyWhileOn`, `TestReachSyncOnePortOneAccount`,
  `TestReachFreedPortGivenToAnotherSite`.
- Şu anki sorunlar: `TestReachProblems`, `TestReachProblemsHaveWordsAndOrder`,
  `TestReachSeenLines`, `TestReachSeenNamesWhatThePortIsAndOffersNothing`,
  `TestReachFailedLoadStaysSaidOverReads`, `TestReachNotInPlaceAfterTheStep`,
  `TestReachAgentWithoutTheStepIsALine`, `TestReachLoadedButNotRecordedIsSaidTruthfully`,
  `TestReachCachePortsAreOwnerOpenable`, `TestSiteReachCard`.
- Kişinin okudukları: `TestAppReachRefusalIsACode`,
  `TestHostingSaveRefusedByReachIsCodedAndThePreviousConfigurationIsInForce`,
  `TestHostingSaveWhileRootHoldsTheRecordedPortIsTheReachRefusal`,
  `TestNodeEnvReasonsAreTheScreens`, `TestNodeEnvRefusalsAreWordedForEveryRole`,
  `TestServiceAppFailedMessageIsTheAdministratorsWhereTheReasonIsWorded`,
  `TestAppAccountMoveNotPutBackIsSaidByItsOwnReason`; ekranlar, İngilizce ve
  Türkçe: `web/tests/reach-r4a.test.mjs`,
  `reach-mail-card-r4a-mounted.test.mjs`, `reach-fix7.test.mjs`,
  `reach-fix8.test.mjs`, `reach-fix9.test.mjs`,
  `service-apps-reach-r4a-mounted.test.mjs` ve
  `remote-state-mounted.test.mjs`.
- Üretilen dosyayı `nft -c -f` (nft 1.1.3) kabul eder; yapılandırma
  matrisi onu desteklenen her sistemin nft'siyle denetler.
