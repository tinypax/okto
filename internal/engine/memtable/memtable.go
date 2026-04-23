package memtable

import (
	"sync"
	"time"

	"github.com/exodru/okto/internal/engine"
)

type Entry struct {
	Key       []byte
	Value     []byte
	Timestamp int64
	Tombstone bool
}

type Memtable struct {
	mu sync.RWMutex // micro-coordination & micro level memory access

	list      *SkipList
	wal       *engine.WAL
	sizeBytes int // to know when to flush
	maxSize   int
	count     int
}

func NewMemtable(walPath string, maxSize int) (*Memtable, error) {
	wal, err := engine.OpenWAL(walPath)
	if err != nil {
		return nil, err
	}

	return &Memtable{
		list:    NewSkiplist(),
		wal:     wal,
		maxSize: maxSize,
	}, nil
}

func (m *Memtable) Put(key, value []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	ts := time.Now().UnixNano()

	if err := m.wal.Write(key, value, ts, false); err != nil {
		return err
	}

	m.list.Insert(key, value)
	m.sizeBytes += len(key) + len(value) + 24

	return nil
}

func (m *Memtable) Get(key []byte) ([]byte, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.list.Search(key)
}

func (m *Memtable) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.count
}

func (m *Memtable) Size() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.maxSize
}
