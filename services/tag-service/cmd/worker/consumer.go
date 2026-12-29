package main

import (
	"context"
	"flag"
	"fmt"
	"time"

	"github.com/SidorinAnton/life-book/services/tag-service/internal/broker"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/repository"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/service"
	"github.com/SidorinAnton/life-book/shared/config"
	"github.com/SidorinAnton/life-book/shared/kafka"
)

func runConsumerCmd(ctx context.Context, app *workerApp, args []string) error {
	maxRetriesVal, _ := config.Int("KAFKA_MAX_RETRIES", 3)
	dlqEnabledVal, _ := config.Bool("KAFKA_DLQ_ENABLED", true)
	commitOnErrVal, _ := config.Bool("KAFKA_COMMIT_ON_ERROR", false)

	fs := flag.NewFlagSet("consumer", flag.ContinueOnError)
	topic := fs.String("topic", config.String("KAFKA_CONSUMER_TOPIC", ""), "kafka topic to consume")
	groupID := fs.String("group", config.String("KAFKA_CONSUMER_GROUP", ""), "kafka consumer group id")
	maxRetries := fs.Int("max-retries", maxRetriesVal, "max handler retries before DLQ")
	retryBackoff := fs.Duration("retry-backoff", config.Duration("KAFKA_RETRY_BACKOFF", 250*time.Millisecond), "backoff between retries")
	dlqEnabled := fs.Bool("dlq-enabled", dlqEnabledVal, "send failed messages to DLQ")
	commitOnErr := fs.Bool("commit-on-error", commitOnErrVal, "commit offset even after error")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *topic == "" {
		return fmt.Errorf("consumer: --topic is required")
	}
	if *groupID == "" {
		return fmt.Errorf("consumer: --group is required")
	}

	baseKafkaCfg, err := kafka.LoadConfig("TAG_SERVICE")
	if err != nil {
		return fmt.Errorf("load kafka config: %w", err)
	}
	dlqProducer, err := kafka.NewProducer(baseKafkaCfg, app.log)
	if err != nil {
		return fmt.Errorf("create dlq producer: %w", err)
	}
	app.addCloseHook(func(context.Context) error {
		return dlqProducer.Close()
	})

	consumerCfg := kafka.ConsumerConfig{
		Topic:         *topic,
		GroupID:       *groupID,
		MaxRetries:    *maxRetries,
		RetryBackoff:  *retryBackoff,
		DLQEnabled:    *dlqEnabled,
		CommitOnError: *commitOnErr,
	}
	consumer, err := kafka.NewConsumer(baseKafkaCfg, consumerCfg, dlqProducer, app.log)
	if err != nil {
		return fmt.Errorf("create kafka consumer: %w", err)
	}
	app.addCloseHook(func(context.Context) error {
		return consumer.Close()
	})

	tagRepo := repository.NewTagRepository(app.pool)
	tagUow := repository.NewUnitOfWork(app.pool)
	tagSvc := service.NewTagService(tagRepo, tagUow)

	var handler kafka.MessageHandler
	switch *topic {
	case broker.TopicUserRegistered:
		handler = broker.NewUserRegisteredHandler(tagSvc, *groupID, app.log).Handle
	default:
		return fmt.Errorf("consumer: unsupported topic %q", *topic)
	}

	app.log.Info("starting kafka consumer worker",
		"topic", *topic,
		"group", *groupID,
		"max_retries", *maxRetries,
		"dlq_enabled", *dlqEnabled,
	)

	return app.run(ctx, func(runCtx context.Context) error {
		return consumer.Run(runCtx, handler)
	})
}
