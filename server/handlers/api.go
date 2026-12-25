package handlers

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"website-backend/httpx"
	"website-backend/queries"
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

func GetTags(w http.ResponseWriter, r *http.Request) {
	tags, err := queries.Tags(r.Context())
	writeList(w, tags, err, "Failed to fetch tags")
}

func GetTagBySlug(w http.ResponseWriter, r *http.Request) {
	tag, err := queries.TagBySlug(r.Context(), r.PathValue("slug"))
	writeOne(w, tag, err, "Tag not found")
}

func GetPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := queries.PublishedPosts(r.Context(), r.URL.Query().Get("tag"))
	writeList(w, posts, err, "Failed to fetch posts")
}

func GetPostBySlug(w http.ResponseWriter, r *http.Request) {
	post, err := queries.PublishedPost(r.Context(), r.PathValue("slug"))
	writeOne(w, post, err, "Post not found")
}

func GetWorks(w http.ResponseWriter, r *http.Request) {
	works, err := queries.PublishedWorks(r.Context(), r.URL.Query().Get("tag"))
	writeList(w, works, err, "Failed to fetch projects")
}

func GetWorkBySlug(w http.ResponseWriter, r *http.Request) {
	work, err := queries.PublishedWork(r.Context(), r.PathValue("slug"))
	writeOne(w, work, err, "Project not found")
}

func GetContentByKey(w http.ResponseWriter, r *http.Request) {
	content, err := queries.ContentByKey(r.Context(), r.PathValue("key"))
	writeOne(w, content, err, "Content not found")
}

func GetAbout(w http.ResponseWriter, r *http.Request) {
	about, err := queries.About(r.Context())
	writeOne(w, about, err, "About not found")
}

func GetContactLinks(w http.ResponseWriter, r *http.Request) {
	links, err := queries.ContactLinks(r.Context())
	writeList(w, links, err, "Failed to fetch contact links")
}
