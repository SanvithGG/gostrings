package gostrings

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	slugNonAlnum = regexp.MustCompile(`[^a-z0-9]+`)
)

// SplitWords breaks a string into individual word tokens based on camelCase,
// PascalCase, snake_case, kebab-case, or whitespace delimiters.
func SplitWords(s string) []string {
	if s == "" {
		return []string{}
	}

	var words []string
	var current strings.Builder
	runes := []rune(s)
	n := len(runes)

	for i := 0; i < n; i++ {
		r := runes[i]

		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			if current.Len() > 0 {
				words = append(words, current.String())
				current.Reset()
			}
			continue
		}

		if current.Len() > 0 {
			prev := runes[i-1]
			
			// Lowercase to Uppercase transition: e.g., "helloWorld" -> split before 'W'
			if unicode.IsLower(prev) && unicode.IsUpper(r) {
				words = append(words, current.String())
				current.Reset()
			} else if unicode.IsUpper(prev) && unicode.IsUpper(r) && i+1 < n && unicode.IsLower(runes[i+1]) {
				// Acronym followed by CamelCase: e.g., "JSONParser" -> split between 'N' and 'P'
				words = append(words, current.String())
				current.Reset()
			} else if unicode.IsDigit(prev) != unicode.IsDigit(r) && !unicode.IsSpace(prev) {
				// Transition between digits and letters
				words = append(words, current.String())
				current.Reset()
			}
		}

		current.WriteRune(r)
	}

	if current.Len() > 0 {
		words = append(words, current.String())
	}

	return words
}

// ToCamelCase converts a string to camelCase (e.g. "hello_world" -> "helloWorld").
func ToCamelCase(s string) string {
	words := SplitWords(s)
	if len(words) == 0 {
		return ""
	}

	var builder strings.Builder
	for i, word := range words {
		lower := strings.ToLower(word)
		if i == 0 {
			builder.WriteString(lower)
		} else {
			runes := []rune(lower)
			if len(runes) > 0 {
				runes[0] = unicode.ToUpper(runes[0])
				builder.WriteString(string(runes))
			}
		}
	}
	return builder.String()
}

// ToPascalCase converts a string to PascalCase (e.g. "hello_world" -> "HelloWorld").
func ToPascalCase(s string) string {
	words := SplitWords(s)
	if len(words) == 0 {
		return ""
	}

	var builder strings.Builder
	for _, word := range words {
		lower := strings.ToLower(word)
		runes := []rune(lower)
		if len(runes) > 0 {
			runes[0] = unicode.ToUpper(runes[0])
			builder.WriteString(string(runes))
		}
	}
	return builder.String()
}

// ToSnakeCase converts a string to snake_case (e.g. "HelloWorld" -> "hello_world").
func ToSnakeCase(s string) string {
	words := SplitWords(s)
	if len(words) == 0 {
		return ""
	}

	lowers := make([]string, len(words))
	for i, w := range words {
		lowers[i] = strings.ToLower(w)
	}
	return strings.Join(lowers, "_")
}

// ToScreamingSnakeCase converts a string to SCREAMING_SNAKE_CASE (e.g. "helloWorld" -> "HELLO_WORLD").
func ToScreamingSnakeCase(s string) string {
	words := SplitWords(s)
	if len(words) == 0 {
		return ""
	}

	uppers := make([]string, len(words))
	for i, w := range words {
		uppers[i] = strings.ToUpper(w)
	}
	return strings.Join(uppers, "_")
}

// ToKebabCase converts a string to kebab-case (e.g. "HelloWorld" -> "hello-world").
func ToKebabCase(s string) string {
	words := SplitWords(s)
	if len(words) == 0 {
		return ""
	}

	lowers := make([]string, len(words))
	for i, w := range words {
		lowers[i] = strings.ToLower(w)
	}
	return strings.Join(lowers, "-")
}

// ToDotCase converts a string to dot.case (e.g. "HelloWorld" -> "hello.world").
func ToDotCase(s string) string {
	words := SplitWords(s)
	if len(words) == 0 {
		return ""
	}

	lowers := make([]string, len(words))
	for i, w := range words {
		lowers[i] = strings.ToLower(w)
	}
	return strings.Join(lowers, ".")
}

// ToSlug converts a string into a URL-friendly slug (e.g. "Hello, World! 2026" -> "hello-world-2026").
func ToSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = slugNonAlnum.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}
