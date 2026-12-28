package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/OpenTodoApp/opentodo/internal/auth"
)

type assistantBackendRequest struct {
	User      assistantBackendUser `json:"user"`
	Transport map[string]any       `json:"transport"`
	Turn      json.RawMessage      `json:"turn"`
}

type assistantBackendUser struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

func (s *Server) handleAssistantBackendTurn(w http.ResponseWriter, r *http.Request, u *auth.User) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, turnMaxImageBody))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_input", "could not read the request body")
		return
	}
	if !json.Valid(raw) {
		writeError(w, http.StatusBadRequest, "invalid_input", "invalid JSON body")
		return
	}
	body, err := json.Marshal(assistantBackendRequest{
		User: assistantBackendUser{ID: u.ID, Name: u.Name, Role: u.Role},
		Transport: map[string]any{
			"method": r.Method, "path": r.URL.Path, "remote_addr": r.RemoteAddr,
			"headers": assistantBackendHeaders(r),
		},
		Turn: json.RawMessage(raw),
	})
	if err != nil {
		s.internal(w, err)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, s.cfg.AssistantBackendURL, bytes.NewReader(body))
	if err != nil {
		s.internal(w, err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+s.cfg.AssistantBackendToken)
	client := s.assistantBackendClient
	if client == nil {
		client = &http.Client{Timeout: 35 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		}}
	}
	resp, err := client.Do(req)
	if err != nil {
		s.log.Error("assistant backend request failed", "err", err)
		writeError(w, http.StatusBadGateway, "assistant_backend_unavailable", "the assistant backend is unavailable")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 && !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		writeError(w, http.StatusBadGateway, "assistant_backend_invalid_response", "the assistant backend returned an invalid response")
		return
	}
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(resp.StatusCode)
	if _, err := io.Copy(w, resp.Body); err != nil {
		s.log.Debug("assistant backend response interrupted", "err", err)
	}
}

func assistantBackendHeaders(r *http.Request) map[string]string {
	out := map[string]string{}
	for _, name := range []string{"Accept", "Accept-Language", "Content-Type", "Referer", "User-Agent", "X-Requested-With"} {
		if value := r.Header.Get(name); value != "" {
			out[name] = value
		}
	}
	for name, values := range r.Header {
		lower := strings.ToLower(name)
		if len(values) > 0 && (strings.HasPrefix(lower, "sec-ch-") || strings.HasPrefix(lower, "sec-fetch-")) {
			out[name] = values[0]
		}
	}
	return out
}
