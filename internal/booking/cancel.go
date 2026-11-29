package booking

import "fmt"

func (reservations *reservations) Cancel(reservationID string) error {

	res, ok := (*reservations)[reservationID]
	if !ok {
		return fmt.Errorf("Cancel error: %w", ErrConflict)
	}

	res.Cancelled = true
	(*reservations)[reservationID] = res
	return nil
}
