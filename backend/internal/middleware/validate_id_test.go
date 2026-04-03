package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestValidateID(t *testing.T) {
	// Set Gin to test mode to prevent logging in tests
	gin.SetMode(gin.TestMode)

	// Set up test router
	setupRouter := func() *gin.Engine {
		r := gin.New()

		// Define dummy route that uses the ID validation middleware
		r.GET("/test/:id", ValidateID(), func(c *gin.Context) {
			// Verify that ID is set in the context
			id, exists := c.Get("routeID")
			if exists {
				c.JSON(http.StatusOK, gin.H{"id": id.(uuid.UUID).String()})
			}
		})
		return r
	}

	t.Run("Successfully validates route param ID as valid UUID", func(t *testing.T) {
		r := setupRouter()
		validID := uuid.New().String()

		req, _ := http.NewRequest("GET", "/test/"+validID, nil)
		recorder := httptest.NewRecorder()
		r.ServeHTTP(recorder, req)

		if recorder.Code != http.StatusOK {
			t.Errorf("Expected status OK, got %d", recorder.Code)
		}
		if !strings.Contains(recorder.Body.String(), validID) {
			t.Errorf("Expected body to contain %s, got %s", validID, recorder.Body.String())
		}
	})

	t.Run("Returns 400 error if ID is invalid", func(t *testing.T) {
		r := setupRouter()

		req, _ := http.NewRequest("GET", "/test/not-a-uuid", nil)
		recorder := httptest.NewRecorder()
		r.ServeHTTP(recorder, req)

		// The middleware should call AbortWithStatusJSON(400)
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", recorder.Code)
		}
		if !strings.Contains(recorder.Body.String(), "Invalid ID format") {
			t.Errorf("expected error message not found in body: %s", recorder.Body.String())
		}
	})

	// Gin routes usually won't match if the param is missing
	t.Run("Returns 400 or 404 error if ID is missing", func(t *testing.T) {
		r := setupRouter()

		req, _ := http.NewRequest("GET", "/test/", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest && w.Code != http.StatusNotFound {
			t.Errorf("expected status 400 or 404, got %d", w.Code)
		}
	})
}
