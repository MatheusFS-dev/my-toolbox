// Package text holds small string helpers shared by the terminal features.
package text

import (
	"path/filepath"
	"strings"
	"unicode"
)

// FilenameTitle turns a dash or underscore separated file name into a title.
func FilenameTitle(slug string) string {
	words := strings.FieldsFunc(slug, func(character rune) bool {
		return character == '-' || character == '_'
	})
	for index, word := range words {
		runes := []rune(strings.ToLower(word))
		if len(runes) > 0 {
			runes[0] = unicode.ToUpper(runes[0])
		}
		words[index] = string(runes)
	}
	return strings.Join(words, " ")
}

// WarningPath shows path relative to root, or unchanged when it cannot.
func WarningPath(root string, path string) string {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(relative)
}

// NormalizeText collapses every run of whitespace into one space.
func NormalizeText(value string) string {
	return strings.Join(strings.Fields(value), " ")
}
