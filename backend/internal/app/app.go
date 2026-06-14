package app

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/Emilcha21/2watch/internal/config"
	"github.com/Emilcha21/2watch/internal/database"
	"github.com/Emilcha21/2watch/internal/database/db"
	"github.com/Emilcha21/2watch/internal/room"
	"github.com/Emilcha21/2watch/internal/user"
	"github.com/Emilcha21/2watch/internal/websocket"
)

func Run() error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if err := database.RunMigrations(cfg); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	ctx := context.Background()
	pool, err := database.NewPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer pool.Close()

	queries := db.New(pool)
	userRepo := user.NewRepository(queries)
	roomRepo := room.NewRepository(queries)

	jwtCfg := user.JWTConfig(cfg.JWT.Secret, cfg.JWT.Issuer, cfg.JWT.TTLHours)
	userSvc := user.NewService(userRepo, jwtCfg)
	roomSvc := room.NewService(roomRepo)

	userHandler := user.NewHandler(userSvc)
	roomHandler := room.NewHandler(roomSvc)
	hub := websocket.NewHub(roomSvc)
	wsHandler := websocket.NewHandler(hub, roomSvc, userSvc, cfg.JWT.Secret)

	router := NewRouter(cfg, userHandler, roomHandler, wsHandler)

	addr := ":" + cfg.Server.Port
	log.Printf("server listening on %s", addr)
	return http.ListenAndServe(addr, router)
}
