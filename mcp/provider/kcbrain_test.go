package provider

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"nofx/mcp"
)

func TestKCBrainClientDefaultsAndAuthentication(t *testing.T) {
	client := NewKCBrainClientWithOptions().(*KCBrainClient)
	client.SetAPIKey("local-secret", "", "")

	if client.Provider != mcp.ProviderKCBrain {
		t.Fatalf("provider = %q, want %q", client.Provider, mcp.ProviderKCBrain)
	}
	if client.BuildUrl() != mcp.DefaultKCBrainBaseURL+"/chat/completions" {
		t.Fatalf("unexpected URL: %s", client.BuildUrl())
	}
	if client.Model != mcp.DefaultKCBrainModel {
		t.Fatalf("model = %q, want %q", client.Model, mcp.DefaultKCBrainModel)
	}
	if client.Cfg.MaxContext != 20000 {
		t.Fatalf("max context = %d, want 20000", client.Cfg.MaxContext)
	}
	header := http.Header{}
	client.SetAuthHeader(header)
	if got := header.Get("X-KCBrain-Token"); got != "local-secret" {
		t.Fatalf("X-KCBrain-Token = %q", got)
	}
	if got := header.Get("Authorization"); got != "" {
		t.Fatalf("Authorization must be empty, got %q", got)
	}
}

func TestKCBrainClientAllowsExplicitRemoteOverride(t *testing.T) {
	client := NewKCBrainClientWithOptions().(*KCBrainClient)
	client.SetAPIKey("secret", "https://brain.example/v1", "custom-gemma")

	if client.BuildUrl() != "https://brain.example/v1/chat/completions" {
		t.Fatalf("unexpected URL: %s", client.BuildUrl())
	}
	if client.Model != "custom-gemma" {
		t.Fatalf("unexpected model: %s", client.Model)
	}
}

func TestKCBrainClientCallsOpenAICompatibleEndpoint(t *testing.T) {
	var received struct {
		Model    string `json:"model"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.Header.Get("X-KCBrain-Token"); got != "secret" {
			t.Errorf("X-KCBrain-Token = %q", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"chatcmpl-test","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"{\"action\":\"hold\"}"},"finish_reason":"stop"}],"usage":{"prompt_tokens":9,"completion_tokens":4,"total_tokens":13}}`))
	}))
	defer server.Close()

	client := NewKCBrainClientWithOptions(
		mcp.WithBaseURL(server.URL+"/v1"),
		mcp.WithHTTPClient(server.Client()),
	).(*KCBrainClient)
	client.SetAPIKey("secret", "", "")
	result, err := client.CallWithMessages("system rules", "market evidence")
	if err != nil {
		t.Fatalf("CallWithMessages: %v", err)
	}
	if result != `{"action":"hold"}` {
		t.Fatalf("result = %q", result)
	}
	if received.Model != mcp.DefaultKCBrainModel {
		t.Fatalf("model = %q", received.Model)
	}
	if len(received.Messages) != 2 || received.Messages[0].Role != "system" || received.Messages[1].Role != "user" {
		t.Fatalf("unexpected messages: %+v", received.Messages)
	}
}
