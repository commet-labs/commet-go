package commet

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type RequestOptions struct {
	ApiVersion     string
	IdempotencyKey string
	Timeout        time.Duration
}

type Option func(*clientConfig)

type clientConfig struct {
	baseURL          string
	apiVersion       string
	timeout          time.Duration
	retries          int
	telemetry        bool
	debug            bool
	customHTTPClient *http.Client
}

func WithTimeout(timeout time.Duration) Option {
	return func(c *clientConfig) {
		c.timeout = timeout
	}
}

func WithRetries(retries int) Option {
	return func(c *clientConfig) {
		c.retries = retries
	}
}

func WithTelemetry(enabled bool) Option {
	return func(c *clientConfig) {
		c.telemetry = enabled
	}
}

// WithBaseURL points the client at another Commet host, such as a local
// Platform at http://localhost:3000. Without it the client reads
// COMMET_BASE_URL and otherwise calls https://commet.co.
func WithBaseURL(baseURL string) Option {
	return func(c *clientConfig) {
		c.baseURL = baseURL
	}
}

func WithApiVersion(version string) Option {
	return func(c *clientConfig) {
		c.apiVersion = version
	}
}

func WithDebug(enabled bool) Option {
	return func(c *clientConfig) {
		c.debug = enabled
	}
}

// WithHTTPClient sets a custom *http.Client (e.g. for custom transports, proxies,
// or intercepting requests in tests). If unset, a default client is used.
func WithHTTPClient(client *http.Client) Option {
	return func(c *clientConfig) {
		c.customHTTPClient = client
	}
}

type Client struct {
	generatedResources

	Webhooks *WebhooksResource

	http *httpClient
}

func New(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("commet: API key is required")
	}

	if !strings.HasPrefix(apiKey, "ck_") && !strings.HasPrefix(apiKey, "rk_") {
		return nil, errors.New("commet: invalid API key format, expected prefix ck_ or rk_")
	}

	cfg := &clientConfig{
		timeout:   30 * time.Second,
		retries:   3,
		telemetry: true,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	origin, err := resolveBaseURL(cfg.baseURL)
	if err != nil {
		return nil, err
	}

	h := newHTTPClient(origin, apiKey, cfg.apiVersion, cfg.timeout, cfg.retries, cfg.telemetry, cfg.debug, cfg.customHTTPClient)

	c := &Client{
		http: h,
	}

	c.wireResources(h)

	c.Webhooks = &WebhooksResource{
		GeneratedWebhooksResource: &GeneratedWebhooksResource{http: h},
	}

	return c, nil
}

func (c *Client) Close() {
	c.http.close()
}

func resolveBaseURL(configured string) (string, error) {
	value := strings.TrimSpace(configured)
	if value == "" {
		value = strings.TrimSpace(os.Getenv("COMMET_BASE_URL"))
	}
	if value == "" {
		return productionBaseURL, nil
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("commet: base URL must be an absolute URL such as http://localhost:3000, got %q", value)
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}
