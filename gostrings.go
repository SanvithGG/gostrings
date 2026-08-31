// Package gostrings provides a collection of zero-dependency, idiomatic string manipulation,
// casing conversion, and text transformation utilities for Go.
package gostrings

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Reverse returns the string reversed, correctly preserving multi-byte UTF-8 characters.
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Truncate shortens a string to a maximum length (in runes), appending suffix if truncation occurs.
// If the original string is already within maxLen, it is returned unchanged.
func Truncate(s string, maxLen int, suffix string) string {
	if maxLen <= 0 {
		return ""
	}

	runeCount := utf8.RuneCountInString(s)
	if runeCount <= maxLen {
		return s
	}

	suffixRunes := []rune(suffix)
	suffixLen := len(suffixRunes)

	if maxLen <= suffixLen {
		return string(suffixRunes[:maxLen])
	}

	runes := []rune(s)
	cutLength := maxLen - suffixLen
	return string(runes[:cutLength]) + suffix
}

// WordCount returns the number of whitespace-delimited words in a string.
func WordCount(s string) int {
	return len(strings.Fields(s))
}

// IsBlank returns true if the string is empty or contains only whitespace characters.
func IsBlank(s string) bool {
	return len(strings.TrimSpace(s)) == 0
}

// PadLeft pads a string with padChar on the left side until it reaches targetLength (in runes).
func PadLeft(s string, targetLength int, padChar rune) string {
	runeCount := utf8.RuneCountInString(s)
	if runeCount >= targetLength {
		return s
	}

	padCount := targetLength - runeCount
	return strings.Repeat(string(padChar), padCount) + s
}

// PadRight pads a string with padChar on the right side until it reaches targetLength (in runes).
func PadRight(s string, targetLength int, padChar rune) string {
	runeCount := utf8.RuneCountInString(s)
	if runeCount >= targetLength {
		return s
	}

	padCount := targetLength - runeCount
	return s + strings.Repeat(string(padChar), padCount)
}

// Center centers a string by padding both left and right with padChar until it reaches targetLength.
func Center(s string, targetLength int, padChar rune) string {
	runeCount := utf8.RuneCountInString(s)
	if runeCount >= targetLength {
		return s
	}

	totalPad := targetLength - runeCount
	leftPad := totalPad / 2
	rightPad := totalPad - leftPad

	return strings.Repeat(string(padChar), leftPad) + s + strings.Repeat(string(padChar), rightPad)
}

// ContainsAny returns true if the string contains at least one of the given substrings.
func ContainsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// ContainsAll returns true if the string contains all of the specified substrings.
func ContainsAll(s string, substrs ...string) bool {
	if len(substrs) == 0 {
		return true
	}
	for _, sub := range substrs {
		if !strings.Contains(s, sub) {
			return false
		}
	}
	return true
}

// Mask hides characters in the string with maskChar, leaving visibleStart runes at the beginning
// and visibleEnd runes at the end. Useful for masking emails, API keys, or credit card numbers.
func Mask(s string, visibleStart int, visibleEnd int, maskChar rune) string {
	runes := []rune(s)
	length := len(runes)

	if length == 0 {
		return ""
	}

	if visibleStart < 0 {
		visibleStart = 0
	}
	if visibleEnd < 0 {
		visibleEnd = 0
	}

	if visibleStart+visibleEnd >= length {
		return s
	}

	maskCount := length - visibleStart - visibleEnd
	return string(runes[:visibleStart]) + strings.Repeat(string(maskChar), maskCount) + string(runes[length-visibleEnd:])
}

// RemoveSpaces removes all whitespace characters from the string.
func RemoveSpaces(s string) string {
	var b strings.Builder
	for _, r := range s {
		if !unicode.IsSpace(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
