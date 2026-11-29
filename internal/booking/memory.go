package booking

type Service struct {
	rooms        RoomStore
	reservations ReservationStore
}

func NewService() *Service {
	return &Service{
		rooms:        newRooms(),
		reservations: newReservations(),
	}
}

func NewMemoryService(
	RoomStore RoomStore,
	ReservationStore ReservationStore,
) *Service {
	return &Service{
		rooms:        RoomStore,
		reservations: ReservationStore,
	}
}

type stubRooms struct {
	rs   map[string]Room
	fail error
}

type stubReservations struct {
	rs   map[string]Reservation
	fail error
}
