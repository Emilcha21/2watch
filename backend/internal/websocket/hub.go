package websocket

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/Emilcha21/2watch/internal/room"
	"github.com/google/uuid"
	gorillaws "github.com/gorilla/websocket"
)

var upgrader = gorillaws.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(_ *http.Request) bool { return true },
}

type Hub struct {
	mu      sync.Mutex
	rooms   map[uuid.UUID]*session
	roomSvc *room.Service
}

func NewHub(roomSvc *room.Service) *Hub {
	return &Hub{
		rooms:   make(map[uuid.UUID]*session),
		roomSvc: roomSvc,
	}
}

func (h *Hub) HandleWS(w http.ResponseWriter, r *http.Request, rm room.Room, userID uuid.UUID, username string) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade: %v", err)
		return
	}

	client := &wsClient{
		userID:   userID,
		username: username,
		roomID:   rm.ID,
		conn:     conn,
		send:     make(chan []byte, sendBuffer),
	}

	s := h.getOrCreateSession(rm)
	h.registerClient(s, client)

	go client.writePump()
	go client.readPump(s)
}

func (h *Hub) getOrCreateSession(rm room.Room) *session {
	h.mu.Lock()
	defer h.mu.Unlock()

	if s, ok := h.rooms[rm.ID]; ok {
		return s
	}

	s := &session{
		roomID: rm.ID,
		hostID: rm.HostID,
		state: playbackState{
			videoURL:  rm.VideoURL,
			isPlaying: false,
			time:      0,
			updatedAt: time.Now(),
		},
		clients: make(map[*wsClient]struct{}),
		hub:     h,
	}
	h.rooms[rm.ID] = s
	return s
}

func (h *Hub) registerClient(s *session, c *wsClient) {
	s.mu.Lock()
	s.clients[c] = struct{}{}
	s.mu.Unlock()

	syncMsg, _ := Marshal(Outgoing{
		Type:       EventSync,
		VideoURL:   s.state.videoURL,
		IsPlaying:  s.state.isPlaying,
		Time:       s.currentTime(),
		UpdatedAt:  s.state.updatedAt.UnixMilli(),
		ServerTime: time.Now().UnixMilli(),
	})
	c.enqueue(syncMsg)

	joined, _ := Marshal(Outgoing{
		Type:     EventMemberJoined,
		UserID:   c.userID.String(),
		Username: c.username,
	})
	s.broadcast(joined, c)
}

func (h *Hub) unregisterClient(s *session, c *wsClient) {
	s.mu.Lock()
	if _, ok := s.clients[c]; !ok {
		s.mu.Unlock()
		return
	}
	delete(s.clients, c)
	empty := len(s.clients) == 0
	s.mu.Unlock()

	left, _ := Marshal(Outgoing{
		Type:   EventMemberLeft,
		UserID: c.userID.String(),
	})
	s.broadcast(left, nil)

	close(c.send)

	if empty {
		h.mu.Lock()
		delete(h.rooms, s.roomID)
		h.mu.Unlock()
	}
}
