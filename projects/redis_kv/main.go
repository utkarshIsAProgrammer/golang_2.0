package main

import "fmt"

// Store holds data in a map
// with string keys and string values.
type Store struct {
	data map[string]string
}

// Get retrieves the value associated with a given key
// It returns the value and a boolean
// indicating whether the key exists
func (s *Store) Get(key string) (string, bool) {
	val, ok := s.data[key]
	return val, ok
}

// Set stores the given key-value pair in the Store
func (s *Store) Set(key, value string) {
	s.data[key] = value
}

// Delete deletes the key from the map Store.
func (s *Store) Delete(key string) {
	delete(s.data, key)
}

// NewStore is a constructor function
// to_hat initializes a Store and returns
// o_lua require"cmp.utils.feedkeys".run(61)
func NewStore() *Store {
	return &Store{
		data: make(map[string]string),
	}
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
