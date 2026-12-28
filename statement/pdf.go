package statement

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

	"go.laravel.com/process"
)

var (
	ErrLocked  = errors.New("this PDF needs a password, or the password is wrong")
	ErrScanned = errors.New("this PDF has no text in it. It looks like a scan or photo; download the original e-statement instead")
	ErrNotPDF  = errors.New("this file is not a readable PDF")

	errTooSlow = errors.New("reading this PDF took too long")
)

// ReadPDF runs pdftotext, trying no password first and then each candidate.
// It returns the password that opened the file, if it needed one. The PDF lives
// only in the temporary directory while this runs.
func ReadPDF(ctx context.Context, pdf []byte, passwords []string) (text, opened string, err error) {
	if !bytes.Contains(pdf[:min(len(pdf), 1024)], []byte("%PDF-")) {
		return "", "", ErrNotPDF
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
	text, err = toText(ctx, locked)
	if !errors.Is(err, ErrLocked) {
		return text, "", err
	}
	for _, password := range passwords {
		// The password goes through standard input. As an argument it would show in
		// the list of running programs.
		res, err := process.Input(password+"\n").Run(ctx, "qpdf", "--password-file=-", "--decrypt", locked, open)
		if err != nil {
			return "", "", failure(err, "qpdf is not installed")
		}
		if !res.Successful() && res.ExitCode != 3 { // 3: opened, with warnings
			continue
		}
		text, err = toText(ctx, open)
		return text, password, err
	}
	return "", "", ErrLocked
}

func toText(ctx context.Context, path string) (string, error) {
	res, err := process.Run(ctx, "pdftotext", "-layout", "-enc", "UTF-8", path, "-")
	switch {
	case err != nil:
		return "", failure(err, "pdftotext is not installed (package poppler-utils)")
	case res.Successful() && len(strings.TrimSpace(res.Output)) < 40:
		return "", ErrScanned
	case res.Successful():
		return res.Output, nil
	case strings.Contains(res.ErrorOutput, "Incorrect password"):
		return "", ErrLocked
	}
	return "", ErrNotPDF
}

// failure describes a program that did not run to its end. The original error is
// not kept, because it can quote the program's output, which is the statement.
func failure(err error, missing string) error {
	if errors.Is(err, exec.ErrNotFound) {
		return errors.New(missing)
	}
	return errTooSlow
}
