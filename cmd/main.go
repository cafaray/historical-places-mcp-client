package main

import (
	"context"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cafaray/historical-places-mcp-client/internal/client"
	"github.com/cafaray/historical-places-mcp-client/internal/handler"
	"github.com/cafaray/historical-places-mcp-client/internal/service"
	"github.com/cafaray/historical-places-mcp-client/pkg/mcp"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var (
	mode = flag.String("mode", "mcp", "Run mode: 'mcp' for MCP server, 'http' for HTTP server")
	port = flag.String("port", "8081", "HTTP server port")
	baseURL = flag.String("base-url", "http://localhost:8080", "Base URL of the historical places service")
	logLevel = flag.String("log-level", "info", "Log level (debug, info, warn, error)")
)

func main() {
	flag.Parse()
	
	// Initialize logger
	logger := logrus.New()
	level, err := logrus.ParseLevel(*logLevel)
	if err != nil {
		logger.WithError(err).Fatal("Invalid log level")
	}
	logger.SetLevel(level)
	logger.SetFormatter(&logrus.JSONFormatter{})
	
	// Get base URL from environment if available
	if envURL := os.Getenv("HISTORICAL_PLACES_BASE_URL"); envURL != "" {
		*baseURL = envURL
	}
	
	logger.WithFields(logrus.Fields{
		"mode":    *mode,
		"baseURL": *baseURL,
		"port":    *port,
	}).Info("Starting historical places MCP client")
	
	// Initialize dependencies
	httpClient := client.NewHTTPClient(*baseURL, logger)
	placesService := service.NewPlacesService(httpClient, logger)
	
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	switch *mode {
	case "mcp":
		runMCPServer(ctx, placesService, logger, sigChan)
	case "http":
		runHTTPServer(ctx, placesService, logger, sigChan)
	default:
		logger.WithField("mode", *mode).Fatal("Invalid mode. Use 'mcp' or 'http'")
	}
}

func runMCPServer(ctx context.Context, placesService *service.PlacesService, logger *logrus.Logger, sigChan chan os.Signal) {
	mcpServer := mcp.NewServer(placesService, logger)
	
	// Run MCP server in a goroutine
	errChan := make(chan error, 1)
	go func() {
		errChan <- mcpServer.Run(ctx)
	}()
	
	// Wait for shutdown signal or error
	select {
	case <-sigChan:
		logger.Info("Received shutdown signal")
	case err := <-errChan:
		if err != nil {
			logger.WithError(err).Error("MCP server error")
		}
	}
}

func runHTTPServer(ctx context.Context, placesService *service.PlacesService, logger *logrus.Logger, sigChan chan os.Signal) {
	// Initialize handlers
	healthHandler := handler.NewHealthHandler(placesService, logger)
	placesHandler := handler.NewPlacesHandler(placesService, logger)
	
	// Setup Gin router
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(loggingMiddleware(logger))
	
	// Health endpoints
	router.GET("/health", healthHandler.HealthCheck)
	router.GET("/ready", healthHandler.ReadinessCheck)
	
	// API endpoints
	api := router.Group("/api/mcp-client")
	{
		api.POST("/search", placesHandler.SearchPlaces)
		api.GET("/search", placesHandler.SearchPlacesSimple)
	}
	
	// Start HTTP server
	server := &http.Server{
		Addr:    ":" + *port,
		Handler: router,
	}
	
	// Start server in a goroutine
	go func() {
		logger.WithField("port", *port).Info("Starting HTTP server")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.WithError(err).Fatal("Failed to start HTTP server")
		}
	}()
	
	// Wait for shutdown signal
	<-sigChan
	logger.Info("Received shutdown signal, shutting down HTTP server")
	
	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.WithError(err).Error("Failed to shutdown HTTP server gracefully")
	} else {
		logger.Info("HTTP server shutdown complete")
	}
}

func loggingMiddleware(logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery
		
		// Process request
		c.Next()
		
		// Log request
		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()
		
		if raw != "" {
			path = path + "?" + raw
		}
		
		logger.WithFields(logrus.Fields{
			"status":     statusCode,
			"latency":    latency,
			"clientIP":   clientIP,
			"method":     method,
			"path":       path,
			"userAgent":  c.Request.UserAgent(),
		}).Info("HTTP request")
	}
}