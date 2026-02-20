package TRANSLATION

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/translate"
	"github.com/aws/aws-sdk-go/service/translate/translateiface"
	"github.com/stretchr/testify/assert"
)

type MockTranslateClient struct {
	translateiface.TranslateAPI
	MockTranslateFunc func(*translate.TextInput) (*translate.TextOutput, error)
}

func (m *MockTranslateClient) Text(input *translate.TextInput) (*translate.TextOutput, error) {
	if m.MockTranslateFunc != nil {
		return m.MockTranslateFunc(input)
	}
	return nil, errors.New("mock function not set")
}

func TestAWSInit(t *testing.T) {
	x := &XTRANSLATE_AWS{}
	x.ProjectID_Set("1:2")
	err := x.Init()
	assert.Nil(t, err, "Expected no error during Init")
}

func TestAWSTranslate_Success(t *testing.T) {
	mockSvc := &MockTranslateClient{
		MockTranslateFunc: func(input *translate.TextInput) (*translate.TextOutput, error) {
			return &translate.TextOutput{TranslatedText: aws.String("Bonjour")}, nil
		},
	}

	x := &XTRANSLATE_AWS{
		translator: mockSvc,
	}
	x.enabled = true
	err, result := x.Translate("Hello")
	assert.Nil(t, err, "Expected no error")
	assert.Equal(t, "Bonjour", result, "Expected translated text to be 'Bonjour'")
}

func TestAWSTranslate_SpecialCharacters(t *testing.T) {
	mockSvc := &MockTranslateClient{
		MockTranslateFunc: func(input *translate.TextInput) (*translate.TextOutput, error) {
			return &translate.TextOutput{TranslatedText: aws.String("¡Hola! ¿Cómo estás?")}, nil
		},
	}

	x := &XTRANSLATE_AWS{
		translator: mockSvc,
	}
	x.enabled = true

	err, result := x.Translate("Hello! How are you?")
	assert.Nil(t, err, "Expected no error")
	assert.Equal(t, "¡Hola! ¿Cómo estás?", result, "Expected translation with proper formatting")
}

func TestAWSTranslate_InvalidLanguage(t *testing.T) {
	mockSvc := &MockTranslateClient{
		MockTranslateFunc: func(input *translate.TextInput) (*translate.TextOutput, error) {
			return nil, errors.New("InvalidRequestException: Unsupported language")
		},
	}

	x := &XTRANSLATE_AWS{
		translator: mockSvc,
	}
	x.enabled = true

	err, result := x.Translate("Hello")
	assert.NotNil(t, err, "Expected an error for unsupported language")
	assert.Equal(t, "", result, "Expected an empty result for invalid language")
}

func TestAWSTranslate_AuthFailure(t *testing.T) {
	mockSvc := &MockTranslateClient{
		MockTranslateFunc: func(input *translate.TextInput) (*translate.TextOutput, error) {
			return nil, errors.New("EmptyStaticCreds: AWS credentials not provided")
		},
	}

	x := &XTRANSLATE_AWS{
		translator: mockSvc,
	}
	x.enabled = true

	err, _ := x.Translate("Hello")
	assert.NotNil(t, err, "Expected an error due to authentication failure")
	assert.Contains(t, err.Error(), "aws credentials are missing")
}

func TestAWSTranslate_Retry(t *testing.T) {
	callCount := 1
	maxRetries := 3

	mockSvc := &MockTranslateClient{}
	mockSvc.MockTranslateFunc = func(input *translate.TextInput) (*translate.TextOutput, error) {
		if callCount < maxRetries {
			callCount++
			return nil, errors.New("TooManyRequestsException: AWS rate limiting")
		}
		return &translate.TextOutput{TranslatedText: aws.String("Hola")}, nil
	}

	x := &XTRANSLATE_AWS{}
	x.ProjectID_Set("1:2")
	x.enabled = true
	x.sourceL = "en"
	x.targetL = "es"
	x.Init()
	x.translator = mockSvc
	err, _ := x.Translate("Hello")
	assert.NotNil(t, err, "Expected an error for empty text")
	err, _ = x.Translate("Hello")
	assert.NotNil(t, err, "Expected an error for empty text")
	err, result := x.Translate("Hello")
	assert.Nil(t, err, "Expected an error for empty text")
	assert.Equal(t, "Hola", result, "Expected formatted translation")
}

func TestAWSTranslate_EmptyText(t *testing.T) {
	x := &XTRANSLATE_AWS{}
	x.enabled = true

	err, result := x.Translate("")
	assert.NotNil(t, err, "Expected an error for empty text")
	assert.Equal(t, "", result, "Expected empty result for empty input")
}

func TestAWSTranslate_PreserveFormatting(t *testing.T) {
	mockSvc := &MockTranslateClient{
		MockTranslateFunc: func(input *translate.TextInput) (*translate.TextOutput, error) {
			return &translate.TextOutput{TranslatedText: aws.String("Hola,\nEsto es una prueba.")}, nil
		},
	}

	x := &XTRANSLATE_AWS{
		translator: mockSvc,
	}
	x.enabled = true

	err, result := x.Translate("Hello,\nThis is a test.")
	assert.Nil(t, err, "Expected no error")
	assert.Equal(t, "Hola,\nEsto es una prueba.", result, "Expected formatted translation")
}
