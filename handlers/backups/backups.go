package backups

import (
	"os"
	"path/filepath"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/ledger"
)

// Show sends a complete copy of the database. Saved passwords stay sealed in it,
// because their key is in another file.
func Show(r *web.Request) *web.Response {
	dir, err := os.MkdirTemp("", "backup")
	if err != nil {
		return web.Fail(err)
	}
	r.AfterResponse(func() { os.RemoveAll(dir) })
	path := filepath.Join(dir, "dooit.db")
	if _, err := db.Exec(r, "VACUUM INTO ?", path); err != nil {
		return web.Fail(err)
	}
	return web.Download(path, "dooit-"+ledger.Today(r).Format(time.DateOnly)+".db").
		WithHeader("Content-Type", "application/vnd.sqlite3")
}
