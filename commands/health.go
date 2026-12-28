package commands

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/console"
)

// Health asks the running app whether it works.
type Health struct{}

func (*Health) Name() string        { return "health" }
func (*Health) Description() string { return "Check that the running app answers" }

func (*Health) Run(ctx context.Context, _ *console.Console) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/healthz", config.From(ctx).Server.Port), nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("health check returned %s", res.Status)
	}
	return nil
}
