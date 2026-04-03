//go:build integration

package repository_test

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/m_shum/classifieds-backend/internal/models"
	"github.com/m_shum/classifieds-backend/internal/repository"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

var testDB *sql.DB

func TestMain(m *testing.M) {
	ctx := context.Background()

	pgc, err := postgres.Run(ctx,
		"postgres:15-alpine",
		postgres.WithInitScripts("../../../init.sql", "../../../seed_listings.sql"),
		// PostgreSQL restarts after running init scripts, so wait for the second
		// "ready to accept connections" log line before attempting to connect.
		tc.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").WithOccurrence(2),
		),
	)
	if err != nil {
		panic("start postgres container: " + err.Error())
	}
	defer pgc.Terminate(ctx) //nolint:errcheck

	connStr, err := pgc.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		panic("connection string: " + err.Error())
	}

	testDB, err = sql.Open("postgres", connStr)
	if err != nil {
		panic("open db: " + err.Error())
	}
	defer testDB.Close()

	os.Exit(m.Run())
}

func ptr[T any](v T) *T { return &v }

// seedListing inserts l into the test database and registers cleanup to delete it.
func seedListing(t *testing.T, l *models.Listing) {
	t.Helper()
	_, err := testDB.Exec(
		`INSERT INTO listings (id, title, description, price, category, status) VALUES ($1, $2, $3, $4, $5, $6)`,
		l.ID, l.Title, l.Description, l.Price, l.Category, l.Status,
	)
	if err != nil {
		t.Fatalf("seedListing: %v", err)
	}
	t.Cleanup(func() {
		testDB.Exec(`DELETE FROM listings WHERE id = $1`, l.ID) //nolint:errcheck
	})
}

// ---- GetByID ----

func TestGetByID(t *testing.T) {
	repo := repository.NewListingRepository(testDB)

	// "Mountain Bike - Trek", Active — seeded by seed_listings.sql
	activeID := uuid.MustParse("3660b670-d107-435c-935a-c4206797154f")

	tests := []struct {
		name    string
		id      uuid.UUID
		status  string
		wantErr error
	}{
		{"matching status returns listing", activeID, "Active", nil},
		{"mismatched status returns ErrNoRows", activeID, "Inactive", sql.ErrNoRows},
		{"unknown UUID returns ErrNoRows", uuid.New(), "Active", sql.ErrNoRows},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetByID(tt.id, tt.status)
			if err != tt.wantErr {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil {
				if got.ID != tt.id {
					t.Errorf("ID = %v, want %v", got.ID, tt.id)
				}
				if got.Status != tt.status {
					t.Errorf("Status = %q, want %q", got.Status, tt.status)
				}
			}
		})
	}
}

// ---- Create ----

func TestCreate(t *testing.T) {
	repo := repository.NewListingRepository(testDB)

	tests := []struct {
		name  string
		input *models.Listing
		check func(t *testing.T, l *models.Listing)
	}{
		{
			name: "RETURNING populates timestamps and ID",
			input: &models.Listing{
				ID:       uuid.New(),
				Title:    "Test Chair",
				Category: "Furniture",
				Status:   "Inactive",
			},
			check: func(t *testing.T, l *models.Listing) {
				if l.Status != "Inactive" {
					t.Errorf("Status = %q, want Inactive", l.Status)
				}
				if l.CreatedAt.IsZero() {
					t.Error("CreatedAt should be set by DB")
				}
				if l.DeletedAt != nil {
					t.Errorf("DeletedAt should be nil for non-Deleted status, got %v", l.DeletedAt)
				}
			},
		},
		{
			name: "price round-trips correctly",
			input: &models.Listing{
				ID:       uuid.New(),
				Title:    "Test Laptop",
				Category: "Electronics",
				Price:    ptr(499.99),
				Status:   "Active",
			},
			check: func(t *testing.T, l *models.Listing) {
				if l.Price == nil || *l.Price != 499.99 {
					t.Errorf("Price = %v, want 499.99", l.Price)
				}
			},
		},
		{
			name: "insert trigger sets deleted_at when status is Deleted",
			input: &models.Listing{
				ID:       uuid.New(),
				Title:    "Deleted Thing",
				Category: "Electronics",
				Status:   "Deleted",
			},
			check: func(t *testing.T, l *models.Listing) {
				if l.DeletedAt == nil {
					t.Error("DeletedAt should be set by insert trigger")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Cleanup(func() {
				testDB.Exec(`DELETE FROM listings WHERE id = $1`, tt.input.ID) //nolint:errcheck
			})

			if err := repo.Create(tt.input); err != nil {
				t.Fatalf("Create error = %v", err)
			}
			tt.check(t, tt.input)
		})
	}
}

// ---- Update ----

func TestUpdate(t *testing.T) {
	repo := repository.NewListingRepository(testDB)

	t.Run("updated fields and ID are returned correctly", func(t *testing.T) {
		original := &models.Listing{
			ID:       uuid.New(),
			Title:    "Before Update",
			Category: "Electronics",
			Status:   "Inactive",
		}
		seedListing(t, original)

		updated := &models.Listing{
			Title:       "After Update",
			Description: "New description",
			Price:       ptr(250.00),
			Category:    "Furniture",
			Status:      "Active",
		}
		if err := repo.Update(original.ID, updated); err != nil {
			t.Fatalf("Update error = %v", err)
		}

		if updated.ID != original.ID {
			t.Errorf("ID = %v, want %v", updated.ID, original.ID)
		}
		if updated.Title != "After Update" {
			t.Errorf("Title = %q, want %q", updated.Title, "After Update")
		}
		if updated.Category != "Furniture" {
			t.Errorf("Category = %q, want Furniture", updated.Category)
		}
		if updated.Status != "Active" {
			t.Errorf("Status = %q, want Active", updated.Status)
		}
		if updated.Price == nil || *updated.Price != 250.00 {
			t.Errorf("Price = %v, want 250.00", updated.Price)
		}
		if updated.UpdatedAt.IsZero() {
			t.Error("UpdatedAt should be set by DB")
		}
	})

	t.Run("update trigger sets deleted_at when status changes to Deleted", func(t *testing.T) {
		l := &models.Listing{
			ID:       uuid.New(),
			Title:    "About to be deleted",
			Category: "Electronics",
			Status:   "Active",
		}
		seedListing(t, l)

		l.Status = "Deleted"
		if err := repo.Update(l.ID, l); err != nil {
			t.Fatalf("Update error = %v", err)
		}
		if l.DeletedAt == nil {
			t.Error("DeletedAt should be set by update trigger when status becomes Deleted")
		}
	})

	t.Run("non-existent ID returns ErrNoRows", func(t *testing.T) {
		l := &models.Listing{Title: "Ghost", Category: "Electronics", Status: "Inactive"}
		if err := repo.Update(uuid.New(), l); err != sql.ErrNoRows {
			t.Errorf("error = %v, want ErrNoRows", err)
		}
	})
}

// ---- Delete ----

func TestDelete(t *testing.T) {
	repo := repository.NewListingRepository(testDB)

	t.Run("sets status to Deleted and trigger sets deleted_at", func(t *testing.T) {
		l := &models.Listing{
			ID:       uuid.New(),
			Title:    "Doomed Listing",
			Category: "Electronics",
			Status:   "Active",
		}
		seedListing(t, l)

		result, err := repo.Delete(l.ID)
		if err != nil {
			t.Fatalf("Delete error = %v", err)
		}
		if result.Status != "Deleted" {
			t.Errorf("Status = %q, want Deleted", result.Status)
		}
		if result.DeletedAt == nil {
			t.Error("DeletedAt should be set after soft delete")
		}
		if result.ID != l.ID {
			t.Errorf("ID = %v, want %v", result.ID, l.ID)
		}
	})

	t.Run("non-existent ID returns ErrNoRows", func(t *testing.T) {
		_, err := repo.Delete(uuid.New())
		if err != sql.ErrNoRows {
			t.Errorf("error = %v, want ErrNoRows", err)
		}
	})
}

// ---- List ----

func TestList(t *testing.T) {
	repo := repository.NewListingRepository(testDB)

	// seed_listings.sql: 100 rows; List returns only Active (Inactive/Deleted excluded).
	// Counts below match the generated seed (see seed_listings.sql).

	tests := []struct {
		name       string
		category   string
		searchLike string
		limit      int
		offset     int
		wantLen    int
		wantTotal  int
	}{
		{
			name:     "no filters returns all active listings",
			category: "", searchLike: "%%",
			limit: 500, offset: 0,
			wantLen: 70, wantTotal: 70,
		},
		{
			name:     "category filter narrows results",
			category: "Electronics", searchLike: "%%",
			limit: 500, offset: 0,
			wantLen: 4, wantTotal: 4,
		},
		{
			name:     "search filter matches title case-insensitively",
			category: "", searchLike: "%bike%",
			limit: 500, offset: 0,
			wantLen: 4, wantTotal: 4,
		},
		{
			name:     "limit restricts rows returned but total reflects full count",
			category: "", searchLike: "%%",
			limit: 2, offset: 0,
			wantLen: 2, wantTotal: 70,
		},
		{
			name:     "offset beyond row count returns empty slice with correct total",
			category: "", searchLike: "%%",
			limit: 500, offset: 500,
			wantLen: 0, wantTotal: 70,
		},
		{
			name:     "inactive and deleted listings are excluded",
			category: "", searchLike: "%camera%", // "Vintage Camera" is Inactive
			limit: 100, offset: 0,
			wantLen: 0, wantTotal: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listings, total, err := repo.List(tt.category, tt.searchLike, tt.limit, tt.offset)
			if err != nil {
				t.Fatalf("List error = %v", err)
			}
			if len(listings) != tt.wantLen {
				t.Errorf("len(listings) = %d, want %d", len(listings), tt.wantLen)
			}
			if total != tt.wantTotal {
				t.Errorf("total = %d, want %d", total, tt.wantTotal)
			}
			for _, l := range listings {
				if l.Status != "Active" {
					t.Errorf("List returned non-Active listing: status=%q id=%v", l.Status, l.ID)
				}
			}
		})
	}
}
