package main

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
	BlockSize int 
	MaxBlocksPerSegment int
}