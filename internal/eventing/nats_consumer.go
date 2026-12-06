package eventing

import (
	"context"

	"github.com/ThatCatDev/ep/v2/drivers"
	epNats "github.com/ThatCatDev/ep/v2/drivers/nats"
	"github.com/ThatCatDev/ep/v2/event"
	"github.com/ThatCatDev/ep/v2/middlewares/nats/backoffretry"
	"github.com/ThatCatDev/ep/v2/processor"
	"github.com/weeb-vip/character-staff-sync/config"
	"github.com/weeb-vip/character-staff-sync/internal/logger"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

// runNatsCDCConsumer runs a CDC consumer and its retry consumer with the same
// wiring as EventingAnimeCharacterStaffLinkNats: bound to Debezium's stream,
// failures retried on <subject>-retry, retries exhausted to <subject>-dlq.
//
// The older handlers spell this out one copy each; the link consumers added for
// characters shared across anime and manga share it instead, since they differ
// only in payload type and processor. None of them produce anything, so there
// is no producer driver.
func runNatsCDCConsumer[P any](
	ctx context.Context,
	cfg config.Config,
	process func(ctx context.Context, data event.Event[*epNats.Message, P]) (event.Event[*epNats.Message, P], error),
) error {
	log := logger.FromCtx(ctx)

	natsConfig := &epNats.Config{
		URL:               cfg.NatsConfig.URL,
		ConsumerGroupName: cfg.NatsConfig.ConsumerGroupName,
		// Bind to Debezium's stream rather than deriving one per subject:
		// JetStream refuses two streams whose subjects overlap.
		StreamName:              cfg.NatsConfig.StreamName,
		ConsumerAutoOffsetReset: &cfg.NatsConfig.Offset,
	}

	driver := epNats.NewNatsDriver(natsConfig)
	defer func(driver drivers.Driver[*epNats.Message]) {
		if err := driver.Close(); err != nil {
			log.Error("Error closing NATS driver", zap.String("error", err.Error()))
		} else {
			log.Info("NATS driver closed successfully")
		}
	}(driver)

	retrySubject := cfg.NatsConfig.Subject + "-retry"
	dlqSubject := cfg.NatsConfig.Subject + "-dlq"

	// Its own driver, on the CDC stream: see newNatsRetryDriver.
	retryDriver := newNatsRetryDriver(cfg)
	defer func(d drivers.Driver[*epNats.Message]) {
		if err := d.Close(); err != nil {
			log.Error("Error closing NATS retry driver", zap.String("error", err.Error()))
		}
	}(retryDriver)

	processorInstance := processor.NewProcessor[*epNats.Message, P](driver, cfg.NatsConfig.Subject, process).
		AddMiddleware(NewNatsLoggerMiddleware[P]().Process).
		AddMiddleware(NewNatsTransformMiddleware[P]().Process).
		AddMiddleware(backoffretry.NewBackoffRetry[P](retryDriver, backoffretry.Config{
			MaxRetries: maxRetries,
			HeaderKey:  retryHeaderKey,
			RetryQueue: retrySubject,
		}).Process)

	// Repeats the transform because backoffretry republishes the raw Debezium
	// envelope. Exhausted retries go to the dead-letter subject rather than
	// cycling, or ep would ack and drop them with no record.
	retryProcessorInstance := processor.NewProcessor[*epNats.Message, P](retryDriver, retrySubject, process).
		AddMiddleware(NewNatsLoggerMiddleware[P]().Process).
		AddMiddleware(NewNatsTransformMiddleware[P]().Process).
		AddMiddleware(backoffretry.NewBackoffRetry[P](retryDriver, backoffretry.Config{
			MaxRetries: maxRetries,
			HeaderKey:  retryHeaderKey,
			RetryQueue: dlqSubject,
		}).Process)

	log.Info("Starting NATS processors",
		zap.String("subject", cfg.NatsConfig.Subject),
		zap.String("retry_subject", retrySubject),
		zap.String("dlq_subject", dlqSubject))

	// One consumer returning must stop the other, or a dead main consumer would
	// leave the process alive and apparently healthy.
	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() error { return processorInstance.Run(groupCtx) })
	group.Go(func() error { return retryProcessorInstance.Run(groupCtx) })

	if err := group.Wait(); err != nil && ctx.Err() == nil {
		log.Error("Error consuming messages", zap.String("error", err.Error()))

		return err
	}

	return nil
}
