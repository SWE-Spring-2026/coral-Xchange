package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	cors "github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/glebarez/go-sqlite"
	"github.com/joho/godotenv"
	_ "github.com/tursodatabase/libsql-client-go/libsql"
)

var db *sql.DB
var jwtSecret []byte

// ---------------------------------------------------------------------------
// Main
// ---------------------------------------------------------------------------

func main() {
	// .env is only used for local development; the host sets real env vars.
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET must be set in .env")
	}
	jwtSecret = []byte(secret)

	// Use Turso when configured, otherwise a local SQLite file.
	driver, dsn := "sqlite", "./coral-xchange.db"
	if tursoURL := os.Getenv("TURSO_DATABASE_URL"); tursoURL != "" {
		driver = "libsql"
		dsn = tursoURL + "?authToken=" + url.QueryEscape(os.Getenv("TURSO_AUTH_TOKEN"))
	} else {
		absPath, _ := filepath.Abs(dsn)
		fmt.Println("Opening DB at:", absPath)
	}
	var err error
	db, err = sql.Open(driver, dsn)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	initDatabase(db)

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			return strings.HasPrefix(origin, "http://localhost:")
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// In production the Go server also serves the built Angular app.
	staticDir := os.Getenv("STATIC_DIR")
	if staticDir == "" {
		r.GET("/", welcome)
	} else {
		r.NoRoute(func(c *gin.Context) {
			if strings.HasPrefix(c.Request.URL.Path, "/api/") {
				c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
				return
			}
			file := filepath.Join(staticDir, filepath.Clean("/"+c.Request.URL.Path))
			if info, err := os.Stat(file); err != nil || info.IsDir() {
				// Let Angular's router handle paths like /stocks.
				file = filepath.Join(staticDir, "index.html")
			}
			c.File(file)
		})
	}

	api := r.Group("/api/v1")
	{
		// ── Public auth routes ────────────────────────────────────────────
		auth := api.Group("/auth")
		{
			auth.POST("/register", register)
			auth.POST("/login", login)
		}

		// ── Protected routes (JWT required) ───────────────────────────────
		protected := api.Group("/")
		protected.Use(authMiddleware())
		{
			protected.GET("/auth/me", getMe)

			protected.GET("/portfolio", getPortfolio)
			protected.GET("/account", getAccount)
			protected.GET("/trades", getTrades)
			protected.POST("/trade", placeTrade)

			protected.GET("/searchStocks", searchStocks)
			protected.GET("/quote/:ticker", getStockQuote)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
