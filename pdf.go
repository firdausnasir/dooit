package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var (
	errLocked  = errors.New("this PDF needs a password, or the password is wrong")
	errScanned = errors.New("this PDF has no text in it. It looks like a scan or photo; download the original e-statement instead")
	errNotPDF  = errors.New("this file is not a readable PDF")
)

// extractText runs pdftotext, trying no password first and then each candidate.
// It returns the password that opened the file, if it needed one. The PDF lives
// only in the temporary directory while this runs.
func extractText(ctx context.Context, pdf []byte, passwords []string) (text, opened string, err error) {
	if !bytes.Contains(pdf[:min(len(pdf), 1024)], []byte("%PDF-")) {
		return "", "", errNotPDF
	}
	dir, err := os.MkdirTemp("", "statement-*")
	if err != nil {
		return "", "", fmt.Errorf("create temporary folder: %w", err)
	}
	defer os.RemoveAll(dir)
	locked, open := filepath.Join(dir, "in.pdf"), filepath.Join(dir, "open.pdf")
	if err := os.WriteFile(locked, pdf, 0o600); err != nil {
		return "", "", fmt.Errorf("write temporary file: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	text, err = pdfToText(ctx, locked)
	if !errors.Is(err, errLocked) {
		return text, "", err
	}
	for _, password := range passwords {
		// The password goes through standard input. As an argument it would show in
		// the list of running programs.
		cmd := exec.CommandContext(ctx, "qpdf", "--password-file=-", "--decrypt", locked, open)
		cmd.Stdin = strings.NewReader(password + "\n")
		err := cmd.Run()
		var exit *exec.ExitError
		switch {
		case ctx.Err() != nil:
			return "", "", errors.New("reading this PDF took too long")
		case errors.Is(err, exec.ErrNotFound):
			return "", "", errors.New("qpdf is not installed")
		case errors.As(err, &exit) && exit.ExitCode() == 3: // opened, with warnings
		case err != nil:
			continue
		}
		text, err = pdfToText(ctx, open)
		return text, password, err
	}
	return "", "", errLocked
}

func pdfToText(ctx context.Context, path string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "pdftotext", "-layout", "-enc", "UTF-8", path, "-")
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	switch {
	case err == nil && len(strings.TrimSpace(stdout.String())) < 40:
		return "", errScanned
	case err == nil:
		return stdout.String(), nil
	case errors.Is(err, exec.ErrNotFound):
		return "", errors.New("pdftotext is not installed (package poppler-utils)")
	case ctx.Err() != nil:
		return "", errors.New("reading this PDF took too long")
	case strings.Contains(stderr.String(), "Incorrect password"):
		return "", errLocked
	}
	return "", errNotPDF
}
