//go:build !linux

package enginebridge

import "net"

func connectionOfRoot(net.Conn) bool { return false }
