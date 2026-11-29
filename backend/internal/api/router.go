package api

import (
	"net/http"

	"github.com/Dschonas04/photr/backend/internal/api/handlers"
	"github.com/Dschonas04/photr/backend/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Optionen struct {
	JWTSecret     string
	MaxBild       int64
	Registrierung bool
}

func NewRouter(db *pgxpool.Pool, o Optionen) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), gin.LoggerWithConfig(gin.LoggerConfig{SkipPaths: []string{"/health"}}), middleware.Sicherheitskopf())
	// Davor steht nginx aus dem Frontend-Container; nur ihm wird X-Forwarded-For geglaubt.
	_ = r.SetTrustedProxies([]string{"127.0.0.1", "::1", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"})
	r.MaxMultipartMemory = 8 << 20

	auth := handlers.NewAuthHandler(db, o.JWTSecret, o.Registrierung)
	sammlungen := handlers.NewScrapbookHandler(db)
	seiten := handlers.NewPageHandler(db)
	bilder := handlers.NewBildHandler(db, o.MaxBild)
	pflicht := middleware.Auth(o.JWTSecret)
	gast := middleware.Optional(o.JWTSecret)

	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	a := r.Group("/api")
	a.GET("/auth/status", auth.Status)
	a.POST("/auth/register", auth.Register)
	a.POST("/auth/login", auth.Login)
	a.GET("/auth/me", pflicht, auth.Me)

	// Lesen geht auch ohne Anmeldung, solange die Sammlung öffentlich ist.
	a.GET("/public/scrapbooks", sammlungen.ListPublic)
	a.GET("/scrapbooks/:id", gast, sammlungen.Get)
	a.GET("/scrapbooks/:id/pages", gast, seiten.List)
	a.GET("/bilder/:name", bilder.Get)

	a.GET("/scrapbooks", pflicht, sammlungen.List)
	a.POST("/scrapbooks", pflicht, sammlungen.Create)
	a.PUT("/scrapbooks/:id", pflicht, sammlungen.Update)
	a.DELETE("/scrapbooks/:id", pflicht, sammlungen.Delete)
	a.POST("/scrapbooks/:id/pages", pflicht, seiten.Create)
	a.PUT("/scrapbooks/:id/pages/:pageId", pflicht, seiten.Update)
	a.DELETE("/scrapbooks/:id/pages/:pageId", pflicht, seiten.Delete)
	a.PUT("/scrapbooks/:id/order", pflicht, seiten.Order)
	a.POST("/bilder", pflicht, bilder.Upload)

	r.NoRoute(func(c *gin.Context) { c.JSON(http.StatusNotFound, gin.H{"error": "Nicht gefunden."}) })
	return r
}
