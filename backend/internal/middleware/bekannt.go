package middleware

import (
	"sync"
	"time"
)

// Bekannt merkt sich Schlüssel für eine Weile, etwa „Adresse|Konto“ nach einer
// erfolgreichen Anmeldung.
type Bekannt struct {
	mu    sync.Mutex
	dauer time.Duration
	jetzt func() time.Time
	bis   map[string]time.Time
}

func NeueBekannt(dauer time.Duration) *Bekannt {
	return &Bekannt{dauer: dauer, jetzt: time.Now, bis: map[string]time.Time{}}
}

func (b *Bekannt) Merken(schluessel string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.jetzt()
	if len(b.bis) > 50000 {
		for k, t := range b.bis {
			if now.After(t) {
				delete(b.bis, k)
			}
		}
	}
	b.bis[schluessel] = now.Add(b.dauer)
}

func (b *Bekannt) Ist(schluessel string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	t, ok := b.bis[schluessel]
	return ok && b.jetzt().Before(t)
}
