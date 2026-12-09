package main

import (
	"reflect"
	"testing"
)

func TestKeys_ReturnsAllKeysSorted(t *testing.T) {
	store := NewStore()
	store.Set("Charlie", "3")
	store.Set("Alpha", "22")
	store.Set("Bravo", "9")

	got := store.Keys()
	want := []string{"Alpha", "Bravo", "Charlie"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("Keys() = %v, Want = %v", got, want)
	}

}
