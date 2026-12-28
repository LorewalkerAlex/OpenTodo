package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const maxBodyBytes = 17 << 20

type incoming struct {
	User      any            `json:"user"`
	Transport any            `json:"transport"`
	Turn      map[string]any `json:"turn"`
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		resp, err := http.Get("http://127.0.0.1:8080/healthz")
		if err == nil {
			resp.Body.Close()
		}
		if err != nil || resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		return
	}
	tokenFile := strings.TrimSpace(os.Getenv("ECHO_TOKEN_FILE"))
	token, err := os.ReadFile(tokenFile)
	if err != nil || len(strings.TrimSpace(string(token))) < 16 {
		log.Fatal("ECHO_TOKEN_FILE must name a readable file containing at least 16 characters")
	}
	addr := strings.TrimSpace(os.Getenv("ECHO_ADDR"))
	if addr == "" {
		addr = ":8080"
	}
	srv := &http.Server{Addr: addr, Handler: handler(strings.TrimSpace(string(token))),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: time.Minute}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()
	log.Printf("opentodo echo listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func handler(token string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":"ok"}`)
	})
	mux.HandleFunc("POST /turn", func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
			writeError(w, http.StatusUnauthorized, "unauthorized", "invalid connector credential")
			return
		}
		var in incoming
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
		dec.UseNumber()
		if err := dec.Decode(&in); err != nil || len(in.Turn) == 0 {
			writeError(w, http.StatusBadRequest, "invalid_input", "invalid turn payload")
			return
		}
		if err := dec.Decode(&struct{}{}); err != io.EOF {
			writeError(w, http.StatusBadRequest, "invalid_input", "a single JSON object is required")
			return
		}
		turn, ok := sanitize(in.Turn, "").(map[string]any)
		if !ok {
			writeError(w, http.StatusBadRequest, "invalid_input", "invalid turn payload")
			return
		}
		report := map[string]any{
			"service":     "opentodo-echo",
			"request_id":  requestID(),
			"received_at": time.Now().UTC().Format(time.RFC3339Nano),
			"user":        sanitize(in.User, ""),
			"transport":   sanitize(in.Transport, ""),
			"turn":        turn,
			"summary": map[string]any{
				"message_count": arrayLength(turn["messages"]),
				"thread_id":     turn["thread_id"],
			},
		}
		raw, _ := json.MarshalIndent(report, "", "  ")
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Accel-Buffering", "no")
		w.WriteHeader(http.StatusOK)
		sendEvent(w, "text", map[string]string{"text": "Echo received\n\n```json\n" + string(raw) + "\n```"})
		sendEvent(w, "done", map[string]string{"stop_reason": "end_turn", "server_time": time.Now().UTC().Format(time.RFC3339)})
		log.Printf("turn completed status=200 duration=%s", time.Since(started))
	})
	return mux
}

func sanitize(value any, parent string) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			lower := strings.ToLower(key)
			switch lower {
			case "authorization", "cookie", "password", "token", "api_key", "secret":
				out[key] = "[omitted]"
			case "data":
				if text, ok := item.(string); ok && parent == "images" {
					out[key] = map[string]any{"omitted": true, "base64_length": len(text)}
				} else {
					out[key] = sanitize(item, lower)
				}
			default:
				out[key] = sanitize(item, lower)
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = sanitize(item, parent)
		}
		return out
	default:
		return value
	}
}

func arrayLength(value any) int {
	if items, ok := value.([]any); ok {
		return len(items)
	}
	return 0
}

func requestID() string {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return fmt.Sprintf("echo-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(value[:])
}

func sendEvent(w http.ResponseWriter, name string, value any) {
	raw, _ := json.Marshal(value)
	_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, raw)
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": message}})
}
