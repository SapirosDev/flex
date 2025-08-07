package types

import (
	"testing"
)

func TestInt8_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected Int8
		wantErr  bool
	}{
		{
			name:     "parse positive number",
			input:    []byte("42"),
			expected: Int8(42),
			wantErr:  false,
		},
		{
			name:     "parse negative number",
			input:    []byte("-123"),
			expected: Int8(-123),
			wantErr:  false,
		},
		{
			name:     "parse max int8",
			input:    []byte("127"),
			expected: Int8(127),
			wantErr:  false,
		},
		{
			name:     "parse min int8",
			input:    []byte("-128"),
			expected: Int8(-128),
			wantErr:  false,
		},
		{
			name:     "parse from string",
			input:    []byte(`"42"`),
			expected: Int8(42),
			wantErr:  false,
		},
		{
			name:     "parse null",
			input:    []byte("null"),
			expected: Int8(0),
			wantErr:  false,
		},
		{
			name:     "parse empty string",
			input:    []byte(`""`),
			expected: Int8(0),
			wantErr:  false,
		},
		{
			name:    "overflow int8",
			input:   []byte("128"),
			wantErr: true,
		},
		{
			name:    "underflow int8",
			input:   []byte("-129"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var i Int8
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

func TestInt16_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected Int16
		wantErr  bool
	}{
		{
			name:     "parse positive number",
			input:    []byte("1234"),
			expected: Int16(1234),
			wantErr:  false,
		},
		{
			name:     "parse max int16",
			input:    []byte("32767"),
			expected: Int16(32767),
			wantErr:  false,
		},
		{
			name:     "parse min int16",
			input:    []byte("-32768"),
			expected: Int16(-32768),
			wantErr:  false,
		},
		{
			name:     "parse from string",
			input:    []byte(`"1234"`),
			expected: Int16(1234),
			wantErr:  false,
		},
		{
			name:    "overflow int16",
			input:   []byte("32768"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var i Int16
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

func TestInt32_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected Int32
		wantErr  bool
	}{
		{
			name:     "parse positive number",
			input:    []byte("123456"),
			expected: Int32(123456),
			wantErr:  false,
		},
		{
			name:     "parse max int32",
			input:    []byte("2147483647"),
			expected: Int32(2147483647),
			wantErr:  false,
		},
		{
			name:     "parse min int32",
			input:    []byte("-2147483648"),
			expected: Int32(-2147483648),
			wantErr:  false,
		},
		{
			name:     "parse from string",
			input:    []byte(`"123456"`),
			expected: Int32(123456),
			wantErr:  false,
		},
		{
			name:    "overflow int32",
			input:   []byte("2147483648"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var i Int32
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

func TestInt64_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected Int64
		wantErr  bool
	}{
		{
			name:     "parse positive number",
			input:    []byte("1234567890"),
			expected: Int64(1234567890),
			wantErr:  false,
		},
		{
			name:     "parse max int64",
			input:    []byte("9223372036854775807"),
			expected: Int64(9223372036854775807),
			wantErr:  false,
		},
		{
			name:     "parse min int64",
			input:    []byte("-9223372036854775808"),
			expected: Int64(-9223372036854775808),
			wantErr:  false,
		},
		{
			name:     "parse from string",
			input:    []byte(`"1234567890"`),
			expected: Int64(1234567890),
			wantErr:  false,
		},
		{
			name:    "overflow int64",
			input:   []byte("9223372036854775808"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var i Int64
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
