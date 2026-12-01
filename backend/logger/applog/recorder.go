package applog

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/shimauma0312/socket-lab/ws"
)

// Recorder はログを保存し、接続中の閲覧者へ配信する
type Recorder struct {
	store *Store
	hub   *ws.Hub

	mu sync.Mutex // 保存順と配信順をそろえる
}

func NewRecorder(store *Store, hub *ws.Hub) *Recorder {
	return &Recorder{store: store, hub: hub}
}

// Record はログを保存してから配信する。保存に失敗したログは配信しない。
func (r *Recorder) Record(ctx context.Context, entry Entry) (Entry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	saved, err := r.store.Save(ctx, entry)
	if err != nil {
		return Entry{}, err
	}
	payload, err := json.Marshal(saved)
	if err != nil {
		return Entry{}, err
	}
	r.hub.Broadcast <- payload
	return saved, nil
}
