package ws

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	_ "github.com/mattn/go-sqlite3"
)

// 別々のHubにつないだクライアント同士で、配信が混ざらないこと
func TestHubsAreIsolated(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE users (id INTEGER, username TEXT); INSERT INTO users VALUES (1, 'alice')`); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	for _, name := range []string{"a", "b"} {
		hub := NewHub()
		go hub.Run()
		prefix := name + ":"
		handler := func(c *Client, raw []byte) error {
			c.BelongsToHub.Broadcast <- append([]byte(prefix), raw...)
			return nil
		}
		mux.HandleFunc("/ws/"+name, func(w http.ResponseWriter, r *http.Request) {
			ServeWs(hub, handler, w, r, db)
		})
	}
	server := httptest.NewServer(mux)
	defer server.Close()

	dial := func(path string) *websocket.Conn {
		t.Helper()
		url := "ws" + strings.TrimPrefix(server.URL, "http") + path
		conn, _, err := websocket.DefaultDialer.Dial(url, http.Header{"Cookie": {"user_id=1"}})
		if err != nil {
			t.Fatal(err)
		}
		conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		return conn
	}
	a, b := dial("/ws/a"), dial("/ws/b")
	defer a.Close()
	defer b.Close()

	send := func(conn *websocket.Conn, text string) {
		t.Helper()
		if err := conn.WriteMessage(websocket.TextMessage, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	expect := func(conn *websocket.Conn, want string) {
		t.Helper()
		_, got, err := conn.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}

	// aの配信が終わった後にbへ送る。bに届く最初のデータがb自身のものなら混ざっていない
	send(a, "hello")
	expect(a, "a:hello")
	send(b, "world")
	expect(b, "b:world")

	// 逆方向も確認する
	send(a, "again")
	expect(a, "a:again")
}
