// Package pdf is the client for the PDF generator (pdf3, PlatformSettings__ApiPdf2Endpoint): it asks the
// generator to open a page of the app in a browser and print it. The .NET counterpart is
// Altinn.App.Core/Infrastructure/Clients/Pdf/PdfGeneratorClient.cs with the request model in Models/Pdf.
//
// The call itself carries no token. The page is opened with the cookies of the request; the app's own page needs
// the service owner token as the AltinnStudioRuntime cookie (RuntimeCookie). Nothing here logs a cookie.
package pdf

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"altinn.studio/app-lib-go/internal/httpx"
)

// RuntimeCookieName is the cookie the app reads the token from.
const RuntimeCookieName = "AltinnStudioRuntime"

// Cookie is a cookie the generator's browser sends with the page (PdfGeneratorCookieOptions).
type Cookie struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Domain   string `json:"domain"`
	SameSite string `json:"sameSite"`
}

// RuntimeCookie is the AltinnStudioRuntime cookie with token; NewRequest fills the domain.
func RuntimeCookie(token string) Cookie {
	return Cookie{Name: RuntimeCookieName, Value: token}
}

// Margin is the page margin, in CSS units.
type Margin struct {
	Top    string `json:"top"`
	Left   string `json:"left"`
	Bottom string `json:"bottom"`
	Right  string `json:"right"`
}

// Options are the print options (PdfGeneratorRequestOptions).
type Options struct {
	DisplayHeaderFooter bool   `json:"displayHeaderFooter"`
	HeaderTemplate      string `json:"headerTemplate"`
	FooterTemplate      string `json:"footerTemplate"`
	PrintBackground     bool   `json:"printBackground"`
	Format              string `json:"format"`
	Margin              Margin `json:"margin"`
}

// Request is the body of POST {endpoint} (PdfGeneratorRequest).
type Request struct {
	URL                  string  `json:"url"`
	Options              Options `json:"options"`
	SetJavaScriptEnabled bool    `json:"setJavaScriptEnabled"`
	// WaitFor is a CSS selector (string) or a time in milliseconds (number) to wait for before printing.
	WaitFor any      `json:"waitFor"`
	Cookies []Cookie `json:"cookies"`
}

// WaitForSelector is the element the frontend renders when the page is ready to print.
const WaitForSelector = "#readyForPrint"

// NewRequest fills the .NET defaults: A4, 0.75in margins, background printed, no header or footer, JavaScript on,
// wait for #readyForPrint. Cookies without a domain get the page's host and without SameSite "Lax", as .NET
// sets them.
func NewRequest(pageURL string, cookies []Cookie) Request {
	host := ""
	if u, err := url.Parse(pageURL); err == nil {
		host = u.Hostname()
	}
	cs := make([]Cookie, len(cookies))
	for i, c := range cookies {
		if c.Domain == "" {
			c.Domain = host
		}
		if c.SameSite == "" {
			c.SameSite = "Lax"
		}
		cs[i] = c
	}
	return Request{
		URL: pageURL,
		Options: Options{
			HeaderTemplate: "<div/>", FooterTemplate: "<div/>", PrintBackground: true, Format: "A4",
			Margin: Margin{Top: "0.75in", Left: "0.75in", Bottom: "0.75in", Right: "0.75in"},
		},
		SetJavaScriptEnabled: true,
		WaitFor:              WaitForSelector,
		Cookies:              cs,
	}
}

// Client calls the PDF generator. It is safe for concurrent use.
type Client struct {
	http *httpx.Client
	path string
}

// New returns a client for endpoint, the full URL of the generator (PlatformSettings__ApiPdf2Endpoint, such as
// "http://pdf.local.altinn.cloud:8000/pdf"). Rendering takes time: pass httpx.WithTimeout for more than the
// default 30 seconds.
func New(endpoint string, http ...httpx.Option) (*Client, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("pdf client: %w", err)
	}
	p := strings.TrimSuffix(u.Path, "/")
	i := strings.LastIndex(p, "/")
	if i < 0 || p[i+1:] == "" {
		return nil, fmt.Errorf("pdf client: endpoint %q has no path", endpoint)
	}
	base := *u
	base.Path, base.RawPath = p[:i+1], ""
	hc, err := httpx.New(base.String(), http...)
	if err != nil {
		return nil, fmt.Errorf("pdf client: %w", err)
	}
	return &Client{http: hc, path: p[i+1:]}, nil
}

// Generate posts r and returns the PDF. A non-2xx answer is an *httpx.Error; the call is not retried.
func (c *Client) Generate(ctx context.Context, r Request) ([]byte, error) {
	if r.Cookies == nil {
		r.Cookies = []Cookie{}
	}
	body, err := json.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("pdf generate: encode request: %w", err)
	}
	resp, err := c.http.Do(ctx, httpx.Request{
		Method: http.MethodPost, Path: c.path, Body: body,
		Header: http.Header{"Content-Type": {"application/json; charset=utf-8"}},
	})
	if err != nil {
		return nil, fmt.Errorf("pdf generate: %w", err)
	}
	if len(resp.Body) == 0 {
		return nil, errors.New("pdf generate: empty response")
	}
	return resp.Body, nil
}
