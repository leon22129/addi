package XServer

import (
	"context"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	secretmanagerpb "cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	"github.com/googleapis/gax-go/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"Translator/XSERVICE/GCPSecretManager"

	"google.golang.org/api/option"
)

// mockSecretManagerClient implements the secretManagerClient interface for testing
type mockSecretManagerClient struct {
	secretPayload string
	shouldError   bool
}

func (m *mockSecretManagerClient) AccessSecretVersion(ctx context.Context, req *secretmanagerpb.AccessSecretVersionRequest, opts ...gax.CallOption) (*secretmanagerpb.AccessSecretVersionResponse, error) {
	if m.shouldError {
		return nil, assert.AnError
	}
	return &secretmanagerpb.AccessSecretVersionResponse{
		Payload: &secretmanagerpb.SecretPayload{
			Data: []byte(m.secretPayload),
		},
	}, nil
}

func (m *mockSecretManagerClient) Close() error {
	return nil
}

// Local type alias for the unexported secretManagerClient interface
// This matches the methods required for the mock
// This avoids needing to export anything from the production code
// (keep this in the test file only)
type secretManagerClient interface {
	AccessSecretVersion(ctx context.Context, req *secretmanagerpb.AccessSecretVersionRequest, opts ...gax.CallOption) (*secretmanagerpb.AccessSecretVersionResponse, error)
	Close() error
}

// TestMakeConfig_ConfigJson tests loading configuration from config.json when useSecretMgr is false
func TestMakeConfig_ConfigJson(t *testing.T) {
	// Create a temporary directory for test files
	tempDir := t.TempDir()

	// Create a test config.json file
	configContent := `{
		"useSecretMgr": false,
		"use_db": true,
		"db_ip": "localhost",
		"db_port": "3306",
		"db_user": "testuser",
		"db_pass": "testpass",
		"db_schema": "testschema",
		"MaskIPAddress": "192.168.1.1",
		"LocalIPAddress": "127.0.0.1",
		"LocalPort": 5060,
		"ListenIPAddress": "0.0.0.0",
		"GCP_PROJECT_ID": "test-project",
		"SECRET_NAME": "test-secret"
	}`

	configPath := filepath.Join(tempDir, "config.json")
	err := ioutil.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)

	// Create a TranslationServer instance
	server := &TranslationServer{
		ConfigAddress:   configPath,
		IsDebug:         false,
		IsSecretManager: false,
	}

	// Call MakeConfig
	err = server.MakeConfig()
	require.NoError(t, err)

	// Verify the configuration was loaded correctly from config.json
	assert.False(t, server.Config.UseSecretMgr)
	assert.True(t, server.Config.UseDB)
	assert.Equal(t, "localhost", server.Config.DBIP)
	assert.Equal(t, "3306", server.Config.DBPort)
	assert.Equal(t, "testuser", server.Config.DBUser)
	assert.Equal(t, "testpass", server.Config.DBPass)
	assert.Equal(t, "testschema", server.Config.DBSchema)
	assert.Equal(t, "192.168.1.1", server.Config.MaskIPAddress)
	assert.Equal(t, "127.0.0.1", server.Config.LocalIPAddress)
	assert.Equal(t, 5060, server.Config.LocalPort)
	assert.Equal(t, "0.0.0.0", server.Config.ListenIPAddress)
	assert.Equal(t, "test-project", server.Config.GCPProjectID)
	assert.Equal(t, "test-secret", server.Config.SecretName)
}

// TestMakeConfig_SecretManager tests loading configuration from Secret Manager when useSecretMgr is true
func TestMakeConfig_SecretManager(t *testing.T) {
	// Duplicated config.json test for completeness in this function
	tempDir := t.TempDir()

	configContent := `{
		"useSecretMgr": false,
		"use_db": true,
		"db_ip": "localhost",
		"db_port": "3306",
		"db_user": "testuser",
		"db_pass": "testpass",
		"db_schema": "testschema",
		"MaskIPAddress": "192.168.1.1",
		"LocalIPAddress": "127.0.0.1",
		"LocalPort": 5060,
		"ListenIPAddress": "0.0.0.0",
		"GCP_PROJECT_ID": "test-project",
		"SECRET_NAME": "test-secret"
	}`

	configPath := filepath.Join(tempDir, "config.json")
	err := ioutil.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)

	server := &TranslationServer{
		ConfigAddress:   configPath,
		IsDebug:         false,
		IsSecretManager: false,
	}
	err = server.MakeConfig()
	require.NoError(t, err)

	assert.False(t, server.Config.UseSecretMgr)
	assert.True(t, server.Config.UseDB)
	assert.Equal(t, "localhost", server.Config.DBIP)
	assert.Equal(t, "3306", server.Config.DBPort)
	assert.Equal(t, "testuser", server.Config.DBUser)
	assert.Equal(t, "testpass", server.Config.DBPass)
	assert.Equal(t, "testschema", server.Config.DBSchema)
	assert.Equal(t, "192.168.1.1", server.Config.MaskIPAddress)
	assert.Equal(t, "127.0.0.1", server.Config.LocalIPAddress)
	assert.Equal(t, 5060, server.Config.LocalPort)
	assert.Equal(t, "0.0.0.0", server.Config.ListenIPAddress)
	assert.Equal(t, "test-project", server.Config.GCPProjectID)
	assert.Equal(t, "test-secret", server.Config.SecretName)

	// Create a TranslationServer instance
	server2 := &TranslationServer{
		ConfigAddress:   configPath,
		IsDebug:         false,
		IsSecretManager: false,
	}

	// Call MakeConfig
	err = server2.MakeConfig()
	require.NoError(t, err)

	// Verify the configuration was loaded correctly from config.json
	assert.False(t, server2.Config.UseSecretMgr)
	assert.True(t, server2.Config.UseDB)
	assert.Equal(t, "localhost", server2.Config.DBIP)
	assert.Equal(t, "3306", server2.Config.DBPort)
	assert.Equal(t, "testuser", server2.Config.DBUser)
	assert.Equal(t, "testpass", server2.Config.DBPass)
	assert.Equal(t, "testschema", server2.Config.DBSchema)
	assert.Equal(t, "192.168.1.1", server2.Config.MaskIPAddress)
	assert.Equal(t, "127.0.0.1", server2.Config.LocalIPAddress)
	assert.Equal(t, 5060, server2.Config.LocalPort)
	assert.Equal(t, "0.0.0.0", server2.Config.ListenIPAddress)
	assert.Equal(t, "test-project", server2.Config.GCPProjectID)
	assert.Equal(t, "test-secret", server2.Config.SecretName)

	// Helper to write config file
	writeConfig := func(content string) string {
		configPath := filepath.Join(tempDir, "config.json")
		err := ioutil.WriteFile(configPath, []byte(content), 0644)
		require.NoError(t, err)
		return configPath
	}

	// Save original client factory and restore it after test
	originalClientFactory := GCPSecretManager.GetClientFactory()
	defer GCPSecretManager.SetClientFactory(originalClientFactory)

	// Set up mock Secret Manager client
	mockClient := &mockSecretManagerClient{
		secretPayload: `USE_DB=true
DB_IP=secret-db-host
DB_PORT=3307
DB_USER=secret-user
DB_PASS=secret-pass
DB_SCHEMA=secret-schema
MASK_IP_ADDRESS=10.0.0.1
LOCAL_IP_ADDRESS=10.0.0.2
LOCAL_PORT=5061
LISTEN_IP_ADDRESS=0.0.0.0
PUBSUB_PROVIDER=gcp
PUBSUB_PROJECT_ID=test-project
PUBSUB_TOPIC_PREFIX=test-topic
PUBSUB_SUBSCRIPTION_PREFIX=test-sub
PUBSUB_MAX_RETRIES=3
PUBSUB_RETRY_DELAY_SECONDS=5
PUBSUB_RECEIVE_TIMEOUT_SECONDS=10
PUBSUB_MAX_CONCURRENT_HANDLERS=5`,
		shouldError: false,
	}

	GCPSecretManager.SetClientFactory(func(ctx context.Context, opts ...option.ClientOption) (GCPSecretManager.SecretManagerClient, error) {
		return mockClient, nil
	})

	t.Run("successfully loads config from Secret Manager", func(t *testing.T) {
		configPath := writeConfig(`{"useSecretMgr": true}`)
		os.Setenv("GCP_PROJECT_ID", "test-project-id")
		os.Setenv("SECRET_NAME", "test-secret-name")
		defer func() {
			os.Unsetenv("GCP_PROJECT_ID")
			os.Unsetenv("SECRET_NAME")
		}()

		server := &TranslationServer{
			ConfigAddress:   configPath,
			IsDebug:         false,
			IsSecretManager: false,
		}
		err := server.MakeConfig()
		require.NoError(t, err)
		assert.True(t, server.Config.UseSecretMgr)
		assert.True(t, server.Config.UseDB)
		assert.Equal(t, "secret-db-host", server.Config.DBIP)
		assert.Equal(t, "3307", server.Config.DBPort)
		assert.Equal(t, "secret-user", server.Config.DBUser)
		assert.Equal(t, "secret-pass", server.Config.DBPass)
		assert.Equal(t, "secret-schema", server.Config.DBSchema)
		assert.Equal(t, "10.0.0.1", server.Config.MaskIPAddress)
		assert.Equal(t, "10.0.0.2", server.Config.LocalIPAddress)
		assert.Equal(t, 5061, server.Config.LocalPort)
		assert.Equal(t, "0.0.0.0", server.Config.ListenIPAddress)
		assert.Equal(t, "test-project-id", server.Config.GCPProjectID)
		assert.Equal(t, "test-secret-name", server.Config.SecretName)
		assert.Equal(t, "gcp", server.Config.PubSub.Provider)
		assert.Equal(t, "test-project", server.Config.PubSub.ProjectID)
		assert.Equal(t, "test-topic", server.Config.PubSub.TopicPrefix)
		assert.Equal(t, "test-sub", server.Config.PubSub.SubscriptionPrefix)
		assert.Equal(t, 3, server.Config.PubSub.MaxRetries)
		assert.Equal(t, 5, server.Config.PubSub.RetryDelaySeconds)
		assert.Equal(t, 10, server.Config.PubSub.ReceiveTimeoutSeconds)
		assert.Equal(t, 5, server.Config.PubSub.MaxConcurrentHandlers)
	})

	t.Run("Secret Manager authentication failure", func(t *testing.T) {
		configPath := writeConfig(`{"useSecretMgr": true}`)
		os.Setenv("GCP_PROJECT_ID", "test-project-id")
		os.Setenv("SECRET_NAME", "test-secret-name")
		defer func() {
			os.Unsetenv("GCP_PROJECT_ID")
			os.Unsetenv("SECRET_NAME")
		}()

		// Simulate Secret Manager client auth failure
		GCPSecretManager.SetClientFactory(func(ctx context.Context, opts ...option.ClientOption) (GCPSecretManager.SecretManagerClient, error) {
			return nil, assert.AnError
		})

		server := &TranslationServer{
			ConfigAddress:   configPath,
			IsDebug:         false,
			IsSecretManager: false,
		}
		// This will panic/exit in current code, but if refactored to return error:
		// err := server.MakeConfigWithError()
		// assert.Error(t, err)
		// assert.Contains(t, err.Error(), "Failed to init GCPSecretManager Client")
		err := server.MakeConfig()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to init GCPSecretManager Client")
	})

	t.Run("backward compatibility with legacy config.json", func(t *testing.T) {
		configContent := `{
			"useSecretMgr": false,
			"use_db": true,
			"db_ip": "legacy-host",
			"db_port": "1234",
			"db_user": "legacy-user",
			"db_pass": "legacy-pass",
			"db_schema": "legacy-schema",
			"MaskIPAddress": "1.2.3.4",
			"LocalIPAddress": "5.6.7.8",
			"LocalPort": 4321,
			"ListenIPAddress": "0.0.0.0",
			"GCP_PROJECT_ID": "legacy-project",
			"SECRET_NAME": "legacy-secret"
		}`
		configPath := writeConfig(configContent)
		server := &TranslationServer{
			ConfigAddress:   configPath,
			IsDebug:         false,
			IsSecretManager: false,
		}
		err := server.MakeConfig()
		require.NoError(t, err)
		assert.False(t, server.Config.UseSecretMgr)
		assert.True(t, server.Config.UseDB)
		assert.Equal(t, "legacy-host", server.Config.DBIP)
		assert.Equal(t, "1234", server.Config.DBPort)
		assert.Equal(t, "legacy-user", server.Config.DBUser)
		assert.Equal(t, "legacy-pass", server.Config.DBPass)
		assert.Equal(t, "legacy-schema", server.Config.DBSchema)
		assert.Equal(t, "1.2.3.4", server.Config.MaskIPAddress)
		assert.Equal(t, "5.6.7.8", server.Config.LocalIPAddress)
		assert.Equal(t, 4321, server.Config.LocalPort)
		assert.Equal(t, "0.0.0.0", server.Config.ListenIPAddress)
		assert.Equal(t, "legacy-project", server.Config.GCPProjectID)
		assert.Equal(t, "legacy-secret", server.Config.SecretName)
	})

	t.Run("error when missing GCP_PROJECT_ID", func(t *testing.T) {
		configPath := writeConfig(`{"useSecretMgr": true}`)
		os.Unsetenv("GCP_PROJECT_ID")
		os.Setenv("SECRET_NAME", "test-secret-name")
		defer os.Unsetenv("SECRET_NAME")

		server := &TranslationServer{
			ConfigAddress:   configPath,
			IsDebug:         false,
			IsSecretManager: false,
		}
		err := server.MakeConfig()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "missing required environment variable: GCP_PROJECT_ID")
	})

	t.Run("error when missing SECRET_NAME", func(t *testing.T) {
		configPath := writeConfig(`{"useSecretMgr": true}`)
		os.Setenv("GCP_PROJECT_ID", "test-project-id")
		os.Unsetenv("SECRET_NAME")
		defer os.Unsetenv("GCP_PROJECT_ID")

		server := &TranslationServer{
			ConfigAddress:   configPath,
			IsDebug:         false,
			IsSecretManager: false,
		}
		err := server.MakeConfig()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "missing required environment variable: SECRET_NAME")
	})

	t.Run("seamless switching between config.json and Secret Manager", func(t *testing.T) {
		// First, load from config.json
		configContent := `{
			"useSecretMgr": false,
			"use_db": true,
			"db_ip": "local-db",
			"db_port": "1111",
			"db_user": "local-user",
			"db_pass": "local-pass",
			"db_schema": "local-schema",
			"MaskIPAddress": "1.1.1.1",
			"LocalIPAddress": "2.2.2.2",
			"LocalPort": 1111,
			"ListenIPAddress": "0.0.0.0",
			"GCP_PROJECT_ID": "local-project",
			"SECRET_NAME": "local-secret"
		}`
		configPath := writeConfig(configContent)
		server := &TranslationServer{
			ConfigAddress:   configPath,
			IsDebug:         false,
			IsSecretManager: false,
		}
		err := server.MakeConfig()
		require.NoError(t, err)
		assert.False(t, server.Config.UseSecretMgr)
		assert.Equal(t, "local-db", server.Config.DBIP)
		assert.Equal(t, "local-user", server.Config.DBUser)

		// Now, switch to Secret Manager
		os.Setenv("GCP_PROJECT_ID", "test-project-id")
		os.Setenv("SECRET_NAME", "test-secret-name")
		defer func() {
			os.Unsetenv("GCP_PROJECT_ID")
			os.Unsetenv("SECRET_NAME")
		}()
		secretConfig := `{"useSecretMgr": true}`
		configPath = writeConfig(secretConfig)
		server.ConfigAddress = configPath
		mockClient := &mockSecretManagerClient{
			secretPayload: `USE_DB=true
DB_IP=secret-db-host
DB_USER=secret-user`,
			shouldError: false,
		}
		GCPSecretManager.SetClientFactory(func(ctx context.Context, opts ...option.ClientOption) (GCPSecretManager.SecretManagerClient, error) {
			return mockClient, nil
		})
		err = server.MakeConfig()
		require.NoError(t, err)
		assert.True(t, server.Config.UseSecretMgr)
		assert.Equal(t, "secret-db-host", server.Config.DBIP)
		assert.Equal(t, "secret-user", server.Config.DBUser)
	})

	t.Run("configuration validation and error reporting", func(t *testing.T) {
		// Invalid JSON
		configPath := writeConfig(`{"useSecretMgr": false, "use_db": true,`) // malformed JSON
		server := &TranslationServer{
			ConfigAddress:   configPath,
			IsDebug:         false,
			IsSecretManager: false,
		}
		err := server.MakeConfig()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "error parsing config file")
	})

	t.Run("debug mode with Secret Manager enabled", func(t *testing.T) {
		configPath := writeConfig(`{"useSecretMgr": true}`)
		os.Setenv("GCP_PROJECT_ID", "debug-project")
		os.Setenv("SECRET_NAME", "debug-secret")
		defer func() {
			os.Unsetenv("GCP_PROJECT_ID")
			os.Unsetenv("SECRET_NAME")
		}()
		server := &TranslationServer{
			ConfigAddress:   configPath,
			IsDebug:         true,
			IsSecretManager: false,
		}
		err := server.MakeConfig()
		require.NoError(t, err)
		// Should use hardcoded config, not Secret Manager
		assert.False(t, server.Config.UseSecretMgr)
		assert.Equal(t, "addi-dev-2cf1", server.Config.GCPProjectID)
		assert.Equal(t, "addi_server", server.Config.SecretName)
	})

	t.Run("hardcoded configuration scenario", func(t *testing.T) {
		configPath := writeConfig(`{"useSecretMgr": false}`)
		server := &TranslationServer{
			ConfigAddress:   configPath,
			IsDebug:         true,
			IsSecretManager: false,
		}
		err := server.MakeConfig()
		require.NoError(t, err)
		assert.False(t, server.Config.UseSecretMgr)
		assert.Equal(t, "addi-dev-2cf1", server.Config.GCPProjectID)
		assert.Equal(t, "addi_server", server.Config.SecretName)
	})

	t.Run("partial Secret Manager content", func(t *testing.T) {
		configPath := writeConfig(`{"useSecretMgr": true}`)
		os.Setenv("GCP_PROJECT_ID", "partial-project")
		os.Setenv("SECRET_NAME", "partial-secret")
		defer func() {
			os.Unsetenv("GCP_PROJECT_ID")
			os.Unsetenv("SECRET_NAME")
		}()
		mockClient := &mockSecretManagerClient{
			secretPayload: `DB_USER=partial-user`,
			shouldError:   false,
		}
		GCPSecretManager.SetClientFactory(func(ctx context.Context, opts ...option.ClientOption) (GCPSecretManager.SecretManagerClient, error) {
			return mockClient, nil
		})
		server := &TranslationServer{
			ConfigAddress:   configPath,
			IsDebug:         false,
			IsSecretManager: false,
		}
		err := server.MakeConfig()
		require.NoError(t, err)
		assert.True(t, server.Config.UseSecretMgr)
		assert.Equal(t, "partial-user", server.Config.DBUser)
		// Other fields should be zero values
		assert.Equal(t, "", server.Config.DBIP)
		assert.Equal(t, 0, server.Config.LocalPort)
	})
}
