package benchmark

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/x86txt/goWebBench/internal/types"
)

var (
	errEmptyURL   = errors.New("request URL is required")
	errInvalidURL = errors.New("request URL is invalid")
)

func buildRequest(ctx context.Context, cfg types.RequestConfig) (*http.Request, error) {
	// Validate URL and normalize method/body/headers into an http.Request.
	if strings.TrimSpace(cfg.URL) == "" {
		return nil, errEmptyURL
	}

	parsed, err := url.Parse(cfg.URL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("%w: %q", errInvalidURL, cfg.URL)
	}

	method := strings.TrimSpace(cfg.Method)
	if method == "" {
		method = http.MethodGet
	} else {
		method = strings.ToUpper(method)
	}

	var body *bytes.Reader
	if cfg.Body != "" {
		body = bytes.NewReader([]byte(cfg.Body))
	} else {
		body = bytes.NewReader(nil)
	}

	req, err := http.NewRequestWithContext(ctx, method, parsed.String(), body)
	if err != nil {
		return nil, err
	}

	for k, v := range cfg.Headers {
		req.Header.Set(k, v)
	}

	return req, nil
}

func buildHTTPClient(cfg types.RequestConfig, transport http.RoundTripper) *http.Client {
	client := &http.Client{
		Transport: transport,
	}

	// Redirect policy.
	if !cfg.FollowRedirects {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
		return client
	}

	maxRedirects := cfg.MaxRedirects
	if maxRedirects <= 0 {
		maxRedirects = 10
	}
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= maxRedirects {
			return fmt.Errorf("stopped after %d redirects", maxRedirects)
		}
		return nil
	}

	return client
}
