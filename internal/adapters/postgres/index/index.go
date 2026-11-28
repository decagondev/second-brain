// Package index is a cell's chunk index in Postgres with pgvector (SB-301, the user's
// choice). Each tenant has its own schema, idx_TENANT; an Index value is bound to one
// tenant and refuses any other scope. The prefilter is part of every query (WHERE acl &&
// tokens), never a post-filter.
package index

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// Index is one tenant's index.
type Index struct {
	Pool   *pgxpool.Pool
	Tenant string
	Dim    int // embedding dimensions
	// Languages are the cell's languages (sb-cell(5) languages): a query's keywords are
	// also stemmed in each (SB-6304). Empty is English.
	Languages []string
}

var (
	_ ports.Index     = Index{}
	_ ports.Retriever = Index{}

	tenantName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$`)
)

// ErrOtherTenant is any use with another tenant's name or scope.
var ErrOtherTenant = errors.New("ETENANT: this index serves another tenant")

func (x Index) schema() (string, error) {
	if !tenantName.MatchString(x.Tenant) {
		return "", fmt.Errorf("index: bad tenant %q", x.Tenant)
	}
	return pgx.Identifier{"idx_" + strings.ReplaceAll(x.Tenant, "-", "_")}.Sanitize(), nil
}

func (x Index) own(tenant string) error {
	if tenant != x.Tenant {
		return ErrOtherTenant
	}
	return nil
}

// Migrate creates the vector extension, the tenant's schema and its tables. Idempotent.
func (x Index) Migrate(ctx context.Context) error {
	sc, err := x.schema()
	if err != nil {
		return err
	}
	stmts := []string{
		`CREATE EXTENSION IF NOT EXISTS vector`,
		`CREATE SCHEMA IF NOT EXISTS ` + sc,
		`CREATE TABLE IF NOT EXISTS ` + sc + `.docs (kind text NOT NULL, source_id text NOT NULL, version bigint NOT NULL, PRIMARY KEY (kind, source_id))`,
		`CREATE TABLE IF NOT EXISTS ` + sc + `.chunks (
			id text PRIMARY KEY, tenant text NOT NULL, cite text NOT NULL, kind text NOT NULL, source_id text NOT NULL,
			version bigint NOT NULL, span_start int NOT NULL, span_end int NOT NULL, body text NOT NULL, sha256 text NOT NULL,
			flags text[] NOT NULL DEFAULT '{}', acl text[] NOT NULL DEFAULT '{}', release text NOT NULL DEFAULT '',
			embedding vector(` + strconv.Itoa(x.Dim) + `),
			tsv tsvector GENERATED ALWAYS AS (to_tsvector('simple', body)) STORED)`,
		// Spaces (SB-1005): label, holders and the routing fingerprint; added in place.
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS label text NOT NULL DEFAULT ''`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS spaces text[] NOT NULL DEFAULT '{}'`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS routing text NOT NULL DEFAULT ''`,
		// Barriers (SB-1203): the document's owner at the source.
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS owner text NOT NULL DEFAULT ''`,
		// Search (SB-1701): the title as indexed, and when the index first saw the version.
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS title text NOT NULL DEFAULT ''`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS seen timestamptz`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS location text NOT NULL DEFAULT ''`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS rebuilt boolean NOT NULL DEFAULT false`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS text_sha256 text NOT NULL DEFAULT ''`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS review_by timestamptz`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS section text NOT NULL DEFAULT ''`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS line_start int NOT NULL DEFAULT 0`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS line_end int NOT NULL DEFAULT 0`,
		// Marked as AI (SB-4706): who wrote a note, from its front matter.
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS generated_by text NOT NULL DEFAULT ''`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS approved_by text NOT NULL DEFAULT ''`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS edited boolean NOT NULL DEFAULT false`,
		// Who made it (SB-5204): who asked for an agent's note and who edited it.
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS asked_by text NOT NULL DEFAULT ''`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS edited_by text NOT NULL DEFAULT ''`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS page int NOT NULL DEFAULT 0`,      // SB-5205
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS read_by text NOT NULL DEFAULT ''`, // SB-6101: what a model read
		// Where a chunk sits and its language (SB-6303, SB-6304): the keywords are the header's
		// and the text's, stemmed in the chunk's language, so tsv is written with the row, no
		// longer generated; an older index is converted in place.
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS context text NOT NULL DEFAULT ''`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN IF NOT EXISTS lang text NOT NULL DEFAULT ''`,
		`DO $$ BEGIN IF (SELECT attgenerated FROM pg_attribute WHERE attrelid = '` + sc + `.chunks'::regclass AND attname = 'tsv') = 's' THEN
			ALTER TABLE ` + sc + `.chunks ALTER COLUMN tsv DROP EXPRESSION;
			UPDATE ` + sc + `.chunks SET tsv = to_tsvector('simple', context || ' ' || body);
		END IF; END $$`,
		// A different embedder (SB-1710): the index is derived, so vectors of another size
		// are dropped with their chunks and the column resized; the ingest service resyncs.
		`DO $$ BEGIN IF (SELECT atttypmod FROM pg_attribute WHERE attrelid = '` + sc + `.chunks'::regclass AND attname = 'embedding') <> ` + strconv.Itoa(x.Dim) + ` THEN
			TRUNCATE ` + sc + `.chunks, ` + sc + `.docs;
			ALTER TABLE ` + sc + `.chunks ALTER COLUMN embedding TYPE vector(` + strconv.Itoa(x.Dim) + `);
		END IF; END $$`,
		`CREATE INDEX IF NOT EXISTS chunks_acl ON ` + sc + `.chunks USING gin (acl)`,
		`CREATE INDEX IF NOT EXISTS chunks_tsv ON ` + sc + `.chunks USING gin (tsv)`,
		`CREATE INDEX IF NOT EXISTS chunks_src ON ` + sc + `.chunks (kind, source_id)`,
	}
	for _, s := range stmts {
		if _, err := x.Pool.Exec(ctx, s); err != nil {
			return fmt.Errorf("index: migrate: %w", err)
		}
	}
	return nil
}

// textConfigs are the Postgres text search configurations of the languages a chunk may be
// told to be in (ingest.Languages; SB-6304).
var textConfigs = map[string]string{"en": "english", "de": "german", "fr": "french", "es": "spanish", "it": "italian", "nl": "dutch"}

// TextConfig is the configuration a chunk of language lang is stemmed with: simple for "".
func TextConfig(lang string) string {
	if c, ok := textConfigs[lang]; ok {
		return c
	}
	return "simple"
}

// configs are the stemming configurations a query is also searched with: those of the
// cell's languages (sb-cell(5) languages), English alone when it names none.
func (x Index) configs() []string {
	langs := x.Languages
	if len(langs) == 0 {
		langs = []string{"en"}
	}
	var out []string
	seen := map[string]bool{}
	for _, l := range langs {
		if c, ok := textConfigs[l]; ok && !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

func vec(v []float32) *string {
	if v == nil {
		return nil
	}
	parts := make([]string, len(v))
	for i, f := range v {
		parts[i] = strconv.FormatFloat(float64(f), 'g', -1, 32)
	}
	s := "[" + strings.Join(parts, ",") + "]"
	return &s
}

func (x Index) Indexed(ctx context.Context, tenant string, ref ports.SourceRef) (int, bool, error) {
	if err := x.own(tenant); err != nil {
		return 0, false, err
	}
	sc, err := x.schema()
	if err != nil {
		return 0, false, err
	}
	var v int
	err = x.Pool.QueryRow(ctx, `SELECT version FROM `+sc+`.docs WHERE kind = $1 AND source_id = $2`, ref.Kind, ref.ID).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	return v, err == nil, err
}

// Replace swaps a document's chunks in one transaction.
func (x Index) Replace(ctx context.Context, tenant string, ref ports.SourceRef, version int, chunks []ports.Chunk) error {
	if err := x.own(tenant); err != nil {
		return err
	}
	sc, err := x.schema()
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, x.Pool, func(tx pgx.Tx) error {
		// The same version again keeps the time the index first saw it (SB-1701).
		var first *time.Time
		if err := tx.QueryRow(ctx, `SELECT min(seen) FROM `+sc+`.chunks WHERE kind = $1 AND source_id = $2 AND version = $3`,
			ref.Kind, ref.ID, version).Scan(&first); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM `+sc+`.chunks WHERE kind = $1 AND source_id = $2`, ref.Kind, ref.ID); err != nil {
			return err
		}
		for _, c := range chunks {
			seen := first
			if seen == nil && !c.Seen.IsZero() {
				t := c.Seen.UTC()
				seen = &t
			}
			if c.Tenant != x.Tenant {
				return ErrOtherTenant
			}
			if _, err := tx.Exec(ctx, `INSERT INTO `+sc+`.chunks (id, tenant, cite, kind, source_id, version, span_start, span_end,
				body, sha256, flags, acl, release, embedding, label, spaces, routing, owner, title, seen, location, rebuilt, text_sha256, review_by, section, line_start, line_end, generated_by, approved_by, edited, asked_by, edited_by, page, read_by, context, lang, tsv) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14::vector,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,
				to_tsvector('simple', $35 || ' ' || $9) || to_tsvector($37::regconfig, $35 || ' ' || $9))`,
				c.ID, c.Tenant, c.Cite, c.Kind, c.SourceID, c.Version, c.Start, c.End, c.Text, c.ContentSHA256,
				nonNil(c.Flags), nonNil(c.ACLPrefilter), c.Release, vec(c.Vector), c.Label, nonNil(c.Spaces), c.Routing, c.Owner, c.Title, seen, c.Location, c.Rebuilt, c.TextSHA256, optTime(c.ReviewBy), c.Section, c.Lines[0], c.Lines[1], c.GeneratedBy, c.ApprovedBy, c.Edited, c.AskedBy, c.EditedBy, c.Page, c.ReadBy, c.Context, c.Lang, TextConfig(c.Lang)); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `INSERT INTO `+sc+`.docs (kind, source_id, version) VALUES ($1,$2,$3)
			ON CONFLICT (kind, source_id) DO UPDATE SET version = EXCLUDED.version`, ref.Kind, ref.ID, version)
		return err
	})
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func (x Index) Delete(ctx context.Context, tenant string, ref ports.SourceRef) error {
	if err := x.own(tenant); err != nil {
		return err
	}
	sc, err := x.schema()
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, x.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM `+sc+`.chunks WHERE kind = $1 AND source_id = $2`, ref.Kind, ref.ID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM `+sc+`.docs WHERE kind = $1 AND source_id = $2`, ref.Kind, ref.ID)
		return err
	})
}

const cols = `id, tenant, cite, kind, source_id, version, span_start, span_end, body, sha256, flags, acl, release, label, spaces, routing, owner, title, seen, location, rebuilt, text_sha256, review_by, section, line_start, line_end, generated_by, approved_by, edited, asked_by, edited_by, page, read_by`

// optTime is t, or NULL for the zero time.
func optTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}

func scan(rows pgx.Rows) (ports.Chunk, error) {
	var c ports.Chunk
	var seen, reviewBy *time.Time
	err := rows.Scan(&c.ID, &c.Tenant, &c.Cite, &c.Kind, &c.SourceID, &c.Version, &c.Start, &c.End, &c.Text,
		&c.ContentSHA256, &c.Flags, &c.ACLPrefilter, &c.Release, &c.Label, &c.Spaces, &c.Routing, &c.Owner, &c.Title, &seen, &c.Location, &c.Rebuilt, &c.TextSHA256, &reviewBy, &c.Section, &c.Lines[0], &c.Lines[1], &c.GeneratedBy, &c.ApprovedBy, &c.Edited, &c.AskedBy, &c.EditedBy, &c.Page, &c.ReadBy)
	if seen != nil {
		c.Seen = seen.UTC()
	}
	if reviewBy != nil {
		c.ReviewBy = reviewBy.UTC()
	}
	if len(c.Flags) == 0 {
		c.Flags = nil
	}
	if len(c.Spaces) == 0 {
		c.Spaces = nil
	}
	return c, err
}

func (x Index) All(ctx context.Context, tenant string) ([]ports.Chunk, error) {
	if err := x.own(tenant); err != nil {
		return nil, err
	}
	sc, err := x.schema()
	if err != nil {
		return nil, err
	}
	rows, err := x.Pool.Query(ctx, `SELECT `+cols+` FROM `+sc+`.chunks ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ports.Chunk
	for rows.Next() {
		c, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Drop empties the tenant's index (the rebuild drill, LAW-13).
func (x Index) Drop(ctx context.Context, tenant string) error {
	if err := x.own(tenant); err != nil {
		return err
	}
	sc, err := x.schema()
	if err != nil {
		return err
	}
	_, err = x.Pool.Exec(ctx, `TRUNCATE `+sc+`.chunks, `+sc+`.docs`)
	return err
}

// Search ranks by cosine distance and by full-text rank, each with the prefilter in the
// WHERE clause, and returns the union with both ranks.
func (x Index) Search(ctx context.Context, s tenancy.Scope, tokens []string, q ports.Query) ([]ports.Candidate, error) {
	if err := s.Check(); err != nil {
		return nil, err
	}
	if err := x.own(s.Tenant()); err != nil {
		return nil, err
	}
	sc, err := x.schema()
	if err != nil {
		return nil, err
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 50
	}
	byID := map[string]*ports.Candidate{}
	var order []string
	collect := func(sql string, args []any, setRank func(*ports.Candidate, int)) error {
		rows, err := x.Pool.Query(ctx, sql, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		rank := 0
		for rows.Next() {
			c, err := scan(rows)
			if err != nil {
				return err
			}
			rank++
			cand, ok := byID[c.ID]
			if !ok {
				cand = &ports.Candidate{Chunk: c}
				byID[c.ID] = cand
				order = append(order, c.ID)
			}
			setRank(cand, rank)
		}
		return rows.Err()
	}
	if q.Vector != nil {
		if err := collect(`SELECT `+cols+` FROM `+sc+`.chunks WHERE tenant = $1 AND acl && $2 AND embedding IS NOT NULL
			ORDER BY embedding <=> $3::vector, id LIMIT $4`, []any{x.Tenant, tokens, vec(q.Vector), limit},
			func(c *ports.Candidate, r int) { c.VectorRank = r }); err != nil {
			return nil, err
		}
	}
	if strings.TrimSpace(q.Text) != "" {
		// The query, or any of its glossary meanings as a phrase (SB-2203); placeholders only.
		// Each is also stemmed in every language the cell names (SB-6304), so a stemmed
		// chunk matches a query worded another way; 'simple' keeps exact words matching.
		tsq := "plainto_tsquery('simple', $3)"
		args := []any{x.Tenant, tokens, q.Text, limit}
		if q.Prefix { // SB-6403: typing, so the words so far, the last as a prefix
			if pq := prefixQuery(q.Text); pq != "" {
				args[2] = pq
				tsq = "to_tsquery('simple', $3)"
			}
		}
		configs := x.configs()
		for _, cf := range configs {
			tsq += " || plainto_tsquery('" + cf + "', $3)"
		}
		for _, also := range q.Also {
			args = append(args, also)
			n := strconv.Itoa(len(args))
			tsq += " || phraseto_tsquery('simple', $" + n + ")"
			for _, cf := range configs {
				tsq += " || phraseto_tsquery('" + cf + "', $" + n + ")"
			}
		}
		if err := collect(`SELECT `+cols+` FROM `+sc+`.chunks WHERE tenant = $1 AND acl && $2 AND tsv @@ (`+tsq+`)
			ORDER BY ts_rank(tsv, (`+tsq+`)) DESC, id LIMIT $4`, args,
			func(c *ports.Candidate, r int) { c.KeywordRank = r }); err != nil {
			return nil, err
		}
	}
	if len(q.Exact) > 0 { // SB-6305: the exact lane, every term a placeholder
		args := []any{x.Tenant, tokens, limit}
		var ors []string
		for _, e := range q.Exact {
			args = append(args, "%"+likeEscape(e)+"%")
			n := strconv.Itoa(len(args))
			ors = append(ors, "body ILIKE $"+n+" ESCAPE '\\' OR title ILIKE $"+n+" ESCAPE '\\'")
		}
		if err := collect(`SELECT `+cols+` FROM `+sc+`.chunks WHERE tenant = $1 AND acl && $2 AND (`+strings.Join(ors, " OR ")+`)
			ORDER BY id LIMIT $3`, args,
			func(c *ports.Candidate, r int) { c.ExactRank = r }); err != nil {
			return nil, err
		}
	}
	out := make([]ports.Candidate, 0, len(order))
	for _, id := range order {
		out = append(out, *byID[id])
	}
	return out, nil
}

// prefixQuery is text as a tsquery of its words, the last one a prefix: "travel pol" is
// "travel & pol:*". Only letters and digits survive, so nothing else reaches the parser.
func prefixQuery(text string) string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	if len(words) == 0 {
		return ""
	}
	words[len(words)-1] += ":*"
	return strings.Join(words, " & ")
}

// likeEscape escapes LIKE's wildcards and its escape character in s.
func likeEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

var _ ports.CiteLookup = Index{}

// ChunksOf implements ports.CiteLookup.
func (x Index) ChunksOf(ctx context.Context, tenant string, cites []string) ([]ports.Chunk, error) {
	if err := x.own(tenant); err != nil {
		return nil, err
	}
	sc, err := x.schema()
	if err != nil {
		return nil, err
	}
	rows, err := x.Pool.Query(ctx, `SELECT `+cols+` FROM `+sc+`.chunks WHERE cite = ANY($1) ORDER BY id`, cites)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ports.Chunk
	for rows.Next() {
		c, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

var _ ports.DocLookup = Index{}

func since(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}

// Docs implements ports.DocLookup.
func (x Index) Docs(ctx context.Context, tenant string, q ports.DocQuery) ([]ports.Chunk, error) {
	if err := x.own(tenant); err != nil {
		return nil, err
	}
	sc, err := x.schema()
	if err != nil {
		return nil, err
	}
	var refs, under []string
	for _, r := range q.Refs {
		refs = append(refs, r.Kind+":"+r.ID)
	}
	for _, u := range q.Under {
		under = append(under, u.Kind+":"+u.ID)
	}
	rows, err := x.Pool.Query(ctx, `SELECT `+cols+` FROM `+sc+`.chunks
		WHERE kind || ':' || source_id = ANY($1)
		   OR EXISTS (SELECT 1 FROM unnest($2::text[]) p WHERE starts_with(kind || ':' || location || '/', p))
		   OR (owner <> '' AND owner = ANY($3))
		   OR ($4::timestamptz IS NOT NULL AND seen >= $4 AND NOT rebuilt)
		   OR ($5 <> '' AND $5 = ANY(flags))
		   OR ($6 <> '' AND $6 = ANY(spaces))
		ORDER BY id`, nonNil(refs), nonNil(under), nonNil(q.Owners), since(q.SeenSince), q.Flag, q.Space)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ports.Chunk
	for rows.Next() {
		c, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
