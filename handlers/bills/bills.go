// Package bills shows the bills, and saves what a form has.
package bills

import (
	"context"
	"net/http"
	"slices"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/bills"
	"app/book"
	"app/handlers/input"
	"app/handlers/state"
	"app/models"
	"app/view"
)

func Index(r *web.Request) *web.Response {
	s, err := state.Now(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Bills/Index", inertia.Props{"list": view.Bills(s)})
}

func Show(r *web.Request) *web.Response {
	s, b, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Bills/Show", inertia.Props{"list": view.Bills(s), "bill": view.Bill(s, *b)})
}

func Create(r *web.Request) *web.Response {
	s, err := state.Now(r)
	if err != nil {
		return web.Fail(err)
	}
	return form(s, nil)
}

func Edit(r *web.Request) *web.Response {
	s, b, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	return form(s, b)
}

func form(s *book.State, b *bills.Bill) *web.Response {
	return inertia.Render("Bills/Form", inertia.Props{"list": view.Bills(s), "form": view.BillFormOf(s, b)})
}

// find is the bill in the address.
func find(r *web.Request) (*book.State, *bills.Bill, error) {
	id, err := input.ID(r, "bill")
	if err != nil {
		return nil, nil, err
	}
	s, err := state.Now(r)
	if err != nil {
		return nil, nil, err
	}
	b := byID(s, id)
	if b == nil {
		return nil, nil, &web.Error{Status: http.StatusNotFound}
	}
	return s, b, nil
}

func byID(s *book.State, id int64) *bills.Bill {
	if i := slices.IndexFunc(s.Bills, func(b bills.Bill) bool { return b.ID == id }); i >= 0 {
		return &s.Bills[i]
	}
	return nil
}

type fields struct {
	bills.Fields
	Key     string `json:"key"`
	DueWas  string `json:"dueWas"`
	Another bool   `json:"another"` // stay on the form, for the next bill
}

func (f fields) form() bills.Form { return bills.Form{Fields: f.Fields, Key: f.Key, DueWas: f.DueWas} }

func Store(r *web.Request) *web.Response {
	f, err := input.Read[fields](r)
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	s, b, err := save(r, 0, f.form())
	next := "bills.index"
	if f.Another {
		next = "bills.create"
	}
	return state.To(r, err, view.BillSaved(b.Name, s), next)
}

func Update(r *web.Request) *web.Response {
	id, err := input.ID(r, "bill")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	f, err := input.Read[fields](r)
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	_, b, err := save(r, id, f.form())
	return state.To(r, err, view.BillSaved(b.Name, nil), "bills.show", id)
}

func save(r *web.Request, id int64, f bills.Form) (s *book.State, b models.Bill, err error) {
	s, err = state.Write(r, func(ctx context.Context) (err error) {
		b, err = bills.Save(ctx, id, f)
		return err
	})
	return s, b, err
}

func Destroy(r *web.Request) *web.Response {
	id, err := input.ID(r, "bill")
	if err != nil {
		return state.After(r, err, view.Toast{})
	}
	var b models.Bill
	_, err = state.Write(r, func(ctx context.Context) (err error) {
		b, err = bills.Delete(ctx, id)
		return err
	})
	return state.To(r, err, view.Deleted(b.Name), "bills.index")
}

// Hint says what a form will do, while its dates are typed.
func Hint(r *web.Request) *web.Response {
	s, err := state.Now(r)
	if err != nil {
		return web.Fail(err)
	}
	q := r.URL.Query()
	id, _ := strconv.ParseInt(q.Get("bill"), 10, 64) // none for a new bill
	return web.JSON(view.BillHintOf(s, byID(s, id), bills.Form{
		Fields: bills.Fields{Due: q.Get("due"), Repeat: q.Get("repeat"), Pays: models.Pays(q.Get("pays")), Ends: q.Get("ends")},
		DueWas: q.Get("dueWas"),
	}))
}
