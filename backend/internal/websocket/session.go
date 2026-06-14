package websocket

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
)

type playbackState struct {
	videoURL  string
	isPlaying bool
	time      float64
	updatedAt time.Time
}

type session struct {
	roomID  uuid.UUID
	hostID  uuid.UUID
	state   playbackState
	clients map[*wsClient]struct{}
	mu      sync.RWMutex
	hub     *Hub
}

func (s *session) currentTime() float64 {
	if !s.state.isPlaying {
		return s.state.time
	}
	return s.state.time + time.Since(s.state.updatedAt).Seconds()
}

func (s *session) broadcast(data []byte, exclude *wsClient) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for c := range s.clients {
		if c == exclude {
			continue
		}
		c.enqueue(data)
	}
}

func (s *session) handleMessage(c *wsClient, msg Incoming) {
	ctx := context.Background()

	switch msg.Type {
	case EventPing:
		data, _ := Marshal(Outgoing{Type: EventPong})
		c.enqueue(data)

	case EventPlay:
		s.mu.Lock()
		s.state.time = msg.Time
		s.state.isPlaying = true
		s.state.updatedAt = time.Now()
		s.mu.Unlock()

		out, _ := Marshal(Outgoing{
			Type:   EventPlay,
			Time:   msg.Time,
			UserID: c.userID.String(),
		})
		s.broadcast(out, c)

	case EventPause:
		s.mu.Lock()
		s.state.time = msg.Time
		s.state.isPlaying = false
		s.state.updatedAt = time.Now()
		s.mu.Unlock()

		out, _ := Marshal(Outgoing{
			Type:   EventPause,
			Time:   msg.Time,
			UserID: c.userID.String(),
		})
		s.broadcast(out, c)

	case EventSeek:
		s.mu.Lock()
		s.state.time = msg.Time
		s.state.updatedAt = time.Now()
		s.mu.Unlock()

		out, _ := Marshal(Outgoing{
			Type:   EventSeek,
			Time:   msg.Time,
			UserID: c.userID.String(),
		})
		s.broadcast(out, c)

	case EventVideo:
		if c.userID != s.hostID {
			c.sendError("only host can change video")
			return
		}
		if msg.URL == "" {
			c.sendError("url is required")
			return
		}

		updated, err := s.hub.roomSvc.UpdateVideoURL(ctx, s.roomID, c.userID, msg.URL)
		if err != nil {
			c.sendError("failed to update video")
			return
		}

		s.mu.Lock()
		s.state.videoURL = updated.VideoURL
		s.state.time = 0
		s.state.isPlaying = false
		s.state.updatedAt = time.Now()
		s.mu.Unlock()

		out, _ := Marshal(Outgoing{
			Type:   EventVideo,
			URL:    updated.VideoURL,
			UserID: c.userID.String(),
		})
		s.broadcast(out, nil)

	case EventChat:
		if msg.Text == "" {
			c.sendError("text is required")
			return
		}

		chat, err := s.hub.roomSvc.SendMessage(ctx, s.roomID, c.userID, msg.Text)
		if err != nil {
			c.sendError("failed to send message")
			return
		}

		out, _ := Marshal(Outgoing{
			Type:      EventChat,
			UserID:    chat.UserID.String(),
			Username:  c.username,
			Text:      chat.Text,
			MessageID: chat.ID.String(),
			CreatedAt: chat.CreatedAt.Format(time.RFC3339),
		})
		s.broadcast(out, nil)

	default:
		c.sendError("unknown event type")
	}
}
