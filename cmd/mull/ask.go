package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const askSystem = "You are a knowledgeable assistant. Answer the question accurately and concisely. Output only the final answer as plain text without Markdown, with no preamble, reasoning or questions back."

func ask(verbose, stream bool, args []string) error {
	q, err := askQuestion(args)
	if err != nil {
		return err
	}
	text, err := readContext(os.Stdin)
	if err != nil {
		return err
	}
	attempts, err := requestBackends()
	if err != nil {
		return err
	}
	ctx, cancel := requestContext()
	defer cancel()
	return complete(ctx, attempts, askSystem, askMessage(q, text), verbose, stream, checkNonEmpty, os.Stdout, os.Stderr)
}

func askQuestion(args []string) (string, error) {
	if len(args) == 0 {
		return "", errors.New("ask needs a question, e.g. mull ask \"what is a goroutine?\"")
	}
	return strings.Join(args, " "), nil
}

// askMessage puts text the question is about after it, marked as data.
func askMessage(question, text string) string {
	if text == "" {
		return question
	}
	return rewriteMessage(question, text)
}

// readContext returns piped stdin, or "" when nothing is piped in: a terminal
// or /dev/null (what hotkey launchers give) is not read, so ask never waits.
func readContext(f *os.File) (string, error) {
	info, err := f.Stat()
	if err != nil {
		return "", fmt.Errorf("checking stdin: %w", err)
	}
	if info.Mode()&os.ModeNamedPipe == 0 && !info.Mode().IsRegular() {
		return "", nil
	}
	raw, err := io.ReadAll(f)
	if err != nil {
		return "", fmt.Errorf("reading stdin: %w", err)
	}
	return strings.TrimSpace(string(raw)), nil
}
