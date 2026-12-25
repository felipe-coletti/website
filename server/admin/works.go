package admin

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"website-backend/httpx"
	"website-backend/images"
	"website-backend/queries"
)

const maxUploadSize = 20 << 20

type workInput struct {
	Title       string     `json:"title"`
	Content     string     `json:"content"`
	IsPublished bool       `json:"isPublished"`
	PublishedAt *time.Time `json:"publishedAt"`
}

// Published without a date means "published now"; a future date schedules the publication
func (input *workInput) normalize(now time.Time) error {
	input.Title = strings.TrimSpace(input.Title)

	if input.Title == "" {
		return errors.New("Title is required")
	}

	if input.IsPublished && input.PublishedAt == nil {
		input.PublishedAt = &now
	}

	return nil
}

// Unlike the public API, lists everything, drafts and scheduled works included
func (a *App) listWorks(w http.ResponseWriter, r *http.Request) {
	works, err := queries.AllWorks(r.Context(), a.db)
	if err != nil {
		log.Printf("Failed to fetch works: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Failed to fetch works")
		return
	}

	for i := range works {
		works[i].ResolveCover(a.imagesURL)
	}

	httpx.JSON(w, http.StatusOK, works)
}

func (a *App) getWork(w http.ResponseWriter, r *http.Request) {
	if id, ok := workID(w, r); ok {
		a.respondWithWork(w, r, http.StatusOK, id)
	}
}

func (a *App) createWork(w http.ResponseWriter, r *http.Request) {
	var input workInput
	if !a.bindWorkInput(w, r, &input) {
		return
	}

	// The slug is left out: the database generates the 6-character ID
	var id int
	err := a.db.QueryRowContext(r.Context(),
		"INSERT INTO works (title, content, is_published, published_at) VALUES ($1, $2, $3, $4) RETURNING id",
		input.Title, input.Content, input.IsPublished, input.PublishedAt,
	).Scan(&id)

	if err != nil {
		log.Printf("Failed to create work: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Failed to create work")
		return
	}

	a.respondWithWork(w, r, http.StatusCreated, id)
}

func (a *App) updateWork(w http.ResponseWriter, r *http.Request) {
	id, ok := workID(w, r)
	if !ok {
		return
	}

	var input workInput
	if !a.bindWorkInput(w, r, &input) {
		return
	}

	a.execOnWork(w, r, id, "Failed to update work",
		"UPDATE works SET title = $2, content = $3, is_published = $4, published_at = $5 WHERE id = $1",
		input.Title, input.Content, input.IsPublished, input.PublishedAt)
}

func (a *App) deleteWork(w http.ResponseWriter, r *http.Request) {
	id, ok := workID(w, r)
	if !ok {
		return
	}

	result, err := a.db.ExecContext(r.Context(), "DELETE FROM works WHERE id = $1", id)
	if err != nil {
		log.Printf("Failed to delete work: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Failed to delete work")
		return
	}

	if !changedWork(w, result) {
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Receives the image (field "file"), generates the variants, sends them to R2 and saves the reference on the work
func (a *App) uploadCover(w http.ResponseWriter, r *http.Request) {
	if a.storage == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "Image storage is not configured (R2_* variables)")
		return
	}

	id, ok := workID(w, r)
	if !ok {
		return
	}

	if _, err := queries.WorkByID(r.Context(), a.db, id); err != nil {
		writeWorkError(w, err)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	file, _, err := r.FormFile("file")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "Send the image in the 'file' field (max 20 MB)")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "Failed to read the image")
		return
	}

	ref, variants, err := images.Process(data, "works")
	if errors.Is(err, images.ErrTooLarge) {
		httpx.Error(w, http.StatusBadRequest, "Image is too large (max 40 megapixels)")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "Unsupported or invalid image (use JPEG, PNG or GIF)")
		return
	}

	for _, variant := range variants {
		if err := a.storage.Put(r.Context(), variant.Key, variant.Data, variant.ContentType); err != nil {
			log.Printf("Failed to upload %s: %v", variant.Key, err)
			httpx.Error(w, http.StatusBadGateway, "Failed to upload the image to storage")
			return
		}
	}

	// The cover column is JSONB; queries reads it back the same way
	cover, err := json.Marshal(ref)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Failed to save the cover")
		return
	}

	a.execOnWork(w, r, id, "Failed to save the cover", "UPDATE works SET cover = $2 WHERE id = $1", string(cover))
}

// Only unlinks the cover: the files stay in storage (the URLs are immutable and may be cached)
func (a *App) removeCover(w http.ResponseWriter, r *http.Request) {
	if id, ok := workID(w, r); ok {
		a.execOnWork(w, r, id, "Failed to remove the cover", "UPDATE works SET cover = NULL WHERE id = $1")
	}
}

// Runs an UPDATE on the work ($1 = id) and responds with the updated work
func (a *App) execOnWork(w http.ResponseWriter, r *http.Request, id int, message string, query string, args ...any) {
	result, err := a.db.ExecContext(r.Context(), query, append([]any{id}, args...)...)
	if err != nil {
		log.Printf("%s: %v", message, err)
		httpx.Error(w, http.StatusInternalServerError, message)
		return
	}

	if !changedWork(w, result) {
		return
	}

	a.respondWithWork(w, r, http.StatusOK, id)
}

func workID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		httpx.Error(w, http.StatusNotFound, "Work not found")
		return 0, false
	}

	return id, true
}

func (a *App) bindWorkInput(w http.ResponseWriter, r *http.Request, input *workInput) bool {
	if err := httpx.DecodeJSON(w, r, input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Invalid request")
		return false
	}

	if err := input.normalize(a.now()); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return false
	}

	return true
}

func (a *App) respondWithWork(w http.ResponseWriter, r *http.Request, status int, id int) {
	work, err := queries.WorkByID(r.Context(), a.db, id)
	if err != nil {
		writeWorkError(w, err)
		return
	}

	work.ResolveCover(a.imagesURL)
	httpx.JSON(w, status, work)
}

func writeWorkError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "Work not found")
		return
	}

	log.Printf("Failed to fetch work: %v", err)
	httpx.Error(w, http.StatusInternalServerError, "Failed to fetch work")
}

// changedWork responds 404 when no work was changed (unknown id)
func changedWork(w http.ResponseWriter, result sql.Result) bool {
	affected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Failed to count changed works: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Internal server error")
		return false
	}

	if affected == 0 {
		httpx.Error(w, http.StatusNotFound, "Work not found")
		return false
	}

	return true
}
