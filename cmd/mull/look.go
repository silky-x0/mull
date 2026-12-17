package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/silky-x0/mull/internal/provider"
)

const (
	lookSystem    = "You are looking at a region of the user's screen. Answer accurately from what it shows, in a few short sentences; for an error, name the cause and the exact fix. Output only the final answer as plain text without Markdown, with no preamble, reasoning or questions back."
	lookSummarize = "Summarize what this screen region shows."
	maxImageBytes = 32 << 20
)

var pngMagic = []byte("\x89PNG\r\n\x1a\n")

func look(verbose, stream bool, args []string) error {
	png, err := readImage(os.Stdin)
	if err != nil {
		return err
	}
	attempts, err := requestBackends()
	if err != nil {
		return err
	}
	ctx, cancel := requestContext()
	defer cancel()
	return runLook(ctx, attempts, strings.Join(args, " "), png, ocr, verbose, stream, os.Stdout, os.Stderr)
}

// runLook asks the backends that can see first, then falls back to OCR text
// through every backend. An empty question means summarize.
func runLook(ctx context.Context, attempts []provider.Provider, question string, png []byte, readText func(context.Context, []byte) (string, error), verbose, stream bool, stdout, stderr io.Writer) error {
	var seers []provider.Provider
	for _, p := range attempts {
		if ic, ok := p.(provider.ImageCompleter); ok {
			seers = append(seers, imageProvider{ic, png})
		}
	}
	if len(seers) > 0 {
		err := complete(ctx, seers, lookSystem, cmp.Or(question, lookSummarize), verbose, false, checkNonEmpty, stdout, stderr)
		if err == nil || ctx.Err() != nil {
			return err
		}
		if verbose {
			fmt.Fprintln(stderr, "mull: no vision answer, reading the text instead:", err)
		}
	}

	text, err := readText(ctx, png)
	if cerr := contextErr(ctx.Err()); cerr != nil {
		return cerr
	}
	if err != nil {
		return err
	}
	if question == "" {
		return complete(ctx, attempts, summarizeSystem, summarizeMessage(text), verbose, stream, checkNonEmpty, stdout, stderr)
	}
	return complete(ctx, attempts, askSystem, askMessage(question, text), verbose, stream, checkNonEmpty, stdout, stderr)
}

// imageProvider lets complete drive a vision call like any text call.
type imageProvider struct {
	ic  provider.ImageCompleter
	png []byte
}

func (p imageProvider) Complete(ctx context.Context, system, message string) (provider.Reply, error) {
	return p.ic.CompleteImage(ctx, system, message, p.png)
}

func readImage(f *os.File) ([]byte, error) {
	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("checking stdin: %w", err)
	}
	if info.Mode()&os.ModeCharDevice != 0 {
		return nil, errors.New(`no image on stdin: pipe a PNG in, e.g. grim -g "$(slurp)" - | mull look`)
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxImageBytes+1))
	if err != nil {
		return nil, fmt.Errorf("reading stdin: %w", err)
	}
	if len(raw) > maxImageBytes {
		return nil, fmt.Errorf("image on stdin is larger than %d MB", maxImageBytes>>20)
	}
	if !bytes.HasPrefix(raw, pngMagic) {
		return nil, errors.New("stdin is not a PNG image")
	}
	return raw, nil
}

func ocr(ctx context.Context, png []byte) (string, error) {
	cmd := exec.CommandContext(ctx, "tesseract", "stdin", "stdout")
	cmd.Stdin = bytes.NewReader(png)
	out, err := cmd.Output()
	if errors.Is(err, exec.ErrNotFound) {
		return "", errors.New("no backend can see images and tesseract is not installed to read the text")
	}
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return "", fmt.Errorf("tesseract: %w: %s", err, strings.TrimSpace(string(ee.Stderr)))
		}
		return "", fmt.Errorf("tesseract: %w", err)
	}
	text := strings.TrimSpace(string(out))
	if text == "" {
		return "", errors.New("no text found in the region")
	}
	return text, nil
}
