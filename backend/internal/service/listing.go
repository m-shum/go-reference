package service

import (
	"github.com/google/uuid"
	"github.com/m_shum/classifieds-backend/internal/models"
)

type SaveListingParams struct {
	Title       string
	Description string
	Price       *float64
	Category    string
	Published   bool
}

type ListingService interface {
	GetByID(id uuid.UUID, status *string) (*models.Listing, error)
	Create(params SaveListingParams) (*models.Listing, error)
	Update(id uuid.UUID, params SaveListingParams) (*models.Listing, error)
	Delete(id uuid.UUID) (*models.DeletedListing, error)
	// List returns active listings. category and rawSearch may be empty (no filter).
	// page and limit should be positive; callers normally default page to 1 and limit to 100 when omitted.
	List(category, rawSearch string, page, limit int) (*models.PaginatedListings, error)
}
