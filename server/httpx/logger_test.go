package httpx

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Clock that moves forward a fixed step on each reading, so the logged duration is known
func steppingClock(step time.Duration) func() time.Time {
	current := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	return func() time.Time {
		now := current
		current = current.Add(step)
		return now
	}
}

func captureLog(t *testing.T) *bytes.Buffer {
	var buffer bytes.Buffer
	writer, flags := log.Writer(), log.Flags()
	log.SetOutput(&buffer)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(writer)
		log.SetFlags(flags)
	})
	return &buffer
}

func TestLoggerLogsStatusAndDuration(t *testing.T) {
	output := captureLog(t)
	handler := Logger(steppingClock(1500*time.Microsecond), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/tags?x=1", nil))

	want := "418 |      1.5ms | GET     /api/tags?x=1\n"
	if output.String() != want {
		t.Errorf("log = %q, want %q", output.String(), want)
	}
}

func TestLoggerRespondsInternalServerErrorOnPanic(t *testing.T) {
	output := captureLog(t)
	handler := Logger(steppingClock(time.Millisecond), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httptest.NewRequest("POST", "/api/works", nil))

	if response.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", response.Code)
	}
	if !strings.Contains(output.String(), "Panic serving POST /api/works: boom") {
		t.Errorf("log = %q, want the panic logged", output.String())
	}
}
