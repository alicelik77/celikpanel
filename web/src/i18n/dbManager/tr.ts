// The Turkish half of the database tool's copy; ./en.ts defines its keys.
// Veritabanı aracı metninin Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { DbManagerKey } from './en';

export const trDbManager: Record<DbManagerKey, string> = {
    'dbm.title': 'Veritabanı aracı',
    'dbm.hint': 'Bu veritabanının tablolarını tarayıcınızda görün ve değiştirin. Araç veritabanının kullanıcısıyla açılır; parola yazmanız gerekmez.',
    'dbm.idle': 'Veritabanı aracı 4 saat kullanılmadığında kapanır.',
    'dbm.open': 'Aç',
    'dbm.openLabel': '{name} veritabanını veritabanı aracında aç',
    'dbm.opening': 'Veritabanı aracı açılıyor…',
    'dbm.signingIn': '{user} olarak giriş yapılıyor…',
    'dbm.blocked': 'Tarayıcınız pencereyi açmadı. Veritabanı aracını açmak için düğmeye basın.',
    'dbm.policy': 'Tarayıcınız pencerenin veritabanı aracını açmasını durdurdu. Açmak için düğmeye basın.',
    'dbm.blockedButton': 'Veritabanı aracını aç',
    'dbm.reload': 'Tarayıcınız bu sayfanın veritabanı aracını açmasına izin vermedi. Sayfayı yeniden yükleyin, sonra Aç’a yeniden basın.',
    'dbm.pageFailed': 'Yeni pencere panelin sayfasını göstermedi; bu yüzden veritabanı aracı açılmadı. Aç’a yeniden basın; yine olursa panele yeniden giriş yapın.',
    'dbm.noAnswer': 'Panel yanıt vermedi; bu yüzden veritabanı aracı açılmadı. Bağlantıyı denetleyin, sonra Aç’a yeniden basın.',
    'dbm.badAnswer': 'Panelin yanıtı veritabanı aracının kendi adresini göstermedi; bu yüzden hiçbir şey açılmadı. Aç’a yeniden basın; yine olursa yöneticinize söyleyin.',
    'dbm.tooMany': 'Aç’a kısa sürede çok sık basıldı. Bir dakika bekleyin, sonra Aç’a yeniden basın.',
    'dbm.hostInvalid': 'Veritabanı aracı yalnız panel kendi adıyla açıldığında açılır. Paneli adıyla açın, sonra Aç’a yeniden basın.',
    'dbm.refused': 'Panel veritabanı aracını açmadı. Panele yeniden giriş yapın, sonra Aç’a yeniden basın.',
    'dbm.reading': 'Veritabanı aracının durumu okunuyor…',
    'dbm.unread': 'Veritabanı aracının durumu okunamadı. Hiçbir şey değiştirilmedi.',
    'dbm.checkAgain': 'Yeniden denetle',
    'dbm.waitOver': 'Henüz hazır değil. Durumunu bir kez daha okumak için Yeniden denetle’ye basın.',
    'dbm.fix.setNewPassword': 'Yeni parola ver',
    'dbm.fix.components': 'Bileşenler’i aç',
    'dbm.fix.engine': '{engine} sayfasını aç',
    'dbm.offer.button': 'Veritabanı aracını çalıştır',
    'dbm.offer.waiting': 'Panel veritabanı aracının portunu açıyor. Bir şey yapmanız gerekmez; hazır olur olmaz Aç çalışır.',
    'dbm.offer.ready': 'Veritabanı aracı çalışıyor. Artık Aç’a basabilirsiniz.',
    'dbm.entry.version': 'Sürüm {version}',
};
