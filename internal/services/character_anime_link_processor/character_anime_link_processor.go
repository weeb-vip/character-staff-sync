package character_anime_link_processor

import (
	"context"
	"time"

	"github.com/ThatCatDev/ep/v2/event"
	"github.com/weeb-vip/character-staff-sync/internal/db"
	"github.com/weeb-vip/character-staff-sync/internal/db/repositories/anime_character_anime_link"
	"github.com/weeb-vip/character-staff-sync/internal/logger"
	"go.uber.org/zap"
)

type Options struct {
	NoErrorOnDelete bool
}

// CharacterAnimeLinkProcessor applies anime_character_anime_link change events
// to the read database.
//
// Modelled on the character/staff link processor, without its producer: a link
// carries no image, so there is nothing to tell image-sync.
type CharacterAnimeLinkProcessor[DM any] interface {
	Process(ctx context.Context, data event.Event[DM, Payload]) (event.Event[DM, Payload], error)
}

type CharacterAnimeLinkProcessorImpl[DM any] struct {
	Repository anime_character_anime_link.AnimeCharacterAnimeLinkRepository
	Options    Options
}

func NewCharacterAnimeLinkProcessor[DM any](opt Options, repo anime_character_anime_link.AnimeCharacterAnimeLinkRepository) CharacterAnimeLinkProcessor[DM] {
	return &CharacterAnimeLinkProcessorImpl[DM]{
		Repository: repo,
		Options:    opt,
	}
}

func (p *CharacterAnimeLinkProcessorImpl[DM]) Process(ctx context.Context, data event.Event[DM, Payload]) (event.Event[DM, Payload], error) {
	log := logger.FromCtx(ctx)

	payload := data.Payload

	switch {
	case payload.After != nil:
		// Create and update are the same write: an upsert keyed on id.
		link := parseToEntity(*payload.After)
		if err := p.Repository.Upsert(link); err != nil {
			// The character (or anime) this link points at has not arrived yet.
			// Debezium gives no ordering guarantee across tables, and retrying
			// cannot help: the parent arrives on its own subject. Drop the event
			// rather than block the consumer -- the link comes back with the next
			// update or snapshot.
			if db.IsForeignKeyViolation(err) {
				log.Warn("skipping link whose character or anime is not present",
					zap.String("character_id", link.CharacterID),
					zap.String("anime_id", link.AnimeID),
					zap.String("link_id", link.ID))
				return data, nil
			}
			return data, err
		}
	case payload.Before != nil:
		link := parseToEntity(*payload.Before)
		if err := p.Repository.Delete(link); err != nil {
			if p.Options.NoErrorOnDelete {
				log.Warn("WARN: error deleting from db:", zap.Error(err))
				return data, nil
			}
			return data, err
		}
	default:
		// A tombstone, or a message with no row image at all.
		log.Warn("WARN: payload has neither before nor after, skipping")
	}

	return data, nil
}

func parseToEntity(data Schema) *anime_character_anime_link.AnimeCharacterAnimeLink {
	return &anime_character_anime_link.AnimeCharacterAnimeLink{
		ID:            data.ID,
		AnimeID:       ptrToString(data.AnimeID),
		CharacterID:   ptrToString(data.CharacterID),
		CharacterName: ptrToString(data.CharacterName),
		Role:          ptrToString(data.Role),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
}

func ptrToString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
