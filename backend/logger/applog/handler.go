package applog

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/shimauma0312/socket-lab/ws"
)

const maxBodySize = 64 * 1024 // 1件のログの最大サイズ

// Ingest は外部アプリからログを受け取るHTTPハンドラー
type Ingest struct {
	recorder *Recorder
	token    string
}

func NewIngest(recorder *Recorder, token string) *Ingest {
	return &Ingest{recorder: recorder, token: token}
}

type ingestRequest struct {
	App        string          `json:"app"`
	Level      Level           `json:"level"`
	Message    string          `json:"message"`
	Context    json.RawMessage `json:"context"`
	OccurredAt *time.Time      `json:"occurred_at"`
}

// ServeHTTP はログを検証し、Recorderで保存と配信を行う
func (h *Ingest) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !h.authorized(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req ingestRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodySize)).Decode(&req); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "Log entry too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	entry, err := NewEntry(req.App, req.Level, req.Message, req.Context, req.OccurredAt, time.Now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	saved, err := h.recorder.Record(r.Context(), entry)
	if err != nil {
		log.Printf("applog: save failed: %v", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(saved)
}

// authorized は "Authorization: Bearer <token>" を確認する。token未設定なら常に拒否する。
func (h *Ingest) authorized(r *http.Request) bool {
	got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return ok && h.token != "" && subtle.ConstantTimeCompare([]byte(got), []byte(h.token)) == 1
}

// IgnoreMessage は閲覧者からの受信を捨てる。ログの配信は一方通行のため。
func IgnoreMessage(*ws.Client, []byte) error {
	return nil
}
