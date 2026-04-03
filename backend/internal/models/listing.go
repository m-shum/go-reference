package models

import (
	"time"

	"github.com/google/uuid"
)

type Listing struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title" binding:"required,max=255"`
	Description string     `json:"description"`
	Price       *float64   `json:"price" binding:"omitempty,gte=0"`
	Category    string     `json:"category" binding:"required,max=50"`
	Status      string     `json:"status" binding:"required,oneof=Active Inactive Deleted"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
}

func GetScanFields(l *Listing) []any {
	return []any{
		&l.ID,
		&l.Title,
		&l.Description,
		&l.Price,
		&l.Category,
		&l.Status,
		&l.CreatedAt,
		&l.UpdatedAt,
		&l.DeletedAt,
	}
}

type PaginatedListings struct {
	Data       []Listing `json:"data"`
	Total      int       `json:"total"`
	TotalPages int       `json:"total_pages"`
	Page       int       `json:"page"`
	Limit      int       `json:"limit"`
	NextPage   *int      `json:"next_page"`
	PrevPage   *int      `json:"prev_page"`
}

type DeletedListing struct {
	Message    string     `json:"message"`
	ID         uuid.UUID  `json:"id"`
	Status     string     `json:"status"`
	UpdatedAt  time.Time  `json:"updated_at"`
	DeletedAt  *time.Time `json:"deleted_at"`
}