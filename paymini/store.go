package main

import (
	"errors"
	"sync"
)

type Store interface {
	Save(t Transaction) error
	GetAll() []Transaction
	GetByID(id string) (Transaction, error)
	Update(t Transaction) error
}

type MemoryStore struct {
	mu         sync.RWMutex
	data       map[string]Transaction
	orderedIDs []string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data:       make(map[string]Transaction),
		orderedIDs: []string{},
	}
}

func (m *MemoryStore) Save(t Transaction) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[t.ID] = t
	m.orderedIDs = append(m.orderedIDs, t.ID)
	return nil
}

func (m *MemoryStore) GetAll() []Transaction {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Transaction, 0, len(m.orderedIDs))
	for _, id := range m.orderedIDs {
		out = append(out, m.data[id])
	}
	return out
}

func (m *MemoryStore) GetByID(id string) (Transaction, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.data[id]
	if !ok {
		return Transaction{}, errors.New("transaction not found")
	}
	return t, nil
}

func (m *MemoryStore) Update(t Transaction) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.data[t.ID]; !ok {
		return errors.New("not found")
	}
	m.data[t.ID] = t
	return nil
}
