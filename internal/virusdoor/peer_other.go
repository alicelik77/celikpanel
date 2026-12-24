//go:build !linux

package virusdoor

import (
	"errors"
	"net"
)

func peerUID(*net.UnixConn) (uint32, error) {
	return 0, errors.New("the account behind a connection is read on Linux only")
}

func letIn(string, []uint32) error {
	return errors.New("a socket's access list is set on Linux only")
}
