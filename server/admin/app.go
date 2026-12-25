package admin

import (
	"database/sql"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"time"
	"website-backend/httpx"
	"website-backend/storage"
)

type App struct {
	db        *sql.DB
	password  passwordHash
	sessions  *sessions
	storage   *storage.Storage
	imagesURL string
	port      string
	now       func() time.Time
}

type Config struct {
	DB           *sql.DB
	PasswordHash string           // gerado por HashPassword
	Storage      *storage.Storage // nil without R2: the admin works, only image uploads are unavailable
	ImagesURL    string           // public domain of the images, to build cover URLs
	Port         string           // the one the server listens on, checked against Host
	Now          func() time.Time // clock for sessions and for publishing without a date
}

func New(c Config) (*App, error) {
	password, err := parsePasswordHash(c.PasswordHash)
	if err != nil {
		return nil, err
	}

	return &App{
		db:        c.DB,
		password:  password,
		sessions:  newSessions(c.Now),
		storage:   c.Storage,
		imagesURL: c.ImagesURL,
		port:      c.Port,
		now:       c.Now,
	}, nil
}

func (a *App) Handler(adminDir string) http.Handler {
	mux := http.NewServeMux()
	private := a.requireSession

	mux.HandleFunc("POST /api/login", a.login)
	mux.HandleFunc("POST /api/logout", a.logout)
	mux.HandleFunc("GET /api/session", private(a.session))
	mux.HandleFunc("GET /api/works", private(a.listWorks))
	mux.HandleFunc("POST /api/works", private(a.createWork))
	mux.HandleFunc("GET /api/works/{id}", private(a.getWork))
	mux.HandleFunc("PUT /api/works/{id}", private(a.updateWork))
	mux.HandleFunc("DELETE /api/works/{id}", private(a.deleteWork))
	mux.HandleFunc("POST /api/works/{id}/cover", private(a.uploadCover))
	mux.HandleFunc("DELETE /api/works/{id}/cover", private(a.removeCover))

	indexFile := filepath.Join(adminDir, "index.html")
	mux.Handle("GET /src/", http.StripPrefix("/src", httpx.FileServer(filepath.Join(adminDir, "src"))))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, indexFile)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		httpx.Error(w, http.StatusNotFound, "Route not found")
	})

	return httpx.Logger(a.localOnly(mux))
}

// Accepts only requests addressed to the local admin itself. Host blocks DNS rebinding
// (an external site pointing its own domain at 127.0.0.1); Origin blocks forms and scripts
// from other sites on the routes that change data.
func (a *App) localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, port, err := net.SplitHostPort(r.Host)

		if err != nil || port != a.port || (host != "127.0.0.1" && host != "localhost") {
			httpx.Error(w, http.StatusForbidden, "Forbidden host")
			return
		}

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			origin := r.Header.Get("Origin")

			if origin != "" && strings.TrimPrefix(origin, "http://") != r.Host {
				httpx.Error(w, http.StatusForbidden, "Forbidden origin")
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}
