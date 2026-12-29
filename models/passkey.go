package models

import (
	"time"

	"go.laravel.com/model"
)

// Passkey lets the owner log in with a device instead of the password. It holds a public
// key: the private one never leaves the device, so a copy of the database lets nobody in.
type Passkey struct {
	model.Model

	ID           int64
	CredentialID string // base64url, as the browser writes it
	Name         string
	Credential   string // what the webauthn package needs to check a login, as JSON
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
