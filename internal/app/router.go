package app

import (
	"database/sql"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/go-playground/validator/v10"

	"notification-preferences-service/internal/domain"
	"notification-preferences-service/internal/evaluation"
	"notification-preferences-service/internal/health"
	"notification-preferences-service/internal/httpx"
	"notification-preferences-service/internal/policies"
	"notification-preferences-service/internal/preferences"
)

func NewRouter(conn *sql.DB, apiKey string) (*gin.Engine, error) {
	gin.SetMode(gin.ReleaseMode)

	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		if err := domain.RegisterValidators(v); err != nil {
			return nil, fmt.Errorf("register validators: %w", err)
		}
	}

	preferencesService, preferencesHandler := preferences.Wire(conn)
	policiesService, policiesHandler := policies.Wire(conn)
	evaluationHandler := evaluation.Wire(policiesService, preferencesService)
	healthHandler := health.NewHandler(conn)

	router := gin.New()
	router.Use(
		httpx.CorrelationMiddleware(),
		httpx.LoggingMiddleware(),
		httpx.RecoveryMiddleware(),
		httpx.TimeoutMiddleware(httpx.DefaultRequestTimeout),
	)

	router.GET("/health", healthHandler.Check)
	router.GET("/api/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("")
	api.Use(httpx.APIKeyMiddleware(apiKey))
	{
		api.GET("/users/:id/preferences", preferencesHandler.GetPreferences)
		api.POST("/users/:id/preferences", preferencesHandler.UpsertPreference)
		api.DELETE("/users/:id/preferences/:type/:channel", preferencesHandler.DeletePreference)
		api.PUT("/users/:id/quiet-hours", preferencesHandler.UpsertQuietHours)
		api.DELETE("/users/:id/quiet-hours", preferencesHandler.DeleteQuietHours)

		api.POST("/policies", policiesHandler.Upsert)
		api.GET("/policies", policiesHandler.FindAll)

		api.POST("/evaluate", evaluationHandler.Evaluate)
	}

	return router, nil
}
