package memory

import "sync"

type Storage struct {
	lastID   int
	dataByID map[int]string
	mu       *sync.Mutex
}

func NewStorage() *Storage {
	return &Storage{
		lastID:   0,
		dataByID: make(map[int]string),
		mu:       &sync.Mutex{},
	}
}

func (s *Storage) Save(data string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.lastID++
	s.dataByID[s.lastID] = data

	return s.lastID, nil
}

func (s *Storage) Retrieve(id int) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.dataByID[id], nil
}
