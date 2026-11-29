package booking

import "errors"

type Room struct {
	ID   string
	Name string
}

type Service struct {
	rooms        RoomStore
	reservations ReservationStore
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

func NewRooms() rooms {
	return rooms{}
}

func NewReservations() reservations {
	return reservations{}
}

type rooms map[string]Room
type reservations map[string]Reservation
