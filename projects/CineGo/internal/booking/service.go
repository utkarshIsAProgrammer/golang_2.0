package booking

import "context"

type Service struct{ store BookingStore }

func NewService(store BookingStore) *Service { return &Service{store: store} }

func (s *Service) Book(ctx context.Context, b Booking) (Booking, error) {
	if b.MovieID == "" || b.SeatID == "" || b.UserID == "" {
		return Booking{}, ErrInvalidBooking
	}
	return s.store.Book(ctx, b)
}

func (s *Service) Confirm(ctx context.Context, id, userID string) (Booking, error) {
	return s.store.Confirm(ctx, id, userID)
}

func (s *Service) Release(ctx context.Context, id, userID string) error {
	return s.store.Release(ctx, id, userID)
}

func (s *Service) ListBookings(ctx context.Context, movieID string) ([]Booking, error) {
	return s.store.ListBookings(ctx, movieID)
}
