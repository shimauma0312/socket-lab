// Package applog はログドメインを担当する。
// 外部アプリのログを受け取り、保存し、接続中の閲覧者へ配信する。
package applog

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Level はログの重要度
type Level string

const (
	LevelDebug Level = "debug"
	LevelInfo  Level = "info"
	LevelWarn  Level = "warn"
	LevelError Level = "error"
	LevelFatal Level = "fatal"
)

func (l Level) valid() bool {
	switch l {
	case LevelDebug, LevelInfo, LevelWarn, LevelError, LevelFatal:
		return true
	}
	return false
}

// ErrInvalid はログの内容が不正であることを表す
var ErrInvalid = errors.New("invalid log entry")

// Entry は1件のログ
type Entry struct {
	ID         int64           `json:"id"`
	App        string          `json:"app"`
	Level      Level           `json:"level"`
	Message    string          `json:"message"`
	Context    json.RawMessage `json:"context,omitempty"` // 任意のJSONオブジェクト
	OccurredAt time.Time       `json:"occurred_at"`       // アプリで発生した時刻
	ReceivedAt time.Time       `json:"received_at"`       // このサーバーが受け取った時刻
}

// NewEntry は内容を検証してEntryを作る。occurredAtがnilなら受信時刻を使う。
// IDは保存時に採番される。
func NewEntry(app string, level Level, message string, context json.RawMessage, occurredAt *time.Time, now time.Time) (Entry, error) {
	app = strings.TrimSpace(app)
	if app == "" {
		return Entry{}, fmt.Errorf("%w: app is required", ErrInvalid)
	}
	if !level.valid() {
		return Entry{}, fmt.Errorf("%w: level must be debug, info, warn, error or fatal", ErrInvalid)
	}
	if strings.TrimSpace(message) == "" {
		return Entry{}, fmt.Errorf("%w: message is required", ErrInvalid)
	}
	if string(context) == "null" {
		context = nil
	}
	if len(context) > 0 {
		var object map[string]json.RawMessage
		if err := json.Unmarshal(context, &object); err != nil {
			return Entry{}, fmt.Errorf("%w: context must be a JSON object", ErrInvalid)
		}
	}

	now = now.UTC()
	occurred := now
	if occurredAt != nil {
		occurred = occurredAt.UTC()
	}
	return Entry{
		App:        app,
		Level:      level,
		Message:    message,
		Context:    context,
		OccurredAt: occurred,
		ReceivedAt: now,
	}, nil
}
