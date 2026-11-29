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
