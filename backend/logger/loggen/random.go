package loggen

import (
	"encoding/json"
	"math/rand/v2"
	"time"

	"github.com/shimauma0312/socket-lab/logger/applog"
)

// 仮のログだと見分けられるよう、アプリ名は "demo-" で始める
var apps = []string{"demo-order-api", "demo-payment", "demo-inventory", "demo-auth", "demo-batch"}

var messages = map[applog.Level][]string{
	applog.LevelDebug: {"キャッシュを参照しました", "SQLを実行しました", "設定を読み込みました"},
	applog.LevelInfo:  {"注文を受け付けました", "ユーザーがログインしました", "バッチ処理が完了しました"},
	applog.LevelWarn:  {"応答に時間がかかっています", "在庫が少なくなっています", "リトライしました"},
	applog.LevelError: {"DB接続に失敗しました", "外部APIがタイムアウトしました", "決済処理に失敗しました"},
	applog.LevelFatal: {"メモリ不足のため停止しました", "起動に必要な設定がありません"},
}

// randomLevel は実際のログに近い偏り(infoが多く、fatalはまれ)で選ぶ
func randomLevel() applog.Level {
	switch n := rand.IntN(100); {
	case n < 20:
		return applog.LevelDebug
	case n < 65:
		return applog.LevelInfo
	case n < 83:
		return applog.LevelWarn
	case n < 97:
		return applog.LevelError
	default:
		return applog.LevelFatal
	}
}

func pick(items []string) string {
	return items[rand.IntN(len(items))]
}

func randomEntry(now time.Time) (applog.Entry, error) {
	level := randomLevel()
	context, err := json.Marshal(map[string]any{
		"generated":   true,
		"request_id":  rand.IntN(1_000_000),
		"duration_ms": rand.IntN(3000),
	})
	if err != nil {
		return applog.Entry{}, err
	}
	return applog.NewEntry(pick(apps), level, pick(messages[level]), context, nil, now)
}
