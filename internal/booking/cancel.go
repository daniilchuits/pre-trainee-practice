package booking

import "fmt"

func (r *reservations) Cancel(reservationID string) error {

	res, ok := (*r)[reservationID]
	if !ok {
		return fmt.Errorf("Cancel error: %w", ErrConflict)
	}

	res.Cancelled = true
	return nil
}
