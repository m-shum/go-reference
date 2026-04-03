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

func TestDeleteListing_TableDriven(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testID := uuid.New()
	now := time.Now().UTC().Truncate(time.Second)

	tests := []struct {
		name           string
		mockFn         func(t *testing.T) func(uuid.UUID) (*models.DeletedListing, error)
		expectedStatus int
		outputCheck    func(t *testing.T, response models.DeletedListing)
	}{
		{
			name: "Failure - Database Error",
			mockFn: func(t *testing.T) func(uuid.UUID) (*models.DeletedListing, error) {
				return func(id uuid.UUID) (*models.DeletedListing, error) {
					if id != testID {
						t.Errorf("repo Delete id = %v, want %v", id, testID)
					}
					return nil, sql.ErrConnDone
				}
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name: "Success - Confirms deleted listing",
			mockFn: func(t *testing.T) func(uuid.UUID) (*models.DeletedListing, error) {
				return func(id uuid.UUID) (*models.DeletedListing, error) {
					if id != testID {
						t.Errorf("repo Delete id = %v, want %v", id, testID)
					}
					return &models.DeletedListing{
						ID:        id,
						Status:    "Deleted",
						UpdatedAt: now,
						DeletedAt: &now,
					}, nil
				}
			},
			expectedStatus: http.StatusOK,
			outputCheck: func(t *testing.T, response models.DeletedListing) {
				if response.Message != "Listing deleted" {
					t.Errorf("Expected message %q, got %q", "Listing deleted", response.Message)
				}
				if response.Status != "Deleted" {
					t.Errorf("Expected status %s, got %s", "Deleted", response.Status)
				}
				if response.DeletedAt == nil {
					t.Errorf("Expected DeletedAt to be set, got nil")
					return
				}
				if !response.DeletedAt.Equal(now) {
					t.Errorf("Expected DeletedAt %v, got %v", now, response.DeletedAt)
				}
			},
		},
		{
			name: "Failure - no listing found",
			mockFn: func(t *testing.T) func(uuid.UUID) (*models.DeletedListing, error) {
				return func(uuid.UUID) (*models.DeletedListing, error) {
					return nil, sql.ErrNoRows
				}
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &repository.MockListingRepository{
				DeleteFunc: tt.mockFn(t),
			}
			svc := service.NewListingService(mockRepo)

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Set("routeID", testID)
			url := "/api/listings/" + testID.String()
			c.Request, _ = http.NewRequest("DELETE", url, nil)

			DeleteListing(svc)(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("%s: expected status %d, got %d", tt.name, tt.expectedStatus, w.Code)
			}

			if w.Code == http.StatusOK && tt.outputCheck != nil {
				utils.AssertGinJSONResponse(t, tt.name, w, tt.outputCheck)
			}
		})
	}
}
