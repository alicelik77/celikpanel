// Command operator-pin-check refuses to package a release whose panel would
// carry no usable operator licence key (internal/licensing
// OperatorPublicKeyHex empty, malformed, of small order or the licence
// service's own key). make dist runs it before anything is built. It reads no
// file, flag or environment variable: it judges the constant compiled into it
// by the same rule the panel uses.
//
// Kullanılabilir operatör lisansı anahtarı taşımayan bir sürümün paketlenmesini
// reddeder; make dist her şeyden önce çalıştırır.
package main

import (
	"encoding/hex"
	"fmt"
	"io"
	"os"

	"github.com/alicelik/celikpanel/internal/licensing"
)

func main() { os.Exit(check(os.Stdout, os.Stderr)) }

func check(out, errOut io.Writer) int {
	key, err := licensing.OperatorKey()
	if err != nil {
		fmt.Fprintf(errOut, "%s\n",
			"refused: this release would carry no usable operator licence key ("+err.Error()+").\n"+
				"Why: without it no server can run on a licence file signed for it, so nothing was built or packaged.\n"+
				"Next: the key holder prints the public half with `operator-licence public` on his own computer; set\n"+
				"OperatorPublicKeyHex in internal/licensing/operator.go to those 64 hex characters, commit, and run make dist again.")
		return 1
	}
	fmt.Fprintf(out, "operator licence key pinned: %s\n", hex.EncodeToString(key))
	return 0
}
