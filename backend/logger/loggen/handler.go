package loggen

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"time"
)

type startRequest struct {
	Count      int   `json:"count"`
	IntervalMS int64 `json:"interval_ms"`
}

// NewHandler は生成を操作するAPIを返す
//
//   - GET  /api/loggen/status
//   - POST /api/loggen/start
//   - POST /api/loggen/stop
func NewHandler(g *Generator) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/loggen/status", func(w http.ResponseWriter, r *http.Request) {
		writeStatus(w, g.Status())
	})
	mux.HandleFunc("POST /api/loggen/start", requireJSON(func(w http.ResponseWriter, r *http.Request) {
		var req startRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		// 掛け算のオーバーフローを避けるため、ミリ秒のまま先に上限を確認する
		if req.IntervalMS > MaxInterval.Milliseconds() {
			req.IntervalMS = MaxInterval.Milliseconds() + 1
		}
		if req.IntervalMS < 0 {
			req.IntervalMS = 0
		}
		status, err := g.Start(req.Count, time.Duration(req.IntervalMS)*time.Millisecond)
		switch {
		case errors.Is(err, ErrInvalid):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, ErrAlreadyRunning):
			http.Error(w, err.Error(), http.StatusConflict)
		case err != nil:
			http.Error(w, "Server error", http.StatusInternalServerError)
		default:
			writeStatus(w, status)
		}
	}))
	mux.HandleFunc("POST /api/loggen/stop", requireJSON(func(w http.ResponseWriter, r *http.Request) {
		writeStatus(w, g.Stop())
	}))
	return mux
}

// requireJSON はJSON以外のPOSTを拒否する。
// 別サイトのフォームから、ログイン中のCookieを使って操作されるのを防ぐ。
func requireJSON(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
			return
		}
		next(w, r)
	}
}

func writeStatus(w http.ResponseWriter, s Status) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s)
}
