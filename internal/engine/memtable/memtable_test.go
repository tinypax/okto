package memtable

import (
	"fmt"
	"math/rand"
	"sync"
	"testing"
)

func TestConcurrentReadWrite(t *testing.T) {
	// 1. Initialize the protected Memtable, not the raw SkipList
	m := NewMemtable()
	var wg sync.WaitGroup

	writers := 100
	readers := 100
	insertsPerWorker := 1000

	for i := range writers {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for j := range insertsPerWorker {
				key := fmt.Appendf(nil, "k-%d-%d", workerID, j)
				// 2. Use the Memtable's Put method (which has the mu.Lock())
				m.Put(key, []byte("val"))
			}
		}(i)
	}

	for range readers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range insertsPerWorker {
				randomWorker := rand.Intn(writers)
				randomInsert := rand.Intn(insertsPerWorker)
				key := fmt.Appendf(nil, "k-%d-%d", randomWorker, randomInsert)
				// 3. Use the Memtable's Get method (which has the mu.RLock())
				m.Get(key)
			}
		}()
	}

	wg.Wait()

	expectedTotal := writers * insertsPerWorker
	// 4. Use the Memtable's Count method
	if m.Count() != expectedTotal {
		t.Fatalf("Expected %d, got %d", expectedTotal, m.Count())
	}
}
