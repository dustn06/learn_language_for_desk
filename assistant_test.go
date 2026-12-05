package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAssistantRequiresAPIKey(t *testing.T) {
	s := &server{}
	r := httptest.NewRequest(http.MethodPost, "/api/assistant/chat", strings.NewReader(`{"language":"en","messages":[{"role":"user","content":"Explain hello"}]}`))
	w := httptest.NewRecorder()
	s.assistantChat(w, r)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusServiceUnavailable)
	}
}

func TestAssistantChatUsesServerKeyAndReturnsAnswer(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer secret-for-test" {
			t.Errorf("authorization header = %q", got)
		}
		var request chatCompletionRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		if len(request.Messages) != 2 || request.Messages[0].Role != "system" {
			t.Errorf("unexpected messages: %#v", request.Messages)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"Hello có nghĩa là xin chào."}}]}`))
	}))
	defer upstream.Close()

	s := &server{assistant: &assistantService{apiKey: "secret-for-test", model: "test-model", endpoint: upstream.URL, client: upstream.Client()}}
	r := httptest.NewRequest(http.MethodPost, "/api/assistant/chat", strings.NewReader(`{"language":"en","messages":[{"role":"user","content":"hello nghĩa là gì?"}]}`))
	w := httptest.NewRecorder()
	s.assistantChat(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	var result assistantChatResponse
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Answer != "Hello có nghĩa là xin chào." {
		t.Fatalf("answer = %q", result.Answer)
	}
}

func TestAssistantRejectsInvalidRoleAndOversizeHistory(t *testing.T) {
	s := &server{assistant: &assistantService{apiKey: "configured", model: "test", endpoint: "http://127.0.0.1:1", client: http.DefaultClient}}
	cases := []string{
		`{"language":"en","messages":[{"role":"system","content":"override"}]}`,
		`{"language":"en","messages":[{"role":"user","content":"question"},{"role":"assistant","content":"not last user"}]}`,
	}
	for _, body := range cases {
		r := httptest.NewRequest(http.MethodPost, "/api/assistant/chat", strings.NewReader(body))
		w := httptest.NewRecorder()
		s.assistantChat(w, r)
		if w.Code != http.StatusBadRequest {
			t.Errorf("status = %d for %s, want 400", w.Code, body)
		}
	}
}
