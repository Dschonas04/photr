package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	ServerPort string
	// Größte Bilddatei in Byte.
	MaxBild int64
	// Ob sich neue Konten selbst anlegen dürfen.
	Registrierung bool
}

// Load liest die Einstellungen aus der Umgebung. Ohne ein langes JWT_SECRET
// startet Photr nicht: ein bekannter Standardwert würde jedem erlauben, sich
// gültige Anmeldungen selbst auszustellen.
func Load() (*Config, error) {
	c := &Config{
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnv("DB_PORT", "5432"),
		DBUser:        getEnv("DB_USER", "photr"),
		DBPassword:    getEnv("DB_PASSWORD", "photr"),
		DBName:        getEnv("DB_NAME", "photr"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		ServerPort:    getEnv("SERVER_PORT", "8080"),
		MaxBild:       15 << 20,
		Registrierung: getEnv("PHOTR_REGISTRIERUNG", "an") != "aus",
	}
	if len(c.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET fehlt oder ist kürzer als 32 Zeichen")
	}
	if strings.Contains(strings.ToUpper(c.JWTSecret), "CHANGE_ME") || strings.HasPrefix(c.JWTSecret, "bitte-durch") {
		return nil, errors.New("JWT_SECRET ist noch der Platzhalter aus der Vorlage")
	}
	if v := os.Getenv("PHOTR_MAX_BILD_MB"); v != "" {
		mb, err := strconv.Atoi(v)
		if err != nil || mb < 1 || mb > 100 {
			return nil, fmt.Errorf("PHOTR_MAX_BILD_MB muss zwischen 1 und 100 liegen, ist %q", v)
		}
		c.MaxBild = int64(mb) << 20
	}
	return c, nil
}

func (c *Config) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.DBUser, c.DBPassword),
		Host:     c.DBHost + ":" + c.DBPort,
		Path:     "/" + c.DBName,
		RawQuery: "sslmode=disable",
	}
	return u.String()
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
