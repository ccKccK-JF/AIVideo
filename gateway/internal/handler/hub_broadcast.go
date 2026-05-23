package handler

import (
	"encoding/json"
	"fmt"
)

func (h *Hub) BroadcastJSON(roomID string, payload interface{}) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	h.Broadcast(&BroadcastMsg{RoomID: roomID, Data: raw})
}

func RoomID(episodeID uint) string {
	return fmt.Sprintf("%d", episodeID)
}
