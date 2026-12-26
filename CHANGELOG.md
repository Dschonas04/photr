# Änderungen

## Unveröffentlicht

### Geändert
- Aussehen nach dem Designsystem im Baukasten (0.14.0): dessen `basis.css` liegt jetzt unverändert unter `frontend/src/basis.css`, `stil.css` enthält nur noch Eigenes.
- Labels sind normaler Text ohne Fläche und Rahmen. Die Farbe einer Sammlung steht als kleines Quadrat vor dem Titel, Sammlungen ohne Bild zeigen ein neutrales Titelfeld.
- Meldungen sind neutral mit farbigem Strich links, Rot füllt nur noch den Knopf in der Rückfrage. Formulare höchstens 560 px breit, „Öffentlich“ ist ein Schalter.

## 2.3.0: 2026-12-23

### Geändert
- Aussehen wie Nexora: warmes Hellgrau, helle Seitenleiste, runde Ecken. Schwarz bleibt der Akzent, die Linien-Symbole bleiben. Grauweiß, Reinweiß und Dunkel sind wieder wählbar.

## 2.2.0: 2026-12-23

### Geändert
- Schwarz und Weiß statt Blau: schwarze Seitenleiste, schwarze Knöpfe, im dunklen Ton weiße. Ein anderer Akzent bleibt im Kontomenü wählbar.
- Linien-Symbole (Lucide) in Menü und Knöpfen statt Schriftzeichen.

## 2.1.0: 2026-12-22

### Geändert
- Neues Aussehen aus dem Baukasten: farbige Seitenleiste, gerade Kanten, dichtere Tabellen, hell oder dunkel. Der Ton Grauweiß entfällt.

## 2.0.4: 2026-11-29

### Behoben
- Verdrängte die volle Liste bekannter Adressen den einzigen Eintrag des Kontos, das sich gerade anmeldet, ging dessen neue Adresse verloren.
- Bei voller Liste geht das älteste Hundertstel auf einmal, statt bei jeder Anmeldung die ganze Liste zu durchsuchen.

## 2.0.3: 2026-11-29

### Sicherheit
- Ist die Liste bekannter Adressen voll, verdrängt ein neuer Eintrag den ältesten, statt abgelehnt zu werden. Wer die Liste füllt, kann echte Besitzer so nicht daran hindern, als bekannt zu gelten.

## 2.0.2: 2026-11-29

### Sicherheit
- Die Listen der Anmeldesperre sind begrenzt (höchstens 20 bekannte Adressen je Konto, 100.000 insgesamt) und werden höchstens einmal je Minute aufgeräumt statt bei jedem Fehlversuch. Viele Fehlversuche von vielen Adressen können den Dienst so nicht mehr ausbremsen.

## 2.0.1: 2026-11-29

### Sicherheit
- Die Grenze je Konto gegen verteiltes Raten gilt nicht für Adressen, von denen sich jemand in den letzten 30 Tagen erfolgreich in dieses Konto angemeldet hat. So kann ein Angreifer den Besitzer nicht an seinem gewohnten Anschluss aussperren.

## 2.0.0: 2026-11-29

### Neu
- Sammlungen und Seiten bearbeiten, Seiten sortieren.
- Bilder hochladen: auswählen, hineinziehen oder einfügen (JPEG, PNG, GIF, WebP bis 15 MB). Sie liegen in der Datenbank; verwaiste Bilder räumt das Backend nach einem Tag weg.
- Titelbild und Seitenzahl auf jeder Karte, Suche auf der Startseite, Großansicht mit Blättern.
- Öffentliche Sammlungen lassen sich ohne Anmeldung ansehen und per Link teilen.
- Rückfragen und Meldungen im eigenen Stil statt Browser-Dialogen, Ladeplatzhalter, Seite „Nicht gefunden“, Seitentitel im Browser.
- `PHOTR_REGISTRIERUNG=aus` schließt die Registrierung, `PHOTR_MAX_BILD_MB` setzt die Bildgröße.

### Sicherheit
- Seiten privater Sammlungen waren für jedes angemeldete Konto lesbar. Jetzt sieht sie nur, wer die Sammlung angelegt hat; Fremde bekommen 404.
- Ohne `JWT_SECRET` mit mindestens 32 Zeichen (und nicht der Platzhalter) startet das Backend nicht mehr. Kubernetes legt das Secret mit Zufallswerten an.
- Anmeldung: nach 10 Fehlversuchen für ein Konto von derselben Adresse (oder 30 von einer Adresse insgesamt, IPv6 je /64) 15 Minuten Pause; von anderswo bleibt das Konto erreichbar, bis 100 Fehlversuche aus dem ganzen Netz es ebenfalls bremsen. Unbekannte E-Mail und falsches Passwort brauchen gleich lang. nginx überschreibt X-Forwarded-For, damit sich die Sperre nicht umgehen lässt.
- E-Mail-Adressen sind ohne Rücksicht auf Groß- und Kleinschreibung eindeutig.
- Passwörter mindestens 10 Zeichen. Bildadressen nur als Upload oder https. Bilder werden am Inhalt erkannt.
- Strenge Content-Security-Policy und Sicherheitskopfzeilen in nginx und API, Backend läuft nicht mehr als root, Postgres ist in Docker Compose nicht mehr von außen erreichbar.

### Geändert
- Fehlermeldungen auf Deutsch und so formuliert, dass die Oberfläche sie zeigen kann.
- Adressen: `/meine`, `/neu`, `/sammlung/:id`, `/anmelden`; die alten leiten weiter.
- axios entfernt, die Oberfläche nutzt fetch.
- Sauberes Herunterfahren, Zeitgrenzen im HTTP-Server, Ablauftest gegen eine echte Datenbank in der CI.

## 1.1.0: 2026-11-29

- Aussehen und Bedienung wie Nexora: Seitenleiste links (einklappen mit Strg+\, Breite ziehen), Grundton grau, weiß oder dunkel, Akzentfarbe im Kontomenü, ruhige Karten statt bunter Kacheln.

## 1.0.0: 2026-11-16

Erste Version mit fertigen Container-Images auf GitHub Packages (amd64, arm64).

- Go 1.27.4
