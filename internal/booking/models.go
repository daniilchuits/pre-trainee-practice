package booking

import "errors"

type Room struct {
	ID   string
	Name string
}

type Reservation struct {
	ID        string
	RoomID    string
	Start     int // inclusive
	End       int // exclusive
	Cancelled bool
}

var (
	ErrNotFound  = errors.New("booking: not found")
	ErrConflict  = errors.New("booking: slot conflict")
	ErrInvalid   = errors.New("booking: invalid argument")
	ErrCancelled = errors.New("booking: already cancelled")
)

func newRooms() RoomStore {
	return &rooms{}
}

func newReservations() ReservationStore {
	return &reservations{}
}

type rooms map[string]Room
type reservations map[string]Reservation
