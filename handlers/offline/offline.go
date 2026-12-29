// Package offline tells the service worker what to keep on the device.
package offline

import (
	"strconv"

	"go.laravel.com/vite"
	"go.laravel.com/web"

	"app/services"
)

// Show names every page worth keeping. The stamp changes when their content does, and
// the version when the interface does. The forms are left out: nothing can be changed
// without the server.
func Show(r *web.Request) *web.Response {
	book := services.From(r).Book
	stamp, err := book.Stamp(r)
	if err != nil {
		return web.Fail(err)
	}
	s, err := book.State(r)
	if err != nil {
		return web.Fail(err)
	}
	pages := []string{"/", "/bills", "/pools", "/settings"}
	for _, b := range s.Bills {
		pages = append(pages, "/bills/"+strconv.FormatInt(b.ID, 10))
	}
	for _, p := range s.Pools {
		pages = append(pages, "/pools/"+strconv.FormatInt(p.ID, 10))
	}
	version, _ := vite.From(r).ManifestHash()
	return web.JSON(map[string]any{"stamp": stamp, "version": version, "pages": pages})
}
