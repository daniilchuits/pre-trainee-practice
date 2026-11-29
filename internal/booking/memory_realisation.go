package booking

func (s *stubRooms) SaveRoom(r Room) error {

	if s.fail != nil {
		return s.fail
	}
	return nil
}

func (s *stubRooms) GetRoom(id string) (Room, error) {

	if s.fail != nil {
		return Room{}, s.fail
	}
	return Room{ID: id, Name: "real room"}, nil
}

func (s *stubReservations) Save(Reservation) error {

	if s.fail != nil {
		return s.fail
	}
	return nil
}

func (s *stubReservations) Get(id string) (Reservation, error) {

	if s.fail != nil {
		return Reservation{}, s.fail
	}
	return Reservation{ID: id}, nil
}

func (s *stubReservations) ListByRoom(roomID string) ([]Reservation, error) {

	if s.fail != nil {
		return nil, s.fail
	}
	return []Reservation{
		{RoomID: roomID},
	}, nil
}
