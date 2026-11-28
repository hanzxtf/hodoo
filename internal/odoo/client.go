package odoo

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

const (
	retryDelay = 500 * time.Millisecond
	userAgent  = "hodoo/0.1.0-go"
)

// readonlyMethods are safe to retry once on transient 502/503/504 or transport errors.
// Writes are never retried because JSON-2 has no idempotency key.
var readonlyMethods = []string{
	"context_get",
	"fields_get",
	"formatted_read_group",
	"name_search",
	"read",
	"read_group",
	"search",
	"search_count",
	"search_read",
	"web_search_read",
}

// Config holds connection settings for an Odoo 19 JSON-2 client.
type Config struct {
	BaseURL      string
	APIKey       string
	DB           string
	Timeout      time.Duration
	InsecureCert bool
	RetryReads   bool
}

// Client talks to Odoo 19 over /json/2/<model>/<method>.
type Client struct {
	http *http.Client
	cfg  Config
	base *url.URL
}

// NewClient validates cfg and returns a ready Client.
func NewClient(cfg Config) (*Client, error) {
	if cfg.BaseURL == "" {
		return nil, &Error{Kind: KindConfig, Message: "no URL: pass --url or set ODOO_URL"}
	}
	u, err := url.Parse(cfg.BaseURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, &Error{Kind: KindConfig, Message: "invalid base URL: " + cfg.BaseURL, Err: err}
	}
	if !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
	}
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	tr := &http.Transport{}
	if cfg.InsecureCert {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // explicit --insecure flag
	}
	return &Client{
		http: &http.Client{Timeout: timeout, Transport: tr},
		cfg:  cfg,
		base: u,
	}, nil
}

// BaseURL returns the configured Odoo server base URL.
func (c *Client) BaseURL() string {
	return c.cfg.BaseURL
}

// Call invokes POST /json/2/<model>/<method> and decodes the JSON response into out (if non-nil).
func (c *Client) Call(ctx context.Context, model, method string, body any, out any) error {
	if c.cfg.APIKey == "" {
		return &Error{
			Kind:    KindConfig,
			Message: "no API key: pass --api-key or set ODOO_API_KEY. Create one in Odoo under Preferences > Account Security > New API Key",
		}
	}
	attempts := 1
	if c.cfg.RetryReads && slices.Contains(readonlyMethods, method) {
		attempts = 2
	}
	var lastErr error
	for i := 0; i < attempts; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(retryDelay):
			}
		}
		err := c.attempt(ctx, model, method, body, out)
		if err == nil {
			return nil
		}
		lastErr = err
		if oe, ok := AsError(err); !ok || !oe.IsRetryable() {
			return err
		}
	}
	return lastErr
}

// Get performs a GET request to a non-JSON-2 endpoint (e.g. /web/version).
func (c *Client) Get(ctx context.Context, path string, out any) error {
	u := c.base.ResolveReference(&url.URL{Path: strings.TrimPrefix(path, "/")})
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return &Error{Kind: KindConfig, Message: err.Error(), Err: err}
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return &Error{Kind: KindTransport, Message: err.Error(), Err: err}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return &Error{Kind: KindTransport, Message: err.Error(), Err: err}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &Error{Kind: KindUnexpectedResponse, Status: resp.StatusCode, Body: truncate(string(raw))}
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			return &Error{Kind: KindDecode, Message: err.Error(), Body: truncate(string(raw)), Err: err}
		}
	}
	return nil
}

func (c *Client) attempt(ctx context.Context, model, method string, body any, out any) error {
	if body == nil {
		body = map[string]any{}
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return &Error{Kind: KindConfig, Message: err.Error(), Err: err}
	}
	u := c.base.ResolveReference(&url.URL{Path: "json/2/" + model + "/" + method})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(payload))
	if err != nil {
		return &Error{Kind: KindConfig, Message: err.Error(), Err: err}
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	if c.cfg.DB != "" {
		req.Header.Set("X-Odoo-Database", c.cfg.DB)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return &Error{Kind: KindTransport, Message: err.Error(), Err: err}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return &Error{Kind: KindTransport, Message: err.Error(), Err: err}
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if out != nil {
			if err := json.Unmarshal(raw, out); err != nil {
				return &Error{Kind: KindDecode, Message: err.Error(), Body: truncate(string(raw)), Err: err}
			}
		}
		return nil
	}

	var oe struct {
		Name      string `json:"name"`
		Message   string `json:"message"`
		Arguments []any  `json:"arguments"`
		Debug     string `json:"debug"`
	}
	if err := json.Unmarshal(raw, &oe); err == nil && (oe.Name != "" || oe.Message != "") {
		return &Error{
			Kind:      KindOdoo,
			Status:    resp.StatusCode,
			Name:      oe.Name,
			Message:   oe.Message,
			Arguments: oe.Arguments,
			Debug:     truncate(oe.Debug),
		}
	}
	msg := strings.TrimSpace(string(raw))
	if msg == "" {
		msg = "an empty body: does this server serve /json/2, and does the model exist?"
	}
	return &Error{Kind: KindUnexpectedResponse, Status: resp.StatusCode, Body: truncate(msg)}
}
