package persistence

import (
	"sync"

	"fiskaly/signature-service/domain"
)

// deviceStorage is a simple implementation of in-memory storage for devices.
// Devices are stored as values, not pointers in order to prevent undesirable data mutation.
// The concept behind it is simple - we store devices in an array and use a map for quick lookups.
// This was made because the task mentioned both list and get handlers for devices.
// If we used map solely, list operation would
// 1. create an unpleasant user experience due to random ordering
// 2. make pagination impossible (which could be a great add-on in future)
// Slice would have solved these problems, but it would make get operation inefficient (going through an array from 0 to n).
// So I decided to use them both for speed and ordering.
//
// Talking about cons of my approach - delete device operation would be hurtful.
// But I made an assumption that deletes will be rare, so this trade-off was acceptable.
type deviceStorage struct {
	m  map[string]int
	a  []domain.Device
	mu sync.RWMutex
}

func NewDeviceStorage() *deviceStorage {
	return &deviceStorage{
		m: make(map[string]int),
	}
}

func (s *deviceStorage) Create(device domain.Device) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.m[device.ID]; ok {
		return domain.ErrorDeviceAlreadyExists
	}

	s.a = append(s.a, device)

	s.m[device.ID] = len(s.a) - 1

	return nil
}

func (s *deviceStorage) Get(id string) (domain.Device, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	index, ok := s.m[id]
	if !ok {
		return domain.Device{}, false
	}

	return s.a[index], true
}

func (s *deviceStorage) List() ([]domain.Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.a, nil
}

func (s *deviceStorage) Update(device domain.Device) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	index, ok := s.m[device.ID]
	if !ok {
		return domain.ErrorDeviceNotFound
	}

	s.a[index] = device

	return nil
}
