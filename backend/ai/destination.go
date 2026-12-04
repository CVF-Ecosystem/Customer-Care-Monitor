package ai

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	claudeDefaultBaseURL = "https://api.anthropic.com"
	geminiDefaultBaseURL = "https://generativelanguage.googleapis.com"
)

var (
	errInvalidDestination = errors.New("ai_destination_invalid")
	errInvalidModel       = errors.New("ai_model_invalid")
	geminiModelID         = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
)

// DefaultModel returns the ordinary inference model for a supported provider.
func DefaultModel(provider string) string {
	switch provider {
	case "claude":
		return "claude-sonnet-5"
	case "gemini":
		return "gemini-3.8-flash"
	case "openai":
		return "gpt-5"
	case "xai":
		return "grok-4"
	default:
		return ""
	}
}

// ValidateModel accepts model identifiers stored in an ordinary configuration.
// Gemini interpolates the identifier into a path, so only its native resource
// forms can select that endpoint.
func ValidateModel(provider, model string) error {
	if DefaultModel(provider) == "" || model == "" || strings.TrimSpace(model) != model || invalidText(model) {
		return errInvalidModel
	}
	if provider == "gemini" {
		id := strings.TrimPrefix(model, "models/")
		if id == model {
			id = strings.TrimPrefix(model, "tunedModels/")
		}
		if !geminiModelID.MatchString(id) || strings.Contains(id, "..") {
			return errInvalidModel
		}
	}
	return nil
}

// NormalizeDestination resolves the provider default and canonicalizes a
// configured base before it is used as credential destination identity.
func NormalizeDestination(provider, configuredBase string) (string, error) {
	var defaultBase string
	switch provider {
	case "claude":
		defaultBase = claudeDefaultBaseURL
	case "gemini":
		defaultBase = geminiDefaultBaseURL
	case "openai":
		defaultBase = openAIDefaultBaseURL
	case "xai":
		defaultBase = xaiDefaultBaseURL
	default:
		return "", errInvalidDestination
	}
	if configuredBase == "" {
		return defaultBase, nil
	}
	base, err := parseDestination(configuredBase)
	if err != nil {
		return "", err
	}
	return base.String(), nil
}

func parseDestination(raw string) (*url.URL, error) {
	if invalidText(raw) || strings.ContainsAny(raw, "\\?#") {
		return nil, errInvalidDestination
	}
	u, err := url.Parse(raw)
	if err != nil || !validRequestPath(u) {
		return nil, errInvalidDestination
	}
	origin, err := canonicalOrigin(u)
	if err != nil {
		return nil, err
	}
	u.Host = origin
	u.Path = strings.TrimSuffix(u.Path, "/")
	u.RawPath = strings.TrimSuffix(u.RawPath, "/")
	return u, nil
}

func canonicalOrigin(u *url.URL) (string, error) {
	if (u.Scheme != "http" && u.Scheme != "https") || u.Opaque != "" || u.User != nil {
		return "", errInvalidDestination
	}
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if host == "" || strings.HasSuffix(u.Host, ":") {
		return "", errInvalidDestination
	}
	bracketed := strings.HasPrefix(u.Host, "[")
	if bracketed || strings.Contains(host, ":") {
		if !bracketed || !strings.Contains(host, ":") || net.ParseIP(host) == nil {
			return "", errInvalidDestination
		}
	}
	if port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return "", errInvalidDestination
		}
		if (u.Scheme == "http" && n == 80) || (u.Scheme == "https" && n == 443) {
			port = ""
		} else {
			port = strconv.FormatUint(n, 10)
		}
	}
	if port != "" {
		return net.JoinHostPort(host, port), nil
	}
	if bracketed {
		return "[" + host + "]", nil
	}
	return host, nil
}

func validRequestPath(u *url.URL) bool {
	path := u.Path
	escaped := strings.ToLower(u.EscapedPath())
	if invalidText(path) || strings.ContainsAny(path, "\\?#") || strings.Contains(path, "//") ||
		strings.Contains(escaped, "%2f") || strings.Contains(escaped, "%25") {
		return false
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

func invalidText(s string) bool {
	return !utf8.ValidString(s) || strings.IndexFunc(s, unicode.IsControl) >= 0
}

// NewBoundProvider constructs an ordinary provider from an already resolved
// configuration with a nonempty credential.
func NewBoundProvider(provider, effectiveBase, model, apiKey string, maxTokens int) (AIProvider, error) {
	base, err := NormalizeDestination(provider, effectiveBase)
	if err != nil || effectiveBase != base {
		return nil, errInvalidDestination
	}
	if err := ValidateModel(provider, model); err != nil {
		return nil, err
	}
	if err := validateAPIKey(apiKey); err != nil {
		return nil, err
	}
	switch provider {
	case "claude":
		return NewClaudeProvider(apiKey, model, maxTokens, base), nil
	case "gemini":
		return NewGeminiProvider(apiKey, model, base), nil
	case "openai":
		return NewOpenAIProvider(apiKey, model, maxTokens, base), nil
	case "xai":
		return NewXAIProvider(apiKey, model, maxTokens, base), nil
	default:
		return nil, errInvalidDestination
	}
}

func validateAPIKey(apiKey string) error {
	if apiKey == "" || invalidText(apiKey) {
		return errors.New("ai_key_invalid")
	}
	return nil
}

func ordinaryClient(provider, configuredBase, model, apiKey string) (string, *http.Client, error) {
	if err := validateAPIKey(apiKey); err != nil {
		return "", nil, err
	}
	if err := ValidateModel(provider, model); err != nil {
		return "", nil, err
	}
	base, err := NormalizeDestination(provider, configuredBase)
	if err != nil {
		return "", nil, err
	}
	client, err := NewBoundHTTPClient(base, inferenceTimeout)
	return base, client, err
}
