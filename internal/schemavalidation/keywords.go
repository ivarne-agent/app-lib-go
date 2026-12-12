package schemavalidation

import (
	"encoding/json"
	"fmt"
	"math/big"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/text/message"

	"altinn.studio/app-lib-go/formdata"
)

// This file has what the app frontend validates and jsonschema does not do the same way: the formats of
// ajv-formats 3.0.1 (full mode) and ajv-formats-draft2019 1.6.1, the frontend's own year and year-month, the
// ajv-formats keywords formatMinimum, formatMaximum, formatExclusiveMinimum and formatExclusiveMaximum, and
// Designer's totalDigits, which the frontend ignores and .NET enforces through a generated [RegularExpression].

// formatList is what Compile registers. Format "regex" is not here: jsonschema routes it to the regexp engine
// (see engine in schemavalidation.go).
var formatList = buildFormats()

// knownFormats are the names the frontend checks; any other name is ignored by both (Ajv with strict: false).
// "url" is in ajv-formats but not ported: its pattern needs lookaheads and the u flag.
var knownFormats = func() map[string]bool {
	m := map[string]bool{"regex": true}
	for _, f := range formatList {
		m[f.Name] = true
	}
	return m
}()

func buildFormats() []*jsonschema.Format {
	str := func(name string, ok func(string) bool) *jsonschema.Format {
		return &jsonschema.Format{Name: name, Validate: func(v any) error {
			s, isStr := v.(string)
			if !isStr || ok(s) {
				return nil
			}
			return fmt.Errorf("not a valid %s", name)
		}}
	}
	re := func(name string, r *regexp.Regexp) *jsonschema.Format { return str(name, r.MatchString) }
	num := func(name string, ok func(*big.Rat) bool) *jsonschema.Format {
		return &jsonschema.Format{Name: name, Validate: func(v any) error {
			n, isNum := v.(json.Number)
			if !isNum {
				return nil
			}
			r, parsed := new(big.Rat).SetString(n.String())
			if !parsed || ok(r) {
				return nil
			}
			return fmt.Errorf("not a valid %s", name)
		}}
	}
	always := func(string) bool { return true }
	return []*jsonschema.Format{
		// the frontend's own (SchemaValidation's createValidator)
		re("year", regexp.MustCompile(`^\d{4}$`)),
		re("year-month", regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)),
		// ajv-formats fullFormats
		str("date", validDate),
		str("time", func(s string) bool { return validTime(s, true) }),
		str("date-time", func(s string) bool { return validDateTime(s, true) }),
		str("iso-time", func(s string) bool { return validTime(s, false) }),
		str("iso-date-time", func(s string) bool { return validDateTime(s, false) }),
		str("uri", func(s string) bool { return strings.ContainsAny(s, "/:") && uriRE.MatchString(s) }),
		re("uri-reference", uriReferenceRE),
		re("uri-template", uriTemplateRE),
		re("email", emailRE),
		str("hostname", validHostname),
		re("ipv4", ipv4RE),
		re("ipv6", ipv6RE),
		re("uuid", uuidRE),
		re("json-pointer", regexp.MustCompile(`^(?:/(?:[^~/]|~0|~1)*)*$`)),
		re("json-pointer-uri-fragment", regexp.MustCompile(`(?i)^#(?:/(?:[a-z0-9_\-.!$&'()*+,;:=@]|%[0-9a-f]{2}|~0|~1)*)*$`)),
		re("relative-json-pointer", regexp.MustCompile(`^(?:0|[1-9][0-9]*)(?:#|(?:/(?:[^~/]|~0|~1)*)*)$`)),
		re("byte", regexp.MustCompile(`(?m)^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$`)),
		num("int32", func(r *big.Rat) bool {
			return r.IsInt() && r.Num().IsInt64() && r.Num().Int64() >= -1<<31 && r.Num().Int64() <= 1<<31-1
		}),
		num("int64", func(r *big.Rat) bool { return r.IsInt() }),
		num("float", func(*big.Rat) bool { return true }),
		num("double", func(*big.Rat) bool { return true }),
		str("password", always),
		str("binary", always),
		// ajv-formats-draft2019, added after ajv-formats, so its duration wins
		str("duration", validDuration),
		str("idn-email", validIDNEmail),
		str("idn-hostname", validIDNHostname),
		str("iri", validIRI),
		str("iri-reference", validIRIReference),
	}
}

var (
	dateRE = regexp.MustCompile(`^(\d\d\d\d)-(\d\d)-(\d\d)$`)
	timeRE = regexp.MustCompile(`(?i)^(\d\d):(\d\d):(\d\d(?:\.\d+)?)(z|([+-])(\d\d)(?::?(\d\d))?)?$`)
	// uriRE is ajv-formats' URI without the leading NOT_URI_FRAGMENT test, which uri() does with ContainsAny.
	uriRE          = regexp.MustCompile(`(?i)^(?:[a-z][a-z0-9+\-.]*:)(?:/?/(?:(?:[a-z0-9\-._~!$&'()*+,;=:]|%[0-9a-f]{2})*@)?(?:\[(?:(?:(?:(?:[0-9a-f]{1,4}:){6}|::(?:[0-9a-f]{1,4}:){5}|(?:[0-9a-f]{1,4})?::(?:[0-9a-f]{1,4}:){4}|(?:(?:[0-9a-f]{1,4}:){0,1}[0-9a-f]{1,4})?::(?:[0-9a-f]{1,4}:){3}|(?:(?:[0-9a-f]{1,4}:){0,2}[0-9a-f]{1,4})?::(?:[0-9a-f]{1,4}:){2}|(?:(?:[0-9a-f]{1,4}:){0,3}[0-9a-f]{1,4})?::[0-9a-f]{1,4}:|(?:(?:[0-9a-f]{1,4}:){0,4}[0-9a-f]{1,4})?::)(?:[0-9a-f]{1,4}:[0-9a-f]{1,4}|(?:(?:25[0-5]|2[0-4]\d|[01]?\d\d?)\.){3}(?:25[0-5]|2[0-4]\d|[01]?\d\d?))|(?:(?:[0-9a-f]{1,4}:){0,5}[0-9a-f]{1,4})?::[0-9a-f]{1,4}|(?:(?:[0-9a-f]{1,4}:){0,6}[0-9a-f]{1,4})?::)|[Vv][0-9a-f]+\.[a-z0-9\-._~!$&'()*+,;=:]+)\]|(?:(?:25[0-5]|2[0-4]\d|[01]?\d\d?)\.){3}(?:25[0-5]|2[0-4]\d|[01]?\d\d?)|(?:[a-z0-9\-._~!$&'()*+,;=]|%[0-9a-f]{2})*)(?::\d*)?(?:/(?:[a-z0-9\-._~!$&'()*+,;=:@]|%[0-9a-f]{2})*)*|/(?:(?:[a-z0-9\-._~!$&'()*+,;=:@]|%[0-9a-f]{2})+(?:/(?:[a-z0-9\-._~!$&'()*+,;=:@]|%[0-9a-f]{2})*)*)?|(?:[a-z0-9\-._~!$&'()*+,;=:@]|%[0-9a-f]{2})+(?:/(?:[a-z0-9\-._~!$&'()*+,;=:@]|%[0-9a-f]{2})*)*)(?:\?(?:[a-z0-9\-._~!$&'()*+,;=:@/?]|%[0-9a-f]{2})*)?(?:#(?:[a-z0-9\-._~!$&'()*+,;=:@/?]|%[0-9a-f]{2})*)?$`)
	uriReferenceRE = regexp.MustCompile(`(?i)^(?:[a-z][a-z0-9+\-.]*:)?(?:/?/(?:(?:[a-z0-9\-._~!$&'()*+,;=:]|%[0-9a-f]{2})*@)?(?:\[(?:(?:(?:(?:[0-9a-f]{1,4}:){6}|::(?:[0-9a-f]{1,4}:){5}|(?:[0-9a-f]{1,4})?::(?:[0-9a-f]{1,4}:){4}|(?:(?:[0-9a-f]{1,4}:){0,1}[0-9a-f]{1,4})?::(?:[0-9a-f]{1,4}:){3}|(?:(?:[0-9a-f]{1,4}:){0,2}[0-9a-f]{1,4})?::(?:[0-9a-f]{1,4}:){2}|(?:(?:[0-9a-f]{1,4}:){0,3}[0-9a-f]{1,4})?::[0-9a-f]{1,4}:|(?:(?:[0-9a-f]{1,4}:){0,4}[0-9a-f]{1,4})?::)(?:[0-9a-f]{1,4}:[0-9a-f]{1,4}|(?:(?:25[0-5]|2[0-4]\d|[01]?\d\d?)\.){3}(?:25[0-5]|2[0-4]\d|[01]?\d\d?))|(?:(?:[0-9a-f]{1,4}:){0,5}[0-9a-f]{1,4})?::[0-9a-f]{1,4}|(?:(?:[0-9a-f]{1,4}:){0,6}[0-9a-f]{1,4})?::)|[Vv][0-9a-f]+\.[a-z0-9\-._~!$&'()*+,;=:]+)\]|(?:(?:25[0-5]|2[0-4]\d|[01]?\d\d?)\.){3}(?:25[0-5]|2[0-4]\d|[01]?\d\d?)|(?:[a-z0-9\-._~!$&'"()*+,;=]|%[0-9a-f]{2})*)(?::\d*)?(?:/(?:[a-z0-9\-._~!$&'"()*+,;=:@]|%[0-9a-f]{2})*)*|/(?:(?:[a-z0-9\-._~!$&'"()*+,;=:@]|%[0-9a-f]{2})+(?:/(?:[a-z0-9\-._~!$&'"()*+,;=:@]|%[0-9a-f]{2})*)*)?|(?:[a-z0-9\-._~!$&'"()*+,;=:@]|%[0-9a-f]{2})+(?:/(?:[a-z0-9\-._~!$&'"()*+,;=:@]|%[0-9a-f]{2})*)*)?(?:\?(?:[a-z0-9\-._~!$&'"()*+,;=:@/?]|%[0-9a-f]{2})*)?(?:#(?:[a-z0-9\-._~!$&'"()*+,;=:@/?]|%[0-9a-f]{2})*)?$`)
	uriTemplateRE  = regexp.MustCompile(`(?i)^(?:(?:[^\x00-\x20"'<>%\\^` + "`" + `{|}]|%[0-9a-f]{2})|\{[+#./;?&=,!@|]?(?:[a-z0-9_]|%[0-9a-f]{2})+(?::[1-9][0-9]{0,3}|\*)?(?:,(?:[a-z0-9_]|%[0-9a-f]{2})+(?::[1-9][0-9]{0,3}|\*)?)*\})*$`)
	emailRE        = regexp.MustCompile(`(?i)^[a-z0-9!#$%&'*+/=?^_` + "`" + `{|}~-]+(?:\.[a-z0-9!#$%&'*+/=?^_` + "`" + `{|}~-]+)*@(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+[a-z0-9](?:[a-z0-9-]*[a-z0-9])?$`)
	// hostnameRE is ajv-formats' hostname without its length lookahead, which validHostname checks.
	hostnameRE = regexp.MustCompile(`(?i)^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[-0-9a-z]{0,61}[0-9a-z])?)*\.?$`)
	ipv4RE     = regexp.MustCompile(`^(?:(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)\.){3}(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)$`)
	ipv6RE     = regexp.MustCompile(`(?i)^((([0-9a-f]{1,4}:){7}([0-9a-f]{1,4}|:))|(([0-9a-f]{1,4}:){6}(:[0-9a-f]{1,4}|((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3})|:))|(([0-9a-f]{1,4}:){5}(((:[0-9a-f]{1,4}){1,2})|:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3})|:))|(([0-9a-f]{1,4}:){4}(((:[0-9a-f]{1,4}){1,3})|((:[0-9a-f]{1,4})?:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(([0-9a-f]{1,4}:){3}(((:[0-9a-f]{1,4}){1,4})|((:[0-9a-f]{1,4}){0,2}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(([0-9a-f]{1,4}:){2}(((:[0-9a-f]{1,4}){1,5})|((:[0-9a-f]{1,4}){0,3}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(([0-9a-f]{1,4}:){1}(((:[0-9a-f]{1,4}){1,6})|((:[0-9a-f]{1,4}){0,4}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:))|(:(((:[0-9a-f]{1,4}){1,7})|((:[0-9a-f]{1,4}){0,5}:((25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}))|:)))$`)
	uuidRE     = regexp.MustCompile(`(?i)^(?:urn:uuid:)?[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$`)
	// durationRE is ajv-formats-draft2019's duration without its two lookaheads, which validDuration checks.
	durationRE = regexp.MustCompile(`^P(\d+(?:\.\d+)?Y)?(\d+(?:\.\d+)?M)?(\d+(?:\.\d+)?W)?(\d+(?:\.\d+)?D)?(T(\d+(?:\.\d+)?H)?(\d+(?:\.\d+)?M)?(\d+(?:\.\d+)?S)?)?$`)
	// iriRE is the URI_PARSE of uri-js, which ajv-formats-draft2019 uses for iri and iri-reference.
	iriRE = regexp.MustCompile(`(?i)^(?:([^:/?#]+):)?(?://((?:([^/?#@]*)@)?(\[[^/?#\]]+\]|[^/?#:]*)(?::(\d*))?))?([^?#]*)(?:\?([^#]*))?(#(?:.|\n|\r)*)?`)
)

var daysInMonth = [...]int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

func validDate(s string) bool {
	m := dateRE.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	y, _ := strconv.Atoi(m[1])
	mo, _ := strconv.Atoi(m[2])
	d, _ := strconv.Atoi(m[3])
	leap := y%4 == 0 && (y%100 != 0 || y%400 == 0)
	if mo < 1 || mo > 12 || d < 1 {
		return false
	}
	if mo == 2 && leap {
		return d <= 29
	}
	return d <= daysInMonth[mo]
}

// clock is a parsed time of day as ajv-formats reads it.
type clock struct {
	hour, min int
	sec       float64
	hasZone   bool
	offset    int // minutes east of UTC
}

func parseClock(s string) (clock, bool) {
	m := timeRE.FindStringSubmatch(s)
	if m == nil {
		return clock{}, false
	}
	var c clock
	c.hour, _ = strconv.Atoi(m[1])
	c.min, _ = strconv.Atoi(m[2])
	c.sec, _ = strconv.ParseFloat(m[3], 64)
	c.hasZone = m[4] != ""
	tzH, _ := strconv.Atoi(m[6])
	tzM, _ := strconv.Atoi(m[7])
	if tzH > 23 || tzM > 59 {
		return clock{}, false
	}
	c.offset = tzH*60 + tzM
	if m[5] == "-" {
		c.offset = -c.offset
	}
	return c, true
}

// validTime is ajv-formats' getTime: a time zone is required when strict, a leap second only at 23:59 UTC.
func validTime(s string, strictZone bool) bool {
	c, ok := parseClock(s)
	if !ok || (strictZone && !c.hasZone) {
		return false
	}
	if c.hour <= 23 && c.min <= 59 && c.sec < 60 {
		return true
	}
	// leap second, computed as ajv-formats does
	sign := 1
	tzH, tzM := c.offset/60, c.offset%60
	if c.offset < 0 {
		sign, tzH, tzM = -1, -tzH, -tzM
	}
	utcMin := c.min - tzM*sign
	utcHr := c.hour - tzH*sign
	if utcMin < 0 {
		utcHr--
	}
	return (utcHr == 23 || utcHr == -1) && (utcMin == 59 || utcMin == -1) && c.sec < 61
}

// splitDateTime splits on the separators of ajv-formats' /t|\s/i and requires exactly two parts.
func splitDateTime(s string) (string, string, bool) {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == 't' || r == 'T' || jsSpace(r) })
	n := strings.Count(s, "t") + strings.Count(s, "T")
	for _, r := range s {
		if jsSpace(r) {
			n++
		}
	}
	if n != 1 || len(parts) != 2 {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func validDateTime(s string, strictZone bool) bool {
	d, t, ok := splitDateTime(s)
	return ok && validDate(d) && validTime(t, strictZone)
}

// jsSpace reports whether r is matched by \s in a JavaScript regular expression.
func jsSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

// utf16Len is the length of s as JavaScript counts it.
func utf16Len(s string) int { return len(utf16.Encode([]rune(s))) }

func validHostname(s string) bool {
	n := utf16Len(strings.TrimSuffix(s, "."))
	return n >= 1 && n <= 253 && hostnameRE.MatchString(s)
}

func validDuration(s string) bool {
	if s == "P" || !durationRE.MatchString(s) {
		return false
	}
	if i := strings.IndexByte(s, 'T'); i >= 0 && (i+1 >= len(s) || s[i+1] < '0' || s[i+1] > '9') {
		return false
	}
	return true
}

// validIDNHostname is punycode.toASCII followed by the hostname pattern, as ajv-formats-draft2019 does.
func validIDNHostname(s string) bool {
	h, ok := toASCII(s)
	return ok && utf16Len(strings.TrimSuffix(h, ".")) <= 253 && validHostname(h)
}

// validIDNEmail follows the Mailbox grammar of smtp-address-parser (RFC 5321 with RFC 6531 UTF-8) and its
// domain checks.
func validIDNEmail(s string) bool {
	if utf16Len(s) > 1000-len("MAIL FROM:<>\r\n") {
		return false
	}
	at := strings.LastIndexByte(s, '@')
	if at < 0 {
		return false
	}
	local, domain := s[:at], s[at+1:]
	if !validSMTPLocal(local) {
		return false
	}
	if strings.HasPrefix(domain, "[") {
		lit, ok := strings.CutSuffix(domain[1:], "]")
		if !ok {
			return false
		}
		if len(lit) > 5 && strings.EqualFold(lit[:5], "IPv6:") {
			a, err := netip.ParseAddr(lit[5:])
			return err == nil && a.Is6() && a.Zone() == "" && strings.Contains(lit[5:], ":")
		}
		return ipv4RE.MatchString(lit)
	}
	if utf16Len(domain) > 253 {
		return false
	}
	labels := strings.Split(domain, ".")
	if len(labels) < 2 || utf16Len(labels[len(labels)-1]) < 2 {
		return false
	}
	for _, l := range labels {
		if l == "" || utf16Len(l) > 63 || l[0] == '-' || l[len(l)-1] == '-' {
			return false
		}
		for _, r := range l {
			if !(r == '-' || r >= 0x80 || isAlnum(r)) {
				return false
			}
		}
	}
	return true
}

func isAlnum(r rune) bool {
	return r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
}

func validSMTPLocal(s string) bool {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		q := s[1 : len(s)-1]
		for i := 0; i < len(q); i++ {
			c := q[i]
			switch {
			case c == '\\':
				if i+1 >= len(q) || q[i+1] < 0x20 || q[i+1] > 0x7e {
					return false
				}
				i++
			case c == '"' || c < 0x20 || c == 0x7f:
				return false
			}
		}
		return true
	}
	for _, atom := range strings.Split(s, ".") {
		if atom == "" {
			return false
		}
		for _, r := range atom {
			if !(r >= 0x80 || isAlnum(r) || strings.ContainsRune("!#$%&'*+-/=?^_`{|}~", r)) {
				return false
			}
		}
	}
	return true
}

// validIRI is ajv-formats-draft2019's iri: uri-js finds an absolute reference (a scheme, no fragment) whose
// scheme is registered. Its mailto special case only adds addresses with no recipient and is left out.
func validIRI(s string) bool {
	m := iriRE.FindStringSubmatchIndex(s)
	if m == nil || m[2] < 0 || m[16] >= 0 {
		return false
	}
	return registeredScheme(s[m[2]:m[3]])
}

// validIRIReference is ajv-formats-draft2019's iri-reference: valid unless it has a scheme that is not
// registered.
func validIRIReference(s string) bool {
	m := iriRE.FindStringSubmatchIndex(s)
	if m == nil {
		return false
	}
	return m[2] < 0 || registeredScheme(s[m[2]:m[3]])
}

// registeredSchemes are the keys of allByName in the npm package schemes 1.4.0, which ajv-formats-draft2019
// uses. uri-js lowercases the scheme before the lookup.
var registeredSchemes = strings.Fields(`
aaa aaas about acap acct acr adiumxtra afp afs aim android-app appdata apt attachment aw barion beshare
bitcoin blob bolo callto cap chrome chrome-extension cid coap coaps com-eventbrite-attendee content crid cvs
data dav dict dis dlna-playcontainer dlna-playsingle dns dntp dtn dvb ed2k example facetime fax feed
feedready file filesystem finger fish ftp geo gg git gizmoproject go gopher gs gtalk h323 ham hcp http https
iax icap icon im imap info iotdisco ipn ipp ipps irc irc6 ircs iris iris.beep iris.lwz iris.xpc iris.xpcs
isostore itms jabber jar jms keyparc lastfm ldap ldaps magnet mailserver mailto maps market message mid mms
modbus+tcp modem mqtt ms-access ms-drive-to ms-enrollment ms-excel ms-getoffice ms-help ms-infopath
ms-media-stream-id ms-powerpoint ms-project ms-publisher ms-search-repair ms-secondary-screen-controller
ms-secondary-screen-setup ms-settings ms-settings-airplanemode ms-settings-bluetooth ms-settings-camera
ms-settings-cellular ms-settings-cloudstorage ms-settings-connectabledevices ms-settings-displays-topology
ms-settings-emailandaccounts ms-settings-language ms-settings-location ms-settings-lock
ms-settings-nfctransactions ms-settings-notifications ms-settings-power ms-settings-privacy
ms-settings-proximity ms-settings-screenrotation ms-settings-wifi ms-settings-workplace ms-spd ms-transit-to
ms-visio ms-walk-to ms-word msnim msrp msrps mtqp mumble mupdate mvn news nfs ni nih nntp notes oid
opaquelocktoken pack palm paparazzi pkcs11 platform pop pres prospero proxy psyc query redis rediss reload
res resource rmi rsync rtmfp rtmp rtsp rtsps rtspu s3 secondlife service session sftp sgn shttp sieve sip
sips skype smb sms smtp snews snmp soap.beep soap.beeps soldat spotify ssh steam stun stuns submit svn tag
teamspeak tel teliaeid telnet tftp things thismessage tip tn3270 tool turn turns tv udp unreal urn ut2004
v-event vemmi ventrilo videotex view-source vnc wais webcal webpack wpid ws wss wtai wyciwyg xcon xcon-userid
xfire xmlrpc.beep xmlrpc.beeps xmpp xri ymsgr z39.50 z39.50r z39.50s`)

func registeredScheme(s string) bool {
	_, ok := slices.BinarySearch(registeredSchemes, strings.ToLower(s))
	return ok
}

// toASCII is punycode.toASCII of punycode.js 2: labels with non-ASCII characters become xn--<punycode>.
func toASCII(s string) (string, bool) {
	prefix := ""
	if i := strings.IndexByte(s, '@'); i >= 0 {
		parts := strings.Split(s, "@")
		prefix, s = parts[0]+"@", parts[1]
	}
	s = strings.NewReplacer("。", ".", "．", ".", "｡", ".").Replace(s)
	labels := strings.Split(s, ".")
	for i, l := range labels {
		ascii := true
		for j := 0; j < len(l); j++ {
			if l[j] >= 0x80 {
				ascii = false
				break
			}
		}
		if !ascii {
			enc, ok := punyEncode(l)
			if !ok {
				return "", false
			}
			labels[i] = "xn--" + enc
		}
	}
	return prefix + strings.Join(labels, "."), true
}

// punyEncode is the Punycode encoding of RFC 3492.
func punyEncode(s string) (string, bool) {
	const (
		base, tmin, tmax, skew, damp = 36, 1, 26, 38, 700
		initialBias, initialN        = 72, 128
	)
	if !utf8.ValidString(s) {
		return "", false
	}
	input := []rune(s)
	var out []byte
	for _, r := range input {
		if r < 0x80 {
			out = append(out, byte(r))
		}
	}
	basic := len(out)
	handled := basic
	if basic > 0 {
		out = append(out, '-')
	}
	digit := func(d int) byte {
		if d < 26 {
			return byte('a' + d)
		}
		return byte('0' + d - 26)
	}
	adapt := func(delta, numPoints int, first bool) int {
		if first {
			delta /= damp
		} else {
			delta /= 2
		}
		delta += delta / numPoints
		k := 0
		for delta > ((base-tmin)*tmax)/2 {
			delta /= base - tmin
			k += base
		}
		return k + (base-tmin+1)*delta/(delta+skew)
	}
	n, delta, bias := initialN, 0, initialBias
	for handled < len(input) {
		m := int(^uint32(0) >> 1)
		for _, r := range input {
			if int(r) >= n && int(r) < m {
				m = int(r)
			}
		}
		delta += (m - n) * (handled + 1)
		n = m
		for _, r := range input {
			if int(r) < n {
				delta++
			}
			if int(r) == n {
				q := delta
				for k := base; ; k += base {
					t := k - bias
					if t < tmin {
						t = tmin
					} else if t > tmax {
						t = tmax
					}
					if q < t {
						break
					}
					out = append(out, digit(t+(q-t)%(base-t)))
					q = (q - t) / (base - t)
				}
				out = append(out, digit(q))
				bias = adapt(delta, handled+1, handled == basic)
				delta = 0
				handled++
			}
		}
		delta++
		n++
	}
	return string(out), true
}

// zAnchor reports whether a pattern has \Z, which ajv-formats' regex format rejects (Z_ANCHOR).
func zAnchor(s string) bool {
	for i := 0; i+2 < len(s); i++ {
		if s[i] != '\\' && s[i+1] == '\\' && s[i+2] == 'Z' {
			return true
		}
	}
	return false
}

// Keywords of the Altinn vocabulary.

const vocabURL = "urn:altinn:app-lib-go:schemavalidation:vocab"

// vocabulary compiles totalDigits and the format limit keywords. warn gets what cannot be enforced.
func vocabulary(warn func(string)) *jsonschema.Vocabulary {
	return &jsonschema.Vocabulary{
		URL: vocabURL,
		Compile: func(ctx *jsonschema.CompilerContext, obj map[string]any) (jsonschema.SchemaExt, error) {
			return compileExt(obj, warn), nil
		},
	}
}

type ext struct {
	totalDigits int // 0: none
	integer     bool
	format      string
	limits      []formatLimit
}

type formatLimit struct {
	keyword string
	limit   string
}

func compileExt(obj map[string]any, warn func(string)) jsonschema.SchemaExt {
	var e ext
	format, _ := obj["format"].(string)
	switch {
	case format == "url":
		warn(`format "url" is not checked here; the frontend checks it (ajv-formats)`)
	case format != "" && !knownFormats[format]:
		warn(fmt.Sprintf("format %q is not known and not checked (the frontend ignores it too)", format))
	}
	if v, ok := obj["totalDigits"]; ok {
		n, isNum := v.(json.Number)
		i, err := strconv.Atoi(string(n))
		if !isNum || err != nil || i < 1 {
			warn(fmt.Sprintf("totalDigits %v is not a positive integer and is not checked", v))
		} else {
			e.totalDigits = i
			e.integer = hasType(obj, "integer")
		}
	}
	for _, kw := range []string{"formatMinimum", "formatMaximum", "formatExclusiveMinimum", "formatExclusiveMaximum"} {
		v, ok := obj[kw]
		if !ok {
			continue
		}
		s, isStr := v.(string)
		switch {
		case !isStr:
			warn(fmt.Sprintf("%s %v is not a string and is not checked", kw, v))
		case compareFormat(format, s, s) == nil:
			warn(fmt.Sprintf("%s is not checked for format %q: only date, time, date-time, iso-time and iso-date-time can be compared (Ajv fails to compile such a schema)", kw, format))
		default:
			e.limits = append(e.limits, formatLimit{kw, s})
		}
	}
	if e.totalDigits == 0 && len(e.limits) == 0 {
		return nil
	}
	e.format = format
	return &e
}

func hasType(obj map[string]any, name string) bool {
	switch t := obj["type"].(type) {
	case string:
		return t == name
	case []any:
		return slices.Contains(t, any(name))
	}
	return false
}

func (e *ext) Validate(ctx *jsonschema.ValidatorContext, v any) {
	if e.totalDigits > 0 {
		if n, ok := v.(json.Number); ok {
			if d := countDigits(string(n), e.integer); d > e.totalDigits {
				ctx.AddError(&totalDigitsKind{Want: e.totalDigits, Got: d})
			}
		}
	}
	if s, ok := v.(string); ok {
		for _, l := range e.limits {
			c := compareFormat(e.format, s, l.limit)
			if c == nil {
				continue
			}
			var fail bool
			switch l.keyword {
			case "formatMinimum":
				fail = *c < 0
			case "formatMaximum":
				fail = *c > 0
			case "formatExclusiveMinimum":
				fail = *c <= 0
			case "formatExclusiveMaximum":
				fail = *c >= 0
			}
			if fail {
				ctx.AddError(&formatLimitKind{Keyword: l.keyword, Limit: l.limit})
			}
		}
	}
}

// countDigits counts the digits of a JSON number as .NET's generated regex sees the value: for an integer the
// digits before the point (a fraction of zeros is allowed), for a decimal all digits, leading zero and trailing
// zeros of the written scale included (12.50 has 4). An exponent is expanded first, as decimal.ToString does.
func countDigits(text string, integer bool) int {
	if d, ok := formdata.ParseDecimal(text); ok && strings.ContainsAny(text, "eE") {
		text = d.String()
	}
	text = strings.TrimPrefix(text, "-")
	if integer {
		text, _, _ = strings.Cut(text, ".")
	}
	n := 0
	for i := 0; i < len(text); i++ {
		if text[i] >= '0' && text[i] <= '9' {
			n++
		}
	}
	return n
}

// compareFormat compares two values of a format as ajv-formats' compare functions do. It returns nil when the
// format has no compare function or a value cannot be compared (no error then, as in Ajv).
func compareFormat(format, a, b string) *int {
	cmp := func(x, y string) *int { c := strings.Compare(x, y); return &c }
	switch format {
	case "date":
		if a == "" || b == "" {
			return nil
		}
		return cmp(a, b)
	case "time", "date-time":
		// new Date(...) in the browser; a value without a time zone is read as UTC here, local time there
		ta, oka := parseInstant(format, a)
		tb, okb := parseInstant(format, b)
		if !oka || !okb {
			return nil
		}
		c := ta.Compare(tb)
		return &c
	case "iso-time":
		ma, mb := timeRE.FindStringSubmatch(a), timeRE.FindStringSubmatch(b)
		if ma == nil || mb == nil {
			return nil
		}
		return cmp(ma[1]+ma[2]+ma[3], mb[1]+mb[2]+mb[3])
	case "iso-date-time":
		da, _, oka := splitDateTime(a)
		db, _, okb := splitDateTime(b)
		if !oka || !okb || da == "" || db == "" {
			return nil
		}
		if c := strings.Compare(da, db); c != 0 {
			return &c
		}
		_, ta, _ := splitDateTime(a)
		_, tb, _ := splitDateTime(b)
		return compareFormat("time", ta, tb)
	}
	return nil
}

// parseInstant reads a time ("2020-01-01T" is put in front, as ajv-formats does) or a date-time to an instant.
func parseInstant(format, s string) (time.Time, bool) {
	date := "2020-01-01"
	clockText := s
	if format == "date-time" {
		var ok bool
		date, clockText, ok = splitDateTime(s)
		if !ok || !validDate(date) {
			return time.Time{}, false
		}
	}
	c, ok := parseClock(clockText)
	if !ok {
		return time.Time{}, false
	}
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		return time.Time{}, false
	}
	whole := int(c.sec)
	ns := int((c.sec - float64(whole)) * 1e9)
	ns -= ns % int(time.Millisecond) // a JavaScript Date has millisecond precision
	t := d.Add(time.Duration(c.hour)*time.Hour + time.Duration(c.min)*time.Minute +
		time.Duration(whole)*time.Second + time.Duration(ns))
	return t.Add(-time.Duration(c.offset) * time.Minute), true
}

// Error kinds of the Altinn vocabulary.

type totalDigitsKind struct{ Want, Got int }

func (*totalDigitsKind) KeywordPath() []string { return []string{"totalDigits"} }

func (k *totalDigitsKind) LocalizedString(p *message.Printer) string {
	return p.Sprintf("totalDigits: got %d digits, want at most %d", k.Got, k.Want)
}

type formatLimitKind struct{ Keyword, Limit string }

func (k *formatLimitKind) KeywordPath() []string { return []string{k.Keyword} }

func (k *formatLimitKind) LocalizedString(p *message.Printer) string {
	return p.Sprintf("%s: %s", k.Keyword, k.Limit)
}
