package handlers

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/m_shum/classifieds-backend/internal/service"
)

func GetListingByID(svc service.ListingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.MustGet("routeID").(uuid.UUID)
		status := c.Query("status")

		listing, err := svc.GetByID(id, &status)

		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "Listing not found"})
				return
			}
			log.Printf("Error fetching listing by ID from database: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching listing"})
			return
		}

		c.JSON(http.StatusOK, listing)
	}
}
