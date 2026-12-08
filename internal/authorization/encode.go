package authorization

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Marshal encodes a request the way System.Text.Json does with JsonSerializerDefaults.Web and the default
// JavaScriptEncoder, so that the bytes equal what the .NET app sends. Differences from encoding/json are only in
// string escaping: .NET writes every non-ASCII character as \uXXXX (uppercase hex, UTF-16 surrogate pairs), and
// also escapes " & ' + < > ` as \u00XX. Control characters use the short forms \b \t \n \f \r.
func Marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return dotnetEscape(bytes.TrimRight(buf.Bytes(), "\n")), nil
}

// dotnetEscape rewrites the string literals of compact JSON produced by encoding/json.
func dotnetEscape(in []byte) []byte {
	var out bytes.Buffer
	out.Grow(len(in) + len(in)/8)
	inString := false
	for i := 0; i < len(in); {
		b := in[i]
		if !inString {
			out.WriteByte(b)
			if b == '"' {
				inString = true
			}
			i++
			continue
		}
		switch {
		case b == '"':
			out.WriteByte(b)
			inString = false
			i++
		case b == '\\':
			// encoding/json escape: \" \\ \n \r \t \u00XX (and \b \f from Go 1.22) -> keep or normalise.
			next := in[i+1]
			switch next {
			case '"':
				writeEscape(&out, '"')
				i += 2
			case 'u':
				var r rune
				fmt.Sscanf(string(in[i+2:i+6]), "%04x", &r)
				writeEscape(&out, r)
				i += 6
			default: // \\ \n \r \t \b \f
				out.WriteByte('\\')
				out.WriteByte(next)
				i += 2
			}
		case b < utf8.RuneSelf:
			if strings.IndexByte("&'+<>`", b) >= 0 || b == 0x7f {
				writeEscape(&out, rune(b))
			} else {
				out.WriteByte(b)
			}
			i++
		default:
			r, size := utf8.DecodeRune(in[i:])
			writeEscape(&out, r)
			i += size
		}
	}
	return out.Bytes()
}

func writeEscape(out *bytes.Buffer, r rune) {
	if r > 0xFFFF {
		r -= 0x10000
		fmt.Fprintf(out, `\u%04X\u%04X`, 0xD800+(r>>10), 0xDC00+(r&0x3FF))
		return
	}
	fmt.Fprintf(out, `\u%04X`, r)
}
