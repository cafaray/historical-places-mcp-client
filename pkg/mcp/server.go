package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/cafaray/historical-places-mcp-client/internal/models"
	"github.com/cafaray/historical-places-mcp-client/internal/service"
	"github.com/sirupsen/logrus"
)

// Server represents the MCP server
type Server struct {
	placesService *service.PlacesService
	logger        *logrus.Logger
	tools         []models.Tool
}

// NewServer creates a new MCP server
func NewServer(placesService *service.PlacesService, logger *logrus.Logger) *Server {
	server := &Server{
		placesService: placesService,
		logger:        logger,
	}
	
	server.initializeTools()
	return server
}

// Run starts the MCP server
func (s *Server) Run(ctx context.Context) error {
	s.logger.Info("Starting MCP server")
	
	// Read from stdin and write to stdout (MCP protocol)
	decoder := json.NewDecoder(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)
	
	for {
		select {
		case <-ctx.Done():
			s.logger.Info("MCP server shutting down")
			return ctx.Err()
		default:
			var request models.MCPRequest
			if err := decoder.Decode(&request); err != nil {
				if err == io.EOF {
					s.logger.Info("MCP server received EOF, shutting down")
					return nil
				}
				s.logger.WithError(err).Error("Failed to decode MCP request")
				continue
			}
			
			response := s.handleRequest(ctx, &request)
			if err := encoder.Encode(response); err != nil {
				s.logger.WithError(err).Error("Failed to encode MCP response")
			}
		}
	}
}

// handleRequest handles an MCP request
func (s *Server) handleRequest(ctx context.Context, req *models.MCPRequest) *models.MCPProtocolResponse {
	s.logger.WithFields(logrus.Fields{
		"method": req.Method,
		"id":     req.ID,
	}).Info("Handling MCP request")
	
	response := &models.MCPProtocolResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
	}
	
	switch req.Method {
	case "initialize":
		response.Result = s.handleInitialize()
	case "tools/list":
		response.Result = s.handleToolsList()
	case "tools/call":
		result, err := s.handleToolCall(ctx, req.Params)
		if err != nil {
			response.Error = &models.MCPError{
				Code:    -32603,
				Message: err.Error(),
			}
		} else {
			response.Result = result
		}
	default:
		response.Error = &models.MCPError{
			Code:    -32601,
			Message: fmt.Sprintf("Method not found: %s", req.Method),
		}
	}
	
	return response
}

// handleInitialize handles the initialize request
func (s *Server) handleInitialize() map[string]interface{} {
	return map[string]interface{}{
		"protocolVersion": "2024-11-05",
		"capabilities": map[string]interface{}{
			"tools": map[string]interface{}{},
		},
		"serverInfo": map[string]interface{}{
			"name":    "historical-places-mcp-client",
			"version": "1.0.0",
		},
	}
}

// handleToolsList handles the tools/list request
func (s *Server) handleToolsList() map[string]interface{} {
	return map[string]interface{}{
		"tools": s.tools,
	}
}

// handleToolCall handles the tools/call request
func (s *Server) handleToolCall(ctx context.Context, params interface{}) (*models.ToolResult, error) {
	paramsMap, ok := params.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid params format")
	}
	
	name, ok := paramsMap["name"].(string)
	if !ok {
		return nil, fmt.Errorf("missing or invalid tool name")
	}
	
	arguments, ok := paramsMap["arguments"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("missing or invalid arguments")
	}
	
	switch name {
	case "search_historical_places":
		return s.handleSearchHistoricalPlaces(ctx, arguments)
	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}

// handleSearchHistoricalPlaces handles the search_historical_places tool call
func (s *Server) handleSearchHistoricalPlaces(ctx context.Context, args map[string]interface{}) (*models.ToolResult, error) {
	// Parse arguments
	req := &models.SearchRequest{}
	
	if lat, ok := args["latitude"].(float64); ok {
		req.Latitude = lat
	} else {
		return nil, fmt.Errorf("missing or invalid latitude")
	}
	
	if lng, ok := args["longitude"].(float64); ok {
		req.Longitude = lng
	} else {
		return nil, fmt.Errorf("missing or invalid longitude")
	}
	
	if radius, ok := args["radius"].(float64); ok {
		req.Radius = int(radius)
	} else {
		req.Radius = 1000 // default
	}
	
	if maxResults, ok := args["maxResults"].(float64); ok {
		req.MaxResults = int(maxResults)
	} else {
		req.MaxResults = 10 // default
	}
	
	if keyword, ok := args["keyword"].(string); ok {
		req.Keyword = keyword
	}
	
	if categories, ok := args["categories"].([]interface{}); ok {
		req.Categories = make([]string, len(categories))
		for i, cat := range categories {
			if catStr, ok := cat.(string); ok {
				req.Categories[i] = catStr
			}
		}
	}
	
	// Call service
	response, err := s.placesService.SearchPlaces(ctx, req)
	if err != nil {
		return &models.ToolResult{
			Content: []models.Content{
				{
					Type: "text",
					Text: fmt.Sprintf("Error searching historical places: %s", err.Error()),
				},
			},
			IsError: true,
		}, nil
	}
	
	// Format response
	var resultText string
	if response.Success && response.Data != nil {
		places := *response.Data
		resultText = fmt.Sprintf("Found %d historical places:\n\n", len(places))
		
		for i, place := range places {
			if i >= 10 { // Limit output
				resultText += fmt.Sprintf("... and %d more places\n", len(places)-i)
				break
			}
			
			resultText += fmt.Sprintf("**%s**\n", place.Name)
			resultText += fmt.Sprintf("- Location: %.4f, %.4f\n", place.Latitude, place.Longitude)
			if place.Description != "" {
				resultText += fmt.Sprintf("- Description: %s\n", place.Description)
			}
			if place.Rating != nil {
				resultText += fmt.Sprintf("- Rating: %.1f\n", *place.Rating)
			}
			if place.Website != "" {
				resultText += fmt.Sprintf("- Website: %s\n", place.Website)
			}
			if place.Distance != nil {
				resultText += fmt.Sprintf("- Distance: %.0fm\n", *place.Distance)
			}
			resultText += fmt.Sprintf("- Source: %s\n\n", place.Source)
		}
	} else {
		resultText = fmt.Sprintf("Error: %s", response.Error)
	}
	
	return &models.ToolResult{
		Content: []models.Content{
			{
				Type: "text",
				Text: resultText,
			},
		},
	}, nil
}

// initializeTools initializes the available tools
func (s *Server) initializeTools() {
	s.tools = []models.Tool{
		{
			Name:        "search_historical_places",
			Description: "Search for historical places near a given location using multiple data sources (Google Maps, Mapbox, OpenStreetMap)",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"latitude": map[string]interface{}{
						"type":        "number",
						"description": "Latitude coordinate (-90 to 90)",
						"minimum":     -90,
						"maximum":     90,
					},
					"longitude": map[string]interface{}{
						"type":        "number",
						"description": "Longitude coordinate (-180 to 180)",
						"minimum":     -180,
						"maximum":     180,
					},
					"radius": map[string]interface{}{
						"type":        "integer",
						"description": "Search radius in meters (500-3000)",
						"minimum":     500,
						"maximum":     3000,
						"default":     1000,
					},
					"maxResults": map[string]interface{}{
						"type":        "integer",
						"description": "Maximum number of results to return (1-50)",
						"minimum":     1,
						"maximum":     50,
						"default":     10,
					},
					"keyword": map[string]interface{}{
						"type":        "string",
						"description": "Search keyword (e.g., 'historical', 'museum', 'monument')",
						"default":     "historical",
					},
					"categories": map[string]interface{}{
						"type": "array",
						"items": map[string]interface{}{
							"type": "string",
						},
						"description": "Categories to search for",
						"default":     []string{"historical", "tourist"},
					},
				},
				"required": []string{"latitude", "longitude"},
			},
		},
	}
}