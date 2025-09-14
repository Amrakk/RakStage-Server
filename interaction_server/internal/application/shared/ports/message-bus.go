package ports

import "context"

type MessageBus interface {
	SendMessage(ctx context.Context, topic string, key []byte, value interface{}) error
	AddConsumer(topic, groupID string, handler func(ctx context.Context, key, value []byte) error) error
	StartConsumer(ctx context.Context, topic string) error
	StartAllConsumers(ctx context.Context)
	Close() error

	// Control methods
	EnableProducer()
	DisableProducer()
	IsProducerEnabled() bool
	EnableConsumer()
	DisableConsumer()
	IsConsumerEnabled() bool
	GetStatus() map[string]interface{}
}
