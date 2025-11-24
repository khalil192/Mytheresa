package main

import (
	"context"
	"fmt"
	catalogHandler "github.com/mytheresa/go-hiring-challenge/app/catalog/handler"
	categoryHandler "github.com/mytheresa/go-hiring-challenge/app/category/handler"

	catalogSrv "github.com/mytheresa/go-hiring-challenge/app/catalog/service"
	categorySrv "github.com/mytheresa/go-hiring-challenge/app/category/service"

	"gorm.io/gorm"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/mytheresa/go-hiring-challenge/app/database"
	"github.com/mytheresa/go-hiring-challenge/models"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("Error loading .env file: %s", err)
	}

	// signal handling for graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Initialize database connection
	db, closeDB := database.New(
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_DB"),
		os.Getenv("POSTGRES_PORT"),
	)
	defer closeDB()

	mux := setupRouter(db)

	// Set up the HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf("localhost:%s", os.Getenv("HTTP_PORT")),
		Handler: mux,
	}

	// Start the server
	go func() {
		log.Printf("Starting server on http://%s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %s", err)
		}

	}()

	<-ctx.Done()
	log.Println("Shutting down server...")

	timeOutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(timeOutCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %s", err)
	}

	log.Println("Server stopped gracefully")

	stop()
}

func setupRouter(db *gorm.DB) *http.ServeMux {
	prodRepo := models.NewProductsRepository(db)
	categoryRepo := models.NewCategoryRepository(db)

	catalogS := catalogSrv.NewService(prodRepo)
	categoryS := categorySrv.NewService(categoryRepo)

	catalogH := catalogHandler.NewCatalogHandler(catalogS)
	categoryH := categoryHandler.NewCategoryHandler(categoryS)

	mux := http.NewServeMux()

	// Catalog Endpoints
	mux.HandleFunc("GET /catalog", catalogH.HandleGet)
	mux.HandleFunc("GET /catalog/{code}", catalogH.HandleGetDetails)

	// Category Endpoints
	mux.HandleFunc("GET /categories", categoryH.HandleGet)
	mux.HandleFunc("POST /categories", categoryH.HandleCreateCategory)

	return mux
}
