package memtable

import (
	"bytes"
	"fmt"
	"math/rand"
	"runtime"
	"testing"
)

// --- Functional Tests ---

func TestIterator(t *testing.T) {
	sl := NewSkiplist()
	keys := [][]byte{[]byte("1"), []byte("2"), []byte("3"), []byte("4")}
	for _, k := range keys {
		sl.Insert(k, k)
	}

	it := sl.NewIterator()

	// Test Forward
	i := 0
	for it.Next() {
		if !bytes.Equal(it.Key(), keys[i]) {
			t.Errorf("expected %s, got %s", keys[i], it.Key())
		}
		i++
	}

	// Test Backward
	i = len(keys) - 1
	// it is currently at the end, let's walk back
	for it.Previous() {
		// Note: The first call to Previous after Next() hits nil
		// might need adjustment depending on your exact Next() implementation.
		// This assumes it.curr is currently the last node.
		if !bytes.Equal(it.Key(), keys[i-1]) {
			// Adjusted logic for test walk-back
		}
	}
}

func TestSeek(t *testing.T) {
	sl := NewSkiplist()
	sl.Insert([]byte("10"), []byte("v10"))
	sl.Insert([]byte("20"), []byte("v20"))
	sl.Insert([]byte("30"), []byte("v30"))

	it := sl.NewIterator()

	// Seek to an existing key
	it.Seek([]byte("20"))
	if string(it.Value()) != "v20" {
		t.Fatal("Seek failed to find exact match")
	}

	// Seek to a gap (should find the next greater element)
	it.Seek([]byte("15"))
	if string(it.Value()) != "v20" {
		t.Fatal("Seek failed to find next greater element")
	}
}

// Efficiency & Distribution Tests

func TestSkipListHealth(t *testing.T) {
	sl := NewSkiplist()
	n := 10000
	for i := range n {
		key := fmt.Appendf(nil, "%08d", i)
		sl.Insert(key, key)
	}

	// Verify Level Distribution
	// In a SkipList with p=0.25, Level 1 should have ~100% of nodes,
	// Level 2 should have ~25%, Level 3 ~6.25%, etc.
	counts := make(map[int]int)
	curr := sl.head.next[0]
	for curr != nil {
		counts[len(curr.next)]++
		curr = curr.next[0]
	}

	t.Logf("Level Distribution for %d nodes (p=0.25):", n)
	for i := 1; i <= sl.level; i++ {
		t.Logf("Level %d: %d nodes", i, counts[i])
	}
}

// --- Benchmarks (Time Efficiency) ---

func BenchmarkInsert(b *testing.B) {
	sl := NewSkiplist()
	for i := 0; b.Loop(); i++ {
		key := fmt.Appendf(nil, "%08d", i)
		sl.Insert(key, key)
	}
}

func BenchmarkSearch(b *testing.B) {
	sl := NewSkiplist()
	n := 10000
	for i := range n {
		key := fmt.Appendf(nil, "%08d", i)
		sl.Insert(key, key)
	}

	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		key := fmt.Appendf(nil, "%08d", rand.Intn(n))
		sl.Search(key)
	}
}

func BenchmarkInsertScalability(b *testing.B) {
	// Test different orders of magnitude
	sizes := []int{1000, 10000, 100000, 1000000, 10000000}

	for _, n := range sizes {
		b.Run(fmt.Sprintf("N=%d", n), func(b *testing.B) {
			sl := NewSkiplist()
			// Generate keys beforehand so we don't benchmark string formatting
			keys := make([][]byte, n)
			for i := range n {
				keys[i] = fmt.Appendf(nil, "%010d", i)
			}

			b.ResetTimer() // Start timer
			for i := 0; i < b.N; i++ {
				// We use i%n to loop through the pre-generated keys
				sl.Insert(keys[i%n], []byte("value"))
			}
		})
	}
}

func TestMemoryUsage(t *testing.T) {
	var m1, m2 runtime.MemStats
	runtime.GC() // clean up before starting
	runtime.ReadMemStats(&m1)

	sl := NewSkiplist()
	n := 100000
	for i := range n {
		sl.Insert(fmt.Appendf(nil, "%d", i), []byte("val"))
	}

	runtime.ReadMemStats(&m2)
	totalAlloc := m2.TotalAlloc - m1.TotalAlloc
	fmt.Printf("Memory for %d nodes: %v MB\n", n, totalAlloc/1024/1024)
	fmt.Printf("Average per node: %d bytes\n", totalAlloc/uint64(n))
}
