package anime_character_anime_link

import (
	"time"
)

// AnimeCharacterAnimeLink records that a character appears in an anime, and in
// what role. It replaces anime_character.anime_id/role as the way to find an
// anime's characters: one character row can now appear in several titles.
type AnimeCharacterAnimeLink struct {
	ID            string    `gorm:"type:varchar(36);primaryKey"`
	AnimeID       string    `gorm:"type:varchar(36);not null"`
	CharacterID   string    `gorm:"type:varchar(36);not null"`
	CharacterName string    `gorm:"type:varchar(255);not null"`
	Role          string    `gorm:"type:varchar(255);not null"`
	CreatedAt     time.Time `gorm:"autoCreateTime"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime"`
}

func (AnimeCharacterAnimeLink) TableName() string {
	return "anime_character_anime_link"
}
