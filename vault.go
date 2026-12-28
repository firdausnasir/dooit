package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// PDF passwords are sealed with a key kept in its own file, away from the
// database, so a copied database or backup does not give them away.

var errKeyMissing = errors.New("the key for the saved passwords is missing or wrong")

type vault struct {
	store *Store
	path  string // the key file
}

type savedPassword struct {
	ID      int64
	Bank    string
	Created time.Time
	Text    string
}

// sealingKey reads the key file. It is made on the first save, never while
// passwords sealed with another key exist.
func (v vault) sealingKey(create bool) ([]byte, error) {
	k, err := os.ReadFile(v.path)
	switch {
	case err == nil && len(k) == 32:
		return k, nil
	case err == nil, !errors.Is(err, fs.ErrNotExist), !create:
		return nil, errKeyMissing
	}
	if err := os.MkdirAll(filepath.Dir(v.path), 0o700); err != nil {
		return nil, fmt.Errorf("create key folder: %w", err)
	}
	k = make([]byte, 32)
	rand.Read(k)
	if err := os.WriteFile(v.path, k, 0o600); err != nil {
		return nil, fmt.Errorf("write key file: %w", err)
	}
	return k, nil
}

func gcm(k []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

// list returns the saved passwords, oldest first. With the key missing it still
// returns them, without their text, next to errKeyMissing.
func (v vault) list(ctx context.Context) ([]savedPassword, error) {
	rows, err := v.store.db.QueryContext(ctx, `SELECT id, bank, sealed, created_at FROM passwords ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []savedPassword
	var sealed [][]byte
	for rows.Next() {
		var p savedPassword
		var box []byte
		var created string
		if err := rows.Scan(&p.ID, &p.Bank, &box, &created); err != nil {
			return nil, err
		}
		if p.Created, err = time.Parse(time.RFC3339, created); err != nil {
			return nil, err
		}
		out, sealed = append(out, p), append(sealed, box)
	}
	if err := rows.Err(); err != nil || len(out) == 0 {
		return out, err
	}
	k, err := v.sealingKey(false)
	if err != nil {
		return out, err
	}
	aead, err := gcm(k)
	if err != nil {
		return out, err
	}
	for i := range out {
		text, err := aead.Open(nil, nil, sealed[i], nil)
		if err != nil {
			return out, errKeyMissing
		}
		out[i].Text = string(text)
	}
	return out, nil
}

// save keeps a password for a bank. One that is already saved is not added again.
func (v vault) save(ctx context.Context, bank, password string) error {
	saved, err := v.list(ctx)
	if err != nil {
		return err
	}
	for _, p := range saved {
		if p.Text == password && (p.Bank == bank || bank == "") {
			return nil
		}
		if p.Text == password && p.Bank == "" {
			return v.setBank(ctx, p.ID, bank)
		}
	}
	k, err := v.sealingKey(len(saved) == 0)
	if err != nil {
		return err
	}
	aead, err := gcm(k)
	if err != nil {
		return err
	}
	_, err = v.store.exec(ctx, `INSERT INTO passwords (bank, sealed, created_at) VALUES (?, ?, ?)`,
		bank, aead.Seal(nil, nil, []byte(password), nil), time.Now().UTC().Format(time.RFC3339))
	return err
}

func (v vault) setBank(ctx context.Context, id int64, bank string) error {
	_, err := v.store.exec(ctx, `UPDATE passwords SET bank = ? WHERE id = ?`, bank, id)
	return err
}

func (v vault) remove(ctx context.Context, id int64) error {
	_, err := v.store.exec(ctx, `DELETE FROM passwords WHERE id = ?`, id)
	return err
}

// clear removes every password. A key file that no longer fits is moved aside,
// so the next save can make a new one.
func (v vault) clear(ctx context.Context) error {
	_, broken := v.list(ctx)
	if _, err := v.store.exec(ctx, `DELETE FROM passwords`); err != nil {
		return err
	}
	if errors.Is(broken, errKeyMissing) {
		if err := os.Rename(v.path, v.path+".old"); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}
