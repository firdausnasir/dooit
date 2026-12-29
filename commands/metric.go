package commands

import (
	"context"

	"go.laravel.com/console"

	"app/metric"
)

// Metric prints how well the last cycle was kept. It prints counts and dates, and never
// a name or an amount.
type Metric struct{}

func (*Metric) Name() string        { return "metric" }
func (*Metric) Description() string { return "Count how many bills and pools were kept up to date" }

func (*Metric) Run(ctx context.Context, c *console.Console) error {
	report, err := metric.Last(ctx)
	if err != nil {
		return err
	}
	for _, line := range report.Lines() {
		c.Line(line)
	}
	return nil
}
