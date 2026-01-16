# gwc-errors

`gwc-errors` provides a robust, extensible error handling framework for Go. It allows for the creation of structured error codes, multi-language support, error wrapping, and standardized HTTP error responses.

## Features

- **Structured Errors:** Create errors with codes and messages.
- **Error Wrapping:** Full support for Go's standard `errors.Is`, `errors.As`, and `errors.Unwrap`.
- **Stack Traces:** Automatically capture stack traces upon error creation.
- **Convenience Helpers:** Built-in helpers for common HTTP errors (e.g., `NewBadRequest`, `NewInternalServer`).
- **Multi-language Support:** Framework for providing error messages in multiple languages.

## Installation

```bash
go get github.com/yannick2025-tech/gwc-errors
```

## Usage

### 1. Using Standard HTTP Errors

The library provides helpers for common HTTP status codes.

```go
import "github.com/yannick2025-tech/gwc-errors"

// Create a standard 400 Bad Request error
err := errors.NewBadRequest("Invalid user ID provided")

// Create a standard 500 Internal Server error, wrapping an underlying cause
dbErr := // ... some error from a database call
wrappedErr := errors.Wrap(dbErr, errors.ErrCodeInternalServer, "Failed to query database")

fmt.Println(wrappedErr)
// Output: [500] Failed to query database

// Check the error type
if errors.IsInternalServer(wrappedErr) {
    // Handle server error
}

// Get the root cause
rootCause := errors.GetRootCause(wrappedErr)
fmt.Println(rootCause) // prints "database connection failed"
```

### 2. Defining and Using Custom Business Errors

You can define your own error codes and use the factory functions to create them.

```go
package myapp

import (
    "fmt"
    "github.com/yannick2025-tech/gwc-errors"
)

// Define your application-specific error codes
const (
    // A structured code: 100 (service) + 001 (module) + 0001 (error)
    ErrCodeUserNotFound = 1000010001
)

// Optional: Register multi-language messages for your custom codes
func init() {
    errors.RegisterMessage("en", ErrCodeUserNotFound, "User was not found")
    errors.RegisterMessage("zh", ErrCodeUserNotFound, "用户未找到")
}


// Create a helper function for convenience
func NewUserNotFoundError() *errors.Error {
    // Create the error using the default language
    return errors.New(ErrCodeUserNotFound, "User was not found")
}

// Check for the error
func IsUserNotFound(err error) bool {
    return errors.HasCode(err, ErrCodeUserNotFound)
}


// --- In your application logic ---
func FindUser(id int) error {
    // ... logic to find user
    if userNotFound {
        return NewUserNotFoundError()
    }
    return nil
}

func main() {
    err := FindUser(123)

    if IsUserNotFound(err) {
        fmt.Printf("Error Code: %d\n", errors.GetCode(err))
        
        // Get the Chinese message
        fmt.Println(err.(*errors.Error).WithLang("zh"))
    }
}

```

## Advanced Usage

### Error Chaining and Inspection

The `Error` type fully supports the standard Go error wrapping proposal, allowing you to use `errors.Is`, `errors.As`, and `errors.Unwrap`.

```go
// Create a root cause
dbErr := fmt.Errorf("violation of unique constraint")

// Wrap it with your custom business error
userErr := errors.Wrap(dbErr, ErrCodeUserAlreadyExists, "could not create user")

// Wrap it again for the HTTP layer
httpErr := errors.Wrap(userErr, errors.ErrCodeConflict, "request conflicts with existing data")

// 1. Check for a specific error type in the chain
if errors.Is(httpErr, userErr) {
    fmt.Println("Error chain contains a UserAlreadyExists error.")
}

// 2. Get the root cause
rootCause := errors.GetRootCause(httpErr)
fmt.Printf("Root cause: %v\n", rootCause) // "violation of unique constraint"

// 3. Unwrap the error one level at a time
wrapped := errors.Unwrap(httpErr)
fmt.Printf("Unwrapped once: %v\n", wrapped) // "[1000100001] could not create user"
```

### Rich Error Formatting

The `Error` type implements the `fmt.Formatter` interface to provide detailed, structured output with different formatting verbs.

```go
// Using the 'httpErr' from the example above
fmt.Printf("Simple output (%%s): %s\n", httpErr)
fmt.Println("---")
fmt.Printf("Detailed output with stack (%%-v):\n%-v\n", httpErr)
fmt.Println("---")
fmt.Printf("Detailed output with full chain (%%+v):\n%+v\n", httpErr)
fmt.Println("---")
fmt.Printf("JSON output with full chain (%%#+v):\n%#+v\n", httpErr)
```

**Output:**
```
Simple output (%s): [409] request conflicts with existing data
---
Detailed output with stack (%-v):
[409] request conflicts with existing data
Stack trace:
  /path/to/your/file.go:123 main.main
  ...
Caused by: [1000100001] could not create user
---
Detailed output with full chain (%+v):
[409] request conflicts with existing data
Stack trace:
  /path/to/your/file.go:123 main.main
  ...
Caused by: [1000100001] could not create user
Caused by: violation of unique constraint
---
JSON output with full chain (%#+v):
{"code":409,"message":"request conflicts with existing data","stack":["..."],"causes":["[1000100001] could not create user","violation of unique constraint"]}
```

## License

This project is licensed under the Apache 2.0 License. See the [LICENSE](LICENSE) file for details.
