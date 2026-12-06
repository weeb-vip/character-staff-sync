package eventing

import (
	"context"

	epNats "github.com/ThatCatDev/ep/v2/drivers/nats"
	"github.com/weeb-vip/character-staff-sync/config"
	"github.com/weeb-vip/character-staff-sync/internal/db"
	"github.com/weeb-vip/character-staff-sync/internal/db/repositories/work_character_link"
	"github.com/weeb-vip/character-staff-sync/internal/logger"
	"github.com/weeb-vip/character-staff-sync/internal/services/work_character_link_processor"
)

// EventingWorkCharacterLinkNats syncs work_character_link, the work (manga,
// novel, ...) <-> character appearances, into the read database.
func EventingWorkCharacterLinkNats() error {
	cfg := config.LoadConfigOrPanic()
	ctx := logger.WithCtx(context.Background(), logger.Get())

	repo := work_character_link.NewWorkCharacterLinkRepository(db.NewDB(cfg.DBConfig))
	proc := work_character_link_processor.NewWorkCharacterLinkProcessor[*epNats.Message](
		work_character_link_processor.Options{NoErrorOnDelete: true}, repo)

	return runNatsCDCConsumer[work_character_link_processor.Payload](ctx, cfg, proc.Process)
}
