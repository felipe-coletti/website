package main

import (
	"io/fs"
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

	config.StartDB()

	clientURL := os.Getenv("CLIENT_URL")
	if clientURL == "" {
		clientURL = "http://localhost:5173"
	}

	mux := http.NewServeMux()
	routes.SetupRoutes(mux)
	serveClient(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if port[0] != ':' {
		port = ":" + port
	}

	server := &http.Server{
		Addr:              port,
		Handler:           httpx.Logger(httpx.CORS(clientURL, mux)),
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

func serveClient(mux *http.ServeMux) {
	clientDir := os.Getenv("CLIENT_DIR")
	if clientDir == "" {
		clientDir = "../client"
	}

	srcDir := filepath.Join(clientDir, "src")
	favicon := filepath.Join(clientDir, "favicon.svg")

	mux.Handle("GET /src/", http.StripPrefix("/src", http.FileServerFS(noListing{os.DirFS(srcDir)})))
	mux.HandleFunc("GET /favicon.svg", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, favicon)
	})

	servePage := handlers.ServePage(filepath.Join(clientDir, "index.html"))

	// Tudo que nenhuma outra rota atendeu: JSON 404 em /api e, nas demais rotas,
	// o index.html com os metadados da página (ou 404)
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

// noListing esconde a listagem de diretórios do http.FileServer
type noListing struct{ fs.FS }

func (n noListing) Open(name string) (fs.File, error) {
	file, err := n.FS.Open(name)
	if err != nil {
		return nil, err
	}

	if info, err := file.Stat(); err == nil && info.IsDir() {
		file.Close()
		return nil, fs.ErrNotExist
	}

	return file, nil
}
