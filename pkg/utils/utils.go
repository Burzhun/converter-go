package utils

import (
	"crypto/rand"
	"fmt"
	"regexp"
	"strings"
)

var invalidBaseChars = regexp.MustCompile(`[^a-zA-Zа-яА-ЯёЁ0-9_]`)
var validExt = regexp.MustCompile(`^[a-z0-9]{3,4}$`)

func sanitizeBase(part string) string {
	return invalidBaseChars.ReplaceAllString(part, "_")
}

// FormatFileName sanitizes a filename, keeping the extension and replacing
// invalid characters in the base parts with underscores.
func FormatFileName(fileName string) string {
	fileName = strings.TrimSpace(fileName)
	parts := strings.Split(fileName, ".")

	var ext string
	var baseParts []string

	if len(parts) == 1 {
		baseParts = []string{sanitizeBase(parts[0])}
		ext = "txt"
	} else {
		ext = parts[len(parts)-1]
		baseParts = make([]string, len(parts)-1)
		for i, p := range parts[:len(parts)-1] {
			baseParts[i] = sanitizeBase(p)
		}
	}

	lower := strings.ToLower(ext)
	runes := []rune(lower)
	for i, r := range runes {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')) {
			runes[i] = '_'
		}
	}
	processedExt := string(runes)

	if !validExt.MatchString(processedExt) {
		ext = "pdf"
	} else {
		ext = processedExt
	}

	for i, p := range baseParts {
		if p == "" {
			baseParts[i] = "file"
		} else if len([]rune(p)) > 250 {
			baseParts[i] = string([]rune(p)[:250])
		}
	}

	return strings.Join(baseParts, ".") + "." + ext
}

// ReplaceExtension replaces the file extension with the given one.
func ReplaceExtension(filename, ext string) string {
	parts := strings.Split(filename, ".")
	if len(parts) > 1 {
		parts[len(parts)-1] = ext
	} else {
		parts = append(parts, ext)
	}
	return strings.Join(parts, ".")
}

// NewUUID generates a random UUID v4.
func NewUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
