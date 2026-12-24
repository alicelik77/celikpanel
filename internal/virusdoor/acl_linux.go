package virusdoor

import (
	"encoding/binary"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// Connecting to a socket needs the right to write to its file, so the file's
// access list (POSIX ACL) lets the kernel refuse everybody else before they
// stand in the door's queue. It holds account numbers, never names. A site can
// read it.
const (
	aclName = "system.posix_acl_access"
	// The kernel takes 64 KiB: four bytes, four entries of every list, and
	// eight bytes for each account.
	aclMostAccounts = (64<<10-4)/8 - 4
)

// letIn lets the door's own account, root and these accounts connect, and
// nobody else. Where that cannot be set, everybody may connect and SO_PEERCRED
// alone decides.
func letIn(socket string, uids []uint32) error {
	err := setAccessList(socket, uids)
	if err == nil {
		return nil
	}
	if chmodErr := os.Chmod(socket, 0o666); chmodErr != nil {
		return fmt.Errorf("%w; %w", err, chmodErr)
	}
	return err
}

func setAccessList(socket string, uids []uint32) error {
	if len(uids) > aclMostAccounts {
		return fmt.Errorf("an access list holds at most %d accounts, and %d are listed", aclMostAccounts, len(uids))
	}
	const none = ^uint32(0)
	list := binary.LittleEndian.AppendUint32(nil, 2) // the format's version
	entry := func(tag, right uint16, id uint32) {
		list = binary.LittleEndian.AppendUint16(list, tag)
		list = binary.LittleEndian.AppendUint16(list, right)
		list = binary.LittleEndian.AppendUint32(list, id)
	}
	entry(0x01, 6, none) // the owner of the file
	for _, uid := range uids {
		entry(0x02, 6, uid)
	}
	entry(0x04, 0, none) // its group
	entry(0x10, 6, none) // the most an entry above can give
	entry(0x20, 0, none) // everybody else
	if err := unix.Setxattr(socket, aclName, list, 0); err != nil {
		return fmt.Errorf("set the access list of %s: %w", socket, err)
	}
	return nil
}
