package service

import (
	"context"
	"fmt"

	"github.com/cafaray/historical-places-mcp-client/internal/client"
	"github.com/cafaray/historical-places-mcp-client/internal/models"
	"github.com/sirupsen/logrus"
)

// PlacesService handles business logic for historical places
type PlacesService struct {
	httpClient *client.HTTPClient
	logger     *logrus.Logger
}

// NewPlacesService creates a new places service
func NewPlacesService(httpClient *client.HTTPClient, logger *logrus.Logger) *PlacesService {
	return &PlacesService{
		httpClient: httpClient,
		logger:     logger,
	}
}

// SearchPlaces searches for historical places with validation
func (s *PlacesService) SearchPlaces(ctx context.Context, req *models.SearchRequest) (*models.MCPResponse[[]models.Place], error) {
	// Validate request
	if err := s.validateSearchRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Set defaults
	s.setDefaults(req)

	// Call HTTP client
	response, err := s.httpClient.SearchHistoricalPlaces(ctx, req)
	if err != nil {
		s.logger.WithError(err).Error("Failed to search historical places")
		return nil, err
	}

	// Process results
	if response.Data != nil {
		s.processResults(*response.Data)
	}

	return response, nil
}

// HealthCheck performs a health check
func (s *PlacesService) HealthCheck(ctx context.Context) error {
	return s.httpClient.HealthCheck(ctx)
}

// validateSearchRequest validates the search request
func (s *PlacesService) validateSearchRequest(req *models.SearchRequest) error {
	if req.Latitude < -90 || req.Latitude > 90 {
		return fmt.Errorf("latitude must be between -90 and 90")
	}
	if req.Longitude < -180 || req.Longitude > 180 {
		return fmt.Errorf("longitude must be between -180 and 180")
	}
	if req.Radius < 500 || req.Radius > 3000 {
		return fmt.Errorf("radius must be between 500 and 3000 meters")
	}
	if req.MaxResults < 1 || req.MaxResults > 50 {
		return fmt.Errorf("maxResults must be between 1 and 50")
	}
	return nil
}

// setDefaults sets default values for the request
func (s *PlacesService) setDefaults(req *models.SearchRequest) {
	if req.Keyword == "" {
		req.Keyword = "historical"
	}
	if len(req.Categories) == 0 {
		req.Categories = []string{"historical", "tourist"}
	}
	if req.MaxResults == 0 {
		req.MaxResults = 10
	}
}

// processResults processes the search results
func (s *PlacesService) processResults(places []models.Place) {
	s.logger.WithField("count", len(places)).Info("Processing search results")
	
	// Log summary statistics
	sources := make(map[string]int)
	for _, place := range places {
		if place.Source != "" {
			sources[place.Source]++
		}
	}
	
	s.logger.WithField("sources", sources).Info("Results by source")
}