package store

import (
	"sync"

	"github.com/Edx0n/csv-parse-api-app/internal/models"
)

type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]models.CSVData
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: map[string]models.CSVData{
			"1": {ID: "1", Name: "User List", Content: []map[string]interface{}{{"id": 1, "name": "Alice"}}},
		},
	}
}

func (s *MemoryStore) GetAll() []models.CSVData {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]models.CSVData, 0, len(s.data))
	for _, v := range s.data { list = append(list, v) }
	return list
}

func (s *MemoryStore) Get(id string) (models.CSVData, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[id]
	return v, ok
}

func (s *MemoryStore) Set(id string, val models.CSVData) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[id] = val
}

func (s *MemoryStore) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, id)
}