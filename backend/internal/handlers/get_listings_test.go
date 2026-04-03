package handlers

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/m_shum/classifieds-backend/internal/models"
	"github.com/m_shum/classifieds-backend/internal/repository"
	"github.com/m_shum/classifieds-backend/internal/service"
	"github.com/m_shum/classifieds-backend/internal/utils"
)

func TestGetListings_TableDriven(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testID := uuid.New()
	now := time.Now()
	price := 99.99
	baseListing := models.Listing{
		ID:          testID,
		Title:       "Test Item Title",
		Description: "Test Item Description",
		Price:       &price,
		Category:    "Electronics",
		Status:      "Active",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	tests := []struct {
		name           string
		queryString    string
		mockFn         func(t *testing.T) func(category, searchLike string, limit, offset int) ([]models.Listing, int, error)
		expectedStatus int
		outputCheck    func(t *testing.T, response models.PaginatedListings)
	}{
		{
			name:        "Failure - Database Error",
			queryString: "",
			mockFn: func(t *testing.T) func(string, string, int, int) ([]models.Listing, int, error) {
				return func(category, searchLike string, limit, offset int) ([]models.Listing, int, error) {
					if category != "" || searchLike != "%%" || limit != 100 || offset != 0 {
						t.Errorf("List(%q, %q, %d, %d) — unexpected args", category, searchLike, limit, offset)
					}
					return nil, 0, sql.ErrConnDone
				}
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:        "Success - Returns only Active listings",
			queryString: "",
			mockFn: func(t *testing.T) func(string, string, int, int) ([]models.Listing, int, error) {
				return func(category, searchLike string, limit, offset int) ([]models.Listing, int, error) {
					if category != "" || searchLike != "%%" || limit != 100 || offset != 0 {
						t.Errorf("List(%q, %q, %d, %d) — unexpected args", category, searchLike, limit, offset)
					}
					return []models.Listing{baseListing}, 1, nil
				}
			},
			expectedStatus: http.StatusOK,
			outputCheck: func(t *testing.T, response models.PaginatedListings) {
				if response.Total != 1 {
					t.Fatalf("Expected 1 item, got %d", response.Total)
				}
				for _, item := range response.Data {
					if item.Status != "Active" {
						t.Errorf("Logic Error: Expected status 'Active', but got '%s'", item.Status)
					}
				}
			},
		},
		{
			name:        "Success - Returns empty array when no listings found",
			queryString: "?search=NonExistentItem",
			mockFn: func(t *testing.T) func(string, string, int, int) ([]models.Listing, int, error) {
				return func(category, searchLike string, limit, offset int) ([]models.Listing, int, error) {
					if category != "" || searchLike != "%NonExistentItem%" || limit != 100 || offset != 0 {
						t.Errorf("List(%q, %q, %d, %d) — unexpected args", category, searchLike, limit, offset)
					}
					return []models.Listing{}, 0, nil
				}
			},
			expectedStatus: http.StatusOK,
			outputCheck: func(t *testing.T, response models.PaginatedListings) {
				if response.Total != 0 {
					t.Errorf("Expected Total 0, got %d", response.Total)
				}
				if response.Data == nil {
					t.Fatalf("Data is nil, expected empty slice")
				}
				if len(response.Data) != 0 {
					t.Errorf("Expected 0 items in Data, got %d", len(response.Data))
				}
				if response.TotalPages != 0 {
					t.Errorf("Expected 0 TotalPages, got %d", response.TotalPages)
				}
				if response.NextPage != nil {
					t.Errorf("Expected NextPage nil, got %v", response.NextPage)
				}
			},
		},
		{
			name:        "Success - Returns pagination data",
			queryString: "?page=1&limit=50",
			mockFn: func(t *testing.T) func(string, string, int, int) ([]models.Listing, int, error) {
				return func(category, searchLike string, limit, offset int) ([]models.Listing, int, error) {
					if category != "" || searchLike != "%%" || limit != 50 || offset != 0 {
						t.Errorf("List(%q, %q, %d, %d) — unexpected args", category, searchLike, limit, offset)
					}
					return []models.Listing{baseListing}, 105, nil
				}
			},
			expectedStatus: http.StatusOK,
			outputCheck: func(t *testing.T, response models.PaginatedListings) {
				if response.Total != 105 {
					t.Errorf("Expected 105 total listings, got %d", response.Total)
				}
				if response.TotalPages != 3 {
					t.Errorf("Expected 3 pages, got %d", response.TotalPages)
				}
				if response.NextPage == nil || *response.NextPage != 2 {
					t.Errorf("Expected NextPage 2, got %v", response.NextPage)
				}
				if response.PrevPage != nil {
					t.Errorf("Expected PrevPage nil on page 1, got %v", response.PrevPage)
				}
			},
		},
		{
			name:        "Success - Paginates by default",
			queryString: "",
			mockFn: func(t *testing.T) func(string, string, int, int) ([]models.Listing, int, error) {
				return func(category, searchLike string, limit, offset int) ([]models.Listing, int, error) {
					if category != "" || searchLike != "%%" || limit != 100 || offset != 0 {
						t.Errorf("List(%q, %q, %d, %d) — unexpected args", category, searchLike, limit, offset)
					}
					return []models.Listing{baseListing}, 1, nil
				}
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:        "Success - Filters by category",
			queryString: "?category=Bikes",
			mockFn: func(t *testing.T) func(string, string, int, int) ([]models.Listing, int, error) {
				return func(category, searchLike string, limit, offset int) ([]models.Listing, int, error) {
					if category != "Bikes" || searchLike != "%%" || limit != 100 || offset != 0 {
						t.Errorf("List(%q, %q, %d, %d) — unexpected args", category, searchLike, limit, offset)
					}
					bike := baseListing
					bike.Category = "Bikes"
					return []models.Listing{bike}, 1, nil
				}
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:        "Success - Searches by title",
			queryString: "?search=Test",
			mockFn: func(t *testing.T) func(string, string, int, int) ([]models.Listing, int, error) {
				return func(category, searchLike string, limit, offset int) ([]models.Listing, int, error) {
					if category != "" || searchLike != "%Test%" || limit != 100 || offset != 0 {
						t.Errorf("List(%q, %q, %d, %d) — unexpected args", category, searchLike, limit, offset)
					}
					return []models.Listing{baseListing}, 1, nil
				}
			},
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &repository.MockListingRepository{
				ListFunc: tt.mockFn(t),
			}
			svc := service.NewListingService(mockRepo)

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request, _ = http.NewRequest("GET", "/api/listings"+tt.queryString, nil)

			GetListings(svc)(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("%s: expected status %d, got %d", tt.name, tt.expectedStatus, w.Code)
			}

			if w.Code == http.StatusOK && tt.outputCheck != nil {
				utils.AssertGinJSONResponse(t, tt.name, w, tt.outputCheck)
			}
		})
	}
}
