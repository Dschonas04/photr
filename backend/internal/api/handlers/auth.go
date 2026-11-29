package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Dschonas04/photr/backend/internal/middleware"
	"github.com/Dschonas04/photr/backend/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// Ein gültiger Hash, damit eine unbekannte E-Mail genauso lange braucht wie
// ein falsches Passwort.
var blindHash, _ = bcrypt.GenerateFromPassword([]byte("photr-blind-vergleich"), bcrypt.DefaultCost)

type AuthHandler struct {
	db            *pgxpool.Pool
	jwtSecret     string
	registrierung bool
	// Je Adresse großzügig, je Adresse und Konto streng. Eine Sperre nur am
	// Konto ließe Fremde das Konto eines anderen aussperren.
	bremseIP   *middleware.Bremse
	bremsePaar *middleware.Bremse
	// Gegen Raten von vielen Adressen aus: je Konto eine hohe Grenze, die ein
	// einzelner Störer kaum erreicht, ein verteilter Angriff aber schon.
	bremseKonto *middleware.Bremse
	// Adressen, von denen sich jemand schon erfolgreich in ein Konto angemeldet
	// hat. Für sie gilt die Kontogrenze nicht: so sperrt ein verteilter Angriff
	// nur Fremde aus, nicht den Besitzer an seinem gewohnten Anschluss.
	bekannt *middleware.Bekannt
}

func NewAuthHandler(db *pgxpool.Pool, jwtSecret string, registrierung bool) *AuthHandler {
	return &AuthHandler{db: db, jwtSecret: jwtSecret, registrierung: registrierung,
		bremseIP: middleware.NeueBremse(30, 15*time.Minute), bremsePaar: middleware.NeueBremse(10, 15*time.Minute),
		bremseKonto: middleware.NeueBremse(100, 15*time.Minute), bekannt: middleware.NeueBekannt(30 * 24 * time.Hour)}
}

func (h *AuthHandler) Register(c *gin.Context) {
	if !h.registrierung {
		fehler(c, http.StatusForbidden, "Neue Konten legt hier nur die Verwaltung an.")
		return
	}
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		eingabeFehler(c, err)
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		fehler(c, http.StatusInternalServerError, "Das Passwort ließ sich nicht verarbeiten.")
		return
	}

	var user models.User
	err = h.db.QueryRow(c.Request.Context(),
		`INSERT INTO users (username, email, password) VALUES ($1, $2, $3)
		 RETURNING id, username, email, created_at`,
		req.Username, req.Email, string(hash),
	).Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt)
	if err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" {
			if strings.Contains(pg.ConstraintName, "username") {
				fehler(c, http.StatusConflict, "Dieser Benutzername ist schon vergeben.")
			} else {
				fehler(c, http.StatusConflict, "Mit dieser E-Mail-Adresse gibt es schon ein Konto.")
			}
			return
		}
		fehler(c, http.StatusInternalServerError, "Das Konto ließ sich nicht anlegen.")
		return
	}
	h.antworten(c, http.StatusCreated, user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		eingabeFehler(c, err)
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	ip := middleware.Netz(c.ClientIP())
	paar := ip + "|" + email
	if h.bremseIP.Gesperrt(ip) || h.bremsePaar.Gesperrt(paar) || (h.bremseKonto.Gesperrt(email) && !h.bekannt.Ist(email, ip)) {
		fehler(c, http.StatusTooManyRequests, "Zu viele Fehlversuche. Bitte versuche es in einer Viertelstunde noch einmal.")
		return
	}

	var user models.User
	err := h.db.QueryRow(c.Request.Context(),
		`SELECT id, username, email, password, created_at FROM users WHERE lower(email) = $1`, email,
	).Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.CreatedAt)
	hash := blindHash
	if err == nil {
		hash = []byte(user.Password)
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(req.Password)) != nil || err != nil {
		h.bremseIP.Fehlschlag(ip)
		h.bremsePaar.Fehlschlag(paar)
		h.bremseKonto.Fehlschlag(email)
		fehler(c, http.StatusUnauthorized, "E-Mail-Adresse oder Passwort stimmen nicht.")
		return
	}
	h.bremsePaar.Erfolg(paar)
	h.bekannt.Merken(email, ip)
	h.antworten(c, http.StatusOK, user)
}

func (h *AuthHandler) Me(c *gin.Context) {
	var user models.User
	err := h.db.QueryRow(c.Request.Context(),
		`SELECT id, username, email, created_at FROM users WHERE id = $1`, c.GetInt("user_id"),
	).Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt)
	if err != nil {
		fehler(c, http.StatusUnauthorized, "Dieses Konto gibt es nicht mehr.")
		return
	}
	c.JSON(http.StatusOK, user)
}

// Status sagt der Oberfläche, ob sie „Registrieren“ anbieten soll.
func (h *AuthHandler) Status(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"registrierung": h.registrierung})
}

func (h *AuthHandler) antworten(c *gin.Context, code int, user models.User) {
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"iat":     time.Now().Unix(),
		"exp":     time.Now().Add(7 * 24 * time.Hour).Unix(),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(h.jwtSecret))
	if err != nil {
		fehler(c, http.StatusInternalServerError, "Die Anmeldung ließ sich nicht ausstellen.")
		return
	}
	c.JSON(code, models.AuthResponse{Token: token, User: user})
}
