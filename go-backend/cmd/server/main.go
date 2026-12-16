// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/gittuf/visualizer/go-backend/internal/handlers"
	"github.com/gittuf/visualizer/go-backend/internal/logger"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

const (
	defaultPort              = "8080"
	defaultReadHeaderTimeout = 10 * time.Second
	defaultReadTimeout       = 30 * time.Second
	defaultWriteTimeout      = 60 * time.Second
	defaultIdleTimeout       = 120 * time.Second
)

var defaultAllowOrigins = []string{
	"http://localhost:3000",
	"http://localhost:5173",
}

func getAllowedOrigins() []string {
	rawOrigins := os.Getenv("CORS_ALLOW_ORIGINS")
	if strings.TrimSpace(rawOrigins) == "" {
		return slices.Clone(defaultAllowOrigins)
	}

	parts := strings.Split(rawOrigins, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		if origin := strings.TrimSpace(part); origin != "" {
			origins = append(origins, origin)
		}
	}
	if len(origins) == 0 {
		return slices.Clone(defaultAllowOrigins)
	}

	return origins
}

func newRouter() *gin.Engine {
	// Initialize Gin router
	router := gin.Default()

	// CORS configuration for React frontend
	config := cors.DefaultConfig()
	config.AllowOrigins = getAllowedOrigins()
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	router.Use(cors.New(config))

	// Remote repository endpoints
	router.POST("/commits", handlers.ListCommits)
	router.POST("/metadata", handlers.GetMetadata)
	router.POST("/policy-query", handlers.QueryPolicy)

	// Local repository endpoints
	router.POST("/commits-local", handlers.ListCommitsLocal)
	router.POST("/metadata-local", handlers.GetMetadataLocal)
	router.POST("/policy-query-local", handlers.QueryPolicyLocal)

	return router
}

func newHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: defaultReadHeaderTimeout,
		ReadTimeout:       defaultReadTimeout,
		WriteTimeout:      defaultWriteTimeout,
		IdleTimeout:       defaultIdleTimeout,
	}
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Initialize zap logger
	logger.Initialize()
	defer logger.Sync()

	router := newRouter()

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = defaultPort
	}

	srv := newHTTPServer(":"+port, router)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Sugar.Fatal(err)
	}
}
