---
id: databases
title: Veritabanları
roles: [admin, reseller, customer]
topics: [domain.databases#domain-databases, databases#databases-page]
keywords: [veritabanı, mysql, mariadb, postgresql, kullanıcı, parola, phpmyadmin, phppgadmin, izin]
---

WordPress gibi bir site içeriğini veritabanında tutar. CelikPanel sunucuda MariaDB (MySQL) ve PostgreSQL veritabanları ve her biri için bir kullanıcı oluşturur. MariaDB yerine çalışan yerel bir MySQL sunucusu yönetilmez: CelikPanel onun veritabanı hesaplarını değiştirmez; bunu sunucunun yöneticisi sunucunun kendisinde yapar.

## Alan adının Veritabanları bölümünde {#domain-databases}

En kısa yol alan adının kendisidir. Alan adını, sonra **Veritabanları** bölümünü açıp **Veritabanı oluştur** düğmesine basın:

1. Bir **Veritabanı adı** yazın. Panel adın önüne alan adını ekler: `magaza.celikpanel.net` ve `siparis` için tam ad `magaza_celikpanel_net_siparis` olur.
2. **Veritabanı motoru** seçin.
3. Bir **Parola** belirleyin.
4. **Veritabanı oluştur** düğmesine basın.

Aynı adın sonuna `_user` eklenmiş, tam yetkili bir kullanıcı da oluşturulur; burada `magaza_celikpanel_net_siparis_user`. Uygulamanız `localhost` adresine bu ad, kullanıcı ve parolayla bağlanır.

## Veritabanları sayfası {#databases-page}

Menüdeki **Veritabanları** sayfası görebildiğiniz her veritabanını listeler: yönetici sunucudaki bütün veritabanlarını **Sahibi** ile, bayi müşterilerinin veritabanlarını, müşteri kendi veritabanlarını alan adına göre gruplanmış görür. Parolalar ve veritabanının içeriği burada hiç gösterilmez.

- **Aç**, veritabanını yeni bir pencerede, veritabanının kullanıcısıyla giriş yapılmış olarak CelikDBManager'da açar. Araç onu açamadığında (araç kapalıysa, kullanıcının parolası panelde kayıtlı değilse ya da tarayıcı pencereyi engellediyse) Aç sizi veritabanının alan adına, **Veritabanları** bölümüne götürür; orası nedenini ve ne yapılacağını söyler.
- CelikDBManager, panel o anda nasıl görünüyorsa öyle, açık ya da koyu renkte açılır. Panelin görünümünü değiştirdikten sonra veritabanını yeniden açın. CelikDBManager'ın kendi ayarlarında bir kez açık ya da koyu seçtiyseniz araç sizin seçiminizde kalır, paneli izlemez.
- Veritabanının adı sizi alan adının **Veritabanları** bölümüne, bağlantı bilgilerine ve kullanıcılarına götürür.
- **Diğer › Yeni parola…** veritabanının kullanıcılarından birine yeni parola verir. Eski parolayı kullanan programlar yenisini alana dek bağlanamaz; CelikPanel'in kurduğu uygulama yenisini kendiliğinden alır.
- **Diğer › Sil…** adını yazdığınızda veritabanını bütün verisiyle siler. Kullanıcıları silinmez; veritabanını alan adının **Veritabanları** bölümünden silerseniz onunla birlikte açılan kullanıcı da silinir.
- **Veritabanı ekle** **Hangi alan adı için?** diye sorar ve o alan adının **Veritabanları** bölümünü formuyla açar.

Sunucunun kendi işleri bu sayfada değildir. Yönetici dışarıdan bağlantıları **Güvenlik** sayfasında, **Dışarıya açık olanlar** altında açıp kapatır; CelikPanel'in MariaDB'ye ya da PostgreSQL'e bağlandığı hesabı **Bileşenler**'de o hizmetin sayfasında bulur.

## phpMyAdmin ve phpPgAdmin, hâlâ kurulu olduğu yerde {#web-tools}

phpMyAdmin ve phpPgAdmin artık yeni kurulmaz: CelikPanel ile gelen CelikDBManager onların yerini alır. Birinin hâlâ kurulu olduğu sunucuda önceki gibi çalışır: alan adının **Veritabanları** bölümündeki **Veritabanı web araçları** kutusunda **phpMyAdmin aç** (MariaDB) ya da **phpPgAdmin aç** (PostgreSQL) düğmesi bulunur. Araç kendi penceresinde, panelin adresinde ama kendi portunda (1924) açılır: düğme bir dakika geçerli, tek kullanımlık bir geçiş üretir ve yalnız panele giriş yapmış olduğunuz bu tarayıcıda çalışır. Araç açıkken panel girişiniz, lisans, askı ve rolünüz her istekte yeniden denetlenir; paneldeki oturumunuz kapanınca araç da kapanır. Bir aracı kullanmak paneli kullanmak sayılır: aracın penceresinde bir tıklama, tuş ya da kaydırma panel girişinizi, dakikada en çok bir kez, açık tutar. Kendiliğinden yenilenen ya da denetleyen bir araç sayfası tutmaz; açık bırakılan araç penceresi panelin boşta kalma süresiyle kapanır. Bir isteğin nereden geldiğini söyleyen başlıkları (fetch metadata) göndermeyen eski ya da alışılmadık bir tarayıcıda panel girişiniz, bir araçta çalışırken bile boşta kalma süresi dolunca kapanır. Aracın penceresi yalnız açıldığı ağ adresinden çalışır. Veritabanı kullanıcısı ve parolasıyla giriş yapın. phpMyAdmin yalnız o kullanıcının veritabanlarını gösterir; phpPgAdmin sunucudaki her veritabanını adıyla listeler ve yalnız kullanıcının bağlanabildiklerini açar.

Tarayıcı yeni pencereyi engellerse düğmenin altında bir dakika geçerli bir bağlantı çıkar. Büyük dosyaları veritabanının paneldeki **İçe aktar** düğmesiyle alın: araçlar yalnız daha küçük dosyaları alır, phpMyAdmin'in İçe aktar sayfası sınırını yazar. Kutu, 1924 numaralı portun bu tarayıcıdan yanıt verip vermediğini kendiliğinden denetler. Yanıt vermiyorsa ya sunucunun önündeki bir güvenlik duvarı onu kapatıyordur (sunucunun sahibi orada TCP 1924'ü içeri alır) ya da bu tarayıcı panelin o porttaki sertifikasını henüz kabul etmemiştir (kutunun verdiği adresi bir kez açıp kabul edin).

Yöneticinin **Veritabanları** sayfası hâlâ kurulu olanı adlandırır ve **Bileşenler**'deki kaydına götürür; kimse kullanmadığında araç orada kaldırılır. Kutu 1924 numaralı portun boş olmadığını söylüyorsa (panelin kendisi, bir Node.js sitesi ya da başka bir program kullanıyorsa) ne yapılacağı orada ve **Şu anki sorunlar**'da yazar.

## Parolalar {#passwords}

CelikPanel veritabanı parolalarını mühürlü saklar ve bir daha göstermez. Birini kaybettiyseniz kullanıcıya yeni parola verin ve onu uygulamanızın yapılandırma dosyasına yazın. Planınızdaki veritabanı sayısı ya da disk dolunca yeni veritabanı reddedilir; bkz. [Sınırlar ve askıya alma](guide:limits#disk).

:::warning
Veritabanını silmek bütün verisini siler. Önce alan adının **Yedekler** bölümünden yedek alın.
:::

## Tabloları olan kullanıcı {#user-owns-objects}

PostgreSQL'de bir veritabanına eklediğiniz kullanıcıyı kaldırmak reddedilebilir: kullanıcının bu veritabanında tabloları ya da başka nesneleri vardır, bu yüzden kaldırılmamış ve hiçbir şey değiştirilmemiştir. Bu, CelikPanel'in kendi veritabanı hesabına ait veritabanlarında olur; o hesap bir kullanıcının yaptıklarını hiçbir zaman devralmaz.

Sunucunun yöneticisi önce bu nesneleri sunucuda tek bir komutla veritabanının kendi kullanıcısına, yani veritabanıyla birlikte açılan kullanıcıya (`example_com_magaza` için `example_com_magaza_user`) devreder, sonra kullanıcıyı panelden yeniden kaldırır. `example_com_magaza_okur` kullanıcısı için:

```
sudo -u postgres psql -d example_com_magaza -c 'REASSIGN OWNED BY "example_com_magaza_okur" TO "example_com_magaza_user";'
```

Müşteri ya da bayi bunu sunucunun yöneticisinden ister.
