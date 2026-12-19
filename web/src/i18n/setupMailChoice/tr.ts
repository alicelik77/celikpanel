// The Turkish half of the setup's own copy "setupMailChoice"; ./en.ts defines its keys.
// "setupMailChoice" kurulum metninin Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { SetupMailChoiceKey } from './en';

export const trSetupMailChoice: Record<SetupMailChoiceKey, string> = {
    'setup.mailChoice.title': 'Bu sunucu bir posta sunucusu olan Exim ile geldi. Bu sunucu hangi posta sunucusunu kullansın?',
    'setup.mailChoice.postfix': 'Postfix (önerilen)',
    'setup.mailChoice.postfixHelp': 'Exim kaldırılır ve bu kurulum e-postayı Postfix ile kurar.',
    'setup.mailChoice.remove': 'Exim’i kaldır…',
    'setup.mailChoice.keep': 'Exim kalsın',
    'setup.mailChoice.keepHelp': 'Exim olduğu gibi kalır ve onu siz yönetirsiniz. CelikPanel bu sunucuda e-posta kurmaz. Bunu daha sonra Bileşenler’de değiştirebilirsiniz.',
    'setup.mailChoice.terminal': 'Kendiniz bir terminalde kaldırın',
    'setup.mailChoice.pending': 'Exim’in son kaldırılmasının nasıl bittiği henüz bilinmiyor. Bu sayfa kendiliğinden denetlemeyi sürdürür; sayfayı yenilemeniz gerekmez.',
    'setup.mailChoice.confirmTitle': 'Exim kaldırılsın mı?',
    'setup.mailChoice.confirmIntro': 'CelikPanel Exim’i yalnız siz burada onaylarsanız kaldırır. Kaldırmanın sildikleri şunlardır:',
    'setup.mailChoice.stays': 'Exim paketlerinin oluşturduğu Debian-exim sistem hesabı sunucuda kalır.',
    'setup.mailChoice.after': 'Bundan sonra e-posta seçilebilir ve bu kurulum onu Postfix ile kurar.',
    'setup.mailChoice.refused': 'CelikPanel Exim’i buradan kaldıramaz: bu sunucuda bir şey ona hâlâ ihtiyaç duyuyor ya da paket yöneticisi Exim’den fazlasını kaldıracak. Hiçbir şey değiştirilmedi. Onu kendiniz bir terminalde kaldırın (komut sorunun altında); kaldırıldığında bu sayfa bunu kendiliğinden fark eder.',
    'setup.mailChoice.refusedOthers': 'Hiçbir şey değiştirilmedi. Kim işlem yapar: siz, sunucunun sahibi. Sonraki adım: önce o paketler hakkında karar verin. Ya onları kendiniz bir terminalde kaldırıp “Exim’i kaldır…” düğmesine yeniden basın ya da Exim’i sorunun altındaki komutla kendiniz kaldırın (paket yöneticisi o paketleri de listeler ve kaldırmadan önce sorar). Exim kaldırıldığında bu sayfa bunu kendiliğinden fark eder.',
    'setup.mailChoice.confirm': 'Exim’i kaldır',
    'setup.mailChoice.progress': 'Exim kaldırılıyor',
    'setup.mailChoice.step.check': 'Exim’in kaldırılabildiği denetleniyor',
    'setup.mailChoice.step.remove': 'Exim’in paketleri ve ayar klasörü kaldırılıyor',
    'setup.mailChoice.step.removeNote': 'Bu genellikle bir dakikadan kısa sürer. Bir şey yapmanız gerekmiyor.',
    'setup.mailChoice.step.firewall': 'Güvenlik duvarı güncelleniyor',
    'setup.mailChoice.step.refresh': 'Bu sunucunun programları yeniden okunuyor',
    'setup.mailChoice.done': 'Exim kaldırıldı. E-posta artık seçili ve bu kurulum onu Postfix ile kurar.',
    'setup.mailChoice.doneKept': 'Exim’in ayarlarında bulunan {n} dosyanızın kopyası, yalnız root’un okuyabildiği {dir} içinde.',
    'setup.mailChoice.keptTitle': 'Korunanlar',
    'setup.mailChoice.refusedNow': 'Exim kaldırılmadı.',
    'setup.mailChoice.blockedNext': 'Hiçbir şey değiştirilmedi. Kim işlem yapar: siz, sunucunun sahibi. Sonraki adım: nedenin söylediğini yapın, sonra “Exim’i kaldır…” düğmesine yeniden basın ya da Exim’i kendiniz bir terminalde kaldırın. Exim kaldırıldığında kurulum kendiliğinden devam eder.',
    'setup.mailChoice.failedNext': 'Kim işlem yapar: siz, sunucunun sahibi. Sonraki adım: kurulum sayfası Exim’in hâlâ kurulu olup olmadığını gösterir. Soru hâlâ oradaysa “Exim’i kaldır…” düğmesine yeniden basın ya da onu kendiniz bir terminalde kaldırın; soru gittiyse e-posta seçilebilir.',
    'setup.mailChoice.unknown': 'Exim kaldırılırken panelle bağlantı koptu ve nasıl bittiği henüz okunamadı. Hiçbir şey yeniden gönderilmedi. Kim işlem yapar: şimdilik kimse. Bu sayfa denetlemeyi sürdürür ve kaldırmayı ancak o kaldırmanın sonu bilinince yeniden sunar.',
};
