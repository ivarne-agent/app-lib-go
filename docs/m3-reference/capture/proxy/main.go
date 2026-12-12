// logproxy: a logging reverse proxy for capturing reference HTTP traffic.
//
// One process serves several listeners; each forwards to one target and writes one JSONL file. A global sequence
// number and nanosecond timestamps order the entries across listeners.
//
//	logproxy -dir out -l inbound=0.0.0.0:5106,http://127.0.0.1:5006,keep \
//	                  -l platform=127.0.0.1:5110,http://local.altinn.cloud:8000
//
// The third part of -l is the Host header to send: "keep" passes the incoming Host on, empty uses the target's host.
// Logged (not forwarded) values are redacted: cookie values and XSRF headers are replaced, JWTs keep their header and
// payload but lose their signature (and are decoded into the "jwts" field). Bodies over 64 KiB or binary bodies are
// stored as size, md5 and the first bytes only. Streaming responses (SSE) pass through unbuffered (FlushInterval -1).
package main

import (
	"bytes"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

const maxBody = 64 * 1024

var (
	seq    atomic.Int64
	jwtRe  = regexp.MustCompile(`eyJ[A-Za-z0-9_-]+\.eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+`)
	secret = map[string]bool{"x-xsrf-token": true}
)

type listeners []string

func (l *listeners) String() string     { return strings.Join(*l, " ") }
func (l *listeners) Set(v string) error { *l = append(*l, v); return nil }

type body struct {
	Size    int    `json:"size"`
	Text    string `json:"text,omitempty"`
	MD5     string `json:"md5,omitempty"`
	HeadHex string `json:"headHex,omitempty"`
	Omitted string `json:"omitted,omitempty"`
}

type jwtInfo struct {
	Where   string          `json:"where"`
	Header  json.RawMessage `json:"header"`
	Payload json.RawMessage `json:"payload"`
}

type entry struct {
	Seq        int64               `json:"seq"`
	Proxy      string              `json:"proxy"`
	Start      string              `json:"start"`
	End        string              `json:"end"`
	DurationMs float64             `json:"durationMs"`
	Method     string              `json:"method"`
	URL        string              `json:"url"`
	Host       string              `json:"host"`
	Target     string              `json:"target"`
	ReqHeaders map[string][]string `json:"reqHeaders"`
	ReqBody    body                `json:"reqBody"`
	Status     int                 `json:"status"`
	ResHeaders map[string][]string `json:"resHeaders"`
	ResBody    body                `json:"resBody"`
	Error      string              `json:"error,omitempty"`
	JWTs       []jwtInfo           `json:"jwts,omitempty"`
}

type logger struct {
	mu sync.Mutex
	f  *os.File
}

func (l *logger) write(e *entry) {
	b, _ := json.Marshal(e)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.f.Write(append(b, '\n'))
}

func decodeSeg(s string) json.RawMessage {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || !json.Valid(b) {
		return json.RawMessage(`null`)
	}
	return json.RawMessage(b)
}

// redactJWTs replaces JWT signatures with <sig> and records the decoded header and payload.
func (e *entry) redactJWTs(where, s string) string {
	return jwtRe.ReplaceAllStringFunc(s, func(t string) string {
		p := strings.Split(t, ".")
		e.JWTs = append(e.JWTs, jwtInfo{Where: where, Header: decodeSeg(p[0]), Payload: decodeSeg(p[1])})
		return p[0] + "." + p[1] + ".<sig>"
	})
}

func (e *entry) redactCookiePairs(where, v string) string {
	parts := strings.Split(v, ";")
	for i, p := range parts {
		k, val, ok := strings.Cut(p, "=")
		if !ok {
			continue
		}
		kt := strings.TrimSpace(strings.ToLower(k))
		if where == "set-cookie" && i > 0 {
			continue // attributes (path, expires, ...) stay
		}
		if jwtRe.MatchString(val) {
			parts[i] = k + "=" + e.redactJWTs(where+":"+strings.TrimSpace(k), val)
		} else if val != "" && kt != "path" {
			parts[i] = k + "=<redacted>"
		}
	}
	return strings.Join(parts, ";")
}

func (e *entry) headers(prefix string, h http.Header) map[string][]string {
	out := map[string][]string{}
	for k, vs := range h {
		lk := strings.ToLower(k)
		for _, v := range vs {
			switch {
			case lk == "cookie":
				v = e.redactCookiePairs(prefix+"cookie", v)
			case lk == "set-cookie":
				v = e.redactCookiePairs("set-cookie", v)
			case secret[lk]:
				v = "<redacted>"
			default:
				v = e.redactJWTs(prefix+lk, v)
			}
			out[lk] = append(out[lk], v)
		}
	}
	return out
}

func (e *entry) mkBody(where string, b []byte, total int, ctype string) body {
	out := body{Size: total}
	if total == 0 {
		return out
	}
	binary := !utf8.Valid(b) || strings.Contains(ctype, "pdf") || strings.Contains(ctype, "octet-stream") ||
		strings.HasPrefix(ctype, "image/") || strings.Contains(ctype, "font")
	if total > maxBody || binary {
		sum := md5.Sum(b)
		out.MD5 = hex.EncodeToString(sum[:])
		n := min(len(b), 64)
		out.HeadHex = hex.EncodeToString(b[:n])
		if binary {
			out.Omitted = "binary"
			if utf8.Valid(b[:n]) || strings.Contains(ctype, "pdf") {
				out.Text = strings.ToValidUTF8(string(b[:n]), "?")
			}
		} else {
			out.Omitted = "too large"
			out.Text = e.redactJWTs(where, string(b[:4096]))
		}
		if total > len(b) {
			out.MD5 = "" // only part of it was buffered
		}
		return out
	}
	out.Text = e.redactJWTs(where, string(b))
	return out
}

// capture tees a response body; it logs the entry once the body has been read to the end or closed.
type capture struct {
	rc    io.ReadCloser
	buf   bytes.Buffer
	n     int
	once  sync.Once
	done  func(b []byte, n int, err error)
	limit int
}

func (c *capture) Read(p []byte) (int, error) {
	n, err := c.rc.Read(p)
	if n > 0 {
		if c.buf.Len() < c.limit {
			c.buf.Write(p[:min(n, c.limit-c.buf.Len())])
		}
		c.n += n
	}
	if err != nil {
		c.finish(err)
	}
	return n, err
}

func (c *capture) Close() error {
	err := c.rc.Close()
	c.finish(nil)
	return err
}

func (c *capture) finish(err error) {
	c.once.Do(func() {
		if err == io.EOF {
			err = nil
		}
		c.done(c.buf.Bytes(), c.n, err)
	})
}

type ctxKey struct{}

type pending struct {
	e     *entry
	start time.Time
}

func main() {
	var ls listeners
	dir := flag.String("dir", ".", "directory for the JSONL files")
	flag.Var(&ls, "l", "name=listen,target[,host|keep] (repeatable)")
	flag.Parse()
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		log.Fatal(err)
	}
	var wg sync.WaitGroup
	for _, spec := range ls {
		name, rest, _ := strings.Cut(spec, "=")
		parts := strings.Split(rest, ",")
		listen, target := parts[0], parts[1]
		hostMode := ""
		if len(parts) > 2 {
			hostMode = parts[2]
		}
		tu, err := url.Parse(target)
		if err != nil {
			log.Fatal(err)
		}
		f, err := os.OpenFile(filepath.Join(*dir, name+".jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			log.Fatal(err)
		}
		lg := &logger{f: f}
		rp := &httputil.ReverseProxy{
			FlushInterval: -1,
			Rewrite: func(r *httputil.ProxyRequest) {
				r.SetURL(tu)
				// Rewrite drops the X-Forwarded-* headers; pass them on unchanged so the proxy is transparent
				for _, k := range []string{"X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto"} {
					if v, ok := r.In.Header[k]; ok {
						r.Out.Header[k] = v
					}
				}
				// Uncompressed responses keep the log readable; the logged request headers still show the original
				r.Out.Header.Del("Accept-Encoding")
				switch hostMode {
				case "keep":
					r.Out.Host = r.In.Host
				case "":
				default:
					r.Out.Host = hostMode
				}
			},
			ModifyResponse: func(res *http.Response) error {
				p := res.Request.Context().Value(ctxKey{}).(*pending)
				p.e.Status = res.StatusCode
				p.e.ResHeaders = p.e.headers("res:", res.Header)
				ctype := res.Header.Get("Content-Type")
				limit := maxBody + 1
				if strings.Contains(ctype, "event-stream") {
					limit = 1 << 20
				}
				res.Body = &capture{rc: res.Body, limit: limit, done: func(b []byte, n int, err error) {
					end := time.Now()
					p.e.End = end.Format(time.RFC3339Nano)
					p.e.DurationMs = float64(end.Sub(p.start).Microseconds()) / 1000
					p.e.ResBody = p.e.mkBody("res:body", b, n, ctype)
					if err != nil {
						p.e.Error = "response body: " + err.Error()
					}
					lg.write(p.e)
				}}
				return nil
			},
			ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
				p := r.Context().Value(ctxKey{}).(*pending)
				end := time.Now()
				p.e.End = end.Format(time.RFC3339Nano)
				p.e.DurationMs = float64(end.Sub(p.start).Microseconds()) / 1000
				p.e.Status = http.StatusBadGateway
				p.e.Error = err.Error()
				lg.write(p.e)
				w.WriteHeader(http.StatusBadGateway)
			},
		}
		h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			e := &entry{Seq: seq.Add(1), Proxy: name, Start: start.Format(time.RFC3339Nano), Method: r.Method,
				URL: r.URL.RequestURI(), Host: r.Host, Target: target}
			e.ReqHeaders = e.headers("req:", r.Header)
			var rb []byte
			if r.Body != nil {
				rb, _ = io.ReadAll(r.Body)
				r.Body.Close()
				r.Body = io.NopCloser(bytes.NewReader(rb))
			}
			e.ReqBody = e.mkBody("req:body", rb, len(rb), r.Header.Get("Content-Type"))
			p := &pending{e: e, start: start}
			rp.ServeHTTP(w, r.WithContext(contextWith(r, p)))
		})
		wg.Add(1)
		go func() {
			defer wg.Done()
			log.Printf("%s: %s -> %s (host %q)", name, listen, target, hostMode)
			log.Fatal(http.ListenAndServe(listen, h))
		}()
	}
	fmt.Fprintln(os.Stderr, "logproxy up")
	wg.Wait()
}
