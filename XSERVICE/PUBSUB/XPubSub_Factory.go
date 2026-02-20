package PUBSUB

import (
	"context"
	"fmt"
	"time"

	"Translator/XSERVICE/CONFIG"
)

// NewPubSubClient creates a new PubSubClient using configuration from AppConfig
func NewPubSubClient(ctx context.Context, appConfig *CONFIG.AppConfig) (PubSubClient, error) {
	// Validate that all required PubSub configuration is provided
	if appConfig.PubSub.Provider == "" {
		return nil, fmt.Errorf("pub/sub provider must be explicitly configured")
	}

	if appConfig.PubSub.ProjectID == "" {
		return nil, fmt.Errorf("pub/sub project ID must be explicitly configured")
	}

	if appConfig.PubSub.TopicPrefix == "" {
		return nil, fmt.Errorf("pub/sub topic prefix must be explicitly configured")
	}

	if appConfig.PubSub.SubscriptionPrefix == "" {
		return nil, fmt.Errorf("pub/sub subscription prefix must be explicitly configured")
	}

	if appConfig.PubSub.MaxRetries <= 0 {
		return nil, fmt.Errorf("pub/sub max retries must be explicitly configured")
	}

	if appConfig.PubSub.RetryDelaySeconds <= 0 {
		return nil, fmt.Errorf("pub/sub retry delay seconds must be explicitly configured")
	}

	if appConfig.PubSub.ReceiveTimeoutSeconds <= 0 {
		return nil, fmt.Errorf("pub/sub receive timeout seconds must be explicitly configured")
	}

	if appConfig.PubSub.MaxConcurrentHandlers <= 0 {
		return nil, fmt.Errorf("pub/sub max concurrent handlers must be explicitly configured")
	}

	switch appConfig.PubSub.Provider {
	case "gcp":
		gcpConfig := &GCPPubSubConfig{
			ProjectID:             appConfig.PubSub.ProjectID,
			TopicPrefix:           appConfig.PubSub.TopicPrefix,
			SubscriptionPrefix:    appConfig.PubSub.SubscriptionPrefix,
			MaxRetries:            appConfig.PubSub.MaxRetries,
			RetryDelay:            time.Duration(appConfig.PubSub.RetryDelaySeconds) * time.Second,
			ReceiveTimeout:        time.Duration(appConfig.PubSub.ReceiveTimeoutSeconds) * time.Second,
			MaxConcurrentHandlers: appConfig.PubSub.MaxConcurrentHandlers,
		}
		return NewGCPPubSubClient(ctx, gcpConfig)
	default:
		return nil, fmt.Errorf("unsupported pub/sub provider: %s", appConfig.PubSub.Provider)
	}
}
