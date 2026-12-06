package repositories_test

// Runs the repositories against a real Postgres, so the GORM mapping is checked
// against SQL rather than assumed: that mal_character_id lands in the column of
// that name, that a nil one is stored as NULL, and that the link upserts update
// in place.
//
// Skipped unless CHARACTER_STAFF_SYNC_TEST_DSN is set, e.g.
//
//	CHARACTER_STAFF_SYNC_TEST_DSN="host=localhost port=5433 user=postgres password=postgres dbname=weeb_test sslmode=disable" go test ./...
//
// Each run works in a throwaway schema, creating the tables with the shape the
// read database's migrations give them (those live in anime-api).

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/weeb-vip/character-staff-sync/internal/db"
	"github.com/weeb-vip/character-staff-sync/internal/db/repositories/anime_character"
	"github.com/weeb-vip/character-staff-sync/internal/db/repositories/anime_character_anime_link"
	"github.com/weeb-vip/character-staff-sync/internal/db/repositories/work_character_link"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const schemaDDL = `
CREATE TABLE anime_character (
	id varchar(36) NOT NULL PRIMARY KEY,
	mal_character_id integer,
	anime_id varchar(36) NOT NULL,
	name varchar(255) NOT NULL,
	role varchar(255) NOT NULL,
	birthday varchar(255), zodiac varchar(255), gender varchar(255), race varchar(255),
	height varchar(255), weight varchar(255), title varchar(255), martial_status varchar(255),
	summary text, image text,
	created_at timestamptz DEFAULT CURRENT_TIMESTAMP NOT NULL,
	updated_at timestamptz DEFAULT CURRENT_TIMESTAMP NOT NULL
);
CREATE UNIQUE INDEX ON anime_character (mal_character_id);
CREATE TABLE anime_character_anime_link (
	id varchar(36) NOT NULL PRIMARY KEY,
	anime_id varchar(36) NOT NULL,
	character_id varchar(36) NOT NULL,
	character_name varchar(255) NOT NULL,
	role varchar(255) NOT NULL,
	created_at timestamptz DEFAULT CURRENT_TIMESTAMP NOT NULL,
	updated_at timestamptz DEFAULT CURRENT_TIMESTAMP NOT NULL
);
CREATE TABLE work_character_link (
	id varchar(36) NOT NULL PRIMARY KEY,
	work_id varchar(36) NOT NULL,
	character_id varchar(36) NOT NULL,
	character_name varchar(255) NOT NULL,
	role varchar(255) NOT NULL,
	created_at timestamptz DEFAULT CURRENT_TIMESTAMP NOT NULL,
	updated_at timestamptz DEFAULT CURRENT_TIMESTAMP NOT NULL
);
`

func openTestDB(t *testing.T) *db.DB {
	t.Helper()
	dsn := os.Getenv("CHARACTER_STAFF_SYNC_TEST_DSN")
	if dsn == "" {
		t.Skip("CHARACTER_STAFF_SYNC_TEST_DSN not set")
	}

	schema := fmt.Sprintf("css_test_%d", time.Now().UnixNano())
	admin, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if err := admin.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		admin.Exec("DROP SCHEMA " + schema + " CASCADE")
		if sqlDB, err := admin.DB(); err == nil {
			sqlDB.Close()
		}
	})

	gdb, err := gorm.Open(postgres.Open(dsn+" search_path="+schema), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := gdb.DB(); err == nil {
			sqlDB.Close()
		}
	})
	if err := gdb.Exec(schemaDDL).Error; err != nil {
		t.Fatalf("create tables: %v", err)
	}
	return &db.DB{DB: gdb}
}

func TestAnimeCharacterMalCharacterID(t *testing.T) {
	database := openTestDB(t)
	repo := anime_character.NewAnimeCharacterRepository(database)

	mal := 3
	for _, c := range []*anime_character.AnimeCharacter{
		{ID: "char-1", MalCharacterID: &mal, AnimeID: "anime-1", Name: "Alucard", Role: "Main"},
		// Two characters without an id must not collide on the unique index.
		{ID: "char-2", AnimeID: "anime-1", Name: "Seras", Role: "Main"},
		{ID: "char-3", AnimeID: "", Name: "Guts", Role: "Main"},
	} {
		if err := repo.Upsert(c); err != nil {
			t.Fatalf("upsert %s: %v", c.ID, err)
		}
	}

	var got *int
	if err := database.DB.Raw("SELECT mal_character_id FROM anime_character WHERE id = 'char-1'").Scan(&got).Error; err != nil {
		t.Fatal(err)
	}
	if got == nil || *got != 3 {
		t.Fatalf("want 3, got %v", got)
	}
	var nulls int64
	database.DB.Raw("SELECT count(*) FROM anime_character WHERE mal_character_id IS NULL").Scan(&nulls)
	if nulls != 2 {
		t.Fatalf("want 2 NULL mal_character_id, got %d", nulls)
	}

	// Re-scrape assigns the id to a row that had none.
	mal2 := 4
	if err := repo.Upsert(&anime_character.AnimeCharacter{ID: "char-2", MalCharacterID: &mal2, AnimeID: "anime-1", Name: "Seras", Role: "Main"}); err != nil {
		t.Fatalf("update: %v", err)
	}
	found, err := repo.FindByID("char-2")
	if err != nil {
		t.Fatal(err)
	}
	if found.MalCharacterID == nil || *found.MalCharacterID != 4 {
		t.Fatalf("want 4, got %v", found.MalCharacterID)
	}
}

func TestAnimeCharacterAnimeLinkRepository(t *testing.T) {
	database := openTestDB(t)
	repo := anime_character_anime_link.NewAnimeCharacterAnimeLinkRepository(database)

	link := &anime_character_anime_link.AnimeCharacterAnimeLink{ID: "link-1", AnimeID: "anime-1", CharacterID: "char-1", CharacterName: "Alucard", Role: "Main"}
	if err := repo.Upsert(link); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := repo.Upsert(&anime_character_anime_link.AnimeCharacterAnimeLink{ID: "link-1", AnimeID: "anime-1", CharacterID: "char-1", CharacterName: "Alucard", Role: "Supporting"}); err != nil {
		t.Fatalf("update: %v", err)
	}
	var role string
	database.DB.Raw("SELECT role FROM anime_character_anime_link WHERE id = 'link-1'").Scan(&role)
	if role != "Supporting" {
		t.Fatalf("want updated role, got %q", role)
	}

	// Deletes arrive with only the key.
	if err := repo.Delete(&anime_character_anime_link.AnimeCharacterAnimeLink{ID: "link-1"}); err != nil {
		t.Fatalf("delete: %v", err)
	}
	var count int64
	database.DB.Raw("SELECT count(*) FROM anime_character_anime_link").Scan(&count)
	if count != 0 {
		t.Fatalf("want 0 rows, got %d", count)
	}
}

func TestWorkCharacterLinkRepository(t *testing.T) {
	database := openTestDB(t)
	repo := work_character_link.NewWorkCharacterLinkRepository(database)

	if err := repo.Upsert(&work_character_link.WorkCharacterLink{ID: "link-1", WorkID: "work-1", CharacterID: "char-1", CharacterName: "Guts", Role: "Main"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := repo.Upsert(&work_character_link.WorkCharacterLink{ID: "link-1", WorkID: "work-1", CharacterID: "char-1", CharacterName: "Guts", Role: "Supporting"}); err != nil {
		t.Fatalf("update: %v", err)
	}
	var role, workID string
	database.DB.Raw("SELECT role FROM work_character_link WHERE id = 'link-1'").Scan(&role)
	database.DB.Raw("SELECT work_id FROM work_character_link WHERE id = 'link-1'").Scan(&workID)
	if role != "Supporting" || workID != "work-1" {
		t.Fatalf("got role %q work_id %q", role, workID)
	}

	if err := repo.Delete(&work_character_link.WorkCharacterLink{ID: "link-1"}); err != nil {
		t.Fatalf("delete: %v", err)
	}
	var count int64
	database.DB.Raw("SELECT count(*) FROM work_character_link").Scan(&count)
	if count != 0 {
		t.Fatalf("want 0 rows, got %d", count)
	}
}
