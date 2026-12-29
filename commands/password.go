package commands

import (
	"context"

	"go.laravel.com/console"

	"app/owner"
)

// ResetPassword is for an owner who forgot the password. Whoever can run it already
// has the files, so it asks for nothing else. It never prints what is typed.
type ResetPassword struct{}

func (*ResetPassword) Name() string { return "password:reset" }
func (*ResetPassword) Description() string {
	return "Set a new password for the owner, and log every device out"
}

func (*ResetPassword) Run(ctx context.Context, c *console.Console) error {
	user, err := owner.Find(ctx)
	if err != nil {
		return err
	}
	if user == nil {
		c.Error("There is no owner yet. Open the app in a browser to make one.")
		return console.Exit(1)
	}
	// The prompt drops them, and the login form does not.
	c.Info("Spaces at the start and the end of the password are not kept.")
	password, err := c.Secret(ctx, "New password", console.Required())
	if err != nil {
		return err
	}
	// Checked here and not by the prompt, which repeats a refused answer in its message.
	if err := owner.CheckPassword(password); err != nil {
		c.Error(err.Error() + ". Nothing was changed.")
		return console.Exit(1)
	}
	again, err := c.Secret(ctx, "The same password again", console.Required())
	if err != nil {
		return err
	}
	if again != password {
		c.Error("The two passwords are not the same. Nothing was changed.")
		return console.Exit(1)
	}
	if err := owner.Reset(ctx, user, password); err != nil {
		return err
	}
	c.Success("Password changed. Every device is logged out, and every passkey is removed.")
	return nil
}
