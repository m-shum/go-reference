package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func ValidateID() gin.HandlerFunc {
	return func(c *gin.Context) {
		paramID := c.Param("id")

		if paramID == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "ID is required"})
			return
		}
		id, err := uuid.Parse(paramID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
			return
		}

		c.Set("routeID", id)
		c.Next()
	}
}
