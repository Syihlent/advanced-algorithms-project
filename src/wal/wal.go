package wal

// import(
// 	"bytes"
// 	"encoding/binary"
// 	"errors"
// 	"fmt"
// 	"hash/crc32"
// 	"io/fs"
// 	"os"
// 	"path/filepath"
// 	"sort"
// )

const(
	fragHeader = 3
	full = 1
	first = 2
	middle = 3
	last = 4
	metaMagic = 0x57414C4D
)

var canary = []byte{0xCA, 0xFE, 0xBA, 0xBE}