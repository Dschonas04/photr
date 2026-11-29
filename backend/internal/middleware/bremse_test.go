package middleware

import (
	"testing"
	"time"
)

func TestBremse(t *testing.T) {
	b := NeueBremse(3, time.Minute)
	jetzt := time.Unix(1000, 0)
	b.jetzt = func() time.Time { return jetzt }
	for i := 0; i < 3; i++ {
		if b.Gesperrt("a") {
			t.Fatalf("zu früh gesperrt nach %d", i)
		}
		b.Fehlschlag("a")
	}
	if !b.Gesperrt("a") || b.Gesperrt("b") {
		t.Fatal("Sperre greift nicht oder trifft den Falschen")
	}
	jetzt = jetzt.Add(2 * time.Minute)
	if b.Gesperrt("a") {
		t.Fatal("Sperre läuft nicht ab")
	}
	b.Fehlschlag("a")
	b.Erfolg("a")
	if b.Gesperrt("a") {
		t.Fatal("Erfolg vergisst nicht")
	}
}

func TestNetz(t *testing.T) {
	for ein, aus := range map[string]string{
		"198.51.100.7": "198.51.100.7", "::ffff:198.51.100.7": "198.51.100.7",
		"2001:db8:1:2:3:4:5:6": "2001:db8:1:2::/64", "2001:db8:1:2:ffff::1": "2001:db8:1:2::/64", "kaputt": "kaputt",
	} {
		if got := Netz(ein); got != aus {
			t.Errorf("%s: %s statt %s", ein, got, aus)
		}
	}
}

func TestBekannt(t *testing.T) {
	b := NeueBekannt(time.Hour)
	jetzt := time.Unix(1000, 0)
	b.jetzt = func() time.Time { return jetzt }
	b.Merken("a")
	if !b.Ist("a") || b.Ist("b") {
		t.Fatal("falsch gemerkt")
	}
	jetzt = jetzt.Add(2 * time.Hour)
	if b.Ist("a") {
		t.Fatal("läuft nicht ab")
	}
}
