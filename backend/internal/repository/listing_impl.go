package repository

import (
	"database/sql"

	"github.com/google/uuid"
	"github.com/m_shum/classifieds-backend/internal/models"
)

type ListingRepositoryImpl struct {
	db *sql.DB
}

func NewListingRepository(db *sql.DB) ListingRepository {
	return &ListingRepositoryImpl{db: db}
}

func (r *ListingRepositoryImpl) GetByID(id uuid.UUID, status string) (*models.Listing, error) {
	var listing models.Listing

	query := `SELECT id, title, description, price, category, status, created_at, updated_at, deleted_at
			  FROM listings WHERE id = $1 AND status = $2`

	err := r.db.QueryRow(query, id, status).Scan(models.GetScanFields(&listing)...)
	if err != nil {
		return nil, err
	}

	return &listing, nil
}

func (r *ListingRepositoryImpl) Create(listing *models.Listing) error {
	query := `INSERT INTO listings (id, title, description, price, category, status)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, title, description, price, category, status, created_at, updated_at, deleted_at`
	return r.db.QueryRow(query, listing.ID, listing.Title, listing.Description, listing.Price, listing.Category, listing.Status).
		Scan(models.GetScanFields(listing)...)
}

func (r *ListingRepositoryImpl) Update(id uuid.UUID, listing *models.Listing) error {
	query := `
            UPDATE listings
            SET title = $1, description = $2, price = $3, category = $4, status = $5, updated_at = CURRENT_TIMESTAMP
            WHERE id = $6
            RETURNING id, title, description, price, category, status, created_at, updated_at, deleted_at`
	return r.db.QueryRow(query, listing.Title, listing.Description, listing.Price, listing.Category, listing.Status, id).
		Scan(models.GetScanFields(listing)...)
}

func (r *ListingRepositoryImpl) Delete(id uuid.UUID) (*models.DeletedListing, error) {
	query := `UPDATE listings SET status = 'Deleted' WHERE id = $1 RETURNING status, updated_at, deleted_at`
	d := models.DeletedListing{ID: id}
	err := r.db.QueryRow(query, id).Scan(&d.Status, &d.UpdatedAt, &d.DeletedAt)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *ListingRepositoryImpl) List(category, searchLike string, limit, offset int) ([]models.Listing, int, error) {
	filters := `
            WHERE status = 'Active'
              AND ($1 = '' OR category = $1)
              AND ($2 = '%%' OR title ILIKE $2)`

	var total int
	countQuery := "SELECT COUNT(*) FROM listings" + filters
	if err := r.db.QueryRow(countQuery, category, searchLike).Scan(&total); err != nil {
		return nil, 0, err
	}

	listingsQuery := `
            SELECT id, title, description, price, category, status, created_at, updated_at
            FROM listings ` + filters + `
            ORDER BY created_at DESC
            LIMIT $3 OFFSET $4`

	rows, err := r.db.Query(listingsQuery, category, searchLike, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	listings := make([]models.Listing, 0)
	for rows.Next() {
		var l models.Listing
		if err := rows.Scan(
			&l.ID,
			&l.Title,
			&l.Description,
			&l.Price,
			&l.Category,
			&l.Status,
			&l.CreatedAt,
			&l.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		listings = append(listings, l)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return listings, total, nil
}
