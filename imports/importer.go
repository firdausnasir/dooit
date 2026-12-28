// Package imports takes statements in: it reads a PDF, checks it and saves it.
package imports

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"go.laravel.com/model"

	"app/ledger"
	"app/models"
	"app/statement"
	"app/vault"
)

type Importer struct {
	Book  *ledger.Book
	Vault *vault.Vault
	// Unmatched is a folder with the masked text of statements that failed their
	// balance check, so the parser can be fixed. Everything else is discarded.
	Unmatched string
}

// The browser sends one file at a time, and sends a locked file again with its
// password, so the server never holds on to a statement.
type File struct {
	Name     string
	PDF      []byte
	Password string
	Remember bool // save the password when it opens the file
	Unused   bool // the owner says the card was not used
}

type Status string

const (
	StatusSaved    Status = "saved"
	StatusReplaced Status = "replaced" // the same file as before
	StatusSame     Status = "same"     // another file, but nothing new in it
	StatusLocked   Status = "locked"
	StatusUnused   Status = "unused" // no transactions: is that right?
	StatusFailed   Status = "failed"
)

type Result struct {
	Status Status
	Text   string // for the owner
	Cards  []Card
}

// Import reads and saves a file. A file that cannot be saved is a result, not an error.
func (i *Importer) Import(ctx context.Context, file File) (Result, error) {
	saved, err := i.Vault.List(ctx)
	if err != nil && !errors.Is(err, vault.ErrKeyMissing) {
		return Result{}, err
	}
	var passwords []string
	if file.Password != "" {
		passwords = append(passwords, file.Password)
	}
	for _, p := range saved {
		if p.Text != "" {
			passwords = append(passwords, p.Text)
		}
	}
	text, opened, err := statement.ReadPDF(ctx, file.PDF, passwords)
	switch {
	case errors.Is(err, statement.ErrLocked) && file.Password != "":
		return Result{Status: StatusLocked, Text: "That password did not open it"}, nil
	case errors.Is(err, statement.ErrLocked):
		return Result{Status: StatusLocked, Text: "It needs a password"}, nil
	case errors.Is(err, statement.ErrScanned):
		return Result{Status: StatusFailed, Text: "This is a scan. Use the PDF from your bank"}, nil
	case errors.Is(err, statement.ErrNotPDF):
		return Result{Status: StatusFailed, Text: "This is not a PDF that can be read"}, nil
	case err != nil:
		return Result{}, err
	}

	st, err := statement.Parse(text, "")
	empty := errors.Is(err, statement.ErrNoRows)
	i.keepUnmatched(ctx, fileHash(file.PDF), text, err != nil && !(file.Unused && empty) || err == nil && !st.Verified)
	switch {
	case empty && !file.Unused:
		return Result{Status: StatusUnused, Text: fmt.Sprintf("%s %s, %s. No transactions found", st.Bank, st.Last4, ledger.Span(ledger.Period{Start: st.Start, End: st.End}))}, nil
	case empty:
		st.Verified = true
	case err != nil:
		return Result{Status: StatusFailed, Text: "This layout is not supported yet"}, nil
	}

	done, err := Save(ctx, i.Book, file.Name, file.PDF, st)
	switch {
	case errors.Is(err, ErrAlreadyImported):
		return Result{Status: StatusSame, Text: "Already added"}, nil
	case err != nil:
		return Result{}, err
	}
	result := Result{Status: StatusSaved, Text: ledger.Span(ledger.Period{Start: st.Start, End: st.End}), Cards: done.Cards}
	if done.Replaced {
		result.Status = StatusReplaced
	}
	return result, i.passwordWorked(ctx, saved, opened, st.Bank, file.Remember && opened == file.Password)
}

// passwordWorked files the password that opened a statement under its bank.
func (i *Importer) passwordWorked(ctx context.Context, saved []vault.Password, opened, bank string, remember bool) error {
	if opened == "" {
		return nil
	}
	if remember {
		return i.Vault.Save(ctx, bank, opened)
	}
	for _, p := range saved {
		if p.Text == opened && p.Bank == "" {
			return i.Vault.SetBank(ctx, p.ID, bank)
		}
	}
	return nil
}

// Delete removes a statement, and any card that has nothing left on it.
func (i *Importer) Delete(ctx context.Context, id int64) error {
	var hash string
	err := i.Book.Write(ctx, func(ctx context.Context) error {
		st, err := model.Find[models.Statement](ctx, id)
		if err != nil {
			return err
		}
		hash = st.SHA256
		if err := model.Delete(ctx, &st); err != nil {
			return err
		}
		return dropUnusedAccounts(ctx)
	})
	if err == nil {
		i.keepUnmatched(ctx, hash, "", false)
	}
	return err
}

// keepUnmatched saves the masked text of a statement that failed its check, and
// removes it once the statement passes or is deleted.
func (i *Importer) keepUnmatched(ctx context.Context, hash, text string, keep bool) {
	path := filepath.Join(i.Unmatched, hash+".txt")
	var err error
	if keep {
		if err = os.MkdirAll(i.Unmatched, 0o700); err == nil {
			err = os.WriteFile(path, []byte(statement.Mask(text)), 0o600)
		}
	} else if err = os.Remove(path); errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	if err != nil {
		slog.WarnContext(ctx, "The text of an unmatched statement could not be updated.", "error", err)
	}
}
