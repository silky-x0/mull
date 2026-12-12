package provider

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestGeminiCLIComplete(t *testing.T) {
	// The fake answers with the system prompt it was given, and fails unless
	// its admin policy denies every tool.
	argsFile, stdinFile := fakeCLI(t, "gemini", `grep -q 'toolName = "\*"' "$2" && grep -q 'decision = "deny"' "$2" || exit 3
printf '{"response":"%s","stats":{"models":{"gemini-flash":{}}}}' "$(cat "$GEMINI_SYSTEM_MD")"`)

	got, err := GeminiCLI{}.Complete(context.Background(), "be brief", "hi")
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "be brief" || got.Model != "gemini-flash" {
		t.Errorf("reply = %+v, want the system prompt back from gemini-flash", got)
	}
	args, _ := os.ReadFile(argsFile)
	if a := strings.Fields(string(args)); len(a) < 1 || a[0] != "--admin-policy" || !strings.Contains(string(args), "json") {
		t.Errorf("args = %q", args)
	}
	if stdin, _ := os.ReadFile(stdinFile); string(stdin) != "hi" {
		t.Errorf("stdin = %q, want the input", stdin)
	}
}

func TestGeminiCLIError(t *testing.T) {
	fakeCLI(t, "gemini", `echo '{"error":{"type":"Error","message":"Please set an Auth method","code":41}}' >&2; exit 41`)

	_, err := GeminiCLI{}.Complete(context.Background(), "x", "y")
	if err == nil || !strings.Contains(err.Error(), "Please set an Auth method") {
		t.Fatalf("err = %v, want the auth message", err)
	}
}
