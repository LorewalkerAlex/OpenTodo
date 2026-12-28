package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEchoTurn(t *testing.T) {
	const token = "test-connector-token"
	srv := httptest.NewServer(handler(token))
	defer srv.Close()
	body := []byte(`{
		"user":{"id":"u1","name":"Owner","role":"owner"},
		"transport":{"headers":{"User-Agent":"Android Test","Authorization":"must not appear"}},
		"turn":{"thread_id":"thread-1","timezone":"Asia/Shanghai","password":"must not appear",
			"messages":[{"role":"user","text":"hello 中文","images":[{"media_type":"image/jpeg","data":"aGVsbG8="}]}]}
	}`)
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/turn", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	text := string(raw)
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("response = %d %s %s", resp.StatusCode, resp.Header.Get("Content-Type"), text)
	}
	for _, want := range []string{"event: text", "event: done", "hello 中文", "thread-1", "Android Test", "base64_length", "message_count"} {
		if !strings.Contains(text, want) {
			t.Errorf("response does not contain %q: %s", want, text)
		}
	}
	for _, unwanted := range []string{"aGVsbG8=", "must not appear"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("response leaked %q: %s", unwanted, text)
		}
	}
}

func TestEchoAuthenticationAndHealth(t *testing.T) {
	srv := httptest.NewServer(handler("test-connector-token"))
	defer srv.Close()
	resp, err := srv.Client().Post(srv.URL+"/turn", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d", resp.StatusCode)
	}
	resp, err = srv.Client().Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health status = %d", resp.StatusCode)
	}
}
