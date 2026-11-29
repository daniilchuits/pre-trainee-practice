package booking

import (
	"errors"
	"testing"
)

func TestBookConflict(t *testing.T) {
	s := NewMemoryService(
		&stubRooms{rs: make(map[string]Room)},
		&stubReservations{rs: make(map[string]Reservation)},
	)
	if err := s.SaveRoom(Room{"orion", "Orion"}); err != nil {
		t.Fatalf("Saving room error: %v", err)
	}
	if err := s.Save(Reservation{
		ID:    "orion",
		Start: 9,
		End:   11,
	}); err != nil {
		t.Fatalf("Booking 1 error: %v", err)
	}
	err := s.Save(Reservation{
		ID:    "orion",
		Start: 10,
		End:   12,
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("Booking 2 expected: %v, got: %v", ErrConflict, err)
	}
}
