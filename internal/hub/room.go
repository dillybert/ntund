package hub

import (
	"fmt"
	"time"

	"github.com/dillybert/ntund/internal/protocol"
)

type Room struct {
	id    string
	slots [2]*Client
}

func NewRoom(id string, ttl time.Duration, onExpire func()) *Room {
	room := &Room{
		id: id,
	}

	time.AfterFunc(ttl, onExpire)

	return room
}

func (r *Room) join(c *Client) (protocol.RoleType, error) {
	roles := [2]protocol.RoleType{protocol.RoleInitiator, protocol.RoleResponder}

	for i, slot := range r.slots {
		if slot == nil {
			r.slots[i] = c
			c.roomId = r.id
			return roles[i], nil
		}
	}

	return 0, fmt.Errorf("room is full")
}

func (r *Room) terminate() error {
	terminatedSignal, err := protocol.EncodeSessionTerminated()
	if err != nil {
		return err
	}

	for i := range r.slots {
		if r.slots[i] != nil {
			r.slots[i].trySend(terminatedSignal)
			r.slots[i].close()
			r.slots[i] = nil
		}
	}

	return nil
}

func (r *Room) getInitiator() *Client {
	return r.slots[0]
}

func (r *Room) getResponder() *Client {
	return r.slots[1]
}

func (r *Room) isFull() bool {
	return r.slots[0] != nil && r.slots[1] != nil
}

func (r *Room) isEmpty() bool {
	return r.slots[0] == nil && r.slots[1] == nil
}
