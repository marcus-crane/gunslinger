package db

import (
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/marcus-crane/gunslinger/models"
)

func TestSqliteStore_GetRecent(t *testing.T) {
	t.Parallel()

	p := testSqliteStore(t)
	insertItems(t, p,
		models.MediaItem{CreatedAt: 1, Title: "bleh"},
		models.MediaItem{CreatedAt: 2, Title: "blah"},
	)

	want := []models.ComboDBMediaItem{
		{
			ID:        "2",
			OccuredAt: 2,
			Title:     "blah",
		},
		{
			ID:        "1",
			OccuredAt: 1,
			Title:     "bleh",
		},
	}
	got, err := p.GetRecent()
	if err != nil {
		t.Fatal(err)
	}
	if !cmp.Equal(want, got) {
		t.Error(cmp.Diff(want, got))
	}
}

func TestSqliteStore_GetNewest(t *testing.T) {
	t.Parallel()

	p := testSqliteStore(t)
	insertItems(t, p,
		models.MediaItem{CreatedAt: 1, Title: "bleh"},
		models.MediaItem{CreatedAt: 2, Title: "blah"},
	)

	want := models.ComboDBMediaItem{
		ID:        "2",
		OccuredAt: 2,
		Title:     "blah",
	}
	got, err := p.GetNewest()
	if err != nil {
		t.Fatal(err)
	}
	if !cmp.Equal(want, got) {
		t.Error(cmp.Diff(want, got))
	}
}

func testSqliteStore(t *testing.T) Store {
	t.Helper()

	store, err := NewSqliteStore(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	db := store.(*SqliteStore).DB
	t.Cleanup(func() {
		db.Close()
	})

	// No migration in this repo creates db_media_items, so the test creates a minimal version of it.
	createTable := `
	CREATE TABLE db_media_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		created_at INTEGER,
		title TEXT,
		subtitle TEXT,
		category TEXT,
		is_active BOOLEAN,
		duration_ms INTEGER,
		source TEXT,
		image TEXT,
		dominant_colours TEXT
	)`
	if _, err := db.Exec(createTable); err != nil {
		t.Fatal(err)
	}
	return store
}

func insertItems(t *testing.T, store Store, items ...models.MediaItem) {
	t.Helper()

	for _, item := range items {
		if err := store.Insert(item); err != nil {
			t.Fatal(err)
		}
	}
}
