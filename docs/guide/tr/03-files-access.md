---
id: files-access
title: Dosyalar: dosya yöneticisi, FTP, SFTP ve SSH
roles: [admin, reseller, customer]
topics: [domain.files#file-manager, domain.files.access#ftp-sftp]
keywords: [ftp, sftp, ssh, filezilla, yükleme, indirme, public_html, anahtar, komut satırı, terminal]
---

Sitenizin dosyalarına üç yoldan ulaşırsınız: paneldeki dosya yöneticisi, FTP ya da SFTP üzerinden FileZilla gibi bir program ve SSH üzerinden bir komut satırı. Üçü de yalnız kendi sitenizin klasörünü görür; sunucunun geri kalanı kapalı kalır.

## Nerede bulunur {#where}

**Alan Adları** sayfasını açın, alan adını seçin ve **Dosyalar** bölümünü açın. Bölümün iki parçası vardır:

- **Dosya yöneticisi** dosyalar üzerinde tarayıcıdan çalışır.
- **FTP, SFTP ve SSH** dışarıdan erişimi açar ve nasıl bağlanacağınızı gösterir.

Web sitenizin dosyaları `public_html` klasöründedir. Bir ekip üyesi (kullanıcı), müşteri kendisine açtıysa dosya yöneticisini görür; **FTP, SFTP ve SSH** parçasını hiçbir zaman görmez.

## Dosya yöneticisi {#file-manager}

**Dosya yöneticisi** sitenin klasörlerini ve dosyalarını listeler. Burada:

- bir klasörü açar, **Yukarı git** ile geri dönersiniz;
- **Yükle** ile bilgisayarınızdan dosya yüklersiniz (bir seferde tek dosya, en çok 10 MB; daha büyükleri SFTP ile);
- **Yeni klasör** ya da **Yeni dosya** oluşturursunuz;
- **Düzenle** ile bir ayar dosyası gibi 1 MB'a kadar metin dosyalarını açıp kaydedersiniz;
- **İndir** ile bir dosyayı indirir, **Sil** ile silersiniz.

Resimler, arşivler ve diğer ikili (binary) dosyalar yüklenip indirilebilir ama panelde düzenlenemez. Çok sayıda dosya için FTP ya da SFTP daha hızlıdır.

:::warning
Silinen dosya geri gelmez. Önemli bir şeyi değiştirmeden ya da silmeden önce bir kopyasını indirin ya da alan adının sayfasındaki **Yedekler** bölümünden yedek alın.
:::

## FTP ve SFTP {#ftp-sftp}

**FTP, SFTP ve SSH** parçasının en üstündeki **Bağlantı bilgileri** kutusu, bir programın ihtiyaç duyduğu her şeyi erişim henüz kapalıyken de gösterir: erişimin açık olup olmadığı, kullanıcı adı, parolanın belirlenip belirlenmediği (parolanın kendisi asla), SFTP sunucusu ve portu, FTP sunucusu ve portu, başlangıç klasörü. Her değerin kendi **Kopyala** düğmesi vardır. FTP sunucuda kurulu değilse FTP satırı bunu söyler; o zaman SFTP kullanın.

Erişimi açmak için kutunun altındaki formda:

1. **Dosya erişimi (FTP ve SFTP)** seçeneğini açın.
2. Kullanıcı adınızla yazan **parola** alanında 8 ile 128 karakter arasında bir parola seçin ya da bir SSH anahtarı ekleyin (bkz. [SSH anahtarları](#keys)).
3. **Değişikliği gözden geçir** düğmesine basın. Panel sunucuda neyin değişeceğini düz cümlelerle listeler.
4. **Değişikliği uygula** düğmesine basın. Ardından parçanın en üstündeki bilgilerle bağlanın.

Sitenizin kendi klasörü alan adınızı taşır, örneğin `/magaza.celikpanel.net`: web sunucusunun gösterdiği dosyalar onun içindeki `public_html` klasöründe, bir programın dosyaları `app/bin` klasöründedir. SFTP onu kendiliğinden açar. FTP ve komut satırı açık bir sitede SFTP en üstteki `/` klasörünü açar; sitenizin klasörü orada listelenir (komut satırı varken gösterilen başlangıç klasörü `/` olur): oradan açın ya da programınızda varsayılan uzak klasör olarak kaydedin. Aşağıdaki **FileZilla ile bağlanın** kutusu aynı değerleri adım adım gösterir. FTP her zaman şifrelidir (TLS üzerinden FTP); düz FTP sunulmaz. SFTP aynı kullanıcı adını ve parolayı kullanır.

CelikPanel parolanızı saklamaz ve size bir daha gösteremez. Unutursanız aynı yerden yenisini belirleyin.

:::note
FTP ile ilk bağlandığınızda FileZilla sunucunun sertifikasına güvenip güvenmeyeceğinizi sorabilir. Yalnız SHA-256 parmak izi **FTP, SFTP ve SSH** parçasında yazanla aynıysa güvenin.
:::

## SSH anahtarları {#keys}

Anahtar, paroladan daha güvenlidir. **SSH anahtarları** altına tek bir açık anahtar, yani `.pub` dosyanızın içeriğini yapıştırın; örneğin:

```
ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA… siz@dizustu
```

Özel anahtarı, yani `.pub` uzantısı olmayan dosyayı asla yapıştırmayın. Bazı sunucular SFTP ve SSH için yalnız anahtar kabul eder; böyle olduğunda **FTP, SFTP ve SSH** parçası bunu söyler ve FTP yine parolayı kullanır.

## Komut satırı (SSH) {#ssh}

**Komut satırı (SSH)**, sitenizin klasörüne kapatılmış ve yalnız temel dosya araçlarını içeren bir terminal açar. Yalnız gerekiyorsa açın; dosya erişimiyle aynı yoldan: işaretleyin, sonra **Değişikliği gözden geçir** ve **Değişikliği uygula**. Aynı kullanıcı adıyla, parolanız ya da anahtarınızla bağlanın:

```
ssh -p 22 kullanici@magaza.celikpanel.net
```

**FTP, SFTP ve SSH** parçasının gösterdiği sunucu adını, portu ve kullanıcı adını kullanın; bu örnekten farklı olabilirler. **Komut satırı (SSH)** aboneliğinizin planında yoksa sayfa bunu söyler. Dosya erişimi bundan etkilenmez; sağlayıcınız komut satırını planınıza ekleyebilir.

## SSH henüz açılamıyorsa {#ssh-tools}

Komut satırı araçlarını sunucudan alır. Sunucuda bunların bir kısmı yoksa **FTP, SFTP ve SSH** parçası hangilerinin eksik olduğunu söyler ve SSH seçeneği onlar kurulana kadar görünmez. Bu sırada FTP ve SFTP çalışmaya devam eder.

- **Müşteriler:** araçları sunucu yöneticisinin kurması gerekir. Sağlayıcınıza yazın; araçlar kurulunca seçenek orada görünür.
- **Yönetici**, eksik araçları resmî paket adlarıyla ve **Araçları kur** düğmesiyle görür. Araçlar kurulur kurulmaz seçenek görünür.

Komut satırı zaten açık olan bir hesap, bu arada eksik araçlar olmadan komut satırını kullanmaya devam eder.

## Sık görülen iletiler {#messages}

| Sayfanın söylediği | Ne yapmalı |
|---|---|
| Dosya erişimi bu aboneliğin planında yok | Dosya yöneticisini kullanın ya da sağlayıcınızdan dosya erişimini eklemesini isteyin. |
| Bu abonelik etkin değil | Erişim şimdilik yalnız kapatılabilir. Aboneliği sağlayıcınız yeniler. |
| Bu sunucu yalnız SSH anahtarı kabul ediyor | **SSH anahtarları** altına bir anahtar ekleyin. FTP yine parolanızı kullanır. |
| Bu sunucuda FTP kurulu değil | SFTP kullanın; aynı kullanıcı adı ve parolayla çalışır. |
| Bu alan adının web sitesi dosyaları yok | Önce alan adının **Site** bölümünde ona bir web sitesi verin. |

Başka bir ileti görürseniz onu [Durumu okumak ve yardım almak](guide:reading-states#problem) bölümünün anlattığı gibi okuyun: kimin bir şey yapması gerektiğini ve sıradaki adımı söyler.
