// Package engine contains the core logic of the storage engine
package engine

import (
	"encoding/binary"
	"hash/crc32"
	"os"
)

type WAL struct {
	file *os.File
	path string
}

func OpenWAL(path string) (*WAL, error) {
	// Using O_APPEND for SSD performance
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	return &WAL{file: f, path: path}, nil
}

func (w *WAL) Write(key, value []byte, ts int64, tombstone bool) error {
	kl, vl := uint32(len(key)), uint32(len(value))
	// Header size: 4 (CRC) + 8 (TS) + 1 (TB) + 4 (KL) + 4 (VL) = 21 bytes
	buf := make([]byte, 21+kl+vl)

	// Fill metadata (skipping first 4 bytes for CRC)
	binary.LittleEndian.PutUint64(buf[4:12], uint64(ts))

	if tombstone {
		buf[12] = 1
	} else {
		buf[12] = 0
	}
	binary.LittleEndian.PutUint32(buf[13:17], kl)
	binary.LittleEndian.PutUint32(buf[17:21], vl)
	copy(buf[21:21+kl], key)
	copy(buf[21+kl:], value)

	// Calculate CRC of everything after the CRC field
	crc := crc32.ChecksumIEEE(buf[4:])
	binary.LittleEndian.PutUint32(buf[0:4], crc)

	_, err := w.file.Write(buf)
	return err
}
