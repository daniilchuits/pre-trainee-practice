package booking

import "fmt"

func (r *reservations) ListByRoom(roomID string) ([]Reservation, error) {

	var reservationsByRoom []Reservation
	for _, reservation := range *r {

		if reservation.RoomID == roomID {
			reservationsByRoom = append(reservationsByRoom, reservation)
		}
	}
	if len(reservationsByRoom) == 0 {
		return nil, fmt.Errorf(
			"Error %w; room-id=%s",
			ErrNotFound, roomID,
		)
	}
	return reservationsByRoom, nil
}
