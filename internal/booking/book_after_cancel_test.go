package booking

import "testing"

func TestBookAfterCancel(t *testing.T) {

	s := NewMemoryService(
		&stubRooms{rs: make(map[string]Room)},
		&stubReservations{rs: make(map[string]Reservation)},
	)

	if err := s.Save(Reservation{
		ID:     "orion",
		RoomID: "orion",
		Start:  9,
		End:    11,
	}); err != nil {
		t.Fatalf("Error before cancle: %v", err)
	}

	if err := s.Cancel("orion"); err != nil {
		t.Fatalf("Error cancelling: %v", err)
	}

	if err := s.Save(Reservation{
		ID:     "orion",
		RoomID: "orion",
		Start:  9,
		End:    11,
	}); err != nil {
		t.Fatalf("Error after cancle: %v", err)
	}
}
