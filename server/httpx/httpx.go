// Pacote httpx reúne o pouco que o servidor precisa além de net/http:
// respostas JSON, log de requisições, recuperação de panics e CORS.
package httpx

import (
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func JSON(w http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		log.Printf("Failed to encode JSON: %v", err)
		status = http.StatusInternalServerError
		body = []byte(`{"error":"Internal server error"}`)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	w.Write(body)
}

func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, map[string]string{"error": message})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(body []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(body)
}

// Logger registra cada requisição e responde 500 se um handler entrar em panic
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}

		defer func() {
			if err := recover(); err != nil {
				if err == http.ErrAbortHandler {
					panic(err)
				}
				log.Printf("Panic serving %s %s: %v", r.Method, r.URL.Path, err)
				if rec.status == 0 {
					Error(rec, http.StatusInternalServerError, "Internal server error")
				}
			}

			log.Printf("%3d | %10v | %-7s %s", rec.status, time.Since(start).Round(time.Microsecond), r.Method, r.URL.RequestURI())
		}()

		next.ServeHTTP(rec, r)
	})
}

// CORS libera a origem do client quando ele é servido de outro endereço (desenvolvimento).
// Requisições da própria origem passam direto: o navegador envia Origin até em scripts de módulo
// do mesmo site. Outras origens não recebem cabeçalhos CORS, então o navegador bloqueia a leitura.
func CORS(allowedOrigin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		h := w.Header()

		if origin != "" {
			h.Add("Vary", "Origin")
		}

		if origin == "" || sameOrigin(origin, r.Host) {
			next.ServeHTTP(w, r)
			return
		}

		preflight := r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""

		if origin != allowedOrigin {
			if preflight {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
			return
		}

		h.Set("Access-Control-Allow-Origin", origin)
		h.Set("Access-Control-Allow-Credentials", "true")

		if preflight {
			h.Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Origin,Content-Type,Accept")
			h.Set("Access-Control-Max-Age", "43200")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Compara só o host: atrás de um proxy com HTTPS, o servidor recebe http, mas o Origin é https
func sameOrigin(origin, host string) bool {
	_, originHost, ok := strings.Cut(origin, "://")
	return ok && strings.EqualFold(originHost, host)
}

// FileServer serve os arquivos de dir sem listar o conteúdo dos diretórios
func FileServer(dir string) http.Handler {
	return http.FileServerFS(noListing{os.DirFS(dir)})
}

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

// DecodeJSON lê o corpo JSON da requisição (até 1 MB)
func DecodeJSON(w http.ResponseWriter, r *http.Request, value any) error {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(value)
}
