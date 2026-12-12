package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/silky-x0/mull/internal/provider"
)

var testPNG = append(append([]byte{}, pngMagic...), "rest"...)

type seeingProvider struct {
	capturingProvider
	err      error
	sawImage []byte
}

func (s *seeingProvider) CompleteImage(_ context.Context, system, message string, png []byte) (provider.Reply, error) {
	s.system, s.message, s.sawImage = system, message, png
	return provider.Reply{Text: s.text, Model: "vision-model"}, s.err
}

func noOCR(t *testing.T) func(context.Context, []byte) (string, error) {
	return func(context.Context, []byte) (string, error) {
		t.Error("OCR ran, want the vision answer")
		return "", errors.New("unexpected OCR")
	}
}

func fixedOCR(text string) func(context.Context, []byte) (string, error) {
	return func(context.Context, []byte) (string, error) { return text, nil }
}

func TestLookUsesVision(t *testing.T) {
	p := &seeingProvider{capturingProvider: capturingProvider{text: "A disk-full error."}}
	var stdout, stderr bytes.Buffer
	err := runLook(context.Background(), []provider.Provider{p}, "", testPNG, noOCR(t), false, false, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if p.system != lookSystem || p.message != lookSummarize || !bytes.Equal(p.sawImage, testPNG) {
		t.Errorf("vision call = %q, %q, %d bytes", p.system, p.message, len(p.sawImage))
	}
	if strings.TrimSpace(stdout.String()) != "A disk-full error." {
		t.Errorf("stdout = %q", stdout.String())
	}
}

func TestLookFallsBackToOCRWhenVisionFails(t *testing.T) {
	p := &seeingProvider{err: provider.ErrNoVision, capturingProvider: capturingProvider{text: "Free up /var."}}
	var stdout, stderr bytes.Buffer
	err := runLook(context.Background(), []provider.Provider{p}, "how do I fix it?", testPNG, fixedOCR("Error: disk full on /var"), false, false, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if p.system != askSystem || p.message != askMessage("how do I fix it?", "Error: disk full on /var") {
		t.Errorf("text call = %q, %q", p.system, p.message)
	}
	if strings.TrimSpace(stdout.String()) != "Free up /var." {
		t.Errorf("stdout = %q", stdout.String())
	}
}

func TestLookTextOnlyBackendsSummarizeOCR(t *testing.T) {
	p := &capturingProvider{text: "Disk is full."}
	var stdout, stderr bytes.Buffer
	err := runLook(context.Background(), []provider.Provider{p}, "", testPNG, fixedOCR("Error: disk full"), false, false, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if p.system != summarizeSystem || p.message != summarizeMessage("Error: disk full") {
		t.Errorf("text call = %q, %q", p.system, p.message)
	}
}

func TestReadImage(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		wantErr bool
	}{
		{"png", testPNG, false},
		{"not a png", []byte("hello"), true},
		{"empty", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "in")
			if err := os.WriteFile(path, tt.data, 0o600); err != nil {
				t.Fatal(err)
			}
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			got, err := readImage(f)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && !bytes.Equal(got, tt.data) {
				t.Errorf("got %d bytes, want %d", len(got), len(tt.data))
			}
		})
	}
}
