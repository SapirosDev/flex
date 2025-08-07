package types

import (
	"encoding/json"
	"math"
	"testing"
)

func TestFloat32_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected Float32
		wantErr  bool
	}{
		// Test parsing from numbers
		{
			name:     "parse positive float",
			input:    []byte("123.45"),
			expected: Float32(123.45),
			wantErr:  false,
		},
		{
			name:     "parse negative float",
			input:    []byte("-123.45"),
			expected: Float32(-123.45),
			wantErr:  false,
		},
		{
			name:     "parse zero",
			input:    []byte("0"),
			expected: Float32(0),
			wantErr:  false,
		},
		{
			name:     "parse zero float",
			input:    []byte("0.0"),
			expected: Float32(0.0),
			wantErr:  false,
		},
		{
			name:     "parse integer as float",
			input:    []byte("42"),
			expected: Float32(42.0),
			wantErr:  false,
		},

		// Test parsing from strings
		{
			name:     "parse positive float from string",
			input:    []byte(`"123.45"`),
			expected: Float32(123.45),
			wantErr:  false,
		},
		{
			name:     "parse negative float from string",
			input:    []byte(`"-123.45"`),
			expected: Float32(-123.45),
			wantErr:  false,
		},
		{
			name:     "parse zero from string",
			input:    []byte(`"0"`),
			expected: Float32(0),
			wantErr:  false,
		},
		{
			name:     "parse zero float from string",
			input:    []byte(`"0.0"`),
			expected: Float32(0.0),
			wantErr:  false,
		},
		{
			name:     "parse empty string",
			input:    []byte(`""`),
			expected: Float32(0),
			wantErr:  false,
		},

		// Test null and empty cases
		{
			name:     "parse null",
			input:    []byte("null"),
			expected: Float32(0),
			wantErr:  false,
		},
		{
			name:     "parse empty data",
			input:    []byte(""),
			expected: Float32(0),
			wantErr:  true,
		},

		// Test error cases
		{
			name:     "invalid string format",
			input:    []byte(`"abc"`),
			expected: Float32(0),
			wantErr:  true,
		},
		{
			name:     "invalid json",
			input:    []byte(`invalid`),
			expected: Float32(0),
			wantErr:  true,
		},

		// Test scientific notation
		{
			name:     "scientific notation",
			input:    []byte("1.23e2"),
			expected: Float32(123.0),
			wantErr:  false,
		},
		{
			name:     "scientific notation from string",
			input:    []byte(`"1.23e2"`),
			expected: Float32(123.0),
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var f Float32
			err := json.Unmarshal(tt.input, &f)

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

			if f != tt.expected {
				t.Errorf("UnmarshalJSON() = %v, expected %v", f, tt.expected)
			}
		})
	}
}

func TestFloat64_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected Float64
		wantErr  bool
	}{
		// Test parsing from numbers
		{
			name:     "parse positive float",
			input:    []byte("123.456789"),
			expected: Float64(123.456789),
			wantErr:  false,
		},
		{
			name:     "parse negative float",
			input:    []byte("-123.456789"),
			expected: Float64(-123.456789),
			wantErr:  false,
		},
		{
			name:     "parse very large number",
			input:    []byte("1.7976931348623157e+308"),
			expected: Float64(1.7976931348623157e+308),
			wantErr:  false,
		},

		// Test parsing from strings
		{
			name:     "parse positive float from string",
			input:    []byte(`"123.456789"`),
			expected: Float64(123.456789),
			wantErr:  false,
		},
		{
			name:     "parse negative float from string",
			input:    []byte(`"-123.456789"`),
			expected: Float64(-123.456789),
			wantErr:  false,
		},

		// Test special values
		{
			name:     "parse infinity",
			input:    []byte(`"Inf"`),
			expected: Float64(math.Inf(1)),
			wantErr:  false,
		},
		{
			name:     "parse negative infinity",
			input:    []byte(`"-Inf"`),
			expected: Float64(math.Inf(-1)),
			wantErr:  false,
		},
		{
			name:     "parse NaN",
			input:    []byte(`"NaN"`),
			expected: Float64(math.NaN()),
			wantErr:  false,
		},

		// Test null and empty cases
		{
			name:     "parse null",
			input:    []byte("null"),
			expected: Float64(0),
			wantErr:  false,
		},
		{
			name:     "parse empty string",
			input:    []byte(`""`),
			expected: Float64(0),
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var f Float64
			err := json.Unmarshal(tt.input, &f)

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

			// Special handling for NaN comparison
			if math.IsNaN(float64(tt.expected)) {
				if !math.IsNaN(float64(f)) {
					t.Errorf("UnmarshalJSON() = %v, expected NaN", f)
				}
			} else if f != tt.expected {
				t.Errorf("UnmarshalJSON() = %v, expected %v", f, tt.expected)
			}
		})
	}
}

func TestFloat_UnmarshalJSON_Integration(t *testing.T) {
	t.Run("mixed float32 and float64 inputs", func(t *testing.T) {
		type TestStruct struct {
			F32 Float32 `json:"f32"`
			F64 Float64 `json:"f64"`
		}

		jsonData := `{
			"f32": 123.45,
			"f64": "987.654321"
		}`

		var result TestStruct
		err := json.Unmarshal([]byte(jsonData), &result)
		if err != nil {
			t.Fatalf("Failed to unmarshal: %v", err)
		}

		if result.F32 != 123.45 {
			t.Errorf("Expected F32 to be 123.45, got %v", result.F32)
		}

		if result.F64 != 987.654321 {
			t.Errorf("Expected F64 to be 987.654321, got %v", result.F64)
		}
	})

	t.Run("all null values", func(t *testing.T) {
		type TestStruct struct {
			F32 Float32 `json:"f32"`
			F64 Float64 `json:"f64"`
		}

		jsonData := `{
			"f32": null,
			"f64": null
		}`

		var result TestStruct
		err := json.Unmarshal([]byte(jsonData), &result)
		if err != nil {
			t.Fatalf("Failed to unmarshal: %v", err)
		}

		if result.F32 != 0 {
			t.Errorf("Expected F32 to be 0, got %v", result.F32)
		}

		if result.F64 != 0 {
			t.Errorf("Expected F64 to be 0, got %v", result.F64)
		}
	})
}

func TestFloat_UnmarshalJSON_EdgeCases(t *testing.T) {
	t.Run("very small number", func(t *testing.T) {
		var f Float64
		err := json.Unmarshal([]byte("1e-100"), &f)
		if err != nil {
			t.Errorf("UnmarshalJSON() unexpected error: %v", err)
		}
		if f != 1e-100 {
			t.Errorf("UnmarshalJSON() = %v, expected 1e-100", f)
		}
	})

	t.Run("precision test", func(t *testing.T) {
		var f Float64
		err := json.Unmarshal([]byte(`"3.141592653589793"`), &f)
		if err != nil {
			t.Errorf("UnmarshalJSON() unexpected error: %v", err)
		}
		expected := 3.141592653589793
		if f != Float64(expected) {
			t.Errorf("UnmarshalJSON() = %v, expected %v", f, expected)
		}
	})
}
