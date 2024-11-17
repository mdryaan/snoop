package storage

import (
	"fmt"
	"sync"
	"testing"

	"github.com/mdryaan/snoop/internal/request"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMemoryStore_RingBuffer(t *testing.T) {
	s := NewMemoryStore(3)

	for i := 0; i < 5; i++ {
		require.NoError(t, s.Save(&request.CapturedRequest{ID: fmt.Sprintf("%d", i)}))
	}

	assert.Equal(t, 3, s.Len())
	all := s.All()
	assert.Equal(t, "2", all[0].ID)
	assert.Equal(t, "3", all[1].ID)
	assert.Equal(t, "4", all[2].ID)
}

func TestMemoryStore_ConcurrentAccess(t *testing.T) {
	s := NewMemoryStore(50)
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			s.Save(&request.CapturedRequest{ID: fmt.Sprintf("%d", n)})
		}(i)
	}
	wg.Wait()

	assert.Equal(t, 50, s.Len())
}

func TestMemoryStore_EmptyAll(t *testing.T) {
	s := NewMemoryStore(10)
	assert.Empty(t, s.All())
}

func TestNewMemoryStore_ZeroCapacity(t *testing.T) {
	s := NewMemoryStore(0)
	require.NoError(t, s.Save(&request.CapturedRequest{ID: "x"}))
	assert.Equal(t, 1, s.Len())
}
