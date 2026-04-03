package models

import (
	"database/sql/driver"
	"time"

	"github.com/google/uuid"
)

type MockListing struct {
	ID          uuid.UUID
	Title       string
	Description string
	Price       float64
	Category    string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

func (m MockListing) ToDriverValues() []driver.Value {
	return []driver.Value{
		m.ID, m.Title, m.Description, m.Price,
		m.Category, m.Status, m.CreatedAt, m.UpdatedAt,
	}
}
