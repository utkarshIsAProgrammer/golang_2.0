package main

import (
	"fmt"
	"sort"
)

// Store holds key-value pairs using a map
// with string keys and string values.
type Store struct {
	data map[string]string
}

// NewStore creates and initializes a new Store
// and returns a pointer to it.
func NewStore() *Store {
	return &Store{
		data: make(map[string]string),
	}
}

// Keys returns a slice containing all the keys
// that are currently stored in the Store.
func (s *Store) Keys() []string {
	keys := make([]string, 0, len(s.data))
	for key := range s.data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys

}

// Get retrieves the value associated with the given key.
// It returns the value and a boolean indicating
// whether the key exists in the Store.
func (s *Store) Get(key string) (string, bool) {
	val, ok := s.data[key]
	return val, ok
}

// Set stores the given key-value pair in the Store.
// If the key already exists, its value is overwritten.
func (s *Store) Set(key, value string) {
	s.data[key] = value
}

// Delete removes the given key and its associated value
// from the Store.
func (s *Store) Delete(key string) {
	delete(s.data, key)
}

func main() {
	s := NewStore()
	s.Set("a", "42")
	s.Set("b", "29")
	s.Set("c", "18")

	value, exists := s.Get("a")
	fmt.Println(value, exists)

	fmt.Println("Redis made in Go, by indiedev!")
}
