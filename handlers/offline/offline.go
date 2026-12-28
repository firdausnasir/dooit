// Package offline tells the service worker what to keep on the device.
package offline

import (
	"strconv"

	"go.laravel.com/vite"
	"go.laravel.com/web"

	"app/services"
)

// lists is how many months have their transactions kept without being opened first.
const lists = 3

// Show names every page worth keeping. The stamp changes when their content does, and
// the version when the interface does.
func Show(r *web.Request) *web.Response {
	book := services.From(r).Ledger
	stamp, err := book.Stamp(r)
	if err != nil {
		return web.Fail(err)
	}
	v, err := book.State(r)
	if err != nil {
		return web.Fail(err)
	}
	pages := []string{"/", "/cards", "/settings", "/settings/passwords", "/settings/shops", "/settings/transfers"}
	for i, m := range v.Months {
		month := "/months/" + m.Ref
		pages = append(pages, month, month+"/statements")
		if m.Compare != nil {
			pages = append(pages, month+"/compare")
		}
		if i < lists {
			pages = append(pages, month+"/all")
		}
	}
	for _, c := range v.Cards {
		pages = append(pages, "/cards/"+strconv.FormatInt(c.ID, 10))
	}
	version, _ := vite.From(r).ManifestHash()
	return web.JSON(map[string]any{"stamp": stamp, "version": version, "pages": pages})
}
