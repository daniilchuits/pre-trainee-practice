package booking

type RoomStore interface {
	SaveRoom(r Room) error
	GetRoom(id string) (Room, error) // ErrNotFound if missing
}

type ReservationStore interface {
	Save(Reservation) error
	Get(id string) (Reservation, error)
	ListByRoom(roomID string) ([]Reservation, error)
}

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
