package types

import (
	"encoding/json"
	"testing"
)

func TestInt_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected Int
		wantErr  bool
	}{
		// Test parsing from numbers
		{
			name:     "parse positive number",
			input:    []byte("42"),
			expected: Int(42),
			wantErr:  false,
		},
		{
			name:     "parse negative number",
			input:    []byte("-123"),
			expected: Int(-123),
			wantErr:  false,
		},
		{
			name:     "parse zero",
			input:    []byte("0"),
			expected: Int(0),
			wantErr:  false,
		},

		// Test parsing from strings
		{
			name:     "parse positive number from string",
			input:    []byte(`"42"`),
			expected: Int(42),
			wantErr:  false,
		},
		{
			name:     "parse negative number from string",
			input:    []byte(`"-123"`),
			expected: Int(-123),
			wantErr:  false,
		},
		{
			name:     "parse zero from string",
			input:    []byte(`"0"`),
			expected: Int(0),
			wantErr:  false,
		},
		{
			name:     "parse empty string",
			input:    []byte(`""`),
			expected: Int(0),
			wantErr:  false,
		},

		// Test null and empty cases
		{
			name:     "parse null",
			input:    []byte("null"),
			expected: Int(0),
			wantErr:  false,
		},
		{
			name:     "parse empty data",
			input:    []byte(""),
			expected: Int(0),
			wantErr:  false,
		},

		// Test error cases
		{
			name:     "invalid string format",
			input:    []byte(`"abc"`),
			expected: Int(0),
			wantErr:  true,
		},
		{
			name:     "invalid json",
			input:    []byte(`"123`), // Missing closing quote
			expected: Int(0),
			wantErr:  true,
		},
		{
			name:     "float number",
			input:    []byte(`"123.45"`),
			expected: Int(0),
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var i Int
			err := i.UnmarshalJSON(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UnmarshalJSON() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("UnmarshalJSON() unexpected error: %v", err)
				return
			}

			if i != tt.expected {
				t.Errorf("UnmarshalJSON() = %v, expected %v", i, tt.expected)
			}
		})
	}
}

func TestInt_UnmarshalJSON_Integration(t *testing.T) {
	// Test integration with json.Unmarshal for complete struct
	type TestStruct struct {
		ID    Int `json:"id"`
		Count Int `json:"count"`
		Value Int `json:"value"`
	}

	tests := []struct {
		name     string
		input    string
		expected TestStruct
		wantErr  bool
	}{
		{
			name:  "mixed number and string inputs",
			input: `{"id": 123, "count": "456", "value": 0}`,
			expected: TestStruct{
				ID:    Int(123),
				Count: Int(456),
				Value: Int(0),
			},
			wantErr: false,
		},
		{
			name:  "all string inputs",
			input: `{"id": "123", "count": "456", "value": "789"}`,
			expected: TestStruct{
				ID:    Int(123),
				Count: Int(456),
				Value: Int(789),
			},
			wantErr: false,
		},
		{
			name:  "all number inputs",
			input: `{"id": 123, "count": 456, "value": 789}`,
			expected: TestStruct{
				ID:    Int(123),
				Count: Int(456),
				Value: Int(789),
			},
			wantErr: false,
		},
		{
			name:  "with null values",
			input: `{"id": null, "count": "0", "value": 42}`,
			expected: TestStruct{
				ID:    Int(0),
				Count: Int(0),
				Value: Int(42),
			},
			wantErr: false,
		},
		{
			name:  "with empty string",
			input: `{"id": "", "count": "123", "value": 456}`,
			expected: TestStruct{
				ID:    Int(0),
				Count: Int(123),
				Value: Int(456),
			},
			wantErr: false,
		},
		{
			name:    "invalid string value",
			input:   `{"id": "abc", "count": "123", "value": 456}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result TestStruct
			err := json.Unmarshal([]byte(tt.input), &result)

			if tt.wantErr {
				if err == nil {
					t.Errorf("json.Unmarshal() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("json.Unmarshal() unexpected error: %v", err)
				return
			}

			if result != tt.expected {
				t.Errorf("json.Unmarshal() = %+v, expected %+v", result, tt.expected)
			}
		})
	}
}

func TestInt_UnmarshalJSON_EdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected Int
		wantErr  bool
	}{
		{
			name:     "large positive number",
			input:    []byte("2147483647"), // Max int32
			expected: Int(2147483647),
			wantErr:  false,
		},
		{
			name:     "large negative number",
			input:    []byte("-2147483648"), // Min int32
			expected: Int(-2147483648),
			wantErr:  false,
		},
		{
			name:     "large positive number from string",
			input:    []byte(`"2147483647"`),
			expected: Int(2147483647),
			wantErr:  false,
		},
		{
			name:     "large negative number from string",
			input:    []byte(`"-2147483648"`),
			expected: Int(-2147483648),
			wantErr:  false,
		},
		{
			name:     "number with leading zeros in string",
			input:    []byte(`"00123"`),
			expected: Int(123),
			wantErr:  false,
		},
		{
			name:     "whitespace in string",
			input:    []byte(`" 123 "`),
			expected: Int(0),
			wantErr:  true, // fmt.Sscanf doesn't handle leading/trailing whitespace well
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var i Int
			err := i.UnmarshalJSON(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UnmarshalJSON() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("UnmarshalJSON() unexpected error: %v", err)
				return
			}

			if i != tt.expected {
				t.Errorf("UnmarshalJSON() = %v, expected %v", i, tt.expected)
			}
		})
	}
}
