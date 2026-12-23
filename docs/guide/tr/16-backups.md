---
id: backups
title: Yedekler, uzak kopyalar ve zamanlanmış görevler
roles: [admin, reseller, customer]
topics: [domain.backups#backups, mail-backups#nightly, domain.advanced#cron-logs]
keywords: [yedek, geri yükleme, uzak yedek, s3, sftp, backblaze, wasabi, gpg, parola cümlesi, cron, zamanlanmış görev, günlük, log, gecelik kopya, silinen ileti, geri getir, posta geri yükleme]
---

Alan adının yedekleri **Yedekler** bölümündedir. **Zamanlanmış görevler** ve **Günlükler** **Gelişmiş** bölümünde, zararlı yazılım taraması **Güvenlik** bölümündedir (bkz. [Zararlı yazılım taraması](guide:apps-wordpress#malware)).

## Yedek almak {#backups}

**Yeni yedek oluştur** altında şunlardan birini seçin:

- **Dosya yedeği**: yalnız sitenin dosyaları;
- **Veritabanı yedeği**: alan adına bağlı bir veritabanı;
- **Tam yedek**: dosyalar ve bağlı bütün veritabanları.

Sonra **Yedek oluştur** düğmesine basın. **Mevcut yedekler** listesinde her yedeğin yanında **Geri yükle**, **İndir** ve **Sil** bulunur. Yedekler bu sunucunun korumalı bir alanında durur ve disk sınırınızdan düşmez.

Postalar bu yedeklere girmez: her posta kutusunun kendi gecelik kopyaları vardır, bakınız [Postaların gecelik kopyaları](guide:backups#nightly).

**Otomatik yedekler** yedeği kendiliğinden alır: **Sıklık** (**Günlük** ya da **Haftalık**), **Ne yedeklensin** ve **Tutulacak kopya** seçip **Aç** düğmesine basın. Bu sayıyı aşan eski kopyalar silinir.

## Geri yüklemek {#restore}

Bir yedeğin yanındaki **Geri yükle** düğmesine basıp onaylayın. Mevcut dosyaların ve verilerin üzerine yazılır. Bundan önce CelikPanel şu anki durumun bir güvenlik yedeğini alır ve listede gösterir; sonuç istediğiniz gibi değilse onu geri yükleyin. Disk sınırınıza sığmayan geri yükleme, hiçbir şey değiştirilmeden reddedilir.

## Uzak kopyalar {#remote}

Bu sunucudaki yedek, sunucu kaybolursa onunla gider. Uzak hedef, başka yerde sizin denetlediğiniz bir depolamadır: S3 uyumlu depolama (AWS, Backblaze B2, Wasabi, MinIO, Cloudflare R2) ya da bir SFTP sunucusu.

**Hedef eklemek.** Müşteriler ve bayiler bunu, planları izin veriyorsa **Hesabım** sayfasında **Uzak yedek hedefleri** bölümünden yapar; yönetici ise **Ayarlar** sayfasından yapar ve hedefi bütün hesaplara sunabilir.

1. **Hedef ekle** düğmesine basın, bir **Ad** verin ve **Tür** seçin.
2. Depolamanın adresini ve giriş bilgilerini yazın.
3. En az 12 karakterlik bir **Parola cümlesi** belirleyin ya da **Güçlü bir parola cümlesi üret** düğmesine basın. Her kopya sunucudan çıkmadan önce bununla şifrelenir.
4. Parola cümlesini yazdığınızı işaretleyip kaydedin. Panel önce küçük bir dosya yazıp okuyarak ve silerek bağlantıyı dener. SFTP'de sunucunun anahtar parmak izini yalnız o sunucudakiyle aynıysa onaylayın.

:::warning
Parola cümlesini bu sunucudan uzakta, güvenli bir yerde saklayın. O olmadan bu yedekleri kimse açamaz; sunucu kaybolursa CelikPanel onu geri veremez. Sonradan değiştirilemez; yenisi için yeni bir hedef ekleyin.
:::

**Kullanmak.** **Yedekler** bölümündeki **Uzak kopyalar** kısmı bu sitenin kullanabileceği hedefleri gösterir:

- Bir yedeğin yanındaki **Ayrıca gönder…** o yedeği gönderir. Yerel yedek burada kalır.
- **Zamanlama ekle** günlük ya da haftalık yeni bir yedek alıp gönderir ve belirlediğiniz sayıda günlük ve haftalık kopya tutar. Yalnız kendi eski kopyalarını siler.
- **Hedefteki yedekleri göster** orada saklananları listeler; **Geri yükle** birini bu siteye geri getirir.

Bir hedefi kaldırmak ona göndermeyi durdurur; orada saklananlar silinmez.

## Uzak kopyayı panelsiz açmak {#gpg}

Uzak kopya standart bir şifreli dosyadır (`.cpbak.gpg`), yanında düz metin bir `.json` açıklaması bulunur. `gpg` ve `tar` olan herhangi bir bilgisayarda:

```
gpg --output site.cpbak --decrypt yedek.cpbak.gpg
mkdir geri && tar -xzf site.cpbak -C geri
```

`gpg` parola cümlesini sorar. Sitenin dosyaları `geri/payload/files.tar.gz` içinde, her veritabanının dökümü `geri/payload/databases/` klasöründe olur.

## Postaların gecelik kopyaları {#nightly}

Her posta kutusu, sunucu saatiyle 02.30 dolayından başlayarak her gece bir kez, sırayla ve kendiliğinden kopyalanır. Açmanız gereken bir şey yoktur. Son 14 gece saklanır; yönetici Sunucu menüsündeki **Posta yedekleri** sayfasında 3 ile 60 arasında bir sayı seçebilir. Kopya alınırken posta gelmeye devam eder.

:::warning
Kopyalar postalarla aynı sunucuda, aynı diskte durur. Silinen bir ileti geri getirilebilir; disk kaybolursa postalar da bu kopyalar da birlikte kaybolur.
:::

Bir kopyada bütün klasörlerdeki bütün iletiler, süzgeçler, kutunun buradaki ayarları (özet olarak parola, boyut, yönlendirme, otomatik yanıt) ve web postası kuruluysa oradaki kişiler ile ayarlar bulunur. Kopyalar paketin alanından sayılmaz. Kutuda duran bir ileti ikinci kez yer kaplamaz; silinen bir iletinin yeri, onu tutan son kopya silinince boşalır.

Alan adının **Posta** bölümündeki **Posta yedekleri** sekmesi her kutu için kaç kopya olduğunu, en yenisini, en eskisini ve kapladıkları yeri gösterir. **Şimdi yedekle**, alan adının bütün kutularından hemen bir kopya daha alır. Böyle alınanların en yeni üçü gecelerin yanında saklanır. Böyle kopyalanan bir kutu, düğmeyle bir saat sonra yeniden kopyalanabilir.

Bir kutu kopyalanamadıysa satırı nedenini, kimin ne yapacağını ve ne zaman yeniden deneneceğini söyler; önceki kopyalar durur. Diskte 2 GB'den az boş yer varsa ya da dosya numarası neredeyse kalmadıysa kopya alınmaz, çünkü posta durur: önce en eski kopyalar silinir, her kutunun en yeni üçü kalır. Diske her saat bakılır. Bu yetmezse yönetici, disk dolmak üzereyken **Posta yedekleri** sayfasında **En yenisi dışındaki kopyaları sil…** düğmesini bulur. Bir kopya tuttuğu sürece posta silmek tek başına yer açmaz.

Bir kutu ya da alan adı silinince gecelik kopyaları da postası gibi 30 gün saklanır; **Bakım** sayfasındaki **Silmelerden kalanlar** listesindedir.

## Posta geri getirmek {#bring-back}

Alan adının **Posta** bölümünde **Posta yedekleri** sekmesindeki **Posta geri getir…** düğmesine basın.

1. Posta kutusunu ya da alan adının bütün kutularını ve iletinin henüz kutuda olduğu bir günün kopyasını seçin.
2. **Eksikleri göster** düğmesine basın. Sayfa kopyayı kutuyla karşılaştırır; kopyada olup artık kutuda olmayan iletileri klasör klasör, gönderen, konu ve tarihle listeler. İletinin metni gösterilmez ve her bakış işlem kaydına yazılır.
3. İletileri, bütün bir klasörü ya da hepsini işaretleyip **Geri koy** düğmesine basın.

Bir ileti bulunduğu klasöre, tarihi ve işaretleriyle geri gelir; silinmiş bir klasör yeniden açılır. Kutudaki hiçbir şey değiştirilmez, üzerine yazılmaz, silinmez. Zaten kutuda olan bir ileti ikinci kez getirilmez; aynı düğmeye iki kez basmak hiçbir şeyi iki kez eklemez. Bir ileti kutunun herhangi bir klasöründeyse, **Çöp** de buna girer, kutuda sayılır: listede göremezseniz önce oraya bakın.

Posta geri gelirken sayfadan ayrılabilir ya da işi durdurabilirsiniz; geri gelenler kalır. İletiler kutunun boyut sınırına sığmalıdır; yeni posta için küçük bir pay, diskte de 2 GB boş bırakılır. Posta programı onları kutuyu bir sonraki okuyuşunda gösterir.

Alan adının postasını ve yedeklerini yönetebilen herkes posta geri getirebilir; bir ekip üyesinin ikisi için de yönetme izni olmalıdır.

Sunucunun yöneticisinin panel olmadan bir iletiyi kopyadan nasıl çıkaracağı [Sunucuyu CelikPanel'siz yönetmek](guide:without-panel#mail-copies) bölümünde yazar.

## Zamanlanmış görevler ve loglar {#cron-logs}

**Zamanlanmış görevler** bir komutu belirlenen zamanlarda sitenin kendi hesabıyla çalıştırır. **Görev ekle** düğmesine basın, **Zamanlama** alanına bilinen beş alanı (dakika, saat, ayın günü, ay, haftanın günü), **Komut** alanına komutu yazıp kaydedin.

**Loglar** sitenin **Erişim günlüğü**, **Hata günlüğü** ve **PHP hata günlüğü** kayıtlarını süzme ve indirme seçenekleriyle gösterir.
