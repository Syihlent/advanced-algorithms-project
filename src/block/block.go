package block

import (
	"errors"
	"io"
	"kv-engine/src/lru"
	"os"
)

type id struct {
	path string
	n    int
}

type BlockManager struct {
	blockSize int
	cache     *lru.Cache[id, []byte]
}

func NewBlockManager(blockSize int, cacheBlocks int) (*BlockManager, error) {
	if blockSize != 4096 && blockSize != 8192 && blockSize != 16384 {
		return nil, errors.New("Block must be 4096, 8192 ili 16384 KB...")
	}

	return &BlockManager{blockSize: blockSize, cache: lru.New[id, []byte](cacheBlocks)}, nil
}

func (bm *BlockManager) WriteBlock(path string, blockID int, data []byte) error {
	if len(data) > bm.blockSize {
		return errors.New("Wrong block size...")
	}
	if blockID < 0 {
		return errors.New("BlockID < 0...")
	}

	writeBlock := make([]byte, bm.blockSize)
	copy(writeBlock, data)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, werr := f.WriteAt(writeBlock, int64(blockID)*int64(bm.blockSize))
	cerr := f.Close()
	if err := errors.Join(werr, cerr); err != nil {
		bm.cache.Remove(id{path, blockID})
		return err
	}
	if _, ok := bm.cache.Get(id{path, blockID}); ok {
		bm.cache.Put(id{path, blockID}, writeBlock)
	}

	return nil
}

func (m *BlockManager) ReadBlock(path string, n int) ([]byte, error) {
	if b, ok := m.cache.Get(id{path, n}); ok {
		return append([]byte(nil), b...), nil
	}
	b, err := m.ReadDirect(path, n)
	if err != nil {
		return nil, err
	}
	m.cache.Put(id{path, n}, append([]byte(nil), b...))
	return b, nil
}

func (bm *BlockManager) ReadDirect(path string, blockID int) ([]byte, error) {
	if blockID < 0 {
		return nil, errors.New("BlockID < 0...")
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	buf := make([]byte, bm.blockSize)
	offset := int64(blockID) * int64(bm.blockSize)
	read, err := f.ReadAt(buf, offset)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if read == 0 {
		return nil, io.ErrUnexpectedEOF
	}

	return buf, nil
}

func (m *BlockManager) Sync(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	return errors.Join(datasync(f), f.Close())
}

func (m *BlockManager) SyncDir(dir string) {
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
}

func (m *BlockManager) NumBlocks(path string) (int, error) {
	stat, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return int((stat.Size() + int64(m.blockSize) - 1) / int64(m.blockSize)), nil
}

func (m *BlockManager) Truncate(path string, blocks int) error {
	total, err := m.NumBlocks(path)
	if err != nil {
		return err
	}
	for i := blocks; i < total; i++ {
		m.cache.Remove(id{path, i})
	}
	if total <= blocks {
		return nil
	}
	return os.Truncate(path, int64(blocks)*int64(m.blockSize))
}

func (m *BlockManager) Remove(path string) error {
	if err := m.Truncate(path, 0); err != nil {
		return err
	}
	return os.Remove(path)
}
