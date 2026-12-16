// The Turkish half of the screen catalogue part "licenseFile"; ./en.ts defines its keys.
// "licenseFile" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { LicenseFileScreenKey } from './en';

export const trLicenseFileScreens: Record<LicenseFileScreenKey, string> = {
    "license.operator.title": "Bu sunucu kendisi için imzalanmış bir lisansla çalışıyor",
    "license.operator.help": "Sahibi: {holder}. {until} tarihine kadar geçerli. Bu lisans sunucuya yerleştirilmiş bir dosyadır; çevrimiçi denetlenmez ve geçerli olduğu sürece panel lisans hizmetine bağlanmaz.",
    // A license file is never checked online: its clock is compared with the date the file was signed.
    "license.clockBehind.operatorHelp": "Bu sunucunun saati lisans dosyasının imzalandığı tarihten daha erken ya da geri alınmış, bu yüzden lisans doğrulanamıyor. Siteler, e-posta, DNS ve zamanlanmış görevler çalışmaya devam eder. Sunucu yöneticisi saat eşitlemesini açmalı (örneğin: timedatectl set-ntp true) ya da saati düzeltmeli, sonra Tekrar kontrol et düğmesine basmalıdır.",
    "license.operator.soonTitle": "Bu sunucunun lisans dosyası {until} tarihinde bitiyor",
    "license.operator.soonHelp": "Bu tarihten önce sunucunun sahibi operator-licence aracıyla bu sunucu için yeni bir lisans dosyası imzalar ve root olarak sunucuya yerleştirir. Panel yeni dosyayı bir sonraki istekte okur; başka hiçbir şey değişmez.",
    "license.operator.expiredHelp": "Bu sunucunun lisans dosyasının süresi bitti. Sunucunun sahibi bu sunucu için imzalanmış yeni bir lisans dosyası yerleştirir ya da aşağıya bir lisans anahtarı girebilirsiniz. Biri geçerli olur olmaz panel yeniden açılır. Siteler, posta, DNS ve zamanlanmış görevler çalışmaya devam eder.",
    "license.operatorFile.title": "Bu sunucu için bir lisans dosyası var ama kabul edilmedi",
    "license.operatorFile.note": "Hiçbir şey değişmedi: bu dosya hiçbir şeyi açmaz ve burada gösterilen lisans eskisi gibi değerlendirilir.",
    "license.operatorFile.malformed": "Dosya bozuk ya da eksik. Sunucunun sahibi bu sunucu için yeni bir dosya imzalar ve yeniden yerleştirir; panel onu bir sonraki istekte okur.",
    "license.operatorFile.unknown_format": "Dosya bu panel sürümünün okumadığı türden. Sunucunun sahibi bu sürüme uyan operator-licence aracıyla yeni bir dosya imzalar ya da paneli günceller; panel dosyayı bir sonraki istekte okur.",
    "license.operatorFile.bad_signature": "Dosyanın imzası bu panel sürümünün güvendiği anahtarla uyuşmuyor. Sunucunun sahibi doğru anahtarla yeni bir dosya imzalar ve yeniden yerleştirir; panel onu bir sonraki istekte okur.",
    "license.operatorFile.other_server": "Dosya başka bir sunucu için imzalanmış. Sunucunun sahibi bu sunucunun makine kimliğiyle (cat /etc/machine-id) bir dosya imzalar ve yeniden yerleştirir; panel onu bir sonraki istekte okur.",
    "license.operatorFile.no_key": "Bu panel sürümü lisans dosyaları için anahtar taşımıyor, bu yüzden hiçbir dosya kabul edilemez. Paneli güncelleyerek anahtarı taşıyan bir CelikPanel sürümünü kurun; dosya ondan sonraki istekte okunur.",
    "license.operatorFile.not_regular": "Dosya bir bağlantı ya da sıradan bir dosya değil. Sunucunun sahibi onu operator-licence aracının yazdırdığı komutla sıradan bir dosya olarak yeniden yerleştirir; panel onu bir sonraki istekte okur.",
    "license.operatorFile.not_root_owned": "Dosyanın sahibi root değil. Sunucunun sahibi onu operator-licence aracının yazdırdığı komutla (sahip root, grup celikpanel, izin 0640) yeniden yerleştirir; panel onu bir sonraki istekte okur.",
    "license.operatorFile.writable": "Dosyayı root dışındaki kullanıcılar değiştirebiliyor. Sunucunun sahibi root olarak şunu çalıştırır: chmod 0640 /etc/celikpanel/operator-license.json; panel dosyayı bir sonraki istekte okur.",
    "license.operatorFile.too_large": "Dosya bir lisans dosyasının olabileceğinden büyük. Sunucunun sahibi operator-licence aracının yazdığı dosyayı yeniden yerleştirir; panel onu bir sonraki istekte okur.",
    "license.operatorFile.unreadable": "Panel dosyayı okuyamadı. Sunucunun sahibi onu operator-licence aracının yazdırdığı komutla (sahip root, grup celikpanel, izin 0640) yeniden yerleştirir; panel onu bir sonraki istekte okur.",
};
