package service

import (
	"github.com/google/uuid"
	"github.com/m_shum/classifieds-backend/internal/models"
	"github.com/m_shum/classifieds-backend/internal/repository"
)

type ListingServiceImpl struct {
	repo repository.ListingRepository
}

func NewListingService(repo repository.ListingRepository) ListingService {
	return &ListingServiceImpl{repo: repo}
}

func (s *ListingServiceImpl) GetByID(id uuid.UUID, status *string) (*models.Listing, error) {
	st := "Active"
	if status != nil && *status != "" {
		st = *status
	}
	return s.repo.GetByID(id, st)
}

func (s *ListingServiceImpl) Create(params SaveListingParams) (*models.Listing, error) {
	status := "Inactive"
	if params.Published {
		status = "Active"
	}

	listing := &models.Listing{
		ID:          uuid.New(),
		Title:       params.Title,
		Description: params.Description,
		Price:       params.Price,
		Category:    params.Category,
		Status:      status,
	}

	if err := s.repo.Create(listing); err != nil {
		return nil, err
	}
	return listing, nil
}

func (s *ListingServiceImpl) Update(id uuid.UUID, params SaveListingParams) (*models.Listing, error) {
	status := "Inactive"
	if params.Published {
		status = "Active"
	}

	listing := &models.Listing{
		Title:       params.Title,
		Description: params.Description,
		Price:       params.Price,
		Category:    params.Category,
		Status:      status,
	}

	if err := s.repo.Update(id, listing); err != nil {
		return nil, err
	}
	return listing, nil
}

func (s *ListingServiceImpl) Delete(id uuid.UUID) (*models.DeletedListing, error) {
	d, err := s.repo.Delete(id)
	if err != nil {
		return nil, err
	}
	d.Message = "Listing deleted"
	return d, nil
}

// List applies optional filters: empty category or rawSearch are passed through to the repository
// (no category filter; search pattern becomes "%%" for all titles). Coerces non-positive page/limit to defaults.
func (s *ListingServiceImpl) List(category, rawSearch string, page, limit int) (*models.PaginatedListings, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 100
	}
	offset := (page - 1) * limit
	searchLike := "%" + rawSearch + "%"

	listings, totalListings, err := s.repo.List(category, searchLike, limit, offset)
	if err != nil {
		return nil, err
	}

	var totalPages int
	if totalListings > 0 {
		totalPages = (totalListings + limit - 1) / limit
	}

	var nextPage, prevPage *int
	if offset+limit < totalListings {
		n := page + 1
		nextPage = &n
	}
	if page > 1 {
		p := page - 1
		prevPage = &p
	}

	return &models.PaginatedListings{
		Data:       listings,
		Total:      totalListings,
		TotalPages: totalPages,
		Page:       page,
		Limit:      limit,
		NextPage:   nextPage,
		PrevPage:   prevPage,
	}, nil
}
