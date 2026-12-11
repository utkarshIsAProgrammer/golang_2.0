package booking

import (
	"context"
	"github.com/google/uuid"
	"sync"
	"time"
)

func newID() string { return uuid.NewString() }

// MemoryStore is intended for local development; production deployments should use Redis.
type MemoryStore struct {
	mu       sync.Mutex
	bookings map[string]Booking
	sessions map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{bookings: map[string]Booking{}, sessions: map[string]string{}}
}
func memorySeatKey(movie, seat string) string { return movie + "\x00" + seat }
func (s *MemoryStore) Book(_ context.Context, b Booking) (Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := memorySeatKey(b.MovieID, b.SeatID)
	if old, ok := s.bookings[k]; ok && (old.Status == "confirmed" || old.ExpiresAt.After(time.Now())) {
		return Booking{}, ErrSeatAlreadyBooked
	}
	b.ID, b.Status, b.ExpiresAt = newID(), "held", time.Now().Add(defaultHoldTTL)
	s.bookings[k], s.sessions[b.ID] = b, k
	return b, nil
}
func (s *MemoryStore) Confirm(_ context.Context, id, user string) (Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k, ok := s.sessions[id]
	if !ok {
		return Booking{}, ErrSessionNotFound
	}
	b := s.bookings[k]
	if b.UserID != user {
		return Booking{}, ErrNotOwner
	}
	b.Status, b.ExpiresAt = "confirmed", time.Time{}
	s.bookings[k] = b
	return b, nil
}
func (s *MemoryStore) Release(_ context.Context, id, user string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k, ok := s.sessions[id]
	if !ok {
		return ErrSessionNotFound
	}
	b := s.bookings[k]
	if b.UserID != user {
		return ErrNotOwner
	}
	if b.Status == "confirmed" {
		return ErrAlreadyConfirmed
	}
	delete(s.sessions, id)
	delete(s.bookings, k)
	return nil
}
func (s *MemoryStore) ListBookings(_ context.Context, movie string) ([]Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Booking, 0)
	for _, b := range s.bookings {
		if b.MovieID == movie && (b.Status == "confirmed" || b.ExpiresAt.After(time.Now())) {
			out = append(out, b)
		}
	}
	return out, nil
}
