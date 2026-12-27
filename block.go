package main

import (
	"errors"
	"os"
)

type BlockManager struct {
	blockSize int
}

func NewBlockManager(blockSize int) (*BlockManager, error) {
	if blockSize != 4096 && blockSize != 8192 && blockSize != 16384 {
		return nil, errors.New("Block must be 4096, 8192 ili 16384 KB...")
	}

	return &BlockManager{blockSize: blockSize}, nil
}

func (bm *BlockManager) WriteBlock(path string, blockID int, data []byte) error {
	if len(data) != bm.blockSize {
		return errors.New("Wrong block size...")
	}
	if blockID < 0 {
		return errors.New("BlockID < 0...")
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	offset := int64(blockID) * int64(bm.blockSize)
	_, err = f.WriteAt(data, offset)

	return err
}

func (bm *BlockManager) ReadBlock(path string, blockID int) ([]byte, error) {
	if blockID < 0 {
		return errors.New("BlockID < 0...")
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	buf := make([]byte, bm.blockSize)
	offset := int64(blockID) * int64(bm.blockSize)
	_, err = f.ReadAt(buf, offset)
	if err != nil {
		return nil, err
	}

	return buf, nil
}
