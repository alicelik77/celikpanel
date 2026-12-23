---
id: mail
title: E-posta ve web postası
roles: [admin, reseller, customer]
topics: [domain.mail#mailboxes, mail-backups#nightly]
keywords: [e-posta, posta kutusu, kota, dolu, yönlendirme, yönlendirici, web postası, webmail, roundcube, imap, smtp, outlook, thunderbird, otomatik yanıt, catch-all, yedek, gecelik kopya, silinen ileti]
---

Posta kutuları bir alan adına aittir. Alan adını, sonra **E-posta** bölümünü açın. Bölüm, sunucuda posta hizmeti varsa görünür. Planınız e-postayı kapsamıyorsa soluk görünür ve kimin ekleyebileceğini söyler.

## Posta kutuları {#mailboxes}

**Hesaplar** sekmesinde **Adres oluştur** düğmesine basın:

1. `@` işaretinden önceki kısmı **Kullanıcı adı** olarak yazın.
2. Bir **Parola** belirleyin.
3. Posta kutusunun boyutunu **Kota (MB)** olarak girin. 1024 ile başlar.
4. **Oluştur** düğmesine basın.

Her satır posta kutusunun **Kullanım** ve **Kota** bilgisini gösterir. Yanındaki düğmelerle parolayı değiştirir (en az 8 karakter), **Kotayı düzenle** ile boyutu değiştirir, otomatik yanıt ayarlar ya da posta kutusunu silersiniz.

## Posta kutusu dolunca {#full}

- **%90** dolulukta posta kutusuna Türkçe ve İngilizce tek bir uyarı iletisi gelir.
- **%100** dolulukta yeni postalar reddedilir; gönderen "posta kutusu dolu" iadesi alır. Kutudaki hiçbir ileti kaybolmaz.

Kim yapar: posta kutusunun sahibi eski iletileri siler ya da siz **Kotayı düzenle** ile boyutu büyütürsünüz. Posta hemen yeniden kabul edilir. Bunu posta sunucusunun kendisi yapar; panel dururken de çalışır.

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

## Postaların gecelik kopyaları {#nightly}

Her posta kutusu, sunucu saatiyle 02.30 dolayından başlayarak her gece bir kez, sırayla ve kendiliğinden kopyalanır. Açmanız gereken bir şey yoktur. Son 14 gece saklanır; yönetici Sunucu menüsündeki **Posta yedekleri** sayfasında 3 ile 60 arasında bir sayı seçebilir. Kopya alınırken posta gelmeye devam eder.

:::warning
Kopyalar postalarla aynı sunucuda, aynı diskte durur. Yanlışlıkla silinen bir ileti içindir. Disk kaybolursa postalar da bu kopyalar da birlikte kaybolur.
:::

Bir kopyada bütün klasörlerdeki bütün iletiler, süzgeçler, kutunun buradaki ayarları (özet olarak parola, boyut, yönlendirme, otomatik yanıt) ve web postası kuruluysa oradaki kişiler ile ayarlar bulunur. Kopyalar paketin alanından sayılmaz. Kutuda duran bir ileti ikinci kez yer kaplamaz; silinen bir iletinin yeri, onu tutan son kopya silinince boşalır.

Alan adının **Posta** bölümündeki **Posta yedekleri** sekmesi her kutu için kaç kopya olduğunu, en yenisini, en eskisini ve kapladıkları yeri gösterir. **Şimdi yedekle**, alan adının bütün kutularından hemen bir kopya daha alır. Böyle alınanların en yeni üçü gecelerin yanında saklanır. Böyle kopyalanan bir kutu, düğmeyle bir saat sonra yeniden kopyalanabilir.

Bir kutu kopyalanamadıysa satırı nedenini, kimin ne yapacağını ve ne zaman yeniden deneneceğini söyler; önceki kopyalar durur. Diskte 2 GB'den az boş yer varsa ya da dosya numarası neredeyse kalmadıysa kopya alınmaz, çünkü posta durur: önce en eski kopyalar silinir, her kutunun en yeni üçü kalır. Diske her saat bakılır. Bu yetmezse yönetici, disk dolmak üzereyken **Posta yedekleri** sayfasında **En yenisi dışındaki kopyaları sil…** düğmesini bulur. Bir kopya tuttuğu sürece posta silmek tek başına yer açmaz.

Bir kutu ya da alan adı silinince gecelik kopyaları da postası gibi 30 gün saklanır; **Bakım** sayfasındaki **Silmelerden kalanlar** listesindedir.

Sunucunun yöneticisinin bir iletiyi kopyadan nasıl çıkaracağı [Sunucuyu CelikPanel'siz yönetmek](guide:without-panel#mail-copies) bölümünde yazar.
