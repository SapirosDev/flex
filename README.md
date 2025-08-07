# Flex Types

A Go library for flexible JSON unmarshaling that handles the chaos of real-world APIs without turning into JavaScript.

## Why This Exists

Ever worked with an API that returns numbers as strings? Or booleans as "1" and "0"? Or maybe you're dealing with data from a system where someone thought `"True"` was a perfectly reasonable way to represent a boolean value?

While JavaScript would gleefully accept `"42" == 42` and call it a day, Go prefers to maintain its dignity and throw unmarshaling errors. This library bridges that gap by providing controlled flexibility - we'll parse your messy data, but we won't go full JavaScript and accept `[] + [] = ""` as valid logic.

## Features

### Flexible Integer Types
- **Signed integers**: `Int`, `Int8`, `Int16`, `Int32`, `Int64`
- **Unsigned integers**: `Uint`, `Uint8`, `Uint16`, `Uint32`, `Uint64`
- **Floating point**: `Float32`, `Float64`

All numeric types can be unmarshaled from:
- Direct numeric values: `42`, `3.14`
- String representations: `"42"`, `"3.14"`
- Null values (converted to zero) - You can still have nulls by using pointers (welcome to go)

### Sensible Boolean Type

The `Bool` type accepts all the common ways people represent boolean values, but unlike JavaScript, it draws the line somewhere:

**Valid true values:**
- `true` (actual boolean)
- `"true"`, `"True"`, `"TRUE"` (strings)
- `1` (number)
- `"1"` (string)

**Valid false values:**
- `false` (actual boolean)
- `"false"`, `"False"`, `"FALSE"` (strings)
- `0` (number)
- `"0"` (string)
- `null`, `""`, `"null"` (null/empty values)

**Invalid values (because we're not animals):**
- `42`, `"42"` - returns error
- `3.14`, `"3.14"` - returns error
- `"maybe"` - returns error
- Any other random string - returns error

## Usage Examples

### Basic Usage

```go
package main

import (
    "encoding/json"
    "fmt"
    "log"
    
    "your-module/types"
)

type APIResponse struct {
    UserID    types.Int64  `json:"user_id"`
    IsActive  types.Bool   `json:"is_active"`
    Score     types.Float32 `json:"score"`
    Count     types.Uint   `json:"count"`
}

func main() {
    // This messy JSON will parse successfully
    messyJSON := `{
        "user_id": "12345",
        "is_active": "true",
        "score": "98.5",
        "count": "42"
    }`
    
    var response APIResponse
    if err := json.Unmarshal([]byte(messyJSON), &response); err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("User ID: %d\n", response.UserID)    // 12345
    fmt.Printf("Active: %t\n", response.IsActive)   // true
    fmt.Printf("Score: %.1f\n", response.Score)     // 98.5
    fmt.Printf("Count: %d\n", response.Count)       // 42
}
```

### Handling Different Boolean Representations

```go
type Settings struct {
    EnableFeatureA types.Bool `json:"feature_a"`
    EnableFeatureB types.Bool `json:"feature_b"`
    EnableFeatureC types.Bool `json:"feature_c"`
    EnableFeatureD types.Bool `json:"feature_d"`
}

// All of these will parse correctly
examples := []string{
    `{"feature_a": true, "feature_b": "True", "feature_c": 1, "feature_d": "1"}`,
    `{"feature_a": false, "feature_b": "FALSE", "feature_c": 0, "feature_d": "0"}`,
    `{"feature_a": null, "feature_b": "", "feature_c": "null", "feature_d": false}`,
}

// But this will return an error (as it should)
badExample := `{"feature_a": "maybe", "feature_b": 42, "feature_c": "yes", "feature_d": 3.14}`
```

### Error Handling

```go
type Config struct {
    MaxRetries types.Int   `json:"max_retries"`
    IsEnabled  types.Bool  `json:"enabled"`
}

// This will fail to unmarshal because "banana" is not a valid integer
invalidJSON := `{"max_retries": "banana", "enabled": true}`

var config Config
if err := json.Unmarshal([]byte(invalidJSON), &config); err != nil {
    fmt.Printf("Unmarshaling failed: %v\n", err)
    // Output: Unmarshaling failed: strconv.ParseInt: parsing "banana": invalid syntax
}

// This will also fail because 42 is not a valid boolean
invalidBoolJSON := `{"max_retries": 5, "enabled": 42}`

if err := json.Unmarshal([]byte(invalidBoolJSON), &config); err != nil {
    fmt.Printf("Boolean unmarshaling failed: %v\n", err)
    // Output: Boolean unmarshaling failed: json: cannot unmarshal number 42 into Go value of type bool
}
```

## When to Use This

This library is perfect for:
- Working with legacy APIs that have inconsistent type representations
- Integrating with systems that serialize everything as strings
- Handling data from sources where type safety wasn't a priority
- Converting data between systems with different type conventions

## When NOT to Use This

- When your API is well-designed and returns consistent types (lucky you!)
- When you want strict type checking and prefer errors over coercion
- When performance is critical and you can't afford the extra parsing overhead

## Philosophy

We believe in controlled flexibility. While JavaScript thinks `"4" - "2" = 2` and `"4" + "2" = "42"` are both reasonable, we prefer to be explicit about what conversions we'll accept. This library gives you the flexibility to handle real-world data messiness without sacrificing Go's commitment to type safety.

Think of it as "type coercion, but with adult supervision."