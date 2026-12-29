package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestAssistantBackendTurn(t *testing.T) {
	const token = "test-connector-token"
	var hits atomic.Int32
	var received map[string]any
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path != "/turn" || r.Header.Get("Authorization") != "Bearer "+token {
			t.Errorf("backend request path/auth = %s %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "event: text\ndata: {\"text\":\"echo ok\"}\n\nevent: done\ndata: {\"stop_reason\":\"end_turn\"}\n\n")
	}))
	defer backend.Close()
	e := newEnvWith(t, true, func(s *Server) {
		s.cfg.AssistantBackendURL = backend.URL + "/turn"
		s.cfg.AssistantBackendToken = token
		s.assistantBackendClient = backend.Client()
	})
	resp, out := e.do("POST", "/api/v1/auth/register", map[string]string{"email": "owner@example.com", "name": "Owner", "password": "correct horse battery"})
	e.mustStatus(resp, http.StatusCreated, out)
	resp, out = e.do("GET", "/api/v1/me/assistant", nil)
	e.mustStatus(resp, http.StatusOK, out)
	if out["available"] != true || out["provider"] != "compatible" || out["provider_label"] != "Eureka" || out["model"] != "" || out["external"] != true || out["images"] != false {
		t.Fatalf("assistant status = %v", out)
	}
	resp, out = e.do("GET", "/api/v1/assistant/skills", nil)
	e.mustStatus(resp, http.StatusOK, out)
	if skills := out["skills"].([]any); len(skills) != 0 {
		t.Fatalf("external skills = %v", skills)
	}
	e.consentAssistant("compatible")
	status, failure, events := e.turn(map[string]any{
		"thread_id": "thread-123",
		"turn_id":   "turn-123",
		"client":    map[string]any{"platform": "android", "shell": map[string]any{"app": "1.29.0"}},
		"messages":  []map[string]any{{"role": "user", "text": "hello echo"}},
		"timezone":  "Asia/Shanghai",
		"view":      "today",
	}, "User-Agent", "OpenTodo-Android-Test", "Cookie", "do-not-forward=this")
	if status != http.StatusOK || failure != nil || len(events) != 2 {
		t.Fatalf("turn = status %d, failure %v, events %v", status, failure, events)
	}
	if events[0].name != "text" || events[0].data["text"] != "echo ok" || events[1].name != "done" {
		t.Fatalf("events = %v", events)
	}
	user := received["user"].(map[string]any)
	if user["name"] != "Owner" || user["role"] != "owner" || user["id"] == "" {
		t.Fatalf("backend user = %v", user)
	}
	turn := received["turn"].(map[string]any)
	if turn["thread_id"] != "thread-123" || turn["turn_id"] != "turn-123" || turn["view"] != "today" {
		t.Fatalf("backend turn = %v", turn)
	}
	transport := received["transport"].(map[string]any)
	headers := transport["headers"].(map[string]any)
	if headers["User-Agent"] != "OpenTodo-Android-Test" {
		t.Fatalf("transport headers = %v", headers)
	}
	for name := range headers {
		if strings.EqualFold(name, "Cookie") || strings.EqualFold(name, "Authorization") {
			t.Fatalf("sensitive header forwarded in report: %s", name)
		}
	}
	if hits.Load() != 1 {
		t.Fatalf("backend hits = %d", hits.Load())
	}
}

func TestAssistantBackendStillRequiresLogin(t *testing.T) {
	var hits atomic.Int32
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { hits.Add(1) }))
	defer backend.Close()
	e := newEnvWith(t, true, func(s *Server) {
		s.cfg.AssistantBackendURL = backend.URL
		s.cfg.AssistantBackendToken = "test-connector-token"
		s.assistantBackendClient = backend.Client()
	})
	resp, err := e.client.Post(e.srv.URL+"/api/v1/assistant/turn", "application/json", strings.NewReader(`{"messages":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized || hits.Load() != 0 {
		t.Fatalf("anonymous turn = %d, backend hits %d", resp.StatusCode, hits.Load())
	}
}

func TestAssistantBackendRequiresTurnCorrelation(t *testing.T) {
	var hits atomic.Int32
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { hits.Add(1) }))
	defer backend.Close()
	e := newEnvWith(t, true, func(s *Server) {
		s.cfg.AssistantBackendURL = backend.URL
		s.cfg.AssistantBackendToken = "test-connector-token"
		s.assistantBackendClient = backend.Client()
	})
	resp, out := e.do("POST", "/api/v1/auth/register", map[string]string{"email": "owner@example.com", "name": "Owner", "password": "correct horse battery"})
	e.mustStatus(resp, http.StatusCreated, out)
	e.consentAssistant("compatible")
	status, failure, _ := e.turn(map[string]any{
		"thread_id": "thread-123",
		"messages":  []map[string]any{{"role": "user", "text": "hello"}},
		"timezone":  "Asia/Shanghai",
	})
	if status != http.StatusBadRequest || failure == nil || hits.Load() != 0 {
		t.Fatalf("uncorrelated turn = status %d, failure %v, backend hits %d", status, failure, hits.Load())
	}
}
