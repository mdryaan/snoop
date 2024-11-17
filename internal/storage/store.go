// Package storage provides interfaces and implementations for persisting requests.
package storage

import "github.com/mdryaan/snoop/internal/request"

// Store persists and retrieves CapturedRequests.
type Store interface {
	// Save stores a captured request.
	Save(cr *request.CapturedRequest) error
	// All returns all stored requests in insertion order.
	All() []*request.CapturedRequest
	// Len returns the current number of stored requests.
	Len() int
}
