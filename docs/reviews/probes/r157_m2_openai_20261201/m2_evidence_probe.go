package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type m2Release struct {
	Authority string    `json:"authority"`
	Model string        `json:"model"`
	Conversation string `json:"conversation_id"`
	OutputTokens int    `json:"output_tokens"`
	NegativeSHA256 string `json:"negative_sha256"`
	Deadline time.Time  `json:"deadline_utc"`
}

type m2Observer struct {
	next http.RoundTripper
	dir string
}

func init() {
	dir := os.Getenv("CCM_M2_EVIDENCE_DIR")
	if !filepath.IsAbs(dir) {
		panic("M2 evidence directory must be absolute")
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		panic("M2 evidence directory unavailable")
	}
	base := http.DefaultTransport.(*http.Transport).Clone()
	base.Proxy = nil
	base.DisableKeepAlives = true
	http.DefaultTransport = &m2Observer{next: base, dir: dir}
}

func (o *m2Observer) write(name string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil { return err }
	f, err := os.OpenFile(filepath.Join(o.dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil { return err }
	defer f.Close()
	if _, err := f.Write(append(data, '\n')); err != nil { return err }
	return f.Sync()
}

func (o *m2Observer) block(reason string) (*http.Response, error) {
	_ = o.write("wire-blocked.json", map[string]string{"reason": reason, "utc": time.Now().UTC().Format(time.RFC3339Nano)})
	return nil, errors.New("m2_fixture_egress_blocked")
}

func (o *m2Observer) RoundTrip(req *http.Request) (*http.Response, error) {
	if os.Getenv("CCM_M2_EGRESS") != "single-complaint" {
		return o.block("closed_phase_attempt")
	}
	for _, name := range []string{"wire-blocked.json", "wire-claim.json", "wire-response.json"} {
		if _, err := os.Stat(filepath.Join(o.dir, name)); !os.IsNotExist(err) {
			if name == "wire-blocked.json" { return nil, errors.New("m2_fixture_prior_block") }
			return o.block("occupied_provider_slot")
		}
	}
	if req.Method != http.MethodPost || req.URL.Scheme != "https" || req.URL.Host != "api.openai.com" || req.URL.Path != "/v1/chat/completions" ||
		req.URL.RawPath != "" || req.URL.RawQuery != "" || req.URL.Fragment != "" || req.URL.User != nil || req.Body == nil {
		return o.block("unexpected_destination")
	}
	releaseRaw, err := os.ReadFile(filepath.Join(o.dir, "live-release.json"))
	var release m2Release
	if err != nil || len(releaseRaw) > 4096 || json.Unmarshal(releaseRaw, &release) != nil || release.Authority == "" ||
		release.Model != os.Getenv("INTERVENTION_MODEL") || release.Conversation == "" || release.OutputTokens < 1 ||
		release.OutputTokens > 768 || !time.Now().Before(release.Deadline) {
		return o.block("missing_or_invalid_release")
	}
	negativeRaw, err := os.ReadFile(filepath.Join(o.dir, "negative.json"))
	digest := sha256.Sum256(negativeRaw)
	if err != nil || hex.EncodeToString(digest[:]) != release.NegativeSHA256 {
		return o.block("negative_digest_mismatch")
	}
	raw, err := io.ReadAll(io.LimitReader(req.Body, 6001))
	closeErr := req.Body.Close()
	if err != nil || closeErr != nil || len(raw) > 6000 {
		return o.block("request_limit")
	}
	var payload struct {
		Model string `json:"model"`
		Tokens int `json:"max_completion_tokens"`
		Messages []struct {
			Role string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	key := strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer ")
	if len(key) < 16 || bytes.Contains(raw, []byte(key)) ||
		json.Unmarshal(raw, &payload) != nil || payload.Model != release.Model || payload.Tokens != release.OutputTokens ||
		len(payload.Messages) != 2 || payload.Messages[0].Role != "system" || payload.Messages[1].Role != "user" ||
		!strings.Contains(payload.Messages[0].Content, "conversation_id "+release.Conversation+", snapshot_digest ") ||
		!strings.Contains(payload.Messages[1].Content, "Tôi khiếu nại vì đơn hàng bị chậm và đang chờ phản hồi.") {
		return o.block("request_identity_failed")
	}
	if err := o.write("wire-claim.json", map[string]any{
		"state": "MAY_HAVE_STARTED_CONSUMED", "provider": "openai", "method": req.Method,
		"endpoint": req.URL.String(), "utc": time.Now().UTC().Format(time.RFC3339Nano), "request_body": string(raw),
	}); err != nil {
		return o.block("claim_failed")
	}
	req.Body = io.NopCloser(bytes.NewReader(raw))
	resp, err := o.next.RoundTrip(req)
	if err != nil {
		_ = o.write("wire-response.json", map[string]string{"state": "TRANSPORT_UNKNOWN"})
		return nil, errors.New("m2_fixture_transport_unknown")
	}
	defer resp.Body.Close()
	result := map[string]any{"state": "HTTP_RESPONSE", "status": resp.StatusCode}
	requestID := resp.Header.Get("x-request-id")
	if requestID != "" && !strings.Contains(requestID, key) { result["request_id"] = requestID }
	body, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	if err != nil || len(body) > 1<<20 {
		result["state"] = "RESPONSE_UNREADABLE"
		_ = o.write("wire-response.json", result)
		return nil, errors.New("m2_fixture_response_unreadable")
	}
	responseDigest := sha256.Sum256(body)
	result["sha256"] = hex.EncodeToString(responseDigest[:])
	if resp.StatusCode == 200 && json.Valid(body) && !bytes.Contains(body, []byte(key)) {
		result["response_body"] = string(body)
	}
	if err := o.write("wire-response.json", result); err != nil {
		return nil, errors.New("m2_fixture_response_evidence_failed")
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return resp, nil
}
