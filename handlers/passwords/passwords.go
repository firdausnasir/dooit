package passwords

import (
	"go.laravel.com/web"

	"app/handlers/input"
	"app/handlers/state"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	body, err := input.Read[struct {
		Bank     string `json:"bank"`
		Password string `json:"password"`
	}](r)
	if err != nil {
		return state.After(r, err, "")
	}
	if body.Password == "" {
		return state.After(r, input.Problem("Type the password"), "")
	}
	return state.After(r, services.From(r).Vault.Save(r, body.Bank, body.Password), "Password saved")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("password")
	if err != nil {
		return state.After(r, err, "")
	}
	return state.After(r, services.From(r).Vault.Remove(r, id), "Password removed")
}

// Clear removes every password, also when their key is lost.
func Clear(r *web.Request) *web.Response {
	return state.After(r, services.From(r).Vault.Clear(r), "Passwords cleared")
}
