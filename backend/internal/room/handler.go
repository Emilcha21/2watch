package room

import (
	"errors"
	"net/http"

	"github.com/Emilcha21/2watch/internal/pkg/httputil"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type createRoomRequest struct {
	Name     string `json:"name"`
	VideoURL string `json:"video_url"`
}

type updateVideoRequest struct {
	VideoURL string `json:"video_url"`
}

type sendMessageRequest struct {
	Text string `json:"text"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := httputil.RequireUserID(w, r)
	if !ok {
		return
	}

	var req createRoomRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name == "" {
		httputil.Error(w, http.StatusBadRequest, "name is required")
		return
	}

	room, err := h.svc.Create(r.Context(), userID, CreateInput{
		Name:     req.Name,
		VideoURL: req.VideoURL,
	})
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to create room")
		return
	}

	httputil.JSON(w, http.StatusCreated, room)
}

func (h *Handler) GetByCode(w http.ResponseWriter, r *http.Request) {
	code := httputil.RoomCode(r)
	room, err := h.svc.GetByCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.Error(w, http.StatusNotFound, "room not found")
			return
		}
		httputil.Error(w, http.StatusInternalServerError, "failed to get room")
		return
	}

	httputil.JSON(w, http.StatusOK, room)
}

func (h *Handler) Join(w http.ResponseWriter, r *http.Request) {
	userID, ok := httputil.RequireUserID(w, r)
	if !ok {
		return
	}

	code := httputil.RoomCode(r)
	room, err := h.svc.Join(r.Context(), code, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.Error(w, http.StatusNotFound, "room not found")
			return
		}
		httputil.Error(w, http.StatusInternalServerError, "failed to join room")
		return
	}

	httputil.JSON(w, http.StatusOK, room)
}

func (h *Handler) UpdateVideo(w http.ResponseWriter, r *http.Request) {
	userID, ok := httputil.RequireUserID(w, r)
	if !ok {
		return
	}

	var req updateVideoRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	code := httputil.RoomCode(r)
	room, err := h.svc.UpdateVideoByCode(r.Context(), code, userID, req.VideoURL)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.Error(w, http.StatusNotFound, "room not found")
			return
		}
		if errors.Is(err, ErrForbidden) {
			httputil.Error(w, http.StatusForbidden, "only host can update video")
			return
		}
		if errors.Is(err, ErrNotMember) {
			httputil.Error(w, http.StatusForbidden, "not a room member")
			return
		}
		httputil.Error(w, http.StatusInternalServerError, "failed to update video")
		return
	}

	httputil.JSON(w, http.StatusOK, room)
}

func (h *Handler) GetMembers(w http.ResponseWriter, r *http.Request) {
	userID, ok := httputil.RequireUserID(w, r)
	if !ok {
		return
	}

	code := httputil.RoomCode(r)
	members, err := h.svc.GetMembersByCode(r.Context(), code, userID)
	if err != nil {
		if errors.Is(err, ErrNotMember) {
			httputil.Error(w, http.StatusForbidden, "not a room member")
			return
		}
		httputil.Error(w, http.StatusInternalServerError, "failed to get members")
		return
	}

	httputil.JSON(w, http.StatusOK, members)
}

func (h *Handler) GetMessages(w http.ResponseWriter, r *http.Request) {
	userID, ok := httputil.RequireUserID(w, r)
	if !ok {
		return
	}

	code := httputil.RoomCode(r)
	messages, err := h.svc.GetMessagesByCode(r.Context(), code, userID, 50)
	if err != nil {
		if errors.Is(err, ErrNotMember) {
			httputil.Error(w, http.StatusForbidden, "not a room member")
			return
		}
		httputil.Error(w, http.StatusInternalServerError, "failed to get messages")
		return
	}

	httputil.JSON(w, http.StatusOK, messages)
}

func (h *Handler) SendMessage(w http.ResponseWriter, r *http.Request) {
	userID, ok := httputil.RequireUserID(w, r)
	if !ok {
		return
	}

	var req sendMessageRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Text == "" {
		httputil.Error(w, http.StatusBadRequest, "text is required")
		return
	}

	code := httputil.RoomCode(r)
	msg, err := h.svc.SendMessageByCode(r.Context(), code, userID, req.Text)
	if err != nil {
		if errors.Is(err, ErrNotMember) {
			httputil.Error(w, http.StatusForbidden, "not a room member")
			return
		}
		httputil.Error(w, http.StatusInternalServerError, "failed to send message")
		return
	}

	httputil.JSON(w, http.StatusCreated, msg)
}
