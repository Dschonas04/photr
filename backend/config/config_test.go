package config

import "testing"

func TestGeheimnisPflicht(t *testing.T) {
	for _, g := range []string{"", "kurz", "CHANGE_ME_STRONG_JWT_SECRET_AT_LEAST_32_CHARS", "bitte-durch-mindestens-32-zufaellige-zeichen-ersetzen"} {
		t.Setenv("JWT_SECRET", g)
		if _, err := Load(); err == nil {
			t.Errorf("angenommen: %q", g)
		}
	}
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("PHOTR_MAX_BILD_MB", "500")
	if _, err := Load(); err == nil {
		t.Error("500 MB angenommen")
	}
	t.Setenv("PHOTR_MAX_BILD_MB", "")
	c, err := Load()
	if err != nil || c.MaxBild != 15<<20 || !c.Registrierung {
		t.Fatalf("%v %+v", err, c)
	}
	t.Setenv("DB_PASSWORD", "p@ss wort/?")
	if c, _ := Load(); c.DSN() != "postgres://photr:p%40ss%20wort%2F%3F@localhost:5432/photr?sslmode=disable" {
		t.Errorf("DSN: %s", c.DSN())
	}
}
