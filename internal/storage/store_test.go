package storage

import (
	"testing"

	"github.com/mdryaan/snoop/internal/request"
	"github.com/stretchr/testify/assert"
)

// TestStoreInterface ensures MemoryStore satisfies the Store interface at compile time.
func TestStoreInterface(t *testing.T) {
	var _ Store = &MemoryStore{}
	t.Log("MemoryStore implements Store")
}

func makeRequest(id string) *request.CapturedRequest {
	return &request.CapturedRequest{ID: id, Method: "GET", Path: "/", StatusCode: 200}
}

func TestMemoryStore_Basic(t *testing.T) {
	s := NewMemoryStore(10)
	assert.Equal(t, 0, s.Len())

	s.Save(makeRequest("a"))
	s.Save(makeRequest("b"))
	assert.Equal(t, 2, s.Len())

	all := s.All()
	assert.Equal(t, "a", all[0].ID)
	assert.Equal(t, "b", all[1].ID)
}
