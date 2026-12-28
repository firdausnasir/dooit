package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// User is the owner. There is only ever one, see the owner package.
type User struct {
	model.Model

	ID            int64     `json:"-"`
	Name          string    `json:"name"`
	Password      string    `json:"-"` // a bcrypt hash
	RememberToken *string   `json:"-"`
	CreatedAt     time.Time `json:"-"`
	UpdatedAt     time.Time `json:"-"`
}

func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }
func (u User) AuthPassword() string   { return u.Password }

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

// Users finds the owner for a login. The form asks for the password only, so whatever
// the login says, it means the one account.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) FindForLogin(ctx context.Context, _ string) (*User, error) {
	user, err := model.Query[User]().First(db.Writer(ctx))
	return auth.Found(&user, err)
}
