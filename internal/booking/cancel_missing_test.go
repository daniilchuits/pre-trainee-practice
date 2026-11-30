package booking

import (
	"errors"
	"testing"
)

func TestCancleMissing(t *testing.T) {

	s := NewMemoryService(
		&stubRooms{rs: make(map[string]Room)},
		&stubReservations{rs: make(map[string]Reservation)},
	)

	if err := s.Cancel("orion"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Expected error %v, got: %v", ErrNotFound, err)
	}
}
