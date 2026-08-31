package gostrings

import (
	"reflect"
	"testing"
)

func TestSplitWords(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"", []string{}},
		{"helloWorld", []string{"hello", "World"}},
		{"HelloWorld", []string{"Hello", "World"}},
		{"hello_world", []string{"hello", "world"}},
		{"hello-world", []string{"hello", "world"}},
		{"HELLO_WORLD", []string{"HELLO", "WORLD"}},
		{"getUserByID", []string{"get", "User", "By", "ID"}},
		{"JSONParser2026", []string{"JSON", "Parser", "2026"}},
	}

	for _, tt := range tests {
		got := SplitWords(tt.input)
		if !reflect.DeepEqual(got, tt.expected) {
			t.Errorf("SplitWords(%q) = %v, want %v", tt.input, got, tt.expected)
		}
	}
}

func TestToCamelCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"hello_world", "helloWorld"},
		{"Hello World", "helloWorld"},
		{"HELLO_WORLD", "helloWorld"},
		{"kebab-case-string", "kebabCaseString"},
		{"alreadyCamelCase", "alreadyCamelCase"},
	}

	for _, tt := range tests {
		got := ToCamelCase(tt.input)
		if got != tt.expected {
			t.Errorf("ToCamelCase(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestToPascalCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"hello_world", "HelloWorld"},
		{"hello world", "HelloWorld"},
		{"kebab-case", "KebabCase"},
		{"camelCase", "CamelCase"},
	}

	for _, tt := range tests {
		got := ToPascalCase(tt.input)
		if got != tt.expected {
			t.Errorf("ToPascalCase(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestToSnakeCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"HelloWorld", "hello_world"},
		{"helloWorld", "hello_world"},
		{"hello-world", "hello_world"},
		{"Hello World", "hello_world"},
	}

	for _, tt := range tests {
		got := ToSnakeCase(tt.input)
		if got != tt.expected {
			t.Errorf("ToSnakeCase(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestToScreamingSnakeCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"HelloWorld", "HELLO_WORLD"},
		{"hello_world", "HELLO_WORLD"},
		{"hello-world", "HELLO_WORLD"},
	}

	for _, tt := range tests {
		got := ToScreamingSnakeCase(tt.input)
		if got != tt.expected {
			t.Errorf("ToScreamingSnakeCase(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestToKebabCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"HelloWorld", "hello-world"},
		{"hello_world", "hello-world"},
		{"Hello World", "hello-world"},
	}

	for _, tt := range tests {
		got := ToKebabCase(tt.input)
		if got != tt.expected {
			t.Errorf("ToKebabCase(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestToDotCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"HelloWorld", "hello.world"},
		{"hello_world", "hello.world"},
		{"Hello World", "hello.world"},
	}

	for _, tt := range tests {
		got := ToDotCase(tt.input)
		if got != tt.expected {
			t.Errorf("ToDotCase(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestToSlug(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"Hello, World!", "hello-world"},
		{"Go 1.22 is Awesome! :)", "go-1-22-is-awesome"},
		{"  Spaces & Symbols #42  ", "spaces-symbols-42"},
	}

	for _, tt := range tests {
		got := ToSlug(tt.input)
		if got != tt.expected {
			t.Errorf("ToSlug(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}
