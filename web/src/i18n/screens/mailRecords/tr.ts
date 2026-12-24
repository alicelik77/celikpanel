// The Turkish half of the screen catalogue part "mailRecords"; ./en.ts defines its keys.
// "mailRecords" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { MailRecordsScreenKey } from './en';

export const trMailRecordsScreens: Record<MailRecordsScreenKey, string> = {
    'mailauth.status.incomplete': 'Eksiği var',
    'mailauth.status.review': 'Sizin bakmanız gerekiyor',
    'mailauth.value.now': 'Şu anki',
    'mailauth.value.new': 'Yeni değer',
    'mailauth.value.needs': 'Bu sunucu için gereken',
    'mailauth.update': 'DNS’te güncelle',
    'mailauth.updated': 'Kayıt DNS’te güncellendi; bu addaki öteki kayıtlara dokunulmadı.',
    'mailauth.spf.incomplete': 'Kayıtta bu sunucunun şu adresi yok: {ips}. Buradan giden posta spam klasörüne düşebilir.',
    'mailauth.spf.incompleteHere': '“DNS’te güncelle” yalnız eksik olanı ekler; kayıttaki diğer her şey ve bu addaki öteki TXT kayıtları olduğu gibi kalır.',
    'mailauth.spf.incompleteElsewhere': 'DNS sağlayıcınızda bu kaydı yeni değerle değiştirin; ikinci bir SPF kaydı eklemeyin.',
    'mailauth.spf.several': '{name} adında birden çok SPF kaydı var; alıcılar böyle olunca hiçbirini kullanmaz. CelikPanel hangisinin kalacağını bilemez, bu yüzden hiçbirini değiştirmez. DNS kayıtlarında yalnız birini bırakın ve ötekilerde izin verilenleri ona ekleyin; bu sunucu için bir şey eksik kalırsa bu kart gösterir.',
    'mailauth.spf.redirect': 'Bu kayıt başka bir alan adının SPF kaydını kullanıyor (redirect=) ve orada bu sunucunun şu adresi yok: {ips}. CelikPanel böyle bir kaydı değiştirmez. Aşağıda gerekeni, yönlendirilen kayda ya da DNS kayıtlarından bu kayda siz ekleyin.',
    'mailauth.spf.lookups': 'Bu kayıt alıcılara 10’dan çok DNS sorgusu yaptırıyor. Sınır 10’dur; alıcılar böyle bir kaydı geçersiz sayar. CelikPanel onu değiştirmez. DNS kayıtlarında artık kullanmadığınız include: bölümlerini kaydın içinden çıkarın, sonra bu sayfaya yeniden bakın.',
    'mailauth.spf.unreadable': 'Bu SPF kaydında ya da içinde kullandığı başka bir kayıtta yazım hatası var; alıcılar onu geçersiz sayabilir. CelikPanel ne istendiğini bilemez, bu yüzden değiştirmez. Kaydı DNS kayıtlarında siz düzeltin.',
    'mailauth.dmarc.several': '{name} adında birden çok DMARC kaydı var; alıcılar böyle olunca hiçbirini kullanmaz. CelikPanel hiçbirini değiştirmez. DNS kayıtlarında yalnız birini bırakın.',
    'mailauth.dmarc.unreadable': 'Bu DMARC kaydında yazım hatası var. CelikPanel ne istendiğini bilemez, bu yüzden değiştirmez. Kaydı DNS kayıtlarında siz düzeltin.',
    'mailauth.dmarc.keeps': 'Yalnız politika değişir; kayıttaki diğer her şey, örneğin rapor adresi, olduğu gibi kalır.',
    'mailauth.refused.review': 'Hiçbir şey değiştirilmedi: oradaki kayıt güvenle tamamlanamıyor. Nedenini ve ne yapacağınızı kart gösteriyor.',
    'mailauth.refused.changed': 'Hiçbir şey değiştirilmedi: kayıt artık ekranda gösterilen değil. Kart yeniden okundu; bakıp bir kez daha basın.',
    'mailauth.refused.owners': 'Hiçbir şey değiştirilmedi: bu adda başka bir DKIM kaydı var ve korunuyor. O kaydı kullanmıyorsanız önce DNS kayıtlarından silin.',
    'mailauth.ownerRecord': 'Bölgede {name} adında farklı bir DKIM kaydı zaten var; CelikPanel onu korudu. Posta bu sunucunun anahtarıyla imzalanıyor; kayıt eşleşene kadar alıcılar imzayı doğrulayamaz. CelikPanel o kaydı değiştirmez: kullanmıyorsanız DNS kayıtlarından silin, sonra buradaki kaydı ekleyin.',
};
