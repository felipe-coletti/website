package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"website-backend/config"
	"website-backend/handlers"
	"website-backend/httpx"
	"website-backend/routes"
)

func main() {
	if err := config.LoadEnv(".env"); err != nil {
		if config.IsNotExist(err) {
			log.Println("Warning: .env file not found")
		} else {
			log.Fatalf("Failed to read .env: %v", err)
		}
	}

	db, err := config.OpenDB(config.DatabaseFromEnv())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	log.Println("PostgreSQL connection established")

	clientURL := envOr("CLIENT_URL", "http://localhost:5173")
	clientDir := envOr("CLIENT_DIR", "../client")

	site := &handlers.Site{
		DB:        db,
		URL:       os.Getenv("APP_URL"),
		ImagesURL: os.Getenv("IMAGES_URL"),
	}

	mux := http.NewServeMux()
	routes.SetupRoutes(mux, site)
	serveClient(mux, site, clientDir)

	port := envOr("APP_PORT", "8080")

	if port[0] != ':' {
		port = ":" + port
	}

	server := &http.Server{
		Addr:              port,
		Handler:           httpx.Logger(time.Now, httpx.CORS(clientURL, mux)),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	log.Printf("Server running at http://localhost%s", port)
	log.Printf("CORS enabled for: %s", clientURL)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func envOr(name string, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func serveClient(mux *http.ServeMux, site *handlers.Site, clientDir string) {
	mux.Handle("GET /src/", http.StripPrefix("/src", httpx.FileServer(filepath.Join(clientDir, "src"))))

	servePage := site.ServePage(filepath.Join(clientDir, "index.html"))

	// Everything no other route handled: a JSON 404 under /api and, on other routes,
	// index.html with the page's metadata (or a 404)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			httpx.Error(w, http.StatusNotFound, "Route not found")
			return
		}

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		servePage(w, r)
	})

	log.Printf("Serving client from: %s", clientDir)
}
