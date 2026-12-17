// The Turkish half of the screen catalogue part "nodeSignature"; ./en.ts defines its keys.
// "nodeSignature" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { NodeSignatureScreenKey } from './en';

export const trNodeSignatureScreens: Record<NodeSignatureScreenKey, string> = {
    "err.node_signature_unreachable": "Node.js kurulmadı: indirme dosyası ya da onu kanıtlayan imza nodejs.org'dan alınamadı, bu yüzden hiçbir şey değiştirilmedi. Bu çoğunlukla bir ağ sorunudur: bu sunucunun nodejs.org'a ulaşabildiğini denetleyin, sonra yeniden deneyin.",
    "err.node_signature_refused": "Node.js kurulmadı: sağlama listesindeki imza yanlış ya da bu panelin tanımadığı bir anahtarla atılmış, bu yüzden hiçbir şey değiştirilmedi. Node.js'i başka bir kaynaktan kurmayın. Node.js yeni bir sürüm yayımcısı eklediyse yeni anahtarı bir CelikPanel güncellemesi getirir.",
    "err.node_archive_unverified": "Node.js kurulmadı: indirilen arşiv Node.js'in imzaladığı sağlama listesiyle uyuşmuyor, liste onu içermiyor ya da indirilen bir dosya Node.js'in yayımladığı her dosyadan büyük, bu yüzden hiçbir şey değiştirilmedi. Daha sonra yeniden deneyin; yine olursa Node.js'i başka bir kaynaktan kurmayın.",
};
