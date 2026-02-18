package main

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/payments-company/tx-manager/internal/clients"
	"github.com/payments-company/tx-manager/internal/config"
	"github.com/payments-company/tx-manager/internal/handlers"
	"github.com/payments-company/tx-manager/internal/repository"
	"github.com/payments-company/tx-manager/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := repository.NewDBConnection(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := repository.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	timeoutSecs, _ := strconv.Atoi(cfg.ServiceTimeout)
	if timeoutSecs <= 0 {
		timeoutSecs = 30
	}
	timeout := time.Duration(timeoutSecs) * time.Second

	currencyClient := clients.NewCurrencyConverterClient(cfg.CurrencyConverterURL, timeout)
	authClient := clients.NewAuthorizationClient(cfg.AuthorizationServiceURL, timeout)

	txRepo := repository.NewTransactionRepository(db)
	txService := services.NewTransactionService(txRepo, currencyClient, authClient)
	txHandler := handlers.NewTransactionHandler(txService)

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	api := router.Group("/api/v1")
	{
		api.POST("/transactions", txHandler.CreateTransaction)
		api.GET("/transactions/:id", txHandler.GetTransaction)
		api.GET("/transactions/:id/history", txHandler.GetTransactionHistory)
		api.GET("/transactions", txHandler.ListTransactions)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting transaction manager service on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
