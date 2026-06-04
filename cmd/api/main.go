package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	_ "github.com/krizad/go-gin-api/docs"
	handler "github.com/krizad/go-gin-api/internal/adapter/handler/http"
	"github.com/krizad/go-gin-api/internal/adapter/handler/middleware"
	"github.com/krizad/go-gin-api/internal/adapter/repository/postgres"
	"github.com/krizad/go-gin-api/internal/core/service"
	"github.com/krizad/go-gin-api/infrastructure/config"
	"github.com/krizad/go-gin-api/infrastructure/database"
)

//	@title			Go Gin Example API
//	@version		1.0
//	@description	CRUD API built with Go and Gin framework, connected to PostgreSQL.
//	@termsOfService	http://swagger.io/terms/

//	@contact.name	API Support
//	@contact.url	http://www.example.com/support
//	@contact.email	support@example.com

//	@license.name	MIT
//	@license.url	https://opensource.org/licenses/MIT

//	@host		localhost:8080
//	@BasePath	/api/v1

func main() {
	migrateCmd := flag.String("migrate", "", "run migration command: up, down")
	flag.Parse()

	cfg := config.Load()

	database.Connect(cfg)
	defer database.Close()

	if *migrateCmd != "" {
		handleMigrateCmd(*migrateCmd)
		return
	}

	if cfg.AutoMigrate {
		if err := database.RunMigrations(); err != nil {
			log.Fatalf("migration failed: %v", err)
		}
	} else {
		log.Println("auto-migrate disabled (set AUTO_MIGRATE=true to enable)")
	}

	// --- Composition Root (Dependency Injection) ---
	repo := postgres.NewExampleRepository(database.DB)
	svc := service.NewExampleService(repo)
	exampleHandler := handler.NewExampleHandler(svc, repo)

	r := gin.New()
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())

	handler.SetupRouter(r, exampleHandler)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		addr := fmt.Sprintf(":%s", cfg.AppPort)
		log.Printf("server starting on %s", addr)
		if err := r.Run(addr); err != nil {
			log.Fatalf("server failed: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down server...")
}

func handleMigrateCmd(cmd string) {
	switch cmd {
	case "up":
		if err := database.RunMigrations(); err != nil {
			log.Fatalf("migration up failed: %v", err)
		}
		log.Println("migrations applied successfully")
	case "down":
		if err := database.RollbackMigrations(); err != nil {
			log.Fatalf("migration down failed: %v", err)
		}
		log.Println("migrations rolled back successfully")
	default:
		log.Fatalf("unknown migrate command: %s (use 'up' or 'down')", cmd)
	}
}
