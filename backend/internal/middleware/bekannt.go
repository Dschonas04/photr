package middleware

import (
	"sort"
	"sync"
	"time"
)

// Grenzen, damit die Liste nicht beliebig wächst: insgesamt und je Konto.
const (
	bekanntMax      = 100000
	bekanntJeKonto  = 20
	aufraeumAbstand = time.Minute
)

// Bekannt merkt sich Adressen je Konto für eine Weile, nach einer
// erfolgreichen Anmeldung.
type Bekannt struct {
	mu       sync.Mutex
	dauer    time.Duration
	jetzt    func() time.Time
	konten   map[string]map[string]time.Time
	anzahl   int
	geraeumt time.Time
}

func NeueBekannt(dauer time.Duration) *Bekannt {
	return &Bekannt{dauer: dauer, jetzt: time.Now, konten: map[string]map[string]time.Time{}}
}

// aufraeumen läuft höchstens einmal je Minute, nicht bei jedem Eintrag.
func (b *Bekannt) aufraeumen(now time.Time) {
	if now.Sub(b.geraeumt) < aufraeumAbstand {
		return
	}
	b.geraeumt = now
	for konto, adressen := range b.konten {
		for a, bis := range adressen {
			if now.After(bis) {
				delete(adressen, a)
				b.anzahl--
			}
		}
		if len(adressen) == 0 {
			delete(b.konten, konto)
		}
	}
}

func (b *Bekannt) Merken(konto, adresse string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.jetzt()
	b.aufraeumen(now)
	if _, da := b.konten[konto][adresse]; !da && b.anzahl >= bekanntMax {
		b.aeltesteVerdraengen()
	}
	// Erst nach dem Verdrängen holen: es kann die Liste dieses Kontos entfernt haben.
	adressen := b.konten[konto]
	if adressen == nil {
		adressen = map[string]time.Time{}
		b.konten[konto] = adressen
	}
	if _, da := adressen[adresse]; !da {
		if len(adressen) >= bekanntJeKonto {
			// Die älteste Adresse dieses Kontos weicht.
			var alt string
			var altBis time.Time
			for a, bis := range adressen {
				if alt == "" || bis.Before(altBis) {
					alt, altBis = a, bis
				}
			}
			delete(adressen, alt)
			b.anzahl--
		}
		b.anzahl++
	}
	adressen[adresse] = now.Add(b.dauer)
}

// aeltesteVerdraengen wirft bei voller Liste das älteste Hundertstel hinaus,
// statt neue Einträge abzulehnen. Abgelaufene gehen dabei zuerst, weil sie die
// ältesten Zeitpunkte haben. Ein Durchlauf schafft Platz für viele Anmeldungen,
// die Arbeit verteilt sich also.
func (b *Bekannt) aeltesteVerdraengen() {
	type eintrag struct {
		konto, adresse string
		bis            time.Time
	}
	alle := make([]eintrag, 0, b.anzahl)
	for k, adressen := range b.konten {
		for a, t := range adressen {
			alle = append(alle, eintrag{k, a, t})
		}
	}
	sort.Slice(alle, func(i, j int) bool { return alle[i].bis.Before(alle[j].bis) })
	weg := len(alle)/100 + 1
	for _, e := range alle[:min(weg, len(alle))] {
		delete(b.konten[e.konto], e.adresse)
		if len(b.konten[e.konto]) == 0 {
			delete(b.konten, e.konto)
		}
		b.anzahl--
	}
}

func (b *Bekannt) Ist(konto, adresse string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	bis, ok := b.konten[konto][adresse]
	return ok && b.jetzt().Before(bis)
}
