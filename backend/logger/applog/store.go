package applog

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Store はログをSQLiteに保存する
type Store struct {
	db *sql.DB
}

// OpenStore はログ専用のSQLiteを開く。ファイルやテーブルがなければ作る。
func OpenStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	// SQLiteの書き込みは同時に1つなので、接続も1本にして "database is locked" を避ける
	db.SetMaxOpenConns(1)

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS log_entries (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			app         TEXT NOT NULL,
			level       TEXT NOT NULL,
			message     TEXT NOT NULL,
			context     TEXT,
			occurred_at TEXT NOT NULL,
			received_at TEXT NOT NULL
		)`)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("create log_entries: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

// Save はログを保存し、採番したIDを入れたEntryを返す
func (s *Store) Save(ctx context.Context, e Entry) (Entry, error) {
	var contextJSON any
	if len(e.Context) > 0 {
		contextJSON = string(e.Context)
	}
	result, err := s.db.ExecContext(ctx,
		`INSERT INTO log_entries (app, level, message, context, occurred_at, received_at) VALUES (?, ?, ?, ?, ?, ?)`,
		e.App, string(e.Level), e.Message, contextJSON,
		e.OccurredAt.Format(time.RFC3339Nano), e.ReceivedAt.Format(time.RFC3339Nano))
	if err != nil {
		return Entry{}, err
	}
	e.ID, err = result.LastInsertId()
	return e, err
}
