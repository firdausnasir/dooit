package bootstrap

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/crypt"
)

// appKey reads the key that seals cookies and sessions, and makes it on the first
// start. A login is only good for the key it was made with, so the key has to
// outlive the process.
func appKey(path string, cipher crypt.Cipher) (string, error) {
	text, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		text, err = newAppKey(path, cipher)
	}
	if err != nil {
		return "", fmt.Errorf("the app key: %w", err)
	}
	key := strings.TrimSpace(string(text))
	if key == "" {
		return "", fmt.Errorf("the app key in %s is empty. Delete the file to get a new one, which logs every device out", path)
	}
	return key, nil
}

// newAppKey writes a key that only its owner can read. Two processes that start
// together each write a file of their own. The first link wins, and both read that one.
func newAppKey(path string, cipher crypt.Cipher) ([]byte, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	draft, err := os.CreateTemp(dir, ".app.key.*") // made for its owner only
	if err != nil {
		return nil, err
	}
	defer os.Remove(draft.Name())
	_, err = draft.WriteString(crypt.GenerateKey(cipher) + "\n")
	if err = errors.Join(err, draft.Close()); err != nil {
		return nil, err
	}
	if err := os.Link(draft.Name(), path); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, err
	}
	return os.ReadFile(path)
}
