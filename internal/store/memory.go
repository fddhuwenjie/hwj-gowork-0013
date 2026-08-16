package memory

import (
	"sync"
	"time"

	"plateturnover/internal/plate"
)

type Store struct {
	mu     sync.RWMutex
	plates map[string]plate.Plate
	now    func() time.Time
}

func NewStore() *Store {
	return &Store{
		plates: make(map[string]plate.Plate),
		now:    time.Now,
	}
}

func (s *Store) Create(p plate.Plate) plate.Plate {
	s.mu.Lock()
	defer s.mu.Unlock()

	p.CreatedAt = s.now()
	p.UpdatedAt = p.CreatedAt
	s.plates[p.ID] = p
	return p
}

func (s *Store) Get(id string) (plate.Plate, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, ok := s.plates[id]
	return p, ok
}

func (s *Store) Update(id string, fn func(plate.Plate) (plate.Plate, error)) (plate.Plate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.plates[id]
	if !ok {
		return plate.Plate{}, plate.ErrNotFound
	}

	np, err := fn(p)
	if err != nil {
		return plate.Plate{}, err
	}

	np.UpdatedAt = s.now()
	s.plates[id] = np
	return np, nil
}

func (s *Store) List() []plate.Plate {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]plate.Plate, 0, len(s.plates))
	for _, p := range s.plates {
		out = append(out, p)
	}
	return out
}
