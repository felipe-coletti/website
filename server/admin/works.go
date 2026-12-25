package admin

import (
	"database/sql"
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

// Publicado sem data vira "publicado agora"; uma data futura agenda a publicação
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

// Diferente da API pública, lista tudo: rascunhos e agendados também
func (a *App) listWorks(w http.ResponseWriter, r *http.Request) {
	works, err := queries.AllWorks(r.Context(), a.db)
	if err != nil {
		log.Printf("Failed to fetch projects: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Failed to fetch projects")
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

	// O slug fica de fora: o banco gera o ID de 6 caracteres
	var id int
	err := a.db.QueryRowContext(r.Context(),
		"INSERT INTO works (title, content, is_published, published_at) VALUES ($1, $2, $3, $4) RETURNING id",
		input.Title, input.Content, input.IsPublished, input.PublishedAt,
	).Scan(&id)

	if err != nil {
		log.Printf("Failed to create project: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Failed to create project")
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

	a.execOnWork(w, r, id, "Failed to update project",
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
		log.Printf("Failed to delete project: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Failed to delete project")
		return
	}

	if !changedWork(w, result) {
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Recebe a imagem (campo "file"), gera as variantes, envia ao R2 e salva a referência no projeto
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

	a.execOnWork(w, r, id, "Failed to save the cover", "UPDATE works SET cover = $2 WHERE id = $1", ref)
}

// Só desvincula a capa: os arquivos ficam no storage (as URLs são imutáveis e podem estar em cache)
func (a *App) removeCover(w http.ResponseWriter, r *http.Request) {
	if id, ok := workID(w, r); ok {
		a.execOnWork(w, r, id, "Failed to remove the cover", "UPDATE works SET cover = NULL WHERE id = $1")
	}
}

// Executa um UPDATE no projeto ($1 = id) e responde com o projeto atualizado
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
		httpx.Error(w, http.StatusNotFound, "Project not found")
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
		httpx.Error(w, http.StatusNotFound, "Project not found")
		return
	}

	log.Printf("Failed to fetch project: %v", err)
	httpx.Error(w, http.StatusInternalServerError, "Failed to fetch project")
}

// changedWork responde 404 quando nenhum projeto foi alterado (id inexistente)
func changedWork(w http.ResponseWriter, result sql.Result) bool {
	affected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Failed to count changed projects: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Internal server error")
		return false
	}

	if affected == 0 {
		httpx.Error(w, http.StatusNotFound, "Project not found")
		return false
	}

	return true
}
