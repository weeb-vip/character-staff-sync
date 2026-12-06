package anime_character_anime_link

import (
	"github.com/weeb-vip/character-staff-sync/internal/db"
	"gorm.io/gorm/clause"
)

type AnimeCharacterAnimeLinkRepository interface {
	Upsert(link *AnimeCharacterAnimeLink) error
	Delete(link *AnimeCharacterAnimeLink) error
}

type AnimeCharacterAnimeLinkRepositoryImpl struct {
	db *db.DB
}

func NewAnimeCharacterAnimeLinkRepository(db *db.DB) AnimeCharacterAnimeLinkRepository {
	return &AnimeCharacterAnimeLinkRepositoryImpl{db: db}
}

func (r *AnimeCharacterAnimeLinkRepositoryImpl) Upsert(link *AnimeCharacterAnimeLink) error {
	return r.db.DB.
		Clauses(clause.OnConflict{
			UpdateAll: true,
		}).
		Create(link).
		Error
}

func (r *AnimeCharacterAnimeLinkRepositoryImpl) Delete(link *AnimeCharacterAnimeLink) error {
	return r.db.DB.Delete(link).Error
}
