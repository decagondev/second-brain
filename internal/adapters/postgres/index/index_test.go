package index

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// open gives a fresh tenant name per test so schemas never collide; skips without a DSN.
func open(t *testing.T, tenant string) Index {
	t.Helper()
	dsn := os.Getenv("SB_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("SB_TEST_POSTGRES_DSN not set")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	x := Index{Pool: pool, Tenant: tenant, Dim: dim}
	if err := x.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	sc, _ := x.schema()
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), "DROP SCHEMA "+sc+" CASCADE") })
	return x
}

func name(prefix string) string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return prefix + "-" + hex.EncodeToString(b)
}

const dim = 8

// embed is a tiny stand-in embedder (adapters may not import sibling adapters).
func embed(text string) []float32 {
	v := make([]float32, dim)
	for _, r := range text {
		v[int(r)%dim]++
	}
	return v
}

func chunk(tenant, id, text string, acl ...string) ports.Chunk {
	return ports.Chunk{ID: id, Tenant: tenant, Cite: "docs:" + id + "@1", Kind: "docs", SourceID: id, Version: 1,
		Text: text, ContentSHA256: "h", ACLPrefilter: acl, Vector: embed(text)}
}

func TestIndexAndSearch(t *testing.T) {
	ctx := context.Background()
	acme := name("acme")
	x := open(t, acme)
	for _, c := range []ports.Chunk{
		chunk(acme, "a", "refund approval limit is five hundred", "ann@acme.example"),
		chunk(acme, "b", "holiday rota for the warehouse", "ann@acme.example"),
		chunk(acme, "c", "refund policy for finance only", "group:finance"),
	} {
		if err := x.Replace(ctx, acme, ports.SourceRef{Kind: "docs", ID: c.SourceID}, 1, []ports.Chunk{c}); err != nil {
			t.Fatal(err)
		}
	}
	s, _ := tenancy.NewIssuer(acme).Issue(acme, "usr_ann", nil)
	got, err := x.Search(ctx, s, []string{"ann@acme.example"}, ports.Query{Text: "refund", Vector: embed("refund limit")})
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]ports.Candidate{}
	for _, c := range got {
		ids[c.Chunk.ID] = c
	}
	if _, leaked := ids["c"]; leaked {
		t.Fatal("prefilter not applied in the query")
	}
	if ids["a"].KeywordRank != 1 || ids["a"].VectorRank == 0 {
		t.Fatalf("ranks: %+v", ids)
	}
	if v, found, _ := x.Indexed(ctx, acme, ports.SourceRef{Kind: "docs", ID: "a"}); !found || v != 1 {
		t.Fatal("indexed version")
	}
	if err := x.Drop(ctx, acme); err != nil {
		t.Fatal(err)
	}
	if all, _ := x.All(ctx, acme); len(all) != 0 {
		t.Fatal("drop left chunks")
	}
}

// A bound index refuses other tenants, by name and by scope.
func TestOtherTenantRefused(t *testing.T) {
	ctx := context.Background()
	acme := name("acme")
	x := open(t, acme)
	beta, _ := tenancy.NewIssuer("beta-freight").Issue("beta-freight", "usr_b", nil)
	if _, err := x.Search(ctx, beta, []string{"anyone"}, ports.Query{Text: "x"}); !errors.Is(err, ErrOtherTenant) {
		t.Fatalf("search: %v", err)
	}
	if err := x.Replace(ctx, "beta-freight", ports.SourceRef{Kind: "docs", ID: "a"}, 1, nil); !errors.Is(err, ErrOtherTenant) {
		t.Fatalf("replace: %v", err)
	}
	c := chunk("beta-freight", "a", "x", "anyone")
	if err := x.Replace(ctx, acme, ports.SourceRef{Kind: "docs", ID: "a"}, 1, []ports.Chunk{c}); !errors.Is(err, ErrOtherTenant) {
		t.Fatalf("foreign chunk: %v", err)
	}
}

// SB-6303, SB-6304: a chunk is found by its header's words, which are never its text; a
// chunk stemmed in its language is found by another form of a word, in English and in
// German; one in no language is still found by its exact words; an index whose tsv was a
// generated column is converted in place, its rows searchable after.
func TestHeadersAndStemming(t *testing.T) {
	ctx := context.Background()
	acme := name("acme")
	x := open(t, acme)
	x.Languages = []string{"en", "de"}
	a := chunk(acme, "a", "it is thirty days from delivery", "ann@acme.example")
	a.Context, a.Lang = "Document: Customer policy\nSection: Refund window", "en"
	b := chunk(acme, "b", "Die Rechnung ist sofort fällig", "ann@acme.example")
	b.Lang = "de"
	c := chunk(acme, "c", "invoices are paid monthly", "ann@acme.example")
	c.Lang = "en"
	d := chunk(acme, "d", "zx81 spectrum", "ann@acme.example")
	for _, ch := range []ports.Chunk{a, b, c, d} {
		if err := x.Replace(ctx, acme, ports.SourceRef{Kind: "docs", ID: ch.SourceID}, 1, []ports.Chunk{ch}); err != nil {
			t.Fatal(err)
		}
	}
	s, _ := tenancy.NewIssuer(acme).Issue(acme, "usr_ann", nil)
	found := func(q string) map[string]bool {
		got, err := x.Search(ctx, s, []string{"ann@acme.example"}, ports.Query{Text: q})
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]bool{}
		for _, c := range got {
			if c.KeywordRank > 0 {
				out[c.Chunk.ID] = true
			}
			if c.Chunk.ID == "a" && c.Chunk.Text != a.Text {
				t.Fatalf("the header came back as text: %q", c.Chunk.Text)
			}
		}
		return out
	}
	for q, want := range map[string]string{"refund window": "a", "Rechnungen": "b", "invoice": "c", "zx81": "d"} {
		if !found(q)[want] {
			t.Errorf("%q didn't find %s", q, want)
		}
	}
	sc, _ := x.schema()
	for _, st := range []string{`ALTER TABLE ` + sc + `.chunks DROP COLUMN tsv`,
		`ALTER TABLE ` + sc + `.chunks ADD COLUMN tsv tsvector GENERATED ALWAYS AS (to_tsvector('simple', body)) STORED`} {
		if _, err := x.Pool.Exec(ctx, st); err != nil {
			t.Fatal(err)
		}
	}
	if err := x.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if !found("refund window")["a"] || !found("zx81")["d"] {
		t.Fatal("the converted index lost its rows' keywords")
	}
}

// SB-6305: the exact lane finds a ticket key and a file name in text or title, ignoring
// case, treats LIKE's wildcards as plain characters, and keeps the prefilter.
func TestExactLane(t *testing.T) {
	ctx := context.Background()
	acme := name("acme")
	x := open(t, acme)
	a := chunk(acme, "a", "ENG-1234 broke the export", "ann@acme.example")
	b := chunk(acme, "b", "see budget_2026.xlsx for the numbers", "ann@acme.example")
	c := chunk(acme, "c", "ENG-1234 restricted notes", "group:finance")
	d := chunk(acme, "d", "budgetX2026 draft", "ann@acme.example")
	for _, ch := range []ports.Chunk{a, b, c, d} {
		if err := x.Replace(ctx, acme, ports.SourceRef{Kind: "docs", ID: ch.SourceID}, 1, []ports.Chunk{ch}); err != nil {
			t.Fatal(err)
		}
	}
	s, _ := tenancy.NewIssuer(acme).Issue(acme, "usr_ann", nil)
	got, err := x.Search(ctx, s, []string{"ann@acme.example"}, ports.Query{Text: "what", Exact: []string{"eng-1234", "budget_2026"}})
	if err != nil {
		t.Fatal(err)
	}
	ex := map[string]bool{}
	for _, c := range got {
		if c.ExactRank > 0 {
			ex[c.Chunk.ID] = true
		}
	}
	if !ex["a"] || !ex["b"] || ex["c"] || ex["d"] {
		t.Fatalf("exact lane: %v", ex)
	}
}

// SB-6403: typing matches the last word as a prefix, and a word with tsquery syntax in it
// is only letters and digits by the time it reaches Postgres.
func TestPrefixWhileTyping(t *testing.T) {
	ctx := context.Background()
	acme := name("acme")
	x := open(t, acme)
	c := chunk(acme, "a", "travel policy for the depot", "ann@acme.example")
	if err := x.Replace(ctx, acme, ports.SourceRef{Kind: "docs", ID: "a"}, 1, []ports.Chunk{c}); err != nil {
		t.Fatal(err)
	}
	s, _ := tenancy.NewIssuer(acme).Issue(acme, "usr_ann", nil)
	for q, want := range map[string]bool{"trav": true, "travel pol": true, "trav') | ('x": true, "zzz": false} {
		got, err := x.Search(ctx, s, []string{"ann@acme.example"}, ports.Query{Text: q, Prefix: true})
		if err != nil {
			t.Fatalf("%q: %v", q, err)
		}
		found := false
		for _, g := range got {
			found = found || (g.Chunk.ID == "a" && g.KeywordRank > 0)
		}
		if found != want && q != "trav') | ('x" {
			t.Errorf("%q: found %v", q, found)
		}
	}
	if prefixQuery("trav') | ('x") != "trav & x:*" {
		t.Fatalf("%q", prefixQuery("trav') | ('x"))
	}
}
