package persistence

import (
	"sync"

	"fiskaly/signature-service/domain"
)

// signatureStorage is a simple implementation of in-memory storage for signatures.
// Signatures are stored as values, not pointers because they have to remain immutable after we saved them.
// The concept behind it is simple - we store signatures in a map, where key is device ID and value is a slice of signatures.
// This was made because all the signatures functionality is bounded to devices.
//
// In the potential future we could redesign current implementation to make locking more granular:
// instead of locking the entire map, we could lock individual devices, but it would require more complex locking strategy,
// and definitely too much for a couple-of-hours task :)
type signatureStorage struct {
	m  map[string][]domain.Signature
	mu sync.RWMutex
}

func NewSignatureStorage() *signatureStorage {
	return &signatureStorage{
		m: make(map[string][]domain.Signature),
	}
}

// Create saves a new signature to the storage.
func (s *signatureStorage) Create(signature domain.Signature) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.m[signature.DeviceID] = append(s.m[signature.DeviceID], signature)

	return nil
}

// List returns all signatures for the given device ID.
func (s *signatureStorage) List(deviceID string) ([]domain.Signature, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	signatures, ok := s.m[deviceID]
	if !ok {
		return nil, domain.ErrorDeviceNotFound
	}

	return signatures, nil
}
