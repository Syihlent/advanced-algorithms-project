package block

import "io"

type Writer struct {
	manager *BlockManager
	path    string
	buf     []byte
	n       int // index of block to be written
	offset  uint64
}

func (m *BlockManager) NewWriter(path string) *Writer {
	return &Writer{manager: m, path: path, buf: make([]byte, 0, m.blockSize)}
}

func (w *Writer) Offset() uint64 { return w.offset }

func (w *Writer) Write(p []byte) (int, error) {
	total := len(p)
	for len(p) > 0 {
		k := min(w.manager.blockSize-len(w.buf), len(p))
		w.buf = append(w.buf, p[:k]...)
		p = p[k:]
		w.offset += uint64(k)
		if len(w.buf) == w.manager.blockSize {
			if err := w.flush(); err != nil {
				return 0, err
			}
		}
	}

	return total, nil
}

func (w *Writer) flush() error {
	if err := w.manager.WriteBlock(w.path, w.n, w.buf); err != nil {
		return err
	}
	w.n++
	w.buf = w.buf[:0]

	return nil
}

func (w *Writer) Close() error {
	// calls flush if n is 0 even if its empty so Sync doesnt cause error
	// calls it so it creates a file, to gurantee file existing
	if len(w.buf) > 0 || w.n == 0 {
		if err := w.flush(); err != nil {
			return err
		}
	}

	return w.manager.Sync(w.path)
}

type Reader struct {
	manager *BlockManager
	path    string
	offset  uint64
	direct  bool
	buf     []byte
	n       int
}

func (m *BlockManager) NewReader(path string, offset uint64, direct bool) *Reader {
	return &Reader{manager: m, path: path, offset: offset, direct: direct, n: -1}
}

func (r *Reader) Offset() uint64 { return r.offset }

func (r *Reader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	n := int(r.offset / uint64(r.manager.blockSize))
	if n != r.n {
		read := r.manager.ReadBlock
		if r.direct {
			read = r.manager.ReadDirect
		}
		block, err := read(r.path, n)
		if err != nil {
			return 0, err
		}
		r.buf, r.n = block, n
	}
	k := copy(p, r.buf[r.offset%uint64(r.manager.blockSize):])
	r.offset += uint64(k)
	return k, nil
}

func (r *Reader) Next(n int) ([]byte, error) {
	b := make([]byte, n)
	_, err := io.ReadFull(r, b)
	return b, err
}
