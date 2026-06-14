package auth

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
)

func TokenFromRequest(r *http.Request) string {
	if token := r.URL.Query().Get("token"); token != "" {
		return token
	}

	header := r.Header.Get("Authorization")
	if strings.HasPrefix(header, "Bearer ") {
		return strings.TrimPrefix(header, "Bearer ")
	}

	return ""
}

func UserIDFromRequest(r *http.Request, secret string) (uuid.UUID, error) {
	token := TokenFromRequest(r)
	if token == "" {
		return uuid.Nil, ErrMissingToken
	}
	return ParseUserID(token, secret)
}
