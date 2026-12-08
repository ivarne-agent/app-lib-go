// Package guid is the GUID text form Storage uses for instance and data element ids: 8-4-4-4-12 hexadecimal digits.
//
// The public package formdata has its own 7-line generator for row ids, because it must not depend on anything
// beyond the standard library.
package guid

import (
	"crypto/rand"
	"fmt"
)

// Valid reports whether s is a GUID in text form, in either letter case.
func Valid(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i := range len(s) {
		c := s[i]
		switch {
		case i == 8 || i == 13 || i == 18 || i == 23:
			if c != '-' {
				return false
			}
		case !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'):
			return false
		}
	}
	return true
}

// New returns a random (version 4) GUID in lower case.
func New() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
