package room

import (
	"time"

	"github.com/google/uuid"
)

type Room struct {
	ID        uuid.UUID
	Name      string
	Code      string
	HostID    uuid.UUID
	VideoURL  string
	CreatedAt time.Time
}

type Member struct {
	ID        uuid.UUID
	Username  string
	Email     string
	CreatedAt time.Time
}

type RoomMessage struct {
	ID        uuid.UUID
	RoomID    uuid.UUID
	UserID    uuid.UUID
	Text      string
	CreatedAt time.Time
}
