package handlers

import (
	"context"
	"database/sql"
	"errors"
	"html"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"
	"website-backend/queries"
)

const (
	siteTitle          = "Felipe Coletti"
	descriptionMaxSize = 160
)

var (
	titleTag       = regexp.MustCompile(`(?s)<title>.*?</title>`)
	descriptionTag = regexp.MustCompile(`<meta name="description" content="[^"]*">`)
	htmlTag        = regexp.MustCompile(`<[^>]*>`)
	whitespace     = regexp.MustCompile(`\s+`)
)

// Mirrors the route table in client/src/scripts/routes.js
var staticPages = map[string]string{
	"/":        "",
	"/work":    "Work",
	"/blog":    "Blog",
	"/about":   "About",
	"/contact": "Contact",
}

type pageMeta struct {
	status      int
	title       string
	description string
	ogType      string
	image       string
}

// ServePage returns index.html with the route's status and metadata (title, description, Open Graph),
// for search engines and link previews, which don't run the client's JavaScript.
func (s *Site) ServePage(indexFile string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		index, err := os.ReadFile(indexFile)
		if err != nil {
			log.Printf("Failed to read %s: %v", indexFile, err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		meta := s.resolvePage(r.Context(), r.URL.Path, defaultDescription(index))
		page := injectMeta(string(index), meta, absoluteURL(s.SiteURL, r.URL.Path))

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(meta.status)
		io.WriteString(w, page)
	}
}

func (s *Site) resolvePage(ctx context.Context, path string, fallbackDescription string) pageMeta {
	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
	}

	meta := pageMeta{status: http.StatusOK, description: fallbackDescription, ogType: "website"}

	if title, ok := staticPages[path]; ok {
		meta.title = title
		return meta
	}

	if slug, ok := strings.CutPrefix(path, "/blog/"); ok && !strings.Contains(slug, "/") {
		post, err := queries.PublishedPost(ctx, s.DB, slug)
		return detailMeta(meta, err, post.Title, post.Content)
	}

	if slug, ok := strings.CutPrefix(path, "/work/"); ok && !strings.Contains(slug, "/") {
		work, err := queries.PublishedWork(ctx, s.DB, slug)
		meta = detailMeta(meta, err, work.Title, work.Content)

		if meta.status == http.StatusOK {
			meta.image = work.CoverRef.LargestURL(s.ImagesURL)
		}

		return meta
	}

	return notFoundMeta(meta)
}

func detailMeta(meta pageMeta, err error, title string, content string) pageMeta {
	if errors.Is(err, sql.ErrNoRows) {
		return notFoundMeta(meta)
	}

	// Database failure: serve the page with the default metadata and let the client try
	if err != nil {
		log.Printf("Failed to load page metadata: %v", err)
		return meta
	}

	meta.title = title
	meta.ogType = "article"

	if excerpt := excerpt(content); excerpt != "" {
		meta.description = excerpt
	}

	return meta
}

func notFoundMeta(meta pageMeta) pageMeta {
	meta.status = http.StatusNotFound
	meta.title = "Not found"
	return meta
}

func injectMeta(index string, meta pageMeta, url string) string {
	title := siteTitle
	if meta.title != "" {
		title = meta.title + " · " + siteTitle
	}

	ogTitle := siteTitle
	if meta.title != "" {
		ogTitle = meta.title
	}

	escapedTitle := html.EscapeString(title)
	escapedDescription := html.EscapeString(meta.description)

	index = titleTag.ReplaceAllLiteralString(index, "<title>"+escapedTitle+"</title>")
	index = descriptionTag.ReplaceAllLiteralString(index, `<meta name="description" content="`+escapedDescription+`">`)

	tags := []string{
		`<meta property="og:site_name" content="` + siteTitle + `">`,
		`<meta property="og:type" content="` + meta.ogType + `">`,
		`<meta property="og:title" content="` + html.EscapeString(ogTitle) + `">`,
		`<meta property="og:description" content="` + escapedDescription + `">`,
	}

	// With an image, link previews show the cover prominently
	if meta.image != "" {
		tags = append(tags,
			`<meta property="og:image" content="`+html.EscapeString(meta.image)+`">`,
			`<meta name="twitter:card" content="summary_large_image">`,
		)
	} else {
		tags = append(tags, `<meta name="twitter:card" content="summary">`)
	}

	if url != "" && meta.status == http.StatusOK {
		escapedURL := html.EscapeString(url)
		tags = append(tags,
			`<meta property="og:url" content="`+escapedURL+`">`,
			`<link rel="canonical" href="`+escapedURL+`">`,
		)
	}

	return strings.Replace(index, "</head>", "    "+strings.Join(tags, "\n    ")+"\n</head>", 1)
}

func defaultDescription(index []byte) string {
	match := descriptionTag.Find(index)
	if match == nil {
		return ""
	}

	content := strings.TrimPrefix(string(match), `<meta name="description" content="`)
	return html.UnescapeString(strings.TrimSuffix(content, `">`))
}

// First characters of the content as plain text, cut at the end of a word
func excerpt(content string) string {
	text := html.UnescapeString(htmlTag.ReplaceAllString(content, " "))
	text = strings.TrimSpace(whitespace.ReplaceAllString(text, " "))

	if utf8.RuneCountInString(text) <= descriptionMaxSize {
		return text
	}

	runes := []rune(text)[:descriptionMaxSize]
	cut := string(runes)

	if i := strings.LastIndex(cut, " "); i > 0 {
		cut = cut[:i]
	}

	return strings.TrimRight(cut, " .,;:") + "…"
}

// Without SITE_URL, og:url and canonical are left out
func absoluteURL(siteURL string, path string) string {
	siteURL = strings.TrimRight(siteURL, "/")
	if siteURL == "" {
		return ""
	}

	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
	}

	return siteURL + path
}
