package booking

import (
	"fmt"
	"strings"
)

func (r *rooms) SaveRoom(room Room) error {

	roomID := strings.TrimSpace(room.ID)
	if roomID == "" {
		return fmt.Errorf("Error %w empty 'id' after trim", ErrInvalid)
	}
	roomName := strings.TrimSpace(room.Name)
	if roomName == "" {
		return fmt.Errorf("Error %w empty 'name' after trim", ErrInvalid)
	}

	for _, listRoom := range *r {
		if roomID == listRoom.ID {
			return fmt.Errorf("Error %w: duplicate id: %s", ErrInvalid, roomID)
		}
	}
	(*r)[roomName] = Room{
		ID:   roomID,
		Name: roomName,
	}
	return nil
}
