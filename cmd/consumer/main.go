package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/jptrack/backend-framework/internal/platform/config"
	"github.com/jptrack/backend-framework/internal/platform/kafka"
	"github.com/jptrack/backend-framework/internal/platform/logger"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger.Init(cfg.App.Name+"-consumer", cfg.Logging.Level, cfg.Logging.Format)

	log.Info().
		Str("mode", "consumer").
		Str("app", cfg.App.Name).
		Strs("brokers", cfg.Kafka.Brokers).
		Str("group_id", cfg.Kafka.GroupID).
		Msg("Démarrage du consommateur Kafka")

	// Créer le consumer Kafka
	consumer, err := kafka.NewConsumer(cfg.Kafka.Brokers, cfg.Kafka.GroupID)
	if err != nil {
		log.Fatal().Err(err).Msg("Erreur lors de la création du consumer Kafka")
	}
	defer consumer.Close()

	// Enregistrer les handlers par topic
	consumer.RegisterHandler("vehicle.positions", func(ctx context.Context, msg kafka.Message) error {
		log.Ctx(ctx).Info().
			Str("topic", msg.Topic).
			Str("key", msg.Key).
			Int("partition", msg.Partition).
			Int64("offset", msg.Offset).
			Msg("Position véhicule reçue")
		// TODO: Logique métier - traiter la position GPS
		return nil
	})

	consumer.RegisterHandler("vehicle.alerts", func(ctx context.Context, msg kafka.Message) error {
		log.Ctx(ctx).Info().
			Str("topic", msg.Topic).
			Str("key", msg.Key).
			Msg("Alerte véhicule reçue")
		// TODO: Logique métier - traiter l'alerte
		return nil
	})

	// Démarrer la consommation
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := consumer.Start(ctx, "vehicle.positions", "vehicle.alerts"); err != nil {
			log.Error().Err(err).Msg("Erreur lors de la consommation Kafka")
		}
	}()

	<-ctx.Done()

	log.Info().Msg("Arrêt du consommateur Kafka en cours...")
	log.Info().Msg("Consommateur Kafka arrêté proprement")
}