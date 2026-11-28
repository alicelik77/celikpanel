// The Turkish half of the screen catalogue part "updateRefusals"; ./en.ts defines its keys.
// "updateRefusals" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { UpdateRefusalsScreenKey } from './en';

export const trUpdateRefusalsScreens: Record<UpdateRefusalsScreenKey, string> = {
    'err.PANEL_UPDATE_SITE_MOVE_RUNNING': 'Bir site sınırlarına taşınıyor ya da zamanlanmış görevleri değiştiriliyor; bu yüzden güncelleme başlatılmadı: panelin ajanını bunun ortasında durdururdu. Bitene kadar bekleyin, sonra güncellemeyi yeniden başlatın.',
    'err.PANEL_UPDATE_SITE_AUTO_MOVE_RUNNING': 'Şu anda bir site sınırlarının içine alınıyor; bu yüzden güncelleme başlatılmadı: panelin ajanını o taşımanın ortasında durdururdu. O taşıma yaklaşık 12 dakika içinde biter ve panel o arada başka site başlatmaz. Sonra güncellemeyi yeniden başlatın.',
    'err.PANEL_UPDATE_START_REFUSED': 'Bu sunucudaki güncelleme hizmeti bu güncellemeyi kabul etmedi; bu yüzden hiçbir şey başlatılmadı. Başka bir güncelleme sürüyorsa (örneğin başka bir tarayıcıdan başlatılmış bir güncelleme), bitmesini bekleyin. Sonra güncellemeleri yeniden denetleyin ve güncellemeyi başlatın; yine reddedilirse yönetici nedenini panelin günlüğünde okur (sudo journalctl -u celikpanel-panel).',
    'err.PANEL_UPDATE_STATUS_UNAVAILABLE': 'Sunucu bu güncelleme isteğinin zaten var olup olmadığını denetleyemedi: güncelleme hizmeti kendi kayıtlarını okuyamadı. Başladığı bilinen hiçbir şey yok. Bu sayfa isteğin durumunu okumayı sürdürür ve sonucunu burada gösterir; bu arada başka bir güncelleme başlatmayın. Birkaç dakika böyle kalırsa yönetici nedenini panelin günlüğünde okur (sudo journalctl -u celikpanel-panel).',
    'err.PANEL_UPDATE_STATUS_UNAVAILABLE.checked': 'Sunucu önce bu güncelleme isteğinin zaten var olup olmadığını denetleyemedi; ardından bu istek için hiçbir şeyin başlatılmadığını ve sonradan da başlayamayacağını doğruladı. Güncellemeyi yeniden başlatın. Aynı yanıt yine gelirse yönetici nedenini panelin günlüğünde okur (sudo journalctl -u celikpanel-panel).',
};
