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

func NewService(rooms RoomStore, res ReservationStore) *Service {
	return &Service{
		rooms:        rooms,
		reservations: res,
	}
}
