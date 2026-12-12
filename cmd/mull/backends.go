package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/silky-x0/mull/internal/provider"
)

const (
	groqURL         = "https://api.groq.com/openai/v1"
	groqModel       = "openai/gpt-oss-20b"
	groqVisionModel = "qwen/qwen3.8-27b"
	openRouterURL   = "https://openrouter.ai/api/v1"
	openRouterModel = "openrouter/free" // routes to whichever free model is available
	claudeModel     = "haiku"           // fast enough for a fallback; the CLI adds ~3s startup
)

// backends lists what to try, in order. MULL_BACKENDS picks and orders them,
// e.g. "gemini,groq". Unset, it is an API (Groq, else OpenRouter) for speed,
// then the installed CLIs on the user's own logins.
func backends() ([]provider.Provider, error) {
	var ps []provider.Provider
	if names := os.Getenv("MULL_BACKENDS"); names != "" {
		for name := range strings.SplitSeq(names, ",") {
			if name = strings.TrimSpace(name); name == "" {
				continue
			}
			p, err := backend(name)
			if err != nil {
				return nil, fmt.Errorf("MULL_BACKENDS: %w", err)
			}
			ps = append(ps, p)
		}
		if len(ps) == 0 {
			return nil, errors.New("MULL_BACKENDS names no backend")
		}
		return ps, nil
	}

	if p, err := backend("groq"); err == nil {
		ps = append(ps, p)
	} else if p, err := backend("openrouter"); err == nil {
		ps = append(ps, p)
	}
	for _, name := range []string{"claude", "gemini"} {
		if p, err := backend(name); err == nil {
			ps = append(ps, p)
		}
	}
	if len(ps) == 0 {
		return nil, errors.New("no AI backend: set GROQ_API_KEY (https://console.groq.com/keys) or OPENROUTER_API_KEY, or install and log in to the claude or gemini CLI")
	}
	return ps, nil
}

// backend builds one backend by name, or says what it is missing.
func backend(name string) (provider.Provider, error) {
	model, vision := os.Getenv("MULL_MODEL"), os.Getenv("MULL_VISION_MODEL")
	switch name {
	case "groq":
		key := os.Getenv("GROQ_API_KEY")
		if key == "" {
			return nil, errors.New("groq needs GROQ_API_KEY")
		}
		return provider.OpenAI{BaseURL: groqURL, APIKey: key, Model: cmp.Or(model, groqModel), VisionModel: cmp.Or(vision, groqVisionModel)}, nil
	case "openrouter":
		key := os.Getenv("OPENROUTER_API_KEY")
		if key == "" {
			return nil, errors.New("openrouter needs OPENROUTER_API_KEY")
		}
		// No default vision model: openrouter/free may route to one that can't see.
		return provider.OpenAI{BaseURL: openRouterURL, APIKey: key, Model: cmp.Or(model, openRouterModel), VisionModel: vision}, nil
	case "claude":
		if _, err := exec.LookPath("claude"); err != nil {
			return nil, errors.New("claude CLI is not installed")
		}
		return provider.ClaudeCLI{Model: claudeModel}, nil
	case "gemini":
		if _, err := exec.LookPath("gemini"); err != nil {
			return nil, errors.New("gemini CLI is not installed")
		}
		return provider.GeminiCLI{}, nil
	}
	return nil, fmt.Errorf("unknown backend %q (want groq, openrouter, claude or gemini)", name)
}
