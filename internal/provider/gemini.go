package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// GeminiCLI runs the logged-in `gemini` CLI headless, so it uses the user's
// own Google login instead of an API key.
type GeminiCLI struct{}

// Passed as an admin policy, which outranks any user policy that allows a tool.
const geminiDenyAll = `[[rule]]
toolName = "*"
decision = "deny"
priority = 999
`

func (GeminiCLI) Complete(ctx context.Context, instruction, input string) (Reply, error) {
	dir, err := os.MkdirTemp("", "mull-gemini-")
	if err != nil {
		return Reply{}, fmt.Errorf("gemini: %w", err)
	}
	defer os.RemoveAll(dir)
	system, policy := filepath.Join(dir, "system.md"), filepath.Join(dir, "deny-all.toml")
	if err := os.WriteFile(system, []byte(instruction), 0o600); err != nil {
		return Reply{}, fmt.Errorf("gemini: %w", err)
	}
	if err := os.WriteFile(policy, []byte(geminiDenyAll), 0o600); err != nil {
		return Reply{}, fmt.Errorf("gemini: %w", err)
	}

	// The instruction replaces gemini's agent prompt and every tool is denied,
	// so this is a plain completion, like ClaudeCLI. The empty working dir keeps
	// project GEMINI.md files out.
	cmd := exec.CommandContext(ctx, "gemini", "--admin-policy", policy, "-o", "json", "-p", "")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GEMINI_SYSTEM_MD="+system)
	cmd.Stdin = strings.NewReader(input)
	cmd.WaitDelay = time.Second
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	out, runErr := cmd.Output()
	if ctx.Err() != nil {
		return Reply{}, ctx.Err()
	}
	var res struct {
		Response string `json:"response"`
		Stats    struct {
			Models map[string]json.RawMessage `json:"models"`
		} `json:"stats"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	// Errors come as JSON on stderr, with stdout empty.
	if json.Unmarshal(out, &res) != nil && json.Unmarshal(stderr.Bytes(), &res) != nil {
		if runErr != nil {
			return Reply{}, fmt.Errorf("gemini: %w: %s", runErr, strings.TrimSpace(stderr.String()))
		}
		return Reply{}, fmt.Errorf("gemini: unreadable output: %s", strings.TrimSpace(string(out)))
	}
	if res.Error != nil {
		return Reply{}, fmt.Errorf("gemini: %s", res.Error.Message)
	}
	if runErr != nil {
		return Reply{}, fmt.Errorf("gemini: %w: %s", runErr, strings.TrimSpace(stderr.String()))
	}
	var model string
	if models := slices.Sorted(maps.Keys(res.Stats.Models)); len(models) > 0 {
		model = models[0]
	}
	return Reply{Text: res.Response, Model: model}, nil
}
