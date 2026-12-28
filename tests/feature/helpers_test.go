package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	screens "app/handlers/state"
	"app/imports"
	"app/ledger"
	"app/statement"
	"app/support/money"
	"app/tests"
	"app/tests/samples"
)

// at starts the app on a day.
func at(t testing.TB, day string, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	client := tests.New(t, with...)
	client.TravelTo(tests.On(t, day).Add(4 * time.Hour)) // noon in Malaysia
	return client
}

func parse(t testing.TB, client *laraveltest.Client, name string) *statement.Statement {
	t.Helper()
	text, _, err := statement.ReadPDF(client.Context(), samples.PDF(samples.Text(name)), nil)
	if err != nil {
		t.Fatal(err)
	}
	st, err := statement.Parse(text, "")
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// save imports a statement as if it came from a file with those bytes.
func save(t testing.TB, client *laraveltest.Client, file string, st *statement.Statement) imports.Saved {
	t.Helper()
	saved, err := imports.Save(client.Context(), tests.Services(client).Ledger, file+".pdf", []byte(file), st)
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

// add imports a statement made up of rows.
func add(t testing.TB, client *laraveltest.Client, last4, from, to string, rows ...statement.Row) imports.Saved {
	t.Helper()
	return save(t, client, last4+from+to, &statement.Statement{Bank: "X", Type: statement.Credit, Last4: last4, Start: tests.On(t, from), End: tests.On(t, to), Rows: rows, Verified: true})
}

func bought(t testing.TB, day, description string, cents int64) statement.Row {
	t.Helper()
	return statement.Row{Date: tests.On(t, day), Description: description, Cents: cents, Direction: statement.MoneyOut}
}

type fields = map[string]any

// change sends a change the way the interface does, and returns the screen that it
// goes back to.
func change(client *laraveltest.Client, method, path string, body any) *webtest.Response {
	client = client.From("/settings")
	data, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	switch method {
	case http.MethodPost:
		return client.PostBody(path, "application/json", data)
	case http.MethodPut:
		return client.PutBody(path, "application/json", data)
	case http.MethodPatch:
		return client.PatchBody(path, "application/json", data)
	}
	return client.Delete(path)
}

// saved makes a change that works, and returns what the screens show after it.
func saved(t testing.TB, client *laraveltest.Client, method, path string, body any) ledger.StateView {
	t.Helper()
	res := change(client, method, path, body).AssertOK()
	if res.Flash[string]("toast") == "" {
		t.Errorf("%s %s says nothing", method, path)
	}
	return state(t, client)
}

// refused makes a change that does not work, and checks the reason on the screen.
func refused(t testing.TB, client *laraveltest.Client, method, path string, body any, reason string) {
	t.Helper()
	change(client, method, path, body).AssertOK().AssertInertia("Settings/Index").AssertProp("errors.problem", reason).AssertFlashMissing("toast")
}

func state(t testing.TB, client *laraveltest.Client) ledger.StateView {
	t.Helper()
	v, err := screens.Read(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func setCycle(t testing.TB, client *laraveltest.Client, day int) ledger.StateView {
	t.Helper()
	return saved(t, client, http.MethodPut, "/settings/cycle", fields{"day": day})
}

func list(client *laraveltest.Client, path string) ledger.TransactionsView {
	return client.Get(path).AssertOK().AssertInertia("Transactions/Index").Prop[ledger.TransactionsView]("list")
}

// cents reads an amount as the screen shows it.
func cents(t testing.TB, amount string) int64 {
	t.Helper()
	n, err := money.Parse(strings.Replace(amount, "\u2212", "-", 1))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// expectTotal checks the month that has a day in it, and returns what each card
// adds to it.
func expectTotal(t testing.TB, client *laraveltest.Client, day, want string) map[string]string {
	t.Helper()
	v := state(t, client)
	ref := ledger.MonthOf(tests.On(t, day), v.CycleDay).End.Format("2006-01")
	last4 := map[int64]string{}
	for _, c := range v.Cards {
		last4[c.ID] = c.Last4
	}
	for _, m := range v.Months {
		if m.Ref != ref {
			continue
		}
		if m.Total != want {
			t.Errorf("month with %s = %s, want %s", day, m.Total, want)
		}
		var cards, categories int64
		by := map[string]string{}
		for _, c := range m.Cards {
			cards += cents(t, c.Amount)
			by[last4[c.ID]] = c.Amount
		}
		for _, c := range m.Categories {
			categories += cents(t, c.Amount)
		}
		if total := cents(t, m.Total); cards != total || categories != total {
			t.Errorf("%s: total %d, but cards %d, categories %d", ref, total, cards, categories)
		}
		return by
	}
	t.Fatalf("there is no month %s", ref)
	return nil
}

// big is an invented statement with n purchases of 1.00 or more, many of them on
// the same day.
func big(last4 string, start time.Time, n int) *statement.Statement {
	st := &statement.Statement{Bank: "CIMB", Type: statement.Credit, Last4: last4, Start: start, End: start.AddDate(0, 1, -1), Verified: true}
	for i := range n {
		st.Rows = append(st.Rows, statement.Row{Date: start.AddDate(0, 0, i%20), Description: fmt.Sprintf("SHOP %d", i), Cents: int64(100 + i), Direction: statement.MoneyOut})
	}
	return st
}
