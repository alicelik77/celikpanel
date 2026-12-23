---
id: without-panel
title: Sunucuyu CelikPanel olmadan işletmek
roles: [admin]
topics: []
keywords: [bağımsızlık, yerel, systemd, nginx, postfix, bind, powerdns, cron, certbot, lisans, panel dışı]
---

CelikPanel sunucuyu sizin adınıza işletir; hizmetlerinizin sahibi değildir. Hizmetler, işletim sisteminin olağan yapılandırma dosyalarıyla çalışan sıradan servisleridir; onlara standart araçlarla kendiniz bakabilirsiniz.

## Çalışmaya devam edenler {#keeps-running}

Panel durduğunda, ulaşılamadığında ya da lisansını beklerken şunlar çalışır:

- web siteleri (nginx, PHP-FPM) ve Node.js uygulamaları;
- posta (Postfix, Dovecot) ve web postası;
- yedek DNS sunucusuna giden kopya dahil DNS (BIND ya da PowerDNS);
- veritabanları (MariaDB, PostgreSQL);
- her sitenin kendi sistem kullanıcısının sıradan crontab'ı olan zamanlanmış görevler;
- sistemin kendi certbot zamanlayıcısıyla site sertifikalarının yenilenmesi.

## Hâlâ panele bağlı olanlar {#needs-panel}

- panelin ve posta sunucusunun kendi sertifikalarının, eski sürümlerin aldığı site sertifikalarının da yeniden alınana kadar yenilenmesi;
- açılışta güvenlik duvarı kurallarının geri yüklenmesi;
- zamanlanmış uzak yedeklerin gönderilmesi.

CelikPanel'i bir sunucudan kaldırmak henüz desteklenmiyor. Dosyalarını elle silmeyin.

## Kendi yaptığınız değişiklikler {#own-changes}

CelikPanel kendi düzenlemelerinizi fark eder ve sessizce üzerine yazmaz:

- Bir sitenin yapılandırma dosyası, **Yapılandırma dosyası** sayfasında **CelikPanel dışında düzenlendi** olarak görünür: **CelikPanel’in metnini al**, **Benimkini koru** ya da **Elle birleştir** seçeneklerinden birini seçin.
- Sayfa okuduktan sonra değişen bir bileşen dosyasının üzerine yazılmaz; dosyayı yeniden yükleyip karar verin.
- Sunucuda değiştirilen DNS korunur (bkz. [DNS ve eş sunucular](guide:dns-servers#outside)).
- Posta sunucusunun arama ayarları `/etc/dovecot/conf.d/95-celikpanel-search.conf` dosyasındadır; siz düzenledikten sonra korunur, **İleti içinde arama** bunu söyler ve hiçbir şey değiştirmez. Panelin dosyayı yeniden yazması için dosyayı başka bir yere taşıyın.

Postaların virüse karşı taranması da panel olmadan sürer: `celikpanel-virus-scan@smtp` ve `celikpanel-virus-scan@local` servisleri iletileri ClamAV'a sorar. Kalıcı olarak kapatmak için aşağıdaki komutu çalıştırın; posta taranmadan teslim edilmeye devam eder. Panel yeniden açıldığında ya da güncellendiğinde de taramayı kapalı bırakır ve bunu posta sunucusunun sayfasında söyler; oradaki **Bağla** düğmesi taramayı yeniden açar.

```
sudo systemctl disable --now celikpanel-virus-scan@smtp celikpanel-virus-scan@local
```

Posta taranırken ClamAV'a yalnız root ve `clamav` grubu ulaşabilir. Kendi kurduğunuz bir program da ona soruyorsa, o programın hesabını bu gruba ekleyin ve programı yeniden başlatın.

İleti içinde arama posta sunucusunun kendi dizinidir ve panel olmadan da çalışır. Açıkken bir posta kutusunu elle dizine eklemek ya da dizinini silmek için:

```
sudo doveadm index -u info@example.com '*'
sudo doveadm -o mail_plugins/fts=yes -o mail_plugins/fts_flatcurve=yes fts flatcurve remove -u info@example.com '*'
```

Elle kapatmak için iki eklentiyi de `no` yapın; ya panelin `/etc/dovecot/conf.d/95-celikpanel-search.conf` dosyasında (panel sonra düzenlenmiş dosyanızı korur ve bunu söyler) ya da `/etc/dovecot/local.conf` dosyasında. Sonra ayarları denetleyip yeniden yükleyin:

```
mail_plugins {
  fts = no
  fts_flatcurve = no
}
```

```
sudo doveconf -n > /dev/null && sudo systemctl reload dovecot
```

Dizinin paketini (`dovecot-flatcurve`) kaldırmadan önce hem panelin `95-celikpanel-search.conf` dosyasını hem de paketin dizini kendiliğinden açan `/etc/dovecot/conf.d/90-fts-flatcurve.conf` dosyasını başka bir yere taşıyın. 90 dosyası paket tamamen silindikten (purge) sonra bile diskte kalır, çünkü başka bir posta sunucusu paketinin (dovecot-ldap) adına kayıtlıdır; kalırsa posta sunucusu artık olmayan bir modülü adlandırır ve başlamaz. Sonra denetleyip yeniden yükleyin:

```
sudo mv /etc/dovecot/conf.d/95-celikpanel-search.conf /etc/dovecot/conf.d/90-fts-flatcurve.conf /root/
sudo apt-get remove dovecot-flatcurve
sudo doveconf -n > /dev/null && sudo systemctl reload dovecot
```

Panelin kendisi iki servis olarak çalışır; bunları yeniden başlatmak barındırılan hizmetleri durdurmaz:

```
sudo systemctl status celikpanel-panel celikpanel-agent
```
