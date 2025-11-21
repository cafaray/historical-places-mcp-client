package models

import "time"

// SearchRequest represents a request to search for historical places
type SearchRequest struct {
	Latitude   float64  `json:"latitude" validate:"required"`
	Longitude  float64  `json:"longitude" validate:"required"`
	Radius     int      `json:"radius" validate:"required,min=500,max=3000"`
	MaxResults int      `json:"maxResults" validate:"required,min=1,max=50"`
	Keyword    string   `json:"keyword,omitempty"`
	Categories []string `json:"categories,omitempty"`
}

// Place represents a historical place
type Place struct {
	ID                         string            `json:"id"`
	Name                       string            `json:"name"`
	Types                      []string          `json:"types"`
	Latitude                   float64           `json:"latitude"`
	Longitude                  float64           `json:"longitude"`
	Description                string            `json:"description,omitempty"`
	Address                    string            `json:"address,omitempty"`
	Vicinity                   string            `json:"vicinity,omitempty"`
	Rating                     *float64          `json:"rating,omitempty"`
	UserRatingsTotal          *int              `json:"userRatingsTotal,omitempty"`
	PriceLevel                *int              `json:"priceLevel,omitempty"`
	Website                    string            `json:"website,omitempty"`
	Distance                   *float64          `json:"distance,omitempty"`
	Source                     string            `json:"source,omitempty"`
	Tags                       map[string]string `json:"tags,omitempty"`
}

// MCPResponse represents the standard response format
type MCPResponse[T any] struct {
	Success   bool   `json:"success"`
	Data      *T     `json:"data,omitempty"`
	Error     string `json:"error,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

// NewMCPResponse creates a new MCP response
func NewMCPResponse[T any](data *T, err error) *MCPResponse[T] {
	response := &MCPResponse[T]{
		Timestamp: time.Now().UnixMilli(),
	}
	
	if err != nil {
		response.Success = false
		response.Error = err.Error()
	} else {
		response.Success = true
		response.Data = data
	}
	
	return response
}

// MCPRequest represents an MCP protocol request
type MCPRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// MCPResponse represents an MCP protocol response
type MCPProtocolResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *MCPError   `json:"error,omitempty"`
}

// MCPError represents an MCP protocol error
type MCPError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Tool represents an MCP tool definition
type Tool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema interface{} `json:"inputSchema"`
}

// ToolCall represents a tool call request
type ToolCall struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

// ToolResult represents a tool call result
type ToolResult struct {
	Content []Content `json:"content"`
	IsError bool      `json:"isError,omitempty"`
}

// Content represents content in a tool result
type Content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}