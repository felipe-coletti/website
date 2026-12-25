package admin

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
	"time"
	"website-backend/httpx"
)

const (
	sessionCookie = "admin_session"
	sessionTTL    = 8 * time.Hour
)

// In-memory sessions: the admin runs as a single local process, and restarting it only asks for the password again
type sessions struct {
	mu     sync.Mutex
	expiry map[string]time.Time
	now    func() time.Time
}

func newSessions(now func() time.Time) *sessions {
	return &sessions{expiry: map[string]time.Time{}, now: now}
}

func (s *sessions) create() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	token := hex.EncodeToString(buf)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.expiry[token] = s.now().Add(sessionTTL)
	return token, nil
}

func (s *sessions) valid(token string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	expiry, ok := s.expiry[token]
	if ok && s.now().After(expiry) {
		delete(s.expiry, token)
		return false
	}

	return ok
}

func (s *sessions) delete(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.expiry, token)
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Password string `json:"password"`
	}

	if err := httpx.DecodeJSON(w, r, &input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}

	if !a.password.matches(input.Password) {
		httpx.Error(w, http.StatusUnauthorized, "Wrong password")
		return
	}

	token, err := a.sessions.create()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Failed to create session")
		return
	}

	setSessionCookie(w, token, int(sessionTTL.Seconds()))
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		a.sessions.delete(cookie.Value)
	}

	setSessionCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) session(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) requireSession(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)

		if err != nil || !a.sessions.valid(cookie.Value) {
			httpx.Error(w, http.StatusUnauthorized, "Not logged in")
			return
		}

		next(w, r)
	}
}

// HttpOnly: JavaScript can't read the cookie. SameSite=Strict: other sites can't send it.
// No Secure, because the admin runs on http://127.0.0.1.
func setSessionCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}
