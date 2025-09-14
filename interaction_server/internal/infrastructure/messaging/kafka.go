package messaging

import (
	"context"

	"github.com/Amrakk/RakStage-Server/interaction_server/internal/application/shared/ports"
	"github.com/Amrakk/RakStage-Server/interaction_server/pkg/kafka"
	"github.com/rs/zerolog"
)

// MessageBus -.
type MessageBus struct {
	manager *kafka.Manager
}

// NewMessageBus -.
func NewMessageBus(brokers []string, logger zerolog.Logger) ports.MessageBus {
	return &MessageBus{
		manager: kafka.NewManager(brokers, logger),
	}
}

// NewMessageBusWithConfig creates a new MessageBus with configuration
func NewMessageBusWithConfig(brokers []string, logger zerolog.Logger, producerEnabled, consumerEnabled bool) MessageBus {
	return MessageBus{
		manager: kafka.NewManagerWithConfig(brokers, logger, producerEnabled, consumerEnabled),
	}
}

// SendMessage -.
func (k *MessageBus) SendMessage(ctx context.Context, topic string, key []byte, value interface{}) error {
	return k.manager.SendMessage(ctx, topic, key, value)
}

// AddConsumer -.
func (k *MessageBus) AddConsumer(topic, groupID string, handler func(ctx context.Context, key, value []byte) error) error {
	return k.manager.AddConsumer(topic, groupID, handler)
}

// StartConsumer -.
func (k *MessageBus) StartConsumer(ctx context.Context, topic string) error {
	return k.manager.StartConsumer(ctx, topic)
}

// StartAllConsumers -.
func (k *MessageBus) StartAllConsumers(ctx context.Context) {
	k.manager.StartAllConsumers(ctx)
}

// Close -.
func (k *MessageBus) Close() error {
	return k.manager.Close()
}

// Control methods for producer and consumer

// EnableProducer enables the producer
func (k *MessageBus) EnableProducer() {
	k.manager.EnableProducer()
}

// DisableProducer disables the producer
func (k *MessageBus) DisableProducer() {
	k.manager.DisableProducer()
}

// IsProducerEnabled returns the current producer status
func (k *MessageBus) IsProducerEnabled() bool {
	return k.manager.IsProducerEnabled()
}

// EnableConsumer enables the consumer
func (k *MessageBus) EnableConsumer() {
	k.manager.EnableConsumer()
}

// DisableConsumer disables the consumer
func (k *MessageBus) DisableConsumer() {
	k.manager.DisableConsumer()
}

// IsConsumerEnabled returns the current consumer status
func (k *MessageBus) IsConsumerEnabled() bool {
	return k.manager.IsConsumerEnabled()
}

// GetStatus returns the current status of both producer and consumer
func (k *MessageBus) GetStatus() map[string]interface{} {
	return k.manager.GetStatus()
}
