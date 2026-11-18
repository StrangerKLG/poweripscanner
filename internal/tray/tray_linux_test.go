//go:build linux

package tray

import (
	"errors"
	"testing"
)

func TestItemClicks(t *testing.T) {
	const target = "http://127.0.0.1:7070"
	called := 0
	item := &item{url: target, opener: func(url string) error {
		called++
		if url != target {
			t.Fatalf("opened %q, want %q", url, target)
		}
		return nil
	}}

	if err := item.Activate(0, 0); err != nil {
		t.Fatalf("Activate returned D-Bus error: %v", err)
	}
	if err := item.ContextMenu(0, 0); err != nil {
		t.Fatalf("ContextMenu returned D-Bus error: %v", err)
	}
	if called != 2 {
		t.Fatalf("opener called %d times, want 2", called)
	}
}

func TestItemClickError(t *testing.T) {
	item := &item{url: "http://127.0.0.1:7070", opener: func(string) error {
		return errors.New("browser unavailable")
	}}
	if err := item.Activate(0, 0); err == nil {
		t.Fatal("Activate returned nil for browser error")
	}
}
