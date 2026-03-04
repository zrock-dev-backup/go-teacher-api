package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/mock/go-oneroster-mock/internal/auth"
	"github.com/mock/go-oneroster-mock/internal/data"
	"github.com/mock/go-oneroster-mock/internal/handlers"
	"github.com/mock/go-oneroster-mock/internal/telemetry"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

	// Import docs for Swaggo
	_ "github.com/mock/go-oneroster-mock/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Teacher Server API
// @version 1.0
// @description JSON-based API
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {

	// 0. Initialize Telemetry
	shutdown := telemetry.InitTracer("academic-mock-api", "1.0.0")
	defer func() {
		if err := shutdown(context.Background()); err != nil {
			log.Printf("Error shutting down tracer: %v", err)
		}
	}()

	// 1. Load Data
	repo := data.NewRepository()
	if err := repo.LoadFromFiles("./data/teacher.json"); err != nil {
		log.Fatal("Failed to load initial data:", err)
	}

	h := &handlers.Handler{Repo: repo}
	router := gin.Default()

	// Parse allowed origins from environment variable or fallback to localhost for development
	allowedOriginsEnv := os.Getenv("ALLOWED_ORIGINS")
	var allowedOrigins []string
	if allowedOriginsEnv != "" {
		for _, origin := range strings.Split(allowedOriginsEnv, ",") {
			allowedOrigins = append(allowedOrigins, strings.TrimSpace(origin))
		}
	} else {
		// Fallback for local development
		allowedOrigins = []string{"http://localhost:5173"}
	}

	router.Use(cors.New(cors.Config{
		AllowOrigins: allowedOrigins,
		AllowMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Length",
			"Content-Type",
			"Accept",
			"Authorization",
			"X-Requested-With",
			"Access-Control-Allow-Origin",
		},
		ExposeHeaders: []string{"Content-Length"},
		//AllowAllOrigins:  true,
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.Use(otelgin.Middleware("teacher-server"))
	// 2. Swagger
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler,
		ginSwagger.URL("http://localhost:5106/swagger/doc.json"),
		ginSwagger.DefaultModelsExpandDepth(-1),
	))

	// 3. Public
	router.POST("/login", h.Login)

	// 4. Protected API
	api := router.Group("/api/v1")
	api.Use(auth.AuthMiddleware())
	{
		// Teacher
		api.GET("/teacher/:id", h.GetTeacher)
		api.GET("/teacher", h.GetAllTeacher)
		api.POST("/teacher", h.CreateTeacher)
		api.PUT("/teacher/:id", h.UpdateTeacher)
		api.DELETE("/teacher/:id", h.DeleteTeacher)
	}

	// 5. Ops
	admin := router.Group("/_ops")
	admin.POST("/reload", h.ReloadData)

	err := router.Run(":5106")
	if err != nil {
		return
	}
}
