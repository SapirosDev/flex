package types

import (
	"testing"
)

func TestBool_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected Bool
		wantErr  bool
	}{
		// Direct boolean values
		{
			name:     "parse true boolean",
			input:    []byte("true"),
			expected: Bool(true),
			wantErr:  false,
		},
		{
			name:     "parse false boolean",
			input:    []byte("false"),
			expected: Bool(false),
			wantErr:  false,
		},
		// String representations of true
		{
			name:     "parse 'true' string",
			input:    []byte(`"true"`),
			expected: Bool(true),
			wantErr:  false,
		},
		{
			name:     "parse 'True' string",
			input:    []byte(`"True"`),
			expected: Bool(true),
			wantErr:  false,
		},
		{
			name:     "parse 'TRUE' string",
			input:    []byte(`"TRUE"`),
			expected: Bool(true),
			wantErr:  false,
		},
		{
			name:     "parse '1' string",
			input:    []byte(`"1"`),
			expected: Bool(true),
			wantErr:  false,
		},
		// String representations of false
		{
			name:     "parse 'false' string",
			input:    []byte(`"false"`),
			expected: Bool(false),
			wantErr:  false,
		},
		{
			name:     "parse 'False' string",
			input:    []byte(`"False"`),
			expected: Bool(false),
			wantErr:  false,
		},
		{
			name:     "parse 'FALSE' string",
			input:    []byte(`"FALSE"`),
			expected: Bool(false),
			wantErr:  false,
		},
		{
			name:     "parse '0' string",
			input:    []byte(`"0"`),
			expected: Bool(false),
			wantErr:  false,
		},
		// Numeric values (only 0 and 1 are valid)
		{
			name:     "parse 1 number",
			input:    []byte("1"),
			expected: Bool(true),
			wantErr:  false,
		},
		{
			name:     "parse 0 number",
			input:    []byte("0"),
			expected: Bool(false),
			wantErr:  false,
		},
		// Invalid numeric values (should return error)
		{
			name:     "parse invalid positive number",
			input:    []byte("42"),
			expected: Bool(false),
			wantErr:  true,
		},
		{
			name:     "parse invalid negative number",
			input:    []byte("-5"),
			expected: Bool(false),
			wantErr:  true,
		},
		{
			name:     "parse invalid float number",
			input:    []byte("3.14"),
			expected: Bool(false),
			wantErr:  true,
		},
		{
			name:     "parse invalid float zero",
			input:    []byte("0.0"),
			expected: Bool(false),
			wantErr:  true,
		},
		// String numeric values (only "0" and "1" are valid)
		{
			name:     "parse invalid '42' string",
			input:    []byte(`"42"`),
			expected: Bool(false),
			wantErr:  true,
		},
		{
			name:     "parse invalid '-5' string",
			input:    []byte(`"-5"`),
			expected: Bool(false),
			wantErr:  true,
		},
		{
			name:     "parse invalid '3.14' string",
			input:    []byte(`"3.14"`),
			expected: Bool(false),
			wantErr:  true,
		},
		{
			name:     "parse invalid '0.0' string",
			input:    []byte(`"0.0"`),
			expected: Bool(false),
			wantErr:  true,
		},
		// Null and empty values
		{
			name:     "parse null",
			input:    []byte("null"),
			expected: Bool(false),
			wantErr:  false,
		},
		{
			name:     "parse empty string",
			input:    []byte(`""`),
			expected: Bool(false),
			wantErr:  false,
		},
		{
			name:     "parse 'null' string",
			input:    []byte(`"null"`),
			expected: Bool(false),
			wantErr:  false,
		},
		// Invalid cases
		{
			name:     "parse invalid string",
			input:    []byte(`"invalid"`),
			expected: Bool(false),
			wantErr:  true,
		},
		{
			name:     "parse invalid JSON",
			input:    []byte(`invalid`),
			expected: Bool(false),
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b Bool
			err := b.UnmarshalJSON(tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("Bool.UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && b != tt.expected {
				t.Errorf("Bool.UnmarshalJSON() = %v, want %v", b, tt.expected)
			}
		})
	}
}
