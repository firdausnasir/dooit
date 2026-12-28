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

// Index is the first screen. It is the newest month on the page of every other month,
// so that moving from it to another month changes the numbers and nothing else.
func Index(r *web.Request) *web.Response {
	v, err := services.From(r).Ledger.State(r)
	if err != nil {
		return web.Fail(err)
	}
	props, ok := screen(v, v.Open)
	if !ok {
		return inertia.Render("Months/Index", inertia.Props{}) // nothing added yet
	}
	return inertia.Render("Months/Show", props)
}

// screen is what the page of a month shows: the month, the other months for its reel,
// and the two numbers under the reel, which are its year and a usual month.
func screen(v ledger.StateView, month string) (inertia.Props, bool) {
	m, ok := v.Month(month)
	if !ok {
		return nil, false
	}
	props := inertia.Props{"month": m, "months": rows(v), "year": nil, "usual": v.Last12}
	for _, y := range v.Years {
		if y.Year == m.Year {
			props["year"] = y
		}
	}
	return props, true
}

// rows is every month, the newest first, as the reel shows them.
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
	if component == "Months/Show" {
		props, ok := screen(v, r.PathValue("month"))
		if !ok {
			return web.Abort(http.StatusNotFound)
		}
		return inertia.Render(component, props)
	}
	m, ok := v.Month(r.PathValue("month"))
	if !ok || component == "Months/Compare" && m.Compare == nil {
		return web.Abort(http.StatusNotFound)
	}
	return inertia.Render(component, inertia.Props{"month": m})
}
