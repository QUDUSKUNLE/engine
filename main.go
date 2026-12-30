package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/diagnoxix/adapters/config"
	"github.com/diagnoxix/adapters/db"
	"github.com/diagnoxix/adapters/db/repository"
	"github.com/diagnoxix/adapters/handlers"
	"github.com/diagnoxix/adapters/middlewares"
	"github.com/diagnoxix/adapters/routes"
	"github.com/diagnoxix/core/services"
	"github.com/diagnoxix/core/utils"
	_ "github.com/diagnoxix/swaggerdocs"
	"github.com/labstack/echo-contrib/echoprometheus"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	// @host engine-nwu3.onrender.com
)

// @title Diagnoxix AI
// @version 1.0
// @description Diagnoxix AI API
// @host 127.0.0.1:7777
// @BasePath /
func main() {
	if err := run(); err != nil {
		log.Printf("Application stopped: %v", err)
		os.Exit(1)
	}
}

func run() error {
	logConfig := utils.LogConfig{
		Level:       "info", // Set to debug in development, info in production
		OutputPath:  "logs/medivue.log",
		Development: false, // Set to false in production
	}
	if err := utils.InitLogger(logConfig); err != nil {
		return fmt.Errorf("initialize logger: %w", err)
	}
	defer func() {
		if err := utils.Logger.Sync(); err != nil {
			log.Printf("Failed to sync logger: %v", err)
		}
	}()

	cfg, err := config.LoadEnvironmentVariables()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	dbConfig := config.DBConfig()
	store, conn, err := db.DatabaseConnection(context.Background(), cfg.DATABASE_URL, dbConfig)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer conn.Close()

	db.MonitorConnectionHealth(conn, time.Minute)

	e := echo.New()
	repos := repository.InitializeRepositories(store, conn)
	e = middlewares.ValidationAdaptor(e)
	appServices := services.InitializeServices(repos, cfg)
	cronConfig := config.GetConfig(
		repos.User,
		repos.Diagnostic,
		repos.Appointment, *cfg)
	if err := cronConfig.Start(); err != nil {
		log.Printf("Warning: Failed to start background services: %v", err)
	}
	defer cronConfig.Cleanup()

	httpHandler := handlers.HttpAdapter(appServices.Core)
	appServices.Core.WebSocketManager.Start()
	appServices.Core.Reminder.Start()
	configureHTTPServer(e, cfg, httpHandler)

	port := cfg.PORT
	if port == "" {
		port = "8080"
	}
	serverErr := make(chan error, 1)
	go func() {
		if err := e.Start(":" + port); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErr <- fmt.Errorf("start server: %w", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(quit)
	select {
	case <-quit:
		log.Printf("Shutting down server...")
	case err := <-serverErr:
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		return fmt.Errorf("shut down server: %w", err)
	}
	return nil
}

func configureHTTPServer(e *echo.Echo, cfg *config.EnvConfiguration, httpHandler *handlers.HTTPHandler) {
	e.Pre(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if c.Path() == "/favicon.ico" {
				return c.NoContent(http.StatusNoContent)
			}
			if c.Request().URL.Path == "" {
				return c.NoContent(http.StatusNotFound)
			}
			return next(c)
		}
	})

	e.GET("/metrics", echoprometheus.NewHandler())
	e.Use(middlewares.PrometheusMiddleware)
	e.Use(echoprometheus.NewMiddleware("Diagnoxix"))
	e.Use(middleware.RequestID())
	e.Use(middleware.BodyLimit("25M"))
	e.Use(middlewares.Gzip())
	e.Use(middlewares.Logger())
	e.Use(middlewares.SecureHeaders())
	e.Use(middlewares.CORS(cfg))
	e.Use(middlewares.Timeout())
	e.Use(middlewares.RateLimiter())
	e.Use(middlewares.Recover())

	v1 := e.Group("/v1")
	v1.Use(middlewares.ConditionalJWTMiddleware(cfg.JWT_KEY))
	routes.RoutesAdaptor(v1, httpHandler)

	e.GET("/swagger/*", echoSwagger.WrapHandler)
	e.HEAD("/swagger/*", echoSwagger.WrapHandler)
	e.HTTPErrorHandler = utils.CustomHTTPErrorHandler
	e.GET("/health", handlers.Health)
	e.GET("", handlers.Home)
}
