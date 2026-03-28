package hub

import (
	"context"
	"sync"
	"time"

	"github.com/dillybert/ntund/internal/protocol"
	"github.com/gorilla/websocket"
)

const (
	ReadTimeout  = time.Second * 30
	WriteTimeout = time.Second * 10
)

type Client struct {
	// conn - WebSocket connection
	conn *websocket.Conn

	// buffered messages to send
	send chan []byte

	// done - when readPump exits
	done chan struct{}

	closeOnce sync.Once

	// room id which the client is in
	roomId string
}

func NewClient(conn *websocket.Conn, roomId string) *Client {
	return &Client{
		conn:   conn,
		send:   make(chan []byte, 256),
		done:   make(chan struct{}),
		roomId: roomId,
	}
}

func (c *Client) readPump(ctx context.Context, h *Hub) {
	defer func() {
		h.unregister <- c
		close(c.done)
	}()

	c.conn.SetReadLimit(int64(protocol.MaxFrameSize))
	c.conn.SetReadDeadline(time.Now().Add(ReadTimeout))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(ReadTimeout))
		return nil
	})

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		messageType, bytes, readErr := c.conn.ReadMessage()
		if readErr != nil {
			if websocket.IsUnexpectedCloseError(readErr, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				// no logging required
				_ = readErr
			}
			return
		}

		// only handle binary messages
		if messageType != websocket.BinaryMessage {
			continue
		}

		if len(bytes) == 0 {
			continue
		}

		select {
		case h.broadcast <- &BroadcastMessage{
			sender: c,
			data:   bytes,
		}:
		case <-ctx.Done():
			return
		}
	}
}

func (c *Client) writePump(ctx context.Context) {
	ticker := time.NewTicker(WriteTimeout / 2)
	defer func() {
		ticker.Stop()
	}()

	for {
		select {
		case <-ctx.Done():
			c.conn.WriteMessage(
				websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.CloseGoingAway, "ntund shutting down"),
			)
			return
		case message, ok := <-c.send:
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			c.conn.SetWriteDeadline(time.Now().Add(WriteTimeout))

			err := c.conn.WriteMessage(websocket.BinaryMessage, message)
			if err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(WriteTimeout))
			if err := c.conn.WriteMessage(websocket.PingMessage, []byte{}); err != nil {
				return
			}
		}
	}
}

func (c *Client) Done() <-chan struct{} {
	return c.done
}

func (c *Client) close() {
	c.closeOnce.Do(func() {
		close(c.send)
	})
}

// non-blocking send. if channel is full, returns false
func (c *Client) trySend(msg []byte) bool {
	select {
	case c.send <- msg:
		return true
	default:
		return false
	}
}
