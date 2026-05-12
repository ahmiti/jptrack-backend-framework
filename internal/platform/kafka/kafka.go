package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"

	"github.com/rs/zerolog/log"
)

// Message représente un message Kafka structuré.
type Message struct {
	Topic     string
	Key       string
	Value     []byte
	Partition int
	Offset    int64
	Timestamp time.Time
}

// EventEnvelope est l'enveloppe standard pour tous les événements JPTRACK.
type EventEnvelope struct {
	EventID   string          `json:"event_id"`
	EventType string          `json:"event_type"`
	Timestamp string          `json:"timestamp"`
	Source    string          `json:"source"`
	Version   string          `json:"version"`
	Payload   json.RawMessage `json:"payload"`
}

// Producer envoie des messages vers Kafka.
type Producer struct {
	writer *kafka.Writer
	source string
}

// ProducerConfig contient la configuration du producer Kafka.
type ProducerConfig struct {
	Brokers  []string
	ClientID string
	Username string
	Password string
}

// NewProducer crée un nouveau producer Kafka.
func NewProducer(cfg ProducerConfig) *Producer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		Async:        false,
		BatchTimeout: 10 * time.Millisecond,
	}

	// Configurer SASL si credentials fournis
	if cfg.Username != "" && cfg.Password != "" {
		writer.Transport = &kafka.Transport{
			SASL: plain.Mechanism{
				Username: cfg.Username,
				Password: cfg.Password,
			},
		}
	}

	return &Producer{
		writer: writer,
		source: cfg.ClientID,
	}
}

// Publish publie un événement avec l'enveloppe standard.
func (p *Producer) Publish(ctx context.Context, topic, eventType string, payload interface{}) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("erreur de sérialisation du payload: %w", err)
	}

	envelope := EventEnvelope{
		EventID:   uuid.New().String(),
		EventType: eventType,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Source:    p.source,
		Version:   "v1",
		Payload:   payloadBytes,
	}

	msgBytes, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("erreur de sérialisation de l'enveloppe: %w", err)
	}

	msg := kafka.Message{
		Key:   []byte(envelope.EventID),
		Value: msgBytes,
		Time:  time.Now(),
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		log.Ctx(ctx).Error().
			Err(err).
			Str("topic", topic).
			Str("event_type", eventType).
			Str("event_id", envelope.EventID).
			Msg("Erreur lors de la publication Kafka")
		return fmt.Errorf("erreur de publication Kafka: %w", err)
	}

	log.Ctx(ctx).Info().
		Str("topic", topic).
		Str("event_type", eventType).
		Str("event_id", envelope.EventID).
		Msg("Événement publié sur Kafka")

	return nil
}

// Close ferme le producer Kafka.
func (p *Producer) Close() error {
	return p.writer.Close()
}

// MessageHandler est une fonction qui traite un message Kafka.
type MessageHandler func(ctx context.Context, msg Message) error

// Consumer lit des messages depuis Kafka.
type Consumer struct {
	reader   *kafka.Reader
	handlers map[string]MessageHandler
}

// NewConsumer crée un nouveau consumer Kafka.
func NewConsumer(brokers []string, groupID string) (*Consumer, error) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		GroupID:        groupID,
		MinBytes:       10e3,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
		StartOffset:    kafka.LastOffset,
	})

	return &Consumer{
		reader:   reader,
		handlers: make(map[string]MessageHandler),
	}, nil
}

// RegisterHandler enregistre un handler pour un topic spécifique.
func (c *Consumer) RegisterHandler(topic string, handler MessageHandler) {
	c.handlers[topic] = handler
}

// Start démarre la consommation des topics spécifiés.
func (c *Consumer) Start(ctx context.Context, topics ...string) error {
	log.Info().
		Strs("topics", topics).
		Str("group_id", c.reader.Config().GroupID).
		Msg("Démarrage de la consommation Kafka")

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			msg, err := c.reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return nil // Contexte annulé
				}
				log.Error().Err(err).Msg("Erreur de lecture Kafka")
				continue
			}

			handler, exists := c.handlers[msg.Topic]
			if !exists {
				log.Warn().
					Str("topic", msg.Topic).
					Msg("Aucun handler enregistré pour ce topic")
				continue
			}

			kafkaMsg := Message{
				Topic:     msg.Topic,
				Key:       string(msg.Key),
				Value:     msg.Value,
				Partition: msg.Partition,
				Offset:    msg.Offset,
				Timestamp: msg.Time,
			}

			if err := handler(ctx, kafkaMsg); err != nil {
				log.Ctx(ctx).Error().
					Err(err).
					Str("topic", msg.Topic).
					Int64("offset", msg.Offset).
					Msg("Erreur lors du traitement du message Kafka")
			}
		}
	}
}

// Close ferme le consumer Kafka.
func (c *Consumer) Close() error {
	return c.reader.Close()
}