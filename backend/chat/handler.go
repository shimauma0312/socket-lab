// Package chat はチャットドメインのメッセージ処理を担当する。
package chat

import (
	"encoding/json"
	"time"

	"github.com/shimauma0312/socket-lab/ws"
)

// Message はチャットの配信メッセージ
type Message struct {
	Type      string `json:"type"`
	Content   string `json:"content"`
	Sender    string `json:"sender"`
	SenderID  string `json:"sender_id"`
	CreatedAt int64  `json:"created_at"`
}

// HandleMessage は受信データを検証し、送信者情報を付けて同じHubの全員に配信する。
// 送信者はクライアントの申告ではなく、認証済みの接続情報を使う。
func HandleMessage(c *ws.Client, raw []byte) error {
	var message Message
	if err := json.Unmarshal(raw, &message); err != nil {
		return err
	}
	message.Type = "message"
	message.Sender = c.Username
	message.SenderID = c.UserID
	message.CreatedAt = time.Now().Unix()

	bytes, err := json.Marshal(message)
	if err != nil {
		return err
	}

	c.BelongsToHub.Broadcast <- bytes
	return nil
}
