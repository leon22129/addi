package PUBSUB

import (
	"context"
	"time"
)

// Publisher interface for publishing messages
type Publisher interface {
	Publish(ctx context.Context, topic string, data []byte, attributes map[string]string) (string, error)
	PublishJSON(ctx context.Context, topic string, data interface{}, attributes map[string]string) (string, error)
	Close() error
}

// Subscriber interface for receiving messages
type Subscriber interface {
	Subscribe(ctx context.Context, subscription string, handler MessageHandler) error
	Close() error
}

// MessageHandler processes received messages
type MessageHandler interface {
	HandleMessage(ctx context.Context, msg *Message) error
}

// Message represents a pub/sub message
type Message struct {
	ID          string
	Data        []byte
	Attributes  map[string]string
	PublishTime time.Time

	// Ack acknowledges the message
	Ack func()
	// Nack negatively acknowledges the message
	Nack func()
}

// PubSubClient combines publisher and subscriber
type PubSubClient interface {
	Publisher
	Subscriber
}
