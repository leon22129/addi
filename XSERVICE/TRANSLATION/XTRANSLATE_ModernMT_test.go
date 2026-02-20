package TRANSLATION

import (
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/modernmt/modernmt-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockMMTAPI struct {
	mock.Mock
}

func (m *MockMMTAPI) Translate(source string, target string, text string, options *modernmt.TranslateOptions) (modernmt.Translation, error) {
	args := m.Called(source, target, text, options)
	return args.Get(0).(modernmt.Translation), args.Error(1)
}

func (m *MockMMTAPI) ListSupportedLanguages() ([]string, error) {
	args := m.Called()
	return args.Get(0).([]string), args.Error(1)
}

func TestModernMTTranslate_Success_From_EN_TO_ES(t *testing.T) {
	mockClient := new(MockMMTAPI)

	mockClient.On("Translate", "en", "es", "Hello world", (*modernmt.TranslateOptions)(nil)).Return(
		modernmt.Translation{Translation: "Hola mundo"}, nil,
	)

	translator := &XTRANSLATE_ModernMT{
		XTRANSLATEBase: XTRANSLATEBase{
			sourceL: "en",
			targetL: "es",
			enabled: true,
		},
		client: mockClient,
	}
	err, result := translator.Translate("Hello world")

	assert.Nil(t, err)
	assert.Equal(t, "Hola mundo", result)

	mockClient.AssertExpectations(t)
}

func TestModernMTTranslate_Success_From_ES_TO_EN(t *testing.T) {
	mockClient := new(MockMMTAPI)

	mockClient.On("Translate", "es", "en", "Hola mundo", (*modernmt.TranslateOptions)(nil)).Return(
		modernmt.Translation{Translation: "Hello world"}, nil,
	)

	translator := &XTRANSLATE_ModernMT{
		XTRANSLATEBase: XTRANSLATEBase{
			sourceL: "es",
			targetL: "en",
			enabled: true,
		},
		client: mockClient,
	}
	err, result := translator.Translate("Hola mundo")

	assert.Nil(t, err)
	assert.Equal(t, "Hello world", result)

	mockClient.AssertExpectations(t)
}

func TestModernMTTranslate_InvalidSourceLanguage(t *testing.T) {
	mockClient := new(MockMMTAPI)

	mockClient.On("Translate", "invalid", "en", "Hello world", (*modernmt.TranslateOptions)(nil)).Return(
		modernmt.Translation{}, modernmt.APIError{Status: 400, Message: "Invalid source language code"},
	)

	translator := &XTRANSLATE_ModernMT{
		XTRANSLATEBase: XTRANSLATEBase{
			sourceL: "invalid",
			targetL: "en",
			enabled: true,
		},
		client: mockClient,
	}
	err, result := translator.Translate("Hello world")

	assert.NotNil(t, err)
	assert.Equal(t, "", result)
	mockClient.AssertExpectations(t)
}

func TestModernMTTranslate_InvalidTargetLanguage(t *testing.T) {
	mockClient := new(MockMMTAPI)

	mockClient.On("Translate", "en", "invalid", "Hello world", (*modernmt.TranslateOptions)(nil)).Return(
		modernmt.Translation{}, modernmt.APIError{Status: 400, Message: "Invalid target language code"},
	)

	translator := &XTRANSLATE_ModernMT{
		XTRANSLATEBase: XTRANSLATEBase{
			sourceL: "en",
			targetL: "invalid",
			enabled: true,
		},
		client: mockClient,
	}
	err, result := translator.Translate("Hello world")

	assert.NotNil(t, err)
	assert.Equal(t, "", result)
	mockClient.AssertExpectations(t)
}

func TestModernMTTranslate_EmptyText(t *testing.T) {
	mockClient := new(MockMMTAPI)
	translator := &XTRANSLATE_ModernMT{
		XTRANSLATEBase: XTRANSLATEBase{
			enabled: true,
		},
		client: mockClient,
	}

	err, result := translator.Translate("")
	assert.Nil(t, err)
	assert.Equal(t, "", result)

	mockClient.AssertNotCalled(t, "Translate")
}

func TestModernMTTranslate_NetworkTimeout(t *testing.T) {
	mockClient := new(MockMMTAPI)

	mockClient.On("Translate", "en", "es", "Hello world", (*modernmt.TranslateOptions)(nil)).Return(
		modernmt.Translation{}, &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("timeout")},
	)

	translator := &XTRANSLATE_ModernMT{
		XTRANSLATEBase: XTRANSLATEBase{
			sourceL: "en",
			targetL: "es",
			enabled: true,
		},
		client: mockClient,
	}
	err, result := translator.Translate("Hello world")

	assert.NotNil(t, err)
	assert.Equal(t, "", result)
	mockClient.AssertExpectations(t)
}

func TestModernMTTranslate_AuthenticationFailure(t *testing.T) {
	mockClient := new(MockMMTAPI)

	mockClient.On("Translate", "en", "es", "Hello world", (*modernmt.TranslateOptions)(nil)).Return(
		modernmt.Translation{}, modernmt.APIError{Status: 401, Message: "Invalid API key"},
	).Once()

	translator := &XTRANSLATE_ModernMT{
		XTRANSLATEBase: XTRANSLATEBase{
			sourceL: "en",
			targetL: "es",
			enabled: true,
		},
		client: mockClient,
	}

	startTime := time.Now()
	err, result := translator.Translate("Hello world")
	duration := time.Since(startTime)

	assert.NotNil(t, err)
	assert.Equal(t, "", result)

	assert.Less(t, duration.Milliseconds(), int64(50))

	mockClient.AssertNumberOfCalls(t, "Translate", 1)
	mockClient.AssertExpectations(t)
}

func TestModernMTTranslate_RateLimiting(t *testing.T) {
	mockClient := new(MockMMTAPI)

	mockClient.On("Translate", "en", "es", "Hello world", (*modernmt.TranslateOptions)(nil)).Return(
		modernmt.Translation{}, modernmt.APIError{Status: 429, Message: "Rate limit exceeded"},
	).Once()

	mockClient.On("Translate", "en", "es", "Hello world", (*modernmt.TranslateOptions)(nil)).Return(
		modernmt.Translation{}, modernmt.APIError{Status: 429, Message: "Rate limit exceeded"},
	).Once()

	mockClient.On("Translate", "en", "es", "Hello world", (*modernmt.TranslateOptions)(nil)).Return(
		modernmt.Translation{Translation: "Hola mundo"}, nil,
	).Once()

	translator := &XTRANSLATE_ModernMT{
		XTRANSLATEBase: XTRANSLATEBase{
			sourceL: "en",
			targetL: "es",
			enabled: true,
		},
		client: mockClient,
	}

	err, result := translator.Translate("Hello world")

	assert.Nil(t, err)
	assert.Equal(t, "Hola mundo", result)

	mockClient.AssertNumberOfCalls(t, "Translate", 3)
	mockClient.AssertExpectations(t)
}

func TestModernMTTranslate_MalformedResponse(t *testing.T) {
	mockClient := new(MockMMTAPI)

	mockClient.On("Translate", "en", "es", "Hello world", (*modernmt.TranslateOptions)(nil)).Return(
		modernmt.Translation{Translation: ""}, modernmt.APIError{Status: 500, Message: "Malformed response from server"},
	)

	translator := &XTRANSLATE_ModernMT{
		XTRANSLATEBase: XTRANSLATEBase{
			sourceL: "en",
			targetL: "es",
			enabled: true,
		},
		client: mockClient,
	}
	err, result := translator.Translate("Hello world")

	assert.NotNil(t, err)
	assert.Equal(t, "", result)
	mockClient.AssertExpectations(t)
}

func TestModernMTTranslate_SpecialCharacters(t *testing.T) {
	mockClient := new(MockMMTAPI)

	specialText := "Hello © world!  привет мир"
	expectedTranslation := "¡Hola © mundo! hola mundo"

	mockClient.On("Translate", "en", "es", specialText, (*modernmt.TranslateOptions)(nil)).Return(
		modernmt.Translation{Translation: expectedTranslation}, nil,
	)

	translator := &XTRANSLATE_ModernMT{
		XTRANSLATEBase: XTRANSLATEBase{
			sourceL: "en",
			targetL: "es",
			enabled: true,
		},
		client: mockClient,
	}
	err, result := translator.Translate(specialText)

	assert.Nil(t, err)
	assert.Equal(t, expectedTranslation, result)
	mockClient.AssertExpectations(t)
}

func TestModernMTTranslate_BatchTranslation(t *testing.T) {
	mockClient := new(MockMMTAPI)

	texts := []string{
		"Hello",
		"World",
		"How are you?",
	}
	translations := []string{
		"Hola",
		"Mundo",
		"¿Cómo estás?",
	}

	for i := range texts {
		mockClient.On("Translate", "en", "es", texts[i], (*modernmt.TranslateOptions)(nil)).Return(
			modernmt.Translation{Translation: translations[i]}, nil,
		)
	}

	translator := &XTRANSLATE_ModernMT{
		XTRANSLATEBase: XTRANSLATEBase{
			sourceL: "en",
			targetL: "es",
			enabled: true,
		},
		client: mockClient,
	}

	for i, text := range texts {
		err, result := translator.Translate(text)
		assert.Nil(t, err)
		assert.Equal(t, translations[i], result)
	}

	mockClient.AssertExpectations(t)
}

func TestModernMTTranslate_ConcurrentRequests(t *testing.T) {
	mockClient := new(MockMMTAPI)

	texts := []string{
		"Hello",
		"World",
		"How are you?",
		"Good morning",
		"Good night",
	}
	translations := []string{
		"Hola",
		"Mundo",
		"¿Cómo estás?",
		"Buenos días",
		"Buenas noches",
	}

	for i := range texts {
		mockClient.On("Translate", "en", "es", texts[i], (*modernmt.TranslateOptions)(nil)).Return(
			modernmt.Translation{Translation: translations[i]}, nil,
		)
	}

	translator := &XTRANSLATE_ModernMT{
		XTRANSLATEBase: XTRANSLATEBase{
			sourceL: "en",
			targetL: "es",
			enabled: true,
		},
		client: mockClient,
	}

	var wg sync.WaitGroup
	results := make(map[string]string)
	var mutex sync.Mutex

	for i, text := range texts {
		wg.Add(1)
		go func(idx int, txt string) {
			defer wg.Done()
			err, result := translator.Translate(txt)
			assert.Nil(t, err)
			mutex.Lock()
			results[txt] = result
			mutex.Unlock()
		}(i, text)
	}

	wg.Wait()

	assert.Equal(t, len(texts), len(results))
	for i, text := range texts {
		assert.Equal(t, translations[i], results[text])
	}

	mockClient.AssertExpectations(t)
}
