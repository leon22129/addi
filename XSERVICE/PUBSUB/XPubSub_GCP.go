package PUBSUB

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"cloud.google.com/go/pubsub"
	"github.com/rs/zerolog/log"
)

type GCPPubSubConfig struct {
	ProjectID             string
	TopicPrefix           string
	SubscriptionPrefix    string
	MaxRetries            int
	RetryDelay            time.Duration
	ReceiveTimeout        time.Duration
	MaxConcurrentHandlers int
}

type GCPPubSubClient struct {
	client     *pubsub.Client
	config     *GCPPubSubConfig
	topics     map[string]*pubsub.Topic
	topicMutex sync.RWMutex
	closed     bool
}

func NewGCPPubSubClient(ctx context.Context, config *GCPPubSubConfig) (*GCPPubSubClient, error) {
	client, err := pubsub.NewClient(ctx, config.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to create pubsub client: %w", err)
	}

	return &GCPPubSubClient{
		client: client,
		config: config,
		topics: make(map[string]*pubsub.Topic),
	}, nil
}

func (g *GCPPubSubClient) Publish(ctx context.Context, topicName string, data []byte, attributes map[string]string) (string, error) {
	if g.closed {
		return "", fmt.Errorf("pubsub client is closed")
	}

	topic, err := g.getTopic(ctx, topicName)
	if err != nil {
		return "", fmt.Errorf("failed to get topic %s: %w", topicName, err)
	}

	msg := &pubsub.Message{
		Data:       data,
		Attributes: attributes,
	}

	result := topic.Publish(ctx, msg)

	// Wait for publish result with timeout
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	messageID, err := result.Get(ctx)
	if err != nil {
		log.Error().
			Err(err).
			Str("topic", topicName).
			Bytes("data", data).
			Msg("Failed to publish message")
		return "", fmt.Errorf("failed to publish message: %w", err)
	}

	log.Info().
		Str("message_id", messageID).
		Str("topic", topicName).
		Int("data_size", len(data)).
		Msg("Successfully published message")

	return messageID, nil
}

func (g *GCPPubSubClient) PublishJSON(ctx context.Context, topicName string, data interface{}, attributes map[string]string) (string, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if attributes == nil {
		attributes = make(map[string]string)
	}
	attributes["content-type"] = "application/json"

	return g.Publish(ctx, topicName, jsonData, attributes)
}

func (g *GCPPubSubClient) Subscribe(ctx context.Context, subscriptionName string, handler MessageHandler) error {
	if g.closed {
		return fmt.Errorf("pubsub client is closed")
	}

	fullSubscriptionName := g.config.SubscriptionPrefix + subscriptionName
	subscription := g.client.Subscription(fullSubscriptionName)

	// Configure subscription settings
	subscription.ReceiveSettings.NumGoroutines = g.config.MaxConcurrentHandlers
	subscription.ReceiveSettings.MaxOutstandingMessages = g.config.MaxConcurrentHandlers * 2
	subscription.ReceiveSettings.Synchronous = false

	// Check if subscription exists
	exists, err := subscription.Exists(ctx)
	if err != nil {
		return fmt.Errorf("failed to check subscription existence: %w", err)
	}

	if !exists {
		return fmt.Errorf("subscription %s does not exist", fullSubscriptionName)
	}

	log.Info().
		Str("subscription", fullSubscriptionName).
		Int("max_concurrent", g.config.MaxConcurrentHandlers).
		Msg("Starting message subscription")

	// Start receiving messages
	err = subscription.Receive(ctx, func(ctx context.Context, gcpMsg *pubsub.Message) {
		msg := &Message{
			ID:          gcpMsg.ID,
			Data:        gcpMsg.Data,
			Attributes:  gcpMsg.Attributes,
			PublishTime: gcpMsg.PublishTime,
			Ack:         gcpMsg.Ack,
			Nack:        gcpMsg.Nack,
		}

		if err := handler.HandleMessage(ctx, msg); err != nil {
			log.Error().
				Err(err).
				Str("message_id", msg.ID).
				Str("subscription", fullSubscriptionName).
				Msg("Failed to handle message")
			msg.Nack()
		} else {
			msg.Ack()
		}
	})

	if err != nil {
		return fmt.Errorf("failed to receive messages from subscription %s: %w", fullSubscriptionName, err)
	}

	return nil
}

func (g *GCPPubSubClient) getTopic(ctx context.Context, topicName string) (*pubsub.Topic, error) {
	g.topicMutex.RLock()
	if topic, exists := g.topics[topicName]; exists {
		g.topicMutex.RUnlock()
		return topic, nil
	}
	g.topicMutex.RUnlock()

	g.topicMutex.Lock()
	defer g.topicMutex.Unlock()

	// Double-check after acquiring write lock
	if topic, exists := g.topics[topicName]; exists {
		return topic, nil
	}

	fullTopicName := g.config.TopicPrefix + topicName
	topic := g.client.Topic(fullTopicName)

	// Check if topic exists
	exists, err := topic.Exists(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to check topic existence: %w", err)
	}

	if !exists {
		return nil, fmt.Errorf("topic %s does not exist", fullTopicName)
	}

	g.topics[topicName] = topic
	return topic, nil
}

func (g *GCPPubSubClient) Close() error {
	if g.closed {
		return nil
	}

	g.closed = true

	g.topicMutex.Lock()
	for _, topic := range g.topics {
		topic.Stop()
	}
	g.topicMutex.Unlock()

	return g.client.Close()
}
