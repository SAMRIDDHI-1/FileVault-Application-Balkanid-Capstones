package main

import (
	"context"
	"filevault/internal/config"
	"filevault/internal/database"
	"filevault/internal/graph"
	"filevault/internal/middleware"
	"filevault/internal/services"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Initialize services
	userService := services.NewUserService(db)
	fileService := services.NewFileService(db, cfg)
	auditService := services.NewAuditService(db)

	// Create admin user if not exists
	if err := userService.CreateAdminUser(cfg); err != nil {
		log.Println("Warning: Failed to create admin user:", err)
	}

	// Initialize GraphQL server
	resolver := &graph.Resolver{
		UserService:  userService,
		FileService:  fileService,
		AuditService: auditService,
	}
	
	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: resolver}))

	// Setup Gin router
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	
	r := gin.Default()

	// CORS configuration
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = []string{"http://localhost:3000", "http://frontend"}
	corsConfig.AllowHeaders = append(corsConfig.AllowHeaders, "Authorization")
	r.Use(cors.New(corsConfig))

	// Middleware
	r.Use(middleware.RateLimitMiddleware(cfg))
	r.Use(middleware.LoggingMiddleware())

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	// GraphQL endpoints
	r.POST("/graphql", gin.WrapH(srv))
	r.GET("/playground", gin.WrapH(playground.Handler("GraphQL Playground", "/graphql")))

	// File upload endpoint
	r.POST("/upload", middleware.AuthMiddleware(cfg), func(c *gin.Context) {
		fileService.HandleUpload(c)
	})

	// File download endpoint
	r.GET("/download/:fileId", func(c *gin.Context) {
		fileService.HandleDownload(c)
	})

	// Start server
	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed to start:", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}