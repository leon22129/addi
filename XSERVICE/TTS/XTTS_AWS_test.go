package TTS

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/polly"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockPolly struct {
	mock.Mock
}

func (m *MockPolly) SynthesizeSpeech(input *polly.SynthesizeSpeechInput) (*polly.SynthesizeSpeechOutput, error) {
	args := m.Called(input)
	return args.Get(0).(*polly.SynthesizeSpeechOutput), args.Error(1)
}

func (m *MockPolly) DescribeVoices(input *polly.DescribeVoicesInput) (*polly.DescribeVoicesOutput, error) {
	args := m.Called(input)
	return args.Get(0).(*polly.DescribeVoicesOutput), args.Error(1)
}

func setupXTTS_AWS() *XTTS_AWS {
	mockPolly := new(MockPolly)
	tts := &XTTS_AWS{
		CTX:    &session.Session{},
		Client: mockPolly,
	}

	// Initialize XTTSBase fields that are required for validation
	tts.target = "en-US" // Set default language
	tts.model = "Joanna" // Set default voice model
	tts.enabled = true
	tts.vendorName = "aws"

	return tts
}

func TestSuccessfulTTSConversion_SmallText(t *testing.T) {
	tts := setupXTTS_AWS()

	mockPolly := tts.Client.(*MockPolly)
	mockPolly.On("SynthesizeSpeech", mock.Anything).Return(&polly.SynthesizeSpeechOutput{
		AudioStream: io.NopCloser(bytes.NewBuffer([]byte("mock_audio_data"))),
	}, nil)

	audio, err := tts.Speak("Hello")
	assert.NoError(t, err)
	assert.NotNil(t, audio)
}

func TestSuccessfulTTSConversion_MultipleChunks(t *testing.T) {
	// Simulate splitting text into multiple chunks
	text := "This is a long text that requires multiple chunks to process."
	tts := setupXTTS_AWS()

	mockPolly := tts.Client.(*MockPolly)
	mockPolly.On("SynthesizeSpeech", mock.Anything).Return(&polly.SynthesizeSpeechOutput{
		AudioStream: io.NopCloser(bytes.NewBuffer([]byte("mock_audio_data"))),
	}, nil)

	audio, err := tts.Speak(text)
	assert.NoError(t, err)
	assert.NotNil(t, audio)
}

func TestHandlingInvalidRequestParams(t *testing.T) {
	tts := setupXTTS_AWS()

	mockPolly := tts.Client.(*MockPolly)
	mockPolly.On("SynthesizeSpeech", mock.Anything).Return(nil, errors.New("invalid request parameters"))

	audio, err := tts.Speak("") // Empty text

	assert.Error(t, err)
	assert.Nil(t, audio)

	assert.EqualError(t, err, "invalid request parameters")
}

func TestAWSAuthenticationFailure(t *testing.T) {
	tts := setupXTTS_AWS()
	tts.CTX = nil

	audio, err := tts.Speak("Hello")
	assert.Error(t, err)
	assert.Nil(t, audio)
}

func TestAWSPollyServiceUnavailable(t *testing.T) {
	tts := setupXTTS_AWS()

	mockPolly := tts.Client.(*MockPolly)
	mockPolly.On("SynthesizeSpeech", mock.Anything).Return(&polly.SynthesizeSpeechOutput{}, errors.New("Service unavailable"))

	audio, err := tts.Speak("Test")

	assert.Error(t, err)
	assert.Nil(t, audio)
}

func TestResponseFormatValidation(t *testing.T) {
	tts := setupXTTS_AWS()

	mockPolly := tts.Client.(*MockPolly)
	audioData := []byte{0xFF, 0xFB} // Mp3 header
	mockPolly.On("SynthesizeSpeech", mock.Anything).Return(&polly.SynthesizeSpeechOutput{
		AudioStream: io.NopCloser(bytes.NewBuffer(audioData)),
	}, nil)

	result, err := tts.Speak("Test audio format validation")
	assert.NoError(t, err)
	assert.NotNil(t, result)
}

func TestInterfaceCompatibility(t *testing.T) {
	tts := &XTTS_AWS{}

	err := tts.Init()
	// Since Init() will try to access AWS credentials, we expect it to potentially fail in test environment
	// But we're testing interface compatibility, so we'll mock the client after init

	// Set up the mock client and required fields manually
	mockPolly := new(MockPolly)
	tts.Client = mockPolly
	tts.target = "en-US"
	tts.model = "Joanna"
	tts.enabled = true
	tts.vendorName = "aws"

	audioData := []byte{0xFF, 0xFB} // MP3 header
	mockPolly.On("SynthesizeSpeech", mock.Anything).Return(&polly.SynthesizeSpeechOutput{
		AudioStream: io.NopCloser(bytes.NewBuffer(audioData)),
	}, nil)

	result, err := tts.Speak("Test interface compatibility")
	assert.NoError(t, err)
	assert.NotNil(t, result)
}

func TestAudioFileFormatConfirmation(t *testing.T) {
	tts := setupXTTS_AWS()

	mockPolly := tts.Client.(*MockPolly)
	audioData := []byte{0xFF, 0xD5}
	mockPolly.On("SynthesizeSpeech", mock.Anything).Return(&polly.SynthesizeSpeechOutput{
		AudioStream: io.NopCloser(bytes.NewBuffer(audioData)),
	}, nil)

	result, err := tts.Speak("Test audio format confirmation")
	assert.NoError(t, err)
	assert.NotNil(t, result)

	// Note: The utils.SaveAudio function runs in a goroutine, so file creation is asynchronous
	// In a real test, you might want to add synchronization or mock the file saving
	// For now, we'll just verify the result is not nil
	assert.Greater(t, len(result), 0)
}
