//go:build linux

package licensing

import (
	"errors"
	"io"
	"os"

	"github.com/alicelik/celikpanel/internal/licensing/operatorlicense"
	"golang.org/x/sys/unix"
)

// readOperatorFile reads the operator licence without following a link and
// accepts only a regular file owned by owner (root on a server), not
// writable by group or others, of at most operatorlicense.MaxFileSize bytes.
// A missing file is os.ErrNotExist; every refusal is an *operatorlicense.Error.
func readOperatorFile(path string, owner uint32) ([]byte, error) {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_NOCTTY, 0)
	switch {
	case errors.Is(err, unix.ENOENT):
		return nil, os.ErrNotExist
	case errors.Is(err, unix.ELOOP):
		return nil, &operatorlicense.Error{Reason: operatorlicense.ReasonNotRegular}
	case err != nil:
		return nil, &operatorlicense.Error{Reason: operatorlicense.ReasonUnreadable}
	}
	f := os.NewFile(uintptr(fd), path)
	defer f.Close()
	var st unix.Stat_t
	if err = unix.Fstat(fd, &st); err != nil {
		return nil, &operatorlicense.Error{Reason: operatorlicense.ReasonUnreadable}
	}
	switch {
	case st.Mode&unix.S_IFMT != unix.S_IFREG:
		return nil, &operatorlicense.Error{Reason: operatorlicense.ReasonNotRegular}
	case st.Uid != owner:
		return nil, &operatorlicense.Error{Reason: operatorlicense.ReasonNotRootOwned}
	case st.Mode&0o022 != 0:
		return nil, &operatorlicense.Error{Reason: operatorlicense.ReasonWritable}
	case st.Size > operatorlicense.MaxFileSize:
		return nil, &operatorlicense.Error{Reason: operatorlicense.ReasonTooLarge}
	}
	data, err := io.ReadAll(io.LimitReader(f, operatorlicense.MaxFileSize+1))
	if err != nil {
		return nil, &operatorlicense.Error{Reason: operatorlicense.ReasonUnreadable}
	}
	if len(data) > operatorlicense.MaxFileSize {
		return nil, &operatorlicense.Error{Reason: operatorlicense.ReasonTooLarge}
	}
	return data, nil
}
