package handler

import (
	"net/http"

	"github.com/cafaray/historical-places-mcp-client/internal/models"
	"github.com/cafaray/historical-places-mcp-client/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// HealthHandler handles health check endpoints
type HealthHandler struct {
	placesService *service.PlacesService
	logger        *logrus.Logger
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(placesService *service.PlacesService, logger *logrus.Logger) *HealthHandler {
	return &HealthHandler{
		placesService: placesService,
		logger:        logger,
	}
}

// HealthCheck handles the health check endpoint
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	h.logger.Info("Health check requested")
	
	// Check upstream service health
	if err := h.placesService.HealthCheck(c.Request.Context()); err != nil {
		h.logger.WithError(err).Error("Upstream service health check failed")
		response := models.NewMCPResponse[string](nil, err)
		c.JSON(http.StatusServiceUnavailable, response)
		return
	}
	
	data := "MCP Client is healthy"
	response := models.NewMCPResponse(&data, nil)
	c.JSON(http.StatusOK, response)
}

// ReadinessCheck handles the readiness check endpoint
func (h *HealthHandler) ReadinessCheck(c *gin.Context) {
	h.logger.Info("Readiness check requested")
	
	data := "MCP Client is ready"
	response := models.NewMCPResponse(&data, nil)
	c.JSON(http.StatusOK, response)
}