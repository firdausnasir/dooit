// Package owner keeps the one account that may log in.
package owner

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// Login is what the login form sends as the name. There is one account, so the
// form asks for the password only. Attempts are counted under this name.
const Login = "owner"

// id is the only row there can be. Two people who finish the first screen in the
// same moment both ask for it, and the database gives it to one of them.
const id = 1

// ErrExists says the app already has its owner.
var ErrExists = errors.New("this app already has an owner")

// Find returns the owner, or nil while the app is new.
func Find(ctx context.Context) (*models.User, error) {
	user, err := model.Query[models.User]().First(db.Writer(ctx))
	return auth.Found(&user, err)
}

func Exists(ctx context.Context) (bool, error) {
	return db.SelectOne[bool](ctx, `SELECT EXISTS (SELECT 1 FROM users)`)
}

// Create makes the owner. It answers ErrExists when someone else was first.
func Create(ctx context.Context, name, password string) (*models.User, error) {
	sealed, err := hash.Make(ctx, password)
	if err != nil {
		return nil, err
	}
	user := models.User{ID: id, Name: CleanName(name), Password: sealed}
	switch err := model.Create(ctx, &user); {
	case db.IsUniqueViolation(err):
		return nil, ErrExists
	case err != nil:
		return nil, err
	}
	return &user, nil
}

// Reset gives the owner a new password from outside the app. Every session and
// every remembered device is signed with the old one, so all of them end. The passkeys go
// too: whoever knew the old password could have added one.
func Reset(ctx context.Context, user *models.User, password string) error {
	sealed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `DELETE FROM passkeys`); err != nil {
			return err
		}
		return model.Update(ctx, user, db.Values{"password": sealed, "remember_token": nil})
	})
}

// CleanName is a name as it is saved.
func CleanName(name string) string { return strings.Join(strings.Fields(name), " ") }

// CheckPassword says what is wrong with a new password, for where no form checks it.
func CheckPassword(password string) error {
	switch {
	case utf8.RuneCountInString(password) < MinPassword:
		return errors.New("Use at least 8 characters")
	case len(password) > hash.MaxBytes:
		return errors.New("This password is too long")
	}
	return nil
}

// MinPassword is the least a password may have, in characters.
const MinPassword = 8
