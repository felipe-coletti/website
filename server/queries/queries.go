// Pacote queries reúne as consultas usadas pelo site e pelo admin.
package queries

import (
	"context"
	"strings"
	"website-backend/config"

	"github.com/jackc/pgx/v5"
)

// Posts e projetos têm a mesma estrutura, cada um com sua tabela de tags
type Table struct {
	name       string
	joinTable  string
	foreignKey string
	extra      string // colunas próprias da tabela, entre published_at e as tags
}

var (
	Posts = Table{"posts", "posts_tags", "post_id", ""}
	Works = Table{"works", "works_tags", "work_id", ", e.cover"}
)

// Colunas na ordem dos campos de models.Post e models.Work, com as tags agregadas em JSON
func (t Table) selectAll() string {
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
func (t Table) taggedWith() string {
	return ` AND e.id IN (SELECT ` + t.foreignKey + ` FROM ` + t.joinTable + ` WHERE tag_id IN (
		SELECT id FROM tags WHERE CASE WHEN EXISTS (SELECT 1 FROM tags WHERE slug = $1) THEN slug = $1 ELSE slug LIKE $2 END))`
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

func ListPublished[T any](ctx context.Context, t Table, tag string) ([]T, error) {
	sql := t.selectAll() + published
	var args []any

	if tag = strings.ToLower(strings.TrimSpace(tag)); tag != "" {
		sql += t.taggedWith()
		args = append(args, tag, "%"+likeEscaper.Replace(tag)+"%")
	}

	return All[T](ctx, sql+" ORDER BY e.published_at DESC", args...)
}

func GetPublished[T any](ctx context.Context, t Table, slug string) (T, error) {
	return One[T](ctx, t.selectAll()+published+" AND e.slug = $1", slug)
}

// Para o admin: tudo, inclusive rascunhos e agendados
func ListAll[T any](ctx context.Context, t Table) ([]T, error) {
	return All[T](ctx, t.selectAll()+" ORDER BY e.created_at DESC")
}

func GetByID[T any](ctx context.Context, t Table, id int) (T, error) {
	return One[T](ctx, t.selectAll()+" AND e.id = $1", id)
}

// Tipos com AfterLoad (ex: models.Work) completam campos derivados depois da leitura
type afterLoader interface{ AfterLoad() }

func All[T any](ctx context.Context, sql string, args ...any) ([]T, error) {
	rows, _ := config.DB.Query(ctx, sql, args...)
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[T])

	for i := range items {
		if l, ok := any(&items[i]).(afterLoader); ok {
			l.AfterLoad()
		}
	}

	return items, err
}

// One devolve pgx.ErrNoRows quando nada é encontrado
func One[T any](ctx context.Context, sql string, args ...any) (T, error) {
	rows, _ := config.DB.Query(ctx, sql, args...)
	item, err := pgx.CollectOneRow(rows, pgx.RowToStructByPos[T])

	if l, ok := any(&item).(afterLoader); ok && err == nil {
		l.AfterLoad()
	}

	return item, err
}
