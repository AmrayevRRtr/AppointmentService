package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "QuickSlot/docs" // swagger documentation

	"golang.org/x/time/rate"

	"QuickSlot/internal/handler"
	"QuickSlot/internal/repository"
	"QuickSlot/internal/service"
	"QuickSlot/internal/worker"
	"QuickSlot/pkg/database/mysql"
	appredis "QuickSlot/pkg/database/redis"
	"QuickSlot/pkg/kafka"
)

// @title QuickSlot API
// @version 1.0
// @description Backend for appointment booking service.
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	cfg := loadConfig()

	mysql.AutoMigrate(cfg)
	dialect := mysql.NewMySQLDialect(context.Background(), cfg)

	// repos
	userRepo := repository.NewUserRepository(dialect)
	appointmentRepo := repository.NewAppointmentRepository(dialect)
	slotRepo := repository.NewSlotRepository(dialect)
	orgRepo := repository.NewOrganizationRepository(dialect)
	empRepo := repository.NewEmployeeRepository(dialect)
	reviewRepo := repository.NewReviewRepository(dialect)

	// redis
	redisURL := getEnv("REDIS_URL", "localhost:6379")
	redisClient := appredis.NewRedisClient(context.Background(), redisURL)

	// services
	authService := service.NewAuthService(userRepo)
	publisher := kafka.NewPublisherFromEnv(
		getEnv("KAFKA_BROKERS", "kafka:9092"),
		getEnv("KAFKA_ENABLED", "false") == "true",
	)
	defer func() { _ = publisher.Close() }()

	appointmentService := service.NewAppointmentService(appointmentRepo, userRepo, publisher)
	slotService := service.NewSlotService(slotRepo)
	orgService := service.NewOrganizationService(orgRepo, redisClient)
	empService := service.NewEmployeeService(empRepo, orgRepo, redisClient)
	reviewService := service.NewReviewService(reviewRepo)

	// handlers
	authHandler := handler.NewAuthHandler(authService)
	appointmentHandler := handler.NewAppointmentHandler(appointmentService)
	slotHandler := handler.NewSlotHandler(slotService)
	orgHandler := handler.NewOrganizationHandler(orgService)
	empHandler := handler.NewEmployeeHandler(empService)
	reviewHandler := handler.NewReviewHandler(reviewService)

	mux := http.NewServeMux()
	registerRoutes(mux, authHandler, appointmentHandler, slotHandler, orgHandler, empHandler, reviewHandler)
	wrapped := wrapMiddleware(mux, rate.Limit(10), 20)

	port := getEnv("SERVER_PORT", "8080")
	server := &http.Server{
		Addr:    ":" + port,
		Handler: wrapped,
	}

	// background worker
	done := make(chan struct{})
	go worker.CleanExpiredSlots(dialect, 5*time.Minute, done)

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("server started on :%s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down...")

	close(done) // stop worker

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("shutdown error: %v", err)
	}

	log.Println("server stopped")
}
