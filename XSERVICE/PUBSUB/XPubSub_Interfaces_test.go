package PUBSUB

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// TestMessage_Structure tests the Message struct and its basic functionality
func TestMessage_Structure(t *testing.T) {
	// Test message creation and field access
	publishTime := time.Now()
	attributes := map[string]string{
		"source":      "test-service",
		"messageType": "user-action",
	}

	msg := &Message{
		ID:          "test-message-id-123",
		Data:        []byte("test message content"),
		Attributes:  attributes,
		PublishTime: publishTime,
	}

	// Verify all fields are properly set
	assert.Equal(t, "test-message-id-123", msg.ID)
	assert.Equal(t, []byte("test message content"), msg.Data)
	assert.Equal(t, attributes, msg.Attributes)
	assert.Equal(t, publishTime, msg.PublishTime)
}

func TestMessage_AckNackFunctions(t *testing.T) {
	ackCalled := false
	nackCalled := false

	msg := &Message{
		ID:   "test-msg",
		Data: []byte("test"),
		Ack: func() {
			ackCalled = true
		},
		Nack: func() {
			nackCalled = true
		},
	}

	// Test Ack function
	msg.Ack()
	assert.True(t, ackCalled, "Ack function should be called")
	assert.False(t, nackCalled, "Nack function should not be called")

	// Reset and test Nack function
	ackCalled = false
	msg.Nack()
	assert.True(t, nackCalled, "Nack function should be called")
	assert.False(t, ackCalled, "Ack function should not be called again")
}

// MockPublisher implements the Publisher interface for testing
type MockPublisher struct {
	mock.Mock
	closed bool
}

func (m *MockPublisher) Publish(ctx context.Context, topic string, data []byte, attributes map[string]string) (string, error) {
	args := m.Called(ctx, topic, data, attributes)
	return args.String(0), args.Error(1)
}

func (m *MockPublisher) PublishJSON(ctx context.Context, topic string, data interface{}, attributes map[string]string) (string, error) {
	args := m.Called(ctx, topic, data, attributes)
	return args.String(0), args.Error(1)
}

func (m *MockPublisher) Close() error {
	args := m.Called()
	m.closed = true
	return args.Error(0)
}

// MockSubscriber implements the Subscriber interface for testing
type MockSubscriber struct {
	mock.Mock
	closed bool
}

func (m *MockSubscriber) Subscribe(ctx context.Context, subscription string, handler MessageHandler) error {
	args := m.Called(ctx, subscription, handler)
	return args.Error(0)
}

func (m *MockSubscriber) Close() error {
	args := m.Called()
	m.closed = true
	return args.Error(0)
}

// MockMessageHandler implements the MessageHandler interface for testing
type MockMessageHandler struct {
	mock.Mock
	handledMessages []*Message
}

func (m *MockMessageHandler) HandleMessage(ctx context.Context, msg *Message) error {
	args := m.Called(ctx, msg)
	m.handledMessages = append(m.handledMessages, msg)
	return args.Error(0)
}

// MockPubSubClient implements the PubSubClient interface for testing
type MockPubSubClient struct {
	MockPublisher
	MockSubscriber
}

func (m *MockPubSubClient) Close() error {
	// For PubSubClient, we need to handle both Publisher and Subscriber close
	// In this case, we'll call both mock close methods
	err1 := m.MockPublisher.Close()
	err2 := m.MockSubscriber.Close()

	// Return the first error encountered
	if err1 != nil {
		return err1
	}
	return err2
}

// TestPublisher_Interface tests the Publisher interface implementation
func TestPublisher_Interface(t *testing.T) {
	mockPublisher := new(MockPublisher)
	ctx := context.Background()

	// Test Publish method
	t.Run("Publish method", func(t *testing.T) {
		topic := "test-topic"
		data := []byte("test data")
		attributes := map[string]string{"key": "value"}
		expectedMessageID := "msg-123"

		mockPublisher.On("Publish", ctx, topic, data, attributes).Return(expectedMessageID, nil)

		messageID, err := mockPublisher.Publish(ctx, topic, data, attributes)

		assert.NoError(t, err)
		assert.Equal(t, expectedMessageID, messageID)
		mockPublisher.AssertExpectations(t)
	})

	// Test PublishJSON method
	t.Run("PublishJSON method", func(t *testing.T) {
		topic := "test-topic"
		data := map[string]interface{}{"message": "hello", "count": 42}
		attributes := map[string]string{"type": "json"}
		expectedMessageID := "msg-456"

		mockPublisher.On("PublishJSON", ctx, topic, data, attributes).Return(expectedMessageID, nil)

		messageID, err := mockPublisher.PublishJSON(ctx, topic, data, attributes)

		assert.NoError(t, err)
		assert.Equal(t, expectedMessageID, messageID)
		mockPublisher.AssertExpectations(t)
	})

	// Test Close method
	t.Run("Close method", func(t *testing.T) {
		mockPublisher.On("Close").Return(nil)

		err := mockPublisher.Close()

		assert.NoError(t, err)
		assert.True(t, mockPublisher.closed)
		mockPublisher.AssertExpectations(t)
	})
}

// TestSubscriber_Interface tests the Subscriber interface implementation
func TestSubscriber_Interface(t *testing.T) {
	mockSubscriber := new(MockSubscriber)
	mockHandler := new(MockMessageHandler)
	ctx := context.Background()

	// Test Subscribe method
	t.Run("Subscribe method", func(t *testing.T) {
		subscription := "test-subscription"

		mockSubscriber.On("Subscribe", ctx, subscription, mockHandler).Return(nil)

		err := mockSubscriber.Subscribe(ctx, subscription, mockHandler)

		assert.NoError(t, err)
		mockSubscriber.AssertExpectations(t)
	})

	// Test Close method
	t.Run("Close method", func(t *testing.T) {
		mockSubscriber.On("Close").Return(nil)

		err := mockSubscriber.Close()

		assert.NoError(t, err)
		assert.True(t, mockSubscriber.closed)
		mockSubscriber.AssertExpectations(t)
	})
}

// TestMessageHandler_Interface tests the MessageHandler interface implementation
func TestMessageHandler_Interface(t *testing.T) {
	mockHandler := new(MockMessageHandler)
	ctx := context.Background()

	msg := &Message{
		ID:          "test-msg-id",
		Data:        []byte("test message"),
		Attributes:  map[string]string{"source": "test"},
		PublishTime: time.Now(),
	}

	t.Run("HandleMessage success", func(t *testing.T) {
		mockHandler.On("HandleMessage", ctx, msg).Return(nil)

		err := mockHandler.HandleMessage(ctx, msg)

		assert.NoError(t, err)
		assert.Len(t, mockHandler.handledMessages, 1)
		assert.Equal(t, msg, mockHandler.handledMessages[0])
		mockHandler.AssertExpectations(t)
	})

	t.Run("HandleMessage error", func(t *testing.T) {
		mockHandler2 := new(MockMessageHandler)
		expectedError := errors.New("handler processing error")

		mockHandler2.On("HandleMessage", ctx, msg).Return(expectedError)

		err := mockHandler2.HandleMessage(ctx, msg)

		assert.Error(t, err)
		assert.Equal(t, expectedError, err)
		mockHandler2.AssertExpectations(t)
	})
}

// TestPubSubClient_Interface tests the PubSubClient interface composition
func TestPubSubClient_Interface(t *testing.T) {
	mockClient := &MockPubSubClient{}
	ctx := context.Background()

	// Verify that PubSubClient can be used as both Publisher and Subscriber
	t.Run("Interface composition - Publisher methods", func(t *testing.T) {
		topic := "test-topic"
		data := []byte("test data")
		attributes := map[string]string{"key": "value"}
		expectedMessageID := "msg-789"

		mockClient.MockPublisher.On("Publish", ctx, topic, data, attributes).Return(expectedMessageID, nil)

		// Test that PubSubClient can be used as Publisher
		var publisher Publisher = mockClient
		messageID, err := publisher.Publish(ctx, topic, data, attributes)

		assert.NoError(t, err)
		assert.Equal(t, expectedMessageID, messageID)
	})

	t.Run("Interface composition - Subscriber methods", func(t *testing.T) {
		subscription := "test-subscription"
		mockHandler := new(MockMessageHandler)

		mockClient.MockSubscriber.On("Subscribe", ctx, subscription, mockHandler).Return(nil)

		// Test that PubSubClient can be used as Subscriber
		var subscriber Subscriber = mockClient
		err := subscriber.Subscribe(ctx, subscription, mockHandler)

		assert.NoError(t, err)
	})

	t.Run("Interface composition - Close method", func(t *testing.T) {
		mockClient2 := &MockPubSubClient{}

		// Mock both Publisher and Subscriber Close methods
		mockClient2.MockPublisher.On("Close").Return(nil)
		mockClient2.MockSubscriber.On("Close").Return(nil)

		err := mockClient2.Close()

		assert.NoError(t, err)
	})
}

// TestInterface_ErrorHandling tests error scenarios across interfaces
func TestInterface_ErrorHandling(t *testing.T) {
	ctx := context.Background()

	t.Run("Publisher errors", func(t *testing.T) {
		mockPublisher := new(MockPublisher)
		expectedError := errors.New("publish failed")

		mockPublisher.On("Publish", ctx, "topic", []byte("data"), mock.Anything).Return("", expectedError)

		messageID, err := mockPublisher.Publish(ctx, "topic", []byte("data"), nil)

		assert.Error(t, err)
		assert.Equal(t, expectedError, err)
		assert.Empty(t, messageID)
	})

	t.Run("Subscriber errors", func(t *testing.T) {
		mockSubscriber := new(MockSubscriber)
		mockHandler := new(MockMessageHandler)
		expectedError := errors.New("subscription failed")

		mockSubscriber.On("Subscribe", ctx, "subscription", mockHandler).Return(expectedError)

		err := mockSubscriber.Subscribe(ctx, "subscription", mockHandler)

		assert.Error(t, err)
		assert.Equal(t, expectedError, err)
	})

	t.Run("Close errors", func(t *testing.T) {
		mockClient := &MockPubSubClient{}
		expectedError := errors.New("close failed")

		mockClient.MockPublisher.On("Close").Return(expectedError)
		mockClient.MockSubscriber.On("Close").Return(nil)

		err := mockClient.Close()

		assert.Error(t, err)
		assert.Equal(t, expectedError, err)
	})
}

// TestInterface_NilSafety tests nil safety across interfaces
func TestInterface_NilSafety(t *testing.T) {
	t.Run("Message with nil Ack/Nack functions", func(t *testing.T) {
		msg := &Message{
			ID:   "test-msg",
			Data: []byte("test"),
			// Ack and Nack are nil
		}

		// These should not panic, but we expect them to be nil
		assert.Nil(t, msg.Ack)
		assert.Nil(t, msg.Nack)
	})

	t.Run("Empty attributes map", func(t *testing.T) {
		msg := &Message{
			ID:         "test-msg",
			Data:       []byte("test"),
			Attributes: nil, // nil map
		}

		assert.Nil(t, msg.Attributes)

		// Should be safe to check for values in nil map
		value := msg.Attributes["nonexistent"]
		assert.Empty(t, value)
	})
}

// TestInterface_ContextHandling tests context handling across interfaces
func TestInterface_ContextHandling(t *testing.T) {
	t.Run("Context cancellation", func(t *testing.T) {
		mockPublisher := new(MockPublisher)

		// Create a context that gets cancelled
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // Cancel immediately

		expectedError := context.Canceled
		mockPublisher.On("Publish", ctx, "topic", []byte("data"), mock.Anything).Return("", expectedError)

		_, err := mockPublisher.Publish(ctx, "topic", []byte("data"), nil)

		assert.Error(t, err)
		assert.Equal(t, context.Canceled, err)
	})

	t.Run("Context timeout", func(t *testing.T) {
		mockSubscriber := new(MockSubscriber)
		mockHandler := new(MockMessageHandler)

		// Create a context with timeout
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
		defer cancel()

		time.Sleep(2 * time.Millisecond) // Ensure timeout

		expectedError := context.DeadlineExceeded
		mockSubscriber.On("Subscribe", ctx, "subscription", mockHandler).Return(expectedError)

		err := mockSubscriber.Subscribe(ctx, "subscription", mockHandler)

		assert.Error(t, err)
		assert.Equal(t, context.DeadlineExceeded, err)
	})
}

// Benchmark tests for interface method calls
func BenchmarkPublisher_Publish(b *testing.B) {
	mockPublisher := new(MockPublisher)
	ctx := context.Background()
	topic := "benchmark-topic"
	data := []byte("benchmark data")

	mockPublisher.On("Publish", ctx, topic, data, mock.Anything).Return("msg-id", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = mockPublisher.Publish(ctx, topic, data, nil)
	}
}

func BenchmarkMessageHandler_HandleMessage(b *testing.B) {
	mockHandler := new(MockMessageHandler)
	ctx := context.Background()
	msg := &Message{
		ID:   "benchmark-msg",
		Data: []byte("benchmark message"),
	}

	mockHandler.On("HandleMessage", ctx, msg).Return(nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = mockHandler.HandleMessage(ctx, msg)
	}
}
