package handlers

import "testing"

func TestBildAdressen(t *testing.T) {
	gut := []string{"", "/api/bilder/0123456789abcdef0123456789abcdef", "https://example.org/a.jpg"}
	schlecht := []string{"javascript:alert(1)", "http://example.org/a.jpg", "/api/bilder/../x", "https://a.de/\"onerror=x", "data:image/png;base64,AAAA", "//boese.de/a.png"}
	for _, s := range gut {
		if !gueltigeBildAdresse(s) {
			t.Errorf("abgelehnt: %q", s)
		}
	}
	for _, s := range schlecht {
		if gueltigeBildAdresse(s) {
			t.Errorf("durchgelassen: %q", s)
		}
	}
}

func TestBildArt(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	jpg := []byte{0xff, 0xd8, 0xff, 0xe0, 0, 0x10, 'J', 'F', 'I', 'F'}
	if BildArt(png) != "image/png" || BildArt(jpg) != "image/jpeg" {
		t.Fatal("Bilder nicht erkannt")
	}
	for _, s := range [][]byte{[]byte("<svg xmlns='http://www.w3.org/2000/svg'><script>alert(1)</script></svg>"), []byte("<html><script>"), []byte("%PDF-1.7")} {
		if BildArt(s) != "" {
			t.Errorf("durchgelassen: %q", s)
		}
	}
}
