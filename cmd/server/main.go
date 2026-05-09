package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/saurav/medium-api/internal/cache"
	"github.com/saurav/medium-api/internal/config"
	"github.com/saurav/medium-api/internal/fetcher"
	"github.com/saurav/medium-api/internal/handler"
	"github.com/saurav/medium-api/internal/middleware"
	"github.com/saurav/medium-api/internal/service"
	"github.com/saurav/medium-api/pkg/httpclient"
)

func main() {
	cfg := config.Load()

	httpClient := httpclient.New(cfg.HTTPTimeout)
	articleCache := cache.New(cfg.CacheTTL, cfg.CacheMaxSize)
	rssFetcher := fetcher.NewRSS(httpClient)
	svc := service.New(rssFetcher, articleCache)

	r := gin.Default()
	r.Use(middleware.CORS())
	r.Use(middleware.RateLimit(cfg.RateLimitPerMinute))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	api.Use(middleware.Auth(cfg.APIKeys))
	{
		api.GET("/article/:id", handler.GetArticle(svc))
		api.GET("/user/:username/articles", handler.GetUserArticles(svc))
		api.GET("/articles/tag/:tag", handler.GetTagArticles(svc))
		api.GET("/search", handler.SearchArticles(svc))
	}

	log.Printf("Starting server on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
