# gostrings 🚀

[![Go CI](https://github.com/SanvithGG/gostrings/actions/workflows/go.yml/badge.svg)](https://github.com/SanvithGG/gostrings/actions/workflows/go.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/SanvithGG/gostrings.svg)](https://pkg.go.dev/github.com/SanvithGG/gostrings)
[![Go Report Card](https://goreportcard.com/badge/github.com/SanvithGG/gostrings)](https://goreportcard.com/report/github.com/SanvithGG/gostrings)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

A clean, zero-dependency, idiomatic Go library for string casing, manipulation, and text transformation.

---

## ✨ Features

- **Casing Conversions**: `camelCase`, `PascalCase`, `snake_case`, `SCREAMING_SNAKE_CASE`, `kebab-case`, `dot.case`.
- **URL Slugs**: Generate clean, sanitized URL slugs with `ToSlug()`.
- **UTF-8 Rune-Safe Operations**: Reversing, truncating, and padding multi-byte UTF-8 characters and emojis safely.
- **Convenience Helpers**: `WordCount`, `IsBlank`, `Mask` (for sensitive credentials), `PadLeft`, `PadRight`, `Center`, `ContainsAny`, and `ContainsAll`.
- **Zero External Dependencies**: Pure standard library implementation.

---

## 📦 Installation

```bash
go get github.com/SanvithGG/gostrings
```

---

## 🚀 Quick Start

```go
package main

import (
	"fmt"
	"github.com/SanvithGG/gostrings"
)

func main() {
	// Casing Transformations
	fmt.Println(gostrings.ToCamelCase("hello_world_2026")) // "helloWorld2026"
	fmt.Println(gostrings.ToPascalCase("hello-world"))      // "HelloWorld"
	fmt.Println(gostrings.ToSnakeCase("helloWorld"))        // "hello_world"
	fmt.Println(gostrings.ToKebabCase("UserProfileData"))   // "user-profile-data"
	fmt.Println(gostrings.ToSlug("Hello, World! 🚀"))       // "hello-world"

	// Rune-Safe Reversal & Truncation
	fmt.Println(gostrings.Reverse("Hello 🚀"))              // "🚀 olleH"
	fmt.Println(gostrings.Truncate("Golang is awesome", 12, "...")) // "Golang is..."

	// Masking Sensitive Information
	fmt.Println(gostrings.Mask("sk-1234567890abcdef", 3, 4, '*')) // "sk-*********cdef"

	// Padding & Centering
	fmt.Println(gostrings.PadLeft("42", 5, '0'))  // "00042"
	fmt.Println(gostrings.Center("Go", 8, '-'))   // "---Go---"
}
```

---

## 📖 API Documentation

Detailed package documentation is available on [pkg.go.dev](https://pkg.go.dev/github.com/SanvithGG/gostrings).

---

## 🧪 Running Tests

```bash
go test -v -cover ./...
```

---

## 📄 License

MIT © [SanvithGG](https://github.com/SanvithGG)
