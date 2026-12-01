package loggen

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shimauma0312/socket-lab/logger/applog"
)

func counter(n *atomic.Int64) RecordFunc {
	return func(_ context.Context, e applog.Entry) (applog.Entry, error) {
		n.Add(1)
		return e, nil
	}
}

func waitStopped(t *testing.T, g *Generator) Status {
	t.Helper()
	for range 300 {
		if s := g.Status(); !s.Running {
			return s
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("did not stop")
	return Status{}
}

func TestGeneratesExactCountAndCanRestart(t *testing.T) {
	var n atomic.Int64
	g := New(counter(&n))
	for range 2 {
		n.Store(0)
		if _, err := g.Start(5, MinInterval); err != nil {
			t.Fatal(err)
		}
		if s := waitStopped(t, g); n.Load() != 5 || s.Generated != 5 || s.Error != "" {
			t.Fatalf("recorded %d, status %+v", n.Load(), s)
		}
	}
}

func TestStopAndDoubleStart(t *testing.T) {
	var n atomic.Int64
	g := New(counter(&n))
	g.Stop() // 起動前でも問題ない
	if _, err := g.Start(MaxCount, MinInterval); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Start(1, MinInterval); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("got %v", err)
	}
	time.Sleep(50 * time.Millisecond)
	if g.Stop().Running {
		t.Fatal("still running")
	}
	after := n.Load()
	time.Sleep(50 * time.Millisecond)
	if n.Load() != after || after >= MaxCount {
		t.Fatalf("kept generating: %d -> %d", after, n.Load())
	}
}

func TestStopsOnRecordError(t *testing.T) {
	g := New(func(context.Context, applog.Entry) (applog.Entry, error) {
		return applog.Entry{}, errors.New("disk full")
	})
	if _, err := g.Start(10, MinInterval); err != nil {
		t.Fatal(err)
	}
	if s := waitStopped(t, g); s.Error == "" || s.Generated != 0 {
		t.Fatalf("status %+v", s)
	}
}

func TestRandomEntryIsAlwaysValid(t *testing.T) {
	for range 2000 {
		if _, err := randomEntry(time.Now()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestHandlerRejectsBadRequests(t *testing.T) {
	var n atomic.Int64
	h := NewHandler(New(counter(&n)))
	const js = "application/json"
	cases := []struct {
		method, path, contentType, body string
		want                            int
	}{
		{"POST", "start", js, `{"count":0,"interval_ms":100}`, 400},
		{"POST", "start", js, `{"count":1001,"interval_ms":100}`, 400},
		{"POST", "start", js, `{"count":1,"interval_ms":9}`, 400},
		{"POST", "start", js, `{"count":1,"interval_ms":-1}`, 400},
		{"POST", "start", js, `{"count":1,"interval_ms":10001}`, 400},
		{"POST", "start", js, `{"count":1,"interval_ms":9223372036854775807}`, 400},
		{"POST", "start", js, `{`, 400},
		{"POST", "start", "text/plain", `{"count":1,"interval_ms":100}`, 415},
		{"POST", "stop", "", ``, 415},
		{"GET", "start", "", ``, 405},
		{"GET", "status", "", ``, 200},
		{"POST", "stop", js, `{}`, 200},
	}
	for _, c := range cases {
		req := httptest.NewRequest(c.method, "/api/loggen/"+c.path, strings.NewReader(c.body))
		req.Header.Set("Content-Type", c.contentType)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s %s %s: got %d, want %d", c.method, c.path, c.body, rec.Code, c.want)
		}
	}
	if n.Load() != 0 {
		t.Errorf("generated %d", n.Load())
	}
}
