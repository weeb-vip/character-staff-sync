package character_anime_link_processor_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/ThatCatDev/ep/v2/event"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/weeb-vip/character-staff-sync/internal/db/repositories/anime_character_anime_link"
	"github.com/weeb-vip/character-staff-sync/internal/services/character_anime_link_processor"
)

type fakeRepo struct {
	upserted  []*anime_character_anime_link.AnimeCharacterAnimeLink
	deleted   []*anime_character_anime_link.AnimeCharacterAnimeLink
	upsertErr error
	deleteErr error
}

func (r *fakeRepo) Upsert(link *anime_character_anime_link.AnimeCharacterAnimeLink) error {
	r.upserted = append(r.upserted, link)
	return r.upsertErr
}

func (r *fakeRepo) Delete(link *anime_character_anime_link.AnimeCharacterAnimeLink) error {
	r.deleted = append(r.deleted, link)
	return r.deleteErr
}

func strPtr(s string) *string { return &s }

func row(id string) *character_anime_link_processor.Schema {
	return &character_anime_link_processor.Schema{
		ID:            id,
		AnimeID:       strPtr("anime-1"),
		CharacterID:   strPtr("char-1"),
		CharacterName: strPtr("Alucard"),
		Role:          strPtr("Main"),
	}
}

func process(t *testing.T, opt character_anime_link_processor.Options, repo *fakeRepo, payload character_anime_link_processor.Payload) error {
	t.Helper()
	p := character_anime_link_processor.NewCharacterAnimeLinkProcessor[struct{}](opt, repo)
	_, err := p.Process(context.Background(), event.Event[struct{}, character_anime_link_processor.Payload]{Payload: payload})
	return err
}

func TestCreateUpsertsLink(t *testing.T) {
	repo := &fakeRepo{}
	if err := process(t, character_anime_link_processor.Options{}, repo, character_anime_link_processor.Payload{After: row("link-1")}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repo.upserted) != 1 || len(repo.deleted) != 0 {
		t.Fatalf("want 1 upsert and 0 deletes, got %d and %d", len(repo.upserted), len(repo.deleted))
	}
	got := repo.upserted[0]
	if got.ID != "link-1" || got.AnimeID != "anime-1" || got.CharacterID != "char-1" || got.CharacterName != "Alucard" || got.Role != "Main" {
		t.Fatalf("unexpected entity: %+v", got)
	}
}

func TestUpdateUpsertsAfterImage(t *testing.T) {
	repo := &fakeRepo{}
	after := row("link-1")
	after.Role = strPtr("Supporting")
	if err := process(t, character_anime_link_processor.Options{}, repo, character_anime_link_processor.Payload{Before: row("link-1"), After: after}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repo.upserted) != 1 || len(repo.deleted) != 0 {
		t.Fatalf("want 1 upsert and 0 deletes, got %d and %d", len(repo.upserted), len(repo.deleted))
	}
	if repo.upserted[0].Role != "Supporting" {
		t.Fatalf("want the after image's role, got %q", repo.upserted[0].Role)
	}
}

func TestDeleteDeletesByBeforeImage(t *testing.T) {
	repo := &fakeRepo{}
	// With the default replica identity a delete's before image has only the key.
	before := &character_anime_link_processor.Schema{ID: "link-1"}
	if err := process(t, character_anime_link_processor.Options{}, repo, character_anime_link_processor.Payload{Before: before}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repo.deleted) != 1 || len(repo.upserted) != 0 {
		t.Fatalf("want 1 delete and 0 upserts, got %d and %d", len(repo.deleted), len(repo.upserted))
	}
	if repo.deleted[0].ID != "link-1" {
		t.Fatalf("deleted wrong id %q", repo.deleted[0].ID)
	}
}

func TestDeleteError(t *testing.T) {
	cases := []struct {
		name    string
		opt     character_anime_link_processor.Options
		wantErr bool
	}{
		{"returned by default", character_anime_link_processor.Options{}, true},
		{"swallowed with NoErrorOnDelete", character_anime_link_processor.Options{NoErrorOnDelete: true}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepo{deleteErr: errors.New("boom")}
			err := process(t, tc.opt, repo, character_anime_link_processor.Payload{Before: row("link-1")})
			if (err != nil) != tc.wantErr {
				t.Fatalf("wantErr=%v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestUpsertForeignKeyViolationIsSkipped(t *testing.T) {
	// Wrapped, as gorm may return it: the check must see through the wrapping.
	repo := &fakeRepo{upsertErr: fmt.Errorf("insert: %w", &pgconn.PgError{Code: "23503"})}
	if err := process(t, character_anime_link_processor.Options{}, repo, character_anime_link_processor.Payload{After: row("link-1")}); err != nil {
		t.Fatalf("a missing parent should be skipped, got %v", err)
	}
}

func TestUpsertOtherErrorIsReturned(t *testing.T) {
	// Returned so the retry middleware can retry it and, eventually, dead-letter it.
	repo := &fakeRepo{upsertErr: &pgconn.PgError{Code: "08006"}}
	if err := process(t, character_anime_link_processor.Options{}, repo, character_anime_link_processor.Payload{After: row("link-1")}); err == nil {
		t.Fatal("want the error returned")
	}
}

func TestEmptyPayloadIsANoOp(t *testing.T) {
	repo := &fakeRepo{}
	if err := process(t, character_anime_link_processor.Options{}, repo, character_anime_link_processor.Payload{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repo.upserted)+len(repo.deleted) != 0 {
		t.Fatal("want no writes")
	}
}

// The payload as the NATS transform middleware decodes it from Debezium.
func TestDecodesDebeziumPayload(t *testing.T) {
	raw := `{
		"before": null,
		"after": {
			"id": "6f1c1d2e-8a3b-4c5d-9e0f-112233445566",
			"anime_id": "anime-1",
			"character_id": "char-1",
			"character_name": "Alucard",
			"role": "Main",
			"created_at": 1787788800000000,
			"updated_at": 1787788800000000
		},
		"source": {"table": "anime_character_anime_link", "lsn": 123},
		"op": "c"
	}`
	var payload character_anime_link_processor.Payload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	repo := &fakeRepo{}
	if err := process(t, character_anime_link_processor.Options{}, repo, payload); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repo.upserted) != 1 || repo.upserted[0].AnimeID != "anime-1" || repo.upserted[0].ID != "6f1c1d2e-8a3b-4c5d-9e0f-112233445566" {
		t.Fatalf("unexpected upserts: %+v", repo.upserted)
	}
}
