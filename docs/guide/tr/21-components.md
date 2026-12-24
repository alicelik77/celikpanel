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

PHP ve Node.js'in birkaç sürümü yan yana durur; her site kendi sürümünü seçer. Satırdaki **Sürümler** altında kurmak için bir sürümü, birini kaldırmak için **Sürümü kaldır** düğmesini seçin. phpMyAdmin gibi araçlar bir sürümde çalışıyorsa panel önce onları taşımayı önerir.

Sistemin sunmadığı PHP ya da PostgreSQL sürümleri için üreticinin deposu, yalnız o bileşene sınırlı olarak **Sınırlama ve güncellemeleriyle aç** ile eklenebilir. Sonradan kapatmak hiçbir şeyi kaldırmaz.

## Yazılım sunmak {#offering}

Kurmak, yazılımı kimseye vermez. Müşteri bir sürümü ya da programı ancak siz sunduğunuzda ve planı içerdiğinde kullanır:

- PHP ve Node.js sayfalarındaki **Müşterilere sunulan**: her sürümü ayrı işaretleyin. Birini gizlemek çalışan hiçbir siteyi değiştirmez.
- **Kullanıcılar** sayfasının **Sunulanlar** sekmesi: bütün izinler, programlar ve uygulamalar. Bkz. [Planlar ve haklar](guide:plans-rights#offered).

Ayrı bir geliştirici araç kutusu henüz yok; geliştiriciler PHP ve Node.js sürümlerini, planları içeriyorsa SSH'yi kullanır.

## İleti içinde arama {#mail-search}

**İleti içinde arama** açıkken posta sunucusu her iletinin metninin dizinini tutar; böylece büyük bir posta kutusunda arama her posta programında ve web postasında hemen yanıt verir. Yeni bir sunucu bunu posta kurulumuyla birlikte alır. Postası zaten olan bir sunucuda **Bileşenler**'den posta sunucusunun sayfasını açın ve **İleti içinde arama** bölümünde **Aç**'a basın. Bir güncelleme bunu asla kendiliğinden açmaz.

Açma iki bölümde olur: önce dizin kurulur, sonra arama açılır. Panel önce posta sunucusunun arama ayarlarını kapalı biçimiyle yazar, sonra eksikse dizinin paketini kurar. Paketin kurulması posta sunucusunu yeniden başlatabilir: posta programlarının bağlantısı bir an kopar ve kendiliğinden yeniden bağlanır. Posta kutularında zaten olan posta sonra arka planda, her seferinde bir kutu, en düşük öncelikle dizine eklenir; bölüm ne kadar ilerlediğini gösterir, örneğin **Hazırlanıyor: 12 / 40 posta kutusu**. Bu sırada aramalar eskisi gibi çalışır: iletileri okur. Bütün posta kutuları bitince panel ayarları açar; posta sunucusu onları denetler ve yeniden yükler. Posta sunucusu kabul etmezse ayarlar kapalı kalır, posta eskisi gibi çalışır ve bölüm nedenini söyler. **Durdur** hazırlığı bekletir, **Sürdür** kaldığı yerden devam eder; yeniden başlatmadan sonra da.

Açıldıktan sonra:

- Posta sunucusu üzerinden kaydedilen posta (örneğin Gönderilenler'e) hemen dizine eklenir. Posta sunucusunun teslim ettiği posta ilk aranışında dizine eklenir; her posta kutusuna günde bir kez ve başka bir sunucudan her kopyalamadan sonra yeniden bakılır.
- Bir posta kutusunun dizinini iki dakikadan uzun beklemesi gereken bir arama (örneğin büyük bir kopyalamadan hemen sonra), dizinleme sürerken posta programında sonuç vermez; biraz sonra yeniden denemek işe yarar.
- Bütün sözcükler ve başları bulunur, bir sözcüğün başka biçimleri de bulunur (varsayılan İngilizce; sistemde dil verisi varsa Türkçe de: ödeme, ödemeler'i de bulur). Bir sözcüğün ortasından bir parça, örneğin bir sipariş numarasının bir kısmı, bulunmaz.
- Bir iletinin metninin ilk 512 KB'ı dizine eklenir (uzun bir kitap kadar); daha uzun bir iletinin geri kalanı eklenmez, kutunun öteki iletileri eklenir. Ekler okunmaz.
- Dizine eklenemeyen bir posta kutusu bölümde sayılır ve bir sonraki günlük bakışta yeniden denenir.

Boyutlar ve disk:

- Dizin genellikle postanın metninin yaklaşık beşte biri kadar yer tutar (ölçüldü: 125 MB olağan posta, 28 MB dizin). Hiç yinelenen sözcüğü olmayan, rastgele sözcüklerden oluşan posta kendi boyutunun birkaç katı yer tutabilir (ölçüldü: 2 MB'lık 150 rastgele ileti, 336 MB dizin).
- Dizin, posta kutusunun boyut sınırına sayılmaz.
- Postanın tutulduğu diskte 2 GB kaldığında dizinleme durur. Arama açıkken disk bu kadar dolarsa panel bir dakika içinde aramayı kapatır ve dizin dosyalarını korur; postanın kendisi etkilenmez (iletiler eskisi gibi gelir ve okunur; aramalar iletileri okur). O diskte yer açın, sonra **Sürdür**'e basın: panel her posta kutusuna yeniden bakar ve aramayı açar. Arama asla kendiliğinden yeniden açılmaz; diskte 2 GB ya da daha az boş yer varken **Aç** ve **Sürdür** reddedilir.

Kapatma ve retler:

- **Kapat** önce sorar. Aramalar sonra yeniden iletileri okur, her posta kutusunun dizin dosyaları silinir ve hiçbir iletiye dokunulmaz. Paket kurulu kalır.
- Sistem dizin için paket sunmuyorsa (Ubuntu'da paket, paket kaynaklarının "universe" bölümündedir) ya da onu posta sunucusundan farklı bir sürümle sunuyorsa bölüm bunu söyler ve hiçbir şey değiştirilmez; o bölümü açın ya da önce sunucunun bekleyen güncellemelerini kurun, sonra yeniden **Aç**'a basın.

## Bir şey ters gittiğinde {#problems}

Duran bir servis kendi satırında ve ana sayfada **İlgi istiyor** altında görünür. **Onar ve başlat** onu onarıp başlatmayı dener. Başarısız bir kurulum ya da değişiklik neyin denendiğini ve şimdi neyin yerinde olduğunu söyler.
