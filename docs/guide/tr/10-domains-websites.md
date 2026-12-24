---
id: domains-websites
title: Alan adları ve web siteleri
roles: [admin, reseller, customer]
topics: [domains#domain-list, domain.overview#overview, domain.site#hosting, domain.programs#programs, domain.security#https]
keywords: [alan adı, domain, web sitesi, yönlendirme, alt alan adı, php sürümü, sertifika, https, ssl, lets encrypt, ad sunucusu, statik, node.js, virüs, clamd, dosya yükleme]
---

Barındırdığınız her şey bir alan adının altında durur: web sitesi, e-postası, veritabanları ve DNS'i. Bu bölüm alan adı eklemeyi, alan adının sayfasını, site ayarlarını ve sertifikayı anlatır.

## Alan adı listesi {#domain-list}

Menüdeki **Alan Adları** sayfası alan adlarınızı türü, disk kullanımı, trafiği ve durumuyla listeler. Sayfasını açmak için alan adını ya da **Yönet** düğmesini seçin. **Siteyi aç** web sitesini açar; **Sil**, adını yazdığınızda alan adını sitesi ve e-postasıyla birlikte kalıcı olarak kaldırır; soru neyin gidip neyin kaldığını listeler. Veritabanları veritabanı sunucusunda kalır ama panelden çıkar; onların da gitmesini istiyorsanız önce onları silin. Silmeden önce yedek alın (bkz. [Yedekler](guide:backups#backups)).

## Alan adı eklemek {#adding}

1. **Alan adı ekle** düğmesine basın.
2. **Alan adı** kutusuna adı `www` olmadan yazın, örneğin `magaza.celikpanel.net`. Alt alan adı da aynı yoldan eklenir: `blog.magaza.celikpanel.net`.
3. **Bu alan adı ne için?** sorusunda **Web sitesi** seçin; alan adı ziyaretçilerini yalnız başka bir adrese gönderecekse **Yönlendirme** seçip **Hedef URL** yazın ve **Yönlendirme tipi** (301 ya da 302) belirleyin; site başka yerde barındırılıyorsa **Yalnız DNS (web sitesi yok)** seçin. Yönlendirme yapan alan adı sonra **Site türü** parçasından web sitesine çevrilebilir.
4. Alan adı bu sunucuyu zaten gösteriyorsa **SSL etkinleştir (Let’s Encrypt)** işaretli kalsın.
5. **Alan adı oluştur** düğmesine basın.

Sertifika istediyseniz pencere bir dakikaya kadar onu bekler. Pencereyi açık bırakın; hiçbir şey iki kez gönderilmez. Sertifika alınamazsa site yine oluşturulur ve HTTPS olmadan çalışır; sertifikayı sonra [Sertifika ve HTTPS](#https) bölümündeki gibi isteyin.

## Genel bakış {#overview}

Alan adının sayfasında tek satırda bölümler vardır: **Genel Bakış**, **Site**, **Uygulamalar**, **Programlar**, **Dosyalar**, **E-posta**, **Veritabanları**, **Alan adı ve DNS**, **Güvenlik**, **Yedekler** ve **Gelişmiş**. Yalnız alan adına ve size uyan bölümleri görürsünüz. Birkaç parçası olan bölüm onları **Bu sayfada** satırında listeler. Planınızda olmayan bölüm kendi yerinde soluk ve kilitli görünür; onu kimin ekleyebileceğini söyler.

Alan adının altındaki satır **Tür**, **PHP sürümü**, **SSL**, **Disk kullanımı** ve bu ayki **Trafik** bilgisini gösterir.

**Genel Bakış**'ta ve **Alan adı ve DNS** bölümünde duran **Bu alan adının bağlantısı** kartı adın bu sunucuyu gösterip göstermediğini söyler. Göstermedikçe burada barındırılan hiçbir şey o ad için cevap vermez. Kart iki yol sunar; değerleri alan adını aldığınız firmada girin:

- **A yolu** DNS'i bu sunucunun ad sunucularına verir. Posta kayıtları ve sertifikalar sizin yerinize yönetilir.
- **B yolu** DNS'i bugünkü sağlayıcınızda bırakır; yalnız gösterilen adres kayıtlarını eklersiniz.

Kayıt firmasındaki bir değişikliğin yayılması birkaç dakikadan birkaç saate kadar sürebilir. Kart 30 dakika boyunca yarım dakikada bir kendiliğinden kontrol eder; **Tekrar kontrol et** hemen kontrol eder. Değişiklik yayılıyor derken kayıtları yeniden değiştirmeyin.

## Site ayarları {#hosting}

**Site** bölümü sitenin ne olduğunu ve ziyaretçilerin ona nasıl ulaştığını toplar:

- **Site türü**: **Proje tipi** olarak **PHP**, **Statik**, **Node.js**, **Vekil** ya da **Yönlendirme** seçip **Uygula** düğmesine basın.
- Aşağıda anlatılan **PHP ayarları** ve planınızda varsa **Yönlendirmeler**.

WordPress gibi hazır uygulamalar **Site**'nin hemen ardındaki **Uygulamalar** bölümündedir (bkz. [Uygulamalar](guide:apps-wordpress#catalogue)). Yüklediğiniz program ve yapay zekâ ve otomasyon uygulamaları **Programlar** bölümündedir (bkz. [Programlar](#programs)).

**Alan adı ve DNS** bölümünün **Adlar** parçası **Belge kök dizini**, **www'ye yönlendir** ve aynı siteyi gösteren ek adlar için **Alan adı takma adları** ayarlarını tutar. Belge kök dizini FTP, SFTP ve SSH girişlerinizin gördüğü biçimde gösterilir, örneğin `/example.com/public_html`. Bu klasör siteye aittir ve değişmez. **Korumalı klasörler** **Güvenlik** bölümündedir.

### PHP sürümü {#php}

Yeni web sitesi statik başlar. PHP çalıştırmak için **Site** bölümünün **Site türü** parçasında **PHP** seçin, bir sürüm belirleyin ve **Uygula** düğmesine basın. Sürümü sonra değiştirmek için aynı bölümdeki **PHP ayarları** parçasına gidin, **PHP sürümü** listesinden seçin ve **Uygula** düğmesine basın. Listede yalnız sunucuda kurulu sürümler görünür; **PHP-FPM** yoksa yönetici onu **Bileşenler** sayfasından kurar.

## Programlar {#programs}

**Programlar** bölümü, planınız program ya da yapay zekâ uygulaması içeriyorsa veya sitede zaten biri çalışıyorsa görünür. Kendi derlediğiniz bir program ya da bir Python web uygulaması için **Programlar ve Python uygulamaları** ile **Yapay zekâ ve otomasyon** parçalarını tutar (bkz. [Yapay zekâ ve otomasyon uygulamaları](guide:ai-apps#ai-apps)). Program ya da uygulama alan adına HTTPS ile hizmet verir; kaldırıldığında site önceki türüne döner. Bir alan adında aynı anda bunlardan yalnız biri çalışır, Node.js sitesinde hiçbiri çalışmaz; bu yüzden bölüm orada yalnız sitenin zaten çalıştırdığını gösterir ya da hiç görünmez.

## Yüklenen dosyaları virüse karşı taratmak {#program-scan}

Ziyaretçilerden dosya alan bir program, bu dosyaları sunucunun virüs tarayıcısına sorabilir. Programın altındaki **Bu program yüklenen dosyaları virüse karşı taratabilsin** kutusunu işaretleyip **Kaydet** düğmesine basın; Node.js sitesinde kutu ortam değişkenlerinin altındadır. Siz açana kadar kapalıdır. Kaydedince çalışan program yeniden başlatılır.

Soruyu programın kendisi sorar ve virüslü dosyaya ne olacağına kendisi karar verir. Panel ona tarayıcının adresini `CLAMD_SOCKET` değişkeninde verir; bu değişkeni kendiniz ayarladıysanız sizinki kalır. Adres clamd protokolünü konuşur (çoğu dilde hazır kitaplığı vardır): `PING`, `VERSION` ve en çok 25 MB'lık dosyalarla `INSTREAM`. Programınız yanıt bir hata olduğunda ne yapacağını da bilmelidir; çünkü sunucuda tarayıcı olmayabilir ya da tarayıcı o anda başlıyor olabilir.

- İzin, sitenin hesabıyla çalışan her şey için geçerlidir: programı, PHP'si ve zamanlanmış görevleri. Başka siteler bu izni kullanamaz.
- Programı yeniden kurduğunuzda izin kalır, site silinince gider. Sitenin bir yedeğini geri yüklemek izni değiştirmez; yeni oluşturulan bir sitede kapalı başlar.
- İzin yoksa sunucu programın bağlantısını reddeder (“permission denied”) ve dosya denetlenmez. Programınız bunu ve `ERROR` ile biten her yanıtı “denetlenmedi” saymalı, hiçbir zaman “temiz” saymamalıdır.
- Sunucuda virüs tarayıcısı yoksa sayfa bunu söyler. Program normal çalışır; yönetici ClamAV'ı kurduğunda tarama kendiliğinden geçerli olur.

## Sertifika ve HTTPS {#https}

**Güvenlik** bölümünü açın; ilk parçası **Sertifika (HTTPS)**:

1. **Ücretsiz sertifika (ACME)** sekmesinde **E-posta adresi** bilgisini kontrol edin; **Otomatik yenilemeyi aç** açık kalsın.
2. **Sertifika al** düğmesine basın.

Sertifika sağlayıcısı alan adına bu sunucuda ulaşabilmelidir; önce **Bu alan adının bağlantısı** kartındaki adımı bitirin. Ücretsiz sertifika kendiliğinden yenilenir. Satın aldığınız bir sertifika için **Özel sertifika** sekmesinde **Sertifika (PEM)** ve **Özel anahtar (PEM)** alanlarını doldurup **Sertifika yükle** düğmesine basın.

**HTTPS zorla** her ziyaretçiyi `https://` adresine gönderir. **HSTS aç** seçeneğini yalnız HTTPS kalıcı olarak çalışıyorsa açın.

**SSL** satırı **Yapılandırıldı — ilgilenmeniz gerekiyor** diyorsa sertifika vardır ama web sunucusu ya da posta sunucusu onu henüz kullanmıyordur. **Güvenlik** bölümünü açıp **Etkinleştirmeyi yeniden dene** düğmesine basın.
