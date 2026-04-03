package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/m_shum/classifieds-backend/internal/models"
	"github.com/m_shum/classifieds-backend/internal/service"
	"github.com/m_shum/classifieds-backend/internal/utils"
)

type CreateListingRequest struct {
	Title       string   `json:"title" binding:"required,max=255"`
	Description string   `json:"description"`
	Price       *float64 `json:"price" binding:"omitempty,gte=0"`
	Category    string   `json:"category" binding:"required,max=50"`
	Published   bool     `json:"published"`
}

func CreateListing(svc service.ListingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateListingRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ValidationErrorResponse{
				Errors: utils.BindingErrors(err),
			})
			return
		}

		var errs []models.FieldError
		errs = utils.CheckFieldEmpty(errs, "title", req.Title)
		errs = utils.CheckFieldEmpty(errs, "category", req.Category)

		if len(errs) > 0 {
			c.JSON(http.StatusBadRequest, models.ValidationErrorResponse{
				Errors: errs,
			})
			return
		}

		params := service.SaveListingParams{
			Title:       req.Title,
			Description: req.Description,
			Price:       req.Price,
			Category:    req.Category,
			Published:   req.Published,
		}

		listing, err := svc.Create(params)
		if err != nil {
			log.Printf("Error creating listing: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating listing"})
			return
		}

		c.JSON(http.StatusCreated, listing)
	}
}
