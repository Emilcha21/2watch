package app

import (
	"net/http"

	"github.com/Emilcha21/2watch/internal/config"
	"github.com/Emilcha21/2watch/internal/middleware"
	"github.com/Emilcha21/2watch/internal/room"
	"github.com/Emilcha21/2watch/internal/user"
	"github.com/Emilcha21/2watch/internal/websocket"
	"github.com/go-chi/chi/v5"
)

func NewRouter(
	cfg config.AppConfig,
	userHandler *user.Handler,
	roomHandler *room.Handler,
	wsHandler *websocket.Handler,
) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.CORS)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/register", userHandler.Register)
		r.Post("/auth/login", userHandler.Login)

		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(cfg.JWT.Secret))

			r.Get("/users/me", userHandler.Me)

			r.Post("/rooms", roomHandler.Create)
			r.Get("/rooms/{code}", roomHandler.GetByCode)
			r.Post("/rooms/{code}/join", roomHandler.Join)
			r.Patch("/rooms/{code}/video", roomHandler.UpdateVideo)
			r.Get("/rooms/{code}/members", roomHandler.GetMembers)
			r.Get("/rooms/{code}/messages", roomHandler.GetMessages)
			r.Post("/rooms/{code}/messages", roomHandler.SendMessage)
			r.Get("/rooms/{code}/ws", wsHandler.ServeWS)
		})
	})

	return r
}
