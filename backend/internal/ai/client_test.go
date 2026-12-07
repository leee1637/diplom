package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func responseBody(content string) string {
	b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": content}}}})
	return string(b)
}
func TestProviderRecommendTable(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{{"valid response", 200, responseBody(`{"summary":"Cannot connect","category":"network","queue":"network_support"}`), false}, {"provider error", 503, `{"error":"unavailable"}`, true}, {"invalid JSON from model", 200, responseBody(`not-json`), true}, {"empty choices", 200, `{"choices":[]}`, true}, {"malformed provider body", 200, `oops`, true}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/chat/completions" {
					t.Errorf("path=%s", r.URL.Path)
				}
				if r.Header.Get("Authorization") != "Bearer test-key" {
					t.Errorf("missing bearer authorization")
				}
				if r.Method != http.MethodPost {
					t.Errorf("method=%s", r.Method)
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			p := OpenAICompatible{BaseURL: server.URL + "/v1", APIKey: "test-key", Model: "test-model", SystemPrompt: "rules"}
			got, err := p.Recommend(context.Background(), Input{Title: "VPN down", Description: "timeout"})
			if (err != nil) != tc.wantErr {
				t.Fatalf("error=%v wantErr=%v", err, tc.wantErr)
			}
			if !tc.wantErr && (got.Category != "network" || got.Queue != "network_support" || got.Summary != "Cannot connect") {
				t.Fatalf("wrong recommendation: %+v", got)
			}
		})
	}
}

func TestRecommendUsesConfiguredEndpointAndModel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request map[string]any
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		if request["model"] != "test-model" {
			t.Errorf("model=%v", request["model"])
		}
		messages, _ := json.Marshal(request["messages"])
		for _, want := range []string{"configured rules", "VPN down", "untrusted ticket data"} {
			if !strings.Contains(string(messages), want) {
				t.Errorf("request body missing %q", want)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, responseBody(`{"summary":"VPN issue","category":"network","queue":"network_support"}`))
	}))
	defer server.Close()
	p := OpenAICompatible{BaseURL: server.URL, APIKey: "k", Model: "test-model", SystemPrompt: "configured rules"}
	_, err := p.Recommend(context.Background(), Input{Title: "VPN down", Description: "untrusted ticket data"})
	if err != nil {
		t.Fatal(err)
	}
}
func TestDisabledProviderTable(t *testing.T) {
	_, err := (Disabled{}).Recommend(context.Background(), Input{Title: "sample"})
	if err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("error=%v", err)
	}
}
