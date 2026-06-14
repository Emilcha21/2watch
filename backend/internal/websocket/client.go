package websocket

import (
	"log"
	"time"

	"github.com/google/uuid"
	gorillaws "github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
	sendBuffer     = 256
)

type wsClient struct {
	userID   uuid.UUID
	username string
	roomID   uuid.UUID
	conn     *gorillaws.Conn
	send     chan []byte
}

func (c *wsClient) enqueue(data []byte) {
	select {
	case c.send <- data:
	default:
		log.Printf("ws: drop message for user %s (slow client)", c.userID)
	}
}

func (c *wsClient) readPump(s *session) {
	defer func() {
		s.hub.unregisterClient(s, c)
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			break
		}

		msg, err := UnmarshalIncoming(data)
		if err != nil {
			c.sendError("invalid message format")
			continue
		}

		s.handleMessage(c, msg)
	}
}

func (c *wsClient) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(gorillaws.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(gorillaws.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(gorillaws.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *wsClient) sendError(message string) {
	data, _ := Marshal(Outgoing{
		Type:    EventError,
		Message: message,
	})
	c.enqueue(data)
}
