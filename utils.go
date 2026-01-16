package errors

import (
	"errors"
	"fmt"
)

// Is 检查错误是否匹配目标错误
func Is(err, target error) bool {
	return errors.Is(err, target)
}

// As 尝试将错误转换为指定类型
func As(err error, target any) bool {
	return errors.As(err, target)
}

// Unwrap 展开错误
func Unwrap(err error) error {
	return errors.Unwrap(err)
}

// GetCode 从错误中获取错误码
func GetCode(err error) int {
	if err == nil {
		return 0
	}

	if customErr, ok := err.(*Error); ok {
		return customErr.Code
	}

	// 如果不是我们的错误类型，尝试从错误链中查找
	var customError *Error
	if As(err, &customError) {
		return customError.Code
	}

	return 0
}

// HasCode 检查错误是否包含指定的错误码
func HasCode(err error, code int) bool {
	return GetCode(err) == code
}

// IsHTTPError 检查是否为HTTP错误
func IsHTTPError(err error, httpCode int) bool {
	return HasCode(err, httpCode)
}

// IsBadRequest 检查是否为400错误
func IsBadRequest(err error) bool {
	return HasCode(err, ErrCodeBadRequest)
}

// IsUnauthorized 检查是否为401错误
func IsUnauthorized(err error) bool {
	return HasCode(err, ErrCodeUnauthorized)
}

// IsForbidden 检查是否为403错误
func IsForbidden(err error) bool {
	return HasCode(err, ErrCodeForbidden)
}

// IsInternalServer 检查是否为500错误
func IsInternalServer(err error) bool {
	return HasCode(err, ErrCodeInternalServer)
}

// IsServiceUnavailable 检查是否为503错误
func IsServiceUnavailable(err error) bool {
	return HasCode(err, ErrCodeServiceUnavailable)
}

// IsGatewayTimeout 检查是否为504错误
func IsGatewayTimeout(err error) bool {
	return HasCode(err, ErrCodeGatewayTimeout)
}

// IsBusinessError 检查是否为业务错误（错误码大于1000）
func IsBusinessError(err error) bool {
	code := GetCode(err)
	return code >= 1000000000 // 业务错误码格式：服务码(3位) + 模块码(3位) + 错误码(4位)
}

// GetServiceCode 从业务错误码中获取服务码
func GetServiceCode(err error) int {
	code := GetCode(err)
	if !IsBusinessError(&Error{Code: code}) {
		return 0
	}
	return code / 10000000 // 取前3位
}

// GetModuleCode 从业务错误码中获取模块码
func GetModuleCode(err error) int {
	code := GetCode(err)
	if !IsBusinessError(&Error{Code: code}) {
		return 0
	}
	return (code % 10000000) / 10000 // 取中间3位
}

// GetErrorCode 从业务错误码中获取具体错误码
func GetErrorCode(err error) int {
	code := GetCode(err)
	if !IsBusinessError(&Error{Code: code}) {
		return 0
	}
	return code % 10000 // 取后4位
}

// GetRootCause 获取错误链的根本原因
func GetRootCause(err error) error {
	if err == nil {
		return nil
	}

	for {
		if unwrapper, ok := err.(interface{ Unwrap() error }); ok {
			underlying := unwrapper.Unwrap()
			if underlying == nil {
				break
			}
			err = underlying
		} else {
			break
		}
	}

	return err
}

// GetErrorChain 获取完整的错误链
func GetErrorChain(err error) []error {
	if err == nil {
		return nil
	}

	var chain []error
	for err != nil {
		chain = append(chain, err)
		if unwrapper, ok := err.(interface{ Unwrap() error }); ok {
			err = unwrapper.Unwrap()
		} else {
			break
		}
	}

	return chain
}

// ContainsMessage 检查错误链中是否包含指定的消息
func ContainsMessage(err error, message string) bool {
	chain := GetErrorChain(err)
	for _, e := range chain {
		if e.Error() == message {
			return true
		}
	}
	return false
}

// ContainsCode 检查错误链中是否包含指定的错误码
func ContainsCode(err error, code int) bool {
	chain := GetErrorChain(err)
	for _, e := range chain {
		if customErr, ok := e.(*Error); ok {
			if customErr.Code == code {
				return true
			}
		}
	}
	return false
}

// FilterByCode 从错误链中过滤出指定错误码的错误
func FilterByCode(err error, code int) []*Error {
	var result []*Error
	chain := GetErrorChain(err)

	for _, e := range chain {
		if customErr, ok := e.(*Error); ok {
			if customErr.Code == code {
				result = append(result, customErr)
			}
		}
	}

	return result
}

// PrintErrorChain 打印完整的错误链（用于调试）
func PrintErrorChain(err error) {
	if err == nil {
		fmt.Println("No error")
		return
	}

	chain := GetErrorChain(err)
	fmt.Printf("Error chain (length: %d):\n", len(chain))

	for i, e := range chain {
		if customErr, ok := e.(*Error); ok {
			fmt.Printf("  %d. [%d] %s\n", i+1, customErr.Code, customErr.Message)
		} else {
			fmt.Printf("  %d. %s\n", i+1, e.Error())
		}
	}
}

// CombineErrors 合并多个错误为一个错误
func CombineErrors(errors []error, code int, message string) *Error {
	if len(errors) == 0 {
		return nil
	}

	// 过滤掉 nil 错误
	var validErrors []error
	for _, err := range errors {
		if err != nil {
			validErrors = append(validErrors, err)
		}
	}

	if len(validErrors) == 0 {
		return nil
	}

	// 如果只有一个错误，直接包装
	if len(validErrors) == 1 {
		return Wrap(validErrors[0], code, message)
	}

	// 创建组合错误消息
	combinedMessage := message
	if combinedMessage == "" {
		combinedMessage = "Multiple errors occurred"
	}

	// 使用第一个错误作为根本原因，其他错误信息添加到消息中
	rootCause := validErrors[0]
	if len(validErrors) > 1 {
		combinedMessage += ": "
		for i, err := range validErrors {
			if i > 0 {
				combinedMessage += "; "
			}
			combinedMessage += err.Error()
		}
	}

	return &Error{
		Code:    code,
		Message: combinedMessage,
		Stack:   captureStack(3),
		Cause:   rootCause,
	}
}

// IsTemporary 检查错误是否为临时错误（可以重试）
func IsTemporary(err error) bool {
	// 检查是否实现了 Temporary 接口
	if temp, ok := err.(interface{ Temporary() bool }); ok {
		return temp.Temporary()
	}

	// 根据错误码判断
	code := GetCode(err)
	switch code {
	case ErrCodeServiceUnavailable, ErrCodeGatewayTimeout:
		return true
	default:
		return false
	}
}

// IsRetryable 检查错误是否可以重试（临时错误的别名）
func IsRetryable(err error) bool {
	return IsTemporary(err)
}

// GetHTTPStatusCode 获取HTTP状态码（如果是HTTP错误）
func GetHTTPStatusCode(err error) int {
	code := GetCode(err)

	// 检查是否为预定义的HTTP错误码
	switch code {
	case ErrCodeOK:
		return 200
	case ErrCodeBadRequest:
		return 400
	case ErrCodeUnauthorized:
		return 401
	case ErrCodeForbidden:
		return 403
	case ErrCodeInternalServer:
		return 500
	case ErrCodeServiceUnavailable:
		return 503
	case ErrCodeGatewayTimeout:
		return 504
	}

	// 如果是业务错误，默认返回500
	if IsBusinessError(&Error{Code: code}) {
		return 500
	}

	return 0
}

// GetTopThreeDigits 获取错误码的高三位 (即 HTTP 状态码部分)
// 错误码格式通常为 XXXYYYYYYY，其中 XXX 是三位 HTTP 状态码。
// 为了获取 XXX，我们将整个错误码除以 10^7 (10000000)。
func GetTopThreeDigits(errCode int) int {
	// 错误码 0 (ErrCodeOK) 直接返回 0，或者根据需要返回 200/2000
	if errCode == 0 {
		return 0
	}

	// 如果错误码是 10 位数 (如 4004000001)，则除以 10^7 (10,000,000)
	// 4004000001 / 10000000 = 400
	// 5040000504 / 10000000 = 504
	return errCode / 10000000
}
