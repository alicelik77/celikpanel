//go:build !linux

package main

import (
	"context"
	"errors"
	"io"
)

var runPasswordCheckClient = func(ctx context.Context, account passwordCheckAccount, argv []string, env []string, stdin io.Reader) (string, error) {
	return "", errors.New("checking a database password is supported on Linux only")
}
