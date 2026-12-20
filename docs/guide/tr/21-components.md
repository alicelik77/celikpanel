---
id: components
title: Bileşenler: yazılım kurmak ve sunmak
roles: [admin]
topics: [components]
keywords: [kurulum, kaldırma, php, node.js, sürümler, hazır paket, depo, nginx, mariadb, postgresql]
---

**Bileşenler**, sunucudaki servisleri, PHP ve Node.js gibi çalışma ortamlarını ve panelin veritabanı aracı CelikDBManager gibi araçları listeler. Yazılımlar işletim sisteminin kendi paketlerinden gelir; CelikDBManager ise CelikPanel'in kendisiyle gelir ve onun için hiçbir şey indirilmez.

## Tek liste {#views}

Sunucunun sunduğu her bileşen kendi bölümünde listelenir; kurulu olanlar önce gelir. Kurulu satır durumunu **Başlat**, **Durdur**, **Yeniden başlat**, **Onar ve başlat** ve **Yönet** düğmeleriyle gösterir. **Kurulu değil** yazan satırda **Kur** düğmesi vardır ya da satır neden burada kurulamadığını tek satırda söyler; örneğin Apache'nin yanında **Nginx ile çakışır** yazar. Postfix ve Dovecot gibi posta motorları, e-posta bölümünün başındaki posta kurulumuyla kurulur: satırlarında **Posta kurulumuyla kur** yazar. DNS motorları DNS sayfasında seçilir.

İlk ziyarette her bölüm açıktır. **Tümünü kapat**, **Tümünü aç** ya da bölümün kendi başlığı bölümleri kapatır ve açar; bu tarayıcı neyi katladığınızı hatırlar. Arama her bileşeni bulur. **Yeniden tara**, örneğin bir şeyi kendiniz kurduktan sonra, sunucuyu baştan okur.

Başka bir sayfa Fail2ban, ClamAV, vsftpd, Python, Node.js ya da WireGuard gibi bir bileşenin eksik olduğunu söylediğinde, oradaki **Kur** bağlantısı o bileşenin kurulum penceresini burada açar. Siz onaylamadan hiçbir şey başlamaz.

## Kurmak ve kaldırmak {#install}

**Kur**, hiçbir şey değişmeden önce bileşenin neye ihtiyaç duyduğunu **Gerekenler** altında gösterir: her gereksinim **Kurulu**, önce onunla birlikte kurulacak ya da nedeni ve nerede yapıldığıyla eksik (örneğin posta motorları posta kurulumuyla gelir). Burada kurulabilen eksikler, örneğin Roundcube için Nginx ve PHP-FPM, aynı işlemde önce kurulur; bir adım başarısız olursa ondan önce kurulanlar kalır. Roundcube hangi kurulu PHP sürümüyle çalışacağını burada seçer. Kurulduktan sonra panel web postasına kendisi bir adres verir: panelde kaydedilmiş posta ana makine adı, yoksa `webmail.` ve panelin kendisine ait olduğunu bildiği bir alan adı. Roundcube sayfası neyi beklediğini (DNS, sertifika ya da sizin yapmanız gereken bir şey, eklenecek kayıtla birlikte) söyler ve **Adresi değiştir…** ile **Adresi kaldır…** düğmelerini tutar; sizi beklediği yerde **Web postasını adressiz bırak** düğmesini de sunar. Kaldırdığınız adres ya da adressiz bıraktığınız web postası kendiliğinden yeniden adres almaz. phpMyAdmin ve phpPgAdmin artık yeni kurulmaz: satırlarında yerlerini CelikDBManager'ın aldığı yazar. Hâlâ kurulu olan biri önceki gibi çalışır, burada yönetilir ve kaldırılır. Paket adları listelenmez; pencere yalnız bir depo değişikliği için onayınızı ister ve depoyu adlandırır (örneğin PostgreSQL (PGDG)).

**Kaldır** tek bir soru sorar: bu bileşene ne ihtiyaç duyuyor? Pencere üç bölümde yanıtlar:

- **Önce taşınması ya da kaldırılması gerekenler**: siteler, veritabanları, posta kutuları, uygulamalar, sertifikalar, VPN eşleri, karantinadaki dosyalar, panel güvenlik duvarı ya da kendisi kullanılan başka bir bileşen. Her birinin, taşıyacağınız ya da kaldıracağınız yere bağlantısı vardır. Liste boşalana dek kaldırma reddedilir.
- **Birlikte kaldırılacaklar**: başka hiçbir şeyin kullanmadığı ve onsuz çalışamayan küçük bileşenler, örneğin PostgreSQL ile phpPgAdmin. İşaretli gelirler; sunucu önce onları, sonra bileşeni tek işlemde kaldırır ve sayfayı kapatsanız da işlem sürer. İşareti kaldırırsanız bileşen kaldırılamaz.
- **Neler durur**: örneğin Roundcube gidince web postası. Posta çalışmaya devam eder.

Kaldırılan bileşeni ya da sürümü sunan planlar ve hesaplar o kaydı kaybeder. Bir veritabanı motorunu kaldırmak verisini silmez.

**Hazır paketler**, **Temel Posta** ya da **Nginx + PHP-FPM** gibi birkaç bileşeni art arda kurar. Henüz hiçbir parçası kurulu olmayan paket **Kur** der; parçalarından bazıları kurulu olan paket neyi ekleyeceğini **Ekle:** sözünden sonra adıyla söyler. **MariaDB + CelikDBManager** ve **PostgreSQL + CelikDBManager** veritabanı motorunu kurar, sonra 1925 portunu dinleyen CelikDBManager'ı çalıştırır. Bir adım başarısız olursa **Devam et** yalnız eksik kalanları kurar; hiçbir şey kaldırılmaz.

## Sürümler {#versions}

PHP ve Node.js'in birkaç sürümü yan yana durur; her site kendi sürümünü seçer. Satırdaki **Sürümler** ile **Sürüm kur** ya da **Sürümü kaldır**. phpMyAdmin gibi araçlar bir sürümde çalışıyorsa panel önce onları taşımayı önerir.

Sistemin sunmadığı PHP ya da PostgreSQL sürümleri için üreticinin deposu, yalnız o bileşene sınırlı olarak **Sınırlama ve güncellemeleriyle aç** ile eklenebilir. Sonradan kapatmak hiçbir şeyi kaldırmaz.

## Yazılım sunmak {#offering}

Kurmak, yazılımı kimseye vermez. Müşteri bir sürümü ya da programı ancak siz sunduğunuzda ve planı içerdiğinde kullanır:

- PHP ve Node.js sayfalarındaki **Müşterilere sunulan**: her sürümü ayrı işaretleyin. Birini gizlemek çalışan hiçbir siteyi değiştirmez.
- **Kullanıcılar** sayfasının **Sunulanlar** sekmesi: bütün izinler, programlar ve uygulamalar. Bkz. [Planlar ve haklar](guide:plans-rights#offered).

Ayrı bir geliştirici araç kutusu henüz yok; geliştiriciler PHP ve Node.js sürümlerini, planları içeriyorsa SSH'yi kullanır.

## İleti içinde arama {#mail-search}

**İleti içinde arama** açıkken posta sunucusu her iletinin metninin dizinini tutar; böylece büyük bir posta kutusunda arama her posta programında ve web postasında hemen yanıt verir. Yeni bir sunucu bunu posta kurulumuyla birlikte alır. Postası zaten olan bir sunucuda **Bileşenler**'den posta sunucusunun sayfasını açın ve **İleti içinde arama** bölümünde **Aç**'a basın: panel eksikse dizinin paketini kurar, posta sunucusunun arama ayarlarını yazar ve onu yeniden yükler. Bir güncelleme bunu asla kendiliğinden açmaz.

Posta kutularında zaten olan posta sonra arka planda, her seferinde bir kutu, en düşük öncelikle dizine eklenir; bölüm ne kadar ilerlediğini gösterir, örneğin `12 / 40 posta kutusu`. **Durdur** bekletir, **Sürdür** kaldığı yerden devam eder; yeniden başlatmadan sonra da. Henüz dizine eklenmemiş bir posta kutusu da her şeyi bulur, yalnız yavaş. Yeni posta geldiğinde ya da ilk aranışında dizine eklenir; her posta kutusuna günde bir kez ve başka bir sunucudan kopyalamadan sonra yeniden bakılır.

- Dizin, postanın diskteki boyutunun yaklaşık altıda biri kadar yer tutar; ekler okunmaz, yalnız iletilerin metni. Posta kutusunun boyut sınırına sayılmaz.
- Bütün sözcükler ve başka biçimleri bulunur (varsayılan İngilizce; sistemde dil verisi varsa Türkçe de); bir sözcüğün içindeki parçalar bulunmaz.
- Postanın tutulduğu diskte 2 GB kaldığında dizinleme durur; yer açın, sonra **Sürdür**'e basın.
- **Kapat** önce sorar. Aramalar sonra yeniden iletileri okur, her posta kutusunun dizin dosyaları silinir ve hiçbir iletiye dokunulmaz. Paket kurulu kalır.
- Sistem dizin için paket sunmuyorsa ya da onu posta sunucusundan farklı bir sürümle sunuyorsa bölüm bunu söyler ve hiçbir şey değiştirilmez; ikinci durumda önce sunucunun bekleyen güncellemelerini kurun.

## Bir şey ters gittiğinde {#problems}

Duran bir servis kendi satırında ve ana sayfada **İlgi istiyor** altında görünür. **Onar ve başlat** onu onarıp başlatmayı dener. Başarısız bir kurulum ya da değişiklik neyin denendiğini ve şimdi neyin yerinde olduğunu söyler.
