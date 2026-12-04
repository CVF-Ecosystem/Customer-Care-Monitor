package ai

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	maxRetries     = 3
	initialBackoff = 5 * time.Second
)

var (
	errProviderConnection = errors.New("provider_connection_failed")
	errProviderTimeout    = errors.New("provider_timeout")
	errProviderResponse   = errors.New("provider_response_invalid")
)

type providerStatusError int

func (status providerStatusError) Error() string {
	return fmt.Sprintf("provider_status_%d", int(status))
}

// providerRequestError classifies wrapped transport failures without releasing
// SDK error messages, which can include URLs, response bodies, or credentials.
func providerRequestError(err error) error {
	if errors.Is(err, errInvalidDestination) {
		return errInvalidDestination
	}
	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}
	var networkErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &networkErr) && networkErr.Timeout()) {
		return errProviderTimeout
	}
	if networkErr != nil || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return errProviderConnection
	}
	return errProviderResponse
}

func retryableError(err error) bool {
	var status providerStatusError
	if errors.As(err, &status) {
		switch status {
		case http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, 529:
			return true
		}
	}
	return errors.Is(err, errProviderConnection) || errors.Is(err, errProviderTimeout)
}

// withRetry wraps an AI call with exponential backoff retry for transient errors.
func withRetry(ctx context.Context, provider string, fn func() (AIResponse, error)) (AIResponse, error) {
	var lastErr error
	backoff := initialBackoff

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			log.Printf("[%s] retry attempt %d/%d after error: %v (backoff: %v)", provider, attempt, maxRetries, lastErr, backoff)
			select {
			case <-ctx.Done():
				return AIResponse{}, fmt.Errorf("%s retry cancelled: %w", provider, ctx.Err())
			case <-time.After(backoff):
			}
			backoff *= 3 // exponential: 5s → 15s → 45s
		}

		resp, err := fn()
		if err == nil {
			return resp, nil
		}
		lastErr = err

		if !retryableError(err) {
			return AIResponse{}, err // non-retryable, fail immediately
		}
	}

	return AIResponse{}, fmt.Errorf("%s failed after %d retries: %w", provider, maxRetries, lastErr)
}

const inferenceTimeout = 2 * time.Minute

// NewBoundHTTPClient checks every outgoing URL against the resolved
// destination before sending a request and refuses redirects.
func NewBoundHTTPClient(effectiveBase string, timeout time.Duration) (*http.Client, error) {
	base, err := parseDestination(effectiveBase)
	if err != nil || base.String() != effectiveBase {
		return nil, errInvalidDestination
	}
	return &http.Client{
		Timeout:       timeout,
		Transport:     destinationTransport{base: base, next: http.DefaultTransport},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}, nil
}

type destinationTransport struct {
	base *url.URL
	next http.RoundTripper
}

func (t destinationTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	target := req.URL
	origin, err := canonicalOrigin(target)
	if err != nil || target.Scheme != t.base.Scheme || origin != t.base.Host ||
		target.Fragment != "" || !validRequestPath(target) ||
		(req.Host != "" && !strings.EqualFold(req.Host, target.Host)) ||
		!strings.HasPrefix(target.EscapedPath(), t.base.EscapedPath()+"/") {
		if req.Body != nil {
			_ = req.Body.Close()
		}
		return nil, errInvalidDestination
	}

	resp, err := t.next.RoundTrip(req)
	if err == nil && (resp.StatusCode < 200 || resp.StatusCode >= 300) {
		// The SDKs consume error bodies differently. In particular, Gemini
		// prefers the JSON error.code over HTTP status if a body supplies it.
		// Preserve actual status and retry headers while withholding the body
		// and preventing even malformed Location values from being parsed.
		_ = resp.Body.Close()
		resp.Body = http.NoBody
		resp.ContentLength = 0
		resp.Header.Del("Location")
	}
	return resp, err
}

func ordinaryResponseModel(provider, model, apiKey string) string {
	if apiKey == "" || !strings.Contains(model, apiKey) {
		return model
	}
	fallback := DefaultModel(provider)
	if strings.Contains(fallback, apiKey) {
		return ""
	}
	return fallback
}
