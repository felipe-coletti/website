// Package httpx holds the little the server needs beyond net/http:
// JSON responses, request logging, panic recovery and CORS.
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

// JSON writes value as the response body with the given status; if it can't be encoded, it responds 500.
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

// Error responds with {"error": message} and the given status.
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

// Logger logs each request with the duration measured by now, and responds 500 if a handler panics
func Logger(now func() time.Time, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := now()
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

			log.Printf("%3d | %10v | %-7s %s", rec.status, now().Sub(start).Round(time.Microsecond), r.Method, r.URL.RequestURI())
		}()

		next.ServeHTTP(rec, r)
	})
}

// CORS allows the client's origin when it is served from another address (development).
// Same-origin requests pass through: browsers send Origin even on module scripts from the
// same site. Other origins get no CORS headers, so the browser blocks reading the response.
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

// Compares only the host: behind an HTTPS proxy the server receives http, but Origin is https
func sameOrigin(origin, host string) bool {
	_, originHost, ok := strings.Cut(origin, "://")
	return ok && strings.EqualFold(originHost, host)
}

// FileServer serves the files in dir without listing directory contents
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

// DecodeJSON reads the request's JSON body (up to 1 MB)
func DecodeJSON(w http.ResponseWriter, r *http.Request, value any) error {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(value)
}
