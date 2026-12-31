package model

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
)

const HeaderSize = 29

var (
	ErrCRC    = errors.New("CRC is not matching: record is damaged")
	ErrFormat = errors.New("wrong record format")
)

type Record struct {
	Key       string
	Value     []byte
	Timestamp uint64
	Tombstone bool
}

func (r Record) Size() int { return HeaderSize + len(r.Key) + len(r.Value) }

func (r Record) Encode() []byte {
	b := make([]byte, r.Size())
	binary.LittleEndian.PutUint64(b[4:], r.Timestamp)
	if r.Tombstone {
		b[12] = 1
	}
	binary.LittleEndian.PutUint64(b[13:], uint64(len(r.Key)))
	binary.LittleEndian.PutUint64(b[21:], uint64(len(r.Value)))
	copy(b[HeaderSize:], []byte(r.Key))
	copy(b[HeaderSize+len(r.Key):], r.Value)
	binary.LittleEndian.PutUint32(b, crc32.ChecksumIEEE(b[4:]))
	return b
}

func Read(src io.Reader, limit uint64) (Record, error) {
	h := make([]byte, HeaderSize)
	if _, err := io.ReadFull(src, h); err != nil {
		return Record{}, err
	}
	kl := binary.LittleEndian.Uint64(h[13:])
	vl := binary.LittleEndian.Uint64(h[21:])
	if kl > limit || vl > limit || kl+vl > limit {
		return Record{}, ErrFormat
	}
	body := make([]byte, kl+vl)
	if _, err := io.ReadFull(src, body); err != nil {
		return Record{}, err
	}
	r := Record{
		Key:       string(body[:kl]),
		Value:     body[kl:],
		Timestamp: binary.LittleEndian.Uint64(h[4:]),
		Tombstone: h[12] == 1,
	}
	crc := crc32.Update(crc32.ChecksumIEEE(h[4:]), crc32.IEEETable, body)
	if crc != uint32(binary.LittleEndian.Uint32(h)) {
		return r, ErrCRC
	}
	return r, nil
}
