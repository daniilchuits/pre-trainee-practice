package booking

type Service struct {
	RoomStore
	ReservationStore
}

func NewService() *Service {
	return &Service{
		RoomStore:        newRooms(),
		ReservationStore: newReservations(),
	}
}

func NewMemoryService(
	RoomStore RoomStore,
	ReservationStore ReservationStore,
) *Service {
	return &Service{
		RoomStore:        RoomStore,
		ReservationStore: ReservationStore,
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
