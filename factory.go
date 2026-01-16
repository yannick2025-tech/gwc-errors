package errors

import (
	"fmt"
)

// New create *Error
func New(code int, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Stack:   captureStack(3),
		Cause:   nil,
	}
}

// Newf create *Error with formatted string and args
func Newf(code int, format string, args ...any) *Error {
	return &Error{
		Code:    code,
		Message: fmt.Sprintf(format, args...),
		Stack:   captureStack(3),
		Cause:   nil,
	}
}

// NewOnlyWithCode create *Error only with error code.
// You can use SetErrorMessage to set the message later.
func NewOnlyWithCode(code int) *Error {
	return &Error{
		Code:    code,
		Message: "",
		Stack:   captureStack(3),
		Cause:   nil,
	}
}

// NewWithCause 创建带原因的错误
func NewWithCause(code int, message string, cause error) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Stack:   captureStack(3),
		Cause:   cause,
	}
}

// NewfWithCause 创建带原因的错误（格式化）
func NewfWithCause(code int, cause error, format string, args ...any) *Error {
	return &Error{
		Code:    code,
		Message: fmt.Sprintf(format, args...),
		Stack:   captureStack(3),
		Cause:   cause,
	}
}

// Wrap 包装已有的错误，添加额外信息
func Wrap(err error, code int, message string) *Error {
	if err == nil {
		return nil
	}

	return &Error{
		Code:    code,
		Message: message,
		Stack:   captureStack(3),
		Cause:   err,
	}
}

// Wrapf 包装已有的错误，添加格式化的额外信息
func Wrapf(err error, code int, format string, args ...any) *Error {
	if err == nil {
		return nil
	}

	return &Error{
		Code:    code,
		Message: fmt.Sprintf(format, args...),
		Stack:   captureStack(3),
		Cause:   err,
	}
}

// WithStack 为已有错误添加调用栈信息
func WithStack(err error) *Error {
	if err == nil {
		return nil
	}

	// 如果已经是我们的错误类型，直接返回
	if customErr, ok := err.(*Error); ok {
		return customErr
	}

	// 否则包装为我们的错误类型
	return &Error{
		Code:    0, // 未知错误码
		Message: err.Error(),
		Stack:   captureStack(3),
		Cause:   err,
	}
}

// 多语言支持的错误创建函数

// NewWithLang 创建支持多语言的错误
func NewWithLang(code int, lang string) *Error {
	message := GetErrorMessage(code, lang)
	return &Error{
		Code:    code,
		Message: message,
		Stack:   captureStack(3),
		Cause:   nil,
	}
}

// NewfWithLang 创建支持多语言的格式化错误
func NewfWithLang(code int, lang string, args ...any) *Error {
	message := GetErrorMessage(code, lang)
	if len(args) > 0 {
		message = fmt.Sprintf(message, args...)
	}
	return &Error{
		Code:    code,
		Message: message,
		Stack:   captureStack(3),
		Cause:   nil,
	}
}

// WrapWithLang 包装错误并使用多语言消息
func WrapWithLang(err error, code int, lang string) *Error {
	if err == nil {
		return nil
	}

	message := GetErrorMessage(code, lang)
	return &Error{
		Code:    code,
		Message: message,
		Stack:   captureStack(3),
		Cause:   err,
	}
}

// WrapfWithLang 包装错误并使用多语言格式化消息
func WrapfWithLang(err error, code int, lang string, args ...any) *Error {
	if err == nil {
		return nil
	}

	message := GetErrorMessage(code, lang)
	if len(args) > 0 {
		message = fmt.Sprintf(message, args...)
	}
	return &Error{
		Code:    code,
		Message: message,
		Stack:   captureStack(3),
		Cause:   err,
	}
}

// NewBadRequest 创建400错误
func NewBadRequest(message string) *Error {
	if message == "" {
		message = GetErrorMessage(ErrCodeBadRequest, "zh-CN")
	}
	return New(ErrCodeBadRequest, message)
}

// NewBadRequestf 创建格式化的400错误
func NewBadRequestf(format string, args ...any) *Error {
	return Newf(ErrCodeBadRequest, format, args...)
}

// NewUnauthorized 创建401错误
func NewUnauthorized(message string) *Error {
	if message == "" {
		message = GetErrorMessage(ErrCodeUnauthorized, "zh-CN")
	}
	return New(ErrCodeUnauthorized, message)
}

// NewForbidden 创建403错误
func NewForbidden(message string) *Error {
	if message == "" {
		message = GetErrorMessage(ErrCodeForbidden, "zh-CN")
	}
	return New(ErrCodeForbidden, message)
}

// NewInternalServer 创建500错误
func NewInternalServer(message string) *Error {
	if message == "" {
		message = GetErrorMessage(ErrCodeInternalServer, "zh-CN")
	}
	return New(ErrCodeInternalServer, message)
}

// NewServiceUnavailable 创建503错误
func NewServiceUnavailable(message string) *Error {
	if message == "" {
		message = GetErrorMessage(ErrCodeServiceUnavailable, "zh-CN")
	}
	return New(ErrCodeServiceUnavailable, message)
}

// NewGatewayTimeout 创建504错误
func NewGatewayTimeout(message string) *Error {
	if message == "" {
		message = GetErrorMessage(ErrCodeGatewayTimeout, "zh-CN")
	}
	return New(ErrCodeGatewayTimeout, message)
}

// RegisterMessages 注册一组错误消息到全局消息提供者
func RegisterMessages(lang string, messages map[int]string) {
	if provider, ok := globalMessageProvider.(*DefaultMessageProvider); ok {
		if provider.messages[lang] == nil {
			provider.messages[lang] = make(map[int]string)
		}
		for code, message := range messages {
			provider.messages[lang][code] = message
		}
	}
}

// RegisterMessage 注册单个错误消息到全局消息提供者
func RegisterMessage(lang string, code int, message string) {
	if provider, ok := globalMessageProvider.(*DefaultMessageProvider); ok {
		if provider.messages[lang] == nil {
			provider.messages[lang] = make(map[int]string)
		}
		provider.messages[lang][code] = message
	}
}

// GetGlobalMessageProvider 获取全局消息提供者（用于代码生成）
func GetGlobalMessageProvider() MessageProvider {
	return getGlobalMessageProvider()
}

// getGlobalMessageProvider 获取全局消息提供者（内部使用）
func getGlobalMessageProvider() MessageProvider {
	return globalMessageProvider
}
