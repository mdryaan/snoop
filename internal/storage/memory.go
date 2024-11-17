package storage

import (
	"sync"

	"github.com/mdryaan/snoop/internal/request"
)

// MemoryStore keeps the last N requests in a fixed-size ring buffer.
type MemoryStore struct {
	mu   sync.RWMutex
	buf  []*request.CapturedRequest
	head int // next write position
	size int // number of items stored
	cap  int // maximum capacity
}

// NewMemoryStore creates a MemoryStore with the given maximum capacity.
func NewMemoryStore(capacity int) *MemoryStore {
	if capacity <= 0 {
		capacity = 100
	}
	return &MemoryStore{
		buf: make([]*request.CapturedRequest, capacity),
		cap: capacity,
	}
}

// Save stores a request, overwriting the oldest entry once capacity is reached.
func (m *MemoryStore) Save(cr *request.CapturedRequest) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.buf[m.head] = cr
	m.head = (m.head + 1) % m.cap
	if m.size < m.cap {
		m.size++
	}
	return nil
}

// All returns stored requests in insertion order (oldest first).
func (m *MemoryStore) All() []*request.CapturedRequest {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]*request.CapturedRequest, m.size)
	if m.size < m.cap {
		copy(out, m.buf[:m.size])
		return out
	}
	// Buffer has wrapped; oldest entry is at m.head.
	n := copy(out, m.buf[m.head:])
	copy(out[n:], m.buf[:m.head])
	return out
}

// Len returns the number of stored requests.
func (m *MemoryStore) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.size
}
