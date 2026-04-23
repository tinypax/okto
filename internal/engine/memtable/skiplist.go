// Package memtable contains main internals and innerworkings of the LSM Tree
package memtable

import (
	"bytes"
	"fmt"
	"math/rand"
	"time"
)

const (
	// How high can the "express lanes" go?
	// This can efficiently handle up to 4096 (2^12) elements.
	maxLevel = 16
)

func (skl *SkipList) randomLevel() int {
	level := 1

	for skl.rng.Float32() < 0.25 && level < maxLevel {
		level += 1
	}

	return level
}

type Node struct {
	Key   []byte
	Value []byte

	// An array (slice) of pointers to the next nodes.
	// next[0] is the standard linked list pointer to the immediate next node.
	// next[1] is the express lane for level 1.
	// next[2] is the express lane for level 2, and so on.
	next []*Node

	prev *Node // Added for efficient Previous() and SeekPrev() Iterator
}

func newNode(key, value []byte, level int) *Node {
	return &Node{
		Key:   key,
		Value: value,
		next:  make([]*Node, level), // Allocate the pointer slice based on the level
	}
}

type SkipList struct {
	// Dummy node that sits at the beginning, does not hold any data but its next slice points to the first real node at every level.
	head *Node
	// The highest level currently in use by any node in the list (default=1).
	level int
	rng   *rand.Rand // Private generator
}

func NewSkiplist() *SkipList {
	//	"Seeding" the random number generator for the "coin flip" logic.
	source := rand.NewSource(time.Now().UnixNano())

	return &SkipList{
		// The head node (sentinel) always has the maximum possible levels allocated.
		head:  newNode(nil, nil, maxLevel),
		level: 1,
		rng:   rand.New(source),
	}
}

func (skl *SkipList) Insert(key, value []byte) (*Node, bool) {
	if key == nil {
		panic("nil keys are not supported.")
	}

	// 'update' slice tracks where pointers change at each level (stack, to avoid heap allocation)
	var update [maxLevel]*Node
	// start at sentinel (head)
	curr := skl.head

	// Search from top to bottom
	for i := skl.level - 1; i >= 0; i-- {
		for curr.next[i] != nil && bytes.Compare(curr.next[i].Key, key) < 0 {
			curr = curr.next[i]
		}
		update[i] = curr
	}

	// Peek/move to the level 0 position to check if key already exists
	potentialNext := curr.next[0]
	if potentialNext != nil && bytes.Equal(potentialNext.Key, key) {
		potentialNext.Value = value
		return potentialNext, false
	}

	// Generate random level and create new node
	level := skl.randomLevel()

	// If this node is taller than the current list, prepare the update slice to point from the head for the new levels.
	if level > skl.level {
		for i := skl.level; i < level; i++ {
			update[i] = skl.head
		}
		skl.level = level
	}

	node := newNode(key, value, level)
	// Rewire pointers (splicing part)
	for i := 0; i < level; i++ {
		node.next[i] = update[i].next[i]
		update[i].next[i] = node
	}

	// Rewire backward ptr for the iterator
	node.prev = nil
	if update[0] != skl.head {
		node.prev = update[0]
	}

	// Update the next node prev pointer to point back to our node
	if node.next[0] != nil {
		node.next[0].prev = node
	}

	return node, true
}

func (skl *SkipList) Search(key []byte) ([]byte, bool) {
	curr := skl.head

	// Start from the highest active level and go down to 0
	for i := skl.level - 1; i >= 0; i-- {
		// Move right/outwards if the current key is less than the key searched
		for curr.next[i] != nil && bytes.Compare(curr.next[i].Key, key) < 0 {
			curr = curr.next[i]
		}
	}

	// Drop to level 0, more one to the right
	curr = curr.next[0]

	// Check if we the key actually exists
	if curr != nil && bytes.Equal(curr.Key, key) {
		return curr.Value, true
	}

	return nil, false
}

// Counts total nodes at level 0
func (skl *SkipList) Count() int {
	curr := skl.head.next[0]
	count := 0
	for curr != nil {
		count++
		curr = curr.next[0]
	}
	return count
}

func (skl *SkipList) Print() {
	fmt.Printf("------ SkipList (Level: %d) ------\n", skl.level)

	// Start from the highest active level and go down to 0
	for i := skl.level - 1; i >= 0; i-- {
		fmt.Printf("Level %d: ", i)
		// Start at the sentinel head
		curr := skl.head.next[i]
		for curr != nil {
			// Print key:value
			fmt.Printf("[%s:%s] -> ", string(curr.Key), string(curr.Value))
			// Next node on the same level
			curr = curr.next[i]
		}
		fmt.Println("nil")
	}
	fmt.Printf("\n")
}

type SkipListIterator struct {
	list *SkipList
	curr *Node
}

// Iterator has few basic utility methods to iterate over the list
type Iterator interface {
	// Goes to the next element
	Next() (ok bool)
	// Goes back to the previous element
	Previous() (ok bool)

	// Returns the key at the current position
	Key() []byte
	// Returns the value at the current position
	Value() []byte

	// Advance to an element where key >= target
	Seek(target []byte)
	// Advance to an element where key <= target
	SeekPrev(target []byte)
}

func (skl *SkipList) NewIterator() *SkipListIterator {
	return &SkipListIterator{
		list: skl,
		curr: nil,
	}
}

// Next moves to the next element. Returns false if we hit the end.
func (it *SkipListIterator) Next() bool {
	if it.curr == nil {
		it.curr = it.list.head.next[0]
	} else {
		it.curr = it.curr.next[0]
	}
	return it.curr != nil
}

// Previous moves to the previous element. Returns false if we hit the start.
func (it *SkipListIterator) Previous() bool {
	if it.curr == nil {
		return false
	}
	// If it.curr is the first node, it curr.prev will be nil.
	it.curr = it.curr.prev
	return it.curr != nil
}

func (it *SkipListIterator) Key() []byte {
	if it.curr == nil {
		return nil
	}
	return it.curr.Key
}

func (it *SkipListIterator) Value() []byte {
	if it.curr == nil {
		return nil
	}
	return it.curr.Value
}

// Seek advances to the first element where key >= target
func (it *SkipListIterator) Seek(target []byte) {
	curr := it.list.head
	for i := it.list.level - 1; i >= 0; i-- {
		for curr.next[i] != nil && bytes.Compare(curr.next[i].Key, target) < 0 {
			curr = curr.next[i]
		}
	}
	// Move to the actual node at level 0
	it.curr = curr.next[0]
}

// SeekPrev advances to the last element where key <= target
func (it *SkipListIterator) SeekPrev(target []byte) {
	curr := it.list.head
	for i := it.list.level - 1; i >= 0; i-- {
		for curr.next[i] != nil && bytes.Compare(curr.next[i].Key, target) < 0 {
			curr = curr.next[i]
		}
	}

	if curr == it.list.head {
		it.curr = nil
	} else {
		it.curr = curr
	}
}
