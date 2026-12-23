---
id: without-panel
title: Sunucuyu CelikPanel olmadan işletmek
roles: [admin]
topics: []
keywords: [bağımsızlık, yerel, systemd, nginx, postfix, bind, powerdns, cron, certbot, lisans, panel dışı, posta yedeği, doveadm import]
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

## Postaların gecelik kopyaları {#mail-copies}

Kopyalar postaların yanında duran sıradan klasörlerdir ve panel olmadan da okunur: `/var/mail/vhosts/.celikpanel-mail-nights/d<alan adı>/m<kutu>/<kopya>/`. Her kopyada `mail`, posta sunucusunun tuttuğu biçimiyle kutunun kendisidir; `account.json` adresini ve ayarlarını, `night.json` ne zaman alındığını söyler; `webmail` web postasındaki kişileri ve ayarları tutar. Bunları yalnız root açabilir. Bir kutunun kopyalarını bulmak için:

```
cd /var/mail/vhosts
sudo grep -rl --include=account.json '"info@example.com"' .celikpanel-mail-nights
```

Adındaki sayı daha büyük olan kopya daha yenidir. İletileri kutuya, **Restored** altındaki klasörlere geri getirmek için ikinci bir kopya üzerinde çalışın, çünkü posta sunucusu okuduğu yere yazar; iletilerin boyutu kadar boş yer gerekir:

```
sudo cp -a .celikpanel-mail-nights/d12/m34/000021-20261222T023011Z-night/mail back
sudo chown -R vmail:vmail back
sudo doveadm import -u info@example.com maildir:/var/mail/vhosts/back Restored all
sudo rm -r back
```

`all` bütün iletileri getirir; yerine `mailbox Sent` yazarsanız tek bir klasör gelir. Panel yokken yeni kopya alınmaz, var olanlar da silinmez. Kopyaların yanındaki `.celikpanel-mail-back` klasörü, yalnız paneldeki bir geri getirme yarıda kesildiyse kalır; iletilerin ikinci adlarını tutar ve silinebilir.

Panelin verileri eski bir duruma döndürüldüyse yeni bir kutu, daha önce başka bir kutunun olan numarayı alabilir. Panel o zaman bu kutu için hiçbir şey kopyalamaz ve öteki kutunun kopyalarının klasörünü yazar. O klasörü başka bir yere koyun; yeni kutunun kopyaları kendiliğinden başlar:

```
sudo mv /var/mail/vhosts/.celikpanel-mail-nights/d12/m34 /var/mail/vhosts/.celikpanel-mail-nights/kept-m34
```
