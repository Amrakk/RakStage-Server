// Package http implements routing paths. Each services in own file.
package http

import (
	"net/http"
	"time"

	"github.com/Amrakk/RakStage-Server/interaction_server/config"
	"github.com/Amrakk/RakStage-Server/interaction_server/internal/presentation/http/middleware"
	"github.com/Amrakk/RakStage-Server/interaction_server/pkg/logger"
	"github.com/gin-gonic/gin"

	v1 "github.com/Amrakk/RakStage-Server/interaction_server/internal/presentation/http/v1"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	_ "github.com/Amrakk/RakStage-Server/interaction_server/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// NewRouter -.
// Swagger spec:
// @title       RakStage Interaction Service API
// @description This is the API documentation for the RakStage Interaction Service.
// @version     1.0
// @host        localhost:3001
func NewRouter(app *gin.Engine, cfg *config.Config, l logger.Interface) {
	// Middleware
	app.Use(middleware.Logger(l))

	timeoutConfig := middleware.TimeoutConfig{
		Timeout: cfg.HTTP.ApiTimeout,
		TimeoutResponse: gin.H{
			"error":     "Request timeout",
			"message":   "The server took too long to process your request",
			"timeout":   cfg.HTTP.ApiTimeout,
			"timestamp": time.Now().Format(time.RFC3339),
		},
		SkipPaths: []string{"/healthz", "/metrics", "/swagger"},
	}
	app.Use(middleware.TimeoutMiddleware(timeoutConfig))

	// Prometheus metrics
	if cfg.Metrics.Enabled {
		registerAt := func() string {
			if cfg.Metrics.Path != "" {
				return cfg.Metrics.Path
			}
			return "/metrics"
		}

		app.GET(registerAt(), gin.WrapH(promhttp.Handler()))
	}

	// Swagger
	if cfg.Swagger.Enabled {
		app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	// K8s probe
	app.GET("/healthz", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// API
	apiGroup := app.Group("/api")

	// Create V1 controller
	v1Controller := v1.NewV1(l)

	// Routers
	apiV1Group := apiGroup.Group("/v1")
	{
		v1Controller.RegisterRoutes(apiV1Group)
	}
}
