---
id: mail
title: E-posta ve web postası
roles: [admin, reseller, customer]
topics: [domain.mail#mailboxes]
keywords: [e-posta, posta kutusu, kota, dolu, yönlendirme, yönlendirici, web postası, webmail, roundcube, imap, smtp, outlook, thunderbird, otomatik yanıt, catch-all, virüs, ek]
---

Posta kutuları bir alan adına aittir. Alan adını, sonra **E-posta** bölümünü açın. Bölüm, sunucuda posta hizmeti varsa görünür. Planınız e-postayı kapsamıyorsa soluk görünür ve kimin ekleyebileceğini söyler.

## Posta kutuları {#mailboxes}

**Hesaplar** sekmesinde **Adres oluştur** düğmesine basın:

1. `@` işaretinden önceki kısmı **Kullanıcı adı** olarak yazın.
2. Bir **Parola** belirleyin.
3. Posta kutusunun boyutunu **En büyük boyut** alanına GB olarak yazın; 1 GB ile başlar. **Sınır yok** seçilirse kutu, sunucunun diski dolana kadar büyüyebilir.
4. **Oluştur** düğmesine basın.

Her satır posta kutusunun **Kullanılan** ve **En büyük boyut** bilgisini gösterir. Yanındaki düğmelerle parolayı değiştirir (en az 8 karakter), **En büyük boyutu değiştir** ile boyutu ayarlar, otomatik yanıt ayarlar ya da posta kutusunu silersiniz.

## Posta kutusu dolunca {#full}

- **%90** dolulukta posta kutusuna Türkçe ve İngilizce tek bir uyarı iletisi gelir.
- **%100** dolulukta yeni postalar reddedilir; gönderen "posta kutusu dolu" iadesi alır. Kutudaki hiçbir ileti kaybolmaz.

Kim yapar: posta kutusunun sahibi eski iletileri siler ya da siz **En büyük boyutu değiştir** ile boyutu büyütürsünüz. Posta hemen yeniden kabul edilir. Bunu posta sunucusunun kendisi yapar; panel dururken de çalışır.

E-posta bölümü Dovecot kota eklentisinin etkin olmadığını söylüyorsa boyutlar kayıtlıdır ama henüz uygulanmaz; eklentiyi yönetici açar.

## Yönlendirme {#forwarding}

**Yönlendirme** sekmesinde **Yönlendirici ekle** düğmesine basın, **Yönlendirilen adres** alanına adresi, **Şunlara yönlendir** alanına bir ya da birkaç adres yazın (her satıra bir tane, ya da boşluk, virgül veya noktalı virgülle ayırarak; bir liste de yapıştırabilirsiniz) ve **Kaydet** düğmesine basın. Kaydetmeden önce form, postanın nereye gideceğini bir cümleyle söyler. Bir adres en çok 20 adrese yönlendirilebilir. Sonradan adres eklemek ya da çıkarmak için satırındaki **Değiştir…** düğmesine basın.

Yönlendirilen adres aynı zamanda bir posta kutusuysa **Posta kutusunda da kalsın** işaretlidir: posta kutuda kalır ve ayrıca öteki adreslere de gider. İşareti kaldırırsanız posta kutusuna artık posta düşmez; form bunu kaydetmeden önce söyler. Posta kutusunun **Diğer** menüsündeki **Yönlendir…** aynı formu o kutu için açar; kutunun satırı da postasının nereye yönlendirildiğini söyler. Bir posta kutusu silinince yönlendirmesi kalır: yönlendirmeyi silene kadar postası öteki adreslere gitmeye devam eder.

**Ayarlar** sekmesindeki **Catch-all adresi**, alan adınızda olmayan bir ada gelen her iletiyi tek bir posta kutusuna teslim eder. Spam de toplar.

## Otomatik yanıt {#autoreply}

Posta kutusunun otomatik yanıt düğmesini açın, **Otomatik yanıt gönder** kutusunu işaretleyin, **Konu** ve **İleti** yazın; isterseniz **İlk gün** ve **Son gün** seçin ve **Yanıtı kaydet** düğmesine basın. Yanıtı posta sunucusu kendisi gönderir; aynı gönderene belirlediğiniz gün sayısında en çok bir kez yanıt gider, posta listelerine hiç gitmez.

## Web postası {#webmail}

E-posta bölümündeki **Web posta** kutusunda **Webmail’i Aç** düğmesi vardır. Tam e-posta adresi ve posta kutusunun parolasıyla giriş yapın; panel hesabı gerekmez. Web postasının bu sunucuda henüz kullanılamadığı yazıyorsa yönetici Roundcube'u kurar. Panel sonra web postasına kendisi bir adres verir, örneğin `mail.magaza.celikpanel.net`; yönetici bu adresi değiştirebilir.

## Posta programı ayarları {#mail-programs}

**Ayarlar** sekmesindeki **Posta istemcisi kurulumu** Thunderbird, Outlook, Apple Mail ya da telefon için gerekenleri gösterir. `magaza.celikpanel.net` için değerler:

| | Sunucu | Port | Güvenlik |
|---|---|---|---|
| Gelen (IMAP) | `mail.magaza.celikpanel.net` | 993 | SSL/TLS |
| Gelen (POP3) | `mail.magaza.celikpanel.net` | 995 | SSL/TLS |
| Giden (SMTP) | `mail.magaza.celikpanel.net` | 587 | STARTTLS |

**Kullanıcı adı** her zaman tam e-posta adresidir, örneğin `bilgi@magaza.celikpanel.net`; parola posta kutusunun parolasıdır. Giden sunucu da aynı girişi ister.

## Spam'e düşen postalar {#authentication}

**Kimlik doğrulama** sekmesi SPF, DKIM ve DMARC kayıtlarını gösterir; bunlar postanızın gerçek olduğunu kanıtlar. DNS bu sunucudan sunuluyorsa sizin için yayımlanır. Başka bir sağlayıcıdaysa gösterilen kayıtları kopyalayıp oraya ekleyin.

Aynı sekmedeki **Teslim edilebilirlik sağlığı**, postanın çıktığı her sunucu adresini, IPv4 ve IPv6'yı ayrı ayrı denetler. Adresin ters adı posta sunucusunun adı olmalı, o ad da adrese geri götürmelidir; yoksa Gmail o adresten gönderilen postayı reddeder. Kart hangi adresin yanlış olduğunu, şimdi ne yazdığını ve ne olması gerektiğini söyler:

- **Ters ad:** yalnız barındırma sağlayıcısı değiştirebilir. Adresi ve adı karttan kopyalayıp sağlayıcının panelinde ayarlayın. Bazı sağlayıcılar adı ancak o ad adrese götürünce kabul eder: önce eksik kayıt, sonra ters ad.
- **Eksik AAAA kaydı:** sunucu kurulumunun hazırladığı DNS bölgesinde CelikPanel bu kaydı bir kez kendisi ekler; silerseniz geri koymaz. Bölge bu sunucuda ama kayıt hâlâ eksikse yönetici **AAAA kaydını ekle** düğmesine basar; DNS başka yerdeyse kaydı kopyalayıp DNS'i yönettiğiniz yerde ekleyin. Var olan bir kayıt değiştirilmez.

## Virüslü postalar {#viruses}

Sunucuda antivirüs varsa gelen, giden ve posta kutuları arasındaki her ileti ekleriyle birlikte taranır; açılıp kapatılacak bir ayarı yoktur. Virüslü ileti kabul edilmez:

- size gönderilen virüslü iletiyi karşı taraf teslim edemez, posta kutunuza düşmez;
- siz virüslü bir dosya gönderirseniz posta programınız sunucunun iletiyi reddettiğini söyler;
- siteniz de postasını bir posta kutusunun parolasıyla gönderir (587 ya da 465 numaralı port); virüslü iletide siteye, sunucunun iletiyi reddettiği bildirilir;
- otomatik yanıt gibi sunucunun kendi oluşturduğu posta virüs taşıyorsa teslim edilmez ve teslim sorgusunda **Düşürüldü** olarak görünür.

Parolayla korunan arşivlerin içi taranamaz. Beklemediğiniz bir eki, tanıdığınız birinden gelse bile açmayın.

## Postayı başka bir sağlayıcıdan kopyalamak {#copy}

Postanız hâlâ başka bir sağlayıcıdaysa bu sunucu, oradaki her posta kutusunun iletilerini buradaki aynı adresin posta kutusuna kopyalayabilir. Eski sunucu yalnızca okunur: orada hiçbir şey silinmez, değiştirilmez, iletiler okundu olarak bile işaretlenmez. Her posta kutusunun eski sağlayıcıdaki parolası gerekir.

1. **Hesaplar** sekmesinde **Postayı başka sunucudan kopyala…** düğmesine basın.
2. **Eski sağlayıcının posta sunucusu adı** alanına, sağlayıcının posta ayarlarında yazdığı adı yazın, örneğin `imap.example.com`, sonra **İleri** düğmesine basın. 993 numaralı port kullanılır.
3. Alan adının her posta kutusu için bir satır vardır. **Eski sunucudaki parola** alanını doldurun. **Posta kutusu ekle**, burada henüz olmayan bir adres ekler; **Satırları yapıştır** her satırda bir `adres parola` olmak üzere birçoğunu birden alır ve yapıştırılan metni saklamaz.
4. **Denetle** düğmesine basın. Her satır, eski sunucunun girişi kabul edip etmediğini, kaç klasör ve ileti bulunduğunu ve bunların buradaki posta kutusuna sığıp sığmadığını söyler. Buradaki bir posta kutusuna başka bir yolla gelmiş (bu araçla kopyalanmamış) posta tanınmaz ve iki kez görünebilir.
5. Pencere, burada önce oluşturacağı posta kutularını adlarıyla gösterir; bunlar aynı parolayla oluşturulur. **Başlamadan önce** kısmını okuyun, sonra **Kopyalamayı başlat** düğmesine basın.

Pencereyi ya da tarayıcıyı kapatabilirsiniz: kopyalama sürer, aynı anda iki posta kutusu kopyalanır ve E-posta bölümü ne kadarının bittiğini gösterir. **Durdur** kopyalamayı bitirir; kopyalanmış olan kalır. Kopyalama sürerken eski sunucuya gelen posta bir sonraki kopyalamayı bekleyebilir.

İlk kopyada burada hiçbir şey silinmez. Yeniden kopyalama, kutuyu eski sunucudaki haline göre günceller: son kopyadan beri eski sunucuda silinen iletiler burada da silinir. Buraya doğrudan gelen iletilere ve burada yaptıklarınıza (okuma, klasöre koyma, silme) dokunulmaz: burada sildiğiniz bir ileti silinmiş kalır. Yeniden kopyalama silme de yaptığı için pencere, daha önce kopyalanan posta kutularını adlarıyla gösterir ve başlamadan önce **Anladım, yeniden kopyala** ile onaylamanızı ister; sunucu bu yanıt olmadan böyle bir posta kutusunu başlatmaz.

:::warning
Son kopyalama bitene kadar eski posta kutusunu "kopyalandı" diye boşaltmayın: yeniden kopyalama o iletileri burada da siler.
:::

Sonra:

1. Alan adının DNS'ini (MX kaydını) bu sunucuya çevirin. Yeni postalar artık buraya gelir.
2. Birkaç gün sonra **Yeniden kopyala** düğmesine basın. Yalnızca arada eski sunucuya gelenler kopyalanır: bu aracın daha önce kopyaladığı posta yeniden kopyalanmaz, o zamandan beri orada silinenler burada da silinir. Pencere sorduğunda onaylayın. Parolalar saklanmadığı için yeniden sorulur.
3. Eski hesabı kapatmadan önce iki hafta daha tutun.

Bir satır devam edemezse nedenini ve kimin işlem yapacağını söyler. Yanlış parolayı ya da başka adlara verilmiş bir sertifikayı siz düzeltirsiniz; küçük kalan posta kutusuna daha büyük bir boyut verilir; yarıda kalan kopyalama yeniden başlatılır ve kaldığı yerden sürer.

## Postaların gecelik kopyaları {#copies}

Her posta kutusu her gece kendiliğinden kopyalanır ve silinen bir ileti geri getirilebilir: bakınız [Postaların gecelik kopyaları](guide:mail-backups#nightly).
