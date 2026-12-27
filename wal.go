package main

import "sync"

// uint8 da ne bismo trosili bajtove
type RecordType uint8

const(
	// RecordPut RecordType = 1; RecordDelete RecordType = 2
	RecordPut RecordType = iota + 1
	RecordDelete
)

type Entry struct{
	Type RecordType
	Key string
	Value []byte
}	

type Config struct{
	// direktorijum, gde se upisuje
	Dir string
	// prefix: wal (npr. wal_0001)
	Prefix string
	SegBlocks int
}

type Position struct{
	Seg uint64
	Block int
	Off int
}


// placeholder za menager, menja se kasnije
type BlockStore interface {
	BlockSize() int
	Read(path string, blockIdx int) ([]byte, error)
	Write(path string, blockIdx int, data []byte) error
	NumBlocks(path string) (int, error)
	Truncate(path string, blocks int) error
	Sync(path string) error
	SyncDir(dir string) error
	Remove(path string) error
}

type Wal struct{
	//redosled rada
	mu sync.Mutex
	bm BlockStore
	dir string
	segBlocks int
	pos Position
	buf []byte
	err error
}

