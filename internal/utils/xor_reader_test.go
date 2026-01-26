package utils

import (
	"bytes"
	"io"
	"testing"
)

func TestXORReader_Read(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		key      []byte
		expected []byte
	}{
		{
			name:     "simple xor",
			input:    []byte{0x01, 0x02, 0x03, 0x04},
			key:      []byte{0xFF},
			expected: []byte{0xFE, 0xFD, 0xFC, 0xFB},
		},
		{
			name:     "multi-byte key",
			input:    []byte{0x01, 0x02, 0x03, 0x04},
			key:      []byte{0x01, 0x02},
			expected: []byte{0x00, 0x00, 0x02, 0x06},
		},
		{
			name:     "empty key",
			input:    []byte{0x01, 0x02, 0x03, 0x04},
			key:      []byte{},
			expected: []byte{0x01, 0x02, 0x03, 0x04},
		},
		{
			name:     "repeating key pattern",
			input:    []byte{0x10, 0x20, 0x30, 0x40, 0x50, 0x60},
			key:      []byte{0x0F, 0x0F},
			expected: []byte{0x1F, 0x2F, 0x3F, 0x4F, 0x5F, 0x6F},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := NewXORReader(bytes.NewReader(tt.input), tt.key)
			result := make([]byte, len(tt.input))
			n, err := reader.Read(result)

			if err != nil && err != io.EOF {
				t.Fatalf("unexpected error: %v", err)
			}

			if n != len(tt.expected) {
				t.Fatalf("expected %d bytes read, got %d", len(tt.expected), n)
			}

			if !bytes.Equal(result, tt.expected) {
				t.Fatalf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestXORReader_MultipleReads(t *testing.T) {
	input := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}
	key := []byte{0x0F, 0x0F}
	expected := []byte{0x0E, 0x0D, 0x0C, 0x0B, 0x0A, 0x09}

	reader := NewXORReader(bytes.NewReader(input), key)

	// Read in two chunks
	result1 := make([]byte, 3)
	n1, err := reader.Read(result1)
	if err != nil {
		t.Fatalf("unexpected error on first read: %v", err)
	}

	result2 := make([]byte, 3)
	n2, err := reader.Read(result2)
	if err != nil && err != io.EOF {
		t.Fatalf("unexpected error on second read: %v", err)
	}

	combined := append(result1[:n1], result2[:n2]...)
	if !bytes.Equal(combined, expected) {
		t.Fatalf("expected %v, got %v", expected, combined)
	}
}

func TestXORReader_EOF(t *testing.T) {
	input := []byte{0x01, 0x02}
	key := []byte{0xFF}

	reader := NewXORReader(bytes.NewReader(input), key)

	// Read all data
	result := make([]byte, 2)
	reader.Read(result)

	// Try to read again, should get EOF
	result2 := make([]byte, 1)
	_, err := reader.Read(result2)
	if err != io.EOF {
		t.Fatalf("expected EOF, got %v", err)
	}
}
