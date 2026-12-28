package exports

import (
	"bytes"
	"time"

	"go.laravel.com/web"

	"app/ledger"
	"app/services"
)

// Show sends a spreadsheet of every transaction.
func Show(r *web.Request) *web.Response {
	l, err := services.From(r).Ledger.Ledger(r)
	if err != nil {
		return web.Fail(err)
	}
	var file bytes.Buffer
	if err := l.WriteCSV(&file); err != nil {
		return web.Fail(err)
	}
	return web.Attachment("dooit-"+ledger.Today(r).Format(time.DateOnly)+".csv", &file).
		WithHeader("Content-Type", "text/csv; charset=utf-8")
}
