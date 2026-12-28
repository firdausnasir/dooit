// Package transactions lists what a month is made of.
package transactions

import (
	"context"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/ledger"
	"app/services"
)

// page is one page of a list that grows while the owner scrolls.
type page struct {
	ledger.TransactionsView
	name, at string
}

func (p page) ScrollMetadata() pagination.ScrollMetadata {
	m := pagination.ScrollMetadata{PageName: p.name, CurrentPage: p.at}
	if p.Next != "" {
		m.NextPage = p.Next
	}
	return m
}

// Index lists a month: all of it, one card or one category.
func Index(r *web.Request) *web.Response {
	book := services.From(r).Ledger
	v, err := book.State(r)
	if err != nil {
		return web.Fail(err)
	}
	month, ok := v.Month(r.PathValue("month"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	l, err := book.Ledger(r)
	if err != nil {
		return web.Fail(err)
	}
	period, err := ledger.ParseRef(month.Ref)
	if err != nil {
		return web.Fail(err)
	}
	q := ledger.TransactionsQuery{Month: l.MonthEndingIn(period.Year(), period.Month()), Category: r.PathValue("category")}
	props := inertia.Props{
		"month": map[string]string{"ref": month.Ref, "name": month.Name}, "category": q.Category, "categories": v.Categories, "card": nil}
	if r.PathValue("card") != "" {
		if q.Card, err = r.PathInt("card"); err != nil {
			return web.Fail(err)
		}
		card, ok := v.Card(q.Card)
		if !ok {
			return web.Abort(http.StatusNotFound)
		}
		props["card"] = card
	}
	list := func(name string, out bool) inertia.Func {
		return func(context.Context) (any, error) {
			at := r.URL.Query().Get(name)
			after, err := ledger.ParseCursor(at)
			if err != nil {
				return nil, err
			}
			q := q
			q.Out, q.After = out, after
			return page{l.Transactions(q), name, at}, nil
		}
	}
	props["list"] = inertia.Scroll(list("after", false)).Wrapper("rows")
	// The ones that are not counted are asked for when the owner wants to see them.
	props["left"] = inertia.Optional(list("leftAfter", true))
	return inertia.Render("Transactions/Index", props)
}
