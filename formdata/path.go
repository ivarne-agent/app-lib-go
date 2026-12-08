package formdata

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type segKind uint8

const (
	// segName is a property name written in a dotted path. Unlike the others it can be completed with a row index
	// from the context when the property is a list.
	segName segKind = iota
	// segKey is a property name that is final: no completion.
	segKey
	// segIdx is a row index.
	segIdx
	// segTok is a JSON Pointer token that looks like an array index. Whether it is an index or a property name
	// depends on the node it is applied to.
	segTok
	// segAppend is the JSON Pointer token "-", the position after the last row.
	segAppend
)

type segment struct {
	kind  segKind
	key   string // segName, segKey, segTok (the token text)
	index int    // segIdx, segTok (when the token is a valid index)
}

// Path is a parsed location in a document. The zero value is the document root.
//
// A Path is immutable: Child and Row return new paths. It can be built from either syntax and is turned into
// either spelling with Dotted and Pointer.
type Path struct{ segs []segment }

// Errors for path syntax, matched with errors.Is. They are wrapped in a *PathError.
var (
	// ErrPathSyntax is a path string that cannot be parsed.
	ErrPathSyntax = errors.New("invalid path")
	// ErrAmbiguous is a JSON Pointer token that may be an index or a property name, where nothing decides which.
	ErrAmbiguous = errors.New("ambiguous path token")
)

// Parse reads a path in either syntax. A string that starts with '/' is a JSON Pointer (RFC 6901); everything
// else, including the empty string, is a dotted path. The empty string is the root in both.
func Parse(s string) (Path, error) {
	if strings.HasPrefix(s, "/") {
		return ParsePointer(s)
	}
	return ParseDotted(s)
}

// ParseDotted reads an Altinn dotted path such as "applicant.children[2].age". A name cannot be empty, cannot
// start with '/' and cannot contain '.', '[' or ']'; indexes are non-negative decimal numbers.
func ParseDotted(s string) (Path, error) {
	if s == "" {
		return Path{}, nil
	}
	var segs []segment
	i := 0
	for {
		start := i
		for i < len(s) && s[i] != '.' && s[i] != '[' && s[i] != ']' {
			i++
		}
		name := s[start:i]
		switch {
		case name == "":
			return Path{}, syntaxErr(s, "empty property name at position %d", start)
		case name[0] == '/':
			return Path{}, syntaxErr(s, "a property name cannot start with '/' (use a JSON Pointer)")
		}
		segs = append(segs, segment{kind: segName, key: name})
		for i < len(s) && s[i] == '[' {
			end := strings.IndexByte(s[i:], ']')
			if end < 0 {
				return Path{}, syntaxErr(s, "missing ']' after position %d", i)
			}
			digits := s[i+1 : i+end]
			n, ok := parseIndex(digits)
			if !ok {
				return Path{}, syntaxErr(s, "invalid row index %q", digits)
			}
			segs = append(segs, segment{kind: segIdx, index: n})
			i += end + 1
		}
		if i == len(s) {
			return Path{segs}, nil
		}
		if s[i] != '.' {
			return Path{}, syntaxErr(s, "unexpected %q at position %d", s[i], i)
		}
		i++
		if i == len(s) {
			return Path{}, syntaxErr(s, "trailing '.'")
		}
	}
}

// ParsePointer reads a JSON Pointer such as "/applicant/children/2/age". A token that looks like an array index
// stays undecided until the path is resolved against a document or schema; "-" is the append position.
func ParsePointer(s string) (Path, error) {
	if s == "" {
		return Path{}, nil
	}
	if s[0] != '/' {
		return Path{}, syntaxErr(s, "a JSON Pointer is empty or starts with '/'")
	}
	var segs []segment
	for _, raw := range strings.Split(s[1:], "/") {
		tok, err := unescapePointerToken(raw)
		if err != nil {
			return Path{}, syntaxErr(s, "%v", err)
		}
		switch {
		case tok == "-":
			segs = append(segs, segment{kind: segAppend, key: tok})
		default:
			if isPointerIndex(tok) {
				n, _ := parseIndex(tok)
				segs = append(segs, segment{kind: segTok, key: tok, index: n})
			} else {
				segs = append(segs, segment{kind: segKey, key: tok})
			}
		}
	}
	return Path{segs}, nil
}

// isPointerIndex reports whether a JSON Pointer token has the form of an array index: one to nine decimal digits
// and no leading zero (RFC 6901), except "0" itself.
func isPointerIndex(s string) bool {
	_, ok := parseIndex(s)
	return ok && (s == "0" || s[0] != '0')
}

func parseIndex(s string) (int, bool) {
	if s == "" || len(s) > 9 {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}

func unescapePointerToken(raw string) (string, error) {
	if !strings.Contains(raw, "~") {
		return raw, nil
	}
	var b strings.Builder
	for i := 0; i < len(raw); i++ {
		if raw[i] != '~' {
			b.WriteByte(raw[i])
			continue
		}
		if i+1 >= len(raw) || (raw[i+1] != '0' && raw[i+1] != '1') {
			return "", fmt.Errorf("invalid escape in token %q: '~' must be followed by 0 or 1", raw)
		}
		if raw[i+1] == '0' {
			b.WriteByte('~')
		} else {
			b.WriteByte('/')
		}
		i++
	}
	return b.String(), nil
}

func escapePointerToken(s string) string {
	if !strings.ContainsAny(s, "~/") {
		return s
	}
	return strings.NewReplacer("~", "~0", "/", "~1").Replace(s)
}

// IsRoot reports whether p is the document root.
func (p Path) IsRoot() bool { return len(p.segs) == 0 }

// Len is the number of segments; a row index is a segment of its own.
func (p Path) Len() int { return len(p.segs) }

// Child returns p with a property name appended.
func (p Path) Child(key string) Path { return p.with(segment{kind: segKey, key: key}) }

// Row returns p with a row index appended. A negative index gives a path that matches nothing.
func (p Path) Row(index int) Path { return p.with(segment{kind: segIdx, index: index}) }

// Parent returns p without its last segment. The parent of the root is the root.
func (p Path) Parent() Path {
	if len(p.segs) == 0 {
		return p
	}
	return Path{p.segs[: len(p.segs)-1 : len(p.segs)-1]}
}

func (p Path) with(s segment) Path {
	n := make([]segment, len(p.segs)+1)
	copy(n, p.segs)
	n[len(p.segs)] = s
	return Path{n}
}

func (p Path) join(rel Path) Path {
	n := make([]segment, 0, len(p.segs)+len(rel.segs))
	n = append(n, p.segs...)
	return Path{append(n, rel.segs...)}
}

// Dotted returns the dotted spelling, such as "a.b[2].c". It is an error for a path that has an undecided pointer
// token (resolve it first with Document.Resolve), the append token, a row index that does not follow a property
// name, or a property name that the dotted syntax cannot spell; use Pointer for those.
func (p Path) Dotted() (string, error) {
	var b strings.Builder
	for i, s := range p.segs {
		switch s.kind {
		case segName, segKey:
			if s.key == "" || s.key[0] == '/' || strings.ContainsAny(s.key, ".[]") {
				return "", fmt.Errorf("%w: property %q cannot be written as a dotted path", ErrPathSyntax, s.key)
			}
			if i > 0 {
				b.WriteByte('.')
			}
			b.WriteString(s.key)
		case segIdx:
			if i == 0 || s.index < 0 {
				return "", fmt.Errorf("%w: row index %d has no property before it", ErrPathSyntax, s.index)
			}
			b.WriteByte('[')
			b.WriteString(strconv.Itoa(s.index))
			b.WriteByte(']')
		case segTok:
			return "", fmt.Errorf("%w: %q in %s may be a row index or a property name", ErrAmbiguous, s.key, p.Pointer())
		case segAppend:
			return "", fmt.Errorf("%w: the append position '-' has no dotted spelling", ErrPathSyntax)
		}
	}
	return b.String(), nil
}

// Pointer returns the JSON Pointer spelling, such as "/a/b/2/c". The root is the empty string.
func (p Path) Pointer() string {
	var b strings.Builder
	for _, s := range p.segs {
		b.WriteByte('/')
		switch s.kind {
		case segIdx:
			b.WriteString(strconv.Itoa(s.index))
		case segAppend:
			b.WriteByte('-')
		default:
			b.WriteString(escapePointerToken(s.key))
		}
	}
	return b.String()
}

// String is the dotted spelling when the path has one and the pointer spelling otherwise. It is meant for
// messages and logs.
func (p Path) String() string {
	if s, err := p.Dotted(); err == nil {
		return s
	}
	return p.Pointer()
}

// Equal reports whether both paths have the same segments.
func (p Path) Equal(o Path) bool {
	if len(p.segs) != len(o.segs) {
		return false
	}
	for i := range p.segs {
		if !segmentsEqual(p.segs[i], o.segs[i]) {
			return false
		}
	}
	return true
}

func syntaxErr(path, format string, args ...any) error {
	return &PathError{Kind: ErrPathSyntax, Path: path, Msg: fmt.Sprintf(format, args...)}
}

// Overlaps reports whether the two paths address the same place, or one addresses a place inside the other: they
// are equal, or one is an ancestor of the other. The root overlaps every path. It is symmetric.
//
// Property names and row indexes are compared exactly, so a[1] and a[2] do not overlap. The one leniency is the
// one dotted paths have: a row index in one path, where the other path has a property name instead, is skipped,
// so "a.x" overlaps "a[2].x" (a dotted name without a row index covers every row). Only a decided row index
// (a segment written as [n], or one found by ChangedPaths) is skipped; a pointer token such as the 2 in
// "/a/2/x" may be an object key, so it is compared as a name and "a.x" does not overlap "/a/2/x".
func (p Path) Overlaps(o Path) bool {
	i, j := 0, 0
	for i < len(p.segs) && j < len(o.segs) {
		a, b := p.segs[i], o.segs[j]
		switch {
		case segmentsEqual(a, b):
			i++
			j++
		case a.kind == segIdx && b.kind != segIdx:
			i++
		case b.kind == segIdx && a.kind != segIdx:
			j++
		default:
			return false
		}
	}
	return true
}

func segmentsEqual(a, b segment) bool {
	if a.kind == segName {
		a.kind = segKey
	}
	if b.kind == segName {
		b.kind = segKey
	}
	return a == b
}
