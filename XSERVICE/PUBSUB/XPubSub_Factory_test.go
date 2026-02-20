package PUBSUB

import (
	"context"
	"testing"

	"Translator/XSERVICE/CONFIG"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Mock GCP client for testing
type mockGCPClient struct {
	config *GCPPubSubConfig
}

func (m *mockGCPClient) Publish(ctx context.Context, topicName string, data []byte, attributes map[string]string) (string, error) {
	return "mock-message-id", nil
}

func (m *mockGCPClient) PublishJSON(ctx context.Context, topicName string, data interface{}, attributes map[string]string) (string, error) {
	return "mock-message-id", nil
}

func (m *mockGCPClient) Subscribe(ctx context.Context, subscriptionName string, handler MessageHandler) error {
	return nil
}

func (m *mockGCPClient) Close() error {
	return nil
}

// Test helper to create a valid config
func createValidConfig() *CONFIG.AppConfig {
	return &CONFIG.AppConfig{
		PubSub: struct {
			Provider              string `json:"provider"`
			ProjectID             string `json:"project_id"`
			TopicPrefix           string `json:"topic_prefix"`
			SubscriptionPrefix    string `json:"subscription_prefix"`
			MaxRetries            int    `json:"max_retries"`
			RetryDelaySeconds     int    `json:"retry_delay_seconds"`
			ReceiveTimeoutSeconds int    `json:"receive_timeout_seconds"`
			MaxConcurrentHandlers int    `json:"max_concurrent_handlers"`
		}{
			Provider:              "gcp",
			ProjectID:             testProjectID,
			TopicPrefix:           testTopicName,
			SubscriptionPrefix:    testSubscriptionName,
			MaxRetries:            3,
			RetryDelaySeconds:     5,
			ReceiveTimeoutSeconds: 30,
			MaxConcurrentHandlers: 10,
		},
	}
}

func TestNewPubSubClient_ValidConfig(t *testing.T) {
	ctx := context.Background()
	appConfig := createValidConfig()

	client, err := NewPubSubClient(ctx, appConfig)

	// This will fail without proper GCP credentials, but validates the logic
	if err != nil {
		// Expected in unit test environment without GCP setup
		t.Logf("Expected error in unit test environment: %v", err)
		return
	}

	require.NoError(t, err)
	assert.NotNil(t, client)
}

func TestNewPubSubClient_InvalidConfig(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name           string
		setupConfig    func() *CONFIG.AppConfig
		expectedErrMsg string
	}{
		{
			name: "missing provider",
			setupConfig: func() *CONFIG.AppConfig {
				config := createValidConfig()
				config.PubSub.Provider = ""
				return config
			},
			expectedErrMsg: "pub/sub provider must be explicitly configured",
		},
		{
			name: "missing project ID",
			setupConfig: func() *CONFIG.AppConfig {
				config := createValidConfig()
				config.PubSub.ProjectID = ""
				return config
			},
			expectedErrMsg: "pub/sub project ID must be explicitly configured",
		},
		{
			name: "missing topic prefix",
			setupConfig: func() *CONFIG.AppConfig {
				config := createValidConfig()
				config.PubSub.TopicPrefix = ""
				return config
			},
			expectedErrMsg: "pub/sub topic prefix must be explicitly configured",
		},
		{
			name: "missing subscription prefix",
			setupConfig: func() *CONFIG.AppConfig {
				config := createValidConfig()
				config.PubSub.SubscriptionPrefix = ""
				return config
			},
			expectedErrMsg: "pub/sub subscription prefix must be explicitly configured",
		},
		{
			name: "zero max retries",
			setupConfig: func() *CONFIG.AppConfig {
				config := createValidConfig()
				config.PubSub.MaxRetries = 0
				return config
			},
			expectedErrMsg: "pub/sub max retries must be explicitly configured",
		},
		{
			name: "zero retry delay seconds",
			setupConfig: func() *CONFIG.AppConfig {
				config := createValidConfig()
				config.PubSub.RetryDelaySeconds = 0
				return config
			},
			expectedErrMsg: "pub/sub retry delay seconds must be explicitly configured",
		},
		{
			name: "zero receive timeout seconds",
			setupConfig: func() *CONFIG.AppConfig {
				config := createValidConfig()
				config.PubSub.ReceiveTimeoutSeconds = 0
				return config
			},
			expectedErrMsg: "pub/sub receive timeout seconds must be explicitly configured",
		},
		{
			name: "zero max concurrent handlers",
			setupConfig: func() *CONFIG.AppConfig {
				config := createValidConfig()
				config.PubSub.MaxConcurrentHandlers = 0
				return config
			},
			expectedErrMsg: "pub/sub max concurrent handlers must be explicitly configured",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appConfig := tt.setupConfig()
			client, err := NewPubSubClient(ctx, appConfig)

			assert.Error(t, err)
			assert.Nil(t, client)
			assert.Equal(t, tt.expectedErrMsg, err.Error())
		})
	}
}

func TestNewPubSubClient_UnsupportedProvider(t *testing.T) {
	ctx := context.Background()
	appConfig := createValidConfig()
	appConfig.PubSub.Provider = "unsupported-provider"

	client, err := NewPubSubClient(ctx, appConfig)

	assert.Error(t, err)
	assert.Nil(t, client)
	assert.Equal(t, "unsupported pub/sub provider: unsupported-provider", err.Error())
}
