package routes

import (
	"net/http"
	"website-backend/handlers"
)

// Padrões "GET ..." também respondem a HEAD
func SetupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/tags", handlers.GetTags)
	mux.HandleFunc("GET /api/tags/{slug}", handlers.GetTagBySlug)
	mux.HandleFunc("GET /api/posts", handlers.GetPosts)
	mux.HandleFunc("GET /api/posts/{slug}", handlers.GetPostBySlug)
	mux.HandleFunc("GET /api/works", handlers.GetWorks)
	mux.HandleFunc("GET /api/works/{slug}", handlers.GetWorkBySlug)
	mux.HandleFunc("GET /api/content/{key}", handlers.GetContentByKey)
	mux.HandleFunc("GET /api/about", handlers.GetAbout)
	mux.HandleFunc("GET /api/contacts", handlers.GetContactLinks)
}
