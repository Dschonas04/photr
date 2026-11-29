package middleware

import (
	"net/netip"
	"sync"
	"time"
)

// Bremse zählt Fehlversuche je Schlüssel (etwa IP oder E-Mail) in einem
// Zeitfenster. Wer die Grenze erreicht, muss warten, bis das Fenster abläuft.
type Bremse struct {
	mu       sync.Mutex
	grenze   int
	fenster  time.Duration
	jetzt    func() time.Time
	eintrag  map[string]*versuche
	geraeumt time.Time
}

type versuche struct {
	anzahl int
	beginn time.Time
}

func NeueBremse(grenze int, fenster time.Duration) *Bremse {
	return &Bremse{grenze: grenze, fenster: fenster, jetzt: time.Now, eintrag: map[string]*versuche{}}
}

// Gesperrt sagt, ob der Schlüssel gerade warten muss.
func (b *Bremse) Gesperrt(schluessel string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	v, ok := b.eintrag[schluessel]
	if !ok {
		return false
	}
	if b.jetzt().Sub(v.beginn) > b.fenster {
		delete(b.eintrag, schluessel)
		return false
	}
	return v.anzahl >= b.grenze
}

// Fehlschlag zählt einen Fehlversuch.
func (b *Bremse) Fehlschlag(schluessel string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.jetzt()
	// Höchstens einmal je Minute aufräumen, nicht bei jedem Fehlversuch. Die
	// Tabelle wächst damit nur um das, was in ein Zeitfenster passt.
	if now.Sub(b.geraeumt) > time.Minute {
		b.geraeumt = now
		for k, v := range b.eintrag {
			if now.Sub(v.beginn) > b.fenster {
				delete(b.eintrag, k)
			}
		}
	}
	v, ok := b.eintrag[schluessel]
	if !ok || now.Sub(v.beginn) > b.fenster {
		b.eintrag[schluessel] = &versuche{anzahl: 1, beginn: now}
		return
	}
	v.anzahl++
}

// Erfolg vergisst den Schlüssel.
func (b *Bremse) Erfolg(schluessel string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.eintrag, schluessel)
}

// Netz fasst eine Adresse für die Bremse zusammen: IPv4 einzeln, IPv6 je /64,
// weil ein Anschluss dort meist ein ganzes /64 bekommt.
func Netz(adresse string) string {
	a, err := netip.ParseAddr(adresse)
	if err != nil {
		return adresse
	}
	a = a.Unmap()
	if a.Is4() {
		return a.String()
	}
	p, _ := a.Prefix(64)
	return p.String()
}
