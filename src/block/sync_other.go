//go:build !linux

package block

import (
	"os"
)

func datasync(f *os.File) error {
	return f.Sync()
}
