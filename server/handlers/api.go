package handlers

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"website-backend/httpx"
	"website-backend/queries"
)

// Site holds what the public handlers use: the database and the configured addresses
type Site struct {
	DB        *sql.DB
	URL       string // public address of the site, used in og:url and the canonical link; empty leaves them out
	ImagesURL string // public domain of the images; empty leaves covers out
}

func writeList[T any](w http.ResponseWriter, list []T, err error, message string) {
	if err != nil {
		log.Printf("%s: %v", message, err)
		httpx.Error(w, http.StatusInternalServerError, message)
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

func writeOne[T any](w http.ResponseWriter, item T, err error, notFound string) {
	if errors.Is(err, sql.ErrNoRows) {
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

// GetTags responds with every tag.
func (s *Site) GetTags(w http.ResponseWriter, r *http.Request) {
	tags, err := queries.Tags(r.Context(), s.DB)
	writeList(w, tags, err, "Failed to fetch tags")
}

// GetTagBySlug responds with the tag in the path, or 404.
func (s *Site) GetTagBySlug(w http.ResponseWriter, r *http.Request) {
	tag, err := queries.TagBySlug(r.Context(), s.DB, r.PathValue("slug"))
	writeOne(w, tag, err, "Tag not found")
}

// GetPosts responds with the published posts, filtered by the tag query parameter when present.
func (s *Site) GetPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := queries.PublishedPosts(r.Context(), s.DB, r.URL.Query().Get("tag"))
	writeList(w, posts, err, "Failed to fetch posts")
}

// GetPostBySlug responds with the published post in the path, or 404.
func (s *Site) GetPostBySlug(w http.ResponseWriter, r *http.Request) {
	post, err := queries.PublishedPost(r.Context(), s.DB, r.PathValue("slug"))
	writeOne(w, post, err, "Post not found")
}

// GetWorks responds with the published works and their covers, filtered by the tag query parameter when present.
func (s *Site) GetWorks(w http.ResponseWriter, r *http.Request) {
	works, err := queries.PublishedWorks(r.Context(), s.DB, r.URL.Query().Get("tag"))
	for i := range works {
		works[i].ResolveCover(s.ImagesURL)
	}
	writeList(w, works, err, "Failed to fetch works")
}

// GetWorkBySlug responds with the published work in the path and its cover, or 404.
func (s *Site) GetWorkBySlug(w http.ResponseWriter, r *http.Request) {
	work, err := queries.PublishedWork(r.Context(), s.DB, r.PathValue("slug"))
	work.ResolveCover(s.ImagesURL)
	writeOne(w, work, err, "Work not found")
}

// GetContentByKey responds with the site text stored under the key in the path, or 404.
func (s *Site) GetContentByKey(w http.ResponseWriter, r *http.Request) {
	content, err := queries.ContentByKey(r.Context(), s.DB, r.PathValue("key"))
	writeOne(w, content, err, "Content not found")
}

// GetAbout responds with the about text, or 404 until it is created.
func (s *Site) GetAbout(w http.ResponseWriter, r *http.Request) {
	about, err := queries.About(r.Context(), s.DB)
	writeOne(w, about, err, "About not found")
}

// GetContacts responds with the contacts in their display order.
func (s *Site) GetContacts(w http.ResponseWriter, r *http.Request) {
	contacts, err := queries.Contacts(r.Context(), s.DB)
	writeList(w, contacts, err, "Failed to fetch contacts")
}
