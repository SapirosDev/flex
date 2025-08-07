package types

import (
	"encoding/json"
	"testing"
)

func TestUint_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected Uint
		wantErr  bool
	}{
		{
			name:     "parse positive number",
			input:    []byte("42"),
			expected: Uint(42),
			wantErr:  false,
		},
		{
			name:     "parse zero",
			input:    []byte("0"),
			expected: Uint(0),
			wantErr:  false,
		},
		{
			name:     "parse from string",
			input:    []byte(`"42"`),
			expected: Uint(42),
			wantErr:  false,
		},
		{
			name:     "parse null",
			input:    []byte("null"),
			expected: Uint(0),
			wantErr:  false,
		},
		{
			name:     "parse empty string",
			input:    []byte(`""`),
			expected: Uint(0),
			wantErr:  false,
		},
		{
			name:    "negative number",
			input:   []byte("-1"),
			wantErr: true,
		},
		{
			name:    "negative number from string",
			input:   []byte(`"-1"`),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var i Uint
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

func TestUint8_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected Uint8
		wantErr  bool
	}{
		{
			name:     "parse positive number",
			input:    []byte("42"),
			expected: Uint8(42),
			wantErr:  false,
		},
		{
			name:     "parse max uint8",
			input:    []byte("255"),
			expected: Uint8(255),
			wantErr:  false,
		},
		{
			name:     "parse from string",
			input:    []byte(`"42"`),
			expected: Uint8(42),
			wantErr:  false,
		},
		{
			name:    "overflow uint8",
			input:   []byte("256"),
			wantErr: true,
		},
		{
			name:    "negative number",
			input:   []byte("-1"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var i Uint8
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

func TestUint16_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected Uint16
		wantErr  bool
	}{
		{
			name:     "parse positive number",
			input:    []byte("1234"),
			expected: Uint16(1234),
			wantErr:  false,
		},
		{
			name:     "parse max uint16",
			input:    []byte("65535"),
			expected: Uint16(65535),
			wantErr:  false,
		},
		{
			name:     "parse from string",
			input:    []byte(`"1234"`),
			expected: Uint16(1234),
			wantErr:  false,
		},
		{
			name:    "overflow uint16",
			input:   []byte("65536"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var i Uint16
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

func TestUint32_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected Uint32
		wantErr  bool
	}{
		{
			name:     "parse positive number",
			input:    []byte("123456"),
			expected: Uint32(123456),
			wantErr:  false,
		},
		{
			name:     "parse max uint32",
			input:    []byte("4294967295"),
			expected: Uint32(4294967295),
			wantErr:  false,
		},
		{
			name:     "parse from string",
			input:    []byte(`"123456"`),
			expected: Uint32(123456),
			wantErr:  false,
		},
		{
			name:    "overflow uint32",
			input:   []byte("4294967296"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var i Uint32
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

func TestUint64_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected Uint64
		wantErr  bool
	}{
		{
			name:     "parse positive number",
			input:    []byte("1234567890"),
			expected: Uint64(1234567890),
			wantErr:  false,
		},
		{
			name:     "parse max uint64",
			input:    []byte("18446744073709551615"),
			expected: Uint64(18446744073709551615),
			wantErr:  false,
		},
		{
			name:     "parse from string",
			input:    []byte(`"1234567890"`),
			expected: Uint64(1234567890),
			wantErr:  false,
		},
		{
			name:    "overflow uint64",
			input:   []byte("18446744073709551616"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var i Uint64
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

func TestAllIntegerTypes_Integration(t *testing.T) {
	// Test integration with json.Unmarshal for complete struct
	type TestStruct struct {
		Int8Val   Int8   `json:"int8_val"`
		Int16Val  Int16  `json:"int16_val"`
		Int32Val  Int32  `json:"int32_val"`
		Int64Val  Int64  `json:"int64_val"`
		UintVal   Uint   `json:"uint_val"`
		Uint8Val  Uint8  `json:"uint8_val"`
		Uint16Val Uint16 `json:"uint16_val"`
		Uint32Val Uint32 `json:"uint32_val"`
		Uint64Val Uint64 `json:"uint64_val"`
	}

	tests := []struct {
		name     string
		input    string
		expected TestStruct
		wantErr  bool
	}{
		{
			name: "mixed number and string inputs",
			input: `{
				"int8_val": 42,
				"int16_val": "1234",
				"int32_val": -123456,
				"int64_val": "9876543210",
				"uint_val": 100,
				"uint8_val": "255",
				"uint16_val": 65000,
				"uint32_val": "4000000000",
				"uint64_val": 18000000000000000000
			}`,
			expected: TestStruct{
				Int8Val:   Int8(42),
				Int16Val:  Int16(1234),
				Int32Val:  Int32(-123456),
				Int64Val:  Int64(9876543210),
				UintVal:   Uint(100),
				Uint8Val:  Uint8(255),
				Uint16Val: Uint16(65000),
				Uint32Val: Uint32(4000000000),
				Uint64Val: Uint64(18000000000000000000),
			},
			wantErr: false,
		},
		{
			name: "all null values",
			input: `{
				"int8_val": null,
				"int16_val": null,
				"int32_val": null,
				"int64_val": null,
				"uint_val": null,
				"uint8_val": null,
				"uint16_val": null,
				"uint32_val": null,
				"uint64_val": null
			}`,
			expected: TestStruct{
				Int8Val:   Int8(0),
				Int16Val:  Int16(0),
				Int32Val:  Int32(0),
				Int64Val:  Int64(0),
				UintVal:   Uint(0),
				Uint8Val:  Uint8(0),
				Uint16Val: Uint16(0),
				Uint32Val: Uint32(0),
				Uint64Val: Uint64(0),
			},
			wantErr: false,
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
