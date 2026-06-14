package room

import (
	"context"
	"errors"

	"github.com/Emilcha21/2watch/internal/database"
	"github.com/Emilcha21/2watch/internal/database/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Repository struct {
	q *db.Queries
}

func NewRepository(q *db.Queries) *Repository {
	return &Repository{q: q}
}

func (r *Repository) Create(ctx context.Context, name, code string, hostID uuid.UUID, videoURL string) (Room, error) {
	row, err := r.q.CreateRoom(ctx, db.CreateRoomParams{
		Name:     name,
		Code:     code,
		HostID:   database.UUIDFromGo(hostID),
		VideoUrl: videoURL,
	})
	if err != nil {
		return Room{}, err
	}
	return toRoom(row), nil
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (Room, error) {
	row, err := r.q.GetRoomByID(ctx, database.UUIDFromGo(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Room{}, ErrNotFound
		}
		return Room{}, err
	}
	return toRoom(row), nil
}

func (r *Repository) GetByCode(ctx context.Context, code string) (Room, error) {
	row, err := r.q.GetRoomByCode(ctx, code)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Room{}, ErrNotFound
		}
		return Room{}, err
	}
	return toRoom(row), nil
}

func (r *Repository) UpdateVideoURL(ctx context.Context, id uuid.UUID, videoURL string) (Room, error) {
	row, err := r.q.UpdateRoomVideoURL(ctx, db.UpdateRoomVideoURLParams{
		ID:       database.UUIDFromGo(id),
		VideoUrl: videoURL,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Room{}, ErrNotFound
		}
		return Room{}, err
	}
	return toRoom(row), nil
}

func (r *Repository) AddMember(ctx context.Context, roomID, userID uuid.UUID) error {
	return r.q.AddRoomMember(ctx, db.AddRoomMemberParams{
		RoomID: database.UUIDFromGo(roomID),
		UserID: database.UUIDFromGo(userID),
	})
}

func (r *Repository) IsMember(ctx context.Context, roomID, userID uuid.UUID) (bool, error) {
	return r.q.IsRoomMember(ctx, db.IsRoomMemberParams{
		RoomID: database.UUIDFromGo(roomID),
		UserID: database.UUIDFromGo(userID),
	})
}

func (r *Repository) GetMembers(ctx context.Context, roomID uuid.UUID) ([]Member, error) {
	rows, err := r.q.GetRoomMembers(ctx, database.UUIDFromGo(roomID))
	if err != nil {
		return nil, err
	}

	members := make([]Member, 0, len(rows))
	for _, row := range rows {
		members = append(members, Member{
			ID:        database.UUIDToGo(row.ID),
			Username:  row.Username,
			Email:     row.Email,
			CreatedAt: row.CreatedAt.Time,
		})
	}
	return members, nil
}

func (r *Repository) CreateMessage(ctx context.Context, roomID, userID uuid.UUID, text string) (RoomMessage, error) {
	row, err := r.q.CreateRoomMessage(ctx, db.CreateRoomMessageParams{
		RoomID: database.UUIDFromGo(roomID),
		UserID: database.UUIDFromGo(userID),
		Text:   text,
	})
	if err != nil {
		return RoomMessage{}, err
	}
	return toMessage(row), nil
}

func (r *Repository) GetMessages(ctx context.Context, roomID uuid.UUID, limit int32) ([]RoomMessage, error) {
	rows, err := r.q.GetRoomMessages(ctx, db.GetRoomMessagesParams{
		RoomID: database.UUIDFromGo(roomID),
		Limit:  limit,
	})
	if err != nil {
		return nil, err
	}

	messages := make([]RoomMessage, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, toMessage(row))
	}
	return messages, nil
}

func toRoom(row db.Room) Room {
	return Room{
		ID:        database.UUIDToGo(row.ID),
		Name:      row.Name,
		Code:      row.Code,
		HostID:    database.UUIDToGo(row.HostID),
		VideoURL:  row.VideoUrl,
		CreatedAt: row.CreatedAt.Time,
	}
}

func toMessage(row db.RoomMessage) RoomMessage {
	return RoomMessage{
		ID:        database.UUIDToGo(row.ID),
		RoomID:    database.UUIDToGo(row.RoomID),
		UserID:    database.UUIDToGo(row.UserID),
		Text:      row.Text,
		CreatedAt: row.CreatedAt.Time,
	}
}
