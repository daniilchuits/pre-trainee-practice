package booking

import (
	"errors"
	"testing"
)

func TestTwoOverlappingBooks(t *testing.T) {

	s := NewMemoryService(
		&stubRooms{rs: make(map[string]Room)},
		&stubReservations{rs: make(map[string]Reservation)},
	)

	if err := s.Save(
		Reservation{
			RoomID: "orion",
			Start:  9,
			End:    11,
		},
	); err != nil {
		t.Fatalf("Saving 1 error: %v", err)
	}

	err := s.Save(
		Reservation{
			RoomID: "orion",
			Start:  10,
			End:    13,
		},
	)
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("Expected: %v, got: %v", ErrConflict, err)
	}
}
