package handlers

import (
	"errors"
	"log"
	"net/http"
	"website-backend/httpx"
	"website-backend/models"
	"website-backend/queries"

	"github.com/jackc/pgx/v5"
)

func writeList[T any](w http.ResponseWriter, list []T, err error, message string) {
	if err != nil {
		log.Printf("%s: %v", message, err)
		httpx.Error(w, http.StatusInternalServerError, message)
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

func writeOne[T any](w http.ResponseWriter, item T, err error, notFound string) {
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, notFound)
		return
	}
	if err != nil {
		log.Printf("Database error: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}

func GetTags(w http.ResponseWriter, r *http.Request) {
	tags, err := queries.All[models.Tag](r.Context(), "SELECT id, name, slug FROM tags ORDER BY id")
	writeList(w, tags, err, "Failed to fetch tags")
}

func GetTagBySlug(w http.ResponseWriter, r *http.Request) {
	tag, err := queries.One[models.Tag](r.Context(), "SELECT id, name, slug FROM tags WHERE slug = $1", r.PathValue("slug"))
	writeOne(w, tag, err, "Tag not found")
}

func GetPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := queries.ListPublished[models.Post](r.Context(), queries.Posts, r.URL.Query().Get("tag"))
	writeList(w, posts, err, "Failed to fetch posts")
}

func GetPostBySlug(w http.ResponseWriter, r *http.Request) {
	post, err := queries.GetPublished[models.Post](r.Context(), queries.Posts, r.PathValue("slug"))
	writeOne(w, post, err, "Post not found")
}

func GetWorks(w http.ResponseWriter, r *http.Request) {
	works, err := queries.ListPublished[models.Work](r.Context(), queries.Works, r.URL.Query().Get("tag"))
	writeList(w, works, err, "Failed to fetch projects")
}

func GetWorkBySlug(w http.ResponseWriter, r *http.Request) {
	work, err := queries.GetPublished[models.Work](r.Context(), queries.Works, r.PathValue("slug"))
	writeOne(w, work, err, "Project not found")
}

func GetContentByKey(w http.ResponseWriter, r *http.Request) {
	content, err := queries.One[models.SiteContent](r.Context(), "SELECT key, value, updated_at FROM site_content WHERE key = $1", r.PathValue("key"))
	writeOne(w, content, err, "Content not found")
}

func GetAbout(w http.ResponseWriter, r *http.Request) {
	about, err := queries.One[models.About](r.Context(), "SELECT title, content, updated_at FROM about WHERE id = 1")
	writeOne(w, about, err, "About not found")
}

func GetContactLinks(w http.ResponseWriter, r *http.Request) {
	links, err := queries.All[models.ContactLink](r.Context(), "SELECT id, type, label, url, position FROM contact_links ORDER BY position, id")
	writeList(w, links, err, "Failed to fetch contact links")
}
