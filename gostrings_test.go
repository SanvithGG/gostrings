package gostrings

import (
	"testing"
)

func TestReverse(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"hello", "olleh"},
		{"Golang", "gnaloG"},
		{"こんにちは", "はちにんこ"}, // UTF-8 multibyte
		{"🚀 Go!", "!oG 🚀"},      // Emoji & symbols
	}

	for _, tt := range tests {
		got := Reverse(tt.input)
		if got != tt.expected {
			t.Errorf("Reverse(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input    string
		maxLen   int
		suffix   string
		expected string
	}{
		{"", 5, "...", ""},
		{"hello", 10, "...", "hello"},
		{"hello world", 8, "...", "hello..."},
		{"golang", 3, "..", "g.."},
		{"short", 0, "...", ""},
		{"日本語テキスト", 5, "..", "日本語.."},
	}

	for _, tt := range tests {
		got := Truncate(tt.input, tt.maxLen, tt.suffix)
		if got != tt.expected {
			t.Errorf("Truncate(%q, %d, %q) = %q, want %q", tt.input, tt.maxLen, tt.suffix, got, tt.expected)
		}
	}
}

func TestWordCount(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"", 0},
		{"   ", 0},
		{"hello world", 2},
		{"   one   two   three   ", 3},
		{"Go is simple, fast, and secure.", 6},
	}

	for _, tt := range tests {
		got := WordCount(tt.input)
		if got != tt.expected {
			t.Errorf("WordCount(%q) = %d, want %d", tt.input, got, tt.expected)
		}
	}
}

func TestIsBlank(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"", true},
		{"   \t\n  ", true},
		{"a", false},
		{"  hello  ", false},
	}

	for _, tt := range tests {
		got := IsBlank(tt.input)
		if got != tt.expected {
			t.Errorf("IsBlank(%q) = %v, want %v", tt.input, got, tt.expected)
		}
	}
}

func TestPadLeft(t *testing.T) {
	tests := []struct {
		input    string
		length   int
		padChar  rune
		expected string
	}{
		{"42", 5, '0', "00042"},
		{"hello", 5, ' ', "hello"},
		{"hello", 3, ' ', "hello"},
		{"go", 4, '-', "--go"},
	}

	for _, tt := range tests {
		got := PadLeft(tt.input, tt.length, tt.padChar)
		if got != tt.expected {
			t.Errorf("PadLeft(%q, %d, %c) = %q, want %q", tt.input, tt.length, tt.padChar, got, tt.expected)
		}
	}
}

func TestPadRight(t *testing.T) {
	tests := []struct {
		input    string
		length   int
		padChar  rune
		expected string
	}{
		{"42", 5, '0', "42000"},
		{"hello", 5, ' ', "hello"},
		{"hello", 3, ' ', "hello"},
		{"go", 4, '-', "go--"},
	}

	for _, tt := range tests {
		got := PadRight(tt.input, tt.length, tt.padChar)
		if got != tt.expected {
			t.Errorf("PadRight(%q, %d, %c) = %q, want %q", tt.input, tt.length, tt.padChar, got, tt.expected)
		}
	}
}

func TestCenter(t *testing.T) {
	tests := []struct {
		input    string
		length   int
		padChar  rune
		expected string
	}{
		{"Go", 6, '-', "--Go--"},
		{"Go", 5, '-', "-Go--"},
		{"Golang", 4, '*', "Golang"},
	}

	for _, tt := range tests {
		got := Center(tt.input, tt.length, tt.padChar)
		if got != tt.expected {
			t.Errorf("Center(%q, %d, %c) = %q, want %q", tt.input, tt.length, tt.padChar, got, tt.expected)
		}
	}
}

func TestContainsAny(t *testing.T) {
	if !ContainsAny("golang is cool", "rust", "cool", "python") {
		t.Errorf("expected true")
	}
	if ContainsAny("golang is cool", "java", "c++") {
		t.Errorf("expected false")
	}
}

func TestContainsAll(t *testing.T) {
	if !ContainsAll("golang is cool and fast", "golang", "fast") {
		t.Errorf("expected true")
	}
	if ContainsAll("golang is cool", "golang", "slow") {
		t.Errorf("expected false")
	}
}

func TestMask(t *testing.T) {
	tests := []struct {
		input    string
		start    int
		end      int
		maskChar rune
		expected string
	}{
		{"", 2, 2, '*', ""},
		{"1234567890", 2, 2, '*', "12******90"},
		{"secret_api_key_12345", 4, 4, '•', "secr••••••••••••2345"},
		{"short", 3, 3, '*', "short"},
	}

	for _, tt := range tests {
		got := Mask(tt.input, tt.start, tt.end, tt.maskChar)
		if got != tt.expected {
			t.Errorf("Mask(%q, %d, %d, %c) = %q, want %q", tt.input, tt.start, tt.end, tt.maskChar, got, tt.expected)
		}
	}
}

func TestRemoveSpaces(t *testing.T) {
	got := RemoveSpaces("  g  o  l a n g \n \t ")
	if got != "golang" {
		t.Errorf("RemoveSpaces() = %q, want %q", got, "golang")
	}
}
