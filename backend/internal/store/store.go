package store

import (
	"sync"

	"github.com/Edx0n/link-board-app/internal/models"
	"github.com/google/uuid"
)

type Store struct {
	mu    sync.RWMutex
	links map[string]*models.Link
}

func New() *Store {
	s := &Store{links: make(map[string]*models.Link)}
	s.links["1"] = &models.Link{ID: "1", URL: "https://go.dev", Title: "Go Programming", Status: models.ToRead, Tags: []string{"golang"}}
	return s
}

func (s *Store) List() []models.Link {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]models.Link, 0, len(s.links))
	for _, v := range s.links {
		list = append(list, *v)
	}
	return list
}

func (s *Store) Get(id string) (*models.Link, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.links[id]
	return v, ok
}

func (s *Store) Save(l *models.Link) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if l.ID == "" {
		l.ID = uuid.New().String()
	}
	s.links[l.ID] = l
}

func (s *Store) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.links, id)
}