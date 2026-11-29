package booking

import "fmt"

func (r *rooms) GetRoom(id string) (Room, error) {

	room, ok := (*r)[id]
	if !ok {
		return Room{}, fmt.Errorf(
			"Error %w: room-id=%s",
			ErrNotFound, id,
		)
	}
	return room, nil
}
