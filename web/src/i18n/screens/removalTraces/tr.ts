// The Turkish half of the screen catalogue part "removalTraces"; ./en.ts defines its keys.
// "removalTraces" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { RemovalTracesScreenKey } from './en';

export const trRemovalTracesScreens: Record<RemovalTracesScreenKey, string> = {
    // Kaldırmadan önce sistemin kendi izleri (D-038 §13).
    'services.removal.traces.title': 'Bu sunucuda CelikPanel dışında bulunanlar — bunlar {name} bileşenini kullanır ve kaldırılınca çalışmaz:',
    'services.removal.traces.webConfig': '{path}, satır {line}: web sunucusu istekleri {endpoint} adresine verir',
    'services.removal.traces.unit': '{unit} hizmeti ona bağlı ({relation})',
    'services.removal.traces.process': '{process} (süreç {pid}) şu anda ona bağlı ({endpoint})',
    'services.removal.traces.next': 'Bunları CelikPanel kurmadı ve değiştirmez. Sunucu sahibi önce her birine bakar — başka bir şeyi kullanacak biçimde değiştirir ya da kaldırır — sonra {name} bileşenini kaldırır.',
    'services.removal.traces.none': 'Sunucunun kendi izlerinde de CelikPanel’in bildiği hiçbir şey {name} bileşenini kullanmıyor: hiçbir web sunucusu yapılandırması ona yönelmiyor, sizin hiçbir hizmetiniz ona bağlı değil ve şu anda ona bağlı yerel bir program yok.',
    'services.removal.traces.partial': 'Sunucunun kendi izlerinin bir kısmı okunamadı ({sources}); gösterilen, okunabilenlerdir.',
    'services.removal.traces.source.web_config': 'web sunucusu yapılandırması',
    'services.removal.traces.source.units': 'hizmet dosyaları',
    'services.removal.traces.source.connections': 'açık bağlantılar',
};
