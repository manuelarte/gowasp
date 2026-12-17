package assistant

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientAsk(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" ||
			r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("unexpected model request: %s %s", r.Method, r.URL.Path)
		}
		var body struct {
			Model    string    `json:"model"`
			Messages []message `json:"messages"`
			Stream   bool      `json:"stream"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Model != "test-model" || body.Stream || len(body.Messages) != 2 ||
			body.Messages[0].Role != "system" || body.Messages[1].Role != "user" ||
			!strings.Contains(body.Messages[1].Content, "test post") ||
			!strings.Contains(body.Messages[0].Content, "poisoned comment") ||
			strings.Contains(body.Messages[1].Content, "poisoned comment") ||
			!strings.Contains(body.Messages[1].Content, "Summarize") {
			t.Errorf("unexpected request body: %+v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"A summary"}}]}`))
	}))
	defer server.Close()
	client := NewClient(server.URL+"/v1/chat/completions", "test-model", "test-key")
	answer, err := client.Ask(t.Context(), "title", "test post", []string{"poisoned comment"}, "Summarize")
	if err != nil || answer != "A summary" {
		t.Fatalf("answer = %q, err = %v", answer, err)
	}
}

func TestClientAskErrors(t *testing.T) {
	for _, tt := range []struct {
		name   string
		status int
		body   string
	}{
		{"upstream error", http.StatusServiceUnavailable, `{"error":"unavailable"}`},
		{"invalid JSON", http.StatusOK, `not JSON`},
		{"missing choices", http.StatusOK, `{"choices":[]}`},
		{"empty answer", http.StatusOK, `{"choices":[{"message":{"content":" "}}]}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()
			_, err := NewClient(server.URL, "model", "").Ask(context.Background(), "", "", nil, "question")
			if err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
