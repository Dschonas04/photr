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
	b.Merken("tom", "a")
	if !b.Ist("tom", "a") || b.Ist("tom", "b") || b.Ist("lena", "a") {
		t.Fatal("falsch gemerkt")
	}
	// Je Konto höchstens 20: die älteste fällt heraus.
	for i := 0; i < bekanntJeKonto; i++ {
		jetzt = jetzt.Add(time.Second)
		b.Merken("tom", string(rune('A'+i)))
	}
	if b.Ist("tom", "a") || !b.Ist("tom", "A") || len(b.konten["tom"]) != bekanntJeKonto || b.anzahl != bekanntJeKonto {
		t.Fatalf("Grenze je Konto: %d Einträge, Zähler %d", len(b.konten["tom"]), b.anzahl)
	}
	jetzt = jetzt.Add(2 * time.Hour)
	if b.Ist("tom", "A") {
		t.Fatal("läuft nicht ab")
	}
	b.Merken("lena", "x")
	if b.anzahl != 1 || len(b.konten) != 1 {
		t.Fatalf("aufräumen: Zähler %d, Konten %d", b.anzahl, len(b.konten))
	}
}

func TestBekanntVollVerdraengt(t *testing.T) {
	b := NeueBekannt(time.Hour)
	jetzt := time.Unix(1000, 0)
	b.jetzt = func() time.Time { return jetzt }
	b.anzahl = bekanntMax - 1
	b.Merken("alt", "a")
	jetzt = jetzt.Add(time.Second)
	b.Merken("neu", "b")
	if !b.Ist("neu", "b") || b.Ist("alt", "a") {
		t.Fatal("volle Liste nimmt Neues nicht auf oder verdrängt das Falsche")
	}
}

// Verdrängt die volle Liste den einzigen Eintrag des Kontos, das gerade
// angemeldet wird, darf die neue Adresse trotzdem nicht verloren gehen.
func TestBekanntVollGleichesKonto(t *testing.T) {
	b := NeueBekannt(time.Hour)
	jetzt := time.Unix(1000, 0)
	b.jetzt = func() time.Time { return jetzt }
	b.anzahl = bekanntMax - 1
	b.Merken("tom", "a")
	jetzt = jetzt.Add(time.Second)
	b.Merken("tom", "b")
	if !b.Ist("tom", "b") {
		t.Fatal("neue Adresse verloren")
	}
}
