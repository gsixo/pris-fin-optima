package main

import (
	"log"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/gin-gonic/gin"
	"github.com/gsixo/pris-fin-optima/internal/config"
	"github.com/gsixo/pris-fin-optima/internal/database"
	"github.com/gsixo/pris-fin-optima/internal/handlers"
	"github.com/gsixo/pris-fin-optima/internal/middleware"
	"github.com/gsixo/pris-fin-optima/internal/repository"
)

func main() {
	cfg := config.Load()

	if err := database.RunMigrations(cfg.DBDsn); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	db, err := database.Connect(cfg.DBDsn)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}

	llm := anthropic.NewClient(option.WithAPIKey(cfg.AnthropicAPIKey))

	repos := repository.NewFactory()
	h := handlers.NewFactory(db, repos, &llm)

	r := setupRouter(h)

	log.Printf("starting on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func setupRouter(h handlers.Factory) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORS())

	v1 := r.Group("/api/v1")

	registerPersonRoutes(v1, h)
	registerAccountRoutes(v1, h)
	registerCategoryRoutes(v1, h)
	registerOfferRoutes(v1, h)

	return r
}

func registerPersonRoutes(v1 *gin.RouterGroup, h handlers.Factory) {
	g := v1.Group("/persons")
	g.POST("", h.Person().Create)
	g.GET("", h.Person().List)
	g.GET("/:personId", h.Person().GetByID)
	g.GET("/:personId/accounts", h.Account().ListByPerson)
	g.POST("/:personId/accounts", h.Account().Create)
	g.GET("/:personId/offers", h.Offer().ListByPerson)
	g.POST("/:personId/offers/generate", h.Offer().Generate)
	g.GET("/:personId/analytics/summary", h.Analytics().MonthlySummary)
}

func registerAccountRoutes(v1 *gin.RouterGroup, h handlers.Factory) {
	g := v1.Group("/accounts")
	g.GET("/:id", h.Account().GetByID)
	g.PUT("/:id", h.Account().Update)
	g.DELETE("/:id", h.Account().Delete)
	g.GET("/:accountId/transactions", h.Transaction().ListByAccount)
	g.POST("/:accountId/transactions", h.Transaction().Create)
	g.POST("/:accountId/transactions/bulk", h.Transaction().BulkCreate)
	v1.DELETE("/transactions/:id", h.Transaction().Delete)
}

func registerCategoryRoutes(v1 *gin.RouterGroup, h handlers.Factory) {
	g := v1.Group("/categories")
	g.GET("", h.Category().List)
	g.POST("", h.Category().Create)
}

func registerOfferRoutes(v1 *gin.RouterGroup, h handlers.Factory) {
	v1.PUT("/offers/:id", h.Offer().UpdateStatus)
}
