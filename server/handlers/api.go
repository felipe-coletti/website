package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"website-backend/config"
	"website-backend/httpx"
	"website-backend/models"

	"github.com/jackc/pgx/v5"
)

// Posts e projetos têm a mesma estrutura, cada um com sua tabela de tags
type entryTable struct {
	table      string
	joinTable  string
	foreignKey string
}

var (
	postsTable = entryTable{"posts", "posts_tags", "post_id"}
	worksTable = entryTable{"works", "works_tags", "work_id"}
)

// Colunas na ordem dos campos de models.Post e models.Work, com as tags agregadas em JSON.
// Só o que já foi publicado: marcado como publicado e com a data de publicação já alcançada.
// Rascunhos e publicações agendadas para o futuro ficam de fora.
func (t entryTable) selectPublished() string {
	return `SELECT e.id, e.title, e.slug, COALESCE(e.content, ''), e.is_published, e.created_at, e.published_at,
		COALESCE((
			SELECT json_agg(json_build_object('id', tg.id, 'name', tg.name, 'slug', tg.slug) ORDER BY tg.id)
			FROM ` + t.joinTable + ` j JOIN tags tg ON tg.id = j.tag_id
			WHERE j.` + t.foreignKey + ` = e.id
		), '[]')
		FROM ` + t.table + ` e
		WHERE e.is_published AND e.published_at <= now()`
}

// Filtro de tag. Se existir uma tag com exatamente esse slug, só ela vale (links de tag e buscas completas);
// senão, valem as tags cujo slug contém o trecho digitado (ex: "web-comp" encontra web-components).
func (t entryTable) taggedWith() string {
	return ` AND e.id IN (SELECT ` + t.foreignKey + ` FROM ` + t.joinTable + ` WHERE tag_id IN (
		SELECT id FROM tags WHERE CASE WHEN EXISTS (SELECT 1 FROM tags WHERE slug = $1) THEN slug = $1 ELSE slug LIKE $2 END))`
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

func listPublished[T any](ctx context.Context, t entryTable, tag string) ([]T, error) {
	sql := t.selectPublished()
	var args []any

	if tag = strings.ToLower(strings.TrimSpace(tag)); tag != "" {
		sql += t.taggedWith()
		args = append(args, tag, "%"+likeEscaper.Replace(tag)+"%")
	}

	return queryAll[T](ctx, sql+" ORDER BY e.published_at DESC", args...)
}

func getPublished[T any](ctx context.Context, t entryTable, slug string) (T, error) {
	return queryOne[T](ctx, t.selectPublished()+" AND e.slug = $1", slug)
}

func queryAll[T any](ctx context.Context, sql string, args ...any) ([]T, error) {
	rows, _ := config.DB.Query(ctx, sql, args...)
	return pgx.CollectRows(rows, pgx.RowToStructByPos[T])
}

func queryOne[T any](ctx context.Context, sql string, args ...any) (T, error) {
	rows, _ := config.DB.Query(ctx, sql, args...)
	return pgx.CollectOneRow(rows, pgx.RowToStructByPos[T])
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
	tags, err := queryAll[models.Tag](r.Context(), "SELECT id, name, slug FROM tags ORDER BY id")
	writeList(w, tags, err, "Failed to fetch tags")
}

func GetTagBySlug(w http.ResponseWriter, r *http.Request) {
	tag, err := queryOne[models.Tag](r.Context(), "SELECT id, name, slug FROM tags WHERE slug = $1", r.PathValue("slug"))
	writeOne(w, tag, err, "Tag not found")
}

func GetPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := listPublished[models.Post](r.Context(), postsTable, r.URL.Query().Get("tag"))
	writeList(w, posts, err, "Failed to fetch posts")
}

func GetPostBySlug(w http.ResponseWriter, r *http.Request) {
	post, err := getPublished[models.Post](r.Context(), postsTable, r.PathValue("slug"))
	writeOne(w, post, err, "Post not found")
}

func GetWorks(w http.ResponseWriter, r *http.Request) {
	works, err := listPublished[models.Work](r.Context(), worksTable, r.URL.Query().Get("tag"))
	writeList(w, works, err, "Failed to fetch projects")
}

func GetWorkBySlug(w http.ResponseWriter, r *http.Request) {
	work, err := getPublished[models.Work](r.Context(), worksTable, r.PathValue("slug"))
	writeOne(w, work, err, "Project not found")
}

func GetContentByKey(w http.ResponseWriter, r *http.Request) {
	content, err := queryOne[models.SiteContent](r.Context(), "SELECT key, value, updated_at FROM site_content WHERE key = $1", r.PathValue("key"))
	writeOne(w, content, err, "Content not found")
}

func GetAbout(w http.ResponseWriter, r *http.Request) {
	about, err := queryOne[models.About](r.Context(), "SELECT title, content, updated_at FROM about WHERE id = 1")
	writeOne(w, about, err, "About not found")
}

func GetContactLinks(w http.ResponseWriter, r *http.Request) {
	links, err := queryAll[models.ContactLink](r.Context(), "SELECT id, type, label, url, position FROM contact_links ORDER BY position, id")
	writeList(w, links, err, "Failed to fetch contact links")
}
