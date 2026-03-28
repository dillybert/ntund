package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/dillybert/ntund/internal/hub"
	"github.com/dillybert/ntund/internal/protocol"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	MaxMessagesPerSec = 50
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Handler struct {
	hub *hub.Hub

	serverContext context.Context
}

func NewHandler(hub *hub.Hub, serverContext context.Context) *Handler {
	return &Handler{
		hub:           hub,
		serverContext: serverContext,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	roomId := extractRoomID(r)
	if roomId == "" {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	conn, upgradeErr := upgrader.Upgrade(w, r, nil)
	if upgradeErr != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		slog.Error("failed to upgrade connection", "error", upgradeErr)
		return
	}

	client := hub.NewClient(conn, roomId)

	joinErr := h.receiveJoin(conn, roomId)
	if joinErr != nil {
		slog.Error("failed to join room", "error", joinErr)

		conn.SetWriteDeadline(time.Now().Add(hub.WriteTimeout))
		conn.WriteMessage(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseProtocolError, "join required"),
		)
		conn.Close()

		return
	}

	select {
	case h.hub.GetRegister() <- client:
	case <-h.serverContext.Done():
		return
	}

	h.hub.StartClient(h.serverContext, client)

	<-client.Done()
}

func (h *Handler) receiveJoin(
	conn *websocket.Conn,
	roomId string,
) error {
	conn.SetReadDeadline(time.Now().Add(hub.ReadTimeout))
	conn.SetWriteDeadline(time.Now().Add(hub.WriteTimeout))
	conn.SetReadLimit(int64(protocol.MaxFrameSize))

	messageType, bytes, err := conn.ReadMessage()
	if err != nil {
		return err
	}

	if messageType != websocket.BinaryMessage {
		return websocket.ErrBadHandshake
	}

	frame, err := protocol.DecodeFrame(bytes)
	if err != nil {
		return err
	}

	if frame.FrameType != protocol.TypeJoin {
		return fmt.Errorf("invalid join frame")
	}

	joinRoomId, err := uuid.ParseBytes(frame.Payload)
	if err != nil || joinRoomId.String() != roomId {
		return fmt.Errorf("room id mismatch")
	}

	return nil
}
