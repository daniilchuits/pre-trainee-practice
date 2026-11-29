package booking

import (
	"errors"
	"io"
	"testing"
)

func TestStoreStoresErrpr(t *testing.T) {

	s := NewMemoryService(
		&stubRooms{rs: make(map[string]Room)},
		&stubReservations{
			rs:   make(map[string]Reservation),
			fail: io.ErrClosedPipe,
		},
	)

	_, err := s.Get("orion")
	t.Logf("Error: %v", err)
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("Expected error %v, got: %v", io.ErrClosedPipe, err)
	}
}
