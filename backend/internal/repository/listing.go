package repository

import (
	"github.com/google/uuid"
	"github.com/m_shum/classifieds-backend/internal/models"
)

type ListingRepository interface {
	GetByID(id uuid.UUID, status string) (*models.Listing, error)
	Create(listing *models.Listing) error
	Update(id uuid.UUID, listing *models.Listing) error
	Delete(id uuid.UUID) (*models.DeletedListing, error)
	List(category, searchLike string, limit, offset int) ([]models.Listing, int, error)
}
