package work_character_link_processor

import (
	"context"
	"time"

	"github.com/ThatCatDev/ep/v2/event"
	"github.com/weeb-vip/character-staff-sync/internal/db"
	"github.com/weeb-vip/character-staff-sync/internal/db/repositories/work_character_link"
	"github.com/weeb-vip/character-staff-sync/internal/logger"
	"go.uber.org/zap"
)

type Options struct {
	NoErrorOnDelete bool
}

// WorkCharacterLinkProcessor applies work_character_link change events
// to the read database.
//
// Modelled on the character/staff link processor, without its producer: a link
// carries no image, so there is nothing to tell image-sync.
type WorkCharacterLinkProcessor[DM any] interface {
	Process(ctx context.Context, data event.Event[DM, Payload]) (event.Event[DM, Payload], error)
}

type WorkCharacterLinkProcessorImpl[DM any] struct {
	Repository work_character_link.WorkCharacterLinkRepository
	Options    Options
}

func NewWorkCharacterLinkProcessor[DM any](opt Options, repo work_character_link.WorkCharacterLinkRepository) WorkCharacterLinkProcessor[DM] {
	return &WorkCharacterLinkProcessorImpl[DM]{
		Repository: repo,
		Options:    opt,
	}
}

func (p *WorkCharacterLinkProcessorImpl[DM]) Process(ctx context.Context, data event.Event[DM, Payload]) (event.Event[DM, Payload], error) {
	log := logger.FromCtx(ctx)

	payload := data.Payload

	switch {
	case payload.After != nil:
		// Create and update are the same write: an upsert keyed on id.
		link := parseToEntity(*payload.After)
		if err := p.Repository.Upsert(link); err != nil {
			// The character (or work) this link points at has not arrived yet.
			// Debezium gives no ordering guarantee across tables, and retrying
			// cannot help: the parent arrives on its own subject. Drop the event
			// rather than block the consumer -- the link comes back with the next
			// update or snapshot.
			if db.IsForeignKeyViolation(err) {
				log.Warn("skipping link whose character or work is not present",
					zap.String("character_id", link.CharacterID),
					zap.String("work_id", link.WorkID),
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

func parseToEntity(data Schema) *work_character_link.WorkCharacterLink {
	return &work_character_link.WorkCharacterLink{
		ID:            data.ID,
		WorkID:        ptrToString(data.WorkID),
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
