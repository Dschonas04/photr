package handlers

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	farbeMuster = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	bildMuster  = regexp.MustCompile(`^/api/bilder/[0-9a-f]{32}$`)
	// ErrNichtGefunden steht für „gibt es nicht oder darfst du nicht sehen“.
	// Beides gleich zu beantworten verrät nicht, welche privaten Sammlungen es gibt.
	ErrNichtGefunden = errors.New("nicht gefunden")
	ErrVerboten      = errors.New("verboten")
)

func fehler(c *gin.Context, code int, meldung string) {
	c.AbortWithStatusJSON(code, gin.H{"error": meldung})
}

// eingabeFehler übersetzt Bindungsfehler in eine verständliche Meldung.
func eingabeFehler(c *gin.Context, err error) {
	meldung := "Die Eingabe ist unvollständig oder zu lang."
	s := err.Error()
	switch {
	case strings.Contains(s, "'Email'"):
		meldung = "Bitte gib eine gültige E-Mail-Adresse an."
	case strings.Contains(s, "'Password'") && strings.Contains(s, "'min'"):
		meldung = "Das Passwort braucht mindestens 10 Zeichen."
	case strings.Contains(s, "'Username'"):
		meldung = "Der Benutzername braucht 3 bis 50 Zeichen."
	case strings.Contains(s, "'Title'"):
		meldung = "Bitte gib einen Titel mit höchstens 200 Zeichen an."
	}
	fehler(c, http.StatusBadRequest, meldung)
}

func idParam(c *gin.Context, name string) (int, bool) {
	id, err := strconv.Atoi(c.Param(name))
	if err != nil || id < 1 {
		fehler(c, http.StatusNotFound, "Nicht gefunden.")
		return 0, false
	}
	return id, true
}

// gueltigeBildAdresse lässt nur eigene Uploads und https-Adressen zu.
func gueltigeBildAdresse(s string) bool {
	if s == "" || bildMuster.MatchString(s) {
		return true
	}
	return strings.HasPrefix(s, "https://") && !strings.ContainsAny(s, " \"'<>\\")
}

// sammlungZugriff prüft, ob uid die Sammlung lesen (und ggf. ändern) darf.
func sammlungZugriff(ctx context.Context, db *pgxpool.Pool, id, uid int, schreiben bool) error {
	var besitzer int
	var oeffentlich bool
	err := db.QueryRow(ctx, `SELECT user_id, is_public FROM scrapbooks WHERE id = $1`, id).Scan(&besitzer, &oeffentlich)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNichtGefunden
	}
	if err != nil {
		return err
	}
	if besitzer == uid && uid != 0 {
		return nil
	}
	if !oeffentlich {
		return ErrNichtGefunden
	}
	if schreiben {
		return ErrVerboten
	}
	return nil
}

// zugriffsFehler beantwortet das Ergebnis von sammlungZugriff.
func zugriffsFehler(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNichtGefunden):
		fehler(c, http.StatusNotFound, "Diese Sammlung gibt es nicht.")
	case errors.Is(err, ErrVerboten):
		fehler(c, http.StatusForbidden, "Nur wer die Sammlung angelegt hat, kann sie ändern.")
	default:
		fehler(c, http.StatusInternalServerError, "Die Datenbank ist gerade nicht erreichbar.")
	}
}
