package app

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"chat-platform-be/config"
	"chat-platform-be/internal/repositories"
	"chat-platform-be/internal/services"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthgrpc "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

type Application struct {
	config *config.Config
	gin    *gin.Engine
	grpc   *grpc.Server

	httpServer *http.Server
}

func NewApplication() (*Application, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	// Dependencies
	userRepo := repositories.NewInMemoryUserRepository()
	userSvc := services.NewUserService(userRepo)

	// Routes
	api := r.Group("/api/v1")
	{
		api.GET("/users", func(c *gin.Context) {
			users, err := userSvc.ListUsers()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, users)
		})
		api.POST("/users", func(c *gin.Context) {
			var req struct{ Email, Username string }
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
				return
			}
			u, err := userSvc.CreateUser(req.Email, req.Username)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, u)
		})
		api.GET("/users/:id", func(c *gin.Context) {
			id := c.Param("id")
			u, err := userSvc.GetUser(id)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
				return
			}
			c.JSON(http.StatusOK, u)
		})
	}

	grpcServer := grpc.NewServer()
	// Health service
	h := health.NewServer()
	healthgrpc.RegisterHealthServer(grpcServer, h)
	// Reflection for local dev
	reflection.Register(grpcServer)

	app := &Application{
		config: cfg,
		gin:    r,
		grpc:   grpcServer,
	}

	app.httpServer = &http.Server{
		Addr:              fmt.Sprintf("%s:%d", cfg.HTTP.Host, cfg.HTTP.Port),
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	return app, nil
}

func (a *Application) Run(ctx context.Context) error {
	// Start HTTP (Gin)
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		log.Printf("HTTP listening on %s", a.httpServer.Addr)
		if err := a.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	// Start gRPC
	go func() {
		defer wg.Done()
		addr := fmt.Sprintf("%s:%d", a.config.GRPC.Host, a.config.GRPC.Port)
		lis, err := net.Listen("tcp", addr)
		if err != nil {
			log.Printf("failed to listen on %s: %v", addr, err)
			return
		}
		log.Printf("gRPC listening on %s", addr)
		if err := a.grpc.Serve(lis); err != nil {
			log.Printf("gRPC server error: %v", err)
		}
	}()

	// Wait for stop signal
	<-ctx.Done()
	log.Println("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Stop HTTP
	if err := a.httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}

	// Stop gRPC
	a.grpc.GracefulStop()

	wg.Wait()
	return nil
}



