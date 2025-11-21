package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/cafaray/historical-places-mcp-client/internal/models"
	"github.com/sirupsen/logrus"
)

// HTTPClient represents the HTTP client for the historical places service
type HTTPClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *logrus.Logger
}

// NewHTTPClient creates a new HTTP client
func NewHTTPClient(baseURL string, logger *logrus.Logger) *HTTPClient {
	return &HTTPClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		logger: logger,
	}
}

// SearchHistoricalPlaces searches for historical places
func (c *HTTPClient) SearchHistoricalPlaces(ctx context.Context, req *models.SearchRequest) (*models.MCPResponse[[]models.Place], error) {
	c.logger.WithFields(logrus.Fields{
		"latitude":   req.Latitude,
		"longitude":  req.Longitude,
		"radius":     req.Radius,
		"maxResults": req.MaxResults,
	}).Info("Searching historical places")

	// Prepare request body
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/historical-places/search", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	// Execute request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var mcpResp models.MCPResponse[[]models.Place]
	if err := json.Unmarshal(body, &mcpResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	c.logger.WithField("placesCount", len(*mcpResp.Data)).Info("Successfully retrieved historical places")
	return &mcpResp, nil
}

// HealthCheck checks the health of the historical places service
func (c *HTTPClient) HealthCheck(ctx context.Context) error {
	c.logger.Info("Performing health check")

	httpReq, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/api/historical-places/health", nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("health check request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("health check failed with status %d: %s", resp.StatusCode, string(body))
	}

	c.logger.Info("Health check passed")
	return nil
}