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

func TestCreateListing_TableDriven(t *testing.T) {
	gin.SetMode(gin.TestMode)

	now := time.Now().UTC().Truncate(time.Second)

	createMustNotRun := func(t *testing.T) func(*models.Listing) error {
		return func(*models.Listing) error {
			t.Fatal("Create should not be called")
			return nil
		}
	}

	tests := []struct {
		name           string
		inputBody      any
		mockFn         func(t *testing.T) func(*models.Listing) error
		expectedStatus int
		outputCheck    func(t *testing.T, response models.Listing)
	}{
		{
			name: "Failure - Database Connection Error",
			inputBody: CreateListingRequest{
				Title:     "Valid Title",
				Category:  "Electronics",
				Published: true,
			},
			mockFn: func(t *testing.T) func(*models.Listing) error {
				return func(l *models.Listing) error {
					if l.Title != "Valid Title" || l.Category != "Electronics" || l.Status != "Active" {
						t.Errorf("unexpected listing passed to repo: %+v", l)
					}
					if l.ID == uuid.Nil {
						t.Error("expected service to set listing ID before Create")
					}
					return sql.ErrConnDone
				}
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name: "Success - Create and Return Full Listing (Published)",
			inputBody: CreateListingRequest{
				Title:       "Mechanical Keyboard",
				Description: "Brown switches, RGB",
				Price:       func(f float64) *float64 { return &f }(89.99),
				Category:    "Electronics",
				Published:   true,
			},
			mockFn: func(t *testing.T) func(*models.Listing) error {
				return func(l *models.Listing) error {
					if l.Title != "Mechanical Keyboard" || l.Description != "Brown switches, RGB" {
						t.Errorf("unexpected listing: %+v", l)
					}
					if l.Price == nil || *l.Price != 89.99 {
						t.Errorf("unexpected price: %v", l.Price)
					}
					if l.Status != "Active" {
						t.Errorf("expected status Active, got %s", l.Status)
					}
					l.CreatedAt = now
					l.UpdatedAt = now
					return nil
				}
			},
			expectedStatus: http.StatusCreated,
			outputCheck: func(t *testing.T, response models.Listing) {
				if response.ID == uuid.Nil {
					t.Error("Expected a generated UUID, got nil")
				}
				if response.Title != "Mechanical Keyboard" {
					t.Errorf("Expected title Mechanical Keyboard, got %s", response.Title)
				}
				if response.Status != "Active" {
					t.Errorf("Expected status Active, got %s", response.Status)
				}
				if response.CreatedAt.IsZero() {
					t.Error("Expected CreatedAt timestamp to be populated")
				}
			},
		},
		{
			name: "Success - Create and Return Full Listing (Draft / Unpublished)",
			inputBody: CreateListingRequest{
				Title:       "Draft Keyboard",
				Description: "Not ready yet",
				Category:    "Electronics",
				Published:   false,
			},
			mockFn: func(t *testing.T) func(*models.Listing) error {
				return func(l *models.Listing) error {
					if l.Status != "Inactive" {
						t.Errorf("expected status Inactive, got %s", l.Status)
					}
					l.CreatedAt = now
					l.UpdatedAt = now
					return nil
				}
			},
			expectedStatus: http.StatusCreated,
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
			},
			mockFn: func(t *testing.T) func(*models.Listing) error {
				return createMustNotRun(t)
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Success - Create and Ensure DeletedAt is NULL",
			inputBody: CreateListingRequest{
				Title:     "Brand New Item",
				Category:  "General",
				Published: true,
			},
			mockFn: func(t *testing.T) func(*models.Listing) error {
				return func(l *models.Listing) error {
					if l.Title != "Brand New Item" || l.Category != "General" {
						t.Errorf("unexpected listing: %+v", l)
					}
					l.CreatedAt = now
					l.UpdatedAt = now
					l.DeletedAt = nil
					return nil
				}
			},
			expectedStatus: http.StatusCreated,
			outputCheck: func(t *testing.T, response models.Listing) {
				if response.DeletedAt != nil {
					t.Errorf("Expected DeletedAt to be nil for a new listing, but got %v", response.DeletedAt)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &repository.MockListingRepository{
				CreateFunc: tt.mockFn(t),
			}
			svc := service.NewListingService(mockRepo)

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			var bodyReader io.Reader
			if tt.inputBody != nil {
				jsonBytes, _ := json.Marshal(tt.inputBody)
				bodyReader = bytes.NewBuffer(jsonBytes)
			}

			c.Request, _ = http.NewRequest("POST", "/api/listings", bodyReader)
			c.Request.Header.Set("Content-Type", "application/json")

			CreateListing(svc)(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("%s: expected status %d, got %d. Body: %s", tt.name, tt.expectedStatus, w.Code, w.Body.String())
			}

			if w.Code == http.StatusCreated && tt.outputCheck != nil {
				utils.AssertGinJSONResponse(t, tt.name, w, tt.outputCheck)
			}
		})
	}
}
