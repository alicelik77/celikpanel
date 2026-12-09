// The Turkish half of the screen catalogue part "vpnFilter"; ./en.ts defines its keys.
// "vpnFilter" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { VpnFilterScreenKey } from './en';

export const trVpnFilterScreens: Record<VpnFilterScreenKey, string> = {
    'vpn.reach': 'VPN, cihazlarınızın internet trafiğini bu sunucu üzerinden taşır. Sunucunun özel ağındaki adreslere, sağlayıcının iç hizmetlerine ve başka hesapların VPN cihazlarına bu bağlantı üzerinden ulaşılamaz.',
    'pnow.vpn_forward_owner_changed.title': 'VPN cihazlarını henüz sınırlamıyor',
    'pnow.vpn_forward_owner_changed.body': '{other} sunucuda değiştirildiği için CelikPanel onu değiştirmedi. Sınır yerine gelene kadar bu sunucunun VPN’ine bağlı cihazlar sunucunun özel ağına, sağlayıcının iç hizmetlerine (169.254.169.254 dahil) ve birbirlerine ulaşabilir. Sunucunun sahibi bu satırı, henüz yoksa, /etc/wireguard/wg0.conf dosyasında [Interface] altına, masquerade ile biten PostUp satırının arkasına ekler: {domain} Sonra VPN’i sudo systemctl restart wg-quick@wg0 ile yeniden başlatır; cihazlar kendiliğinden yeniden bağlanır. Bu satır, sınır görüldüğünde kendiliğinden kalkar.',
    'pnow.vpn_forward_owner_changed.action': 'VPN’i aç',
    'pnow.vpn_forward_failed.title': 'VPN cihazlarını sınırlama işi bitmedi',
    'pnow.vpn_forward_failed.body': 'CelikPanel bu sunucunun VPN’ine sınırı eklemeyi bitiremedi: {other}. VPN çalışmaya devam ediyor ve hiçbir cihazın bağlantısı kesilmedi. Sınır yerine gelene kadar cihazlar sunucunun özel ağına, sağlayıcının iç hizmetlerine ve birbirlerine ulaşabilir. CelikPanel bir sonraki başlangıcında yeniden dener. Sınırı şimdi eklemek için yönetici bu satırı /etc/wireguard/wg0.conf dosyasında [Interface] altına, masquerade ile biten PostUp satırının arkasına koyar: {domain} Sonra sudo systemctl restart wg-quick@wg0; cihazlar kendiliğinden yeniden bağlanır. Bu satır, sınır görüldüğünde kendiliğinden kalkar.',
    'pnow.vpn_forward_failed.action': 'VPN’i aç',
    'dashboard.audit.action.vpn.forward_filter.applied': 'VPN’e sınırı ekledi: cihazları yalnız internete ulaşır',
};
