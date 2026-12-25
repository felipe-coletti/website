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
	Storage      *storage.Storage // nil sem R2: o admin funciona, só o upload de imagens fica indisponível
	ImagesURL    string           // domínio público das imagens, para montar as URLs das capas
	Port         string           // o mesmo em que o servidor escuta, conferido no Host
	Now          func() time.Time // relógio das sessões e das publicações sem data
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

// Aceita só requisições endereçadas ao próprio admin local. O Host bloqueia DNS rebinding
// (um site externo apontando o próprio domínio para 127.0.0.1); o Origin bloqueia formulários
// e scripts de outros sites nas rotas que alteram dados.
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
