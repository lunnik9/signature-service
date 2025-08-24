package service

import "sync"

type Locker struct {
	devices map[string]*sync.Mutex
	mu      sync.Mutex
}

func NewLocker() *Locker {
	return &Locker{
		devices: make(map[string]*sync.Mutex),
	}
}

func (l *Locker) Lock(deviceID string) {
	l.mu.Lock()

	if _, ok := l.devices[deviceID]; !ok {
		l.devices[deviceID] = &sync.Mutex{}
	}

	l.mu.Unlock()

	l.devices[deviceID].Lock()
}

func (l *Locker) Unlock(deviceID string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if lock, ok := l.devices[deviceID]; ok {
		lock.Unlock()
	}
}
