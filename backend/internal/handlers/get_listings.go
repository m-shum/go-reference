package handlers

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/m_shum/classifieds-backend/internal/service"
)

// GetListings returns paginated active listings.
// Query params category, search, page, and limit are optional (defaults: page=1, limit=100; empty category/search = no filter).
// Non-positive page/limit after parsing are normalized in the service layer.
func GetListings(svc service.ListingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
		category := c.Query("category")
		rawSearch := c.Query("search")

		result, err := svc.List(category, rawSearch, page, limit)
		if err != nil {
			log.Printf("Error fetching listings: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching listings"})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}
