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
