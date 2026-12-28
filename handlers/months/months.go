// Package months shows what each month cost.
package months

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/ledger"
	"app/services"
)

// row is a month in the list of all months.
type row struct {
	Ref    string `json:"ref"`
	Name   string `json:"name"`
	Short  string `json:"short"`
	Year   string `json:"year"`
	Total  string `json:"total"`
	Share  int64  `json:"share"`
	Status string `json:"status"`
	Label  string `json:"label"`
}

// Index is the first screen: the newest month, and every month before it.
func Index(r *web.Request) *web.Response {
	v, err := services.From(r).Ledger.State(r)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"months": rows(v), "years": v.Years, "last12": v.Last12, "open": nil}
	if m, ok := v.Month(v.Open); ok {
		props["open"] = m
	}
	return inertia.Render("Months/Index", props)
}

// rows is every month, the newest first, as the reel and the history show them.
func rows(v ledger.StateView) []row {
	out := make([]row, len(v.Months))
	for i, m := range v.Months {
		out[i] = row{m.Ref, m.Name, m.Short, m.Year, m.Total, m.Share, m.Status, m.Label}
	}
	return out
}

// Show is one month. It gets the other months too, because its reel moves between them.
func Show(r *web.Request) *web.Response { return page(r, "Months/Show") }

// Statements tells which statements a month has and which it still needs.
func Statements(r *web.Request) *web.Response { return page(r, "Months/Statements") }

// Compare sets a month against the one before it.
func Compare(r *web.Request) *web.Response { return page(r, "Months/Compare") }

func page(r *web.Request, component string) *web.Response {
	v, err := services.From(r).Ledger.State(r)
	if err != nil {
		return web.Fail(err)
	}
	m, ok := v.Month(r.PathValue("month"))
	if !ok || component == "Months/Compare" && m.Compare == nil {
		return web.Abort(http.StatusNotFound)
	}
	props := inertia.Props{"month": m}
	if component == "Months/Show" {
		props["months"] = rows(v)
	}
	return inertia.Render(component, props)
}
