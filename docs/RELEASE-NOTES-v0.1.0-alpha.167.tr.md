# v0.1.0-alpha.167

[English](RELEASE-NOTES-v0.1.0-alpha.167.md)

> **Yayımlandı**, 12 Aralık 2026 (UTC): sürüm commit'i `30e013267`, GitHub ön sürümü 20:57:38Z, indirme portalı yaklaşık 21:01Z (dış denetim 27/27).

**Veritabanı aracının görünmeyen bir bölümünü daha taşıyan bir sürüm.** Bu
bölüm aracın açıldığı yoldur: 1925 numaralı portta, kendi denetimleriyle
kendi kapısı. Hiçbir şey sunulmaz ve hiçbir ekranda yeni bir şey görünmez;
her sunucuda kapı kapalı kalır ve 1925 numaralı portta hiçbir şey dinlemez.
İki PHP veritabanı aracı önceden olduğu gibi çalışır. 1925 numaralı port
araca ayrılır: artık panelin ya da bir Node.js sitesinin portu olamaz ve
site erişim kurallarının yürürlükte olduğu yerde sitelerin programları ona
bağlanamaz. Panelin veritabanı düzeni değişmez (şema 82 kalır). **Kurulu
panelleri yalnız sahibi, panelin kendi güncelleme ekranından günceller.**

## alpha.166'dan güncelleme

1. Önceden olduğu gibi panelin kendi güncelleme ekranından güncelleyin.
2. **Panelin veritabanı düzeni değişmez** (şema 82 kalır). Yeni panel
   başlamadan önce başarısız olan bir güncelleme kendiliğinden alpha.166'ya
   döner. Tamamlanmış bir güncelleme geri alınmaz; aşağıdaki "alpha.166'ya
   dönmek" bölümüne bakın.
3. Kimsenin oturumu kapanmaz. Güncelleme hiçbir siteyi, web sunucusunu, PHP
   hizmetini, veritabanını, posta hizmetini, DNS hizmetini, güvenlik
   duvarını, VPN'i ya da programı yeniden başlatmaz: her biri çalışan
   sürecini korur.

## Bu sürüm ne getirir

### Veritabanı aracının kapısı, kapalı

Bu sürüm, veritabanı aracının açıldığı bölümü taşır: panelin portundan ve
iki PHP veritabanı aracının kapısından (1924) ayrı, kendi portunda, 1925'te
bir kapı. Kapı kimin hangi veritabanını açabileceğine karar verir, açılan
her pencereyi kendi veritabanında ve kendi oturumunda tutar, kişinin
oturumu, yetkileri ya da hesabı değişince pencereyi kapatır ve bir pencere
güvenle kapatılamadığında aracı durdurur.

**Bu sürümde kapı kullanılmaz.** Bu derleme ne aracın programını ne de
ekranlarını taşır. Bu yüzden kapı her sunucuda kapalı kalır: 1925 numaralı
portta hiçbir şey dinlemez, güvenlik duvarı onun için açılmaz, panel
yardımcısına araç hakkında hiçbir şey sormaz ve panelin hiçbir sayfası 1925
numaralı portu anmaz. Yardımcı, aracın hiçbir dosyasını yazmaz: program
olmadan, onları yazma isteklerinin her biri hiçbir şeyin yazılmadığını
söyler (`cmd/agent/dbmanager_units.go:653`).

### 1925 numaralı port araca ayrılır

- **Panelin portu ve bir Node.js sitesinin portu** artık 1925 olamaz. Bu
  portu panel için seçmek, başka bir port isteyen bir cümleyle reddedilir
  ve hiçbir şey değişmez. Panel, 1925 numaralı portu bir Node.js sitesine
  vermez. 1925 numaralı portu zaten kullanan bir site onu korur.
- **Sitelerin programları**, site erişim kurallarının yürürlükte olduğu
  yerde, 1924'te olduğu gibi kendi sunucularının 1925 numaralı portuna
  bağlanamaz. Erişim tablosu bu portu, yeni panel başladıktan yaklaşık dört
  dakika sonra kendiliğinden alır; bunun için hiçbir şey yeniden başlatılmaz.

### Yardımcının posta engeli aracın örneklerini tanır

Site programlarını posta portlarından uzak tutan SMTP engeli artık
veritabanı aracının kendi örneklerini de anar: aracın bir örneği, bir sitenin
programı gibi bu engele bağlıdır. Engelin sunucudaki iki dosyası, kural
dosyası ve bekçisi, CelikPanel onları bir sonraki yerine koyuşunda yeni
metni alır; laboratuvar sunucularında bunu güncellemeden sonraki beş dakika
içinde kendiliğinden yaptı. Siteler için neyi engelledikleri değişmez. Bu
iki dosyadan sunucu sahibinin değiştirdiği bir dosya önceden olduğu gibi
korunur.

## Güncellemeden önce: sunucu sahibinin bilmesi gerekenler

Neredeyse her sunucuda **bu güncellemeden önce hiçbir şey yapmak gerekmez.**

| Durum | Kim yapar | Ne yapılır |
|---|---|---|
| Bir sitenin programı, sunucunun kendisindeki başka bir hizmete 1925 numaralı portta bağlanıyor (o sitenin bir programına değil) | sunucunun sahibi | O hizmeti başka bir porta taşıyın. Güncellemeden sonra site erişim kuralları, 1924'te olduğu gibi, bir sitenin programını kendi sunucusunun 1925 numaralı portunda reddeder. |

## Güncellemeden sonra ne beklenir

- **Kimsenin oturumu kapanmaz.** Güncelleme, her güncellemede olduğu gibi,
  sunucudaki paneli ve yardımcısını yeniden başlatır.
- **Güncelleme hiçbir siteyi, web sunucusunu, PHP hizmetini, veritabanını,
  posta, DNS, FTP ya da SSH hizmetini, güvenlik duvarını, VPN'i ya da
  programı yeniden başlatmaz:** her biri çalışan sürecini korur.
- **Hiçbir ekranda yeni bir şey yok.** Veritabanı ekranları ve iki PHP
  veritabanı aracı önceden olduğu gibi görünür ve çalışır.
- **1925 numaralı port** panelin portu olarak reddedilir ve bir Node.js
  sitesine verilmez; erişim tablosu onu yeni panel başladıktan yaklaşık
  dört dakika sonra tutar.
- **Barındırılan bir sitenin ziyaretçisinin fark ettiği:** güncelleme
  sırasında da sonrasında da hiçbir şey.

## Bu sürüm neyi değiştirmez

- **Barındırılan hizmetler, DNS, posta, veritabanları, zamanlanmış işler ve
  sertifika yenileme, önceden olduğu gibi panel olmadan çalışır.**
- **İki PHP veritabanı aracı** önceden olduğu gibi 1924 numaralı porttaki
  kendi kapılarında açılır.
- **Hiçbir sitenin hizmet dosyası değişmez.** Yeni sistem çağrısı satırı
  yalnız veritabanı aracının kendi hizmet dosyasına aittir; o dosya hiçbir
  sunucuda yoktur.
- **Hiçbir yetki değişmez.**
- **alpha.166 notlarının "Bu sürüm neyi değiştirmez" bölümündeki maddeler
  olduğu gibi kalır.**

## alpha.166'ya dönmek

- **Başarısız olan bir güncelleme**, yeni panel başlamadan önce
  **kendiliğinden alpha.166'ya döner.**
- **Tamamlanmış bir güncelleme geri alınmaz.** Panel geri dönüş yolu sunmaz
  ve sürümün `rollback.sh` betiği tamamlanmış bir güncellemeyi reddeder.
- **Bu sürümün çalıştığı bir sunucuda alpha.166 yeniden çalışsaydı:**
  - **Erişim tablosu ve posta engelinin iki dosyası** alpha.166 için de
    CelikPanel'indir: onları bir sonraki yazışında kendi metnini geri yazar
    ve o zaman 1925 numaralı port artık erişim tablosunda olmaz.
  - **Veritabanı aracı:** hiçbir sunucuda onun bir dosyası yoktur; geri
    alınacak bir şey yoktur.

## Bilinen sınırlar

- **Sunucunun kendisindeki başka bir hizmeti 1925 numaralı portta kullanan
  bir sitenin programı** güncellemeden sonra reddedilir ("Güncellemeden
  önce" bölümüne bakın).
- **Kapı gerçek sistemlerde, aracın programını ve ekranlarını taşıyan
  yalnız laboratuvara özel bir derlemeyle** Debian 13 ve Ubuntu 24.04'te
  denendi. Bu sürüm ikisini de taşımaz; bu yüzden bir sunucuda kapı hiçbir
  şey yapmaz.
- **Arch Linux deneyseldir:** bu sürüm onda denenmedi.
- **alpha.166'nın bilinen sınırları olduğu gibi kalır**
  ([alpha.166 sürüm notları](RELEASE-NOTES-v0.1.0-alpha.166.tr.md)).

## Laboratuvarda denenenler

Son derleme 12 Aralık 2026'da birbirine bağlı iki laboratuvar sunucusunda
denendi: Debian 13 ve Ubuntu 24.04. İkisi de alpha.166'yı çalıştırıyordu ve
panelin güncelleme ekranından güncellendi.

- **Güncelleme:** kimsenin oturumu kapanmadı ve her hizmet çalışan sürecini
  korudu (posta hizmeti yapılandırmasını bir kez yeniden okudu). Güncelleme
  ekranındaki kişi sonucu, panel yeniden yanıt verdikten yaklaşık 17 saniye
  sonra tıklamadan gördü. Panelin veritabanı şema 82'de kaldı.
- **Veritabanı aracının kapısı:** ikisinde de kapalıydı. 1925 numaralı
  portta hiçbir şey dinlemedi, güvenlik duvarı onun için açılmadı ve aracın
  hiçbir dosyası, hizmeti ya da süreci yoktu.
- **1925 numaralı port ayrıldı:** panelin portu ve bir Node.js sitesinin
  portu olarak reddedildi ve hiçbir şey değişmedi. Yeni panel başladıktan
  yaklaşık dört dakika sonra erişim tablosu 1925 numaralı portu yeniden
  başlatma olmadan tuttu; bir sitenin programı, orada bir program dinlerken
  de, kendi sunucusunun 1925 ve 1924 numaralı portlarına hiçbir adresten
  bağlanamadı.
- **Posta engeli:** CelikPanel iki dosyasının yeni metnini güncellemeden
  sonraki beş dakika içinde kendiliğinden yazdı. Bir sitenin programı başka
  bir sunucunun 25 numaralı portuna yine ulaşamadı ve bütün güvenlik duvarı
  kuralları silindikten sonra engelin kuralları yaklaşık 30 saniye içinde
  kendiliğinden geri geldi.
- **İki PHP veritabanı aracı** önceden olduğu gibi 1924 numaralı portta
  açıldı.

Denenmeyenler: iki PHP veritabanı aracında oturum açmak, başarısız olan bir
güncelleme, 1925 numaralı portu zaten kullanan bir site, başka bir sunucuya
bağlı olmayan bir sunucu (iki laboratuvar sunucusu birbirine bağlı olduğu
için ekranda panel portunun değiştirilmesine izin vermez), sunucu sahibinin
posta engelinin dosyalarında kendi yaptığı değişiklik, Arch Linux.

## Kanıt

Şema değişikliği yok: şema 82 kalır (geçiş yok, yeni tablo yok, yeni ayar
satırı yok). Kapı her şeyi bellekte tutar. Yardımcının veritabanı aracı
kaydı biçimini ve sürümünü korur; yardımcının veritabanı motorları
hakkındaki yanıtı, boşken yazılmayan bir alan kazanır. Veritabanı aracının
hizmet dosyası bir satır kazanır (kendine ait bir sistem çağrısı süzgeci);
aracın hiçbir dosyasının bulunmadığı bir sunucuda, yani her sunucuda, bu
hiçbir şeyi değiştirmez; çünkü yardımcı aracın dosyalarını yalnız kurulu bir
araç için ve yalnız programını taşıyan bir derlemeden yazar. Sürüm sırası
166 → 167. Risk özetinin özeti değişmez.

Bölümlere göre testler:

- Kapı, yolları ve yanıtları: `TestDBManagerOverRule`,
  `TestDBManagerAnswerShapes`, `TestDBManagerSeamsRefuseInProduction`,
  `TestDBManagerEndByHeaderAndBeacon`, `TestDBManagerDoorServesTLS`,
  `TestDBManagerListenerBindsOnlyWhileTheToolIsInstalled`,
  `TestDBManagerDoorNeverTakesASitesPort`, `TestDBManagerPortIsReserved`,
  `TestDBManagerCrossSiteCannotEndStartOrAct`, `TestDBManagerEnterOrigins`,
  `TestDBManagerStartCode`, `TestDBManagerStaleCookieAndReplayedPass`,
  `TestDBManagerWindowReplacedAndSixth`, `TestDBManagerRequestHeaders`,
  `TestDBManagerTrailersNeverReachTheBrowser`,
  `TestDBManagerForwardsThePersonsOwnRequest`,
  `TestDBManagerAdmissionPathNeverReachesTheInstance`,
  `TestDBManagerPathRulesRefuseBeforeTheInstance`,
  `TestDBManagerGivesUpAtOneTime`,
  `TestDBManagerProxyDeadlineIsAboveTheTools`,
  `TestDBManagerKeptConnectionsCloseBeforeTheTools`,
  `TestDBManagerWriteAfterAnIdleCloseArrives`,
  `TestDBManagerKeyBesideAnotherCookieEndsTheWindow`,
  `TestDBManagerMadeUpCookieIsNotToldRestarted`, `TestDBManagerPanelPolicy`.
- Kimin neyi açabileceği: `TestDBManagerTargetFunction`,
  `TestDBManagerTargetEngineCheck`, `TestDBManagerPassRoute`,
  `TestDBManagerPassRefusesAPITokens`, `TestDBManagerNotLocalOnlyWithStanding`,
  `TestDBManagerPassLimitAuditAndOnePrepare`,
  `TestDBManagerPrepareOfANinthSubscriptionIsBusy`,
  `TestDBManagerEnterRegistersWithTheTool`, `TestDBManagerRegistrationAnswers`,
  `TestDBManagerRegistrationUnknownResults`, `TestDBManagerRegistrationBody`,
  `TestDBManagerControlClient`, `TestDBManagerEnterRefusalMemory`,
  `TestDBManagerPassRefusedUntilFixed`, `TestDBManagerOpensAWindowForEachRole`,
  `TestDBManagerNoMailBlockClosesOnlyPostgreSQL`.
- Kapanışlar ve durdurmalar: `TestDBManagerClockFigures`,
  `TestDBManagerWindowIdleIsFixedAtEnter`, `TestDBManagerSweepEndsOnRawChange`,
  `TestDBManagerSweepAdmissionTable`, `TestDBManagerSweepRecomputesTheList`,
  `TestDBManagerImmediateEnds`, `TestDBManagerImmediateEndsStayBesideTheirWriters`,
  `TestDBManagerEndsAreConfirmedThenStop`,
  `TestDBManagerEndsOfOneSubscriptionDoNotWaitForAnother`,
  `TestDBManagerOneSafetyStopCoversOnlyEarlierBindings`,
  `TestDBManagerEndsOwedAfterAStopAreSent`,
  `TestDBManagerEndOfAGoneRegistrationCarriesItsConnectEpoch`,
  `TestDBManagerHungInstanceStops`, `TestDBManagerStopPendingRefusesOpensAndClears`,
  `TestDBManagerUnusedStopAfterFiveMinutes`, `TestDBManagerUnnamedStartedWindowEnds`,
  `TestDBManagerSignInGoneEndsThatWindow`, `TestDBManagerAgentPanicsLeaveNothingHeld`,
  `TestDBManagerNothingGoesLiveOnceTheDoorCloses`,
  `TestDBManagerRegistrationIsNotSentOnceTheDoorCloses`.
- Panelin başlaması ve durması, aracın kurulumu:
  `TestDBManagerStartStopsEarlierInstances`, `TestDBManagerCleanStopIsBounded`,
  `TestDBManagerPanelStopOrder`, `TestDBManagerPlatformRefusalIsItsOwnState`,
  `TestDBManagerDoorFollowsTheToolsInstallation`,
  `TestDBManagerDoorFollowsARemovalWithinOneBeat`,
  `TestDBManagerDialAfterARemovalBesideThePanelIsTurnedOff`,
  `TestDBManagerDialsShareOneReadOfTheInstallation`,
  `TestDBManagerPassAfterARemovalBesideThePanelIsOff`,
  `TestDBManagerRemovalRefusesOpens`, `TestDBManagerRemovalThatFailsSaysBeingChanged`,
  `TestDBManagerToolRemovedBesideThePanelCoversEnds`.
- Durumlar ve sözler: `TestDBManagerStatesTable`,
  `TestDBManagerNotReachableWordsFollowTheReader`,
  `TestDBManagerAdministratorsWordsNameTheRealUnit`,
  `TestDBManagerNotAnsweringSaysTheSecondStep`, `TestDBManagerWordsNameNoPageNotBuilt`,
  `TestDBManagerScreens`, `TestDBManagerServiceWorkerUpgradeAndPanic`.
- Aracın birimleri ve posta engeli: `TestDBManagerInstancesCarryTheSMTPBlock`,
  `TestDBManagerOwnerRemovingTheSMTPBlockIsReducedProtection`,
  `TestDBManagerServerWithoutTheSMTPBlock`, `TestDBManagerBlockReturnsByItself`,
  `TestDBManagerFailedCheckDoesNotTakeTheBlockAway`, `TestDBManagerOwnersGuardIsNamed`,
  `TestDBManagerHelperCopyMustBeThisAgents`,
  `TestDBManagerStateAndPrepareNameFailedUnits`,
  `TestDBManagerFailedSocketNamesTheResultAlone`,
  `TestDBManagerEarlierTemplateIsReplacedAtTheNextRender`,
  `TestDBManagerExpectedCarriesTheSMTPBlock`, `TestDBManagerOwnerTakingOutTheSMTPBlock`,
  `TestDBManagerMissingBlockLinesCloseOpenUnlessTheOwnersFile`,
  `TestDBManagerSitesRulesAnswerAsBefore`,
  `TestOnlyTheDBManagerKindDeniesTheReleasesGroups`,
  `TestTheToolsTemplateCarriesTheLineOnce`, `TestEgressAnswerKeepsThreeAnswersApart`,
  `TestProbeTellsARefusalFromNoAnswer`,
  `TestEgressGuardTakesTheToolsInstancesOnlyFromTheirSlice`,
  `TestEgressGuardSkipsAnInstanceWithoutTheHelper`,
  `TestEgressGuardListsTheToolsInstances`, `TestEgressGuardGoesOnAfterAMisplacedInstance`,
  `TestEgressTakesTheToolsInstanceInItsOwnSlice`,
  `TestEgressRefusesLookAlikesOfTheToolsInstance`,
  `TestOnlyTheEgressCommandsTakeTheToolsInstance`,
  `TestEgressGuidanceForTheToolsInstance`, `TestEgressAddFailuresOfTheToolSayWhoActs`.
