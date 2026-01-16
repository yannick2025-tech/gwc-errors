package errors

import (
	"fmt"
)

// Language constants for use with the message provider.
const (
	Chinese    string = "zh-CN"
	USAEnglish string = "en-US"
	Japanese   string = "ja-JP"
)

// BusinessCodeBuilder helps build a structured business error code.
type BusinessCodeBuilder struct {
	ServiceCode int // e.g., 100 for User Service
	ModuleCode  int // e.g., 10 for Auth Module
}

// NewBusinessCodeBuilder creates a new BusinessCodeBuilder.
func NewBusinessCodeBuilder(serviceCode, moduleCode int) *BusinessCodeBuilder {
	return &BusinessCodeBuilder{
		ServiceCode: serviceCode,
		ModuleCode:  moduleCode,
	}
}

// Build combines the service code, module code, and a specific error code
// into a single structured integer.
// errorCode is typically between 1 and 9999.
func (b *BusinessCodeBuilder) Build(errorCode int) int {
	return b.ServiceCode*10000000 + b.ModuleCode*10000 + errorCode
}

// --- Message Provider Logic ---

// MessageProvider defines the interface for a multilingual error message provider.
type MessageProvider interface {
	GetMessage(code int, lang string) string
}

// DefaultMessageProvider is the default, in-memory implementation of MessageProvider.
type DefaultMessageProvider struct {
	messages map[string]map[int]string
}

// NewDefaultMessageProvider creates a new, empty DefaultMessageProvider.
func NewDefaultMessageProvider() *DefaultMessageProvider {
	return &DefaultMessageProvider{
		messages: make(map[string]map[int]string),
	}
}

// GetMessage returns an error message for the given code and language.
// It falls back to "en-US" if the specified language or message is not found.
func (p *DefaultMessageProvider) GetMessage(code int, lang string) string {
	if langMessages, exists := p.messages[lang]; exists {
		if message, exists := langMessages[code]; exists {
			return message
		}
	}

	// Fallback to English if the specified language or message is not found.
	if lang != USAEnglish {
		if message, exists := p.messages[USAEnglish][code]; exists {
			return message
		}
	}

	// Return a default error if no message is found at all.
	return fmt.Sprintf("message not found for code: %d, lang: %s", code, lang)
}

// SetMessages registers a batch of messages for a given language.
// This is intended to be used by the consuming application to register its error messages.
func (p *DefaultMessageProvider) SetMessages(lang string, messages map[int]string) {
	if p.messages[lang] == nil {
		p.messages[lang] = make(map[int]string)
	}
	for code, message := range messages {
		p.messages[lang][code] = message
	}
}

// global message provider instance
var globalMessageProvider MessageProvider = NewDefaultMessageProvider()

// SetMessageProvider allows the consuming application to replace the default
// message provider with a custom implementation (e.g., one that reads from a database or file).
func SetMessageProvider(provider MessageProvider) {
	globalMessageProvider = provider
}

// GetErrorMessage retrieves a message from the globally configured provider.
// This is used internally by the error factory functions.
func GetErrorMessage(code int, lang string) string {
	return globalMessageProvider.GetMessage(code, lang)
}

// GetDefaultMessageProvider returns the default global message provider instance.
// This is useful for applications that need to register messages
// with the default provider.
func GetDefaultMessageProvider() *DefaultMessageProvider {
	if provider, ok := globalMessageProvider.(*DefaultMessageProvider); ok {
		return provider
	}
	// This case should ideally not happen if SetMessageProvider is used with a different type.
	// We return a new one to prevent a nil pointer dereference.
	newProvider := NewDefaultMessageProvider()
	globalMessageProvider = newProvider
	return newProvider
}
