// The Turkish half of the screen catalogue part "vpnFilter"; ./en.ts defines its keys.
// "vpnFilter" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { VpnFilterScreenKey } from './en';

export const trVpnFilterScreens: Record<VpnFilterScreenKey, string> = {
    'vpn.reach': 'VPN, cihazlarınızın trafiğini internete taşır. Bu sunucunun özel ağına, sağlayıcının iç hizmetlerine ve başka hesapların VPN cihazlarına bu bağlantı üzerinden ulaşılamaz. Bu sunucunun internete sunduğu hizmetlere ise her yerden olduğu gibi ulaşılır.',
    'dashboard.audit.action.vpn.forward_filter.applied': 'VPN’e sınırı ekledi: cihazları yalnız internete ulaşır',
};
