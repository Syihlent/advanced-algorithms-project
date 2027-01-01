package wal

import(
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

const(
	fragHeader = 3
	full = 1
	first = 2
	middle = 3
	last = 4
	metaMagic = 0x57414C4D
)

var canary = []byte{0xCA, 0xFE, 0xBA, 0xBE}

type Position struct{
	Seg uint64
	Block int
	Off int
}


type WAL struct{
	bm  *block.Manager
	dir string
	segBlocks int
	pos Position
	bug []byte
	err error
}

func Open(bm *block.Manager, dir string, segBlocks int) (*WAL, error){
	if err := os.MkdirAll(dir, 0o755); err != nil{
		return nil, err
	}
	return &WAL{bm: bm, dir: dir, segBlocks: segBlocks, pos: Position{Seg: 1}, buf:make([]byte, bm.blockSize())}, nil
}

func(w *WAL) segPath(n uint64) string{
	return filepath.Join(w.dir, fmt.Sprintf("wal_%010d.log", n))
}

func(w *WAL) metaPath() string{
	return filepath.Join(w.dir, "wal.meta")
}


func(w *WAL) segments() ([uint64, error]){
	names, err := filepath.Glob(filepath.Join(w.dir, "wal_*.log"))
	if err != nil{
		return nil, err
	}
}