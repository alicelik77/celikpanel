// The Turkish half of the screen catalogue part "vpnFilter"; ./en.ts defines its keys.
// "vpnFilter" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { VpnFilterScreenKey } from './en';

export const trVpnFilterScreens: Record<VpnFilterScreenKey, string> = {
    'vpn.reach': 'VPN, cihazlarınızın trafiğini internete taşır. Cihazlarınız bu bağlantı üzerinden bu sunucunun özel ağına, bulut sağlayıcısının meta veri hizmetine ve başka hesapların VPN cihazlarına ulaşamaz. Bu sunucunun kendi web sitelerine ve postasına ulaşılmaya devam edilir.',
    'dashboard.audit.action.vpn.forward_filter.applied': 'VPN’e sınırı ekledi: cihazları yalnız internete ulaşır',
};
