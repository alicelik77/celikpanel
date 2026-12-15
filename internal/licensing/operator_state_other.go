//go:build !linux

package licensing

import (
	"errors"
	"os"

	"github.com/alicelik/celikpanel/internal/licensing/operatorlicense"
)

// readOperatorFile: CelikPanel servers are Linux. Elsewhere (the FreeBSD
// compile check, development machines) a present file is never accepted,
// because its owner and mode cannot be checked the same way.
func readOperatorFile(path string, _ uint32) ([]byte, error) {
	if _, err := os.Lstat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, os.ErrNotExist
		}
		return nil, &operatorlicense.Error{Reason: operatorlicense.ReasonUnreadable}
	}
	return nil, &operatorlicense.Error{Reason: operatorlicense.ReasonUnreadable}
}
