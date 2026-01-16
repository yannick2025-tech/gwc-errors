package errors

import (
	"fmt"
	"testing"
)

// The reserved error codes.
const (
	// user service - login
	ErrCodeUserNotFound         = 1000100001
	ErrCodeInvalidPassword      = 1000100002
	ErrCodeAccountLocked        = 1000100003
	ErrCodeTooManyLoginAttempts = 1000100004

	// user service - register
	ErrCodeUsernameExists     = 1000200001
	ErrCodeEmailExists        = 1000200002
	ErrCodePhoneExists        = 1000200003
	ErrCodeInvalidEmailFormat = 1000200004
	ErrCodeWeakPassword       = 1000200005

	// user service - profile
	ErrCodeProfileNotFound    = 1000300001
	ErrCodeInvalidProfileData = 1000300002

	// order service - cart
	ErrCodeCartNotFound     = 2000100001
	ErrCodeCartItemNotFound = 2000100002
	ErrCodeCartEmpty        = 2000100003
	ErrCodeInvalidQuantity  = 2000100004

	// order service - checkout
	ErrCodeOrderNotFound     = 2000200001
	ErrCodeInsufficientStock = 2000200002
	ErrCodeInvalidOrderData  = 2000200003
)

// The reserved service code
const (
	ServiceCodeUser    = 100 // user service
	ServiceCodeOrder   = 200 // order service
	ServiceCodePayment = 300 // payment service
	ServiceCodeAuth    = 400 // auth service
)

// The reserved module code
const (
	ModuleCodeLogin    = 010 // module login
	ModuleCodeRegister = 020 // module register
	ModuleCodeProfile  = 030 // module user profile
	ModuleCodeCart     = 010 // module cart
	ModuleCodeCheckout = 020 // module checkout
)

// The reserved service code builder
var (
	// user service - module login
	UserLoginBuilder = NewBusinessCodeBuilder(ServiceCodeUser, ModuleCodeLogin)

	// user service - module register
	UserRegisterBuilder = NewBusinessCodeBuilder(ServiceCodeUser, ModuleCodeRegister)

	// user service - module profile
	UserProfileBuilder = NewBusinessCodeBuilder(ServiceCodeUser, ModuleCodeProfile)

	// order service - module card
	OrderCartBuilder = NewBusinessCodeBuilder(ServiceCodeOrder, ModuleCodeCart)

	// order service - module checkout
	OrderCheckoutBuilder = NewBusinessCodeBuilder(ServiceCodeOrder, ModuleCodeCheckout)
)

// 业务错误的便利函数

// NewUserNotFound 用户不存在错误
func NewUserNotFound() *Error {
	return NewWithLang(ErrCodeUserNotFound, "zh-CN")
}

// NewInvalidPassword 密码错误
func NewInvalidPassword() *Error {
	return NewWithLang(ErrCodeInvalidPassword, "zh-CN")
}

// NewAccountLocked 账户锁定错误
func NewAccountLocked() *Error {
	return NewWithLang(ErrCodeAccountLocked, "zh-CN")
}

// NewUsernameExists 用户名已存在错误
func NewUsernameExists() *Error {
	return NewWithLang(ErrCodeUsernameExists, "zh-CN")
}

// NewEmailExists 邮箱已存在错误
func NewEmailExists() *Error {
	return NewWithLang(ErrCodeEmailExists, "zh-CN")
}

// NewInvalidEmailFormat 邮箱格式错误
func NewInvalidEmailFormat() *Error {
	return NewWithLang(ErrCodeInvalidEmailFormat, "zh-CN")
}

// NewWeakPassword 密码强度不够错误
func NewWeakPassword() *Error {
	return NewWithLang(ErrCodeWeakPassword, "zh-CN")
}

// NewCartNotFound 购物车不存在错误
func NewCartNotFound() *Error {
	return NewWithLang(ErrCodeCartNotFound, "zh-CN")
}

// NewOrderNotFound 订单不存在错误
func NewOrderNotFound() *Error {
	return NewWithLang(ErrCodeOrderNotFound, "zh-CN")
}

// TestBasicUsage 基础使用示例
func TestBasicUsage(t *testing.T) {
	// 创建简单错误
	err1 := New(ErrCodeUserNotFound, "用户不存在")
	fmt.Printf("Basic error: %s\n", err1)

	// 创建格式化错误
	err2 := Newf(ErrCodeInvalidPassword, "用户%s的密码错误", "john")
	fmt.Printf("Formatted error: %s\n", err2)

	// 包装错误
	originalErr := fmt.Errorf("database connection failed")
	err3 := Wrap(originalErr, ErrCodeInternalServer, "数据库连接失败")
	fmt.Printf("Wrapped error: %s\n", err3)
}

// TestErrorFormats 测试不同的错误格式
func TestErrorFormats(t *testing.T) {
	// 创建一个复杂的错误链
	originalErr := fmt.Errorf("network timeout")
	err1 := Wrap(originalErr, ErrCodeUserNotFound, "查询用户失败")
	err2 := Wrap(err1, ErrCodeInternalServer, "服务器内部错误")

	fmt.Println("=== Different Error Formats ===")

	// %s 格式：只显示错误码和消息
	fmt.Printf("%%s: %s\n", err2)

	// %v 格式：等同于 %s
	fmt.Printf("%%v: %v\n", err2)

	// %-v 格式：显示调用栈、错误码、消息和最后一个错误
	fmt.Printf("%%-v:\n%-v\n", err2)

	// %+v 格式：显示调用栈、错误码、消息和所有错误链
	fmt.Printf("%%+v:\n%+v\n", err2)

	// %#-v 格式：JSON格式，包含最后一个错误
	fmt.Printf("%%#-v: %#-v\n", err2)

	// %#+v 格式：JSON格式，包含所有错误链
	fmt.Printf("%%#+v: %#+v\n", err2)
}

// TestErrorChaining 测试错误链
func TestErrorChaining(t *testing.T) {
	fmt.Println("\n=== Error Chaining ===")

	// 创建错误链
	err1 := fmt.Errorf("原始错误")
	err2 := Wrap(err1, ErrCodeCartNotFound, "购物车不存在")
	err3 := Wrap(err2, ErrCodeBadRequest, "请求参数错误")

	// 检查错误链
	fmt.Printf("Error chain length: %d\n", len(GetErrorChain(err3)))
	PrintErrorChain(err3)

	// 获取根本原因
	rootCause := GetRootCause(err3)
	fmt.Printf("Root cause: %s\n", rootCause)

	// 检查是否包含特定错误码
	fmt.Printf("Contains ErrCodeCartNotFound: %t\n", ContainsCode(err3, ErrCodeCartNotFound))
	fmt.Printf("Contains ErrCodeBadRequest: %t\n", ContainsCode(err3, ErrCodeBadRequest))
	fmt.Printf("Contains ErrCodeUserNotFound: %t\n", ContainsCode(err3, ErrCodeUserNotFound))
}

// TestErrorComparison 测试错误比较
func TestErrorComparison(t *testing.T) {
	fmt.Println("\n=== Error Comparison ===")

	err1 := NewUserNotFound()
	err2 := NewUserNotFound()
	err3 := NewInvalidPassword()

	// 使用 Is 比较（比较错误码）
	fmt.Printf("err1 Is err2: %t\n", Is(err1, err2)) // true，因为错误码相同
	fmt.Printf("err1 Is err3: %t\n", Is(err1, err3)) // false，因为错误码不同

	// 使用 As 转换
	var customErr *Error
	if As(err1, &customErr) {
		fmt.Printf("Successfully converted to custom error with code: %d\n", customErr.Code)
	}

	// 检查特定错误类型
	fmt.Printf("Is BadRequest: %t\n", IsBadRequest(err1))
	fmt.Printf("Is Business Error: %t\n", IsBusinessError(err1))
}

// TestMultiLanguage 测试多语言支持
func TestMultiLanguage(t *testing.T) {
	fmt.Println("\n=== Multi-language Support ===")

	// 中文错误
	errZH := NewWithLang(ErrCodeUserNotFound, "zh-CN")
	fmt.Printf("Chinese: %s\n", errZH)

	// 英文错误
	errEN := NewWithLang(ErrCodeUserNotFound, "en-US")
	fmt.Printf("English: %s\n", errEN)

	// 获取特定语言的错误消息
	message := GetErrorMessage(ErrCodeUserNotFound, "zh-CN")
	fmt.Printf("Message (zh-CN): %s\n", message)

	messageEN := GetErrorMessage(ErrCodeUserNotFound, "en-US")
	fmt.Printf("Message (en-US): %s\n", messageEN)
}

// TestHTTPErrors 测试HTTP错误
func TestHTTPErrors(t *testing.T) {
	fmt.Println("\n=== HTTP Errors ===")

	// 创建各种HTTP错误
	badRequest := NewBadRequest("参数验证失败")
	unauthorized := NewUnauthorized("需要登录")
	forbidden := NewForbidden("权限不足")
	internalServer := NewInternalServer("数据库连接失败")

	errors := []*Error{badRequest, unauthorized, forbidden, internalServer}

	for _, err := range errors {
		fmt.Printf("Error: %s, HTTP Status: %d\n", err, GetHTTPStatusCode(err))
	}

	// 检查错误类型
	fmt.Printf("Is BadRequest: %t\n", IsBadRequest(badRequest))
	fmt.Printf("Is Temporary: %t\n", IsTemporary(NewServiceUnavailable("")))
}

// TestBusinessErrors 测试业务错误
func TestBusinessErrors(t *testing.T) {
	fmt.Println("\n=== Business Errors ===")

	// 使用构建器创建业务错误
	builder := NewBusinessCodeBuilder(ServiceCodeUser, ModuleCodeLogin)
	code := builder.Build(1)

	err := New(code, "自定义用户登录错误")
	fmt.Printf("Business error: %s\n", err)
	fmt.Printf("Service code: %d\n", GetServiceCode(err))
	fmt.Printf("Module code: %d\n", GetModuleCode(err))
	fmt.Printf("Error code: %d\n", GetErrorCode(err))
	fmt.Printf("Is business error: %t\n", IsBusinessError(err))
}

// TestErrorUtilities 测试错误工具函数
func TestErrorUtilities(t *testing.T) {
	fmt.Println("\n=== Error Utilities ===")

	// 合并多个错误
	errors := []error{
		NewUserNotFound(),
		NewInvalidPassword(),
		fmt.Errorf("网络错误"),
	}

	combinedErr := CombineErrors(errors, ErrCodeInternalServer, "多个错误发生")
	fmt.Printf("Combined error: %s\n", combinedErr)

	// 检查错误是否可重试
	tempErr := NewServiceUnavailable("")
	fmt.Printf("Is retryable: %t\n", IsRetryable(tempErr))

	// 过滤特定错误码
	filtered := FilterByCode(combinedErr, ErrCodeUserNotFound)
	fmt.Printf("Filtered errors count: %d\n", len(filtered))
}

// TestCodeGeneration 测试代码生成
// func TestCodeGeneration(t *testing.T) {
// 	fmt.Println("\n=== Code Generation Example ===")

// 	// 生成用户登录模块的错误代码
// 	code, err := GenerateUserLoginErrors()
// 	if err != nil {
// 		t.Errorf("Failed to generate code: %v", err)
// 		return
// 	}

// 	fmt.Println("Generated code preview (first 500 chars):")
// 	if len(code) > 500 {
// 		fmt.Println(code[:500] + "...")
// 	} else {
// 		fmt.Println(code)
// 	}
// }

// CompleteUsageExample 完整的使用示例（不作为 godoc 示例）
func CompleteUsageExample() {
	fmt.Println("\n=== Complete Usage Example ===")

	// 模拟一个用户登录场景
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("Recovered from panic: %v\n", r)
			}
		}()

		// 模拟数据库查询失败
		dbErr := fmt.Errorf("connection timeout")

		// 包装为用户不存在错误
		userErr := WrapWithLang(dbErr, ErrCodeUserNotFound, "zh-CN")

		// 再包装为HTTP错误
		httpErr := Wrap(userErr, ErrCodeInternalServer, "登录服务异常")

		// 打印详细错误信息
		fmt.Printf("Final error: %s\n", httpErr)
		fmt.Printf("HTTP Status: %d\n", GetHTTPStatusCode(httpErr))
		fmt.Printf("Is temporary: %t\n", IsTemporary(httpErr))
		fmt.Printf("Error chain: %+v\n", httpErr)
	}()

	// 模拟错误恢复和重试逻辑
	func() {
		var lastErr error
		maxRetries := 3

		for i := 0; i < maxRetries; i++ {
			// 模拟业务操作
			err := func() error {
				if i < 2 {
					return NewServiceUnavailable("服务暂时不可用")
				}
				return nil
			}()

			if err == nil {
				fmt.Printf("操作成功（第%d次尝试）\n", i+1)
				return
			}

			lastErr = err

			if !IsRetryable(err) {
				fmt.Printf("不可重试的错误：%s\n", err)
				return
			}

			fmt.Printf("第%d次尝试失败，错误：%s\n", i+1, err)
		}

		fmt.Printf("所有重试都失败了，最后的错误：%s\n", lastErr)
	}()
}

// BenchmarkErrorCreation 性能测试 - 错误创建
func BenchmarkErrorCreation(b *testing.B) {
	for i := 0; i < b.N; i++ {
		err := New(ErrCodeUserNotFound, "用户不存在")
		_ = err
	}
}

// BenchmarkErrorFormatting 性能测试 - 错误格式化
func BenchmarkErrorFormatting(b *testing.B) {
	err := New(ErrCodeUserNotFound, "用户不存在")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = fmt.Sprintf("%+v", err)
	}
}

// BenchmarkErrorWrapping 性能测试 - 错误包装
func BenchmarkErrorWrapping(b *testing.B) {
	originalErr := fmt.Errorf("original error")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := Wrap(originalErr, ErrCodeInternalServer, "wrapped error")
		_ = err
	}
}

// BenchmarkErrorChainTraversal 性能测试 - 错误链遍历
func BenchmarkErrorChainTraversal(b *testing.B) {
	// 创建一个较长的错误链
	err := fmt.Errorf("original")
	for i := 0; i < 10; i++ {
		err = Wrap(err, 1000+i, fmt.Sprintf("layer %d", i))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		chain := GetErrorChain(err)
		_ = chain
	}
}

// TestCompleteWorkflow 完整工作流测试
func TestCompleteWorkflow(t *testing.T) {
	fmt.Println("\n=== Complete Workflow Test ===")

	// 1. 创建自定义消息提供者
	customProvider := NewDefaultMessageProvider()
	SetMessageProvider(customProvider)

	// 2. 模拟用户注册流程
	registerUser := func(username, email, password string) error {
		// 检查用户名
		if username == "admin" {
			return NewUsernameExists()
		}

		// 检查邮箱
		if email == "test@example.com" {
			return NewEmailExists()
		}

		// 检查密码强度
		if len(password) < 8 {
			return NewWeakPassword()
		}

		return nil
	}

	// 3. 测试各种情况
	testCases := []struct {
		username string
		email    string
		password string
		expected int
	}{
		{"admin", "new@example.com", "password123", ErrCodeUsernameExists},
		{"newuser", "test@example.com", "password123", ErrCodeEmailExists},
		{"newuser", "new@example.com", "123", ErrCodeWeakPassword},
		{"newuser", "new@example.com", "password123", 0},
	}

	for _, tc := range testCases {
		err := registerUser(tc.username, tc.email, tc.password)
		if tc.expected == 0 {
			if err != nil {
				t.Errorf("Expected no error, got %v", err)
			} else {
				fmt.Printf("✓ 用户注册成功: %s\n", tc.username)
			}
		} else {
			if err == nil {
				t.Errorf("Expected error code %d, got nil", tc.expected)
			} else if !HasCode(err, tc.expected) {
				t.Errorf("Expected error code %d, got %d", tc.expected, GetCode(err))
			} else {
				fmt.Printf("✓ 捕获预期错误: %s\n", err)
			}
		}
	}
}

// TestErrorRecovery 测试错误恢复机制
func TestErrorRecovery(t *testing.T) {
	fmt.Println("\n=== Error Recovery Test ===")

	// 模拟网络请求重试机制
	makeRequest := func(attempt int) error {
		switch attempt {
		case 1:
			return NewGatewayTimeout("网关超时")
		case 2:
			return NewServiceUnavailable("服务不可用")
		case 3:
			return nil // 成功
		default:
			return NewInternalServer("未知错误")
		}
	}

	// 重试逻辑
	maxRetries := 5
	var lastErr error

	for i := 1; i <= maxRetries; i++ {
		err := makeRequest(i)
		if err == nil {
			fmt.Printf("✓ 请求成功 (第%d次尝试)\n", i)
			return
		}

		lastErr = err

		if IsRetryable(err) {
			fmt.Printf("→ 第%d次尝试失败，将重试: %s\n", i, err)
			continue
		} else {
			fmt.Printf("✗ 第%d次尝试失败，不可重试: %s\n", i, err)
			break
		}
	}

	if lastErr != nil {
		fmt.Printf("✗ 所有重试均失败，最终错误: %s\n", lastErr)
	}
}

// TestMultiLanguageScenario 测试多语言场景
func TestMultiLanguageScenario(t *testing.T) {
	fmt.Println("\n=== Multi-language Scenario Test ===")

	// 模拟国际化应用
	languages := []string{"zh-CN", "en-US"}

	for _, lang := range languages {
		fmt.Printf("\n--- Language: %s ---\n", lang)

		// 创建不同语言的错误
		errors := []*Error{
			NewWithLang(ErrCodeUserNotFound, lang),
			NewWithLang(ErrCodeInvalidPassword, lang),
			NewWithLang(ErrCodeUnauthorized, lang),
			NewWithLang(ErrCodeForbidden, lang),
		}

		for _, err := range errors {
			fmt.Printf("Error [%d]: %s\n", err.Code, err.Message)
		}
	}
}

// TestJSONSerialization 测试JSON序列化
func TestJSONSerialization(t *testing.T) {
	fmt.Println("\n=== JSON Serialization Test ===")

	// 创建复杂错误
	dbErr := fmt.Errorf("database connection failed")
	userErr := Wrap(dbErr, ErrCodeUserNotFound, "查询用户失败")
	httpErr := Wrap(userErr, ErrCodeInternalServer, "服务器错误")

	// JSON序列化测试
	jsonOutputs := []string{
		fmt.Sprintf("%#v", httpErr),  // 基础JSON
		fmt.Sprintf("%#-v", httpErr), // 包含最后错误的JSON
		fmt.Sprintf("%#+v", httpErr), // 包含所有错误的JSON
	}

	for i, output := range jsonOutputs {
		fmt.Printf("JSON Format %d: %s\n", i+1, output)
	}
}

// Example 函数用于 godoc 示例
func Example() {
	// 基础用法
	err := New(ErrCodeNotFound, "用户不存在")
	fmt.Println(err)

	// 错误包装
	originalErr := fmt.Errorf("network error")
	wrappedErr := Wrap(originalErr, ErrCodeInternalServer, "服务器错误")
	fmt.Println(wrappedErr)

	provider := GetDefaultMessageProvider()
	provider.SetMessages(USAEnglish, map[int]string{
		ErrCodeNotFound: "User not found",
	})
	provider.SetMessages(Chinese, map[int]string{
		ErrCodeNotFound: "用户不存在",
	})
	// 多语言支持
	enErr := NewWithLang(ErrCodeNotFound, "en-US")
	fmt.Println(enErr)

	// 错误检查
	fmt.Println("Is not found error:", HasCode(err, ErrCodeNotFound))

	// Output:
	// [404] 用户不存在
	// [500] 服务器错误
	// [404] User not found
	// Is not found error: true
}
