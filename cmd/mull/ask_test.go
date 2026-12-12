package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAskQuestion(t *testing.T) {
	tests := []struct {
		args []string
		want string
		err  bool
	}{
		{[]string{"what", "is", "a", "goroutine?"}, "what is a goroutine?", false},
		{[]string{"why?"}, "why?", false},
		{nil, "", true},
	}
	for _, tt := range tests {
		got, err := askQuestion(tt.args)
		if got != tt.want || (err != nil) != tt.err {
			t.Errorf("askQuestion(%q) = %q, %v; want %q, err=%v", tt.args, got, err, tt.want, tt.err)
		}
	}
}

func TestAskMessage(t *testing.T) {
	if got := askMessage("why?", ""); got != "why?" {
		t.Errorf("no text: %q", got)
	}
	if got := askMessage("why?", "log line"); got != "why?\n\n<text>\nlog line\n</text>" {
		t.Errorf("with text: %q", got)
	}
}

func TestReadContext(t *testing.T) {
	path := filepath.Join(t.TempDir(), "in")
	if err := os.WriteFile(path, []byte("  piped text\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ path, want string }{
		{path, "piped text"},
		{os.DevNull, ""}, // what hotkey launchers give: must not be read
	} {
		f, err := os.Open(tt.path)
		if err != nil {
			t.Fatal(err)
		}
		got, err := readContext(f)
		f.Close()
		if err != nil || got != tt.want {
			t.Errorf("readContext(%s) = %q, %v; want %q", tt.path, got, err, tt.want)
		}
	}
}
