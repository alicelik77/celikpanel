---
id: mail-backups
title: Posta yedekleri
roles: [admin, reseller, customer]
topics: [mail-backups#nightly]
keywords: [gecelik kopya, silinen ileti, geri getir, posta geri yükleme, restic, uzak posta kopyası]
---

Posta kutularının yedekleri sitenin yedeklerinden ayrıdır: bu sunucudaki gecelik kopyalar ve siz açarsanız sunucunun dışındaki bir yerde duran bir kopya. İkisi de alan adının **Posta** bölümünde, **Posta yedekleri** sekmesindedir.

## Postaların gecelik kopyaları {#nightly}

Her posta kutusu, sunucu saatiyle 02.30 dolayından başlayarak her gece bir kez, sırayla ve kendiliğinden kopyalanır. Açmanız gereken bir şey yoktur. Son 14 gece saklanır; yönetici Sunucu menüsündeki **Posta yedekleri** sayfasında 3 ile 60 arasında bir sayı seçebilir. Kopya alınırken posta gelmeye devam eder.

:::warning
Kopyalar postalarla aynı sunucuda, aynı diskte durur. Silinen bir ileti geri getirilebilir; disk kaybolursa postalar da bu kopyalar da birlikte kaybolur. Buna karşı [başka bir yere de bir kopya gönderin](#mail-remote).
:::

Bir kopyada bütün klasörlerdeki bütün iletiler, süzgeçler, kutunun buradaki ayarları (özet olarak parola, boyut, yönlendirme, otomatik yanıt) ve web postası kuruluysa oradaki kişiler ile ayarlar bulunur. Kopyalar paketin alanından sayılmaz. Kutuda duran bir ileti ikinci kez yer kaplamaz; silinen bir iletinin yeri, onu tutan son kopya silinince boşalır.

Alan adının **Posta** bölümündeki **Posta yedekleri** sekmesi her kutu için kaç kopya olduğunu, en yenisini, en eskisini ve kapladıkları yeri gösterir. **Şimdi yedekle**, alan adının bütün kutularından hemen bir kopya daha alır. Böyle alınanların en yeni üçü gecelerin yanında saklanır. Böyle kopyalanan bir kutu, düğmeyle bir saat sonra yeniden kopyalanabilir.

Bir kutu kopyalanamadıysa satırı nedenini, kimin ne yapacağını ve ne zaman yeniden deneneceğini söyler; önceki kopyalar durur. Diskte 2 GB'den az boş yer varsa ya da dosya numarası neredeyse kalmadıysa kopya alınmaz, çünkü posta durur: önce en eski kopyalar silinir, her kutunun en yeni üçü kalır. Diske her saat bakılır. Bu yetmezse yönetici, disk dolmak üzereyken **Posta yedekleri** sayfasında **En yenisi dışındaki kopyaları sil…** düğmesini bulur. Bir kopya tuttuğu sürece posta silmek tek başına yer açmaz.

Bir kutu ya da alan adı silinince gecelik kopyaları da postası gibi 30 gün saklanır; **Bakım** sayfasındaki **Silmelerden kalanlar** listesindedir.

## Postaların uzak kopyası {#mail-remote}

**Posta yedekleri** sekmesinde **Uzak yer ekle…** düğmesine basın, **Bu alan adının postasının bir kopyasını uzak bir yere gönder** seçeneğini işaretleyin, yeri ve tutulacak kopya sayılarını seçip kaydedin. Yerler [sitenin yedeklerindekilerle](guide:backups#remote) aynıdır. Yönetici bunu Sunucu menüsündeki **Posta yedekleri** sayfasında bütün alan adları için açabilir.

Her kutunun en yeni gecelik kopyası günde bir kez, geceden sonra, kutular birbiri ardına gönderilir. İlk seferde her şey, sonra yalnız yeni olan gider. **Şimdi gönder** bunu hemen yapar.

:::warning
Kopyalar bu sunucudan çıkmadan önce uzak yerin parola cümlesiyle şifrelenir. O olmadan onları hiç kimse açamaz; biz de açamayız. İlk kopyadan önce **Parola cümlesini göster…** düğmesine basıp onu bu sunucunun dışında bir yere yazın.
:::

- **İşi yapan program.** Sistemin kendi paketlerindeki `restic`. Uzak kopya ilk açıldığında kurulur; Debian 13, Ubuntu 26.04 ya da sonrası gerekir. Kaldırılırsa yönetici **Yeniden kur** düğmesine basana kadar yalnız uzak kopya durur.
- **Ne saklanır.** Belirlediğiniz sayıda günlük ve haftalık kopya. Eski bir kopya, ancak yenisi oraya ulaşıp kopyalar sağlam bulunduktan sonra silinir. Haftada bir kez kopyaların bir bölümü denetim için geri okunur. Yönetici de bu postaları aynı yere gönderiyorsa günlük ve haftalık için büyük olan sayı geçerlidir.
- **Önceden kurulmuş bir zamanlama** posta göndermeye kendiliğinden başlamaz: **Posta yedekleri** bir kez, boyutuyla birlikte sorar.
- **Bir sorun olduğunda.** Kutunun satırı nedenini ve sonraki adımı söyler. Gönderirken bağlantı koptuysa, kutu yeniden güncel sayılmadan önce oradaki kopyalar denetlenir. İki gündür orada yeni kopyası olmayan bir kutu **Şu anki sorunlar** listesinde de görünür.
- **Kaybolan ya da bozulan bir depo.** CelikPanel yenisini kendiliğinden başlatmaz: onu geri koyun ya da **Yeni bir depo başlat…** düğmesine basın. Yalnız ayar dosyası boşsa (uzak yer yazarken elektriği kesilirse böyle olur) düğme **Oradan sil ve baştan başla…** olur: o depo siz onaylayınca silinir ve kutu bir kez daha gönderilir.
- **Çoğaltılmış bir sunucu.** Bu sunucunun bir eşi, onunla aynı depoya gönderir. CelikPanel orada bu sunucunun göndermediği kopyalar görünce hiçbir eski kopyayı silmez ve bunu söyler; gönderme sürer. Öteki artık göndermiyorsa yönetici **Orada bu sunucu devam etsin…**, ikisi de sürecekse **Yeni bir depo başlat…** düğmesine basar. Aynı satır, sunucu eski bir durumuna döndürüldükten sonra da çıkabilir.
- **Orada kalan kopyalar.** Bir kutu silinince ya da postası başka bir yere gidince kopyaları, siz **Oradan sil…** düğmesine basana kadar orada kalır. Eklenmiş başka bir yer de aynı depoya çıkıyorsa ya da kopyaların bazılarını başka bir sunucu gönderdiyse düğme **Listeden çıkar…** olur: yalnız satır gider, orada hiçbir şey silinmez.

## Posta geri getirmek {#bring-back}

Alan adının **Posta** bölümünde **Posta yedekleri** sekmesindeki **Posta geri getir…** düğmesine basın.

1. Posta kutusunu ya da alan adının bütün kutularını ve iletinin henüz kutuda olduğu bir günün kopyasını seçin. Uzak kopya da varsa, **Kopyaların yeri** alanında kopyanın bu sunucudan mı uzak yerden mi geleceğini seçin.
2. **Eksikleri göster** düğmesine basın. Sayfa kopyayı kutuyla karşılaştırır; kopyada olup artık kutuda olmayan iletileri klasör klasör, gönderen, konu ve tarihle listeler. İletinin metni gösterilmez ve her bakış işlem kaydına yazılır.
3. İletileri, bütün bir klasörü ya da hepsini işaretleyip **Geri koy** düğmesine basın.

Bir ileti bulunduğu klasöre, tarihi ve işaretleriyle geri gelir; silinmiş bir klasör yeniden açılır. Kutudaki hiçbir şey değiştirilmez, üzerine yazılmaz, silinmez. Zaten kutuda olan bir ileti ikinci kez getirilmez; aynı düğmeye iki kez basmak hiçbir şeyi iki kez eklemez. Uzak yerden yalnız kutuda eksik olan getirilir; bunun için diskte yaklaşık 3 GB boş kalmalıdır. Bir ileti kutunun herhangi bir klasöründeyse, **Çöp** de buna girer, kutuda sayılır: listede göremezseniz önce oraya bakın.

Posta geri gelirken sayfadan ayrılabilir ya da işi durdurabilirsiniz; geri gelenler kalır. İletiler kutunun boyut sınırına sığmalıdır; yeni posta için küçük bir pay, diskte de 2 GB boş bırakılır. Posta programı onları kutuyu bir sonraki okuyuşunda gösterir.

Alan adının postasını ve yedeklerini yönetebilen herkes posta geri getirebilir; bir ekip üyesinin ikisi için de yönetme izni olmalıdır. Sunucuda Dovecot 2.4 gerekir (Debian 13, Ubuntu 26.04 ya da sonrası). Daha eski bir sistemde gecelik kopyalar yine alınır; yönetici iletileri [komutlarla](guide:without-panel#mail-copies) kopyadan çıkarır.

Sunucunun yöneticisinin panel olmadan bir iletiyi kopyadan nasıl çıkaracağı [Sunucuyu CelikPanel'siz yönetmek](guide:without-panel#mail-copies) bölümünde yazar.
