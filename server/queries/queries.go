// Pacote queries reúne as consultas usadas pelo site e pelo admin.
package queries

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"website-backend/images"
	"website-backend/models"
)

// Posts e projetos têm a mesma estrutura, cada um com sua tabela de tags
type table struct {
	name       string
	joinTable  string
	foreignKey string
	extra      string // colunas próprias da tabela, entre published_at e as tags
}

var (
	posts = table{"posts", "posts_tags", "post_id", ""}
	works = table{"works", "works_tags", "work_id", ", e.cover"}
)

// Colunas na ordem lida por scanEntry, com as tags agregadas em JSON
func (t table) selectAll() string {
	return `SELECT e.id, e.title, e.slug, COALESCE(e.content, ''), e.is_published, e.created_at, e.published_at` + t.extra + `,
		COALESCE((
			SELECT json_agg(json_build_object('id', tg.id, 'name', tg.name, 'slug', tg.slug) ORDER BY tg.id)
			FROM ` + t.joinTable + ` j JOIN tags tg ON tg.id = j.tag_id
			WHERE j.` + t.foreignKey + ` = e.id
		), '[]')
		FROM ` + t.name + ` e
		WHERE true`
}

// Só o que já foi publicado: marcado como publicado e com a data de publicação já alcançada.
// Rascunhos e publicações agendadas para o futuro ficam de fora.
const published = " AND e.is_published AND e.published_at <= now()"

// Filtro de tag. Se existir uma tag com exatamente esse slug, só ela vale (links de tag e buscas completas);
// senão, valem as tags cujo slug contém o trecho digitado (ex: "web-comp" encontra web-components).
func (t table) taggedWith() string {
	return ` AND e.id IN (SELECT ` + t.foreignKey + ` FROM ` + t.joinTable + ` WHERE tag_id IN (
		SELECT id FROM tags WHERE CASE WHEN EXISTS (SELECT 1 FROM tags WHERE slug = $1) THEN slug = $1 ELSE slug LIKE $2 END))`
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

func (t table) listPublished(tag string) (string, []any) {
	query := t.selectAll() + published
	var args []any

	if tag = strings.ToLower(strings.TrimSpace(tag)); tag != "" {
		query += t.taggedWith()
		args = append(args, tag, "%"+likeEscaper.Replace(tag)+"%")
	}

	return query + " ORDER BY e.published_at DESC", args
}

func PublishedPosts(ctx context.Context, db *sql.DB, tag string) ([]models.Post, error) {
	query, args := posts.listPublished(tag)
	return all(ctx, db, scanPost, query, args...)
}

func PublishedWorks(ctx context.Context, db *sql.DB, tag string) ([]models.Work, error) {
	query, args := works.listPublished(tag)
	return all(ctx, db, scanWork, query, args...)
}

// PublishedPost devolve sql.ErrNoRows quando o post não existe ou não foi publicado
func PublishedPost(ctx context.Context, db *sql.DB, slug string) (models.Post, error) {
	return one(ctx, db, scanPost, posts.selectAll()+published+" AND e.slug = $1", slug)
}

// PublishedWork devolve sql.ErrNoRows quando o projeto não existe ou não foi publicado
func PublishedWork(ctx context.Context, db *sql.DB, slug string) (models.Work, error) {
	return one(ctx, db, scanWork, works.selectAll()+published+" AND e.slug = $1", slug)
}

// Para o admin: tudo, inclusive rascunhos e agendados
func AllWorks(ctx context.Context, db *sql.DB) ([]models.Work, error) {
	return all(ctx, db, scanWork, works.selectAll()+" ORDER BY e.created_at DESC")
}

// WorkByID devolve sql.ErrNoRows quando o projeto não existe
func WorkByID(ctx context.Context, db *sql.DB, id int) (models.Work, error) {
	return one(ctx, db, scanWork, works.selectAll()+" AND e.id = $1", id)
}

func Tags(ctx context.Context, db *sql.DB) ([]models.Tag, error) {
	return all(ctx, db, scanTag, "SELECT id, name, slug FROM tags ORDER BY id")
}

// TagBySlug devolve sql.ErrNoRows quando a tag não existe
func TagBySlug(ctx context.Context, db *sql.DB, slug string) (models.Tag, error) {
	return one(ctx, db, scanTag, "SELECT id, name, slug FROM tags WHERE slug = $1", slug)
}

// ContentByKey devolve sql.ErrNoRows quando a chave não existe
func ContentByKey(ctx context.Context, db *sql.DB, key string) (models.SiteContent, error) {
	return one(ctx, db, func(row scanner) (c models.SiteContent, err error) {
		err = row.Scan(&c.Key, &c.Value, &c.UpdatedAt)
		return c, err
	}, "SELECT key, value, updated_at FROM site_content WHERE key = $1", key)
}

// About devolve sql.ErrNoRows enquanto o texto não foi cadastrado
func About(ctx context.Context, db *sql.DB) (models.About, error) {
	return one(ctx, db, func(row scanner) (a models.About, err error) {
		err = row.Scan(&a.Title, &a.Content, &a.UpdatedAt)
		return a, err
	}, "SELECT title, content, updated_at FROM about WHERE id = 1")
}

func ContactLinks(ctx context.Context, db *sql.DB) ([]models.ContactLink, error) {
	return all(ctx, db, func(row scanner) (l models.ContactLink, err error) {
		err = row.Scan(&l.ID, &l.Type, &l.Label, &l.URL, &l.Position)
		return l, err
	}, "SELECT id, type, label, url, position FROM contact_links ORDER BY position, id")
}

// scanner é o que *sql.Row e *sql.Rows têm em comum
type scanner interface {
	Scan(dest ...any) error
}

func scanTag(row scanner) (t models.Tag, err error) {
	err = row.Scan(&t.ID, &t.Name, &t.Slug)
	return t, err
}

func scanPost(row scanner) (p models.Post, err error) {
	var tags []byte
	if err = row.Scan(&p.ID, &p.Title, &p.Slug, &p.Content, &p.IsPublished, &p.CreatedAt, &p.PublishedAt, &tags); err != nil {
		return p, err
	}
	err = json.Unmarshal(tags, &p.Tags)
	return p, err
}

func scanWork(row scanner) (w models.Work, err error) {
	var tags, cover []byte
	if err = row.Scan(&w.ID, &w.Title, &w.Slug, &w.Content, &w.IsPublished, &w.CreatedAt, &w.PublishedAt, &cover, &tags); err != nil {
		return w, err
	}

	if cover != nil {
		w.CoverRef = &images.Ref{}
		if err = json.Unmarshal(cover, w.CoverRef); err != nil {
			return w, err
		}
	}

	err = json.Unmarshal(tags, &w.Tags)
	return w, err
}

// all devolve uma lista vazia (nunca nil) quando nada é encontrado, para a API responder []
func all[T any](ctx context.Context, db *sql.DB, scan func(scanner) (T, error), query string, args ...any) ([]T, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []T{}
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func one[T any](ctx context.Context, db *sql.DB, scan func(scanner) (T, error), query string, args ...any) (T, error) {
	return scan(db.QueryRowContext(ctx, query, args...))
}
