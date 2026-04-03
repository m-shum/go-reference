package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/m_shum/classifieds-backend/internal/service"
)

func DeleteListing(svc service.ListingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.MustGet("routeID").(uuid.UUID)

		deleted, err := svc.Delete(id)
		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "Listing not found"})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deleting listing"})
			return
		}

		c.JSON(http.StatusOK, deleted)
	}
}
