package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Dschonas04/photr/backend/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PageHandler struct {
	db *pgxpool.Pool
}

func NewPageHandler(db *pgxpool.Pool) *PageHandler {
	return &PageHandler{db: db}
}

const seitenSpalten = `id, scrapbook_id, title, COALESCE(content, ''), COALESCE(image_url, ''), page_order, created_at, updated_at`

func scanSeite(row pgx.Row) (models.Page, error) {
	var p models.Page
	err := row.Scan(&p.ID, &p.ScrapbookID, &p.Title, &p.Content, &p.ImageURL, &p.PageOrder, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func (h *PageHandler) List(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	if err := sammlungZugriff(c.Request.Context(), h.db, id, c.GetInt("user_id"), false); err != nil {
		zugriffsFehler(c, err)
		return
	}
	rows, err := h.db.Query(c.Request.Context(),
		`SELECT `+seitenSpalten+` FROM pages WHERE scrapbook_id = $1 ORDER BY page_order, id`, id)
	if err != nil {
		fehler(c, http.StatusInternalServerError, "Die Seiten ließen sich nicht laden.")
		return
	}
	defer rows.Close()
	seiten := []models.Page{}
	for rows.Next() {
		p, err := scanSeite(rows)
		if err != nil {
			fehler(c, http.StatusInternalServerError, "Die Seiten ließen sich nicht laden.")
			return
		}
		seiten = append(seiten, p)
	}
	if rows.Err() != nil {
		fehler(c, http.StatusInternalServerError, "Die Seiten ließen sich nicht laden.")
		return
	}
	c.JSON(http.StatusOK, seiten)
}

func pruefeSeite(c *gin.Context) (models.PageRequest, bool) {
	var req models.PageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		eingabeFehler(c, err)
		return req, false
	}
	req.Title = strings.TrimSpace(req.Title)
	req.ImageURL = strings.TrimSpace(req.ImageURL)
	if req.Title == "" {
		fehler(c, http.StatusBadRequest, "Bitte gib der Seite einen Titel.")
		return req, false
	}
	if !gueltigeBildAdresse(req.ImageURL) {
		fehler(c, http.StatusBadRequest, "Bilder gehen nur als Upload oder als https-Adresse.")
		return req, false
	}
	return req, true
}

// beruehren setzt den Änderungszeitpunkt der Sammlung, damit sie in den Listen
// nach oben rückt.
func (h *PageHandler) beruehren(c *gin.Context, id int) {
	_, _ = h.db.Exec(c.Request.Context(), `UPDATE scrapbooks SET updated_at = NOW() WHERE id = $1`, id)
}

func (h *PageHandler) Create(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	if err := sammlungZugriff(c.Request.Context(), h.db, id, c.GetInt("user_id"), true); err != nil {
		zugriffsFehler(c, err)
		return
	}
	req, ok := pruefeSeite(c)
	if !ok {
		return
	}
	p, err := scanSeite(h.db.QueryRow(c.Request.Context(),
		`INSERT INTO pages (scrapbook_id, title, content, image_url, page_order)
		 VALUES ($1, $2, $3, $4, (SELECT COALESCE(MAX(page_order), -1) + 1 FROM pages WHERE scrapbook_id = $1))
		 RETURNING `+seitenSpalten, id, req.Title, req.Content, req.ImageURL))
	if err != nil {
		fehler(c, http.StatusInternalServerError, "Die Seite ließ sich nicht anlegen.")
		return
	}
	h.beruehren(c, id)
	c.JSON(http.StatusCreated, p)
}

func (h *PageHandler) Update(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	seite, ok := idParam(c, "pageId")
	if !ok {
		return
	}
	if err := sammlungZugriff(c.Request.Context(), h.db, id, c.GetInt("user_id"), true); err != nil {
		zugriffsFehler(c, err)
		return
	}
	req, ok := pruefeSeite(c)
	if !ok {
		return
	}
	p, err := scanSeite(h.db.QueryRow(c.Request.Context(),
		`UPDATE pages SET title = $3, content = $4, image_url = $5, updated_at = NOW()
		 WHERE id = $1 AND scrapbook_id = $2 RETURNING `+seitenSpalten, seite, id, req.Title, req.Content, req.ImageURL))
	if errors.Is(err, pgx.ErrNoRows) {
		fehler(c, http.StatusNotFound, "Diese Seite gibt es nicht.")
		return
	}
	if err != nil {
		fehler(c, http.StatusInternalServerError, "Die Seite ließ sich nicht speichern.")
		return
	}
	h.beruehren(c, id)
	c.JSON(http.StatusOK, p)
}

func (h *PageHandler) Delete(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	seite, ok := idParam(c, "pageId")
	if !ok {
		return
	}
	if err := sammlungZugriff(c.Request.Context(), h.db, id, c.GetInt("user_id"), true); err != nil {
		zugriffsFehler(c, err)
		return
	}
	tag, err := h.db.Exec(c.Request.Context(), `DELETE FROM pages WHERE id = $1 AND scrapbook_id = $2`, seite, id)
	if err != nil {
		fehler(c, http.StatusInternalServerError, "Die Seite ließ sich nicht löschen.")
		return
	}
	if tag.RowsAffected() == 0 {
		fehler(c, http.StatusNotFound, "Diese Seite gibt es nicht.")
		return
	}
	h.beruehren(c, id)
	c.Status(http.StatusNoContent)
}

// Order setzt die Reihenfolge. Die Liste muss genau die Seiten der Sammlung
// enthalten, sonst bleibt alles, wie es war.
func (h *PageHandler) Order(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	if err := sammlungZugriff(c.Request.Context(), h.db, id, c.GetInt("user_id"), true); err != nil {
		zugriffsFehler(c, err)
		return
	}
	var req models.OrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		eingabeFehler(c, err)
		return
	}
	ctx := c.Request.Context()
	tx, err := h.db.Begin(ctx)
	if err != nil {
		fehler(c, http.StatusInternalServerError, "Die Reihenfolge ließ sich nicht speichern.")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var anzahl int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM pages WHERE scrapbook_id = $1`, id).Scan(&anzahl); err != nil {
		fehler(c, http.StatusInternalServerError, "Die Reihenfolge ließ sich nicht speichern.")
		return
	}
	gesehen := map[int]bool{}
	for _, s := range req.IDs {
		gesehen[s] = true
	}
	if len(req.IDs) != anzahl || len(gesehen) != anzahl {
		fehler(c, http.StatusConflict, "Die Seiten haben sich inzwischen geändert. Bitte lade die Sammlung neu.")
		return
	}
	for i, s := range req.IDs {
		tag, err := tx.Exec(ctx, `UPDATE pages SET page_order = $3 WHERE id = $1 AND scrapbook_id = $2`, s, id, i)
		if err != nil || tag.RowsAffected() != 1 {
			fehler(c, http.StatusConflict, "Die Seiten haben sich inzwischen geändert. Bitte lade die Sammlung neu.")
			return
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE scrapbooks SET updated_at = NOW() WHERE id = $1`, id); err != nil || tx.Commit(ctx) != nil {
		fehler(c, http.StatusInternalServerError, "Die Reihenfolge ließ sich nicht speichern.")
		return
	}
	c.Status(http.StatusNoContent)
}
