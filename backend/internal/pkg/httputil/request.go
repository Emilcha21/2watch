package httputil

import (
	"net/http"

	"github.com/Emilcha21/2watch/internal/auth"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func RequireUserID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		Error(w, http.StatusUnauthorized, "unauthorized")
		return uuid.Nil, false
	}
	return userID, true
}

func RoomCode(r *http.Request) string {
	return chi.URLParam(r, "code")
}
