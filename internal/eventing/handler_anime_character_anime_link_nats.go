package eventing

import (
	"context"

	epNats "github.com/ThatCatDev/ep/v2/drivers/nats"
	"github.com/weeb-vip/character-staff-sync/config"
	"github.com/weeb-vip/character-staff-sync/internal/db"
	"github.com/weeb-vip/character-staff-sync/internal/db/repositories/anime_character_anime_link"
	"github.com/weeb-vip/character-staff-sync/internal/logger"
	"github.com/weeb-vip/character-staff-sync/internal/services/character_anime_link_processor"
)

// EventingAnimeCharacterAnimeLinkNats syncs anime_character_anime_link, the
// anime <-> character appearances, into the read database.
func EventingAnimeCharacterAnimeLinkNats() error {
	cfg := config.LoadConfigOrPanic()
	ctx := logger.WithCtx(context.Background(), logger.Get())

	repo := anime_character_anime_link.NewAnimeCharacterAnimeLinkRepository(db.NewDB(cfg.DBConfig))
	proc := character_anime_link_processor.NewCharacterAnimeLinkProcessor[*epNats.Message](
		character_anime_link_processor.Options{NoErrorOnDelete: true}, repo)

	return runNatsCDCConsumer[character_anime_link_processor.Payload](ctx, cfg, proc.Process)
}
