package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("Verbindung zur Datenbank: %w", err)
	}
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("Datenbank antwortet nicht: %w", err)
	}
	return pool, nil
}

// Migrate legt das Schema an und zieht ältere Stände nach. Jeder Schritt darf
// beliebig oft laufen.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	schema := `
CREATE TABLE IF NOT EXISTS users (
    id         SERIAL PRIMARY KEY,
    username   VARCHAR(50)  UNIQUE NOT NULL,
    email      VARCHAR(255) UNIQUE NOT NULL,
    password   VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS scrapbooks (
    id          SERIAL PRIMARY KEY,
    user_id     INT          NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title       VARCHAR(200) NOT NULL,
    description TEXT,
    cover_color VARCHAR(20)  NOT NULL DEFAULT '#1b6ec2',
    is_public   BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pages (
    id           SERIAL PRIMARY KEY,
    scrapbook_id INT          NOT NULL REFERENCES scrapbooks(id) ON DELETE CASCADE,
    title        VARCHAR(200) NOT NULL,
    content      TEXT,
    image_url    TEXT,
    page_order   INT          NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Hochgeladene Bilder liegen in der Datenbank: dann gehört zu einer Sicherung
-- nur die Datenbank, und mehrere Backends sehen dieselben Bilder.
CREATE TABLE IF NOT EXISTS bilder (
    name       VARCHAR(64)  PRIMARY KEY,
    user_id    INT          NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    mime       VARCHAR(40)  NOT NULL,
    daten      BYTEA        NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

ALTER TABLE scrapbooks ALTER COLUMN cover_color SET DEFAULT '#1b6ec2';
UPDATE scrapbooks SET description = '' WHERE description IS NULL;
UPDATE pages SET content = '' WHERE content IS NULL;
UPDATE pages SET image_url = '' WHERE image_url IS NULL;
CREATE INDEX IF NOT EXISTS scrapbooks_user_idx   ON scrapbooks (user_id);
CREATE INDEX IF NOT EXISTS scrapbooks_public_idx ON scrapbooks (is_public, created_at DESC);
CREATE INDEX IF NOT EXISTS pages_scrapbook_idx   ON pages (scrapbook_id, page_order);
CREATE INDEX IF NOT EXISTS bilder_user_idx       ON bilder (user_id);

-- E-Mail-Adressen ohne Rücksicht auf Groß- und Kleinschreibung eindeutig.
-- Ältere Stände durften „A@x.de“ und „a@x.de“ getrennt haben; die bleiben, wie
-- sie sind, und der Index kommt erst, wenn keine solchen Paare mehr da sind.
UPDATE users u SET email = lower(u.email)
 WHERE u.email <> lower(u.email)
   AND NOT EXISTS (SELECT 1 FROM users v WHERE v.id <> u.id AND lower(v.email) = lower(u.email));
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM users GROUP BY lower(email) HAVING COUNT(*) > 1) THEN
    CREATE UNIQUE INDEX IF NOT EXISTS users_email_lower_idx ON users (lower(email));
  ELSE
    RAISE WARNING 'Photr: E-Mail-Adressen unterscheiden sich nur in der Schreibweise, Index users_email_lower_idx fehlt';
  END IF;
END $$;
`
	_, err := pool.Exec(ctx, schema)
	return err
}
