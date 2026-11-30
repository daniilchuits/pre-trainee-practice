package booking

import (
	"fmt"
	"strconv"
)

func (r *reservations) Save(res Reservation) error {

	found := false
	for _, reservation := range *r {
		if reservation.RoomID == res.RoomID {
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("Error %w: room-id=%s", ErrNotFound, res.RoomID)
	}

	if dayStart > res.Start || res.Start > res.End || res.End > dayEnd {
		return fmt.Errorf("Error %w: invalid time", ErrInvalid)
	}

	for _, reserv := range *r {
		if res.RoomID == reserv.RoomID && !reserv.Cancelled {
			if reserv.Start < res.End && res.Start < reserv.End {
				return fmt.Errorf(
					"Error %w with reservation-id=%s",
					ErrConflict, reserv.ID,
				)
			}
		}
	}
	resID := hashReservationID(len(*r))
	(*r)[resID] = res
	return nil
}

const (
	dayStart = 0
	dayEnd   = 24
)

func hashReservationID(countReservations int) string {
	countReservations++
	return strconv.Itoa(countReservations)
}
