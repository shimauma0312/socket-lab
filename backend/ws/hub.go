package ws

type Hub struct {
	// 接続してるクライアントの台帳
	clients map[*Client]bool

	// クライアントからのメッセージを受け取るチャネル
	Broadcast chan []byte

	// 接続要求
	Register chan *Client

	// 切断要求
	Unregister chan *Client
}

func NewHub() *Hub {
	return &Hub{
		Broadcast:  make(chan []byte),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
	}
}

// Run はHubのイベントループ。チャネルに届いた依頼を1つずつ処理し続ける。
//
//   - Register: クライアントを台帳に追加する。
//   - Unregister: クライアントを台帳から削除し、Sendを閉じる。
//     削除済みの場合は、Sendの二重closeを防ぐため何もしない。
//   - Broadcast: 送信者を含む台帳の全員のSendにメッセージを入れる。
//     Sendが満杯のクライアントは待たずに切り離し、他の配信を止めない。
//
// Sendが閉じられたクライアントの接続は、writePumpが終了させる。
//
// 無限ループで戻らないため、goroutineとして起動すること。
// clientsをロックなしで扱うため、1つのHubにつき1回だけ呼び出すこと。
//
//	hub := ws.NewHub()
//	go hub.Run()
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.clients[client] = true
		case client := <-h.Unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
			}
		case message := <-h.Broadcast:
			// 全員にメッセージを送信！
			for client := range h.clients {
				select {
				case client.Send <- message:
				default:
					// 送信できへんようなドン臭いクライアントは切り捨てるで
					close(client.Send)
					delete(h.clients, client)
				}
			}
		}
	}
}
