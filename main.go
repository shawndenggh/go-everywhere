package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go-everywhere/internal/user"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const defaultAllowedOrigin = "http://localhost:3000"

type applicationConfig struct {
	databaseURL   string
	allowedOrigin []string
	cookieSecure  bool
}

func serverAddress() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return ":" + port
}

func setupRouter(userHandler *user.Handler) *gin.Engine {
	gin.EnableJsonDecoderDisallowUnknownFields()
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	router.GET("/greet", func(c *gin.Context) {
		name := strings.TrimSpace(c.Query("name"))
		if name == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "name is required",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Hello, " + name + "!",
		})
	})

	if userHandler != nil {
		userHandler.RegisterRoutes(router)
	}

	return router
}

func main() {
	config, err := loadApplicationConfig()
	if err != nil {
		log.Fatal(err)
	}

	database, err := openDatabase(config.databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	sqlDatabase, err := database.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDatabase.Close()

	store := user.NewStore(database)
	service := user.NewService(store)
	handler := user.NewHandler(service, user.HTTPConfig{
		AllowedOrigins: config.allowedOrigin,
		CookieSecure:   config.cookieSecure,
	})
	router := setupRouter(handler)

	if err := router.Run(serverAddress()); err != nil {
		log.Fatal(err)
	}
}

func loadApplicationConfig() (applicationConfig, error) {
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return applicationConfig{}, errors.New("DATABASE_URL is required")
	}

	originsValue := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if originsValue == "" {
		originsValue = defaultAllowedOrigin
	}
	origins, err := parseAllowedOrigins(originsValue)
	if err != nil {
		return applicationConfig{}, err
	}

	cookieSecure := false
	if value := strings.TrimSpace(os.Getenv("COOKIE_SECURE")); value != "" {
		cookieSecure, err = strconv.ParseBool(value)
		if err != nil {
			return applicationConfig{}, fmt.Errorf("COOKIE_SECURE must be true or false: %w", err)
		}
	}

	return applicationConfig{
		databaseURL:   databaseURL,
		allowedOrigin: origins,
		cookieSecure:  cookieSecure,
	}, nil
}

func parseAllowedOrigins(value string) ([]string, error) {
	parts := strings.Split(value, ",")
	origins := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		origin := strings.TrimSpace(part)
		if origin == "" || origin == "*" {
			return nil, errors.New("CORS_ALLOWED_ORIGINS must contain exact origins and cannot use *")
		}
		parsed, err := url.Parse(origin)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.User != nil {
			return nil, fmt.Errorf("invalid CORS origin %q", origin)
		}
		if _, exists := seen[origin]; exists {
			continue
		}
		seen[origin] = struct{}{}
		origins = append(origins, origin)
	}
	return origins, nil
}

func openDatabase(databaseURL string) (*gorm.DB, error) {
	databaseLogger := logger.New(log.New(os.Stdout, "", log.LstdFlags), logger.Config{
		SlowThreshold:             time.Second,
		LogLevel:                  logger.Warn,
		IgnoreRecordNotFoundError: true,
		ParameterizedQueries:      true,
		Colorful:                  false,
	})
	database, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		Logger:         databaseLogger,
		TranslateError: true,
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	sqlDatabase, err := database.DB()
	if err != nil {
		return nil, fmt.Errorf("get database connection: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDatabase.PingContext(ctx); err != nil {
		_ = sqlDatabase.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return database, nil
}
