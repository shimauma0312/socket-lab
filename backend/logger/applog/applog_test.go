package applog

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/shimauma0312/socket-lab/ws"
)

const token = "test-token"

func newServer(t *testing.T) (*httptest.Server, *Store) {
	t.Helper()
	users, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	users.SetMaxOpenConns(1)
	if _, err := users.Exec(`CREATE TABLE users (id INTEGER, username TEXT); INSERT INTO users VALUES (1, 'alice')`); err != nil {
		t.Fatal(err)
	}
	store, err := OpenStore(filepath.Join(t.TempDir(), "logs.db"))
	if err != nil {
		t.Fatal(err)
	}
	hub := ws.NewHub()
	go hub.Run()

	mux := http.NewServeMux()
	mux.Handle("/api/logs", NewIngest(NewRecorder(store, hub), token))
	mux.HandleFunc("/ws/logs", func(w http.ResponseWriter, r *http.Request) {
		ws.ServeWs(hub, IgnoreMessage, w, r, users)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(func() { server.Close(); store.Close(); users.Close() })
	return server, store
}

func post(t *testing.T, server *httptest.Server, auth, body string) int {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, server.URL+"/api/logs", strings.NewReader(body))
	if auth != "" {
		req.Header.Set("Authorization", "Bearer "+auth)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Error(err)
		return 0
	}
	res.Body.Close()
	return res.StatusCode
}

func count(t *testing.T, s *Store) (n int) {
	t.Helper()
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM log_entries`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestIngestValidation(t *testing.T) {
	server, store := newServer(t)
	valid := `{"app":"a","level":"error","message":"m"}`
	cases := []struct {
		name, auth, body string
		want             int
	}{
		{"no token", "", valid, 401},
		{"wrong token", "nope", valid, 401},
		{"broken json", token, `{`, 400},
		{"no app", token, `{"app":" ","level":"error","message":"m"}`, 400},
		{"bad level", token, `{"app":"a","level":"oops","message":"m"}`, 400},
		{"no message", token, `{"app":"a","level":"error"}`, 400},
		{"context not object", token, `{"app":"a","level":"error","message":"m","context":[1]}`, 400},
		{"too large", token, `{"app":"a","level":"error","message":"` + strings.Repeat("x", maxBodySize) + `"}`, 413},
	}
	for _, c := range cases {
		if got := post(t, server, c.auth, c.body); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
	if n := count(t, store); n != 0 {
		t.Errorf("rejected entries were saved: %d", n)
	}
	if got := post(t, server, token, `{"app":"a","level":"error","message":"m","context":{"k":1}}`); got != 201 {
		t.Errorf("valid: got %d", got)
	}
	if n := count(t, store); n != 1 {
		t.Errorf("saved %d, want 1", n)
	}
}

func TestEmptyTokenRejectsAll(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/logs", strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer ")
	rec := httptest.NewRecorder()
	NewIngest(nil, "").ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d", rec.Code)
	}
}

// 接続前のログは届かず、接続後のログは保存順に届くこと
func TestStreamsOnlyAfterConnect(t *testing.T) {
	server, store := newServer(t)
	post(t, server, token, `{"app":"a","level":"info","message":"before"}`)

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/logs"
	conn, _, err := websocket.DefaultDialer.Dial(url, http.Header{"Cookie": {"user_id=1"}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	time.Sleep(100 * time.Millisecond) // Hubへの登録を待つ

	const n = 50
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := post(t, server, token, fmt.Sprintf(`{"app":"a","level":"error","message":"after-%d"}`, i)); got != 201 {
				t.Errorf("post: %d", got)
			}
		}()
	}

	lastID := int64(1) // "before" のID
	for range n {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		var e Entry
		if err := json.Unmarshal(raw, &e); err != nil {
			t.Fatal(err)
		}
		if e.ID != lastID+1 || !strings.HasPrefix(e.Message, "after-") {
			t.Fatalf("got id %d %q after id %d", e.ID, e.Message, lastID)
		}
		lastID = e.ID
	}
	wg.Wait()
	if got := count(t, store); got != n+1 {
		t.Fatalf("saved %d, want %d", got, n+1)
	}
}
