package api

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"github.com/Dschonas04/photr/backend/internal/db"
	"github.com/gin-gonic/gin"
)

// TestAblauf spielt den ganzen Weg gegen eine echte Datenbank durch. Läuft nur
// mit PHOTR_TEST_DSN, etwa in der CI mit einem Postgres-Dienst.
func TestAblauf(t *testing.T) {
	dsn := os.Getenv("PHOTR_TEST_DSN")
	if dsn == "" {
		t.Skip("PHOTR_TEST_DSN nicht gesetzt")
	}
	ctx := context.Background()
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, `DROP TABLE IF EXISTS bilder, pages, scrapbooks, users`); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("zweite Migration: %v", err)
	}
	gin.SetMode(gin.TestMode)
	r := NewRouter(pool, Optionen{JWTSecret: geheimnis, MaxBild: 1 << 20, Registrierung: true})

	los := func(methode, weg, tk string, rumpf any) (int, map[string]any, []any) {
		t.Helper()
		var b []byte
		if rumpf != nil {
			b, _ = json.Marshal(rumpf)
		}
		w := ruf(r, methode, weg, tk, string(b))
		var m map[string]any
		var l []any
		_ = json.Unmarshal(w.Body.Bytes(), &m)
		_ = json.Unmarshal(w.Body.Bytes(), &l)
		return w.Code, m, l
	}
	konto := func(name string) string {
		code, m, _ := los("POST", "/api/auth/register", "", map[string]string{"username": name, "email": name + "@Beispiel.de", "password": "ein-langes-passwort"})
		if code != 201 {
			t.Fatalf("register %s: %d %v", name, code, m)
		}
		return m["token"].(string)
	}
	lena, tom := konto("lena"), konto("tom")

	if code, _, _ := los("POST", "/api/auth/register", "", map[string]string{"username": "lena", "email": "x@y.de", "password": "ein-langes-passwort"}); code != 409 {
		t.Fatalf("doppelter Name: %d", code)
	}
	if code, _, _ := los("POST", "/api/auth/login", "", map[string]string{"email": "LENA@beispiel.de", "password": "ein-langes-passwort"}); code != 200 {
		t.Fatalf("Anmeldung mit anderer Schreibweise: %d", code)
	}
	if code, _, _ := los("POST", "/api/auth/register", "", map[string]string{"username": "lena2", "email": "LENA@BEISPIEL.DE", "password": "ein-langes-passwort"}); code != 409 {
		t.Fatalf("E-Mail in anderer Schreibweise doppelt: %d", code)
	}

	// Fehlversuche sperren Adresse und Konto zusammen, nicht das Konto für alle.
	anmelden := func(adresse, passwort string) int {
		b, _ := json.Marshal(map[string]string{"email": "tom@beispiel.de", "password": passwort})
		q := httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(b))
		q.Header.Set("Content-Type", "application/json")
		q.Header.Set("X-Forwarded-For", "203.0.113.99")
		q.RemoteAddr = adresse + ":4000"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, q)
		return w.Code
	}
	for i := 0; i < 10; i++ {
		anmelden("198.51.100.7", "falsch")
	}
	if code := anmelden("198.51.100.7", "ein-langes-passwort"); code != 429 {
		t.Fatalf("Angreifer nicht gebremst: %d", code)
	}
	if code := anmelden("198.51.100.8", "ein-langes-passwort"); code != 200 {
		t.Fatalf("Tom von anderer Adresse ausgesperrt: %d", code)
	}
	// Verteilt geraten: nach 100 Fehlversuchen von vielen Adressen ist das Konto zu.
	for i := 0; i < 100; i++ {
		anmelden("192.0.2."+strconv.Itoa(i%250+1), "falsch")
	}
	if code := anmelden("203.0.113.5", "ein-langes-passwort"); code != 429 {
		t.Fatalf("verteiltes Raten nicht gebremst: %d", code)
	}
	// Von seinem gewohnten Anschluss kommt Tom trotzdem herein.
	if code := anmelden("198.51.100.8", "ein-langes-passwort"); code != 200 {
		t.Fatalf("Besitzer am bekannten Anschluss ausgesperrt: %d", code)
	}

	code, s, _ := los("POST", "/api/scrapbooks", lena, map[string]any{"title": "Privat", "cover_color": "#2ea043"})
	if code != 201 || s["can_edit"] != true || s["owner"] != "lena" {
		t.Fatalf("anlegen: %d %v", code, s)
	}
	id := strconv.Itoa(int(s["id"].(float64)))
	if code, _, _ := los("POST", "/api/scrapbooks", lena, map[string]any{"title": "x", "cover_color": "red;"}); code != 400 {
		t.Fatalf("Farbe ungeprüft: %d", code)
	}

	// Seiten anlegen, Reihenfolge vergibt der Server.
	var seiten []string
	for _, titel := range []string{"Eins", "Zwei", "Drei"} {
		code, p, _ := los("POST", "/api/scrapbooks/"+id+"/pages", lena, map[string]any{"title": titel, "content": "Text"})
		if code != 201 {
			t.Fatalf("Seite: %d %v", code, p)
		}
		seiten = append(seiten, strconv.Itoa(int(p["id"].(float64))))
	}
	if code, _, _ := los("POST", "/api/scrapbooks/"+id+"/pages", lena, map[string]any{"title": "x", "image_url": "javascript:alert(1)"}); code != 400 {
		t.Fatalf("Bildadresse ungeprüft: %d", code)
	}

	// Privat: weder Gast noch Tom sehen etwas, auch nicht die Seiten.
	for name, tk := range map[string]string{"Gast": "", "Tom": tom} {
		for _, weg := range []string{"/api/scrapbooks/" + id, "/api/scrapbooks/" + id + "/pages"} {
			if code, _, _ := los("GET", weg, tk, nil); code != 404 {
				t.Errorf("%s sieht %s: %d", name, weg, code)
			}
		}
	}
	if _, _, l := los("GET", "/api/public/scrapbooks", "", nil); len(l) != 0 {
		t.Fatal("private Sammlung öffentlich gelistet")
	}

	// Öffentlich machen: lesen ja, ändern nein.
	if code, _, _ := los("PUT", "/api/scrapbooks/"+id, lena, map[string]any{"title": "Offen", "description": "D", "cover_color": "#2ea043", "is_public": true}); code != 200 {
		t.Fatalf("ändern: %d", code)
	}
	if code, s, _ := los("GET", "/api/scrapbooks/"+id, "", nil); code != 200 || s["can_edit"] != false || s["page_count"].(float64) != 3 {
		t.Fatalf("Gast liest: %d %v", code, s)
	}
	if code, _, l := los("GET", "/api/scrapbooks/"+id+"/pages", tom, nil); code != 200 || len(l) != 3 {
		t.Fatalf("Tom liest Seiten: %d", code)
	}
	for _, f := range []struct{ m, w string }{
		{"PUT", "/api/scrapbooks/" + id}, {"DELETE", "/api/scrapbooks/" + id},
		{"POST", "/api/scrapbooks/" + id + "/pages"}, {"PUT", "/api/scrapbooks/" + id + "/pages/" + seiten[0]},
		{"DELETE", "/api/scrapbooks/" + id + "/pages/" + seiten[0]},
	} {
		if code, _, _ := los(f.m, f.w, tom, map[string]any{"title": "Fremd", "cover_color": "#2ea043"}); code != 403 {
			t.Errorf("Tom %s %s: %d", f.m, f.w, code)
		}
	}
	if code, _, _ := los("PUT", "/api/scrapbooks/"+id+"/order", tom, map[string]any{"ids": []string{}}); code != 403 && code != 400 {
		t.Errorf("Tom sortiert: %d", code)
	}

	// Reihenfolge umdrehen, unvollständige Liste ablehnen.
	n := func(s string) int { i, _ := strconv.Atoi(s); return i }
	if code, _, _ := los("PUT", "/api/scrapbooks/"+id+"/order", lena, map[string]any{"ids": []int{n(seiten[2]), n(seiten[1]), n(seiten[0])}}); code != 204 {
		t.Fatalf("sortieren: %d", code)
	}
	if _, _, l := los("GET", "/api/scrapbooks/"+id+"/pages", lena, nil); l[0].(map[string]any)["title"] != "Drei" {
		t.Fatalf("Reihenfolge: %v", l)
	}
	if code, _, _ := los("PUT", "/api/scrapbooks/"+id+"/order", lena, map[string]any{"ids": []int{n(seiten[0])}}); code != 409 {
		t.Fatalf("unvollständige Reihenfolge: %d", code)
	}

	// Bild hochladen, abrufen, an eine Seite hängen: wird Titelbild.
	var form bytes.Buffer
	mw := multipart.NewWriter(&form)
	fw, _ := mw.CreateFormFile("datei", "a.png")
	_, _ = fw.Write([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDRbeliebig"))
	_ = mw.Close()
	q := httptest.NewRequest("POST", "/api/bilder", &form)
	q.Header.Set("Content-Type", mw.FormDataContentType())
	q.Header.Set("Authorization", "Bearer "+lena)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, q)
	var bild map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &bild)
	if w.Code != 201 || bild["url"] == "" {
		t.Fatalf("Upload: %d %s", w.Code, w.Body)
	}
	w = ruf(r, "GET", bild["url"], "", "")
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("Bild abrufen: %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	if code, _, _ := los("PUT", "/api/scrapbooks/"+id+"/pages/"+seiten[1], lena, map[string]any{"title": "Zwei", "image_url": bild["url"]}); code != 200 {
		t.Fatalf("Bild an Seite: %d", code)
	}
	if _, s, _ := los("GET", "/api/scrapbooks/"+id, "", nil); s["cover_image"] != bild["url"] {
		t.Fatalf("Titelbild: %v", s["cover_image"])
	}

	// Löschen räumt die Seiten mit ab.
	if code, _, _ := los("DELETE", "/api/scrapbooks/"+id, lena, nil); code != 204 {
		t.Fatalf("löschen: %d", code)
	}
	var rest int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM pages`).Scan(&rest)
	if rest != 0 {
		t.Fatalf("%d Seiten übrig", rest)
	}
}
