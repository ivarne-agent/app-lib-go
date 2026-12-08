// Package jsonenum reads the enums the .NET platform services write: a number, a number in a string, or the name of
// the member (their reader uses JsonStringEnumConverter).
package jsonenum

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Decode returns the value of the JSON number or string b. A name is matched case-insensitively against names, whose
// keys are lower case. kind names the enum in the error, for example "party type".
func Decode(b []byte, kind string, names map[string]int) (int, error) {
	b = bytes.TrimSpace(b)
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return 0, err
		}
		if n, err := strconv.Atoi(s); err == nil {
			return n, nil
		}
		v, ok := names[strings.ToLower(s)]
		if !ok {
			return 0, fmt.Errorf("unknown %s %q", kind, s)
		}
		return v, nil
	}
	var n int
	if err := json.Unmarshal(b, &n); err != nil {
		return 0, err
	}
	return n, nil
}
