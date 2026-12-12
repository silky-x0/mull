// Package provider defines how mull talks to an AI backend.
package provider

import (
	"context"
	"errors"
)

// Provider sends an instruction plus input text to a model and returns its reply.
// Every backend (Claude CLI, Gemini CLI, OpenRouter, Ollama...) implements this.
type Provider interface {
	Complete(ctx context.Context, instruction, input string) (Reply, error)
}

type Reply struct {
	Text string
	// Model is the one that actually answered; it can differ from the
	// requested one (e.g. openrouter/free picks a model per request).
	// Empty if the backend doesn't report it.
	Model string
}

type Streamer interface {
	Stream(ctx context.Context, instruction, input string, onDelta func(string)) (Reply, error)
}

// ImageCompleter is a backend that can also look at a PNG image.
type ImageCompleter interface {
	CompleteImage(ctx context.Context, instruction, input string, png []byte) (Reply, error)
}

// ErrNoVision means the backend has no vision model configured.
var ErrNoVision = errors.New("no vision model configured")
