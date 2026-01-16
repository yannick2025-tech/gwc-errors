// Package errors 提供自定义错误类型和错误处理功能
package errors

import (
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
)

// Error 自定义错误类型
type Error struct {
	Code    int        // 错误码
	Message string     // 展示给用户的错误信息
	Stack   *[]uintptr // 调用栈
	Cause   error      // 错误链
}

// Error 实现 error 接口
func (e *Error) Error() string {
	// return e.Message
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// Format 实现 fmt.Formatter 接口，支持不同的打印格式
func (e *Error) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('#') {
			// JSON 格式输出
			if s.Flag('+') {
				// %#+v: JSON格式，包含所有错误链
				fmt.Fprint(s, e.toJSONWithAllCauses())
			} else if s.Flag('-') {
				// %#-v: JSON格式，包含最后一个错误
				fmt.Fprint(s, e.toJSONWithLastCause())
			} else {
				// %#v: 默认JSON格式
				fmt.Fprint(s, e.toJSON())
			}
		} else if s.Flag('+') {
			// %+v: 详细格式，包含所有错误链
			fmt.Fprint(s, e.toStringWithAllCauses())
		} else if s.Flag('-') {
			// %-v: 详细格式，包含最后一个错误
			fmt.Fprint(s, e.toStringWithLastCause())
		} else {
			// %v: 等同于 %s
			fmt.Fprint(s, e.Error())
		}
	case 's':
		// %s: 只返回错误码和用户信息
		fmt.Fprint(s, e.Error())
	default:
		fmt.Fprint(s, e.Error())
	}
}

// Unwrap 实现 errors.Unwrap 接口
func (e *Error) Unwrap() error {
	return e.Cause
}

// Is 实现 errors.Is 接口
func (e *Error) Is(target error) bool {
	if target == nil {
		return false
	}

	// 如果目标错误也是我们的自定义错误类型，比较错误码
	if targetError, ok := target.(*Error); ok {
		return e.Code == targetError.Code
	}

	// 否则使用默认比较
	return e == target
}

// As 实现 errors.As 接口
func (e *Error) As(target any) bool {
	if target == nil {
		return false
	}

	// 尝试转换为 *Error 类型
	if targetError, ok := target.(**Error); ok {
		if e.Code != 0 {
			*targetError = e
			return true
		}
	}

	return false
}

// captureStack 捕获调用栈
func captureStack(skip int) *[]uintptr {
	const depth = 32
	var pcs [depth]uintptr
	n := runtime.Callers(skip, pcs[:])
	stack := make([]uintptr, n)
	copy(stack, pcs[:n])
	return &stack
}

// formatStack 格式化调用栈
func (e *Error) formatStack() string {
	if e.Stack == nil || len(*e.Stack) == 0 {
		return ""
	}

	frames := runtime.CallersFrames(*e.Stack)
	var builder strings.Builder
	builder.WriteString("\nStack trace:\n")

	for {
		frame, more := frames.Next()
		builder.WriteString(fmt.Sprintf("  %s:%d %s\n", frame.File, frame.Line, frame.Function))
		if !more {
			break
		}
	}

	return builder.String()
}

// toStringWithLastCause 包含调用栈和最后一个错误的字符串格式
func (e *Error) toStringWithLastCause() string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("[%d] %s", e.Code, e.Message))

	if e.Stack != nil {
		builder.WriteString(e.formatStack())
	}

	if e.Cause != nil {
		builder.WriteString(fmt.Sprintf("\nCaused by: %s", e.Cause.Error()))
	}

	return builder.String()
}

// toStringWithAllCauses 包含调用栈和所有错误链的字符串格式
func (e *Error) toStringWithAllCauses() string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("[%d] %s", e.Code, e.Message))

	if e.Stack != nil {
		builder.WriteString(e.formatStack())
	}

	// 遍历所有错误链
	cause := e.Cause
	for cause != nil {
		builder.WriteString(fmt.Sprintf("\nCaused by: %s", cause.Error()))

		// 如果是我们的错误类型，继续向下查找
		if customErr, ok := cause.(*Error); ok {
			cause = customErr.Cause
		} else {
			// 如果支持 Unwrap，继续展开
			if unwrapper, ok := cause.(interface{ Unwrap() error }); ok {
				cause = unwrapper.Unwrap()
			} else {
				break
			}
		}
	}

	return builder.String()
}

// ErrorJSON JSON输出结构
type ErrorJSON struct {
	Code    int      `json:"code"`
	Message string   `json:"message"`
	Stack   []string `json:"stack,omitempty"`
	Cause   string   `json:"cause,omitempty"`
	Causes  []string `json:"causes,omitempty"`
}

// toJSON 基础JSON格式
func (e *Error) toJSON() string {
	errJSON := ErrorJSON{
		Code:    e.Code,
		Message: e.Message,
	}

	if e.Stack != nil {
		errJSON.Stack = e.getStackStrings()
	}

	data, _ := json.Marshal(errJSON)
	return string(data)
}

// toJSONWithLastCause 包含最后一个错误的JSON格式
func (e *Error) toJSONWithLastCause() string {
	errJSON := ErrorJSON{
		Code:    e.Code,
		Message: e.Message,
	}

	if e.Stack != nil {
		errJSON.Stack = e.getStackStrings()
	}

	if e.Cause != nil {
		errJSON.Cause = e.Cause.Error()
	}

	data, _ := json.Marshal(errJSON)
	return string(data)
}

// toJSONWithAllCauses 包含所有错误链的JSON格式
func (e *Error) toJSONWithAllCauses() string {
	errJSON := ErrorJSON{
		Code:    e.Code,
		Message: e.Message,
	}

	if e.Stack != nil {
		errJSON.Stack = e.getStackStrings()
	}

	// 收集所有错误链
	var causes []string
	cause := e.Cause
	for cause != nil {
		causes = append(causes, cause.Error())

		if customErr, ok := cause.(*Error); ok {
			cause = customErr.Cause
		} else {
			if unwrapper, ok := cause.(interface{ Unwrap() error }); ok {
				cause = unwrapper.Unwrap()
			} else {
				break
			}
		}
	}

	if len(causes) > 0 {
		errJSON.Causes = causes
	}

	data, _ := json.Marshal(errJSON)
	return string(data)
}

// WithLang 设置错误的语言
func (e *Error) WithLang(lang string) *Error {
	message := GetErrorMessage(e.Code, lang)
	return &Error{
		Code:    e.Code,
		Message: message,
		Stack:   e.Stack, // 复用已有的调用栈
		Cause:   e.Cause,
	}
}

// WithMessage 设置自定义错误消息
func (e *Error) WithMessage(message string) *Error {
	return &Error{
		Code:    e.Code,
		Message: message,
		Stack:   e.Stack, // 复用已有的调用栈
		Cause:   e.Cause,
	}
}

// WithMessagef 设置格式化的自定义错误消息
func (e *Error) WithMessagef(format string, args ...any) *Error {
	return &Error{
		Code:    e.Code,
		Message: fmt.Sprintf(format, args...),
		Stack:   e.Stack, // 复用已有的调用栈
		Cause:   e.Cause,
	}
}

// WrapError 包装其他错误
func (e *Error) WrapError(cause error, message string) *Error {
	return &Error{
		Code:    e.Code,
		Message: message,
		Stack:   e.Stack, // 复用已有的调用栈
		Cause:   cause,
	}
}

// WrapErrorf 包装其他错误（格式化消息）
func (e *Error) WrapErrorf(cause error, format string, args ...any) *Error {
	return &Error{
		Code:    e.Code,
		Message: fmt.Sprintf(format, args...),
		Stack:   e.Stack, // 复用已有的调用栈
		Cause:   cause,
	}
}

// WithContext 添加上下文信息（不改变原始错误）
func (e *Error) WithContext(context string) *Error {
	newMessage := fmt.Sprintf("%s: %s", context, e.Message)
	return &Error{
		Code:    e.Code,
		Message: newMessage,
		Stack:   e.Stack, // 复用已有的调用栈
		Cause:   e.Cause,
	}
}

// Clone 克隆错误（用于安全的修改）
func (e *Error) Clone() *Error {
	return &Error{
		Code:    e.Code,
		Message: e.Message,
		Stack:   e.Stack, // 调用栈可以共享，因为它是不可变的
		Cause:   e.Cause,
	}
}

// getStackStrings 获取调用栈字符串数组
func (e *Error) getStackStrings() []string {
	if e.Stack == nil || len(*e.Stack) == 0 {
		return nil
	}

	frames := runtime.CallersFrames(*e.Stack)
	var stackStrings []string

	for {
		frame, more := frames.Next()
		stackStrings = append(stackStrings, fmt.Sprintf("%s:%d %s", frame.File, frame.Line, frame.Function))
		if !more {
			break
		}
	}

	return stackStrings
}
