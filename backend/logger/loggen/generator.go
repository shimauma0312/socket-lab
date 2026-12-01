// Package loggen は動作確認用に、ランダムな仮のログを生成する。
package loggen

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/shimauma0312/socket-lab/logger/applog"
)

const (
	MaxCount    = 1000
	MinInterval = 10 * time.Millisecond
	MaxInterval = 10 * time.Second
)

var (
	ErrInvalid        = errors.New("invalid loggen options")
	ErrAlreadyRunning = errors.New("loggen is already running")
)

// RecordFunc は生成したログの渡し先
type RecordFunc func(context.Context, applog.Entry) (applog.Entry, error)

// Status は生成の進み具合
type Status struct {
	Running   bool   `json:"running"`
	Total     int    `json:"total"`
	Generated int    `json:"generated"`
	Error     string `json:"error,omitempty"`
}

// Generator は仮のログを一定間隔で生成する。同時に動くのは1つだけ。
type Generator struct {
	record RecordFunc

	mu     sync.Mutex
	status Status
	stop   context.CancelFunc
	done   chan struct{}
}

func New(record RecordFunc) *Generator {
	return &Generator{record: record}
}

// Start はcount件のログを、intervalごとに1件ずつ生成し始める。完了は待たない。
// 件数に上限があるので、止め忘れてもDBが増え続けることはない。
func (g *Generator) Start(count int, interval time.Duration) (Status, error) {
	if count < 1 || count > MaxCount {
		return Status{}, fmt.Errorf("%w: count must be 1 to %d", ErrInvalid, MaxCount)
	}
	if interval < MinInterval || interval > MaxInterval {
		return Status{}, fmt.Errorf("%w: interval must be %s to %s", ErrInvalid, MinInterval, MaxInterval)
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	if g.status.Running {
		return Status{}, ErrAlreadyRunning
	}

	ctx, cancel := context.WithCancel(context.Background())
	g.status = Status{Running: true, Total: count}
	g.stop = cancel
	g.done = make(chan struct{})
	go g.run(ctx, g.done, count, interval)
	return g.status, nil
}

// Stop は生成を止め、止まりきるのを待つ。動いていなければ何もしない。
func (g *Generator) Stop() Status {
	g.mu.Lock()
	stop, done := g.stop, g.done
	g.mu.Unlock()

	if stop != nil {
		stop()
		<-done
	}
	return g.Status()
}

func (g *Generator) Status() Status {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.status
}

func (g *Generator) run(ctx context.Context, done chan struct{}, count int, interval time.Duration) {
	err := g.generate(ctx, count, interval)

	g.mu.Lock()
	g.status.Running = false
	if err != nil {
		log.Printf("loggen: %v", err)
		g.status.Error = "ログの保存に失敗したため停止しました"
	}
	g.stop()
	g.mu.Unlock()
	close(done)
}

func (g *Generator) generate(ctx context.Context, count int, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for i := range count {
		if i > 0 {
			select {
			case <-ctx.Done():
				return nil
			case <-ticker.C:
			}
		}
		if ctx.Err() != nil {
			return nil
		}

		entry, err := randomEntry(time.Now())
		if err != nil {
			return err
		}
		// 停止操作で書き込みが途中失敗しないよう、ctxは渡さない
		if _, err := g.record(context.Background(), entry); err != nil {
			return err
		}

		g.mu.Lock()
		g.status.Generated++
		g.mu.Unlock()
	}
	return nil
}
