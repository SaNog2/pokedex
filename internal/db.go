package internal

import (
	"sync"
)

type Storage struct {
	mu      sync.RWMutex
	pokedex map[string]PokemonInfo
}

func New() *Storage {
	return &Storage{
		pokedex: make(map[string]PokemonInfo),
	}
}

func (s *Storage) Add(pokemon PokemonInfo) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.pokedex[pokemon.Name] = pokemon
}

func (s *Storage) Get(name string) (bool, PokemonInfo) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	val, ok := s.pokedex[name]
	if !ok {
		return false, val
	}

	return true, val
}

func (s *Storage) GetAllKeys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0)
	for key := range s.pokedex {
		keys = append(keys, key)
	}
	return keys
}
