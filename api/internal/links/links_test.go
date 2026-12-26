package links

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestNormalize(t *testing.T) {
	ok := Link{Group: "Casa", Name: " Proxmox ", URL: "https://proxmox.example"}
	got, err := Normalize([]Link{ok})
	if err != nil || got[0].Name != "Proxmox" || got[0].ID == "" {
		t.Fatalf("got %+v, %v", got, err)
	}
	for name, bad := range map[string]Link{
		"no name":    {Group: "Casa"},
		"bad group":  {Group: "x", Name: "a"},
		"bad source": {Group: "Casa", Name: "a", Source: "x"},
		"js url":     {Group: "Casa", Name: "a", URL: "javascript:alert(1)"},
	} {
		if _, err := Normalize([]Link{bad}); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	dup := Link{ID: "a", Group: "Casa", Name: "a"}
	if _, err := Normalize([]Link{dup, dup}); !errors.Is(err, ErrInvalid) {
		t.Errorf("duplicate id: err = %v", err)
	}
}

// Runs against a real database when STARTPAGE_TEST_DATABASE_URL is set.
func TestPostgres(t *testing.T) {
	dsn := os.Getenv("STARTPAGE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("STARTPAGE_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "DROP TABLE IF EXISTS links, links_revision"); err != nil {
		t.Fatal(err)
	}
	repo, err := NewPostgres(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	seed := t.TempDir() + "/seed.json"
	if err := os.WriteFile(seed, []byte(`[{"id":"a","group":"Casa","name":"A"},{"id":"b","group":"VPS","name":"B"}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Seed(ctx, repo, seed); err != nil {
		t.Fatal(err)
	}
	list, err := repo.Get(ctx)
	if err != nil || list.Revision != 1 || len(list.Links) != 2 {
		t.Fatalf("after seed: %+v, %v", list, err)
	}
	reordered := []Link{list.Links[1], list.Links[0]}
	if _, err := repo.Replace(ctx, 1, reordered); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Replace(ctx, 1, nil); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale write: %v", err)
	}
	if _, err := repo.Replace(ctx, 2, []Link{}); err != nil {
		t.Fatal(err)
	}
	if err := Seed(ctx, repo, seed); err != nil {
		t.Fatal(err)
	}
	if list, _ = repo.Get(ctx); len(list.Links) != 0 {
		t.Fatalf("an emptied list was seeded again: %+v", list)
	}
}
