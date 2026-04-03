package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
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

func TestUpdateListing_TableDriven(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testID := uuid.New()
	now := time.Now().UTC().Truncate(time.Second)

	updateMustNotRun := func(t *testing.T) func(uuid.UUID, *models.Listing) error {
		return func(uuid.UUID, *models.Listing) error {
			t.Fatal("Update should not be called")
			return nil
		}
	}

	tests := []struct {
		name           string
		mockFn         func(t *testing.T) func(uuid.UUID, *models.Listing) error
		inputBody      any
		expectedStatus int
		outputCheck    func(t *testing.T, response models.Listing)
	}{
		{
			name: "Failure - Database Error",
			inputBody: UpdateListingRequest{
				Title:     "Valid",
				Category:  "Valid",
				Published: true,
			},
			mockFn: func(t *testing.T) func(uuid.UUID, *models.Listing) error {
				return func(id uuid.UUID, l *models.Listing) error {
					if id != testID {
						t.Errorf("repo Update id = %v, want %v", id, testID)
					}
					return sql.ErrConnDone
				}
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name: "Success - Full Update (Published)",
			inputBody: UpdateListingRequest{
				Title:       "Updated Title",
				Description: "New Description",
				Price:       func(f float64) *float64 { return &f }(150.50),
				Category:    "Electronics",
				Published:   true,
			},
			mockFn: func(t *testing.T) func(uuid.UUID, *models.Listing) error {
				return func(id uuid.UUID, l *models.Listing) error {
					if id != testID {
						t.Errorf("repo Update id = %v, want %v", id, testID)
					}
					if l.Title != "Updated Title" || l.Description != "New Description" {
						t.Errorf("unexpected listing: %+v", l)
					}
					if l.Price == nil || *l.Price != 150.50 {
						t.Errorf("unexpected price: %v", l.Price)
					}
					if l.Status != "Active" {
						t.Errorf("expected status Active, got %s", l.Status)
					}
					l.ID = testID
					l.CreatedAt = now
					l.UpdatedAt = now
					l.DeletedAt = nil
					return nil
				}
			},
			expectedStatus: http.StatusOK,
			outputCheck: func(t *testing.T, response models.Listing) {
				if response.Status != "Active" {
					t.Errorf("Expected status Active, got %s", response.Status)
				}
			},
		},
		{
			name: "Success - Full Update (Unpublished / Draft)",
			inputBody: UpdateListingRequest{
				Title:       "Draft Title",
				Description: "Not ready",
				Category:    "Electronics",
				Published:   false,
			},
			mockFn: func(t *testing.T) func(uuid.UUID, *models.Listing) error {
				return func(id uuid.UUID, l *models.Listing) error {
					if l.Status != "Inactive" {
						t.Errorf("expected status Inactive, got %s", l.Status)
					}
					l.ID = testID
					l.CreatedAt = now
					l.UpdatedAt = now
					l.DeletedAt = nil
					return nil
				}
			},
			expectedStatus: http.StatusOK,
			outputCheck: func(t *testing.T, response models.Listing) {
				if response.Status != "Inactive" {
					t.Errorf("Expected status Inactive, got %s", response.Status)
				}
			},
		},
		{
			name: "Failure - Validation Error (Missing Title)",
			inputBody: map[string]any{
				"category":  "Electronics",
				"published": true,
				"title":     " ",
			},
			mockFn:         func(t *testing.T) func(uuid.UUID, *models.Listing) error { return updateMustNotRun(t) },
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Failure - Validation Error (Missing Category)",
			inputBody: map[string]any{
				"category":  " ",
				"published": true,
				"title":     "Valid Title",
			},
			mockFn:         func(t *testing.T) func(uuid.UUID, *models.Listing) error { return updateMustNotRun(t) },
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Failure - Listing Not Found",
			inputBody: UpdateListingRequest{
				Title:     "Valid Title",
				Category:  "Electronics",
				Published: true,
			},
			mockFn: func(t *testing.T) func(uuid.UUID, *models.Listing) error {
				return func(id uuid.UUID, l *models.Listing) error {
					if l.Title != "Valid Title" || l.Category != "Electronics" {
						t.Errorf("unexpected listing: %+v", l)
					}
					return sql.ErrNoRows
				}
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "Success - Ensure DeletedAt remains NULL",
			inputBody: UpdateListingRequest{
				Title:     "Still Active Title",
				Category:  "Electronics",
				Published: true,
			},
			mockFn: func(t *testing.T) func(uuid.UUID, *models.Listing) error {
				return func(id uuid.UUID, l *models.Listing) error {
					if l.Title != "Still Active Title" {
						t.Errorf("unexpected title: %q", l.Title)
					}
					l.ID = testID
					l.CreatedAt = now
					l.UpdatedAt = now
					l.DeletedAt = nil
					return nil
				}
			},
			expectedStatus: http.StatusOK,
			outputCheck: func(t *testing.T, response models.Listing) {
				if response.DeletedAt != nil {
					t.Errorf("Expected DeletedAt to be nil (NULL), but got %v", response.DeletedAt)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &repository.MockListingRepository{
				UpdateFunc: tt.mockFn(t),
			}
			svc := service.NewListingService(mockRepo)

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Set("routeID", testID)
			url := "/api/listings/" + testID.String()

			var bodyReader io.Reader
			if tt.inputBody != nil {
				jsonBytes, _ := json.Marshal(tt.inputBody)
				bodyReader = bytes.NewBuffer(jsonBytes)
			}
			c.Request, _ = http.NewRequest("PUT", url, bodyReader)
			c.Request.Header.Set("Content-Type", "application/json")

			UpdateListing(svc)(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("%s: expected status %d, got %d", tt.name, tt.expectedStatus, w.Code)
			}

			if w.Code == http.StatusOK && tt.outputCheck != nil {
				utils.AssertGinJSONResponse(t, tt.name, w, tt.outputCheck)
			}
		})
	}
}
