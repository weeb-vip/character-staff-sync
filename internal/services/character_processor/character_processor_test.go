package character_processor_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/ThatCatDev/ep/v2/event"
	"github.com/weeb-vip/character-staff-sync/internal/db/repositories/anime_character"
	"github.com/weeb-vip/character-staff-sync/internal/services/character_processor"
)

type fakeRepo struct {
	anime_character.AnimeCharacterRepository // FindBy* are not used by the processor
	upserted                                 []*anime_character.AnimeCharacter
	deleted                                  []*anime_character.AnimeCharacter
}

func (r *fakeRepo) Upsert(c *anime_character.AnimeCharacter) error {
	r.upserted = append(r.upserted, c)
	return nil
}

func (r *fakeRepo) Delete(c *anime_character.AnimeCharacter) error {
	r.deleted = append(r.deleted, c)
	return nil
}

func decode(t *testing.T, raw string) character_processor.Payload {
	t.Helper()
	var payload character_processor.Payload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return payload
}

func process(t *testing.T, payload character_processor.Payload) (*fakeRepo, [][]byte) {
	t.Helper()
	repo := &fakeRepo{}
	var produced [][]byte
	producer := func(ctx context.Context, value []byte) error {
		produced = append(produced, value)
		return nil
	}
	p := character_processor.NewCharacterProcessor[struct{}](character_processor.Options{}, repo, producer)
	if _, err := p.Process(context.Background(), event.Event[struct{}, character_processor.Payload]{Payload: payload}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return repo, produced
}

func TestMalCharacterIDIsSynced(t *testing.T) {
	repo, _ := process(t, decode(t, `{
		"before": null,
		"after": {"id": "char-1", "mal_character_id": 3, "anime_id": "anime-1", "name": "Alucard", "role": "Main"}
	}`))
	if len(repo.upserted) != 1 {
		t.Fatalf("want 1 upsert, got %d", len(repo.upserted))
	}
	got := repo.upserted[0].MalCharacterID
	if got == nil || *got != 3 {
		t.Fatalf("want mal_character_id 3, got %v", got)
	}
}

func TestMissingMalCharacterIDStaysNull(t *testing.T) {
	// Not 0: the column is unique, and rows not yet re-scraped would collide.
	for name, raw := range map[string]string{
		"null":   `{"after": {"id": "char-1", "mal_character_id": null, "anime_id": "anime-1", "name": "Alucard", "role": "Main"}}`,
		"absent": `{"after": {"id": "char-1", "anime_id": "anime-1", "name": "Alucard", "role": "Main"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			repo, _ := process(t, decode(t, raw))
			if got := repo.upserted[0].MalCharacterID; got != nil {
				t.Fatalf("want nil, got %d", *got)
			}
		})
	}
}

func TestMalCharacterIDIsSyncedOnUpdate(t *testing.T) {
	// The common case: an existing character gets its id when its anime is re-scraped.
	repo, _ := process(t, decode(t, `{
		"before": {"id": "char-1", "mal_character_id": null, "anime_id": "anime-1", "name": "Alucard", "role": "Main"},
		"after":  {"id": "char-1", "mal_character_id": 3, "anime_id": "anime-1", "name": "Alucard", "role": "Main"}
	}`))
	if got := repo.upserted[0].MalCharacterID; got == nil || *got != 3 {
		t.Fatalf("want mal_character_id 3, got %v", got)
	}
}

func TestNullAnimeIDIsWrittenAsEmpty(t *testing.T) {
	// A character seen only in a manga has no anime. The read database keeps
	// anime_id NOT NULL, so it must arrive as "" rather than fail the insert.
	repo, _ := process(t, decode(t, `{
		"after": {"id": "char-2", "mal_character_id": 7, "anime_id": null, "name": "Guts", "role": "Main"}
	}`))
	got := repo.upserted[0]
	if got.AnimeID != "" {
		t.Fatalf("want empty anime_id, got %q", got.AnimeID)
	}
	if got.MalCharacterID == nil || *got.MalCharacterID != 7 {
		t.Fatalf("want mal_character_id 7, got %v", got.MalCharacterID)
	}
}

func TestDeleteCarriesMalCharacterIDInProducedPayload(t *testing.T) {
	repo, produced := process(t, decode(t, `{
		"before": {"id": "char-1", "mal_character_id": 3, "anime_id": "anime-1", "name": "Alucard", "role": "Main"},
		"after": null
	}`))
	if len(repo.deleted) != 1 || repo.deleted[0].ID != "char-1" {
		t.Fatalf("unexpected deletes: %+v", repo.deleted)
	}
	if len(produced) != 1 {
		t.Fatalf("want 1 produced message, got %d", len(produced))
	}
	var msg character_processor.ProducerPayload
	if err := json.Unmarshal(produced[0], &msg); err != nil {
		t.Fatalf("decode produced: %v", err)
	}
	if msg.Action != character_processor.DeleteAction || msg.Data.MalCharacterID == nil || *msg.Data.MalCharacterID != 3 {
		t.Fatalf("unexpected produced payload: %+v", msg)
	}
}
