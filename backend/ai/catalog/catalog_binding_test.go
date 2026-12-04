package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type catalogWireCase struct {
	provider, path, query, authHeader, authValue, response string
	redirect                                               bool
}

func TestFetchBoundCatalog(t *testing.T) {
	const key = "synthetic-r164-catalog-wire"
	var alternateHits, boundHits atomic.Int32
	starts := 0
	alternate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		alternateHits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	starts++
	defer alternate.Close()
	var expected atomic.Pointer[catalogWireCase]
	bound := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		boundHits.Add(1)
		tc := expected.Load()
		if tc == nil || r.Method != http.MethodGet || r.URL.EscapedPath() != tc.path ||
			r.URL.RawQuery != tc.query || r.Header.Get(tc.authHeader) != tc.authValue {
			t.Error("unexpected bound catalog wire request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		for _, header := range []string{"x-api-key", "x-goog-api-key", "Authorization"} {
			if header != tc.authHeader && r.Header.Get(header) != "" {
				t.Error("unexpected credential header on catalog request")
			}
		}
		if tc.provider == "claude" && r.Header.Get("anthropic-version") != "2023-06-01" {
			t.Error("catalog request lacks Claude API version")
		}
		if tc.redirect {
			w.Header().Set("Location", alternate.URL+"/models")
			w.WriteHeader(http.StatusTemporaryRedirect)
		}
		fmt.Fprint(w, tc.response)
	}))
	starts++
	defer bound.Close()
	for _, tc := range []catalogWireCase{
		{"claude", "/api/v1/models", "limit=100", "x-api-key", key, `{"data":[{"id":"fixture-model"}]}`, false},
		{"gemini", "/api/v1beta/models", "pageSize=200", "x-goog-api-key", key,
			`{"models":[{"name":"models/fixture-model","supportedGenerationMethods":["generateContent"]}]}`, false},
		{"openai", "/api/models", "", "Authorization", "Bearer " + key, `{"data":[{"id":"fixture-model"}]}`, false},
		{"xai", "/api/models", "", "Authorization", "Bearer " + key, `{"data":[{"id":"fixture-model"}]}`, false},
	} {
		for _, redirect := range []bool{false, true} {
			tc.redirect = redirect
			expected.Store(&tc)
			before := boundHits.Load()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			models, err := Fetch(ctx, tc.provider, key, bound.URL+"/api")
			cancel()
			if redirect {
				if len(models) != 0 || err == nil || err.Error() != "provider_status_307" {
					t.Fatalf("%s catalog did not classify actual redirect status", tc.provider)
				}
			} else if err != nil || len(models) != 1 || models[0].ID != "fixture-model" {
				t.Fatalf("%s catalog failed to return the expected model", tc.provider)
			}
			if boundHits.Load() != before+1 || alternateHits.Load() != 0 {
				t.Fatalf("%s catalog sent outside the single expected request", tc.provider)
			}
		}
	}
	before := boundHits.Load()
	if _, err := Fetch(context.Background(), "claude", key, bound.URL+"/api/%2e%2e"); err == nil {
		t.Fatal("catalog accepted an unsafe destination")
	}
	if boundHits.Load() != before || alternateHits.Load() != 0 {
		t.Fatal("catalog sent an HTTP request for an unsafe destination")
	}
	fmt.Printf("R164-LISTENERS bound_catalog %d %d\n", starts, starts)
	fmt.Println("R164-WITNESS catalog_wire_destinations")
}

func TestFetchBoundCatalogPrivacy(t *testing.T) {
	const marker = "synthetic-r164-reflected-catalog"
	type reply struct {
		status int
		body   string
	}
	var expected atomic.Pointer[reply]
	sink := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		tc := expected.Load()
		w.Header().Set("X-Synthetic-Reflection", marker)
		w.WriteHeader(tc.status)
		fmt.Fprint(w, tc.body)
	}))
	starts := 1
	defer sink.Close()
	for _, tc := range []struct {
		provider string
		reply    reply
	}{
		{"claude", reply{200, `{"data":[
			{"id":"fixture-model","display_name":"label ` + marker + `","unexpected":"` + marker + `"},
			{"id":"reflected-` + marker + `","display_name":"other"},
			{"id":"fixture-url-model","display_name":"https://untrusted.example.test/path"}
		]}`}},
		{"gemini", reply{200, `{"models":[
			{"name":"models/fixture-model","displayName":"` + marker + `","supportedGenerationMethods":["generateContent"]},
			{"name":"models/reflected-` + marker + `","supportedGenerationMethods":["generateContent"]}
		]}`}},
		{"openai", reply{200, `{"data":[
			{"id":"fixture-model","display_name":"` + marker + `"},
			{"id":"reflected-` + marker + `"}
		]}`}},
		{"xai", reply{200, `{"data":[{"id":"fixture-model"},{"id":"reflected-` + marker + `"}]}`}},
		{"claude", reply{401, `{"error":"` + marker + `"}`}},
		{"gemini", reply{200, `["` + marker + `"]`}},
	} {
		expected.Store(&tc.reply)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		models, err := Fetch(ctx, tc.provider, marker, sink.URL)
		cancel()
		if tc.reply.status == 200 && strings.HasPrefix(tc.reply.body, "{") {
			want := []Model{{ID: "fixture-model", Title: "fixture-model"}}
			if tc.provider == "claude" {
				want = append(want, Model{ID: "fixture-url-model", Title: "fixture-url-model"})
			}
			if err != nil || len(models) != len(want) {
				t.Fatalf("%s catalog lost safe IDs or admitted unsafe IDs", tc.provider)
			}
			for i, model := range models {
				if model != want[i] {
					t.Fatalf("%s catalog reflected an unsafe model title or ID", tc.provider)
				}
			}
		} else if err == nil || strings.Contains(err.Error(), marker) {
			t.Fatalf("%s catalog failure exposed provider metadata", tc.provider)
		}
		encoded, err := json.Marshal(models)
		if err != nil || strings.Contains(string(encoded), marker) {
			t.Fatal("catalog serialization exposed a credential")
		}
	}
	fmt.Printf("R164-LISTENERS catalog_privacy %d %d\n", starts, starts)
	fmt.Println("R164-WITNESS catalog_response_privacy")
}
