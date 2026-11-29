package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var bildName = regexp.MustCompile(`^[0-9a-f]{32}$`)

// Erlaubte Bildarten, erkannt am Inhalt und nicht am Dateinamen.
var bildArten = map[string]bool{"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true}

type BildHandler struct {
	db  *pgxpool.Pool
	max int64
}

func NewBildHandler(db *pgxpool.Pool, max int64) *BildHandler {
	return &BildHandler{db: db, max: max}
}

// BildArt erkennt die Bildart am Anfang der Datei. Leer heißt: kein erlaubtes Bild.
func BildArt(kopf []byte) string {
	art := http.DetectContentType(kopf)
	if bildArten[art] {
		return art
	}
	return ""
}

func (h *BildHandler) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.max+1<<20)
	datei, _, err := c.Request.FormFile("datei")
	if err != nil {
		var zuGross *http.MaxBytesError
		if errors.As(err, &zuGross) {
			fehler(c, http.StatusRequestEntityTooLarge, "Das Bild ist zu groß.")
			return
		}
		fehler(c, http.StatusBadRequest, "Bitte wähle ein Bild aus.")
		return
	}
	defer datei.Close()
	daten, err := io.ReadAll(io.LimitReader(datei, h.max+1))
	if err != nil {
		fehler(c, http.StatusBadRequest, "Das Bild ließ sich nicht lesen.")
		return
	}
	if int64(len(daten)) > h.max {
		fehler(c, http.StatusRequestEntityTooLarge, "Das Bild ist zu groß.")
		return
	}
	art := BildArt(daten)
	if art == "" {
		fehler(c, http.StatusUnsupportedMediaType, "Erlaubt sind JPEG, PNG, GIF und WebP.")
		return
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		fehler(c, http.StatusInternalServerError, "Das Bild ließ sich nicht speichern.")
		return
	}
	name := hex.EncodeToString(b)
	if _, err := h.db.Exec(c.Request.Context(),
		`INSERT INTO bilder (name, user_id, mime, daten) VALUES ($1, $2, $3, $4)`,
		name, c.GetInt("user_id"), art, daten); err != nil {
		fehler(c, http.StatusInternalServerError, "Das Bild ließ sich nicht speichern.")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"url": "/api/bilder/" + name})
}

func (h *BildHandler) Get(c *gin.Context) {
	name := c.Param("name")
	if !bildName.MatchString(name) {
		fehler(c, http.StatusNotFound, "Dieses Bild gibt es nicht.")
		return
	}
	var art string
	var daten []byte
	err := h.db.QueryRow(c.Request.Context(), `SELECT mime, daten FROM bilder WHERE name = $1`, name).Scan(&art, &daten)
	if errors.Is(err, pgx.ErrNoRows) {
		fehler(c, http.StatusNotFound, "Dieses Bild gibt es nicht.")
		return
	}
	if err != nil {
		fehler(c, http.StatusInternalServerError, "Das Bild ließ sich nicht laden.")
		return
	}
	k := c.Writer.Header()
	k.Set("Cache-Control", "public, max-age=31536000, immutable")
	k.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	c.Data(http.StatusOK, art, daten)
}

// Aufraeumen löscht Bilder, die seit einem Tag an keiner Seite mehr hängen.
func Aufraeumen(ctx context.Context, db *pgxpool.Pool) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		tag, err := db.Exec(ctx, `DELETE FROM bilder b WHERE b.created_at < NOW() - INTERVAL '1 day'
			AND NOT EXISTS (SELECT 1 FROM pages p WHERE p.image_url = '/api/bilder/' || b.name)`)
		if err != nil && ctx.Err() == nil {
			log.Printf("Bilder aufräumen: %v", err)
		} else if n := tag.RowsAffected(); n > 0 {
			log.Printf("%d verwaiste Bilder gelöscht", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
