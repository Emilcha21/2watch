package room

import (
	"context"
	"errors"

	"github.com/Emilcha21/2watch/internal/pkg/pgutil"
	"github.com/google/uuid"
)

var (
	ErrNotFound  = errors.New("room not found")
	ErrNotMember = errors.New("not a room member")
	ErrForbidden = errors.New("forbidden")
	ErrCodeExists = errors.New("room code already exists")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, hostID uuid.UUID, input CreateInput) (RoomResponse, error) {
	for range 5 {
		code, err := generateCode(6)
		if err != nil {
			return RoomResponse{}, err
		}

		room, err := s.repo.Create(ctx, input.Name, code, hostID, input.VideoURL)
		if err != nil {
			if pgutil.IsUniqueViolation(err) {
				continue
			}
			return RoomResponse{}, err
		}

		if err := s.repo.AddMember(ctx, room.ID, hostID); err != nil {
			return RoomResponse{}, err
		}

		return toRoomResponse(room), nil
	}

	return RoomResponse{}, ErrCodeExists
}

func (s *Service) GetByCode(ctx context.Context, code string) (RoomResponse, error) {
	room, err := s.repo.GetByCode(ctx, code)
	if err != nil {
		return RoomResponse{}, err
	}
	return toRoomResponse(room), nil
}

func (s *Service) Join(ctx context.Context, code string, userID uuid.UUID) (RoomResponse, error) {
	room, err := s.repo.GetByCode(ctx, code)
	if err != nil {
		return RoomResponse{}, err
	}

	if err := s.repo.AddMember(ctx, room.ID, userID); err != nil {
		return RoomResponse{}, err
	}

	return toRoomResponse(room), nil
}

func (s *Service) GetRoomForMember(ctx context.Context, code string, userID uuid.UUID) (Room, error) {
	room, err := s.repo.GetByCode(ctx, code)
	if err != nil {
		return Room{}, err
	}
	if err := s.requireMember(ctx, room.ID, userID); err != nil {
		return Room{}, err
	}
	return room, nil
}

func (s *Service) UpdateVideoURL(ctx context.Context, roomID, userID uuid.UUID, videoURL string) (RoomResponse, error) {
	room, err := s.repo.GetByID(ctx, roomID)
	if err != nil {
		return RoomResponse{}, err
	}

	if room.HostID != userID {
		return RoomResponse{}, ErrForbidden
	}

	updated, err := s.repo.UpdateVideoURL(ctx, roomID, videoURL)
	if err != nil {
		return RoomResponse{}, err
	}

	return toRoomResponse(updated), nil
}

func (s *Service) UpdateVideoByCode(ctx context.Context, code string, userID uuid.UUID, videoURL string) (RoomResponse, error) {
	room, err := s.GetRoomForMember(ctx, code, userID)
	if err != nil {
		return RoomResponse{}, err
	}
	return s.UpdateVideoURL(ctx, room.ID, userID, videoURL)
}

func (s *Service) GetMembersByCode(ctx context.Context, code string, userID uuid.UUID) ([]MemberResponse, error) {
	room, err := s.GetRoomForMember(ctx, code, userID)
	if err != nil {
		return nil, err
	}
	return s.getMembers(ctx, room.ID)
}

func (s *Service) GetMessagesByCode(ctx context.Context, code string, userID uuid.UUID, limit int32) ([]MessageResponse, error) {
	room, err := s.GetRoomForMember(ctx, code, userID)
	if err != nil {
		return nil, err
	}
	return s.getMessages(ctx, room.ID, limit)
}

func (s *Service) SendMessageByCode(ctx context.Context, code string, userID uuid.UUID, text string) (MessageResponse, error) {
	room, err := s.GetRoomForMember(ctx, code, userID)
	if err != nil {
		return MessageResponse{}, err
	}
	return s.sendMessage(ctx, room.ID, userID, text)
}

func (s *Service) SendMessage(ctx context.Context, roomID, userID uuid.UUID, text string) (MessageResponse, error) {
	if err := s.requireMember(ctx, roomID, userID); err != nil {
		return MessageResponse{}, err
	}
	return s.sendMessage(ctx, roomID, userID, text)
}

func (s *Service) getMembers(ctx context.Context, roomID uuid.UUID) ([]MemberResponse, error) {
	members, err := s.repo.GetMembers(ctx, roomID)
	if err != nil {
		return nil, err
	}

	result := make([]MemberResponse, 0, len(members))
	for _, m := range members {
		result = append(result, MemberResponse{
			ID:       m.ID,
			Username: m.Username,
			Email:    m.Email,
		})
	}
	return result, nil
}

func (s *Service) sendMessage(ctx context.Context, roomID, userID uuid.UUID, text string) (MessageResponse, error) {
	msg, err := s.repo.CreateMessage(ctx, roomID, userID, text)
	if err != nil {
		return MessageResponse{}, err
	}
	return toMessageResponse(msg), nil
}

func (s *Service) getMessages(ctx context.Context, roomID uuid.UUID, limit int32) ([]MessageResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	messages, err := s.repo.GetMessages(ctx, roomID, limit)
	if err != nil {
		return nil, err
	}

	result := make([]MessageResponse, 0, len(messages))
	for _, m := range messages {
		result = append(result, toMessageResponse(m))
	}
	return result, nil
}

func (s *Service) requireMember(ctx context.Context, roomID, userID uuid.UUID) error {
	isMember, err := s.repo.IsMember(ctx, roomID, userID)
	if err != nil {
		return err
	}
	if !isMember {
		return ErrNotMember
	}
	return nil
}
