package main

import (
	"log"
	"net/http"

	"personal-financial-agent/config"
	"personal-financial-agent/handlers"
	"personal-financial-agent/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from environment")
	}

	cfg := config.Load()

	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}
	if cfg.OpenRouterAPIKey == "" {
		log.Fatal("OPENROUTER_API_KEY is required")
	}

	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSOrigins,
		AllowMethods: []string{"GET", "POST", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
	}))

	router.Use(middleware.RateLimit(20))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	agentHandler := handlers.NewFinancialAgentHandler(cfg)

	api := router.Group("/api/FinancialAgent")
	api.Use(middleware.JWTAuth(cfg))
	{
		api.POST("/start", agentHandler.StartChat)
		api.POST("/chat", agentHandler.ContinueChat)
		api.POST("/investment-plan", agentHandler.GetInvestmentPlan)
	}

	addr := ":" + cfg.Port
	log.Printf("Server starting on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
