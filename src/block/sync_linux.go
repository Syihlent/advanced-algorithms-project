//go:build linux

package block

import (
	"os"
	"syscall"
)

func datasync(f *os.File) error {
	return syscall.Fdatasync(int(f.Fd()))
}
