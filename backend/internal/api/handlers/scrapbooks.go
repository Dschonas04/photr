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

type ScrapbookHandler struct {
	db *pgxpool.Pool
}

func NewScrapbookHandler(db *pgxpool.Pool) *ScrapbookHandler {
	return &ScrapbookHandler{db: db}
}

// Spalten einer Sammlung samt Seitenzahl und erstem Bild als Titelbild.
const sammlungSpalten = `s.id, s.user_id, u.username, s.title, COALESCE(s.description, ''), s.cover_color, s.is_public,
	(SELECT COUNT(*) FROM pages p WHERE p.scrapbook_id = s.id),
	COALESCE((SELECT p.image_url FROM pages p WHERE p.scrapbook_id = s.id AND COALESCE(p.image_url, '') <> ''
	          ORDER BY p.page_order, p.id LIMIT 1), ''),
	s.created_at, s.updated_at
	FROM scrapbooks s JOIN users u ON u.id = s.user_id`

func scanSammlung(row pgx.Row) (models.Scrapbook, error) {
	var s models.Scrapbook
	err := row.Scan(&s.ID, &s.UserID, &s.Owner, &s.Title, &s.Description, &s.CoverColor, &s.IsPublic,
		&s.PageCount, &s.CoverImage, &s.CreatedAt, &s.UpdatedAt)
	return s, err
}

func (h *ScrapbookHandler) liste(c *gin.Context, sql string, args ...any) {
	rows, err := h.db.Query(c.Request.Context(), sql, args...)
	if err != nil {
		fehler(c, http.StatusInternalServerError, "Die Sammlungen ließen sich nicht laden.")
		return
	}
	defer rows.Close()
	liste := []models.Scrapbook{}
	for rows.Next() {
		s, err := scanSammlung(rows)
		if err != nil {
			fehler(c, http.StatusInternalServerError, "Die Sammlungen ließen sich nicht laden.")
			return
		}
		liste = append(liste, s)
	}
	if rows.Err() != nil {
		fehler(c, http.StatusInternalServerError, "Die Sammlungen ließen sich nicht laden.")
		return
	}
	c.JSON(http.StatusOK, liste)
}

func (h *ScrapbookHandler) List(c *gin.Context) {
	h.liste(c, `SELECT `+sammlungSpalten+` WHERE s.user_id = $1 ORDER BY s.updated_at DESC`, c.GetInt("user_id"))
}

func (h *ScrapbookHandler) ListPublic(c *gin.Context) {
	h.liste(c, `SELECT `+sammlungSpalten+` WHERE s.is_public ORDER BY s.updated_at DESC LIMIT 100`)
}

func pruefeSammlung(c *gin.Context) (models.ScrapbookRequest, bool) {
	var req models.ScrapbookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		eingabeFehler(c, err)
		return req, false
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	if req.Title == "" {
		fehler(c, http.StatusBadRequest, "Bitte gib einen Titel an.")
		return req, false
	}
	if req.CoverColor == "" {
		req.CoverColor = "#1b6ec2"
	}
	if !farbeMuster.MatchString(req.CoverColor) {
		fehler(c, http.StatusBadRequest, "Die Farbe muss als #RRGGBB angegeben sein.")
		return req, false
	}
	return req, true
}

func (h *ScrapbookHandler) Create(c *gin.Context) {
	req, ok := pruefeSammlung(c)
	if !ok {
		return
	}
	var id int
	err := h.db.QueryRow(c.Request.Context(),
		`INSERT INTO scrapbooks (user_id, title, description, cover_color, is_public)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		c.GetInt("user_id"), req.Title, req.Description, req.CoverColor, req.IsPublic,
	).Scan(&id)
	if err != nil {
		fehler(c, http.StatusInternalServerError, "Die Sammlung ließ sich nicht anlegen.")
		return
	}
	h.einzeln(c, id, http.StatusCreated)
}

func (h *ScrapbookHandler) einzeln(c *gin.Context, id, code int) {
	s, err := scanSammlung(h.db.QueryRow(c.Request.Context(), `SELECT `+sammlungSpalten+` WHERE s.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		fehler(c, http.StatusNotFound, "Diese Sammlung gibt es nicht.")
		return
	}
	if err != nil {
		fehler(c, http.StatusInternalServerError, "Die Sammlung ließ sich nicht laden.")
		return
	}
	uid := c.GetInt("user_id")
	if !s.IsPublic && s.UserID != uid {
		fehler(c, http.StatusNotFound, "Diese Sammlung gibt es nicht.")
		return
	}
	s.CanEdit = uid != 0 && s.UserID == uid
	c.JSON(code, s)
}

func (h *ScrapbookHandler) Get(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	h.einzeln(c, id, http.StatusOK)
}

func (h *ScrapbookHandler) Update(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	if err := sammlungZugriff(c.Request.Context(), h.db, id, c.GetInt("user_id"), true); err != nil {
		zugriffsFehler(c, err)
		return
	}
	req, ok := pruefeSammlung(c)
	if !ok {
		return
	}
	_, err := h.db.Exec(c.Request.Context(),
		`UPDATE scrapbooks SET title = $2, description = $3, cover_color = $4, is_public = $5, updated_at = NOW()
		 WHERE id = $1`, id, req.Title, req.Description, req.CoverColor, req.IsPublic)
	if err != nil {
		fehler(c, http.StatusInternalServerError, "Die Sammlung ließ sich nicht speichern.")
		return
	}
	h.einzeln(c, id, http.StatusOK)
}

func (h *ScrapbookHandler) Delete(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	if err := sammlungZugriff(c.Request.Context(), h.db, id, c.GetInt("user_id"), true); err != nil {
		zugriffsFehler(c, err)
		return
	}
	if _, err := h.db.Exec(c.Request.Context(), `DELETE FROM scrapbooks WHERE id = $1`, id); err != nil {
		fehler(c, http.StatusInternalServerError, "Die Sammlung ließ sich nicht löschen.")
		return
	}
	c.Status(http.StatusNoContent)
}
