package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// nutzerAusToken liest die Konto-ID aus einem Bearer-Token. Null heißt: kein
// oder kein gültiges Token.
func nutzerAusToken(c *gin.Context, geheimnis string) (int, bool) {
	kopf := c.GetHeader("Authorization")
	if !strings.HasPrefix(kopf, "Bearer ") {
		return 0, false
	}
	token, err := jwt.Parse(strings.TrimPrefix(kopf, "Bearer "), func(t *jwt.Token) (any, error) {
		return []byte(geheimnis), nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil || !token.Valid {
		return 0, false
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, false
	}
	id, ok := claims["user_id"].(float64)
	if !ok || id < 1 {
		return 0, false
	}
	return int(id), true
}

// Auth verlangt eine gültige Anmeldung.
func Auth(geheimnis string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := nutzerAusToken(c, geheimnis)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Bitte melde dich an."})
			return
		}
		c.Set("user_id", id)
		c.Next()
	}
}

// Optional setzt die Konto-ID, wenn eine gültige Anmeldung mitkommt, und lässt
// die Anfrage sonst als Gast durch. Für alles, was öffentlich lesbar ist.
func Optional(geheimnis string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if id, ok := nutzerAusToken(c, geheimnis); ok {
			c.Set("user_id", id)
		}
		c.Next()
	}
}

// Sicherheitskopf setzt die Kopfzeilen, die jede Antwort tragen soll.
func Sicherheitskopf() gin.HandlerFunc {
	return func(c *gin.Context) {
		k := c.Writer.Header()
		k.Set("X-Content-Type-Options", "nosniff")
		k.Set("Referrer-Policy", "same-origin")
		k.Set("X-Frame-Options", "DENY")
		c.Next()
	}
}
