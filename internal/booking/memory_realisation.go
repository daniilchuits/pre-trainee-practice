package booking

import "fmt"

func (s *stubRooms) SaveRoom(r Room) error {

	if s.fail != nil {
		return s.fail
	}
	s.rs[r.ID] = r
	return nil
}

func (s *stubRooms) GetRoom(id string) (Room, error) {

	if s.fail != nil {
		return Room{}, s.fail
	}

	return s.rs[id], nil
}

func (s *stubReservations) Save(r Reservation) error {

	if s.fail != nil {
		return s.fail
	}
	if res, ok := s.rs[r.ID]; ok && !res.Cancelled {
		return fmt.Errorf("Error %w", ErrConflict)
	}
	s.rs[r.ID] = r
	return nil
}

func (s *stubReservations) Get(id string) (Reservation, error) {

	if s.fail != nil {
		return Reservation{}, s.fail
	}
	return s.rs[id], nil
}

func (s *stubReservations) ListByRoom(roomID string) ([]Reservation, error) {

	if s.fail != nil {
		return nil, s.fail
	}
	var res []Reservation
	for _, reserv := range s.rs {
		if reserv.RoomID == roomID {
			res = append(res, reserv)
		}
	}
	return res, nil
}

func (s *stubReservations) Cancel(reservationID string) error {

	if s.fail != nil {
		return s.fail
	}

	res, ok := s.rs[reservationID]
	if !ok {
		return fmt.Errorf("Cancel error: %w", ErrNotFound)
	}

	res.Cancelled = true
	s.rs[reservationID] = res
	return nil
}
