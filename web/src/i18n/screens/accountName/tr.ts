// The Turkish half of the screen catalogue part "accountName"; ./en.ts defines its keys.
// "accountName" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { AccountNameScreenKey } from './en';

export const trAccountNameScreens: Record<AccountNameScreenKey, string> = {
    'users.rename': 'Kullanıcı adını değiştir',
    'users.rename.dialogTitle': '{name} hesabının kullanıcı adını değiştirin',
    'users.rename.desc': 'Hesap bundan sonra yeni adla giriş yapar ve şu anki bütün oturumları kapanır. Kişiye yeni kullanıcı adını bildirin.',
    'users.rename.save': 'Kullanıcı adını kaydet',
    'users.rename.saving': 'Yeni kullanıcı adı kaydediliyor. Başka bir şey yapmanız gerekmiyor; birkaç saniye sürer.',
    'users.rename.outcomeUnknown': 'Yeni kullanıcı adının kaydedilip kaydedilmediği henüz bilinmiyor. Bu bir hata değil. Liste yeniden okundu; hâlâ eski adı gösteriyorsa yeniden deneyin.',
    'users.renamed': 'Kullanıcı adı {name} olarak değiştirildi. Kişiye bu adla giriş yapmasını söyleyin.',
    'account.username.title': 'Kullanıcı adı',
    'account.username.desc': 'Giriş yaptığınız ad. Değiştirdikten sonra yeni adla giriş yaparsınız; bu tarayıcıdaki oturum sürer, hesabınızın diğer bütün oturumları kapanır.',
    'account.username.change': 'Kullanıcı adını değiştir',
    'account.username.dialogTitle': 'Kullanıcı adınızı değiştirin',
    'account.username.current': 'Mevcut kullanıcı adı',
    'account.username.new': 'Yeni kullanıcı adı',
    'account.username.rule': '3 ile 32 karakter: İngilizce harfler, rakamlar, nokta (.), tire (-) ya da alt çizgi (_). Bir harf ya da rakamla başlar.',
    'account.username.password': 'Mevcut parola',
    'account.username.passwordHint': 'Kullanıcı adınızı yalnızca sizin değiştirebilmeniz için parolanız sorulur.',
    'account.username.save': 'Kullanıcı adını kaydet',
    'account.username.saving': 'Yeni kullanıcı adınız kaydediliyor. Başka bir şey yapmanız gerekmiyor; birkaç saniye sürer.',
    'account.username.outcomeUnknown': 'Yeni kullanıcı adınızın kaydedilip kaydedilmediği henüz bilinmiyor. Bu bir hata değil. Bu sayfadaki ad yeniden okundu; hâlâ eskisiyse yeniden deneyin.',
    'account.username.changed': 'Kullanıcı adınız değiştirildi. Bundan sonra {name} ile giriş yaparsınız.',
    'err.account_username_request_invalid': 'İstek okunamadı; hiçbir şey değiştirilmedi. Sayfayı yenileyip yeniden deneyin.',
    'err.account_username_invalid': 'Bu kullanıcı adı kullanılamaz; hiçbir şey değiştirilmedi. Kullanıcı adı 3 ile 32 karakter arasıdır: İngilizce harfler, rakamlar, nokta (.), tire (-) ya da alt çizgi (_); bir harf ya da rakamla başlar.',
    'err.account_username_reserved': 'Bu kullanıcı adı panelin kendisine ayrılmıştır; hiçbir şey değiştirilmedi. Başka bir ad girin.',
    'err.account_username_unchanged': 'Bu zaten hesabın kullanıcı adı; hiçbir şey değiştirilmedi.',
    'err.account_username_taken': 'Bu kullanıcı adını başka bir hesap kullanıyor; hiçbir şey değiştirilmedi. Başka bir ad girin.',
    'err.account_username_wrong_password': 'Mevcut parolanız doğru değil; hiçbir şey değiştirilmedi. Giriş yaptığınız parolayı girin.',
    'err.account_username_too_many_attempts': 'Çok fazla deneme yapıldı; hiçbir şey değiştirilmedi. Birkaç dakika bekleyip yeniden deneyin.',
    'err.account_username_changed_elsewhere': 'Bu kaydedilirken hesap başka bir yerde değiştirildi; hiçbir şey değiştirilmedi. Sayfayı yenileyip yeniden deneyin.',
};
