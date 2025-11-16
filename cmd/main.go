package main

import (
	"context"
	"github.com/aaanger/pr-review-service/internal/handler"
	"github.com/aaanger/pr-review-service/internal/repository"
	"github.com/aaanger/pr-review-service/internal/routes"
	"github.com/aaanger/pr-review-service/internal/service"
	"github.com/aaanger/pr-review-service/pkg/db"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

type server struct {
	httpServer *http.Server
}

func (srv *server) run(port string, handler http.Handler) error {
	srv.httpServer = &http.Server{
		Addr:    port,
		Handler: handler,
	}

	return srv.httpServer.ListenAndServe()
}

func (srv *server) shutdown(ctx context.Context) error {
	return srv.httpServer.Shutdown(ctx)
}

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("error initializing zap logger: %s", err)
	}
	defer logger.Sync()

	err = godotenv.Load()
	if err != nil {
		logger.Fatal("error loading .env", zap.Error(err))
	}

	db, err := db.Open(db.PostgresConfig{
		Host:     os.Getenv("PSQL_HOST"),
		Port:     os.Getenv("PSQL_PORT"),
		Username: os.Getenv("PSQL_USER"),
		Password: os.Getenv("PSQL_PASSWORD"),
		DBName:   os.Getenv("PSQL_DBNAME"),
		SSLMode:  os.Getenv("PSQL_SSLMODE"),
	})
	if err != nil {
		logger.Fatal("error connecting to postgres", zap.Error(err))
	}

	userRepo := repository.NewUserRepository(db)
	teamRepo := repository.NewTeamRepository(db)
	prRepo := repository.NewPRRepository(db)

	userService := service.NewUserService(userRepo)
	teamService := service.NewTeamService(teamRepo)
	prService := service.NewPRService(prRepo, userRepo)

	userHandler := handler.NewUserHandler(userService, logger)
	teamHandler := handler.NewTeamHandler(teamService, logger)
	prHandler := handler.NewPRHandler(prService, logger)

	router := gin.Default()

	routes.InitRoutes(router, userHandler, teamHandler, prHandler, os.Getenv("ADMIN_TOKEN"))

	srv := new(server)

	go func() {
		err = srv.run(":"+os.Getenv("PORT"), router)
		if err != nil {
			log.Fatalf("Error running the server: %s", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	err = srv.shutdown(context.Background())
	if err != nil {
		logger.Fatal("Error shutting down the server", zap.Error(err))
	}

	err = db.Close()
	if err != nil {
		logger.Fatal("Error closing database", zap.Error(err))
	}
}
