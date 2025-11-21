package handler

import (
	"net/http"

	"github.com/cafaray/historical-places-mcp-client/internal/models"
	"github.com/cafaray/historical-places-mcp-client/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// PlacesHandler handles places-related HTTP endpoints
type PlacesHandler struct {
	placesService *service.PlacesService
	logger        *logrus.Logger
}

// NewPlacesHandler creates a new places handler
func NewPlacesHandler(placesService *service.PlacesService, logger *logrus.Logger) *PlacesHandler {
	return &PlacesHandler{
		placesService: placesService,
		logger:        logger,
	}
}

// SearchPlaces handles the search places endpoint
func (h *PlacesHandler) SearchPlaces(c *gin.Context) {
	var req models.SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Error("Failed to bind search request")
		response := models.NewMCPResponse[[]models.Place](nil, err)
		c.JSON(http.StatusBadRequest, response)
		return
	}
	
	h.logger.WithFields(logrus.Fields{
		"latitude":   req.Latitude,
		"longitude":  req.Longitude,
		"radius":     req.Radius,
		"maxResults": req.MaxResults,
	}).Info("Search places request received")
	
	result, err := h.placesService.SearchPlaces(c.Request.Context(), &req)
	if err != nil {
		h.logger.WithError(err).Error("Failed to search places")
		response := models.NewMCPResponse[[]models.Place](nil, err)
		c.JSON(http.StatusInternalServerError, response)
		return
	}
	
	c.JSON(http.StatusOK, result)
}

// SearchPlacesSimple handles the simple search places endpoint with query parameters
func (h *PlacesHandler) SearchPlacesSimple(c *gin.Context) {
	var req models.SearchRequest
	
	// Parse query parameters
	if err := c.ShouldBindQuery(&req); err != nil {
		h.logger.WithError(err).Error("Failed to bind query parameters")
		response := models.NewMCPResponse[[]models.Place](nil, err)
		c.JSON(http.StatusBadRequest, response)
		return
	}
	
	// Set defaults
	if req.MaxResults == 0 {
		req.MaxResults = 10
	}
	if req.Radius == 0 {
		req.Radius = 1000
	}
	
	h.logger.WithFields(logrus.Fields{
		"latitude":   req.Latitude,
		"longitude":  req.Longitude,
		"radius":     req.Radius,
		"maxResults": req.MaxResults,
	}).Info("Simple search places request received")
	
	result, err := h.placesService.SearchPlaces(c.Request.Context(), &req)
	if err != nil {
		h.logger.WithError(err).Error("Failed to search places")
		response := models.NewMCPResponse[[]models.Place](nil, err)
		c.JSON(http.StatusInternalServerError, response)
		return
	}
	
	c.JSON(http.StatusOK, result)
}