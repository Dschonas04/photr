package models

import "time"

type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

type Scrapbook struct {
	ID          int       `json:"id"`
	UserID      int       `json:"user_id"`
	Owner       string    `json:"owner"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CoverColor  string    `json:"cover_color"`
	IsPublic    bool      `json:"is_public"`
	PageCount   int       `json:"page_count"`
	CoverImage  string    `json:"cover_image"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	// Nur in der Antwort auf eine einzelne Sammlung: ob der Fragende sie ändern darf.
	CanEdit bool `json:"can_edit"`
}

type Page struct {
	ID          int       `json:"id"`
	ScrapbookID int       `json:"scrapbook_id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	ImageURL    string    `json:"image_url"`
	PageOrder   int       `json:"page_order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,max=200"`
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=10,max=200"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// ScrapbookRequest gilt für Anlegen und Ändern.
type ScrapbookRequest struct {
	Title       string `json:"title" binding:"required,min=1,max=200"`
	Description string `json:"description" binding:"max=5000"`
	CoverColor  string `json:"cover_color"`
	IsPublic    bool   `json:"is_public"`
}

// PageRequest gilt für Anlegen und Ändern.
type PageRequest struct {
	Title    string `json:"title" binding:"required,min=1,max=200"`
	Content  string `json:"content" binding:"max=20000"`
	ImageURL string `json:"image_url" binding:"max=2000"`
}

type OrderRequest struct {
	IDs []int `json:"ids" binding:"required,max=1000"`
}
