package routes

import (
	"net/http"
	"website-backend/handlers"
)

// SetupRoutes registers the public, read-only API on mux. "GET ..." patterns also answer HEAD.
func SetupRoutes(mux *http.ServeMux, site *handlers.Site) {
	mux.HandleFunc("GET /api/tags", site.GetTags)
	mux.HandleFunc("GET /api/tags/{slug}", site.GetTagBySlug)
	mux.HandleFunc("GET /api/posts", site.GetPosts)
	mux.HandleFunc("GET /api/posts/{slug}", site.GetPostBySlug)
	mux.HandleFunc("GET /api/works", site.GetWorks)
	mux.HandleFunc("GET /api/works/{slug}", site.GetWorkBySlug)
	mux.HandleFunc("GET /api/content/{key}", site.GetContentByKey)
	mux.HandleFunc("GET /api/about", site.GetAbout)
	mux.HandleFunc("GET /api/contacts", site.GetContacts)
}
