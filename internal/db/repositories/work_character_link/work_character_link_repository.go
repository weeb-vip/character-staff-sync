package work_character_link

import (
	"github.com/weeb-vip/character-staff-sync/internal/db"
	"gorm.io/gorm/clause"
)

type WorkCharacterLinkRepository interface {
	Upsert(link *WorkCharacterLink) error
	Delete(link *WorkCharacterLink) error
}

type WorkCharacterLinkRepositoryImpl struct {
	db *db.DB
}

func NewWorkCharacterLinkRepository(db *db.DB) WorkCharacterLinkRepository {
	return &WorkCharacterLinkRepositoryImpl{db: db}
}

func (r *WorkCharacterLinkRepositoryImpl) Upsert(link *WorkCharacterLink) error {
	return r.db.DB.
		Clauses(clause.OnConflict{
			UpdateAll: true,
		}).
		Create(link).
		Error
}

func (r *WorkCharacterLinkRepositoryImpl) Delete(link *WorkCharacterLink) error {
	return r.db.DB.Delete(link).Error
}
