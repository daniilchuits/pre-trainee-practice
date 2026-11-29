package booking

import "fmt"

func (r *reservations) Get(id string) (Reservation, error) {

	reservation, ok := (*r)[id]
	if ok {
		return reservation, nil
	}
	return Reservation{}, fmt.Errorf(
		"Error %w: reservation-id=%s",
		ErrNotFound, id,
	)
}
