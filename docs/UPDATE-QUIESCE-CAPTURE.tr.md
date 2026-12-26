# Güncellemede koordinatör kimliğinin kaydı

[English](UPDATE-QUIESCE-CAPTURE.md)

## Olay ve kanıt

13 Eylül 2026 tarihinde Frankfurt'taki iki alpha.76 güncellemesi
`state=unchanged` ve `coordinator cgroup changed during quiesce capture:
celikpanel-agent.service` hatasıyla durdu. Sonraki systemd ve ham `cgroup.procs`
okumalarında yalnızca MainPID 856154 vardı. İşçi günlüğü hata anındaki süreç
listesini kaydetmemişti. Bu kanıtlar ilk reddin hangi süreçten veya okuma hatasından
kaynaklandığını belirlemiyor. Asistan kurulu sunucuda güncelleme veya onarım yapmadı.

Önceki kontrol eşleşmeyen ilk süreç listesinde duruyordu. Agent'ın güncelleme
durumu sorgusu da bir `systemctl show` yardımcı süreci başlatıyor. Bu yardımcının
kayıt anına denk gelmesi olası bir çakışmadır; Frankfurt olayı için doğrulanmış
tanı değildir.

## Kaynak kod değişikliği

Yalnızca quiesce işaretçisi yayımlanmadan önceki ilk aktif koordinatör kaydı,
eşleşmeyen okumalar arasında 100 ms bekleyerek en fazla 20 okumaya izin veriyor.
Her okumada ilk ActiveState, MainPID ve süreç başlangıç zamanı korunmalıdır;
süreç kaybolmuş veya dondurulmuş olamaz. Yalnızca tam cgroup eşleşmesi başarılıdır.
Okuma hataları hemen durdurur. Okuma sayısı ve bekleme bütçesi sınırlıdır; bu,
systemd yanıtları için kesin bir duvar saati zaman aşımı değildir.

Hiçbir süreç öldürülmez, komut adına istisna tanınmaz, güncelleme isteği yeniden
başlatılmaz. Kalıcı ek süreçler, sonda anlatılan durum (23 Aralık 2026) dışında
güncellemeyi engellemeye devam eder. Sonraki donmuş
kimlik, mutasyon defteri, kilit ve kurtarma kontrolleri katı kalır. Hata ayrıntısı
beklenen PID ile uzunluğu sınırlı görülen PID listesini veya okunamadığı bilgisini
içerir; komut argümanları ve kimlik bilgileri kaydedilmez. Değişiklik ilk kayıt
kontrolünü ve tanıyı iyileştirir; sonraki bütün kontrollerin geçeceğini veya
Frankfurt'taki ilk nedenin çözüldüğünü garanti etmez.

## Doğrulama ve kullanıcı yolu

`deploy/test-update-quiesce-capture.sh`, gerçek kayıt işlevlerini yalıtılmış süreç
ve systemd test verileriyle sınar: temiz liste ve geçici yardımcı sonrası başarı;
kalıcı yardımcılar, boş veya okunamayan liste, kimlik değişimi, donmuş veya kayıp
süreçler ve değişmeyen pasif servis davranışı. Katı eşleştiricinin ek süreçleri
reddettiği de doğrulanır. Mevcut bootstrap-update sözleşmesi bu testleri çalıştırır.

Kaynak değişikliğinin kurulu panele ulaşması için yeni, test edilmiş ve imzalı
sürüm gerekir. İmzalı kurulu güncelleyiciye yama yapılmaz ve cgroup kanıtı atlanmaz.
Sonraki güncellemeyi kullanıcı panel arayüzünden başlatır. Tekrarlayan hatanın tam
işlem kimliği ve tanı bilgileri inceleme için korunur.

## Paketten geride kalan program (23 Aralık 2026)

**Ne oldu.** Bir deneme sunucusunda (Ubuntu 26.04) beta.5'ten güncelleme
`expected_pid=5236 observed_pids=5236,40777` ile reddedildi. 40777 numaralı süreç
`gpg-agent`'tı: SpamAssassin'in paketi, panel onu kurarken bu programı başlatır. Paket
yöneticisini Agent çalıştırdığı için program çalıştığı sürece
`celikpanel-agent.service` denetim grubunda kalır ve her güncelleme reddedilirdi. Bunu
herhangi bir paket yapabilir.

**Ne değişti.** Yalnız aynı kayıtta, yalnız Agent için ve yalnız 20 okumadan sonra
hâlâ başka süreç varsa: geride kaldığı kanıtlananlar, çalışmayı sürdürerek kendi
systemd kapsamlarına taşınır (`left-behind-<pid>-<başlangıç zamanı>.scope`, `busctl`
ile `StartTransientUnit`). Sonra aynı Agent için tam tek süreç eşleşmesi bir kez daha
sorulur. Aşağıdakilerin hepsi sağlanmalıdır; yoksa hiçbir şey taşınmaz ve güncelleme
eskisi gibi reddedilir:

- Agent'ın grubunda yalnız kendi tam ana süreci ve üst süreci PID 1 olan süreçler
  vardır. Üst süreci başka olan tek süreç (Agent'ın alt süreci, onun alt süreci,
  geride kalan programın kendi alt süreci) ret için yeter;
- süren bir değişiklik işlemi yoktur: `update.sh` ortak mutasyon kilidini alır,
  Agent'ın kendi defter ve paket yöneticisi kontrolünü bu kilit altında çalıştırır ve
  taşıma bitene kadar kilidi bırakmaz. Önceki kanıtlar kilidi bıraktığı için burada
  yeterli değildi;
- biri bu kanıttan önce, biri kanıt altında yapılan iki okuma aynı süreçleri aynı
  başlangıç zamanlarıyla gösterir;
- bütün okumalar başarılıdır ve taşımadan sonra her süreç aynı başlangıç zamanıyla
  kapsamda görülür.

Yine hiçbir süreç öldürülmez, hiçbir program adına istisna tanınmaz. Sonraki donmuş
kimlik, defter ve kilit kanıtları değişmedi. systemd'nin günlükte kalan
kendi satırı kapsamın adını yazar; güncelleyicinin PID'leri yazan satırı başarılı
güncellemeden sonra saklanmaz. Kapsam hiçbir CelikPanel biriminin parçası değildir ve diske bir şey yazılmaz:
systemd kaydını `/run` altında tutar, son süreç bitince siler. Agent'ın durması ya da yeniden başlaması artık o programı bitirmez;
program kendisi bitene, sahibi durdurana ya da sunucu yeniden başlayana kadar çalışır.

**Hâlâ reddedilirse** hata tiplidir (`update_preflight_refused`, adım
`agent_processes`, `state=unchanged`). Güncelleme sayfası panelin Agent'ı altında başka
bir programın çalıştığını, hiçbir şeyin değiştirilmediğini ve bekleyip yeniden
başlatmayı ya da önce sunucuyu yeniden başlatmayı söyler. Eski bir panel aynısını
güncelleyicinin İngilizce satırıyla gösterir.

**Agent'ın kendi kısa işi (26 Aralık 2026).** Agent'ın alt süreci geride kalmış bir
program değildir; kendiliğinden biten kısa bir komuttur. Güncelleme ona artık toplam 30
saniyeye kadar süre tanır. Hizmetler dondurulurken karşılaşılırsa ikisi de sürdürülür,
çünkü donmuş alt süreç bitemez; bekleyişten sonra kilit altındaki bütün kanıtlar ilkinden
başlayarak yeniden yapılır, en çok beş kez. Hiçbir süreç öldürülmez, kilit hep tutulur.
Bitmezse ret `agent_busy` adımıdır, `state=unchanged`: Agent meşguldü ve yeniden başlatmak
güvenlidir. `deploy/test-update-quiesce-exit-contract.sh` biten ve bitmeyen bir yardımcı
süreci sınar.

**Başka yerler.** Boş grup isteyen öteki yerler (durdurmadan sonra `update.sh`,
`rollback.sh`, `deploy/abort-pre-mutation-active-update.sh`,
`bootstrap-prebuilt-update.sh`) bunu systemd birimi durdurduktan sonra sorar; durdurma
gruptaki her süreci bitirir. Değişmediler. `rollback.sh` içinde çalışan Agent'a
sorulan bir tek süreç kontrolü de vardır; yalnız mutasyon defterinden önceki
sunucular içindir ve değişmedi. Panelin kendi servisinin kaydı da değişmedi: o, paket
yöneticisi çalıştırmaz.

**Kanıt.** `deploy/test-update-quiesce-capture.sh` taşımayı ve her reddi sınar.
23 Aralık 2026'da aynı işlevler gerçek systemd ile birer kez çalıştırıldı: açılmış bir
Ubuntu 26.04 kapsayıcısında (systemd 259) ve bir Debian 13 kapsayıcısında (systemd 257).
Birim `celikpanel-agent.service` dosyasından yapıldı, ana süreci bir vekildi; altında
gerçek SpamAssassin paketi kuruldu ve Agent'ın gerçek kontrolü kullanıldı. İkisinde de
paket grupta `gpg-agent` bıraktı ve yayımlanmış betik reddetti. Düzeltilmiş betik, birim
bir program çalıştırırken, kilit tutulurken ve paket yöneticisi meşgulken reddetti;
bunların dışında programı taşıdı ve tek ana süreci kaydetti. Program PID'sini ve
başlangıç zamanını korudu, birim durdurulduktan sonra da yanıt verdi; bitince kapsam
kayboldu.

**Kanıtlanmayan.** Taşınan programın ne yaptığı: üst süreci bitmiş bir süreç, ne
defterin ne paket yöneticisi kontrolünün bildiği bir işe ait olabilir. Önceden de
çalışıyordu, çalışmayı sürdürür. Agent bu programları grubunda bırakmaya devam eder;
onları yalnız güncelleme ayırır. Baştan sona güncelleme v0.1.0-beta.6 için bir kez, Ubuntu
26.04'te denendi (23 Aralık 2026).
