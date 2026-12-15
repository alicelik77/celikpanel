// The Turkish half of the copy of "Enter current password"; ./en.ts defines its keys.
// "Şu anki parolayı gir" metninin Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { DbManagerPasswordKey } from './en';

export const trDbManagerPassword: Record<DbManagerPasswordKey, string> = {
    'dbmpw.offer': 'Şu anki parolayı gir',
    'dbmpw.second': 'Bilmiyor musunuz? Yeni bir parola verin. Eski parolayı kullanan siteler ve programlar, yenisini onlara verene kadar bağlanamaz.',
    'dbmpw.title': 'Şu anki parolayı gir',
    'dbmpw.intro': '{user} veritabanı kullanıcısının şu anki parolasını yazın. Panel onu veritabanıyla dener ve yalnız veritabanı kabul ederse saklar. Veritabanı sunucusunda hiçbir şey değişmez.',
    'dbmpw.field': 'Şu anki parola',
    'dbmpw.check': 'Dene ve sakla',
    'dbmpw.cancel': 'Vazgeç',
    'dbmpw.close': 'Kapat',
    'dbmpw.typeFirst': 'Denemek için parolayı yazın.',
    'dbmpw.stepCheck': 'Parola veritabanıyla deneniyor',
    'dbmpw.stepKeep': 'Parola panelde saklanıyor',
    'dbmpw.kept': 'Veritabanı parolayı kabul etti ve panel onu saklıyor. Artık Aç’a basabilirsiniz.',
    'dbmpw.unknown': 'Panel yanıt vermedi; bu yüzden parolanın saklanıp saklanmadığı bilinmiyor. Bu pencereyi kapatın; veritabanının satırı Aç’ın şimdi çalışıp çalışmadığını gösterir.',
    'dbmpw.refused': 'Panel bu isteği kabul etmedi; bu yüzden hiçbir şey saklanmadı. Bu pencereyi kapatın; veritabanının satırı ne yapılacağını söyler.',
};
