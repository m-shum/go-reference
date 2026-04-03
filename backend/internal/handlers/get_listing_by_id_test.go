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

type getListingByIDTestCase struct {
	name           string
	routeQuery     string // raw query string without "?", e.g. "status=Inactive" or empty
	mockFn         func(t *testing.T, testID uuid.UUID) func(id uuid.UUID, status string) (*models.Listing, error)
	expectedStatus int
	outputCheck    func(t *testing.T, resp models.Listing) // 200 OK only: after Content-Type + JSON unmarshal (see runner)
}

func TestGetListingByID_TableDriven(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testID := uuid.MustParse("e9e9fcae-2742-4af9-84a5-7c992be38588")
	now := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	price := 99.99
	wantListing := &models.Listing{
		ID:          testID,
		Title:       "Test Item Title",
		Description: "Test Item Description",
		Price:       &price,
		Category:    "Electronics",
		Status:      "Active",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	tests := []getListingByIDTestCase{
		{
			name:       "Success - Returns Active listing by default",
			routeQuery: "",
			mockFn: func(t *testing.T, testID uuid.UUID) func(uuid.UUID, string) (*models.Listing, error) {
				return func(id uuid.UUID, status string) (*models.Listing, error) {
					if id != testID {
						t.Errorf("repo GetByID id = %v, want %v", id, testID)
					}
					if status != "Active" {
						t.Errorf("repo GetByID status = %q, want Active", status)
					}
					return wantListing, nil
				}
			},
			expectedStatus: http.StatusOK,
			outputCheck: func(t *testing.T, response models.Listing) {
				if response.ID != testID {
					t.Errorf("Expected ID %s, got %s", testID, response.ID)
				}
				if response.Title != "Test Item Title" {
					t.Errorf("Expected Title %s, got %s", "Test Item Title", response.Title)
				}
			},
		},
		{
			name:       "Success - Status query passes through to repo",
			routeQuery: "status=Inactive",
			mockFn: func(t *testing.T, testID uuid.UUID) func(uuid.UUID, string) (*models.Listing, error) {
				return func(id uuid.UUID, status string) (*models.Listing, error) {
					if id != testID {
						t.Errorf("repo GetByID id = %v, want %v", id, testID)
					}
					if status != "Inactive" {
						t.Errorf("repo GetByID status = %q, want Inactive", status)
					}
					inactive := *wantListing
					inactive.Status = "Inactive"
					return &inactive, nil
				}
			},
			expectedStatus: http.StatusOK,
			outputCheck: func(t *testing.T, response models.Listing) {
				if response.ID != testID {
					t.Errorf("Expected ID %s, got %s", testID, response.ID)
				}
				if response.Title != "Test Item Title" {
					t.Errorf("Expected Title %s, got %s", "Test Item Title", response.Title)
				}
				if response.Status != "Inactive" {
					t.Errorf("Expected Status %s, got %s", "Inactive", response.Status)
				}
			},
		},
		{
			name:       "Failure - Not found",
			routeQuery: "",
			mockFn: func(t *testing.T, testID uuid.UUID) func(uuid.UUID, string) (*models.Listing, error) {
				return func(uuid.UUID, string) (*models.Listing, error) {
					return nil, sql.ErrNoRows
				}
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:       "Failure - Database error",
			routeQuery: "",
			mockFn: func(t *testing.T, testID uuid.UUID) func(uuid.UUID, string) (*models.Listing, error) {
				return func(uuid.UUID, string) (*models.Listing, error) {
					return nil, sql.ErrConnDone
				}
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &repository.MockListingRepository{
				GetByIDFunc: tt.mockFn(t, testID),
			}
			svc := service.NewListingService(mockRepo)

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Set("routeID", testID)

			path := "/api/listings/" + testID.String()
			if tt.routeQuery != "" {
				path += "?" + tt.routeQuery
			}
			c.Request = httptest.NewRequest(http.MethodGet, path, nil)

			GetListingByID(svc)(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("%s: expected status %d, got %d", tt.name, tt.expectedStatus, w.Code)
			}

			if w.Code == http.StatusOK && tt.outputCheck != nil {
				utils.AssertGinJSONResponse(t, tt.name, w, tt.outputCheck)
			}
		})
	}
}
