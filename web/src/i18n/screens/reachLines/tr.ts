// The Turkish half of the screen catalogue part "reachLines"; ./en.ts defines its keys.
// "reachLines" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { ReachLinesScreenKey } from './en';

export const trReachLinesScreens: Record<ReachLinesScreenKey, string> = {
    'pnow.reach_not_run.title': 'Panel açıldıktan sonra erişim tablosu yerine konmadı',
    'pnow.reach_not_run.body': 'Sunucu meşgul kaldı ya da ajan yanıt vermedi; bu yüzden web sitelerinin bu sunucuda nelere ulaşabileceği henüz sınırlanmadı. Siteler çalışmaya devam ediyor. Tekrar dene’ye basın; yine olmazsa nedenini ajanın günlüğü söyler (sudo journalctl -u celikpanel-agent | grep "site reach").',
    'pnow.reach_not_run.action': 'Tekrar dene',
    'pnow.reach_turned_off.body_removed': 'celikpanel-reach.service dosyası bu sunucudan silindi ve tablo yüklü değil; bu yüzden bu sunucudaki web sitelerinin burada nelere ulaşabileceği sınırlı değil ve programları her portta yanıt verebilir. CelikPanel onu kapalı bırakır. Yeniden aç’a basın: CelikPanel dosyayı yeniden yazar, hizmeti açar ve tabloyu yükler.',
    'pnow.reach_off_loaded.title': 'Erişim tablosu bir sonraki yeniden başlatma için kapatıldı, ama hâlâ yürürlükte',
    'pnow.reach_off_loaded.body': 'celikpanel-reach.service kapatıldı, ama tablo hâlâ yüklü: sınırları sunucu yeniden başlayana kadar geçerli ve CelikPanel bu arada yeni programların portlarını eklemeye devam ediyor. Yeniden başlatmadan sonra siteler artık sınırlı olmaz. Korumak için Yeniden aç’a basın. Kapatmayı şimdi tamamlamak için sunucuda şunu çalıştırın: sudo systemctl disable --now celikpanel-reach-guard.timer && sudo nft delete table inet celikpanel_reach',
    'pnow.reach_off_loaded.body_removed': 'celikpanel-reach.service dosyası bu sunucudan silindi, ama tablo hâlâ yüklü: sınırları sunucu yeniden başlayana kadar geçerli ve CelikPanel bu arada yeni programların portlarını eklemeye devam ediyor. Korumak için Yeniden aç’a basın: CelikPanel dosyayı yeniden yazar ve hizmeti açar. Kapatmayı şimdi tamamlamak için sunucuda şunu çalıştırın: sudo systemctl disable --now celikpanel-reach-guard.timer && sudo nft delete table inet celikpanel_reach',
    'pnow.reach_off_loaded.action': 'Yeniden aç',
    'pnow.reach_kept_sets_missing.title': 'Yeni siteler ve programlar erişim tablosuna eklenmiyor',
    'pnow.reach_kept_sets_missing.body': 'CelikPanel’in koruduğu değiştirilmiş {domain} dosyasında CelikPanel’in güncel tuttuğu kümeler yok (nft: {other}); bu yüzden yeni programlar başlatılmıyor ve yeni siteler sınırlanmıyor. CelikPanel’in metnini geri koyun ya da bu kümeleri kendi sürümünüze ekleyin, sonra Tekrar dene’ye basın.',
    'pnow.reach_kept_sets_missing.action': 'Tekrar dene',
    'pnow.reach_start_refused.title': '{domain} sitesinin bir programı başlatılmadı',
    'pnow.reach_start_refused.title_stopped': '{domain} sitesinin durmuş bir programının erişim tablosunda henüz yeri yok',
    'pnow.reach_start_refused.body_set': 'nft yüklü erişim tablosunu değiştiremedi; bu yüzden {other} portundaki program başlatılmadı: {detail}. Tekrar dene’ye basın: CelikPanel tabloyu kayıtlarından yeniden yükler; sonra programı sitenin sayfasından başlatın.',
    'pnow.reach_start_refused.body_record': 'CelikPanel bu sunucuda erişim tablosu kaydını yazamadı; bu yüzden {other} portundaki program başlatılmadı: {detail}. Diskte yer olduğunu denetleyin (df -h /), Tekrar dene’ye basın, sonra programı sitenin sayfasından başlatın.',
    'pnow.reach_start_refused.body_kept_file': 'Erişim tablosu dosyası bu sunucuda değiştirildi ve CelikPanel onu olduğu gibi korur; dosyada {other} portu yok, bu yüzden program başlatılmadı. CelikPanel’in metnini geri koyun ya da portu dosyaya ekleyin, Tekrar dene’ye basın, sonra programı sitenin sayfasından başlatın.',
    'pnow.reach_start_refused.body_port_held': '{other} portundaki program başlatılmadı: {detail}. Sonra programı sitenin sayfasından başlatın.',
    'pnow.reach_start_refused.body_stopped': '{other} portundaki program durmuş kalıyor ve yeri yazılamadı: {detail}. Durduğu sürece hiçbir şey reddedilmez; başlatıldığında yerini alır. Şimdi yazmak için Tekrar dene’ye basın.',
    'pnow.reach_start_refused.action': 'Tekrar dene',
    'pnow.reach_start_refused.open': 'Siteyi aç',
    'pnow.reach_owner_entry_unused.title': 'Erişim tablosuna eklemeleriniz hiçbir sitenin sahip olmadığı bir hesabı anıyor',
    'pnow.reach_owner_entry_unused.body': '{domain} dosyası {value} numaralı hesaba {other} portlarını veriyor, ama bu sunucuda şu anda o hesaba sahip bir web sitesi yok (sitesi silindi). Daha sonra bu numarayla açılan bir site onları alır. Gerekmiyorlarsa satırı silin, sonra sunucuda şunu çalıştırın: sudo nft delete table inet celikpanel_reach && sudo systemctl restart celikpanel-reach.service',
    'pnow.reach.turnOnProgress': 'Erişim tablosu yeniden açılıyor',
    'pnow.reach.turnOnStep': 'CelikPanel eksik olanı yazıyor, celikpanel-reach.service ile koruyucusunu açıyor ve tabloyu yüklüyor',
    'pnow.reach.turnedOn': 'Erişim tablosu açık ve yüklü.',
};
