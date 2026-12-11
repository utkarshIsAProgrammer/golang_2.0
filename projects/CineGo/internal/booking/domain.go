package booking

import (
	"context"
	"errors"
	"time"
)

var (
	ErrSeatAlreadyBooked = errors.New("seat is already booked")
	ErrSeatAlredayBooked = ErrSeatAlreadyBooked // Deprecated: use ErrSeatAlreadyBooked.
	ErrSessionNotFound   = errors.New("booking session not found")
	ErrNotOwner          = errors.New("booking session belongs to another user")
	ErrInvalidBooking    = errors.New("movie_id, seat_id and user_id are required")
	ErrAlreadyConfirmed  = errors.New("booking is already confirmed")
)

type Booking struct {
	ID        string    `json:"id"`
	MovieID   string    `json:"movie_id"`
	SeatID    string    `json:"seat_id"`
	UserID    string    `json:"user_id"`
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
}

type BookingStore interface {
	Book(context.Context, Booking) (Booking, error)
	Confirm(context.Context, string, string) (Booking, error)
	Release(context.Context, string, string) error
	ListBookings(context.Context, string) ([]Booking, error)
}
