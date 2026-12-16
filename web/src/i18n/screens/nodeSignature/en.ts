// SCREEN catalogue part "nodeSignature" (16 December 2026, D-054): why a Node.js
// download was not installed, one sentence per reason (it could not be fetched;
// its signature is wrong or made by a key this panel does not know; the archive
// does not match the checksum list Node.js signed), and the note said when an
// older release of the same line was installed in place of a refused one. A part
// of its own, because "errors", where coded refusals live, is at its budget, and
// the four sentences belong together; no part's budget is raised.
//
// "nodeSignature" ekran parçası: bir Node.js indirmesinin neden kurulmadığı ve
// reddedilen sürümün yerine aynı hattın eski bir sürümü kurulduğunda söylenen not.

export const enNodeSignatureScreens = {
    "err.node_signature_unreachable": "Node.js was not installed: its download or the signature that proves it could not be fetched from nodejs.org, so nothing was changed. This is usually a network problem: check that this server can reach nodejs.org, then try again.",
    "err.node_signature_refused": "Node.js was not installed: the signature on its checksum list is wrong or was made by a key this panel does not know, so nothing was changed. Do not install Node.js from another source. If Node.js has added a new releaser, a CelikPanel update brings the new key.",
    "err.node_archive_unverified": "Node.js was not installed: the downloaded archive does not match the checksum list Node.js signed, or that list does not name it, so nothing was changed. Try again later; if it happens again, do not install Node.js from another source.",
    "services.nodeSignature.steppedDown": "Node.js {version} was not installed: the signature on its checksum list is wrong or was made by a key this panel does not know. Node.js {installed}, the newest release of the same line whose signature verified, is installed. Do not install {version} from another source; if Node.js has added a new releaser, a CelikPanel update brings the new key.",
} as const;

export type NodeSignatureScreenKey = keyof typeof enNodeSignatureScreens;
