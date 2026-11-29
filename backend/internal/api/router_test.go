package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const geheimnis = "test-geheimnis-mit-mindestens-32-zeichen"

func router() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return NewRouter(nil, Optionen{JWTSecret: geheimnis, MaxBild: 1 << 20, Registrierung: true})
}

func ruf(r *gin.Engine, methode, weg, token, rumpf string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	q := httptest.NewRequest(methode, weg, strings.NewReader(rumpf))
	if rumpf != "" {
		q.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		q.Header.Set("Authorization", "Bearer "+token)
	}
	r.ServeHTTP(w, q)
	return w
}

func token(t *testing.T, claims jwt.MapClaims, methode jwt.SigningMethod, schluessel any) string {
	t.Helper()
	s, err := jwt.NewWithClaims(methode, claims).SignedString(schluessel)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestGesundheitUndKopf(t *testing.T) {
	w := ruf(router(), http.MethodGet, "/health", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("/health: %d", w.Code)
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("nosniff fehlt")
	}
}

// Geschützte Wege ohne gültiges Token: 401, die Datenbank wird nie gefragt.
func TestSchutzOhneAnmeldung(t *testing.T) {
	r := router()
	fremd := token(t, jwt.MapClaims{"user_id": 1, "exp": time.Now().Add(time.Hour).Unix()}, jwt.SigningMethodHS256, []byte("anderes-geheimnis-mit-mindestens-32-zeichen"))
	abgelaufen := token(t, jwt.MapClaims{"user_id": 1, "exp": time.Now().Add(-time.Hour).Unix()}, jwt.SigningMethodHS256, []byte(geheimnis))
	ohneAblauf := token(t, jwt.MapClaims{"user_id": 1}, jwt.SigningMethodHS256, []byte(geheimnis))
	keine := token(t, jwt.MapClaims{"user_id": 1, "exp": time.Now().Add(time.Hour).Unix()}, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType)

	faelle := []struct{ methode, weg string }{
		{http.MethodGet, "/api/scrapbooks"},
		{http.MethodGet, "/api/auth/me"},
		{http.MethodPost, "/api/scrapbooks"},
		{http.MethodPut, "/api/scrapbooks/1"},
		{http.MethodDelete, "/api/scrapbooks/1"},
		{http.MethodPost, "/api/scrapbooks/1/pages"},
		{http.MethodPut, "/api/scrapbooks/1/pages/2"},
		{http.MethodDelete, "/api/scrapbooks/1/pages/2"},
		{http.MethodPut, "/api/scrapbooks/1/order"},
		{http.MethodPost, "/api/bilder"},
	}
	for _, f := range faelle {
		for name, tk := range map[string]string{"ohne": "", "fremd": fremd, "abgelaufen": abgelaufen, "ohneAblauf": ohneAblauf, "none": keine} {
			if w := ruf(r, f.methode, f.weg, tk, ""); w.Code != http.StatusUnauthorized {
				t.Errorf("%s %s (%s): %d", f.methode, f.weg, name, w.Code)
			}
		}
	}
}

func TestEingabenWerdenGeprueft(t *testing.T) {
	r := router()
	for _, f := range []struct{ weg, rumpf, teil string }{
		{"/api/auth/register", `{"username":"jo","email":"a@b.de","password":"lang-genug-1"}`, "Benutzername"},
		{"/api/auth/register", `{"username":"jonas","email":"kein","password":"lang-genug-1"}`, "E-Mail"},
		{"/api/auth/register", `{"username":"jonas","email":"a@b.de","password":"kurz"}`, "10 Zeichen"},
		{"/api/auth/login", `{"email":"a@b.de"}`, ""},
	} {
		w := ruf(r, http.MethodPost, f.weg, "", f.rumpf)
		if w.Code != http.StatusBadRequest || !bytes.Contains(w.Body.Bytes(), []byte(f.teil)) {
			t.Errorf("%s %s: %d %s", f.weg, f.rumpf, w.Code, w.Body)
		}
	}
}

func TestUnbekannteWege(t *testing.T) {
	r := router()
	for _, weg := range []string{"/api/gibtsnicht", "/api/bilder/../../etc/passwd", "/api/bilder/xyz"} {
		if w := ruf(r, http.MethodGet, weg, "", ""); w.Code != http.StatusNotFound {
			t.Errorf("%s: %d", weg, w.Code)
		}
	}
}
