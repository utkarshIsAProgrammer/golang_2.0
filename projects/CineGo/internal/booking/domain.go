package booking

import "errors"

var (
	ErrSeatAlredayBooked = errors.New("seat is already take")
)

// Booking represents the structure of a
// confirmed seat reservation
type Booking struct {
	ID      string
	MovieID string
	SeatID  string
	UserID  string
	Status  string
}

type BookingStore interface {
	Book(b Booking) error
	ListBookings(movieID string) []Booking
}
