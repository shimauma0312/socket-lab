// ws/client.go
package ws

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second    // クライアントへのメッセージ送信時やPing送信時の書き込みタイムアウト
	pongWait       = 60 * time.Second    // クライアントからのPong応答を待つ最長時間
	pingPeriod     = (pongWait * 9) / 10 // Pingを送信する間隔
	maxMessageSize = 512                 // クライアントから受け取るメッセージの最大サイズ
)

var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,                         // クライアントからのメッセージを読み取るバッファサイズ
	WriteBufferSize: 1024,                         // クライアントへのメッセージを書き込むバッファサイズ
	CheckOrigin: func(r *http.Request) bool {      // クロスオリジンリクエスト許可
		return true
	},
}

// メッセージ構造体
type Message struct {
	Type      string `json:"type"`
	Content   string `json:"content"`
	Sender    string `json:"sender"`
	SenderID  string `json:"sender_id"`
	CreatedAt int64  `json:"created_at"`
}

// 接続ユーザー構造体
type Client struct {
	BelongsToHub      *Hub
	Conn     *websocket.Conn
	Send     chan []byte
	UserID   string
	Username string
}

// WS接続を処理するハンドラー
func ServeWs(hub *Hub, w http.ResponseWriter, r *http.Request, db *sql.DB) {
	// Cookieからユーザー認証
	// WebSocketのハンドシェイク時にもCookieは送信される
	cookie, err := r.Cookie("user_id")
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// DBにそのユーザーがおるか確認
	var userID int
	var username string
	err = db.QueryRow("SELECT id, username FROM users WHERE id = ?", cookie.Value).Scan(&userID, &username)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// HTTPをWebSocket化
	conn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	// クライアントを作ってHubに登録
	client := &Client{BelongsToHub: hub, Conn: conn, Send: make(chan []byte, 256), UserID: cookie.Value, Username: username}
	client.BelongsToHub.Register <- client

	// 読み書きのループを回す
	go client.writePump()
	go client.readPump()
}

// メッセージを読み込むループ
func (c *Client) readPump() {
	defer func() {
		c.BelongsToHub.Unregister <- c
		c.Conn.Close()
	}()
	c.Conn.SetReadLimit(maxMessageSize)
	c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error { c.Conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })

	for {
		var message Message
		err := c.Conn.ReadJSON(&message) // データが飛んでくるまでwait
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}
		message.Sender = c.Username
		message.SenderID = c.UserID
		message.CreatedAt = time.Now().Unix()
		message.Type = "message"

		bytes, err := json.Marshal(message)
		if err != nil {
			log.Printf("error: %v", err)
			continue
		}

		c.BelongsToHub.Broadcast <- bytes
	}
}

// メッセージを書き込むループ
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C: // タイムアウト対策
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
