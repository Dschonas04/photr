package middleware

import (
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
	adressen := b.konten[konto]
	if adressen == nil {
		adressen = map[string]time.Time{}
		b.konten[konto] = adressen
	}
	if _, da := adressen[adresse]; !da {
		if b.anzahl >= bekanntMax {
			b.aeltestenVerdraengen()
		}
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

// aeltestenVerdraengen wirft bei voller Liste den ältesten Eintrag hinaus,
// statt neue abzulehnen: sonst könnte, wer die Liste füllt, echte Besitzer
// daran hindern, als bekannt zu gelten.
func (b *Bekannt) aeltestenVerdraengen() {
	var konto, adresse string
	var bis time.Time
	for k, adressen := range b.konten {
		for a, t := range adressen {
			if konto == "" || t.Before(bis) {
				konto, adresse, bis = k, a, t
			}
		}
	}
	if konto == "" {
		return
	}
	delete(b.konten[konto], adresse)
	if len(b.konten[konto]) == 0 {
		delete(b.konten, konto)
	}
	b.anzahl--
}

func (b *Bekannt) Ist(konto, adresse string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	bis, ok := b.konten[konto][adresse]
	return ok && b.jetzt().Before(bis)
}
