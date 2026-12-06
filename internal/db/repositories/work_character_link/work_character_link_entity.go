package work_character_link

import (
	"time"
)

// WorkCharacterLink records that a character appears in a work (a manga, light
// novel and so on), and in what role. It is the only path from a work to its
// characters.
type WorkCharacterLink struct {
	ID            string    `gorm:"type:varchar(36);primaryKey"`
	WorkID        string    `gorm:"type:varchar(36);not null"`
	CharacterID   string    `gorm:"type:varchar(36);not null"`
	CharacterName string    `gorm:"type:varchar(255);not null"`
	Role          string    `gorm:"type:varchar(255);not null"`
	CreatedAt     time.Time `gorm:"autoCreateTime"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime"`
}

func (WorkCharacterLink) TableName() string {
	return "work_character_link"
}
