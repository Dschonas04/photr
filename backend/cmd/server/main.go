package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Dschonas04/photr/backend/config"
	"github.com/Dschonas04/photr/backend/internal/api"
	"github.com/Dschonas04/photr/backend/internal/api/handlers"
	"github.com/Dschonas04/photr/backend/internal/db"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Einstellungen: %v", err)
	}
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DSN())
	for i := 0; err != nil && i < 20; i++ {
		log.Printf("warte auf die Datenbank (%d/20): %v", i+1, err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
		pool, err = db.NewPool(ctx, cfg.DSN())
	}
	if err != nil {
		log.Fatalf("keine Datenbank: %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		log.Fatalf("Schema: %v", err)
	}
	go handlers.Aufraeumen(ctx, pool)

	srv := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           api.NewRouter(pool, api.Optionen{JWTSecret: cfg.JWTSecret, MaxBild: cfg.MaxBild, Registrierung: cfg.Registrierung}),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}
	go func() {
		<-ctx.Done()
		aus, fertig := context.WithTimeout(context.Background(), 10*time.Second)
		defer fertig()
		_ = srv.Shutdown(aus)
	}()
	log.Printf("Photr hört auf %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("Server: %v", err)
	}
}
