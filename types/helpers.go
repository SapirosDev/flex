package types

import (
	"encoding/json"
	"reflect"
	"strconv"
)

// isNullOrEmpty checks if the data represents a null or empty value
func isNullOrEmpty(data []byte) bool {
	return len(data) == 0 || string(data) == "null"
}

// isStringValue checks if the JSON data represents a string value
func isStringValue(data []byte) bool {
	return len(data) >= 2 && data[0] == '"' && data[len(data)-1] == '"'
}

// parseStringValue extracts and validates a string value from JSON data
func parseStringValue(data []byte) (string, error) {
	var strValue string
	if err := json.Unmarshal(data, &strValue); err != nil {
		return "", err
	}
	return strValue, nil
}

// unmarshalIntegerFromJSON is a generic helper for unmarshaling signed integers
func unmarshalIntegerFromJSON[T ~int | ~int8 | ~int16 | ~int32 | ~int64](data []byte, result *T, bitSize int) error {
	// Handle null or empty values
	if isNullOrEmpty(data) {
		*result = 0
		return nil
	}

	// Handle direct integer values
	if !isStringValue(data) {
		// For direct unmarshaling, we need to use the specific type to get proper overflow checking
		switch any(result).(type) {
		case *int:
			var val int
			if err := json.Unmarshal(data, &val); err != nil {
				return err
			}
			*result = T(val)
		case *int8:
			var val int8
			if err := json.Unmarshal(data, &val); err != nil {
				return err
			}
			*result = T(val)
		case *int16:
			var val int16
			if err := json.Unmarshal(data, &val); err != nil {
				return err
			}
			*result = T(val)
		case *int32:
			var val int32
			if err := json.Unmarshal(data, &val); err != nil {
				return err
			}
			*result = T(val)
		case *int64:
			var val int64
			if err := json.Unmarshal(data, &val); err != nil {
				return err
			}
			*result = T(val)
		}
		return nil
	}

	// Handle string values
	strValue, err := parseStringValue(data)
	if err != nil {
		return err
	}

	if strValue == "" || strValue == "null" {
		*result = 0
		return nil
	}

	// Convert string to integer with proper bit size checking
	intValue, err := strconv.ParseInt(strValue, 10, bitSize)
	if err != nil {
		return err
	}

	*result = T(intValue)
	return nil
}

// unmarshalUintegerFromJSON is a generic helper for unmarshaling unsigned integers
func unmarshalUintegerFromJSON[T ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64](data []byte, result *T, bitSize int) error {
	// Handle null or empty values
	if isNullOrEmpty(data) {
		*result = 0
		return nil
	}

	// Handle direct integer values
	if !isStringValue(data) {
		// For direct unmarshaling, we need to use the specific type to get proper overflow checking
		switch any(result).(type) {
		case *uint:
			var val uint
			if err := json.Unmarshal(data, &val); err != nil {
				return err
			}
			*result = T(val)
		case *uint8:
			var val uint8
			if err := json.Unmarshal(data, &val); err != nil {
				return err
			}
			*result = T(val)
		case *uint16:
			var val uint16
			if err := json.Unmarshal(data, &val); err != nil {
				return err
			}
			*result = T(val)
		case *uint32:
			var val uint32
			if err := json.Unmarshal(data, &val); err != nil {
				return err
			}
			*result = T(val)
		case *uint64:
			var val uint64
			if err := json.Unmarshal(data, &val); err != nil {
				return err
			}
			*result = T(val)
		}
		return nil
	}

	// Handle string values
	strValue, err := parseStringValue(data)
	if err != nil {
		return err
	}

	if strValue == "" || strValue == "null" {
		*result = 0
		return nil
	}

	// Convert string to unsigned integer with proper bit size checking
	uintValue, err := strconv.ParseUint(strValue, 10, bitSize)
	if err != nil {
		return err
	}

	*result = T(uintValue)
	return nil
}

// unmarshalFloatFromJSON is a generic helper for unmarshaling floating point numbers
func unmarshalFloatFromJSON[T ~float32 | ~float64](data []byte, result *T, bitSize int) error {
	// Handle null or empty values
	if isNullOrEmpty(data) {
		*result = 0
		return nil
	}

	// Handle direct float values
	if !isStringValue(data) {
		// For direct unmarshaling, we need to use the specific type to get proper precision
		switch any(result).(type) {
		case *float32:
			var val float32
			if err := json.Unmarshal(data, &val); err != nil {
				return err
			}
			*result = T(val)
		case *float64:
			var val float64
			if err := json.Unmarshal(data, &val); err != nil {
				return err
			}
			*result = T(val)
		}
		return nil
	}

	// Handle string values
	strValue, err := parseStringValue(data)
	if err != nil {
		return err
	}

	if strValue == "" || strValue == "null" {
		*result = 0
		return nil
	}

	// Convert string to float with proper bit size checking
	floatValue, err := strconv.ParseFloat(strValue, bitSize)
	if err != nil {
		return err
	}

	*result = T(floatValue)
	return nil
}

// unmarshalBoolFromJSON is a helper for unmarshaling boolean values with flexible string parsing
func unmarshalBoolFromJSON(data []byte, result *bool) error {
	// Handle null or empty values
	if isNullOrEmpty(data) {
		*result = false
		return nil
	}

	// Handle direct boolean values
	if !isStringValue(data) {
		// Try to unmarshal as boolean first
		var boolValue bool
		if err := json.Unmarshal(data, &boolValue); err == nil {
			*result = boolValue
			return nil
		}

		// Try to unmarshal as integer (only 0 or 1 are valid)
		var intValue int
		if numErr := json.Unmarshal(data, &intValue); numErr == nil {
			if intValue == 0 {
				*result = false
				return nil
			} else if intValue == 1 {
				*result = true
				return nil
			} else {
				// Any other integer is invalid
				return &json.UnmarshalTypeError{Value: string(data), Type: reflect.TypeOf(true)}
			}
		}

		// If both failed, return an unmarshal type error
		return &json.UnmarshalTypeError{Value: string(data), Type: reflect.TypeOf(true)}
	}

	// Handle string values
	strValue, err := parseStringValue(data)
	if err != nil {
		return err
	}

	if strValue == "" || strValue == "null" {
		*result = false
		return nil
	}

	// Parse various string representations
	switch strValue {
	case "true", "True", "TRUE", "1":
		*result = true
		return nil
	case "false", "False", "FALSE", "0":
		*result = false
		return nil
	default:
		// Try to parse as an integer (only 0 or 1 are valid)
		if intValue, err := strconv.Atoi(strValue); err == nil {
			if intValue == 0 {
				*result = false
				return nil
			} else if intValue == 1 {
				*result = true
				return nil
			} else {
				// Any other integer is invalid
				return &json.UnmarshalTypeError{Value: "string " + strValue, Type: reflect.TypeOf(true)}
			}
		}
		return &json.UnmarshalTypeError{Value: "string " + strValue, Type: reflect.TypeOf(true)}
	}
}
