# Photr

[![prüfen](https://github.com/Dschonas04/photr/actions/workflows/pruefen.yml/badge.svg)](https://github.com/Dschonas04/photr/actions/workflows/pruefen.yml)
[![Release](https://img.shields.io/github/v/release/Dschonas04/photr?label=Version)](https://github.com/Dschonas04/photr/releases/latest)
[![Go 1.27](https://img.shields.io/badge/Go-1.27-00ADD8)](https://go.dev)
[![React 19](https://img.shields.io/badge/React-19-61dafb)](https://react.dev)
[![Lizenz: MIT](https://img.shields.io/badge/Lizenz-MIT-blue.svg)](LICENSE)

<img src="docs/logo.svg" alt="" width="96" align="right">

Bilder teilen: Sammlungen anlegen, mit Fotos und Text füllen und öffentlich oder privat halten.

![Entdecken: öffentliche Sammlungen mit Titelbild, Seitenzahl und wer sie angelegt hat](docs/bilder/start.png)

| Eine Sammlung | Meine Sammlungen |
| --- | --- |
| ![Sammlung mit Fotos, Text und Werkzeugen zum Bearbeiten und Sortieren](docs/bilder/sammlung.png) | ![Eigene Sammlungen, privat und öffentlich](docs/bilder/uebersicht.png) |
| **Dunkler Grundton** | **Am Telefon** |
| ![Dieselbe Sammlung im dunklen Grundton](docs/bilder/dunkel.png) | <img src="docs/bilder/handy.png" width="260" alt="Sammlung auf dem Telefon"> |

## Was Photr kann

- **Sammlungen** mit Titel, Beschreibung und Farbe, privat oder öffentlich. Das erste Bild wird zum Titelbild.
- **Seiten** mit Bild, Titel und Text. Bilder per Auswählen, Hineinziehen oder Einfügen hochladen (JPEG, PNG, GIF, WebP bis 15 MB) oder als https-Adresse angeben.
- **Bearbeiten und sortieren:** Sammlungen und Seiten ändern, Seiten nach oben und unten schieben.
- **Großansicht** mit Blättern per Pfeiltasten.
- **Teilen:** öffentliche Sammlungen lassen sich ohne Anmeldung ansehen, der Link ist mit einem Klick kopiert. Private sieht nur, wer sie angelegt hat.
- **Aussehen wie Nexora:** Seitenleiste (einklappen mit Strg+\\, Breite ziehen), Grundton grau, weiß oder dunkel und Akzentfarbe im Kontomenü, für Telefon und Desktop.

**Sicherheit:** Passwörter mit bcrypt, mindestens 10 Zeichen; nach 10 Fehlversuchen für ein Konto von derselben Adresse 15 Minuten Pause (ohne dass Fremde ein Konto für alle aussperren können). Ohne `JWT_SECRET` mit mindestens 32 Zeichen startet das Backend nicht. Bilder werden am Inhalt geprüft, nicht am Dateinamen, und mit eigener Content-Security-Policy ausgeliefert. Die Weboberfläche läuft mit strenger CSP ohne Inline-Skripte.

## Technologie-Stack

| Schicht    | Technologie                       |
|------------|-----------------------------------|
| Frontend   | React 19 + TypeScript + Vite 8    |
| Backend    | Go 1.27 + Gin                     |
| Datenbank  | PostgreSQL 16                     |
| Container  | Docker + Docker Compose           |
| Kubernetes | Kind (Kubernetes in Docker)       |

Eine Sammlung hat einen Titel, eine Beschreibung, eine Farbe und beliebig viele
Seiten mit Text und Bild. Sie ist privat oder öffentlich; öffentliche
Sammlungen erscheinen auf der Startseite. In API und Datenbank heißen
Sammlungen `scrapbooks`.

## Projektstruktur

```
photr/
├── backend/              # Go REST API
│   ├── cmd/server/       # Einstiegspunkt
│   ├── config/           # Konfiguration (Env-Variablen)
│   ├── internal/
│   │   ├── api/          # Router + Handler
│   │   ├── db/           # Datenbankverbindung & Migration
│   │   ├── middleware/   # JWT-Authentifizierung
│   │   └── models/       # Datenmodelle
│   └── Dockerfile
├── frontend/             # React-Applikation
│   ├── src/
│   │   ├── api/          # Axios-Client
│   │   ├── components/   # Wiederverwendbare Komponenten
│   │   ├── pages/        # Seitenkomponenten
│   │   └── types/        # TypeScript-Typen
│   ├── nginx.conf        # Nginx-Konfiguration
│   └── Dockerfile
├── k8s/                  # Kubernetes-Manifeste
│   ├── namespace.yaml
│   ├── secrets.yaml
│   ├── configmap.yaml
│   ├── postgres/         # PostgreSQL Deployment + Service + PVC
│   ├── backend/          # Backend Deployment + Service
│   ├── frontend/         # Frontend Deployment + Service
│   └── ingress.yaml      # Nginx Ingress
├── kind-config.yaml      # Kind-Cluster-Konfiguration
├── docker-compose.yml    # Lokale Entwicklungsumgebung
├── Makefile              # Befehle für Cluster & Deployment
└── setup.sh              # Einmaliges Setup-Skript
```

## Schnellstart

### Voraussetzungen

- [Docker](https://docs.docker.com/get-docker/)
- [Kind](https://kind.sigs.k8s.io/docs/user/quick-start/#installation)
- [kubectl](https://kubernetes.io/docs/tasks/tools/)

### Option 1: Automatisches Setup (empfohlen)

```bash
chmod +x setup.sh
./setup.sh
```

Danach `/etc/hosts` ergänzen:
```
127.0.0.1  photr.local
```
→ Browser öffnen: **http://photr.local:8000**

### Option 2: Schritt für Schritt (Makefile)

```bash
# Alles auf einmal
make deploy-all

# Oder einzeln:
make cluster-create     # Kind-Cluster anlegen
make build-images       # Docker-Images bauen
make load-images        # Images in Kind laden
make deploy-ingress     # Nginx Ingress installieren
make deploy-k8s         # Kubernetes-Manifeste anwenden

make status             # Pod-Status anzeigen
make port-forward       # Port-Forwarding starten
```

### Option 3: Lokale Entwicklung (Docker Compose)

```bash
JWT_SECRET=$(openssl rand -hex 32) make docker-up
# → http://localhost:3000 (die API liegt unter /api)

make docker-down   # Beenden
```

## Kubernetes-Architektur

```
Internet
    │
    ▼
[Ingress (nginx)]
    │
    ├──/api──► [Backend Pods (Go, 2x)] ──► [PostgreSQL]
    │
    └────────► [Frontend Pods (Nginx, 2x)]
```

### Kind-Cluster

- 1 Control-Plane-Node (mit Port-Mapping 80→8000, 443→8443)
- 2 Worker-Nodes

### Kubernetes-Ressourcen

| Ressource          | Beschreibung                              |
|--------------------|-------------------------------------------|
| Namespace          | `photr`                                   |
| Secret             | DB-Passwort + JWT-Secret                  |
| ConfigMap          | DB-Host, Port, Name, User                 |
| PVC (2Gi)          | Persistenter Speicher für PostgreSQL      |
| PostgreSQL Dep.    | 1 Replica, Liveness/Readiness Probes      |
| Backend Dep.       | 2 Replicas, Liveness/Readiness Probes     |
| Frontend Dep.      | 2 Replicas, Liveness/Readiness Probes     |
| Ingress            | `photr.local` → Frontend + Backend        |

## API-Übersicht

Anmeldung per `Authorization: Bearer <token>` aus Login oder Registrierung (7 Tage gültig). „Gast“ heißt: geht ohne Anmeldung, solange die Sammlung öffentlich ist.

| Methode | Endpunkt                            | Beschreibung                         | Anmeldung |
|---------|-------------------------------------|--------------------------------------|-----------|
| GET     | `/health`                           | Lebenszeichen                        | nein      |
| GET     | `/api/auth/status`                  | Ob Registrierung offen ist           | nein      |
| POST    | `/api/auth/register`                | Konto anlegen                        | nein      |
| POST    | `/api/auth/login`                   | Anmelden                             | nein      |
| GET     | `/api/auth/me`                      | Eigenes Konto                        | ja        |
| GET     | `/api/public/scrapbooks`            | Öffentliche Sammlungen               | nein      |
| GET     | `/api/scrapbooks`                   | Eigene Sammlungen                    | ja        |
| POST    | `/api/scrapbooks`                   | Sammlung anlegen                     | ja        |
| GET     | `/api/scrapbooks/:id`               | Sammlung                             | Gast      |
| PUT     | `/api/scrapbooks/:id`               | Sammlung ändern                      | Besitzer  |
| DELETE  | `/api/scrapbooks/:id`               | Sammlung löschen                     | Besitzer  |
| GET     | `/api/scrapbooks/:id/pages`         | Seiten                               | Gast      |
| POST    | `/api/scrapbooks/:id/pages`         | Seite anlegen                        | Besitzer  |
| PUT     | `/api/scrapbooks/:id/pages/:pid`    | Seite ändern                         | Besitzer  |
| DELETE  | `/api/scrapbooks/:id/pages/:pid`    | Seite löschen                        | Besitzer  |
| PUT     | `/api/scrapbooks/:id/order`         | Reihenfolge `{"ids":[…]}`            | Besitzer  |
| POST    | `/api/bilder`                       | Bild hochladen (Feld `datei`)        | ja        |
| GET     | `/api/bilder/:name`                 | Bild abrufen                         | nein      |

Fehler kommen als `{"error": "…"}` mit einer Meldung, die sich so anzeigen lässt.
Private Sammlungen beantworten Fremde mit 404, nicht 403: so verrät die API nicht,
welche es gibt.

## Umgebungsvariablen (Backend)

| Variable              | Standard    | Beschreibung                                     |
|-----------------------|-------------|--------------------------------------------------|
| `JWT_SECRET`          | (Pflicht)   | mindestens 32 zufällige Zeichen                  |
| `DB_HOST`             | `localhost` | PostgreSQL-Host                                  |
| `DB_PORT`             | `5432`      | PostgreSQL-Port                                  |
| `DB_USER`             | `photr`     | Datenbankbenutzer                                |
| `DB_PASSWORD`         | `photr`     | Datenbankpasswort                                |
| `DB_NAME`             | `photr`     | Datenbankname                                    |
| `SERVER_PORT`         | `8080`      | API-Port                                         |
| `PHOTR_REGISTRIERUNG` | `an`        | `aus`: keine neuen Konten über die Oberfläche    |
| `PHOTR_MAX_BILD_MB`   | `15`        | größtes Bild in MB (1 bis 100)                   |

Hochgeladene Bilder liegen in der Datenbank (Tabelle `bilder`): eine Sicherung
der Datenbank ist eine Sicherung von allem, und mehrere Backends teilen sich die
Bilder. Bilder, die seit einem Tag an keiner Seite mehr hängen, löscht das
Backend stündlich. Für Kubernetes `JWT_SECRET` und `DB_PASSWORD` in
`k8s/secrets.yaml` ersetzen.

## Mitmachen

`make docker-up` startet alles lokal. Vor einem Pull Request:

```bash
cd backend && gofmt -l . && go vet ./... && go test ./...
# mit Datenbank, der ganze Ablauf von Registrierung bis Löschen:
PHOTR_TEST_DSN=postgres://… go test -run TestAblauf ./internal/api/
cd frontend && npm ci && npm run build
```

Die CI prüft dasselbe und startet zusätzlich den ganzen Stapel mit Docker
Compose. Sicherheitslücken bitte nach [SECURITY.md](SECURITY.md) melden.

## Fertige Images

Zu jedem Release liegen Images für amd64 und arm64 auf GitHub Packages und
auf Docker Hub (`docker.io/dschohnas/…`, gleiche Namen und Tags):

- `ghcr.io/dschonas04/photr-backend`
- `ghcr.io/dschonas04/photr-frontend`

Tags: `latest`, die Version (`1.2.3`) sowie `1.2` und `1`. In `docker-compose.yml` statt `build:` jeweils `image: ghcr.io/dschonas04/photr-backend:1` bzw. `photr-frontend:1` eintragen.

## Lizenz

MIT, siehe [LICENSE](LICENSE).
