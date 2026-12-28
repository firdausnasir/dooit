// Package vault seals PDF passwords with a key kept in its own file, away from
// the database, so a copied database or backup does not give them away.
package vault

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// ErrKeyMissing means that the key file is missing or belongs to other passwords.
var ErrKeyMissing error = &web.Error{Status: http.StatusConflict, Message: "Saved passwords cannot be read. See Settings"}

type Vault struct {
	Path string // the key file
}

type Password struct {
	ID      int64
	Bank    string
	Created time.Time
	Text    string
}

// sealingKey reads the key file. It is made on the first save, never while
// passwords sealed with another key exist.
func (v *Vault) sealingKey(create bool) ([]byte, error) {
	k, err := os.ReadFile(v.Path)
	switch {
	case err == nil && len(k) == 32:
		return k, nil
	case err == nil, !errors.Is(err, fs.ErrNotExist), !create:
		return nil, ErrKeyMissing
	}
	if err := os.MkdirAll(filepath.Dir(v.Path), 0o700); err != nil {
		return nil, fmt.Errorf("create key folder: %w", err)
	}
	k = make([]byte, 32)
	rand.Read(k)
	if err := os.WriteFile(v.Path, k, 0o600); err != nil {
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

// List returns the saved passwords, oldest first. With the key missing it still
// returns them, without their text, next to ErrKeyMissing.
func (v *Vault) List(ctx context.Context) ([]Password, error) {
	rows, err := model.Query[models.Password]().OrderBy("id").Get(ctx)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	out := make([]Password, len(rows))
	for i, row := range rows {
		created, err := time.Parse(time.RFC3339, row.CreatedAt)
		if err != nil {
			return nil, err
		}
		out[i] = Password{ID: row.ID, Bank: row.Bank, Created: created}
	}
	k, err := v.sealingKey(false)
	if err != nil {
		return out, err
	}
	aead, err := gcm(k)
	if err != nil {
		return out, err
	}
	for i, row := range rows {
		text, err := aead.Open(nil, nil, row.Sealed, nil)
		if err != nil {
			return out, ErrKeyMissing
		}
		out[i].Text = string(text)
	}
	return out, nil
}

// Save keeps a password for a bank. One that is already saved is not added again.
func (v *Vault) Save(ctx context.Context, bank, password string) error {
	saved, err := v.List(ctx)
	if err != nil {
		return err
	}
	for _, p := range saved {
		if p.Text == password && (p.Bank == bank || bank == "") {
			return nil
		}
		if p.Text == password && p.Bank == "" {
			return v.SetBank(ctx, p.ID, bank)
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
	return model.Create(ctx, &models.Password{Bank: bank, Sealed: aead.Seal(nil, nil, []byte(password), nil), CreatedAt: date.Now(ctx).UTC().Format(time.RFC3339)})
}

func (v *Vault) SetBank(ctx context.Context, id int64, bank string) error {
	_, err := model.Query[models.Password]().WhereEq("id", id).Update(ctx, db.Values{"bank": bank})
	return err
}

func (v *Vault) Remove(ctx context.Context, id int64) error {
	_, err := model.Destroy[models.Password](ctx, id)
	return err
}

// Clear removes every password. A key file that no longer fits is moved aside,
// so the next save can make a new one.
func (v *Vault) Clear(ctx context.Context) error {
	_, broken := v.List(ctx)
	if _, err := model.Query[models.Password]().Delete(ctx); err != nil {
		return err
	}
	if errors.Is(broken, ErrKeyMissing) {
		if err := os.Rename(v.Path, v.Path+".old"); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}
