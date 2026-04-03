package repository

import (
	"github.com/google/uuid"
	"github.com/m_shum/classifieds-backend/internal/models"
)

type MockListingRepository struct {
	GetByIDFunc func(id uuid.UUID, status string) (*models.Listing, error)
	CreateFunc  func(listing *models.Listing) error
	UpdateFunc  func(id uuid.UUID, listing *models.Listing) error
	DeleteFunc  func(id uuid.UUID) (*models.DeletedListing, error)
	ListFunc    func(category, searchLike string, limit, offset int) ([]models.Listing, int, error)
}

func (m *MockListingRepository) GetByID(id uuid.UUID, status string) (*models.Listing, error) {
	return m.GetByIDFunc(id, status)
}

func (m *MockListingRepository) Create(listing *models.Listing) error {
	return m.CreateFunc(listing)
}

func (m *MockListingRepository) Update(id uuid.UUID, listing *models.Listing) error {
	return m.UpdateFunc(id, listing)
}

func (m *MockListingRepository) Delete(id uuid.UUID) (*models.DeletedListing, error) {
	return m.DeleteFunc(id)
}

func (m *MockListingRepository) List(category, searchLike string, limit, offset int) ([]models.Listing, int, error) {
	return m.ListFunc(category, searchLike, limit, offset)
}
