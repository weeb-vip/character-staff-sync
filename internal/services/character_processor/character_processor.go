package character_processor

import (
	"context"
	"encoding/json"
	"github.com/ThatCatDev/ep/v2/event"
	"github.com/weeb-vip/character-staff-sync/internal/db/repositories/anime_character"
	"github.com/weeb-vip/character-staff-sync/internal/logger"
	"github.com/weeb-vip/character-staff-sync/internal/producer"
	"go.uber.org/zap"
	"time"
)

type Options struct {
	NoErrorOnDelete bool
}

// The driver message type is a parameter because the processor never looks at
// it. Nothing here reads DriverMessage, RawData or Headers -- only Payload,
// which the transform middleware has already filled in. Hard-coding
// *kafka.Message meant this could not be reused over NATS despite none of the
// logic being Kafka-specific.
//
// Producers take the encoded value rather than a driver message for the same
// reason: every call site only ever set Value, so building the transport's
// message belongs in the handler that knows which transport it is.
type CharacterProcessor[DM any] interface {
	Process(ctx context.Context, data event.Event[DM, Payload]) (event.Event[DM, Payload], error)
}

type CharacterProcessorImpl[DM any] struct {
	Repository    anime_character.AnimeCharacterRepository
	Options       Options
	KafkaProducer func(ctx context.Context, value []byte) error
}

func NewCharacterProcessor[DM any](opt Options, repo anime_character.AnimeCharacterRepository, kafkaProducer func(ctx context.Context, value []byte) error) CharacterProcessor[DM] {
	return &CharacterProcessorImpl[DM]{
		Repository:    repo,
		Options:       opt,
		KafkaProducer: kafkaProducer,
	}
}

func (p *CharacterProcessorImpl[DM]) Process(ctx context.Context, data event.Event[DM, Payload]) (event.Event[DM, Payload], error) {
	log := logger.FromCtx(ctx)

	payload := data.Payload

	if payload.Before == nil && payload.After != nil {
		newChar, err := p.parseToEntity(ctx, *payload.After)
		if err != nil {
			return data, err
		}
		if err := p.Repository.Upsert(newChar); err != nil {
			return data, err
		}

		if payload.After.Image != nil {
			imagePayload := producer.ImagePayload{
				Data: producer.ImageSchema{
					ID:   newChar.ID,
					Name: *payload.After.Name,
					URL:  *payload.After.Image,
					Type: producer.DataTypeCharacter,
				},
			}

			payloadBytes, err := json.Marshal(imagePayload)
			if err != nil {
				log.Error("Error marshaling producer payload", zap.Error(err))
				return data, err
			}

			if p.KafkaProducer != nil {
				err = p.KafkaProducer(ctx, payloadBytes)
				if err != nil {
					log.Error("Error sending message to Kafka producer", zap.Error(err))
					return data, err
				}
			}
		}
	}

	if payload.After == nil && payload.Before != nil {
		oldChar, err := p.parseToEntity(ctx, *payload.Before)
		if err != nil {
			return data, err
		}
		if err := p.Repository.Delete(oldChar); err != nil {
			if p.Options.NoErrorOnDelete {
				log.Warn("WARN: error deleting from db:", zap.Error(err))
				return data, nil
			}
			return data, err
		}

		producerPayload := ProducerPayload{
			Action: DeleteAction,
			Data:   payload.Before,
		}

		payloadBytes, err := json.Marshal(producerPayload)
		if err != nil {
			log.Error("Error marshaling producer payload", zap.Error(err))
			return data, err
		}

		if p.KafkaProducer != nil {
			err = p.KafkaProducer(ctx, payloadBytes)
			if err != nil {
				log.Error("Error sending message to Kafka producer", zap.Error(err))
				return data, err
			}
		}
		return data, nil
	}

	if payload.Before != nil && payload.After != nil {
		newChar, err := p.parseToEntity(ctx, *payload.After)
		if err != nil {
			return data, err
		}
		if err := p.Repository.Upsert(newChar); err != nil {
			return data, err
		}

		producerPayload := ProducerPayload{
			Action: UpdateAction,
			Data:   payload.After,
		}

		payloadBytes, err := json.Marshal(producerPayload)
		if err != nil {
			log.Error("Error marshaling producer payload", zap.Error(err))
			return data, err
		}

		if p.KafkaProducer != nil {
			err = p.KafkaProducer(ctx, payloadBytes)
			if err != nil {
				log.Error("Error sending message to Kafka producer", zap.Error(err))
				return data, err
			}
		}
	}

	if payload.Before != nil && payload.After == nil {
		log.Warn("WARN: payload.After is nil, skipping update")
	}

	return data, nil
}

func (p *CharacterProcessorImpl[DM]) parseToEntity(ctx context.Context, data Schema) (*anime_character.AnimeCharacter, error) {
	return &anime_character.AnimeCharacter{
		ID:             data.Id,
		MalCharacterID: data.MalCharacterID,
		AnimeID:        ptrToString(data.AnimeID),
		Name:           ptrToString(data.Name),
		Role:           ptrToString(data.Role),
		Birthday:       ptrToString(data.Birthday),
		Zodiac:         ptrToString(data.Zodiac),
		Gender:         ptrToString(data.Gender),
		Race:           ptrToString(data.Race),
		Height:         ptrToString(data.Height),
		Weight:         ptrToString(data.Weight),
		Title:          ptrToString(data.Title),
		MartialStatus:  ptrToString(data.MartialStatus),
		Summary:        ptrToString(data.Summary),
		Image:          ptrToString(data.Image),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}, nil
}

func ptrToString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
