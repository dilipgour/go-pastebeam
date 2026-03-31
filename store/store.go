package store

import (
	"sync"

	"github.com/dilipgour/model"
)

type Store struct {
	mu     sync.RWMutex
	pastes map[string]model.Paste
}

func New() *Store {
	return &Store{
		pastes: make(map[string]model.Paste),
	}
}

func (s *Store) Save(p model.Paste) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.pastes[p.Id] = p
}

func (s *Store) Get(id string) (bool, model.Paste) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, exists := s.pastes[id]
	return exists, p

}

func (s *Store) GetAll() []model.Paste {
	s.mu.RLock()
	defer s.mu.RUnlock()

	all := []model.Paste{}

	for _, p := range s.pastes {
		all = append(all, p)
	}
	return all
}

func (s *Store) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.pastes[id]

	if exists {
		delete(s.pastes, id)
	}

	return exists
}
