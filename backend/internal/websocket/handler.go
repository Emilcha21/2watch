package websocket

import (
	"errors"
	"net/http"

	"github.com/Emilcha21/2watch/internal/auth"
	"github.com/Emilcha21/2watch/internal/pkg/httputil"
	"github.com/Emilcha21/2watch/internal/room"
	"github.com/Emilcha21/2watch/internal/user"
)

type Handler struct {
	hub       *Hub
	roomSvc   *room.Service
	userSvc   *user.Service
	jwtSecret string
}

func NewHandler(hub *Hub, roomSvc *room.Service, userSvc *user.Service, jwtSecret string) *Handler {
	return &Handler{
		hub:       hub,
		roomSvc:   roomSvc,
		userSvc:   userSvc,
		jwtSecret: jwtSecret,
	}
}

func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
	userID, err := auth.UserIDFromRequest(r, h.jwtSecret)
	if err != nil {
		if errors.Is(err, auth.ErrMissingToken) {
			httputil.Error(w, http.StatusUnauthorized, "missing token")
			return
		}
		httputil.Error(w, http.StatusUnauthorized, "invalid token")
		return
	}

	code := httputil.RoomCode(r)
	rm, err := h.roomSvc.GetRoomForMember(r.Context(), code, userID)
	if err != nil {
		if errors.Is(err, room.ErrNotMember) || errors.Is(err, room.ErrNotFound) {
			httputil.Error(w, http.StatusForbidden, "not a room member")
			return
		}
		httputil.Error(w, http.StatusInternalServerError, "failed to access room")
		return
	}

	u, err := h.userSvc.GetByID(r.Context(), userID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to get user")
		return
	}

	h.hub.HandleWS(w, r, rm, userID, u.Username)
}
