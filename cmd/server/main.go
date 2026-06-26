package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"payment-order-api/internal/auth"
	"payment-order-api/internal/config"
	"payment-order-api/internal/database"
	"payment-order-api/internal/handler"
	"payment-order-api/internal/payment"
	"payment-order-api/internal/repository"
	"payment-order-api/internal/service"
	"payment-order-api/internal/worker"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connect: %v", err)
	}
	defer db.Close()
	if err := database.Migrate(ctx, db, "migrations"); err != nil {
		log.Fatalf("database migrate: %v", err)
	}

	redisClient := payment.NewRedis(cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB)
	defer redisClient.Close()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis connect: %v", err)
	}

	repo := repository.NewPostgres(db)
	jwtSvc := auth.New(cfg.JWTSecret)
	queue := payment.NewQueue(redisClient)
	authSvc := service.NewAuthService(repo, jwtSvc)
	productSvc := service.NewProductService(repo)
	paymentSvc := service.NewPaymentService(repo, repo, queue)
	orderSvc := service.NewOrderService(repo, repo, queue)

	workerCtx, cancelWorkers := context.WithCancel(ctx)
	defer cancelWorkers()
	worker.NewPool(redisClient, paymentSvc, cfg.WorkerCount).Start(workerCtx)

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	handler.New(authSvc, productSvc, orderSvc, paymentSvc, jwtSvc).Register(router)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("payment order api listening on :%s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	cancelWorkers()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
