package websocket

import "encoding/json"

const (
	EventSync         = "sync"
	EventPlay         = "play"
	EventPause        = "pause"
	EventSeek         = "seek"
	EventVideo        = "video"
	EventChat         = "chat"
	EventMemberJoined = "member_joined"
	EventMemberLeft   = "member_left"
	EventPing         = "ping"
	EventPong         = "pong"
	EventError        = "error"
)

type Incoming struct {
	Type string  `json:"type"`
	Time float64 `json:"time,omitempty"`
	URL  string  `json:"url,omitempty"`
	Text string  `json:"text,omitempty"`
}

type Outgoing struct {
	Type       string  `json:"type"`
	VideoURL   string  `json:"video_url,omitempty"`
	IsPlaying  bool    `json:"is_playing,omitempty"`
	Time       float64 `json:"time,omitempty"`
	UpdatedAt  int64   `json:"updated_at,omitempty"`
	URL        string  `json:"url,omitempty"`
	UserID     string  `json:"user_id,omitempty"`
	Username   string  `json:"username,omitempty"`
	Text       string  `json:"text,omitempty"`
	MessageID  string  `json:"message_id,omitempty"`
	CreatedAt  string  `json:"created_at,omitempty"`
	ServerTime int64   `json:"server_time,omitempty"`
	Message    string  `json:"message,omitempty"`
}

func Marshal(v Outgoing) ([]byte, error) {
	return json.Marshal(v)
}

func UnmarshalIncoming(data []byte) (Incoming, error) {
	var msg Incoming
	err := json.Unmarshal(data, &msg)
	return msg, err
}
