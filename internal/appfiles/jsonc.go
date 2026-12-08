package appfiles

import "bytes"

// utf8BOM is stripped from every app file; Visual Studio and Altinn Studio templates both write it.
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// standardize turns the JSON dialect Altinn app files may use (comments and trailing commas, as
// AppFileJson.DocumentOptions in .NET allows) into strict JSON. It does not validate; the caller parses the result.
func standardize(in []byte) []byte {
	in = bytes.TrimPrefix(in, utf8BOM)
	out := make([]byte, 0, len(in))
	for i := 0; i < len(in); i++ {
		c := in[i]
		switch {
		case c == '"':
			start := i
			for i++; i < len(in); i++ {
				if in[i] == '\\' {
					i++
					continue
				}
				if in[i] == '"' {
					break
				}
			}
			end := min(i+1, len(in))
			out = append(out, in[start:end]...)
		case c == '/' && i+1 < len(in) && in[i+1] == '/':
			for i < len(in) && in[i] != '\n' {
				i++
			}
			out = append(out, '\n')
		case c == '/' && i+1 < len(in) && in[i+1] == '*':
			i += 2
			for i+1 < len(in) && !(in[i] == '*' && in[i+1] == '/') {
				i++
			}
			i++
			out = append(out, ' ')
		case c == ',':
			// A comma directly before a closing bracket is a trailing comma.
			j := i + 1
			for j < len(in) {
				switch {
				case in[j] == ' ' || in[j] == '\t' || in[j] == '\r' || in[j] == '\n':
					j++
					continue
				case in[j] == '/' && j+1 < len(in) && in[j+1] == '/':
					for j < len(in) && in[j] != '\n' {
						j++
					}
					continue
				case in[j] == '/' && j+1 < len(in) && in[j+1] == '*':
					j += 2
					for j+1 < len(in) && !(in[j] == '*' && in[j+1] == '/') {
						j++
					}
					j += 2
					continue
				}
				break
			}
			if j < len(in) && (in[j] == '}' || in[j] == ']') {
				continue
			}
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}
	return out
}
