package hub

import (
	"context"
	"log/slog"

	"github.com/dillybert/ntund/internal/config"
	"github.com/dillybert/ntund/internal/protocol"
)

type BroadcastMessage struct {
	sender *Client
	data   []byte
}

type Hub struct {
	rooms      map[string]*Room
	expire     chan string
	register   chan *Client
	unregister chan *Client
	broadcast  chan *BroadcastMessage
	config     *config.Config
}

func NewHub(config *config.Config) *Hub {
	return &Hub{
		rooms:      make(map[string]*Room),
		expire:     make(chan string, 64),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan *BroadcastMessage, 512),
		config:     config,
	}
}

func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			h.shutdown()
			return

		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.broadcastMessage(message)

		case roomId := <-h.expire:
			h.expireRoom(roomId)
		}
	}
}

func (h *Hub) unregisterClient(client *Client) {
	room := h.rooms[client.roomId]
	if room != nil {
		err := room.terminate()
		if err != nil {
			slog.Error("failed to terminate room", "error", err)
		}

		delete(h.rooms, room.id)
		slog.Info("room terminated", "roomId", room.id)
	}
}

func (h *Hub) registerClient(client *Client) {
	roomId := client.roomId
	if roomId == "" {
		client.close()
		return
	}

	room, ok := h.rooms[roomId]
	if !ok {
		room = NewRoom(roomId, h.config.RoomsTTL, func() {
			h.expire <- roomId
		})
		h.rooms[roomId] = room

		slog.Info("room created", "roomId", roomId, "ttl", h.config.RoomsTTL)
	}

	role, err := room.join(client)
	if err != nil {
		slog.Error("failed to join room", "error", err)
		client.close()
		return
	}

	slog.Info("client joined room", "roomId", roomId, "role", role)

	if room.isFull() {
		slog.Info("room is full, both clients ready, sending roles", "roomId", roomId)

		roles := [2]protocol.RoleType{protocol.RoleInitiator, protocol.RoleResponder}

		for i, slot := range room.slots {
			roleMessage, err := protocol.EncodeRoleAssigned(roles[i])
			if err != nil {
				slog.Error("failed to encode role assigned", "error", err)
				continue
			}

			ok := slot.trySend(roleMessage)
			if !ok {
				// something went wrong, remove entire room
				err := room.terminate()
				if err != nil {
					slog.Error("failed to terminate room", "error", err)
				}

				delete(h.rooms, room.id)
				slog.Info("client not established, room terminated", "roomId", roomId)
				return
			}
		}
	}
}

func (h *Hub) expireRoom(roomId string) {
	room, ok := h.rooms[roomId]
	if !ok {
		return
	}

	err := room.terminate()
	if err != nil {
		slog.Error("failed to terminate room", "error", err)
	}

	delete(h.rooms, roomId)
	slog.Info("room expired", "roomId", roomId)
}

func (h *Hub) broadcastMessage(message *BroadcastMessage) {
	room, ok := h.rooms[message.sender.roomId]
	if !ok {
		return
	}

	for _, client := range room.slots {
		if client != message.sender {
			ok := client.trySend(message.data)

			// client in unable to receive message
			if !ok {
				h.unregister <- client
			}
		}
	}
}

func (h *Hub) shutdown() {
	for _, room := range h.rooms {
		err := room.terminate()
		if err != nil {
			slog.Error("failed to terminate room", "error", err)
			return
		}

		delete(h.rooms, room.id)
	}

	slog.Info("hub shutdown. all rooms terminated")
}

func (h *Hub) GetRegister() chan *Client {
	return h.register
}

func (h *Hub) StartClient(ctx context.Context, client *Client) {
	go client.readPump(ctx, h)
	go client.writePump(ctx)
}
