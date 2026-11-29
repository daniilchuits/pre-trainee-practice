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
